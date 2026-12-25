//go:build !arm64 && !amd64

package p40

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p39"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn1042(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, r, c, s, j, k, l, d, g, n, o, h, t, u, v, e int32
	var f, w, p, x, y, z, q int32
	_, _ = w, z
	i = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn1036(m, 1, c+12)
	b = m.M
	a = m.StepsLeft
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if s == i {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1036(m, u, 0)
	b = m.M
	a = m.StepsLeft
f:
	v = m.G0
	e = v - 16
	m.G0 = e
	f = 0
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	w = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(b, uint32(e)+12)), base.Ui32(f), base.Ui32(f)))
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if p == f {
		goto a
	}
	x = 25952368
	m.StepsLeft = a - 1
	Fn1032(m, 25948576, x, p)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	if y == 0 {
		goto a
	}
	z = base.AtomicNotify(m, int32(0), int32(25948576), int32(1))
a:
	m.G0 = e + 16
	q = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1062(m, q)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	j = 0
	m.StepsLeft = a - 1
	Fn1036(m, j, j)
	b = m.M
	a = m.StepsLeft
	goto d
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = l0 + 28
	d = i
	g = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(d == 28)|base.B2i32(d == 73) == 0 {
		goto i
	}
	h = d
j:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1036(m, t, 0)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(h == 28)|base.B2i32(h == 73) != 0 {
		goto b
	}
	goto f
i:
	if 3 <= g {
		goto g
	}
	m.StepsLeft = a - 1
	n = Fn1037(m, l, g, 25349932, 0)
	b = m.M
	a = m.StepsLeft
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	if o != 0 {
		d = n
		g = o
		goto h
	}
	h = n
	goto j
}
func Fn1331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, cN, v, D, aZ, E, j, a0, a1, a2, a3, a4, a5 float64
	var k, c, r, cO, cP, cQ, a6, cR, cS, cT, F, cU, cV, cW, cX, cY int32
	var a7, a8, cZ, c0, G, a9, ba, ai, c1, c2, c3, c4, c5, bb, bc, c6 int32
	var W, aj, bd, ak, c7, X, al, H, c8, c9, da, be, bf, db, dc, dd int32
	var de, df, dg, bg, dh, I, o, s, t, d, am, di, bh, h, dj, bi int32
	var an, Y, dk, dl, bj, i, dm, dn, do, dp, J, bk, bl, y, Z, dq int32
	var bm, dr, bn, ds, dt, bo, du, bp, ao, ap, aq, bq, br, bs, bt, dv int32
	var ar, dw, bu, dx, dy, bv, as, at, au, bw, bx, by, bz, aa, K, bA int32
	var av, bB, bC, aw, ax, bD, bE, ay, bF, bG, bH, az, bI, bJ, ab, bK int32
	var dz, L, z, bL, dA, dB, bM, dC, bN, bO, dD, bP, bQ, dE, N, O int32
	var bR, A, dF, dG, dH, dI, dJ, aA, bS, dK, aB, bT, aC, aD, aE, bU int32
	var bV, bW, bX, f, P, dL, bY, dM, bZ, dN, dO, dP, dQ, Q, B, b0 int32
	var dR, dS, b1, dT, b2, b3, dU, b4, b5, dV, R, S, b6, C, dW, dX int32
	var dY, dZ, d0, aF, b7, d1, aG, b8, aH, aI, aJ, b9, ca, cb, cc, g int32
	var T, d2, U, d3, d4, e, d5, d6, aK, aL, aM, aN, d7, d8, d9 int32
	var aO, cd, ce, ea, ac, aP, V, cf, w, cg, u, ad, ch, ci, cj, ck int64
	var ae, cl, af, cm, cn, co, aQ, aR, cp, cq, cr, cs, ct, ag, cu, ah int64
	var cv, cw, cx, cy, aS, eb, aT, cz, cA, cB, cC, aU, ec, aV, cD, cE int64
	var cF, aW, aX, p, l, cG, cH, cI, x, q, n, cJ, cK, cL, cM int64
	_, _, _, _, _ = cS, cV, dJ, d0, d7
	aY = float64(0)
	k = m.G0
	c = k + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	if r != 0 {
		goto E
	}
F:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cd = aO & -4294967296
	if cd == -498216206336 {
		goto G
	}
	if aO&-17179869184 == -532575944704 {
		goto H
	}
	m.StepsLeft = b - 1
	c0 = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	G = c0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	a9 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ba
	if G == 0 {
		goto J
	}
	ai = k + -8
	c1 = *(*int32)(unsafe.Add(a, uint32(G)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3 == 25358736 {
		goto K
	}
	m.StepsLeft = b - 1
	c5 = Fn1138(m, l0, ai, k+-24)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto L
	}
	ea = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ac = ea
M:
	if ac == 0 {
		goto N
	}
	aP = ac - 1
	if uint32(l1) < 2 {
		w = aP
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	cf = V & -4294967296
	if cf == -541165879296 {
		goto O
	}
	if uint64(V) < 18446743528248705024 {
		goto P
	}
	if cf != -489626271744 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(V))))
	if bb&2048 == 0 {
		goto o
	}
	E = base.F64_convert_i32_u(int32(uint32(bb) >> 16))
i:
	if base.F64_lt(E, base.F64_convert_i64_u(aP)) == 0 {
		w = aP
		goto h
	}
	w = base.I64_trunc_sat_f64_u(E)
h:
	if l1 != 0 {
		goto Q
	}
	W = 8637704
R:
	cg = w + 1
	if 4294967295 < uint64(cg) {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c7 != 25358736 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = X - 16
	H = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if H != c8 {
		goto q
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if c9&128 != 0 {
		goto q
	}
	if uint64(cg) <= uint64(base.I64_extend_i32_u(H)) {
		I = H
		o = X
		goto k
	}
q:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+8)))
	if da&4 != 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if be == 0 {
		I = H
		o = X
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dc = *(*int32)(unsafe.Add(a, uint32(db+56)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+36))
	if be != dd {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(bf)+1152))
	if de == 0 {
		I = H
		o = X
		goto k
	}
j:
	m.StepsLeft = b - 1
	df = Fn1136(m, aj)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bg-12)))
	I = dh
	o = bg
k:
	if I == 0 {
		goto S
	}
	s = I - 1
	t = base.I32_wrap_i64(w)
	if uint32(s) < uint32(t) {
		goto T
	}
	d = t
U:
	u = *(*int64)(unsafe.Add(a, uint32(W)))
	ad = u & -4294967296
	if ad == -489626271744 {
		goto V
	}
	if uint64(u) <= 18446743536838639615 {
		goto W
	}
	bH = 0
	if base.B2i32(base.B2i32(ad == -498216206336)|base.B2i32(ad == -485331304448)|base.B2i32(u&-17179869184 == -532575944704) == bH)&base.B2i32(ad != -515396075520) == bH {
		goto X
	}
	if 0 <= d {
		goto Y
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
a:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aK = d5
	aL = e
	aM = d6
r:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aN != 0 {
		goto aa
	}
ab:
	m.G0 = c - -64
	m.StepsLeft = b
	return aL
E:
	cO = 8506399
	cP = 8498158
	cQ = k + -4
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cR) <= uint32(a6) {
		goto ac
	}
ad:
	cS = 4
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+4))))
	F = cT + a6*40
	cU = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F))), uint32(cO))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+4)), uint32(cP))
	cV = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+8)), uint32(cQ))
	cW = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+32)), uint32(cW))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+24)), uint32(cU))
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	cY = cX + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(cY))
	goto F
ac:
	m.StepsLeft = b - 1
	Fn5250(m, r)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
G:
	G = base.I32_wrap_i64(aO)
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if cd == -532575944704 {
		goto af
	}
	a7 = 8529440
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	a8 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + -16
	aK = a8
	aL = 0
	aM = cZ
	goto r
af:
	a7 = 8480040
	goto ag
J:
	aK = a9
	aL = 0
	aM = ba
	goto r
K:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(c4-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ce
	ac = ce
	goto M
L:
	e = 0
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
	goto a
l:
	if base.F64_lt(D, float64(0)) == 0 {
		goto ah
	}
	aZ = base.F64_add(D, base.F64_convert_i64_u(ac))
	if base.F64_lt(aZ, float64(0)) != 0 {
		goto ai
	}
	w = base.I64_trunc_sat_f64_u(aZ)
	goto h
O:
	D = base.F64_convert_i32_s(base.I32_wrap_i64(V))
	goto l
P:
	v = base.F64_reinterpret_i64(V)
aj:
	if base.F64_eq(v, float64(0)) != 0 {
		E = aY
		goto i
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(v)&9223372036854775807) {
		goto ak
	}
	D = base.F64_add(base.F64_trunc(v), float64(0))
	goto l
o:
	bc = 0
	m.StepsLeft = b - 1
	c6 = Fn1672(m, l0, l2+24, k+-40)
	a = m.M
	b = m.StepsLeft
	if c6 == bc {
		e = bc
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(c)+24))
	v = cN
	goto aj
ak:
	if base.F64_ne(v, v) != 0 {
		E = aY
		goto i
	}
	D = v
	goto l
ah:
	E = D
	goto i
ai:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
	goto a
Q:
	W = l2 + 16
	goto R
p:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k + -40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dM
	if 0 <= w {
		goto al
	}
am:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	U = 1
e:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	e = U
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
	goto a
T:
	d = s
	goto U
V:
	am = base.I32_wrap_i64(u)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if di&16 != 0 {
		h = am
		goto s
	}
	m.StepsLeft = b - 1
	bh = Fn5955(m, am, l0)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		h = bh
		goto s
	}
	e = 0
	goto a
s:
	ch = -536870912001
	if d < 0 {
		af = ch
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ci = base.I64_extend_i32_u(s)
	cj = base.I64_extend_i32_u(t)
	if uint64(ci) < uint64(cj) {
		goto an
	}
	ck = cj
ao:
	ae = ck | -541165879296
	bi = d + 1
	an = o + d<<3
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int64)(unsafe.Add(a, uint32(an)))
	if cl&-4294967296 != -489626271744 {
		goto d
	}
	Y = base.I32_wrap_i64(cl)
	dk = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dk != dj {
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dl&16 != 0 {
		i = Y
		goto t
	}
	m.StepsLeft = b - 1
	bj = Fn5955(m, Y, l0)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		i = bj
		goto t
	}
	e = 0
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = af
	e = 1
	goto a
an:
	ck = ci
	goto ao
aq:
	af = ch
	goto f
d:
	bA = bi - 1
	if 0 < bA {
		ae = ae - 1
		bi = bA
		an = an - 8
		goto ap
	}
	goto aq
t:
	if h == i {
		goto ar
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dm != dn {
		goto d
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if do&8 != 0 {
		goto as
	}
at:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	bk = 1024
	bl = J & bk
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if Z&bk == 0 {
		goto au
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z&64 != 0 {
		goto av
	}
	ar = dv
aw:
	if bl != 0 {
		goto ax
	}
	if y == 0 {
		goto ay
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J&64 != 0 {
		goto az
	}
	bv = dy
aA:
	as = bv
	at = y - 1
	au = ar
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	by = base.B2i32(bw == bx)
	if bw != bx {
		aa = by
		goto m
	}
	bz = 1
	if at != 0 {
		as = as + 2
		at = at - bz
		au = au + bz
		goto aB
	}
	aa = by
m:
	K = aa
g:
	if K == 0 {
		goto d
	}
	af = ae
	goto f
ar:
	af = ae
	goto f
as:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dp&8 != 0 {
		goto d
	}
	goto at
au:
	if bl == 0 {
		goto aC
	}
	if y == 0 {
		goto aD
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J&64 != 0 {
		goto aE
	}
	bo = dt
aF:
	du = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z&64 != 0 {
		goto aG
	}
	bp = du
aH:
	ao = bp
	ap = y - 1
	aq = bo
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bs = base.B2i32(bq == br)
	if bq != br {
		aa = bs
		goto m
	}
	bt = 1
	if ap != 0 {
		ao = ao + 2
		ap = ap - bt
		aq = aq + bt
		goto aI
	}
	aa = bs
	goto m
aC:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z&64 != 0 {
		goto aJ
	}
	bm = dq
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J&64 != 0 {
		goto aL
	}
	bn = dr
aM:
	m.StepsLeft = b - 1
	ds = Fn1011(m, bm, bn, y<<1)
	a = m.M
	b = m.StepsLeft
	K = base.B2i32(ds == 0)
	goto g
aJ:
	bm = h + 8
	goto aK
aL:
	bn = i + 8
	goto aM
aD:
	K = 1
	goto g
aE:
	bo = i + 8
	goto aF
aG:
	bp = h + 8
	goto aH
av:
	ar = h + 8
	goto aw
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J&64 != 0 {
		goto aN
	}
	bu = dw
aO:
	m.StepsLeft = b - 1
	dx = Fn1011(m, ar, bu, y)
	a = m.M
	b = m.StepsLeft
	K = base.B2i32(dx == 0)
	goto g
aN:
	bu = i + 8
	goto aO
ay:
	K = 1
	goto g
az:
	bv = i + 8
	goto aA
W:
	if uint64(u) < 18446743528248705024 {
		goto aP
	}
	j = base.F64_convert_i32_s(base.I32_wrap_i64(u))
aQ:
	if base.F64_ne(j, j) != 0 {
		goto aR
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto aS
	}
	aw = 0
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == aw)|base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == aw)|base.F64_ne(j, base.F64_trunc(j))) == aw {
		goto aT
	}
	cv = -536870912001
	if d < 0 {
		aT = cv
		goto u
	}
	cw = base.I64_extend_i32_u(s)
	cx = base.I64_extend_i32_u(t)
	if uint64(cw) < uint64(cx) {
		goto aU
	}
	cy = cx
aV:
	ay = o + d<<3
	aS = cy | -541165879296
	bF = d + 1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int64)(unsafe.Add(a, uint32(ay)))
	if base.I64_reinterpret_f64(j) == eb {
		goto aX
	}
	bG = bF - 1
	if 0 < bG {
		ay = ay - 8
		aS = aS - 1
		bF = bG
		goto aW
	}
	aT = cv
u:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aT
	e = 1
	goto a
aP:
	j = base.F64_reinterpret_i64(u)
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
	goto a
aS:
	if 0 <= d {
		goto aY
	}
aZ:
	cp = -536870912001
a0:
	*(*int64)(unsafe.Add(a, uint32(l2))) = cp
	e = 1
	goto a
aY:
	cm = base.I64_extend_i32_u(s)
	cn = base.I64_extend_i32_u(t)
	if uint64(cm) < uint64(cn) {
		goto a1
	}
	co = cn
a2:
	av = o + d<<3
	aQ = co | -541165879296
	bB = d + 1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int64)(unsafe.Add(a, uint32(av)))
	if base.B2i32(aR == int64(-9223372036854775807-1))|base.B2i32(aR == -541165879296)|base.B2i32(aR == 0) != 0 {
		cp = aQ
		goto a0
	}
	bC = bB - 1
	if 0 < bC {
		av = av - 8
		aQ = aQ - 1
		bB = bC
		goto a3
	}
	goto aZ
a1:
	co = cm
	goto a2
aT:
	cq = -536870912001
	if d < 0 {
		ah = cq
		goto n
	}
	cr = base.I64_extend_i32_u(s)
	cs = base.I64_extend_i32_u(t)
	if uint64(cr) < uint64(cs) {
		goto a4
	}
	ct = cs
a5:
	ax = o + d<<3
	ag = ct | -541165879296
	bD = d + 1
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int64)(unsafe.Add(a, uint32(ax)))
	if cu == base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(j))|-541165879296 {
		goto a7
	}
	if base.I64_reinterpret_f64(j) == cu {
		goto a8
	}
	bE = bD - 1
	if 0 < bE {
		ax = ax - 8
		ag = ag - 1
		bD = bE
		goto a6
	}
	ah = cq
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = ah
	e = 1
	goto a
a4:
	ct = cr
	goto a5
a7:
	ah = ag
	goto n
a8:
	ah = ag
	goto n
aU:
	cy = cw
	goto aV
aX:
	aT = aS
	goto u
X:
	cz = -536870912001
	if d < 0 {
		aV = cz
		goto v
	}
	cA = base.I64_extend_i32_u(s)
	cB = base.I64_extend_i32_u(t)
	if uint64(cA) < uint64(cB) {
		goto a9
	}
	cC = cB
ba:
	az = o + d<<3
	aU = cC | -541165879296
	bI = d + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int64)(unsafe.Add(a, uint32(az)))
	if ec == u {
		goto bc
	}
	bJ = bI - 1
	if 0 < bJ {
		az = az - 8
		aU = aU - 1
		bI = bJ
		goto bb
	}
	aV = cz
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aV
	e = 1
	goto a
a9:
	cC = cA
	goto ba
bc:
	aV = aU
	goto v
Y:
	cD = base.I64_extend_i32_u(s)
	cE = base.I64_extend_i32_u(t)
	if uint64(cD) < uint64(cE) {
		goto bd
	}
	cF = cE
be:
	aW = cF | -541165879296
	ab = o + d<<3
	bK = d + 1
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int64)(unsafe.Add(a, uint32(ab)))
	dz = base.B2i32(aX&-4294967296 == -506806140928)
	if dz&base.B2i32(base.I32_wrap_i64(aX) != 1) != 0 {
		goto ae
	}
	if aX&-4294967296 == -506806140928 {
		goto w
	}
	p = *(*int64)(unsafe.Add(a, uint32(ab)))
	a0 = base.F64_reinterpret_i64(p)
	l = *(*int64)(unsafe.Add(a, uint32(W)))
	cG = -549755813889
	if base.B2i32(4294967296 <= uint64(p^l))&(base.B2i32(uint64(cG) < uint64(l))|base.B2i32(uint64(cG) < uint64(p))) == 0 {
		goto bg
	}
	cI = -536870912001
	if base.B2i32(uint64(cI) < uint64(l))|base.B2i32(uint64(cI) < uint64(p)) != 0 {
		f = 0
		goto b
	}
	if uint64(l) < 18446743528248705024 {
		goto bh
	}
	a1 = base.F64_convert_i32_s(base.I32_wrap_i64(l))
bi:
	if uint64(p) < 18446743528248705024 {
		goto bj
	}
	a2 = base.F64_convert_i32_s(base.I32_wrap_i64(p))
bk:
	f = base.F64_eq(a1, a2)
b:
	*(*uint8)(unsafe.Add(a, uint32(k+-40))) = uint8(f)
	P = 1
x:
	if P == 0 {
		e = P
		goto a
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dL != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = aW
	e = P
	goto a
bd:
	cF = cD
	goto be
w:
	bY = bK - 1
	if 0 < bY {
		aW = aW - 1
		ab = ab - 8
		bK = bY
		goto bf
	}
	goto Z
bg:
	cH = l & -4294967296
	if cH == -489626271744 {
		goto bl
	}
	if uint64(l) <= 18446743528248705023 {
		goto bm
	}
	if cH == -493921239040 {
		goto bn
	}
	f = base.B2i32(l == p)
	goto b
bl:
	L = base.I32_wrap_i64(l)
	z = base.I32_wrap_i64(p)
	if L == z {
		f = 1
		goto b
	}
	bL = 0
	dA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dA != dB {
		f = bL
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if bM&8 != 0 {
		goto bo
	}
bp:
	if bM&16 != 0 {
		bO = L
		goto y
	}
	m.StepsLeft = b - 1
	bN = Fn5955(m, L, l0)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		bO = bN
		goto y
	}
	P = 0
	goto x
bo:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dC&8 != 0 {
		f = bL
		goto b
	}
	goto bp
y:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dD&16 != 0 {
		bQ = z
		goto z
	}
	m.StepsLeft = b - 1
	bP = Fn5955(m, z, l0)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		bQ = bP
		goto z
	}
	P = 0
	goto x
z:
	m.StepsLeft = b - 1
	dE = Fn5958(m, bO, bQ)
	a = m.M
	b = m.StepsLeft
	f = dE
	goto b
bm:
	f = base.F64_eq(a0, base.F64_reinterpret_i64(l))
	goto b
bn:
	N = base.I32_wrap_i64(l)
	O = base.I32_wrap_i64(p)
	if N == O {
		f = 1
		goto b
	}
	bR = 0
	A = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if A != dF {
		f = bR
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	dH = *(*int32)(unsafe.Add(a, uint32(N)))
	if (dG^dH)&8 != 0 {
		f = bR
		goto b
	}
	if A == 0 {
		f = 1
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dJ = base.B2i32(uint32(A) < 3)
	if uint32(A) < 3 {
		goto bq
	}
	aA = dI
br:
	if aA != 0 {
		goto bs
	}
	bS = 4
bt:
	dK = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(A) < 3 {
		goto bu
	}
	aB = dK
bv:
	if aB != 0 {
		goto bw
	}
	bT = 4
bx:
	aC = bT
	aD = bS
	aE = A - 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = base.B2i32(bU == bV)
	if bU != bV {
		f = bW
		goto b
	}
	bX = 4
	if aE != 0 {
		aC = aC + bX
		aD = aD + bX
		aE = aE - 1
		goto by
	}
	f = bW
	goto b
bq:
	aA = O + 8
	goto br
bs:
	bS = aA
	goto bt
bu:
	aB = N + 8
	goto bv
bw:
	bT = aB
	goto bx
bh:
	a1 = base.F64_reinterpret_i64(l)
	goto bi
bj:
	a2 = a0
	goto bk
al:
	bZ = k + -32
	x = w
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dN == 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	dO = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		U = 0
		goto e
	}
bA:
	m.StepsLeft = b - 1
	dP = Fn1139(m, l0, ai, ai, x, k+-41, bZ)
	a = m.M
	b = m.StepsLeft
	if dP == 0 {
		goto bB
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if dQ != 0 {
		goto A
	}
	q = *(*int64)(unsafe.Add(a, uint32(W)))
	a3 = base.F64_reinterpret_i64(q)
	n = *(*int64)(unsafe.Add(a, uint32(bZ)))
	cJ = -549755813889
	if base.B2i32(4294967296 <= uint64(q^n))&(base.B2i32(uint64(cJ) < uint64(n))|base.B2i32(uint64(cJ) < uint64(q))) == 0 {
		goto bC
	}
	cL = -536870912001
	if base.B2i32(uint64(cL) < uint64(n))|base.B2i32(uint64(cL) < uint64(q)) != 0 {
		g = 0
		goto c
	}
	if uint64(n) < 18446743528248705024 {
		goto bD
	}
	a4 = base.F64_convert_i32_s(base.I32_wrap_i64(n))
bE:
	if uint64(q) < 18446743528248705024 {
		goto bF
	}
	a5 = base.F64_convert_i32_s(base.I32_wrap_i64(q))
bG:
	g = base.F64_eq(a4, a5)
c:
	*(*uint8)(unsafe.Add(a, uint32(k+-42))) = uint8(g)
	T = 1
B:
	if T == 0 {
		U = T
		goto e
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if d2 != 1 {
		goto A
	}
	if uint64(x) < 2147483648 {
		goto bH
	}
	cM = base.I64_reinterpret_f64(base.F64_convert_i64_u(x))
bI:
	*(*int64)(unsafe.Add(a, uint32(l2))) = cM
	U = T
	goto e
bB:
	U = 0
	goto e
A:
	if 0 < x {
		x = x - 1
		goto bz
	}
	goto am
bC:
	cK = n & -4294967296
	if cK == -489626271744 {
		goto bJ
	}
	if uint64(n) <= 18446743528248705023 {
		goto bK
	}
	if cK == -493921239040 {
		goto bL
	}
	g = base.B2i32(n == q)
	goto c
bJ:
	Q = base.I32_wrap_i64(n)
	B = base.I32_wrap_i64(q)
	if Q == B {
		g = 1
		goto c
	}
	b0 = 0
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dR != dS {
		g = b0
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b1&8 != 0 {
		goto bM
	}
bN:
	if b1&16 != 0 {
		b3 = Q
		goto C
	}
	m.StepsLeft = b - 1
	b2 = Fn5955(m, Q, l0)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		b3 = b2
		goto C
	}
	T = 0
	goto B
bM:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dT&8 != 0 {
		g = b0
		goto c
	}
	goto bN
C:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dU&16 != 0 {
		b5 = B
		goto D
	}
	m.StepsLeft = b - 1
	b4 = Fn5955(m, B, l0)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		b5 = b4
		goto D
	}
	T = 0
	goto B
D:
	m.StepsLeft = b - 1
	dV = Fn5958(m, b3, b5)
	a = m.M
	b = m.StepsLeft
	g = dV
	goto c
bK:
	g = base.F64_eq(a3, base.F64_reinterpret_i64(n))
	goto c
bL:
	R = base.I32_wrap_i64(n)
	S = base.I32_wrap_i64(q)
	if R == S {
		g = 1
		goto c
	}
	b6 = 0
	C = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if C != dW {
		g = b6
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if (dX^dY)&8 != 0 {
		g = b6
		goto c
	}
	if C == 0 {
		g = 1
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	d0 = base.B2i32(uint32(C) < 3)
	if uint32(C) < 3 {
		goto bO
	}
	aF = dZ
bP:
	if aF != 0 {
		goto bQ
	}
	b7 = 4
bR:
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(C) < 3 {
		goto bS
	}
	aG = d1
bT:
	if aG != 0 {
		goto bU
	}
	b8 = 4
bV:
	aH = b8
	aI = b7
	aJ = C - 1
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	cb = base.B2i32(b9 == ca)
	if b9 != ca {
		g = cb
		goto c
	}
	cc = 4
	if aJ != 0 {
		aH = aH + cc
		aI = aI + cc
		aJ = aJ - 1
		goto bW
	}
	g = cb
	goto c
bO:
	aF = S + 8
	goto bP
bQ:
	b7 = aF
	goto bR
bS:
	aG = R + 8
	goto bT
bU:
	b8 = aG
	goto bV
bD:
	a4 = base.F64_reinterpret_i64(n)
	goto bE
bF:
	a5 = a3
	goto bG
bH:
	cM = x - 541165879296
	goto bI
aa:
	d7 = 8
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	d9 = d8 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aN)+8)), uint32(d9))
	goto ab
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, gS, e, A, gT, gU, gV, dp, gW, gX, gY, Z, gZ, g0, g1, g2 int32
	var g3, g4, dq, dr, bu, ds, g5, at, dt, g6, du, dv, dw, f, g7, c int32
	var g, z, B, H, I, P, Q, R, aa, ab, au, av, aw, d, bv, dx int32
	var dy, dz, g8, g9, ha, hb, hc, hd, ax, dA, he, h, t, hf, hg, r int32
	var ac, dB, hh, hi, hj, hk, hl, hm, dC, dD, hn, dE, dF, dG, ho, hp int32
	var ay, bw, hq, hr, C, dH, dI, dJ, hs, ht, az, aA, hu, dK, hv, hw int32
	var hx, dL, dM, dN, dO, bx, hy, v, dP, dQ, dR, hz, dS, hA, hB, by int32
	var dT, dU, bz, hC, dV, hD, hE, D, dW, dX, bA, dY, bB, dZ, d0, d1 int32
	var d2, bC, d3, J, ad, hF, hG, d4, hH, hI, hJ, d5, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, d6, d7, p, aB, hS, hT, d8, hU, d9, hV, hW, ea int32
	var hX, eb, i, bD, ec, bE, S, ed, hY, hZ, ee, bF, bG, bH, ef, h0 int32
	var h1, h2, h3, h4, eg, h5, eh, ei, bI, ej, ek, el, ae, em, en, E int32
	var aC, af, bJ, bK, eo, h6, h7, h8, bL, h9, ag, ah, ep, eq, aD, aE int32
	var ia, aF, aG, bM, er, bN, ib, aH, bO, aI, bP, ic, aJ, es, id, et int32
	var ie, aK, bQ, eu, bR, bS, ev, ew, bT, ig, aL, ex, ih, ey, ii, bU int32
	var bV, ij, bW, bX, ez, eA, eB, ik, eC, bY, bZ, ai, il, eD, im, in int32
	var eE, aj, ak, al, aM, b0, io, ip, aN, aO, eF, iq, ir, is, aP, aQ int32
	var eG, o, b1, b2, aR, it, iu, b3, eH, eI, b4, am, b5, eJ, iv, iw int32
	var ix, iy, iz, iA, b6, eK, iB, iC, iD, iE, b7, iF, iG, iH, iI, iJ int32
	var s, eL, b8, aS, eM, eN, iK, eO, iL, iM, b9, eP, eQ, ca, iN, eR int32
	var iO, iP, F, eS, eT, cb, eU, cc, eV, eW, eX, eY, cd, eZ, K, an int32
	var iQ, iR, e0, iS, iT, iU, e1, iV, iW, iX, iY, iZ, i0, i1, i2, e2 int32
	var e3, q, aT, i3, i4, e4, i5, e5, i6, i7, e6, i8, e7, j, ce, e8 int32
	var cf, T, e9, i9, ja, fa, cg, ch, ci, fb, jb, jc, jd, je, jf, fc int32
	var jg, jh, cj, ji, jj, jk, jl, jm, aU, ck, fd, jn, fe, cl, cm, jo int32
	var jp, ff, jq, fg, jr, js, jt, w, aV, ju, jv, fh, jw, cn, ao, aW int32
	var jx, co, jy, jz, jA, jB, jC, jD, jE, jF, jG, k, cp, fi, cq, U int32
	var fj, jH, jI, fk, cr, cs, ct, fl, jJ, jK, jL, jM, jN, jO, x, aX int32
	var jP, jQ, fm, jR, fn, l, cu, fo, cv, V, fp, jS, jT, fq, cw, cx int32
	var cy, fr, jU, jV, jW, jX, jY, fs, aY, ft, jZ, fu, j0, fv, j1, fw int32
	var j2, fx, cz, j3, j4, aZ, j5, ap, j6, j7, j8, j9, a0, ka, kb, L int32
	var N, kc, kd, fy, fz, ke, n, y, kf, kg, kh, ki, kj, kk, kl, km int32
	var cA, cB, kn, ko, kp, cC, kq, fA, cD, fB, fC, cE, W, a1, fD, fE int32
	var fF, kr, ks, kt, fG, ku, a2, a3, cF, fH, cG, kv, a4, cH, a5, cI int32
	var kw, a6, fI, kx, fJ, ky, a7, cJ, fK, cK, cL, fL, fM, cM, kz, a8 int32
	var fN, kA, fO, kB, cN, cO, kC, cP, cQ, fP, fQ, fR, kD, fS, cR, cS int32
	var aq, kE, fT, kF, kG, cT, a9, cU, kH, kI, ba, bb, fU, kJ, fV, X int32
	var bc, cV, bd, fW, cW, fX, fY, kK, kL, kM, fZ, kN, be, bf, cX, f0 int32
	var cY, kO, bg, cZ, bh, c0, kP, bi, f1, kQ, f2, kR, bj, c1, f3, c2 int32
	var c3, f4, f5, c4, kS, bk, f6, kT, f7, kU, c5, c6, kV, c7, c8, f8 int32
	var f9, ga, kW, gb, c9, da, ar, kX, gc, kY, kZ, gd, bl, ge, k0, k1 int32
	var as, k2, k3, gf, db, bm, gg, k4, dc, gh, k5, dd, de, k6, gi, k7 int32
	var gj, k8, k9, la, lb, bn, lc, ld, le, lf, lg, gk, gl, lh, li, gm int32
	var lj, lk, Y, gn, df, ll, lm, gp, gq, gr, ln, lo, lp, lq, bo, bp int32
	var lr, ls, lt, lu, gs, lv, G, lw, bq, gt, lx, gu, ly, lz, lA, gv int32
	var lB, lC, gw, lD, lE, gx, gy, br, dg, gz, lF, lG, lH, lI, lJ, gA int32
	var lK, lL, lM, gB, gC, lN, lO, lP, lQ, lR, lS, lT, gD, lU, lV, lW int32
	var gE, gF, lX, lY, lZ, l3, l4, l5, l6, l7, l8, bs, l9, gG, gH, gI int32
	var ma, mb, dh, mc, md, me, mf, gJ, mg, mh, gK, gL, mi, gM, gN, u int32
	var O, mj, mk, di, ml, mm, mn int32
	var dj, gO, dk, dl, mo, mp, dm, gP, mq, gQ, dn, do, mr, ms, mt, mu int64
	var mv, gR, mw, mx int64
	_, _, _ = gX, g0, ml
	bt = 0
	gS = m.G0
	e = gS - 304
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	if A != 0 {
		goto ao
	}
ap:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 12
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25376204
	dq = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g4
	dr = l2 + 16
	if l1 != 0 {
		goto aq
	}
	bu = 8637704
ar:
	dj = *(*int64)(unsafe.Add(a, uint32(bu)))
	gO = dj & -4294967296
	if gO == -498216206336 {
		goto as
	}
	if dj&-17179869184 == -532575944704 {
		goto at
	}
	m.StepsLeft = b - 1
	g5 = Fn6871(m, l0, bu)
	a = m.M
	b = m.StepsLeft
	at = g5
au:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
	if at == 0 {
		u = e
		O = bt
		goto c
	}
	if 2 <= uint32(l1) {
		goto av
	}
	gM = e
	gN = at
aw:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(gN) | -498216206336
	u = gM
	O = 1
c:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25376204
	mj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	mk = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(mj))) = mk
	di = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if di != 0 {
		goto ax
	}
ay:
	m.G0 = u + 304
	m.StepsLeft = b
	return O
ao:
	gT = 8429958
	gU = 8476612
	gV = e + 28
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(gW) <= uint32(dp) {
		goto az
	}
aA:
	gX = 4
	gY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+4))))
	Z = gY + dp*40
	gZ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z))), uint32(gT))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+4)), uint32(gU))
	g0 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+8)), uint32(gV))
	g1 = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+32)), uint32(g1))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+24)), uint32(gZ))
	g2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	g3 = g2 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A)+8)), uint32(g3))
	goto ap
az:
	m.StepsLeft = b - 1
	Fn5250(m, A)
	a = m.M
	b = m.StepsLeft
	goto aA
aq:
	bu = dr
	goto ar
as:
	at = base.I32_wrap_i64(dj)
	goto au
at:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8428180
	if gO == -532575944704 {
		goto aB
	}
	ds = 8529440
aC:
	*(*int32)(unsafe.Add(a, uint32(e))) = ds
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, e, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	u = e
	O = bt
	goto c
aB:
	ds = 8480040
	goto aC
av:
	dt = 20
	g6 = m.G1
	du = 52
	dv = 44
	dw = 1
	f = l0
	g7 = l1
	c = e
	g = l0 + du
	z = l0 + 48
	B = dq
	H = e + dt
	I = e + 236
	P = e + 24
	Q = l0 + dt
	R = e + 216
	aa = e + 76
	ab = e + dv
	au = l0 | dw
	av = e + 56
	aw = e + 248
	d = e + 60
	bv = dw
	dx = e + 120
	dy = e + 268
	dz = e + du
	g8 = dr
	g9 = l0 + 12
	ha = g6 + 172
	hb = l0 + dv
	hc = e + 244
	hd = e + 252
	ax = bt
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = g8 + bv<<3
	dk = *(*int64)(unsafe.Add(a, uint32(dA)))
	if dk&-17179869184 == -532575944704 {
		goto g
	}
	if dk&-4294967296 == -498216206336 {
		goto aE
	}
	m.StepsLeft = b - 1
	he = Fn6871(m, f, dA)
	a = m.M
	b = m.StepsLeft
	h = he
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	if h == 0 {
		u = c
		O = ax
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	hf = *(*int32)(unsafe.Add(a, uint32(t)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if hg != 25377512 {
		n = h
		y = t
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	hh = *(*int32)(unsafe.Add(a, uint32(dB)))
	if hh != 25377512 {
		n = h
		y = t
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(hi-12)))
	if hj != 0 {
		n = h
		y = t
		goto a
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if hk&4 != 0 {
		n = h
		y = t
		goto a
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if hl&15 == 0 {
		goto g
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+8)))
	if hm&51203 != 0 {
		n = h
		y = t
		goto a
	}
	dC = ac
	dD = dB
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+9)))
	if hn&2 != 0 {
		n = h
		y = t
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	if dE != 0 {
		goto aH
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ay = hp & 15
	if ay != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+88))
	hq = *(*int32)(unsafe.Add(a, uint32(bw)+916))
	if hq != ac {
		goto k
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bw)+920))
	if hr != t {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(bw)+924))
	if C == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dI = 1023
	dJ = int32(uint32(dH)>>11) & dI
	if dJ == dI {
		goto aI
	}
	v = dJ
	dP = dH
aJ:
	dQ = int32(uint32(dP)>>6) & 31
	if uint32(v) <= uint32(dQ) {
		goto P
	}
	dR = v - dQ
	hz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(hz-16)))
	hA = *(*int32)(unsafe.Add(a, uint32(C)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if hB != 25358736 {
		goto aK
	}
aL:
	by = 16
	dT = dR<<3 + by
	if uint32(dT) <= uint32(by) {
		goto aM
	}
	dU = dT
aN:
	bz = int32(uint32(int32(1)<<(uint(0-base.I32_clz(dU-1))%32))>>3) - 2
aO:
	if uint32(bz) <= uint32(dS) {
		goto P
	}
	m.StepsLeft = b - 1
	hC = Fn6987(m, r, f, dS, bz)
	a = m.M
	b = m.StepsLeft
	if hC == 0 {
		u = c
		O = ax
		goto c
	}
P:
	dV = 0
	hD = *(*int32)(unsafe.Add(a, uint32(r)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	D = int32(uint32(hE)>>6) & 31
	if D == dV {
		bB = dV
		goto Q
	}
	if v == 0 {
		bB = D
		goto Q
	}
	dW = r + 16
	if uint32(v) < uint32(D) {
		goto aP
	}
	dX = D
aQ:
	bA = dW
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bA))) = -523986010112
	dY = bA + 8
	if uint32(dY) < uint32(dW+dX<<3) {
		bA = dY
		goto aR
	}
	bB = D
Q:
	if uint32(v) <= uint32(D) {
		goto R
	}
	dZ = bB - D
	d0 = v - D
	if uint32(d0) <= uint32(dZ) {
		goto R
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d2 = 3
	bC = d1 + dZ<<(uint(d2)%32)
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bC))) = -523986010112
	d3 = bC + 8
	if uint32(d3) < uint32(d1+d0<<(uint(d2)%32)) {
		bC = d3
		goto aS
	}
R:
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J == 0 {
		goto l
	}
	ad = J & -1048576
	hF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if hF == 0 {
		goto aT
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J-8)))
	d4 = hG & -4
aU:
	hH = *(*int32)(unsafe.Add(a, uint32(d4)))
	hI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hH)+8))))
	if hI == 0 {
		goto l
	}
	hJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(hJ)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+16)))
	if hK == 1 {
		goto aV
	}
aW:
	hP = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, hP, J, hR)
	a = m.M
	b = m.StepsLeft
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(C))
	if v == 0 {
		goto g
	}
	d6 = 16
	d7 = 0
	p = d7
	aB = d7
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(h)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	d8 = int32(uint32(hT)>>6) & 31
	if uint32(p) < uint32(d8) {
		goto aY
	}
	hU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d9 = hU - d8<<3 + aB
aZ:
	hV = *(*int32)(unsafe.Add(a, uint32(r)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	ea = int32(uint32(hW)>>6) & 31
	if uint32(p) < uint32(ea) {
		goto a0
	}
	hX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eb = hX - ea<<3 + aB
a1:
	dl = *(*int64)(unsafe.Add(a, uint32(d9)))
	*(*int64)(unsafe.Add(a, uint32(eb))) = dl
	if uint64(dl) < 18446743571198377984 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dl)&-1048576)))
	if i == 0 {
		goto u
	}
	bD = 1
	ec = *(*int32)(unsafe.Add(a, uint32(i)+188))
	bE = r | 0
	if ec != bE {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(p) < uint32(S) {
		goto a2
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+196))
	ee = hZ + S
	if uint32(ee) < uint32(p) {
		goto v
	}
	bF = p + bD
	bG = ee
a3:
	if uint32(p) < uint32(S) {
		goto a4
	}
	bH = S
a5:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bH
	if uint32(bF) < uint32(bG) {
		goto a6
	}
	ef = bF
a7:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = ef - bH
u:
	eg = p + 1
	if v != eg {
		p = eg
		aB = aB + 8
		goto aX
	}
g:
	gL = bv + 1
	if gL != g7 {
		bv = gL
		goto aD
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gM = c
	gN = mi
	goto aw
aE:
	h = base.I32_wrap_i64(dk)
	goto aF
S:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25358724
	mg = *(*int32)(unsafe.Add(a, uint32(c)+244))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mh
	gK = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if dy != gK {
		goto a8
	}
a9:
	if gJ != 0 {
		goto g
	}
	u = c
	O = ax
	goto c
w:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+208))
	md = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(mc))) = md
	me = *(*int32)(unsafe.Add(a, uint32(c)+228))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(me))) = mf
	gJ = dh
	goto S
h:
	dh = 0
	goto w
T:
	ma = *(*int32)(unsafe.Add(a, uint32(c)+48))
	mb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mb
	goto h
U:
	if gI == 0 {
		u = c
		O = ax
		goto c
	}
	goto g
a:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if kf&16 == 0 {
		G = n
		goto b
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+4)))
	if ki&16 == 0 {
		G = n
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(kj-12)))
	if kk != 0 {
		G = n
		goto b
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if kl&4 != 0 {
		G = n
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(y)))
	cA = *(*int32)(unsafe.Add(a, uint32(km)))
	if base.B2i32(25493792 <= uint32(cA))&base.B2i32(uint32(cA) < 25494656) != 0 {
		G = n
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if cB != 0 {
		goto ba
	}
bb:
	kp = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25377500
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = kp
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = cC
	kq = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c + 228
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = kq
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = Q
	fA = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cD = fA & 15
	if cD == 0 {
		goto bc
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	fC = 48
	if fA&fC != fC {
		goto bd
	}
	cE = 0
	W = fB
	a1 = cD
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = a1 - 1
	fE = *(*int32)(unsafe.Add(a, uint32(W+a1<<2)))
	fF = fE & 7
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if kr&8 != 0 {
		goto bf
	}
	if fF == 4 {
		goto m
	}
	kt = *(*int32)(unsafe.Add(a, uint32(W+fD<<2)+44))
	fG = kt
bg:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ku == cE {
		goto bh
	}
	fT = cE
bi:
	kF = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(kF+fT<<3))) = base.I64_extend_i32_u(fG) | base.I64_extend_i32_u(fE)<<32
	kG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cT = kG + 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cT
	a9 = W
	cU = a1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cU) <= 1 {
		goto bk
	}
	ba = a9
	bb = cU - 1
bl:
	fU = 2
	kJ = *(*int32)(unsafe.Add(a, uint32(bb<<(uint(fU)%32)+ba)))
	if kJ == fU {
		a9 = ba
		cU = bb
		goto bj
	}
	cE = cT
	W = ba
	a1 = bb
	goto be
aH:
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ho = *(*int32)(unsafe.Add(a, uint32(dG)))
	if ho == 25377512 {
		dC = dF
		dD = dG
		goto aG
	}
	n = h
	y = t
	goto a
k:
	h5 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25377500
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h5
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	bI = ei & 15
	if bI == 0 {
		goto bm
	}
	ek = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	el = *(*int32)(unsafe.Add(a, uint32(ek+bI<<2)))
	if el&7 == 4 {
		goto bn
	}
	ae = 1
	em = 48
	en = 0
	E = ek
	aC = bI
	af = en
	bJ = en
	bK = el
	eo = ae
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[4])))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+1476))
	if h8 == bK {
		goto bp
	}
	bL = aC - 1
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if h9&8 == 0 {
		goto bq
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(E+bL<<1)+36)))
	if ah&24 == 0 {
		goto br
	}
	L = ae
	N = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25377500
	kc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kc))) = kd
	fy = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aa != fy {
		goto bs
	}
bt:
	if N != 0 {
		gI = L
		goto U
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ke = *(*int32)(unsafe.Add(a, uint32(fz)))
	n = fz
	y = ke
	goto a
aI:
	hs = *(*int32)(unsafe.Add(a, uint32(C)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ht+5))))
	aA = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aA == 0 {
		bx = az
		goto V
	}
	hu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dK = hu&15 - 1
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if hv&8 != 0 {
		goto bu
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aA+dK<<2)+44))
	dL = hx
bv:
	dM = int32(uint32(dL) >> 8)
	if dM == 16777215 {
		bx = az
		goto V
	}
	dN = dM + 1
	if uint32(az) < uint32(dN) {
		goto bw
	}
	dO = az
bx:
	bx = dO
V:
	hy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = bx
	dP = hy
	goto aJ
bu:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(aA+dK<<1)+36)))
	dL = hw
	goto bv
bw:
	dO = dN
	goto bx
aK:
	if uint32(dR) < 7 {
		bz = 6
		goto aO
	}
	goto aL
aM:
	dU = by
	goto aN
aP:
	dX = v
	goto aQ
aT:
	d4 = ad + 32
	goto aU
aV:
	hL = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+68))
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN+172)))
	if hM != hO {
		goto l
	}
	goto aW
aY:
	d9 = h + d6 + p<<3
	goto aZ
a0:
	eb = r + d6 + p<<3
	goto a1
v:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if h0 != 1 {
		goto x
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bE&-1048576)))
	if h1 != 0 {
		goto x
	}
	if ec != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = bD
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = bE
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(h3) < uint32(h4) {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
x:
	goto u
a2:
	ed = p + bD
	if uint32(ed) < uint32(S) {
		goto v
	}
	hY = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bF = ed
	bG = hY + S
	goto a3
a4:
	bH = p
	goto a5
a6:
	ef = bG
	goto a7
bA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.StepsLeft = b - 1
	h2 = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if h2 == 0 {
		goto bA
	}
	goto bz
y:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	it = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = it
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = Q
	iu = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c + 208
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = iu
	if b1|ay != 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	eH = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eI = 48
	if eH&eI == eI {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eJ = 48
	if b5&eJ == eJ {
		goto i
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if iv != 0 {
		goto i
	}
	iw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if iw != 16 {
		goto i
	}
	if (b5^eH)&1984 == 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = hb
	iz = *(*int32)(unsafe.Add(a, uint32(am)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = c + 240
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = iA
	b6 = 0
	eK = *(*int32)(unsafe.Add(a, uint32(aR)))
	iB = *(*int32)(unsafe.Add(a, uint32(eK)))
	iC = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	m.StepsLeft = b - 1
	b7 = Fn5880(m, f, iB, int32(uint32(iC)>>6)&31, aw, iE&15, 16, b6)
	a = m.M
	b = m.StepsLeft
	iF = *(*int32)(unsafe.Add(a, uint32(c)+240))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG
	if b7 == b6 {
		a0 = b6
		goto z
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = iJ
	eL = iH
	b8 = b7
	aS = iI
bD:
	eM = int32(uint32(eL)>>6) & 31
	if uint32(o) <= uint32(eM) {
		goto A
	}
	eN = o - eM
	iK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(iK-16)))
	iL = *(*int32)(unsafe.Add(a, uint32(b8)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	if iM != 25358736 {
		goto bE
	}
bF:
	b9 = 16
	eP = eN<<3 + b9
	if uint32(eP) <= uint32(b9) {
		goto bG
	}
	eQ = eP
bH:
	ca = int32(uint32(int32(1)<<(uint(0-base.I32_clz(eQ-1))%32))>>3) - 2
bI:
	if uint32(ca) <= uint32(eO) {
		goto A
	}
	m.StepsLeft = b - 1
	iN = Fn6987(m, s, f, eO, ca)
	a = m.M
	b = m.StepsLeft
	if iN != 0 {
		goto A
	}
	a0 = 0
z:
	ka = *(*int32)(unsafe.Add(a, uint32(c)+208))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kb
	L = a0
	N = 1
	goto d
bm:
	ej = 0
	o = ej
	b1 = ej
	b2 = 1
	goto y
bn:
	L = 1
	N = 0
	goto d
bJ:
	L = ae
	N = 0
	goto d
bp:
	L = ae
	N = 0
	goto d
B:
	if base.B2i32(ei&em != em) == 0 {
		goto bK
	}
	if aC != 1 {
		goto bL
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ir&16 == 0 {
		o = aj
		b1 = ak
		b2 = al
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(E)+36))
	aP = is
	aQ = 8
W:
	eG = *(*int32)(unsafe.Add(a, uint32(aP+aQ<<2)))
	if eG&7 != 4 {
		E = aP
		aC = aQ
		af = aj
		bJ = ak
		bK = eG
		eo = al
		goto bo
	}
	goto bJ
n:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ia == af {
		goto bM
	}
	eD = af
bN:
	im = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(im+eD<<3))) = base.I64_extend_i32_u(aD) | base.I64_extend_i32_u(bK)<<32
	in = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eE = in + 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eE
	aj = eE
	ak = aE
	al = eo
	goto B
br:
	if ah&255 == 7 {
		aD = ah
		aE = bJ
		goto n
	}
	eq = 1
	if ah&2 != 0 {
		aD = ah
		aE = eq
		goto n
	}
	aj = af
	ak = eq
	al = 0
	goto B
bO:
	if ag&231 == 7 {
		aD = ag
		aE = bJ
		goto n
	}
	ep = 1
	if ag&2 != 0 {
		aD = ag
		aE = ep
		goto n
	}
	aj = af
	ak = ep
	al = 0
	goto B
bq:
	ag = *(*int32)(unsafe.Add(a, uint32(E+bL<<2)+44))
	if ag&24 == 0 {
		goto bO
	}
	L = ae
	N = 0
	goto d
bM:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aF == d+16 {
		goto bP
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 0 {
		goto bQ
	}
	if uint32(aG) <= 134217727 {
		goto bR
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN&1 != 0 {
		goto bS
	}
	ib = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+74)) = uint8(ib)
	ai = 0
o:
	if ai == 0 {
		goto bT
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eD = il
	goto bN
C:
	bO = aH << 3
	m.StepsLeft = b - 1
	aI = Fn1061(m, bO)
	a = m.M
	b = m.StepsLeft
	if d+16 == aF {
		goto bU
	}
	if aI == 0 {
		goto bV
	}
	bU = aI
	bV = aF
bW:
	ij = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ij == 0 {
		goto bX
	}
	bW = bV
	bX = bU
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = mp
	ez = 8
	eA = bW + ez
	eB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(eA) < uint32(eB+ik<<3) {
		bW = eA
		bX = bX + ez
		goto bY
	}
	eC = eB
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	bY = bU
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bY
	bZ = 1
Y:
	ai = bZ
	goto o
bP:
	aH = 32
	goto C
bQ:
	aH = 1
	goto C
bR:
	bM = 1
	er = aG << 4
	aH = aG<<(uint(bM)%32) | base.B2i32(7 < uint32(bM<<(uint(0-base.I32_clz(er-bM))%32)-er))
	goto C
bS:
	m.StepsLeft = b - 1
	Fn6732(m, bN&-2)
	a = m.M
	b = m.StepsLeft
	ai = 0
	goto o
bU:
	if aI == 0 {
		goto b0
	}
	aK = aI
	bQ = aF
b1:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eu == 0 {
		bY = aK
		goto X
	}
	bR = bQ
	bS = aK
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = mo
	ev = 8
	ew = bR + ev
	if uint32(ew) < uint32(bQ+eu<<3) {
		bR = ew
		bS = bS + ev
		goto b2
	}
	bY = aK
	goto X
b0:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP&1 == 0 {
		goto b3
	}
	aJ = 0
	es = bP & -2
	id = *(*int32)(unsafe.Add(a, uint32(es)+112))
	m.StepsLeft = b - 1
	et = Fn5610(m, id, aJ, bO, aJ, es)
	a = m.M
	b = m.StepsLeft
	if et == aJ {
		bZ = aJ
		goto Y
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = et
	bQ = ie
	goto b1
b3:
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+73)) = uint8(ic)
	ai = 0
	goto o
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT&1 == 0 {
		goto b4
	}
	aL = 0
	ex = bT & -2
	ih = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	m.StepsLeft = b - 1
	ey = Fn5610(m, ih, aL, bO, aL, ex)
	a = m.M
	b = m.StepsLeft
	if ey == aL {
		bZ = aL
		goto Y
	}
	ii = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = ey
	bV = ii
	goto bW
b4:
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(bT)+73)) = uint8(ig)
	ai = 0
	goto o
bX:
	eC = bV
	goto bZ
bT:
	L = 0
	N = 1
	goto d
bK:
	aM = E
	b0 = aC
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b0) <= 1 {
		goto b6
	}
	aN = aM
	aO = b0 - 1
b7:
	eF = 2
	iq = *(*int32)(unsafe.Add(a, uint32(aO<<(uint(eF)%32)+aN)))
	if iq == eF {
		aM = aN
		b0 = aO
		goto b5
	}
	aP = aN
	aQ = aO
	goto W
b6:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if io&16 == 0 {
		o = aj
		b1 = ak
		b2 = al
		goto y
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	aN = ip
	aO = 8
	goto b7
bL:
	aP = E
	aQ = bL
	goto W
i:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = -523986010112
	jl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 240
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = jl
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 2
	jm = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c + 228
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = jm
	if o != 0 {
		goto b8
	}
b9:
	aY = 1
	ft = 0
	if base.B2i32(ay == ft)&b2 == ft {
		ap = aY
		goto p
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fv = 48
	if j0&fv == fv {
		ap = aY
		goto p
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	fx = 48
	if j2&fx == fx {
		ap = aY
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(cz)+924)) = fw
	*(*int32)(unsafe.Add(a, uint32(cz)+920)) = fu
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(cz)+916)) = j3
	ap = aY
p:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(j8))) = j9
	a0 = ap
	goto z
bB:
	ix = *(*int32)(unsafe.Add(a, uint32(b3)))
	iy = *(*int32)(unsafe.Add(a, uint32(am)))
	if ix == iy {
		s = aR
		eL = b5
		b8 = am
		aS = b4
		goto bD
	}
	goto bC
A:
	eR = 0
	iO = *(*int32)(unsafe.Add(a, uint32(s)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	F = int32(uint32(iP)>>6) & 31
	if F == eR {
		cc = eR
		goto Z
	}
	if o == 0 {
		cc = F
		goto Z
	}
	eS = s + 16
	if uint32(o) < uint32(F) {
		goto ca
	}
	eT = F
cb:
	cb = eS
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cb))) = -523986010112
	eU = cb + 8
	if uint32(eU) < uint32(eS+eT<<3) {
		cb = eU
		goto cc
	}
	cc = F
Z:
	if uint32(o) <= uint32(F) {
		goto aa
	}
	eV = cc - F
	eW = o - F
	if uint32(eW) <= uint32(eV) {
		goto aa
	}
	eX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eY = 3
	cd = eX + eV<<(uint(eY)%32)
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cd))) = -523986010112
	eZ = cd + 8
	if uint32(eZ) < uint32(eX+eW<<(uint(eY)%32)) {
		cd = eZ
		goto cd
	}
aa:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 0 {
		goto q
	}
	an = K & -1048576
	iQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if iQ == 0 {
		goto ce
	}
	iR = *(*int32)(unsafe.Add(a, uint32(K-8)))
	e0 = iR & -4
cf:
	iS = *(*int32)(unsafe.Add(a, uint32(e0)))
	iT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iS)+8))))
	if iT == 0 {
		goto q
	}
	iU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(iU)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+16)))
	if iV == 1 {
		goto cg
	}
ch:
	i0 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, i0, K, i2)
	a = m.M
	b = m.StepsLeft
q:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(b8))
	if o != 0 {
		goto ci
	}
cj:
	jg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+88))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(cj)+924)) = jj
	*(*int32)(unsafe.Add(a, uint32(cj)+920)) = jh
	jk = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(cj)+916)) = jk
	a0 = 1
	goto z
bE:
	if uint32(eN) < 7 {
		ca = 6
		goto bI
	}
	goto bF
bG:
	eQ = b9
	goto bH
ca:
	eT = o
	goto cb
ce:
	e0 = an + 32
	goto cf
cg:
	iW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+68))
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY+172)))
	if iX != iZ {
		goto q
	}
	goto ch
ci:
	e2 = 16
	e3 = 0
	q = e3
	aT = e3
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	e4 = int32(uint32(i4)>>6) & 31
	if uint32(q) < uint32(e4) {
		goto cl
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	e5 = i5 - e4<<3 + aT
cm:
	i6 = *(*int32)(unsafe.Add(a, uint32(s)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	e6 = int32(uint32(i7)>>6) & 31
	if uint32(q) < uint32(e6) {
		goto cn
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e7 = i8 - e6<<3 + aT
co:
	dm = *(*int64)(unsafe.Add(a, uint32(e5)))
	*(*int64)(unsafe.Add(a, uint32(e7))) = dm
	if uint64(dm) < 18446743571198377984 {
		goto D
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dm)&-1048576)))
	if j == 0 {
		goto D
	}
	ce = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	cf = s | 0
	if e8 != cf {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(q) < uint32(T) {
		goto cp
	}
	ja = *(*int32)(unsafe.Add(a, uint32(j)+196))
	fa = ja + T
	if uint32(fa) < uint32(q) {
		goto E
	}
	cg = q + ce
	ch = fa
cq:
	if uint32(q) < uint32(T) {
		goto cr
	}
	ci = T
cs:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ci
	if uint32(cg) < uint32(ch) {
		goto ct
	}
	fb = cg
cu:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = fb - ci
D:
	fc = q + 1
	if o != fc {
		q = fc
		aT = aT + 8
		goto ck
	}
	goto cj
cl:
	e5 = aS + e2 + q<<3
	goto cm
cn:
	e7 = s + e2 + q<<3
	goto co
E:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if jb != 1 {
		goto F
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cf&-1048576)))
	if jc != 0 {
		goto F
	}
	if e8 != 0 {
		goto cv
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = ce
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = cf
	je = *(*int32)(unsafe.Add(a, uint32(j)+172))
	jf = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(je) < uint32(jf) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
F:
	goto D
cp:
	e9 = q + ce
	if uint32(e9) < uint32(T) {
		goto E
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	cg = e9
	ch = i9 + T
	goto cq
cr:
	ci = q
	goto cs
ct:
	fb = ch
	goto cu
cx:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	jd = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		goto cx
	}
	goto cw
cy:
	ap = 0
	goto p
cz:
	j4 = m.G0
	aZ = j4 - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aU
	m.StepsLeft = b - 1
	j5 = Fn10873(m, 8584077, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = j5
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	aU = o - 1
	ck = o<<3 - 8
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(fd) <= uint32(aU) {
		goto cz
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gP = *(*int64)(unsafe.Add(a, uint32(jn+ck)))
	fe = base.I32_wrap_i64(int64(uint64(gP) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = fe
	cl = int32(uint32(base.I32_wrap_i64(gP)) >> 8)
	cm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jo = *(*int32)(unsafe.Add(a, uint32(cm)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	ff = int32(uint32(jp)>>6) & 31
	if uint32(cl) < uint32(ff) {
		goto cB
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	fg = jq + (cl-ff)<<3
cC:
	mq = *(*int64)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = mq
	if ay == 0 {
		goto ab
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn6985(m, c+36, jr, f, fe)
	a = m.M
	b = m.StepsLeft
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if js == 0 {
		goto ab
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w = int32(uint32(jt) >> 8)
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(aV)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	fh = int32(uint32(jv)>>6) & 31
	if uint32(w) < uint32(fh) {
		goto cD
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	cn = jw + (w-fh)<<3
cE:
	gQ = *(*int64)(unsafe.Add(a, uint32(cn)))
	if uint64(gQ) < 18446743571198377984 {
		goto j
	}
	ao = base.I32_wrap_i64(gQ)
	aW = ao & -1048576
	jx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if jx != 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	jy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(co)+8))))
	if jy == 0 {
		goto j
	}
	jz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW+int32(uint32(ao)>>6)&16380-192)))))
	if int32(uint32(jz)>>(uint(int32(uint32(ao)>>3))%32))&1 != 0 {
		goto j
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(co)+16)))
	if jA == 1 {
		goto cF
	}
cG:
	jE = *(*int32)(unsafe.Add(a, uint32(co)+4))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ao&-4096)+4)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, jE, ao, jG)
	a = m.M
	b = m.StepsLeft
j:
	dn = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(cn))) = dn
	if uint64(dn) < 18446743571198377984 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dn)&-1048576)))
	if k == 0 {
		goto e
	}
	cp = 1
	fi = *(*int32)(unsafe.Add(a, uint32(k)+188))
	cq = aV | 0
	if fi != cq {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(w) < uint32(U) {
		goto cH
	}
	jI = *(*int32)(unsafe.Add(a, uint32(k)+196))
	fk = jI + U
	if uint32(fk) < uint32(w) {
		goto G
	}
	cr = w + cp
	cs = fk
cI:
	if uint32(w) < uint32(U) {
		goto cJ
	}
	ct = U
cK:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = ct
	if uint32(cr) < uint32(cs) {
		goto cL
	}
	fl = cr
cM:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = fl - ct
e:
	fs = aU - 1
	if fs != -1 {
		aU = fs
		ck = ck - 8
		goto cA
	}
	goto b9
cB:
	fg = cm + cl<<3 + 16
	goto cC
ab:
	m.StepsLeft = b - 1
	jO = Fn5893(m, f, H, I, 7, c+36)
	a = m.M
	b = m.StepsLeft
	if jO == 0 {
		goto cy
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jP = *(*int32)(unsafe.Add(a, uint32(aX)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	fm = int32(uint32(jQ)>>6) & 31
	if uint32(x) < uint32(fm) {
		goto cN
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	fn = jR + (x-fm)<<3
cO:
	do = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(fn))) = do
	if uint64(do) < 18446743571198377984 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(do)&-1048576)))
	if l == 0 {
		goto e
	}
	cu = 1
	fo = *(*int32)(unsafe.Add(a, uint32(l)+188))
	cv = aX | 0
	if fo != cv {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(x) < uint32(V) {
		goto cP
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l)+196))
	fq = jT + V
	if uint32(fq) < uint32(x) {
		goto H
	}
	cw = x + cu
	cx = fq
cQ:
	if uint32(x) < uint32(V) {
		goto cR
	}
	cy = V
cS:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = cy
	if uint32(cw) < uint32(cx) {
		goto cT
	}
	fr = cw
cU:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = fr - cy
cV:
	goto e
cD:
	cn = aV + w<<3 + 16
	goto cE
cF:
	jB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+68))
	jD = *(*int32)(unsafe.Add(a, uint32(ha)))
	if jC != jD {
		goto j
	}
	goto cG
G:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if jJ != 1 {
		goto I
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cq&-1048576)))
	if jK != 0 {
		goto I
	}
	if fi != 0 {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = cp
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = cq
	jM = *(*int32)(unsafe.Add(a, uint32(k)+172))
	jN = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(jM) < uint32(jN) {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
I:
	goto e
cH:
	fj = w + cp
	if uint32(fj) < uint32(U) {
		goto G
	}
	jH = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cr = fj
	cs = jH + U
	goto cI
cJ:
	ct = w
	goto cK
cL:
	fl = cs
	goto cM
cY:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	jL = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if jL == 0 {
		goto cY
	}
	goto cX
cN:
	fn = aX + x<<3 + 16
	goto cO
H:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if jU != 1 {
		goto J
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cv&-1048576)))
	if jV != 0 {
		goto J
	}
	if fo != 0 {
		goto cZ
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = cu
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = cv
	jX = *(*int32)(unsafe.Add(a, uint32(l)+172))
	jY = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(jX) < uint32(jY) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
J:
	goto cV
cP:
	fp = x + cu
	if uint32(fp) < uint32(V) {
		goto H
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l)+196))
	cw = fp
	cx = jS + V
	goto cQ
cR:
	cy = x
	goto cS
cT:
	fr = cx
	goto cU
c1:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	m.StepsLeft = b - 1
	jW = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if jW == 0 {
		goto c1
	}
	goto c0
bs:
	m.StepsLeft = b - 1
	Fn1062(m, fy)
	a = m.M
	b = m.StepsLeft
	goto bt
b:
	*(*int64)(unsafe.Add(a, uint32(c)+260)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = dy
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25358704
	lw = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = lw
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aa
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(dx))) = bq
	*(*int32)(unsafe.Add(a, uint32(dx)+3)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g9
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = au
	gt = 25361960
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gt
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 240518168576
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hd
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bq
	lx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gu = c + 48
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lx
	m.StepsLeft = b - 1
	ly = Fn6680(m, gu, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gt
	lz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lA
	gv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if gv != 0 {
		goto c2
	}
c3:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lC
	gw = 0
	if ly == gw {
		gJ = gw
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 2
	lD = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c + 228
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = lD
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = -523986010112
	lE = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 208
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = lE
	gx = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if gx == 0 {
		goto c4
	}
	gy = 0
	br = gy
	dg = gy
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uint32(br) < uint32(gz) {
		goto c6
	}
	l8 = m.G0
	bs = l8 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(bs))) = br
	m.StepsLeft = b - 1
	l9 = Fn10873(m, 8584077, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = l9
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	kn = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if kn != 0 {
		G = n
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if ko != 0 {
		G = n
		goto b
	}
	goto bb
r:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(lr))) = ls
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25377500
	lt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lu
	gs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aa != gs {
		goto c7
	}
c8:
	if bp != 0 {
		gI = bo
		goto U
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = lv
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = -523986010112
	k2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = k2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	k3 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k3
	mv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = mv | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 208
	gf = c + 240
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = gf
	if as == 0 {
		goto c9
	}
	db = as<<3 - 8
	bm = as - 1
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(bm) < uint32(gg) {
		goto db
	}
	lb = m.G0
	bn = lb - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	m.StepsLeft = b - 1
	lc = Fn10873(m, 8584077, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = lc
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	as = 0
	goto K
m:
	bo = 1
	bp = 0
	goto r
bd:
	fV = 0
	X = fB
	bc = cD
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = fV
	bd = X + bc<<2
	fW = bc
	cW = X + bc<<1 + 34
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bd)))
	fY = fX & 7
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if kK&8 == 0 {
		goto de
	}
	if fY == 4 {
		goto m
	}
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	fZ = kM
df:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if kN == cV {
		goto dg
	}
	gc = cV
dh:
	kY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(kY+gc<<3))) = base.I64_extend_i32_u(fZ) | base.I64_extend_i32_u(fX)<<32
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gd = 1
	bl = kZ + gd
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bl
	ge = fW - gd
	if ge != 0 {
		cV = bl
		bd = bd - 4
		fW = ge
		cW = cW - 2
		goto dd
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if k0&16 == 0 {
		as = bl
		goto K
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(X)+36))
	fV = bl
	X = k1
	bc = 8
	goto dc
bf:
	if fF == 4 {
		goto m
	}
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(W+fD<<1)+36)))
	fG = ks
	goto bg
bh:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a2 == d+16 {
		goto di
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 0 {
		goto dj
	}
	if uint32(a3) <= 134217727 {
		goto dk
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if cG&1 != 0 {
		goto dl
	}
	kv = 1
	*(*uint8)(unsafe.Add(a, uint32(cG)+74)) = uint8(kv)
	aq = 0
s:
	if aq == 0 {
		goto dm
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fT = kE
	goto bi
L:
	cH = a4 << 3
	m.StepsLeft = b - 1
	a5 = Fn1061(m, cH)
	a = m.M
	b = m.StepsLeft
	if d+16 == a2 {
		goto dn
	}
	if a5 == 0 {
		goto do
	}
	cN = a5
	cO = a2
dp:
	kC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kC == 0 {
		goto dq
	}
	cP = cO
	cQ = cN
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = ms
	fP = 8
	fQ = cP + fP
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(fQ) < uint32(fR+kD<<3) {
		cP = fQ
		cQ = cQ + fP
		goto dr
	}
	fS = fR
ds:
	m.StepsLeft = b - 1
	Fn1062(m, fS)
	a = m.M
	b = m.StepsLeft
	cR = cN
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cR
	cS = 1
ad:
	aq = cS
	goto s
di:
	a4 = 32
	goto L
dj:
	a4 = 1
	goto L
dk:
	cF = 1
	fH = a3 << 4
	a4 = a3<<(uint(cF)%32) | base.B2i32(7 < uint32(cF<<(uint(0-base.I32_clz(fH-cF))%32)-fH))
	goto L
dl:
	m.StepsLeft = b - 1
	Fn6732(m, cG&-2)
	a = m.M
	b = m.StepsLeft
	aq = 0
	goto s
dn:
	if a5 == 0 {
		goto dt
	}
	a7 = a5
	cJ = a2
du:
	fK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fK == 0 {
		cR = a7
		goto ac
	}
	cK = cJ
	cL = a7
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = *(*int64)(unsafe.Add(a, uint32(cK)))
	*(*int64)(unsafe.Add(a, uint32(cL))) = mr
	fL = 8
	fM = cK + fL
	if uint32(fM) < uint32(cJ+fK<<3) {
		cK = fM
		cL = cL + fL
		goto dv
	}
	cR = a7
	goto ac
dt:
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if cI&1 == 0 {
		goto dw
	}
	a6 = 0
	fI = cI & -2
	kx = *(*int32)(unsafe.Add(a, uint32(fI)+112))
	m.StepsLeft = b - 1
	fJ = Fn5610(m, kx, a6, cH, a6, fI)
	a = m.M
	b = m.StepsLeft
	if fJ == a6 {
		cS = a6
		goto ad
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = fJ
	cJ = ky
	goto du
dw:
	kw = 1
	*(*uint8)(unsafe.Add(a, uint32(cI)+73)) = uint8(kw)
	aq = 0
	goto s
do:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if cM&1 == 0 {
		goto dx
	}
	a8 = 0
	fN = cM & -2
	kA = *(*int32)(unsafe.Add(a, uint32(fN)+112))
	m.StepsLeft = b - 1
	fO = Fn5610(m, kA, a8, cH, a8, fN)
	a = m.M
	b = m.StepsLeft
	if fO == a8 {
		cS = a8
		goto ad
	}
	kB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = fO
	cO = kB
	goto dp
dx:
	kz = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+73)) = uint8(kz)
	aq = 0
	goto s
dq:
	fS = cO
	goto ds
dm:
	bo = 0
	bp = 1
	goto r
bk:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if kH&16 == 0 {
		as = cT
		goto K
	}
	kI = *(*int32)(unsafe.Add(a, uint32(a9)+36))
	ba = kI
	bb = 8
	goto bl
de:
	if fY == 4 {
		goto m
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bd+40)))
	fZ = kL
	goto df
dg:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if be == d+16 {
		goto dy
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bf == 0 {
		goto dz
	}
	if uint32(bf) <= 134217727 {
		goto dA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if cY&1 != 0 {
		goto dB
	}
	kO = 1
	*(*uint8)(unsafe.Add(a, uint32(cY)+74)) = uint8(kO)
	ar = 0
t:
	if ar == 0 {
		goto dC
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gc = kX
	goto dh
M:
	cZ = bg << 3
	m.StepsLeft = b - 1
	bh = Fn1061(m, cZ)
	a = m.M
	b = m.StepsLeft
	if d+16 == be {
		goto dD
	}
	if bh == 0 {
		goto dE
	}
	c5 = bh
	c6 = be
dF:
	kV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kV == 0 {
		goto dG
	}
	c7 = c6
	c8 = c5
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(c8))) = mu
	f8 = 8
	f9 = c7 + f8
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(f9) < uint32(ga+kW<<3) {
		c7 = f9
		c8 = c8 + f8
		goto dH
	}
	gb = ga
dI:
	m.StepsLeft = b - 1
	Fn1062(m, gb)
	a = m.M
	b = m.StepsLeft
	c9 = c5
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c9
	da = 1
af:
	ar = da
	goto t
dy:
	bg = 32
	goto M
dz:
	bg = 1
	goto M
dA:
	cX = 1
	f0 = bf << 4
	bg = bf<<(uint(cX)%32) | base.B2i32(7 < uint32(cX<<(uint(0-base.I32_clz(f0-cX))%32)-f0))
	goto M
dB:
	m.StepsLeft = b - 1
	Fn6732(m, cY&-2)
	a = m.M
	b = m.StepsLeft
	ar = 0
	goto t
dD:
	if bh == 0 {
		goto dJ
	}
	bj = bh
	c1 = be
dK:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f3 == 0 {
		c9 = bj
		goto ae
	}
	c2 = c1
	c3 = bj
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = mt
	f4 = 8
	f5 = c2 + f4
	if uint32(f5) < uint32(c1+f3<<3) {
		c2 = f5
		c3 = c3 + f4
		goto dL
	}
	c9 = bj
	goto ae
dJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c0&1 == 0 {
		goto dM
	}
	bi = 0
	f1 = c0 & -2
	kQ = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	m.StepsLeft = b - 1
	f2 = Fn5610(m, kQ, bi, cZ, bi, f1)
	a = m.M
	b = m.StepsLeft
	if f2 == bi {
		da = bi
		goto af
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = f2
	c1 = kR
	goto dK
dM:
	kP = 1
	*(*uint8)(unsafe.Add(a, uint32(c0)+73)) = uint8(kP)
	ar = 0
	goto t
dE:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c4&1 == 0 {
		goto dN
	}
	bk = 0
	f6 = c4 & -2
	kT = *(*int32)(unsafe.Add(a, uint32(f6)+112))
	m.StepsLeft = b - 1
	f7 = Fn5610(m, kT, bk, cZ, bk, f6)
	a = m.M
	b = m.StepsLeft
	if f7 == bk {
		da = bk
		goto af
	}
	kU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = f7
	c6 = kU
	goto dF
dN:
	kS = 1
	*(*uint8)(unsafe.Add(a, uint32(c4)+73)) = uint8(kS)
	ar = 0
	goto t
dG:
	gb = c6
	goto dI
dC:
	bo = 0
	bp = 1
	goto r
ag:
	*(*int32)(unsafe.Add(a, uint32(gr))) = gp
	ln = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(c)+240))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lq
	bo = gq
	bp = 1
	goto r
c9:
	gp = gf
	gq = 1
	gr = g
	goto ag
N:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+212))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+208))
	gp = ll
	gq = df
	gr = lm
	goto ag
dO:
	df = 1
	goto N
ah:
	gn = bm - 1
	if gn != -1 {
		db = db - 8
		bm = gn
		goto da
	}
	goto dO
f:
	switch Y {
	case 0, 9:
		goto ah
	default:
		df = 0
		goto N
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	ld = *(*int32)(unsafe.Add(a, uint32(c)+20))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	gk = *(*int32)(unsafe.Add(a, uint32(lg)+20))
	if gk == 0 {
		goto aj
	}
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+16))
	if gl == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	lh = m.T0[gl].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, H, ab, aw, R, c+32)
	a = m.M
	b = m.StepsLeft
	if lh != 0 {
		goto ak
	}
	Y = 1
	goto f
db:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gR = *(*int64)(unsafe.Add(a, uint32(k4+db)))
	mw = int64(uint64(gR) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(mw)
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(dc)))
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if gh != k5 {
		goto al
	}
	dd = base.I32_wrap_i64(gR)
	if dd&24 != 0 {
		goto al
	}
	if dd&2 == 0 {
		goto ah
	}
	de = int32(uint32(dd) >> 8)
	k6 = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	gi = int32(uint32(k6)>>6) & 31
	if uint32(de) < uint32(gi) {
		goto dP
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	gj = k7 + (de-gi)<<3
dQ:
	mx = *(*int64)(unsafe.Add(a, uint32(gj)))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = mx
	goto ai
al:
	m.StepsLeft = b - 1
	k8 = Fn1824(m, f, P, ab, c+32)
	a = m.M
	b = m.StepsLeft
	if k8 == 0 {
		Y = 1
		goto f
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if k9 == 0 {
		Y = 9
		goto f
	}
	m.StepsLeft = b - 1
	la = Fn1825(m, f, P, P, ab, aw)
	a = m.M
	b = m.StepsLeft
	if la != 0 {
		goto ai
	}
	df = 0
	goto N
dP:
	gj = dc + de<<3 + 16
	goto dQ
ak:
	gm = 0
	lj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if lj == gm {
		Y = gm
		goto f
	}
	m.StepsLeft = b - 1
	lk = Fn1070(m, c+32, f, H, ab)
	a = m.M
	b = m.StepsLeft
	Y = lk ^ 1
	goto f
aj:
	m.StepsLeft = b - 1
	li = Fn7013(m, f, H, ab, aw, R, c+32)
	a = m.M
	b = m.StepsLeft
	if li != 0 {
		goto ak
	}
	Y = 1
	goto f
c7:
	m.StepsLeft = b - 1
	Fn1062(m, gs)
	a = m.M
	b = m.StepsLeft
	goto c8
c2:
	m.StepsLeft = b - 1
	Fn1062(m, gv)
	a = m.M
	b = m.StepsLeft
	goto c3
c4:
	dh = 1
	goto w
dR:
	dh = gG
	goto w
O:
	gG = 1
	gH = br + gG
	if gx != gH {
		br = gH
		dg = dg + 4
		goto c5
	}
	goto dR
c6:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+256))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+dg)))
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = lG
	m.StepsLeft = b - 1
	lH = Fn1824(m, f, P, I, c+32)
	a = m.M
	b = m.StepsLeft
	if lH == 0 {
		goto h
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if lI != 1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	lJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lJ
	gA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(gA) | -498216206336
	lK = *(*int32)(unsafe.Add(a, uint32(gA)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	gB = *(*int32)(unsafe.Add(a, uint32(lM)+20))
	if gB != 0 {
		goto dS
	}
dT:
	m.StepsLeft = b - 1
	lN = Fn6978(m, f, P, av, I, R)
	a = m.M
	b = m.StepsLeft
	lO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lP
	if lN == 0 {
		goto h
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	lT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lT
	gD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(gD) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = -1
	lU = *(*int32)(unsafe.Add(a, uint32(gD)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	gE = *(*int32)(unsafe.Add(a, uint32(lW)+20))
	if gE == 0 {
		goto am
	}
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+16))
	if gF == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	lX = m.T0[gF].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, H, I, R, av, c+36)
	a = m.M
	b = m.StepsLeft
	if lX != 0 {
		goto an
	}
	goto T
dV:
	m.StepsLeft = b - 1
	lQ = m.T0[gC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, P, av, I, R)
	a = m.M
	b = m.StepsLeft
	lR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lS
	if lQ == 0 {
		goto h
	}
	goto dU
dS:
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	if gC != 0 {
		goto dV
	}
	goto dT
an:
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if lZ == 0 {
		goto dW
	}
	m.StepsLeft = b - 1
	l5 = Fn1070(m, c+36, f, H, I)
	a = m.M
	b = m.StepsLeft
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l7
	if l5 != 0 {
		goto O
	}
	goto h
am:
	m.StepsLeft = b - 1
	lY = Fn7013(m, f, H, I, R, av, c+36)
	a = m.M
	b = m.StepsLeft
	if lY == 0 {
		goto T
	}
	goto an
dW:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l4
	goto O
a8:
	m.StepsLeft = b - 1
	Fn1062(m, gK)
	a = m.M
	b = m.StepsLeft
	goto a9
ax:
	ml = 8
	mm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(di)+8))))
	mn = mm - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(di)+8)), uint32(mn))
	goto ay
}
func Fn2489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ao, hd, b, dj, he, hf, hg, bn, hh, bo, dk, bp, hi, bq, dl, dm int32
	var hj, dn, D, do, br, dp, dq, hk, hl, bs, hm, hn, ho, hp, bt, hq int32
	var hr, ap, hs, ht, dr, ds, bu, hu, hv, dt, hw, du, bv, dv, hx, hy int32
	var bw, dw, bx, hz, hA, hB, by, hC, hD, aq, hE, hF, dx, hG, E, bz int32
	var hH, hI, dy, hJ, dz, bA, dA, hK, hL, bB, dB, hM, dC, hN, dD, bC int32
	var dE, bD, hO, hP, hQ, bE, hR, hS, ar, hT, hU, dF, hV, U, dG, as int32
	var at, bF, hW, dH, hX, bG, au, F, hY, e, hZ, h0, h1, h2, G, h3 int32
	var bH, dI, h4, h5, h6, bI, h7, bJ, dJ, h8, bK, dK, h9, dL, ia, ib int32
	var ic, id, H, ie, ig, ih, dM, av, bL, ii, dN, ij, bM, aw, ik, dO int32
	var ax, bN, il, dP, im, bO, ay, in, az, bP, io, dQ, ip, bQ, aA, iq int32
	var ir, is, it, V, bR, iu, aB, g, iv, dR, iw, ix, i, iy, dS, I int32
	var dT, bS, dU, dV, iz, iA, bT, iB, iC, iD, iE, bU, iF, iG, aC, iH int32
	var iI, dW, dX, bV, iJ, iK, dY, iL, dZ, bW, d0, iM, iN, bX, d1, bY int32
	var iO, iP, iQ, bZ, iR, iS, aD, iT, iU, d2, iV, J, b0, iW, iX, d3 int32
	var iY, d4, b1, d5, iZ, i0, b2, d6, i1, d7, i2, d8, b3, d9, b4, i3 int32
	var i4, i5, b5, i6, i7, aE, i8, i9, ea, ja, W, eb, aF, jb, ec, h int32
	var ed, jc, jd, je, jf, b6, ee, b7, ef, jg, b8, jh, ji, b9, jj, X int32
	var ca, eg, cb, eh, ei, cc, jk, jl, jm, aG, jn, jo, ej, jp, jq, K int32
	var ek, jr, js, jt, el, ju, jv, jw, aH, jx, jy, jz, jA, jB, em, en int32
	var jC, d, cd, jD, eo, ce, jE, jF, ep, eq, jG, er, jH, jI, jJ, jK int32
	var jL, cf, es, jM, et, jN, jO, aI, jP, jQ, jR, jS, eu, aJ, cg, jT int32
	var ev, jU, jV, jW, ew, jX, jY, jZ, j0, j1, j2, j3, j4, j5, ex, j6 int32
	var j7, j8, j9, ka, kb, kc, ey, kd, ke, kf, kg, kh, ki, kj, kk, kl int32
	var ez, km, aK, kn, Y, Z, eA, eB, ko, eC, eD, eE, L, N, O, kp int32
	var eF, kq, ch, kr, ks, kt, ku, aL, kv, kw, ci, cj, kx, ky, eG, kz int32
	var aa, kA, eH, kB, eI, o, eJ, eK, eL, P, ab, aM, kC, kD, kE, eM int32
	var aN, kF, aO, ck, ac, v, aP, kG, kH, cl, cm, kI, kJ, aQ, kK, aR int32
	var kL, aS, cn, Q, aT, kM, co, cp, eN, eO, cq, eP, eQ, aU, kN, kO int32
	var kP, kQ, kR, kS, kT, cr, eR, cs, kU, kV, kW, ct, kX, kY, aV, kZ int32
	var k0, eS, k1, k2, ad, k3, k4, k5, k6, k7, eT, k8, k9, eU, eV, eW int32
	var eX, eY, aW, la, aX, lb, l, aY, lc, eZ, ld, le, lf, lg, lh, e0 int32
	var li, e1, e2, e3, lj, lk, e4, ll, e5, e6, cu, cv, lm, p, ln, e7 int32
	var cw, e8, e9, fa, cx, lo, lp, fb, lq, lr, fc, ls, lt, lu, lv, fd int32
	var cy, lw, lx, ly, fe, aZ, lz, ae, ff, a0, cz, fg, fh, cA, lA, fi int32
	var fj, fk, fl, cB, cC, a1, lB, fm, fn, fo, fp, fq, u, lC, a2, lD int32
	var af, fr, cD, fs, a3, ft, cE, fu, cF, fv, fw, fx, fy, lE, fz, fA int32
	var fB, fC, fD, cG, cH, cI, fE, fF, lF, fG, fH, fI, fJ, fK, fL, lG int32
	var lH, a4, lI, lJ, cJ, a5, lK, fM, lL, fN, lM, lN, lO, ag, a6, lP int32
	var cK, lQ, lR, lS, lT, lU, lV, lW, lX, lY, fO, fP, lZ, f, l4, q int32
	var cL, fQ, l5, fR, r, fS, fT, fU, R, ah, a7, l6, l7, l8, fV, a8 int32
	var l9, a9, cM, ai, w, ba, ma, mb, cN, cO, mc, md, bb, me, bc, mf int32
	var bd, cP, S, be, mg, cQ, cR, fW, fX, cS, fY, fZ, bf, cT, n, bg int32
	var mh, f0, mi, mj, mk, ml, mm, mn, f1, mo, f2, f3, f4, mp, mq, f5 int32
	var mr, f6, f7, ms, cU, mt, cV, mu, mv, x, mw, cW, cX, mx, my, j int32
	var aj, mz, mA, f8, mB, mC, mD, mE, mF, mG, mH, f9, mI, ga, gb, gc int32
	var mJ, mK, gd, mL, ge, gf, cY, cZ, mM, s, mN, gg, c0, gh, gi, gj int32
	var c1, mO, mP, gk, mQ, mR, gl, mS, mT, mU, mV, gm, c2, mW, mX, mY int32
	var gn, mZ, y, z, A, m0, ak, gp, c3, c4, gq, bh, gr, c5, gs, c6 int32
	var gt, gu, gv, bi, m1, m2, gw, gx, gy, gz, gA, c7, c8, gB, c9, bj int32
	var m3, m4, gC, gD, gE, bk, gF, gG, al, k, da, m5, m6, m7, m8, gH int32
	var m9, na, nb, nc, nd, gI, ne, gJ, gK, gL, nf, ng, gM, nh, gN, gO int32
	var db, dc, ni, t, nj, gP, dd, gQ, gR, gS, de, nk, nl, gT, nm, nn int32
	var gU, no, np, nq, nr, gV, df, ns, nt, nu, gW, nv, gX, bl, nw, T int32
	var dg, nx, gY, gZ, am, g0, ny, nz, nA, g1, g2, g3, an, g4, nB, nC int32
	var nD, nE, nF, bm, nG, nH, nI, nJ, B, C, nK, nL, nM, nN, nO int32
	var dh, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, g5, n0, g6, n1 int64
	var di, g7, n2, n3, n4, n5, n6, g8, g9, n7, n8, ha, n9, oa, hb, hc int64
	var ob, oc, od int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jf, j3, kl, kE, kI, kJ, kM, lw, lJ, lN, lO, l8, mc, md, mg, mW
	_, _ = ns, nH
	ao = 0
	dh = 0
	hd = m.G0
	b = hd - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25395912
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dh
	dj = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dj
	he = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(he)
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hf
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25395872
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 120 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dj
	m.StepsLeft = c - 1
	hg = Fn2486(m, l1, b+108)
	a = m.M
	c = m.StepsLeft
	if hg == ao {
		goto ap
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hj == 0 {
		ci = l3
		cj = ao
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	if l3 != 0 {
		goto aq
	}
ar:
	at = l1 & -4
	switch l1 & 3 {
	case 0:
		goto as
	default:
	case 3:
		au = 8
		goto w
	}
	dH = 40
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(at)+32)))
	if hX&1 != 0 {
		au = dH
		goto w
	}
	bG = dH
at:
	*(*int64)(unsafe.Add(a, uint32(bG+at))) = -523986010112
	au = bG
w:
	F = b + 72
	hY = m.G0
	e = hY - 32
	m.G0 = e
	if l3 != 0 {
		goto au
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if h0 <= 1 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h2
	G = l0 + 1128
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if G == h3 {
		goto aw
	}
ax:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h5
	m.StepsLeft = c - 1
	h6 = Fn6741(m, l0, e+24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bI = l0 + 1104
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bI == h7 {
		goto ay
	}
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if G == h8 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	if h6 != 0 {
		goto aC
	}
	dL = 2
aD:
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(dL)
	ia = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+16))
	id = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
L:
	m.G0 = e + 32
aE:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if uint32(it) < 6 {
		goto aF
	}
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25395872
	kx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(kx))) = ky
	eG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eG != 4 {
		goto aG
	}
aH:
	if cj == 0 {
		goto M
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if 2 < uint32((kz-3)&255) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	aa = l1 & -4
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	switch l1&3 - 1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	default:
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ad = kT
o:
	k3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	eT = k7
aL:
	k8 = *(*int32)(unsafe.Add(a, uint32(eT)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	eU = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+824))
	if eV == 0 {
		goto N
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eU)+820))
	eX = -2
	eY = l1 * -480352335
	if uint32(eY) <= 1 {
		goto aM
	}
	aW = eY & eX
aN:
	la = m.G1
	aX = eW
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aX)))
	l = *(*int32)(unsafe.Add(a, uint32(lb)+12))
	if l == 0 {
		goto d
	}
	aY = l & -1048576
	lc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if lc != 0 {
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	ld = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eZ)+8))))
	if ld != 0 {
		goto aP
	}
	e0 = aY - -64
	li = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e0+int32(uint32(l)>>6)&16380-256)))))
	e1 = int32(uint32(l) >> 3)
	if int32(uint32(li)>>(uint(e1)%32))&1 != 0 {
		goto d
	}
	e2 = 1
	e3 = e1&131071 + e2
	lj = 0
	lk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e0+int32(uint32(e3)>>3)&32764-256)))))
	if int32(uint32(lk)>>(uint(e3)%32))&e2 == lj {
		goto d
	}
	e4 = 7
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ll<<2)+uint32(_consts[3])))
	if uint32(e4) <= uint32(e5) {
		goto aQ
	}
	e6 = e5
aR:
	cu = l | e6
	cv = 0
	lm = m.G0
	p = lm - 16
	m.G0 = p
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(cv)
	ln = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(ln+172)))
	if e7 != 0 {
		goto aS
	}
	fa = cv
aT:
	cx = cu & -1048576
	lo = *(*int32)(unsafe.Add(a, uint32(cx)))
	if lo == 0 {
		goto aU
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cu&-8-8)))
	fb = lp & -4
aV:
	lq = *(*int32)(unsafe.Add(a, uint32(fb)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+12))
	if lr != 1 {
		goto aW
	}
	fd = fa
aX:
	if fd == 0 {
		goto O
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cy == 0 {
		goto O
	}
	lw = 8
	lx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cy)+8))))
	ly = lx - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cy)+8)), uint32(ly))
O:
	m.G0 = p + 16
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	lz = *(*int32)(unsafe.Add(a, uint32(aZ)+220))
	if lz == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+216))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+208)))
	a0 = int32(uint32(aW) >> (uint(ff) % 32))
	cz = *(*int32)(unsafe.Add(a, uint32(ae+a0<<2)))
	if cz == 0 {
		goto a
	}
	fg = 32 - ff
	if ae != 0 {
		goto aY
	}
	fh = 0
aZ:
	cA = ae + fh<<2
	if aW == cz&-2 {
		goto a0
	}
a1:
	fi = -1
	fj = int32(int64(fi<<(uint(fg)%32)) ^ int64(fi))
	fk = fj & (a0 + 1)
	fl = *(*int32)(unsafe.Add(a, uint32(ae+fk<<2)))
	if fl == 0 {
		goto a
	}
	cB = 2
	cC = fl
	a1 = fk
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aW == cC&-2 {
		goto a3
	}
a4:
	fm = (cB + a1) & fj
	fn = *(*int32)(unsafe.Add(a, uint32(ae+fm<<2)))
	if fn != 0 {
		cB = cB + 1
		cC = fn
		a1 = fm
		goto a2
	}
a:
	fO = aX + 8
	if fO != eW+eV<<3 {
		aX = fO
		goto aO
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25395912
	nM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nN
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if 6 <= uint32(nO) {
		goto c
	}
	m.G0 = b + 192
	m.StepsLeft = c
	return ci
ap:
	if l3 == 0 {
		goto a5
	}
a6:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	dm = 0
	ci = dm
	cj = dm
	goto v
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bn = l0 + 1104
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bn == hh {
		goto a7
	}
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bp = l0 + 1128
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bp == hi {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto a6
a7:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bo + 3936
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dk
	*(*int32)(unsafe.Add(a, uint32(dk))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+3940)) = bn
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bq + 3816
	dl = *(*int32)(unsafe.Add(a, uint32(bq)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dl
	*(*int32)(unsafe.Add(a, uint32(dl))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq)+3820)) = bp
	goto ba
bb:
	m.StepsLeft = c - 1
	H = Fn6613(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ie
	if H == 0 {
		goto P
	}
	nR = int64(*(*uint32)(unsafe.Add(a, uint32(H+20))))
	if nR<<32 == -532575944704 {
		goto P
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch ig - 139 {
	case 0:
		goto bc
	default:
	case 3:
		goto bd
	case 7:
		goto be
	}
P:
	az = l1 & -4
	switch l1 & 3 {
	case 0:
		goto bf
	default:
	case 3:
		aA = 8
		goto x
	}
	dQ = 40
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(az)+32)))
	if ip&1 != 0 {
		aA = dQ
		goto x
	}
	bQ = dQ
bg:
	*(*int64)(unsafe.Add(a, uint32(az+bQ))) = -523986010112
	aA = bQ
x:
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(iq)
	nU = *(*int64)(unsafe.Add(a, uint32(az+aA)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nU
y:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+8))
	is = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	goto aE
aq:
	dn = 0
	D = *(*int32)(unsafe.Add(a, uint32(b+168)))
	do = D & 3
	switch do - 1 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		as = dn
		goto z
	default:
	}
	dq = D & -4
	hk = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+40)))
	if hl&4 == 0 {
		goto bj
	}
	dB = dq
bk:
	hM = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	U = hM
p:
	dG = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if dG&32768 != 0 {
		as = 1
		goto z
	}
	as = int32(uint32(dG&16384) >> 14)
z:
	if as != 0 {
		goto bb
	}
	goto ar
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+60))
	dE = bC & 3
	if 2 <= uint32(dE) {
		goto bl
	}
	bE = bC & -4
	hR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)))))
	if hR&1 != 0 {
		goto bm
	}
	ar = bE
bn:
	hT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	if hT&1 != 0 {
		goto bo
	}
	dF = ar
bp:
	hV = *(*int32)(unsafe.Add(a, uint32(dF+32)))
	U = hV
	goto p
R:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
T:
	hN = *(*int32)(unsafe.Add(a, uint32(dC)+24))
	U = hN
	goto p
g:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if bz == 0 {
		goto R
	}
	hH = *(*int32)(unsafe.Add(a, uint32(E)+52))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	hJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(hJ) <= uint32(dy) {
		goto R
	}
	dz = bz + 8
	if dz != 0 {
		goto bq
	}
	bA = 4
br:
	if bA != 0 {
		goto bs
	}
	dA = 4
bt:
	hK = *(*int32)(unsafe.Add(a, uint32(dy<<2+dA)))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK&-8)+4)))
	if hL != 14 {
		as = dn
		goto z
	}
	bB = D & -4
	switch do {
	case 0:
		dB = bB
		goto bk
	case 1:
		dD = bB
		goto Q
	default:
		dC = bB
		goto T
	}
U:
	bw = *(*int32)(unsafe.Add(a, uint32(br)+60))
	dw = bw & 3
	if 2 <= uint32(dw) {
		goto bu
	}
	by = bw & -4
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)))))
	if hC&1 != 0 {
		goto bv
	}
	aq = by
bw:
	hE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if hE&1 != 0 {
		goto bx
	}
	dx = aq
by:
	hG = *(*int32)(unsafe.Add(a, uint32(dx+32)))
	E = hG
	goto g
bz:
	bt = dp & -4
	hq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bt)))))
	if hq&1 != 0 {
		goto bA
	}
	ap = bt
bB:
	hs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if hs&1 != 0 {
		goto bC
	}
	dr = ap
bD:
	ds = *(*int32)(unsafe.Add(a, uint32(dr+32)))
	bu = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	if bu == 0 {
		goto S
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ds)+52))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(hv)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(hw) <= uint32(dt) {
		goto S
	}
	du = bu + 8
	if du != 0 {
		goto bE
	}
	bv = 4
bF:
	if bv != 0 {
		goto bG
	}
	dv = 4
bH:
	hx = *(*int32)(unsafe.Add(a, uint32(dt<<2+dv)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx&-8)+4)))
	if hy != 14 {
		dD = br
		goto Q
	}
	goto U
bj:
	hp = *(*int32)(unsafe.Add(a, uint32(D&-4)+8))
	E = hp
	goto g
bi:
	bs = D & -4
	hm = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+40)))
	if hn&4 != 0 {
		dC = bs
		goto T
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	E = ho
	goto g
bh:
	br = D & -4
	dp = *(*int32)(unsafe.Add(a, uint32(br)+60))
	if dp&2 == 0 {
		goto bz
	}
	goto U
bA:
	hr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bt)))))
	ap = hr & -8
	goto bB
bC:
	ht = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	dr = ht & -8
	goto bD
bE:
	bv = du
	goto bF
bG:
	dv = bv
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	if dw == 3 {
		goto bI
	}
	bx = bw & -4
	hz = 0
	hA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	if hA&1 == hz {
		E = bx
		goto g
	}
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)))))
	E = hB & -8
	goto g
bv:
	hD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)))))
	aq = hD & -8
	goto bw
bx:
	hF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	dx = hF & -8
	goto by
bq:
	bA = dz
	goto br
bs:
	dA = bA
	goto bt
bJ:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	if dE == 3 {
		goto bJ
	}
	bD = bC & -4
	hO = 0
	hP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)))))
	if hP&1 == hO {
		U = bD
		goto p
	}
	hQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)))))
	U = hQ & -8
	goto p
bm:
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)))))
	ar = hS & -8
	goto bn
bo:
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)))))
	dF = hU & -8
	goto bp
as:
	bF = 16
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if hW&bF == 0 {
		bG = bF
		goto at
	}
	au = bF
	goto w
au:
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(hZ)
	nP = *(*int64)(unsafe.Add(a, uint32(au+at)))
	*(*int64)(unsafe.Add(a, uint32(F))) = nP
	goto L
av:
	h1 = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(h1)
	goto L
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bH + 3816
	dI = *(*int32)(unsafe.Add(a, uint32(bH)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dI
	*(*int32)(unsafe.Add(a, uint32(dI))) = G
	*(*int32)(unsafe.Add(a, uint32(bH)+3820)) = G
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bJ + 3936
	dJ = *(*int32)(unsafe.Add(a, uint32(bJ)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+3940)) = bI
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bK + 3816
	dK = *(*int32)(unsafe.Add(a, uint32(bK)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dK
	*(*int32)(unsafe.Add(a, uint32(dK))) = G
	*(*int32)(unsafe.Add(a, uint32(bK)+3820)) = G
	goto aB
aC:
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h9
	nQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(F))) = nQ
	dL = 1
	goto aD
be:
	dO = *(*int32)(unsafe.Add(a, uint32(b+168)))
	ax = dO & -4
	switch dO & 3 {
	case 0:
		goto bK
	default:
	case 3:
		ay = 8
		goto A
	}
	dP = 40
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+32)))
	if im&1 != 0 {
		ay = dP
		goto A
	}
	bO = dP
bL:
	*(*int64)(unsafe.Add(a, uint32(ax+bO))) = -523986010112
	ay = bO
A:
	in = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(in)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	nT = *(*int64)(unsafe.Add(a, uint32(ax+ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nT
	goto y
bd:
	dM = *(*int32)(unsafe.Add(a, uint32(b+168)))
	av = dM & -4
	switch dM & 3 {
	case 0:
		goto bM
	default:
	case 3:
		aw = 8
		goto B
	}
	dN = 40
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(av)+32)))
	if ij&1 != 0 {
		aw = dN
		goto B
	}
	bM = dN
bN:
	*(*int64)(unsafe.Add(a, uint32(av+bM))) = -523986010112
	aw = bM
B:
	ik = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ik)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	nS = *(*int64)(unsafe.Add(a, uint32(av+aw)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nS
	goto y
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	ih = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ih)
	goto y
bM:
	bL = 16
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ii&bL == 0 {
		bM = bL
		goto bN
	}
	aw = bL
	goto B
bK:
	bN = 16
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if il&bN == 0 {
		bO = bN
		goto bL
	}
	ay = bN
	goto A
bf:
	bP = 16
	io = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if io&bP == 0 {
		bQ = bP
		goto bg
	}
	aA = bP
	goto x
C:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kw
	ci = aL
	cj = aL
	goto v
e:
	m.StepsLeft = c - 1
	kp = Fn2481(m, l0, l1, O, L, N)
	a = m.M
	c = m.StepsLeft
	if kp != 0 {
		goto bO
	}
	eF = 1
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if kq != eF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ch = eF
V:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(kr))) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(kt))) = ku
	aL = ch
	goto C
bQ:
	if ez&254 != 4 {
		goto c
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oa
	L = Z
	N = Y
	O = aK
	goto e
bR:
	n9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n9 | -498216206336
	L = Z
	N = Y
	O = aK
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	L = eC
	N = eD
	O = 1
	goto e
bS:
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eC = Z
	eD = Y
	ha = n8
	eE = ko
	goto W
bT:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n7
	L = Z
	N = Y
	O = aK
	goto e
X:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	L = eA
	N = eB
	O = 2
	goto e
Y:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	km = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kn
	Y = b + 16
	Z = b + 80
	switch ez {
	case 0:
		goto bT
	case 1:
		goto bS
	case 2:
		eA = Z
		eB = Y
		goto X
	case 3:
		goto bR
	default:
		goto bQ
	}
Z:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(kh))) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(i)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	m.StepsLeft = c - 1
	kl = m.T0[kk].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	aL = aB
	goto C
aF:
	V = b + 136
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bR)
	switch bR {
	case 0:
		goto bU
	case 1:
		goto bV
	case 2:
		goto q
	case 3:
		goto bW
	default:
	}
	if bR&254 != 4 {
		goto c
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(V))) = nZ
q:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	g = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	iw = *(*int32)(unsafe.Add(a, uint32(dR)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+32))
	m.StepsLeft = c - 1
	i = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, dR, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if i == aB {
		aL = aB
		goto C
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= uint32(iy-3) {
		goto bX
	}
bY:
	jd = *(*int32)(unsafe.Add(a, uint32(i)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	m.StepsLeft = c - 1
	jf = m.T0[je].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	goto Y
bW:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = iu
	goto q
bV:
	nW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(V))) = nX
	goto q
bU:
	nV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nV
	goto q
bZ:
	b6 = l0 + 152
	ee = b + 176
	b7 = 0
	ef = ao
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b8 = jg + b7
	jh = *(*int32)(unsafe.Add(a, uint32(b8)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh+24)))
	g5 = *(*int64)(unsafe.Add(a, uint32(ji+72)))
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	jj = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jj
	X = base.I32_wrap_i64(g5)
	if g5&-4294967296 != -523986010112 {
		goto b1
	}
	ca = b9
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	eg = *(*int32)(unsafe.Add(a, uint32(b8)))
	n0 = int64(*(*uint32)(unsafe.Add(a, uint32(eg+20))))
	if n0<<32 == -523986010112 {
		goto h
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(eg+48)))
	if g6&-4294967296 == -523986010112 {
		goto h
	}
	cb = base.I32_wrap_i64(g6)
	if cb == 0 {
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	ei = 0
	if base.B2i32(eh == ei)|base.B2i32(ca == eh) == ei {
		goto b3
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	jk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	aG = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(aG)+792))
	*(*int32)(unsafe.Add(a, uint32(aG)+792)) = jn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aG
	jo = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = jo
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = -523986010112
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jq
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	if K == ej {
		goto D
	}
	n1 = int64(*(*uint32)(unsafe.Add(a, uint32(K+20))))
	if n1<<32 == -532575944704 {
		goto aa
	}
	ek = K + 48
	di = *(*int64)(unsafe.Add(a, uint32(ek)))
	g7 = di & -4294967296
	if base.B2i32(g7 == -523986010112)|base.B2i32(g7 != -541165879296)|base.B2i32(di&4294967295 == 2147483647) != 0 {
		goto aa
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(di)
	*(*int64)(unsafe.Add(a, uint32(ek))) = -539018395649
	jr = *(*int32)(unsafe.Add(a, uint32(K)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	if jt != 25455592 {
		goto D
	}
	el = K + 56
	n2 = *(*int64)(unsafe.Add(a, uint32(el)))
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(n2)
	*(*int64)(unsafe.Add(a, uint32(el))) = -541165879294
D:
	ju = *(*int32)(unsafe.Add(a, uint32(cb)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+28))
	m.StepsLeft = c - 1
	jw = m.T0[jv].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, cb, l0, b8, V, b+188, ee)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto ab
	}
	n3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	*(*int64)(unsafe.Add(a, uint32(aH+48))) = n3 | -541165879296
	jx = *(*int32)(unsafe.Add(a, uint32(aH)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	if jz != 25455592 {
		goto ab
	}
	n4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(aH+56))) = n4 | -541165879296
ab:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	em = *(*int32)(unsafe.Add(a, uint32(b)+188))
	en = b + 68
	jC = m.G0
	d = jC - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = em
	cd = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cd
	n5 = *(*int64)(unsafe.Add(a, uint32(ee)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n5
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eo = d + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eo
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = jD
	ce = d + 32
	if jw != 0 {
		goto b4
	}
	ep = eo
b5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	eq = d + 16
	m.StepsLeft = c - 1
	jG = Fn2500(m, X, l0, eq)
	a = m.M
	c = m.StepsLeft
	if jG == 0 {
		goto E
	}
	er = d + 44
	m.StepsLeft = c - 1
	jH = Fn2478(m, l0, eq, er, ce)
	a = m.M
	c = m.StepsLeft
	if jH == 0 {
		goto E
	}
	m.StepsLeft = c - 1
	jI = Fn2499(m, X, l0, l1, l2, er, ce)
	a = m.M
	c = m.StepsLeft
	if jI == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cf = jL
b6:
	es = 1
	if cf == 0 {
		aI = es
		goto F
	}
	jM = *(*int32)(unsafe.Add(a, uint32(en)))
	if jM != 0 {
		goto b7
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = n6
	*(*int32)(unsafe.Add(a, uint32(en))) = cf
	aI = es
F:
	jP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jQ
	m.G0 = d + 48
	jR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jS
	if aI != 0 {
		aJ = 1
		goto ac
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(eu < 2)|base.B2i32(eu == 3) != 0 {
		aJ = 0
		goto ac
	}
	m.StepsLeft = c - 1
	Fn2480(m, l0)
	a = m.M
	c = m.StepsLeft
	aJ = 1
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cc
	if cc != 0 {
		goto b8
	}
	ev = 0
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ev
	if cg != 0 {
		goto ca
	}
	m.StepsLeft = c - 1
	Fn1990(m, b+40)
	a = m.M
	c = m.StepsLeft
	if aJ == 0 {
		goto Z
	}
h:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW
	ew = ef + 1
	jX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(ew) < uint32(jX) {
		b7 = b7 + 4
		ef = ew
		goto b0
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(jY))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j1 = *(*int32)(unsafe.Add(a, uint32(i)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	m.StepsLeft = c - 1
	j3 = m.T0[j2].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	switch j0 {
	case 0:
		goto Y
	case 1:
		goto cb
	case 2:
		goto cc
	case 3:
		goto cd
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8597807
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	dS = 0
	I = *(*int32)(unsafe.Add(a, uint32(b+164)))
	dT = I & 3
	switch dT - 1 {
	case 0:
		goto ce
	case 1:
		goto cf
	case 2:
		aF = dS
		goto G
	default:
	}
	dV = I & -4
	iz = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+40)))
	if iA&4 == 0 {
		goto cg
	}
	d6 = dV
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	W = i1
r:
	eb = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if eb&32768 != 0 {
		aF = 1
		goto G
	}
	aF = int32(uint32(eb&16384) >> 14)
G:
	if aF != 0 {
		goto ci
	}
	ec = 0
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	jc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jc != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	goto bY
ad:
	b3 = *(*int32)(unsafe.Add(a, uint32(d8)+60))
	d9 = b3 & 3
	if 2 <= uint32(d9) {
		goto ck
	}
	b5 = b3 & -4
	i6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)))))
	if i6&1 != 0 {
		goto cl
	}
	aE = b5
cm:
	i8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	if i8&1 != 0 {
		goto cn
	}
	ea = aE
co:
	ja = *(*int32)(unsafe.Add(a, uint32(ea+32)))
	W = ja
	goto r
ae:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	i2 = *(*int32)(unsafe.Add(a, uint32(d7)+24))
	W = i2
	goto r
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if b0 == 0 {
		goto ae
	}
	iW = *(*int32)(unsafe.Add(a, uint32(J)+52))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(iX)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(iY) <= uint32(d3) {
		goto ae
	}
	d4 = b0 + 8
	if d4 != 0 {
		goto cp
	}
	b1 = 4
cq:
	if b1 != 0 {
		goto cr
	}
	d5 = 4
cs:
	iZ = *(*int32)(unsafe.Add(a, uint32(d3<<2+d5)))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ&-8)+4)))
	if i0 != 14 {
		aF = dS
		goto G
	}
	b2 = I & -4
	switch dT {
	case 0:
		d6 = b2
		goto ch
	case 1:
		d8 = b2
		goto ad
	default:
		d7 = b2
		goto ag
	}
ah:
	bX = *(*int32)(unsafe.Add(a, uint32(bS)+60))
	d1 = bX & 3
	if 2 <= uint32(d1) {
		goto ct
	}
	bZ = bX & -4
	iR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ)))))
	if iR&1 != 0 {
		goto cu
	}
	aD = bZ
cv:
	iT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	if iT&1 != 0 {
		goto cw
	}
	d2 = aD
cx:
	iV = *(*int32)(unsafe.Add(a, uint32(d2+32)))
	J = iV
	goto i
cy:
	bU = dU & -4
	iF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU)))))
	if iF&1 != 0 {
		goto cz
	}
	aC = bU
cA:
	iH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	if iH&1 != 0 {
		goto cB
	}
	dW = aC
cC:
	dX = *(*int32)(unsafe.Add(a, uint32(dW+32)))
	bV = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	if bV == 0 {
		goto af
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(dX)+52))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(iK)+20))
	iL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(iL) <= uint32(dY) {
		goto af
	}
	dZ = bV + 8
	if dZ != 0 {
		goto cD
	}
	bW = 4
cE:
	if bW != 0 {
		goto cF
	}
	d0 = 4
cG:
	iM = *(*int32)(unsafe.Add(a, uint32(dY<<2+d0)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM&-8)+4)))
	if iN != 14 {
		d8 = bS
		goto ad
	}
	goto ah
cg:
	iE = *(*int32)(unsafe.Add(a, uint32(I&-4)+8))
	J = iE
	goto i
cf:
	bT = I & -4
	iB = *(*int32)(unsafe.Add(a, uint32(bT)+24))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+40)))
	if iC&4 != 0 {
		d7 = bT
		goto ag
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bT)+24))
	J = iD
	goto i
ce:
	bS = I & -4
	dU = *(*int32)(unsafe.Add(a, uint32(bS)+60))
	if dU&2 == 0 {
		goto cy
	}
	goto ah
cz:
	iG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU)))))
	aC = iG & -8
	goto cA
cB:
	iI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	dW = iI & -8
	goto cC
cD:
	bW = dZ
	goto cE
cF:
	d0 = bW
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	if d1 == 3 {
		goto cH
	}
	bY = bX & -4
	iO = 0
	iP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)))))
	if iP&1 == iO {
		J = bY
		goto i
	}
	iQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bY)))))
	J = iQ & -8
	goto i
cu:
	iS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ)))))
	aD = iS & -8
	goto cv
cw:
	iU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	d2 = iU & -8
	goto cx
cp:
	b1 = d4
	goto cq
cr:
	d5 = b1
	goto cs
cI:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	if d9 == 3 {
		goto cI
	}
	b4 = b3 & -4
	i3 = 0
	i4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	if i4&1 == i3 {
		W = b4
		goto r
	}
	i5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	W = i5 & -8
	goto r
cl:
	i7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)))))
	aE = i7 & -8
	goto cm
cn:
	i9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	ea = i9 & -8
	goto co
ci:
	m.StepsLeft = c - 1
	jb = Fn6613(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	ec = jb
	goto cj
b1:
	ca = X
	goto b2
b3:
	m.StepsLeft = c - 1
	Fn1990(m, b+40)
	a = m.M
	c = m.StepsLeft
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto D
E:
	jN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jO
	aI = 0
	goto F
b4:
	m.StepsLeft = c - 1
	jE = Fn2499(m, X, l0, l1, l2, d+44, ce)
	a = m.M
	c = m.StepsLeft
	if jE != 0 {
		cf = em
		goto b6
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cd)))
	ep = jF
	goto b5
b7:
	et = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 489, et)
	a = m.M
	c = m.StepsLeft
	aI = et
	goto F
b8:
	jT = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ev = jT
	goto b9
ca:
	jU = *(*int32)(unsafe.Add(a, uint32(cg)+792))
	*(*int32)(unsafe.Add(a, uint32(cg)+792)) = jU - 1
	m.StepsLeft = c - 1
	Fn1990(m, b+40)
	a = m.M
	c = m.StepsLeft
	if aJ != 0 {
		goto h
	}
	goto Z
cd:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if 6 <= uint32(kc) {
		goto c
	}
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(ey)
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	kd = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ey
	ke = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g9
	L = b + 80
	N = b + 16
	O = 3
	goto e
cc:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if 6 <= uint32(j8) {
		goto c
	}
	j9 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(j9)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	ka = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	kb = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kb
	eA = b + 80
	eB = b + 16
	goto X
cb:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if 6 <= uint32(j4) {
		goto c
	}
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(j5)
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ex
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	j6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	j7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j7
	eC = b + 80
	eD = b + 16
	ha = g8
	eE = ex
	goto W
bO:
	ch = 1
	goto V
bP:
	ch = 0
	goto V
aG:
	m.StepsLeft = c - 1
	Fn1062(m, eG)
	a = m.M
	c = m.StepsLeft
	goto aH
M:
	fP = 3
	if l1&fP == fP {
		goto cJ
	}
cK:
	m.StepsLeft = c - 1
	Fn2485(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	goto N
aJ:
	k2 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	ad = k2
	goto o
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	eR = cr & 3
	if 2 <= uint32(eR) {
		goto cL
	}
	ct = cr & -4
	kX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)))))
	if kX&1 != 0 {
		goto cM
	}
	aV = ct
cN:
	kZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	if kZ&1 != 0 {
		goto cO
	}
	eS = aV
cP:
	k1 = *(*int32)(unsafe.Add(a, uint32(eS+32)))
	ad = k1
	goto o
aK:
	eH = 0
	kB = m.G0
	eI = 32
	o = kB - eI
	m.G0 = o
	eJ = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eH
	eK = aa + eI
	m.StepsLeft = c - 1
	eL = Fn7352(m, eJ, o+8)
	a = m.M
	c = m.StepsLeft
	if eL == eH {
		aU = eK
		goto H
	}
	P = eJ
	ab = eL
	aM = eK
cQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC)+24)))
	if uint32((kD-1)&255) < 2 {
		aU = aM
		goto H
	}
	kE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ab)+280)), base.Ui32(int32(1))))
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)+276))))
	aN = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	if aN != 0 {
		goto cR
	}
cS:
	kI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ab)+280)), base.Ui32(int32(1))))
s:
	cq = *(*int32)(unsafe.Add(a, uint32(aM)))
	eP = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = c - 1
	eQ = Fn7352(m, eP, o+8)
	a = m.M
	c = m.StepsLeft
	if eQ != 0 {
		P = eP
		ab = eQ
		aM = cq
		goto cQ
	}
	aU = cq
H:
	kN = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	m.StepsLeft = c - 1
	kO = Fn7170(m, kN)
	a = m.M
	c = m.StepsLeft
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	m.G0 = o + 32
	eT = kS
	goto aL
cT:
	m.StepsLeft = c - 1
	Fn10874(m, Q, aQ)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	m.StepsLeft = c - 1
	Fn10874(m, ac, aN)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	kJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ab)+280)), base.Ui32(int32(1))))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+132))
	if aQ == 0 {
		goto s
	}
	kK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aR = P - kK
	kL = *(*int32)(unsafe.Add(a, uint32(v)+128))
	aS = 0
	cn = aQ
cW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = int32(uint32(cn-aS)>>1) + aS
	if uint32(aQ) <= uint32(Q) {
		goto cT
	}
	aT = *(*int32)(unsafe.Add(a, uint32(kL+Q<<2)))
	if aT != aR {
		goto cX
	}
	eN = 12
	m.StepsLeft = c - 1
	Fn7090(m, o+eN, v+104, Q, v+84)
	a = m.M
	c = m.StepsLeft
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if uint32(eN) < uint32(eO) {
		goto s
	}
	if int32(1)<<(uint(eO)%32)&4246 != 0 {
		aU = aM
		goto H
	}
	goto s
cR:
	kF = *(*int32)(unsafe.Add(a, uint32(eM)))
	aO = 0
	ck = aN
cY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(uint32(ck-aO)>>1) + aO
	if uint32(aN) <= uint32(ac) {
		goto cU
	}
	v = *(*int32)(unsafe.Add(a, uint32(kF+ac<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	kG = base.B2i32(uint32(P) < uint32(aP))
	if kG == 0 {
		goto cZ
	}
c0:
	if uint32(P) < uint32(aP) {
		goto c1
	}
	cl = ck
c2:
	if uint32(P) < uint32(aP) {
		goto c3
	}
	cm = ac + 1
c4:
	if cl != cm {
		aO = cm
		ck = cl
		goto cY
	}
	goto cS
cZ:
	kH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if uint32(P) < uint32(aP+kH) {
		goto cV
	}
	goto c0
c1:
	cl = ac
	goto c2
c3:
	cm = aO
	goto c4
cX:
	kM = base.B2i32(uint32(aR) < uint32(aT))
	if uint32(aR) < uint32(aT) {
		goto c5
	}
	co = cn
c6:
	if uint32(aR) < uint32(aT) {
		goto c7
	}
	cp = Q + 1
c8:
	if co != cp {
		aS = cp
		cn = co
		goto cW
	}
	goto s
c5:
	co = Q
	goto c6
c7:
	cp = aS
	goto c8
c9:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	if eR == 3 {
		goto c9
	}
	cs = cr & -4
	kU = 0
	kV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs)))))
	if kV&1 == kU {
		ad = cs
		goto o
	}
	kW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs)))))
	ad = kW & -8
	goto o
cM:
	kY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)))))
	aV = kY & -8
	goto cN
cO:
	k0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	eS = k0 & -8
	goto cP
aM:
	aW = eX
	goto aN
aP:
	le = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(le)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto d
	}
	lf = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, lf, l, lh)
	a = m.M
	c = m.StepsLeft
	goto d
aQ:
	e6 = e4
	goto aR
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(e7)+76))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cw
	if cw != 0 {
		goto da
	}
db:
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(e9)
	fa = e9
	goto aT
da:
	e8 = 0
	m.StepsLeft = c - 1
	Fn1154(m, cw, 8495374, e8, p+8, 31, e8)
	a = m.M
	c = m.StepsLeft
	goto db
dc:
	fe = 0
	m.StepsLeft = c - 1
	Fn10874(m, fe, fe)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	fb = cx + 32
	goto aV
aW:
	fc = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(fc)+3444))
	if ls == 0 {
		goto dc
	}
	lt = *(*int32)(unsafe.Add(a, uint32(fc)+3440))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	m.StepsLeft = c - 1
	Fn3524(m, lu, cu)
	a = m.M
	c = m.StepsLeft
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	fd = lv
	goto aX
aY:
	fh = int32(1) << (uint(fg) % 32)
	goto aZ
ai:
	if uint32(fo) < 2 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cA+fp<<3)+4))
	u = aZ + 200
	lC = m.G0
	a2 = lC - 16
	m.G0 = a2
	lD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if lD == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fr = -2
	cD = *(*int32)(unsafe.Add(a, uint32(b+96)))
	fs = cD * -480352335
	if uint32(fs) <= 1 {
		goto dd
	}
	a3 = fs & fr
de:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	cE = int32(uint32(a3) >> (uint(ft) % 32))
	fu = af + cE<<2
	cF = *(*int32)(unsafe.Add(a, uint32(fu)))
	if cF == 0 {
		goto b
	}
	fv = 32 - ft
	if af != 0 {
		goto df
	}
	fw = 0
dg:
	fx = af + fw<<2
	if a3 == cF&-2 {
		goto dh
	}
di:
	fz = -1
	fA = int32(int64(fz<<(uint(fv)%32)) ^ int64(fz))
	fB = fA & (cE + 1)
	fC = af + fB<<2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	if fD == 0 {
		goto b
	}
	cG = 2
	cH = fB
	cI = fD
	fE = fC
dj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a3 == cI&-2 {
		goto dk
	}
dl:
	fG = (cG + cH) & fA
	fH = af + fG<<2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fI != 0 {
		cG = cG + 1
		cH = fG
		cI = fI
		fE = fH
		goto dj
	}
b:
	m.G0 = a2 + 16
	cJ = fq + 16
	hb = *(*int64)(unsafe.Add(a, uint32(cJ)))
	if hb&-4294967296 == -523986010112 {
		goto a
	}
	a5 = base.I32_wrap_i64(hb)
	if a5 == 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(a5)+108))
	if lK != 0 {
		goto dm
	}
dn:
	fM = fq & -1048576
	lL = *(*int32)(unsafe.Add(a, uint32(fM)))
	if lL == 0 {
		goto do
	}
dp:
	m.StepsLeft = c - 1
	Fn1062(m, a5)
	a = m.M
	c = m.StepsLeft
	hc = *(*int64)(unsafe.Add(a, uint32(cJ)))
	if uint64(hc) < 18446743571198377984 {
		goto j
	}
	ag = base.I32_wrap_i64(hc)
	a6 = ag & -1048576
	lP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if lP != 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	lQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)+8))))
	if lQ == 0 {
		goto j
	}
	lR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(ag)>>6)&16380-192)))))
	if int32(uint32(lR)>>(uint(int32(uint32(ag)>>3))%32))&1 != 0 {
		goto j
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+16)))
	if lS == 1 {
		goto dq
	}
dr:
	lW = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(ag&-4096)+4)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, lW, ag, lY)
	a = m.M
	c = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(cJ))) = -523986010112
	goto a
a0:
	lA = *(*int32)(unsafe.Add(a, uint32(cA+a0<<3)))
	if lA == l1 {
		fo = cz
		fp = a0
		goto ai
	}
	goto a1
a3:
	lB = *(*int32)(unsafe.Add(a, uint32(cA+a1<<3)))
	if lB == l1 {
		fo = cC
		fp = a1
		goto ai
	}
	goto a4
dd:
	a3 = fr
	goto de
df:
	fw = int32(1) << (uint(fv) % 32)
	goto dg
aj:
	if uint32(fJ) < 2 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = base.I64_extend_i32_u(fL) | base.I64_extend_i32_u(fK)<<32
	m.StepsLeft = c - 1
	Fn2526(m, u, a2+8)
	a = m.M
	c = m.StepsLeft
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	lH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if lH != 0 {
		goto ds
	}
	a4 = 0
dt:
	if uint32(a4) < 5 {
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(int32(uint32(a4)>>2)) < uint32(lI) {
		goto b
	}
	m.StepsLeft = c - 1
	lJ = Fn2466(m, u, int32(uint32(a4)>>1), 0)
	a = m.M
	c = m.StepsLeft
	goto b
dh:
	fy = fx + cE<<3
	lE = *(*int32)(unsafe.Add(a, uint32(fy)))
	if lE == cD {
		fJ = cF
		fK = fu
		fL = fy
		goto aj
	}
	goto di
dk:
	fF = fx + cH<<3
	lF = *(*int32)(unsafe.Add(a, uint32(fF)))
	if lF == cD {
		fJ = cI
		fK = fE
		fL = fF
		goto aj
	}
	goto dl
ds:
	a4 = int32(1) << (uint(32-lG) % 32)
	goto dt
dm:
	*(*int32)(unsafe.Add(a, uint32(a5)+108)) = 0
	goto dn
do:
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+32))
	lM = *(*int32)(unsafe.Add(a, uint32(kA)+856))
	if lM == 5 {
		goto du
	}
dv:
	lO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fN)+48)), base.Ui32(int32(120))))
	goto dp
du:
	lN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fN)+56)), base.Ui32(int32(120))))
	goto dv
dq:
	lT = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+68))
	lV = *(*int32)(unsafe.Add(a, uint32(la+172)))
	if lU != lV {
		goto j
	}
	goto dr
cJ:
	lZ = m.G0
	f = lZ - 32
	m.G0 = f
	l4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	q = *(*int32)(unsafe.Add(a, uint32(l4)+656))
	if q != 0 {
		goto dw
	}
dx:
	m.G0 = f + 32
	goto cK
dw:
	cL = l1 & -4
	fQ = 0
	l5 = m.G0
	fR = 32
	r = l5 - fR
	m.G0 = r
	fS = *(*int32)(unsafe.Add(a, uint32(cL)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fQ
	fT = cL + fR
	m.StepsLeft = c - 1
	fU = Fn7352(m, fS, r+8)
	a = m.M
	c = m.StepsLeft
	if fU == fQ {
		bf = fT
		goto I
	}
	R = fS
	ah = fU
	a7 = fT
dy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+24)))
	if uint32((l7-1)&255) < 2 {
		bf = a7
		goto I
	}
	l8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ah)+280)), base.Ui32(int32(1))))
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+276))))
	a8 = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if a8 != 0 {
		goto dz
	}
dA:
	mc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah)+280)), base.Ui32(int32(1))))
t:
	cS = *(*int32)(unsafe.Add(a, uint32(a7)))
	fY = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	m.StepsLeft = c - 1
	fZ = Fn7352(m, fY, r+8)
	a = m.M
	c = m.StepsLeft
	if fZ != 0 {
		R = fY
		ah = fZ
		a7 = cS
		goto dy
	}
	bf = cS
I:
	cT = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.G0 = r + 32
	n = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	if n == 0 {
		goto k
	}
	bg = n & -1048576
	mh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if mh != 0 {
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	mi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f0)+8))))
	if mi != 0 {
		goto dB
	}
	f1 = bg - -64
	mo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f1+int32(uint32(n)>>6)&16380-256)))))
	f2 = int32(uint32(n) >> 3)
	if int32(uint32(mo)>>(uint(f2)%32))&1 != 0 {
		goto k
	}
	f3 = 1
	f4 = f2&131071 + f3
	mp = 0
	mq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f1+int32(uint32(f4)>>3)&32764-256)))))
	if int32(uint32(mq)>>(uint(f4)%32))&f3 == mp {
		goto k
	}
	f5 = 7
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(mr<<2)+uint32(_consts[3])))
	if uint32(f5) <= uint32(f6) {
		goto dC
	}
	f7 = f6
dD:
	m.StepsLeft = c - 1
	Fn3593(m, n|f7)
	a = m.M
	c = m.StepsLeft
k:
	ms = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	cU = ms
dE:
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cV = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + cV
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + cV
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cU
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	mv = m.G0
	x = mv - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = mu
	mw = *(*int32)(unsafe.Add(a, uint32(cU+32)))
	m.StepsLeft = c - 1
	Fn7205(m, x+4, mw, x+cV)
	a = m.M
	c = m.StepsLeft
	cW = 0
	cX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cX == cW {
		y = cW
		goto ak
	}
	mx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	if uint32(my) < 2 {
		y = cW
		goto ak
	}
	j = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if j == 0 {
		goto l
	}
	aj = j & -1048576
	mz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if mz == 0 {
		goto dF
	}
	mA = *(*int32)(unsafe.Add(a, uint32(j-8)))
	f8 = mA & -4
dG:
	mB = *(*int32)(unsafe.Add(a, uint32(f8)))
	mC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mB)+8))))
	if mC != 0 {
		goto dH
	}
	f9 = aj - -64
	mI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f9+int32(uint32(j)>>6)&16380-256)))))
	ga = int32(uint32(j) >> 3)
	if int32(uint32(mI)>>(uint(ga)%32))&1 != 0 {
		goto l
	}
	gb = 1
	gc = ga&131071 + gb
	mJ = 0
	mK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f9+int32(uint32(gc)>>3)&32764-256)))))
	if int32(uint32(mK)>>(uint(gc)%32))&gb == mJ {
		goto l
	}
	gd = 7
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	ge = *(*int32)(unsafe.Add(a, uint32(mL<<2)+uint32(_consts[3])))
	if uint32(gd) <= uint32(ge) {
		goto dI
	}
	gf = ge
dJ:
	cY = j | gf
	cZ = 0
	mM = m.G0
	s = mM - 16
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(cZ)
	mN = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(mN+172)))
	if gg != 0 {
		goto dK
	}
	gj = cZ
dL:
	c1 = cY & -1048576
	mO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if mO == 0 {
		goto dM
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cY&-8-8)))
	gk = mP & -4
dN:
	mQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+12))
	if mR != 1 {
		goto dO
	}
	gm = gj
dP:
	if gm == 0 {
		goto al
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if c2 == 0 {
		goto al
	}
	mW = 8
	mX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c2)+8))))
	mY = mX - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c2)+8)), uint32(mY))
al:
	m.G0 = s + 16
l:
	mZ = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	y = mZ
ak:
	m.G0 = x + 16
	z = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	if y == 0 {
		B = z
		C = A
		goto f
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if m0 == 0 {
		B = z
		C = A
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+104))
	gp = -2
	c3 = -1640531527
	c4 = 5
	gq = (base.I32_rotl(base.I32_rotl(base.I32_rotl(l1*c3, c4)*c3, c4)*c3, c4) ^ y) * -480352335
	if uint32(gq) <= 1 {
		goto dQ
	}
	bh = gq & gp
dR:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+96)))
	c5 = int32(uint32(bh) >> (uint(gr) % 32))
	gs = ak + c5<<2
	c6 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if c6 == 0 {
		B = z
		C = A
		goto f
	}
	gt = 32 - gr
	if ak != 0 {
		goto dS
	}
	gu = 0
dT:
	gv = ak + gu<<2
	if c6&-2 != bh {
		goto J
	}
	bi = gv + c5*24
	m1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if m1 != l1 {
		goto J
	}
	ob = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	if ob != 0 {
		goto J
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if m2 == y {
		bk = bi
		gF = c6
		gG = gs
		goto am
	}
J:
	gw = -1
	gx = int32(int64(gw<<(uint(gt)%32)) ^ int64(gw))
	gy = gx & (c5 + 1)
	gz = ak + gy<<2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	if gA == 0 {
		B = z
		C = A
		goto f
	}
	c7 = 2
	c8 = gA
	gB = gz
	c9 = gy
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if c8&-2 != bh {
		goto K
	}
	bj = gv + c9*24
	m3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if m3 != l1 {
		goto K
	}
	oc = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	if oc != 0 {
		goto K
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if m4 == y {
		bk = bj
		gF = c8
		gG = gB
		goto am
	}
K:
	gC = (c7 + c9) & gx
	gD = ak + gC<<2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if gE != 0 {
		c7 = c7 + 1
		c8 = gE
		gB = gD
		c9 = gC
		goto dU
	}
	B = z
	C = A
f:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	nK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nL
	goto dx
dV:
	m.StepsLeft = c - 1
	Fn10874(m, S, bb)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	m.StepsLeft = c - 1
	Fn10874(m, ai, a8)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	md = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah)+280)), base.Ui32(int32(1))))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+132))
	if bb == 0 {
		goto t
	}
	me = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bc = R - me
	mf = *(*int32)(unsafe.Add(a, uint32(w)+128))
	bd = 0
	cP = bb
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = int32(uint32(cP-bd)>>1) + bd
	if uint32(bb) <= uint32(S) {
		goto dV
	}
	be = *(*int32)(unsafe.Add(a, uint32(mf+S<<2)))
	if be != bc {
		goto dZ
	}
	fW = 12
	m.StepsLeft = c - 1
	Fn7090(m, r+fW, w+104, S, w+84)
	a = m.M
	c = m.StepsLeft
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if uint32(fW) < uint32(fX) {
		goto t
	}
	if int32(1)<<(uint(fX)%32)&4246 != 0 {
		bf = a7
		goto I
	}
	goto t
dz:
	l9 = *(*int32)(unsafe.Add(a, uint32(fV)))
	a9 = 0
	cM = a8
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = int32(uint32(cM-a9)>>1) + a9
	if uint32(a8) <= uint32(ai) {
		goto dW
	}
	w = *(*int32)(unsafe.Add(a, uint32(l9+ai<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ma = base.B2i32(uint32(R) < uint32(ba))
	if ma == 0 {
		goto d1
	}
d2:
	if uint32(R) < uint32(ba) {
		goto d3
	}
	cN = cM
d4:
	if uint32(R) < uint32(ba) {
		goto d5
	}
	cO = ai + 1
d6:
	if cN != cO {
		a9 = cO
		cM = cN
		goto d0
	}
	goto dA
d1:
	mb = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if uint32(R) < uint32(ba+mb) {
		goto dX
	}
	goto d2
d3:
	cN = ai
	goto d4
d5:
	cO = a9
	goto d6
dZ:
	mg = base.B2i32(uint32(bc) < uint32(be))
	if uint32(bc) < uint32(be) {
		goto d7
	}
	cQ = cP
d8:
	if uint32(bc) < uint32(be) {
		goto d9
	}
	cR = S + 1
ea:
	if cQ != cR {
		bd = cR
		cP = cQ
		goto dY
	}
	goto t
d7:
	cQ = S
	goto d8
d9:
	cR = bd
	goto ea
dB:
	mj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(mj)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto k
	}
	mk = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, mk, n, mm)
	a = m.M
	c = m.StepsLeft
	mn = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	cU = mn
	goto dE
dC:
	f7 = f5
	goto dD
dF:
	f8 = aj + 32
	goto dG
dH:
	mD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(mD)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto l
	}
	mE = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, mF, j, mH)
	a = m.M
	c = m.StepsLeft
	goto l
dI:
	gf = gd
	goto dJ
dK:
	c0 = *(*int32)(unsafe.Add(a, uint32(gg)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c0
	if c0 != 0 {
		goto eb
	}
ec:
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(gi)
	gj = gi
	goto dL
eb:
	gh = 0
	m.StepsLeft = c - 1
	Fn1154(m, c0, 8495374, gh, s+8, 31, gh)
	a = m.M
	c = m.StepsLeft
	goto ec
ed:
	gn = 0
	m.StepsLeft = c - 1
	Fn10874(m, gn, gn)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	gk = c1 + 32
	goto dN
dO:
	gl = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(gl)+3444))
	if mS == 0 {
		goto ed
	}
	mT = *(*int32)(unsafe.Add(a, uint32(gl)+3440))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	m.StepsLeft = c - 1
	Fn3524(m, mU, cY)
	a = m.M
	c = m.StepsLeft
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	gm = mV
	goto dP
dQ:
	bh = gp
	goto dR
dS:
	gu = int32(1) << (uint(gt) % 32)
	goto dT
am:
	if uint32(gF) < 2 {
		B = z
		C = A
		goto f
	}
	al = q + 88
	k = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if k == 0 {
		goto m
	}
	da = k & -1048576
	m5 = *(*int32)(unsafe.Add(a, uint32(da)))
	if m5 != 0 {
		goto m
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(da)+32))
	m7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(m6)+8))))
	if m7 != 0 {
		goto ee
	}
	gI = da - -64
	ne = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gI+int32(uint32(k)>>6)&16380-256)))))
	gJ = int32(uint32(k) >> 3)
	if int32(uint32(ne)>>(uint(gJ)%32))&1 != 0 {
		goto m
	}
	gK = 1
	gL = gJ&131071 + gK
	nf = 0
	ng = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gI+int32(uint32(gL)>>3)&32764-256)))))
	if int32(uint32(ng)>>(uint(gL)%32))&gK == nf {
		goto m
	}
	gM = 7
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	gN = *(*int32)(unsafe.Add(a, uint32(nh<<2)+uint32(_consts[3])))
	if uint32(gM) <= uint32(gN) {
		goto ef
	}
	gO = gN
eg:
	db = k | gO
	dc = 0
	ni = m.G0
	t = ni - 16
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(dc)
	nj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nj+172)))
	if gP != 0 {
		goto eh
	}
	gS = dc
ei:
	de = db & -1048576
	nk = *(*int32)(unsafe.Add(a, uint32(de)))
	if nk == 0 {
		goto ej
	}
	nl = *(*int32)(unsafe.Add(a, uint32(db&-8-8)))
	gT = nl & -4
ek:
	nm = *(*int32)(unsafe.Add(a, uint32(gT)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+12))
	if nn != 1 {
		goto el
	}
	gV = gS
em:
	if gV == 0 {
		goto an
	}
	df = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if df == 0 {
		goto an
	}
	ns = 8
	nt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(df)+8))))
	nu = nt - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(df)+8)), uint32(nu))
an:
	m.G0 = t + 16
m:
	nv = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	gX = 16
	od = *(*int64)(unsafe.Add(a, uint32(nv+gX)))
	*(*uint32)(unsafe.Add(a, uint32(f)+24)) = uint32(od)
	bl = f + 24
	m.StepsLeft = c - 1
	Fn6504(m, q+120, bl)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(bk) | base.I64_extend_i32_u(gG)<<32
	nw = m.G0
	T = nw - gX
	m.G0 = T
	dg = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if nx&1 != 0 {
		goto en
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(dg))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+16))
	if g3 == g1 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(g3&-1048576)))
	if an == 0 {
		goto n
	}
	g4 = g2 + 16
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = g4
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(an)+273)))
	if nB != 1 {
		goto n
	}
	nC = *(*int32)(unsafe.Add(a, uint32(an)+156))
	if g4 == nC {
		goto eo
	}
	m.StepsLeft = c - 1
	Fn1413(m, an+128, T+12)
	a = m.M
	c = m.StepsLeft
n:
	nD = *(*int32)(unsafe.Add(a, uint32(al)+20))
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = nD - 1
	m.G0 = T + 16
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+96)))
	nF = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if nF != 0 {
		goto ep
	}
	bm = 0
eq:
	if uint32(bm) < 5 {
		goto ao
	}
	nG = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if uint32(int32(uint32(bm)>>2)) < uint32(nG) {
		goto ao
	}
	m.StepsLeft = c - 1
	nH = Fn6506(m, al, int32(uint32(bm)>>1))
	a = m.M
	c = m.StepsLeft
ao:
	nI = *(*int32)(unsafe.Add(a, uint32(f)))
	nJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = nI
	C = nJ
	goto f
ee:
	m8 = 0
	gH = k & -1048576
	m9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gH|int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(m9)>>(uint(int32(uint32(k)>>3))%32))&1 == m8 {
		goto er
	}
es:
	goto m
er:
	na = *(*int32)(unsafe.Add(a, uint32(gH)+32))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+4))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, nb, k, nd)
	a = m.M
	c = m.StepsLeft
	goto es
ef:
	gO = gM
	goto eg
eh:
	dd = *(*int32)(unsafe.Add(a, uint32(gP)+76))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dd
	if dd != 0 {
		goto et
	}
eu:
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(gR)
	gS = gR
	goto ei
et:
	gQ = 0
	m.StepsLeft = c - 1
	Fn1154(m, dd, 8495374, gQ, t+8, 31, gQ)
	a = m.M
	c = m.StepsLeft
	goto eu
ev:
	gW = 0
	m.StepsLeft = c - 1
	Fn10874(m, gW, gW)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ej:
	gT = de + 32
	goto ek
el:
	gU = *(*int32)(unsafe.Add(a, uint32(de)+4))
	no = *(*int32)(unsafe.Add(a, uint32(gU)+3444))
	if no == 0 {
		goto ev
	}
	np = *(*int32)(unsafe.Add(a, uint32(gU)+3440))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	m.StepsLeft = c - 1
	Fn3524(m, nq, db)
	a = m.M
	c = m.StepsLeft
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	gV = nr
	goto em
en:
	*(*int32)(unsafe.Add(a, uint32(dg))) = 1
	gY = *(*int32)(unsafe.Add(a, uint32(bl)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+16))
	if gZ == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(gZ&-1048576)))
	if am == 0 {
		goto u
	}
	g0 = gY + 16
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = g0
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(am)+273)))
	if ny != 1 {
		goto u
	}
	nz = *(*int32)(unsafe.Add(a, uint32(am)+156))
	if g0 == nz {
		goto ew
	}
	m.StepsLeft = c - 1
	Fn1413(m, am+128, T+8)
	a = m.M
	c = m.StepsLeft
u:
	nA = *(*int32)(unsafe.Add(a, uint32(al)+24))
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = nA + 1
	goto n
ew:
	*(*int32)(unsafe.Add(a, uint32(am)+156)) = 0
	goto u
eo:
	*(*int32)(unsafe.Add(a, uint32(an)+156)) = 0
	goto n
ep:
	bm = int32(1) << (uint(32-nE) % 32)
	goto eq
}
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, gr, c, cS, au, e, cT, gs, cU, gt, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, cV, gF, cW, cX, P, bs, bt, cY, bu, gG, gH int32
	var gI, av, gJ, cZ, gK, bv, gL, gM, gN, d, gO, c0, E, g, c1, c2 int32
	var gP, c3, c4, gQ, gR, aw, c5, F, bw, gS, s, x, k, Q, gT, R int32
	var gU, S, gV, ax, gW, ay, c6, az, bx, c7, c8, aA, by, gX, bz, aB int32
	var bA, bB, G, c9, gY, gZ, g0, bC, da, db, dc, dd, de, g1, g2, df int32
	var dg, bD, g3, aC, g4, g5, aD, bE, bF, bG, g6, g7, bH, g8, g9, q int32
	var ha, hb, hc, hd, H, dh, di, dj, aE, aF, he, hf, aG, bI, dk, dl int32
	var hg, hh, hi, bJ, hj, T, dm, dn, hk, hl, do, dp, U, bK, hm, dq int32
	var hn, ho, hp, hq, hr, V, hs, ht, bL, dr, ds, I, bM, hu, t, y int32
	var l, W, hv, X, hw, Y, hx, aH, hy, aI, dt, aJ, bN, du, dv, aK int32
	var bO, hz, bP, aL, bQ, bR, J, dw, hA, hB, hC, bS, dx, dy, dz, dA int32
	var dB, hD, hE, dC, dD, bT, hF, aM, hG, hH, aN, bU, bV, bW, hI, hJ int32
	var bX, hK, hL, r, hM, hN, hO, dE, dF, hP, dG, dH, hQ, dI, hR, hS int32
	var bY, dJ, hT, dK, dL, dM, Z, hU, aO, dN, bZ, b0, dO, b1, dP, dQ int32
	var dR, dS, hV, hW, aP, aQ, hX, dT, dU, hY, dV, dW, dX, hZ, h0, aa int32
	var dY, b2, dZ, aR, ab, aS, h1, h2, d0, h3, h4, h5, h6, ac, b3, d1 int32
	var d2, z, d3, h7, d4, h8, h9, d5, ia, d6, b4, ib, ad, ic, id, ie int32
	var ig, K, d7, d8, d9, aT, aU, ih, ii, aV, b5, ea, eb, ij, ik, il int32
	var b6, im, ae, ec, ed, in, io, ee, ef, af, b7, ip, eg, iq, ir, is int32
	var it, iu, ag, iv, iw, ix, eh, iy, iz, iA, ei, b8, aW, b9, iB, ej int32
	var ek, iC, el, em, iD, en, iE, iF, eo, iG, iH, iI, iJ, iK, ep, iL int32
	var iM, aX, u, eq, er, es, L, iN, aY, iO, iP, et, eu, iQ, iR, iS int32
	var ev, iT, iU, aZ, iV, iW, a0, ca, cb, cc, iX, iY, cd, iZ, i0, n int32
	var ew, i1, i2, i3, ex, ey, i4, ez, ce, eA, eB, eC, eD, cf, eE, eF int32
	var eG, eH, i5, eI, eJ, i6, eK, i7, i8, eL, i9, eM, eN, eO, ja, jb int32
	var eP, eQ, jc, eR, eS, eT, eU, jd, eV, je, jf, jg, a1, jh, ji, a2 int32
	var jj, cg, eW, ah, eX, ch, jk, eY, jl, jm, eZ, jn, jo, jp, jq, e0 int32
	var v, e1, jr, e2, ci, js, jt, ju, e3, jv, jw, cj, jx, jy, e4, e5 int32
	var N, jz, jA, e6, e7, jB, f, e8, e9, fa, jC, a3, fb, jD, jE, jF int32
	var ck, jG, cl, jH, jI, jJ, jK, jL, a4, jM, jN, jO, jP, jQ, a5, jR int32
	var fc, a6, jS, ai, cm, fd, fe, jT, jU, a7, ff, cn, co, fg, jV, jW int32
	var jX, fh, jY, cp, jZ, j0, j1, j2, cq, w, fi, i, A, o, aj, j3 int32
	var ak, j4, al, j5, a8, j6, a9, fj, ba, cr, fk, fl, bb, cs, j7, ct int32
	var bc, cu, cv, fm, fn, B, C, p, am, j8, an, j9, ao, ka, bd, kb int32
	var be, fo, bf, cw, fp, fq, bg, cx, kc, cy, bh, cz, cA, fr, kd, fs int32
	var ft, ke, fu, fv, fw, kf, fx, fy, fz, kg, fA, kh, ki, fB, kj, kk int32
	var kl, km, kn, fC, fD, fE, ko, fF, fG, fH, kp, kq, cB, fI, kr, cC int32
	var ks, kt, ku, kv, kw, cD, fJ, kx, fK, ky, bi, fL, fM, cE, cF, fN int32
	var cG, cH, cI, kz, kA, kB, kC, bj, kD, cJ, kE, kF, cK, ap, fO, kG int32
	var fP, cL, kH, kI, kJ, fQ, kK, kL, cM, kM, kN, kO, kP, aq, kQ, fR int32
	var kR, kS, fS, kT, cN, fT, kU, O, kV, fU, kW, kX, kY, kZ, k0, cO int32
	var fV, fW, k1, fX, fY, k2, k3, fZ, ar, D, j, k4, k5, f0, as, f1 int32
	var k6, f2, k7, k8, cP, f3, f4, f5, f6, f7, k9, la, f8, f9, bk, ga int32
	var gb, gc, lb, lc, ld, cQ, gd, bl, bm, le, lf, ge, lg, cR, lh, li int32
	var lj, gf, lk, ll, lm, ln, gg, lo, lp, lq, lr, ls, gh, lt, gi, lu int32
	var gj, lv, lw, lx, at, ly, lz, gk, lA, lB, bn, lC, gl, h, lD, gm int32
	var bo, lE, lF, lG, gn, bp, lH, lI, lJ, lK, lL, bq int32
	var lM, lN, gp, lO, gq, lP, lQ, lR int64
	_, _, _, _ = gX, hz, j7, kc
	br = 0
	gr = m.G0
	c = gr - 160
	m.G0 = c
	cS = 6
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cT = l4 & 254
	if cT == cS {
		goto ah
	}
	if l4 == 5 {
		P = cS
		goto i
	}
j:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if gE&64 != 0 {
		goto ai
	}
	if l4 != 2 {
		goto aj
	}
	cV = 2
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	cW = 1
	if uint32(int32(uint32(gF)>>(uint(cW)%32))&3-cW) < uint32(cV) {
		goto ak
	}
	cX = 0
al:
	P = cX
i:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bt = int32(uint32(bs)>>1) & 3
	if bt == 2 {
		av = bs
		goto u
	}
	cY = bs&-7 | P
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(cY)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if bu == 0 {
		av = cY
		goto u
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+916)))
	gH = gG&249 | P
	*(*uint8)(unsafe.Add(a, uint32(bu)+916)) = uint8(gH)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	av = gI
u:
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = int32(uint32(gJ)>>11) & 8
	gK = cZ | av&247
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(gK)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if bv != 0 {
		goto am
	}
an:
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	if l4 == 2 {
		goto ao
	}
	c0 = 0
ap:
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = l0 + 948
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c1 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	gQ = Fn3351(m, g, c+159, c0)
	a = m.M
	b = m.StepsLeft
	if gQ == 0 {
		goto a
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	aw = gR
ar:
	if l4 == 2 {
		goto as
	}
	if aw&255 == 15 {
		goto v
	}
	dr = 269
at:
	ds = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, dr, ds, 1)
	a = m.M
	b = m.StepsLeft
	v = ds
c:
	e1 = av & 8
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	e2 = e1 | jr&-9
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(e2)
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if ci == 0 {
		goto au
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+916)))
	ju = jt&247 | e1
	*(*uint8)(unsafe.Add(a, uint32(ci)+916)) = uint8(ju)
	e3 = bt << 1
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	jw = e3 | jv&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(jw)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cj == 0 {
		goto w
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+916)))
	jy = jx&249 | e3
	*(*uint8)(unsafe.Add(a, uint32(cj)+916)) = uint8(jy)
w:
	e4 = 0
	if v == e4 {
		bq = e4
		goto d
	}
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(e5)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	if jz&8 != 0 {
		goto av
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(N)+92)))
	if jS == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N)+96)) = N + 60
ax:
	if l4 != 2 {
		goto e
	}
	ai = l0 + 624
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fd = ai + cm<<5
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fe != 0 {
		goto ay
	}
	cp = 0
	m.StepsLeft = b - 1
	jZ = Fn3351(m, g, c+159, cp)
	a = m.M
	b = m.StepsLeft
	if jZ == cp {
		h = cp
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	j1 = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cq = j2
	w = j1
	fi = j0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fi
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cq - 1) & 3
	i = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(i)+532))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(A) < uint32(o) {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn10874(m, A, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 160
	m.StepsLeft = b
	return bq
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if gs != 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(au)+20))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if gt&7 != 0 {
		goto x
	}
	gu = *(*int32)(unsafe.Add(a, uint32(au)+96))
	if cU != gu {
		goto x
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+460))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+32))
	if gx == 0 {
		goto j
	}
x:
	gy = *(*int32)(unsafe.Add(a, uint32(cU)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(au)+160))
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = gC
	lM = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = lM
	m.StepsLeft = b - 1
	gD = Fn3150(m, gB, gA, 536871016, 0, gz, gy, c+104)
	a = m.M
	b = m.StepsLeft
	if gD != 0 {
		goto j
	}
	bq = br
	goto d
ai:
	P = 2
	goto i
aj:
	P = 0
	goto i
ak:
	cX = cV
	goto al
am:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+916)))
	gM = gL&247 | cZ
	*(*uint8)(unsafe.Add(a, uint32(bv)+916)) = uint8(gM)
	goto an
ao:
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = int32(uint32(gO^-1)>>14) & 1
	goto ap
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8468885
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8457766
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+80, 1)
	a = m.M
	b = m.StepsLeft
	v = dL
	goto c
aC:
	e0 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 117, e0, 1)
	a = m.M
	b = m.StepsLeft
	v = e0
	goto c
a:
	v = 0
	goto c
aq:
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c1 - c2
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c3 = (gP + c2) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(c4)
	aw = c4
	goto ar
k:
	eW = c + 120
	ah = g - 948
	eX = *(*int32)(unsafe.Add(a, uint32(ah)+756))
	if eX != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	jm = Fn3351(m, g, eW, 1)
	a = m.M
	b = m.StepsLeft
	eZ = jm
aE:
	if eZ == 0 {
		goto a
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if jn != 16 {
		goto aF
	}
	if cf == 0 {
		goto aG
	}
aH:
	jq = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(jq)
	v = 1
	goto c
aI:
	ji = m.G0
	a2 = ji - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(a2))) = J
	m.StepsLeft = b - 1
	jj = Fn10873(m, 8584077, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = jj
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	jg = m.G0
	a1 = jg - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(a1))) = G
	m.StepsLeft = b - 1
	jh = Fn10873(m, 8584077, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = jh
	base.Wasm_trap_unreachable()
	for {
	}
v:
	I = l0 + 88
	bM = l0 + 628
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	t = *(*int32)(unsafe.Add(a, uint32(bM+hu<<5)))
	y = *(*int32)(unsafe.Add(a, uint32(I)+532))
	l = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(y) < uint32(l) {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn10874(m, y, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if uint32((aw-56)&255) < 16 {
		goto y
	}
	c5 = aw & 255
	if uint32(c5-73) < 6 {
		goto y
	}
	switch c5 - 15 {
	case 0:
		goto v
	default:
		dr = 149
		goto at
	case 2:
	}
y:
	F = l0 + 88
	bw = l0 + 628
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	s = *(*int32)(unsafe.Add(a, uint32(bw+gS<<5)))
	x = *(*int32)(unsafe.Add(a, uint32(F)+532))
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(x) < uint32(k) {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn10874(m, x, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(c9) <= uint32(G) {
		goto aJ
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+G<<2)))
	bC = s - g0
	if G != 0 {
		goto aM
	}
	dd = 1073741823
	if uint32(bC-dd) < 3221225472 {
		bD = dd
		goto A
	}
	de = 1073741823
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+52))
	df = g2 + bC
	if uint32(de) <= uint32(df) {
		goto aN
	}
	dg = df
aO:
	bD = dg
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gY + G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lN = *(*int64)(unsafe.Add(a, uint32(bw+g3<<5)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	g4 = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	if uint32(g4) <= 31 {
		goto aP
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if aD == 0 {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bF = (0-bE)&7 + bE
	bG = bF + 32
	g6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if base.B2i32(uint32(g6) < uint32(bG))|base.B2i32(uint32(bG) < uint32(bE)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bG
	if bF != 0 {
		q = bF
		goto C
	}
B:
	m.StepsLeft = b - 1
	g7 = Fn2611(m, aC, 32)
	a = m.M
	b = m.StepsLeft
	bH = g7
aQ:
	if bH != 0 {
		q = bH
		goto C
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	g9 = 1
	*(*uint8)(unsafe.Add(a, uint32(g8)+73)) = uint8(g9)
	goto a
aR:
	m.StepsLeft = b - 1
	Fn10874(m, aA, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn10874(m, ax, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn10874(m, S, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn10874(m, R, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Q = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(Q+x<<2)))
	if uint32(gT) <= uint32(s) {
		goto aV
	}
	ay = 0
aW:
	c6 = k - 2
	if uint32(c6) <= uint32(ay) {
		goto aX
	}
	az = ay
	bx = c6
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = 1
	c8 = int32(uint32(bx-az)>>(uint(c7)%32)) + az
	aA = c8 + c7
	if uint32(k) <= uint32(aA) {
		goto aR
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q+aA<<2)))
	gX = base.B2i32(uint32(s) < uint32(by))
	if uint32(s) < uint32(by) {
		goto aZ
	}
	bz = bx
a0:
	if uint32(s) < uint32(by) {
		goto a1
	}
	aB = aA
a2:
	if uint32(aB) < uint32(bz) {
		az = aB
		bx = bz
		goto aY
	}
	bA = aB
a3:
	*(*int32)(unsafe.Add(a, uint32(F)+532)) = bA
	bB = bA
D:
	G = bB
	goto z
aV:
	R = x + 1
	if uint32(k) <= uint32(R) {
		goto aU
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Q+R<<2)))
	if uint32(s) < uint32(gU) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(F)+532)) = R
	S = x + 2
	if uint32(k) <= uint32(S) {
		goto aT
	}
	gV = *(*int32)(unsafe.Add(a, uint32(Q+S<<2)))
	if uint32(s) < uint32(gV) {
		bB = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F)+532)) = S
	ax = x + 3
	if uint32(k) <= uint32(ax) {
		goto aS
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Q+ax<<2)))
	if uint32(s) < uint32(gW) {
		bB = S
		goto D
	}
	ay = ax
	goto aW
a4:
	G = x
	goto z
aX:
	bA = ay
	goto a3
aZ:
	bz = c8
	goto a0
a1:
	aB = az
	goto a2
aM:
	da = 1073741823
	db = bC + 1
	if uint32(da) <= uint32(db) {
		goto a5
	}
	dc = db
a6:
	bD = dc
	goto A
a5:
	dc = da
	goto a6
aN:
	dg = de
	goto aO
C:
	ha = 1096
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ha)
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gp
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = gp
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = lN
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 16
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	hc = hb & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(hc)
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	hd = m.G0
	H = hd - 32
	m.G0 = H
	dh = l0 + 624
	di = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dj = di << 5
	aE = dh + dj
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if uint32((aF-17)&255) <= 1 {
		goto a7
	}
	m.StepsLeft = b - 1
	hl = Fn3364(m, aF&255)
	a = m.M
	b = m.StepsLeft
	do = aF
	dp = dj
	U = hl
a8:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+dp+628)))
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+5)))
	if hn&1 == 0 {
		goto a9
	}
ba:
	if U == 536871040 {
		goto bb
	}
	if U != 536870925 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 8432773
	m.StepsLeft = b - 1
	hp = Fn2688(m, l0, bK, 171, H)
	a = m.M
	b = m.StepsLeft
	if hp == 0 {
		goto l
	}
	V = 536870925
m:
	m.G0 = H + 32
	if V == 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ht = *(*int32)(unsafe.Add(a, uint32(bw+hs<<5)))
	m.StepsLeft = b - 1
	bL = Fn2717(m, l0, E, V, ht, 1, c+120)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		v = bL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+70)) = 65537
	v = bL
	goto c
aP:
	m.StepsLeft = b - 1
	g5 = Fn2612(m, aC, 32)
	a = m.M
	b = m.StepsLeft
	bH = g5
	goto aQ
bc:
	m.StepsLeft = b - 1
	Fn10874(m, bI, dl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	he = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if aG&-268435456 == 268435456 {
		goto bd
	}
	bJ = aG & -268238848
	if bJ != 537001984 {
		goto be
	}
	T = 2
f:
	if T != hf-he {
		goto bf
	}
	dm = aF
bg:
	dn = di << 5
	hk = *(*int32)(unsafe.Add(a, uint32(dh+dn)+16))
	do = dm
	dp = dn
	U = hk
	goto a8
bd:
	bI = aG & 268435455
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+276))
	if uint32(dl) <= uint32(bI) {
		goto bc
	}
	hg = *(*int32)(unsafe.Add(a, uint32(dk)+272))
	hh = *(*int32)(unsafe.Add(a, uint32(hg+bI<<2)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	T = hi
	goto f
bh:
	T = 3
	goto f
be:
	if bJ == 536936448 {
		T = 1
		goto f
	}
	if bJ != 536870912 {
		goto bh
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aG&65535*12)+uint32(_consts[5])))
	T = hj
	goto f
bf:
	dm = 126
	goto bg
l:
	V = 0
	goto m
bb:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8482065
	m.StepsLeft = b - 1
	hr = Fn2688(m, l0, bK, 171, H+16)
	a = m.M
	b = m.StepsLeft
	if hr != 0 {
		V = 536871040
		goto m
	}
	goto l
E:
	m.StepsLeft = b - 1
	hq = Fn2679(m, l0, U, bK, l2, do&255)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto l
	}
	V = U
	goto m
a9:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+33)))
	if ho&64 == 0 {
		goto E
	}
	goto ba
F:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if uint32(dw) <= uint32(J) {
		goto aI
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0+616)))
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hC = *(*int32)(unsafe.Add(a, uint32(hB+J<<2)))
	bS = t - hC
	if J != 0 {
		goto bi
	}
	dA = 1073741823
	if uint32(bS-dA) < 3221225472 {
		bT = dA
		goto G
	}
	dB = 1073741823
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+52))
	dC = hE + bS
	if uint32(dB) <= uint32(dC) {
		goto bj
	}
	dD = dC
bk:
	bT = dD
G:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bT
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hA + J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lO = *(*int64)(unsafe.Add(a, uint32(bM+hF<<5)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hG = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if uint32(hG) <= 31 {
		goto bl
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bV = (0-bU)&7 + bU
	bW = bV + 32
	hI = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if base.B2i32(uint32(hI) < uint32(bW))|base.B2i32(uint32(bW) < uint32(bU)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bW
	if bV != 0 {
		r = bV
		goto I
	}
H:
	m.StepsLeft = b - 1
	hJ = Fn2611(m, aM, 32)
	a = m.M
	b = m.StepsLeft
	bX = hJ
bm:
	if bX != 0 {
		r = bX
		goto I
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(hK)+73)) = uint8(hL)
	goto a
bn:
	m.StepsLeft = b - 1
	Fn10874(m, aK, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	Fn10874(m, aH, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.StepsLeft = b - 1
	Fn10874(m, Y, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.StepsLeft = b - 1
	Fn10874(m, X, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	W = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(W+y<<2)))
	if uint32(hv) <= uint32(t) {
		goto br
	}
	aI = 0
bs:
	dt = l - 2
	if uint32(dt) <= uint32(aI) {
		goto bt
	}
	aJ = aI
	bN = dt
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = 1
	dv = int32(uint32(bN-aJ)>>(uint(du)%32)) + aJ
	aK = dv + du
	if uint32(l) <= uint32(aK) {
		goto bn
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W+aK<<2)))
	hz = base.B2i32(uint32(t) < uint32(bO))
	if uint32(t) < uint32(bO) {
		goto bv
	}
	bP = bN
bw:
	if uint32(t) < uint32(bO) {
		goto bx
	}
	aL = aK
by:
	if uint32(aL) < uint32(bP) {
		aJ = aL
		bN = bP
		goto bu
	}
	bQ = aL
bz:
	*(*int32)(unsafe.Add(a, uint32(I)+532)) = bQ
	bR = bQ
J:
	J = bR
	goto F
br:
	X = y + 1
	if uint32(l) <= uint32(X) {
		goto bq
	}
	hw = *(*int32)(unsafe.Add(a, uint32(W+X<<2)))
	if uint32(t) < uint32(hw) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(I)+532)) = X
	Y = y + 2
	if uint32(l) <= uint32(Y) {
		goto bp
	}
	hx = *(*int32)(unsafe.Add(a, uint32(W+Y<<2)))
	if uint32(t) < uint32(hx) {
		bR = X
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I)+532)) = Y
	aH = y + 3
	if uint32(l) <= uint32(aH) {
		goto bo
	}
	hy = *(*int32)(unsafe.Add(a, uint32(W+aH<<2)))
	if uint32(t) < uint32(hy) {
		bR = Y
		goto J
	}
	aI = aH
	goto bs
bA:
	J = y
	goto F
bt:
	bQ = aI
	goto bz
bv:
	bP = dv
	goto bw
bx:
	aL = aJ
	goto by
bi:
	dx = 1073741823
	dy = bS + 1
	if uint32(dx) <= uint32(dy) {
		goto bB
	}
	dz = dy
bC:
	bT = dz
	goto G
bB:
	dz = dx
	goto bC
bj:
	dD = dB
	goto bk
I:
	hM = 1096
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(hM)
	gq = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gq
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = gq
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = lO
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 16
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	hO = hN & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(hO)
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = r
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dE != 0 {
		goto bD
	}
	dH = c + 120
	m.StepsLeft = b - 1
	hQ = Fn3351(m, g, dH, 1)
	a = m.M
	b = m.StepsLeft
	if hQ == 0 {
		goto a
	}
	dI = dH
bE:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if hR != 16 {
		goto bF
	}
	if l4 != 9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+32, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bl:
	m.StepsLeft = b - 1
	hH = Fn2612(m, aM, 32)
	a = m.M
	b = m.StepsLeft
	bX = hH
	goto bm
bD:
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dE - dF
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dG = (hP + dF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dG
	dI = l0 + dG<<5 + 624
	goto bE
bF:
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bY = 1
	dJ = hS + bY
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dJ
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dK = (hT - bY) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dK
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+158)) = uint8(dL)
	switch l4 - 2 {
	case 0, 1, 2, 4:
		dM = bY
		goto bH
	default:
	case 6:
		goto aB
	}
	dM = 0
bH:
	Z = l0 + 624
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(hU)+104))
	dN = dK
	bZ = 0
	b0 = dJ
	dO = dM
	b1 = br
	dP = br
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	hV = Fn3351(m, g, c+157, 1)
	a = m.M
	b = m.StepsLeft
	if hV == 0 {
		goto a
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	aP = hW
bK:
	aQ = aP & 255
	if aQ != 9 {
		aR = aP
		ab = dO
		goto n
	}
	if l4 == 9 {
		goto bL
	}
	if bZ&1 != 0 {
		goto bM
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hX | 4194304
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dT != 0 {
		goto bN
	}
	dX = 0
	m.StepsLeft = b - 1
	hZ = Fn3351(m, g, c+157, dX)
	a = m.M
	b = m.StepsLeft
	if hZ == dX {
		goto a
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	aa = h0
bO:
	dY = 1
	if uint32((aa-56)&255) < 16 {
		aR = aa
		ab = dY
		goto n
	}
	b2 = aa & 255
	if int32(1)<<(uint(b2)%32)&141312 != 0 {
		goto bP
	}
	dZ = 0
bQ:
	if base.B2i32(uint32(b2-73) < 6)|dZ != 0 {
		aR = aa
		ab = dY
		goto n
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 116, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bR:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jf = 1
	*(*uint8)(unsafe.Add(a, uint32(je)+73)) = uint8(jf)
	goto a
bS:
	if aP&255 == 9 {
		goto bT
	}
	eV = 161
bU:
	m.StepsLeft = b - 1
	Fn11114(m, l0, eV, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bV:
	cg = 0
	goto k
bJ:
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b0 - dQ
	dR = (dN + dQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dR
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(Z+dR<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+157)) = uint8(dS)
	aP = dS
	goto bK
n:
	aS = aR & 255
	switch aS - 11 {
	case 0, 2:
		goto bW
	default:
	}
	if base.B2i32(uint32((aR-56)&255) < 16)|base.B2i32(uint32(aS-73) < 6)|base.B2i32(aS == 17) == 0 {
		goto bX
	}
	ig = m.G0
	K = ig - 32
	m.G0 = K
	d7 = l0 + 624
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d9 = d8 << 5
	aT = d7 + d9
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32((aU-17)&255) <= 1 {
		goto bY
	}
	m.StepsLeft = b - 1
	io = Fn3364(m, aU&255)
	a = m.M
	b = m.StepsLeft
	ee = aU
	ef = d9
	af = io
bZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+ef+628)))
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ip)+8))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+5)))
	if iq&1 == 0 {
		goto b0
	}
b1:
	if af == 536871040 {
		goto b2
	}
	if af != 536870925 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 8432773
	m.StepsLeft = b - 1
	is = Fn2688(m, l0, b7, 171, K)
	a = m.M
	b = m.StepsLeft
	if is == 0 {
		goto o
	}
	ag = 536870925
p:
	m.G0 = K + 32
	if ag == 0 {
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iw = *(*int32)(unsafe.Add(a, uint32(bM+iv<<5)))
	m.StepsLeft = b - 1
	ix = Fn2717(m, l0, E, ag, iw, ab&1, c+158)
	a = m.M
	b = m.StepsLeft
	if ix == 0 {
		goto a
	}
	eh = 0
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+158)))
	if iy != 1 {
		b8 = ab
		aW = eh
		b9 = eh
		goto L
	}
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	iA = iz | 32
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(iA)
	ei = 1
	b8 = ab
	aW = ei
	b9 = ei
L:
	iB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if 65536 <= uint32(iB) {
		goto b3
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ej != 0 {
		goto b4
	}
	em = c + 120
	m.StepsLeft = b - 1
	iD = Fn3351(m, g, em, 1)
	a = m.M
	b = m.StepsLeft
	if iD == 0 {
		goto a
	}
	en = em
b5:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if iE != 110 {
		goto b6
	}
	if aW|base.B2i32(aQ == 9) != 0 {
		goto bS
	}
	if b1 == 0 {
		goto b7
	}
b8:
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	iK = iJ | 8
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(iK)
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(ep)+156))
	iM = *(*int32)(unsafe.Add(a, uint32(ep)+152))
	aX = 0
	m.StepsLeft = b - 1
	u = Fn2839(m, l0, aX, l2, 1, aX, aX)
	a = m.M
	b = m.StepsLeft
	if u == aX {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+152))
	if iM != er {
		goto b9
	}
	es = *(*int32)(unsafe.Add(a, uint32(eq)+156))
	if iL != es {
		goto ca
	}
	L = *(*int32)(unsafe.Add(a, uint32(E)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aY = iN - 12
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if iO != 1030 {
		goto q
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	if iP&1 != 0 {
		goto q
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if et != 1099 {
		goto cb
	}
	iS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if iS != 0 {
		goto r
	}
M:
	ev = 1
cc:
	if ev == 0 {
		goto q
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	iU = iT | 2
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(iU)
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	iV = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if uint32(iV) <= 23 {
		goto cd
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cb = (0-ca)&7 + ca
	cc = cb + 24
	iX = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if base.B2i32(uint32(iX) < uint32(cc))|base.B2i32(uint32(cc) < uint32(ca)) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cc
	if cb != 0 {
		n = cb
		goto O
	}
N:
	m.StepsLeft = b - 1
	iY = Fn2611(m, aZ, 24)
	a = m.M
	b = m.StepsLeft
	cd = iY
ce:
	if cd != 0 {
		n = cd
		goto O
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	i0 = 1
	*(*uint8)(unsafe.Add(a, uint32(iZ)+73)) = uint8(i0)
	goto a
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c+48, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bM:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bN:
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dT - dU
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dV = (hY + dU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Z+dV<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+157)) = uint8(dW)
	aa = dW
	goto bO
bP:
	dZ = base.B2i32(uint32(b2) <= 17)
	goto bQ
bW:
	if bZ&1 != 0 {
		goto cf
	}
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	h2 = h1 | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(h2)
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(d0)+156))
	h4 = *(*int32)(unsafe.Add(a, uint32(d0)+152))
	if aS == 11 {
		goto cg
	}
	m.StepsLeft = b - 1
	h6 = Fn2884(m, l0, 1, l2)
	a = m.M
	b = m.StepsLeft
	ac = h6
ch:
	if ac == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(b3)+152))
	if h4 != d1 {
		goto ci
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b3)+156))
	if h3 != d2 {
		goto cj
	}
	z = *(*int32)(unsafe.Add(a, uint32(b3)+104))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if d3 == h7 {
		goto ck
	}
	d5 = d3
cl:
	ia = *(*int32)(unsafe.Add(a, uint32(z)))
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(ia+d5<<2))) = d6
	b4 = 1
	ib = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ib + b4
	ad = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(id))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = ac + 12
	ie = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = ie + b4
	b8 = b4
	aW = dP
	b9 = d6
	goto L
cf:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 161, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
cg:
	m.StepsLeft = b - 1
	h5 = Fn2883(m, l0, 1, l2)
	a = m.M
	b = m.StepsLeft
	ac = h5
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn2623(m, l0, d1, 310, 0)
	a = m.M
	b = m.StepsLeft
	goto a
cj:
	m.StepsLeft = b - 1
	Fn2623(m, l0, d2, 145, 0)
	a = m.M
	b = m.StepsLeft
	goto a
ck:
	d4 = 3
	m.StepsLeft = b - 1
	h8 = Fn11094(m, z, 2, d4, d4, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto bR
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d5 = h9
	goto cl
bX:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 247, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
cm:
	m.StepsLeft = b - 1
	Fn10874(m, b5, eb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if aV&-268435456 == 268435456 {
		goto cn
	}
	b6 = aV & -268238848
	if b6 != 537001984 {
		goto co
	}
	ae = 2
g:
	if ae != ii-ih {
		goto cp
	}
	ec = aU
cq:
	ed = d8 << 5
	in = *(*int32)(unsafe.Add(a, uint32(d7+ed)+16))
	ee = ec
	ef = ed
	af = in
	goto bZ
cn:
	b5 = aV & 268435455
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+276))
	if uint32(eb) <= uint32(b5) {
		goto cm
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+272))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+b5<<2)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	ae = il
	goto g
cr:
	ae = 3
	goto g
co:
	if b6 == 536936448 {
		ae = 1
		goto g
	}
	if b6 != 536870912 {
		goto cr
	}
	im = *(*int32)(unsafe.Add(a, uint32(aV&65535*12)+uint32(_consts[5])))
	ae = im
	goto g
cp:
	ec = 126
	goto cq
o:
	ag = 0
	goto p
b2:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 8482065
	m.StepsLeft = b - 1
	iu = Fn2688(m, l0, b7, 171, K+16)
	a = m.M
	b = m.StepsLeft
	if iu != 0 {
		ag = 536871040
		goto p
	}
	goto o
K:
	m.StepsLeft = b - 1
	it = Fn2679(m, l0, af, b7, l2, ee&255)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto o
	}
	ag = af
	goto p
b0:
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(eg)+33)))
	if ir&64 == 0 {
		goto K
	}
	goto b1
b3:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 292, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
b4:
	ek = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ej - ek
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	el = (iC + ek) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = el
	en = Z + el<<5
	goto b5
P:
	eE = 9
	eF = base.B2i32(aQ == eE)
	if l4 == eE {
		cg = eF
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eG != 0 {
		goto cs
	}
	eJ = c + 120
	m.StepsLeft = b - 1
	i6 = Fn3351(m, g, eJ, 1)
	a = m.M
	b = m.StepsLeft
	if i6 == 0 {
		goto a
	}
	eK = eJ
ct:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if i7 != 3 {
		goto cu
	}
	if aQ == 9 {
		goto aC
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eM != 0 {
		goto cv
	}
	eO = c + 157
	m.StepsLeft = b - 1
	ja = Fn3351(m, g, eO, 1)
	a = m.M
	b = m.StepsLeft
	if ja == 0 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eP = 1
	eQ = jb + eP
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eQ
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eR = (jc - eP) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eR
	eS = eR
	eT = eQ
	eU = eO
cw:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if jd != 16 {
		dN = eS
		bZ = eC
		b0 = eT
		dO = eD
		b1 = cf
		dP = aW
		goto bI
	}
	goto bV
b6:
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iF + eo
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iG - eo) & 3
	eC = b9
	eD = b8
	cf = b1
	goto P
b7:
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+4)))
	iI = iH - 1
	*(*uint16)(unsafe.Add(a, uint32(d)+70)) = uint16(iI)
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2623(m, l0, er, 310, 0)
	a = m.M
	b = m.StepsLeft
	goto a
ca:
	m.StepsLeft = b - 1
	Fn2623(m, l0, es, 145, 0)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	ev = 0
	goto cc
cb:
	if et != 1047 {
		goto r
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+69)))
	if iQ&24 != 0 {
		goto M
	}
	iR = *(*int32)(unsafe.Add(a, uint32(eu)+60))
	if iR == 0 {
		goto M
	}
	goto r
O:
	lP = int64(*(*uint32)(unsafe.Add(a, uint32(aY)+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i1 = 1148
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(i1)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	i3 = i2 & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(i3)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = lP | base.I64_extend_i32_u(ew)<<32
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ew
	ex = 12
	ey = *(*int32)(unsafe.Add(a, uint32(L)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ez = i4 - ex
	if ey == ez {
		goto cx
	}
	ce = ey
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if eA != ez {
		ce = eA
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = n
cz:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = n + ex
	eB = 1
	eC = 0
	eD = eB
	cf = eB
	goto P
cd:
	m.StepsLeft = b - 1
	iW = Fn2612(m, aZ, 24)
	a = m.M
	b = m.StepsLeft
	cd = iW
	goto ce
cx:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = n
	goto cz
cs:
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eG - eH
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eI = (i5 + eH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eI
	eK = Z + eI<<5
	goto ct
cu:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i8 + eL
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i9 - eL) & 3
	cg = eF
	goto k
cv:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eS = eN
	eT = eM
	eU = Z + (eN+1)&3<<5
	goto cw
bT:
	eV = 278
	goto bU
bG:
	v = 1
	goto c
aD:
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(ah)+756)) = eX - ch
	jk = *(*int32)(unsafe.Add(a, uint32(ah)+752))
	eY = (jk + ch) & 3
	*(*int32)(unsafe.Add(a, uint32(ah)+752)) = eY
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(ah+eY<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(jl)
	eZ = ch
	goto aE
cA:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 263, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aF:
	if l4 != 9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8509642
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8457317
	m.StepsLeft = b - 1
	Fn11114(m, l0, 140, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aG:
	jo = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	jp = jo - cg
	*(*uint16)(unsafe.Add(a, uint32(d)+70)) = uint16(jp)
	goto aH
au:
	js = e2&249 | bt<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(js)
	goto w
b:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if lD == 0 {
		bq = h
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if gm != 0 {
		goto cB
	}
cC:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if gn != 0 {
		goto cD
	}
cE:
	lK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lL
	bq = h
	goto d
h:
	h = 0
	goto b
cF:
	gl = 0
	m.StepsLeft = b - 1
	Fn11114(m, g, 134, gl, 1)
	a = m.M
	b = m.StepsLeft
	h = gl
	goto b
cG:
	lB = m.G0
	bn = lB - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(bn))) = a7
	m.StepsLeft = b - 1
	lC = Fn10873(m, 8584077, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = lC
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
av:
	jA = *(*int32)(unsafe.Add(a, uint32(N)+20))
	e6 = c + 120
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = e6
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(e7)
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(jB)+80))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+36))
	fa = e9 + e7
	*(*int32)(unsafe.Add(a, uint32(e8)+36)) = fa
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(jC)+96)) = e6
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = N + 20
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jA
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = e9
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = f
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fa == a3 {
		goto cH
	}
	jE = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if ck == 0 {
		goto cI
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(f)+140))
	a5 = *(*int32)(unsafe.Add(a, uint32(jQ+ck<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ck - 1
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+392)))
	if jR == 0 {
		goto Q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if fc == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, fc)
	a = m.M
	b = m.StepsLeft
Q:
	base.MemoryFill(m, a5, int32(0), int32(393))
	a6 = a5
R:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a6
	if a6 != 0 {
		goto ax
	}
	h = 0
	goto b
cH:
	jD = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, jD, 133, c+16, 2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
cI:
	jG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = jG + 1
	jH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(jH) < uint32(cl) {
		goto cJ
	}
cK:
	jJ = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(jJ) < uint32(cl) {
		goto cL
	}
cM:
	m.StepsLeft = b - 1
	a4 = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		base.MemoryFill(m, a4, int32(0), int32(400))
		jM = *(*int32)(unsafe.Add(a, uint32(f)))
		jN = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(jM+jN<<2))) = a4
		jO = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = jO + 1
		a6 = a4
		goto R
	}
S:
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(jF)+73)) = uint8(jP)
	a6 = 0
	goto R
cJ:
	m.StepsLeft = b - 1
	jI = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		goto S
	}
	goto cK
cL:
	jK = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	jL = Fn2953(m, f+140, cl-jK)
	a = m.M
	b = m.StepsLeft
	if jL == 0 {
		goto S
	}
	goto cM
e:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if kk == 0 {
		goto T
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l5)))
	km = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kn = *(*int32)(unsafe.Add(a, uint32(l0+km<<5+628)))
	if kl == kn {
		goto T
	}
	fC = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 298, fC, 1)
	a = m.M
	b = m.StepsLeft
	h = fC
	goto b
cN:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fv != 0 {
		goto cO
	}
	fy = c + 159
	fz = 0
	m.StepsLeft = b - 1
	kg = Fn3351(m, g, fy, fz)
	a = m.M
	b = m.StepsLeft
	if kg == fz {
		goto e
	}
	fA = fy
cP:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if kh == 109 {
		goto e
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ki + fB
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kj - fB) & 3
	goto e
cQ:
	fu = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 149, fu, 1)
	a = m.M
	b = m.StepsLeft
	h = fu
	goto b
U:
	ke = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ke
	*(*int32)(unsafe.Add(a, uint32(c))) = 8407927
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
V:
	ft = fs & 255
	if ft == 109 {
		goto cN
	}
	if ft != 1 {
		goto cQ
	}
	goto U
ay:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	a7 = jT - jU
	ff = a7 + 1
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(cn) <= uint32(ff) {
		goto cF
	}
	if uint32(cn) <= uint32(a7) {
		goto cG
	}
	co = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	jV = *(*int32)(unsafe.Add(a, uint32(fg+a7<<2)))
	if uint32(co) < uint32(jV) {
		goto cR
	}
	jW = *(*int32)(unsafe.Add(a, uint32(fg+ff<<2)))
	if !(uint32(jW) <= uint32(co)) {
		jX = int32(*(*uint8)(unsafe.Add(a, uint32(ai+(cm+1)&3<<5))))
		fs = jX
		goto V
	}
cR:
	fh = (cm + 1) & 3
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(ai+fh<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(jY)
	cq = fh
	w = co
	fi = fe
	goto az
W:
	fn = ai + cq<<5
	B = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	C = *(*int32)(unsafe.Add(a, uint32(i)+532))
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(C) < uint32(p) {
		goto cS
	}
	m.StepsLeft = b - 1
	Fn10874(m, C, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	Fn10874(m, bb, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	m.StepsLeft = b - 1
	Fn10874(m, a8, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	Fn10874(m, al, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	Fn10874(m, ak, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(aj+A<<2)))
	if uint32(j3) <= uint32(w) {
		goto cX
	}
	a9 = 0
cY:
	fj = o - 2
	if uint32(fj) <= uint32(a9) {
		goto cZ
	}
	ba = a9
	cr = fj
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = 1
	fl = int32(uint32(cr-ba)>>(uint(fk)%32)) + ba
	bb = fl + fk
	if uint32(o) <= uint32(bb) {
		goto cT
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aj+bb<<2)))
	j7 = base.B2i32(uint32(w) < uint32(cs))
	if uint32(w) < uint32(cs) {
		goto c1
	}
	ct = cr
c2:
	if uint32(w) < uint32(cs) {
		goto c3
	}
	bc = bb
c4:
	if uint32(bc) < uint32(ct) {
		ba = bc
		cr = ct
		goto c0
	}
	cu = bc
c5:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = cu
	cv = cu
X:
	fm = cv
	goto W
cX:
	ak = A + 1
	if uint32(o) <= uint32(ak) {
		goto cW
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aj+ak<<2)))
	if uint32(w) < uint32(j4) {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ak
	al = A + 2
	if uint32(o) <= uint32(al) {
		goto cV
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aj+al<<2)))
	if uint32(w) < uint32(j5) {
		cv = ak
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = al
	a8 = A + 3
	if uint32(o) <= uint32(a8) {
		goto cU
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aj+a8<<2)))
	if uint32(w) < uint32(j6) {
		cv = al
		goto X
	}
	a9 = a8
	goto cY
c6:
	fm = A
	goto W
cZ:
	cu = a9
	goto c5
c1:
	ct = fl
	goto c2
c3:
	bc = ba
	goto c4
Y:
	if fm != fr {
		goto U
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	fs = kd
	goto V
c7:
	m.StepsLeft = b - 1
	Fn10874(m, bg, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	m.StepsLeft = b - 1
	Fn10874(m, bd, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	m.StepsLeft = b - 1
	Fn10874(m, ao, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
da:
	m.StepsLeft = b - 1
	Fn10874(m, an, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(am+C<<2)))
	if uint32(j8) <= uint32(B) {
		goto db
	}
	be = 0
dc:
	fo = p - 2
	if uint32(fo) <= uint32(be) {
		goto dd
	}
	bf = be
	cw = fo
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = 1
	fq = int32(uint32(cw-bf)>>(uint(fp)%32)) + bf
	bg = fq + fp
	if uint32(p) <= uint32(bg) {
		goto c7
	}
	cx = *(*int32)(unsafe.Add(a, uint32(am+bg<<2)))
	kc = base.B2i32(uint32(B) < uint32(cx))
	if uint32(B) < uint32(cx) {
		goto df
	}
	cy = cw
dg:
	if uint32(B) < uint32(cx) {
		goto dh
	}
	bh = bg
di:
	if uint32(bh) < uint32(cy) {
		bf = bh
		cw = cy
		goto de
	}
	cz = bh
dj:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = cz
	cA = cz
Z:
	fr = cA
	goto Y
db:
	an = C + 1
	if uint32(p) <= uint32(an) {
		goto da
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(am+an<<2)))
	if uint32(B) < uint32(j9) {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = an
	ao = C + 2
	if uint32(p) <= uint32(ao) {
		goto c9
	}
	ka = *(*int32)(unsafe.Add(a, uint32(am+ao<<2)))
	if uint32(B) < uint32(ka) {
		cA = an
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ao
	bd = C + 3
	if uint32(p) <= uint32(bd) {
		goto c8
	}
	kb = *(*int32)(unsafe.Add(a, uint32(am+bd<<2)))
	if uint32(B) < uint32(kb) {
		cA = ao
		goto Z
	}
	be = bd
	goto dc
dk:
	fr = C
	goto Y
dd:
	cz = be
	goto dj
df:
	cy = fq
	goto dg
dh:
	bh = bf
	goto di
cO:
	fw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fv - fw
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fx = (kf + fw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fx
	fA = ai + fx<<5
	goto cP
T:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fD != 0 {
		goto dl
	}
	fH = 0
	m.StepsLeft = b - 1
	kp = Fn3351(m, g, c+159, 1)
	a = m.M
	b = m.StepsLeft
	if kp == fH {
		h = fH
		goto b
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	cB = kq
dm:
	if cB&255 != 13 {
		goto dn
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kw = *(*int32)(unsafe.Add(a, uint32(l0+kv<<5+628)))
	cD = kw
	fJ = 0
do:
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(kx)+8))
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(fK)+33)))
	bi = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fL = 32772
	fM = base.B2i32(bi&fL == fL)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	cF = int32(uint32(cE)>>1) & 3
	if cF != 2 {
		goto dp
	}
	bj = cE
dq:
	kD = bj & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(kD)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cJ == 0 {
		cK = bj
		goto aa
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+916)))
	kF = kE & 247
	*(*uint8)(unsafe.Add(a, uint32(cJ)+916)) = uint8(kF)
	cK = bj
aa:
	m.StepsLeft = b - 1
	ap = Fn2885(m, l0, l1, fM, l4, fJ)
	a = m.M
	b = m.StepsLeft
	fO = cK & 8
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	fP = fO | kG&-9
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(fP)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cL == 0 {
		goto dr
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+916)))
	kJ = kI&247 | fO
	*(*uint8)(unsafe.Add(a, uint32(cL)+916)) = uint8(kJ)
	fQ = cF << 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	kL = fQ | kK&249
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(kL)
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cM == 0 {
		goto ab
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+916)))
	kN = kM&249 | fQ
	*(*uint8)(unsafe.Add(a, uint32(cM)+916)) = uint8(kN)
ab:
	if ap == 0 {
		goto h
	}
	if 1 < uint32(l4) {
		goto s
	}
	kO = *(*int32)(unsafe.Add(a, uint32(e)+60))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if kP&24 != 0 {
		goto ds
	}
	aq = kO
dt:
	if base.B2i32(aq == 0)|(bi&256|ky&64) != 0 {
		goto s
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(kQ)+8))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+5)))
	if kR&1 == 0 {
		goto du
	}
dv:
	fS = 0
	kT = *(*int32)(unsafe.Add(a, uint32(l3)))
	cN = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	if l4 != 0 {
		goto dw
	}
	fT = fM
dx:
	kU = m.G0
	O = kU - 32
	m.G0 = O
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+5)))
	if kW&1 == 0 {
		goto dy
	}
dz:
	if aq != 536871040 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 8482065
	m.StepsLeft = b - 1
	kZ = Fn2688(m, l0, cN, 171, O+16)
	a = m.M
	b = m.StepsLeft
	cO = kZ
ac:
	m.G0 = O + 32
	if cO == 0 {
		h = fS
		goto b
	}
s:
	if cB&255 == 13 {
		goto dB
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if lk&4 != 0 {
		goto h
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+4))
	if lm != 0 {
		goto t
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gg = *(*int32)(unsafe.Add(a, uint32(l0+ln<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = gg
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = gg
t:
	if (base.B2i32(int32(1)<<(uint(l4)%32)&792 == 0)|base.B2i32(9 < uint32(l4)))&base.B2i32(cT != 6) != 0 {
		goto ad
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+164)))
	if lp != 1 {
		goto ad
	}
	lq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = lq | 262144
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	ls = lr | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(ls)
ad:
	gh = 0
	m.StepsLeft = b - 1
	lt = Fn2722(m, l0, l6)
	a = m.M
	b = m.StepsLeft
	if lt == gh {
		h = gh
		goto b
	}
	gi = l0 + 628
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gj = 5
	lQ = *(*int64)(unsafe.Add(a, uint32(gi+lu<<(uint(gj)%32))))
	*(*uint32)(unsafe.Add(a, uint32(ap)+8)) = uint32(lQ)
	lv = *(*int32)(unsafe.Add(a, uint32(l3)))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lR = int64(*(*uint32)(unsafe.Add(a, uint32(gi+lw<<(uint(gj)%32))+4)))
	*(*uint32)(unsafe.Add(a, uint32(lv)+8)) = uint32(lR)
	lx = *(*int32)(unsafe.Add(a, uint32(l3)))
	at = *(*int32)(unsafe.Add(a, uint32(lx)+20))
	ly = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(at)+20))
	*(*int32)(unsafe.Add(a, uint32(lz))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = ap + 12
	gk = 1
	lA = *(*int32)(unsafe.Add(a, uint32(at)+24))
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = lA + gk
	h = gk
	goto b
dl:
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fD - fE
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fF = (ko + fE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fF
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fF<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(fG)
	cB = fG
	goto dm
dn:
	if l4 == 2 {
		kr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
		cC = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kr + cC
		ks = *(*int32)(unsafe.Add(a, uint32(l0)+752))
		*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ks - cC) & 3
		kt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
		ku = kt | 64
		*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(ku)
		cD = 0
		fJ = cC
		goto do
	}
	fI = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 197, fI, 1)
	a = m.M
	b = m.StepsLeft
	h = fI
	goto b
dp:
	fN = 0
	if int32(uint32(bi&16384)>>14)&base.B2i32(bi&6 != fN) != 0 {
		goto dC
	}
	cG = fN
dD:
	cH = cG | cE&-7
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if cI == 0 {
		goto dE
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+916)))
	kB = kA&249 | cG
	*(*uint8)(unsafe.Add(a, uint32(cI)+916)) = uint8(kB)
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bj = kC
	goto dq
dC:
	cG = 2
	goto dD
dE:
	kz = cH & 243
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(kz)
	cK = cH
	goto aa
dr:
	kH = fP&249 | cF<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(kH)
	goto ab
ds:
	aq = 0
	goto dt
du:
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(fR)+33)))
	if kS&64 == 0 {
		goto s
	}
	goto dv
dw:
	fT = fS
	goto dx
ae:
	m.StepsLeft = b - 1
	k0 = Fn2679(m, l0, aq, cN, fT, 126)
	a = m.M
	b = m.StepsLeft
	cO = k0
	goto ac
dy:
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(fU)+33)))
	if kX&64 == 0 {
		goto ae
	}
	goto dz
dA:
	if aq != 536870925 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 8432773
	m.StepsLeft = b - 1
	kY = Fn2688(m, l0, cN, 171, O)
	a = m.M
	b = m.StepsLeft
	cO = kY
	goto ac
dB:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fV != 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	k2 = Fn3351(m, g, c+158, 1)
	a = m.M
	b = m.StepsLeft
	if k2 == 0 {
		goto h
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+158)))
	fZ = k3
dG:
	if fZ&255 != 14 {
		goto dH
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	if li != 0 {
		goto t
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gf = *(*int32)(unsafe.Add(a, uint32(l0+lj<<5+632)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = gf
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = gf
	goto t
dF:
	fW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fV - fW
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fX = (k1 + fW) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fX
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+158)) = uint8(fY)
	fZ = fY
	goto dG
dH:
	ar = m.G0
	D = ar + -64
	m.G0 = D
	m.StepsLeft = b - 1
	j = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto dI
	}
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	f0 = j + 12
	*(*int32)(unsafe.Add(a, uint32(j))) = f0
	m.StepsLeft = b - 1
	as = Fn3273(m, l0+88, cD)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(f1) <= uint32(as) {
		goto dJ
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	f2 = k6 + as
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+as<<2)))
	cP = cD - k8
	if as != 0 {
		goto dK
	}
	f6 = 1073741823
	if uint32(cP-f6) < 3221225472 {
		bk = f6
		goto af
	}
	f7 = 1073741823
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	la = *(*int32)(unsafe.Add(a, uint32(k9)+52))
	f8 = la + cP
	if uint32(f7) <= uint32(f8) {
		goto dL
	}
	f9 = f8
dM:
	bk = f9
af:
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = bk
	ga = ar + -11
	gb = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, ga, gb, ar+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = f2
	gc = ar + -22
	m.StepsLeft = b - 1
	Fn2728(m, gc, gb, ar+-48)
	a = m.M
	b = m.StepsLeft
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(D))) = gc
	m.StepsLeft = b - 1
	ld = Fn1116(m, j, lc, lb, f2, bk, 192, D)
	a = m.M
	b = m.StepsLeft
	if ld != 0 {
		goto dN
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	gd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gd != 0 {
		goto dO
	}
	cR = cQ
dP:
	if cR != f0 {
		goto dQ
	}
dR:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
ag:
	m.G0 = D - -64
	goto h
dJ:
	m.StepsLeft = b - 1
	Fn10874(m, as, f1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(k4)+73)) = uint8(k5)
	goto ag
dK:
	f3 = 1073741823
	f4 = cP + 1
	if uint32(f3) <= uint32(f4) {
		goto dS
	}
	f5 = f4
dT:
	bk = f5
	goto af
dS:
	f5 = f3
	goto dT
dL:
	f9 = f7
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn2729(m, l0, j, 191)
	a = m.M
	b = m.StepsLeft
	goto ag
dO:
	bl = cQ
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	if bm != 0 {
		goto dV
	}
dW:
	ge = bl + 4
	if uint32(ge) < uint32(cQ+gd<<2) {
		bl = ge
		goto dU
	}
	lg = *(*int32)(unsafe.Add(a, uint32(j)))
	cR = lg
	goto dP
dV:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+28)))
	if le&1 != 0 {
		goto dX
	}
dY:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto dW
dX:
	lf = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	Fn1062(m, lf)
	a = m.M
	b = m.StepsLeft
	goto dY
dQ:
	m.StepsLeft = b - 1
	Fn1062(m, cR)
	a = m.M
	b = m.StepsLeft
	goto dR
cB:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+136))
	lE = *(*int32)(unsafe.Add(a, uint32(bo)+700))
	lF = *(*int32)(unsafe.Add(a, uint32(bo)+704))
	*(*int32)(unsafe.Add(a, uint32(lE+lF<<2))) = gm
	lG = *(*int32)(unsafe.Add(a, uint32(bo)+704))
	*(*int32)(unsafe.Add(a, uint32(bo)+704)) = lG + 1
	goto cC
cD:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	lH = *(*int32)(unsafe.Add(a, uint32(bp)+140))
	lI = *(*int32)(unsafe.Add(a, uint32(bp)+144))
	*(*int32)(unsafe.Add(a, uint32(lH+lI<<2))) = gn
	lJ = *(*int32)(unsafe.Add(a, uint32(bp)+144))
	*(*int32)(unsafe.Add(a, uint32(bp)+144)) = lJ + 1
	goto cE
}
func Fn6144(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, fa, b, fb, j, fc, h, bN, P, fd, fe, bO, ff, fg, fh, fi int32
	var t, bP, as, fj, fk, bQ, fl, fm, fn, fo, fp, fq, fr, fs, ft, Y int32
	var bR, bS, bT, aY, fu, bU, fv, e, at, bV, fw, fx, bW, fy, bX, bY int32
	var Z, bZ, b0, b1, b2, fz, fA, au, u, b3, aa, b4, b5, b6, b7, fB int32
	var n, i, aZ, b8, C, ab, ac, fC, fD, b9, fE, ca, cb, fF, fG, cc int32
	var fH, fI, fJ, fK, fL, fM, fN, av, aw, fO, fP, fQ, cd, ax, a0, fR int32
	var fS, ce, fT, fU, fV, fW, fX, cf, cg, ch, ay, fY, fZ, f0, ci, f1 int32
	var cj, f2, f3, f4, f5, f6, f7, f8, a1, f9, ga, ck, s, cl, gb, cm int32
	var gc, gd, ge, gf, gg, gh, k, a2, gi, cn, gj, co, cp, gk, gl, cq int32
	var cr, gm, gn, D, o, gp, gq, cs, gr, gs, gt, gu, gv, gw, gx, az int32
	var gy, gz, gA, aA, gB, f, ct, Q, gC, gD, cu, gE, gF, gG, gH, v int32
	var cv, gI, gJ, cw, aB, cx, gK, gL, gM, gN, gO, gP, gQ, gR, gS, ad int32
	var cy, cz, cA, a3, gT, cB, gU, cC, gV, cD, R, gW, gX, cE, aC, a4 int32
	var gY, E, cF, a5, gZ, aD, a6, cG, cH, cI, g0, g1, cJ, g2, g3, g4 int32
	var g5, g6, g7, g8, S, a7, g9, F, cK, a8, ha, aE, a9, cL, cM, cN int32
	var hb, hc, cO, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var hq, aF, cP, cQ, cR, ba, hr, hs, aG, cS, cT, cU, cV, cW, cX, ht int32
	var hu, G, hv, hw, hx, hy, cY, cZ, c0, c1, bb, hz, l, c2, T, hA int32
	var hB, c3, hC, hD, hE, hF, w, c4, aH, hG, hH, c5, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, hQ, ae, c6, c7, c8, bc, hR, c9, hS, U, aI, da int32
	var bd, g, hT, hU, be, db, dc, dd, aJ, H, I, hV, hW, bf, de, df int32
	var dg, hX, dh, hY, hZ, di, h0, dj, bg, bh, bi, bj, p, x, y, z int32
	var V, h1, h2, bk, dk, dl, dm, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, dn, do, W, dp, dq int32
	var dr, ds, dt, io, ip, bl, du, dv, dw, iq, ir, af, bm, dx, dy, dz int32
	var dA, bn, dB, dC, is, ag, bo, dD, dE, dF, dG, bp, dH, dI, it, ah int32
	var bq, dJ, dK, dL, dM, br, dN, dO, iu, ai, bs, dP, dQ, dR, dS, bt int32
	var dT, dU, iv, aj, bu, dV, dW, dX, dY, bv, dZ, d0, iw, ak, bw, d1 int32
	var d2, d3, d4, bx, d5, d6, ix, iy, iz, d7, aK, aL, al, X, am, d8 int32
	var d9, ea, by, eb, ec, ed, ee, an, iA, ef, iB, J, aM, eg, bz, K int32
	var iC, iD, iE, iF, eh, iG, ei, ej, iH, ek, el, bA, bB, em, iI, bC int32
	var en, eo, ep, eq, er, es, q, r, et, iJ, eu, iK, ev, iL, ew, iM int32
	var ex, iN, ey, iO, ez, iP, eA, iQ, bD, eB, bE, iR, eC, bF, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, aN, i5, i6, aO, i7 int32
	var i8 int32
	var eD, i9, L, aP, ao, eE, eF, eG, eH, eI, eJ, ja, N, bG, aQ, ap float64
	var eK, eL, eM, eN, eO, eP, A, O, eQ, jb, d, eR float64
	var eS, eT, eU, aq, bH, ar, bI, eV, bJ, jc, eW, eX, eY, B, eZ, e0 int64
	var e1, jd, je, aR, e2, aS, e3, aT, e4, aU, e5, aV, e6, aW, e7, aX int64
	var e8, e9, bK, bL, jf int64
	var jg float32
	bM = 0
	eD = float64(0)
	fa = m.G0
	b = fa - 176
	m.G0 = b
	fb = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(fb-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fc
	bN = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if bN != 0 {
		e = bN
		goto m
	}
	P = 0
	fd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd-16))))
	if fe&8 != 0 {
		t = P
		goto d
	}
	eS = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if eS&-4294967296 == -515396075520 {
		t = P
		goto d
	}
	bO = base.I32_wrap_i64(eS)
	if bO == 0 {
		t = P
		goto d
	}
	eT = *(*int64)(unsafe.Add(a, uint32(bO+40)))
	if base.B2i32(eT&8 == 0) == 0 {
		goto O
	}
	if eT&16 == 0 {
		t = P
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if ff != 0 {
		t = P
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if fg != 0 {
		t = P
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if fh != 0 {
		t = 1
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	t = base.B2i32(fi != 0)
d:
	bP = t
P:
	if bP != 0 {
		goto Q
	}
	as = 0
	fj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj-16))))
	if fk&8 == as {
		e = as
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	fl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fn != 25489056 {
		e = as
		goto m
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if fo == 0 {
		e = as
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fp)+8))))
	fr = *(*int32)(unsafe.Add(a, uint32(j+32)))
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	Y = *(*int32)(unsafe.Add(a, uint32(ft)))
	if base.B2i32(uint32(Y) < 25493792)|base.B2i32(25494656 <= uint32(Y)) != 0 {
		goto R
	}
	bR = 25494368
	if uint32(Y) < uint32(bR) {
		goto S
	}
	bS = bR
T:
	if uint32(Y) < 25494080 {
		goto U
	}
	bT = bS
V:
	aY = base.I32_div_s(Y-bT, int32(24))
	if base.B2i32(14 < uint32(aY))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aY)%32))&1 == 0) != 0 {
		goto W
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[7])))
	bU = fu
X:
	fv = base.I32_div_u_s(fq-fr, bU)
	e = fv
m:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if at != 0 {
		goto Y
	}
	n = e
	i = bM
k:
	aZ = b + 36
	b8 = n - i
	if uint32(b8) <= uint32(n) {
		goto Z
	}
	C = 0
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fC = *(*int32)(unsafe.Add(a, uint32(ac)+1072))
	if fC != 0 {
		av = ac
		aw = ab
		goto q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ab)))
	b9 = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(fE+4)))
	cb = int32(uint32(ca) >> 25)
	if 3254779904 <= uint32(ca) {
		goto ab
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+56)))
	cc = *(*int32)(unsafe.Add(a, uint32(fG+cb<<3)+4))
	if cc == 0 {
		av = ac
		aw = ab
		goto q
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if fH != cc {
		av = ac
		aw = ab
		goto q
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[4])))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+236))
	m.StepsLeft = c - 1
	Fn6986(m, b+96, ab, fK)
	a = m.M
	c = m.StepsLeft
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if fL == 0 {
		goto ac
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = fM
	aw = fN
q:
	fO = *(*int32)(unsafe.Add(a, uint32(aw)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cd = *(*int32)(unsafe.Add(a, uint32(fQ+4)))
	ax = int32(uint32(cd) >> 25)
	if 3254779904 <= uint32(cd) {
		goto ad
	}
	a0 = av + 72
	fR = *(*int32)(unsafe.Add(a, uint32(a0)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+56)))
	ce = *(*int32)(unsafe.Add(a, uint32(fS+ax<<3)))
	if ce != 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	fU = Fn6632(m, l0, a0, ax, 1)
	a = m.M
	c = m.StepsLeft
	if fU == 0 {
		goto af
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a0)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW+56)))
	cf = *(*int32)(unsafe.Add(a, uint32(fX+ax<<3)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	if cf == 0 {
		cY = cg
		goto C
	}
	ch = b + 60
ag:
	m.StepsLeft = c - 1
	ay = Fn6881(m, l0, aZ, ch, 3519)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fY
	if ay == 0 {
		goto ah
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fZ == ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b + 40
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358400
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -506806140923
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f1
	A = base.F64_convert_i32_u(C)
	if C < ci {
		goto aj
	}
	eV = base.I64_extend_i32_u(C) | -541165879296
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eV
	bJ = base.I64_extend_i32_u(ay) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f2
	m.StepsLeft = c - 1
	f3 = Fn5158(m, l0, b+96, 0)
	a = m.M
	c = m.StepsLeft
	if f3 != 0 {
		goto al
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358400
	gt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
am:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	G = 0
h:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cZ = hx
	c0 = G
	c1 = hy
an:
	*(*int32)(unsafe.Add(a, uint32(c1))) = cZ
	bb = c0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	hz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hz
	if bb != 0 {
		goto ap
	}
aq:
	aN = 0
r:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i6
	aO = aN
s:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i8
	m.G0 = b + 176
	m.StepsLeft = c
	return aO
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(bY)))
	bH = aq & -4294967296
	if bH == -523986010112 {
		au = at
		u = 0
		goto t
	}
	if bH == -541165879296 {
		goto ar
	}
	if uint64(aq) < 18446743528248705024 {
		goto as
	}
	if bH != -489626271744 {
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq))))
	if b2&2048 == 0 {
		goto D
	}
	ao = base.F64_convert_i32_u(int32(uint32(b2) >> 16))
u:
	eE = base.F64_convert_i32_u(e)
	if base.F64_lt(eE, ao) != 0 {
		goto at
	}
	eF = ao
au:
	eJ = eF
av:
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = fA
	u = base.I32_trunc_sat_f64_u(eJ)
t:
	if uint32(au) < 2 {
		n = e
		i = u
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	bI = ar & -4294967296
	if bI == -523986010112 {
		n = e
		i = u
		goto k
	}
	if bI == -541165879296 {
		goto aw
	}
	if uint64(ar) < 18446743528248705024 {
		goto ax
	}
	if bI != -489626271744 {
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar))))
	if b7&2048 == 0 {
		goto E
	}
	ap = base.F64_convert_i32_u(int32(uint32(b7) >> 16))
v:
	eK = base.F64_convert_i32_u(e)
	if base.F64_lt(eK, ap) != 0 {
		goto ay
	}
	eL = ap
az:
	eP = eL
aA:
	n = base.I32_trunc_sat_f64_u(eP)
	i = u
	goto k
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fw = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw-16))))
	if fx&8 != 0 {
		goto w
	}
	eU = *(*int64)(unsafe.Add(a, uint32(bV+16)))
	if eU&-4294967296 == -515396075520 {
		goto w
	}
	bW = base.I32_wrap_i64(eU)
	if bW == 0 {
		goto w
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bW+40))))
	if fy&8 != 0 {
		bX = 602
		goto aB
	}
w:
	bX = 605
aB:
	m.StepsLeft = c - 1
	Fn11038(m, l0, bX, 0, 1)
	a = m.M
	c = m.StepsLeft
	aO = 0
	goto s
O:
	bP = 1
	goto P
W:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bU = 1
	goto X
S:
	bS = 25494080
	goto T
U:
	bT = 25493792
	goto V
ar:
	Z = base.I32_wrap_i64(aq)
	if 0 <= Z {
		goto aC
	}
	b0 = 0
	if uint32(b0-Z) <= uint32(e) {
		goto aD
	}
	b1 = b0
aE:
	au = at
	u = b1
	goto t
aC:
	if uint32(e) < uint32(Z) {
		goto aF
	}
	bZ = Z
aG:
	au = at
	u = bZ
	goto t
aF:
	bZ = e
	goto aG
aD:
	b1 = Z + e
	goto aE
aH:
	eG = float64(0)
	eH = base.F64_add(aP, base.F64_convert_i32_u(e))
	if base.F64_lt(eH, eG) != 0 {
		goto aI
	}
	eI = eH
aJ:
	eJ = eI
	goto av
aK:
	aO = 0
	goto s
as:
	L = base.F64_reinterpret_i64(aq)
aL:
	if base.F64_eq(L, float64(0)) != 0 {
		ao = eD
		goto u
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(L)&9223372036854775807) {
		goto aM
	}
	aP = base.F64_add(base.F64_trunc(L), float64(0))
aN:
	if base.F64_ge(aP, float64(0)) == 0 {
		goto aH
	}
	ao = aP
	goto u
D:
	m.StepsLeft = c - 1
	fz = Fn1672(m, l0, bY, b+96)
	a = m.M
	c = m.StepsLeft
	if fz == 0 {
		goto aK
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	L = i9
	goto aL
aM:
	if base.F64_eq(L, L) != 0 {
		aP = L
		goto aN
	}
	ao = eD
	goto u
at:
	eF = eE
	goto au
aI:
	eI = eG
	goto aJ
aw:
	aa = base.I32_wrap_i64(ar)
	if 0 <= aa {
		goto aO
	}
	b5 = 0
	if uint32(b5-aa) <= uint32(e) {
		goto aP
	}
	b6 = b5
aQ:
	n = b6
	i = u
	goto k
aO:
	if uint32(e) < uint32(aa) {
		goto aR
	}
	b4 = aa
aS:
	n = b4
	i = u
	goto k
aR:
	b4 = e
	goto aS
aP:
	b6 = aa + e
	goto aQ
aT:
	eM = float64(0)
	eN = base.F64_add(aQ, base.F64_convert_i32_u(e))
	if base.F64_lt(eN, eM) != 0 {
		goto aU
	}
	eO = eN
aV:
	eP = eO
	goto aA
aW:
	aO = 0
	goto s
ax:
	N = base.F64_reinterpret_i64(ar)
aX:
	bG = float64(0)
	if base.F64_eq(N, bG) != 0 {
		ap = bG
		goto v
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(N)&9223372036854775807) {
		goto aY
	}
	aQ = base.F64_add(base.F64_trunc(N), float64(0))
aZ:
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto aT
	}
	ap = aQ
	goto v
E:
	m.StepsLeft = c - 1
	fB = Fn1672(m, l0, b3+8, b+96)
	a = m.M
	c = m.StepsLeft
	if fB == 0 {
		goto aW
	}
	ja = *(*float64)(unsafe.Add(a, uint32(b)+96))
	N = ja
	goto aX
aY:
	if base.F64_eq(N, N) != 0 {
		aQ = N
		goto aZ
	}
	ap = bG
	goto v
ay:
	eL = eK
	goto az
aU:
	eO = eM
	goto aV
Z:
	C = b8
	goto aa
C:
	cZ = cY
	c0 = 0
	c1 = h
	goto an
F:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ct = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ct != 0 {
		R = ct
		goto l
	}
	Q = 0
	gC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC-16))))
	if gD&8 != 0 {
		v = Q
		goto e
	}
	eW = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if eW&-4294967296 == -515396075520 {
		v = Q
		goto e
	}
	cu = base.I32_wrap_i64(eW)
	if cu == 0 {
		v = Q
		goto e
	}
	eX = *(*int64)(unsafe.Add(a, uint32(cu+40)))
	if base.B2i32(eX&8 == 0) == 0 {
		goto a1
	}
	if eX&16 == 0 {
		v = Q
		goto e
	}
	gE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if gE != 0 {
		v = Q
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if gF != 0 {
		v = Q
		goto e
	}
	gG = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if gG != 0 {
		v = 1
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	v = base.B2i32(gH != 0)
e:
	cv = v
a2:
	gI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI-16)))
	cw = gJ & 8
	if cv == 0 {
		goto a3
	}
	if cw != 0 {
		goto x
	}
	eY = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if eY&-4294967296 == -515396075520 {
		goto x
	}
	cC = base.I32_wrap_i64(eY)
	if cC == 0 {
		goto x
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cC+40))))
	if gV&8 != 0 {
		cD = 602
		goto a4
	}
x:
	cD = 605
a4:
	m.StepsLeft = c - 1
	Fn11038(m, l0, cD, 0, 1)
	a = m.M
	c = m.StepsLeft
H:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	G = 0
	goto h
ad:
	gA = m.G0
	aA = gA - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	m.StepsLeft = c - 1
	gB = Fn10873(m, 8584077, aA)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = gB
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = c - 1
	gz = Fn6330(m, l0, aZ, C)
	a = m.M
	c = m.StepsLeft
	bb = gz
	goto ao
ab:
	gx = m.G0
	az = gx - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(az))) = cb
	m.StepsLeft = c - 1
	gy = Fn10873(m, 8584077, az)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = gy
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fT
	ch = b + 60
	goto ag
af:
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 52
	cY = fV
	goto C
ah:
	G = 0
	goto h
ai:
	m.StepsLeft = c - 1
	f0 = Fn6330(m, l0, aZ, C)
	a = m.M
	c = m.StepsLeft
	G = f0
	goto h
aj:
	eV = base.I64_reinterpret_f64(A)
	goto ak
al:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jc = *(*int64)(unsafe.Add(a, uint32(f4-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+172)) = uint32(jc)
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358400
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	ck = *(*int32)(unsafe.Add(a, uint32(ga)))
	if base.B2i32(uint32(ck) < 25493792)|base.B2i32(25494656 <= uint32(ck)) == 0 {
		goto a5
	}
	s = a1
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+4)))
	if gb&48 != 0 {
		goto a7
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if gc != 25437567 {
		goto a8
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+672))
	gf = *(*int32)(unsafe.Add(a, uint32(cl)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if ge == gg {
		goto a9
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+9)))
	if gh != 0 {
		D = 0
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if k == 0 {
		D = k
		goto i
	}
	a2 = k & -1048576
	gi = *(*int32)(unsafe.Add(a, uint32(a2)))
	if gi != 0 {
		D = k
		goto i
	}
	cn = a2 - -64
	gj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cn+int32(uint32(k)>>6)&16380-256)))))
	co = int32(uint32(k) >> 3)
	if int32(uint32(gj)>>(uint(co)%32))&1 != 0 {
		D = k
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp)+8))))
	if gk != 0 {
		goto ba
	}
	gl = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if gl == 1 {
		D = k
		goto i
	}
	cq = 1
	cr = co&131071 + cq
	gm = 0
	gn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cn+int32(uint32(cr)>>3)&32764-256)))))
	if int32(uint32(gn)>>(uint(cr)%32))&cq == gm {
		D = k
		goto i
	}
	m.StepsLeft = c - 1
	Fn3593(m, k)
	a = m.M
	c = m.StepsLeft
	D = k
i:
	o = D
n:
	if o != 0 {
		goto bb
	}
bc:
	if o == 0 {
		goto I
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cs = *(*int32)(unsafe.Add(a, uint32(gq)))
	if uint32(cs) < 25493792 {
		goto I
	}
	if uint32(cs) < 25494656 {
		f = o
		goto G
	}
I:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 621, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto am
a5:
	f = a1
	goto G
a7:
	o = s
	goto n
a8:
	o = s
	goto n
a9:
	o = s
	goto n
ba:
	m.StepsLeft = c - 1
	Fn3537(m, k)
	a = m.M
	c = m.StepsLeft
	o = k
	goto n
bb:
	if s != o {
		s = o
		goto a6
	}
	goto bc
bd:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	aF = *(*int32)(unsafe.Add(a, uint32(hq)))
	cP = 25494368
	if uint32(aF) < uint32(cP) {
		goto be
	}
	cQ = cP
bf:
	if uint32(aF) < 25494080 {
		goto bg
	}
	cR = cQ
bh:
	ba = base.I32_div_s(aF-cR, int32(24))
	if base.B2i32(14 < uint32(ba))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ba)%32))&1 == 0) != 0 {
		goto a0
	}
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	aG = *(*int32)(unsafe.Add(a, uint32(hs)))
	cS = 25494368
	if uint32(aG) < uint32(cS) {
		goto bi
	}
	cT = cS
bj:
	if uint32(aG) < 25494080 {
		goto bk
	}
	cU = cT
bl:
	cV = base.I32_div_s(aG-cU, int32(24))
	if 14 < uint32(cV) {
		goto F
	}
	cW = int32(base.Ui32(int32(1536)) >> (uint(ba) % 32))
	cX = int32(1) << (uint(cV) % 32)
	if cX&27135 == 0 {
		goto bm
	}
	if cW&1 == 0 {
		G = f
		goto h
	}
bn:
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	hu = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ht
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b+16, 1)
	a = m.M
	c = m.StepsLeft
	G = 0
	goto h
l:
	gW = *(*int32)(unsafe.Add(a, uint32(f)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	cE = *(*int32)(unsafe.Add(a, uint32(gX)))
	if base.B2i32(uint32(cE) < 25494080)|base.B2i32(25494368 <= uint32(cE)) == 0 {
		goto bo
	}
	if uint32(C) <= uint32(R) {
		goto bd
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	aC = b + 96
	a4 = 0
	gY = m.G0
	E = gY - 16
	m.G0 = E
	if base.B2i32(base.F64_ge(A, float64(-2.147483648e+09)) == a4)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(A)&9223372036854775807))|(base.B2i32(base.F64_le(A, float64(2.147483647e+09)) == a4)|base.F64_ne(A, base.F64_trunc(A))) == a4 {
		goto bp
	}
	g3 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if g3&1 != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	g4 = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if g4 == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[8])) = 6
	*(*int64)(unsafe.Add(a, _consts[9])) = 94489280506
	g5 = 101
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(g5)
	*(*int32)(unsafe.Add(a, _consts[11])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[12])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[13])) = 9
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
J:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aC
	m.StepsLeft = c - 1
	Fn10886(m, A, E+4)
	a = m.M
	c = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(g6+g7))) = uint8(g8)
bq:
	m.G0 = E + 16
	S = b - -64
	O = base.F64_convert_i32_u(R)
	a7 = 0
	g9 = m.G0
	F = g9 - 16
	m.G0 = F
	if base.B2i32(base.F64_ge(O, float64(-2.147483648e+09)) == a7)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(O)&9223372036854775807))|(base.B2i32(base.F64_le(O, float64(2.147483647e+09)) == a7)|base.F64_ne(O, base.F64_trunc(O))) == a7 {
		goto br
	}
	he = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if he&1 != 0 {
		goto K
	}
	m.StepsLeft = c - 1
	hf = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if hf == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[8])) = 6
	*(*int64)(unsafe.Add(a, _consts[9])) = 94489280506
	hg = 101
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(hg)
	*(*int32)(unsafe.Add(a, _consts[11])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[12])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[13])) = 9
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
K:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = S
	m.StepsLeft = c - 1
	Fn10886(m, O, F+4)
	a = m.M
	c = m.StepsLeft
	hh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(hh+hi))) = uint8(hj)
bs:
	m.G0 = F + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	m.StepsLeft = c - 1
	Fn11038(m, l0, 622, b, 1)
	a = m.M
	c = m.StepsLeft
	goto H
a1:
	cv = 1
	goto a2
a3:
	aB = 0
	if cw == aB {
		R = aB
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f+16)))
	gK = *(*int32)(unsafe.Add(a, uint32(cx)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if gM != 25489056 {
		R = aB
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if gN == 0 {
		R = aB
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cx+16)))
	gP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gO)+8))))
	gQ = *(*int32)(unsafe.Add(a, uint32(f+32)))
	gR = *(*int32)(unsafe.Add(a, uint32(f)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ad = *(*int32)(unsafe.Add(a, uint32(gS)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto bt
	}
	cy = 25494368
	if uint32(ad) < uint32(cy) {
		goto bu
	}
	cz = cy
bv:
	if uint32(ad) < 25494080 {
		goto bw
	}
	cA = cz
bx:
	a3 = base.I32_div_s(ad-cA, int32(24))
	if base.B2i32(14 < uint32(a3))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a3)%32))&1 == 0) != 0 {
		goto by
	}
	gT = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[7])))
	cB = gT
bz:
	gU = base.I32_div_u_s(gP-gQ, cB)
	R = gU
	goto l
by:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cB = 1
	goto bz
bu:
	cz = 25494080
	goto bv
bw:
	cA = 25493792
	goto bx
bo:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 603, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto H
bp:
	cF = b + 127
	a5 = base.I32_trunc_sat_f64_s(A)
	if 0 <= a5 {
		goto bA
	}
	gZ = 45
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(gZ)
	aD = 0 - a5
	a6 = b + 97
bB:
	cG = cF - a6
	if cG <= 9 {
		goto bC
	}
bD:
	m.StepsLeft = c - 1
	g1 = Fn622(m, a6, aD)
	a = m.M
	c = m.StepsLeft
	cJ = g1
bE:
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(g2)
	goto bq
bA:
	aD = a5
	a6 = aC
	goto bB
bC:
	cH = 1
	cI = int32(uint32((32-base.I32_clz(aD|cH))*1233) >> 12)
	g0 = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[15])))
	if cG < cI-base.B2i32(uint32(aD) < uint32(g0))+cH {
		cJ = cF
		goto bE
	}
	goto bD
br:
	cK = S + 31
	a8 = base.I32_trunc_sat_f64_s(O)
	if 0 <= a8 {
		goto bF
	}
	ha = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ha)
	aE = 0 - a8
	a9 = S + 1
bG:
	cL = cK - a9
	if cL <= 9 {
		goto bH
	}
bI:
	m.StepsLeft = c - 1
	hc = Fn622(m, a9, aE)
	a = m.M
	c = m.StepsLeft
	cO = hc
bJ:
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(hd)
	goto bs
bF:
	aE = a8
	a9 = S
	goto bG
bH:
	cM = 1
	cN = int32(uint32((32-base.I32_clz(aE|cM))*1233) >> 12)
	hb = *(*int32)(unsafe.Add(a, uint32(cN<<2)+uint32(_consts[15])))
	if cL < cN-base.B2i32(uint32(aE) < uint32(hb))+cM {
		cO = cK
		goto bJ
	}
	goto bI
be:
	cQ = 25494080
	goto bf
bg:
	cR = 25493792
	goto bh
bi:
	cT = 25494080
	goto bj
bk:
	cU = 25493792
	goto bl
bm:
	if cX&1536 == 0 {
		goto F
	}
	if cW&1 == 0 {
		goto bn
	}
	G = f
	goto h
ap:
	if uint32(n) <= uint32(i) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c2 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if c2 != 0 {
		U = c2
		goto o
	}
	T = 0
	hA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA-16))))
	if hB&8 != 0 {
		w = T
		goto g
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if eZ&-4294967296 == -515396075520 {
		w = T
		goto g
	}
	c3 = base.I32_wrap_i64(eZ)
	if c3 == 0 {
		w = T
		goto g
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(c3+40)))
	if base.B2i32(e0&8 == 0) == 0 {
		goto bK
	}
	if e0&16 == 0 {
		w = T
		goto g
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if hC != 0 {
		w = T
		goto g
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if hD != 0 {
		w = T
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if hE != 0 {
		w = 1
		goto g
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	w = base.B2i32(hF != 0)
g:
	c4 = w
bL:
	if c4 != 0 {
		goto bM
	}
	aH = 0
	hG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG-16))))
	if hH&8 == aH {
		U = aH
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	hI = *(*int32)(unsafe.Add(a, uint32(c5)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if hK != 25489056 {
		U = aH
		goto o
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if hL == 0 {
		U = aH
		goto o
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c5+16)))
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hM)+8))))
	hO = *(*int32)(unsafe.Add(a, uint32(l+32)))
	hP = *(*int32)(unsafe.Add(a, uint32(l)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	ae = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if base.B2i32(uint32(ae) < 25493792)|base.B2i32(25494656 <= uint32(ae)) != 0 {
		goto bN
	}
	c6 = 25494368
	if uint32(ae) < uint32(c6) {
		goto bO
	}
	c7 = c6
bP:
	if uint32(ae) < 25494080 {
		goto bQ
	}
	c8 = c7
bR:
	bc = base.I32_div_s(ae-c8, int32(24))
	if base.B2i32(14 < uint32(bc))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bc)%32))&1 == 0) != 0 {
		goto bS
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[7])))
	c9 = hR
bT:
	hS = base.I32_div_u_s(hN-hO, c9)
	U = hS
o:
	if uint32(U) < uint32(n) {
		goto bU
	}
	aI = n
bV:
	if uint32(aI) <= uint32(i) {
		goto f
	}
	da = aI - i
	if uint32(da) <= uint32(aI) {
		goto bW
	}
	bd = 0
bX:
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	be = *(*int32)(unsafe.Add(a, uint32(hU)))
	db = 25494368
	if uint32(be) < uint32(db) {
		goto bY
	}
	dc = db
bZ:
	if uint32(be) < 25494080 {
		goto b0
	}
	dd = dc
b1:
	aJ = be - dd
	H = base.I32_div_s(aJ, int32(24))
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hV = *(*int32)(unsafe.Add(a, uint32(I)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	bf = *(*int32)(unsafe.Add(a, uint32(hW)))
	de = 25494368
	if uint32(bf) < uint32(de) {
		goto b2
	}
	df = de
b3:
	if uint32(bf) < 25494080 {
		goto b4
	}
	dg = df
b5:
	hX = base.I32_div_s(bf-dg, int32(24))
	switch hX {
	case 0, 1:
		goto b6
	case 2, 3:
		goto b7
	case 4, 5:
		goto b8
	case 6:
		goto b9
	case 7:
		goto ca
	case 8:
		goto cb
	case 9, 10:
		goto cc
	case 11:
		goto cd
	default:
	}
c:
	bg = 0
	bh = i << 2
	bi = i << 3
	bj = i << 1
	p = I + 40
	x = bg
	y = bg
	z = bg
	V = bM
	eQ = float64(0)
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(g)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	bk = *(*int32)(unsafe.Add(a, uint32(h2)))
	dk = 25494368
	if uint32(bk) < uint32(dk) {
		goto cf
	}
	dl = dk
cg:
	if uint32(bk) < 25494080 {
		goto ch
	}
	dm = dl
ci:
	h3 = base.I32_div_s(bk-dm, int32(24))
	switch h3 {
	case 0:
		goto cj
	case 1:
		goto ck
	case 2:
		goto cl
	case 3:
		goto cm
	case 4:
		goto cn
	case 5:
		goto co
	case 6:
		goto cp
	case 7:
		goto cq
	case 8:
		goto cr
	case 9:
		goto cs
	case 10:
		goto ct
	case 11:
		goto cu
	default:
		d = eQ
	}
a:
	io = *(*int32)(unsafe.Add(a, uint32(I)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	bl = *(*int32)(unsafe.Add(a, uint32(ip)))
	du = 25494368
	if uint32(bl) < uint32(du) {
		goto cv
	}
	dv = du
cw:
	if uint32(bl) < 25494080 {
		goto cx
	}
	dw = dv
cy:
	iq = base.I32_div_s(bl-dw, int32(24))
	switch iq {
	case 0:
		goto cz
	case 1:
		goto cA
	case 2:
		goto cB
	case 3:
		goto cC
	case 4:
		goto cD
	case 5:
		goto cE
	case 6:
		goto cF
	case 7:
		goto cG
	case 8:
		goto cH
	case 9:
		goto cI
	case 10:
		goto cJ
	case 11:
		goto cK
	default:
	}
b:
	ef = z + 1
	if bd != ef {
		x = x + 4
		y = y + 2
		z = ef
		V = V + 8
		eQ = d
		goto ce
	}
f:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bE != 0 {
		goto cL
	}
	eC = 0
cM:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iS = *(*int32)(unsafe.Add(a, uint32(bF)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	if eC == iV {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = c - 1
	iZ = Fn6436(m, iY, l0, b+72)
	a = m.M
	c = m.StepsLeft
	if iZ != 0 {
		goto cO
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4
	goto aq
j:
	e8 = *(*int64)(unsafe.Add(a, uint32(I+40)))
	if e8&-4294967296 != -523986010112 {
		goto cP
	}
	aM = 0
cQ:
	e9 = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if e9&-4294967296 != -523986010112 {
		goto cR
	}
	eg = 0
cS:
	bz = int32(int64(i<<(uint(J)%32)) + int64(eg))
	K = bd << (uint(J) % 32)
	bK = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bK&-4294967296 != -498216206336 {
		goto L
	}
	bL = *(*int64)(unsafe.Add(a, uint32(I+16)))
	if bL&-4294967296 != -498216206336 {
		goto L
	}
	iC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC-16))))
	if iD&8 == 0 {
		goto M
	}
	iE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE-16))))
	if iF&8 == 0 {
		goto M
	}
	eh = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bK)+16)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if iG != 0 {
		goto cT
	}
	ei = 24
cU:
	ej = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)+16)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if iH != 0 {
		goto cV
	}
	ek = 24
cW:
	if eh+ei == ej+ek {
		goto y
	}
N:
	if K == 0 {
		goto f
	}
	base.MemoryCopy(m, aM, bz, K)
	goto f
z:
	iB = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[16])))
	J = iB
	goto j
b7:
	if H&-2 == 2 {
		goto z
	}
	goto c
cc:
	if 1 < uint32(H-9) {
		goto c
	}
	goto z
ca:
	if aJ != 168 {
		goto c
	}
	J = 3
	goto j
b9:
	if aJ != 144 {
		goto c
	}
	J = 2
	goto j
cd:
	if aJ != 264 {
		goto c
	}
	J = 1
	goto j
b8:
	if H&-2 == 4 {
		goto z
	}
	goto c
cb:
	switch H - 1 {
	case 0, 7:
		J = 0
		goto j
	default:
		goto c
	}
b6:
	if base.B2i32(int32(1)<<(uint(H)%32)&259 == 0)|base.B2i32(8 < uint32(H)) != 0 {
		goto c
	}
	J = 0
	goto j
bM:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hY = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY-16))))
	if hZ&8 != 0 {
		goto A
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(dh+16)))
	if e1&-4294967296 == -515396075520 {
		goto A
	}
	di = base.I32_wrap_i64(e1)
	if di == 0 {
		goto A
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(di+40))))
	if h0&8 != 0 {
		dj = 602
		goto cX
	}
A:
	dj = 605
cX:
	m.StepsLeft = c - 1
	Fn11038(m, l0, dj, 0, 1)
	a = m.M
	c = m.StepsLeft
	aN = 0
	goto r
bK:
	c4 = 1
	goto bL
bS:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	c9 = 1
	goto bT
bO:
	c7 = 25494080
	goto bP
bQ:
	c8 = 25493792
	goto bR
bU:
	aI = U
	goto bV
bW:
	bd = da
	goto bX
bY:
	dc = 25494080
	goto bZ
b0:
	dd = 25493792
	goto b1
b2:
	df = 25494080
	goto b3
b4:
	dg = 25493792
	goto b5
cu:
	in = *(*int32)(unsafe.Add(a, uint32(g+40)))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(in+bj+y))))
	do = dn << 16 & -2147483648
	W = dn & 32767
	if W != 0 {
		goto cY
	}
	dt = do
cZ:
	d = base.F64_reinterpret_i64(base.I64_extend_i32_u(dt) << 32)
	goto a
ct:
	im = *(*int32)(unsafe.Add(a, uint32(g+40)))
	je = *(*int64)(unsafe.Add(a, uint32(im+bi+V)))
	d = base.F64_convert_i64_u(je)
	goto a
cs:
	il = *(*int32)(unsafe.Add(a, uint32(g+40)))
	jd = *(*int64)(unsafe.Add(a, uint32(il+bi+V)))
	d = base.F64_convert_i64_s(jd)
	goto a
cr:
	ij = *(*int32)(unsafe.Add(a, uint32(g+40)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij+i+z))))
	d = base.F64_convert_i32_u(ik)
	goto a
cq:
	ii = *(*int32)(unsafe.Add(a, uint32(g+40)))
	jb = *(*float64)(unsafe.Add(a, uint32(ii+bi+V)))
	d = jb
	goto a
cp:
	ih = *(*int32)(unsafe.Add(a, uint32(g+40)))
	jg = *(*float32)(unsafe.Add(a, uint32(ih+bh+x)))
	d = base.F64_promote_f32(jg)
	goto a
co:
	ie = *(*int32)(unsafe.Add(a, uint32(g+40)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie+bh+x)))
	d = base.F64_convert_i32_u(ig)
	goto a
cn:
	ic = *(*int32)(unsafe.Add(a, uint32(g+40)))
	id = *(*int32)(unsafe.Add(a, uint32(ic+bh+x)))
	d = base.F64_convert_i32_s(id)
	goto a
cm:
	ia = *(*int32)(unsafe.Add(a, uint32(g+40)))
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(ia+bj+y))))
	d = base.F64_convert_i32_u(ib)
	goto a
cl:
	h8 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	h9 = int32(*(*int16)(unsafe.Add(a, uint32(h8+bj+y))))
	d = base.F64_convert_i32_s(h9)
	goto a
ck:
	h6 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6+i+z))))
	d = base.F64_convert_i32_u(h7)
	goto a
cj:
	h4 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(h4+i+z))))
	d = base.F64_convert_i32_s(h5)
	goto a
cf:
	dl = 25494080
	goto cg
ch:
	dm = 25493792
	goto ci
cY:
	dp = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(W)))%32)) | int64(do))
	if uint32(W) <= 1023 {
		goto c0
	}
	dr = W
	ds = dp
c1:
	dt = ds + dr<<10
	goto cZ
c0:
	dq = base.I32_clz(W) - 21
	dr = W << (uint(dq) % 32)
	ds = dp - dq<<20
	goto c1
cK:
	aX = base.I64_reinterpret_f64(d)
	al = base.I32_wrap_i64(int64(uint64(aX)>>48)) & 32768
	X = base.I32_wrap_i64(int64(uint64(aX) >> 32))
	am = X & 2147483647
	if 2146435072 <= uint32(am) {
		goto c2
	}
	if 1089470464 <= uint32(am) {
		goto c3
	}
	d9 = base.I32_wrap_i64(aX)
	if 1058013184 <= uint32(am) {
		goto c4
	}
	if uint32(am) < 1046478848 {
		an = al
		goto p
	}
	by = X&1048575 | 1048576
	eb = int32(uint32(am) >> 20)
	ec = 1018 - eb
	ed = int32(uint32(by) >> (uint(1019-eb) % 32))
	ee = -1
	an = int32(uint32(by)>>(uint(ec)%32))&(ed|base.B2i32(by&int32(int64(ee<<(uint(ec)%32))^int64(ee))|d9 != 0))&1 + (al | ed)
p:
	iA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*uint16)(unsafe.Add(a, uint32(iA+y))) = uint16(an)
	goto b
cJ:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8587150
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8587190
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	iz = *(*int32)(unsafe.Add(a, uint32(p)))
	d7 = 0
	if base.F64_gt(d, float64(0)) == d7 {
		aL = d7
		goto B
	}
	if base.F64_ge(d, float64(255)) != 0 {
		aL = 255
		goto B
	}
	aK = base.I32_trunc_sat_f64_u(d)
	eR = base.F64_sub(d, base.F64_convert_i32_u(aK))
	if base.F64_eq(eR, float64(0.5)) != 0 {
		goto c5
	}
	aL = base.F64_gt(eR, float64(0.5)) + aK
B:
	*(*uint8)(unsafe.Add(a, uint32(iz+z))) = uint8(aL)
	goto b
cG:
	iy = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(iy+V))) = d
	goto b
cF:
	ix = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float32)(unsafe.Add(a, uint32(ix+x))) = base.F32_demote_f64(d)
	goto b
cE:
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = base.I64_reinterpret_f64(d)
	ak = base.I32_wrap_i64(int64(uint64(aW)>>52)) & 2047
	if base.B2i32(uint32(ak) < 1023)|base.B2i32(1106 < uint32(ak)) != 0 {
		goto c6
	}
	bw = (ak - 1023) & 65535
	d1 = 52
	if 1076 <= uint32(ak) {
		goto c7
	}
	e7 = int64(uint64(aW) >> (uint(base.I64_extend_i32_u(d1-bw)) % 64))
c8:
	d2 = base.I32_wrap_i64(e7)
	d3 = 1
	d4 = d3 << (uint(bw) % 32)
	if uint32(ak) < 1055 {
		goto c9
	}
	bx = d2
da:
	if aW < 0 {
		goto db
	}
	d5 = bx
dc:
	d6 = d5
dd:
	*(*int32)(unsafe.Add(a, uint32(iw+x))) = d6
	goto b
cD:
	iv = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = base.I64_reinterpret_f64(d)
	aj = base.I32_wrap_i64(int64(uint64(aV)>>52)) & 2047
	if base.B2i32(uint32(aj) < 1023)|base.B2i32(1106 < uint32(aj)) != 0 {
		goto de
	}
	bu = (aj - 1023) & 65535
	dV = 52
	if 1076 <= uint32(aj) {
		goto df
	}
	e6 = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(dV-bu)) % 64))
dg:
	dW = base.I32_wrap_i64(e6)
	dX = 1
	dY = dX << (uint(bu) % 32)
	if uint32(aj) < 1055 {
		goto dh
	}
	bv = dW
di:
	if aV < 0 {
		goto dj
	}
	dZ = bv
dk:
	d0 = dZ
dl:
	*(*int32)(unsafe.Add(a, uint32(iv+x))) = d0
	goto b
cC:
	iu = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = base.I64_reinterpret_f64(d)
	ai = base.I32_wrap_i64(int64(uint64(aU)>>52)) & 2047
	if base.B2i32(uint32(ai) < 1023)|base.B2i32(1090 < uint32(ai)) != 0 {
		goto dm
	}
	bs = (ai - 1023) & 65535
	dP = 52
	if 1076 <= uint32(ai) {
		goto dn
	}
	e5 = int64(uint64(aU) >> (uint(base.I64_extend_i32_u(dP-bs)) % 64))
do:
	dQ = base.I32_wrap_i64(e5)
	dR = 1
	dS = dR << (uint(bs) % 32)
	if uint32(ai) < 1039 {
		goto dp
	}
	bt = dQ
dq:
	if aU < 0 {
		goto dr
	}
	dT = bt
ds:
	dU = dT
dt:
	*(*uint16)(unsafe.Add(a, uint32(iu+y))) = uint16(dU)
	goto b
cB:
	it = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = base.I64_reinterpret_f64(d)
	ah = base.I32_wrap_i64(int64(uint64(aT)>>52)) & 2047
	if base.B2i32(uint32(ah) < 1023)|base.B2i32(1090 < uint32(ah)) != 0 {
		goto du
	}
	bq = (ah - 1023) & 65535
	dJ = 52
	if 1076 <= uint32(ah) {
		goto dv
	}
	e4 = int64(uint64(aT) >> (uint(base.I64_extend_i32_u(dJ-bq)) % 64))
dw:
	dK = base.I32_wrap_i64(e4)
	dL = 1
	dM = dL << (uint(bq) % 32)
	if uint32(ah) < 1039 {
		goto dx
	}
	br = dK
dy:
	if aT < 0 {
		goto dz
	}
	dN = br
dA:
	dO = dN
dB:
	*(*uint16)(unsafe.Add(a, uint32(it+y))) = uint16(dO)
	goto b
cA:
	is = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = base.I64_reinterpret_f64(d)
	ag = base.I32_wrap_i64(int64(uint64(aS)>>52)) & 2047
	if base.B2i32(uint32(ag) < 1023)|base.B2i32(1082 < uint32(ag)) != 0 {
		goto dC
	}
	bo = (ag - 1023) & 65535
	dD = 52
	if 1076 <= uint32(ag) {
		goto dD
	}
	e3 = int64(uint64(aS) >> (uint(base.I64_extend_i32_u(dD-bo)) % 64))
dE:
	dE = base.I32_wrap_i64(e3)
	dF = 1
	dG = dF << (uint(bo) % 32)
	if uint32(ag) < 1031 {
		goto dF
	}
	bp = dE
dG:
	if aS < 0 {
		goto dH
	}
	dH = bp
dI:
	dI = dH
dJ:
	*(*uint8)(unsafe.Add(a, uint32(is+z))) = uint8(dI)
	goto b
cz:
	ir = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = base.I64_reinterpret_f64(d)
	af = base.I32_wrap_i64(int64(uint64(aR)>>52)) & 2047
	if base.B2i32(uint32(af) < 1023)|base.B2i32(1082 < uint32(af)) != 0 {
		goto dK
	}
	bm = (af - 1023) & 65535
	dx = 52
	if 1076 <= uint32(af) {
		goto dL
	}
	e2 = int64(uint64(aR) >> (uint(base.I64_extend_i32_u(dx-bm)) % 64))
dM:
	dy = base.I32_wrap_i64(e2)
	dz = 1
	dA = dz << (uint(bm) % 32)
	if uint32(af) < 1031 {
		goto dN
	}
	bn = dy
dO:
	if aR < 0 {
		goto dP
	}
	dB = bn
dQ:
	dC = dB
dR:
	*(*uint8)(unsafe.Add(a, uint32(ir+z))) = uint8(dC)
	goto b
cv:
	dv = 25494080
	goto cw
cx:
	dw = 25493792
	goto cy
dK:
	dC = 0
	goto dR
dL:
	e2 = aR << (uint(base.I64_extend_i32_u(bm-dx)) % 64)
	goto dM
dN:
	bn = int32(int64(dy&(dA-dz)) + int64(dA))
	goto dO
dP:
	dB = 0 - bn
	goto dQ
dC:
	dI = 0
	goto dJ
dD:
	e3 = aS << (uint(base.I64_extend_i32_u(bo-dD)) % 64)
	goto dE
dF:
	bp = int32(int64(dE&(dG-dF)) + int64(dG))
	goto dG
dH:
	dH = 0 - bp
	goto dI
du:
	dO = 0
	goto dB
dv:
	e4 = aT << (uint(base.I64_extend_i32_u(bq-dJ)) % 64)
	goto dw
dx:
	br = int32(int64(dK&(dM-dL)) + int64(dM))
	goto dy
dz:
	dN = 0 - br
	goto dA
dm:
	dU = 0
	goto dt
dn:
	e5 = aU << (uint(base.I64_extend_i32_u(bs-dP)) % 64)
	goto do
dp:
	bt = int32(int64(dQ&(dS-dR)) + int64(dS))
	goto dq
dr:
	dT = 0 - bt
	goto ds
de:
	d0 = 0
	goto dl
df:
	e6 = aV << (uint(base.I64_extend_i32_u(bu-dV)) % 64)
	goto dg
dh:
	bv = int32(int64(dW&(dY-dX)) + int64(dY))
	goto di
dj:
	dZ = 0 - bv
	goto dk
c6:
	d6 = 0
	goto dd
c7:
	e7 = aW << (uint(base.I64_extend_i32_u(bw-d1)) % 64)
	goto c8
c9:
	bx = int32(int64(d2&(d4-d3)) + int64(d4))
	goto da
db:
	d5 = 0 - bx
	goto dc
c5:
	aL = aK&1 + aK
	goto B
c2:
	if aX&4503599627370495 == 0 {
		goto dS
	}
	d8 = int32(uint32(X)>>10)&511 | 512
dT:
	an = al | d8 | 31744
	goto p
dS:
	d8 = 0
	goto dT
c3:
	an = al | 31744
	goto p
c4:
	ea = int32(uint32(X) >> 10)
	an = (ea|base.B2i32(X&511|d9 != 0))&int32(uint32(X)>>9)&1 + (ea&2097151 - 1032192 | al)
	goto p
cP:
	aM = base.I32_wrap_i64(e8)
	goto cQ
cR:
	eg = base.I32_wrap_i64(e9)
	goto cS
y:
	if K == 0 {
		goto f
	}
	el = K & 7
	if el == 0 {
		goto dU
	}
	bA = bz
	bB = aM
	em = el
dV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(iI)
	bC = 1
	en = bA + bC
	eo = bB + bC
	ep = em - bC
	if ep != 0 {
		bA = en
		bB = eo
		em = ep
		goto dV
	}
	eq = en
	er = eo
	es = K & -8
dW:
	if uint32(K) < 8 {
		goto f
	}
	q = eq
	r = er
	et = es
dX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(iJ)
	eu = 1
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(q+eu))))
	*(*uint8)(unsafe.Add(a, uint32(r+eu))) = uint8(iK)
	ev = 2
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(q+ev))))
	*(*uint8)(unsafe.Add(a, uint32(r+ev))) = uint8(iL)
	ew = 3
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(q+ew))))
	*(*uint8)(unsafe.Add(a, uint32(r+ew))) = uint8(iM)
	ex = 4
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(q+ex))))
	*(*uint8)(unsafe.Add(a, uint32(r+ex))) = uint8(iN)
	ey = 5
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(q+ey))))
	*(*uint8)(unsafe.Add(a, uint32(r+ey))) = uint8(iO)
	ez = 6
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(q+ez))))
	*(*uint8)(unsafe.Add(a, uint32(r+ez))) = uint8(iP)
	eA = 7
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+eA))))
	*(*uint8)(unsafe.Add(a, uint32(r+eA))) = uint8(iQ)
	bD = 8
	eB = et - bD
	if eB != 0 {
		q = q + bD
		r = r + bD
		et = eB
		goto dX
	}
	goto f
L:
	if g == I {
		goto y
	}
	goto N
M:
	if base.I32_wrap_i64(bK) != base.I32_wrap_i64(bL) {
		goto N
	}
	goto y
cT:
	ei = 96
	goto cU
cV:
	ek = 96
	goto cW
dU:
	eq = bz
	er = aM
	es = K
	goto dW
cL:
	iR = *(*int32)(unsafe.Add(a, uint32(bE)))
	eC = iR
	goto cM
cN:
	iW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(iW-16))) = base.I64_extend_i32_u(bF) | -498216206336
	aN = 1
	goto r
cO:
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	jf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	*(*int64)(unsafe.Add(a, uint32(i0-16))) = jf | -498216206336
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i2
	aN = 1
	goto r
}
func Fn6385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fJ, e, fK, fL, b0, b1, K, c, a6, a7, I, W, fM, X, cu, cv int32
	var S, Y, p, g, cw, q, cx, cy, cz, Z, aa, cA, cB, cC, cD, ab int32
	var cE, cF, ac, fN, ad, cG, cH, ae, r, cI, cJ, af, cK, cL, fO, cM int32
	var fP, a8, cN, cO, cP, cQ, cR, E, cS, L, cT, fQ, b2, fR, ag, cU int32
	var fS, fT, b3, fU, ah, cV, fV, fW, b4, fX, ai, cW, fY, aj, fZ, f0 int32
	var f1, ak, b5, s, h, cX, t, cY, cZ, c0, al, am, c1, c2, c3, c4 int32
	var an, c5, c6, a9, ao, f2, f3, c7, c8, ba, b6, N, f4, bb, bc, bd int32
	var be, hU, f5, f6, bf, b7, O, b8, f7, f8, f9, b9, c9, ga, da, db int32
	var dc, gb, dd, gc, gd, de, ge, bg, gf, bh, bi, bj, bk, hV, gg, gh int32
	var df, gi, ap, dg, ca, dh, gj, di, dj, dk, gk, dl, gl, gm, dm, gn int32
	var bl, gp, bm, bn, bo, bp, hW, gq, gr, dn, gs, aq, do, cb, dp, gt int32
	var dq, dr, ds, gu, dt, gv, gw, du, gx, bq, gy, br, bs, bt, bu, hX int32
	var gz, gA, dv, gB, ar, dw, as, bv, gC, gD, dx, dy, gE, gF, gG, gH int32
	var dz, gI, gJ, gK, bw, bx, by, bz, hY, gL, gM, F, dA, hZ, cc, h0 int32
	var gN, gO, gP, cd, ce, P, cf, Q, gQ, gR, gS, cg, dB, gT, dC, gU int32
	var dD, dE, dF, gV, gW, gX, at, dG, ch, dH, gY, dI, gZ, dJ, dK, dL int32
	var g0, g1, g2, au, dM, ci, dN, g3, dO, g4, dP, dQ, dR, g5, g6, g7 int32
	var av, dS, aw, f, u, i, dT, v, dU, dV, dW, ax, ay, dX, dY, dZ int32
	var d0, az, d1, d2, g8, bA, G, w, j, d3, x, d4, d5, d6, aA, aB int32
	var d7, d8, d9, ea, aC, eb, ec, bB, J, y, k, ed, z, ee, ef, eg int32
	var aD, aE, eh, ei, ej, ek, aF, el, em, A, l, en, B, eo, ep, eq int32
	var aG, aH, er, es, et, eu, aI, ev, ew, h1, h2, C, n, ex, D, ey int32
	var ez, eA, aJ, aK, eB, eC, eD, eE, aL, eF, eG, g9, bC, d, ha, bD int32
	var cj, h3, hb, hc, eH, hd, bE, eI, bF, bG, aM, bH, eJ, aN, bI, eK int32
	var he, hf, eL, eM, eN, T, eO, eP, hg, hh, eQ, bJ, eR, hi, eS, bK int32
	var eT, hj, eU, bL, eV, hk, eW, bM, eX, aO, bN, eY, o, hl, hm, hn int32
	var eZ, bO, e0, ck, ho, hp, h4, h5, bP, hq, hr, e1, hs, e2, aP, e3 int32
	var ht, e4, aQ, e5, hu, e6, aR, e7, bQ, e8, hv, cl, aS, e9, fa, fb int32
	var h6, aT, aU, h7, hw, fc, aV, fd, hx, fe, aW, ff, fg, cm, hy, fh int32
	var bR, fi, hz, hA, fj, fk, cn, fl, fm, hB, co, fn, bS, fo, hC, fp int32
	var bT, fq, hD, cp, U, bU, V, bV, bW, hE, hF, h8, bX, hG, hH, fr int32
	var hI, fs, aX, ft, hJ, fu, aY, fv, hK, fw, aZ, fx, bY, fy, hL, cq int32
	var a0, fz, bZ, a1, h9, hM, ia, a2, fA, fB, fC, H, fD, R, fE, hN int32
	var cr, a3, fF, hO, hP, cs, a4, fG, hQ, hR, ct, a5, fH, hS, fI, hT int32
	_, _, _, _, _ = hU, hV, hW, hX, hY
	fJ = l0
	e = l1
	fK = l2
	fL = l3
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = e - 12
	b1 = e - 8
	K = e - 4
	c = fJ
	a6 = fK
	a7 = fL
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = (e - c) >> 2
	switch I {
	case 0, 1:
		goto a
	case 2:
		goto bN
	case 3:
		goto bO
	case 4:
		goto bP
	case 5:
		goto bQ
	default:
	}
	if 23 < I {
		goto bR
	}
	cM = c + 4
	fP = base.B2i32(e == c) | base.B2i32(cM == e)
	if a7&1 == 0 {
		goto bS
	}
	if fP != 0 {
		goto a
	}
	cN = 0
	cP = cM
	cR = c
	a8 = cN
	cO = cP
	cQ = cR
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if 4286578688 < uint32(E) {
		cS = E
		goto q
	}
	if E < 0 {
		goto bU
	}
	cS = E | -2147483648
q:
	L = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 4286578688 < uint32(L) {
		cT = L
		goto r
	}
	if L < 0 {
		goto bV
	}
	cT = L | -2147483648
r:
	if uint32(cS) < uint32(cT) {
		goto bW
	}
bX:
	fZ = 4
	f0 = cO + fZ
	if f0 != e {
		cN = a8 + fZ
		cP = f0
		cR = cO
		a8 = cN
		cO = cP
		cQ = cR
		goto bT
	}
a:
	m.StepsLeft = b
	return
bS:
	if fP != 0 {
		goto a
	}
	fA = cM
	fC = c
	a2 = fA
	fB = fC
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	if 4286578688 < uint32(H) {
		fD = H
		goto s
	}
	if H < 0 {
		goto bZ
	}
	fD = H | -2147483648
s:
	R = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 4286578688 < uint32(R) {
		fE = R
		goto t
	}
	if R < 0 {
		goto b0
	}
	fE = R | -2147483648
t:
	if uint32(fD) < uint32(fE) {
		goto b1
	}
b2:
	hT = a2 + 4
	if hT != e {
		fA = hT
		fC = a2
		a2 = fA
		fB = fC
		goto bY
	}
	goto a
bR:
	if a6 == 0 {
		goto b3
	}
	f = c + I<<1&-4
	if 129 <= uint32(I) {
		goto b4
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4286578688 < uint32(n) {
		ex = n
		goto u
	}
	if n < 0 {
		goto b5
	}
	ex = n | -2147483648
u:
	D = *(*int32)(unsafe.Add(a, uint32(K)))
	if 4286578688 < uint32(C) {
		ey = C
		goto v
	}
	if C < 0 {
		ey = C ^ -1
		goto v
	}
	ey = C | -2147483648
v:
	if uint32(ey) <= uint32(ex) {
		goto b6
	}
	if 4286578688 < uint32(D) {
		eD = D
		goto w
	}
	if D < 0 {
		eD = D ^ -1
		goto w
	}
	eD = D | -2147483648
w:
	if 4286578688 < uint32(n) {
		eE = n
		goto x
	}
	if n < 0 {
		eE = n ^ -1
		goto x
	}
	eE = n | -2147483648
x:
	if uint32(eD) < uint32(eE) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 4286578688 < uint32(aL) {
		eF = aL
		goto y
	}
	if aL < 0 {
		goto b8
	}
	eF = aL | -2147483648
y:
	if 4286578688 < uint32(C) {
		eG = C
		goto z
	}
	if C < 0 {
		eG = C ^ -1
		goto z
	}
	eG = C | -2147483648
z:
	if uint32(eG) <= uint32(eF) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
b9:
	*(*int32)(unsafe.Add(a, uint32(K))) = C
c:
	g9 = 1
	bC = a6 - g9
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	ha = a7 & g9
	if ha == 0 {
		goto ca
	}
	he = d | -2147483648
	hf = d ^ -1
	if uint32(d) < 4286578689 {
		aT = he
		aU = hf
		goto A
	}
	eL = he
	eM = hf
cb:
	eN = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(eN+c+4)))
	if 4286578688 < uint32(T) {
		eO = T
		goto B
	}
	if T < 0 {
		goto cd
	}
	eO = T | -2147483648
B:
	eP = eN + 4
	if uint32(eO) < uint32(d) {
		eN = eP
		goto cc
	}
	hg = eP + c
	if eP == 4 {
		goto ce
	}
	hh = e
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = hh - 4
	bJ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 4286578688 < uint32(bJ) {
		eR = bJ
		goto C
	}
	if bJ < 0 {
		goto cg
	}
	eR = bJ | -2147483648
C:
	if uint32(d) <= uint32(eR) {
		hh = eQ
		goto cf
	}
	cp = T
	U = eQ
	bU = eL
	V = hg
	bV = eM
	bW = 1
o:
	if uint32(V) < uint32(U) {
		goto ch
	}
	bZ = V
ci:
	a1 = bZ - 4
	if a1 != c {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(a1))) = d
	if uint32(U) <= uint32(V) {
		goto cl
	}
cm:
	m.StepsLeft = b - 1
	Fn6385(m, c, a1, bC, ha)
	a = m.M
	b = m.StepsLeft
	c = bZ
	a6 = bC
	a7 = 0
	goto n
bO:
	f1 = 4
	ak = c + f1
	b5 = e - f1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 4286578688 < uint32(h) {
		cX = h
		goto D
	}
	if h < 0 {
		goto cn
	}
	cX = h | -2147483648
D:
	t = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 4286578688 < uint32(s) {
		cY = s
		goto E
	}
	if s < 0 {
		cY = s ^ -1
		goto E
	}
	cY = s | -2147483648
E:
	if uint32(cY) <= uint32(cX) {
		goto co
	}
	if 4286578688 < uint32(t) {
		c3 = t
		goto F
	}
	if t < 0 {
		c3 = t ^ -1
		goto F
	}
	c3 = t | -2147483648
F:
	if 4286578688 < uint32(h) {
		c4 = h
		goto G
	}
	if h < 0 {
		c4 = h ^ -1
		goto G
	}
	c4 = h | -2147483648
G:
	if uint32(c3) < uint32(c4) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(ak))) = s
	an = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 4286578688 < uint32(an) {
		c5 = an
		goto H
	}
	if an < 0 {
		goto cq
	}
	c5 = an | -2147483648
H:
	if 4286578688 < uint32(s) {
		c6 = s
		goto I
	}
	if s < 0 {
		c6 = s ^ -1
		goto I
	}
	c6 = s | -2147483648
I:
	if uint32(c6) <= uint32(c5) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = an
cr:
	*(*int32)(unsafe.Add(a, uint32(b5))) = s
g:
	goto a
bQ:
	fO = 4
	m.StepsLeft = b - 1
	Fn6387(m, c, c+fO, c+8, c+12, e-fO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
bP:
	S = c + 4
	Y = c + 8
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	if 4286578688 < uint32(g) {
		cw = g
		goto J
	}
	if g < 0 {
		goto cs
	}
	cw = g | -2147483648
J:
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 4286578688 < uint32(p) {
		cx = p
		goto K
	}
	if p < 0 {
		cx = p ^ -1
		goto K
	}
	cx = p | -2147483648
K:
	if uint32(cx) <= uint32(cw) {
		goto ct
	}
	if 4286578688 < uint32(q) {
		cC = q
		goto L
	}
	if q < 0 {
		cC = q ^ -1
		goto L
	}
	cC = q | -2147483648
L:
	if 4286578688 < uint32(g) {
		cD = g
		goto M
	}
	if g < 0 {
		cD = g ^ -1
		goto M
	}
	cD = g | -2147483648
M:
	if uint32(cC) < uint32(cD) {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(S))) = p
	ab = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 4286578688 < uint32(ab) {
		cE = ab
		goto N
	}
	if ab < 0 {
		goto cv
	}
	cE = ab | -2147483648
N:
	if 4286578688 < uint32(p) {
		cF = p
		goto O
	}
	if p < 0 {
		cF = p ^ -1
		goto O
	}
	cF = p | -2147483648
O:
	if uint32(cF) <= uint32(cE) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ab
cw:
	*(*int32)(unsafe.Add(a, uint32(Y))) = p
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = e - 4
	ad = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 4286578688 < uint32(ad) {
		cG = ad
		goto P
	}
	if ad < 0 {
		goto cx
	}
	cG = ad | -2147483648
P:
	if 4286578688 < uint32(ac) {
		cH = ac
		goto Q
	}
	if ac < 0 {
		goto cy
	}
	cH = ac | -2147483648
Q:
	if uint32(cH) <= uint32(cG) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ad
	*(*int32)(unsafe.Add(a, uint32(fN))) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 4286578688 < uint32(r) {
		cI = r
		goto R
	}
	if r < 0 {
		goto cz
	}
	cI = r | -2147483648
R:
	if 4286578688 < uint32(ae) {
		cJ = ae
		goto S
	}
	if ae < 0 {
		goto cA
	}
	cJ = ae | -2147483648
S:
	if uint32(cJ) <= uint32(cI) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4286578688 < uint32(r) {
		cK = r
		goto T
	}
	if r < 0 {
		goto cB
	}
	cK = r | -2147483648
T:
	if 4286578688 < uint32(af) {
		cL = af
		goto U
	}
	if af < 0 {
		goto cC
	}
	cL = af | -2147483648
U:
	if uint32(cL) <= uint32(cK) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b
	return
bN:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	fM = e - 4
	X = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 4286578688 < uint32(X) {
		cu = X
		goto V
	}
	if X < 0 {
		goto cD
	}
	cu = X | -2147483648
V:
	if 4286578688 < uint32(W) {
		cv = W
		goto W
	}
	if W < 0 {
		goto cE
	}
	cv = W | -2147483648
W:
	if uint32(cv) <= uint32(cu) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	*(*int32)(unsafe.Add(a, uint32(fM))) = W
	m.StepsLeft = b
	return
cD:
	cu = X ^ -1
	goto V
cE:
	cv = W ^ -1
	goto W
cs:
	cw = g ^ -1
	goto J
ct:
	if 4286578688 < uint32(q) {
		cy = q
		goto X
	}
	if q < 0 {
		cy = q ^ -1
		goto X
	}
	cy = q | -2147483648
X:
	if 4286578688 < uint32(g) {
		cz = g
		goto Y
	}
	if g < 0 {
		cz = g ^ -1
		goto Y
	}
	cz = g | -2147483648
Y:
	if uint32(cz) <= uint32(cy) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 4286578688 < uint32(aa) {
		cA = aa
		goto Z
	}
	if aa < 0 {
		goto cF
	}
	cA = aa | -2147483648
Z:
	if 4286578688 < uint32(Z) {
		cB = Z
		goto aa
	}
	if Z < 0 {
		cB = Z ^ -1
		goto aa
	}
	cB = Z | -2147483648
aa:
	if uint32(cB) <= uint32(cA) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	*(*int32)(unsafe.Add(a, uint32(S))) = Z
	goto h
cF:
	cA = aa ^ -1
	goto Z
cu:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto cw
cv:
	cE = ab ^ -1
	goto N
cx:
	cG = ad ^ -1
	goto P
cy:
	cH = ac ^ -1
	goto Q
cz:
	cI = r ^ -1
	goto R
cA:
	cJ = ae ^ -1
	goto S
cB:
	cK = r ^ -1
	goto T
cC:
	cL = af ^ -1
	goto U
bU:
	cS = E ^ -1
	goto q
bV:
	cT = L ^ -1
	goto r
bW:
	if 4286578689 <= uint32(E) {
		goto cG
	}
	if E < 0 {
		goto cH
	}
	fW = L
	b4 = a8
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = b4 + c
	*(*int32)(unsafe.Add(a, uint32(fX+4))) = fW
	if b4 == 0 {
		aj = c
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(fX-4)))
	if 4286578688 < uint32(ai) {
		cW = ai
		goto ab
	}
	if ai < 0 {
		goto cJ
	}
	cW = ai | -2147483648
ab:
	fY = b4 - 4
	if uint32(E|-2147483648) < uint32(cW) {
		fW = ai
		b4 = fY
		goto cI
	}
	aj = fY + c + 4
d:
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	goto bX
cG:
	fQ = L
	b2 = a8
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = b2 + c
	*(*int32)(unsafe.Add(a, uint32(fR+4))) = fQ
	if b2 == 0 {
		aj = c
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(fR-4)))
	if 4286578688 < uint32(ag) {
		cU = ag
		goto ac
	}
	if ag < 0 {
		goto cL
	}
	cU = ag | -2147483648
ac:
	fS = b2 - 4
	if uint32(E) < uint32(cU) {
		fQ = ag
		b2 = fS
		goto cK
	}
	aj = fS + c + 4
	goto d
cL:
	cU = ag ^ -1
	goto ac
cH:
	fT = L
	b3 = a8
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = b3 + c
	*(*int32)(unsafe.Add(a, uint32(fU+4))) = fT
	if b3 == 0 {
		aj = c
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(fU-4)))
	if 4286578688 < uint32(ah) {
		cV = ah
		goto ad
	}
	if ah < 0 {
		goto cN
	}
	cV = ah | -2147483648
ad:
	fV = b3 - 4
	if uint32(E^-1) < uint32(cV) {
		fT = ah
		b3 = fV
		goto cM
	}
	aj = fV + c + 4
	goto d
cN:
	cV = ah ^ -1
	goto ad
cJ:
	cW = ai ^ -1
	goto ab
cn:
	cX = h ^ -1
	goto D
co:
	if 4286578688 < uint32(t) {
		cZ = t
		goto ae
	}
	if t < 0 {
		cZ = t ^ -1
		goto ae
	}
	cZ = t | -2147483648
ae:
	if 4286578688 < uint32(h) {
		c0 = h
		goto af
	}
	if h < 0 {
		c0 = h ^ -1
		goto af
	}
	c0 = h | -2147483648
af:
	if uint32(c0) <= uint32(cZ) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	*(*int32)(unsafe.Add(a, uint32(b5))) = h
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 4286578688 < uint32(am) {
		c1 = am
		goto ag
	}
	if am < 0 {
		goto cO
	}
	c1 = am | -2147483648
ag:
	if 4286578688 < uint32(al) {
		c2 = al
		goto ah
	}
	if al < 0 {
		c2 = al ^ -1
		goto ah
	}
	c2 = al | -2147483648
ah:
	if uint32(c2) <= uint32(c1) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	goto g
cO:
	c1 = am ^ -1
	goto ag
cp:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto cr
cq:
	c5 = an ^ -1
	goto H
b3:
	if e == c {
		goto a
	}
	a9 = int32(uint32(I-2) >> 1)
	ao = a9
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 < ao {
		goto p
	}
	f2 = 1
	f3 = ao << (uint(f2) % 32)
	c7 = f3 | f2
	c8 = 2
	ba = c + c7<<(uint(c8)%32)
	b6 = c + ao<<(uint(c8)%32)
	N = *(*int32)(unsafe.Add(a, uint32(b6)))
	f4 = f3 + c8
	if f4 < I {
		goto cQ
	}
	bf = ba
	b7 = c7
cR:
	O = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 4286578688 < uint32(O) {
		b8 = O
		goto ai
	}
	if O < 0 {
		goto cS
	}
	b8 = O | -2147483648
ai:
	if uint32(N) <= 4286578688 {
		goto cT
	}
	if uint32(b8) < uint32(N) {
		goto p
	}
	dp = bf
	dq = O
	ds = b7
	dt = b6
	cb = dp
	gt = dq
	dr = ds
	gu = dt
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = gt
	if a9 < dr {
		as = cb
		goto e
	}
	gv = 1
	gw = dr << (uint(gv) % 32)
	du = gw | gv
	gx = 2
	bq = c + du<<(uint(gx)%32)
	gy = gw + gx
	if gy < I {
		goto cV
	}
	dv = bq
	gB = du
cW:
	ar = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 4286578688 < uint32(ar) {
		dw = ar
		goto aj
	}
	if ar < 0 {
		goto cX
	}
	dw = ar | -2147483648
aj:
	if uint32(N) <= uint32(dw) {
		dp = dv
		dq = ar
		ds = gB
		dt = cb
		cb = dp
		gt = dq
		dr = ds
		gu = dt
		goto cU
	}
	as = cb
e:
	*(*int32)(unsafe.Add(a, uint32(as))) = N
p:
	if ao != 0 {
		ao = ao - 1
		goto cP
	}
	bv = I
	gC = e
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = 0
	dy = c
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = 1
	gF = dx << (uint(gE) % 32)
	gG = gF | gE
	gH = 2
	dz = dy + dx<<(uint(gH)%32)
	gI = dz + 4
	gJ = gF + gH
	if bv <= gJ {
		goto c0
	}
	gK = dz + 8
	bw = *(*int32)(unsafe.Add(a, uint32(gK)))
	bx = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if 4286578688 < uint32(bx) {
		by = bx
		goto ak
	}
	if bx < 0 {
		goto c1
	}
	by = bx | -2147483648
ak:
	if 4286578688 < uint32(bw) {
		bz = bw
		goto al
	}
	if bw < 0 {
		goto c2
	}
	bz = bw | -2147483648
al:
	hY = base.B2i32(uint32(by) < uint32(bz))
	if uint32(by) < uint32(bz) {
		goto c3
	}
	gL = gG
c4:
	if uint32(by) < uint32(bz) {
		goto c5
	}
	gM = gI
c6:
	F = gM
	dA = gL
c7:
	hZ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = hZ
	if dA <= int32(uint32(bv-2)>>1) {
		dx = dA
		dy = F
		goto cZ
	}
	cc = gC - 4
	if cc == F {
		goto c8
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h0
	*(*int32)(unsafe.Add(a, uint32(cc))) = gD
	gN = 2
	gO = (F - c + 4) >> (uint(gN) % 32)
	if gO < gN {
		goto i
	}
	gP = 2
	cd = int32(uint32(gO-gP) >> 1)
	ce = c + cd<<(uint(gP)%32)
	P = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 4286578688 < uint32(P) {
		cf = P
		goto am
	}
	if P < 0 {
		goto c9
	}
	cf = P | -2147483648
am:
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(Q) <= 4286578688 {
		goto da
	}
	if uint32(Q) <= uint32(cf) {
		goto i
	}
	dN = ce
	dO = F
	dP = P
	dR = cd
	ci = dN
	g3 = dO
	g4 = dP
	dQ = dR
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = g4
	if dQ == 0 {
		aw = ci
		goto f
	}
	g5 = 1
	g6 = int32(uint32(dQ-g5) >> (uint(g5) % 32))
	g7 = c + g6<<2
	av = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 4286578688 < uint32(av) {
		dS = av
		goto an
	}
	if av < 0 {
		goto dc
	}
	dS = av | -2147483648
an:
	if uint32(dS) < uint32(Q) {
		dN = g7
		dO = ci
		dP = av
		dR = g6
		ci = dN
		g3 = dO
		g4 = dP
		dQ = dR
		goto db
	}
	aw = ci
f:
	*(*int32)(unsafe.Add(a, uint32(aw))) = Q
i:
	if 2 < bv {
		bv = bv - 1
		gC = cc
		goto cY
	}
	goto a
cQ:
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 4286578688 < uint32(bc) {
		bd = bc
		goto ao
	}
	if bc < 0 {
		goto dd
	}
	bd = bc | -2147483648
ao:
	if 4286578688 < uint32(bb) {
		be = bb
		goto ap
	}
	if bb < 0 {
		goto de
	}
	be = bb | -2147483648
ap:
	hU = base.B2i32(uint32(bd) < uint32(be))
	if uint32(bd) < uint32(be) {
		goto df
	}
	f5 = c7
dg:
	if uint32(bd) < uint32(be) {
		goto dh
	}
	f6 = ba
di:
	bf = f6
	b7 = f5
	goto cR
dd:
	bd = bc ^ -1
	goto ao
de:
	be = bb ^ -1
	goto ap
df:
	f5 = f4
	goto dg
dh:
	f6 = ba + 4
	goto di
cS:
	b8 = O ^ -1
	goto ai
cT:
	f7 = N ^ -1
	f8 = N | -2147483648
	if N < 0 {
		goto dj
	}
	f9 = f8
dk:
	if uint32(b8) < uint32(f9) {
		goto p
	}
	if 0 <= N {
		goto dl
	}
	dh = bf
	di = O
	dk = b7
	dl = b6
	ca = dh
	gj = di
	dj = dk
	gk = dl
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = gj
	if a9 < dj {
		as = ca
		goto e
	}
	gl = 1
	gm = dj << (uint(gl) % 32)
	dm = gm | gl
	gn = 2
	bl = c + dm<<(uint(gn)%32)
	gp = gm + gn
	if gp < I {
		goto dn
	}
	dn = bl
	gs = dm
do:
	aq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 4286578688 < uint32(aq) {
		do = aq
		goto aq
	}
	if aq < 0 {
		goto dp
	}
	do = aq | -2147483648
aq:
	if uint32(f7) <= uint32(do) {
		dh = dn
		di = aq
		dk = gs
		dl = ca
		ca = dh
		gj = di
		dj = dk
		gk = dl
		goto dm
	}
	as = ca
	goto e
dj:
	f9 = f7
	goto dk
dl:
	c9 = bf
	da = O
	dc = b7
	dd = b6
	b9 = c9
	ga = da
	db = dc
	gb = dd
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = ga
	if a9 < db {
		as = b9
		goto e
	}
	gc = 1
	gd = db << (uint(gc) % 32)
	de = gd | gc
	ge = 2
	bg = c + de<<(uint(ge)%32)
	gf = gd + ge
	if gf < I {
		goto dr
	}
	df = bg
	gi = de
ds:
	ap = *(*int32)(unsafe.Add(a, uint32(df)))
	if 4286578688 < uint32(ap) {
		dg = ap
		goto ar
	}
	if ap < 0 {
		goto dt
	}
	dg = ap | -2147483648
ar:
	if uint32(f8) <= uint32(dg) {
		c9 = df
		da = ap
		dc = gi
		dd = b9
		b9 = c9
		ga = da
		db = dc
		gb = dd
		goto dq
	}
	as = b9
	goto e
dr:
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 4286578688 < uint32(bi) {
		bj = bi
		goto as
	}
	if bi < 0 {
		goto du
	}
	bj = bi | -2147483648
as:
	if 4286578688 < uint32(bh) {
		bk = bh
		goto at
	}
	if bh < 0 {
		goto dv
	}
	bk = bh | -2147483648
at:
	hV = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto dw
	}
	gg = de
dx:
	if uint32(bj) < uint32(bk) {
		goto dy
	}
	gh = bg
dz:
	df = gh
	gi = gg
	goto ds
du:
	bj = bi ^ -1
	goto as
dv:
	bk = bh ^ -1
	goto at
dw:
	gg = gf
	goto dx
dy:
	gh = bg + 4
	goto dz
dt:
	dg = ap ^ -1
	goto ar
dn:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 4286578688 < uint32(bn) {
		bo = bn
		goto au
	}
	if bn < 0 {
		goto dA
	}
	bo = bn | -2147483648
au:
	if 4286578688 < uint32(bm) {
		bp = bm
		goto av
	}
	if bm < 0 {
		goto dB
	}
	bp = bm | -2147483648
av:
	hW = base.B2i32(uint32(bo) < uint32(bp))
	if uint32(bo) < uint32(bp) {
		goto dC
	}
	gq = dm
dD:
	if uint32(bo) < uint32(bp) {
		goto dE
	}
	gr = bl
dF:
	dn = gr
	gs = gq
	goto do
dA:
	bo = bn ^ -1
	goto au
dB:
	bp = bm ^ -1
	goto av
dC:
	gq = gp
	goto dD
dE:
	gr = bl + 4
	goto dF
dp:
	do = aq ^ -1
	goto aq
cV:
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 4286578688 < uint32(bs) {
		bt = bs
		goto aw
	}
	if bs < 0 {
		goto dG
	}
	bt = bs | -2147483648
aw:
	if 4286578688 < uint32(br) {
		bu = br
		goto ax
	}
	if br < 0 {
		goto dH
	}
	bu = br | -2147483648
ax:
	hX = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto dI
	}
	gz = du
dJ:
	if uint32(bt) < uint32(bu) {
		goto dK
	}
	gA = bq
dL:
	dv = gA
	gB = gz
	goto cW
dG:
	bt = bs ^ -1
	goto aw
dH:
	bu = br ^ -1
	goto ax
dI:
	gz = gy
	goto dJ
dK:
	gA = bq + 4
	goto dL
cX:
	dw = ar ^ -1
	goto aj
c0:
	F = gI
	dA = gG
	goto c7
c1:
	by = bx ^ -1
	goto ak
c2:
	bz = bw ^ -1
	goto al
c3:
	gL = gJ
	goto c4
c5:
	gM = gK
	goto c6
c8:
	*(*int32)(unsafe.Add(a, uint32(F))) = gD
	goto i
c9:
	cf = P ^ -1
	goto am
da:
	gQ = Q ^ -1
	gR = Q | -2147483648
	if Q < 0 {
		goto dM
	}
	gS = gR
dN:
	if uint32(gS) <= uint32(cf) {
		goto i
	}
	if 0 <= Q {
		goto dO
	}
	dH = ce
	dI = F
	dJ = P
	dL = cd
	ch = dH
	gY = dI
	gZ = dJ
	dK = dL
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ
	if dK == 0 {
		aw = ch
		goto f
	}
	g0 = 1
	g1 = int32(uint32(dK-g0) >> (uint(g0) % 32))
	g2 = c + g1<<2
	au = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 4286578688 < uint32(au) {
		dM = au
		goto ay
	}
	if au < 0 {
		goto dQ
	}
	dM = au | -2147483648
ay:
	if uint32(dM) < uint32(gQ) {
		dH = g2
		dI = ch
		dJ = au
		dL = g1
		ch = dH
		gY = dI
		gZ = dJ
		dK = dL
		goto dP
	}
	aw = ch
	goto f
dM:
	gS = gQ
	goto dN
dO:
	dB = ce
	dC = F
	dD = P
	dF = cd
	cg = dB
	gT = dC
	gU = dD
	dE = dF
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	if dE == 0 {
		aw = cg
		goto f
	}
	gV = 1
	gW = int32(uint32(dE-gV) >> (uint(gV) % 32))
	gX = c + gW<<2
	at = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 4286578688 < uint32(at) {
		dG = at
		goto az
	}
	if at < 0 {
		goto dS
	}
	dG = at | -2147483648
az:
	if uint32(dG) < uint32(gR) {
		dB = gX
		dC = cg
		dD = at
		dF = gW
		cg = dB
		gT = dC
		gU = dD
		dE = dF
		goto dR
	}
	aw = cg
	goto f
dS:
	dG = at ^ -1
	goto az
dQ:
	dM = au ^ -1
	goto ay
dc:
	dS = av ^ -1
	goto an
b4:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4286578688 < uint32(i) {
		dT = i
		goto aA
	}
	if i < 0 {
		goto dT
	}
	dT = i | -2147483648
aA:
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	if 4286578688 < uint32(u) {
		dU = u
		goto aB
	}
	if u < 0 {
		dU = u ^ -1
		goto aB
	}
	dU = u | -2147483648
aB:
	if uint32(dU) <= uint32(dT) {
		goto dU
	}
	if 4286578688 < uint32(v) {
		dZ = v
		goto aC
	}
	if v < 0 {
		dZ = v ^ -1
		goto aC
	}
	dZ = v | -2147483648
aC:
	if 4286578688 < uint32(i) {
		d0 = i
		goto aD
	}
	if i < 0 {
		d0 = i ^ -1
		goto aD
	}
	d0 = i | -2147483648
aD:
	if uint32(dZ) < uint32(d0) {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 4286578688 < uint32(az) {
		d1 = az
		goto aE
	}
	if az < 0 {
		goto dW
	}
	d1 = az | -2147483648
aE:
	if 4286578688 < uint32(u) {
		d2 = u
		goto aF
	}
	if u < 0 {
		d2 = u ^ -1
		goto aF
	}
	d2 = u | -2147483648
aF:
	if uint32(d2) <= uint32(d1) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az
dX:
	*(*int32)(unsafe.Add(a, uint32(K))) = u
j:
	g8 = 4
	bA = c + g8
	G = f - g8
	w = *(*int32)(unsafe.Add(a, uint32(bA)))
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if 4286578688 < uint32(j) {
		d3 = j
		goto aG
	}
	if j < 0 {
		goto dY
	}
	d3 = j | -2147483648
aG:
	x = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 4286578688 < uint32(w) {
		d4 = w
		goto aH
	}
	if w < 0 {
		d4 = w ^ -1
		goto aH
	}
	d4 = w | -2147483648
aH:
	if uint32(d4) <= uint32(d3) {
		goto dZ
	}
	if 4286578688 < uint32(x) {
		d9 = x
		goto aI
	}
	if x < 0 {
		d9 = x ^ -1
		goto aI
	}
	d9 = x | -2147483648
aI:
	if 4286578688 < uint32(j) {
		ea = j
		goto aJ
	}
	if j < 0 {
		ea = j ^ -1
		goto aJ
	}
	ea = j | -2147483648
aJ:
	if uint32(d9) < uint32(ea) {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = j
	*(*int32)(unsafe.Add(a, uint32(G))) = w
	aC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 4286578688 < uint32(aC) {
		eb = aC
		goto aK
	}
	if aC < 0 {
		goto d1
	}
	eb = aC | -2147483648
aK:
	if 4286578688 < uint32(w) {
		ec = w
		goto aL
	}
	if w < 0 {
		ec = w ^ -1
		goto aL
	}
	ec = w | -2147483648
aL:
	if uint32(ec) <= uint32(eb) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
d2:
	*(*int32)(unsafe.Add(a, uint32(b1))) = w
k:
	bB = c + 8
	J = f + 4
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	if 4286578688 < uint32(k) {
		ed = k
		goto aM
	}
	if k < 0 {
		goto d3
	}
	ed = k | -2147483648
aM:
	z = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 4286578688 < uint32(y) {
		ee = y
		goto aN
	}
	if y < 0 {
		ee = y ^ -1
		goto aN
	}
	ee = y | -2147483648
aN:
	if uint32(ee) <= uint32(ed) {
		goto d4
	}
	if 4286578688 < uint32(z) {
		ej = z
		goto aO
	}
	if z < 0 {
		ej = z ^ -1
		goto aO
	}
	ej = z | -2147483648
aO:
	if 4286578688 < uint32(k) {
		ek = k
		goto aP
	}
	if k < 0 {
		ek = k ^ -1
		goto aP
	}
	ek = k | -2147483648
aP:
	if uint32(ej) < uint32(ek) {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = k
	*(*int32)(unsafe.Add(a, uint32(J))) = y
	aF = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 4286578688 < uint32(aF) {
		el = aF
		goto aQ
	}
	if aF < 0 {
		goto d6
	}
	el = aF | -2147483648
aQ:
	if 4286578688 < uint32(y) {
		em = y
		goto aR
	}
	if y < 0 {
		em = y ^ -1
		goto aR
	}
	em = y | -2147483648
aR:
	if uint32(em) <= uint32(el) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aF
d7:
	*(*int32)(unsafe.Add(a, uint32(b0))) = y
l:
	A = *(*int32)(unsafe.Add(a, uint32(G)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4286578688 < uint32(l) {
		en = l
		goto aS
	}
	if l < 0 {
		goto d8
	}
	en = l | -2147483648
aS:
	B = *(*int32)(unsafe.Add(a, uint32(J)))
	if 4286578688 < uint32(A) {
		eo = A
		goto aT
	}
	if A < 0 {
		eo = A ^ -1
		goto aT
	}
	eo = A | -2147483648
aT:
	if uint32(eo) <= uint32(en) {
		goto d9
	}
	if 4286578688 < uint32(B) {
		et = B
		goto aU
	}
	if B < 0 {
		et = B ^ -1
		goto aU
	}
	et = B | -2147483648
aU:
	if 4286578688 < uint32(l) {
		eu = l
		goto aV
	}
	if l < 0 {
		eu = l ^ -1
		goto aV
	}
	eu = l | -2147483648
aV:
	if uint32(et) < uint32(eu) {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 4286578688 < uint32(aI) {
		ev = aI
		goto aW
	}
	if aI < 0 {
		goto eb
	}
	ev = aI | -2147483648
aW:
	if 4286578688 < uint32(A) {
		ew = A
		goto aX
	}
	if A < 0 {
		ew = A ^ -1
		goto aX
	}
	ew = A | -2147483648
aX:
	if uint32(ew) <= uint32(ev) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
ec:
	*(*int32)(unsafe.Add(a, uint32(J))) = A
m:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)))
	h2 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h2
	*(*int32)(unsafe.Add(a, uint32(f))) = h1
	goto c
dT:
	dT = i ^ -1
	goto aA
dU:
	if 4286578688 < uint32(v) {
		dV = v
		goto aY
	}
	if v < 0 {
		dV = v ^ -1
		goto aY
	}
	dV = v | -2147483648
aY:
	if 4286578688 < uint32(i) {
		dW = i
		goto aZ
	}
	if i < 0 {
		dW = i ^ -1
		goto aZ
	}
	dW = i | -2147483648
aZ:
	if uint32(dW) <= uint32(dV) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4286578688 < uint32(ay) {
		dX = ay
		goto a0
	}
	if ay < 0 {
		goto ed
	}
	dX = ay | -2147483648
a0:
	if 4286578688 < uint32(ax) {
		dY = ax
		goto a1
	}
	if ax < 0 {
		dY = ax ^ -1
		goto a1
	}
	dY = ax | -2147483648
a1:
	if uint32(dY) <= uint32(dX) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	goto j
ed:
	dX = ay ^ -1
	goto a0
dV:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	goto dX
dW:
	d1 = az ^ -1
	goto aE
dY:
	d3 = j ^ -1
	goto aG
dZ:
	if 4286578688 < uint32(x) {
		d5 = x
		goto a2
	}
	if x < 0 {
		d5 = x ^ -1
		goto a2
	}
	d5 = x | -2147483648
a2:
	if 4286578688 < uint32(j) {
		d6 = j
		goto a3
	}
	if j < 0 {
		d6 = j ^ -1
		goto a3
	}
	d6 = j | -2147483648
a3:
	if uint32(d6) <= uint32(d5) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = x
	*(*int32)(unsafe.Add(a, uint32(b1))) = j
	aA = *(*int32)(unsafe.Add(a, uint32(bA)))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 4286578688 < uint32(aB) {
		d7 = aB
		goto a4
	}
	if aB < 0 {
		goto ee
	}
	d7 = aB | -2147483648
a4:
	if 4286578688 < uint32(aA) {
		d8 = aA
		goto a5
	}
	if aA < 0 {
		d8 = aA ^ -1
		goto a5
	}
	d8 = aA | -2147483648
a5:
	if uint32(d8) <= uint32(d7) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = aB
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	goto k
ee:
	d7 = aB ^ -1
	goto a4
d0:
	*(*int32)(unsafe.Add(a, uint32(bA))) = x
	goto d2
d1:
	eb = aC ^ -1
	goto aK
d3:
	ed = k ^ -1
	goto aM
d4:
	if 4286578688 < uint32(z) {
		ef = z
		goto a6
	}
	if z < 0 {
		ef = z ^ -1
		goto a6
	}
	ef = z | -2147483648
a6:
	if 4286578688 < uint32(k) {
		eg = k
		goto a7
	}
	if k < 0 {
		eg = k ^ -1
		goto a7
	}
	eg = k | -2147483648
a7:
	if uint32(eg) <= uint32(ef) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = z
	*(*int32)(unsafe.Add(a, uint32(b0))) = k
	aD = *(*int32)(unsafe.Add(a, uint32(bB)))
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 4286578688 < uint32(aE) {
		eh = aE
		goto a8
	}
	if aE < 0 {
		goto ef
	}
	eh = aE | -2147483648
a8:
	if 4286578688 < uint32(aD) {
		ei = aD
		goto a9
	}
	if aD < 0 {
		ei = aD ^ -1
		goto a9
	}
	ei = aD | -2147483648
a9:
	if uint32(ei) <= uint32(eh) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = aE
	*(*int32)(unsafe.Add(a, uint32(J))) = aD
	goto l
ef:
	eh = aE ^ -1
	goto a8
d5:
	*(*int32)(unsafe.Add(a, uint32(bB))) = z
	goto d7
d6:
	el = aF ^ -1
	goto aQ
d8:
	en = l ^ -1
	goto aS
d9:
	if 4286578688 < uint32(B) {
		ep = B
		goto ba
	}
	if B < 0 {
		ep = B ^ -1
		goto ba
	}
	ep = B | -2147483648
ba:
	if 4286578688 < uint32(l) {
		eq = l
		goto bb
	}
	if l < 0 {
		eq = l ^ -1
		goto bb
	}
	eq = l | -2147483648
bb:
	if uint32(eq) <= uint32(ep) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 4286578688 < uint32(aH) {
		er = aH
		goto bc
	}
	if aH < 0 {
		goto eg
	}
	er = aH | -2147483648
bc:
	if 4286578688 < uint32(aG) {
		es = aG
		goto bd
	}
	if aG < 0 {
		es = aG ^ -1
		goto bd
	}
	es = aG | -2147483648
bd:
	if uint32(es) <= uint32(er) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	goto m
eg:
	er = aH ^ -1
	goto bc
ea:
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	goto ec
eb:
	ev = aI ^ -1
	goto aW
b5:
	ex = n ^ -1
	goto u
b6:
	if 4286578688 < uint32(D) {
		ez = D
		goto be
	}
	if D < 0 {
		ez = D ^ -1
		goto be
	}
	ez = D | -2147483648
be:
	if 4286578688 < uint32(n) {
		eA = n
		goto bf
	}
	if n < 0 {
		eA = n ^ -1
		goto bf
	}
	eA = n | -2147483648
bf:
	if uint32(eA) <= uint32(ez) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4286578688 < uint32(aK) {
		eB = aK
		goto bg
	}
	if aK < 0 {
		goto eh
	}
	eB = aK | -2147483648
bg:
	if 4286578688 < uint32(aJ) {
		eC = aJ
		goto bh
	}
	if aJ < 0 {
		eC = aJ ^ -1
		goto bh
	}
	eC = aJ | -2147483648
bh:
	if uint32(eC) <= uint32(eB) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto c
eh:
	eB = aK ^ -1
	goto bg
b7:
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	goto b9
b8:
	eF = aL ^ -1
	goto y
bi:
	cp = fg
	U = hD
	bU = aT
	V = cm
	bV = aU
	bW = 0
	goto o
ei:
	hC = e
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = hC - 4
	bT = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 4286578688 < uint32(bT) {
		fq = bT
		goto bj
	}
	if bT < 0 {
		goto ek
	}
	fq = bT | -2147483648
bj:
	if uint32(aU) <= uint32(fq) {
		hC = fp
		goto ej
	}
	hD = fp
	goto bi
bk:
	co = e
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(co) <= uint32(cn) {
		cp = fj
		U = co
		bU = fk
		V = cn
		bV = fl
		bW = fm
		goto o
	}
	fn = co - 4
	bS = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 4286578688 < uint32(bS) {
		fo = bS
		goto bl
	}
	if bS < 0 {
		goto em
	}
	fo = bS | -2147483648
bl:
	if uint32(hB) <= uint32(fo) {
		co = fn
		goto el
	}
	cp = fj
	U = fn
	bU = fk
	V = cn
	bV = fl
	bW = fm
	goto o
A:
	h7 = base.B2i32(0 <= d)
	if 0 <= d {
		goto en
	}
	hx = c
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = hx + 4
	aW = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 4286578688 < uint32(aW) {
		ff = aW
		goto bm
	}
	if aW < 0 {
		goto ep
	}
	ff = aW | -2147483648
bm:
	if uint32(ff) < uint32(aU) {
		hx = fe
		goto eo
	}
	fg = aW
	cm = fe
eq:
	if cm-4 != c {
		goto er
	}
	hz = 0
	if d < hz {
		goto es
	}
	hA = aT
et:
	fj = fg
	fk = aT
	cn = cm
	fl = aU
	fm = hz
	hB = hA
	goto bk
b:
	if uint32(o) < uint32(e) {
		goto eu
	}
	ck = e
ev:
	if uint32(o) < uint32(ck) {
		goto ew
	}
	fa = o
ex:
	fb = fa - 4
	if fb != c {
		goto ey
	}
ez:
	*(*int32)(unsafe.Add(a, uint32(fb))) = d
	c = fa
	a6 = bC
	a7 = 0
	goto n
eA:
	aO = c + 4
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aO) {
		o = aO
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 4286578688 < uint32(bN) {
		eY = bN
		goto bn
	}
	if bN < 0 {
		goto eC
	}
	eY = bN | -2147483648
bn:
	if uint32(eY) <= uint32(bF) {
		aO = aO + 4
		goto eB
	}
	o = aO
	goto b
eD:
	if 4286578689 <= uint32(d) {
		goto eE
	}
	if 0 <= d {
		goto eF
	}
	hk = c
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = hk + 4
	bM = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 4286578688 < uint32(bM) {
		eX = bM
		goto bo
	}
	if bM < 0 {
		goto eH
	}
	eX = bM | -2147483648
bo:
	if uint32(eX) <= uint32(bG) {
		hk = eW
		goto eG
	}
	o = eW
	goto b
eI:
	eL = d
	eM = d ^ -1
	goto cb
ca:
	bD = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if 4286578688 < uint32(bD) {
		cj = bD
		goto bp
	}
	if bD < 0 {
		goto eJ
	}
	cj = bD | -2147483648
bp:
	h3 = base.B2i32(4286578688 < uint32(d))
	if h3 == 0 {
		goto eK
	}
	if uint32(cj) < uint32(d) {
		goto eI
	}
	hd = d
eL:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 4286578688 < uint32(bE) {
		eI = bE
		goto bq
	}
	if bE < 0 {
		goto eM
	}
	eI = bE | -2147483648
bq:
	bF = d | -2147483648
	bG = d ^ -1
	if uint32(hd) < uint32(eI) {
		goto eD
	}
	if 4286578689 <= uint32(d) {
		goto eN
	}
	if 0 <= d {
		goto eA
	}
	aN = c + 4
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aN) {
		o = aN
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 4286578688 < uint32(bI) {
		eK = bI
		goto br
	}
	if bI < 0 {
		goto eP
	}
	eK = bI | -2147483648
br:
	if uint32(eK) <= uint32(bG) {
		aN = aN + 4
		goto eO
	}
	o = aN
	goto b
eJ:
	cj = bD ^ -1
	goto bp
eK:
	hb = d ^ -1
	hc = d | -2147483648
	if d < 0 {
		goto eQ
	}
	eH = hc
eR:
	if uint32(eH) <= uint32(cj) {
		hd = eH
		goto eL
	}
	aT = hc
	aU = hb
	goto A
eQ:
	eH = hb
	goto eR
eM:
	eI = bE ^ -1
	goto bq
eN:
	aM = c + 4
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aM) {
		o = aM
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 4286578688 < uint32(bH) {
		eJ = bH
		goto bs
	}
	if bH < 0 {
		goto eT
	}
	eJ = bH | -2147483648
bs:
	if uint32(eJ) <= uint32(d) {
		aM = aM + 4
		goto eS
	}
	o = aM
	goto b
eT:
	eJ = bH ^ -1
	goto bs
eP:
	eK = bI ^ -1
	goto br
cd:
	eO = T ^ -1
	goto B
ce:
	fj = T
	fk = eL
	cn = hg
	fl = eM
	fm = 1
	hB = d
	goto bk
cg:
	eR = bJ ^ -1
	goto C
eE:
	hi = c
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = hi + 4
	bK = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 4286578688 < uint32(bK) {
		eT = bK
		goto bt
	}
	if bK < 0 {
		goto eV
	}
	eT = bK | -2147483648
bt:
	if uint32(eT) <= uint32(d) {
		hi = eS
		goto eU
	}
	o = eS
	goto b
eV:
	eT = bK ^ -1
	goto bt
eF:
	hj = c
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = hj + 4
	bL = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 4286578688 < uint32(bL) {
		eV = bL
		goto bu
	}
	if bL < 0 {
		goto eX
	}
	eV = bL | -2147483648
bu:
	if uint32(eV) <= uint32(bF) {
		hj = eU
		goto eW
	}
	o = eU
	goto b
eX:
	eV = bL ^ -1
	goto bu
eH:
	eX = bM ^ -1
	goto bo
eC:
	eY = bN ^ -1
	goto bn
eu:
	if d < 0 {
		goto eY
	}
	hl = bF
eZ:
	if 4286578688 < uint32(d) {
		goto e0
	}
	hm = hl
e1:
	hn = e
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = hn - 4
	bO = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 4286578688 < uint32(bO) {
		e0 = bO
		goto bv
	}
	if bO < 0 {
		goto e3
	}
	e0 = bO | -2147483648
bv:
	if uint32(hm) < uint32(e0) {
		hn = eZ
		goto e2
	}
	ck = eZ
	goto ev
eY:
	hl = bG
	goto eZ
e0:
	hm = d
	goto e1
e3:
	e0 = bO ^ -1
	goto bv
ew:
	if d < 0 {
		goto e4
	}
	ho = bF
e5:
	if 4286578688 < uint32(d) {
		goto e6
	}
	hp = ho
e7:
	h4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	h5 = *(*int32)(unsafe.Add(a, uint32(o)))
	bP = o
	hq = h5
	hr = h4
	e1 = ck
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hr
	*(*int32)(unsafe.Add(a, uint32(e1))) = hq
	if 4286578689 <= uint32(d) {
		goto e9
	}
	if 0 <= d {
		goto fa
	}
	hu = bP
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = hu + 4
	aR = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 4286578688 < uint32(aR) {
		e7 = aR
		goto bw
	}
	if aR < 0 {
		goto fc
	}
	e7 = aR | -2147483648
bw:
	if uint32(e7) <= uint32(bG) {
		hu = e6
		goto fb
	}
	bQ = e6
	e8 = aR
bx:
	hv = e1
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = hv - 4
	aS = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 4286578688 < uint32(aS) {
		e9 = aS
		goto by
	}
	if aS < 0 {
		goto fe
	}
	e9 = aS | -2147483648
by:
	if uint32(hp) < uint32(e9) {
		hv = cl
		goto fd
	}
	if uint32(bQ) < uint32(cl) {
		bP = bQ
		hq = e8
		hr = aS
		e1 = cl
		goto e8
	}
	fa = bQ
	goto ex
e4:
	ho = bG
	goto e5
e6:
	hp = d
	goto e7
e9:
	hs = bP
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = hs + 4
	aP = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 4286578688 < uint32(aP) {
		e3 = aP
		goto bz
	}
	if aP < 0 {
		goto fg
	}
	e3 = aP | -2147483648
bz:
	if uint32(e3) <= uint32(d) {
		hs = e2
		goto ff
	}
	bQ = e2
	e8 = aP
	goto bx
fg:
	e3 = aP ^ -1
	goto bz
fa:
	ht = bP
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = ht + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 4286578688 < uint32(aQ) {
		e5 = aQ
		goto bA
	}
	if aQ < 0 {
		goto fi
	}
	e5 = aQ | -2147483648
bA:
	if uint32(e5) <= uint32(bF) {
		ht = e4
		goto fh
	}
	bQ = e4
	e8 = aQ
	goto bx
fi:
	e5 = aQ ^ -1
	goto bA
fc:
	e7 = aR ^ -1
	goto bw
fe:
	e9 = aS ^ -1
	goto by
ey:
	h6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h6
	goto ez
en:
	hw = c
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = hw + 4
	aV = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 4286578688 < uint32(aV) {
		fd = aV
		goto bB
	}
	if aV < 0 {
		goto fk
	}
	fd = aV | -2147483648
bB:
	if uint32(fd) < uint32(aT) {
		hw = fc
		goto fj
	}
	fg = aV
	cm = fc
	goto eq
fk:
	fd = aV ^ -1
	goto bB
ep:
	ff = aW ^ -1
	goto bm
er:
	if h7 == 0 {
		goto ei
	}
	hy = e
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = hy - 4
	bR = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 4286578688 < uint32(bR) {
		fi = bR
		goto bC
	}
	if bR < 0 {
		goto fm
	}
	fi = bR | -2147483648
bC:
	if uint32(aT) <= uint32(fi) {
		hy = fh
		goto fl
	}
	hD = fh
	goto bi
fm:
	fi = bR ^ -1
	goto bC
es:
	hA = aU
	goto et
em:
	fo = bS ^ -1
	goto bl
ek:
	fq = bT ^ -1
	goto bj
ch:
	if d < 0 {
		goto fn
	}
	hE = bU
fo:
	if bW != 0 {
		goto fp
	}
	hF = hE
fq:
	h8 = *(*int32)(unsafe.Add(a, uint32(U)))
	bX = V
	hG = cp
	hH = h8
	fr = U
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hH
	*(*int32)(unsafe.Add(a, uint32(fr))) = hG
	if bW != 0 {
		goto fs
	}
	if 0 <= d {
		goto ft
	}
	hK = bX
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = hK + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 4286578688 < uint32(aZ) {
		fx = aZ
		goto bD
	}
	if aZ < 0 {
		goto fv
	}
	fx = aZ | -2147483648
bD:
	if uint32(fx) < uint32(bV) {
		hK = fw
		goto fu
	}
	bY = fw
	fy = aZ
bE:
	hL = fr
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = hL - 4
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 4286578688 < uint32(a0) {
		fz = a0
		goto bF
	}
	if a0 < 0 {
		goto fx
	}
	fz = a0 | -2147483648
bF:
	if uint32(hF) <= uint32(fz) {
		hL = cq
		goto fw
	}
	if uint32(bY) < uint32(cq) {
		bX = bY
		hG = fy
		hH = a0
		fr = cq
		goto fr
	}
	bZ = bY
	goto ci
fn:
	hE = bV
	goto fo
fp:
	hF = d
	goto fq
fs:
	hI = bX
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = hI + 4
	aX = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 4286578688 < uint32(aX) {
		ft = aX
		goto bG
	}
	if aX < 0 {
		goto fz
	}
	ft = aX | -2147483648
bG:
	if uint32(ft) < uint32(d) {
		hI = fs
		goto fy
	}
	bY = fs
	fy = aX
	goto bE
fz:
	ft = aX ^ -1
	goto bG
ft:
	hJ = bX
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = hJ + 4
	aY = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 4286578688 < uint32(aY) {
		fv = aY
		goto bH
	}
	if aY < 0 {
		goto fB
	}
	fv = aY | -2147483648
bH:
	if uint32(fv) < uint32(bU) {
		hJ = fu
		goto fA
	}
	bY = fu
	fy = aY
	goto bE
fB:
	fv = aY ^ -1
	goto bH
fv:
	fx = aZ ^ -1
	goto bD
fx:
	fz = a0 ^ -1
	goto bF
cj:
	h9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h9
	goto ck
cl:
	m.StepsLeft = b - 1
	hM = Fn6388(m, c, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ia = Fn6388(m, bZ, e)
	a = m.M
	b = m.StepsLeft
	if ia != 0 {
		goto fC
	}
	if hM != 0 {
		c = bZ
		a6 = bC
		goto n
	}
	goto cm
fC:
	if hM == 0 {
		fJ = c
		e = a1
		fK = bC
		fL = a7
		goto bM
	}
	goto a
bZ:
	fD = H ^ -1
	goto s
b0:
	fE = R ^ -1
	goto t
b1:
	if 4286578689 <= uint32(H) {
		goto fD
	}
	if H < 0 {
		goto fE
	}
	hR = R
	ct = a2
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = hR
	a5 = *(*int32)(unsafe.Add(a, uint32(ct-8)))
	if 4286578688 < uint32(a5) {
		fH = a5
		goto bI
	}
	if a5 < 0 {
		goto fG
	}
	fH = a5 | -2147483648
bI:
	hS = ct - 4
	if uint32(H|-2147483648) < uint32(fH) {
		hR = a5
		ct = hS
		goto fF
	}
	fI = hS
bJ:
	*(*int32)(unsafe.Add(a, uint32(fI))) = H
	goto b2
fD:
	hN = R
	cr = a2
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hN
	a3 = *(*int32)(unsafe.Add(a, uint32(cr-8)))
	if 4286578688 < uint32(a3) {
		fF = a3
		goto bK
	}
	if a3 < 0 {
		goto fI
	}
	fF = a3 | -2147483648
bK:
	hO = cr - 4
	if uint32(H) < uint32(fF) {
		hN = a3
		cr = hO
		goto fH
	}
	fI = hO
	goto bJ
fI:
	fF = a3 ^ -1
	goto bK
fE:
	hP = R
	cs = a2
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hP
	a4 = *(*int32)(unsafe.Add(a, uint32(cs-8)))
	if 4286578688 < uint32(a4) {
		fG = a4
		goto bL
	}
	if a4 < 0 {
		goto fK
	}
	fG = a4 | -2147483648
bL:
	hQ = cs - 4
	if uint32(H^-1) < uint32(fG) {
		hP = a4
		cs = hQ
		goto fJ
	}
	fI = hQ
	goto bJ
fK:
	fG = a4 ^ -1
	goto bL
fG:
	fH = a5 ^ -1
	goto bI
}
func Fn6502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var ok uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ol, c, ae, om, x, on, oo, op, K, oq, g4, or, c2, g5, g6 int32
	var g7, os, g8, bk, c3, bl, bm, g9, c4, ot, ou, c5, ov, ha, hb, hc int32
	var hd, he, c6, hf, c7, hg, hh, c8, hi, bn, c9, da, ow, ox, db, oy int32
	var hj, hk, dc, hl, dd, hm, Q, R, oz, hn, y, i, ho, oA, af, hp int32
	var hq, de, oB, oC, oD, hr, oE, df, aE, oF, oG, n, dg, oH, oI, oJ int32
	var bo, oK, oL, hs, oM, oN, ht, dh, hu, oO, oP, hv, oQ, oR, hw, oS int32
	var di, oT, oU, oV, oW, dj, dk, dl, dm, oX, hx, oY, hy, oZ, o0, o1 int32
	var o2, bp, o3, o4, o5, o6, hz, dn, o7, o8, o9, pa, pb, pc, pd, pe int32
	var hA, pf, ag, pg, hB, do, ph, pi, hC, pj, hD, dp, hE, pk, hF, pl int32
	var dq, dr, pm, pn, hG, po, hH, ds, hI, pp, pq, pr, hJ, ps, pt, pu int32
	var pv, pw, px, dt, py, z, pz, pA, hK, bq, hL, hM, hN, hO, br, hP int32
	var hQ, hR, hS, pB, hT, du, pC, pD, hU, hV, aF, hW, dv, hX, bs, hY int32
	var hZ, h0, h1, bt, h2, h3, h4, h5, pE, h6, pF, dw, pG, pH, pI, d int32
	var h7, pJ, u, pK, pL, h8, dx, bu, h9, ia, pM, pN, pO, dy, pP, ib int32
	var pQ, ic, aG, q, S, ah, id, dz, pR, dA, ie, aH, ig, bv, dB, bw int32
	var dC, dD, ih, ii, pS, ij, ik, il, im, dE, in, dF, dG, io, ip, iq int32
	var dH, ir, dI, dJ, bx, by, bz, dK, is, it, iu, pT, iv, dL, iw, ix int32
	var iy, dM, dN, dO, dP, dQ, bA, bB, iz, iA, iB, dR, dS, dT, dU, dV int32
	var bC, bD, iC, iD, iE, dW, dX, dY, iF, pU, pV, pW, pX, pY, pZ, p0 int32
	var T, p1, p2, p3, iG, p4, p5, p6, p7, iH, p8, p9, iI, U, qa, bE int32
	var dZ, iJ, d0, qb, bF, qc, qd, qe, A, iK, ai, qf, qg, qh, qi, d1 int32
	var iL, iM, iN, bG, qj, bH, d2, qk, aI, d3, iO, ql, iP, E, aJ, iQ int32
	var iR, qm, qn, iS, qo, qp, qq, iT, d4, iU, qr, iV, aj, qs, qt, qu int32
	var d5, qv, qw, d6, qx, qy, iW, qz, iX, L, qA, iY, iZ, qB, i0, aK int32
	var bI, qC, d7, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, i1, i2, qN int32
	var bJ, d8, qO, i3, qP, i4, aL, bK, qQ, d9, qR, qS, qT, qU, qV, qW int32
	var qX, qY, qZ, q0, i5, i6, i7, i8, i9, q1, q2, q3, o, q4, ja, q5 int32
	var q6, q7, q8, jb, jc, q9, ra, rb, rc, bL, rd, re, jd, F, rf, rg int32
	var je, rh, ak, ri, jf, ea, rj, rk, jg, rl, jh, eb, ji, rm, jj, rn int32
	var ec, ed, ro, rp, jk, rq, jl, ee, jm, rr, rs, rt, jn, ru, rv, rw int32
	var rx, ry, rz, ef, rA, v, rB, jo, jp, eg, jq, bM, jr, js, jt, ju int32
	var bN, jv, jw, jx, jy, rC, jz, rD, eh, rE, rF, rG, f, jA, rH, aM int32
	var rI, rJ, jB, jC, bO, jD, jE, rK, rL, rM, ei, rN, jF, rO, aN, r int32
	var V, al, jG, ej, rP, ek, jH, aO, jI, bP, el, bQ, em, en, jJ, jK int32
	var rQ, jL, jM, jN, jO, eo, jP, ep, eq, jQ, jR, jS, er, jT, es, et int32
	var bR, bS, bT, eu, jU, jV, jW, rR, jX, ev, jY, jZ, j0, ew, ex, ey int32
	var ez, eA, bU, bV, j1, j2, j3, eB, eC, eD, eE, eF, bW, bX, j4, j5 int32
	var j6, eG, eH, eI, j7, rS, rT, eJ, rU, h, j8, am, j9, ka, bY, aP int32
	var rV, kb, bZ, rW, eK, b0, aQ, aR, aS, rX, rY, eL, eM, b1, b2, rZ int32
	var eN, b3, aT, eO, eP, r0, r1, eQ, eR, kc, r2, r3, kd, r4, eS, an int32
	var aU, b4, r5, r6, r7, ke, b5, r8, eT, b6, aV, W, b7, r9, sa, eU int32
	var eV, sb, sc, b8, eW, G, sd, b9, se, eX, ca, p, cb, sf, eY, eZ int32
	var ao, aW, sg, aX, kf, kg, cc, kh, cd, e0, ki, kj, e1, sh, kk, kl int32
	var km, kn, ce, e2, e3, si, ko, kp, kq, kr, sj, cf, sk, sl, ap, aq int32
	var ks, kt, ku, kv, sm, sn, so, sp, sq, sr, e4, kw, e5, ar, kx, cg int32
	var aY, ss, ky, ch, st, e6, ci, aZ, a0, a1, su, sv, e7, e8, cj, ck int32
	var sw, e9, cl, a2, fa, fb, sx, sy, fc, fd, kz, sz, sA, kA, sB, fe int32
	var cm, sC, sD, sE, sF, ff, kB, a3, sG, fg, sH, fh, kC, kD, kE, fi int32
	var fj, kF, kG, sI, kH, kI, sJ, cn, sK, sL, co, sM, sN, sO, sP, sQ int32
	var kJ, sR, as, sS, kK, fk, sT, sU, kL, sV, kM, fl, kN, sW, kO, sX int32
	var fm, fn, sY, sZ, kP, s0, kQ, fo, kR, s1, s2, s3, kS, s4, s5, s6 int32
	var s7, s8, s9, fp, ta, w, cp, tb, kT, kU, fq, kV, cq, kW, kX, kY int32
	var kZ, cr, k0, k1, k2, k3, tc, k4, td, fr, te, tf, tg, g, k5, th int32
	var a4, fs, ti, tj, k6, k7, cs, k8, k9, tk, tl, tm, ft, tn, la, to int32
	var a5, s, X, at, lb, fu, tp, fv, lc, a6, ld, ct, fw, cu, fx, fy int32
	var le, lf, tq, lg, lh, li, lj, fz, lk, fA, fB, ll, lm, ln, fC, lo int32
	var fD, fE, cv, cw, cx, fF, lp, lq, lr, tr, ls, fG, lt, lu, lv, fH int32
	var fI, fJ, fK, fL, cy, cz, lw, lx, ly, fM, fN, fO, fP, fQ, cA, cB int32
	var lz, lA, lB, fR, fS, fT, lC, lD, ts, Y, fU, tt, a7, tu, cC, lE int32
	var tv, tw, tx, ty, tz, fV, lF, fW, tA, tB, lG, lH, tC, N, lI, lJ int32
	var Z, lK, fX, lL, lM, fY, tD, fZ, tE, tF, tG, au, lN, lO, lP, lQ int32
	var f0, f1, tH, cD, tI, tJ, tK, tL, tM, f2, f3, tN, tO, lR, tP, lS int32
	var lT, f4, lU, tQ, a8, lV, f5, lW, cE, lX, lY, lZ, l7, cF, l8, l9 int32
	var ma, mb, tR, mc, tS, f6, tT, tU, tV, e, md, tW, j, tX, tY, me int32
	var cG, cH, mf, mg, tZ, t0, t1, f7, t2, mh, t3, mi, a9, t, aa, av int32
	var mj, f8, t4, f9, mk, ba, ml, cI, ga, cJ, gb, gc, mm, mn, t5, mo int32
	var mp, mq, mr, gd, ms, ge, gf, mt, mu, mv, gg, mw, gh, gi, cK, cL int32
	var cM, gj, mx, my, mz, t6, mA, gk, mB, mC, mD, gl, gm, gn, gp, gq int32
	var cN, cO, mE, mF, mG, gr, gs, gt, gu, gv, cP, cQ, mH, mI, mJ, gw int32
	var gx, gy, mK, t7, cR, t8, t9, ua, mL, mM, mN, ub, uc, gz, ud, k int32
	var bb, mO, mP, ue, uf, bc, gA, mQ, gB, ug, aw, gC, mR, mS, uh, gD int32
	var ui, mT, uj, gE, uk, mU, mV, ul, bd, um, un, ax, cS, mW, uo, mX int32
	var up, uq, ur, us, mY, B, ut, mZ, ay, uu, uv, uw, ux, gF, m0, m1 int32
	var m2, cT, m3, m4, uy, be, gG, m5, uz, m6, H, bf, m7, m8, uA, uB int32
	var m9, uC, uD, uE, na, gH, nb, uF, nc, az, uG, uH, uI, gI, uJ, uK int32
	var gJ, uL, uM, nd, uN, ne, O, uO, uP, cU, nf, gK, uQ, uR, ng, uS int32
	var nh, gL, ni, uT, nj, uU, uV, uW, gM, uX, nk, nl, nm, uY, nn, bg int32
	var cV, uZ, gN, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, no, np, ab int32
	var nq, va, vb, nr, gO, ns, gP, vc, vd, ve, gQ, nt, nu, nv, gR, vf int32
	var vg, nw, nx, vh, bh, cW, vi, gS, vj, vk, vl, vm, vn, vo, vp, vq int32
	var vr, vs, gT, aA, ny, vt, gU, vu, gV, vv, cX, vw, nz, vx, nA, bi int32
	var cY, vy, gW, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, nB, nC, nD int32
	var nE, vJ, nF, bj, cZ, vK, gX, vL, vM, vN, vO, vP, vQ, vR, vS, vT int32
	var vU, nG, nH, nI, C, vV, vW, D int32
	var vX, vY, vZ, v0, nJ, nK, nL, nM, nN, nO, nP, nQ, v1, nR, gY, v2 int64
	var nS, gZ, v3, v4, v5, nT, v6, nU, v7, nV, nW, nX, nY, nZ, n0, c0 int64
	var n1, n2, n3, v8, c1, n4, n5, n6, n7, n8, n9, l, aB, v9, oa, ob int64
	var oc, wa, wb, od, g0, oe, g1, aC, wc, aD, wd, we, wf, of, g2, og int64
	var g3, wg int64
	var oh, ac, oi, I, oj float64
	var P, J float32
	_, _, _, _, _, _, _, _, _, _ = rV, r2, r4, r7, sb, sc, sf, ss, sz, sB
	ad = 0
	ol = m.G0
	c = ol - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	om = m.G0
	x = om - 16
	m.G0 = x
	on = *(*int32)(unsafe.Add(a, uint32(ae)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+4))
	K = *(*int32)(unsafe.Add(a, uint32(op)+656))
	if K == ad {
		y = ad
		goto A
	}
	oq = *(*int32)(unsafe.Add(a, uint32(K)+140))
	if oq == 0 {
		y = ad
		goto A
	}
	g4 = x + 8
	m.StepsLeft = b - 1
	or = Fn1424(m, ae, g4)
	a = m.M
	b = m.StepsLeft
	if or == 0 {
		y = ad
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+136))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+128)))
	if c2 != 0 {
		goto a7
	}
	g6 = 0
a8:
	g7 = -2
	os = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g8 = os * -1640531527
	if uint32(g8) <= 1 {
		goto a9
	}
	bk = g8 & g7
ba:
	c3 = int32(uint32(bk) >> (uint(g5) % 32))
	bl = c2 + g6<<2 + c3*24
	bm = c2 + c3<<2
	g9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if g9 == 0 {
		Q = bm
		R = bl
		goto k
	}
	if g9&-2 != bk {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if c4 == ae {
		Q = bm
		R = bl
		goto k
	}
	if c4 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ot = Fn1424(m, c4, x)
	a = m.M
	b = m.StepsLeft
	if ot == 0 {
		goto B
	}
	vX = *(*int64)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	ou = Fn1423(m, ae, g4)
	a = m.M
	b = m.StepsLeft
	if ou == 0 {
		goto bb
	}
	vY = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if vX == vY {
		Q = bm
		R = bl
		goto k
	}
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+136))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(K)+128)))
	ha = 32 - ov
	if c5 != 0 {
		goto bc
	}
	hb = 0
bd:
	hc = 2
	hd = -1
	he = int32(int64(hd<<(uint(ha)%32)) ^ int64(hd))
	c6 = he & (c3 + 1)
	hf = c5 + hb<<(uint(hc)%32) + c6*24
	c7 = c5 + c6<<(uint(hc)%32)
	hg = *(*int32)(unsafe.Add(a, uint32(c7)))
	if hg == 0 {
		Q = c7
		R = hf
		goto k
	}
	hh = c6
	c8 = c7
	hi = hg
	bn = hf
	c9 = 2
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hi&-2 != bk {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(bn)))
	if da == ae {
		Q = c8
		R = bn
		goto k
	}
	if da == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	ow = Fn1424(m, da, x)
	a = m.M
	b = m.StepsLeft
	if ow == 0 {
		goto C
	}
	vZ = *(*int64)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	ox = Fn1423(m, ae, x+8)
	a = m.M
	b = m.StepsLeft
	if ox == 0 {
		goto bf
	}
	v0 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if vZ == v0 {
		Q = c8
		R = bn
		goto k
	}
C:
	db = *(*int32)(unsafe.Add(a, uint32(K)+136))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(K)+128)))
	if db != 0 {
		goto bg
	}
	hj = 0
bh:
	hk = 2
	dc = (hh + c9) & he
	hl = db + hj<<(uint(hk)%32) + dc*24
	dd = db + dc<<(uint(hk)%32)
	hm = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hm != 0 {
		hh = dc
		c8 = dd
		hi = hm
		bn = hl
		c9 = c9 + 1
		goto be
	}
	Q = dd
	R = hl
k:
	oz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1 < uint32(oz) {
		goto bi
	}
	hn = 0
bj:
	y = hn
A:
	m.G0 = x + 16
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	ho = *(*int32)(unsafe.Add(a, uint32(i)))
	oA = *(*int32)(unsafe.Add(a, uint32(ho)))
	af = *(*int32)(unsafe.Add(a, uint32(oA)))
	if base.B2i32(af != 25511584)&base.B2i32(af != 25511488) == 0 {
		goto bk
	}
	if af != 25511608 {
		goto bl
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc)+6)))
	if pd&2 != 0 {
		goto D
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+8)))
	if pe&2 != 0 {
		goto D
	}
	D = 1
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return D
bf:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	g6 = int32(1) << (uint(32-g5) % 32)
	goto a8
a9:
	bk = g7
	goto ba
bc:
	hb = int32(1) << (uint(ha) % 32)
	goto bd
bg:
	hj = int32(1) << (uint(32-oy) % 32)
	goto bh
bi:
	hn = R + 8
	goto bj
bm:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+48))
	if f3 != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	hq = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hq
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hp
	de = *(*int32)(unsafe.Add(a, uint32(l2)))
	oB = *(*int32)(unsafe.Add(a, uint32(de)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	if oD == 25511584 {
		goto bp
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(de+32)))
	nL = *(*int64)(unsafe.Add(a, uint32(o6+16)))
	hz = base.I32_wrap_i64(nL)
	if nL&-4294967296 != -523986010112 {
		goto bq
	}
	dn = 0
br:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dn
	if dn != 0 {
		f2 = hz
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = hp
	D = 1
	goto g
bp:
	hr = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + hr
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = oE
	df = *(*int32)(unsafe.Add(a, uint32(de+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = df
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + hr
	aE = c + 20
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(df+16))))
	if oF&64 != 0 {
		goto bs
	}
	hy = *(*int32)(unsafe.Add(a, uint32(df+32)))
	oZ = *(*int32)(unsafe.Add(a, uint32(hy)+52))
	if oZ != 0 {
		bp = hy
		goto E
	}
	m.StepsLeft = b - 1
	o0 = Fn6760(m, l0, aE)
	a = m.M
	b = m.StepsLeft
	if o0 != 0 {
		goto ah
	}
	bp = 0
E:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bp
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	f2 = o5
	goto ag
ah:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1+32)))
	bp = o2
	goto E
bs:
	oG = m.G0
	n = oG - 48
	m.G0 = n
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	oH = *(*int32)(unsafe.Add(a, uint32(aE)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	bo = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(bo)+792))
	*(*int32)(unsafe.Add(a, uint32(bo)+792)) = oK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bo
	oL = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = oL
	hs = *(*int32)(unsafe.Add(a, uint32(aE)))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(hs+16))))
	if oM&8 != 0 {
		goto bt
	}
bu:
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n + 12
	dj = oN
	dk = l0 + 24
	dl = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = dg
	if dg != 0 {
		goto bv
	}
	hx = 0
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hx
	if dm != 0 {
		goto bx
	}
by:
	m.G0 = n + 48
	if dl != 0 {
		goto ah
	}
	bp = 0
	goto E
bz:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	ht = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ht
	dh = base.I32_wrap_i64(nJ)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dh
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = hu
	if dh == 0 {
		goto bB
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5688(m, n+32, oO, dh)
	a = m.M
	b = m.StepsLeft
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if oP == 0 {
		goto bz
	}
	nK = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = nK
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	oQ = *(*int32)(unsafe.Add(a, uint32(hv)+376))
	oR = *(*int32)(unsafe.Add(a, uint32(hv)+372))
	*(*int64)(unsafe.Add(a, uint32(n))) = nK
	m.StepsLeft = b - 1
	hw = Fn3242(m, oQ, l0, oR+8, n, aE)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		goto aj
	}
	oS = *(*int32)(unsafe.Add(a, uint32(aE)))
	di = *(*int32)(unsafe.Add(a, uint32(oS+32)))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(di)+41)))
	if oT&236 != 0 {
		goto aj
	}
	oU = *(*int32)(unsafe.Add(a, uint32(di)+44))
	*(*int32)(unsafe.Add(a, uint32(di)+44)) = oU | 16384
aj:
	oV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	oW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dj = oW
	dk = oV
	dl = hw
	goto ai
bt:
	nJ = *(*int64)(unsafe.Add(a, uint32(hs+48)))
	if nJ&-4294967296 == -489626271744 {
		goto bA
	}
	goto bu
bB:
	dj = hu
	dk = ht
	dl = 0
	goto ai
bv:
	oX = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	hx = oX
	goto bw
bx:
	oY = *(*int32)(unsafe.Add(a, uint32(dm)+792))
	*(*int32)(unsafe.Add(a, uint32(dm)+792)) = oY - 1
	goto by
bq:
	dn = hz
	goto br
bC:
	if af == 25511536 {
		goto bD
	}
	if af != 25511512 {
		goto bE
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(i)))
	sR = *(*int32)(unsafe.Add(a, uint32(kJ)))
	as = *(*int32)(unsafe.Add(a, uint32(sR)))
	if as == 25511584 {
		goto bF
	}
	if as == 25511488 {
		goto bG
	}
	if as == 25511608 {
		goto bH
	}
	if base.B2i32(as == 25511464)|base.B2i32(as == 25511512) != 0 {
		goto bI
	}
	if as != 25511536 {
		goto bJ
	}
bI:
	ta = *(*int32)(unsafe.Add(a, uint32(i+24)))
	w = ta
l:
	cp = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = w
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = tb
	kT = c + 12
	kU = *(*int32)(unsafe.Add(a, uint32(w)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	switch fq - 1 {
	case 0:
		goto bK
	case 1, 2, 3, 6:
		goto bL
	case 4, 5:
		k4 = 16777216
		goto bM
	case 7:
		goto bN
	default:
	}
F:
	k4 = 0
bM:
	m.StepsLeft = b - 1
	td = Fn5666(m, kT, fq, kU, k4)
	a = m.M
	b = m.StepsLeft
	g = td
bO:
	k5 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	th = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if k5 == th {
		Y = ad
		goto ak
	}
	a4 = k5
	fs = ad
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ti = *(*int32)(unsafe.Add(a, uint32(l3)))
	tj = *(*int32)(unsafe.Add(a, uint32(g)+52))
	k6 = tj + a4<<2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if ti == k7&-4 {
		Y = fs
		goto ak
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if cs&7 == 0 {
		goto G
	}
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(cs&1 == k8)|base.B2i32(uint32(k9) <= uint32(a4)) == k8 {
		goto bQ
	}
	ft = k7
bR:
	if ft&1 != 0 {
		goto bS
	}
	la = 0
	if base.B2i32(cs&2 == la)|(base.B2i32(cs&8 == la)|base.B2i32(uint32(ft) < 4))&base.B2i32(uint32(a4) < uint32(k9)) != 0 {
		goto G
	}
	to = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = to + 1
G:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = a4 + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if a5&16 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+36))
	X = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if s == X {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if a5&7 == 0 {
		goto bT
	}
	lc = a5 & 1
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(g)+42)))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a5&2 == 0 {
		goto bU
	}
	lo = a5 & 8
	fD = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if lc != 0 {
		goto bV
	}
	if lo != 0 {
		goto bW
	}
	fP = s
	fQ = at + s<<2
	cA = fD
	cB = a6
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 3 < uint32(lz) {
		goto b
	}
	if lz&1 != 0 {
		goto bY
	}
	if uint32(fP) < uint32(ct) {
		fR = cA
		fS = cB
		goto al
	}
	lB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = lB
	fR = lB
	fS = cB
al:
	fT = fP + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = fT
	if fT != X {
		fP = fT
		fQ = fQ + 4
		cA = fR
		cB = fS
		goto bX
	}
b:
	lC = fs + 1
	lD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ts = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if lD != ts {
		a4 = lD
		fs = lC
		goto bP
	}
	Y = lC
ak:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	tt = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = tt
	if l4 == 0 {
		goto am
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(fU)))
	tu = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(tu+16)))
	lE = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(Y) < uint32(lE) {
		fV = a7
		goto an
	}
	tv = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if uint32(tv) <= uint32(Y) {
		fV = a7
		goto an
	}
	tw = *(*int32)(unsafe.Add(a, uint32(cC)+96))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+288))
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+344))
	v7 = int64(*(*uint32)(unsafe.Add(a, uint32(cC+ty+(Y-lE)*20)+176)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = v7 | -498216206336
	tz = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = tz
an:
	lF = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	if uint32(Y) < uint32(lF) {
		goto ao
	}
	fW = Y - lF
	tA = *(*int32)(unsafe.Add(a, uint32(cC)+136))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	lG = *(*int32)(unsafe.Add(a, uint32(tB)+288))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+144))
	if uint32(fW) < uint32(lH) {
		goto bZ
	}
	tH = m.G0
	cD = tH - 16
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = lH
	*(*int32)(unsafe.Add(a, uint32(cD))) = fW
	m.StepsLeft = b - 1
	tI = Fn10873(m, 8584077, cD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = tI
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hA = *(*int32)(unsafe.Add(a, uint32(i)))
	pf = *(*int32)(unsafe.Add(a, uint32(hA)))
	ag = *(*int32)(unsafe.Add(a, uint32(pf)))
	if ag == 25511584 {
		goto b0
	}
	if ag == 25511488 {
		goto b1
	}
	if ag == 25511608 {
		goto b2
	}
	if base.B2i32(ag == 25511464)|base.B2i32(ag == 25511512) != 0 {
		goto b3
	}
	if ag != 25511536 {
		goto b4
	}
b3:
	py = *(*int32)(unsafe.Add(a, uint32(i+24)))
	z = py
m:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = z
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = pz
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	switch pA - 1 {
	case 0:
		goto b5
	case 1, 2, 3, 6:
		goto b6
	case 4, 5:
		hT = 16777216
		goto b7
	case 7:
		goto b8
	default:
	}
H:
	hT = 0
b7:
	hU = hT
b9:
	hV = c + 12
	aF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hW = *(*int32)(unsafe.Add(a, uint32(aF)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	switch dv - 1 {
	case 0:
		goto ca
	case 1, 2, 3, 6:
		goto cb
	case 4, 5:
		h6 = 16777216
		goto cc
	case 7:
		goto cd
	default:
	}
I:
	h6 = 0
cc:
	m.StepsLeft = b - 1
	pF = Fn5666(m, hV, dv, hW, h6)
	a = m.M
	b = m.StepsLeft
	d = pF
ce:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	pJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if h7 == pJ {
		goto J
	}
	u = h7
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l3)))
	pL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	h8 = pL + u<<2
	dx = *(*int32)(unsafe.Add(a, uint32(h8)))
	if pK != dx&-4 {
		goto cg
	}
	if l4 != 0 {
		goto ap
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(pV) {
		goto p
	}
	pW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(u) < uint32(pW) {
		goto p
	}
	pX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(u) < uint32(pX) {
		goto p
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(u) < uint32(pY) {
		goto p
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(pZ) <= uint32(u) {
		goto p
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if p0&32 == 0 {
		goto ch
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(d)+36))
	p1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(T) < uint32(p1) {
		U = 0
		goto n
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(T) < uint32(p2) {
		goto ci
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(T) < uint32(p4) {
		U = 2
		goto n
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(T) < uint32(p5) {
		U = 3
		goto n
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(T) < uint32(p6) {
		goto cj
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(T) < uint32(p8) {
		U = 5
		goto n
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(T) < uint32(p9) {
		goto ck
	}
	iI = 8
cl:
	U = iI
n:
	if U != 5 {
		goto ap
	}
ch:
	qa = m.G0
	bE = qa - 16
	m.G0 = bE
	m.StepsLeft = b - 1
	dZ = Fn5995(m, l0, l3, 0)
	a = m.M
	b = m.StepsLeft
	if dZ != 0 {
		goto cm
	}
cn:
	m.G0 = bE + 16
	F = 0
i:
	rf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	rg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rg
	D = F
	goto g
bl:
	if af != 25511464 {
		goto bC
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(o7)+4)))
	if o8 != 10 {
		goto D
	}
	D = 1
	goto g
aq:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	pg = *(*int32)(unsafe.Add(a, uint32(i+24)))
	hB = *(*int32)(unsafe.Add(a, uint32(pg+32)))
	do = *(*int32)(unsafe.Add(a, uint32(hB)+48))
	if do == 0 {
		goto ar
	}
	ph = *(*int32)(unsafe.Add(a, uint32(hB)+52))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(pi)+20))
	pj = *(*int32)(unsafe.Add(a, uint32(do)))
	if uint32(pj) <= uint32(hC) {
		goto ar
	}
	hD = do + 8
	if hD != 0 {
		goto co
	}
	dp = 4
cp:
	if dp != 0 {
		goto cq
	}
	hE = 4
cr:
	pk = *(*int32)(unsafe.Add(a, uint32(hC<<2+hE)))
	z = pk & -8
	goto m
co:
	dp = hD
	goto cp
cq:
	hE = dp
	goto cr
K:
	z = dt
	goto m
b1:
	hF = 0
	pl = *(*int32)(unsafe.Add(a, uint32(i+32)))
	nM = *(*int64)(unsafe.Add(a, uint32(pl+16)))
	if nM&-4294967296 == -523986010112 {
		dt = hF
		goto K
	}
	dq = base.I32_wrap_i64(nM)
	if dq == 0 {
		dt = hF
		goto K
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	if dr == 0 {
		goto aq
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dq)+52))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(pn)+20))
	po = *(*int32)(unsafe.Add(a, uint32(dr)))
	if uint32(po) <= uint32(hG) {
		goto aq
	}
	hH = dr + 8
	if hH != 0 {
		goto cs
	}
	ds = 4
ct:
	if ds != 0 {
		goto cu
	}
	hI = 4
cv:
	pp = *(*int32)(unsafe.Add(a, uint32(hG<<2+hI)))
	z = pp & -8
	goto m
cs:
	ds = hH
	goto ct
cu:
	hI = ds
	goto cv
cw:
	hJ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ps = *(*int32)(unsafe.Add(a, uint32(hJ)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(pu)+6)))
	if pv&2 == 0 {
		goto cx
	}
	pw = *(*int32)(unsafe.Add(a, uint32(hJ+56)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+832))
	dt = px
	goto K
b2:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+8)))
	if pq&2 == 0 {
		goto cw
	}
	pr = *(*int32)(unsafe.Add(a, uint32(i+32)))
	z = pr
	goto m
b4:
	z = 0
	goto m
cx:
	z = 0
	goto m
L:
	pC = *(*int32)(unsafe.Add(a, uint32(du)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	hU = pD
	goto b9
b5:
	hS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+4)))
	if pB != 0 {
		goto H
	}
	du = hS
	goto L
b8:
	hO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if hO != 0 {
		goto cy
	}
cz:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	hK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if hK != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	du = bq
	goto L
cA:
	bq = hK
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+4)))
	if uint32(hL) <= 14 {
		goto cE
	}
cF:
	hN = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if hN != 0 {
		bq = hN
		goto cD
	}
	goto cB
cE:
	hM = int32(1) << (uint(hL) % 32)
	if hM&19871 != 0 {
		goto cC
	}
	if hM&12384 != 0 {
		goto H
	}
	goto cF
cG:
	du = br
	goto L
cy:
	br = hO
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	if uint32(hP) <= 14 {
		goto cI
	}
cJ:
	hR = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if hR != 0 {
		br = hR
		goto cH
	}
	goto cz
cI:
	hQ = int32(1) << (uint(hP) % 32)
	if hQ&19871 != 0 {
		goto cG
	}
	if hQ&12384 != 0 {
		goto H
	}
	goto cJ
J:
	F = 1
	goto i
M:
	pG = *(*int32)(unsafe.Add(a, uint32(dw)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+4))
	m.StepsLeft = b - 1
	pI = Fn5666(m, hV, dv, hW, pH)
	a = m.M
	b = m.StepsLeft
	d = pI
	goto ce
ca:
	h5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+4)))
	if pE != 0 {
		goto I
	}
	dw = h5
	goto M
cd:
	h1 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if h1 != 0 {
		goto cK
	}
cL:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	hX = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if hX != 0 {
		goto cM
	}
cN:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	dw = bs
	goto M
cM:
	bs = hX
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if uint32(hY) <= 14 {
		goto cQ
	}
cR:
	h0 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if h0 != 0 {
		bs = h0
		goto cP
	}
	goto cN
cQ:
	hZ = int32(1) << (uint(hY) % 32)
	if hZ&19871 != 0 {
		goto cO
	}
	if hZ&12384 != 0 {
		goto I
	}
	goto cR
cS:
	dw = bt
	goto M
cK:
	bt = h1
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+4)))
	if uint32(h2) <= 14 {
		goto cU
	}
cV:
	h4 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if h4 != 0 {
		bt = h4
		goto cT
	}
	goto cL
cU:
	h3 = int32(1) << (uint(h2) % 32)
	if h3&19871 != 0 {
		goto cS
	}
	if h3&12384 != 0 {
		goto I
	}
	goto cV
cg:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if bu&7 == 0 {
		goto N
	}
	h9 = 0
	ia = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bu&1 == h9)|base.B2i32(uint32(ia) <= uint32(u)) == h9 {
		goto cW
	}
	dy = dx
cX:
	if dy&1 != 0 {
		goto cY
	}
	ib = 0
	if base.B2i32(bu&2 == ib)|(base.B2i32(bu&8 == ib)|base.B2i32(uint32(dy) < 4))&base.B2i32(uint32(u) < uint32(ia)) != 0 {
		goto N
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = pQ + 1
N:
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u + ic
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aG&16 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	S = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q == S {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aG&7 == 0 {
		goto cZ
	}
	ie = aG & 1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG&2 == 0 {
		goto c0
	}
	ir = aG & 8
	dI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ie != 0 {
		goto c1
	}
	if ir != 0 {
		goto c2
	}
	dU = q
	dV = ah + q<<2
	bC = dI
	bD = aH
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 3 < uint32(iC) {
		goto c
	}
	if iC&1 != 0 {
		goto c4
	}
	if uint32(dU) < uint32(bv) {
		dW = bC
		dX = bD
		goto as
	}
	iE = bC + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iE
	dW = iE
	dX = bD
as:
	dY = dU + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dY
	if dY != S {
		dU = dY
		dV = dV + 4
		bC = dW
		bD = dX
		goto c3
	}
c:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	pU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if iF != pU {
		u = iF
		goto cf
	}
	F = ic
	goto i
cW:
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	pN = pM + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(pN)
	pO = *(*int32)(unsafe.Add(a, uint32(h8)))
	dy = pO
	goto cX
cY:
	pP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pP + 1
	goto N
cZ:
	id = q
	dz = ah + q<<2
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pR = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 3 < uint32(pR) {
		goto c
	}
	dA = id + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dA
	if dA != S {
		id = dA
		dz = dz + 4
		goto c5
	}
	goto c
c0:
	if ie != 0 {
		goto c6
	}
	in = q
	dF = ah + q<<2
	dG = aH
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 3 < uint32(io) {
		goto c
	}
	if io&1 != 0 {
		goto c8
	}
	iq = dG
c9:
	dH = in + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dH
	if dH != S {
		in = dH
		dF = dF + 4
		dG = iq
		goto c7
	}
	goto c
c6:
	dB = q
	bw = ah + q<<2
	dC = aH
	dD = ig
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 3 < uint32(ih) {
		goto c
	}
	if uint32(dB) < uint32(bv) {
		goto db
	}
	ij = dD
	ik = ih
dc:
	if ik&1 != 0 {
		goto dd
	}
	im = dC
de:
	dE = dB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dE
	if dE != S {
		dB = dE
		bw = bw + 4
		dC = im
		dD = ij
		goto da
	}
	goto c
db:
	ii = dD + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(ii)
	pS = *(*int32)(unsafe.Add(a, uint32(bw)))
	ij = ii
	ik = pS
	goto dc
dd:
	il = dC + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = il
	im = il
	goto de
c8:
	ip = dG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ip
	iq = ip
	goto c9
c1:
	dJ = q
	bx = ah + q<<2
	by = dI
	bz = aH
	dK = ig
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 3 < uint32(is) {
		goto c
	}
	it = base.B2i32(uint32(bv) <= uint32(dJ))
	if it == 0 {
		goto dg
	}
	iv = dK
	dL = is
dh:
	if dL&1 != 0 {
		goto di
	}
	ix = 0
	if base.B2i32(it == ix)&(base.B2i32(ir == ix)|base.B2i32(uint32(dL) < 4)) != 0 {
		dM = by
		dN = bz
		goto at
	}
	iy = by + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iy
	dM = iy
	dN = bz
at:
	dO = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dO
	if dO != S {
		dJ = dO
		bx = bx + 4
		by = dM
		bz = dN
		dK = iv
		goto df
	}
	goto c
dg:
	iu = dK + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(iu)
	pT = *(*int32)(unsafe.Add(a, uint32(bx)))
	iv = iu
	dL = pT
	goto dh
di:
	iw = bz + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iw
	dM = by
	dN = iw
	goto at
c2:
	dP = q
	dQ = ah + q<<2
	bA = dI
	bB = aH
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 3 < uint32(iz) {
		goto c
	}
	if iz&1 != 0 {
		goto dk
	}
	if uint32(dP) < uint32(bv) {
		dR = bA
		dS = bB
		goto au
	}
	iB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = iB
	dR = iB
	dS = bB
au:
	dT = dP + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dT
	if dT != S {
		dP = dT
		dQ = dQ + 4
		bA = dR
		bB = dS
		goto dj
	}
	goto c
dk:
	iA = bB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iA
	dR = bA
	dS = iA
	goto au
c4:
	iD = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iD
	dW = bC
	dX = iD
	goto as
ap:
	iJ = -1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if d0&7 == 0 {
		A = iJ
		goto O
	}
	qb = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(qb) {
		A = iJ
		goto O
	}
	bF = 1
	if dx&bF != 0 {
		F = bF
		goto i
	}
	if d0&1 == 0 {
		goto av
	}
	qc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(qc) <= uint32(u) {
		goto av
	}
	qd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	A = qd
O:
	if y == 0 {
		goto dl
	}
	iK = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = iK & -4
	switch iK & 3 {
	case 0:
		goto dm
	case 1:
		goto dn
	default:
	}
	qf = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(qf)+40)))
	if qg&4 != 0 {
		goto do
	}
	d1 = 0
dp:
	iL = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if uint32(iL) < uint32(d1) {
		goto dq
	}
	iM = iL
dr:
	iN = 3
	bG = ai + iM<<(uint(iN)%32) + A<<(uint(iN)%32) + 56
aw:
	nN = *(*int64)(unsafe.Add(a, uint32(bG)))
	if l4 != 0 {
		goto ds
	}
	if nN != -506806140928 {
		goto dt
	}
	qj = m.G0
	bH = qj - 16
	m.G0 = bH
	m.StepsLeft = b - 1
	d2 = Fn5995(m, l0, l3, 0)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		goto du
	}
dv:
	m.G0 = bH + 16
	F = 0
	goto i
ci:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if p3&8 != 0 {
		goto dw
	}
	iG = 1
dx:
	U = iG
	goto n
dw:
	iG = 3
	goto dx
cj:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if p7&32 != 0 {
		goto dy
	}
	iH = 4
dz:
	U = iH
	goto n
dy:
	iH = 6
	goto dz
ck:
	iI = 7
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dZ
	m.StepsLeft = b - 1
	Fn1071(m, l0, 101, bE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto cn
j:
	v5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	if v5 == -506806140919 {
		goto dA
	}
	jd = 0
dB:
	*(*int32)(unsafe.Add(a, uint32(l6))) = jd
	goto J
dt:
	v4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = v4
	goto j
dl:
	qk = m.G0
	aI = qk - 16
	m.G0 = aI
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	iO = *(*int32)(unsafe.Add(a, uint32(d3)))
	ql = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(ql)))
	if iP == 25511584 {
		aj = d3
		goto ax
	}
	E = iP
	aJ = d3
	iQ = iO
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(base.B2i32(E == 25511560)|base.B2i32(E == 25511672)|(base.B2i32(E == 25511648)|base.B2i32(E == 25511608))|(base.B2i32(E == 25511536)|base.B2i32(E == 25511512)|base.B2i32(E == 25511488)) == 0)&base.B2i32(E != 25511464) != 0 {
		goto dD
	}
	iT = aJ + 16
dE:
	d4 = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(d4)))
	qr = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(qr)))
	if iV != 25511584 {
		E = iV
		aJ = d4
		iQ = iU
		goto dC
	}
	aj = d4
ax:
	qs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[4])))
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+412))
	m.StepsLeft = b - 1
	Fn6985(m, aI+8, aj, l0, qu)
	a = m.M
	b = m.StepsLeft
	d5 = 0
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+12)))
	if qv == d5 {
		L = d5
		goto x
	}
	qw = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	d6 = int32(uint32(qw) >> 8)
	qx = *(*int32)(unsafe.Add(a, uint32(aj)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+4))
	iW = int32(uint32(qy)>>6) & 31
	if uint32(d6) < uint32(iW) {
		goto dF
	}
	qz = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	iX = qz + (d6-iW)<<3
dG:
	nO = *(*int64)(unsafe.Add(a, uint32(iX)))
	if nO&-4294967296 != -498216206336 {
		L = d5
		goto x
	}
	L = base.I32_wrap_i64(nO)
x:
	m.G0 = aI + 16
	if L == 0 {
		goto P
	}
	nP = *(*int64)(unsafe.Add(a, uint32(L+48)))
	if base.B2i32(nP&-4294967296 != -541165879296)|base.B2i32(nP&4294967295 == 2147483647) != 0 {
		goto P
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(L+40)))
	if nQ&-4294967296 != -498216206336 {
		goto P
	}
	if l4 != 0 {
		goto dH
	}
	iY = *(*int32)(unsafe.Add(a, uint32(L+40)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	qB = *(*int32)(unsafe.Add(a, uint32(iZ-16)))
	i0 = iZ + A<<3
	nR = *(*int64)(unsafe.Add(a, uint32(i0)))
	if uint64(nR) < 18446743571198377984 {
		goto q
	}
	aK = base.I32_wrap_i64(nR)
	bI = aK & -1048576
	qC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if qC != 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	qD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d7)+8))))
	if qD == 0 {
		goto q
	}
	qE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI+int32(uint32(aK)>>6)&16380-192)))))
	if int32(uint32(qE)>>(uint(int32(uint32(aK)>>3))%32))&1 != 0 {
		goto q
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+16)))
	if qF == 1 {
		goto dI
	}
dJ:
	qK = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(aK&-4096)+4)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, qK, aK, qM)
	a = m.M
	b = m.StepsLeft
q:
	gY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(i0))) = gY
	if uint64(gY) < 18446743571198377984 {
		goto ay
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gY)&-1048576)))
	if i1 == 0 {
		goto ay
	}
	i2 = 1
	m.StepsLeft = b - 1
	Fn1174(m, i1, iY, i2, int32(uint32(qB)>>21)+A, i2)
	a = m.M
	b = m.StepsLeft
ay:
	goto j
dn:
	bG = ai + (A^-1)<<3
	goto aw
dm:
	bG = ai + A<<3 - -64
	goto aw
dK:
	if l4 == 0 {
		F = bF
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 2
	F = bF
	goto i
av:
	if d0&2 == 0 {
		goto dK
	}
	qe = *(*int32)(unsafe.Add(a, uint32(d)+44))
	A = qe
	goto O
do:
	qh = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(qh+18))))
	d1 = qi
	goto dp
dq:
	iM = d1
	goto dr
ds:
	*(*int64)(unsafe.Add(a, uint32(l5))) = nN
	goto j
du:
	*(*int32)(unsafe.Add(a, uint32(bH))) = d2
	m.StepsLeft = b - 1
	Fn1071(m, l0, 100, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
	goto dv
P:
	qN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(qN+32)))
	if bJ != 0 {
		goto dL
	}
	if l4 != 0 {
		goto dM
	}
	q3 = m.G0
	o = q3 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l0 + 52
	v3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = q4
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = v3 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = -1
	ja = o + 24
	q5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	jb = *(*int32)(unsafe.Add(a, uint32(q8)+20))
	if jb == 0 {
		goto az
	}
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+16))
	if jc == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	q9 = m.T0[jc].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, l5, ja, o+12)
	a = m.M
	b = m.StepsLeft
	if q9 != 0 {
		goto aA
	}
	bL = 0
Q:
	rd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	re = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(rd))) = re
	m.G0 = o + 32
	if bL != 0 {
		goto j
	}
	F = 0
	goto i
dD:
	iR = 0
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+4)))
	if qm&48 != 0 {
		L = iR
		goto x
	}
	qn = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if qn != 25500332 {
		L = iR
		goto x
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	qo = *(*int32)(unsafe.Add(a, uint32(iS)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	if qq == 25511584 {
		aj = iS
		goto ax
	}
	iT = aJ + 24
	goto dE
dF:
	iX = aj + d6<<3 + 16
	goto dG
dH:
	qA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(nQ))+12))
	v1 = *(*int64)(unsafe.Add(a, uint32(qA+A<<3)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = v1
	goto j
dI:
	qG = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+68))
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI+172)))
	if qH != qJ {
		goto q
	}
	goto dJ
dL:
	d8 = A - hU
	if l4 != 0 {
		goto dN
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(i3-16)))
	i4 = i3 + d8<<3
	nS = *(*int64)(unsafe.Add(a, uint32(i4)))
	if uint64(nS) < 18446743571198377984 {
		goto r
	}
	aL = base.I32_wrap_i64(nS)
	bK = aL & -1048576
	qQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if qQ != 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)+32))
	qR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)+8))))
	if qR == 0 {
		goto r
	}
	qS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK+int32(uint32(aL)>>6)&16380-192)))))
	if int32(uint32(qS)>>(uint(int32(uint32(aL)>>3))%32))&1 != 0 {
		goto r
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+16)))
	if qT == 1 {
		goto dO
	}
dP:
	qY = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL&-4096)+4)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, qY, aL, q0)
	a = m.M
	b = m.StepsLeft
r:
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(i4))) = gZ
	if uint64(gZ) < 18446743571198377984 {
		goto aB
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gZ)&-1048576)))
	if i5 == 0 {
		goto aB
	}
	i6 = 1
	m.StepsLeft = b - 1
	Fn1174(m, i5, bJ, i6, int32(uint32(qP)>>21)+d8, i6)
	a = m.M
	b = m.StepsLeft
aB:
	goto j
dN:
	qO = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	v2 = *(*int64)(unsafe.Add(a, uint32(qO+d8<<3)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = v2
	goto j
dO:
	qU = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+68))
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW+172)))
	if qV != qX {
		goto r
	}
	goto dP
dM:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+4)))
	if int32(1)<<(uint(i8)%32)&12800 != 0 {
		goto dQ
	}
	i9 = 0
dR:
	if i9 != 0 {
		goto dS
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(i7)+8))
	if q1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 2
		goto J
	}
dS:
	m.StepsLeft = b - 1
	q2 = Fn1825(m, l0, l2, l2, l3, l5)
	a = m.M
	b = m.StepsLeft
	if q2 != 0 {
		goto j
	}
	F = 0
	goto i
dQ:
	i9 = base.B2i32(uint32(i8) <= 13)
	goto dR
aA:
	rb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if rb == 0 {
		bL = 1
		goto Q
	}
	m.StepsLeft = b - 1
	rc = Fn1070(m, o+12, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	bL = rc
	goto Q
az:
	m.StepsLeft = b - 1
	ra = Fn7013(m, l0, l2, l3, l5, ja, o+12)
	a = m.M
	b = m.StepsLeft
	if ra != 0 {
		goto aA
	}
	bL = 0
	goto Q
dA:
	jd = 2
	goto dB
bD:
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 2
		D = 1
		goto g
	}
	je = *(*int32)(unsafe.Add(a, uint32(i)))
	rh = *(*int32)(unsafe.Add(a, uint32(je)))
	ak = *(*int32)(unsafe.Add(a, uint32(rh)))
	if ak == 25511584 {
		goto dT
	}
	if ak == 25511488 {
		goto dU
	}
	if ak == 25511608 {
		goto dV
	}
	if base.B2i32(ak == 25511464)|base.B2i32(ak == 25511512) != 0 {
		goto dW
	}
	if ak != 25511536 {
		goto dX
	}
dW:
	rA = *(*int32)(unsafe.Add(a, uint32(i+24)))
	v = rA
o:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = rB
	jo = c + 12
	jp = *(*int32)(unsafe.Add(a, uint32(v)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	switch eg - 1 {
	case 0:
		goto dY
	case 1, 2, 3, 6:
		goto dZ
	case 4, 5:
		jz = 16777216
		goto d0
	case 7:
		goto d1
	default:
	}
R:
	jz = 0
d0:
	m.StepsLeft = b - 1
	rD = Fn5666(m, jo, eg, jp, jz)
	a = m.M
	b = m.StepsLeft
	f = rD
d2:
	jA = *(*int32)(unsafe.Add(a, uint32(f)+36))
	rH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if jA == rH {
		goto aC
	}
	aM = jA
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rI = *(*int32)(unsafe.Add(a, uint32(l3)))
	rJ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	jB = rJ + aM<<2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	if rI == jC&-4 {
		goto aC
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if bO&7 == 0 {
		goto S
	}
	jD = 0
	jE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(bO&1 == jD)|base.B2i32(uint32(jE) <= uint32(aM)) == jD {
		goto d4
	}
	ei = jC
d5:
	if ei&1 != 0 {
		goto d6
	}
	jF = 0
	if base.B2i32(bO&2 == jF)|(base.B2i32(bO&8 == jF)|base.B2i32(uint32(ei) < 4))&base.B2i32(uint32(aM) < uint32(jE)) != 0 {
		goto S
	}
	rO = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = rO + 1
S:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aM + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if aN&16 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+36))
	V = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if r == V {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if aN&7 == 0 {
		goto d7
	}
	jH = aN & 1
	aO = *(*int32)(unsafe.Add(a, uint32(f)+48))
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+42)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aN&2 == 0 {
		goto d8
	}
	jT = aN & 8
	es = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if jH != 0 {
		goto d9
	}
	if jT != 0 {
		goto ea
	}
	eE = r
	eF = al + r<<2
	bW = es
	bX = aO
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 3 < uint32(j4) {
		goto d
	}
	if j4&1 != 0 {
		goto ec
	}
	if uint32(eE) < uint32(bP) {
		eG = bW
		eH = bX
		goto aD
	}
	j6 = bW + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = j6
	eG = j6
	eH = bX
aD:
	eI = eE + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = eI
	if eI != V {
		eE = eI
		eF = eF + 4
		bW = eG
		bX = eH
		goto eb
	}
d:
	j7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	rS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if j7 != rS {
		aM = j7
		goto d3
	}
aC:
	if l4 != 0 {
		goto ed
	}
	sP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sQ
	D = 1
	goto g
aE:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	ri = *(*int32)(unsafe.Add(a, uint32(i+24)))
	jf = *(*int32)(unsafe.Add(a, uint32(ri+32)))
	ea = *(*int32)(unsafe.Add(a, uint32(jf)+48))
	if ea == 0 {
		goto aF
	}
	rj = *(*int32)(unsafe.Add(a, uint32(jf)+52))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(rk)+20))
	rl = *(*int32)(unsafe.Add(a, uint32(ea)))
	if uint32(rl) <= uint32(jg) {
		goto aF
	}
	jh = ea + 8
	if jh != 0 {
		goto ee
	}
	eb = 4
ef:
	if eb != 0 {
		goto eg
	}
	ji = 4
eh:
	rm = *(*int32)(unsafe.Add(a, uint32(jg<<2+ji)))
	v = rm & -8
	goto o
ee:
	eb = jh
	goto ef
eg:
	ji = eb
	goto eh
T:
	v = ef
	goto o
dU:
	jj = 0
	rn = *(*int32)(unsafe.Add(a, uint32(i+32)))
	nT = *(*int64)(unsafe.Add(a, uint32(rn+16)))
	if nT&-4294967296 == -523986010112 {
		ef = jj
		goto T
	}
	ec = base.I32_wrap_i64(nT)
	if ec == 0 {
		ef = jj
		goto T
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	if ed == 0 {
		goto aE
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ec)+52))
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(rp)+20))
	rq = *(*int32)(unsafe.Add(a, uint32(ed)))
	if uint32(rq) <= uint32(jk) {
		goto aE
	}
	jl = ed + 8
	if jl != 0 {
		goto ei
	}
	ee = 4
ej:
	if ee != 0 {
		goto ek
	}
	jm = 4
el:
	rr = *(*int32)(unsafe.Add(a, uint32(jk<<2+jm)))
	v = rr & -8
	goto o
ei:
	ee = jl
	goto ej
ek:
	jm = ee
	goto el
em:
	jn = *(*int32)(unsafe.Add(a, uint32(i+16)))
	ru = *(*int32)(unsafe.Add(a, uint32(jn)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(rw)+6)))
	if rx&2 == 0 {
		goto en
	}
	ry = *(*int32)(unsafe.Add(a, uint32(jn+56)))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+832))
	ef = rz
	goto T
dV:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(je)+8)))
	if rs&2 == 0 {
		goto em
	}
	rt = *(*int32)(unsafe.Add(a, uint32(i+32)))
	v = rt
	goto o
dX:
	v = 0
	goto o
en:
	v = 0
	goto o
U:
	rE = *(*int32)(unsafe.Add(a, uint32(eh)))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+4))
	m.StepsLeft = b - 1
	rG = Fn5666(m, jo, eg, jp, rF)
	a = m.M
	b = m.StepsLeft
	f = rG
	goto d2
dY:
	jy = *(*int32)(unsafe.Add(a, uint32(v)+12))
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+4)))
	if rC != 0 {
		goto R
	}
	eh = jy
	goto U
d1:
	ju = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ju != 0 {
		goto eo
	}
ep:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	jq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if jq != 0 {
		goto eq
	}
er:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
es:
	eh = bM
	goto U
eq:
	bM = jq
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	if uint32(jr) <= 14 {
		goto eu
	}
ev:
	jt = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if jt != 0 {
		bM = jt
		goto et
	}
	goto er
eu:
	js = int32(1) << (uint(jr) % 32)
	if js&19871 != 0 {
		goto es
	}
	if js&12384 != 0 {
		goto R
	}
	goto ev
ew:
	eh = bN
	goto U
eo:
	bN = ju
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+4)))
	if uint32(jv) <= 14 {
		goto ey
	}
ez:
	jx = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if jx != 0 {
		bN = jx
		goto ex
	}
	goto ep
ey:
	jw = int32(1) << (uint(jv) % 32)
	if jw&19871 != 0 {
		goto ew
	}
	if jw&12384 != 0 {
		goto R
	}
	goto ez
d4:
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+42)))
	rL = rK + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(rL)
	rM = *(*int32)(unsafe.Add(a, uint32(jB)))
	ei = rM
	goto d5
d6:
	rN = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = rN + 1
	goto S
d7:
	jG = r
	ej = al + r<<2
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rP = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 3 < uint32(rP) {
		goto d
	}
	ek = jG + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ek
	if ek != V {
		jG = ek
		ej = ej + 4
		goto eA
	}
	goto d
d8:
	if jH != 0 {
		goto eB
	}
	jP = r
	ep = al + r<<2
	eq = aO
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 3 < uint32(jQ) {
		goto d
	}
	if jQ&1 != 0 {
		goto eD
	}
	jS = eq
eE:
	er = jP + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = er
	if er != V {
		jP = er
		ep = ep + 4
		eq = jS
		goto eC
	}
	goto d
eB:
	el = r
	bQ = al + r<<2
	em = aO
	en = jI
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 3 < uint32(jJ) {
		goto d
	}
	if uint32(el) < uint32(bP) {
		goto eG
	}
	jL = en
	jM = jJ
eH:
	if jM&1 != 0 {
		goto eI
	}
	jO = em
eJ:
	eo = el + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = eo
	if eo != V {
		el = eo
		bQ = bQ + 4
		em = jO
		en = jL
		goto eF
	}
	goto d
eG:
	jK = en + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(jK)
	rQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	jL = jK
	jM = rQ
	goto eH
eI:
	jN = em + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jN
	jO = jN
	goto eJ
eD:
	jR = eq + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jR
	jS = jR
	goto eE
d9:
	et = r
	bR = al + r<<2
	bS = es
	bT = aO
	eu = jI
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 3 < uint32(jU) {
		goto d
	}
	jV = base.B2i32(uint32(bP) <= uint32(et))
	if jV == 0 {
		goto eL
	}
	jX = eu
	ev = jU
eM:
	if ev&1 != 0 {
		goto eN
	}
	jZ = 0
	if base.B2i32(jV == jZ)&(base.B2i32(jT == jZ)|base.B2i32(uint32(ev) < 4)) != 0 {
		ew = bS
		ex = bT
		goto aG
	}
	j0 = bS + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = j0
	ew = j0
	ex = bT
aG:
	ey = et + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ey
	if ey != V {
		et = ey
		bR = bR + 4
		bS = ew
		bT = ex
		eu = jX
		goto eK
	}
	goto d
eL:
	jW = eu + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(jW)
	rR = *(*int32)(unsafe.Add(a, uint32(bR)))
	jX = jW
	ev = rR
	goto eM
eN:
	jY = bT + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jY
	ew = bS
	ex = jY
	goto aG
ea:
	ez = r
	eA = al + r<<2
	bU = es
	bV = aO
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 3 < uint32(j1) {
		goto d
	}
	if j1&1 != 0 {
		goto eP
	}
	if uint32(ez) < uint32(bP) {
		eB = bU
		eC = bV
		goto aH
	}
	j3 = bU + 1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = j3
	eB = j3
	eC = bV
aH:
	eD = ez + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = eD
	if eD != V {
		ez = eD
		eA = eA + 4
		bU = eB
		bV = eC
		goto eO
	}
	goto d
eP:
	j2 = bV + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = j2
	eB = bU
	eC = j2
	goto aH
ec:
	j5 = bX + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = j5
	eG = bW
	eH = j5
	goto aD
ed:
	rT = *(*int32)(unsafe.Add(a, uint32(y)))
	eJ = rT & -4
	rU = m.G0
	h = rU - 304
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 68719476736
	j8 = h + 168
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = j8
	am = *(*int32)(unsafe.Add(a, uint32(eJ)+36))
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = j9
	ka = eJ + 32
	bY = h + 300
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[17]))))
	if aP != 0 {
		goto eQ
	}
	kd = 0
eR:
	eS = kd
eS:
	if eS == 0 {
		cm = ka
		goto V
	}
	an = am
	aU = eS
	b4 = ka
eT:
	ok++
	if ok&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(h)+300))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(r5)+24)))
	if uint32((r6-1)&255) < 2 {
		cm = b4
		goto V
	}
	r7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aU)+280)), base.Ui32(int32(1))))
	ke = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+276))))
	b5 = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	if b5 != 0 {
		goto eU
	}
eV:
	sb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aU)+280)), base.Ui32(int32(1))))
y:
	e5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ar = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = kx
	cg = h + 300
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[17]))))
	if aY != 0 {
		goto eW
	}
	kA = 0
eX:
	fe = kA
eY:
	if fe != 0 {
		an = ar
		aU = fe
		b4 = e5
		goto eT
	}
	cm = e5
V:
	sC = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+136))
	sE = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	m.StepsLeft = b - 1
	sF = Fn7116(m, sD, sE, h+152, h+300, h+148)
	a = m.M
	b = m.StepsLeft
	if sF == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 68719476736
	ff = h + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	kB = *(*int32)(unsafe.Add(a, uint32(h)+152))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if 17 <= uint32(a3) {
		goto eZ
	}
	fh = 0
	if a3 == fh {
		kH = fh
		goto e0
	}
	kC = fh
	kD = ff
e1:
	kE = 3
	fi = kD + kC<<(uint(kE)%32)
	fj = kB
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v6 = *(*int64)(unsafe.Add(a, uint32(fj)))
	*(*int64)(unsafe.Add(a, uint32(fi))) = v6
	kF = 8
	kG = fj + kF
	if uint32(kG) < uint32(kB+a3<<(uint(kE)%32)) {
		fi = fi + kF
		fj = kG
		goto e2
	}
	sI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kH = sI
e0:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = kH + a3
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	sN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	sO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sO
	D = 0
	goto g
e4:
	sL = m.G0
	co = sL - 16
	m.G0 = co
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(co))) = p
	m.StepsLeft = b - 1
	sM = Fn10873(m, 8584077, co)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = sM
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	sJ = m.G0
	cn = sJ - 16
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(cn))) = aV
	m.StepsLeft = b - 1
	sK = Fn10873(m, 8584077, cn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = sK
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	r4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aP)+56)), base.Ui32(int32(1))))
	eS = 0
	goto eS
e6:
	m.StepsLeft = b - 1
	Fn10874(m, aT, b1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, bZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	rV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aP)+56)), base.Ui32(int32(1))))
	kb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)+52))))
	bZ = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	if bZ != 0 {
		goto e8
	}
e9:
	if bY != 0 {
		goto fa
	}
	goto aI
fb:
	if bY != 0 {
		goto fc
	}
fd:
	r2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aP)+56)), base.Ui32(int32(1))))
	r3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	kd = r3
	goto eR
e8:
	rW = *(*int32)(unsafe.Add(a, uint32(kb)))
	eK = bZ
	b0 = j9
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(uint32(eK-b0)>>1) + b0
	if uint32(bZ) <= uint32(aQ) {
		goto e7
	}
	aR = *(*int32)(unsafe.Add(a, uint32(rW+aQ<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	rX = base.B2i32(uint32(am) < uint32(aS))
	if rX == 0 {
		goto ff
	}
fg:
	if uint32(am) < uint32(aS) {
		goto fh
	}
	eL = eK
fi:
	if uint32(am) < uint32(aS) {
		goto fj
	}
	eM = aQ + 1
fk:
	if eL != eM {
		eK = eL
		b0 = eM
		goto fe
	}
	goto e9
ff:
	rY = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if uint32(am) < uint32(aS+rY) {
		goto fb
	}
	goto fg
fh:
	eL = aQ
	goto fi
fj:
	eM = b0
	goto fk
fa:
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	goto aI
fc:
	b1 = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if b1 != 0 {
		goto fl
	}
fm:
	kc = 0
fn:
	*(*int32)(unsafe.Add(a, uint32(bY))) = kc
	goto fd
fl:
	b2 = am - aS
	rZ = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	eN = b1
	b3 = 0
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(uint32(eN-b3)>>1) + b3
	if uint32(b1) <= uint32(aT) {
		goto e6
	}
	eO = rZ + aT*28
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	r0 = base.B2i32(uint32(b2) < uint32(eP))
	if r0 == 0 {
		goto fp
	}
fq:
	if uint32(b2) < uint32(eP) {
		goto fr
	}
	eQ = eN
fs:
	if uint32(b2) < uint32(eP) {
		goto ft
	}
	eR = aT + 1
fu:
	if eQ != eR {
		eN = eQ
		b3 = eR
		goto fo
	}
	goto fm
fp:
	r1 = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if uint32(b2) < uint32(r1) {
		kc = eO
		goto fn
	}
	goto fq
fr:
	eQ = aT
	goto fs
ft:
	eR = b3
	goto fu
fv:
	sc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aU)+280)), base.Ui32(int32(1))))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+132))
	if b8 == 0 {
		goto y
	}
	eW = W + 84
	G = W + 104
	sd = *(*int32)(unsafe.Add(a, uint32(W)+16))
	b9 = an - sd
	se = *(*int32)(unsafe.Add(a, uint32(W)+128))
	eX = b8
	ca = 0
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(uint32(eX-ca)>>1) + ca
	if uint32(b8) <= uint32(p) {
		goto e4
	}
	cb = *(*int32)(unsafe.Add(a, uint32(se+p<<2)))
	if cb != b9 {
		goto fx
	}
	ao = 0
	aW = -1
	sg = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if sg == ao {
		ap = aW
		aq = ao
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)+48))
	kf = -2
	kg = p * -1640531527
	if uint32(kg) <= 1 {
		goto fy
	}
	cc = kg & kf
fz:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+40)))
	cd = int32(uint32(cc) >> (uint(kh) % 32))
	e0 = *(*int32)(unsafe.Add(a, uint32(aX+cd<<2)))
	if e0 == 0 {
		ap = aW
		aq = ao
		goto s
	}
	ki = 32 - kh
	if aX != 0 {
		goto fA
	}
	kj = 0
fB:
	e1 = aX + kj<<2
	if cc == e0&-2 {
		goto fC
	}
fD:
	kk = -1
	kl = int32(int64(kk<<(uint(ki)%32)) ^ int64(kk))
	km = kl & (cd + 1)
	kn = *(*int32)(unsafe.Add(a, uint32(aX+km<<2)))
	if kn == 0 {
		ap = aW
		aq = ao
		goto s
	}
	ce = km
	e2 = kn
	e3 = 2
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == e2&-2 {
		goto fF
	}
fG:
	ko = (ce + e3) & kl
	kp = *(*int32)(unsafe.Add(a, uint32(aX+ko<<2)))
	if kp != 0 {
		ce = ko
		e2 = kp
		e3 = e3 + 1
		goto fE
	}
	ap = aW
	aq = ao
s:
	ks = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if uint32(ks) <= uint32(p) {
		e4 = ks
		goto X
	}
	kt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(kt) <= uint32(p) {
		e4 = kt
		goto X
	}
	ku = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if uint32(ku) <= uint32(p) {
		e4 = ku
		goto X
	}
	kv = p << 2
	sm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	sn = *(*int32)(unsafe.Add(a, uint32(kv+sm)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(h))) = sn
	so = *(*int32)(unsafe.Add(a, uint32(G)+24))
	sp = *(*int32)(unsafe.Add(a, uint32(kv+so)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(G)))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(sq+p))))
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(sr)
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if 12 < uint32(kw) {
		goto y
	}
	if int32(1)<<(uint(kw)%32)&4246 != 0 {
		cm = b4
		goto V
	}
	goto y
eU:
	r8 = *(*int32)(unsafe.Add(a, uint32(ke)))
	eT = b5
	b6 = 0
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(uint32(eT-b6)>>1) + b6
	if uint32(b5) <= uint32(aV) {
		goto e5
	}
	W = *(*int32)(unsafe.Add(a, uint32(r8+aV<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	r9 = base.B2i32(uint32(an) < uint32(b7))
	if r9 == 0 {
		goto fI
	}
fJ:
	if uint32(an) < uint32(b7) {
		goto fK
	}
	eU = eT
fL:
	if uint32(an) < uint32(b7) {
		goto fM
	}
	eV = aV + 1
fN:
	if eU != eV {
		eT = eU
		b6 = eV
		goto fH
	}
	goto eV
fI:
	sa = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if uint32(an) < uint32(b7+sa) {
		goto fv
	}
	goto fJ
fK:
	eU = aV
	goto fL
fM:
	eV = b6
	goto fN
fx:
	sf = base.B2i32(uint32(b9) < uint32(cb))
	if uint32(b9) < uint32(cb) {
		goto fO
	}
	eY = eX
fP:
	if uint32(b9) < uint32(cb) {
		goto fQ
	}
	eZ = p + 1
fR:
	if eY != eZ {
		eX = eY
		ca = eZ
		goto fw
	}
	goto y
fO:
	eY = p
	goto fP
fQ:
	eZ = ca
	goto fR
X:
	m.StepsLeft = b - 1
	Fn10874(m, p, e4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	cc = kf
	goto fz
fA:
	kj = int32(1) << (uint(ki) % 32)
	goto fB
aJ:
	if uint32(kr) < 2 {
		ap = aW
		aq = ao
		goto s
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+12)))
	if sj == 1 {
		goto fU
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e1+kq<<3)+4))
	if cf == -1 {
		goto fT
	}
	sk = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if uint32(sk) <= uint32(cf) {
		goto fS
	}
	sl = *(*int32)(unsafe.Add(a, uint32(eW)))
	ap = cf
	aq = sl + cf*28
	goto s
fC:
	sh = *(*int32)(unsafe.Add(a, uint32(e1+cd<<3)))
	if sh == p {
		kq = cd
		kr = e0
		goto aJ
	}
	goto fD
fF:
	si = *(*int32)(unsafe.Add(a, uint32(e1+ce<<3)))
	if si == p {
		kq = ce
		kr = e2
		goto aJ
	}
	goto fG
aK:
	sB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aY)+56)), base.Ui32(int32(1))))
	fe = 0
	goto eY
fV:
	m.StepsLeft = b - 1
	Fn10874(m, a2, cj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	m.StepsLeft = b - 1
	Fn10874(m, aZ, ch)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	ss = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aY)+56)), base.Ui32(int32(1))))
	ky = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)+52))))
	ch = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	if ch != 0 {
		goto fX
	}
fY:
	if cg != 0 {
		goto fZ
	}
	goto aK
f0:
	if cg != 0 {
		goto f1
	}
f2:
	sz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aY)+56)), base.Ui32(int32(1))))
	sA = *(*int32)(unsafe.Add(a, uint32(a0)))
	kA = sA
	goto eX
fX:
	st = *(*int32)(unsafe.Add(a, uint32(ky)))
	e6 = ch
	ci = kx
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(uint32(e6-ci)>>1) + ci
	if uint32(ch) <= uint32(aZ) {
		goto fW
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(st+aZ<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	su = base.B2i32(uint32(ar) < uint32(a1))
	if su == 0 {
		goto f4
	}
f5:
	if uint32(ar) < uint32(a1) {
		goto f6
	}
	e7 = e6
f7:
	if uint32(ar) < uint32(a1) {
		goto f8
	}
	e8 = aZ + 1
f9:
	if e7 != e8 {
		e6 = e7
		ci = e8
		goto f3
	}
	goto fY
f4:
	sv = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if uint32(ar) < uint32(a1+sv) {
		goto f0
	}
	goto f5
f6:
	e7 = aZ
	goto f7
f8:
	e8 = ci
	goto f9
fZ:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	goto aK
f1:
	cj = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if cj != 0 {
		goto ga
	}
gb:
	kz = 0
gc:
	*(*int32)(unsafe.Add(a, uint32(cg))) = kz
	goto f2
ga:
	ck = ar - a1
	sw = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	e9 = cj
	cl = 0
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(uint32(e9-cl)>>1) + cl
	if uint32(cj) <= uint32(a2) {
		goto fV
	}
	fa = sw + a2*28
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	sx = base.B2i32(uint32(ck) < uint32(fb))
	if sx == 0 {
		goto ge
	}
gf:
	if uint32(ck) < uint32(fb) {
		goto gg
	}
	fc = e9
gh:
	if uint32(ck) < uint32(fb) {
		goto gi
	}
	fd = a2 + 1
gj:
	if fc != fd {
		e9 = fc
		cl = fd
		goto gd
	}
	goto gb
ge:
	sy = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	if uint32(ck) < uint32(sy) {
		kz = fa
		goto gc
	}
	goto gf
gg:
	fc = a2
	goto gh
gi:
	fd = cl
	goto gj
W:
	kI = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if j8 != kI {
		goto gk
	}
gl:
	m.G0 = h + 304
	goto e3
gm:
	if ff == fg {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, fg)
	a = m.M
	b = m.StepsLeft
	goto W
eZ:
	m.StepsLeft = b - 1
	sG = Fn11044(m, h, a3, 32)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	if sG == 0 {
		goto gm
	}
	sH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kC = sH
	kD = fg
	goto e1
gk:
	m.StepsLeft = b - 1
	Fn1062(m, kI)
	a = m.M
	b = m.StepsLeft
	goto gl
bE:
	D = 1
	goto g
aL:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	sS = *(*int32)(unsafe.Add(a, uint32(i+24)))
	kK = *(*int32)(unsafe.Add(a, uint32(sS+32)))
	fk = *(*int32)(unsafe.Add(a, uint32(kK)+48))
	if fk == 0 {
		goto aM
	}
	sT = *(*int32)(unsafe.Add(a, uint32(kK)+52))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(sU)+20))
	sV = *(*int32)(unsafe.Add(a, uint32(fk)))
	if uint32(sV) <= uint32(kL) {
		goto aM
	}
	kM = fk + 8
	if kM != 0 {
		goto gn
	}
	fl = 4
gp:
	if fl != 0 {
		goto gq
	}
	kN = 4
gr:
	sW = *(*int32)(unsafe.Add(a, uint32(kL<<2+kN)))
	w = sW & -8
	goto l
gn:
	fl = kM
	goto gp
gq:
	kN = fl
	goto gr
Y:
	w = fp
	goto l
bG:
	kO = 0
	sX = *(*int32)(unsafe.Add(a, uint32(i+32)))
	nU = *(*int64)(unsafe.Add(a, uint32(sX+16)))
	if nU&-4294967296 == -523986010112 {
		fp = kO
		goto Y
	}
	fm = base.I32_wrap_i64(nU)
	if fm == 0 {
		fp = kO
		goto Y
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+48))
	if fn == 0 {
		goto aL
	}
	sY = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(sZ)+20))
	s0 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if uint32(s0) <= uint32(kP) {
		goto aL
	}
	kQ = fn + 8
	if kQ != 0 {
		goto gs
	}
	fo = 4
gt:
	if fo != 0 {
		goto gu
	}
	kR = 4
gv:
	s1 = *(*int32)(unsafe.Add(a, uint32(kP<<2+kR)))
	w = s1 & -8
	goto l
gs:
	fo = kQ
	goto gt
gu:
	kR = fo
	goto gv
gw:
	kS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	s4 = *(*int32)(unsafe.Add(a, uint32(kS)))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(s6)+6)))
	if s7&2 == 0 {
		goto gx
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(kS+56)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+832))
	fp = s9
	goto Y
bH:
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+8)))
	if s2&2 == 0 {
		goto gw
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(i+32)))
	w = s3
	goto l
bJ:
	w = 0
	goto l
gx:
	w = 0
	goto l
Z:
	te = *(*int32)(unsafe.Add(a, uint32(fr)))
	tf = *(*int32)(unsafe.Add(a, uint32(te)+4))
	m.StepsLeft = b - 1
	tg = Fn5666(m, kT, fq, kU, tf)
	a = m.M
	b = m.StepsLeft
	g = tg
	goto bO
bK:
	k3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+4)))
	if tc != 0 {
		goto F
	}
	fr = k3
	goto Z
bN:
	kZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if kZ != 0 {
		goto gy
	}
gz:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	kV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if kV != 0 {
		goto gA
	}
gB:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	fr = cq
	goto Z
gA:
	cq = kV
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if uint32(kW) <= 14 {
		goto gE
	}
gF:
	kY = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if kY != 0 {
		cq = kY
		goto gD
	}
	goto gB
gE:
	kX = int32(1) << (uint(kW) % 32)
	if kX&19871 != 0 {
		goto gC
	}
	if kX&12384 != 0 {
		goto F
	}
	goto gF
gG:
	fr = cr
	goto Z
gy:
	cr = kZ
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	if uint32(k0) <= 14 {
		goto gI
	}
gJ:
	k2 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if k2 != 0 {
		cr = k2
		goto gH
	}
	goto gz
gI:
	k1 = int32(1) << (uint(k0) % 32)
	if k1&19871 != 0 {
		goto gG
	}
	if k1&12384 != 0 {
		goto F
	}
	goto gJ
bQ:
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(g)+42)))
	tl = tk + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+42)) = uint16(tl)
	tm = *(*int32)(unsafe.Add(a, uint32(k6)))
	ft = tm
	goto bR
bS:
	tn = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = tn + 1
	goto G
bT:
	lb = s
	fu = at + s<<2
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 3 < uint32(tp) {
		goto b
	}
	fv = lb + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = fv
	if fv != X {
		lb = fv
		fu = fu + 4
		goto gK
	}
	goto b
bU:
	if lc != 0 {
		goto gL
	}
	lk = s
	fA = at + s<<2
	fB = a6
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 3 < uint32(ll) {
		goto b
	}
	if ll&1 != 0 {
		goto gN
	}
	ln = fB
gO:
	fC = lk + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = fC
	if fC != X {
		lk = fC
		fA = fA + 4
		fB = ln
		goto gM
	}
	goto b
gL:
	fw = s
	cu = at + s<<2
	fx = a6
	fy = ld
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 3 < uint32(le) {
		goto b
	}
	if uint32(fw) < uint32(ct) {
		goto gQ
	}
	lg = fy
	lh = le
gR:
	if lh&1 != 0 {
		goto gS
	}
	lj = fx
gT:
	fz = fw + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = fz
	if fz != X {
		fw = fz
		cu = cu + 4
		fx = lj
		fy = lg
		goto gP
	}
	goto b
gQ:
	lf = fy + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+42)) = uint16(lf)
	tq = *(*int32)(unsafe.Add(a, uint32(cu)))
	lg = lf
	lh = tq
	goto gR
gS:
	li = fx + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = li
	lj = li
	goto gT
gN:
	lm = fB + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = lm
	ln = lm
	goto gO
bV:
	fE = s
	cv = at + s<<2
	cw = fD
	cx = a6
	fF = ld
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 3 < uint32(lp) {
		goto b
	}
	lq = base.B2i32(uint32(ct) <= uint32(fE))
	if lq == 0 {
		goto gV
	}
	ls = fF
	fG = lp
gW:
	if fG&1 != 0 {
		goto gX
	}
	lu = 0
	if base.B2i32(lq == lu)&(base.B2i32(lo == lu)|base.B2i32(uint32(fG) < 4)) != 0 {
		fH = cw
		fI = cx
		goto aN
	}
	lv = cw + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = lv
	fH = lv
	fI = cx
aN:
	fJ = fE + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = fJ
	if fJ != X {
		fE = fJ
		cv = cv + 4
		cw = fH
		cx = fI
		fF = ls
		goto gU
	}
	goto b
gV:
	lr = fF + 1
	*(*uint16)(unsafe.Add(a, uint32(g)+42)) = uint16(lr)
	tr = *(*int32)(unsafe.Add(a, uint32(cv)))
	ls = lr
	fG = tr
	goto gW
gX:
	lt = cx + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = lt
	fH = cw
	fI = lt
	goto aN
bW:
	fK = s
	fL = at + s<<2
	cy = fD
	cz = a6
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 3 < uint32(lw) {
		goto b
	}
	if lw&1 != 0 {
		goto gZ
	}
	if uint32(fK) < uint32(ct) {
		fM = cy
		fN = cz
		goto aO
	}
	ly = cy + 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ly
	fM = ly
	fN = cz
aO:
	fO = fK + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = fO
	if fO != X {
		fK = fO
		fL = fL + 4
		cy = fM
		cz = fN
		goto gY
	}
	goto b
gZ:
	lx = cz + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = lx
	fM = cy
	fN = lx
	goto aO
bY:
	lA = cB + 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = lA
	fR = cA
	fS = lA
	goto al
am:
	tJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tK
	tL = *(*int32)(unsafe.Add(a, uint32(c)+68))
	tM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tM
	D = 1
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	goto am
bZ:
	tC = *(*int32)(unsafe.Add(a, uint32(lG)+140))
	N = tC + fW*72
	lI = *(*int32)(unsafe.Add(a, uint32(N)))
	if lI == 1 {
		goto g0
	}
	tD = *(*int32)(unsafe.Add(a, uint32(N)+56))
	fZ = cC + tD + 176
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+60)))
	if tE != 1 {
		au = fZ
		goto aP
	}
	if lI != 0 {
		goto g1
	}
g2:
	tG = *(*int32)(unsafe.Add(a, uint32(fZ)))
	au = tG
aP:
	n3 = *(*int64)(unsafe.Add(a, uint32(N)+48))
	if uint64(n3&510) < 238 {
		goto g3
	}
	lN = int32(uint32(base.I32_wrap_i64(n3)) >> 1)
g4:
	switch lN&255 - 111 {
	case 0, 12:
		l = -506806140919
		goto a
	default:
	case 13:
		goto g5
	case 14:
		goto g6
	case 15:
		goto g7
	case 16:
		goto g8
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599754
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l5))) = l
	goto ao
g9:
	l = base.I64_extend_i32_u(Z) | -541165879296
	goto a
g0:
	lJ = *(*int32)(unsafe.Add(a, uint32(N)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(N)+32))
	nV = *(*int64)(unsafe.Add(a, uint32(N)+24))
	if uint64(nV&510) < 238 {
		goto ha
	}
	lK = int32(uint32(base.I32_wrap_i64(nV)) >> 1)
hb:
	switch lK&255 - 111 {
	case 0, 12:
		l = -506806140919
		goto a
	default:
	case 13:
		goto hc
	case 14:
		goto hd
	case 15:
		goto he
	case 16:
		goto g9
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599341
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	c0 = base.I64_extend_i32_u(Z) | base.I64_extend_i32_u(lJ)<<32
	ac = base.F64_reinterpret_i64(c0)
	fY = 0
	n1 = c0 & 9223372036854775807
	n2 = 9218868437227405312
	if base.B2i32(base.F64_ge(ac, float64(-2.147483648e+09)) == fY)|(base.B2i32(c0 == int64(-9223372036854775807-1))|base.B2i32(n1 == n2)|base.B2i32(uint64(n2) < uint64(n1)))|(base.B2i32(base.F64_le(ac, float64(2.147483647e+09)) == fY)|base.F64_ne(ac, base.F64_trunc(ac))) == fY {
		goto hf
	}
	if base.F64_eq(ac, ac) != 0 {
		l = c0
		goto a
	}
	l = 9221120237041090560
	goto a
hd:
	P = base.F32_reinterpret_i32(Z)
	fX = 0
	lL = Z & 2147483647
	lM = 2139095040
	if base.B2i32(base.F32_ge(P, float32(-2.1474836e+09)) == fX)|(base.B2i32(Z == -2147483648)|base.B2i32(lL == lM)|base.B2i32(uint32(lM) < uint32(lL)))|(base.B2i32(base.F32_le(P, float32(2.1474835e+09)) == fX)|base.F32_ne(P, base.F32_trunc(P))) == fX {
		goto hg
	}
	if base.F32_eq(P, P) != 0 {
		goto hh
	}
	l = 9221120237041090560
	goto a
he:
	nW = base.I64_extend_i32_u(Z)
	nX = nW | base.I64_extend_i32_u(lJ)<<32
	oh = base.F64_convert_i64_u(nX)
	nY = base.I64_reinterpret_f64(oh)
	if base.F64_ne(oh, base.F64_convert_i32_s(Z)) != 0 {
		goto hi
	}
	nZ = nW | -541165879296
hj:
	if 2147483647 < uint64(nX) {
		goto hk
	}
	n0 = nZ
hl:
	l = n0
	goto a
ha:
	lK = 111
	goto hb
hi:
	nZ = nY
	goto hj
hk:
	n0 = nY
	goto hl
hg:
	l = base.I64_extend_i32_u(base.I32_trunc_sat_f32_s(P)) | -541165879296
	goto a
hh:
	l = base.I64_reinterpret_f64(base.F64_promote_f32(P))
	goto a
hf:
	l = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(ac)) | -541165879296
	goto a
g1:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(N)+61)))
	if tF != 1 {
		au = fZ
		goto aP
	}
	goto g2
g5:
	I = *(*float64)(unsafe.Add(a, uint32(au)))
	n7 = base.I64_reinterpret_f64(I)
	n8 = n7 & 9223372036854775807
	n9 = 9218868437227405312
	f1 = 0
	if base.B2i32(n7 == int64(-9223372036854775807-1))|base.B2i32(n8 == n9)|base.B2i32(uint64(n9) < uint64(n8))|base.B2i32(base.F64_ge(I, float64(-2.147483648e+09)) == f1)|(base.B2i32(base.F64_le(I, float64(2.147483647e+09)) == f1)|base.F64_ne(I, base.F64_trunc(I))) == f1 {
		goto hm
	}
	if base.F64_ne(I, I) != 0 {
		goto hn
	}
	oj = I
ho:
	l = base.I64_reinterpret_f64(oj)
	goto a
g6:
	J = *(*float32)(unsafe.Add(a, uint32(au)))
	lO = base.I32_reinterpret_f32(J)
	lP = lO & 2147483647
	lQ = 2139095040
	f0 = 0
	if base.B2i32(lO == -2147483648)|base.B2i32(lP == lQ)|base.B2i32(uint32(lQ) < uint32(lP))|base.B2i32(base.F32_ge(J, float32(-2.1474836e+09)) == f0)|(base.B2i32(base.F32_le(J, float32(2.1474835e+09)) == f0)|base.F32_ne(J, base.F32_trunc(J))) == f0 {
		goto hp
	}
	if base.F32_eq(J, J) != 0 {
		goto hq
	}
	l = 9221120237041090560
	goto a
g7:
	c1 = *(*int64)(unsafe.Add(a, uint32(au)))
	oi = base.F64_convert_i64_s(c1)
	n4 = base.I64_reinterpret_f64(oi)
	if base.F64_ne(oi, base.F64_convert_i32_s(base.I32_wrap_i64(c1))) != 0 {
		goto hr
	}
	n5 = c1&4294967295 | -541165879296
hs:
	if uint64(c1-2147483648) < 18446744069414584320 {
		goto ht
	}
	n6 = n5
hu:
	l = n6
	goto a
g8:
	v8 = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	l = v8 | -541165879296
	goto a
g3:
	lN = 111
	goto g4
hr:
	n5 = n4
	goto hs
ht:
	n6 = n4
	goto hu
hp:
	l = base.I64_extend_i32_u(base.I32_trunc_sat_f32_s(J)) | -541165879296
	goto a
hq:
	l = base.I64_reinterpret_f64(base.F64_promote_f32(J))
	goto a
hm:
	l = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(I)) | -541165879296
	goto a
hn:
	oj = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ho
hv:
	lS = c + 12
	lT = f3 + 8
	if lT != 0 {
		goto hw
	}
	f4 = 4
hx:
	if f4 != 0 {
		goto hy
	}
	lU = 4
hz:
	tQ = *(*int32)(unsafe.Add(a, uint32(lR<<2+lU)))
	a8 = tQ & -8
	lV = *(*int32)(unsafe.Add(a, uint32(a8)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	switch f5 - 1 {
	case 0:
		goto hA
	case 1, 2, 3, 6:
		goto hB
	case 4, 5:
		mc = 16777216
		goto hC
	case 7:
		goto hD
	default:
	}
aa:
	mc = 0
hC:
	m.StepsLeft = b - 1
	tS = Fn5666(m, lS, f5, lV, mc)
	a = m.M
	b = m.StepsLeft
	e = tS
hE:
	md = *(*int32)(unsafe.Add(a, uint32(e)+36))
	tW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if md == tW {
		C = 1
		goto h
	}
	j = md
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tX = *(*int32)(unsafe.Add(a, uint32(l3)))
	tY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	me = tY + j<<2
	cG = *(*int32)(unsafe.Add(a, uint32(me)))
	if tX != cG&-4 {
		goto hG
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if l4|base.B2i32(uint32(j) < uint32(cR)) != 0 {
		goto ab
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ua = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mL = base.B2i32(uint32(t8) <= uint32(j)) & base.B2i32(uint32(t9) <= uint32(j)) & base.B2i32(uint32(ua) <= uint32(j))
	mM = 0
	mN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if base.B2i32(mL == mM)|base.B2i32(uint32(mN) <= uint32(j)) == mM {
		goto hH
	}
hI:
	if mL&base.B2i32(uint32(mN) <= uint32(j)) == 0 {
		goto ab
	}
	uc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(uc) <= uint32(j) {
		goto ab
	}
hJ:
	gz = 0
	ud = m.G0
	k = ud - 32
	m.G0 = k
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	mO = bb & 7
	if mO == gz {
		goto hK
	}
	mP = 1
	if bb&mP != 0 {
		aB = base.I64_extend_i32_u(int32(uint32(bb)>>(uint(mP)%32))) | -541165879296
		goto ac
	}
	if mO != 4 {
		aB = -523986010112
		goto ac
	}
	aB = base.I64_extend_i32_u(bb&-8) | -485331304448
ac:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(k))) = l0 + 52
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ue
	if aB&-4294967296 == -489626271744 {
		bc = base.I32_wrap_i64(aB)
		goto hL
	}
	m.StepsLeft = b - 1
	uf = Fn5996(m, l0, k+8)
	a = m.M
	b = m.StepsLeft
	bc = uf
hL:
	gA = 0
	if bc == gA {
		bd = gA
		goto aQ
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if mQ&16 == 0 {
		goto hM
	}
	aw = bc
	gC = mQ
hN:
	mR = aw + 8
	mS = gC & 64
	if gC&1024 != 0 {
		goto hO
	}
	uj = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if mS != 0 {
		goto hP
	}
	gE = uj
hQ:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = gE
	uk = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = gE + uk<<1
	mU = k + 28
	m.StepsLeft = b - 1
	Fn6418(m, mU, l0, k+20)
	a = m.M
	b = m.StepsLeft
	mV = mU
hR:
	ul = *(*int32)(unsafe.Add(a, uint32(mV)))
	bd = ul
aQ:
	um = *(*int32)(unsafe.Add(a, uint32(k)))
	un = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(um))) = un
	m.G0 = k + 32
	if bd == 0 {
		C = gz
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	m.StepsLeft = b - 1
	Fn11038(m, l0, 101, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	C = gz
h:
	vV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	vW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vW
	D = C
	goto g
bn:
	tN = *(*int32)(unsafe.Add(a, uint32(f2)+52))
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(tO)+20))
	tP = *(*int32)(unsafe.Add(a, uint32(f3)))
	if uint32(lR) < uint32(tP) {
		goto hv
	}
	goto bo
hw:
	f4 = lT
	goto hx
hy:
	lU = f4
	goto hz
ad:
	tT = *(*int32)(unsafe.Add(a, uint32(f6)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+4))
	m.StepsLeft = b - 1
	tV = Fn5666(m, lS, f5, lV, tU)
	a = m.M
	b = m.StepsLeft
	e = tV
	goto hE
hA:
	mb = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(mb)+4)))
	if tR != 0 {
		goto aa
	}
	f6 = mb
	goto ad
hD:
	l7 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if l7 != 0 {
		goto hS
	}
hT:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	lW = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if lW != 0 {
		goto hU
	}
hV:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
hW:
	f6 = cE
	goto ad
hU:
	cE = lW
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+4)))
	if uint32(lX) <= 14 {
		goto hY
	}
hZ:
	lZ = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if lZ != 0 {
		cE = lZ
		goto hX
	}
	goto hV
hY:
	lY = int32(1) << (uint(lX) % 32)
	if lY&19871 != 0 {
		goto hW
	}
	if lY&12384 != 0 {
		goto aa
	}
	goto hZ
h0:
	f6 = cF
	goto ad
hS:
	cF = l7
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+4)))
	if uint32(l8) <= 14 {
		goto h2
	}
h3:
	ma = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if ma != 0 {
		cF = ma
		goto h1
	}
	goto hT
h2:
	l9 = int32(1) << (uint(l8) % 32)
	if l9&19871 != 0 {
		goto h0
	}
	if l9&12384 != 0 {
		goto aa
	}
	goto h3
hG:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if cH&7 == 0 {
		goto ae
	}
	mf = 0
	mg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(cH&1 == mf)|base.B2i32(uint32(mg) <= uint32(j)) == mf {
		goto h4
	}
	f7 = cG
h5:
	if f7&1 != 0 {
		goto h6
	}
	mh = 0
	if base.B2i32(cH&2 == mh)|(base.B2i32(cH&8 == mh)|base.B2i32(uint32(f7) < 4))&base.B2i32(uint32(j) < uint32(mg)) != 0 {
		goto ae
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t3 + 1
ae:
	mi = 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j + mi
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if a9&16 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if t == aa {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if a9&7 == 0 {
		goto h7
	}
	mk = a9 & 1
	ba = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a9&2 == 0 {
		goto h8
	}
	mw = a9 & 8
	gh = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if mk != 0 {
		goto h9
	}
	if mw != 0 {
		goto ia
	}
	gu = t
	gv = av + t<<2
	cP = gh
	cQ = ba
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 3 < uint32(mH) {
		goto e
	}
	if mH&1 != 0 {
		goto ic
	}
	if uint32(gu) < uint32(cI) {
		gw = cP
		gx = cQ
		goto aR
	}
	mJ = cP + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = mJ
	gw = mJ
	gx = cQ
aR:
	gy = gu + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = gy
	if gy != aa {
		gu = gy
		gv = gv + 4
		cP = gw
		cQ = gx
		goto ib
	}
e:
	mK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	t7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if mK != t7 {
		j = mK
		goto hF
	}
	C = mi
	goto h
h4:
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	t0 = tZ + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(t0)
	t1 = *(*int32)(unsafe.Add(a, uint32(me)))
	f7 = t1
	goto h5
h6:
	t2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = t2 + 1
	goto ae
h7:
	mj = t
	f8 = av + t<<2
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 3 < uint32(t4) {
		goto e
	}
	f9 = mj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f9
	if f9 != aa {
		mj = f9
		f8 = f8 + 4
		goto id
	}
	goto e
h8:
	if mk != 0 {
		goto ie
	}
	ms = t
	ge = av + t<<2
	gf = ba
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 3 < uint32(mt) {
		goto e
	}
	if mt&1 != 0 {
		goto ih
	}
	mv = gf
ii:
	gg = ms + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = gg
	if gg != aa {
		ms = gg
		ge = ge + 4
		gf = mv
		goto ig
	}
	goto e
ie:
	ga = t
	cJ = av + t<<2
	gb = ba
	gc = ml
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 3 < uint32(mm) {
		goto e
	}
	if uint32(ga) < uint32(cI) {
		goto ik
	}
	mo = gc
	mp = mm
il:
	if mp&1 != 0 {
		goto im
	}
	mr = gb
in:
	gd = ga + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = gd
	if gd != aa {
		ga = gd
		cJ = cJ + 4
		gb = mr
		gc = mo
		goto ij
	}
	goto e
ik:
	mn = gc + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(mn)
	t5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	mo = mn
	mp = t5
	goto il
im:
	mq = gb + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mq
	mr = mq
	goto in
ih:
	mu = gf + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mu
	mv = mu
	goto ii
h9:
	gi = t
	cK = av + t<<2
	cL = gh
	cM = ba
	gj = ml
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 3 < uint32(mx) {
		goto e
	}
	my = base.B2i32(uint32(cI) <= uint32(gi))
	if my == 0 {
		goto ip
	}
	mA = gj
	gk = mx
iq:
	if gk&1 != 0 {
		goto ir
	}
	mC = 0
	if base.B2i32(my == mC)&(base.B2i32(mw == mC)|base.B2i32(uint32(gk) < 4)) != 0 {
		gl = cL
		gm = cM
		goto aS
	}
	mD = cL + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = mD
	gl = mD
	gm = cM
aS:
	gn = gi + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = gn
	if gn != aa {
		gi = gn
		cK = cK + 4
		cL = gl
		cM = gm
		gj = mA
		goto io
	}
	goto e
ip:
	mz = gj + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(mz)
	t6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	mA = mz
	gk = t6
	goto iq
ir:
	mB = cM + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mB
	gl = cL
	gm = mB
	goto aS
ia:
	gp = t
	gq = av + t<<2
	cN = gh
	cO = ba
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 3 < uint32(mE) {
		goto e
	}
	if mE&1 != 0 {
		goto it
	}
	if uint32(gp) < uint32(cI) {
		gr = cN
		gs = cO
		goto aT
	}
	mG = cN + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = mG
	gr = mG
	gs = cO
aT:
	gt = gp + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = gt
	if gt != aa {
		gp = gt
		gq = gq + 4
		cN = gr
		cO = gs
		goto is
	}
	goto e
it:
	mF = cO + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mF
	gr = cN
	gs = mF
	goto aT
ic:
	mI = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mI
	gw = cP
	gx = mI
	goto aR
ab:
	ax = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	mW = cS & 7
	uo = base.B2i32(uint32(j) < uint32(cR))
	if uint32(j) < uint32(cR) {
		goto iu
	}
	mX = 0
iv:
	if mX != 0 {
		C = ax
		goto h
	}
	if uo|cS&8 == 0 {
		goto iw
	}
ix:
	if cG&1 != 0 {
		C = ax
		goto h
	}
	if base.B2i32(mW == 0)|base.B2i32(uint32(j) < uint32(cR)) != 0 {
		B = -1
		goto aU
	}
	if cS&1 == 0 {
		goto aV
	}
	uq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(uq) <= uint32(j) {
		goto aV
	}
	ur = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	B = ur
aU:
	if y != 0 {
		goto iy
	}
	uy = m.G0
	be = uy - 16
	m.G0 = be
	gG = *(*int32)(unsafe.Add(a, uint32(l2)))
	m5 = *(*int32)(unsafe.Add(a, uint32(gG)))
	uz = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = *(*int32)(unsafe.Add(a, uint32(uz)))
	if m6 == 25511584 {
		az = gG
		goto aW
	}
	H = m6
	bf = gG
	m7 = m5
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(base.B2i32(H == 25511560)|base.B2i32(H == 25511672)|(base.B2i32(H == 25511648)|base.B2i32(H == 25511608))|(base.B2i32(H == 25511536)|base.B2i32(H == 25511512)|base.B2i32(H == 25511488)) == 0)&base.B2i32(H != 25511464) != 0 {
		goto iA
	}
	na = bf + 16
iB:
	gH = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(gH)))
	uF = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(uF)))
	if nc != 25511584 {
		H = nc
		bf = gH
		m7 = nb
		goto iz
	}
	az = gH
aW:
	uG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[4])))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+412))
	m.StepsLeft = b - 1
	Fn6985(m, be+8, az, l0, uI)
	a = m.M
	b = m.StepsLeft
	gI = 0
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(be)+12)))
	if uJ == gI {
		O = gI
		goto z
	}
	uK = *(*int32)(unsafe.Add(a, uint32(be)+8))
	gJ = int32(uint32(uK) >> 8)
	uL = *(*int32)(unsafe.Add(a, uint32(az)))
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+4))
	nd = int32(uint32(uM)>>6) & 31
	if uint32(gJ) < uint32(nd) {
		goto iC
	}
	uN = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ne = uN + (gJ-nd)<<3
iD:
	oa = *(*int64)(unsafe.Add(a, uint32(ne)))
	if oa&-4294967296 != -498216206336 {
		O = gI
		goto z
	}
	O = base.I32_wrap_i64(oa)
z:
	m.G0 = be + 16
	if O == 0 {
		goto af
	}
	ob = *(*int64)(unsafe.Add(a, uint32(O+48)))
	if base.B2i32(ob&-4294967296 != -541165879296)|base.B2i32(ob&4294967295 == 2147483647) != 0 {
		goto af
	}
	oc = *(*int64)(unsafe.Add(a, uint32(O+40)))
	if oc&-4294967296 != -498216206336 {
		goto af
	}
	if l4 == 0 {
		goto iE
	}
	uO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(oc))+12))
	wa = *(*int64)(unsafe.Add(a, uint32(uO+B<<3)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = wa
f:
	wg = *(*int64)(unsafe.Add(a, uint32(l5)))
	if wg == -506806140919 {
		goto iF
	}
	nI = 0
iG:
	*(*int32)(unsafe.Add(a, uint32(l6))) = nI
	C = ax
	goto h
hH:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if ub&32 == 0 {
		goto hJ
	}
	goto hI
hK:
	aB = base.I64_extend_i32_u(bb) | -489626271744
	goto ac
hM:
	m.StepsLeft = b - 1
	gB = Fn5955(m, bc, l0)
	a = m.M
	b = m.StepsLeft
	if gB == 0 {
		bd = gA
		goto aQ
	}
	ug = *(*int32)(unsafe.Add(a, uint32(gB)))
	aw = gB
	gC = ug
	goto hN
hO:
	uh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if mS != 0 {
		goto iH
	}
	gD = uh
iI:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = gD
	ui = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = gD + ui
	mT = k + 28
	m.StepsLeft = b - 1
	Fn6424(m, mT, l0, k+20)
	a = m.M
	b = m.StepsLeft
	mV = mT
	goto hR
iH:
	gD = mR
	goto iI
hP:
	gE = mR
	goto hQ
iu:
	mX = mW
	goto iv
iE:
	nD = *(*int32)(unsafe.Add(a, uint32(O+40)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+12))
	vJ = *(*int32)(unsafe.Add(a, uint32(nE-16)))
	nF = nE + B<<3
	og = *(*int64)(unsafe.Add(a, uint32(nF)))
	if uint64(og) < 18446743571198377984 {
		goto t
	}
	bj = base.I32_wrap_i64(og)
	cZ = bj & -1048576
	vK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if vK != 0 {
		goto t
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cZ)+32))
	vL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gX)+8))))
	if vL == 0 {
		goto t
	}
	vM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ+int32(uint32(bj)>>6)&16380-192)))))
	if int32(uint32(vM)>>(uint(int32(uint32(bj)>>3))%32))&1 != 0 {
		goto t
	}
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+16)))
	if vN == 1 {
		goto iJ
	}
iK:
	vS = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(bj&-4096)+4)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, vS, bj, vU)
	a = m.M
	b = m.StepsLeft
t:
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(nF))) = g3
	if uint64(g3) < 18446743571198377984 {
		goto aX
	}
	nG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g3)&-1048576)))
	if nG == 0 {
		goto aX
	}
	nH = 1
	m.StepsLeft = b - 1
	Fn1174(m, nG, nD, nH, int32(uint32(vJ)>>21)+B, nH)
	a = m.M
	b = m.StepsLeft
aX:
	goto f
iL:
	if cG&1 != 0 {
		C = ax
		goto h
	}
	ab = j & 65535
	if y != 0 {
		goto iM
	}
	vv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(vv+32)))
	if cX != 0 {
		goto iN
	}
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 2
	C = ax
	goto h
iw:
	up = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(j) < uint32(up) {
		goto iL
	}
	goto ix
aV:
	us = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if cS&2 != 0 {
		goto iO
	}
	mY = -1
iP:
	B = mY
	goto aU
iO:
	mY = us
	goto iP
iy:
	ut = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ut
	mZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ay = mZ & -4
	switch mZ & 3 {
	case 0:
		goto iQ
	case 1:
		goto iR
	default:
	}
	uu = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(uu)+40)))
	if uv&4 != 0 {
		goto iS
	}
	gF = 0
iT:
	m0 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if uint32(m0) < uint32(gF) {
		goto iU
	}
	m1 = m0
iV:
	m2 = 3
	cT = ay + m1<<(uint(m2)%32) + B<<(uint(m2)%32) + 56
aY:
	if l4 != 0 {
		goto iW
	}
	m3 = cT
iX:
	if l4 != 0 {
		goto iY
	}
	m4 = l5
iZ:
	v9 = *(*int64)(unsafe.Add(a, uint32(m4)))
	*(*int64)(unsafe.Add(a, uint32(m3))) = v9
	goto f
iR:
	cT = ay + (B^-1)<<3
	goto aY
iQ:
	cT = ay + B<<3 - -64
	goto aY
iS:
	uw = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(uw+18))))
	gF = ux
	goto iT
iU:
	m1 = gF
	goto iV
iW:
	m3 = l5
	goto iX
iY:
	m4 = cT
	goto iZ
af:
	uP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(uP+32)))
	if cU != 0 {
		goto i0
	}
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 2
	C = ax
	goto h
iA:
	m8 = 0
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(m7)+4)))
	if uA&48 != 0 {
		O = m8
		goto z
	}
	uB = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uB != 25500332 {
		O = m8
		goto z
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bf+16)))
	uC = *(*int32)(unsafe.Add(a, uint32(m9)))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	if uE == 25511584 {
		az = m9
		goto aW
	}
	na = bf + 24
	goto iB
iC:
	ne = az + gJ<<3 + 16
	goto iD
i0:
	nf = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gK = *(*int32)(unsafe.Add(a, uint32(nf)+48))
	if gK == 0 {
		goto aZ
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(nf)+52))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+8))
	ng = *(*int32)(unsafe.Add(a, uint32(uR)+20))
	uS = *(*int32)(unsafe.Add(a, uint32(gK)))
	if uint32(uS) <= uint32(ng) {
		goto aZ
	}
	nh = gK + 8
	if nh != 0 {
		goto i1
	}
	gL = 4
i2:
	if gL != 0 {
		goto i3
	}
	ni = 4
i4:
	uT = *(*int32)(unsafe.Add(a, uint32(ng<<2+ni)))
	nj = uT & -8
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(nj)+4)))
	if uU != 0 {
		goto i5
	}
	uV = *(*int32)(unsafe.Add(a, uint32(nj)))
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(uV)+12)))
	gM = uW
i6:
	if l4 != 0 {
		goto i7
	}
	nl = gM + B
	nm = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	uY = *(*int32)(unsafe.Add(a, uint32(nm-16)))
	nn = nm + nl<<3
	od = *(*int64)(unsafe.Add(a, uint32(nn)))
	if uint64(od) < 18446743571198377984 {
		goto u
	}
	bg = base.I32_wrap_i64(od)
	cV = bg & -1048576
	uZ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if uZ != 0 {
		goto u
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cV)+32))
	u0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gN)+8))))
	if u0 == 0 {
		goto u
	}
	u1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV+int32(uint32(bg)>>6)&16380-192)))))
	if int32(uint32(u1)>>(uint(int32(uint32(bg)>>3))%32))&1 != 0 {
		goto u
	}
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+16)))
	if u2 == 1 {
		goto i8
	}
i9:
	u7 = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg&-4096)+4)))
	u9 = *(*int32)(unsafe.Add(a, uint32(u8<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, u7, bg, u9)
	a = m.M
	b = m.StepsLeft
u:
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(nn))) = g0
	if uint64(g0) < 18446743571198377984 {
		goto a0
	}
	no = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g0)&-1048576)))
	if no == 0 {
		goto a0
	}
	np = 1
	m.StepsLeft = b - 1
	Fn1174(m, no, cU, np, int32(uint32(uY)>>21)+nl, np)
	a = m.M
	b = m.StepsLeft
a0:
	goto f
aZ:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i1:
	gL = nh
	goto i2
i3:
	ni = gL
	goto i4
i5:
	gM = 0
	goto i6
i7:
	uX = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	nk = 3
	wb = *(*int64)(unsafe.Add(a, uint32(uX+gM<<(uint(nk)%32)+B<<(uint(nk)%32))))
	*(*int64)(unsafe.Add(a, uint32(l5))) = wb
	goto f
i8:
	u3 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+68))
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5+172)))
	if u4 != u6 {
		goto u
	}
	goto i9
iM:
	nq = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = nq
	va = *(*int32)(unsafe.Add(a, uint32(c)+76))
	vb = *(*int32)(unsafe.Add(a, uint32(va)+40))
	nr = 201326592
	if vb&nr != nr {
		gT = nq
		goto a1
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(c+8)))
	gP = ns & -4
	switch ns & 3 {
	case 0:
		goto ja
	case 1:
		goto jb
	default:
	}
	ve = *(*int32)(unsafe.Add(a, uint32(gP)+36))
	gQ = base.B2i32(ve != 0)
a2:
	if gQ == 0 {
		gT = gO
		goto a1
	}
	nt = gO & 3
	if nt == 1 {
		goto jc
	}
	nu = 36
jd:
	if nt != 0 {
		goto je
	}
	nv = 24
jf:
	gR = *(*int32)(unsafe.Add(a, uint32(gO&-4+nv)))
	if l4 != 0 {
		goto jg
	}
	vg = *(*int32)(unsafe.Add(a, uint32(gR+24)))
	nw = vg + ab<<3
	g1 = *(*int64)(unsafe.Add(a, uint32(nw)+16))
	if g1&-4294967296 != -506806140928 {
		goto jh
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8621258
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	aA = gT & -4
	ny = gT & 3
	if l4 != 0 {
		goto ji
	}
	switch ny {
	case 0:
		goto jj
	case 1:
		goto jk
	default:
	}
	gV = aA + 56
a3:
	we = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(gV+ab<<3))) = we
	goto f
jb:
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+32)))
	gQ = int32(uint32(vd&16) >> 4)
	goto a2
ja:
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	gQ = int32(uint32(vc&8) >> 3)
	goto a2
jc:
	nu = 20
	goto jd
je:
	nv = nu
	goto jf
jg:
	vf = *(*int32)(unsafe.Add(a, uint32(gR+24)))
	oe = *(*int64)(unsafe.Add(a, uint32(vf+ab<<3)+16))
	if oe&-4294967296 == -506806140928 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(l5))) = oe
	goto f
a4:
	goto f
jl:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
jh:
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	if aC&-4294967296 == -506806140928 {
		goto jl
	}
	nx = nw + 16
	vh = *(*int32)(unsafe.Add(a, uint32(gR&-1048576)))
	if vh == 0 {
		m.StepsLeft = b - 1
		Fn1436(m, nx, l5)
		a = m.M
		b = m.StepsLeft
		goto a4
	}
	if uint64(g1) < 18446743571198377984 {
		aD = aC
		goto v
	}
	bh = base.I32_wrap_i64(g1)
	cW = bh & -1048576
	vi = *(*int32)(unsafe.Add(a, uint32(cW)))
	if vi != 0 {
		aD = aC
		goto v
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cW)+32))
	vj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gS)+8))))
	if vj == 0 {
		aD = aC
		goto v
	}
	vk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW+int32(uint32(bh)>>6)&16380-192)))))
	if int32(uint32(vk)>>(uint(int32(uint32(bh)>>3))%32))&1 != 0 {
		aD = aC
		goto v
	}
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+16)))
	if vl == 1 {
		goto jm
	}
jn:
	vq = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(bh&-4096)+4)))
	vs = *(*int32)(unsafe.Add(a, uint32(vr<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, vq, bh, vs)
	a = m.M
	b = m.StepsLeft
	wc = *(*int64)(unsafe.Add(a, uint32(l5)))
	aD = wc
v:
	*(*int64)(unsafe.Add(a, uint32(nx))) = aD
	goto a4
jm:
	vm = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+68))
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo+172)))
	if vn != vp {
		aD = aC
		goto v
	}
	goto jn
ji:
	switch ny {
	case 0:
		goto jo
	case 1:
		goto jp
	default:
	}
	gU = aA + 56
a5:
	wd = *(*int64)(unsafe.Add(a, uint32(gU+ab<<3)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = wd
	goto f
jp:
	gU = aA + 72
	goto a5
jo:
	vt = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	gU = vt
	goto a5
jk:
	gV = aA + 72
	goto a3
jj:
	vu = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	gV = vu
	goto a3
iN:
	if l4 != 0 {
		goto jq
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	vx = *(*int32)(unsafe.Add(a, uint32(nz-16)))
	nA = nz + ab<<3
	of = *(*int64)(unsafe.Add(a, uint32(nA)))
	if uint64(of) < 18446743571198377984 {
		goto w
	}
	bi = base.I32_wrap_i64(of)
	cY = bi & -1048576
	vy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if vy != 0 {
		goto w
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cY)+32))
	vz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gW)+8))))
	if vz == 0 {
		goto w
	}
	vA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cY+int32(uint32(bi)>>6)&16380-192)))))
	if int32(uint32(vA)>>(uint(int32(uint32(bi)>>3))%32))&1 != 0 {
		goto w
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+16)))
	if vB == 1 {
		goto jr
	}
js:
	vG = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(bi&-4096)+4)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, vG, bi, vI)
	a = m.M
	b = m.StepsLeft
w:
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(nA))) = g2
	if uint64(g2) < 18446743571198377984 {
		goto a6
	}
	nB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g2)&-1048576)))
	if nB == 0 {
		goto a6
	}
	nC = 1
	m.StepsLeft = b - 1
	Fn1174(m, nB, cX, nC, int32(uint32(vx)>>21)+ab, nC)
	a = m.M
	b = m.StepsLeft
a6:
	goto f
jq:
	vw = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	wf = *(*int64)(unsafe.Add(a, uint32(vw+ab<<3)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = wf
	goto f
jr:
	vC = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+68))
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE+172)))
	if vD != vF {
		goto w
	}
	goto js
iJ:
	vO = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+68))
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ+172)))
	if vP != vR {
		goto t
	}
	goto iK
iF:
	nI = 2
	goto iG
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, js, c, jt, bL, ju, eT, eU, eV, eW, eX, eY, eZ, e0, bM, e1 int32
	var jv, e2, jw, e3, bN, bO, bP, e4, bQ, e5, bR, a6, bS, e6, e7, e8 int32
	var h, t, aG, e9, bT, a7, K, jx, fa, bU, g, y, fb, fc, fd, fe int32
	var Y, z, A, bV, jy, ff, bW, bX, fg, jz, jA, fh, fi, jB, fj, bY int32
	var bZ, b0, fk, fl, fm, b1, fn, b2, B, b3, jC, fo, b4, b5, b6, fp int32
	var fq, fr, b7, fs, b8, jD, ft, b9, ca, fu, jE, jF, fv, fw, C, cb int32
	var jG, fx, cc, cd, ce, fy, fz, fA, cf, fB, cg, jH, fC, ch, ci, fD int32
	var jI, jJ, fE, fF, cj, D, ck, jK, fG, cl, cm, cn, fH, fI, fJ, co int32
	var fK, cp, jL, fL, cq, cr, fM, jM, jN, fN, fO, Z, v, a8, fP, jO int32
	var cs, jP, aH, fQ, a9, ba, fR, fS, fT, aI, fU, fV, ct, bb, aa, jQ int32
	var cu, jR, fW, cv, cw, fX, jS, jT, fY, fZ, jU, f0, cx, cy, cz, f1 int32
	var f2, f3, cA, f4, cB, f5, f6, f7, f8, f9, ga, cC, cD, gb, aJ, gc int32
	var ab, jV, cE, jW, gd, cF, ge, cG, jX, jY, gf, gg, jZ, gh, cH, cI int32
	var cJ, gi, gj, gk, cK, gl, cL, gm, gn, gp, gq, cM, gr, cN, cO, j0 int32
	var aK, ac, l, cP, j1, j2, j3, j4, gs, j5, j6, j7, j8, j9, gt, ka int32
	var gu, gv, gw, kb, kc, gx, kd, gy, gz, cQ, cR, ke, w, kf, gA, cS int32
	var gB, gC, gD, cT, kg, kh, gE, ki, kj, gF, kk, kl, km, kn, gG, cU int32
	var ko, kp, kq, gH, bc, i, kr, ks, kt, bd, n, gI, j, aL, cV, gJ int32
	var gK, gL, be, gM, gN, cW, ad, ku, cX, kv, gO, cY, gP, cZ, kw, kx int32
	var gQ, gR, ky, gS, c0, c1, c2, gT, gU, gV, c3, gW, c4, c5, gX, aM int32
	var aN, ae, af, aO, aP, kz, c6, E, ag, gY, aQ, aR, L, gZ, g0, ah int32
	var ai, kA, c7, g1, kB, g2, c8, c9, g3, kC, kD, g4, g5, kE, g6, da int32
	var db, dc, g7, g8, g9, dd, ha, de, bf, hb, df, dg, hc, hd, he, bg int32
	var hf, hg, dh, aj, kF, di, kG, hh, dj, hi, dk, kH, kI, hj, hk, kJ int32
	var hl, dl, dm, dn, hm, hn, ho, do, hp, dp, dq, hq, aS, aT, ak, al int32
	var aU, aV, kK, dr, F, am, hr, aW, aX, N, hs, ht, an, ao, kL, ds int32
	var hu, kM, hv, dt, du, hw, kN, kO, hx, hy, kP, hz, dv, dw, dx, hA int32
	var hB, hC, dy, hD, dz, bh, hE, hF, kQ, dA, hG, hH, hI, bi, hJ, hK int32
	var dB, ap, kR, dC, kS, hL, dD, hM, dE, kT, kU, hN, hO, kV, hP, dF int32
	var dG, dH, hQ, hR, hS, dI, hT, dJ, dK, hU, aY, aZ, aq, ar, a0, a1 int32
	var kW, dL, G, as, hV, a2, a3, O, hW, hX, at, au, kX, dM, hY, kY int32
	var hZ, dN, dO, h0, kZ, k0, h1, h2, k1, h3, dP, dQ, dR, h4, h5, h6 int32
	var dS, h7, dT, bj, bk, dU, k2, bl, h8, dV, k3, k4, k5, k6, k7, dW int32
	var k8, dX, k9, h9, bm, la, o, dY, lb, lc, ld, le, ia, lf, lg, lh int32
	var li, lj, lk, ib, ll, ic, id, ie, lm, ln, ig, lo, ih, ii, dZ, d0 int32
	var lp, x, lq, ij, d1, ik, il, im, d2, lr, ls, in, lt, lu, io, lv int32
	var lw, lx, ly, ip, d3, lz, lA, lB, iq, lC, d4, ir, is, lD, lE, lF int32
	var p, q, P, lG, it, r, lH, iu, iv, d5, iw, lI, ix, bn, av, iy int32
	var d6, d7, lJ, iz, d8, d9, bo, ea, iA, lK, iB, bp, iC, iD, bq, aw int32
	var iE, eb, ec, iF, br, ed, bs, ee, Q, u, iG, iH, iI, lL, lM, iJ int32
	var iK, iL, lN, d, s, bt, lO, iM, iN, lP, ef, iO, bu, iP, a4, R int32
	var bv, eg, bw, iQ, eh, iR, ei, iS, iT, ej, lQ, iU, iV, iW, ek, el int32
	var iX, em, iY, iZ, lR, ax, en, eo, ep, eq, i0, i1, er, lS, i2, i3 int32
	var lT, bx, lU, es, et, lV, lW, eu, ev, ew, H, lX, i4, lY, ex, i5 int32
	var by, i6, a5, ey, bz, i7, ez, i8, eA, i9, ja, eB, lZ, jb, jc, jd int32
	var je, eC, eD, jf, eE, jg, l3, ay, eF, eG, eH, eI, jh, ji, eJ, l4 int32
	var jj, eK, eL, l5, l6, eM, eN, eO, I, l7, jk, l8, bA, jl, l9, k int32
	var ma, mb, mc, e, f int32
	var jm, J, bB, md, me, mf, mg, mh, mi, mj, mk, jn, ml, mm, mn, az int64
	var aA, mo, mp, S, T, mq, bC, jo, mr, ms, mt, aB, aC, mu, mv, U int64
	var V, mw, bD, jp, mx, my, mz, aD, aE, mA, mB, W, X, mC, bE, jq int64
	var mD, mE, mF, eP, eQ, mG, mH, bF, bG, mI, bH, jr, mJ, mK, mL, eR int64
	var eS, mM, mN, bI, bJ, mO, bK, mP, mQ, mR, mS int64
	_, _ = ko, lz
	aF = 0
	js = m.G0
	c = js - 32
	m.G0 = c
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[18])))
	switch l2 - 1 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	default:
	}
	if 1073741823 <= uint32(l2) {
		goto aA
	}
	if l2 != 0 {
		goto b
	}
	h = 1
	t = aF
G:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)+1888))
	if e9 != 0 {
		Y = e9
		goto q
	}
	bT = 1
	jm = base.I64_extend_i32_u(bT) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(jm)>>32)) != 0 {
		goto aB
	}
	a7 = base.I32_wrap_i64(jm)
aC:
	m.StepsLeft = b - 1
	K = Fn1061(m, a7)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto H
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(K-4))))
	fa = 0
	if base.B2i32(jx&3 == fa)|base.B2i32(a7 == fa) != 0 {
		goto H
	}
	base.MemoryFill(m, K, int32(0), a7)
H:
	if K != 0 {
		goto aD
	}
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+1888)) = fe
	Z = fe
	v = bT
g:
	a8 = t * -1640531527
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jO = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[19])))
	cs = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if jP == 0 {
		goto aE
	}
	aH = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	fQ = -2
	a9 = a8 & fQ
	if uint32(a8) <= 1 {
		goto aF
	}
	ba = a9
aG:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fS = int32(uint32(ba) >> (uint(fR) % 32))
	fT = fS << 2
	aI = *(*int32)(unsafe.Add(a, uint32(aH+fT)))
	if aI == 0 {
		bd = a9
		goto h
	}
	fU = 32 - fR
	if aH != 0 {
		goto aH
	}
	fV = 0
aI:
	ct = aH + fV<<2
	if aI&-2 != ba {
		goto r
	}
	bb = fT + ct
	aa = *(*int32)(unsafe.Add(a, uint32(bb)))
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if jQ != l2 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cu&1024 == 0 {
		goto aJ
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cu&64 != 0 {
		goto aK
	}
	f0 = jU
aL:
	cx = 0
	if l2 == cx {
		cB = cx
		goto I
	}
	cy = f0
	cz = l1
	f1 = l2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if f2 == f3 {
		goto aN
	}
	cB = f2 - f3
I:
	if cB == 0 {
		aK = aI
		ac = bb
		goto i
	}
r:
	f5 = -1
	f6 = int32(int64(f5<<(uint(fU)%32)) ^ int64(f5))
	f7 = f6 & (fS + 1)
	f8 = f7 << 2
	f9 = aH + f8
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if ga == 0 {
		bd = a9
		goto h
	}
	cC = f9
	cD = ga
	gb = f7
	aJ = f8 + ct
	gc = 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cD&-2 != ba {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if jV != l2 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cE&1024 == 0 {
		goto aP
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cE&64 != 0 {
		goto aQ
	}
	gh = jZ
aR:
	cH = 0
	if l2 == cH {
		cL = cH
		goto J
	}
	cI = gh
	cJ = l1
	gi = l2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if gj == gk {
		goto aT
	}
	cL = gj - gk
J:
	if cL == 0 {
		cN = cC
		cO = aJ
		goto K
	}
s:
	gm = gc + 1
	gn = (gm + gb) & f6
	gp = gn << 2
	gq = ct + gp
	cM = gp + aH
	gr = *(*int32)(unsafe.Add(a, uint32(cM)))
	if gr != 0 {
		cC = cM
		cD = gr
		gb = gn
		aJ = gq
		gc = gm
		goto aO
	}
	cN = cM
	cO = gq
K:
	j0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	aK = j0
	ac = cO
i:
	if uint32(aK) < 2 {
		bd = a9
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	if l == 0 {
		goto e
	}
	cP = l & -1048576
	j1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if j1 != 0 {
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cP)+32))
	j3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j2)+8))))
	if j3 != 0 {
		goto aU
	}
	gt = cP - -64
	ka = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gt+int32(uint32(l)>>6)&16380-256)))))
	gu = int32(uint32(l) >> 3)
	if int32(uint32(ka)>>(uint(gu)%32))&1 != 0 {
		goto e
	}
	gv = 1
	gw = gu&131071 + gv
	kb = 0
	kc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gt+int32(uint32(gw)>>3)&32764-256)))))
	if int32(uint32(kc)>>(uint(gw)%32))&gv == kb {
		goto e
	}
	gx = 7
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	gy = *(*int32)(unsafe.Add(a, uint32(kd<<2)+uint32(_consts[3])))
	if uint32(gx) <= uint32(gy) {
		goto aV
	}
	gz = gy
aW:
	cQ = l | gz
	cR = 0
	ke = m.G0
	w = ke - 16
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(cR)
	kf = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(kf+172)))
	if gA != 0 {
		goto aX
	}
	gD = cR
aY:
	cT = cQ & -1048576
	kg = *(*int32)(unsafe.Add(a, uint32(cT)))
	if kg == 0 {
		goto aZ
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cQ&-8-8)))
	gE = kh & -4
a0:
	ki = *(*int32)(unsafe.Add(a, uint32(gE)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+12))
	if kj != 1 {
		goto a1
	}
	gG = gD
a2:
	if gG == 0 {
		goto L
	}
	cU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cU == 0 {
		goto L
	}
	ko = 8
	kp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cU)+8))))
	kq = kp - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cU)+8)), uint32(kq))
L:
	m.G0 = w + 16
e:
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if v != 0 {
		e = c
		f = bc
		goto a
	}
	mh = int64(*(*uint32)(unsafe.Add(a, uint32(bc)+4)))
	i = Z + t&2047<<6
	kr = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = kr
	mi = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(i)+16))
	mk = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = mk
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = mj
	ks = *(*int32)(unsafe.Add(a, uint32(i)+24))
	kt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = kt
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ks
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(t) | mh<<32
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bc
	e = c
	f = bc
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
b:
	e3 = 0
	bN = e3
	bO = l1
	bP = e3
	e4 = l2
	bQ = aF
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if bN&1 == 0 {
		goto a4
	}
	bR = bP
	a6 = (bP&65535 | e5<<16 ^ base.I32_rotl(bQ, int32(5))) * -1640531527
a5:
	bS = 1
	e6 = e4 - bS
	if e6 != 0 {
		bN = bN ^ bS
		bO = bO + bS
		bP = bR
		e4 = e6
		bQ = a6
		goto a3
	}
	if l2&1 == 0 {
		h = aF
		t = a6
		goto G
	}
	e7 = 5
	e8 = -1640531527
	h = aF
	t = base.I32_rotl((bR&65535^base.I32_rotl(a6, e7))*e8, e7) * e8
	goto G
t:
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if e1 == 0 {
		goto b
	}
	e = c
	f = e1
	goto a
az:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((eX-49)&255) {
		goto b
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32((eY-48)&255) {
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 9 < uint32((eZ-48)&255) {
		goto b
	}
	e0 = eX*100 + eY*10 + eZ - 5328
	if 255 < uint32(e0) {
		goto b
	}
	bM = bL + e0<<2 + 17408
	goto t
ay:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if eT < 0 {
		goto b
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+uint32(_consts[20]))))
	if eU == 255 {
		goto b
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if eV < 0 {
		goto b
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[20]))))
	if eW == 255 {
		goto b
	}
	bM = bL + eU<<8 + eW<<2
	goto t
ax:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bM = bL + ju<<2 + 16384
	goto t
aA:
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jv + e2
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, e2)
	a = m.M
	b = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jw - 1
	e = c
	f = aF
	goto a
a4:
	bR = e5
	a6 = bQ
	goto a5
q:
	bB = base.I64_extend_i32_u(t) | base.I64_extend_i32_u(l2)<<32
	z = Y + t&2047<<6
	md = *(*int64)(unsafe.Add(a, uint32(z)))
	if bB != md {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if bV&1024 == 0 {
		goto a6
	}
	jB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bV&64 != 0 {
		goto a7
	}
	fj = jB
a8:
	bY = 0
	if l2 == bY {
		b2 = bY
		goto N
	}
	bZ = fj
	b0 = l1
	fk = l2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if fl == fm {
		goto ba
	}
	b2 = fl - fm
N:
	if b2 == 0 {
		e = c
		f = A
		goto a
	}
M:
	me = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if me != bB {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(z)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b3&1024 != 0 {
		goto bb
	}
	if h != 0 {
		e = c
		f = B
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b3&64 != 0 {
		goto bc
	}
	ft = jD
bd:
	b9 = ft
	ca = l1
	fu = l2
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if jE != jF {
		goto u
	}
	fv = 1
	fw = fu - fv
	if fw != 0 {
		b9 = b9 + 2
		ca = ca + fv
		fu = fw
		goto be
	}
	e = c
	f = B
	goto a
aB:
	a7 = -1
	goto aC
aD:
	bU = -131072
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bU + K
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = y
	J = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))) = y
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = J
	fb = bU + 128
	if fb != 0 {
		bU = fb
		goto bf
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aG)+1888))
	*(*int32)(unsafe.Add(a, uint32(aG)+1888)) = K
	if fc == 0 {
		Y = K
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, fc)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+1888))
	if fd != 0 {
		Y = fd
		goto q
	}
	Z = 0
	v = bT
	goto g
a6:
	if h != 0 {
		e = c
		f = A
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bV&64 != 0 {
		goto bg
	}
	ff = jy
bh:
	bW = ff
	bX = l1
	fg = l2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if jz != jA {
		goto M
	}
	fh = 1
	fi = fg - fh
	if fi != 0 {
		bW = bW + 2
		bX = bX + fh
		fg = fi
		goto bi
	}
	e = c
	f = A
	goto a
bg:
	ff = A + 8
	goto bh
a7:
	fj = A + 8
	goto a8
ba:
	b1 = 1
	fn = fk - b1
	if fn != 0 {
		bZ = bZ + b1
		b0 = b0 + b1
		fk = fn
		goto a9
	}
	b2 = bY
	goto N
u:
	mf = *(*int64)(unsafe.Add(a, uint32(z)+32))
	if mf != bB {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if cb&1024 != 0 {
		goto bj
	}
	if h != 0 {
		e = c
		f = C
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cb&64 != 0 {
		goto bk
	}
	fC = jH
bl:
	ch = fC
	ci = l1
	fD = l2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if jI != jJ {
		goto v
	}
	fE = 1
	fF = fD - fE
	if fF != 0 {
		ch = ch + 2
		ci = ci + fE
		fD = fF
		goto bm
	}
	e = c
	f = C
	goto a
bb:
	jC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b3&64 != 0 {
		goto bn
	}
	fo = jC
bo:
	b4 = 0
	if l2 == b4 {
		b8 = b4
		goto O
	}
	b5 = fo
	b6 = l1
	fp = l2
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if fq == fr {
		goto bq
	}
	b8 = fq - fr
O:
	if b8 != 0 {
		goto u
	}
	e = c
	f = B
	goto a
bn:
	fo = B + 8
	goto bo
bq:
	b7 = 1
	fs = fp - b7
	if fs != 0 {
		b5 = b5 + b7
		b6 = b6 + b7
		fp = fs
		goto bp
	}
	b8 = b4
	goto O
bc:
	ft = B + 8
	goto bd
v:
	cj = 0
	mg = *(*int64)(unsafe.Add(a, uint32(z)+48))
	if mg != bB {
		Z = Y
		v = cj
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(z)+56))
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if ck&1024 != 0 {
		goto br
	}
	if h != 0 {
		e = c
		f = D
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ck&64 != 0 {
		goto bs
	}
	fL = jL
bt:
	cq = fL
	cr = l1
	fM = l2
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if jM != jN {
		Z = Y
		v = cj
		goto g
	}
	fN = 1
	fO = fM - fN
	if fO != 0 {
		cq = cq + 2
		cr = cr + fN
		fM = fO
		goto bu
	}
	e = c
	f = D
	goto a
bj:
	jG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cb&64 != 0 {
		goto bv
	}
	fx = jG
bw:
	cc = 0
	if l2 == cc {
		cg = cc
		goto P
	}
	cd = fx
	ce = l1
	fy = l2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if fz == fA {
		goto by
	}
	cg = fz - fA
P:
	if cg != 0 {
		goto v
	}
	e = c
	f = C
	goto a
bv:
	fx = C + 8
	goto bw
by:
	cf = 1
	fB = fy - cf
	if fB != 0 {
		cd = cd + cf
		ce = ce + cf
		fy = fB
		goto bx
	}
	cg = cc
	goto P
bk:
	fC = C + 8
	goto bl
br:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ck&64 != 0 {
		goto bz
	}
	fG = jK
bA:
	cl = 0
	if l2 == cl {
		cp = cl
		goto Q
	}
	cm = fG
	cn = l1
	fH = l2
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if fI == fJ {
		goto bC
	}
	cp = fI - fJ
Q:
	if cp != 0 {
		Z = Y
		v = cj
		goto g
	}
	e = c
	f = D
	goto a
bz:
	fG = D + 8
	goto bA
bC:
	co = 1
	fK = fH - co
	if fK != 0 {
		cm = cm + co
		cn = cn + co
		fH = fK
		goto bB
	}
	cp = cl
	goto Q
bs:
	fL = D + 8
	goto bt
h:
	n = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[37])))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gI
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if uint32(a8) <= 1 {
		goto bD
	}
	j = bd
bE:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aL == 0 {
		goto bF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if dg == 0 {
		goto bG
	}
	jo = *(*int64)(unsafe.Add(a, uint32(aL)))
	hc = base.I32_wrap_i64(jo) & 255
	hd = int32(uint32(j) >> (uint(hc) % 32))
	he = 2
	bg = dg + hd<<(uint(he)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg
	hf = 32 - hc
	hg = bg + int32(1)<<(uint(hf)%32)<<(uint(he)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hg
	dh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dh == 0 {
		goto bH
	}
	if dh&-2 != j {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(hg)))
	kF = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if kF != l2 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if di&1024 == 0 {
		goto bI
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if di&64 != 0 {
		goto bJ
	}
	hl = kJ
bK:
	dl = 0
	if l2 == dl {
		dp = dl
		goto R
	}
	dm = hl
	dn = l1
	hm = l2
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if hn == ho {
		goto bM
	}
	dp = hn - ho
R:
	if dp != 0 {
		goto j
	}
S:
	ms = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bD = ms
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	hE = base.I32_wrap_i64(bD)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hE
	hF = base.I32_wrap_i64(int64(uint64(bD) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hF
	if hE == 0 {
		goto U
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1 < uint32(kQ) {
		goto f
	}
U:
	dA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dA == 0 {
		goto f
	}
	jp = *(*int64)(unsafe.Add(a, uint32(n)))
	hG = base.I32_wrap_i64(jp) & 255
	hH = int32(uint32(j) >> (uint(hG) % 32))
	hI = 2
	bi = dA + hH<<(uint(hI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	hJ = 32 - hG
	hK = bi + int32(1)<<(uint(hJ)%32)<<(uint(hI)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hK
	dB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dB == 0 {
		goto bN
	}
	if dB&-2 != j {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(hK)))
	kR = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if kR != l2 {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dC&1024 == 0 {
		goto bO
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if dC&64 != 0 {
		goto bP
	}
	hP = kV
bQ:
	dF = 0
	if l2 == dF {
		dJ = dF
		goto V
	}
	dG = hP
	dH = l1
	hQ = l2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hR == hS {
		goto bS
	}
	dJ = hR - hS
V:
	if dJ != 0 {
		goto k
	}
W:
	my = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bE = my
X:
	bk = base.I32_wrap_i64(bE)
	if bk == 0 {
		goto f
	}
	dU = base.I32_wrap_i64(int64(uint64(bE) >> 32))
	k2 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if uint32(k2) < 2 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h8 = 0
	dV = bl & -1048576
	k3 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if k3 != 0 {
		dW = h8
		goto Y
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dV)+32))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	if k5 != 4 {
		dW = h8
		goto Y
	}
	m.StepsLeft = b - 1
	Fn3567(m, bl)
	a = m.M
	b = m.StepsLeft
	k6 = 0
	k7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV+int32(uint32(bl)>>6)&16380-192)))))
	dW = base.B2i32(int32(uint32(k7)>>(uint(int32(uint32(bl)>>3))%32))&1 == k6)
Y:
	if dW != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	h9 = dU
	bm = bk
bT:
	la = *(*int32)(unsafe.Add(a, uint32(h9)))
	if uint32(la) < 2 {
		goto Z
	}
	o = *(*int32)(unsafe.Add(a, uint32(bm)))
	if o == 0 {
		goto l
	}
	dY = o & -1048576
	lb = *(*int32)(unsafe.Add(a, uint32(dY)))
	if lb != 0 {
		goto l
	}
	lc = *(*int32)(unsafe.Add(a, uint32(dY)+32))
	ld = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lc)+8))))
	if ld != 0 {
		goto bU
	}
	ib = dY - -64
	ll = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ib+int32(uint32(o)>>6)&16380-256)))))
	ic = int32(uint32(o) >> 3)
	if int32(uint32(ll)>>(uint(ic)%32))&1 != 0 {
		goto l
	}
	id = 1
	ie = ic&131071 + id
	lm = 0
	ln = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ib+int32(uint32(ie)>>3)&32764-256)))))
	if int32(uint32(ln)>>(uint(ie)%32))&id == lm {
		goto l
	}
	ig = 7
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	ih = *(*int32)(unsafe.Add(a, uint32(lo<<2)+uint32(_consts[3])))
	if uint32(ig) <= uint32(ih) {
		goto bV
	}
	ii = ih
bW:
	dZ = o | ii
	d0 = 0
	lp = m.G0
	x = lp - 16
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(d0)
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(d0)
	lq = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(lq+172)))
	if ij != 0 {
		goto bX
	}
	im = d0
bY:
	d2 = dZ & -1048576
	lr = *(*int32)(unsafe.Add(a, uint32(d2)))
	if lr == 0 {
		goto bZ
	}
	ls = *(*int32)(unsafe.Add(a, uint32(dZ&-8-8)))
	in = ls & -4
b0:
	lt = *(*int32)(unsafe.Add(a, uint32(in)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+12))
	if lu != 1 {
		goto b1
	}
	ip = im
b2:
	if ip == 0 {
		goto aa
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if d3 == 0 {
		goto aa
	}
	lz = 8
	lA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d3)+8))))
	lB = lA - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d3)+8)), uint32(lB))
aa:
	m.G0 = x + 16
l:
	lC = *(*int32)(unsafe.Add(a, uint32(bm)))
	d = c
	s = lC
	bt = v
w:
	if s == 0 {
		goto b3
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if lO&128 != 0 {
		goto x
	}
	iM = -2
	iN = int32(uint32(s) >> 3)
	lP = *(*int32)(unsafe.Add(a, uint32(s&-4096)+16))
	ef = iN&511 + lP<<5
	iO = 1
	bu = int32(uint32(ef+iO) >> 15)
	iP = bu * -1640531527
	if uint32(iP) <= uint32(iO) {
		goto b4
	}
	a4 = iP & iM
b5:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bv = R + 1864
	eg = 0
	bw = *(*int32)(unsafe.Add(a, uint32(R)+1872))
	if bw == eg {
		eu = eg
		ev = eg
		goto y
	}
	jq = *(*int64)(unsafe.Add(a, uint32(bv)))
	iQ = base.I32_wrap_i64(jq) & 255
	eh = int32(uint32(a4) >> (uint(iQ) % 32))
	iR = 2
	ei = bw + eh<<(uint(iR)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ei
	iS = 32 - iQ
	iT = bw + int32(1)<<(uint(iS)%32)<<(uint(iR)%32) + eh<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iT
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej == 0 {
		goto b6
	}
	if ej&-2 != a4 {
		goto ab
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(iT)))
	if lQ != bu {
		goto ab
	}
	mE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bH = mE
ac:
	es = base.I32_wrap_i64(int64(uint64(bH) >> 32))
	et = base.I32_wrap_i64(bH)
	if et == 0 {
		goto b7
	}
	lV = *(*int32)(unsafe.Add(a, uint32(es)))
	if uint32(lV) < 2 {
		eu = et
		ev = es
		goto y
	}
	lW = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ex = lW
ad:
	if ex != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	e = d
	f = 0
	goto a
aE:
	bd = a8 & -2
	goto h
aF:
	ba = fQ
	goto aG
aH:
	fV = int32(1) << (uint(fU) % 32)
	goto aI
aJ:
	if h != 0 {
		aK = aI
		ac = bb
		goto i
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cu&64 != 0 {
		goto b9
	}
	fW = jR
ca:
	cv = l1
	cw = fW
	fX = l2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if jS != jT {
		goto r
	}
	fY = 1
	fZ = fX - fY
	if fZ != 0 {
		cv = cv + fY
		cw = cw + 2
		fX = fZ
		goto cb
	}
	aK = aI
	ac = bb
	goto i
b9:
	fW = aa + 8
	goto ca
aK:
	f0 = aa + 8
	goto aL
aN:
	cA = 1
	f4 = f1 - cA
	if f4 != 0 {
		cy = cy + cA
		cz = cz + cA
		f1 = f4
		goto aM
	}
	cB = cx
	goto I
aP:
	if h != 0 {
		cN = cC
		cO = aJ
		goto K
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cE&64 != 0 {
		goto cc
	}
	gd = jW
cd:
	cF = l1
	ge = l2
	cG = gd
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if jX != jY {
		goto s
	}
	gf = 1
	gg = ge - gf
	if gg != 0 {
		cF = cF + gf
		ge = gg
		cG = cG + 2
		goto ce
	}
	aK = cD
	ac = aJ
	goto i
cc:
	gd = ab + 8
	goto cd
aQ:
	gh = ab + 8
	goto aR
aT:
	cK = 1
	gl = gi - cK
	if gl != 0 {
		cI = cI + cK
		cJ = cJ + cK
		gi = gl
		goto aS
	}
	cL = cH
	goto J
aU:
	j4 = 0
	gs = l & -1048576
	j5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gs|int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(j5)>>(uint(int32(uint32(l)>>3))%32))&1 == j4 {
		goto cf
	}
cg:
	goto e
cf:
	j6 = *(*int32)(unsafe.Add(a, uint32(gs)+32))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, j7, l, j9)
	a = m.M
	b = m.StepsLeft
	goto cg
aV:
	gz = gx
	goto aW
aX:
	cS = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cS
	if cS != 0 {
		goto ch
	}
ci:
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(gC)
	gD = gC
	goto aY
ch:
	gB = 0
	m.StepsLeft = b - 1
	Fn1154(m, cS, 8495374, gB, w+8, 31, gB)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	gH = 0
	m.StepsLeft = b - 1
	Fn10874(m, gH, gH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	gE = cT + 32
	goto a0
a1:
	gF = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(gF)+3444))
	if kk == 0 {
		goto cj
	}
	kl = *(*int32)(unsafe.Add(a, uint32(gF)+3440))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	m.StepsLeft = b - 1
	Fn3524(m, km, cQ)
	a = m.M
	b = m.StepsLeft
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	gG = kn
	goto a2
bD:
	j = -2
	goto bE
x:
	if bt != 0 {
		e = d
		f = s
		goto a
	}
	mP = int64(*(*uint32)(unsafe.Add(a, uint32(s)+4)))
	k = Z + t&2047<<6
	ma = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = ma
	mQ = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(k)+16))
	mS = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = mS
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = mR
	mb = *(*int32)(unsafe.Add(a, uint32(k)+24))
	mc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = mc
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = mb
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(t) | mP<<32
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	e = d
	f = s
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ev
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eu
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bu
	ew = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	H = Fn1061(m, ew)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto ae
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(H-4))))
	i4 = 0
	if base.B2i32(lX&3 == i4)|base.B2i32(ew == i4) != 0 {
		goto ae
	}
	base.MemoryFill(m, H, int32(0), ew)
ae:
	if H != 0 {
		goto ck
	}
cl:
	ex = 0
	goto ad
cm:
	i3 = 0
	lT = m.G0
	bx = lT - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = i3
	*(*int32)(unsafe.Add(a, uint32(bx))) = i3
	m.StepsLeft = b - 1
	lU = Fn10873(m, 8584077, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = lU
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lD = *(*int32)(unsafe.Add(a, uint32(is)+944))
	if lD == ir {
		goto cm
	}
	lE = *(*int32)(unsafe.Add(a, uint32(is)+940))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = lF
	m.StepsLeft = b - 1
	p = Fn5983(m, l0, l1, l2, t)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto cn
	}
	q = 0
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(P-11) < 4294967286 {
		u = q
		goto c
	}
	lG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	it = *(*int32)(unsafe.Add(a, uint32(p)))
	if it&64 != 0 {
		goto co
	}
	r = lG
cp:
	if it&1024 != 0 {
		goto cq
	}
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	iB = lK - 48
	if 9 < uint32(iB&65535) {
		u = q
		goto c
	}
	bp = iB & 255
	if bp == 0 {
		goto cr
	}
	if uint32(P) < 2 {
		Q = bp
		goto d
	}
	iC = r + P<<1
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if 9 < uint32((iD-48)&65535) {
		goto cs
	}
	bq = bp
	aw = r + 4
	iE = iD
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = iE & 15
	ec = eb + bq*10
	if uint32(iC) <= uint32(aw) {
		br = ec
		ed = aw
		bs = bq
		ee = eb
		goto af
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if uint32((iF-48)&65535) <= 9 {
		bq = ec
		aw = aw + 2
		iE = iF
		goto ct
	}
	br = ec
	ed = aw
	bs = bq
	ee = eb
af:
	if ed != iC {
		u = q
		goto c
	}
	if uint32(bs) < 429496729 {
		Q = br
		goto d
	}
	if base.B2i32(bs == 429496729)&base.B2i32(uint32(ee) < 5) == 0 {
		u = q
		goto c
	}
	Q = br
d:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q
	u = 1
c:
	if u == 0 {
		goto z
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(p)))
	iI = iH | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(iI))
	if iH&2048|base.B2i32(65535 < uint32(iG)) != 0 {
		goto z
	}
	lL = iG<<16 | iI | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(lL))
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d4
	if d4 != 0 {
		goto cu
	}
	iJ = 0
cv:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = iJ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if p != 0 {
		goto cw
	}
cx:
	d = c
	s = 0
	bt = v
	goto w
ag:
	if dX == 0 {
		goto Z
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h9 = k9
	bm = dX
	goto bT
bF:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cV != 0 {
		goto cy
	}
	hb = gI
	df = 0
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hb
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
	dX = df
	goto ag
cy:
	jn = *(*int64)(unsafe.Add(a, uint32(n)))
	gJ = base.I32_wrap_i64(jn) & 255
	gK = int32(uint32(j) >> (uint(gJ) % 32))
	gL = 2
	be = cV + gK<<(uint(gL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	gM = 32 - gJ
	gN = be + int32(1)<<(uint(gM)%32)<<(uint(gL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gN
	cW = *(*int32)(unsafe.Add(a, uint32(be)))
	if cW == 0 {
		goto cA
	}
	if cW&-2 != j {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(gN)))
	ku = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ku != l2 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cX&1024 == 0 {
		goto cB
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if cX&64 != 0 {
		goto cC
	}
	gS = ky
cD:
	c0 = 0
	if l2 == c0 {
		c4 = c0
		goto ah
	}
	c1 = gS
	c2 = l1
	gT = l2
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if gU == gV {
		goto cF
	}
	c4 = gU - gV
ah:
	if c4 != 0 {
		goto m
	}
ai:
	mm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bC = mm
aj:
	hb = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	df = base.I32_wrap_i64(bC)
	goto cz
cA:
	ml = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bC = ml
	goto aj
m:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c5)
	gX = -1
	mn = *(*int64)(unsafe.Add(a, uint32(c)))
	aM = c5
	aN = be
	ae = cW
	af = cV
	aO = c5
	aP = gK
	az = jn
	aA = mn
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		c6 = c
		E = af
		S = az
		T = aA
		ag = 1
		goto ak
	}
	if ae == 1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ae | 1
	mp = *(*int64)(unsafe.Add(a, uint32(n)))
	kz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c6 = c + 8
	E = kz
	S = mp
	T = aA
	ag = 0
ak:
	gY = 1
	aQ = aO + gY
	aR = (aQ + aP) & int32(int64(gX<<(uint(gM)%32))^int64(gX))
	L = E + aR<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	if E != 0 {
		goto cH
	}
	gZ = 0
cI:
	g0 = L + gZ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g0
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if ah == 0 {
		bf = c6
		goto A
	}
	if ah&-2 != j {
		aM = ag
		aN = L
		ae = ah
		af = E
		aO = aQ
		aP = aR
		az = S
		aA = T
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g0)))
	kA = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if kA != l2 {
		aM = ag
		aN = L
		ae = ah
		af = E
		aO = aQ
		aP = aR
		az = S
		aA = T
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if c7&1024 == 0 {
		goto cJ
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if c7&64 != 0 {
		goto cK
	}
	g6 = kE
cL:
	da = 0
	if l2 == da {
		de = da
		goto al
	}
	db = g6
	dc = l1
	g7 = l2
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if g8 == g9 {
		goto cN
	}
	de = g8 - g9
al:
	if de != 0 {
		aM = ag
		aN = L
		ae = ah
		af = E
		aO = aQ
		aP = aR
		az = S
		aA = T
		goto n
	}
	bf = c + 8
A:
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	mq = *(*int64)(unsafe.Add(a, uint32(bf)))
	bC = mq
	goto aj
cB:
	if h != 0 {
		goto ai
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if cX&64 != 0 {
		goto cO
	}
	gO = kv
cP:
	cY = l1
	gP = l2
	cZ = gO
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if kw != kx {
		goto m
	}
	gQ = 1
	gR = gP - gQ
	if gR != 0 {
		cY = cY + gQ
		gP = gR
		cZ = cZ + 2
		goto cQ
	}
	goto ai
cO:
	gO = ad + 8
	goto cP
cC:
	gS = ad + 8
	goto cD
cF:
	c3 = 1
	gW = gT - c3
	if gW != 0 {
		c1 = c1 + c3
		c2 = c2 + c3
		gT = gW
		goto cE
	}
	c4 = c0
	goto ah
cG:
	mo = *(*int64)(unsafe.Add(a, uint32(c)+8))
	c6 = c
	E = af
	S = az
	T = mo
	ag = 1
	goto ak
cH:
	gZ = gY << (uint(32-base.I32_wrap_i64(S)&255) % 32)
	goto cI
cJ:
	g1 = c + 8
	if h != 0 {
		bf = g1
		goto A
	}
	kB = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if c7&64 != 0 {
		goto cR
	}
	g2 = kB
cS:
	c8 = l1
	c9 = g2
	g3 = l2
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if kC != kD {
		aM = ag
		aN = L
		ae = ah
		af = E
		aO = aQ
		aP = aR
		az = S
		aA = T
		goto n
	}
	g4 = 1
	g5 = g3 - g4
	if g5 != 0 {
		c8 = c8 + g4
		c9 = c9 + 2
		g3 = g5
		goto cT
	}
	bf = g1
	goto A
cR:
	g2 = ai + 8
	goto cS
cK:
	g6 = ai + 8
	goto cL
cN:
	dd = 1
	ha = g7 - dd
	if ha != 0 {
		db = db + dd
		dc = dc + dd
		g7 = ha
		goto cM
	}
	de = da
	goto al
f:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dX = k8
	goto ag
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	goto U
bH:
	mr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bD = mr
	goto T
j:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dq)
	hq = -1
	mt = *(*int64)(unsafe.Add(a, uint32(c)))
	aS = dq
	aT = bg
	ak = dh
	al = dg
	aU = dq
	aV = hd
	aB = jo
	aC = mt
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS != 0 {
		dr = c
		F = al
		U = aB
		V = aC
		am = 1
		goto am
	}
	if ak == 1 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ak | 1
	mv = *(*int64)(unsafe.Add(a, uint32(aL)))
	kK = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dr = c + 8
	F = kK
	U = mv
	V = aC
	am = 0
am:
	hr = 1
	aW = aU + hr
	aX = (aW + aV) & int32(int64(hq<<(uint(hf)%32))^int64(hq))
	N = F + aX<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	if F != 0 {
		goto cV
	}
	hs = 0
cW:
	ht = N + hs<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ht
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an == 0 {
		bh = dr
		goto B
	}
	if an&-2 != j {
		aS = am
		aT = N
		ak = an
		al = F
		aU = aW
		aV = aX
		aB = U
		aC = V
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(ht)))
	kL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if kL != l2 {
		aS = am
		aT = N
		ak = an
		al = F
		aU = aW
		aV = aX
		aB = U
		aC = V
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ds&1024 == 0 {
		goto cX
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if ds&64 != 0 {
		goto cY
	}
	hz = kP
cZ:
	dv = 0
	if l2 == dv {
		dz = dv
		goto an
	}
	dw = hz
	dx = l1
	hA = l2
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if hB == hC {
		goto c1
	}
	dz = hB - hC
an:
	if dz != 0 {
		aS = am
		aT = N
		ak = an
		al = F
		aU = aW
		aV = aX
		aB = U
		aC = V
		goto o
	}
	bh = c + 8
B:
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	mw = *(*int64)(unsafe.Add(a, uint32(bh)))
	bD = mw
	goto T
bI:
	if h != 0 {
		goto S
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if di&64 != 0 {
		goto c2
	}
	hh = kG
c3:
	dj = l1
	hi = l2
	dk = hh
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if kH != kI {
		goto j
	}
	hj = 1
	hk = hi - hj
	if hk != 0 {
		dj = dj + hj
		hi = hk
		dk = dk + 2
		goto c4
	}
	goto S
c2:
	hh = aj + 8
	goto c3
bJ:
	hl = aj + 8
	goto bK
bM:
	do = 1
	hp = hm - do
	if hp != 0 {
		dm = dm + do
		dn = dn + do
		hm = hp
		goto bL
	}
	dp = dl
	goto R
cU:
	mu = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dr = c
	F = al
	U = aB
	V = mu
	am = 1
	goto am
cV:
	hs = hr << (uint(32-base.I32_wrap_i64(U)&255) % 32)
	goto cW
cX:
	hu = c + 8
	if h != 0 {
		bh = hu
		goto B
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if ds&64 != 0 {
		goto c5
	}
	hv = kM
c6:
	dt = l1
	du = hv
	hw = l2
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if kN != kO {
		aS = am
		aT = N
		ak = an
		al = F
		aU = aW
		aV = aX
		aB = U
		aC = V
		goto o
	}
	hx = 1
	hy = hw - hx
	if hy != 0 {
		dt = dt + hx
		du = du + 2
		hw = hy
		goto c7
	}
	bh = hu
	goto B
c5:
	hv = ao + 8
	goto c6
cY:
	hz = ao + 8
	goto cZ
c1:
	dy = 1
	hD = hA - dy
	if hD != 0 {
		dw = dw + dy
		dx = dx + dy
		hA = hD
		goto c0
	}
	dz = dv
	goto an
bN:
	mx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bE = mx
	goto X
k:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dK)
	hU = -1
	mz = *(*int64)(unsafe.Add(a, uint32(c)))
	aY = dK
	aZ = bi
	aq = dB
	ar = dA
	a0 = dK
	a1 = hH
	aD = jp
	aE = mz
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != 0 {
		dL = c
		G = ar
		W = aD
		X = aE
		as = 1
		goto ao
	}
	if aq == 1 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aq | 1
	mB = *(*int64)(unsafe.Add(a, uint32(n)))
	kW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dL = c + 8
	G = kW
	W = mB
	X = aE
	as = 0
ao:
	hV = 1
	a2 = a0 + hV
	a3 = (a2 + a1) & int32(int64(hU<<(uint(hJ)%32))^int64(hU))
	O = G + a3<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	if G != 0 {
		goto c9
	}
	hW = 0
da:
	hX = O + hW<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hX
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at == 0 {
		bj = dL
		goto C
	}
	if at&-2 != j {
		aY = as
		aZ = O
		aq = at
		ar = G
		a0 = a2
		a1 = a3
		aD = W
		aE = X
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(hX)))
	kX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if kX != l2 {
		aY = as
		aZ = O
		aq = at
		ar = G
		a0 = a2
		a1 = a3
		aD = W
		aE = X
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if dM&1024 == 0 {
		goto db
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if dM&64 != 0 {
		goto dc
	}
	h3 = k1
dd:
	dP = 0
	if l2 == dP {
		dT = dP
		goto ap
	}
	dQ = h3
	dR = l1
	h4 = l2
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if h5 == h6 {
		goto df
	}
	dT = h5 - h6
ap:
	if dT != 0 {
		aY = as
		aZ = O
		aq = at
		ar = G
		a0 = a2
		a1 = a3
		aD = W
		aE = X
		goto p
	}
	bj = c + 8
C:
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	mC = *(*int64)(unsafe.Add(a, uint32(bj)))
	bE = mC
	goto X
bO:
	if h != 0 {
		goto W
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if dC&64 != 0 {
		goto dg
	}
	hL = kS
dh:
	dD = l1
	hM = l2
	dE = hL
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if kT != kU {
		goto k
	}
	hN = 1
	hO = hM - hN
	if hO != 0 {
		dD = dD + hN
		hM = hO
		dE = dE + 2
		goto di
	}
	goto W
dg:
	hL = ap + 8
	goto dh
bP:
	hP = ap + 8
	goto bQ
bS:
	dI = 1
	hT = hQ - dI
	if hT != 0 {
		dG = dG + dI
		dH = dH + dI
		hQ = hT
		goto bR
	}
	dJ = dF
	goto V
c8:
	mA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dL = c
	G = ar
	W = aD
	X = mA
	as = 1
	goto ao
c9:
	hW = hV << (uint(32-base.I32_wrap_i64(W)&255) % 32)
	goto da
db:
	hY = c + 8
	if h != 0 {
		bj = hY
		goto C
	}
	kY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if dM&64 != 0 {
		goto dj
	}
	hZ = kY
dk:
	dN = l1
	dO = hZ
	h0 = l2
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if kZ != k0 {
		aY = as
		aZ = O
		aq = at
		ar = G
		a0 = a2
		a1 = a3
		aD = W
		aE = X
		goto p
	}
	h1 = 1
	h2 = h0 - h1
	if h2 != 0 {
		dN = dN + h1
		dO = dO + 2
		h0 = h2
		goto dl
	}
	bj = hY
	goto C
dj:
	hZ = au + 8
	goto dk
dc:
	h3 = au + 8
	goto dd
df:
	dS = 1
	h7 = h4 - dS
	if h7 != 0 {
		dQ = dQ + dS
		dR = dR + dS
		h4 = h7
		goto de
	}
	dT = dP
	goto ap
bU:
	le = 0
	ia = o & -1048576
	lf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ia|int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(lf)>>(uint(int32(uint32(o)>>3))%32))&1 == le {
		goto dm
	}
dn:
	lk = *(*int32)(unsafe.Add(a, uint32(bm)))
	d = c
	s = lk
	bt = v
	goto w
dm:
	lg = *(*int32)(unsafe.Add(a, uint32(ia)+32))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	lj = *(*int32)(unsafe.Add(a, uint32(li<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, lh, o, lj)
	a = m.M
	b = m.StepsLeft
	goto dn
bV:
	ii = ig
	goto bW
bX:
	d1 = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d1
	if d1 != 0 {
		goto do
	}
dp:
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(il)
	im = il
	goto bY
do:
	ik = 0
	m.StepsLeft = b - 1
	Fn1154(m, d1, 8495374, ik, x+8, 31, ik)
	a = m.M
	b = m.StepsLeft
	goto dp
dq:
	iq = 0
	m.StepsLeft = b - 1
	Fn10874(m, iq, iq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	in = d2 + 32
	goto b0
b1:
	io = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(io)+3444))
	if lv == 0 {
		goto dq
	}
	lw = *(*int32)(unsafe.Add(a, uint32(io)+3440))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.StepsLeft = b - 1
	Fn3524(m, lx, dZ)
	a = m.M
	b = m.StepsLeft
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	ip = ly
	goto b2
cn:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto z
co:
	r = p + 8
	goto cp
cr:
	if P != 1 {
		u = q
		goto c
	}
	Q = 0
	goto d
dr:
	if P == 1 {
		Q = 0
		goto d
	}
	u = q
	goto c
cq:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	iu = lH - 48
	iv = iu & 255
	if 9 < uint32(iv) {
		u = q
		goto c
	}
	if iv == 0 {
		goto dr
	}
	d5 = iu & 255
	if uint32(P) < 2 {
		Q = d5
		goto d
	}
	iw = r + P
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ix = lI - 48
	if 9 < uint32(ix&255) {
		goto ds
	}
	bn = d5
	av = r + 2
	iy = ix
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = iy & 255
	d7 = d6 + bn*10
	if uint32(iw) <= uint32(av) {
		d8 = d7
		d9 = av
		bo = bn
		ea = d6
		goto aq
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	iz = lJ - 48
	if uint32(iz&255) <= 9 {
		bn = d7
		av = av + 1
		iy = iz
		goto dt
	}
	d8 = d7
	d9 = av
	bo = bn
	ea = d6
aq:
	if d9 != iw {
		u = q
		goto c
	}
	iA = 429496729
	if base.B2i32(bo == iA)&base.B2i32(uint32(ea) < 5)|base.B2i32(uint32(bo) < uint32(iA)) != 0 {
		Q = d8
		goto d
	}
	u = q
	goto c
ds:
	d8 = d5
	d9 = r + 1
	bo = 0
	ea = q
	goto aq
cs:
	br = bp
	ed = r + 2
	bs = 0
	ee = q
	goto af
cu:
	lM = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	iJ = lM
	goto cv
cw:
	iK = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if iK != 0 {
		goto du
	}
	iL = n
dv:
	m.StepsLeft = b - 1
	lN = Fn6719(m, iL, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	if lN != 0 {
		d = c
		s = p
		bt = v
		goto w
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cx
du:
	iL = iK
	goto dv
b3:
	e = d
	f = 0
	goto a
b4:
	a4 = iM
	goto b5
b6:
	mD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bH = mD
	goto ac
ab:
	iU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(iU)
	iV = -1
	mF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iW = ei
	ek = ej
	el = bw
	iX = eh
	em = 1
	iY = iU
	eP = jq
	eQ = mF
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = d + 8
	if iY != 0 {
		ax = el
		en = iZ
		bF = eP
		bG = eQ
		eo = 1
		goto ar
	}
	if ek == 1 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = ek | 1
	mH = *(*int64)(unsafe.Add(a, uint32(R)+1864))
	lR = *(*int32)(unsafe.Add(a, uint32(R)+1872))
	ax = lR
	en = d + 16
	bF = mH
	bG = eQ
	eo = 0
ar:
	ep = (iX + em) & int32(int64(iV<<(uint(iS)%32))^int64(iV))
	eq = ax + ep<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eq
	if ax != 0 {
		goto dy
	}
	i0 = 0
dz:
	i1 = ax + i0<<2 + ep<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i1
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if er != 0 {
		goto dA
	}
	i2 = en
dB:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bG
	mI = *(*int64)(unsafe.Add(a, uint32(i2)))
	bH = mI
	goto ac
dx:
	mG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ax = el
	en = iZ
	bF = eP
	bG = mG
	eo = 1
	goto ar
dy:
	i0 = int32(1) << (uint(32-base.I32_wrap_i64(bF)&255) % 32)
	goto dz
as:
	iW = eq
	ek = er
	el = ax
	iX = ep
	em = em + 1
	iY = eo
	eP = bF
	eQ = bG
	goto dw
dA:
	if er&-2 != a4 {
		goto as
	}
	lS = *(*int32)(unsafe.Add(a, uint32(i1)))
	if lS != bu {
		goto as
	}
	i2 = d + 16
	goto dB
b7:
	eu = 0
	ev = es
	goto y
ck:
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	m.StepsLeft = b - 1
	lY = Fn2607(m, bv, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if lY == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, H)
		a = m.M
		b = m.StepsLeft
		goto cl
	}
	base.MemoryFill(m, H, int32(0), int32(4096))
	ex = H
	goto ad
D:
	if bA == 0 {
		goto x
	}
	jl = bA + int32(uint32(ef)>>5)&1023<<2
	l9 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = int32(int64(l9) | int64(int32(1)<<(uint(iN)%32)))
	goto x
E:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eN
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	eO = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	I = Fn1061(m, eO)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto at
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(I-4))))
	jk = 0
	if base.B2i32(l7&3 == jk)|base.B2i32(eO == jk) != 0 {
		goto at
	}
	base.MemoryFill(m, I, int32(0), eO)
at:
	if I != 0 {
		goto dC
	}
dD:
	bA = 0
	goto D
F:
	eK = base.I32_wrap_i64(int64(uint64(bK) >> 32))
	eL = base.I32_wrap_i64(bK)
	if eL == 0 {
		goto dE
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if uint32(l5) < 2 {
		eM = eL
		eN = eK
		goto E
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bA = l6
	goto D
b8:
	i5 = -2
	by = int32(uint32(ef) >> 15)
	i6 = by * -1640531527
	if uint32(i6) <= 1 {
		goto dF
	}
	a5 = i6 & i5
dG:
	ey = 0
	bz = *(*int32)(unsafe.Add(a, uint32(R)+1872))
	if bz == ey {
		eM = ey
		eN = ey
		goto E
	}
	jr = *(*int64)(unsafe.Add(a, uint32(bv)))
	i7 = base.I32_wrap_i64(jr) & 255
	ez = int32(uint32(a5) >> (uint(i7) % 32))
	i8 = 2
	eA = bz + ez<<(uint(i8)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eA
	i9 = 32 - i7
	ja = bz + int32(1)<<(uint(i9)%32)<<(uint(i8)%32) + ez<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ja
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if eB == 0 {
		goto dH
	}
	if eB&-2 != a5 {
		goto au
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(ja)))
	if lZ != by {
		goto au
	}
	mK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bK = mK
	goto F
dF:
	a5 = i5
	goto dG
dH:
	mJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bK = mJ
	goto F
au:
	jb = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(jb)
	jc = -1
	mL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	jd = jb
	je = eA
	eC = eB
	eD = bz
	jf = ez
	eE = 1
	eR = jr
	eS = mL
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = d + 8
	if jd != 0 {
		ay = eD
		eF = jg
		bI = eR
		bJ = eS
		eG = 1
		goto av
	}
	if eC == 1 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = eC | 1
	mN = *(*int64)(unsafe.Add(a, uint32(R)+1864))
	l3 = *(*int32)(unsafe.Add(a, uint32(R)+1872))
	ay = l3
	eF = d + 16
	bI = mN
	bJ = eS
	eG = 0
av:
	eH = (jf + eE) & int32(int64(jc<<(uint(i9)%32))^int64(jc))
	eI = ay + eH<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eI
	if ay != 0 {
		goto dK
	}
	jh = 0
dL:
	ji = ay + jh<<2 + eH<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ji
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if eJ != 0 {
		goto dM
	}
	jj = eF
dN:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	mO = *(*int64)(unsafe.Add(a, uint32(jj)))
	bK = mO
	goto F
dJ:
	mM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ay = eD
	eF = jg
	bI = eR
	bJ = mM
	eG = 1
	goto av
dK:
	jh = int32(1) << (uint(32-base.I32_wrap_i64(bI)&255) % 32)
	goto dL
aw:
	jd = eG
	je = eI
	eC = eJ
	eD = ay
	jf = eH
	eE = eE + 1
	eR = bI
	eS = bJ
	goto dI
dM:
	if eJ&-2 != a5 {
		goto aw
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(ji)))
	if l4 != by {
		goto aw
	}
	jj = d + 16
	goto dN
dE:
	eM = 0
	eN = eK
	goto E
dC:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	m.StepsLeft = b - 1
	l8 = Fn2607(m, bv, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if l8 == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, I)
		a = m.M
		b = m.StepsLeft
		goto dD
	}
	base.MemoryFill(m, I, int32(0), int32(4096))
	bA = I
	goto D
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, fc, c, fd, p, fe, a3, ca, ff, fg, cb, U, h, fh, j, fi int32
	var cc, a4, aq, V, cd, ce, fj, cf, v, cg, a5, i, a6, a7, G, H int32
	var a8, I, g, n, o, a9, e, fk, w, ch, ar, fl, ba, fm, fn, bb int32
	var fo, ci, cj, fp, fq, bc, fr, ck, cl, fs, bd, ft, fu, fv, cm, cn int32
	var co, fw, q, as, at, fx, au, be, av, cp, fy, fz, cq, cr, cs, aw int32
	var fA, ct, cu, x, fB, W, X, k, bf, ax, cv, fC, fD, fE, cw, cx int32
	var bg, bh, cy, cz, ay, cA, bi, cB, bj, az, fF, aA, Y, cC, cD, bk int32
	var cE, y, fG, fH, cF, fI, d, bl, fJ, cG, cH, fK, cI, bm, fL, fM int32
	var cJ, fN, fO, fP, fQ, fR, J, fS, cK, fT, cL, fU, fV, fW, cM, fX int32
	var fY, fZ, f0, f1, bn, f2, f3, cN, cO, cP, cQ, cR, cS, bo, f4, f5 int32
	var f6, cT, f7, f8, z, Z, f9, A, aB, ga, cU, cV, bp, gb, cW, cX int32
	var gc, cY, cZ, bq, gd, c0, c1, br, aC, c2, c3, ge, gf, gg, c4, gh int32
	var gi, gj, c5, c6, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, B, aa, gy, C, aD, gz, c7, c8, bs, gA, c9, da, gB, db, dc int32
	var bt, gC, dd, de, bu, aE, df, dg, gD, gE, gF, gG, gH, dh, di, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, bv, dj, bw, gQ, gR, gS, dk, gT, gU int32
	var D, ab, gV, E, aF, gW, dl, dm, bx, gX, dn, do, gY, dp, dq, by int32
	var gZ, dr, ds, bz, aG, dt, du, g0, dv, g1, g2, g3, dw, dx, g4, g5 int32
	var dy, g6, g7, g8, g9, ha, hb, hc, ac, aH, hd, bA, he, dz, hf, hg int32
	var hh, dA, hi, dB, hj, bB, bC, hk, dC, hl, hm, hn, ho, bD, dD, dE int32
	var bE, hp, hq, dF, hr, hs, bF, bG, dG, dH, F, ht, aI, hu, ad, hv int32
	var dI, hw, hx, hy, aJ, bH, hz, dJ, hA, hB, aK, hC, hD, hE, hF, hG int32
	var bI, dK, dL, bJ, hH, hI, hJ, dM, hK, hL, dN, hM, dO, hN, hO, hP int32
	var dP, dQ, dR, hQ, hR, hS, hT, hU, hV, dS, hW, hX, hY, hZ, h0, bK int32
	var dT, dU, bL, h1, h2, dV, h3, dW, h4, h5, dX, h6, h7, aL, h8, h9 int32
	var ia, ib, ic, bM, dY, dZ, bN, id, ie, ig, d0, ih, ii, ij, ik, il int32
	var d1, im, r, in, io, bO, d2, d3, ip, iq, ir, ae, d4, d5, is, s int32
	var it, iu, bP, d6, d7, iv, iw, ix, K, d8, d9, ea, iy, eb, iz, iA int32
	var iB, ec, ed, ee, iC, iD, iE, iF, iG, iH, ef, aM, iI, iJ, L, aN int32
	var iK, iL, iM, iN, iO, iP, eg, iQ, iR, af, l, ag, eh, N, aO, bQ int32
	var aP, ei, ej, iS, iT, ek, iU, iV, iW, iX, iY, iZ, f, bR, el, i0 int32
	var t, i1, i2, bS, em, en, i3, i4, i5, aQ, eo, ep, eq, i6, u, i7 int32
	var i8, bT, er, es, i9, ja, jb, aR, et, eu, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, aS, jo, jp, aT, jq, jr, aU, js, jt, aV int32
	var ju, O, aW, jv, ev, jw, jx, ew, jy, ex, aX, ey, ez, eA, eB, jz int32
	var bU, bV, jA, eC, bW, jB, jC, eD, jD, ah, ai, eE, bX, eF, bY, aj int32
	var ak, eG, eH, eI, eJ, bZ, eK, eL, eM, b0, aY, b1, b2, eN, eO, eP int32
	var eQ, al, jE, eR, jF, b3, jG, jH, jI, jJ, jK, jL, jM, jN, aZ, jO int32
	var P, Q, R, eS, b4, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var j0, eT int32
	var eU, j1, j2, j3, b5, eV, j4, eW, j5, a0, j6, j7, eX, a1, eY, b6 int64
	var eZ, j8, j9, e0, e1, e2, b7, e3, am, an, e4, ao, S, e5, e6, e7 int64
	var e8, b8, e9, a2, fa, fb, ap, b9, ka, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl int64
	T = 0
	fc = m.G0
	c = fc - 320
	m.G0 = c
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(fd)+288))
	fe = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = a3 + 16
	ff = *(*int32)(unsafe.Add(a, uint32(ca)))
	if ff == T {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fg != 0 {
		goto u
	}
	cb = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 388, cb, 3)
	a = m.M
	b = m.StepsLeft
	eT = cb
Z:
	m.G0 = c + 320
	m.StepsLeft = b
	return eT
v:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = U
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = h
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fh
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 220
	j = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = j
	eU = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = eU
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = fi
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = c + 244
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = eU
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c + 200
	cc = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cc == U {
		b4 = 1
		goto w
	}
	a4 = 48
	aq = fe + a4
	V = c + 176
	cd = c + 196
	ce = c + 208
	fj = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cf = 24
	v = l3 + 60
	cg = l3 + a4
	a5 = l0 + 56
	i = l0 + cf
	a6 = l0 + a4
	a7 = c + 296
	G = c + 288
	H = c + 280
	a8 = c + 152
	I = c + 264
	g = T
	n = T
	o = T
	a9 = T
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = a9 + fj
	fk = m.G0
	w = fk - 16
	m.G0 = w
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if ch != 0 {
		goto ab
	}
	ar = 1
ac:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(fl != 1)|base.B2i32(ba != 14) != 0 {
		goto x
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(ar)))
	j2 = *(*int64)(unsafe.Add(a, uint32(ar+6)))
	if base.B2i32(j1^3275078153205408119|(j2^7453010373645643123) == 0) == 0 {
		goto x
	}
	bc = 2
ad:
	fr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fr
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck != 0 {
		goto ae
	}
	cl = 1
af:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cl
	fs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	j3 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = j3
	bd = 0
	m.StepsLeft = b - 1
	ft = Fn7074(m, w, bc, fs, bd, bd)
	a = m.M
	b = m.StepsLeft
	if ft == bd {
		b5 = 0
		goto y
	}
	b5 = base.I64_extend_i32_u(bc) | 4294967296
y:
	*(*int64)(unsafe.Add(a, uint32(c+160))) = b5
	m.G0 = w + 16
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if fu != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 2
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(e)))
	gx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	B = Fn6724(m, l0, gw, gx)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto ah
	}
ai:
	if base.B2i32(B != 0) == 0 {
		goto f
	}
	j7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = gD
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = j7 | -498216206336
	gE = *(*int32)(unsafe.Add(a, uint32(l2)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	dh = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	if dh != 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	gI = Fn6978(m, l0, l2, H, I, ce)
	a = m.M
	b = m.StepsLeft
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	if gI != 0 {
		goto z
	}
f:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+256))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg
a:
	b4 = 0
w:
	jP = *(*int32)(unsafe.Add(a, uint32(c)+168))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(c)+188))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(c)+200))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(c)+244))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(c)+232))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j0
	eT = b4
	goto Z
al:
	b4 = 1
	goto w
ab:
	ar = ch
	goto ac
x:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	if fm != 1 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	if bb == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	fo = Fn1018(m, bb)
	a = m.M
	b = m.StepsLeft
	ci = bb
	cj = fo
an:
	if cj != ba {
		goto A
	}
	m.StepsLeft = b - 1
	fp = Fn1011(m, ar, ci, ba)
	a = m.M
	b = m.StepsLeft
	if fp == 0 {
		bc = 3
		goto ad
	}
A:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fq != 1 {
		b5 = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8585018
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ci = 1
	cj = 0
	goto an
ae:
	cl = ck
	goto af
e:
	eS = a9 + 28
	if cc*28 != eS {
		g = P
		n = Q
		o = R
		a9 = eS
		goto aa
	}
	goto al
ao:
	jN = m.G0
	aZ = jN - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g
	m.StepsLeft = b - 1
	jO = Fn10873(m, 8584077, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = jO
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+276))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jM
	goto a
l:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+256))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jK
	goto d
ap:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto l
B:
	eD = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	jD = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if eD == jD {
		goto aq
	}
	eR = eD
ar:
	jF = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	b3 = jF + eR*24
	kj = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b3)+16)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b3))) = kl
	jG = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = jG + 1
	jH = *(*int32)(unsafe.Add(a, uint32(c)+276))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jI
	P = aM
	Q = n
	R = o
	goto e
m:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if uint32(g) < uint32(O) {
		goto as
	}
	if uint32(O) < uint32(aM) {
		goto at
	}
	bU = aM
au:
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = bU
	bV = bU
av:
	if uint32(bV) <= uint32(g) {
		goto ao
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cg)))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(jA+g<<2))) = eC
	bW = *(*int32)(unsafe.Add(a, uint32(eC+24)))
	ka = *(*int64)(unsafe.Add(a, uint32(bW)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(G))) = kc
	jB = *(*int32)(unsafe.Add(a, uint32(c)+256))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jC
	goto B
aw:
	jt = m.G0
	aV = jt - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(aV))) = g
	m.StepsLeft = b - 1
	ju = Fn10873(m, 8584077, aV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ju
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	jr = m.G0
	aU = jr - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(aU))) = o
	m.StepsLeft = b - 1
	js = Fn10873(m, 8584077, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = js
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	jp = m.G0
	aT = jp - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(aT))) = n
	m.StepsLeft = b - 1
	jq = Fn10873(m, 8584077, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = jq
	base.Wasm_trap_unreachable()
	for {
	}
az:
	jn = m.G0
	aS = jn - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(aS))) = cF
	m.StepsLeft = b - 1
	jo = Fn10873(m, 8584077, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = jo
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8594683
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(c)+272))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jm
	goto a
aD:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(jh))) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(c)+256))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bw
	m.StepsLeft = b - 1
	Fn11038(m, l0, 389, c+128, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto f
h:
	hc = *(*int32)(unsafe.Add(a, uint32(e+24)))
	switch hc {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
		goto aI
	case 4:
		goto aJ
	default:
		P = g
		Q = n
		R = o
		goto e
	}
ag:
	fv = *(*int32)(unsafe.Add(a, uint32(p+68)))
	cm = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	cn = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+160))
	switch co {
	case 0:
		y = c + 228
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto aM
	default:
		goto v
	}
C:
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	if fG == 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 2
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = f6
	cT = e + 12
	f7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	m.StepsLeft = b - 1
	z = Fn6724(m, l0, f7, f8)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto aP
	}
aQ:
	if base.B2i32(z != 0) == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = j
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = gg
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = base.I64_extend_i32_u(c4) | -498216206336
	gh = *(*int32)(unsafe.Add(a, uint32(c4)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+20))
	if c5 != 0 {
		goto aS
	}
aT:
	m.StepsLeft = b - 1
	gk = Fn6978(m, l0, y, H, I, V)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(c)+256))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	if gk != 0 {
		goto h
	}
	goto a
aK:
	y = c + 240
	goto C
aL:
	y = c + 252
	goto C
aM:
	fw = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if fw != 3 {
		goto aB
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+16)))
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = q + as
	if as != 0 {
		goto aU
	}
	at = 1
aV:
	fx = m.G0
	au = fx - 16
	m.G0 = au
	be = q & 2147483632
	if be != 0 {
		goto aW
	}
aX:
	cr = q & 15
	if cr == 0 {
		x = q
		goto n
	}
	cs = cr
	aw = be
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*int8)(unsafe.Add(a, uint32(at+aw))))
	if fA < 0 {
		goto aZ
	}
	ct = 1
	cu = cs - ct
	if cu != 0 {
		cs = cu
		aw = aw + ct
		goto aY
	}
	x = q
n:
	m.G0 = au + 16
	if x != q {
		goto a0
	}
	cD = 0
a1:
	m.StepsLeft = b - 1
	bk = Fn5985(m, l0, c+256, cD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = i
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = cE
	if bk == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = base.I64_extend_i32_u(bk) | -489626271744
	goto h
aU:
	at = as
	goto aV
aW:
	av = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = at + av
	m.StepsLeft = b - 1
	fy = Fn311(m, cp)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		goto a3
	}
	cq = av + 16
	if be != cq {
		av = cq
		goto a2
	}
	goto aX
a3:
	m.StepsLeft = b - 1
	Fn312(m, au+8, cp)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(au)+12))
	x = fz + av
	goto n
aZ:
	x = aw
	goto n
a0:
	if uint32(q) < uint32(x) {
		goto aA
	}
	fB = m.G0
	W = fB - 16
	m.G0 = W
	X = x + at
	k = q - x
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = k & -16
	if bf != 0 {
		goto a5
	}
a6:
	cx = k & 15
	if cx != 0 {
		goto a7
	}
	Y = 1
i:
	m.G0 = W + 16
	if Y != 0 {
		goto a8
	}
	cC = 2
a9:
	cD = cC
	goto a1
ba:
	m.StepsLeft = b - 1
	Fn237(m, az, k, 21522108)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn226(m, aA, k, k, 21522124)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bj = 0
	if cB&254 != 194 {
		Y = bj
		goto i
	}
	az = bi + 1
	if az == k {
		Y = bj
		goto i
	}
	if uint32(k) <= uint32(az) {
		goto ba
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(X+az))))
	if -64 <= fF {
		Y = bj
		goto i
	}
	aA = bi + 2
	if uint32(aA) <= uint32(k) {
		goto bc
	}
	goto bb
a5:
	ax = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = X + ax
	m.StepsLeft = b - 1
	fC = Fn311(m, cv)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		goto be
	}
	cw = ax + 16
	if bf != cw {
		ax = cw
		goto bd
	}
	goto a6
be:
	m.StepsLeft = b - 1
	Fn312(m, W+8, cv)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	bi = fD + ax
	cB = fE
	goto D
a7:
	bg = X + k&2147483632
	bh = bf
	cy = cx
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if cz < 0 {
		bi = bh
		cB = cz
		goto D
	}
	ay = 1
	cA = cy - ay
	if cA != 0 {
		bg = bg + ay
		bh = bh + ay
		cy = cA
		goto bf
	}
	Y = ay
	goto i
bc:
	X = X + aA
	k = k - aA
	goto a4
a8:
	cC = 1
	goto a9
aN:
	if fv == 0 {
		goto E
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+44)))
	if fH == 0 {
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cm)+40))
	if uint32(cn) <= uint32(cF) {
		goto az
	}
E:
	fI = m.G0
	d = fI - 192
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
	bl = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = bl
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 156
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = fJ
	cG = d + 164
	switch co {
	case 0:
		goto bg
	default:
		goto v
	case 2:
		goto bh
	}
o:
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5
	m.G0 = d + 192
	if bo == 0 {
		goto a
	}
	goto aO
F:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bo = 0
	goto o
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+164))
	fN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fN == 0 {
		goto bi
	}
bj:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 76
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25517232
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = J
	a0 = 4
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = 24
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(cJ+16)))
	cK = d + 84
	m.StepsLeft = b - 1
	fT = Fn7179(m, l0, fS, l2, cK)
	a = m.M
	b = m.StepsLeft
	if fT != 0 {
		goto bk
	}
	bn = J
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25517232
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	cN = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if cN != 24 {
		goto bm
	}
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if cO != 4 {
		goto bo
	}
bp:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if cP != 4 {
		goto bq
	}
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if cQ != 4 {
		goto bs
	}
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if cR != 4 {
		goto bu
	}
bv:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if cS == 4 {
		bo = bn
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	bo = bn
	goto o
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 25936772
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cI
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+81)) = uint16(bm)
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bm)
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = eW
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eW
	j5 = *(*int64)(unsafe.Add(a, uint32(d)+60))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j5
	fL = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fL
	m.StepsLeft = b - 1
	fM = Fn7064(m, l0, d+24, d+8, cG)
	a = m.M
	b = m.StepsLeft
	if fM == bm {
		goto F
	}
	goto G
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 25936720
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 13
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = eV
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = cH
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eV
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cH
	j4 = *(*int64)(unsafe.Add(a, uint32(d)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j4
	m.StepsLeft = b - 1
	fK = Fn7064(m, l0, d+48, d+32, cG)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		goto G
	}
	goto F
bw:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8615274
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	fO = *(*int32)(unsafe.Add(a, uint32(cJ+16)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	if fQ != 0 {
		goto bw
	}
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = bl
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = cL
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = fU
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 60
	fV = *(*int32)(unsafe.Add(a, uint32(d)+164))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = d + 168
	fW = *(*int32)(unsafe.Add(a, uint32(fV+16)))
	m.StepsLeft = b - 1
	cM = Fn7342(m, fW, l0, cK, d+68, d+176)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		goto bx
	}
by:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	bn = cM
	goto bl
bx:
	fX = *(*int32)(unsafe.Add(a, uint32(d)+176))
	j6 = *(*int64)(unsafe.Add(a, uint32(fX+24)))
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(j6)
	goto by
bm:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1062(m, cR)
	a = m.M
	b = m.StepsLeft
	goto bv
aP:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z&512 == 0 {
		goto H
	}
	if Z&2048 != 0 {
		goto bz
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if Z&64 != 0 {
		goto bA
	}
	A = f9
bB:
	aB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Z&1024 != 0 {
		goto bC
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	cY = (gc + 208) & 255
	if uint32(aB) < 2 {
		aC = cY
		goto p
	}
	cZ = cY
	bq = A + 2
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	c0 = cZ*10 + (gd+208)&255
	c1 = bq + 2
	if uint32(c1) < uint32(A+aB<<1) {
		cZ = c0
		bq = c1
		goto bD
	}
	br = c0
bE:
	if br < 0 {
		goto H
	}
	aC = br
p:
	c2 = 1
	c3 = aC<<(uint(c2)%32) | c2
bF:
	*(*int32)(unsafe.Add(a, uint32(I))) = c3
	goto aQ
H:
	c3 = z
	goto bF
bz:
	aC = int32(uint32(Z) >> 16)
	goto p
bA:
	A = z + 8
	goto bB
bC:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cU = (ga - 48) & 255
	if uint32(aB) < 2 {
		aC = cU
		goto p
	}
	cV = cU
	bp = A + 1
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	cW = cV*10 + (gb-48)&255
	cX = bp + 1
	if uint32(cX) < uint32(A+aB) {
		cV = cW
		bp = cX
		goto bG
	}
	br = cW
	goto bE
aR:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+256))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	goto a
bH:
	m.StepsLeft = b - 1
	gq = m.T0[c6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, y, H, I, V)
	a = m.M
	b = m.StepsLeft
	gr = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(c)+256))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	if gq != 0 {
		goto h
	}
	goto a
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if c6 != 0 {
		goto bH
	}
	goto aT
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa&512 == 0 {
		goto I
	}
	if aa&2048 != 0 {
		goto bI
	}
	gy = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aa&64 != 0 {
		goto bJ
	}
	C = gy
bK:
	aD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aa&1024 != 0 {
		goto bL
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	db = (gB + 208) & 255
	if uint32(aD) < 2 {
		aE = db
		goto q
	}
	dc = db
	bt = C + 2
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	dd = dc*10 + (gC+208)&255
	de = bt + 2
	if uint32(de) < uint32(C+aD<<1) {
		dc = dd
		bt = de
		goto bM
	}
	bu = dd
bN:
	if bu < 0 {
		goto I
	}
	aE = bu
q:
	df = 1
	dg = aE<<(uint(df)%32) | df
bO:
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	goto ai
I:
	dg = B
	goto bO
bI:
	aE = int32(uint32(aa) >> 16)
	goto q
bJ:
	C = B + 8
	goto bK
bL:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	c7 = (gz - 48) & 255
	if uint32(aD) < 2 {
		aE = c7
		goto q
	}
	c8 = c7
	bs = C + 1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	c9 = c8*10 + (gA-48)&255
	da = bs + 1
	if uint32(da) < uint32(C+aD) {
		c8 = c9
		bs = da
		goto bP
	}
	bu = c9
	goto bN
z:
	eX = *(*int64)(unsafe.Add(a, uint32(c)+208))
	if eX&-4294967296 != -498216206336 {
		goto bQ
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+196)) = uint32(eX)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 2
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = gS
	dk = e + 12
	gT = *(*int32)(unsafe.Add(a, uint32(dk)))
	gU = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	m.StepsLeft = b - 1
	D = Fn6724(m, l0, gT, gU)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto bR
	}
bS:
	if base.B2i32(D != 0) == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = j
	g0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = g0
	dv = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = base.I64_extend_i32_u(dv) | -498216206336
	g1 = *(*int32)(unsafe.Add(a, uint32(dv)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	dw = *(*int32)(unsafe.Add(a, uint32(g3)+20))
	if dw == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if dx == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	g4 = m.T0[dx].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, cd, H, a8, V)
	a = m.M
	b = m.StepsLeft
	dy = g4
bT:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c)+256))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	if dy == 0 {
		goto a
	}
	goto h
bU:
	m.StepsLeft = b - 1
	gL = m.T0[di].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, H, I, ce)
	a = m.M
	b = m.StepsLeft
	gM = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN
	if gL == 0 {
		goto f
	}
	goto z
aj:
	di = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	if di != 0 {
		goto bU
	}
	goto ak
bQ:
	gO = *(*int32)(unsafe.Add(a, uint32(e)))
	gP = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	bv = Fn6724(m, l0, gO, gP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = bv
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dj
	if bv == 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	bw = Fn5450(m, l0, bv, 0)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR
	if bw != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
bV:
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
bR:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if ab&512 == 0 {
		goto K
	}
	if ab&2048 != 0 {
		goto bW
	}
	gV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ab&64 != 0 {
		goto bX
	}
	E = gV
bY:
	aF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ab&1024 != 0 {
		goto bZ
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	dp = (gY + 208) & 255
	if uint32(aF) < 2 {
		aG = dp
		goto r
	}
	dq = dp
	by = E + 2
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	dr = dq*10 + (gZ+208)&255
	ds = by + 2
	if uint32(ds) < uint32(E+aF<<1) {
		dq = dr
		by = ds
		goto b0
	}
	bz = dr
b1:
	if bz < 0 {
		goto K
	}
	aG = bz
r:
	dt = 1
	du = aG<<(uint(dt)%32) | dt
b2:
	*(*int32)(unsafe.Add(a, uint32(a8))) = du
	goto bS
K:
	du = D
	goto b2
bW:
	aG = int32(uint32(ab) >> 16)
	goto r
bX:
	E = D + 8
	goto bY
bZ:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dl = (gW - 48) & 255
	if uint32(aF) < 2 {
		aG = dl
		goto r
	}
	dm = dl
	bx = E + 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	dn = dm*10 + (gX-48)&255
	do = bx + 1
	if uint32(do) < uint32(E+aF) {
		dm = dn
		bx = do
		goto b3
	}
	bz = dn
	goto b1
J:
	m.StepsLeft = b - 1
	g5 = Fn6978(m, l0, cd, H, a8, V)
	a = m.M
	b = m.StepsLeft
	dy = g5
	goto bT
aI:
	ef = *(*int32)(unsafe.Add(a, uint32(p)+144))
	if uint32(ef) <= uint32(g) {
		goto aw
	}
	aM = g + 1
	iI = *(*int32)(unsafe.Add(a, uint32(p)+140))
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(a7))) = e2
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = e2
	iJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = c + 272 | 4
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = 510
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 25394872
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = iJ
	L = iI + g*72
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	e3 = b7 & -4294967296
	if e3 != -498216206336 {
		goto L
	}
	aN = base.I32_wrap_i64(b7)
	iK = *(*int32)(unsafe.Add(a, uint32(aN)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	if iM != 25520536 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = h
	iN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = iN
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+60)))
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	eg = iO & base.B2i32(iP != 1)
	iQ = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	if eg != base.B2i32(iQ != 0) {
		goto b4
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aN+24)))
	am = *(*int64)(unsafe.Add(a, uint32(iR)))
	an = *(*int64)(unsafe.Add(a, uint32(L)+48))
	if eg != 0 {
		goto b5
	}
	if am == an {
		goto m
	}
	e4 = 510
	if base.B2i32(237 < uint64(am&e4))|base.B2i32(238 <= uint64(an&e4)) != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	af = c + 40
	l = 1
	ao = *(*int64)(unsafe.Add(a, uint32(c+48)))
	S = *(*int64)(unsafe.Add(a, uint32(af)))
	if ao == S {
		f = l
		goto b
	}
	e5 = 1
	e6 = 0
	if base.B2i32(base.B2i32(ao&e5 == e6) == 0)&base.B2i32(S&e5 == e6) != 0 {
		goto c
	}
	e7 = ao & 510
	if e7 != 200 {
		goto b6
	}
	a2 = S & 510
	ag = base.I32_wrap_i64(int64(uint64(ao) >> 9))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+15)))
	switch eh - 2 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	if base.B2i32(eh == 1)&base.B2i32(a2 == 224) != 0 {
		f = l
		goto b
	}
	if a2 != 200 {
		goto c
	}
N:
	N = base.I32_wrap_i64(int64(uint64(S) >> 9))
	if ag == N {
		f = l
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aO != 0 {
		goto b9
	}
ca:
	aP = ag
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = base.B2i32(N == aP)
	if N == aP {
		f = ei
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if ej != 0 {
		aP = ej
		goto cb
	}
	f = ei
b:
	bR = f
O:
	if bR != 0 {
		goto m
	}
M:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 358, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto l
aJ:
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if e1&-4294967296 == -498216206336 {
		goto cc
	}
cd:
	ib = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ic = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bM = Fn6724(m, l0, ib, ic)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = bM
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dY
	if bM == 0 {
		goto ce
	}
	dZ = 0
	m.StepsLeft = b - 1
	bN = Fn5450(m, l0, bM, dZ)
	a = m.M
	b = m.StepsLeft
	id = *(*int32)(unsafe.Add(a, uint32(c)+272))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(id))) = ie
	if bN == dZ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 25519164
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bN
	m.StepsLeft = b - 1
	Fn11038(m, l0, 347, c+112, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto a
aH:
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if e0&-4294967296 == -498216206336 {
		goto cg
	}
ch:
	hZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h0 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bK = Fn6724(m, l0, hZ, h0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = bK
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dT
	if bK == 0 {
		goto ci
	}
	dU = 0
	m.StepsLeft = b - 1
	bL = Fn5450(m, l0, bK, dU)
	a = m.M
	b = m.StepsLeft
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	if bL == dU {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25518392
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bL
	m.StepsLeft = b - 1
	Fn11038(m, l0, 347, c+32, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	goto a
aG:
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if eZ&-4294967296 == -498216206336 {
		goto ck
	}
cl:
	hF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	hG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bI = Fn6724(m, l0, hF, hG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = bI
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dK
	if bI == 0 {
		goto cm
	}
	dL = 0
	m.StepsLeft = b - 1
	bJ = Fn5450(m, l0, bI, dL)
	a = m.M
	b = m.StepsLeft
	hH = *(*int32)(unsafe.Add(a, uint32(c)+272))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	if bJ == dL {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25518652
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bJ
	m.StepsLeft = b - 1
	Fn11038(m, l0, 347, c+16, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto a
aF:
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if a1&-4294967296 != -498216206336 {
		goto j
	}
	ac = base.I32_wrap_i64(a1)
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	hd = *(*int32)(unsafe.Add(a, uint32(aH)))
	bA = *(*int32)(unsafe.Add(a, uint32(hd)))
	if base.B2i32(bA == 25515568)|base.B2i32(bA == 25515592) != 0 {
		bB = aH
		bC = ac
		b6 = a1
		goto P
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if he&48 == 0 {
		goto co
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dB == 0 {
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(dB)+28))
	if hj == 0 {
		goto j
	}
	bB = aH
	bC = ac
	b6 = a1
P:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if hk&48 != 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if hl != 25437567 {
		goto s
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+12)))
	if hm&1 == 0 {
		goto s
	}
j:
	hn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ho = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bD = Fn6724(m, l0, hn, ho)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = bD
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dD
	if bD == 0 {
		goto cp
	}
	dE = 0
	m.StepsLeft = b - 1
	bE = Fn5450(m, l0, bD, dE)
	a = m.M
	b = m.StepsLeft
	hp = *(*int32)(unsafe.Add(a, uint32(c)+272))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	if bE == dE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8471581
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn11038(m, l0, 347, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	dF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dF == hr {
		goto cr
	}
	dJ = dF
cs:
	hA = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint32)(unsafe.Add(a, uint32(hA+dJ<<2))) = uint32(b6)
	hB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = hB + 1
	P = g
	Q = n
	R = o
	goto e
co:
	dz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(dz)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+132))
	m.StepsLeft = b - 1
	hh = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, dz, ac)
	a = m.M
	b = m.StepsLeft
	if hh == 0 {
		goto j
	}
	eY = *(*int64)(unsafe.Add(a, uint32(c)+176))
	dA = base.I32_wrap_i64(eY)
	hi = *(*int32)(unsafe.Add(a, uint32(dA)))
	bB = hi
	bC = dA
	b6 = eY
	goto P
cp:
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
cq:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
ct:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
cr:
	hs = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hs != 4 {
		goto cu
	}
	aI = 1
cv:
	if 1073741823 < uint32(aI) {
		goto cw
	}
	m.StepsLeft = b - 1
	hu = Fn1061(m, aI<<2)
	a = m.M
	b = m.StepsLeft
	ad = hu
cx:
	if ad != 0 {
		goto cy
	}
cz:
	bH = base.B2i32(ad != 0)
Q:
	if bH == 0 {
		goto ct
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dJ = hz
	goto cs
cA:
	hx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < uint32(F) {
		goto cB
	}
	m.StepsLeft = b - 1
	hy = Fn1064(m, hx, F<<2)
	a = m.M
	b = m.StepsLeft
	aJ = hy
cC:
	if aJ != 0 {
		goto cD
	}
cE:
	bH = base.B2i32(aJ != 0)
	goto Q
cu:
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if bF != 0 {
		goto cF
	}
	F = 1
R:
	if F == 0 {
		goto cG
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ht != 4 {
		goto cA
	}
	aI = F
	goto cv
cF:
	if 268435455 < uint32(bF) {
		F = 0
		goto R
	}
	bG = 1
	dG = bF << (uint(bG) % 32)
	dH = dG << 2
	F = base.B2i32(3 < uint32(bG<<(uint(0-base.I32_clz(dH-bG))%32)-dH)) | dG
	goto R
cG:
	bH = 0
	goto Q
cw:
	ad = 0
	goto cx
cy:
	hv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dI = hv << 2
	if dI != 0 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	goto cz
cH:
	hw = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, ad, hw, dI)
	goto cI
cB:
	aJ = 0
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ
	goto cE
cJ:
	hJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = hJ
	dM = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if uint32(dM) <= uint32(n) {
		goto ay
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aK+16)))
	j8 = *(*int64)(unsafe.Add(a, uint32(hK)+88))
	hL = *(*int32)(unsafe.Add(a, uint32(p)+48))
	j9 = *(*int64)(unsafe.Add(a, uint32(hL+n*112)+40))
	if j8 != j9 {
		goto cK
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if dN == hM {
		goto cL
	}
	dP = aK
	dQ = dN
cM:
	dR = 1
	hQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ+dQ<<2))) = dP
	hR = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = hR + dR
	hS = *(*int32)(unsafe.Add(a, uint32(c)+272))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hT
	P = g
	Q = n + dR
	R = o
	goto e
ck:
	aK = base.I32_wrap_i64(eZ)
	hC = *(*int32)(unsafe.Add(a, uint32(aK)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	if hE == 25520344 {
		goto cJ
	}
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
cn:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+272))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV
	goto a
cK:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 359, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto S
cN:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto S
cL:
	dO = 3
	m.StepsLeft = b - 1
	hN = Fn11080(m, l3+12, 1, 4, 2, dO, dO, 268435455)
	a = m.M
	b = m.StepsLeft
	if hN == 0 {
		goto cN
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+280))
	dP = hP
	dQ = hO
	goto cM
cO:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if dV == h3 {
		goto cP
	}
	dX = dV
cQ:
	h6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(h6+dX<<2))) = dS
	h7 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = h7 + 1
	P = g
	Q = n
	R = o
	goto e
cg:
	dS = base.I32_wrap_i64(e0)
	hW = *(*int32)(unsafe.Add(a, uint32(dS)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	if hY == 25520320 {
		goto cO
	}
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(i))) = dT
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
cj:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
cR:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
cP:
	dW = 3
	m.StepsLeft = b - 1
	h4 = Fn11080(m, l3+cf, 1, 4, 2, dW, dW, 268435455)
	a = m.M
	b = m.StepsLeft
	if h4 == 0 {
		goto cR
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dX = h5
	goto cQ
cS:
	ig = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 272
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = ig
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if uint32(d0) <= uint32(o) {
		goto ax
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(p)+128))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+o*12)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	if ii != il {
		goto cT
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	iy = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if ea == iy {
		goto cU
	}
	ec = aL
	ed = ea
cV:
	ee = 1
	iC = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(iC+ed<<2))) = ec
	iD = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = iD + ee
	iE = *(*int32)(unsafe.Add(a, uint32(c)+272))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	P = g
	Q = n
	R = o + ee
	goto e
cc:
	aL = base.I32_wrap_i64(e1)
	h8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	if ia == 25520368 {
		goto cS
	}
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
cf:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+272))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	goto a
cT:
	d1 = e + 12
	im = m.G0
	r = im - 16
	m.G0 = r
	in = *(*int32)(unsafe.Add(a, uint32(d1)))
	io = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	m.StepsLeft = b - 1
	bO = Fn6724(m, l0, in, io)
	a = m.M
	b = m.StepsLeft
	d2 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bO
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d3
	if bO == 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	ip = Fn5450(m, l0, bO, 0)
	a = m.M
	b = m.StepsLeft
	iq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = ip
	d4 = ir
	d5 = iq
cX:
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4
	m.G0 = r + 16
	is = m.G0
	s = is - 16
	m.G0 = s
	it = *(*int32)(unsafe.Add(a, uint32(e)))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	bP = Fn6724(m, l0, it, iu)
	a = m.M
	b = m.StepsLeft
	d6 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bP
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d7
	if bP == 0 {
		goto cY
	}
	m.StepsLeft = b - 1
	iv = Fn5450(m, l0, bP, 0)
	a = m.M
	b = m.StepsLeft
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(s)+8))
	K = iv
	d8 = ix
	d9 = iw
cZ:
	*(*int32)(unsafe.Add(a, uint32(d9))) = d8
	m.G0 = s + 16
	if ae != 0 {
		goto c0
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto g
cW:
	ae = 0
	d4 = d3
	d5 = d2
	goto cX
cY:
	K = 0
	d8 = d7
	d9 = d6
	goto cZ
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	m.StepsLeft = b - 1
	Fn11038(m, l0, 349, c+96, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto g
c0:
	if K != 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto g
c2:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto g
cU:
	eb = 3
	m.StepsLeft = b - 1
	iz = Fn11080(m, l3+36, 1, 4, 2, eb, eb, 268435455)
	a = m.M
	b = m.StepsLeft
	if iz == 0 {
		goto c2
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ec = iB
	ed = iA
	goto cV
L:
	ap = *(*int64)(unsafe.Add(a, uint32(L)+48))
	b9 = ap & 510
	if uint64(b9) < 238 {
		goto t
	}
	if b9 == 252 {
		goto c3
	}
	if uint64(b7) < 18446743536838639616 {
		goto t
	}
	eq = e + 12
	i6 = m.G0
	u = i6 - 16
	m.G0 = u
	i7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	i8 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	m.StepsLeft = b - 1
	bT = Fn6724(m, l0, i7, i8)
	a = m.M
	b = m.StepsLeft
	er = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bT
	es = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u + 4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = es
	if bT == 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	i9 = Fn5450(m, l0, bT, 0)
	a = m.M
	b = m.StepsLeft
	ja = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aR = i9
	et = jb
	eu = ja
c5:
	*(*int32)(unsafe.Add(a, uint32(eu))) = et
	m.G0 = u + 16
	if aR == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8464366
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aR
	m.StepsLeft = b - 1
	Fn11038(m, l0, 347, c+80, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto d
b4:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 357, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto l
b5:
	if am != an {
		goto M
	}
	goto m
T:
	bR = base.B2i32(uint64(b8-218) < 4)
	goto O
U:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596970
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	goto b
c7:
	m.StepsLeft = b - 1
	iZ = Fn4354(m, af)
	a = m.M
	b = m.StepsLeft
	if iZ == 2 {
		f = l
		goto b
	}
	goto c
c8:
	m.StepsLeft = b - 1
	iY = Fn4354(m, af)
	a = m.M
	b = m.StepsLeft
	if iY != 3 {
		goto c
	}
	f = l
	goto b
c9:
	m.StepsLeft = b - 1
	iX = Fn4354(m, af)
	a = m.M
	b = m.StepsLeft
	if iX != 1 {
		goto c
	}
	f = l
	goto b
da:
	m.StepsLeft = b - 1
	iW = Fn4354(m, af)
	a = m.M
	b = m.StepsLeft
	if iW != 0 {
		goto c
	}
	f = l
	goto b
b6:
	e8 = 510
	b8 = S & e8
	if base.B2i32((ao^S)&e8 == 0)&base.B2i32(b8 != 200) != 0 {
		f = l
		goto b
	}
	e9 = int64(uint64(e7-212) >> 1)
	if 10 < uint64(e9) {
		goto c
	}
	switch base.I32_wrap_i64(e9) - 2 {
	case 0:
		goto T
	case 1:
		goto db
	case 2, 3, 4:
		goto c
	case 5:
		goto c8
	case 6:
		goto c9
	case 7:
		goto da
	case 8:
		goto c7
	default:
	}
	goto T
db:
	if b8 != 220 {
		goto c
	}
	f = l
	goto b
b8:
	fb = a2 - 200
	if 20 < uint64(fb) {
		goto c
	}
	switch base.I32_wrap_i64(fb) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 18:
		goto c
	case 11, 17, 19:
		f = l
		goto b
	default:
		goto N
	}
b7:
	fa = a2 - 200
	if 20 < uint64(fa) {
		goto c
	}
	switch base.I32_wrap_i64(fa) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18:
		goto c
	case 13, 17, 19:
		f = l
		goto b
	default:
		goto N
	}
dc:
	iS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if iS != ag {
		goto U
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if iT != N {
		goto U
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(N)+12)))
	iU = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(iU) <= uint32(ek) {
		f = 0
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aO+ek<<2)+12))
	bR = base.B2i32(iV == bQ)
	goto O
b9:
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bQ != 0 {
		goto dc
	}
	goto ca
t:
	jc = *(*int32)(unsafe.Add(a, uint32(L)))
	if jc == 1 {
		goto V
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(L)+60)))
	if jd&1 == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 357, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto d
c3:
	if e3 == -493921239040 {
		goto t
	}
	el = e + 12
	i0 = m.G0
	t = i0 - 16
	m.G0 = t
	i1 = *(*int32)(unsafe.Add(a, uint32(el)))
	i2 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	m.StepsLeft = b - 1
	bS = Fn6724(m, l0, i1, i2)
	a = m.M
	b = m.StepsLeft
	em = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bS
	en = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t + 4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = en
	if bS == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	i3 = Fn5450(m, l0, bS, 0)
	a = m.M
	b = m.StepsLeft
	i4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aQ = i3
	eo = i5
	ep = i4
de:
	*(*int32)(unsafe.Add(a, uint32(ep))) = eo
	m.G0 = t + 16
	if aQ == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8415078
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	m.StepsLeft = b - 1
	Fn11038(m, l0, 347, c - -64, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto d
dd:
	aQ = 0
	eo = en
	ep = em
	goto de
df:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
c4:
	aR = 0
	et = es
	eu = er
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
V:
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ap
	m.StepsLeft = b - 1
	je = Fn7431(m, l0, V, c+56, a7, base.B2i32(ap&506 == 248)&base.B2i32(237 < uint64(b9)))
	a = m.M
	b = m.StepsLeft
	if je == 0 {
		goto d
	}
	goto B
as:
	bV = O
	goto av
at:
	aW = aM - O
	jv = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	if uint32(jv-O) < uint32(aW) {
		goto dg
	}
	ew = O
dh:
	jy = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	ex = 2
	aX = jy + ew<<(uint(ex)%32)
	ey = aX + aW<<(uint(ex)%32)
	ez = aX + 4
	if uint32(ez) < uint32(ey) {
		goto di
	}
	eA = ez
dj:
	eB = (eA+(aX^-1))&-4 + 4
	if eB != 0 {
		goto dk
	}
dl:
	jz = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	bU = jz + aW
	goto au
dg:
	ev = 3
	m.StepsLeft = b - 1
	jw = Fn11080(m, cg, aW, 4, 2, ev, ev, 268435455)
	a = m.M
	b = m.StepsLeft
	if jw == 0 {
		goto ap
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	ew = jx
	goto dh
di:
	eA = ey
	goto dj
dk:
	base.MemoryFill(m, aX, int32(0), eB)
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
aq:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if ah != 24 {
		goto dn
	}
	eE = 0
	m.StepsLeft = b - 1
	bX = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if bX == eE {
		al = eE
		goto k
	}
	eF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eF != 0 {
		goto do
	}
W:
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	al = eI
k:
	if al == 0 {
		goto dm
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	eR = jE
	goto ar
X:
	al = eQ
	goto k
Y:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(v))) = eO
	eQ = 1
	goto X
dp:
	bZ = 1
	eK = 0
	eL = ai * 48
	eM = ai<<(uint(bZ)%32) | base.B2i32(23 < uint32(bZ<<(uint(eK-base.I32_clz(eL-bZ))%32)-eL))
	m.StepsLeft = b - 1
	b0 = Fn1061(m, eM*24)
	a = m.M
	b = m.StepsLeft
	if b0 == eK {
		eQ = 0
		goto X
	}
	aY = 0
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = aY + b0
	b2 = ah + aY
	kg = *(*int64)(unsafe.Add(a, uint32(b2)+16))
	*(*int64)(unsafe.Add(a, uint32(b1)+16)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = ki
	eN = aY + 24
	if uint32(ah+eN) < uint32(ah+ai*24) {
		aY = eN
		goto dq
	}
	eO = b0
	eP = eM
	goto Y
dr:
	m.StepsLeft = b - 1
	eJ = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		eO = eJ
		eP = 1
		goto Y
	}
	al = 0
	goto k
dn:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ai == 0 {
		goto dr
	}
	if uint32(ai) < 44739243 {
		goto dp
	}
	al = 0
	goto k
do:
	bY = 24
	aj = bY
	ak = bX
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = kf
	eG = 24
	eH = aj + eG
	if uint32(eH) < uint32(eF*bY+bY) {
		aj = eH
		ak = ak + eG
		goto ds
	}
	goto W
	goto W
}
func Fn7632(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jw, d, jx, aY, cm, jy, cn, co, ac, jz, cp, W, cq, cr, n, cs int32
	var C, aZ, jA, D, T, N, jB, ct, cu, X, a0, jC, cv, cw, jD, cx int32
	var Y, a1, jE, cy, cz, cA, y, k, jF, jG, jH, jI, jJ, cB, ad, cC int32
	var l, e, cD, jK, jL, jM, cE, jN, jO, jP, cF, cG, cH, jQ, cI, ae int32
	var cJ, z, jR, cK, jS, cL, A, E, a2, jT, i, U, o, jU, cM, cN int32
	var a3, a4, a5, jV, cO, a6, cP, cQ, a7, a8, cR, jW, cS, cT, cU, cV int32
	var cW, cX, q, r, jX, cY, jY, cZ, jZ, c0, j0, c1, j1, j2, j3, j4 int32
	var c2, c3, j5, c4, a9, ba, bb, j6, c5, bc, c6, c7, bd, be, c8, j7 int32
	var c9, da, db, dc, dd, de, s, t, j8, df, j9, dg, ka, dh, kb, di int32
	var kc, kd, ke, kf, dj, dk, dl, B, h, kg, kh, ki, kj, kk, dm, dn int32
	var bf, do, bg, dp, dq, bh, bi, dr, kl, ds, dt, du, dv, dw, dx, u int32
	var v, km, dy, kn, dz, ko, dA, kp, dB, kq, kr, ks, kt, dC, dD, g int32
	var f, dE, ku, kv, kw, kx, dF, dG, ky, kz, dH, dI, dJ, kA, kB, kC int32
	var kD, dK, dL, p, kE, dM, kF, kG, kH, kI, kJ, kK, kL, kM, V, dN int32
	var kN, kO, kP, kQ, bj, bk, dO, dP, bl, bm, kR, dQ, af, bn, dR, kS int32
	var dS, dT, dU, F, kT, dV, dW, ag, dX, bo, kU, b, ah, ai, kV, dY int32
	var dZ, d0, bp, d1, kW, kX, kY, kZ, k0, k1, bq, d2, br, d3, G, O int32
	var d4, k2, k3, d5, d6, bs, d7, d8, k4, d9, k5, ea, eb, ec, k6, k7 int32
	var ed, bt, ee, ef, eg, eh, ei, aj, ej, ek, el, em, en, k8, k9, eo int32
	var bu, ep, eq, er, es, et, ak, eu, ev, ew, ex, ey, la, lb, ez, bv int32
	var eA, eB, eC, eD, eE, al, eF, eG, eH, eI, eJ, lc, ld, eK, bw, eL int32
	var eM, eN, eO, eP, am, eQ, eR, eS, eT, eU, le, lf, eV, bx, eW, eX int32
	var eY, eZ, e0, e1, an, e2, e3, e4, e5, e6, lg, lh, e7, by, e8, e9 int32
	var fa, fb, fc, ao, fd, fe, ff, fg, fh, li, lj, fi, bz, fj, fk, fl int32
	var fm, fn, ap, fo, fp, fq, fr, fs, lk, ll, ft, bA, fu, lm, ln, fv int32
	var lo, fw, lp, fx, lq, fy, fz, fA, fB, lr, ls, fC, bB, fD, fE, fF int32
	var fG, fH, aq, fI, fJ, fK, fL, fM, lt, lu, fN, bC, fO, fP, fQ, fR int32
	var fS, fT, ar, fU, fV, fW, fX, fY, lv, lw, fZ, bD, f0, f1, f2, f3 int32
	var f4, as, f5, f6, f7, f8, f9, lx, ly, ga, bE, gb, gc, gd, ge, gf int32
	var at, gg, gh, gi, gj, gk, lz, lA, gl, bF, gm, lB, lC, gn, lD, gp int32
	var lE, lF, gq, lG, gr, gs, gt, lH, lI, gu, bG, gv, gw, gx, gy, gz int32
	var au, gA, gB, gC, gD, gE, lJ, lK, gF, bH, gG, gH, gI, gJ, gK, av int32
	var gL, gM, gN, gO, gP, lL, lM, gQ, bI, gR, gS, gT, gU, gV, aw, gW int32
	var gX, gY, gZ, g0, lN, lO, g1, bJ, g2, g3, g4, g5, g6, ax, g7, g8 int32
	var g9, ha, hb, lP, lQ, hc, bK, hd, he, hf, hg, hh, hi, ay, hj, hk int32
	var hl, hm, hn, lR, lS, ho, bL, hp, hq, hr, hs, ht, az, hu, hv, hw int32
	var hx, hy, lT, lU, hz, bM, hA, hB, hC, hD, hE, aA, hF, hG, hH, hI int32
	var hJ, lV, lW, hK, bN, hL, hM, hN, hO, aB, hP, hQ, hR, hS, hT, lX int32
	var lY, hU, lZ, bO, bP, hV, hW, hX, hY, hZ, h0, aC, h1, h2, h3, h4 int32
	var h5, l2, l3, h6, aD, h7, h8, l4, l5, h9, l6, ia, P, l7, ib, ic int32
	var id, bQ, aE, bR, aF, aG, ie, ig, ih, aH, ii, ij, ik, Q, bS, il int32
	var im, in, bT, io, ip, iq, bU, ir, is, it, bV, iu, iv, iw, bW, ix int32
	var iy, iz, iA, bX, iB, iC, iD, bY, iE, bZ, iF, aI, iG, iH, iI, l8 int32
	var l9, iJ, H, b0, iK, iL, iM, b1, iN, iO, iP, b2, iQ, iR, iS, iT int32
	var b3, iU, iV, iW, b4, iX, iY, iZ, i0, i1, i2, i3, i4, i5, b5, i6 int32
	var aJ, i7, ma, mb, j, mc, md, me, i8, mf, aK, aL, b6, i9, b7, mg int32
	var aM, b8, aN, b9, mh, aO, ja, mi, jb, mj, ca, aP, jc, aQ, aR, jd int32
	var je, cb, mk, aS, jf, ml, jg, mm, cc, cd, mn, aT, aU, jh, ji, jj int32
	var mo, jk, ce, cf, Z, mp, jl, cg, mq, jm, ch, mr, jn, ms, ci, mt int32
	var mu, jo, jp, mv, aV, mw int32
	var mx, aa, aW, w, I, cj, jq, R, J, my, jr, js, mz, ab, aX, x int64
	var K, ck, jt, S, L, mA, ju, jv, mB, cl, mC, mD, mE, mF int64
	_, _, _ = jK, jO, l7
	jw = m.G0
	d = jw - 224
	m.G0 = d
	jx = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = 8
	cm = *(*int32)(unsafe.Add(a, uint32(jx-aY)))
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cn = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + cn | 4
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0 | 1
	co = d - -64
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = jy
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25362088
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aY
	ac = *(*int32)(unsafe.Add(a, uint32(cm+cn)))
	jz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cp&64 != 0 {
		goto y
	}
	W = jz
z:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cp&1024 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = cq
	if W != 0 {
		goto B
	}
	cL = 2
C:
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = cL
	mz = *(*int64)(unsafe.Add(a, uint32(d)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = mz
	A = d + 196
	E = d + 8
	a2 = 0
	jT = m.G0
	i = jT - 16
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = *(*int64)(unsafe.Add(a, uint32(E)))
	aX = int64(uint64(ab) >> 32)
	U = base.I32_wrap_i64(aX)
	o = base.I32_wrap_i64(ab)
	if aX != 2 {
		goto D
	}
	if uint64(ab) < 8589934592 {
		goto e
	}
	a3 = 2
E:
	a4 = a3 << 1
	a5 = a2
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(a5+o))))
	if 26 <= uint32((jV-97)&65535) {
		goto e
	}
	cO = a5 + 2
	if a4 != cO {
		a5 = cO
		goto F
	}
	a6 = a4 - 2
	cP = 14
	if a6&cP == cP {
		goto G
	}
	cQ = 1
	a7 = o
	a8 = i
	cR = 0 - (int32(uint32(a6)>>(uint(cQ)%32))+cQ)&7
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(jW)
	cS = 1
	cT = a8 + cS
	cU = a7 + 2
	cV = cR + cS
	if cV != 0 {
		a7 = cU
		a8 = cT
		cR = cV
		goto H
	}
	cW = cU
	cX = cT
I:
	if 14 <= uint32(a6) {
		goto J
	}
K:
	c3 = a3 + base.B2i32(aX != 2)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U - c3
	dl = c3
L:
	*(*int32)(unsafe.Add(a, uint32(E))) = o + dl<<1
	x = *(*int64)(unsafe.Add(a, uint32(E)))
	K = int64(uint64(x) >> 32)
	B = base.I32_wrap_i64(K)
	h = base.I32_wrap_i64(x)
	if x&-4294967296 != 17179869184 {
		goto M
	}
N:
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if 25 < uint32((kh-65)&65535) {
		g = h
		f = B
		S = x
		L = K
		goto c
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if 25 < uint32((ki-97)&65535) {
		g = h
		f = B
		S = x
		L = K
		goto c
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if 25 < uint32((kj-97)&65535) {
		g = h
		f = B
		S = x
		L = K
		goto c
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if 25 < uint32((kk-97)&65535) {
		g = h
		f = B
		S = x
		L = K
		goto c
	}
	dm = i | 3
	dn = 4
	if uint32(dn) <= uint32(B) {
		goto O
	}
	bf = B
P:
	do = bf << 1
	bg = do - 2
	dp = 14
	if bg&dp == dp {
		goto Q
	}
	dq = 1
	bh = h
	bi = dm
	dr = (int32(uint32(bg)>>(uint(dq)%32)) + dq) & 7
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(kl)
	ds = 1
	dt = bi + ds
	du = bh + 2
	dv = dr - ds
	if dv != 0 {
		bh = du
		bi = dt
		dr = dv
		goto R
	}
	dw = du
	dx = dt
S:
	if 14 <= uint32(bg) {
		goto T
	}
U:
	dD = bf + base.B2i32(K != 4)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B - dD
	*(*int32)(unsafe.Add(a, uint32(E))) = h + dD<<1
	ck = *(*int64)(unsafe.Add(a, uint32(E)))
	jt = int64(uint64(ck) >> 32)
	g = base.I32_wrap_i64(ck)
	f = base.I32_wrap_i64(jt)
	S = ck
	L = jt
c:
	if L != 2 {
		goto V
	}
W:
	if uint32(f) < 2 {
		p = f
		goto a
	}
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if 25 < uint32((ku-65)&65535) {
		p = f
		goto a
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 25 < uint32((kv-65)&65535) {
		p = f
		goto a
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(kw)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(kx)
	dF = f - 2
	if uint32(dF) <= uint32(f) {
		goto X
	}
	dG = 0
Y:
	p = dG - base.B2i32(f != 2)
a:
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*uint16)(unsafe.Add(a, uint32(A)+8)) = uint16(kE)
	mA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(A))) = mA
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+17)) = uint16(dM)
	kF = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(kF)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(A)+19)) = uint8(dM)
n:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+212)))
	if kG != 0 {
		goto Z
	}
	m.StepsLeft = c - 1
	Fn7644(m, d+216, cm)
	a = m.M
	c = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+216)))
	if V == 0 {
		goto aa
	}
	if uint32(V) <= 6 {
		goto ab
	}
	jv = 0
ac:
	dN = base.I32_wrap_i64(jv)
	if dN != 0 {
		goto ad
	}
ae:
	if V != 0 {
		goto af
	}
ag:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+202)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bj = kN
	bk = kQ
	dO = 28277
	dP = kO
	bl = kP
	bm = 100
ah:
	kR = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+207)) = uint16(kR)
	*(*int64)(unsafe.Add(a, uint32(d)+199)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+196)) = uint16(dO)
	*(*uint8)(unsafe.Add(a, uint32(d)+198)) = uint8(bm)
	dQ = 255
	af = bm & dQ
	if bk&dQ != 0 {
		goto ai
	}
	if af != 0 {
		goto aj
	}
	dU = d + 198
ak:
	F = dU
al:
	if bl&255 != 0 {
		goto am
	}
	dW = F
an:
	ag = d + 196
	dX = dW - ag
	*(*uint8)(unsafe.Add(a, uint32(d)+209)) = uint8(dX)
	bo = 0
	kU = m.G0
	b = kU - 672
	m.G0 = b
	ah = dX & 255
	if ah == bo {
		aJ = bo
		goto f
	}
	ai = bo
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ag))))
	if kV == 45 {
		dZ = ai
		goto ap
	}
	dY = ai + 1
	if ah != dY {
		ai = dY
		goto ao
	}
	dZ = ah
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	d0 = 0
	bp = b + 316
	m.StepsLeft = c - 1
	Fn484(m, bp, b, d0)
	a = m.M
	c = m.StepsLeft
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	if d1 == 2 {
		aJ = d0
		goto f
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(b+334))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(b+337))))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+332)))
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+335)))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 25130576
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 25127352
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25203100
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	br = int32(uint32(bq) >> 8)
	if bq&255 != 128 {
		aF = bq
		aG = br
		goto g
	}
	d3 = 16
	G = k1 | kX<<(uint(d3)%32)
	O = k0 | kW<<(uint(d3)%32)
	if O != 6581877 {
		goto aq
	}
	d7 = 76
	d8 = 7238753
	if G&255 == 128 {
		aF = d7
		aG = d8
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+668)) = uint16(G)
	k4 = int32(uint32(G) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+670)) = uint8(k4)
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(d9)
	k5 = 23115
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(k5)
	ea = 8
	eb = (G<<(uint(ea)%32) | int32(uint32(G&65280)>>(uint(ea)%32))) & 65535
	if eb != 19290 {
		goto ar
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	ed = k6 - k7
as:
	if ed <= 0 {
		goto at
	}
	bt = d9
au:
	ee = bt + 43
	ef = ee * 3
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(eg)
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(eh)
	ei = eh | eg<<16
	aj = 8
	ej = 65535
	ek = (ei<<(uint(aj)%32) | int32(uint32(ei&65280)>>(uint(aj)%32))) & ej
	el = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	em = (el<<(uint(aj)%32) | int32(uint32(el)>>(uint(aj)%32))) & ej
	if ek != em {
		goto av
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	eo = k8 - k9
aw:
	if 0 < eo {
		goto ax
	}
	bu = ee
ay:
	ep = bu + 21
	eq = ep * 3
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(er)
	es = int32(*(*uint16)(unsafe.Add(a, uint32(eq)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(es)
	et = es | er<<16
	ak = 8
	eu = 65535
	ev = (et<<(uint(ak)%32) | int32(uint32(et&65280)>>(uint(ak)%32))) & eu
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	ex = (ew<<(uint(ak)%32) | int32(uint32(ew)>>(uint(ak)%32))) & eu
	if ev != ex {
		goto az
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	ez = la - lb
aA:
	if 0 < ez {
		goto aB
	}
	bv = ep
aC:
	eA = bv + 11
	eB = eA * 3
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(eC)
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(eB)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(eD)
	eE = eD | eC<<16
	al = 8
	eF = 65535
	eG = (eE<<(uint(al)%32) | int32(uint32(eE&65280)>>(uint(al)%32))) & eF
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	eI = (eH<<(uint(al)%32) | int32(uint32(eH)>>(uint(al)%32))) & eF
	if eG != eI {
		goto aD
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	eK = lc - ld
aE:
	if 0 < eK {
		goto aF
	}
	bw = eA
aG:
	eL = bw + 5
	eM = eL * 3
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(eN)
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(eO)
	eP = eO | eN<<16
	am = 8
	eQ = 65535
	eR = (eP<<(uint(am)%32) | int32(uint32(eP&65280)>>(uint(am)%32))) & eQ
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	eT = (eS<<(uint(am)%32) | int32(uint32(eS)>>(uint(am)%32))) & eQ
	if eR != eT {
		goto aH
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	eV = le - lf
aI:
	if 0 < eV {
		goto aJ
	}
	bx = eL
aK:
	eW = 3
	eX = bx + eW
	eY = eX * eW
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(eZ)
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eY)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(e0)
	e1 = e0 | eZ<<16
	an = 8
	e2 = 65535
	e3 = (e1<<(uint(an)%32) | int32(uint32(e1&65280)>>(uint(an)%32))) & e2
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	e5 = (e4<<(uint(an)%32) | int32(uint32(e4)>>(uint(an)%32))) & e2
	if e3 != e5 {
		goto aL
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	e7 = lg - lh
aM:
	if 0 < e7 {
		goto aN
	}
	by = eX
aO:
	e8 = by + 1
	e9 = e8 * 3
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(fa)
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(e9)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(fb)
	fc = fb | fa<<16
	ao = 8
	fd = 65535
	fe = (fc<<(uint(ao)%32) | int32(uint32(fc&65280)>>(uint(ao)%32))) & fd
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	fg = (ff<<(uint(ao)%32) | int32(uint32(ff)>>(uint(ao)%32))) & fd
	if fe != fg {
		goto aP
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	fi = li - lj
aQ:
	if 0 < fi {
		goto aR
	}
	bz = e8
aS:
	fj = bz + 1
	fk = fj * 3
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(fl)
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(fk)+uint32(_consts[39]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(fm)
	fn = fm | fl<<16
	ap = 8
	fo = 65535
	fp = (fn<<(uint(ap)%32) | int32(uint32(fn&65280)>>(uint(ap)%32))) & fo
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	fr = (fq<<(uint(ap)%32) | int32(uint32(fq)>>(uint(ap)%32))) & fo
	if fp != fr {
		goto aT
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	ft = lk - ll
aU:
	if 0 < ft {
		goto aV
	}
	bA = fj
aW:
	fu = bA * 3
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(fu)+uint32(_consts[39]))))
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(fv)
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	if lm^ln|(fv^lo) == 0 {
		goto aX
	}
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(fx)
	lq = 22093
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(lq)
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	fz = 8
	fA = fy<<(uint(fz)%32) | int32(uint32(fy)>>(uint(fz)%32))
	if fA&65535 != 19798 {
		goto aY
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	fC = lr - ls
aZ:
	if fC <= 0 {
		goto a0
	}
	bB = fx
a1:
	fD = bB | 5
	fE = fD * 3
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(fF)
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(fE)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(fG)
	fH = fG | fF<<16
	aq = 8
	fI = 65535
	fJ = (fH<<(uint(aq)%32) | int32(uint32(fH&65280)>>(uint(aq)%32))) & fI
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	fL = (fK<<(uint(aq)%32) | int32(uint32(fK)>>(uint(aq)%32))) & fI
	if fJ != fL {
		goto a2
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	fN = lt - lu
a3:
	if 0 < fN {
		goto a4
	}
	bC = fD
a5:
	fO = 3
	fP = bC + fO
	fQ = fP * fO
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(fR)
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(fQ)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(fS)
	fT = fS | fR<<16
	ar = 8
	fU = 65535
	fV = (fT<<(uint(ar)%32) | int32(uint32(fT&65280)>>(uint(ar)%32))) & fU
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	fX = (fW<<(uint(ar)%32) | int32(uint32(fW)>>(uint(ar)%32))) & fU
	if fV != fX {
		goto a6
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	fZ = lv - lw
a7:
	if 0 < fZ {
		goto a8
	}
	bD = fP
a9:
	f0 = bD + 1
	f1 = f0 * 3
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(f2)
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(f1)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(f3)
	f4 = f3 | f2<<16
	as = 8
	f5 = 65535
	f6 = (f4<<(uint(as)%32) | int32(uint32(f4&65280)>>(uint(as)%32))) & f5
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	f8 = (f7<<(uint(as)%32) | int32(uint32(f7)>>(uint(as)%32))) & f5
	if f6 != f8 {
		goto ba
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	ga = lx - ly
bb:
	if 0 < ga {
		goto bc
	}
	bE = f0
bd:
	gb = bE + 1
	gc = gb * 3
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(gd)
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(gc)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(ge)
	gf = ge | gd<<16
	at = 8
	gg = 65535
	gh = (gf<<(uint(at)%32) | int32(uint32(gf&65280)>>(uint(at)%32))) & gg
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	gj = (gi<<(uint(at)%32) | int32(uint32(gi)>>(uint(at)%32))) & gg
	if gh != gj {
		goto be
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	gl = lz - lA
bf:
	if 0 < gl {
		goto bg
	}
	bF = gb
bh:
	gm = bF * 3
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(gm)+uint32(_consts[41]))))
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(gn)
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	if lB^lC|(gn^lD) != 0 {
		aF = d7
		aG = d8
		goto g
	}
	gp = bF * 7
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[42]))))
	if lE != 128 {
		goto bi
	}
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 22688876)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	W = ac + aY
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = cq
	if W != 0 {
		goto bj
	}
	cr = 1
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = cr
	mx = *(*int64)(unsafe.Add(a, uint32(d)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = mx
	n = d + 196
	cs = 16
	C = d + cs
	aZ = 0
	jA = m.G0
	D = jA - cs
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(aZ)
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	aa = *(*int64)(unsafe.Add(a, uint32(C)))
	aW = int64(uint64(aa) >> 32)
	T = base.I32_wrap_i64(aW)
	N = base.I32_wrap_i64(aa)
	if aW != 2 {
		goto bl
	}
	if uint64(aa) < 8589934592 {
		goto j
	}
	X = 2
bm:
	a0 = aZ
bn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(N+a0))))
	if 26 <= uint32((jC-97)&255) {
		goto j
	}
	cv = a0 + 1
	if cv != X {
		a0 = cv
		goto bn
	}
	if X != 0 {
		goto bo
	}
bp:
	cw = X + base.B2i32(aW != 2)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = T - cw
	cA = cw
bq:
	*(*int32)(unsafe.Add(a, uint32(C))) = N + cA
	w = *(*int64)(unsafe.Add(a, uint32(C)))
	I = int64(uint64(w) >> 32)
	y = base.I32_wrap_i64(I)
	k = base.I32_wrap_i64(w)
	if w&-4294967296 != 17179869184 {
		goto br
	}
bs:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 25 < uint32((jG-65)&255) {
		l = k
		e = y
		R = w
		J = I
		goto d
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 25 < uint32((jH-97)&255) {
		l = k
		e = y
		R = w
		J = I
		goto d
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 25 < uint32((jI-97)&255) {
		l = k
		e = y
		R = w
		J = I
		goto d
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if 25 < uint32((jJ-97)&255) {
		l = k
		e = y
		R = w
		J = I
		goto d
	}
	cB = 4
	if uint32(cB) <= uint32(y) {
		goto bt
	}
	ad = y
bu:
	if ad != 0 {
		goto bv
	}
bw:
	cC = ad + base.B2i32(I != 4)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y - cC
	*(*int32)(unsafe.Add(a, uint32(C))) = k + cC
	cj = *(*int64)(unsafe.Add(a, uint32(C)))
	jq = int64(uint64(cj) >> 32)
	l = base.I32_wrap_i64(cj)
	e = base.I32_wrap_i64(jq)
	R = cj
	J = jq
d:
	if J != 2 {
		goto bx
	}
by:
	jK = base.B2i32(uint32(e) < 2)
	if uint32(e) < 2 {
		z = e
		goto b
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 25 < uint32((jL-65)&255) {
		z = e
		goto b
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 26 <= uint32((jM-65)&255) {
		z = e
		goto b
	}
	if uint32(e) < 2 {
		goto bz
	}
	cE = 2
bA:
	ae = cE
	cJ = 2
bB:
	if ae != 0 {
		goto bC
	}
bD:
	z = e - ae - base.B2i32(cJ != e)
b:
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(jR)
	my = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(n))) = my
	cK = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+17)) = uint16(cK)
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(jS)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(cK)
o:
	goto n
bj:
	cr = W
	goto bk
j:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	js = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = js
	*(*int64)(unsafe.Add(a, uint32(n))) = js
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	jr = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = jr
	*(*int64)(unsafe.Add(a, uint32(n))) = jr
	goto o
bE:
	if aW != 3 {
		goto bF
	}
bG:
	cx = 3
	if uint32(cx) <= uint32(T) {
		goto bH
	}
	Y = T
bI:
	a1 = aZ
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(N+a1))))
	if uint32((jE-97)&255) < 26 {
		goto bK
	}
	goto j
bl:
	if uint64(aa) < 12884901888 {
		goto p
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	if jB != 45 {
		goto bE
	}
	ct = 2
	if uint32(ct) <= uint32(T) {
		goto bL
	}
	cu = T
bM:
	X = cu
	goto bm
bL:
	cu = ct
	goto bM
bo:
	base.MemoryCopy(m, D, N, X)
	goto bp
bF:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	if jD != 45 {
		goto p
	}
	goto bG
bH:
	Y = cx
	goto bI
bN:
	if Y != 0 {
		goto bO
	}
bP:
	cz = Y + base.B2i32(17179869183 < uint64(aa))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = T - cz
	cA = cz
	goto bq
bK:
	cy = a1 + 1
	if cy != Y {
		a1 = cy
		goto bJ
	}
	goto bN
bO:
	base.MemoryCopy(m, D, N, Y)
	goto bP
br:
	if uint64(w) < 21474836480 {
		l = k
		e = y
		R = w
		J = I
		goto d
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if jF != 45 {
		l = k
		e = y
		R = w
		J = I
		goto d
	}
	goto bs
bt:
	ad = cB
	goto bu
bv:
	base.MemoryCopy(m, D|3, k, ad)
	goto bw
bQ:
	if J != 3 {
		goto bR
	}
bS:
	jO = base.B2i32(uint32(e) < 3)
	if uint32(e) < 3 {
		z = e
		goto b
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cF = 48
	cG = 255
	cH = 9
	if base.B2i32(uint32(cH) < uint32((jP-cF)&cG))|base.B2i32(uint32(cH) < uint32((cD-cF)&cG)) != 0 {
		z = e
		goto b
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32((jQ-48)&255) {
		z = e
		goto b
	}
	if uint32(e) < 3 {
		goto bT
	}
	cI = 3
bU:
	ae = cI
	cJ = 3
	goto bB
bx:
	if uint64(R) < 12884901888 {
		z = e
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if cD != 45 {
		goto bQ
	}
	goto by
bz:
	cE = e
	goto bA
bR:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if jN != 45 {
		z = e
		goto b
	}
	goto bS
bT:
	cI = e
	goto bU
bC:
	base.MemoryCopy(m, D|7, l, ae)
	goto bD
B:
	cL = W
	goto C
e:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ju
	*(*int64)(unsafe.Add(a, uint32(A))) = ju
	goto n
bV:
	if aX != 3 {
		goto bW
	}
bX:
	c4 = 3
	if uint32(c4) <= uint32(U) {
		goto bY
	}
	a9 = U
bZ:
	ba = a9 << 1
	bb = a2
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(bb+o))))
	if 26 <= uint32((j6-97)&65535) {
		goto e
	}
	c5 = bb + 2
	if ba != c5 {
		bb = c5
		goto b0
	}
	bc = ba - 2
	c6 = 14
	if bc&c6 == c6 {
		goto b1
	}
	c7 = 1
	bd = o
	be = i
	c8 = (int32(uint32(bc)>>(uint(c7)%32)) + c7) & 7
b2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(j7)
	c9 = 1
	da = be + c9
	db = bd + 2
	dc = c8 - c9
	if dc != 0 {
		bd = db
		be = da
		c8 = dc
		goto b2
	}
	dd = db
	de = da
b3:
	if 14 <= uint32(bc) {
		goto b4
	}
b5:
	dk = a9 + base.B2i32(17179869183 < uint64(ab))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U - dk
	dl = dk
	goto L
D:
	if uint64(ab) < 12884901888 {
		goto e
	}
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if jU != 45 {
		goto bV
	}
	cM = 2
	if uint32(cM) <= uint32(U) {
		goto b6
	}
	cN = U
b7:
	a3 = cN
	goto E
b6:
	cN = cM
	goto b7
G:
	cW = o
	cX = i
	goto I
J:
	q = cW
	r = cX
b8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(jX)
	cY = 2
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(q+cY))))
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(jY)
	cZ = 4
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+cZ))))
	*(*uint8)(unsafe.Add(a, uint32(r+cY))) = uint8(jZ)
	c0 = 6
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+c0))))
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(j0)
	c1 = 8
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+c1))))
	*(*uint8)(unsafe.Add(a, uint32(r+cZ))) = uint8(j1)
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(q+10))))
	*(*uint8)(unsafe.Add(a, uint32(r+5))) = uint8(j2)
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	*(*uint8)(unsafe.Add(a, uint32(r+c0))) = uint8(j3)
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(q+14))))
	*(*uint8)(unsafe.Add(a, uint32(r+7))) = uint8(j4)
	c2 = q + 16
	if c2 != o+a4 {
		q = c2
		r = r + c1
		goto b8
	}
	goto K
bW:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if j5 != 45 {
		goto e
	}
	goto bX
bY:
	a9 = c4
	goto bZ
b1:
	dd = o
	de = i
	goto b3
b4:
	s = dd
	t = de
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(j8)
	df = 2
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(s+df))))
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(j9)
	dg = 4
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(s+dg))))
	*(*uint8)(unsafe.Add(a, uint32(t+df))) = uint8(ka)
	dh = 6
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(s+dh))))
	*(*uint8)(unsafe.Add(a, uint32(t+3))) = uint8(kb)
	di = 8
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(s+di))))
	*(*uint8)(unsafe.Add(a, uint32(t+dg))) = uint8(kc)
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(s+10))))
	*(*uint8)(unsafe.Add(a, uint32(t+5))) = uint8(kd)
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(s+12))))
	*(*uint8)(unsafe.Add(a, uint32(t+dh))) = uint8(ke)
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(s+14))))
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(kf)
	dj = s + 16
	if dj != o+ba {
		s = dj
		t = t + di
		goto b9
	}
	goto b5
M:
	if uint64(x) < 21474836480 {
		g = h
		f = B
		S = x
		L = K
		goto c
	}
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if kg != 45 {
		g = h
		f = B
		S = x
		L = K
		goto c
	}
	goto N
O:
	bf = dn
	goto P
Q:
	dw = h
	dx = dm
	goto S
T:
	u = dw
	v = dx
ca:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(km)
	dy = 2
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(u+dy))))
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(kn)
	dz = 4
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(u+dz))))
	*(*uint8)(unsafe.Add(a, uint32(v+dy))) = uint8(ko)
	dA = 6
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(u+dA))))
	*(*uint8)(unsafe.Add(a, uint32(v+3))) = uint8(kp)
	dB = 8
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(u+dB))))
	*(*uint8)(unsafe.Add(a, uint32(v+dz))) = uint8(kq)
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(u+10))))
	*(*uint8)(unsafe.Add(a, uint32(v+5))) = uint8(kr)
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(u+12))))
	*(*uint8)(unsafe.Add(a, uint32(v+dA))) = uint8(ks)
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(u+14))))
	*(*uint8)(unsafe.Add(a, uint32(v+7))) = uint8(kt)
	dC = u + 16
	if dC != h+do {
		u = dC
		v = v + dB
		goto ca
	}
	goto U
cb:
	if L != 3 {
		goto cc
	}
	if uint32(f) < 3 {
		p = f
		goto a
	}
cd:
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	dH = 48
	dI = 65535
	dJ = 9
	if base.B2i32(uint32(dJ) < uint32((kz-dH)&dI))|base.B2i32(uint32(dJ) < uint32((dE-dH)&dI)) != 0 {
		p = f
		goto a
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kA-48)&65535) {
		p = f
		goto a
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(kB)
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(kC)
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(kD)
	dK = f - 3
	if uint32(dK) <= uint32(f) {
		goto ce
	}
	dL = 0
cf:
	p = dL - base.B2i32(f != 3)
	goto a
V:
	if uint64(S) < 12884901888 {
		p = f
		goto a
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if dE != 45 {
		goto cb
	}
	goto W
X:
	dG = dF
	goto Y
cc:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if ky != 45 {
		p = f
		goto a
	}
	if 2 < uint32(f) {
		goto cd
	}
	p = f
	goto a
ce:
	dL = dK
	goto cf
k:
	j = d + 40
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[4])))
	me = *(*int32)(unsafe.Add(a, uint32(md)+340))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	mf = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if i8 == mf {
		goto cg
	}
	jl = i8
ch:
	cg = jl + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cg
	if cg == 0 {
		goto ci
	}
	mq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	jm = mq + cg<<4
	*(*int32)(unsafe.Add(a, uint32(jm-8))) = me
	*(*int64)(unsafe.Add(a, uint32(jm-16))) = cl
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ch
	mr = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+204)) = uint8(mr)
	*(*int64)(unsafe.Add(a, uint32(d)+196)) = 0
	m.StepsLeft = c - 1
	jn = Fn5438(m, l0, j, d+196)
	a = m.M
	c = m.StepsLeft
	if jn == ch {
		ci = ch
		goto q
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ms-16))) = base.I64_extend_i32_u(jn) | -498216206336
	ci = 1
q:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25362088
	mt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	mu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mu
	jo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if co != jo {
		goto cj
	}
ck:
	m.G0 = d + 224
	m.StepsLeft = c
	return ci
aa:
	cl = -523986010112
	goto k
Z:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+205)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+204)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+203)))
	kK = *(*int32)(unsafe.Add(a, uint32(d)+199))
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+196)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+198)))
	bj = kH
	bk = kK
	dO = kL
	dP = kI
	bl = kJ
	bm = kM
	goto ah
ab:
	jv = 7 - base.I64_extend_i32_u(V)
	goto ac
ad:
	base.MemoryFill(m, d+196+V, int32(0), dN)
	goto ae
af:
	base.MemoryCopy(m, d+196, d+217, V)
	goto ag
ai:
	bn = d + 196
	if af != 0 {
		goto cl
	}
	dR = 2
cm:
	kS = 45
	*(*uint8)(unsafe.Add(a, uint32(bn+dR))) = uint8(kS)
	if af != 0 {
		goto cn
	}
	dS = 3
co:
	*(*int32)(unsafe.Add(a, uint32(dS+bn))) = bk
	if af != 0 {
		goto cp
	}
	dT = 7
cq:
	F = dT + bn
	goto al
cl:
	dR = 3
	goto cm
cn:
	dS = 4
	goto co
cp:
	dT = 8
	goto cq
aj:
	dU = d + 199
	goto ak
am:
	*(*uint8)(unsafe.Add(a, uint32(F)+3)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(bl)
	kT = 45
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(kT)
	if bj != 0 {
		goto cr
	}
	dV = F + 3
cs:
	dW = dV
	goto an
cr:
	dV = F + 4
	goto cs
f:
	m.G0 = b + 672
	switch aJ {
	case 0:
		cl = -523986010112
		goto k
	case 1:
		i7 = 1040
		goto r
	case 2:
		goto ct
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8592948
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i6 = 0
	if base.B2i32(d1 == i6)|base.B2i32(kY == i6) != 0 {
		aJ = b5
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, kZ)
	a = m.M
	c = m.StepsLeft
	aJ = b5
	goto f
g:
	ie = 316
	base.MemoryCopy(m, b+ie, b, ie)
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = 25203952
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = ig
	ih = 8
	aH = aF&255 | aG<<(uint(ih)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = aH
	ii = 16711935
	ij = base.I32_rotr(aH, int32(24)) & ii
	ik = aH & ii
	Q = ij | base.I32_rotr(ik, ih)
	if 1281977954 <= uint32(Q) {
		goto cu
	}
	bS = ig
cv:
	il = bS + 35
	im = *(*int32)(unsafe.Add(a, uint32(il<<2)+uint32(_consts[43])))
	in = 16711935
	if uint32(Q) < uint32(base.I32_rotr(im&in, int32(8))|base.I32_rotr(im, int32(24))&in) {
		goto cw
	}
	bT = il
cx:
	io = bT + 17
	ip = *(*int32)(unsafe.Add(a, uint32(io<<2)+uint32(_consts[43])))
	iq = 16711935
	if uint32(Q) < uint32(base.I32_rotr(ip&iq, int32(8))|base.I32_rotr(ip, int32(24))&iq) {
		goto cy
	}
	bU = io
cz:
	ir = bU + 9
	is = *(*int32)(unsafe.Add(a, uint32(ir<<2)+uint32(_consts[43])))
	it = 16711935
	if uint32(Q) < uint32(base.I32_rotr(is&it, int32(8))|base.I32_rotr(is, int32(24))&it) {
		goto cA
	}
	bV = ir
cB:
	iu = bV + 4
	iv = *(*int32)(unsafe.Add(a, uint32(iu<<2)+uint32(_consts[43])))
	iw = 16711935
	if uint32(Q) < uint32(base.I32_rotr(iv&iw, int32(8))|base.I32_rotr(iv, int32(24))&iw) {
		goto cC
	}
	bW = iu
cD:
	ix = 2
	iy = bW + ix
	iz = *(*int32)(unsafe.Add(a, uint32(iy<<(uint(ix)%32))+uint32(_consts[43])))
	iA = 16711935
	if uint32(Q) < uint32(base.I32_rotr(iz&iA, int32(8))|base.I32_rotr(iz, int32(24))&iA) {
		goto cE
	}
	bX = iy
cF:
	iB = bX + 1
	iC = *(*int32)(unsafe.Add(a, uint32(iB<<2)+uint32(_consts[43])))
	iD = 16711935
	if uint32(Q) < uint32(base.I32_rotr(iC&iD, int32(8))|base.I32_rotr(iC, int32(24))&iD) {
		goto cG
	}
	bY = iB
cH:
	iE = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(iE<<2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = bZ
	iF = 24
	aI = 16711935
	iG = 8
	iH = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if uint32(base.I32_rotr(iH&aI, iG)|base.I32_rotr(iH, iF)&aI) < uint32(base.I32_rotr(bZ, iF)&aI|base.I32_rotr(bZ&aI, iG)) {
		goto cI
	}
	iI = iE
cJ:
	l8 = *(*int32)(unsafe.Add(a, uint32(iI<<2)+uint32(_consts[43])))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if l8 != l9 {
		goto cK
	}
	i5 = 1
cL:
	m.StepsLeft = c - 1
	Fn517(m, b+316)
	a = m.M
	c = m.StepsLeft
	b5 = i5
	goto s
h:
	m.StepsLeft = c - 1
	Fn517(m, b)
	a = m.M
	c = m.StepsLeft
	b5 = 0
	goto s
l:
	if aE&255 != 128 {
		aF = aE
		aG = bR
		goto g
	}
	goto h
t:
	bQ = *(*int32)(unsafe.Add(a, uint32(id)+3))
	if bQ&255 == 128 {
		goto h
	}
	aE = bQ
	bR = int32(uint32(bQ) >> 8)
	goto l
u:
	*(*uint16)(unsafe.Add(a, uint32(b)+668)) = uint16(O)
	lF = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+670)) = uint8(lF)
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(gq)
	lG = 28524
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(lG)
	gr = 8
	gs = (O<<(uint(gr)%32) | int32(uint32(O&65280)>>(uint(gr)%32))) & 65535
	if gs != 27759 {
		goto cM
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	gu = lH - lI
cN:
	if gu <= 0 {
		goto cO
	}
	bG = gq
cP:
	gv = bG | 40
	gw = gv * 3
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(gx)
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(gw)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(gy)
	gz = gy | gx<<16
	au = 8
	gA = 65535
	gB = (gz<<(uint(au)%32) | int32(uint32(gz&65280)>>(uint(au)%32))) & gA
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	gD = (gC<<(uint(au)%32) | int32(uint32(gC)>>(uint(au)%32))) & gA
	if gB != gD {
		goto cQ
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	gF = lJ - lK
cR:
	if 0 < gF {
		goto cS
	}
	bH = gv
cT:
	gG = bH + 20
	gH = gG * 3
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(gI)
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(gH)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(gJ)
	gK = gJ | gI<<16
	av = 8
	gL = 65535
	gM = (gK<<(uint(av)%32) | int32(uint32(gK&65280)>>(uint(av)%32))) & gL
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	gO = (gN<<(uint(av)%32) | int32(uint32(gN)>>(uint(av)%32))) & gL
	if gM != gO {
		goto cU
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	gQ = lL - lM
cV:
	if 0 < gQ {
		goto cW
	}
	bI = gG
cX:
	gR = bI + 10
	gS = gR * 3
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(gT)
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gS)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(gU)
	gV = gU | gT<<16
	aw = 8
	gW = 65535
	gX = (gV<<(uint(aw)%32) | int32(uint32(gV&65280)>>(uint(aw)%32))) & gW
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	gZ = (gY<<(uint(aw)%32) | int32(uint32(gY)>>(uint(aw)%32))) & gW
	if gX != gZ {
		goto cY
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	g1 = lN - lO
cZ:
	if 0 < g1 {
		goto c0
	}
	bJ = gR
c1:
	g2 = bJ + 5
	g3 = g2 * 3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(g4)
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(g3)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(g5)
	g6 = g5 | g4<<16
	ax = 8
	g7 = 65535
	g8 = (g6<<(uint(ax)%32) | int32(uint32(g6&65280)>>(uint(ax)%32))) & g7
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	ha = (g9<<(uint(ax)%32) | int32(uint32(g9)>>(uint(ax)%32))) & g7
	if g8 != ha {
		goto c2
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	hc = lP - lQ
c3:
	if 0 < hc {
		goto c4
	}
	bK = g2
c5:
	hd = 3
	he = bK + hd
	hf = he * hd
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(hg)
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(hf)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(hh)
	hi = hh | hg<<16
	ay = 8
	hj = 65535
	hk = (hi<<(uint(ay)%32) | int32(uint32(hi&65280)>>(uint(ay)%32))) & hj
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	hm = (hl<<(uint(ay)%32) | int32(uint32(hl)>>(uint(ay)%32))) & hj
	if hk != hm {
		goto c6
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	ho = lR - lS
c7:
	if 0 < ho {
		goto c8
	}
	bL = he
c9:
	hp = bL + 1
	hq = hp * 3
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(hr)
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(hq)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(hs)
	ht = hs | hr<<16
	az = 8
	hu = 65535
	hv = (ht<<(uint(az)%32) | int32(uint32(ht&65280)>>(uint(az)%32))) & hu
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	hx = (hw<<(uint(az)%32) | int32(uint32(hw)>>(uint(az)%32))) & hu
	if hv != hx {
		goto da
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	hz = lT - lU
db:
	if 0 < hz {
		goto dc
	}
	bM = hp
dd:
	hA = bM + 1
	hB = hA * 3
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(hC)
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(hB)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(hD)
	hE = hD | hC<<16
	aA = 8
	hF = 65535
	hG = (hE<<(uint(aA)%32) | int32(uint32(hE&65280)>>(uint(aA)%32))) & hF
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	hI = (hH<<(uint(aA)%32) | int32(uint32(hH)>>(uint(aA)%32))) & hF
	if hG != hI {
		goto de
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	hK = lV - lW
df:
	if 0 < hK {
		goto dg
	}
	bN = hA
dh:
	hL = bN * 3
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(hM)
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(hL)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(hN)
	hO = hN | hM<<16
	aB = 8
	hP = 65535
	hQ = (hO<<(uint(aB)%32) | int32(uint32(hO&65280)>>(uint(aB)%32))) & hP
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	hS = (hR<<(uint(aB)%32) | int32(uint32(hR)>>(uint(aB)%32))) & hP
	if hQ != hS {
		goto di
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	hU = lX - lY
dj:
	if hU == 0 {
		goto dk
	}
	bO = 7046
	bP = 0
dl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hV = int32(uint32(bO) >> 1)
	hW = hV + bP
	hX = hW * 3
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(hY)
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(hX)+uint32(_consts[47]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(hZ)
	h0 = hZ | hY<<16
	aC = 8
	h1 = 65535
	h2 = (h0<<(uint(aC)%32) | int32(uint32(h0&65280)>>(uint(aC)%32))) & h1
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	h4 = (h3<<(uint(aC)%32) | int32(uint32(h3)>>(uint(aC)%32))) & h1
	if h2 != h4 {
		goto dm
	}
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	h6 = l2 - l3
dn:
	if 0 < h6 {
		goto do
	}
	aD = hW
dp:
	h7 = bO - hV
	if 1 < uint32(h7) {
		bO = h7
		bP = aD
		goto dl
	}
	h8 = aD * 3
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(h8)+uint32(_consts[47]))))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+668)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(h9)
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+670)))
	if l4^l5|(h9^l6) != 0 {
		goto h
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aD*7)+uint32(_consts[48])))
	if ia&255 != 128 {
		P = ia
		goto v
	}
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 22688876)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if G&255 == 128 {
		goto u
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+319)) = uint16(G)
	d4 = 16
	k2 = int32(uint32(G) >> (uint(d4) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+321))) = uint8(k2)
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(O)
	k3 = int32(uint32(O) >> (uint(d4) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(k3)
	m.StepsLeft = c - 1
	d5 = Fn474(m, 25127376, bp)
	a = m.M
	c = m.StepsLeft
	if d5&255 == 128 {
		goto dq
	}
	bs = d5
dr:
	aE = bs
	bR = int32(uint32(bs) >> 8)
	goto l
dq:
	m.StepsLeft = c - 1
	d6 = Fn474(m, 25203124, bp)
	a = m.M
	c = m.StepsLeft
	if d6&255 == 128 {
		goto u
	}
	bs = d6
	goto dr
ar:
	if 19290 < uint32(eb) {
		goto ds
	}
	ec = 1
dt:
	ed = ec
	goto as
ds:
	ec = -1
	goto dt
at:
	bt = 86
	goto au
av:
	if uint32(ek) < uint32(em) {
		goto du
	}
	en = 1
dv:
	eo = en
	goto aw
du:
	en = -1
	goto dv
ax:
	bu = bt
	goto ay
az:
	if uint32(ev) < uint32(ex) {
		goto dw
	}
	ey = 1
dx:
	ez = ey
	goto aA
dw:
	ey = -1
	goto dx
aB:
	bv = bu
	goto aC
aD:
	if uint32(eG) < uint32(eI) {
		goto dy
	}
	eJ = 1
dz:
	eK = eJ
	goto aE
dy:
	eJ = -1
	goto dz
aF:
	bw = bv
	goto aG
aH:
	if uint32(eR) < uint32(eT) {
		goto dA
	}
	eU = 1
dB:
	eV = eU
	goto aI
dA:
	eU = -1
	goto dB
aJ:
	bx = bw
	goto aK
aL:
	if uint32(e3) < uint32(e5) {
		goto dC
	}
	e6 = 1
dD:
	e7 = e6
	goto aM
dC:
	e6 = -1
	goto dD
aN:
	by = bx
	goto aO
aP:
	if uint32(fe) < uint32(fg) {
		goto dE
	}
	fh = 1
dF:
	fi = fh
	goto aQ
dE:
	fh = -1
	goto dF
aR:
	bz = by
	goto aS
aT:
	if uint32(fp) < uint32(fr) {
		goto dG
	}
	fs = 1
dH:
	ft = fs
	goto aU
dG:
	fs = -1
	goto dH
aV:
	bA = bz
	goto aW
aX:
	fw = bA * 7
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[49]))))
	if lp != 128 {
		goto dI
	}
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, 22688876)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	id = fw + 25129372
	goto t
aY:
	if 19798 < uint32(fA&65535) {
		goto dJ
	}
	fB = 1
dK:
	fC = fB
	goto aZ
dJ:
	fB = -1
	goto dK
a0:
	bB = 10
	goto a1
a2:
	if uint32(fJ) < uint32(fL) {
		goto dL
	}
	fM = 1
dM:
	fN = fM
	goto a3
dL:
	fM = -1
	goto dM
a4:
	bC = bB
	goto a5
a6:
	if uint32(fV) < uint32(fX) {
		goto dN
	}
	fY = 1
dO:
	fZ = fY
	goto a7
dN:
	fY = -1
	goto dO
a8:
	bD = bC
	goto a9
ba:
	if uint32(f6) < uint32(f8) {
		goto dP
	}
	f9 = 1
dQ:
	ga = f9
	goto bb
dP:
	f9 = -1
	goto dQ
bc:
	bE = bD
	goto bd
be:
	if uint32(gh) < uint32(gj) {
		goto dR
	}
	gk = 1
dS:
	gl = gk
	goto bf
dR:
	gk = -1
	goto dS
bg:
	bF = bE
	goto bh
bi:
	id = gp + 25202951
	goto t
cM:
	if 27759 < uint32(gs) {
		goto dT
	}
	gt = 1
dU:
	gu = gt
	goto cN
dT:
	gt = -1
	goto dU
cO:
	bG = 80
	goto cP
cQ:
	if uint32(gB) < uint32(gD) {
		goto dV
	}
	gE = 1
dW:
	gF = gE
	goto cR
dV:
	gE = -1
	goto dW
cS:
	bH = bG
	goto cT
cU:
	if uint32(gM) < uint32(gO) {
		goto dX
	}
	gP = 1
dY:
	gQ = gP
	goto cV
dX:
	gP = -1
	goto dY
cW:
	bI = bH
	goto cX
cY:
	if uint32(gX) < uint32(gZ) {
		goto dZ
	}
	g0 = 1
d0:
	g1 = g0
	goto cZ
dZ:
	g0 = -1
	goto d0
c0:
	bJ = bI
	goto c1
c2:
	if uint32(g8) < uint32(ha) {
		goto d1
	}
	hb = 1
d2:
	hc = hb
	goto c3
d1:
	hb = -1
	goto d2
c4:
	bK = bJ
	goto c5
c6:
	if uint32(hk) < uint32(hm) {
		goto d3
	}
	hn = 1
d4:
	ho = hn
	goto c7
d3:
	hn = -1
	goto d4
c8:
	bL = bK
	goto c9
da:
	if uint32(hv) < uint32(hx) {
		goto d5
	}
	hy = 1
d6:
	hz = hy
	goto db
d5:
	hy = -1
	goto d6
dc:
	bM = bL
	goto dd
de:
	if uint32(hG) < uint32(hI) {
		goto d7
	}
	hJ = 1
d8:
	hK = hJ
	goto df
d7:
	hJ = -1
	goto d8
dg:
	bN = bM
	goto dh
v:
	l7 = base.B2i32(P&255 == 128)
	if P&255 == 128 {
		goto h
	}
	if P&255 == 128 {
		goto d9
	}
	ib = int32(uint32(P) >> 8)
ea:
	if P&255 == 128 {
		goto eb
	}
	ic = ib
ec:
	aE = P
	bR = ic
	goto l
di:
	if uint32(hQ) < uint32(hS) {
		goto ed
	}
	hT = 1
ee:
	hU = hT
	goto dj
ed:
	hT = -1
	goto ee
dk:
	lZ = *(*int32)(unsafe.Add(a, uint32(bN*7)+uint32(_consts[50])))
	P = lZ
	goto v
dm:
	if uint32(h2) < uint32(h4) {
		goto ef
	}
	h5 = 1
eg:
	h6 = h5
	goto dn
ef:
	h5 = -1
	goto eg
do:
	aD = bP
	goto dp
d9:
	ib = br
	goto ea
eb:
	ic = br
	goto ec
cu:
	bS = 70
	goto cv
cw:
	bT = bS
	goto cx
cy:
	bU = bT
	goto cz
cA:
	bV = bU
	goto cB
cC:
	bW = bV
	goto cD
cE:
	bX = bW
	goto cF
cG:
	bY = bX
	goto cH
cI:
	iI = bY
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = aH
	iJ = 0
	H = base.I32_rotr(ik, int32(8)) | ij
	if 1315009122 <= uint32(H) {
		goto eh
	}
	b0 = iJ
ei:
	iK = b0 | 9
	iL = *(*int32)(unsafe.Add(a, uint32(iK<<2)+uint32(_consts[51])))
	iM = 16711935
	if uint32(H) < uint32(base.I32_rotr(iL&iM, int32(8))|base.I32_rotr(iL, int32(24))&iM) {
		goto ej
	}
	b1 = iK
ek:
	iN = b1 + 5
	iO = *(*int32)(unsafe.Add(a, uint32(iN<<2)+uint32(_consts[51])))
	iP = 16711935
	if uint32(H) < uint32(base.I32_rotr(iO&iP, int32(8))|base.I32_rotr(iO, int32(24))&iP) {
		goto el
	}
	b2 = iN
em:
	iQ = 2
	iR = b2 + iQ
	iS = *(*int32)(unsafe.Add(a, uint32(iR<<(uint(iQ)%32))+uint32(_consts[51])))
	iT = 16711935
	if uint32(H) < uint32(base.I32_rotr(iS&iT, int32(8))|base.I32_rotr(iS, int32(24))&iT) {
		goto en
	}
	b3 = iR
eo:
	iU = b3 + 1
	iV = *(*int32)(unsafe.Add(a, uint32(iU<<2)+uint32(_consts[51])))
	iW = 16711935
	if uint32(H) < uint32(base.I32_rotr(iV&iW, int32(8))|base.I32_rotr(iV, int32(24))&iW) {
		goto ep
	}
	b4 = iU
eq:
	iX = b4 + 1
	iY = *(*int32)(unsafe.Add(a, uint32(iX<<2)+uint32(_consts[51])))
	iZ = 16711935
	if uint32(H) < uint32(base.I32_rotr(iY&iZ, int32(8))|base.I32_rotr(iY, int32(24))&iZ) {
		goto er
	}
	i0 = iX
es:
	i1 = *(*int32)(unsafe.Add(a, uint32(i0<<2)+uint32(_consts[51])))
	i2 = 16711935
	i3 = base.I32_rotr(i1&i2, int32(8)) | base.I32_rotr(i1, int32(24))&i2
	if base.B2i32(uint32(H) < uint32(i3))-base.B2i32(uint32(i3) < uint32(H)) != 0 {
		goto et
	}
	i4 = 2
eu:
	i5 = i4
	goto cL
eh:
	b0 = 18
	goto ei
ej:
	b1 = b0
	goto ek
el:
	b2 = b1
	goto em
en:
	b3 = b2
	goto eo
ep:
	b4 = b3
	goto eq
er:
	i0 = b4
	goto es
et:
	i4 = iJ
	goto eu
r:
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[4])))
	mB = int64(*(*uint32)(unsafe.Add(a, uint32(mb+i7))))
	cl = mB | -489626271744
	goto k
ct:
	i7 = 1604
	goto r
ci:
	jp = 0
	mv = m.G0
	aV = mv - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = jp
	*(*int32)(unsafe.Add(a, uint32(aV))) = jp
	m.StepsLeft = c - 1
	mw = Fn10873(m, 8584077, aV)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = mw
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aK == d+64 {
		goto ev
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aL == 0 {
		goto ew
	}
	if uint32(aL) <= 67108863 {
		goto ex
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7&1 != 0 {
		goto ey
	}
	mg = 1
	*(*uint8)(unsafe.Add(a, uint32(b7)+74)) = uint8(mg)
	Z = 0
i:
	if Z == 0 {
		goto ez
	}
	mp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	jl = mp
	goto ch
m:
	b8 = aM << 4
	m.StepsLeft = c - 1
	aN = Fn1061(m, b8)
	a = m.M
	c = m.StepsLeft
	if d+64 == aK {
		goto eA
	}
	if aN == 0 {
		goto eB
	}
	cc = aK
	cd = aN
eC:
	mn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mn == 0 {
		goto eD
	}
	aT = cd
	aU = cc
eE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mE = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = mF
	jh = 16
	ji = aU + jh
	jj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ji) < uint32(jj+mo<<4) {
		aT = aT + jh
		aU = ji
		goto eE
	}
	jk = jj
eF:
	m.StepsLeft = c - 1
	Fn1062(m, jk)
	a = m.M
	c = m.StepsLeft
	ce = cd
w:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ce
	cf = 1
x:
	Z = cf
	goto i
ev:
	aM = 16
	goto m
ew:
	aM = 1
	goto m
ex:
	b6 = 1
	i9 = aL << 5
	aM = aL<<(uint(b6)%32) | base.B2i32(15 < uint32(b6<<(uint(0-base.I32_clz(i9-b6))%32)-i9))
	goto m
ey:
	m.StepsLeft = c - 1
	Fn6732(m, b7&-2)
	a = m.M
	c = m.StepsLeft
	Z = 0
	goto i
eA:
	if aN == 0 {
		goto eG
	}
	ca = aK
	aP = aN
eH:
	jc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jc == 0 {
		ce = aP
		goto w
	}
	aQ = aP
	aR = ca
eI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mC = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = mD
	jd = 16
	je = aR + jd
	if uint32(je) < uint32(ca+jc<<4) {
		aQ = aQ + jd
		aR = je
		goto eI
	}
	ce = aP
	goto w
eG:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b9&1 == 0 {
		goto eJ
	}
	aO = 0
	ja = b9 & -2
	mi = *(*int32)(unsafe.Add(a, uint32(ja)+112))
	m.StepsLeft = c - 1
	jb = Fn5610(m, mi, aO, b8, aO, ja)
	a = m.M
	c = m.StepsLeft
	if jb == aO {
		cf = aO
		goto x
	}
	mj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = mj
	aP = jb
	goto eH
eJ:
	mh = 1
	*(*uint8)(unsafe.Add(a, uint32(b9)+73)) = uint8(mh)
	Z = 0
	goto i
eB:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if cb&1 == 0 {
		goto eK
	}
	aS = 0
	jf = cb & -2
	ml = *(*int32)(unsafe.Add(a, uint32(jf)+112))
	m.StepsLeft = c - 1
	jg = Fn5610(m, ml, aS, b8, aS, jf)
	a = m.M
	c = m.StepsLeft
	if jg == aS {
		cf = aS
		goto x
	}
	mm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cc = mm
	cd = jg
	goto eC
eK:
	mk = 1
	*(*uint8)(unsafe.Add(a, uint32(cb)+73)) = uint8(mk)
	Z = 0
	goto i
eD:
	jk = cc
	goto eF
ez:
	ci = 0
	goto q
cj:
	m.StepsLeft = c - 1
	Fn1062(m, jo)
	a = m.M
	c = m.StepsLeft
	goto ck
}
func Fn9280(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, e, cY, cZ, f, c0, c1, g, c2, c3, h, c4, c5, i, c6 int32
	var c7, c8, c9, n, da, o, db, p, dc, dd, q, de, r, df, s, dg int32
	var dh, t, di, u, dj, v, dk, dl, w, dm, x, dn, y, do, dp, z int32
	var dq, A, dr, B, ds, dt, C, du, D, dv, E, dw, dx, F, dy, G int32
	var dz, H, dA, dB, I, dC, J, dD, K, dE, dF, L, dG, N, dH, O int32
	var dI, dJ, P, dK, Q, dL, R, dM, dN, S, dO, T, dP, U, dQ, dR int32
	var V, dS, W, dT, X, dU, dV, Y, dW, Z, dX, aa, dY, dZ, ab, d0 int32
	var ac, d1, ad, d2, d3, ae, d4, af, d5, ag, d6, d7, ah, d8, ai, d9 int32
	var aj, ea, eb, ak, ec, al, ed, am, ee, ef, an, eg, ao, eh, ap, ei int32
	var ej, aq, ek, ar, el, as, em, en, at, eo, au, ep, av, eq, er, aw int32
	var es, ax, et, ay, eu, ev, az, ew, aA, ex, aB, ey, ez, aC, eA, aD int32
	var eB, aE, eC, eD, aF, eE, aG, eF, aH, eG, eH, aI, eI, aJ, eJ, aK int32
	var eK, eL, aL, eM, aM, eN, aN, eO, eP, aO, eQ, aP, eR, aQ, eS, eT int32
	var aR, eU, aS, eV, aT, eW, eX, aU, eY, aV, eZ, aW, e0, e1, aX, e2 int32
	var aY, e3, aZ, e4, e5, a0, e6, a1, e7, a2, e8, e9, a3, fa, a4, fb int32
	var a5, fc, fd, a6, fe, a7, ff, a8, fg, fh, a9, fi, ba, fj, bb, fk int32
	var fl, bc, fm, bd, fn, be, fo, fp, bf, fq, bg, fr, bh, fs, ft, bi int32
	var fu, bj, fv, bk, fw, fx, bl, fy, bm, fz, bn, fA, fB, bo, fC, bp int32
	var fD, bq, fE, fF, br, fG, bs, fH, bt, fI, fJ, bu, fK, bv, fL, bw int32
	var fM, fN, bx, fO, by, fP, bz, fQ, fR, bA, fS, bB, fT, bC, fU, fV int32
	var bD, fW, bE, fX, bF, fY, fZ, bG, f0, bH, f1, bI, f2, f3, bJ, f4 int32
	var bK, f5, bL, f6, f7, bM, f8, bN, f9, bO, ga, gb, bP, gc, bQ, gd int32
	var bR, ge, gf, bS, gg, bT, gh, bU, gi, gj, bV, gk, bW, gl, bX, gm int32
	var gn, bY, gp, bZ, gq, b0, gr, gs, b1, gt, b2, gu, b3, gv, gw, b4 int32
	var gx, b5, gy, b6, gz, gA, b7, gB, b8, gC, b9, gD, gE, ca, gF, cb int32
	var gG, cc, gH, gI, cd, gJ, ce, gK, cf, gL, gM, cg, gN, ch, gO, ci int32
	var gP, gQ, cj, gR, ck, gS, cl, gT, gU, cm, gV, cn, gW, co, gX, gY int32
	var cp, gZ, cq, g0, cr, g1, g2, cs, g3, ct, g4, cu, g5, g6, cv, g7 int32
	var cw, g8, cx, g9, ha, cy, hb, cz, hc, cA, hd, he, cB, hf, cC, hg int32
	var cD, hh, hi, cE, hj, cF, hk, cG, hl, hm, cH, hn, cI, ho, cJ, hp int32
	var hq, cK, hr, cL, hs, cM, ht, hu, cN, hv, cO, hw, cP, hx, hy, cQ int32
	var hz, cR, hA, cS, hB, hC, cT, hD, cU, hE, cV, hF, c, j, cW, k int32
	var cX int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25869112
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if d == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if l != 0 {
			m.StepsLeft = b - 1
			Fn8591(m, l)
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(e)))
		cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
		m.StepsLeft = b - 1
		m.T0[cZ].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f != 0 {
		c0 = *(*int32)(unsafe.Add(a, uint32(f)))
		c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
		m.StepsLeft = b - 1
		m.T0[c1].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		c2 = *(*int32)(unsafe.Add(a, uint32(g)))
		c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
		m.StepsLeft = b - 1
		m.T0[c3].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h != 0 {
		c4 = *(*int32)(unsafe.Add(a, uint32(h)))
		c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
		m.StepsLeft = b - 1
		m.T0[c5].(func(*base.Module, int32))(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if i != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(i)))
		c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
		m.StepsLeft = b - 1
		m.T0[c7].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = 25837860
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))))
	if c8&4 == 0 {
	} else {
		c9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
		n = c9 - 4
		da = *(*int32)(unsafe.Add(a, uint32(n)))
		o = da - 1
		*(*int32)(unsafe.Add(a, uint32(n))) = o
		if o != 0 {
		} else {
			db = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
			p = db - 4
			if p == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57]))) = 25837860
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))))
	if dc&4 == 0 {
	} else {
		dd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
		q = dd - 4
		de = *(*int32)(unsafe.Add(a, uint32(q)))
		r = de - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			df = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
			s = df - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = 25837860
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))))
	if dg&4 == 0 {
	} else {
		dh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
		t = dh - 4
		di = *(*int32)(unsafe.Add(a, uint32(t)))
		u = di - 1
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if u != 0 {
		} else {
			dj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
			v = dj - 4
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63]))) = 25837860
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))))
	if dk&4 == 0 {
	} else {
		dl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
		w = dl - 4
		dm = *(*int32)(unsafe.Add(a, uint32(w)))
		x = dm - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			dn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
			y = dn - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = 25837860
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))))
	if do&4 == 0 {
	} else {
		dp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
		z = dp - 4
		dq = *(*int32)(unsafe.Add(a, uint32(z)))
		A = dq - 1
		*(*int32)(unsafe.Add(a, uint32(z))) = A
		if A != 0 {
		} else {
			dr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
			B = dr - 4
			if B == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, B)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69]))) = 25837860
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))))
	if ds&4 == 0 {
	} else {
		dt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
		C = dt - 4
		du = *(*int32)(unsafe.Add(a, uint32(C)))
		D = du - 1
		*(*int32)(unsafe.Add(a, uint32(C))) = D
		if D != 0 {
		} else {
			dv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
			E = dv - 4
			if E == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, E)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4088)) = 25837860
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4092)))
	if dw&4 == 0 {
	} else {
		dx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72])))
		F = dx - 4
		dy = *(*int32)(unsafe.Add(a, uint32(F)))
		G = dy - 1
		*(*int32)(unsafe.Add(a, uint32(F))) = G
		if G != 0 {
		} else {
			dz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72])))
			H = dz - 4
			if H == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, H)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4024)) = 25837860
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4028)))
	if dA&4 == 0 {
	} else {
		dB = *(*int32)(unsafe.Add(a, uint32(l0)+4040))
		I = dB - 4
		dC = *(*int32)(unsafe.Add(a, uint32(I)))
		J = dC - 1
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		if J != 0 {
		} else {
			dD = *(*int32)(unsafe.Add(a, uint32(l0)+4040))
			K = dD - 4
			if K == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, K)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3960)) = 25837860
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3964)))
	if dE&4 == 0 {
	} else {
		dF = *(*int32)(unsafe.Add(a, uint32(l0)+3976))
		L = dF - 4
		dG = *(*int32)(unsafe.Add(a, uint32(L)))
		N = dG - 1
		*(*int32)(unsafe.Add(a, uint32(L))) = N
		if N != 0 {
		} else {
			dH = *(*int32)(unsafe.Add(a, uint32(l0)+3976))
			O = dH - 4
			if O == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, O)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3896)) = 25837860
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3900)))
	if dI&4 == 0 {
	} else {
		dJ = *(*int32)(unsafe.Add(a, uint32(l0)+3912))
		P = dJ - 4
		dK = *(*int32)(unsafe.Add(a, uint32(P)))
		Q = dK - 1
		*(*int32)(unsafe.Add(a, uint32(P))) = Q
		if Q != 0 {
		} else {
			dL = *(*int32)(unsafe.Add(a, uint32(l0)+3912))
			R = dL - 4
			if R == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, R)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3832)) = 25837860
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3836)))
	if dM&4 == 0 {
	} else {
		dN = *(*int32)(unsafe.Add(a, uint32(l0)+3848))
		S = dN - 4
		dO = *(*int32)(unsafe.Add(a, uint32(S)))
		T = dO - 1
		*(*int32)(unsafe.Add(a, uint32(S))) = T
		if T != 0 {
		} else {
			dP = *(*int32)(unsafe.Add(a, uint32(l0)+3848))
			U = dP - 4
			if U == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, U)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3768)) = 25837860
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3772)))
	if dQ&4 == 0 {
	} else {
		dR = *(*int32)(unsafe.Add(a, uint32(l0)+3784))
		V = dR - 4
		dS = *(*int32)(unsafe.Add(a, uint32(V)))
		W = dS - 1
		*(*int32)(unsafe.Add(a, uint32(V))) = W
		if W != 0 {
		} else {
			dT = *(*int32)(unsafe.Add(a, uint32(l0)+3784))
			X = dT - 4
			if X == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, X)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3704)) = 25837860
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3708)))
	if dU&4 == 0 {
	} else {
		dV = *(*int32)(unsafe.Add(a, uint32(l0)+3720))
		Y = dV - 4
		dW = *(*int32)(unsafe.Add(a, uint32(Y)))
		Z = dW - 1
		*(*int32)(unsafe.Add(a, uint32(Y))) = Z
		if Z != 0 {
		} else {
			dX = *(*int32)(unsafe.Add(a, uint32(l0)+3720))
			aa = dX - 4
			if aa == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aa)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3640)) = 25837860
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3644)))
	if dY&4 == 0 {
	} else {
		dZ = *(*int32)(unsafe.Add(a, uint32(l0)+3656))
		ab = dZ - 4
		d0 = *(*int32)(unsafe.Add(a, uint32(ab)))
		ac = d0 - 1
		*(*int32)(unsafe.Add(a, uint32(ab))) = ac
		if ac != 0 {
		} else {
			d1 = *(*int32)(unsafe.Add(a, uint32(l0)+3656))
			ad = d1 - 4
			if ad == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ad)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3576)) = 25837860
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3580)))
	if d2&4 == 0 {
	} else {
		d3 = *(*int32)(unsafe.Add(a, uint32(l0)+3592))
		ae = d3 - 4
		d4 = *(*int32)(unsafe.Add(a, uint32(ae)))
		af = d4 - 1
		*(*int32)(unsafe.Add(a, uint32(ae))) = af
		if af != 0 {
		} else {
			d5 = *(*int32)(unsafe.Add(a, uint32(l0)+3592))
			ag = d5 - 4
			if ag == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ag)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3512)) = 25837860
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3516)))
	if d6&4 == 0 {
	} else {
		d7 = *(*int32)(unsafe.Add(a, uint32(l0)+3528))
		ah = d7 - 4
		d8 = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = d8 - 1
		*(*int32)(unsafe.Add(a, uint32(ah))) = ai
		if ai != 0 {
		} else {
			d9 = *(*int32)(unsafe.Add(a, uint32(l0)+3528))
			aj = d9 - 4
			if aj == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aj)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3448)) = 25837860
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3452)))
	if ea&4 == 0 {
	} else {
		eb = *(*int32)(unsafe.Add(a, uint32(l0)+3464))
		ak = eb - 4
		ec = *(*int32)(unsafe.Add(a, uint32(ak)))
		al = ec - 1
		*(*int32)(unsafe.Add(a, uint32(ak))) = al
		if al != 0 {
		} else {
			ed = *(*int32)(unsafe.Add(a, uint32(l0)+3464))
			am = ed - 4
			if am == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, am)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3384)) = 25837860
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3388)))
	if ee&4 == 0 {
	} else {
		ef = *(*int32)(unsafe.Add(a, uint32(l0)+3400))
		an = ef - 4
		eg = *(*int32)(unsafe.Add(a, uint32(an)))
		ao = eg - 1
		*(*int32)(unsafe.Add(a, uint32(an))) = ao
		if ao != 0 {
		} else {
			eh = *(*int32)(unsafe.Add(a, uint32(l0)+3400))
			ap = eh - 4
			if ap == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ap)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3320)) = 25837860
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3324)))
	if ei&4 == 0 {
	} else {
		ej = *(*int32)(unsafe.Add(a, uint32(l0)+3336))
		aq = ej - 4
		ek = *(*int32)(unsafe.Add(a, uint32(aq)))
		ar = ek - 1
		*(*int32)(unsafe.Add(a, uint32(aq))) = ar
		if ar != 0 {
		} else {
			el = *(*int32)(unsafe.Add(a, uint32(l0)+3336))
			as = el - 4
			if as == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, as)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3256)) = 25837860
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3260)))
	if em&4 == 0 {
	} else {
		en = *(*int32)(unsafe.Add(a, uint32(l0)+3272))
		at = en - 4
		eo = *(*int32)(unsafe.Add(a, uint32(at)))
		au = eo - 1
		*(*int32)(unsafe.Add(a, uint32(at))) = au
		if au != 0 {
		} else {
			ep = *(*int32)(unsafe.Add(a, uint32(l0)+3272))
			av = ep - 4
			if av == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, av)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3192)) = 25837860
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3196)))
	if eq&4 == 0 {
	} else {
		er = *(*int32)(unsafe.Add(a, uint32(l0)+3208))
		aw = er - 4
		es = *(*int32)(unsafe.Add(a, uint32(aw)))
		ax = es - 1
		*(*int32)(unsafe.Add(a, uint32(aw))) = ax
		if ax != 0 {
		} else {
			et = *(*int32)(unsafe.Add(a, uint32(l0)+3208))
			ay = et - 4
			if ay == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ay)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3128)) = 25837860
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3132)))
	if eu&4 == 0 {
	} else {
		ev = *(*int32)(unsafe.Add(a, uint32(l0)+3144))
		az = ev - 4
		ew = *(*int32)(unsafe.Add(a, uint32(az)))
		aA = ew - 1
		*(*int32)(unsafe.Add(a, uint32(az))) = aA
		if aA != 0 {
		} else {
			ex = *(*int32)(unsafe.Add(a, uint32(l0)+3144))
			aB = ex - 4
			if aB == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aB)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3064)) = 25837860
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3068)))
	if ey&4 == 0 {
	} else {
		ez = *(*int32)(unsafe.Add(a, uint32(l0)+3080))
		aC = ez - 4
		eA = *(*int32)(unsafe.Add(a, uint32(aC)))
		aD = eA - 1
		*(*int32)(unsafe.Add(a, uint32(aC))) = aD
		if aD != 0 {
		} else {
			eB = *(*int32)(unsafe.Add(a, uint32(l0)+3080))
			aE = eB - 4
			if aE == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aE)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+3000)) = 25837860
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3004)))
	if eC&4 == 0 {
	} else {
		eD = *(*int32)(unsafe.Add(a, uint32(l0)+3016))
		aF = eD - 4
		eE = *(*int32)(unsafe.Add(a, uint32(aF)))
		aG = eE - 1
		*(*int32)(unsafe.Add(a, uint32(aF))) = aG
		if aG != 0 {
		} else {
			eF = *(*int32)(unsafe.Add(a, uint32(l0)+3016))
			aH = eF - 4
			if aH == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aH)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2936)) = 25837860
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2940)))
	if eG&4 == 0 {
	} else {
		eH = *(*int32)(unsafe.Add(a, uint32(l0)+2952))
		aI = eH - 4
		eI = *(*int32)(unsafe.Add(a, uint32(aI)))
		aJ = eI - 1
		*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
		if aJ != 0 {
		} else {
			eJ = *(*int32)(unsafe.Add(a, uint32(l0)+2952))
			aK = eJ - 4
			if aK == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aK)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2872)) = 25837860
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2876)))
	if eK&4 == 0 {
	} else {
		eL = *(*int32)(unsafe.Add(a, uint32(l0)+2888))
		aL = eL - 4
		eM = *(*int32)(unsafe.Add(a, uint32(aL)))
		aM = eM - 1
		*(*int32)(unsafe.Add(a, uint32(aL))) = aM
		if aM != 0 {
		} else {
			eN = *(*int32)(unsafe.Add(a, uint32(l0)+2888))
			aN = eN - 4
			if aN == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aN)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2808)) = 25837860
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2812)))
	if eO&4 == 0 {
	} else {
		eP = *(*int32)(unsafe.Add(a, uint32(l0)+2824))
		aO = eP - 4
		eQ = *(*int32)(unsafe.Add(a, uint32(aO)))
		aP = eQ - 1
		*(*int32)(unsafe.Add(a, uint32(aO))) = aP
		if aP != 0 {
		} else {
			eR = *(*int32)(unsafe.Add(a, uint32(l0)+2824))
			aQ = eR - 4
			if aQ == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aQ)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2744)) = 25837860
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2748)))
	if eS&4 == 0 {
	} else {
		eT = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
		aR = eT - 4
		eU = *(*int32)(unsafe.Add(a, uint32(aR)))
		aS = eU - 1
		*(*int32)(unsafe.Add(a, uint32(aR))) = aS
		if aS != 0 {
		} else {
			eV = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
			aT = eV - 4
			if aT == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aT)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2680)) = 25837860
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2684)))
	if eW&4 == 0 {
	} else {
		eX = *(*int32)(unsafe.Add(a, uint32(l0)+2696))
		aU = eX - 4
		eY = *(*int32)(unsafe.Add(a, uint32(aU)))
		aV = eY - 1
		*(*int32)(unsafe.Add(a, uint32(aU))) = aV
		if aV != 0 {
		} else {
			eZ = *(*int32)(unsafe.Add(a, uint32(l0)+2696))
			aW = eZ - 4
			if aW == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aW)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2616)) = 25837860
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2620)))
	if e0&4 == 0 {
	} else {
		e1 = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
		aX = e1 - 4
		e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
		aY = e2 - 1
		*(*int32)(unsafe.Add(a, uint32(aX))) = aY
		if aY != 0 {
		} else {
			e3 = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
			aZ = e3 - 4
			if aZ == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aZ)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2552)) = 25837860
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2556)))
	if e4&4 == 0 {
	} else {
		e5 = *(*int32)(unsafe.Add(a, uint32(l0)+2568))
		a0 = e5 - 4
		e6 = *(*int32)(unsafe.Add(a, uint32(a0)))
		a1 = e6 - 1
		*(*int32)(unsafe.Add(a, uint32(a0))) = a1
		if a1 != 0 {
		} else {
			e7 = *(*int32)(unsafe.Add(a, uint32(l0)+2568))
			a2 = e7 - 4
			if a2 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a2)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2488)) = 25837860
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2492)))
	if e8&4 == 0 {
	} else {
		e9 = *(*int32)(unsafe.Add(a, uint32(l0)+2504))
		a3 = e9 - 4
		fa = *(*int32)(unsafe.Add(a, uint32(a3)))
		a4 = fa - 1
		*(*int32)(unsafe.Add(a, uint32(a3))) = a4
		if a4 != 0 {
		} else {
			fb = *(*int32)(unsafe.Add(a, uint32(l0)+2504))
			a5 = fb - 4
			if a5 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a5)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2424)) = 25837860
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2428)))
	if fc&4 == 0 {
	} else {
		fd = *(*int32)(unsafe.Add(a, uint32(l0)+2440))
		a6 = fd - 4
		fe = *(*int32)(unsafe.Add(a, uint32(a6)))
		a7 = fe - 1
		*(*int32)(unsafe.Add(a, uint32(a6))) = a7
		if a7 != 0 {
		} else {
			ff = *(*int32)(unsafe.Add(a, uint32(l0)+2440))
			a8 = ff - 4
			if a8 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a8)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2360)) = 25837860
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2364)))
	if fg&4 == 0 {
	} else {
		fh = *(*int32)(unsafe.Add(a, uint32(l0)+2376))
		a9 = fh - 4
		fi = *(*int32)(unsafe.Add(a, uint32(a9)))
		ba = fi - 1
		*(*int32)(unsafe.Add(a, uint32(a9))) = ba
		if ba != 0 {
		} else {
			fj = *(*int32)(unsafe.Add(a, uint32(l0)+2376))
			bb = fj - 4
			if bb == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bb)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2296)) = 25837860
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2300)))
	if fk&4 == 0 {
	} else {
		fl = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
		bc = fl - 4
		fm = *(*int32)(unsafe.Add(a, uint32(bc)))
		bd = fm - 1
		*(*int32)(unsafe.Add(a, uint32(bc))) = bd
		if bd != 0 {
		} else {
			fn = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
			be = fn - 4
			if be == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, be)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = 25837860
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2236)))
	if fo&4 == 0 {
	} else {
		fp = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
		bf = fp - 4
		fq = *(*int32)(unsafe.Add(a, uint32(bf)))
		bg = fq - 1
		*(*int32)(unsafe.Add(a, uint32(bf))) = bg
		if bg != 0 {
		} else {
			fr = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
			bh = fr - 4
			if bh == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bh)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2168)) = 25837860
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2172)))
	if fs&4 == 0 {
	} else {
		ft = *(*int32)(unsafe.Add(a, uint32(l0)+2184))
		bi = ft - 4
		fu = *(*int32)(unsafe.Add(a, uint32(bi)))
		bj = fu - 1
		*(*int32)(unsafe.Add(a, uint32(bi))) = bj
		if bj != 0 {
		} else {
			fv = *(*int32)(unsafe.Add(a, uint32(l0)+2184))
			bk = fv - 4
			if bk == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bk)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = 25837860
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2108)))
	if fw&4 == 0 {
	} else {
		fx = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
		bl = fx - 4
		fy = *(*int32)(unsafe.Add(a, uint32(bl)))
		bm = fy - 1
		*(*int32)(unsafe.Add(a, uint32(bl))) = bm
		if bm != 0 {
		} else {
			fz = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
			bn = fz - 4
			if bn == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bn)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = 25837860
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2044)))
	if fA&4 == 0 {
	} else {
		fB = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
		bo = fB - 4
		fC = *(*int32)(unsafe.Add(a, uint32(bo)))
		bp = fC - 1
		*(*int32)(unsafe.Add(a, uint32(bo))) = bp
		if bp != 0 {
		} else {
			fD = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
			bq = fD - 4
			if bq == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bq)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1976)) = 25837860
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1980)))
	if fE&4 == 0 {
	} else {
		fF = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
		br = fF - 4
		fG = *(*int32)(unsafe.Add(a, uint32(br)))
		bs = fG - 1
		*(*int32)(unsafe.Add(a, uint32(br))) = bs
		if bs != 0 {
		} else {
			fH = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
			bt = fH - 4
			if bt == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bt)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1912)) = 25837860
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1916)))
	if fI&4 == 0 {
	} else {
		fJ = *(*int32)(unsafe.Add(a, uint32(l0)+1928))
		bu = fJ - 4
		fK = *(*int32)(unsafe.Add(a, uint32(bu)))
		bv = fK - 1
		*(*int32)(unsafe.Add(a, uint32(bu))) = bv
		if bv != 0 {
		} else {
			fL = *(*int32)(unsafe.Add(a, uint32(l0)+1928))
			bw = fL - 4
			if bw == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bw)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1848)) = 25837860
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1852)))
	if fM&4 == 0 {
	} else {
		fN = *(*int32)(unsafe.Add(a, uint32(l0)+1864))
		bx = fN - 4
		fO = *(*int32)(unsafe.Add(a, uint32(bx)))
		by = fO - 1
		*(*int32)(unsafe.Add(a, uint32(bx))) = by
		if by != 0 {
		} else {
			fP = *(*int32)(unsafe.Add(a, uint32(l0)+1864))
			bz = fP - 4
			if bz == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bz)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1784)) = 25837860
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1788)))
	if fQ&4 == 0 {
	} else {
		fR = *(*int32)(unsafe.Add(a, uint32(l0)+1800))
		bA = fR - 4
		fS = *(*int32)(unsafe.Add(a, uint32(bA)))
		bB = fS - 1
		*(*int32)(unsafe.Add(a, uint32(bA))) = bB
		if bB != 0 {
		} else {
			fT = *(*int32)(unsafe.Add(a, uint32(l0)+1800))
			bC = fT - 4
			if bC == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bC)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1720)) = 25837860
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1724)))
	if fU&4 == 0 {
	} else {
		fV = *(*int32)(unsafe.Add(a, uint32(l0)+1736))
		bD = fV - 4
		fW = *(*int32)(unsafe.Add(a, uint32(bD)))
		bE = fW - 1
		*(*int32)(unsafe.Add(a, uint32(bD))) = bE
		if bE != 0 {
		} else {
			fX = *(*int32)(unsafe.Add(a, uint32(l0)+1736))
			bF = fX - 4
			if bF == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bF)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1656)) = 25837860
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1660)))
	if fY&4 == 0 {
	} else {
		fZ = *(*int32)(unsafe.Add(a, uint32(l0)+1672))
		bG = fZ - 4
		f0 = *(*int32)(unsafe.Add(a, uint32(bG)))
		bH = f0 - 1
		*(*int32)(unsafe.Add(a, uint32(bG))) = bH
		if bH != 0 {
		} else {
			f1 = *(*int32)(unsafe.Add(a, uint32(l0)+1672))
			bI = f1 - 4
			if bI == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bI)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = 25837860
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1596)))
	if f2&4 == 0 {
	} else {
		f3 = *(*int32)(unsafe.Add(a, uint32(l0)+1608))
		bJ = f3 - 4
		f4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bK = f4 - 1
		*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
		if bK != 0 {
		} else {
			f5 = *(*int32)(unsafe.Add(a, uint32(l0)+1608))
			bL = f5 - 4
			if bL == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bL)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1528)) = 25837860
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1532)))
	if f6&4 == 0 {
	} else {
		f7 = *(*int32)(unsafe.Add(a, uint32(l0)+1544))
		bM = f7 - 4
		f8 = *(*int32)(unsafe.Add(a, uint32(bM)))
		bN = f8 - 1
		*(*int32)(unsafe.Add(a, uint32(bM))) = bN
		if bN != 0 {
		} else {
			f9 = *(*int32)(unsafe.Add(a, uint32(l0)+1544))
			bO = f9 - 4
			if bO == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bO)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1464)) = 25837860
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1468)))
	if ga&4 == 0 {
	} else {
		gb = *(*int32)(unsafe.Add(a, uint32(l0)+1480))
		bP = gb - 4
		gc = *(*int32)(unsafe.Add(a, uint32(bP)))
		bQ = gc - 1
		*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
		if bQ != 0 {
		} else {
			gd = *(*int32)(unsafe.Add(a, uint32(l0)+1480))
			bR = gd - 4
			if bR == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bR)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = 25837860
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1404)))
	if ge&4 == 0 {
	} else {
		gf = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
		bS = gf - 4
		gg = *(*int32)(unsafe.Add(a, uint32(bS)))
		bT = gg - 1
		*(*int32)(unsafe.Add(a, uint32(bS))) = bT
		if bT != 0 {
		} else {
			gh = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
			bU = gh - 4
			if bU == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bU)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1336)) = 25837860
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1340)))
	if gi&4 == 0 {
	} else {
		gj = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
		bV = gj - 4
		gk = *(*int32)(unsafe.Add(a, uint32(bV)))
		bW = gk - 1
		*(*int32)(unsafe.Add(a, uint32(bV))) = bW
		if bW != 0 {
		} else {
			gl = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
			bX = gl - 4
			if bX == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, bX)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1272)) = 25837860
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1276)))
	if gm&4 == 0 {
	} else {
		gn = *(*int32)(unsafe.Add(a, uint32(l0)+1288))
		bY = gn - 4
		gp = *(*int32)(unsafe.Add(a, uint32(bY)))
		bZ = gp - 1
		*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
		if bZ != 0 {
		} else {
			gq = *(*int32)(unsafe.Add(a, uint32(l0)+1288))
			b0 = gq - 4
			if b0 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, b0)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1208)) = 25837860
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1212)))
	if gr&4 == 0 {
	} else {
		gs = *(*int32)(unsafe.Add(a, uint32(l0)+1224))
		b1 = gs - 4
		gt = *(*int32)(unsafe.Add(a, uint32(b1)))
		b2 = gt - 1
		*(*int32)(unsafe.Add(a, uint32(b1))) = b2
		if b2 != 0 {
		} else {
			gu = *(*int32)(unsafe.Add(a, uint32(l0)+1224))
			b3 = gu - 4
			if b3 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, b3)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1144)) = 25837860
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1148)))
	if gv&4 == 0 {
	} else {
		gw = *(*int32)(unsafe.Add(a, uint32(l0)+1160))
		b4 = gw - 4
		gx = *(*int32)(unsafe.Add(a, uint32(b4)))
		b5 = gx - 1
		*(*int32)(unsafe.Add(a, uint32(b4))) = b5
		if b5 != 0 {
		} else {
			gy = *(*int32)(unsafe.Add(a, uint32(l0)+1160))
			b6 = gy - 4
			if b6 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, b6)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1080)) = 25837860
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1084)))
	if gz&4 == 0 {
	} else {
		gA = *(*int32)(unsafe.Add(a, uint32(l0)+1096))
		b7 = gA - 4
		gB = *(*int32)(unsafe.Add(a, uint32(b7)))
		b8 = gB - 1
		*(*int32)(unsafe.Add(a, uint32(b7))) = b8
		if b8 != 0 {
		} else {
			gC = *(*int32)(unsafe.Add(a, uint32(l0)+1096))
			b9 = gC - 4
			if b9 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, b9)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1016)) = 25837860
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1020)))
	if gD&4 == 0 {
	} else {
		gE = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
		ca = gE - 4
		gF = *(*int32)(unsafe.Add(a, uint32(ca)))
		cb = gF - 1
		*(*int32)(unsafe.Add(a, uint32(ca))) = cb
		if cb != 0 {
		} else {
			gG = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
			cc = gG - 4
			if cc == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cc)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = 25837860
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+956)))
	if gH&4 == 0 {
	} else {
		gI = *(*int32)(unsafe.Add(a, uint32(l0)+968))
		cd = gI - 4
		gJ = *(*int32)(unsafe.Add(a, uint32(cd)))
		ce = gJ - 1
		*(*int32)(unsafe.Add(a, uint32(cd))) = ce
		if ce != 0 {
		} else {
			gK = *(*int32)(unsafe.Add(a, uint32(l0)+968))
			cf = gK - 4
			if cf == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cf)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+888)) = 25837860
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+892)))
	if gL&4 == 0 {
	} else {
		gM = *(*int32)(unsafe.Add(a, uint32(l0)+904))
		cg = gM - 4
		gN = *(*int32)(unsafe.Add(a, uint32(cg)))
		ch = gN - 1
		*(*int32)(unsafe.Add(a, uint32(cg))) = ch
		if ch != 0 {
		} else {
			gO = *(*int32)(unsafe.Add(a, uint32(l0)+904))
			ci = gO - 4
			if ci == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ci)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = 25837860
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+828)))
	if gP&4 == 0 {
	} else {
		gQ = *(*int32)(unsafe.Add(a, uint32(l0)+840))
		cj = gQ - 4
		gR = *(*int32)(unsafe.Add(a, uint32(cj)))
		ck = gR - 1
		*(*int32)(unsafe.Add(a, uint32(cj))) = ck
		if ck != 0 {
		} else {
			gS = *(*int32)(unsafe.Add(a, uint32(l0)+840))
			cl = gS - 4
			if cl == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cl)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = 25837860
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if gT&4 == 0 {
	} else {
		gU = *(*int32)(unsafe.Add(a, uint32(l0)+776))
		cm = gU - 4
		gV = *(*int32)(unsafe.Add(a, uint32(cm)))
		cn = gV - 1
		*(*int32)(unsafe.Add(a, uint32(cm))) = cn
		if cn != 0 {
		} else {
			gW = *(*int32)(unsafe.Add(a, uint32(l0)+776))
			co = gW - 4
			if co == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, co)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = 25837860
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+700)))
	if gX&4 == 0 {
	} else {
		gY = *(*int32)(unsafe.Add(a, uint32(l0)+712))
		cp = gY - 4
		gZ = *(*int32)(unsafe.Add(a, uint32(cp)))
		cq = gZ - 1
		*(*int32)(unsafe.Add(a, uint32(cp))) = cq
		if cq != 0 {
		} else {
			g0 = *(*int32)(unsafe.Add(a, uint32(l0)+712))
			cr = g0 - 4
			if cr == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cr)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = 25837860
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+636)))
	if g1&4 == 0 {
	} else {
		g2 = *(*int32)(unsafe.Add(a, uint32(l0)+648))
		cs = g2 - 4
		g3 = *(*int32)(unsafe.Add(a, uint32(cs)))
		ct = g3 - 1
		*(*int32)(unsafe.Add(a, uint32(cs))) = ct
		if ct != 0 {
		} else {
			g4 = *(*int32)(unsafe.Add(a, uint32(l0)+648))
			cu = g4 - 4
			if cu == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cu)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = 25837860
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+572)))
	if g5&4 == 0 {
	} else {
		g6 = *(*int32)(unsafe.Add(a, uint32(l0)+584))
		cv = g6 - 4
		g7 = *(*int32)(unsafe.Add(a, uint32(cv)))
		cw = g7 - 1
		*(*int32)(unsafe.Add(a, uint32(cv))) = cw
		if cw != 0 {
		} else {
			g8 = *(*int32)(unsafe.Add(a, uint32(l0)+584))
			cx = g8 - 4
			if cx == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cx)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = 25837860
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+508)))
	if g9&4 == 0 {
	} else {
		ha = *(*int32)(unsafe.Add(a, uint32(l0)+520))
		cy = ha - 4
		hb = *(*int32)(unsafe.Add(a, uint32(cy)))
		cz = hb - 1
		*(*int32)(unsafe.Add(a, uint32(cy))) = cz
		if cz != 0 {
		} else {
			hc = *(*int32)(unsafe.Add(a, uint32(l0)+520))
			cA = hc - 4
			if cA == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cA)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = 25837860
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+444)))
	if hd&4 == 0 {
	} else {
		he = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		cB = he - 4
		hf = *(*int32)(unsafe.Add(a, uint32(cB)))
		cC = hf - 1
		*(*int32)(unsafe.Add(a, uint32(cB))) = cC
		if cC != 0 {
		} else {
			hg = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			cD = hg - 4
			if cD == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cD)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = 25837860
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if hh&4 == 0 {
	} else {
		hi = *(*int32)(unsafe.Add(a, uint32(l0)+392))
		cE = hi - 4
		hj = *(*int32)(unsafe.Add(a, uint32(cE)))
		cF = hj - 1
		*(*int32)(unsafe.Add(a, uint32(cE))) = cF
		if cF != 0 {
		} else {
			hk = *(*int32)(unsafe.Add(a, uint32(l0)+392))
			cG = hk - 4
			if cG == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cG)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 25837860
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+316)))
	if hl&4 == 0 {
	} else {
		hm = *(*int32)(unsafe.Add(a, uint32(l0)+328))
		cH = hm - 4
		hn = *(*int32)(unsafe.Add(a, uint32(cH)))
		cI = hn - 1
		*(*int32)(unsafe.Add(a, uint32(cH))) = cI
		if cI != 0 {
		} else {
			ho = *(*int32)(unsafe.Add(a, uint32(l0)+328))
			cJ = ho - 4
			if cJ == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cJ)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 25837860
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+252)))
	if hp&4 == 0 {
	} else {
		hq = *(*int32)(unsafe.Add(a, uint32(l0)+264))
		cK = hq - 4
		hr = *(*int32)(unsafe.Add(a, uint32(cK)))
		cL = hr - 1
		*(*int32)(unsafe.Add(a, uint32(cK))) = cL
		if cL != 0 {
		} else {
			hs = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			cM = hs - 4
			if cM == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cM)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 25837860
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if ht&4 == 0 {
	} else {
		hu = *(*int32)(unsafe.Add(a, uint32(l0)+200))
		cN = hu - 4
		hv = *(*int32)(unsafe.Add(a, uint32(cN)))
		cO = hv - 1
		*(*int32)(unsafe.Add(a, uint32(cN))) = cO
		if cO != 0 {
		} else {
			hw = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			cP = hw - 4
			if cP == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cP)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 25837860
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if hx&4 == 0 {
	} else {
		hy = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		cQ = hy - 4
		hz = *(*int32)(unsafe.Add(a, uint32(cQ)))
		cR = hz - 1
		*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
		if cR != 0 {
		} else {
			hA = *(*int32)(unsafe.Add(a, uint32(l0)+136))
			cS = hA - 4
			if cS == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cS)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 25837860
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if hB&4 == 0 {
	} else {
		hC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		cT = hC - 4
		hD = *(*int32)(unsafe.Add(a, uint32(cT)))
		cU = hD - 1
		*(*int32)(unsafe.Add(a, uint32(cT))) = cU
		if cU != 0 {
		} else {
			hE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			cV = hE - 4
			if cV == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, cV)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if hF != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)+8))
			cW = 0
			if base.B2i32(j == cW)|base.B2i32(j == 25542640) == cW {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(c)+4))
			cX = 0
			if base.B2i32(k == cX)|base.B2i32(k == 25542640) == cX {
				m.StepsLeft = b - 1
				Fn1062(m, k)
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
	m.StepsLeft = b
	return l0
}
func Fn10464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bY, ff, d, fg, fh, bZ, b0, b1, b2, b3, b4, g, h, ai, b5, fi int32
	var Q, fj, i, R, b6, b7, b8, aj, au, l, fk, av, b9, ca, cb, aw int32
	var cc, cd, S, fl, ce, cf, cg, ch, ci, cj, fm, ck, cl, cm, ax, j int32
	var cn, co, fn, cp, fo, fp, cq, cr, f, fq, ay, T, fr, cs, ct, fs int32
	var ft, fu, cu, fv, cv, fw, cw, fx, cx, cy, cz, cA, fy, cB, cC, cD int32
	var cE, cF, cG, U, cH, cI, az, aA, cJ, cK, cL, cM, fz, cN, fA, fB int32
	var cO, cP, cQ, fC, cR, cS, fD, cT, ak, cU, cV, cW, fE, cX, al, fF int32
	var V, fG, am, cY, fH, cZ, c0, aB, fI, aC, c1, c2, c3, an, ao, fJ int32
	var c4, c5, c6, W, c7, X, fK, c8, aD, aE, fL, c9, fM, fN, e, aF int32
	var fO, fP, ap, da, db, aG, Y, dc, aH, aI, dd, aq, fQ, de, aJ, df int32
	var fR, ar, fS, dg, dh, aK, di, dj, dk, dl, aL, fT, dm, dn, do, dp int32
	var aM, aN, aO, aP, n, k, fU, dq, aQ, aR, fV, dr, fW, fX, aS, fY int32
	var Z, ds, aa, fZ, dt, aT, aU, f0, du, f1, f2, ab, aV, dv, aW, dw int32
	var ac, f3, dx, aX, aY, f4, dy, f5, f6, ad, aZ, dz, a0, dA, c, as int32
	var dB, at, o, f7, dC, a1, a2, f8, dD, f9, ga, dE, p, gb, dF, a3 int32
	var a4, gc, dG, gd, ge, dH, q, gf, dI, a5, a6, gg, dJ, gh, gi, dK int32
	var r, gj, dL, a7, a8, gk, dM, gl, gm, dN, s, gn, dO, a9, ba, gp int32
	var dP, gq, gr, dQ, t, gs, dR, bb, bc, gt, dS, gu, gv, dT, u, gw int32
	var dU, bd, be, gx, dV, gy, gz, dW, v, gA, dX, bf, bg, gB, dY, gC int32
	var gD, dZ, w, gE, d0, bh, bi, gF, d1, gG, gH, d2, x, gI, d3, bj int32
	var bk, gJ, d4, gK, gL, d5, y, gM, d6, bl, bm, gN, d7, gO, gP, d8 int32
	var z, gQ, d9, bn, bo, gR, ea, gS, gT, eb, A, gU, ec, bp, bq, gV int32
	var ed, gW, gX, ee, B, gY, ef, br, bs, gZ, eg, g0, g1, eh, C, g2 int32
	var ei, bt, bu, g3, ej, g4, g5, ek, D, g6, el, bv, bw, g7, em, g8 int32
	var E, g9, en, bx, by, ha, eo, hb, hc, ep, F, hd, eq, bz, bA, he int32
	var er, hf, hg, es, G, hh, et, bB, bC, hi, eu, hj, hk, ev, H, hl int32
	var ew, bD, bE, hm, ex, hn, ho, ey, I, hp, ez, bF, bG, hq, eA, hr int32
	var hs, eB, J, ht, eC, bH, bI, hu, eD, hv, hw, eE, K, hx, eF, bJ int32
	var bK, hy, eG, hz, hA, eH, L, hB, eI, bL, bM, hC, eJ, hD, hE, eK int32
	var N, hF, eL, bN, bO, hG, eM, hH, hI, eN, O, hJ, eO, bP, bQ, hK int32
	var eP, hL, hM, bR, eQ, hN, eR, eS, eT, ae, eU, af, hO, eV, bS, bT int32
	var hP, eW, hQ, hR, eX, P, hS, eY, bU, bV, hT, eZ, hU, hV, hW, hX int32
	var e0, hY, e1, hZ, e2, ag, e3, ah, h0, e4, bW, bX, h1, e5, h2, h3 int32
	var h4, e6, h5, e7, h6, e8, h7, h8, e9, h9, fa, ia, fb, ib, ic, fc int32
	var id, fd, ie, fe int32
	var ig int64
	_, _, _, _, _ = fn, fo, fs, fz, fE
	bY = 0
	ff = m.G0
	d = ff - 352
	m.G0 = d
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if fg&1 != 0 {
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fh {
		goto b
	}
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+292)) = uint16(bZ)
	b0 = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = b0
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = b0
	b1 = l1 + 23
	b2 = l1 + 5
	b3 = d + 166
	b4 = d + 48 | 8
	g = bY
	h = bY
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	b5 = ai >> 5
	if g < 0 {
		goto aA
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai < 0 {
		goto aB
	}
	i = b5
aC:
	if g < i {
		goto aD
	}
	R = i
aE:
	if R < i {
		goto aF
	}
	b6 = i
aG:
	b7 = 0
	if b7 <= R {
		goto aH
	}
	b8 = b7
aI:
	aj = i - R
	au = b8
	l = i
aJ:
	fk = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ai&2 != 0 {
		goto aK
	}
	av = fk
aL:
	b9 = l - au
	if aj < b9 {
		goto aM
	}
	ca = b9
aN:
	cb = 0
	if cb <= aj {
		goto aO
	}
	aw = cb
aP:
	if aw <= 0 {
		goto d
	}
	cc = 1
	cd = aw << (uint(cc) % 32)
	S = au << (uint(cc) % 32)
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(S+av))))
	if fl != 59 {
		goto aR
	}
	if S == -2 {
		goto d
	}
	cg = S >> 1
	ch = 0
	ci = cg
	cj = cg
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 25837860
	fm = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(fm)
	ck = 0
	if g < l {
		goto aT
	}
	cl = l
aU:
	cm = 0
	if cm <= g {
		goto aV
	}
	ax = cm
aW:
	j = cj - g
	cn = l - ax
	if j < cn {
		goto aX
	}
	co = cn
aY:
	fn = base.B2i32(j < 0)
	if j < 0 {
		goto aZ
	}
	cp = co
a0:
	m.StepsLeft = b - 1
	fo = Fn8759(m, d+160, ck, ck, av, ax, cp)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(d)+168))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+164)))
	cr = base.I32_extend16_s(cq)
	if cr < 0 {
		goto a1
	}
	f = cr >> 5
a2:
	if f <= 0 {
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if cq&2 != 0 {
		goto a3
	}
	ay = fq
a4:
	T = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(T+ay))))
	if fr != 61 {
		goto a6
	}
	if T != -2 {
		goto a7
	}
m:
	ct = 0
	m.StepsLeft = b - 1
	fs = Fn8750(m, d+288, d+160, ct)
	a = m.M
	b = m.StepsLeft
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if ft&4 == ct {
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)+240))
	cu = fu - 4
	fv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = fv - 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if cv != 0 {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+240))
	cw = fw - 4
	if cw == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
e:
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(fx)
	*(*int64)(unsafe.Add(a, uint32(d)+236)) = 0
a8:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+292)))
	al = base.I32_extend16_s(cX)
	fF = *(*int32)(unsafe.Add(a, uint32(d)+304))
	if cX&2 != 0 {
		goto a9
	}
	V = fF
ba:
	if V == 0 {
		an = 1
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if al < 0 {
		goto bb
	}
	am = al >> 5
bc:
	cY = 32
	fH = base.I32_div_s(am-cY, cY)
	if am <= 0 {
		an = 1
		goto n
	}
	cZ = 1
	c0 = 0
	aB = V
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	aC = fI + c0*37
	c1 = aB + (fH<<(uint(cZ)%32) + 2)
	if uint32(c1) < uint32(V+am<<(uint(cZ)%32)) {
		c0 = aC
		aB = c1
		goto bd
	}
	c2 = 1
	if uint32(aC) <= uint32(c2) {
		goto be
	}
	c3 = aC
bf:
	an = c3
n:
	if h != 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	c6 = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		e = c6
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
f:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 25837860
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+164)))
	if h3&4 == 0 {
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+176))
	e6 = h4 - 4
	h5 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = h5 - 1
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	if e7 != 0 {
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+176))
	e8 = h6 - 4
	if e8 == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, e8)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 25837860
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if h7&4 == 0 {
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+240))
	e9 = h8 - 4
	h9 = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = h9 - 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	if fa != 0 {
		goto g
	}
	ia = *(*int32)(unsafe.Add(a, uint32(d)+240))
	fb = ia - 4
	if fb == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, fb)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 25837860
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d)+292)))
	if ib&4 == 0 {
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d)+304))
	fc = ic - 4
	id = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = id - 1
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	if fd != 0 {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)+304))
	fe = ie - 4
	if fe == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, fe)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 352
	m.StepsLeft = b
	return
bh:
	ag = as
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == 0 {
		goto p
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	e4 = h0 - 1
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = e4
	if e4 != 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bW != 0 {
		goto bj
	}
	bX = ah
bk:
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bW != 0 {
		goto bl
	}
	e5 = 4
bm:
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+e5)))
	m.StepsLeft = b - 1
	m.T0[h2].(func(*base.Module, int32))(m, bX)
	a = m.M
	b = m.StepsLeft
p:
	if ag != 25542640 {
		goto bn
	}
bo:
	if e3 != 0 {
		ag = e3
		goto bi
	}
	goto c
aA:
	fi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai < 0 {
		goto bp
	}
	Q = b5
bq:
	aj = Q
	au = Q >> 31 & Q
	l = Q
	goto aJ
bp:
	Q = fi
	goto bq
aB:
	i = fj
	goto aC
aD:
	R = g
	goto aE
aF:
	b6 = R
	goto aG
aH:
	b8 = b6
	goto aI
aK:
	av = l2 + 6
	goto aL
d:
	ch = 1
	ci = -1
	cj = l
	goto aS
aM:
	ca = aj
	goto aN
aO:
	aw = ca
	goto aP
aR:
	ce = 2
	cf = cd - ce
	if cf != 0 {
		cd = cf
		S = S + ce
		goto aQ
	}
	goto d
aT:
	cl = g
	goto aU
aV:
	ax = cl
	goto aW
aX:
	co = j
	goto aY
aZ:
	cp = 0
	goto a0
a7:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+292)))
	if cx&1 != 0 {
		goto br
	}
	cz = cx
bs:
	cA = 0
	fy = *(*int32)(unsafe.Add(a, uint32(d)+296))
	cB = base.I32_extend16_s(cz)
	if cB < cA {
		goto bt
	}
	cC = cB >> 5
bu:
	cD = 1
	cE = T >> (uint(cD) % 32)
	cF = cE + cD
	if cF < f {
		goto bv
	}
	cG = f
bw:
	if -1 <= cE {
		goto bx
	}
	U = 0
by:
	if U < f {
		goto bz
	}
	cH = f
bA:
	cI = 0
	if cI <= U {
		goto bB
	}
	az = cI
bC:
	aA = f - U
	cJ = f - az
	if aA < cJ {
		goto bD
	}
	cK = cJ
bE:
	cL = 0
	if cL <= aA {
		goto bF
	}
	cM = cL
bG:
	m.StepsLeft = b - 1
	fz = Fn8759(m, d+288, cA, cC, ay, az, cM)
	a = m.M
	b = m.StepsLeft
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+228)))
	if cN&1 != 0 {
		goto bH
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)+232))
	cO = base.I32_extend16_s(cN)
	if cO < 0 {
		goto bI
	}
	cP = cO >> 5
bJ:
	cQ = cP
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+176))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+164)))
	if cR&2 != 0 {
		goto bL
	}
	cS = fC
bM:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+168))
	cT = base.I32_extend16_s(cR)
	if cT < 0 {
		goto bN
	}
	ak = cT >> 5
bO:
	cU = ak >> 31 & ak
	cV = ak - cU
	if 0 < cV {
		goto bP
	}
	cW = cV
bQ:
	m.StepsLeft = b - 1
	fE = Fn8759(m, d+224, 0, cQ, cS, cU, cW)
	a = m.M
	b = m.StepsLeft
	goto a8
a1:
	f = fp
	goto a2
a3:
	ay = b3
	goto a4
a6:
	cs = T + 2
	if f<<1 != cs {
		T = cs
		goto a5
	}
	goto m
br:
	cy = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+292)) = uint16(cy)
	cz = cy
	goto bs
bt:
	cC = fy
	goto bu
bv:
	cG = cF
	goto bw
bx:
	U = cG
	goto by
bz:
	cH = U
	goto bA
bB:
	az = cH
	goto bC
bD:
	cK = aA
	goto bE
bF:
	cM = cK
	goto bG
bH:
	fA = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(fA)
	cQ = 0
	goto bK
bI:
	cP = fB
	goto bJ
bL:
	cS = b3
	goto bM
bN:
	ak = fD
	goto bO
bP:
	cW = 1
	goto bQ
a9:
	V = d + 294
	goto ba
bb:
	am = fG
	goto bc
be:
	c3 = c2
	goto bf
q:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+228)))
	if dB&1 != 0 {
		goto bR
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d)+232))
	bR = base.I32_extend16_s(dB)
	if bR < 0 {
		goto bS
	}
	eQ = bR >> 5
bT:
	if eQ == 0 {
		goto r
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d)+240))
	if bR&2 != 0 {
		goto bU
	}
	eR = hN
bV:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if 127 < uint32(eS) {
		goto r
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(eS)+uint32(_consts[73]))))
	if eT != -1 {
		goto bW
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	ae = as
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		goto s
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eV = hO - 1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = eV
	if eV != 0 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bS != 0 {
		goto bY
	}
	bT = af
bZ:
	hP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bS != 0 {
		goto b0
	}
	eW = 4
b1:
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+eW)))
	m.StepsLeft = b - 1
	m.T0[hQ].(func(*base.Module, int32))(m, bT)
	a = m.M
	b = m.StepsLeft
s:
	if ae != 25542640 {
		goto b2
	}
b3:
	if eU != 0 {
		ae = eU
		goto bX
	}
	goto f
o:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(fO)
	ig = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ig
	fP = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if al < aF {
		goto b4
	}
	ap = al >> 5
b5:
	da = ap & (ap >> 31)
	db = ap - da
	if j < db {
		goto b6
	}
	aG = db
b7:
	if j < 0 {
		goto b8
	}
	Y = aG
b9:
	if 92 < Y {
		goto t
	}
	if 0 < Y {
		goto ca
	}
cb:
	if 91 < uint32(Y) {
		goto t
	}
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+b4))) = uint8(fR)
t:
	ar = 8637602
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch fS {
	case 0:
		aM = ar
		aN = ar
		aO = ar
		goto h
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
ce:
	fN = *(*int32)(unsafe.Add(a, uint32(ao)))
	c = fN
	as = h
	goto q
cf:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	W = h
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c8 = fK - 1
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = c8
	if c8 != 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aD != 0 {
		goto ch
	}
	aE = X
ci:
	fL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aD != 0 {
		goto cj
	}
	c9 = 4
ck:
	fM = *(*int32)(unsafe.Add(a, uint32(fL+c9)))
	m.StepsLeft = b - 1
	m.T0[fM].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
u:
	if W != 25542640 {
		goto cl
	}
cm:
	if c7 != 0 {
		W = c7
		goto cg
	}
	goto f
bg:
	ao = h
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if fJ == an {
		goto ce
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if c4 != 0 {
		ao = c4
		goto cn
	}
	m.StepsLeft = b - 1
	c5 = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto cf
	}
	e = c5
	goto o
ch:
	aE = aD
	goto ci
cj:
	c9 = 12
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto cm
b4:
	ap = fP
	goto b5
b6:
	aG = j
	goto b7
b8:
	Y = aF
	goto b9
ca:
	dc = 1
	aH = V + da<<(uint(dc)%32)
	aI = b4
	dd = aG + dc
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if uint32(aq) <= 127 {
		goto cp
	}
cq:
	de = 0
cr:
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(de)
	aJ = 1
	df = dd - aJ
	if aJ < df {
		aH = aH + 2
		aI = aI + aJ
		dd = df
		goto co
	}
	goto cb
cp:
	fQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>3)&8188)+uint32(_consts[76])))
	if int32(uint32(fQ)>>(uint(aq)%32))&1 != 0 {
		de = aq
		goto cr
	}
	goto cq
h:
	m.StepsLeft = b - 1
	aP = Fn8485(m, d+12, aM, aN, aO, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	m.StepsLeft = b - 1
	n = Fn10465(m, aP, l4)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == k {
		goto cs
	}
	if k == 0 {
		goto v
	}
	fU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dq = fU - 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dq
	if dq != 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aQ != 0 {
		goto ct
	}
	aR = k
cu:
	fV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aQ != 0 {
		goto cv
	}
	dr = 4
cw:
	fW = *(*int32)(unsafe.Add(a, uint32(fV+dr)))
	m.StepsLeft = b - 1
	m.T0[fW].(func(*base.Module, int32))(m, aR)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n == 0 {
		goto cx
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fX + 1
	aS = n
w:
	fY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fY {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 25543456
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if f6 != 2 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ad == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dz = 0
	if base.B2i32(aZ == dz)|base.B2i32(aZ == 25542640) == dz {
		goto cz
	}
cA:
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dA = 0
	if base.B2i32(a0 == dA)|base.B2i32(a0 == 25542640) == dA {
		goto cB
	}
cC:
	if ad == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
i:
	c = aS
	as = e
	goto q
x:
	aM = b2
	aN = dp
	aO = do
	goto h
cd:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	di = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if di == 0 {
		aM = b2
		aN = b1
		aO = ar
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if dj != 0 {
		goto cD
	}
	dk = 8637602
	dl = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if dl != 0 {
		goto cE
	}
	aL = dk
cF:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if fT == 64 {
		goto cG
	}
	dm = aL
cH:
	dn = dm
cI:
	do = dn + di
	dp = b1
	goto x
cc:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if dg != 0 {
		goto cJ
	}
	dh = 8637602
cK:
	do = dh
	dp = l1 + 14
	goto x
cJ:
	dh = l1 + 19 + dg
	goto cK
cD:
	dn = dj
	goto cI
cE:
	aL = dl
	goto cF
cG:
	dm = dk
	goto cH
cs:
	aS = k
	goto w
ct:
	aR = aQ
	goto cu
cv:
	dr = 12
	goto cw
cx:
	aS = 0
	goto w
cy:
	if h != 0 {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 25543456
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if f2 != 2 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ab == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dv = 0
	if base.B2i32(aV == dv)|base.B2i32(aV == 25542640) == dv {
		goto cN
	}
cO:
	aW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dw = 0
	if base.B2i32(aW == dw)|base.B2i32(aW == 25542640) == dw {
		goto cP
	}
cQ:
	if ab == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
j:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac == 0 {
		goto y
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dx = f3 - 1
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dx
	if dx != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if aX != 0 {
		goto cR
	}
	aY = ac
cS:
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX != 0 {
		goto cT
	}
	dy = 4
cU:
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+dy)))
	m.StepsLeft = b - 1
	m.T0[f5].(func(*base.Module, int32))(m, aY)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
cL:
	Z = h
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dt = fZ - 1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dt
	if dt != 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aT != 0 {
		goto cW
	}
	aU = aa
cX:
	f0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aT != 0 {
		goto cY
	}
	du = 4
cZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+du)))
	m.StepsLeft = b - 1
	m.T0[f1].(func(*base.Module, int32))(m, aU)
	a = m.M
	b = m.StepsLeft
z:
	if Z != 25542640 {
		goto c0
	}
c1:
	if ds != 0 {
		Z = ds
		goto cV
	}
	goto cM
cW:
	aU = aT
	goto cX
cY:
	du = 12
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto c1
cN:
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto cQ
cR:
	aY = aX
	goto cS
cT:
	dy = 12
	goto cU
cz:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto cC
a:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 25837860
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+164)))
	if hW&4 == 0 {
		goto k
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)+176))
	e0 = hX - 4
	hY = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = hY - 1
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	if e1 != 0 {
		goto k
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+176))
	e2 = hZ - 4
	if e2 == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, e2)
	a = m.M
	b = m.StepsLeft
k:
	if ch == 0 {
		g = ci + 1
		h = as
		goto az
	}
	goto bh
l:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hV + 1
	goto a
bR:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if l3 == 0 {
		goto c2
	}
	E = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if c == E {
		goto A
	}
	if E == 0 {
		goto B
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	en = g9 - 1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = en
	if en != 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bx != 0 {
		goto c3
	}
	by = E
c4:
	ha = *(*int32)(unsafe.Add(a, uint32(by)))
	if bx != 0 {
		goto c5
	}
	eo = 4
c6:
	hb = *(*int32)(unsafe.Add(a, uint32(ha+eo)))
	m.StepsLeft = b - 1
	m.T0[hb].(func(*base.Module, int32))(m, by)
	a = m.M
	b = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = c
	if c == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hc + 1
A:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	F = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	if c == F {
		goto C
	}
	if F == 0 {
		goto D
	}
	hd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eq = hd - 1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eq
	if eq != 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bz != 0 {
		goto c7
	}
	bA = F
c8:
	he = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bz != 0 {
		goto c9
	}
	er = 4
da:
	hf = *(*int32)(unsafe.Add(a, uint32(he+er)))
	m.StepsLeft = b - 1
	m.T0[hf].(func(*base.Module, int32))(m, bA)
	a = m.M
	b = m.StepsLeft
D:
	*(*int32)(unsafe.Add(a, uint32(ep)+20)) = c
	if c == 0 {
		goto C
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hg + 1
C:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	G = *(*int32)(unsafe.Add(a, uint32(es)+24))
	if c == G {
		goto E
	}
	if G == 0 {
		goto F
	}
	hh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	et = hh - 1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = et
	if et != 0 {
		goto F
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bB != 0 {
		goto db
	}
	bC = G
dc:
	hi = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bB != 0 {
		goto dd
	}
	eu = 4
de:
	hj = *(*int32)(unsafe.Add(a, uint32(hi+eu)))
	m.StepsLeft = b - 1
	m.T0[hj].(func(*base.Module, int32))(m, bC)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(es)+24)) = c
	if c == 0 {
		goto E
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hk + 1
E:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	H = *(*int32)(unsafe.Add(a, uint32(ev)+28))
	if c == H {
		goto G
	}
	if H == 0 {
		goto H
	}
	hl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ew = hl - 1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ew
	if ew != 0 {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bD != 0 {
		goto df
	}
	bE = H
dg:
	hm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bD != 0 {
		goto dh
	}
	ex = 4
di:
	hn = *(*int32)(unsafe.Add(a, uint32(hm+ex)))
	m.StepsLeft = b - 1
	m.T0[hn].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(ev)+28)) = c
	if c == 0 {
		goto G
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ho + 1
G:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	I = *(*int32)(unsafe.Add(a, uint32(ey)+32))
	if c == I {
		goto I
	}
	if I == 0 {
		goto J
	}
	hp = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ez = hp - 1
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ez
	if ez != 0 {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bF != 0 {
		goto dj
	}
	bG = I
dk:
	hq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bF != 0 {
		goto dl
	}
	eA = 4
dm:
	hr = *(*int32)(unsafe.Add(a, uint32(hq+eA)))
	m.StepsLeft = b - 1
	m.T0[hr].(func(*base.Module, int32))(m, bG)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(ey)+32)) = c
	if c == 0 {
		goto I
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hs + 1
I:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	J = *(*int32)(unsafe.Add(a, uint32(eB)+60))
	if c == J {
		goto K
	}
	if J == 0 {
		goto L
	}
	ht = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eC = ht - 1
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = eC
	if eC != 0 {
		goto L
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bH != 0 {
		goto dn
	}
	bI = J
do:
	hu = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bH != 0 {
		goto dp
	}
	eD = 4
dq:
	hv = *(*int32)(unsafe.Add(a, uint32(hu+eD)))
	m.StepsLeft = b - 1
	m.T0[hv].(func(*base.Module, int32))(m, bI)
	a = m.M
	b = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, uint32(eB)+60)) = c
	if c == 0 {
		goto K
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hw + 1
K:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	K = *(*int32)(unsafe.Add(a, uint32(eE)+64))
	if c == K {
		goto M
	}
	if K == 0 {
		goto N
	}
	hx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eF = hx - 1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = eF
	if eF != 0 {
		goto N
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bJ != 0 {
		goto dr
	}
	bK = K
ds:
	hy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bJ != 0 {
		goto dt
	}
	eG = 4
du:
	hz = *(*int32)(unsafe.Add(a, uint32(hy+eG)))
	m.StepsLeft = b - 1
	m.T0[hz].(func(*base.Module, int32))(m, bK)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(eE)+64)) = c
	if c == 0 {
		goto M
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hA + 1
M:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	L = *(*int32)(unsafe.Add(a, uint32(eH)+88))
	if c == L {
		goto O
	}
	if L == 0 {
		goto P
	}
	hB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eI = hB - 1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = eI
	if eI != 0 {
		goto P
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bL != 0 {
		goto dv
	}
	bM = L
dw:
	hC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bL != 0 {
		goto dx
	}
	eJ = 4
dy:
	hD = *(*int32)(unsafe.Add(a, uint32(hC+eJ)))
	m.StepsLeft = b - 1
	m.T0[hD].(func(*base.Module, int32))(m, bM)
	a = m.M
	b = m.StepsLeft
P:
	*(*int32)(unsafe.Add(a, uint32(eH)+88)) = c
	if c == 0 {
		goto O
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hE + 1
O:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	N = *(*int32)(unsafe.Add(a, uint32(eK)+92))
	if c == N {
		goto Q
	}
	if N == 0 {
		goto R
	}
	hF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eL = hF - 1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = eL
	if eL != 0 {
		goto R
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bN != 0 {
		goto dz
	}
	bO = N
dA:
	hG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bN != 0 {
		goto dB
	}
	eM = 4
dC:
	hH = *(*int32)(unsafe.Add(a, uint32(hG+eM)))
	m.StepsLeft = b - 1
	m.T0[hH].(func(*base.Module, int32))(m, bO)
	a = m.M
	b = m.StepsLeft
R:
	*(*int32)(unsafe.Add(a, uint32(eK)+92)) = c
	if c == 0 {
		goto Q
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hI + 1
Q:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	O = *(*int32)(unsafe.Add(a, uint32(eN)+124))
	if c == O {
		goto a
	}
	if O == 0 {
		goto S
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eO = hJ - 1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = eO
	if eO != 0 {
		goto S
	}
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bP != 0 {
		goto dD
	}
	bQ = O
dE:
	hK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bP != 0 {
		goto dF
	}
	eP = 4
dG:
	hL = *(*int32)(unsafe.Add(a, uint32(hK+eP)))
	m.StepsLeft = b - 1
	m.T0[hL].(func(*base.Module, int32))(m, bQ)
	a = m.M
	b = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(eN)+124)) = c
	if c != 0 {
		goto l
	}
	goto a
c2:
	o = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if c == o {
		goto T
	}
	if o == 0 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dC = f7 - 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dC
	if dC != 0 {
		goto U
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a1 != 0 {
		goto dH
	}
	a2 = o
dI:
	f8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a1 != 0 {
		goto dJ
	}
	dD = 4
dK:
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+dD)))
	m.StepsLeft = b - 1
	m.T0[f9].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = c
	if c == 0 {
		goto T
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ga + 1
T:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	p = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if c == p {
		goto V
	}
	if p == 0 {
		goto W
	}
	gb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dF = gb - 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dF
	if dF != 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a3 != 0 {
		goto dL
	}
	a4 = p
dM:
	gc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a3 != 0 {
		goto dN
	}
	dG = 4
dO:
	gd = *(*int32)(unsafe.Add(a, uint32(gc+dG)))
	m.StepsLeft = b - 1
	m.T0[gd].(func(*base.Module, int32))(m, a4)
	a = m.M
	b = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = c
	if c == 0 {
		goto V
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ge + 1
V:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	q = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if c == q {
		goto X
	}
	if q == 0 {
		goto Y
	}
	gf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dI = gf - 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dI
	if dI != 0 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a5 != 0 {
		goto dP
	}
	a6 = q
dQ:
	gg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a5 != 0 {
		goto dR
	}
	dJ = 4
dS:
	gh = *(*int32)(unsafe.Add(a, uint32(gg+dJ)))
	m.StepsLeft = b - 1
	m.T0[gh].(func(*base.Module, int32))(m, a6)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = c
	if c == 0 {
		goto X
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gi + 1
X:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	r = *(*int32)(unsafe.Add(a, uint32(dK)+40))
	if c == r {
		goto Z
	}
	if r == 0 {
		goto aa
	}
	gj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dL = gj - 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dL
	if dL != 0 {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a7 != 0 {
		goto dT
	}
	a8 = r
dU:
	gk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a7 != 0 {
		goto dV
	}
	dM = 4
dW:
	gl = *(*int32)(unsafe.Add(a, uint32(gk+dM)))
	m.StepsLeft = b - 1
	m.T0[gl].(func(*base.Module, int32))(m, a8)
	a = m.M
	b = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, uint32(dK)+40)) = c
	if c == 0 {
		goto Z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gm + 1
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	s = *(*int32)(unsafe.Add(a, uint32(dN)+44))
	if c == s {
		goto ab
	}
	if s == 0 {
		goto ac
	}
	gn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dO = gn - 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dO
	if dO != 0 {
		goto ac
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a9 != 0 {
		goto dX
	}
	ba = s
dY:
	gp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if a9 != 0 {
		goto dZ
	}
	dP = 4
d0:
	gq = *(*int32)(unsafe.Add(a, uint32(gp+dP)))
	m.StepsLeft = b - 1
	m.T0[gq].(func(*base.Module, int32))(m, ba)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(dN)+44)) = c
	if c == 0 {
		goto ab
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gr + 1
ab:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	t = *(*int32)(unsafe.Add(a, uint32(dQ)+48))
	if c == t {
		goto ad
	}
	if t == 0 {
		goto ae
	}
	gs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dR = gs - 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dR
	if dR != 0 {
		goto ae
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bb != 0 {
		goto d1
	}
	bc = t
d2:
	gt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bb != 0 {
		goto d3
	}
	dS = 4
d4:
	gu = *(*int32)(unsafe.Add(a, uint32(gt+dS)))
	m.StepsLeft = b - 1
	m.T0[gu].(func(*base.Module, int32))(m, bc)
	a = m.M
	b = m.StepsLeft
ae:
	*(*int32)(unsafe.Add(a, uint32(dQ)+48)) = c
	if c == 0 {
		goto ad
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gv + 1
ad:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	u = *(*int32)(unsafe.Add(a, uint32(dT)+52))
	if c == u {
		goto af
	}
	if u == 0 {
		goto ag
	}
	gw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dU = gw - 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dU
	if dU != 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bd != 0 {
		goto d5
	}
	be = u
d6:
	gx = *(*int32)(unsafe.Add(a, uint32(be)))
	if bd != 0 {
		goto d7
	}
	dV = 4
d8:
	gy = *(*int32)(unsafe.Add(a, uint32(gx+dV)))
	m.StepsLeft = b - 1
	m.T0[gy].(func(*base.Module, int32))(m, be)
	a = m.M
	b = m.StepsLeft
ag:
	*(*int32)(unsafe.Add(a, uint32(dT)+52)) = c
	if c == 0 {
		goto af
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gz + 1
af:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	v = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if c == v {
		goto ah
	}
	if v == 0 {
		goto ai
	}
	gA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dX = gA - 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dX
	if dX != 0 {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bf != 0 {
		goto d9
	}
	bg = v
ea:
	gB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bf != 0 {
		goto eb
	}
	dY = 4
ec:
	gC = *(*int32)(unsafe.Add(a, uint32(gB+dY)))
	m.StepsLeft = b - 1
	m.T0[gC].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
ai:
	*(*int32)(unsafe.Add(a, uint32(dW)+72)) = c
	if c == 0 {
		goto ah
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gD + 1
ah:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	w = *(*int32)(unsafe.Add(a, uint32(dZ)+80))
	if c == w {
		goto aj
	}
	if w == 0 {
		goto ak
	}
	gE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d0 = gE - 1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d0
	if d0 != 0 {
		goto ak
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bh != 0 {
		goto ed
	}
	bi = w
ee:
	gF = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bh != 0 {
		goto ef
	}
	d1 = 4
eg:
	gG = *(*int32)(unsafe.Add(a, uint32(gF+d1)))
	m.StepsLeft = b - 1
	m.T0[gG].(func(*base.Module, int32))(m, bi)
	a = m.M
	b = m.StepsLeft
ak:
	*(*int32)(unsafe.Add(a, uint32(dZ)+80)) = c
	if c == 0 {
		goto aj
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gH + 1
aj:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	x = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if c == x {
		goto al
	}
	if x == 0 {
		goto am
	}
	gI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d3 = gI - 1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d3
	if d3 != 0 {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bj != 0 {
		goto eh
	}
	bk = x
ei:
	gJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bj != 0 {
		goto ej
	}
	d4 = 4
ek:
	gK = *(*int32)(unsafe.Add(a, uint32(gJ+d4)))
	m.StepsLeft = b - 1
	m.T0[gK].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
am:
	*(*int32)(unsafe.Add(a, uint32(d2)+84)) = c
	if c == 0 {
		goto al
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gL + 1
al:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	y = *(*int32)(unsafe.Add(a, uint32(d5)+100))
	if c == y {
		goto an
	}
	if y == 0 {
		goto ao
	}
	gM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d6 = gM - 1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = d6
	if d6 != 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bl != 0 {
		goto el
	}
	bm = y
em:
	gN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bl != 0 {
		goto en
	}
	d7 = 4
eo:
	gO = *(*int32)(unsafe.Add(a, uint32(gN+d7)))
	m.StepsLeft = b - 1
	m.T0[gO].(func(*base.Module, int32))(m, bm)
	a = m.M
	b = m.StepsLeft
ao:
	*(*int32)(unsafe.Add(a, uint32(d5)+100)) = c
	if c == 0 {
		goto an
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gP + 1
an:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	z = *(*int32)(unsafe.Add(a, uint32(d8)+104))
	if c == z {
		goto ap
	}
	if z == 0 {
		goto aq
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d9 = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d9
	if d9 != 0 {
		goto aq
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bn != 0 {
		goto ep
	}
	bo = z
eq:
	gR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bn != 0 {
		goto er
	}
	ea = 4
es:
	gS = *(*int32)(unsafe.Add(a, uint32(gR+ea)))
	m.StepsLeft = b - 1
	m.T0[gS].(func(*base.Module, int32))(m, bo)
	a = m.M
	b = m.StepsLeft
aq:
	*(*int32)(unsafe.Add(a, uint32(d8)+104)) = c
	if c == 0 {
		goto ap
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gT + 1
ap:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	A = *(*int32)(unsafe.Add(a, uint32(eb)+108))
	if c == A {
		goto ar
	}
	if A == 0 {
		goto as
	}
	gU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ec = gU - 1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ec
	if ec != 0 {
		goto as
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bp != 0 {
		goto et
	}
	bq = A
eu:
	gV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if bp != 0 {
		goto ev
	}
	ed = 4
ew:
	gW = *(*int32)(unsafe.Add(a, uint32(gV+ed)))
	m.StepsLeft = b - 1
	m.T0[gW].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
as:
	*(*int32)(unsafe.Add(a, uint32(eb)+108)) = c
	if c == 0 {
		goto ar
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gX + 1
ar:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	B = *(*int32)(unsafe.Add(a, uint32(ee)+112))
	if c == B {
		goto at
	}
	if B == 0 {
		goto au
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ef = gY - 1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ef
	if ef != 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if br != 0 {
		goto ex
	}
	bs = B
ey:
	gZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if br != 0 {
		goto ez
	}
	eg = 4
eA:
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+eg)))
	m.StepsLeft = b - 1
	m.T0[g0].(func(*base.Module, int32))(m, bs)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(ee)+112)) = c
	if c == 0 {
		goto at
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g1 + 1
at:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	C = *(*int32)(unsafe.Add(a, uint32(eh)+120))
	if c == C {
		goto av
	}
	if C == 0 {
		goto aw
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ei = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ei
	if ei != 0 {
		goto aw
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bt != 0 {
		goto eB
	}
	bu = C
eC:
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bt != 0 {
		goto eD
	}
	ej = 4
eE:
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+ej)))
	m.StepsLeft = b - 1
	m.T0[g4].(func(*base.Module, int32))(m, bu)
	a = m.M
	b = m.StepsLeft
aw:
	*(*int32)(unsafe.Add(a, uint32(eh)+120)) = c
	if c == 0 {
		goto av
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g5 + 1
av:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	D = *(*int32)(unsafe.Add(a, uint32(ek)+136))
	if c == D {
		goto a
	}
	if D == 0 {
		goto ax
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	el = g6 - 1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = el
	if el != 0 {
		goto ax
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bv != 0 {
		goto eF
	}
	bw = D
eG:
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bv != 0 {
		goto eH
	}
	em = 4
eI:
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+em)))
	m.StepsLeft = b - 1
	m.T0[g8].(func(*base.Module, int32))(m, bw)
	a = m.M
	b = m.StepsLeft
ax:
	*(*int32)(unsafe.Add(a, uint32(ek)+136)) = c
	if c != 0 {
		goto l
	}
	goto a
dH:
	a2 = a1
	goto dI
dJ:
	dD = 12
	goto dK
dL:
	a4 = a3
	goto dM
dN:
	dG = 12
	goto dO
dP:
	a6 = a5
	goto dQ
dR:
	dJ = 12
	goto dS
dT:
	a8 = a7
	goto dU
dV:
	dM = 12
	goto dW
dX:
	ba = a9
	goto dY
dZ:
	dP = 12
	goto d0
d1:
	bc = bb
	goto d2
d3:
	dS = 12
	goto d4
d5:
	be = bd
	goto d6
d7:
	dV = 12
	goto d8
d9:
	bg = bf
	goto ea
eb:
	dY = 12
	goto ec
ed:
	bi = bh
	goto ee
ef:
	d1 = 12
	goto eg
eh:
	bk = bj
	goto ei
ej:
	d4 = 12
	goto ek
el:
	bm = bl
	goto em
en:
	d7 = 12
	goto eo
ep:
	bo = bn
	goto eq
er:
	ea = 12
	goto es
et:
	bq = bp
	goto eu
ev:
	ed = 12
	goto ew
ex:
	bs = br
	goto ey
ez:
	eg = 12
	goto eA
eB:
	bu = bt
	goto eC
eD:
	ej = 12
	goto eE
eF:
	bw = bv
	goto eG
eH:
	em = 12
	goto eI
c3:
	by = bx
	goto c4
c5:
	eo = 12
	goto c6
c7:
	bA = bz
	goto c8
c9:
	er = 12
	goto da
db:
	bC = bB
	goto dc
dd:
	eu = 12
	goto de
df:
	bE = bD
	goto dg
dh:
	ex = 12
	goto di
dj:
	bG = bF
	goto dk
dl:
	eA = 12
	goto dm
dn:
	bI = bH
	goto do
dp:
	eD = 12
	goto dq
dr:
	bK = bJ
	goto ds
dt:
	eG = 12
	goto du
dv:
	bM = bL
	goto dw
dx:
	eJ = 12
	goto dy
dz:
	bO = bN
	goto dA
dB:
	eM = 12
	goto dC
dD:
	bQ = bP
	goto dE
dF:
	eP = 12
	goto dG
bW:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	eX = hR + eT<<2
	P = *(*int32)(unsafe.Add(a, uint32(eX)))
	if c == P {
		goto a
	}
	if P == 0 {
		goto ay
	}
	hS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eY = hS - 1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = eY
	if eY != 0 {
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bU != 0 {
		goto eJ
	}
	bV = P
eK:
	hT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bU != 0 {
		goto eL
	}
	eZ = 4
eM:
	hU = *(*int32)(unsafe.Add(a, uint32(hT+eZ)))
	m.StepsLeft = b - 1
	m.T0[hU].(func(*base.Module, int32))(m, bV)
	a = m.M
	b = m.StepsLeft
ay:
	*(*int32)(unsafe.Add(a, uint32(eX))) = c
	if c == 0 {
		goto a
	}
	goto l
bS:
	eQ = hM
	goto bT
bU:
	eR = d + 230
	goto bV
bY:
	bT = bS
	goto bZ
b0:
	eW = 12
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto b3
eJ:
	bV = bU
	goto eK
eL:
	eZ = 12
	goto eM
bj:
	bX = bW
	goto bk
bl:
	e5 = 12
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto bo
}
