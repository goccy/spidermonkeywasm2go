//go:build !arm64 && !amd64

package p60

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p59"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn144(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, b0, c, b1, ar, t, b2, as, b3, b4, b5, at, b6, au, D, b7 int32
	var b8, av, b9, ca, cb, cc, cd, ce, aw, cf, ax, E, f, cg, ch, ci int32
	var cj, ay, ck, az, l, cl, aA, aB, u, aC, cm, cn, co, cp, cq, aD int32
	var aE, aF, cr, cs, ct, cu, ae, cv, aG, aH, af, aI, cw, cx, cy, cz int32
	var cA, aJ, aK, aL, aM, cB, cC, cD, cE, ag, cF, cG, cH, cI, aN, cJ int32
	var aO, R, d, cK, cL, cM, cN, aP, cO, aQ, g, aR, cP, cQ, cR, cS int32
	var cT, aS, aT, aU, cU, cV, cW, cX, cY, aV, aW, aX, cZ, c0, aY, c1 int32
	var aZ, S, i, c2, c3, c4, c5, a0, c6, a1, F, a2, c7, c8, c9, da int32
	var db, a3, a4, dc, dd, de, df, a5, dg, dh, di, dj, dk, a6, T, a7 int32
	var a8, dl, dm, dn, do, dp, a9, ba, bb, dq, dr, bc, ds, bd, U, j int32
	var dt, du, dv, dw, be, dx, bf, G, bg, dy, dz, dA, dB, dC, bh, bi int32
	var dD, dE, dF, dG, v, w, x, V, W, X, y, k, H, p, n, I int32
	var z, J, dH, dI, dJ, dK, bj, dL, bk, K, h, bl, dM, dN, dO, dP int32
	var bm, dQ, ah, L, bn, dR, dS, dT, dU, dV, bo, bp, e, dW, bq, br int32
	var q, A, s, bs, bt, bu, bv, bw, bx, by, B, bz, ai, bA, Y, bB int32
	var bC, bD, aj, ak, al, am, an, bE, dX, dY, dZ, d0, o, d1, bF, bG int32
	var bH, ao, bI, bJ, bK, d2, d3, bL, ap, bM, Z, bN, bO, N, aa, ab int32
	var d4, d5, bP, bQ, bR, d6, O, d7, d8, ac, d9, bS, aq, ad, bT, ea int32
	var bU, bV, bW, bX, eb, ec, ed, ee, ef, bY, eg, bZ, P, C, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, r, ev, ew int32
	_, _, _, _, _, _, _, _, _ = b2, cu, cE, cW, df, dn, dG, d0, d8
	Q = 0
	b0 = m.G0
	c = b0 - 192
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = b1 & 74
	switch ar {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7:
		goto z
	case 8:
		goto A
	default:
	}
	if ar == 64 {
		t = 8
		goto d
	}
z:
	t = 10
d:
	m.StepsLeft = b - 1
	b2 = Fn805(m, c+184, l3+28)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b3 = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = b3
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if b4 != -1 {
		goto B
	}
C:
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	at = b5 - 1
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32((b6-au)>>2) <= uint32(at) {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(au+at<<2)))
	if D == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn806(m, c+184)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	m.StepsLeft = b - 1
	av = m.T0[b8].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32, int32))(m, c+172, D)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto D
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cb != cc {
		goto E
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+36))
	m.StepsLeft = b - 1
	aw = m.T0[ce].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	cf = base.B2i32(aw == -1)
	if aw == -1 {
		goto F
	}
	ax = l1
G:
	E = cf
	f = ax
l:
	if l2 == 0 {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cg != ch {
		goto I
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+36))
	m.StepsLeft = b - 1
	ay = m.T0[cj].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	ck = base.B2i32(ay == -1)
	if E == ck {
		goto e
	}
	if ay == -1 {
		goto J
	}
	az = l2
K:
	l = az
m:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if aA < 0 {
		goto L
	}
	aB = aA
M:
	if aB == 0 {
		af = c
		goto n
	}
	u = c
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aC == cm {
		goto O
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = cq
P:
	aE = 255
	if aD&aE != av&aE {
		af = u
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aF == cr {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF + 1
R:
	if u-c <= 159 {
		goto S
	}
	ae = u
T:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if aG < 0 {
		goto U
	}
	aH = aG
V:
	if aH != 0 {
		u = ae
		goto N
	}
	af = ae
n:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aI == cw {
		goto W
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = cA
X:
	aK = aJ & 255
	switch aK - 43 {
	case 0, 2:
		goto Y
	default:
		ag = Q
	}
o:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cF == cG {
		goto Z
	}
	R = 0
	d = f
aa:
	if l == 0 {
		goto ab
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cK != cL {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+36))
	m.StepsLeft = b - 1
	aP = m.T0[cN].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	cO = base.B2i32(aP == -1)
	if R^cO == 0 {
		goto f
	}
	if aP == -1 {
		goto ad
	}
	aQ = l
ae:
	g = aQ
p:
	if t != 0 {
		goto af
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aR == cP {
		goto ag
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = cT
ah:
	if aS&255 != 48 {
		goto ai
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aT == aU {
		goto aj
	}
	aV = aT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	aW = aV
	aX = aU
ak:
	if aW == aX {
		goto al
	}
	S = 0
	i = d
am:
	if g == 0 {
		goto an
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c2 != c3 {
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+36))
	m.StepsLeft = b - 1
	a0 = m.T0[c5].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	c6 = base.B2i32(a0 == -1)
	if S == c6 {
		goto g
	}
	if a0 == -1 {
		goto ap
	}
	a1 = g
aq:
	F = a1
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a2 == c7 {
		goto ar
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = db
as:
	if (a3|32)&255 != 120 {
		goto at
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a4 == dc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a4 + 1
	v = i
	w = F
	x = 16
b:
	V = v
	W = w
	X = 0
	y = x
h:
	k = af
	H = 0
	p = V
	n = W
	I = X
	z = Q
	J = Q
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto aw
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if dH != dI {
		goto ax
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+36))
	m.StepsLeft = b - 1
	bj = m.T0[dK].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	dL = base.B2i32(bj == -1)
	if bj == -1 {
		goto ay
	}
	bk = p
az:
	K = dL
	h = bk
r:
	if n == 0 {
		goto aA
	}
	dM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dM != dN {
		goto aB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+36))
	m.StepsLeft = b - 1
	bm = m.T0[dP].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	dQ = base.B2i32(bm == -1)
	if bm == -1 {
		goto aC
	}
	ah = n
aD:
	if K == dQ {
		o = ah
		goto c
	}
	L = ah
s:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bn == dR {
		goto aE
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bo = dV
aF:
	bp = 255
	e = bo & bp
	if e != av&bp {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if bq < 0 {
		goto aG
	}
	br = bq
aH:
	if br == 0 {
		goto t
	}
	if 159 < k-c {
		aj = k
		ak = H
		al = I
		am = z
		an = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	aj = k + 4
	ak = 0
	al = I
	am = z
	an = J
u:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bE == dX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bE + 1
aJ:
	k = aj
	H = ak
	p = h
	n = L
	I = al
	z = am
	J = an
	goto av
y:
	t = 0
	goto d
A:
	t = 16
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+172, 186)
	a = m.M
	b = m.StepsLeft
	goto C
a:
	ev = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if ev < 0 {
		goto aK
	}
aL:
	m.G0 = c + 192
	m.StepsLeft = b
	return r
e:
	et = 0
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(et)
	eu = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eu | 6
	r = f
	goto a
f:
	er = 0
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(er)
	es = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = es | 6
	r = d
	goto a
g:
	ep = 0
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eq | 2
	r = i
	goto a
i:
	en = 0
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(en)
	eo = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eo | 2
	r = j
	goto a
c:
	if (I^-1|J)&1 != 0 {
		goto aM
	}
	if ag != 0 {
		goto aN
	}
	bF = z
aO:
	bG = bF
aP:
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if ao < 0 {
		goto aQ
	}
	bI = ao
aR:
	bJ = 0
	bK = k - c
	if base.B2i32(bI == bJ)|base.B2i32(159 < bK) == bJ {
		goto aS
	}
	ap = k
	bM = bK
	Z = ao
	bN = bH
aT:
	if base.I32_extend8_s(Z) < 0 {
		goto aU
	}
	bO = Z
aV:
	if base.B2i32(bO == 0)|base.B2i32(bM < 5) != 0 {
		goto j
	}
	N = ap - 4
	if base.B2i32(c == ap)|base.B2i32(uint32(N) <= uint32(c)) == 0 {
		goto aW
	}
	O = Z
aX:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	d8 = base.B2i32(base.I32_extend8_s(O) < 0)
	if base.I32_extend8_s(O) < 0 {
		goto aY
	}
	ac = c + 172
aZ:
	if uint32(c) < uint32(N) {
		goto a0
	}
	bW = ac
a1:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if 125 < uint32((bX-1)&255) {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(eb-1) < uint32(bX) {
		goto j
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
j:
	if h == 0 {
		goto a3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ec != ed {
		goto a4
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+36))
	m.StepsLeft = b - 1
	bY = m.T0[ef].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	eg = base.B2i32(bY == -1)
	if bY == -1 {
		goto a5
	}
	bZ = h
a6:
	P = eg
	C = bZ
v:
	if o == 0 {
		goto a7
	}
	eh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eh != ei {
		goto a8
	}
	ej = *(*int32)(unsafe.Add(a, uint32(o)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+36))
	m.StepsLeft = b - 1
	el = m.T0[ek].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	if P^base.B2i32(el == -1) != 0 {
		r = C
		goto a
	}
w:
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = em | 2
	r = C
	goto a
k:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	E = 1
	f = 0
	goto l
E:
	E = 0
	f = l1
	goto l
F:
	ax = 0
	goto G
H:
	if E != 0 {
		goto e
	}
	l = 0
	goto m
I:
	if E != 0 {
		l = l2
		goto m
	}
	goto e
J:
	az = 0
	goto K
L:
	aB = cl
	goto M
O:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aD = cp
	goto P
Q:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+40))
	m.StepsLeft = b - 1
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	ae = u + 4
	goto T
U:
	aH = cv
	goto V
W:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = cz
	goto X
Y:
	aL = base.B2i32(aK == 45)
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aM != cB {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = aM + 1
		ag = aL
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ag = aL
	goto o
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+36))
	m.StepsLeft = b - 1
	aN = m.T0[cI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cJ = base.B2i32(aN == -1)
	if aN == -1 {
		goto a9
	}
	aO = f
ba:
	R = cJ
	d = aO
	goto aa
a9:
	aO = 0
	goto ba
ab:
	if R != 0 {
		goto f
	}
	g = 0
	goto p
ac:
	if R != 0 {
		g = l
		goto p
	}
	goto f
ad:
	aQ = 0
	goto ae
bb:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a5 == dg {
		goto bc
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = dk
bd:
	T = 16
	if a6&255 != 48 {
		v = d
		w = g
		x = T
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a7 == a8 {
		goto be
	}
	a9 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a9
	ba = a8
	bb = a9
bf:
	if ba == bb {
		goto bg
	}
	U = 0
	j = d
bh:
	if g == 0 {
		goto bi
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	du = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dt != du {
		goto bj
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+36))
	m.StepsLeft = b - 1
	be = m.T0[dw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	dx = base.B2i32(be == -1)
	if U^dx == 0 {
		goto i
	}
	if be == -1 {
		goto bk
	}
	bf = g
bl:
	G = bf
x:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bg == dy {
		goto bm
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = dC
bn:
	if (bh|32)&255 != 120 {
		goto bo
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bi == dD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bi + 1
	v = j
	w = G
	x = T
	goto b
af:
	if t == 16 {
		goto bb
	}
	V = d
	W = g
	X = Q
	y = t
	goto h
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aS = cS
	goto ah
ai:
	v = d
	w = g
	x = 10
	goto b
aj:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+40))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cY
	aX = cX
	goto ak
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+36))
	m.StepsLeft = b - 1
	aY = m.T0[c0].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c1 = base.B2i32(aY == -1)
	if aY == -1 {
		goto bq
	}
	aZ = d
br:
	S = c1
	i = aZ
	goto am
bq:
	aZ = 0
	goto br
an:
	if S != 0 {
		goto g
	}
	F = 0
	goto q
ao:
	if S != 0 {
		F = g
		goto q
	}
	goto g
ap:
	a1 = 0
	goto aq
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+36))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	a3 = da
	goto as
at:
	V = i
	W = F
	X = 1
	y = 8
	goto h
au:
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+40))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	v = i
	w = F
	x = 16
	goto b
bc:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+36))
	m.StepsLeft = b - 1
	dj = m.T0[di].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = dj
	goto bd
be:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+40))
	m.StepsLeft = b - 1
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = do
	bb = dp
	goto bf
bg:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+36))
	m.StepsLeft = b - 1
	bc = m.T0[dr].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ds = base.B2i32(bc == -1)
	if bc == -1 {
		goto bs
	}
	bd = d
bt:
	U = ds
	j = bd
	goto bh
bs:
	bd = 0
	goto bt
bi:
	if U != 0 {
		goto i
	}
	G = 0
	goto x
bj:
	if U != 0 {
		G = g
		goto x
	}
	goto i
bk:
	bf = 0
	goto bl
bm:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+36))
	m.StepsLeft = b - 1
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bh = dB
	goto bn
bo:
	V = j
	W = G
	X = 1
	y = T
	goto h
bp:
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+40))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	v = j
	w = G
	x = T
	goto b
aw:
	K = 1
	h = 0
	goto r
ax:
	K = 0
	h = p
	goto r
ay:
	bk = 0
	goto az
aA:
	bl = 0
	if K != 0 {
		o = bl
		goto c
	}
	L = bl
	goto s
aB:
	if K != 0 {
		L = n
		goto s
	}
	o = n
	goto c
aC:
	ah = 0
	goto aD
t:
	q = 1
	A = 3
	s = 2
	bs = 4
	bt = 12
	bu = 8
	bv = base.B2i32(e == 0)
	bw = bv | bv<<(uint(q)%32)
	bx = bw << (uint(s) % 32)
	by = base.B2i32(e == 49)<<(uint(q)%32) | base.B2i32(e == 48) | (base.B2i32(e == 51)<<(uint(A)%32) | base.B2i32(e == 50)<<(uint(s)%32)) | (base.B2i32(e == 53)<<(uint(q)%32)|base.B2i32(e == 52)|(base.B2i32(e == 55)<<(uint(A)%32)|base.B2i32(e == 54)<<(uint(s)%32)))<<(uint(bs)%32) | ((base.B2i32(e == 100)<<(uint(q)%32)|base.B2i32(e == 99)|(base.B2i32(e == 102)<<(uint(A)%32)|base.B2i32(e == 101)<<(uint(s)%32)))<<(uint(bt)%32) | (base.B2i32(e == 57)<<(uint(q)%32)|base.B2i32(e == 56)|(base.B2i32(e == 98)<<(uint(A)%32)|base.B2i32(e == 97)<<(uint(s)%32)))<<(uint(bu)%32)) | (base.B2i32(e == 66)<<(uint(q)%32)|base.B2i32(e == 65)|(base.B2i32(e == 68)<<(uint(A)%32)|base.B2i32(e == 67)<<(uint(s)%32))|(base.B2i32(e == 70)<<(uint(q)%32)|base.B2i32(e == 69)|(base.B2i32(e == 88)<<(uint(A)%32)|base.B2i32(e == 120)<<(uint(s)%32)))<<(uint(bs)%32)|((bw|bx)<<(uint(bt)%32)|(base.B2i32(e == 45)<<(uint(q)%32)|base.B2i32(e == 43)|bx)<<(uint(bu)%32)))<<16
	if by != 0 {
		goto bu
	}
	B = 26
bv:
	if 21 < uint32(B) {
		o = L
		goto c
	}
	if 15 < uint32(B) {
		goto bw
	}
	bz = B
bx:
	if y == 16 {
		goto by
	}
	ai = B
bz:
	if y <= ai {
		o = L
		goto c
	}
	bA = 65535
	Y = y * (z & bA)
	bB = Y + ai
	if uint32(bA) < uint32(Y) {
		goto bA
	}
	bC = bB
bB:
	bD = 1
	aj = k
	ak = H + bD
	al = bD
	am = bC
	an = J | base.B2i32(65535 < uint32(Y|bB))
	goto u
aE:
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+36))
	m.StepsLeft = b - 1
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bo = dU
	goto aF
aG:
	br = dW
	goto aH
bu:
	B = base.I32_ctz(by | 67108864)
	goto bv
bw:
	bz = B - 6
	goto bx
by:
	ai = bz
	goto bz
bA:
	bC = Y
	goto bB
aI:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+40))
	m.StepsLeft = b - 1
	d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	goto aJ
aM:
	d1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = d1 | 4
	bG = 0 - I
	goto aP
aN:
	bF = 0 - z
	goto aO
aQ:
	bI = bH
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+183)))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bL = k + 4
	ap = bL
	bM = bL - c
	Z = d2
	bN = d3
	goto aT
aU:
	bO = bN
	goto aV
aW:
	aa = N
	ab = c
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5
	*(*int32)(unsafe.Add(a, uint32(aa))) = d4
	bP = 4
	bQ = ab + bP
	bR = aa - bP
	if uint32(bQ) < uint32(bR) {
		aa = bR
		ab = bQ
		goto bC
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+183)))
	O = d6
	goto aX
aY:
	ac = d7
	goto aZ
a0:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.I32_extend8_s(O) < 0 {
		goto bD
	}
	bS = O & 255
bE:
	aq = c
	ad = ac
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32((bT-1)&255) <= 125 {
		goto bG
	}
bH:
	bU = ad + base.B2i32(1 < ac+bS-ad)
	bV = aq + 4
	if uint32(bV) < uint32(N) {
		aq = bV
		ad = bU
		goto bF
	}
	bW = bU
	goto a1
bD:
	bS = d9
	goto bE
bG:
	ea = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ea != bT {
		goto a2
	}
	goto bH
a3:
	P = 1
	C = 0
	goto v
a4:
	P = 0
	C = h
	goto v
a5:
	bZ = 0
	goto a6
a7:
	if P != 0 {
		goto w
	}
	r = C
	goto a
a8:
	if P == 0 {
		goto w
	}
	r = C
	goto a
aK:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn1062(m, ew)
	a = m.M
	b = m.StepsLeft
	goto aL
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, b1, c, b2, ao, y, b3, ap, b4, b5, b6, aq, b7, ar, E, b8 int32
	var b9, as, ca, cb, cc, cd, ce, cf, at, cg, au, F, f, ch, ci, cj int32
	var ck, av, cl, aw, o, cm, ax, ay, z, az, cn, co, cp, cq, cr, aA int32
	var aB, aC, cs, ct, cu, cv, aa, cw, aD, aE, ab, aF, cx, cy, cz, cA int32
	var cB, aG, aH, aI, aJ, cC, cD, cE, cF, ac, cG, cH, cI, cJ, aK, cK int32
	var aL, R, d, cL, cM, cN, cO, aM, cP, aN, g, aO, cQ, cR, cS, cT int32
	var cU, aP, aQ, aR, cV, cW, cX, cY, cZ, aS, aT, aU, c0, c1, aV, c2 int32
	var aW, S, i, c3, c4, c5, c6, aX, c7, aY, G, aZ, c8, c9, da, db int32
	var dc, a0, a1, dd, de, df, dg, a2, dh, di, dj, dk, dl, a3, T, a4 int32
	var a5, dm, dn, do, dp, dq, a6, a7, a8, dr, ds, a9, dt, ba, U, j int32
	var du, dv, dw, dx, bb, dy, bc, H, bd, dz, dA, dB, dC, dD, be, bf int32
	var dE, dF, dG, dH, p, q, k, r, bg, l, A, u, s, I, J, K int32
	var dI, dJ, dK, dL, bh, dM, bi, L, h, bj, dN, dO, dP, dQ, bk, dR int32
	var ad, N, bl, dS, dT, dU, dV, dW, bm, bn, e, dX, bo, bp, v, B int32
	var x, bq, br, bs, bt, bu, bv, bw, C, bx, ae, by, bz, bA, bB, af int32
	var ag, ah, ai, aj, bC, dY, dZ, d0, d1, t, d2, bD, bE, bF, ak, bG int32
	var bH, bI, d3, d4, bJ, al, bK, bL, V, bM, O, W, X, d5, d6, bN int32
	var bO, bP, d7, P, d8, d9, Y, ea, bQ, am, Z, bR, eb, bS, bT, bU int32
	var bV, ec, ed, ee, ef, eg, bW, eh, bX, Q, D, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, w, es, et int32
	var bY, an, bZ, b0 int64
	_, _, _, _, _, _, _, _, _ = b3, cv, cF, cX, dg, do, dH, d1, d9
	n = 0
	b1 = m.G0
	c = b1 - 192
	m.G0 = c
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ao = b2 & 74
	switch ao {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7:
		goto y
	case 8:
		goto z
	default:
	}
	if ao == 64 {
		y = 8
		goto d
	}
y:
	y = 10
d:
	m.StepsLeft = b - 1
	b3 = Fn805(m, c+184, l3+28)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b4 = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = b4
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if b5 != -1 {
		goto A
	}
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = b6 - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32((b7-ar)>>2) <= uint32(aq) {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(ar+aq<<2)))
	if E == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn806(m, c+184)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	m.StepsLeft = b - 1
	as = m.T0[b9].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = b - 1
	m.T0[cb].(func(*base.Module, int32, int32))(m, c+172, E)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cc != cd {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+36))
	m.StepsLeft = b - 1
	at = m.T0[cf].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	cg = base.B2i32(at == -1)
	if at == -1 {
		goto E
	}
	au = l1
F:
	F = cg
	f = au
k:
	if l2 == 0 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ch != ci {
		goto H
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+36))
	m.StepsLeft = b - 1
	av = m.T0[ck].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	cl = base.B2i32(av == -1)
	if F == cl {
		goto e
	}
	if av == -1 {
		goto I
	}
	aw = l2
J:
	o = aw
l:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if ax < 0 {
		goto K
	}
	ay = ax
L:
	if ay == 0 {
		ab = c
		goto m
	}
	z = c
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if az == cn {
		goto N
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = cr
O:
	aB = 255
	if aA&aB != as&aB {
		ab = z
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aC == cs {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC + 1
Q:
	if z-c <= 159 {
		goto R
	}
	aa = z
S:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if aD < 0 {
		goto T
	}
	aE = aD
U:
	if aE != 0 {
		z = aa
		goto M
	}
	ab = aa
m:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aF == cx {
		goto V
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = cB
W:
	aH = aG & 255
	switch aH - 43 {
	case 0, 2:
		goto X
	default:
		ac = n
	}
n:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cG == cH {
		goto Y
	}
	R = 0
	d = f
Z:
	if o == 0 {
		goto aa
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cL != cM {
		goto ab
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+36))
	m.StepsLeft = b - 1
	aM = m.T0[cO].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	cP = base.B2i32(aM == -1)
	if R^cP == 0 {
		goto f
	}
	if aM == -1 {
		goto ac
	}
	aN = o
ad:
	g = aN
o:
	if y != 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aO == cQ {
		goto af
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = cU
ag:
	if aP&255 != 48 {
		goto ah
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aQ == aR {
		goto ai
	}
	aS = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	aT = aR
	aU = aS
aj:
	if aT == aU {
		goto ak
	}
	S = 0
	i = d
al:
	if g == 0 {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c3 != c4 {
		goto an
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+36))
	m.StepsLeft = b - 1
	aX = m.T0[c6].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	c7 = base.B2i32(aX == -1)
	if S == c7 {
		goto g
	}
	if aX == -1 {
		goto ao
	}
	aY = g
ap:
	G = aY
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aZ == c8 {
		goto aq
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = dc
ar:
	if (a0|32)&255 != 120 {
		goto as
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a1 == dd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1 + 1
	p = i
	q = G
	k = 16
	r = n
a:
	bg = 0
	l = ab
	A = bg
	u = p
	s = q
	I = bg
	J = r
	K = n
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto av
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if dI != dJ {
		goto aw
	}
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+36))
	m.StepsLeft = b - 1
	bh = m.T0[dL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dM = base.B2i32(bh == -1)
	if bh == -1 {
		goto ax
	}
	bi = u
ay:
	L = dM
	h = bi
q:
	if s == 0 {
		goto az
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dN != dO {
		goto aA
	}
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	m.StepsLeft = b - 1
	bk = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	dR = base.B2i32(bk == -1)
	if bk == -1 {
		goto aB
	}
	ad = s
aC:
	if L == dR {
		t = ad
		goto c
	}
	N = ad
r:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bl == dS {
		goto aD
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = dW
aE:
	bn = 255
	e = bm & bn
	if e != as&bn {
		goto s
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if bo < 0 {
		goto aF
	}
	bp = bo
aG:
	if bp == 0 {
		goto s
	}
	if 159 < l-c {
		af = l
		ag = A
		ah = I
		ai = J
		aj = K
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	af = l + 4
	ag = A
	ah = 0
	ai = J
	aj = K
t:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bC == dY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bC + 1
aI:
	l = af
	A = ag
	u = h
	s = N
	I = ah
	J = ai
	K = aj
	goto au
x:
	y = 0
	goto d
z:
	y = 16
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+172, 186)
	a = m.M
	b = m.StepsLeft
	goto B
b:
	es = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if es < 0 {
		goto aJ
	}
aK:
	m.G0 = c + 192
	m.StepsLeft = b
	return w
e:
	er = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = er | 6
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	w = f
	goto b
f:
	eq = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eq | 6
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	w = d
	goto b
g:
	ep = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ep | 2
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	w = i
	goto b
h:
	eo = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eo | 2
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	w = j
	goto b
c:
	if (J^-1|K)&1 != 0 {
		goto aL
	}
	if ac != 0 {
		goto aM
	}
	bD = A
aN:
	bE = bD
aO:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if ak < 0 {
		goto aP
	}
	bG = ak
aQ:
	bH = 0
	bI = l - c
	if base.B2i32(bG == bH)|base.B2i32(159 < bI) == bH {
		goto aR
	}
	al = l
	bK = bI
	bL = bF
	V = ak
aS:
	if base.I32_extend8_s(V) < 0 {
		goto aT
	}
	bM = V
aU:
	if base.B2i32(bM == 0)|base.B2i32(bK < 5) != 0 {
		goto i
	}
	O = al - 4
	if base.B2i32(c == al)|base.B2i32(uint32(O) <= uint32(c)) == 0 {
		goto aV
	}
	P = V
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	d9 = base.B2i32(base.I32_extend8_s(P) < 0)
	if base.I32_extend8_s(P) < 0 {
		goto aX
	}
	Y = c + 172
aY:
	if uint32(c) < uint32(O) {
		goto aZ
	}
	bU = Y
a0:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if 125 < uint32((bV-1)&255) {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(ec-1) < uint32(bV) {
		goto i
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
i:
	if h == 0 {
		goto a2
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ed != ee {
		goto a3
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+36))
	m.StepsLeft = b - 1
	bW = m.T0[eg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	eh = base.B2i32(bW == -1)
	if bW == -1 {
		goto a4
	}
	bX = h
a5:
	Q = eh
	D = bX
u:
	if t == 0 {
		goto a6
	}
	ei = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ei != ej {
		goto a7
	}
	ek = *(*int32)(unsafe.Add(a, uint32(t)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+36))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	if Q^base.B2i32(em == -1) != 0 {
		w = D
		goto b
	}
v:
	en = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = en | 2
	w = D
	goto b
j:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	F = 1
	f = 0
	goto k
D:
	F = 0
	f = l1
	goto k
E:
	au = 0
	goto F
G:
	if F != 0 {
		goto e
	}
	o = 0
	goto l
H:
	if F != 0 {
		o = l2
		goto l
	}
	goto e
I:
	aw = 0
	goto J
K:
	ay = cm
	goto L
N:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+36))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aA = cq
	goto O
P:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+40))
	m.StepsLeft = b - 1
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	aa = z + 4
	goto S
T:
	aE = cw
	goto U
V:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+36))
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aG = cA
	goto W
X:
	aI = base.B2i32(aH == 45)
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aJ != cC {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ + 1
		ac = aI
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ac = aI
	goto n
Y:
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+36))
	m.StepsLeft = b - 1
	aK = m.T0[cJ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cK = base.B2i32(aK == -1)
	if aK == -1 {
		goto a8
	}
	aL = f
a9:
	R = cK
	d = aL
	goto Z
a8:
	aL = 0
	goto a9
aa:
	if R != 0 {
		goto f
	}
	g = 0
	goto o
ab:
	if R != 0 {
		g = o
		goto o
	}
	goto f
ac:
	aN = 0
	goto ad
ba:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a2 == dh {
		goto bb
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = dl
bc:
	T = 16
	if a3&255 != 48 {
		p = d
		q = g
		k = T
		r = n
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a4 == a5 {
		goto bd
	}
	a6 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6
	a7 = a5
	a8 = a6
be:
	if a7 == a8 {
		goto bf
	}
	U = 0
	j = d
bg:
	if g == 0 {
		goto bh
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if du != dv {
		goto bi
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+36))
	m.StepsLeft = b - 1
	bb = m.T0[dx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	dy = base.B2i32(bb == -1)
	if U^dy == 0 {
		goto h
	}
	if bb == -1 {
		goto bj
	}
	bc = g
bk:
	H = bc
w:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bd == dz {
		goto bl
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = dD
bm:
	if (be|32)&255 != 120 {
		goto bn
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bf == dE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bf + 1
	p = j
	q = H
	k = T
	r = n
	goto a
ae:
	if y == 16 {
		goto ba
	}
	p = d
	q = g
	k = y
	r = n
	goto a
af:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+36))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aP = cT
	goto ag
ah:
	p = d
	q = g
	k = 10
	r = n
	goto a
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+40))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = cY
	aU = cZ
	goto aj
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+36))
	m.StepsLeft = b - 1
	aV = m.T0[c1].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c2 = base.B2i32(aV == -1)
	if aV == -1 {
		goto bp
	}
	aW = d
bq:
	S = c2
	i = aW
	goto al
bp:
	aW = 0
	goto bq
am:
	if S != 0 {
		goto g
	}
	G = 0
	goto p
an:
	if S != 0 {
		G = g
		goto p
	}
	goto g
ao:
	aY = 0
	goto ap
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	a0 = db
	goto ar
as:
	p = i
	q = G
	k = 8
	r = 1
	goto a
at:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+40))
	m.StepsLeft = b - 1
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	p = i
	q = G
	k = 16
	r = n
	goto a
bb:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	a3 = dk
	goto bc
bd:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+40))
	m.StepsLeft = b - 1
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = dp
	a8 = dq
	goto be
bf:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+36))
	m.StepsLeft = b - 1
	a9 = m.T0[ds].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dt = base.B2i32(a9 == -1)
	if a9 == -1 {
		goto br
	}
	ba = d
bs:
	U = dt
	j = ba
	goto bg
br:
	ba = 0
	goto bs
bh:
	if U != 0 {
		goto h
	}
	H = 0
	goto w
bi:
	if U != 0 {
		H = g
		goto w
	}
	goto h
bj:
	bc = 0
	goto bk
bl:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+36))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	be = dC
	goto bm
bn:
	p = j
	q = H
	k = T
	r = 1
	goto a
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+40))
	m.StepsLeft = b - 1
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	p = j
	q = H
	k = T
	r = n
	goto a
av:
	L = 1
	h = 0
	goto q
aw:
	L = 0
	h = u
	goto q
ax:
	bi = 0
	goto ay
az:
	bj = 0
	if L != 0 {
		t = bj
		goto c
	}
	N = bj
	goto r
aA:
	if L != 0 {
		N = s
		goto r
	}
	t = s
	goto c
aB:
	ad = 0
	goto aC
s:
	v = 1
	B = 3
	x = 2
	bq = 4
	br = 12
	bs = 8
	bt = base.B2i32(e == 0)
	bu = bt | bt<<(uint(v)%32)
	bv = bu << (uint(x) % 32)
	bw = base.B2i32(e == 49)<<(uint(v)%32) | base.B2i32(e == 48) | (base.B2i32(e == 51)<<(uint(B)%32) | base.B2i32(e == 50)<<(uint(x)%32)) | (base.B2i32(e == 53)<<(uint(v)%32)|base.B2i32(e == 52)|(base.B2i32(e == 55)<<(uint(B)%32)|base.B2i32(e == 54)<<(uint(x)%32)))<<(uint(bq)%32) | ((base.B2i32(e == 100)<<(uint(v)%32)|base.B2i32(e == 99)|(base.B2i32(e == 102)<<(uint(B)%32)|base.B2i32(e == 101)<<(uint(x)%32)))<<(uint(br)%32) | (base.B2i32(e == 57)<<(uint(v)%32)|base.B2i32(e == 56)|(base.B2i32(e == 98)<<(uint(B)%32)|base.B2i32(e == 97)<<(uint(x)%32)))<<(uint(bs)%32)) | (base.B2i32(e == 66)<<(uint(v)%32)|base.B2i32(e == 65)|(base.B2i32(e == 68)<<(uint(B)%32)|base.B2i32(e == 67)<<(uint(x)%32))|(base.B2i32(e == 70)<<(uint(v)%32)|base.B2i32(e == 69)|(base.B2i32(e == 88)<<(uint(B)%32)|base.B2i32(e == 120)<<(uint(x)%32)))<<(uint(bq)%32)|((bu|bv)<<(uint(br)%32)|(base.B2i32(e == 45)<<(uint(v)%32)|base.B2i32(e == 43)|bv)<<(uint(bs)%32)))<<16
	if bw != 0 {
		goto bt
	}
	C = 26
bu:
	if 21 < uint32(C) {
		t = N
		goto c
	}
	if 15 < uint32(C) {
		goto bv
	}
	bx = C
bw:
	if k == 16 {
		goto bx
	}
	ae = C
by:
	if k <= ae {
		t = N
		goto c
	}
	bY = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(A)
	by = base.I32_wrap_i64(bY)
	if base.B2i32(int64(uint64(bY)>>32) == 0) == 0 {
		goto bz
	}
	an = base.I64_extend_i32_s(ae) + base.I64_extend_i32_u(by)
	bZ = 31
	b0 = an << (uint(bZ) % 64) >> (uint(bZ) % 64)
	bz = base.B2i32(b0 != an) | base.B2i32(b0 < 0)
	bA = base.I32_wrap_i64(an)
bA:
	bB = 1
	af = l
	ag = bA
	ah = I + bB
	ai = 1
	aj = bz | K&bB
	goto t
aD:
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+36))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bm = dV
	goto aE
aF:
	bp = dX
	goto aG
bt:
	C = base.I32_ctz(bw | 67108864)
	goto bu
bv:
	bx = C - 6
	goto bw
bx:
	ae = bx
	goto by
bz:
	bz = 1
	bA = by
	goto bA
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+40))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	goto aI
aL:
	d2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = d2 | 4
	bE = 0 - J
	goto aO
aM:
	bD = 0 - A
	goto aN
aP:
	bG = bF
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+183)))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bJ = l + 4
	al = bJ
	bK = bJ - c
	bL = d4
	V = d3
	goto aS
aT:
	bM = bL
	goto aU
aV:
	W = O
	X = c
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(X)))
	d6 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = d6
	*(*int32)(unsafe.Add(a, uint32(W))) = d5
	bN = 4
	bO = X + bN
	bP = W - bN
	if uint32(bO) < uint32(bP) {
		W = bP
		X = bO
		goto bB
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+183)))
	P = d7
	goto aW
aX:
	Y = d8
	goto aY
aZ:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.I32_extend8_s(P) < 0 {
		goto bC
	}
	bQ = P & 255
bD:
	am = c
	Z = Y
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((bR-1)&255) <= 125 {
		goto bF
	}
bG:
	bS = Z + base.B2i32(1 < Y+bQ-Z)
	bT = am + 4
	if uint32(bT) < uint32(O) {
		am = bT
		Z = bS
		goto bE
	}
	bU = bS
	goto a0
bC:
	bQ = ea
	goto bD
bF:
	eb = *(*int32)(unsafe.Add(a, uint32(am)))
	if eb != bR {
		goto a1
	}
	goto bG
a2:
	Q = 1
	D = 0
	goto u
a3:
	Q = 0
	D = h
	goto u
a4:
	bX = 0
	goto a5
a6:
	if Q != 0 {
		goto v
	}
	w = D
	goto b
a7:
	if Q == 0 {
		goto v
	}
	w = D
	goto b
aJ:
	et = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
	goto aK
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, b1, c, b2, ao, y, b3, ap, b4, b5, b6, aq, b7, ar, E, b8 int32
	var b9, as, ca, cb, cc, cd, ce, cf, at, cg, au, f, F, ch, ci, cj int32
	var ck, av, cl, aw, o, cm, ax, ay, z, az, cn, co, cp, cq, cr, aA int32
	var aB, aC, cs, ct, cu, cv, aa, cw, aD, aE, ab, aF, cx, cy, cz, cA int32
	var cB, aG, aH, aI, aJ, cC, cD, cE, cF, ac, cG, cH, cI, cJ, aK, cK int32
	var aL, d, R, cL, cM, cN, cO, aM, cP, aN, g, aO, cQ, cR, cS, cT int32
	var cU, aP, aQ, aR, cV, cW, cX, cY, cZ, aS, aT, aU, c0, c1, aV, c2 int32
	var aW, i, S, c3, c4, c5, c6, aX, c7, aY, G, aZ, c8, c9, da, db int32
	var dc, a0, a1, dd, de, df, dg, a2, dh, di, dj, dk, dl, a3, T, a4 int32
	var a5, dm, dn, do, dp, dq, a6, a7, a8, dr, ds, a9, dt, ba, j, U int32
	var du, dv, dw, dx, bb, dy, bc, H, bd, dz, dA, dB, dC, dD, be, bf int32
	var dE, dF, dG, dH, p, q, k, r, bg, u, s, l, A, I, J, K int32
	var dI, dJ, dK, dL, bh, dM, bi, h, L, bj, dN, dO, dP, dQ, bk, dR int32
	var ad, N, bl, dS, dT, dU, dV, dW, bm, bn, e, dX, bo, bp, v, B int32
	var x, bq, br, bs, bt, bu, bv, bw, C, bx, ae, by, bz, bA, bB, af int32
	var ag, ah, ai, aj, bC, dY, dZ, d0, d1, t, d2, bD, bE, bF, ak, bG int32
	var bH, bI, d3, d4, bJ, bK, al, V, bL, bM, O, W, X, d5, d6, bN int32
	var bO, bP, d7, P, d8, d9, Y, ea, bQ, Z, am, bR, eb, bS, bT, bU int32
	var bV, ec, ed, ee, ef, eg, bW, eh, bX, D, Q, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, w, es, et int32
	var bY, an, bZ, b0 int64
	_, _, _, _, _, _, _, _, _ = b3, cv, cF, cX, dg, do, dH, d1, d9
	n = 0
	b1 = m.G0
	c = b1 - 192
	m.G0 = c
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ao = b2 & 74
	switch ao {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7:
		goto y
	case 8:
		goto z
	default:
	}
	if ao == 64 {
		y = 8
		goto d
	}
y:
	y = 10
d:
	m.StepsLeft = b - 1
	b3 = Fn805(m, c+184, l2+28)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b4 = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = b4
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if b5 != -1 {
		goto A
	}
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = b6 - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32((b7-ar)>>2) <= uint32(aq) {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(ar+aq<<2)))
	if E == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn806(m, c+184)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	m.StepsLeft = b - 1
	as = m.T0[b9].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = b - 1
	m.T0[cb].(func(*base.Module, int32, int32))(m, c+172, E)
	a = m.M
	b = m.StepsLeft
	if l0 == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cc != cd {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+36))
	m.StepsLeft = b - 1
	at = m.T0[cf].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	cg = base.B2i32(at == -1)
	if at == -1 {
		goto E
	}
	au = l0
F:
	f = au
	F = cg
k:
	if l1 == 0 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ch != ci {
		goto H
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+36))
	m.StepsLeft = b - 1
	av = m.T0[ck].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	cl = base.B2i32(av == -1)
	if F == cl {
		goto e
	}
	if av == -1 {
		goto I
	}
	aw = l1
J:
	o = aw
l:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if ax < 0 {
		goto K
	}
	ay = ax
L:
	if ay == 0 {
		ab = c
		goto m
	}
	z = c
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if az == cn {
		goto N
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = cr
O:
	aB = 255
	if aA&aB != as&aB {
		ab = z
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aC == cs {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC + 1
Q:
	if z-c <= 159 {
		goto R
	}
	aa = z
S:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if aD < 0 {
		goto T
	}
	aE = aD
U:
	if aE != 0 {
		z = aa
		goto M
	}
	ab = aa
m:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aF == cx {
		goto V
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = cB
W:
	aH = aG & 255
	switch aH - 43 {
	case 0, 2:
		goto X
	default:
		ac = n
	}
n:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cG == cH {
		goto Y
	}
	d = f
	R = 0
Z:
	if o == 0 {
		goto aa
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cL != cM {
		goto ab
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+36))
	m.StepsLeft = b - 1
	aM = m.T0[cO].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	cP = base.B2i32(aM == -1)
	if R^cP == 0 {
		goto f
	}
	if aM == -1 {
		goto ac
	}
	aN = o
ad:
	g = aN
o:
	if y != 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aO == cQ {
		goto af
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = cU
ag:
	if aP&255 != 48 {
		goto ah
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aQ == aR {
		goto ai
	}
	aS = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	aT = aR
	aU = aS
aj:
	if aT == aU {
		goto ak
	}
	i = d
	S = 0
al:
	if g == 0 {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c3 != c4 {
		goto an
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+36))
	m.StepsLeft = b - 1
	aX = m.T0[c6].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	c7 = base.B2i32(aX == -1)
	if S == c7 {
		goto g
	}
	if aX == -1 {
		goto ao
	}
	aY = g
ap:
	G = aY
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aZ == c8 {
		goto aq
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = dc
ar:
	if (a0|32)&255 != 120 {
		goto as
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a1 == dd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1 + 1
	p = i
	q = G
	k = 16
	r = n
a:
	bg = 0
	u = p
	s = q
	l = ab
	A = bg
	I = bg
	J = r
	K = n
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto av
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if dI != dJ {
		goto aw
	}
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+36))
	m.StepsLeft = b - 1
	bh = m.T0[dL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	dM = base.B2i32(bh == -1)
	if bh == -1 {
		goto ax
	}
	bi = u
ay:
	h = bi
	L = dM
q:
	if s == 0 {
		goto az
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dN != dO {
		goto aA
	}
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	m.StepsLeft = b - 1
	bk = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	dR = base.B2i32(bk == -1)
	if bk == -1 {
		goto aB
	}
	ad = s
aC:
	if L == dR {
		t = ad
		goto c
	}
	N = ad
r:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bl == dS {
		goto aD
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = dW
aE:
	bn = 255
	e = bm & bn
	if e != as&bn {
		goto s
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if bo < 0 {
		goto aF
	}
	bp = bo
aG:
	if bp == 0 {
		goto s
	}
	if 159 < l-c {
		af = l
		ag = A
		ah = I
		ai = J
		aj = K
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	af = l + 4
	ag = A
	ah = 0
	ai = J
	aj = K
t:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bC == dY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bC + 1
aI:
	u = h
	s = N
	l = af
	A = ag
	I = ah
	J = ai
	K = aj
	goto au
x:
	y = 0
	goto d
z:
	y = 16
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+172, 186)
	a = m.M
	b = m.StepsLeft
	goto B
b:
	es = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if es < 0 {
		goto aJ
	}
aK:
	m.G0 = c + 192
	m.StepsLeft = b
	return w
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	er = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = er | 6
	w = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = eq | 6
	w = d
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ep | 2
	w = i
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = eo | 2
	w = j
	goto b
c:
	if (J^-1|K)&1 != 0 {
		goto aL
	}
	if ac != 0 {
		goto aM
	}
	bD = A
aN:
	bE = bD
aO:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c)+183)))
	if ak < 0 {
		goto aP
	}
	bG = ak
aQ:
	bH = 0
	bI = l - c
	if base.B2i32(bG == bH)|base.B2i32(159 < bI) == bH {
		goto aR
	}
	bK = bI
	al = l
	V = ak
	bL = bF
aS:
	if base.I32_extend8_s(V) < 0 {
		goto aT
	}
	bM = V
aU:
	if base.B2i32(bM == 0)|base.B2i32(bK < 5) != 0 {
		goto i
	}
	O = al - 4
	if base.B2i32(c == al)|base.B2i32(uint32(O) <= uint32(c)) == 0 {
		goto aV
	}
	P = V
aW:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	d9 = base.B2i32(base.I32_extend8_s(P) < 0)
	if base.I32_extend8_s(P) < 0 {
		goto aX
	}
	Y = c + 172
aY:
	if uint32(c) < uint32(O) {
		goto aZ
	}
	bU = Y
a0:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if 125 < uint32((bV-1)&255) {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(ec-1) < uint32(bV) {
		goto i
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 4
i:
	if h == 0 {
		goto a2
	}
	ed = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ed != ee {
		goto a3
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+36))
	m.StepsLeft = b - 1
	bW = m.T0[eg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	eh = base.B2i32(bW == -1)
	if bW == -1 {
		goto a4
	}
	bX = h
a5:
	D = bX
	Q = eh
u:
	if t == 0 {
		goto a6
	}
	ei = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if ei != ej {
		goto a7
	}
	ek = *(*int32)(unsafe.Add(a, uint32(t)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+36))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	if Q^base.B2i32(em == -1) != 0 {
		w = D
		goto b
	}
v:
	en = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = en | 2
	w = D
	goto b
j:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	f = 0
	F = 1
	goto k
D:
	f = l0
	F = 0
	goto k
E:
	au = 0
	goto F
G:
	if F != 0 {
		goto e
	}
	o = 0
	goto l
H:
	if F != 0 {
		o = l1
		goto l
	}
	goto e
I:
	aw = 0
	goto J
K:
	ay = cm
	goto L
N:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+36))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aA = cq
	goto O
P:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+40))
	m.StepsLeft = b - 1
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	aa = z + 4
	goto S
T:
	aE = cw
	goto U
V:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+36))
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aG = cA
	goto W
X:
	aI = base.B2i32(aH == 45)
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aJ != cC {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ + 1
		ac = aI
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ac = aI
	goto n
Y:
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+36))
	m.StepsLeft = b - 1
	aK = m.T0[cJ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	cK = base.B2i32(aK == -1)
	if aK == -1 {
		goto a8
	}
	aL = f
a9:
	d = aL
	R = cK
	goto Z
a8:
	aL = 0
	goto a9
aa:
	if R != 0 {
		goto f
	}
	g = 0
	goto o
ab:
	if R != 0 {
		g = o
		goto o
	}
	goto f
ac:
	aN = 0
	goto ad
ba:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a2 == dh {
		goto bb
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = dl
bc:
	T = 16
	if a3&255 != 48 {
		p = d
		q = g
		k = T
		r = n
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a4 == a5 {
		goto bd
	}
	a6 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6
	a7 = a5
	a8 = a6
be:
	if a7 == a8 {
		goto bf
	}
	j = d
	U = 0
bg:
	if g == 0 {
		goto bh
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if du != dv {
		goto bi
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+36))
	m.StepsLeft = b - 1
	bb = m.T0[dx].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	dy = base.B2i32(bb == -1)
	if U^dy == 0 {
		goto h
	}
	if bb == -1 {
		goto bj
	}
	bc = g
bk:
	H = bc
w:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bd == dz {
		goto bl
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = dD
bm:
	if (be|32)&255 != 120 {
		goto bn
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bf == dE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bf + 1
	p = j
	q = H
	k = T
	r = n
	goto a
ae:
	if y == 16 {
		goto ba
	}
	p = d
	q = g
	k = y
	r = n
	goto a
af:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+36))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aP = cT
	goto ag
ah:
	p = d
	q = g
	k = 10
	r = n
	goto a
ai:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+40))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = cY
	aU = cZ
	goto aj
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+36))
	m.StepsLeft = b - 1
	aV = m.T0[c1].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c2 = base.B2i32(aV == -1)
	if aV == -1 {
		goto bp
	}
	aW = d
bq:
	i = aW
	S = c2
	goto al
bp:
	aW = 0
	goto bq
am:
	if S != 0 {
		goto g
	}
	G = 0
	goto p
an:
	if S != 0 {
		G = g
		goto p
	}
	goto g
ao:
	aY = 0
	goto ap
aq:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	a0 = db
	goto ar
as:
	p = i
	q = G
	k = 8
	r = 1
	goto a
at:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+40))
	m.StepsLeft = b - 1
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	p = i
	q = G
	k = 16
	r = n
	goto a
bb:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	a3 = dk
	goto bc
bd:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+40))
	m.StepsLeft = b - 1
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = dp
	a8 = dq
	goto be
bf:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+36))
	m.StepsLeft = b - 1
	a9 = m.T0[ds].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dt = base.B2i32(a9 == -1)
	if a9 == -1 {
		goto br
	}
	ba = d
bs:
	j = ba
	U = dt
	goto bg
br:
	ba = 0
	goto bs
bh:
	if U != 0 {
		goto h
	}
	H = 0
	goto w
bi:
	if U != 0 {
		H = g
		goto w
	}
	goto h
bj:
	bc = 0
	goto bk
bl:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+36))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	be = dC
	goto bm
bn:
	p = j
	q = H
	k = T
	r = 1
	goto a
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+40))
	m.StepsLeft = b - 1
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	p = j
	q = H
	k = T
	r = n
	goto a
av:
	h = 0
	L = 1
	goto q
aw:
	h = u
	L = 0
	goto q
ax:
	bi = 0
	goto ay
az:
	bj = 0
	if L != 0 {
		t = bj
		goto c
	}
	N = bj
	goto r
aA:
	if L != 0 {
		N = s
		goto r
	}
	t = s
	goto c
aB:
	ad = 0
	goto aC
s:
	v = 1
	B = 3
	x = 2
	bq = 4
	br = 12
	bs = 8
	bt = base.B2i32(e == 0)
	bu = bt | bt<<(uint(v)%32)
	bv = bu << (uint(x) % 32)
	bw = base.B2i32(e == 49)<<(uint(v)%32) | base.B2i32(e == 48) | (base.B2i32(e == 51)<<(uint(B)%32) | base.B2i32(e == 50)<<(uint(x)%32)) | (base.B2i32(e == 53)<<(uint(v)%32)|base.B2i32(e == 52)|(base.B2i32(e == 55)<<(uint(B)%32)|base.B2i32(e == 54)<<(uint(x)%32)))<<(uint(bq)%32) | ((base.B2i32(e == 100)<<(uint(v)%32)|base.B2i32(e == 99)|(base.B2i32(e == 102)<<(uint(B)%32)|base.B2i32(e == 101)<<(uint(x)%32)))<<(uint(br)%32) | (base.B2i32(e == 57)<<(uint(v)%32)|base.B2i32(e == 56)|(base.B2i32(e == 98)<<(uint(B)%32)|base.B2i32(e == 97)<<(uint(x)%32)))<<(uint(bs)%32)) | (base.B2i32(e == 66)<<(uint(v)%32)|base.B2i32(e == 65)|(base.B2i32(e == 68)<<(uint(B)%32)|base.B2i32(e == 67)<<(uint(x)%32))|(base.B2i32(e == 70)<<(uint(v)%32)|base.B2i32(e == 69)|(base.B2i32(e == 88)<<(uint(B)%32)|base.B2i32(e == 120)<<(uint(x)%32)))<<(uint(bq)%32)|((bu|bv)<<(uint(br)%32)|(base.B2i32(e == 45)<<(uint(v)%32)|base.B2i32(e == 43)|bv)<<(uint(bs)%32)))<<16
	if bw != 0 {
		goto bt
	}
	C = 26
bu:
	if 21 < uint32(C) {
		t = N
		goto c
	}
	if 15 < uint32(C) {
		goto bv
	}
	bx = C
bw:
	if k == 16 {
		goto bx
	}
	ae = C
by:
	if k <= ae {
		t = N
		goto c
	}
	bY = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(A)
	by = base.I32_wrap_i64(bY)
	if base.B2i32(int64(uint64(bY)>>32) == 0) == 0 {
		goto bz
	}
	an = base.I64_extend_i32_s(ae) + base.I64_extend_i32_u(by)
	bZ = 31
	b0 = an << (uint(bZ) % 64) >> (uint(bZ) % 64)
	bz = base.B2i32(b0 != an) | base.B2i32(b0 < 0)
	bA = base.I32_wrap_i64(an)
bA:
	bB = 1
	af = l
	ag = bA
	ah = I + bB
	ai = 1
	aj = bz | K&bB
	goto t
aD:
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+36))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bm = dV
	goto aE
aF:
	bp = dX
	goto aG
bt:
	C = base.I32_ctz(bw | 67108864)
	goto bu
bv:
	bx = C - 6
	goto bw
bx:
	ae = bx
	goto by
bz:
	bz = 1
	bA = by
	goto bA
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+40))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	goto aI
aL:
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = d2 | 4
	bE = 0 - J
	goto aO
aM:
	bD = 0 - A
	goto aN
aP:
	bG = bF
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+183)))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	bJ = l + 4
	bK = bJ - c
	al = bJ
	V = d3
	bL = d4
	goto aS
aT:
	bM = bL
	goto aU
aV:
	W = c
	X = O
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	*(*int32)(unsafe.Add(a, uint32(X))) = d5
	bN = 4
	bO = W + bN
	bP = X - bN
	if uint32(bO) < uint32(bP) {
		W = bO
		X = bP
		goto bB
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+183)))
	P = d7
	goto aW
aX:
	Y = d8
	goto aY
aZ:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.I32_extend8_s(P) < 0 {
		goto bC
	}
	bQ = P & 255
bD:
	Z = Y
	am = c
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((bR-1)&255) <= 125 {
		goto bF
	}
bG:
	bS = Z + base.B2i32(1 < Y+bQ-Z)
	bT = am + 4
	if uint32(bT) < uint32(O) {
		Z = bS
		am = bT
		goto bE
	}
	bU = bS
	goto a0
bC:
	bQ = ea
	goto bD
bF:
	eb = *(*int32)(unsafe.Add(a, uint32(am)))
	if eb != bR {
		goto a1
	}
	goto bG
a2:
	D = 0
	Q = 1
	goto u
a3:
	D = h
	Q = 0
	goto u
a4:
	bX = 0
	goto a5
a6:
	if Q != 0 {
		goto v
	}
	w = D
	goto b
a7:
	if Q == 0 {
		goto v
	}
	w = D
	goto b
aJ:
	et = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
	goto aK
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, b8, d, b9, aE, t, ca, aF, cb, cc, cd, aG, ce, aH, x, cf int32
	var cg, aI, ch, ci, h, aJ, cj, ck, cl, cm, cn, V, co, aK, W, c int32
	var aL, aM, cp, cq, cr, cs, ct, X, cu, aN, l, cv, aO, aP, u, aQ int32
	var cw, cx, cy, cz, cA, aR, aS, cB, cC, cD, cE, Y, cF, aT, aU, Z int32
	var aV, cG, cH, cI, cJ, cK, y, aW, aX, aY, aZ, cL, cM, cN, cO, H int32
	var a0, cP, cQ, cR, cS, cT, I, a1, cU, e, a2, cV, cW, cX, cY, cZ int32
	var aa, ab, c0, a3, g, a4, c1, c2, c3, c4, c5, a5, c6, a6, a7, c7 int32
	var c8, c9, da, db, a8, ac, a9, dc, dd, de, df, J, ba, dg, n, bb int32
	var dh, di, dj, dk, dl, ad, ae, dm, bc, af, bd, dn, do, dp, dq, dr int32
	var ag, ds, dt, be, du, dv, dw, dx, bf, dy, dz, dA, dB, dC, bg, bh int32
	var dD, bi, bj, bk, dE, dF, dG, dH, dI, bl, ah, bm, dJ, dK, dL, dM int32
	var K, bn, dN, o, bo, dO, dP, dQ, dR, dS, ai, aj, dT, bp, bq, br int32
	var dU, dV, dW, dX, dY, ak, dZ, d0, bs, d1, d2, d3, d4, bt, z, A int32
	var p, B, bu, i, j, q, r, C, L, D, bv, d5, d6, d7, d8, d9 int32
	var al, ea, bw, am, f, an, bx, eb, ec, ed, ee, ef, ao, eg, ap, N int32
	var by, eh, ei, ej, ek, el, aq, em, bz, bA, O, bB, en, bC, ar, bD int32
	var E, bE, as, bF, bG, bH, bI, at, au, av, aw, ax, bJ, eo, ep, eq int32
	var er, k, es, et, bK, eu, ev, v, bL, ay, bM, bN, bO, ew, ex, bP int32
	var az, P, bQ, bR, F, Q, R, ey, ez, bS, bT, bU, eA, G, eB, eC int32
	var S, eD, bV, T, aA, bW, eE, bX, bY, bZ, b0, eF, b1, eG, eH, eI int32
	var eJ, eK, aB, eL, b2, aC, U, b3, eM, eN, eO, eP, eQ, b4, eR, eS int32
	var eT, eU, eV, s, eW, eX int32
	var b5, aD, b6, b7 int64
	_, _, _, _, _, _, _, _, _ = ca, cE, cO, c9, dx, dG, d4, er, eC
	w = 0
	b8 = m.G0
	d = b8 - 288
	m.G0 = d
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aE = b9 & 74
	switch aE {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7:
		goto t
	case 8:
		goto u
	default:
	}
	if aE == 64 {
		t = 8
		goto e
	}
t:
	t = 10
e:
	m.StepsLeft = b - 1
	ca = Fn805(m, d+284, l3+28)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(d)+284))
	cb = 25946992
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = cb
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if cc != -1 {
		goto v
	}
w:
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = cd - 1
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32((ce-aH)>>2) <= uint32(aG) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(aH+aG<<2)))
	if x == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn806(m, d+284)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	m.StepsLeft = b - 1
	aI = m.T0[cg].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32, int32))(m, d+272, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn717(m, l3, d+160)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aJ == cj {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	V = cn
z:
	co = base.B2i32(V == -1)
	if V == -1 {
		goto A
	}
	aK = l1
B:
	W = co
	c = aK
C:
	if l2 == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aM == cp {
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aM)))
	X = ct
F:
	cu = base.B2i32(X == -1)
	if W == cu {
		goto h
	}
	if X == -1 {
		goto G
	}
	aN = l2
H:
	l = aN
I:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+276))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if aO < 0 {
		goto J
	}
	aP = aO
K:
	if aP == 0 {
		Z = d
		goto i
	}
	u = d
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aQ == cw {
		goto M
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cA
N:
	if aR != aI {
		Z = u
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aS == cB {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS + 4
P:
	if u-d <= 159 {
		goto Q
	}
	Y = u
R:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+276))
	aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if aT < 0 {
		goto S
	}
	aU = aT
T:
	if aU != 0 {
		u = Y
		goto L
	}
	Z = Y
i:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aV == cG {
		goto U
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aV)))
	y = cK
V:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+96))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if base.B2i32(y != aW)&base.B2i32(aX != y) != 0 {
		H = w
		goto j
	}
	aY = base.B2i32(y == aX) | base.B2i32(y != aW)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aZ == cL {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ + 4
	H = aY
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a0 == cP {
		goto X
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a0)))
	I = cT
Y:
	a1 = 0
	cU = base.B2i32(I == -1)
	if I == -1 {
		goto Z
	}
	e = c
aa:
	if l == 0 {
		goto ab
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a2 == cV {
		goto ac
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	aa = cZ
ad:
	ab = -1
	c0 = base.B2i32(aa == ab)
	if c0^base.B2i32(I == ab) == 0 {
		goto k
	}
	if aa == ab {
		goto ae
	}
	a3 = l
af:
	g = a3
ag:
	if t != 0 {
		goto ah
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a4 == c1 {
		goto ai
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = c5
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5 != c6 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a6 == a7 {
		goto al
	}
	a8 = a6 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a8
	ac = a8
	a9 = a7
am:
	if ac == a9 {
		goto an
	}
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	J = df
ao:
	ba = 0
	dg = base.B2i32(J == -1)
	if J == -1 {
		goto ap
	}
	n = e
aq:
	if g == 0 {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bb == dh {
		goto as
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = dl
at:
	ae = -1
	dm = base.B2i32(ad == ae)
	if dm == base.B2i32(J == ae) {
		goto l
	}
	if ad == ae {
		goto au
	}
	bc = g
av:
	af = bc
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bd == dn {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = dr
ay:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ag == ds {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ag == dt {
		goto m
	}
	z = af
	A = e
	p = 8
	B = 1
c:
	bu = 0
	i = Z
	j = bu
	q = z
	r = A
	C = bu
	L = B
	D = w
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bv == d5 {
		goto aB
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	al = d9
aC:
	ea = base.B2i32(al == -1)
	if al == -1 {
		goto aD
	}
	bw = r
aE:
	am = ea
	f = bw
aF:
	if q == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bx == eb {
		goto aH
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bx)))
	ao = ef
aI:
	eg = base.B2i32(ao == -1)
	if ao == -1 {
		goto aJ
	}
	ap = q
aK:
	if am == eg {
		k = ap
		goto d
	}
	N = ap
aL:
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if by == eh {
		goto aM
	}
	el = *(*int32)(unsafe.Add(a, uint32(by)))
	aq = el
aN:
	if aI != aq {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+276))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if bz < 0 {
		goto aO
	}
	bA = bz
aP:
	if bA == 0 {
		goto n
	}
	if 159 < i-d {
		at = i
		au = j
		av = C
		aw = L
		ax = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	at = i + 4
	au = j
	av = 0
	aw = L
	ax = D
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bJ == eo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bJ + 4
aR:
	i = at
	j = au
	q = N
	r = f
	C = av
	L = aw
	D = ax
	goto az
s:
	t = 0
	goto e
u:
	t = 16
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 272
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d
	m.StepsLeft = b - 1
	Fn605(m, 25946992, d+160, 186)
	a = m.M
	b = m.StepsLeft
	goto w
a:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if eW < 0 {
		goto aS
	}
aT:
	m.G0 = d + 288
	m.StepsLeft = b
	return s
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eV | 6
	s = c
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eU | 6
	s = e
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eT | 2
	s = n
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eS | 2
	s = o
	goto a
d:
	if L == 0 {
		goto aU
	}
	if D&1 != 0 {
		goto aV
	}
	if H == 0 {
		goto aW
	}
	if 2147483649 <= uint32(j) {
		goto aX
	}
	v = 0 - j
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = v
	bL = *(*int32)(unsafe.Add(a, uint32(d)+276))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d)+283)))
	if ay < 0 {
		goto aY
	}
	bM = ay
aZ:
	bN = i - d
	if base.B2i32(bM == 0)|base.B2i32(159 < bN) != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	bO = i + 4
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+283)))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+276))
	bP = bO - d
	az = bO
	P = ew
	bQ = ex
a1:
	if base.I32_extend8_s(P) < 0 {
		goto a2
	}
	bR = P
a3:
	if base.B2i32(bR == 0)|base.B2i32(bP < 5) != 0 {
		goto f
	}
	F = az - 4
	if base.B2i32(az == d)|base.B2i32(uint32(F) <= uint32(d)) == 0 {
		goto a4
	}
	G = P
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(d)+272))
	eC = base.B2i32(base.I32_extend8_s(G) < 0)
	if base.I32_extend8_s(G) < 0 {
		goto a6
	}
	S = d + 272
a7:
	if uint32(d) < uint32(F) {
		goto a8
	}
	bZ = S
a9:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if 125 < uint32((b0-1)&255) {
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(eF-1) < uint32(b0) {
		goto f
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
f:
	if f == 0 {
		goto bb
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == eG {
		goto bc
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b1)))
	aB = eK
bd:
	eL = base.B2i32(aB == -1)
	if aB == -1 {
		goto be
	}
	b2 = f
bf:
	aC = eL
	U = b2
bg:
	if k == 0 {
		goto bh
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b3 == eM {
		goto bi
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = eQ
bj:
	if aC^base.B2i32(b4 == -1) != 0 {
		s = U
		goto a
	}
bk:
	eR = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eR | 2
	s = U
	goto a
g:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	W = 1
	c = 0
	goto C
y:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+36))
	m.StepsLeft = b - 1
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	V = cm
	goto z
A:
	aK = 0
	goto B
D:
	aL = 0
	if W == aL {
		l = aL
		goto I
	}
	goto h
E:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+36))
	m.StepsLeft = b - 1
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	X = cs
	goto F
G:
	aN = 0
	goto H
J:
	aP = cv
	goto K
M:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aR = cz
	goto N
O:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	m.StepsLeft = b - 1
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	Y = u + 4
	goto R
S:
	aU = cF
	goto T
U:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+36))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	y = cJ
	goto V
W:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	m.StepsLeft = b - 1
	cO = m.T0[cN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	H = aY
	goto j
X:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	I = cS
	goto Y
Z:
	e = a1
	goto aa
ab:
	if cU == 0 {
		g = a1
		goto ag
	}
	goto k
ac:
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+36))
	m.StepsLeft = b - 1
	cY = m.T0[cX].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aa = cY
	goto ad
ae:
	a3 = 0
	goto af
bl:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bj == bk {
		goto bm
	}
	bl = bj + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bl
	ah = bl
	bm = bk
bn:
	if ah == bm {
		goto bo
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ah)))
	K = dM
bp:
	bn = 0
	dN = base.B2i32(K == -1)
	if K == -1 {
		goto bq
	}
	o = e
br:
	if g == 0 {
		goto bs
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bo == dO {
		goto bt
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bo)))
	ai = dS
bu:
	aj = -1
	dT = base.B2i32(ai == aj)
	if dT^base.B2i32(K == aj) == 0 {
		goto p
	}
	if ai == aj {
		goto bv
	}
	bp = g
bw:
	bq = bp
bx:
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if br == dU {
		goto by
	}
	dY = *(*int32)(unsafe.Add(a, uint32(br)))
	ak = dY
bz:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ak == dZ {
		goto q
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ak == d0 {
		goto q
	}
	bt = 1
bA:
	z = bq
	A = e
	p = bh
	B = bt
	goto c
r:
	z = g
	A = c
	p = bi
	B = w
	goto c
bB:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bf == dy {
		goto bC
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dC
bD:
	bh = 16
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg == dD {
		goto bl
	}
	bi = bh
	goto r
ah:
	if t == 16 {
		goto bB
	}
	z = g
	A = e
	p = t
	B = w
	goto c
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+36))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = c4
	goto aj
ak:
	bi = 10
	goto r
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+40))
	m.StepsLeft = b - 1
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(e)+16))
	db = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = db
	a9 = da
	goto am
an:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+36))
	m.StepsLeft = b - 1
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	J = de
	goto ao
ap:
	n = ba
	goto aq
ar:
	if dg == 0 {
		af = ba
		goto aw
	}
	goto l
as:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ad = dk
	goto at
au:
	bc = 0
	goto av
ax:
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+36))
	m.StepsLeft = b - 1
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ag = dq
	goto ay
m:
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	du = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if be == du {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = be + 4
bF:
	z = af
	A = e
	p = 16
	B = w
	goto c
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+40))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bF
bC:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+36))
	m.StepsLeft = b - 1
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bg = dB
	goto bD
bm:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+40))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = dI
	bm = dH
	goto bn
bo:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+36))
	m.StepsLeft = b - 1
	dL = m.T0[dK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	K = dL
	goto bp
bq:
	o = bn
	goto br
bs:
	if dN == 0 {
		bq = bn
		goto bx
	}
	goto p
bt:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ai = dR
	goto bu
bv:
	bp = 0
	goto bw
by:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+36))
	m.StepsLeft = b - 1
	dX = m.T0[dW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ak = dX
	goto bz
q:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bs == d1 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bs + 4
bH:
	bt = 0
	goto bA
bG:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+40))
	m.StepsLeft = b - 1
	d4 = m.T0[d3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bH
aA:
	am = 1
	f = 0
	goto aF
aB:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+36))
	m.StepsLeft = b - 1
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	al = d8
	goto aC
aD:
	bw = 0
	goto aE
aG:
	an = 0
	if am == an {
		N = an
		goto aL
	}
	k = an
	goto d
aH:
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+36))
	m.StepsLeft = b - 1
	ee = m.T0[ed].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	ao = ee
	goto aI
aJ:
	ap = 0
	goto aK
n:
	O = h
	bB = 26
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	if aq == en {
		goto bJ
	}
	bC = bB - 1
	if bC != 0 {
		O = O + 4
		bB = bC
		goto bI
	}
	ar = 0
bK:
	if ar != 0 {
		goto bL
	}
	bD = h + 104
bM:
	E = (bD - h) >> 2
	if 21 < E {
		k = N
		goto d
	}
	if 15 < E {
		goto bN
	}
	bE = E
bO:
	if p == 16 {
		goto bP
	}
	as = E
bQ:
	if p <= as {
		k = N
		goto d
	}
	b5 = base.I64_extend_i32_u(p) * base.I64_extend_i32_u(j)
	bF = base.I32_wrap_i64(b5)
	if base.B2i32(int64(uint64(b5)>>32) == 0) == 0 {
		goto bR
	}
	aD = base.I64_extend_i32_s(as) + base.I64_extend_i32_u(bF)
	b6 = 31
	b7 = aD << (uint(b6) % 64) >> (uint(b6) % 64)
	bG = base.B2i32(b7 != aD) | base.B2i32(b7 < 0)
	bH = base.I32_wrap_i64(aD)
bS:
	bI = 1
	at = i
	au = bH
	av = C + bI
	aw = 1
	ax = bG | D&bI
	goto o
aM:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+36))
	m.StepsLeft = b - 1
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aq = ek
	goto aN
aO:
	bA = em
	goto aP
bJ:
	ar = O
	goto bK
bL:
	bD = ar
	goto bM
bN:
	bE = E - 6
	goto bO
bP:
	as = bE
	goto bQ
bR:
	bG = 1
	bH = bF
	goto bS
aQ:
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+40))
	m.StepsLeft = b - 1
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto aR
aU:
	es = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = es | 4
	v = 0
	goto b
aV:
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = et | 4
	if H != 0 {
		goto bT
	}
	bK = 2147483647
bU:
	v = bK
	goto b
bT:
	bK = -2147483648
	goto bU
aW:
	if 0 <= j {
		v = j
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eu | 4
	v = 2147483647
	goto b
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ev | 4
	v = -2147483648
	goto b
aY:
	bM = bL
	goto aZ
a0:
	bP = bN
	az = i
	P = ay
	bQ = bL
	goto a1
a2:
	bR = bQ
	goto a3
a4:
	Q = d
	R = F
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Q)))
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ez
	*(*int32)(unsafe.Add(a, uint32(R))) = ey
	bS = 4
	bT = Q + bS
	bU = R - bS
	if uint32(bT) < uint32(bU) {
		Q = bT
		R = bU
		goto bV
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+283)))
	G = eA
	goto a5
a6:
	S = eB
	goto a7
a8:
	eD = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if base.I32_extend8_s(G) < 0 {
		goto bW
	}
	bV = G & 255
bX:
	T = S
	aA = d
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((bW-1)&255) <= 125 {
		goto bZ
	}
b0:
	bX = T + base.B2i32(1 < S+bV-T)
	bY = aA + 4
	if uint32(bY) < uint32(F) {
		T = bX
		aA = bY
		goto bY
	}
	bZ = bX
	goto a9
bW:
	bV = eD
	goto bX
bZ:
	eE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if eE != bW {
		goto ba
	}
	goto b0
bb:
	aC = 1
	U = 0
	goto bg
bc:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+36))
	m.StepsLeft = b - 1
	eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aB = eJ
	goto bd
be:
	b2 = 0
	goto bf
bh:
	if aC != 0 {
		goto bk
	}
	s = U
	goto a
bi:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+36))
	m.StepsLeft = b - 1
	eP = m.T0[eO].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	b4 = eP
	goto bj
aS:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+272))
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	goto aT
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, co, d, cp, aI, t, cq, aJ, cr, cs, ct, aK, cu, aL, v, cv int32
	var cw, aM, cx, cy, h, aN, cz, cA, cB, cC, cD, U, cE, aO, V, c int32
	var aP, aQ, cF, cG, cH, cI, cJ, W, cK, aR, l, cL, aS, aT, u, aU int32
	var cM, cN, cO, cP, cQ, aV, aW, cR, cS, cT, cU, X, cV, aX, aY, Y int32
	var aZ, cW, cX, cY, cZ, c0, w, a0, a1, a2, a3, c1, c2, c3, c4, Z int32
	var a4, c5, c6, c7, c8, c9, I, a5, da, e, a6, db, dc, dd, de, df int32
	var aa, ab, dg, a7, g, a8, dh, di, dj, dk, dl, a9, dm, ba, bb, dn int32
	var do, dp, dq, dr, bc, bd, ac, ds, dt, du, dv, J, be, dw, n, bf int32
	var dx, dy, dz, dA, dB, ad, ae, dC, bg, af, bh, dD, dE, dF, dG, dH int32
	var ag, dI, dJ, bi, dK, dL, dM, dN, bj, dO, dP, dQ, dR, dS, bk, bl int32
	var dT, bm, bn, bo, dU, dV, dW, dX, dY, bp, bq, ah, dZ, d0, d1, d2 int32
	var K, br, d3, o, bs, d4, d5, d6, d7, d8, ai, aj, d9, bt, bu, bv int32
	var ea, eb, ec, ed, ee, ak, ef, eg, bw, eh, ei, ej, ek, bx, x, y int32
	var p, z, by, A, q, r, i, B, C, bz, el, em, en, eo, ep, al int32
	var eq, bA, am, f, an, bB, er, es, et, eu, ev, ao, ew, ap, L, bC int32
	var ex, ey, ez, eA, eB, aq, eC, bD, bE, N, bF, eD, bG, ar, bH, D int32
	var bI, as, bJ, bK, at, au, av, aw, bL, eE, eF, eG, eH, j, eI, bM int32
	var ax, bN, bO, bP, bQ, eJ, eK, bR, ay, O, bS, bT, az, E, P, Q int32
	var eL, eM, bU, bV, bW, eN, F, eO, eP, R, bX, eQ, bY, S, aA, bZ int32
	var eR, b0, b1, b2, b3, eS, b4, eT, eU, eV, eW, eX, aB, eY, b5, aC int32
	var T, b6, eZ, e0, e1, e2, e3, b7, e4, e5, e6, e7, e8, s, e9, fa int32
	var aD, k, b8, b9, ca, cb, cc, G, cd, ce, cf, aE, cg, aF, fb, aG int64
	var ch, ci, cj, ck, cl, aH, cm, cn int64
	_, _, _, _, _, _, _, _, _ = cq, cU, c4, dp, dN, dW, ek, eH, eP
	H = 0
	co = m.G0
	d = co - 304
	m.G0 = d
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aI = cp & 74
	switch aI {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7:
		goto s
	case 8:
		goto t
	default:
	}
	if aI == 64 {
		t = 8
		goto d
	}
s:
	t = 10
d:
	m.StepsLeft = b - 1
	cq = Fn805(m, d+300, l3+28)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+300))
	cr = 25946992
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = cr
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if cs != -1 {
		goto u
	}
v:
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = ct - 1
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32((cu-aL)>>2) <= uint32(aK) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(aL+aK<<2)))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn806(m, d+300)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	m.StepsLeft = b - 1
	aM = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	m.StepsLeft = b - 1
	m.T0[cy].(func(*base.Module, int32, int32))(m, d+288, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn717(m, l3, d+176)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aN == cz {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aN)))
	U = cD
y:
	cE = base.B2i32(U == -1)
	if U == -1 {
		goto z
	}
	aO = l1
A:
	V = cE
	c = aO
B:
	if l2 == 0 {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aQ == cF {
		goto D
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	W = cJ
E:
	cK = base.B2i32(W == -1)
	if V == cK {
		goto g
	}
	if W == -1 {
		goto F
	}
	aR = l2
G:
	l = aR
H:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+292))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if aS < 0 {
		goto I
	}
	aT = aS
J:
	if aT == 0 {
		goto K
	}
	u = d + 16
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aU == cM {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cQ
N:
	if aV != aM {
		Y = u
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aW == cR {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW + 4
P:
	if u-(d+16) <= 159 {
		goto Q
	}
	X = u
R:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+292))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if aX < 0 {
		goto S
	}
	aY = aX
T:
	if aY != 0 {
		u = X
		goto L
	}
	Y = X
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aZ == cW {
		goto U
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	w = c0
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+96))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if base.B2i32(w != a0)&base.B2i32(a1 != w) != 0 {
		Z = H
		goto i
	}
	a2 = base.B2i32(w == a1) | base.B2i32(w != a0)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a3 == c1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3 + 4
	Z = a2
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a4 == c5 {
		goto X
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	I = c9
Y:
	a5 = 0
	da = base.B2i32(I == -1)
	if I == -1 {
		goto Z
	}
	e = c
aa:
	if l == 0 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	db = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a6 == db {
		goto ac
	}
	df = *(*int32)(unsafe.Add(a, uint32(a6)))
	aa = df
ad:
	ab = -1
	dg = base.B2i32(aa == ab)
	if dg^base.B2i32(I == ab) == 0 {
		goto j
	}
	if aa == ab {
		goto ae
	}
	a7 = l
af:
	g = a7
ag:
	if t != 0 {
		goto ah
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a8 == dh {
		goto ai
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dl
aj:
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if a9 != dm {
		goto ak
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ba == bb {
		goto al
	}
	bc = ba + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bc
	bd = bb
	ac = bc
am:
	if bd == ac {
		goto an
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ac)))
	J = dv
ao:
	be = 0
	dw = base.B2i32(J == -1)
	if J == -1 {
		goto ap
	}
	n = e
aq:
	if g == 0 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bf == dx {
		goto as
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bf)))
	ad = dB
at:
	ae = -1
	dC = base.B2i32(ad == ae)
	if dC == base.B2i32(J == ae) {
		goto k
	}
	if ad == ae {
		goto au
	}
	bg = g
av:
	af = bg
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bh == dD {
		goto ax
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bh)))
	ag = dH
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ag == dI {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ag == dJ {
		goto l
	}
	x = af
	y = e
	p = 8
	z = 1
b:
	aD = base.I64_extend_i32_u(p)
	by = 0
	A = by
	q = x
	r = y
	i = Y
	B = by
	C = z
	k = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto aA
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	el = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bz == el {
		goto aB
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bz)))
	al = ep
aC:
	eq = base.B2i32(al == -1)
	if al == -1 {
		goto aD
	}
	bA = r
aE:
	am = eq
	f = bA
aF:
	if q == 0 {
		goto aG
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	er = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bB == er {
		goto aH
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bB)))
	ao = ev
aI:
	ew = base.B2i32(ao == -1)
	if ao == -1 {
		goto aJ
	}
	ap = q
aK:
	if am == ew {
		j = ap
		goto c
	}
	L = ap
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bC == ex {
		goto aM
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = eB
aN:
	if aM != aq {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+292))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if bD < 0 {
		goto aO
	}
	bE = bD
aP:
	if bE == 0 {
		goto m
	}
	if 159 < i-(d+16) {
		at = A
		au = i
		av = B
		aw = C
		aH = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	at = A
	au = i + 4
	av = 0
	aw = C
	aH = k
n:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bL == eE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bL + 4
aR:
	A = at
	q = L
	r = f
	i = au
	B = av
	C = aw
	k = aH
	goto az
r:
	t = 0
	goto d
t:
	t = 16
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 288
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d + 16
	m.StepsLeft = b - 1
	Fn605(m, 25946992, d+176, 186)
	a = m.M
	b = m.StepsLeft
	goto v
a:
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if e9 < 0 {
		goto aS
	}
aT:
	m.G0 = d + 304
	m.StepsLeft = b
	return s
g:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e8 | 6
	s = c
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e7 | 6
	s = e
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e6 | 2
	s = n
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e5 | 2
	s = o
	goto a
c:
	if (C^-1|A)&1 != 0 {
		goto aU
	}
	if Z != 0 {
		goto aV
	}
	cm = k
aW:
	cn = cm
aX:
	*(*int64)(unsafe.Add(a, uint32(l5))) = cn
	bM = *(*int32)(unsafe.Add(a, uint32(d)+292))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if ax < 0 {
		goto aY
	}
	bN = ax
aZ:
	bO = d + 16
	bP = i - bO
	if base.B2i32(bN == 0)|base.B2i32(159 < bP) != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	bQ = i + 4
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+299)))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+292))
	bR = bQ - bO
	ay = bQ
	O = eJ
	bS = eK
a1:
	if base.I32_extend8_s(O) < 0 {
		goto a2
	}
	bT = O
a3:
	if base.B2i32(bT == 0)|base.B2i32(bR < 5) != 0 {
		goto e
	}
	az = d + 16
	E = ay - 4
	if base.B2i32(az == ay)|base.B2i32(uint32(E) <= uint32(az)) == 0 {
		goto a4
	}
	F = O
a5:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+288))
	eP = base.B2i32(base.I32_extend8_s(F) < 0)
	if base.I32_extend8_s(F) < 0 {
		goto a6
	}
	R = d + 288
a7:
	bX = d + 16
	if uint32(bX) < uint32(E) {
		goto a8
	}
	b2 = R
a9:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if 125 < uint32((b3-1)&255) {
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(eS-1) < uint32(b3) {
		goto e
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
e:
	if f == 0 {
		goto bb
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b4 == eT {
		goto bc
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b4)))
	aB = eX
bd:
	eY = base.B2i32(aB == -1)
	if aB == -1 {
		goto be
	}
	b5 = f
bf:
	aC = eY
	T = b5
bg:
	if j == 0 {
		goto bh
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b6 == eZ {
		goto bi
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = e3
bj:
	if aC^base.B2i32(b7 == -1) != 0 {
		s = T
		goto a
	}
bk:
	e4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e4 | 2
	s = T
	goto a
f:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	V = 1
	c = 0
	goto B
x:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+36))
	m.StepsLeft = b - 1
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	U = cC
	goto y
z:
	aO = 0
	goto A
C:
	aP = 0
	if V == aP {
		l = aP
		goto H
	}
	goto g
D:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	W = cI
	goto E
F:
	aR = 0
	goto G
I:
	aT = cL
	goto J
K:
	Y = d + 16
	goto h
M:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+36))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aV = cP
	goto N
O:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	X = u + 4
	goto R
S:
	aY = cV
	goto T
U:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+36))
	m.StepsLeft = b - 1
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	w = cZ
	goto V
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	Z = a2
	goto i
X:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+36))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	I = c8
	goto Y
Z:
	e = a5
	goto aa
ab:
	if da == 0 {
		g = a5
		goto ag
	}
	goto j
ac:
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+36))
	m.StepsLeft = b - 1
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aa = de
	goto ad
ae:
	a7 = 0
	goto af
bl:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bn == bo {
		goto bm
	}
	bp = bn + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	bq = bo
	ah = bp
bn:
	if bq == ah {
		goto bo
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	K = d2
bp:
	br = 0
	d3 = base.B2i32(K == -1)
	if K == -1 {
		goto bq
	}
	o = e
br:
	if g == 0 {
		goto bs
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bs == d4 {
		goto bt
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	ai = d8
bu:
	aj = -1
	d9 = base.B2i32(ai == aj)
	if d9^base.B2i32(K == aj) == 0 {
		goto o
	}
	if ai == aj {
		goto bv
	}
	bt = g
bw:
	bu = bt
bx:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bv == ea {
		goto by
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bv)))
	ak = ee
bz:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ak == ef {
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ak == eg {
		goto p
	}
	bx = 1
bA:
	x = bu
	y = e
	p = bl
	z = bx
	goto b
q:
	x = g
	y = c
	p = bm
	z = H
	goto b
bB:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bj == dO {
		goto bC
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dS
bD:
	bl = 16
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bk == dT {
		goto bl
	}
	bm = bl
	goto q
ah:
	if t == 16 {
		goto bB
	}
	x = g
	y = e
	p = t
	z = H
	goto b
ai:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = dk
	goto aj
ak:
	bm = 10
	goto q
al:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+40))
	m.StepsLeft = b - 1
	dp = m.T0[do].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = dq
	ac = dr
	goto am
an:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+36))
	m.StepsLeft = b - 1
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	J = du
	goto ao
ap:
	n = be
	goto aq
ar:
	if dw == 0 {
		af = be
		goto aw
	}
	goto k
as:
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+36))
	m.StepsLeft = b - 1
	dA = m.T0[dz].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ad = dA
	goto at
au:
	bg = 0
	goto av
ax:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+36))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ag = dG
	goto ay
l:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bi == dK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bi + 4
bF:
	x = af
	y = e
	p = 16
	z = H
	goto b
bE:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+40))
	m.StepsLeft = b - 1
	dN = m.T0[dM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bF
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bk = dR
	goto bD
bm:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+40))
	m.StepsLeft = b - 1
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = dX
	ah = dY
	goto bn
bo:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+36))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	K = d1
	goto bp
bq:
	o = br
	goto br
bs:
	if d3 == 0 {
		bu = br
		goto bx
	}
	goto o
bt:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+36))
	m.StepsLeft = b - 1
	d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ai = d7
	goto bu
bv:
	bt = 0
	goto bw
by:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+36))
	m.StepsLeft = b - 1
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ak = ed
	goto bz
p:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bw == eh {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bw + 4
bH:
	bx = 0
	goto bA
bG:
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+40))
	m.StepsLeft = b - 1
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bH
aA:
	am = 1
	f = 0
	goto aF
aB:
	em = *(*int32)(unsafe.Add(a, uint32(r)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+36))
	m.StepsLeft = b - 1
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	al = eo
	goto aC
aD:
	bA = 0
	goto aE
aG:
	an = 0
	if am == an {
		L = an
		goto aL
	}
	j = an
	goto c
aH:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+36))
	m.StepsLeft = b - 1
	eu = m.T0[et].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	ao = eu
	goto aI
aJ:
	ap = 0
	goto aK
m:
	N = h
	bF = 26
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq == eD {
		goto bJ
	}
	bG = bF - 1
	if bG != 0 {
		N = N + 4
		bF = bG
		goto bI
	}
	ar = 0
bK:
	if ar != 0 {
		goto bL
	}
	bH = h + 104
bM:
	D = (bH - h) >> 2
	if 21 < D {
		j = L
		goto c
	}
	if 15 < D {
		goto bN
	}
	bI = D
bO:
	if p == 16 {
		goto bP
	}
	as = D
bQ:
	if p <= as {
		j = L
		goto c
	}
	b8 = 0
	b9 = 4294967295
	ca = k & b9
	cb = aD & b9
	cc = ca * cb
	G = 32
	cd = int64(uint64(k) >> (uint(G) % 64))
	ce = cb * cd
	cf = int64(uint64(aD) >> (uint(G) % 64))
	aE = ce + ca*cf
	cg = cc + aE<<(uint(G)%64)
	*(*int64)(unsafe.Add(a, uint32(d))) = cg
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(cg) < uint64(cc))) + (cd*cf + (base.I64_extend_i32_u(base.B2i32(uint64(aE) < uint64(ce)))<<(uint(G)%64) | int64(uint64(aE)>>(uint(G)%64)))) + (aD*b8 + b8*k)
	bJ = 1
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	fb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if fb == 0 {
		goto bR
	}
	cl = aF
	bK = 1
bS:
	at = bK | A&1
	au = i
	av = B + bJ
	aw = bJ
	aH = cl
	goto n
aM:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+36))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aq = eA
	goto aN
aO:
	bE = eC
	goto aP
bJ:
	ar = N
	goto bK
bL:
	bH = ar
	goto bM
bN:
	bI = D - 6
	goto bO
bP:
	as = bI
	goto bQ
bR:
	aG = 0
	ch = base.I64_extend_i32_s(as)
	ci = aF + ch
	cj = base.I64_extend_i32_u(base.B2i32(uint64(ci) < uint64(aF))) + ch>>63
	ck = aG - cj&1
	cl = ci
	bK = base.B2i32(ck^cj != aG) | base.B2i32(ck < aG)
	goto bS
aQ:
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+40))
	m.StepsLeft = b - 1
	eH = m.T0[eG].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto aR
aU:
	eI = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eI | 4
	cn = 0 - base.I64_extend_i32_u(C)
	goto aX
aV:
	cm = 0 - k
	goto aW
aY:
	bN = bM
	goto aZ
a0:
	bR = bP
	ay = i
	O = ax
	bS = bM
	goto a1
a2:
	bT = bS
	goto a3
a4:
	P = az
	Q = E
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	eM = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	*(*int32)(unsafe.Add(a, uint32(Q))) = eL
	bU = 4
	bV = P + bU
	bW = Q - bU
	if uint32(bV) < uint32(bW) {
		P = bV
		Q = bW
		goto bT
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+299)))
	F = eN
	goto a5
a6:
	R = eO
	goto a7
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+292))
	if base.I32_extend8_s(F) < 0 {
		goto bU
	}
	bY = F & 255
bV:
	S = R
	aA = bX
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32((bZ-1)&255) <= 125 {
		goto bX
	}
bY:
	b0 = S + base.B2i32(1 < R+bY-S)
	b1 = aA + 4
	if uint32(b1) < uint32(E) {
		S = b0
		aA = b1
		goto bW
	}
	b2 = b0
	goto a9
bU:
	bY = eQ
	goto bV
bX:
	eR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if eR != bZ {
		goto ba
	}
	goto bY
bb:
	aC = 1
	T = 0
	goto bg
bc:
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+36))
	m.StepsLeft = b - 1
	eW = m.T0[eV].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aB = eW
	goto bd
be:
	b5 = 0
	goto bf
bh:
	if aC != 0 {
		goto bk
	}
	s = T
	goto a
bi:
	e0 = *(*int32)(unsafe.Add(a, uint32(j)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+36))
	m.StepsLeft = b - 1
	e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	b7 = e2
	goto bj
aS:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+288))
	m.StepsLeft = b - 1
	Fn1062(m, fa)
	a = m.M
	b = m.StepsLeft
	goto aT
}
func Fn1334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e8, c, r, e9, fa, fb, bV, fc, fd, fe, Q, ff, fg, fh, fi int32
	var fj, bW, fk, fl, R, ag, bX, aE, fm, fn, fo, fp, fq, aF, bY, fr int32
	var bZ, e, aG, fs, ah, b0, ft, b1, aH, b2, aI, fu, fv, aJ, b3, fw int32
	var fx, fy, b4, b5, fz, fA, fB, fC, fD, ai, K, d, aj, fE, h, fF int32
	var u, aK, fG, fH, fI, b6, b7, fJ, aL, b8, fK, S, ak, fL, aM, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, b9, fV, ca, cb, fW, fX, cc, aN int32
	var al, cd, fY, ce, aO, cf, aP, aQ, fZ, f0, cg, aR, ch, ci, f1, f2 int32
	var f3, cj, f4, f5, aS, aT, ck, aU, f6, cl, T, am, f7, aV, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, cm, cn, co, cp, cq, cr, gh, cs, aW int32
	var aX, aY, ct, gi, cu, cv, s, i, gj, cw, cx, aZ, U, v, gk, a0 int32
	var cy, a1, a2, gl, gm, cz, a3, cA, cB, cC, gn, gp, gq, cD, gr, gs int32
	var a4, a5, cE, a6, gt, cF, V, an, gu, a7, gv, gw, gx, gy, gz, gA int32
	var gB, gC, gD, cG, cH, cI, cJ, cK, cL, gE, cM, a8, a9, ba, cN, gF int32
	var cO, cP, ao, gG, cQ, cR, gH, bb, cS, gI, W, ap, gJ, bc, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, cT, gT, cU, cV, bd, be, bf, gU, gV int32
	var gW, cW, gX, f, aq, w, cX, bg, L, cY, gY, gZ, cZ, bh, bi, bj int32
	var c0, g0, g1, g2, g3, g4, c1, ar, t, N, g5, c2, c3, g6, bk, c4 int32
	var g7, X, as, g8, bl, g9, ha, hb, hc, hd, he, hf, hg, hh, c5, hi int32
	var c6, at, bm, c7, hj, c8, c9, da, O, db, hk, hl, hm, hn, dc, x int32
	var dd, de, df, bn, au, ho, dg, bo, dh, bp, hp, hq, hr, hs, ht, y int32
	var hu, di, hv, z, Y, hw, dj, dk, dl, hx, dm, dn, do, hy, dp, dq int32
	var dr, ds, hz, hA, dt, du, bq, hB, hC, hD, hE, hF, g, dv, br, j int32
	var dw, hG, hH, hI, hJ, dx, hK, hL, dy, hM, hN, hO, hP, bs, hQ, hR int32
	var hS, hT, hU, dz, hV, hW, bt, bu, dA, bv, hX, dB, Z, av, hY, bw int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, dC, dD, dE, dF, dG, dH, h8 int32
	var dI, bx, by, bz, dJ, h9, dK, dL, aw, dM, bA, dN, dO, bB, bC, dP int32
	var ia, ib, ic, dQ, id, A, ie, dR, ig, B, aa, ih, dS, dT, dU, ii int32
	var dV, dW, dX, ij, dY, dZ, d0, d1, ik, il, d2, d3, bD, im, in, d4 int32
	var io, ip, iq, bE, ab, ir, d5, bF, d6, d7, bG, is, it, ax, iu, iv int32
	var iw, C, ix, d8, iy, D, ac, iz, d9, ea, eb, iA, ec, ed, ee, iB int32
	var ef, eg, eh, ei, iC, iD, ej, ek, bH, iE, iF, iG, iH, iI, ad, iJ int32
	var iK, p, iL, iM, iN, iO, el, em, en, E, iP, iQ, bI, bJ, bK, bL int32
	var iR, iS, iT int32
	var eo, iU, F, ay, ae, ep, eq, er, es, et, eu, iV, G, ev, H, ew float64
	var ex, ey float64
	var bM, ez, iW, iX, l, I, bN, eA, eB, eC, eD, eE, k, n, af, eF int64
	var eG, eH, az, aA, eI, eJ, eK, bO, eL, eM, bP, eN, eO, aB, aC, eP int64
	var aD, eQ, o, eR, eS, bQ, eT, eU, eV, eW, bR, eX, P, eY, eZ, bS int64
	var e0, e1, q, bT, e2, e3, bU, e4, e5, e6, e7, iY int64
	_, _, _ = fd, fg, iR
	J = 0
	eo = float64(0)
	e8 = m.G0
	c = e8 - 112
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = r
	if r != 0 {
		goto R
	}
S:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ez = bM & -4294967296
	if ez == -498216206336 {
		goto T
	}
	if bM&-17179869184 == -532575944704 {
		goto U
	}
	m.StepsLeft = b - 1
	fl = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	R = fl
V:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = R
	ag = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ag
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bX
	if R == 0 {
		bI = ag
		bJ = bX
		bK = J
		goto B
	}
	aE = c + 92
	fm = *(*int32)(unsafe.Add(a, uint32(R)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fo == 25358736 {
		goto W
	}
	m.StepsLeft = b - 1
	fq = Fn1138(m, l0, aE, c+72)
	a = m.M
	b = m.StepsLeft
	if fq == 0 {
		E = J
		goto b
	}
X:
	aF = l2 + 16
	if l1 == 0 {
		goto Y
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)+72))
	I = *(*int64)(unsafe.Add(a, uint32(aF)))
	bN = I & -4294967296
	if bN == -523986010112 {
		k = l
		n = 0
		goto j
	}
	if bN == -541165879296 {
		goto Z
	}
	if uint64(I) < 18446743528248705024 {
		goto aa
	}
	if bN != -489626271744 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I))))
	if bY&2048 == 0 {
		goto C
	}
	ae = base.F64_convert_i32_u(int32(uint32(bY) >> 16))
p:
	ep = base.F64_convert_i64_u(l)
	if base.F64_lt(ep, ae) != 0 {
		goto ab
	}
	eq = ae
ac:
	eu = eq
ad:
	k = l
	n = base.I64_trunc_sat_f64_u(eu)
j:
	bZ = l1 - 2
	if uint32(bZ) <= uint32(l1) {
		goto ae
	}
	e = 0
af:
	aG = c - -64
	fs = m.G0
	ah = fs - 16
	m.G0 = ah
	switch l1 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	af = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	eF = af & -4294967296
	if eF == -541165879296 {
		goto ai
	}
	if uint64(af) < 18446743528248705024 {
		goto aj
	}
	if eF != -489626271744 {
		goto D
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(af))))
	if b0&2048 == 0 {
		goto D
	}
	H = base.F64_convert_i32_u(int32(uint32(b0) >> 16))
k:
	ew = base.F64_convert_i64_u(k - n)
	if base.F64_gt(H, ew) != 0 {
		goto ak
	}
	ex = H
al:
	if base.F64_lt(H, float64(0)) != 0 {
		goto am
	}
	ey = ex
an:
	eG = base.I64_trunc_sat_f64_u(ey)
	*(*int64)(unsafe.Add(a, uint32(aG))) = eG
	if uint64(k+base.I64_extend_i32_u(e)-eG) < 9007199254740992 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 595, 0)
	a = m.M
	b = m.StepsLeft
ao:
	b1 = 0
ap:
	m.G0 = ah + 16
	if b1 == 0 {
		E = J
		goto b
	}
	eH = k + base.I64_extend_i32_u(e)
	az = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aA = eH - az
	if 4294967296 <= uint64(aA) {
		goto aq
	}
	if 4294967295 < uint64(k) {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(b2)))
	fu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fu != 25358736 {
		goto r
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = fv - 16
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if b3 != fw {
		goto F
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fx&128 != 0 {
		goto F
	}
	if uint64(k) <= uint64(base.I64_extend_i32_u(b3)) {
		goto s
	}
F:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+8)))
	if fy&4 != 0 {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if b4 == 0 {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+56)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+36))
	if b4 != fB {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b5)+1152))
	if fC == 0 {
		goto s
	}
r:
	m.StepsLeft = b - 1
	fD = Fn1136(m, aH)
	a = m.M
	b = m.StepsLeft
	if fD != 0 {
		goto E
	}
s:
	ai = 0
	K = base.I32_wrap_i64(aA)
	m.StepsLeft = b - 1
	d = Fn1181(m, l0, K, ai, ai)
	a = m.M
	b = m.StepsLeft
	if d == ai {
		E = ai
		goto b
	}
	aj = base.I32_wrap_i64(az)
	if e|aj == 0 {
		goto ar
	}
	h = base.I32_wrap_i64(n)
	if h != 0 {
		goto as
	}
at:
	u = base.I32_wrap_i64(k)
	if uint32(l1) < 3 {
		goto t
	}
	aK = l2 + 32
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG-12)))
	if fH == 0 {
		goto au
	}
	aO = h + e
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = cf - 16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if uint32(aQ) < uint32(aO) {
		goto av
	}
aw:
	if e == 0 {
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(d)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1&-1048576)+32))
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2)+8))))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f3 != 0 {
		goto ax
	}
	cr = e << 3
	if cr != 0 {
		goto ay
	}
az:
	gh = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if gh != 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = cs + h<<3
	aX = e
	aY = 0 - h
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int64)(unsafe.Add(a, uint32(aW)))
	if uint64(eL) < 18446743571198377984 {
		goto G
	}
	ct = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eL)&-1048576)))
	if ct == 0 {
		goto G
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cs-16)))
	m.StepsLeft = b - 1
	Fn1174(m, ct, d, 1, int32(uint32(gi)>>21)-aY, aX)
	a = m.M
	b = m.StepsLeft
t:
	s = h + aj
	if uint32(u) <= uint32(s) {
		goto c
	}
	i = h + e
	gj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cw = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	cx = cw - 16
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if uint32(aZ) <= uint32(s) {
		goto aB
	}
	if uint32(aZ) < uint32(u) {
		goto aC
	}
	U = u
aD:
	v = U - s
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if gk&128 == 0 {
		goto aE
	}
	ao = i + v
	gG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cQ = gG - 16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if uint32(ao) < uint32(cR) {
		goto aF
	}
	cU = cQ
aG:
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = ao
	if s == U {
		goto aH
	}
	cV = 3
	bd = i << (uint(cV) % 32)
	be = h
	bf = s << (uint(cV) % 32)
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	aB = *(*int64)(unsafe.Add(a, uint32(gV+bf)))
	gW = base.B2i32(aB&-4294967296 == -506806140928)
	if gW&base.B2i32(base.I32_wrap_i64(aB) != 1) != 0 {
		goto aJ
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(cW-16)))
	if aB&-4294967296 == -506806140928 {
		goto aK
	}
	aC = aB
aL:
	*(*int64)(unsafe.Add(a, uint32(bd+cW))) = aC
	if uint64(aC) < 18446743571198377984 {
		goto u
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aC)&-1048576)))
	if f == 0 {
		goto u
	}
	aq = 1
	w = be + e + int32(uint32(gX)>>21)
	cX = *(*int32)(unsafe.Add(a, uint32(f)+188))
	bg = d | aq
	if cX != bg {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(w) < uint32(L) {
		goto aM
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+196))
	cZ = gZ + L
	if uint32(cZ) < uint32(w) {
		goto v
	}
	bh = w + aq
	bi = cZ
aN:
	if uint32(w) < uint32(L) {
		goto aO
	}
	bj = L
aP:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bj
	if uint32(bh) < uint32(bi) {
		goto aQ
	}
	c0 = bh
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = c0 - bj
u:
	c1 = 8
	ar = be + 1
	if aj-U+ar != 0 {
		bd = bd + c1
		be = ar
		bf = bf + c1
		goto aI
	}
	t = ar + aj
	N = ar + e
w:
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = g5 - 16
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if uint32(K) < uint32(c3) {
		goto aS
	}
	c6 = c2
aT:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = K
	if uint32(u) <= uint32(t) {
		goto c
	}
	at = (u - t) & 3
	if at == 0 {
		goto aU
	}
	bm = N << 3
	c7 = at
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(hj+bm))) = -523986010112
	c8 = c7 - 1
	if c8 != 0 {
		bm = bm + 8
		c7 = c8
		goto aV
	}
	c9 = t + at
	da = N + at
aW:
	if 4294967292 < uint32(t-u) {
		goto c
	}
	O = da << 3
	db = u - c9
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = -523986010112
	*(*int64)(unsafe.Add(a, uint32(hk+O))) = aD
	hl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(hl+O+8))) = aD
	hm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(hm+O+16))) = aD
	hn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(hn+O+24))) = aD
	dc = db - 4
	if dc != 0 {
		O = O + 32
		db = dc
		goto aX
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d) | -498216206336
	E = 1
b:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bI = iP
	bJ = iQ
	bK = E
B:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	bL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bL != 0 {
		goto aY
	}
aZ:
	m.G0 = c + 112
	m.StepsLeft = b
	return bK
R:
	e9 = 8506399
	fa = 8531648
	fb = c + 96
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(fc) <= uint32(bV) {
		goto a0
	}
a1:
	fd = 4
	fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+4))))
	Q = fe + bV*40
	ff = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q))), uint32(e9))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+4)), uint32(fa))
	fg = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+8)), uint32(fb))
	fh = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+32)), uint32(fh))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+24)), uint32(ff))
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	fj = fi + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(fj))
	goto S
a0:
	m.StepsLeft = b - 1
	Fn5250(m, r)
	a = m.M
	b = m.StepsLeft
	goto a1
aJ:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
T:
	R = base.I32_wrap_i64(bM)
	goto V
U:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if ez == -532575944704 {
		goto a2
	}
	bW = 8529440
a3:
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 84
	bI = l0 + 12
	bJ = fk
	bK = J
	goto B
a2:
	bW = 8480040
	goto a3
W:
	fp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	iW = int64(*(*uint32)(unsafe.Add(a, uint32(fp-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = iW
	goto X
Y:
	iX = *(*int64)(unsafe.Add(a, uint32(c)+72))
	k = iX
	n = 0
	goto j
Z:
	if I&2147483648 == 0 {
		goto a4
	}
	eC = 0
	eD = l - (eC-I)&4294967295
	if uint64(eD) <= uint64(l) {
		goto a5
	}
	eE = eC
a6:
	k = l
	n = eE
	goto j
a4:
	eA = I & 2147483647
	if uint64(l) < uint64(eA) {
		goto a7
	}
	eB = eA
a8:
	k = l
	n = eB
	goto j
a7:
	eB = l
	goto a8
a5:
	eE = eD
	goto a6
a9:
	er = float64(0)
	es = base.F64_add(ay, base.F64_convert_i64_u(l))
	if base.F64_lt(es, er) != 0 {
		goto ba
	}
	et = es
bb:
	eu = et
	goto ad
aa:
	F = base.F64_reinterpret_i64(I)
bc:
	if base.F64_eq(F, float64(0)) != 0 {
		ae = eo
		goto p
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(F)&9223372036854775807) {
		goto bd
	}
	ay = base.F64_add(base.F64_trunc(F), float64(0))
be:
	if base.F64_ge(ay, float64(0)) == 0 {
		goto a9
	}
	ae = ay
	goto p
C:
	m.StepsLeft = b - 1
	fr = Fn1672(m, l0, aF, c+32)
	a = m.M
	b = m.StepsLeft
	if fr == 0 {
		E = J
		goto b
	}
	iU = *(*float64)(unsafe.Add(a, uint32(c)+32))
	F = iU
	goto bc
bd:
	if base.F64_eq(F, F) != 0 {
		ay = F
		goto be
	}
	ae = eo
	goto p
ab:
	eq = ep
	goto ac
ba:
	et = er
	goto bb
ae:
	e = bZ
	goto af
q:
	b1 = 1
	goto ap
ag:
	*(*int64)(unsafe.Add(a, uint32(aG))) = 0
	goto q
ah:
	*(*int64)(unsafe.Add(a, uint32(aG))) = k - n
	goto q
ai:
	H = base.F64_convert_i32_s(base.I32_wrap_i64(af))
	goto k
aj:
	G = base.F64_reinterpret_i64(af)
bf:
	if base.F64_eq(G, float64(0)) != 0 {
		H = float64(0)
		goto k
	}
	if base.F64_eq(G, G) != 0 {
		goto bg
	}
	ev = float64(0)
bh:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(G)&9223372036854775807) {
		H = ev
		goto k
	}
	H = base.F64_add(base.F64_trunc(G), float64(0))
	goto k
D:
	m.StepsLeft = b - 1
	ft = Fn1672(m, l0, l2+24, ah+8)
	a = m.M
	b = m.StepsLeft
	if ft == 0 {
		goto ao
	}
	iV = *(*float64)(unsafe.Add(a, uint32(ah)+8))
	G = iV
	goto bf
bg:
	ev = G
	goto bh
ak:
	ex = ew
	goto al
am:
	ey = float64(0)
	goto an
aq:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	E = J
	goto b
E:
	x = 0
	dd = base.I32_wrap_i64(aA)
	m.StepsLeft = b - 1
	de = Fn1183(m, l0, dd, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = df
	if de != 0 {
		goto bi
	}
	el = df
	em = x
	en = ag
bj:
	*(*int32)(unsafe.Add(a, uint32(en))) = el
	E = em
	goto b
ar:
	if az == eH {
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn1336(m, d, fE, K)
	a = m.M
	b = m.StepsLeft
	goto c
as:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn1336(m, d, fF, h)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	fI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = fI - 16
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if uint32(e) < uint32(b7) {
		goto bk
	}
	ca = b6
bl:
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = e
	cb = e << 3
	if cb != 0 {
		goto bm
	}
bn:
	if e == 0 {
		goto x
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if fX != 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = cc
	al = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(aN)))
	if uint64(eJ) < 18446743571198377984 {
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eJ)&-1048576)))
	if cd == 0 {
		goto H
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cc-16)))
	m.StepsLeft = b - 1
	Fn1174(m, cd, d, 1, int32(uint32(fY)>>21)+al, e-al)
	a = m.M
	b = m.StepsLeft
bp:
	goto t
bk:
	fJ = m.G1
	aL = e << 3
	b8 = b7 - e
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eI = *(*int64)(unsafe.Add(a, uint32(fK+aL)))
	if uint64(eI) < 18446743571198377984 {
		goto d
	}
	S = base.I32_wrap_i64(eI)
	ak = S & -1048576
	fL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fL != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	fM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)+8))))
	if fM == 0 {
		goto d
	}
	fN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(S)>>6)&16380-192)))))
	if int32(uint32(fN)>>(uint(int32(uint32(S)>>3))%32))&1 != 0 {
		goto d
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	if fO == 1 {
		goto br
	}
bs:
	fS = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(S&-4096)+4)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, fS, S, fU)
	a = m.M
	b = m.StepsLeft
d:
	b9 = b8 - 1
	if b9 != 0 {
		aL = aL + 8
		b8 = b9
		goto bq
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = fV - 16
	goto bl
br:
	fP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+68))
	fR = *(*int32)(unsafe.Add(a, uint32(fJ+172)))
	if fQ != fR {
		goto d
	}
	goto bs
bm:
	fW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, fW, aK, cb)
	goto bn
x:
	goto bp
H:
	ce = al + 1
	if e != ce {
		aN = aN + 8
		al = ce
		goto bo
	}
	goto x
av:
	if uint32(aQ) < uint32(h) {
		goto bt
	}
	cg = cf
bu:
	aR = cg + aQ<<3
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aR))) = -506806140927
	ch = aR + 8
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ch != ci+aO<<3 {
		aR = ch
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ci-12))) = aO
	goto aw
bt:
	fZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = fZ | 128
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = f0
	goto bu
l:
	goto t
ax:
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cj-16)))
	aS = h + int32(uint32(f5)>>21)
	aT = aK
	ck = e
	aU = h << 3
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = f6 + aU
	eK = *(*int64)(unsafe.Add(a, uint32(cl)))
	if uint64(eK) < 18446743571198377984 {
		goto e
	}
	T = base.I32_wrap_i64(eK)
	am = T & -1048576
	f7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if f7 != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(am)+32))
	f8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+8))))
	if f8 == 0 {
		goto e
	}
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(T)>>6)&16380-192)))))
	if int32(uint32(f9)>>(uint(int32(uint32(T)>>3))%32))&1 != 0 {
		goto e
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	if ga == 1 {
		goto bx
	}
by:
	ge = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(T&-4096)+4)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, ge, T, gg)
	a = m.M
	b = m.StepsLeft
e:
	bO = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(cl))) = bO
	if uint64(bO) < 18446743571198377984 {
		goto I
	}
	cm = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bO)&-1048576)))
	if cm == 0 {
		goto I
	}
	cn = 1
	m.StepsLeft = b - 1
	Fn1174(m, cm, d, cn, aS, cn)
	a = m.M
	b = m.StepsLeft
I:
	co = 8
	cp = 1
	cq = ck - cp
	if cq != 0 {
		aS = aS + cp
		aT = aT + co
		ck = cq
		aU = aU + co
		goto bw
	}
	goto l
bx:
	gb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+68))
	gd = *(*int32)(unsafe.Add(a, uint32(f4+172)))
	if gc != gd {
		goto e
	}
	goto by
ay:
	base.MemoryCopy(m, cj+h<<3, aK, cr)
	goto az
G:
	cu = 1
	cv = aX - cu
	if cv != 0 {
		aW = aW + 8
		aX = cv
		aY = aY - cu
		goto aA
	}
	goto l
aB:
	t = s
	N = i
	goto w
aC:
	U = aZ
	goto aD
aE:
	a0 = i + v
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = cy - 16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if uint32(a2) < uint32(a0) {
		goto bz
	}
bA:
	cC = cw + s<<3
	if v == 0 {
		goto m
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn&-1048576)+32))
	gq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gp)+8))))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gq != 0 {
		goto bB
	}
	cL = v << 3
	if cL != 0 {
		goto bC
	}
bD:
	gE = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if gE != 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = cM + i<<3
	a9 = v
	ba = 0 - i
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int64)(unsafe.Add(a, uint32(a8)))
	if uint64(eN) < 18446743571198377984 {
		goto J
	}
	cN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eN)&-1048576)))
	if cN == 0 {
		goto J
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cM-16)))
	m.StepsLeft = b - 1
	Fn1174(m, cN, d, 1, int32(uint32(gF)>>21)-ba, a9)
	a = m.M
	b = m.StepsLeft
bF:
	t = U
	N = i + v
	goto w
bz:
	if uint32(a2) < uint32(i) {
		goto bG
	}
	cz = cy
bH:
	a3 = cz + a2<<3
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(a3))) = -506806140927
	cA = a3 + 8
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cA != cB+a0<<3 {
		a3 = cA
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cB-12))) = a0
	goto bA
bG:
	gl = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = gl | 128
	gm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cz = gm
	goto bH
m:
	goto bF
bB:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cD-16)))
	a4 = i + int32(uint32(gs)>>21)
	a5 = cC
	cE = v
	a6 = i << 3
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = gt + a6
	eM = *(*int64)(unsafe.Add(a, uint32(cF)))
	if uint64(eM) < 18446743571198377984 {
		goto f
	}
	V = base.I32_wrap_i64(eM)
	an = V & -1048576
	gu = *(*int32)(unsafe.Add(a, uint32(an)))
	if gu != 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	gv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)+8))))
	if gv == 0 {
		goto f
	}
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(V)>>6)&16380-192)))))
	if int32(uint32(gw)>>(uint(int32(uint32(V)>>3))%32))&1 != 0 {
		goto f
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	if gx == 1 {
		goto bK
	}
bL:
	gB = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, gB, V, gD)
	a = m.M
	b = m.StepsLeft
f:
	bP = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(cF))) = bP
	if uint64(bP) < 18446743571198377984 {
		goto K
	}
	cG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bP)&-1048576)))
	if cG == 0 {
		goto K
	}
	cH = 1
	m.StepsLeft = b - 1
	Fn1174(m, cG, d, cH, a4, cH)
	a = m.M
	b = m.StepsLeft
K:
	cI = 8
	cJ = 1
	cK = cE - cJ
	if cK != 0 {
		a4 = a4 + cJ
		a5 = a5 + cI
		cE = cK
		a6 = a6 + cI
		goto bJ
	}
	goto m
bK:
	gy = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+68))
	gA = *(*int32)(unsafe.Add(a, uint32(gr+172)))
	if gz != gA {
		goto f
	}
	goto bL
bC:
	base.MemoryCopy(m, cD+i<<3, cC, cL)
	goto bD
J:
	cO = 1
	cP = a9 - cO
	if cP != 0 {
		a8 = a8 + 8
		a9 = cP
		ba = ba - cO
		goto bE
	}
	goto m
aF:
	gH = m.G1
	bb = ao << 3
	cS = cR - ao
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eO = *(*int64)(unsafe.Add(a, uint32(gI+bb)))
	if uint64(eO) < 18446743571198377984 {
		goto g
	}
	W = base.I32_wrap_i64(eO)
	ap = W & -1048576
	gJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if gJ != 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	gK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if gK == 0 {
		goto g
	}
	gL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(W)>>6)&16380-192)))))
	if int32(uint32(gL)>>(uint(int32(uint32(W)>>3))%32))&1 != 0 {
		goto g
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+16)))
	if gM == 1 {
		goto bN
	}
bO:
	gQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(W&-4096)+4)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, gQ, W, gS)
	a = m.M
	b = m.StepsLeft
g:
	cT = cS - 1
	if cT != 0 {
		bb = bb + 8
		cS = cT
		goto bM
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cU = gT - 16
	goto aG
bN:
	gN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+68))
	gP = *(*int32)(unsafe.Add(a, uint32(gH+172)))
	if gO != gP {
		goto g
	}
	goto bO
aH:
	t = s
	N = i
	goto w
aK:
	aC = -523986010112
	goto aL
v:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if g0 != 1 {
		goto y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bg&-1048576)))
	if g1 != 0 {
		goto y
	}
	if cX != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = bg
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(g3) < uint32(g4) {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
y:
	goto u
aM:
	cY = w + aq
	if uint32(cY) < uint32(L) {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bh = cY
	bi = gY + L
	goto aN
aO:
	bj = w
	goto aP
aQ:
	c0 = bi
	goto aR
bR:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	g2 = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if g2 == 0 {
		goto bR
	}
	goto bQ
aS:
	g6 = m.G1
	bk = K << 3
	c4 = c3 - K
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eP = *(*int64)(unsafe.Add(a, uint32(g7+bk)))
	if uint64(eP) < 18446743571198377984 {
		goto h
	}
	X = base.I32_wrap_i64(eP)
	as = X & -1048576
	g8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if g8 != 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(as)+32))
	g9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	if g9 == 0 {
		goto h
	}
	ha = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as+int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(ha)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto h
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	if hb == 1 {
		goto bT
	}
bU:
	hf = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, hf, X, hh)
	a = m.M
	b = m.StepsLeft
h:
	c5 = c4 - 1
	if c5 != 0 {
		bk = bk + 8
		c4 = c5
		goto bS
	}
	hi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c6 = hi - 16
	goto aT
bT:
	hc = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+68))
	he = *(*int32)(unsafe.Add(a, uint32(g6+172)))
	if hd != he {
		goto h
	}
	goto bU
aU:
	c9 = t
	da = N
	goto aW
bi:
	bn = c + 60
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	au = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ho
	eQ = n & 4294967295
	if eQ == 0 {
		goto bV
	}
	dg = c + 40
	bo = l0 + 48
	dh = c + 24
	bp = 1
	o = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if hp == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	hq = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if hq != 0 {
		goto L
	}
	p = x
a:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	el = iN
	em = p
	en = iO
	goto bj
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	ir = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ir
	if uint32(ab) < uint32(dd) {
		goto bX
	}
bY:
	iY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+60)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iY | -498216206336
	ad = 1
n:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iK
	p = ad
	goto a
bV:
	g = 0
bZ:
	if uint32(l1) < 3 {
		ab = g
		goto z
	}
	dv = l2 + 32
	br = 2
	j = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+8)))
	if hG&br != 0 {
		aw = br
		goto A
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dw)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	if hI != 25358736 {
		goto M
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dx = hJ - 16
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if hK&2 == 0 {
		goto M
	}
	hL = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if uint32(hL) <= uint32(g+e) {
		aw = br
		goto A
	}
M:
	m.StepsLeft = b - 1
	dy = Fn1141(m, j, l0, g, e)
	a = m.M
	b = m.StepsLeft
	if dy != 1 {
		aw = dy
		goto A
	}
	hM = *(*int32)(unsafe.Add(a, uint32(j)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if hO != 25358736 {
		goto N
	}
	hP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = hP - 16
	hQ = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if uint32(g+e) < uint32(hQ) {
		goto N
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = hR
N:
	if e == 0 {
		goto o
	}
	hS = *(*int32)(unsafe.Add(a, uint32(j)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS&-1048576)+32))
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hT)+8))))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if hU != 0 {
		goto b0
	}
	dH = e << 3
	if dH != 0 {
		goto b1
	}
b2:
	h8 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if h8 != 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bx = dI + g<<3
	by = e
	bz = 0 - g
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int64)(unsafe.Add(a, uint32(bx)))
	if uint64(eX) < 18446743571198377984 {
		goto O
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eX)&-1048576)))
	if dJ == 0 {
		goto O
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dI-16)))
	m.StepsLeft = b - 1
	Fn1174(m, dJ, j, 1, int32(uint32(h9)>>21)-bz, by)
	a = m.M
	b = m.StepsLeft
b4:
	aw = 1
A:
	switch aw {
	case 0:
		p = x
		goto a
	case 1:
		goto b5
	default:
	}
	dM = 24
	bA = l0 + 48
	dN = 1
	dO = c + dM
	bB = g<<(uint(dN)%32) | dN
	bC = 0
	dP = l2 + dM
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ia == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ib = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if ib != 0 {
		goto P
	}
	p = 0
	goto a
b7:
	g = base.I32_wrap_i64(n)
	goto bZ
L:
	m.StepsLeft = b - 1
	hr = Fn1160(m, l0, aE, o, dg)
	a = m.M
	b = m.StepsLeft
	if hr == 0 {
		p = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	hs = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hs
	if o&2147483648 == 0 {
		goto b8
	}
	ht = m.G0
	y = ht - 48
	m.G0 = y
	if uint64(o) <= 4294967295 {
		goto b9
	}
	di = y + 16
	if 10000000000 <= uint64(o) {
		goto ca
	}
	bQ = o
	z = di
cb:
	eT = 100000000
	eU = base.I64_div_u_s(bQ, eT)
	Y = 1
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(eU)<<(uint(Y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(hw)
	dj = base.I32_wrap_i64(bQ - eU*eT)
	dk = 1000000
	dl = base.I32_div_u_s(dj, dk)
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(dl<<(uint(Y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(hx)
	dm = dj - dl*dk
	dn = 10000
	do = base.I32_div_u_s(dm, dn)
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(do<<(uint(Y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(hy)
	dp = dm - do*dn
	dq = 65535
	dr = 100
	ds = base.I32_div_u_s(dp&dq, dr)
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<(uint(Y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(hz)
	hA = int32(*(*uint16)(unsafe.Add(a, uint32((dp-ds*dr)&dq<<(uint(Y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(hA)
	dt = z + 10
cc:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	du = y + 16
	m.StepsLeft = b - 1
	bq = Fn6707(m, l0, du, dt-du, y+8)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto cd
	}
ce:
	m.G0 = y + 48
	if bq == 0 {
		hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
		hC = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(hB))) = hC
		p = x
		goto a
	}
cf:
	m.StepsLeft = b - 1
	hD = Fn6838(m, l0, bn, dh, dg, 1)
	a = m.M
	b = m.StepsLeft
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
	if hD == 0 {
		p = x
		goto a
	}
	eV = o + 1
	if eQ != eV {
		bp = bp + 2
		o = eV
		goto bW
	}
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bp
	goto cf
b9:
	m.StepsLeft = b - 1
	hu = Fn622(m, y+16, base.I32_wrap_i64(o))
	a = m.M
	b = m.StepsLeft
	dt = hu
	goto cc
ca:
	eR = 10000000000
	eS = base.I64_div_u_s(o, eR)
	m.StepsLeft = b - 1
	hv = Fn622(m, di, base.I32_wrap_i64(eS))
	a = m.M
	b = m.StepsLeft
	bQ = o - eS*eR
	z = hv
	goto cb
cd:
	*(*int32)(unsafe.Add(a, uint32(dh))) = bq
	goto ce
o:
	goto b4
b0:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dz-16)))
	bt = g + int32(uint32(hW)>>21)
	bu = dv
	dA = e
	bv = g << 3
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dB = hX + bv
	eW = *(*int64)(unsafe.Add(a, uint32(dB)))
	if uint64(eW) < 18446743571198377984 {
		goto i
	}
	Z = base.I32_wrap_i64(eW)
	av = Z & -1048576
	hY = *(*int32)(unsafe.Add(a, uint32(av)))
	if hY != 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(av)+32))
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)+8))))
	if hZ == 0 {
		goto i
	}
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(Z)>>6)&16380-192)))))
	if int32(uint32(h0)>>(uint(int32(uint32(Z)>>3))%32))&1 != 0 {
		goto i
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+16)))
	if h1 == 1 {
		goto ch
	}
ci:
	h5 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z&-4096)+4)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, h5, Z, h7)
	a = m.M
	b = m.StepsLeft
i:
	bR = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(dB))) = bR
	if uint64(bR) < 18446743571198377984 {
		goto Q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bR)&-1048576)))
	if dC == 0 {
		goto Q
	}
	dD = 1
	m.StepsLeft = b - 1
	Fn1174(m, dC, j, dD, bt, dD)
	a = m.M
	b = m.StepsLeft
Q:
	dE = 8
	dF = 1
	dG = dA - dF
	if dG != 0 {
		bt = bt + dF
		bu = bu + dE
		dA = dG
		bv = bv + dE
		goto cg
	}
	goto o
ch:
	h2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+68))
	h4 = *(*int32)(unsafe.Add(a, uint32(hV+172)))
	if h3 != h4 {
		goto i
	}
	goto ci
b1:
	base.MemoryCopy(m, dz+g<<3, dv, dH)
	goto b2
O:
	dK = 1
	dL = by - dK
	if dL != 0 {
		bx = bx + 8
		by = dL
		bz = bz - dK
		goto b3
	}
	goto o
b5:
	ab = g + e
	goto z
cj:
	ab = bE + g
	goto z
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	ic = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ic
	dQ = bC + g
	if 0 <= dQ {
		goto ck
	}
	P = base.I64_extend_i32_u(dQ)
	id = m.G0
	A = id - 48
	m.G0 = A
	if uint64(P) <= 4294967295 {
		goto cl
	}
	dR = A + 16
	if 10000000000 <= uint64(P) {
		goto cm
	}
	bS = P
	B = dR
cn:
	e0 = 100000000
	e1 = base.I64_div_u_s(bS, e0)
	aa = 1
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(e1)<<(uint(aa)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(ih)
	dS = base.I32_wrap_i64(bS - e1*e0)
	dT = 1000000
	dU = base.I32_div_u_s(dS, dT)
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<(uint(aa)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(ii)
	dV = dS - dU*dT
	dW = 10000
	dX = base.I32_div_u_s(dV, dW)
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(dX<<(uint(aa)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(ij)
	dY = dV - dX*dW
	dZ = 65535
	d0 = 100
	d1 = base.I32_div_u_s(dY&dZ, d0)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(d1<<(uint(aa)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(ik)
	il = int32(*(*uint16)(unsafe.Add(a, uint32((dY-d1*d0)&dZ<<(uint(aa)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(il)
	d2 = B + 10
co:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	d3 = A + 16
	m.StepsLeft = b - 1
	bD = Fn6707(m, l0, d3, d2-d3, A+8)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto cp
	}
cq:
	m.G0 = A + 48
	if bD == 0 {
		im = *(*int32)(unsafe.Add(a, uint32(c)+16))
		in = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(im))) = in
		p = 0
		goto a
	}
cr:
	d4 = dP + 8
	m.StepsLeft = b - 1
	io = Fn6838(m, l0, bn, dO, d4, 1)
	a = m.M
	b = m.StepsLeft
	ip = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	if io == 0 {
		goto cs
	}
	bE = bC + 1
	if uint32(bE) < uint32(e) {
		bB = bB + 2
		bC = bE
		dP = d4
		goto b6
	}
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bB
	goto cr
cl:
	m.StepsLeft = b - 1
	ie = Fn622(m, A+16, base.I32_wrap_i64(P))
	a = m.M
	b = m.StepsLeft
	d2 = ie
	goto co
cm:
	eY = 10000000000
	eZ = base.I64_div_u_s(P, eY)
	m.StepsLeft = b - 1
	ig = Fn622(m, dR, base.I32_wrap_i64(eZ))
	a = m.M
	b = m.StepsLeft
	bS = P - eZ*eY
	B = ig
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(dO))) = bD
	goto cq
cs:
	p = 0
	goto a
bX:
	d5 = c + 24
	bF = l0 + 48
	d6 = 1
	d7 = c + 108
	bG = ab<<(uint(d6)%32) | d6
	q = base.I64_extend_i32_u(ab)
	bT = n + az
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if is == 0 {
		goto cu
	}
	m.StepsLeft = b - 1
	it = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		ad = 0
		goto n
	}
cu:
	ax = 0
	m.StepsLeft = b - 1
	iu = Fn1160(m, l0, aE, bT, d5)
	a = m.M
	b = m.StepsLeft
	if iu == ax {
		ad = ax
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 2
	iv = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = iv
	if q&2147483648 == 0 {
		goto cv
	}
	iw = m.G0
	C = iw - 48
	m.G0 = C
	if uint64(q) <= 4294967295 {
		goto cw
	}
	d8 = C + 16
	if 10000000000 <= uint64(q) {
		goto cx
	}
	bU = q
	D = d8
cy:
	e4 = 100000000
	e5 = base.I64_div_u_s(bU, e4)
	ac = 1
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(e5)<<(uint(ac)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(iz)
	d9 = base.I32_wrap_i64(bU - e5*e4)
	ea = 1000000
	eb = base.I32_div_u_s(d9, ea)
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<(uint(ac)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(iA)
	ec = d9 - eb*ea
	ed = 10000
	ee = base.I32_div_u_s(ec, ed)
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(ee<<(uint(ac)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(iB)
	ef = ec - ee*ed
	eg = 65535
	eh = 100
	ei = base.I32_div_u_s(ef&eg, eh)
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(ei<<(uint(ac)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(iC)
	iD = int32(*(*uint16)(unsafe.Add(a, uint32((ef-ei*eh)&eg<<(uint(ac)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(iD)
	ej = D + 10
cz:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	ek = C + 16
	m.StepsLeft = b - 1
	bH = Fn6707(m, l0, ek, ej-ek, C+8)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto cA
	}
cB:
	m.G0 = C + 48
	if bH == 0 {
		iE = *(*int32)(unsafe.Add(a, uint32(c)+100))
		iF = *(*int32)(unsafe.Add(a, uint32(c)+104))
		*(*int32)(unsafe.Add(a, uint32(iE))) = iF
		ad = ax
		goto n
	}
cC:
	m.StepsLeft = b - 1
	iG = Fn6838(m, l0, bn, d7, d5, 1)
	a = m.M
	b = m.StepsLeft
	iH = *(*int32)(unsafe.Add(a, uint32(c)+100))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iI
	if iG == 0 {
		ad = ax
		goto n
	}
	e6 = 1
	e7 = q + e6
	if uint64(e7) < uint64(aA) {
		bG = bG + 2
		q = e7
		bT = bT + e6
		goto ct
	}
	goto bY
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bG
	goto cC
cw:
	m.StepsLeft = b - 1
	ix = Fn622(m, C+16, base.I32_wrap_i64(q))
	a = m.M
	b = m.StepsLeft
	ej = ix
	goto cz
cx:
	e2 = 10000000000
	e3 = base.I64_div_u_s(q, e2)
	m.StepsLeft = b - 1
	iy = Fn622(m, d8, base.I32_wrap_i64(e3))
	a = m.M
	b = m.StepsLeft
	bU = q - e3*e2
	D = iy
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(d7))) = bH
	goto cB
aY:
	iR = 8
	iS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)+8))))
	iT = iS - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bL)+8)), uint32(iT))
	goto aZ
}
func Fn1460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var di uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dj, c, s, dk, dl, dm, a3, dn, do, dp, K, dq, dr, ds, dt, du int32
	var t, a4, aq, dv, O, dw, a5, dx, dy, dz, a6, dA, dB, a7, a8, dC int32
	var v, h, P, w, l, a9, dD, dE, ba, bb, dF, dG, bc, bd, dH, dI int32
	var dJ, Q, dK, be, dL, dM, bf, bg, dN, dO, bh, bi, dP, dQ, ar, dR int32
	var R, dS, bj, dT, dU, dV, bk, dW, dX, bl, bm, bn, S, T, dY, d int32
	var dZ, bo, bp, bq, br, d0, bs, d1, bt, d2, d3, d4, d5, bu, d6, o int32
	var d7, as, d8, d9, u, ea, bv, bw, eb, ec, ed, ee, U, ef, e, eg int32
	var bx, by, bz, bA, eh, bB, ei, bC, ej, ek, el, em, bD, en, p, eo int32
	var at, ep, eq, bE, er, es, bF, et, eu, ev, ew, au, ex, av, ey, bG int32
	var ez, V, eA, f, eB, bH, bI, bJ, bK, eC, bL, eD, bM, eE, eF, eG int32
	var eH, bN, eI, q, eJ, aw, eK, eL, bO, eM, bP, eN, bQ, eO, bR, eP int32
	var bS, eQ, bT, eR, bU, eS, x, i, W, y, n, bV, eT, eU, bW, bX int32
	var eV, eW, bY, bZ, eX, eY, eZ, X, e0, b0, e1, e2, b1, b2, e3, e4 int32
	var b3, Y, e5, z, e6, k, b4, b5, e7, e8, ax, Z, b6, e9, b7, b8 int32
	var aa, fa, b9, ca, cb, cc, ay, az, aA, aB, aC, fb, aD, ab, fc, aE int32
	var aF, cd, ac, ad, fd, g, fe, ce, cf, cg, ch, ff, ci, fg, cj, fh int32
	var fi, fj, fk, ck, fl, r, fm, aG, fn, fo, j, aH, fp, fq, fr, fs int32
	var cl, cm, ft, fu, cn, fv, fw, co, fx, fy, fz, fA, aI, fB, fC, cp int32
	var fD, fE, cq, cr, fF, fG, cs, fH, fI, ct, fJ, fK, fL, fM, aJ, fN int32
	var fO, cu, fP int32
	var fQ, cv, cw, cx, fR, fS, cy, aK, cz, cA, fT, fU, cB, cC, cD, fV int64
	var fW, cE, aL, cF, E, aM, aN, F, fX, aO, fY, A, G, ae, af, ag int64
	var ah, ai, aj, ak, cG, fZ, L, cH, cI, aP, cJ, cK, f0, f1, cL, cM int64
	var aQ, cN, cO, al, cP, H int64
	var f2, aR, cQ, cR, am, f3, aS, cS, cT, I, cU, an, cV, N, cW, f4 float64
	var cX, f5, ao, cY, f6, B, cZ, c0, c1, c2, c3, c4, c5, c6, aT, C float64
	var c7, D, c8, c9, da, f7, f8, db, aU, aV, aW, aX, aY, dc, aZ, dd float64
	var a0, de, a1, df, J, dg, a2, ap, dh float64
	_, _, _, _, _, _, _, _ = do, dr, fc, fp, fB, fD, fN, fP
	dj = m.G0
	c = dj - 128
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if s != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	t = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = base.B2i32(fQ == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(a4)
	if a4 == 0 {
		goto C
	}
	switch l1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ae = *(*int64)(unsafe.Add(a, uint32(t)))
	if uint64(ae) <= 18446743536838639615 {
		goto F
	}
	bO = 0
	m.StepsLeft = b - 1
	eM = Fn1672(m, l0, t, c+48)
	a = m.M
	b = m.StepsLeft
	if eM == bO {
		j = bO
		goto a
	}
G:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(af) <= 18446743536838639615 {
		goto H
	}
	bP = 0
	m.StepsLeft = b - 1
	eN = Fn1672(m, l0, l2+24, c+104)
	a = m.M
	b = m.StepsLeft
	if eN == bP {
		j = bP
		goto a
	}
I:
	if 3 <= uint32(l1) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 4607182418800017408
K:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
L:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
M:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aT = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = aT
N:
	C = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(C, C) != 0 {
		goto O
	}
	da = C
P:
	f7 = *(*float64)(unsafe.Add(a, uint32(c)+104))
	f8 = *(*float64)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	db = Fn1377(m, da, f7, f8)
	a = m.M
	b = m.StepsLeft
	aU = *(*float64)(unsafe.Add(a, uint32(c)+88))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(aU)&9223372036854775807) {
		J = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(c)+80))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(aV)&9223372036854775807) {
		J = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	aW = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(aW)&9223372036854775807) {
		J = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	aX = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(aX)&9223372036854775807) {
		J = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	aY = float64(0)
	if base.F64_eq(aX, aY) != 0 {
		goto Q
	}
	dc = base.F64_add(base.F64_trunc(aX), aY)
R:
	aZ = float64(0)
	if base.F64_eq(aU, aZ) != 0 {
		goto S
	}
	dd = base.F64_mul(base.F64_add(base.F64_trunc(aU), aZ), float64(3.6e+06))
T:
	a0 = float64(0)
	if base.F64_eq(aV, a0) != 0 {
		goto U
	}
	de = base.F64_mul(base.F64_add(base.F64_trunc(aV), a0), float64(60000))
V:
	a1 = float64(0)
	if base.F64_eq(aW, a1) != 0 {
		goto W
	}
	df = base.F64_mul(base.F64_add(base.F64_trunc(aW), a1), float64(1000))
X:
	J = base.F64_add(dc, base.F64_add(base.F64_add(dd, de), df))
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if i == 0 {
		goto Y
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	y = *(*int32)(unsafe.Add(a, uint32(x)+788))
	if y == 0 {
		goto Z
	}
	bY = W + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if bZ == 0 {
		goto aa
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	eZ = Fn1015(m, eX, eY)
	a = m.M
	b = m.StepsLeft
	if eZ != 0 {
		goto ab
	}
	b1 = bY
ac:
	b2 = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
d:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+788))
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 == 0 {
		goto ad
	}
ae:
	Y = e3
af:
	if uint64(base.I64_reinterpret_f64(J)&9223372036854775807) < 9218868437227405312 {
		goto ag
	}
	dg = math.Float64frombits(uint64(0x7ff8000000000000))
ah:
	if uint64(base.I64_reinterpret_f64(db)&9223372036854775807) < 9218868437227405312 {
		goto ai
	}
	a2 = math.Float64frombits(uint64(0x7ff8000000000000))
aj:
	if base.F64_lt(base.F64_abs(a2), float64(8.6400000864e+15)) != 0 {
		goto ak
	}
	al = int64(-9223372036854775807 - 1)
al:
	ac = c + 32
	cP = al >> 63
	if 8640000000000000 < uint64(al^cP-cP) {
		goto am
	}
	ap = base.F64_convert_i64_s(al)
an:
	ad = 0
	fd = m.G0
	g = fd - 32
	m.G0 = g
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ce = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	cf = 12
	cg = l0 + cf
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fe
	ch = g + cf
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if ff&1 == ad {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	fg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+fg<<3)))
	fh = *(*int32)(unsafe.Add(a, uint32(ci-16)))
	if cj == fh {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ce
	m.StepsLeft = b - 1
	fi = Fn6852(m, l0, g+24, 7, ch)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fk
	if fi == 0 {
		aG = ad
		goto l
	}
k:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ck
	fl = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(fl)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	r = Fn6851(m, l0, 25361976, ch, g+16)
	a = m.M
	b = m.StepsLeft
	if r == ck {
		aG = ad
		goto l
	}
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(r+72))) = H
	*(*int64)(unsafe.Add(a, uint32(r - -64))) = H
	*(*int64)(unsafe.Add(a, uint32(r+56))) = H
	*(*int64)(unsafe.Add(a, uint32(r+48))) = H
	*(*int64)(unsafe.Add(a, uint32(r+40))) = H
	*(*int64)(unsafe.Add(a, uint32(r+32))) = H
	if base.F64_ne(ap, ap) != 0 {
		goto ao
	}
	dh = ap
ap:
	*(*float64)(unsafe.Add(a, uint32(r+16))) = dh
	fm = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(fm-16))) = base.I64_extend_i32_u(r) | -498216206336
	aG = 1
l:
	fn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	m.G0 = g + 32
	j = aG
a:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aH != 0 {
		goto aq
	}
ar:
	m.G0 = c + 128
	m.StepsLeft = b
	return j
A:
	dk = 8503635
	dl = 8453647
	dm = c + 44
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(dn) <= uint32(a3) {
		goto as
	}
at:
	do = 4
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+4))))
	K = dp + a3*40
	dq = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K))), uint32(dk))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+4)), uint32(dl))
	dr = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+8)), uint32(dm))
	ds = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+32)), uint32(ds))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+24)), uint32(dq))
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	du = dt + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+8)), uint32(du))
	goto B
as:
	m.StepsLeft = b - 1
	Fn5250(m, s)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	fE = m.G1
	cq = 40
	*(*int32)(unsafe.Add(a, uint32(fE+cq))) = aF
	cr = 8530192
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF+cq)))
	m.StepsLeft = b - 1
	cs = Fn927(m, fG)
	a = m.M
	b = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, _consts[10]))
	if fH < 0 {
		goto av
	}
	m.StepsLeft = b - 1
	fI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ct = fI
aw:
	fJ = *(*int32)(unsafe.Add(a, _consts[11]))
	fK = *(*int32)(unsafe.Add(a, _consts[12]))
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if fL == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	fM = Fn1018(m, cr)
	a = m.M
	b = m.StepsLeft
	aJ = 25925896
	m.StepsLeft = b - 1
	fN = Fn985(m, cr, fM, 1, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aJ)
	a = m.M
	b = m.StepsLeft
ax:
	m.StepsLeft = b - 1
	fO = Fn1018(m, cs)
	a = m.M
	b = m.StepsLeft
	cu = 25925896
	m.StepsLeft = b - 1
	fP = Fn985(m, cs, fO, 1, cu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = fK
	*(*int32)(unsafe.Add(a, _consts[11])) = fJ
	if base.B2i32(ct == 0) == 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	fs = m.G1
	cl = 40
	*(*int32)(unsafe.Add(a, uint32(fs+cl))) = b4
	cm = 8530256
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft+cl)))
	m.StepsLeft = b - 1
	cn = Fn927(m, fu)
	a = m.M
	b = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, _consts[10]))
	if fv < 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	fw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	co = fw
aC:
	fx = *(*int32)(unsafe.Add(a, _consts[11]))
	fy = *(*int32)(unsafe.Add(a, _consts[12]))
	fz = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if fz == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	fA = Fn1018(m, cm)
	a = m.M
	b = m.StepsLeft
	aI = 25925896
	m.StepsLeft = b - 1
	fB = Fn985(m, cm, fA, 1, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aI)
	a = m.M
	b = m.StepsLeft
aD:
	m.StepsLeft = b - 1
	fC = Fn1018(m, cn)
	a = m.M
	b = m.StepsLeft
	cp = 25925896
	m.StepsLeft = b - 1
	fD = Fn985(m, cn, fC, 1, cp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = fy
	*(*int32)(unsafe.Add(a, _consts[11])) = fx
	if base.B2i32(co == 0) == 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	bU = -64
	m.StepsLeft = b - 1
	eS = Fn1672(m, l0, l2-bU, c-bU)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		goto N
	}
	j = 0
	goto a
aH:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aq = c + 112
	dv = m.G0
	O = dv - 16
	m.G0 = O
	dw = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	a5 = Fn918(m, dw, 1, O+8)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 0
	cv = *(*int64)(unsafe.Add(a, uint32(O)+8))
	cw = 1000000000
	cx = base.I64_div_u_s(cv, cw)
	*(*int64)(unsafe.Add(a, uint32(aq))) = cx
	fR = cv - cx*cw
	*(*uint32)(unsafe.Add(a, uint32(aq)+8)) = uint32(fR)
aK:
	m.G0 = O + 16
	dy = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dz = base.I32_div_s(dy, int32(1000))
	fS = *(*int64)(unsafe.Add(a, uint32(c)+112))
	cy = base.I64_extend_i32_s(dz) + fS*1000000
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+67)))
	if dA != 1 {
		goto m
	}
	dB = 0
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if a7 == dB {
		goto m
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+64)))
	if uint32(a8) <= 255 {
		goto aI
	}
	m.StepsLeft = b - 1
	f2 = m.T0[a7].(func(*base.Module, float64, int32, int32) float64)(m, base.F64_convert_i64_s(cy), a8, l0)
	a = m.M
	b = m.StepsLeft
	aR = base.F64_div(f2, float64(1000))
	if base.F64_le(base.F64_abs(aR), float64(8.64e+15)) == 0 {
		am = math.Float64frombits(uint64(0xffffffffffffffff))
		goto e
	}
	cQ = float64(0)
	if base.F64_eq(aR, cQ) != 0 {
		am = cQ
		goto e
	}
	am = base.F64_add(base.F64_trunc(aR), float64(0))
e:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, c+112, dC)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if h == 0 {
		goto aL
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	w = *(*int32)(unsafe.Add(a, uint32(v)+788))
	if w == 0 {
		goto aM
	}
	bc = P + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if bd == 0 {
		goto aN
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	dJ = Fn1015(m, dH, dI)
	a = m.M
	b = m.StepsLeft
	if dJ != 0 {
		goto aO
	}
	bf = bc
aP:
	bg = bf - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
f:
	dN = *(*int32)(unsafe.Add(a, uint32(v)+788))
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = dO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh == 0 {
		goto aQ
	}
aR:
	bi = dN
aS:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(dP)
	fU = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fU
	m.StepsLeft = b - 1
	dQ = Fn1463(m, l0, bi, c+16, am, 0, l2)
	a = m.M
	b = m.StepsLeft
	j = dQ
	goto a
aJ:
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(dx+40))) = a5
	goto aK
m:
	aK = base.I64_div_s(cy, int64(1000))
	cz = aK >> 63
	if 8640000000000000 < uint64(aK^cz-cz) {
		goto aT
	}
	cR = base.F64_convert_i64_s(aK)
aU:
	am = cR
	goto e
aT:
	cR = math.Float64frombits(uint64(0xffffffffffffffff))
	goto aU
aL:
	bi = 0
	goto aS
aN:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	l = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 86400
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 3
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(l)+132)) = cA
	fT = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(l)+140)) = fT
	dD = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(l)+148)) = uint16(dD)
	*(*int64)(unsafe.Add(a, uint32(l)+152)) = cA
	m.StepsLeft = b - 1
	Fn6460(m, l)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = dE - a9
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba == 0 {
		goto aW
	}
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(v)+788))
	*(*int32)(unsafe.Add(a, uint32(v)+788)) = l
	if bb == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	dF = Fn6462(m, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(v)+788))
	if dG != 0 {
		goto f
	}
aY:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(v)+788)) = 0
	goto aY
aW:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto aX
aO:
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 3
	Q = *(*int32)(unsafe.Add(a, uint32(w)+128))
	*(*int32)(unsafe.Add(a, uint32(w)+128)) = h
	if Q == 0 {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	be = dK - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
n:
	dL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = dL + 1
	m.StepsLeft = b - 1
	Fn6460(m, w)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = dM
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto aR
E:
	u = c + 32
	aM = *(*int64)(unsafe.Add(a, uint32(t)))
	if aM&-4294967296 == -498216206336 {
		goto aZ
	}
	aO = aM
a0:
	if aO&-4294967296 == -498216206336 {
		goto a1
	}
	A = aO
a2:
	if A&-4294967296 == -489626271744 {
		goto a3
	}
	if uint64(A) <= 18446743536838639615 {
		goto a4
	}
	m.StepsLeft = b - 1
	ez = Fn1672(m, l0, t, c+112)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto a5
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(c)+112))
	ao = f5
a6:
	if base.F64_le(base.F64_abs(ao), float64(8.64e+15)) == 0 {
		B = math.Float64frombits(uint64(0xffffffffffffffff))
		goto c
	}
	cY = float64(0)
	if base.F64_eq(ao, cY) != 0 {
		B = cY
		goto c
	}
	B = base.F64_add(base.F64_trunc(ao), float64(0))
c:
	V = 0
	eA = m.G0
	f = eA - 32
	m.G0 = f
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	bI = 12
	bJ = l0 + bI
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eB
	bK = f + bI
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if eC&1 == V {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	eD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+eD<<3)))
	eE = *(*int32)(unsafe.Add(a, uint32(bL-16)))
	if bM == eE {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bH
	m.StepsLeft = b - 1
	eF = Fn6852(m, l0, f+24, 7, bK)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eH
	if eF == 0 {
		aw = V
		goto p
	}
o:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bN
	eI = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(eI)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	m.StepsLeft = b - 1
	q = Fn6851(m, l0, 25361976, bK, f+16)
	a = m.M
	b = m.StepsLeft
	if q == bN {
		aw = V
		goto p
	}
	G = -523986010112
	*(*int64)(unsafe.Add(a, uint32(q+72))) = G
	*(*int64)(unsafe.Add(a, uint32(q - -64))) = G
	*(*int64)(unsafe.Add(a, uint32(q+56))) = G
	*(*int64)(unsafe.Add(a, uint32(q+48))) = G
	*(*int64)(unsafe.Add(a, uint32(q+40))) = G
	*(*int64)(unsafe.Add(a, uint32(q+32))) = G
	if base.F64_ne(B, B) != 0 {
		goto a7
	}
	cZ = B
a8:
	*(*float64)(unsafe.Add(a, uint32(q+16))) = cZ
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(eJ-16))) = base.I64_extend_i32_u(q) | -498216206336
	aw = 1
p:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL
	m.G0 = f + 32
	j = aw
	goto a
D:
	ar = c + 112
	dR = m.G0
	R = dR - 16
	m.G0 = R
	dS = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	bj = Fn918(m, dS, 1, R+8)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 0
	cB = *(*int64)(unsafe.Add(a, uint32(R)+8))
	cC = 1000000000
	cD = base.I64_div_u_s(cB, cC)
	*(*int64)(unsafe.Add(a, uint32(ar))) = cD
	fV = cB - cD*cC
	*(*uint32)(unsafe.Add(a, uint32(ar)+8)) = uint32(fV)
ba:
	m.G0 = R + 16
	dU = *(*int32)(unsafe.Add(a, uint32(c)+120))
	dV = base.I32_div_s(dU, int32(1000))
	fW = *(*int64)(unsafe.Add(a, uint32(c)+112))
	cE = base.I64_extend_i32_s(dV) + fW*1000000
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+67)))
	if dW != 1 {
		goto q
	}
	dX = 0
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[15]))))
	if bl == dX {
		goto q
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+64)))
	if uint32(bm) <= 255 {
		goto aH
	}
	m.StepsLeft = b - 1
	f3 = m.T0[bl].(func(*base.Module, float64, int32, int32) float64)(m, base.F64_convert_i64_s(cE), bm, l0)
	a = m.M
	b = m.StepsLeft
	aS = base.F64_div(f3, float64(1000))
	if base.F64_le(base.F64_abs(aS), float64(8.64e+15)) == 0 {
		I = math.Float64frombits(uint64(0xffffffffffffffff))
		goto g
	}
	cS = float64(0)
	if base.F64_eq(aS, cS) != 0 {
		I = cS
		goto g
	}
	I = base.F64_add(base.F64_trunc(aS), float64(0))
g:
	bn = 32
	S = c + bn
	T = 0
	dY = m.G0
	d = dY - bn
	m.G0 = d
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	bp = 12
	bq = l0 + bp
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dZ
	br = d + bp
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if d0&1 == T {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	d1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+d1<<3)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bs-16)))
	if bt == d2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bo
	m.StepsLeft = b - 1
	d3 = Fn6852(m, l0, d+24, 7, br)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if d3 == 0 {
		as = T
		goto s
	}
r:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bu
	d6 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(d6)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	o = Fn6851(m, l0, 25361976, br, d+16)
	a = m.M
	b = m.StepsLeft
	if o == bu {
		as = T
		goto s
	}
	E = -523986010112
	*(*int64)(unsafe.Add(a, uint32(o+72))) = E
	*(*int64)(unsafe.Add(a, uint32(o - -64))) = E
	*(*int64)(unsafe.Add(a, uint32(o+56))) = E
	*(*int64)(unsafe.Add(a, uint32(o+48))) = E
	*(*int64)(unsafe.Add(a, uint32(o+40))) = E
	*(*int64)(unsafe.Add(a, uint32(o+32))) = E
	if base.F64_ne(I, I) != 0 {
		goto bb
	}
	cU = I
bc:
	*(*float64)(unsafe.Add(a, uint32(o+16))) = cU
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(d7-16))) = base.I64_extend_i32_u(o) | -498216206336
	as = 1
s:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	m.G0 = d + 32
	j = as
	goto a
a9:
	dT = m.G1
	*(*int32)(unsafe.Add(a, uint32(dT+40))) = bj
	goto ba
q:
	aL = base.I64_div_s(cE, int64(1000))
	cF = aL >> 63
	if 8640000000000000 < uint64(aL^cF-cF) {
		goto bd
	}
	cT = base.F64_convert_i64_s(aL)
be:
	I = cT
	goto g
bd:
	cT = math.Float64frombits(uint64(0xffffffffffffffff))
	goto be
bb:
	cU = math.Float64frombits(uint64(0x7ff8000000000000))
	goto bc
aZ:
	*(*uint32)(unsafe.Add(a, uint32(c)+56)) = uint32(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ea
	bv = 0
	bw = c + 56
	m.StepsLeft = b - 1
	eb = Fn1120(m, l0, bw, c+104)
	a = m.M
	b = m.StepsLeft
	if eb != 0 {
		goto bf
	}
	bF = bv
bg:
	et = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	j = bF
	goto a
bh:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	fX = *(*int64)(unsafe.Add(a, uint32(t)))
	aO = fX
	goto a0
bf:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ec != 8 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0 + 52
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ed
	m.StepsLeft = b - 1
	ee = Fn6883(m, l0, bw, c+120)
	a = m.M
	b = m.StepsLeft
	if ee != 0 {
		goto bi
	}
	bE = bv
bj:
	er = *(*int32)(unsafe.Add(a, uint32(c)+112))
	es = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	bF = bE
	goto bg
bi:
	aN = *(*int64)(unsafe.Add(a, uint32(c)+120))
	if uint64(aN) < 18446743528248705024 {
		goto bk
	}
	an = base.F64_convert_i32_s(base.I32_wrap_i64(aN))
bl:
	if base.F64_le(base.F64_abs(an), float64(8.64e+15)) == 0 {
		N = math.Float64frombits(uint64(0xffffffffffffffff))
		goto t
	}
	cV = float64(0)
	if base.F64_eq(an, cV) != 0 {
		N = cV
		goto t
	}
	N = base.F64_add(base.F64_trunc(an), float64(0))
t:
	U = 0
	ef = m.G0
	e = ef - 32
	m.G0 = e
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	by = 12
	bz = l0 + by
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eg
	bA = e + by
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if eh&1 == U {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+ei<<3)))
	ej = *(*int32)(unsafe.Add(a, uint32(bB-16)))
	if bC == ej {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx
	m.StepsLeft = b - 1
	ek = Fn6852(m, l0, e+24, 7, bA)
	a = m.M
	b = m.StepsLeft
	el = *(*int32)(unsafe.Add(a, uint32(e)+16))
	em = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	if ek == 0 {
		at = U
		goto v
	}
u:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bD
	en = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(en)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	p = Fn6851(m, l0, 25361976, bA, e+16)
	a = m.M
	b = m.StepsLeft
	if p == bD {
		at = U
		goto v
	}
	F = -523986010112
	*(*int64)(unsafe.Add(a, uint32(p+72))) = F
	*(*int64)(unsafe.Add(a, uint32(p - -64))) = F
	*(*int64)(unsafe.Add(a, uint32(p+56))) = F
	*(*int64)(unsafe.Add(a, uint32(p+48))) = F
	*(*int64)(unsafe.Add(a, uint32(p+40))) = F
	*(*int64)(unsafe.Add(a, uint32(p+32))) = F
	if base.F64_ne(N, N) != 0 {
		goto bm
	}
	cW = N
bn:
	*(*float64)(unsafe.Add(a, uint32(p+16))) = cW
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(eo-16))) = base.I64_extend_i32_u(p) | -498216206336
	at = 1
v:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	m.G0 = e + 32
	bE = at
	goto bj
bk:
	an = base.F64_reinterpret_i64(aN)
	goto bl
bm:
	cW = math.Float64frombits(uint64(0x7ff8000000000000))
	goto bn
a1:
	au = 0
	m.StepsLeft = b - 1
	ex = Fn6869(m, l0, au, t)
	a = m.M
	b = m.StepsLeft
	if ex == au {
		j = au
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(t)))
	A = fY
	goto a2
bo:
	m.StepsLeft = b - 1
	f6 = Fn1378(m, l0, bG)
	a = m.M
	b = m.StepsLeft
	B = f6
	goto c
a3:
	av = base.I32_wrap_i64(A)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ey&16 != 0 {
		m.StepsLeft = b - 1
		f4 = Fn1378(m, l0, av)
		a = m.M
		b = m.StepsLeft
		B = f4
		goto c
	}
	m.StepsLeft = b - 1
	bG = Fn5955(m, av, l0)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto bo
	}
	j = 0
	goto a
a5:
	j = 0
	goto a
a4:
	if uint64(A) < 18446743528248705024 {
		goto bp
	}
	cX = base.F64_convert_i32_s(base.I32_wrap_i64(A))
bq:
	ao = cX
	goto a6
bp:
	cX = base.F64_reinterpret_i64(A)
	goto bq
a7:
	cZ = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a8
F:
	if uint64(ae) < 18446743528248705024 {
		goto br
	}
	c0 = base.F64_convert_i32_s(base.I32_wrap_i64(ae))
bs:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = c0
	goto G
br:
	c0 = base.F64_reinterpret_i64(ae)
	goto bs
H:
	if uint64(af) < 18446743528248705024 {
		goto bt
	}
	c1 = base.F64_convert_i32_s(base.I32_wrap_i64(af))
bu:
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = c1
	goto I
bt:
	c1 = base.F64_reinterpret_i64(af)
	goto bu
w:
	if uint32(l1) < 5 {
		goto L
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	if uint64(ai) <= 18446743536838639615 {
		goto bv
	}
	bS = 0
	m.StepsLeft = b - 1
	eQ = Fn1672(m, l0, l2+48, c+80)
	a = m.M
	b = m.StepsLeft
	if eQ == bS {
		j = bS
		goto a
	}
bw:
	if l1 == 5 {
		goto M
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	if uint64(aj) <= 18446743536838639615 {
		goto bx
	}
	bT = 0
	m.StepsLeft = b - 1
	eR = Fn1672(m, l0, l2+56, c+72)
	a = m.M
	b = m.StepsLeft
	if eR == bT {
		j = bT
		goto a
	}
by:
	if uint32(l1) < 7 {
		aT = float64(0)
		goto j
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	if 18446743536838639615 < uint64(ak) {
		goto aG
	}
	if uint64(ak) < 18446743528248705024 {
		goto bz
	}
	c6 = base.F64_convert_i32_s(base.I32_wrap_i64(ak))
bA:
	aT = c6
	goto j
bB:
	bR = 0
	m.StepsLeft = b - 1
	eP = Fn1672(m, l0, l2+40, c+88)
	a = m.M
	b = m.StepsLeft
	if eP == bR {
		j = bR
		goto a
	}
	goto w
J:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(ag) <= 18446743536838639615 {
		goto bC
	}
	bQ = 0
	m.StepsLeft = b - 1
	eO = Fn1672(m, l0, l2+32, c+96)
	a = m.M
	b = m.StepsLeft
	if eO == bQ {
		j = bQ
		goto a
	}
bD:
	if l1 == 3 {
		goto K
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if 18446743536838639615 < uint64(ah) {
		goto bB
	}
	if uint64(ah) < 18446743528248705024 {
		goto bE
	}
	c3 = base.F64_convert_i32_s(base.I32_wrap_i64(ah))
bF:
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = c3
	goto w
bC:
	if uint64(ag) < 18446743528248705024 {
		goto bG
	}
	c2 = base.F64_convert_i32_s(base.I32_wrap_i64(ag))
bH:
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = c2
	goto bD
bG:
	c2 = base.F64_reinterpret_i64(ag)
	goto bH
bE:
	c3 = base.F64_reinterpret_i64(ah)
	goto bF
bv:
	if uint64(ai) < 18446743528248705024 {
		goto bI
	}
	c4 = base.F64_convert_i32_s(base.I32_wrap_i64(ai))
bJ:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = c4
	goto bw
bI:
	c4 = base.F64_reinterpret_i64(ai)
	goto bJ
bx:
	if uint64(aj) < 18446743528248705024 {
		goto bK
	}
	c5 = base.F64_convert_i32_s(base.I32_wrap_i64(aj))
bL:
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = c5
	goto by
bK:
	c5 = base.F64_reinterpret_i64(aj)
	goto bL
bz:
	c6 = base.F64_reinterpret_i64(ak)
	goto bA
O:
	c7 = float64(0)
	if base.F64_eq(C, c7) != 0 {
		D = c7
		goto x
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(C)&9223372036854775807) {
		D = C
		goto x
	}
	D = base.F64_add(base.F64_trunc(C), float64(0))
x:
	if base.F64_le(D, float64(99)) != 0 {
		goto bM
	}
	c8 = D
bN:
	if base.F64_ge(D, float64(0)) != 0 {
		goto bO
	}
	c9 = D
bP:
	da = c9
	goto P
bM:
	c8 = base.F64_add(D, float64(1900))
	goto bN
bO:
	c9 = c8
	goto bP
Q:
	dc = aY
	goto R
S:
	dd = aZ
	goto T
U:
	de = a0
	goto V
W:
	df = a1
	goto X
Y:
	Y = 0
	goto af
aa:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	n = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 86400
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 3
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(n)+132)) = cG
	fZ = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(n)+140)) = fZ
	eT = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(n)+148)) = uint16(eT)
	*(*int64)(unsafe.Add(a, uint32(n)+152)) = cG
	m.StepsLeft = b - 1
	Fn6460(m, n)
	a = m.M
	b = m.StepsLeft
	eU = *(*int32)(unsafe.Add(a, uint32(i)))
	bW = eU - bV
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	if bW == 0 {
		goto bR
	}
bS:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+788))
	*(*int32)(unsafe.Add(a, uint32(x)+788)) = n
	if bX == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	eV = Fn6462(m, bX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, uint32(x)+788))
	if eW != 0 {
		goto d
	}
bT:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(x)+788)) = 0
	goto bT
bR:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto bS
ab:
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 3
	X = *(*int32)(unsafe.Add(a, uint32(y)+128))
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = i
	if X == 0 {
		goto y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	b0 = e0 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
y:
	e1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e1 + 1
	m.StepsLeft = b - 1
	Fn6460(m, y)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = e2
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto ae
ag:
	dg = base.F64_add(base.F64_mul(db, float64(8.64e+07)), J)
	goto ah
ai:
	a2 = dg
	goto aj
ak:
	L = base.I64_trunc_sat_f64_s(a2)
	if Y != 0 {
		goto bU
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	b4 = Fn1044(m, k)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto aA
	}
	b5 = k + 24
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if e7 != 0 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 657
	f1 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f1
	cL = 1000
	cM = base.I64_div_s(L, cL)
	aQ = (L-cM*cL)>>63 + cM
	if aQ < -8640000000000 {
		goto bX
	}
	cN = aQ
bY:
	if 8640000000000 < aQ {
		goto bZ
	}
	cO = cN
b0:
	m.StepsLeft = b - 1
	e8 = Fn6465(m, b5, k+72, cO, c+8)
	a = m.M
	b = m.StepsLeft
	ax = 0
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	b6 = Z & 128
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b7 = Z & 15
	if b7 == ax {
		az = ax
		aA = ax
		goto h
	}
	b8 = m.G1
	aa = b8 + 52
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fa != b9&1073741823 {
		aE = 63
		goto i
	}
	if Z&3 != 1 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ca == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ca - 1
	aF = 0
b1:
	if aF != 0 {
		goto au
	}
	cd = e8
b2:
	al = L - base.I64_extend_i32_s(cd)
	goto al
bU:
	e5 = m.G0
	z = e5 - 32
	m.G0 = z
	cH = 1000
	cI = base.I64_div_s(L, cH)
	aP = (L-cI*cH)>>63 + cI
	if aP < -8640000000000 {
		goto b3
	}
	cJ = aP
b4:
	if 8640000000000 < aP {
		goto b5
	}
	cK = cJ
b6:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 657
	f0 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = f0
	m.StepsLeft = b - 1
	e6 = Fn6465(m, Y, Y+48, cK, z+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + 32
	cd = e6
	goto b2
b3:
	cJ = -8639999913600
	goto b4
b5:
	cK = 8640000000000
	goto b6
bV:
	m.StepsLeft = b - 1
	Fn6461(m, b5)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	cN = -8639999913600
	goto bY
bZ:
	cO = 8640000000000
	goto b0
i:
	aF = aE
	goto b1
h:
	aB = k + 4
b7:
	di++
	if di&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	fb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aB))), base.Ui32(aC), base.Ui32(az)))
	if aC != fb {
		goto b7
	}
	aD = 0
	if base.B2i32(b7 == aD)|base.B2i32(b6 == aD) == aD {
		goto b8
	}
b9:
	ab = 0
	if base.B2i32(e9 == ab)&base.B2i32(ab <= aC) != 0 {
		aE = ab
		goto i
	}
	fc = base.AtomicNotify(m, aB, int32(0), int32(1))
	aE = ab
	goto i
z:
	if b6 != 0 {
		goto ca
	}
cb:
	cb = b9 << 1 & (Z << 29) >> 31 & 2147483647
	cc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ay
	if ay == b8+124 {
		az = cb
		aA = aa
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ay-4))) = cc
	az = cb
	aA = aa
	goto h
ca:
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = k + 16
	goto cb
b8:
	*(*int32)(unsafe.Add(a, uint32(aA)+80)) = 0
	goto b9
am:
	ap = math.Float64frombits(uint64(0xffffffffffffffff))
	goto an
ao:
	dh = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ap
aq:
	fp = 8
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	fr = fq - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aH)+8)), uint32(fr))
	goto ar
aB:
	co = 0
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aF
av:
	ct = 0
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto az
}
func Fn2203(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bL, b, o, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var v, bY, bZ, b0, U, w, V, W, d, aA, b1, C, b2, b3, b4, b5 int32
	var aB, b6, b7, b8, X, b9, x, ca, cb, aC, cc, cd, aD, D, ce, cf int32
	var cg, ch, aE, ci, cj, ck, Y, cl, y, cm, cn, aF, co, cp, aG, Z int32
	var cq, cr, cs, aH, E, ct, cu, p, aa, cv, ab, k, cw, aI, aJ, F int32
	var ac, f, cx, cy, cz, ad, cA, aK, aL, aM, ae, cB, G, aN, aO, aP int32
	var H, q, z, I, af, cC, cD, cE, aQ, aR, aS, J, cF, ag, l, cG int32
	var aT, aU, K, ah, g, cH, cI, cJ, ai, cK, aV, aW, aX, aj, cL, L int32
	var aY, aZ, a0, N, r, A, O, ak, cM, cN, cO, a1, a2, al, P, am int32
	var a3, a4, Q, cP, cQ, a5, a6, a7, a8, n, cR, cS, a9, cT, cU, ba int32
	var cV, cW, bb, cX, cY, bc, an, bd, cZ, R, c0, be, c1, c2, bf, c3 int32
	var bg, bh, c4, ao, bi, bj, c5, c6, c7, c8, ap, s, aq, bk, bl, ar int32
	var bm, bn, as, t, at, bo, bp, bq, br, c9, bs, au, S, da, db, dc int32
	var av, bt, bu, aw, bv, bw, ax, bx, by, B, bz, ay, bA, T, bB, bC int32
	var dd, az, bD, bE, de, bF, h, bG, e, i, bH, u int32
	var bI, bJ, bK int64
	j = 0
	bL = m.G0
	b = bL - 176
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l0 == j {
		goto w
	}
	if o == 3 {
		goto x
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if bV|bW != 0 {
		goto c
	}
	u = j
d:
	m.G0 = b + 176
	m.StepsLeft = c
	return u
y:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8590894
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bH == i {
		u = e
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, bH)
	a = m.M
	c = m.StepsLeft
	u = e
	goto d
j:
	aA = l1 + 1
	if w != 0 {
		goto z
	}
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = b1 + w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if b2 != 0 {
		goto B
	}
	D = C
C:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if ce != 0 {
		goto D
	}
	Z = D
E:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cq == Z {
		goto F
	}
	aH = Z
G:
	E = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*uint8)(unsafe.Add(a, uint32(ct+aH))) = uint8(E)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cu + 1
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bI
	p = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 77309411346
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bI
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(E)
	if l0 == E {
		goto H
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25543348
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(J)
	m.StepsLeft = c - 1
	Fn8517(m, cF, b+72, b+164)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ag <= J {
		goto I
	}
	ah = ag
	g = J
J:
	if ah != 15 {
		r = ah
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(g) <= uint32(cH) {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	cJ = Fn11088(m, b+8, g-cI, 32)
	a = m.M
	c = m.StepsLeft
	if cJ != 0 {
		goto n
	}
	h = 3
b:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bG == p {
		e = h
		i = d
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bG)
	a = m.M
	c = m.StepsLeft
	e = h
	i = d
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 77309411328
	U = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	w = 3
	V = U
	W = j
	d = U
	goto j
c:
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 77309411328
	v = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if uint32(o) < 19 {
		goto K
	}
	m.StepsLeft = c - 1
	bY = Fn11088(m, b+40, o, 32)
	a = m.M
	c = m.StepsLeft
	if bY == 0 {
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = o
	V = bZ
	W = b0
	d = v
	goto j
M:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+15)))
	if bX != 23130 {
		u = j
		goto d
	}
	goto c
w:
	if o == 3 {
		goto N
	}
O:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch bO {
	case 0:
		goto c
	default:
	case 4:
		goto P
	}
Q:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	switch bQ {
	case 0:
		goto c
	default:
		u = j
		goto d
	case 2:
		goto M
	}
N:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if bM^28277|(bN^100) == 0 {
		goto g
	}
	goto O
P:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+10))
	if bP == 2054847066 {
		goto c
	}
	goto Q
x:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if bR^28277|(bS^100) == 0 {
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if bT != 0 {
		goto g
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if bU != 0 {
		goto g
	}
	u = j
	goto d
K:
	w = o
	V = v
	W = j
	d = v
	goto j
L:
	e = 3
	i = v
	goto a
z:
	base.MemoryCopy(m, V+W, aA, w)
	goto A
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b3 == C {
		goto R
	}
	aB = C
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b7 = 95
	*(*uint8)(unsafe.Add(a, uint32(aB+b6))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if uint32(b9) < uint32(X+x) {
		goto T
	}
	aC = X
U:
	if x != 0 {
		goto V
	}
W:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = cd + x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	D = aD
	goto C
R:
	m.StepsLeft = c - 1
	b4 = Fn11088(m, b+40, 1, 32)
	a = m.M
	c = m.StepsLeft
	if b4 != 0 {
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
		aB = b5
		goto S
	}
	e = 3
	i = d
	goto a
T:
	m.StepsLeft = c - 1
	ca = Fn11088(m, b+40, x, 32)
	a = m.M
	c = m.StepsLeft
	if ca != 0 {
		cb = *(*int32)(unsafe.Add(a, uint32(b)+44))
		aC = cb
		goto U
	}
	e = 3
	i = d
	goto a
V:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, cc+aC, l1+10, x)
	goto W
D:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cf == D {
		goto X
	}
	aE = D
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cj = 95
	*(*uint8)(unsafe.Add(a, uint32(aE+ci))) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = ck + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	cl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if uint32(cl) < uint32(Y+y) {
		goto Z
	}
	aF = Y
aa:
	if y != 0 {
		goto ab
	}
ac:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = cp + y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	Z = aG
	goto E
X:
	m.StepsLeft = c - 1
	cg = Fn11088(m, b+40, 1, 32)
	a = m.M
	c = m.StepsLeft
	if cg != 0 {
		ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
		aE = ch
		goto Y
	}
	e = 3
	i = d
	goto a
Z:
	m.StepsLeft = c - 1
	cm = Fn11088(m, b+40, y, 32)
	a = m.M
	c = m.StepsLeft
	if cm != 0 {
		cn = *(*int32)(unsafe.Add(a, uint32(b)+44))
		aF = cn
		goto aa
	}
	e = 3
	i = d
	goto a
ab:
	co = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, co+aF, l1+15, y)
	goto ac
F:
	m.StepsLeft = c - 1
	cr = Fn11088(m, b+40, 1, 32)
	a = m.M
	c = m.StepsLeft
	if cr != 0 {
		cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
		aH = cs
		goto G
	}
	e = 3
	i = d
	goto a
ad:
	m.StepsLeft = c - 1
	Fn2187(m, b+72, l1)
	a = m.M
	c = m.StepsLeft
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	if de == 0 {
		goto ae
	}
	h = 0
	goto b
o:
	h = bE | 1
	goto b
p:
	m.StepsLeft = c - 1
	Fn2198(m, b+149, b+164, b+72, b+152)
	a = m.M
	c = m.StepsLeft
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if da&1 != 0 {
		goto af
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+150)))
	switch dc {
	case 0:
		B = 5
		goto h
	case 1:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8590859
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S + 1
	goto p
ah:
	if r == 7 {
		goto ai
	}
	bs = 5
aj:
	h = bs
	goto b
i:
	al = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P == al {
		R = al
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a3 = P & 3
	if a3 != 0 {
		goto ak
	}
	a8 = am
al:
	if 4 <= uint32(P) {
		goto am
	}
an:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an == 0 {
		R = al
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cZ != 45 {
		ap = bd
		s = an
		goto ao
	}
	R = an
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(c0-R) <= 2 {
		goto ap
	}
	bf = R
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = bf + c3
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(bg)+2)) = uint8(bh)
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(bh)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = c4 + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	if ao != 0 {
		goto ar
	}
as:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(bj)+2)) = uint8(c5)
	c6 = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = c8
	s = c7
ao:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	bk = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	bl = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	if ap != 0 {
		goto at
	}
	ar = 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	if s == 0 {
		goto av
	}
	bn = 0
	as = bn
	t = bn
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t+ar))))
	if uint32((at&223-65)&255) < 26 {
		goto ax
	}
	if 10 <= uint32((at-48)&255) {
		goto ay
	}
	bo = 2
az:
	bp = bo | as
	bq = t + 1
	if s != bq {
		as = bp
		t = bq
		goto aw
	}
	au = bp
	S = s
	goto k
H:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25543348
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(aa)
	m.StepsLeft = c - 1
	Fn8515(m, cv, b+72, b+164)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ab <= aa {
		goto aA
	}
	ac = ab
	f = E
aB:
	if ac != 15 {
		q = ac
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(f) <= uint32(cx) {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	cz = Fn11088(m, b+8, f-cy, 32)
	a = m.M
	c = m.StepsLeft
	if cz != 0 {
		goto r
	}
	h = 3
	goto b
aC:
	if q == 7 {
		goto aD
	}
	aS = 5
aE:
	h = aS
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(I) < uint32(z) {
		goto aF
	}
	aR = z
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	goto i
aA:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if cw != 0 {
		F = 15
		goto s
	}
	if k < 0 {
		z = k
		goto l
	}
	if uint32(k) <= 17 {
		goto aH
	}
	if k == 18 {
		goto aI
	}
	aJ = 15
aJ:
	F = aJ
s:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	ac = F
	f = k
	goto aB
aH:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(aI)
	if ab == -124 {
		F = aI
		goto s
	}
	z = k
	goto l
aI:
	aJ = -124
	goto aJ
f:
	if 0 < q {
		goto aC
	}
	z = f
	goto l
r:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad
	cA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	if ad < f {
		goto aK
	}
	aL = ad
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25543348
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(aM)
	m.StepsLeft = c - 1
	Fn8515(m, cA, b+72, b+164)
	a = m.M
	c = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aM < ae {
		q = ae
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if cB != 0 {
		H = 15
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G < 0 {
		q = ae
		goto f
	}
	if G < f {
		goto aM
	}
	if G == f {
		goto aN
	}
	aP = 15
aO:
	H = aP
t:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	q = H
	goto f
aK:
	aL = f
	goto aL
aM:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(G+aK))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aO == -124 {
		H = aN
		goto t
	}
	q = aO
	goto f
aN:
	aP = -124
	goto aO
aF:
	af = z - I
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(cC-I) < uint32(af) {
		goto aP
	}
	aQ = I
aQ:
	aR = aQ + af
	goto aG
aP:
	m.StepsLeft = c - 1
	cD = Fn11088(m, b+8, af, 32)
	a = m.M
	c = m.StepsLeft
	if cD == 0 {
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = cE
	goto aQ
aD:
	aS = 3
	goto aE
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(O) < uint32(A) {
		goto aR
	}
	a2 = A
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	goto i
I:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if cG != 0 {
		K = 15
		goto u
	}
	if l < 0 {
		A = l
		goto m
	}
	if uint32(l) <= 17 {
		goto aT
	}
	if l == 18 {
		goto aU
	}
	aU = 15
aV:
	K = aU
u:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	ah = K
	g = l
	goto J
aT:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l+p))) = uint8(aT)
	if ag == -124 {
		K = aT
		goto u
	}
	A = l
	goto m
aU:
	aU = -124
	goto aV
e:
	if 0 < r {
		goto ah
	}
	A = g
	goto m
n:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ai
	cK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	if ai < g {
		goto aW
	}
	aW = ai
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25543348
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(aX)
	m.StepsLeft = c - 1
	Fn8517(m, cK, b+72, b+164)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aX < aj {
		r = aj
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if cL != 0 {
		N = 15
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L < 0 {
		r = aj
		goto e
	}
	if L < g {
		goto aY
	}
	if g == L {
		goto aZ
	}
	a0 = 15
a0:
	N = a0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	r = N
	goto e
aW:
	aW = g
	goto aX
aY:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(L+aV))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aZ == -124 {
		N = aY
		goto v
	}
	r = aZ
	goto e
aZ:
	a0 = -124
	goto a0
aR:
	ak = A - O
	cM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(cM-O) < uint32(ak) {
		goto a1
	}
	a1 = O
a2:
	a2 = a1 + ak
	goto aS
a1:
	m.StepsLeft = c - 1
	cN = Fn11088(m, b+8, ak, 32)
	a = m.M
	c = m.StepsLeft
	if cN == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = cO
	goto a2
ak:
	a4 = a3
	Q = am
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cP == 95 {
		goto a4
	}
a5:
	a5 = 1
	a6 = Q + a5
	a7 = a4 - a5
	if a7 != 0 {
		a4 = a7
		Q = a6
		goto a3
	}
	a8 = a6
	goto al
a4:
	cQ = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cQ)
	goto a5
am:
	n = a8
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cR == 95 {
		goto a7
	}
a8:
	a9 = n + 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cT == 95 {
		goto a9
	}
ba:
	ba = n + 2
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cV == 95 {
		goto bb
	}
bc:
	bb = n + 3
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cX == 95 {
		goto bd
	}
be:
	bc = n + 4
	if bc != P+am {
		n = bc
		goto a6
	}
	goto an
a7:
	cS = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cS)
	goto a8
a9:
	cU = 45
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cU)
	goto ba
bb:
	cW = 45
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(cW)
	goto bc
bd:
	cY = 45
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto be
ap:
	be = 3
	m.StepsLeft = c - 1
	c1 = Fn11088(m, b+8, be, 32)
	a = m.M
	c = m.StepsLeft
	if c1 == 0 {
		bE = be
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = c2
	goto aq
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, bi+3, bi, ao)
	goto as
at:
	ar = ap
	goto au
av:
	bm = 0
	au = bm
	S = bm
	goto k
ay:
	br = 0
	if base.B2i32(base.B2i32(t == br)|base.B2i32(at != 45) == br)&base.B2i32(uint32(t+1) < uint32(s)) != 0 {
		au = as
		S = t
		goto k
	}
	c9 = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(c9)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	goto p
ax:
	bo = 1
	goto az
ai:
	bs = 3
	goto aj
h:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	if bz != 0 {
		goto bf
	}
bg:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bA != 0 {
		goto bh
	}
	az = ay
bi:
	if az != bl {
		goto bj
	}
bk:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bk != bD {
		goto bl
	}
bm:
	if B&1 == 0 {
		goto ad
	}
	bE = B
	goto o
bn:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	bt = 0
	bu = base.B2i32(av == bt)
	if bu|bu == bt {
		goto bo
	}
bp:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	bv = 0
	bw = base.B2i32(aw == bv)
	if bw|bw == bv {
		goto bq
	}
br:
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+86)))
	bx = 0
	by = base.B2i32(ax == bx)
	if by|by == bx {
		goto bs
	}
bt:
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(ax)
	B = 0
	goto h
af:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if db == 0 {
		goto bn
	}
	B = 5
	goto h
ag:
	B = 3
	goto h
bo:
	base.MemoryCopy(m, aA, b+72|1, av)
	goto bp
bq:
	base.MemoryCopy(m, l1+10, b+82, aw)
	goto br
bs:
	base.MemoryCopy(m, l1+15, b+87, ax)
	goto bt
bf:
	m.StepsLeft = c - 1
	Fn1062(m, bz)
	a = m.M
	c = m.StepsLeft
	goto bg
bh:
	T = ay
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	if bB != 0 {
		goto bv
	}
bw:
	bC = T + 4
	if uint32(bC) < uint32(ay+bA<<2) {
		T = bC
		goto bu
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	az = dd
	goto bi
bv:
	m.StepsLeft = c - 1
	Fn1062(m, bB)
	a = m.M
	c = m.StepsLeft
	goto bw
bj:
	m.StepsLeft = c - 1
	Fn1062(m, az)
	a = m.M
	c = m.StepsLeft
	goto bk
bl:
	m.StepsLeft = c - 1
	Fn1062(m, bD)
	a = m.M
	c = m.StepsLeft
	goto bm
ae:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if 3 <= uint32(bF) {
		goto y
	}
	h = int32(base.Ui32(int32(197893)) >> (uint(bF<<3&248) % 32))
	goto b
}
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fd, c, fe, aI, ff, fg, fh, b7, fi, b8, aJ, R, fj, b9, fk, ca int32
	var aK, fl, fm, fn, fo, fp, fq, fr, aj, aL, S, cb, h, cc, fs, cd int32
	var ak, ce, ft, aM, cf, fu, cg, ch, ci, fv, aN, cj, fw, ck, cl, fx int32
	var fy, fz, fA, fB, fC, aO, fD, cm, aP, t, fE, fF, fG, C, fH, fI int32
	var fJ, fK, fL, fM, fN, cn, fO, co, cp, fP, K, fQ, cq, aQ, aR, al int32
	var fR, L, aS, fS, am, T, cr, aT, fT, fU, cs, U, an, ct, fV, fW int32
	var fX, fY, fZ, f0, f1, cu, f2, f3, N, u, f4, f5, f6, ao, f7, f8 int32
	var f9, V, ga, aU, gb, W, cv, cw, cx, aV, cy, aW, cz, ap, aX, aY int32
	var aZ, a0, gc, cA, cB, a1, cC, a2, cD, cE, a3, a4, a5, cF, gd, a6 int32
	var cG, a7, cH, a8, a9, ba, cI, cJ, D, bb, ge, cK, gf, cL, bc, gg int32
	var gh, cM, cN, gi, gj, cO, gk, cP, cQ, gl, gm, cR, cS, gn, gp, gq int32
	var bd, be, gr, gs, cT, v, cU, cV, cW, X, Y, gt, cX, gu, gv, gw int32
	var gx, gy, gz, gA, gB, aq, bf, gC, gD, gE, gF, ar, cY, cZ, c0, gG int32
	var as, gH, l, bg, c1, c2, gI, i, c3, w, x, c4, c5, c6, gJ, gK int32
	var c7, bh, gL, gM, gN, c8, c9, da, db, gO, dc, gP, gQ, gR, at, gS int32
	var gT, gU, dd, de, Z, bi, gV, n, gW, gX, gY, gZ, df, dg, g0, dh int32
	var di, bj, o, g1, g2, bk, g3, g4, g5, dj, dk, g6, bl, g7, g8, g9 int32
	var dl, au, ha, dm, bm, dn, bn, do, bo, dp, hb, dq, dr, ds, dt, j int32
	var hc, y, hd, he, hf, hg, hh, hi, hj, du, hk, hl, hm, hn, ho, bp int32
	var hp, hq, hr, hs, dv, dw, dx, dy, ht, dz, bq, hu, hv, hw, hx, hy int32
	var hz, hA, av, br, d, O, bs, dA, hB, hC, aw, dB, bt, bu, hD, dC int32
	var e, dD, hE, hF, hG, E, dE, hH, dF, hI, hJ, dG, hK, hL, dH, hM int32
	var bv, hN, hO, g, bw, aa, p, hP, hQ, hR, hS, dI, dJ, hT, dK, dL int32
	var bx, by, dM, ax, bz, dN, dO, P, bA, dP, F, dQ, dR, z, hU, hV int32
	var hW, hX, dS, dT, hY, dU, dV, bB, hZ, ay, dW, G, Q, h0, dX, h1 int32
	var dY, bC, h2, dZ, h3, h4, h5, d0, f, h6, d1, h7, d2, bD, bE, d3 int32
	var bF, d4, d5, h8, d6, d7, h9, az, d8, d9, ea, eb, ec, aA, bG, ed int32
	var bH, bI, ee, ef, bJ, eg, eh, ei, bK, ej, bL, bM, bN, ia, ek, el int32
	var bO, ib, em, en, ic, bP, id, aB, ie, eo, ab, ig, ih, ii, ep, ij int32
	var ik, il, ac, im, eq, in, ad, er, io, H, es, ip, q, et, iq, ae int32
	var eu, bQ, ev, bR, ir, is, it, iu, iv, ew, iw, ix, iy, ex, iz, ey int32
	var iA, ez, eA, eB, eC, eD, eE, eF, iB, bS, eG, iC, iD, A, bT, iE int32
	var bU, iF, iG, aC, iH, aD, bV, iI, eH, iJ, iK, eI, eJ, iL, r, iM int32
	var iN, iO, iP, eK, eL, iQ, eM, eN, bW, s, iR, iS, bX, iT, iU, iV int32
	var eO, eP, iW, bY, iX, iY, iZ, eQ, aE, i0, eR, bZ, eS, b0, eT, b1 int32
	var eU, i1, eV, eW, eX, eY, k, i2, B, i3, i4, i5, i6, i7, i8, i9 int32
	var eZ, ja, jb, jc, jd, je, b2, jf, jg, af, b3, jh, e0, ji, b4, jj int32
	var jk, I, jl, aF, J, ag, jm, jn, e1, jo, jp, jq, e2, jr, js, jt int32
	var ju, jv, jw, jx, jy, ah, aG, e3, b5, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, e4, ai, jJ, jK, jL, jM int32
	var e5, e6, e7, e8, e9, fa, fb, aH, fc, b6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gW, gX, gY, ha, hk, hp, hP, hQ, hR, hU, hV, hW, iM, iN, iO, i0
	_, _ = ja, jf
	fd = m.G0
	c = fd - 48
	m.G0 = c
	fe = *(*int32)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int64)(unsafe.Add(a, uint32(fe+16)))
	aI = base.I32_wrap_i64(e5)
	if e5&-4294967296 != -498216206336 {
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aI)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if fh != 25377344 {
		goto z
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(aI+16)))
	if e6&-4294967296 != -523986010112 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b8
	aJ = 16
	R = l0 + aJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + aJ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fj
	m.StepsLeft = b - 1
	b9 = Fn1061(m, aJ)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto ab
	}
	S = b9
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(cb) | -498216206336
	h = *(*int32)(unsafe.Add(a, uint32(cb&-1048576)))
	if h != 0 {
		goto ad
	}
ae:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = fC
	aO = S
af:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = 25395892
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fD
	cm = 0
	if aO == cm {
		b4 = cm
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	C = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(C)+792))
	*(*int32)(unsafe.Add(a, uint32(C)+792)) = fH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = C
	fI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+832))
	cn = 3
	if fN&cn == cn {
		N = C
		u = t
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if fO&2048 != 0 {
		N = C
		u = t
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25395684
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	cp = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+32))
	if cp == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	fW = Fn2507(m, l0, cp, c+32)
	a = m.M
	b = m.StepsLeft
	if fW != 0 {
		goto n
	}
ah:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	af = 0
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aP
	if aP != 0 {
		goto ai
	}
	e0 = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e0
	if b3 == 0 {
		b4 = af
		goto B
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b3)+792))
	*(*int32)(unsafe.Add(a, uint32(b3)+792)) = ji - 1
	b4 = af
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25395892
	jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if I != 0 {
		goto ak
	}
al:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jM
	m.G0 = c + 48
	m.StepsLeft = b
	return b4
z:
	fi = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	b8 = fi
	goto A
Z:
	b7 = base.I32_wrap_i64(e6)
	if b7 != 0 {
		b8 = b7
		goto A
	}
	goto aa
ab:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ca = 0
	aK = 16
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl+172)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+968))
	if fo != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3511(m, fk+832)
	a = m.M
	b = m.StepsLeft
	switch ca {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if aL == 0 {
		aO = 0
		goto af
	}
	S = aL
	goto ac
C:
	goto ap
p:
	aL = 0
	goto C
q:
	if aj != 0 {
		aL = aj
		goto C
	}
	if l0 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto p
am:
	m.StepsLeft = b - 1
	fr = Fn1061(m, aK)
	a = m.M
	b = m.StepsLeft
	aj = fr
	goto q
ao:
	m.StepsLeft = b - 1
	fq = Fn1064(m, ca, aK)
	a = m.M
	b = m.StepsLeft
	aj = fq
	goto q
an:
	m.StepsLeft = b - 1
	fp = Fn1063(m, aK, 1)
	a = m.M
	b = m.StepsLeft
	aj = fp
	goto q
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	cc = c + 32
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if fs != 1 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+256))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if ce != 0 {
		goto aq
	}
ar:
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if ci != 0 {
		goto as
	}
at:
	fx = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if fx != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(fA) < uint32(fB) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 19)
	a = m.M
	b = m.StepsLeft
j:
	goto ae
aw:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ft = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	aM = ft
	cf = ce << 2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(cd-fu) <= 1048575 {
		goto j
	}
	cg = 4
	ch = cf - cg
	if ch != 0 {
		aM = aM + cg
		cf = ch
		goto ax
	}
	goto ar
as:
	fv = *(*int32)(unsafe.Add(a, uint32(ak)+80))
	aN = fv
	cj = ci << 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(cd-fw) <= 1048575 {
		goto j
	}
	ck = 4
	cl = cj - ck
	if cl != 0 {
		aN = aN + ck
		cj = cl
		goto ay
	}
	goto at
au:
	m.StepsLeft = b - 1
	fy = Fn1535(m, h, h+28)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		goto aw
	}
	goto av
i:
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	ao = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ao)+792))
	*(*int32)(unsafe.Add(a, uint32(ao)+792)) = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ao
	f8 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f8
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+45)))
	if f9&8 != 0 {
		goto az
	}
	be = 1
	gr = *(*int32)(unsafe.Add(a, uint32(u)+52))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	v = cT<<2 + 16
	cU = 0
	if v == cU {
		X = cU
		goto D
	}
	e8 = base.I64_extend_i32_u(v) * base.I64_extend_i32_u(be)
	cV = base.I32_wrap_i64(e8)
	if uint32(v|be) < 65536 {
		X = cV
		goto D
	}
	if base.I32_wrap_i64(int64(uint64(e8)>>32)) != 0 {
		goto aA
	}
	cW = cV
aB:
	X = cW
D:
	m.StepsLeft = b - 1
	Y = Fn1061(m, X)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto E
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(Y-4))))
	cX = 0
	if base.B2i32(gt&3 == cX)|base.B2i32(X == cX) != 0 {
		goto E
	}
	base.MemoryFill(m, Y, int32(0), X)
E:
	if Y == 0 {
		goto aC
	}
	ar = Y
	cY = cT
aD:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cY
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cZ
	c0 = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(c0)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	gG = 25395104
	as = c + 32
	gH = m.G0
	l = gH - 16
	m.G0 = l
	bg = *(*int32)(unsafe.Add(a, uint32(as)+12))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if c1 == c0 {
		goto aE
	}
	i = c1
aF:
	switch i {
	case 0, 9, 10, 11:
		goto aG
	case 1:
		goto aH
	case 2, 3, 4:
		w = 0
		x = i
		goto b
	case 5, 6, 7:
		goto aI
	default:
	case 13, 14, 15:
		goto aJ
	case 17, 18, 19:
		goto aK
	case 21, 22, 23:
		goto aL
	case 25, 26, 27:
		c3 = i
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	fZ = Fn2465(m, l0, c+32)
	a = m.M
	b = m.StepsLeft
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	cu = 0
	if fZ == cu {
		af = cu
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = f2
	u = f3
	goto i
ag:
	fP = *(*int32)(unsafe.Add(a, 20))
	if fP == 0 {
		goto aM
	}
	K = *(*int32)(unsafe.Add(a, 16))
	fQ = int32(*(*uint8)(unsafe.Add(a, 8)))
	if K != 0 {
		goto aN
	}
	cq = 0
aO:
	aQ = cq << 2
	aR = K + aQ
	al = aR + aQ
	if K == 0 {
		goto aP
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1 < uint32(fR) {
		am = K
		T = aR
		goto r
	}
	L = K + 4
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = L + aQ
	if uint32(al) <= uint32(aS) {
		am = L
		T = aS
		goto r
	}
	fS = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(fS) < 2 {
		L = L + 4
		goto aQ
	}
	am = L
	T = aS
r:
	if T == al {
		goto n
	}
	cr = am
	aT = T
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b - 1
	fU = Fn2507(m, l0, fT, c+32)
	a = m.M
	b = m.StepsLeft
	if fU == 0 {
		goto ah
	}
	cs = 4
	U = aT + cs
	an = cr + cs
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(al) <= uint32(U) {
		goto aT
	}
	ct = 4
	fV = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(fV) < 2 {
		U = U + ct
		an = an + ct
		goto aS
	}
aT:
	if U != al {
		cr = an
		aT = U
		goto aR
	}
	goto n
aM:
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	N = C
	u = t
	goto i
aN:
	cq = int32(1) << (uint(32-fQ) % 32)
	goto aO
aP:
	am = 0
	T = aR
	goto r
k:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = N
	if N != 0 {
		goto aU
	}
	eH = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eH
	if bV != 0 {
		goto aW
	}
aX:
	if aD != 0 {
		af = 0
		goto o
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	eJ = eI & -1048576
	iL = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if iL != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(eJ)+32))
	iM = 48
	iN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	iO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(int32(16))))
	iP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	eK = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if uint32(iP) < uint32(eK) {
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(r)))
	iQ = *(*int32)(unsafe.Add(a, uint32(eL)+968))
	if iQ != 0 {
		goto d
	}
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	eN = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if eN == -1 {
		goto aY
	}
	bW = eN
aZ:
	if uint32(eM) < uint32(bW) {
		goto d
	}
	s = eL + 832
	iR = 5
	iS = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(iS+172)))
	iT = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+968))
	if iU != 0 {
		goto d
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+2349)) = uint16(eO)
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2348)) = uint8(eP)
	*(*uint8)(unsafe.Add(a, uint32(s)+2351)) = uint8(eO)
	*(*int64)(unsafe.Add(a, uint32(s)+2340)) = base.I64_extend_i32_u(eM) | base.I64_extend_i32_u(bW)<<32
	if iV == eP {
		goto a0
	}
	jc = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2316)) = uint8(jc)
	jd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+3196))))
	if jd != 99 {
		goto d
	}
a1:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+3196)), uint32(iR))
	je = *(*int32)(unsafe.Add(a, uint32(s)))
	b2 = *(*int32)(unsafe.Add(a, uint32(je)+68))
	jf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b2)+1260)), base.Ui32(int32(2))))
	jg = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b2)+1276)), uint32(jg))
	m.StepsLeft = b - 1
	Fn7353(m, b2)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(eI+56))) = base.I64_extend_i32_u(iK)
	af = 1
	goto o
G:
	if aC == 0 {
		goto a2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = iH + 1
	aD = 0
	goto k
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	V = c + 32
	ga = *(*int32)(unsafe.Add(a, uint32(u&-1048576)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(ga)+1324))
	gb = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	if gb == 0 {
		goto a3
	}
	W = *(*int32)(unsafe.Add(a, uint32(aU)+48))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+40)))
	cw = 32 - cv
	if W != 0 {
		goto a4
	}
	cx = 0
a5:
	aV = W + cx<<2
	cy = -2
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cz = aW * -480352335
	if uint32(cz) <= 1 {
		goto a6
	}
	ap = cz & cy
a7:
	aX = int32(uint32(ap) >> (uint(cv) % 32))
	aY = aV + aX<<3
	aZ = W + aX<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == 0 {
		a8 = aY
		a9 = aZ
		goto H
	}
	if ap == a0&-2 {
		goto a8
	}
a9:
	cA = -1
	cB = int32(int64(cA<<(uint(cw)%32)) ^ int64(cA))
	a1 = cB & (aX + 1)
	cC = aV + a1<<3
	a2 = W + a1<<2
	cD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cD == 0 {
		a8 = cC
		a9 = a2
		goto H
	}
	cE = a1
	a3 = 2
	a4 = cC
	a5 = cD
	cF = a2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == a5&-2 {
		goto bb
	}
bc:
	a6 = (cE + a3) & cB
	cG = aV + a6<<3
	a7 = W + a6<<2
	cH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cH != 0 {
		cE = a6
		a3 = a3 + 1
		a4 = cG
		a5 = cH
		cF = a7
		goto ba
	}
	a8 = cG
	a9 = a7
H:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(V))) = a8
s:
	cR = 16
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cS == 0 {
		bd = cR
		goto I
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if uint32(gp) < 2 {
		bd = cR
		goto I
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	bd = gq + 16
I:
	e7 = *(*int64)(unsafe.Add(a, uint32(bd)))
	if e7&-4294967296 == -523986010112 {
		goto bd
	}
	aC = base.I32_wrap_i64(e7)
	goto G
a3:
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	goto s
a4:
	cx = int32(1) << (uint(cw) % 32)
	goto a5
a6:
	ap = cy
	goto a7
J:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(V))) = ba
	if uint32(cI) < 2 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = D & -1048576
	ge = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ge != 0 {
		goto g
	}
	cK = bb - -64
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK+int32(uint32(D)>>6)&16380-256)))))
	cL = int32(uint32(D) >> 3)
	if int32(uint32(gf)>>(uint(cL)%32))&1 != 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if gg != 0 {
		goto be
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if gk == 1 {
		goto g
	}
	cP = 1
	cQ = cL&131071 + cP
	gl = 0
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK+int32(uint32(cQ)>>3)&32764-256)))))
	if int32(uint32(gm)>>(uint(cQ)%32))&cP == gl {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3593(m, D)
	a = m.M
	b = m.StepsLeft
g:
	goto s
a8:
	gc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if gc == aW {
		ba = aY
		cI = a0
		cJ = aZ
		goto J
	}
	goto a9
bb:
	gd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if gd == aW {
		ba = a4
		cI = a5
		cJ = cF
		goto J
	}
	goto bc
be:
	gh = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cM = 7
	cN = D & cM
	if cN == cM {
		goto bf
	}
	cO = cN
bg:
	m.StepsLeft = b - 1
	Fn3508(m, gh, D&-8, cO)
	a = m.M
	b = m.StepsLeft
	goto s
bf:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi<<2)+uint32(_consts[5])))
	cO = gj
	goto bg
bd:
	aD = 1
	goto k
aA:
	cW = -1
	goto aB
aC:
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv+172)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+968))
	if gy != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3511(m, gu+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	if bf == 0 {
		aD = be
		goto k
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+52))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	ar = bf
	cY = gF
	goto aD
K:
	goto bk
t:
	bf = 0
	goto K
u:
	if aq != 0 {
		bf = aq
		goto K
	}
	if l0 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto t
bh:
	m.StepsLeft = b - 1
	gB = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	aq = gB
	goto u
bj:
	m.StepsLeft = b - 1
	gA = Fn1064(m, 0, v)
	a = m.M
	b = m.StepsLeft
	aq = gA
	goto u
bi:
	m.StepsLeft = b - 1
	gz = Fn1063(m, v, 1)
	a = m.M
	b = m.StepsLeft
	aq = gz
	goto u
v:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG
	aC = bU
	goto G
L:
	bU = 0
	goto v
bl:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto L
bm:
	iD = m.G0
	A = iD - 1056
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 8446657
	bT = A + 32
	m.StepsLeft = b - 1
	Fn3720(m, bT, 8452071, A+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	iE = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn973(m, iE, 8631474, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = bT
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	if Z != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 12
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iC
	goto L
b:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[20]))
	if c5 == c4 {
		bh = c4
		goto M
	}
	c6 = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(c5)+24))
	if gJ == c6 {
		bh = c6
		goto M
	}
	gK = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if gK&128 != 0 {
		goto bp
	}
	c7 = 1
bq:
	bh = c7
M:
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gM = *(*int32)(unsafe.Add(a, _consts[22]))
	gN = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m.StepsLeft = b - 1
	c8 = Fn5881(m, l0, gG, gL, gM, w, gN)
	a = m.M
	b = m.StepsLeft
	c9 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c8
	da = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = da
	if c8 != 0 {
		goto br
	}
	dd = da
	de = c9
	Z = cZ
bs:
	*(*int32)(unsafe.Add(a, uint32(de))) = dd
	m.G0 = l + 16
	goto bn
aI:
	w = 2
	x = i
	goto b
F:
	w = 16
	x = c3
	goto b
aE:
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if 16 < uint32(c2) {
		c3 = 25
		goto F
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[24]))))
	i = gI
	goto aF
aL:
	w = 12
	x = i
	goto b
aK:
	w = 8
	x = i
	goto b
aH:
	w = 7
	x = i
	goto b
aJ:
	w = 6
	x = i
	goto b
aG:
	w = 4
	x = i
	goto b
bp:
	c7 = 2
	goto bq
br:
	db = 1
	gO = *(*int32)(unsafe.Add(a, uint32(as)))
	if gO != 0 {
		at = db
		goto w
	}
	dc = *(*int32)(unsafe.Add(a, _consts[20]))
	if dc == 0 {
		goto N
	}
	gP = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	if gP == 0 {
		goto N
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if gQ&16 == 0 {
		at = db
		goto w
	}
N:
	if bg == 0 {
		goto bt
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	at = gR & 1
w:
	m.StepsLeft = b - 1
	gS = Fn1633(m, l0, (x+bh)&255, at, l+12, bg)
	a = m.M
	b = m.StepsLeft
	gT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dd = gU
	de = gT
	Z = gS
	goto bs
bt:
	at = 0
	goto w
bo:
	*(*int64)(unsafe.Add(a, uint32(Z+16))) = base.I64_extend_i32_u(ar)
	bi = Z & -1048576
	if v == 0 {
		goto c
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gV != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	gW = 48
	gX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	gY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(v)))
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	df = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(gZ) < uint32(df) {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if g0 != 0 {
		goto c
	}
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	di = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if di == -1 {
		goto bu
	}
	bj = di
bv:
	if uint32(dh) < uint32(bj) {
		goto c
	}
	o = dg + 832
	g1 = 5
	g2 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(g2+172)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+968))
	if g4 != 0 {
		goto c
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+2349)) = uint16(dj)
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2348)) = uint8(dk)
	*(*uint8)(unsafe.Add(a, uint32(o)+2351)) = uint8(dj)
	*(*int64)(unsafe.Add(a, uint32(o)+2340)) = base.I64_extend_i32_u(dh) | base.I64_extend_i32_u(bj)<<32
	if g5 == dk {
		goto bw
	}
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2316)) = uint8(hm)
	hn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if hn != 99 {
		goto c
	}
bx:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+3196)), uint32(g1))
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	bp = *(*int32)(unsafe.Add(a, uint32(ho)+68))
	hp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bp)+1260)), base.Ui32(int32(2))))
	hq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bp)+1276)), uint32(hq))
	m.StepsLeft = b - 1
	Fn7353(m, bp)
	a = m.M
	b = m.StepsLeft
c:
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(hs&-1048576)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+1324))
	if dw != 0 {
		goto by
	}
	dx = 0
	m.StepsLeft = b - 1
	dy = Fn1061(m, 80)
	a = m.M
	b = m.StepsLeft
	if dy == dx {
		goto bz
	}
	d = dy
bA:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(d))) = 25394716
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = bs
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(dA)
	hB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if dA<<(uint(hB)%32)&12 != 0 {
		goto bB
	}
bC:
	aw = *(*int32)(unsafe.Add(a, uint32(O)+1740))
	if aw == 0 {
		goto bD
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(bt&-2)+4)) = bt&1 | d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = d
bE:
	*(*int32)(unsafe.Add(a, uint32(O)+1740)) = d
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bu
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 30
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 4
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(hD)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25395136
	*(*int32)(unsafe.Add(a, uint32(dv)+1324)) = d
	dC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dC == bu {
		f = d
		goto l
	}
	e = d
	dD = dC & -1048576
bF:
	hE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hE == 0 {
		f = e
		goto l
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if hF == 0 {
		goto bG
	}
bH:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if hM != 1 {
		f = e
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+72))
	hN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if uint32(int32(uint32(hN)>>1)) <= uint32(bv) {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if hO == bv {
		goto bI
	}
	dZ = bv
bJ:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(h3+dZ<<2))) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = h5 + 1
	f = e
l:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	bD = 32 - d2
	bE = int32(1) << (uint(bD) % 32)
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if d3 != 0 {
		goto bK
	}
	bF = 0
bL:
	if uint32(int32(uint32(bF*3)>>2)) <= uint32(d1+h7) {
		goto bM
	}
	az = d3
	d8 = d2
	d9 = bD
	ea = bE
bN:
	eb = -2
	ec = h6 * -480352335
	if uint32(ec) <= 1 {
		goto bO
	}
	aA = ec & eb
bP:
	bG = int32(uint32(aA) >> (uint(d8) % 32))
	ed = 2
	bH = az + bG<<(uint(ed)%32)
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(bI) < uint32(ed) {
		goto bQ
	}
	ef = -1
	bJ = 1
	eg = bG
	eh = bH
	ei = bI
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei | bK
	ej = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bL = (bJ + eg) & int32(int64(ef<<(uint(d9)%32))^int64(ef))
	bM = ej + bL<<2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(bK) < uint32(bN) {
		bJ = bJ + bK
		eg = bL
		eh = bM
		ei = bN
		goto bR
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	ek = bM
	el = bN
	bO = ej + int32(1)<<(uint(32-ia)%32)<<2 + bL<<3
bS:
	if el == 1 {
		goto bT
	}
	en = aA
bU:
	*(*int32)(unsafe.Add(a, uint32(ek))) = en
	ic = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ic
	bP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bP
	id = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = id + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ie = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	*(*int32)(unsafe.Add(a, uint32(aB)+44)) = ie | 2048
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if eo != 0 {
		goto bV
	}
bW:
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	ac = *(*int32)(unsafe.Add(a, uint32(il)+4))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+976))
	if im != 0 {
		bS = bP
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+976)) = 2056
	eq = *(*int32)(unsafe.Add(a, uint32(ac)+1168))
	if eq == 0 {
		bS = bP
		goto P
	}
	in = *(*int32)(unsafe.Add(a, uint32(ac)+1164))
	ad = in
	er = eq * 48
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ac+972 == io {
		goto bY
	}
bZ:
	eE = 48
	eF = er - eE
	if eF != 0 {
		ad = ad + eE
		er = eF
		goto bX
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bS = iB
P:
	fb = *(*int64)(unsafe.Add(a, uint32(bS+16)))
	if fb&-4294967296 != -523986010112 {
		goto b0
	}
	eG = 0
b1:
	bU = eG
	goto v
bu:
	bj = df
	goto bv
bw:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(g6)+68))
	if bl != bk {
		goto Q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+968))
	if g8&-2 == 2 {
		goto Q
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bl)+112))
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(g9)+3668)) = uint8(dl)
	au = *(*int32)(unsafe.Add(a, uint32(bl)+112))
	ha = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(au)+4020)), base.Ui32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(au)+944))
	if dm == 0 {
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(au)+940))
	dn = dm << 2
	bn = dn - 4
	do = 28
	if bn&do != do {
		goto b2
	}
	dt = bm
b3:
	if uint32(bn) < 28 {
		goto R
	}
	j = dt
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int32)(unsafe.Add(a, uint32(j)))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(hc)+2316)) = uint8(y)
	hd = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(hd)+2316)) = uint8(y)
	he = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(he)+2316)) = uint8(y)
	hf = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(hf)+2316)) = uint8(y)
	hg = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(hg)+2316)) = uint8(y)
	hh = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(hh)+2316)) = uint8(y)
	hi = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(hi)+2316)) = uint8(y)
	hj = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(hj)+2316)) = uint8(y)
	du = j + 32
	if du != bm+dn {
		j = du
		goto b4
	}
R:
	hk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(au)+4020)), base.Ui32(int32(1))))
	hl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if hl == 99 {
		goto bx
	}
	goto c
Q:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	bo = bm
	dp = 0 - (int32(uint32(bn)>>2)+1)&7
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bo)))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(hb)+2316)) = uint8(dq)
	dr = bo + 4
	ds = dp + dq
	if ds != 0 {
		bo = dr
		dp = ds
		goto b5
	}
	dt = dr
	goto b3
by:
	e = dw
	dD = bi
	goto bF
bz:
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dz = 0
	bq = 80
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu+172)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+968))
	if hx != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3511(m, ht+832)
	a = m.M
	b = m.StepsLeft
	switch dz {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	if br == 0 {
		bU = dx
		goto v
	}
	d = br
	goto bA
S:
	goto b9
x:
	br = 0
	goto S
y:
	if av != 0 {
		br = av
		goto S
	}
	if l0 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto x
b6:
	m.StepsLeft = b - 1
	hA = Fn1061(m, bq)
	a = m.M
	b = m.StepsLeft
	av = hA
	goto y
b8:
	m.StepsLeft = b - 1
	hz = Fn1064(m, dz, bq)
	a = m.M
	b = m.StepsLeft
	av = hz
	goto y
b7:
	m.StepsLeft = b - 1
	hy = Fn1063(m, bq, 1)
	a = m.M
	b = m.StepsLeft
	av = hy
	goto y
bB:
	hC = 2
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d+20))), uint32(hC))
	goto bC
bD:
	dB = d | 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dB
	goto bE
bG:
	hG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(hG)))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	hH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	if dE == hH {
		goto ca
	}
	dG = dE
cb:
	hK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(hK+dG<<2))) = e
	hL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25]))) = hL + dH
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(dH)
	goto bH
ca:
	dF = 3
	m.StepsLeft = b - 1
	hI = Fn11080(m, E+6840, 1, 4, 2, dF, dF, 268435455)
	a = m.M
	b = m.StepsLeft
	if hI == 0 {
		goto bm
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	dG = hJ
	goto cb
O:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = d0
	f = e
	goto l
bI:
	g = e - -64
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bw == 4 {
		goto cc
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ax != 0 {
		goto cd
	}
	P = 1
ce:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dP = P << 2
	m.StepsLeft = b - 1
	F = Fn1064(m, bw, dP)
	a = m.M
	b = m.StepsLeft
	dQ = base.B2i32(uint32(P) <= uint32(bA))
	dR = 0
	if dQ|base.B2i32(F == dR) == dR {
		goto cf
	}
	if F != 0 {
		G = F
		goto e
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	ay = Fn3834(m, hZ, 2, dP, bw)
	a = m.M
	b = m.StepsLeft
	dW = 0
	if dQ|base.B2i32(ay == dW) == dW {
		goto cg
	}
	if ay != 0 {
		G = ay
		goto e
	}
T:
	bC = 0
U:
	if bC == 0 {
		goto O
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	dZ = h2
	goto bJ
h:
	h0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dX = h0 << 2
	if dX != 0 {
		goto ch
	}
ci:
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dY
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	bC = dY
	goto U
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	bC = 1
	goto U
cc:
	m.StepsLeft = b - 1
	aa = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa != 0 {
		goto cj
	}
	by = 0
	m.StepsLeft = b - 1
	dM = Fn3834(m, p, by, 4, by)
	a = m.M
	b = m.StepsLeft
	if dM == by {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1132(m, g, 4)
	a = m.M
	b = m.StepsLeft
	Q = dM
	goto h
cj:
	hP = 48
	hQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	hR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(int32(4))))
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if uint32(hS) < uint32(dI) {
		Q = aa
		goto h
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(p)))
	hT = *(*int32)(unsafe.Add(a, uint32(dJ)+968))
	if hT != 0 {
		Q = aa
		goto h
	}
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	dL = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if dL == -1 {
		goto ck
	}
	bx = dL
cl:
	if uint32(dK) < uint32(bx) {
		Q = aa
		goto h
	}
	m.StepsLeft = b - 1
	Fn3485(m, dJ+832, p, 5, dK, bx)
	a = m.M
	b = m.StepsLeft
	Q = aa
	goto h
ck:
	bx = dI
	goto cl
cd:
	if 268435455 < uint32(ax) {
		goto T
	}
	bz = 1
	dN = 3
	dO = ax << (uint(dN) % 32)
	P = ax<<(uint(bz)%32) | base.B2i32(uint32(dN) < uint32(bz<<(uint(0-base.I32_clz(dO-bz))%32)-dO))
	goto ce
cf:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	hU = 48
	hV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+48))))
	hW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+48)), base.Ui32((P-bA)<<2)))
	hX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+48))))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if uint32(hX) < uint32(dS) {
		G = F
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(z)))
	hY = *(*int32)(unsafe.Add(a, uint32(dT)+968))
	if hY != 0 {
		G = F
		goto e
	}
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+48))))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if dV == -1 {
		goto cm
	}
	bB = dV
cn:
	if uint32(dU) < uint32(bB) {
		G = F
		goto e
	}
	m.StepsLeft = b - 1
	Fn3485(m, dT+832, z, 5, dU, bB)
	a = m.M
	b = m.StepsLeft
	G = F
	goto e
cm:
	bB = dS
	goto cn
cg:
	m.StepsLeft = b - 1
	Fn1132(m, g, (P-bA)<<2)
	a = m.M
	b = m.StepsLeft
	G = ay
	goto e
ch:
	h1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	base.MemoryCopy(m, Q, h1, dX)
	goto ci
bK:
	bF = bE
	goto bL
bM:
	d4 = 2
	if uint32(d1) < uint32(int32(uint32(bF)>>(uint(d4)%32))) {
		goto co
	}
	d5 = bE
cp:
	m.StepsLeft = b - 1
	h8 = Fn2503(m, f+32, d5, 1)
	a = m.M
	b = m.StepsLeft
	if h8 == 2 {
		goto bl
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	d7 = 32 - d6
	h9 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	az = h9
	d8 = d6
	d9 = d7
	ea = int32(1) << (uint(d7) % 32)
	goto bN
co:
	d5 = d4 << (uint(bD) % 32)
	goto cp
bO:
	aA = eb
	goto bP
bQ:
	if az != 0 {
		goto cq
	}
	ee = 0
cr:
	ek = bH
	el = bI
	bO = az + ee<<2 + bG<<3
	goto bS
cq:
	ee = ea
	goto cr
bT:
	ib = *(*int32)(unsafe.Add(a, uint32(f)+56))
	em = 1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ib - em
	en = aA | em
	goto bU
bV:
	ab = eo
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+34)))
	if ig != 0 {
		goto V
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	if ii != aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = 255
V:
	ep = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ep != 0 {
		ab = ep
		goto cs
	}
	goto bW
bY:
	H = ad + 20
	es = 8503668
	ip = m.G0
	q = ip - 32
	m.G0 = q
	et = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if et == 0 {
		goto ct
	}
	iq = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = iq
	eu = et * 12
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	ev = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if ev&3 != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+28))
	if bR == 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	e9 = *(*int64)(unsafe.Add(a, uint32(bR)+88))
	if ir != base.I32_wrap_i64(e9) {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if is != base.I32_wrap_i64(int64(uint64(e9)>>32)) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bR
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, q+16)
	a = m.M
	b = m.StepsLeft
	it = *(*int32)(unsafe.Add(a, _consts[28]))
	if it == 0 {
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, _consts[29]))
	if iu == 0 {
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, _consts[30]))
	if iv == 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, _consts[31]))
	if ew == 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, _consts[32]))
	ix = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iw)))))
	if ix < 4 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	fa = *(*int64)(unsafe.Add(a, uint32(iy+24)))
	if fa&-4294967296 == -523986010112 {
		goto cv
	}
	ex = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fa))+60))
	if ex != 0 {
		goto cw
	}
	ey = 0
cx:
	iA = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = iA
	*(*int32)(unsafe.Add(a, uint32(q))) = ey
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, ew, 4, 8451795, q)
	a = m.M
	b = m.StepsLeft
a:
	ez = 12
	eA = eu - ez
	if eA != 0 {
		ae = ae + ez
		eu = eA
		goto cu
	}
ct:
	eB = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, H, eB, eB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	eD = ad + 32
	if eC != eD {
		goto cy
	}
cz:
	m.G0 = q + 32
	goto bZ
cA:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	goto cA
cw:
	iz = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = iz
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	goto cz
b0:
	eG = base.I32_wrap_i64(fb)
	goto b1
a2:
	aD = 1
	goto k
aU:
	iI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eH = iI
	goto aV
aW:
	iJ = *(*int32)(unsafe.Add(a, uint32(bV)+792))
	*(*int32)(unsafe.Add(a, uint32(bV)+792)) = iJ - 1
	goto aX
aY:
	bW = eK
	goto aZ
a0:
	iW = *(*int32)(unsafe.Add(a, uint32(s)))
	bY = *(*int32)(unsafe.Add(a, uint32(iW)+68))
	if bY != bX {
		goto W
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+968))
	if iY&-2 == 2 {
		goto W
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(iZ)+3668)) = uint8(eQ)
	aE = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	i0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aE)+4020)), base.Ui32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(aE)+944))
	if eR == 0 {
		goto X
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)+940))
	eS = eR << 2
	b0 = eS - 4
	eT = 28
	if b0&eT != eT {
		goto cB
	}
	eY = bZ
cC:
	if uint32(b0) < 28 {
		goto X
	}
	k = eY
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(k)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(i2)+2316)) = uint8(B)
	i3 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*uint8)(unsafe.Add(a, uint32(i3)+2316)) = uint8(B)
	i4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*uint8)(unsafe.Add(a, uint32(i4)+2316)) = uint8(B)
	i5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*uint8)(unsafe.Add(a, uint32(i5)+2316)) = uint8(B)
	i6 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*uint8)(unsafe.Add(a, uint32(i6)+2316)) = uint8(B)
	i7 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*uint8)(unsafe.Add(a, uint32(i7)+2316)) = uint8(B)
	i8 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*uint8)(unsafe.Add(a, uint32(i8)+2316)) = uint8(B)
	i9 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*uint8)(unsafe.Add(a, uint32(i9)+2316)) = uint8(B)
	eZ = k + 32
	if eZ != bZ+eS {
		k = eZ
		goto cD
	}
X:
	ja = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aE)+4020)), base.Ui32(int32(1))))
	jb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+3196))))
	if jb == 99 {
		goto a1
	}
	goto d
W:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	b1 = bZ
	eU = 0 - (int32(uint32(b0)>>2)+1)&7
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(i1)+2316)) = uint8(eV)
	eW = b1 + 4
	eX = eU + eV
	if eX != 0 {
		b1 = eW
		eU = eX
		goto cE
	}
	eY = eW
	goto cC
ai:
	jh = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	e0 = jh
	goto aj
ak:
	jl = m.G0
	aF = jl - 16
	m.G0 = aF
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J == 0 {
		goto m
	}
	ag = J & -1048576
	jm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if jm == 0 {
		goto cF
	}
	jn = *(*int32)(unsafe.Add(a, uint32(J-8)))
	e1 = jn & -4
cG:
	jo = *(*int32)(unsafe.Add(a, uint32(e1)))
	jp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jo)+8))))
	if jp == 0 {
		goto m
	}
	jq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(jq)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+16)))
	if jr == 1 {
		goto cH
	}
cI:
	jw = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, jw, J, jy)
	a = m.M
	b = m.StepsLeft
m:
	aH = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(aH) < 18446743571198377984 {
		goto f
	}
	ah = base.I32_wrap_i64(aH)
	aG = ah & -1048576
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if e3 == 0 {
		goto cJ
	}
	ai = e3
cK:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = I
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+273)))
	if jJ != 1 {
		goto f
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	if I == jK {
		goto cL
	}
	m.StepsLeft = b - 1
	Fn1413(m, ai, aF+12)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + 16
	goto al
cF:
	e1 = ag + 32
	goto cG
cH:
	js = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+68))
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju+172)))
	if jt != jv {
		goto m
	}
	goto cI
cJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	jz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)+8))))
	if jz == 0 {
		goto f
	}
	jA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG+int32(uint32(ah)>>6)&16380-192)))))
	if int32(uint32(jA)>>(uint(int32(uint32(ah)>>3))%32))&1 != 0 {
		b6 = aH
		goto Y
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+16)))
	if jB == 1 {
		goto cM
	}
cN:
	jG = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ah&-4096)+4)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, jG, ah, jI)
	a = m.M
	b = m.StepsLeft
	fc = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(fc) < 18446743571198377984 {
		goto f
	}
	b6 = fc
Y:
	e4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b6)&-1048576)))
	if e4 == 0 {
		goto f
	}
	ai = e4
	goto cK
cM:
	jC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+68))
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE+172)))
	if jD != jF {
		b6 = aH
		goto Y
	}
	goto cN
cL:
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = 0
	goto f
}
func Fn2776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dn, hN, d, X, bQ, hO, hP, aQ, do, bR, hQ, hR, bS, bT, dp, hS int32
	var e, dq, dr, hT, ds, dt, hU, hV, bU, hW, aR, du, hX, dv, hY, bV int32
	var hZ, Y, dw, h0, dx, h1, h2, dy, dz, h3, h4, h5, dA, h6, h7, dB int32
	var h8, h9, dC, ia, Z, ib, bW, ic, dD, id, dE, bX, ie, ig, dF, ih int32
	var ii, ij, ik, dG, il, dH, im, in, R, io, ip, iq, bY, dI, S, ir int32
	var dJ, is, dK, bZ, dL, it, dM, iu, aS, dN, b0, dO, iv, iw, dP, dQ int32
	var dR, ix, dS, iy, iz, iA, dT, aa, dU, b1, iB, dV, iC, iD, dW, iE int32
	var dX, dY, g, x, y, l, ab, iF, ac, iG, ad, iH, aT, iI, aU, dZ int32
	var aV, b2, d0, d1, aW, b3, iJ, b4, aX, b5, b6, d2, d3, z, A, n int32
	var ae, iK, af, iL, ag, iM, aY, iN, aZ, d4, a0, b7, d5, d6, a1, b8 int32
	var iO, b9, a2, ca, cb, d7, iP, d8, d9, ea, iQ, iR, iS, iT, cc, u int32
	var eb, ec, iU, ed, ee, iV, ef, iW, iX, eg, iY, iZ, eh, i0, ei, cd int32
	var ej, i1, ek, i2, a3, el, ce, em, i3, i4, en, eo, ep, i5, eq, i6 int32
	var i7, i8, er, es, ah, et, cf, i9, eu, ja, jb, ev, jc, ew, ex, h int32
	var B, C, o, ai, jd, aj, je, ak, jf, a4, jg, a5, ey, a6, cg, ez int32
	var eA, a7, ch, jh, ci, a8, cj, ck, eB, eC, D, E, p, al, ji, am int32
	var jj, an, jk, a9, jl, ba, eD, bb, cl, eE, eF, bc, cm, jm, cn, bd int32
	var co, cp, eG, jn, eH, cq, eI, jo, jp, eJ, jq, ao, jr, cr, js, eK int32
	var jt, eL, cs, ap, ju, ct, jv, eM, jw, eN, cu, eO, jx, eP, jy, cv int32
	var jz, jA, eQ, eR, jB, eS, jC, eT, eU, eV, aq, jD, cw, eW, eX, cx int32
	var eY, jE, eZ, jF, be, e0, cy, e1, jG, jH, e2, e3, e4, jI, e5, jJ int32
	var jK, jL, e6, e7, ar, e8, cz, jM, e9, jN, jO, fa, jP, fb, fc, i int32
	var F, G, q, as, jQ, at, jR, au, jS, bf, jT, bg, fd, bh, cA, fe int32
	var ff, bi, cB, jU, cC, bj, cD, cE, fg, fh, H, I, r, av, jV, aw int32
	var jW, ax, jX, bk, jY, bl, fi, bm, cF, fj, fk, bn, cG, jZ, cH, bo int32
	var cI, cJ, fl, j0, fm, j1, j2, j3, cK, v, fn, fo, j4, fp, fq, j5 int32
	var fr, j6, j7, fs, j8, j9, ka, ft, kb, ay, kc, cL, kd, fu, ke, fv int32
	var cM, kf, cN, kg, az, fw, kh, fx, ki, T, kj, fy, j, kk, cO, kl int32
	var km, fz, fA, fB, kn, fC, fD, ko, kp, fE, kq, fF, fG, kr, fH, fI int32
	var ks, fJ, kt, ku, fK, kv, U, kw, kx, ky, cP, fL, kz, kA, w, fM int32
	var fN, fO, kB, fP, fQ, kC, kD, fR, V, fS, fT, fU, kE, fV, fW, kF int32
	var kG, fX, aA, kH, fY, kI, kJ, kK, kL, cQ, kM, aB, kN, kO, kP, kQ int32
	var bp, fZ, cR, f0, f1, f2, f3, aC, f4, f5, f6, f7, aD, kR, kS, kT int32
	var f8, f9, bq, cS, kU, aE, kV, kW, kX, kY, br, ga, bs, kZ, k0, gb int32
	var gc, cT, gd, ge, gf, gg, k1, gh, bt, k2, gi, k3, k4, k5, bu, bv int32
	var cU, gj, gk, gl, k6, k7, bw, gm, cV, cW, gn, k8, k9, la, gp, lb int32
	var lc, ld, le, lf, cX, gq, gr, gs, lg, gt, lh, li, lj, gu, gv, gw int32
	var bx, lk, ll, gx, gy, by, lm, f, ln, gz, lo, lp, cY, lq, gA, gB int32
	var gC, lr, gD, gE, ls, lt, gF, J, lu, gG, gH, lv, gI, gJ, lw, lx int32
	var gK, ly, cZ, lz, lA, lB, lC, lD, gL, lE, K, lF, bz, bA, c0, gM int32
	var gN, gO, lG, lH, bB, gP, c1, c2, gQ, lI, lJ, lK, gR, lL, lM, lN int32
	var lO, lP, c3, gS, gT, gU, lQ, gV, lR, lS, lT, gW, gX, gY, bC, lU int32
	var lV, gZ, g0, W, lW, lX, lY, lZ, l2, l3, l4, l5, l6, l7, g1, bD int32
	var g2, l8, g3, c4, l9, g4, ma, g5, c5, g6, mb, g7, mc, bE, g8, c6 int32
	var g9, md, me, ha, hb, hc, mf, hd, mg, mh, mi, he, hf, aF, hg, c7 int32
	var mj, hh, mk, ml, hi, mm, hj, hk, k, L, N, s, aG, mn, aH, mo int32
	var aI, mp, bF, mq, bG, hl, bH, c8, hm, hn, bI, c9, mr, da, bJ, db int32
	var dc, ho, hp, O, P, t, aJ, ms, aK, mt, aL, mu, bK, mv, bL, hq int32
	var bM, dd, hr, hs, bN, de, mw, df, bO, dg, dh, ht, mx, hu, bP, hv int32
	var hw, hx, my, mz, mA, hy, hz, Q, mB, mC, hA, mD, mE, mF, di, mG int32
	var hB, hC, mH, mI, aM, mJ, dj, mK, hD, mL, hE, dk, mM, aN, mN, mO int32
	var hF, hG, mP, mQ, hH, mR, mS, hI, mT, dl, mU, aO, hJ, mV, hK, aP int32
	var hL, hM, mW, c, dm, mX int32
	_, _, _, _, _, _, _, _ = iJ, iO, jh, jm, jU, jZ, mr, mw
	dn = 0
	hN = m.G0
	d = hN - 32
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+100))
	if bQ == dn {
		goto Z
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bQ)+104))
	*(*int32)(unsafe.Add(a, uint32(bQ)+104)) = hP + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aQ)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(X)+100))
	if bR == 0 {
		bS = do
		bT = aQ
		goto l
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bR)+104))
	hR = *(*int32)(unsafe.Add(a, uint32(bR)+108))
	if uint32(hR) <= uint32(hQ) {
		dp = aQ
		goto aa
	}
	bS = do
	bT = aQ
l:
	if uint32(bS) < uint32(d) {
		goto ab
	}
	dp = bT
aa:
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(dp)+72)) = uint8(hS)
	c = 0
a:
	dm = *(*int32)(unsafe.Add(a, uint32(X)+100))
	if dm != 0 {
		goto ac
	}
ad:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
ab:
	e = l0 + 936
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dq != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	hU = Fn3341(m, e, d+19, 1)
	a = m.M
	b = m.StepsLeft
	if hU == 0 {
		goto af
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	bU = hV
ag:
	switch bU - 2 {
	case 0:
		c = 7
		goto a
	default:
		R = bU
	case 11:
		goto ah
	case 18:
		goto ai
	case 27:
		goto aj
	case 28:
		goto ak
	case 30:
		goto al
	case 33:
		goto am
	case 34:
		goto an
	case 35:
		goto ao
	case 36:
		goto ap
	case 37:
		goto aq
	case 38:
		goto ar
	case 39:
		goto as
	case 40:
		goto at
	case 41:
		goto au
	case 42:
		goto av
	case 44:
		goto aw
	case 45:
		goto ax
	case 46:
		goto ay
	case 47:
		goto az
	case 48:
		goto aA
	case 49:
		goto aB
	case 50:
		goto aC
	case 51:
		goto aD
	case 56:
		goto aE
	case 68:
		goto aF
	case 69:
		goto aG
	}
aH:
	if R != 58 {
		goto aI
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	bY = iq
aJ:
	dI = 0
	if base.B2i32(bY&6 == dI)|base.B2i32(bY&16384 == dI) != 0 {
		eO = 58
		goto m
	}
	S = l0 + 624
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dJ = S + ir<<5
	is = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if is == 0 {
		goto n
	}
	dK = d + 20
	bZ = l0 + 88
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	it = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	dM = 0
	iu = *(*int32)(unsafe.Add(a, uint32(bZ)+528))
	aS = it - iu
	dN = aS + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if uint32(dN) < uint32(b0) {
		goto aK
	}
	dQ = dM
	dR = dM
aL:
	*(*uint8)(unsafe.Add(a, uint32(dK)+1)) = uint8(dR)
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(dQ)
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if ix == 0 {
		goto aM
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if iy == 0 {
		goto n
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(S+(iz+1)&3<<5))))
	d8 = iA
aN:
	if d8&255 != 70 {
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	if ea == 0 {
		goto aO
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+8)))
	if iS == 3 {
		goto c
	}
aP:
	iT = m.G0
	cc = iT - 16
	m.G0 = cc
	u = e - 936
	eb = *(*int32)(unsafe.Add(a, uint32(u)+756))
	if eb != 0 {
		goto aQ
	}
	ee = cc + 15
	m.StepsLeft = b - 1
	iV = Fn3341(m, e, ee, 1)
	a = m.M
	b = m.StepsLeft
	if iV == 0 {
		goto o
	}
	ef = ee
aR:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if iW == 70 {
		goto o
	}
	iX = *(*int32)(unsafe.Add(a, uint32(u)+756))
	eg = 1
	*(*int32)(unsafe.Add(a, uint32(u)+756)) = iX + eg
	iY = *(*int32)(unsafe.Add(a, uint32(u)+752))
	*(*int32)(unsafe.Add(a, uint32(u)+752)) = (iY - eg) & 3
o:
	m.G0 = cc + 16
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eh = S + iZ<<5
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if i0 == 0 {
		goto p
	}
	ei = d + 20
	cd = l0 + 88
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	ek = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(cd)+528))
	a3 = i1 - i2
	el = a3 + 1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if uint32(el) < uint32(ce) {
		goto aS
	}
	eo = ek
	ep = ek
aT:
	*(*uint8)(unsafe.Add(a, uint32(ei)+1)) = uint8(ep)
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(eo)
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if i5 == 0 {
		goto aU
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if i6 == 0 {
		goto p
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(S+(i7+1)&3<<5))))
	cq = i8
aV:
	if uint32((cq-56)&255) < 16 {
		goto q
	}
	eI = cq & 255
	if uint32(eI-73) < 6 {
		goto q
	}
	if eI != 17 {
		goto aW
	}
q:
	m.StepsLeft = b - 1
	jo = Fn2788(m, l0, l1, 7)
	a = m.M
	b = m.StepsLeft
	c = jo
	goto a
Z:
	hO = *(*int32)(unsafe.Add(a, uint32(X)+92))
	bS = hO
	bT = X
	goto l
ae:
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dq - dr
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ds = (hT + dr) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ds
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ds<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dt)
	bU = dt
	goto ag
af:
	c = 0
	goto a
r:
	m.StepsLeft = b - 1
	mW = Fn2788(m, l0, l1, 6)
	a = m.M
	b = m.StepsLeft
	c = mW
	goto a
aX:
	c = 0
	goto a
ay:
	hM = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 219, hM, 1)
	a = m.M
	b = m.StepsLeft
	c = hM
	goto a
ax:
	hL = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 185, hL, 1)
	a = m.M
	b = m.StepsLeft
	c = hL
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	c = 0
	goto a
aC:
	mM = m.G0
	aN = mM - 16
	m.G0 = aN
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if mN != 0 {
		goto aY
	}
	hG = 0
	m.StepsLeft = b - 1
	mP = Fn3341(m, l0+936, aN+15, hG)
	a = m.M
	b = m.StepsLeft
	if mP == hG {
		aP = 0
		goto f
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mQ + hH
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mR - hH) & 3
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+15)))
	hI = mS
aZ:
	switch hI&255 - 8 {
	case 0, 7:
		goto a0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 1
	aP = 0
f:
	m.G0 = aN + 16
	c = aP
	goto a
aF:
	c4 = l0 + 624
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g4 = c4 + l9<<5
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ma == 0 {
		goto s
	}
	g5 = d + 20
	c5 = l0 + 88
	g6 = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	g7 = 0
	mc = *(*int32)(unsafe.Add(a, uint32(c5)+528))
	bE = mb - mc
	g8 = bE + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if uint32(g8) < uint32(c6) {
		goto a1
	}
	hb = g7
	hc = g7
a2:
	*(*uint8)(unsafe.Add(a, uint32(g5)+1)) = uint8(hc)
	*(*uint8)(unsafe.Add(a, uint32(g5))) = uint8(hb)
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if mf == 0 {
		goto a3
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if mg == 0 {
		goto s
	}
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(c4+(mh+1)&3<<5))))
	bP = mi
a4:
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bP)
	if uint32((bP-56)&255) < 16 {
		goto t
	}
	hv = bP & 255
	if uint32(hv-73) < 6 {
		goto t
	}
	if hv != 17 {
		goto u
	}
t:
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+16))
	if hx == 0 {
		goto a5
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+8)))
	if mA != 3 {
		goto r
	}
u:
	hy = 0
	hz = d + 18
	Q = e - 936
	mB = *(*int32)(unsafe.Add(a, uint32(Q)+756))
	if mB != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	mE = Fn3341(m, e, hz, hy)
	a = m.M
	b = m.StepsLeft
	if mE != 0 {
		goto a7
	}
	hB = 0
a8:
	hC = hB
a9:
	if hC == 0 {
		c = hy
		goto a
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if mH == 5 {
		goto ba
	}
	aM = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mJ + dj
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mK - dj) & 3
	m.StepsLeft = b - 1
	hD = Fn2780(m, l0, aM, l1, dj, aM)
	a = m.M
	b = m.StepsLeft
	if hD == aM {
		dk = aM
		goto v
	}
	m.StepsLeft = b - 1
	mL = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if mL == 0 {
		dk = aM
		goto v
	}
	if hD == 32 {
		goto bb
	}
	hE = 1
bc:
	dk = hE
v:
	c = dk
	goto a
as:
	l4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = b - 1
	l6 = m.T0[l5].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+20)))
	if l7 == 1 {
		goto bd
	}
	bD = 0
	m.StepsLeft = b - 1
	g2 = Fn2783(m, l0, l1, 1058, bD, bD)
	a = m.M
	b = m.StepsLeft
	if g2 == bD {
		c = bD
		goto a
	}
	m.StepsLeft = b - 1
	l8 = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if l8 != 0 {
		goto be
	}
	g3 = 0
bf:
	c = g3
	goto a
aD:
	m.StepsLeft = b - 1
	l3 = Fn2802(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	c = l3
	goto a
aj:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lZ = *(*int32)(unsafe.Add(a, uint32(l0+lY<<5+628)))
	m.StepsLeft = b - 1
	l2 = Fn2789(m, l0, lZ, l1, 0)
	a = m.M
	b = m.StepsLeft
	c = l2
	goto a
aA:
	m.StepsLeft = b - 1
	lX = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	c = lX
	goto a
aw:
	m.StepsLeft = b - 1
	lW = Fn2801(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = lW
	goto a
az:
	lF = m.G0
	bz = lF - 16
	m.G0 = bz
	bA = l0 + 624
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gM = bA + c0<<5
	gN = l0 + 936
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gO != 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	lM = Fn3341(m, gN, bz+15, 1)
	a = m.M
	b = m.StepsLeft
	if lM == 0 {
		goto bh
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	lO = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c3 = lP
	gS = lO
	gT = lN + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gT
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (c3 - 1) & 3
	gU = l0 + 88
	m.StepsLeft = b - 1
	lQ = Fn3273(m, gU, gS)
	a = m.M
	b = m.StepsLeft
	gV = bA + c3<<5
	lR = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	m.StepsLeft = b - 1
	lS = Fn3273(m, gU, lR)
	a = m.M
	b = m.StepsLeft
	if lQ != lS {
		goto w
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	gW = lT
bj:
	switch gW & 255 {
	case 0, 2, 14:
		goto bk
	case 1:
		goto w
	default:
	}
	bC = 0
	m.StepsLeft = b - 1
	lU = Fn2780(m, l0, bC, l1, 1, bC)
	a = m.M
	b = m.StepsLeft
	if lU == bC {
		W = bC
		goto d
	}
	m.StepsLeft = b - 1
	lV = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if lV != 0 {
		goto bl
	}
	gZ = 0
bm:
	W = gZ
d:
	m.G0 = bz + 16
	c = W
	goto a
at:
	lm = m.G0
	f = lm - 16
	m.G0 = f
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+5)))
	if lo&1 == 0 {
		goto bn
	}
bo:
	cY = 0
	m.StepsLeft = b - 1
	lq = Fn2693(m, l0, 286, cY)
	a = m.M
	b = m.StepsLeft
	if lq == cY {
		K = cY
		goto b
	}
bp:
	gA = l0 + 936
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gB != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	ls = Fn3341(m, gA, f+14, 2)
	a = m.M
	b = m.StepsLeft
	if ls == 0 {
		goto br
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	gF = lt
bs:
	if gF == 15 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 271, 0)
	a = m.M
	b = m.StepsLeft
br:
	K = 0
b:
	m.G0 = f + 16
	c = K
	goto a
au:
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(k2)+8))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+4)))
	if k3&4 != 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8469615
	m.StepsLeft = b - 1
	Fn11114(m, l0, 170, d, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
ap:
	cS = 0
	kU = m.G0
	aE = kU - 16
	m.G0 = aE
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kW = *(*int32)(unsafe.Add(a, uint32(l0+kV<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cS
	m.StepsLeft = b - 1
	kX = Fn2809(m, l0, l1, aE+12)
	a = m.M
	b = m.StepsLeft
	if kX == cS {
		bt = cS
		goto i
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(kY)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if ga != 0 {
		goto bw
	}
	if br != 0 {
		goto bx
	}
by:
	gg = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, kW, 295, gg)
	a = m.M
	b = m.StepsLeft
	bt = gg
i:
	m.G0 = aE + 16
	c = bt
	goto a
aq:
	cQ = 0
	kM = m.G0
	aB = kM - 16
	m.G0 = aB
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kO = *(*int32)(unsafe.Add(a, uint32(l0+kN<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cQ
	m.StepsLeft = b - 1
	kP = Fn2809(m, l0, l1, aB+12)
	a = m.M
	b = m.StepsLeft
	if kP == cQ {
		bq = cQ
		goto j
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(kQ)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if fZ == 0 {
		goto bz
	}
	if bp == 0 {
		goto g
	}
	f3 = 0
	aC = bp
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	if int32(1)<<(uint(f4)%32)&212480 != 0 {
		goto bA
	}
	f5 = 0
bB:
	if f5 == 0 {
		goto bC
	}
	f7 = aC
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	if aD == 0 {
		goto y
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if kR != 0 {
		goto bE
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if kS != fZ {
		f7 = aD
		goto bD
	}
bF:
	m.StepsLeft = b - 1
	kT = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = kT
j:
	m.G0 = aB + 16
	c = bq
	goto a
al:
	m.StepsLeft = b - 1
	kL = Fn2795(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = kL
	goto a
ao:
	m.StepsLeft = b - 1
	kK = Fn2794(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = kK
	goto a
am:
	ky = 13
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ky)
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fL = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cP + fL
	kz = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kz
	kA = m.G0
	w = kA - fL
	m.G0 = w
	fM = l0 + 936
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fN != 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	kC = Fn3341(m, fM, w+14, 2)
	a = m.M
	b = m.StepsLeft
	if kC == 0 {
		goto bH
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+14)))
	fR = kD
bI:
	if fR&255 == 15 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
bH:
	aA = 0
h:
	m.G0 = w + 16
	if aA != 0 {
		goto bK
	}
	fY = 0
bL:
	kI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kJ
	c = fY
	goto a
an:
	T = 0
	kj = m.G0
	fy = 16
	j = kj - fy
	m.G0 = j
	kk = 12
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(kk)
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(j))) = cO + fy
	kl = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = kl
	m.StepsLeft = b - 1
	km = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if km == T {
		U = T
		goto e
	}
	fz = l0 + 936
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fA != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	ko = Fn3341(m, fz, j+14, 2)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		U = T
		goto e
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	fE = kp
bN:
	if fE != 35 {
		goto bO
	}
	m.StepsLeft = b - 1
	kq = Fn2792(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if kq == 0 {
		U = T
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fF != 0 {
		goto bP
	}
	fI = j + 15
	m.StepsLeft = b - 1
	ks = Fn3341(m, fz, fI, 1)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		U = T
		goto e
	}
	fJ = fI
bQ:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	if kt != 2 {
		goto bR
	}
bS:
	U = 1
e:
	kw = *(*int32)(unsafe.Add(a, uint32(j)))
	kx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(kw))) = kx
	m.G0 = j + 16
	c = U
	goto a
ak:
	m.StepsLeft = b - 1
	ki = Fn2790(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ki
	goto a
av:
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kf + cN
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kg - cN) & 3
	az = 0
	m.StepsLeft = b - 1
	fw = Fn2780(m, l0, az, l1, cN, az)
	a = m.M
	b = m.StepsLeft
	if fw == az {
		c = az
		goto a
	}
	m.StepsLeft = b - 1
	kh = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if kh == 0 {
		c = az
		goto a
	}
	if fw == 32 {
		goto bT
	}
	fx = 1
bU:
	c = fx
	goto a
m:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jx != 0 {
		goto bV
	}
	cv = 0
	m.StepsLeft = b - 1
	jz = Fn3341(m, e, d+18, cv)
	a = m.M
	b = m.StepsLeft
	if jz == cv {
		c = cv
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eQ = 1
	eR = jA + eQ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eR
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eS = (jB - eQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eS
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	eT = eS
	eU = jC
	eV = base.B2i32(eR == 0)
bW:
	switch eU - 57 {
	case 0:
		goto bX
	default:
	case 6:
		goto bY
	}
z:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	ft = ka
bZ:
	if ft&255 == 5 {
		goto b0
	}
	ay = 0
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kc + cL
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kd - cL) & 3
	m.StepsLeft = b - 1
	fu = Fn2780(m, l0, ay, l1, cL, ay)
	a = m.M
	b = m.StepsLeft
	if fu == ay {
		cM = ay
		goto A
	}
	m.StepsLeft = b - 1
	ke = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if ke == 0 {
		cM = ay
		goto A
	}
	if fu == 32 {
		goto b1
	}
	fv = 1
b2:
	cM = fv
A:
	c = cM
	goto a
aI:
	if base.B2i32(R == 17)|base.B2i32(uint32(R-73) < 6)|base.B2i32(uint32((R-56)&255) < 16) != 0 {
		eO = R
		goto m
	}
	ap = 0
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ju + ct
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jv - ct) & 3
	m.StepsLeft = b - 1
	eM = Fn2780(m, l0, ap, l1, ct, ap)
	a = m.M
	b = m.StepsLeft
	if eM == ap {
		cu = ap
		goto B
	}
	m.StepsLeft = b - 1
	jw = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if jw == 0 {
		cu = ap
		goto B
	}
	if eM == 32 {
		goto b3
	}
	eN = 1
b4:
	cu = eN
B:
	c = cu
	goto a
aE:
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	if dF&16390 != 2 {
		bY = dF
		goto aJ
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	m.StepsLeft = b - 1
	ij = m.T0[ii].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+26)))
	if ik == 0 {
		goto b5
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(il)+8))
	im = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = im | 16384
	in = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	R = in
	goto aH
aG:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if h1 != 0 {
		goto b6
	}
	dz = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	dA = 32772
	m.StepsLeft = b - 1
	h6 = Fn3341(m, e, d+20, base.B2i32(h5&dA == dA))
	a = m.M
	b = m.StepsLeft
	if h6 == dz {
		c = dz
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = h7 + dB
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (h8 - dB) & 3
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	dC = h9
b7:
	if dC&255 == 5 {
		goto b8
	}
	Z = 0
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ib + bW
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ic - bW) & 3
	m.StepsLeft = b - 1
	dD = Fn2780(m, l0, Z, l1, bW, Z)
	a = m.M
	b = m.StepsLeft
	if dD == Z {
		bX = Z
		goto C
	}
	m.StepsLeft = b - 1
	id = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if id == 0 {
		bX = Z
		goto C
	}
	if dD == 32 {
		goto b9
	}
	dE = 1
ca:
	bX = dE
C:
	c = bX
	goto a
ai:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hY + bV
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hZ - bV) & 3
	Y = 0
	m.StepsLeft = b - 1
	dw = Fn2780(m, l0, Y, l1, bV, Y)
	a = m.M
	b = m.StepsLeft
	if dw == Y {
		c = Y
		goto a
	}
	m.StepsLeft = b - 1
	h0 = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if h0 == 0 {
		c = Y
		goto a
	}
	if dw == 32 {
		goto cb
	}
	dx = 1
cc:
	c = dx
	goto a
ar:
	aR = 0
	m.StepsLeft = b - 1
	du = Fn2783(m, l0, l1, 1057, aR, aR)
	a = m.M
	b = m.StepsLeft
	if du == aR {
		c = aR
		goto a
	}
	m.StepsLeft = b - 1
	hX = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if hX != 0 {
		goto cd
	}
	dv = 0
ce:
	c = dv
	goto a
ah:
	m.StepsLeft = b - 1
	hW = Fn2782(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = hW
	goto a
cd:
	dv = du
	goto ce
cb:
	dx = 3
	goto cc
b6:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(h2+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dy)
	dC = dy
	goto b7
b8:
	m.StepsLeft = b - 1
	ia = Fn2785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ia
	goto a
b9:
	dE = 3
	goto ca
b5:
	dG = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, dG, 1)
	a = m.M
	b = m.StepsLeft
	c = dG
	goto a
c:
	ao = 0
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jr + cr
	js = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (js - cr) & 3
	m.StepsLeft = b - 1
	eK = Fn2780(m, l0, ao, l1, cr, ao)
	a = m.M
	b = m.StepsLeft
	if eK == ao {
		cs = ao
		goto D
	}
	m.StepsLeft = b - 1
	jt = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if jt == 0 {
		cs = ao
		goto D
	}
	if eK == 32 {
		goto cf
	}
	eL = 1
cg:
	cs = eL
D:
	c = cs
	goto a
n:
	dT = d + 20
	aa = e - 936
	dU = *(*int32)(unsafe.Add(a, uint32(aa)+756))
	if dU != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	iD = Fn3341(m, e, dT, 1)
	a = m.M
	b = m.StepsLeft
	dW = iD
ci:
	if dW == 0 {
		goto aX
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iE + dX
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dY - dX) & 3
	g = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+532))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(y) < uint32(l) {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn10874(m, y, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	Fn10874(m, aS, b0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if uint32(b0) <= uint32(aS) {
		goto ck
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(dO+aS<<2)))
	if uint32(iv) <= uint32(dL) {
		goto cl
	}
	dP = 0
cm:
	dQ = dP
	dR = 1
	goto aL
cl:
	iw = *(*int32)(unsafe.Add(a, uint32(dO+dN<<2)))
	dP = base.B2i32(uint32(dL) < uint32(iw))
	goto cm
aM:
	dS = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, dS, 1)
	a = m.M
	b = m.StepsLeft
	c = dS
	goto a
ch:
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+756)) = dU - b1
	iB = *(*int32)(unsafe.Add(a, uint32(aa)+752))
	dV = (iB + b1) & 3
	*(*int32)(unsafe.Add(a, uint32(aa)+752)) = dV
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(aa+dV<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(iC)
	dW = b1
	goto ci
E:
	d3 = S + dY<<5
	z = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)+532))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(A) < uint32(n) {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn10874(m, A, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	m.StepsLeft = b - 1
	Fn10874(m, aW, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	Fn10874(m, aT, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.StepsLeft = b - 1
	Fn10874(m, ad, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.StepsLeft = b - 1
	Fn10874(m, ac, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(ab+y<<2)))
	if uint32(iF) <= uint32(x) {
		goto cs
	}
	aU = 0
ct:
	dZ = l - 2
	if uint32(dZ) <= uint32(aU) {
		goto cu
	}
	aV = aU
	b2 = dZ
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 1
	d1 = int32(uint32(b2-aV)>>(uint(d0)%32)) + aV
	aW = d1 + d0
	if uint32(l) <= uint32(aW) {
		goto co
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ab+aW<<2)))
	iJ = base.B2i32(uint32(x) < uint32(b3))
	if uint32(x) < uint32(b3) {
		goto cw
	}
	b4 = b2
cx:
	if uint32(x) < uint32(b3) {
		goto cy
	}
	aX = aW
cz:
	if uint32(aX) < uint32(b4) {
		aV = aX
		b2 = b4
		goto cv
	}
	b5 = aX
cA:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = b5
	b6 = b5
F:
	d2 = b6
	goto E
cs:
	ac = y + 1
	if uint32(l) <= uint32(ac) {
		goto cr
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ab+ac<<2)))
	if uint32(x) < uint32(iG) {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ac
	ad = y + 2
	if uint32(l) <= uint32(ad) {
		goto cq
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ab+ad<<2)))
	if uint32(x) < uint32(iH) {
		b6 = ac
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ad
	aT = y + 3
	if uint32(l) <= uint32(aT) {
		goto cp
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ab+aT<<2)))
	if uint32(x) < uint32(iI) {
		b6 = ad
		goto F
	}
	aU = aT
	goto ct
cB:
	d2 = y
	goto E
cu:
	b5 = aU
	goto cA
cw:
	b4 = d1
	goto cx
cy:
	aX = aV
	goto cz
G:
	if d2 != d7 {
		goto c
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	d8 = iP
	goto aN
cC:
	m.StepsLeft = b - 1
	Fn10874(m, a1, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	m.StepsLeft = b - 1
	Fn10874(m, aY, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	m.StepsLeft = b - 1
	Fn10874(m, ag, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	m.StepsLeft = b - 1
	Fn10874(m, af, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(ae+A<<2)))
	if uint32(iK) <= uint32(z) {
		goto cG
	}
	aZ = 0
cH:
	d4 = n - 2
	if uint32(d4) <= uint32(aZ) {
		goto cI
	}
	a0 = aZ
	b7 = d4
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = 1
	d6 = int32(uint32(b7-a0)>>(uint(d5)%32)) + a0
	a1 = d6 + d5
	if uint32(n) <= uint32(a1) {
		goto cC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ae+a1<<2)))
	iO = base.B2i32(uint32(z) < uint32(b8))
	if uint32(z) < uint32(b8) {
		goto cK
	}
	b9 = b7
cL:
	if uint32(z) < uint32(b8) {
		goto cM
	}
	a2 = a1
cN:
	if uint32(a2) < uint32(b9) {
		a0 = a2
		b7 = b9
		goto cJ
	}
	ca = a2
cO:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ca
	cb = ca
H:
	d7 = cb
	goto G
cG:
	af = A + 1
	if uint32(n) <= uint32(af) {
		goto cF
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	if uint32(z) < uint32(iL) {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = af
	ag = A + 2
	if uint32(n) <= uint32(ag) {
		goto cE
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ae+ag<<2)))
	if uint32(z) < uint32(iM) {
		cb = af
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ag
	aY = A + 3
	if uint32(n) <= uint32(aY) {
		goto cD
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ae+aY<<2)))
	if uint32(z) < uint32(iN) {
		cb = ag
		goto H
	}
	aZ = aY
	goto cH
cP:
	d7 = A
	goto G
cI:
	ca = aZ
	goto cO
cK:
	b9 = d6
	goto cL
cM:
	a2 = a0
	goto cN
aO:
	iQ = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+4)))
	if iR&6 != 0 {
		goto aP
	}
	goto c
aQ:
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(u)+756)) = eb - ec
	iU = *(*int32)(unsafe.Add(a, uint32(u)+752))
	ed = (iU + ec) & 3
	*(*int32)(unsafe.Add(a, uint32(u)+752)) = ed
	ef = u + ed<<5 + 624
	goto aR
aW:
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jp + eJ
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jq - eJ) & 3
	goto c
p:
	er = 0
	es = d + 20
	ah = e - 936
	et = *(*int32)(unsafe.Add(a, uint32(ah)+756))
	if et != 0 {
		goto cQ
	}
	m.StepsLeft = b - 1
	jb = Fn3341(m, e, es, er)
	a = m.M
	b = m.StepsLeft
	ev = jb
cR:
	if ev == 0 {
		c = er
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ew = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jc + ew
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ex - ew) & 3
	h = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+532))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(C) < uint32(o) {
		goto cS
	}
	m.StepsLeft = b - 1
	Fn10874(m, C, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	Fn10874(m, a3, ce)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if uint32(ce) <= uint32(a3) {
		goto cT
	}
	em = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(em+a3<<2)))
	if uint32(i3) <= uint32(ej) {
		goto cU
	}
	en = 0
cV:
	eo = en
	ep = 1
	goto aT
cU:
	i4 = *(*int32)(unsafe.Add(a, uint32(em+el<<2)))
	en = base.B2i32(uint32(ej) < uint32(i4))
	goto cV
aU:
	eq = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, eq, 1)
	a = m.M
	b = m.StepsLeft
	c = eq
	goto a
cQ:
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(ah)+756)) = et - cf
	i9 = *(*int32)(unsafe.Add(a, uint32(ah)+752))
	eu = (i9 + cf) & 3
	*(*int32)(unsafe.Add(a, uint32(ah)+752)) = eu
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ah+eu<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(ja)
	ev = cf
	goto cR
I:
	eC = S + ex<<5
	D = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)+532))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(E) < uint32(p) {
		goto cW
	}
	m.StepsLeft = b - 1
	Fn10874(m, E, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	m.StepsLeft = b - 1
	Fn10874(m, a7, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn10874(m, a4, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	m.StepsLeft = b - 1
	Fn10874(m, ak, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m.StepsLeft = b - 1
	Fn10874(m, aj, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(ai+C<<2)))
	if uint32(jd) <= uint32(B) {
		goto c1
	}
	a5 = 0
c2:
	ey = o - 2
	if uint32(ey) <= uint32(a5) {
		goto c3
	}
	a6 = a5
	cg = ey
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = 1
	eA = int32(uint32(cg-a6)>>(uint(ez)%32)) + a6
	a7 = eA + ez
	if uint32(o) <= uint32(a7) {
		goto cX
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai+a7<<2)))
	jh = base.B2i32(uint32(B) < uint32(ch))
	if uint32(B) < uint32(ch) {
		goto c5
	}
	ci = cg
c6:
	if uint32(B) < uint32(ch) {
		goto c7
	}
	a8 = a7
c8:
	if uint32(a8) < uint32(ci) {
		a6 = a8
		cg = ci
		goto c4
	}
	cj = a8
c9:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = cj
	ck = cj
J:
	eB = ck
	goto I
c1:
	aj = C + 1
	if uint32(o) <= uint32(aj) {
		goto c0
	}
	je = *(*int32)(unsafe.Add(a, uint32(ai+aj<<2)))
	if uint32(B) < uint32(je) {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aj
	ak = C + 2
	if uint32(o) <= uint32(ak) {
		goto cZ
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ai+ak<<2)))
	if uint32(B) < uint32(jf) {
		ck = aj
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = ak
	a4 = C + 3
	if uint32(o) <= uint32(a4) {
		goto cY
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ai+a4<<2)))
	if uint32(B) < uint32(jg) {
		ck = ak
		goto J
	}
	a5 = a4
	goto c2
da:
	eB = C
	goto I
c3:
	cj = a5
	goto c9
c5:
	ci = eA
	goto c6
c7:
	a8 = a6
	goto c8
K:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if eG != eB {
		goto db
	}
	eH = jn
dc:
	cq = eH
	goto aV
dd:
	m.StepsLeft = b - 1
	Fn10874(m, bc, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	Fn10874(m, a9, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.StepsLeft = b - 1
	Fn10874(m, an, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	m.StepsLeft = b - 1
	Fn10874(m, am, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(al+E<<2)))
	if uint32(ji) <= uint32(D) {
		goto dh
	}
	ba = 0
di:
	eD = p - 2
	if uint32(eD) <= uint32(ba) {
		goto dj
	}
	bb = ba
	cl = eD
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = 1
	eF = int32(uint32(cl-bb)>>(uint(eE)%32)) + bb
	bc = eF + eE
	if uint32(p) <= uint32(bc) {
		goto dd
	}
	cm = *(*int32)(unsafe.Add(a, uint32(al+bc<<2)))
	jm = base.B2i32(uint32(D) < uint32(cm))
	if uint32(D) < uint32(cm) {
		goto dl
	}
	cn = cl
dm:
	if uint32(D) < uint32(cm) {
		goto dn
	}
	bd = bc
do:
	if uint32(bd) < uint32(cn) {
		bb = bd
		cl = cn
		goto dk
	}
	co = bd
dp:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = co
	cp = co
L:
	eG = cp
	goto K
dh:
	am = E + 1
	if uint32(p) <= uint32(am) {
		goto dg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(al+am<<2)))
	if uint32(D) < uint32(jj) {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = am
	an = E + 2
	if uint32(p) <= uint32(an) {
		goto df
	}
	jk = *(*int32)(unsafe.Add(a, uint32(al+an<<2)))
	if uint32(D) < uint32(jk) {
		cp = am
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = an
	a9 = E + 3
	if uint32(p) <= uint32(a9) {
		goto de
	}
	jl = *(*int32)(unsafe.Add(a, uint32(al+a9<<2)))
	if uint32(D) < uint32(jl) {
		cp = an
		goto L
	}
	ba = a9
	goto di
dq:
	eG = E
	goto K
dj:
	co = ba
	goto dp
dl:
	cn = eF
	goto dm
dn:
	bd = bb
	goto do
db:
	eH = 1
	goto dc
cf:
	eL = 3
	goto cg
b3:
	eN = 3
	goto b4
bV:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(eP+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(jy)
	eT = eP
	eU = eO
	eV = dn
	goto bW
bX:
	cw = l0 + 624
	eW = cw + eT<<5
	if eV != 0 {
		goto M
	}
	eX = d + 20
	cx = l0 + 88
	eY = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	eZ = 0
	jF = *(*int32)(unsafe.Add(a, uint32(cx)+528))
	be = jE - jF
	e0 = be + 1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(e0) < uint32(cy) {
		goto dr
	}
	e3 = eZ
	e4 = eZ
ds:
	*(*uint8)(unsafe.Add(a, uint32(eX)+1)) = uint8(e4)
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(e3)
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if jI == 0 {
		goto dt
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if jJ == 0 {
		goto M
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(cw+(jK+1)&3<<5))))
	fm = jL
du:
	if fm&255 != 29 {
		goto z
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0+j1<<5+628)))
	j3 = m.G0
	cK = j3 - 16
	m.G0 = cK
	v = e - 936
	fn = *(*int32)(unsafe.Add(a, uint32(v)+756))
	if fn != 0 {
		goto dv
	}
	fq = cK + 15
	m.StepsLeft = b - 1
	j5 = Fn3341(m, e, fq, 0)
	a = m.M
	b = m.StepsLeft
	if j5 == 0 {
		goto N
	}
	fr = fq
dw:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	if j6 == 29 {
		goto N
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(v)+756))
	fs = 1
	*(*int32)(unsafe.Add(a, uint32(v)+756)) = j7 + fs
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+752))
	*(*int32)(unsafe.Add(a, uint32(v)+752)) = (j8 - fs) & 3
N:
	m.G0 = cK + 16
	m.StepsLeft = b - 1
	j9 = Fn2789(m, l0, j2, l1, 1)
	a = m.M
	b = m.StepsLeft
	c = j9
	goto a
bY:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	switch aq - 11 {
	case 0, 2:
		goto O
	default:
	}
	if base.B2i32(uint32((aq-56)&255) < 16)|base.B2i32(uint32(aq-73) < 6) != 0 {
		goto O
	}
	if aq != 17 {
		ft = aq
		goto bZ
	}
O:
	m.StepsLeft = b - 1
	jD = Fn2788(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	c = jD
	goto a
M:
	e6 = 0
	e7 = d + 20
	ar = e - 936
	e8 = *(*int32)(unsafe.Add(a, uint32(ar)+756))
	if e8 != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	jO = Fn3341(m, e, e7, e6)
	a = m.M
	b = m.StepsLeft
	fa = jO
dy:
	if fa == 0 {
		c = e6
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jP + fb
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fc - fb) & 3
	i = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	G = *(*int32)(unsafe.Add(a, uint32(i)+532))
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(G) < uint32(q) {
		goto dz
	}
	m.StepsLeft = b - 1
	Fn10874(m, G, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	Fn10874(m, be, cy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	if uint32(cy) <= uint32(be) {
		goto dA
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(e1+be<<2)))
	if uint32(jG) <= uint32(eY) {
		goto dB
	}
	e2 = 0
dC:
	e3 = e2
	e4 = 1
	goto ds
dB:
	jH = *(*int32)(unsafe.Add(a, uint32(e1+e0<<2)))
	e2 = base.B2i32(uint32(eY) < uint32(jH))
	goto dC
dt:
	e5 = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, e5, 1)
	a = m.M
	b = m.StepsLeft
	c = e5
	goto a
dx:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+756)) = e8 - cz
	jM = *(*int32)(unsafe.Add(a, uint32(ar)+752))
	e9 = (jM + cz) & 3
	*(*int32)(unsafe.Add(a, uint32(ar)+752)) = e9
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(ar+e9<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(jN)
	fa = cz
	goto dy
P:
	fh = cw + fc<<5
	H = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)+532))
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(I) < uint32(r) {
		goto dD
	}
	m.StepsLeft = b - 1
	Fn10874(m, I, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	m.StepsLeft = b - 1
	Fn10874(m, bi, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = b - 1
	Fn10874(m, bf, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	m.StepsLeft = b - 1
	Fn10874(m, au, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	m.StepsLeft = b - 1
	Fn10874(m, at, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(as+G<<2)))
	if uint32(jQ) <= uint32(F) {
		goto dI
	}
	bg = 0
dJ:
	fd = q - 2
	if uint32(fd) <= uint32(bg) {
		goto dK
	}
	bh = bg
	cA = fd
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = 1
	ff = int32(uint32(cA-bh)>>(uint(fe)%32)) + bh
	bi = ff + fe
	if uint32(q) <= uint32(bi) {
		goto dE
	}
	cB = *(*int32)(unsafe.Add(a, uint32(as+bi<<2)))
	jU = base.B2i32(uint32(F) < uint32(cB))
	if uint32(F) < uint32(cB) {
		goto dM
	}
	cC = cA
dN:
	if uint32(F) < uint32(cB) {
		goto dO
	}
	bj = bi
dP:
	if uint32(bj) < uint32(cC) {
		bh = bj
		cA = cC
		goto dL
	}
	cD = bj
dQ:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = cD
	cE = cD
Q:
	fg = cE
	goto P
dI:
	at = G + 1
	if uint32(q) <= uint32(at) {
		goto dH
	}
	jR = *(*int32)(unsafe.Add(a, uint32(as+at<<2)))
	if uint32(F) < uint32(jR) {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = at
	au = G + 2
	if uint32(q) <= uint32(au) {
		goto dG
	}
	jS = *(*int32)(unsafe.Add(a, uint32(as+au<<2)))
	if uint32(F) < uint32(jS) {
		cE = at
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = au
	bf = G + 3
	if uint32(q) <= uint32(bf) {
		goto dF
	}
	jT = *(*int32)(unsafe.Add(a, uint32(as+bf<<2)))
	if uint32(F) < uint32(jT) {
		cE = au
		goto Q
	}
	bg = bf
	goto dJ
dR:
	fg = G
	goto P
dK:
	cD = bg
	goto dQ
dM:
	cC = ff
	goto dN
dO:
	bj = bh
	goto dP
R:
	if fg != fl {
		goto z
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	fm = j0
	goto du
dS:
	m.StepsLeft = b - 1
	Fn10874(m, bn, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	m.StepsLeft = b - 1
	Fn10874(m, bk, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	m.StepsLeft = b - 1
	Fn10874(m, ax, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	m.StepsLeft = b - 1
	Fn10874(m, aw, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(av+I<<2)))
	if uint32(jV) <= uint32(H) {
		goto dW
	}
	bl = 0
dX:
	fi = r - 2
	if uint32(fi) <= uint32(bl) {
		goto dY
	}
	bm = bl
	cF = fi
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = 1
	fk = int32(uint32(cF-bm)>>(uint(fj)%32)) + bm
	bn = fk + fj
	if uint32(r) <= uint32(bn) {
		goto dS
	}
	cG = *(*int32)(unsafe.Add(a, uint32(av+bn<<2)))
	jZ = base.B2i32(uint32(H) < uint32(cG))
	if uint32(H) < uint32(cG) {
		goto d0
	}
	cH = cF
d1:
	if uint32(H) < uint32(cG) {
		goto d2
	}
	bo = bn
d3:
	if uint32(bo) < uint32(cH) {
		bm = bo
		cF = cH
		goto dZ
	}
	cI = bo
d4:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = cI
	cJ = cI
S:
	fl = cJ
	goto R
dW:
	aw = I + 1
	if uint32(r) <= uint32(aw) {
		goto dV
	}
	jW = *(*int32)(unsafe.Add(a, uint32(av+aw<<2)))
	if uint32(H) < uint32(jW) {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aw
	ax = I + 2
	if uint32(r) <= uint32(ax) {
		goto dU
	}
	jX = *(*int32)(unsafe.Add(a, uint32(av+ax<<2)))
	if uint32(H) < uint32(jX) {
		cJ = aw
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ax
	bk = I + 3
	if uint32(r) <= uint32(bk) {
		goto dT
	}
	jY = *(*int32)(unsafe.Add(a, uint32(av+bk<<2)))
	if uint32(H) < uint32(jY) {
		cJ = ax
		goto S
	}
	bl = bk
	goto dX
d5:
	fl = I
	goto R
dY:
	cI = bl
	goto d4
d0:
	cH = fk
	goto d1
d2:
	bo = bm
	goto d3
dv:
	fo = 1
	*(*int32)(unsafe.Add(a, uint32(v)+756)) = fn - fo
	j4 = *(*int32)(unsafe.Add(a, uint32(v)+752))
	fp = (j4 + fo) & 3
	*(*int32)(unsafe.Add(a, uint32(v)+752)) = fp
	fr = v + fp<<5 + 624
	goto dw
b0:
	m.StepsLeft = b - 1
	kb = Fn2785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = kb
	goto a
b1:
	fv = 3
	goto b2
bT:
	fx = 3
	goto bU
bM:
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fA - fB
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fC = (kn + fB) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fC
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fC<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(fD)
	fE = fD
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 309, 0)
	a = m.M
	b = m.StepsLeft
	U = T
	goto e
bP:
	fG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fF - fG
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fH = (kr + fG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fH
	fJ = l0 + fH<<5 + 624
	goto bQ
bR:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ku + fK
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kv - fK) & 3
	goto bS
bJ:
	V = 0
	m.StepsLeft = b - 1
	fS = Fn2780(m, l0, V, l1, 1, V)
	a = m.M
	b = m.StepsLeft
	if fS == V {
		aA = V
		goto h
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fT != 0 {
		goto d6
	}
	m.StepsLeft = b - 1
	kF = Fn3341(m, fM, w+15, 2)
	a = m.M
	b = m.StepsLeft
	if kF == 0 {
		aA = V
		goto h
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+15)))
	fX = kG
d7:
	if fX != 16 {
		goto d8
	}
	aA = fS
	goto h
bG:
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fN - fO
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fP = (kB + fO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fP
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(w)+14)) = uint8(fQ)
	fR = fQ
	goto bI
d6:
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fT - fU
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fV = (kE + fU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fV
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fV<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(fW)
	fX = fW
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	aA = V
	goto h
bK:
	m.StepsLeft = b - 1
	kH = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	fY = base.B2i32(kH != 0)
	goto bL
g:
	f9 = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, kO, 156, f9)
	a = m.M
	b = m.StepsLeft
	bq = f9
	goto j
y:
	f8 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, f8)
	a = m.M
	b = m.StepsLeft
	bq = f8
	goto j
bz:
	if bp == 0 {
		goto g
	}
	cR = bp
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+8)))
	if int32(1)<<(uint(f0)%32)&212480 != 0 {
		goto ea
	}
	f1 = 0
eb:
	if f1 != 0 {
		goto bF
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if f2 != 0 {
		cR = f2
		goto d9
	}
	goto g
ea:
	f1 = base.B2i32(uint32(f0) <= 17)
	goto eb
bA:
	f5 = base.B2i32(uint32(f4) <= 17)
	goto bB
bC:
	f6 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if f6 != 0 {
		aC = f6
		goto x
	}
	if f3 != 0 {
		goto y
	}
	goto g
bE:
	f3 = 1
	aC = aD
	goto x
T:
	m.StepsLeft = b - 1
	k1 = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if k1 != 0 {
		goto ec
	}
	gh = 0
ed:
	bt = gh
	goto i
bw:
	if br != 0 {
		goto ee
	}
ef:
	gc = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, gc)
	a = m.M
	b = m.StepsLeft
	bt = gc
	goto i
ee:
	bs = br
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if kZ == 0 {
		goto eh
	}
ei:
	gb = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if gb != 0 {
		bs = gb
		goto eg
	}
	goto ef
eh:
	k0 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if k0 == ga {
		goto T
	}
	goto ei
bx:
	cT = br
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+8)))
	if int32(1)<<(uint(gd)%32)&212488 != 0 {
		goto ek
	}
	ge = 0
el:
	if ge != 0 {
		goto T
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if gf != 0 {
		cT = gf
		goto ej
	}
	goto by
ek:
	ge = base.B2i32(uint32(gd) <= 17)
	goto el
ec:
	gh = 5
	goto ed
em:
	k5 = m.G0
	bu = k5 - 16
	m.G0 = bu
	bv = l0 + 624
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gj = bv + cU<<5
	gk = l0 + 936
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gl != 0 {
		goto en
	}
	m.StepsLeft = b - 1
	lc = Fn3341(m, gk, bu+15, 1)
	a = m.M
	b = m.StepsLeft
	if lc == 0 {
		goto eo
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	le = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cX = lf
	gq = le
	gr = ld + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gr
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cX - 1) & 3
	gs = l0 + 88
	m.StepsLeft = b - 1
	lg = Fn3273(m, gs, gq)
	a = m.M
	b = m.StepsLeft
	gt = bv + cX<<5
	lh = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	m.StepsLeft = b - 1
	li = Fn3273(m, gs, lh)
	a = m.M
	b = m.StepsLeft
	if lg != li {
		goto U
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	gu = lj
eq:
	gv = gu & 255
	if int32(1)<<(uint(gv)%32)&16391 != 0 {
		goto er
	}
	gw = 0
es:
	if gw != 0 {
		goto U
	}
	bx = 0
	m.StepsLeft = b - 1
	lk = Fn2780(m, l0, bx, l1, 1, bx)
	a = m.M
	b = m.StepsLeft
	if lk == bx {
		by = bx
		goto k
	}
U:
	m.StepsLeft = b - 1
	ll = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if ll != 0 {
		goto et
	}
	gx = 0
eu:
	by = gx
k:
	m.G0 = bu + 16
	c = by
	goto a
bu:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+88)))
	if k4&128 != 0 {
		goto em
	}
	goto bv
eo:
	by = 0
	goto k
ev:
	gy = 0
	m.StepsLeft = b - 1
	Fn2644(m, gk, 134, gy)
	a = m.M
	b = m.StepsLeft
	by = gy
	goto k
ew:
	m.StepsLeft = b - 1
	Fn10874(m, bw, cV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
en:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bw = k6 - k7
	gm = bw + 1
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(cV) <= uint32(gm) {
		goto ev
	}
	if uint32(cV) <= uint32(bw) {
		goto ew
	}
	cW = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	k8 = *(*int32)(unsafe.Add(a, uint32(gn+bw<<2)))
	if uint32(cW) < uint32(k8) {
		goto ex
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(gn+gm<<2)))
	if !(uint32(k9) <= uint32(cW)) {
		la = int32(*(*uint8)(unsafe.Add(a, uint32(bv+(cU+1)&3<<5))))
		gu = la
		goto eq
	}
ex:
	gp = (cU + 1) & 3
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bv+gp<<5))))
	*(*uint8)(unsafe.Add(a, uint32(bu)+15)) = uint8(lb)
	cX = gp
	gq = cW
	gr = gl
	goto ep
er:
	gw = base.B2i32(uint32(gv) <= 14)
	goto es
et:
	gx = 4
	goto eu
bn:
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(gz)+33)))
	if lp&64 == 0 {
		goto bp
	}
	goto bo
bt:
	J = 0
	m.StepsLeft = b - 1
	lu = Fn2780(m, l0, J, l1, 1, J)
	a = m.M
	b = m.StepsLeft
	if lu == J {
		K = J
		goto b
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gG != 0 {
		goto ey
	}
	m.StepsLeft = b - 1
	lw = Fn3341(m, gA, f+15, 2)
	a = m.M
	b = m.StepsLeft
	if lw == 0 {
		K = J
		goto b
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	gK = lx
ez:
	if gK != 16 {
		goto eA
	}
	ly = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ly)
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ + 16
	lz = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = lz
	m.StepsLeft = b - 1
	lA = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	lB = *(*int32)(unsafe.Add(a, uint32(f)))
	lC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lC
	if lA == 0 {
		K = J
		goto b
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = lE | 4096
	K = 1
	goto b
bq:
	gC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gB - gC
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gD = (lr + gC) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gD
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+gD<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(gE)
	gF = gE
	goto bs
ey:
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gG - gH
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gI = (lv + gH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gI
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+gI<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(gJ)
	gK = gJ
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 266, 0)
	a = m.M
	b = m.StepsLeft
	K = J
	goto b
bh:
	W = 0
	goto d
eB:
	g0 = 0
	m.StepsLeft = b - 1
	Fn2644(m, gN, 134, g0)
	a = m.M
	b = m.StepsLeft
	W = g0
	goto d
eC:
	m.StepsLeft = b - 1
	Fn10874(m, bB, c1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gY = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 242, gY)
	a = m.M
	b = m.StepsLeft
	W = gY
	goto d
bk:
	gX = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 246, gX)
	a = m.M
	b = m.StepsLeft
	W = gX
	goto d
bg:
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	bB = lG - lH
	gP = bB + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(c1) <= uint32(gP) {
		goto eB
	}
	if uint32(c1) <= uint32(bB) {
		goto eC
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	lI = *(*int32)(unsafe.Add(a, uint32(gQ+bB<<2)))
	if uint32(c2) < uint32(lI) {
		goto eD
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(gQ+gP<<2)))
	if !(uint32(lJ) <= uint32(c2)) {
		lK = int32(*(*uint8)(unsafe.Add(a, uint32(bA+(c0+1)&3<<5))))
		gW = lK
		goto bj
	}
eD:
	gR = (c0 + 1) & 3
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(bA+gR<<5))))
	*(*uint8)(unsafe.Add(a, uint32(bz)+15)) = uint8(lL)
	c3 = gR
	gS = c2
	gT = gO
	goto bi
bl:
	gZ = 6
	goto bm
bd:
	g1 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 280, g1, 1)
	a = m.M
	b = m.StepsLeft
	c = g1
	goto a
be:
	g3 = g2
	goto bf
s:
	he = 0
	hf = d + 20
	aF = e - 936
	hg = *(*int32)(unsafe.Add(a, uint32(aF)+756))
	if hg != 0 {
		goto eE
	}
	m.StepsLeft = b - 1
	ml = Fn3341(m, e, hf, he)
	a = m.M
	b = m.StepsLeft
	hi = ml
eF:
	if hi == 0 {
		c = he
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mm + hj
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hk - hj) & 3
	k = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	N = *(*int32)(unsafe.Add(a, uint32(k)+532))
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(N) < uint32(s) {
		goto eG
	}
	m.StepsLeft = b - 1
	Fn10874(m, N, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	m.StepsLeft = b - 1
	Fn10874(m, bE, c6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if uint32(c6) <= uint32(bE) {
		goto eH
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	md = *(*int32)(unsafe.Add(a, uint32(g9+bE<<2)))
	if uint32(md) <= uint32(g6) {
		goto eI
	}
	ha = 0
eJ:
	hb = ha
	hc = 1
	goto a2
eI:
	me = *(*int32)(unsafe.Add(a, uint32(g9+g8<<2)))
	ha = base.B2i32(uint32(g6) < uint32(me))
	goto eJ
a3:
	hd = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, hd, 1)
	a = m.M
	b = m.StepsLeft
	c = hd
	goto a
eE:
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(aF)+756)) = hg - c7
	mj = *(*int32)(unsafe.Add(a, uint32(aF)+752))
	hh = (mj + c7) & 3
	*(*int32)(unsafe.Add(a, uint32(aF)+752)) = hh
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(aF+hh<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hf))) = uint8(mk)
	hi = c7
	goto eF
V:
	hp = c4 + hk<<5
	O = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	P = *(*int32)(unsafe.Add(a, uint32(k)+532))
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) < uint32(t) {
		goto eK
	}
	m.StepsLeft = b - 1
	Fn10874(m, P, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	m.StepsLeft = b - 1
	Fn10874(m, bI, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	m.StepsLeft = b - 1
	Fn10874(m, bF, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	m.StepsLeft = b - 1
	Fn10874(m, aI, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	m.StepsLeft = b - 1
	Fn10874(m, aH, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(aG+N<<2)))
	if uint32(mn) <= uint32(L) {
		goto eP
	}
	bG = 0
eQ:
	hl = s - 2
	if uint32(hl) <= uint32(bG) {
		goto eR
	}
	bH = bG
	c8 = hl
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = 1
	hn = int32(uint32(c8-bH)>>(uint(hm)%32)) + bH
	bI = hn + hm
	if uint32(s) <= uint32(bI) {
		goto eL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aG+bI<<2)))
	mr = base.B2i32(uint32(L) < uint32(c9))
	if uint32(L) < uint32(c9) {
		goto eT
	}
	da = c8
eU:
	if uint32(L) < uint32(c9) {
		goto eV
	}
	bJ = bI
eW:
	if uint32(bJ) < uint32(da) {
		bH = bJ
		c8 = da
		goto eS
	}
	db = bJ
eX:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = db
	dc = db
W:
	ho = dc
	goto V
eP:
	aH = N + 1
	if uint32(s) <= uint32(aH) {
		goto eO
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aG+aH<<2)))
	if uint32(L) < uint32(mo) {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aH
	aI = N + 2
	if uint32(s) <= uint32(aI) {
		goto eN
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aG+aI<<2)))
	if uint32(L) < uint32(mp) {
		dc = aH
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aI
	bF = N + 3
	if uint32(s) <= uint32(bF) {
		goto eM
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aG+bF<<2)))
	if uint32(L) < uint32(mq) {
		dc = aI
		goto W
	}
	bG = bF
	goto eQ
eY:
	ho = N
	goto V
eR:
	db = bG
	goto eX
eT:
	da = hn
	goto eU
eV:
	bJ = bH
	goto eW
X:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if ht != ho {
		goto eZ
	}
	hu = mx
e0:
	bP = hu
	goto a4
e1:
	m.StepsLeft = b - 1
	Fn10874(m, bN, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	Fn10874(m, bK, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	m.StepsLeft = b - 1
	Fn10874(m, aL, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	m.StepsLeft = b - 1
	Fn10874(m, aK, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(aJ+P<<2)))
	if uint32(ms) <= uint32(O) {
		goto e5
	}
	bL = 0
e6:
	hq = t - 2
	if uint32(hq) <= uint32(bL) {
		goto e7
	}
	bM = bL
	dd = hq
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = 1
	hs = int32(uint32(dd-bM)>>(uint(hr)%32)) + bM
	bN = hs + hr
	if uint32(t) <= uint32(bN) {
		goto e1
	}
	de = *(*int32)(unsafe.Add(a, uint32(aJ+bN<<2)))
	mw = base.B2i32(uint32(O) < uint32(de))
	if uint32(O) < uint32(de) {
		goto e9
	}
	df = dd
fa:
	if uint32(O) < uint32(de) {
		goto fb
	}
	bO = bN
fc:
	if uint32(bO) < uint32(df) {
		bM = bO
		dd = df
		goto e8
	}
	dg = bO
fd:
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = dg
	dh = dg
Y:
	ht = dh
	goto X
e5:
	aK = P + 1
	if uint32(t) <= uint32(aK) {
		goto e4
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2)))
	if uint32(O) < uint32(mt) {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aK
	aL = P + 2
	if uint32(t) <= uint32(aL) {
		goto e3
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aJ+aL<<2)))
	if uint32(O) < uint32(mu) {
		dh = aK
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+532)) = aL
	bK = P + 3
	if uint32(t) <= uint32(bK) {
		goto e2
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aJ+bK<<2)))
	if uint32(O) < uint32(mv) {
		dh = aL
		goto Y
	}
	bL = bK
	goto e6
fe:
	ht = P
	goto X
e7:
	dg = bL
	goto fd
e9:
	df = hs
	goto fa
fb:
	bO = bM
	goto fc
eZ:
	hu = 1
	goto e0
a5:
	my = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my)+4)))
	if mz&6 == 0 {
		goto u
	}
	goto r
a6:
	mC = *(*int32)(unsafe.Add(a, uint32(Q)+752))
	hA = 1
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(Q+(mC+hA)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(mD)
	hC = hA
	goto a9
a7:
	mF = *(*int32)(unsafe.Add(a, uint32(Q)+756))
	di = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+756)) = mF + di
	mG = *(*int32)(unsafe.Add(a, uint32(Q)+752))
	*(*int32)(unsafe.Add(a, uint32(Q)+752)) = (mG - di) & 3
	hB = di
	goto a8
ba:
	m.StepsLeft = b - 1
	mI = Fn2785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = mI
	goto a
bb:
	hE = 3
	goto bc
aY:
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(mO+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aN)+15)) = uint8(hF)
	hI = hF
	goto aZ
a0:
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mT + dl
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (mU - dl) & 3
	aO = 0
	m.StepsLeft = b - 1
	hJ = Fn2780(m, l0, aO, l1, dl, aO)
	a = m.M
	b = m.StepsLeft
	if hJ == aO {
		aP = aO
		goto f
	}
	m.StepsLeft = b - 1
	mV = Fn2784(m, l0)
	a = m.M
	b = m.StepsLeft
	if mV == 0 {
		aP = aO
		goto f
	}
	if hJ == 32 {
		goto ff
	}
	hK = 1
fg:
	aP = hK
	goto f
ff:
	hK = 3
	goto fg
ac:
	mX = *(*int32)(unsafe.Add(a, uint32(dm)+104))
	*(*int32)(unsafe.Add(a, uint32(dm)+104)) = mX - 1
	goto ad
}
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d6, s, c, ai, d7, d8, aj, ak, al, w, d9, ea, eb, ec, am, an int32
	var x, ed, ao, ee, ef, eg, eh, d, ap, ei, ej, aq, ar, as, y, ek int32
	var el, em, en, at, au, z, eo, av, ep, eq, er, es, A, aw, et, eu int32
	var ax, ev, ay, ew, e, az, ex, ey, aA, aB, aC, B, ez, eA, eB, eC int32
	var aD, aE, C, eD, aF, eE, eF, eG, eH, D, aG, eI, eJ, aH, eK, aI int32
	var eL, eM, aJ, aK, aL, aM, eN, eO, aN, aO, aP, eP, aQ, eQ, eR, f int32
	var aR, eS, eT, aS, aT, aU, aV, eU, eV, aW, aX, aY, eW, aZ, eX, eY int32
	var E, a0, eZ, e0, a1, e1, a2, e2, g, a3, e3, e4, a4, a5, a6, a7 int32
	var e5, e6, a8, a9, ba, e7, bb, e8, e9, F, bc, fa, fb, bd, fc, be int32
	var fd, bf, fe, bg, ff, fg, bh, bi, bj, G, fh, fi, fj, fk, bk, bl int32
	var H, fl, bm, fm, fn, fo, fp, bn, bo, bp, bq, fq, fr, br, bs, bt int32
	var fs, bu, ft, bv, fu, bw, fv, fw, bx, by, bz, I, fx, fy, fz, fA int32
	var bA, bB, J, fB, bC, fC, fD, fE, fF, K, bD, fG, fH, bE, fI, bF int32
	var fJ, bG, fK, fL, bH, bI, bJ, bK, fM, fN, bL, bM, bN, fO, bO, fP int32
	var fQ, L, bP, fR, fS, bQ, fT, bR, fU, bS, fV, bT, fW, fX, bU, bV int32
	var bW, N, fY, fZ, f0, f1, f2, h, bX, bY, bZ, O, f3, f4, f5, f6 int32
	var b0, b1, P, f7, b2, f8, f9, ga, gb, b3, b4, gc, i, gd, b5, b6 int32
	var b7, Q, ge, gf, gg, gh, b8, b9, R, gi, ca, gj, gk, gl, cb, cc int32
	var S, gm, cd, gn, gp, gq, gr, j, ce, cf, cg, T, gs, gt, gu, gv int32
	var ch, ci, U, gw, cj, gx, gy, gz, gA, ck, cl, gB, k, gC, cm, cn int32
	var co, V, gD, gE, gF, gG, cp, cq, W, gH, cr, gI, gJ, gK, gL, cs int32
	var ct, cu, cv, gM, gN, gO, gP, l, cw, cx, cy, cz, gQ, gR, cA, cB int32
	var cC, gS, cD, gT, gU, cE, cF, gV, n, gW, cG, cH, cI, cJ, gX, gY int32
	var cK, cL, cM, gZ, cN, g0, cO, cP, cQ, g1, cR, g2, g3, g4, o, cS int32
	var cT, cU, cV, g5, g6, cW, cX, cY, g7, cZ, g8, g9, c0, c1, ha, p int32
	var hb, c2, c3, c4, c5, hc, hd, c6, c7, c8, he, c9, hf, da, hg, db int32
	var hh, dc, X, hi, hj, hk, hl, dd, de, q, df, dg, hm, dh, Y, hn int32
	var ho, hp, hq, di, hr, dj, dk, hs, ht, dl, dm, r, dn, do, hu, dp int32
	var dq, hv, hw, dr, hx, ds, hy, Z, hz, dt, aa, hA, ab, hB, hC, hD int32
	var hE, t, hF, du, hG, hH, ac, hI, dv, dw, hJ, ad, hK, hL, hM, u int32
	var hN, dx, hO, hP, dy, dz, hQ, hR, dA, dB, dC, dD, ae, hS, hT, hU int32
	var hV, dE, dF, af, hW, dG, hX, hY, hZ, h0, h1, h2, dH, dI, dJ, dK int32
	var dL, h3, h4, dM, dN, dO, h5, dP, h6, h7, h8, dQ, h9, dR, ia, ib int32
	var dS, dT, dU, ag, ic, id, ie, ig, dV, dW, ah, ih, dX, ii, ij, ik int32
	var il, dY, dZ, d0, d1, im, in, d2, d3, d4, io, d5, ip int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ea, ee, el, ep, eA, eE, eO, eQ, eV, eX, e6, e8, fi, fm, fr, ft
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fy, fC, fN, fP, fZ, f4, f8, gf, gj, gn, gt, gx, gE, gI, gN, gO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gR, gT, gY, g0, g2, g3, g6, g8, hd, hf, hj, ho, ht, hw, hK, hT
	_, _, _, _, _, _, _ = hX, h4, h6, id, ii, in, ip
	d6 = m.G0
	s = d6 - 16
	m.G0 = s
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	default:
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = s + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
G:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if ia == 2 {
		goto H
	}
	if dR != 3 {
		goto c
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dY = int32(uint32(l1) >> 3)
	dZ = int32(1) << (uint(dY) % 32)
	d0 = l1&-1048576 | 64
	d1 = d0 + int32(uint32(l1)>>6)&16380 - 256
	im = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d1)))))
	if dZ&im != 0 {
		goto a
	}
	if il == 2 {
		goto I
	}
	d2 = 1
	d3 = dY&131071 + d2
	d4 = d0 + int32(uint32(d3)>>3)&32764 - 256
	io = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d4)))))
	d5 = d2 << (uint(d3) % 32)
	if io&d5 != 0 {
		goto a
	}
	ip = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(d4))), base.Ui32(d5)))
J:
	m.StepsLeft = b - 1
	Fn3549(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto a
y:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if h9 == 2 {
		goto K
	}
	if dQ != 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3547(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
F:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if hQ == 2 {
		goto L
	}
	if dz != 3 {
		goto c
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dH = int32(uint32(l1) >> 3)
	dI = int32(1) << (uint(dH) % 32)
	dJ = l1 & -1048576
	dK = dJ | 64
	dL = dK + int32(uint32(l1)>>6)&16380 - 256
	h3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dL)))))
	if dI&h3 != 0 {
		goto a
	}
	if h2 == 2 {
		goto M
	}
	dM = 1
	dN = dH&131071 + dM
	dO = dK + int32(uint32(dN)>>3)&32764 - 256
	h5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dO)))))
	dP = dM << (uint(dN) % 32)
	if h5&dP != 0 {
		goto a
	}
	h6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dO))), base.Ui32(dP)))
N:
	if l1 != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn5552(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
w:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if hy == 2 {
		goto Q
	}
	if ds != 3 {
		goto c
	}
	ac = l1 & -1048576
	hI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hI != 0 {
		goto a
	}
	dv = int32(1) << (uint(int32(uint32(l1)>>3)) % 32)
	dw = ac + int32(uint32(l1)>>6)&16380 - 192
	hJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dw)))))
	if dv&hJ != 0 {
		goto a
	}
	ad = 0
	hK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dw))), base.Ui32(dv)))
	if l1 == ad {
		u = ad
		goto t
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hL != 0 {
		u = ad
		goto t
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hM
	u = l0
t:
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 3 <= uint32(hN) {
		goto R
	}
S:
	if u == 0 {
		goto a
	}
	dy = u
T:
	*(*int32)(unsafe.Add(a, uint32(dy)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
z:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if hx == 2 {
		goto U
	}
	if dr != 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3546(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
x:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if hg == 2 {
		goto V
	}
	if da != 3 {
		goto c
	}
	di = l1 & -1048576
	hr = *(*int32)(unsafe.Add(a, uint32(di)))
	if hr != 0 {
		goto a
	}
	dj = int32(1) << (uint(int32(uint32(l1)>>3)) % 32)
	dk = di + int32(uint32(l1)>>6)&16380 - 192
	hs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dk)))))
	if dj&hs != 0 {
		goto a
	}
	ht = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dk))), base.Ui32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dl&16 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn3545(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
A:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if fW == 2 {
		goto X
	}
	if bT != 3 {
		goto c
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cs = int32(uint32(l1) >> 3)
	ct = int32(1) << (uint(cs) % 32)
	cu = l1&-1048576 | 64
	cv = cu + int32(uint32(l1)>>6)&16380 - 256
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cv)))))
	if ct&gM != 0 {
		goto a
	}
	if gL == 2 {
		goto Y
	}
	cO = 1
	cP = cs&131071 + cO
	cQ = cu + int32(uint32(cP)>>3)&32764 - 256
	g1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ)))))
	cR = cO << (uint(cP) % 32)
	if g1&cR != 0 {
		goto a
	}
	g2 = 0
	g3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cQ))), base.Ui32(cR)))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = int32(uint32(o) >> 3)
	cT = int32(1) << (uint(cS) % 32)
	cU = o&-1048576 | 64
	cV = cU + int32(uint32(o)>>6)&16380 - 256
	g5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)))))
	if cT&g5 != 0 {
		goto o
	}
	if g4 == 2 {
		goto Z
	}
	cW = 1
	cX = cS&131071 + cW
	cY = cU + int32(uint32(cX)>>3)&32764 - 256
	g7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cY)))))
	cZ = cW << (uint(cX) % 32)
	if g7&cZ != 0 {
		goto o
	}
	g8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cY))), base.Ui32(cZ)))
aa:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if c0 != 0 {
		goto ab
	}
ac:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(c1) < 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3538(m, l0, c1)
	a = m.M
	b = m.StepsLeft
o:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ha&16 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p == 0 {
		goto e
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	c2 = int32(uint32(p) >> 3)
	c3 = int32(1) << (uint(c2) % 32)
	c4 = p&-1048576 | 64
	c5 = c4 + int32(uint32(p)>>6)&16380 - 256
	hc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c5)))))
	if c3&hc != 0 {
		goto e
	}
	if hb == 2 {
		goto ad
	}
	c6 = 1
	c7 = c2&131071 + c6
	c8 = c4 + int32(uint32(c7)>>3)&32764 - 256
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c8)))))
	c9 = c6 << (uint(c7) % 32)
	if he&c9 != 0 {
		goto e
	}
	hf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(c8))), base.Ui32(c9)))
ae:
	m.StepsLeft = b - 1
	Fn3549(m, l0, p)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
D:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if fV == 2 {
		goto af
	}
	if bS != 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11148(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
v:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if fu == 2 {
		goto ag
	}
	if bv != 3 {
		goto c
	}
	bG = l1 & -1048576
	fK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if fK != 0 {
		goto f
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bH = int32(uint32(l1) >> 3)
	bI = int32(1) << (uint(bH) % 32)
	bJ = bG - -64
	bK = bJ + int32(uint32(l1)>>6)&16380 - 256
	fM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)))))
	if bI&fM != 0 {
		goto f
	}
	if fL == 2 {
		goto ah
	}
	bL = 1
	bM = bH&131071 + bL
	bN = bJ + int32(uint32(bM)>>3)&32764 - 256
	fO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN)))))
	bO = bL << (uint(bM) % 32)
	if fO&bO != 0 {
		goto f
	}
	fP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bN))), base.Ui32(bO)))
ai:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(fQ) < uint32(L+1) {
		goto aj
	}
	bQ = L
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(fT+bQ<<2))) = l1 | bR
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fU + bR
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
E:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if ff == 2 {
		goto am
	}
	if bg != 3 {
		goto c
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bn = int32(uint32(l1) >> 3)
	bo = int32(1) << (uint(bn) % 32)
	bp = l1&-1048576 | 64
	bq = bp + int32(uint32(l1)>>6)&16380 - 256
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)))))
	if bo&fq != 0 {
		goto a
	}
	if fp == 2 {
		goto an
	}
	br = 1
	bs = bn&131071 + br
	bt = bp + int32(uint32(bs)>>3)&32764 - 256
	fs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bt)))))
	bu = br << (uint(bs) % 32)
	if fs&bu != 0 {
		goto a
	}
	ft = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bt))), base.Ui32(bu)))
	m.StepsLeft = b - 1
	Fn3541(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
C:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if fe == 2 {
		goto ao
	}
	if bf != 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11148(m, l0, l1, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
B:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if d7 == 2 {
		goto ap
	}
	if ai != 3 {
		goto c
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aJ = int32(uint32(l1) >> 3)
	aK = int32(1) << (uint(aJ) % 32)
	aL = l1&-1048576 | 64
	aM = aL + int32(uint32(l1)>>6)&16380 - 256
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	if aK&eN != 0 {
		goto a
	}
	if eM == 2 {
		goto aq
	}
	aN = 1
	aO = aJ&131071 + aN
	aP = aL + int32(uint32(aO)>>3)&32764 - 256
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	aQ = aN << (uint(aO) % 32)
	if eP&aQ != 0 {
		goto a
	}
	eQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aP))), base.Ui32(aQ)))
ar:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if f != 0 {
		goto as
	}
at:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < 2 {
		goto a
	}
	a3 = g & -1048576
	e3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if e3 != 0 {
		goto g
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	a4 = int32(uint32(g) >> 3)
	a5 = int32(1) << (uint(a4) % 32)
	a6 = a3 - -64
	a7 = a6 + int32(uint32(g)>>6)&16380 - 256
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	if a5&e5 != 0 {
		goto g
	}
	if e4 == 2 {
		goto au
	}
	a8 = 1
	a9 = a4&131071 + a8
	ba = a6 + int32(uint32(a9)>>3)&32764 - 256
	e7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	bb = a8 << (uint(a9) % 32)
	if e7&bb != 0 {
		goto g
	}
	e8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ba))), base.Ui32(bb)))
av:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e9) < uint32(F+1) {
		goto aw
	}
	bd = F
ax:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	be = 1
	*(*int32)(unsafe.Add(a, uint32(fc+bd<<2))) = g | be
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fd + be
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
ap:
	if ai != 0 {
		goto c
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aj = int32(uint32(l1) >> 3)
	ak = int32(1) << (uint(aj) % 32)
	al = l1&-1048576 | 64
	w = al + int32(uint32(l1)>>6)&16380 - 256
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if ak&d9 != 0 {
		goto a
	}
	if d8 == 2 {
		goto az
	}
	am = 1
	an = aj&131071 + am
	x = al + int32(uint32(an)>>3)&32764 - 256
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	ao = am << (uint(an) % 32)
	if ed&ao != 0 {
		goto a
	}
	ee = 0
	ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	eg = int32(int64(ef) | int64(ao))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x))), uint32(eg))
aA:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if d != 0 {
		goto aB
	}
aC:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(e) < 2 {
		goto a
	}
	az = e & -1048576
	ex = *(*int32)(unsafe.Add(a, uint32(az)))
	if ex != 0 {
		goto h
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aA = int32(uint32(e) >> 3)
	aB = int32(1) << (uint(aA) % 32)
	aC = az - -64
	B = aC + int32(uint32(e)>>6)&16380 - 256
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if aB&ez != 0 {
		goto h
	}
	if ey == 2 {
		goto aD
	}
	aD = 1
	aE = aA&131071 + aD
	C = aC + int32(uint32(aE)>>3)&32764 - 256
	eD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	aF = aD << (uint(aE) % 32)
	if eD&aF != 0 {
		goto h
	}
	eE = 0
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	eG = int32(int64(eF) | int64(aF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(eG))
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(eH) < uint32(D+1) {
		goto aF
	}
	aH = D
aG:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(eK+aH<<2))) = e | aI
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eL + aI
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
az:
	ea = 0
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	ec = int32(int64(eb) | int64(ak))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(ec))
	goto aA
aB:
	ap = d & -1048576
	ei = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ei != 0 {
		goto i
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aq = int32(uint32(d) >> 3)
	ar = int32(1) << (uint(aq) % 32)
	as = ap - -64
	y = as + int32(uint32(d)>>6)&16380 - 256
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if ar&ek != 0 {
		goto i
	}
	if ej == 2 {
		goto aI
	}
	at = 1
	au = aq&131071 + at
	z = as + int32(uint32(au)>>3)&32764 - 256
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	av = at << (uint(au) % 32)
	if eo&av != 0 {
		goto i
	}
	ep = 0
	eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	er = int32(int64(eq) | int64(av))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(er))
aJ:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(es) < uint32(A+1) {
		goto aK
	}
	ax = A
aL:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(ev+ax<<2))) = d | ay
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ew + ay
aM:
	goto aC
i:
	goto aM
aI:
	el = 0
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	en = int32(int64(em) | int64(ar))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(en))
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn3529(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto i
aK:
	aw = 0
	m.StepsLeft = b - 1
	et = Fn3528(m, l0+36, int32(1)<<(uint(aw-base.I32_clz(A))%32))
	a = m.M
	b = m.StepsLeft
	if et == aw {
		goto aN
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ax = eu
	goto aL
h:
	goto aH
aD:
	eA = 0
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	eC = int32(int64(eB) | int64(aB))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(eC))
	goto aE
aO:
	m.StepsLeft = b - 1
	Fn3529(m, l0, e)
	a = m.M
	b = m.StepsLeft
	goto h
aF:
	aG = 0
	m.StepsLeft = b - 1
	eI = Fn3528(m, l0+36, int32(1)<<(uint(aG-base.I32_clz(D))%32))
	a = m.M
	b = m.StepsLeft
	if eI == aG {
		goto aO
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = eJ
	goto aG
aq:
	eO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aM))), base.Ui32(aK)))
	goto ar
as:
	aR = f & -1048576
	eS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eS != 0 {
		goto j
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aS = int32(uint32(f) >> 3)
	aT = int32(1) << (uint(aS) % 32)
	aU = aR - -64
	aV = aU + int32(uint32(f)>>6)&16380 - 256
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	if aT&eU != 0 {
		goto j
	}
	if eT == 2 {
		goto aP
	}
	aW = 1
	aX = aS&131071 + aW
	aY = aU + int32(uint32(aX)>>3)&32764 - 256
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	aZ = aW << (uint(aX) % 32)
	if eW&aZ != 0 {
		goto j
	}
	eX = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aY))), base.Ui32(aZ)))
aQ:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(eY) < uint32(E+1) {
		goto aR
	}
	a1 = E
aS:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(e1+a1<<2))) = f | a2
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e2 + a2
aT:
	goto at
j:
	goto aT
aP:
	eV = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aV))), base.Ui32(aT)))
	goto aQ
aU:
	m.StepsLeft = b - 1
	Fn3529(m, l0, f)
	a = m.M
	b = m.StepsLeft
	goto j
aR:
	a0 = 0
	m.StepsLeft = b - 1
	eZ = Fn3528(m, l0+36, int32(1)<<(uint(a0-base.I32_clz(E))%32))
	a = m.M
	b = m.StepsLeft
	if eZ == a0 {
		goto aU
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a1 = e0
	goto aS
g:
	goto ay
au:
	e6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a7))), base.Ui32(a5)))
	goto av
aV:
	m.StepsLeft = b - 1
	Fn3529(m, l0, g)
	a = m.M
	b = m.StepsLeft
	goto g
aw:
	bc = 0
	m.StepsLeft = b - 1
	fa = Fn3528(m, l0+36, int32(1)<<(uint(bc-base.I32_clz(F))%32))
	a = m.M
	b = m.StepsLeft
	if fa == bc {
		goto aV
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bd = fb
	goto ax
ao:
	if bf != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11147(m, l0, l1, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
am:
	if bg != 0 {
		goto c
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bh = int32(uint32(l1) >> 3)
	bi = int32(1) << (uint(bh) % 32)
	bj = l1&-1048576 | 64
	G = bj + int32(uint32(l1)>>6)&16380 - 256
	fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bi&fh != 0 {
		goto a
	}
	if fg == 2 {
		goto aW
	}
	bk = 1
	bl = bh&131071 + bk
	H = bj + int32(uint32(bl)>>3)&32764 - 256
	fl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	bm = bk << (uint(bl) % 32)
	if fl&bm != 0 {
		goto a
	}
	fm = 0
	fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	fo = int32(int64(fn) | int64(bm))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H))), uint32(fo))
	m.StepsLeft = b - 1
	Fn3540(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
aW:
	fi = 0
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	fk = int32(int64(fj) | int64(bi))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G))), uint32(fk))
	m.StepsLeft = b - 1
	Fn3540(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
an:
	fr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bq))), base.Ui32(bo)))
	m.StepsLeft = b - 1
	Fn3541(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
ag:
	if bv != 0 {
		goto c
	}
	bw = l1 & -1048576
	fv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if fv != 0 {
		goto k
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bx = int32(uint32(l1) >> 3)
	by = int32(1) << (uint(bx) % 32)
	bz = bw - -64
	I = bz + int32(uint32(l1)>>6)&16380 - 256
	fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if by&fx != 0 {
		goto k
	}
	if fw == 2 {
		goto aX
	}
	bA = 1
	bB = bx&131071 + bA
	J = bz + int32(uint32(bB)>>3)&32764 - 256
	fB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	bC = bA << (uint(bB) % 32)
	if fB&bC != 0 {
		goto k
	}
	fC = 0
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	fE = int32(int64(fD) | int64(bC))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J))), uint32(fE))
aY:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(fF) < uint32(K+1) {
		goto aZ
	}
	bE = K
a0:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(fI+bE<<2))) = l1 | bF
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fJ + bF
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
k:
	goto a1
aX:
	fy = 0
	fz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	fA = int32(int64(fz) | int64(by))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I))), uint32(fA))
	goto aY
a2:
	m.StepsLeft = b - 1
	Fn3529(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto k
aZ:
	bD = 0
	m.StepsLeft = b - 1
	fG = Fn3528(m, l0+36, int32(1)<<(uint(bD-base.I32_clz(K))%32))
	a = m.M
	b = m.StepsLeft
	if fG == bD {
		goto a2
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bE = fH
	goto a0
f:
	goto al
ah:
	fN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bK))), base.Ui32(bI)))
	goto ai
a3:
	m.StepsLeft = b - 1
	Fn3529(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto f
aj:
	bP = 0
	m.StepsLeft = b - 1
	fR = Fn3528(m, l0+36, int32(1)<<(uint(bP-base.I32_clz(L))%32))
	a = m.M
	b = m.StepsLeft
	if fR == bP {
		goto a3
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bQ = fS
	goto ak
af:
	if bS != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11147(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
X:
	if bT != 0 {
		goto c
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	bU = int32(uint32(l1) >> 3)
	bV = int32(1) << (uint(bU) % 32)
	bW = l1&-1048576 | 64
	N = bW + int32(uint32(l1)>>6)&16380 - 256
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if bV&fY != 0 {
		goto a
	}
	if fX == 2 {
		goto a4
	}
	cb = 1
	cc = bU&131071 + cb
	S = bW + int32(uint32(cc)>>3)&32764 - 256
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	cd = cb << (uint(cc) % 32)
	if gm&cd != 0 {
		goto a
	}
	gn = 0
	gp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	gq = int32(int64(gp) | int64(cd))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S))), uint32(gq))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = int32(uint32(j) >> 3)
	cf = int32(1) << (uint(ce) % 32)
	cg = j&-1048576 | 64
	T = cg + int32(uint32(j)>>6)&16380 - 256
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if cf&gs != 0 {
		goto p
	}
	if gr == 2 {
		goto a5
	}
	ch = 1
	ci = ce&131071 + ch
	U = cg + int32(uint32(ci)>>3)&32764 - 256
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	cj = ch << (uint(ci) % 32)
	if gw&cj != 0 {
		goto p
	}
	gx = 0
	gy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	gz = int32(int64(gy) | int64(cj))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U))), uint32(gz))
a6:
	gA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if ck != 0 {
		goto a7
	}
a8:
	cl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(cl) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, cl)
	a = m.M
	b = m.StepsLeft
p:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if gB&16 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k == 0 {
		goto l
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cm = int32(uint32(k) >> 3)
	cn = int32(1) << (uint(cm) % 32)
	co = k&-1048576 | 64
	V = co + int32(uint32(k)>>6)&16380 - 256
	gD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if cn&gD != 0 {
		goto l
	}
	if gC == 2 {
		goto a9
	}
	cp = 1
	cq = cm&131071 + cp
	W = co + int32(uint32(cq)>>3)&32764 - 256
	gH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	cr = cp << (uint(cq) % 32)
	if gH&cr != 0 {
		goto l
	}
	gI = 0
	gJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	gK = int32(int64(gJ) | int64(cr))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W))), uint32(gK))
ba:
	m.StepsLeft = b - 1
	Fn3548(m, l0, k)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
a4:
	fZ = 0
	f0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	f1 = int32(int64(f0) | int64(bV))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N))), uint32(f1))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = int32(uint32(h) >> 3)
	bY = int32(1) << (uint(bX) % 32)
	bZ = h&-1048576 | 64
	O = bZ + int32(uint32(h)>>6)&16380 - 256
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if bY&f3 != 0 {
		goto q
	}
	if f2 == 2 {
		goto bb
	}
	b0 = 1
	b1 = bX&131071 + b0
	P = bZ + int32(uint32(b1)>>3)&32764 - 256
	f7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	b2 = b0 << (uint(b1) % 32)
	if f7&b2 != 0 {
		goto q
	}
	f8 = 0
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	ga = int32(int64(f9) | int64(b2))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(ga))
bc:
	gb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if b3 != 0 {
		goto bd
	}
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(b4) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3530(m, l0, b4)
	a = m.M
	b = m.StepsLeft
q:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if gc&16 == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 0 {
		goto m
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	b5 = int32(uint32(i) >> 3)
	b6 = int32(1) << (uint(b5) % 32)
	b7 = i&-1048576 | 64
	Q = b7 + int32(uint32(i)>>6)&16380 - 256
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if b6&ge != 0 {
		goto m
	}
	if gd == 2 {
		goto bf
	}
	b8 = 1
	b9 = b5&131071 + b8
	R = b7 + int32(uint32(b9)>>3)&32764 - 256
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	ca = b8 << (uint(b9) % 32)
	if gi&ca != 0 {
		goto m
	}
	gj = 0
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	gl = int32(int64(gk) | int64(ca))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R))), uint32(gl))
bg:
	m.StepsLeft = b - 1
	Fn3548(m, l0, i)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
bb:
	f4 = 0
	f5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	f6 = int32(int64(f5) | int64(bY))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O))), uint32(f6))
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3530(m, l0, b3)
	a = m.M
	b = m.StepsLeft
	goto be
bf:
	gf = 0
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	gh = int32(int64(gg) | int64(b6))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q))), uint32(gh))
	goto bg
a5:
	gt = 0
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	gv = int32(int64(gu) | int64(cf))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(T))), uint32(gv))
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3530(m, l0, ck)
	a = m.M
	b = m.StepsLeft
	goto a8
a9:
	gE = 0
	gF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	gG = int32(int64(gF) | int64(cn))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V))), uint32(gG))
	goto ba
Y:
	gN = 0
	gO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cv))), base.Ui32(ct)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = int32(uint32(l) >> 3)
	cx = int32(1) << (uint(cw) % 32)
	cy = l&-1048576 | 64
	cz = cy + int32(uint32(l)>>6)&16380 - 256
	gQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cz)))))
	if cx&gQ != 0 {
		goto r
	}
	if gP == 2 {
		goto bh
	}
	cA = 1
	cB = cw&131071 + cA
	cC = cy + int32(uint32(cB)>>3)&32764 - 256
	gS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cC)))))
	cD = cA << (uint(cB) % 32)
	if gS&cD != 0 {
		goto r
	}
	gT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cC))), base.Ui32(cD)))
bi:
	gU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if cE != 0 {
		goto bj
	}
bk:
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(cF) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3538(m, l0, cF)
	a = m.M
	b = m.StepsLeft
r:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if gV&16 == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == 0 {
		goto n
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cG = int32(uint32(n) >> 3)
	cH = int32(1) << (uint(cG) % 32)
	cI = n&-1048576 | 64
	cJ = cI + int32(uint32(n)>>6)&16380 - 256
	gX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ)))))
	if cH&gX != 0 {
		goto n
	}
	if gW == 2 {
		goto bl
	}
	cK = 1
	cL = cG&131071 + cK
	cM = cI + int32(uint32(cL)>>3)&32764 - 256
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cM)))))
	cN = cK << (uint(cL) % 32)
	if gZ&cN != 0 {
		goto n
	}
	g0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cM))), base.Ui32(cN)))
bm:
	m.StepsLeft = b - 1
	Fn3549(m, l0, n)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
bh:
	gR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cz))), base.Ui32(cx)))
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn3538(m, l0, cE)
	a = m.M
	b = m.StepsLeft
	goto bk
bl:
	gY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cJ))), base.Ui32(cH)))
	goto bm
Z:
	g6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cV))), base.Ui32(cT)))
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3538(m, l0, c0)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	hd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(c5))), base.Ui32(c3)))
	goto ae
V:
	if da != 0 {
		goto c
	}
	db = l1 & -1048576
	hh = *(*int32)(unsafe.Add(a, uint32(db)))
	if hh != 0 {
		goto d
	}
	dc = int32(1) << (uint(int32(uint32(l1)>>3)) % 32)
	X = db + int32(uint32(l1)>>6)&16380 - 192
	hi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if dc&hi != 0 {
		goto d
	}
	hj = 0
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	hl = int32(int64(hk) | int64(dc))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X))), uint32(hl))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dd&16 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn3533(m, l0, l1)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
bn:
	if dd&32 == 0 {
		goto d
	}
	de = l1
bo:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = *(*int32)(unsafe.Add(a, uint32(q)))
	if df&16 == 0 {
		goto d
	}
	dg = q & -1048576
	hm = *(*int32)(unsafe.Add(a, uint32(dg)))
	if hm != 0 {
		goto d
	}
	dh = int32(1) << (uint(int32(uint32(q)>>3)) % 32)
	Y = dg + int32(uint32(q)>>6)&16380 - 192
	hn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if dh&hn != 0 {
		goto d
	}
	ho = 0
	hp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	hq = int32(int64(hp) | int64(dh))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y))), uint32(hq))
	if df&32 != 0 {
		de = q
		goto bo
	}
	goto d
W:
	if dl&32 == 0 {
		goto a
	}
	dm = l1
bp:
	v++
	if v&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if dn&16 == 0 {
		goto s
	}
	do = r & -1048576
	hu = *(*int32)(unsafe.Add(a, uint32(do)))
	if hu != 0 {
		goto s
	}
	dp = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	dq = do + int32(uint32(r)>>6)&16380 - 192
	hv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dq)))))
	if dp&hv != 0 {
		goto s
	}
	hw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dq))), base.Ui32(dp)))
	if dn&32 != 0 {
		dm = r
		goto bp
	}
s:
	if l0 != 0 {
		goto a
	}
	goto b
U:
	if dr != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3534(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
Q:
	if ds != 0 {
		goto c
	}
	Z = l1 & -1048576
	hz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if hz != 0 {
		goto a
	}
	dt = int32(1) << (uint(int32(uint32(l1)>>3)) % 32)
	aa = Z + int32(uint32(l1)>>6)&16380 - 192
	hA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	if dt&hA != 0 {
		goto a
	}
	ab = 0
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	hC = int32(int64(hB) | int64(dt))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa))), uint32(hC))
	if l1 == ab {
		t = ab
		goto u
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hD != 0 {
		t = ab
		goto u
	}
	hE = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hE
	t = l0
u:
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 3 <= uint32(hF) {
		goto bq
	}
br:
	if t != 0 {
		dy = t
		goto T
	}
	goto a
bq:
	du = 8
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+48))
	m.StepsLeft = b - 1
	m.T0[hH].(func(*base.Module, int32, int32, int32, int32))(m, s+du, l0, l1+du, 8538090)
	a = m.M
	b = m.StepsLeft
	goto br
R:
	dx = 8
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+48))
	m.StepsLeft = b - 1
	m.T0[hP].(func(*base.Module, int32, int32, int32, int32))(m, s+dx, l0, l1+dx, 8538090)
	a = m.M
	b = m.StepsLeft
	goto S
L:
	if dz != 0 {
		goto c
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dA = int32(uint32(l1) >> 3)
	dB = int32(1) << (uint(dA) % 32)
	dC = l1 & -1048576
	dD = dC | 64
	ae = dD + int32(uint32(l1)>>6)&16380 - 256
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if dB&hS != 0 {
		goto a
	}
	if hR == 2 {
		goto bs
	}
	dE = 1
	dF = dA&131071 + dE
	af = dD + int32(uint32(dF)>>3)&32764 - 256
	hW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	dG = dE << (uint(dF) % 32)
	if hW&dG != 0 {
		goto a
	}
	hX = 0
	hY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	hZ = int32(int64(hY) | int64(dG))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(af))), uint32(hZ))
bt:
	if l1 != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn5552(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
bs:
	hT = 0
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	hV = int32(int64(hU) | int64(dB))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae))), uint32(hV))
	goto bt
bw:
	h1 = *(*int32)(unsafe.Add(a, uint32(dC)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h1
	m.StepsLeft = b - 1
	Fn5552(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
bu:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h0 == 0 {
		goto bw
	}
	goto bv
M:
	h4 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dL))), base.Ui32(dI)))
	goto N
bx:
	h8 = *(*int32)(unsafe.Add(a, uint32(dJ)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h8
	m.StepsLeft = b - 1
	Fn5552(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
O:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h7 == 0 {
		goto bx
	}
	goto P
K:
	if dQ != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3536(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
H:
	if dR != 0 {
		goto c
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dS = int32(uint32(l1) >> 3)
	dT = int32(1) << (uint(dS) % 32)
	dU = l1&-1048576 | 64
	ag = dU + int32(uint32(l1)>>6)&16380 - 256
	ic = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	if dT&ic != 0 {
		goto a
	}
	if ib == 2 {
		goto by
	}
	dV = 1
	dW = dS&131071 + dV
	ah = dU + int32(uint32(dW)>>3)&32764 - 256
	ih = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	dX = dV << (uint(dW) % 32)
	if ih&dX != 0 {
		goto a
	}
	ii = 0
	ij = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	ik = int32(int64(ij) | int64(dX))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ah))), uint32(ik))
	m.StepsLeft = b - 1
	Fn3548(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
by:
	id = 0
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	ig = int32(int64(ie) | int64(dT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag))), uint32(ig))
	m.StepsLeft = b - 1
	Fn3548(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	goto b
I:
	in = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(d1))), base.Ui32(dZ)))
	goto J
}
func Fn4032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ds, d, f, dt, c, bg, bh, du, dv, bi, ah, dw, bj, dx, dy, bk int32
	var bl, ai, bm, F, bn, v, dz, dA, dB, aj, r, p, j, dC, dD, G int32
	var dE, w, ak, al, bo, dF, dG, dH, l, dI, am, x, dJ, dK, dL, dM int32
	var dN, dO, bp, H, bq, an, br, dP, y, bs, dQ, dR, dS, dT, dU, h int32
	var bt, bu, dV, dW, ao, ap, z, aq, bv, dX, dY, I, ar, bw, bx, dZ int32
	var d0, by, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, as, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, bz, bA, el, em, en, eo, ep, eq, bB int32
	var er, es, et, eu, s, bC, T, ev, ew, U, at, au, av, ex, ey, aw int32
	var t, ez, ax, ay, eA, bD, eB, eC, eD, eE, g, V, bE, eF, bF, az int32
	var J, bG, k, aA, K, L, N, i, O, q, aB, bH, bI, bJ, A, aC int32
	var aD, bK, aE, eG, bL, bM, bN, aF, bO, bP, B, eH, bQ, bR, bS, eI int32
	var bT, bU, eJ, bV, bW, eK, bX, bY, bZ, eL, b0, b1, aG, aH, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, P, ca, cb, cc, cd, aI, ce, cf, cg, W int32
	var X, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, Y, Z, cs, ct int32
	var cu, cv, aJ, cw, aK, cx, cy, eM, aa, cz, Q, aL, aM, cA, cB, cC int32
	var eN, cD, cE, cF, cG, aN, n, aO, eO, eP, eQ, eR, eS, cH, eT, eU int32
	var eV, eW, eX, eY, eZ, cI, e0, e1, e2, e3, aP, e4, e5, e6, aQ, C int32
	var cJ, u, aR, R, aS, aT, cK, cL, cM, aU, aV, aW, aX, cN, cO, cP int32
	var cQ, S, o, cR, D, E, cS, cT, cU, aY, cV, cW, cX, e7, e8, e9 int32
	var fa, cY, fb, fc, ab, fd, fe, ff, fg, fh, fi, fj, cZ, fk, fl, fm int32
	var fn, fo, ac, fp, fq, ad, aZ, a0, a1, fr, fs, a2, e, ft, a3, a4 int32
	var fu, c0, fv, c1, c2, ae, c3, a5, fw, c4, a6, a7, c5, fx, c6, c7 int32
	var a8, a9, c8, fy, fz, ba, af, fA, c9, bb, da, fB, db, dc, bc, bd int32
	var dd, fC, fD, be, de, df, fE, dg, dh, di, fF, dj, ag, dk, dl, dm int32
	var fG, fH, dn, fI, fJ, fK, fL, fM, fN, fO int32
	var do, bf, dp, fP, fQ, fR, fS, fT, dq, fU, fV, fW, fX, fY, fZ, dr int64
	ds = m.G0
	d = ds - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if du == 1 {
		goto u
	}
	bl = 0
v:
	if l3 != 0 {
		goto w
	}
	ai = bh - 1
x:
	if ai < 0 {
		goto g
	}
	bm = dt & 1
	if bm != 0 {
		goto y
	}
	F = 65535
z:
	bn = l4 + 44
	v = ai
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l4)))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	aj = dB + v*12
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	p = dz + (r + bl)
	j = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if dC == 0 {
		goto B
	}
	if base.B2i32(l2 != 4)|l5&base.B2i32(v == 0) != 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	er = base.B2i32(bB <= r)
	if er == 0 {
		goto C
	}
D:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eu = *(*int32)(unsafe.Add(a, uint32(l6)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bC == 0 {
		goto E
	}
	g = bC
F:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V < 2 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	eF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = eF
	az = bE + 8
	J = 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int64)(unsafe.Add(a, uint32(az)))
	if uint32(bF+1) < uint32(base.I32_wrap_i64(do)) {
		goto H
	}
	if J == V {
		goto h
	}
	k = J
	aA = J
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int64)(unsafe.Add(a, uint32(K+aA<<3)))
	L = base.I32_wrap_i64(int64(uint64(bf) >> 32))
	N = base.I32_wrap_i64(bf)
	i = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = i << 3
	q = i
	aB = K - 8 + O
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 0
	if q <= bH {
		A = bH
		goto L
	}
	dp = *(*int64)(unsafe.Add(a, uint32(aB)))
	if uint32(L+1) < uint32(base.I32_wrap_i64(dp)) {
		goto M
	}
	bI = 1
	bJ = q - bI
	if uint32(N) <= uint32(base.I32_wrap_i64(int64(uint64(dp)>>32))+bI) {
		q = bJ
		aB = aB - 8
		goto K
	}
	A = bJ + 1
L:
	if i == A {
		goto N
	}
	b1 = A << 3
	aG = K + b1
	aH = A + 1
	if i == aH {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O+K-4)))
	if uint32(L) < uint32(b6) {
		goto P
	}
	b7 = L
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(N) < uint32(b8) {
		goto R
	}
	b9 = b8
S:
	if k <= i {
		goto e
	}
	P = k - i
	if i <= A {
		goto T
	}
	co = 0
	if i+1 != k {
		goto U
	}
	cw = co
V:
	aK = 3
	cx = cw << (uint(aK) % 32)
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	fZ = *(*int64)(unsafe.Add(a, uint32(cy+i<<(uint(aK)%32)+cx)))
	*(*int64)(unsafe.Add(a, uint32(cx+(cy+aH<<(uint(aK)%32))))) = fZ
e:
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(eM+b1))) = base.I64_extend_i32_u(b9) | base.I64_extend_i32_u(b7)<<32
	aa = k - i + A + 1
k:
	cz = aA + 1
	if cz < V {
		k = aa
		aA = cz
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bm == 0 {
		goto W
	}
	aL = Q
	aM = Q<<3 | 4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL <= 0 {
		aN = Q >> 31 & Q
		goto Y
	}
	cA = aL - 1
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = aM - 8
	eN = *(*int32)(unsafe.Add(a, uint32(cB+aM-12)))
	if 255 < uint32(eN) {
		aL = cA
		aM = cC
		goto X
	}
	cD = cC + cB
	cE = 255
	cF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if uint32(cE) <= uint32(cF) {
		goto Z
	}
	cG = cF
aa:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cG
	aN = cA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	n = aN
ab:
	aO = et | base.B2i32(eu < p)
	switch n {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
l:
	if l3 == 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	e2 = Fn4078(m, j, s)
	a = m.M
	b = m.StepsLeft
	if e2 == 0 {
		goto i
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if e3 == 0 {
		goto m
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aP == 83 {
		goto i
	}
	if aP == 115 {
		goto ag
	}
ah:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+176))
	m.StepsLeft = b - 1
	m.T0[e6].(func(*base.Module, int32, int32, int32))(m, c, base.I32_extend8_s(aP), f)
	a = m.M
	b = m.StepsLeft
b:
	fO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p <= fO {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = p
d:
	if 0 < v {
		v = v - 1
		goto A
	}
g:
	m.G0 = d + 32
	m.StepsLeft = b
	return
u:
	dv = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = 12
	ah = dv + bh*bi
	dw = *(*int32)(unsafe.Add(a, uint32(ah-bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ah-8)))
	switch bj {
	case 0:
		goto ai
	case 1:
		bk = bj
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bl = 0 - (bk + dw)
	goto v
ai:
	dx = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	bk = dy
	goto n
w:
	ai = 0
	goto x
y:
	F = 255
	goto z
aj:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2
	dn = d + 16
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	m.StepsLeft = b - 1
	m.T0[fJ].(func(*base.Module, int32, int32, int32, int32))(m, c, E, D, dn)
	a = m.M
	b = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(c)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+80))
	m.StepsLeft = b - 1
	m.T0[fL].(func(*base.Module, int32, int32, int32, int32))(m, c, u&65535, C, f)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+28))
	m.StepsLeft = b - 1
	m.T0[fN].(func(*base.Module, int32, int32))(m, c, dn)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n << 1
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	fp = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if uint32(fp) <= 11 {
		goto ak
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a0 = (0-aZ)&7 + aZ
	a1 = a0 + 12
	fr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if base.B2i32(uint32(fr) < uint32(a1))|base.B2i32(uint32(a1) < uint32(aZ)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a1
	if a0 != 0 {
		e = a0
		goto al
	}
o:
	m.StepsLeft = b - 1
	fs = Fn2611(m, ac, 12)
	a = m.M
	b = m.StepsLeft
	a2 = fs
am:
	if a2 == 0 {
		goto an
	}
	e = a2
al:
	ft = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 < a3 {
		goto ao
	}
	c0 = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	c1 = 0
	c2 = base.B2i32(fv&1 == c1)
	if c1 < n {
		goto aq
	}
	df = c2
ar:
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dh = dg - 1
	di = 2
	fF = *(*int32)(unsafe.Add(a, uint32(fE+dh<<(uint(di)%32))))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2
	if uint32(F) < uint32(fF) {
		goto as
	}
	dj = dh
at:
	ag = d + 16
	dk = df & 1
	if dk != 0 {
		goto au
	}
	dl = f
av:
	if dk != 0 {
		goto aw
	}
	dm = ag
ax:
	m.StepsLeft = b - 1
	Fn4033(m, c, e, 0, dj, 0, F, ag, dl, dm)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+28))
	m.StepsLeft = b - 1
	m.T0[fH].(func(*base.Module, int32, int32))(m, c, ag)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	if n < 17 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if fk&1 != 0 {
		goto ay
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cZ)+92))
	m.StepsLeft = b - 1
	fo = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, c, g, f)
	a = m.M
	b = m.StepsLeft
	if fo != 0 {
		goto b
	}
	goto f
az:
	if base.B2i32(uint32(S-9) < 4294967290)|base.B2i32(4 < uint32(base.I32_popcnt(o))) != 0 {
		goto j
	}
	D = F & (o ^ -1)
	E = D & u
	cS = base.B2i32(E == u) & base.B2i32(uint32(E) <= uint32(C))
	if o != 0 {
		goto aA
	}
	cX = cS
aB:
	if cX != S {
		goto j
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if e7 == 1 {
		goto aC
	}
aD:
	cY = 0
	if bB <= r {
		ab = cY
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if fb&D != D {
		ab = cY
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	ab = base.B2i32(fc&D == E)
p:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if fd&1 == 0 {
		goto aE
	}
	if ab == 0 {
		goto aj
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+80))
	m.StepsLeft = b - 1
	m.T0[fj].(func(*base.Module, int32, int32, int32, int32))(m, c, u&65535, C, f)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613722
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l3 != 0 {
		goto aG
	}
	G = dD - 1
aH:
	if G < 0 {
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = G
	ak = bn + (G+r)*12
	al = dE + G<<1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w|v != 0 {
		goto aJ
	}
	bo = l5
aK:
	if bo != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if w+r < dF {
		goto aL
	}
aM:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	l = w + p
	dI = *(*int32)(unsafe.Add(a, uint32(l6)))
	am = dH | base.B2i32(dI < l)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	default:
	}
a:
	if 0 < w {
		w = w - 1
		ak = ak - 12
		al = al - 2
		goto aI
	}
	goto d
aG:
	G = 0
	goto aH
aJ:
	bo = 0
	goto aK
aL:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dG != 0 {
		goto a
	}
	goto aM
aR:
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+68))
	m.StepsLeft = b - 1
	m.T0[eq].(func(*base.Module, int32, int32, int32))(m, y, x, f)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	eo = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l <= eo {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = l
	goto a
aS:
	bz = 1
	bA = am & bz
	el = *(*int32)(unsafe.Add(a, uint32(br)+204))
	m.StepsLeft = b - 1
	m.T0[el].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, H, l, f, bA, bz, l)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(H)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+68))
	m.StepsLeft = b - 1
	m.T0[en].(func(*base.Module, int32, int32, int32))(m, H, an, f)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		goto a
	}
	goto c
aQ:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	bt = Fn4015(m, l0, l1, x, d+16)
	a = m.M
	b = m.StepsLeft
	if bt < 2 {
		goto a
	}
	if l3 == 0 {
		goto aT
	}
aU:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -2
	switch bt - 2 {
	case 0:
		goto aV
	case 1:
		goto q
	case 2:
		goto aW
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l3 != 0 {
		goto aR
	}
	bs = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+204))
	m.StepsLeft = b - 1
	m.T0[dR].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, y, l, f, am&bs, bs, l)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(y)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+68))
	m.StepsLeft = b - 1
	m.T0[dT].(func(*base.Module, int32, int32, int32))(m, y, x, f)
	a = m.M
	b = m.StepsLeft
	goto c
aP:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	bq = Fn4015(m, l0, l1, x, d+16)
	a = m.M
	b = m.StepsLeft
	if bq <= 0 {
		goto aX
	}
	if bq != 1 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bp&1&base.B2i32(256 <= uint32(an)) != 0 {
		goto aF
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if l3 == 0 {
		goto aS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(br)+68))
	m.StepsLeft = b - 1
	m.T0[dP].(func(*base.Module, int32, int32, int32))(m, H, an, f)
	a = m.M
	b = m.StepsLeft
	goto a
aN:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dJ&1 != 0 {
		goto aY
	}
	if uint32(x) < 256 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+188))
	m.StepsLeft = b - 1
	m.T0[dO].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	goto g
aY:
	m.StepsLeft = b - 1
	dK = Fn4015(m, l0, l1, x, d+16)
	a = m.M
	b = m.StepsLeft
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+188))
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	goto g
aX:
	if bp&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598120
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bu = 1
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+204))
	m.StepsLeft = b - 1
	m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, h, l, f, am&bu, bu, l)
	a = m.M
	b = m.StepsLeft
	goto aU
q:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = d + 8
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+32))
	m.StepsLeft = b - 1
	m.T0[ec].(func(*base.Module, int32, int32, int32))(m, h, ea, as)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+32))
	m.StepsLeft = b - 1
	m.T0[ef].(func(*base.Module, int32, int32, int32))(m, h, ed, as)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+68))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32, int32, int32))(m, h, eg, f)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+28))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32, int32))(m, h, as)
	a = m.M
	b = m.StepsLeft
	goto c
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(h)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+32))
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32, int32, int32))(m, h, d7, d+8)
	a = m.M
	b = m.StepsLeft
	goto q
aV:
	if dU&1 != 0 {
		goto aZ
	}
	ao = 65535
a0:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = ap ^ z
	if aq&(aq-1)&65535 == 0 {
		goto a1
	}
	I = ap - z
	ar = 65535
	bw = I & ar
	if base.B2i32(uint32(z&ar) < uint32(bw))|I&(I-1)&ar == 0 {
		goto a2
	}
	by = d + 8
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+32))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32, int32, int32))(m, h, z, by)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+68))
	m.StepsLeft = b - 1
	m.T0[d4].(func(*base.Module, int32, int32, int32))(m, h, ap, f)
	a = m.M
	b = m.StepsLeft
	d5 = *(*int32)(unsafe.Add(a, uint32(h)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+28))
	m.StepsLeft = b - 1
	m.T0[d6].(func(*base.Module, int32, int32))(m, h, by)
	a = m.M
	b = m.StepsLeft
	goto c
aZ:
	ao = 255
	goto a0
a1:
	bv = 65535
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	m.StepsLeft = b - 1
	m.T0[dY].(func(*base.Module, int32, int32, int32, int32))(m, h, z&bv, (aq^ao)&bv, f)
	a = m.M
	b = m.StepsLeft
	goto c
a2:
	bx = 65535
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+76))
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32, int32, int32, int32, int32))(m, h, (z-I)&bx, bw, (I^ao)&bx, f)
	a = m.M
	b = m.StepsLeft
	goto c
C:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bn+r*12))))
	if es != 0 {
		goto d
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	ev = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if uint32(ev) <= 11 {
		goto a3
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(U)+4))
	au = (0-at)&7 + at
	av = au + 12
	ex = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if base.B2i32(uint32(ex) < uint32(av))|base.B2i32(uint32(av) < uint32(at)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = av
	if au != 0 {
		t = au
		goto a4
	}
r:
	m.StepsLeft = b - 1
	ey = Fn2611(m, T, 12)
	a = m.M
	b = m.StepsLeft
	aw = ey
a5:
	if aw == 0 {
		goto a6
	}
	t = aw
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay < ax {
		goto a7
	}
	bD = 0
a8:
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if eB == 0 {
		goto m
	}
	eC = int32(*(*int8)(unsafe.Add(a, uint32(j)+8)))
	eD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn4079(m, eC, t, 0, eD)
	a = m.M
	b = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = eE
	goto F
a6:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	ew = Fn2612(m, T, 12)
	a = m.M
	b = m.StepsLeft
	aw = ew
	goto a5
a7:
	m.StepsLeft = b - 1
	eA = Fn4037(m, ez, ax)
	a = m.M
	b = m.StepsLeft
	bD = eA
	goto a8
H:
	bG = J + 1
	if V != bG {
		bF = base.I32_wrap_i64(int64(uint64(do) >> 32))
		az = az + 8
		J = bG
		goto G
	}
	goto h
M:
	i = q - 1
	goto J
N:
	if i < k {
		goto a9
	}
	b0 = K
ba:
	*(*int64)(unsafe.Add(a, uint32(b0+i<<3))) = bf
	aa = k + 1
	goto k
a9:
	aC = k - i
	aD = aC & 3
	if aD != 0 {
		goto bb
	}
	aF = aC
bc:
	if uint32(i-k) <= 4294967292 {
		goto bd
	}
be:
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	b0 = eL
	goto ba
bb:
	bK = aD
	aE = k << 3
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = eG + aE
	bM = 8
	fP = *(*int64)(unsafe.Add(a, uint32(bL-bM)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = fP
	bN = bK - 1
	if bN != 0 {
		bK = bN
		aE = aE - bM
		goto bf
	}
	aF = aC - aD
	goto bc
bd:
	bO = 3
	bP = aF + 4
	B = aF<<(uint(bO)%32) + i<<(uint(bO)%32) - 32
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = eH + B
	bR = 32
	bS = 24
	fQ = *(*int64)(unsafe.Add(a, uint32(bQ+bS)))
	*(*int64)(unsafe.Add(a, uint32(bQ+bR))) = fQ
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = eI + B
	bU = 16
	fR = *(*int64)(unsafe.Add(a, uint32(bT+bU)))
	*(*int64)(unsafe.Add(a, uint32(bT+bS))) = fR
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = eJ + B
	bW = 8
	fS = *(*int64)(unsafe.Add(a, uint32(bV+bW)))
	*(*int64)(unsafe.Add(a, uint32(bV+bU))) = fS
	eK = *(*int32)(unsafe.Add(a, uint32(g)))
	bX = eK + B
	fT = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(bX+bW))) = fT
	bY = 4
	bZ = bP - bY
	if bY < bZ {
		bP = bZ
		B = B - bR
		goto bg
	}
	goto be
O:
	dq = *(*int64)(unsafe.Add(a, uint32(aG)))
	b2 = base.I32_wrap_i64(int64(uint64(dq) >> 32))
	if uint32(b2) < uint32(L) {
		goto bh
	}
	b3 = b2
bi:
	b4 = base.I32_wrap_i64(dq)
	if uint32(N) < uint32(b4) {
		goto bj
	}
	b5 = b4
bk:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(b3)<<32 | base.I64_extend_i32_u(b5)
	aa = k
	goto k
bh:
	b3 = L
	goto bi
bj:
	b5 = N
	goto bk
P:
	b7 = b6
	goto Q
R:
	b9 = N
	goto S
T:
	if P&1 != 0 {
		goto bl
	}
	aI = P
bm:
	if k == i+1 {
		goto e
	}
	ce = aI << 3
	cf = 0
	if cf < q {
		goto bn
	}
	cg = cf
bo:
	W = ce + cg<<3
	X = ce + O - 8
	ch = aI + 2
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	fV = *(*int64)(unsafe.Add(a, uint32(X+ci)))
	*(*int64)(unsafe.Add(a, uint32(ci+W))) = fV
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	ck = 8
	fW = *(*int64)(unsafe.Add(a, uint32(X+cj-ck)))
	*(*int64)(unsafe.Add(a, uint32(cj+W-ck))) = fW
	cl = 16
	cm = 2
	cn = ch - cm
	if cm < cn {
		W = W - cl
		X = X - cl
		ch = cn
		goto bp
	}
	goto e
bl:
	ca = P - 1
	cb = 3
	cc = ca << (uint(cb) % 32)
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	fU = *(*int64)(unsafe.Add(a, uint32(cd+O+cc)))
	*(*int64)(unsafe.Add(a, uint32(cc+(cd+aH<<(uint(cb)%32))))) = fU
	aI = ca
	goto bm
bn:
	cg = q
	goto bo
U:
	cp = 0
	if cp < q {
		goto bq
	}
	cq = cp
br:
	cr = co
	Y = cq<<3 + 16
	Z = O
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = 8
	fX = *(*int64)(unsafe.Add(a, uint32(cs+Z)))
	*(*int64)(unsafe.Add(a, uint32(cs+Y-ct))) = fX
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	fY = *(*int64)(unsafe.Add(a, uint32(cu+Z+ct)))
	*(*int64)(unsafe.Add(a, uint32(cu+Y))) = fY
	cv = 16
	aJ = cr + 2
	if P&-2 != aJ {
		cr = aJ
		Y = Y + cv
		Z = Z + cv
		goto bs
	}
	if P&1 == 0 {
		goto e
	}
	cw = aJ
	goto V
bq:
	cq = q
	goto br
W:
	n = Q
	goto ab
Z:
	cG = cE
	goto aa
ad:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	eT = *(*int32)(unsafe.Add(a, uint32(cH)))
	if eT != 0 {
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if uint32(eU) < uint32(F) {
		goto l
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if eV&1 != 0 {
		goto bt
	}
	if aO&1 == 0 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+172))
	m.StepsLeft = b - 1
	m.T0[eZ].(func(*base.Module, int32, int32, int32))(m, c, p, f)
	a = m.M
	b = m.StepsLeft
	goto b
ac:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if eO&1 == 0 {
		goto bu
	}
bv:
	if aO&1 == 0 {
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+172))
	m.StepsLeft = b - 1
	m.T0[eS].(func(*base.Module, int32, int32, int32))(m, c, p, f)
	a = m.M
	b = m.StepsLeft
	goto b
bu:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+188))
	m.StepsLeft = b - 1
	m.T0[eQ].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	goto bv
bt:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+188))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	goto b
ae:
	cI = 1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+204))
	m.StepsLeft = b - 1
	m.T0[e1].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, p, f, aO&cI, cI, p)
	a = m.M
	b = m.StepsLeft
	goto af
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(aQ+n<<3-4)))
	if 65535 < uint32(C) {
		goto j
	}
	if n <= 0 {
		goto f
	}
	cJ = l4 + 36 + r*12
	u = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 0
	R = aR
	aS = aR
	aT = aR
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int64)(unsafe.Add(a, uint32(aQ+aT<<3)))
	cK = base.I32_wrap_i64(dr)
	cL = base.I32_wrap_i64(int64(uint64(dr) >> 32))
	if uint32(cL) < uint32(cK) {
		S = R
		o = aS
		goto s
	}
	cM = 8
	if R <= cM {
		goto bx
	}
	aU = R
by:
	aV = R
	aW = aS
	aX = cK
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == aU {
		goto bA
	}
	cN = 1
	cO = aV + cN
	cP = aX ^ u | aW
	cQ = aX + cN
	if uint32(cQ) <= uint32(cL) {
		aV = cO
		aW = cP
		aX = cQ
		goto bz
	}
	S = cO
	o = cP
s:
	cR = aT + 1
	if n != cR {
		R = S
		aS = o
		aT = cR
		goto bw
	}
	goto az
ag:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e4 != 1 {
		goto i
	}
	goto ah
bx:
	aU = cM
	goto by
bA:
	S = aU + 1
	o = aW
	goto s
aA:
	cT = cS
	cU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = (cU - o) & o
	cV = aY | E
	cW = cT + base.B2i32(uint32(u) <= uint32(cV))&base.B2i32(uint32(cV) <= uint32(C))
	if o != aY {
		cT = cW
		cU = aY
		goto bB
	}
	cX = cW
	goto aB
aC:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	m.StepsLeft = b - 1
	fa = Fn3887(m, e9, 8434879, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, fa)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	if ab == 0 {
		goto bC
	}
bD:
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+84))
	m.StepsLeft = b - 1
	m.T0[fh].(func(*base.Module, int32, int32, int32, int32))(m, c, u&65535, C, f)
	a = m.M
	b = m.StepsLeft
	goto b
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	m.StepsLeft = b - 1
	m.T0[ff].(func(*base.Module, int32, int32, int32, int32))(m, c, E, D, f)
	a = m.M
	b = m.StepsLeft
	goto bD
ay:
	fl = *(*int32)(unsafe.Add(a, uint32(cZ)+88))
	m.StepsLeft = b - 1
	fm = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, c, g, f)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		goto f
	}
	goto b
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	fq = Fn2612(m, ac, 12)
	a = m.M
	b = m.StepsLeft
	a2 = fq
	goto am
ao:
	m.StepsLeft = b - 1
	fu = Fn3989(m, ft, a3)
	a = m.M
	b = m.StepsLeft
	c0 = fu
	goto ap
aq:
	ae = c2
	c3 = n
	a5 = 4
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	c4 = fw + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c4-4)))
	if a6 == 0 {
		goto bF
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a7 < c5 {
		goto bG
	}
	c6 = 1
	c7 = c5<<(uint(c6)%32) | c6
	m.StepsLeft = b - 1
	a8 = Fn11164(m, s, c7, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < a9 {
		goto bH
	}
	ba = a9
bI:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba + 1
	*(*int32)(unsafe.Add(a, uint32(a8+ba<<2))) = a6
	af = ae
t:
	fA = *(*int32)(unsafe.Add(a, uint32(c4)))
	c9 = fA + 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bb < da {
		goto bJ
	}
	db = 1
	dc = da<<(uint(db)%32) | db
	m.StepsLeft = b - 1
	bc = Fn11164(m, s, dc, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < bd {
		goto bK
	}
	be = bd
bL:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = be + 1
	*(*int32)(unsafe.Add(a, uint32(bc+be<<2))) = c9
bM:
	de = c3 - 1
	if de != 0 {
		ae = af
		c3 = de
		a5 = a5 + 8
		goto bE
	}
	df = af
	goto ar
bF:
	af = ae ^ 1
	goto t
bG:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7 + 1
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(fx+a7<<2))) = a6
	af = ae
	goto t
bH:
	c8 = a9 << 2
	if c8 != 0 {
		goto bN
	}
bO:
	fz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = fz
	goto bI
bN:
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, a8, fy, c8)
	goto bO
bJ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bb + 1
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(fB+bb<<2))) = c9
	goto bM
bK:
	dd = bd << 2
	if dd != 0 {
		goto bP
	}
bQ:
	fD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = fD
	goto bL
bP:
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, bc, fC, dd)
	goto bQ
as:
	dj = dg - di
	goto at
au:
	dl = ag
	goto av
aw:
	dm = f
	goto ax
}
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, ag, a7, cM, a8, a9, ah, ba, cN, cO, bb, bc, cP, cQ, ai int32
	var L, cR, cS, bd, aj, ak, cT, cU, N, l, g, cV, be, cW, cX, bf int32
	var C, cY, cZ, c0, c1, al, s, c2, c, bg, bh, O, c3, x, o, u int32
	var i, P, bi, c4, c5, c6, bj, c7, bk, bl, c8, bm, am, c9, bn, v int32
	var bo, da, db, an, bp, bq, dc, dd, D, E, de, d, Q, df, p, f int32
	var dg, br, dh, bs, n, di, dj, bt, bu, j, bv, y, dk, dl, bw, dm int32
	var dn, do, dp, t, bx, R, dq, dr, by, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, F, bz, bA, bB, ao, dB, bC, dC, G, ap, dD, H, bD, bE int32
	var bF, aq, bG, dE, dF, bH, bI, dG, ar, bJ, S, bK, bL, as, at, bM int32
	var bN, dH, bO, bP, bQ, bR, bS, au, bT, av, aw, bU, bV, bW, bX, dI int32
	var bY, bZ, b0, ax, b1, I, J, ay, b2, dJ, dK, az, b3, dL, dM, dN int32
	var aA, aB, b4, dO, aC, dP, aD, b5, aE, dQ, aF, b6, b7, dR, dS, dT int32
	var dU, dV, dW, dX, dY, aG, dZ, h, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var b8, b9, ca, cb, cc, cd, ce, q, r, T, aH, d8, cf, d9, ea, eb int32
	var ec, aI, U, ed, aJ, ee, cg, ef, V, W, eg, eh, ei, ej, ek, ch int32
	var aK, el, em, X, en, eo, ci, ep, eq, er, es, et, cj, eu, ck, aL int32
	var aM, cl, ev, ew, cm, cn, Y, Z, aN, ex, co, ey, ez, eA, aO, aP int32
	var eB, eC, eD, aQ, aR, aS, z, eE, eF, eG, aa, eH, eI, eJ, cp, cq int32
	var eK, cr, cs, eL, eM, A, aT, aU, eN, eO, ct, aV, aW, eP, eQ, ab int32
	var eR, cu, eS, eT, eU, cv, ac, aX, eV, aY, eW, eX, eY, B, aZ, a0 int32
	var eZ, e0, cw, a1, a2, e1, e2, ad, e3, cx, e4, e5, e6, cy, ae, a3 int32
	var e7, a4, e8, e9, fa, fb, cz, cA, fc, fd, K, fe, ff, w, fg, fh int32
	var fi, fj, fk, fl, cB, cC, fm, fn, cD, fo, fp, af, fq, fr, fs, ft int32
	var fu, fv int32
	var fw, a5, cE, fx, a6, cF, cG, fy, cH, cI, cJ, cK, cL int64
	k = m.G0
	e = k + -64
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ag == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+1))
	cM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(cM) <= uint32(a7) {
		goto q
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a9 = ag + 8
	if a9 != 0 {
		goto W
	}
	ah = 4
X:
	if ah != 0 {
		goto Y
	}
	ba = 4
Z:
	cN = *(*int32)(unsafe.Add(a, uint32(a7<<2+ba)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l0 + 24
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + -12
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cO
	bb = cN & -8
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = -1
	bc = 48
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + bc
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bb
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k + -28
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cP
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k + -48
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cQ
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fw | -498216206336
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(ai)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if cR&bc != 0 {
		N = L
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if cS != 25500332 {
		N = L
		goto l
	}
	bd = ai + 8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if cT&48 != 0 {
		N = ak
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if cU == 25500332 {
		bd = aj + 8
		goto aa
	}
	N = ak
l:
	l = k + -40
	g = k + -20
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	be = *(*int32)(unsafe.Add(a, uint32(cV)))
	if be != 25511672 {
		goto ab
	}
ac:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -60
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cX
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	cY = *(*int32)(unsafe.Add(a, uint32(C)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+4)))
	if cZ&48 != 0 {
		al = C
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if c0 != 25500332 {
		al = C
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	al = c1
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al
	s = k + -16
	c2 = m.G0
	c = c2 - 48
	m.G0 = c
	bg = *(*int32)(unsafe.Add(a, uint32(k+-52)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg
	bh = 12
	O = l0 + bh
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c3
	x = c + bh
	o = bg
	u = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i&1 != 0 {
		goto ae
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(c8)))
	if base.B2i32(uint32(bm) < 25493792)|base.B2i32(25494656 <= uint32(bm)) != 0 {
		d = i
		Q = bl
		goto s
	}
	if i&6 != 0 {
		D = o
		E = i
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if am == 0 {
		D = o
		E = i
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if bn&64 != 0 {
		goto af
	}
	v = c9
ag:
	bo = bn & 1024
	if bo != 0 {
		goto ah
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	an = db
ai:
	if uint32((an-48)&65535) < 10 {
		goto t
	}
	bp = an & 65535
	switch bp - 73 {
	case 0, 5:
		goto t
	case 1, 2, 3, 4:
		D = o
		E = i
		goto f
	default:
	}
	if bp != 45 {
		D = o
		E = i
		goto f
	}
t:
	if bo != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v + am<<1
	m.StepsLeft = b - 1
	Fn6193(m, c+16, c+32)
	a = m.M
	b = m.StepsLeft
ak:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dc != 0 {
		goto al
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	D = bq
	E = dd
f:
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	d = E
	Q = de
s:
	df = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = df & 15
	if p == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dg&64 == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if br == 0 {
		goto am
	}
	n = br
an:
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if d != di {
		goto ao
	}
	bt = n
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu != 0 {
		aA = bu
		goto v
	}
d:
	aI = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(U)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cg = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if cg == aI {
		aQ = aI
		aR = aJ
		aS = u
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if ef == 0 {
		aQ = aI
		aR = aJ
		aS = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	if V != 0 {
		goto aq
	}
ar:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	el = *(*int32)(unsafe.Add(a, uint32(U)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	X = *(*int32)(unsafe.Add(a, uint32(em)+4))
	en = *(*int32)(unsafe.Add(a, uint32(X)+792))
	*(*int32)(unsafe.Add(a, uint32(X)+792)) = en + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = X
	eo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eo
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ci)
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+8))
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	m.StepsLeft = b - 1
	cj = m.T0[et].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, x, g, c+32)
	a = m.M
	b = m.StepsLeft
	if cj == ci {
		goto x
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if eu&1 == 0 {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL&1 == 0 {
		goto y
	}
	aM = int32(uint32(aL) >> 1)
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(cl-12)))
	if uint32(ev) <= uint32(aM) {
		goto y
	}
	cI = *(*int64)(unsafe.Add(a, uint32(cl+aM<<3)))
	cJ = cI & -4294967296
	if base.B2i32(base.I32_wrap_i64(cI) != 1)&base.B2i32(cJ == -506806140928) != 0 {
		goto as
	}
	if cJ != -506806140928 {
		Y = aM
		Z = 3
		goto z
	}
y:
	m.StepsLeft = b - 1
	Fn6985(m, c+40, ck, l0, aL)
	a = m.M
	b = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if cm != 0 {
		goto at
	}
	cn = u
au:
	Y = cn
	Z = base.B2i32(cm != 0)
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aK
	if aK != 0 {
		goto av
	}
	co = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = co
	if aN != 0 {
		goto ax
	}
ay:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ez)+1152)) = eA
	if cj == 0 {
		goto az
	}
	if Z != 0 {
		cr = Y
		cs = Z
		goto A
	}
	aO = Y
	aP = 0
B:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aQ = aP
	aR = eD
	aS = aO
w:
	if aQ != 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if z == 0 {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	if eF&16 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eG
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	aa = c + 24
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	cp = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	if cp != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	eK = Fn7006(m, l0, aa, g, c+40)
	a = m.M
	b = m.StepsLeft
	if eK != 0 {
		goto C
	}
	K = 0
g:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	w = K
e:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	m.G0 = c + 48
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	if w == 0 {
		af = bf
		goto n
	}
D:
	cD = 0
	fo = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if base.B2i32(base.B2i32(a8 == 202)|base.B2i32(a8 == 204) == cD)|base.B2i32(fo == cD) != 0 {
		af = 1
		goto n
	}
	m.StepsLeft = b - 1
	fp = Fn1070(m, k+-16, l0, l3, g)
	a = m.M
	b = m.StepsLeft
	af = fp
n:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	m.G0 = e - -64
	m.StepsLeft = b
	return af
q:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ah = a9
	goto X
Y:
	ba = ah
	goto Z
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(L)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cB = *(*int32)(unsafe.Add(a, uint32(fl)+20))
	if cB == 0 {
		goto E
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if cC == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	fm = m.T0[cC].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, g, l4, l, k+-16)
	a = m.M
	b = m.StepsLeft
	if fm != 0 {
		goto D
	}
F:
	af = 0
	goto n
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cW&131072 == 0 {
		goto aD
	}
	goto ac
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	o = z
	u = aS
	goto ad
C:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if eX == 0 {
		goto aE
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cz = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	if cz == 0 {
		goto G
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	if cA == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	fc = m.T0[cA].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, aa, g, l4, l, s)
	a = m.M
	b = m.StepsLeft
	K = fc
	goto g
aF:
	m.StepsLeft = b - 1
	eW = m.T0[cq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aa, g, c+40)
	a = m.M
	b = m.StepsLeft
	if eW != 0 {
		goto C
	}
	K = 0
	goto g
m:
	eM = m.G0
	A = eM - 16
	m.G0 = A
	cK = *(*int64)(unsafe.Add(a, uint32(l)))
	if cK&-4294967296 != -498216206336 {
		goto h
	}
	aT = base.I32_wrap_i64(cK)
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if eN&48 != 0 {
		ab = aU
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if eO != 25500332 {
		ab = aU
		goto o
	}
	ct = aT + 8
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if eP&48 != 0 {
		ab = aW
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if eQ == 25500332 {
		ct = aV + 8
		goto aG
	}
	ab = aW
o:
	eR = *(*int32)(unsafe.Add(a, uint32(ab)))
	cu = *(*int32)(unsafe.Add(a, uint32(eR)))
	if cu != 25511672 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	eT = Fn6750(m, l0, A+12, 1)
	a = m.M
	b = m.StepsLeft
	if eT == 0 {
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	switch cv - 79 {
	case 0, 2:
		goto H
	case 1:
		goto h
	default:
	}
	switch cv - 202 {
	case 0, 2:
		goto H
	default:
	}
h:
	m.StepsLeft = b - 1
	eV = Fn7015(m, l0, g, l4, l, s)
	a = m.M
	b = m.StepsLeft
	aY = eV
I:
	m.G0 = A + 16
	w = aY
	goto e
A:
	m.StepsLeft = b - 1
	eL = Fn7014(m, l0, g, l4, l, x, cr, cs, s)
	a = m.M
	b = m.StepsLeft
	w = eL
	goto e
J:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d8&8 != 0 {
		goto aJ
	}
	eb = *(*int32)(unsafe.Add(a, uint32(T+aH<<2)+44))
	m.StepsLeft = b - 1
	ec = Fn7014(m, l0, g, l4, l, x, eb, 1, s)
	a = m.M
	b = m.StepsLeft
	w = ec
	goto e
a:
	T = q
	aH = r
	goto J
K:
	q = ce
	r = 1
	goto a
L:
	q = cd
	r = 2
	goto a
M:
	q = cc
	r = 3
	goto a
N:
	q = cb
	r = 4
	goto a
O:
	q = ca
	r = 5
	goto a
P:
	q = b9
	r = 6
	goto a
aK:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	cr = base.I32_wrap_i64(a6)
	cs = 4
	goto A
u:
	b7 = 0
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dR == d {
		q = f
		r = b7
		goto a
	}
	if p == 1 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dS == d {
		ce = f
		goto K
	}
	if uint32(p) < 3 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dT == d {
		cd = f
		goto L
	}
	if p == 3 {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dU == d {
		cc = f
		goto M
	}
	if uint32(p) < 5 {
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if dV == d {
		cb = f
		goto N
	}
	if p == 5 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if dW == d {
		ca = f
		goto O
	}
	if uint32(p) < 7 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if dX == d {
		b9 = f
		goto P
	}
	if p == 7 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if dY == d {
		b8 = f
		goto aM
	}
b:
	aG = f
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dZ&16 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d0 == d {
		q = h
		r = b7
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d1 == d {
		ce = h
		goto K
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d2 == d {
		cd = h
		goto L
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d3 == d {
		cc = h
		goto M
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if d4 == d {
		cb = h
		goto N
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if d5 == d {
		ca = h
		goto O
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if d6 == d {
		b9 = h
		goto P
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if d7 != d {
		aG = h
		goto aN
	}
	b8 = h
aM:
	q = b8
	r = 7
	goto a
Q:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= dO {
		goto aO
	}
aP:
	goto u
v:
	aB = aA & -8
	if aB == 0 {
		goto d
	}
	b4 = aA & 7
	if base.B2i32(f == aB)&base.B2i32(uint32(p) <= uint32(b4)) != 0 {
		goto d
	}
	T = aB
	aH = b4
	goto J
aQ:
	ap = c + 16
	dD = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if dD == 0 {
		goto aR
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	bE = 32 - bD
	if H != 0 {
		goto aS
	}
	bF = 0
aT:
	aq = H + bF<<2
	bG = d & 7
	if bG != 0 {
		goto aU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = 192
	if dF&bH == bH {
		goto aV
	}
	bI = 20
aW:
	dG = *(*int32)(unsafe.Add(a, uint32(d+bI)))
	ar = dG
R:
	bJ = ar * -1640531527
	if uint32(bJ) <= 1 {
		goto aX
	}
	S = bJ & -2
aY:
	bK = int32(uint32(S) >> (uint(bD) % 32))
	bL = bK << 2
	as = aq + bL
	at = bL + H
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	if bM == 0 {
		I = as
		J = at
		goto i
	}
	if S == bM&-2 {
		goto aZ
	}
a0:
	bO = -1
	bP = int32(int64(bO<<(uint(bE)%32)) ^ int64(bO))
	bQ = bP & (bK + 1)
	bR = bQ << 2
	bS = aq + bR
	au = bR + H
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	if bT == 0 {
		I = bS
		J = au
		goto i
	}
	av = 2
	aw = bS
	bU = bT
	bV = au
	bW = bQ
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == bU&-2 {
		goto a2
	}
a3:
	bY = (av + bW) & bP
	bZ = bY << 2
	b0 = aq + bZ
	ax = bZ + H
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b1 != 0 {
		av = av + 1
		aw = b0
		bU = b1
		bV = ax
		bW = bY
		goto a1
	}
	I = b0
	J = ax
i:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ap))) = I
a4:
	fy = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fy
	cH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	ay = 0
	b2 = base.I32_wrap_i64(cH)
	if b2 == ay {
		az = ay
		goto S
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(cH)>>32)))))
	if uint32(dJ) < 2 {
		az = ay
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b2)))
	az = dK
S:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = az
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b3 == 0 {
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if uint32(dM) < 2 {
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b3)))
	aA = dN
	goto v
T:
	bv = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if bv != 0 {
		G = bv
		goto j
	}
	y = 0
	dk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk-16))))
	if dl&8 != 0 {
		t = y
		goto c
	}
	cF = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if cF&-4294967296 == -515396075520 {
		t = y
		goto c
	}
	bw = base.I32_wrap_i64(cF)
	if bw == 0 {
		t = y
		goto c
	}
	cG = *(*int64)(unsafe.Add(a, uint32(bw+40)))
	if base.B2i32(cG&8 == 0) == 0 {
		goto a5
	}
	if cG&16 == 0 {
		t = y
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dm != 0 {
		t = y
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if dn != 0 {
		t = y
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if do != 0 {
		t = 1
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	t = base.B2i32(dp != 0)
c:
	bx = t
a6:
	if bx != 0 {
		aO = u
		aP = 1
		goto B
	}
	R = 0
	dq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq-16))))
	if dr&8 == R {
		G = R
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ds = *(*int32)(unsafe.Add(a, uint32(by)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du != 25489056 {
		G = R
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if dv == 0 {
		G = R
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(by+16)))
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dw)+8))))
	dy = *(*int32)(unsafe.Add(a, uint32(j+32)))
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	F = *(*int32)(unsafe.Add(a, uint32(dA)))
	if base.B2i32(uint32(F) < 25493792)|base.B2i32(25494656 <= uint32(F)) != 0 {
		goto a7
	}
	bz = 25494368
	if uint32(F) < uint32(bz) {
		goto a8
	}
	bA = bz
a9:
	if uint32(F) < 25494080 {
		goto ba
	}
	bB = bA
bb:
	ao = base.I32_div_s(F-bB, int32(24))
	if base.B2i32(14 < uint32(ao))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ao)%32))&1 == 0) != 0 {
		goto bc
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[34])))
	bC = dB
bd:
	dC = base.I32_div_u_s(dx-dy, bC)
	G = dC
j:
	if uint64(a6) < uint64(base.I64_extend_i32_u(G)) {
		goto aL
	}
	aO = u
	aP = 1
	goto B
al:
	fx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	j = bq
	a6 = fx
	goto T
ae:
	P = int32(uint32(i) >> 1)
	bi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bi-12)))
	if uint32(c4) <= uint32(P) {
		goto be
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(bi+P<<3)))
	c5 = base.B2i32(a5&-4294967296 == -506806140928)
	if c5&base.B2i32(base.I32_wrap_i64(a5) != 1) != 0 {
		goto aK
	}
	if a5&-4294967296 != -506806140928 {
		m.StepsLeft = b - 1
		c6 = Fn7014(m, l0, g, l4, l, x, P, 3, s)
		a = m.M
		b = m.StepsLeft
		w = c6
		goto e
	}
be:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(c7)))
	if base.B2i32(uint32(bk) < 25493792)|base.B2i32(25494656 <= uint32(bk)) != 0 {
		d = i
		Q = bj
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	cE = base.I64_extend_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cE
	j = o
	a6 = cE
	goto T
af:
	v = i + 8
	goto ag
ah:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	an = da
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v + am
	m.StepsLeft = b - 1
	Fn6195(m, c+16, c+40)
	a = m.M
	b = m.StepsLeft
	goto ak
am:
	m.StepsLeft = b - 1
	dh = Fn5470(m, f, l0)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto Q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bs == 0 {
		goto Q
	}
	n = bs
	goto an
ao:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dj != d {
		goto aQ
	}
	bt = n + 8
	goto ap
a5:
	bx = 1
	goto a6
bc:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	bC = 1
	goto bd
a8:
	bA = 25494080
	goto a9
ba:
	bB = 25493792
	goto bb
aR:
	*(*int64)(unsafe.Add(a, uint32(ap))) = 0
	goto a4
aS:
	bF = int32(1) << (uint(bE) % 32)
	goto aT
aU:
	if bG != 4 {
		ar = d * -1640531527
		goto R
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	ar = dE
	goto R
aV:
	bI = 28
	goto aW
aX:
	S = -2
	goto aY
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	dH = *(*int32)(unsafe.Add(a, uint32(bN&-8+bN&7<<2)+4))
	if dH == d {
		I = as
		J = at
		goto i
	}
	goto a0
a2:
	bX = *(*int32)(unsafe.Add(a, uint32(aw)))
	dI = *(*int32)(unsafe.Add(a, uint32(bX&-8+bX&7<<2)+4))
	if dI == d {
		I = aw
		J = bV
		goto i
	}
	goto a3
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aC = l0 + 1104
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aC == dP {
		goto bf
	}
bg:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aE = l0 + 1128
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aE == dQ {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aP
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aD + 3936
	b5 = *(*int32)(unsafe.Add(a, uint32(aD)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = b5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+3940)) = aC
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aF + 3816
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = b6
	*(*int32)(unsafe.Add(a, uint32(b6))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+3820)) = aE
	goto bi
aJ:
	cf = 1
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(T+aH<<(uint(cf)%32))+36)))
	m.StepsLeft = b - 1
	ea = Fn7014(m, l0, g, l4, l, x, d9, cf, s)
	a = m.M
	b = m.StepsLeft
	w = ea
	goto e
x:
	Y = u
	Z = 0
	goto z
as:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = V
	goto m
aq:
	W = V
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if U == eh {
		goto bl
	}
bm:
	ch = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if ch != 0 {
		W = ch
		goto bk
	}
	goto ar
bl:
	ei = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if ej == ek {
		goto bj
	}
	goto bm
at:
	cn = ew
	goto au
av:
	ex = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	co = ex
	goto aw
ax:
	ey = *(*int32)(unsafe.Add(a, uint32(aN)+792))
	*(*int32)(unsafe.Add(a, uint32(aN)+792)) = ey - 1
	goto ay
az:
	w = 0
	goto e
aB:
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if cq != 0 {
		goto aF
	}
	goto aC
aH:
	eS = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if eS&131072 == 0 {
		goto h
	}
	goto aI
H:
	ac = 0
	m.StepsLeft = b - 1
	aX = Fn5995(m, l0, g, ac)
	a = m.M
	b = m.StepsLeft
	if aX == ac {
		aY = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	m.StepsLeft = b - 1
	Fn1071(m, l0, 38, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = ac
	goto I
aE:
	eY = m.G0
	B = eY - 16
	m.G0 = B
	cL = *(*int64)(unsafe.Add(a, uint32(l)))
	if cL&-4294967296 != -498216206336 {
		goto k
	}
	aZ = base.I32_wrap_i64(cL)
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	if eZ&48 != 0 {
		ad = a0
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if e0 != 25500332 {
		ad = a0
		goto p
	}
	cw = aZ + 8
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(cw+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	if e1&48 != 0 {
		ad = a2
		goto p
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if e2 == 25500332 {
		cw = a1 + 8
		goto bn
	}
	ad = a2
p:
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	cx = *(*int32)(unsafe.Add(a, uint32(e3)))
	if cx != 25511672 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	e5 = Fn6750(m, l0, B+12, 1)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	switch cy - 79 {
	case 0, 2:
		goto U
	case 1:
		goto k
	default:
	}
	switch cy - 202 {
	case 0, 2:
		goto U
	default:
	}
k:
	m.StepsLeft = b - 1
	e7 = Fn7015(m, l0, g, l4, l, s)
	a = m.M
	b = m.StepsLeft
	a4 = e7
V:
	m.G0 = B + 16
	K = a4
	goto g
bo:
	e4 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if e4&131072 == 0 {
		goto k
	}
	goto bp
U:
	ae = 0
	m.StepsLeft = b - 1
	a3 = Fn5995(m, l0, g, ae)
	a = m.M
	b = m.StepsLeft
	if a3 == ae {
		a4 = ae
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	m.StepsLeft = b - 1
	Fn1071(m, l0, 38, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = ae
	goto V
G:
	m.StepsLeft = b - 1
	fd = Fn7013(m, l0, aa, g, l4, l, s)
	a = m.M
	b = m.StepsLeft
	K = fd
	goto g
E:
	m.StepsLeft = b - 1
	fn = Fn7013(m, l0, l3, g, l4, l, k+-16)
	a = m.M
	b = m.StepsLeft
	if fn != 0 {
		goto D
	}
	goto F
	goto F
}
func Fn5985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, dm, d, aV, N, U, aW, aX, am, aY, aZ, a0, a1, a2, dn, a3 int32
	var a4, do, a5, dp, j, dq, c, an, a6, a7, V, W, k, X, Y, ao int32
	var y, l, a8, a9, v, ba, bb, bc, Z, bd, be, bf, bg, bh, bi, bj int32
	var ap, aa, bk, dr, ds, dt, bl, bm, bn, aq, bo, bp, ar, bq, br, bs int32
	var as, at, du, bt, bu, bv, au, bw, bx, by, bz, bA, dv, bB, E, bC int32
	var dw, ab, dx, dy, av, bD, bE, dz, bF, bG, bH, ac, aw, ad, bI, bJ int32
	var bK, bL, bM, bN, ax, bO, ay, bP, az, aA, ae, bQ, dA, bR, dB, dC int32
	var dD, dE, dF, dG, dH, af, aB, n, O, P, bS, bT, bU, z, ag, dI int32
	var dJ, bV, dK, dL, bW, dM, dN, bX, dO, dP, aC, bY, bZ, ah, dQ, dR int32
	var b0, b1, ai, b2, f, A, o, p, b3, B, i, b4, s, b5, b6, aj int32
	var b7, b8, dS, dT, b9, ca, Q, cb, cc, dU, cd, dV, aD, dW, ce, cf int32
	var aE, cg, ch, aF, ci, cj, ck, aG, aH, dX, cl, cm, cn, aI, co, cp int32
	var cq, cr, cs, dY, F, ct, cu, dZ, ak, d0, d1, aJ, cv, cw, d2, cx int32
	var cy, cz, al, R, C, cA, cB, cC, d3, cD, cE, S, T, d4, cF, d5 int32
	var G, H, I, J, cG, cH, cI, cJ, cK, d6, d7, cL, cM, cN, q, r int32
	var h, cO, d8, d9, cP, u, t, cQ, cR, cS, K, cT, ea, cU, eb, ec int32
	var ed, aK, aL, cV, cW, cX, aM, cY, ee, cZ, c0, c1, aN, c2, c3, e int32
	var c4, ef, g, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, c5, c6, aO, aP, c7, aQ, c8, c9, L, da, db, ev, ew, dc int32
	var ex, ey, aR, aS, dd, de, df, aT, dg, dh, ez, di, dj, aU, dk, dl int32
	var eA, eB, w, x int32
	D = 0
	dm = m.G0
	d = dm - 16
	m.G0 = d
	if l2 == D {
		goto v
	}
	if l2 == 1 {
		goto w
	}
	cP = 0
	m.StepsLeft = b - 1
	Fn6425(m, d+4, l0, l1, d+12)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u == cP {
		w = cP
		x = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(t) <= 15 {
		goto x
	}
	aN = 0
	c2 = t << 1
	c3 = c2 & 2147483616
	if c3 == aN {
		goto k
	}
	e = u
	c4 = c3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	g = 256
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+18)))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	if base.B2i32(uint32(ef) < uint32(g))&base.B2i32(uint32(eg) < uint32(g))&base.B2i32(uint32(eh) < uint32(g))&base.B2i32(uint32(ei) < uint32(g))&base.B2i32(uint32(ej) < uint32(g))&base.B2i32(uint32(ek) < uint32(g))&base.B2i32(uint32(el) < uint32(g))&base.B2i32(uint32(em) < uint32(g))&base.B2i32(uint32(en) < uint32(g))&base.B2i32(uint32(eo) < uint32(g))&base.B2i32(uint32(ep) < uint32(g))&base.B2i32(uint32(eq) < uint32(g))&base.B2i32(uint32(er) < uint32(g))&base.B2i32(uint32(es) < uint32(g))&base.B2i32(uint32(et) < uint32(g))&base.B2i32(uint32(eu) < uint32(g)) != 0 {
		goto z
	}
	dl = 0
A:
	if dl == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	eA = Fn5975(m, l0, u, t, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	w = eA
	x = d
b:
	m.G0 = x + 16
	m.StepsLeft = b
	return w
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = aV - N
	if uint32(U) <= 2 {
		goto B
	}
	if !(uint32(U) < 1073741823) {
		dn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		a3 = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dn + a3
		a4 = 0
		m.StepsLeft = b - 1
		Fn11038(m, l0, 129, a4, a3)
		a = m.M
		b = m.StepsLeft
		do = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = do - 1
		w = a4
		x = d
		goto b
	}
c:
	m.StepsLeft = b - 1
	dp = Fn5977(m, l0, N, U, 0)
	a = m.M
	b = m.StepsLeft
	w = dp
	x = d
	goto b
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
	if a5 != 0 {
		w = a5
		x = d
		goto b
	}
	goto c
B:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if N == aV {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[36])))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if U == 1 {
		goto D
	}
	if base.I32_extend8_s(am) < 0 {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[37]))))
	if aY == 255 {
		goto c
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(N)+1)))
	if aZ < 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37]))))
	if a0 == 255 {
		goto c
	}
	a1 = aX + aY<<8 + a0<<2
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		goto c
	}
	w = a2
	x = d
	goto b
D:
	a1 = aX + am<<2 + 16384
	goto E
w:
	j = 0
	dq = m.G0
	c = dq - 256
	m.G0 = c
	an = d + 12
	*(*int32)(unsafe.Add(a, uint32(an))) = j
	a6 = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a7 != V {
		goto F
	}
	az = D
	aA = a6
G:
	*(*int32)(unsafe.Add(a, uint32(an))) = az
	ae = az + 1
	m.StepsLeft = b - 1
	bQ = Fn1061(m, ae)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		n = bQ
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = 0
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB+172)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+968))
	if dE != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3511(m, dA+832)
	a = m.M
	b = m.StepsLeft
	switch bR {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = r
	m.G0 = c + 256
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cO == 0 {
		w = q
		x = h
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	d9 = Fn5974(m, l0, cO, d8)
	a = m.M
	b = m.StepsLeft
	w = d9
	x = h
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = cM
	cN = c + 245
	m.StepsLeft = b - 1
	Fn11121(m, cN, 8401618, c+208, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cN
	m.StepsLeft = b - 1
	Fn11038(m, l0, 48, c+192, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = k
	cL = c + 245
	m.StepsLeft = b - 1
	Fn11121(m, cL, 8403555, c+176, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cL
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, c+160, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
F:
	W = a7 - V
	k = 0
	X = D
	Y = D
	ao = a6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = k + V
	l = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if 0 <= l {
		goto M
	}
	a8 = 255
	if uint32((base.I32_clz((l^-1)&a8)-29)&a8) <= 252 {
		goto N
	}
	v = base.I32_clz(l<<24 ^ -1)
	ba = k + v
	if uint32(W) < uint32(ba) {
		goto O
	}
	bj = -32
	ap = y + 1
	aa = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if base.B2i32(l == bj)&base.B2i32(aa&bj != -96)|base.B2i32(l == -19)&base.B2i32(-97 < aa)|(base.B2i32(l == -16)&base.B2i32(aa < -112)|base.B2i32(l == -12)&base.B2i32(-113 < aa)) != 0 {
		goto K
	}
	bk = l & 255
	if 4294967231 < uint32(l) {
		goto P
	}
Q:
	bm = -1
	bn = bk & int32(int64(bm<<(uint(7-v)%32))^int64(bm))
	aq = v - 1
	bo = aq & 3
	if bo != 0 {
		goto R
	}
	au = bn
	bw = y
	bx = aq
	by = ap
	bz = Y
S:
	bA = 2
	dv = *(*int32)(unsafe.Add(a, uint32(v<<(uint(bA)%32))+uint32(_consts[38])))
	if 3 <= uint32(v-bA) {
		goto T
	}
	ac = au
	aw = by
	ad = bz
U:
	if base.B2i32(ad&67108832 == 864)|base.B2i32(uint32(ac) < uint32(dv)) != 0 {
		cM = -1
		goto o
	}
	if 65535 < uint32(aw) {
		goto V
	}
	bI = ac
	bJ = ad
W:
	bK = bJ
	bL = base.B2i32(ao&255 != 0) & base.B2i32(uint32(bI) < 128)
	bM = X + 1
X:
	bN = ba - 1
	ax = bM
	bO = bK
	ay = bL
Y:
	bP = bN + 1
	if uint32(bP) < uint32(W) {
		k = bP
		X = ax
		Y = bO
		ao = ay
		goto L
	}
	az = ax
	aA = ay
	goto G
M:
	bN = k
	ax = X + 1
	bO = Y
	ay = ao
	goto Y
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	a9 = c + 245
	m.StepsLeft = b - 1
	Fn11121(m, a9, 8403555, c+16, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, c, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
O:
	if uint32(W) < uint32(k+2) {
		goto Z
	}
	bc = -32
	Z = int32(*(*int8)(unsafe.Add(a, uint32(y+1))))
	if base.B2i32(l == bc)&base.B2i32(Z&bc != -96)|base.B2i32(l == -19)&base.B2i32(-97 < Z) != 0 {
		goto p
	}
	bd = base.B2i32(Z < -112)
	if bd&base.B2i32(l == -16) != 0 {
		goto p
	}
	if bd|base.B2i32(l != -12) != 0 {
		goto aa
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	be = c + 245
	m.StepsLeft = b - 1
	Fn11121(m, be, 8403555, c+48, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, c+32, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
Z:
	bb = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 131, bb, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = bb
	h = d
	goto a
aa:
	if -64 <= Z {
		goto ab
	}
	if v == 3 {
		goto ac
	}
	if uint32(W) < uint32(k+3) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k
	bi = c + 245
	m.StepsLeft = b - 1
	Fn11121(m, bi, 8403555, c+112, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bi
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, c+96, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = k
	bf = c + 245
	m.StepsLeft = b - 1
	Fn11121(m, bf, 8403555, c+144, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bf
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, c+128, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	bg = c + 245
	m.StepsLeft = b - 1
	Fn11121(m, bg, 8403555, c+80, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bg
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
ad:
	bh = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 131, bh, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = bh
	h = d
	goto a
V:
	if 1114111 < uint32(aw) {
		cM = ac
		goto o
	}
	bK = ad
	bL = 0
	bM = X + 2
	goto X
P:
	dr = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if -64 <= dr {
		goto q
	}
	if v == 2 {
		goto h
	}
	ds = int32(*(*int8)(unsafe.Add(a, uint32(y+2))))
	if -65 < ds {
		goto q
	}
	if v == 3 {
		goto h
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(y+3))))
	if dt < -64 {
		goto h
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = k
	bl = c + 245
	m.StepsLeft = b - 1
	Fn11121(m, bl, 8403555, c+240, 10, 11)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bl
	m.StepsLeft = b - 1
	Fn11038(m, l0, 49, c+224, 1)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
h:
	if v == 1 {
		bI = bk
		bJ = Y
		goto W
	}
	goto Q
R:
	bp = bo
	ar = bn
	bq = y
	br = aq
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = ar << 6
	as = 1
	at = bq + as
	du = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bt = bs | du&63
	bu = br - as
	bv = bp - as
	if bv != 0 {
		bp = bv
		ar = bt
		bq = at
		br = bu
		goto ae
	}
	au = bt
	bw = at
	bx = bu
	by = bs
	bz = ar
	goto S
T:
	bB = au
	E = bw + 4
	bC = bx
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	ab = 63
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(E-2))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(E-3))))
	av = 6
	bD = dw&ab | (dx&ab|(bB<<12|dy&ab<<(uint(av)%32)))<<(uint(av)%32)
	bE = bD << (uint(av) % 32)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bF = bE | dz&ab
	bG = 4
	bH = bC - bG
	if bH != 0 {
		bB = bF
		E = E + bG
		bC = bH
		goto af
	}
	ac = bF
	aw = bE
	ad = bD
	goto U
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA&1 != 0 {
		goto ag
	}
	if O == P {
		goto e
	}
	ai = O - P
	b2 = 0
	f = b2
	A = b2
	o = aA
	p = V
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = b3 + A
	i = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if 0 <= i {
		goto ai
	}
	b4 = 255
	if uint32((base.I32_clz((i^-1)&b4)-29)&b4) <= 252 {
		S = o
		T = p
		goto f
	}
	s = base.I32_clz(i<<24 ^ -1)
	if uint32(ai) < uint32(A+s) {
		goto aj
	}
	ca = -32
	Q = int32(*(*int8)(unsafe.Add(a, uint32(B+1))))
	if base.B2i32(i == ca)&base.B2i32(Q&ca != -96)|base.B2i32(i == -19)&base.B2i32(-97 < Q)|(base.B2i32(i == -16)&base.B2i32(Q < -112)|base.B2i32(i == -12)&base.B2i32(-113 < Q)) == 0 {
		goto ak
	}
	cD = o
	cE = p
al:
	S = cD
	T = cE
f:
	d4 = 63
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(d4)
	cF = 1
	G = cF
	H = S
	I = T
	J = f + cF
d:
	cG = J
	cH = G + A - 1
	cI = H
	cJ = I
am:
	cK = cH + 1
	if uint32(cK) < uint32(ai) {
		f = cG
		A = cK
		o = cI
		p = cJ
		goto ah
	}
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(an)))
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(n+d6))) = uint8(d7)
	q = j
	r = n
	h = d
	goto a
an:
	if aB != 0 {
		n = aB
		goto n
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	q = j
	r = 0
	h = d
	goto a
r:
	goto an
g:
	aB = 0
	goto r
i:
	if af != 0 {
		aB = af
		goto r
	}
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto g
H:
	m.StepsLeft = b - 1
	dH = Fn1061(m, ae)
	a = m.M
	b = m.StepsLeft
	af = dH
	goto i
J:
	m.StepsLeft = b - 1
	dG = Fn1064(m, bR, ae)
	a = m.M
	b = m.StepsLeft
	af = dG
	goto i
I:
	m.StepsLeft = b - 1
	dF = Fn1063(m, ae, 1)
	a = m.M
	b = m.StepsLeft
	af = dF
	goto i
ag:
	if O == P {
		goto e
	}
	bS = O - P
	bT = bS & 3
	bU = 0
	if uint32(P-O) <= 4294967292 {
		goto ao
	}
	bY = bU
ap:
	bZ = bT
	ah = bY
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+ah))))
	*(*uint8)(unsafe.Add(a, uint32(ah+n))) = uint8(dR)
	b0 = 1
	b1 = bZ - b0
	if b1 != 0 {
		bZ = b1
		ah = ah + b0
		goto aq
	}
	goto e
ao:
	z = bU
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = z + n
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+z))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dJ)
	bV = 1
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+z+bV))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bV))) = uint8(dL)
	bW = 2
	dM = *(*int32)(unsafe.Add(a, uint32(l1)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM+z+bW))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bW))) = uint8(dN)
	bX = 3
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO+z+bX))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bX))) = uint8(dP)
	aC = z + 4
	if bS&-4 != aC {
		z = aC
		goto ar
	}
	if bT == 0 {
		goto e
	}
	bY = aC
	goto ap
ai:
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(i)
	cG = f + 1
	cH = A
	cI = o
	cJ = p
	goto am
as:
	d5 = 63
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(d5)
	G = 2
	H = o
	I = p
	J = f + 1
	goto d
aj:
	b5 = A + 2
	if uint32(ai) < uint32(b5) {
		S = o
		T = p
		goto f
	}
	b6 = -32
	aj = int32(*(*int8)(unsafe.Add(a, uint32(B+1))))
	if base.B2i32(i == b6)&base.B2i32(aj&b6 != -96)|base.B2i32(i == -19)&base.B2i32(-97 < aj) != 0 {
		S = o
		T = p
		goto f
	}
	b7 = base.B2i32(aj < -112)
	if b7&base.B2i32(i == -16)|base.B2i32(b7|base.B2i32(i != -12) == 0)|base.B2i32(-64 <= aj) != 0 {
		S = o
		T = p
		goto f
	}
	b8 = 3
	if base.B2i32(s == b8)|base.B2i32(uint32(ai) < uint32(A+b8)) != 0 {
		goto as
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(b3+b5))))
	dT = 63
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(dT)
	if dS < -64 {
		goto at
	}
	b9 = 2
au:
	G = b9
	H = o
	I = p
	J = f + 1
	goto d
at:
	b9 = 3
	goto au
ak:
	cb = i & 255
	if 4294967231 < uint32(i) {
		goto av
	}
aw:
	ce = -1
	cf = cb & int32(int64(ce<<(uint(7-s)%32))^int64(ce))
	aE = s - 1
	cg = aE & 3
	if cg != 0 {
		goto ax
	}
	aI = cf
	co = aE
	cp = B
	cq = o
	cr = p
ay:
	cs = 2
	dY = *(*int32)(unsafe.Add(a, uint32(s<<(uint(cs)%32))+uint32(_consts[38])))
	if 3 <= uint32(s-cs) {
		goto az
	}
	al = aI
	R = cq
	C = cr
aA:
	if base.B2i32(R&67108832 == 864)|base.B2i32(uint32(al) < uint32(dY)) != 0 {
		goto s
	}
	if 65535 < uint32(C) {
		goto aB
	}
	cA = al
	cB = R
	cC = C
aC:
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(cA)
	G = s
	H = cB
	I = cC
	J = f + 1
	goto d
s:
	cD = R
	cE = C
	goto al
aB:
	if 1114111 < uint32(C) {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(f+(n+1)))) = uint8(al)
	d3 = int32(uint32(C)>>10) + -64
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(d3)
	G = s
	H = R
	I = C
	J = f + 2
	goto d
av:
	if -65 < Q {
		aD = 1
		goto t
	}
	if s == 2 {
		goto j
	}
	cc = 2
	dU = int32(*(*int8)(unsafe.Add(a, uint32(B+cc))))
	if -65 < dU {
		aD = cc
		goto t
	}
	if s == 3 {
		goto j
	}
	cd = 3
	dV = int32(*(*int8)(unsafe.Add(a, uint32(B+cd))))
	if dV < -64 {
		goto j
	}
	aD = cd
t:
	dW = 63
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(dW)
	G = aD
	H = o
	I = p
	J = f + 1
	goto d
j:
	if s == 1 {
		cA = cb
		cB = o
		cC = p
		goto aC
	}
	goto aw
ax:
	ch = cg
	aF = cf
	ci = aE
	cj = B
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = aF << 6
	aG = 1
	aH = cj + aG
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cl = ck | dX&63
	cm = ci - aG
	cn = ch - aG
	if cn != 0 {
		ch = cn
		aF = cl
		ci = cm
		cj = aH
		goto aD
	}
	aI = cl
	co = cm
	cp = aH
	cq = aF
	cr = ck
	goto ay
az:
	F = cp + 4
	ct = aI
	cu = co
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(F-1))))
	ak = 63
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(F-2))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(F-3))))
	aJ = 6
	cv = dZ&ak | (d0&ak|(ct<<12|d1&ak<<(uint(aJ)%32)))<<(uint(aJ)%32)
	cw = cv << (uint(aJ) % 32)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cx = cw | d2&ak
	cy = 4
	cz = cu - cy
	if cz != 0 {
		F = F + cy
		ct = cx
		cu = cz
		goto aE
	}
	al = cx
	R = cv
	C = cw
	goto aA
l:
	m.StepsLeft = b - 1
	eB = Fn5973(m, l0, u, t)
	a = m.M
	b = m.StepsLeft
	w = eB
	x = d
	goto b
x:
	if t == 0 {
		goto m
	}
	cQ = t & 3
	cR = 0
	if 4 <= uint32(t) {
		goto aF
	}
	cV = cR
	cW = D
aG:
	cX = cV
	aM = u + cW<<1
	cY = cQ
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	cZ = ee | cX
	c0 = cY - 1
	if c0 != 0 {
		cX = cZ
		aM = aM + 2
		cY = c0
		goto aH
	}
	c1 = cZ
aI:
	if uint32(c1&65535) < 256 {
		goto m
	}
	goto l
aF:
	cS = cR
	K = u
	cT = D
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(K+6))))
	cU = 4
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(K+cU))))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(K+2))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aK = ea | (eb | (ec | (ed | cS)))
	aL = cT + cU
	if t&12 != aL {
		cS = aK
		K = K + 8
		cT = aL
		goto aJ
	}
	if cQ == 0 {
		c1 = aK
		goto aI
	}
	cV = aK
	cW = aL
	goto aG
k:
	aO = c2 & 30
	if aO != 0 {
		goto aK
	}
	dk = 1
aL:
	dl = dk
	goto A
z:
	c5 = 32
	c6 = c4 - c5
	if c6 != 0 {
		e = e + c5
		c4 = c6
		goto y
	}
	goto k
aK:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(u+t&1073741808<<1))))
	if aO == 2 {
		aU = aP
		goto u
	}
	c7 = 1
	aQ = int32(uint32(aO-2) >> (uint(c7) % 32))
	c8 = 3
	c9 = aQ & c8
	if uint32(c8) <= uint32(aQ-c7) {
		goto aM
	}
	dd = aP
	de = aN
aN:
	df = 1
	aT = t<<(uint(df)%32)&2147483616 + de<<(uint(df)%32) + u + 2
	dg = dd
	dh = c9
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	di = ez | dg
	dj = dh - 1
	if dj != 0 {
		aT = aT + 2
		dg = di
		dh = dj
		goto aO
	}
	aU = di
u:
	dk = base.B2i32(uint32(aU&65535) < 256)
	goto aL
aM:
	L = t<<1&2147483616 + u + 8
	da = aP
	db = aN
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(L-2))))
	dc = 4
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(L-dc))))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(L-6))))
	aR = ev | (ew | (ex | (ey | da)))
	aS = db + dc
	if aQ&2147483644 != aS {
		L = L + 8
		da = aR
		db = aS
		goto aP
	}
	if c9 == 0 {
		aU = aR
		goto u
	}
	dd = aR
	de = aS
	goto aN
}
func Fn6409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, dK, o, aZ, a0, dL, dM, f, dN, dO, a1, dP, C, a2, dQ, p int32
	var a3, dR, g, a4, dS, D, a5, as, a6, at, dT, dU, dV, dW, dX, a7 int32
	var dY, dZ, d0, a8, d1, a9, d2, ba, bb, bc, bd, be, bf, bg, d3, bh int32
	var d4, d5, bi, d6, bj, d7, ad, d, au, bk, d8, d9, ea, eb, ec, ed int32
	var bl, ee, E, bm, ef, q, bn, eg, h, bo, eh, F, bp, av, bq, aw int32
	var ei, ej, ek, el, em, br, en, eo, ep, bs, eq, bt, er, bu, bv, bw int32
	var bx, by, bz, bA, es, bB, et, eu, bC, ev, ew, ex, ey, G, ez, bD int32
	var eA, H, bE, eB, r, bF, eC, i, bG, eD, I, bH, ax, bI, ay, eE int32
	var eF, eG, eH, eI, bJ, eJ, eK, eL, bK, eM, bL, eN, bM, bN, bO, bP int32
	var bQ, bR, bS, eO, bT, eP, eQ, eR, y, eS, c, bU, bV, eT, eU, eV int32
	var eW, eX, bW, eY, eZ, e0, bX, e1, J, bY, e2, s, bZ, e3, j, b0 int32
	var e4, K, b1, az, b2, aA, e5, e6, e7, e8, e9, b3, fa, fb, fc, b4 int32
	var fd, b5, fe, b6, b7, b8, b9, ca, cb, cc, ff, cd, fg, fh, ce, fi int32
	var cf, fj, L, ae, aB, fk, fl, fm, fn, fo, fp, af, fq, fr, fs, ft int32
	var cg, fu, fv, fw, N, fx, O, ch, ci, fy, fz, fA, fB, fC, fD, fE int32
	var cj, fF, ck, fG, P, aC, ag, fH, fI, fJ, fK, fL, fM, ah, fN, fO int32
	var fP, fQ, cl, fR, fS, fT, Q, aD, R, fU, aE, fV, fW, fX, fY, fZ int32
	var f0, cm, cn, co, f1, f2, ai, aj, S, z, f3, f4, f5, f6, f7, f8 int32
	var cp, cq, cr, f9, ga, ak, al, aF, am, gb, gc, gd, ge, gf, gg, cs int32
	var gh, aG, aH, gi, gj, gk, gl, gm, gn, gp, gq, gr, ct, gs, gt, gu int32
	var cu, gv, gw, gx, gy, T, gz, aI, gA, gB, cv, gC, gD, gE, gF, gG int32
	var cw, gH, gI, gJ, gK, cx, gL, gM, t, aJ, gN, gO, e, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, gX, gY, cy, gZ, cz, g0, U, cA, g1, u, cB int32
	var g2, k, cC, g3, V, cD, aK, cE, aL, g4, g5, g6, g7, g8, cF, g9 int32
	var ha, hb, cG, hc, cH, hd, cI, cJ, cK, cL, cM, cN, cO, aM, he, W int32
	var cP, cQ, hf, hg, hh, hi, hj, cR, hk, cS, hl, an, aN, A, aO, hm int32
	var hn, ho, hp, hq, hr, cT, hs, cU, ht, hu, ao, aP, ap, hv, hw, hx int32
	var hy, hz, X, hA, Y, hB, aQ, hC, hD, hE, hF, hG, hH, cV, hI, cW int32
	var hJ, hK, aq, v, aR, hL, hM, hN, cX, hO, Z, cY, hP, w, cZ, hQ int32
	var l, c0, hR, aa, c1, aS, c2, aT, hS, hT, hU, hV, hW, c3, hX, hY int32
	var hZ, c4, h0, c5, h1, c6, c7, c8, c9, da, db, dc, h2, aU, aV, h3 int32
	var h4, aW, dd, h5, h6, de, h7, h8, B, df, h9, ia, ib, ic, id, dg int32
	var ie, ab, dh, ig, x, di, ih, n, dj, ii, ac, dk, aX, dl, aY, ij int32
	var ik, il, im, in, dm, io, ip, iq, dn, ir, do, is, dp, dq, dr, ds int32
	var dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(ar)))
	o = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+72))
	a0 = aZ + 16
	dL = *(*int32)(unsafe.Add(a, uint32(aZ+56)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+32))
	f = l2 & 7
	if base.B2i32(l1 != dM)|base.B2i32(f != 4) != 0 {
		ad = ar
		d = o
		au = a0
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if dN != 5 {
		ad = ar
		d = o
		au = a0
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(o)+1048))
	if dO != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+1048)) = 2056
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+1168))
	if a1 == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(o)+1164))
	C = dP
	a2 = a1 * 48
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if o+1044 == dQ {
		goto J
	}
K:
	bf = 48
	bg = a2 - bf
	if bg != 0 {
		C = C + bf
		a2 = bg
		goto I
	}
o:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(d3)+84))
	if bh != 0 {
		goto L
	}
M:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	ad = bi
	d = bj
	au = d7 + 16
n:
	bk = *(*int32)(unsafe.Add(a, uint32(au)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	if d8 == 0 {
		y = ad
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bk)+36))
	if l1 != d9 {
		y = ad
		goto k
	}
	if f != 4 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if ea != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+992)) = 2056
	eb = *(*int32)(unsafe.Add(a, uint32(d)+964))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	m.StepsLeft = b - 1
	m.T0[ec].(func(*base.Module, int32, int32))(m, d+964, l0)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(d)+976))
	if ed != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+976)) = 2056
	bl = *(*int32)(unsafe.Add(a, uint32(d)+1168))
	if bl == 0 {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+1164))
	E = ee
	bm = bl * 48
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if d+972 == ef {
		goto O
	}
P:
	bz = 48
	bA = bm - bz
	if bA != 0 {
		E = E + bz
		bm = bA
		goto N
	}
p:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if bB == 0 {
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+72))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32, int32))(m, eu, 3)
	a = m.M
	b = m.StepsLeft
l:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[39])))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+236))
	if l2 != ex {
		y = bC
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bC)))
	G = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+1048))
	if ez != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G)+1048)) = 2056
	bD = *(*int32)(unsafe.Add(a, uint32(G)+1168))
	if bD == 0 {
		goto q
	}
	eA = *(*int32)(unsafe.Add(a, uint32(G)+1164))
	H = eA
	bE = bD * 48
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	if G+1044 == eB {
		goto R
	}
S:
	bR = 48
	bS = bE - bR
	if bS != 0 {
		H = H + bR
		bE = bS
		goto Q
	}
q:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(eO)+84))
	if bT != 0 {
		goto T
	}
U:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = eR
k:
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bV = bU + 16
	eT = *(*int32)(unsafe.Add(a, uint32(bU+56)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+776))
	if l1 != eU {
		L = y
		ae = c
		aB = bV
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[39])))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+1244))
	if l2 != eX {
		L = y
		ae = c
		aB = bV
		goto r
	}
	bW = 2056
	*(*int32)(unsafe.Add(a, uint32(c)+984)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+1000)) = bW
	eY = *(*int32)(unsafe.Add(a, uint32(c)+964))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	m.StepsLeft = b - 1
	m.T0[eZ].(func(*base.Module, int32, int32))(m, c+964, l0)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+976))
	if e0 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 2056
	bX = *(*int32)(unsafe.Add(a, uint32(c)+1168))
	if bX == 0 {
		goto s
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+1164))
	J = e1
	bY = bX * 48
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if c+972 == e2 {
		goto W
	}
X:
	cb = 48
	cc = bY - cb
	if cc != 0 {
		J = J + cb
		bY = cc
		goto V
	}
s:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(ff)+84))
	if cd != 0 {
		goto Y
	}
Z:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	fi = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	L = ce
	ae = cf
	aB = fj + 16
r:
	fk = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+348))
	if l1 != fl {
		N = L
		goto t
	}
	if f != 4 {
		af = L
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if fm != 1 {
		af = L
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ae)+1092))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	m.StepsLeft = b - 1
	m.T0[fo].(func(*base.Module, int32, int32))(m, ae+1092, l0)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = fp
u:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[39])))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+1636))
	if l2 != fs {
		N = af
		goto t
	}
	ft = *(*int32)(unsafe.Add(a, uint32(af)))
	cg = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(cg)+1108))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	m.StepsLeft = b - 1
	m.T0[fv].(func(*base.Module, int32, int32))(m, cg+1108, l0)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = fw
t:
	fx = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+72))
	ci = ch + 16
	fy = *(*int32)(unsafe.Add(a, uint32(ch+56)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+804))
	if l1 != fz {
		P = N
		aC = ci
		ag = O
		goto v
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[39])))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+1244))
	if l2 != fC {
		P = N
		aC = ci
		ag = O
		goto v
	}
	fD = *(*int32)(unsafe.Add(a, uint32(O)+1092))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	m.StepsLeft = b - 1
	m.T0[fE].(func(*base.Module, int32, int32))(m, O+1092, l0)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	fF = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	P = cj
	aC = fG + 16
	ag = ck
v:
	fH = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+356))
	if l1 != fI {
		Q = P
		goto w
	}
	if f != 4 {
		ah = P
		goto x
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if fJ != 1 {
		ah = P
		goto x
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+1100))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	m.StepsLeft = b - 1
	m.T0[fL].(func(*base.Module, int32, int32))(m, ag+1100, l0)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = fM
x:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[39])))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if l2 != fP {
		Q = ah
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	cl = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(cl)+1116))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	m.StepsLeft = b - 1
	m.T0[fS].(func(*base.Module, int32, int32))(m, cl+1116, l0)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = fT
w:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(R)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(fU+56)))
	fV = *(*int32)(unsafe.Add(a, uint32(aE)+808))
	if l1 != fV {
		ai = Q
		aj = aD
		S = aE
		z = R
		goto y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[39])))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+1244))
	if l2 != fY {
		ai = Q
		aj = aD
		S = aE
		z = R
		goto y
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(R)+1100))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	m.StepsLeft = b - 1
	m.T0[f0].(func(*base.Module, int32, int32))(m, R+1100, l0)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+56)))
	ai = cm
	aj = cn
	S = f2
	z = co
y:
	f3 = *(*int32)(unsafe.Add(a, uint32(S)+340))
	if l1 != f3 {
		ak = ai
		al = aj
		aF = S
		am = z
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[39])))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+1636))
	if l2 != f6 {
		ak = ai
		al = aj
		aF = S
		am = z
		goto z
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+1124))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	m.StepsLeft = b - 1
	m.T0[f8].(func(*base.Module, int32, int32))(m, z+1124, l0)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+56)))
	ak = cp
	al = cq
	aF = ga
	am = cr
z:
	gb = *(*int32)(unsafe.Add(a, uint32(aF)+484))
	if l1 != gb {
		aG = ak
		aH = al
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[39])))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	if l2 != ge {
		aG = ak
		aH = al
		goto A
	}
	gf = *(*int32)(unsafe.Add(a, uint32(am)+1132))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	m.StepsLeft = b - 1
	m.T0[gg].(func(*base.Module, int32, int32))(m, am+1132, l0)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	gh = *(*int32)(unsafe.Add(a, uint32(cs)))
	aG = cs
	aH = gh
A:
	gi = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+56)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+512))
	if l1 != gl {
		goto m
	}
	if f == 4 {
		goto aa
	}
ab:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[39])))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+1568))
	if l2 != gq {
		goto m
	}
ac:
	gr = *(*int32)(unsafe.Add(a, uint32(aG)))
	ct = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(ct)+1076))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	m.StepsLeft = b - 1
	m.T0[gt].(func(*base.Module, int32, int32))(m, ct+1076, l0)
	a = m.M
	b = m.StepsLeft
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(gu)+84))
	if cu == 0 {
		goto m
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32, int32))(m, gw, 10)
	a = m.M
	b = m.StepsLeft
m:
	gx = *(*int32)(unsafe.Add(a, uint32(l1)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	T = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(T)+72))
	aI = *(*int32)(unsafe.Add(a, uint32(gz+56)))
	gA = *(*int32)(unsafe.Add(a, uint32(aI)+516))
	if l1 != gA {
		t = T
		aJ = aI
		goto B
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cv = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[39])))
	gC = *(*int32)(unsafe.Add(a, uint32(cv)+236))
	if gC != l2 {
		goto ad
	}
ae:
	gE = *(*int32)(unsafe.Add(a, uint32(T)+1076))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	m.StepsLeft = b - 1
	m.T0[gF].(func(*base.Module, int32, int32))(m, T+1076, l0)
	a = m.M
	b = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cw = *(*int32)(unsafe.Add(a, uint32(gG)+84))
	if cw != 0 {
		goto af
	}
ag:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	cx = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	gM = *(*int32)(unsafe.Add(a, uint32(gL+56)))
	t = cx
	aJ = gM
B:
	gN = *(*int32)(unsafe.Add(a, uint32(aJ)+92))
	if l1 != gN {
		goto i
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[39])))
	gP = *(*int32)(unsafe.Add(a, uint32(e)+588))
	if l2 == gP {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+732))
	if l2 == gQ {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(e)+776))
	if l2 == gR {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)+816))
	if l2 == gS {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(e)+1204))
	if l2 == gT {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(e)+1728))
	if l2 == gU {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e)+1904))
	if l2 == gV {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)+1908))
	if l2 == gW {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)+400))
	if l2 == gX {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(e)+516))
	if l2 == gY {
		goto a
	}
	if f != 4 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if base.B2i32(12 < uint32(cy))|base.B2i32(int32(1)<<(uint(cy)%32)&4252 == 0) != 0 {
		goto i
	}
a:
	gZ = *(*int32)(unsafe.Add(a, uint32(t)+1088))
	if gZ != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t)+1088)) = 2056
	cz = *(*int32)(unsafe.Add(a, uint32(t)+1168))
	if cz == 0 {
		goto i
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(t)+1164))
	U = g0
	cA = cz * 48
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if t+1084 == g1 {
		goto ai
	}
aj:
	cN = 48
	cO = cA - cN
	if cO != 0 {
		U = U + cN
		cA = cO
		goto ah
	}
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	he = *(*int32)(unsafe.Add(a, uint32(aM)))
	W = *(*int32)(unsafe.Add(a, uint32(he)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(W)+72))
	cQ = cP + 16
	hf = *(*int32)(unsafe.Add(a, uint32(cP+56)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+216))
	if base.B2i32(l1 != hg)|base.B2i32(f != 4) != 0 {
		an = aM
		aN = cQ
		A = W
		goto C
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if hh != 5 {
		an = aM
		aN = cQ
		A = W
		goto C
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)+1052))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	m.StepsLeft = b - 1
	m.T0[hj].(func(*base.Module, int32, int32))(m, W+1052, l0)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	hk = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	an = cR
	aN = hl + 16
	A = cS
C:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	hm = *(*int32)(unsafe.Add(a, uint32(aO)+220))
	if l1 != hm {
		ao = an
		aP = aO
		ap = A
		goto D
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[39])))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+236))
	if l2 != hp {
		ao = an
		aP = aO
		ap = A
		goto D
	}
	hq = *(*int32)(unsafe.Add(a, uint32(A)+1052))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	m.StepsLeft = b - 1
	m.T0[hr].(func(*base.Module, int32, int32))(m, A+1052, l0)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	hs = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	hu = *(*int32)(unsafe.Add(a, uint32(ht+56)))
	ao = cT
	aP = hu
	ap = cU
D:
	hv = *(*int32)(unsafe.Add(a, uint32(aP)+376))
	if base.B2i32(l1 != hv)|base.B2i32(f != 4) != 0 {
		X = ao
		goto E
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if hw != 5 {
		X = ao
		goto E
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ap)+1060))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	m.StepsLeft = b - 1
	m.T0[hy].(func(*base.Module, int32, int32))(m, ap+1060, l0)
	a = m.M
	b = m.StepsLeft
	hz = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = hz
E:
	hA = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(hB+56)))
	hC = *(*int32)(unsafe.Add(a, uint32(aQ)+380))
	if l1 != hC {
		aq = X
		v = Y
		aR = aQ
		goto F
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[39])))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+236))
	if l2 != hF {
		aq = X
		v = Y
		aR = aQ
		goto F
	}
	hG = *(*int32)(unsafe.Add(a, uint32(Y)+1060))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	m.StepsLeft = b - 1
	m.T0[hH].(func(*base.Module, int32, int32))(m, Y+1060, l0)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	hI = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+56)))
	aq = cV
	v = cW
	aR = hK
F:
	hL = *(*int32)(unsafe.Add(a, uint32(aR)+488))
	if base.B2i32(l1 != hL)|base.B2i32(f != 4) != 0 {
		aU = aq
		goto G
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if hM != 5 {
		aU = aq
		goto G
	}
	hN = *(*int32)(unsafe.Add(a, uint32(v)+1072))
	if hN != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v)+1072)) = 2056
	cX = *(*int32)(unsafe.Add(a, uint32(v)+1168))
	if cX == 0 {
		goto H
	}
	hO = *(*int32)(unsafe.Add(a, uint32(v)+1164))
	Z = hO
	cY = cX * 48
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if v+1068 == hP {
		goto al
	}
am:
	db = 48
	dc = cY - db
	if dc != 0 {
		Z = Z + db
		cY = dc
		goto ak
	}
H:
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = h2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+4)))
	aW = int32(uint32(h4) >> 25)
	if aW == 61 {
		goto an
	}
	if 11 < uint32(aW-28) {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+56)))
	B = de
	df = h8 + aW<<3 + 4
ao:
	h9 = *(*int32)(unsafe.Add(a, uint32(df)))
	if l1 != h9 {
		goto j
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[39])))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+236))
	if l2 != ic {
		goto j
	}
	id = *(*int32)(unsafe.Add(a, uint32(B)+1072))
	if id != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(B)+1072)) = 2056
	dg = *(*int32)(unsafe.Add(a, uint32(B)+1168))
	if dg == 0 {
		goto j
	}
	ie = *(*int32)(unsafe.Add(a, uint32(B)+1164))
	ab = ie
	dh = dg * 48
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ab)))
	if B+1068 == ig {
		goto aq
	}
ar:
	du = 48
	dv = dh - du
	if dv != 0 {
		ab = ab + du
		dh = dv
		goto ap
	}
j:
	m.StepsLeft = b
	return
J:
	p = C + 20
	a3 = 8503668
	dR = m.G0
	g = dR - 32
	m.G0 = g
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a4 == 0 {
		goto as
	}
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	D = dS
	a5 = a4 * 12
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if a6&3 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	if at == 0 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D+4)))
	dw = *(*int64)(unsafe.Add(a, uint32(at)+88))
	if dT != base.I32_wrap_i64(dw) {
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dU != base.I32_wrap_i64(int64(uint64(dw)>>32)) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = at
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, g+16)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, _consts[28]))
	if dV == 0 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, _consts[29]))
	if dW == 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, _consts[30]))
	if dX == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[31]))
	if a7 == 0 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, _consts[32]))
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dY)))))
	if dZ < 4 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dx = *(*int64)(unsafe.Add(a, uint32(d0+24)))
	if dx&-4294967296 == -523986010112 {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dx))+60))
	if a8 != 0 {
		goto av
	}
	a9 = 0
aw:
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, a7, 4, 8451795, g)
	a = m.M
	b = m.StepsLeft
b:
	ba = 12
	bb = a5 - ba
	if bb != 0 {
		D = D + ba
		a5 = bb
		goto at
	}
as:
	bc = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, p, bc, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = C + 32
	if bd != be {
		goto ax
	}
ay:
	m.G0 = g + 32
	goto K
az:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto az
av:
	d1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = d1
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	goto ay
L:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32, int32))(m, d5, 9)
	a = m.M
	b = m.StepsLeft
	goto M
O:
	q = E + 20
	bn = 8503668
	eg = m.G0
	h = eg - 32
	m.G0 = h
	bo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bo == 0 {
		goto aA
	}
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	F = eh
	bp = bo * 12
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	bq = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bq&3 != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	if aw == 0 {
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(F+4)))
	dy = *(*int64)(unsafe.Add(a, uint32(aw)+88))
	if ei != base.I32_wrap_i64(dy) {
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if ej != base.I32_wrap_i64(int64(uint64(dy)>>32)) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aw
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, h+16)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, _consts[28]))
	if ek == 0 {
		goto c
	}
	el = *(*int32)(unsafe.Add(a, _consts[29]))
	if el == 0 {
		goto c
	}
	em = *(*int32)(unsafe.Add(a, _consts[30]))
	if em == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, _consts[31]))
	if br == 0 {
		goto c
	}
	en = *(*int32)(unsafe.Add(a, _consts[32]))
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(en)))))
	if eo < 4 {
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(av)+12))
	dz = *(*int64)(unsafe.Add(a, uint32(ep+24)))
	if dz&-4294967296 == -523986010112 {
		goto aC
	}
	bs = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dz))+60))
	if bs != 0 {
		goto aD
	}
	bt = 0
aE:
	er = *(*int32)(unsafe.Add(a, uint32(av)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, br, 4, 8451795, h)
	a = m.M
	b = m.StepsLeft
c:
	bu = 12
	bv = bp - bu
	if bv != 0 {
		F = F + bu
		bp = bv
		goto aB
	}
aA:
	bw = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, q, bw, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	by = E + 32
	if bx != by {
		goto aF
	}
aG:
	m.G0 = h + 32
	goto P
aH:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	goto aH
aD:
	eq = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = eq
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	goto aG
R:
	r = H + 20
	bF = 8503668
	eC = m.G0
	i = eC - 32
	m.G0 = i
	bG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bG == 0 {
		goto aI
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	I = eD
	bH = bG * 12
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bI&3 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bI)+28))
	if ay == 0 {
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(I+4)))
	dA = *(*int64)(unsafe.Add(a, uint32(ay)+88))
	if eE != base.I32_wrap_i64(dA) {
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eF != base.I32_wrap_i64(int64(uint64(dA)>>32)) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ay
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, i+16)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, _consts[28]))
	if eG == 0 {
		goto d
	}
	eH = *(*int32)(unsafe.Add(a, _consts[29]))
	if eH == 0 {
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, _consts[30]))
	if eI == 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[31]))
	if bJ == 0 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[32]))
	eK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eJ)))))
	if eK < 4 {
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	dB = *(*int64)(unsafe.Add(a, uint32(eL+24)))
	if dB&-4294967296 == -523986010112 {
		goto aK
	}
	bK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dB))+60))
	if bK != 0 {
		goto aL
	}
	bL = 0
aM:
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, bJ, 4, 8451795, i)
	a = m.M
	b = m.StepsLeft
d:
	bM = 12
	bN = bH - bM
	if bN != 0 {
		I = I + bM
		bH = bN
		goto aJ
	}
aI:
	bO = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, r, bO, bO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	bQ = H + 32
	if bP != bQ {
		goto aN
	}
aO:
	m.G0 = i + 32
	goto S
aP:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	goto aP
aL:
	eM = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = eM
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	goto aO
T:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	m.StepsLeft = b - 1
	m.T0[bT].(func(*base.Module, int32, int32))(m, eQ, 9)
	a = m.M
	b = m.StepsLeft
	goto U
W:
	s = J + 20
	bZ = 8503668
	e3 = m.G0
	j = e3 - 32
	m.G0 = j
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if b0 == 0 {
		goto aQ
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(s)))
	K = e4
	b1 = b0 * 12
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if b2&3 != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	if aA == 0 {
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	dC = *(*int64)(unsafe.Add(a, uint32(aA)+88))
	if e5 != base.I32_wrap_i64(dC) {
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if e6 != base.I32_wrap_i64(int64(uint64(dC)>>32)) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aA
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, j+16)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, _consts[28]))
	if e7 == 0 {
		goto e
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if e8 == 0 {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[30]))
	if e9 == 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[31]))
	if b3 == 0 {
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, _consts[32]))
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fa)))))
	if fb < 4 {
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(az)+12))
	dD = *(*int64)(unsafe.Add(a, uint32(fc+24)))
	if dD&-4294967296 == -523986010112 {
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dD))+60))
	if b4 != 0 {
		goto aT
	}
	b5 = 0
aU:
	fe = *(*int32)(unsafe.Add(a, uint32(az)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, b3, 4, 8451795, j)
	a = m.M
	b = m.StepsLeft
e:
	b6 = 12
	b7 = b1 - b6
	if b7 != 0 {
		K = K + b6
		b1 = b7
		goto aR
	}
aQ:
	b8 = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, s, b8, b8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	ca = J + 32
	if b9 != ca {
		goto aV
	}
aW:
	m.G0 = j + 32
	goto X
aX:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	goto aX
aT:
	fd = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = fd
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	goto aW
Y:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	m.StepsLeft = b - 1
	m.T0[cd].(func(*base.Module, int32, int32))(m, fh, 3)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	gm = *(*int32)(unsafe.Add(a, uint32(l2&-8)+4))
	if gm == 5 {
		goto ac
	}
	goto ab
ad:
	gD = *(*int32)(unsafe.Add(a, uint32(cv)+1772))
	if l2 != gD {
		t = T
		aJ = aI
		goto B
	}
	goto ae
af:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	m.StepsLeft = b - 1
	m.T0[cw].(func(*base.Module, int32, int32))(m, gI, 10)
	a = m.M
	b = m.StepsLeft
	goto ag
ai:
	u = U + 20
	cB = 8503668
	g2 = m.G0
	k = g2 - 32
	m.G0 = k
	cC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cC == 0 {
		goto aY
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(u)))
	V = g3
	cD = cC * 12
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	cE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if cE&3 != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cE)+28))
	if aL == 0 {
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(V+4)))
	dE = *(*int64)(unsafe.Add(a, uint32(aL)+88))
	if g4 != base.I32_wrap_i64(dE) {
		goto f
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if g5 != base.I32_wrap_i64(int64(uint64(dE)>>32)) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aL
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, k+16)
	a = m.M
	b = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if g6 == 0 {
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[29]))
	if g7 == 0 {
		goto f
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[30]))
	if g8 == 0 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, _consts[31]))
	if cF == 0 {
		goto f
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[32]))
	ha = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g9)))))
	if ha < 4 {
		goto f
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dF = *(*int64)(unsafe.Add(a, uint32(hb+24)))
	if dF&-4294967296 == -523986010112 {
		goto a0
	}
	cG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dF))+60))
	if cG != 0 {
		goto a1
	}
	cH = 0
a2:
	hd = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, cF, 4, 8451795, k)
	a = m.M
	b = m.StepsLeft
f:
	cI = 12
	cJ = cD - cI
	if cJ != 0 {
		V = V + cI
		cD = cJ
		goto aZ
	}
aY:
	cK = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, u, cK, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = U + 32
	if cL != cM {
		goto a3
	}
a4:
	m.G0 = k + 32
	goto aj
a5:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	goto a5
a1:
	hc = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = hc
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	goto a4
al:
	w = Z + 20
	cZ = 8503668
	hQ = m.G0
	l = hQ - 32
	m.G0 = l
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if c0 == 0 {
		goto a6
	}
	hR = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = hR
	c1 = c0 * 12
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if c2&3 != 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+28))
	if aT == 0 {
		goto g
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	dG = *(*int64)(unsafe.Add(a, uint32(aT)+88))
	if hS != base.I32_wrap_i64(dG) {
		goto g
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if hT != base.I32_wrap_i64(int64(uint64(dG)>>32)) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aT
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, l+16)
	a = m.M
	b = m.StepsLeft
	hU = *(*int32)(unsafe.Add(a, _consts[28]))
	if hU == 0 {
		goto g
	}
	hV = *(*int32)(unsafe.Add(a, _consts[29]))
	if hV == 0 {
		goto g
	}
	hW = *(*int32)(unsafe.Add(a, _consts[30]))
	if hW == 0 {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c3 == 0 {
		goto g
	}
	hX = *(*int32)(unsafe.Add(a, _consts[32]))
	hY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hX)))))
	if hY < 4 {
		goto g
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	dH = *(*int64)(unsafe.Add(a, uint32(hZ+24)))
	if dH&-4294967296 == -523986010112 {
		goto a8
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dH))+60))
	if c4 != 0 {
		goto a9
	}
	c5 = 0
ba:
	h1 = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(l))) = c5
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, c3, 4, 8451795, l)
	a = m.M
	b = m.StepsLeft
g:
	c6 = 12
	c7 = c1 - c6
	if c7 != 0 {
		aa = aa + c6
		c1 = c7
		goto a7
	}
a6:
	c8 = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, w, c8, c8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	da = Z + 32
	if c9 != da {
		goto bb
	}
bc:
	m.G0 = l + 32
	goto am
bd:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	goto bd
a9:
	h0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = h0
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	goto bc
an:
	dd = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+56)))
	B = dd
	df = h6 + 492
	goto ao
aq:
	x = ab + 20
	di = 8503668
	ih = m.G0
	n = ih - 32
	m.G0 = n
	dj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dj == 0 {
		goto be
	}
	ii = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = ii
	dk = dj * 12
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dl = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if dl&3 != 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(dl)+28))
	if aY == 0 {
		goto h
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	dI = *(*int64)(unsafe.Add(a, uint32(aY)+88))
	if ij != base.I32_wrap_i64(dI) {
		goto h
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if ik != base.I32_wrap_i64(int64(uint64(dI)>>32)) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = di
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aY
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, n+16)
	a = m.M
	b = m.StepsLeft
	il = *(*int32)(unsafe.Add(a, _consts[28]))
	if il == 0 {
		goto h
	}
	im = *(*int32)(unsafe.Add(a, _consts[29]))
	if im == 0 {
		goto h
	}
	in = *(*int32)(unsafe.Add(a, _consts[30]))
	if in == 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, _consts[31]))
	if dm == 0 {
		goto h
	}
	io = *(*int32)(unsafe.Add(a, _consts[32]))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(io)))))
	if ip < 4 {
		goto h
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	dJ = *(*int64)(unsafe.Add(a, uint32(iq+24)))
	if dJ&-4294967296 == -523986010112 {
		goto bg
	}
	dn = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dJ))+60))
	if dn != 0 {
		goto bh
	}
	do = 0
bi:
	is = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = is
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, dm, 4, 8451795, n)
	a = m.M
	b = m.StepsLeft
h:
	dp = 12
	dq = dk - dp
	if dq != 0 {
		ac = ac + dp
		dk = dq
		goto bf
	}
be:
	dr = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, x, dr, dr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	dt = ab + 32
	if ds != dt {
		goto bj
	}
bk:
	m.G0 = n + 32
	goto ar
bl:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	goto bl
bh:
	ir = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = ir
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn1062(m, ds)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	goto bk
}
func Fn7594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ct, c, a4, cu, a5, a6, cv, B, cw, Y, a7, cx, a8, a9, ba, p int32
	var cy, bb, bc, bd, cz, I, Z, aa, be, bf, bg, bh, ab, bi, bj, bk int32
	var ac, cA, cB, cC, t, bl, J, cD, f, cE, cF, cG, bm, cH, cI, cJ int32
	var cK, cL, bn, bo, u, cM, K, y, z, cN, ad, cO, bp, bq, ae, af int32
	var cP, cQ, br, bs, cR, bt, ag, ah, ai, bu, bv, bw, aj, bx, ak, cS int32
	var cT, by, cU, al, bz, am, cV, cW, cX, bA, v, bB, an, cY, bC, bD int32
	var cZ, bE, c0, bF, c1, bG, bH, C, c2, bI, c3, i, ao, c4, c5, bJ int32
	var ap, A, c6, c7, c8, bK, bL, c9, da, db, dc, L, q, aq, bM, dd int32
	var bN, de, ar, N, as, D, at, au, df, bO, w, dg, av, bP, dh, bQ int32
	var bR, bS, r, di, bT, bU, bV, O, bW, dj, bX, dk, dl, aw, bY, bZ int32
	var dm, dn, do, b0, P, dp, b1, e, b2, ax, dq, b3, dr, ds, b4, dt int32
	var du, j, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, d int32
	var x, ay, dI, Q, dJ, dK, dL, dM, l, dN, b5, dO, n, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, g, R, E, dY, b6, s, b7, S, dZ, b8 int32
	var T, d0, d1, d2, b9, d3, d4, d5, az, d6, d7, d8, d9, o, U, ea int32
	var ca, F, k, aA, aB, aC, aD, aE, aF, eb, aG, aH, cb, ec, ed, cc int32
	var aI, cd, V, ee, G, aJ, aK, aL, ef, aM, aN, ce, eg, eh, cf, aO int32
	var cg, ch, aP, aQ, aR, aS, aT, aU, ei, aV, aW, ci, ej, ek, cj, ck int32
	var cl, W, el, H, aX, aY, aZ, em, a0, a1, cm, en, eo, cn, co, cp int32
	var cq, X, h int32
	var a2, cr, ep, a3, cs, eq, er int64
	_, _ = ee, el
	ct = m.G0
	c = ct - 80
	m.G0 = c
	switch l3 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	case 5:
		goto v
	case 6:
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583322
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return h
x:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	h = I
	goto b
w:
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	ea = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	if ca&64 != 0 {
		goto y
	}
	F = ea
z:
	k = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ca&1024 != 0 {
		goto A
	}
	aP = 25528700
	aQ = 78
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(uint32(aQ) >> 1)
	aS = aP + aR<<3
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if uint32(k) < uint32(aT) {
		goto C
	}
	aU = aT
D:
	if aU != 0 {
		goto E
	}
F:
	W = aT - k
G:
	el = base.B2i32(W < 0)
	if W < 0 {
		goto H
	}
	H = aP
I:
	if W < 0 {
		goto J
	}
	aX = aR
K:
	if aX != 0 {
		aP = H
		aQ = aX
		goto B
	}
	if H == 25529324 {
		X = 0
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if uint32(aY) < uint32(k) {
		goto L
	}
	aZ = k
M:
	if aZ != 0 {
		goto N
	}
l:
	cq = k - aY
O:
	X = base.B2i32(0 <= cq)
j:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(X)
	h = 1
	goto b
v:
	R = 1
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E == 0 {
		o = R
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b6&64 != 0 {
		goto P
	}
	s = dY
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if b6&1024 != 0 {
		goto R
	}
	az = 0
	if b7&2147483647 != 3 {
		o = az
		goto d
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if d6 != 104 {
		o = az
		goto d
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	switch d7 - 49 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		o = az
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(o)
	h = R
	goto b
u:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay&1024 != 0 {
		goto U
	}
	l = 0
	dN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b5 = dN & 2147483647
	if b5 == l {
		g = l
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ay&64 != 0 {
		goto V
	}
	n = dO
W:
	switch b5 - 4 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		g = l
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(g)
	h = 1
	goto b
t:
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	dp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b1&64 != 0 {
		goto Z
	}
	e = dp
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if b1&1024 != 0 {
		goto ab
	}
	j = 0
	if b2&2147483647 != 5 {
		d = j
		goto a
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch dv - 102 {
	case 0:
		goto ac
	default:
		d = j
	case 6:
		goto ad
	case 15:
		goto ae
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(d)
	h = 1
	goto b
s:
	bE = 1
	if l1 == bE {
		goto af
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+3))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bI)
	c3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c3
	i = c + 28
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if c4&4 != 0 {
		goto ag
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	if c5 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+3))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	cw = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+39)) = uint16(cw)
	*(*int64)(unsafe.Add(a, uint32(c)+31)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(B)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cv)
	if a6&255 != 0 {
		goto ai
	}
	if B != 0 {
		goto aj
	}
	ba = c + 30
ak:
	p = ba
al:
	if a5 != 0 {
		goto am
	}
	bc = p
an:
	bd = c + 28
	cz = bc - bd
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(cz)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	m.StepsLeft = b - 1
	Z = Fn10780(m, bd, I, c+12)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa == 7 {
		goto ao
	}
	be = 4
ap:
	bf = 0
	if bf < aa {
		goto aq
	}
	bg = bf
ar:
	switch bg - 1 {
	case 0, 2:
		goto as
	case 1:
		goto x
	case 3:
		goto at
	default:
	}
	bh = 0
	if aa <= bh {
		goto au
	}
	ab = bh
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 8589934591
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 8
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	if ab == bi {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if bj == 0 {
		goto e
	}
	bk = c + 44
	m.StepsLeft = b - 1
	ac = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, Z, bk, c+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	if ac == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < cA {
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cB == 0 {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cC + 1
	t = ac
	a2 = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 8537536
	J = 0
	cD = m.G0
	f = cD - 48
	m.G0 = f
	if 0|base.B2i32(t == J) != 0 {
		u = J
		goto f
	}
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if cE == 0 {
		u = J
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cF == 0 {
		u = J
		goto f
	}
	m.StepsLeft = b - 1
	cG = Fn1018(m, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bm = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cG
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bl
	cr = base.I64_extend_i32_u(t) | base.I64_extend_i32_u(bm)<<32
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cr
	ep = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ep
	*(*int64)(unsafe.Add(a, uint32(f))) = cr
	m.StepsLeft = b - 1
	Fn8650(m, f+36, f+8, f)
	a = m.M
	b = m.StepsLeft
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if cH == 1 {
		goto ax
	}
	m.StepsLeft = b - 1
	cJ = Fn8657(m, t, bm)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		bo = t
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if cL&1 != 0 {
		goto ay
	}
	bn = 0
az:
	u = bn
f:
	m.G0 = f + 48
	if u == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	cM = Fn1018(m, u)
	a = m.M
	b = m.StepsLeft
	a3 = base.I64_extend_i32_u(u) << 32
	cs = a2 | base.I64_extend_i32_u(cM)
aB:
	K = base.I32_wrap_i64(int64(uint64(a3) >> 32))
	y = base.I32_wrap_i64(cs)
	if y == 12 {
		goto aC
	}
aD:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cN != y {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad&1024 == 0 {
		goto aE
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ad&64 != 0 {
		goto aF
	}
	bt = cR
aG:
	ag = 0
	if y == ag {
		ak = ag
		goto n
	}
	ah = K
	ai = bt
	bu = y
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bv == bw {
		goto aI
	}
	ak = bv - bw
n:
	if ak != 0 {
		goto g
	}
o:
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(cS)
	bA = 0
aJ:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bB != 0 {
		goto aK
	}
	if v == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
k:
	bD = 1
	if bA == 0 {
		h = bD
		goto b
	}
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(cZ)
	h = bD
	goto b
ai:
	Y = c + 28
	if B != 0 {
		goto aL
	}
	a7 = 2
aM:
	cx = 45
	*(*uint8)(unsafe.Add(a, uint32(Y+a7))) = uint8(cx)
	if B != 0 {
		goto aN
	}
	a8 = 3
aO:
	*(*int32)(unsafe.Add(a, uint32(a8+Y))) = a6
	if B != 0 {
		goto aP
	}
	a9 = 7
aQ:
	p = a9 + Y
	goto al
aL:
	a7 = 3
	goto aM
aN:
	a8 = 4
	goto aO
aP:
	a9 = 8
	goto aQ
aj:
	ba = c + 31
	goto ak
am:
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(a5)
	cy = 45
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cy)
	if a4 != 0 {
		goto aR
	}
	bb = p + 3
aS:
	bc = bb
	goto an
aR:
	bb = p + 4
	goto aS
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = I
	goto b
ao:
	be = 2
	goto ap
aq:
	bg = be
	goto ar
au:
	ab = Z
	goto av
e:
	bA = 1
	goto aJ
m:
	u = bo
	goto f
ax:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bo = cI
	goto m
ay:
	bn = cK
	goto az
aA:
	a3 = 4294967296
	cs = a2
	goto aB
g:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cT == 0 {
		goto aT
	}
aU:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	cU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(cU)))
	if al == by {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if bz == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	am = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, al, bk, c+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	if am == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < cV {
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cW == 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cX + 1
	t = am
	a2 = a3
	goto aw
aC:
	eq = *(*int64)(unsafe.Add(a, uint32(K)))
	er = int64(*(*uint32)(unsafe.Add(a, uint32(K+8))))
	if eq^3270573672907961193|(er^1634953074) == 0 {
		goto g
	}
	goto aD
aE:
	if y == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ad&64 != 0 {
		goto aV
	}
	bp = cO
aW:
	bq = y
	ae = K
	af = bp
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cP != cQ {
		goto g
	}
	br = 1
	bs = bq - br
	if bs != 0 {
		bq = bs
		ae = ae + br
		af = af + 2
		goto aX
	}
	goto o
aV:
	bp = z + 8
	goto aW
aF:
	bt = z + 8
	goto aG
aI:
	aj = 1
	bx = bu - aj
	if bx != 0 {
		ah = ah + aj
		ai = ai + aj
		bu = bx
		goto aH
	}
	ak = ag
	goto n
aT:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 8589934591
	goto aU
aK:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(an == 0)|base.B2i32(an == 25542640) != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = cY
aZ:
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	goto k
aY:
	bC = bB
	goto aZ
af:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(c0)
	h = bE
	goto b
h:
	if w != 0 {
		goto a0
	}
a1:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if do == 0 {
		h = w
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b0 == c+52 {
		h = w
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	h = w
	goto b
ag:
	w = 1
	goto h
a2:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 103079215104
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0 | bJ
	ap = c + 52
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ap
	A = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if A != 0 {
		goto a3
	}
	L = ap
	q = ao
a4:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if aq&1024 != 0 {
		goto a5
	}
	de = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aq&64 != 0 {
		goto a6
	}
	ar = de
a7:
	if ar != 0 {
		goto a8
	}
	N = 2
a9:
	if L != 0 {
		goto ba
	}
	as = 1
bb:
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(D) <= 15 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn320(m, N, D, as, D)
	a = m.M
	b = m.StepsLeft
p:
	w = 1
	goto h
a3:
	if 25 <= uint32(A) {
		goto bd
	}
	bK = ap
	bL = 0
be:
	if A != 0 {
		goto bf
	}
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c9 + A
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	if da == 0 {
		goto a2
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	L = dc
	q = db
	goto a4
bd:
	m.StepsLeft = b - 1
	c6 = Fn5970(m, c+36, A)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		c7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
		c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
		bK = c8
		bL = c7
		goto be
	}
	w = 0
	goto h
bf:
	base.MemoryFill(m, bK+bL, int32(0), A)
	goto bg
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bM != 0 {
		goto bh
	}
bi:
	w = 1
	goto h
bh:
	dd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aq&64 != 0 {
		goto bj
	}
	bN = dd
bk:
	base.MemoryCopy(m, L, bN, bM)
	goto bi
bj:
	bN = q + 8
	goto bk
a6:
	ar = q + 8
	goto a7
a8:
	N = ar
	goto a9
ba:
	as = L
	goto bb
bc:
	if D == 0 {
		goto p
	}
	at = N
	au = as
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(df)
	bO = at + 2
	if uint32(bO) < uint32(N+D<<1) {
		at = bO
		au = au + 1
		goto bl
	}
	goto p
a0:
	dg = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+23)) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(c)+15)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c2)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(C)
	if bH&255 != 0 {
		goto bm
	}
	if C != 0 {
		goto bn
	}
	bS = c + 14
bo:
	r = bS
bp:
	if bG != 0 {
		goto bq
	}
	bU = r
br:
	bV = bU - (c + 12)
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(bV)
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if bW&1024 != 0 {
		goto bs
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if dk == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aw = dl
	bY = c + 44
bt:
	if aw != 0 {
		goto bu
	}
	bZ = 1
bv:
	dm = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.StepsLeft = b - 1
	dn = Fn291(m, c+12, bV&255, bZ, dm)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(dn)
	goto a1
bm:
	av = c + 12
	if C != 0 {
		goto bw
	}
	bP = 2
bx:
	dh = 45
	*(*uint8)(unsafe.Add(a, uint32(av+bP))) = uint8(dh)
	if C != 0 {
		goto by
	}
	bQ = 3
bz:
	*(*int32)(unsafe.Add(a, uint32(bQ+av))) = bH
	if C != 0 {
		goto bA
	}
	bR = 7
bB:
	r = bR + av
	goto bp
bw:
	bP = 3
	goto bx
by:
	bQ = 4
	goto bz
bA:
	bR = 8
	goto bB
bn:
	bS = c + 15
	goto bo
bq:
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(bF)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bG)
	di = 45
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(di)
	if bF != 0 {
		goto bC
	}
	bT = r + 3
bD:
	bU = bT
	goto br
bC:
	bT = r + 4
	goto bD
bs:
	dj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if bW&64 != 0 {
		goto bE
	}
	bX = dj
bF:
	aw = bX
	bY = O + 4
	goto bt
bE:
	bX = O + 8
	goto bF
bu:
	bZ = aw
	goto bv
Z:
	e = P + 8
	goto aa
ab:
	if b2 == 5 {
		goto bG
	}
bH:
	d = 0
	goto a
bG:
	ax = 1
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = e + 4
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dq^1936482662|(dr^101) == 0 {
		d = ax
		goto a
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	b4 = ds ^ 114
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4|(dt^1702326124) == 0 {
		d = ax
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4|(du^1701867637) == 0 {
		d = ax
		goto a
	}
	goto bH
ae:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if dE != 112 {
		d = j
		goto a
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dF != 112 {
		d = j
		goto a
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if dG != 101 {
		d = j
		goto a
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	d = base.B2i32(dH == 114)
	goto a
ad:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if dA != 111 {
		d = j
		goto a
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dB != 119 {
		d = j
		goto a
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if dC != 101 {
		d = j
		goto a
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if dD != 114 {
		d = j
		goto a
	}
	d = 1
	goto a
ac:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if dw != 97 {
		d = j
		goto a
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dx != 108 {
		d = j
		goto a
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if dy != 115 {
		d = j
		goto a
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if dz != 101 {
		d = j
		goto a
	}
	d = 1
	goto a
U:
	dI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ay&64 != 0 {
		goto bI
	}
	Q = dI
bJ:
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	switch dJ - 4 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
q:
	g = 0
	goto c
bI:
	Q = x + 8
	goto bJ
bK:
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dM != 1702195828 {
		goto q
	}
	g = 1
	goto c
bL:
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Q+4))))
	if dK^1936482662|(dL^101) != 0 {
		goto q
	}
	g = 1
	goto c
V:
	n = x + 8
	goto W
Y:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if dT != 102 {
		g = l
		goto c
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if dU != 97 {
		g = l
		goto c
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if dV != 108 {
		g = l
		goto c
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if dW != 115 {
		g = l
		goto c
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	g = base.B2i32(dX == 101)
	goto c
X:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if dP != 116 {
		g = l
		goto c
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if dQ != 114 {
		g = l
		goto c
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if dR != 117 {
		g = l
		goto c
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	g = base.B2i32(dS == 101)
	goto c
P:
	s = E + 8
	goto Q
R:
	if b7 == 3 {
		goto bM
	}
bN:
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(d5)
	h = R
	goto b
bM:
	S = 1
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	b8 = dZ ^ 12648
	T = s + 2
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b8|(d0^49) == 0 {
		o = S
		goto d
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d1^50|b8 == 0 {
		o = S
		goto d
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	b9 = d2 ^ 12904
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b9|(d3^51) == 0 {
		o = S
		goto d
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d4^52|b9 == 0 {
		o = S
		goto d
	}
	goto bN
T:
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	o = base.B2i32(uint32((d9-51)&65535) < 2)
	goto d
S:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(base.B2i32(uint32((d8-49)&65535) < 2))
	h = R
	goto b
y:
	F = U + 8
	goto z
A:
	aA = 25528076
	aB = 78
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(uint32(aB) >> 1)
	aD = aA + aC<<3
	aE = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if uint32(k) < uint32(aE) {
		goto bP
	}
	aF = aE
bQ:
	if aF != 0 {
		goto bR
	}
bS:
	V = aE - k
bT:
	ee = base.B2i32(V < 0)
	if V < 0 {
		goto bU
	}
	G = aA
bV:
	if V < 0 {
		goto bW
	}
	aJ = aC
bX:
	if aJ != 0 {
		aA = G
		aB = aJ
		goto bO
	}
	if G == 25528700 {
		X = 0
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if uint32(aK) < uint32(k) {
		goto bY
	}
	aL = k
bZ:
	if aL != 0 {
		goto b0
	}
b1:
	ch = k - aK
b2:
	X = base.B2i32(0 <= ch)
	goto j
bP:
	aF = k
	goto bQ
bR:
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	aG = eb
	aH = F
	cb = aF
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	ed = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	cc = ec - ed
	if cc != 0 {
		V = cc
		goto bT
	}
	aI = 1
	cd = cb - aI
	if cd != 0 {
		aG = aG + aI
		aH = aH + aI
		cb = cd
		goto b3
	}
	goto bS
bU:
	G = aD + 8
	goto bV
bW:
	aJ = aB + (aC ^ -1)
	goto bX
bY:
	aL = aK
	goto bZ
b0:
	ef = *(*int32)(unsafe.Add(a, uint32(G)))
	aM = F
	aN = ef
	ce = aL
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	cf = eg - eh
	if cf != 0 {
		ch = cf
		goto b2
	}
	aO = 1
	cg = ce - aO
	if cg != 0 {
		aM = aM + aO
		aN = aN + aO
		ce = cg
		goto b4
	}
	goto b1
C:
	aU = k
	goto D
E:
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	aV = ei
	aW = F
	ci = aU
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	cj = ej - ek
	if cj != 0 {
		W = cj
		goto G
	}
	ck = 1
	cl = ci - ck
	if cl != 0 {
		aV = aV + ck
		aW = aW + 2
		ci = cl
		goto b5
	}
	goto F
H:
	H = aS + 8
	goto I
J:
	aX = aQ + (aR ^ -1)
	goto K
L:
	aZ = aY
	goto M
N:
	em = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = F
	a1 = em
	cm = aZ
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	eo = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	cn = en - eo
	if cn != 0 {
		cq = cn
		goto O
	}
	co = 1
	cp = cm - co
	if cp != 0 {
		a0 = a0 + 2
		a1 = a1 + co
		cm = cp
		goto b6
	}
	goto l
	goto l
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aj, bU, b, bV, bW, ay, bX, bY, bZ, b0, az, o, b1, b2, b3, b4 int32
	var O, aA, aB, P, b5, b6, b7, b8, aC, aD, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, aE, ck, cl, cm, cn, aF, aG, Q, co, cp, cq int32
	var cr, aH, aI, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aJ, cD int32
	var cE, cF, cG, aK, aL, R, cH, cI, cJ, cK, aM, aN, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, aO, cW, cX, cY, cZ, aP, aQ, S, c0 int32
	var c1, c2, c3, aR, aS, c4, c5, c6, c7, c8, c9, da, db, dc, dd, aT int32
	var de, df, j, dg, dh, di, d, aU, ak, aV, dj, T, al, aW, aX, aY int32
	var dk, dl, aZ, dm, dn, do, dp, k, a0, a1, dq, a2, dr, ds, dt, l int32
	var a3, a4, du, a5, dv, dw, dx, n, a6, a7, dy, a8, dz, dA, U, a9 int32
	var ba, V, bb, bc, C, bd, be, p, D, f, bf, dB, dC, am, dD, dE int32
	var dF, u, dG, dH, an, E, bg, bh, F, g, bi, dI, dJ, ao, dK, dL int32
	var dM, v, dN, dO, bj, dP, bk, dQ, bl, W, G, bm, X, H, h, bn int32
	var dR, dS, ap, dT, dU, dV, w, I, bo, Y, J, i, bp, dW, dX, aq int32
	var dY, dZ, d0, x, bq, d1, ar, br, K, bs, bt, bu, as, bv, d2, Z int32
	var at, bw, bx, by, d3, d4, bz, d5, L, N, bA, bB, bC, bD, bE, au int32
	var bF, bG, bH, bI, e, d6, d7, av, d8, d9, aw, ea, eb, ax, ec, ed int32
	var bJ int32
	var ee, ef, eg, eh, ei, ej, ek, el, bK, aa, em, bL, en, eo, q, bM int64
	var ab, ac, r, bN, ad, ae, s, bO, af, ag, t, bP, ah, ai, ep, eq int64
	var bQ, er, y, bR, es, z, bS, et, A, bT, eu, B float64
	aj = 0
	bU = m.G0
	b = bU - 160
	m.G0 = b
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(aj)
	ay = b + 128
	m.StepsLeft = c - 1
	bX = Fn7683(m, l0, l2, bW+1140, 1, 21, ay)
	a = m.M
	c = m.StepsLeft
	if bX != 0 {
		goto r
	}
	bJ = aj
s:
	m.G0 = b + 160
	m.StepsLeft = c
	return bJ
r:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	az = b + 112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = az
	o = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[39])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+1136))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ee | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 96
	O = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	aA = b + 104
	aB = b + 136
	P = b + 120
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if aC != 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	b9 = Fn6978(m, l0, l2, aB, aA, P)
	a = m.M
	c = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if b9 != 0 {
		goto j
	}
	ax = 0
k:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	bJ = ax
	goto s
j:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aE = b + 96
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 128
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ef | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	aF = b + 88
	aG = b + 136
	Q = b + 104
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aH = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	if aH != 0 {
		goto v
	}
w:
	m.StepsLeft = c - 1
	cs = Fn6978(m, l0, l2, aG, aF, Q)
	a = m.M
	c = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if cs != 0 {
		goto l
	}
	aw = 0
m:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	ax = aw
	goto k
x:
	m.StepsLeft = c - 1
	ce = m.T0[aD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aB, aA, P)
	a = m.M
	c = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	if ce != 0 {
		goto j
	}
	ax = 0
	goto k
t:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if aD != 0 {
		goto x
	}
	goto u
l:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aJ = b + 80
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[39])))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+1144))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 128
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eg | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	aK = b + 72
	aL = b + 136
	R = b + 88
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aM = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if aM != 0 {
		goto y
	}
z:
	m.StepsLeft = c - 1
	cL = Fn6978(m, l0, l2, aL, aK, R)
	a = m.M
	c = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if cL != 0 {
		goto n
	}
	av = 0
o:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	aw = av
	goto m
A:
	m.StepsLeft = c - 1
	cx = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aG, aF, Q)
	a = m.M
	c = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if cx != 0 {
		goto l
	}
	aw = 0
	goto m
v:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if aI != 0 {
		goto A
	}
	goto w
n:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aO = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[39])))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 128
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eh | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	aP = b + 152
	aQ = b + 136
	S = b + 72
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aR = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if aR != 0 {
		goto B
	}
C:
	m.StepsLeft = c - 1
	c4 = Fn6978(m, l0, l2, aQ, aP, S)
	a = m.M
	c = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c4 != 0 {
		goto p
	}
	e = 0
a:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	av = e
	goto o
D:
	m.StepsLeft = c - 1
	cQ = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aL, aK, R)
	a = m.M
	c = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cQ != 0 {
		goto n
	}
	av = 0
	goto o
y:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN != 0 {
		goto D
	}
	goto z
p:
	if bZ != 0 {
		goto E
	}
	aT = 1
F:
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(aT)
	de = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[39])))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(j)
	m.StepsLeft = c - 1
	dg = Fn7683(m, l0, l2, df+1592, 1, 5000, b+128)
	a = m.M
	c = m.StepsLeft
	if dg == j {
		e = j
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if di != 0 {
		goto G
	}
	d = 1
H:
	if d <= 99 {
		goto I
	}
	if d <= 999 {
		goto J
	}
	if d <= 2499 {
		goto K
	}
	if base.B2i32(d == 2500)|base.B2i32(d == 5000) != 0 {
		goto b
	}
g:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	ak = b + 128
	aV = b + 139
	if aU <= d {
		goto L
	}
	dj = 45
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(dj)
	T = 0 - d
	al = b + 129
M:
	aW = aV - al
	if aW <= 9 {
		goto N
	}
O:
	m.StepsLeft = c - 1
	dl = Fn622(m, al, T)
	a = m.M
	c = m.StepsLeft
	aZ = dl
P:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = 8413265
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
	e = j
	goto a
Q:
	m.StepsLeft = c - 1
	c9 = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, aQ, aP, S)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+144))
	db = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	if c9 != 0 {
		goto p
	}
	e = 0
	goto a
B:
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS != 0 {
		goto Q
	}
	goto C
E:
	aT = bY
	goto F
b:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[39])))
	dp = m.G0
	k = dp - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 25530060
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 9
	ei = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ei
	m.StepsLeft = c - 1
	a0 = Fn7685(m, l0, l2, do+1596, k+8, 540, k+28)
	a = m.M
	c = m.StepsLeft
	if a0 != 0 {
		goto R
	}
S:
	m.G0 = k + 32
	if a0 == 0 {
		e = j
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[39])))
	dt = m.G0
	l = dt - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 25530144
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 3
	ej = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ej
	m.StepsLeft = c - 1
	a3 = Fn7685(m, l0, l2, ds+1600, l+8, 540, l+28)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		goto T
	}
U:
	m.G0 = l + 32
	if a3 == 0 {
		e = j
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[39])))
	dx = m.G0
	n = dx - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 25530172
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 2
	ek = *(*int64)(unsafe.Add(a, uint32(n)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ek
	m.StepsLeft = c - 1
	a6 = Fn7685(m, l0, l2, dw+1852, n+8, 540, n+28)
	a = m.M
	c = m.StepsLeft
	if a6 != 0 {
		goto V
	}
W:
	m.G0 = n + 32
	if a6 == 0 {
		e = j
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(d)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(dA)
	el = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	bK = 32
	aa = -523986010112
	em = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bL = -4294967296
	U = base.B2i32(el<<(uint(bK)%64) != aa) | base.B2i32(em&bL != aa)
	en = int64(*(*uint32)(unsafe.Add(a, uint32(b)+124)))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a9 = base.B2i32(en<<(uint(bK)%64) == aa) & base.B2i32(eo&bL == aa)
	ba = U | a9&base.B2i32(l5 == 3)
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V|U == 0 {
		goto X
	}
	bb = 0
	bc = base.B2i32(ba == bb) | base.B2i32(V != bb)
	if U != 0 {
		goto Y
	}
	dP = 5377
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(dP)
	if bc != 0 {
		goto i
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+3)) = 33619968
	bk = 1
	bD = bk
	bE = bk
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bD
	au = 1
	if d == au {
		e = au
		goto a
	}
	bF = 0
	if base.B2i32(V == bF)&(U^-1) == bF {
		goto ab
	}
	if bE != 0 {
		e = au
		goto a
	}
	bI = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 550, bI, 1)
	a = m.M
	c = m.StepsLeft
	e = bI
	goto a
G:
	d = dh
	goto H
I:
	switch d - 1 {
	case 0, 1, 4, 9, 19, 24, 49:
		goto b
	default:
		goto g
	}
J:
	if d <= 249 {
		goto ac
	}
	if base.B2i32(d == 250)|base.B2i32(d == 500) != 0 {
		goto b
	}
	goto g
ac:
	if base.B2i32(d == 100)|base.B2i32(d == 200) != 0 {
		goto b
	}
	goto g
K:
	if d == 1000 {
		goto b
	}
	if d != 2000 {
		goto g
	}
	goto b
L:
	T = d
	al = ak
	goto M
N:
	aX = 1
	aY = int32(uint32((32-base.I32_clz(T|aX))*1233) >> 12)
	dk = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[42])))
	if aW < aY-base.B2i32(uint32(T) < uint32(dk))+aX {
		aZ = aV
		goto P
	}
	goto O
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if uint32(a1) <= 8 {
		goto ad
	}
	a2 = 6
ae:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = a2
	goto S
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[41])))
	a2 = dq
	goto ae
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if uint32(a4) <= 2 {
		goto af
	}
	a5 = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = a5
	goto U
af:
	du = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[43])))
	a5 = du
	goto ag
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(a7) <= 1 {
		goto ah
	}
	a8 = 0
ai:
	*(*uint8)(unsafe.Add(a, uint32(b+55))) = uint8(a8)
	goto W
ah:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[44]))))
	a8 = dy
	goto ai
q:
	bC = 255
	bD = V
	bE = base.B2i32(bA&bC == bB&bC)
	goto aa
i:
	if d == 1 {
		goto aj
	}
	W = l3
ak:
	if a9 != 0 {
		L = l3
		N = W
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	G = 0
	bm = 100
	X = b + 144
	H = m.G0
	h = H + -64
	m.G0 = h
	s = *(*int64)(unsafe.Add(a, uint32(P)))
	bO = s & -4294967296
	if bO != -541165879296 {
		goto al
	}
	ap = base.I32_wrap_i64(s)
	if base.B2i32(G <= ap)&base.B2i32(ap <= bm) == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(X))) = s&4294967295 | 4294967296
an:
	w = 1
c:
	m.G0 = h - -64
	if w == 0 {
		e = j
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	I = 0
	bo = 100
	Y = b + 40
	J = m.G0
	i = J + -64
	m.G0 = i
	t = *(*int64)(unsafe.Add(a, uint32(Q)))
	bP = t & -4294967296
	if bP != -541165879296 {
		goto ao
	}
	aq = base.I32_wrap_i64(t)
	if base.B2i32(I <= aq)&base.B2i32(aq <= bo) == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = t&4294967295 | 4294967296
aq:
	x = 1
d:
	m.G0 = i - -64
	if x == 0 {
		e = j
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if d1 == 0 {
		goto ar
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bq == 0 {
		goto as
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K <= bt {
		L = K
		N = bt
		goto h
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	as = b + 128
	bv = b + 139
	if bu <= d {
		goto at
	}
	d2 = 45
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(d2)
	Z = 0 - d
	at = b + 129
au:
	bw = bv - at
	if bw <= 9 {
		goto av
	}
aw:
	m.StepsLeft = c - 1
	d4 = Fn622(m, at, Z)
	a = m.M
	c = m.StepsLeft
	bz = d4
ax:
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(d5)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	m.StepsLeft = c - 1
	Fn11038(m, l0, 535, b+32, 1)
	a = m.M
	c = m.StepsLeft
	e = j
	goto a
ay:
	dQ = 65535
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(dQ)
	bl = 255
	bA = bl
	bB = bl
	goto q
X:
	if ba == 0 {
		goto i
	}
	goto Z
Y:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(C)
	bd = 1
	be = 21
	p = b + 128
	D = m.G0
	f = D + -64
	m.G0 = f
	q = *(*int64)(unsafe.Add(a, uint32(R)))
	bM = q & -4294967296
	if bM != -541165879296 {
		goto az
	}
	am = base.I32_wrap_i64(q)
	if base.B2i32(bd <= am)&base.B2i32(am <= be) == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = q&4294967295 | 4294967296
aB:
	u = 1
e:
	m.G0 = f - -64
	if u == 0 {
		e = j
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if dH != 0 {
		goto aC
	}
	an = 1
aD:
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(an)
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(E)
	bg = base.I32_extend8_s(an)
	bh = 21
	F = m.G0
	g = F + -64
	m.G0 = g
	r = *(*int64)(unsafe.Add(a, uint32(S)))
	bN = r & -4294967296
	if bN != -541165879296 {
		goto aE
	}
	ao = base.I32_wrap_i64(r)
	if base.B2i32(bg <= ao)&base.B2i32(ao <= bh) == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = r&4294967295 | 4294967296
aG:
	v = 1
f:
	m.G0 = g - -64
	if v == 0 {
		e = j
		goto a
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if dO != 0 {
		goto aH
	}
	bj = 21
aI:
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(bj)
	if bc == 0 {
		goto ay
	}
	goto i
aJ:
	if uint64(q) <= 18446743536838639615 {
		goto aK
	}
	m.StepsLeft = c - 1
	dE = Fn1672(m, l0, R, D+-40)
	a = m.M
	c = m.StepsLeft
	if dE == 0 {
		u = C
		goto e
	}
	er = *(*float64)(unsafe.Add(a, uint32(f)+24))
	y = er
aL:
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(y)&9223372036854775807))|base.F64_lt(y, base.F64_convert_i32_s(bd))|base.F64_gt(y, base.F64_convert_i32_s(be)) != 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(base.F64_floor(y))) | 4294967296
	goto aB
az:
	if bM != -523986010112 {
		goto aJ
	}
	bf = 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dB == 0 {
		u = bf
		goto e
	}
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(dC)
	u = bf
	goto e
aA:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ab
	m.StepsLeft = c - 1
	dD = Fn1788(m, D+-32, base.F64_convert_i32_s(am), 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dD
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, D+-48)
	a = m.M
	c = m.StepsLeft
	u = C
	goto e
aK:
	if uint64(q) < 18446743528248705024 {
		goto aN
	}
	bQ = base.F64_convert_i32_s(base.I32_wrap_i64(q))
aO:
	y = bQ
	goto aL
aN:
	bQ = base.F64_reinterpret_i64(q)
	goto aO
aM:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ac
	m.StepsLeft = c - 1
	dF = Fn1788(m, D+-32, y, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, f)
	a = m.M
	c = m.StepsLeft
	u = C
	goto e
aC:
	an = dG
	goto aD
aP:
	if uint64(r) <= 18446743536838639615 {
		goto aQ
	}
	m.StepsLeft = c - 1
	dL = Fn1672(m, l0, S, F+-40)
	a = m.M
	c = m.StepsLeft
	if dL == 0 {
		v = E
		goto f
	}
	es = *(*float64)(unsafe.Add(a, uint32(g)+24))
	z = es
aR:
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(z)&9223372036854775807))|base.F64_lt(z, base.F64_convert_i32_s(bg))|base.F64_gt(z, base.F64_convert_i32_s(bh)) != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(base.F64_floor(z))) | 4294967296
	goto aG
aE:
	if bN != -523986010112 {
		goto aP
	}
	bi = 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dI == 0 {
		v = bi
		goto f
	}
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(dJ)
	v = bi
	goto f
aF:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ad
	m.StepsLeft = c - 1
	dK = Fn1788(m, F+-32, base.F64_convert_i32_s(ao), 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dK
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, F+-48)
	a = m.M
	c = m.StepsLeft
	v = E
	goto f
aQ:
	if uint64(r) < 18446743528248705024 {
		goto aT
	}
	bR = base.F64_convert_i32_s(base.I32_wrap_i64(r))
aU:
	z = bR
	goto aR
aT:
	bR = base.F64_reinterpret_i64(r)
	goto aU
aS:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ae
	m.StepsLeft = c - 1
	dM = Fn1788(m, F+-32, z, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, g)
	a = m.M
	c = m.StepsLeft
	v = E
	goto f
aH:
	bj = dN
	goto aI
aj:
	W = l4
	goto ak
h:
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(L)
	bA = L
	bB = N
	goto q
aV:
	if uint64(s) <= 18446743536838639615 {
		goto aW
	}
	m.StepsLeft = c - 1
	dU = Fn1672(m, l0, P, H+-40)
	a = m.M
	c = m.StepsLeft
	if dU == 0 {
		w = G
		goto c
	}
	et = *(*float64)(unsafe.Add(a, uint32(h)+24))
	A = et
aX:
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(A)&9223372036854775807))|base.F64_lt(A, base.F64_convert_i32_s(G))|base.F64_gt(A, base.F64_convert_i32_s(bm)) != 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(X))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(base.F64_floor(A))) | 4294967296
	goto an
al:
	if bO != -523986010112 {
		goto aV
	}
	bn = 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if dR == 0 {
		w = bn
		goto c
	}
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(dS)
	w = bn
	goto c
am:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = af
	m.StepsLeft = c - 1
	dT = Fn1788(m, H+-32, base.F64_convert_i32_s(ap), 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dT
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, H+-48)
	a = m.M
	c = m.StepsLeft
	w = G
	goto c
aW:
	if uint64(s) < 18446743528248705024 {
		goto aZ
	}
	bS = base.F64_convert_i32_s(base.I32_wrap_i64(s))
a0:
	A = bS
	goto aX
aZ:
	bS = base.F64_reinterpret_i64(s)
	goto a0
aY:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ag
	m.StepsLeft = c - 1
	dV = Fn1788(m, H+-32, A, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = dV
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, h)
	a = m.M
	c = m.StepsLeft
	w = G
	goto c
a1:
	if uint64(t) <= 18446743536838639615 {
		goto a2
	}
	m.StepsLeft = c - 1
	dZ = Fn1672(m, l0, Q, J+-40)
	a = m.M
	c = m.StepsLeft
	if dZ == 0 {
		x = I
		goto d
	}
	eu = *(*float64)(unsafe.Add(a, uint32(i)+24))
	B = eu
a3:
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(B)&9223372036854775807))|base.F64_lt(B, base.F64_convert_i32_s(I))|base.F64_gt(B, base.F64_convert_i32_s(bo)) != 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(base.F64_floor(B))) | 4294967296
	goto aq
ao:
	if bP != -523986010112 {
		goto a1
	}
	bp = 1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if dW == 0 {
		x = bp
		goto d
	}
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+4)) = uint8(dX)
	x = bp
	goto d
ap:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = ah
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ah
	m.StepsLeft = c - 1
	dY = Fn1788(m, J+-32, base.F64_convert_i32_s(aq), 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dY
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, J+-48)
	a = m.M
	c = m.StepsLeft
	x = I
	goto d
a2:
	if uint64(t) < 18446743528248705024 {
		goto a5
	}
	bT = base.F64_convert_i32_s(base.I32_wrap_i64(t))
a6:
	B = bT
	goto a3
a5:
	bT = base.F64_reinterpret_i64(t)
	goto a6
a4:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ai
	m.StepsLeft = c - 1
	d0 = Fn1788(m, J+-32, B, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = d0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 535, i)
	a = m.M
	c = m.StepsLeft
	x = I
	goto d
a7:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if bq == 0 {
		goto a7
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ar < l3 {
		goto a8
	}
	br = l3
a9:
	L = br
	N = ar
	goto h
a8:
	br = ar
	goto a9
as:
	if K < W {
		goto ba
	}
	bs = K
bb:
	L = K
	N = bs
	goto h
ba:
	bs = W
	goto bb
at:
	Z = d
	at = as
	goto au
av:
	bx = 1
	by = int32(uint32((32-base.I32_clz(Z|bx))*1233) >> 12)
	d3 = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[42])))
	if bw < by-base.B2i32(uint32(Z) < uint32(d3))+bx {
		bz = bv
		goto ax
	}
	goto aw
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8413265
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	if ep<<32 == -523986010112 {
		goto bc
	}
	bG = 8433897
bd:
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	if eq<<32 != -523986010112 {
		goto be
	}
	bH = bG
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH
	m.StepsLeft = c - 1
	Fn11038(m, l0, 549, b+16, 1)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto a
bc:
	bG = 8395434
	goto bd
be:
	bH = 8433922
	goto bf
}
func Fn8147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, br, b, g, x, bs, bt, bu, bv, ae, j, af, bw, ag, bx, by int32
	var bz, bA, bB, bC, f, J, bD, ah, bE, ai, aj, bF, bG, ak, al, bH int32
	var bI, k, h, bJ, bK, bL, K, L, bM, y, bN, bO, bP, bQ, am, bR int32
	var an, ao, bS, bT, bU, bV, ap, aq, z, N, bW, O, A, bX, bY, ar int32
	var bZ, i, b0, as, b1, at, au, P, b2, b3, b4, b5, av, b6, aw, Q int32
	var R, b7, ax, ay, az, b8, d, B, b9, ca, S, aA, aB, r, cb, aC int32
	var s, aD, aE, aF, aG, T, cc, aH, aI, aJ, U, cd, e, V, t, aK int32
	var ce, aL, cf, cg, W, aM, ch, aN, aO, aP, l, aQ, ci, aR, cj, ck int32
	var X, cl, Y, cm, aS, C, cn, co, aT, aU, aV, cp, u, aW, cq, cr int32
	var aX, cs, aY, ct, aZ, a0, a1, cu, cv, cw, cx, a2, D, a3, a4, a5 int32
	var cy, cz, cA, cB, Z, cC, a6, aa, cD, cE, a7, cF, cG, a8, a9, cH int32
	var cI, ba, bb, v, cJ, cK, bc, cL, cM, cN, cO, bd, E, cP, cQ, be int32
	var cR, cS, bf, F, cT, cU, bg, cV, cW, G int32
	var ab, bh, cX, bi, bj, cY, H, n, bk, bl, ac, cZ, c0, c1, o, p int64
	var c2, c3, bm, bn, bo, bp, ad, c4, bq, c5, I, q int64
	w = 0
	br = m.G0
	b = br - 288
	m.G0 = b
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	bh = ab & -4294967296
	if bh != -489626271744 {
		goto t
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+156)) = uint32(ab)
	R = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 148
	ay = b + 136
	az = b + 128
	b8 = m.G0
	d = b8 - 192
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+156)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b9&16 != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	S = Fn5955(m, B, l0)
	a = m.M
	c = m.StepsLeft
	aA = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = S
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 144
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = aB
	if S != 0 {
		r = S
		goto j
	}
	aT = 0
	aU = aB
	aV = aA
v:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	m.G0 = d + 192
	if aT == 0 {
		bc = w
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 96 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25524824
	u = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	aW = b + 112
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cq == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	cr = Fn7777(m, l0, az, aW)
	a = m.M
	c = m.StepsLeft
	if cr != 0 {
		goto k
	}
	v = w
c:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	bc = v
w:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	G = bc
h:
	m.G0 = b + 288
	m.StepsLeft = c
	return G
l:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = bg
	goto h
d:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	bg = F
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	F = y
	goto d
n:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	bg = be
	goto l
e:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	be = E
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	E = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	v = 0
	goto c
q:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	v = a9
	goto c
b:
	a8 = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 759, a8, 1)
	a = m.M
	c = m.StepsLeft
	a9 = a8
	goto q
f:
	Z = b + 72
	cC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cC
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(Z))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25536196
	a6 = 0
	aa = b + 176
	base.MemoryFill(m, aa, a6, int32(112))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | 4
	I = -1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u
	m.StepsLeft = c - 1
	cD = Fn7794(m, l0, b+88, Z, 2, aa)
	a = m.M
	c = m.StepsLeft
	if cD != 0 {
		goto x
	}
	a7 = a6
y:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	a9 = a7
	goto q
z:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if 14 <= cB {
		goto b
	}
	goto f
A:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	E = P
	goto e
t:
	if bh == -498216206336 {
		goto B
	}
	aw = 0
	m.StepsLeft = c - 1
	Q = Fn6416(m, l0, aw, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if Q == aw {
		G = w
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	G = w
	goto h
B:
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	x = base.I32_wrap_i64(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 25540512 {
		goto C
	}
	ae = b + 156
	j = x
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if bw&48 != 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bx != 25437567 {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+672))
	bA = *(*int32)(unsafe.Add(a, uint32(af)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bz == bB {
		goto G
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if bC != 0 {
		k = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if f == 0 {
		k = f
		goto a
	}
	J = f & -1048576
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if bD != 0 {
		k = f
		goto a
	}
	ah = J - -64
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(f)>>6)&16380-256)))))
	ai = int32(uint32(f) >> 3)
	if int32(uint32(bE)>>(uint(ai)%32))&1 != 0 {
		k = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)+32))
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if bF != 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if bG == 1 {
		k = f
		goto a
	}
	ak = 1
	al = ai&131071 + ak
	bH = 0
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(al)>>3)&32764-256)))))
	if int32(uint32(bI)>>(uint(al)%32))&ak == bH {
		k = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	k = f
a:
	h = k
g:
	if h != 0 {
		goto I
	}
J:
	if h == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL != 25540512 {
		goto r
	}
	K = h
K:
	L = *(*int32)(unsafe.Add(a, uint32(K+16)))
	cX = *(*int64)(unsafe.Add(a, uint32(K+24)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	y = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.StepsLeft = c - 1
	bP = Fn1079(m, bO, l0, b+176)
	a = m.M
	c = m.StepsLeft
	if bP == y {
		F = y
		goto d
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	bj = bi & -4294967296
	if bj != -523986010112 {
		goto L
	}
M:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = L & 255
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = int32(uint32(L)>>8) & 15
	*(*int32)(unsafe.Add(a, uint32(l3))) = L >> 12
	F = 1
	goto d
r:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + ap | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	aq = l0 + ap
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	z = 0
	N = b + 72
	m.StepsLeft = c - 1
	bW = Fn7780(m, l0, ae, N)
	a = m.M
	c = m.StepsLeft
	if bW == z {
		be = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25536196
	O = b + 176
	A = 0
	base.MemoryFill(m, O, A, int32(112))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | 4
	H = -1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	m.StepsLeft = c - 1
	bY = Fn7820(m, l0, N, ae, 8577, A, A, O)
	a = m.M
	c = m.StepsLeft
	if bY == A {
		E = z
		goto e
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	bl = bk & -4294967296
	if bl != -523986010112 {
		goto N
	}
	av = z
O:
	m.StepsLeft = c - 1
	b6 = Fn7805(m, l0, N, O, av, l3)
	a = m.M
	c = m.StepsLeft
	E = b6
	goto e
C:
	K = x
	goto K
E:
	h = j
	goto g
F:
	h = j
	goto g
G:
	h = j
	goto g
H:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	h = f
	goto g
I:
	if j != h {
		j = h
		goto D
	}
	goto J
L:
	if bj != -498216206336 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	an = base.I32_wrap_i64(bi)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	if an == 0 {
		bf = ao
		goto m
	}
	m.StepsLeft = c - 1
	bS = Fn8036(m, l0, b - -64, b+96)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bS == 0 {
		F = y
		goto d
	}
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	m.StepsLeft = c - 1
	bQ = Fn6542(m, l0, l2, b+96)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if am != 0 {
		goto Q
	}
R:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = bR
	goto m
Q:
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
	goto R
N:
	if bl != -498216206336 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	at = base.I32_wrap_i64(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	if at == 0 {
		bd = au
		goto o
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	m.StepsLeft = c - 1
	b2 = Fn8036(m, l0, b+104, b+136)
	a = m.M
	c = m.StepsLeft
	if b2 == P {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	av = b3
	goto O
S:
	ar = 0
	bZ = m.G0
	i = bZ - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ar
	m.StepsLeft = c - 1
	b0 = Fn6542(m, l0, l2, i+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(i))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, i)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ar
	if as != 0 {
		goto T
	}
U:
	m.G0 = i + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = b1
	goto o
T:
	m.StepsLeft = c - 1
	Fn1062(m, as)
	a = m.M
	c = m.StepsLeft
	goto U
j:
	cb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if aC&64 != 0 {
		goto V
	}
	s = cb
W:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aC&1024 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aD
	if s != 0 {
		goto Y
	}
	aF = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = aF
	m.StepsLeft = c - 1
	Fn8256(m, d+44, d+156)
	a = m.M
	c = m.StepsLeft
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if aG != 0 {
		goto ab
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ac = *(*int64)(unsafe.Add(a, uint32(d)+48))
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = c1
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = T
	if T == 2147483647 {
		goto ac
	}
ad:
	if base.I32_wrap_i64(ac) == 0 {
		goto ae
	}
af:
	if uint64(ac) <= 4294967295 {
		goto ag
	}
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+132))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if aI == 60 {
		goto ai
	}
	aJ = aI
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = aJ
	U = d + 156
	cd = m.G0
	e = cd - 96
	m.G0 = e
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if 12 <= uint32(V-1) {
		goto ak
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	ch = base.I32_rem_s(aM, int32(100))
	if ch != 0 {
		goto al
	}
	aN = 15
am:
	if aN&aM != 0 {
		goto an
	}
	aO = 25534637
ao:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(V+aO))))
	if base.B2i32(0 < W)&base.B2i32(W <= aP) != 0 {
		X = 1
		goto s
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = l
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = p
	aQ = e + 80
	m.StepsLeft = c - 1
	ci = Fn622(m, aQ, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = p
	aR = e - -64
	m.StepsLeft = c - 1
	cj = Fn622(m, aR, aP)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	m.StepsLeft = c - 1
	ck = Fn1788(m, e+32, base.F64_convert_i32_s(W), l)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(e))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, e)
	a = m.M
	c = m.StepsLeft
	X = l
s:
	m.G0 = e + 96
	if X == 0 {
		goto ap
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cl
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+180))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+172))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c3
	bm = *(*int64)(unsafe.Add(a, uint32(d)+164))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(d)+156))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bn
	*(*uint32)(unsafe.Add(a, uint32(ay)+8)) = uint32(bm)
	*(*int64)(unsafe.Add(a, uint32(ay))) = bn
	*(*uint8)(unsafe.Add(a, uint32(b+135))) = uint8(base.B2i32(T != 2147483647))
	if aH != 0 {
		goto aq
	}
ar:
	C = 1
i:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+144))
	co = *(*int32)(unsafe.Add(a, uint32(d)+148))
	aT = C
	aU = co
	aV = cn
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = R
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 144
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ca
	r = B
	goto j
V:
	s = r + 8
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aD
	if s != 0 {
		goto as
	}
	aE = 1
at:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = aE
	m.StepsLeft = c - 1
	Fn8261(m, d+44, d+156)
	a = m.M
	c = m.StepsLeft
	goto aa
as:
	aE = s
	goto at
Y:
	aF = s
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8399257
	m.StepsLeft = c - 1
	Fn11038(m, l0, aG, d, 1)
	a = m.M
	c = m.StepsLeft
	C = 0
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 1
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 1
	goto ah
ai:
	aJ = 59
	goto aj
ak:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = t
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = o
	aK = e + 80
	m.StepsLeft = c - 1
	ce = Fn622(m, aK, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = o
	aL = e - -64
	m.StepsLeft = c - 1
	cf = Fn622(m, aL, 12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
	m.StepsLeft = c - 1
	cg = Fn1788(m, e+32, base.F64_convert_i32_s(V), t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aK
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, e+16)
	a = m.M
	c = m.StepsLeft
	X = 0
	goto s
al:
	aN = 3
	goto am
an:
	aO = 25534624
	goto ao
ap:
	C = 0
	goto i
aq:
	Y = 0
	cm = *(*int32)(unsafe.Add(a, uint32(d)+152))
	m.StepsLeft = c - 1
	aS = Fn5972(m, l0, cm, cc, aH, Y)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az))) = aS
	if aS == Y {
		C = Y
		goto i
	}
	goto ar
k:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	bp = bo & -4294967296
	if bp == -523986010112 {
		goto au
	}
	if bp != -498216206336 {
		goto av
	}
	aZ = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = base.I32_wrap_i64(bo)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a1
	if a0 == 0 {
		ba = aZ
		bb = a1
		goto p
	}
	m.StepsLeft = c - 1
	cu = Fn8036(m, l0, b+168, b+56)
	a = m.M
	c = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if cu == 0 {
		v = 0
		goto c
	}
au:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if ad&255 == 0 {
		goto aw
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = b + 56 | 4
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25536136
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cx
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(D+271820) < 547580 {
		goto f
	}
	if D < 0 {
		goto ax
	}
	if D != 275760 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a4 == 9 {
		goto z
	}
	a5 = base.B2i32(a4 < 10)
ay:
	if a5 != 0 {
		goto f
	}
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aX = 56
	m.StepsLeft = c - 1
	cs = Fn6542(m, l0, l2, b+aX)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, aX, b+32, 2)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if aY != 0 {
		goto az
	}
aA:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = l0 + 12
	bb = ct
	goto p
az:
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
	goto aA
aw:
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ad
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1972
	v = 1
	goto c
aB:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cy <= 18 {
		goto b
	}
	goto f
ax:
	if D != -271821 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a3 == 4 {
		goto aB
	}
	a5 = base.B2i32(3 < a3)
	goto ay
x:
	m.StepsLeft = c - 1
	cE = Fn7805(m, l0, aW, aa, 0, l3)
	a = m.M
	c = m.StepsLeft
	a7 = cE
	goto y
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eU, c, eV, eW, eX, ao, cu, eY, aO, cv, aP, eZ, U, aQ, cw, aR int32
	var cx, e0, e1, V, aS, cy, aT, cz, e2, cA, e3, e4, ap, cB, e5, aU int32
	var cC, aV, e6, W, aW, cD, aX, cE, e7, e8, X, aY, cF, aZ, cG, e9 int32
	var A, aq, a0, d, a1, q, fa, cH, cI, fb, r, a2, Y, cJ, fc, cK int32
	var fd, fe, a3, ff, fg, fh, fi, fj, cL, cM, fk, fl, fm, fn, cN, fo int32
	var fp, fq, fr, B, cO, fs, L, a4, ar, N, a5, a6, a7, ft, fu, cP int32
	var cQ, a8, a9, ba, fv, fw, cR, cS, bb, bc, cT, fx, fy, fz, fA, fB int32
	var k, C, as, bd, s, fC, cU, cV, fD, t, be, Z, cW, fE, cX, fF int32
	var fG, bf, fH, fI, fJ, fK, fL, cY, cZ, fM, fN, fO, fP, c0, fQ, fR int32
	var fS, h, fT, D, c1, fU, O, bg, at, P, bh, bi, bj, fV, fW, c2 int32
	var c3, bk, bl, bm, fX, fY, c4, c5, bn, bo, c6, fZ, f0, f1, f2, f3 int32
	var l, E, au, bp, u, f4, c7, c8, f5, v, bq, aa, c9, f6, da, f7 int32
	var f8, br, f9, ga, gb, gc, gd, db, dc, ge, gf, gg, gh, dd, gi, gj int32
	var gk, i, gl, F, de, gm, Q, bs, av, R, bt, bu, bv, gn, gp, df int32
	var dg, bw, bx, by, gq, gr, dh, di, bz, bA, dj, gs, gt, gu, gv, gw int32
	var n, gx, dk, y, aw, bB, w, gy, dl, dm, gz, x, bC, ab, dn, gA int32
	var do, gB, gC, bD, gD, gE, gF, gG, gH, dp, dq, gI, gJ, gK, gL, dr int32
	var gM, gN, gO, gP, gQ, ax, ds, gR, bE, dt, bF, gS, ac, bG, du, bH int32
	var dv, gT, gU, ad, bI, dw, bJ, dx, gV, gW, ay, j, K, gX, G, gY int32
	var e, gZ, g0, g1, dy, dz, bK, bL, g2, dA, g3, az, g4, H, o, dB int32
	var g5, dC, g6, dD, dE, ae, g7, S, g8, dF, p, g9, dG, ha, hb, f int32
	var hc, bM, hd, he, hf, dH, dI, dJ, hg, bN, dK, bO, bP, bQ, aA, dL int32
	var bR, bS, af, dM, ag, dN, aB, dO, dP, dQ, aC, dR, dS, dT, dU, dV int32
	var bT, aD, dW, dX, hh, I, g, hi, bU, aE, dY, dZ, hj, bV, bW, aF int32
	var bX, d0, hk, hl, bY, bZ, b0, d1, d2, d3, hm, hn, d4, ho, b1, b2 int32
	var aG, b3, d5, hp, hq, b4, b5, b6, d6, d7, d8, hr, hs, b7, d9, b8 int32
	var b9, ca, aH, ea, cb, cc, ht, eb, hu, hv, ec, hw, ed, ee, ef, eg int32
	var eh, hx, aI, hy, cd, ah, J, hz, hA, ce, hB, ei, aJ, hC, hD, hE int32
	var ej, hF, cf, cg, ek, el, em, ch, en, eo, ai, ci, hG, hH, ep, cj int32
	var hI, eq, hJ, er, es, hK, hL, hM, et, hN, hO, eu, ev, ew, ck, hP int32
	var ex, ey, ez, hQ, hR, hS, hT, cl, hU, hV, eA, hW, hX, eB, hY, eC int32
	var hZ, h0, h1, eD, eE, h2, h3, aK, eF, h4, cm, eG, cn, h5, aj, co int32
	var eH, cp, eI, h6, h7, ak, cq, eJ, cr, eK, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, eL, aL, aM, al, aN, ij, am, cs, eM, ct, eN, z int32
	var ik, eO, an int32
	var il, im, eP, eQ, in, eR, eS, T, eT, io, ip, iq, ir, is, it, iu int64
	var iv, iw, ix int64
	_, _, _, _, _, _, _, _ = ff, fi, fH, fK, f9, gc, gD, gG
	eU = m.G0
	c = eU - 224
	m.G0 = c
	eV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eV {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < cA {
		goto ao
	}
	A = l1 + 8
	m.StepsLeft = b - 1
	aq = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 89
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(a0)
	d = c + 80
	a1 = m.G0
	q = a1 + -64
	m.G0 = q
	fa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a0 < fa {
		goto c
	}
	cH = 0
	if A|base.B2i32(aq == cH) != 0 {
		goto ap
	}
	cI = cH
aq:
	if cI == 0 {
		goto ar
	}
	if aq < 0 {
		goto as
	}
	r = aq
at:
	if r <= 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cJ = a2 + Y
	if cJ == A {
		goto au
	}
	if base.B2i32(uint32(A) < uint32(a2))|base.B2i32(uint32(cJ) <= uint32(A)) != 0 {
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r < fe-Y {
		goto D
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = a3
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a1 + -47
	m.StepsLeft = b - 1
	ff = Fn8440(m, a1+-56, A, r, l2)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(q)+60))
	m.StepsLeft = b - 1
	fi = Fn8440(m, d, fg, fh, l2)
	a = m.M
	b = m.StepsLeft
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fj == a3 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cL == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = q - -64
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if fq != 0 {
		goto av
	}
aw:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if fS != 0 {
		goto ax
	}
ay:
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if gk != 0 {
		goto az
	}
aA:
	gO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gO {
		goto aB
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ay = 0
	m.StepsLeft = b - 1
	j = Fn8485(m, c+44, gW, ay, ay, ay)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if K == ay {
		goto n
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gX {
		eD = c
		eE = j
		goto E
	}
	G = 0
	gY = m.G0
	e = gY - 80
	m.G0 = e
	gZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < gZ {
		p = G
		goto g
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	switch g0 {
	case 0:
		p = G
		goto g
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = an + 224
	m.StepsLeft = b
	return
an:
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543456
	eX = m.G0
	ao = eX - 32
	m.G0 = ao
	cu = *(*int32)(unsafe.Add(a, _consts[45]))
	if cu == 0 {
		goto aE
	}
	aO = cu
aF:
	if l0 == aO {
		goto aG
	}
	cv = 4
	aP = l0 + cv
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if eZ != 2 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cw = 0
	if base.B2i32(aQ == cw)|base.B2i32(aQ == 25542640) == cw {
		goto aH
	}
aI:
	aR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cx = 0
	if base.B2i32(aR == cx)|base.B2i32(aR == 25542640) == cx {
		goto aJ
	}
aK:
	if U == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
o:
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(e0)
	m.StepsLeft = b - 1
	Fn8478(m, aP, aO+cv)
	a = m.M
	b = m.StepsLeft
aG:
	m.G0 = ao + 32
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e1 != 2 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cy = 0
	if base.B2i32(aS == cy)|base.B2i32(aS == 25542640) == cy {
		goto aL
	}
aM:
	aT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cz = 0
	if base.B2i32(aT == cz)|base.B2i32(aT == 25542640) == cz {
		goto aN
	}
aO:
	if V == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
p:
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(e2)
	an = c
	goto i
aE:
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = 0
	m.StepsLeft = b - 1
	eY = Fn8475(m, ao+28)
	a = m.M
	b = m.StepsLeft
	aO = eY
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	goto aO
ao:
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l2))) = cA
	e4 = m.G0
	ap = e4 - 32
	m.G0 = ap
	cB = *(*int32)(unsafe.Add(a, _consts[45]))
	if cB == 0 {
		goto aP
	}
	aU = cB
aQ:
	if l0 == aU {
		goto aR
	}
	cC = 4
	aV = l0 + cC
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e6 != 2 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cD = 0
	if base.B2i32(aW == cD)|base.B2i32(aW == 25542640) == cD {
		goto aS
	}
aT:
	aX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cE = 0
	if base.B2i32(aX == cE)|base.B2i32(aX == 25542640) == cE {
		goto aU
	}
aV:
	if W == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
q:
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(e7)
	m.StepsLeft = b - 1
	Fn8478(m, aV, aU+cC)
	a = m.M
	b = m.StepsLeft
aR:
	m.G0 = ap + 32
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e8 != 2 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cF = 0
	if base.B2i32(aY == cF)|base.B2i32(aY == 25542640) == cF {
		goto aW
	}
aX:
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cG = 0
	if base.B2i32(aZ == cG)|base.B2i32(aZ == 25542640) == cG {
		goto aY
	}
aZ:
	if X == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
r:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(e9)
	an = c
	goto i
aP:
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = 0
	m.StepsLeft = b - 1
	e5 = Fn8475(m, ap+28)
	a = m.M
	b = m.StepsLeft
	aU = e5
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto aZ
ap:
	cI = base.B2i32(-1 <= aq)
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
as:
	m.StepsLeft = b - 1
	fb = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	r = fb
	goto at
au:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(fc-Y <= r) {
		cK = r + Y
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = cK
		fd = 0
		*(*uint8)(unsafe.Add(a, uint32(cK+a2))) = uint8(fd)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto c
D:
	cM = 0
	m.StepsLeft = b - 1
	fk = Fn8438(m, d, r+Y+1, cM, l2)
	a = m.M
	b = m.StepsLeft
	if fk == cM {
		goto c
	}
	if r != 0 {
		goto a0
	}
a1:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cN = fn + r
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cN
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(fo+cN))) = uint8(fp)
	goto c
a0:
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, fl+fm, A, r)
	goto a1
av:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+132))
	B = fr + 2
	cO = 0
	fs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cO < fs {
		bb = cO
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B <= L {
		bb = 1
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ar = a4 + 1
	N = B + L
	if base.B2i32(N <= B)|base.B2i32(N <= 0) != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	a5 = Fn1061(m, N)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto F
	}
	if a4 < 0 {
		goto G
	}
	if ar < L {
		goto a2
	}
	a6 = L
a3:
	if a6 < N {
		goto a4
	}
	a7 = N
a5:
	if a7 == 0 {
		goto G
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, a5, ft, a7)
G:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fu == 0 {
		goto H
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if cP == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
H:
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	bc = cQ
I:
	if bc != 0 {
		goto a6
	}
a7:
	k = c + 80
	C = l1 + 17
	m.StepsLeft = b - 1
	as = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	bd = m.G0
	s = bd + -64
	m.G0 = s
	fC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fC {
		goto d
	}
	cU = 0
	if C|base.B2i32(as == cU) != 0 {
		goto a8
	}
	cV = cU
a9:
	if cV == 0 {
		goto ba
	}
	if as < 0 {
		goto bb
	}
	t = as
bc:
	if t <= 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cW = be + Z
	if cW == C {
		goto bd
	}
	if base.B2i32(uint32(C) < uint32(be))|base.B2i32(uint32(cW) <= uint32(C)) != 0 {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t < fG-Z {
		goto J
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bd + -47
	m.StepsLeft = b - 1
	fH = Fn8440(m, bd+-56, C, t, l2)
	a = m.M
	b = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(s)+60))
	m.StepsLeft = b - 1
	fK = Fn8440(m, k, fI, fJ, l2)
	a = m.M
	b = m.StepsLeft
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if fL == bf {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cY == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = s - -64
	goto aw
s:
	bc = bb
	goto I
F:
	if B <= 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a8 = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto K
	}
	if a4 < 0 {
		goto L
	}
	if ar < L {
		goto be
	}
	a9 = L
bf:
	if a9 < B {
		goto bg
	}
	ba = B
bh:
	if ba == 0 {
		goto L
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, a8, fv, ba)
L:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fw == 0 {
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, cR)
	a = m.M
	b = m.StepsLeft
M:
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	bc = cS
	goto I
a2:
	a6 = ar
	goto a3
a4:
	a7 = a6
	goto a5
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	bb = 0
	goto s
be:
	a9 = ar
	goto bf
bg:
	ba = a9
	goto bh
a6:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cT + 1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fy = 45
	*(*uint8)(unsafe.Add(a, uint32(cT+fx))) = uint8(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+132))
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(fz+fA))) = uint8(fB)
	goto a7
a8:
	cV = base.B2i32(-1 <= as)
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
bb:
	m.StepsLeft = b - 1
	fD = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	t = fD
	goto bc
bd:
	fE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(fE-Z <= t) {
		cX = t + Z
		*(*int32)(unsafe.Add(a, uint32(k)+52)) = cX
		fF = 0
		*(*uint8)(unsafe.Add(a, uint32(cX+be))) = uint8(fF)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto d
J:
	cZ = 0
	m.StepsLeft = b - 1
	fM = Fn8438(m, k, t+Z+1, cZ, l2)
	a = m.M
	b = m.StepsLeft
	if fM == cZ {
		goto d
	}
	if t != 0 {
		goto bi
	}
bj:
	fP = *(*int32)(unsafe.Add(a, uint32(k)+52))
	c0 = fP + t
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = c0
	fQ = *(*int32)(unsafe.Add(a, uint32(k)))
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(fQ+c0))) = uint8(fR)
	goto d
bi:
	fN = *(*int32)(unsafe.Add(a, uint32(k)))
	fO = *(*int32)(unsafe.Add(a, uint32(k)+52))
	base.MemoryCopy(m, fN+fO, C, t)
	goto bj
ax:
	h = c + 80
	fT = *(*int32)(unsafe.Add(a, uint32(c)+132))
	D = fT + 2
	c1 = 0
	fU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c1 < fU {
		bn = c1
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if D <= O {
		bn = 1
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+52))
	at = bg + 1
	P = D + O
	if base.B2i32(P <= D)|base.B2i32(P <= 0) != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bh = Fn1061(m, P)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto N
	}
	if bg < 0 {
		goto O
	}
	if at < O {
		goto bk
	}
	bi = O
bl:
	if bi < P {
		goto bm
	}
	bj = P
bn:
	if bj == 0 {
		goto O
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, bh, fV, bj)
O:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if fW == 0 {
		goto P
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c2 == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
P:
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	bo = c3
Q:
	if bo != 0 {
		goto bo
	}
bp:
	l = c + 80
	E = l1 + 22
	m.StepsLeft = b - 1
	au = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	bp = m.G0
	u = bp + -64
	m.G0 = u
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < f4 {
		goto e
	}
	c7 = 0
	if E|base.B2i32(au == c7) != 0 {
		goto bq
	}
	c8 = c7
br:
	if c8 == 0 {
		goto bs
	}
	if au < 0 {
		goto bt
	}
	v = au
bu:
	if v <= 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+52))
	c9 = bq + aa
	if c9 == E {
		goto bv
	}
	if base.B2i32(uint32(E) < uint32(bq))|base.B2i32(uint32(c9) <= uint32(E)) != 0 {
		goto R
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v < f8-aa {
		goto R
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = br
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bp + -47
	m.StepsLeft = b - 1
	f9 = Fn8440(m, bp+-56, E, v, l2)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(u)+60))
	m.StepsLeft = b - 1
	gc = Fn8440(m, l, ga, gb, l2)
	a = m.M
	b = m.StepsLeft
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if gd == br {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if db == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = u - -64
	goto ay
t:
	bo = bn
	goto Q
N:
	if D <= 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bk = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto S
	}
	if bg < 0 {
		goto T
	}
	if at < O {
		goto bw
	}
	bl = O
bx:
	if bl < D {
		goto by
	}
	bm = D
bz:
	if bm == 0 {
		goto T
	}
	fX = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, bk, fX, bm)
T:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if fY == 0 {
		goto U
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c4 == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
U:
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bo = c5
	goto Q
bk:
	bi = at
	goto bl
bm:
	bj = bi
	goto bn
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	bn = 0
	goto t
bw:
	bl = at
	goto bx
by:
	bm = bl
	goto bz
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c6 + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	f0 = 45
	*(*uint8)(unsafe.Add(a, uint32(c6+fZ))) = uint8(f0)
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(f1+f2))) = uint8(f3)
	goto bp
bq:
	c8 = base.B2i32(-1 <= au)
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
bt:
	m.StepsLeft = b - 1
	f5 = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	v = f5
	goto bu
bv:
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(f6-aa <= v) {
		da = v + aa
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = da
		f7 = 0
		*(*uint8)(unsafe.Add(a, uint32(da+bq))) = uint8(f7)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto e
R:
	dc = 0
	m.StepsLeft = b - 1
	ge = Fn8438(m, l, v+aa+1, dc, l2)
	a = m.M
	b = m.StepsLeft
	if ge == dc {
		goto e
	}
	if v != 0 {
		goto bA
	}
bB:
	gh = *(*int32)(unsafe.Add(a, uint32(l)+52))
	dd = gh + v
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = dd
	gi = *(*int32)(unsafe.Add(a, uint32(l)))
	gj = 0
	*(*uint8)(unsafe.Add(a, uint32(gi+dd))) = uint8(gj)
	goto e
bA:
	gf = *(*int32)(unsafe.Add(a, uint32(l)))
	gg = *(*int32)(unsafe.Add(a, uint32(l)+52))
	base.MemoryCopy(m, gf+gg, E, v)
	goto bB
az:
	i = c + 80
	gl = *(*int32)(unsafe.Add(a, uint32(c)+132))
	F = gl + 2
	de = 0
	gm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if de < gm {
		bz = de
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if F <= Q {
		bz = 1
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+52))
	av = bs + 1
	R = F + Q
	if base.B2i32(R <= F)|base.B2i32(R <= 0) != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	bt = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto V
	}
	if bs < 0 {
		goto W
	}
	if av < Q {
		goto bC
	}
	bu = Q
bD:
	if bu < R {
		goto bE
	}
	bv = R
bF:
	if bv == 0 {
		goto W
	}
	gn = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, bt, gn, bv)
W:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if gp == 0 {
		goto X
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if df == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
X:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	bA = dg
Y:
	if bA != 0 {
		goto bG
	}
bH:
	n = c + 80
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(gx)))
	if dk != 0 {
		goto bI
	}
	y = 8637602
bJ:
	m.StepsLeft = b - 1
	aw = Fn1018(m, y)
	a = m.M
	b = m.StepsLeft
	bB = m.G0
	w = bB + -64
	m.G0 = w
	gy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gy {
		goto f
	}
	dl = 0
	if y|base.B2i32(aw == dl) != 0 {
		goto bK
	}
	dm = dl
bL:
	if dm == 0 {
		goto bM
	}
	if aw < 0 {
		goto bN
	}
	x = aw
bO:
	if x <= 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+52))
	dn = bC + ab
	if dn == y {
		goto bP
	}
	if base.B2i32(uint32(y) < uint32(bC))|base.B2i32(uint32(dn) <= uint32(y)) != 0 {
		goto Z
	}
	gC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if x < gC-ab {
		goto Z
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bB + -47
	m.StepsLeft = b - 1
	gD = Fn8440(m, bB+-56, y, x, l2)
	a = m.M
	b = m.StepsLeft
	gE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(w)+60))
	m.StepsLeft = b - 1
	gG = Fn8440(m, n, gE, gF, l2)
	a = m.M
	b = m.StepsLeft
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if gH == bD {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if dp == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = w - -64
	goto aA
u:
	bA = bz
	goto Y
V:
	if F <= 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bw = Fn1061(m, F)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto aa
	}
	if bs < 0 {
		goto ab
	}
	if av < Q {
		goto bQ
	}
	bx = Q
bR:
	if bx < F {
		goto bS
	}
	by = F
bT:
	if by == 0 {
		goto ab
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, bw, gq, by)
ab:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if gr == 0 {
		goto ac
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if dh == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
ac:
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	bA = di
	goto Y
bC:
	bu = av
	goto bD
bE:
	bv = bu
	goto bF
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	bz = 0
	goto u
bQ:
	bx = av
	goto bR
bS:
	by = bx
	goto bT
bG:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dj + 1
	gs = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gt = 45
	*(*uint8)(unsafe.Add(a, uint32(dj+gs))) = uint8(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+132))
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(gu+gv))) = uint8(gw)
	goto bH
bI:
	y = dk
	goto bJ
bK:
	dm = base.B2i32(-1 <= aw)
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto f
bN:
	m.StepsLeft = b - 1
	gz = Fn1018(m, y)
	a = m.M
	b = m.StepsLeft
	x = gz
	goto bO
bP:
	gA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(gA-ab <= x) {
		do = x + ab
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = do
		gB = 0
		*(*uint8)(unsafe.Add(a, uint32(do+bC))) = uint8(gB)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto f
Z:
	dq = 0
	m.StepsLeft = b - 1
	gI = Fn8438(m, n, x+ab+1, dq, l2)
	a = m.M
	b = m.StepsLeft
	if gI == dq {
		goto f
	}
	if x != 0 {
		goto bU
	}
bV:
	gL = *(*int32)(unsafe.Add(a, uint32(n)+52))
	dr = gL + x
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = dr
	gM = *(*int32)(unsafe.Add(a, uint32(n)))
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(gM+dr))) = uint8(gN)
	goto f
bU:
	gJ = *(*int32)(unsafe.Add(a, uint32(n)))
	gK = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, gJ+gK, y, x)
	goto bV
j:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(z)+88)))
	if ik == 0 {
		an = z
		goto i
	}
	eO = *(*int32)(unsafe.Add(a, uint32(z)+80))
	if eO == 25542640 {
		an = z
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, eO)
	a = m.M
	b = m.StepsLeft
	an = z
	goto i
aB:
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(gP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543456
	gQ = m.G0
	ax = gQ - 32
	m.G0 = ax
	ds = *(*int32)(unsafe.Add(a, _consts[45]))
	if ds == 0 {
		goto bW
	}
	bE = ds
bX:
	if l0 == bE {
		goto bY
	}
	dt = 4
	bF = l0 + dt
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if gS != 2 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac == 0 {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	du = 0
	if base.B2i32(bG == du)|base.B2i32(bG == 25542640) == du {
		goto bZ
	}
b0:
	bH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dv = 0
	if base.B2i32(bH == dv)|base.B2i32(bH == 25542640) == dv {
		goto b1
	}
b2:
	if ac == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
v:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(gT)
	m.StepsLeft = b - 1
	Fn8478(m, bF, bE+dt)
	a = m.M
	b = m.StepsLeft
bY:
	m.G0 = ax + 32
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if gU != 2 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad == 0 {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dw = 0
	if base.B2i32(bI == dw)|base.B2i32(bI == 25542640) == dw {
		goto b3
	}
b4:
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dx = 0
	if base.B2i32(bJ == dx)|base.B2i32(bJ == 25542640) == dx {
		goto b5
	}
b6:
	if ad == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
w:
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(gV)
	z = c
	goto j
bW:
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = 0
	m.StepsLeft = b - 1
	gR = Fn8475(m, ax+28)
	a = m.M
	b = m.StepsLeft
	bE = gR
	goto bX
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto b6
ad:
	*(*int32)(unsafe.Add(a, uint32(aN))) = 25543456
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if ij != 2 {
		z = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	if am == 0 {
		z = al
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eM = 0
	if base.B2i32(cs == eM)|base.B2i32(cs == 25542640) == eM {
		goto b7
	}
b8:
	ct = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eN = 0
	if base.B2i32(ct == eN)|base.B2i32(ct == 25542640) == eN {
		goto b9
	}
ca:
	if am == 25542640 {
		z = al
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	z = al
	goto j
cb:
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543456
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	switch ia {
	case 0:
		goto x
	case 1:
		goto cc
	case 2:
		goto cd
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543456
	h3 = m.G0
	aK = h3 - 32
	m.G0 = aK
	eF = *(*int32)(unsafe.Add(a, _consts[45]))
	if eF == 0 {
		goto ce
	}
	cm = eF
cf:
	if l0 == cm {
		goto cg
	}
	eG = 4
	cn = l0 + eG
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if h5 != 2 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eH = 0
	if base.B2i32(co == eH)|base.B2i32(co == 25542640) == eH {
		goto ch
	}
ci:
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eI = 0
	if base.B2i32(cp == eI)|base.B2i32(cp == 25542640) == eI {
		goto cj
	}
ck:
	if aj == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
y:
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(h6)
	m.StepsLeft = b - 1
	Fn8478(m, cn, cm+eG)
	a = m.M
	b = m.StepsLeft
cg:
	m.G0 = aK + 32
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h7 != 2 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ak == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eJ = 0
	if base.B2i32(cq == eJ)|base.B2i32(cq == 25542640) == eJ {
		goto cl
	}
cm:
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eK = 0
	if base.B2i32(cr == eK)|base.B2i32(cr == 25542640) == eK {
		goto cn
	}
co:
	if ak == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
z:
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h8)
	al = eD
	aN = eE
	goto ad
n:
	h1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h1 <= 0 {
		goto cb
	}
	eD = c
	eE = j
	goto E
ae:
	hZ = *(*int32)(unsafe.Add(a, uint32(p)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	m.StepsLeft = b - 1
	m.T0[h0].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	goto n
h:
	if p == 0 {
		goto n
	}
	goto ae
cp:
	if p == 0 {
		goto h
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g9 {
		goto h
	}
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = 0
	ha = *(*int32)(unsafe.Add(a, uint32(p)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+20))
	m.StepsLeft = b - 1
	f = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, p, dG, l2)
	a = m.M
	b = m.StepsLeft
	if f == dG {
		goto ae
	}
	m.StepsLeft = b - 1
	hc = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c + 145
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(bM)
	hd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bM < hd {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 25543192
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = c + 136
	he = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	switch he {
	case 0:
		goto cr
	case 1:
		dJ = K + 19
		goto af
	case 2:
		goto cs
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 80
	goto cp
ag:
	m.StepsLeft = b - 1
	bL = Fn1013(m, bK, 64)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		p = G
		goto g
	}
	m.StepsLeft = b - 1
	g2 = Fn1013(m, bK, 61)
	a = m.M
	b = m.StepsLeft
	if uint32(bL) < uint32(g2) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	p = G
	goto g
aD:
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	if dy != 0 {
		goto cu
	}
	dz = 8637602
cv:
	bK = dz
	goto ag
aC:
	bK = K + 19
	goto ag
cu:
	dz = dy
	goto cv
ct:
	dA = bL + 1
	m.StepsLeft = b - 1
	g3 = Fn1018(m, dA)
	a = m.M
	b = m.StepsLeft
	az = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 17
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = g3
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = dA
	il = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e))) = il
	m.StepsLeft = b - 1
	Fn8627(m, e, e - -64, az, l2)
	a = m.M
	b = m.StepsLeft
	g4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az < g4 {
		S = G
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if H == 0 {
		S = G
		goto A
	}
	m.StepsLeft = b - 1
	o = Fn1061(m, 120)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	S = G
A:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if g8 == 0 {
		p = S
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dF == 25542640 {
		p = S
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	p = S
	goto g
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g5 = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(g5)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25837860
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(o)+116)) = dC
	*(*int32)(unsafe.Add(a, uint32(o)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(o)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(o))) = 25544196
	*(*int32)(unsafe.Add(a, uint32(o)+100)) = o + 68
	if H == dC {
		goto l
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g6 {
		goto l
	}
	dD = 0
	if dD <= H {
		goto cx
	}
	dE = dD
cy:
	if dE == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	ae = Fn1061(m, H+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = ae
	if ae == 0 {
		goto cA
	}
	if H != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(o)+116)) = ae
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(H+ae))) = uint8(g7)
l:
	S = o
	goto A
cx:
	dE = dB
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto l
cA:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto l
cB:
	base.MemoryCopy(m, ae, dB, H)
	goto cC
B:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if hY == 0 {
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if eC == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto B
cr:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto B
af:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = f
	im = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = im
	m.StepsLeft = b - 1
	Fn8629(m, dJ, c+32, c+200, l2)
	a = m.M
	b = m.StepsLeft
	hg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hg {
		goto B
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(bN == 0)|base.B2i32(bN != dK) != 0 {
		bR = bN
		bS = dK
		goto ah
	}
	bO = f + 1
	bP = 8502174
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if aA == 0 {
		bR = aA
		bS = bQ
		goto ah
	}
	dL = 1
	if aA == bQ {
		bO = bO + dL
		bP = bP + dL
		goto cD
	}
	bR = aA
	bS = bQ
ah:
	if bR-bS != 0 {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if af <= 0 {
		I = af
		goto cE
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if af != 1 {
		goto cF
	}
	bT = dM
cG:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if uint32((aD-65)&255) < 26 {
		goto cH
	}
	dW = aD
cI:
	if aD == 95 {
		goto cJ
	}
	dX = dW
cK:
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(dX)
ai:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+188))
	I = hh
cE:
	g = *(*int32)(unsafe.Add(a, uint32(c)+136))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hi == 0 {
		goto cL
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(b7 == 0)|base.B2i32(b7 != d9) != 0 {
		cb = b7
		cc = d9
		goto aj
	}
	b8 = f + 1
	b9 = 8502174
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if aH == 0 {
		cb = aH
		cc = ca
		goto aj
	}
	ea = 1
	if aH == ca {
		b8 = b8 + ea
		b9 = b9 + ea
		goto cM
	}
	cb = aH
	cc = ca
aj:
	if cb-cc == 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	eb = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	eP = base.I64_extend_i32_u(eb) << 32
	eQ = eP | base.I64_extend_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = eQ
	m.StepsLeft = b - 1
	hu = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto ak
	}
	hv = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	ec = Fn8593(m, hv, c+208)
	a = m.M
	b = m.StepsLeft
	if ec == 0 {
		goto ak
	}
	in = *(*int64)(unsafe.Add(a, uint32(ec)+8))
	aI = 1
	T = in
C:
	m.StepsLeft = b - 1
	hy = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cd = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = hy
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = f
	eT = base.I64_extend_i32_u(g) | base.I64_extend_i32_u(cd)<<32
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = eT
	io = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = io
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eT
	ah = c + 208
	J = c + 16
	m.StepsLeft = b - 1
	hz = Fn8646(m)
	a = m.M
	b = m.StepsLeft
	if hz == 0 {
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	ce = Fn8593(m, hA, c+24)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	m.StepsLeft = b - 1
	ei = Fn8593(m, hB, J)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		goto cO
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	if aJ == 0 {
		goto b
	}
	if aJ&1 != 0 {
		goto cP
	}
cQ:
	if aJ&2 == 0 {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ej == 0 {
		goto m
	}
	hF = *(*int32)(unsafe.Add(a, uint32(J)))
	cf = hF
	cg = 0
	ek = ej
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if el != 45 {
		goto cS
	}
	if 5 < uint32(cg-3) {
		goto m
	}
	ch = 0
cT:
	en = 1
	eo = ek - en
	if eo != 0 {
		cf = cf + en
		cg = ch
		ek = eo
		goto cR
	}
	if uint32(ch-3) < 6 {
		goto al
	}
m:
	if aJ&4 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ai == 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if base.B2i32(ai == 1)|base.B2i32(uint32((hG&223-91)&255) < 230) != 0 {
		goto b
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	if uint32((hH&223-91)&255) < 230 {
		goto b
	}
	ep = 2
	if ai == ep {
		goto b
	}
	cj = ep
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(cj+ci))))
	if hI&223 != 90 {
		goto b
	}
	eq = cj + 1
	if ai != eq {
		cj = eq
		goto cU
	}
	if ai != 6 {
		goto b
	}
al:
	iq = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = iq
cV:
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+8)) = uint8(hJ)
cW:
	es = 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+216)))
	if hK == 0 {
		goto cX
	}
	et = es
cY:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+212))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+208))
	eu = hO
	ev = hN
	ew = et
cZ:
	if ew&aI != 1 {
		goto a
	}
	ck = base.I32_wrap_i64(T)
	if 0 <= T {
		goto c0
	}
	m.StepsLeft = b - 1
	hP = Fn1018(m, ck)
	a = m.M
	b = m.StepsLeft
	ex = hP
c1:
	if ex != 2 {
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	ez = 255
	if base.B2i32(10 <= uint32((ey-48)&ez))&base.B2i32(25 < uint32((ey&-33-65)&ez)) != 0 {
		goto a
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+1)))
	if uint32((hQ&223-91)&255) < 230 {
		goto a
	}
	m.StepsLeft = b - 1
	hR = Fn10992(m, eu, ev, 5, 3)
	a = m.M
	b = m.StepsLeft
	if hR == 0 {
		goto a
	}
k:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = f
	m.StepsLeft = b - 1
	hU = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = hU
	if cl != 0 {
		goto c2
	}
	eA = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = eA
	ir = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c))) = is
	m.StepsLeft = b - 1
	Fn8497(m, j, c+8, c, l2)
	a = m.M
	b = m.StepsLeft
	hW = *(*int32)(unsafe.Add(a, uint32(l2)))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if hX == 0 {
		goto am
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if eB == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
am:
	if hW <= 0 {
		goto cq
	}
	goto h
cs:
	hf = *(*int32)(unsafe.Add(a, uint32(K)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	if dH != 0 {
		goto c4
	}
	dI = 8637602
c5:
	dJ = dI
	goto af
c4:
	dI = dH
	goto c5
cF:
	ag = dM
	dN = af & 2147483646
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32((aB-65)&255) < 26 {
		goto c7
	}
	dO = aB
c8:
	if aB == 95 {
		goto c9
	}
	dP = dO
da:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dP)
	dQ = ag + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if uint32((aC-65)&255) < 26 {
		goto db
	}
	dR = aC
dc:
	if aC == 95 {
		goto dd
	}
	dS = dR
de:
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(dS)
	dT = 2
	dU = ag + dT
	dV = dN - dT
	if dV != 0 {
		ag = dU
		dN = dV
		goto c6
	}
	if af&1 == 0 {
		goto ai
	}
	bT = dU
	goto cG
c7:
	dO = aB | 32
	goto c8
c9:
	dP = 45
	goto da
db:
	dR = aC | 32
	goto dc
dd:
	dS = 45
	goto de
cH:
	dW = aD | 32
	goto cI
cJ:
	dX = 45
	goto cK
df:
	m.StepsLeft = b - 1
	hT = Fn10992(m, g, I, 6, 2)
	a = m.M
	b = m.StepsLeft
	if hT == 0 {
		goto a
	}
	goto k
dg:
	m.StepsLeft = b - 1
	hS = Fn10992(m, g, I, 7, 1)
	a = m.M
	b = m.StepsLeft
	if hS != 0 {
		goto k
	}
	goto a
cL:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((bU-65)&255) < 26 {
		goto dh
	}
	aE = bU
di:
	dY = 255
	if base.B2i32(10 <= uint32((aE-48)&dY))&base.B2i32(25 < uint32((aE&-33-65)&dY)) != 0 {
		goto a
	}
	switch aE&255 - 116 {
	case 0:
		goto dj
	case 1:
		goto dk
	default:
		goto df
	case 4:
		goto dg
	}
dh:
	aE = bU | 32
	goto di
dj:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = d4
	if I < d4 {
		goto dl
	}
	b1 = I
dm:
	if b1 <= 0 {
		goto dn
	}
	b2 = g
	aG = g
	b3 = 0
	d5 = b1 + 1
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if hp == 45 {
		goto dp
	}
	b4 = b2
	b5 = b3 + 1
dq:
	b6 = 1
	d6 = d5 - b6
	if b6 < d6 {
		b2 = b4
		aG = aG + b6
		b3 = b5
		d5 = d6
		goto do
	}
	d7 = b4
	d8 = b5
dr:
	m.StepsLeft = b - 1
	hr = Fn8659(m, c+208, d7, d8)
	a = m.M
	b = m.StepsLeft
	if hr == 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if hs < 0 {
		goto a
	}
	goto k
dk:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dZ
	if I < dZ {
		goto ds
	}
	bV = I
dt:
	if bV <= 0 {
		goto du
	}
	bW = g
	aF = g
	bX = 0
	d0 = bV + 1
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if hk == 45 {
		goto dw
	}
	bY = bW
	bZ = bX + 1
dx:
	b0 = 1
	d1 = d0 - b0
	if b0 < d1 {
		bW = bY
		aF = aF + b0
		bX = bZ
		d0 = d1
		goto dv
	}
	d2 = bY
	d3 = bZ
dy:
	m.StepsLeft = b - 1
	hm = Fn8660(m, c+208, d2, d3)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if hn < 0 {
		goto a
	}
	goto k
ds:
	m.StepsLeft = b - 1
	hj = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	bV = hj
	goto dt
du:
	d2 = g
	d3 = 0
	goto dy
dw:
	m.StepsLeft = b - 1
	hl = Fn8660(m, c+208, bW, bX)
	a = m.M
	b = m.StepsLeft
	if hl == 0 {
		goto a
	}
	bY = aF + 1
	bZ = 0
	goto dx
dl:
	m.StepsLeft = b - 1
	ho = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	b1 = ho
	goto dm
dn:
	d7 = g
	d8 = 0
	goto dr
dp:
	m.StepsLeft = b - 1
	hq = Fn8659(m, c+208, b2, b3)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto a
	}
	b4 = aG + 1
	b5 = 0
	goto dq
cN:
	m.StepsLeft = b - 1
	ht = Fn10992(m, g, I, 5, 3)
	a = m.M
	b = m.StepsLeft
	if ht == 0 {
		goto a
	}
	goto k
ak:
	if eP < 0 {
		goto dz
	}
	ed = eb
dA:
	ee = 0
	eR = 0
	if ed != 2 {
		aI = ee
		T = eR
		goto C
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eg = 255
	if base.B2i32(10 <= uint32((ef-48)&eg))&base.B2i32(25 < uint32((ef&-33-65)&eg)) != 0 {
		aI = ee
		T = eR
		goto C
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	hx = base.B2i32(uint32((eh&223-65)&255) < 26)
	if uint32((eh&223-65)&255) < 26 {
		goto dB
	}
	eS = 0
dC:
	aI = hx
	T = eS
	goto C
dz:
	m.StepsLeft = b - 1
	hw = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	ed = hw
	goto dA
dB:
	eS = eQ
	goto dC
b:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint32(ah)+8)) = uint8(er)
	goto cW
cO:
	ip = *(*int64)(unsafe.Add(a, uint32(ei)+8))
	*(*int64)(unsafe.Add(a, uint32(ah))) = ip
	goto cV
cP:
	hC = *(*int32)(unsafe.Add(a, uint32(J)))
	hD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	hE = Fn8651(m, hC, hD)
	a = m.M
	b = m.StepsLeft
	if hE != 0 {
		goto al
	}
	goto cQ
cS:
	em = base.B2i32(uint32((el&223-65)&255) < 26)
	if em == 0 {
		goto m
	}
	ch = cg + em
	goto cT
cX:
	m.StepsLeft = b - 1
	hL = Fn10992(m, g, cd, 5, 3)
	a = m.M
	b = m.StepsLeft
	if hL != 0 {
		eu = g
		ev = cd
		ew = es
		goto cZ
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+216)))
	et = hM
	goto cY
c0:
	ex = base.I32_wrap_i64(int64(uint64(T) >> 32))
	goto c1
c2:
	m.StepsLeft = b - 1
	hV = Fn1018(m, cl)
	a = m.M
	b = m.StepsLeft
	eA = hV
	goto c3
ce:
	*(*int32)(unsafe.Add(a, uint32(aK)+28)) = 0
	m.StepsLeft = b - 1
	h4 = Fn8475(m, aK+28)
	a = m.M
	b = m.StepsLeft
	cm = h4
	goto cf
ch:
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
	goto co
x:
	al = c
	aN = j
	goto ad
cc:
	eL = 4
	aL = l0 + eL
	aM = j + eL
	iu = *(*int64)(unsafe.Add(a, uint32(aM)+24))
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = ix
	goto x
cd:
	ib = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ic = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ic)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ib
	id = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(id)
	ie = *(*int32)(unsafe.Add(a, uint32(j)+13))
	*(*int32)(unsafe.Add(a, uint32(l0)+13)) = ie
	it = *(*int64)(unsafe.Add(a, uint32(j)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = it
	ig = *(*int32)(unsafe.Add(a, uint32(j)+17))
	*(*int32)(unsafe.Add(a, uint32(l0)+17)) = ig
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(j)+21)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+21)) = uint16(ih)
	ii = *(*int32)(unsafe.Add(a, uint32(j)+23))
	*(*int32)(unsafe.Add(a, uint32(l0)+23)) = ii
	goto x
b7:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	goto ca
}
func Fn8517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bP, d, aB, aC, bQ, q, bR, bS, aD, aE, H, aF, I, aG, aH, bT int32
	var aI, aJ, bU, bV, r, aK, h, s, bW, t, u, aL, aM, bX, J, K int32
	var aN, aO, L, aP, aQ, aR, bY, bZ, aS, aT, aU, b0, b1, b2, b3, b4 int32
	var b5, v, e, b6, b, b7, aV, b8, aW, N, b9, ca, cb, cc, cd, ce int32
	var O, aX, cf, aY, aZ, i, P, a0, a1, Q, R, S, w, a2, T, U int32
	var a3, a4, V, a5, a6, W, X, Y, x, a7, Z, aa, a8, cg, a9, ba int32
	var ab, bb, bc, ac, ad, ae, y, bd, af, ag, ch, ah, be, j, bf, bg int32
	var ci, f, cj, bh, ck, cl, cm, ai, bi, cn, co, bj, n, z, A, aj int32
	var cp, cq, cr, cs, ct, cu, bk, cv, cw, cx, cy, o, cz, bl, ak, cA int32
	var bm, k, bn, bo, cB, g, cC, bp, cD, cE, cF, al, bq, cG, cH, br int32
	var l, B, C, am, cI, cJ, cK, cL, cM, cN, bs, cO, cP, cQ, cR, p int32
	var cS, bt, an, cT, bu, bv, cU, bw, ao, cV, bx, ap, cW, by, aq, ar int32
	var cX, as, at, bz, au, av, aw, D, bA, ax, ay, az, bB, bC, cY, cZ int32
	var c0, c1, c2, aA, c3, bD, c4, bE, c5, bF, c6, bG, c7, bH int32
	var c8, c9, da, db, dc, bI, E, F, G, bJ, dd, de, df, bK, dg, dh int64
	var di, bL, dj, dk, dl, dm, dn, do, bM, dp, dq, dr, bN, ds, dt, du int64
	var dv, dw, dx, bO, dy, dz, dA, dB, dC, dD int64
	bP = m.G0
	d = bP - 400
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aB {
		goto g
	}
	if l0 == 0 {
		goto u
	}
	I = l0
	aG = aB
	aH = 1
v:
	m.StepsLeft = c - 1
	bT = Fn1018(m, I)
	a = m.M
	c = m.StepsLeft
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 40
	aJ = d + 53
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(aI)
	if aH != 0 {
		goto w
	}
	r = aJ
	aK = aG
x:
	if 0 < aK {
		goto c
	}
	if r == 0 {
		goto y
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = h
	s = 40
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = s
	*(*uint16)(unsafe.Add(a, uint32(d)+308)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = d + 309
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = d + 253
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = d + 197
	*(*uint16)(unsafe.Add(a, uint32(d)+196)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = d + 141
	*(*uint16)(unsafe.Add(a, uint32(d)+140)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = h
	m.StepsLeft = c - 1
	bW = Fn1018(m, r)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = bW
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = r
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(t)
	u = 25543276
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+396)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+384)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+372)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = d + 300
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = d + 244
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = d + 188
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = d + 132
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+356))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c9
	m.StepsLeft = c - 1
	Fn8631(m, d+24, d+100, d+388, d+376, d+364, d+128, l2)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < aL {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if 0 < aM {
		goto z
	}
A:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+128))
	m.StepsLeft = c - 1
	bY = Fn1018(m, aR)
	a = m.M
	c = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, _consts[48]))
	if bZ == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, _consts[49]))
	if aT <= 0 {
		aU = aL
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
b:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if c3 == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if bD == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, bD)
	a = m.M
	c = m.StepsLeft
l:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+196)))
	if c4 == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bE == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, bE)
	a = m.M
	c = m.StepsLeft
m:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+252)))
	if c5 == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if bF == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, bF)
	a = m.M
	c = m.StepsLeft
n:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+308)))
	if c6 == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if bG == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, bG)
	a = m.M
	c = m.StepsLeft
c:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if c7 == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bH == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, bH)
	a = m.M
	c = m.StepsLeft
g:
	m.G0 = d + 400
	m.StepsLeft = c
	return
u:
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	if aC == 0 {
		goto C
	}
	q = aC
D:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	switch bR {
	case 0:
		H = 8637602
		goto h
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = 0
	m.StepsLeft = c - 1
	bQ = Fn8475(m, d+300)
	a = m.M
	c = m.StepsLeft
	q = bQ
	goto D
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = H
	aG = aF
	aH = base.B2i32(aF <= 0)
	goto v
E:
	H = q + 19
	goto h
F:
	bS = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if aD != 0 {
		goto G
	}
	aE = 8637602
H:
	H = aE
	goto h
G:
	aE = aD
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = I
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+300))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c8
	m.StepsLeft = c - 1
	Fn8640(m, d+32, d+244, 1, l2)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = bU
	aK = bV
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
k:
	if 0 < aU {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+244))
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+240))
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = b5
	da = *(*int64)(unsafe.Add(a, uint32(d)+388))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(d)+376))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = db
	v = *(*int32)(unsafe.Add(a, _consts[50]))
	dc = *(*int64)(unsafe.Add(a, uint32(d)+364))
	*(*int64)(unsafe.Add(a, uint32(d))) = dc
	e = d + 100
	b6 = m.G0
	b = b6 - 464
	m.G0 = b
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b7 {
		goto I
	}
	E = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	F = *(*int64)(unsafe.Add(a, uint32(d)))
	G = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	m.StepsLeft = c - 1
	Fn8525(m, b+420, v, b+184, b+176, b+168, l2)
	a = m.M
	c = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b8 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+420))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b9 != 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+424))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if cb != 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if cd != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	m.StepsLeft = c - 1
	Fn8535(m, e, b+16, b+8, b, 7, l2)
	a = m.M
	c = m.StepsLeft
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if base.B2i32(ar == 0)|base.B2i32(ar == 25542640) != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
o:
	m.G0 = b + 464
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cX <= 0 {
		goto K
	}
L:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if base.B2i32(aA == 0)|base.B2i32(aA == 25542640) != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
z:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+132))
	J = 0
	K = bX
	aN = aM
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aO == 45 {
		L = 0
		goto p
	}
	if aO == 95 {
		L = 0
		goto p
	}
	if J == 8 {
		goto M
	}
	L = J + 1
p:
	aP = 1
	aQ = aN - aP
	if aQ != 0 {
		J = L
		K = K + aP
		aN = aQ
		goto N
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[48])) = 1
	m.StepsLeft = c - 1
	Fn8520(m, l2)
	a = m.M
	c = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[49])) = aS
	aU = aS
	goto k
I:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bI
	aV = 8637602
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(e))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bI
	goto o
J:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bJ
	aW = 8637602
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(e))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bJ
	goto j
i:
	m.StepsLeft = c - 1
	ce = Fn1018(m, N)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = O
	aX = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aX
	dd = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = df
	m.StepsLeft = c - 1
	Fn8525(m, b+340, v, b+160, b+152, b+144, l2)
	a = m.M
	c = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O < cf {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	i = *(*int32)(unsafe.Add(a, uint32(b)+420))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(P == 0)|base.B2i32(P != a0) != 0 {
		T = P
		U = a0
		goto q
	}
	a1 = 1
	Q = aZ + a1
	R = i + a1
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if w == 0 {
		T = w
		U = S
		goto q
	}
	a2 = 1
	if w == S {
		Q = Q + a2
		R = R + a2
		goto P
	}
	T = w
	U = S
q:
	if T-U != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if base.B2i32(V == 0)|base.B2i32(V != a5) != 0 {
		Z = V
		aa = a5
		goto r
	}
	a6 = 1
	W = a3 + a6
	X = a4 + a6
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if x == 0 {
		Z = x
		aa = Y
		goto r
	}
	a7 = 1
	if x == Y {
		W = W + a7
		X = X + a7
		goto Q
	}
	Z = x
	aa = Y
r:
	if Z-aa != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if a8 != cg {
		goto d
	}
	if a8 <= 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = i
	m.StepsLeft = c - 1
	ch = Fn1018(m, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ch
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ah
	be = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = be
	dg = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = di
	m.StepsLeft = c - 1
	Fn8535(m, e, b+40, b+32, b+24, ah, l2)
	a = m.M
	c = m.StepsLeft
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if base.B2i32(aq == 0)|base.B2i32(aq == 25542640) != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
	goto j
O:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bK
	aY = 8637602
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bK
	goto a
d:
	j = b + 288
	bf = 8637602
	bg = *(*int32)(unsafe.Add(a, uint32(b)+428))
	ci = m.G0
	f = ci - 48
	m.G0 = f
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cj {
		goto T
	}
	m.StepsLeft = c - 1
	ck = Fn1018(m, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = i
	m.StepsLeft = c - 1
	cl = Fn1018(m, bf)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bf
	m.StepsLeft = c - 1
	cm = Fn1018(m, bg)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bg
	dj = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f))) = dl
	m.StepsLeft = c - 1
	Fn8525(m, j, v, f+16, f+8, f, l2)
	a = m.M
	c = m.StepsLeft
U:
	m.G0 = f + 48
	ai = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bi = 0
	if base.B2i32(ai == bi)|base.B2i32(ai == 25542640) == bi {
		goto V
	}
W:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cn
	dm = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < co {
		goto X
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+420))
	z = b + 340
	A = b + 420
	aj = 0
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = c - 1
	cr = Fn1015(m, cp, cq)
	a = m.M
	c = m.StepsLeft
	if cr != 0 {
		o = aj
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = c - 1
	cu = Fn1015(m, cs, ct)
	a = m.M
	c = m.StepsLeft
	if cu != 0 {
		o = aj
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bk != cv {
		o = aj
		goto e
	}
	if 0 < bk {
		o = 1
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.StepsLeft = c - 1
	cy = Fn1015(m, cw, cx)
	a = m.M
	c = m.StepsLeft
	o = base.B2i32(cy == 0)
e:
	if o != 0 {
		goto Y
	}
	k = b + 288
	bn = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bo = 8637602
	cB = m.G0
	g = cB - 48
	m.G0 = g
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cC {
		goto Z
	}
	m.StepsLeft = c - 1
	cD = Fn1018(m, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cD
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = n
	m.StepsLeft = c - 1
	cE = Fn1018(m, bn)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cE
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bn
	m.StepsLeft = c - 1
	cF = Fn1018(m, bo)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bo
	ds = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g))) = du
	m.StepsLeft = c - 1
	Fn8525(m, k, v, g+16, g+8, g, l2)
	a = m.M
	c = m.StepsLeft
aa:
	m.G0 = g + 48
	al = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bq = 0
	if base.B2i32(al == bq)|base.B2i32(al == 25542640) == bq {
		goto ab
	}
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cG
	dv = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cH {
		goto ad
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+420))
	B = b + 340
	C = b + 420
	am = 0
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	cJ = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = c - 1
	cK = Fn1015(m, cI, cJ)
	a = m.M
	c = m.StepsLeft
	if cK != 0 {
		p = am
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = c - 1
	cN = Fn1015(m, cL, cM)
	a = m.M
	c = m.StepsLeft
	if cN != 0 {
		p = am
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bs != cO {
		p = am
		goto f
	}
	if 0 < bs {
		p = 1
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = c - 1
	cR = Fn1015(m, cP, cQ)
	a = m.M
	c = m.StepsLeft
	p = base.B2i32(cR == 0)
f:
	if p != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	if l != 0 {
		goto af
	}
	bw = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	ao = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	if ao != 0 {
		goto ah
	}
	bx = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bx
	ap = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ap
	if ap != 0 {
		goto aj
	}
	by = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	dB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dD
	m.StepsLeft = c - 1
	Fn8535(m, e, b - -64, b+56, b+48, 0, l2)
	a = m.M
	c = m.StepsLeft
	goto a
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+428))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if base.B2i32(ab == 0)|base.B2i32(ab != bb) != 0 {
		af = ab
		ag = bb
		goto s
	}
	bc = 1
	ac = a9 + bc
	ad = ba + bc
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if y == 0 {
		af = y
		ag = ae
		goto s
	}
	bd = 1
	if y == ae {
		ac = ac + bd
		ad = ad + bd
		goto al
	}
	af = y
	ag = ae
s:
	if af-ag != 0 {
		goto d
	}
	goto S
T:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = bL
	bh = 8637602
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(j))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = bL
	goto U
V:
	m.StepsLeft = c - 1
	Fn1062(m, ai)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bM
	bj = 8637602
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(e))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bM
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = n
	if n != 0 {
		goto am
	}
	bl = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bl
	ak = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ak
	if ak != 0 {
		goto ao
	}
	bm = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bm
	dp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dr
	m.StepsLeft = c - 1
	Fn8535(m, e, b+136, b+128, b+120, 0, l2)
	a = m.M
	c = m.StepsLeft
	goto a
am:
	m.StepsLeft = c - 1
	cz = Fn1018(m, n)
	a = m.M
	c = m.StepsLeft
	bl = cz
	goto an
ao:
	m.StepsLeft = c - 1
	cA = Fn1018(m, ak)
	a = m.M
	c = m.StepsLeft
	bm = cA
	goto ap
Z:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = bN
	bp = 8637602
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(k))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = bN
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn1062(m, al)
	a = m.M
	c = m.StepsLeft
	goto ac
ad:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bO
	br = 8637602
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(e))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bO
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l
	if l != 0 {
		goto aq
	}
	bt = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bt
	an = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = an
	if an != 0 {
		goto as
	}
	bu = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bu
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8637602
	dy = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	m.StepsLeft = c - 1
	Fn8535(m, e, b+112, b+104, b+96, bv, l2)
	a = m.M
	c = m.StepsLeft
	goto a
aq:
	m.StepsLeft = c - 1
	cS = Fn1018(m, l)
	a = m.M
	c = m.StepsLeft
	bt = cS
	goto ar
as:
	m.StepsLeft = c - 1
	cT = Fn1018(m, an)
	a = m.M
	c = m.StepsLeft
	bu = cT
	goto at
af:
	m.StepsLeft = c - 1
	cU = Fn1018(m, l)
	a = m.M
	c = m.StepsLeft
	bw = cU
	goto ag
ah:
	m.StepsLeft = c - 1
	cV = Fn1018(m, ao)
	a = m.M
	c = m.StepsLeft
	bx = cV
	goto ai
aj:
	m.StepsLeft = c - 1
	cW = Fn1018(m, ap)
	a = m.M
	c = m.StepsLeft
	by = cW
	goto ak
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)+100))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if base.B2i32(at == 0)|base.B2i32(at != bz) != 0 {
		ax = at
		ay = bz
		goto t
	}
	au = as + 1
	av = 8522473
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if D == 0 {
		ax = D
		ay = aw
		goto t
	}
	bA = 1
	if D == aw {
		au = au + bA
		av = av + bA
		goto au
	}
	ax = D
	ay = aw
t:
	if ax-ay != 0 {
		goto av
	}
	az = 8637602
aw:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = c - 1
	cY = Fn1018(m, az)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	cZ = Fn1018(m, bB)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	c0 = Fn1018(m, bC)
	a = m.M
	c = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	m.StepsLeft = c - 1
	Fn8516(m, az, cY, bB, cZ, bC, c0, c1, c2, aR, bY, l1, l2)
	a = m.M
	c = m.StepsLeft
	goto L
av:
	az = as
	goto aw
}
func Fn8711(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dj, d, aX, aY, n, j, dk, z, aZ, af, dl, a0, a1, dm, dn int32
	var do, dp, a2, dq, dr, ds, a3, dt, as, at, a4, ag, a5, a6, a7, p int32
	var a8, a9, du, dv, dw, ba, dx, dy, dz, dA, dB, au, av, bb, bc, ah int32
	var bd, be, dC, dD, bf, bg, aw, bh, dE, bi, bj, ax, dF, dG, bk, ay int32
	var dH, az, dI, bl, dJ, bm, dK, bn, bo, bp, dL, bq, br, bs, aA, dM int32
	var bt, bu, bv, h, g, dN, bw, dO, dP, dQ, D, E, dR, dS, F, e int32
	var dT, dU, dV, dW, l, ai, aB, dX, dY, dZ, d0, d1, d2, bx, d3, d4 int32
	var d5, d6, d7, by, d8, d9, ea, eb, bz, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, bA, er, es, bB, et, eu, bC, bD int32
	var ev, ew, ex, ey, bE, ez, aC, eA, bF, eB, bG, bH, bI, bJ, eC, aD int32
	var eD, bK, bL, bM, eE, aE, eF, bN, bO, aF, aj, aG, aH, bP, bQ, aI int32
	var ak, bR, bS, aJ, eG, bT, aK, eH, eI, bU, bV, al, eJ, eK, bW, aL int32
	var bX, aM, eL, o, bY, aN, eM, x, bZ, eN, G, H, b0, I, J, b1 int32
	var f, A, eO, b2, eP, eQ, eR, K, L, b3, b4, q, am, b5, b6, b7 int32
	var eS, b8, eT, eU, aO, b9, ca, cb, eV, cc, eW, eX, N, B, cd, ce int32
	var eY, eZ, cf, cg, ch, e0, w, r, e1, e2, ci, e3, cj, O, c, e4 int32
	var ck, e5, e6, e7, P, Q, cl, cm, s, an, cn, co, cp, e8, cq, e9 int32
	var fa, aP, cr, cs, ct, fb, cu, fc, fd, R, S, fe, cv, ff, fg, fh int32
	var T, U, cw, cx, t, ao, cy, cz, cA, fi, cB, fj, fk, aQ, cC, cD int32
	var cE, fl, cF, fm, fn, V, W, cG, fo, cH, fp, fq, fr, X, Y, cI int32
	var cJ, u, ap, cK, cL, cM, fs, cN, ft, fu, aR, cO, cP, cQ, fv, cR int32
	var fw, fx, Z, aa, i, fy, cS, fz, fA, fB, ab, ac, cT, cU, v, aq int32
	var cV, cW, cX, fC, cY, fD, fE, aS, cZ, c0, c1, fF, c2, fG, fH, ad int32
	var ae, fI, C, fJ, fK, fL, fM, ar, c3, fN, aT, c4, c5, c6, c7, c8 int32
	var c9, fO, aU, fP, da, fQ, aV, db, dc, fR, dd, aW, de, fS, fT, df int32
	var fU, dg, fV, dh, fW, fX, fY int32
	var y, di int64
	_, _, _, _, _, _ = dI, e0, e3, fW, fX, fY
	k = 0
	dj = m.G0
	d = dj - 400
	m.G0 = d
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+268)) = y
	*(*uint8)(unsafe.Add(a, uint32(d)+264)) = uint8(k)
	di = 4294967321
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = di
	aX = 25808120
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = aX
	aY = 25808064
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+276)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+284)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = d + 296
	m.StepsLeft = b - 1
	n = Fn8670(m, d+244, l0, k)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+236)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 4825
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = 4826
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 4827
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = y
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = 4785074604081152
	j = d + 68
	dk = m.G0
	z = dk - 16
	m.G0 = z
	aZ = 1114112
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if af&1 == 0 {
		goto i
	}
	if af != 1 {
		goto L
	}
	a1 = -2
M:
	dm = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if dm|dn != 0 {
		goto i
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if do&1 != 0 {
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = dp + af<<2
	if k == a1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a2-4))) = k
	dr = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	ds = Fn8667(m, j, dr+1)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a3 + 1
	dt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(dt+a3<<2))) = 1114112
w:
	as = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if as == 0 {
		goto x
	}
	if as != 25542640 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = 0
x:
	m.G0 = z + 16
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = 2
	ag = base.I32_div_s(at, a4)
	if at < a4 {
		aw = k
		goto y
	}
	a5 = 3
	a6 = ag & a5
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a5) <= uint32(ag-1) {
		goto Q
	}
	bb = k
	bc = k
R:
	ah = a7 + bc<<3
	bd = bb
	be = a6
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = dC + bd - dD
	bg = be - 1
	if bg != 0 {
		ah = ah + 8
		bd = bf
		be = bg
		goto S
	}
	aw = bf
y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bh != 0 {
		goto T
	}
	bi = 0
U:
	if 30 <= bi+aw {
		goto V
	}
	bq = at
	br = l0
	bs = ag
W:
	if 2 <= bq {
		goto X
	}
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if al == 0 {
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if eJ == 0 {
		goto c
	}
	eK = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(eK)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	bW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if 0 < bW {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fS&4 == 0 {
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	df = fT - 4
	fU = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = fU - 1
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if dg != 0 {
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dh = fV - 4
	if dh == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	fW = Fn8670(m, l0, n, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fX = Fn8674(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fY = Fn8674(m, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 400
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	m.StepsLeft = b - 1
	Fn8668(m, j, z+4, 2)
	a = m.M
	b = m.StepsLeft
	goto x
L:
	dl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(dl+af<<2-8)))
	if k < a0 {
		goto i
	}
	a1 = a0
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(a2-8))) = aZ
	dq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dq - 1
	goto w
O:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	p = a7
	a8 = k
	a9 = k
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(p+28)))
	dv = *(*int32)(unsafe.Add(a, uint32(p+20)))
	dw = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ba = 4
	dx = *(*int32)(unsafe.Add(a, uint32(p+ba)))
	dy = *(*int32)(unsafe.Add(a, uint32(p+24)))
	dz = *(*int32)(unsafe.Add(a, uint32(p+16)))
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	dB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	au = du + (dv + (dw + (dx + a8))) - (dy + (dz + (dA + dB)))
	av = a9 + ba
	if ag&1073741820 != av {
		p = p + 32
		a8 = au
		a9 = av
		goto ab
	}
	if a6 == 0 {
		aw = au
		goto y
	}
	bb = au
	bc = av
	goto R
T:
	dE = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = dE
	goto U
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bj
	m.StepsLeft = b - 1
	ax = Fn8721(m, 34, d+4)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bj < dF {
		goto ac
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = 2
	ay = base.I32_div_s(dG, bk)
	dH = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = base.I32_div_s(dH, bk)
	dI = base.B2i32(az < ay)
	if az < ay {
		goto ad
	}
	bl = l0
ae:
	m.StepsLeft = b - 1
	dJ = Fn8695(m, j, bl)
	a = m.M
	b = m.StepsLeft
	if az < ay {
		goto af
	}
	bm = ax
ag:
	m.StepsLeft = b - 1
	dK = Fn8695(m, dJ, bm)
	a = m.M
	b = m.StepsLeft
	bn = d + 84
	bo = dK
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(bn)))
	dL = base.I32_div_s(bp, int32(2))
	bq = bp
	br = bo
	bs = dL
	goto W
ac:
	bn = l0 + 16
	bo = l0
	goto ah
ad:
	bl = ax
	goto ae
af:
	bm = l0
	goto ag
X:
	aA = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bt = dM + aA<<3
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if bu < bv {
		goto aj
	}
ak:
	bV = aA + 1
	if bV != bs {
		aA = bV
		goto ai
	}
	goto Y
aj:
	h = bu
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = d + 220
	if uint32(h) <= 55295 {
		goto am
	}
	if uint32(h) <= 65535 {
		goto an
	}
	if 1114111 < uint32(h) {
		D = 3596
		goto j
	}
	if 919551 < uint32(h) {
		D = 13540
		goto j
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[51]))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+dP<<1)+uint32(_consts[52]))))
	D = h&31 + dQ<<2
j:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[52]))))
	if E&8 == 0 {
		goto ao
	}
	F = int32(uint32(E)>>3) & 8190
	e = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[53]))))
	if base.I32_extend16_s(e) < 0 {
		goto ap
	}
	if h == 305 {
		goto a
	}
	if h != 105 {
		goto z
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[dW].(func(*base.Module, int32, int32))(m, dV, 73)
	a = m.M
	b = m.StepsLeft
a:
	bU = h + 1
	if bv != bU {
		h = bU
		goto al
	}
	goto ak
am:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[52]))))
	D = h&31 + dN<<2
	goto j
an:
	if uint32(h) < 56320 {
		goto aq
	}
	bw = 0
ar:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+bw)+uint32(_consts[52]))))
	D = h&31 + dO<<2
	goto j
aq:
	bw = 640
	goto ar
ao:
	if base.B2i32(E&3 == 0)|base.B2i32(uint32(E) < 128) != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[dS].(func(*base.Module, int32, int32))(m, dR, h+base.I32_extend16_s(E)>>7)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	l = F + 25593970
	ai = e & 1
	aB = e & 256
	if aB != 0 {
		goto as
	}
	if ai != 0 {
		goto at
	}
au:
	if e&2 != 0 {
		goto av
	}
aw:
	if e&4 != 0 {
		goto ax
	}
ay:
	if e&8 == 0 {
		goto az
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(e&7)+uint32(_consts[54]))))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(l+ep<<1))))
	bA = eq
aA:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	es = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[es].(func(*base.Module, int32, int32))(m, er, bA)
	a = m.M
	b = m.StepsLeft
	if e&16 == 0 {
		goto aB
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[54]))))
	if aB != 0 {
		bC = bB
		goto A
	}
	bE = bB
aC:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(l+bE<<1))))
	aC = ez
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	if e&1024 != 0 {
		goto aE
	}
	bF = aC
aF:
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[eB].(func(*base.Module, int32, int32))(m, eA, bF+h)
	a = m.M
	b = m.StepsLeft
aB:
	if e&64 == 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e&63)+uint32(_consts[54]))))
	if aB != 0 {
		bK = bG
		goto B
	}
	bH = bG
aG:
	bI = l + bH<<1
	bJ = 0
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	aD = eC & 15
	if base.B2i32(e&128 == bJ)|base.B2i32(aD == bJ) != 0 {
		aH = aD
		bP = bI + 2
		goto C
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e&127)+uint32(_consts[54]))))
	bO = aD
	aF = l + eD<<1
aH:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	aG = 30
	bQ = bO
	aI = aj&15<<1 + aF + int32(uint32(aj)>>3)&aG + int32(uint32(aj)>>7)&aG + int32(uint32(aj)>>11)&aG + 2
aI:
	ak = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 1
	bS = ak + bR
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+ak<<(uint(bR)%32)))))
	if aJ&64512 != 55296 {
		goto aK
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(aI+bS<<1))))
	bT = eG + aJ<<10 - 56613888
	aK = ak + 2
aL:
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	eI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[eI].(func(*base.Module, int32, int32))(m, eH, bT)
	a = m.M
	b = m.StepsLeft
	if aK < bQ {
		ak = aK
		goto aJ
	}
	goto a
ap:
	if h == 304 {
		goto a
	}
	if h != 73 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32, int32))(m, dT, 105)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	if aH == 0 {
		goto a
	}
	bQ = aH
	aI = bP
	goto aI
B:
	bL = l + bK<<2
	bM = 0
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+2)))
	aE = eE & 15
	if base.B2i32(e&128 == bM)|base.B2i32(aE == bM) != 0 {
		aH = aE
		bP = bL + 4
		goto C
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e&127)+uint32(_consts[54]))))
	bN = 2
	bO = aE
	aF = l + eF<<(uint(bN)%32) + bN
	goto aH
aM:
	if e&64 == 0 {
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(e&39)+uint32(_consts[54]))))
	bK = ey
	goto B
aN:
	if e&64 == 0 {
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e&39)+uint32(_consts[54]))))
	bH = ex
	goto aG
A:
	bD = l + bC<<2
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+2)))
	aC = ev<<16 | ew
	goto aD
aO:
	if e&16 == 0 {
		goto aM
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(e&7)+uint32(_consts[54]))))
	bC = eu
	goto A
az:
	if e&16 == 0 {
		goto aN
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(e&7)+uint32(_consts[54]))))
	bE = et
	goto aC
as:
	if ai != 0 {
		goto aP
	}
aQ:
	if e&2 != 0 {
		goto aR
	}
aS:
	if e&4 != 0 {
		goto aT
	}
aU:
	if e&8 == 0 {
		goto aO
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e&7)+uint32(_consts[54]))))
	bz = l + eb<<2
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+2)))
	bA = ec<<16 | ed
	goto aA
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[55]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[56]))))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32, int32))(m, dX, dY<<16|dZ)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[54]))))
	bx = l + d2<<2
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[d5].(func(*base.Module, int32, int32))(m, d1, d3<<16|d4)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e&3)+uint32(_consts[54]))))
	by = l + d7<<2
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(by)+2)))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[ea].(func(*base.Module, int32, int32))(m, d6, d8<<16|d9)
	a = m.M
	b = m.StepsLeft
	goto aU
at:
	ee = *(*int32)(unsafe.Add(a, uint32(g)))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[55]))))
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[eg].(func(*base.Module, int32, int32))(m, ee, ef)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[54]))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(l+ei<<1))))
	ek = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32, int32))(m, eh, ej)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(e&3)+uint32(_consts[54]))))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(l+em<<1))))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32, int32))(m, el, en)
	a = m.M
	b = m.StepsLeft
	goto ay
aE:
	bF = 0 - aC
	goto aF
aK:
	bT = aJ
	aK = bS
	goto aL
Z:
	aL = al
	bX = bW
	aM = k
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	o = *(*int32)(unsafe.Add(a, uint32(eL+aM<<2)))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	aN = base.I32_extend16_s(bY)
	if bY&17 != 0 {
		x = 0
		goto D
	}
	if aN&2 != 0 {
		x = o + 6
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	x = eM
D:
	bZ = 0
	eN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aN < bZ {
		goto aW
	}
	G = aN >> 5
aX:
	H = bZ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G <= H {
		dd = aL
		aW = bX
		goto aZ
	}
	b0 = 1
	I = H + b0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(x+H<<(uint(b0)%32)))))
	if J&64512 != 55296 {
		f = J
		A = I
		goto v
	}
	if I == G {
		f = J
		A = I
		goto v
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(x+I<<1))))
	if b1&64512 != 56320 {
		f = J
		A = I
		goto v
	}
	f = J<<10 + b1 - 56613888
	A = H + 2
v:
	if uint32(f) <= 55295 {
		goto a0
	}
	if uint32(f) <= 65535 {
		goto a1
	}
	if 1114111 < uint32(f) {
		K = 3596
		goto k
	}
	if 919551 < uint32(f) {
		K = 13540
		goto k
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[51]))))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+eQ<<1)+uint32(_consts[52]))))
	K = f&31 + eR<<2
k:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[52]))))
	if L&8 == 0 {
		goto a2
	}
	b3 = int32(uint32(L)>>3) & 8190
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(b3)+uint32(_consts[53]))))
	if 0 <= b4 {
		goto a3
	}
	if f == 73 {
		goto a4
	}
	if f == 304 {
		N = f
		goto d
	}
a3:
	q = b4 & 65535
	if q&512 != 0 {
		N = f
		goto d
	}
	am = b3 + 25593970
	if q&16 != 0 {
		goto a5
	}
	b5 = 0
a6:
	if b5 == 0 {
		goto a7
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[54]))))
	b7 = 0
	if q&256 == b7 {
		goto a8
	}
	b8 = am + b6<<2
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+2)))
	aO = eT<<16 | eU
a9:
	if q&1024 != 0 {
		goto ba
	}
	b9 = aO
bb:
	B = f + b9
l:
	if B == f {
		H = A
		goto aY
	}
	if uint32(f) < 65536 {
		goto bc
	}
	cd = -2
bd:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if ce&1 != 0 {
		goto be
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = base.I32_extend16_s(ce)
	if cf < 0 {
		goto bf
	}
	cg = cf >> 5
bg:
	ch = cg
bh:
	m.StepsLeft = b - 1
	e0 = Fn8759(m, d+4, 0, ch, x, 0, cd+A)
	a = m.M
	b = m.StepsLeft
	w = A
	r = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= 65535 {
		goto bi
	}
	if 1114111 < uint32(r) {
		goto bj
	}
	e1 = r&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(d)+398)) = uint16(e1)
	e2 = int32(uint32(r)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+396)) = uint16(e2)
	ci = 2
bk:
	m.StepsLeft = b - 1
	e3 = Fn8749(m, d+4, d+396, 0, ci)
	a = m.M
	b = m.StepsLeft
bj:
	if w != G {
		goto bl
	}
	fI = m.G0
	C = fI - 16
	m.G0 = C
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	fK = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if fJ|fK != 0 {
		goto b
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+20)))
	if fL&1 != 0 {
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if ar < 0 {
		goto bm
	}
	c3 = ar >> 5
bn:
	switch c3 - 1 {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if c9 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fO = Fn8936(m, c9, o)
	a = m.M
	b = m.StepsLeft
	if fO == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if aU == 0 {
		goto b
	}
	if aU != 25542640 {
		goto bq
	}
br:
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = 0
b:
	m.G0 = C + 16
	m.StepsLeft = b - 1
	Fn8693(m, n, d+4)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	fR = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = dc
	aW = fR
aZ:
	de = aM + 1
	if de < aW {
		aL = dd
		bX = aW
		aM = de
		goto aV
	}
	goto aa
aW:
	G = eN
	goto aX
d:
	B = N
	goto l
a0:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[52]))))
	K = f&31 + eO<<2
	goto k
a1:
	if uint32(f) < 56320 {
		goto bs
	}
	b2 = 0
bt:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+b2)+uint32(_consts[52]))))
	K = f&31 + eP<<2
	goto k
bs:
	b2 = 640
	goto bt
a2:
	if L&2 == 0 {
		N = f
		goto d
	}
	B = f + base.I32_extend16_s(L)>>7
	goto l
a4:
	B = 105
	goto l
F:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ca)%32))^int64(int32(-1)))&q)+uint32(_consts[54]))))
	if q&256 == 0 {
		goto bu
	}
	cc = am + cb<<2
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(cc)+2)))
	N = eW<<16 | eX
	goto d
bv:
	if q&1 == 0 {
		N = f
		goto d
	}
	ca = 0
	goto F
a5:
	b5 = L & 2
	goto a6
a7:
	if q&2 == 0 {
		goto bv
	}
	ca = 1
	goto F
a8:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(am+b6<<1))))
	aO = eS
	goto a9
ba:
	b9 = b7 - aO
	goto bb
bu:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(am+cb<<1))))
	B = eV
	goto l
bc:
	cd = -1
	goto bd
be:
	eY = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(eY)
	ch = 0
	goto bh
bf:
	cg = eZ
	goto bg
bi:
	*(*uint16)(unsafe.Add(a, uint32(d)+396)) = uint16(r)
	ci = 1
	goto bk
bl:
	cj = 1
	O = w + cj
	c = int32(*(*uint16)(unsafe.Add(a, uint32(x+w<<(uint(cj)%32)))))
	if c&64512 != 55296 {
		goto bw
	}
	if O == G {
		goto bx
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(x+O<<1))))
	if cG&64512 != 56320 {
		goto by
	}
	i = c<<10 + cG - 56613888
	if uint32(i) <= 55295 {
		goto bz
	}
	if uint32(i) <= 65535 {
		goto bA
	}
	if 1114111 < uint32(i) {
		ab = 3596
		goto n
	}
	if 919551 < uint32(i) {
		ab = 13540
		goto n
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>10)&4194302)+uint32(_consts[51]))))
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&126+fA<<1)+uint32(_consts[52]))))
	ab = i&31 + fB<<2
n:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[52]))))
	if ac&8 == 0 {
		goto bB
	}
	cT = int32(uint32(ac)>>3) & 8190
	cU = int32(*(*int16)(unsafe.Add(a, uint32(cT)+uint32(_consts[53]))))
	if 0 <= cU {
		goto bC
	}
	if i == 73 {
		goto bD
	}
	if i == 304 {
		ad = i
		goto e
	}
bC:
	v = cU & 65535
	if v&512 != 0 {
		ad = i
		goto e
	}
	aq = cT + 25593970
	if v&16 != 0 {
		goto bE
	}
	cV = 0
bF:
	if cV == 0 {
		goto bG
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[54]))))
	cX = 0
	if v&256 == cX {
		goto bH
	}
	cY = aq + cW<<2
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(cY)+2)))
	aS = fD<<16 | fE
bI:
	if v&1024 != 0 {
		goto bJ
	}
	cZ = aS
bK:
	ae = i + cZ
o:
	w = w + 2
	r = ae
	goto m
bw:
	if uint32(c) <= 55295 {
		goto bL
	}
	if uint32(c) <= 65535 {
		goto bM
	}
	if 1114111 < uint32(c) {
		P = 3596
		goto p
	}
	if 919551 < uint32(c) {
		P = 13540
		goto p
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[51]))))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+e6<<1)+uint32(_consts[52]))))
	P = c&31 + e7<<2
p:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[52]))))
	if Q&8 == 0 {
		goto bN
	}
	cl = int32(uint32(Q)>>3) & 8190
	cm = int32(*(*int16)(unsafe.Add(a, uint32(cl)+uint32(_consts[53]))))
	if 0 <= cm {
		goto bO
	}
	if c == 73 {
		goto bP
	}
	if c == 304 {
		R = c
		goto f
	}
bO:
	s = cm & 65535
	if s&512 != 0 {
		R = c
		goto f
	}
	an = cl + 25593970
	if s&16 != 0 {
		goto bQ
	}
	cn = 0
bR:
	if cn == 0 {
		goto bS
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[54]))))
	cp = 0
	if s&256 == cp {
		goto bT
	}
	cq = an + co<<2
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+2)))
	aP = e9<<16 | fa
bU:
	if s&1024 != 0 {
		goto bV
	}
	cr = aP
bW:
	S = c + cr
q:
	w = O
	r = S
	goto m
f:
	S = R
	goto q
bL:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[52]))))
	P = c&31 + e4<<2
	goto p
bM:
	if uint32(c) < 56320 {
		goto bX
	}
	ck = 0
bY:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ck)+uint32(_consts[52]))))
	P = c&31 + e5<<2
	goto p
bX:
	ck = 640
	goto bY
bN:
	if Q&2 == 0 {
		R = c
		goto f
	}
	S = c + base.I32_extend16_s(Q)>>7
	goto q
bP:
	S = 105
	goto q
G:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(cs)%32))^int64(int32(-1)))&s)+uint32(_consts[54]))))
	if s&256 == 0 {
		goto bZ
	}
	cu = an + ct<<2
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+2)))
	R = fc<<16 | fd
	goto f
b0:
	if s&1 == 0 {
		R = c
		goto f
	}
	cs = 0
	goto G
bQ:
	cn = Q & 2
	goto bR
bS:
	if s&2 == 0 {
		goto b0
	}
	cs = 1
	goto G
bT:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(an+co<<1))))
	aP = e8
	goto bU
bV:
	cr = cp - aP
	goto bW
bZ:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(an+ct<<1))))
	S = fb
	goto q
bx:
	if uint32(c) <= 55295 {
		goto b1
	}
	if uint32(c) <= 65535 {
		goto b2
	}
	if 1114111 < uint32(c) {
		T = 3596
		goto r
	}
	if 919551 < uint32(c) {
		T = 13540
		goto r
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[51]))))
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+fg<<1)+uint32(_consts[52]))))
	T = c&31 + fh<<2
r:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[52]))))
	if U&8 == 0 {
		goto b3
	}
	cw = int32(uint32(U)>>3) & 8190
	cx = int32(*(*int16)(unsafe.Add(a, uint32(cw)+uint32(_consts[53]))))
	if 0 <= cx {
		goto b4
	}
	if c == 73 {
		goto b5
	}
	if c == 304 {
		V = c
		goto g
	}
b4:
	t = cx & 65535
	if t&512 != 0 {
		V = c
		goto g
	}
	ao = cw + 25593970
	if t&16 != 0 {
		goto b6
	}
	cy = 0
b7:
	if cy == 0 {
		goto b8
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[54]))))
	cA = 0
	if t&256 == cA {
		goto b9
	}
	cB = ao + cz<<2
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+2)))
	aQ = fj<<16 | fk
ca:
	if t&1024 != 0 {
		goto cb
	}
	cC = aQ
cc:
	W = c + cC
s:
	w = O
	r = W
	goto m
g:
	W = V
	goto s
b1:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[52]))))
	T = c&31 + fe<<2
	goto r
b2:
	if uint32(c) < 56320 {
		goto cd
	}
	cv = 0
ce:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+cv)+uint32(_consts[52]))))
	T = c&31 + ff<<2
	goto r
cd:
	cv = 640
	goto ce
b3:
	if U&2 == 0 {
		V = c
		goto g
	}
	W = c + base.I32_extend16_s(U)>>7
	goto s
b5:
	W = 105
	goto s
H:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(cD)%32))^int64(int32(-1)))&t)+uint32(_consts[54]))))
	if t&256 == 0 {
		goto cf
	}
	cF = ao + cE<<2
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(cF)+2)))
	V = fm<<16 | fn
	goto g
cg:
	if t&1 == 0 {
		V = c
		goto g
	}
	cD = 0
	goto H
b6:
	cy = U & 2
	goto b7
b8:
	if t&2 == 0 {
		goto cg
	}
	cD = 1
	goto H
b9:
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(ao+cz<<1))))
	aQ = fi
	goto ca
cb:
	cC = cA - aQ
	goto cc
cf:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(ao+cE<<1))))
	W = fl
	goto s
by:
	if uint32(c) <= 55295 {
		goto ch
	}
	if uint32(c) <= 65535 {
		goto ci
	}
	if 1114111 < uint32(c) {
		X = 3596
		goto t
	}
	if 919551 < uint32(c) {
		X = 13540
		goto t
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[51]))))
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+fq<<1)+uint32(_consts[52]))))
	X = c&31 + fr<<2
t:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[52]))))
	if Y&8 == 0 {
		goto cj
	}
	cI = int32(uint32(Y)>>3) & 8190
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(cI)+uint32(_consts[53]))))
	if 0 <= cJ {
		goto ck
	}
	if c == 73 {
		goto cl
	}
	if c == 304 {
		Z = c
		goto h
	}
ck:
	u = cJ & 65535
	if u&512 != 0 {
		Z = c
		goto h
	}
	ap = cI + 25593970
	if u&16 != 0 {
		goto cm
	}
	cK = 0
cn:
	if cK == 0 {
		goto co
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[54]))))
	cM = 0
	if u&256 == cM {
		goto cp
	}
	cN = ap + cL<<2
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(cN))))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+2)))
	aR = ft<<16 | fu
cq:
	if u&1024 != 0 {
		goto cr
	}
	cO = aR
cs:
	aa = c + cO
u:
	w = O
	r = aa
	goto m
h:
	aa = Z
	goto u
ch:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[52]))))
	X = c&31 + fo<<2
	goto t
ci:
	if uint32(c) < 56320 {
		goto ct
	}
	cH = 0
cu:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+cH)+uint32(_consts[52]))))
	X = c&31 + fp<<2
	goto t
ct:
	cH = 640
	goto cu
cj:
	if Y&2 == 0 {
		Z = c
		goto h
	}
	aa = c + base.I32_extend16_s(Y)>>7
	goto u
cl:
	aa = 105
	goto u
I:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(cP)%32))^int64(int32(-1)))&u)+uint32(_consts[54]))))
	if u&256 == 0 {
		goto cv
	}
	cR = ap + cQ<<2
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(cR)+2)))
	Z = fw<<16 | fx
	goto h
cw:
	if u&1 == 0 {
		Z = c
		goto h
	}
	cP = 0
	goto I
cm:
	cK = Y & 2
	goto cn
co:
	if u&2 == 0 {
		goto cw
	}
	cP = 1
	goto I
cp:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(ap+cL<<1))))
	aR = fs
	goto cq
cr:
	cO = cM - aR
	goto cs
cv:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(ap+cQ<<1))))
	aa = fv
	goto u
e:
	ae = ad
	goto o
bz:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454)+uint32(_consts[52]))))
	ab = i&31 + fy<<2
	goto n
bA:
	if uint32(i) < 56320 {
		goto cx
	}
	cS = 0
cy:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454+cS)+uint32(_consts[52]))))
	ab = i&31 + fz<<2
	goto n
cx:
	cS = 640
	goto cy
bB:
	if ac&2 == 0 {
		ad = i
		goto e
	}
	ae = i + base.I32_extend16_s(ac)>>7
	goto o
bD:
	ae = 105
	goto o
J:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(c0)%32))^int64(int32(-1)))&v)+uint32(_consts[54]))))
	if v&256 == 0 {
		goto cz
	}
	c2 = aq + c1<<2
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+2)))
	ad = fG<<16 | fH
	goto e
cA:
	if v&1 == 0 {
		ad = i
		goto e
	}
	c0 = 0
	goto J
bE:
	cV = ac & 2
	goto bF
bG:
	if v&2 == 0 {
		goto cA
	}
	c0 = 1
	goto J
bH:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(aq+cW<<1))))
	aS = fC
	goto bI
bJ:
	cZ = cX - aS
	goto bK
cz:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(aq+c1<<1))))
	ae = fF
	goto o
K:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aV + 1
	db = 2
	m.StepsLeft = b - 1
	Fn8696(m, n, C+4, db, db)
	a = m.M
	b = m.StepsLeft
	goto b
bo:
	fP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ar&2 != 0 {
		goto cB
	}
	da = fP
cC:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	aV = fQ
	goto K
bp:
	fN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ar&2 != 0 {
		goto cD
	}
	aT = fN
cE:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if c4&64512 != 55296 {
		goto E
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+2)))
	if c5&64512 != 56320 {
		goto E
	}
	c6 = 1114111
	c7 = c4<<10 + c5 - 56613888
	if uint32(c6) <= uint32(c7) {
		goto cF
	}
	c8 = c7
cG:
	aV = c8
	goto K
bm:
	c3 = fM
	goto bn
cD:
	aT = o + 6
	goto cE
cF:
	c8 = c6
	goto cG
bq:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto br
cB:
	da = o + 6
	goto cC
}
func Fn9481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eT, X, eU, bm, d, cF, eV, x, eW, bn, cG, cH, cI, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, y, fa, bo, cJ, cK int32
	var cL, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, cM, fn, z int32
	var fo, bp, cN, cO, cP, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, cQ, O, ar, bq, cR, br, cS, cT, fC, e, u, h, fD, G int32
	var i, as, l, Y, Z, bs, fE, fF, n, fG, aa, fH, cU, fI, at, bt int32
	var cV, bu, cW, fJ, cX, fK, fL, fM, fN, fO, cY, fP, fQ, fR, fS, fT int32
	var fU, fV, c, fW, fX, P, cZ, fY, A, fZ, f0, f1, k, f2, f3, f4 int32
	var bv, c0, c1, au, av, c2, f5, f6, c3, aw, bw, c4, c5, q, v, B int32
	var bx, f7, c6, ax, ay, c7, f8, f9, c8, az, by, c9, C, H, I, da int32
	var ga, J, ab, K, gb, gc, bz, gd, ge, o, w, gf, ac, gg, db, gh int32
	var aA, bA, dc, bB, dd, gi, de, gj, gk, gl, gm, gn, df, gp, gq, gr int32
	var gs, gt, gu, gv, f, gw, gx, bC, dg, bD, bE, bF, aB, dh, bG, bH int32
	var aC, bI, di, bJ, bK, bL, aD, dj, bM, bN, dk, dl, gy, gz, ad, gA int32
	var dm, dn, do, dp, N, bO, dq, bP, bQ, bR, aE, dr, bS, bT, aF, aG int32
	var bU, ds, gB, gC, Q, aH, gD, dt, D, gE, gF, gG, gH, gI, du, dv int32
	var bV, r, s, dw, aI, gJ, dx, bW, dy, aJ, dz, dA, gK, gL, aK, gM int32
	var gN, bX, dB, gO, dC, dD, aL, dE, gP, dF, dG, bY, ae, aM, bZ, aN int32
	var gQ, dH, R, aO, gR, dI, aP, dJ, b0, dK, dL, dM, gS, aQ, E, aR int32
	var dN, dO, aS, dP, dQ, aT, dR, aU, aV, gT, b1, gU, dS, gV, dT, gW int32
	var b2, dU, aW, dV, gX, dW, aX, S, T, aY, aZ, j, gY, g, b3, gZ int32
	var af, g0, g1, g2, dX, dY, g3, b4, b5, g4, g5, ag, g6, g7, g8, g9 int32
	var ha, hb, dZ, d0, hc, a0, L, hd, ah, ai, d1, he, aj, d2, hf, d3 int32
	var hg, b6, a1, hh, d4, hi, a2, a3, hj, d5, hk, b7, a4, hl, d6, hm int32
	var a5, d7, d8, d9, b8, hn, b9, ea, eb, ho, ca, ec, hp, ed, a6, hq int32
	var ee, ef, cb, cc, cd, ce, eg, eh, hr, hs, ht, ei, hu, U, hv, cf int32
	var cg, a7, hw, hx, t, a8, hy, ch, ci, hz, ej, cj, ck, ek, el, em int32
	var cl, cm, hA, en, cn, co, cp, hB, eo, ep, cq, cr, eq, er, es, et int32
	var cs, ct, hC, eu, ev, cu, hD, ew, cv, hE, hF, a9, hG, ex, ey, ez int32
	var cw, cx, cy, ak, al, am, an, ao, cz, ba, cA, cB, cC, eA, bb, hH int32
	var eB, cD, eC, bc, eD, eE, hI, hJ, bd, be, bf, bg, eF, eG, eH, eI int32
	var V, p, W, eJ, bh, hK, eK, cE, eL, bi, eM, eN, hL, hM, ap, aq int32
	var hN, eO, eP, eQ, hO, eR, hP, hQ int64
	var bj, bk, eS, bl float64
	_, _, _, _, _, _, _ = e4, e8, fi, fm, fw, fA, g0
	F = 0
	eT = m.G0
	X = eT - 16
	m.G0 = X
	eU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < eU {
		ap = F
		aq = X
		goto i
	}
	bm = 0
	m.StepsLeft = b - 1
	d = Fn8848(m, bm, bm, 8536756, 2, l2)
	a = m.M
	b = m.StepsLeft
	cF = 8536743
	eV = m.G0
	x = eV - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cF
	if l2 == bm {
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eW {
		goto d
	}
	if d == 0 {
		goto Y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(bn&-268435456 != 536870912)&base.B2i32(bn&-536870912 != 1073741824) == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
d:
	m.G0 = x + 16
	e9 = m.G0
	y = e9 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l0
	if l2 == 0 {
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fa {
		goto e
	}
	if d == 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(bo&-268435456 != 536870912)&base.B2i32(bo&-536870912 != 1073741824) == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
e:
	m.G0 = y + 16
	cM = 8449541
	fn = m.G0
	z = fn - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cM
	if l2 == 0 {
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fo {
		goto f
	}
	if d == 0 {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(bp&-268435456 != 536870912)&base.B2i32(bp&-536870912 != 1073741824) == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
f:
	m.G0 = z + 16
	fB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fB {
		V = F
		p = d
		W = X
		goto x
	}
	cQ = 8
	if d == 0 {
		ar = cQ
		bq = F
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if O <= 0 {
		ar = cQ
		bq = O
		goto y
	}
	if 536870911 < uint32(O) {
		goto ae
	}
	ar = O
	bq = O
y:
	m.StepsLeft = b - 1
	cR = Fn1061(m, ar<<2)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		br = cR
		cS = ar
		cT = bq
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	eF = F
	eG = F
	eH = d
	eI = X
af:
	m.StepsLeft = b - 1
	Fn1062(m, eG)
	a = m.M
	b = m.StepsLeft
	V = eF
	p = eH
	W = eI
x:
	if p == 0 {
		ap = V
		aq = W
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eJ != 0 {
		goto ag
	}
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eL = 0
	if base.B2i32(cE == eL)|base.B2i32(cE == 25542640) == eL {
		goto ai
	}
aj:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eM = 0
	if base.B2i32(bi == 25542640)|base.B2i32(bi == eM)|base.B2i32(bi == p+20) == eM {
		goto ak
	}
al:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = eN
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = eN
	hL = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if base.B2i32(p == 25542640)|base.B2i32(hL != 19700503) != 0 {
		ap = V
		aq = W
		goto i
	}
	hM = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if hM != 19641227 {
		ap = V
		aq = W
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	ap = V
	aq = W
i:
	m.G0 = aq + 16
	m.StepsLeft = b
	return ap
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = x + 8
	m.StepsLeft = b - 1
	cI = Fn8891(m, cG+20, bn, x+4, cH)
	a = m.M
	b = m.StepsLeft
	if cI == -1 {
		goto am
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	e8 = Fn8846(m, cG, cI, e5, -1, e6, e7, 0, d, l2)
	a = m.M
	b = m.StepsLeft
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cF
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if eX == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	eY = Fn8856(m, d, cH, x+12, l2)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eZ {
		goto A
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	e4 = Fn8846(m, eY, e0, e1, -1, e2, e3, 0, d, l2)
	a = m.M
	b = m.StepsLeft
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = y + 8
	m.StepsLeft = b - 1
	cL = Fn8891(m, cJ+20, bo, y+4, cK)
	a = m.M
	b = m.StepsLeft
	if cL == -1 {
		goto an
	}
	fj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	fm = Fn8846(m, cJ, cL, fj, -1, fk, fl, 0, d, l2)
	a = m.M
	b = m.StepsLeft
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto e
an:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l0
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if fb == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	fc = Fn8856(m, d, cK, y+12, l2)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fd {
		goto B
	}
	fe = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fh = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	fi = Fn8846(m, fc, fe, ff, -1, fg, fh, 0, d, l2)
	a = m.M
	b = m.StepsLeft
	goto e
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto f
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = z + 8
	m.StepsLeft = b - 1
	cP = Fn8891(m, cN+20, bp, z+4, cO)
	a = m.M
	b = m.StepsLeft
	if cP == -1 {
		goto ao
	}
	fx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	fA = Fn8846(m, cN, cP, fx, -1, fy, fz, 0, d, l2)
	a = m.M
	b = m.StepsLeft
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cM
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if fp == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	fq = Fn8856(m, d, cO, z+12, l2)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fr {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	fv = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	fw = Fn8846(m, fq, fs, ft, -1, fu, fv, 0, d, l2)
	a = m.M
	b = m.StepsLeft
	goto f
z:
	fC = l1
	e = l2
	u = F
	h = br
	fD = br
	G = cS
	i = d
	as = 25542640
	l = 2147483647
	Y = cT
	Z = X
	bs = F
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto aq
	}
	fE = *(*int32)(unsafe.Add(a, uint32(i)+104))
	fF = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if fE < fF-1 {
		goto ar
	}
	if fC == 0 {
		goto as
	}
	if 0 < u {
		R = u
		aO = Y
		goto D
	}
	aX = 0
	S = h
	T = as
	aY = Y
	aZ = bs
o:
	m.StepsLeft = b - 1
	j = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	ey = 0
	if T == 25542640 {
		bd = ey
		be = S
		bf = i
		bg = Z
		goto E
	}
	cw = ey
	cx = S
	cy = T
F:
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	bd = cw
	be = cx
	bf = i
	bg = Z
E:
	if be == 25542640 {
		V = bd
		p = bf
		W = bg
		goto x
	}
	eF = bd
	eG = be
	eH = bf
	eI = bg
	goto af
ae:
	br = 25542640
	cS = 0
	cT = O
	goto z
au:
	bd = 0
	be = ba
	bf = i
	bg = Z
	goto E
p:
	if c == 0 {
		goto q
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eA != 0 {
		goto av
	}
aw:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eC = 0
	if base.B2i32(cD == eC)|base.B2i32(cD == 25542640) == eC {
		goto ax
	}
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eD = 0
	if base.B2i32(bc == 25542640)|base.B2i32(bc == eD)|base.B2i32(bc == c+20) == eD {
		goto az
	}
aA:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eE
	hI = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(hI != 19700503) != 0 {
		goto q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if hJ != 19641227 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
q:
	if cB != 0 {
		u = cz
		h = ba
		G = cA
		l = cC
		goto ap
	}
	goto au
aB:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	cz = u
	ba = h
	cA = G
	cB = n
	cC = l
	goto p
g:
	cz = ak
	ba = am
	cA = al
	cB = ao
	cC = an
	goto p
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	ak = J
	al = ab
	am = K
	an = l
	ao = 0
	goto g
H:
	ak = J
	al = ab
	am = K
	an = l
	ao = 0
	goto g
aC:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	ez = 0
	cw = ez
	cx = h
	cy = ez
	goto F
aq:
	aX = 0
	S = fD
	T = as
	aY = Y
	aZ = bs
	goto o
ar:
	n = 0
	fG = m.G0
	aa = fG - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = n
	if e == n {
		c = n
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < fH {
		c = n
		goto b
	}
	if i == 0 {
		goto aD
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+104))
	fI = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if cU == fI-1 {
		goto aE
	}
	at = cU + 1
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = at
	bt = *(*int32)(unsafe.Add(a, uint32(i)+88))
	cV = int32(uint32(bt) >> 28)
	if 14 < uint32(cV) {
		c = n
		goto b
	}
	bu = int32(1) << (uint(cV) % 32)
	if bu&16579 == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	fN = Fn8839(m, n, i, e)
	a = m.M
	b = m.StepsLeft
	c = fN
b:
	m.G0 = aa + 16
	fW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < fW {
		cz = u
		ba = h
		cA = G
		cB = n
		cC = l
		goto p
	}
	if c != 0 {
		goto aG
	}
	P = 0
aH:
	cZ = Z + 12
	fY = m.G0
	A = fY - 128
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, A, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hN = Fn1007(m, A, 10, 1, 2147483648)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		goto aI
	}
aJ:
	m.G0 = A + 128
	k = base.I32_wrap_i64(hN)
	f2 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.StepsLeft = b - 1
	f3 = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(f2-P != f3)|base.B2i32(k < 0) != 0 {
		goto aB
	}
	if k < u {
		goto aK
	}
	if k < G {
		goto I
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < f4 {
		goto I
	}
	if 1073741823 < G {
		bw = 1
		goto J
	}
	bv = 1
	c0 = G << (uint(bv) % 32)
	c1 = k + bv
	if c1 < c0 {
		goto aL
	}
	au = c1
aM:
	if 536870911 < uint32(au) {
		bw = bv
		goto J
	}
	av = au << 2
	c2 = 25542640
	if h == c2 {
		goto aN
	}
	if av == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	f6 = Fn1064(m, h, av)
	a = m.M
	b = m.StepsLeft
	c3 = f6
aP:
	aw = c3
K:
	if aw != 0 {
		c4 = au
		c5 = aw
		goto aQ
	}
	bw = 7
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
I:
	c4 = G
	c5 = h
aQ:
	q = u
	v = c4
	B = c5
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = q + 1
	if base.B2i32(q < v)&base.B2i32(-1 <= q) != 0 {
		goto L
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < f7 {
		C = q
		H = v
		I = B
		goto h
	}
	if q <= -2 {
		goto aS
	}
	if q < v {
		goto L
	}
	if 1073741824 <= v {
		goto aT
	}
	c6 = v << 1
	if bx < c6 {
		goto aU
	}
	ax = bx
aV:
	if 536870912 <= uint32(ax) {
		goto aW
	}
	ay = ax << 2
	c7 = 25542640
	if B == c7 {
		goto aX
	}
	if ay == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	f9 = Fn1064(m, B, ay)
	a = m.M
	b = m.StepsLeft
	c8 = f9
aZ:
	az = c8
M:
	if az != 0 {
		by = az
		c9 = ax
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	C = q
	H = v
	I = B
h:
	if C <= k {
		q = C
		v = H
		B = I
		goto aR
	}
	da = 0
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	if da < ga {
		ak = C
		al = H
		am = I
		an = l
		ao = da
		goto g
	}
	J = C
	ab = H
	K = I
a0:
	gb = base.B2i32(J <= k)
	if gb == 0 {
		goto a1
	}
a2:
	bz = 0
	if c == bz {
		bX = bz
		goto r
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ge-1 <= gd {
		bX = bz
		goto r
	}
	o = 1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 0
	gf = m.G0
	ac = gf - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = w
	if e == w {
		f = w
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < gg {
		f = w
		goto c
	}
	if c == 0 {
		goto a4
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if db == gh-1 {
		goto a5
	}
	aA = db + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aA
	bA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dc = int32(uint32(bA) >> 28)
	if 14 < uint32(dc) {
		f = w
		goto c
	}
	bB = int32(1) << (uint(dc) % 32)
	if bB&16579 == 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	gm = Fn8839(m, w, c, e)
	a = m.M
	b = m.StepsLeft
	f = gm
c:
	m.G0 = ac + 16
	gw = *(*int32)(unsafe.Add(a, uint32(e)))
	if gw <= 0 {
		goto a7
	}
a8:
	bV = 0
	if f == bV {
		ak = J
		al = ab
		am = K
		an = l
		ao = bV
		goto g
	}
	r = o
	s = bV
a:
	dw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dw != 0 {
		goto a9
	}
ba:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dy = 0
	if base.B2i32(bW == dy)|base.B2i32(bW == 25542640) == dy {
		goto bb
	}
bc:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dz = 0
	if base.B2i32(aJ == 25542640)|base.B2i32(aJ == dz)|base.B2i32(aJ == f+20) == dz {
		goto bd
	}
be:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dA
	gK = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(gK != 19700503) != 0 {
		goto O
	}
	gL = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if gL != 19641227 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		aK = r
		goto s
	}
	goto H
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	c = n
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	c = n
	goto b
bf:
	fO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cY = 12
	m.StepsLeft = b - 1
	fP = Fn8892(m, fO+20, bt, at, aa+cY)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(i)+104))
	fT = *(*int32)(unsafe.Add(a, uint32(i+cY)))
	fU = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	fV = Fn8846(m, fQ, fP, fR, fS, fT, fU, 0, n, e)
	a = m.M
	b = m.StepsLeft
	c = fV
	goto b
aF:
	if bu&52 != 0 {
		goto bf
	}
	if bu&768 == 0 {
		c = n
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	fJ = Fn8894(m, cW+20, bt, at)
	a = m.M
	b = m.StepsLeft
	cX = 0
	fK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	fL = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	fM = Fn8846(m, cW, fJ, cX, at, fK, fL, cX, n, e)
	a = m.M
	b = m.StepsLeft
	c = fM
	goto b
aG:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	P = fX
	goto aH
aI:
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+104))
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fZ + (P + (f0 - f1))
	goto aJ
aK:
	J = u
	ab = G
	K = h
	goto a0
aL:
	au = c0
	goto aM
aN:
	if av == 0 {
		c3 = c2
		goto aP
	}
	m.StepsLeft = b - 1
	f5 = Fn1061(m, av)
	a = m.M
	b = m.StepsLeft
	aw = f5
	goto K
aO:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	aw = 25542640
	goto K
N:
	*(*int32)(unsafe.Add(a, uint32(by+q<<2))) = 0
	C = bx
	H = c9
	I = by
	goto h
L:
	by = B
	c9 = v
	goto N
aS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	C = q
	H = v
	I = B
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	C = q
	H = v
	I = B
	goto h
aU:
	ax = c6
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	C = q
	H = v
	I = B
	goto h
aX:
	if ay == 0 {
		c8 = c7
		goto aZ
	}
	m.StepsLeft = b - 1
	f8 = Fn1061(m, ay)
	a = m.M
	b = m.StepsLeft
	az = f8
	goto M
aY:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	az = 25542640
	goto M
a1:
	gc = *(*int32)(unsafe.Add(a, uint32(K+k<<2)))
	if gc != 0 {
		goto G
	}
	goto a2
r:
	if J <= k {
		goto P
	}
	dB = K + k<<2
	gO = *(*int32)(unsafe.Add(a, uint32(dB)))
	if gO != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = -2147483391
P:
	if bX == 0 {
		goto bg
	}
	if k < l {
		goto bh
	}
	dC = l
bi:
	dD = dC
bj:
	ak = J
	al = ab
	am = K
	an = dD
	ao = 1
	goto g
bk:
	bX = base.B2i32(aK&255 == 0)
	goto r
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	f = w
	goto c
a5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	f = w
	goto c
bl:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = 12
	m.StepsLeft = b - 1
	gp = Fn8892(m, gn+20, bA, aA, ac+df)
	a = m.M
	b = m.StepsLeft
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gt = *(*int32)(unsafe.Add(a, uint32(c+df)))
	gu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	gv = Fn8846(m, gq, gp, gr, gs, gt, gu, 0, w, e)
	a = m.M
	b = m.StepsLeft
	f = gv
	goto c
a6:
	if bB&52 != 0 {
		goto bl
	}
	if bB&768 == 0 {
		f = w
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	gi = Fn8894(m, dd+20, bA, aA)
	a = m.M
	b = m.StepsLeft
	de = 0
	gj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gk = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	gl = Fn8846(m, dd, gi, de, aA, gj, gk, de, w, e)
	a = m.M
	b = m.StepsLeft
	f = gl
	goto c
s:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if gM < gN-1 {
		o = aK
		goto a3
	}
	goto bk
a7:
	if f == 0 {
		goto bm
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	di = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(bI == 0)|base.B2i32(bI != di) != 0 {
		bM = bI
		bN = di
		goto Q
	}
	bJ = aC + 1
	bK = 8409140
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if aD == 0 {
		bM = aD
		bN = bL
		goto Q
	}
	dj = 1
	if aD == bL {
		bJ = bJ + dj
		bK = bK + dj
		goto bn
	}
	bM = aD
	bN = bL
Q:
	if bM-bN == 0 {
		goto bo
	}
	N = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if base.B2i32(bO == 0)|base.B2i32(bO != dq) != 0 {
		bS = bO
		bT = dq
		goto R
	}
	bP = aC + 1
	bQ = 8529795
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if aE == 0 {
		bS = aE
		bT = bR
		goto R
	}
	dr = 1
	if aE == bR {
		bP = bP + dr
		bQ = bQ + dr
		goto bp
	}
	bS = aE
	bT = bR
R:
	if bS-bT != 0 {
		r = o
		s = N
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if aG&-268435456 == 1610612736 {
		goto bq
	}
	if aG != 0 {
		goto br
	}
	dt = 25856192
bs:
	D = dt + 4
j:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if gE != 102 {
		r = o
		s = N
		goto a
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(D)+2)))
	if gF != 97 {
		r = o
		s = N
		goto a
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if gG != 108 {
		r = o
		s = N
		goto a
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if gH != 115 {
		r = o
		s = N
		goto a
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	if gI != 101 {
		goto bt
	}
	du = 0
bu:
	r = du
	s = N
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	goto a8
bm:
	gx = 0
	bC = int32(*(*uint8)(unsafe.Add(a, 0)))
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(bC == gx)|base.B2i32(bC != dg) != 0 {
		bG = bC
		bH = dg
		goto T
	}
	bD = 1
	bE = 8409140
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if aB == 0 {
		bG = aB
		bH = bF
		goto T
	}
	dh = 1
	if aB == bF {
		bD = bD + dh
		bE = bE + dh
		goto bv
	}
	bG = aB
	bH = bF
T:
	if bG-bH != 0 {
		aK = o
		goto s
	}
	dv = 1
	goto S
bo:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if dk&-268435456 != -536870912 {
		goto bw
	}
	dl = dk & 268435455
	if dl != 0 {
		goto bx
	}
	ad = 25856200
by:
	gA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if gA != 3 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if uint32(dm-32) < 4294967265 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if uint32(dn-32768) < 4294901760 {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 4294967283 < uint32(do-13) {
		goto bz
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	r = o
	s = 0
	goto a
bw:
	dv = 17
	goto S
bz:
	dp = 1
	if J <= k {
		r = o
		s = dp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K+k<<2))) = do<<8 | dn<<16 | dm
	r = o
	s = dp
	goto a
bx:
	gy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+24))
	ad = gz + dl<<2
	goto by
bq:
	bU = aG & 268435455
	ds = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	if bU < ds {
		goto bA
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	Q = gC + (bU-ds)<<1
bB:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if aH&64512 != 56320 {
		goto bC
	}
	if uint32(aH) <= 57326 {
		goto bD
	}
	if uint32(aH) <= 57342 {
		goto bE
	}
	D = Q + 6
	goto j
bA:
	gB = *(*int32)(unsafe.Add(a, uint32(aF)+44))
	Q = gB + bU<<1
	goto bB
bC:
	if aH != 0 {
		D = Q
		goto j
	}
	r = o
	s = N
	goto a
bD:
	D = Q + 2
	goto j
bE:
	D = Q + 4
	goto j
br:
	gD = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	dt = gD + aG<<2
	goto bs
bt:
	du = o
	goto bu
a9:
	aI = dw
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aI)+64))
	*(*int32)(unsafe.Add(a, uint32(aI)+64)) = gJ - 1
	dx = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if dx != 0 {
		aI = dx
		goto bF
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto be
O:
	if s == 0 {
		goto H
	}
	aK = r
	goto s
bg:
	if l <= k {
		goto G
	}
	dD = l
	goto bj
bh:
	dC = k
	goto bi
k:
	dN = E << 2
	if dN != 0 {
		goto bG
	}
	aS = as
bH:
	if E <= 0 {
		goto U
	}
	dP = E & 3
	dQ = 0
	if 4 <= uint32(E) {
		goto bI
	}
	dU = dQ
bJ:
	aW = dU << 2
	dV = dP
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aW+h)))
	*(*int32)(unsafe.Add(a, uint32(aW+aS))) = gX
	dW = dV - 1
	if dW != 0 {
		aW = aW + 4
		dV = dW
		goto bK
	}
U:
	aX = aQ
	S = h
	T = aS
	aY = aR
	aZ = E
	goto o
D:
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if gR != 0 {
		goto bL
	}
	dI = 4
	aP = R<<2 - dI
	dJ = R
	b0 = 0
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R-1 == b0 {
		goto bN
	}
	if aP != 0 {
		goto bO
	}
bP:
	dK = 1
	dL = b0 + dK
	dM = dJ - dK
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	if gS == 0 {
		aP = aP - 4
		dJ = dM
		b0 = dL
		goto bM
	}
	aQ = dL
	E = dM
	aR = aO
	goto k
as:
	if l < u {
		goto bQ
	}
	ae = u
	aM = Y
bR:
	if ae <= 0 {
		goto bS
	}
	bZ = ae<<2 + h - 4
	aN = ae
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if gQ != 0 {
		R = aN
		aO = aM
		goto D
	}
	dH = 1
	if dH < aN {
		bZ = bZ - 4
		aN = aN - dH
		goto bT
	}
	aX = 0
	S = h
	T = as
	aY = aM
	aZ = bs
	goto o
bQ:
	aL = u
	dE = Y
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(h+aL<<2-4)))
	dF = 0
	dG = dE - base.B2i32(gP != dF)
	bY = aL - base.B2i32(dF < aL)
	if l < bY {
		aL = bY
		dE = dG
		goto bU
	}
	ae = bY
	aM = dG
	goto bR
bS:
	aQ = 0
	E = ae
	aR = aM
	goto k
bL:
	aQ = 0
	E = R
	aR = aO
	goto k
bN:
	aQ = R
	E = 0
	aR = aO
	goto k
bO:
	base.MemoryCopy(m, h, h+dI, aP)
	goto bP
bG:
	m.StepsLeft = b - 1
	dO = Fn1061(m, dN)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		goto aC
	}
	aS = dO
	goto bH
bI:
	aT = 0
	dR = dQ
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT + aS
	aV = aT + h
	gT = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = gT
	b1 = 4
	gU = *(*int32)(unsafe.Add(a, uint32(aV+b1)))
	*(*int32)(unsafe.Add(a, uint32(aU+b1))) = gU
	dS = 8
	gV = *(*int32)(unsafe.Add(a, uint32(aV+dS)))
	*(*int32)(unsafe.Add(a, uint32(aU+dS))) = gV
	dT = 12
	gW = *(*int32)(unsafe.Add(a, uint32(aV+dT)))
	*(*int32)(unsafe.Add(a, uint32(aU+dT))) = gW
	b2 = dR + b1
	if E&2147483644 != b2 {
		aT = aT + 16
		dR = b2
		goto bV
	}
	if dP == 0 {
		goto U
	}
	dU = b2
	goto bJ
at:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	gY = m.G0
	g = gY - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	b3 = g + 32
	gZ = m.G0
	af = gZ - 16
	m.G0 = af
	if b3 != 0 {
		goto bW
	}
bX:
	m.G0 = af + 16
	hO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	eR = 1000
	hP = *(*int64)(unsafe.Add(a, uint32(g)+40))
	hQ = base.I64_div_s(hP, eR)
	bj = base.F64_convert_i64_s(hO*eR + hQ)
	g2 = *(*int32)(unsafe.Add(a, _consts[59]))
	if g2 == 0 {
		goto bY
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[60]))
	b4 = g3
bZ:
	if b4 == 0 {
		bk = bj
		goto V
	}
	b5 = b4
b0:
	g4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+48))
	m.StepsLeft = b - 1
	ag = m.T0[g5].(func(*base.Module, int32) int32)(m, b5)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		bk = bj
		goto V
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+24))
	m.StepsLeft = b - 1
	m.T0[g7].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, ag, bj, 0, g+32, g+24, g+28)
	a = m.M
	b = m.StepsLeft
	g8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	m.StepsLeft = b - 1
	m.T0[g9].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	ha = *(*int32)(unsafe.Add(a, uint32(g)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bk = base.F64_add(bj, base.F64_convert_i32_s(ha+hb))
V:
	dZ = g + 20
	d0 = 16
	hc = m.G0
	a0 = hc - d0
	m.G0 = a0
	L = g + 28
	hd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 0 < hd {
		goto l
	}
	eS = float64(8.64e+07)
	bl = base.F64_floor(base.F64_div(bk, eS))
	*(*int32)(unsafe.Add(a, uint32(g+d0))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(bk), base.F64_mul(bl, eS)))
	if base.F64_lt(bl, float64(-2.147483648e+09))|base.F64_gt(bl, float64(2.147483647e+09)) != 0 {
		goto b1
	}
	ah = base.I32_trunc_sat_f64_s(bl)
	ai = a0 + 14
	d1 = 0
	he = *(*int32)(unsafe.Add(a, uint32(L)))
	if d1 < he {
		b8 = d1
		goto W
	}
	aj = ah + 719162
	if aj < ah {
		goto b2
	}
	d2 = 146097
	hf = base.I32_div_u_s(aj, d2)
	d3 = -1
	hg = base.I32_div_u_s(aj^d3, d2)
	if 0 <= aj {
		goto b3
	}
	b6 = hg ^ d3
b4:
	a1 = b6*-146097 + aj
	if 0 <= a1 {
		goto b5
	}
	d4 = -1
	hi = base.I32_div_u_s(a1^d4, int32(36524))
	a2 = hi ^ d4
b6:
	a3 = a2*-36524 + a1
	if 0 <= a3 {
		goto b7
	}
	d5 = -1
	hk = base.I32_div_u_s(a3^d5, int32(1461))
	b7 = hk ^ d5
b8:
	a4 = b7*-1461 + a3
	if 0 <= a4 {
		goto b9
	}
	d6 = -1
	hm = base.I32_div_u_s(a4^d6, int32(365))
	a5 = hm ^ d6
ca:
	d7 = 4
	d8 = base.B2i32(a2 != d7) & base.B2i32(a5 != d7)
	if d8 != 0 {
		goto cb
	}
	d9 = 366
cc:
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(d9)
	b8 = a2*100 + b6*400 + b7<<2 + a5 + d8
W:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = b8
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if hn <= 0 {
		goto cd
	}
l:
	m.G0 = a0 + 16
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ei
	hu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if hu <= 0 {
		goto ce
	}
cf:
	m.G0 = g + 48
	cw = j
	cx = S
	cy = 0
	goto F
bW:
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	m.StepsLeft = b - 1
	g0 = Fn918(m, 0, 1000, af+8)
	a = m.M
	b = m.StepsLeft
	eO = *(*int64)(unsafe.Add(a, uint32(af)+8))
	eP = 1000000000
	eQ = base.I64_div_u_s(eO, eP)
	*(*int64)(unsafe.Add(a, uint32(b3))) = eQ
	g1 = base.I32_div_u_s(base.I32_wrap_i64(eO-eQ*eP), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = base.I64_extend_i32_u(g1)
	goto bX
bY:
	*(*int32)(unsafe.Add(a, _consts[61])) = 1363
	*(*int32)(unsafe.Add(a, _consts[59])) = 1
	*(*int32)(unsafe.Add(a, _consts[62])) = 1364
	dX = *(*int32)(unsafe.Add(a, _consts[60]))
	if dX != 0 {
		b5 = dX
		goto b0
	}
	m.StepsLeft = b - 1
	dY = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[60])) = dY
	b4 = dY
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	goto l
b2:
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	b8 = 0
	goto W
b3:
	b6 = hf
	goto b4
b5:
	hh = base.I32_div_u_s(a1, int32(36524))
	a2 = hh
	goto b6
b7:
	hj = base.I32_div_u_s(a3, int32(1461))
	b7 = hj
	goto b8
b9:
	hl = base.I32_div_u_s(a4, int32(365))
	a5 = hl
	goto ca
cb:
	d9 = a5*65171 + a4 + 1
	goto cc
cd:
	if ah+719162 < ah {
		goto cg
	}
	b9 = 0
	ea = base.I32_rem_s(ah+719163, int32(7))
	if ea < b9 {
		goto ch
	}
	eb = 1
ci:
	ho = eb + ea
	*(*uint8)(unsafe.Add(a, uint32(a0+13))) = uint8(ho)
	ca = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if ca&3 != 0 {
		goto cj
	}
	hp = base.I32_rem_s(ca, int32(100))
	if hp != 0 {
		goto ck
	}
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
	hq = base.I32_rem_s(ca, int32(400))
	if hq != 0 {
		goto cl
	}
	ee = a6
	ef = base.B2i32(60 < a6)
cm:
	cb = ee
	cc = ef
	cd = 12
	ce = 1
X:
	if cc != 0 {
		goto cn
	}
	eg = 0
co:
	eh = base.I32_div_s((eg+cb)*12-6, int32(367))
	*(*uint8)(unsafe.Add(a, uint32(g+15))) = uint8(eh)
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(cd<<1+eh<<24>>23)+uint32(_consts[63]))))
	ht = hr - hs
	*(*uint8)(unsafe.Add(a, uint32(g+14))) = uint8(ht)
	goto l
cg:
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	goto l
ch:
	eb = 8
	goto ci
cj:
	ec = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
	cb = ec
	cc = base.B2i32(59 < ec)
	cd = b9
	ce = 2
	goto X
ck:
	ed = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
	ee = ed
	ef = base.B2i32(60 < ed)
	goto cm
cl:
	cb = a6
	cc = base.B2i32(59 < a6)
	cd = b9
	ce = 2
	goto X
cn:
	eg = ce
	goto co
ce:
	U = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hv = int32(*(*int8)(unsafe.Add(a, uint32(g)+15)))
	cf = hv + 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(g)+14)))
	a7 = 0
	hw = *(*int32)(unsafe.Add(a, uint32(L)))
	if hw <= a7 {
		goto cp
	}
	ew = -1
cq:
	a9 = ew
u:
	hG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if hG <= 0 {
		goto cr
	}
	ex = ei
cs:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ex
	goto cf
m:
	hF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a9 = hF
	goto u
v:
	hE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a9 = hE + cv
	goto u
cp:
	if base.B2i32(4294967264 < uint32(cg-32))&base.B2i32(4294967284 <= uint32(cf-13)) == 0 {
		goto ct
	}
	hx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(hx < 2)|base.B2i32(t <= 0) != 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	hy = *(*int32)(unsafe.Add(a, uint32(a8+t<<2-4)))
	if hy != -2147483391 {
		goto n
	}
	if U <= -32769 {
		goto cu
	}
	if U <= 32767 {
		goto cv
	}
	cl = a8
	cm = a7
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cl)))
	if hA != 0 {
		cv = cm
		goto v
	}
	en = cm + 1
	if t != en {
		cl = cl + 4
		cm = en
		goto cw
	}
n:
	if t <= 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if U <= -32769 {
		goto cx
	}
	if U <= 32767 {
		goto cy
	}
	cs = t<<2 + cn - 4
	ct = t + 1
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hC != 0 {
		goto cA
	}
	eu = 1
	ev = ct - eu
	if uint32(eu) < uint32(ev) {
		cs = cs - 4
		ct = ev
		goto cz
	}
	goto m
ct:
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	a9 = -1
	goto u
cu:
	ch = a8
	ci = a7
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if hz == -2147483391 {
		cv = ci
		goto v
	}
	ej = ci + 1
	if t != ej {
		ch = ch + 4
		ci = ej
		goto cB
	}
	goto n
cv:
	cj = a8
	ck = a7
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ek <= cf<<8|U<<16|cg {
		goto cD
	}
	el = 0
cE:
	if el != 0 {
		cv = ck
		goto v
	}
	em = ck + 1
	if t != em {
		cj = cj + 4
		ck = em
		goto cC
	}
	goto n
cD:
	el = ek
	goto cE
w:
	hD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ew = cu + hD
	goto cq
cF:
	cu = cr - 2
	goto w
cA:
	cu = ct - 2
	goto w
cG:
	cu = cp - 2
	goto w
cx:
	co = t<<2 + cn - 4
	cp = t + 1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = *(*int32)(unsafe.Add(a, uint32(co)))
	if hB == -2147483391 {
		goto cG
	}
	eo = 1
	ep = cp - eo
	if uint32(eo) < uint32(ep) {
		co = co - 4
		cp = ep
		goto cH
	}
	goto m
cy:
	cq = t<<2 + cn - 4
	cr = t + 1
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if eq <= cf<<8|U<<16|cg {
		goto cJ
	}
	er = 0
cK:
	if er != 0 {
		goto cF
	}
	es = 1
	et = cr - es
	if uint32(es) < uint32(et) {
		cq = cq - 4
		cr = et
		goto cI
	}
	goto m
cJ:
	er = eq
	goto cK
cr:
	ex = a9
	goto cs
av:
	bb = eA
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = hH - 1
	eB = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if eB != 0 {
		bb = eB
		goto cL
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto aA
ag:
	bh = eJ
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bh)+64))
	*(*int32)(unsafe.Add(a, uint32(bh)+64)) = hK - 1
	eK = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if eK != 0 {
		bh = eK
		goto cM
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	goto al
}
func Fn10650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cL, d, cM, cN, at, cO, au, cP, av, aw, cQ, f, cR, cS, R, cT int32
	var ax, ay, t, u, cU, cV, az, cW, aA, cX, aB, g, S, aC, cY, aD int32
	var v, aE, aF, cZ, T, U, aG, c0, aH, aI, c1, c2, aJ, aK, aL, c3 int32
	var c4, c5, aM, c6, aN, c7, aO, c8, c9, da, aP, db, aQ, dc, aR, dd int32
	var c, de, df, aS, dg, aT, dh, aU, di, dj, h, dk, dl, V, dm, aV int32
	var aW, w, x, dn, do, aX, dp, aY, dq, aZ, i, dr, W, a0, ds, a1 int32
	var y, a2, a3, a4, z, dt, du, dv, dw, dx, a5, a6, dy, dz, dA, a7 int32
	var X, dB, dC, dD, dE, dF, dG, e, dH, dI, dJ, a8, dK, Y, dL, dM int32
	var dN, a9, dO, ba, dP, dQ, dR, dS, dT, A, Z, dU, dV, aa, dW, dX int32
	var bb, bc, ab, dY, dZ, ac, ad, d0, d1, ae, bd, be, bf, d2, d3, d4 int32
	var bg, d5, d6, d7, bh, d8, d9, ea, af, eb, ec, ed, bi, bj, bk, l int32
	var ee, ef, eg, eh, bl, n, bm, B, ei, ej, ek, o, bn, bo, el, p int32
	var bp, C, em, ag, q, bq, br, en, D, E, eo, bs, bt, bu, bv, ah int32
	var bw, bx, F, ep, eq, by, er, bz, es, bA, et, G, eu, ev, bB, ew int32
	var bC, ex, bD, H, ey, ez, bE, eA, bF, eB, bG, eC, eD, bH, bI, eE int32
	var eF, eG, bJ, eH, bK, bL, bM, r, eI, eJ, eK, eL, I, bN, bO, eM int32
	var bP, eN, ai, aj, eO, ak, bQ, eP, bR, eQ, bS, eR, J, K, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, bT, bU, bV, e3, s, e4, e5 int32
	var bW, e6, bX, e7, bY, e8, e9, fa, fb, al, fc, fd, bZ, fe, b0, ff int32
	var b1, fg, am, an, fh, b2, fi, b3, fj, b4, fk, fl, b5, fm, b6, fn int32
	var b7, ao, b8, fo, L, b9, fp, fq, N, fr, fs, ca, ft, cb, fu, cc int32
	var fv, cd, fw, ce, fx, cf, fy, cg, fz, ch, fA, ci, fB, cj, fC, ck int32
	var fD, fE, cl, fF, cm, fG, cn, fH, fI, j, fJ, fK, ap, fL, co, cp int32
	var O, P, fM, fN, cq, fO, cr, fP, cs, k, aq, ct, fQ, cu, Q, cv int32
	var cw, fR, ar, as, cx, fS, cy, cz, fT, fU, cA, cB, cC, fV, fW, fX int32
	var cD, fY, cE, fZ, cF, f0, f1, f2, cG, f3, cH, f4, cI int32
	var cJ, cK int64
	var f5, f6 float64
	_, _, _, _, _, _, _, _, _, _ = c3, dv, dA, eg, ek, eG, eK, fp, fq, fV
	cL = m.G0
	d = cL - 80
	m.G0 = d
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if cM&4 == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	at = cN - 4
	cO = *(*int32)(unsafe.Add(a, uint32(at)))
	au = cO - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	av = cP - 4
	if av == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
j:
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	switch l2 - aw {
	case 0:
		goto J
	case 1, 3:
		goto K
	default:
	}
b:
	m.G0 = d + 80
	m.StepsLeft = b
	return
K:
	dd = m.G0
	c = dd - 864
	m.G0 = c
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if de&4 == 0 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aS = df - 4
	dg = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = dg - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aU = dh - 4
	if aU == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
k:
	di = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(di)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	dj = m.G0
	h = dj - 80
	m.G0 = h
	m.StepsLeft = b - 1
	dk = Fn899(m, l1, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		goto L
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = V
	dm = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(dm)
	aV = 25837860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	aW = 4
	m.StepsLeft = b - 1
	w = Fn8750(m, h+12, l1+aW, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn10816(m, w, h+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if dn&aW == V {
		i = x
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aX = do - 4
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = dp - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		i = x
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aZ = dq - 4
	if aZ == 25542640 {
		i = x
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	i = x
d:
	m.G0 = h + 80
	if i == 0 {
		goto e
	}
	dr = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = 25837860
	W = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = W + 2
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(W+i))))
	if ds != 0 {
		W = a0
		goto M
	}
	a1 = 1
	y = (a0 - 2) >> (uint(a1) % 32)
	if y <= 1023 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+808)) = y
	a2 = 65512
O:
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+812)) = y + a1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = c + 800
	if l2 == 2 {
		goto P
	}
	z = 8
Q:
	dt = *(*int32)(unsafe.Add(a, uint32(a3)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+40))
	m.StepsLeft = b - 1
	dv = m.T0[du].(func(*base.Module, int32, int32, int32, int32) int32)(m, a3, a4, z, l4)
	a = m.M
	b = m.StepsLeft
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(dw) {
		goto f
	}
	dx = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+676)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = c + 736
	a5 = 32
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(a6)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+28))
	m.StepsLeft = b - 1
	dA = m.T0[dz].(func(*base.Module, int32, int32, float64, int32) int32)(m, a6, a4, l3, c+672)
	a = m.M
	b = m.StepsLeft
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+676)))
	if uint32(a5) <= uint32(a7) {
		goto R
	}
	ch = a7
S:
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 25837860
	if ch&4 == 0 {
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+688))
	ci = fA - 4
	fB = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = fB - 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cj != 0 {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+688))
	ck = fC - 4
	if ck == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = 25837860
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+804)))
	if fD&4 == 0 {
		goto e
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+816))
	cl = fE - 4
	fF = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = fF - 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if cm != 0 {
		goto e
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+816))
	cn = fG - 4
	if cn == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 864
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(fH) {
		goto b
	}
	fI = m.G0
	j = fI - 80
	m.G0 = j
	m.StepsLeft = b - 1
	fJ = Fn899(m, l1, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if fJ != 0 {
		goto T
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = ap
	fL = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(fL)
	co = 25837860
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = co
	cp = 4
	m.StepsLeft = b - 1
	O = Fn8750(m, j+12, l1+cp, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn10816(m, O, j+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if fM&cp == ap {
		k = P
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cq = fN - 4
	fO = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = fO - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if cr != 0 {
		k = P
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cs = fP - 4
	if cs == 25542640 {
		k = P
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	k = P
g:
	m.G0 = j + 80
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	aq = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = aq + 2
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(k+aq))))
	if fQ != 0 {
		aq = ct
		goto U
	}
	cu = 1
	Q = (ct - 2) >> (uint(cu) % 32)
	if Q <= 1023 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	cv = 65512
W:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q + cu
	cw = d + 16
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+4)))
	if uint32(fR) <= 31 {
		goto X
	}
	m.StepsLeft = b - 1
	ar = Fn10648(m, l0, cw)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto Y
	}
X:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if fW&4 == 0 {
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	cD = fX - 4
	fY = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = fY - 1
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	if cE != 0 {
		goto l
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	cF = fZ - 4
	if cF == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
l:
	f0 = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(f0)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if f1&4 == 0 {
		goto m
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cG = f2 - 4
	f3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = f3 - 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	if cH != 0 {
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cI = f4 - 4
	if cI == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	goto b
J:
	cQ = m.G0
	f = cQ - 80
	m.G0 = f
	m.StepsLeft = b - 1
	cR = Fn899(m, l1, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		goto aa
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = R
	cT = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cT)
	ax = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	ay = 4
	m.StepsLeft = b - 1
	t = Fn8750(m, f+12, l1+ay, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn10816(m, t, f+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cU&ay == R {
		g = u
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	az = cV - 4
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cW - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		g = u
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aB = cX - 4
	if aB == 25542640 {
		g = u
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	g = u
h:
	m.G0 = f + 80
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	S = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = S + 2
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(g+S))))
	if cY != 0 {
		S = aC
		goto ab
	}
	aD = 1
	v = (aC - 2) >> (uint(aD) % 32)
	if v <= 1023 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	aE = 65512
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v + aD
	aF = d + 16
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+4)))
	if uint32(cZ) <= 31 {
		goto ae
	}
	m.StepsLeft = b - 1
	T = Fn10648(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto af
	}
ae:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if c4&4 == 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aM = c5 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	aO = c7 - 4
	if aO == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
n:
	c8 = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(c8)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if c9&4 == 0 {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aP = da - 4
	db = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = db - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aR = dc - 4
	if aR == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	goto b
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	g = cS
	goto h
ac:
	aE = v<<5 | 8
	goto ad
B:
	m.StepsLeft = b - 1
	c3 = Fn8759(m, l4, 0, aL, T, 0, (aG-2)>>(uint(aH)%32))
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aJ = base.I32_extend16_s(aI)
	if aJ < 0 {
		goto ai
	}
	aK = aJ >> 5
aj:
	aL = aK
	goto B
af:
	U = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = U + 2
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(T+U))))
	if c0 != 0 {
		U = aG
		goto ak
	}
	aH = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if aI&aH == 0 {
		goto ah
	}
	c1 = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(c1)
	aL = 0
	goto B
ai:
	aK = c2
	goto aj
L:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	i = dl
	goto d
N:
	a2 = y<<5 | 8
	goto O
P:
	z = 1
	goto Q
R:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+668)) = X
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+24))
	m.StepsLeft = b - 1
	m.T0[dC].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l1, l3, X, c+664, c+660, c+668)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(c)+668))
	if X < dD {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if dE != 0 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+48))
	m.StepsLeft = b - 1
	e = m.T0[dG].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	dH = Fn899(m, e, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if dH != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	dI = Fn899(m, e, 25906504, 25903152, 0)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	dJ = Fn899(m, e, 25906504, 25894152, 0)
	a = m.M
	b = m.StepsLeft
	if dJ != 0 {
		goto p
	}
	a8 = 0
	m.StepsLeft = b - 1
	dK = Fn899(m, e, 25906504, 25910016, a8)
	a = m.M
	b = m.StepsLeft
	if dK == a8 {
		goto C
	}
p:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 25908952
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = cJ
	Y = 1
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+60))
	m.StepsLeft = b - 1
	dN = m.T0[dM].(func(*base.Module, int32, float64, int32, int32) int32)(m, e, l3, Y, c+400)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		goto q
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(c)+408))
	if base.F64_lt(base.F64_sub(l3, f5), float64(1.58976e+10)) == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	dO = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if dO == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 25908952
	bc = 0
	ab = a9
al:
	dY = *(*int32)(unsafe.Add(a, uint32(ab)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	m.StepsLeft = b - 1
	m.T0[dZ].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = bc
am:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if ad == 0 {
		af = ac
		goto D
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	m.StepsLeft = b - 1
	m.T0[d1].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	af = ac
D:
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	m.StepsLeft = b - 1
	m.T0[ec].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto c
	}
	ed = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(ed)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = c + 400
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = 2
	if l2 == bj {
		goto an
	}
	bk = 16
ao:
	l = c + 336
	ee = *(*int32)(unsafe.Add(a, uint32(bi)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+48))
	m.StepsLeft = b - 1
	eg = m.T0[ef].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, bi, c+800, bk, l3, l)
	a = m.M
	b = m.StepsLeft
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+340)))
	if 32 <= uint32(eh) {
		goto ap
	}
aq:
	H = c + 336
	*(*int32)(unsafe.Add(a, uint32(H))) = 25837860
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if ey&4 == 0 {
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bE = ez - 4
	eA = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = eA - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bG = eB - 4
	if bG == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
c:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(eC) {
		goto a
	}
	eD = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(eD)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 400
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bI = c + 672
	eE = *(*int32)(unsafe.Add(a, uint32(bH)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+36))
	m.StepsLeft = b - 1
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bH, bI, z, c+80)
	a = m.M
	b = m.StepsLeft
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if 32 <= uint32(bJ) {
		goto ar
	}
	cd = bJ
as:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	if cd&4 == 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ce = fw - 4
	fx = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = fx - 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	if cf != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cg = fy - 4
	if cg == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
a:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+676)))
	ch = fz
	goto S
C:
	ae = 0
	bd = c + 664
	be = c + 660
	bf = c + 668
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+24))
	m.StepsLeft = b - 1
	m.T0[d3].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, base.F64_add(l3, float64(-1.58976e+10)), ae, bd, be, bf)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+660))
	if d4 == ae {
		goto at
	}
	bh = ae
au:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+668))
	if d8 <= 0 {
		af = bh
		goto D
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	m.StepsLeft = b - 1
	m.T0[ea].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25908952
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = cK
	ba = 0
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32, float64, int32, int32) int32)(m, e, l3, ba, c+80)
	a = m.M
	b = m.StepsLeft
	if dR == ba {
		A = Y
		goto E
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(c)+88))
	if base.F64_lt(base.F64_sub(f6, l3), float64(1.58976e+10)) == 0 {
		A = Y
		goto E
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	A = base.B2i32(dT == 0)
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25908952
	Z = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if Z != 0 {
		goto av
	}
aw:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aa != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 25908952
	bb = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if bb == 0 {
		ac = A
		goto am
	}
	bc = A
	ab = bb
	goto al
av:
	dU = *(*int32)(unsafe.Add(a, uint32(Z)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	m.StepsLeft = b - 1
	m.T0[dV].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	dW = *(*int32)(unsafe.Add(a, uint32(aa)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	m.StepsLeft = b - 1
	m.T0[dX].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	goto ay
at:
	bg = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+24))
	m.StepsLeft = b - 1
	m.T0[d6].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, base.F64_add(l3, float64(1.58976e+10)), bg, bd, be, bf)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+660))
	bh = base.B2i32(d7 == bg)
	goto au
an:
	bk = bj
	goto ao
ap:
	bl = 0
	m.StepsLeft = b - 1
	n = Fn8750(m, l4, l, bl)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 80
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = c + 16
	ei = *(*int32)(unsafe.Add(a, uint32(bm)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+36))
	m.StepsLeft = b - 1
	ek = m.T0[ej].(func(*base.Module, int32, int32, int32, int32) int32)(m, bm, c+672, z, B)
	a = m.M
	b = m.StepsLeft
	o = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	bn = 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if bo&bn != 0 {
		F = base.I32_extend8_s((o ^ -1) & bn)
		goto r
	}
	if o&1 != 0 {
		goto az
	}
	el = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if o < 0 {
		goto aA
	}
	p = o >> 5
aB:
	bp = 0
	if bp < p {
		goto aC
	}
	C = bp
aD:
	em = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ag = base.I32_extend16_s(bo)
	if ag < 0 {
		goto aE
	}
	q = ag >> 5
aF:
	bq = 0
	if bq < q {
		goto aG
	}
	br = bq
aH:
	en = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ag&2 != 0 {
		goto aI
	}
	D = en
aJ:
	if D != 0 {
		goto aK
	}
	E = 0
aL:
	eo = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if o&2 != 0 {
		goto aM
	}
	bs = eo
aN:
	bt = p>>31&p<<1 + bs
	if D != 0 {
		goto aO
	}
	bu = 0
aP:
	bv = D + bu<<1
	if bt != bv {
		goto aQ
	}
	if E == C {
		goto F
	}
	F = base.I32_extend8_s(int32(uint32(C-E)>>24) | 1)
r:
	if F == 0 {
		goto aR
	}
aS:
	G = c + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = 25837860
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if eu&4 == 0 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bB = ev - 4
	ew = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = ew - 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	if bC != 0 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bD = ex - 4
	if bD == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
s:
	goto aq
az:
	bx = 255
aT:
	F = base.I32_extend8_s(bx)
	goto r
aA:
	p = el
	goto aB
aC:
	C = p
	goto aD
aE:
	q = em
	goto aF
aG:
	br = q
	goto aH
aI:
	D = c + 22
	goto aJ
aK:
	E = br
	goto aL
F:
	bx = 0
	goto aT
aM:
	bs = c + 342
	goto aN
aO:
	bu = q >> 31 & q
	goto aP
aQ:
	ah = 0
	m.StepsLeft = b - 1
	bw = Fn8901(m, bt, C, bv, E, 65536, ah, ah)
	a = m.M
	b = m.StepsLeft
	if bw == ah {
		goto F
	}
	F = base.I32_extend8_s(int32(uint32(bw)>>24) | 1)
	goto r
aR:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ep&4 == 0 {
		goto t
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	by = eq - 4
	er = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = er - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto t
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bA = es - 4
	if bA == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
t:
	et = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(et)
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	goto aS
ar:
	eH = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(eH)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 336
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 32
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bK != 0 {
		goto aU
	}
	bM = 8637602
aV:
	r = c + 16
	eI = *(*int32)(unsafe.Add(a, uint32(bL)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+32))
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bL, bI, bM, r)
	a = m.M
	b = m.StepsLeft
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if uint32(eL) < 32 {
		goto G
	}
	I = c + 800
	bN = 0
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if bO&1 != 0 {
		goto aW
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if bP&1 != 0 {
		J = bN
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ai = base.I32_extend16_s(bO)
	if ai < 0 {
		goto aX
	}
	aj = ai >> 5
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ak = base.I32_extend16_s(bP)
	if ak < 0 {
		goto aZ
	}
	bQ = ak >> 5
a0:
	if aj != bQ {
		J = bN
		goto u
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ai&2 != 0 {
		goto a1
	}
	bR = eP
a2:
	eQ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if ak&2 != 0 {
		goto a3
	}
	bS = eQ
a4:
	m.StepsLeft = b - 1
	eR = Fn1011(m, bR, bS, aj<<1)
	a = m.M
	b = m.StepsLeft
	J = base.B2i32(eR == 0)
u:
	if base.B2i32(J == 0) == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	K = Fn10582(m, r)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(c)+664))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+660))
	eU = *(*int32)(unsafe.Add(a, uint32(K)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+24))
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, K, base.F64_add(base.F64_add(l3, base.F64_convert_i32_s(eS)), base.F64_convert_i32_s(eT)), 1, c+12, c+8, c+668)
	a = m.M
	b = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, uint32(K)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	eY = *(*int32)(unsafe.Add(a, uint32(c)+668))
	if 0 < eY {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+664))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eZ == e0 {
		goto a5
	}
a6:
	bT = c + 800
	bU = c + 672
	bV = c + 80
	e3 = m.G0
	s = e3 - 16
	m.G0 = s
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if e4&4 == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	bW = e5 - 4
	e6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bX != 0 {
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	bY = e7 - 4
	if bY == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
w:
	e8 = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(e8)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+4)))
	if uint32(e9) < 32 {
		goto i
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+4)))
	if uint32(fa) < 32 {
		goto i
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+4)))
	if uint32(fb) < 32 {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn10649(m, l0, bT, bU, base.B2i32(l2 == 2), bV)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = al
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if am&16 == 0 {
		goto a8
	}
H:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = al
i:
	m.G0 = s + 16
v:
	N = c + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 25837860
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if fr&4 == 0 {
		goto x
	}
	fs = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ca = fs - 4
	ft = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = ft - 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	if cb != 0 {
		goto x
	}
	fu = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cc = fu - 4
	if cc == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
x:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	cd = fv
	goto as
aU:
	bM = bK
	goto aV
G:
	m.StepsLeft = b - 1
	fq = Fn8750(m, l4, c+80, 0)
	a = m.M
	b = m.StepsLeft
	goto v
aW:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	J = eM & 1
	goto u
aX:
	aj = eN
	goto aY
aZ:
	bQ = eO
	goto a0
a1:
	bR = c + 22
	goto a2
a3:
	bS = c + 806
	goto a4
a9:
	m.StepsLeft = b - 1
	fp = Fn8750(m, l4, c+80, 0)
	a = m.M
	b = m.StepsLeft
	goto v
a5:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+660))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e1 == e2 {
		goto a9
	}
	goto a6
a7:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if fc&4 == 0 {
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	bZ = fd - 4
	fe = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = fe - 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		goto y
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	b1 = ff - 4
	if b1 == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
y:
	fg = 1
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(fg)
	*(*int64)(unsafe.Add(a, uint32(l4)+12)) = 0
	goto i
a8:
	an = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if an == 0 {
		goto ba
	}
	if am&4 == 0 {
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	b5 = fl - 4
	fm = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = fm - 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	if b6 != 0 {
		goto z
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	b7 = fn - 4
	if b7 == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
z:
	ao = 0
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = ao + 2
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(an+ao))))
	if fo != 0 {
		ao = b8
		goto bb
	}
	L = (b8 - 2) >> 1
	if L <= 1023 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = L
	b9 = 65512
bd:
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = an
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = L + 1
	goto H
ba:
	if am&4 == 0 {
		goto A
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	b2 = fh - 4
	fi = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = fi - 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	if b3 != 0 {
		goto A
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	b4 = fj - 4
	if b4 == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
A:
	fk = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(fk)
	goto H
bc:
	b9 = L<<5 | 8
	goto bd
T:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	k = fK
	goto g
V:
	cv = Q<<5 | 8
	goto W
I:
	m.StepsLeft = b - 1
	fV = Fn8759(m, l4, 0, cC, ar, 0, (cx-2)>>(uint(cy)%32))
	a = m.M
	b = m.StepsLeft
	goto Z
be:
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cA = base.I32_extend16_s(cz)
	if cA < 0 {
		goto bf
	}
	cB = cA >> 5
bg:
	cC = cB
	goto I
Y:
	as = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = as + 2
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(ar+as))))
	if fS != 0 {
		as = cx
		goto bh
	}
	cy = 1
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if cz&cy == 0 {
		goto be
	}
	fT = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(fT)
	cC = 0
	goto I
bf:
	cB = fU
	goto bg
}
