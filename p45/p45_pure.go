//go:build !arm64 && !amd64

package p45

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p44"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn516(m *base.Module, l0 int32, l1 float64) {
	b := m.StepsLeft
	a := m.M
	var ec, c, bb, h, bc, U, ar, bd, j, as, at, ed, V, e, be, F int32
	var au, av, ee, ef, bf, v, bg, bh, w, bi, bj, x, bk, bl, y, bm int32
	var bn, z, bo, bp, bq, W, br, bs, A, bt, d, B, aw, eg, bu, ax int32
	var ay, G, eh, bv, bw, bx, by, bz, az, X, bA, bB, ei, bC, Y, bD int32
	var bE, C, bF, bG, bH, ej, bI, bJ, bK, bL, bM, bN, aA, aB, bO, bP int32
	var aC, bQ, aD, bR, bS, bT, bU, Z, bV, bW, ek, bX, aE, k, aa, bY int32
	var H, bZ, el, b0, b1, aF, b2, b3, b4, b5, em, aG, b6, b7, en, l int32
	var n, b8, eo, D, b9, ca, cb, aH, cc, f, g, cd, ce, cf, cg, I int32
	var ep, ab, ch, ac, ad, aI, eq, ci, er, cj, o, p, ck, cl, cm, cn int32
	var co, cp, cq, aJ, cr, aK, aL, E, aM, cs, ct, aN, J, cu, aO, cv int32
	var cw, cx int32
	var q, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, es, et, cH, cI, eu, ev, cJ, cK float64
	var ew, ex, cL, cM, ey, ez, cN, cO, eA, eB, cP, cQ, cR, aP, cS, eC float64
	var aQ, aR, cT, i, cU, cV, cW, aS, cX, cY, ae, cZ, K, c0, c1, L float64
	var c2, eD, eE, c3, af, c4, c5, N, aT, c6, aU, c7, c8, eF, c9, eG float64
	var da, eH, db, eI, dc, eJ, O, dd, de, eK, P, df, dg, eL, eM, eN float64
	var eO, ag, dh, eP, aV, eQ, di, dj, aW, dk, eR, aX, ah, ai, aY, dl float64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, r, aj, dx, dy, dz float64
	var Q, dA, dB, dC, aZ, dD, a0, a1, ak, s, al, dE, dF, dG, R, dH float64
	var dI, dJ, a2, dK, a3, a4, am, dL, dM, dN, dO, dP, dQ, dR, dS, dT float64
	var dU, dV, dW, t, an, dX, dY, dZ, S, d0, d1, d2, a5, d3, a6, a7 float64
	var ao, d4, u, ap, d5, d6, d7, T, d8, d9, ea, a8, eb, a9, ba, aq float64
	_ = eg
	ec = m.G0
	c = ec - 592
	m.G0 = c
	q = base.I64_reinterpret_f64(l1)
	bb = base.I32_wrap_i64(int64(uint64(q) >> 32))
	h = bb & 2147483647
	if 1074752123 <= uint32(h) {
		goto t
	}
	if bb&1048575 != 598523 {
		goto u
	}
	cw = int32(uint32(h) >> 20)
	r = base.F64_add(base.F64_add(base.F64_mul(l1, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	aj = base.F64_add(l1, base.F64_mul(r, float64(-1.5707963267341256)))
	dx = base.F64_mul(r, float64(6.077100506506192e-11))
	dy = base.F64_sub(aj, dx)
	if cw-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(dy))>>52))&2047 < 17 {
		a0 = aj
		a1 = dx
		ak = dy
		goto h
	}
	dz = base.F64_mul(r, float64(6.077100506303966e-11))
	Q = base.F64_sub(aj, dz)
	dA = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(aj, Q), dz))
	dB = base.F64_sub(Q, dA)
	if cw-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(dB))>>52))&2047 < 50 {
		goto v
	}
	dC = base.F64_mul(r, float64(2.0222662487111665e-21))
	aZ = base.F64_sub(Q, dC)
	dD = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(Q, aZ), dC))
	a0 = aZ
	a1 = dD
	ak = base.F64_sub(aZ, dD)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_trunc_sat_f64_s(r)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_sub(base.F64_sub(a0, ak), a1)
a:
	m.G0 = c + 592
	m.StepsLeft = b
	return
w:
	cx = int32(uint32(h) >> 20)
	u = base.F64_add(base.F64_add(base.F64_mul(l1, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	ap = base.F64_add(l1, base.F64_mul(u, float64(-1.5707963267341256)))
	d5 = base.F64_mul(u, float64(6.077100506506192e-11))
	d6 = base.F64_sub(ap, d5)
	if cx-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d6))>>52))&2047 < 17 {
		a9 = ap
		ba = d5
		aq = d6
		goto i
	}
	d7 = base.F64_mul(u, float64(6.077100506303966e-11))
	T = base.F64_sub(ap, d7)
	d8 = base.F64_sub(base.F64_mul(u, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(ap, T), d7))
	d9 = base.F64_sub(T, d8)
	if cx-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d9))>>52))&2047 < 50 {
		goto x
	}
	ea = base.F64_mul(u, float64(2.0222662487111665e-21))
	a8 = base.F64_sub(T, ea)
	eb = base.F64_sub(base.F64_mul(u, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(T, a8), ea))
	a9 = a8
	ba = eb
	aq = base.F64_sub(a8, eb)
i:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_trunc_sat_f64_s(u)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_sub(base.F64_sub(a9, aq), ba)
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d4 = base.F64_sub(l1, l1)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = d4
	*(*float64)(unsafe.Add(a, uint32(l0))) = d4
	goto a
z:
	if 1075183037 <= uint32(h) {
		goto A
	}
	if h != 1074977148 {
		goto B
	}
	t = base.F64_add(base.F64_add(base.F64_mul(l1, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l1, base.F64_mul(t, float64(-1.5707963267341256)))
	dX = base.F64_mul(t, float64(6.077100506506192e-11))
	dY = base.F64_sub(an, dX)
	if 4544132024016830463 < uint64(base.I64_reinterpret_f64(dY)&9218868437227405312) {
		a6 = an
		a7 = dX
		ao = dY
		goto j
	}
	dZ = base.F64_mul(t, float64(6.077100506303966e-11))
	S = base.F64_sub(an, dZ)
	d0 = base.F64_sub(base.F64_mul(t, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, S), dZ))
	d1 = base.F64_sub(S, d0)
	if 4395513236313604095 < uint64(base.I64_reinterpret_f64(d1)&9151314442816847872) {
		goto C
	}
	d2 = base.F64_mul(t, float64(2.0222662487111665e-21))
	a5 = base.F64_sub(S, d2)
	d3 = base.F64_sub(base.F64_mul(t, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(S, a5), d2))
	a6 = a5
	a7 = d3
	ao = base.F64_sub(a5, d3)
j:
	*(*float64)(unsafe.Add(a, uint32(l0))) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_trunc_sat_f64_s(t)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_sub(base.F64_sub(a6, ao), a7)
	goto a
t:
	if uint32(h) < 1075594812 {
		goto z
	}
	if uint32(h) < 1094263291 {
		goto w
	}
	if 2146435071 < uint32(h) {
		goto y
	}
	cz = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	cA = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(cz))
	*(*float64)(unsafe.Add(a, uint32(c))) = cA
	cB = float64(1.6777216e+07)
	cC = base.F64_mul(base.F64_sub(cz, cA), cB)
	bc = base.I32_trunc_sat_f64_s(cC)
	cD = base.F64_convert_i32_s(bc)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cD
	cE = base.F64_mul(base.F64_sub(cC, cD), cB)
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = cE
	U = 0
	ar = 160
	base.MemoryFill(m, c+24, U, ar)
	base.MemoryFill(m, c+184, U, ar)
	base.MemoryFill(m, c+344, U, ar)
	base.MemoryFill(m, c+504, U, int32(80))
	if bc != 0 {
		goto D
	}
	bd = 1
E:
	if base.F64_ne(cE, float64(0)) != 0 {
		goto F
	}
	j = bd
G:
	as = j + 3
	at = int32(uint32(h) >> 20)
	ed = base.I32_div_s(at-1049, int32(24))
	V = ed & 65535
	e = j - 1
	be = 2
	F = 0
	au = V<<(uint(be)%32) - j<<(uint(be)%32) + 25124748
	av = V - e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= av {
		goto I
	}
	cF = float64(0)
J:
	*(*float64)(unsafe.Add(a, uint32(c+24+F<<3))) = cF
	ef = base.B2i32(uint32(F) < uint32(as))
	if uint32(F) < uint32(as) {
		goto K
	}
L:
	cG = float64(0)
	v = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 3
	es = *(*float64)(unsafe.Add(a, uint32(c+v<<(uint(bg)%32))))
	et = *(*float64)(unsafe.Add(a, uint32(c+24+(e-v)<<(uint(bg)%32))))
	cH = base.F64_add(cG, base.F64_mul(es, et))
	if uint32(e) <= uint32(v) {
		goto N
	}
	bh = v + base.B2i32(uint32(v) < uint32(e))
	if uint32(bh) <= uint32(e) {
		cG = cH
		v = bh
		goto M
	}
N:
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = cH
	cI = float64(0)
	w = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 3
	eu = *(*float64)(unsafe.Add(a, uint32(c+w<<(uint(bi)%32))))
	ev = *(*float64)(unsafe.Add(a, uint32(c+24+(j-w)<<(uint(bi)%32))))
	cJ = base.F64_add(cI, base.F64_mul(eu, ev))
	if uint32(e) <= uint32(w) {
		goto P
	}
	bj = w + base.B2i32(uint32(w) < uint32(e))
	if uint32(bj) <= uint32(e) {
		cI = cJ
		w = bj
		goto O
	}
P:
	*(*float64)(unsafe.Add(a, uint32(c)+352)) = cJ
	cK = float64(0)
	x = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 3
	ew = *(*float64)(unsafe.Add(a, uint32(c+x<<(uint(bk)%32))))
	ex = *(*float64)(unsafe.Add(a, uint32(c+24+(j+1-x)<<(uint(bk)%32))))
	cL = base.F64_add(cK, base.F64_mul(ew, ex))
	if uint32(e) <= uint32(x) {
		goto R
	}
	bl = x + base.B2i32(uint32(x) < uint32(e))
	if uint32(bl) <= uint32(e) {
		cK = cL
		x = bl
		goto Q
	}
R:
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = cL
	cM = float64(0)
	y = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 3
	ey = *(*float64)(unsafe.Add(a, uint32(c+y<<(uint(bm)%32))))
	ez = *(*float64)(unsafe.Add(a, uint32(c+24+(j+2-y)<<(uint(bm)%32))))
	cN = base.F64_add(cM, base.F64_mul(ey, ez))
	if uint32(e) <= uint32(y) {
		goto T
	}
	bn = y + base.B2i32(uint32(y) < uint32(e))
	if uint32(bn) <= uint32(e) {
		cM = cN
		y = bn
		goto S
	}
T:
	*(*float64)(unsafe.Add(a, uint32(c)+368)) = cN
	cO = float64(0)
	z = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 3
	eA = *(*float64)(unsafe.Add(a, uint32(c+z<<(uint(bo)%32))))
	eB = *(*float64)(unsafe.Add(a, uint32(c+24+(j+3-z)<<(uint(bo)%32))))
	cP = base.F64_add(cO, base.F64_mul(eA, eB))
	if uint32(e) <= uint32(z) {
		goto V
	}
	bp = z + base.B2i32(uint32(z) < uint32(e))
	if uint32(bp) <= uint32(e) {
		cO = cP
		z = bp
		goto U
	}
V:
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = cP
	bq = V * -24
	W = at + bq
	br = 31
	bs = (1094 - W) & br
	cQ = base.F64_reinterpret_i64(base.I64_extend_i32_u(W-47) << 52)
	A = W - 1070
	bt = base.B2i32(0 < A)
	d = 4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*float64)(unsafe.Add(a, uint32(c+344+d<<3)))
	if d == 0 {
		aR = cR
		goto k
	}
	aP = cR
	B = d
	aw = c + 504
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aP, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.I32_trunc_sat_f64_s(base.F64_add(aP, base.F64_mul(cS, float64(-1.6777216e+07))))
	eC = *(*float64)(unsafe.Add(a, uint32(B<<3+c+336)))
	aQ = base.F64_add(eC, cS)
	eg = base.B2i32(B == 1)
	if B == 1 {
		aR = aQ
		goto k
	}
	bu = 1
	if B == 1 {
		goto X
	}
	ax = B - bu
Y:
	if ax != 0 {
		aP = aQ
		B = ax
		aw = aw + 4
		goto W
	}
	aR = aQ
k:
	cT = base.F64_mul(aR, cQ)
	i = base.F64_mul(cT, float64(0.125))
	if base.F64_eq(i, float64(0)) != 0 {
		ae = i
		goto e
	}
	cy = base.I64_reinterpret_f64(i)
	ay = base.I32_wrap_i64(int64(uint64(cy)>>52)) & 2047
	if 1074 < uint32(ay) {
		ae = i
		goto e
	}
	if 0 <= cy {
		goto Z
	}
	cV = base.F64_sub(base.F64_add(base.F64_add(i, float64(-4.503599627370496e+15)), float64(4.503599627370496e+15)), i)
	*(*float64)(unsafe.Add(a, uint32(c)+584)) = cV
	if 1023 <= uint32(ay) {
		aS = cV
		goto l
	}
	cW = float64(-1)
aa:
	ae = cW
e:
	cZ = base.F64_add(cT, base.F64_mul(ae, float64(-8)))
	G = base.I32_trunc_sat_f64_s(cZ)
	K = base.F64_sub(cZ, base.F64_convert_i32_s(G))
	if bt == 0 {
		goto ab
	}
	bw = d<<2 + c + 500
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = bx >> (uint(bs) % 32)
	bz = bx - by<<(uint(bs)%32)
	*(*int32)(unsafe.Add(a, uint32(bw))) = bz
	az = by + G
	X = bz >> (uint((1093-W)&br) % 32)
ac:
	if 0 < X {
		bA = X
		bB = az
		goto m
	}
	L = K
	k = X
	aa = az
f:
	if base.F64_eq(L, float64(0)) != 0 {
		goto ad
	}
	af = base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-A)<<52))
	if base.F64_ge(af, float64(1.6777216e+07)) != 0 {
		goto ae
	}
	aH = d
	cc = A
	c5 = af
af:
	*(*int32)(unsafe.Add(a, uint32(c+504+aH<<2))) = base.I32_trunc_sat_f64_s(c5)
	f = aH
	g = cc
ag:
	if g <= 1023 {
		goto ah
	}
	if 2046 < uint32(g) {
		goto ai
	}
	I = g - 1023
	N = float64(8.98846567431158e+307)
b:
	aT = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(I+1023)<<52))
	if f&1 != 0 {
		goto aj
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c+504+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+344+f<<3))) = base.F64_mul(aT, base.F64_convert_i32_s(ep))
	c6 = base.F64_mul(aT, float64(5.960464477539063e-08))
	ab = f - 1
ak:
	ch = 0
	if f != 0 {
		goto al
	}
	cj = ch
am:
	o = ch
	p = c + 344 + f<<3
	ck = cj
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = c + 184
	eF = *(*float64)(unsafe.Add(a, uint32(p)))
	c9 = base.F64_add(base.F64_mul(eF, float64(1.570796251296997)), float64(0))
	if o == 0 {
		O = c9
		goto c
	}
	eG = *(*float64)(unsafe.Add(a, uint32(p+8)))
	da = base.F64_add(c9, base.F64_mul(eG, float64(7.549789415861596e-08)))
	if o == 1 {
		O = da
		goto c
	}
	eH = *(*float64)(unsafe.Add(a, uint32(p+16)))
	db = base.F64_add(da, base.F64_mul(eH, float64(5.390302529957765e-15)))
	if o == 2 {
		O = db
		goto c
	}
	eI = *(*float64)(unsafe.Add(a, uint32(p+24)))
	dc = base.F64_add(db, base.F64_mul(eI, float64(3.282003415807913e-22)))
	if o == 3 {
		O = dc
		goto c
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(p+32)))
	O = base.F64_add(dc, base.F64_mul(eJ, float64(1.270655753080676e-29)))
c:
	*(*float64)(unsafe.Add(a, uint32(cl+o<<3))) = O
	cm = 1
	cn = ck - cm
	if cn != -1 {
		o = o + cm
		p = p - 8
		ck = cn
		goto an
	}
	dd = float64(0)
	co = 3
	if f&co != co {
		goto ao
	}
	df = dd
	aL = f
ap:
	dg = df
	E = aL<<3 + c + 160
	aM = aL
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*float64)(unsafe.Add(a, uint32(E+24)))
	eM = *(*float64)(unsafe.Add(a, uint32(E+16)))
	eN = *(*float64)(unsafe.Add(a, uint32(E+8)))
	eO = *(*float64)(unsafe.Add(a, uint32(E)))
	ag = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dg, eL), eM), eN), eO)
	if aM != 3 {
		dg = ag
		E = E - 32
		aM = aM - 4
		goto aq
	}
	if k != 0 {
		goto ar
	}
	dh = ag
as:
	eP = *(*float64)(unsafe.Add(a, uint32(c+184)))
	dj = base.F64_sub(eP, ag)
	aN = base.B2i32(k == 0)
	aW = dh
at:
	dk = dj
	J = 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*float64)(unsafe.Add(a, uint32(c+184+J<<3)))
	aX = base.F64_add(dk, eR)
	if uint32(f) <= uint32(J) {
		ah = aX
		aO = aN
		ai = aW
		goto n
	}
	cu = J + base.B2i32(uint32(J) < uint32(f))
	if uint32(cu) <= uint32(f) {
		dk = aX
		J = cu
		goto au
	}
	ah = aX
	aO = aN
	ai = aW
n:
	if aO != 0 {
		goto av
	}
	aY = base.F64_neg(ah)
aw:
	cv = aa & 7
	if 0 <= q {
		goto ax
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_neg(aY)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_neg(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0 - cv
	goto a
D:
	bd = 2
	goto E
F:
	j = 3
	goto G
I:
	ee = *(*int32)(unsafe.Add(a, uint32(au)))
	cF = base.F64_convert_i32_s(ee)
	goto J
K:
	bf = F + ef
	if uint32(bf) <= uint32(as) {
		F = bf
		au = au + 4
		av = av + 1
		goto H
	}
	goto L
X:
	ax = bu
	goto Y
l:
	cX = base.F64_add(i, aS)
	if base.F64_gt(aS, float64(0)) != 0 {
		goto ay
	}
	cY = cX
az:
	ae = cY
	goto e
Z:
	cU = base.F64_sub(base.F64_add(base.F64_add(i, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), i)
	*(*float64)(unsafe.Add(a, uint32(c)+584)) = cU
	if 1023 <= uint32(ay) {
		aS = cU
		goto l
	}
	cW = float64(0)
	goto aa
ay:
	cY = base.F64_add(cX, float64(-1))
	goto az
m:
	if d == 0 {
		Z = 1
		goto g
	}
	if d == 1 {
		goto aA
	}
	bC = 0
	Y = bC
	bD = bC
	bE = d & 30
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = c + 504 + Y<<2
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = 16777215
	if bD == 0 {
		goto aC
	}
	bH = bG
aD:
	*(*int32)(unsafe.Add(a, uint32(C))) = bH - bF
	ej = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bK = Y + 2
	bL = ej
	bM = bG
	bN = C + 4
aE:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM - bL
	aA = bK
	aB = 1
	bO = 0
aF:
	bP = bE - 2
	if bP != 0 {
		Y = aA
		bD = aB
		bE = bP
		goto aB
	}
	if d&1 == 0 {
		Z = bO
		goto g
	}
	aC = c + 504 + aA<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == 0 {
		aD = bQ
		bR = aC
		goto o
	}
	bS = bQ
	bT = aC
	bU = 16777215
aG:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU - bS
	Z = 0
g:
	if bt == 0 {
		goto p
	}
	switch A - 1 {
	case 0:
		bV = 8388607
		goto q
	case 1:
		goto aH
	default:
	}
p:
	bX = bB + 1
	aE = 2
	if bA != aE {
		L = K
		k = aE
		aa = bX
		goto f
	}
	c0 = base.F64_sub(float64(1), K)
	if Z != 0 {
		goto aI
	}
	c1 = base.F64_sub(c0, cQ)
aJ:
	L = c1
	k = aE
	aa = bX
	goto f
ab:
	if A == 0 {
		goto aK
	}
	bv = 0
	if base.F64_ge(K, float64(0.5)) == bv {
		L = K
		k = bv
		aa = G
		goto f
	}
	bA = 2
	bB = G
	goto m
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(d<<2+c+500)))
	az = G
	X = eh >> 23
	goto ac
o:
	if aD == 0 {
		Z = 1
		goto g
	}
	bS = aD
	bT = bR
	bU = 16777216
	goto aG
aA:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+504))
	aD = ei
	bR = c + 504
	goto o
aL:
	aA = bI
	aB = 0
	bO = 1
	goto aF
aM:
	bI = Y + 2
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bJ == 0 {
		goto aL
	}
	bK = bI
	bL = bJ
	bM = 16777216
	bN = C + 4
	goto aE
aC:
	if bF == 0 {
		goto aM
	}
	bH = 16777216
	goto aD
q:
	bW = d<<2 + c + 500
	ek = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ek & bV
	goto p
aH:
	bV = 4194303
	goto q
aI:
	c1 = c0
	goto aJ
ad:
	bY = d - 1
	if uint32(bY) < 4 {
		goto r
	}
	H = bY
	bZ = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+504+H<<2)))
	b0 = el | bZ
	if uint32(H) < 5 {
		goto aO
	}
	b1 = H - base.B2i32(4 < uint32(H))
	if 3 < uint32(b1) {
		H = b1
		bZ = b0
		goto aN
	}
aO:
	if b0 == 0 {
		goto r
	}
	aF = d<<2 + c + 500
	b2 = d
	b3 = A
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = b2 - 1
	b5 = b3 - 24
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if em == 0 {
		aF = aF - 4
		b2 = b4
		b3 = b5
		goto aP
	}
	f = b4
	g = b5
	goto ag
r:
	aG = c + 516
	b6 = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = b6 + 1
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if en == 0 {
		aG = aG - 4
		b6 = b7
		goto aQ
	}
	l = d + b7
	if uint32(l) <= uint32(d) {
		d = l
		goto d
	}
	n = d + 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = n + e
	eo = *(*int32)(unsafe.Add(a, uint32((n+V)<<2)+uint32(_consts[0])))
	*(*float64)(unsafe.Add(a, uint32(c+24+b8<<3))) = base.F64_convert_i32_s(eo)
	c2 = float64(0)
	D = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = 3
	eD = *(*float64)(unsafe.Add(a, uint32(c+D<<(uint(b9)%32))))
	eE = *(*float64)(unsafe.Add(a, uint32(c+24+(b8-D)<<(uint(b9)%32))))
	c3 = base.F64_add(c2, base.F64_mul(eD, eE))
	if uint32(e) <= uint32(D) {
		goto aT
	}
	ca = D + base.B2i32(uint32(D) < uint32(e))
	if uint32(ca) <= uint32(e) {
		c2 = c3
		D = ca
		goto aS
	}
aT:
	*(*float64)(unsafe.Add(a, uint32(c+344+n<<3))) = c3
	if uint32(l) <= uint32(n) {
		d = l
		goto d
	}
	cb = n + base.B2i32(uint32(n) < uint32(l))
	if uint32(cb) <= uint32(l) {
		n = cb
		goto aR
	}
	d = l
	goto d
ae:
	c4 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(af, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+504+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(af, base.F64_mul(c4, float64(-1.6777216e+07))))
	aH = d + 1
	cc = at - 1046 + bq
	c5 = c4
	goto af
ai:
	cf = 3069
	if uint32(cf) <= uint32(g) {
		goto aU
	}
	cg = g
aV:
	I = cg - 2046
	N = math.Float64frombits(uint64(0x7ff0000000000000))
	goto b
aW:
	if 4294965304 < uint32(g) {
		goto aX
	}
	cd = -2960
	if uint32(g) <= uint32(cd) {
		goto aY
	}
	ce = g
aZ:
	I = ce + 1938
	N = float64(0)
	goto b
ah:
	if g < -1022 {
		goto aW
	}
	I = g
	N = float64(1)
	goto b
aX:
	I = g + 969
	N = float64(2.004168360008973e-292)
	goto b
aY:
	ce = cd
	goto aZ
aU:
	cg = cf
	goto aV
aj:
	c6 = aT
	ab = f
	goto ak
al:
	aU = c6
	ac = ab<<3 + c + 336
	ad = ab<<2 + c + 500
	aI = ab
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = float64(5.960464477539063e-08)
	c8 = base.F64_mul(aU, c7)
	eq = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_mul(c8, base.F64_convert_i32_s(eq))
	ci = 8
	er = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	*(*float64)(unsafe.Add(a, uint32(ac+ci))) = base.F64_mul(aU, base.F64_convert_i32_s(er))
	if aI != 1 {
		aU = base.F64_mul(c8, c7)
		ac = ac - 16
		ad = ad - ci
		aI = aI - 2
		goto a0
	}
	cj = f
	goto am
a1:
	if k != 0 {
		goto a2
	}
	aV = P
a3:
	eQ = *(*float64)(unsafe.Add(a, uint32(c)+184))
	di = base.F64_sub(eQ, P)
	cs = 0
	ct = base.B2i32(k == cs)
	if f == cs {
		ah = di
		aO = ct
		ai = aV
		goto n
	}
	dj = di
	aN = ct
	aW = aV
	goto at
ao:
	cp = 0
	cq = 3
	de = dd
	aJ = f<<(uint(cq)%32) + cl
	cr = cp
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*float64)(unsafe.Add(a, uint32(aJ)))
	P = base.F64_add(de, eK)
	aK = cr - 1
	if cp-(f+1)&cq != aK {
		de = P
		aJ = aJ - 8
		cr = aK
		goto a4
	}
	if uint32(f) < 3 {
		goto a1
	}
	df = P
	aL = f + aK
	goto ap
ar:
	dh = base.F64_neg(ag)
	goto as
a2:
	aV = base.F64_neg(P)
	goto a3
av:
	aY = ah
	goto aw
ax:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aY
	*(*float64)(unsafe.Add(a, uint32(l0))) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cv
	goto a
u:
	if 1073928573 <= uint32(h) {
		goto a5
	}
	if q < 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	du = base.F64_add(l1, float64(-1.5707963267341256))
	dv = float64(-6.077100506506192e-11)
	dw = base.F64_add(du, dv)
	*(*float64)(unsafe.Add(a, uint32(l0))) = dw
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_sub(du, dw), dv)
	goto a
a5:
	if !(0 <= q) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2
		do = base.F64_add(l1, float64(3.1415926534682512))
		dp = float64(1.2154201013012384e-10)
		dq = base.F64_add(do, dp)
		*(*float64)(unsafe.Add(a, uint32(l0))) = dq
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_sub(do, dq), dp)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	dl = base.F64_add(l1, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l0))) = dn
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_sub(dl, dn), dm)
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	dr = base.F64_add(l1, float64(1.5707963267341256))
	ds = float64(6.077100506506192e-11)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l0))) = dt
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_sub(dr, dt), ds)
	goto a
v:
	a0 = Q
	a1 = dA
	ak = dB
	goto h
A:
	if h == 1075388923 {
		goto a7
	}
	if 0 <= q {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -4
	dO = base.F64_add(l1, float64(6.2831853069365025))
	dP = float64(2.430840202602477e-10)
	dQ = base.F64_add(dO, dP)
	*(*float64)(unsafe.Add(a, uint32(l0))) = dQ
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_sub(dO, dQ), dP)
	goto a
a7:
	s = base.F64_add(base.F64_add(base.F64_mul(l1, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	al = base.F64_add(l1, base.F64_mul(s, float64(-1.5707963267341256)))
	dE = base.F64_mul(s, float64(6.077100506506192e-11))
	dF = base.F64_sub(al, dE)
	if 4544132024016830463 < uint64(base.I64_reinterpret_f64(dF)&9218868437227405312) {
		a3 = al
		a4 = dE
		am = dF
		goto s
	}
	dG = base.F64_mul(s, float64(6.077100506303966e-11))
	R = base.F64_sub(al, dG)
	dH = base.F64_sub(base.F64_mul(s, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(al, R), dG))
	dI = base.F64_sub(R, dH)
	if 4395513236313604095 < uint64(base.I64_reinterpret_f64(dI)&9151314442816847872) {
		goto a9
	}
	dJ = base.F64_mul(s, float64(2.0222662487111665e-21))
	a2 = base.F64_sub(R, dJ)
	dK = base.F64_sub(base.F64_mul(s, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(R, a2), dJ))
	a3 = a2
	a4 = dK
	am = base.F64_sub(a2, dK)
s:
	*(*float64)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_trunc_sat_f64_s(s)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_sub(base.F64_sub(a3, am), a4)
	goto a
a9:
	a3 = R
	a4 = dH
	am = dI
	goto s
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	dL = base.F64_add(l1, float64(-6.2831853069365025))
	dM = float64(-2.430840202602477e-10)
	dN = base.F64_add(dL, dM)
	*(*float64)(unsafe.Add(a, uint32(l0))) = dN
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_sub(dL, dN), dM)
	goto a
B:
	if !(0 <= q) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -3
		dU = base.F64_add(l1, float64(4.712388980202377))
		dV = float64(1.8231301519518578e-10)
		dW = base.F64_add(dU, dV)
		*(*float64)(unsafe.Add(a, uint32(l0))) = dW
		*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_sub(dU, dW), dV)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	dR = base.F64_add(l1, float64(-4.712388980202377))
	dS = float64(-1.8231301519518578e-10)
	dT = base.F64_add(dR, dS)
	*(*float64)(unsafe.Add(a, uint32(l0))) = dT
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_sub(dR, dT), dS)
	goto a
C:
	a6 = S
	a7 = d0
	ao = d1
	goto j
x:
	a9 = T
	ba = d8
	aq = d9
	goto i
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j9, W, aO, e, aP, aQ, k, aR, aS, c, df, X, aT, eW, eX, eY int32
	var aU, aV, aW, eZ, e0, aX, aY, e1, aZ, a0, e2, ka, e3, a1, a2, e4 int32
	var e5, a3, a4, a5, e6, a6, Y, e7, e8, a7, a8, e9, a9, Z, fa, fb int32
	var ba, bb, fc, fd, z, bc, bd, fe, ff, be, bf, fg, bg, bh, fh, kb int32
	var fi, bi, bj, fj, bk, aa, ab, A, fk, bl, bm, fl, bn, ac, fm, fn int32
	var fo, B, fp, dg, fq, fr, dh, fs, ft, fu, di, dj, dk, dl, dm, s int32
	var dn, do, fv, fw, dp, bo, dq, fx, dr, ds, fy, fz, dt, fA, bp, fB int32
	var du, fC, fD, fE, fF, dv, fG, fH, bq, fI, fJ, fK, dw, dx, dy, dz int32
	var dA, t, dB, dC, fL, fM, dD, dE, dF, fN, dG, dH, fO, dI, fP, br int32
	var fQ, fR, fS, fT, fU, i, fV, dJ, fW, fX, fY, kc, u, fZ, f0, f1 int32
	var kd, ke, f2, f3, dK, ad, dL, f4, dM, f5, dN, f6, f7, f8, kf, kg int32
	var f9, ga, gb, gc, gd, ge, gf, dO, dP, dQ, dR, dS, gg, dT, gh, dU int32
	var gi, gj, gk, gl, gm, bs, ae, gn, kh, ki, gp, dV, gq, af, dW, gr int32
	var dX, gs, dY, gt, gu, dZ, d0, kj, kk, gv, d1, gw, gx, gy, ag, gz int32
	var d2, d3, d4, gA, gB, gC, bt, gD, kl, ah, gE, ai, km, gF, gG, gH int32
	var l, d5, gI, bu, kn, gJ, gK, gL, gM, d6, gN, d7, d8, d9, gO, ea int32
	var eb, ec, gP, gQ, gR, gS, g, gT, bv, bw, gU, gV, bx, by, gW, ko int32
	var bz, aj, kp, gX, kq, gY, v, bA, bB, gZ, g0, bC, bD, g1, kr, bE int32
	var ak, ks, g2, kt, g3, bF, bG, g4, g5, bH, bI, g6, ku, bJ, al, kv int32
	var g7, n, bK, kw, g8, bL, C, kx, g9, am, ha, ed, ky, hb, bM, bN int32
	var hc, hd, bO, bP, he, kz, bQ, an, kA, hf, kB, hg, hh, ao, hi, o int32
	var kC, kD, D, kE, hj, ee, kF, w, hk, ef, kG, bR, kH, kI, hl, eg int32
	var eh, hm, hn, ap, ho, hp, bS, hq, ei, ej, kJ, f, kK, E, kL, hr int32
	var ek, kM, p, hs, el, kN, aq, ht, kO, kP, bT, em, hu, bU, bV, F int32
	var kQ, kR, kS, kT, G, kU, kV, kW, kX, hv, kY, hw, kZ, en, hx, ar int32
	var hy, as, eo, hz, hA, hB, hC, hD, hE, hF, hG, hH, bW, at, hI, hJ int32
	var H, k0, k1, k2, k3, hK, hL, ep, k4, au, eq, hM, hN, av, hO, I int32
	var k5, k6, k7, k8, hP, hQ, er, k9, hR, la, hS, lb, lc, hT, hU, ld int32
	var hV, es, aw, hW, et, le, lf, hX, ax, eu, lg, lh, hY, ev, bX, li int32
	var hZ, h, lj, h0, h1, h2, bY, bZ, b0, h3, h4, b1, b2, h5, b3, b4 int32
	var h6, lk, h7, b5, b6, h8, h9, b7, b8, b9, ia, ca, ay, ib, ic, cb int32
	var cc, id, cd, az, ie, ig, ce, cf, ih, ii, J, cg, ch, ij, ik, ci int32
	var cj, il, ck, cl, im, ll, in, cm, cn, io, co, aA, aB, K, ip, cp int32
	var cq, iq, cr, aC, ir, is, cs, ct, aD, q, it, L, lm, iu, iv, iw int32
	var ix, iy, iz, ew, aE, ex, ey, ez, eA, eB, eC, iA, cu, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, x, d, iL, iM, iN, cv, cw, cx, iO int32
	var iP, cy, cz, iQ, cA, cB, iR, ln, iS, cC, cD, iT, iU, cE, cF, cG int32
	var iV, cH, aF, iW, iX, cI, cJ, iY, cK, aG, iZ, i0, cL, cM, i1, i2 int32
	var N, cN, cO, i3, i4, cP, cQ, i5, cR, cS, i6, lo, i7, cT, cU, i8 int32
	var cV, aH, aI, O, i9, cW, cX, ja, cY, aJ, jb, jc, cZ, c0, aK, r int32
	var jd, P, lp, je, jf, jg, jh, ji, jj, eD, aL, eE, eF, eG, eH, eI int32
	var eJ, jk, c1, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, Q int32
	var eK, eL, eM, jv, R, jw, jx, jy, c2, jz, S, jA, jB, jC, c3, jD int64
	var c4, c5, jE, c6, c7, y, j, jF, jG, jH, jI, c8, T, jJ, eN, eO int64
	var jK, jL, eP, jM, jN, jO, jP, jQ, eQ, c9, jR, jS, jT, da, U, jU int64
	var eR, eS, jV, jW, eT, jX, jY, jZ, j0, j1, aM, j2, db, dc, j3, dd int64
	var de, aN, V, eU, j4, j5, eV, j6, j7, j8 int64
	_, _, _, _, _, _, _, _, _ = km, kp, ks, kv, kx, kA, lc, lm, lp
	j9 = m.G0
	W = j9 - 16
	m.G0 = W
	aO = l0
	e = l1
	aP = l2
	aQ = l3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = e - 1
	aR = e - 3
	aS = e - 2
	c = aO
	df = aP
	X = aQ
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = e - c
	switch aT {
	case 0, 1:
		goto a
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	default:
	}
	if aT <= 23 {
		goto A
	}
	if df == 0 {
		goto B
	}
	g = c + int32(uint32(aT)>>1)
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 129 <= uint32(aT) {
		goto C
	}
	bM = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bN = base.I32_extend8_s(gT)
	if bN < bM {
		goto D
	}
	hc = bN
E:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(hc)
	if bM < bN {
		goto F
	}
	hd = bN
G:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hd)
	bO = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if bP < bO {
		goto H
	}
	he = bP
I:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(he)
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if bO < bP {
		goto J
	}
	an = bP
K:
	kA = base.B2i32(an < bQ)
	if an < bQ {
		goto L
	}
	hf = bQ
M:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(hf)
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if an < bQ {
		goto N
	}
	hg = an
O:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hg)
P:
	hh = 1
	ao = df - hh
	hi = X & hh
	if hi != 0 {
		goto i
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	kC = int32(*(*int8)(unsafe.Add(a, uint32(c-1))))
	if kC < o {
		goto i
	}
	kD = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if kD <= o {
		goto Q
	}
	hj = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = hj + 1
	kF = int32(*(*int8)(unsafe.Add(a, uint32(ee))))
	if kF <= o {
		hj = ee
		goto R
	}
	w = ee
j:
	if uint32(w) < uint32(e) {
		goto S
	}
	bR = e
T:
	if uint32(w) < uint32(bR) {
		goto U
	}
	ei = w
V:
	ej = ei - 1
	if ej != c {
		goto W
	}
X:
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(o)
	c = ei
	df = ao
	X = 0
	goto v
Y:
	m.G0 = W + 16
	m.StepsLeft = b
	return
a:
	goto Y
Z:
	eK = 0
	f = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	kK = int32(*(*int8)(unsafe.Add(a, uint32(e-1))))
	if kK <= f {
		goto aa
	}
	hr = c
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = hr + 1
	kM = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	if kM <= f {
		hr = ek
		goto ab
	}
	p = ek
k:
	if uint32(p) < uint32(e) {
		goto ac
	}
	aq = e
ad:
	ht = base.B2i32(uint32(aq) <= uint32(p))
	if ht == 0 {
		goto ae
	}
	bT = p
af:
	em = aq - 1
	hu = em - bT
	if hu < 127 {
		goto ag
	}
	bU = em
	bV = bT
	eL = eK
	eM = eK
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == 0 {
		goto ai
	}
	c2 = eL
aj:
	if eM == 0 {
		goto ak
	}
	c3 = eM
al:
	jD = 0
	if base.B2i32(c2 == jD)|base.B2i32(c3 == jD) != 0 {
		y = c2
		j = c3
		goto l
	}
	c4 = c2
	c5 = c3
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = bV + base.I32_wrap_i64(base.I64_ctz(c4))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	hw = bU - base.I32_wrap_i64(base.I64_ctz(c5))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(kZ)
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(kY)
	jE = 1
	c6 = (c4 - jE) & c4
	c7 = (c5 - jE) & c5
	if c7 == 0 {
		y = c6
		j = c7
		goto l
	}
	if c6 != 0 {
		c4 = c6
		c5 = c7
		goto am
	}
	y = c6
	j = c7
l:
	en = base.B2i32(j == 0)
	if j == 0 {
		goto an
	}
	hx = 0
ao:
	ar = bU + hx
	if y == 0 {
		goto ap
	}
	hy = 0
aq:
	as = bV + hy
	eo = ar - as
	if 126 < eo {
		bU = ar
		bV = as
		eL = y
		eM = j
		goto ah
	}
	if y|j != 0 {
		goto ar
	}
	hz = eo
	hA = ar
	hB = as
	hC = en
	jF = j
as:
	hD = hz + 1
	hE = base.I32_div_s(hD, int32(2))
	hH = hA
	bW = hB
	at = hE
	hI = hC
	hJ = hD - hE
	jG = jF
at:
	if at <= 0 {
		goto au
	}
	jH = base.I64_extend_i32_u(at)
	jI = jH & 3
	c8 = 0
	if 4 <= uint32(at) {
		goto av
	}
	hL = bW
	jK = c8
	jL = c8
aw:
	ep = hL
	eP = jK
	jM = jL
	jN = jI
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = int32(*(*int8)(unsafe.Add(a, uint32(ep))))
	jO = base.I64_extend_i32_u(base.B2i32(f <= k4))<<(uint(eP)%64) | jM
	jP = 1
	jQ = jN - jP
	if jQ != 0 {
		ep = ep + 1
		eP = eP + jP
		jM = jO
		jN = jQ
		goto ax
	}
	eQ = jO
m:
	au = hH
	eq = bW
	hM = hI
	hN = at
	c9 = eQ
	jR = jG
	av = hJ
ay:
	hO = 0
	if base.B2i32(hM == hO)|base.B2i32(av <= hO) != 0 {
		aM = jR
		goto n
	}
	jS = base.I64_extend_i32_u(av)
	jT = jS & 3
	da = 0
	if 4 <= uint32(av) {
		goto az
	}
	hQ = au
	jV = da
	jW = da
aA:
	er = hQ
	eT = jV
	jX = jW
	jY = jT
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	jZ = base.I64_extend_i32_u(base.B2i32(k9 < f))<<(uint(eT)%64) | jX
	j0 = 1
	j1 = jY - j0
	if j1 != 0 {
		er = er - 1
		eT = eT + j0
		jX = jZ
		jY = j1
		goto aB
	}
	aM = jZ
n:
	j2 = 0
	if base.B2i32(c9 == j2)|base.B2i32(aM == j2) != 0 {
		aN = c9
		V = aM
		goto o
	}
	db = c9
	dc = aM
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = eq + base.I32_wrap_i64(base.I64_ctz(db))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	hS = au - base.I32_wrap_i64(base.I64_ctz(dc))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	*(*uint8)(unsafe.Add(a, uint32(hR))) = uint8(lb)
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(la)
	j3 = 1
	dd = (db - j3) & db
	de = (dc - j3) & dc
	if de == 0 {
		aN = dd
		V = de
		goto o
	}
	if dd != 0 {
		db = dd
		dc = de
		goto aC
	}
	aN = dd
	V = de
o:
	lc = base.B2i32(V == 0)
	if V == 0 {
		goto aD
	}
	hT = 0
aE:
	hU = au - hT
	ld = base.B2i32(aN == 0)
	if aN == 0 {
		goto aF
	}
	hV = 0
aG:
	es = eq + hV
	if ld == 0 {
		goto aH
	}
	if V == 0 {
		ev = es
		goto p
	}
	ax = es
	eV = V
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = -1
	j7 = base.I64_clz(eV)
	j8 = eV & (j6<<(uint(j7^63)%64) ^ j6)
	eu = hU + base.I32_wrap_i64(j7) - 63
	if eu != ax {
		goto aJ
	}
aK:
	hY = ax + 1
	if base.B2i32(j8 == 0) == 0 {
		ax = hY
		eV = j8
		goto aI
	}
	ev = hY
p:
	bX = ev - 1
	if bX != c {
		goto aL
	}
aM:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(f)
	hZ = W + 4
	*(*uint8)(unsafe.Add(a, uint32(hZ)+4)) = uint8(ht)
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bX
	h = *(*int32)(unsafe.Add(a, uint32(W)+4))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if lj != 1 {
		goto q
	}
	switch h - c {
	case 0, 1:
		goto d
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	default:
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if ct < cs {
		goto aR
	}
	aD = ct
aS:
	q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if q < aD {
		goto aT
	}
	it = q
aU:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(it)
	if cs < ct {
		goto aV
	}
	L = ct
aW:
	lm = base.B2i32(q < L)
	if q < L {
		goto aX
	}
	iu = L
aY:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(iu)
	if aD < q {
		goto aZ
	}
	iv = q
a0:
	if q < L {
		goto a1
	}
	iw = iv
a2:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(iw)
	ix = c + 3
	if ix == h {
		goto d
	}
	iy = 0
	ew = c + 2
	ex = ix
	ez = iy
	eB = iy
	iz = ew
	aE = ex
	ey = ez
	eA = eB
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	iA = int32(*(*int8)(unsafe.Add(a, uint32(iz))))
	if iA <= eC {
		iI = eA
		goto r
	}
	cu = ey
	iB = iA
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = c + cu
	*(*uint8)(unsafe.Add(a, uint32(iC+3))) = uint8(iB)
	if cu == -2 {
		iG = c
		goto a5
	}
	iD = 1
	iE = cu - iD
	iF = int32(*(*int8)(unsafe.Add(a, uint32(iC+iD))))
	if eC < iF {
		cu = iE
		iB = iF
		goto a4
	}
	iG = c + iE + 3
a5:
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(eC)
	iH = eA + 1
	if iH != 8 {
		iI = iH
		goto r
	}
	x = base.B2i32(aE+1 == h)
b:
	d = h + 1
	switch e - d {
	case 0, 1:
		goto e
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	default:
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if c0 < cZ {
		goto ba
	}
	aK = c0
bb:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if r < aK {
		goto bc
	}
	jd = r
bd:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(jd)
	if cZ < c0 {
		goto be
	}
	P = c0
bf:
	lp = base.B2i32(r < P)
	if r < P {
		goto bg
	}
	je = P
bh:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(je)
	if aK < r {
		goto bi
	}
	jf = r
bj:
	if r < P {
		goto bk
	}
	jg = jf
bl:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(jg)
	jh = h + 4
	if jh == e {
		goto e
	}
	ji = 0
	eD = h + 3
	eE = jh
	eG = ji
	eI = ji
	jj = eD
	aL = eE
	eF = eG
	eH = eI
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	jk = int32(*(*int8)(unsafe.Add(a, uint32(jj))))
	if jk <= eJ {
		js = eH
		goto s
	}
	c1 = eF
	jl = jk
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = d + c1
	*(*uint8)(unsafe.Add(a, uint32(jm+3))) = uint8(jl)
	if c1 == -2 {
		jq = d
		goto bo
	}
	jn = 1
	jo = c1 - jn
	jp = int32(*(*int8)(unsafe.Add(a, uint32(jm+jn))))
	if eJ < jp {
		c1 = jo
		jl = jp
		goto bn
	}
	jq = d + jo + 3
bo:
	*(*uint8)(unsafe.Add(a, uint32(jq))) = uint8(eJ)
	jr = eH + 1
	if jr != 8 {
		js = jr
		goto s
	}
	Q = base.B2i32(aL+1 == e)
c:
	if Q != 0 {
		goto bp
	}
	if x == 0 {
		goto q
	}
	aO = d
	aP = ao
	aQ = X
	goto f
z:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if bb < ba {
		goto bq
	}
	fc = bb
br:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(fc)
	if ba < bb {
		goto bs
	}
	fd = bb
bt:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fd)
	z = e - 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if bd < bc {
		goto bu
	}
	fe = bd
bv:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(fe)
	if bc < bd {
		goto bw
	}
	ff = bd
bx:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ff)
	be = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if bf < be {
		goto by
	}
	fg = bf
bz:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(fg)
	if be < bf {
		goto bA
	}
	bg = bf
bB:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if bh < bg {
		goto bC
	}
	fh = bh
bD:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(fh)
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bg < bh {
		goto bE
	}
	fi = bh
bF:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(fi)
	bi = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if bj < bi {
		goto bG
	}
	fj = bj
bH:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(fj)
	bk = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if aa < bk {
		goto bI
	}
	ab = aa
bJ:
	if bi < bj {
		goto bK
	}
	A = bj
bL:
	if A < ab {
		goto bM
	}
	fk = A
bN:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(fk)
	bl = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if bk < aa {
		goto bO
	}
	bm = aa
bP:
	if bm < bl {
		goto bQ
	}
	fl = bl
bR:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fl)
	if ab < A {
		goto bS
	}
	bn = A
bT:
	if bl < bm {
		goto bU
	}
	ac = bl
bV:
	if ac < bn {
		goto bW
	}
	fm = ac
bX:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(fm)
	if bn < ac {
		goto bY
	}
	fn = ac
bZ:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(fn)
	goto a
y:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if a2 < a1 {
		goto b0
	}
	e4 = a2
b1:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(e4)
	if a1 < a2 {
		goto b2
	}
	e5 = a2
b3:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e5)
	a3 = e - 1
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if a5 < a4 {
		goto b4
	}
	e6 = a5
b5:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(e6)
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if a4 < a5 {
		goto b6
	}
	Y = a5
b7:
	if Y < a6 {
		goto b8
	}
	e7 = Y
b9:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e7)
	if a6 < Y {
		goto ca
	}
	e8 = Y
cb:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e8)
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if a8 < a7 {
		goto cc
	}
	e9 = a8
cd:
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(e9)
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if a7 < a8 {
		goto ce
	}
	Z = a8
cf:
	if Z < a9 {
		goto cg
	}
	fa = Z
ch:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(fa)
	if a9 < Z {
		goto ci
	}
	fb = Z
cj:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(fb)
	goto a
x:
	aU = e - 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if aW < aV {
		goto ck
	}
	eZ = aW
cl:
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(eZ)
	if aV < aW {
		goto cm
	}
	e0 = aW
cn:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e0)
	aX = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if aY < aX {
		goto co
	}
	e1 = aY
cp:
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(e1)
	if aX < aY {
		goto cq
	}
	aZ = aY
cr:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if a0 < aZ {
		goto cs
	}
	e2 = a0
ct:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e2)
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aZ < a0 {
		goto cu
	}
	e3 = a0
cv:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e3)
	goto a
w:
	eW = e - 1
	eX = int32(*(*int8)(unsafe.Add(a, uint32(eW))))
	eY = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if eY <= eX {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eX)
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(eY)
	goto a
ck:
	eZ = aV
	goto cl
cm:
	e0 = aV
	goto cn
co:
	e1 = aX
	goto cp
cq:
	aZ = aX
	goto cr
cs:
	e2 = aZ
	goto ct
cu:
	e3 = ka
	goto cv
b0:
	e4 = a1
	goto b1
b2:
	e5 = a1
	goto b3
b4:
	e6 = a4
	goto b5
b6:
	Y = a4
	goto b7
b8:
	e7 = a6
	goto b9
ca:
	e8 = a6
	goto cb
cc:
	e9 = a7
	goto cd
ce:
	Z = a7
	goto cf
cg:
	fa = a9
	goto ch
ci:
	fb = a9
	goto cj
bq:
	fc = ba
	goto br
bs:
	fd = ba
	goto bt
bu:
	fe = bc
	goto bv
bw:
	ff = bc
	goto bx
by:
	fg = be
	goto bz
bA:
	bg = be
	goto bB
bC:
	fh = bg
	goto bD
bE:
	fi = kb
	goto bF
bG:
	fj = bi
	goto bH
bI:
	ab = bk
	goto bJ
bK:
	A = bi
	goto bL
bM:
	fk = ab
	goto bN
bO:
	bm = bk
	goto bP
bQ:
	fl = aa
	goto bR
bS:
	bn = ab
	goto bT
bU:
	ac = bm
	goto bV
bW:
	fm = bn
	goto bX
bY:
	fn = A
	goto bZ
A:
	fo = 1
	B = c + fo
	fp = base.B2i32(c == e) | base.B2i32(B == e)
	if X&fo != 0 {
		goto cw
	}
	if fp != 0 {
		goto a
	}
	if (c-e)&1 != 0 {
		goto cx
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	fG = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if dv < fG {
		goto cy
	}
cz:
	fK = B
	dw = c + 2
cA:
	if c == e-2 {
		goto a
	}
	dy = dw + 1
	dA = fK
	dB = dw
	dx = dy
	dz = dA
	t = dB
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	if dC < fL {
		goto cC
	}
cD:
	dI = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	fP = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if dI < fP {
		goto cE
	}
cF:
	fT = 2
	fU = t + fT
	if e != fU {
		dy = dx + fT
		dA = t + 1
		dB = fU
		dx = dy
		dz = dA
		t = dB
		goto cB
	}
	goto a
cw:
	if fp != 0 {
		goto a
	}
	if (c-e)&1 != 0 {
		goto cG
	}
	dg = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if dg < fq {
		goto cH
	}
cI:
	fu = B
	di = c + 2
cJ:
	if c == e-2 {
		goto a
	}
	dk = di + 1
	dm = fu
	dn = di
	dj = dk
	dl = dm
	s = dn
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	fv = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	if do < fv {
		goto cL
	}
cM:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	fA = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if dt < fA {
		goto cN
	}
cO:
	fE = 2
	fF = s + fE
	if e != fF {
		dk = dj + fE
		dm = s + 1
		dn = fF
		dj = dk
		dl = dm
		s = dn
		goto cK
	}
	goto a
cG:
	fu = c
	di = B
	goto cJ
cH:
	fr = fq
	dh = 0
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = c + dh
	*(*uint8)(unsafe.Add(a, uint32(fs+1))) = uint8(fr)
	if dh == 0 {
		goto cQ
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(fs-1))))
	if dg < ft {
		fr = ft
		dh = -1
		goto cP
	}
cQ:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dg)
	goto cI
cL:
	dp = s
	dq = dl
	dr = fv
	fw = dp
	bo = dq
	fx = dr
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(fx)
	if c == bo {
		fz = c
		goto cS
	}
	ds = bo - 1
	fy = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	if do < fy {
		dp = bo
		dq = ds
		dr = fy
		fw = dp
		bo = dq
		fx = dr
		goto cR
	}
	fz = ds + 1
cS:
	*(*uint8)(unsafe.Add(a, uint32(fz))) = uint8(do)
	goto cM
cN:
	bp = dj
	fB = fA
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(fB)
	du = bp - 1
	if c == du {
		goto cU
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(bp-2))))
	if dt < fC {
		bp = du
		fB = fC
		goto cT
	}
	fD = du
cV:
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(dt)
	goto cO
cU:
	fD = c
	goto cV
cx:
	fK = c
	dw = B
	goto cA
cy:
	fH = fG
	bq = B
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(fH)
	fI = bq - 1
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(bq-2))))
	if dv < fJ {
		fH = fJ
		bq = fI
		goto cW
	}
	*(*uint8)(unsafe.Add(a, uint32(fI))) = uint8(dv)
	goto cz
cC:
	dD = t
	dF = dz
	dG = fL
	fM = dD
	dE = dF
	fN = dG
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(fM))) = uint8(fN)
	dH = dE - 1
	fO = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	if dC < fO {
		dD = dE
		dF = dH
		dG = fO
		fM = dD
		dE = dF
		fN = dG
		goto cX
	}
	*(*uint8)(unsafe.Add(a, uint32(dH+1))) = uint8(dC)
	goto cD
cE:
	br = dx
	fQ = fP
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(fQ)
	fR = br - 1
	fS = int32(*(*int8)(unsafe.Add(a, uint32(br-2))))
	if dI < fS {
		br = fR
		fQ = fS
		goto cY
	}
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(dI)
	goto cF
B:
	if c == e {
		goto a
	}
	if c != e {
		goto cZ
	}
c0:
	goto a
cZ:
	i = e - c
	if i < 2 {
		goto t
	}
	fV = 1
	dJ = i + i&fV - fV
	if 0 < dJ {
		goto c1
	}
c2:
	gb = 1
	gc = int32(uint32(i-2) >> (uint(gb) % 32))
	gd = c + gc
	ge = int32(*(*int8)(unsafe.Add(a, uint32(gd))))
	gf = e - gb
	dO = int32(*(*int8)(unsafe.Add(a, uint32(gf))))
	if dO <= ge {
		goto t
	}
	dQ = gc
	dS = gd
	dT = gf
	dU = ge
	dP = dQ
	dR = dS
	gg = dT
	gh = dU
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(gg))) = uint8(gh)
	if dP == 0 {
		goto c4
	}
	gi = 1
	gj = int32(uint32(dP-gi) >> (uint(gi) % 32))
	gk = c + gj
	gl = int32(*(*int8)(unsafe.Add(a, uint32(gk))))
	if gl < dO {
		dQ = gj
		dS = gk
		dT = dR
		dU = gl
		dP = dQ
		dR = dS
		gg = dT
		gh = dU
		goto c3
	}
c4:
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(dO)
t:
	if e != e {
		goto c5
	}
c6:
	if 2 <= i {
		goto c7
	}
c8:
	goto c0
c1:
	fW = 2
	fX = dJ - fW
	fY = int32(uint32(fX) >> 1)
	kc = base.I32_div_s(fX, fW)
	u = kc
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(dJ == 1)|base.B2i32(uint32(fY) < uint32(u)) != 0 {
		goto u
	}
	fZ = 1
	f0 = u << (uint(fZ) % 32)
	f1 = f0 | fZ
	kd = int32(*(*int8)(unsafe.Add(a, uint32(f1+c))))
	ke = int32(*(*int8)(unsafe.Add(a, uint32(f0+c+2))))
	f2 = f1 + base.B2i32(kd < ke)
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(c+f2))))
	dK = int32(*(*int8)(unsafe.Add(a, uint32(c+u))))
	if f3 < dK {
		goto u
	}
	dL = f2
	dM = u
	dN = f3
	ad = dL
	f4 = dM
	f5 = dN
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(f4+c))) = uint8(f5)
	if fY < ad {
		goto db
	}
	f6 = 1
	f7 = ad << (uint(f6) % 32)
	f8 = f7 | f6
	kf = int32(*(*int8)(unsafe.Add(a, uint32(f8+c))))
	kg = int32(*(*int8)(unsafe.Add(a, uint32(f7+c+2))))
	f9 = f8 + base.B2i32(kf < kg)
	ga = int32(*(*int8)(unsafe.Add(a, uint32(c+f9))))
	if dK <= ga {
		dL = f9
		dM = ad
		dN = ga
		ad = dL
		f4 = dM
		f5 = dN
		goto da
	}
db:
	*(*uint8)(unsafe.Add(a, uint32(ad+c))) = uint8(dK)
u:
	if 0 < u {
		u = u - 1
		goto c9
	}
	goto c2
c5:
	gm = 2
	bs = e
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	gn = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if gn <= ae {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(gn)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ae)
	if i < gm {
		goto g
	}
	if i != 2 {
		goto dd
	}
	dV = 1
de:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(dV+c))))
	if gq < ae {
		goto g
	}
	dW = dV
	dX = 0
	dY = gq
	af = dW
	gr = dX
	gs = dY
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(gr+c))) = uint8(gs)
	if int32(uint32(i-gm)>>1) < af {
		goto dg
	}
	gt = 1
	gu = af << (uint(gt) % 32)
	dZ = gu | gt
	d0 = gu + 2
	if d0 < i {
		goto dh
	}
	d1 = dZ
di:
	gw = int32(*(*int8)(unsafe.Add(a, uint32(d1+c))))
	if ae <= gw {
		dW = d1
		dX = af
		dY = gw
		af = dW
		gr = dX
		gs = dY
		goto df
	}
dg:
	*(*uint8)(unsafe.Add(a, uint32(af+c))) = uint8(ae)
g:
	gx = bs + 1
	if gx != e {
		bs = gx
		goto dc
	}
	goto c6
dd:
	kh = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	ki = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if kh < ki {
		goto dj
	}
	gp = 1
dk:
	dV = gp
	goto de
dj:
	gp = 2
	goto dk
dh:
	kj = int32(*(*int8)(unsafe.Add(a, uint32(dZ+c))))
	kk = int32(*(*int8)(unsafe.Add(a, uint32(d0+c))))
	if kj < kk {
		goto dl
	}
	gv = dZ
dm:
	d1 = gv
	goto di
dl:
	gv = d0
	goto dm
c7:
	gy = e
	ag = i
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d2 = 0
	d3 = c
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 1
	gA = d2 << (uint(d4) % 32)
	gB = gA | d4
	gC = d2 + d3
	bt = gC + d4
	gD = gA + 2
	if ag <= gD {
		goto dp
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	gE = gC + 2
	ai = int32(*(*int8)(unsafe.Add(a, uint32(gE))))
	km = base.B2i32(ah < ai)
	if ah < ai {
		goto dq
	}
	gF = gB
dr:
	if ah < ai {
		goto ds
	}
	gG = bt
dt:
	if ai < ah {
		goto du
	}
	gH = ai
dv:
	l = gG
	d5 = gF
	gI = gH
dw:
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(gI)
	if d5 <= int32(uint32(ag-2)>>1) {
		d2 = d5
		d3 = l
		goto do
	}
	bu = gy - 1
	if bu == l {
		goto dx
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kn)
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(gz)
	gJ = l - c + 1
	if gJ < 2 {
		goto h
	}
	gK = int32(uint32(gJ-2) >> 1)
	gL = c + gK
	gM = int32(*(*int8)(unsafe.Add(a, uint32(gL))))
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if d6 <= gM {
		goto h
	}
	d7 = l
	d9 = gK
	ea = gM
	ec = gL
	gN = d7
	d8 = d9
	gO = ea
	eb = ec
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(gO)
	if d8 == 0 {
		goto dz
	}
	gP = 1
	gQ = int32(uint32(d8-gP) >> (uint(gP) % 32))
	gR = c + gQ
	gS = int32(*(*int8)(unsafe.Add(a, uint32(gR))))
	if gS < d6 {
		d7 = eb
		d9 = gQ
		ea = gS
		ec = gR
		gN = d7
		d8 = d9
		gO = ea
		eb = ec
		goto dy
	}
dz:
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(d6)
h:
	if 2 < ag {
		gy = bu
		ag = ag - 1
		goto dn
	}
	goto c8
dp:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	l = bt
	d5 = gB
	gI = kl
	goto dw
dq:
	gF = gD
	goto dr
ds:
	gG = gE
	goto dt
du:
	gH = ah
	goto dv
dx:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(gz)
	goto h
C:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bw = base.I32_extend8_s(gT)
	if bw < bv {
		goto dA
	}
	gU = bw
dB:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gU)
	if bv < bw {
		goto dC
	}
	gV = bw
dD:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gV)
	bx = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if by < bx {
		goto dE
	}
	gW = by
dF:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gW)
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if bx < by {
		goto dG
	}
	aj = by
dH:
	kp = base.B2i32(aj < bz)
	if aj < bz {
		goto dI
	}
	gX = bz
dJ:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gX)
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj < bz {
		goto dK
	}
	gY = aj
dL:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gY)
	v = g - 1
	bA = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	if bB < bA {
		goto dM
	}
	gZ = bB
dN:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(gZ)
	if bA < bB {
		goto dO
	}
	g0 = bB
dP:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(g0)
	bC = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if bD < bC {
		goto dQ
	}
	g1 = bD
dR:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(g1)
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if bC < bD {
		goto dS
	}
	ak = bD
dT:
	ks = base.B2i32(ak < bE)
	if ak < bE {
		goto dU
	}
	g2 = bE
dV:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(g2)
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak < bE {
		goto dW
	}
	g3 = ak
dX:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(g3)
	bF = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if bG < bF {
		goto dY
	}
	g4 = bG
dZ:
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(g4)
	if bF < bG {
		goto d0
	}
	g5 = bG
d1:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(g5)
	bH = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if bI < bH {
		goto d2
	}
	g6 = bI
d3:
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(g6)
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if bH < bI {
		goto d4
	}
	al = bI
d5:
	kv = base.B2i32(al < bJ)
	if al < bJ {
		goto d6
	}
	g7 = bJ
d7:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(g7)
	n = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if al < bJ {
		goto d8
	}
	g8 = al
d9:
	bL = base.I32_extend8_s(g8)
	if bK < bL {
		goto ea
	}
	C = bL
eb:
	kx = base.B2i32(n < C)
	if n < C {
		goto ec
	}
	g9 = C
ed:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(g9)
	if bL < bK {
		goto ee
	}
	am = bL
ef:
	if am < n {
		goto eg
	}
	ha = n
eh:
	if n < C {
		goto ei
	}
	ed = ha
ej:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ed)
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ed)
	if n < am {
		goto ek
	}
	hb = n
el:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(hb)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ky)
	goto P
dA:
	gU = bv
	goto dB
dC:
	gV = bv
	goto dD
dE:
	gW = bx
	goto dF
dG:
	aj = bx
	goto dH
dI:
	gX = ko
	goto dJ
dK:
	gY = kq
	goto dL
dM:
	gZ = bA
	goto dN
dO:
	g0 = bA
	goto dP
dQ:
	g1 = bC
	goto dR
dS:
	ak = bC
	goto dT
dU:
	g2 = kr
	goto dV
dW:
	g3 = kt
	goto dX
dY:
	g4 = bF
	goto dZ
d0:
	g5 = bF
	goto d1
d2:
	g6 = bH
	goto d3
d4:
	al = bH
	goto d5
d6:
	g7 = ku
	goto d7
d8:
	g8 = kw
	goto d9
ea:
	C = bK
	goto eb
ec:
	g9 = n
	goto ed
ee:
	am = bK
	goto ef
eg:
	ha = am
	goto eh
ei:
	ed = C
	goto ej
ek:
	hb = am
	goto el
D:
	hc = bM
	goto E
F:
	hd = bM
	goto G
H:
	he = bO
	goto I
J:
	an = bO
	goto K
L:
	hf = kz
	goto M
N:
	hg = kB
	goto O
i:
	goto Z
Q:
	D = c + 1
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(D) {
		w = D
		goto j
	}
	kE = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if kE <= o {
		D = D + 1
		goto em
	}
	w = D
	goto j
S:
	hk = e
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = hk - 1
	kG = int32(*(*int8)(unsafe.Add(a, uint32(ef))))
	if o < kG {
		hk = ef
		goto en
	}
	bR = ef
	goto T
U:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	hl = kH
	eg = w
	eh = bR
	hm = kI
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(hl)
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(hm)
	hn = eg
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = hn + 1
	ho = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if ho <= o {
		hn = ap
		goto ep
	}
	hp = eh
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = hp - 1
	hq = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	if o < hq {
		hp = bS
		goto eq
	}
	if uint32(ap) < uint32(bS) {
		hl = hq
		eg = ap
		eh = bS
		hm = ho
		goto eo
	}
	ei = ap
	goto V
W:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(kJ)
	goto X
aa:
	E = c + 1
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(E) {
		p = E
		goto k
	}
	kL = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if kL <= f {
		E = E + 1
		goto er
	}
	p = E
	goto k
ac:
	hs = e
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = hs - 1
	kN = int32(*(*int8)(unsafe.Add(a, uint32(el))))
	if f < kN {
		hs = el
		goto es
	}
	aq = el
	goto ad
ae:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(kP)
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(kO)
	bT = p + 1
	goto af
ar:
	hF = 64
	hG = eo - 63
	if y != 0 {
		au = ar
		eq = as
		hM = en
		hN = hF
		c9 = y
		jR = j
		av = hG
		goto ay
	}
	hH = ar
	bW = as
	at = hG
	hI = en
	hJ = hF
	jG = j
	goto at
ag:
	hz = hu
	hA = em
	hB = bT
	hC = 1
	jF = eK
	goto as
ai:
	jv = 0
	F = bV
	R = jv
	jw = jv
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	kR = int32(*(*int8)(unsafe.Add(a, uint32(F+1))))
	kS = int32(*(*int8)(unsafe.Add(a, uint32(F+2))))
	kT = int32(*(*int8)(unsafe.Add(a, uint32(F+3))))
	jx = base.I64_extend_i32_u(base.B2i32(f <= kQ))<<(uint(R)%64) | jw | base.I64_extend_i32_u(base.B2i32(f <= kR))<<(uint(R+1)%64) | base.I64_extend_i32_u(base.B2i32(f <= kS))<<(uint(R+2)%64) | base.I64_extend_i32_u(base.B2i32(f <= kT))<<(uint(R+3)%64)
	jy = R + 4
	if jy != 64 {
		F = F + 4
		R = jy
		jw = jx
		goto et
	}
	c2 = jx
	goto aj
ak:
	jz = 0
	G = bU
	S = jz
	jA = jz
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	kV = int32(*(*int8)(unsafe.Add(a, uint32(G-1))))
	kW = int32(*(*int8)(unsafe.Add(a, uint32(G-2))))
	kX = int32(*(*int8)(unsafe.Add(a, uint32(G-3))))
	jB = base.I64_extend_i32_u(base.B2i32(kU < f))<<(uint(S)%64) | jA | base.I64_extend_i32_u(base.B2i32(kV < f))<<(uint(S+1)%64) | base.I64_extend_i32_u(base.B2i32(kW < f))<<(uint(S+2)%64) | base.I64_extend_i32_u(base.B2i32(kX < f))<<(uint(S+3)%64)
	jC = S + 4
	if jC != 64 {
		G = G - 4
		S = jC
		jA = jB
		goto eu
	}
	c3 = jB
	goto al
an:
	hx = -64
	goto ao
ap:
	hy = 64
	goto aq
au:
	eQ = 0
	goto m
av:
	H = bW
	T = c8
	jJ = c8
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	k1 = int32(*(*int8)(unsafe.Add(a, uint32(H+1))))
	k2 = int32(*(*int8)(unsafe.Add(a, uint32(H+2))))
	k3 = int32(*(*int8)(unsafe.Add(a, uint32(H+3))))
	eN = base.I64_extend_i32_u(base.B2i32(f <= k0))<<(uint(T)%64) | jJ | base.I64_extend_i32_u(base.B2i32(f <= k1))<<(uint(T+1)%64) | base.I64_extend_i32_u(base.B2i32(f <= k2))<<(uint(T+2)%64) | base.I64_extend_i32_u(base.B2i32(f <= k3))<<(uint(T+3)%64)
	hK = H + 4
	eO = T + 4
	if eO != jH&2147483644 {
		H = hK
		T = eO
		jJ = eN
		goto ev
	}
	if jI == 0 {
		eQ = eN
		goto m
	}
	hL = hK
	jK = eO
	jL = eN
	goto aw
az:
	I = au
	U = da
	jU = da
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	k6 = int32(*(*int8)(unsafe.Add(a, uint32(I-1))))
	k7 = int32(*(*int8)(unsafe.Add(a, uint32(I-2))))
	k8 = int32(*(*int8)(unsafe.Add(a, uint32(I-3))))
	eR = base.I64_extend_i32_u(base.B2i32(k5 < f))<<(uint(U)%64) | jU | base.I64_extend_i32_u(base.B2i32(k6 < f))<<(uint(U+1)%64) | base.I64_extend_i32_u(base.B2i32(k7 < f))<<(uint(U+2)%64) | base.I64_extend_i32_u(base.B2i32(k8 < f))<<(uint(U+3)%64)
	hP = I - 4
	eS = U + 4
	if eS != jS&2147483644 {
		I = hP
		U = eS
		jU = eR
		goto ew
	}
	if jT == 0 {
		aM = eR
		goto n
	}
	hQ = hP
	jV = eS
	jW = eR
	goto aA
aD:
	hT = av
	goto aE
aF:
	hV = hN
	goto aG
aH:
	aw = hU
	eU = aN
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = -1
	hW = base.I32_wrap_i64(base.I64_clz(eU)) ^ 63
	j5 = eU & (j4<<(uint(base.I64_extend_i32_u(hW))%64) ^ j4)
	et = hW + es
	if et != aw {
		goto ey
	}
ez:
	hX = aw - 1
	if base.B2i32(j5 == 0) == 0 {
		aw = hX
		eU = j5
		goto ex
	}
	ev = hX + 1
	goto p
ey:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(lf)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(le)
	goto ez
aJ:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(lh)
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(lg)
	goto aK
aL:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(li)
	goto aM
q:
	m.StepsLeft = b - 1
	Fn582(m, c, h, ao, hi)
	a = m.M
	b = m.StepsLeft
	aO = h + 1
	aP = ao
	aQ = 0
	goto f
d:
	x = 1
	goto b
aQ:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if cf < ce {
		goto eA
	}
	ih = cf
eB:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ih)
	if ce < cf {
		goto eC
	}
	ii = cf
eD:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ii)
	J = h - 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	ch = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if ch < cg {
		goto eE
	}
	ij = ch
eF:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ij)
	if cg < ch {
		goto eG
	}
	ik = ch
eH:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ik)
	ci = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if cj < ci {
		goto eI
	}
	il = cj
eJ:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(il)
	if ci < cj {
		goto eK
	}
	ck = cj
eL:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if cl < ck {
		goto eM
	}
	im = cl
eN:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(im)
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ck < cl {
		goto eO
	}
	in = cl
eP:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(in)
	cm = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	cn = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if cn < cm {
		goto eQ
	}
	io = cn
eR:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(io)
	co = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if aA < co {
		goto eS
	}
	aB = aA
eT:
	if cm < cn {
		goto eU
	}
	K = cn
eV:
	if K < aB {
		goto eW
	}
	ip = K
eX:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ip)
	cp = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if co < aA {
		goto eY
	}
	cq = aA
eZ:
	if cq < cp {
		goto e0
	}
	iq = cp
e1:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(iq)
	if aB < K {
		goto e2
	}
	cr = K
e3:
	if cp < cq {
		goto e4
	}
	aC = cp
e5:
	if aC < cr {
		goto e6
	}
	ir = aC
e7:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ir)
	if cr < aC {
		goto e8
	}
	is = aC
e9:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(is)
	x = 1
	goto b
aP:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if b6 < b5 {
		goto fa
	}
	h8 = b6
fb:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(h8)
	if b5 < b6 {
		goto fc
	}
	h9 = b6
fd:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h9)
	b7 = h - 1
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	if b9 < b8 {
		goto fe
	}
	ia = b9
ff:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(ia)
	ca = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if b8 < b9 {
		goto fg
	}
	ay = b9
fh:
	if ay < ca {
		goto fi
	}
	ib = ay
fj:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ib)
	if ca < ay {
		goto fk
	}
	ic = ay
fl:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ic)
	cb = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	if cc < cb {
		goto fm
	}
	id = cc
fn:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(id)
	cd = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if cb < cc {
		goto fo
	}
	az = cc
fp:
	if az < cd {
		goto fq
	}
	ie = az
fr:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ie)
	if cd < az {
		goto fs
	}
	ig = az
ft:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ig)
	x = 1
	goto b
aO:
	bY = h - 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	if b0 < bZ {
		goto fu
	}
	h3 = b0
fv:
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(h3)
	if bZ < b0 {
		goto fw
	}
	h4 = b0
fx:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h4)
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if b2 < b1 {
		goto fy
	}
	h5 = b2
fz:
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(h5)
	if b1 < b2 {
		goto fA
	}
	b3 = b2
fB:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if b4 < b3 {
		goto fC
	}
	h6 = b4
fD:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h6)
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b3 < b4 {
		goto fE
	}
	h7 = b4
fF:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h7)
	x = 1
	goto b
aN:
	h0 = h - 1
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(h0))))
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if h2 <= h1 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h1)
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(h2)
	x = 1
	goto b
fu:
	h3 = bZ
	goto fv
fw:
	h4 = bZ
	goto fx
fy:
	h5 = b1
	goto fz
fA:
	b3 = b1
	goto fB
fC:
	h6 = b3
	goto fD
fE:
	h7 = lk
	goto fF
fa:
	h8 = b5
	goto fb
fc:
	h9 = b5
	goto fd
fe:
	ia = b8
	goto ff
fg:
	ay = b8
	goto fh
fi:
	ib = ca
	goto fj
fk:
	ic = ca
	goto fl
fm:
	id = cb
	goto fn
fo:
	az = cb
	goto fp
fq:
	ie = cd
	goto fr
fs:
	ig = cd
	goto ft
eA:
	ih = ce
	goto eB
eC:
	ii = ce
	goto eD
eE:
	ij = cg
	goto eF
eG:
	ik = cg
	goto eH
eI:
	il = ci
	goto eJ
eK:
	ck = ci
	goto eL
eM:
	im = ck
	goto eN
eO:
	in = ll
	goto eP
eQ:
	io = cm
	goto eR
eS:
	aB = co
	goto eT
eU:
	K = cm
	goto eV
eW:
	ip = aB
	goto eX
eY:
	cq = co
	goto eZ
e0:
	iq = aA
	goto e1
e2:
	cr = aB
	goto e3
e4:
	aC = cq
	goto e5
e6:
	ir = cr
	goto e7
e8:
	is = K
	goto e9
aR:
	aD = cs
	goto aS
aT:
	it = aD
	goto aU
aV:
	L = cs
	goto aW
aX:
	iu = q
	goto aY
aZ:
	iv = aD
	goto a0
a1:
	iw = L
	goto a2
r:
	iJ = 1
	iK = aE + iJ
	if iK != h {
		ew = aE
		ex = iK
		ez = ey + iJ
		eB = iI
		iz = ew
		aE = ex
		ey = ez
		eA = eB
		goto a3
	}
	goto d
e:
	Q = 1
	goto c
a9:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if cM < cL {
		goto fG
	}
	i1 = cM
fH:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(i1)
	if cL < cM {
		goto fI
	}
	i2 = cM
fJ:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i2)
	N = e - 1
	cN = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if cO < cN {
		goto fK
	}
	i3 = cO
fL:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(i3)
	if cN < cO {
		goto fM
	}
	i4 = cO
fN:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(i4)
	cP = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if cQ < cP {
		goto fO
	}
	i5 = cQ
fP:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(i5)
	if cP < cQ {
		goto fQ
	}
	cR = cQ
fR:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if cS < cR {
		goto fS
	}
	i6 = cS
fT:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(i6)
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cR < cS {
		goto fU
	}
	i7 = cS
fV:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(i7)
	cT = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	cU = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if cU < cT {
		goto fW
	}
	i8 = cU
fX:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(i8)
	cV = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if aH < cV {
		goto fY
	}
	aI = aH
fZ:
	if cT < cU {
		goto f0
	}
	O = cU
f1:
	if O < aI {
		goto f2
	}
	i9 = O
f3:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(i9)
	cW = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if cV < aH {
		goto f4
	}
	cX = aH
f5:
	if cX < cW {
		goto f6
	}
	ja = cW
f7:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ja)
	if aI < O {
		goto f8
	}
	cY = O
f9:
	if cW < cX {
		goto ga
	}
	aJ = cW
gb:
	if aJ < cY {
		goto gc
	}
	jb = aJ
gd:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(jb)
	if cY < aJ {
		goto ge
	}
	jc = aJ
gf:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(jc)
	Q = 1
	goto c
a8:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if cD < cC {
		goto gg
	}
	iT = cD
gh:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(iT)
	if cC < cD {
		goto gi
	}
	iU = cD
gj:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iU)
	cE = e - 1
	cF = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	cG = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	if cG < cF {
		goto gk
	}
	iV = cG
gl:
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(iV)
	cH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if cF < cG {
		goto gm
	}
	aF = cG
gn:
	if aF < cH {
		goto gp
	}
	iW = aF
gq:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iW)
	if cH < aF {
		goto gr
	}
	iX = aF
gs:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iX)
	cI = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	if cJ < cI {
		goto gt
	}
	iY = cJ
gu:
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(iY)
	cK = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if cI < cJ {
		goto gv
	}
	aG = cJ
gw:
	if aG < cK {
		goto gx
	}
	iZ = aG
gy:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(iZ)
	if cK < aG {
		goto gz
	}
	i0 = aG
gA:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(i0)
	Q = 1
	goto c
a7:
	cv = e - 1
	cw = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	if cx < cw {
		goto gB
	}
	iO = cx
gC:
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(iO)
	if cw < cx {
		goto gD
	}
	iP = cx
gE:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iP)
	cy = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if cz < cy {
		goto gF
	}
	iQ = cz
gG:
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(iQ)
	if cy < cz {
		goto gH
	}
	cA = cz
gI:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if cB < cA {
		goto gJ
	}
	iR = cB
gK:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iR)
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cA < cB {
		goto gL
	}
	iS = cB
gM:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iS)
	Q = 1
	goto c
a6:
	iL = e - 1
	iM = int32(*(*int8)(unsafe.Add(a, uint32(iL))))
	iN = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if iN <= iM {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iM)
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(iN)
	Q = 1
	goto c
gB:
	iO = cw
	goto gC
gD:
	iP = cw
	goto gE
gF:
	iQ = cy
	goto gG
gH:
	cA = cy
	goto gI
gJ:
	iR = cA
	goto gK
gL:
	iS = ln
	goto gM
gg:
	iT = cC
	goto gh
gi:
	iU = cC
	goto gj
gk:
	iV = cF
	goto gl
gm:
	aF = cF
	goto gn
gp:
	iW = cH
	goto gq
gr:
	iX = cH
	goto gs
gt:
	iY = cI
	goto gu
gv:
	aG = cI
	goto gw
gx:
	iZ = cK
	goto gy
gz:
	i0 = cK
	goto gA
fG:
	i1 = cL
	goto fH
fI:
	i2 = cL
	goto fJ
fK:
	i3 = cN
	goto fL
fM:
	i4 = cN
	goto fN
fO:
	i5 = cP
	goto fP
fQ:
	cR = cP
	goto fR
fS:
	i6 = cR
	goto fT
fU:
	i7 = lo
	goto fV
fW:
	i8 = cT
	goto fX
fY:
	aI = cV
	goto fZ
f0:
	O = cT
	goto f1
f2:
	i9 = aI
	goto f3
f4:
	cX = cV
	goto f5
f6:
	ja = aH
	goto f7
f8:
	cY = aI
	goto f9
ga:
	aJ = cX
	goto gb
gc:
	jb = cY
	goto gd
ge:
	jc = O
	goto gf
ba:
	aK = cZ
	goto bb
bc:
	jd = aK
	goto bd
be:
	P = cZ
	goto bf
bg:
	je = r
	goto bh
bi:
	jf = aK
	goto bj
bk:
	jg = P
	goto bl
s:
	jt = 1
	ju = aL + jt
	if ju != e {
		eD = aL
		eE = ju
		eG = eF + jt
		eI = js
		jj = eD
		aL = eE
		eF = eG
		eH = eI
		goto bm
	}
	goto e
bp:
	if x == 0 {
		aO = c
		e = h
		aP = ao
		aQ = X
		goto f
	}
	goto a
	goto a
}
func Fn585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j7, X, aP, e, aQ, aR, k, aS, aT, c, de, Y, aU, eV, eW, eX int32
	var aV, aW, aX, eY, eZ, aY, aZ, e0, a0, a1, e1, j8, e2, a2, a3, e3 int32
	var e4, a4, a5, a6, e5, a7, Z, e6, e7, a8, a9, e8, ba, aa, e9, fa int32
	var bb, bc, fb, fc, A, bd, be, fd, fe, bf, bg, ff, bh, bi, fg, j9 int32
	var fh, bj, bk, fi, bl, ab, ac, B, fj, bm, bn, fk, bo, ad, fl, fm int32
	var fn, C, fo, df, fp, fq, dg, fr, fs, ft, dh, di, dj, dk, dl, t int32
	var dm, dn, fu, fv, do, bp, dp, fw, dq, dr, fx, fy, ds, fz, bq, fA int32
	var dt, fB, fC, fD, fE, du, fF, fG, br, fH, fI, fJ, dv, dw, dx, dy int32
	var dz, u, dA, dB, fK, fL, dC, dD, dE, fM, dF, dG, fN, dH, fO, bs int32
	var fP, fQ, fR, fS, fT, i, fU, dI, fV, fW, fX, ka, v, fY, fZ, f0 int32
	var kb, kc, f1, f2, dJ, ae, dK, f3, dL, f4, dM, f5, f6, f7, kd, ke int32
	var f8, f9, ga, gb, gc, gd, ge, dN, dO, dP, dQ, dR, gf, dS, gg, dT int32
	var gh, gi, gj, gk, gl, bt, af, gm, kf, kg, gn, dU, gp, ag, dV, gq int32
	var dW, gr, dX, gs, gt, dY, dZ, kh, ki, gu, d0, gv, gw, gx, ah, gy int32
	var d1, d2, d3, gz, gA, gB, bu, gC, kj, ai, gD, aj, kk, gE, gF, gG int32
	var l, d4, gH, bv, kl, gI, gJ, gK, gL, d5, gM, d6, d7, d8, gN, d9 int32
	var ea, eb, gO, gP, gQ, gR, g, n, bw, gS, gT, bx, by, gU, km, bz int32
	var ak, kn, gV, ko, gW, w, bA, bB, gX, gY, bC, bD, gZ, kp, bE, al int32
	var kq, g0, kr, g1, bF, bG, g2, g3, bH, bI, g4, ks, bJ, am, kt, g5 int32
	var o, bK, ku, g6, bL, D, kv, g7, an, g8, ec, kw, g9, bM, ha, hb int32
	var bN, bO, hc, kx, bP, ao, ky, hd, kz, he, hf, ap, hg, p, kA, kB int32
	var E, kC, hh, ed, kD, x, hi, ee, kE, bQ, kF, kG, hj, ef, eg, hk int32
	var hl, aq, hm, hn, bR, ho, eh, ei, kH, f, kI, F, kJ, hp, ej, kK int32
	var q, hq, ek, kL, ar, hr, kM, kN, bS, el, hs, bT, bU, G, kO, kP int32
	var kQ, kR, H, kS, kT, kU, kV, ht, kW, hu, kX, em, hv, as, hw, at int32
	var en, hx, hy, hz, hA, hB, hC, hD, hE, hF, bV, au, hG, hH, I, kY int32
	var kZ, k0, k1, hI, hJ, eo, k2, av, ep, hK, hL, aw, hM, J, k3, k4 int32
	var k5, k6, hN, hO, eq, k7, hP, k8, hQ, k9, la, hR, hS, lb, hT, er int32
	var ax, hU, es, lc, ld, hV, ay, et, le, lf, hW, eu, bW, lg, hX, h int32
	var lh, hY, hZ, h0, bX, bY, bZ, h1, h2, b0, b1, h3, b2, b3, h4, li int32
	var h5, b4, b5, h6, h7, b6, b7, b8, h8, b9, az, h9, ia, ca, cb, ib int32
	var cc, aA, ic, id, cd, ce, ie, ig, K, cf, cg, ih, ii, ch, ci, ij int32
	var cj, ck, ik, lj, il, cl, cm, im, cn, aB, aC, L, in, co, cp, io int32
	var cq, aD, ip, iq, cr, cs, aE, r, ir, N, lk, is, it, iu, iv, iw int32
	var ix, ev, aF, ew, ex, ey, ez, eA, eB, iy, ct, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, y, d, iJ, iK, iL, cu, cv, cw, iM, iN, cx int32
	var cy, iO, cz, cA, iP, ll, iQ, cB, cC, iR, iS, cD, cE, cF, iT, cG int32
	var aG, iU, iV, cH, cI, iW, cJ, aH, iX, iY, cK, cL, iZ, i0, O, cM int32
	var cN, i1, i2, cO, cP, i3, cQ, cR, i4, lm, i5, cS, cT, i6, cU, aI int32
	var aJ, P, i7, cV, cW, i8, cX, aK, i9, ja, cY, cZ, aL, s, jb, Q int32
	var ln, jc, jd, je, jf, jg, jh, eC, aM, eD, eE, eF, eG, eH, eI, ji int32
	var c0, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, R int32
	var eJ, eK, eL, jt, S, ju, jv, jw, c1, jx, T, jy, jz, jA, c2, jB int64
	var c3, c4, jC, c5, c6, z, j, jD, jE, jF, jG, c7, U, jH, eM, eN int64
	var jI, jJ, eO, jK, jL, jM, jN, jO, eP, c8, jP, jQ, jR, c9, V, jS int64
	var eQ, eR, jT, jU, eS, jV, jW, jX, jY, jZ, aN, j0, da, db, j1, dc int64
	var dd, aO, W, eT, j2, j3, eU, j4, j5, j6 int64
	_, _, _, _, _, _, _, _, _ = kk, kn, kq, kt, kv, ky, la, lk, ln
	j7 = m.G0
	X = j7 - 16
	m.G0 = X
	aP = l0
	e = l1
	aQ = l2
	aR = l3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = e - 1
	aS = e - 3
	aT = e - 2
	c = aP
	de = aQ
	Y = aR
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = e - c
	switch aU {
	case 0, 1:
		goto a
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	default:
	}
	if aU <= 23 {
		goto A
	}
	if de == 0 {
		goto B
	}
	g = c + int32(uint32(aU)>>1)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 129 <= uint32(aU) {
		goto C
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(n) < uint32(bM) {
		goto D
	}
	ha = n
E:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ha)
	if uint32(bM) < uint32(n) {
		goto F
	}
	hb = n
G:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hb)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(bO) < uint32(bN) {
		goto H
	}
	hc = bO
I:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(hc)
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(bN) < uint32(bO) {
		goto J
	}
	ao = bO
K:
	ky = base.B2i32(uint32(ao) < uint32(bP))
	if uint32(ao) < uint32(bP) {
		goto L
	}
	hd = bP
M:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(hd)
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(ao) < uint32(bP) {
		goto N
	}
	he = ao
O:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(he)
P:
	hf = 1
	ap = de - hf
	hg = Y & hf
	if hg != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if uint32(kA) < uint32(p) {
		goto i
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(kB) <= uint32(p) {
		goto Q
	}
	hh = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = hh + 1
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if uint32(kD) <= uint32(p) {
		hh = ed
		goto R
	}
	x = ed
j:
	if uint32(x) < uint32(e) {
		goto S
	}
	bQ = e
T:
	if uint32(x) < uint32(bQ) {
		goto U
	}
	eh = x
V:
	ei = eh - 1
	if ei != c {
		goto W
	}
X:
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(p)
	c = eh
	de = ap
	Y = 0
	goto v
Y:
	m.G0 = X + 16
	m.StepsLeft = b
	return
a:
	goto Y
Z:
	eJ = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if uint32(kI) <= uint32(f) {
		goto aa
	}
	hp = c
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = hp + 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if uint32(kK) <= uint32(f) {
		hp = ej
		goto ab
	}
	q = ej
k:
	if uint32(q) < uint32(e) {
		goto ac
	}
	ar = e
ad:
	hr = base.B2i32(uint32(ar) <= uint32(q))
	if hr == 0 {
		goto ae
	}
	bS = q
af:
	el = ar - 1
	hs = el - bS
	if hs < 127 {
		goto ag
	}
	bT = el
	bU = bS
	eK = eJ
	eL = eJ
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eK == 0 {
		goto ai
	}
	c1 = eK
aj:
	if eL == 0 {
		goto ak
	}
	c2 = eL
al:
	jB = 0
	if base.B2i32(c1 == jB)|base.B2i32(c2 == jB) != 0 {
		z = c1
		j = c2
		goto l
	}
	c3 = c1
	c4 = c2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = bU + base.I32_wrap_i64(base.I64_ctz(c3))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	hu = bT - base.I32_wrap_i64(base.I64_ctz(c4))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	*(*uint8)(unsafe.Add(a, uint32(ht))) = uint8(kX)
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(kW)
	jC = 1
	c5 = (c3 - jC) & c3
	c6 = (c4 - jC) & c4
	if c6 == 0 {
		z = c5
		j = c6
		goto l
	}
	if c5 != 0 {
		c3 = c5
		c4 = c6
		goto am
	}
	z = c5
	j = c6
l:
	em = base.B2i32(j == 0)
	if j == 0 {
		goto an
	}
	hv = 0
ao:
	as = bT + hv
	if z == 0 {
		goto ap
	}
	hw = 0
aq:
	at = bU + hw
	en = as - at
	if 126 < en {
		bT = as
		bU = at
		eK = z
		eL = j
		goto ah
	}
	if z|j != 0 {
		goto ar
	}
	hx = en
	hy = as
	hz = at
	hA = em
	jD = j
as:
	hB = hx + 1
	hC = base.I32_div_s(hB, int32(2))
	hF = hy
	bV = hz
	au = hC
	hG = hA
	hH = hB - hC
	jE = jD
at:
	if au <= 0 {
		goto au
	}
	jF = base.I64_extend_i32_u(au)
	jG = jF & 3
	c7 = 0
	if 4 <= uint32(au) {
		goto av
	}
	hJ = bV
	jI = c7
	jJ = c7
aw:
	eo = hJ
	eO = jI
	jK = jJ
	jL = jG
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	jM = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(k2)))<<(uint(eO)%64) | jK
	jN = 1
	jO = jL - jN
	if jO != 0 {
		eo = eo + 1
		eO = eO + jN
		jK = jM
		jL = jO
		goto ax
	}
	eP = jM
m:
	av = hF
	ep = bV
	hK = hG
	hL = au
	c8 = eP
	jP = jE
	aw = hH
ay:
	hM = 0
	if base.B2i32(hK == hM)|base.B2i32(aw <= hM) != 0 {
		aN = jP
		goto n
	}
	jQ = base.I64_extend_i32_u(aw)
	jR = jQ & 3
	c9 = 0
	if 4 <= uint32(aw) {
		goto az
	}
	hO = av
	jT = c9
	jU = c9
aA:
	eq = hO
	eS = jT
	jV = jU
	jW = jR
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	jX = base.I64_extend_i32_u(base.B2i32(uint32(k7) < uint32(f)))<<(uint(eS)%64) | jV
	jY = 1
	jZ = jW - jY
	if jZ != 0 {
		eq = eq - 1
		eS = eS + jY
		jV = jX
		jW = jZ
		goto aB
	}
	aN = jX
n:
	j0 = 0
	if base.B2i32(c8 == j0)|base.B2i32(aN == j0) != 0 {
		aO = c8
		W = aN
		goto o
	}
	da = c8
	db = aN
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = ep + base.I32_wrap_i64(base.I64_ctz(da))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(hP))))
	hQ = av - base.I32_wrap_i64(base.I64_ctz(db))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(hQ))))
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(k9)
	*(*uint8)(unsafe.Add(a, uint32(hQ))) = uint8(k8)
	j1 = 1
	dc = (da - j1) & da
	dd = (db - j1) & db
	if dd == 0 {
		aO = dc
		W = dd
		goto o
	}
	if dc != 0 {
		da = dc
		db = dd
		goto aC
	}
	aO = dc
	W = dd
o:
	la = base.B2i32(W == 0)
	if W == 0 {
		goto aD
	}
	hR = 0
aE:
	hS = av - hR
	lb = base.B2i32(aO == 0)
	if aO == 0 {
		goto aF
	}
	hT = 0
aG:
	er = ep + hT
	if lb == 0 {
		goto aH
	}
	if W == 0 {
		eu = er
		goto p
	}
	ay = er
	eU = W
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = -1
	j5 = base.I64_clz(eU)
	j6 = eU & (j4<<(uint(j5^63)%64) ^ j4)
	et = hS + base.I32_wrap_i64(j5) - 63
	if et != ay {
		goto aJ
	}
aK:
	hW = ay + 1
	if base.B2i32(j6 == 0) == 0 {
		ay = hW
		eU = j6
		goto aI
	}
	eu = hW
p:
	bW = eu - 1
	if bW != c {
		goto aL
	}
aM:
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(f)
	hX = X + 4
	*(*uint8)(unsafe.Add(a, uint32(hX)+4)) = uint8(hr)
	*(*int32)(unsafe.Add(a, uint32(hX))) = bW
	h = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if lh != 1 {
		goto q
	}
	switch h - c {
	case 0, 1:
		goto d
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	default:
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(cs) < uint32(cr) {
		goto aR
	}
	aE = cs
aS:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(r) < uint32(aE) {
		goto aT
	}
	ir = r
aU:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ir)
	if uint32(cr) < uint32(cs) {
		goto aV
	}
	N = cs
aW:
	lk = base.B2i32(uint32(r) < uint32(N))
	if uint32(r) < uint32(N) {
		goto aX
	}
	is = N
aY:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(is)
	if uint32(aE) < uint32(r) {
		goto aZ
	}
	it = r
a0:
	if uint32(r) < uint32(N) {
		goto a1
	}
	iu = it
a2:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(iu)
	iv = c + 3
	if iv == h {
		goto d
	}
	iw = 0
	ev = c + 2
	ew = iv
	ey = iw
	eA = iw
	ix = ev
	aF = ew
	ex = ey
	ez = eA
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	if uint32(iy) <= uint32(eB) {
		iG = ez
		goto r
	}
	ct = ex
	iz = iy
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = c + ct
	*(*uint8)(unsafe.Add(a, uint32(iA+3))) = uint8(iz)
	if ct == -2 {
		iE = c
		goto a5
	}
	iB = 1
	iC = ct - iB
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iA+iB))))
	if uint32(eB) < uint32(iD) {
		ct = iC
		iz = iD
		goto a4
	}
	iE = c + iC + 3
a5:
	*(*uint8)(unsafe.Add(a, uint32(iE))) = uint8(eB)
	iF = ez + 1
	if iF != 8 {
		iG = iF
		goto r
	}
	y = base.B2i32(aF+1 == h)
b:
	d = h + 1
	switch e - d {
	case 0, 1:
		goto e
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	default:
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(cZ) < uint32(cY) {
		goto ba
	}
	aL = cZ
bb:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(s) < uint32(aL) {
		goto bc
	}
	jb = s
bd:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(jb)
	if uint32(cY) < uint32(cZ) {
		goto be
	}
	Q = cZ
bf:
	ln = base.B2i32(uint32(s) < uint32(Q))
	if uint32(s) < uint32(Q) {
		goto bg
	}
	jc = Q
bh:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jc)
	if uint32(aL) < uint32(s) {
		goto bi
	}
	jd = s
bj:
	if uint32(s) < uint32(Q) {
		goto bk
	}
	je = jd
bl:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(je)
	jf = h + 4
	if jf == e {
		goto e
	}
	jg = 0
	eC = h + 3
	eD = jf
	eF = jg
	eH = jg
	jh = eC
	aM = eD
	eE = eF
	eG = eH
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if uint32(ji) <= uint32(eI) {
		jq = eG
		goto s
	}
	c0 = eE
	jj = ji
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = d + c0
	*(*uint8)(unsafe.Add(a, uint32(jk+3))) = uint8(jj)
	if c0 == -2 {
		jo = d
		goto bo
	}
	jl = 1
	jm = c0 - jl
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jk+jl))))
	if uint32(eI) < uint32(jn) {
		c0 = jm
		jj = jn
		goto bn
	}
	jo = d + jm + 3
bo:
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(eI)
	jp = eG + 1
	if jp != 8 {
		jq = jp
		goto s
	}
	R = base.B2i32(aM+1 == e)
c:
	if R != 0 {
		goto bp
	}
	if y == 0 {
		goto q
	}
	aP = d
	aQ = ap
	aR = Y
	goto f
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(bc) < uint32(bb) {
		goto bq
	}
	fb = bc
br:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(fb)
	if uint32(bb) < uint32(bc) {
		goto bs
	}
	fc = bc
bt:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fc)
	A = e - 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32(be) < uint32(bd) {
		goto bu
	}
	fd = be
bv:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(fd)
	if uint32(bd) < uint32(be) {
		goto bw
	}
	fe = be
bx:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(fe)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(bg) < uint32(bf) {
		goto by
	}
	ff = bg
bz:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ff)
	if uint32(bf) < uint32(bg) {
		goto bA
	}
	bh = bg
bB:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(bi) < uint32(bh) {
		goto bC
	}
	fg = bi
bD:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(fg)
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(bh) < uint32(bi) {
		goto bE
	}
	fh = bi
bF:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(fh)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32(bk) < uint32(bj) {
		goto bG
	}
	fi = bk
bH:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(fi)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(ab) < uint32(bl) {
		goto bI
	}
	ac = ab
bJ:
	if uint32(bj) < uint32(bk) {
		goto bK
	}
	B = bk
bL:
	if uint32(B) < uint32(ac) {
		goto bM
	}
	fj = B
bN:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(fj)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(bl) < uint32(ab) {
		goto bO
	}
	bn = ab
bP:
	if uint32(bn) < uint32(bm) {
		goto bQ
	}
	fk = bm
bR:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fk)
	if uint32(ac) < uint32(B) {
		goto bS
	}
	bo = B
bT:
	if uint32(bm) < uint32(bn) {
		goto bU
	}
	ad = bm
bV:
	if uint32(ad) < uint32(bo) {
		goto bW
	}
	fl = ad
bX:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(fl)
	if uint32(bo) < uint32(ad) {
		goto bY
	}
	fm = ad
bZ:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(fm)
	goto a
y:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(a3) < uint32(a2) {
		goto b0
	}
	e3 = a3
b1:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(e3)
	if uint32(a2) < uint32(a3) {
		goto b2
	}
	e4 = a3
b3:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e4)
	a4 = e - 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if uint32(a6) < uint32(a5) {
		goto b4
	}
	e5 = a6
b5:
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(e5)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(a5) < uint32(a6) {
		goto b6
	}
	Z = a6
b7:
	if uint32(Z) < uint32(a7) {
		goto b8
	}
	e6 = Z
b9:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e6)
	if uint32(a7) < uint32(Z) {
		goto ca
	}
	e7 = Z
cb:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if uint32(a9) < uint32(a8) {
		goto cc
	}
	e8 = a9
cd:
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(e8)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(a8) < uint32(a9) {
		goto ce
	}
	aa = a9
cf:
	if uint32(aa) < uint32(ba) {
		goto cg
	}
	e9 = aa
ch:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(e9)
	if uint32(ba) < uint32(aa) {
		goto ci
	}
	fa = aa
cj:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(fa)
	goto a
x:
	aV = e - 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32(aX) < uint32(aW) {
		goto ck
	}
	eY = aX
cl:
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(eY)
	if uint32(aW) < uint32(aX) {
		goto cm
	}
	eZ = aX
cn:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(eZ)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(aZ) < uint32(aY) {
		goto co
	}
	e0 = aZ
cp:
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(e0)
	if uint32(aY) < uint32(aZ) {
		goto cq
	}
	a0 = aZ
cr:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(a1) < uint32(a0) {
		goto cs
	}
	e1 = a1
ct:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e1)
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(a0) < uint32(a1) {
		goto cu
	}
	e2 = a1
cv:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e2)
	goto a
w:
	eV = e - 1
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(eX) <= uint32(eW) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(eX)
	goto a
ck:
	eY = aW
	goto cl
cm:
	eZ = aW
	goto cn
co:
	e0 = aY
	goto cp
cq:
	a0 = aY
	goto cr
cs:
	e1 = a0
	goto ct
cu:
	e2 = j8
	goto cv
b0:
	e3 = a2
	goto b1
b2:
	e4 = a2
	goto b3
b4:
	e5 = a5
	goto b5
b6:
	Z = a5
	goto b7
b8:
	e6 = a7
	goto b9
ca:
	e7 = a7
	goto cb
cc:
	e8 = a8
	goto cd
ce:
	aa = a8
	goto cf
cg:
	e9 = ba
	goto ch
ci:
	fa = ba
	goto cj
bq:
	fb = bb
	goto br
bs:
	fc = bb
	goto bt
bu:
	fd = bd
	goto bv
bw:
	fe = bd
	goto bx
by:
	ff = bf
	goto bz
bA:
	bh = bf
	goto bB
bC:
	fg = bh
	goto bD
bE:
	fh = j9
	goto bF
bG:
	fi = bj
	goto bH
bI:
	ac = bl
	goto bJ
bK:
	B = bj
	goto bL
bM:
	fj = ac
	goto bN
bO:
	bn = bl
	goto bP
bQ:
	fk = ab
	goto bR
bS:
	bo = ac
	goto bT
bU:
	ad = bn
	goto bV
bW:
	fl = bo
	goto bX
bY:
	fm = B
	goto bZ
A:
	fn = 1
	C = c + fn
	fo = base.B2i32(c == e) | base.B2i32(C == e)
	if Y&fn != 0 {
		goto cw
	}
	if fo != 0 {
		goto a
	}
	if (c-e)&1 != 0 {
		goto cx
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(du) < uint32(fF) {
		goto cy
	}
cz:
	fJ = C
	dv = c + 2
cA:
	if c == e-2 {
		goto a
	}
	dx = dv + 1
	dz = fJ
	dA = dv
	dw = dx
	dy = dz
	u = dA
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if uint32(dB) < uint32(fK) {
		goto cC
	}
cD:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32(dH) < uint32(fO) {
		goto cE
	}
cF:
	fS = 2
	fT = u + fS
	if e != fT {
		dx = dw + fS
		dz = u + 1
		dA = fT
		dw = dx
		dy = dz
		u = dA
		goto cB
	}
	goto a
cw:
	if fo != 0 {
		goto a
	}
	if (c-e)&1 != 0 {
		goto cG
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(df) < uint32(fp) {
		goto cH
	}
cI:
	ft = C
	dh = c + 2
cJ:
	if c == e-2 {
		goto a
	}
	dj = dh + 1
	dl = ft
	dm = dh
	di = dj
	dk = dl
	t = dm
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if uint32(dn) < uint32(fu) {
		goto cL
	}
cM:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32(ds) < uint32(fz) {
		goto cN
	}
cO:
	fD = 2
	fE = t + fD
	if e != fE {
		dj = di + fD
		dl = t + 1
		dm = fE
		di = dj
		dk = dl
		t = dm
		goto cK
	}
	goto a
cG:
	ft = c
	dh = C
	goto cJ
cH:
	fq = fp
	dg = 0
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = c + dg
	*(*uint8)(unsafe.Add(a, uint32(fr+1))) = uint8(fq)
	if dg == 0 {
		goto cQ
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr-1))))
	if uint32(df) < uint32(fs) {
		fq = fs
		dg = -1
		goto cP
	}
cQ:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(df)
	goto cI
cL:
	do = t
	dp = dk
	dq = fu
	fv = do
	bp = dp
	fw = dq
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(fw)
	if c == bp {
		fy = c
		goto cS
	}
	dr = bp - 1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if uint32(dn) < uint32(fx) {
		do = bp
		dp = dr
		dq = fx
		fv = do
		bp = dp
		fw = dq
		goto cR
	}
	fy = dr + 1
cS:
	*(*uint8)(unsafe.Add(a, uint32(fy))) = uint8(dn)
	goto cM
cN:
	bq = di
	fA = fz
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(fA)
	dt = bq - 1
	if c == dt {
		goto cU
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bq-2))))
	if uint32(ds) < uint32(fB) {
		bq = dt
		fA = fB
		goto cT
	}
	fC = dt
cV:
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(ds)
	goto cO
cU:
	fC = c
	goto cV
cx:
	fJ = c
	dv = C
	goto cA
cy:
	fG = fF
	br = C
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(fG)
	fH = br - 1
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(br-2))))
	if uint32(du) < uint32(fI) {
		fG = fI
		br = fH
		goto cW
	}
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(du)
	goto cz
cC:
	dC = u
	dE = dy
	dF = fK
	fL = dC
	dD = dE
	fM = dF
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(fM)
	dG = dD - 1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if uint32(dB) < uint32(fN) {
		dC = dD
		dE = dG
		dF = fN
		fL = dC
		dD = dE
		fM = dF
		goto cX
	}
	*(*uint8)(unsafe.Add(a, uint32(dG+1))) = uint8(dB)
	goto cD
cE:
	bs = dw
	fP = fO
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(fP)
	fQ = bs - 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bs-2))))
	if uint32(dH) < uint32(fR) {
		bs = fQ
		fP = fR
		goto cY
	}
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(dH)
	goto cF
B:
	if c == e {
		goto a
	}
	if c != e {
		goto cZ
	}
c0:
	goto a
cZ:
	i = e - c
	if i < 2 {
		goto t
	}
	fU = 1
	dI = i + i&fU - fU
	if 0 < dI {
		goto c1
	}
c2:
	ga = 1
	gb = int32(uint32(i-2) >> (uint(ga) % 32))
	gc = c + gb
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	ge = e - ga
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if uint32(dN) <= uint32(gd) {
		goto t
	}
	dP = gb
	dR = gc
	dS = ge
	dT = gd
	dO = dP
	dQ = dR
	gf = dS
	gg = dT
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(gf))) = uint8(gg)
	if dO == 0 {
		goto c4
	}
	gh = 1
	gi = int32(uint32(dO-gh) >> (uint(gh) % 32))
	gj = c + gi
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if uint32(gk) < uint32(dN) {
		dP = gi
		dR = gj
		dS = dQ
		dT = gk
		dO = dP
		dQ = dR
		gf = dS
		gg = dT
		goto c3
	}
c4:
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(dN)
t:
	if e != e {
		goto c5
	}
c6:
	if 2 <= i {
		goto c7
	}
c8:
	goto c0
c1:
	fV = 2
	fW = dI - fV
	fX = int32(uint32(fW) >> 1)
	ka = base.I32_div_s(fW, fV)
	v = ka
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(dI == 1)|base.B2i32(uint32(fX) < uint32(v)) != 0 {
		goto u
	}
	fY = 1
	fZ = v << (uint(fY) % 32)
	f0 = fZ | fY
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(f0+c))))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+c+2))))
	f1 = f0 + base.B2i32(uint32(kb) < uint32(kc))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+f1))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	if uint32(f2) < uint32(dJ) {
		goto u
	}
	dK = f1
	dL = v
	dM = f2
	ae = dK
	f3 = dL
	f4 = dM
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(f3+c))) = uint8(f4)
	if fX < ae {
		goto db
	}
	f5 = 1
	f6 = ae << (uint(f5) % 32)
	f7 = f6 | f5
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(f7+c))))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f6+c+2))))
	f8 = f7 + base.B2i32(uint32(kd) < uint32(ke))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+f8))))
	if uint32(dJ) <= uint32(f9) {
		dK = f8
		dL = ae
		dM = f9
		ae = dK
		f3 = dL
		f4 = dM
		goto da
	}
db:
	*(*uint8)(unsafe.Add(a, uint32(ae+c))) = uint8(dJ)
u:
	if 0 < v {
		v = v - 1
		goto c9
	}
	goto c2
c5:
	gl = 2
	bt = e
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(gm) <= uint32(af) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(gm)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(af)
	if i < gl {
		goto g
	}
	if i != 2 {
		goto dd
	}
	dU = 1
de:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dU+c))))
	if uint32(gp) < uint32(af) {
		goto g
	}
	dV = dU
	dW = 0
	dX = gp
	ag = dV
	gq = dW
	gr = dX
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(gq+c))) = uint8(gr)
	if int32(uint32(i-gl)>>1) < ag {
		goto dg
	}
	gs = 1
	gt = ag << (uint(gs) % 32)
	dY = gt | gs
	dZ = gt + 2
	if dZ < i {
		goto dh
	}
	d0 = dY
di:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(d0+c))))
	if uint32(af) <= uint32(gv) {
		dV = d0
		dW = ag
		dX = gv
		ag = dV
		gq = dW
		gr = dX
		goto df
	}
dg:
	*(*uint8)(unsafe.Add(a, uint32(ag+c))) = uint8(af)
g:
	gw = bt + 1
	if gw != e {
		bt = gw
		goto dc
	}
	goto c6
dd:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(kf) < uint32(kg) {
		goto dj
	}
	gn = 1
dk:
	dU = gn
	goto de
dj:
	gn = 2
	goto dk
dh:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(dY+c))))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+c))))
	if uint32(kh) < uint32(ki) {
		goto dl
	}
	gu = dY
dm:
	d0 = gu
	goto di
dl:
	gu = dZ
	goto dm
c7:
	gx = e
	ah = i
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d1 = 0
	d2 = c
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = 1
	gz = d1 << (uint(d3) % 32)
	gA = gz | d3
	gB = d1 + d2
	bu = gB + d3
	gC = gz + 2
	if ah <= gC {
		goto dp
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	gD = gB + 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	kk = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto dq
	}
	gE = gA
dr:
	if uint32(ai) < uint32(aj) {
		goto ds
	}
	gF = bu
dt:
	if uint32(aj) < uint32(ai) {
		goto du
	}
	gG = aj
dv:
	l = gF
	d4 = gE
	gH = gG
dw:
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(gH)
	if d4 <= int32(uint32(ah-2)>>1) {
		d1 = d4
		d2 = l
		goto do
	}
	bv = gx - 1
	if bv == l {
		goto dx
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kl)
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(gy)
	gI = l - c + 1
	if gI < 2 {
		goto h
	}
	gJ = int32(uint32(gI-2) >> 1)
	gK = c + gJ
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(d5) <= uint32(gL) {
		goto h
	}
	d6 = l
	d8 = gJ
	d9 = gL
	eb = gK
	gM = d6
	d7 = d8
	gN = d9
	ea = eb
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(gN)
	if d7 == 0 {
		goto dz
	}
	gO = 1
	gP = int32(uint32(d7-gO) >> (uint(gO) % 32))
	gQ = c + gP
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	if uint32(gR) < uint32(d5) {
		d6 = ea
		d8 = gP
		d9 = gR
		eb = gQ
		gM = d6
		d7 = d8
		gN = d9
		ea = eb
		goto dy
	}
dz:
	*(*uint8)(unsafe.Add(a, uint32(ea))) = uint8(d5)
h:
	if 2 < ah {
		gx = bv
		ah = ah - 1
		goto dn
	}
	goto c8
dp:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	l = bu
	d4 = gA
	gH = kj
	goto dw
dq:
	gE = gC
	goto dr
ds:
	gF = gD
	goto dt
du:
	gG = ai
	goto dv
dx:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(gy)
	goto h
C:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(n) < uint32(bw) {
		goto dA
	}
	gS = n
dB:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gS)
	if uint32(bw) < uint32(n) {
		goto dC
	}
	gT = n
dD:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gT)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(by) < uint32(bx) {
		goto dE
	}
	gU = by
dF:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(gU)
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(bx) < uint32(by) {
		goto dG
	}
	ak = by
dH:
	kn = base.B2i32(uint32(ak) < uint32(bz))
	if uint32(ak) < uint32(bz) {
		goto dI
	}
	gV = bz
dJ:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gV)
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(ak) < uint32(bz) {
		goto dK
	}
	gW = ak
dL:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gW)
	w = g - 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32(bB) < uint32(bA) {
		goto dM
	}
	gX = bB
dN:
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(gX)
	if uint32(bA) < uint32(bB) {
		goto dO
	}
	gY = bB
dP:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(gY)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(bD) < uint32(bC) {
		goto dQ
	}
	gZ = bD
dR:
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(gZ)
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32(bC) < uint32(bD) {
		goto dS
	}
	al = bD
dT:
	kq = base.B2i32(uint32(al) < uint32(bE))
	if uint32(al) < uint32(bE) {
		goto dU
	}
	g0 = bE
dV:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(g0)
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32(al) < uint32(bE) {
		goto dW
	}
	g1 = al
dX:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(g1)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if uint32(bG) < uint32(bF) {
		goto dY
	}
	g2 = bG
dZ:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(g2)
	if uint32(bF) < uint32(bG) {
		goto d0
	}
	g3 = bG
d1:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(g3)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(bI) < uint32(bH) {
		goto d2
	}
	g4 = bI
d3:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(g4)
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32(bH) < uint32(bI) {
		goto d4
	}
	am = bI
d5:
	kt = base.B2i32(uint32(am) < uint32(bJ))
	if uint32(am) < uint32(bJ) {
		goto d6
	}
	g5 = bJ
d7:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(g5)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32(am) < uint32(bJ) {
		goto d8
	}
	g6 = am
d9:
	bL = g6 & 255
	if uint32(bK) < uint32(bL) {
		goto ea
	}
	D = bL
eb:
	kv = base.B2i32(uint32(o) < uint32(D))
	if uint32(o) < uint32(D) {
		goto ec
	}
	g7 = D
ed:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(g7)
	if uint32(bL) < uint32(bK) {
		goto ee
	}
	an = bL
ef:
	if uint32(an) < uint32(o) {
		goto eg
	}
	g8 = o
eh:
	if uint32(o) < uint32(D) {
		goto ei
	}
	ec = g8
ej:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ec)
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ec)
	if uint32(o) < uint32(an) {
		goto ek
	}
	g9 = o
el:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(g9)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(kw)
	goto P
dA:
	gS = bw
	goto dB
dC:
	gT = bw
	goto dD
dE:
	gU = bx
	goto dF
dG:
	ak = bx
	goto dH
dI:
	gV = km
	goto dJ
dK:
	gW = ko
	goto dL
dM:
	gX = bA
	goto dN
dO:
	gY = bA
	goto dP
dQ:
	gZ = bC
	goto dR
dS:
	al = bC
	goto dT
dU:
	g0 = kp
	goto dV
dW:
	g1 = kr
	goto dX
dY:
	g2 = bF
	goto dZ
d0:
	g3 = bF
	goto d1
d2:
	g4 = bH
	goto d3
d4:
	am = bH
	goto d5
d6:
	g5 = ks
	goto d7
d8:
	g6 = ku
	goto d9
ea:
	D = bK
	goto eb
ec:
	g7 = o
	goto ed
ee:
	an = bK
	goto ef
eg:
	g8 = an
	goto eh
ei:
	ec = D
	goto ej
ek:
	g9 = an
	goto el
D:
	ha = bM
	goto E
F:
	hb = bM
	goto G
H:
	hc = bN
	goto I
J:
	ao = bN
	goto K
L:
	hd = kx
	goto M
N:
	he = kz
	goto O
i:
	goto Z
Q:
	E = c + 1
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(E) {
		x = E
		goto j
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32(kC) <= uint32(p) {
		E = E + 1
		goto em
	}
	x = E
	goto j
S:
	hi = e
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = hi - 1
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if uint32(p) < uint32(kE) {
		hi = ee
		goto en
	}
	bQ = ee
	goto T
U:
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	hj = kF
	ef = x
	eg = bQ
	hk = kG
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(hj)
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(hk)
	hl = ef
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = hl + 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if uint32(hm) <= uint32(p) {
		hl = aq
		goto ep
	}
	hn = eg
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = hn - 1
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if uint32(p) < uint32(ho) {
		hn = bR
		goto eq
	}
	if uint32(aq) < uint32(bR) {
		hj = ho
		ef = aq
		eg = bR
		hk = hm
		goto eo
	}
	eh = aq
	goto V
W:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(kH)
	goto X
aa:
	F = c + 1
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(F) {
		q = F
		goto k
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32(kJ) <= uint32(f) {
		F = F + 1
		goto er
	}
	q = F
	goto k
ac:
	hq = e
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = hq - 1
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if uint32(f) < uint32(kL) {
		hq = ek
		goto es
	}
	ar = ek
	goto ad
ae:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kN)
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(kM)
	bS = q + 1
	goto af
ar:
	hD = 64
	hE = en - 63
	if z != 0 {
		av = as
		ep = at
		hK = em
		hL = hD
		c8 = z
		jP = j
		aw = hE
		goto ay
	}
	hF = as
	bV = at
	au = hE
	hG = em
	hH = hD
	jE = j
	goto at
ag:
	hx = hs
	hy = el
	hz = bS
	hA = 1
	jD = eJ
	goto as
ai:
	jt = 0
	G = bU
	S = jt
	ju = jt
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	jv = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kO)))<<(uint(S)%64) | ju | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kP)))<<(uint(S+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kQ)))<<(uint(S+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kR)))<<(uint(S+3)%64)
	jw = S + 4
	if jw != 64 {
		G = G + 4
		S = jw
		ju = jv
		goto et
	}
	c1 = jv
	goto aj
ak:
	jx = 0
	H = bT
	T = jx
	jy = jx
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(H-1))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(H-2))))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(H-3))))
	jz = base.I64_extend_i32_u(base.B2i32(uint32(kS) < uint32(f)))<<(uint(T)%64) | jy | base.I64_extend_i32_u(base.B2i32(uint32(kT) < uint32(f)))<<(uint(T+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(kU) < uint32(f)))<<(uint(T+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(kV) < uint32(f)))<<(uint(T+3)%64)
	jA = T + 4
	if jA != 64 {
		H = H - 4
		T = jA
		jy = jz
		goto eu
	}
	c2 = jz
	goto al
an:
	hv = -64
	goto ao
ap:
	hw = 64
	goto aq
au:
	eP = 0
	goto m
av:
	I = bV
	U = c7
	jH = c7
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	eM = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kY)))<<(uint(U)%64) | jH | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kZ)))<<(uint(U+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(k0)))<<(uint(U+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(k1)))<<(uint(U+3)%64)
	hI = I + 4
	eN = U + 4
	if eN != jF&2147483644 {
		I = hI
		U = eN
		jH = eM
		goto ev
	}
	if jG == 0 {
		eP = eM
		goto m
	}
	hJ = hI
	jI = eN
	jJ = eM
	goto aw
az:
	J = av
	V = c9
	jS = c9
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(J-1))))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(J-2))))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(J-3))))
	eQ = base.I64_extend_i32_u(base.B2i32(uint32(k3) < uint32(f)))<<(uint(V)%64) | jS | base.I64_extend_i32_u(base.B2i32(uint32(k4) < uint32(f)))<<(uint(V+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(k5) < uint32(f)))<<(uint(V+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(k6) < uint32(f)))<<(uint(V+3)%64)
	hN = J - 4
	eR = V + 4
	if eR != jQ&2147483644 {
		J = hN
		V = eR
		jS = eQ
		goto ew
	}
	if jR == 0 {
		aN = eQ
		goto n
	}
	hO = hN
	jT = eR
	jU = eQ
	goto aA
aD:
	hR = aw
	goto aE
aF:
	hT = hL
	goto aG
aH:
	ax = hS
	eT = aO
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = -1
	hU = base.I32_wrap_i64(base.I64_clz(eT)) ^ 63
	j3 = eT & (j2<<(uint(base.I64_extend_i32_u(hU))%64) ^ j2)
	es = hU + er
	if es != ax {
		goto ey
	}
ez:
	hV = ax - 1
	if base.B2i32(j3 == 0) == 0 {
		ax = hV
		eT = j3
		goto ex
	}
	eu = hV + 1
	goto p
ey:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(ld)
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(lc)
	goto ez
aJ:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(et))) = uint8(lf)
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(le)
	goto aK
aL:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(lg)
	goto aM
q:
	m.StepsLeft = b - 1
	Fn585(m, c, h, ap, hg)
	a = m.M
	b = m.StepsLeft
	aP = h + 1
	aQ = ap
	aR = 0
	goto f
d:
	y = 1
	goto b
aQ:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(ce) < uint32(cd) {
		goto eA
	}
	ie = ce
eB:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ie)
	if uint32(cd) < uint32(ce) {
		goto eC
	}
	ig = ce
eD:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ig)
	K = h - 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(cg) < uint32(cf) {
		goto eE
	}
	ih = cg
eF:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ih)
	if uint32(cf) < uint32(cg) {
		goto eG
	}
	ii = cg
eH:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ii)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(ci) < uint32(ch) {
		goto eI
	}
	ij = ci
eJ:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ij)
	if uint32(ch) < uint32(ci) {
		goto eK
	}
	cj = ci
eL:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(ck) < uint32(cj) {
		goto eM
	}
	ik = ck
eN:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ik)
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(cj) < uint32(ck) {
		goto eO
	}
	il = ck
eP:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(il)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(cm) < uint32(cl) {
		goto eQ
	}
	im = cm
eR:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(im)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(aB) < uint32(cn) {
		goto eS
	}
	aC = aB
eT:
	if uint32(cl) < uint32(cm) {
		goto eU
	}
	L = cm
eV:
	if uint32(L) < uint32(aC) {
		goto eW
	}
	in = L
eX:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(in)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(cn) < uint32(aB) {
		goto eY
	}
	cp = aB
eZ:
	if uint32(cp) < uint32(co) {
		goto e0
	}
	io = co
e1:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(io)
	if uint32(aC) < uint32(L) {
		goto e2
	}
	cq = L
e3:
	if uint32(co) < uint32(cp) {
		goto e4
	}
	aD = co
e5:
	if uint32(aD) < uint32(cq) {
		goto e6
	}
	ip = aD
e7:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ip)
	if uint32(cq) < uint32(aD) {
		goto e8
	}
	iq = aD
e9:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(iq)
	y = 1
	goto b
aP:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(b5) < uint32(b4) {
		goto fa
	}
	h6 = b5
fb:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(h6)
	if uint32(b4) < uint32(b5) {
		goto fc
	}
	h7 = b5
fd:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h7)
	b6 = h - 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if uint32(b8) < uint32(b7) {
		goto fe
	}
	h8 = b8
ff:
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(h8)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(b7) < uint32(b8) {
		goto fg
	}
	az = b8
fh:
	if uint32(az) < uint32(b9) {
		goto fi
	}
	h9 = az
fj:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h9)
	if uint32(b9) < uint32(az) {
		goto fk
	}
	ia = az
fl:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ia)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if uint32(cb) < uint32(ca) {
		goto fm
	}
	ib = cb
fn:
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(ib)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(ca) < uint32(cb) {
		goto fo
	}
	aA = cb
fp:
	if uint32(aA) < uint32(cc) {
		goto fq
	}
	ic = aA
fr:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ic)
	if uint32(cc) < uint32(aA) {
		goto fs
	}
	id = aA
ft:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(id)
	y = 1
	goto b
aO:
	bX = h - 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if uint32(bZ) < uint32(bY) {
		goto fu
	}
	h1 = bZ
fv:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(h1)
	if uint32(bY) < uint32(bZ) {
		goto fw
	}
	h2 = bZ
fx:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h2)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(b1) < uint32(b0) {
		goto fy
	}
	h3 = b1
fz:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(h3)
	if uint32(b0) < uint32(b1) {
		goto fA
	}
	b2 = b1
fB:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(b3) < uint32(b2) {
		goto fC
	}
	h4 = b3
fD:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(h4)
	li = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(b2) < uint32(b3) {
		goto fE
	}
	h5 = b3
fF:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h5)
	y = 1
	goto b
aN:
	hY = h - 1
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(h0) <= uint32(hZ) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hZ)
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(h0)
	y = 1
	goto b
fu:
	h1 = bY
	goto fv
fw:
	h2 = bY
	goto fx
fy:
	h3 = b0
	goto fz
fA:
	b2 = b0
	goto fB
fC:
	h4 = b2
	goto fD
fE:
	h5 = li
	goto fF
fa:
	h6 = b4
	goto fb
fc:
	h7 = b4
	goto fd
fe:
	h8 = b7
	goto ff
fg:
	az = b7
	goto fh
fi:
	h9 = b9
	goto fj
fk:
	ia = b9
	goto fl
fm:
	ib = ca
	goto fn
fo:
	aA = ca
	goto fp
fq:
	ic = cc
	goto fr
fs:
	id = cc
	goto ft
eA:
	ie = cd
	goto eB
eC:
	ig = cd
	goto eD
eE:
	ih = cf
	goto eF
eG:
	ii = cf
	goto eH
eI:
	ij = ch
	goto eJ
eK:
	cj = ch
	goto eL
eM:
	ik = cj
	goto eN
eO:
	il = lj
	goto eP
eQ:
	im = cl
	goto eR
eS:
	aC = cn
	goto eT
eU:
	L = cl
	goto eV
eW:
	in = aC
	goto eX
eY:
	cp = cn
	goto eZ
e0:
	io = aB
	goto e1
e2:
	cq = aC
	goto e3
e4:
	aD = cp
	goto e5
e6:
	ip = cq
	goto e7
e8:
	iq = L
	goto e9
aR:
	aE = cr
	goto aS
aT:
	ir = aE
	goto aU
aV:
	N = cr
	goto aW
aX:
	is = r
	goto aY
aZ:
	it = aE
	goto a0
a1:
	iu = N
	goto a2
r:
	iH = 1
	iI = aF + iH
	if iI != h {
		ev = aF
		ew = iI
		ey = ex + iH
		eA = iG
		ix = ev
		aF = ew
		ex = ey
		ez = eA
		goto a3
	}
	goto d
e:
	R = 1
	goto c
a9:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(cL) < uint32(cK) {
		goto fG
	}
	iZ = cL
fH:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iZ)
	if uint32(cK) < uint32(cL) {
		goto fI
	}
	i0 = cL
fJ:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i0)
	O = e - 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(cN) < uint32(cM) {
		goto fK
	}
	i1 = cN
fL:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(i1)
	if uint32(cM) < uint32(cN) {
		goto fM
	}
	i2 = cN
fN:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(i2)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(cP) < uint32(cO) {
		goto fO
	}
	i3 = cP
fP:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(i3)
	if uint32(cO) < uint32(cP) {
		goto fQ
	}
	cQ = cP
fR:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if uint32(cR) < uint32(cQ) {
		goto fS
	}
	i4 = cR
fT:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(i4)
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(cQ) < uint32(cR) {
		goto fU
	}
	i5 = cR
fV:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(i5)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(cT) < uint32(cS) {
		goto fW
	}
	i6 = cT
fX:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(i6)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(aI) < uint32(cU) {
		goto fY
	}
	aJ = aI
fZ:
	if uint32(cS) < uint32(cT) {
		goto f0
	}
	P = cT
f1:
	if uint32(P) < uint32(aJ) {
		goto f2
	}
	i7 = P
f3:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(i7)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(cU) < uint32(aI) {
		goto f4
	}
	cW = aI
f5:
	if uint32(cW) < uint32(cV) {
		goto f6
	}
	i8 = cV
f7:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i8)
	if uint32(aJ) < uint32(P) {
		goto f8
	}
	cX = P
f9:
	if uint32(cV) < uint32(cW) {
		goto ga
	}
	aK = cV
gb:
	if uint32(aK) < uint32(cX) {
		goto gc
	}
	i9 = aK
gd:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(i9)
	if uint32(cX) < uint32(aK) {
		goto ge
	}
	ja = aK
gf:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ja)
	R = 1
	goto c
a8:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(cC) < uint32(cB) {
		goto gg
	}
	iR = cC
gh:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(iR)
	if uint32(cB) < uint32(cC) {
		goto gi
	}
	iS = cC
gj:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iS)
	cD = e - 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if uint32(cF) < uint32(cE) {
		goto gk
	}
	iT = cF
gl:
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(iT)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(cE) < uint32(cF) {
		goto gm
	}
	aG = cF
gn:
	if uint32(aG) < uint32(cG) {
		goto gp
	}
	iU = aG
gq:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iU)
	if uint32(cG) < uint32(aG) {
		goto gr
	}
	iV = aG
gs:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iV)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if uint32(cI) < uint32(cH) {
		goto gt
	}
	iW = cI
gu:
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(iW)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(cH) < uint32(cI) {
		goto gv
	}
	aH = cI
gw:
	if uint32(aH) < uint32(cJ) {
		goto gx
	}
	iX = aH
gy:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(iX)
	if uint32(cJ) < uint32(aH) {
		goto gz
	}
	iY = aH
gA:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iY)
	R = 1
	goto c
a7:
	cu = e - 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if uint32(cw) < uint32(cv) {
		goto gB
	}
	iM = cw
gC:
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(iM)
	if uint32(cv) < uint32(cw) {
		goto gD
	}
	iN = cw
gE:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iN)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(cy) < uint32(cx) {
		goto gF
	}
	iO = cy
gG:
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(iO)
	if uint32(cx) < uint32(cy) {
		goto gH
	}
	cz = cy
gI:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(cA) < uint32(cz) {
		goto gJ
	}
	iP = cA
gK:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(iP)
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(cz) < uint32(cA) {
		goto gL
	}
	iQ = cA
gM:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iQ)
	R = 1
	goto c
a6:
	iJ = e - 1
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(iL) <= uint32(iK) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iK)
	*(*uint8)(unsafe.Add(a, uint32(iJ))) = uint8(iL)
	R = 1
	goto c
gB:
	iM = cv
	goto gC
gD:
	iN = cv
	goto gE
gF:
	iO = cx
	goto gG
gH:
	cz = cx
	goto gI
gJ:
	iP = cz
	goto gK
gL:
	iQ = ll
	goto gM
gg:
	iR = cB
	goto gh
gi:
	iS = cB
	goto gj
gk:
	iT = cE
	goto gl
gm:
	aG = cE
	goto gn
gp:
	iU = cG
	goto gq
gr:
	iV = cG
	goto gs
gt:
	iW = cH
	goto gu
gv:
	aH = cH
	goto gw
gx:
	iX = cJ
	goto gy
gz:
	iY = cJ
	goto gA
fG:
	iZ = cK
	goto fH
fI:
	i0 = cK
	goto fJ
fK:
	i1 = cM
	goto fL
fM:
	i2 = cM
	goto fN
fO:
	i3 = cO
	goto fP
fQ:
	cQ = cO
	goto fR
fS:
	i4 = cQ
	goto fT
fU:
	i5 = lm
	goto fV
fW:
	i6 = cS
	goto fX
fY:
	aJ = cU
	goto fZ
f0:
	P = cS
	goto f1
f2:
	i7 = aJ
	goto f3
f4:
	cW = cU
	goto f5
f6:
	i8 = aI
	goto f7
f8:
	cX = aJ
	goto f9
ga:
	aK = cW
	goto gb
gc:
	i9 = cX
	goto gd
ge:
	ja = P
	goto gf
ba:
	aL = cY
	goto bb
bc:
	jb = aL
	goto bd
be:
	Q = cY
	goto bf
bg:
	jc = s
	goto bh
bi:
	jd = aL
	goto bj
bk:
	je = Q
	goto bl
s:
	jr = 1
	js = aM + jr
	if js != e {
		eC = aM
		eD = js
		eF = eE + jr
		eH = jq
		jh = eC
		aM = eD
		eE = eF
		eG = eH
		goto bm
	}
	goto e
bp:
	if y == 0 {
		aP = c
		e = h
		aQ = ap
		aR = Y
		goto f
	}
	goto a
	goto a
}
func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, fH, c, y, fI, fJ, fK, cx, fL, fM, fN, ae, fO, fP, fQ, fR int32
	var fS, cy, fT, fU, t, C, fV, as, aW, cz, cA, fW, cB, fX, fY, aX int32
	var fZ, f0, cC, f1, f2, f3, f4, f5, f6, af, f7, f8, f9, at, au, ga int32
	var z, gb, gc, av, ag, gd, ge, aY, gf, gg, cD, gh, cE, aw, ax, gi int32
	var cF, cG, gj, gk, gl, gm, gn, gp, gq, ah, gr, A, gs, gt, cH, aZ int32
	var a0, gu, gv, cI, gw, cJ, gx, gy, cK, a1, gz, gA, cL, a2, a3, a4 int32
	var gB, gC, gD, cM, cN, cO, cP, a5, gE, a6, gF, gG, gH, gI, a7, gJ int32
	var gK, gL, gM, gN, gO, ay, a8, gP, gQ, a9, gR, ba, gS, cQ, gT, gU int32
	var gV, gW, gX, bb, cR, gY, gZ, d, bc, u, g0, g1, g2, cS, cT, bd int32
	var cU, g3, R, cV, g4, g5, g6, be, g7, cW, g8, g9, ha, hb, hc, hd int32
	var he, hf, cX, hg, cY, cZ, hh, hi, c0, bf, az, g, hj, D, bg, c1 int32
	var bh, S, c2, hk, hl, c3, bi, bj, bk, c4, hm, hn, ho, hp, hq, c5 int32
	var hr, hs, ht, aA, bl, hu, hv, bm, hw, bn, hx, c6, hy, hz, hA, hB int32
	var hC, bo, c7, c8, hD, hE, hF, aB, aC, l, hG, hH, hI, c9, da, bp int32
	var db, hJ, T, dc, hK, hL, hM, bq, hN, dd, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, de, hW, df, dg, hX, ai, hY, br, aD, h, hZ, E, bs, dh int32
	var bt, U, di, h0, h1, dj, bu, bv, bw, dk, h2, h3, h4, h5, h6, h7 int32
	var dl, V, aE, bx, h8, h9, dm, by, dn, do, dp, dq, dr, ia, i, aF int32
	var F, ds, bz, W, dt, ib, ic, du, bA, bB, bC, dv, id, ie, ig, ih int32
	var ii, ij, bD, X, ik, il, aG, e, im, in, io, dw, dx, ip, bE, dy int32
	var iq, aj, aH, ir, bF, is, it, iu, iv, iw, ix, iy, iz, iA, dz, iB int32
	var dA, dB, iC, iD, dC, bG, aI, dD, iE, dE, dF, bH, dG, bI, bJ, iF int32
	var iG, dH, bK, dI, dJ, dK, iH, iI, dL, iJ, iK, dM, dN, iL, iM, dO int32
	var ak, bL, bM, j, iN, G, dP, bN, Y, dQ, iO, iP, dR, bO, bP, bQ int32
	var dS, iQ, iR, iS, iT, iU, dT, dU, aJ, iV, dV, dW, iW, iX, bR, iY int32
	var dX, iZ, i0, dY, i1, n, i2, dZ, i3, i4, aK, i5, d0, i6, i7, bS int32
	var i8, i9, d1, ja, d2, d3, jb, jc, d4, jd, je, jf, jg, jh, ji, d5 int32
	var aL, bT, aM, jj, d6, v, B, d7, d8, al, bU, aN, jk, jl, jm, d9 int32
	var H, bV, jn, jo, bW, jp, bX, jq, ea, jr, js, jt, ju, jv, bY, eb int32
	var jw, jx, jy, jz, jA, jB, ec, ed, jC, jD, ee, ef, Z, aa, eg, jE int32
	var jF, am, bZ, jG, jH, jI, eh, jJ, ab, ei, jK, jL, jM, jN, jO, jP int32
	var o, b0, jQ, ej, jR, ek, b1, jS, jT, el, em, jU, jV, en, jW, eo int32
	var ep, jX, jY, eq, jZ, aO, j0, b2, j1, j2, j3, er, p, q, r, j4 int32
	var j5, j6, j7, j8, j9, b3, ka, kb, kc, kd, ke, aP, kf, es, kg, kh int32
	var ki, b4, kj, et, b5, b6, kk, kl, km, kn, ko, kp, aQ, kq, kr, ks int32
	var kt, ku, aR, eu, b7, kv, kw, b8, b9, kx, ky, kz, ev, ew, kA, kB int32
	var kC, kD, kE, ex, kF, kG, ca, cb, ac, cc, ey, an, kH, ez, kI, kJ int32
	var eA, kK, kL, eB, eC, eD, eE, kM, kN, eF, cd, ao, ce, k, kO, I int32
	var eG, cf, ad, eH, kP, kQ, eI, cg, ch, ci, eJ, kR, kS, kT, kU, kV int32
	var eK, eL, eM, cj, kW, kX, kY, kZ, k0, k1, J, k2, eN, k3, K, ap int32
	var k4, eO, eP, eQ, k5, eR, eS, eT, k6, eU, eV, eW, eX, k7, k8, eY int32
	var eZ, ck, k9, la, lb, lc, ld, e0, le, e1, lf, L, lg, e2, lh, N int32
	var aq, li, e3, e4, e5, lj, e6, e7, e8, lk, e9, fa, fb, fc, ll, lm int32
	var fd, fe, cl, ln, lo, lp, lq, lr, aS, ls, w, lt, lu, lv, lw, lx int32
	var ly, cm, lz, lA, x, lB, lC, cn, lD, lE, lF int32
	var co, ff, fg, lG, lH, fh, fi, fj, fk, fl, fm, cp, lI, cq, fn, fo int64
	var cr, fp, fq, fr, aT, lJ, lK, lL, lM, fs, f, cs, s, ct, ft, fu int64
	var lN, O, aU, fv, aV, P, fw, fx, cu, fy, fz, cv, fA, fB, cw, fC int64
	var fD, ar, fE, lO int64
	var fF, fG float64
	_, _, _ = fM, fP, lD
	Q = 0
	fH = m.G0
	c = fH - 160
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	if y != 0 {
		goto ah
	}
ai:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ff = co & -4294967296
	if ff == -498216206336 {
		goto aj
	}
	if co&-17179869184 == -532575944704 {
		goto ak
	}
	m.StepsLeft = b - 1
	fU = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	t = fU
al:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	C = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fV
	if t == 0 {
		x = Q
		goto d
	}
	as = l2 + 16
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	cz = *(*int32)(unsafe.Add(a, uint32(aW)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if fW&48 != 0 {
		goto am
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+4)))
	if gE&16 == 0 {
		goto b
	}
f:
	if 1 < uint32(l1) {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gF = *(*int32)(unsafe.Add(a, uint32(a6)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	if gH != 25358736 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = gI - 16
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if gJ != gK {
		goto a
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if gL&128 != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[1])))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ay = a6
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if gP&16 == 0 {
		goto a
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	if gQ&8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	gR = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	if ba == 0 {
		bb = a9
		goto O
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if gS == 0 {
		bb = a9
		goto O
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if cQ == 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	gV = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, gU, gO|4, ay)
	a = m.M
	b = m.StepsLeft
	if gV != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ay)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bb = gX
O:
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if cR != 0 {
		ay = cR
		goto an
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	d = *(*int32)(unsafe.Add(a, uint32(gZ-4)))
	if l1 == 0 {
		goto ao
	}
	cp = *(*int64)(unsafe.Add(a, uint32(as)))
	if cp&-4294967296 == -498216206336 {
		goto ap
	}
	cq = cp
aq:
	if cq&-4294967296 == -498216206336 {
		goto ar
	}
as:
	aB = 0
	aC = d + 1
	m.StepsLeft = b - 1
	l = Fn1181(m, l0, aC, aB, aB)
	a = m.M
	b = m.StepsLeft
	if l == aB {
		x = aB
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c9 = hI - 16
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if uint32(d) < uint32(da) {
		goto at
	}
	df = c9
au:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = d
	dg = d << 3
	if dg != 0 {
		goto av
	}
aw:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if d == 0 {
		V = ai
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if hY != 0 {
		V = ai
		goto s
	}
	br = ai
	aD = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int64)(unsafe.Add(a, uint32(br)))
	if uint64(fo) < 18446743571198377984 {
		goto P
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fo)&-1048576)))
	if h == 0 {
		goto P
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ai-16)))
	E = int32(uint32(hZ)>>21) + aD
	bs = d - aD
	dh = *(*int32)(unsafe.Add(a, uint32(h)+188))
	bt = l | 1
	if dh != bt {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(E) < uint32(U) {
		goto ay
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	dj = h1 + U
	if uint32(dj) < uint32(E) {
		goto t
	}
	bu = E + bs
	bv = dj
az:
	if uint32(E) < uint32(U) {
		goto aA
	}
	bw = U
aB:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bw
	if uint32(bu) < uint32(bv) {
		goto aC
	}
	dk = bu
aD:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = dk - bw
aE:
	h7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = h7
s:
	aE = V - 16
	bx = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if uint32(bx) < uint32(aC) {
		goto aF
	}
	dq = V
	dr = aE
aG:
	ia = *(*int32)(unsafe.Add(a, uint32(dr)))
	cr = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(dq+d<<3))) = cr
	if uint64(cr) < 18446743571198377984 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cr)&-1048576)))
	if i == 0 {
		goto u
	}
	aF = 1
	F = int32(uint32(ia)>>21) + d
	ds = *(*int32)(unsafe.Add(a, uint32(i)+188))
	bz = l | aF
	if ds != bz {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(F) < uint32(W) {
		goto aH
	}
	ic = *(*int32)(unsafe.Add(a, uint32(i)+196))
	du = ic + W
	if uint32(du) < uint32(F) {
		goto v
	}
	bA = F + aF
	bB = du
aI:
	if uint32(F) < uint32(W) {
		goto aJ
	}
	bC = W
aK:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bC
	if uint32(bA) < uint32(bB) {
		goto aL
	}
	dv = bA
aM:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = dv - bC
u:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(l) | -498216206336
	x = 1
d:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lC
	cn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cn != 0 {
		goto aN
	}
aO:
	m.G0 = c + 160
	m.StepsLeft = b
	return x
ah:
	fI = 8506399
	fJ = 8430565
	fK = c + 44
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(fL) <= uint32(cx) {
		goto aP
	}
aQ:
	fM = 4
	fN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+4))))
	ae = fN + cx*40
	fO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae))), uint32(fI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+4)), uint32(fJ))
	fP = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+8)), uint32(fK))
	fQ = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+32)), uint32(fQ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+24)), uint32(fO))
	fR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	fS = fR + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+8)), uint32(fS))
	goto ai
aP:
	m.StepsLeft = b - 1
	Fn5250(m, y)
	a = m.M
	b = m.StepsLeft
	goto aQ
aj:
	t = base.I32_wrap_i64(co)
	goto al
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if ff == -532575944704 {
		goto aR
	}
	cy = 8529440
aS:
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fT
	x = Q
	goto d
aR:
	cy = 8480040
	goto aS
w:
	lz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lA
	x = cm
	goto d
aT:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(lx))) = ly
	cm = Q
	goto w
Q:
	bT = c + 40
	lM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	fs = lM | -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fs
	aM = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d6 = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + d6
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jj
	v = l0 + d6
	B = c + 72
	d7 = c + 140
	d8 = c + 152
	al = c + 56
	bU = Q
	aN = Q
	f = 0
	cs = fs
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cs&-4294967296 != -498216206336 {
		goto x
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	d9 = jm | 4
	H = base.I32_wrap_i64(cs)
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	if jn&16 == 0 {
		goto l
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+8)))
	if jo&8 != 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	jp = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(jp)+8))
	if bX == 0 {
		bY = bW
		goto R
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if jq == 0 {
		bY = bW
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if ea == 0 {
		goto l
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	jt = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, js, d9, H)
	a = m.M
	b = m.StepsLeft
	if jt != 0 {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(H)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	bY = jv
R:
	eb = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if eb != 0 {
		H = eb
		goto aV
	}
aW:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ka = *(*int32)(unsafe.Add(a, uint32(b3)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	if kc == 25358736 {
		aQ = b3
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b3
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = kd
	ke = m.G0
	aP = ke - 16
	m.G0 = aP
	kf = *(*int32)(unsafe.Add(a, uint32(B)))
	es = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = *(*int32)(unsafe.Add(a, uint32(es)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	if kh == 25358736 {
		goto aX
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(es)+4)))
	if ki&48 != 0 {
		goto aY
	}
	b4 = 0
	m.StepsLeft = b - 1
	kj = Fn5065(m, l0, B, aP+12)
	a = m.M
	b = m.StepsLeft
	if kj == b4 {
		b6 = b4
		goto T
	}
	et = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if et != 2 {
		b5 = et
		goto y
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 469, 0)
	a = m.M
	b = m.StepsLeft
	b6 = b4
T:
	m.G0 = aP + 16
	if b6 != 0 {
		goto aZ
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(kn))) = ko
	w = 0
e:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lu
	cm = w
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dW
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 84
	aT = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25358400
	bR = 56
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0 + bR
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 112
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = -541165879296
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = lJ | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	dX = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dX
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[2])))
	dY = i0 + 68
	i1 = m.G0
	n = i1 - 32
	m.G0 = n
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + 8
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i2
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i3 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3+bR)))
	aK = *(*int32)(unsafe.Add(a, uint32(i4)+844))
	i5 = *(*int32)(unsafe.Add(a, uint32(dY)))
	m.StepsLeft = b - 1
	Fn6985(m, n+24, aK, l0, i5)
	a = m.M
	b = m.StepsLeft
	d0 = n + 16
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if i6 != 0 {
		goto a0
	}
	d3 = 0
	m.StepsLeft = b - 1
	jb = Fn6640(m, l0, dZ+72, dY, d0)
	a = m.M
	b = m.StepsLeft
	if jb == d3 {
		d4 = d3
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	jc = Fn5157(m, l0, d0, 8637704, c - -64, c+bR, 0)
	a = m.M
	b = m.StepsLeft
	d4 = jc
a1:
	jd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	je = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(jd))) = je
	m.G0 = n + 32
	if d4 == 0 {
		goto aT
	}
	lL = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(lL)
	jf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(jh))) = ji
	d5 = 1
	aL = c + 28
	goto Q
am:
	if cA != 25358736 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fX = *(*int32)(unsafe.Add(a, uint32(cB)+1048))
	if fX != 0 {
		af = t
		goto m
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(fY+56)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aX)+872))
	if aW == fZ {
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if f0 == 0 {
		af = t
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	if cC == 0 {
		af = t
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if f1 != cC {
		af = t
		goto m
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[2])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+236))
	m.StepsLeft = b - 1
	Fn6986(m, c - -64, t, f4)
	a = m.M
	b = m.StepsLeft
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if f5 == 0 {
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	af = f6
m:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -523986010112
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[2])))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+236))
	at = c - -64
	au = 0
	ga = m.G0
	z = ga - 16
	m.G0 = z
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(au)
	m.StepsLeft = b - 1
	gb = Fn6859(m, l0, af, f9, z+12, z)
	a = m.M
	b = m.StepsLeft
	if gb == au {
		aw = au
		goto z
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if gc == 0 {
		goto a3
	}
	fg = *(*int64)(unsafe.Add(a, uint32(z)))
	av = base.I32_wrap_i64(fg)
	ag = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch base.I32_wrap_i64(int64(uint64(fg)>>32))&255 - 3 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	if av&24 != 0 {
		aw = au
		goto z
	}
	aY = int32(uint32(av) >> 8)
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	cD = int32(uint32(gg)>>6) & 31
	if uint32(aY) < uint32(cD) {
		goto a6
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cE = gh + (aY-cD)<<3
a7:
	lH = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(at))) = lH
U:
	aw = 1
z:
	m.G0 = z + 16
	if aw == 0 {
		goto b
	}
	fh = *(*int64)(unsafe.Add(a, uint32(c)+64))
	fi = fh & -4294967296
	if fi == -498216206336 {
		goto a8
	}
	if fi == -523986010112 {
		goto f
	}
	goto b
a3:
	*(*int64)(unsafe.Add(a, uint32(at))) = -523986010112
	goto U
a5:
	m.StepsLeft = b - 1
	ge = Fn6155(m, ag, av, at)
	a = m.M
	b = m.StepsLeft
	aw = ge
	goto z
a4:
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	lG = *(*int64)(unsafe.Add(a, uint32(gd+av<<3)))
	*(*int64)(unsafe.Add(a, uint32(at))) = lG
	goto U
a6:
	cE = ag + aY<<3 + 16
	goto a7
a8:
	ax = base.I32_wrap_i64(fh)
	gi = *(*int32)(unsafe.Add(a, uint32(ax)))
	cF = *(*int32)(unsafe.Add(a, uint32(gi)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if base.B2i32(cG != 25515568)&base.B2i32(cG != 25515592) != 0 {
		goto b
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(ax+16))))
	if gj&96 != 0 {
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	if gk != 483 {
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gm = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if gl != gm {
		goto f
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+20))
	ah = 0
	gr = m.G0
	A = gr - 16
	m.G0 = A
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(ah)
	m.StepsLeft = b - 1
	gs = Fn6859(m, l0, ax, gq|4, A+12, A)
	a = m.M
	b = m.StepsLeft
	if gs == ah {
		a3 = ah
		goto V
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	switch gt {
	case 0:
		a2 = ah
		goto A
	case 1:
		goto a9
	default:
		a3 = ah
	}
V:
	m.G0 = A + 16
	if a3 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if a4 == 0 {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[2])))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+368))
	cM = 0
	fj = *(*int64)(unsafe.Add(a, uint32(a4+16)))
	if fj&8 == 0 {
		a5 = cM
		goto W
	}
	cN = base.I32_wrap_i64(fj)
	cO = 0
	if base.B2i32(cN&16 == cO)|base.B2i32(cN&96 == cO) != 0 {
		a5 = cM
		goto W
	}
	fk = *(*int64)(unsafe.Add(a, uint32(a4+48)))
	if fk&-4294967296 == -489626271744 {
		goto ba
	}
	cP = 0
bb:
	a5 = base.B2i32(cP == gD)
W:
	if a5 == 0 {
		goto b
	}
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = a2
	a3 = 1
	goto V
a9:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if cH&8 == 0 {
		goto B
	}
	aZ = int32(uint32(cH) >> 8)
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(a0)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	cI = int32(uint32(gv)>>6) & 31
	if uint32(aZ) < uint32(cI) {
		goto bc
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+(aZ-cI)<<3)))
	cK = *(*int32)(unsafe.Add(a, uint32(gy)))
	if cK == 0 {
		goto B
	}
	a1 = cK
bd:
	gz = *(*int32)(unsafe.Add(a, uint32(a1)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cL = *(*int32)(unsafe.Add(a, uint32(gA)))
	if base.B2i32(cL == 25515568)|base.B2i32(cL == 25515592) != 0 {
		a2 = a1
		goto A
	}
B:
	a2 = 0
	goto A
bc:
	gw = *(*int32)(unsafe.Add(a, uint32(a0+aZ<<3+16)))
	cJ = *(*int32)(unsafe.Add(a, uint32(gw)))
	if cJ != 0 {
		a1 = cJ
		goto bd
	}
	goto B
ba:
	cP = base.I32_wrap_i64(fk)
	goto bb
a:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aJ
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iV
	m.StepsLeft = b - 1
	dV = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dV
	if dV == aJ {
		cm = aJ
		goto w
	}
	d5 = aJ
	aL = c + 28
	goto Q
ao:
	bc = 0
	m.StepsLeft = b - 1
	u = Fn1181(m, l0, d, bc, bc)
	a = m.M
	b = m.StepsLeft
	if u == bc {
		x = Q
		goto d
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cS = g2 - 16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if uint32(d) < uint32(cT) {
		goto be
	}
	cY = cS
bf:
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = d
	cZ = d << 3
	if cZ != 0 {
		goto bg
	}
bh:
	if d == 0 {
		goto n
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if hi != 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bf = c0
	az = 0
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(bf)))
	if uint64(fm) < 18446743571198377984 {
		goto X
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fm)&-1048576)))
	if g == 0 {
		goto X
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c0-16)))
	D = int32(uint32(hj)>>21) + az
	bg = d - az
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	bh = u | 1
	if c1 != bh {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(D) < uint32(S) {
		goto bj
	}
	hl = *(*int32)(unsafe.Add(a, uint32(g)+196))
	c3 = hl + S
	if uint32(c3) < uint32(D) {
		goto C
	}
	bi = D + bg
	bj = c3
bk:
	if uint32(D) < uint32(S) {
		goto bl
	}
	bk = S
bm:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = bk
	if uint32(bi) < uint32(bj) {
		goto bn
	}
	c4 = bi
bo:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = c4 - bk
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(u) | -498216206336
	x = 1
	goto d
be:
	bd = d << 3
	cU = cT - d
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fl = *(*int64)(unsafe.Add(a, uint32(g3+bd)))
	if uint64(fl) < 18446743571198377984 {
		goto i
	}
	R = base.I32_wrap_i64(fl)
	cV = R & -1048576
	g4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if g4 != 0 {
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cV)+32))
	g6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g5)+8))))
	if g6 == 0 {
		goto i
	}
	be = R & -1048576
	g7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be|int32(uint32(R)>>6)&16380-192)))))
	if int32(uint32(g7)>>(uint(int32(uint32(R)>>3))%32))&1 != 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(be)+32))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	if g8 == 1 {
		goto bq
	}
br:
	hd = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(R&-4096)+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(he<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, hd, R, hf)
	a = m.M
	b = m.StepsLeft
i:
	cX = cU - 1
	if cX != 0 {
		bd = bd + 8
		cU = cX
		goto bp
	}
	hg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cY = hg - 16
	goto bf
bq:
	g9 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+68))
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb+172)))
	if ha != hc {
		goto i
	}
	goto br
bg:
	hh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	base.MemoryCopy(m, hh, g1, cZ)
	goto bh
X:
	c5 = az + 1
	if d != c5 {
		bf = bf + 8
		az = c5
		goto bi
	}
	goto n
C:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if hm != 1 {
		goto D
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bh&-1048576)))
	if hn != 0 {
		goto D
	}
	if c1 != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bg
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = bh
	hp = *(*int32)(unsafe.Add(a, uint32(g)+172))
	hq = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(hp) < uint32(hq) {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
D:
	goto n
bj:
	c2 = D + bg
	if uint32(c2) < uint32(S) {
		goto C
	}
	hk = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bi = c2
	bj = hk + S
	goto bk
bl:
	bk = D
	goto bm
bn:
	c4 = bj
	goto bo
bu:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	ho = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if ho == 0 {
		goto bu
	}
	goto bt
ap:
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[1])))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	aA = base.I32_wrap_i64(cp)
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+4)))
	if hu&16 == 0 {
		goto a
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if hv&8 != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	hw = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	if bn == 0 {
		bo = bm
		goto Y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if hx == 0 {
		bo = bm
		goto Y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if c6 == 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	hA = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, hz, ht|4, aA)
	a = m.M
	b = m.StepsLeft
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	bo = hC
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if c7 != 0 {
		aA = c7
		goto bv
	}
	lI = *(*int64)(unsafe.Add(a, uint32(as)))
	cq = lI
	goto aq
bw:
	ij = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bD = ij - 16
	X = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if X != ik {
		goto a
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if il&128 != 0 {
		goto a
	}
	aG = 0
	m.StepsLeft = b - 1
	e = Fn1181(m, l0, X+d, aG, aG)
	a = m.M
	b = m.StepsLeft
	if e == aG {
		x = aG
		goto d
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+40))
	in = *(*int32)(unsafe.Add(a, uint32(im)+12))
	io = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dw = io - 16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if uint32(d) < uint32(dx) {
		goto bx
	}
	dA = dw
by:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = d
	dB = d << 3
	if dB != 0 {
		goto bz
	}
bA:
	if d == 0 {
		goto E
	}
	iD = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if iD != 0 {
		goto E
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = dC
	aI = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(bG)))
	if uint64(fq) < 18446743571198377984 {
		goto Z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fq)&-1048576)))
	if dD == 0 {
		goto Z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(dC-16)))
	m.StepsLeft = b - 1
	Fn1174(m, dD, e, 1, int32(uint32(iE)>>21)+aI, d-aI)
	a = m.M
	b = m.StepsLeft
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bH = d + X
	dG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = dG - 16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if uint32(bJ) < uint32(bH) {
		goto bD
	}
bE:
	dK = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(dK-16))))
	if iH&128 != 0 {
		goto bF
	}
	dM = dK
bG:
	dN = X << 3
	if dN != 0 {
		goto bH
	}
bI:
	if X == 0 {
		goto o
	}
	iM = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if iM != 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = X
	bL = dO + d<<3
	bM = 0 - d
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int64)(unsafe.Add(a, uint32(bL)))
	if uint64(fr) < 18446743571198377984 {
		goto aa
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fr)&-1048576)))
	if j == 0 {
		goto aa
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dO-16)))
	G = int32(uint32(iN)>>21) - bM
	dP = *(*int32)(unsafe.Add(a, uint32(j)+188))
	bN = e | 1
	if dP != bN {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(G) < uint32(Y) {
		goto bK
	}
	iP = *(*int32)(unsafe.Add(a, uint32(j)+196))
	dR = iP + Y
	if uint32(dR) < uint32(G) {
		goto F
	}
	bO = G + ak
	bP = dR
bL:
	if uint32(G) < uint32(Y) {
		goto bM
	}
	bQ = Y
bN:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bQ
	if uint32(bO) < uint32(bP) {
		goto bO
	}
	dS = bO
bP:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = dS - bQ
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(e) | -498216206336
	x = 1
	goto d
ar:
	c8 = base.I32_wrap_i64(cq)
	hD = *(*int32)(unsafe.Add(a, uint32(c8)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	if hF == 25358736 {
		goto bw
	}
	goto as
at:
	bp = d << 3
	db = da - d
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fn = *(*int64)(unsafe.Add(a, uint32(hJ+bp)))
	if uint64(fn) < 18446743571198377984 {
		goto j
	}
	T = base.I32_wrap_i64(fn)
	dc = T & -1048576
	hK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if hK != 0 {
		goto j
	}
	hL = *(*int32)(unsafe.Add(a, uint32(dc)+32))
	hM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hL)+8))))
	if hM == 0 {
		goto j
	}
	bq = T & -1048576
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq|int32(uint32(T)>>6)&16380-192)))))
	if int32(uint32(hN)>>(uint(int32(uint32(T)>>3))%32))&1 != 0 {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+16)))
	if hO == 1 {
		goto bR
	}
bS:
	hT = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(T&-4096)+4)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, hT, T, hV)
	a = m.M
	b = m.StepsLeft
j:
	de = db - 1
	if de != 0 {
		bp = bp + 8
		db = de
		goto bQ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	df = hW - 16
	goto au
bR:
	hP = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+68))
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR+172)))
	if hQ != hS {
		goto j
	}
	goto bS
av:
	hX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	base.MemoryCopy(m, hX, hH, dg)
	goto aw
bT:
	V = ai
	goto s
P:
	dl = aD + 1
	if d != dl {
		br = br + 8
		aD = dl
		goto ax
	}
	goto bT
t:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if h2 != 1 {
		goto G
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bt&-1048576)))
	if h3 != 0 {
		goto G
	}
	if dh != 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bs
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = bt
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(h5) < uint32(h6) {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
G:
	goto aE
ay:
	di = E + bs
	if uint32(di) < uint32(U) {
		goto t
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bu = di
	bv = h0 + U
	goto az
aA:
	bw = E
	goto aB
aC:
	dk = bv
	goto aD
bW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	m.StepsLeft = b - 1
	h4 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if h4 == 0 {
		goto bW
	}
	goto bV
aF:
	if uint32(bx) < uint32(d) {
		goto bX
	}
	dm = V
bY:
	by = dm + bx<<3
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(by))) = -506806140927
	dn = by + 8
	do = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dn != do+aC<<3 {
		by = dn
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(do-12))) = aC
	dp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dq = dp
	dr = dp - 16
	goto aG
bX:
	h8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = h8 | 128
	h9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dm = h9
	goto bY
v:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if id != 1 {
		goto H
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bz&-1048576)))
	if ie != 0 {
		goto H
	}
	if ds != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = bz
	ih = *(*int32)(unsafe.Add(a, uint32(i)+172))
	ii = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(ih) < uint32(ii) {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
H:
	goto u
aH:
	dt = F + aF
	if uint32(dt) < uint32(W) {
		goto v
	}
	ib = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bA = dt
	bB = ib + W
	goto aI
aJ:
	bC = F
	goto aK
aL:
	dv = bB
	goto aM
b2:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	m.StepsLeft = b - 1
	ig = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if ig == 0 {
		goto b2
	}
	goto b1
bx:
	ip = m.G1
	bE = d << 3
	dy = dx - d
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fp = *(*int64)(unsafe.Add(a, uint32(iq+bE)))
	if uint64(fp) < 18446743571198377984 {
		goto k
	}
	aj = base.I32_wrap_i64(fp)
	aH = aj & -1048576
	ir = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ir != 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	is = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)+8))))
	if is == 0 {
		goto k
	}
	it = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH+int32(uint32(aj)>>6)&16380-192)))))
	if int32(uint32(it)>>(uint(int32(uint32(aj)>>3))%32))&1 != 0 {
		goto k
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+16)))
	if iu == 1 {
		goto b4
	}
b5:
	iy = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(aj&-4096)+4)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, iy, aj, iA)
	a = m.M
	b = m.StepsLeft
k:
	dz = dy - 1
	if dz != 0 {
		bE = bE + 8
		dy = dz
		goto b3
	}
	iB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dA = iB - 16
	goto by
b4:
	iv = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+68))
	ix = *(*int32)(unsafe.Add(a, uint32(ip+172)))
	if iw != ix {
		goto k
	}
	goto b5
bz:
	iC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, iC, in, dB)
	goto bA
E:
	goto bC
Z:
	dE = aI + 1
	if d != dE {
		bG = bG + 8
		aI = dE
		goto bB
	}
	goto E
bD:
	if uint32(bJ) < uint32(d) {
		goto b6
	}
	dH = dG
b7:
	bK = dH + bJ<<3
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bK))) = -506806140927
	dI = bK + 8
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dI != dJ+bH<<3 {
		bK = dI
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dJ-12))) = bH
	goto bE
b6:
	iF = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = iF | 128
	iG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dH = iG
	goto b7
bF:
	iI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dL = iI - 16
	iJ = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = iJ | 128
	iK = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dM = iK
	goto bG
bH:
	iL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, iL+d<<3, dM, dN)
	goto bI
aa:
	dT = 1
	dU = ak - dT
	if dU != 0 {
		ak = dU
		bL = bL + 8
		bM = bM - dT
		goto bJ
	}
	goto o
F:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if iQ != 1 {
		goto I
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bN&-1048576)))
	if iR != 0 {
		goto I
	}
	if dP != 0 {
		goto b9
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = bN
	iT = *(*int32)(unsafe.Add(a, uint32(j)+172))
	iU = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(iT) < uint32(iU) {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
I:
	goto o
bK:
	dQ = G + ak
	if uint32(dQ) < uint32(Y) {
		goto F
	}
	iO = *(*int32)(unsafe.Add(a, uint32(j)+196))
	bO = dQ
	bP = iO + Y
	goto bL
bM:
	bQ = G
	goto bN
bO:
	dS = bP
	goto bP
cb:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	m.StepsLeft = b - 1
	iS = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if iS == 0 {
		goto cb
	}
	goto ca
a0:
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bS = int32(uint32(i7) >> 8)
	i8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	d1 = int32(uint32(i9)>>6) & 31
	if uint32(bS) < uint32(d1) {
		goto cc
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	d2 = ja + (bS-d1)<<3
cd:
	lK = *(*int64)(unsafe.Add(a, uint32(d2)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = lK
	goto a2
cc:
	d2 = aK + bS<<3 + 16
	goto cd
ce:
	m.StepsLeft = b - 1
	ls = Fn1146(m, l0, aL, ar)
	a = m.M
	b = m.StepsLeft
	if ls == 0 {
		goto cf
	}
	lO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = lO | -498216206336
	w = 1
	goto e
p:
	if l1 != aN {
		goto cg
	}
	goto ce
x:
	if 9007199254740991 <= uint64(f) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	le = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = le
	if uint64(f) <= 2147483647 {
		goto ci
	}
	lf = m.G0
	L = lf - 48
	m.G0 = L
	if uint64(f) <= 4294967295 {
		goto cj
	}
	e2 = L + 16
	if 10000000000 <= uint64(f) {
		goto ck
	}
	cw = f
	N = e2
cl:
	fC = 100000000
	fD = base.I64_div_u_s(cw, fC)
	aq = 1
	li = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(fD)<<(uint(aq)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(li)
	e3 = base.I32_wrap_i64(cw - fD*fC)
	e4 = 1000000
	e5 = base.I32_div_u_s(e3, e4)
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(e5<<(uint(aq)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(lj)
	e6 = e3 - e5*e4
	e7 = 10000
	e8 = base.I32_div_u_s(e6, e7)
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(e8<<(uint(aq)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(lk)
	e9 = e6 - e8*e7
	fa = 65535
	fb = 100
	fc = base.I32_div_u_s(e9&fa, fb)
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(fc<<(uint(aq)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(ll)
	lm = int32(*(*uint16)(unsafe.Add(a, uint32((e9-fc*fb)&fa<<(uint(aq)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(N)+8)) = uint16(lm)
	fd = N + 10
cm:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	fe = L + 16
	m.StepsLeft = b - 1
	cl = Fn6707(m, l0, fe, fd-fe, L+8)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto cn
	}
co:
	m.G0 = L + 48
	if cl != 0 {
		goto ab
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lo = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lo
	w = 0
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	kq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	if ks == 25358736 {
		goto cp
	}
	m.StepsLeft = b - 1
	ku = Fn1138(m, l0, bT, c+144)
	a = m.M
	b = m.StepsLeft
	if ku == 0 {
		goto g
	}
	lN = *(*int64)(unsafe.Add(a, uint32(c)+144))
	O = lN
cq:
	aU = f + O
	if 9007199254740992 <= uint64(aU) {
		goto cr
	}
	if d5|base.B2i32(uint64(O-4294967296) < 18446744069414584321) == 0 {
		goto cs
	}
	if base.B2i32(O == 0) == 0 {
		goto q
	}
	ar = f
	aS = 1
	goto p
ac:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = kp
	goto S
ct:
	if q&1 == 0 {
		goto cu
	}
	if r == 0 {
		goto x
	}
	goto ac
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aM
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	jw = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jw
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = C
	jx = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = jx
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d9
	jy = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(H)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	ec = *(*int32)(unsafe.Add(a, uint32(jB)+20))
	if ec != 0 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	jC = Fn6978(m, l0, d8, al, d7, B)
	a = m.M
	b = m.StepsLeft
	if jC != 0 {
		goto ad
	}
cy:
	er = 0
	p = er
	q = er
	r = bU
c:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j8))) = j9
	if p == 0 {
		goto ct
	}
	goto aW
l:
	goto cv
ad:
	s = *(*int64)(unsafe.Add(a, uint32(c)+72))
	ct = s & -4294967296
	if ct != -541165879296 {
		goto cz
	}
	ef = 0
	p = ef
	q = 1
	r = base.B2i32(base.I32_wrap_i64(s) != ef)
	goto c
cA:
	m.StepsLeft = b - 1
	jD = m.T0[ed].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d8, al, d7, B)
	a = m.M
	b = m.StepsLeft
	if jD == 0 {
		goto cy
	}
	goto ad
cw:
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if ed != 0 {
		goto cA
	}
	goto cx
cB:
	Z = 1
	aa = 0
	if s&-17179869184 == -532575944704 {
		goto cC
	}
	if uint64(s) <= 18446743528248705023 {
		goto cD
	}
	ft = int64(uint64(s+498216206336) >> 32)
	if uint64(ft) <= 3 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	if ct == -523986010112 {
		goto cF
	}
	if ct != -515396075520 {
		goto cB
	}
	ee = 0
	p = ee
	q = 1
	r = base.B2i32(base.I32_wrap_i64(s) != ee)
	goto c
cF:
	p = 1
	q = H
	r = bU
	goto c
cC:
	p = aa
	q = Z
	r = 0
	goto c
cD:
	fF = base.F64_reinterpret_i64(s)
	fG = float64(0)
	p = aa
	q = Z
	r = base.F64_gt(fF, fG) | base.F64_lt(fF, fG)
	goto c
cG:
	am = base.I32_wrap_i64(s)
	bZ = *(*int32)(unsafe.Add(a, uint32(am)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+4)))
	if jG&48 != 0 {
		b2 = bZ
		goto ae
	}
	jH = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	if jI != 25437567 {
		b2 = bZ
		goto ae
	}
	eh = *(*int32)(unsafe.Add(a, uint32(am)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+4)))
	if jJ&48 != 0 {
		aO = am
		goto J
	}
	ab = am
	ei = eh
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	if jL != 25437567 {
		aO = ab
		goto J
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+672))
	jO = *(*int32)(unsafe.Add(a, uint32(ei)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if jN == jP {
		aO = ab
		goto J
	}
	o = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if o == 0 {
		goto h
	}
	b0 = o & -1048576
	jQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if jQ != 0 {
		goto h
	}
	ej = b0 - -64
	jR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ej+int32(uint32(o)>>6)&16380-256)))))
	ek = int32(uint32(o) >> 3)
	if int32(uint32(jR)>>(uint(ek)%32))&1 != 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	jS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)+8))))
	if jS != 0 {
		goto cI
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if jW == 1 {
		goto h
	}
	eo = 1
	ep = ek&131071 + eo
	jX = 0
	jY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ej+int32(uint32(ep)>>3)&32764-256)))))
	if int32(uint32(jY)>>(uint(ep)%32))&eo == jX {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3593(m, o)
	a = m.M
	b = m.StepsLeft
h:
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+4)))
	if jZ&48 == 0 {
		ab = o
		ei = eq
		goto cH
	}
	aO = o
J:
	j0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b2 = j0
ae:
	j1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+4)))
	p = aa
	q = Z
	r = base.B2i32(j3&64 == 0)
	goto c
cE:
	eg = 1
	switch base.I32_wrap_i64(ft) - eg {
	case 0:
	case 1:
		goto cJ
	case 2:
		p = aa
		q = Z
		r = eg
		goto c
	default:
		goto cG
	}
	jF = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))+4))
	p = aa
	q = Z
	r = base.B2i32(jF != 0)
	goto c
cJ:
	jE = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))+4))
	p = aa
	q = Z
	r = base.B2i32(jE != 0)
	goto c
cI:
	jT = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	el = 7
	em = o & el
	if em == el {
		goto cK
	}
	en = em
cL:
	m.StepsLeft = b - 1
	Fn3508(m, jT, o&-8, en)
	a = m.M
	b = m.StepsLeft
	goto h
cK:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU<<2)+uint32(_consts[3])))
	en = jV
	goto cL
y:
	*(*uint8)(unsafe.Add(a, uint32(c+144))) = uint8(base.B2i32(b5 == 0))
	b6 = 1
	goto T
aX:
	b5 = 0
	goto y
aY:
	b5 = 1
	goto y
aZ:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	km = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(kl))) = km
	if kk != 0 {
		goto ac
	}
	goto x
cu:
	w = 0
	goto e
r:
	ar = aU
	aS = 1
	goto p
g:
	w = 0
	goto e
cp:
	kt = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(kt-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = fu
	O = fu
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 595, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto e
q:
	eM = 1
	cj = base.I32_wrap_i64(f)<<(uint(eM)%32) | eM
	aV = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if kW != 0 {
		goto cN
	}
cO:
	m.StepsLeft = b - 1
	kY = Fn1139(m, l0, bT, bT, aV, c+132, al)
	a = m.M
	b = m.StepsLeft
	if kY == 0 {
		goto g
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if kZ == 0 {
		goto cP
	}
cQ:
	cv = aV + 1
	if O != cv {
		cj = cj + 2
		aV = cv
		goto cM
	}
	ar = f + cv
	aS = 1
	goto p
cs:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eu = *(*int32)(unsafe.Add(a, uint32(aR)))
	b7 = *(*int32)(unsafe.Add(a, uint32(eu)))
	kv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if kv != 25358736 {
		goto K
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	b8 = kw - 16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if b9 != kx {
		goto af
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if ky&128 != 0 {
		goto af
	}
	if uint64(O) <= uint64(base.I64_extend_i32_u(b9)) {
		goto L
	}
af:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+8)))
	if kz&4 != 0 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if ev == 0 {
		goto L
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	kB = *(*int32)(unsafe.Add(a, uint32(kA+56)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+36))
	if ev != kC {
		goto K
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ew)+1152))
	if kD == 0 {
		goto L
	}
K:
	m.StepsLeft = b - 1
	kE = Fn1136(m, aR)
	a = m.M
	b = m.StepsLeft
	if kE|base.B2i32(268435453 < uint64(aU)) != 0 {
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kF = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(kF-12)))
	ca = ex
	cb = kG
cR:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cc = base.I32_wrap_i64(f)
	ey = base.I32_wrap_i64(O)
	if uint32(cb) < uint32(ey) {
		goto cS
	}
	an = ey
cT:
	m.StepsLeft = b - 1
	kH = Fn1141(m, ac, l0, cc, an)
	a = m.M
	b = m.StepsLeft
	switch kH {
	case 0:
		goto g
	case 1:
		goto cU
	default:
		goto q
	}
L:
	if 268435453 < uint64(aU) {
		goto q
	}
	ca = aR
	cb = b9
	goto cR
cU:
	ez = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ez-16))))
	if kI&128 != 0 {
		goto cV
	}
	eB = ez
cW:
	eC = 3
	eD = cc << (uint(eC) % 32)
	eE = an << (uint(eC) % 32)
	if eE != 0 {
		goto cX
	}
cY:
	if an == 0 {
		goto r
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ac&-1048576)))
	if kN != 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cd = eF + eD
	ao = an
	ce = 0 - cc
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int64)(unsafe.Add(a, uint32(cd)))
	if uint64(fv) < 18446743571198377984 {
		goto ag
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fv)&-1048576)))
	if k == 0 {
		goto ag
	}
	kO = *(*int32)(unsafe.Add(a, uint32(eF-16)))
	I = int32(uint32(kO)>>21) - ce
	eG = *(*int32)(unsafe.Add(a, uint32(k)+188))
	cf = ac | 1
	if eG != cf {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(I) < uint32(ad) {
		goto c0
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(k)+196))
	eI = kQ + ad
	if uint32(eI) < uint32(I) {
		goto M
	}
	cg = I + ao
	ch = eI
c1:
	if uint32(I) < uint32(ad) {
		goto c2
	}
	ci = ad
c3:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = ci
	if uint32(cg) < uint32(ch) {
		goto c4
	}
	eJ = cg
c5:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = eJ - ci
c6:
	goto r
cS:
	an = cb
	goto cT
cV:
	kJ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	eA = kJ - 16
	kK = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = kK | 128
	kL = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	eB = kL
	goto cW
cX:
	kM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	base.MemoryCopy(m, kM+eD, eB, eE)
	goto cY
ag:
	eK = 1
	eL = ao - eK
	if eL != 0 {
		cd = cd + 8
		ao = eL
		ce = ce - eK
		goto cZ
	}
	goto r
M:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if kR != 1 {
		goto N
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cf&-1048576)))
	if kS != 0 {
		goto N
	}
	if eG != 0 {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = cf
	kU = *(*int32)(unsafe.Add(a, uint32(k)+172))
	kV = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(kU) < uint32(kV) {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
N:
	goto c6
c0:
	eH = I + ao
	if uint32(eH) < uint32(ad) {
		goto M
	}
	kP = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cg = eH
	ch = kP + ad
	goto c1
c2:
	ci = I
	goto c3
c4:
	eJ = ch
	goto c5
c9:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	m.StepsLeft = b - 1
	kT = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if kT == 0 {
		goto c9
	}
	goto c8
cN:
	m.StepsLeft = b - 1
	kX = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if kX == 0 {
		goto g
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	k0 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k0
	P = f + aV
	if uint64(P) <= 2147483647 {
		goto da
	}
	k1 = m.G0
	J = k1 - 48
	m.G0 = J
	if uint64(P) <= 4294967295 {
		goto db
	}
	eN = J + 16
	if 10000000000 <= uint64(P) {
		goto dc
	}
	cu = P
	K = eN
dd:
	fy = 100000000
	fz = base.I64_div_u_s(cu, fy)
	ap = 1
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(fz)<<(uint(ap)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(k4)
	eO = base.I32_wrap_i64(cu - fz*fy)
	eP = 1000000
	eQ = base.I32_div_u_s(eO, eP)
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(eQ<<(uint(ap)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(k5)
	eR = eO - eQ*eP
	eS = 10000
	eT = base.I32_div_u_s(eR, eS)
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(eT<<(uint(ap)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(k6)
	eU = eR - eT*eS
	eV = 65535
	eW = 100
	eX = base.I32_div_u_s(eU&eV, eW)
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<(uint(ap)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(K)+6)) = uint16(k7)
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32((eU-eX*eW)&eV<<(uint(ap)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(K)+8)) = uint16(k8)
	eY = K + 10
de:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	eZ = J + 16
	m.StepsLeft = b - 1
	ck = Fn6707(m, l0, eZ, eY-eZ, J+8)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto df
	}
dg:
	m.G0 = J + 48
	if ck == 0 {
		k9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
		la = *(*int32)(unsafe.Add(a, uint32(c)+68))
		*(*int32)(unsafe.Add(a, uint32(k9))) = la
		goto g
	}
dh:
	m.StepsLeft = b - 1
	lb = Fn6838(m, l0, aL, B, al, 1)
	a = m.M
	b = m.StepsLeft
	lc = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(lc))) = ld
	if lb == 0 {
		goto g
	}
	goto cQ
da:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cj
	goto dh
db:
	m.StepsLeft = b - 1
	k2 = Fn622(m, J+16, base.I32_wrap_i64(P))
	a = m.M
	b = m.StepsLeft
	eY = k2
	goto de
dc:
	fw = 10000000000
	fx = base.I64_div_u_s(P, fw)
	m.StepsLeft = b - 1
	k3 = Fn622(m, eN, base.I32_wrap_i64(fx))
	a = m.M
	b = m.StepsLeft
	cu = P - fx*fw
	K = k3
	goto dd
df:
	*(*int32)(unsafe.Add(a, uint32(B))) = ck
	goto dg
ch:
	e0 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 595, e0, 1)
	a = m.M
	b = m.StepsLeft
	w = e0
	goto e
ab:
	m.StepsLeft = b - 1
	lp = Fn6838(m, l0, aL, B, al, 1)
	a = m.M
	b = m.StepsLeft
	lq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(lq))) = lr
	if lp == 0 {
		goto di
	}
	ar = f + 1
	aS = 0
	goto p
ci:
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = base.I32_wrap_i64(f)<<(uint(e1)%32) | e1
	goto ab
cj:
	m.StepsLeft = b - 1
	lg = Fn622(m, L+16, base.I32_wrap_i64(f))
	a = m.M
	b = m.StepsLeft
	fd = lg
	goto cm
ck:
	fA = 10000000000
	fB = base.I64_div_u_s(f, fA)
	m.StepsLeft = b - 1
	lh = Fn622(m, e2, base.I32_wrap_i64(fB))
	a = m.M
	b = m.StepsLeft
	cw = f - fB*fA
	N = lh
	goto cl
cn:
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	goto co
di:
	w = 0
	goto e
cg:
	fE = *(*int64)(unsafe.Add(a, uint32(as+aN<<3)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fE
	bU = aS
	aN = aN + 1
	f = ar
	cs = fE
	goto aU
cf:
	w = 0
	goto e
aN:
	lD = 8
	lE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cn)+8))))
	lF = lE - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cn)+8)), uint32(lF))
	goto aO
}
func Fn3041(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e6, d, C, k, bL, bM, e7, bN, e8, e9, bO, fa, fb, bP, fc int32
	var fd, bQ, bR, fe, ff, bS, au, bT, av, bU, bV, aw, fg, fh, ax, fi int32
	var bW, fj, bX, bY, bZ, w, fk, fl, ay, fm, D, b0, R, E, fn, fo int32
	var fp, az, fq, b1, fr, fs, ft, aA, fu, b2, fv, fw, fx, aB, fy, b3 int32
	var fz, b4, aC, b5, b6, fA, b7, aD, fB, aE, b8, aF, b9, S, T, fC int32
	var fD, fE, fF, ca, cb, cc, cd, ce, cf, fG, fH, fI, fJ, cg, fK, ch int32
	var ci, fL, cj, ck, cl, fM, cm, cn, co, cp, cq, x, q, l, F, U int32
	var aG, aH, cr, G, H, fN, V, h, aI, n, cs, ct, aJ, fO, W, cu int32
	var cv, aK, fP, X, cw, cx, aL, fQ, aM, cy, cz, cA, fR, c, fS, fT int32
	var aN, cB, cC, cD, aO, cE, cF, cG, cH, cI, aP, cJ, fU, cK, cL, aQ int32
	var cM, Y, I, aR, fV, cN, cO, cP, e, cQ, cR, cS, cT, Z, cU, cV int32
	var fW, cW, fX, cX, J, cY, cZ, fY, fZ, c0, c1, f0, aS, c2, f1, aT int32
	var aU, aV, aW, c3, f2, aa, c4, f3, aX, f4, f5, c5, aY, c6, f6, aZ int32
	var a0, a1, f7, a2, c7, a3, f8, c8, ab, c9, ac, da, f9, db, ga, a4 int32
	var a5, a6, a7, dc, gb, dd, de, df, gc, dg, dh, di, a8, ad, dj, ae int32
	var dk, gd, dl, dm, dn, do, dp, ge, af, ag, a9, ba, dq, dr, ds, dt int32
	var gf, du, dv, dw, bb, dx, dy, dz, dA, gg, dB, dC, dD, dE, dF, gh int32
	var ah, ai, bc, dG, dH, dI, dJ, bd, K, dK, r, gi, o, dL, dM, be int32
	var gj, gk, gl, bf, bg, dN, gm, bh, bi, gn, dO, dP, gp, dQ, dR, gq int32
	var dS, gr, g, gs, gt, gu, p, gv, gw, dT, dU, L, bj, dV, dW, dX int32
	var dY, dZ, d0, bk, d1, d2, d3, gx, gy, d4, d5, bl, d6, d7, gz, d8 int32
	var d9, gA, ea, aj, y, eb, ec, gB, bm, bn, ak, ed, ee, gC, gD, ef int32
	var eg, eh, ei, ej, bo, gE, ek, bp, gF, N, bq, gG, O, s, el, gH int32
	var gI, gJ, gK, em, al, en, gL, am, t, eo, ep, gM, gN, gO, gP, gQ int32
	var gR, u, eq, gS, gT, gU, gV, an, er, z, es, gW, gX, i, et, eu int32
	var br, ev, ew, v, bs, ex, bt, bu, ey, ez, eA, bv, eB, eC, bw, eD int32
	var bx, by, bz, gY, eE, eF, bA, gZ, eG, eH, g0, g1, eI, P, eJ, eK int32
	var eL, eM, bB, bC, bD, eN, g2, eO, eP, bE, eQ, eR, eS, eT, bF, bG int32
	var g3, bH, eU, eV, Q, g4, A, eW, eX, g5, eY, g6, eZ, g7, j, bI int32
	var g8, bJ, e0, e1, g9, e2, e3, ha, ao, hb, hc, ap, hd, aq, he, hf int32
	var ar, hg, as, hh, at, hi int32
	var hj, hk, e4, hl, hm, hn, ho, hp, bK, f, e5, hq, hr, hs, ht, hu int64
	var hv, hw int64
	_, _, _, _ = gu, gG, gR, g0
	B = 0
	e6 = m.G0
	d = e6 - 96
	m.G0 = d
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+180)))
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+404)))
	e4 = hj + hk
	if 4294967296 <= uint64(e4) {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	bL = C + k
	if 16777217 <= uint32(bL) {
		goto r
	}
	if k == 0 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if uint32(fb) < uint32(bL) {
		goto t
	}
	bQ = k
u:
	bR = C << 2
	if bR != 0 {
		goto v
	}
w:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = ff + C
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if bS == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	bT = bS << 2
	av = bT - 4
	bU = 12
	if av&bU != bU {
		goto x
	}
	bZ = au
y:
	if uint32(av) < 12 {
		goto d
	}
	w = bZ
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = fk + fl
	fm = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = 8
	b0 = int32(uint32(fm)>>(uint(D)%32)) + k
	*(*uint16)(unsafe.Add(a, uint32(ay)+13)) = uint16(b0)
	R = 15
	E = 16
	fn = int32(uint32(b0) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ay+R))) = uint8(fn)
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(w+4)))
	az = fo + fp
	fq = *(*int32)(unsafe.Add(a, uint32(az)+12))
	b1 = int32(uint32(fq)>>(uint(D)%32)) + k
	*(*uint16)(unsafe.Add(a, uint32(az)+13)) = uint16(b1)
	fr = int32(uint32(b1) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(az+R))) = uint8(fr)
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(w+D)))
	aA = fs + ft
	fu = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	b2 = int32(uint32(fu)>>(uint(D)%32)) + k
	*(*uint16)(unsafe.Add(a, uint32(aA)+13)) = uint16(b2)
	fv = int32(uint32(b2) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aA+R))) = uint8(fv)
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aB = fw + fx
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	b3 = int32(uint32(fy)>>(uint(D)%32)) + k
	*(*uint16)(unsafe.Add(a, uint32(aB)+13)) = uint16(b3)
	fz = int32(uint32(b3) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aB+R))) = uint8(fz)
	b4 = w + E
	if b4 != au+bT {
		w = b4
		goto z
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	b6 = b5 & 4
	if b6 == 0 {
		goto A
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+70)))
	if b5&2097152 == 0 {
		S = aD
		T = b7
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	aE = 255
	b8 = int32(uint32(fB)>>2) & aE
	aF = b8 + b7&aE
	if aF&aE == aF {
		S = aD
		T = aF
		goto i
	}
	if b8 != 0 {
		goto B
	}
	b9 = 0
C:
	S = aD
	T = b9
i:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if fC == 0 {
		goto D
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = fF
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ca != 0 {
		goto E
	}
	cb = 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if cc != 0 {
		goto G
	}
	cd = 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if ce != 0 {
		goto I
	}
	cf = 4
J:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = cf
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = fK
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if ch != 0 {
		goto K
	}
	ci = 4
L:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ci
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fL
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if cj != 0 {
		goto M
	}
	ck = 4
N:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ck
	hl = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hp
	cl = 0
	fM = T & 255
	cm = d + 32
	cn = d + 24
	co = d + 16
	cp = d + 8
	cq = d + 40
	x = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cl <= x {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8595743
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hh = m.G0
	at = hh - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = l1
	m.StepsLeft = b - 1
	hi = Fn10873(m, 8584077, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = hi
	base.Wasm_trap_unreachable()
	for {
	}
P:
	hf = m.G0
	ar = hf - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = e3
	*(*int32)(unsafe.Add(a, uint32(ar))) = l1
	m.StepsLeft = b - 1
	hg = Fn10873(m, 8584077, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = hg
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	hd = m.G0
	aq = hd - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ
	m.StepsLeft = b - 1
	he = Fn10873(m, 8584077, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = he
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return ap
R:
	if K == 0 {
		ap = B
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if 2147483649 <= uint32(r) {
		goto S
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	dL = o + 108
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	be = *(*int32)(unsafe.Add(a, uint32(o)+112))
	gj = *(*int32)(unsafe.Add(a, uint32(o)+116))
	if uint32(gj) < uint32(r+be) {
		goto T
	}
	bf = be
U:
	if r != 0 {
		goto V
	}
	dQ = bf
W:
	*(*int32)(unsafe.Add(a, uint32(o)+112)) = dQ + r
	dR = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if uint32(dR) <= uint32(l1) {
		as = dR
		goto e
	}
	gq = *(*int32)(unsafe.Add(a, uint32(o)+64))
	dS = gq + l1*20
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(dS))) = be
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	g = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	gu = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(int32(2147483647))))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(p)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(p+32))))
	dT = int32(uint32(gw)>>4) & 3
	if dT != 0 {
		goto Y
	}
	dU = p
Z:
	L = *(*int32)(unsafe.Add(a, uint32(dU)))
	bj = L & -4
	if bj == 0 {
		goto aa
	}
	dW = int32(uint32(bj-1) >> 2)
	if dW == 0 {
		goto ab
	}
	dY = 1
	dZ = dW + dY
	d0 = 0
	bk = d0
	d1 = d0
	d2 = dZ & 2147483646
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = bk + p
	gx = *(*int32)(unsafe.Add(a, uint32(d3+4)))
	gy = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = 5
	d5 = -1640531527
	bl = (gx ^ base.I32_rotl((gy^base.I32_rotl(d1, d4))*d5, d4)) * d5
	d6 = bk + 8
	d7 = d2 - 2
	if d7 != 0 {
		bk = d6
		d1 = bl
		d2 = d7
		goto ac
	}
	if dZ&dY == 0 {
		ea = bl
		goto ad
	}
	d8 = d6
	d9 = bl
ae:
	gA = *(*int32)(unsafe.Add(a, uint32(d8+p)))
	ea = (gA ^ base.I32_rotl(d9, int32(5))) * -1640531527
ad:
	aj = ea
	y = (bj-1)&-4 + 4
af:
	if uint32(L) <= uint32(y) {
		bo = aj
		goto n
	}
	eb = 1
	ec = y + eb
	if (L-y)&eb != 0 {
		goto ag
	}
	bm = y
	bn = aj
ah:
	if ec == L {
		bo = bn
		goto n
	}
	ak = bm + p
	ed = bn
	ee = L - bm
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ak+1))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	ef = 5
	eg = -1640531527
	eh = (gC ^ base.I32_rotl((gD^base.I32_rotl(ed, ef))*eg, ef)) * eg
	ei = 2
	ej = ee - ei
	if ej != 0 {
		ak = ak + ei
		ed = eh
		ee = ej
		goto ai
	}
	bo = eh
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bo
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ek = gE + 288
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gF = m.G0
	N = gF - 16
	m.G0 = N
	bq = *(*int32)(unsafe.Add(a, uint32(ek)))
	switch bq & 3 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	i = bq & -4
	et = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	eu = 32 - et
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ev = -2
	ew = l1 * -1640531527
	if uint32(ew) <= 1 {
		goto al
	}
	v = ew & ev
am:
	bs = int32(uint32(v) >> (uint(et) % 32))
	ex = 2
	bt = br + bs<<(uint(ex)%32)
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(bu) < uint32(ex) {
		goto an
	}
	ez = -1
	eA = bt
	bv = 1
	eB = bs
	eC = bu
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC | bw
	eD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = (bv + eB) & int32(int64(ez<<(uint(eu)%32))^int64(ez))
	by = eD + bx<<2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(bw) < uint32(bz) {
		eA = by
		bv = bv + bw
		eB = bx
		eC = bz
		goto ao
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	eE = by
	eF = bz
	bA = eD + int32(1)<<(uint(32-gY)%32)<<2 + bx<<3
ap:
	if eF == 1 {
		goto aq
	}
	eH = v
ar:
	*(*int32)(unsafe.Add(a, uint32(eE))) = eH
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(bA))) = l1
	if g != 0 {
		goto as
	}
at:
	g1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g1 + eI
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	eK = 32 - eJ
	if P != 0 {
		goto au
	}
	eL = 0
av:
	eM = 2
	bB = P + eL<<(uint(eM)%32)
	bC = int32(uint32(v) >> (uint(eJ) % 32))
	bD = bB + bC<<3
	eN = *(*int32)(unsafe.Add(a, uint32(P+bC<<(uint(eM)%32))))
	if eN == 0 {
		Q = bD
		goto g
	}
	if v == eN&-2 {
		goto aw
	}
ax:
	eO = -1
	eP = int32(int64(eO<<(uint(eK)%32)) ^ int64(eO))
	bE = eP & (bC + 1)
	eQ = bB + bE<<3
	eR = *(*int32)(unsafe.Add(a, uint32(P+bE<<2)))
	if eR == 0 {
		Q = eQ
		goto g
	}
	eS = eR
	eT = bE
	bF = 2
	bG = eQ
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == eS&-2 {
		goto az
	}
aA:
	bH = (eT + bF) & eP
	eU = bB + bH<<3
	eV = *(*int32)(unsafe.Add(a, uint32(P+bH<<2)))
	if eV != 0 {
		eS = eV
		eT = bH
		bF = bF + 1
		bG = eU
		goto ay
	}
	Q = eU
g:
	m.StepsLeft = b - 1
	g4 = Fn6910(m, bp, Q+4)
	a = m.M
	b = m.StepsLeft
	A = g4
a:
	m.G0 = N + 16
	if A == 0 {
		ap = B
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+68))
	if uint32(eX) <= uint32(l1) {
		as = eX
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(eW)+64))
	eY = g5 + l1*20
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(eY)+18)))
	eZ = 4
	g7 = g6 | eZ
	*(*uint16)(unsafe.Add(a, uint32(eY)+18)) = uint16(g7)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bI&eZ != 0 {
		goto aB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+100))
	if uint32(e3) <= uint32(l1) {
		goto P
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e2)+96))
	ao = ha + l1*36
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI
	hu = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(ao)+20)) = hw
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(j)+33)))
	hc = hb | 256
	*(*uint16)(unsafe.Add(a, uint32(j)+33)) = uint16(hc)
	m.StepsLeft = b
	return 1
D:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609234
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = d + 96
	goto R
q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8409645
	m.StepsLeft = b - 1
	Fn2962(m, l0, 0, 133, d+48)
	a = m.M
	b = m.StepsLeft
	K = B
	goto j
s:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bM != 4 {
		goto aC
	}
	bN = C
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = bN
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = e9
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if bO == 4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = 4
	goto d
aC:
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bN = e7
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 4
	goto d
t:
	bP = 3
	m.StepsLeft = b - 1
	fc = Fn11042(m, l0+220, C, 2, bP, bP, 268435455, 4, 1)
	a = m.M
	b = m.StepsLeft
	if fc == 0 {
		K = B
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	bQ = fd
	goto u
v:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	base.MemoryCopy(m, fe+bQ<<2, fa, bR)
	goto w
x:
	bV = 0 - (int32(uint32(av)>>2)+1)&3
	aw = au
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = fg + fh
	fi = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bW = int32(uint32(fi)>>8) + k
	*(*uint16)(unsafe.Add(a, uint32(ax)+13)) = uint16(bW)
	fj = int32(uint32(bW) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ax+15))) = uint8(fj)
	bX = aw + 4
	bY = bV + 1
	if bY != 0 {
		bV = bY
		aw = bX
		goto aF
	}
	bZ = bX
	goto y
A:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	S = 0
	T = fA
	goto i
B:
	b9 = -1
	goto C
E:
	cb = ca
	goto F
G:
	cd = cc
	goto H
I:
	cf = ce
	goto J
K:
	ci = ch
	goto L
M:
	ck = cj
	goto N
k:
	K = bd
	goto j
b:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8595613
	base.Wasm_trap_unreachable()
	for {
	}
O:
	q = *(*int32)(unsafe.Add(a, uint32(cm)))
	if q < 0 {
		goto aH
	}
	l = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 268435455 < uint32(l) {
		goto o
	}
	F = 0
	U = x + 33
	aG = (x + q + 1) & 3
	aH = 4 - aG
	if aG != 0 {
		goto aI
	}
	cr = F
aJ:
	G = cr + q
	H = U + G
	fN = base.B2i32(uint32(H) < uint32(U))
	if uint32(H) < uint32(U) {
		goto aK
	}
	V = H
aL:
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	aI = 0
	n = *(*int32)(unsafe.Add(a, uint32(cn)))
	cs = base.B2i32(h != aI) + base.B2i32(n != aI) + base.B2i32(l != aI)
	ct = cs << 2
	aJ = V + ct
	fO = base.B2i32(uint32(aJ) < uint32(V))
	if uint32(aJ) < uint32(V) {
		goto aM
	}
	W = aJ
aN:
	cu = 1073741824
	if uint32(cu) <= uint32(n) {
		goto aO
	}
	cv = n
aP:
	aK = W + cv<<2
	fP = base.B2i32(uint32(aK) < uint32(W))
	if uint32(aK) < uint32(W) {
		goto aQ
	}
	X = aK
aR:
	cw = 268435456
	if uint32(cw) <= uint32(h) {
		goto aS
	}
	cx = h
aT:
	aL = X + cx<<4
	fQ = base.B2i32(uint32(aL) < uint32(X))
	if uint32(aL) < uint32(X) {
		goto aU
	}
	aM = aL
aV:
	cy = 268435456
	if uint32(cy) <= uint32(l) {
		goto aW
	}
	cz = l
aX:
	cA = aM + cz<<4
	if base.B2i32(uint32(cA) < uint32(aM))|base.B2i32(268435455 < uint32(h))|(fQ|base.B2i32(1073741823 < uint32(n)))|(fN|fP) != 0 {
		goto o
	}
	if fO == 0 {
		goto aY
	}
o:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(cg)+74)) = uint8(fR)
	bd = 0
	goto k
aY:
	m.StepsLeft = b - 1
	c = Fn1061(m, cA)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto aZ
	}
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bK
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(aN)
	if G == aN {
		goto p
	}
	cB = 7
	cC = G & cB
	cD = c + U
	if uint32(cB) <= uint32(G-1) {
		goto a0
	}
	cI = cD
a1:
	aP = cI
	cJ = cC
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = 128
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(fU)
	cK = 1
	cL = cJ - cK
	if cL != 0 {
		aP = aP + cK
		cJ = cL
		goto a2
	}
p:
	aQ = H + ct
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if n != 0 {
		goto a3
	}
	Y = aQ
	I = aN
a4:
	aR = c + 32
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cN = fV&-4 | I
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cN)
	if h != 0 {
		goto a5
	}
	cX = Y
	J = I
	cY = cN
a6:
	cZ = cY&-13 | J<<2
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cZ)
	if l != 0 {
		goto a7
	}
	c0 = cZ
	c1 = J
a8:
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(fM)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fH
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_wrap_i64(e4)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fJ
	f0 = c0&207 | c1<<4
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(f0)
	if b6 != cl {
		goto a9
	}
ba:
	aS = c + 33
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		goto bb
	}
	aX = c2
bc:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if uint32(f4-(aX+int32(uint32(f5)>>2)&12)-33) < uint32(q) {
		goto aG
	}
	if q != 0 {
		goto bd
	}
be:
	a3 = 0
	if base.B2i32(aG == a3)|base.B2i32(aH == a3) == a3 {
		goto bf
	}
bg:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = c8 + c
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	ac = c9 & 3
	if n != 0 {
		goto bh
	}
	di = ac
	a8 = c9
	ad = ab
	dj = 0 - ac
bi:
	ae = int32(uint32(a8)>>2) & 3
	if h != 0 {
		goto bj
	}
	dw = a8
	bb = ad
	dx = ae
	dy = 0 - ae
bk:
	if l != 0 {
		goto bl
	}
bm:
	bd = c
	goto k
aI:
	cr = aH
	goto aJ
aK:
	V = F
	goto aL
aM:
	W = F
	goto aN
aO:
	cv = cu
	goto aP
aQ:
	X = F
	goto aR
aS:
	cx = cw
	goto aT
aU:
	aM = F
	goto aV
aW:
	cz = cy
	goto aX
aZ:
	fS = *(*int32)(unsafe.Add(a, uint32(cg)))
	fT = 1
	*(*uint8)(unsafe.Add(a, uint32(fS)+73)) = uint8(fT)
	bd = 0
	goto k
a0:
	aO = cD
	cE = G & -8
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aO))) = -9187201950435737472
	cF = 8
	cG = aO + cF
	cH = cE - cF
	if cH != 0 {
		aO = cG
		cE = cH
		goto bn
	}
	if cC == 0 {
		goto p
	}
	cI = cG
	goto a1
a3:
	cM = (n+cs)<<2 + H
	*(*int32)(unsafe.Add(a, uint32(c+aQ-4))) = cM
	Y = cM
	I = 1
	goto a4
a5:
	cO = h & 7
	cP = c + Y
	if 8 <= uint32(h) {
		goto bo
	}
	cT = cP
bp:
	Z = cT
	cU = cO
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = e5
	*(*int64)(unsafe.Add(a, uint32(Z))) = e5
	cV = cU - 1
	if cV != 0 {
		Z = Z + 16
		cU = cV
		goto bq
	}
br:
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	cW = Y + h<<4
	*(*int32)(unsafe.Add(a, uint32(fW+c+(I^-1)<<2))) = cW
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	cX = cW
	J = I + 1
	cY = fX
	goto a6
bo:
	e = cP
	cQ = h & 268435448
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(e))) = f
	*(*int64)(unsafe.Add(a, uint32(e+16))) = f
	*(*int64)(unsafe.Add(a, uint32(e+24))) = f
	*(*int64)(unsafe.Add(a, uint32(e+32))) = f
	*(*int64)(unsafe.Add(a, uint32(e+40))) = f
	*(*int64)(unsafe.Add(a, uint32(e+48))) = f
	*(*int64)(unsafe.Add(a, uint32(e+56))) = f
	*(*int64)(unsafe.Add(a, uint32(e - -64))) = f
	*(*int64)(unsafe.Add(a, uint32(e+72))) = f
	*(*int64)(unsafe.Add(a, uint32(e+80))) = f
	*(*int64)(unsafe.Add(a, uint32(e+88))) = f
	*(*int64)(unsafe.Add(a, uint32(e+96))) = f
	*(*int64)(unsafe.Add(a, uint32(e+104))) = f
	*(*int64)(unsafe.Add(a, uint32(e+120))) = f
	*(*int64)(unsafe.Add(a, uint32(e+112))) = f
	cR = e + 128
	cS = cQ - 8
	if cS != 0 {
		e = cR
		cQ = cS
		goto bs
	}
	if cO == 0 {
		goto br
	}
	cT = cR
	goto bp
a7:
	fY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fY+c+(J^-1)<<2))) = cX + l<<4
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	c0 = fZ
	c1 = J + 1
	goto a8
a9:
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(S)
	goto ba
bb:
	f1 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	aT = c2
	aU = aS
	aV = f1
	aW = x
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 0
	if base.B2i32(aW == c3)|base.B2i32(aT == c3) != 0 {
		goto b
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(f2)
	aa = 1
	c4 = aW - aa
	if c4 != 0 {
		aT = aT - aa
		aU = aU + aa
		aV = aV + aa
		aW = c4
		goto bt
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = f3
	goto bc
bd:
	c5 = aX + aS
	if c5 != 0 {
		goto bu
	}
	aY = 1
bv:
	if aY != 0 {
		goto bw
	}
	c6 = 1
bx:
	f6 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aZ = q
	a0 = f6
	a1 = c6
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 0 {
		goto b
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(f7)
	a2 = 1
	c7 = aZ - a2
	if c7 != 0 {
		aZ = c7
		a0 = a0 + a2
		a1 = a1 + a2
		goto by
	}
	goto be
bu:
	aY = c5
	goto bv
bw:
	c6 = aY
	goto bx
bf:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryFill(m, f8+aS+q, int32(128), aH)
	goto bg
bh:
	if ac != 0 {
		goto bz
	}
	da = c
bA:
	f9 = *(*int32)(unsafe.Add(a, uint32(da)))
	if ab != 0 {
		goto bB
	}
	db = 4
bC:
	ga = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	a4 = (f9 - c8) >> 2
	a5 = ga
	a6 = db
	a7 = n
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = 0
	if base.B2i32(a7 == dc)|base.B2i32(a4 == dc) != 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = gb
	dd = 1
	de = 4
	df = a7 - dd
	if df != 0 {
		a4 = a4 - dd
		a5 = a5 + de
		a6 = a6 + de
		a7 = df
		goto bD
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	dh = dg & 3
	di = dh
	a8 = dg
	ad = gc + c
	dj = 0 - dh
	goto bi
bz:
	da = ab - ac<<2
	goto bA
bB:
	db = ab
	goto bC
bj:
	if ae != 0 {
		goto bE
	}
	dk = c
bF:
	gd = *(*int32)(unsafe.Add(a, uint32(dk)))
	if di != 0 {
		goto bG
	}
	dl = c
bH:
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = 4
	do = dm + c
	if do != 0 {
		goto bI
	}
	dp = dn
bJ:
	ge = *(*int32)(unsafe.Add(a, uint32(co)+4))
	af = dp
	ag = ge
	a9 = (gd - dm) >> (uint(dn) % 32)
	ba = h
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = 0
	if base.B2i32(ba == dq)|base.B2i32(a9 == dq) != 0 {
		goto b
	}
	hq = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(af))) = hr
	dr = 1
	ds = 16
	dt = ba - dr
	if dt != 0 {
		af = af + ds
		ag = ag + ds
		a9 = a9 - dr
		ba = dt
		goto bK
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	dv = int32(uint32(du)>>2) & 3
	dw = du
	bb = gf + c
	dx = dv
	dy = 0 - dv
	goto bk
bE:
	dk = ad - ae<<2
	goto bF
bG:
	dl = ad + dj<<2
	goto bH
bI:
	dp = do
	goto bJ
bl:
	dz = int32(uint32(dw)>>4) & 3
	if dz != 0 {
		goto bL
	}
	dA = c
bM:
	gg = *(*int32)(unsafe.Add(a, uint32(dA)))
	if dx != 0 {
		goto bN
	}
	dB = c
bO:
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = 4
	dE = dC + c
	if dE != 0 {
		goto bP
	}
	dF = dD
bQ:
	gh = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ah = dF
	ai = gh
	bc = (gg - dC) >> (uint(dD) % 32)
	dG = l
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == 0 {
		goto b
	}
	hs = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = ht
	dH = 1
	dI = 16
	dJ = dG - dH
	if dJ != 0 {
		ah = ah + dI
		ai = ai + dI
		bc = bc - dH
		dG = dJ
		goto bR
	}
	goto bm
bL:
	dA = bb - dz<<2
	goto bM
bN:
	dB = bb + dy<<2
	goto bO
bP:
	dF = dE
	goto bQ
l:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	ap = B
	goto f
S:
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(dK)+74)) = uint8(gi)
	goto l
bS:
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(dK)+73)) = uint8(gz)
	goto l
T:
	m.StepsLeft = b - 1
	gk = Fn11128(m, dL, r, 16)
	a = m.M
	b = m.StepsLeft
	if gk == 0 {
		goto bS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(o)+112))
	bf = gl
	goto U
V:
	if dM != 0 {
		goto bT
	}
	bg = 4
bU:
	dN = 2
	gm = *(*int32)(unsafe.Add(a, uint32(dL)))
	bh = gm + bf<<(uint(dN)%32)
	bi = bg
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = gn
	dO = 4
	dP = bi + dO
	if uint32(dP) < uint32(bg+r<<(uint(dN)%32)) {
		bh = bh + dO
		bi = dP
		goto bV
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o)+112))
	dQ = gp
	goto W
bT:
	bg = dM
	goto bU
X:
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(gs)+73)) = uint8(gt)
	goto l
Y:
	dU = gv + p - dT<<2
	goto Z
aa:
	dV = 0
	aj = dV
	y = dV
	goto af
ab:
	dX = 0
	d8 = dX
	d9 = dX
	goto ae
ag:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(y+p))))
	bm = ec
	bn = (gB ^ base.I32_rotl(aj, int32(5))) * -1640531527
	goto ah
bW:
	as = es
	goto e
ak:
	al = bq & -4
	en = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(en) <= uint32(l1) {
		as = en
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(al)))
	am = gL + l1<<2
	if g == 0 {
		goto bX
	}
	gQ = 0
	gR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(int32(1))))
	u = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	if u == gQ {
		goto h
	}
	eq = 1
	gS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(eq)))
	if gS&2147483647 != eq {
		goto h
	}
	gT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gT == 0 {
		z = u
		goto c
	}
	gU = 0
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if gV < gU {
		z = u
		goto c
	}
	an = u
bY:
	er = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if er == 0 {
		z = an
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	z = an
c:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
h:
	es = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(es) <= uint32(l1) {
		goto bW
	}
	gW = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	gX = Fn6910(m, bp, gW+l1<<2)
	a = m.M
	b = m.StepsLeft
	A = gX
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = g
	if g != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	O = Fn6910(m, bp, N+12)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O != 0 {
		goto b1
	}
	if s == 0 {
		A = O
		goto a
	}
	el = 1
	gH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(el)))
	if gH&2147483647 != el {
		A = O
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gI == 0 {
		goto m
	}
	gJ = 0
	gK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if gK < gJ {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if em == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
m:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	A = O
	goto a
bZ:
	gG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(int32(1))))
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(ek))) = s
	A = O
	goto a
bX:
	t = *(*int32)(unsafe.Add(a, uint32(am)))
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = eo
	if t == eo {
		goto h
	}
	ep = 1
	gM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(ep)))
	if gM&2147483647 != ep {
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gN == 0 {
		z = t
		goto c
	}
	gO = 0
	gP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if gO <= gP {
		an = t
		goto bY
	}
	z = t
	goto c
al:
	v = ev
	goto am
an:
	if br != 0 {
		goto b2
	}
	ey = 0
b3:
	eE = bt
	eF = bu
	bA = br + ey<<2 + bs<<3
	goto ap
b2:
	ey = int32(1) << (uint(eu) % 32)
	goto b3
aq:
	gZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gZ - eG
	eH = v | eG
	goto ar
as:
	g0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(int32(1))))
	goto at
au:
	eL = eI << (uint(eK) % 32)
	goto av
aw:
	g2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if g2 == l1 {
		Q = bD
		goto g
	}
	goto ax
az:
	g3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if g3 == l1 {
		Q = bG
		goto g
	}
	goto aA
aB:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+89)))
	if g8&2 == 0 {
		ap = 1
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+100))
	if uint32(e1) <= uint32(bJ) {
		goto Q
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e0)+96))
	*(*int32)(unsafe.Add(a, uint32(g9+bJ*36))) = bI
	m.StepsLeft = b
	return 1
}
func Fn3232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, eJ, s, eK, eL, c, P, i, eM, bN, aO, p, aP, aQ, bO, bP int32
	var aR, bQ, an, bR, bS, aS, eN, aT, eO, ao, bT, eP, bU, eQ, eR, bV int32
	var bW, aU, bX, bY, bZ, aV, eS, b0, eT, b1, b2, b3, J, eU, ap, b4 int32
	var aW, u, b5, eV, eW, aX, eX, eY, eZ, e0, e1, e2, e3, e4, Q, e5 int32
	var b6, e6, e7, e8, b7, b8, e9, aY, fa, A, aq, ar, R, fb, fc, S int32
	var b9, ca, cb, T, cc, cd, ce, cf, cg, fd, aZ, ch, fe, ci, ff, fg int32
	var fh, a0, fi, v, cj, fj, ck, a1, cl, fk, cm, a2, cn, o, a3, a4 int32
	var fl, U, V, co, fm, fn, fo, cp, W, fp, fq, cq, fr, as, fs, cr int32
	var cs, ft, ct, fu, fv, fw, fx, fy, fz, cu, a5, fA, cv, fB, cw, B int32
	var fC, fD, fE, fF, at, fG, fH, fI, fJ, cx, cy, cz, fK, d, a6, cA int32
	var cB, fL, cC, fM, fN, fO, fP, fQ, fR, cD, a7, fS, cE, fT, cF, C int32
	var fU, fV, fW, fX, au, fY, fZ, f0, f1, cG, cH, cI, f2, e, a8, cJ int32
	var cK, f3, cL, f4, f5, f6, f7, f8, f9, cM, a9, ga, cN, gb, cO, D int32
	var gc, gd, ge, gf, av, gg, gh, gi, gj, cP, cQ, cR, cS, gk, ba, gl int32
	var K, gm, gn, bb, gp, gq, gr, f, bc, cT, cU, gs, cV, gt, gu, gv int32
	var gw, gx, gy, cW, bd, gz, cX, gA, cY, E, gB, gC, gD, gE, aw, gF int32
	var gG, gH, gI, cZ, c0, c1, gJ, g, X, j, gK, c2, be, q, bf, bg int32
	var c3, c4, bh, c5, ax, c6, c7, bi, gL, bj, gM, ay, c8, gN, c9, gO int32
	var gP, da, db, bk, dc, dd, de, bl, gQ, df, gR, dg, dh, di, L, gS int32
	var az, dj, dk, bm, w, dl, gT, gU, bn, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, Y, g3, dm, g4, g5, g6, dn, do, g7, bo, g8, F, aA, aB, Z int32
	var g9, ha, aa, dp, dq, dr, ab, ds, dt, du, dv, dw, hb, bp, dx, hc int32
	var dy, hd, he, hf, bq, hg, x, dz, hh, dA, br, dB, hi, dC, bs, dD int32
	var l, aC, bt, hj, dE, ac, ad, dF, hk, hl, hm, dG, ae, hn, ho, dH int32
	var hp, aD, hq, dI, dJ, hr, dK, hs, ht, hu, hv, hw, hx, dL, bu, hy int32
	var dM, hz, dN, G, hA, hB, hC, hD, aE, hE, hF, hG, hH, dO, dP, dQ int32
	var N, hI, dR, hJ, hK, h, af, k, hL, dS, bv, r, bw, bx, dT, dU int32
	var by, dV, aF, dW, dX, bz, hM, bA, hN, aG, dY, hO, dZ, hP, hQ, d0 int32
	var d1, bB, d2, d3, d4, bC, hR, d5, hS, d6, d7, d8, O, hT, aH, d9 int32
	var bD, ea, y, eb, hU, hV, bE, hW, hX, hY, hZ, h0, h1, h2, h3, ag int32
	var h4, ec, h5, h6, h7, ed, ee, h8, bF, h9, H, aI, aJ, ah, ia, ib int32
	var ai, ef, eg, eh, aj, ei, ej, ek, el, em, ic, bG, en, id, eo, ie int32
	var ig, ih, bH, ii, z, ep, ij, eq, bI, er, ik, es, bJ, et, n, aK int32
	var bK, il, eu, ak, al, ev, im, in, io, ew, am, ip, iq, ex, ir, aL int32
	var is, ey, ez, it, eA, iu, iv, iw, ix, iy, iz, eB, bL, iA, eC, iB int32
	var eD, I, iC, iD, iE, iF, aM, iG, iH, iI, iJ, eE, eF, eG, t int32
	var eH, iK, bM, iL, iM, eI, iN int64
	_, _, _, _, _, _, _, _, _, _, _, _ = fe, ff, fg, fh, hc, hd, he, hf, id, ie, ig, ih
	aN = 0
	eJ = m.G0
	s = eJ - 16
	m.G0 = s
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	switch eK {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2, 3, 4, 5, 6, 7:
		goto af
	case 8:
		goto ag
	case 9:
		goto ah
	case 10, 11:
		goto ai
	case 12, 13:
		goto aj
	case 14:
		goto ak
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = s + 16
	m.StepsLeft = b
	return t
ad:
	hK = m.G0
	h = hK - 96
	m.G0 = h
	af = m.G0
	k = af + -64
	m.G0 = k
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = af + -56
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25487844
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l1 | 1
	dS = af + -32
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hL
	bv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 9 <= uint32(bv) {
		goto al
	}
	aH = bv
am:
	d9 = l4 + 16
	if aH != 0 {
		goto an
	}
	bF = aN
ao:
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	H = h9 + 996
	aI = bF << 2
	aJ = aI + 24
	ah = 0
	if 1044481 <= uint32(aJ) {
		goto ap
	}
	if uint32(aJ) <= 4080 {
		goto aq
	}
	ai = (aI + 4119) & 2093056
	ef = 28 - base.I32_clz(ai-1)
	m.StepsLeft = b - 1
	eg = Fn3409(m, H, ai, ef, 16, ah)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		goto ar
	}
	aj = eg
as:
	ei = aj & -1048576
	ej = ei | int32(uint32(aj)>>15)&28
	ek = 1
	el = 12
	em = int32(uint32(aj) >> (uint(el) % 32))
	ic = *(*int32)(unsafe.Add(a, uint32(ej)+52))
	*(*int32)(unsafe.Add(a, uint32(ej)+52)) = int32(int64(ek<<(uint(em)%32)) | int64(ic))
	bG = em&255 + int32(uint32(ai)>>(uint(el)%32)) - ek
	en = int32(uint32(bG) >> 5)
	if uint32(bG) < 256 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn10874(m, en, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	N = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto au
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l3)))
	dR = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N))), uint32(dR))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = hI
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dR
	hJ = 9
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(hJ)
	t = N
	goto a
ak:
	gJ = m.G0
	g = gJ - 96
	m.G0 = g
	X = m.G0
	j = X + -64
	m.G0 = j
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = X + -56
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25487844
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l1 | 1
	c2 = X + -32
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gK
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 9 <= uint32(be) {
		goto av
	}
	az = be
aw:
	dj = l4 + 24
	if az != 0 {
		goto ax
	}
	bo = aN
ay:
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	F = g8 + 996
	aA = bo << 2
	aB = aA + 32
	Z = 0
	if 1044481 <= uint32(aB) {
		goto az
	}
	if uint32(aB) <= 4080 {
		goto aA
	}
	aa = (aA + 4127) & 2093056
	dp = 28 - base.I32_clz(aa-1)
	m.StepsLeft = b - 1
	dq = Fn3409(m, F, aa, dp, 16, Z)
	a = m.M
	b = m.StepsLeft
	if dq == 0 {
		goto aB
	}
	ab = dq
aC:
	ds = ab & -1048576
	dt = ds | int32(uint32(ab)>>15)&28
	du = 1
	dv = 12
	dw = int32(uint32(ab) >> (uint(dv) % 32))
	hb = *(*int32)(unsafe.Add(a, uint32(dt)+52))
	*(*int32)(unsafe.Add(a, uint32(dt)+52)) = int32(int64(du<<(uint(dw)%32)) | int64(hb))
	bp = dw&255 + int32(uint32(aa)>>(uint(dv)%32)) - du
	dx = int32(uint32(bp) >> 5)
	if uint32(bp) < 256 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn10874(m, dx, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gr = m.G0
	f = gr - 96
	m.G0 = f
	m.StepsLeft = b - 1
	bc = Fn5676(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = f + 28
	cU = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cU
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25487944
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cT
	if bc == 0 {
		goto aE
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 12
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cV
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gs
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if gt&2 == cV {
		goto v
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gu != 0 {
		goto aF
	}
	bd = 0
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	cX = Fn5881(m, l1, 25511464, gz, bd, 2, 256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cX
	if cX == bd {
		aw = bd
		goto j
	}
v:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	cY = 0
	m.StepsLeft = b - 1
	E = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if E == cY {
		aw = cY
		goto j
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l3)))
	gC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gD = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(gD))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = gB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = gC
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(gA)
	gE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(gE))
	aw = E
j:
	gF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gI = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cZ = aw
	c0 = gI
	c1 = gH
aG:
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0
	m.G0 = f + 96
	t = cZ
	goto a
aj:
	m.StepsLeft = b - 1
	cS = Fn5675(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(s))) = 25487784
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = gk
	ba = 0
	if cS == ba {
		bb = ba
		goto w
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	m.StepsLeft = b - 1
	K = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		bb = ba
		goto w
	}
	gm = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K))), uint32(gm))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(gl)
	gn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K))), uint32(gn))
	bb = K
w:
	gp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gq
	t = bb
	goto a
ae:
	f2 = m.G0
	e = f2 - 96
	m.G0 = e
	m.StepsLeft = b - 1
	a8 = Fn5676(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e + 28
	cK = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cK
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25487964
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cJ
	if a8 == 0 {
		goto aH
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + 12
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f3
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if f4&2 == cL {
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f5 != 0 {
		goto aI
	}
	a9 = 0
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	cN = Fn5881(m, l1, 25511464, ga, a9, 2, 256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cN
	if cN == a9 {
		av = a9
		goto k
	}
x:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	cO = 0
	m.StepsLeft = b - 1
	D = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if D == cO {
		av = cO
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l3)))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ge = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D))), uint32(ge))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gd
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(gb)
	gf = *(*int32)(unsafe.Add(a, uint32(e)+36))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D))), uint32(gf))
	av = D
k:
	gg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cP = av
	cQ = gj
	cR = gi
aJ:
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ
	m.G0 = e + 96
	t = cP
	goto a
ag:
	fK = m.G0
	d = fK - 96
	m.G0 = d
	m.StepsLeft = b - 1
	a6 = Fn5675(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 28
	cB = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cB
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25487924
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cA
	if a6 == 0 {
		goto aK
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d + 12
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fL
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if fM&2 == cC {
		goto y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fN != 0 {
		goto aL
	}
	a7 = 0
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	cE = Fn5881(m, l1, 25511608, fS, a7, 4, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cE
	if cE == a7 {
		au = a7
		goto l
	}
y:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	cF = 0
	m.StepsLeft = b - 1
	C = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if C == cF {
		au = cF
		goto l
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	fV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fW = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(fW))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fV
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(fT)
	fX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(fX))
	au = C
l:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cG = au
	cH = f1
	cI = f0
aM:
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH
	m.G0 = d + 96
	t = cG
	goto a
af:
	eL = m.G0
	c = eL - 96
	m.G0 = c
	P = m.G0
	i = P + -64
	m.G0 = i
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = P + -56
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25487844
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l1 | 1
	bN = P + -32
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = eM
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 9 <= uint32(aO) {
		goto aN
	}
	ap = aO
aO:
	if ap != 0 {
		goto aP
	}
	aY = aN
aQ:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	A = fa + 996
	aq = aY << 2
	ar = aq + 16
	R = 0
	if 1044481 <= uint32(ar) {
		goto aR
	}
	if uint32(ar) <= 4080 {
		goto aS
	}
	S = (aq + 4111) & 2093056
	b9 = 28 - base.I32_clz(S-1)
	m.StepsLeft = b - 1
	ca = Fn3409(m, A, S, b9, 16, R)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto aT
	}
	T = ca
aU:
	cc = T & -1048576
	cd = cc | int32(uint32(T)>>15)&28
	ce = 1
	cf = 12
	cg = int32(uint32(T) >> (uint(cf) % 32))
	fd = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	*(*int32)(unsafe.Add(a, uint32(cd)+52)) = int32(int64(ce<<(uint(cg)%32)) | int64(fd))
	aZ = cg&255 + int32(uint32(S)>>(uint(cf)%32)) - ce
	ch = int32(uint32(aZ) >> 5)
	if uint32(aZ) < 256 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn10874(m, ch, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 28
	cs = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25487904
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cr
	if W == 0 {
		goto aX
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c + 12
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ft
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if fu&2 == ct {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fv != 0 {
		goto aY
	}
	a5 = 0
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	cv = Fn5881(m, l1, 25511608, fA, a5, 4, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cv
	if cv == a5 {
		at = a5
		goto m
	}
z:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	cw = 0
	m.StepsLeft = b - 1
	B = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if B == cw {
		at = cw
		goto m
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l3)))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fE = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(fE))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fC
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fD
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(fB)
	fF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(fF))
	at = B
m:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cx = at
	cy = fJ
	cz = fI
aZ:
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy
	m.G0 = c + 96
	t = cx
	goto a
a0:
	fr = m.G0
	as = fr - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(as))) = U
	m.StepsLeft = b - 1
	fs = Fn10873(m, 8584077, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = fs
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25487864
	fp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	cq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bN != cq {
		goto a1
	}
a2:
	m.G0 = i - -64
	goto aW
A:
	W = 0
	goto n
aN:
	p = P + -48
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = aO + aP
	if base.B2i32(uint32(aQ) < uint32(aP))|base.B2i32(268435455 < uint32(aQ)) != 0 {
		goto B
	}
	bO = 2
	bP = (0 - base.I32_clz(aQ<<(uint(bO)%32)-1)) & 31
	if uint32(bP) < uint32(bO) {
		goto B
	}
	aR = int32(1) << (uint(bP) % 32)
	bQ = int32(uint32(aR) >> 2)
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if an != P+-32 {
		goto a3
	}
	bR = aR & -4
	m.StepsLeft = b - 1
	bS = Fn1061(m, bR)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		bV = aP
		bW = an
		aU = bS
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if aS&1 != 0 {
		goto a4
	}
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+73)) = uint8(eN)
	J = 0
b:
	if J == 0 {
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = eU
	goto aO
D:
	J = b3
	goto b
E:
	b3 = 1
	goto D
a3:
	bY = aR & -4
	m.StepsLeft = b - 1
	bZ = Fn1064(m, an, bY)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		b2 = bZ
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if aV&1 == 0 {
		goto a5
	}
	b0 = aV & -2
	eT = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	m.StepsLeft = b - 1
	b1 = Fn5610(m, eT, 2, bY, an, b0)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		b2 = b1
		goto F
	}
	J = 0
	goto b
C:
	bX = bV << 2
	if bX != 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aU
	goto E
a4:
	ao = 0
	bT = aS & -2
	eP = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	m.StepsLeft = b - 1
	bU = Fn5610(m, eP, ao, bR, ao, bT)
	a = m.M
	b = m.StepsLeft
	if bU == ao {
		b3 = ao
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bV = eQ
	bW = eR
	aU = bU
	goto C
B:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if aT&1 == 0 {
		eO = 1
		*(*uint8)(unsafe.Add(a, uint32(aT)+74)) = uint8(eO)
		J = 0
		goto b
	}
	m.StepsLeft = b - 1
	Fn6732(m, aT&-2)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto b
a6:
	base.MemoryCopy(m, aU, bW, bX)
	goto a7
F:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b2
	goto E
a5:
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+73)) = uint8(eS)
	J = 0
	goto b
aP:
	b4 = ap
	aW = l4 + 16
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(aW)))
	if u&1073741823 != 0 {
		goto a9
	}
	b6 = 0
ba:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(e6+e7<<2))) = b6
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e8 + b7
	b8 = b4 - b7
	if b8 != 0 {
		b4 = b8
		aW = aW + 4
		goto a8
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aY = e9
	goto aQ
a9:
	if u&805306368 == 268435456 {
		goto bb
	}
	aX = u & 805502976
	if aX != 537001984 {
		goto bc
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[6])))
	Q = e2 + u&65535<<2
e:
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b6 = e5
	goto ba
bb:
	b5 = u & 268435455
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(eV) <= uint32(b5) {
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = eW + b5<<2
	goto e
bd:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[6])))
	Q = e4 + u&255<<2 + 17408
	goto e
bc:
	if aX == 536936448 {
		eZ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[6])))
		Q = e0 + u&255<<2 + 16384
		goto e
	}
	if aX != 536870912 {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[2])))
	Q = eY + u&65535<<2
	goto e
o:
	if o != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto A
aR:
	m.StepsLeft = b - 1
	fb = Fn3407(m, A, ar, R, 0)
	a = m.M
	b = m.StepsLeft
	o = fb
	goto o
aS:
	m.StepsLeft = b - 1
	fc = Fn3408(m, A, ar, R, 0)
	a = m.M
	b = m.StepsLeft
	o = fc
	goto o
G:
	o = cn
	goto o
aT:
	m.StepsLeft = b - 1
	cb = Fn3410(m, A, S, b9, R)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		cn = R
		goto G
	}
	T = cb
	goto aU
H:
	cn = T
	goto G
aV:
	fe = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cc+ch<<2)+84)), base.Ui32(int32(1)<<(uint(aZ)%32))))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ff = 48
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)+48))))
	fh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ci)+48)), base.Ui32(S)))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(a0)+136))
	if fi != 0 {
		goto I
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+48))))
	fj = *(*int32)(unsafe.Add(a, uint32(v)+60))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if ck == -1 {
		goto bf
	}
	a1 = ck
bg:
	if uint32(a1) <= uint32(cj) {
		goto bh
	}
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+72))))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+84))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if cm == -1 {
		goto bi
	}
	a2 = cm
bj:
	if uint32(cl) < uint32(a2) {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3485(m, a0, v, 29, cl, a2)
	a = m.M
	b = m.StepsLeft
I:
	goto H
bf:
	a1 = fj
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn3485(m, a0, v, 5, cj, a1)
	a = m.M
	b = m.StepsLeft
	goto H
bi:
	a2 = fk
	goto bj
be:
	eH = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eH
	*(*int64)(unsafe.Add(a, uint32(o))) = eH
	a3 = 0
	if base.B2i32(aY == a3)|base.B2i32(aq == a3) == a3 {
		goto bk
	}
bl:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	iK = *(*int64)(unsafe.Add(a, uint32(l4)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = iK
	fl = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fl
	if a4 == 0 {
		W = o
		goto n
	}
	U = 0
	V = 16
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == U {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(co) <= uint32(U) {
		goto a0
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+V-16)))
	fo = *(*int32)(unsafe.Add(a, uint32(l4+V)))
	*(*int32)(unsafe.Add(a, uint32(o+V))) = fn | int32(uint32(fo)>>30)
	cp = U + 1
	if a4 != cp {
		U = cp
		V = V + 4
		goto bm
	}
	W = o
	goto n
bk:
	base.MemoryFill(m, o+16, int32(204), aq)
	goto bl
a1:
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
	goto a2
aX:
	cx = 0
	cy = cr
	cz = cs
	goto aZ
aY:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	fy = Fn5666(m, c+40, fw, W, fx)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cu = Fn5661(m, l1, fy, 25511608, fz, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cu
	if cu != 0 {
		goto z
	}
	at = 0
	goto m
aK:
	cG = 0
	cH = cA
	cI = cB
	goto aM
aL:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	fQ = Fn5666(m, d+40, fO, a6, fP)
	a = m.M
	b = m.StepsLeft
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cD = Fn5661(m, l1, fQ, 25511608, fR, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cD
	if cD != 0 {
		goto y
	}
	au = 0
	goto l
aH:
	cP = 0
	cQ = cJ
	cR = cK
	goto aJ
aI:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f8 = Fn5666(m, e+40, f6, a8, f7)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cM = Fn5661(m, l1, f8, 25511464, f9, 256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cM
	if cM != 0 {
		goto x
	}
	av = 0
	goto k
aE:
	cZ = 0
	c0 = cT
	c1 = cU
	goto aG
aF:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	gx = Fn5666(m, f+40, gv, bc, gw)
	a = m.M
	b = m.StepsLeft
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cW = Fn5661(m, l1, gx, 25511464, gy, 256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cW
	if cW != 0 {
		goto v
	}
	aw = 0
	goto j
bn:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = g + 28
	dJ = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dJ
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25487984
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dI
	if ae == 0 {
		goto bo
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 12
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dK
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = hr
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if hs&2 == dK {
		goto J
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ht != 0 {
		goto bp
	}
	bu = 0
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	dM = Fn5881(m, l1, 25511488, hy, bu, 6, 258)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dM
	if dM == bu {
		aE = bu
		goto p
	}
J:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	dN = 0
	m.StepsLeft = b - 1
	G = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if G == dN {
		aE = dN
		goto p
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l3)))
	hB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hC = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G))), uint32(hC))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = hA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = hB
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(hz)
	hD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G))), uint32(hD))
	aE = G
p:
	hE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	hH = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dO = aE
	dP = hH
	dQ = hG
bq:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP
	m.G0 = g + 96
	t = dO
	goto a
br:
	hp = m.G0
	aD = hp - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(aD))) = ac
	m.StepsLeft = b - 1
	hq = Fn10873(m, 8584077, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = hq
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25487864
	hn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	dH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if c2 != dH {
		goto bs
	}
bt:
	m.G0 = j - -64
	goto bn
K:
	ae = 0
	goto q
av:
	q = X + -48
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bg = be + bf
	if base.B2i32(uint32(bg) < uint32(bf))|base.B2i32(268435455 < uint32(bg)) != 0 {
		goto L
	}
	c3 = 2
	c4 = (0 - base.I32_clz(bg<<(uint(c3)%32)-1)) & 31
	if uint32(c4) < uint32(c3) {
		goto L
	}
	bh = int32(1) << (uint(c4) % 32)
	c5 = int32(uint32(bh) >> 2)
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ax != X+-32 {
		goto bu
	}
	c6 = bh & -4
	m.StepsLeft = b - 1
	c7 = Fn1061(m, c6)
	a = m.M
	b = m.StepsLeft
	if c7 != 0 {
		da = bf
		db = ax
		bk = c7
		goto M
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if bi&1 != 0 {
		goto bv
	}
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(bi)+73)) = uint8(gL)
	L = 0
c:
	if L == 0 {
		goto K
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l4)))
	az = gS
	goto aw
N:
	L = di
	goto c
O:
	di = 1
	goto N
bu:
	dd = bh & -4
	m.StepsLeft = b - 1
	de = Fn1064(m, ax, dd)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		dh = de
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if bl&1 == 0 {
		goto bw
	}
	df = bl & -2
	gR = *(*int32)(unsafe.Add(a, uint32(df)+112))
	m.StepsLeft = b - 1
	dg = Fn5610(m, gR, 2, dd, ax, df)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		dh = dg
		goto P
	}
	L = 0
	goto c
M:
	dc = da << 2
	if dc != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bk
	goto O
bv:
	ay = 0
	c8 = bi & -2
	gN = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	m.StepsLeft = b - 1
	c9 = Fn5610(m, gN, ay, c6, ay, c8)
	a = m.M
	b = m.StepsLeft
	if c9 == ay {
		di = ay
		goto N
	}
	gO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	da = gO
	db = gP
	bk = c9
	goto M
L:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if bj&1 == 0 {
		gM = 1
		*(*uint8)(unsafe.Add(a, uint32(bj)+74)) = uint8(gM)
		L = 0
		goto c
	}
	m.StepsLeft = b - 1
	Fn6732(m, bj&-2)
	a = m.M
	b = m.StepsLeft
	L = 0
	goto c
bx:
	base.MemoryCopy(m, bk, db, dc)
	goto by
P:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dh
	goto O
bw:
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+73)) = uint8(gQ)
	L = 0
	goto c
ax:
	dk = az
	bm = dj
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(bm)))
	if w&1073741823 != 0 {
		goto bA
	}
	dm = 0
bB:
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(g4+g5<<2))) = dm
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dn = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = g6 + dn
	do = dk - dn
	if do != 0 {
		dk = do
		bm = bm + 4
		goto bz
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	bo = g7
	goto ay
bA:
	if w&805306368 == 268435456 {
		goto bC
	}
	bn = w & 805502976
	if bn != 537001984 {
		goto bD
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[6])))
	Y = g0 + w&65535<<2
f:
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dm = g3
	goto bB
bC:
	dl = w & 268435455
	gT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(gT) <= uint32(dl) {
		goto i
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = gU + dl<<2
	goto f
bE:
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[6])))
	Y = g2 + w&255<<2 + 17408
	goto f
bD:
	if bn == 536936448 {
		gX = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[6])))
		Y = gY + w&255<<2 + 16384
		goto f
	}
	if bn != 536870912 {
		goto bE
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[2])))
	Y = gW + w&65535<<2
	goto f
r:
	if l != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto K
az:
	m.StepsLeft = b - 1
	g9 = Fn3407(m, F, aB, Z, 0)
	a = m.M
	b = m.StepsLeft
	l = g9
	goto r
aA:
	m.StepsLeft = b - 1
	ha = Fn3408(m, F, aB, Z, 0)
	a = m.M
	b = m.StepsLeft
	l = ha
	goto r
Q:
	l = dD
	goto r
aB:
	m.StepsLeft = b - 1
	dr = Fn3410(m, F, aa, dp, Z)
	a = m.M
	b = m.StepsLeft
	if dr == 0 {
		dD = Z
		goto Q
	}
	ab = dr
	goto aC
R:
	dD = ab
	goto Q
aD:
	hc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ds+dx<<2)+84)), base.Ui32(int32(1)<<(uint(bp)%32))))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hd = 48
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dy)+48))))
	hf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dy)+48)), base.Ui32(aa)))
	bq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bq)+136))
	if hg != 0 {
		goto S
	}
	x = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+48))))
	hh = *(*int32)(unsafe.Add(a, uint32(x)+60))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if dA == -1 {
		goto bG
	}
	br = dA
bH:
	if uint32(br) <= uint32(dz) {
		goto bI
	}
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+72))))
	hi = *(*int32)(unsafe.Add(a, uint32(x)+84))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if dC == -1 {
		goto bJ
	}
	bs = dC
bK:
	if uint32(dB) < uint32(bs) {
		goto S
	}
	m.StepsLeft = b - 1
	Fn3485(m, bq, x, 29, dB, bs)
	a = m.M
	b = m.StepsLeft
S:
	goto R
bG:
	br = hh
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3485(m, bq, x, 5, dz, br)
	a = m.M
	b = m.StepsLeft
	goto R
bJ:
	bs = hi
	goto bK
bF:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aC
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l))) = bM
	if base.B2i32(bo == aC)|base.B2i32(aA == aC) == aC {
		goto bL
	}
bM:
	bt = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	iL = *(*int64)(unsafe.Add(a, uint32(l4)+4))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l4)+12))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = iM
	hj = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = hj
	if bt == 0 {
		ae = l
		goto q
	}
	dE = 0
	ac = dE
	ad = dE
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == az {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(dF) <= uint32(ac) {
		goto br
	}
	hk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	hl = *(*int32)(unsafe.Add(a, uint32(hk+ad)))
	hm = *(*int32)(unsafe.Add(a, uint32(ad+dj)))
	*(*int32)(unsafe.Add(a, uint32(l+ad+32))) = hl | int32(uint32(hm)>>30)
	dG = ac + 1
	if bt != dG {
		ac = dG
		ad = ad + 4
		goto bN
	}
	ae = l
	goto q
bL:
	base.MemoryFill(m, l+32, int32(204), aA)
	goto bM
bs:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	goto bt
bo:
	dO = 0
	dP = dI
	dQ = dJ
	goto bq
bp:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	hw = Fn5666(m, g+40, hu, ae, hv)
	a = m.M
	b = m.StepsLeft
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	dL = Fn5661(m, l1, hw, 25511488, hx, 258)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dL
	if dL != 0 {
		goto J
	}
	aE = 0
	goto p
au:
	t = 0
	goto a
bO:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = h + 28
	ez = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ez
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25487884
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ey
	if am == 0 {
		goto bP
	}
	it = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h + 12
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = eA
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = it
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if iu&2 == eA {
		goto T
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iv != 0 {
		goto bQ
	}
	bL = 0
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	eC = Fn5881(m, l1, 25511584, iA, bL, 2, 256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = eC
	if eC == bL {
		aM = bL
		goto s
	}
T:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	eD = 0
	m.StepsLeft = b - 1
	I = Fn3396(m, l1, 40)
	a = m.M
	b = m.StepsLeft
	if I == eD {
		aM = eD
		goto s
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l3)))
	iD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	iE = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I))), uint32(iE))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = iC
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = iD
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(iB)
	iF = *(*int32)(unsafe.Add(a, uint32(h)+36))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I))), uint32(iF))
	aM = I
s:
	iG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	iJ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	eE = aM
	eF = iJ
	eG = iI
bR:
	*(*int32)(unsafe.Add(a, uint32(eG))) = eF
	m.G0 = h + 96
	t = eE
	goto a
bS:
	ir = m.G0
	aL = ir - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(aL))) = ak
	m.StepsLeft = b - 1
	is = Fn10873(m, 8584077, aL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = is
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25487864
	ip = *(*int32)(unsafe.Add(a, uint32(k)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	ex = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dS != ex {
		goto bT
	}
bU:
	m.G0 = k - -64
	goto bO
U:
	am = 0
	goto t
al:
	r = af + -48
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = bv + bw
	if base.B2i32(uint32(bx) < uint32(bw))|base.B2i32(268435455 < uint32(bx)) != 0 {
		goto V
	}
	dT = 2
	dU = (0 - base.I32_clz(bx<<(uint(dT)%32)-1)) & 31
	if uint32(dU) < uint32(dT) {
		goto V
	}
	by = int32(1) << (uint(dU) % 32)
	dV = int32(uint32(by) >> 2)
	aF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aF != af+-32 {
		goto bV
	}
	dW = by & -4
	m.StepsLeft = b - 1
	dX = Fn1061(m, dW)
	a = m.M
	b = m.StepsLeft
	if dX != 0 {
		d0 = bw
		d1 = aF
		bB = dX
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if bz&1 != 0 {
		goto bW
	}
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+73)) = uint8(hM)
	O = 0
d:
	if O == 0 {
		goto U
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l4)))
	aH = hT
	goto am
X:
	O = d8
	goto d
Y:
	d8 = 1
	goto X
bV:
	d3 = by & -4
	m.StepsLeft = b - 1
	d4 = Fn1064(m, aF, d3)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		d7 = d4
		goto Z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if bC&1 == 0 {
		goto bX
	}
	d5 = bC & -2
	hS = *(*int32)(unsafe.Add(a, uint32(d5)+112))
	m.StepsLeft = b - 1
	d6 = Fn5610(m, hS, 2, d3, aF, d5)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		d7 = d6
		goto Z
	}
	O = 0
	goto d
W:
	d2 = d0 << 2
	if d2 != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bB
	goto Y
bW:
	aG = 0
	dY = bz & -2
	hO = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	m.StepsLeft = b - 1
	dZ = Fn5610(m, hO, aG, dW, aG, dY)
	a = m.M
	b = m.StepsLeft
	if dZ == aG {
		d8 = aG
		goto X
	}
	hP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d0 = hP
	d1 = hQ
	bB = dZ
	goto W
V:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if bA&1 == 0 {
		hN = 1
		*(*uint8)(unsafe.Add(a, uint32(bA)+74)) = uint8(hN)
		O = 0
		goto d
	}
	m.StepsLeft = b - 1
	Fn6732(m, bA&-2)
	a = m.M
	b = m.StepsLeft
	O = 0
	goto d
bY:
	base.MemoryCopy(m, bB, d1, d2)
	goto bZ
Z:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d7
	goto Y
bX:
	hR = 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+73)) = uint8(hR)
	O = 0
	goto d
an:
	bD = d9
	ea = aH
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(bD)))
	if y&1073741823 != 0 {
		goto b1
	}
	ec = 0
b2:
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(h5+h6<<2))) = ec
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h7 + ed
	ee = ea - ed
	if ee != 0 {
		bD = bD + 4
		ea = ee
		goto b0
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	bF = h8
	goto ao
b1:
	if y&805306368 == 268435456 {
		goto b3
	}
	bE = y & 805502976
	if bE != 537001984 {
		goto b4
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[6])))
	ag = h1 + y&65535<<2
g:
	h4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ec = h4
	goto b2
b3:
	eb = y & 268435455
	hU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(hU) <= uint32(eb) {
		goto i
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = hV + eb<<2
	goto g
b5:
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[6])))
	ag = h3 + y&255<<2 + 17408
	goto g
b4:
	if bE == 536936448 {
		hY = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[6])))
		ag = hZ + y&255<<2 + 16384
		goto g
	}
	if bE != 536870912 {
		goto b5
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[2])))
	ag = hX + y&65535<<2
	goto g
u:
	if n != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto U
ap:
	m.StepsLeft = b - 1
	ia = Fn3407(m, H, aJ, ah, 0)
	a = m.M
	b = m.StepsLeft
	n = ia
	goto u
aq:
	m.StepsLeft = b - 1
	ib = Fn3408(m, H, aJ, ah, 0)
	a = m.M
	b = m.StepsLeft
	n = ib
	goto u
aa:
	n = et
	goto u
ar:
	m.StepsLeft = b - 1
	eh = Fn3410(m, H, ai, ef, ah)
	a = m.M
	b = m.StepsLeft
	if eh == 0 {
		et = ah
		goto aa
	}
	aj = eh
	goto as
ab:
	et = aj
	goto aa
at:
	id = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ei+en<<2)+84)), base.Ui32(int32(1)<<(uint(bG)%32))))
	eo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ie = 48
	ig = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eo)+48))))
	ih = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eo)+48)), base.Ui32(ai)))
	bH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(bH)+136))
	if ii != 0 {
		goto ac
	}
	z = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ep = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+48))))
	ij = *(*int32)(unsafe.Add(a, uint32(z)+60))
	eq = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if eq == -1 {
		goto b7
	}
	bI = eq
b8:
	if uint32(bI) <= uint32(ep) {
		goto b9
	}
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+72))))
	ik = *(*int32)(unsafe.Add(a, uint32(z)+84))
	es = *(*int32)(unsafe.Add(a, uint32(z)+92))
	if es == -1 {
		goto ca
	}
	bJ = es
cb:
	if uint32(er) < uint32(bJ) {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn3485(m, bH, z, 29, er, bJ)
	a = m.M
	b = m.StepsLeft
ac:
	goto ab
b7:
	bI = ij
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn3485(m, bH, z, 5, ep, bI)
	a = m.M
	b = m.StepsLeft
	goto ab
ca:
	bJ = ik
	goto cb
b6:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aK
	eI = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eI
	*(*int64)(unsafe.Add(a, uint32(n))) = eI
	if base.B2i32(bF == aK)|base.B2i32(aI == aK) == aK {
		goto cc
	}
cd:
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	iN = *(*int64)(unsafe.Add(a, uint32(l4)+4))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = iN
	il = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = il
	if bK == 0 {
		am = n
		goto t
	}
	eu = 0
	ak = eu
	al = eu
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == aH {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(ev) <= uint32(ak) {
		goto bS
	}
	im = *(*int32)(unsafe.Add(a, uint32(k)+20))
	in = *(*int32)(unsafe.Add(a, uint32(im+al)))
	io = *(*int32)(unsafe.Add(a, uint32(al+d9)))
	*(*int32)(unsafe.Add(a, uint32(al+n+24))) = in | int32(uint32(io)>>30)
	ew = ak + 1
	if bK != ew {
		ak = ew
		al = al + 4
		goto ce
	}
	am = n
	goto t
cc:
	base.MemoryFill(m, n+24, int32(204), aI)
	goto cd
bT:
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
	goto bU
bP:
	eE = 0
	eF = ey
	eG = ez
	goto bR
bQ:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	iy = Fn5666(m, h+40, iw, am, ix)
	a = m.M
	b = m.StepsLeft
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	eB = Fn5661(m, l1, iy, 25511584, iz, 256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = eB
	if eB != 0 {
		goto T
	}
	aM = 0
	goto s
}
func Fn3836(m *base.Module, l0 int32) int32 {
	var fy uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fz, ai, aj, fA, fB, fC, h, D, fD, ak, fE, al, fF, w, bB, cP int32
	var fG, E, am, cQ, bC, fH, fI, fJ, fK, fL, fM, fN, fO, fP, cR, F int32
	var fQ, fR, cS, fS, fT, G, cT, fU, an, fV, ao, fW, x, bD, cU, fX int32
	var H, ap, cV, bE, fY, fZ, f0, f1, f2, f3, f4, f5, f6, cW, I, f7 int32
	var f8, cX, f9, ga, aq, gb, ar, gc, as, gd, at, cY, ge, au, p, av int32
	var cZ, bF, gf, gg, gh, gi, gj, gk, gl, gm, gn, c0, bG, c1, J, gp int32
	var gq, c2, gr, gs, d, aw, gt, gu, gv, gw, ax, bH, gx, gy, ay, gz int32
	var c3, bI, az, c4, gA, c5, c6, bJ, K, gB, bK, c7, gC, aA, bL, c8 int32
	var c9, da, gD, db, gE, dc, dd, de, aB, gF, df, bM, aC, dg, gG, dh int32
	var di, dj, dk, gH, dl, gI, aD, gJ, gK, gL, aE, gM, gN, gO, aF, gP int32
	var gQ, gR, aG, gS, dm, t, bN, dn, gT, gU, aH, y, aI, gV, do, aJ int32
	var bO, dp, gW, dq, dr, ds, dt, L, gX, gY, du, gZ, aK, bP, g0, g1 int32
	var bQ, dv, q, dw, g2, N, bR, bS, g3, g4, dx, g5, bT, dy, aL, g6 int32
	var g7, dz, dA, z, bU, dB, g8, O, A, dC, bV, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, bW, dD, f, hi, hj, hk, P, dE, bX, dF, aM, dG int32
	var dH, dI, dJ, bY, dK, dL, dM, hl, dN, dO, dP, dQ, dR, bZ, b0, b1 int32
	var dS, hm, dT, dU, dV, b2, b3, dW, hn, ho, dX, dY, hp, hq, aN, hr int32
	var dZ, hs, ht, i, Q, hu, aO, hv, aP, hw, B, b4, d0, hx, R, aQ int32
	var d1, b5, hy, hz, hA, hB, hC, hD, hE, hF, hG, d2, S, hH, hI, d3 int32
	var hJ, hK, T, d4, hL, aR, hM, aS, hN, C, b6, d5, hO, U, aT, d6 int32
	var b7, hP, hQ, hR, hS, hT, hU, hV, hW, hX, d7, V, hY, hZ, d8, h0 int32
	var h1, aU, h2, aV, h3, aW, h4, aX, d9, h5, aY, r, aZ, ea, b8, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, eb, b9, ec, W, ig, ih, ed, ii int32
	var ij, ee, ef, ik, a0, ca, il, im, eg, in, a1, cb, io, ip, eh, iq int32
	var a2, cc, ir, is, ei, it, a3, cd, iu, iv, ej, iw, a4, ce, ix, iy int32
	var ek, iz, a5, cf, iA, iB, el, a6, iC, em, iD, en, eo, cg, a7, ep int32
	var iE, u, X, iF, iG, eq, iH, iI, iJ, er, iK, iL, iM, iN, iO, iP int32
	var iQ, v, Y, iR, iS, es, iT, iU, iV, et, iW, iX, iY, iZ, i0, i1 int32
	var i2, eu, i3, i4, ev, ew, s, i5, a8, ch, a9, i6, Z, aa, i7, ab int32
	var ba, ci, ex, ey, ac, bb, i8, i9, cj, l, ez, ja, jb, jc, jd, ck int32
	var je, jf, bc, jg, eA, cl, bd, eB, jh, eC, eD, ji, be, cm, jj, jk int32
	var eE, jl, jm, jn, eF, jo, jp, jq, eG, eH, bf, jr, js, jt, bg, ju int32
	var jv, jw, bh, jx, jy, jz, eI, bi, jA, j, eJ, cn, eK, co, jB, g int32
	var eL, cp, n, eM, c, cq, ad, jC, jD, jE, jF, jG, jH, jI, jJ, cr int32
	var jK, eN, jL, jM, eO, jN, jO, jP, jQ, eP, jR, eQ, ae, bj, jS, jT int32
	var eR, jU, eS, cs, eT, jV, eU, jW, bk, bl, jX, eV, jY, jZ, bm, ct int32
	var j0, bn, bo, j1, eW, j2, j3, cu, j4, eX, j5, eY, eZ, j6, j7, e0 int32
	var j8, j9, e1, ka, kb, kc, kd, cv, ke, kf, e2, kg, kh, bp, ki, kj int32
	var bq, kk, e3, kl, k, br, o, e4, e, cw, af, km, kn, ko, kp, kq int32
	var kr, ks, kt, cx, ku, e5, kv, kw, e6, kx, ky, kz, kA, e7, kB, e8 int32
	var ag, bs, kC, kD, e9, kE, fa, cy, fb, kF, fc, kG, kH, cz, bt, cA int32
	var kI, kJ, ah, cB, kK, cC, bu, fd, kL, fe, ff, bv, kM, fg, fh, fi int32
	var fj, cD, cE, cF, fk, cG, kN, cH, bw, kO, cI, cJ, kP, fl, fm, kQ int32
	var kR, fn, kS, kT, fo, kU, kV, kW, kX, cK, kY, kZ, fp, k0, fq, fr int32
	var bx, fs, cL, by, ft, cM, fu, fv, bz, fw, cN, bA, fx, cO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fC, fT, ga, gs, gv, gL, gO, gR, hr, ht, hK, h1, ij, i4, jc, jn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jq, jt, jw, jz, jC, jD, jE, jF, jG, ke, kg, km, kn, ko, kp, kq
	_, _, _ = kO, kY, k0
	fz = m.G0
	ai = fz - 16
	m.G0 = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1324))
	if aj != 0 {
		goto Q
	}
R:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2304))
	*(*int32)(unsafe.Add(a, uint32(l0)+2304)) = 0
	if h != 0 {
		goto S
	}
T:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2308))
	if d != 0 {
		goto U
	}
V:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	gH = *(*int32)(unsafe.Add(a, uint32(dk)+836))
	if gH == l0 {
		goto W
	}
X:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
	if dl != 0 {
		goto Y
	}
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
	*(*int32)(unsafe.Add(a, uint32(l0)+1316)) = 0
	if aD != 0 {
		goto aa
	}
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1320))
	*(*int32)(unsafe.Add(a, uint32(l0)+1320)) = 0
	if aE != 0 {
		goto ac
	}
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	*(*int32)(unsafe.Add(a, uint32(l0)+1328)) = 0
	if aF != 0 {
		goto ae
	}
af:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+2472))
	if aG != 0 {
		goto ag
	}
ah:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2460)))
	if gZ != 0 {
		goto r
	}
	aK = l0 + 2452
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bP == aK {
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+2456))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bP
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+2456))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = g1
	*(*int32)(unsafe.Add(a, uint32(l0)+2456)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+2452)) = aK
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+2392))
	if dv != 0 {
		goto ai
	}
	bT = bQ
aj:
	if l0+2400 != bT {
		goto ak
	}
al:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+2376))
	if dy != 4 {
		goto am
	}
an:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+2360))
	if aL != 0 {
		goto ao
	}
ap:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2304))
	*(*int32)(unsafe.Add(a, uint32(l0)+2304)) = 0
	if i != 0 {
		goto aq
	}
ar:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+2288))
	if ee != 4 {
		goto as
	}
at:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+2264))
	if ef != 0 {
		goto au
	}
av:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2252)))
	if ik != 0 {
		goto s
	}
	a0 = l0 + 2244
	ca = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ca == a0 {
		goto s
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
	*(*int32)(unsafe.Add(a, uint32(il))) = ca
	im = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(l0)+2248)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = a0
s:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+2216))
	if eg != 0 {
		goto aw
	}
ax:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2204)))
	if in != 0 {
		goto t
	}
	a1 = l0 + 2196
	cb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cb == a1 {
		goto t
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)+2200))
	*(*int32)(unsafe.Add(a, uint32(io))) = cb
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+2200))
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = ip
	*(*int32)(unsafe.Add(a, uint32(l0)+2200)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+2196)) = a1
t:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	if eh != 0 {
		goto ay
	}
az:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2156)))
	if iq != 0 {
		goto u
	}
	a2 = l0 + 2148
	cc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cc == a2 {
		goto u
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	*(*int32)(unsafe.Add(a, uint32(ir))) = cc
	is = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = is
	*(*int32)(unsafe.Add(a, uint32(l0)+2152)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = a2
u:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+2120))
	if ei != 0 {
		goto aA
	}
aB:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2108)))
	if it != 0 {
		goto v
	}
	a3 = l0 + 2100
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cd == a3 {
		goto v
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+2104))
	*(*int32)(unsafe.Add(a, uint32(iu))) = cd
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+2104))
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = iv
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+2100)) = a3
v:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+2072))
	if ej != 0 {
		goto aC
	}
aD:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2060)))
	if iw != 0 {
		goto w
	}
	a4 = l0 + 2052
	ce = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ce == a4 {
		goto w
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
	*(*int32)(unsafe.Add(a, uint32(ix))) = ce
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+2056))
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = iy
	*(*int32)(unsafe.Add(a, uint32(l0)+2056)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+2052)) = a4
w:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ek != 0 {
		goto aE
	}
aF:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if iz != 0 {
		goto x
	}
	a5 = l0 + 2004
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cf == a5 {
		goto x
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+2008))
	*(*int32)(unsafe.Add(a, uint32(iA))) = cf
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+2008))
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = iB
	*(*int32)(unsafe.Add(a, uint32(l0)+2008)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+2004)) = a5
x:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+1984))
	if el != 0 {
		goto aG
	}
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	if a6 != 0 {
		goto aI
	}
aJ:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+1888))
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1888)) = ew
	if ev != 0 {
		goto aK
	}
aL:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1872))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1864)))
	if s != 0 {
		goto aM
	}
	a8 = 0
aN:
	ch = s + a8<<2
	a9 = ch + a8<<3
	if s == 0 {
		ab = ch
		ba = ew
		goto k
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1 < uint32(i6) {
		ab = ch
		ba = s
		goto k
	}
	Z = s + 4
	aa = a8<<2 + s + 8
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a9) <= uint32(aa) {
		ab = aa
		ba = Z
		goto k
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(i7) < 2 {
		Z = Z + 4
		aa = aa + 8
		goto aO
	}
	ab = aa
	ba = Z
k:
	if ab != a9 {
		goto aP
	}
	cj = s
aQ:
	if cj != 0 {
		goto aR
	}
aS:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = 0
	if l != 0 {
		goto aT
	}
aU:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1840))
	if bc != 0 {
		goto aV
	}
aW:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1824)))
	if ji != 0 {
		goto y
	}
	be = l0 + 1816
	cm = *(*int32)(unsafe.Add(a, uint32(be)))
	if cm == be {
		goto y
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
	*(*int32)(unsafe.Add(a, uint32(jj))) = cm
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = jk
	*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+1816)) = be
y:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+1804))
	switch eE {
	case 0, 4:
		goto aX
	default:
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+1800))
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+1812))
	jn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(jl)+48)), base.Ui32(jm<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, eE)
	a = m.M
	b = m.StepsLeft
aX:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if eF != 0 {
		goto aY
	}
aZ:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+1752))
	if eG != l0+1764 {
		goto a0
	}
a1:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+1720))
	if eH != 0 {
		goto a2
	}
a3:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	*(*int32)(unsafe.Add(a, uint32(l0)+1328)) = 0
	if bf != 0 {
		goto a4
	}
a5:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+1320))
	*(*int32)(unsafe.Add(a, uint32(l0)+1320)) = 0
	if bg != 0 {
		goto a6
	}
a7:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
	*(*int32)(unsafe.Add(a, uint32(l0)+1316)) = 0
	if bh != 0 {
		goto a8
	}
a9:
	eI = 0
	bi = l0 + 208
	jA = *(*int32)(unsafe.Add(a, uint32(bi)))
	j = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.StepsLeft = b - 1
	eJ = Fn1044(m, j+5304)
	a = m.M
	b = m.StepsLeft
	if eJ == eI {
		goto ba
	}
	j5 = m.G1
	eY = 40
	*(*int32)(unsafe.Add(a, uint32(j5+eY))) = eJ
	eZ = 8530256
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6+eY)))
	m.StepsLeft = b - 1
	e0 = Fn927(m, j7)
	a = m.M
	b = m.StepsLeft
	j8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if j8 < 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	j9 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	e1 = j9
bc:
	ka = *(*int32)(unsafe.Add(a, _consts[8]))
	kb = *(*int32)(unsafe.Add(a, _consts[9]))
	kc = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if kc == 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	kd = Fn1018(m, eZ)
	a = m.M
	b = m.StepsLeft
	cv = 25925896
	m.StepsLeft = b - 1
	ke = Fn985(m, eZ, kd, 1, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, cv)
	a = m.M
	b = m.StepsLeft
bd:
	m.StepsLeft = b - 1
	kf = Fn1018(m, e0)
	a = m.M
	b = m.StepsLeft
	e2 = 25925896
	m.StepsLeft = b - 1
	kg = Fn985(m, e0, kf, 1, e2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, e2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = kb
	*(*int32)(unsafe.Add(a, _consts[8])) = ka
	if base.B2i32(e1 == 0) == 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fA = *(*int32)(unsafe.Add(a, uint32(aj)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.StepsLeft = b - 1
	fC = m.T0[fB].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	D = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if D != 0 {
		goto bg
	}
bh:
	G = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if G != 0 {
		goto bi
	}
bj:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aq != 0 {
		goto bk
	}
bl:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto T
bg:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	ak = int32(1) << (uint(32-fD) % 32)
	fE = m.G0
	al = fE - 16
	m.G0 = al
	if ak != 0 {
		goto bm
	}
bn:
	if D != 0 {
		goto bo
	}
bp:
	m.G0 = al + 16
	goto bh
bm:
	fF = m.G1
	w = D + ak<<2
	bB = D
	cP = ak
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(fG) < 2 {
		goto b
	}
	bx = *(*int64)(unsafe.Add(a, uint32(w)))
	if uint64(bx) < 18446743571198377984 {
		goto b
	}
	E = base.I32_wrap_i64(bx)
	am = E & -1048576
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ == 0 {
		goto br
	}
	F = cQ
bs:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = w
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	if fQ != 1 {
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if fR == w {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1413(m, F, al+12)
	a = m.M
	b = m.StepsLeft
b:
	cS = cP - 1
	if cS != 0 {
		w = w + 24
		bB = bB + 4
		cP = cS
		goto bq
	}
	goto bn
br:
	bC = *(*int32)(unsafe.Add(a, uint32(am)+32))
	fH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC)+8))))
	if fH == 0 {
		goto b
	}
	fI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(fI)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		cL = bx
		goto z
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	if fJ == 1 {
		goto bu
	}
bv:
	fN = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, fN, E, fP)
	a = m.M
	b = m.StepsLeft
	fs = *(*int64)(unsafe.Add(a, uint32(w)))
	if uint64(fs) < 18446743571198377984 {
		goto b
	}
	cL = fs
z:
	cR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cL)&-1048576)))
	if cR == 0 {
		goto b
	}
	F = cR
	goto bs
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+68))
	fM = *(*int32)(unsafe.Add(a, uint32(fF+172)))
	if fL != fM {
		cL = bx
		goto z
	}
	goto bv
bt:
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = 0
	goto b
bo:
	fS = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	fT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fS)+48)), base.Ui32(ak*28)))
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto bp
bi:
	cT = 32
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	an = int32(1) << (uint(cT-fU) % 32)
	fV = m.G0
	ao = fV - 16
	m.G0 = ao
	if an != 0 {
		goto bw
	}
bx:
	if G != 0 {
		goto by
	}
bz:
	m.G0 = ao + 16
	goto bj
bw:
	fW = m.G1
	x = G + an<<2
	bD = G
	cU = an
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(fX) < 2 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(by) < 18446743571198377984 {
		goto c
	}
	H = base.I32_wrap_i64(by)
	ap = H & -1048576
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cV == 0 {
		goto bB
	}
	I = cV
bC:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = x
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+273)))
	if f7 != 1 {
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if f8 == x {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn1413(m, I, ao+12)
	a = m.M
	b = m.StepsLeft
c:
	cX = cU - 1
	if cX != 0 {
		x = x + 24
		bD = bD + 4
		cU = cX
		goto bA
	}
	goto bx
bB:
	bE = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)+8))))
	if fY == 0 {
		goto c
	}
	fZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(fZ)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		cM = by
		goto A
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+16)))
	if f0 == 1 {
		goto bE
	}
bF:
	f4 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, f4, H, f6)
	a = m.M
	b = m.StepsLeft
	ft = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(ft) < 18446743571198377984 {
		goto c
	}
	cM = ft
A:
	cW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cM)&-1048576)))
	if cW == 0 {
		goto c
	}
	I = cW
	goto bC
bE:
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+68))
	f3 = *(*int32)(unsafe.Add(a, uint32(fW+172)))
	if f2 != f3 {
		cM = by
		goto A
	}
	goto bF
bD:
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = 0
	goto c
by:
	f9 = *(*int32)(unsafe.Add(a, uint32(h+cT)))
	ga = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f9)+48)), base.Ui32(an*28)))
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto bz
bk:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	ar = int32(1) << (uint(32-gb) % 32)
	gc = m.G0
	as = gc - 16
	m.G0 = as
	if ar != 0 {
		goto bG
	}
bH:
	if aq != 0 {
		goto bI
	}
bJ:
	m.G0 = as + 16
	goto bl
bG:
	gd = m.G1
	at = aq
	cY = ar
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ge) < 2 {
		goto d
	}
	au = at + ar<<2
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	if p == 0 {
		goto d
	}
	av = p & -1048576
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if cZ == 0 {
		goto bL
	}
	J = cZ
bM:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = au
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+273)))
	if gp != 1 {
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(J)+156))
	if gq == au {
		goto bN
	}
	m.StepsLeft = b - 1
	Fn1413(m, J+128, as+12)
	a = m.M
	b = m.StepsLeft
d:
	c2 = cY - 1
	if c2 != 0 {
		at = at + 4
		cY = c2
		goto bK
	}
	goto bH
bL:
	bF = *(*int32)(unsafe.Add(a, uint32(av)+32))
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)+8))))
	if gf == 0 {
		goto d
	}
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(gg)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		bG = p
		goto B
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+16)))
	if gh == 1 {
		goto bO
	}
bP:
	gl = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gl, p, gn)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c0 == 0 {
		goto d
	}
	bG = c0
B:
	c1 = *(*int32)(unsafe.Add(a, uint32(bG&-1048576)))
	if c1 == 0 {
		goto d
	}
	J = c1
	goto bM
bO:
	gi = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+68))
	gk = *(*int32)(unsafe.Add(a, uint32(gd+172)))
	if gj != gk {
		bG = p
		goto B
	}
	goto bP
bN:
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = 0
	goto d
bI:
	gr = *(*int32)(unsafe.Add(a, uint32(h)))
	gs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(gr)+48)), base.Ui32(ar<<3)))
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto bJ
U:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 0
	if aw != 0 {
		goto bQ
	}
bR:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	if gw != 0 {
		goto C
	}
	ax = d + 104
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bH == ax {
		goto C
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(gx))) = bH
	gy = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ax
C:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ay != 0 {
		goto bS
	}
bT:
	bJ = 0
	K = d + 24
	gB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if gB == bJ {
		goto bU
	}
	bK = bJ
	c7 = bJ
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = *(*int32)(unsafe.Add(a, uint32(gC+bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	c8 = 1
	c9 = 2147483647
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = (bL-c8)&c9 | bL&-2147483648
	if bL&c9 == c8 {
		goto bW
	}
	da = c7 + 1
	gD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(da) < uint32(gD) {
		bK = bK + 4
		c7 = da
		goto bV
	}
bU:
	dd = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if dd != 0 {
		goto bX
	}
bY:
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	if de != d+36 {
		goto bZ
	}
b0:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB != 0 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto V
bQ:
	gt = *(*int32)(unsafe.Add(a, uint32(aw)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	m.StepsLeft = b - 1
	gv = m.T0[gu].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	c3 = int32(1) << (uint(32-gz) % 32)
	bI = ay
	az = c3<<2 + ay + 16
	c4 = c3
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(gA) < 2 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(az-12)))
	if az == c5 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
D:
	c6 = c4 - 1
	if c6 != 0 {
		bI = bI + 4
		az = az + 28
		c4 = c6
		goto b3
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto bT
b4:
	db = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	dc = *(*int32)(unsafe.Add(a, _consts[11]))
	if base.B2i32(uint32(dc) <= uint32(db))&base.B2i32(uint32(db+gE) <= uint32(dc+146800640)) == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8611925
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	goto b0
b1:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	df = int32(1) << (uint(32-gF) % 32)
	bM = aB
	aC = aB + df<<2
	dg = df
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(gG) < 2 {
		goto E
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = di
	if dh == di {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
E:
	dj = dg - 1
	if dj != 0 {
		bM = bM + 4
		aC = aC + 8
		dg = dj
		goto b6
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto b2
W:
	*(*int32)(unsafe.Add(a, uint32(dk)+836)) = 0
	goto X
b7:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609998
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+2328))
	if gI != 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	gJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	m.StepsLeft = b - 1
	gL = m.T0[gK].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	gM = *(*int32)(unsafe.Add(a, uint32(aE)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.StepsLeft = b - 1
	gO = m.T0[gN].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	gP = *(*int32)(unsafe.Add(a, uint32(aF)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.StepsLeft = b - 1
	gR = m.T0[gQ].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2464)))
	dm = int32(1) << (uint(32-gS) % 32)
	t = aG + dm<<2
	bN = aG
	dn = dm
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 2 <= uint32(gT) {
		goto b9
	}
ca:
	du = dn - 1
	if du != 0 {
		t = t + 8
		bN = bN + 4
		dn = du
		goto b8
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto ah
b9:
	gU = m.G0
	aH = gU - 16
	m.G0 = aH
	y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	if y != 0 {
		goto cb
	}
cc:
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if dt == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(dt&-1048576)))
	if L == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = t
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+273)))
	if gX != 1 {
		goto i
	}
	gY = *(*int32)(unsafe.Add(a, uint32(L)+156))
	if t == gY {
		goto cd
	}
	m.StepsLeft = b - 1
	Fn1413(m, L+128, aH+12)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = aH + 16
	goto ca
cb:
	aI = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aI != 0 {
		goto ce
	}
cf:
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if ds != 0 {
		goto cg
	}
ch:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto cc
ce:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	do = int32(1) << (uint(32-gV) % 32)
	aJ = do<<2 + aI + 16
	bO = aI
	dp = do
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(gW) < 2 {
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aJ-12)))
	if aJ == dq {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, dq)
	a = m.M
	b = m.StepsLeft
F:
	dr = dp - 1
	if dr != 0 {
		aJ = aJ + 32
		bO = bO + 4
		dp = dr
		goto ci
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn1062(m, ds)
	a = m.M
	b = m.StepsLeft
	goto ch
cd:
	*(*int32)(unsafe.Add(a, uint32(L)+156)) = 0
	goto i
ai:
	q = bQ
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 25405036
	dw = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if dw != q+32 {
		goto ck
	}
cl:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if g2 != 0 {
		goto G
	}
	N = q + 8
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if N == bR {
		goto G
	}
	bS = q + 12
	g3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = bR
	g4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(bS))) = N
	*(*int32)(unsafe.Add(a, uint32(N))) = N
G:
	dx = q + 48
	if uint32(dx) < uint32(bQ+dv*48) {
		q = dx
		goto cj
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	bT = g5
	goto aj
ck:
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
	goto cl
ak:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn1062(m, dy)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	g6 = m.G1
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2352)))
	dz = 32 - g7
	dA = int32(1) << (uint(dz) % 32)
	z = aL + dA<<2
	bU = aL
	dB = dA
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if uint32(g8) < 2 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(z)))
	if uint64(fu) < 18446743571198377984 {
		goto a
	}
	O = base.I32_wrap_i64(fu)
	A = O & -1048576
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if dC == 0 {
		goto cn
	}
	f = dC
co:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = z
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if hi != 1 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if hj == z {
		goto cp
	}
	hk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hk == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dE = -2
	bX = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	dF = bX * -480352335
	if uint32(dF) <= 1 {
		goto cq
	}
	aM = dF & dE
cr:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dH = int32(uint32(aM) >> (uint(dG) % 32))
	dI = dH << 2
	dJ = P + dI
	bY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if bY == 0 {
		goto a
	}
	dK = 32 - dG
	if P != 0 {
		goto cs
	}
	dL = 0
ct:
	dM = P + dL<<2
	if aM == bY&-2 {
		goto cu
	}
cv:
	dN = -1
	dO = int32(int64(dN<<(uint(dK)%32)) ^ int64(dN))
	dP = dO & (dH + 1)
	dQ = P + dP<<2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR == 0 {
		goto a
	}
	bZ = 2
	b0 = dR
	b1 = dP
	dS = dQ
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == b0&-2 {
		goto cx
	}
cy:
	dT = (bZ + b1) & dO
	dU = P + dT<<2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if dV != 0 {
		bZ = bZ + 1
		b0 = dV
		b1 = dT
		dS = dU
		goto cw
	}
a:
	dZ = dB - 1
	if dZ != 0 {
		z = z + 8
		bU = bU + 4
		dB = dZ
		goto cm
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+2344))
	ht = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hs)+48)), base.Ui32(int32(12)<<(uint(dz)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	goto ap
cn:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+32))
	g9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)+8))))
	if g9 == 0 {
		goto a
	}
	ha = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(O)>>6)&16380-192)))))
	if int32(uint32(ha)>>(uint(int32(uint32(O)>>3))%32))&1 != 0 {
		bW = A
		goto H
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+16)))
	if hb == 1 {
		goto cz
	}
cA:
	hf = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(O&-4096)+4)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, hf, O, hh)
	a = m.M
	b = m.StepsLeft
	fv = *(*int64)(unsafe.Add(a, uint32(z)))
	if uint64(fv) < 18446743571198377984 {
		goto a
	}
	bW = base.I32_wrap_i64(fv) & -1048576
H:
	dD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dD == 0 {
		goto a
	}
	f = dD
	goto co
cz:
	hc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+68))
	he = *(*int32)(unsafe.Add(a, uint32(g6+172)))
	if hd != he {
		bW = A
		goto H
	}
	goto cA
cp:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto a
cq:
	aM = dE
	goto cr
cs:
	dL = int32(1) << (uint(dK) % 32)
	goto ct
I:
	if uint32(b2) < 2 {
		goto a
	}
	if b2&1 != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
cC:
	ho = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dX = 1
	dY = ho - dX
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dY
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hq != 0 {
		goto cD
	}
	aN = 0
cE:
	if base.B2i32(uint32(aN) < 5)|base.B2i32(uint32(int32(uint32(aN)>>2)) < uint32(dY)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hr = Fn1135(m, f, int32(uint32(aN)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
cu:
	hl = *(*int32)(unsafe.Add(a, uint32(dI+dM)))
	if hl == bX {
		b2 = bY
		b3 = dJ
		goto I
	}
	goto cv
cx:
	hm = *(*int32)(unsafe.Add(a, uint32(dM+b1<<2)))
	if hm == bX {
		b2 = b0
		b3 = dS
		goto I
	}
	goto cy
cB:
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = dW
	hn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hn + dW
	goto cC
cD:
	aN = dX << (uint(32-hp) % 32)
	goto cE
aq:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if Q != 0 {
		goto cF
	}
cG:
	T = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if T != 0 {
		goto cH
	}
cI:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aU != 0 {
		goto cJ
	}
cK:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto ar
cF:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+72)))
	aO = int32(1) << (uint(32-hu) % 32)
	hv = m.G0
	aP = hv - 16
	m.G0 = aP
	if aO != 0 {
		goto cL
	}
cM:
	if Q != 0 {
		goto cN
	}
cO:
	m.G0 = aP + 16
	goto cG
cL:
	hw = m.G1
	B = Q + aO<<2
	b4 = Q
	d0 = aO
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(hx) < 2 {
		goto e
	}
	bz = *(*int64)(unsafe.Add(a, uint32(B)))
	if uint64(bz) < 18446743571198377984 {
		goto e
	}
	R = base.I32_wrap_i64(bz)
	aQ = R & -1048576
	d1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if d1 == 0 {
		goto cQ
	}
	S = d1
cR:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = B
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+273)))
	if hH != 1 {
		goto e
	}
	hI = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if hI == B {
		goto cS
	}
	m.StepsLeft = b - 1
	Fn1413(m, S, aP+12)
	a = m.M
	b = m.StepsLeft
e:
	d3 = d0 - 1
	if d3 != 0 {
		B = B + 24
		b4 = b4 + 4
		d0 = d3
		goto cP
	}
	goto cM
cQ:
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)+8))))
	if hy == 0 {
		goto e
	}
	hz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(R)>>6)&16380-192)))))
	if int32(uint32(hz)>>(uint(int32(uint32(R)>>3))%32))&1 != 0 {
		cN = bz
		goto J
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+16)))
	if hA == 1 {
		goto cT
	}
cU:
	hE = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(R&-4096)+4)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, hE, R, hG)
	a = m.M
	b = m.StepsLeft
	fw = *(*int64)(unsafe.Add(a, uint32(B)))
	if uint64(fw) < 18446743571198377984 {
		goto e
	}
	cN = fw
J:
	d2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cN)&-1048576)))
	if d2 == 0 {
		goto e
	}
	S = d2
	goto cR
cT:
	hB = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+68))
	hD = *(*int32)(unsafe.Add(a, uint32(hw+172)))
	if hC != hD {
		cN = bz
		goto J
	}
	goto cU
cS:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = 0
	goto e
cN:
	hJ = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	hK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hJ)+48)), base.Ui32(aO*28)))
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto cO
cH:
	d4 = 32
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	aR = int32(1) << (uint(d4-hL) % 32)
	hM = m.G0
	aS = hM - 16
	m.G0 = aS
	if aR != 0 {
		goto cV
	}
cW:
	if T != 0 {
		goto cX
	}
cY:
	m.G0 = aS + 16
	goto cI
cV:
	hN = m.G1
	C = T + aR<<2
	b6 = T
	d5 = aR
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(hO) < 2 {
		goto f
	}
	bA = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(bA) < 18446743571198377984 {
		goto f
	}
	U = base.I32_wrap_i64(bA)
	aT = U & -1048576
	d6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if d6 == 0 {
		goto c0
	}
	V = d6
c1:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = C
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+273)))
	if hY != 1 {
		goto f
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if hZ == C {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn1413(m, V, aS+12)
	a = m.M
	b = m.StepsLeft
f:
	d8 = d5 - 1
	if d8 != 0 {
		C = C + 24
		b6 = b6 + 4
		d5 = d8
		goto cZ
	}
	goto cW
c0:
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	hP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7)+8))))
	if hP == 0 {
		goto f
	}
	hQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT+int32(uint32(U)>>6)&16380-192)))))
	if int32(uint32(hQ)>>(uint(int32(uint32(U)>>3))%32))&1 != 0 {
		cO = bA
		goto K
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+16)))
	if hR == 1 {
		goto c3
	}
c4:
	hV = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(U&-4096)+4)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, hV, U, hX)
	a = m.M
	b = m.StepsLeft
	fx = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(fx) < 18446743571198377984 {
		goto f
	}
	cO = fx
K:
	d7 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cO)&-1048576)))
	if d7 == 0 {
		goto f
	}
	V = d7
	goto c1
c3:
	hS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+68))
	hU = *(*int32)(unsafe.Add(a, uint32(hN+172)))
	if hT != hU {
		cO = bA
		goto K
	}
	goto c4
c2:
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = 0
	goto f
cX:
	h0 = *(*int32)(unsafe.Add(a, uint32(i+d4)))
	h1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h0)+48)), base.Ui32(aR*28)))
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto cY
cJ:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	aV = int32(1) << (uint(32-h2) % 32)
	h3 = m.G0
	aW = h3 - 16
	m.G0 = aW
	if aV != 0 {
		goto c5
	}
c6:
	if aU != 0 {
		goto c7
	}
c8:
	m.G0 = aW + 16
	goto cK
c5:
	h4 = m.G1
	aX = aU
	d9 = aV
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(h5) < 2 {
		goto g
	}
	aY = aX + aV<<2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	if r == 0 {
		goto g
	}
	aZ = r & -1048576
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ea == 0 {
		goto da
	}
	W = ea
db:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aY
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(W)+273)))
	if ig != 1 {
		goto g
	}
	ih = *(*int32)(unsafe.Add(a, uint32(W)+156))
	if ih == aY {
		goto dc
	}
	m.StepsLeft = b - 1
	Fn1413(m, W+128, aW+12)
	a = m.M
	b = m.StepsLeft
g:
	ed = d9 - 1
	if ed != 0 {
		aX = aX + 4
		d9 = ed
		goto c9
	}
	goto c6
da:
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	h6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)+8))))
	if h6 == 0 {
		goto g
	}
	h7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(h7)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		b9 = r
		goto L
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+16)))
	if h8 == 1 {
		goto dd
	}
de:
	ic = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	ie = *(*int32)(unsafe.Add(a, uint32(id<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ic, r, ie)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eb == 0 {
		goto g
	}
	b9 = eb
L:
	ec = *(*int32)(unsafe.Add(a, uint32(b9&-1048576)))
	if ec == 0 {
		goto g
	}
	W = ec
	goto db
dd:
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+68))
	ib = *(*int32)(unsafe.Add(a, uint32(h4+172)))
	if ia != ib {
		b9 = r
		goto L
	}
	goto de
dc:
	*(*int32)(unsafe.Add(a, uint32(W)+156)) = 0
	goto g
c7:
	ii = *(*int32)(unsafe.Add(a, uint32(i)))
	ij = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ii)+48)), base.Ui32(aV<<3)))
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto c8
as:
	m.StepsLeft = b - 1
	Fn1062(m, ee)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	iC = m.G1
	em = iC + 172
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1904)))
	en = 32 - iD
	eo = int32(1) << (uint(en) % 32)
	cg = a6
	a7 = a6 + eo<<2
	ep = eo
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if uint32(iE) < 2 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if u == 0 {
		goto j
	}
	X = u & -1048576
	iF = *(*int32)(unsafe.Add(a, uint32(X)))
	if iF == 0 {
		goto dg
	}
	iG = *(*int32)(unsafe.Add(a, uint32(u-8)))
	eq = iG & -4
dh:
	iH = *(*int32)(unsafe.Add(a, uint32(eq)))
	iI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iH)+8))))
	if iI == 0 {
		goto j
	}
	iJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(iJ)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto j
	}
	er = *(*int32)(unsafe.Add(a, uint32(X)+32))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(er)+16)))
	if iK == 1 {
		goto di
	}
dj:
	iO = *(*int32)(unsafe.Add(a, uint32(er)+4))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, iO, u, iQ)
	a = m.M
	b = m.StepsLeft
j:
	v = *(*int32)(unsafe.Add(a, uint32(a7)))
	if v == 0 {
		goto h
	}
	Y = v & -1048576
	iR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if iR == 0 {
		goto dk
	}
	iS = *(*int32)(unsafe.Add(a, uint32(v-8)))
	es = iS & -4
dl:
	iT = *(*int32)(unsafe.Add(a, uint32(es)))
	iU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iT)+8))))
	if iU == 0 {
		goto h
	}
	iV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(iV)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(et)+16)))
	if iW == 1 {
		goto dm
	}
dn:
	i0 = *(*int32)(unsafe.Add(a, uint32(et)+4))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, i0, v, i2)
	a = m.M
	b = m.StepsLeft
h:
	eu = ep - 1
	if eu != 0 {
		cg = cg + 4
		a7 = a7 + 8
		ep = eu
		goto df
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	i4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i3)+48)), base.Ui32(int32(12)<<(uint(en)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto aJ
dg:
	eq = X + 32
	goto dh
di:
	iL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+68))
	iN = *(*int32)(unsafe.Add(a, uint32(em)))
	if iM != iN {
		goto j
	}
	goto dj
dk:
	es = Y + 32
	goto dl
dm:
	iX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+68))
	iZ = *(*int32)(unsafe.Add(a, uint32(em)))
	if iY != iZ {
		goto h
	}
	goto dn
aK:
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	a8 = int32(1) << (uint(32-i5) % 32)
	goto aN
aP:
	ci = ab
	ex = ba
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if ey != 0 {
		goto dp
	}
dq:
	ac = ci + 8
	bb = ex + 4
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a9) <= uint32(ac) {
		goto ds
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(i8) < 2 {
		ac = ac + 8
		bb = bb + 4
		goto dr
	}
ds:
	if ac != a9 {
		ci = ac
		ex = bb
		goto do
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+1872))
	cj = i9
	goto aQ
dp:
	m.StepsLeft = b - 1
	Fn1062(m, ey)
	a = m.M
	b = m.StepsLeft
	goto dq
aR:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	ez = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if ez != 0 {
		goto dt
	}
du:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if jd != 0 {
		goto M
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ck == l+4 {
		goto M
	}
	je = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(je))) = ck
	jf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = jf
M:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto aU
dt:
	ja = *(*int32)(unsafe.Add(a, uint32(l)+16))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	jc = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ja)+48)), base.Ui32(int32(8)<<(uint(32-jb)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, ez)
	a = m.M
	b = m.StepsLeft
	goto du
aV:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1832)))
	eA = int32(1) << (uint(32-jg) % 32)
	cl = bc
	bd = eA<<2 + bc + 16
	eB = eA
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(jh) < 2 {
		goto N
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bd-12)))
	if bd == eC {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
N:
	eD = eB - 1
	if eD != 0 {
		cl = cl + 4
		bd = bd + 24
		eB = eD
		goto dv
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto aW
aY:
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+1768))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1776)))
	jq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(jo)+48)), base.Ui32(int32(12)<<(uint(32-jp)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, eF)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, eG)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, eH)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	jr = *(*int32)(unsafe.Add(a, uint32(bf)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	m.StepsLeft = b - 1
	jt = m.T0[js].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	ju = *(*int32)(unsafe.Add(a, uint32(bg)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	m.StepsLeft = b - 1
	jw = m.T0[jv].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	jx = *(*int32)(unsafe.Add(a, uint32(bh)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	m.StepsLeft = b - 1
	jz = m.T0[jy].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto a9
dw:
	e3 = *(*int32)(unsafe.Add(a, uint32(bi)+732))
	if e3 != 0 {
		goto dx
	}
dy:
	cC = 0
	bu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	fd = bu & 128
	kL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	fe = bu & 15
	if fe == cC {
		cE = cC
		cF = cC
		goto l
	}
	ff = m.G1
	bv = ff + 52
	kM = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if kM != fg&1073741823 {
		cI = 63
		goto m
	}
	if bu&3 != 1 {
		goto O
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if fh == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = fh - 1
	cJ = 0
dz:
	if cJ != 0 {
		goto dA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if fq != 0 {
		goto dB
	}
dC:
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if fr != 0 {
		goto dD
	}
dE:
	m.G0 = ai + 16
	m.StepsLeft = b
	return l0
dF:
	kj = m.G0
	bq = kj - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(bq))) = bj
	m.StepsLeft = b - 1
	kk = Fn10873(m, 8584077, bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = kk
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	kh = m.G0
	bp = kh - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(bp))) = bj
	m.StepsLeft = b - 1
	ki = Fn10873(m, 8584077, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ki
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cn = eI
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = l0 + 572 + cn<<2
	co = *(*int32)(unsafe.Add(a, uint32(eK)))
	if co == 0 {
		goto P
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bi)))
	g = *(*int32)(unsafe.Add(a, uint32(jB)))
	eL = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(eK))) = cp
	if eL == cp {
		goto P
	}
	n = eL
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = n & -1048576
	cq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = 4096
	jC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cq)+28)), base.Ui32(ad)))
	jD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cq)+20)), base.Ui32(ad)))
	jE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+3500)), base.Ui32(ad)))
	jF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+3492)), base.Ui32(ad)))
	jG = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cq)+32)), base.Ui32(ad)))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+16)))
	if jI != 1 {
		goto n
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+3732))
	jK = *(*int32)(unsafe.Add(a, uint32(g)+3736))
	if jK == cr {
		goto dJ
	}
	eO = cr
dK:
	jN = *(*int32)(unsafe.Add(a, uint32(g)+3728))
	*(*int32)(unsafe.Add(a, uint32(jN+eO<<2))) = jJ
	jO = *(*int32)(unsafe.Add(a, uint32(g)+3732))
	*(*int32)(unsafe.Add(a, uint32(g)+3732)) = jO + 1
	if cr != 0 {
		goto n
	}
	jP = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3740)), uint32(jP))
n:
	jQ = 45
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(jQ)
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = eP
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = eP
	jR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jR & eQ
	ae = n&1044480 - 16384
	bj = int32(uint32(ae) >> 17)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if jS == eQ {
		goto dL
	}
	if 1044481 <= uint32(ae) {
		goto dF
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cs = 1
	eT = eS + cs
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eT
	jV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jV + cs
	eU = c + bj<<2
	jW = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[16]))) = int32(int64(jW) | int64(cs<<(uint(int32(uint32(ae)>>12))%32)))
	if eS == 0 {
		goto dM
	}
	if eT != 252 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j1 = *(*int32)(unsafe.Add(a, uint32(bo)+944))
	if c == j1 {
		goto dN
	}
dO:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eW != 0 {
		goto dP
	}
dQ:
	if bn != 0 {
		goto dR
	}
dS:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(bo)+948))
	*(*int32)(unsafe.Add(a, uint32(bo)+948)) = j3 - 1
	*(*int64)(unsafe.Add(a, uint32(c))) = -8391460049216894069
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1953789045
	cu = *(*int32)(unsafe.Add(a, uint32(g)+3768))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	if cu != 0 {
		goto dT
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(g)+3768)) = c
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+3772))
	*(*int32)(unsafe.Add(a, uint32(g)+3772)) = j4 + 1
o:
	if eM != 0 {
		n = eM
		goto dI
	}
P:
	eX = cn + 1
	if eX != 45 {
		cn = eX
		goto dH
	}
	goto dw
dJ:
	eN = 3
	m.StepsLeft = b - 1
	jL = Fn11080(m, g+3728, 1, 4, 2, eN, eN, 268435455)
	a = m.M
	b = m.StepsLeft
	if jL == 0 {
		goto n
	}
	jM = *(*int32)(unsafe.Add(a, uint32(g)+3732))
	eO = jM
	goto dK
dL:
	if 1044481 <= uint32(ae) {
		goto dG
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eR = jT + bj<<2
	jU = *(*int32)(unsafe.Add(a, uint32(eR)+964))
	*(*int32)(unsafe.Add(a, uint32(eR)+964)) = int32(int64(jU) | int64(int32(1)<<(uint(int32(uint32(ae)>>12))%32)))
	goto o
dM:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(bl)+952))
	if c == jX {
		goto dV
	}
dW:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eV != 0 {
		goto dX
	}
dY:
	if bk != 0 {
		goto dZ
	}
d0:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(bl)+956))
	*(*int32)(unsafe.Add(a, uint32(bl)+956)) = jZ - 1
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(bm)+944))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	if ct != 0 {
		goto d1
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(bm)+944)) = c
	j0 = *(*int32)(unsafe.Add(a, uint32(bm)+948))
	*(*int32)(unsafe.Add(a, uint32(bm)+948)) = j0 + 1
	goto o
dV:
	*(*int32)(unsafe.Add(a, uint32(bl)+952)) = bk
	goto dW
dX:
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = bk
	goto dY
dZ:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = jY
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = c
	goto d2
dN:
	*(*int32)(unsafe.Add(a, uint32(bo)+944)) = bn
	goto dO
dP:
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = bn
	goto dQ
dR:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = j2
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(cu)+16)) = c
	goto dU
bb:
	e1 = 0
	goto bc
be:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bf
dx:
	kl = *(*int32)(unsafe.Add(a, uint32(bi)))
	k = *(*int32)(unsafe.Add(a, uint32(kl)))
	br = k + 832
	o = e3
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e = o & -1048576
	cw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	af = 4096
	km = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cw)+28)), base.Ui32(af)))
	kn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cw)+20)), base.Ui32(af)))
	ko = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+3500)), base.Ui32(af)))
	kp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+3492)), base.Ui32(af)))
	kq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cw)+32)), base.Ui32(af)))
	kr = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(kr)+16)))
	if ks != 1 {
		goto p
	}
	kt = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+3732))
	ku = *(*int32)(unsafe.Add(a, uint32(k)+3736))
	if ku == cx {
		goto d4
	}
	e6 = cx
d5:
	kx = *(*int32)(unsafe.Add(a, uint32(k)+3728))
	*(*int32)(unsafe.Add(a, uint32(kx+e6<<2))) = kt
	ky = *(*int32)(unsafe.Add(a, uint32(k)+3732))
	*(*int32)(unsafe.Add(a, uint32(k)+3732)) = ky + 1
	if cx != 0 {
		goto p
	}
	kz = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3740)), uint32(kz))
p:
	kA = 45
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(kA)
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = e7
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e7
	kB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e8 = 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = kB & e8
	ag = o&1044480 - 16384
	bs = int32(uint32(ag) >> 17)
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if kC == e8 {
		goto d6
	}
	if 1044481 <= uint32(ag) {
		goto d7
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cy = 1
	fb = fa + cy
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fb
	kF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kF + cy
	fc = e + bs<<2
	kG = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[16]))) = int32(int64(kG) | int64(cy<<(uint(int32(uint32(ag)>>12))%32)))
	if fa == 0 {
		goto d8
	}
	if fb == 252 {
		goto d9
	}
q:
	if e4 != 0 {
		o = e4
		goto d3
	}
	goto dy
d4:
	e5 = 3
	m.StepsLeft = b - 1
	kv = Fn11080(m, k+3728, 1, 4, 2, e5, e5, 268435455)
	a = m.M
	b = m.StepsLeft
	if kv == 0 {
		goto p
	}
	kw = *(*int32)(unsafe.Add(a, uint32(k)+3732))
	e6 = kw
	goto d5
d7:
	m.StepsLeft = b - 1
	Fn10874(m, bs, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	m.StepsLeft = b - 1
	Fn10874(m, bs, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	if 1044481 <= uint32(ag) {
		goto ea
	}
	kD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e9 = kD + bs<<2
	kE = *(*int32)(unsafe.Add(a, uint32(e9)+964))
	*(*int32)(unsafe.Add(a, uint32(e9)+964)) = int32(int64(kE) | int64(int32(1)<<(uint(int32(uint32(ag)>>12))%32)))
	goto q
d8:
	kH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	cz = Fn3473(m, kH+952, e)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(bt)+944))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = cA
	if cA != 0 {
		goto eb
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(bt)+944)) = cz
	kI = *(*int32)(unsafe.Add(a, uint32(bt)+948))
	*(*int32)(unsafe.Add(a, uint32(bt)+948)) = kI + 1
	goto q
eb:
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = cz
	goto ec
d9:
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	ah = Fn3473(m, kJ+944, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(ah))) = -8391460049216894069
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = -1953789045
	cB = *(*int32)(unsafe.Add(a, uint32(br)+2936))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cB
	if cB != 0 {
		goto ed
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(br)+2936)) = ah
	kK = *(*int32)(unsafe.Add(a, uint32(br)+2940))
	*(*int32)(unsafe.Add(a, uint32(br)+2940)) = kK + 1
	goto q
ed:
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = ah
	goto ee
m:
	cJ = cI
	goto dz
l:
	fk = j + 5308
ef:
	fy++
	if fy&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	kN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(fk))), base.Ui32(cG), base.Ui32(cE)))
	if cG != kN {
		goto ef
	}
	cH = 0
	if base.B2i32(fe == cH)|base.B2i32(fd == cH) == cH {
		goto eg
	}
eh:
	bw = 0
	if base.B2i32(kL == bw)&base.B2i32(bw <= cG) != 0 {
		cI = bw
		goto m
	}
	kO = base.AtomicNotify(m, fk, int32(0), int32(1))
	cI = bw
	goto m
O:
	if fd != 0 {
		goto ei
	}
ej:
	fi = fg << 1 & (bu << 29) >> 31 & 2147483647
	fj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cD
	if cD == ff+124 {
		cE = fi
		cF = bv
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cD-4))) = fj
	cE = fi
	cF = bv
	goto l
ei:
	*(*int32)(unsafe.Add(a, uint32(bv)+80)) = j + 5320
	goto ej
eg:
	*(*int32)(unsafe.Add(a, uint32(cF)+80)) = 0
	goto eh
dA:
	kP = m.G1
	fl = 40
	*(*int32)(unsafe.Add(a, uint32(kP+fl))) = cJ
	fm = 8530192
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ+fl)))
	m.StepsLeft = b - 1
	fn = Fn927(m, kR)
	a = m.M
	b = m.StepsLeft
	kS = *(*int32)(unsafe.Add(a, _consts[7]))
	if kS < 0 {
		goto ek
	}
	m.StepsLeft = b - 1
	kT = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	fo = kT
el:
	kU = *(*int32)(unsafe.Add(a, _consts[8]))
	kV = *(*int32)(unsafe.Add(a, _consts[9]))
	kW = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if kW == 0 {
		goto em
	}
	m.StepsLeft = b - 1
	kX = Fn1018(m, fm)
	a = m.M
	b = m.StepsLeft
	cK = 25925896
	m.StepsLeft = b - 1
	kY = Fn985(m, fm, kX, 1, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, cK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, cK)
	a = m.M
	b = m.StepsLeft
em:
	m.StepsLeft = b - 1
	kZ = Fn1018(m, fn)
	a = m.M
	b = m.StepsLeft
	fp = 25925896
	m.StepsLeft = b - 1
	k0 = Fn985(m, fn, kZ, 1, fp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, fp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[9])) = kV
	*(*int32)(unsafe.Add(a, _consts[8])) = kU
	if base.B2i32(fo == 0) == 0 {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	fo = 0
	goto el
en:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto eo
dB:
	m.StepsLeft = b - 1
	Fn1062(m, fq)
	a = m.M
	b = m.StepsLeft
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn1062(m, fr)
	a = m.M
	b = m.StepsLeft
	goto dE
}
func Fn4092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var kb, kc, kd, fd, ke, kf, kg, v, kh, ki, kj, Y, kk, fe, kl, ff int32
	var c, Z, aU, fg, cl, km, kn, cm, y, cn, fh, fi, fj, fk, fl, w int32
	var aw, z, x, Q, ko, kp, aV, co, cp, fm, kq, fn, fo, cq, cr, fp int32
	var kr, ks, cs, bl, ct, kt, fq, ku, kv, bm, kw, fr, kx, ky, aW, bn int32
	var ax, kz, fs, ft, cu, cv, fu, kA, kB, cw, fv, kC, kD, fw, fx, cx int32
	var cy, fy, kE, kF, cz, bo, cA, kG, fz, kH, kI, fA, I, D, E, F int32
	var A, fB, fC, fD, bp, bq, br, cB, fE, kJ, fF, fG, cC, cD, fH, kK int32
	var kL, cE, kM, cF, fI, kN, fJ, cG, fK, kO, fL, fM, cH, cI, fN, kP int32
	var kQ, cJ, fO, kR, ay, cK, kS, kT, kU, aX, kV, cL, kW, fP, fQ, kX int32
	var f, aa, fR, fS, fT, bs, fU, fV, B, fW, cM, cN, cO, fX, fY, fZ int32
	var f0, f1, aY, ab, f2, cP, f3, cQ, f4, f5, f6, f7, f8, cR, f9, cS int32
	var cT, kY, ga, cU, gb, cV, cW, kZ, cX, k0, k1, cY, gc, gd, cZ, ge int32
	var aZ, gf, k2, c0, c1, gg, k, bt, a0, gh, k3, k4, k5, k6, k7, a1 int32
	var c2, k8, bu, k9, gi, c3, la, gj, c4, c5, ac, r, gk, c6, lb, lc int32
	var ld, ad, az, c7, bv, le, gl, gm, lf, c8, l, c9, lg, gn, lh, li int32
	var bw, lj, lk, gp, ll, lm, ln, ae, da, bx, lo, aA, gq, lp, gr, lq int32
	var af, aB, db, by, lr, ls, lt, ag, aC, dc, bz, lu, gs, gt, lv, dd int32
	var p, bA, lw, de, lx, ly, bB, lz, lA, lB, lC, lD, ah, df, bC, lE int32
	var aD, gu, lF, gv, lG, ai, aE, dg, bD, lH, gw, dh, gx, lI, gy, lJ int32
	var lK, lL, bE, bF, gz, gA, gB, lM, gC, lN, gD, gE, a2, bG, gF, di int32
	var lO, lP, dj, gG, gH, t, lQ, dk, dl, lR, bH, gI, gJ, gK, lS, gL int32
	var a3, gM, lT, lU, gN, gO, lV, lW, gP, dm, gQ, gR, gS, lX, lY, dn int32
	var lZ, gT, bI, l3, l4, bJ, do, dp, dq, l5, l6, dr, R, gU, l7, ds int32
	var G, gV, gW, aj, bK, dt, S, l8, du, gX, dv, dw, l9, bL, dx, dy int32
	var dz, dA, gY, gZ, g0, g1, g2, bM, dB, ma, g3, ak, aF, g4, g5, g6 int32
	var dC, T, g7, dD, dE, g8, g9, ha, hb, hc, dF, dG, hd, he, hf, hg int32
	var hh, hi, hj, hk, dH, aG, a4, mb, bN, mc, md, bO, dI, dJ, dK, me int32
	var mf, dL, al, mg, mh, hl, mi, a5, bP, mj, bQ, e, mk, H, bR, dM int32
	var ml, mm, U, dN, mn, a6, mo, mp, hm, J, mq, mr, aH, dO, bS, ms int32
	var mt, hn, ho, K, dP, mu, a7, mv, mw, hp, L, mx, my, aI, dQ, bT int32
	var mz, mA, hq, dR, hr, dS, dT, mB, dU, hs, ht, mC, hu, hv, dV, hw int32
	var h, bU, hx, mD, hy, dW, a8, hz, u, dX, a9, ba, bb, i, bc, V int32
	var dY, hA, hB, hC, aJ, dZ, d0, hD, d1, mE, hE, hF, hG, d2, hH, hI int32
	var aK, mF, hJ, hK, hL, mG, hM, hN, mH, hO, hP, mI, hQ, hR, hS, mJ int32
	var hT, hU, d3, d4, hV, hW, hX, hY, hZ, h0, h1, h2, bd, h3, h4, h5 int32
	var h6, d5, h7, h8, h9, bV, bW, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, bX, bY, im, in, io, ip, d6, iq, d7, ir, is, mK, bZ, it int32
	var mL, W, d8, mM, mN, X, d9, mO, iu, mP, iv, j, ea, be, iw, eb int32
	var mQ, mR, ec, b0, ix, iy, iz, ed, ee, b1, mS, iA, mT, iB, ef, mU int32
	var b2, b3, iC, eg, iD, eh, ei, bf, ej, ek, iE, mV, iF, iG, el, em int32
	var iH, mW, mX, en, mY, iI, mZ, eo, ep, iJ, aL, eq, m0, m1, m2, N int32
	var m3, iK, m4, iL, iM, iN, g, am, iO, iP, iQ, b4, iR, iS, C, iT int32
	var er, es, et, iU, iV, iW, iX, iY, bg, an, iZ, eu, i0, ev, i1, i2 int32
	var i3, i4, i5, ew, i6, ex, ey, m5, i7, ez, i8, eA, eB, m6, eC, m7 int32
	var m8, eD, i9, ja, eE, jb, bh, jc, m9, eF, eG, jd, n, b5, bi, je int32
	var na, nb, nc, nd, ne, bj, eH, nf, b6, ng, jf, eI, nh, jg, eJ, eK int32
	var ao, s, jh, eL, ni, nj, nk, ap, aM, eM, b7, nl, ji, jj, nm, eN int32
	var o, eO, nn, jk, no, np, b8, nq, nr, jl, ns, nt, nu, aq, eP, b9 int32
	var nv, aN, jm, nw, jn, nx, ar, aO, eQ, ca, ny, nz, nA, as, aP, eR int32
	var cb, nB, jo, jp, nC, eS, q, cc, nD, eT, nE, nF, cd, nG, nH, nI int32
	var nJ, nK, at, eU, ce, nL, aQ, jq, nM, jr, nN, au, aR, eV, cf, nO int32
	var js, eW, jt, nP, ju, nQ, nR, nS, cg, ch, jv, jw, jx, nT, d, av int32
	var O, P, nU, eX, ci, eY, jy, nV, nW, jz, cj, bk, eZ, e0, jA, nX int32
	var jB, e1, jC, nY, jD, jE, e2, e3, jF, nZ, n0, e4, jG, jH, jI, ck int32
	var e5, jJ, n1, jK, jL, e6, e7, jM, n2, n3, e8, aS, e9, n4, n5, n6 int32
	var n7, n8, n9 int32
	var jN, oa, ob, oc, jO, fa, jP, jQ, jR, jS, od, oe, of, jT, jU, jV int64
	var jW, aT, og, jX, jY, oh, jZ, j0, j1, oi, j2, fb, j3, oj, ok, ol int64
	var om, on, j4, oo, op, oq, or, os, ot, ou, j5, fc, j6, j7, j8, j9 int64
	var ka, ov int64
	kb = *(*int32)(unsafe.Add(a, uint32(l0)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+80))
	m.StepsLeft = b - 1
	kd = m.T0[kc].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kd != 0 {
		goto ad
	}
	kg = *(*int32)(unsafe.Add(a, uint32(fd)+84))
	m.StepsLeft = b - 1
	v = m.T0[kg].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	kh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	m.StepsLeft = b - 1
	Y = Fn4092(m, kj, l1, l2)
	a = m.M
	b = m.StepsLeft
	kk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	switch kk {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
		d = l1
		av = l2
		O = Y
		P = v
	}
d:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if nU == 1 {
		goto ah
	}
ai:
	n7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = O
	n9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(n9)+8)) = 1
	m.StepsLeft = b
	return O
ad:
	ke = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	m.StepsLeft = b - 1
	kf = m.T0[ke].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return kf
af:
	iu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	if mP < 2 {
		d = l1
		av = l2
		O = Y
		P = v
		goto d
	}
	iv = iu
	j = l1
	ea = l2
	be = Y
	iw = v
	eb = 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(iv)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ+eb<<2)))
	m.StepsLeft = b - 1
	ec = Fn4092(m, mR, j, ea)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if ix <= 0 {
		goto p
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	iz = 0
	ed = iz
	ee = ix
	b1 = iz
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = *(*int32)(unsafe.Add(a, uint32(iy)+8))
	if mS <= b1 {
		goto p
	}
	iA = 3
	mT = *(*int32)(unsafe.Add(a, uint32(iy)))
	iB = mT + b1<<(uint(iA)%32)
	ef = *(*int32)(unsafe.Add(a, uint32(iB)))
	mU = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = ed<<(uint(iA)%32) | 4
	b3 = ed
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = b2 + mU
	eg = *(*int32)(unsafe.Add(a, uint32(iC)))
	if uint32(eg) < uint32(ef) {
		goto am
	}
	eh = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(iC-4)))
	if uint32(ei) <= uint32(eh) {
		goto an
	}
	eo = b3
	ep = ee
	iJ = 1
ao:
	if eo < ep {
		ed = eo
		ee = ep
		b1 = b1 + iJ
		goto ak
	}
p:
	aL = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = eq
	ou = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = m2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eq
	*(*int64)(unsafe.Add(a, uint32(j))) = ou
	N = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if N == eq {
		goto g
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if m3 == 0 {
		goto g
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	if iK != 0 {
		goto ap
	}
aq:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = iL
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = iL
	*(*int32)(unsafe.Add(a, uint32(N))) = N + 4
g:
	jw = eb + 1
	jx = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	nT = *(*int32)(unsafe.Add(a, uint32(jx)+8))
	if jw < nT {
		iv = jx
		eb = jw
		goto aj
	}
	d = j
	av = ea
	O = be
	P = iw
	goto d
ae:
	gC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	if 2 <= lN {
		goto ar
	}
	hu = l1
	hv = l2
	dV = Y
	hw = v
as:
	h = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bU < 2 {
		goto q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(h)))
	mD = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	hy = mD
	dW = hx + 8
	a8 = 1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(dW)))
	if uint32(hy+1) < uint32(base.I32_wrap_i64(j2)) {
		goto au
	}
	if a8 == bU {
		goto q
	}
	u = a8
	dX = a8
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	fb = *(*int64)(unsafe.Add(a, uint32(a9+dX<<3)))
	ba = base.I32_wrap_i64(int64(uint64(fb) >> 32))
	bb = base.I32_wrap_i64(fb)
	i = u
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = i << 3
	V = i
	dY = a9 - 8 + bc
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = 0
	if V <= hA {
		aJ = hA
		goto ay
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(dY)))
	if uint32(ba+1) < uint32(base.I32_wrap_i64(j3)) {
		goto az
	}
	hB = 1
	hC = V - hB
	if uint32(bb) <= uint32(base.I32_wrap_i64(int64(uint64(j3)>>32))+hB) {
		V = hC
		dY = dY - 8
		goto ax
	}
	aJ = hC + 1
ay:
	if i == aJ {
		goto aA
	}
	hU = aJ << 3
	d3 = a9 + hU
	d4 = aJ + 1
	if i == d4 {
		goto aB
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bc+a9-4)))
	if uint32(ba) < uint32(hZ) {
		goto aC
	}
	h0 = ba
aD:
	h1 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if uint32(bb) < uint32(h1) {
		goto aE
	}
	h2 = h1
aF:
	if u <= i {
		goto h
	}
	bd = u - i
	if i <= aJ {
		goto aG
	}
	ii = 0
	if i+1 != u {
		goto aH
	}
	iq = ii
aI:
	d7 = 3
	ir = iq << (uint(d7) % 32)
	is = *(*int32)(unsafe.Add(a, uint32(h)))
	ot = *(*int64)(unsafe.Add(a, uint32(is+i<<(uint(d7)%32)+ir)))
	*(*int64)(unsafe.Add(a, uint32(ir+(is+d4<<(uint(d7)%32))))) = ot
h:
	mK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(mK+hU))) = base.I64_extend_i32_u(h2) | base.I64_extend_i32_u(h0)<<32
	bZ = u - i + aJ + 1
u:
	it = dX + 1
	if it < bU {
		u = bZ
		dX = it
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bZ
q:
	d = hu
	av = hv
	O = dV
	P = hw
	goto d
ag:
	fe = *(*int32)(unsafe.Add(a, uint32(v)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	if kl < 2 {
		d = l1
		av = l2
		O = Y
		P = v
		goto d
	}
	ff = fe
	c = l1
	Z = l2
	aU = Y
	fg = v
	cl = 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = *(*int32)(unsafe.Add(a, uint32(ff)))
	kn = *(*int32)(unsafe.Add(a, uint32(km+cl<<2)))
	m.StepsLeft = b - 1
	cm = Fn4092(m, kn, c, Z)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cn == 0 {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(y)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 0 < cn {
		goto aK
	}
	bp = fj
	bq = fi
	br = 1
aL:
	if uint32(bq) < uint32(bp) {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cB < fE {
		goto aM
	}
	fF = 1
	fG = fE<<(uint(fF)%32) | fF
	m.StepsLeft = b - 1
	cC = Fn11164(m, Z, fG, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cD {
		goto aN
	}
	cE = cD
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cE + 1
	*(*int64)(unsafe.Add(a, uint32(cC+cE<<3))) = base.I64_extend_i32_u(bp) | base.I64_extend_i32_u(bq)<<32
w:
	kM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if kM <= br {
		goto v
	}
	cF = br << 3
	fI = br
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = *(*int32)(unsafe.Add(a, uint32(y)))
	fJ = kN + cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cG < fK {
		goto aQ
	}
	ob = *(*int64)(unsafe.Add(a, uint32(fJ)))
	fL = 1
	fM = fK<<(uint(fL)%32) | fL
	m.StepsLeft = b - 1
	cH = Fn11164(m, Z, fM, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cI {
		goto aR
	}
	cJ = cI
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cJ + 1
	*(*int64)(unsafe.Add(a, uint32(cH+cJ<<3))) = ob
aT:
	fO = fI + 1
	kR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if fO < kR {
		cF = cF + 8
		fI = fO
		goto aP
	}
v:
	ay = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = cK
	oc = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = kU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(c))) = oc
	aX = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aX == cK {
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if kV == 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if cL == 0 {
		goto c
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if kW == 0 {
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aX)))
	fQ = aX + 4
	if fP == fQ {
		goto c
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if kX == 0 {
		goto c
	}
	f = fP
	aa = aX
	fR = fQ
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if fT == 0 {
		goto r
	}
	jO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	fa = int64(uint64(jO) >> 32)
	bs = base.I32_wrap_i64(fa)
	fU = base.I32_wrap_i64(jO)
	fV = fS + 4
	B = fT
	fW = fV
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int64)(unsafe.Add(a, uint32(B)+16))
	jQ = int64(uint64(jP) >> 32)
	cM = base.I32_wrap_i64(jQ)
	if jQ == fa {
		goto aW
	}
	if bs < cM {
		goto x
	}
	aY = B
	ab = B
i:
	f2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if f2 != 0 {
		B = f2
		fW = ab
		goto aV
	}
	if fV == ab {
		goto r
	}
	jR = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	jS = int64(uint64(jR) >> 32)
	if jS == fa {
		goto aX
	}
	if bs <= base.I32_wrap_i64(jS) {
		goto j
	}
r:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if f8 != 0 {
		goto aY
	}
	cS = f
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cS != kY {
		cS = cT
		goto aZ
	}
	bE = cT
	bF = aa
y:
	gz = bF + 4
	if bE != gz {
		f = bE
		aa = bF
		fR = gz
		goto aU
	}
c:
	gA = cl + 1
	gB = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	if gA < lM {
		ff = gB
		cl = gA
		goto aJ
	}
	d = c
	av = Z
	O = aU
	P = fg
	goto d
aK:
	fk = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fl = 0
	w = fl
	aw = cn
	z = fj
	x = fi
	Q = fl
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	if w < ko {
		goto a1
	}
	fB = z
	fC = x
	fD = Q
a2:
	bp = fB
	bq = fC
	br = fD + 1
	goto aL
a1:
	kp = *(*int32)(unsafe.Add(a, uint32(fk)))
	jN = *(*int64)(unsafe.Add(a, uint32(kp+w<<3)))
	aV = base.I32_wrap_i64(int64(uint64(jN) >> 32))
	if uint32(aV) < uint32(z) {
		goto a3
	}
	co = base.I32_wrap_i64(jN)
	if uint32(x) < uint32(co) {
		goto a4
	}
	if uint32(co) <= uint32(z) {
		goto a5
	}
	aW = co - 1
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aV) < uint32(x) {
		goto a6
	}
	if ax < bn {
		goto a7
	}
	fw = 1
	fx = bn<<(uint(fw)%32) | fw
	m.StepsLeft = b - 1
	cx = Fn11164(m, Z, fx, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cy {
		goto a8
	}
	cz = cy
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cz + 1
	*(*int64)(unsafe.Add(a, uint32(cx+cz<<3))) = base.I64_extend_i32_u(z) | base.I64_extend_i32_u(aW)<<32
ba:
	bo = Q + 1
	cA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cA <= bo {
		goto bb
	}
	kG = *(*int32)(unsafe.Add(a, uint32(y)))
	fz = kG + bo<<3
	kH = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(fz)))
	I = w
	D = cA
	E = kI
	F = kH
	A = bo
a:
	if A < D {
		w = I
		aw = D
		z = E
		x = F
		Q = A
		goto a0
	}
	fB = E
	fC = F
	fD = A
	goto a2
a3:
	I = w + 1
	D = aw
	E = z
	F = x
	A = Q
	goto a
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cp < fm {
		goto bc
	}
	fn = 1
	fo = fm<<(uint(fn)%32) | fn
	m.StepsLeft = b - 1
	cq = Fn11164(m, Z, fo, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cr {
		goto bd
	}
	cs = cr
be:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cs + 1
	*(*int64)(unsafe.Add(a, uint32(cq+cs<<3))) = base.I64_extend_i32_u(z) | base.I64_extend_i32_u(x)<<32
bf:
	bl = Q + 1
	ct = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ct <= bl {
		goto bg
	}
	kt = *(*int32)(unsafe.Add(a, uint32(y)))
	fq = kt + bl<<3
	ku = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(fq)))
	I = w
	D = ct
	E = kv
	F = ku
	A = bl
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(kq+cp<<3))) = base.I64_extend_i32_u(z) | base.I64_extend_i32_u(x)<<32
	goto bf
bd:
	fp = cr << 3
	if fp != 0 {
		goto bh
	}
bi:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = ks
	goto be
bh:
	kr = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, cq, kr, fp)
	goto bi
bg:
	I = w
	D = ct
	E = 1114112
	F = x
	A = bl
	goto a
bj:
	fA = 1
	I = w + fA
	D = aw
	E = aV + fA
	F = x
	A = Q
	goto a
a5:
	if uint32(aV) < uint32(x) {
		goto bj
	}
	bm = Q + 1
	if !(aw <= bm) {
		kw = *(*int32)(unsafe.Add(a, uint32(y)))
		fr = kw + bm<<3
		kx = *(*int32)(unsafe.Add(a, uint32(fr)+4))
		ky = *(*int32)(unsafe.Add(a, uint32(fr)))
		I = w
		D = aw
		E = ky
		F = kx
		A = bm
		goto a
	}
	I = w
	D = aw
	E = 1114112
	F = x
	A = bm
	goto a
a6:
	if ax < bn {
		goto bk
	}
	fs = 1
	ft = bn<<(uint(fs)%32) | fs
	m.StepsLeft = b - 1
	cu = Fn11164(m, Z, ft, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cv {
		goto bl
	}
	cw = cv
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw + 1
	*(*int64)(unsafe.Add(a, uint32(cu+cw<<3))) = base.I64_extend_i32_u(z) | base.I64_extend_i32_u(aW)<<32
bn:
	fv = 1
	kC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	I = w + fv
	D = kC
	E = aV + fv
	F = x
	A = Q
	goto a
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax + 1
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(kz+ax<<3))) = base.I64_extend_i32_u(z) | base.I64_extend_i32_u(aW)<<32
	goto bn
bl:
	fu = cv << 3
	if fu != 0 {
		goto bo
	}
bp:
	kB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = kB
	goto bm
bo:
	kA = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, cu, kA, fu)
	goto bp
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax + 1
	kD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(kD+ax<<3))) = base.I64_extend_i32_u(z) | base.I64_extend_i32_u(aW)<<32
	goto ba
a8:
	fy = cy << 3
	if fy != 0 {
		goto bq
	}
br:
	kF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cz = kF
	goto a9
bq:
	kE = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, cx, kE, fy)
	goto br
bb:
	I = w
	D = cA
	E = 1114112
	F = aW
	A = bo
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(kJ+cB<<3))) = base.I64_extend_i32_u(bp) | base.I64_extend_i32_u(bq)<<32
	goto w
aN:
	fH = cD << 3
	if fH != 0 {
		goto bs
	}
bt:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = kL
	goto aO
bs:
	kK = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, cC, kK, fH)
	goto bt
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cG + 1
	kO = *(*int32)(unsafe.Add(a, uint32(c)))
	oa = *(*int64)(unsafe.Add(a, uint32(fJ)))
	*(*int64)(unsafe.Add(a, uint32(kO+cG<<3))) = oa
	goto aT
aR:
	fN = cI << 3
	if fN != 0 {
		goto bu
	}
bv:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = kQ
	goto aS
bu:
	kP = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, cH, kP, fN)
	goto bv
j:
	ga = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ga != 0 {
		goto bw
	}
	cV = f
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	kZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cV != kZ {
		cV = cW
		goto bx
	}
	cX = cW
by:
	k0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if f == k0 {
		goto bz
	}
bA:
	k1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = k1 - 1
	cY = *(*int32)(unsafe.Add(a, uint32(fR)))
	gc = *(*int32)(unsafe.Add(a, uint32(f)))
	if gc != 0 {
		goto bB
	}
	aZ = f
bC:
	gf = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if gf != 0 {
		c0 = aZ
		c1 = gf
		goto z
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	k = aZ
	bt = k2
	a0 = 0
	gh = 1
bD:
	k3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if k3 == k {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = a0
	k6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	a1 = cY
	c2 = k7
A:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if f != k {
		goto bF
	}
	c4 = a1
bG:
	c5 = 0
	if base.B2i32(c4 == c5)|base.B2i32(k8&1 == c5) == c5 {
		goto bH
	}
e:
	lL = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	bE = cX
	bF = lL
	goto y
x:
	aY = B + 4
	ab = fW
	goto i
bI:
	cN = base.I32_wrap_i64(jP)
	cO = fU
	fX = cM
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cN)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fY != fZ {
		goto bK
	}
	f0 = 4
	f1 = fX - 1
	if f1 != 0 {
		cN = cN + f0
		cO = cO + f0
		fX = f1
		goto bJ
	}
	aY = B
	ab = B
	goto i
aW:
	if 0 < cM {
		goto bI
	}
	aY = B
	ab = B
	goto i
bK:
	if uint32(fY) < uint32(fZ) {
		goto x
	}
	aY = B
	ab = B
	goto i
aX:
	if bs <= 0 {
		goto j
	}
	cP = base.I32_wrap_i64(jR)
	f3 = bs
	cQ = fU
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if f4 == f5 {
		goto bM
	}
	if uint32(f4) < uint32(f5) {
		goto r
	}
	goto j
bM:
	f6 = 4
	f7 = f3 - 1
	if f7 != 0 {
		cP = cP + f6
		f3 = f7
		cQ = cQ + f6
		goto bL
	}
	goto j
aY:
	cR = f8
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if f9 != 0 {
		cR = f9
		goto bN
	}
	bE = cR
	bF = aa
	goto y
bw:
	cU = ga
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cU)))
	if gb != 0 {
		cU = gb
		goto bO
	}
	cX = cU
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	goto bA
z:
	gg = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = gg
	k = c0
	bt = gg
	a0 = c1
	gh = 0
	goto bD
bB:
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if gd == 0 {
		c0 = f
		c1 = gc
		goto z
	}
	cZ = gd
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ge != 0 {
		cZ = ge
		goto bP
	}
	aZ = cZ
	goto bC
bE:
	*(*int32)(unsafe.Add(a, uint32(bt))) = a0
	if cY != k {
		k4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
		k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
		a1 = cY
		c2 = k5
		goto A
	}
	a1 = a0
	c2 = 0
	goto A
bF:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bu
	k9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if k9 == f {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = k
bR:
	gi = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = gi
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = k
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c3
	if c3 != 0 {
		goto bS
	}
bT:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(la)
	if a1 == f {
		goto bU
	}
	gj = a1
bV:
	c4 = gj
	goto bG
bQ:
	*(*int32)(unsafe.Add(a, uint32(bu))) = k
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = k
	goto bT
bU:
	gj = k
	goto bV
bH:
	if gh == 0 {
		lK = 1
		*(*uint8)(unsafe.Add(a, uint32(a0)+12)) = uint8(lK)
		goto e
	}
	ac = c4
	r = c2
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if lb != r {
		goto bX
	}
	if gk&1 == 0 {
		goto bY
	}
	dd = ac
	p = r
bZ:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if bA == 0 {
		goto B
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+12)))
	if lw == 1 {
		goto B
	}
	aD = p
C:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aD)+12)) = uint8(lF)
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(gu)+12)) = uint8(gv)
	lG = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*uint8)(unsafe.Add(a, uint32(lG)+12)) = uint8(gv)
	ai = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	dg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(ai))) = dg
	if dg != 0 {
		goto b0
	}
b1:
	bD = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bD
	lH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if lH == ai {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aE
b3:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aE
	goto e
D:
	gx = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(gx)))
	if dh == lI {
		goto b4
	}
	gy = 0
b5:
	lJ = *(*int32)(unsafe.Add(a, uint32(gx+gy)))
	ac = gw
	r = lJ
	goto bW
bX:
	if gk&1 == 0 {
		goto b6
	}
	c8 = ac
	l = r
b7:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c9 != 0 {
		goto b8
	}
b9:
	gn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if gn == 0 {
		goto E
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+12)))
	if lh == 1 {
		goto E
	}
	aA = l
F:
	gq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aA)+12)) = uint8(lp)
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(gq)+12)) = uint8(gr)
	lq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*uint8)(unsafe.Add(a, uint32(lq)+12)) = uint8(gr)
	af = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	db = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = db
	if db != 0 {
		goto ca
	}
cb:
	by = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = by
	lr = *(*int32)(unsafe.Add(a, uint32(by)))
	if lr == af {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aB
cd:
	*(*int32)(unsafe.Add(a, uint32(aB))) = af
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aB
	goto e
b6:
	lc = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(lc)
	ld = 0
	*(*uint8)(unsafe.Add(a, uint32(c6)+12)) = uint8(ld)
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = c7
	if c7 != 0 {
		goto ce
	}
cf:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bv
	le = *(*int32)(unsafe.Add(a, uint32(bv)))
	if le == ad {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = az
ch:
	*(*int32)(unsafe.Add(a, uint32(az))) = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = az
	gl = *(*int32)(unsafe.Add(a, uint32(r)))
	if ac == gl {
		goto ci
	}
	gm = ac
cj:
	lf = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	c8 = gm
	l = lf
	goto b7
ce:
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = ad
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(bv))) = az
	goto ch
ci:
	gm = r
	goto cj
ck:
	gp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if gp == 0 {
		goto G
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+12)))
	if ll == 1 {
		goto G
	}
	aA = l
	goto F
b8:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+12)))
	if lg != 1 {
		goto ck
	}
	goto b9
E:
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(li)
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c8 != bw {
		goto cl
	}
cm:
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+12)) = uint8(lk)
	goto e
cl:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+12)))
	if lj != 0 {
		gw = c8
		dh = bw
		goto D
	}
	goto cm
G:
	lm = 1
	*(*uint8)(unsafe.Add(a, uint32(c9)+12)) = uint8(lm)
	ln = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(ln)
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	da = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto cn
	}
co:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bx
	lo = *(*int32)(unsafe.Add(a, uint32(bx)))
	if lo == l {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ae
cq:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	aA = ae
	goto F
cn:
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = l
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae
	goto cq
ca:
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = af
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(by))) = aB
	goto cd
bY:
	ls = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(ls)
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(c6)+12)) = uint8(lt)
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	dc = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto cr
	}
cs:
	bz = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bz
	lu = *(*int32)(unsafe.Add(a, uint32(bz)))
	if lu == ag {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aC
cu:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aC
	gs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ac == gs {
		goto cv
	}
	gt = ac
cw:
	lv = *(*int32)(unsafe.Add(a, uint32(gs)))
	dd = gt
	p = lv
	goto bZ
cr:
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = ag
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(bz))) = aC
	goto cu
cv:
	gt = r
	goto cw
B:
	de = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if de != 0 {
		goto cx
	}
cy:
	ly = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(ly)
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+12)))
	if base.B2i32(lz == 1)&base.B2i32(dd != bB) != 0 {
		gw = dd
		dh = bB
		goto D
	}
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+12)) = uint8(lA)
	goto e
cz:
	if bA == 0 {
		goto H
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+12)))
	if lB == 1 {
		goto H
	}
	aD = p
	goto C
cx:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(de)+12)))
	if lx != 1 {
		goto cz
	}
	goto cy
H:
	lC = 1
	*(*uint8)(unsafe.Add(a, uint32(de)+12)) = uint8(lC)
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(lD)
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = df
	if df != 0 {
		goto cA
	}
cB:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bC
	lE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if lE == p {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ah
cD:
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ah
	aD = ah
	goto C
cA:
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = p
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(bC))) = ah
	goto cD
b0:
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = ai
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(bD))) = aE
	goto b3
b4:
	gy = 4
	goto b5
cE:
	mN = m.G0
	X = mN - 1056
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 8402548
	d9 = X + 32
	m.StepsLeft = b - 1
	Fn3720(m, d9, 8452071, X+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(X))) = d9
	mO = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, mO, 8631474, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = d9
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	mL = m.G0
	W = mL - 1056
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = 8398187
	d8 = W + 32
	m.StepsLeft = b - 1
	Fn3720(m, d8, 8452071, W+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(W))) = d8
	mM = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn973(m, mM, 8631474, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = d8
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	gD = gC
	gE = l1
	a2 = l2
	bG = Y
	gF = v
	di = 1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gD)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO+di<<2)))
	m.StepsLeft = b - 1
	dj = Fn4092(m, lP, gE, a2)
	a = m.M
	b = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	t = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	dl = dk & 536870911
	lR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = dl + lR
	if lQ < bH {
		goto cH
	}
cI:
	if dl == 0 {
		goto I
	}
	gL = 0
	if dl != 1 {
		goto cJ
	}
	gQ = gL
cK:
	gR = 3
	gS = gQ << (uint(gR) % 32)
	lX = *(*int32)(unsafe.Add(a, uint32(t)))
	lY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	of = *(*int64)(unsafe.Add(a, uint32(gS+gH)))
	*(*int64)(unsafe.Add(a, uint32(gS+(lX+lY<<(uint(gR)%32))))) = of
I:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bH
	dn = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	if dn == 0 {
		goto s
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if lZ == 0 {
		goto s
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if gT == 0 {
		goto cL
	}
	ds = dn
	G = gT
cM:
	gV = *(*int32)(unsafe.Add(a, uint32(ds)))
	gW = ds + 4
	if gV == gW {
		goto s
	}
	aj = G + 4
	bK = gV
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = bK + 16
	S = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if aj == l8 {
		bM = aj
		goto J
	}
	if S != 0 {
		goto cO
	}
	dv = aj
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dv == l9 {
		dv = dw
		goto cP
	}
	bL = dw
cQ:
	jT = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	jU = 32
	jV = int64(uint64(jT) >> (uint(jU) % 64))
	dx = base.I32_wrap_i64(jV)
	jW = *(*int64)(unsafe.Add(a, uint32(dt)))
	dy = base.I32_wrap_i64(jW)
	aT = int64(uint64(jW) >> (uint(jU) % 64))
	if aT == jV {
		goto cR
	}
	if dx <= base.I32_wrap_i64(aT) {
		goto k
	}
	bM = bL
J:
	if S != 0 {
		goto cS
	}
	dB = aj
cT:
	ma = *(*int32)(unsafe.Add(a, uint32(dB)))
	if ma != 0 {
		goto b
	}
	if S != 0 {
		goto cU
	}
	g3 = aj
cV:
	aG = dB
	a4 = g3
l:
	mb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(bN)+32))
	if uint32(mc) <= 27 {
		goto cW
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	dJ = (0-dI)&7 + dI
	dK = dJ + 28
	me = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if base.B2i32(uint32(me) < uint32(dK))|base.B2i32(uint32(dK) < uint32(dI)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dK
	if dJ != 0 {
		al = dJ
		goto cX
	}
K:
	m.StepsLeft = b - 1
	mf = Fn2611(m, bN, 28)
	a = m.M
	b = m.StepsLeft
	dL = mf
cY:
	if dL == 0 {
		goto cF
	}
	al = dL
cX:
	mg = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = mg
	oi = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = oi
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = al
	mh = *(*int32)(unsafe.Add(a, uint32(G)))
	hl = *(*int32)(unsafe.Add(a, uint32(mh)))
	if hl != 0 {
		goto cZ
	}
	a5 = al
c0:
	bP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mj = base.B2i32(bP == a5)
	*(*uint8)(unsafe.Add(a, uint32(a5)+12)) = uint8(mj)
	if bP == a5 {
		goto m
	}
	bQ = a5
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if mk != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if bR == e {
		goto c2
	}
	if bR == 0 {
		goto L
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+12)))
	if mt != 0 {
		goto L
	}
	hn = bR
c3:
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ho)
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(base.B2i32(bP == H))
	*(*uint8)(unsafe.Add(a, uint32(hn)+12)) = uint8(ho)
	if H != bP {
		bQ = H
		goto c1
	}
m:
	mA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = mA + 1
b:
	hq = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if hq != 0 {
		goto c4
	}
	dS = bK
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dS != mB {
		dS = dT
		goto c5
	}
	dU = dT
c6:
	if dU != gW {
		bK = dU
		goto cN
	}
s:
	hs = di + 1
	ht = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	mC = *(*int32)(unsafe.Add(a, uint32(ht)+8))
	if hs < mC {
		gD = ht
		di = hs
		goto cG
	}
	hu = gE
	hv = a2
	dV = bG
	hw = gF
	goto as
cH:
	m.StepsLeft = b - 1
	gI = Fn11164(m, a2, bH, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	gJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gJ <= 0 {
		goto M
	}
	gK = gJ << 3
	if gK == 0 {
		goto M
	}
	lS = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, gI, lS, gK)
M:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(t))) = gI
	goto cI
cJ:
	a3 = 0
	gM = gL
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int32)(unsafe.Add(a, uint32(t)))
	lU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gN = 3
	gO = a3 + gH
	od = *(*int64)(unsafe.Add(a, uint32(gO)))
	*(*int64)(unsafe.Add(a, uint32(lT+lU<<(uint(gN)%32)+a3))) = od
	lV = *(*int32)(unsafe.Add(a, uint32(t)))
	lW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gP = 8
	oe = *(*int64)(unsafe.Add(a, uint32(gO+gP)))
	*(*int64)(unsafe.Add(a, uint32(lV+lW<<(uint(gN)%32)+a3+gP))) = oe
	dm = gM + 2
	if dk&536870910 != dm {
		a3 = a3 + 16
		gM = dm
		goto c7
	}
	if dk&1 == 0 {
		goto I
	}
	gQ = dm
	goto cK
cL:
	bI = *(*int32)(unsafe.Add(a, uint32(a2)))
	l3 = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	if uint32(l3) <= 15 {
		goto c8
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto N
	}
	do = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	dp = (0-do)&7 + do
	dq = dp + 16
	l5 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if base.B2i32(uint32(l5) < uint32(dq))|base.B2i32(uint32(dq) < uint32(do)) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dq
	if dp != 0 {
		R = dp
		goto c9
	}
N:
	m.StepsLeft = b - 1
	l6 = Fn2611(m, bI, 16)
	a = m.M
	b = m.StepsLeft
	dr = l6
da:
	if dr == 0 {
		goto cE
	}
	R = dr
c9:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gU
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(R))) = R + 4
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = R
	l7 = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	ds = l7
	G = R
	goto cM
c8:
	m.StepsLeft = b - 1
	l4 = Fn2612(m, bI, 16)
	a = m.M
	b = m.StepsLeft
	dr = l4
	goto da
k:
	if S == 0 {
		aG = aj
		a4 = aj
		goto l
	}
	ak = base.I32_wrap_i64(aT)
	if ak <= 0 {
		goto db
	}
	T = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	j1 = int64(uint64(j0) >> 32)
	if j1 == aT {
		goto dc
	}
	hi = base.I32_wrap_i64(j1)
	if hi < ak {
		goto P
	}
	if hi <= ak {
		goto b
	}
dd:
	hj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hj != 0 {
		T = hj
		goto O
	}
	dH = T
de:
	aG = dH + 4
	a4 = dH
	goto l
cO:
	du = S
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if gX != 0 {
		du = gX
		goto df
	}
	bL = du
	goto cQ
cR:
	if dx <= 0 {
		goto k
	}
	dz = dy
	dA = base.I32_wrap_i64(jT)
	gY = dx
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if gZ == g0 {
		goto dh
	}
	if uint32(gZ) < uint32(g0) {
		bM = bL
		goto J
	}
	goto k
dh:
	g1 = 4
	g2 = gY - 1
	if g2 != 0 {
		dz = dz + g1
		dA = dA + g1
		gY = g2
		goto dg
	}
	goto k
cS:
	dB = bM + 4
	goto cT
cU:
	g3 = bM
	goto cV
db:
	og = *(*int64)(unsafe.Add(a, uint32(S)+16))
	jX = int64(uint64(og) >> 32)
	if aT == jX {
		goto b
	}
	aF = S
	jY = jX
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = base.I32_wrap_i64(jY)
	if ak <= g4 {
		goto dj
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if g6 == 0 {
		aG = aF
		a4 = aF
		goto l
	}
	dC = g6
dk:
	oh = *(*int64)(unsafe.Add(a, uint32(dC)+16))
	jZ = int64(uint64(oh) >> 32)
	if aT != jZ {
		aF = dC
		jY = jZ
		goto di
	}
	goto b
dj:
	if g4 <= ak {
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if g5 == 0 {
		dH = aF
		goto de
	}
	dC = g5
	goto dk
dl:
	aG = T
	a4 = T
	goto l
P:
	hk = *(*int32)(unsafe.Add(a, uint32(T)))
	if hk != 0 {
		T = hk
		goto O
	}
	goto dl
dc:
	g7 = base.I32_wrap_i64(j0)
	dD = dy
	dE = g7
	g8 = ak
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dD)))
	ha = *(*int32)(unsafe.Add(a, uint32(dE)))
	if g9 != ha {
		goto dn
	}
	hb = 4
	hc = g8 - 1
	if hc != 0 {
		dD = dD + hb
		dE = dE + hb
		g8 = hc
		goto dm
	}
do:
	dF = dy
	dG = g7
	hd = ak
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int32)(unsafe.Add(a, uint32(dG)))
	hf = *(*int32)(unsafe.Add(a, uint32(dF)))
	if he != hf {
		goto dq
	}
	hg = 4
	hh = hd - 1
	if hh != 0 {
		dF = dF + hg
		dG = dG + hg
		hd = hh
		goto dp
	}
	goto b
dn:
	if uint32(ha) <= uint32(g9) {
		goto do
	}
	goto P
dq:
	if uint32(hf) <= uint32(he) {
		goto b
	}
	goto dd
cW:
	m.StepsLeft = b - 1
	md = Fn2612(m, bN, 28)
	a = m.M
	b = m.StepsLeft
	dL = md
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(G))) = hl
	mi = *(*int32)(unsafe.Add(a, uint32(aG)))
	a5 = mi
	goto c0
dr:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K != bQ {
		goto ds
	}
	dP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	if dP != 0 {
		goto dt
	}
	a7 = H
du:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a7
	mv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if mv == e {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = K
dw:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	mw = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hp = K
	L = mw
dx:
	mx = 1
	*(*uint8)(unsafe.Add(a, uint32(hp)+12)) = uint8(mx)
	my = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(my)
	aI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = dQ
	if dQ != 0 {
		goto dy
	}
dz:
	bT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bT
	mz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if mz == L {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = aI
dB:
	*(*int32)(unsafe.Add(a, uint32(aI))) = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aI
	goto m
L:
	goto dr
c2:
	dM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if dM == 0 {
		goto dC
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+12)))
	if ml == 0 {
		hn = dM
		goto c3
	}
dC:
	mm = *(*int32)(unsafe.Add(a, uint32(e)))
	if mm == bQ {
		goto dD
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dN
	if dN != 0 {
		goto dE
	}
	a6 = H
dF:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a6
	mo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if mo == e {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = U
dH:
	*(*int32)(unsafe.Add(a, uint32(U))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	mp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hm = U
	J = mp
dI:
	mq = 1
	*(*uint8)(unsafe.Add(a, uint32(hm)+12)) = uint8(mq)
	mr = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+12)) = uint8(mr)
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	dO = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(J))) = dO
	if dO != 0 {
		goto dJ
	}
dK:
	bS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bS
	ms = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ms == J {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aH
dM:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aH
	goto m
dD:
	hm = e
	J = H
	goto dI
dE:
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = e
	mn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = mn
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(a6))) = U
	goto dH
dJ:
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = J
	goto dK
dL:
	*(*int32)(unsafe.Add(a, uint32(bS))) = aH
	goto dM
ds:
	hp = e
	L = H
	goto dx
dt:
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = e
	mu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = mu
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint32(a7))) = K
	goto dw
dy:
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = L
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(bT))) = aI
	goto dB
c4:
	dR = hq
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hr != 0 {
		dR = hr
		goto dN
	}
	dU = dR
	goto c6
au:
	hz = a8 + 1
	if bU != hz {
		hy = base.I32_wrap_i64(int64(uint64(j2) >> 32))
		dW = dW + 8
		a8 = hz
		goto at
	}
	goto q
az:
	i = V - 1
	goto aw
aA:
	if i < u {
		goto dO
	}
	hT = a9
dP:
	*(*int64)(unsafe.Add(a, uint32(hT+i<<3))) = fb
	bZ = u + 1
	goto u
dO:
	dZ = u - i
	d0 = dZ & 3
	if d0 != 0 {
		goto dQ
	}
	d2 = dZ
dR:
	if uint32(i-u) <= 4294967292 {
		goto dS
	}
dT:
	mJ = *(*int32)(unsafe.Add(a, uint32(h)))
	hT = mJ
	goto dP
dQ:
	hD = d0
	d1 = u << 3
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = *(*int32)(unsafe.Add(a, uint32(h)))
	hE = mE + d1
	hF = 8
	oj = *(*int64)(unsafe.Add(a, uint32(hE-hF)))
	*(*int64)(unsafe.Add(a, uint32(hE))) = oj
	hG = hD - 1
	if hG != 0 {
		hD = hG
		d1 = d1 - hF
		goto dU
	}
	d2 = dZ - d0
	goto dR
dS:
	hH = 3
	hI = d2 + 4
	aK = d2<<(uint(hH)%32) + i<<(uint(hH)%32) - 32
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = *(*int32)(unsafe.Add(a, uint32(h)))
	hJ = mF + aK
	hK = 32
	hL = 24
	ok = *(*int64)(unsafe.Add(a, uint32(hJ+hL)))
	*(*int64)(unsafe.Add(a, uint32(hJ+hK))) = ok
	mG = *(*int32)(unsafe.Add(a, uint32(h)))
	hM = mG + aK
	hN = 16
	ol = *(*int64)(unsafe.Add(a, uint32(hM+hN)))
	*(*int64)(unsafe.Add(a, uint32(hM+hL))) = ol
	mH = *(*int32)(unsafe.Add(a, uint32(h)))
	hO = mH + aK
	hP = 8
	om = *(*int64)(unsafe.Add(a, uint32(hO+hP)))
	*(*int64)(unsafe.Add(a, uint32(hO+hN))) = om
	mI = *(*int32)(unsafe.Add(a, uint32(h)))
	hQ = mI + aK
	on = *(*int64)(unsafe.Add(a, uint32(hQ)))
	*(*int64)(unsafe.Add(a, uint32(hQ+hP))) = on
	hR = 4
	hS = hI - hR
	if hR < hS {
		hI = hS
		aK = aK - hK
		goto dV
	}
	goto dT
aB:
	j4 = *(*int64)(unsafe.Add(a, uint32(d3)))
	hV = base.I32_wrap_i64(int64(uint64(j4) >> 32))
	if uint32(hV) < uint32(ba) {
		goto dW
	}
	hW = hV
dX:
	hX = base.I32_wrap_i64(j4)
	if uint32(bb) < uint32(hX) {
		goto dY
	}
	hY = hX
dZ:
	*(*int64)(unsafe.Add(a, uint32(d3))) = base.I64_extend_i32_u(hW)<<32 | base.I64_extend_i32_u(hY)
	bZ = u
	goto u
dW:
	hW = ba
	goto dX
dY:
	hY = bb
	goto dZ
aC:
	h0 = hZ
	goto aD
aE:
	h2 = bb
	goto aF
aG:
	if bd&1 != 0 {
		goto d0
	}
	d5 = bd
d1:
	if u == i+1 {
		goto h
	}
	h7 = d5 << 3
	h8 = 0
	if h8 < V {
		goto d2
	}
	h9 = h8
d3:
	bV = h7 + h9<<3
	bW = h7 + bc - 8
	ia = d5 + 2
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	op = *(*int64)(unsafe.Add(a, uint32(bW+ib)))
	*(*int64)(unsafe.Add(a, uint32(ib+bV))) = op
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	id = 8
	oq = *(*int64)(unsafe.Add(a, uint32(bW+ic-id)))
	*(*int64)(unsafe.Add(a, uint32(ic+bV-id))) = oq
	ie = 16
	ig = 2
	ih = ia - ig
	if ig < ih {
		bV = bV - ie
		bW = bW - ie
		ia = ih
		goto d4
	}
	goto h
d0:
	h3 = bd - 1
	h4 = 3
	h5 = h3 << (uint(h4) % 32)
	h6 = *(*int32)(unsafe.Add(a, uint32(h)))
	oo = *(*int64)(unsafe.Add(a, uint32(h6+bc+h5)))
	*(*int64)(unsafe.Add(a, uint32(h5+(h6+d4<<(uint(h4)%32))))) = oo
	d5 = h3
	goto d1
d2:
	h9 = V
	goto d3
aH:
	ij = 0
	if ij < V {
		goto d5
	}
	ik = ij
d6:
	il = ii
	bX = ik<<3 + 16
	bY = bc
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	in = 8
	or = *(*int64)(unsafe.Add(a, uint32(im+bY)))
	*(*int64)(unsafe.Add(a, uint32(im+bX-in))) = or
	io = *(*int32)(unsafe.Add(a, uint32(h)))
	os = *(*int64)(unsafe.Add(a, uint32(io+bY+in)))
	*(*int64)(unsafe.Add(a, uint32(io+bX))) = os
	ip = 16
	d6 = il + 2
	if bd&-2 != d6 {
		il = d6
		bX = bX + ip
		bY = bY + ip
		goto d7
	}
	if bd&1 == 0 {
		goto h
	}
	iq = d6
	goto aI
d5:
	ik = V
	goto d6
am:
	iD = b3 + 1
	if iD < ee {
		b2 = b2 + 8
		b3 = iD
		goto al
	}
	goto p
an:
	if uint32(eh) < uint32(eg) {
		goto d8
	}
	bf = eg
d9:
	if uint32(ef) < uint32(ei) {
		goto ea
	}
	ej = ef
eb:
	ek = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ek < iE {
		goto ec
	}
	iF = 1
	iG = iE<<(uint(iF)%32) | iF
	m.StepsLeft = b - 1
	el = Fn11164(m, ea, iG, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < em {
		goto ed
	}
	en = em
ee:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = iG
	*(*int32)(unsafe.Add(a, uint32(j))) = el
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = en + 1
	*(*int64)(unsafe.Add(a, uint32(el+en<<3))) = base.I64_extend_i32_u(ej) | base.I64_extend_i32_u(bf)<<32
ef:
	mY = *(*int32)(unsafe.Add(a, uint32(b0)))
	iI = *(*int32)(unsafe.Add(a, uint32(mY+b2)))
	mZ = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	eo = base.B2i32(iI == bf) + b3
	ep = mZ
	iJ = base.B2i32(bf != iI)
	goto ao
d8:
	bf = eh
	goto d9
ea:
	ej = ei
	goto eb
ec:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ek + 1
	mV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(mV+ek<<3))) = base.I64_extend_i32_u(ej) | base.I64_extend_i32_u(bf)<<32
	goto ef
ed:
	iH = em << 3
	if iH != 0 {
		goto eg
	}
eh:
	mX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	en = mX
	goto ee
eg:
	mW = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, el, mW, iH)
	goto eh
ei:
	iM = *(*int32)(unsafe.Add(a, uint32(N)))
	iN = N + 4
	if iM == iN {
		goto g
	}
	g = iM
	am = N
	iO = iN
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	if iQ == 0 {
		goto n
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	fc = int64(uint64(j5) >> 32)
	b4 = base.I32_wrap_i64(fc)
	iR = base.I32_wrap_i64(j5)
	iS = iP + 4
	C = iQ
	iT = iS
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	j7 = int64(uint64(j6) >> 32)
	er = base.I32_wrap_i64(j7)
	if j7 == fc {
		goto el
	}
	if b4 < er {
		goto Q
	}
	bg = C
	an = C
o:
	iZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if iZ != 0 {
		C = iZ
		iT = an
		goto ek
	}
	if iS == an {
		goto n
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	j9 = int64(uint64(j8) >> 32)
	if j9 == fc {
		goto em
	}
	if base.I32_wrap_i64(j9) < b4 {
		goto n
	}
t:
	i5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if i5 != 0 {
		goto en
	}
	ex = g
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ex != m5 {
		ex = ey
		goto eo
	}
	cg = ey
	ch = am
R:
	jv = ch + 4
	if cg != jv {
		g = cg
		am = ch
		iO = jv
		goto ej
	}
	goto g
ap:
	m4 = *(*int32)(unsafe.Add(a, uint32(iK)+12))
	if m4 != 0 {
		goto ei
	}
	goto aq
n:
	i7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if i7 != 0 {
		goto ep
	}
	eA = g
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if eA != m6 {
		eA = eB
		goto eq
	}
	eC = eB
er:
	m7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if g == m7 {
		goto es
	}
et:
	m8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = m8 - 1
	eD = *(*int32)(unsafe.Add(a, uint32(iO)))
	i9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if i9 != 0 {
		goto eu
	}
	bh = g
ev:
	jc = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if jc != 0 {
		eF = bh
		eG = jc
		goto S
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	n = bh
	b5 = m9
	bi = 0
	je = 1
ew:
	na = *(*int32)(unsafe.Add(a, uint32(b5)))
	if na == n {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = bi
	nd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	bj = eD
	eH = ne
T:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if g != n {
		goto ey
	}
	eJ = bj
ez:
	eK = 0
	if base.B2i32(eJ == eK)|base.B2i32(nf&1 == eK) == eK {
		goto eA
	}
f:
	nS = *(*int32)(unsafe.Add(a, uint32(be)+8))
	cg = eC
	ch = nS
	goto R
Q:
	bg = C + 4
	an = iT
	goto o
eB:
	es = base.I32_wrap_i64(j6)
	et = iR
	iU = er
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(es)))
	iW = *(*int32)(unsafe.Add(a, uint32(et)))
	if iV != iW {
		goto eD
	}
	iX = 4
	iY = iU - 1
	if iY != 0 {
		es = es + iX
		et = et + iX
		iU = iY
		goto eC
	}
	bg = C
	an = C
	goto o
el:
	if 0 < er {
		goto eB
	}
	bg = C
	an = C
	goto o
eD:
	if uint32(iV) < uint32(iW) {
		goto Q
	}
	bg = C
	an = C
	goto o
em:
	if b4 <= 0 {
		goto t
	}
	eu = base.I32_wrap_i64(j8)
	i0 = b4
	ev = iR
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ev)))
	i2 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if i1 == i2 {
		goto eF
	}
	if uint32(i2) <= uint32(i1) {
		goto t
	}
	goto n
eF:
	i3 = 4
	i4 = i0 - 1
	if i4 != 0 {
		eu = eu + i3
		i0 = i4
		ev = ev + i3
		goto eE
	}
	goto t
en:
	ew = i5
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if i6 != 0 {
		ew = i6
		goto eG
	}
	cg = ew
	ch = am
	goto R
ep:
	ez = i7
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if i8 != 0 {
		ez = i8
		goto eH
	}
	eC = ez
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(am))) = eC
	goto et
S:
	jd = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = jd
	n = eF
	b5 = jd
	bi = eG
	je = 0
	goto ew
eu:
	ja = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ja == 0 {
		eF = g
		eG = i9
		goto S
	}
	eE = ja
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = *(*int32)(unsafe.Add(a, uint32(eE)))
	if jb != 0 {
		eE = jb
		goto eI
	}
	bh = eE
	goto ev
ex:
	*(*int32)(unsafe.Add(a, uint32(b5))) = bi
	if eD != n {
		nb = *(*int32)(unsafe.Add(a, uint32(n)+8))
		nc = *(*int32)(unsafe.Add(a, uint32(nb)+4))
		bj = eD
		eH = nc
		goto T
	}
	bj = bi
	eH = 0
	goto T
ey:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b6
	ng = *(*int32)(unsafe.Add(a, uint32(b6)))
	if ng == g {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = n
eK:
	jf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(n))) = jf
	*(*int32)(unsafe.Add(a, uint32(jf)+8)) = n
	eI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eI
	if eI != 0 {
		goto eL
	}
eM:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(nh)
	if bj == g {
		goto eN
	}
	jg = bj
eO:
	eJ = jg
	goto ez
eJ:
	*(*int32)(unsafe.Add(a, uint32(b6))) = n
	goto eK
eL:
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = n
	goto eM
eN:
	jg = n
	goto eO
eA:
	if je == 0 {
		nR = 1
		*(*uint8)(unsafe.Add(a, uint32(bi)+12)) = uint8(nR)
		goto f
	}
	ao = eJ
	s = eH
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	eL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(eL)))
	if ni != s {
		goto eQ
	}
	if jh&1 == 0 {
		goto eR
	}
	eS = ao
	q = s
eS:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if cc == 0 {
		goto U
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+12)))
	if nD == 1 {
		goto U
	}
	aQ = q
V:
	jq = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+12)) = uint8(nM)
	jr = 1
	*(*uint8)(unsafe.Add(a, uint32(jq)+12)) = uint8(jr)
	nN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*uint8)(unsafe.Add(a, uint32(nN)+12)) = uint8(jr)
	au = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(au)))
	eV = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(au))) = eV
	if eV != 0 {
		goto eT
	}
eU:
	cf = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = cf
	nO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if nO == au {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = aR
eW:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = aR
	goto f
W:
	jt = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(jt)))
	if eW == nP {
		goto eX
	}
	ju = 0
eY:
	nQ = *(*int32)(unsafe.Add(a, uint32(jt+ju)))
	ao = js
	s = nQ
	goto eP
eQ:
	if jh&1 == 0 {
		goto eZ
	}
	eN = ao
	o = s
e0:
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if eO != 0 {
		goto e1
	}
e2:
	jk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if jk == 0 {
		goto X
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+12)))
	if no == 1 {
		goto X
	}
	aN = o
Y:
	jm = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aN)+12)) = uint8(nw)
	jn = 1
	*(*uint8)(unsafe.Add(a, uint32(jm)+12)) = uint8(jn)
	nx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*uint8)(unsafe.Add(a, uint32(nx)+12)) = uint8(jn)
	ar = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = eQ
	if eQ != 0 {
		goto e3
	}
e4:
	ca = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ca
	ny = *(*int32)(unsafe.Add(a, uint32(ca)))
	if ny == ar {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = aO
e6:
	*(*int32)(unsafe.Add(a, uint32(aO))) = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aO
	goto f
eZ:
	nj = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(nj)
	nk = 0
	*(*uint8)(unsafe.Add(a, uint32(eL)+12)) = uint8(nk)
	ap = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = eM
	if eM != 0 {
		goto e7
	}
e8:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = b7
	nl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if nl == ap {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aM
fa:
	*(*int32)(unsafe.Add(a, uint32(aM))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aM
	ji = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao == ji {
		goto fb
	}
	jj = ao
fc:
	nm = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	eN = jj
	o = nm
	goto e0
e7:
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = ap
	goto e8
e9:
	*(*int32)(unsafe.Add(a, uint32(b7))) = aM
	goto fa
fb:
	jj = s
	goto fc
fd:
	jl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if jl == 0 {
		goto Z
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+12)))
	if ns == 1 {
		goto Z
	}
	aN = o
	goto Y
e1:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+12)))
	if nn != 1 {
		goto fd
	}
	goto e2
X:
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(np)
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if eN != b8 {
		goto fe
	}
ff:
	nr = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+12)) = uint8(nr)
	goto f
fe:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+12)))
	if nq != 0 {
		js = eN
		eW = b8
		goto W
	}
	goto ff
Z:
	nt = 1
	*(*uint8)(unsafe.Add(a, uint32(eO)+12)) = uint8(nt)
	nu = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(nu)
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	eP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		goto fg
	}
fh:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = b9
	nv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if nv == o {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aq
fj:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	aN = aq
	goto Y
fg:
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = o
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(b9))) = aq
	goto fj
e3:
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = ar
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(ca))) = aO
	goto e6
eR:
	nz = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(nz)
	nA = 0
	*(*uint8)(unsafe.Add(a, uint32(eL)+12)) = uint8(nA)
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(as)))
	eR = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(as))) = eR
	if eR != 0 {
		goto fk
	}
fl:
	cb = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cb
	nB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if nB == as {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = aP
fn:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aP
	jo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ao == jo {
		goto fo
	}
	jp = ao
fp:
	nC = *(*int32)(unsafe.Add(a, uint32(jo)))
	eS = jp
	q = nC
	goto eS
fk:
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = as
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(cb))) = aP
	goto fn
fo:
	jp = s
	goto fp
U:
	eT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eT != 0 {
		goto fq
	}
fr:
	nF = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(nF)
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+12)))
	if base.B2i32(nG == 1)&base.B2i32(eS != cd) != 0 {
		js = eS
		eW = cd
		goto W
	}
	nH = 1
	*(*uint8)(unsafe.Add(a, uint32(cd)+12)) = uint8(nH)
	goto f
fs:
	if cc == 0 {
		goto aa
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+12)))
	if nI == 1 {
		goto aa
	}
	aQ = q
	goto V
fq:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+12)))
	if nE != 1 {
		goto fs
	}
	goto fr
aa:
	nJ = 1
	*(*uint8)(unsafe.Add(a, uint32(eT)+12)) = uint8(nJ)
	nK = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(nK)
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eU
	if eU != 0 {
		goto ft
	}
fu:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ce
	nL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if nL == q {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = at
fw:
	*(*int32)(unsafe.Add(a, uint32(at))) = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = at
	aQ = at
	goto V
ft:
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = q
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(ce))) = at
	goto fw
eT:
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = au
	goto eU
eV:
	*(*int32)(unsafe.Add(a, uint32(cf))) = aR
	goto eW
eX:
	ju = 4
	goto eY
ah:
	eX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ci = 0
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if eY <= ci {
		cj = ci
		bk = ci
		goto ab
	}
	jy = *(*int32)(unsafe.Add(a, uint32(eX)))
	nV = *(*int32)(unsafe.Add(a, uint32(jy)))
	if nV != 0 {
		cj = ci
		bk = 0
		goto ab
	}
	nW = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	jz = 1
	cj = nW + jz
	bk = jz
ab:
	if bk < eY {
		goto fx
	}
	ck = cj
fy:
	if uint32(ck) <= 1114110 {
		goto fz
	}
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = e9
	ov = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = n6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e9
	*(*int64)(unsafe.Add(a, uint32(d))) = ov
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(e9)
	goto ai
fx:
	eZ = cj
	e0 = bk << 3
	jA = eY - bk
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = *(*int32)(unsafe.Add(a, uint32(eX)))
	ka = *(*int64)(unsafe.Add(a, uint32(nX+e0)))
	jB = base.I32_wrap_i64(ka) - 1
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e1 < jC {
		goto fB
	}
	jD = 1
	jE = jC<<(uint(jD)%32) | jD
	m.StepsLeft = b - 1
	e2 = Fn4037(m, av, jE)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < e3 {
		goto fC
	}
	e4 = e3
fD:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = jE
	*(*int32)(unsafe.Add(a, uint32(d))) = e2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e4 + 1
	*(*int64)(unsafe.Add(a, uint32(e2+e4<<3))) = base.I64_extend_i32_u(eZ) | base.I64_extend_i32_u(jB)<<32
fE:
	jG = 1
	jH = base.I32_wrap_i64(int64(uint64(ka)>>32)) + jG
	jI = jA - jG
	if jI != 0 {
		eZ = jH
		e0 = e0 + 8
		jA = jI
		goto fA
	}
	ck = jH
	goto fy
fB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e1 + 1
	nY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(nY+e1<<3))) = base.I64_extend_i32_u(eZ) | base.I64_extend_i32_u(jB)<<32
	goto fE
fC:
	jF = e3 << 3
	if jF != 0 {
		goto fF
	}
fG:
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e4 = n0
	goto fD
fF:
	nZ = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, e2, nZ, jF)
	goto fG
fz:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e5 < jJ {
		goto fH
	}
	jK = 1
	jL = jJ<<(uint(jK)%32) | jK
	m.StepsLeft = b - 1
	e6 = Fn4037(m, av, jL)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < e7 {
		goto fI
	}
	e8 = e7
fJ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = jL
	*(*int32)(unsafe.Add(a, uint32(d))) = e6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e8 + 1
	*(*int64)(unsafe.Add(a, uint32(e6+e8<<3))) = base.I64_extend_i32_u(ck) | 4785070309113856
	goto ac
fH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e5 + 1
	n1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n1+e5<<3))) = base.I64_extend_i32_u(ck) | 4785070309113856
	goto ac
fI:
	jM = e7 << 3
	if jM != 0 {
		goto fK
	}
fL:
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e8 = n3
	goto fJ
fK:
	n2 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, e6, n2, jM)
	goto fL
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var hI, b, l, hJ, hK, cG, cH, hL, hM, n, aZ, hN, hO, a0, hP, hQ int32
	var hR, am, cI, hS, cJ, hT, hU, hV, cK, hW, hX, hY, hZ, f, cL, K int32
	var cM, h0, h1, a1, h2, h3, h4, h5, a2, h6, h7, cN, cO, h8, h9, ia int32
	var cP, cQ, cR, ib, ic, id, ie, ig, ih, L, cS, a3, ii, cT, cU, a4 int32
	var ij, ik, il, im, N, in, cV, cW, a5, a6, io, ip, q, iq, cX, ir int32
	var r, O, is, cY, cZ, c0, it, c1, c2, c3, iu, c4, c5, c6, c7, iv int32
	var iw, c8, c9, a7, ix, iy, iz, da, iA, iB, iC, db, dc, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, dd, a8, de, a9, iN, an, s, iO, df int32
	var t, ao, iP, dg, dh, ba, iQ, di, dj, iR, dk, dl, bb, iS, dm, dn int32
	var P, do, dp, Q, dq, iT, iU, iV, iW, dr, ds, iX, dt, du, iY, o int32
	var iZ, i0, i1, i2, i3, i4, dv, R, i5, dw, dx, dy, dz, i6, dA, h int32
	var dB, ap, aq, bc, i7, dC, C, dD, i8, i9, dE, dF, ja, bd, dG, D int32
	var be, jb, e, dH, dI, dJ, ar, dK, dL, bf, jc, jd, dM, dN, bg, bh int32
	var bi, dO, dP, je, bj, S, bk, dQ, as, dR, dS, bl, jf, jg, dT, dU int32
	var jh, ji, dV, jj, jk, at, bm, dW, dX, jl, dY, jm, jn, dZ, d0, d1 int32
	var jo, d2, d3, au, d4, d5, d6, d7, d8, bn, d9, bo, ea, eb, ec, bp int32
	var ed, jp, bq, ee, br, jq, ef, jr, eg, js, jt, eh, ei, ju, bs, ej int32
	var ek, el, jv, em, en, eo, jw, ep, eq, av, er, es, et, eu, ev, bt int32
	var ew, bu, ex, ey, ez, bv, eA, jx, bw, eB, jy, T, jz, jA, jB, jC int32
	var eC, eD, p, aw, eE, jD, eF, jE, jF, jG, eG, jH, eH, eI, U, jI int32
	var d, jJ, jK, eJ, jL, eK, jM, jN, jO, eL, jP, jQ, eM, eN, jR, eO int32
	var jS, eP, V, E, jT, jU, jV, jW, eQ, jX, F, eR, jY, eS, jZ, j0 int32
	var eT, j1, j2, j3, j4, eU, eV, eW, j5, eX, j6, j7, j8, eY, j9, ka int32
	var kb, eZ, kc, ax, e0, bx, by, bz, kd, W, e1, e2, e3, bA, u, e4 int32
	var ke, kf, e5, e6, kg, bB, e7, ay, e8, e9, bC, bD, fa, kh, fb, fc int32
	var fd, fe, ff, bE, fg, bF, fh, bG, fi, fj, ki, fk, fl, fm, bH, fn int32
	var X, Y, kj, kk, fo, fp, v, fq, Z, kl, km, kn, bI, fr, ko, bJ int32
	var bK, kp, fs, ft, kq, fu, fv, fw, bL, fx, fy, kr, ks, i, bM, kt int32
	var fz, ku, kv, fA, fB, kw, kx, az, ky, aA, bN, bO, fC, fD, fE, kz int32
	var aa, fF, fG, fH, bP, w, fI, kA, kB, fJ, fK, kC, bQ, fL, aB, fM int32
	var fN, bR, bS, fO, kD, fP, fQ, fR, fS, fT, bT, fU, bU, fV, bV, fW int32
	var fX, kE, fY, fZ, f0, bW, f1, ab, ac, kF, kG, bX, aC, aD, kH, aE int32
	var bY, bZ, b0, b1, b2, kI, ad, f2, f3, f4, b3, x, f5, kJ, kK, f6 int32
	var f7, kL, b4, f8, aF, f9, ga, b5, b6, gb, kM, gc, gd, ge, gf, gg int32
	var b7, gh, b8, gi, b9, gj, gk, kN, gl, gm, gn, ca, gp, ae, af, kO int32
	var gq, gr, cb, gs, gt, kP, kQ, j, cc, kR, gu, kS, kT, gv, gw, kU int32
	var kV, aG, kW, aH, cd, ce, gx, gy, gz, kX, ag, gA, gB, gC, cf, y int32
	var gD, kY, kZ, gE, gF, k0, cg, gG, aI, gH, gI, ch, ci, gJ, k1, gK int32
	var gL, gM, gN, gO, cj, gP, ck, gQ, cl, gR, gS, k2, gT, gU, gV, cm int32
	var gW, ah, ai, k3, k4, G, gX, H, k5, gY, cn, co, gZ, k6, aj, g0 int32
	var k7, k8, k9, la, lb, aJ, cp, lc, ld, aK, aL, cq, le, aM, cr, g1 int32
	var g2, z, g3, ak, lf, lg, lh, cs, g4, li, ct, cu, lj, g5, g6, lk int32
	var g7, g8, ll, aN, lm, ln, aO, lo, lp, aP, lq, lr, aQ, ls, lt, aR int32
	var lu, lv, aS, lw, lx, aT, ly, g9, ha, A, hb, al, lz, lA, lB, cv int32
	var hc, lC, cw, cx, lD, hd, he, lE, hf, hg, g, lF, lG, lH, lI, hh int32
	var lJ, lK, hi, aU, lL, lM, hj, I, lN, lO, hk, hl, J, lP, lQ, hm int32
	var cy, lR, lS, lT, lU, cz, B, lV, lW, lX, lY, hn, aV, lZ, l4 int32
	var l5, l6, l7, ho, hp, hq, hr, hs, l8, cA, ht, hu, hv, l9, hw, ma int64
	var k, hx, hy, cB, hz, hA, cC, hB, hC, mb, hD, hE, mc, md, me, cD int64
	var cE, mf, mg, aW, aX, mh, cF, hF, aY, hG, hH int64
	_, _ = ky, kW
	hI = m.G0
	b = hI - 544
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = l3
	l = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(l2)))
	cG = *(*int32)(unsafe.Add(a, uint32(hK+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cG
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 440
	if cG == 0 {
		goto N
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l2)))
	l5 = *(*int64)(unsafe.Add(a, uint32(hL+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+436)) = uint32(l5)
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 428
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 440
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 408
	n = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = hM
	aZ = 0
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[2])))
	a0 = b + 416
	m.StepsLeft = c - 1
	hP = Fn5083(m, l1, b+448, hO+1412, a0)
	a = m.M
	c = m.StepsLeft
	if hP == aZ {
		cz = aZ
		B = b
		goto k
	}
	l6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+420)))
	if l6<<32 == -523986010112 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = -523986010112
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hY
	l7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+436)))
	ho = -498216206336
	hp = l7 | ho
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 392
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+448)))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	if hq == 0 {
		goto P
	}
	hr = hq | ho
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hr
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 376
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 476
	hs = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 25362028
	f = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hp
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+464)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b + 504
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hZ
	K = b + 456
	cM = b + 400
	h0 = *(*int32)(unsafe.Add(a, uint32(K)))
	l8 = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(h0-16))) = l8
	h1 = *(*int32)(unsafe.Add(a, uint32(K)))
	cA = *(*int64)(unsafe.Add(a, uint32(b+272)))
	*(*int64)(unsafe.Add(a, uint32(h1-8))) = cA
	if cA&-4294967296 != -498216206336 {
		goto l
	}
	a1 = base.I32_wrap_i64(cA)
	h2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+6)))
	if h5&2 == 0 {
		goto l
	}
	ht = *(*int64)(unsafe.Add(a, uint32(a0)))
	if ht&-4294967296 != -498216206336 {
		goto c
	}
	a2 = base.I32_wrap_i64(ht)
	h6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	cN = *(*int32)(unsafe.Add(a, uint32(h7)))
	if base.B2i32(cN != 25515568)&base.B2i32(cN != 25515592) != 0 {
		goto c
	}
	hu = *(*int64)(unsafe.Add(a, uint32(a2+16)))
	if hu&96 != 0 {
		goto c
	}
	cO = base.I32_wrap_i64(hu)
	if cO&128|base.B2i32(cO&7 == 6) != 0 {
		goto c
	}
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(a2+32))))
	if hv == 0 {
		goto c
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(hv))+8)))
	if h8&14 == 0 {
		goto l
	}
c:
	h9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ia = *(*int32)(unsafe.Add(a, uint32(a1+56)))
	cP = *(*int32)(unsafe.Add(a, uint32(ia)+840))
	if cP != 0 {
		goto R
	}
	cQ = a1
S:
	*(*int64)(unsafe.Add(a, uint32(h9-8))) = base.I64_extend_i32_u(cQ) | -498216206336
l:
	m.StepsLeft = c - 1
	cR = Fn5155(m, l1, K, 0, cL)
	a = m.M
	c = m.StepsLeft
	if cR != 0 {
		goto T
	}
U:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+476))
	id = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
	ie = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	if cR == 0 {
		cy = aZ
		goto m
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 460
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 25358704
	L = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = L
	cS = b + 484
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ih
	hw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if hw&-4294967296 != -498216206336 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l
	cT = base.I32_wrap_i64(hw)
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cU
	if cT == 0 {
		hl = cU
		goto t
	}
	a4 = b + 336
	m.StepsLeft = c - 1
	ij = Fn1138(m, l1, a4, b+40)
	a = m.M
	c = m.StepsLeft
	if ij == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -523986010112
	im = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = im
	N = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	in = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = in
	ma = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if ma == 0 {
		goto X
	}
	cV = b + 208
	cW = b + 272
	a5 = b + 148
	a6 = 1
	k = 0
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
	io = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = io
	if uint64(k) <= 2147483647 {
		goto Z
	}
	ip = m.G0
	q = ip - 48
	m.G0 = q
	if uint64(k) <= 4294967295 {
		goto aa
	}
	cX = q + 16
	if 10000000000 <= uint64(k) {
		goto ab
	}
	cB = k
	r = cX
ac:
	hz = 100000000
	hA = base.I64_div_u_s(cB, hz)
	O = 1
	is = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(hA)<<(uint(O)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(is)
	cY = base.I32_wrap_i64(cB - hA*hz)
	cZ = 1000000
	c0 = base.I32_div_u_s(cY, cZ)
	it = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<(uint(O)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(it)
	c1 = cY - c0*cZ
	c2 = 10000
	c3 = base.I32_div_u_s(c1, c2)
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(c3<<(uint(O)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(iu)
	c4 = c1 - c3*c2
	c5 = 65535
	c6 = 100
	c7 = base.I32_div_u_s(c4&c5, c6)
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<(uint(O)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(iv)
	iw = int32(*(*uint16)(unsafe.Add(a, uint32((c4-c7*c6)&c5<<(uint(O)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(iw)
	c8 = r + 10
ad:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	c9 = q + 16
	m.StepsLeft = c - 1
	a7 = Fn6707(m, l1, c9, c8-c9, q+8)
	a = m.M
	c = m.StepsLeft
	if a7 != 0 {
		goto ae
	}
af:
	m.G0 = q + 48
	if a7 != 0 {
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iy
	o = 0
b:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4
	dv = 0
	if o == dv {
		J = dv
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if uint32(R) < 536870913 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8601925
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lZ = *(*int32)(unsafe.Add(a, uint32(aV)+440))
	l4 = *(*int32)(unsafe.Add(a, uint32(aV)+444))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4
	m.G0 = aV + 544
	m.StepsLeft = c
	return hn
N:
	cH = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, cH, 1)
	a = m.M
	c = m.StepsLeft
	hn = cH
	aV = b
	goto v
k:
	lV = *(*int32)(unsafe.Add(a, uint32(B)+408))
	lW = *(*int32)(unsafe.Add(a, uint32(B)+412))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(B)+428))
	lY = *(*int32)(unsafe.Add(a, uint32(B)+432))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lY
	hn = cz
	aV = B
	goto v
O:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 484
	hR = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = l
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 27
	cI = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 240518168576
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+531)) = am
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = b + 456
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hS
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = am
	m.StepsLeft = c - 1
	hT = Fn6680(m, cJ, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cI
	hU = *(*int32)(unsafe.Add(a, uint32(b)+484))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV
	cK = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cK != 0 {
		goto ah
	}
ai:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+456))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX
	cz = hT
	B = b
	goto k
ah:
	m.StepsLeft = c - 1
	Fn1062(m, cK)
	a = m.M
	c = m.StepsLeft
	goto ai
P:
	hr = -532575944704
	goto Q
R:
	cQ = cP
	goto S
T:
	ib = *(*int32)(unsafe.Add(a, uint32(K)))
	l9 = *(*int64)(unsafe.Add(a, uint32(ib-16)))
	*(*int64)(unsafe.Add(a, uint32(cM))) = l9
	goto U
m:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+376))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lU
	cz = cy
	B = b
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 25358724
	lP = *(*int32)(unsafe.Add(a, uint32(b)+460))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lQ
	hm = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if hm == cS {
		cy = J
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, hm)
	a = m.M
	c = m.StepsLeft
	cy = J
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(l))) = hl
	J = 0
	goto d
V:
	m.StepsLeft = c - 1
	a3 = Fn6416(m, l1, 0, cM, 25355324)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		goto aj
	}
ak:
	ii = *(*int32)(unsafe.Add(a, uint32(l)))
	hl = ii
	goto t
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	m.StepsLeft = c - 1
	Fn11038(m, l1, 58, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, a3)
	a = m.M
	c = m.StepsLeft
	goto ak
W:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+328))
	il = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(ik))) = il
	J = 0
	goto d
X:
	o = 1
	goto b
al:
	o = du
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	iz = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iz
	da = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = base.I64_extend_i32_u(da) | -498216206336
	iA = *(*int32)(unsafe.Add(a, uint32(da)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	db = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	if db != 0 {
		goto am
	}
an:
	m.StepsLeft = c - 1
	iD = Fn6978(m, l1, a4, cW, a5, cV)
	a = m.M
	c = m.StepsLeft
	iE = *(*int32)(unsafe.Add(a, uint32(b)+264))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	if iD != 0 {
		goto w
	}
	o = 0
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	goto u
aa:
	m.StepsLeft = c - 1
	iq = Fn622(m, q+16, base.I32_wrap_i64(k))
	a = m.M
	c = m.StepsLeft
	c8 = iq
	goto ad
ab:
	hx = 10000000000
	hy = base.I64_div_u_s(k, hx)
	m.StepsLeft = c - 1
	ir = Fn622(m, cX, base.I32_wrap_i64(hy))
	a = m.M
	c = m.StepsLeft
	cB = k - hy*hx
	r = ir
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7
	goto af
w:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	hB = cC & -4294967296
	if hB != -489626271744 {
		goto ao
	}
	a8 = base.I32_wrap_i64(cC)
	de = *(*int32)(unsafe.Add(a, uint32(a8)))
	if de&8 == 0 {
		goto ap
	}
	an = de
	s = a8
aq:
	if an&512 == 0 {
		Q = s
		goto n
	}
	if an&2048 != 0 {
		goto ar
	}
	iO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if df&64 != 0 {
		goto as
	}
	t = iO
at:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if df&1024 != 0 {
		goto au
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	dk = (iR + 208) & 255
	if uint32(ao) < 2 {
		P = dk
		goto o
	}
	dl = dk
	bb = t + 2
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	dm = dl*10 + (iS+208)&255
	dn = bb + 2
	if uint32(dn) < uint32(t+ao<<1) {
		dl = dm
		bb = dn
		goto av
	}
	P = dm
o:
	if P < 0 {
		Q = s
		goto n
	}
	do = P
aw:
	dp = 1
	Q = do<<(uint(dp)%32) | dp
n:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	dq = *(*int32)(unsafe.Add(a, uint32(b)+476))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dq == iT {
		goto ax
	}
	dr = dq
	ds = Q
ay:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+472))
	dt = 2
	*(*int32)(unsafe.Add(a, uint32(iX+dr<<(uint(dt)%32)))) = ds
	du = 1
	iY = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = iY + du
	hC = k + 1
	mb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if uint64(hC) < uint64(mb) {
		a6 = a6 + dt
		k = hC
		goto Y
	}
	goto al
az:
	m.StepsLeft = c - 1
	iI = m.T0[dc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, a4, cW, a5, cV)
	a = m.M
	c = m.StepsLeft
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iM
	if iI != 0 {
		goto w
	}
	o = 0
	goto b
am:
	dc = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if dc != 0 {
		goto az
	}
	goto an
aA:
	Q = base.I32_wrap_i64(cC) | 4
	goto n
ao:
	if hB == -485331304448 {
		goto aA
	}
	dd = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 462, dd, 1)
	a = m.M
	c = m.StepsLeft
	o = dd
	goto b
ap:
	m.StepsLeft = c - 1
	a9 = Fn6706(m, l1, a8)
	a = m.M
	c = m.StepsLeft
	if a9 != 0 {
		iN = *(*int32)(unsafe.Add(a, uint32(a9)))
		an = iN
		s = a9
		goto aq
	}
	o = 0
	goto b
ar:
	do = int32(uint32(an) >> 16)
	goto aw
as:
	t = s + 8
	goto at
au:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	dg = (iP - 48) & 255
	if uint32(ao) < 2 {
		P = dg
		goto o
	}
	dh = dg
	ba = t + 1
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	di = dh*10 + (iQ-48)&255
	dj = ba + 1
	if uint32(dj) < uint32(t+ao) {
		dh = di
		ba = dj
		goto aB
	}
	P = di
	goto o
ax:
	m.StepsLeft = c - 1
	iU = Fn1084(m, b+468, 1)
	a = m.M
	c = m.StepsLeft
	if iU != 0 {
		iV = *(*int32)(unsafe.Add(a, uint32(b)+96))
		iW = *(*int32)(unsafe.Add(a, uint32(b)+476))
		dr = iW
		ds = iV
		goto ay
	}
	o = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 25361960
	lN = *(*int32)(unsafe.Add(a, uint32(b)+332))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lO
	hk = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if hk == 0 {
		J = I
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, hk)
	a = m.M
	c = m.StepsLeft
	J = I
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 25358724
	lL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lM
	hj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if hj == eH {
		I = aU
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, hj)
	a = m.M
	c = m.StepsLeft
	I = aU
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25377396
	lF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lG
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 25358724
	lH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lI
	hh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eO != hh {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25358724
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lK
	hi = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if hi == eN {
		aU = g
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, hi)
	a = m.M
	c = m.StepsLeft
	aU = g
	goto p
x:
	g9 = b + 456
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b+452)))
	hb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g9)+20))
	lz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(lz) < uint32(hb+al) {
		goto aE
	}
	cv = hb
aF:
	if al != 0 {
		goto aG
	}
	hf = cv
aH:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = hf + al
	hg = 1
aI:
	g = hg
	goto a
aJ:
	lx = m.G0
	aT = lx - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aT))) = aL
	m.StepsLeft = c - 1
	ly = Fn10873(m, 8584077, aT)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ly
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	lv = m.G0
	aS = lv - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aS))) = aC
	m.StepsLeft = c - 1
	lw = Fn10873(m, 8584077, aS)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lw
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	lt = m.G0
	aR = lt - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(aR))) = E
	m.StepsLeft = c - 1
	lu = Fn10873(m, 8584077, aR)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lu
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	lr = m.G0
	aQ = lr - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = E
	m.StepsLeft = c - 1
	ls = Fn10873(m, 8584077, aQ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ls
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	lp = m.G0
	aP = lp - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(aP))) = h
	m.StepsLeft = c - 1
	lq = Fn10873(m, 8584077, aP)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lq
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	ln = m.G0
	aO = ln - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(aO))) = h
	m.StepsLeft = c - 1
	lo = Fn10873(m, 8584077, aO)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lo
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ll = m.G0
	aN = ll - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(aN))) = h
	m.StepsLeft = c - 1
	lm = Fn10873(m, 8584077, aN)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lm
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	i5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 328 | 4
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	dx = -1
	dy = 2
	dz = 3
	i6 = base.I32_div_u_s(R<<(uint(dy)%32)|dy, dz)
	if uint32(R) < uint32(dz) {
		goto aQ
	}
	hD = base.I64_extend_i32_u(base.I32_clz(int32(int64(dx<<(uint(dw-base.I32_clz(i6-1))%32)) ^ int64(dx))))
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = i5
	if R != 0 {
		goto aS
	}
aT:
	p = 0
	aw = b + 436
	eE = b + 327
	jD = *(*int32)(unsafe.Add(a, uint32(aw)))
	eF = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+4)))
	if jE&48 == p {
		goto aU
	}
	jG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(base.B2i32(jG&2 == 0))
	eG = 1
aV:
	if eG == 0 {
		I = p
		goto e
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 268
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 25358704
	eH = b + 292
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jH
	eI = 56
	U = 0
	jI = m.G0
	d = jI - 96
	m.G0 = d
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	jK = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 27
	eJ = 25361960
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = eJ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b + 276
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jK
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1 + 12
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eK = d + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jL
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = eI
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1 + eI
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jJ
	*(*int32)(unsafe.Add(a, uint32(d)+83)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = U
	m.StepsLeft = c - 1
	jM = Fn6680(m, eK, l1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = eJ
	jN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jO
	eL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if eL != 0 {
		goto aW
	}
aX:
	jP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jQ
	m.G0 = d + 96
	if jM == 0 {
		aU = p
		goto p
	}
	hF = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	eM = 25358704
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eM
	eN = b + 228
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eN
	jR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	eO = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eM
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 88 | 4
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	jS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if jS != 0 {
		goto aY
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+327)))
	if kk == 0 {
		goto q
	}
aZ:
	fo = b + 456
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b+452)))
	fq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	kl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(kl) < uint32(fq+Z) {
		goto a0
	}
	bI = fq
a1:
	if Z != 0 {
		goto a2
	}
	fu = bI
a3:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fu + Z
	fv = 1
a4:
	g = fv
	goto a
aQ:
	hD = 30
	goto aR
aS:
	dA = b + 344
	h = 0
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if uint32(dB) <= uint32(h) {
		goto aP
	}
	ap = b + 264
	aq = b + 328
	bc = h << 2
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	dC = bc + i7
	C = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = C & 7
	if dD != 0 {
		goto a6
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(C)))
	dE = 192
	if i9&dE == dE {
		goto a7
	}
	dF = 20
a8:
	ja = *(*int32)(unsafe.Add(a, uint32(C+dF)))
	bd = ja
y:
	dG = bd * -1640531527
	if uint32(dG) <= 1 {
		goto a9
	}
	D = dG & -2
ba:
	be = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if be == 0 {
		goto bb
	}
	jb = m.G0
	e = jb - 16
	hE = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	dH = base.I32_wrap_i64(hE) & 255
	dI = int32(uint32(D) >> (uint(dH) % 32))
	dJ = 2
	ar = be + dI<<(uint(dJ)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	dK = 32 - dH
	dL = ar + int32(1)<<(uint(dK)%32)<<(uint(dJ)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dL
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bf == 0 {
		goto bc
	}
	if bf&-2 != D {
		goto z
	}
	jc = *(*int32)(unsafe.Add(a, uint32(dL)))
	if jc != C {
		goto z
	}
	md = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cF = md
A:
	*(*int64)(unsafe.Add(a, uint32(ap))) = cF
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = D
bd:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dU == 0 {
		goto B
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	if uint32(ji) < 2 {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if uint32(dV) <= uint32(h) {
		goto aO
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+472))
	jk = m.G0
	at = jk - 32
	m.G0 = at
	m.StepsLeft = c - 1
	bm = Fn5995(m, l1, bc+jj, 1)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		goto be
	}
bf:
	m.G0 = at + 32
	I = 0
	goto e
a6:
	if dD != 4 {
		bd = C * -1640531527
		goto y
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(C^4)+8))
	bd = i8
	goto y
a7:
	dF = 28
	goto a8
a9:
	D = -2
	goto ba
bb:
	*(*int64)(unsafe.Add(a, uint32(ap))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = D
	goto bd
bc:
	mc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cF = mc
	goto A
z:
	jd = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(jd)
	dM = -1
	me = *(*int64)(unsafe.Add(a, uint32(e)))
	dN = ar
	bg = bf
	bh = be
	bi = 1
	dO = dI
	dP = 0
	cD = hE
	cE = me
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if dP != 0 {
		bj = e
		S = bh
		aW = cD
		aX = cE
		bk = 1
		goto C
	}
	if bg == 1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = bg | 1
	mg = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	je = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	bj = e + 8
	S = je
	aW = mg
	aX = cE
	bk = 0
C:
	dQ = (bi + dO) & int32(int64(dM<<(uint(dK)%32))^int64(dM))
	as = S + dQ<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	if S != 0 {
		goto bi
	}
	dR = 0
bj:
	dS = as + dR<<2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dS
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if bl != 0 {
		goto bk
	}
	dT = bj
bl:
	*(*int64)(unsafe.Add(a, uint32(e))) = aX
	mh = *(*int64)(unsafe.Add(a, uint32(dT)))
	cF = mh
	goto A
bh:
	mf = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bj = e
	S = bh
	aW = cD
	aX = mf
	bk = 1
	goto C
bi:
	dR = int32(1) << (uint(32-base.I32_wrap_i64(aW)&255) % 32)
	goto bj
D:
	dN = as
	bg = bl
	bh = S
	bi = bi + 1
	dO = dQ
	dP = bk
	cD = aW
	cE = aX
	goto bg
bk:
	if bl&-2 != D {
		goto D
	}
	jf = *(*int32)(unsafe.Add(a, uint32(dS)))
	jg = *(*int32)(unsafe.Add(a, uint32(dC)))
	if jf != jg {
		goto D
	}
	dT = e + 8
	goto bl
B:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if uint32(dW) <= uint32(h) {
		goto aN
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if uint32(dX) < 2 {
		goto r
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if dU == 0 {
		goto bm
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jq = *(*int32)(unsafe.Add(a, uint32(br)))
	if jq == 1 {
		goto bn
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+368))
	js = *(*int32)(unsafe.Add(a, uint32(b)+364))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	eh = 32 - jt
	ei = int32(1) << (uint(eh) % 32)
	ju = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if ju != 0 {
		goto bo
	}
	bs = 0
bp:
	if uint32(eg+js) < uint32(int32(uint32(bs*3)>>2)) {
		T = br
		goto f
	}
	ej = 2
	if uint32(eg) < uint32(int32(uint32(bs)>>(uint(ej)%32))) {
		goto bq
	}
	ek = ei
br:
	el = 1
	m.StepsLeft = c - 1
	jv = Fn1442(m, dA, ek, el)
	a = m.M
	c = m.StepsLeft
	switch jv - el {
	case 0:
		goto bs
	case 1:
		goto r
	default:
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	T = jy
f:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(T))) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jB = *(*int32)(unsafe.Add(a, uint32(bc+jl)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(b)+364))
	eC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = jC + eC
	eD = h + eC
	if eD != R {
		h = eD
		goto a5
	}
	goto aT
be:
	*(*int32)(unsafe.Add(a, uint32(at))) = bm
	m.StepsLeft = c - 1
	Fn1071(m, l1, 463, at)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, bm)
	a = m.M
	c = m.StepsLeft
	goto bf
r:
	I = 0
	goto e
bm:
	dY = 1
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	m.StepsLeft = c - 1
	jn = Fn1442(m, dA, dY<<(uint(32-jm)%32), dY)
	a = m.M
	c = m.StepsLeft
	if jn == 2 {
		goto r
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	d0 = 32 - dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+272))
	d2 = int32(uint32(jo) >> (uint(dZ) % 32))
	d3 = 2
	au = d1 + d2<<(uint(d3)%32)
	d4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(d4) < uint32(d3) {
		goto bt
	}
	d6 = -1
	d7 = d4
	d8 = au
	bn = 1
	d9 = d2
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = d7 | bo
	ea = *(*int32)(unsafe.Add(a, uint32(b)+360))
	eb = (bn + d9) & int32(int64(d6<<(uint(d0)%32))^int64(d6))
	ec = eb << 2
	bp = ea + ec
	ed = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(bo) < uint32(ed) {
		d7 = ed
		d8 = bp
		bn = bn + bo
		d9 = eb
		goto bu
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	bq = bp
	ee = ea + int32(1)<<(uint(32-jp)%32)<<2 + ec
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ee
	T = bq
	goto f
bt:
	if d1 != 0 {
		goto bw
	}
	d5 = 0
bx:
	bq = au
	ee = au + d5<<2
	goto bv
bw:
	d5 = int32(1) << (uint(d0) % 32)
	goto bx
bn:
	ef = 1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dX | ef
	jr = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = jr - ef
	T = br
	goto f
bo:
	bs = ei
	goto bp
bs:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	en = 32 - em
	eo = *(*int32)(unsafe.Add(a, uint32(b)+360))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ep = int32(uint32(jw) >> (uint(em) % 32))
	eq = 2
	av = eo + ep<<(uint(eq)%32)
	er = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(er) < uint32(eq) {
		goto by
	}
	et = -1
	eu = er
	ev = av
	bt = 1
	ew = ep
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu | bu
	ex = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ey = (bt + ew) & int32(int64(et<<(uint(en)%32))^int64(et))
	ez = ey << 2
	bv = ex + ez
	eA = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(bu) < uint32(eA) {
		eu = eA
		ev = bv
		bt = bt + bu
		ew = ey
		goto bz
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	bw = bv
	eB = ex + int32(1)<<(uint(32-jx)%32)<<2 + ez
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eB
	T = bw
	goto f
bq:
	ek = ej << (uint(eh) % 32)
	goto br
by:
	if eo != 0 {
		goto bB
	}
	es = 0
bC:
	bw = av
	eB = av + es<<2
	goto bA
bB:
	es = int32(1) << (uint(en) % 32)
	goto bC
aU:
	m.StepsLeft = c - 1
	jF = Fn5034(m, l1, aw, eE)
	a = m.M
	c = m.StepsLeft
	eG = jF
	goto aV
aW:
	m.StepsLeft = c - 1
	Fn1062(m, eL)
	a = m.M
	c = m.StepsLeft
	goto aX
q:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bZ == 0 {
		goto E
	}
	b0 = b + 40
	b1 = b + 328
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	kI = *(*int32)(unsafe.Add(a, uint32(b1)+36))
	if kI == 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+24)))
	f3 = 32 - f2
	if ad != 0 {
		goto bE
	}
	f4 = 0
bF:
	b3 = ad + f4<<2
	x = *(*int32)(unsafe.Add(a, uint32(b2)))
	f5 = x & 7
	if f5 != 0 {
		goto bG
	}
	kK = *(*int32)(unsafe.Add(a, uint32(x)))
	f6 = 192
	if kK&f6 == f6 {
		goto bH
	}
	f7 = 20
bI:
	kL = *(*int32)(unsafe.Add(a, uint32(x+f7)))
	b4 = kL
F:
	f8 = b4 * -1640531527
	if uint32(f8) <= 1 {
		goto bJ
	}
	aF = f8 & -2
bK:
	f9 = int32(uint32(aF) >> (uint(f2) % 32))
	ga = f9 << 2
	b5 = b3 + ga
	b6 = ga + ad
	gb = *(*int32)(unsafe.Add(a, uint32(b6)))
	if gb == 0 {
		ae = b5
		af = b6
		goto g
	}
	if aF == gb&-2 {
		goto bL
	}
bM:
	gc = -1
	gd = int32(int64(gc<<(uint(f3)%32)) ^ int64(gc))
	ge = gd & (f9 + 1)
	gf = ge << 2
	gg = b3 + gf
	b7 = gf + ad
	gh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if gh == 0 {
		ae = gg
		af = b7
		goto g
	}
	b8 = 2
	gi = gh
	b9 = gg
	gj = ge
	gk = b7
bN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aF == gi&-2 {
		goto bO
	}
bP:
	gl = (b8 + gj) & gd
	gm = gl << 2
	gn = b3 + gm
	ca = gm + ad
	gp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if gp != 0 {
		b8 = b8 + 1
		gi = gp
		b9 = gn
		gj = gl
		gk = ca
		goto bN
	}
	ae = gn
	af = ca
g:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b0))) = ae
bQ:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if kO == 0 {
		goto bR
	}
	gq = 0
	gr = bZ
	cb = gq
	gs = gq
	gt = b2
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	if uint32(kQ) <= 1 {
		aK = gr
		aL = cb
		cq = gt
		goto G
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hH
	*(*int64)(unsafe.Add(a, uint32(b))) = hH
	j = b + 328
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if kR&1 != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
bU:
	kT = *(*int32)(unsafe.Add(a, uint32(j)+36))
	gv = 1
	gw = kT - gv
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = gw
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	kV = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if kV != 0 {
		goto bV
	}
	aG = 0
bW:
	if base.B2i32(uint32(aG) < 5)|base.B2i32(uint32(int32(uint32(aG)>>2)) < uint32(gw)) == 0 {
		goto bX
	}
bY:
	aH = cb + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(cd) <= uint32(aH) {
		goto E
	}
	ce = b + 40
	gx = gs + 4
	gy = *(*int32)(unsafe.Add(a, uint32(b)+216))
	gz = gx + gy
	kX = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if kX == 0 {
		goto bZ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	gB = 32 - gA
	if ag != 0 {
		goto b0
	}
	gC = 0
b1:
	cf = ag + gC<<2
	y = *(*int32)(unsafe.Add(a, uint32(gz)))
	gD = y & 7
	if gD != 0 {
		goto b2
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(y)))
	gE = 192
	if kZ&gE == gE {
		goto b3
	}
	gF = 20
b4:
	k0 = *(*int32)(unsafe.Add(a, uint32(y+gF)))
	cg = k0
H:
	gG = cg * -1640531527
	if uint32(gG) <= 1 {
		goto b5
	}
	aI = gG & -2
b6:
	gH = int32(uint32(aI) >> (uint(gA) % 32))
	gI = gH << 2
	ch = cf + gI
	ci = gI + ag
	gJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gJ == 0 {
		ah = ch
		ai = ci
		goto h
	}
	if aI == gJ&-2 {
		goto b7
	}
b8:
	gK = -1
	gL = int32(int64(gK<<(uint(gB)%32)) ^ int64(gK))
	gM = gL & (gH + 1)
	gN = gM << 2
	gO = cf + gN
	cj = gN + ag
	gP = *(*int32)(unsafe.Add(a, uint32(cj)))
	if gP == 0 {
		ah = gO
		ai = cj
		goto h
	}
	ck = 2
	gQ = gP
	cl = gO
	gR = gM
	gS = cj
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aI == gQ&-2 {
		goto ca
	}
cb:
	gT = (ck + gR) & gL
	gU = gT << 2
	gV = cf + gU
	cm = gU + ag
	gW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if gW != 0 {
		ck = ck + 1
		gQ = gW
		cl = gV
		gR = gT
		gS = cm
		goto b9
	}
	ah = gV
	ai = cm
h:
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ce))) = ah
cc:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k3 != 0 {
		gr = cd
		cb = aH
		gs = gx
		gt = gy + aH<<2
		goto bS
	}
	aK = cd
	aL = aH
	cq = gz
G:
	if uint32(aK) <= uint32(aL) {
		goto aJ
	}
	le = m.G0
	aM = le - 32
	m.G0 = aM
	m.StepsLeft = c - 1
	cr = Fn5995(m, l1, cq, 1)
	a = m.M
	c = m.StepsLeft
	if cr != 0 {
		goto cd
	}
ce:
	m.G0 = aM + 32
	g = 0
	goto a
cf:
	if e0 != 0 {
		goto x
	}
	goto q
s:
	if uint32(aD) <= uint32(aC) {
		goto aK
	}
	kH = m.G0
	aE = kH - 32
	m.G0 = aE
	m.StepsLeft = c - 1
	bY = Fn5995(m, l1, bX, 1)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto cg
	}
ch:
	m.G0 = aE + 32
	g = 0
	goto a
ci:
	fw = bz
	bL = p
	fx = ax
	fy = 0
cj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	if uint32(ks) <= 1 {
		bX = fw
		aC = bL
		aD = fx
		goto s
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hG
	i = b + 328
	bM = *(*int32)(unsafe.Add(a, uint32(b+8)+4))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if kt&1 != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
cl:
	kv = *(*int32)(unsafe.Add(a, uint32(i)+36))
	fA = 1
	fB = kv - fA
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = fB
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	kx = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if kx != 0 {
		goto cm
	}
	az = 0
cn:
	if base.B2i32(uint32(az) < 5)|base.B2i32(uint32(int32(uint32(az)>>2)) < uint32(fB)) == 0 {
		goto co
	}
cp:
	aA = bL + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(aA) < uint32(bN) {
		goto cq
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+327)))
	if kG == 0 {
		goto q
	}
	goto x
aY:
	eP = 0
	V = eP
	E = eP
cr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	m.StepsLeft = c - 1
	jU = Fn6846(m, l1, aw, jT+V, b+104)
	a = m.M
	c = m.StepsLeft
	if jU == 0 {
		g = p
		goto a
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if jV == 0 {
		goto I
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if jW&2 != 0 {
		goto I
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(eQ) <= uint32(E) {
		goto aM
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jX + V
	F = b + 140
	eR = *(*int32)(unsafe.Add(a, uint32(F)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if eR == jY {
		goto cs
	}
	eT = eR
ct:
	j1 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1+eT<<2))) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eU = 1
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = j4 + eU
	eV = eU
cu:
	if eV != 0 {
		goto J
	}
	g = p
	goto a
cv:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+327)))
	if base.B2i32(ax == 0)&base.B2i32(e0 == 1) != 0 {
		goto aZ
	}
	if ax == 0 {
		goto cf
	}
	bx = b + 40
	by = b + 328
	bz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kd = *(*int32)(unsafe.Add(a, uint32(by)+36))
	if kd == 0 {
		goto cw
	}
	W = *(*int32)(unsafe.Add(a, uint32(by)+32))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(by)+24)))
	e2 = 32 - e1
	if W != 0 {
		goto cx
	}
	e3 = 0
cy:
	bA = W + e3<<2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	e4 = u & 7
	if e4 != 0 {
		goto cz
	}
	kf = *(*int32)(unsafe.Add(a, uint32(u)))
	e5 = 192
	if kf&e5 == e5 {
		goto cA
	}
	e6 = 20
cB:
	kg = *(*int32)(unsafe.Add(a, uint32(u+e6)))
	bB = kg
K:
	e7 = bB * -1640531527
	if uint32(e7) <= 1 {
		goto cC
	}
	ay = e7 & -2
cD:
	e8 = int32(uint32(ay) >> (uint(e1) % 32))
	e9 = e8 << 2
	bC = bA + e9
	bD = e9 + W
	fa = *(*int32)(unsafe.Add(a, uint32(bD)))
	if fa == 0 {
		X = bC
		Y = bD
		goto i
	}
	if ay == fa&-2 {
		goto cE
	}
cF:
	fb = -1
	fc = int32(int64(fb<<(uint(e2)%32)) ^ int64(fb))
	fd = fc & (e8 + 1)
	fe = fd << 2
	ff = bA + fe
	bE = fe + W
	fg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if fg == 0 {
		X = ff
		Y = bE
		goto i
	}
	bF = 2
	fh = fg
	bG = ff
	fi = fd
	fj = bE
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ay == fh&-2 {
		goto cH
	}
cI:
	fk = (bF + fi) & fc
	fl = fk << 2
	fm = bA + fl
	bH = fl + W
	fn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if fn != 0 {
		bF = bF + 1
		fh = fn
		bG = fm
		fi = fk
		fj = bH
		goto cG
	}
	X = fm
	Y = bH
i:
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(bx))) = X
cJ:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if kj == 0 {
		bX = bz
		aC = p
		aD = ax
		goto s
	}
	goto ci
J:
	eZ = E + 1
	kc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(eZ) < uint32(kc) {
		V = V + 4
		E = eZ
		goto cr
	}
	goto cv
I:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(eW) <= uint32(E) {
		goto aL
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eX == j6 {
		goto cK
	}
	eY = eX
cL:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ka = *(*int32)(unsafe.Add(a, uint32(V+j5)))
	*(*int32)(unsafe.Add(a, uint32(j9+eY<<2))) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kb + 1
	goto J
cs:
	eS = 0
	m.StepsLeft = c - 1
	jZ = Fn1084(m, b+152, 1)
	a = m.M
	c = m.StepsLeft
	if jZ == eS {
		eV = eS
		goto cu
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eT = j0
	goto ct
cK:
	m.StepsLeft = c - 1
	j7 = Fn1084(m, b+212, 1)
	a = m.M
	c = m.StepsLeft
	if j7 == 0 {
		g = p
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eY = j8
	goto cL
cw:
	*(*int64)(unsafe.Add(a, uint32(bx))) = 0
	goto cJ
cx:
	e3 = int32(1) << (uint(e2) % 32)
	goto cy
cz:
	if e4 != 4 {
		bB = u * -1640531527
		goto K
	}
	ke = *(*int32)(unsafe.Add(a, uint32(u^4)+8))
	bB = ke
	goto K
cA:
	e6 = 28
	goto cB
cC:
	ay = -2
	goto cD
cE:
	kh = *(*int32)(unsafe.Add(a, uint32(bC)))
	if kh == u {
		X = bC
		Y = bD
		goto i
	}
	goto cF
cH:
	ki = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ki == u {
		X = bG
		Y = fj
		goto i
	}
	goto cI
a0:
	m.StepsLeft = c - 1
	km = Fn1084(m, v, Z)
	a = m.M
	c = m.StepsLeft
	if km != 0 {
		kn = *(*int32)(unsafe.Add(a, uint32(v)+8))
		bI = kn
		goto a1
	}
	fv = 0
	goto a4
a2:
	fr = 2
	ko = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = ko + bI<<(uint(fr)%32)
	bK = fp
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kp
	fs = 4
	ft = bK + fs
	if uint32(ft) < uint32(fp+Z<<(uint(fr)%32)) {
		bJ = bJ + fs
		bK = ft
		goto cM
	}
	kq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fu = kq
	goto a3
cN:
	bX = fE
	aC = aA
	aD = bN
	goto s
ck:
	fz = 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fz
	ku = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ku + fz
	goto cl
cm:
	az = fA << (uint(32-kw) % 32)
	goto cn
co:
	m.StepsLeft = c - 1
	ky = Fn1442(m, b+344, int32(uint32(az)>>1), 0)
	a = m.M
	c = m.StepsLeft
	goto cp
cq:
	bO = b + 40
	fC = fy + 4
	fD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fE = fC + fD
	kz = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if kz == 0 {
		goto cO
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	fG = 32 - fF
	if aa != 0 {
		goto cP
	}
	fH = 0
cQ:
	bP = aa + fH<<2
	w = *(*int32)(unsafe.Add(a, uint32(fE)))
	fI = w & 7
	if fI != 0 {
		goto cR
	}
	kB = *(*int32)(unsafe.Add(a, uint32(w)))
	fJ = 192
	if kB&fJ == fJ {
		goto cS
	}
	fK = 20
cT:
	kC = *(*int32)(unsafe.Add(a, uint32(w+fK)))
	bQ = kC
L:
	fL = bQ * -1640531527
	if uint32(fL) <= 1 {
		goto cU
	}
	aB = fL & -2
cV:
	fM = int32(uint32(aB) >> (uint(fF) % 32))
	fN = fM << 2
	bR = bP + fN
	bS = fN + aa
	fO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fO == 0 {
		ab = bR
		ac = bS
		goto j
	}
	if aB == fO&-2 {
		goto cW
	}
cX:
	fP = -1
	fQ = int32(int64(fP<<(uint(fG)%32)) ^ int64(fP))
	fR = fQ & (fM + 1)
	fS = fR << 2
	fT = bP + fS
	bT = fS + aa
	fU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if fU == 0 {
		ab = fT
		ac = bT
		goto j
	}
	bU = 2
	fV = fU
	bV = fT
	fW = fR
	fX = bT
cY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aB == fV&-2 {
		goto cZ
	}
c0:
	fY = (bU + fW) & fQ
	fZ = fY << 2
	f0 = bP + fZ
	bW = fZ + aa
	f1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if f1 != 0 {
		bU = bU + 1
		fV = f1
		bV = f0
		fW = fY
		fX = bW
		goto cY
	}
	ab = f0
	ac = bW
j:
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(bO))) = ab
c1:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if kF == 0 {
		goto cN
	}
	fw = fD + aA<<2
	bL = aA
	fx = bN
	fy = fC
	goto cj
cO:
	*(*int64)(unsafe.Add(a, uint32(bO))) = 0
	goto c1
cP:
	fH = int32(1) << (uint(fG) % 32)
	goto cQ
cR:
	if fI != 4 {
		bQ = w * -1640531527
		goto L
	}
	kA = *(*int32)(unsafe.Add(a, uint32(w^4)+8))
	bQ = kA
	goto L
cS:
	fK = 28
	goto cT
cU:
	aB = -2
	goto cV
cW:
	kD = *(*int32)(unsafe.Add(a, uint32(bR)))
	if kD == w {
		ab = bR
		ac = bS
		goto j
	}
	goto cX
cZ:
	kE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if kE == w {
		ab = bV
		ac = fX
		goto j
	}
	goto c0
cg:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY
	m.StepsLeft = c - 1
	Fn1071(m, l1, 461, aE)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, bY)
	a = m.M
	c = m.StepsLeft
	goto ch
c2:
	g1 = b + 456
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b+452)))
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(lf) < uint32(g3+ak) {
		goto c3
	}
	cs = g3
c4:
	if ak != 0 {
		goto c5
	}
	g7 = cs
c6:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g7 + ak
	g8 = 1
c7:
	g = g8
	goto a
E:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if k4 == 0 {
		goto c2
	}
	G = b + 40
	gX = b + 328
	H = *(*int32)(unsafe.Add(a, uint32(gX)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+24)))
	if H != 0 {
		goto c8
	}
	gY = 0
c9:
	cn = gY << 2
	co = H + cn
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	gZ = co + cn
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = gZ
	if H == 0 {
		goto M
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1 < uint32(k6) {
		goto M
	}
	aj = H + 4
da:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g0 = aj + cn
	if uint32(g0) < uint32(gZ) {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(G))) = g0
M:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	la = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = la
	lb = m.G0
	aJ = lb - 32
	m.G0 = aJ
	m.StepsLeft = c - 1
	cp = Fn5995(m, l1, b+68, 1)
	a = m.M
	c = m.StepsLeft
	if cp != 0 {
		goto dd
	}
de:
	m.G0 = aJ + 32
	lc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(lc))) = ld
	g = 0
	goto a
bD:
	*(*int64)(unsafe.Add(a, uint32(b0))) = 0
	goto bQ
bE:
	f4 = int32(1) << (uint(f3) % 32)
	goto bF
bG:
	if f5 != 4 {
		b4 = x * -1640531527
		goto F
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(x^4)+8))
	b4 = kJ
	goto F
bH:
	f7 = 28
	goto bI
bJ:
	aF = -2
	goto bK
bL:
	kM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if kM == x {
		ae = b5
		af = b6
		goto g
	}
	goto bM
bO:
	kN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if kN == x {
		ae = b9
		af = gk
		goto g
	}
	goto bP
bR:
	aK = bZ
	aL = 0
	cq = b2
	goto G
bT:
	gu = 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gu
	kS = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = kS + gu
	goto bU
bV:
	aG = gv << (uint(32-kU) % 32)
	goto bW
bX:
	m.StepsLeft = c - 1
	kW = Fn1442(m, b+344, int32(uint32(aG)>>1), 0)
	a = m.M
	c = m.StepsLeft
	goto bY
bZ:
	*(*int64)(unsafe.Add(a, uint32(ce))) = 0
	goto cc
b0:
	gC = int32(1) << (uint(gB) % 32)
	goto b1
b2:
	if gD != 4 {
		cg = y * -1640531527
		goto H
	}
	kY = *(*int32)(unsafe.Add(a, uint32(y^4)+8))
	cg = kY
	goto H
b3:
	gF = 28
	goto b4
b5:
	aI = -2
	goto b6
b7:
	k1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if k1 == y {
		ah = ch
		ai = ci
		goto h
	}
	goto b8
ca:
	k2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if k2 == y {
		ah = cl
		ai = gS
		goto h
	}
	goto cb
c8:
	gY = int32(1) << (uint(32-k5) % 32)
	goto c9
db:
	k7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(k7) < 2 {
		aj = aj + 4
		goto da
	}
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cp
	m.StepsLeft = c - 1
	Fn1071(m, l1, 456, aJ)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, cp)
	a = m.M
	c = m.StepsLeft
	goto de
cd:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cr
	m.StepsLeft = c - 1
	Fn1071(m, l1, 453, aM)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, cr)
	a = m.M
	c = m.StepsLeft
	goto ce
c3:
	m.StepsLeft = c - 1
	lg = Fn1084(m, z, ak)
	a = m.M
	c = m.StepsLeft
	if lg != 0 {
		lh = *(*int32)(unsafe.Add(a, uint32(z)+8))
		cs = lh
		goto c4
	}
	g8 = 0
	goto c7
c5:
	g4 = 2
	li = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ct = li + cs<<(uint(g4)%32)
	cu = g2
df:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = lj
	g5 = 4
	g6 = cu + g5
	if uint32(g6) < uint32(g2+ak<<(uint(g4)%32)) {
		ct = ct + g5
		cu = g6
		goto df
	}
	lk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	g7 = lk
	goto c6
aE:
	m.StepsLeft = c - 1
	lA = Fn1084(m, A, al)
	a = m.M
	c = m.StepsLeft
	if lA != 0 {
		lB = *(*int32)(unsafe.Add(a, uint32(A)+8))
		cv = lB
		goto aF
	}
	hg = 0
	goto aI
aG:
	hc = 2
	lC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cw = lC + cv<<(uint(hc)%32)
	cx = ha
dg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = lD
	hd = 4
	he = cx + hd
	if uint32(he) < uint32(ha+al<<(uint(hc)%32)) {
		cw = cw + hd
		cx = he
		goto dg
	}
	lE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hf = lE
	goto aH
aC:
	m.StepsLeft = c - 1
	Fn1062(m, hh)
	a = m.M
	c = m.StepsLeft
	goto aD
}
func Fn7559(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, eX, f, al, eY, B, t, cn, eZ, e, d, bt, b, e0, co, e1 int32
	var cp, u, e2, e3, cq, cr, e4, bu, e5, e6, y, e7, cs, ct, e8, bv int32
	var e9, fa, fb, fc, fd, fe, cu, bw, ff, cv, C, fg, v, fh, bx, D int32
	var fi, cw, cx, cy, fj, cz, cA, cB, fk, J, E, fl, cC, cD, cE, K int32
	var fm, fn, am, cF, fo, fp, fq, cG, an, fr, L, fs, ft, cH, fu, cI int32
	var fv, cJ, by, cK, bz, g, cL, bA, cM, w, bB, bC, bD, N, O, bE int32
	var P, Q, bF, cN, fw, cO, bG, R, cP, S, fx, cQ, cR, cS, fy, bH int32
	var cT, fz, bI, cU, cV, cW, fA, bJ, cX, fB, bK, cY, T, ao, ap, aq int32
	var bL, fC, U, cZ, bM, c0, c1, ar, c2, as, at, c3, fD, fE, c4, V int32
	var au, fF, fG, c5, c6, fH, c7, k, av, fI, c8, W, c9, da, db, dc int32
	var aw, dd, ax, bN, ay, de, fJ, fK, df, az, X, fL, fM, bO, fN, fO int32
	var dg, l, aA, fP, dh, Y, di, dj, dk, dl, aB, dm, aC, bP, aD, dn int32
	var fQ, fR, do, aE, Z, fS, fT, bQ, fU, fV, dp, n, aF, fW, dq, aa int32
	var dr, ds, dt, du, aG, dv, aH, bR, aI, dw, fX, fY, dx, aJ, ab, fZ int32
	var f0, bS, f1, f2, dy, o, aK, f3, dz, ac, dA, dB, dC, dD, aL, dE int32
	var aM, bT, aN, dF, f4, f5, dG, aO, ad, f6, f7, bU, f8, f9, dH, p int32
	var aP, ga, dI, ae, dJ, dK, dL, dM, aQ, dN, aR, bV, aS, dO, gb, gc int32
	var dP, aT, af, gd, ge, bW, gf, dQ, gg, dR, q, aU, gh, dS, ag, dT int32
	var dU, dV, dW, aV, dX, aW, bX, aX, dY, gi, gj, dZ, aY, ah, gk, gl int32
	var bY, gm, gn, d0, r, aZ, gp, ai, d1, d2, d3, d4, a0, d5, a1, bZ int32
	var a2, d6, gq, gr, d7, a3, gs, b0, gt, gu, d8, d9, ea, b1, b2, F int32
	var eb, s, h, ec, gv, gw, a4, ed, a5, gx, gy, a6, a7, gz, gA, a8 int32
	var ee, a9, gB, gC, ba, bb, gD, gE, bc, ef, bd, gF, gG, be, bf, gH int32
	var gI, bg, bh, gJ, gK, bi, bj, b3, gL, gM, b4, gN, gO, b5, gP, gQ int32
	var b6, gR, gS, b7, gT, gU, b8, gV, gW, b9, gX, gY, eg, gZ, aj, g0 int32
	var eh, ei, ca, G, cb, bk, i, ej, ek, ak, g1, bl, cc, g2, g3, el int32
	var em, g4, g5, g6, g7, en, g8, bm, cd, g9, ha, eo, hb, hc, ep, hd int32
	var eq, he, er, z, hf, hg, ce, hh, hi, es, cf, cg, et, ch, hj, eu int32
	var ev, ew, ex, hk, bn, ci, ey, A, ez, eA, hl, eB, eC, hm, eD, eE int32
	var hn, eF, eG, ho, cj, eH, eI, bo, eJ, hp, eK, eL, bp, hq, eM, ck int32
	var j, hr, eN, hs, ht, eO, hu, hv, hw, eP, eQ, eR, bq, hx, eS, H int32
	var I int32
	var br, eT, eU, cl, bs, eV, eW, cm float64
	var hy int64
	_, _ = fd, fj
	x = 0
	eX = m.G0
	f = eX - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al == x {
		goto Y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if eY != 1178880342 {
		goto Z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = l2
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25868616
	t = f + 12
	cn = f + 24
	eZ = m.G0
	e = eZ - 160
	m.G0 = e
	d = f + 8
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < bt {
		goto aa
	}
	m.StepsLeft = c - 1
	b = Fn1061(m, 88)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 30064771072
	*(*int32)(unsafe.Add(a, uint32(t))) = 25867420
	z = b
c:
	if z == 0 {
		goto A
	}
	hf = *(*int32)(unsafe.Add(a, uint32(z)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	m.StepsLeft = c - 1
	m.T0[hg].(func(*base.Module, int32))(m, z)
	a = m.M
	c = m.StepsLeft
A:
	m.G0 = e + 160
	ce = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if ce != 0 {
		goto ad
	}
ae:
	hy = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = hy
	es = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if es <= 0 {
		goto af
	}
	cf = es
	cg = f
B:
	if cf == 7 {
		goto ag
	}
	et = 5
ah:
	H = et
	I = cg
b:
	m.G0 = I + 48
	m.StepsLeft = c
	return H
af:
	ch = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ch != 0 {
		goto ai
	}
	ev = 0
aj:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ew
	m.StepsLeft = c - 1
	ex = Fn9347(m, ev, f+12, f+24)
	a = m.M
	c = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ew < hk {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bn == 0 {
		goto n
	}
	if ex != 0 {
		goto ak
	}
	ci = 2
al:
	ey = bn & 3
	if 4 <= uint32(bn) {
		goto am
	}
	eH = x
an:
	eI = ey
	bo = ci + eH<<1
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if base.B2i32(eJ != 8239)&base.B2i32(eJ != 8201) == 0 {
		goto ap
	}
aq:
	eK = eI - 1
	if eK != 0 {
		eI = eK
		bo = bo + 2
		goto ao
	}
n:
	eL = 5
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bp == 0 {
		H = eL
		I = f
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if hq != 1178880342 {
		H = eL
		I = f
		goto b
	}
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = eM
	ck = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(40)))
	m.StepsLeft = c - 1
	j = Fn1061(m, ck)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto C
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	eN = 0
	if base.B2i32(hr&3 == eN)|base.B2i32(ck == eN) != 0 {
		goto C
	}
	base.MemoryFill(m, j, int32(0), ck)
C:
	if j == 0 {
		goto ar
	}
	hs = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(hs)
	*(*int32)(unsafe.Add(a, uint32(j))) = 1430472192
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 4101
	ht = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ht != 1430672896 {
		bq = 5
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(eO)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	m.StepsLeft = c - 1
	hw = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, eO, j+8, f+24)
	a = m.M
	c = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 0 < eP {
		goto as
	}
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(base.B2i32(hw == eR))
	bq = eR
D:
	hx = *(*int32)(unsafe.Add(a, uint32(j)))
	if hx == 1430472192 {
		goto at
	}
au:
	eS = 0
	if bq&1 == eS {
		H = eS
		I = f
		goto b
	}
	H = bq
	I = f
	goto b
Y:
	cf = 1
	cg = f
	goto B
Z:
	cf = 3
	cg = f
	goto B
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = 25867420
	goto A
av:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25867788
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 20
	e1 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+100)) = uint16(e1)
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = bt
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 25872948
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 0
	cp = 27
	u = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if u == 0 {
		bw = cp
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if e2 == 0 {
		bw = cp
		goto E
	}
	br = *(*float64)(unsafe.Add(a, uint32(cn)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e3 <= 0 {
		goto aw
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(B)+88))
	bs = *(*float64)(unsafe.Add(a, uint32(cn)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e7 <= 0 {
		goto ax
	}
e:
	fb = *(*int32)(unsafe.Add(a, uint32(B)+84))
	fc = *(*int32)(unsafe.Add(a, uint32(B)+88))
	m.StepsLeft = c - 1
	fd = Fn9203(m, B, fb, fc, e+96, e+95, e+68, d)
	a = m.M
	c = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fe {
		goto F
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if cu <= 0 {
		goto F
	}
	bw = cu
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
F:
	ff = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(ff)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	cv = 0
	m.StepsLeft = c - 1
	C = Fn8750(m, e+4, e+96, cv)
	a = m.M
	c = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if cv < fg {
		goto G
	}
	v = b + 4
	fh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if bx < 0 {
		goto ay
	}
	D = bx >> 5
az:
	if D != 0 {
		goto aA
	}
aB:
	cz = 0
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if cA&17 != 0 {
		L = cz
		goto f
	}
	cB = b + 10
	fk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	J = base.I32_extend16_s(cA)
	if J < 0 {
		goto aC
	}
	E = J >> 5
aD:
	fl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cC = J & 2
	if cC != 0 {
		goto aE
	}
	cD = fl
aF:
	if E < cD {
		goto aG
	}
	if E == 2147483647 {
		L = cz
		goto f
	}
H:
	am = 0
	cF = 1
	m.StepsLeft = c - 1
	fo = Fn8754(m, v, E+cF, -1, cF, am, am)
	a = m.M
	c = m.StepsLeft
	if fo == am {
		L = am
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if fq&2 != 0 {
		goto aH
	}
	cG = fp
aI:
	an = cG
I:
	fr = 0
	*(*uint16)(unsafe.Add(a, uint32(an+E<<1))) = uint16(fr)
	L = an
f:
	if L != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = 25837860
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if fs&4 == 0 {
		goto o
	}
	ft = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cH = ft - 4
	fu = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = fu - 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	if cI != 0 {
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cJ = fv - 4
	if cJ == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, cJ)
	a = m.M
	c = m.StepsLeft
o:
	by = 0
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if by < cK {
		ca = cK
		G = b
		cb = by
		goto J
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(e)+95)))
	if bz != -1 {
		goto aJ
	}
aK:
	ei = 0
	ca = ei
	G = ei
	cb = b
J:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(t))) = 25867420
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 25872948
	bk = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if bk == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if base.B2i32(i == ej)|base.B2i32(ej < ek) != 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ak == 0 {
		goto aL
	}
	if ak&3 == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 1
aN:
	g4 = *(*int32)(unsafe.Add(a, uint32(i)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	m.StepsLeft = c - 1
	m.T0[g5].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 25837860
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+100)))
	if hb&4 == 0 {
		z = G
		goto c
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+112))
	ep = hc - 4
	hd = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = hd - 1
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	if eq != 0 {
		z = G
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+112))
	er = he - 4
	if er == 25542640 {
		z = G
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, er)
	a = m.M
	c = m.StepsLeft
	z = G
	goto c
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 25857492
	e0 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(e0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	co = Fn1061(m, 80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	if co != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25867788
	goto ac
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto d
aw:
	eT = float64(1.838821689216e+17)
	if base.F64_gt(br, eT) != 0 {
		goto aP
	}
	eU = float64(-1.84303902528e+17)
	if base.F64_lt(br, eU) != 0 {
		goto aQ
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(br)&9223372036854775807) {
		goto aO
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+140)))
	cl = br
	bu = e4
L:
	*(*float64)(unsafe.Add(a, uint32(u)+128)) = cl
	e5 = bu&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(u)+140)) = uint8(e5)
	base.MemoryFill(m, u+4, int32(0), int32(120))
	e6 = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+124)) = uint8(e6)
	goto d
aP:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+140)))
	if cq&16 != 0 {
		cl = eT
		bu = cq
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto d
aQ:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+140)))
	if cr&16 != 0 {
		cl = eU
		bu = cr
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
ax:
	eV = float64(1.838821689216e+17)
	if base.F64_gt(bs, eV) != 0 {
		goto aS
	}
	eW = float64(-1.84303902528e+17)
	if base.F64_lt(bs, eW) != 0 {
		goto aT
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(bs)&9223372036854775807) {
		goto aR
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+140)))
	cm = bs
	bv = e8
M:
	*(*float64)(unsafe.Add(a, uint32(y)+128)) = cm
	e9 = bv&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(y)+140)) = uint8(e9)
	base.MemoryFill(m, y+4, int32(0), int32(120))
	fa = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+124)) = uint8(fa)
	goto e
aS:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(y)+140)))
	if cs&16 != 0 {
		cm = eV
		bv = cs
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
aT:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(y)+140)))
	if ct&16 != 0 {
		cm = eW
		bv = ct
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
ay:
	D = fh
	goto az
aA:
	fi = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bx&2 != 0 {
		goto aU
	}
	cw = fi
aV:
	cx = 0
	if cx < D {
		goto aW
	}
	cy = cx
aX:
	m.StepsLeft = c - 1
	fj = Fn8749(m, v, cw, D>>31&D, cy)
	a = m.M
	c = m.StepsLeft
	goto aB
aU:
	cw = C + 6
	goto aV
aW:
	cy = D
	goto aX
aC:
	E = fk
	goto aD
aE:
	cD = 29
	goto aF
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if cC != 0 {
		goto aY
	}
	K = cE
aZ:
	if J&8 != 0 {
		goto a0
	}
	if J&4 == 0 {
		an = K
		goto I
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cE-4)))
	if fn != 1 {
		goto H
	}
	an = K
	goto I
aY:
	K = cB
	goto aZ
a0:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(K+E<<1))))
	if fm != 0 {
		goto H
	}
	L = K
	goto f
aH:
	cG = cB
	goto aI
aJ:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cL = 4
	bA = base.I32_div_s(g, cL)
	if g < cL {
		goto a
	}
	cM = 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bB = bA - 1
	bC = 7
	bD = w
	N = cM
	O = cM
	bE = x
	P = x
	Q = x
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bF = bE << 2
	cN = bF | 1
	if cN < g {
		goto a2
	}
	cO = 0
a3:
	bG = bE + 1
	if bA <= bG {
		T = N
		ao = O
		ap = P
		aq = Q
		goto N
	}
	R = bC
	cP = bB
	S = bD
a4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if R-2 < g {
		goto a5
	}
	cQ = 0
a6:
	if cQ != cO {
		goto a7
	}
	cS = bF | 2
	if cS < g {
		goto a8
	}
	bH = 0
a9:
	cT = bF | 3
	if cT < g {
		goto ba
	}
	bI = 0
bb:
	cU = 0
	if N < bH {
		goto bc
	}
	cV = bH
bd:
	if bI < P {
		goto be
	}
	cW = bI
bf:
	if R-1 < g {
		goto bg
	}
	bJ = cU
bh:
	if O < bJ {
		goto bi
	}
	cX = bJ
bj:
	if R < g {
		goto bk
	}
	bK = cU
bl:
	if bK < Q {
		goto bm
	}
	cY = bK
bn:
	T = cV
	ao = cX
	ap = cW
	aq = cY
N:
	if bA != bG {
		bB = bB - 1
		bC = bC + 4
		bD = bD + 16
		N = T
		O = ao
		bE = bG
		P = ap
		Q = aq
		goto a1
	}
	if T == 2147483647 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bL <= g {
		goto bo
	}
	c5 = w
	c6 = g
bp:
	*(*int32)(unsafe.Add(a, uint32(c6<<2+c5))) = 4101
	fH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c7 = fH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	k = c7
bq:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if base.B2i32(k < av)&base.B2i32(-1 <= k) != 0 {
		bO = k
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(d)))
	if fI <= 0 {
		goto br
	}
bs:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = fL
bt:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if base.B2i32(l < aA)&base.B2i32(-1 <= l) != 0 {
		bQ = l
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if fP <= 0 {
		goto bu
	}
bv:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = fS
bw:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if base.B2i32(n < aF)&base.B2i32(-1 <= n) != 0 {
		bS = n
		goto r
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if fW <= 0 {
		goto bx
	}
by:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = fZ
bz:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if base.B2i32(o < aK)&base.B2i32(-1 <= o) != 0 {
		bU = o
		goto s
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if f3 <= 0 {
		goto bA
	}
bB:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = f6
bC:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if base.B2i32(p < aP)&base.B2i32(-1 <= p) != 0 {
		bW = p
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)))
	if ga <= 0 {
		goto bD
	}
bE:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	q = gd
bF:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if base.B2i32(q < aU)&base.B2i32(-1 <= q) != 0 {
		bY = q
		goto u
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)))
	if gh <= 0 {
		goto bG
	}
bH:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = gk
bI:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if base.B2i32(r < aZ)&base.B2i32(-1 <= r) != 0 {
		b0 = r
		goto O
	}
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gp {
		goto a
	}
	if r <= -2 {
		goto v
	}
	if r < aZ {
		b0 = r
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d1 = 0
	if base.B2i32(ai <= d1)|base.B2i32(r < ai) == d1 {
		goto bJ
	}
	if 1073741824 <= aZ {
		goto v
	}
	d2 = 1
	d3 = aZ << (uint(d2) % 32)
	d4 = r + d2
	if d4 < d3 {
		goto bK
	}
	a0 = d4
bL:
	if a0 < ai {
		goto bM
	}
	d5 = ai
bN:
	if 0 < ai {
		goto bO
	}
	a1 = a0
bP:
	if 536870912 <= a1 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a2 = a1 << 2
	d6 = 25542640
	if bZ == d6 {
		goto bQ
	}
	if a2 == 0 {
		goto bR
	}
	m.StepsLeft = c - 1
	gr = Fn1064(m, bZ, a2)
	a = m.M
	c = m.StepsLeft
	d7 = gr
bS:
	a3 = d7
P:
	if a3 == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	gs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b0 = gs
O:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gt+b0<<2))) = aq
	gu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gu + 1
a:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < d8 {
		ca = d8
		G = b
		cb = by
		goto J
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 8 <= d9 {
		goto bU
	}
bV:
	goto aK
a2:
	fw = *(*int32)(unsafe.Add(a, uint32(w+cN<<2)))
	cO = fw
	goto a3
a5:
	fx = *(*int32)(unsafe.Add(a, uint32(S+20)))
	cQ = fx
	goto a6
a7:
	cR = cP - 1
	if cR == 0 {
		T = N
		ao = O
		ap = P
		aq = Q
		goto N
	}
	R = R + 4
	cP = cR
	S = S + 16
	goto a4
a8:
	fy = *(*int32)(unsafe.Add(a, uint32(w+cS<<2)))
	bH = fy
	goto a9
ba:
	fz = *(*int32)(unsafe.Add(a, uint32(w+cT<<2)))
	bI = fz
	goto bb
bc:
	cV = N
	goto bd
be:
	cW = P
	goto bf
bg:
	fA = *(*int32)(unsafe.Add(a, uint32(S+24)))
	bJ = fA
	goto bh
bi:
	cX = O
	goto bj
bk:
	fB = *(*int32)(unsafe.Add(a, uint32(S+28)))
	bK = fB
	goto bl
bm:
	cY = Q
	goto bn
bo:
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if fC <= 0 {
		goto bW
	}
bX:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = fF
	goto bq
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c5 = V
	c6 = fG
	goto bp
bW:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cZ = 0
	if base.B2i32(U <= cZ)|base.B2i32(g < U) == cZ {
		au = 15
		goto w
	}
	if 1073741823 < bL {
		au = 1
		goto w
	}
	bM = 1
	c0 = bL << (uint(bM) % 32)
	c1 = g + bM
	if c1 < c0 {
		goto bZ
	}
	ar = c1
b0:
	if ar < U {
		goto b1
	}
	c2 = U
b2:
	if 0 < U {
		goto b3
	}
	as = ar
b4:
	if 536870911 < as {
		au = bM
		goto w
	}
	at = as << 2
	c3 = 25542640
	if w == c3 {
		goto b5
	}
	if at == 0 {
		goto b6
	}
	m.StepsLeft = c - 1
	fE = Fn1064(m, w, at)
	a = m.M
	c = m.StepsLeft
	c4 = fE
b7:
	V = c4
Q:
	if V != 0 {
		goto bY
	}
	au = 7
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	goto bX
bZ:
	ar = c0
	goto b0
b1:
	c2 = ar
	goto b2
b3:
	as = c2
	goto b4
b5:
	if at == 0 {
		c4 = c3
		goto b7
	}
	m.StepsLeft = c - 1
	fD = Fn1061(m, at)
	a = m.M
	c = m.StepsLeft
	V = fD
	goto Q
b6:
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	V = 25542640
	goto Q
p:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(fN+bO<<2))) = bz
	fO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dg = fO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	l = dg
	goto bt
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	fM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bO = fM
	goto p
br:
	if k < -1 {
		goto b9
	}
	if k < av {
		bO = k
		goto p
	}
	c8 = 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c9 = 0
	if base.B2i32(W <= c9)|base.B2i32(k < W) == c9 {
		goto ca
	}
	if 1073741823 < av {
		X = c8
		goto h
	}
	da = 1
	db = av << (uint(da) % 32)
	dc = k + da
	if dc < db {
		goto cb
	}
	aw = dc
cc:
	if aw < W {
		goto cd
	}
	dd = W
ce:
	if 0 < W {
		goto cf
	}
	ax = aw
cg:
	if 536870911 < ax {
		X = c8
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = ax << 2
	de = 25542640
	if bN == de {
		goto ch
	}
	if ay == 0 {
		goto ci
	}
	m.StepsLeft = c - 1
	fK = Fn1064(m, bN, ay)
	a = m.M
	c = m.StepsLeft
	df = fK
cj:
	az = df
R:
	if az != 0 {
		goto b8
	}
	X = 7
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	goto bs
b9:
	X = 1
	goto h
ca:
	X = 15
	goto h
cb:
	aw = db
	goto cc
cd:
	dd = aw
	goto ce
cf:
	ax = dd
	goto cg
ch:
	if ay == 0 {
		df = de
		goto cj
	}
	m.StepsLeft = c - 1
	fJ = Fn1061(m, ay)
	a = m.M
	c = m.StepsLeft
	az = fJ
	goto R
ci:
	m.StepsLeft = c - 1
	Fn1062(m, bN)
	a = m.M
	c = m.StepsLeft
	az = 25542640
	goto R
q:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(fU+bQ<<2))) = T
	fV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dp = fV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	n = dp
	goto bw
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	fT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bQ = fT
	goto q
bu:
	if l < -1 {
		goto cl
	}
	if l < aA {
		bQ = l
		goto q
	}
	dh = 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	di = 0
	if base.B2i32(Y <= di)|base.B2i32(l < Y) == di {
		goto cm
	}
	if 1073741823 < aA {
		Z = dh
		goto i
	}
	dj = 1
	dk = aA << (uint(dj) % 32)
	dl = l + dj
	if dl < dk {
		goto cn
	}
	aB = dl
co:
	if aB < Y {
		goto cp
	}
	dm = Y
cq:
	if 0 < Y {
		goto cr
	}
	aC = aB
cs:
	if 536870911 < aC {
		Z = dh
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = aC << 2
	dn = 25542640
	if bP == dn {
		goto ct
	}
	if aD == 0 {
		goto cu
	}
	m.StepsLeft = c - 1
	fR = Fn1064(m, bP, aD)
	a = m.M
	c = m.StepsLeft
	do = fR
cv:
	aE = do
S:
	if aE != 0 {
		goto ck
	}
	Z = 7
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	goto bv
cl:
	Z = 1
	goto i
cm:
	Z = 15
	goto i
cn:
	aB = dk
	goto co
cp:
	dm = aB
	goto cq
cr:
	aC = dm
	goto cs
ct:
	if aD == 0 {
		do = dn
		goto cv
	}
	m.StepsLeft = c - 1
	fQ = Fn1061(m, aD)
	a = m.M
	c = m.StepsLeft
	aE = fQ
	goto S
cu:
	m.StepsLeft = c - 1
	Fn1062(m, bP)
	a = m.M
	c = m.StepsLeft
	aE = 25542640
	goto S
r:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(f1+bS<<2))) = ap
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dy = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	o = dy
	goto bz
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bS = f0
	goto r
bx:
	if n < -1 {
		goto cx
	}
	if n < aF {
		bS = n
		goto r
	}
	dq = 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dr = 0
	if base.B2i32(aa <= dr)|base.B2i32(n < aa) == dr {
		goto cy
	}
	if 1073741823 < aF {
		ab = dq
		goto j
	}
	ds = 1
	dt = aF << (uint(ds) % 32)
	du = n + ds
	if du < dt {
		goto cz
	}
	aG = du
cA:
	if aG < aa {
		goto cB
	}
	dv = aa
cC:
	if 0 < aa {
		goto cD
	}
	aH = aG
cE:
	if 536870911 < aH {
		ab = dq
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = aH << 2
	dw = 25542640
	if bR == dw {
		goto cF
	}
	if aI == 0 {
		goto cG
	}
	m.StepsLeft = c - 1
	fY = Fn1064(m, bR, aI)
	a = m.M
	c = m.StepsLeft
	dx = fY
cH:
	aJ = dx
T:
	if aJ != 0 {
		goto cw
	}
	ab = 7
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	goto by
cx:
	ab = 1
	goto j
cy:
	ab = 15
	goto j
cz:
	aG = dt
	goto cA
cB:
	dv = aG
	goto cC
cD:
	aH = dv
	goto cE
cF:
	if aI == 0 {
		dx = dw
		goto cH
	}
	m.StepsLeft = c - 1
	fX = Fn1061(m, aI)
	a = m.M
	c = m.StepsLeft
	aJ = fX
	goto T
cG:
	m.StepsLeft = c - 1
	Fn1062(m, bR)
	a = m.M
	c = m.StepsLeft
	aJ = 25542640
	goto T
s:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(f8+bU<<2))) = 4101
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dH = f9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	p = dH
	goto bC
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bU = f7
	goto s
bA:
	if o < -1 {
		goto cJ
	}
	if o < aK {
		bU = o
		goto s
	}
	dz = 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dA = 0
	if base.B2i32(ac <= dA)|base.B2i32(o < ac) == dA {
		goto cK
	}
	if 1073741823 < aK {
		ad = dz
		goto k
	}
	dB = 1
	dC = aK << (uint(dB) % 32)
	dD = o + dB
	if dD < dC {
		goto cL
	}
	aL = dD
cM:
	if aL < ac {
		goto cN
	}
	dE = ac
cO:
	if 0 < ac {
		goto cP
	}
	aM = aL
cQ:
	if 536870911 < aM {
		ad = dz
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = aM << 2
	dF = 25542640
	if bT == dF {
		goto cR
	}
	if aN == 0 {
		goto cS
	}
	m.StepsLeft = c - 1
	f5 = Fn1064(m, bT, aN)
	a = m.M
	c = m.StepsLeft
	dG = f5
cT:
	aO = dG
U:
	if aO != 0 {
		goto cI
	}
	ad = 7
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	goto bB
cJ:
	ad = 1
	goto k
cK:
	ad = 15
	goto k
cL:
	aL = dC
	goto cM
cN:
	dE = aL
	goto cO
cP:
	aM = dE
	goto cQ
cR:
	if aN == 0 {
		dG = dF
		goto cT
	}
	m.StepsLeft = c - 1
	f4 = Fn1061(m, aN)
	a = m.M
	c = m.StepsLeft
	aO = f4
	goto U
cS:
	m.StepsLeft = c - 1
	Fn1062(m, bT)
	a = m.M
	c = m.StepsLeft
	aO = 25542640
	goto U
t:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(gf+bW<<2))) = dQ - bz
	gg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dR = gg + dQ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dR
	q = dR
	goto bF
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	ge = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bW = ge
	goto t
bD:
	if p < -1 {
		goto cV
	}
	if p < aP {
		bW = p
		goto t
	}
	dI = 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dJ = 0
	if base.B2i32(ae <= dJ)|base.B2i32(p < ae) == dJ {
		goto cW
	}
	if 1073741823 < aP {
		af = dI
		goto l
	}
	dK = 1
	dL = aP << (uint(dK) % 32)
	dM = p + dK
	if dM < dL {
		goto cX
	}
	aQ = dM
cY:
	if aQ < ae {
		goto cZ
	}
	dN = ae
c0:
	if 0 < ae {
		goto c1
	}
	aR = aQ
c2:
	if 536870911 < aR {
		af = dI
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aS = aR << 2
	dO = 25542640
	if bV == dO {
		goto c3
	}
	if aS == 0 {
		goto c4
	}
	m.StepsLeft = c - 1
	gc = Fn1064(m, bV, aS)
	a = m.M
	c = m.StepsLeft
	dP = gc
c5:
	aT = dP
V:
	if aT != 0 {
		goto cU
	}
	af = 7
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	goto bE
cV:
	af = 1
	goto l
cW:
	af = 15
	goto l
cX:
	aQ = dL
	goto cY
cZ:
	dN = aQ
	goto c0
c1:
	aR = dN
	goto c2
c3:
	if aS == 0 {
		dP = dO
		goto c5
	}
	m.StepsLeft = c - 1
	gb = Fn1061(m, aS)
	a = m.M
	c = m.StepsLeft
	aT = gb
	goto V
c4:
	m.StepsLeft = c - 1
	Fn1062(m, bV)
	a = m.M
	c = m.StepsLeft
	aT = 25542640
	goto V
u:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gm+bY<<2))) = ao
	gn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d0 = gn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	r = d0
	goto bI
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	gl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bY = gl
	goto u
bG:
	if q < -1 {
		goto c7
	}
	if q < aU {
		bY = q
		goto u
	}
	dS = 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dT = 0
	if base.B2i32(ag <= dT)|base.B2i32(q < ag) == dT {
		goto c8
	}
	if 1073741823 < aU {
		ah = dS
		goto m
	}
	dU = 1
	dV = aU << (uint(dU) % 32)
	dW = q + dU
	if dW < dV {
		goto c9
	}
	aV = dW
da:
	if aV < ag {
		goto db
	}
	dX = ag
dc:
	if 0 < ag {
		goto dd
	}
	aW = aV
de:
	if 536870911 < aW {
		ah = dS
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aX = aW << 2
	dY = 25542640
	if bX == dY {
		goto df
	}
	if aX == 0 {
		goto dg
	}
	m.StepsLeft = c - 1
	gj = Fn1064(m, bX, aX)
	a = m.M
	c = m.StepsLeft
	dZ = gj
dh:
	aY = dZ
W:
	if aY != 0 {
		goto c6
	}
	ah = 7
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	goto bH
c7:
	ah = 1
	goto m
c8:
	ah = 15
	goto m
c9:
	aV = dV
	goto da
db:
	dX = aV
	goto dc
dd:
	aW = dX
	goto de
df:
	if aX == 0 {
		dZ = dY
		goto dh
	}
	m.StepsLeft = c - 1
	gi = Fn1061(m, aX)
	a = m.M
	c = m.StepsLeft
	aY = gi
	goto W
dg:
	m.StepsLeft = c - 1
	Fn1062(m, bX)
	a = m.M
	c = m.StepsLeft
	aY = 25542640
	goto W
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 15
	goto a
bK:
	a0 = d3
	goto bL
bM:
	d5 = a0
	goto bN
bO:
	a1 = d5
	goto bP
bQ:
	if a2 == 0 {
		d7 = d6
		goto bS
	}
	m.StepsLeft = c - 1
	gq = Fn1061(m, a2)
	a = m.M
	c = m.StepsLeft
	a3 = gq
	goto P
bR:
	m.StepsLeft = c - 1
	Fn1062(m, bZ)
	a = m.M
	c = m.StepsLeft
	a3 = 25542640
	goto P
bT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto a
bU:
	ea = 2
	b1 = int32(uint32(d9)>>(uint(ea)%32)) - ea
	b2 = 1
	F = 0
di:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = F << 2
	ec = base.B2i32(s <= h)
	if ec == eb {
		goto dj
	}
	a4 = eb
dk:
	ed = 0
	a5 = h | 1
	if a5 < s {
		goto dl
	}
	a6 = ed
dm:
	a7 = h | 2
	if a7 < s {
		goto dn
	}
	a8 = ed
do:
	ee = 0
	a9 = h | 3
	if a9 < s {
		goto dp
	}
	ba = ee
dq:
	bb = h + 4
	if bb < s {
		goto dr
	}
	bc = ee
ds:
	ef = 0
	bd = h + 5
	if bd < s {
		goto dt
	}
	be = ef
du:
	bf = h + 6
	if bf < s {
		goto dv
	}
	bg = ef
dw:
	bh = h + 7
	if bh < s {
		goto dx
	}
	bi = 0
dy:
	if bg != a8 {
		bj = bg - a8
		goto x
	}
	if ba != bi {
		bj = ba - bi
		goto x
	}
	if a4 != bc {
		bj = a4 - bc
		goto x
	}
	if be == a6 {
		aj = b2
		goto y
	}
	bj = be - a6
x:
	if 0 <= bj {
		aj = b2
		goto y
	}
	b3 = 0
	if ec == b3 {
		goto dz
	}
	b4 = s
dA:
	if a5 < b4 {
		goto dB
	}
	b5 = b4
dC:
	if a7 < b5 {
		goto dD
	}
	b6 = b5
dE:
	if a9 < b6 {
		goto dF
	}
	b7 = b6
dG:
	if bb < b7 {
		goto dH
	}
	b8 = b7
dI:
	if bd < b8 {
		goto dJ
	}
	b9 = b8
dK:
	if bf < b9 {
		goto dL
	}
	eg = b9
dM:
	if eg <= bh {
		aj = b3
		goto y
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gZ+bh<<2))) = ba
	aj = b3
y:
	g0 = base.B2i32(F == b1)
	if F == b1 {
		goto dN
	}
	eh = F + 1
dO:
	if base.B2i32(aj&1 == 0)|base.B2i32(F != b1) != 0 {
		b2 = g0 | aj
		F = eh
		goto di
	}
	goto bV
dj:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+h<<2)))
	a4 = gw
	goto dk
dl:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+a5<<2)))
	a6 = gy
	goto dm
dn:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+a7<<2)))
	a8 = gA
	goto do
dp:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+a9<<2)))
	ba = gC
	goto dq
dr:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+bb<<2)))
	bc = gE
	goto ds
dt:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+bd<<2)))
	be = gG
	goto du
dv:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+bf<<2)))
	bg = gI
	goto dw
dx:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ+bh<<2)))
	bi = gK
	goto dy
dz:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gL+h<<2))) = bc
	gM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = gM
	goto dA
dB:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gN+a5<<2))) = be
	gO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b5 = gO
	goto dC
dD:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gP+a7<<2))) = bg
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b6 = gQ
	goto dE
dF:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gR+a9<<2))) = bi
	gS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b7 = gS
	goto dG
dH:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gT+bb<<2))) = a4
	gU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b8 = gU
	goto dI
dJ:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gV+bd<<2))) = a6
	gW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b9 = gW
	goto dK
dL:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(gX+bf<<2))) = a8
	gY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eg = gY
	goto dM
dN:
	eh = 0
	goto dO
z:
	cd = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if cd != 0 {
		goto dP
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bm
	if bm != 0 {
		goto dR
	}
	eo = -1
dS:
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = eo
	goto g
aL:
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	m.StepsLeft = c - 1
	m.T0[g7].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
	en = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if en < g8 {
		goto g
	}
	bm = en
	goto z
X:
	if i == 0 {
		goto g
	}
	goto aN
K:
	if ek <= 0 {
		bm = i
		goto z
	}
	goto X
dT:
	bl = g1 + 12
	cc = 2
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bl-4)))
	if cc+1 < ak {
		goto dV
	}
	el = 0
dW:
	if g2 < el {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 1
	goto X
aM:
	if ak < 3 {
		bm = i
		goto z
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	goto dT
dV:
	g3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	el = g3
	goto dW
dX:
	em = cc + 4
	if ak <= em {
		goto K
	}
	bl = bl + 16
	cc = em
	goto dU
dP:
	g9 = *(*int32)(unsafe.Add(a, uint32(cd)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	m.StepsLeft = c - 1
	m.T0[ha].(func(*base.Module, int32))(m, cd)
	a = m.M
	c = m.StepsLeft
	goto dQ
dR:
	eo = 0
	goto dS
ad:
	hh = *(*int32)(unsafe.Add(a, uint32(ce)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	m.StepsLeft = c - 1
	m.T0[hi].(func(*base.Module, int32))(m, ce)
	a = m.M
	c = m.StepsLeft
	goto ae
ag:
	et = 3
	goto ah
ai:
	hj = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if hj == 1178880342 {
		goto dY
	}
	eu = 0
dZ:
	ev = eu
	goto aj
dY:
	eu = ch
	goto dZ
ak:
	ci = ex
	goto al
am:
	A = ci
	ez = x
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if base.B2i32(eA != 8239)&base.B2i32(eA != 8201) == 0 {
		goto d1
	}
d2:
	eB = A + 2
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(eB))))
	if base.B2i32(eC != 8239)&base.B2i32(eC != 8201) == 0 {
		goto d3
	}
d4:
	eD = A + 4
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	if base.B2i32(eE != 8239)&base.B2i32(eE != 8201) == 0 {
		goto d5
	}
d6:
	eF = A + 6
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	if base.B2i32(eG != 8239)&base.B2i32(eG != 8201) == 0 {
		goto d7
	}
d8:
	cj = ez + 4
	if bn&-4 != cj {
		A = A + 8
		ez = cj
		goto d0
	}
	if ey == 0 {
		goto n
	}
	eH = cj
	goto an
d1:
	hl = 32
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(hl)
	goto d2
d3:
	hm = 32
	*(*uint16)(unsafe.Add(a, uint32(eB))) = uint16(hm)
	goto d4
d5:
	hn = 32
	*(*uint16)(unsafe.Add(a, uint32(eD))) = uint16(hn)
	goto d6
d7:
	ho = 32
	*(*uint16)(unsafe.Add(a, uint32(eF))) = uint16(ho)
	goto d8
ap:
	hp = 32
	*(*uint16)(unsafe.Add(a, uint32(bo))) = uint16(hp)
	goto aq
ar:
	H = 3
	I = f
	goto b
as:
	if eP == 7 {
		goto d9
	}
	eQ = 5
ea:
	bq = eQ
	goto D
d9:
	eQ = 3
	goto ea
at:
	m.StepsLeft = c - 1
	Fn1062(m, j)
	a = m.M
	c = m.StepsLeft
	goto au
}
func Fn7602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, g, c, aL, gG, f, gH, gI, gJ, gK, gL, gM, gN, gO, cA, gP int32
	var cB, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, v, ab, g2 int32
	var cC, l, g3, g4, cD, e, g5, cE, cF, g6, g7, g8, g9, ha, hb, hc int32
	var ac, aM, aN, cG, cH, cI, cJ, cK, aO, cL, cM, cN, aP, hd, he, hf int32
	var C, cO, ao, hg, n, hh, hi, hj, cP, hk, hl, hm, hn, ho, cQ, cR int32
	var D, hp, E, O, hq, hr, cS, cT, aQ, cU, cV, cW, cX, cY, hs, cZ int32
	var c0, ht, c1, hu, aR, aS, c2, hv, c3, c4, hw, hx, c5, hy, hz, hA int32
	var c6, hB, aT, c7, aU, hC, hD, hE, aV, F, c8, aW, hF, c9, da, hG int32
	var ad, hH, hI, db, hJ, dc, r, hK, hL, hM, hN, hO, hP, hQ, hR, hS int32
	var hT, dd, G, de, ae, df, hU, dg, aX, dh, aY, af, di, dj, aZ, dk int32
	var dl, dm, dn, do, hV, dp, dq, hW, dr, hX, a0, a1, ds, hY, dt, du int32
	var hZ, h0, dv, h1, h2, dw, dx, h3, h4, h5, h6, h7, h8, h9, ia, dy int32
	var w, ib, a2, dz, ag, dA, a3, ap, dB, a4, aq, dC, a5, ic, id, ar int32
	var ie, ig, P, Q, ih, ii, a6, dD, dE, a7, dF, dG, dH, dI, dJ, ij int32
	var dK, dL, ik, dM, il, a8, a9, dN, im, dO, dP, in, io, dQ, ip, iq int32
	var ir, dR, is, ba, dS, bb, it, iu, iv, bc, dT, dU, iw, as, ix, iy int32
	var dV, iz, dW, h, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, at, au, iP, dX, dY, bd, dZ, d0, iQ, iR, iS, iT, iU int32
	var iV, iW, d1, iX, d, iY, ah, be, iZ, R, i0, d2, bf, bg, av, i1 int32
	var S, bh, i2, aw, ai, d3, i3, d4, bi, i4, s, i5, o, i6, ax, x int32
	var d5, d6, i7, T, d7, d8, bj, d9, bk, ea, eb, ec, bl, ed, bm, bn int32
	var ee, ef, bo, eg, eh, ay, ei, bp, ej, ek, bq, el, em, en, br, bs int32
	var eo, ep, bt, eq, H, aj, er, es, et, bu, eu, ev, az, ew, ex, bv int32
	var ey, aA, U, z, i8, i9, ez, I, eA, eB, bw, ja, bx, by, bz, eC int32
	var eD, eE, bA, eF, eG, eH, eI, eJ, jb, bB, bC, bD, eK, eL, bE, eM int32
	var eN, eO, eP, bF, eQ, bG, bH, bI, eR, eS, bJ, eT, eU, eV, eW, jc int32
	var bK, bL, bM, eX, eY, eZ, bN, e0, e1, e2, e3, e4, p, e5, e6, e7 int32
	var e8, e9, fa, bO, fb, bP, fc, aB, V, A, jd, je, fd, J, fe, ff int32
	var bQ, jf, bR, bS, bT, fg, fh, fi, bU, fj, fk, fl, fm, fn, jg, bV int32
	var bW, bX, fo, fp, bY, fq, fr, fs, ft, bZ, fu, b0, b1, b2, fv, fw int32
	var b3, fx, fy, fz, fA, jh, b4, b5, b6, fB, fC, fD, b7, fE, fF, fG int32
	var fH, fI, q, fJ, fK, fL, fM, ak, ji, jj, jk, jl, jm, b8, fN, jn int32
	var fO, fP, jo, jp, fQ, jq, jr, fR, al, aC, fS, js, jt, b9, ju, jv int32
	var fT, jw, jx, fU, jy, fV, W, jz, jA, jB, jC, jD, aD, aE, jE, fW int32
	var fX, ca, fY, fZ, f0, cb, cc, cd, aF, am, f1, f2, ce, f3, f4, f5 int32
	var f6, f7, jF, f8, f9, jG, ga, jH, cf, aG, gb, gc, jI, j, aH, K int32
	var gd, cg, X, ge, jJ, jK, gf, ch, ci, cj, gg, jL, jM, jN, jO, jP int32
	var gh, jQ, ck, jR, jS, cl, gi, cm, cn, co, aI, an, gj, gk, cp, gl int32
	var gm, gn, gp, gq, jT, gr, gs, jU, gt, jV, cq, aJ, gu, gv, jW, k int32
	var aK, L, gw, cr, Y, gx, jX, jY, gy, cs, ct, cu, gz, jZ, j0, j1 int32
	var j2, j3, gA, j4, cv, j5, j6, cw, j7, j8, j9, ka, gB, t, u, y int32
	var Z, aa int32
	var gC, cx, kb, B, N, kc, cy, gD, kd, cz, gE, ke, kf, kg, kh, ki int64
	var gF, kj, kk, kl, km, kn, ko, kp int64
	i = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	if l1 != 0 {
		goto U
	}
	aL = 8637704
V:
	gC = *(*int64)(unsafe.Add(a, uint32(aL)))
	if gC&-4294967296 == -489626271744 {
		goto W
	}
	gG = m.G0
	f = gG - 16
	m.G0 = f
	cx = *(*int64)(unsafe.Add(a, uint32(aL)))
	if cx&-4294967296 == -498216206336 {
		goto X
	}
	B = cx
Y:
	N = B & -4294967296
	if N != -541165879296 {
		goto Z
	}
	m.StepsLeft = b - 1
	gL = Fn1778(m, l0, base.I32_wrap_i64(B), 0)
	a = m.M
	b = m.StepsLeft
	v = gL
e:
	m.G0 = f + 16
	ab = v
aa:
	if ab == 0 {
		Z = c
		aa = i
		goto l
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if g2&16 == 0 {
		goto ab
	}
	l = ab
ac:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch g3 - 4 {
	case 0:
		goto ad
	default:
	case 4:
		goto ae
	case 5:
		goto af
	case 11:
		goto ag
	}
a:
	m.StepsLeft = b - 1
	cl = Fn5450(m, l0, l, 34)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		Z = c
		aa = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	m.StepsLeft = b - 1
	Fn11038(m, l0, 536, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	Z = c
	aa = i
l:
	m.G0 = Z - -64
	m.StepsLeft = b
	return aa
o:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aL = l2 + 16
	goto V
W:
	ab = base.I32_wrap_i64(gC)
	goto aa
ah:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2])))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+1300))
	v = g1
	goto e
ai:
	gX = *(*int32)(unsafe.Add(a, uint32(f)))
	gY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gY
	v = 0
	goto e
X:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gH
	m.StepsLeft = b - 1
	gI = Fn6869(m, l0, 3, f+8)
	a = m.M
	b = m.StepsLeft
	if gI == 0 {
		goto ai
	}
	kb = *(*int64)(unsafe.Add(a, uint32(f)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(f)))
	gK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	B = kb
	goto Y
aj:
	if uint64(B) <= 18446743528248705023 {
		goto ak
	}
	if N <= -493921239041 {
		goto al
	}
	if N != -493921239040 {
		goto am
	}
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(B)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 32
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gQ
	m.StepsLeft = b - 1
	gR = Fn5390(m, l0, f+8, 10)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, uint32(f)))
	gT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	v = gR
	goto e
Z:
	if N != -489626271744 {
		goto aj
	}
	v = base.I32_wrap_i64(B)
	goto e
ak:
	m.StepsLeft = b - 1
	gM = Fn1790(m, l0, base.F64_reinterpret_i64(B), 10)
	a = m.M
	b = m.StepsLeft
	v = gM
	goto e
H:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[2])))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+2112))
	v = gW
	goto e
al:
	if N == -532575944704 {
		goto ah
	}
	if N != -515396075520 {
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[2])))
	if base.I32_wrap_i64(B) != 0 {
		goto an
	}
	cA = 544
ao:
	gP = *(*int32)(unsafe.Add(a, uint32(gO+cA)))
	v = gP
	goto e
an:
	cA = 1876
	goto ao
am:
	if N != -485331304448 {
		goto H
	}
	cB = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, cB)
	a = m.M
	b = m.StepsLeft
	v = cB
	goto e
ab:
	m.StepsLeft = b - 1
	cC = Fn5955(m, ab, l0)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		Z = c
		aa = i
		goto l
	}
	l = cC
	goto ac
d:
	if t == 0 {
		Z = u
		aa = y
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(t) | -498216206336
	Z = u
	aa = 1
	goto l
I:
	if G != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25494944
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ka
	gB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gB == 4 {
		t = cw
		u = c
		y = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, gB)
	a = m.M
	b = m.StepsLeft
	t = cw
	u = c
	y = i
	goto d
s:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6
	t = cv
	u = c
	y = i
	goto d
J:
	gi = 0
	cm = gi
	cn = i
	co = 25526992
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(co)))
	m.StepsLeft = b - 1
	an = Fn1018(m, aI)
	a = m.M
	b = m.StepsLeft
	if uint32(an) <= 2 {
		goto as
	}
	if uint32(an) < 1073741823 {
		goto g
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	gr = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jT + gr
	gs = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, gs)
	a = m.M
	b = m.StepsLeft
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jU - gr
	aJ = gs
at:
	if aJ == 0 {
		cv = gi
		goto s
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(gv-16)))
	*(*int64)(unsafe.Add(a, uint32(cm+gv))) = base.I64_extend_i32_u(aJ) | -489626271744
	k = *(*int32)(unsafe.Add(a, uint32(aJ&-1048576)))
	if k != 0 {
		goto au
	}
av:
	gA = cn + 1
	if gA != 78 {
		cm = cm + 8
		cn = gA
		co = co + 4
		goto ar
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cv = j4
	goto s
t:
	jR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jS
	t = ck
	u = c
	y = i
	goto d
K:
	f0 = 0
	cb = f0
	cc = i
	cd = 25527304
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.StepsLeft = b - 1
	am = Fn1018(m, aF)
	a = m.M
	b = m.StepsLeft
	if uint32(am) <= 2 {
		goto ax
	}
	if uint32(am) < 1073741823 {
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	f8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jF + f8
	f9 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, f9)
	a = m.M
	b = m.StepsLeft
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jG - f8
	aG = f9
ay:
	if aG == 0 {
		ck = f0
		goto t
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(gc-16)))
	*(*int64)(unsafe.Add(a, uint32(cb+gc))) = base.I64_extend_i32_u(aG) | -489626271744
	j = *(*int32)(unsafe.Add(a, uint32(aG&-1048576)))
	if j != 0 {
		goto az
	}
aA:
	gh = cc + 1
	if gh != 45 {
		cb = cb + 8
		cc = gh
		cd = cd + 4
		goto aw
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ck = jQ
	goto t
L:
	cw = 0
	goto I
ad:
	jy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if fV&64 != 0 {
		goto aB
	}
	W = jy
aC:
	if fV&1024 == 0 {
		goto aD
	}
	jD = *(*int32)(unsafe.Add(a, uint32(W)))
	if jD != 1953066613 {
		goto a
	}
aE:
	aD = 0
	m.StepsLeft = b - 1
	aE = Fn1181(m, l0, 45, aD, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + -52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jE
	if aE == aD {
		ck = aD
		goto t
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(fW-12)))
	if 45 <= uint32(fX) {
		goto K
	}
	ca = fW + fX<<3
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ca))) = -506806140927
	fY = ca + 8
	fZ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if fY != fZ+360 {
		ca = fY
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(fZ-12))) = 45
	goto K
M:
	d1 = 0
	iX = m.G0
	d = iX - 48
	m.G0 = d
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25494944
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = iY
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	be = ah + 7312
	m.StepsLeft = b - 1
	iZ = Fn7720(m, be, l0)
	a = m.M
	b = m.StepsLeft
	if iZ != 0 {
		goto aG
	}
	fT = d1
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25494944
	jw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jx
	fU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if fU != 4 {
		goto aI
	}
aJ:
	m.G0 = d + 48
	t = fT
	u = c
	y = i
	goto d
aK:
	kp = *(*int64)(unsafe.Add(a, uint32(e)))
	if kp != 7308901679308302708 {
		goto a
	}
	goto M
aL:
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if iQ != 105 {
		goto a
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if iR != 109 {
		goto a
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if iS != 101 {
		goto a
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if iT != 90 {
		goto a
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if iU != 111 {
		goto a
	}
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if iV != 110 {
		goto a
	}
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if iW == 101 {
		goto M
	}
	goto a
ag:
	iz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if dW&64 != 0 {
		goto aM
	}
	h = iz
aN:
	if dW&1024 == 0 {
		goto aO
	}
	kn = *(*int64)(unsafe.Add(a, uint32(h)))
	ko = *(*int64)(unsafe.Add(a, uint32(h+7)))
	if kn^7956015996495295854|(ko^7882834762087491438) != 0 {
		goto a
	}
aP:
	at = 0
	m.StepsLeft = b - 1
	au = Fn1181(m, l0, 78, at, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + -52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iP
	if au == at {
		cv = at
		goto s
	}
	dX = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(dX-12)))
	if 78 <= uint32(dY) {
		goto J
	}
	bd = dX + dY<<3
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bd))) = -506806140927
	dZ = bd + 8
	d0 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if dZ != d0+624 {
		bd = dZ
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d0-12))) = 78
	goto J
N:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -48
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dy
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25494944
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ia
	m.StepsLeft = b - 1
	w = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	as = dy
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25494944
	ix = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iy
	dV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dV == 4 {
		t = as
		u = c
		y = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, dV)
	a = m.M
	b = m.StepsLeft
	t = as
	u = c
	y = i
	goto d
aT:
	kj = *(*int64)(unsafe.Add(a, uint32(e)))
	if kj != 8746956283274491235 {
		goto aK
	}
	goto N
aU:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if h4 != 114 {
		goto a
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if h5 != 114 {
		goto a
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if h6 != 101 {
		goto a
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if h7 != 110 {
		goto a
	}
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if h8 != 99 {
		goto a
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if h9 == 121 {
		goto N
	}
	goto a
af:
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	if dc&64 != 0 {
		goto aV
	}
	r = hJ
aW:
	if dc&1024 == 0 {
		goto aX
	}
	kg = *(*int64)(unsafe.Add(a, uint32(r)))
	kh = int64(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if kg^8028075772544315235|(kh^110) != 0 {
		goto a
	}
aY:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -48
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25494944
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hT
	dd = g + -40
	m.StepsLeft = b - 1
	G = Fn239(m)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if de != 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	h3 = Fn7450(m, l0, dd)
	a = m.M
	b = m.StepsLeft
	cw = h3
	goto I
ae:
	g4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if cD&64 != 0 {
		goto a1
	}
	e = g4
a2:
	if cD&1024 == 0 {
		goto a3
	}
	kc = *(*int64)(unsafe.Add(a, uint32(e)))
	if kc != 8241979218375500131 {
		goto aT
	}
a4:
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + -48
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25494944
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	m.StepsLeft = b - 1
	aM = Fn10780(m, 8637602, ac, g+-24)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aN == 7 {
		goto a5
	}
	cG = 4
a6:
	cH = 0
	if cH < aN {
		goto a7
	}
	cI = cH
a8:
	switch cI - 1 {
	case 0, 2:
		goto a9
	case 1:
		goto ba
	case 3:
		goto bb
	default:
	}
	cJ = g + -40
	cK = 0
	if aN <= cK {
		goto bc
	}
	aO = cK
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 8589934591
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g + -56
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cL
	if aO == cL {
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if cM == 0 {
		goto f
	}
	cN = g + -8
	m.StepsLeft = b - 1
	aP = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, aM, cN, g+-4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	if aP == 0 {
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < hd {
		goto f
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if he == 0 {
		goto o
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hf + 1
	C = aP
	cy = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = 8537536
	ao = 0
	hg = m.G0
	n = hg - 48
	m.G0 = n
	if 0|base.B2i32(C == ao) != 0 {
		D = ao
		goto p
	}
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if hh == 0 {
		D = ao
		goto p
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if hi == 0 {
		D = ao
		goto p
	}
	m.StepsLeft = b - 1
	hj = Fn1018(m, cO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = hj
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cO
	gD = base.I64_extend_i32_u(C) | base.I64_extend_i32_u(cP)<<32
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gD
	kd = *(*int64)(unsafe.Add(a, uint32(n)+28))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = kd
	*(*int64)(unsafe.Add(a, uint32(n))) = gD
	m.StepsLeft = b - 1
	Fn8650(m, n+36, n+8, n)
	a = m.M
	b = m.StepsLeft
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	if hk == 1 {
		goto bf
	}
	m.StepsLeft = b - 1
	hm = Fn8657(m, C, cP)
	a = m.M
	b = m.StepsLeft
	if hm != 0 {
		cR = C
		goto P
	}
	hn = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	if ho&1 != 0 {
		goto bg
	}
	cQ = 0
bh:
	D = cQ
p:
	m.G0 = n + 48
	if D == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	hp = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	cz = base.I64_extend_i32_u(D) << 32
	gE = cy | base.I64_extend_i32_u(hp)
bj:
	E = base.I32_wrap_i64(int64(uint64(cz) >> 32))
	O = base.I32_wrap_i64(gE)
	switch O - 7 {
	case 0:
		goto bk
	default:
	case 5:
		goto bl
	}
Q:
	if uint32(O) <= 2 {
		goto bm
	}
	if uint32(O) < 1073741823 {
		goto i
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hs + cZ
	c0 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, c0)
	a = m.M
	b = m.StepsLeft
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ht - cZ
	aS = c0
bn:
	if aS == 0 {
		aV = i
		goto u
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c2 == hv {
		goto bo
	}
	c5 = c2
bp:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(hy+c5<<2))) = aS
	hz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hz + 1
R:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if hA == 0 {
		goto bq
	}
br:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c6
	hB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(hB)))
	if aT == c6 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if c7 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aU = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, aT, cN, g+-4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU
	if aU == 0 {
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < hC {
		goto f
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if hD == 0 {
		goto o
	}
	hE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hE + 1
	C = aU
	cy = cz
	goto be
a1:
	e = l + 8
	goto a2
a3:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	cE = g5 - 99
	if cE != 0 {
		goto bs
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if cF == 117 {
		goto aU
	}
	if cF != 97 {
		goto a
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if g6 != 108 {
		goto a
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if g7 != 101 {
		goto a
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if g8 != 110 {
		goto a
	}
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if g9 != 100 {
		goto a
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if ha != 97 {
		goto a
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if hb == 114 {
		goto a4
	}
	goto a
bs:
	if cE == 17 {
		goto aL
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25494944
	hH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if db == 4 {
		t = ad
		u = c
		y = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	t = ad
	u = c
	y = i
	goto d
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	ad = ac
	goto q
ba:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = ac
	goto q
a5:
	cG = 2
	goto a6
a7:
	cI = cG
	goto a8
bc:
	aO = aM
	goto bd
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if c8 != 0 {
		goto bt
	}
	if F == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
v:
	da = 0
	if aV == da {
		ad = da
		goto q
	}
	m.StepsLeft = b - 1
	hG = Fn7450(m, l0, cJ)
	a = m.M
	b = m.StepsLeft
	ad = hG
	goto q
f:
	aV = 1
	goto u
P:
	D = cR
	goto p
bf:
	hl = *(*int32)(unsafe.Add(a, uint32(n)+36))
	cR = hl
	goto P
bg:
	cQ = hn
	goto bh
bi:
	cz = 4294967296
	gE = cy
	goto bj
bl:
	ke = *(*int64)(unsafe.Add(a, uint32(E)))
	kf = int64(*(*uint32)(unsafe.Add(a, uint32(E+8))))
	if ke^3270573672907961193|(kf^1634953074) == 0 {
		goto R
	}
	goto Q
bk:
	hq = *(*int32)(unsafe.Add(a, uint32(E)))
	hr = *(*int32)(unsafe.Add(a, uint32(E+3)))
	if hq^1634497385|(hr^1667853665) != 0 {
		goto Q
	}
	goto R
w:
	aS = aR
	goto bn
i:
	m.StepsLeft = b - 1
	hu = Fn5977(m, l0, E, O, 0)
	a = m.M
	b = m.StepsLeft
	aR = hu
	goto w
bu:
	c1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[22])))
	if c1 != 0 {
		aR = c1
		goto w
	}
	goto i
bm:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if O == 0 {
		goto bu
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[6])))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if O == 1 {
		goto bv
	}
	if base.I32_extend8_s(aQ) < 0 {
		goto i
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[23]))))
	if cU == 255 {
		goto i
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	if cV < 0 {
		goto i
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[23]))))
	if cW == 255 {
		goto i
	}
	cX = cT + cU<<8 + cW<<2
bw:
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY == 0 {
		goto i
	}
	aR = cY
	goto w
bv:
	cX = cT + aQ<<2 + 16384
	goto bw
bo:
	c3 = 1
	c4 = 3
	m.StepsLeft = b - 1
	hw = Fn11042(m, cJ, c3, 2, c4, c4, 268435455, 4, c3)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		aV = i
		goto u
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c5 = hx
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 8589934591
	goto br
bt:
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.B2i32(aW == 0)|base.B2i32(aW == 25542640) != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	hF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c9 = hF
by:
	m.StepsLeft = b - 1
	m.T0[c9].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	goto v
bx:
	c9 = c8
	goto by
aV:
	r = l + 8
	goto aW
aX:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if hK != 99 {
		goto a
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if hL != 111 {
		goto a
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if hM != 108 {
		goto a
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if hN != 108 {
		goto a
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	if hO != 97 {
		goto a
	}
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	if hP != 116 {
		goto a
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	if hQ != 105 {
		goto a
	}
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(r)+14)))
	if hR != 111 {
		goto a
	}
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if hS == 110 {
		goto aY
	}
	goto a
aZ:
	ae = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(ae) < uint32(df) {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn237(m, ae, df, 21518956)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	goto a0
bC:
	if aX != 0 {
		goto bD
	}
	dh = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dh
	gF = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aY = base.I32_wrap_i64(int64(uint64(gF) >> 32))
	af = base.I32_wrap_i64(gF)
	if uint32(af) <= 2 {
		goto bF
	}
	if uint32(af) < 1073741823 {
		goto j
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hV + dp
	dq = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, dq)
	a = m.M
	b = m.StepsLeft
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = hW - dp
	a1 = dq
bG:
	if a1 == 0 {
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ds == hY {
		goto bH
	}
	dv = ds
bI:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(h1+dv<<2))) = a1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h2 + dw
	dx = ae + dw
	if de != dx {
		ae = dx
		goto bz
	}
	goto bB
bA:
	hU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dg = 3
	aX = hU + ae<<(uint(dg)%32)
	ki = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(g+-24))) = 8 - int32(uint32(base.I32_wrap_i64(base.I64_clz(ki)))>>(uint(dg)%32))
	goto bC
bD:
	dh = aX
	goto bE
x:
	a1 = a0
	goto bG
j:
	m.StepsLeft = b - 1
	hX = Fn5977(m, l0, aY, af, 0)
	a = m.M
	b = m.StepsLeft
	a0 = hX
	goto x
bJ:
	dr = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[22])))
	if dr != 0 {
		a0 = dr
		goto x
	}
	goto j
bF:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if af == 0 {
		goto bJ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[6])))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if af == 1 {
		goto bK
	}
	if base.I32_extend8_s(aZ) < 0 {
		goto j
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23]))))
	if dk == 255 {
		goto j
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aY)+1)))
	if dl < 0 {
		goto j
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[23]))))
	if dm == 255 {
		goto j
	}
	dn = dj + dk<<8 + dm<<2
bL:
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if do == 0 {
		goto j
	}
	a0 = do
	goto x
bK:
	dn = dj + aZ<<2 + 16384
	goto bL
bH:
	dt = 1
	du = 3
	m.StepsLeft = b - 1
	hZ = Fn11042(m, dd, dt, 2, du, du, 268435455, 4, dt)
	a = m.M
	b = m.StepsLeft
	if hZ == 0 {
		goto L
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dv = h0
	goto bI
bM:
	dz = g + -40
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a2
	*(*int64)(unsafe.Add(a, uint32(a2))) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 8589934591
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g + -56
	ag = g + -8
	dA = 308
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if uint32(ap) <= uint32(dA) {
		goto bN
	}
	dB = ap
bO:
	a4 = ap
	aq = ap<<3 + 25796464
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == dB {
		goto bQ
	}
	dC = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = dC
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a5 != 2147483647 {
		goto bR
	}
bS:
	if ag != 0 {
		goto bT
	}
bU:
	id = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = id
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ar
	if ar == 0 {
		goto m
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ie == 0 {
		goto o
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ig + 1
	P = ar
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Q == 3 {
		goto bX
	}
bY:
	a6 = 0
	if uint32(Q) <= 2 {
		goto bZ
	}
	if uint32(Q) < 1073741823 {
		goto k
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ij + dK
	dL = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, dL)
	a = m.M
	b = m.StepsLeft
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ik - dK
	a9 = dL
b0:
	if a9 == 0 {
		bc = a6
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	im = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dN == im {
		goto b1
	}
	dQ = dN
b2:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ip+dQ<<2))) = a9
	iq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iq + 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ir != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 8589934591
S:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dR
	is = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(is)))
	if ba == dR {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if dS == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bb = m.T0[dS].(func(*base.Module, int32, int32, int32) int32)(m, ba, ag, g+-4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bb
	if bb == 0 {
		goto m
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < it {
		goto m
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if iu == 0 {
		goto o
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iv + 1
	P = bb
	goto bW
aR:
	ib = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = ib
	kk = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = kk
	kl = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = kl
	km = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(w))) = km
	m.StepsLeft = b - 1
	a2 = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto aS
bN:
	dB = dA
	goto bO
bQ:
	if ag != 0 {
		goto b3
	}
b4:
	ar = 0
	goto bV
bR:
	ic = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if ic&a5 != a5 {
		a4 = dC
		aq = aq + 8
		goto bP
	}
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 3
	goto bU
b3:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	goto b4
y:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dT != 0 {
		goto b5
	}
b6:
	dU = 0
	if bc == dU {
		as = dU
		goto O
	}
	m.StepsLeft = b - 1
	iw = Fn7450(m, l0, dz)
	a = m.M
	b = m.StepsLeft
	as = iw
	goto O
m:
	bc = 1
	goto y
bX:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	if ih^21324|(ii^77) == 0 {
		goto S
	}
	goto bY
z:
	a9 = a8
	goto b0
k:
	m.StepsLeft = b - 1
	il = Fn5977(m, l0, P, Q, a6)
	a = m.M
	b = m.StepsLeft
	a8 = il
	goto z
b7:
	dM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[22])))
	if dM != 0 {
		a8 = dM
		goto z
	}
	goto k
bZ:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if Q == 0 {
		goto b7
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[6])))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == 1 {
		goto b8
	}
	if base.I32_extend8_s(a7) < 0 {
		goto k
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[23]))))
	if dF == 255 {
		goto k
	}
	dG = int32(*(*int8)(unsafe.Add(a, uint32(P)+1)))
	if dG < 0 {
		goto k
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[23]))))
	if dH == 255 {
		goto k
	}
	dI = dE + dF<<8 + dH<<2
b9:
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if dJ == 0 {
		goto k
	}
	a8 = dJ
	goto z
b8:
	dI = dE + a7<<2 + 16384
	goto b9
b1:
	dO = 1
	dP = 3
	m.StepsLeft = b - 1
	in = Fn11042(m, dz, dO, 2, dP, dP, 268435455, 4, dO)
	a = m.M
	b = m.StepsLeft
	if in == 0 {
		bc = a6
		goto y
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dQ = io
	goto b2
b5:
	m.StepsLeft = b - 1
	Fn8586(m, dT)
	a = m.M
	b = m.StepsLeft
	goto b6
aM:
	h = l + 8
	goto aN
aO:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if iA != 110 {
		goto a
	}
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if iB != 117 {
		goto a
	}
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if iC != 109 {
		goto a
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if iD != 98 {
		goto a
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if iE != 101 {
		goto a
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if iF != 114 {
		goto a
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if iG != 105 {
		goto a
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+14)))
	if iH != 110 {
		goto a
	}
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if iI != 103 {
		goto a
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+18)))
	if iJ != 83 {
		goto a
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if iK != 121 {
		goto a
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+22)))
	if iL != 115 {
		goto a
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+24)))
	if iM != 116 {
		goto a
	}
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+26)))
	if iN != 101 {
		goto a
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(h)+28)))
	if iO == 109 {
		goto aP
	}
	goto a
aG:
	R = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[29]))))
	if R != 0 {
		goto ca
	}
	d2 = 0
cb:
	bf = d2 << 2
	bg = R + bf
	av = bg + bf
	if R == 0 {
		goto cc
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1 < uint32(i1) {
		aw = R
		ai = bg
		goto A
	}
	S = R + 4
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = S + bf
	if uint32(av) <= uint32(bh) {
		aw = S
		ai = bh
		goto A
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(i2) < 2 {
		S = S + 4
		goto cd
	}
	aw = S
	ai = bh
A:
	d3 = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 24
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i3
	if ai != av {
		goto ce
	}
cf:
	m.StepsLeft = b - 1
	jt = Fn7450(m, l0, d3)
	a = m.M
	b = m.StepsLeft
	b9 = jt
T:
	ju = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jv
	fT = b9
	goto aH
ca:
	d2 = int32(1) << (uint(32-i0) % 32)
	goto cb
cc:
	aw = 0
	ai = bg
	goto A
ce:
	d4 = aw
	bi = ai
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i4
	s = 0
	i5 = m.G0
	o = i5 - 32
	m.G0 = o
	m.StepsLeft = b - 1
	i6 = Fn7720(m, be, l0)
	a = m.M
	b = m.StepsLeft
	if i6 != 0 {
		goto ch
	}
	b8 = s
ci:
	m.G0 = o + 32
	if b8 == 0 {
		b9 = s
		goto T
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	jn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fN == jn {
		goto cj
	}
	fQ = fN
ck:
	jq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(jq+fQ<<2))) = b8
	jr = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jr + 1
	fR = 4
	al = bi + fR
	aC = d4 + fR
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(av) <= uint32(al) {
		goto cm
	}
	fS = 4
	js = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(js) < 2 {
		al = al + fS
		aC = aC + fS
		goto cl
	}
cm:
	if al != av {
		d4 = aC
		bi = al
		goto cg
	}
	goto cf
ch:
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	d5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	d6 = int32(uint32(d5)>>10) & 1
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(d6)
	i7 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if d5&64 != 0 {
		goto cn
	}
	T = i7
co:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	if d6 != 0 {
		goto cp
	}
	if x == 0 {
		H = s
		goto n
	}
	if x != 1 {
		goto cq
	}
	eo = s
	ep = s
cr:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(T+ep<<1))))
	if uint32((bt-97)&65535) < 26 {
		goto cs
	}
	eq = bt
ct:
	H = (eq&65535 ^ base.I32_rotl(eo, int32(5))) * -1640531527
n:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[29]))))
	es = 32 - er
	if aj != 0 {
		goto cu
	}
	et = 0
cv:
	bu = aj + et<<2
	eu = -2
	ev = H * -1640531527
	if uint32(ev) <= 1 {
		goto cw
	}
	az = ev & eu
cx:
	ew = int32(uint32(az) >> (uint(er) % 32))
	ex = ew << 2
	bv = bu + ex
	ey = *(*int32)(unsafe.Add(a, uint32(ex+aj)))
	if ey == 0 {
		ak = bv
		goto r
	}
	if az == ey&-2 {
		goto cy
	}
cz:
	e5 = -1
	e6 = int32(int64(e5<<(uint(es)%32)) ^ int64(e5))
	e7 = e6 & (ew + 1)
	e8 = e7 << 2
	e9 = bu + e8
	fa = *(*int32)(unsafe.Add(a, uint32(e8+aj)))
	if fa == 0 {
		ak = e9
		goto r
	}
	bO = 2
	fb = fa
	bP = e9
	fc = e7
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == fb&-2 {
		goto cB
	}
cC:
	fJ = (bO + fc) & e6
	fK = fJ << 2
	fL = bu + fK
	fM = *(*int32)(unsafe.Add(a, uint32(fK+aj)))
	if fM != 0 {
		bO = bO + 1
		fb = fM
		bP = fL
		fc = fJ
		goto cA
	}
	ak = fL
r:
	ji = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jj
	m.StepsLeft = b - 1
	jk = Fn7721(m, be, l0, o+20)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jm
	b8 = jk
	goto ci
cn:
	T = ax + 8
	goto co
cp:
	if x == 0 {
		H = s
		goto n
	}
	d7 = 0
	if x != 1 {
		goto cD
	}
	ee = s
	ef = d7
cE:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ef+T))))
	if uint32((bo-97)&255) < 26 {
		goto cF
	}
	eg = bo
cG:
	H = (eg&255 ^ base.I32_rotl(ee, int32(5))) * -1640531527
	goto n
cD:
	d8 = s
	bj = d7
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = bj + T
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if uint32((bk-97)&255) < 26 {
		goto cI
	}
	ea = bk
cJ:
	eb = 255
	ec = 5
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d9+1))))
	if uint32((bl-97)&eb) < 26 {
		goto cK
	}
	ed = bl
cL:
	bm = (base.I32_rotl((ea&eb^base.I32_rotl(d8, ec))*-1640531527, ec) ^ ed&255) * -1640531527
	bn = bj + 2
	if x&-2 != bn {
		d8 = bm
		bj = bn
		goto cH
	}
	if x&1 == 0 {
		H = bm
		goto n
	}
	ee = bm
	ef = bn
	goto cE
cI:
	ea = bk - 32
	goto cJ
cK:
	ed = bl - 32
	goto cL
cF:
	eg = bo - 32
	goto cG
cq:
	eh = s
	ay = T
	ei = s
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ay+2))))
	if uint32((bp-97)&65535) < 26 {
		goto cN
	}
	ej = bp
cO:
	ek = 65535
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if uint32((bq-97)&ek) < 26 {
		goto cP
	}
	el = bq
cQ:
	em = 5
	en = -1640531527
	br = (ej&ek ^ base.I32_rotl((el&65535^base.I32_rotl(eh, em))*en, em)) * en
	bs = ei + 2
	if x&-2 != bs {
		eh = br
		ay = ay + 4
		ei = bs
		goto cM
	}
	if x&1 == 0 {
		H = br
		goto n
	}
	eo = br
	ep = bs
	goto cr
cN:
	ej = bp - 32
	goto cO
cP:
	el = bq - 32
	goto cQ
cs:
	eq = bt - 32
	goto ct
cu:
	et = int32(1) << (uint(es) % 32)
	goto cv
cw:
	az = eu
	goto cx
cy:
	aA = *(*int32)(unsafe.Add(a, uint32(bv)))
	U = o + 12
	z = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if z != i8 {
		p = 0
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ez&64 != 0 {
		goto cR
	}
	I = i9
cS:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if ez&1024 != 0 {
		goto cT
	}
	bF = 1
	if eA&bF != 0 {
		goto cU
	}
	if z == 0 {
		p = bF
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(U)))
	bK = I
	bL = jc
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	if uint32((bM-97)&65535) < 26 {
		goto cW
	}
	eX = bM
cX:
	eY = 65535
	eZ = eX & eY
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if uint32((bN-97)&eY) < 26 {
		goto cY
	}
	e0 = bN
cZ:
	e1 = e0 & 65535
	e2 = base.B2i32(eZ == e1)
	if e1 != eZ {
		p = e2
		goto b
	}
	e3 = 2
	e4 = bK + e3
	if uint32(e4) < uint32(I+z<<1) {
		bK = e4
		bL = bL + e3
		goto cV
	}
	p = e2
b:
	if p != 0 {
		ak = bv
		goto r
	}
	goto cz
cR:
	I = aA + 8
	goto cS
cT:
	eB = I + z
	bw = 1
	if eA&bw != 0 {
		goto c0
	}
	if z == 0 {
		p = bw
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(U)))
	bB = I
	bC = jb
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if uint32((bD-97)&65535) < 26 {
		goto c2
	}
	eK = bD
c3:
	eL = eK & 65535
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if uint32((bE-97)&255) < 26 {
		goto c4
	}
	eM = bE
c5:
	eN = eM & 255
	eO = base.B2i32(eL == eN)
	if eN != eL {
		p = eO
		goto b
	}
	eP = bB + 1
	if uint32(eP) < uint32(eB) {
		bB = eP
		bC = bC + 2
		goto c1
	}
	p = eO
	goto b
c0:
	if z == 0 {
		p = bw
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(U)))
	bx = I
	by = ja
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if uint32((bz-97)&255) < 26 {
		goto c7
	}
	eC = bz
c8:
	eD = 255
	eE = eC & eD
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32((bA-97)&eD) < 26 {
		goto c9
	}
	eF = bA
da:
	eG = eF & 255
	eH = base.B2i32(eE == eG)
	if eG != eE {
		p = eH
		goto b
	}
	eI = 1
	eJ = bx + eI
	if uint32(eJ) < uint32(eB) {
		bx = eJ
		by = by + eI
		goto c6
	}
	p = eH
	goto b
c7:
	eC = bz - 32
	goto c8
c9:
	eF = bA - 32
	goto da
c2:
	eK = bD - 32
	goto c3
c4:
	eM = bE - 32
	goto c5
cU:
	if z == 0 {
		p = bF
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	bG = I
	bH = eQ
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if uint32((bI-97)&65535) < 26 {
		goto dc
	}
	eR = bI
dd:
	eS = eR & 65535
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if uint32((bJ-97)&255) < 26 {
		goto de
	}
	eT = bJ
df:
	eU = eT & 255
	eV = base.B2i32(eS == eU)
	if eU != eS {
		p = eV
		goto b
	}
	eW = bH + 1
	if uint32(eW) < uint32(eQ+z) {
		bG = bG + 2
		bH = eW
		goto db
	}
	p = eV
	goto b
dc:
	eR = bI - 32
	goto dd
de:
	eT = bJ - 32
	goto df
cW:
	eX = bM - 32
	goto cX
cY:
	e0 = bN - 32
	goto cZ
cB:
	aB = *(*int32)(unsafe.Add(a, uint32(bP)))
	V = o + 12
	A = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if A != jd {
		q = 0
		goto c
	}
	je = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if fd&64 != 0 {
		goto dg
	}
	J = je
dh:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if fd&1024 != 0 {
		goto di
	}
	bZ = 1
	if fe&bZ != 0 {
		goto dj
	}
	if A == 0 {
		q = bZ
		goto c
	}
	jh = *(*int32)(unsafe.Add(a, uint32(V)))
	b4 = J
	b5 = jh
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if uint32((b6-97)&65535) < 26 {
		goto dl
	}
	fB = b6
dm:
	fC = 65535
	fD = fB & fC
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if uint32((b7-97)&fC) < 26 {
		goto dn
	}
	fE = b7
do:
	fF = fE & 65535
	fG = base.B2i32(fD == fF)
	if fF != fD {
		q = fG
		goto c
	}
	fH = 2
	fI = b4 + fH
	if uint32(fI) < uint32(J+A<<1) {
		b4 = fI
		b5 = b5 + fH
		goto dk
	}
	q = fG
c:
	if q != 0 {
		ak = bP
		goto r
	}
	goto cC
dg:
	J = aB + 8
	goto dh
di:
	ff = J + A
	bQ = 1
	if fe&bQ != 0 {
		goto dp
	}
	if A == 0 {
		q = bQ
		goto c
	}
	jg = *(*int32)(unsafe.Add(a, uint32(V)))
	bV = J
	bW = jg
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if uint32((bX-97)&65535) < 26 {
		goto dr
	}
	fo = bX
ds:
	fp = fo & 65535
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if uint32((bY-97)&255) < 26 {
		goto dt
	}
	fq = bY
du:
	fr = fq & 255
	fs = base.B2i32(fp == fr)
	if fr != fp {
		q = fs
		goto c
	}
	ft = bV + 1
	if uint32(ft) < uint32(ff) {
		bV = ft
		bW = bW + 2
		goto dq
	}
	q = fs
	goto c
dp:
	if A == 0 {
		q = bQ
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(V)))
	bR = J
	bS = jf
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if uint32((bT-97)&255) < 26 {
		goto dw
	}
	fg = bT
dx:
	fh = 255
	fi = fg & fh
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if uint32((bU-97)&fh) < 26 {
		goto dy
	}
	fj = bU
dz:
	fk = fj & 255
	fl = base.B2i32(fi == fk)
	if fk != fi {
		q = fl
		goto c
	}
	fm = 1
	fn = bR + fm
	if uint32(fn) < uint32(ff) {
		bR = fn
		bS = bS + fm
		goto dv
	}
	q = fl
	goto c
dw:
	fg = bT - 32
	goto dx
dy:
	fj = bU - 32
	goto dz
dr:
	fo = bX - 32
	goto ds
dt:
	fq = bY - 32
	goto du
dj:
	if A == 0 {
		q = bZ
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	b0 = J
	b1 = fu
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if uint32((b2-97)&65535) < 26 {
		goto dB
	}
	fv = b2
dC:
	fw = fv & 65535
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if uint32((b3-97)&255) < 26 {
		goto dD
	}
	fx = b3
dE:
	fy = fx & 255
	fz = base.B2i32(fw == fy)
	if fy != fw {
		q = fz
		goto c
	}
	fA = b1 + 1
	if uint32(fA) < uint32(fu+A) {
		b0 = b0 + 2
		b1 = fA
		goto dA
	}
	q = fz
	goto c
dB:
	fv = b2 - 32
	goto dC
dD:
	fx = b3 - 32
	goto dE
dl:
	fB = b6 - 32
	goto dm
dn:
	fE = b7 - 32
	goto do
cj:
	fO = 1
	fP = 3
	m.StepsLeft = b - 1
	jo = Fn11042(m, d3, fO, 2, fP, fP, 268435455, 4, fO)
	a = m.M
	b = m.StepsLeft
	if jo == 0 {
		b9 = s
		goto T
	}
	jp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fQ = jp
	goto ck
aI:
	m.StepsLeft = b - 1
	Fn1062(m, fU)
	a = m.M
	b = m.StepsLeft
	goto aJ
aB:
	W = l + 8
	goto aC
aD:
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if jz != 117 {
		goto a
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	if jA != 110 {
		goto a
	}
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if jB != 105 {
		goto a
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(W)+6)))
	if jC == 116 {
		goto aE
	}
	goto a
B:
	aG = cf
	goto ay
h:
	m.StepsLeft = b - 1
	jH = Fn5977(m, l0, aF, am, 0)
	a = m.M
	b = m.StepsLeft
	cf = jH
	goto B
dF:
	ga = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[22])))
	if ga != 0 {
		cf = ga
		goto B
	}
	goto h
ax:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if am == 0 {
		goto dF
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[6])))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if am == 1 {
		goto dG
	}
	if base.I32_extend8_s(ce) < 0 {
		goto h
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[23]))))
	if f3 == 255 {
		goto h
	}
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(aF)+1)))
	if f4 < 0 {
		goto h
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+uint32(_consts[23]))))
	if f5 == 255 {
		goto h
	}
	f6 = f2 + f3<<8 + f5<<2
dH:
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if f7 == 0 {
		goto h
	}
	cf = f7
	goto B
dG:
	f6 = f2 + ce<<2 + 16384
	goto dH
az:
	aH = 1
	K = cc + int32(uint32(jI)>>21)
	gd = *(*int32)(unsafe.Add(a, uint32(j)+188))
	cg = gb | aH
	if gd != cg {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(K) < uint32(X) {
		goto dI
	}
	jK = *(*int32)(unsafe.Add(a, uint32(j)+196))
	gf = jK + X
	if uint32(gf) < uint32(K) {
		goto C
	}
	ch = K + aH
	ci = gf
dJ:
	if uint32(K) < uint32(X) {
		goto dK
	}
	cj = X
dL:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = cj
	if uint32(ch) < uint32(ci) {
		goto dM
	}
	gg = ch
dN:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = gg - cj
dO:
	goto aA
C:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if jL != 1 {
		goto D
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cg&-1048576)))
	if jM != 0 {
		goto D
	}
	if gd != 0 {
		goto dP
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = cg
	jO = *(*int32)(unsafe.Add(a, uint32(j)+172))
	jP = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(jO) < uint32(jP) {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
D:
	goto dO
dI:
	ge = K + aH
	if uint32(ge) < uint32(X) {
		goto C
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+196))
	ch = ge
	ci = jJ + X
	goto dJ
dK:
	cj = K
	goto dL
dM:
	gg = ci
	goto dN
dR:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	m.StepsLeft = b - 1
	jN = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		goto dR
	}
	goto dQ
E:
	aJ = cq
	goto at
g:
	m.StepsLeft = b - 1
	jV = Fn5977(m, l0, aI, an, 0)
	a = m.M
	b = m.StepsLeft
	cq = jV
	goto E
dS:
	gt = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[22])))
	if gt != 0 {
		cq = gt
		goto E
	}
	goto g
as:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if an == 0 {
		goto dS
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[6])))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if an == 1 {
		goto dT
	}
	if base.I32_extend8_s(cp) < 0 {
		goto g
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[23]))))
	if gl == 255 {
		goto g
	}
	gm = int32(*(*int8)(unsafe.Add(a, uint32(aI)+1)))
	if gm < 0 {
		goto g
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+uint32(_consts[23]))))
	if gn == 255 {
		goto g
	}
	gp = gk + gl<<8 + gn<<2
dU:
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if gq == 0 {
		goto g
	}
	cq = gq
	goto E
dT:
	gp = gk + cp<<2 + 16384
	goto dU
au:
	aK = 1
	L = cn + int32(uint32(jW)>>21)
	gw = *(*int32)(unsafe.Add(a, uint32(k)+188))
	cr = gu | aK
	if gw != cr {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(L) < uint32(Y) {
		goto dV
	}
	jY = *(*int32)(unsafe.Add(a, uint32(k)+196))
	gy = jY + Y
	if uint32(gy) < uint32(L) {
		goto F
	}
	cs = L + aK
	ct = gy
dW:
	if uint32(L) < uint32(Y) {
		goto dX
	}
	cu = Y
dY:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = cu
	if uint32(cs) < uint32(ct) {
		goto dZ
	}
	gz = cs
d0:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = gz - cu
d1:
	goto av
F:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if jZ != 1 {
		goto G
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cr&-1048576)))
	if j0 != 0 {
		goto G
	}
	if gw != 0 {
		goto d2
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = cr
	j2 = *(*int32)(unsafe.Add(a, uint32(k)+172))
	j3 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(j2) < uint32(j3) {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
G:
	goto d1
dV:
	gx = L + aK
	if uint32(gx) < uint32(Y) {
		goto F
	}
	jX = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cs = gx
	ct = jX + Y
	goto dW
dX:
	cu = L
	goto dY
dZ:
	gz = ct
	goto d0
d4:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	m.StepsLeft = b - 1
	j1 = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if j1 == 0 {
		goto d4
	}
	goto d3
ap:
	j7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if j7 != 0 {
		goto d5
	}
d6:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto aq
d5:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	Fn1062(m, j8)
	a = m.M
	b = m.StepsLeft
	goto d6
}
func Fn7856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var N, gX, b, gY, dw, dx, gZ, g0, g1, g2, dy, dz, b4, g3, g4, g5 int32
	var g6, dA, dB, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, dC, U, hh int32
	var dD, ah, ai, a7, hi, hj, hk, hl, dE, I, dF, hm, dG, hn, ho, hp int32
	var hq, hr, hs, r, b5, ht, dH, hu, dI, dJ, hv, hw, dK, dL, hx, hy int32
	var V, F, hz, hA, hB, W, b6, hC, hD, hE, b7, dM, dN, hF, dO, hG int32
	var hH, hI, hJ, hK, dP, hL, hM, hN, b8, hO, hP, hQ, J, dQ, hR, dR int32
	var hS, hT, hU, hV, hW, hX, s, b9, hY, dS, hZ, dT, dU, h0, h1, dV int32
	var dW, h2, h3, X, G, h4, h5, h6, ca, h7, h8, h9, dX, cb, ia, ib int32
	var cc, ic, id, ie, K, dY, ig, dZ, ih, ii, ij, ik, il, im, t, cd int32
	var in, d0, io, d1, d2, ip, iq, d3, d4, ir, is, Y, H, d5, it, iu int32
	var iv, d6, d7, a8, iw, ix, iy, d8, ce, iz, iA, aM, iB, cf, a9, iC int32
	var iD, iE, iF, iG, iH, d9, O, iI, ea, ba, eb, ec, ed, iJ, iK, iL int32
	var ee, ef, eg, iM, iN, iO, iP, iQ, eh, ei, ej, iR, iS, iT, iU, iV int32
	var ek, cg, el, iW, em, g, iX, c, bb, iY, iZ, ch, en, eo, aN, i0 int32
	var ep, aO, bc, eq, er, es, i1, i2, ci, cj, ck, cl, cm, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, aj, aP, ak, et int32
	var ji, bd, eu, k, B, ev, jj, o, be, al, am, cn, jk, co, jl, aQ int32
	var jm, cp, ew, jn, jo, jp, ex, ey, ez, eA, cq, eB, eC, jq, jr, eD int32
	var eE, eF, js, jt, ju, jv, jw, jx, Z, bf, aa, bg, bh, bi, bj, bk int32
	var jy, jz, eG, C, cr, h, eH, P, an, aR, cs, bl, jA, aS, eI, ct int32
	var jB, Q, aT, eJ, bm, eK, eL, ao, bn, eM, eN, cu, ap, eO, aq, jC int32
	var cv, bo, bp, eP, aU, eQ, eR, eS, eT, ab, ar, eU, jD, eV, eW, aV int32
	var jE, jF, jG, jH, eX, bq, cw, br, eY, eZ, u, e0, jI, jJ, cx, cy int32
	var e1, e2, e3, jK, jL, cz, cA, cB, cC, cD, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, ac, bs, as, j1, e4, j2, cE int32
	var e5, e6, e7, l, D, e8, j3, p, bt, at, au, cF, j4, cG, j5, aW int32
	var j6, cH, e9, j7, j8, j9, fa, fb, fc, fd, cI, fe, ff, ka, kb, fg int32
	var fh, fi, kc, kd, ke, kf, kg, kh, ad, bu, ae, bv, bw, bx, by, bz int32
	var ki, kj, fj, E, cJ, i, fk, R, av, aX, cK, bA, kk, aY, fl, cL int32
	var kl, S, aZ, fm, bB, fn, fo, fp, a0, cM, bC, fq, fr, cN, fs, aw int32
	var ft, ax, km, cO, bD, bE, fu, bF, cP, fv, fw, fx, fy, af, ay, fz int32
	var kn, fA, fB, a1, ko, kp, kq, kr, fC, bG, cQ, bH, fD, fE, v, fF int32
	var ks, kt, cR, cS, n, az, cT, cU, q, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, L, bI, bJ, bK, bL, bM, aA int32
	var a2, cV, cW, cX, bN, bO, bP, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, fW, fX, fY, fZ, f0, f1, bQ, f2, da, ku, e, db, a3 int32
	var f3, kv, f4, kw, kx, dc, f5, ky, f6, f7, f8, aB, f9, kz, ga, kA int32
	var kB, dd, kC, kD, kE, gb, gc, gd, ge, gf, gg, de, kF, gh, gi, gj int32
	var kG, df, kH, kI, bR, kJ, kK, gk, gl, gm, kL, gn, kM, dg, bS, kN int32
	var j, kO, kP, gp, dh, gq, kQ, gr, gs, kR, kS, kT, kU, gt, di, kV int32
	var kW, kX, kY, dj, dk, dl, dm, kZ, bT, a4, k0, k1, k2, bU, gu, gv int32
	var gw, k3, k4, k5, gx, gy, k6, bV, dn, k7, f, k8, k9, la, lb, lc int32
	var aC, ld, le, gz, gA, gB, lf, gC, gD, gE, gF, lg, gG, gH, do, lh int32
	var dp, li, lj, bW, lk, aD, ll, lm, ln, lo, lp, lq, lr, ls, aE, lt int32
	var a5, lu, lv, w, T, lw, lx, ly, lz, aF, bX, lA, lB int32
	var a6, dq, lC, dr, ds, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN int64
	var lO, bY, aG, bZ, lP, lQ, lR, gI, b0, b1, gJ, lS, gK, gL, gM, x int64
	var gN, y, lT, aH, b2, gO, lU, gP, gQ, gR, z, gS, A, lV, aI, gT int64
	var aJ, dt, gU, b3, aK, aL, lW, lX, lY, lZ, du, l4, l5, l6, l7, l8 int64
	var l9, ma, ag, mb, mc, gV, dv, md, me, gW, mf, mg, mh int64
	var mi float64
	N = 0
	a6 = 0
	gX = m.G0
	b = gX - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l2))) = a6
	dq = -523986010112
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = dq
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l3))) = a6
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = dq
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dw = b + 256
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dw
	dx = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2])))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+1560))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	lC = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 56
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lC | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dw
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g2
	dy = b + 24
	dz = b - -64
	b4 = b + 264
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	dA = *(*int32)(unsafe.Add(a, uint32(g6)+20))
	if dA != 0 {
		goto an
	}
ao:
	m.StepsLeft = d - 1
	g7 = Fn6978(m, l0, l1, dz, dy, b4)
	a = m.M
	d = m.StepsLeft
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	if g7 == 0 {
		aF = b
		bX = N
		goto x
	}
ap:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	ds = dr & -4294967296
	if ds == -523986010112 {
		goto aq
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 25536236
	U = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = U
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hh
	dD = b + 200 | 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 228
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = U
	ah = b + 216
	ai = b + 236
	if ds != -489626271744 {
		goto ar
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(dr)
	el = 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + el
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	em = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + em
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25536216
	g = b + 72
	base.MemoryFill(m, g, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 56 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -2147483648
	b0 = 0
	iX = m.G0
	c = iX - 192
	m.G0 = c
	bb = *(*int32)(unsafe.Add(a, uint32(b+el)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if iY&em != 0 {
		goto as
	}
	m.StepsLeft = d - 1
	ch = Fn5955(m, bb, l0)
	a = m.M
	d = m.StepsLeft
	en = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = en
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ch
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eo
	if ch != 0 {
		aN = ch
		goto I
	}
	gk = en
	gl = eo
	gm = N
at:
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	m.G0 = c + 192
	if gm == 0 {
		aD = N
		goto j
	}
	kL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kL == 0 {
		goto au
	}
av:
	dg = b + 112
	bS = 0
	kN = m.G0
	j = kN - 32
	m.G0 = j
	kO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if kO == bS {
		goto aw
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dh
	gq = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = gq
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = kQ
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 20
	gr = j + 28
	gs = j + 16
	m.StepsLeft = d - 1
	kR = Fn8287(m, l0, dg, gr, gs)
	a = m.M
	d = m.StepsLeft
	if kR == dh {
		di = bS
		goto J
	}
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	kU = *(*int32)(unsafe.Add(a, uint32(kT+56)))
	m.StepsLeft = d - 1
	gt = Fn7483(m, kU+936, l0, gr, gs)
	a = m.M
	d = m.StepsLeft
	if gt == 0 {
		di = bS
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gt
	di = 1
J:
	kV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kY
	dj = di
K:
	m.G0 = j + 32
	if dj == 0 {
		aD = N
		goto j
	}
	dk = 1
	dl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dl == dk {
		goto ax
	}
	if dl != 0 {
		goto ay
	}
	dm = 2
az:
	if dl != 2 {
		bT = dk
		a4 = dm
		goto y
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	bT = kZ ^ 1
	a4 = dm
y:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k0 != 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = -541165879296
aB:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if k2 == 0 {
		goto aC
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if k6 == 1 {
		goto aD
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if a4 != 0 {
		goto aE
	}
	gW = me
aF:
	m.StepsLeft = d - 1
	lk = Fn8306(m, l0, g, a4, gW, ai, 0, 3, bT, b+240)
	a = m.M
	d = m.StepsLeft
	if lk != 0 {
		goto L
	}
	aD = 0
j:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ll))) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lo
	w = b
	T = aD
c:
	lw = *(*int32)(unsafe.Add(a, uint32(w)+204))
	lx = *(*int32)(unsafe.Add(a, uint32(w)+208))
	*(*int32)(unsafe.Add(a, uint32(lw))) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(w)+228))
	lz = *(*int32)(unsafe.Add(a, uint32(w)+232))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lz
	aF = w
	bX = T
x:
	lA = *(*int32)(unsafe.Add(a, uint32(aF)+256))
	lB = *(*int32)(unsafe.Add(a, uint32(aF)+260))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lB
	m.G0 = aF + 272
	m.StepsLeft = d
	return bX
aG:
	m.StepsLeft = d - 1
	hc = m.T0[dB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, dz, dy, b4)
	a = m.M
	d = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	he = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	if hc != 0 {
		goto ap
	}
	aF = b
	bX = N
	goto x
an:
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if dB != 0 {
		goto aG
	}
	goto ao
aq:
	aF = b
	bX = 1
	goto x
k:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lv
	w = b
	T = a5
	goto c
M:
	mf = *(*int64)(unsafe.Add(a, uint32(aE)+240))
	*(*int64)(unsafe.Add(a, uint32(l3))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(aE)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = mg
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	mh = *(*int64)(unsafe.Add(a, uint32(aE)+216))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = mh
	lt = *(*int32)(unsafe.Add(a, uint32(aE)+236))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = lt
	w = aE
	T = 1
	goto c
ar:
	if ds == -498216206336 {
		goto aH
	}
	ek = 0
	m.StepsLeft = d - 1
	cg = Fn6416(m, l0, ek, b4, 25355324)
	a = m.M
	d = m.StepsLeft
	if cg == ek {
		w = b
		T = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	m.StepsLeft = d - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, cg)
	a = m.M
	d = m.StepsLeft
	w = b
	T = N
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0 + 12
	a7 = base.I32_wrap_i64(dr)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a7
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(a7)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if hl == 25542440 {
		goto aI
	}
	dE = b + 196
	I = a7
aJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+4)))
	if hm&48 != 0 {
		goto aK
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if hn != 25437567 {
		goto aL
	}
	ho = *(*int32)(unsafe.Add(a, uint32(I&-1048576)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+672))
	hq = *(*int32)(unsafe.Add(a, uint32(dF)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	if hp == hr {
		goto aM
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+9)))
	if hs != 0 {
		V = 0
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if r == 0 {
		V = r
		goto d
	}
	b5 = r & -1048576
	ht = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ht != 0 {
		V = r
		goto d
	}
	dH = b5 - -64
	hu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dH+int32(uint32(r)>>6)&16380-256)))))
	dI = int32(uint32(r) >> 3)
	if int32(uint32(hu)>>(uint(dI)%32))&1 != 0 {
		V = r
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	hv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dJ)+8))))
	if hv != 0 {
		goto aN
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	if hw == 1 {
		V = r
		goto d
	}
	dK = 1
	dL = dI&131071 + dK
	hx = 0
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dH+int32(uint32(dL)>>3)&32764-256)))))
	if int32(uint32(hy)>>(uint(dL)%32))&dK == hx {
		V = r
		goto d
	}
	m.StepsLeft = d - 1
	Fn3593(m, r)
	a = m.M
	d = m.StepsLeft
	V = r
d:
	F = V
n:
	if F != 0 {
		goto aO
	}
aP:
	if F == 0 {
		goto N
	}
	hz = *(*int32)(unsafe.Add(a, uint32(F)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if hB != 25542440 {
		goto N
	}
	W = F
aQ:
	lD = int64(*(*int8)(unsafe.Add(a, uint32(W+40))))
	mi = *(*float64)(unsafe.Add(a, uint32(W+16)))
	lE = *(*int64)(unsafe.Add(a, uint32(W+24)))
	b6 = *(*int32)(unsafe.Add(a, uint32(W+32)))
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = b6
	*(*uint32)(unsafe.Add(a, uint32(l3)+8)) = uint32(lE)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(mi)
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = lD&4294967295 | -541165879296
	hC = *(*int32)(unsafe.Add(a, uint32(b6)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(hE)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if dM == 0 {
		goto aR
	}
	hF = *(*int32)(unsafe.Add(a, uint32(dM)))
	if b7 != hF {
		goto O
	}
	dO = b7
aS:
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	if hJ == dO {
		a5 = 1
		goto k
	}
O:
	lF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lG
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hK
	m.StepsLeft = d - 1
	dP = Fn8289(m, l0, b+28)
	a = m.M
	d = m.StepsLeft
	if dP != 0 {
		goto aT
	}
aU:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hN
	a5 = dP
	goto k
N:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hO = *(*int32)(unsafe.Add(a, uint32(b8)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if hQ == 25536320 {
		goto aV
	}
	J = b8
aW:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+4)))
	if hR&48 != 0 {
		goto aX
	}
	dR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if hS != 25437567 {
		goto aY
	}
	hT = *(*int32)(unsafe.Add(a, uint32(J&-1048576)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+672))
	hV = *(*int32)(unsafe.Add(a, uint32(dQ)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	if hU == hW {
		goto aZ
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+9)))
	if hX != 0 {
		X = 0
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if s == 0 {
		X = s
		goto e
	}
	b9 = s & -1048576
	hY = *(*int32)(unsafe.Add(a, uint32(b9)))
	if hY != 0 {
		X = s
		goto e
	}
	dS = b9 - -64
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dS+int32(uint32(s)>>6)&16380-256)))))
	dT = int32(uint32(s) >> 3)
	if int32(uint32(hZ)>>(uint(dT)%32))&1 != 0 {
		X = s
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dU)+8))))
	if h0 != 0 {
		goto a0
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	if h1 == 1 {
		X = s
		goto e
	}
	dV = 1
	dW = dT&131071 + dV
	h2 = 0
	h3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dS+int32(uint32(dW)>>3)&32764-256)))))
	if int32(uint32(h3)>>(uint(dW)%32))&dV == h2 {
		X = s
		goto e
	}
	m.StepsLeft = d - 1
	Fn3593(m, s)
	a = m.M
	d = m.StepsLeft
	X = s
e:
	G = X
o:
	if G != 0 {
		goto a1
	}
a2:
	if G == 0 {
		goto P
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(G)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if h6 != 25536320 {
		goto P
	}
	ca = G
a3:
	lJ = *(*int64)(unsafe.Add(a, uint32(ca+16)))
	lK = *(*int64)(unsafe.Add(a, uint32(ca+24)))
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 56 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.StepsLeft = d - 1
	dX = Fn1079(m, h9, l0, b+72)
	a = m.M
	d = m.StepsLeft
	if dX != 0 {
		goto a4
	}
a5:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	a5 = dX
	goto k
aI:
	W = a7
	goto aQ
aK:
	F = I
	goto n
aL:
	F = I
	goto n
aM:
	F = I
	goto n
aN:
	m.StepsLeft = d - 1
	Fn3537(m, r)
	a = m.M
	d = m.StepsLeft
	F = r
	goto n
aO:
	if F != I {
		I = F
		goto aJ
	}
	goto aP
aR:
	dN = 0
	if b7 == dN {
		dO = dN
		goto aS
	}
	goto O
aT:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l3))) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = lI
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = hL
	goto aU
P:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ic = *(*int32)(unsafe.Add(a, uint32(cc)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie != 25540488 {
		goto a6
	}
	a8 = cc
a7:
	if a8 != 0 {
		goto a8
	}
	aM = 0
	m.StepsLeft = d - 1
	iB = Fn7780(m, l0, dE, ah)
	a = m.M
	d = m.StepsLeft
	if iB == aM {
		a5 = aM
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25536196
	cf = b + 72
	a9 = 0
	base.MemoryFill(m, cf, a9, int32(112))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 56 | 4
	bY = -1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iC
	m.StepsLeft = d - 1
	iD = Fn7820(m, l0, ah, dE, 16377, a9, a9, cf)
	a = m.M
	d = m.StepsLeft
	if iD == a9 {
		goto a9
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d9
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	O = b + 16
	m.StepsLeft = d - 1
	iI = Fn8024(m, l0, ah, cf, d9, O)
	a = m.M
	d = m.StepsLeft
	if iI != 0 {
		goto ba
	}
	eg = aM
bb:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iP
	w = b
	T = eg
	goto c
aV:
	ca = b8
	goto a3
aX:
	G = J
	goto o
aY:
	G = J
	goto o
aZ:
	G = J
	goto o
a0:
	m.StepsLeft = d - 1
	Fn3537(m, s)
	a = m.M
	d = m.StepsLeft
	G = s
	goto o
a1:
	if G != J {
		J = G
		goto aW
	}
	goto a2
a4:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = lL
	cb = base.I32_wrap_i64(lJ)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cb & 255
	*(*int32)(unsafe.Add(a, uint32(l2))) = cb >> 12
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = int32(uint32(cb)>>8) & 15
	goto a5
a6:
	K = cc
bc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+4)))
	if ig&48 != 0 {
		goto bd
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if ih != 25437567 {
		goto be
	}
	ii = *(*int32)(unsafe.Add(a, uint32(K&-1048576)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+672))
	ik = *(*int32)(unsafe.Add(a, uint32(dY)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	if ij == il {
		goto bf
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+9)))
	if im != 0 {
		Y = 0
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if t == 0 {
		Y = t
		goto f
	}
	cd = t & -1048576
	in = *(*int32)(unsafe.Add(a, uint32(cd)))
	if in != 0 {
		Y = t
		goto f
	}
	d0 = cd - -64
	io = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d0+int32(uint32(t)>>6)&16380-256)))))
	d1 = int32(uint32(t) >> 3)
	if int32(uint32(io)>>(uint(d1)%32))&1 != 0 {
		Y = t
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d2)+8))))
	if ip != 0 {
		goto bg
	}
	iq = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if iq == 1 {
		Y = t
		goto f
	}
	d3 = 1
	d4 = d1&131071 + d3
	ir = 0
	is = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d0+int32(uint32(d4)>>3)&32764-256)))))
	if int32(uint32(is)>>(uint(d4)%32))&d3 == ir {
		Y = t
		goto f
	}
	m.StepsLeft = d - 1
	Fn3593(m, t)
	a = m.M
	d = m.StepsLeft
	Y = t
f:
	H = Y
p:
	if H != 0 {
		goto bh
	}
bi:
	d5 = 0
	if H == d5 {
		d7 = d5
		goto bj
	}
	it = *(*int32)(unsafe.Add(a, uint32(H)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	if iv == 25540488 {
		goto bk
	}
	d6 = 0
bl:
	d7 = d6
bj:
	a8 = d7
	goto a7
bd:
	H = K
	goto p
be:
	H = K
	goto p
bf:
	H = K
	goto p
bg:
	m.StepsLeft = d - 1
	Fn3537(m, t)
	a = m.M
	d = m.StepsLeft
	H = t
	goto p
bh:
	if K != H {
		K = H
		goto bc
	}
	goto bi
bk:
	d6 = H
	goto bl
a8:
	lM = *(*int64)(unsafe.Add(a, uint32(a8+16)))
	lN = *(*int64)(unsafe.Add(a, uint32(a8+32)))
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 56 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	m.StepsLeft = d - 1
	d8 = Fn1079(m, iy, l0, b+72)
	a = m.M
	d = m.StepsLeft
	if d8 != 0 {
		goto bm
	}
bn:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	a5 = d8
	goto k
bm:
	lO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = lO
	ce = base.I32_wrap_i64(lM)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ce & 255
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce >> 12
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = int32(uint32(ce)>>8) & 15
	goto bn
a9:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	w = b
	T = aM
	goto c
bo:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eh = iQ & 1024
	if eh != 0 {
		goto bp
	}
	ei = 2
bq:
	lR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if eh != 0 {
		goto br
	}
	gI = 0
bs:
	ej = 0
	m.StepsLeft = d - 1
	iR = Fn8306(m, l0, b+16, ei, gI, ai, ej, 3, ej, b+240)
	a = m.M
	d = m.StepsLeft
	iS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iV
	if iR != 0 {
		aE = b
		goto M
	}
	w = b
	T = aM
	goto c
ba:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ea
	if ea != 0 {
		goto bo
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(ba+271820) < 547580 {
		goto q
	}
	if ba < 0 {
		goto bt
	}
	if ba != 275760 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ec == 9 {
		goto bu
	}
	ed = base.B2i32(ec < 10)
bv:
	if ed != 0 {
		goto q
	}
r:
	ee = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 753, ee)
	a = m.M
	d = m.StepsLeft
	ef = ee
bw:
	eg = ef
	goto bb
q:
	lP = *(*int64)(unsafe.Add(a, uint32(ah)))
	lQ = *(*int64)(unsafe.Add(a, uint32(O)))
	iL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = iL
	*(*int64)(unsafe.Add(a, uint32(l2))) = lQ
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = lP
	ef = 1
	goto bw
bu:
	iK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if 14 <= iK {
		goto r
	}
	goto q
bx:
	iJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if iJ <= 18 {
		goto r
	}
	goto q
bt:
	if ba != -271821 {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if eb == 4 {
		goto bx
	}
	ed = base.B2i32(3 < eb)
	goto bv
bp:
	ei = 0
	goto bq
br:
	gI = lR
	goto bs
L:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(lr))) = ls
	aE = b
	goto M
s:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
I:
	i0 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ep&64 != 0 {
		goto by
	}
	aO = i0
bz:
	bc = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if ep&1024 != 0 {
		goto bA
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bc
	if aO != 0 {
		goto bB
	}
	e2 = 2
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e2
	if bc == 0 {
		goto bD
	}
	m.StepsLeft = d - 1
	Fn8277(m, c+88, c+76, 1)
	a = m.M
	d = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if e3 != 0 {
		az = e3
		aJ = b0
		goto g
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+180)))
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+172))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+160))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+148))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	jN = *(*int32)(unsafe.Add(a, uint32(c)+140))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+136))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+132))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+120))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	jV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+100))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+96))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bs = ac + 1
	as = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(as) < uint32(bs) {
		ad = as
		bu = bs
		ae = ac
		bv = cD
		bw = cz
		bx = cA
		by = cB
		bz = cC
		goto z
	}
	if uint32(as) <= uint32(ac) {
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	e4 = j1 + ac<<1
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(e4))))
	if j2 != 91 {
		ad = as
		bu = bs
		ae = ac
		bv = cD
		bw = cz
		bx = cA
		by = cB
		bz = cC
		goto z
	}
	cE = e4 + 2
	e5 = as
bE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e6 = e5 - 1
	if e6 != ac {
		goto bF
	}
bG:
	l = c + 88
	D = c + 76
	e8 = 0
	j3 = m.G0
	p = j3 - 16
	m.G0 = p
	bt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	at = bt + 1
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(at) <= uint32(au) {
		goto bH
	}
bI:
	gO = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gO
	*(*int64)(unsafe.Add(a, uint32(l))) = gO
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 3345779523584
A:
	m.G0 = p + 16
	fh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if fh != 0 {
		az = fh
		aJ = b2
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+96))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ad = kh
	bu = fi + 1
	ae = fi
	bv = kg
	bw = kc
	bx = kd
	by = ke
	bz = kf
z:
	if uint32(ad) < uint32(bu) {
		cR = ad
		cS = ae
		aI = b2
		goto Q
	}
	if uint32(ad) <= uint32(ae) {
		goto s
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+80))
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(ki+ae<<1))))
	if kj != 91 {
		cR = ad
		cS = ae
		aI = b2
		goto Q
	}
	fj = c + 88
	E = c + 76
	cJ = 0
	z = 0
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	fk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(fk+1) <= uint32(i) {
		goto bJ
	}
	gS = z
bK:
	v = 0
	A = gS
a:
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(fj))) = A
	fF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if fF != 0 {
		goto bL
	}
	lV = *(*int64)(unsafe.Add(a, uint32(c)+88))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+76))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cR = ks
	cS = kt
	aI = lV
Q:
	if cR != cS {
		gT = aI
		goto R
	}
	bI = 0
	bJ = base.I32_wrap_i64(int64(uint64(aI) >> 32))
	bK = j0
	bL = jV
	bM = jY
	aA = bv
	a2 = bw
	cV = bx
	cW = by
	cX = bz
	bN = jR
	bO = jZ
	bP = jL
	cY = jM
	cZ = jN
	c0 = jO
	c1 = jP
	c2 = jQ
	c3 = jS
	c4 = jT
	c5 = jU
	c6 = jW
	c7 = jX
	c8 = jK
	b3 = aI
	c9 = base.I32_wrap_i64(aI)
S:
	if bI != 0 {
		goto bM
	}
	fW = 0
	if base.B2i32(bP&1 == fW)|(aA|a2) == fW {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c7
	if bL == 60 {
		goto bO
	}
	fX = bL
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fX
	fY = 1
	if uint32(bM) <= uint32(fY) {
		goto bQ
	}
	fZ = bM
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fZ
	f0 = 1
	if uint32(bO) <= uint32(f0) {
		goto bS
	}
	f1 = bO
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f1
	bQ = 0
	if bK != 2147483647 {
		goto bU
	}
	f2 = bQ
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f2
	da = c + 88
	ku = m.G0
	e = ku - 96
	m.G0 = e
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if 12 <= uint32(db-1) {
		goto bW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(da)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(da)))
	ky = base.I32_rem_s(f5, int32(100))
	if ky != 0 {
		goto bX
	}
	f6 = 15
bY:
	if f6&f5 != 0 {
		goto bZ
	}
	f7 = 25534637
b0:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(db+f7))))
	if base.B2i32(0 < dc)&base.B2i32(dc <= f8) != 0 {
		dd = 1
		goto T
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aB
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aL
	f9 = e + 80
	m.StepsLeft = d - 1
	kz = Fn622(m, f9, 1)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(kz))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aB
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aL
	ga = e - -64
	m.StepsLeft = d - 1
	kA = Fn622(m, ga, f8)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(kA))) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aL
	m.StepsLeft = d - 1
	kB = Fn1788(m, e+32, base.F64_convert_i32_s(dc), aB)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = kB
	*(*int32)(unsafe.Add(a, uint32(e))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f9
	m.StepsLeft = d - 1
	Fn1069(m, l0, 754, e)
	a = m.M
	d = m.StepsLeft
	dd = aB
T:
	m.G0 = e + 96
	if dd == 0 {
		bR = bQ
		goto B
	}
	kC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = kC
	lW = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = lZ
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 92
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25542424
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = kD
	if aA|a2 != 0 {
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = int64(-9223372036854775807 - 1)
b2:
	du = b3
	de = 0
U:
	if bJ == 0 {
		goto b3
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gh = 0
	m.StepsLeft = d - 1
	gi = Fn5972(m, l0, kF, c9, bJ, gh)
	a = m.M
	d = m.StepsLeft
	if gi == gh {
		df = bQ
		goto V
	}
	gj = gi
b4:
	l4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g))) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = l7
	kG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = kG
	l8 = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = l8
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = gj
	switch de {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+56)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = du
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 2
W:
	*(*uint8)(unsafe.Add(a, uint32(g)+72)) = uint8(c8)
	df = 1
V:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kI
	bR = df
B:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gk = kJ
	gl = kK
	gm = bR
	goto at
as:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 24
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iZ
	aN = bb
	goto I
by:
	aO = aN + 8
	goto bz
X:
	L = 0
	bI = fG
	bJ = L
	bK = fH
	bL = fI
	bM = fV
	aA = L
	a2 = L
	cV = L
	cW = L
	cX = L
	bN = fJ
	bO = fK
	bP = L
	cY = fL
	cZ = fM
	c0 = fN
	c1 = fO
	c2 = fP
	c3 = fQ
	c4 = fR
	c5 = fS
	c6 = fT
	c7 = fU
	c8 = L
	b3 = gU
	c9 = L
	goto S
C:
	q = 0
	fG = cT
	fH = cU
	fI = q
	fJ = q
	fK = q
	fL = q
	fM = q
	fN = q
	fO = q
	fP = q
	fQ = q
	fR = q
	fS = q
	fT = q
	fU = q
	gU = dt
	fV = q
	goto X
g:
	cT = az
	cU = 0
	dt = aJ
	goto C
R:
	az = 783
	aJ = gT
	goto g
bA:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bc
	if aO != 0 {
		goto b7
	}
	er = 1
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = er
	if bc == 0 {
		goto b9
	}
	m.StepsLeft = d - 1
	Fn8274(m, c+88, c+76, 1)
	a = m.M
	d = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if es != 0 {
		az = es
		aJ = b0
		goto g
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+180)))
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+172))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+164))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+160))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+148))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	je = *(*int32)(unsafe.Add(a, uint32(c)+100))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+96))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aP = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(ak) < uint32(aP) {
		Z = aj
		bf = aP
		aa = ak
		bg = cm
		bh = ci
		bi = cj
		bj = ck
		bk = cl
		goto D
	}
	if uint32(ak) <= uint32(aj) {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(et+aj))))
	if ji != 91 {
		Z = aj
		bf = aP
		aa = ak
		bg = cm
		bh = ci
		bi = cj
		bj = ck
		bk = cl
		goto D
	}
	bd = aP
ca:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if bd != ak {
		goto cb
	}
cc:
	k = c + 88
	B = c + 76
	ev = 0
	jj = m.G0
	o = jj - 16
	m.G0 = o
	be = *(*int32)(unsafe.Add(a, uint32(B)+8))
	al = be + 1
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(al) <= uint32(am) {
		goto cd
	}
ce:
	gJ = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gJ
	*(*int64)(unsafe.Add(a, uint32(k))) = gJ
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 3345779523584
E:
	m.G0 = o + 16
	eE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if eE != 0 {
		az = eE
		aJ = b1
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	js = *(*int32)(unsafe.Add(a, uint32(c)+104))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+96))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+92))
	jw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Z = eF
	bf = eF + 1
	aa = jx
	bg = jw
	bh = js
	bi = jt
	bj = ju
	bk = jv
D:
	if uint32(aa) < uint32(bf) {
		cx = Z
		cy = aa
		aH = b1
		goto Y
	}
	if uint32(aa) <= uint32(Z) {
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(jy+Z))))
	if jz != 91 {
		cx = Z
		cy = aa
		aH = b1
		goto Y
	}
	eG = c + 88
	C = c + 76
	cr = 0
	x = 0
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	eH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(eH+1) <= uint32(h) {
		goto cf
	}
	gN = x
cg:
	u = 0
	y = gN
b:
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(eG))) = y
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if e0 != 0 {
		az = e0
		aJ = b1
		goto g
	}
	lT = *(*int64)(unsafe.Add(a, uint32(c)+88))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cx = jJ
	cy = jI
	aH = lT
Y:
	if cx != cy {
		gT = aH
		goto R
	}
	bI = 0
	bJ = base.I32_wrap_i64(int64(uint64(aH) >> 32))
	bK = jh
	bL = jc
	bM = jf
	aA = bg
	a2 = bh
	cV = bi
	cW = bj
	cX = bk
	bN = i8
	bO = jg
	bP = i2
	cY = i3
	cZ = i4
	c0 = i5
	c1 = i6
	c2 = i7
	c3 = i9
	c4 = ja
	c5 = jb
	c6 = jd
	c7 = je
	c8 = i1
	b3 = aH
	c9 = base.I32_wrap_i64(aH)
	goto S
b7:
	er = aO
	goto b8
b9:
	cT = 806
	cU = eq
	dt = b0
	goto C
cb:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bd+et))))
	if eu == 61 {
		Z = aj
		bf = aP
		aa = ak
		bg = cm
		bh = ci
		bi = cj
		bj = ck
		bk = cl
		goto D
	}
	if eu != 93 {
		bd = bd + 1
		goto ca
	}
	goto cc
t:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = al
	co = be + 2
	if uint32(am) < uint32(co) {
		aQ = al
		goto Z
	}
	if uint32(am) <= uint32(al) {
		goto t
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(al+cn))))
	if jl != 33 {
		aQ = al
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = co
	aQ = co
Z:
	if uint32(am) < uint32(aQ+1) {
		goto aa
	}
	if uint32(am) <= uint32(aQ) {
		goto t
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+cn))))
	switch jm - 43 {
	case 0:
		cp = o
		goto ab
	default:
	case 2:
		goto ci
	}
	cp = o + 2
ab:
	if cp-o == 2 {
		goto aa
	}
	m.StepsLeft = d - 1
	Fn8249(m, o, B)
	a = m.M
	d = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ew != 0 {
		eD = ew
		goto ac
	}
	jn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(o)))
	jp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ey = jn
	ez = jo
	gK = 0
	eA = jp
cj:
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eB = cq + 1
	eC = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(eB) <= uint32(eC) {
		goto ck
	}
cl:
	gL = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gL
	*(*int64)(unsafe.Add(a, uint32(k))) = gL
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 3350074490880
	goto E
cd:
	if uint32(am) <= uint32(be) {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(cn+be))))
	if jk == 91 {
		goto ch
	}
	goto ce
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	gM = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gM
	*(*int64)(unsafe.Add(a, uint32(k))) = gM
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = eD
	goto E
aa:
	m.StepsLeft = d - 1
	Fn8250(m, o, B)
	a = m.M
	d = m.StepsLeft
	ex = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ex != 0 {
		eD = ex
		goto ac
	}
	lS = *(*int64)(unsafe.Add(a, uint32(o)))
	ey = ev
	ez = ev
	gK = lS
	eA = 0
	goto cj
ci:
	cp = o + 1
	goto ab
cm:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = gK
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(k))) = ez
	goto E
ck:
	if uint32(eC) <= uint32(cq) {
		goto t
	}
	jq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+cq))))
	if jr == 93 {
		goto cm
	}
	goto cl
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	P = *(*int32)(unsafe.Add(a, uint32(C)+4))
	an = eH
	aR = cr
	cs = cr
	bl = cr
cn:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(an) < uint32(h) {
		goto co
	}
	goto h
cp:
	gN = base.I64_extend_i32_u(eZ) | base.I64_extend_i32_u(eY)<<32
	goto cg
ad:
	goto cp
F:
	if uint32(ab+2) <= uint32(h) {
		an = ar
		aR = bq
		cs = cw
		bl = br
		goto cn
	}
	eY = bq
	eZ = br
	goto ad
cq:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
co:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(an+P))))
	if jA != 91 {
		eY = aR
		eZ = bl
		goto ad
	}
	if uint32(h) <= uint32(an) {
		goto cr
	}
	aS = an + 1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aS
	eI = 0
	ct = an + 2
	if uint32(h) < uint32(ct) {
		Q = aS
		aT = eI
		goto ae
	}
	if uint32(h) <= uint32(aS) {
		goto h
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(aS+P))))
	if jB != 33 {
		Q = aS
		aT = eI
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ct
	Q = ct
	aT = 1
ae:
	eJ = 790
	bm = Q + 1
	if uint32(h) < uint32(bm) {
		u = eJ
		y = x
		goto b
	}
	if uint32(h) <= uint32(Q) {
		goto h
	}
	eK = Q + P
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if base.B2i32(eL != 95)&base.B2i32(25 < uint32((eL-97)&255)) != 0 {
		u = eJ
		y = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bm
	if uint32(h) < uint32(Q+2) {
		ap = bm
		goto af
	}
	ao = bm
cs:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(h) <= uint32(ao) {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ao+P))))
	eM = 255
	eN = 0
	if base.B2i32(base.B2i32(uint32((bn-97)&eM) < 26)|base.B2i32(uint32((bn-48)&eM) < 10)|base.B2i32(bn == 95) == eN)&base.B2i32(bn != 45) == eN {
		goto ct
	}
	ap = ao
af:
	eO = 794
	aq = ap + 1
	if uint32(h) < uint32(aq) {
		u = eO
		y = x
		goto b
	}
	if uint32(h) <= uint32(ap) {
		goto h
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(ap+P))))
	if jC != 61 {
		u = eO
		y = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aq
	cv = 791
	if uint32(h) <= uint32(aq) {
		u = cv
		y = x
		goto b
	}
	bo = ap - Q
	bp = aq
cu:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eP = h - bp
	aU = 0
cv:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aU+(bp+P)))))
	eR = 255
	if base.B2i32(10 <= uint32((eQ-48)&eR))&base.B2i32(25 < uint32((eQ&-33-65)&eR)) != 0 {
		goto cw
	}
	eS = aU + 1
	if eP != eS {
		aU = eS
		goto cv
	}
	eT = eP
	ab = h
cx:
	if eT == 0 {
		u = cv
		y = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ab
	ar = ab + 1
	if uint32(h) < uint32(ar) {
		goto cy
	}
	if uint32(h) <= uint32(ab) {
		goto h
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ab+P))))
	if eU != 45 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ar
	if uint32(ar) < uint32(h) {
		bp = ar
		goto cu
	}
	u = cv
	y = x
	goto b
cr:
	u = 792
	y = x
	goto b
ct:
	cu = ao + 1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cu
	if uint32(ao+2) <= uint32(h) {
		ao = cu
		goto cs
	}
	ap = cu
	goto af
cA:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ar
	jD = base.B2i32(bo == -1)
	eV = h - Q
	if base.B2i32(jD == 0)&base.B2i32(uint32(eV) < uint32(bo)) != 0 {
		goto cq
	}
	if bo == -1 {
		goto cB
	}
	eW = bo
cC:
	if eW != 4 {
		goto l
	}
	if P != 0 {
		goto cD
	}
	aV = 1
cE:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if jE != 117 {
		goto l
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if jF != 45 {
		goto l
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	if jG != 99 {
		goto l
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+3)))
	if jH != 97 {
		goto l
	}
	if aR == 0 {
		goto cF
	}
	eX = 0
	if (aT|cs)&1 == eX {
		bq = aR
		cw = eX
		br = bl
		goto F
	}
cG:
	u = 795
	y = x
	goto b
cw:
	eT = aU
	ab = bp + aU
	goto cx
cy:
	u = 793
	y = x
	goto b
cz:
	if eU == 93 {
		goto cA
	}
	u = 793
	y = x
	goto b
l:
	if aT == 0 {
		bq = aR
		cw = cs
		br = bl
		goto F
	}
	goto cG
cB:
	eW = eV
	goto cC
cD:
	aV = eK
	goto cE
cF:
	bq = ab - aq
	cw = aT
	br = aq
	goto F
bB:
	e2 = aO
	goto bC
bD:
	cT = 806
	cU = e1
	dt = b0
	goto C
bF:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if e7 == 61 {
		ad = as
		bu = bs
		ae = ac
		bv = cD
		bw = cz
		bx = cA
		by = cB
		bz = cC
		goto z
	}
	if e7 != 93 {
		cE = cE + 2
		e5 = e6
		goto bE
	}
	goto bG
u:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = at
	cG = bt + 2
	if uint32(au) < uint32(cG) {
		aW = at
		goto ag
	}
	if uint32(au) <= uint32(at) {
		goto u
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(cF+at<<1))))
	if j5 != 33 {
		aW = at
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cG
	aW = cG
ag:
	if uint32(au) < uint32(aW+1) {
		goto ah
	}
	if uint32(au) <= uint32(aW) {
		goto u
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(cF+aW<<1))))
	switch j6 - 43 {
	case 0:
		cH = p
		goto ai
	default:
	case 2:
		goto cI
	}
	cH = p + 2
ai:
	if cH-p == 2 {
		goto ah
	}
	m.StepsLeft = d - 1
	Fn8251(m, p, D)
	a = m.M
	d = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if e9 != 0 {
		fg = e9
		goto aj
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(p)))
	j9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fb = j7
	fc = j8
	gP = 0
	fd = j9
cJ:
	cI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fe = cI + 1
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(fe) <= uint32(ff) {
		goto cK
	}
cL:
	gQ = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(l))) = gQ
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 3350074490880
	goto A
bH:
	if uint32(au) <= uint32(bt) {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(cF+bt<<1))))
	if j4 == 91 {
		goto cH
	}
	goto bI
aj:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	gR = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gR
	*(*int64)(unsafe.Add(a, uint32(l))) = gR
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = fg
	goto A
ah:
	m.StepsLeft = d - 1
	Fn8252(m, p, D)
	a = m.M
	d = m.StepsLeft
	fa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fa != 0 {
		fg = fa
		goto aj
	}
	lU = *(*int64)(unsafe.Add(a, uint32(p)))
	fb = e8
	fc = e8
	gP = lU
	fd = 0
	goto cJ
cI:
	cH = p + 1
	goto ai
cM:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fe
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = gP
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = fb
	*(*int32)(unsafe.Add(a, uint32(l))) = fc
	goto A
cK:
	if uint32(ff) <= uint32(cI) {
		goto u
	}
	ka = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(ka+cI<<1))))
	if kb == 93 {
		goto cM
	}
	goto cL
bL:
	n = 0
	fG = fF
	fH = n
	fI = n
	fJ = n
	fK = n
	fL = n
	fM = n
	fN = n
	fO = n
	fP = n
	fQ = n
	fR = n
	fS = n
	fT = n
	fU = n
	gU = b2
	fV = n
	goto X
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	R = *(*int32)(unsafe.Add(a, uint32(E)+4))
	av = fk
	aX = cJ
	cK = cJ
	bA = cJ
cN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(av) < uint32(i) {
		goto cO
	}
	goto i
cP:
	gS = base.I64_extend_i32_u(fE) | base.I64_extend_i32_u(fD)<<32
	goto bK
ak:
	goto cP
G:
	if uint32(af+2) <= uint32(i) {
		av = ay
		aX = bG
		cK = cQ
		bA = bH
		goto cN
	}
	fD = bG
	fE = bH
	goto ak
cQ:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(R+av<<1))))
	if kk != 91 {
		fD = aX
		fE = bA
		goto ak
	}
	if uint32(i) <= uint32(av) {
		goto cR
	}
	aY = av + 1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aY
	fl = 0
	cL = av + 2
	if uint32(i) < uint32(cL) {
		S = aY
		aZ = fl
		goto al
	}
	if uint32(i) <= uint32(aY) {
		goto i
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(R+aY<<1))))
	if kl != 33 {
		S = aY
		aZ = fl
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cL
	S = cL
	aZ = 1
al:
	fm = 790
	bB = S + 1
	if uint32(i) < uint32(bB) {
		v = fm
		A = z
		goto a
	}
	if uint32(i) <= uint32(S) {
		goto i
	}
	fn = S << 1
	fo = R + fn
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	if base.B2i32(fp != 95)&base.B2i32(25 < uint32((fp-97)&65535)) != 0 {
		v = fm
		A = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bB
	if uint32(i) < uint32(S+2) {
		aw = bB
		goto am
	}
	a0 = bB
	cM = fn + (R + 2)
cS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(i) <= uint32(a0) {
		goto i
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	fq = 65535
	fr = 0
	if base.B2i32(base.B2i32(uint32((bC-97)&fq) < 26)|base.B2i32(uint32((bC-48)&fq) < 10)|base.B2i32(bC == 95) == fr)&base.B2i32(bC != 45) == fr {
		goto cT
	}
	aw = a0
am:
	ft = 794
	ax = aw + 1
	if uint32(i) < uint32(ax) {
		v = ft
		A = z
		goto a
	}
	if uint32(i) <= uint32(aw) {
		goto i
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(R+aw<<1))))
	if km != 61 {
		v = ft
		A = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ax
	cO = 791
	if uint32(i) <= uint32(ax) {
		v = cO
		A = z
		goto a
	}
	bD = aw - S
	bE = ax
cU:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fu = i - bE
	bF = 0
	cP = R + bE<<1
cV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(cP))))
	fw = 65535
	if base.B2i32(10 <= uint32((fv-48)&fw))&base.B2i32(25 < uint32((fv&-33-65)&fw)) != 0 {
		goto cW
	}
	fx = bF + 1
	if fu != fx {
		bF = fx
		cP = cP + 2
		goto cV
	}
	fy = fu
	af = i
cX:
	if fy == 0 {
		v = cO
		A = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	ay = af + 1
	if uint32(i) < uint32(ay) {
		goto cY
	}
	if uint32(i) <= uint32(af) {
		goto i
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(R+af<<1))))
	if fz != 45 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	if uint32(ay) < uint32(i) {
		bE = ay
		goto cU
	}
	v = cO
	A = z
	goto a
cR:
	v = 792
	A = z
	goto a
cT:
	cN = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cN
	fs = 2
	if uint32(a0+fs) <= uint32(i) {
		a0 = cN
		cM = cM + fs
		goto cS
	}
	aw = cN
	goto am
c0:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	kn = base.B2i32(bD == -1)
	fA = i - S
	if base.B2i32(kn == 0)&base.B2i32(uint32(fA) < uint32(bD)) != 0 {
		goto cQ
	}
	if bD == -1 {
		goto c1
	}
	fB = bD
c2:
	if fB != 4 {
		goto m
	}
	if R != 0 {
		goto c3
	}
	a1 = 2
c4:
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if ko != 117 {
		goto m
	}
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+2)))
	if kp != 45 {
		goto m
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+4)))
	if kq != 99 {
		goto m
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+6)))
	if kr != 97 {
		goto m
	}
	if aX == 0 {
		goto c5
	}
	fC = 0
	if (aZ|cK)&1 == fC {
		bG = aX
		cQ = fC
		bH = bA
		goto G
	}
c6:
	v = 795
	A = z
	goto a
cW:
	fy = bF
	af = bE + bF
	goto cX
cY:
	v = 793
	A = z
	goto a
cZ:
	if fz == 93 {
		goto c0
	}
	v = 793
	A = z
	goto a
m:
	if aZ == 0 {
		bG = aX
		cQ = cK
		bH = bA
		goto G
	}
	goto c6
c1:
	fB = fA
	goto c2
c3:
	a1 = fo
	goto c4
c5:
	bG = af - ax
	cQ = aZ
	bH = ax
	goto G
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8510573
	m.StepsLeft = d - 1
	Fn11038(m, l0, bI, c+16, 1)
	a = m.M
	d = m.StepsLeft
	bR = 0
	goto B
bN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8510573
	m.StepsLeft = d - 1
	Fn11038(m, l0, 800, c, 1)
	a = m.M
	d = m.StepsLeft
	bR = 0
	goto B
bO:
	fX = 59
	goto bP
bQ:
	fZ = fY
	goto bR
bS:
	f1 = f0
	goto bT
bU:
	f2 = bK
	goto bV
bW:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = a3
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aK
	f3 = e + 80
	m.StepsLeft = d - 1
	kv = Fn622(m, f3, 1)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(kv))) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aK
	f4 = e - -64
	m.StepsLeft = d - 1
	kw = Fn622(m, f4, 12)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(kw))) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aK
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aK
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aK
	m.StepsLeft = d - 1
	kx = Fn1788(m, e+32, base.F64_convert_i32_s(db), a3)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kx
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f4
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f3
	m.StepsLeft = d - 1
	Fn1069(m, l0, 754, e+16)
	a = m.M
	d = m.StepsLeft
	dd = 0
	goto T
bX:
	f6 = 3
	goto bY
bZ:
	f7 = 25534624
	goto b0
b1:
	if aA != 0 {
		goto c7
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gb = 0
	m.StepsLeft = d - 1
	gc = Fn5972(m, l0, kE, cV, a2, gb)
	a = m.M
	d = m.StepsLeft
	if gc == gb {
		df = bQ
		goto V
	}
	gd = gc
	ge = 0
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ge
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gd
	gf = 1
	if bP&gf != 0 {
		du = b3
		de = gf
		goto U
	}
	if bN == 0 {
		goto b2
	}
	gg = 60
	du = base.I64_extend_i32_s(bN) * (base.I64_extend_i32_s(cZ) + base.I64_extend_i32_s((c2*gg+c1)*gg+c0)*1000000000)
	de = 2
	goto U
c7:
	gd = 0
	ge = (cX*60 + cW) * aA
	goto c8
b3:
	gj = 0
	goto b4
b6:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 1
	goto W
b5:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 0
	goto W
au:
	gn = 0
	kM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if kM == -2147483648 {
		bT = gn
		a4 = gn
		goto y
	}
	goto av
aw:
	kP = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	m.StepsLeft = d - 1
	gp = Fn8286(m, l0, kP)
	a = m.M
	d = m.StepsLeft
	if gp == 0 {
		dj = bS
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp
	dj = 1
	goto K
ax:
	bT = dk
	a4 = 1
	goto y
ay:
	dm = 0
	goto az
aA:
	m.StepsLeft = d - 1
	k1 = Fn7777(m, l0, b+108, ah)
	a = m.M
	d = m.StepsLeft
	if k1 != 0 {
		goto aB
	}
	aD = 0
	goto j
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bU+271820) < 547580 {
		goto v
	}
	if bU < 0 {
		goto c9
	}
	if bU != 275760 {
		goto w
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gv == 9 {
		goto da
	}
	gw = base.B2i32(gv < 10)
db:
	if gw != 0 {
		goto v
	}
w:
	gx = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 753, gx)
	a = m.M
	d = m.StepsLeft
	gy = gx
dc:
	aD = gy
	goto j
v:
	l9 = *(*int64)(unsafe.Add(a, uint32(ah)))
	ma = *(*int64)(unsafe.Add(a, uint32(g)))
	k5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = k5
	*(*int64)(unsafe.Add(a, uint32(l2))) = ma
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = l9
	gy = 1
	goto dc
da:
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 14 <= k4 {
		goto w
	}
	goto v
dd:
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k3 <= 18 {
		goto w
	}
	goto v
c9:
	if bU != -271821 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gu == 4 {
		goto dd
	}
	gw = base.B2i32(3 < gu)
	goto db
aD:
	bV = b + 240
	dn = 0
	k7 = m.G0
	f = k7 - 128
	m.G0 = f
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = ag
	*(*int64)(unsafe.Add(a, uint32(f)+108)) = ag
	*(*int64)(unsafe.Add(a, uint32(f)+116)) = ag
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = k8
	mb = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = mb
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = dn
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = ag
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ag
	m.StepsLeft = d - 1
	k9 = Fn8284(m, l0, ai, f+88, f+48)
	a = m.M
	d = m.StepsLeft
	if k9 == dn {
		bW = dn
		goto H
	}
	la = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if la != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(f)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+88))
	ld = *(*int32)(unsafe.Add(a, uint32(f)+92))
	le = base.I32_rem_s(aC, int32(100))
	if le != 0 {
		goto df
	}
	gz = 15
dg:
	if gz&aC != 0 {
		goto dh
	}
	gA = 25534708
di:
	gB = 4
	lf = *(*int32)(unsafe.Add(a, uint32(ld<<2+gA-gB)))
	gC = aC - 1601
	gD = 400
	gE = base.I32_div_s(gC, gD)
	gF = aC - 1901
	lg = base.I32_div_s(gF, int32(-100))
	gG = aC - 1969
	gH = base.I32_div_s(gG, gB)
	do = 31
	lh = base.I32_rem_s(gF, int32(100))
	gV = 86400
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_s(lc+(aC*365+lf+gE+lg+gH)+(gC-gE*gD)>>(uint(do)%32)+int32(uint32(lh)>>(uint(do)%32))+(gG-gH<<2)>>(uint(do)%32)-719051)*gV - gV
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dv
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dv
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dv
	m.StepsLeft = d - 1
	dp = Fn8281(m, l0, ai, f+32, f+8)
	a = m.M
	d = m.StepsLeft
	if dp == 0 {
		bW = dp
		goto H
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if li == 0 {
		goto dj
	}
	lj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = lj
	md = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(bV))) = md
	bW = dp
H:
	m.G0 = f + 128
	if bW != 0 {
		goto L
	}
	aD = 0
	goto j
dj:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
de:
	lb = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = lb
	mc = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(bV))) = mc
	bW = 1
	goto H
df:
	gz = 3
	goto dg
dh:
	gA = 25534656
	goto di
aE:
	gW = 0
	goto aF
}
func Fn8540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, Z, c, g, D, E, F, G, w, n, h, x, o, H, p, q int32
	var y, r, z, A, I, i, s, t, j, aa, J, K, L, N, f, O int32
	var B, P, Q, ab, R, k, S, l, T, U, e, u, v, ac, ad, ae int32
	var V, W, X, af, d, Y int32
	C = 0
	Z = m.G0
	c = Z - 16
	m.G0 = c
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = l0 + 25550928
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if l1 == C {
		d = g
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 0 {
		d = g
		goto a
	}
	F = E
	G = l1
	w = 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = F
	h = G + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((n-65)&255) < 26 {
		goto j
	}
	x = n
k:
	o = x & 255
	switch o - 32 {
	case 0, 13:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto l
	default:
	}
	if o == 95 {
		goto f
	}
l:
	if 4 < uint32((x-9)&255) {
		goto m
	}
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H != 0 {
		n = H
		h = h + 1
		goto i
	}
	U = w
n:
	if U < 2 {
		d = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = int32(uint32(u) >> 1)
	if uint32(u) <= 161 {
		goto o
	}
	if uint32(u) <= 215 {
		goto p
	}
	if uint32(u) <= 251 {
		goto q
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if v == 126 {
		goto r
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	d = af | (W<<16 | X<<24 | V<<8)
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 25542640 {
		goto s
	}
t:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
m:
	if w&1 == 0 {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto u
	}
	q = p + 1
	y = int32(uint32(o)>>23)&256 + o
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= z {
		goto v
	}
	if 16 <= uint32(r) {
		goto w
	}
	P = r
	Q = q
x:
	m.StepsLeft = b - 1
	ab = Fn8530(m, c, Q, P, y)
	a = m.M
	b = m.StepsLeft
	l = ab
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if T != 0 {
		F = T
		G = h
		w = l
		goto h
	}
	U = l
	goto n
j:
	x = n | 32
	goto k
u:
	l = 0
	goto c
g:
	l = S&1 ^ 3
	goto c
b:
	l = k
	goto c
d:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	k = R
	goto b
v:
	if r != y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	A = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z - A
	if z != 0 {
		k = A
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(I) < 32 {
		k = A
		goto b
	}
	S = I
	goto g
w:
	i = r
	s = p
	t = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = i & 255
	if uint32(j) <= 31 {
		goto z
	}
	if i&1 != 0 {
		goto d
	}
	if uint32(j) < 162 {
		f = t
		goto e
	}
	if uint32(j) <= 215 {
		f = s + 2
		goto e
	}
	if uint32(j) <= 251 {
		f = s + 3
		goto e
	}
	N = 1
	f = t + int32(uint32(i)>>(uint(N)%32))&N + 3
e:
	O = f + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 16 <= uint32(B) {
		i = B
		s = f
		t = O
		goto y
	}
	P = B
	Q = O
	goto x
z:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if y != aa {
		goto d
	}
	J = s + 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i - 17
	K = 1
	if j != 16 {
		k = K
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32(L) < 32 {
		k = K
		goto b
	}
	S = L
	goto g
o:
	d = v - 16
	goto a
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	d = ac | v<<8 - 20736
	goto a
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	d = ad | (v<<16 | ae<<8) - 7077888
	goto a
r:
	d = W<<8 | X<<16 | V
	goto a
s:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn10523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, fH, c, fI, k, fJ, fK, ct, fL, cu, fM, fN, r, fO, aQ, fP int32
	var cv, aR, aS, cw, cx, cy, fQ, fR, aj, cz, cA, cB, cC, cD, aT, cE int32
	var s, fS, aU, fT, cF, aV, aW, cG, cH, cI, fU, fV, ak, cJ, cK, cL int32
	var cM, cN, aX, cO, K, fW, cP, al, am, fX, fY, cQ, cR, an, cS, z int32
	var fZ, cT, cU, cV, L, cW, aY, aZ, f0, f1, a0, a1, f2, cX, cY, cZ int32
	var a2, f3, c0, f4, c1, a3, g, ao, N, t, a4, c2, f5, A, f6, c3 int32
	var f7, f8, a5, c4, a6, f9, c5, a7, ap, c6, c7, aq, c8, c9, da, db int32
	var dc, dd, a8, de, a9, O, df, ba, bb, bc, bd, ga, gb, dg, be, gc int32
	var bf, gd, dh, bg, ar, di, dj, as, dk, dl, dm, dn, do, dp, bh, dq int32
	var bi, P, dr, u, at, Q, bj, ge, gf, ds, gg, dt, gh, du, gi, dv int32
	var bk, gj, dw, R, dx, gk, dy, gl, gm, gn, dz, j, dA, dB, bl, B int32
	var gp, h, gq, gr, dC, dD, bm, au, gs, gt, gu, gv, gw, v, gx, dE int32
	var gy, dF, bn, C, bo, dG, gz, dH, bp, gA, dI, gB, gC, dJ, gD, dK int32
	var gE, gF, dL, S, dM, gG, dN, gH, gI, bq, gJ, dO, br, bs, gK, dP int32
	var gL, w, dQ, gM, gN, gO, gP, gQ, gR, dR, dS, l, bt, gS, bu, D int32
	var dT, gT, dU, av, bv, aw, gU, dV, bw, x, E, dW, dX, gV, bx, ax int32
	var dY, dZ, by, d0, T, gW, bz, bA, gX, d1, d2, bB, bC, d3, d4, d5 int32
	var d6, d7, d8, U, n, bD, d9, gY, gZ, ea, bE, ay, eb, ec, az, ed int32
	var ee, ef, bF, eg, F, eh, ei, g0, ej, ek, el, em, en, i, eo, G int32
	var g1, f, ep, eq, er, es, et, eu, g2, g3, g4, ev, bG, bH, g5, aA int32
	var aB, g6, g7, V, bI, ew, bJ, ex, bK, aC, g8, g9, W, bL, ey, bM int32
	var ez, bN, bO, ha, aD, aE, hb, hc, X, bP, eA, bQ, eB, bR, aF, hd int32
	var he, Y, bS, eC, bT, eD, bU, hf, Z, bV, eE, bW, eF, bX, bY, aa int32
	var hg, eG, hh, bZ, hi, hj, b0, p, b1, eH, eI, b2, eJ, eK, hk, b3 int32
	var eL, hl, b4, eM, hm, eN, b5, q, b6, eO, eP, b7, eQ, eR, hn, b8 int32
	var eS, ho, b9, eT, hp, eU, hq, hr, eV, hs, eW, ht, eX, ca, aG, eY int32
	var cb, hu, hv, cc, hw, H, o, hx, eZ, aH, cd, aI, hy, e0, e1, I int32
	var e2, ce, cf, aJ, e3, cg, hz, hA, e4, aK, e5, e6, e7, e8, ch, e9 int32
	var ab, fa, ci, cj, ck, cl, hB, hC, hD, fb, hE, fc, hF, fd, fe, ff int32
	var ac, hG, fg, hH, fh, fi, hI, hJ, fj, aL, ad, hK, hL, fk, fl, hM int32
	var hN, fm, ae, hO, fn, hP, fo, fp, hQ, hR, fq, cm, cn, hS, aM, co int32
	var fr, hT, hU, J, af, fs, cp, hV, hW, e, d, hX, hY, ft, hZ, fu int32
	var h0, fv, h1, h2, fw, h3, fx, h4, fy, ag, y, h5, fz, fA, h6, h7 int32
	var fB, fC, ah, fD, cq, ai, cr, fE, fF, fG, h8, aN, h9, cs int32
	var aO, ia, ib int64
	_, _, _, _, _, _ = fJ, fK, g6, g8, hb, hd
	aP = 0
	fH = m.G0
	c = fH - 688
	m.G0 = c
	fI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aP < fI {
		cs = c
		goto h
	}
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+40)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	fJ = Fn8750(m, l0+120, l1, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+207)) = k
	m.StepsLeft = b - 1
	fK = Fn10295(m, l0+112, k, k, k, k, l2, l3)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if ct != 0 {
		goto W
	}
X:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if cu != 0 {
		goto Y
	}
Z:
	fN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fN {
		ai = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if r == 0 {
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if fO == 0 {
		goto i
	}
	aQ = -1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cv = aQ
	aR = aQ * 12
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = cv + 1
	if fP <= aS {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	cx = 12
	cy = aR + cx
	fQ = *(*int32)(unsafe.Add(a, uint32(cw+aR+cx)))
	if fQ < 0 {
		cv = aS
		aR = cy
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = fR - 1
	aj = cy + cw
	cz = aj + 4
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if cB == 0 {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if cC == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	m.T0[cB].(func(*base.Module, int32))(m, cC)
	a = m.M
	b = m.StepsLeft
A:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aT = 0
	if base.B2i32(cD == aT)|base.B2i32(cA == aT) == aT {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(aj))) = -2147483648
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(cz))) = cE
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = cE
	aQ = aS
	goto aa
h:
	m.G0 = cs + 688
	m.StepsLeft = b
	return
W:
	fL = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = fL
	goto X
Y:
	fM = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = fM
	goto Z
b:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = cr
	fE = l0 + 204
	*(*int32)(unsafe.Add(a, uint32(fE))) = cr
	*(*int32)(unsafe.Add(a, uint32(fE)+3)) = cr
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if fF&1 != 0 {
		goto ae
	}
	fG = fF & 30
af:
	*(*uint16)(unsafe.Add(a, uint32(l0)+124)) = uint16(fG)
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	m.StepsLeft = b - 1
	Fn8591(m, h8)
	a = m.M
	b = m.StepsLeft
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = aN
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	Fn8591(m, h9)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = aN
	cs = ai
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if s == 0 {
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if fS == 0 {
		goto j
	}
	aU = -1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cF = aU
	aV = aU * 12
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = cF + 1
	if fT <= aW {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	cH = 12
	cI = aV + cH
	fU = *(*int32)(unsafe.Add(a, uint32(cG+aV+cH)))
	if fU < 0 {
		cF = aW
		aV = cI
		goto ah
	}
	fV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = fV - 1
	ak = cI + cG
	cJ = ak + 4
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if cL == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if cM == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	m.T0[cL].(func(*base.Module, int32))(m, cM)
	a = m.M
	b = m.StepsLeft
B:
	cN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aX = 0
	if base.B2i32(cN == aX)|base.B2i32(cK == aX) == aX {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(ak))) = -2147483648
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cO
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = cO
	aU = aW
	goto ag
ac:
	m.StepsLeft = b - 1
	m.T0[cD].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	goto ad
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if 5 <= K {
		goto ak
	}
	z = aP
al:
	fZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fZ {
		ai = c
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if cT < z {
		goto am
	}
	cX = z
an:
	if 0 < cX {
		goto ao
	}
ap:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(c1)
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(K < 4)|base.B2i32(c1 < a3) != 0 {
		cq = a3
		goto C
	}
	g = l0 + 76
	ao = l0 + 126
	N = c + 30
	t = 1
	a4 = K
	c2 = a3
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	A = f5 + t<<4
	f6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f6 != 5 {
		goto ar
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+10)))
	f7 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if f7 == 7 {
		goto as
	}
	a5 = -1
at:
	if uint32(c3) <= 5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
av:
	fq = 3
aw:
	ag = t
	y = fq
e:
	if a5 != -1 {
		goto ax
	}
ay:
	h7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	fB = ag
	fC = y
	ah = h7
az:
	fD = fB + 1
	if K-2 <= fD {
		cq = ah
		goto C
	}
	if ah <= 0 {
		t = fD
		a4 = fC
		c2 = ah
		goto aq
	}
	cq = ah
C:
	if cq <= 0 {
		cs = c
		goto h
	}
	ai = c
	goto b
ai:
	m.StepsLeft = b - 1
	m.T0[cN].(func(*base.Module, int32))(m, cK)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	cP = K - 4
	al = fW + 42
	am = aP
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fX {
		ai = c
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(al-10)))
	if fY != 7 {
		an = am
		goto D
	}
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(al))))
	if cQ < am {
		an = am
		goto D
	}
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = cR
	an = cR
D:
	cS = cP - 1
	if cS != 0 {
		cP = cS
		al = al + 16
		am = an
		goto aA
	}
	z = an
	goto al
am:
	cU = cT << 1
	if cU < z {
		goto aB
	}
	cV = cU
aC:
	if z < 10 {
		goto aD
	}
	L = cV
aE:
	cW = L << 2
	aY = 25542640
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aZ == aY {
		goto aF
	}
	if L == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	f1 = Fn1064(m, aZ, cW)
	a = m.M
	b = m.StepsLeft
	a0 = f1
aH:
	if a0 != 0 {
		a1 = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	ai = c
	goto b
aB:
	cV = z
	goto aC
aD:
	L = 10
	goto aE
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = a1
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	cX = f2
	goto an
aF:
	if L == 0 {
		a1 = aY
		goto k
	}
	m.StepsLeft = b - 1
	f0 = Fn1061(m, cW)
	a = m.M
	b = m.StepsLeft
	a0 = f0
	goto aH
aG:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = aY
	goto k
ao:
	cY = 0
	cZ = cY
	a2 = cY
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(f3+a2))) = 6
	c0 = cZ + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if c0 < f4 {
		cZ = c0
		a2 = a2 + 4
		goto aI
	}
	goto ap
ar:
	fB = t
	fC = a4
	ah = c2
	goto az
as:
	f8 = int32(*(*int16)(unsafe.Add(a, uint32(A+26))))
	a5 = f8
	goto at
a:
	m.StepsLeft = b - 1
	Fn10525(m, l0, t, e, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if hX&4 == 0 {
		goto l
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ft = hY - 4
	hZ = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = hZ - 1
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	if fu != 0 {
		goto l
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fv = h0 - 4
	if fv == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if h1&4 == 0 {
		ag = R
		y = d
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fw = h2 - 4
	h3 = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = h3 - 1
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	if fx != 0 {
		ag = R
		y = d
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fy = h4 - 4
	if fy == 25542640 {
		ag = R
		y = d
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, fy)
	a = m.M
	b = m.StepsLeft
	ag = R
	y = d
	goto e
c:
	m.StepsLeft = b - 1
	cn = Fn10524(m, c+24, 25905040)
	a = m.M
	b = m.StepsLeft
	if cn < 0 {
		goto aJ
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[30])))
	aM = hS
aK:
	if dy == 1 {
		goto aL
	}
	m.StepsLeft = b - 1
	hU = Fn9232(m, aM, g)
	a = m.M
	b = m.StepsLeft
	J = hU
aM:
	af = 0
	if base.B2i32(J == af)|base.B2i32(af <= cn) != 0 {
		e = J
		d = af
		goto a
	}
	fs = 0
	m.StepsLeft = b - 1
	cp = Fn899(m, J, 25872728, 25904588, fs)
	a = m.M
	b = m.StepsLeft
	if cp == fs {
		e = J
		d = af
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cp)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+128))
	m.StepsLeft = b - 1
	m.T0[hW].(func(*base.Module, int32, int32))(m, cp, c+24)
	a = m.M
	b = m.StepsLeft
	e = J
	d = af
	goto a
m:
	e = 0
	d = cm
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	cm = 1
	goto m
au:
	c4 = int32(1) << (uint(c3) % 32)
	if c4&44 != 0 {
		fq = 1
		goto aw
	}
	if c4&17 != 0 {
		goto av
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A+36)))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	a7 = base.I32_extend16_s(c5)
	if a7 < 0 {
		goto aN
	}
	ap = a7 >> 5
aO:
	if a6 < ap {
		goto aP
	}
	c6 = ap
aQ:
	c7 = 0
	if c7 <= a6 {
		goto aR
	}
	aq = c7
aS:
	if c5&17 == 0 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	da = 1
	db = 0
	ba = da
	bb = db
	bc = db
	bd = ao + aq<<(uint(da)%32)
E:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bb
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	ga = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ga)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	dg = t + 3
	be = gb + dg<<4
	gc = *(*int32)(unsafe.Add(a, uint32(be)))
	if gc == 10 {
		goto aV
	}
	R = dg
aW:
	dx = 0
	gk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dx < gk {
		e = dx
		d = a4
		goto a
	}
	m.StepsLeft = b - 1
	dy = Fn10524(m, c+88, 25904976)
	a = m.M
	b = m.StepsLeft
	switch dy {
	case 0:
		goto aX
	case 1, 2:
		goto aY
	case 3:
		goto aZ
	case 4:
		goto a0
	case 5:
		goto a1
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	cm = 3
	goto m
aN:
	ap = f9
	goto aO
aP:
	c6 = a6
	goto aQ
aR:
	aq = c6
	goto aS
F:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	dd = 1
	a8 = dc + aq<<(uint(dd)%32)
	de = 0
	a9 = ap - aq
	if a9 < de {
		goto a2
	}
	if c8 < a9 {
		goto a3
	}
	O = a9
a4:
	if uint32(O) <= 1023 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = O
	df = 65512
a6:
	ba = df
	bb = a8
	bc = O
	bd = a8
	goto E
aT:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(A+40))))
	if a7&2 != 0 {
		dc = ao
		goto F
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if c9 != 0 {
		dc = c9
		goto F
	}
	goto aU
a2:
	ba = dd
	bb = de
	bc = 0
	bd = a8
	goto E
a3:
	O = c8
	goto a4
a5:
	df = O<<5 | 8
	goto a6
aV:
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	bg = base.I32_extend16_s(dh)
	if bg < 0 {
		goto a7
	}
	ar = bg >> 5
a8:
	if bf < ar {
		goto a9
	}
	di = ar
ba:
	dj = 0
	if dj <= bf {
		goto bb
	}
	as = dj
bc:
	if dh&17 == 0 {
		goto bd
	}
be:
	dm = 1
	dn = 0
	u = dm
	at = dn
	Q = dn
	bj = ao + as<<(uint(dm)%32)
G:
	*(*int32)(unsafe.Add(a, uint32(c)+390)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+394)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bj
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ge&4 == 0 {
		goto o
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ds = gf - 4
	gg = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = gg - 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	if dt != 0 {
		goto o
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	du = gh - 4
	if du == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
o:
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(u)
	if u&2 == 0 {
		goto bf
	}
	dv = base.I32_extend16_s(u) >> 5 << 1
	if dv != 0 {
		goto bg
	}
bh:
	if u&4 == 0 {
		goto f
	}
	bk = Q - 4
	gj = *(*int32)(unsafe.Add(a, uint32(bk)))
	dw = gj - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dw
	if dw != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
f:
	R = t + 4
	goto aW
a7:
	ar = gd
	goto a8
a9:
	di = bf
	goto ba
bb:
	as = di
	goto bc
H:
	dp = 1
	bh = do + as<<(uint(dp)%32)
	dq = 0
	bi = ar - as
	if bi < dq {
		goto bi
	}
	if dk < bi {
		goto bj
	}
	P = bi
bk:
	if uint32(P) <= 1023 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+386)) = P
	dr = 65512
bm:
	u = dr
	at = P
	Q = bh
	bj = bh
	goto G
bd:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(be)+8)))
	if bg&2 != 0 {
		do = ao
		goto H
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dl != 0 {
		do = dl
		goto H
	}
	goto be
bi:
	u = dp
	at = 0
	Q = dq
	bj = bh
	goto G
bj:
	P = dk
	goto bk
bl:
	dr = P<<5 | 8
	goto bm
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	if 0 <= base.I32_extend16_s(u) {
		goto f
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+386))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gi
	goto f
bg:
	base.MemoryCopy(m, N, c+384, dv)
	goto bh
a1:
	m.StepsLeft = b - 1
	fm = Fn1061(m, 268)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ae = Fn10179(m, fm, 2, g, l3)
	a = m.M
	b = m.StepsLeft
	hO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < hO {
		goto bn
	}
	fn = 1
	hP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fo = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if fo < 0 {
		goto bo
	}
	fp = fo >> 5
bp:
	if fp <= 0 {
		e = ae
		d = fn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+188))
	m.StepsLeft = b - 1
	m.T0[hR].(func(*base.Module, int32, int32, int32))(m, ae, c+24, c+384)
	a = m.M
	b = m.StepsLeft
	e = ae
	d = fn
	goto a
a0:
	m.StepsLeft = b - 1
	fj = Fn1061(m, 268)
	a = m.M
	b = m.StepsLeft
	if fj == 0 {
		goto n
	}
	aL = 1
	m.StepsLeft = b - 1
	ad = Fn10179(m, fj, aL, g, l3)
	a = m.M
	b = m.StepsLeft
	hK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < hK {
		e = ad
		d = aL
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fk = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if fk < 0 {
		goto bq
	}
	fl = fk >> 5
br:
	if fl <= 0 {
		e = ad
		d = aL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(ad)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+188))
	m.StepsLeft = b - 1
	m.T0[hN].(func(*base.Module, int32, int32, int32))(m, ad, c+24, c+384)
	a = m.M
	b = m.StepsLeft
	e = ad
	d = aL
	goto a
aZ:
	m.StepsLeft = b - 1
	fe = Fn1061(m, 268)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto n
	}
	ff = 0
	m.StepsLeft = b - 1
	ac = Fn10179(m, fe, ff, g, l3)
	a = m.M
	b = m.StepsLeft
	hG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ff < hG {
		goto bs
	}
	fg = 1
	hH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fh = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if fh < 0 {
		goto bt
	}
	fi = fh >> 5
bu:
	if fi <= 0 {
		e = ac
		d = fg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(ac)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+188))
	m.StepsLeft = b - 1
	m.T0[hJ].(func(*base.Module, int32, int32, int32))(m, ac, c+24, c+384)
	a = m.M
	b = m.StepsLeft
	e = ac
	d = fg
	goto a
aY:
	cc = 0
	hw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if H < cc {
		goto bv
	}
	o = H >> 5
bw:
	if o <= 0 {
		I = cc
		goto p
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if H&2 != 0 {
		goto bx
	}
	eZ = hx
by:
	aH = cc
	cd = eZ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if uint32(aI) <= 255 {
		goto bA
	}
	e0 = 65535
	if base.B2i32(uint32((aI-8234)&e0) < 65508)|base.B2i32(uint32((aI-8208)&e0) < 24) != 0 {
		I = aH
		goto p
	}
bB:
	e1 = aH + 1
	if o != e1 {
		aH = e1
		cd = cd + 2
		goto bz
	}
	I = o
p:
	if H&1 != 0 {
		goto c
	}
	e2 = H & 2
	ce = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if I < o {
		goto bC
	}
	cf = o
bD:
	aJ = o - cf
	if aJ <= 0 {
		goto q
	}
	if e2 != 0 {
		goto bE
	}
	e3 = ce
bF:
	cg = cf<<1 + e3
	if cg == 25905028 {
		goto q
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if hz != 58 {
		goto c
	}
	if uint32(aJ) < 2 {
		goto q
	}
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+2)))
	if hA != 58 {
		goto c
	}
	if 1 < aJ {
		goto I
	}
	goto c
aX:
	m.StepsLeft = b - 1
	gl = Fn10524(m, c+24, 25905008)
	a = m.M
	b = m.StepsLeft
	switch gl {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto bI
	case 3:
		goto bJ
	default:
	}
	l = c + 24
	bt = 0
	gS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bu < bt {
		goto bK
	}
	D = bu >> 5
bL:
	dT = 0
	if base.B2i32(D <= dT)|base.B2i32(D == dT) != 0 {
		x = bt
		goto r
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bu&2 != 0 {
		goto bM
	}
	dU = gT
bN:
	av = bt
	bv = dU
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	if uint32(aw) <= 255 {
		goto bP
	}
	dV = 65535
	if base.B2i32(uint32((aw-8234)&dV) < 65508)|base.B2i32(uint32((aw-8208)&dV) < 24) != 0 {
		x = av
		goto r
	}
bQ:
	bw = av + 1
	if base.B2i32(bw < D)&base.B2i32(uint32(bw) < uint32(D)) != 0 {
		av = bw
		bv = bv + 2
		goto bO
	}
	x = D
r:
	E = 2
	dW = 25905028
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if dX&1 != 0 {
		U = 255
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = base.I32_extend16_s(dX)
	if bx < 0 {
		goto bR
	}
	ax = bx >> 5
bS:
	if x < ax {
		goto bT
	}
	dY = ax
bU:
	dZ = 0
	if dZ <= x {
		goto bV
	}
	by = dZ
bW:
	d0 = ax - by
	if E < d0 {
		goto bX
	}
	T = d0
bY:
	gW = base.B2i32(T < E)
	bz = base.B2i32(E < T) - gW
	if T < E {
		goto bZ
	}
	bA = E
b0:
	if bA <= 0 {
		U = bz
		goto g
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bx&2 != 0 {
		goto b1
	}
	d1 = gX
b2:
	d2 = by<<1 + d1
	if d2 == dW {
		U = bz
		goto g
	}
	bB = dW
	bC = d2
	d3 = bA + 1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if d4 == d5 {
		goto b4
	}
	U = int32(uint32(d4-d5)>>15) | 1
g:
	if base.I32_extend8_s(U) == 0 {
		goto b5
	}
	ca = 1
	m.StepsLeft = b - 1
	aG = Fn10152(m, g, l3)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		cm = ca
		goto m
	}
	eY = 0
	m.StepsLeft = b - 1
	cb = Fn899(m, aG, 25872728, 25895488, eY)
	a = m.M
	b = m.StepsLeft
	if cb == eY {
		e = aG
		d = ca
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(cb)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+280))
	m.StepsLeft = b - 1
	m.T0[hv].(func(*base.Module, int32, int32, int32, int32))(m, cb, c+24, c+384, l3)
	a = m.M
	b = m.StepsLeft
	e = aG
	d = ca
	goto a
bJ:
	m.StepsLeft = b - 1
	S = Fn11024(m, g, l3, 25895896)
	a = m.M
	b = m.StepsLeft
	dM = 0
	gG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gG <= dM {
		goto b6
	}
	dR = dM
b7:
	dS = dR
b8:
	e = dS
	d = 2
	goto a
bI:
	gD = *(*int32)(unsafe.Add(a, _consts[31]))
	if gD == 0 {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, _consts[32]))
	if dK == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	gE = Fn9075(m, dK, g, 3, l3)
	a = m.M
	b = m.StepsLeft
	dL = gE
b9:
	e = dL
	d = 1
	goto a
bH:
	gn = m.G0
	dz = 48
	j = gn - dz
	m.G0 = j
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	dA = 8498129
	dB = j + 16
	bl = 32
	B = j + 12
	gp = m.G0
	h = gp - dz
	m.G0 = h
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch gq {
	case 0:
		bm = 8637602
		goto s
	case 1:
		goto ca
	case 2:
		goto cb
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	m.StepsLeft = b - 1
	gm = Fn10152(m, g, l3)
	a = m.M
	b = m.StepsLeft
	e = gm
	d = 1
	goto a
cc:
	bo = 2
	ib = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if ib == 32772547957449569 {
		goto cd
	}
	dG = bo
ce:
	gz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 0 < gz {
		goto cf
	}
	dH = dG
cg:
	if C <= 0 {
		goto ch
	}
	bp = dH
ci:
	gA = *(*int32)(unsafe.Add(a, _consts[31]))
	if gA == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, _consts[32]))
	if dI == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	gB = Fn9075(m, dI, g, bp, l3)
	a = m.M
	b = m.StepsLeft
	dJ = gB
cj:
	m.G0 = j + 48
	e = dJ
	d = 1
	goto a
s:
	au = 0
	gs = *(*int32)(unsafe.Add(a, uint32(B)))
	if au < gs {
		C = au
		goto d
	}
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if gt != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	C = au
d:
	m.G0 = h + 48
	goto cc
ca:
	bm = l0 + 95
	goto s
cb:
	gr = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if dC != 0 {
		goto cl
	}
	dD = 8637602
cm:
	bm = dD
	goto s
cl:
	dD = dC
	goto cm
ck:
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dB
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 25543348
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(gu)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = dA
	m.StepsLeft = b - 1
	gv = Fn1018(m, dA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = gv
	ia = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ia
	m.StepsLeft = b - 1
	Fn8629(m, bm, h+8, h+16, B)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 0 < gw {
		C = au
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+32))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	if gx != 0 {
		bn = 15
		goto L
	}
	if v < 0 {
		C = v
		goto d
	}
	if v < bl {
		goto cn
	}
	if v == bl {
		goto co
	}
	dF = 15
cp:
	bn = dF
L:
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	C = v
	goto d
cn:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(v+dB))) = uint8(dE)
	gy = *(*int32)(unsafe.Add(a, uint32(B)))
	if gy == -124 {
		bn = dE
		goto L
	}
	C = v
	goto d
co:
	dF = -124
	goto cp
cd:
	dG = 12
	goto ce
cf:
	dH = bo
	goto cg
ch:
	bp = bo
	goto ci
K:
	m.StepsLeft = b - 1
	gC = Fn10151(m, g, bp, l3)
	a = m.M
	b = m.StepsLeft
	dJ = gC
	goto cj
J:
	m.StepsLeft = b - 1
	gF = Fn10151(m, g, 3, l3)
	a = m.M
	b = m.StepsLeft
	dL = gF
	goto b9
b6:
	dN = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(dN)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	m.StepsLeft = b - 1
	bq = m.T0[gI].(func(*base.Module, int32) int32)(m, dN)
	a = m.M
	b = m.StepsLeft
	gJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dO = gJ - 1
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dO
	if dO == 0 {
		goto cq
	}
cr:
	if bq == 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	w = Fn899(m, bq, 25896052, 25895488, 0)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto ct
	}
cu:
	dR = bq
	goto b7
cq:
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if br != 0 {
		goto cv
	}
	bs = S
cw:
	gK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if br != 0 {
		goto cx
	}
	dP = 4
cy:
	gL = *(*int32)(unsafe.Add(a, uint32(gK+dP)))
	m.StepsLeft = b - 1
	m.T0[gL].(func(*base.Module, int32))(m, bs)
	a = m.M
	b = m.StepsLeft
	goto cr
cv:
	bs = br
	goto cw
cx:
	dP = 12
	goto cy
cs:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	dS = 0
	goto b8
ct:
	dQ = 0
	gM = *(*int32)(unsafe.Add(a, uint32(w)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+116))
	m.StepsLeft = b - 1
	m.T0[gN].(func(*base.Module, int32, int32))(m, w, dQ)
	a = m.M
	b = m.StepsLeft
	gO = *(*int32)(unsafe.Add(a, uint32(w)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+264))
	m.StepsLeft = b - 1
	m.T0[gP].(func(*base.Module, int32, int32))(m, w, dQ)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int32)(unsafe.Add(a, uint32(w)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+92))
	m.StepsLeft = b - 1
	m.T0[gR].(func(*base.Module, int32, int32))(m, w, 1)
	a = m.M
	b = m.StepsLeft
	goto cu
bK:
	D = gS
	goto bL
bM:
	dU = c + 30
	goto bN
bP:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[34]))))
	if gU&4 != 0 {
		goto bQ
	}
	x = av
	goto r
bR:
	ax = gV
	goto bS
bT:
	dY = x
	goto bU
bV:
	by = dY
	goto bW
bX:
	T = E
	goto bY
bZ:
	bA = T
	goto b0
b1:
	d1 = c + 30
	goto b2
b4:
	d6 = 2
	d7 = 1
	d8 = d3 - d7
	if d7 < d8 {
		bB = bB + d6
		bC = bC + d6
		d3 = d8
		goto b3
	}
	U = bz
	goto g
b5:
	n = c + 624
	bD = x + 2
	d9 = 2147483647
	gY = m.G0
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	bE = base.I32_extend16_s(ea)
	if bE < 0 {
		goto cz
	}
	ay = bE >> 5
cA:
	if bD < ay {
		goto cB
	}
	eb = ay
cC:
	ec = 0
	if ec <= bD {
		goto cD
	}
	az = ec
cE:
	if ea&17 == 0 {
		goto cF
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	eh = c + 628
	ei = l + az<<1 + 6
cH:
	g0 = 1
	*(*uint16)(unsafe.Add(a, uint32(eh))) = uint16(g0)
	ej = 0
	el = ej
	em = ej
	en = ei
cI:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = em
	*(*int32)(unsafe.Add(a, uint32(gY-16)+12)) = en
	i = c + 152
	eo = 0
	m.StepsLeft = b - 1
	Fn9852(m, i, n, eo, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn9539(m, c+384, i, g)
	a = m.M
	b = m.StepsLeft
	g1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g1 <= eo {
		goto cJ
	}
cK:
	bU = 0
M:
	m.StepsLeft = b - 1
	Fn9547(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = 25543456
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+188)))
	if hf != 2 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+212))
	if Z == 0 {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eE = 0
	if base.B2i32(bV == eE)|base.B2i32(bV == 25542640) == eE {
		goto cL
	}
cM:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eF = 0
	if base.B2i32(bW == eF)|base.B2i32(bW == 25542640) == eF {
		goto cN
	}
cO:
	if Z == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
t:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if bX != 0 {
		goto cP
	}
cQ:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+148))
	if bY != 0 {
		goto cR
	}
cS:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+140))
	if aa == 0 {
		goto N
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if hg == 0 {
		goto O
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if eG == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, eG)
	a = m.M
	b = m.StepsLeft
O:
	if aa == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
N:
	hh = *(*int32)(unsafe.Add(a, uint32(i)+112))
	switch hh - 1 {
	case 0, 1:
		goto cT
	default:
	}
P:
	b0 = c + 180
	*(*int32)(unsafe.Add(a, uint32(b0))) = 25879776
	p = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if p != 0 {
		goto cU
	}
cV:
	b5 = c + 168
	*(*int32)(unsafe.Add(a, uint32(b5))) = 25879776
	q = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if q != 0 {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if hq&4 == 0 {
		goto u
	}
	hr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eV = hr - 4
	hs = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = hs - 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	if eW != 0 {
		goto u
	}
	ht = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eX = ht - 4
	if eX == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
u:
	e = bU
	d = 1
	goto a
cz:
	ay = gZ
	goto cA
cB:
	eb = bD
	goto cC
cD:
	az = eb
	goto cE
cY:
	if uint32(F) <= 1023 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	ek = 65512
c0:
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(ek)
	el = F
	em = bF
	en = bF
	goto cI
Q:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	ef = c + 628
	bF = ee + az<<1
	eg = ay - az
	if d9 < eg {
		goto c1
	}
	F = eg
c2:
	if 0 <= F {
		goto cY
	}
	eh = ef
	ei = bF
	goto cH
cF:
	if bE&2 != 0 {
		goto c3
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ed != 0 {
		ee = ed
		goto Q
	}
	goto cG
c3:
	ee = c + 30
	goto Q
c1:
	F = d9
	goto c2
cZ:
	ek = F<<5 | 8
	goto c0
cJ:
	m.StepsLeft = b - 1
	f = Fn1061(m, 360)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 7
		goto cK
	}
	m.StepsLeft = b - 1
	ep = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25543456
	if ep != 0 {
		goto c4
	}
	er = eq
c5:
	m.StepsLeft = b - 1
	Fn8478(m, f+8, ep+er+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	es = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(et)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 25543456
	if es != 0 {
		goto c6
	}
	eu = et
c7:
	m.StepsLeft = b - 1
	Fn8478(m, f+44, es+eu+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 25905676
	m.StepsLeft = b - 1
	Fn9542(m, f+80, G)
	a = m.M
	b = m.StepsLeft
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+324)) = uint8(g2)
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, f+324, G+188)
	a = m.M
	b = m.StepsLeft
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+188)))
	switch g3 {
	case 0:
		bN = 8637602
		goto R
	case 1:
		goto c8
	case 2:
		goto c9
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	er = 648
	goto c5
c6:
	eu = 648
	goto c7
R:
	bO = 0
	ha = m.G0
	aD = ha - 48
	m.G0 = aD
	m.StepsLeft = b - 1
	aE = Fn8485(m, aD+12, bN, bO, bO, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hb = Fn8486(m, f+4, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE))) = 25543456
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if hc != 2 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if X == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eA = 0
	if base.B2i32(bP == eA)|base.B2i32(bP == 25542640) == eA {
		goto da
	}
db:
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eB = 0
	if base.B2i32(bQ == eB)|base.B2i32(bQ == 25542640) == eB {
		goto dc
	}
dd:
	if X == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
v:
	bR = 0
	m.StepsLeft = b - 1
	aF = Fn8485(m, aD+12, bN, bR, bR, bR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hd = Fn8486(m, f+40, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF))) = 25543456
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if he != 2 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if Y == 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eC = 0
	if base.B2i32(bS == eC)|base.B2i32(bS == 25542640) == eC {
		goto de
	}
df:
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eD = 0
	if base.B2i32(bT == eD)|base.B2i32(bT == 25542640) == eD {
		goto dg
	}
dh:
	if Y == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = aD + 48
	bU = f
	goto M
c8:
	bN = G + 203
	goto R
c9:
	g4 = *(*int32)(unsafe.Add(a, uint32(G)+212))
	ev = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	if ev != 0 {
		goto di
	}
	bG = 8637602
dj:
	bH = 0
	g5 = m.G0
	aA = g5 - 48
	m.G0 = aA
	m.StepsLeft = b - 1
	aB = Fn8485(m, aA+12, bG, bH, bH, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g6 = Fn8486(m, f+4, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB))) = 25543456
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if g7 != 2 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if V == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ew = 0
	if base.B2i32(bI == ew)|base.B2i32(bI == 25542640) == ew {
		goto dk
	}
dl:
	bJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ex = 0
	if base.B2i32(bJ == ex)|base.B2i32(bJ == 25542640) == ex {
		goto dm
	}
dn:
	if V == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
x:
	bK = 0
	m.StepsLeft = b - 1
	aC = Fn8485(m, aA+12, bG, bK, bK, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g8 = Fn8486(m, f+40, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC))) = 25543456
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if g9 != 2 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if W == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ey = 0
	if base.B2i32(bL == ey)|base.B2i32(bL == 25542640) == ey {
		goto do
	}
dp:
	bM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ez = 0
	if base.B2i32(bM == ez)|base.B2i32(bM == 25542640) == ez {
		goto dq
	}
dr:
	if W == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = aA + 48
	bU = f
	goto M
di:
	bG = ev
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto dn
do:
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	goto dr
da:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto db
dc:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto df
dg:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto dh
cL:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto cO
cP:
	if bX != 25542640 {
		goto ds
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = 0
	goto cQ
ds:
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
	goto dt
cR:
	if bY != 25542640 {
		goto du
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = 0
	goto cS
du:
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	goto dv
cT:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if bZ == 0 {
		goto P
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bZ)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	m.StepsLeft = b - 1
	m.T0[hj].(func(*base.Module, int32))(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto P
cU:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	eH = 0
	if base.B2i32(b1 == eH)|base.B2i32(b1 == 25542640) == eH {
		goto dw
	}
dx:
	eI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 0 < eI {
		goto dy
	}
dz:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if hm == 0 {
		goto S
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eN == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
S:
	if p != 25542640 {
		goto dA
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = 0
	goto cV
dw:
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	goto dx
dy:
	b2 = 0
	eJ = eI
	eK = 0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(hk+b2)))
	eL = 0
	if base.B2i32(b3 == eL)|base.B2i32(b3 == 25542640) == eL {
		goto dD
	}
	b4 = eJ
dE:
	eM = eK + 1
	if eM < b4 {
		b2 = b2 + 4
		eJ = b4
		eK = eM
		goto dC
	}
	goto dz
dD:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	hl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b4 = hl
	goto dE
dA:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto dB
cW:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+52))
	eO = 0
	if base.B2i32(b6 == eO)|base.B2i32(b6 == 25542640) == eO {
		goto dF
	}
dG:
	eP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < eP {
		goto dH
	}
dI:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if hp == 0 {
		goto T
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eU == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
T:
	if q != 25542640 {
		goto dJ
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 0
	goto cX
dF:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	goto dG
dH:
	b7 = 0
	eQ = eP
	eR = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(hn+b7)))
	eS = 0
	if base.B2i32(b8 == eS)|base.B2i32(b8 == 25542640) == eS {
		goto dM
	}
	b9 = eQ
dN:
	eT = eR + 1
	if eT < b9 {
		b7 = b7 + 4
		eQ = b9
		eR = eT
		goto dL
	}
	goto dI
dM:
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b9 = ho
	goto dN
dJ:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto dK
bv:
	o = hw
	goto bw
bx:
	eZ = N
	goto by
bA:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[34]))))
	if hy&4 != 0 {
		goto bB
	}
	I = aH
	goto p
I:
	e4 = I + 2
	if e4 < o {
		goto dO
	}
	aK = o
dP:
	if H&16 == 0 {
		goto dQ
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 25837860
	e5 = 1
	e6 = 0
	ci = N + aK<<(uint(e5)%32)
	cj = e6
	ck = e6
	cl = e5
U:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ck
	*(*uint16)(unsafe.Add(a, uint32(c)+388)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	m.StepsLeft = b - 1
	hB = Fn9235(m, c+384, g, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 25837860
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+388)))
	if hC&4 == 0 {
		goto z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+400))
	fb = hD - 4
	hE = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = hE - 1
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	if fc != 0 {
		goto z
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+400))
	fd = hF - 4
	if fd == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
z:
	e = hB
	d = 0
	goto a
q:
	if aJ < 2 {
		goto c
	}
	goto I
bC:
	cf = I
	goto bD
bE:
	e3 = N
	goto bF
dO:
	aK = e4
	goto dP
V:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 25837860
	e8 = 1
	ch = e7 + aK<<(uint(e8)%32)
	e9 = 0
	ab = o - aK
	if ab < e9 {
		goto dS
	}
	if uint32(ab) <= 1023 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = ab
	fa = 65512
dU:
	ci = ch
	cj = ab
	ck = ch
	cl = fa
	goto U
dQ:
	if e2 != 0 {
		e7 = N
		goto V
	}
	if ce != 0 {
		e7 = ce
		goto V
	}
	goto dR
dS:
	ci = ch
	cj = 0
	ck = e9
	cl = e8
	goto U
dT:
	fa = ab<<5 | 8
	goto dU
bs:
	e = ac
	d = 1
	goto a
bt:
	fi = hH
	goto bu
bq:
	fl = hL
	goto br
bn:
	e = ae
	d = 1
	goto a
bo:
	fp = hP
	goto bp
aJ:
	aM = 2
	goto aK
aL:
	co = -1
	if aM == co {
		goto dV
	}
	fr = aM + 4
dW:
	m.StepsLeft = b - 1
	hT = Fn9233(m, co, fr, g)
	a = m.M
	b = m.StepsLeft
	J = hT
	goto aM
dV:
	fr = co
	goto dW
ax:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	fz = h5 + a5<<2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if base.B2i32(fA == 6)|base.B2i32(fA == y) == 0 {
		goto dX
	}
dY:
	*(*int32)(unsafe.Add(a, uint32(fz))) = y
	goto ay
dX:
	h6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+232)) = uint8(h6)
	goto dY
ae:
	fG = 2
	goto af
}
func Fn11100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ey, aY, ez, d, C, eA, eB, b6, eC, eD, eE, ag, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, b7, eN, f, eO, eP, eQ, eR, eS, eT, eU, eV, b8 int32
	var eW, b9, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, v, ah int32
	var e9, fa, fb, fc, aZ, ca, cb, a0, cc, fd, b, ai, fe, ff, e, U int32
	var fg, cd, i, g, n, G, aj, H, V, fh, W, ak, aL, fi, al, aM int32
	var fj, a1, a2, I, ce, am, cf, cg, ch, w, fk, o, an, p, ci, J int32
	var fl, fm, fn, fo, cj, fp, fq, fr, fs, ft, ck, a3, aN, cl, cm, cn int32
	var a4, a5, fu, co, a6, fv, ao, cp, fw, fx, fy, cq, fz, fA, fB, cr int32
	var fC, fD, a7, a8, ap, a9, fE, aq, aO, fF, ar, aP, fG, ba, bb, cs int32
	var ct, bc, cu, cv, q, as, r, cw, K, fH, fI, fJ, fK, cx, fL, fM int32
	var fN, fO, fP, cy, bd, aQ, cz, cA, cB, be, bf, fQ, cC, bg, fR, cD int32
	var cE, cF, cG, bh, bi, cH, fS, cI, aR, cJ, cK, bj, cL, cM, cN, cO int32
	var X, fT, aS, fU, fV, bk, cP, cQ, fW, cR, cS, cT, at, au, cU, fX int32
	var fY, fZ, cV, f0, f1, f2, cW, f3, bl, f4, f5, cX, f6, f7, f8, bm int32
	var f9, ga, gb, cY, gc, gd, ge, cZ, gf, gg, gh, c0, gi, gj, c1, gk int32
	var gl, gm, c2, gn, gp, bn, bo, aT, bp, Y, c3, s, av, c4, t, c5 int32
	var L, gq, gr, gs, gt, c6, gu, gv, gw, gx, gy, c7, bq, aU, c8, c9 int32
	var da, br, bs, gz, db, bt, gA, x, N, O, dc, Z, gB, aa, aw, dd int32
	var de, ax, df, dg, bu, bv, D, dh, ay, di, dj, dk, y, P, dl, az int32
	var bw, gC, aA, dm, dn, aB, do, dp, bx, by, dq, dr, ds, dt, du, dv int32
	var gD, aC, bz, dw, gE, gF, gG, gH, dx, dy, gI, gJ, bA, dz, gK, gL int32
	var bB, bC, gM, dA, bD, gN, gO, dB, dC, gP, gQ, dD, ab, dE, dF, gR int32
	var dG, bE, bF, dH, gS, dI, aV, dJ, bG, dK, dL, dM, dN, ac, dO, gT int32
	var aW, gU, gV, bH, dP, dQ, gW, dR, dS, dT, dU, aD, aE, gX, gY, gZ int32
	var bI, g0, g1, g2, dV, g3, bJ, g4, g5, dW, g6, g7, g8, bK, g9, ha int32
	var hb, dX, hc, hd, he, hf, hg, hh, dY, hi, hj, hk, bL, hl, hm, hn int32
	var dZ, ho, hp, hq, d0, d1, hr, aF, bM, d2, hs, ht, hu, hv, d3, d4 int32
	var hw, hx, bN, d5, hy, hz, bO, bP, hA, d6, bQ, hB, hC, d7, d8, hD int32
	var hE, d9, ad, ea, hF, hG, hH, eb, hI, hJ, hK, ec, hL, hM, bR, bS int32
	var bT, ae, af, ed, bU, ee, ef, hN, aG, bV, eg, hO, hP, hQ, hR, eh int32
	var ei, hS, hT, bW, ej, hU, hV, bX, bY, hW, ek, bZ, hX, hY, el, em int32
	var hZ, h0, en, E, eo, h1, aH, h2, ep, eq, h3, er, h4, h5, h6, b0 int32
	var es, h, z, A, B, et, j, k, l, Q, u, R, aI, h7, eu, ev int32
	var ew, aJ, aK, S, h8, h9, b1, b2, aX, b3, b4, ia, ib, ic int32
	var ex, b5, id, F, T, ie int64
	_, _, _, _, _, _, _ = eD, eG, fi, fj, fF, fG, ia
	ey = l4
	aY = 0
	ez = m.G0
	d = ez - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	if C != 0 {
		goto J
	}
K:
	if l1 == 0 {
		goto L
	}
	b7 = l2 + 16
	ex = *(*int64)(unsafe.Add(a, uint32(b7)))
	if ex&-4294967296 == -489626271744 {
		goto M
	}
	eN = m.G0
	f = eN - 16
	m.G0 = f
	b5 = *(*int64)(unsafe.Add(a, uint32(b7)))
	if b5&-4294967296 == -498216206336 {
		goto N
	}
	F = b5
O:
	T = F & -4294967296
	if T != -541165879296 {
		goto P
	}
	m.StepsLeft = c - 1
	eS = Fn1778(m, l0, base.I32_wrap_i64(F), 0)
	a = m.M
	c = m.StepsLeft
	v = eS
d:
	m.G0 = f + 16
	ah = v
Q:
	if ah == 0 {
		goto R
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if fa&16 != 0 {
		goto S
	}
	m.StepsLeft = c - 1
	fc = Fn5955(m, ah, l0)
	a = m.M
	c = m.StepsLeft
	aZ = fc
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	ca = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cb
	if aZ == 0 {
		goto U
	}
	a0 = d + 8
V:
	cc = 0
	fd = m.G0
	b = fd - 128
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(a0)))
	fe = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if fe == cc {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 343597383688
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 | 1
	U = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(U)
	fg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cd&64 != 0 {
		goto X
	}
	i = fg
Y:
	g = b + 12
	n = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if cd&1024 != 0 {
		goto Z
	}
	if n == 0 {
		E = U
		goto f
	}
	x = U
	N = aY
	O = aY
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dc = N << 1
	Z = i + dc
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if gB != 37 {
		goto ab
	}
	aa = N + 2
	if uint32(n) <= uint32(aa) {
		z = b
		A = d
		B = e
		goto e
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(Z+2))))
	dd = aw - 48
	de = dd & 65535
	if uint32(de) < 10 {
		goto n
	}
	switch aw - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
		z = b
		A = d
		B = e
	}
e:
	et = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 105, et, 1)
	a = m.M
	c = m.StepsLeft
	Q = et
	u = z
	R = A
	aI = B
h:
	h7 = *(*int32)(unsafe.Add(a, uint32(u)+112))
	switch h7 - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
		aJ = Q
		aK = u
		S = R
	}
g:
	m.G0 = aK + 128
	h8 = *(*int32)(unsafe.Add(a, uint32(S)))
	h9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b1 = h8
	b2 = h9
	aX = S
	b3 = aJ
o:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if b4 != 0 {
		goto ae
	}
af:
	m.G0 = aX + 16
	m.StepsLeft = c
	return b3
J:
	eA = 0
	eB = d + 12
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(eC) <= uint32(b6) {
		goto ag
	}
ah:
	eD = 4
	eE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+4))))
	ag = eE + b6*40
	eF = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag))), uint32(ey))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+4)), uint32(eA))
	eG = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+8)), uint32(eB))
	eH = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+32)), uint32(eH))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+24)), uint32(eF))
	eI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	eJ = eI + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+8)), uint32(eJ))
	goto K
ag:
	m.StepsLeft = c - 1
	Fn5250(m, C)
	a = m.M
	c = m.StepsLeft
	goto ah
U:
	b1 = ca
	b2 = cb
	aX = d
	b3 = 0
	goto o
L:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[2])))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+2112))
	aZ = eM
	goto T
M:
	ah = base.I32_wrap_i64(ex)
	goto Q
ai:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[2])))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+1300))
	v = e8
	goto d
aj:
	e4 = *(*int32)(unsafe.Add(a, uint32(f)))
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	v = 0
	goto d
N:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eO
	m.StepsLeft = c - 1
	eP = Fn6869(m, l0, 3, f+8)
	a = m.M
	c = m.StepsLeft
	if eP == 0 {
		goto aj
	}
	id = *(*int64)(unsafe.Add(a, uint32(f)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	F = id
	goto O
ak:
	if uint64(F) <= 18446743528248705023 {
		goto al
	}
	if T <= -493921239041 {
		goto am
	}
	if T != -493921239040 {
		goto an
	}
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(F)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 32
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eX
	m.StepsLeft = c - 1
	eY = Fn5390(m, l0, f+8, 10)
	a = m.M
	c = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	v = eY
	goto d
P:
	if T != -489626271744 {
		goto ak
	}
	v = base.I32_wrap_i64(F)
	goto d
al:
	m.StepsLeft = c - 1
	eT = Fn1790(m, l0, base.F64_reinterpret_i64(F), 10)
	a = m.M
	c = m.StepsLeft
	v = eT
	goto d
p:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[2])))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+2112))
	v = e3
	goto d
am:
	if T == -532575944704 {
		goto ai
	}
	if T != -515396075520 {
		goto p
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[2])))
	if base.I32_wrap_i64(F) != 0 {
		goto ao
	}
	b8 = 544
ap:
	eW = *(*int32)(unsafe.Add(a, uint32(eV+b8)))
	v = eW
	goto d
ao:
	b8 = 1876
	goto ap
an:
	if T != -485331304448 {
		goto p
	}
	b9 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, b9)
	a = m.M
	c = m.StepsLeft
	v = b9
	goto d
R:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	b1 = l0 + 24
	b2 = e9
	aX = d
	b3 = 0
	goto o
S:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 24
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fb
	a0 = d + 8
	goto V
W:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(ff)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ie | -489626271744
	aJ = 1
	aK = b
	S = d
	goto g
X:
	i = ai + U
	goto Y
c:
	Q = 0
	u = j
	R = k
	aI = l
	goto h
b:
	if h == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	z = b
	A = d
	B = e
	goto e
a:
	h = 0
	goto b
f:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if eo == E {
		goto aq
	}
	if 1073741823 <= uint32(E-eo) {
		goto ar
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if h4 == 1 {
		goto as
	}
	m.StepsLeft = c - 1
	h6 = Fn5138(m, b+8, er, 0)
	a = m.M
	c = m.StepsLeft
	b0 = h6
at:
	if b0 == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	es = b0
au:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(es) | -489626271744
	Q = 1
	u = b
	R = d
	aI = e
	goto h
Z:
	if n == 0 {
		E = U
		goto f
	}
	G = cc
	aj = U
	H = aY
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = G + i
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if fh != 37 {
		goto aw
	}
	W = G + 2
	if uint32(n) <= uint32(W) {
		z = b
		A = d
		B = e
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	aL = ak - 48
	fi = base.B2i32(uint32(aL&255) < 10)
	if uint32(aL&255) < 10 {
		goto q
	}
	switch ak - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto q
	default:
		z = b
		A = d
		B = e
		goto e
	}
ax:
	if base.B2i32(Y == 0)|base.B2i32(uint32(n) <= uint32(Y)) != 0 {
		E = aT
		goto f
	}
	s = b + 8
	av = Y + i
	c4 = i + n
	t = c4 - av
	c5 = b + 12
	L = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(s)+104))
	if gq == 1 {
		goto ay
	}
	gw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(gw-L) < uint32(t) {
		goto az
	}
	c7 = L
aA:
	bq = c7 + t
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bq
	if uint32(bq) < uint32(L) {
		goto aB
	}
	if av != 0 {
		goto aC
	}
	aU = 1
aD:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if c8 != 0 {
		goto aE
	}
	c9 = 2
aF:
	da = L<<1 + c9
	if uint32(t) <= 15 {
		goto aG
	}
	m.StepsLeft = c - 1
	Fn315(m, aU, t, da, bq-L)
	a = m.M
	c = m.StepsLeft
i:
	bt = 1
r:
	if bt == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = gA
	goto f
j:
	c3 = bp + 1
	if uint32(c3) < uint32(n) {
		G = c3
		aj = aT
		H = Y
		goto av
	}
	goto ax
aw:
	aT = aj
	bp = G
	Y = H
	goto j
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(W+i))))
	aM = al - 48
	fj = base.B2i32(uint32(aM&255) < 10)
	if uint32(aM&255) < 10 {
		goto aH
	}
	switch al - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		z = b
		A = d
		B = e
		goto e
	}
aH:
	if uint32(aL&255) < 10 {
		a1 = aL
		goto s
	}
	if uint32((ak-65)&255) <= 25 {
		goto aI
	}
	a1 = ak - 87
s:
	if uint32(aM&255) < 10 {
		a2 = aM
		goto t
	}
	if uint32((al-65)&255) <= 25 {
		goto aJ
	}
	a2 = al - 87
t:
	I = a1&255<<4 + a2&255
	if 128 <= uint32(I) {
		goto aK
	}
	if l3 != 0 {
		goto aL
	}
aM:
	if uint32(H) < uint32(G) {
		goto aN
	}
	ao = aj
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fw == 1 {
		goto aP
	}
	if cp == ao {
		goto aQ
	}
	cr = ao
aR:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint16)(unsafe.Add(a, uint32(fC+cr<<1))) = uint16(I)
aS:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bn = W
	bo = fD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	aT = bo
	bp = bn
	Y = bn + 1
	goto j
aI:
	a1 = ak - 55
	goto s
aJ:
	a2 = al - 55
	goto t
aU:
	if 2 <= uint32(w) {
		goto aV
	}
	cu = aj
	cv = W
aW:
	if uint32(H) < uint32(G) {
		goto aX
	}
	cD = I
aY:
	cE = -1
	cF = cD & int32(int64(cE<<(uint(7-w)%32))^int64(cE)) & 255
	cG = w - 1
	if cG&3 != 0 {
		goto aZ
	}
	cJ = am
	cK = cG
	bj = cF
	cL = cu
	cM = b + 124
a0:
	if 3 <= uint32(w-2) {
		goto a1
	}
	at = cJ
	au = bj
	cU = cL
a2:
	fX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if uint32(au) < uint32(fX) {
		goto a3
	}
	if cU&67108832 == 864 {
		goto a4
	}
	if 65536 <= uint32(at) {
		goto a5
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ge == 1 {
		goto a6
	}
a7:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c1 == gk {
		goto a8
	}
	c2 = c1
a9:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint16)(unsafe.Add(a, uint32(gn+c2<<1))) = uint16(au)
u:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bn = cv
	bo = gp + 1
	goto aT
aK:
	ce = 1
	am = 0
	cf = 25495940
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cg = cf + 4
	ch = ce - 3
	w = am + 1
	if I<<(uint(w)%32)&128 != 0 {
		ce = ch
		am = w
		cf = cg
		goto ba
	}
	if base.B2i32(w == 1)|base.B2i32(4 < uint32(w)) != 0 {
		z = b
		A = d
		B = e
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(I)
	if uint32(G-ch) < uint32(n) {
		goto aU
	}
	h = 1
	goto b
aL:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(I+l3))))
	if fk != 0 {
		aT = aj
		bp = W
		Y = H
		goto j
	}
	goto aM
aN:
	o = b + 8
	an = H + i
	p = V - an
	ci = b + 12
	J = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if fl == 1 {
		goto bb
	}
	fr = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(fr-J) < uint32(p) {
		goto bc
	}
	ck = J
bd:
	a3 = ck + p
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a3
	if uint32(a3) < uint32(J) {
		goto be
	}
	if an != 0 {
		goto bf
	}
	aN = 1
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cl != 0 {
		goto bh
	}
	cm = 2
bi:
	cn = J<<1 + cm
	if uint32(p) <= 15 {
		goto bj
	}
	m.StepsLeft = c - 1
	Fn315(m, aN, p, cn, a3-J)
	a = m.M
	c = m.StepsLeft
k:
	a6 = 1
v:
	if a6 == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = fv
	goto aO
be:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	fm = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(fm) < uint32(p+J) {
		goto bk
	}
	cj = J
bl:
	if p != 0 {
		goto bm
	}
bn:
	fq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fq + p
	goto k
bk:
	m.StepsLeft = c - 1
	fn = Fn1105(m, ci, p)
	a = m.M
	c = m.StepsLeft
	if fn != 0 {
		fo = *(*int32)(unsafe.Add(a, uint32(o)+16))
		cj = fo
		goto bl
	}
	a6 = 0
	goto v
bm:
	fp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	base.MemoryCopy(m, fp+cj, an, p)
	goto bn
bc:
	m.StepsLeft = c - 1
	fs = Fn1106(m, ci, p)
	a = m.M
	c = m.StepsLeft
	if fs != 0 {
		ft = *(*int32)(unsafe.Add(a, uint32(o)+16))
		ck = ft
		goto bd
	}
	a6 = 0
	goto v
bf:
	aN = an
	goto bg
bh:
	cm = cl
	goto bi
bj:
	if an == V {
		goto k
	}
	a4 = cn
	a5 = aN
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(fu)
	co = a5 + 1
	if uint32(co) < uint32(p+aN) {
		a4 = a4 + 2
		a5 = co
		goto bo
	}
	goto k
aP:
	if cp == ao {
		goto bp
	}
	cq = ao
bq:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(cq+fz))) = uint8(I)
	goto aS
bp:
	m.StepsLeft = c - 1
	fx = Fn1105(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if fx == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = fy
	goto bq
aQ:
	m.StepsLeft = c - 1
	fA = Fn1106(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if fA == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cr = fB
	goto aR
aV:
	a7 = 0
	a8 = W
br:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = 1
	a9 = a8 + i
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a9+ap))))
	if fE != 37 {
		h = ap
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a9+2))))
	aO = aq - 48
	fF = base.B2i32(uint32(aO&255) < 10)
	if uint32(aO&255) < 10 {
		goto w
	}
	switch aq - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto w
	default:
		h = ap
		goto b
	}
bs:
	cu = bc
	cv = ct
	goto aW
w:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a9+3))))
	aP = ar - 48
	fG = base.B2i32(uint32(aP&255) < 10)
	if uint32(aP&255) < 10 {
		goto bt
	}
	switch ar - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		h = ap
		goto b
	}
bt:
	if uint32(aO&255) < 10 {
		ba = aO
		goto x
	}
	if uint32((aq-65)&255) <= 25 {
		goto bu
	}
	ba = aq - 87
x:
	if uint32(aP&255) < 10 {
		bb = aP
		goto y
	}
	if uint32((ar-65)&255) <= 25 {
		goto bv
	}
	bb = ar - 87
y:
	cs = ba&255<<4 + bb&255
	if cs&192 != 128 {
		h = ap
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(a7+(b+125)))) = uint8(cs)
	ct = a8 + 3
	bc = a7 + 1
	if am != bc {
		a7 = bc
		a8 = ct
		goto br
	}
	goto bs
bu:
	ba = aq - 55
	goto x
bv:
	bb = ar - 55
	goto y
aX:
	q = b + 8
	as = H + i
	r = V - as
	cw = b + 12
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if fH == 1 {
		goto bw
	}
	fN = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(fN-K) < uint32(r) {
		goto bx
	}
	cy = K
by:
	bd = cy + r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bd
	if uint32(bd) < uint32(K) {
		goto bz
	}
	if as != 0 {
		goto bA
	}
	aQ = 1
bB:
	cz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cz != 0 {
		goto bC
	}
	cA = 2
bD:
	cB = K<<1 + cA
	if uint32(r) <= 15 {
		goto bE
	}
	m.StepsLeft = c - 1
	Fn315(m, aQ, r, cB, bd-K)
	a = m.M
	c = m.StepsLeft
l:
	bg = 1
z:
	if bg == 0 {
		goto a
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	cD = fR
	goto aY
bz:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	fI = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(fI) < uint32(r+K) {
		goto bF
	}
	cx = K
bG:
	if r != 0 {
		goto bH
	}
bI:
	fM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = fM + r
	goto l
bF:
	m.StepsLeft = c - 1
	fJ = Fn1105(m, cw, r)
	a = m.M
	c = m.StepsLeft
	if fJ != 0 {
		fK = *(*int32)(unsafe.Add(a, uint32(q)+16))
		cx = fK
		goto bG
	}
	bg = 0
	goto z
bH:
	fL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryCopy(m, fL+cx, as, r)
	goto bI
bx:
	m.StepsLeft = c - 1
	fO = Fn1106(m, cw, r)
	a = m.M
	c = m.StepsLeft
	if fO != 0 {
		fP = *(*int32)(unsafe.Add(a, uint32(q)+16))
		cy = fP
		goto by
	}
	bg = 0
	goto z
bA:
	aQ = as
	goto bB
bC:
	cA = cz
	goto bD
bE:
	if as == V {
		goto l
	}
	be = cB
	bf = aQ
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(fQ)
	cC = bf + 1
	if uint32(cC) < uint32(r+aQ) {
		be = be + 2
		bf = cC
		goto bJ
	}
	goto l
aZ:
	bh = cF
	bi = 0
bK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cH = bh << 6
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b+bi+125))))
	cI = cH | fS&63
	aR = bi + 1
	if am&3 != aR {
		bh = cI
		bi = aR
		goto bK
	}
	cJ = cH
	cK = aR ^ -1 + w
	bj = cI
	cL = bh
	cM = b + 124 + aR
	goto a0
a1:
	cN = cK
	cO = bj
	X = cM + 4
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(X-1))))
	aS = 63
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(X-2))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(X-3))))
	bk = 6
	cP = fT&aS | (fU&aS|(cO<<12|fV&aS<<(uint(bk)%32)))<<(uint(bk)%32)
	cQ = cP << (uint(bk) % 32)
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cR = cQ | fW&aS
	cS = 4
	cT = cN - cS
	if cT != 0 {
		cN = cT
		cO = cR
		X = X + cS
		goto bL
	}
	at = cQ
	au = cR
	cU = cP
	goto a2
a3:
	h = 1
	goto b
a4:
	h = 1
	goto b
a5:
	if 1114111 < uint32(at) {
		h = 1
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fY == 1 {
		goto bM
	}
bN:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cV == f0 {
		goto bO
	}
	cW = cV
bP:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = 1
	f4 = int32(uint32(at)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f3+cW<<(uint(bl)%32)))) = uint16(f4)
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cX = f5 + bl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cX
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f6 == bl {
		goto bQ
	}
	bm = cX
bR:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f9 == bm {
		goto bS
	}
	cY = bm
bT:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gd = au&1023 | -9216
	*(*uint16)(unsafe.Add(a, uint32(gc+cY<<1))) = uint16(gd)
	goto u
bM:
	m.StepsLeft = c - 1
	fZ = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if fZ == 0 {
		goto a
	}
	goto bN
bO:
	m.StepsLeft = c - 1
	f1 = Fn1106(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if f1 == 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cW = f2
	goto bP
bQ:
	m.StepsLeft = c - 1
	f7 = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if f7 == 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = f8
	goto bR
bS:
	m.StepsLeft = c - 1
	ga = Fn1106(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if ga == 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cY = gb
	goto bT
a6:
	if uint32(at) <= 255 {
		goto bU
	}
	m.StepsLeft = c - 1
	gj = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if gj == 0 {
		goto a
	}
	goto a7
bU:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cZ == gf {
		goto bV
	}
	c0 = cZ
bW:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(c0+gi))) = uint8(au)
	goto u
bV:
	m.StepsLeft = c - 1
	gg = Fn1105(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if gg == 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c0 = gh
	goto bW
a8:
	m.StepsLeft = c - 1
	gl = Fn1106(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if gl == 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c2 = gm
	goto a9
aB:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	gr = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(gr) < uint32(t+L) {
		goto bX
	}
	c6 = L
bY:
	if t != 0 {
		goto bZ
	}
b0:
	gv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = gv + t
	goto i
bX:
	m.StepsLeft = c - 1
	gs = Fn1105(m, c5, t)
	a = m.M
	c = m.StepsLeft
	if gs != 0 {
		gt = *(*int32)(unsafe.Add(a, uint32(s)+16))
		c6 = gt
		goto bY
	}
	bt = 0
	goto r
bZ:
	gu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	base.MemoryCopy(m, gu+c6, av, t)
	goto b0
az:
	m.StepsLeft = c - 1
	gx = Fn1106(m, c5, t)
	a = m.M
	c = m.StepsLeft
	if gx != 0 {
		gy = *(*int32)(unsafe.Add(a, uint32(s)+16))
		c7 = gy
		goto aA
	}
	bt = 0
	goto r
aC:
	aU = av
	goto aD
aE:
	c9 = c8
	goto aF
aG:
	if av == c4 {
		goto i
	}
	br = da
	bs = aU
b1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(gz)
	db = bs + 1
	if uint32(db) < uint32(t+aU) {
		br = br + 2
		bs = db
		goto b1
	}
	goto i
b2:
	if base.B2i32(af == 0)|base.B2i32(uint32(n) <= uint32(af)) != 0 {
		E = ae
		goto f
	}
	bU = 1
	ee = i + n<<(uint(bU)%32)
	ef = i + af<<(uint(bU)%32)
	hN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hN == bU {
		goto b3
	}
	bX = ef
	bY = ae
b4:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ek = ee - bX
	bZ = int32(uint32(ek) >> 1)
	if uint32(hW) < uint32(bZ+bY) {
		goto b5
	}
	el = bY
b6:
	em = ek & -2
	if em != 0 {
		goto b7
	}
b8:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	en = h0 + bZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = en
	E = en
	goto f
m:
	ed = bT + 1
	if uint32(ed) < uint32(n) {
		x = ae
		N = ed
		O = af
		goto aa
	}
	goto b2
ab:
	bT = N
	ae = x
	af = O
	goto m
n:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(i+aa<<1))))
	df = ax - 48
	dg = df & 65535
	if uint32(dg) < 10 {
		goto b9
	}
	switch ax - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		z = b
		A = d
		B = e
		goto e
	}
b9:
	if uint32(de) <= 9 {
		bu = dd
		goto A
	}
	if uint32((aw-65)&65535) <= 25 {
		goto ca
	}
	bu = aw - 87
A:
	if uint32(dg) <= 9 {
		bv = df
		goto B
	}
	if uint32((ax-65)&65535) <= 25 {
		goto cb
	}
	bv = ax - 87
B:
	D = bu&255<<4 + bv&255
	if 128 <= uint32(D) {
		goto cc
	}
	if l3 != 0 {
		goto cd
	}
ce:
	if uint32(N) <= uint32(O) {
		ad = x
		goto C
	}
	d0 = 1
	d1 = i + O<<(uint(d0)%32)
	hr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hr == d0 {
		goto cf
	}
	bO = d1
	bP = x
cg:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d6 = Z - bO
	bQ = int32(uint32(d6) >> 1)
	if uint32(hA) < uint32(bQ+bP) {
		goto ch
	}
	d7 = bP
ci:
	d8 = d6 & -2
	if d8 != 0 {
		goto cj
	}
ck:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d9 = hE + bQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9
	ad = d9
C:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hF == 1 {
		goto cl
	}
	if ea == ad {
		goto cm
	}
	ec = ad
cn:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint16)(unsafe.Add(a, uint32(hL+ec<<1))) = uint16(D)
co:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = aa
	bS = hM + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = bR
	ae = bS
	af = bR + 1
	goto m
ca:
	bu = aw - 55
	goto A
cb:
	bv = ax - 55
	goto B
cc:
	dh = 1
	ay = 0
	di = 25495940
cq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dj = di + 4
	dk = dh - 3
	y = ay + 1
	if D<<(uint(y)%32)&128 != 0 {
		dh = dk
		ay = y
		di = dj
		goto cq
	}
	if base.B2i32(y == 1)|base.B2i32(4 < uint32(y)) != 0 {
		z = b
		A = d
		B = e
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	P = 1
	if uint32(n) <= uint32(N-dk) {
		h = P
		goto b
	}
	if 2 <= uint32(y) {
		goto cr
	}
	dt = aa
cs:
	if uint32(N) <= uint32(O) {
		ab = x
		goto D
	}
	du = 1
	dv = i + O<<(uint(du)%32)
	gD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gD == du {
		goto ct
	}
	bB = dv
	bC = x
cu:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dA = Z - bB
	bD = int32(uint32(dA) >> 1)
	if uint32(gM) < uint32(bD+bC) {
		goto cv
	}
	dB = bC
cw:
	dC = dA & -2
	if dC != 0 {
		goto cx
	}
cy:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dD = gQ + bD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dD
	ab = dD
D:
	dE = -1
	dF = D & int32(int64(dE<<(uint(7-y)%32))^int64(dE))
	gR = *(*int32)(unsafe.Add(a, uint32(dj)))
	dG = y - 1
	if dG&3 != 0 {
		goto cz
	}
	dJ = D
	bG = dF
	dK = ay
	dL = dG
	dM = b + 124
cA:
	if 3 <= uint32(y-2) {
		goto cB
	}
	dU = dJ
	aD = bG
	aE = dK
cC:
	if base.B2i32(dU&67108832 == 864)|base.B2i32(uint32(aD) < uint32(gR)) != 0 {
		h = P
		goto b
	}
	if 65536 <= uint32(aE) {
		goto cD
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if he == 1 {
		goto cE
	}
	bL = ab
cF:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if hl == bL {
		goto cG
	}
	dZ = bL
cH:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint16)(unsafe.Add(a, uint32(ho+dZ<<1))) = uint16(aD)
E:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = dt
	bS = hp + 1
	goto cp
cr:
	dl = aa
	az = dc + (i + 10)
	bw = 0
cI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(az-4))))
	if gC != 37 {
		h = P
		goto b
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az-2))))
	dm = aA - 48
	dn = dm & 65535
	if uint32(dn) < 10 {
		goto F
	}
	switch aA - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto F
	default:
		h = P
		goto b
	}
cJ:
	dt = dr
	goto cs
F:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	do = aB - 48
	dp = do & 65535
	if uint32(dp) < 10 {
		goto cK
	}
	switch aB - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		h = P
		goto b
	}
cK:
	if uint32(dn) <= 9 {
		bx = dm
		goto G
	}
	if uint32((aA-65)&65535) <= 25 {
		goto cL
	}
	bx = aA - 87
G:
	if uint32(dp) <= 9 {
		by = do
		goto H
	}
	if uint32((aB-65)&65535) <= 25 {
		goto cM
	}
	by = aB - 87
H:
	dq = bx&255<<4 + by&255
	if dq&192 != 128 {
		h = P
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(bw+(b+125)))) = uint8(dq)
	dr = dl + 3
	ds = bw + 1
	if ay != ds {
		dl = dr
		az = az + 6
		bw = ds
		goto cI
	}
	goto cJ
cL:
	bx = aA - 55
	goto G
cM:
	by = aB - 55
	goto H
ct:
	aC = dv
	bz = x
cN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if uint32(dw) <= 255 {
		goto cO
	}
	m.StepsLeft = c - 1
	gK = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if gK == 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bB = aC
	bC = gL
	goto cu
cO:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gE == bz {
		goto cP
	}
	dx = dw
	dy = bz
cQ:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(dy+gI))) = uint8(dx)
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bA = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bA
	dz = aC + 2
	if uint32(dz) < uint32(Z) {
		aC = dz
		bz = bA
		goto cN
	}
	ab = bA
	goto D
cP:
	m.StepsLeft = c - 1
	gF = Fn1105(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if gF == 0 {
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dx = gG
	dy = gH
	goto cQ
cv:
	m.StepsLeft = c - 1
	gN = Fn1106(m, g, bD)
	a = m.M
	c = m.StepsLeft
	if gN == 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dB = gO
	goto cw
cx:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, gP+dB<<1, bB, dC)
	goto cy
cz:
	bE = dF
	bF = 0
cR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = bE << 6
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b+bF+125))))
	dI = dH | gS&63
	aV = bF + 1
	if ay&3 != aV {
		bE = dI
		bF = aV
		goto cR
	}
	dJ = bE
	bG = dI
	dK = dH
	dL = aV ^ -1 + y
	dM = b + 124 + aV
	goto cA
cB:
	dN = bG
	ac = dM + 4
	dO = dL
cS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ac-1))))
	aW = 63
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(ac-2))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ac-3))))
	bH = 6
	dP = gT&aW | (gU&aW|(dN<<12|gV&aW<<(uint(bH)%32)))<<(uint(bH)%32)
	dQ = dP << (uint(bH) % 32)
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dR = dQ | gW&aW
	dS = 4
	dT = dO - dS
	if dT != 0 {
		dN = dR
		ac = ac + dS
		dO = dT
		goto cS
	}
	dU = dP
	aD = dR
	aE = dQ
	goto cC
cD:
	if 1114111 < uint32(aE) {
		h = P
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gX == 1 {
		goto cT
	}
	bI = ab
cU:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g0 == bI {
		goto cV
	}
	dV = bI
cW:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bJ = 1
	g4 = int32(uint32(aE)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(g3+dV<<(uint(bJ)%32)))) = uint16(g4)
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dW = g5 + bJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dW
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g6 == bJ {
		goto cX
	}
	bK = dW
cY:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g9 == bK {
		goto cZ
	}
	dX = bK
c0:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hd = aD&1023 | -9216
	*(*uint16)(unsafe.Add(a, uint32(hc+dX<<1))) = uint16(hd)
	goto E
cT:
	m.StepsLeft = c - 1
	gY = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if gY == 0 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bI = gZ
	goto cU
cV:
	m.StepsLeft = c - 1
	g1 = Fn1106(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if g1 == 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dV = g2
	goto cW
cX:
	m.StepsLeft = c - 1
	g7 = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if g7 == 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bK = g8
	goto cY
cZ:
	m.StepsLeft = c - 1
	ha = Fn1106(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if ha == 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dX = hb
	goto c0
cE:
	if uint32(aE) <= 255 {
		goto c1
	}
	m.StepsLeft = c - 1
	hj = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if hj == 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = hk
	goto cF
c1:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if hf == ab {
		goto c2
	}
	dY = ab
c3:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(dY+hi))) = uint8(aD)
	goto E
c2:
	m.StepsLeft = c - 1
	hg = Fn1105(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if hg == 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dY = hh
	goto c3
cG:
	m.StepsLeft = c - 1
	hm = Fn1106(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if hm == 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dZ = hn
	goto cH
cd:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(D+l3))))
	if hq != 0 {
		bT = aa
		ae = x
		af = O
		goto m
	}
	goto ce
cf:
	aF = d1
	bM = x
c4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if uint32(d2) <= 255 {
		goto c5
	}
	m.StepsLeft = c - 1
	hy = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if hy == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bO = aF
	bP = hz
	goto cg
c5:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if hs == bM {
		goto c6
	}
	d3 = d2
	d4 = bM
c7:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(hw+d4))) = uint8(d3)
	hx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bN = hx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bN
	d5 = aF + 2
	if uint32(d5) < uint32(Z) {
		aF = d5
		bM = bN
		goto c4
	}
	ad = bN
	goto C
c6:
	m.StepsLeft = c - 1
	ht = Fn1105(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if ht == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	d3 = hv
	d4 = hu
	goto c7
ch:
	m.StepsLeft = c - 1
	hB = Fn1106(m, g, bQ)
	a = m.M
	c = m.StepsLeft
	if hB == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d7 = hC
	goto ci
cj:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, hD+d7<<1, bO, d8)
	goto ck
cl:
	if ea == ad {
		goto c8
	}
	eb = ad
c9:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(eb+hI))) = uint8(D)
	goto co
c8:
	m.StepsLeft = c - 1
	hG = Fn1105(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if hG == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eb = hH
	goto c9
cm:
	m.StepsLeft = c - 1
	hJ = Fn1106(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if hJ == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ec = hK
	goto cn
b3:
	aG = ef
	bV = ae
da:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if uint32(eg) <= 255 {
		goto db
	}
	m.StepsLeft = c - 1
	hU = Fn5134(m, b+8)
	a = m.M
	c = m.StepsLeft
	if hU == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = aG
	bY = hV
	goto b4
db:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if hO == bV {
		goto dc
	}
	eh = eg
	ei = bV
dd:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(hS+ei))) = uint8(eh)
	hT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bW = hT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW
	ej = aG + 2
	if uint32(ej) < uint32(ee) {
		aG = ej
		bV = bW
		goto da
	}
	E = bW
	goto f
dc:
	m.StepsLeft = c - 1
	hP = Fn1105(m, g, 1)
	a = m.M
	c = m.StepsLeft
	if hP == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	eh = hR
	ei = hQ
	goto dd
b5:
	m.StepsLeft = c - 1
	hX = Fn1106(m, g, bZ)
	a = m.M
	c = m.StepsLeft
	if hX == 0 {
		j = b
		k = d
		l = e
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	el = hY
	goto b6
b7:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, hZ+el<<1, bX, em)
	goto b8
aq:
	h1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	es = h1
	goto au
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(aH)+160))
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(aH)+160)) = h2 + ep
	eq = 0
	m.StepsLeft = c - 1
	Fn11038(m, aH, 129, eq, ep)
	a = m.M
	c = m.StepsLeft
	h3 = *(*int32)(unsafe.Add(a, uint32(aH)+160))
	*(*int32)(unsafe.Add(a, uint32(aH)+160)) = h3 - 1
	Q = eq
	u = b
	R = d
	aI = e
	goto h
as:
	m.StepsLeft = c - 1
	h5 = Fn5137(m, b+8, er, 0)
	a = m.M
	c = m.StepsLeft
	b0 = h5
	goto at
I:
	m.StepsLeft = c - 1
	Fn1062(m, ew)
	a = m.M
	c = m.StepsLeft
	aJ = Q
	aK = u
	S = R
	goto g
ad:
	ev = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ev == aI {
		aJ = Q
		aK = u
		S = R
		goto g
	}
	ew = ev
	goto I
ac:
	eu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if eu != aI {
		ew = eu
		goto I
	}
	aJ = Q
	aK = u
	S = R
	goto g
ae:
	ia = 8
	ib = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)+8))))
	ic = ib - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b4)+8)), uint32(ic))
	goto af
}
