//go:build !arm64 && !amd64

package p100

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p99"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn342(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	a := m.M
	var gs, c, K, cC, cD, cE, cF, cG, cH, cI, cJ, gt, cK, aq, ar, as int32
	var L, at, au, cL, cM, cN, av, aw, gu, N, cO, cP, ax, cQ, cR, cS int32
	var ay, az, aA, gv, gw, h, aB, cT, aC, cU, cV, o, gx, d, aD, cW int32
	var aE, aF, s, O, aG, cX, cY, cZ, c0, c1, c2, aH, aI, t, aJ, c3 int32
	var aK, aL, aM, aN, aO, c4, aP, c5, aQ, aR, aS, aT, c6, aU, c7, c8 int32
	var c9, da, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, db int32
	var dc, dd, de, df, dg, dh, di, gL, gM, dj, p, gN, e, aV, dk, aW int32
	var aX, u, P, aY, dl, dm, dn, do, dp, dq, aZ, a0, v, a1, dr, a2 int32
	var a3, a4, a5, a6, ds, a7, dt, a8, a9, ba, bb, du, bc, dv, dw, dx int32
	var dy, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, dz, dA int32
	var dB, dC, dD, dE, dF, dG, g1, g2, bd, i, dH, be, dI, dJ, q, g3 int32
	var f, bf, dK, bg, bh, w, Q, bi, dL, dM, dN, dO, dP, dQ, bj, bk int32
	var x, bl, dR, bm, bn, bo, bp, bq, dS, br, dT, bs, bt, bu, bv, dU int32
	var bw, dV, dW, dX, dY, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, dZ, d0, d1, d2, d3, d4, d5, d6, hh, hi, d7, r, hj, g int32
	var bx, d8, by, bz, y, R, bA, d9, ea, eb, ec, ed, ee, bB, bC, z int32
	var bD, ef, bE, bF, bG, bH, bI, eg, bJ, eh, bK, bL, bM, bN, ei, bO int32
	var ej, ek, el, em, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, en, eo, ep, eq, er, es, et, eu, hx, hy, S, ev, bP, bQ, bR int32
	var bS, T, ew, ex, ey, ez, eA, U, eB, eC, eD, hz int32
	var eE, bT, eF, eG, eH, eI, A, bU, hA, hB, eJ, hC, V, hD, hE, hF int64
	var hG, eK, eL, bV, bW, eM, eN, eO, j, eP, bX, eQ, W, bY, eR, eS int64
	var eT, eU, X, eV, bZ, eW, eX, eY, eZ, Y, B, e0, e1, e2, Z, b0 int64
	var e3, aa, b1, C, b2, e4, b3, e5, e6, e7, b4, e8, e9, fa, b5, b6 int64
	var fb, fc, fd, k, fe, b7, ff, ab, b8, fg, fh, fi, fj, ac, fk, b9 int64
	var fl, fm, fn, fo, ad, D, fp, fq, fr, ae, ca, fs, af, cb, E, cc int64
	var ft, cd, fu, fv, fw, ce, fx, fy, fz, cf, hH, hI, hJ, hK, hL, hM int64
	var fA, fB, cg, ch, fC, fD, fE, l, fF, ci, fG, ag, cj, fH, fI, fJ int64
	var fK, ah, fL, ck, fM, fN, fO, fP, ai, F, fQ, fR, fS, aj, cl, fT int64
	var ak, cm, G, cn, fU, co, fV, fW, fX, cp, fY, fZ, f0, cq, cr, f1 int64
	var f2, f3, n, f4, cs, f5, al, ct, f6, f7, f8, f9, am, ga, cu, gb int64
	var gc, gd, ge, an, H, gf, gg, gh, ao, cv, gi, ap, cw, I, cx, gj int64
	var cy, gk, gl, gm, cz, gn, J, gp, cA, hN, hO, cB, gq, gr int64
	gs = m.G0
	c = gs - 32
	m.G0 = c
	K = c + 20
	eE = l1 - 1
	bT = 146097
	eF = base.I64_div_s(eE, bT)
	eG = eE - eF*bT
	eH = eG >> 63
	eI = eH&bT + eG
	cC = base.I32_wrap_i64(eI)
	cD = 36524
	cE = base.I32_div_u_s(cC, cD)
	cF = cC - cE*cD
	cG = 65535
	cH = 1461
	cI = base.I32_div_u_s(cF&cG, cH)
	cJ = (cF - cI*cH) & cG
	gt = base.I32_div_u_s(cJ, int32(365))
	A = (eH+eF)*400 + base.I64_extend_i32_u(cE*100) + base.I64_extend_i32_u(cI<<2) + base.I64_extend_i32_u(gt) + base.I64_extend_i32_u(base.B2i32(uint32(cJ) < 1460)&base.B2i32(uint64(eI) < 146096))
	if A < -2147483648 {
		goto f
	}
	aq = 1
	if 2147483647 < A {
		ay = aq
		az = aq
		aA = aq
		goto c
	}
	bU = A + 2147483999
	hA = base.I64_div_u_s(bU, int64(100))
	hB = base.I64_div_u_s(bU, int64(400))
	ar = base.I32_wrap_i64(l1 + A*-365 + hA - (hB + int64(uint64(bU)>>2)) - 49357)
	as = ar & 65535
	L = base.I32_wrap_i64(A)
	at = L & 3
	au = L & 15
	cL = base.I32_rem_s(L, int32(25))
	if cL != 0 {
		goto g
	}
	cM = au
h:
	if cM != 0 {
		goto i
	}
	cN = 60
j:
	if uint32(cN) <= uint32(as) {
		goto k
	}
	gu = base.I32_div_u_s((ar*12+361)&65533, int32(367))
	N = gu
d:
	if N&255 != 1 {
		goto l
	}
	cO = 0
m:
	cR = N
	cS = cO
n:
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
	ay = 9
	az = ar - cS
	aA = 0
c:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(K+ay))) = uint8(az)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if gv != 0 {
		goto o
	}
	eJ = 1105954078720
p:
	hC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if gw != 0 {
		goto q
	}
	V = hC
r:
	h = base.I32_wrap_i64(V)
	aB = h - 1912
	if base.B2i32(h <= aB)|base.B2i32(190 < uint32(aB)) == 0 {
		goto s
	}
	if h <= 1912 {
		goto t
	}
	dj = c + 8
	e9 = 28800000
	p = 0
	gN = m.G0
	e = gN - 16
	fa = 8040000
	b5 = base.I64_extend_i32_s(h)
	b6 = b5 + 2147483999
	fb = base.I64_div_u_s(b6, int64(100))
	fc = int64(uint64(b6) >> 2)
	fd = base.I64_div_u_s(b6, int64(400))
	k = 86400000
	fe = (b5*365-fb+fc+fd)*k - e9 - 45057197749440001
	b7 = 31556952000
	ff = base.I64_div_s(fe, b7)
	ab = 63
	b8 = e9 + ((fe-ff*b7)>>(uint(ab)%64)+ff)*b7 + 63081531840000
	fg = b8 >> (uint(ab) % 64)
	fh = base.I64_div_s(b8, k)
	fi = fg + fh
	fj = fi*k - fa - 63082800000001
	ac = 2551442876
	fk = base.I64_div_s(fj, ac)
	b9 = fa + ((fj-fk*ac)>>(uint(ab)%64)+fk)*ac + 63082886400000
	fl = b9 >> (uint(ab) % 64)
	fm = base.I64_div_s(b9, k)
	fn = (fl&k+(b9-fm*k))&4294967295 + ac
	fo = base.I64_div_u_s(fn, k)
	ad = fi
	D = fo + (fm + fl)
	aV = -2
	dk = base.I32_wrap_i64(fn - fo*k)
	aW = p
	aX = base.I32_wrap_i64(b8 - fh*k + fg&k)
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(ad < D)|aW == 0 {
		goto v
	}
	fp = base.I64_extend_i32_u(aX) + 2629746000
	fq = 86400000
	fr = base.I64_div_u_s(fp, fq)
	ae = ad + fr
	u = aV + 1
	P = aW
	aY = base.I32_wrap_i64(fp - fr*fq)
w:
	dl = dk - 1743524420
	dm = 86400000
	dn = base.I32_div_u_s(dl, dm)
	do = dl - dn*dm
	ca = D + base.I64_extend_i32_u(dn)
	dp = 0
	if base.B2i32(P|base.B2i32(ae < ca) == dp)|base.B2i32(u < dp) != 0 {
		ad = ae
		D = ca
		aV = u
		dk = do
		aW = P
		aX = aY
		goto u
	}
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(e)+5)) = fs
	*(*int64)(unsafe.Add(a, uint32(e))) = fs
	dq = 0
	if uint32(u) <= 11 {
		goto x
	}
	dz = dq
	dA = p
	dB = p
	dC = p
	dD = p
	dE = p
	dF = p
y:
	*(*int32)(unsafe.Add(a, uint32(dj))) = h
	dG = dA | (base.I32_wrap_i64(b5*32403+fb-(fc+fd)+D)<<17+2118123520)&8257536 | dF | dE | dB | dz | dD
	g1 = int32(uint32(dG) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(g1)
	g2 = dG&65280 | dC&255
	*(*uint16)(unsafe.Add(a, uint32(dj)+4)) = uint16(g2)
b:
	fy = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fz = base.I64_extend32_s(fy)
	cf = fz + 2147483999
	hH = base.I64_div_u_s(cf, int64(100))
	hI = base.I64_div_u_s(cf, int64(400))
	if int64(uint64(fy)>>49)&127+fz*365-hH+int64(uint64(cf)>>2)+hI-520765216 <= l1 {
		goto a
	}
	bd = h - 1913
	i = h - 1
	if base.B2i32(i <= bd)|base.B2i32(190 < uint32(bd)) == 0 {
		goto z
	}
	if i <= 1912 {
		goto A
	}
	d7 = c + 8
	fZ = 28800000
	r = 0
	hj = m.G0
	g = hj - 16
	f0 = 8040000
	cq = base.I64_extend_i32_s(i)
	cr = cq + 2147483999
	f1 = base.I64_div_u_s(cr, int64(100))
	f2 = int64(uint64(cr) >> 2)
	f3 = base.I64_div_u_s(cr, int64(400))
	n = 86400000
	f4 = (cq*365-f1+f2+f3)*n - fZ - 45057197749440001
	cs = 31556952000
	f5 = base.I64_div_s(f4, cs)
	al = 63
	ct = fZ + ((f4-f5*cs)>>(uint(al)%64)+f5)*cs + 63081531840000
	f6 = ct >> (uint(al) % 64)
	f7 = base.I64_div_s(ct, n)
	f8 = f6 + f7
	f9 = f8*n - f0 - 63082800000001
	am = 2551442876
	ga = base.I64_div_s(f9, am)
	cu = f0 + ((f9-ga*am)>>(uint(al)%64)+ga)*am + 63082886400000
	gb = cu >> (uint(al) % 64)
	gc = base.I64_div_s(cu, n)
	gd = (gb&n+(cu-gc*n))&4294967295 + am
	ge = base.I64_div_u_s(gd, n)
	an = f8
	H = ge + (gc + gb)
	bx = -2
	d8 = base.I32_wrap_i64(gd - ge*n)
	by = r
	bz = base.I32_wrap_i64(ct - f7*n + f6&n)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(an < H)|by == 0 {
		goto C
	}
	gf = base.I64_extend_i32_u(bz) + 2629746000
	gg = 86400000
	gh = base.I64_div_u_s(gf, gg)
	ao = an + gh
	y = bx + 1
	R = by
	bA = base.I32_wrap_i64(gf - gh*gg)
D:
	d9 = d8 - 1743524420
	ea = 86400000
	eb = base.I32_div_u_s(d9, ea)
	ec = d9 - eb*ea
	cv = H + base.I64_extend_i32_u(eb)
	ed = 0
	if base.B2i32(R|base.B2i32(ao < cv) == ed)|base.B2i32(y < ed) != 0 {
		an = ao
		H = cv
		bx = y
		d8 = ec
		by = R
		bz = bA
		goto B
	}
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(g)+5)) = gi
	*(*int64)(unsafe.Add(a, uint32(g))) = gi
	ee = 0
	if uint32(y) <= 11 {
		goto E
	}
	en = ee
	eo = r
	ep = r
	eq = r
	er = r
	es = r
	et = r
F:
	*(*int32)(unsafe.Add(a, uint32(d7))) = i
	eu = eo | (base.I32_wrap_i64(cq*32403+f1-(f2+f3)+H)<<17+2118123520)&8257536 | et | es | ep | en | er
	hx = int32(uint32(eu) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(hx)
	hy = eu&65280 | eq&255
	*(*uint16)(unsafe.Add(a, uint32(d7)+4)) = uint16(hy)
a:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	S = base.I32_wrap_i64(int64(uint64(J) >> 32))
	ev = -1
	gp = base.I64_extend32_s(J)
	cA = gp + 2147483999
	hN = base.I64_div_u_s(cA, int64(100))
	hO = base.I64_div_u_s(cA, int64(400))
	cB = gp*365 + int64(uint64(J)>>49)&127 - hN + int64(uint64(cA)>>2) + hO - 520765216
	if base.I32_wrap_i64(int64(uint64(J)>>45))&15 != 0 {
		goto G
	}
	bP = 12
H:
	gq = cB + base.I64_extend_i32_u(base.I32_popcnt(S&int32(int64(ev<<(uint(bP)%32))^int64(int32(-1))))+bP*29)
	if l1 < gq {
		goto I
	}
	gr = gq
J:
	if cB <= l1 {
		goto K
	}
	bQ = 0
L:
	bR = bQ & 65535
	bS = base.I32_div_u_s(bR, int32(30))
	T = bS + 1
	ew = base.I32_popcnt(S&int32(int64(ev<<(uint(T&15)%32))^int64(int32(-1)))) + T&255*29
	if uint32(bR) < uint32(ew) {
		goto M
	}
	ey = ew
	ez = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = -1
	U = ez + 1
	eB = base.I32_popcnt(S&int32(int64(eA<<(uint(U&15)%32))^int64(eA))) + U&255*29
	if uint32(eB) <= uint32(bR) {
		ey = eB
		ez = U
		goto N
	}
	eC = ey
	eD = U
O:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(eD)
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	hz = bQ - eC + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(hz)
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	cK = 1
	ay = cK
	az = 0
	aA = cK
	goto c
e:
	if cP != 0 {
		goto P
	}
	cQ = 60
Q:
	cR = ax
	cS = int32(uint32(ax&255*979+2094233)>>5) + cQ
	goto n
g:
	cM = at
	goto h
i:
	cN = 59
	goto j
k:
	if cL == 0 {
		goto R
	}
	aw = base.I32_div_u_s((as+base.B2i32(at != 0))*12+373, int32(367))
	if 2 < uint32(aw&255) {
		cP = at
		ax = aw
		goto e
	}
	N = aw
	goto d
R:
	av = base.I32_div_u_s((as+base.B2i32(au != 0))*12+373, int32(367))
	if uint32(av&255) < 3 {
		N = av
		goto d
	}
	cP = au
	ax = av
	goto e
l:
	cO = 31
	goto m
P:
	cQ = 59
	goto Q
o:
	eJ = 34138547552255
	goto p
q:
	V = eJ
	goto r
s:
	cT = aB * 3
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[0]))))
	hE = int64(*(*uint16)(unsafe.Add(a, uint32(cT)+uint32(_consts[1]))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V&4294967295 | (hD<<48 | hE<<32)
	goto b
t:
	aC = h - 1900
	if base.B2i32(h <= aC)|base.B2i32(11 < uint32(aC)) == 0 {
		goto S
	}
	cV = c + 8
	eK = 27940000
	o = 0
	gx = m.G0
	d = gx - 16
	eL = 7180000
	bV = base.I64_extend_i32_s(h)
	bW = bV + 2147483999
	eM = base.I64_div_u_s(bW, int64(100))
	eN = int64(uint64(bW) >> 2)
	eO = base.I64_div_u_s(bW, int64(400))
	j = 86400000
	eP = (bV*365-eM+eN+eO)*j - eK - 45057197749440001
	bX = 31556952000
	eQ = base.I64_div_s(eP, bX)
	W = 63
	bY = eK + ((eP-eQ*bX)>>(uint(W)%64)+eQ)*bX + 63081531840000
	eR = bY >> (uint(W) % 64)
	eS = base.I64_div_s(bY, j)
	eT = eR + eS
	eU = eT*j - eL - 63082800000001
	X = 2551442876
	eV = base.I64_div_s(eU, X)
	bZ = eL + ((eU-eV*X)>>(uint(W)%64)+eV)*X + 63082886400000
	eW = bZ >> (uint(W) % 64)
	eX = base.I64_div_s(bZ, j)
	eY = (eW&j+(bZ-eX*j))&4294967295 + X
	eZ = base.I64_div_u_s(eY, j)
	Y = eT
	B = eZ + (eX + eW)
	aD = -2
	cW = base.I32_wrap_i64(eY - eZ*j)
	aE = o
	aF = base.I32_wrap_i64(bY - eS*j + eR&j)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(Y < B)|aE == 0 {
		goto U
	}
	e0 = base.I64_extend_i32_u(aF) + 2629746000
	e1 = 86400000
	e2 = base.I64_div_u_s(e0, e1)
	Z = Y + e2
	s = aD + 1
	O = aE
	aG = base.I32_wrap_i64(e0 - e2*e1)
V:
	cX = cW - 1743524420
	cY = 86400000
	cZ = base.I32_div_u_s(cX, cY)
	c0 = cX - cZ*cY
	b0 = B + base.I64_extend_i32_u(cZ)
	c1 = 0
	if base.B2i32(O|base.B2i32(Z < b0) == c1)|base.B2i32(s < c1) != 0 {
		Y = Z
		B = b0
		aD = s
		cW = c0
		aE = O
		aF = aG
		goto T
	}
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+5)) = e3
	*(*int64)(unsafe.Add(a, uint32(d))) = e3
	c2 = 0
	if uint32(s) <= 11 {
		goto W
	}
	db = c2
	dc = o
	dd = o
	de = o
	df = o
	dg = o
	dh = o
X:
	*(*int32)(unsafe.Add(a, uint32(cV))) = h
	di = dc | (base.I32_wrap_i64(bV*32403+eM-(eN+eO)+B)<<17+2118123520)&8257536 | dh | dg | dd | db | df
	gL = int32(uint32(di) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(gL)
	gM = di&65280 | de&255
	*(*uint16)(unsafe.Add(a, uint32(cV)+4)) = uint16(gM)
	goto b
S:
	cU = aC * 3
	hF = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[2]))))
	hG = int64(*(*uint16)(unsafe.Add(a, uint32(cU)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V&4294967295 | (hF<<48 | hG<<32)
	goto b
U:
	Z = Y
	s = aD
	O = 1
	aG = aF
	goto V
W:
	b1 = Z
	b2 = b0
	b3 = B
	aI = c2
	aJ = s
	aK = c0
	aM = O
	aO = aG
	aP = o
	aa = b1
	C = b2
	e4 = b3
	aH = aI
	t = aJ
	c3 = aK
	aL = aM
	aN = aO
	c4 = aP
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = t + aH&1
	if uint32(c5) <= 12 {
		goto Z
	}
aa:
	if base.B2i32(aa < C)|aL != 0 {
		goto ab
	}
	aQ = 1
	b4 = aa
	aR = aQ
	aS = t
	aT = aQ
	c6 = aN
	aU = t + aQ
ac:
	c7 = c3 - 1743524420
	c8 = 86400000
	c9 = base.I32_div_u_s(c7, c8)
	e8 = C + base.I64_extend_i32_u(c9)
	if base.B2i32(aT|base.B2i32(b4 < e8) == 0)|base.B2i32(aS < 12) != 0 {
		b1 = b4
		b2 = e8
		b3 = C
		aI = aR
		aJ = aS
		aK = c7 - c9*c8
		aM = aT
		aO = c6
		aP = aU
		aa = b1
		C = b2
		e4 = b3
		aH = aI
		t = aJ
		c3 = aK
		aL = aM
		aN = aO
		c4 = aP
		goto Y
	}
	if aR&1 != 0 {
		goto ad
	}
	da = 0
ae:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	db = gK << 11
	dc = da
	dd = gH << 10
	de = gy | gz<<1 | gA<<2 | gB<<3 | gC<<4 | gD<<5 | gE<<6 | gF<<7
	df = gG << 12
	dg = gI << 9
	dh = gJ << 8
	goto X
Z:
	*(*uint8)(unsafe.Add(a, uint32(d+c5))) = uint8(base.B2i32(C-e4 == 30))
	goto aa
ab:
	e5 = base.I64_extend_i32_u(aN) + 2629746000
	e6 = 86400000
	e7 = base.I64_div_u_s(e5, e6)
	b4 = aa + e7
	aR = aH
	aS = t + 1
	aT = aL
	c6 = base.I32_wrap_i64(e5 - e7*e6)
	aU = c4
	goto ac
ad:
	da = aU & 255 << 13
	goto ae
v:
	ae = ad
	u = aV
	P = 1
	aY = aX
	goto w
x:
	cb = ae
	cc = ca
	cd = D
	a0 = dq
	a1 = u
	a2 = do
	a4 = P
	a6 = aY
	a7 = p
	af = cb
	E = cc
	ft = cd
	aZ = a0
	v = a1
	dr = a2
	a3 = a4
	a5 = a6
	ds = a7
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = v + aZ&1
	if uint32(dt) <= 12 {
		goto ag
	}
ah:
	if base.B2i32(af < E)|a3 != 0 {
		goto ai
	}
	a8 = 1
	ce = af
	a9 = a8
	ba = v
	bb = a8
	du = a5
	bc = v + a8
aj:
	dv = dr - 1743524420
	dw = 86400000
	dx = base.I32_div_u_s(dv, dw)
	fx = E + base.I64_extend_i32_u(dx)
	if base.B2i32(bb|base.B2i32(ce < fx) == 0)|base.B2i32(ba < 12) != 0 {
		cb = ce
		cc = fx
		cd = E
		a0 = a9
		a1 = ba
		a2 = dv - dx*dw
		a4 = bb
		a6 = du
		a7 = bc
		af = cb
		E = cc
		ft = cd
		aZ = a0
		v = a1
		dr = a2
		a3 = a4
		a5 = a6
		ds = a7
		goto af
	}
	if a9&1 != 0 {
		goto ak
	}
	dy = 0
al:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	dz = g0 << 11
	dA = dy
	dB = gX << 10
	dC = gO | gP<<1 | gQ<<2 | gR<<3 | gS<<4 | gT<<5 | gU<<6 | gV<<7
	dD = gW << 12
	dE = gY << 9
	dF = gZ << 8
	goto y
ag:
	*(*uint8)(unsafe.Add(a, uint32(e+dt))) = uint8(base.B2i32(E-ft == 30))
	goto ah
ai:
	fu = base.I64_extend_i32_u(a5) + 2629746000
	fv = 86400000
	fw = base.I64_div_u_s(fu, fv)
	ce = af + fw
	a9 = aZ
	ba = v + 1
	bb = a3
	du = base.I32_wrap_i64(fu - fw*fv)
	bc = ds
	goto aj
ak:
	dy = bc & 255 << 13
	goto al
z:
	dH = bd * 3
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[0]))))
	hK = int64(*(*uint16)(unsafe.Add(a, uint32(dH)+uint32(_consts[1]))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i) | (hJ<<48 | hK<<32)
	goto a
A:
	be = i - 1900
	if base.B2i32(i <= be)|base.B2i32(11 < uint32(be)) == 0 {
		goto am
	}
	dJ = c + 8
	fA = 27940000
	q = 0
	g3 = m.G0
	f = g3 - 16
	fB = 7180000
	cg = base.I64_extend_i32_s(i)
	ch = cg + 2147483999
	fC = base.I64_div_u_s(ch, int64(100))
	fD = int64(uint64(ch) >> 2)
	fE = base.I64_div_u_s(ch, int64(400))
	l = 86400000
	fF = (cg*365-fC+fD+fE)*l - fA - 45057197749440001
	ci = 31556952000
	fG = base.I64_div_s(fF, ci)
	ag = 63
	cj = fA + ((fF-fG*ci)>>(uint(ag)%64)+fG)*ci + 63081531840000
	fH = cj >> (uint(ag) % 64)
	fI = base.I64_div_s(cj, l)
	fJ = fH + fI
	fK = fJ*l - fB - 63082800000001
	ah = 2551442876
	fL = base.I64_div_s(fK, ah)
	ck = fB + ((fK-fL*ah)>>(uint(ag)%64)+fL)*ah + 63082886400000
	fM = ck >> (uint(ag) % 64)
	fN = base.I64_div_s(ck, l)
	fO = (fM&l+(ck-fN*l))&4294967295 + ah
	fP = base.I64_div_u_s(fO, l)
	ai = fJ
	F = fP + (fN + fM)
	bf = -2
	dK = base.I32_wrap_i64(fO - fP*l)
	bg = q
	bh = base.I32_wrap_i64(cj - fI*l + fH&l)
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(ai < F)|bg == 0 {
		goto ao
	}
	fQ = base.I64_extend_i32_u(bh) + 2629746000
	fR = 86400000
	fS = base.I64_div_u_s(fQ, fR)
	aj = ai + fS
	w = bf + 1
	Q = bg
	bi = base.I32_wrap_i64(fQ - fS*fR)
ap:
	dL = dK - 1743524420
	dM = 86400000
	dN = base.I32_div_u_s(dL, dM)
	dO = dL - dN*dM
	cl = F + base.I64_extend_i32_u(dN)
	dP = 0
	if base.B2i32(Q|base.B2i32(aj < cl) == dP)|base.B2i32(w < dP) != 0 {
		ai = aj
		F = cl
		bf = w
		dK = dO
		bg = Q
		bh = bi
		goto an
	}
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(f)+5)) = fT
	*(*int64)(unsafe.Add(a, uint32(f))) = fT
	dQ = 0
	if uint32(w) <= 11 {
		goto aq
	}
	dZ = dQ
	d0 = q
	d1 = q
	d2 = q
	d3 = q
	d4 = q
	d5 = q
ar:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i
	d6 = d0 | (base.I32_wrap_i64(cg*32403+fC-(fD+fE)+F)<<17+2118123520)&8257536 | d5 | d4 | d1 | dZ | d3
	hh = int32(uint32(d6) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(hh)
	hi = d6&65280 | d2&255
	*(*uint16)(unsafe.Add(a, uint32(dJ)+4)) = uint16(hi)
	goto a
am:
	dI = be * 3
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[2]))))
	hM = int64(*(*uint16)(unsafe.Add(a, uint32(dI)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i) | (hL<<48 | hM<<32)
	goto a
ao:
	aj = ai
	w = bf
	Q = 1
	bi = bh
	goto ap
aq:
	cm = aj
	cn = cl
	co = F
	bk = dQ
	bl = w
	bm = dO
	bo = Q
	bq = bi
	br = q
	ak = cm
	G = cn
	fU = co
	bj = bk
	x = bl
	dR = bm
	bn = bo
	bp = bq
	dS = br
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = x + bj&1
	if uint32(dT) <= 12 {
		goto at
	}
au:
	if base.B2i32(ak < G)|bn != 0 {
		goto av
	}
	bs = 1
	cp = ak
	bt = bs
	bu = x
	bv = bs
	dU = bp
	bw = x + bs
aw:
	dV = dR - 1743524420
	dW = 86400000
	dX = base.I32_div_u_s(dV, dW)
	fY = G + base.I64_extend_i32_u(dX)
	if base.B2i32(bv|base.B2i32(cp < fY) == 0)|base.B2i32(bu < 12) != 0 {
		cm = cp
		cn = fY
		co = G
		bk = bt
		bl = bu
		bm = dV - dX*dW
		bo = bv
		bq = dU
		br = bw
		ak = cm
		G = cn
		fU = co
		bj = bk
		x = bl
		dR = bm
		bn = bo
		bp = bq
		dS = br
		goto as
	}
	if bt&1 != 0 {
		goto ax
	}
	dY = 0
ay:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	dZ = hg << 11
	d0 = dY
	d1 = hd << 10
	d2 = g4 | g5<<1 | g6<<2 | g7<<3 | g8<<4 | g9<<5 | ha<<6 | hb<<7
	d3 = hc << 12
	d4 = he << 9
	d5 = hf << 8
	goto ar
at:
	*(*uint8)(unsafe.Add(a, uint32(f+dT))) = uint8(base.B2i32(G-fU == 30))
	goto au
av:
	fV = base.I64_extend_i32_u(bp) + 2629746000
	fW = 86400000
	fX = base.I64_div_u_s(fV, fW)
	cp = ak + fX
	bt = bj
	bu = x + 1
	bv = bn
	dU = base.I32_wrap_i64(fV - fX*fW)
	bw = dS
	goto aw
ax:
	dY = bw & 255 << 13
	goto ay
C:
	ao = an
	y = bx
	R = 1
	bA = bz
	goto D
E:
	cw = ao
	cx = cv
	cy = H
	bC = ee
	bD = y
	bE = ec
	bG = R
	bI = bA
	bJ = r
	ap = cw
	I = cx
	gj = cy
	bB = bC
	z = bD
	ef = bE
	bF = bG
	bH = bI
	eg = bJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = z + bB&1
	if uint32(eh) <= 12 {
		goto aA
	}
aB:
	if base.B2i32(ap < I)|bF != 0 {
		goto aC
	}
	bK = 1
	cz = ap
	bL = bK
	bM = z
	bN = bK
	ei = bH
	bO = z + bK
aD:
	ej = ef - 1743524420
	ek = 86400000
	el = base.I32_div_u_s(ej, ek)
	gn = I + base.I64_extend_i32_u(el)
	if base.B2i32(bN|base.B2i32(cz < gn) == 0)|base.B2i32(bM < 12) != 0 {
		cw = cz
		cx = gn
		cy = I
		bC = bL
		bD = bM
		bE = ej - el*ek
		bG = bN
		bI = ei
		bJ = bO
		ap = cw
		I = cx
		gj = cy
		bB = bC
		z = bD
		ef = bE
		bF = bG
		bH = bI
		eg = bJ
		goto az
	}
	if bL&1 != 0 {
		goto aE
	}
	em = 0
aF:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	en = hw << 11
	eo = em
	ep = ht << 10
	eq = hk | hl<<1 | hm<<2 | hn<<3 | ho<<4 | hp<<5 | hq<<6 | hr<<7
	er = hs << 12
	es = hu << 9
	et = hv << 8
	goto F
aA:
	*(*uint8)(unsafe.Add(a, uint32(g+eh))) = uint8(base.B2i32(I-gj == 30))
	goto aB
aC:
	gk = base.I64_extend_i32_u(bH) + 2629746000
	gl = 86400000
	gm = base.I64_div_u_s(gk, gl)
	cz = ap + gm
	bL = bB
	bM = z + 1
	bN = bF
	ei = base.I32_wrap_i64(gk - gm*gl)
	bO = eg
	goto aD
aE:
	em = bO & 255 << 13
	goto aF
G:
	bP = 13
	goto H
I:
	gr = l1
	goto J
K:
	bQ = base.I32_wrap_i64(gr - cB)
	goto L
M:
	ex = -1
	eC = base.I32_popcnt(S&int32(int64(ex<<(uint(bS&15)%32))^int64(ex))) + bS*29
	eD = T
	goto O
}
func Fn343(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	a := m.M
	var gs, c, K, cC, cD, cE, cF, cG, cH, cI, cJ, gt, cK, aq, ar, as int32
	var L, at, au, cL, cM, cN, av, aw, gu, N, cO, cP, ax, cQ, cR, cS int32
	var ay, az, aA, gv, gw, h, aB, cT, aC, cU, cV, o, gx, d, aD, cW int32
	var aE, aF, s, O, aG, cX, cY, cZ, c0, c1, c2, aH, aI, t, aJ, c3 int32
	var aK, aL, aM, aN, aO, c4, aP, c5, aQ, aR, aS, aT, c6, aU, c7, c8 int32
	var c9, da, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, db int32
	var dc, dd, de, df, dg, dh, di, gL, gM, dj, p, gN, e, aV, dk, aW int32
	var aX, u, P, aY, dl, dm, dn, do, dp, dq, aZ, a0, v, a1, dr, a2 int32
	var a3, a4, a5, a6, ds, a7, dt, a8, a9, ba, bb, du, bc, dv, dw, dx int32
	var dy, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, dz, dA int32
	var dB, dC, dD, dE, dF, dG, g1, g2, bd, i, dH, be, dI, dJ, q, g3 int32
	var f, bf, dK, bg, bh, w, Q, bi, dL, dM, dN, dO, dP, dQ, bj, bk int32
	var x, bl, dR, bm, bn, bo, bp, bq, dS, br, dT, bs, bt, bu, bv, dU int32
	var bw, dV, dW, dX, dY, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, dZ, d0, d1, d2, d3, d4, d5, d6, hh, hi, d7, r, hj, g int32
	var bx, d8, by, bz, y, R, bA, d9, ea, eb, ec, ed, ee, bB, bC, z int32
	var bD, ef, bE, bF, bG, bH, bI, eg, bJ, eh, bK, bL, bM, bN, ei, bO int32
	var ej, ek, el, em, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, en, eo, ep, eq, er, es, et, eu, hx, hy, S, ev, bP, bQ, bR int32
	var bS, T, ew, ex, ey, ez, eA, U, eB, eC, eD, hz int32
	var eE, bT, eF, eG, eH, eI, A, bU, hA, hB, eJ, hC, V, hD, hE, hF int64
	var hG, eK, eL, bV, bW, eM, eN, eO, j, eP, bX, eQ, W, bY, eR, eS int64
	var eT, eU, X, eV, bZ, eW, eX, eY, eZ, Y, B, e0, e1, e2, Z, b0 int64
	var e3, aa, b1, C, b2, e4, b3, e5, e6, e7, b4, e8, e9, fa, b5, b6 int64
	var fb, fc, fd, k, fe, b7, ff, ab, b8, fg, fh, fi, fj, ac, fk, b9 int64
	var fl, fm, fn, fo, ad, D, fp, fq, fr, ae, ca, fs, af, cb, E, cc int64
	var ft, cd, fu, fv, fw, ce, fx, fy, fz, cf, hH, hI, hJ, hK, hL, hM int64
	var fA, fB, cg, ch, fC, fD, fE, l, fF, ci, fG, ag, cj, fH, fI, fJ int64
	var fK, ah, fL, ck, fM, fN, fO, fP, ai, F, fQ, fR, fS, aj, cl, fT int64
	var ak, cm, G, cn, fU, co, fV, fW, fX, cp, fY, fZ, f0, cq, cr, f1 int64
	var f2, f3, n, f4, cs, f5, al, ct, f6, f7, f8, f9, am, ga, cu, gb int64
	var gc, gd, ge, an, H, gf, gg, gh, ao, cv, gi, ap, cw, I, cx, gj int64
	var cy, gk, gl, gm, cz, gn, J, gp, cA, hN, hO, cB, gq, gr int64
	gs = m.G0
	c = gs - 32
	m.G0 = c
	K = c + 20
	eE = l1 - 1
	bT = 146097
	eF = base.I64_div_s(eE, bT)
	eG = eE - eF*bT
	eH = eG >> 63
	eI = eH&bT + eG
	cC = base.I32_wrap_i64(eI)
	cD = 36524
	cE = base.I32_div_u_s(cC, cD)
	cF = cC - cE*cD
	cG = 65535
	cH = 1461
	cI = base.I32_div_u_s(cF&cG, cH)
	cJ = (cF - cI*cH) & cG
	gt = base.I32_div_u_s(cJ, int32(365))
	A = (eH+eF)*400 + base.I64_extend_i32_u(cE*100) + base.I64_extend_i32_u(cI<<2) + base.I64_extend_i32_u(gt) + base.I64_extend_i32_u(base.B2i32(uint32(cJ) < 1460)&base.B2i32(uint64(eI) < 146096))
	if A < -2147483648 {
		goto f
	}
	aq = 1
	if 2147483647 < A {
		ay = aq
		az = aq
		aA = aq
		goto c
	}
	bU = A + 2147483999
	hA = base.I64_div_u_s(bU, int64(100))
	hB = base.I64_div_u_s(bU, int64(400))
	ar = base.I32_wrap_i64(l1 + A*-365 + hA - (hB + int64(uint64(bU)>>2)) - 49357)
	as = ar & 65535
	L = base.I32_wrap_i64(A)
	at = L & 3
	au = L & 15
	cL = base.I32_rem_s(L, int32(25))
	if cL != 0 {
		goto g
	}
	cM = au
h:
	if cM != 0 {
		goto i
	}
	cN = 60
j:
	if uint32(cN) <= uint32(as) {
		goto k
	}
	gu = base.I32_div_u_s((ar*12+361)&65533, int32(367))
	N = gu
d:
	if N&255 != 1 {
		goto l
	}
	cO = 0
m:
	cR = N
	cS = cO
n:
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
	ay = 9
	az = ar - cS
	aA = 0
c:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(K+ay))) = uint8(az)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if gv != 0 {
		goto o
	}
	eJ = 1105954078720
p:
	hC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if gw != 0 {
		goto q
	}
	V = hC
r:
	h = base.I32_wrap_i64(V)
	aB = h - 1912
	if base.B2i32(h <= aB)|base.B2i32(190 < uint32(aB)) == 0 {
		goto s
	}
	if h <= 1912 {
		goto t
	}
	dj = c + 8
	e9 = 32400000
	p = 0
	gN = m.G0
	e = gN - 16
	fa = 11640000
	b5 = base.I64_extend_i32_s(h)
	b6 = b5 + 2147483999
	fb = base.I64_div_u_s(b6, int64(100))
	fc = int64(uint64(b6) >> 2)
	fd = base.I64_div_u_s(b6, int64(400))
	k = 86400000
	fe = (b5*365-fb+fc+fd)*k - e9 - 45057197749440001
	b7 = 31556952000
	ff = base.I64_div_s(fe, b7)
	ab = 63
	b8 = e9 + ((fe-ff*b7)>>(uint(ab)%64)+ff)*b7 + 63081531840000
	fg = b8 >> (uint(ab) % 64)
	fh = base.I64_div_s(b8, k)
	fi = fg + fh
	fj = fi*k - fa - 63082800000001
	ac = 2551442876
	fk = base.I64_div_s(fj, ac)
	b9 = fa + ((fj-fk*ac)>>(uint(ab)%64)+fk)*ac + 63082886400000
	fl = b9 >> (uint(ab) % 64)
	fm = base.I64_div_s(b9, k)
	fn = (fl&k+(b9-fm*k))&4294967295 + ac
	fo = base.I64_div_u_s(fn, k)
	ad = fi
	D = fo + (fm + fl)
	aV = -2
	dk = base.I32_wrap_i64(fn - fo*k)
	aW = p
	aX = base.I32_wrap_i64(b8 - fh*k + fg&k)
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(ad < D)|aW == 0 {
		goto v
	}
	fp = base.I64_extend_i32_u(aX) + 2629746000
	fq = 86400000
	fr = base.I64_div_u_s(fp, fq)
	ae = ad + fr
	u = aV + 1
	P = aW
	aY = base.I32_wrap_i64(fp - fr*fq)
w:
	dl = dk - 1743524420
	dm = 86400000
	dn = base.I32_div_u_s(dl, dm)
	do = dl - dn*dm
	ca = D + base.I64_extend_i32_u(dn)
	dp = 0
	if base.B2i32(P|base.B2i32(ae < ca) == dp)|base.B2i32(u < dp) != 0 {
		ad = ae
		D = ca
		aV = u
		dk = do
		aW = P
		aX = aY
		goto u
	}
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(e)+5)) = fs
	*(*int64)(unsafe.Add(a, uint32(e))) = fs
	dq = 0
	if uint32(u) <= 11 {
		goto x
	}
	dz = dq
	dA = p
	dB = p
	dC = p
	dD = p
	dE = p
	dF = p
y:
	*(*int32)(unsafe.Add(a, uint32(dj))) = h
	dG = dA | (base.I32_wrap_i64(b5*32403+fb-(fc+fd)+D)<<17+2118123520)&8257536 | dF | dE | dB | dz | dD
	g1 = int32(uint32(dG) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(g1)
	g2 = dG&65280 | dC&255
	*(*uint16)(unsafe.Add(a, uint32(dj)+4)) = uint16(g2)
b:
	fy = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fz = base.I64_extend32_s(fy)
	cf = fz + 2147483999
	hH = base.I64_div_u_s(cf, int64(100))
	hI = base.I64_div_u_s(cf, int64(400))
	if int64(uint64(fy)>>49)&127+fz*365-hH+int64(uint64(cf)>>2)+hI-520765216 <= l1 {
		goto a
	}
	bd = h - 1913
	i = h - 1
	if base.B2i32(i <= bd)|base.B2i32(190 < uint32(bd)) == 0 {
		goto z
	}
	if i <= 1912 {
		goto A
	}
	d7 = c + 8
	fZ = 32400000
	r = 0
	hj = m.G0
	g = hj - 16
	f0 = 11640000
	cq = base.I64_extend_i32_s(i)
	cr = cq + 2147483999
	f1 = base.I64_div_u_s(cr, int64(100))
	f2 = int64(uint64(cr) >> 2)
	f3 = base.I64_div_u_s(cr, int64(400))
	n = 86400000
	f4 = (cq*365-f1+f2+f3)*n - fZ - 45057197749440001
	cs = 31556952000
	f5 = base.I64_div_s(f4, cs)
	al = 63
	ct = fZ + ((f4-f5*cs)>>(uint(al)%64)+f5)*cs + 63081531840000
	f6 = ct >> (uint(al) % 64)
	f7 = base.I64_div_s(ct, n)
	f8 = f6 + f7
	f9 = f8*n - f0 - 63082800000001
	am = 2551442876
	ga = base.I64_div_s(f9, am)
	cu = f0 + ((f9-ga*am)>>(uint(al)%64)+ga)*am + 63082886400000
	gb = cu >> (uint(al) % 64)
	gc = base.I64_div_s(cu, n)
	gd = (gb&n+(cu-gc*n))&4294967295 + am
	ge = base.I64_div_u_s(gd, n)
	an = f8
	H = ge + (gc + gb)
	bx = -2
	d8 = base.I32_wrap_i64(gd - ge*n)
	by = r
	bz = base.I32_wrap_i64(ct - f7*n + f6&n)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(an < H)|by == 0 {
		goto C
	}
	gf = base.I64_extend_i32_u(bz) + 2629746000
	gg = 86400000
	gh = base.I64_div_u_s(gf, gg)
	ao = an + gh
	y = bx + 1
	R = by
	bA = base.I32_wrap_i64(gf - gh*gg)
D:
	d9 = d8 - 1743524420
	ea = 86400000
	eb = base.I32_div_u_s(d9, ea)
	ec = d9 - eb*ea
	cv = H + base.I64_extend_i32_u(eb)
	ed = 0
	if base.B2i32(R|base.B2i32(ao < cv) == ed)|base.B2i32(y < ed) != 0 {
		an = ao
		H = cv
		bx = y
		d8 = ec
		by = R
		bz = bA
		goto B
	}
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(g)+5)) = gi
	*(*int64)(unsafe.Add(a, uint32(g))) = gi
	ee = 0
	if uint32(y) <= 11 {
		goto E
	}
	en = ee
	eo = r
	ep = r
	eq = r
	er = r
	es = r
	et = r
F:
	*(*int32)(unsafe.Add(a, uint32(d7))) = i
	eu = eo | (base.I32_wrap_i64(cq*32403+f1-(f2+f3)+H)<<17+2118123520)&8257536 | et | es | ep | en | er
	hx = int32(uint32(eu) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(hx)
	hy = eu&65280 | eq&255
	*(*uint16)(unsafe.Add(a, uint32(d7)+4)) = uint16(hy)
a:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	S = base.I32_wrap_i64(int64(uint64(J) >> 32))
	ev = -1
	gp = base.I64_extend32_s(J)
	cA = gp + 2147483999
	hN = base.I64_div_u_s(cA, int64(100))
	hO = base.I64_div_u_s(cA, int64(400))
	cB = gp*365 + int64(uint64(J)>>49)&127 - hN + int64(uint64(cA)>>2) + hO - 520765216
	if base.I32_wrap_i64(int64(uint64(J)>>45))&15 != 0 {
		goto G
	}
	bP = 12
H:
	gq = cB + base.I64_extend_i32_u(base.I32_popcnt(S&int32(int64(ev<<(uint(bP)%32))^int64(int32(-1))))+bP*29)
	if l1 < gq {
		goto I
	}
	gr = gq
J:
	if cB <= l1 {
		goto K
	}
	bQ = 0
L:
	bR = bQ & 65535
	bS = base.I32_div_u_s(bR, int32(30))
	T = bS + 1
	ew = base.I32_popcnt(S&int32(int64(ev<<(uint(T&15)%32))^int64(int32(-1)))) + T&255*29
	if uint32(bR) < uint32(ew) {
		goto M
	}
	ey = ew
	ez = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = -1
	U = ez + 1
	eB = base.I32_popcnt(S&int32(int64(eA<<(uint(U&15)%32))^int64(eA))) + U&255*29
	if uint32(eB) <= uint32(bR) {
		ey = eB
		ez = U
		goto N
	}
	eC = ey
	eD = U
O:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(eD)
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	hz = bQ - eC + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(hz)
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	cK = 1
	ay = cK
	az = 0
	aA = cK
	goto c
e:
	if cP != 0 {
		goto P
	}
	cQ = 60
Q:
	cR = ax
	cS = int32(uint32(ax&255*979+2094233)>>5) + cQ
	goto n
g:
	cM = at
	goto h
i:
	cN = 59
	goto j
k:
	if cL == 0 {
		goto R
	}
	aw = base.I32_div_u_s((as+base.B2i32(at != 0))*12+373, int32(367))
	if 2 < uint32(aw&255) {
		cP = at
		ax = aw
		goto e
	}
	N = aw
	goto d
R:
	av = base.I32_div_u_s((as+base.B2i32(au != 0))*12+373, int32(367))
	if uint32(av&255) < 3 {
		N = av
		goto d
	}
	cP = au
	ax = av
	goto e
l:
	cO = 31
	goto m
P:
	cQ = 59
	goto Q
o:
	eJ = 34138547552255
	goto p
q:
	V = eJ
	goto r
s:
	cT = aB * 3
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[4]))))
	hE = int64(*(*uint16)(unsafe.Add(a, uint32(cT)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V&4294967295 | (hD<<48 | hE<<32)
	goto b
t:
	aC = h - 1900
	if base.B2i32(h <= aC)|base.B2i32(11 < uint32(aC)) == 0 {
		goto S
	}
	cV = c + 8
	eK = 27940000
	o = 0
	gx = m.G0
	d = gx - 16
	eL = 7180000
	bV = base.I64_extend_i32_s(h)
	bW = bV + 2147483999
	eM = base.I64_div_u_s(bW, int64(100))
	eN = int64(uint64(bW) >> 2)
	eO = base.I64_div_u_s(bW, int64(400))
	j = 86400000
	eP = (bV*365-eM+eN+eO)*j - eK - 45057197749440001
	bX = 31556952000
	eQ = base.I64_div_s(eP, bX)
	W = 63
	bY = eK + ((eP-eQ*bX)>>(uint(W)%64)+eQ)*bX + 63081531840000
	eR = bY >> (uint(W) % 64)
	eS = base.I64_div_s(bY, j)
	eT = eR + eS
	eU = eT*j - eL - 63082800000001
	X = 2551442876
	eV = base.I64_div_s(eU, X)
	bZ = eL + ((eU-eV*X)>>(uint(W)%64)+eV)*X + 63082886400000
	eW = bZ >> (uint(W) % 64)
	eX = base.I64_div_s(bZ, j)
	eY = (eW&j+(bZ-eX*j))&4294967295 + X
	eZ = base.I64_div_u_s(eY, j)
	Y = eT
	B = eZ + (eX + eW)
	aD = -2
	cW = base.I32_wrap_i64(eY - eZ*j)
	aE = o
	aF = base.I32_wrap_i64(bY - eS*j + eR&j)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(Y < B)|aE == 0 {
		goto U
	}
	e0 = base.I64_extend_i32_u(aF) + 2629746000
	e1 = 86400000
	e2 = base.I64_div_u_s(e0, e1)
	Z = Y + e2
	s = aD + 1
	O = aE
	aG = base.I32_wrap_i64(e0 - e2*e1)
V:
	cX = cW - 1743524420
	cY = 86400000
	cZ = base.I32_div_u_s(cX, cY)
	c0 = cX - cZ*cY
	b0 = B + base.I64_extend_i32_u(cZ)
	c1 = 0
	if base.B2i32(O|base.B2i32(Z < b0) == c1)|base.B2i32(s < c1) != 0 {
		Y = Z
		B = b0
		aD = s
		cW = c0
		aE = O
		aF = aG
		goto T
	}
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+5)) = e3
	*(*int64)(unsafe.Add(a, uint32(d))) = e3
	c2 = 0
	if uint32(s) <= 11 {
		goto W
	}
	db = c2
	dc = o
	dd = o
	de = o
	df = o
	dg = o
	dh = o
X:
	*(*int32)(unsafe.Add(a, uint32(cV))) = h
	di = dc | (base.I32_wrap_i64(bV*32403+eM-(eN+eO)+B)<<17+2118123520)&8257536 | dh | dg | dd | db | df
	gL = int32(uint32(di) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(gL)
	gM = di&65280 | de&255
	*(*uint16)(unsafe.Add(a, uint32(cV)+4)) = uint16(gM)
	goto b
S:
	cU = aC * 3
	hF = int64(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[2]))))
	hG = int64(*(*uint16)(unsafe.Add(a, uint32(cU)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V&4294967295 | (hF<<48 | hG<<32)
	goto b
U:
	Z = Y
	s = aD
	O = 1
	aG = aF
	goto V
W:
	b1 = Z
	b2 = b0
	b3 = B
	aI = c2
	aJ = s
	aK = c0
	aM = O
	aO = aG
	aP = o
	aa = b1
	C = b2
	e4 = b3
	aH = aI
	t = aJ
	c3 = aK
	aL = aM
	aN = aO
	c4 = aP
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = t + aH&1
	if uint32(c5) <= 12 {
		goto Z
	}
aa:
	if base.B2i32(aa < C)|aL != 0 {
		goto ab
	}
	aQ = 1
	b4 = aa
	aR = aQ
	aS = t
	aT = aQ
	c6 = aN
	aU = t + aQ
ac:
	c7 = c3 - 1743524420
	c8 = 86400000
	c9 = base.I32_div_u_s(c7, c8)
	e8 = C + base.I64_extend_i32_u(c9)
	if base.B2i32(aT|base.B2i32(b4 < e8) == 0)|base.B2i32(aS < 12) != 0 {
		b1 = b4
		b2 = e8
		b3 = C
		aI = aR
		aJ = aS
		aK = c7 - c9*c8
		aM = aT
		aO = c6
		aP = aU
		aa = b1
		C = b2
		e4 = b3
		aH = aI
		t = aJ
		c3 = aK
		aL = aM
		aN = aO
		c4 = aP
		goto Y
	}
	if aR&1 != 0 {
		goto ad
	}
	da = 0
ae:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	db = gK << 11
	dc = da
	dd = gH << 10
	de = gy | gz<<1 | gA<<2 | gB<<3 | gC<<4 | gD<<5 | gE<<6 | gF<<7
	df = gG << 12
	dg = gI << 9
	dh = gJ << 8
	goto X
Z:
	*(*uint8)(unsafe.Add(a, uint32(d+c5))) = uint8(base.B2i32(C-e4 == 30))
	goto aa
ab:
	e5 = base.I64_extend_i32_u(aN) + 2629746000
	e6 = 86400000
	e7 = base.I64_div_u_s(e5, e6)
	b4 = aa + e7
	aR = aH
	aS = t + 1
	aT = aL
	c6 = base.I32_wrap_i64(e5 - e7*e6)
	aU = c4
	goto ac
ad:
	da = aU & 255 << 13
	goto ae
v:
	ae = ad
	u = aV
	P = 1
	aY = aX
	goto w
x:
	cb = ae
	cc = ca
	cd = D
	a0 = dq
	a1 = u
	a2 = do
	a4 = P
	a6 = aY
	a7 = p
	af = cb
	E = cc
	ft = cd
	aZ = a0
	v = a1
	dr = a2
	a3 = a4
	a5 = a6
	ds = a7
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = v + aZ&1
	if uint32(dt) <= 12 {
		goto ag
	}
ah:
	if base.B2i32(af < E)|a3 != 0 {
		goto ai
	}
	a8 = 1
	ce = af
	a9 = a8
	ba = v
	bb = a8
	du = a5
	bc = v + a8
aj:
	dv = dr - 1743524420
	dw = 86400000
	dx = base.I32_div_u_s(dv, dw)
	fx = E + base.I64_extend_i32_u(dx)
	if base.B2i32(bb|base.B2i32(ce < fx) == 0)|base.B2i32(ba < 12) != 0 {
		cb = ce
		cc = fx
		cd = E
		a0 = a9
		a1 = ba
		a2 = dv - dx*dw
		a4 = bb
		a6 = du
		a7 = bc
		af = cb
		E = cc
		ft = cd
		aZ = a0
		v = a1
		dr = a2
		a3 = a4
		a5 = a6
		ds = a7
		goto af
	}
	if a9&1 != 0 {
		goto ak
	}
	dy = 0
al:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	dz = g0 << 11
	dA = dy
	dB = gX << 10
	dC = gO | gP<<1 | gQ<<2 | gR<<3 | gS<<4 | gT<<5 | gU<<6 | gV<<7
	dD = gW << 12
	dE = gY << 9
	dF = gZ << 8
	goto y
ag:
	*(*uint8)(unsafe.Add(a, uint32(e+dt))) = uint8(base.B2i32(E-ft == 30))
	goto ah
ai:
	fu = base.I64_extend_i32_u(a5) + 2629746000
	fv = 86400000
	fw = base.I64_div_u_s(fu, fv)
	ce = af + fw
	a9 = aZ
	ba = v + 1
	bb = a3
	du = base.I32_wrap_i64(fu - fw*fv)
	bc = ds
	goto aj
ak:
	dy = bc & 255 << 13
	goto al
z:
	dH = bd * 3
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[4]))))
	hK = int64(*(*uint16)(unsafe.Add(a, uint32(dH)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i) | (hJ<<48 | hK<<32)
	goto a
A:
	be = i - 1900
	if base.B2i32(i <= be)|base.B2i32(11 < uint32(be)) == 0 {
		goto am
	}
	dJ = c + 8
	fA = 27940000
	q = 0
	g3 = m.G0
	f = g3 - 16
	fB = 7180000
	cg = base.I64_extend_i32_s(i)
	ch = cg + 2147483999
	fC = base.I64_div_u_s(ch, int64(100))
	fD = int64(uint64(ch) >> 2)
	fE = base.I64_div_u_s(ch, int64(400))
	l = 86400000
	fF = (cg*365-fC+fD+fE)*l - fA - 45057197749440001
	ci = 31556952000
	fG = base.I64_div_s(fF, ci)
	ag = 63
	cj = fA + ((fF-fG*ci)>>(uint(ag)%64)+fG)*ci + 63081531840000
	fH = cj >> (uint(ag) % 64)
	fI = base.I64_div_s(cj, l)
	fJ = fH + fI
	fK = fJ*l - fB - 63082800000001
	ah = 2551442876
	fL = base.I64_div_s(fK, ah)
	ck = fB + ((fK-fL*ah)>>(uint(ag)%64)+fL)*ah + 63082886400000
	fM = ck >> (uint(ag) % 64)
	fN = base.I64_div_s(ck, l)
	fO = (fM&l+(ck-fN*l))&4294967295 + ah
	fP = base.I64_div_u_s(fO, l)
	ai = fJ
	F = fP + (fN + fM)
	bf = -2
	dK = base.I32_wrap_i64(fO - fP*l)
	bg = q
	bh = base.I32_wrap_i64(cj - fI*l + fH&l)
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(ai < F)|bg == 0 {
		goto ao
	}
	fQ = base.I64_extend_i32_u(bh) + 2629746000
	fR = 86400000
	fS = base.I64_div_u_s(fQ, fR)
	aj = ai + fS
	w = bf + 1
	Q = bg
	bi = base.I32_wrap_i64(fQ - fS*fR)
ap:
	dL = dK - 1743524420
	dM = 86400000
	dN = base.I32_div_u_s(dL, dM)
	dO = dL - dN*dM
	cl = F + base.I64_extend_i32_u(dN)
	dP = 0
	if base.B2i32(Q|base.B2i32(aj < cl) == dP)|base.B2i32(w < dP) != 0 {
		ai = aj
		F = cl
		bf = w
		dK = dO
		bg = Q
		bh = bi
		goto an
	}
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(f)+5)) = fT
	*(*int64)(unsafe.Add(a, uint32(f))) = fT
	dQ = 0
	if uint32(w) <= 11 {
		goto aq
	}
	dZ = dQ
	d0 = q
	d1 = q
	d2 = q
	d3 = q
	d4 = q
	d5 = q
ar:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i
	d6 = d0 | (base.I32_wrap_i64(cg*32403+fC-(fD+fE)+F)<<17+2118123520)&8257536 | d5 | d4 | d1 | dZ | d3
	hh = int32(uint32(d6) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(hh)
	hi = d6&65280 | d2&255
	*(*uint16)(unsafe.Add(a, uint32(dJ)+4)) = uint16(hi)
	goto a
am:
	dI = be * 3
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[2]))))
	hM = int64(*(*uint16)(unsafe.Add(a, uint32(dI)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i) | (hL<<48 | hM<<32)
	goto a
ao:
	aj = ai
	w = bf
	Q = 1
	bi = bh
	goto ap
aq:
	cm = aj
	cn = cl
	co = F
	bk = dQ
	bl = w
	bm = dO
	bo = Q
	bq = bi
	br = q
	ak = cm
	G = cn
	fU = co
	bj = bk
	x = bl
	dR = bm
	bn = bo
	bp = bq
	dS = br
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = x + bj&1
	if uint32(dT) <= 12 {
		goto at
	}
au:
	if base.B2i32(ak < G)|bn != 0 {
		goto av
	}
	bs = 1
	cp = ak
	bt = bs
	bu = x
	bv = bs
	dU = bp
	bw = x + bs
aw:
	dV = dR - 1743524420
	dW = 86400000
	dX = base.I32_div_u_s(dV, dW)
	fY = G + base.I64_extend_i32_u(dX)
	if base.B2i32(bv|base.B2i32(cp < fY) == 0)|base.B2i32(bu < 12) != 0 {
		cm = cp
		cn = fY
		co = G
		bk = bt
		bl = bu
		bm = dV - dX*dW
		bo = bv
		bq = dU
		br = bw
		ak = cm
		G = cn
		fU = co
		bj = bk
		x = bl
		dR = bm
		bn = bo
		bp = bq
		dS = br
		goto as
	}
	if bt&1 != 0 {
		goto ax
	}
	dY = 0
ay:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	dZ = hg << 11
	d0 = dY
	d1 = hd << 10
	d2 = g4 | g5<<1 | g6<<2 | g7<<3 | g8<<4 | g9<<5 | ha<<6 | hb<<7
	d3 = hc << 12
	d4 = he << 9
	d5 = hf << 8
	goto ar
at:
	*(*uint8)(unsafe.Add(a, uint32(f+dT))) = uint8(base.B2i32(G-fU == 30))
	goto au
av:
	fV = base.I64_extend_i32_u(bp) + 2629746000
	fW = 86400000
	fX = base.I64_div_u_s(fV, fW)
	cp = ak + fX
	bt = bj
	bu = x + 1
	bv = bn
	dU = base.I32_wrap_i64(fV - fX*fW)
	bw = dS
	goto aw
ax:
	dY = bw & 255 << 13
	goto ay
C:
	ao = an
	y = bx
	R = 1
	bA = bz
	goto D
E:
	cw = ao
	cx = cv
	cy = H
	bC = ee
	bD = y
	bE = ec
	bG = R
	bI = bA
	bJ = r
	ap = cw
	I = cx
	gj = cy
	bB = bC
	z = bD
	ef = bE
	bF = bG
	bH = bI
	eg = bJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = z + bB&1
	if uint32(eh) <= 12 {
		goto aA
	}
aB:
	if base.B2i32(ap < I)|bF != 0 {
		goto aC
	}
	bK = 1
	cz = ap
	bL = bK
	bM = z
	bN = bK
	ei = bH
	bO = z + bK
aD:
	ej = ef - 1743524420
	ek = 86400000
	el = base.I32_div_u_s(ej, ek)
	gn = I + base.I64_extend_i32_u(el)
	if base.B2i32(bN|base.B2i32(cz < gn) == 0)|base.B2i32(bM < 12) != 0 {
		cw = cz
		cx = gn
		cy = I
		bC = bL
		bD = bM
		bE = ej - el*ek
		bG = bN
		bI = ei
		bJ = bO
		ap = cw
		I = cx
		gj = cy
		bB = bC
		z = bD
		ef = bE
		bF = bG
		bH = bI
		eg = bJ
		goto az
	}
	if bL&1 != 0 {
		goto aE
	}
	em = 0
aF:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	en = hw << 11
	eo = em
	ep = ht << 10
	eq = hk | hl<<1 | hm<<2 | hn<<3 | ho<<4 | hp<<5 | hq<<6 | hr<<7
	er = hs << 12
	es = hu << 9
	et = hv << 8
	goto F
aA:
	*(*uint8)(unsafe.Add(a, uint32(g+eh))) = uint8(base.B2i32(I-gj == 30))
	goto aB
aC:
	gk = base.I64_extend_i32_u(bH) + 2629746000
	gl = 86400000
	gm = base.I64_div_u_s(gk, gl)
	cz = ap + gm
	bL = bB
	bM = z + 1
	bN = bF
	ei = base.I32_wrap_i64(gk - gm*gl)
	bO = eg
	goto aD
aE:
	em = bO & 255 << 13
	goto aF
G:
	bP = 13
	goto H
I:
	gr = l1
	goto J
K:
	bQ = base.I32_wrap_i64(gr - cB)
	goto L
M:
	ex = -1
	eC = base.I32_popcnt(S&int32(int64(ex<<(uint(bS&15)%32))^int64(ex))) + bS*29
	eD = T
	goto O
}
func Fn1003(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, bv, c, N, O, w, aC, bw, bx, aD, P, by, bz, aE, k, aF int32
	var e, x, Q, d, aG, aH, aI, bA, h, R, aJ, S, T, y, aK, aL int32
	var bB, U, bC, bD, V, bE, W, aM, aN, X, p, aO, z, aP, aQ, f int32
	var aR, A, bF, aS, q, Y, aT, Z, aa, B, aU, bG, aV, ab, aW, aX int32
	var l, bH, aY, bI, i, ac, aZ, ad, ae, C, a0, a1, bJ, af, bK, bL int32
	var ag, bM, ah, a2, a3, ai, r, a4, D, a5, a6, g, a7, E, bN, a8 int32
	var s, aj, a9, ak, al, F, ba, bO, bb, bc, bd, bP, be, G, am, bf int32
	var an, t, H, ao, bg, ap, aq, I, ar, bh, bi, bj, n, o, u, J int32
	var K, bk, bl, bm, bn, as, bo, j, bp, at, au, bQ, bq, br, bR, bS int32
	var av, aw, ax, v, L, bs, bt, ay, az, aA, bu int32
	_, _, _ = bE, bM, bP
	aB = 0
	bv = m.G0
	c = bv - 208
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1
	N = l1 << 4
	if N == aB {
		goto b
	}
	O = 16
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = O
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = O
	w = c + O
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = w + 4
	bw = *(*int32)(unsafe.Add(b, uint32(aC)))
	bx = *(*int32)(unsafe.Add(b, uint32(w)))
	aD = bw + (bx + 16)
	*(*int32)(unsafe.Add(b, uint32(w+8))) = aD
	if uint32(aD) < uint32(N) {
		w = aC
		goto g
	}
	P = N - 16
	if P <= 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(b, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aE = 1
	k = aE
	aF = by
	e = aE
	x = aB
	Q = P
	d = l0
	aG = bz
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = 3
	if k&aH == aH {
		goto j
	}
	aX = c + 16
	l = e - 1
	bH = *(*int32)(unsafe.Add(b, uint32(aX+l<<2)))
	if uint32(Q) <= uint32(bH) {
		goto k
	}
	aY = 16
	bI = m.G0
	i = bI - 496
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i))) = d
	if e <= 1 {
		goto c
	}
	ac = e
	aZ = d
	ad = i | 4
	ae = 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = aZ - 16
	a0 = 2
	a1 = ac - a0
	bJ = *(*int32)(unsafe.Add(b, uint32(c+aY+a1<<(uint(a0)%32))))
	af = C - bJ
	m.StepsLeft = a - 1
	bK = Fn1004(m, d, af, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= bK {
		goto m
	}
n:
	m.StepsLeft = a - 1
	ag = Fn1004(m, af, C, 4775)
	b = m.M
	a = m.StepsLeft
	bM = base.B2i32(0 <= ag)
	if 0 <= ag {
		goto o
	}
	ah = C
p:
	*(*int32)(unsafe.Add(b, uint32(ad))) = ah
	a2 = 1
	a3 = ae + a2
	if 0 <= ag {
		goto q
	}
	ai = a1
r:
	if 1 < ai {
		ac = ai
		aZ = ah
		ad = ad + 4
		ae = a3
		goto l
	}
	r = a3
s:
	if uint32(r) < 2 {
		goto c
	}
	a4 = i + r<<2
	*(*int32)(unsafe.Add(b, uint32(a4))) = i + 240
	D = aY
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(i)))
	a6 = 256
	if uint32(a6) <= uint32(D) {
		goto u
	}
	g = D
v:
	a7 = 0
	E = base.B2i32(g == a7)
	if E == a7 {
		goto w
	}
x:
	a8 = r & -2
	s = i
	aj = a5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = s + 4
	ak = *(*int32)(unsafe.Add(b, uint32(a9)))
	if E == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(b, uint32(s))) = g + aj
	al = s + 8
	F = *(*int32)(unsafe.Add(b, uint32(al)))
	if E == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(b, uint32(a9))) = g + ak
	ba = a8 - 2
	if ba != 0 {
		a8 = ba
		s = al
		aj = F
		goto y
	}
	if r&1 != 0 {
		goto D
	}
E:
	bb = D - g
	if bb != 0 {
		D = bb
		goto t
	}
c:
	m.G0 = i + 496
F:
	if e == 1 {
		goto G
	}
	bP = base.B2i32(31 < uint32(l))
	if 31 < uint32(l) {
		goto H
	}
	be = aF
I:
	if 31 < uint32(l) {
		goto J
	}
	G = l
K:
	if 31 < uint32(l) {
		goto L
	}
	am = k
M:
	bf = int32(int64(be<<(uint(G)%32)) | int64(int32(uint32(am)>>(uint(32-G)%32))))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = bf
	an = am << (uint(G) % 32)
	t = bf
	H = 1
d:
	ao = an | 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = ao
	bg = 16
	ap = d + bg
	if uint32(ap) < uint32(P+l0) {
		k = ao
		aF = t
		e = H
		x = t
		Q = Q - bg
		d = ap
		aG = ao
		goto i
	}
	aq = t
	I = H
	ar = ap
N:
	bh = 0
	m.StepsLeft = a - 1
	Fn1002(m, ar, c+8, I, bh, c+16)
	b = m.M
	a = m.StepsLeft
	bi = 1
	bj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if base.B2i32(I != bi)|base.B2i32(bj != bi)|aq == bh {
		goto b
	}
	n = bj
	o = aq
	u = I
	J = ar - 16
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u <= 1 {
		goto P
	}
	bn = int32(uint32(n) >> 30)
	as = 2
	bo = bn | o<<(uint(as)%32)
	j = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = int32(uint32(bo) >> (uint(j) % 32))
	bp = 31
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n<<(uint(j)%32)&2147483646 | bn<<(uint(bp)%32) ^ 3
	at = c + 16
	au = u - as
	bQ = *(*int32)(unsafe.Add(b, uint32(at+au<<(uint(as)%32))))
	bq = c + 8
	m.StepsLeft = a - 1
	Fn1002(m, J-bQ, bq, u-j, j, at)
	b = m.M
	a = m.StepsLeft
	br = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = bo&-2 | int32(uint32(br)>>(uint(bp)%32))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = br<<(uint(j)%32) | j
	m.StepsLeft = a - 1
	Fn1002(m, J, bq, au, j, at)
	b = m.M
	a = m.StepsLeft
	bR = *(*int32)(unsafe.Add(b, uint32(c)+12))
	bS = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ay = bS
	az = bR
	aA = au
Q:
	bu = 1
	if az|(base.B2i32(aA != bu)|base.B2i32(ay != bu)) != 0 {
		n = ay
		o = az
		u = aA
		J = J - 16
		goto O
	}
b:
	m.G0 = c + 208
	m.StepsLeft = a
	return
h:
	aq = 0
	I = 1
	ar = l0
	goto N
j:
	aI = 16
	bA = m.G0
	h = bA - 496
	m.G0 = h
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	if e <= 1 {
		goto e
	}
	R = e
	aJ = d
	S = h | 4
	T = 1
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = aJ - 16
	aK = 2
	aL = R - aK
	bB = *(*int32)(unsafe.Add(b, uint32(c+aI+aL<<(uint(aK)%32))))
	U = y - bB
	m.StepsLeft = a - 1
	bC = Fn1004(m, d, U, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= bC {
		goto S
	}
T:
	m.StepsLeft = a - 1
	V = Fn1004(m, U, y, 4775)
	b = m.M
	a = m.StepsLeft
	bE = base.B2i32(0 <= V)
	if 0 <= V {
		goto U
	}
	W = y
V:
	*(*int32)(unsafe.Add(b, uint32(S))) = W
	aM = 1
	aN = T + aM
	if 0 <= V {
		goto W
	}
	X = aL
X:
	if 1 < X {
		R = X
		aJ = W
		S = S + 4
		T = aN
		goto R
	}
	p = aN
Y:
	if uint32(p) < 2 {
		goto e
	}
	aO = h + p<<2
	*(*int32)(unsafe.Add(b, uint32(aO))) = h + 240
	z = aI
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = *(*int32)(unsafe.Add(b, uint32(h)))
	aQ = 256
	if uint32(aQ) <= uint32(z) {
		goto aa
	}
	f = z
ab:
	aR = 0
	A = base.B2i32(f == aR)
	if A == aR {
		goto ac
	}
ad:
	aS = p & -2
	q = h
	Y = aP
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = q + 4
	Z = *(*int32)(unsafe.Add(b, uint32(aT)))
	if A == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(b, uint32(q))) = f + Y
	aa = q + 8
	B = *(*int32)(unsafe.Add(b, uint32(aa)))
	if A == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(b, uint32(aT))) = f + Z
	aU = aS - 2
	if aU != 0 {
		aS = aU
		q = aa
		Y = B
		goto ae
	}
	if p&1 != 0 {
		goto aj
	}
ak:
	aV = z - f
	if aV != 0 {
		z = aV
		goto Z
	}
e:
	m.G0 = h + 496
	ab = 2
	aW = int32(uint32(x) >> (uint(ab) % 32))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aW
	an = x<<30 | int32(uint32(k)>>(uint(ab)%32))
	t = aW
	H = e + ab
	goto d
S:
	m.StepsLeft = a - 1
	bD = Fn1004(m, d, y, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= bD {
		p = T
		goto Y
	}
	goto T
U:
	W = U
	goto V
W:
	X = R - aM
	goto X
aa:
	f = aQ
	goto ab
ac:
	bF = *(*int32)(unsafe.Add(b, uint32(aO)))
	base.MemoryCopy(m, bF, aP, f)
	goto ad
af:
	base.MemoryCopy(m, Y, Z, f)
	goto ag
ah:
	base.MemoryCopy(m, Z, B, f)
	goto ai
aj:
	if A == 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(b, uint32(aa))) = f + B
	goto ak
al:
	bG = *(*int32)(unsafe.Add(b, uint32(q+12)))
	base.MemoryCopy(m, B, bG, f)
	goto am
k:
	m.StepsLeft = a - 1
	Fn1002(m, d, c+8, e, 0, aX)
	b = m.M
	a = m.StepsLeft
	goto F
m:
	m.StepsLeft = a - 1
	bL = Fn1004(m, d, C, 4775)
	b = m.M
	a = m.StepsLeft
	if 0 <= bL {
		r = ae
		goto s
	}
	goto n
o:
	ah = af
	goto p
q:
	ai = ac - a2
	goto r
u:
	g = a6
	goto v
w:
	bN = *(*int32)(unsafe.Add(b, uint32(a4)))
	base.MemoryCopy(m, bN, a5, g)
	goto x
z:
	base.MemoryCopy(m, aj, ak, g)
	goto A
B:
	base.MemoryCopy(m, ak, F, g)
	goto C
D:
	if E == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(b, uint32(al))) = g + F
	goto E
an:
	bO = *(*int32)(unsafe.Add(b, uint32(s+12)))
	base.MemoryCopy(m, F, bO, g)
	goto ao
G:
	bc = 1
	bd = x<<(uint(bc)%32) | int32(uint32(k)>>31)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = bd
	an = k << (uint(bc) % 32)
	t = bd
	H = 0
	goto d
H:
	be = aG
	goto I
J:
	G = e - 33
	goto K
L:
	am = 0
	goto M
a:
	bs = int32(uint32(L) >> (uint(v) % 32))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = bs
	bt = int32(int64(L<<(uint(32-v)%32)) | int64(int32(uint32(aw)>>(uint(v)%32))))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = bt
	ay = bt
	az = bs
	aA = u + ax
	goto Q
f:
	aw = o
	ax = av
	v = av - 32
	L = 0
	goto a
P:
	K = base.I32_ctz(n - 1)
	if K == 0 {
		goto ap
	}
	bm = 32
	if uint32(bm) <= uint32(K) {
		av = bm
		goto f
	}
	aw = n
	ax = K
	v = K
	L = o
	goto a
ap:
	bk = base.I32_ctz(o)
	if bk == 0 {
		bl = 0
		aw = n
		ax = bl
		v = bl
		L = o
		goto a
	}
	av = bk + 32
	goto f
}
func Fn1127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, h, g, x, y, c, e, z, d, A, B, C, D, E, F, G int32
	var H, I, J, i, l, K, L, N, O, P, j, k, Q, R, S, T int32
	var n, U, o, V, p, W, X, Y, q, Z, aa, ab, r, ac, s, t int32
	var ad, ah, ae, u, ai, af, v int32
	var ag, f, aj int64
	w = 2
	if 268435455 < uint32(l1) {
		v = w
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = Fn1061(m, l1<<4)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		v = w
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = l1 & 7
	y = g + l1<<2
	if uint32(l1) < 8 {
		goto c
	}
	c = y
	e = g
	z = l1 & 268435448
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(e+4))) = d
	A = 20
	*(*int32)(unsafe.Add(a, uint32(c+A))) = d
	B = 12
	*(*int64)(unsafe.Add(a, uint32(c+B))) = f
	C = 8
	*(*int32)(unsafe.Add(a, uint32(e+C))) = d
	D = 32
	*(*int32)(unsafe.Add(a, uint32(c+D))) = d
	E = 24
	*(*int64)(unsafe.Add(a, uint32(c+E))) = f
	*(*int32)(unsafe.Add(a, uint32(e+B))) = d
	*(*int32)(unsafe.Add(a, uint32(c+44))) = d
	*(*int64)(unsafe.Add(a, uint32(c+36))) = f
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = f
	*(*int32)(unsafe.Add(a, uint32(e+A))) = d
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	*(*int64)(unsafe.Add(a, uint32(c+60))) = f
	*(*int32)(unsafe.Add(a, uint32(e+E))) = d
	*(*int32)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	*(*int32)(unsafe.Add(a, uint32(c+92))) = d
	*(*int64)(unsafe.Add(a, uint32(c+84))) = f
	F = e + D
	G = c + 96
	H = z - C
	if H != 0 {
		c = G
		e = F
		z = H
		goto d
	}
	if x == 0 {
		goto b
	}
	I = G
	J = F
e:
	i = I
	l = J
	K = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	N = K - 1
	if N != 0 {
		i = i + 12
		l = l + 4
		K = N
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	O = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(O) | ag&-256 + 256
	if h != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	v = 1
a:
	m.StepsLeft = b
	return v
c:
	I = y
	J = g
	goto e
g:
	O = 32
	goto h
i:
	P = int32(1) << (uint(32-base.I32_wrap_i64(ag)&255) % 32)
	j = h
	k = h + P<<2
	Q = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(R) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	af = Q + 1
	if P != af {
		j = j + 4
		k = k + 12
		Q = af
		goto k
	}
	goto j
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = 32 - S
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = R & -2
	o = int32(uint32(U) >> (uint(S) % 32))
	V = 2
	p = n + o<<(uint(V)%32)
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(W) < uint32(V) {
		goto n
	}
	Y = -1
	q = 1
	Z = p
	aa = o
	ab = W
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab | r
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = (q + aa) & int32(int64(Y<<(uint(T)%32))^int64(Y))
	t = ac + s<<2
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(r) < uint32(ad) {
		q = q + r
		Z = t
		aa = s
		ab = ad
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = t
	u = ac + int32(1)<<(uint(32-ah)%32)<<2 + s*12
p:
	*(*int32)(unsafe.Add(a, uint32(ae))) = U
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(u))) = aj
	goto m
n:
	if n != 0 {
		goto q
	}
	X = 0
r:
	ae = p
	u = n + X<<2 + o*12
	goto p
q:
	X = int32(1) << (uint(T) % 32)
	goto r
}
func Fn1377(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var r, j, f, k, g, l, d, b, s, t, u, v, w, x, N, O float64
	var n float64
	var o, p int64
	var y, z, A, B, h, i, c, C, D, E, F, P, G, H, I, Q int32
	var R, J, K, L, S, q, T int32
	r = math.Float64frombits(uint64(0x7ff8000000000000))
	o = 9223372036854775807
	p = 9218868437227405311
	if base.B2i32(uint64(p) < uint64(base.I64_reinterpret_f64(l0)&o))|base.B2i32(uint64(p) < uint64(base.I64_reinterpret_f64(l1)&o))|base.B2i32(uint64(p) < uint64(base.I64_reinterpret_f64(l2)&o)) != 0 {
		n = r
		goto a
	}
	j = float64(0)
	if base.F64_eq(l2, j) != 0 {
		goto c
	}
	f = base.F64_add(base.F64_trunc(l2), j)
d:
	k = float64(0)
	if base.F64_eq(l0, k) != 0 {
		goto e
	}
	g = base.F64_add(base.F64_trunc(l0), k)
f:
	l = float64(0)
	if base.F64_eq(l1, l) != 0 {
		goto g
	}
	d = base.F64_add(base.F64_trunc(l1), l)
h:
	y = 0
	if base.B2i32(base.F64_le(base.F64_abs(f), float64(1e+08)) == 0)|(base.B2i32(base.F64_le(base.F64_abs(g), float64(1e+06)) == 0)|base.B2i32(base.F64_le(base.F64_abs(d), float64(1.2e+07)) == y)) == y {
		goto i
	}
	b = base.F64_add(g, base.F64_floor(base.F64_div(d, float64(12))))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(b)&9223372036854775807) {
		n = r
		goto a
	}
	s = float64(12)
	m.StepsLeft = a - 1
	t = Fn578(m, d, s)
	e = m.M
	a = m.StepsLeft
	u = float64(0)
	if base.F64_lt(t, u) != 0 {
		goto j
	}
	v = u
k:
	w = float64(0.25)
	x = float64(8.64e+07)
	if base.F64_ne(base.F64_add(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, w)), float64(-4))), float64(0)) != 0 {
		q = 0
		goto b
	}
	m.StepsLeft = a - 1
	N = Fn578(m, b, float64(100))
	e = m.M
	a = m.StepsLeft
	if base.F64_ne(N, float64(0)) != 0 {
		q = 1
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn578(m, b, float64(400))
	e = m.M
	a = m.StepsLeft
	q = base.F64_eq(O, float64(0))
b:
	T = *(*int32)(unsafe.Add(e, uint32(q*52+base.I32_trunc_sat_f64_s(base.F64_add(t, v))<<2)+uint32(_consts[6])))
	n = base.F64_add(base.F64_add(f, base.F64_add(base.F64_floor(base.F64_div(base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(b, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(b, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(b, float64(-1969)), w))), base.F64_floor(base.F64_div(base.F64_add(b, float64(-1901)), float64(100))))), x), x)), base.F64_convert_i32_s(T))), float64(-1))
a:
	m.StepsLeft = a
	return n
c:
	f = j
	goto d
e:
	g = k
	goto f
g:
	d = l
	goto h
i:
	z = base.I32_trunc_sat_f64_s(d)
	A = 12
	B = base.I32_div_s(z, A)
	h = z - B*A
	i = 31
	c = B + base.I32_trunc_sat_f64_s(g) + h>>(uint(i)%32)
	C = c - 1601
	D = 400
	E = base.I32_div_s(C, D)
	F = c - 1901
	P = base.I32_div_s(F, int32(-100))
	G = c - 1969
	H = base.I32_div_s(G, int32(4))
	I = 100
	Q = base.I32_rem_s(F, I)
	R = base.I32_rem_s(c, I)
	if R != 0 {
		goto l
	}
	J = 15
m:
	K = 0
	if h < K {
		goto n
	}
	L = h
o:
	S = *(*int32)(unsafe.Add(e, uint32(base.B2i32(J&c == K)*52+L<<2)+uint32(_consts[6])))
	m.StepsLeft = a
	return base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(f) + c*365 + E + P + H + (C-E*D)>>(uint(i)%32) + int32(uint32(Q)>>(uint(i)%32)) + (G-H<<2)>>(uint(i)%32) + S - 719051)
l:
	J = 3
	goto m
n:
	L = h + 12
	goto o
j:
	v = s
	goto k
}
func Fn1409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, h, g, x, y, c, e, z, f, A, B, C, D, E, F, G int32
	var H, I, i, o, J, K, L, N, j, k, O, P, Q, R, p, S int32
	var q, T, r, U, V, W, s, X, Y, Z, t, aa, u, v, ab, ah int32
	var ac, w, ad, l int32
	var ae, af, d, ag, ai, aj int64
	n = 2
	if 1073741824 < uint32(l1) {
		l = n
		goto a
	}
	ae = base.I64_extend_i32_u(l1) * 20
	if base.I32_wrap_i64(int64(uint64(ae)>>32)) != 0 {
		l = n
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = Fn1061(m, base.I32_wrap_i64(ae))
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		l = n
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = l1 & 7
	y = g + l1<<2
	if uint32(l1) < 8 {
		goto c
	}
	c = y
	e = g
	z = l1 & 2147483640
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(e+4))) = f
	A = 24
	*(*int64)(unsafe.Add(a, uint32(c+A))) = d
	B = 16
	*(*int64)(unsafe.Add(a, uint32(c+B))) = d
	C = 8
	*(*int32)(unsafe.Add(a, uint32(e+C))) = f
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c+D))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(e+B))) = f
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int32)(unsafe.Add(a, uint32(e+20))) = f
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int32)(unsafe.Add(a, uint32(e+A))) = f
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = f
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	E = e + D
	F = c + 128
	G = z - C
	if G != 0 {
		c = F
		e = E
		z = G
		goto d
	}
	if x == 0 {
		goto b
	}
	H = F
	I = E
e:
	i = H
	o = I
	J = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(i))) = ag
	K = J - 1
	if K != 0 {
		i = i + 16
		o = o + 4
		J = K
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	L = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(L) | af&-256 + 256
	if h != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	l = 1
a:
	m.StepsLeft = b
	return l
c:
	H = y
	I = g
	goto e
g:
	L = 32
	goto h
i:
	N = int32(1) << (uint(32-base.I32_wrap_i64(af)&255) % 32)
	j = h
	k = h + N<<2
	O = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(P) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ad = O + 1
	if N != ad {
		j = j + 4
		k = k + 16
		O = ad
		goto k
	}
	goto j
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = 32 - Q
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = P & -2
	q = int32(uint32(S) >> (uint(Q) % 32))
	T = 2
	r = p + q<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(U) < uint32(T) {
		goto n
	}
	W = -1
	s = 1
	X = r
	Y = q
	Z = U
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | t
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = (s + Y) & int32(int64(W<<(uint(R)%32))^int64(W))
	v = aa + u<<2
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ab) {
		s = s + t
		X = v
		Y = u
		Z = ab
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ac = v
	w = aa + int32(1)<<(uint(32-ah)%32)<<2 + u<<4
p:
	*(*int32)(unsafe.Add(a, uint32(ac))) = S
	ai = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aj
	goto m
n:
	if p != 0 {
		goto q
	}
	V = 0
r:
	ac = r
	w = p + V<<2 + q<<4
	goto p
q:
	V = int32(1) << (uint(R) % 32)
	goto r
}
func Fn1490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, o, v, N, O, P, Q, R, f, w, S, x, T, U, V int32
	var W, X, Y, d, r, Z, y, aa, z, A, ab, ac, B, C, ad, ae int32
	var i, e, af, ag, ah, D, ai, aj, ak, al, g, am, s, an, t, E int32
	var ao, ap, h, F, aq, ar, G, H, I int32
	var l, as, j, p, k int64
	var J, at, q, K, n, u float64
	L = m.G0
	c = L - 48
	m.G0 = c
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l&-4294967296 != -498216206336 {
		j = l
		goto d
	}
	o = base.I32_wrap_i64(l)
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 25361976 {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if P&48 != 0 {
		j = l
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 25437567 {
		j = l
		goto d
	}
	f = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if S&48 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if T != 25437567 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+672))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if V == X {
		goto m
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if Y != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	r = d & -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z != 0 {
		i = d
		goto b
	}
	y = r - -64
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(d)>>6)&16380-256)))))
	z = int32(uint32(d) >> 3)
	if int32(uint32(aa)>>(uint(z)%32))&1 != 0 {
		i = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if ab != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ac == 1 {
		i = d
		goto b
	}
	B = 1
	C = z&131071 + B
	ad = 0
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(C)>>3)&32764-256)))))
	if int32(uint32(ae)>>(uint(C)%32))&B == ad {
		i = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
b:
	e = i
c:
	if e != 0 {
		goto o
	}
p:
	if e == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == 25361976 {
		s = e
		goto e
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = as
d:
	if 18446743528248705024 <= uint64(j) {
		goto r
	}
	D = 0
s:
	switch D {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto t
	case 6:
		goto u
	case 8:
		goto v
	case 10:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	case 15:
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	m.G0 = c + 48
	m.StepsLeft = b
	return G
e:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	if l1 != 0 {
		goto B
	}
	t = 8637704
C:
	p = *(*int64)(unsafe.Add(a, uint32(t)))
	if uint64(p) <= 18446743536838639615 {
		goto D
	}
	E = 0
	m.StepsLeft = b - 1
	ao = Fn1672(m, l0, t, c+24)
	a = m.M
	b = m.StepsLeft
	if ao == E {
		F = E
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	at = *(*float64)(unsafe.Add(a, uint32(c)+24))
	h = ap
	q = at
F:
	k = -523986010112
	*(*int64)(unsafe.Add(a, uint32(h+72))) = k
	*(*int64)(unsafe.Add(a, uint32(h - -64))) = k
	*(*int64)(unsafe.Add(a, uint32(h+56))) = k
	*(*int64)(unsafe.Add(a, uint32(h+48))) = k
	*(*int64)(unsafe.Add(a, uint32(h+40))) = k
	*(*int64)(unsafe.Add(a, uint32(h+32))) = k
	if base.F64_le(base.F64_abs(q), float64(8.64e+15)) == 0 {
		n = math.Float64frombits(uint64(0xffffffffffffffff))
		goto g
	}
	K = float64(0)
	if base.F64_eq(q, K) != 0 {
		n = K
		goto g
	}
	n = base.F64_add(base.F64_trunc(q), float64(0))
g:
	if base.F64_ne(n, n) != 0 {
		goto G
	}
	u = n
H:
	*(*float64)(unsafe.Add(a, uint32(h+16))) = u
	*(*float64)(unsafe.Add(a, uint32(l2))) = u
	F = 1
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = F
	H = aq
	I = ar
	goto f
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	G = 0
	H = am
	I = l0 + 12
	goto f
i:
	s = o
	goto e
k:
	e = f
	goto c
l:
	e = f
	goto c
m:
	e = f
	goto c
n:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
o:
	if e != f {
		f = e
		goto j
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8510753
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	goto h
v:
	g = 8477382
	goto a
w:
	g = 8534366
	goto a
x:
	ai = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = al
	goto a
y:
	g = 8411591
	goto a
A:
	g = 8479425
	goto a
z:
	g = 8493787
	goto a
t:
	g = 8480040
	goto a
u:
	g = 8529440
	goto a
r:
	D = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto s
B:
	t = l2 + 16
	goto C
D:
	if uint64(p) < 18446743528248705024 {
		goto I
	}
	J = base.F64_convert_i32_s(base.I32_wrap_i64(p))
J:
	h = s
	q = J
	goto F
I:
	J = base.F64_reinterpret_i64(p)
	goto J
G:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	goto H
}
func Fn1618(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, P, s, t, Q, e, u, c, f, R, j, S, T, U, V int32
	var W, X, Y, Z, aa, d, g, ab, k, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, v, w, al, x, am, y, an, z, A, ao, B, C, h, D int32
	var ap, E, F, i, G, aq, ar, l, as, n, H, o, at, p, I int32
	var J, K, L, N, O int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q+32)))
	if r == 0 {
		goto c
	}
	P = m.G1
	s = P + 172
	t = 24
	Q = *(*int32)(unsafe.Add(a, uint32(q+t)))
	e = Q
	u = r * t
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int64)(unsafe.Add(a, uint32(e+8)))
	if uint64(J) < 18446743571198377984 {
		goto a
	}
	c = base.I32_wrap_i64(J)
	f = c & -1048576
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+32))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if S == 0 {
		goto a
	}
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(T)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if U == 1 {
		goto e
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, Y, c, aa)
	a = m.M
	b = m.StepsLeft
a:
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(K) < 18446743571198377984 {
		goto b
	}
	d = base.I32_wrap_i64(K)
	g = d & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if ac == 0 {
		goto b
	}
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ad)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if ae == 1 {
		goto g
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, d, ak)
	a = m.M
	b = m.StepsLeft
b:
	v = 24
	w = u - v
	if w != 0 {
		e = e + v
		u = w
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 32
	L = -541165879296
	*(*int64)(unsafe.Add(a, uint32(al+x))) = L
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(am+48))) = L
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(y+56)))
	z = x - an
	A = int32(4) << (uint(z) % 32)
	if A != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B - -64)))
	if C == 0 {
		goto k
	}
	h = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = -541165879296
	*(*int64)(unsafe.Add(a, uint32(h+40))) = N
	*(*int64)(unsafe.Add(a, uint32(h+32))) = N
	D = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if D != 0 {
		h = D
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = ap + 16
m:
	F = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if F != 0 {
		goto n
	}
o:
	if uint32(z) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aq = Fn1627(m, l0, l1, 31)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if ar < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	l = l1 + 1104
	as = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if l == as {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	o = l1 + 1128
	at = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if o == at {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
c:
	m.StepsLeft = b
	return
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if W != X {
		goto a
	}
	goto f
g:
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag != ah {
		goto b
	}
	goto h
i:
	ao = *(*int32)(unsafe.Add(a, uint32(y+16)))
	base.MemoryFill(m, ao, int32(0), A)
	goto j
k:
	E = B + 16
	goto m
n:
	i = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = -541165879296
	*(*int64)(unsafe.Add(a, uint32(i+40))) = O
	*(*int64)(unsafe.Add(a, uint32(i+32))) = O
	G = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if G != 0 {
		i = G
		goto t
	}
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	n = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = n + 3936
	H = *(*int32)(unsafe.Add(a, uint32(n)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+3940)) = l
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = p + 3816
	I = *(*int32)(unsafe.Add(a, uint32(p)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = I
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+3820)) = o
	goto s
}
func Fn1760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, at, A, au, av, B, aw, h, i, C, o, ax, p, ay, D int32
	var az, aA, aB, aC, aD, aE, aF, j, q, g, E, F, d, G, c, e int32
	var H, r, I, J, K, L, N, s, O, P, Q, t, u, R, S, T int32
	var U, V, W, k, v, X, Y, Z, aa, ab, ac, ad, ae, l, af, ag int32
	var ah, w, ai, aj, ak, x, al, am, an, y, ao, aG, ap, aq, aH, ar int32
	var as, z int32
	var aI int64
	if 1073741825 <= uint32(l1) {
		goto f
	}
	B = 2
	if 536870911 < uint32(l1) {
		z = B
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l1 << 3
	m.StepsLeft = b - 1
	C = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto g
	}
	g = C
h:
	if l1 == 0 {
		goto d
	}
	E = l1 & 7
	F = l1 << 2
	if uint32(l1) < 8 {
		goto i
	}
	d = g
	G = l1 & 536870904
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	e = d + F
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	H = 4
	*(*int32)(unsafe.Add(a, uint32(d+H))) = c
	*(*int32)(unsafe.Add(a, uint32(e+H))) = c
	r = 8
	*(*int32)(unsafe.Add(a, uint32(d+r))) = c
	*(*int32)(unsafe.Add(a, uint32(e+r))) = c
	I = 12
	*(*int32)(unsafe.Add(a, uint32(d+I))) = c
	*(*int32)(unsafe.Add(a, uint32(e+I))) = c
	J = 16
	*(*int32)(unsafe.Add(a, uint32(d+J))) = c
	*(*int32)(unsafe.Add(a, uint32(e+J))) = c
	K = 20
	*(*int32)(unsafe.Add(a, uint32(d+K))) = c
	*(*int32)(unsafe.Add(a, uint32(e+K))) = c
	L = 24
	*(*int32)(unsafe.Add(a, uint32(d+L))) = c
	*(*int32)(unsafe.Add(a, uint32(e+L))) = c
	N = 28
	*(*int32)(unsafe.Add(a, uint32(d+N))) = c
	*(*int32)(unsafe.Add(a, uint32(e+N))) = c
	s = d + 32
	O = G - r
	if O != 0 {
		d = s
		G = O
		goto j
	}
	if E == 0 {
		goto d
	}
	P = s
	Q = s + l1<<2
k:
	t = P
	u = Q
	R = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	T = 4
	U = R - 1
	if U != 0 {
		t = t + T
		u = u + T
		R = U
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	if uint32(l1) < 2 {
		goto m
	}
	V = base.I32_clz(l1 - 1)
n:
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(V) | aI&-256 + 256
	if h != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	z = 1
c:
	m.StepsLeft = b
	return z
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 == 0 {
		av = 1
		*(*uint8)(unsafe.Add(a, uint32(n)+74)) = uint8(av)
		m.StepsLeft = b
		return 2
	}
	f = n & -2
	if f != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return 2
q:
	at = *(*int32)(unsafe.Add(a, uint32(f)+160))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = at + A
	m.StepsLeft = b - 1
	Fn1069(m, f, 129, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = au - A
	goto r
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&1 == 0 {
		goto s
	}
	p = o & -2
	ay = *(*int32)(unsafe.Add(a, uint32(p)+112))
	D = 0
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az+172)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, ay+832)
	a = m.M
	b = m.StepsLeft
	switch D {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+73)) = uint8(ax)
	m.StepsLeft = b
	return 2
w:
	if q == 0 {
		z = B
		goto c
	}
	g = q
	goto h
e:
	goto w
a:
	q = 0
	goto e
b:
	if j != 0 {
		q = j
		goto e
	}
	if p == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, p)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	m.StepsLeft = b - 1
	aF = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	j = aF
	goto b
v:
	m.StepsLeft = b - 1
	aE = Fn1064(m, D, i)
	a = m.M
	b = m.StepsLeft
	j = aE
	goto b
u:
	m.StepsLeft = b - 1
	aD = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	j = aD
	goto b
i:
	P = g
	Q = F + g
	goto k
m:
	V = 32
	goto n
o:
	W = int32(1) << (uint(32-aw) % 32)
	k = h
	v = h + W<<2
	X = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Y) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	ar = 4
	as = X + 1
	if W != as {
		k = k + ar
		v = v + ar
		X = as
		goto x
	}
	goto p
y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aa = 32 - Z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = Y & -2
	ad = int32(uint32(ac) >> (uint(Z) % 32))
	ae = 2
	l = ab + ad<<(uint(ae)%32)
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(af) < uint32(ae) {
		goto A
	}
	ah = -1
	w = 1
	ai = l
	aj = ad
	ak = af
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak | x
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = (w + aj) & int32(int64(ah<<(uint(aa)%32))^int64(ah))
	an = am << 2
	y = al + an
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(x) < uint32(ao) {
		w = w + x
		ai = y
		aj = am
		ak = ao
		goto B
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ap = y
	aq = al + int32(1)<<(uint(32-aG)%32)<<2 + an
C:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ac
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aH
	goto z
A:
	if ab != 0 {
		goto D
	}
	ag = 0
E:
	ap = l
	aq = l + ag<<2
	goto C
D:
	ag = int32(1) << (uint(aa) % 32)
	goto E
}
func Fn1765(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aA, T, U, aB, aC, B, aD, V, g, aE, f, j, d, h, c int32
	var n, aF, o, aG, p, aH, q, aI, r, W, s, C, X, Y, t, D int32
	var aJ, E, u, F, G, e, aK, H, aL, aM, I, Z, aa, ab, ac, ad int32
	var aN, aO, ae, af, aP, ag, J, ah, ai, aj, ak, al, aQ, aR, am, an int32
	var k, K, aS, aT, ao, ap, aU, v, L, aV, aq, ar, aW, as, aX, aY int32
	var aZ, l, w, x, N, a0, at, au, a1, av, a2, O, P, Q, aw, a3 int32
	var a4, a5, ax, a6, i, ay, a7, az, R, a8, y, a9, ba, z, bb, bc int32
	var A, bd int32
	_ = aJ
	S = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	B = Fn1755(m, l0, aB, aC, 1)
	a = m.M
	b = m.StepsLeft
	if B == -1 {
		R = S
		goto b
	}
	m.StepsLeft = b - 1
	aD = Fn1756(m, l0, B, U)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		R = S
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if V == 0 {
		goto h
	}
	g = V
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = f + 88
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(j)+532))
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(h) < uint32(c) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10874(m, h, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = m.G0
	A = bc - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(A))) = N
	m.StepsLeft = b - 1
	bd = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bd
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ba = m.G0
	z = ba - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	m.StepsLeft = b - 1
	bb = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bb
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G0
	y = a8 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return R
h:
	m.StepsLeft = b
	return 1
m:
	R = ay
	goto b
e:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+616))
	H = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if aE == 0 {
		goto n
	}
	if uint32(H) <= uint32(e) {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+92)))
	ag = *(*int32)(unsafe.Add(a, uint32(aP+e<<2)))
	m.StepsLeft = b - 1
	J = Fn3281(m, f+24, e, d, ag, d-ag, f+1040)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto o
	}
	ak = 1073741823
	if uint32(J-ak) < 3221225472 {
		k = ak
		goto a
	}
	al = 1073741823
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+52))
	am = aR + J
	if uint32(al) <= uint32(am) {
		goto p
	}
	an = am
q:
	k = an
a:
	K = 0
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch aS - 1090 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		O = K
		P = 3
		Q = K
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aw == a3 {
		goto t
	}
	ax = aw
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	i = a6 + ax*28
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e + aK
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	ay = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = a7 + ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if az != 0 {
		g = az
		goto i
	}
	goto m
v:
	m.StepsLeft = b - 1
	Fn10874(m, t, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn10874(m, q, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, p, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, o, c)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(n+h<<2)))
	if uint32(aF) <= uint32(d) {
		goto z
	}
	r = 0
A:
	W = c - 2
	if uint32(W) <= uint32(r) {
		goto B
	}
	s = r
	C = W
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	Y = int32(uint32(C-s)>>(uint(X)%32)) + s
	t = Y + X
	if uint32(c) <= uint32(t) {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(n+t<<2)))
	aJ = base.B2i32(uint32(d) < uint32(D))
	if uint32(d) < uint32(D) {
		goto D
	}
	E = C
E:
	if uint32(d) < uint32(D) {
		goto F
	}
	u = t
G:
	if uint32(u) < uint32(E) {
		s = u
		C = E
		goto C
	}
	F = u
H:
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = F
	G = F
g:
	e = G
	goto e
z:
	o = h + 1
	if uint32(c) <= uint32(o) {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if uint32(d) < uint32(aG) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = o
	p = h + 2
	if uint32(c) <= uint32(p) {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if uint32(d) < uint32(aH) {
		G = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = p
	q = h + 3
	if uint32(c) <= uint32(q) {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n+q<<2)))
	if uint32(d) < uint32(aI) {
		G = p
		goto g
	}
	r = q
	goto A
I:
	e = h
	goto e
B:
	F = r
	goto H
D:
	E = Y
	goto E
F:
	u = s
	goto G
n:
	if uint32(H) <= uint32(e) {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+e<<2)))
	I = d - aM
	if e != 0 {
		goto J
	}
	ac = 1073741823
	if uint32(I-ac) < 3221225472 {
		k = ac
		goto a
	}
	ad = 1073741823
	aN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	ae = aO + I
	if uint32(ad) <= uint32(ae) {
		goto K
	}
	af = ae
L:
	k = af
	goto a
J:
	Z = 1073741823
	aa = I + 1
	if uint32(Z) <= uint32(aa) {
		goto M
	}
	ab = aa
N:
	k = ab
	goto a
M:
	ab = Z
	goto N
K:
	af = ad
	goto L
o:
	ah = 1073741823
	ai = J + 1
	if uint32(ah) <= uint32(ai) {
		goto O
	}
	aj = ai
P:
	k = aj
	goto a
O:
	aj = ah
	goto P
p:
	an = al
	goto q
c:
	if l&-268435456 != 268435456 {
		O = l
		P = w
		Q = x
		goto f
	}
	N = l & 268435455
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+276))
	if uint32(au) <= uint32(N) {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(at)+272))
	av = *(*int32)(unsafe.Add(a, uint32(a1+N<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a2 | 6
	O = l
	P = w
	Q = x
	goto f
s:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	l = aZ
	w = 1
	x = K
	goto c
r:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	ap = 0
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if v&-268435456 != 268435456 {
		l = ao
		w = ap
		x = v
		goto c
	}
	L = v & 268435455
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+276))
	if uint32(ar) <= uint32(L) {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aq)+272))
	as = *(*int32)(unsafe.Add(a, uint32(aW+L<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aX | 6
	l = ao
	w = ap
	x = v
	goto c
t:
	m.StepsLeft = b - 1
	a4 = Fn1763(m, l0+128)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		ax = a5
		goto u
	}
	m.StepsLeft = b
	return 0
}
func Fn1990(m *base.Module, l0 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var E, c, b, F, G, u, g, H, h, v, i, I, j, w, J, k int32
	var K, l, x, n, L, o, y, z, A, N, O, d, P, p, q, Q int32
	var r, B, C, e, R, s, t, D, S, T, U, V int32
	var W, X int64
	E = m.G0
	c = E - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 16
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b + 12
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	u = *(*int32)(unsafe.Add(a, uint32(b)+1100))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 52
	if 2 <= u {
		g = b + 1104
		H = *(*int32)(unsafe.Add(a, uint32(b)+1104))
		if g == H {
			*(*int64)(unsafe.Add(a, uint32(b)+1120)) = -523986010112
			h = *(*int32)(unsafe.Add(a, uint32(b)+112))
			*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h + 3936
			v = *(*int32)(unsafe.Add(a, uint32(h)+3940))
			*(*int32)(unsafe.Add(a, uint32(b)+1108)) = v
			*(*int32)(unsafe.Add(a, uint32(v))) = g
			*(*int32)(unsafe.Add(a, uint32(h)+3940)) = g
		} else {
		}
		W = *(*int64)(unsafe.Add(a, uint32(b)+1120))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
		i = b + 1128
		I = *(*int32)(unsafe.Add(a, uint32(b)+1128))
		if i == I {
			*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 0
			j = *(*int32)(unsafe.Add(a, uint32(b)+112))
			*(*int32)(unsafe.Add(a, uint32(b)+1128)) = j + 3816
			w = *(*int32)(unsafe.Add(a, uint32(j)+3820))
			*(*int32)(unsafe.Add(a, uint32(b)+1132)) = w
			*(*int32)(unsafe.Add(a, uint32(w))) = i
			*(*int32)(unsafe.Add(a, uint32(j)+3820)) = i
		} else {
		}
		J = *(*int32)(unsafe.Add(a, uint32(b)+1140))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = 0
	k = b + 1104
	K = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	if k == K {
		*(*int64)(unsafe.Add(a, uint32(b)+1120)) = -523986010112
		l = *(*int32)(unsafe.Add(a, uint32(b)+112))
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = l + 3936
		x = *(*int32)(unsafe.Add(a, uint32(l)+3940))
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = x
		*(*int32)(unsafe.Add(a, uint32(x))) = k
		*(*int32)(unsafe.Add(a, uint32(l)+3940)) = k
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = -523986010112
	n = b + 1128
	L = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if n == L {
		*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)+112))
		*(*int32)(unsafe.Add(a, uint32(b)+1128)) = o + 3816
		y = *(*int32)(unsafe.Add(a, uint32(o)+3820))
		*(*int32)(unsafe.Add(a, uint32(b)+1132)) = y
		*(*int32)(unsafe.Add(a, uint32(y))) = n
		*(*int32)(unsafe.Add(a, uint32(o)+3820)) = n
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+1284))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m.StepsLeft = f - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, A, z)
	a = m.M
	f = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if 1 < P {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if p == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+1100)) = p
			if p < 2 {
			} else {
				q = d + 1104
				Q = *(*int32)(unsafe.Add(a, uint32(d)+1104))
				if q == Q {
					*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
					r = *(*int32)(unsafe.Add(a, uint32(d)+112))
					*(*int32)(unsafe.Add(a, uint32(d)+1104)) = r + 3936
					B = *(*int32)(unsafe.Add(a, uint32(r)+3940))
					*(*int32)(unsafe.Add(a, uint32(d)+1108)) = B
					*(*int32)(unsafe.Add(a, uint32(B))) = q
					*(*int32)(unsafe.Add(a, uint32(r)+3940)) = q
				} else {
				}
				X = *(*int64)(unsafe.Add(a, uint32(c)+24))
				*(*int64)(unsafe.Add(a, uint32(d)+1120)) = X
				C = *(*int32)(unsafe.Add(a, uint32(c)+40))
				if C == 0 {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(c)+8))
					R = *(*int32)(unsafe.Add(a, uint32(e)+1128))
					s = e + 1128
					if R == s {
						*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
						t = *(*int32)(unsafe.Add(a, uint32(e)+112))
						*(*int32)(unsafe.Add(a, uint32(e)+1128)) = t + 3816
						D = *(*int32)(unsafe.Add(a, uint32(t)+3820))
						*(*int32)(unsafe.Add(a, uint32(e)+1132)) = D
						*(*int32)(unsafe.Add(a, uint32(D))) = s
						*(*int32)(unsafe.Add(a, uint32(t)+3820)) = s
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(e)+1140)) = C
				}
			}
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	m.G0 = c + 48
	m.StepsLeft = f
	return
}
func Fn2070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I int32
	var J, e, K, L, f, N, O, g, P, Q, h, R, S, i, T, U int64
	var j, V int64
	_, _, _, _ = n, q, t, C
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = d - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	d = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = d - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	a = m.M
	d = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = d - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	J = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if v == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		K = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == K {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	L = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if x == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		N = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == N {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	O = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if z == 0 {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b)+24))
		P = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if g == P {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = g
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = d - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+56, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if E == 0 {
	} else {
		h = *(*int64)(unsafe.Add(a, uint32(b)+24))
		R = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if h == R {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+64)) = h
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	S = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if G == 0 {
	} else {
		i = *(*int64)(unsafe.Add(a, uint32(b)+24))
		T = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if i == T {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+72)) = i
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	U = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if I == 0 {
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(b)+24))
		V = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if j == V {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+80)) = j
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn2437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, f, ax, A, c, ay, B, C, D, g, E, i, F, j, G, H int32
	var I, J, K, L, N, O, P, k, l, n, Q, R, S, T, U, V int32
	var d, W, X, Y, Z, o, az, aa, ab, ac, h, p, ad, q, r, ae int32
	var af, s, ag, ah, ai, t, aj, u, v, w, aA, ak, al, x, aB, am int32
	var an, aC, ao, ap, aq, aD, ar, as, aE, y, at, au, aF int32
	var e, aG, aH, av, aI, aJ, z int64
	aw = m.G0
	f = aw - 16
	m.G0 = f
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ax == 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_wrap_i64(e)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&-4294967296 == -485331304448 {
		goto c
	}
	B = -1640531527
	C = (base.I32_wrap_i64(int64(uint64(e)>>32)) ^ base.I32_rotl(A*B, int32(5))) * B
d:
	D = C * -1640531527
	if uint32(D) <= 1 {
		goto e
	}
	g = D & -2
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	i = int32(uint32(g) >> (uint(E) % 32))
	F = c + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if j == 0 {
		goto a
	}
	G = 32 - E
	if c != 0 {
		goto g
	}
	H = 0
h:
	I = c + H<<2
	if g == j&-2 {
		goto i
	}
j:
	K = -1
	L = int32(int64(K<<(uint(G)%32)) ^ int64(K))
	N = L & (i + 1)
	O = c + N<<2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto a
	}
	k = 2
	l = P
	n = N
	Q = O
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == l&-2 {
		goto l
	}
m:
	S = (k + n) & L
	T = c + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		k = k + 1
		l = U
		n = S
		Q = T
		goto k
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	ay = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = ay
	goto d
e:
	g = -2
	goto f
g:
	H = int32(1) << (uint(G) % 32)
	goto h
b:
	if uint32(V) < 2 {
		goto a
	}
	av = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	aI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(d) | base.I64_extend_i32_u(W)<<32
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn2366(m, l0, f+8)
	a = m.M
	b = m.StepsLeft
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_wrap_i64(z)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	Z = 32 - Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z&-4294967296 == -485331304448 {
		goto n
	}
	aa = -1640531527
	ab = (base.I32_wrap_i64(int64(uint64(z)>>32)) ^ base.I32_rotl(X*aa, int32(5))) * aa
o:
	ac = ab * -1640531527
	if uint32(ac) <= 1 {
		goto p
	}
	h = ac & -2
q:
	p = int32(uint32(h) >> (uint(Y) % 32))
	ad = 2
	q = o + p<<(uint(ad)%32)
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) < uint32(ad) {
		goto r
	}
	af = -1
	s = 1
	ag = r
	ah = q
	ai = p
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | t
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(int64(af<<(uint(Z)%32))^int64(af)) & (s + ai)
	v = aj + u<<2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(w) {
		s = s + t
		ag = w
		ah = v
		ai = u
		goto s
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ak = w
	al = v
	x = aj + int32(1)<<(uint(32-aA)%32)<<2 + u<<4
t:
	if ak == 1 {
		goto u
	}
	an = h
v:
	*(*int32)(unsafe.Add(a, uint32(al))) = an
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(x))) = aJ
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = 1
	ap = aC + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ar = 32 - aD
	as = ao << (uint(ar) % 32)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE != 0 {
		goto w
	}
	y = 0
x:
	if uint32(ap+aq) < uint32(int32(uint32(y*3)>>2)) {
		goto a
	}
	at = 2
	if uint32(aq) < uint32(int32(uint32(y)>>(uint(at)%32))) {
		goto y
	}
	au = as
z:
	m.StepsLeft = b - 1
	aF = Fn2367(m, l0, au)
	a = m.M
	b = m.StepsLeft
	if aF != 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2442(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	J = I + i<<4
	aG = *(*int64)(unsafe.Add(a, uint32(J)))
	if aG == e {
		V = j
		d = J
		W = F
		goto b
	}
	goto j
l:
	R = I + n<<4
	aH = *(*int64)(unsafe.Add(a, uint32(R)))
	if aH == e {
		V = l
		d = R
		W = Q
		goto b
	}
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ab = az
	goto o
p:
	h = -2
	goto q
r:
	if o != 0 {
		goto A
	}
	ae = 0
B:
	ak = r
	al = q
	x = o + ae<<2 + p<<4
	goto t
A:
	ae = int32(1) << (uint(Z) % 32)
	goto B
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB - am
	an = h | am
	goto v
w:
	y = as
	goto x
y:
	au = at << (uint(ar) % 32)
	goto z
}
func Fn2448(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var N, c, O, v, d, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, g, l int32
	var ao, n, w, x, ap, y, aq, z, o, f, A, ar, as, at, au, av int32
	var aw, p, h, q, ax, ay, B, C, r, D, i, b, az, E, F, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, j, G, s, aZ, H, t, I, a0 int32
	var J, a1, k int32
	var K, u, L int64
	_ = av
	N = m.G0
	c = N - 112
	m.G0 = c
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 137438953472
	z = 32
	o = c + z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	m.StepsLeft = e - 1
	f = Fn10777(m, o, z, c+108)
	a = m.M
	e = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if A == 15 {
		goto h
	}
	p = A
i:
	if p <= 0 {
		goto j
	}
	if p == 7 {
		goto k
	}
	E = 4
l:
	F = E
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(F)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = aA
e:
	if k == o {
		goto f
	}
	m.StepsLeft = e - 1
	Fn1062(m, k)
	a = m.M
	e = m.StepsLeft
f:
	m.G0 = c + 112
	m.StepsLeft = e
	return
g:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	v = 0
	u = *(*int64)(unsafe.Add(a, uint32(c+8)))
	if base.I32_wrap_i64(u) != 7 {
		goto b
	}
	d = base.I32_wrap_i64(int64(uint64(u) >> 32))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch P - 67 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	case 10:
		goto p
	case 13:
		goto q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = 0
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aq)
	goto f
c:
	l = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[9])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ao != 0 {
		goto s
	}
	y = v
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto r
q:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if ai != 83 {
		goto b
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aj != 84 {
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ak != 56 {
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if al != 80 {
		goto b
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if am != 68 {
		goto b
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if an != 84 {
		goto b
	}
	g = 3
	goto c
p:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if ac != 83 {
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ad != 84 {
		goto b
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ae != 55 {
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if af != 77 {
		goto b
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if ag != 68 {
		goto b
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if ah != 84 {
		goto b
	}
	g = 2
	goto c
o:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if W != 83 {
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if X != 84 {
		goto b
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if Y != 53 {
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if Z != 69 {
		goto b
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if aa != 68 {
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if ab != 84 {
		goto b
	}
	g = 1
	goto c
n:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if Q != 83 {
		goto b
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if R != 84 {
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if S != 54 {
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if T != 67 {
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if U != 68 {
		goto b
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if V != 84 {
		goto b
	}
	g = 0
	goto c
s:
	n = l + 2
	w = v
u:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	x = w + 1
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ap != 0 {
		n = n + 2
		w = x
		goto u
	}
	y = x
	goto t
a:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	k = i
	goto e
d:
	G = 0
	s = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[9])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aZ != 0 {
		goto v
	}
	J = G
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = 0
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	k = i
	goto e
x:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aT != 83 {
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aU != 84 {
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if aV != 56 {
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aW != 80 {
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if aX != 68 {
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if aY != 84 {
		goto a
	}
	j = 3
	goto d
y:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aN != 83 {
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aO != 84 {
		goto a
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if aP != 55 {
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aQ != 77 {
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if aR != 68 {
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if aS != 84 {
		goto a
	}
	j = 2
	goto d
z:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aH != 83 {
		goto a
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aI != 84 {
		goto a
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if aJ != 53 {
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aK != 69 {
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if aL != 68 {
		goto a
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if aM != 84 {
		goto a
	}
	j = 1
	goto d
A:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if aB != 83 {
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aC != 84 {
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if aD != 54 {
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if aE != 67 {
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if aF != 68 {
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if aG != 84 {
		goto a
	}
	j = 0
	goto d
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(f) <= uint32(ar) {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = e - 1
	at = Fn11068(m, c+20, f-as, 64)
	a = m.M
	e = m.StepsLeft
	if at == 0 {
		F = 2
		goto m
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = e - 1
	av = Fn10777(m, au, f, c+108)
	a = m.M
	e = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	p = aw
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(f) <= uint32(h) {
		goto C
	}
	q = f - h
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ax-h) < uint32(q) {
		goto D
	}
	C = h
E:
	r = q + C
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	D = r
G:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D != 7 {
		goto a
	}
	if i != 0 {
		goto H
	}
	b = 2
I:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch az - 67 {
	case 0:
		goto A
	default:
		goto a
	case 2:
		goto z
	case 10:
		goto y
	case 13:
		goto x
	}
C:
	r = f
	goto F
D:
	m.StepsLeft = e - 1
	ay = Fn11068(m, c+20, q, 64)
	a = m.M
	e = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ay == 0 {
		D = B
		goto G
	}
	C = B
	goto E
H:
	b = i
	goto I
k:
	E = 2
	goto l
v:
	H = G
	t = s + 2
J:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	I = H + 1
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if a0 != 0 {
		H = I
		t = t + 2
		goto J
	}
	J = I
	goto w
}
func Fn2614(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aa, c, ab, l, B, C, n, D, t, E, F, o, u, ac, G int32
	var p, k, ad, ae, H, af, v, q, e, I, w, g, J, K, h, L int32
	var N, O, ag, ah, P, Q, R, f, r, S, ai, x, T, s, y, aj int32
	var ak, z, d, U, V, i, W, al, X, am, an, Y, ao, j, Z int32
	A = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab - 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == A {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto h
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == t {
		e = t
		goto i
	}
	F = A
	o = E
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(u) < uint32(o+16) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(ac) < uint32(u) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	G = F
	p = n
k:
	if p == 0 {
		goto l
	}
	k = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 16
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ad + (k - ae)
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H != 0 {
		k = H
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = af
	q = p
n:
	if v != 0 {
		goto o
	}
	e = q
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto p
	}
	f = e
	r = I
q:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if S == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	x = ai
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	if f != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		z = x
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)+4))
	if uint32(y) < uint32(s+16) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(aj) < uint32(y) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = y
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = ak
d:
	if z != 0 {
		goto f
	}
v:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if j != 0 {
		goto w
	}
x:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613298
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	z = R
	goto d
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	if e == P {
		goto b
	}
	if e != 0 {
		goto y
	}
z:
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto A
	}
	K = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	if h == 0 {
		goto a
	}
	if h != 0 {
		goto B
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O != 0 {
		f = N
		r = O
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	goto b
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613298
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	G = B
	p = C
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	F = D
	o = l
	goto j
l:
	v = G
	q = 0
	goto n
A:
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	if g == 0 {
		goto a
	}
	if g != 0 {
		goto C
	}
D:
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if J != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn2133(m, J)
	a = m.M
	b = m.StepsLeft
	goto F
B:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if L != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	m.StepsLeft = b - 1
	Fn2133(m, L)
	a = m.M
	b = m.StepsLeft
	goto H
y:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if Q != 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto z
I:
	m.StepsLeft = b - 1
	Fn2133(m, Q)
	a = m.M
	b = m.StepsLeft
	goto J
r:
	x = 0
	goto s
t:
	if f != 0 {
		goto K
	}
L:
	goto u
K:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if T != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn2133(m, T)
	a = m.M
	b = m.StepsLeft
	goto N
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	if i != 0 {
		goto O
	}
	X = V
P:
	if X == 0 {
		goto Q
	}
R:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am + (d - an)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if d != 0 {
		goto S
	}
T:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao != 0 {
		goto f
	}
	goto v
O:
	if i != 0 {
		goto U
	}
V:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = al
	goto P
U:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if W != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn2133(m, W)
	a = m.M
	b = m.StepsLeft
	goto X
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if Y != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto T
Y:
	m.StepsLeft = b - 1
	Fn2133(m, Y)
	a = m.M
	b = m.StepsLeft
	goto Z
w:
	if j != 0 {
		goto aa
	}
ab:
	goto x
aa:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 16
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if Z != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2133(m, Z)
	a = m.M
	b = m.StepsLeft
	goto ad
}
func Fn2633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, K, f, a7, d, k, af, a8, a9, r, L, ba, bb, bc, N, ag int32
	var l, bd, be, bf, ah, ai, bg, bh, bi, aj, ak, bj, al, O, am, bk int32
	var P, an, bl, bm, bn, Q, e, ao, bo, bp, bq, ap, br, bs, aq, ar int32
	var bt, bu, bv, g, s, bw, bx, R, by, bz, c, n, as, h, bA, t int32
	var u, at, au, bB, o, p, bC, v, w, bD, bE, av, bF, x, bG, bH int32
	var bI, bJ, bK, bL, y, bM, bN, bO, bP, bQ, z, A, bR, aw, bS, ax int32
	var bT, ay, bU, S, az, T, bV, q, aA, U, aB, B, aC, V, W, aD int32
	var aE, aF, aG, bW, aH, aI, aJ, aK, X, Y, Z, aL, bX, aM, aN, aO int32
	var C, aa, bY, D, ab, ac, bZ, b0, aP, aQ, aR, b1, aS, aT, aU, aV int32
	var ad, b2, aW, b3, b4, i, aX, b5, aY, b6, b7, aZ, b8, b9, a0, ca int32
	var cb, cc, cd, ce, E, F, cf, cg, G, ch, ci, cj, ck, cl, cm, H int32
	var cn, co, cp, cq, cr, I, J, cs, ct, j, a1, cu, a2, cv, cw, a3 int32
	var cx, a4, cy, cz, cA, ae int32
	var a5 int64
	a6 = m.G0
	K = a6 - 48
	m.G0 = K
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = m.G0
	d = a7 - 16
	m.G0 = d
	k = 1
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+5)))
	if a8&k != 0 {
		g = k
		goto b
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(af)+33)))
	if a9&64 != 0 {
		g = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r == 0 {
		g = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if L == 0 {
		g = k
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if ba == l1 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	al = L << 2
	O = bj
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn3157(m, f, am, l0, d+6)
	a = m.M
	b = m.StepsLeft
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if bk == 1 {
		goto r
	}
s:
	aq = 4
	ar = al - aq
	if ar != 0 {
		al = ar
		O = O + aq
		goto q
	}
	g = 1
b:
	m.G0 = d + 16
	if g == 0 {
		ae = 0
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if l1 != bw {
		goto t
	}
	R = 1
u:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+160))
	c = K + 12
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+392)))
	if as != 0 {
		goto v
	}
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(bE)
	av = n + 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av + bF<<4
w:
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(R)
	if R != 0 {
		goto c
	}
	x = base.B2i32(as == 0)
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x&1 != 0 {
		goto x
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bI == 0 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ == bK {
		goto c
	}
z:
	m.StepsLeft = b - 1
	bL = Fn2621(m, c)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if y == 1 {
		goto A
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bN == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = bO + 16
	A = bP + 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if uint32(bQ) <= uint32(z) {
		x = y
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bR) <= 1 {
		z = z + 16
		A = A + 4
		goto C
	}
	x = y
	goto f
e:
	m.G0 = K + 48
	m.StepsLeft = b
	return ae
g:
	g = 0
	goto b
p:
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	N = bc
	ag = L << 2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn3157(m, f, l, l0, d+7)
	a = m.M
	b = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if bd == 1 {
		goto E
	}
F:
	aj = 4
	ak = ag - aj
	if ak != 0 {
		N = N + aj
		ag = ak
		goto D
	}
	g = 1
	goto b
E:
	be = *(*int32)(unsafe.Add(a, uint32(l)+60))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l)+68)))
	if bf&6144 != 0 {
		goto G
	}
	ah = be
H:
	ai = 14
	m.StepsLeft = b - 1
	bg = Fn3158(m, f, ah, l0, ai, -1, d+ai, d+8)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto g
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l)+88)))
	bi = bh | 4
	*(*uint16)(unsafe.Add(a, uint32(l)+88)) = uint16(bi)
	goto F
G:
	ah = 0
	goto H
I:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(bu)+73)) = uint8(bv)
	goto g
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if an == 0 {
		goto J
	}
	e = an
K:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao == bo {
		goto L
	}
	ap = ao
M:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(br+ap<<2))) = am
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bs + 1
	goto s
J:
	bl = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	Q = Fn3154(m, bl+560, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = Q
	if Q == 0 {
		goto g
	}
	e = Q
	goto K
L:
	m.StepsLeft = b - 1
	bp = Fn3155(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = bq
	goto M
t:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+92)))
	R = base.B2i32(s+60 == l1) & base.B2i32(bx != 0)
	goto u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aw == 0 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ax == bT {
		goto l
	}
	S = 0
	az = ax
O:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bV == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if S != 0 {
		goto P
	}
	aA = az
Q:
	U = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = U * -1640531527
	if uint32(aB) <= 1 {
		goto R
	}
	B = aB & -2
S:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	V = int32(uint32(B) >> (uint(aC) % 32))
	W = *(*int32)(unsafe.Add(a, uint32(q+V<<2)))
	if W == 0 {
		goto a
	}
	aD = 32 - aC
	if q != 0 {
		goto T
	}
	aE = 0
U:
	aF = q + aE<<2
	if B == W&-2 {
		goto V
	}
W:
	aH = -1
	aI = int32(int64(aH<<(uint(aD)%32)) ^ int64(aH))
	aJ = aI & (V + 1)
	aK = *(*int32)(unsafe.Add(a, uint32(q+aJ<<2)))
	if aK == 0 {
		goto a
	}
	X = 2
	Y = aJ
	Z = aK
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == Z&-2 {
		goto Y
	}
Z:
	aM = (X + Y) & aI
	aN = *(*int32)(unsafe.Add(a, uint32(q+aM<<2)))
	if aN != 0 {
		X = X + 1
		Y = aM
		Z = aN
		goto X
	}
a:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if a0 == 1 {
		goto aa
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cb == 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = cc + 16
	F = cd + 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if uint32(ce) <= uint32(E) {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cf) < 2 {
		E = E + 16
		F = F + 4
		goto ab
	}
m:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if cg != 0 {
		goto d
	}
	G = a0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G&1 != 0 {
		goto ac
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cj == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ck == cl {
		goto d
	}
ad:
	m.StepsLeft = b - 1
	cm = Fn2621(m, c)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if H == 1 {
		goto ae
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if co == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = cp + 16
	J = cq + 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if uint32(cr) <= uint32(I) {
		G = H
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cs) <= 1 {
		I = I + 16
		J = J + 4
		goto af
	}
	G = H
	goto i
v:
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if h != 0 {
		goto ag
	}
	t = 0
ah:
	u = h + t<<2
	at = u + t<<4
	au = 0
	if h == au {
		v = au
		w = u
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < uint32(bB) {
		goto ai
	}
	o = t<<2 + h + 16
	p = h + 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(at) <= uint32(o) {
		v = p
		w = o
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bC) < 2 {
		o = o + 16
		p = p + 4
		goto aj
	}
	v = p
	w = o
j:
	*(*int64)(unsafe.Add(a, uint32(c)+17)) = 0
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+25)) = 0
	goto w
ag:
	t = int32(1) << (uint(32-bA) % 32)
	goto ah
ai:
	v = h
	w = u
	goto j
c:
	goto k
B:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto ak
x:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bG != bH {
		goto z
	}
	goto c
A:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bM + 16
	x = y
	goto f
n:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+73)) = uint8(cA)
	ae = 0
	goto e
al:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a1 == cu {
		goto am
	}
	a3 = a1
an:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(cx+a3<<2))) = 0
	a4 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cy + a4
	ae = a4
	goto e
l:
	goto al
ao:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay == bU {
		goto l
	}
	S = ay
	az = 0
	goto O
N:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bS != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aA = S
	goto Q
R:
	B = -2
	goto S
T:
	aE = int32(1) << (uint(aD) % 32)
	goto U
o:
	if uint32(aO) < 2 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aa == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = bY + aa<<3 - 8
	ab = aa - 1
	ac = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if uint32(by) <= uint32(bZ) {
		goto aq
	}
	aR = ac
ar:
	if aR&1 == 0 {
		goto a
	}
	if aw == 0 {
		goto as
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = aS
	aV = aS
	ad = 0
at:
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+13)) = uint8(b2)
	if ad != 0 {
		goto au
	}
	aW = aV
av:
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aX == b5 {
		goto aw
	}
	aZ = aX
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b8+aZ<<2))) = b3
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b9 + 1
	goto a
V:
	aG = aF + V*84
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if U == bW {
		aO = W
		C = aG
		goto o
	}
	goto W
Y:
	aL = aF + Y*84
	bX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if U == bX {
		aO = Z
		C = aL
		goto o
	}
	goto Z
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ab
	aP = base.B2i32(uint32(bz) < uint32(b0)) | ac
	aQ = ab - 1
	if aQ != -1 {
		D = D - 8
		ab = aQ
		ac = aP
		goto ap
	}
	aR = aP
	goto ar
ay:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = aT
	aV = 0
	ad = aT
	goto at
as:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if b1 != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aW = ad
	goto av
aw:
	aY = 3
	m.StepsLeft = b - 1
	b6 = Fn11094(m, i, 2, aY, aY, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aZ = b7
	goto ax
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ca + 16
	goto m
d:
	goto k
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ch != ci {
		goto ad
	}
	goto d
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cn + 16
	G = H
	goto i
am:
	a2 = 3
	m.StepsLeft = b - 1
	cv = Fn11094(m, j, 2, a2, a2, 32, 128, 268435455)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = cw
	goto an
}
func Fn2954(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, h, g, x, y, c, e, z, f, A, B, C, D, E, F, G int32
	var H, I, i, o, J, K, L, N, j, k, O, P, Q, R, p, S int32
	var q, T, r, U, V, W, s, X, Y, Z, t, aa, u, v, ab, ah int32
	var ac, w, ad, l int32
	var ae, af, d, ag, ai, aj int64
	n = 2
	if 1073741824 < uint32(l1) {
		l = n
		goto a
	}
	ae = base.I64_extend_i32_u(l1) * 20
	if base.I32_wrap_i64(int64(uint64(ae)>>32)) != 0 {
		l = n
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = Fn1061(m, base.I32_wrap_i64(ae))
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		l = n
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = l1 & 7
	y = g + l1<<2
	if uint32(l1) < 8 {
		goto c
	}
	c = y
	e = g
	z = l1 & 2147483640
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(e+4))) = f
	A = 24
	*(*int64)(unsafe.Add(a, uint32(c+A))) = d
	B = 16
	*(*int64)(unsafe.Add(a, uint32(c+B))) = d
	C = 8
	*(*int32)(unsafe.Add(a, uint32(e+C))) = f
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c+D))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(e+B))) = f
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int32)(unsafe.Add(a, uint32(e+20))) = f
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int32)(unsafe.Add(a, uint32(e+A))) = f
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = f
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	E = e + D
	F = c + 128
	G = z - C
	if G != 0 {
		c = F
		e = E
		z = G
		goto d
	}
	if x == 0 {
		goto b
	}
	H = F
	I = E
e:
	i = H
	o = I
	J = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(i))) = ag
	K = J - 1
	if K != 0 {
		i = i + 16
		o = o + 4
		J = K
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	L = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(L) | af&-256 + 256
	if h != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	l = 1
a:
	m.StepsLeft = b
	return l
c:
	H = y
	I = g
	goto e
g:
	L = 32
	goto h
i:
	N = int32(1) << (uint(32-base.I32_wrap_i64(af)&255) % 32)
	j = h
	k = h + N<<2
	O = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(P) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ad = O + 1
	if N != ad {
		j = j + 4
		k = k + 16
		O = ad
		goto k
	}
	goto j
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = 32 - Q
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = P & -2
	q = int32(uint32(S) >> (uint(Q) % 32))
	T = 2
	r = p + q<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(U) < uint32(T) {
		goto n
	}
	W = -1
	s = 1
	X = r
	Y = q
	Z = U
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | t
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = (s + Y) & int32(int64(W<<(uint(R)%32))^int64(W))
	v = aa + u<<2
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ab) {
		s = s + t
		X = v
		Y = u
		Z = ab
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ac = v
	w = aa + int32(1)<<(uint(32-ah)%32)<<2 + u<<4
p:
	*(*int32)(unsafe.Add(a, uint32(ac))) = S
	ai = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aj
	goto m
n:
	if p != 0 {
		goto q
	}
	V = 0
r:
	ac = r
	w = p + V<<2 + q<<4
	goto p
q:
	V = int32(1) << (uint(R) % 32)
	goto r
}
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, al, h, F, c, G, am, an, ao, ap, aq, H, w, ar, as int32
	var at, au, x, I, J, K, av, y, k, aw, ax, z, ay, A, l, n int32
	var L, N, az, o, O, P, B, p, Q, R, S, e, q, T, U, aA int32
	var aB, aC, aD, aE, aF, V, aG, aH, W, aI, aJ, C, r, f, s, X int32
	var Y, aK, aL, aM, aN, aO, aP, Z, aQ, aR, aa, aS, aT, i, ab, ac int32
	var aU, t, ad, ae, D, u, af, ag, E, ah, aV, ai, aW, aX, aY, aj int32
	var aZ, v, ak, a0, g int32
	j = l2
	d = 0
	al = m.G0
	h = al - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = -1
	F = h + 12
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = c + 5
	if G < d {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(ao-c) <= 4 {
		goto h
	}
	H = G
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H
	w = j << 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))))
	if ar&1 != 0 {
		goto j
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(at+c))) = uint8(j)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(F)))
	if x != -1 {
		goto l
	}
	J = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c+au)+1)) = J
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	K = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[11]))))
	if 0 <= K {
		k = K
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(av+c)+1)))
	if uint32(j-131) < 3 {
		goto n
	}
	if j == 227 {
		k = y
		goto c
	}
	k = y + 2
c:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[12]))))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	z = aw + (ax - k)
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = z
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(ay) < uint32(z) {
		goto o
	}
p:
	A = 1
d:
	if A == 0 {
		g = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == -1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = n - l
	N = 0
	if base.B2i32(L < n)^base.B2i32(N < l) == N {
		goto q
	}
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
g:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+74)) = uint8(an)
	A = 0
	goto d
h:
	m.StepsLeft = b - 1
	ap = Fn2959(m, l1+12, 5)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		H = aq + 5
		goto i
	}
	A = 0
	goto d
j:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	*(*int32)(unsafe.Add(a, uint32(l1)+300)) = as + 1
	goto k
n:
	k = y + 3
	goto c
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	I = x - c
	if base.B2i32(I < x) != base.B2i32(0 < c) {
		goto r
	}
	J = I
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = z
	goto p
e:
	S = l1 + 12
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if q != -1 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = e
	U = e + 5
	if U < 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aD-e) <= 4 {
		goto v
	}
	V = U
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = 151
	*(*uint8)(unsafe.Add(a, uint32(aG+e))) = uint8(aH)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(aI) < uint32(W) {
		goto x
	}
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aJ+e)+1)) = aC
	C = e
z:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == -1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if s != -1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = f
	Y = f + 5
	if Y < 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+300))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(aN-f) <= 4 {
		goto D
	}
	Z = Y
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Z
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = 151
	*(*uint8)(unsafe.Add(a, uint32(aQ+f))) = uint8(aR)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if uint32(aS) < uint32(aa) {
		goto F
	}
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aT+f)+1)) = aM
	i = f
H:
	ab = i - r
	ac = 0
	if base.B2i32(ab < i)^base.B2i32(ac < r) == ac {
		goto I
	}
J:
	goto b
q:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = l
	O = L
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = o + (az + 1)
	B = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if B == 0 {
		goto e
	}
	p = o + B
	if base.B2i32(B < 0) != base.B2i32(p < o) {
		goto b
	}
	Q = n - p
	R = 0
	if base.B2i32(Q < n)^base.B2i32(R < p) == R {
		o = p
		O = Q
		goto K
	}
	goto b
s:
	T = q + 5
	if T < q {
		goto b
	}
	if e == T {
		C = q
		goto z
	}
	goto t
u:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+74)) = uint8(aB)
	g = d
	goto a
v:
	m.StepsLeft = b - 1
	aE = Fn11124(m, S, 5, 128)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		g = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = aF + 5
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = W
	goto y
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ah = C - E
	if base.B2i32(0 < E) != base.B2i32(ah < C) {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if ai == aW {
		goto L
	}
	aj = ai
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	v = aZ + aj<<4
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(v))) = l3
	ak = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	*(*int32)(unsafe.Add(a, uint32(l1)+196)) = a0 + ak
	g = ak
	goto a
A:
	X = s + 5
	if X < s {
		goto b
	}
	if f == X {
		i = s
		goto H
	}
	goto B
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+74)) = uint8(aL)
	g = d
	goto a
D:
	m.StepsLeft = b - 1
	aO = Fn11124(m, S, 5, 128)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		g = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = aP + 5
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+180)) = aa
	goto G
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = r
	ad = ab
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = t + (aU + 1)
	D = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	if D == 0 {
		goto f
	}
	u = t + D
	if base.B2i32(D < 0) != base.B2i32(u < t) {
		goto b
	}
	af = i - u
	ag = 0
	if base.B2i32(af < i)^base.B2i32(ag < u) == ag {
		t = u
		ad = af
		goto N
	}
	goto J
L:
	m.StepsLeft = b - 1
	aX = Fn11042(m, l1+188, 1, 4, 15, 5, 67108863, 16, 3)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		g = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	aj = aY
	goto M
}
func Fn3059(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, e, f, q, c, N, O, P, r, Q, R, S, g, T, h int32
	var s, U, V, W, t, X, u, i, Y, v, Z, j, w, aa, ab, ac int32
	var x, ad, y, ae, z, af, k, A, ag, ah, ai, B, aj, C, ak, D int32
	var al, d, E, am, an, ao, F, ap, aq, l, ar, as, at, G, au, n int32
	var av, o, H, aw, ax, ay, az, I, J, aA, aB, p, aC, aD, aE int32
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn3011(m, l0, 198, 536870974)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto a
	}
	e = 2
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = f + 1
	if q < 0 {
		goto b
	}
	c = l0 + 12
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == N {
		goto f
	}
	r = q
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+f))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	g = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = g
	T = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(T) < uint32(g) {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = h + 2
	if s < 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(U-h) <= 1 {
		goto j
	}
	t = s
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = X + h
	i = e + 1
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(i)
	Y = 232
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(Y)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Z) < uint32(v) {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = j + 2
	if w < 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aa-j) <= 1 {
		goto n
	}
	x = w
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = ad + j
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(i)
	ae = 232
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ae)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(af) < uint32(z) {
		goto p
	}
q:
	if l1 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = k + 2
	if A < 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ag-k) <= 1 {
		goto r
	}
	B = A
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = aj + k
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(i)
	ak = 232
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ak)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(D) <= uint32(al) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = D
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = d + 3
	if E < 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(am-d) <= 2 {
		goto t
	}
	F = E
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = ap + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = aq + d
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(e)
	as = 121
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d+G)+1)))
	n = at + (au ^ -1)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = n
	av = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(av) < uint32(n) {
		goto v
	}
w:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = o + 1
	if H < 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == aw {
		goto x
	}
	I = G
	J = H
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	aA = 226
	*(*uint8)(unsafe.Add(a, uint32(I+o))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	p = aB - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = p
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aC) < uint32(p) {
		goto z
	}
A:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	K = Fn3011(m, l0, 198, 536870973)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto a
	}
	e = 3
	goto e
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+74)) = uint8(aE)
	goto a
f:
	m.StepsLeft = b - 1
	O = Fn11124(m, c, 1, 128)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = P + 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = g
	goto i
j:
	m.StepsLeft = b - 1
	V = Fn11124(m, c, 2, 128)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = W + 2
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = v
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn11124(m, c, 2, 128)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = ac + 2
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = z
	goto q
r:
	m.StepsLeft = b - 1
	ah = Fn11124(m, c, 2, 128)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = ai + 2
	goto s
t:
	m.StepsLeft = b - 1
	an = Fn11124(m, c, 3, 128)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = ao + 3
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = n
	goto w
x:
	m.StepsLeft = b - 1
	ax = Fn11124(m, c, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = az
	J = ay + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = p
	goto A
}
func Fn3479(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, e, h, i, j, k, l, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, c, n, D, E int32
	var d int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(b)+992))
	g = *(*int32)(unsafe.Add(a, uint32(b)+968))
	e = *(*int32)(unsafe.Add(a, uint32(b)+964))
	h = *(*int32)(unsafe.Add(a, uint32(b)+976))
	i = *(*int32)(unsafe.Add(a, uint32(b)+972))
	j = *(*int32)(unsafe.Add(a, uint32(b)+988))
	k = *(*int32)(unsafe.Add(a, uint32(b)+984))
	l = *(*int32)(unsafe.Add(a, uint32(b)+980))
	if f|(g|e|(h|i)|(j|(k|l))) != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = o | e
		p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
		q = *(*int32)(unsafe.Add(a, uint32(b)+968))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = p | q
		r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
		s = *(*int32)(unsafe.Add(a, uint32(b)+972))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = r | s
		t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
		u = *(*int32)(unsafe.Add(a, uint32(b)+976))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = t | u
		v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
		w = *(*int32)(unsafe.Add(a, uint32(b)+980))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = v | w
		x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
		y = *(*int32)(unsafe.Add(a, uint32(b)+984))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = x | y
		z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
		A = *(*int32)(unsafe.Add(a, uint32(b)+988))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = z | A
		B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
		C = *(*int32)(unsafe.Add(a, uint32(b)+992))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = B | C
		c = b + 964
		d = 0
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		n = base.I32_popcnt(f) + (base.I32_popcnt(j) + (base.I32_popcnt(k) + (base.I32_popcnt(l) + (base.I32_popcnt(h) + (base.I32_popcnt(i) + (base.I32_popcnt(g) + base.I32_popcnt(e)))))))
		D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + D
		E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E + n
	} else {
	}
	return
}
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, am, E, F, w, G, n, an, ao, H, I, x, J, o, g, ap int32
	var aq, K, p, L, ar, as, N, O, at, au, av, aw, P, f, ax, y int32
	var Q, z, q, ay, h, i, az, r, j, R, s, e, S, T, aA, U int32
	var V, W, aB, aC, X, aD, aE, Y, aF, Z, aa, aG, A, t, aH, aI int32
	var aJ, u, k, aK, ab, ac, aL, v, aM, aN, B, C, D, aO, c, ad int32
	var ae, aP, aQ, af, ag, aR, aS, ah, d, ai, aj, aT, aU, ak, aV, aW int32
	var al int32
	_, _, _, _ = am, aJ, aN, aW
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+4020)), base.Ui32(int32(1))))
	E = *(*int32)(unsafe.Add(a, uint32(l)+944))
	F = E << 2
	w = *(*int32)(unsafe.Add(a, uint32(l)+940))
	if E == 0 {
		x = w
		goto e
	}
	G = F
	n = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if ao != 1 {
		x = n
		goto e
	}
	H = 4
	I = G - H
	if I != 0 {
		G = I
		n = n + H
		goto h
	}
f:
	aN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l)+4020)), base.Ui32(int32(1))))
	if l2 != 2 {
		goto i
	}
j:
	m.StepsLeft = b
	return
e:
	J = F + w
	if x == J {
		goto f
	}
	o = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ap|aq != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+1752))
	p = K
	L = K
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+1756))
	if uint32(p) < uint32(L+ar<<2) {
		goto m
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if at == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if int32(1)<<(uint(aw)%32)&12 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(P)+1912))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1904)))
	if f != 0 {
		goto p
	}
	y = 0
q:
	Q = y << 2
	z = f + Q
	q = z + y<<3
	if f == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(ay) {
		r = f
		j = z
		goto c
	}
	h = Q + f + 8
	i = f + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(h) {
		r = i
		j = h
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(az) < 2 {
		h = h + 8
		i = i + 4
		goto s
	}
	r = i
	j = h
c:
	if j == q {
		goto a
	}
	R = r
	s = j
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)+4))
	S = 1
	switch l2 {
	case 0:
		A = S
		goto d
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8597675
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ac = 0
	aL = m.G0
	v = aL - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	m.StepsLeft = b - 1
	aM = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aM
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto x
a:
	ab = o + 4
	if J != ab {
		o = ab
		goto k
	}
	goto f
m:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn6437(m, as, l1, l2)
	a = m.M
	b = m.StepsLeft
	N = p + 4
	O = *(*int32)(unsafe.Add(a, uint32(g)+1752))
	if uint32(O) <= uint32(N) {
		p = N
		L = O
		goto l
	}
	goto n
p:
	y = int32(1) << (uint(32-ax) % 32)
	goto q
r:
	r = 0
	j = z
	goto c
b:
	if t != 0 {
		goto y
	}
z:
	u = R + 4
	k = s + 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(k) {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aK) < 2 {
		u = u + 4
		k = k + 8
		goto A
	}
B:
	if k != q {
		R = u
		s = k
		goto t
	}
	goto a
d:
	t = A
	goto b
C:
	Z = 1
	aa = Y&131071 + Z
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(aa)>>3)&32764-256)))))
	A = int32(uint32(aG)>>(uint(aa)%32)) & Z
	goto d
w:
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e&-1048576|int32(uint32(e)>>6)&16380-192)))))
	t = int32(uint32(aF)>>(uint(int32(uint32(e)>>3))%32)) & 1
	goto b
v:
	X = e&-1048576 | 64
	aD = 0
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(e)>>6)&16380-256)))))
	Y = int32(uint32(e) >> 3)
	if int32(uint32(aE)>>(uint(Y)%32))&1 == aD {
		goto C
	}
	t = 0
	goto b
u:
	T = e&-1048576 | 64
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(e)>>6)&16380-256)))))
	U = int32(uint32(e) >> 3)
	if int32(uint32(aA)>>(uint(U)%32))&1 != 0 {
		A = S
		goto d
	}
	V = 1
	W = U&131071 + V
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(W)>>3)&32764-256)))))
	t = base.B2i32(int32(uint32(aC)>>(uint(W)%32))&V == aB)
	goto b
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, l1, s, 8479317)
	a = m.M
	b = m.StepsLeft
	goto z
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+692))
	D = B + 692
	if C == D {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4092))
	if aO != 6 {
		goto D
	}
	d = C
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if aj&1 != 0 {
		goto F
	}
	ak = aj
G:
	aV = *(*int32)(unsafe.Add(a, uint32(ak&-1048576)+32))
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+8))))
	m.StepsLeft = b - 1
	Fn2513(m, d+232, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2514(m, d+496, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2515(m, d+584, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2516(m, d+320, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2517(m, d+408, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2518(m, d+672, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2517(m, d+760, l1)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != D {
		d = al
		goto E
	}
g:
	goto j
D:
	c = C
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if ae&1 != 0 {
		goto I
	}
	af = ae
J:
	ag = *(*int32)(unsafe.Add(a, uint32(af&-1048576)+32))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if aR|aS == 0 {
		goto K
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != D {
		c = ah
		goto H
	}
	goto g
I:
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP&-8)))
	af = aQ
	goto J
K:
	m.StepsLeft = b - 1
	Fn2513(m, c+232, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2514(m, c+496, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2515(m, c+584, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2516(m, c+320, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2517(m, c+408, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2518(m, c+672, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2517(m, c+760, l1)
	a = m.M
	b = m.StepsLeft
	goto L
F:
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	aU = *(*int32)(unsafe.Add(a, uint32(aT&-8)))
	ak = aU
	goto G
}
func Fn3844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, n, s, o, i, p, E, F, c, d, G, f, t, H, I, J int32
	var K, L, N, O, P, u, v, Q, R, S, j, e, T, U, q, V int32
	var W, w, X, x, Y, y, Z, aa, ab, ac, ad, z, ae, A, af, B int32
	var C, ag, as, ah, D, at, ai, au, av, k, aj, aw, ak, al, h, l int32
	var ax, ay, am, az, aA, aB, an, aC, aD, aE, aF, aG, aH, aI, aJ, ao int32
	var r int32
	var ap, aq, g int64
	ar = m.G0
	n = ar - 16
	m.G0 = n
	s = 2
	if 1073741824 < uint32(l1) {
		r = s
		goto b
	}
	ap = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(ap)>>32)) != 0 {
		r = s
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = Fn1061(m, base.I32_wrap_i64(ap))
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		r = s
		goto b
	}
	if o != 0 {
		goto e
	}
	p = 0
f:
	if l1 == 0 {
		goto c
	}
	E = l1 & 7
	F = i + l1<<2
	if uint32(l1) < 8 {
		goto g
	}
	c = i
	d = F
	G = l1 & 2147483640
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	t = 8
	*(*int64)(unsafe.Add(a, uint32(d+t))) = g
	*(*int32)(unsafe.Add(a, uint32(c+t))) = f
	H = 16
	*(*int64)(unsafe.Add(a, uint32(d+H))) = g
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	I = 24
	*(*int64)(unsafe.Add(a, uint32(d+I))) = g
	*(*int32)(unsafe.Add(a, uint32(c+H))) = f
	J = 32
	*(*int64)(unsafe.Add(a, uint32(d+J))) = g
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
	*(*int64)(unsafe.Add(a, uint32(d+40))) = g
	*(*int32)(unsafe.Add(a, uint32(c+I))) = f
	*(*int64)(unsafe.Add(a, uint32(d+48))) = g
	*(*int32)(unsafe.Add(a, uint32(c+28))) = f
	*(*int64)(unsafe.Add(a, uint32(d+56))) = g
	K = c + J
	L = d - -64
	N = G - t
	if N != 0 {
		c = K
		d = L
		G = N
		goto h
	}
	if E == 0 {
		goto c
	}
	O = K
	P = L
i:
	u = O
	v = P
	Q = E
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	R = Q - 1
	if R != 0 {
		u = u + 4
		v = v + 8
		Q = R
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto k
	}
	S = base.I32_clz(l1 - 1)
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(S) | aq&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l0
	if p != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	r = 1
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return r
e:
	p = int32(1) << (uint(32-base.I32_wrap_i64(aq)&255) % 32)
	goto f
g:
	O = i
	P = F
	goto i
k:
	S = 32
	goto l
m:
	j = o
	e = o + p<<2
	T = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(U) < 2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(n+12)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	W = 32 - V
	w = *(*int32)(unsafe.Add(a, uint32(q)+8))
	X = U & -2
	x = int32(uint32(X) >> (uint(V) % 32))
	Y = 2
	y = w + x<<(uint(Y)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(Z) < uint32(Y) {
		goto p
	}
	ab = -1
	ac = y
	ad = Z
	z = 1
	ae = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad | A
	af = *(*int32)(unsafe.Add(a, uint32(q)+8))
	B = (z + ae) & int32(int64(ab<<(uint(W)%32))^int64(ab))
	C = af + B<<2
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(A) < uint32(ag) {
		ac = C
		ad = ag
		z = z + A
		ae = B
		goto q
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ah = C
	D = af + int32(1)<<(uint(32-as)%32)<<2 + B<<3
r:
	*(*int32)(unsafe.Add(a, uint32(ah))) = X
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(av) < 2 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	if k != 0 {
		goto s
	}
t:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto a
	}
	l = h & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if ax == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h-8)))
	am = ay & -4
v:
	az = *(*int32)(unsafe.Add(a, uint32(am)))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)+8))))
	if aA == 0 {
		goto a
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if aC == 1 {
		goto w
	}
d:
	aH = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, h, aJ)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ao = T + 1
	if ao != p {
		j = j + 4
		e = e + 8
		T = ao
		goto o
	}
	goto n
p:
	if w != 0 {
		goto x
	}
	aa = 0
y:
	ah = y
	D = w + aa<<2 + x<<3
	goto r
x:
	aa = int32(1) << (uint(W) % 32)
	goto y
s:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aj != 0 {
		goto z
	}
A:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ak != 16 {
		goto B
	}
C:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al != 16 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto t
z:
	m.StepsLeft = b - 1
	aw = Fn3870(m, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto E
u:
	am = l + 32
	goto v
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto a
	}
	goto d
	goto d
}
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, F, c, G, H, I, h, J, K, L, N, i, O, j int32
	var P, k, l, n, Q, o, R, S, d, T, U, V, p, W, X, Y int32
	var Z, q, aa, r, ab, s, t, u, ac, v, ad, ae, e, af, ag, ah int32
	var w, ai, aj, ak, al, x, am, y, an, z, A, B, C, ao, f, ap int32
	m.StepsLeft = b - 1
	Fn3971(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if D != 0 {
		goto f
	}
g:
	C = 0
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b - 1
	ap = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ap
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(G) <= uint32(F) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if c != 4 {
		goto h
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	K = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = N
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i != 4 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	O = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	j = O << 2
	if j != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = I
	l = 4
	if c == l {
		goto m
	}
	n = c
n:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = n
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if Q == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(T) <= uint32(S) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d != 4 {
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Z
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 4 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	r = aa << 2
	if r != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V
	t = 4
	if d == t {
		goto t
	}
	u = d
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(af) <= uint32(ae) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 4 {
		goto v
	}
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 4 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = am << 2
	if y != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	A = 4
	if e == A {
		goto A
	}
	B = e
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
b:
	m.StepsLeft = b
	return
a:
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 4
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto c
k:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	base.MemoryCopy(m, int32(4), P, j)
	goto l
m:
	n = l
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto d
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	base.MemoryCopy(m, int32(4), ab, r)
	goto s
t:
	u = t
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto e
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, int32(4), an, y)
	goto z
A:
	B = A
	goto B
}
func Fn4063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, X, Y, f, Z, c, i, n, w, aa, x, y, ab, z, ac int32
	var o, ad, A, ae, af, ag, ah, ai, aj, p, j, ak, q, al, B, am int32
	var C, an, ao, ap, aq, ar, as, D, h, E, at, g, au, d, k, r int32
	var F, av, G, H, aw, I, ax, s, ay, J, az, aA, aB, aC, aD, aE int32
	var t, l, aF, u, aG, K, aH, L, N, aI, aJ, aK, O, P, Q, R int32
	var S, T, U, V, aL, W, aM int32
	e = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if X <= 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	i = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = n
	w = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(w) <= uint32(n) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(e) <= uint32(aa) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if A&3 == 0 {
		goto h
	}
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	B = p | al&4
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(B)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	C = (p|am)&8 | B&-9
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(C)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	ao = C&239 | (p|an)&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+19)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if as < 2 {
		goto a
	}
	D = j
	h = 8
	E = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	g = *(*int32)(unsafe.Add(a, uint32(at+h)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(au)+24))
	k = *(*int32)(unsafe.Add(a, uint32(d)+104))
	r = k + 1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = r
	F = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if uint32(F) <= uint32(r) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if uint32(e) <= uint32(av) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if J&3 == 0 {
		goto l
	}
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aE != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(aF+h)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	K = t | aG&4
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(K)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	L = 8
	N = (t|aH)&L | K&-9
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(N)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	aJ = N&239 | (t|aI)&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(aK+h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+20)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+19)))
	R = int32(uint32(Q) >> (uint(L) % 32))
	if uint32(P) < uint32(R) {
		goto n
	}
	S = R
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(O)+19)))
	U = Q & 255
	if uint32(T) < uint32(U) {
		goto p
	}
	V = U
q:
	aL = S<<8 | V
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(aL)
	W = E + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if W < aM {
		D = l
		h = h + 8
		E = W
		goto j
	}
a:
	m.G0 = e
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	m.G0 = e
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if x != 0 {
		goto r
	}
s:
	o = 1
e:
	if uint32(w) <= uint32(n) {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+92+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	if uint32(e) <= uint32(ad) {
		goto b
	}
	goto g
r:
	y = 2
	ab = *(*int32)(unsafe.Add(a, uint32(c)+112))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+568))
	if z == 0 {
		o = y
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+296))
	if ac != z {
		o = y
		goto e
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	goto b
h:
	ae = A | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, f, l0)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	ai = ah&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(ai)
	goto i
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if G != 0 {
		goto u
	}
v:
	s = 1
f:
	if uint32(F) <= uint32(r) {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+92+s<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
	if uint32(e) <= uint32(ay) {
		goto b
	}
	goto k
u:
	H = 2
	aw = *(*int32)(unsafe.Add(a, uint32(d)+112))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+568))
	if I == 0 {
		s = H
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(G)+296))
	if ax != I {
		s = H
		goto f
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = k
	goto b
l:
	az = J | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, g, l0)
	a = m.M
	b = m.StepsLeft
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	aD = aC&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aD)
	goto m
n:
	S = P
	goto o
p:
	V = T
	goto q
}
func Fn4115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bL, c, f, aR, aS, k, aT, aU, aV, ac, F, v, bM, bN, aW, bO int32
	var B, G, bP, H, d, bQ, h, I, ad, bR, bS, p, ae, bT, C, bU int32
	var bV, aX, l, bW, bX, z, af, J, bY, bZ, aY, aZ, n, ag, b0, D int32
	var b1, b2, a0, o, b3, b4, A, ah, K, b5, b6, a1, b7, e, b8, L int32
	var g, N, ai, O, a2, aj, b9, E, a3, a4, ca, i, a5, a6, a7, ak int32
	var P, q, cb, cc, a8, cd, a9, ce, cf, ba, cg, al, ch, ci, cj, ck int32
	var am, cl, cm, cn, co, cp, cq, cr, bb, cs, ct, cu, cv, cw, an, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, bc, bd, Q, cH, cI, R, ao int32
	var ap, aq, cJ, cK, ar, w, cL, as, at, cM, be, cN, cO, cP, cQ, au int32
	var cR, bf, cS, bg, bh, cT, r, S, bi, av, bj, bk, cU, cV, aw, cW int32
	var cX, bl, cY, bm, cZ, s, T, bn, ax, bo, bp, c0, c1, ay, c2, c3 int32
	var az, aA, bq, br, U, c4, c5, V, aB, aC, aD, c6, c7, aE, x, c8 int32
	var aF, aG, c9, bs, da, db, dc, dd, bt, de, df, dg, bu, bv, W, dh int32
	var di, X, aH, aI, aJ, dj, dk, aK, y, dl, aL, aM, dm, bw, dn, do int32
	var dp, dq, bx, by, dr, bz, bA, ds, t, Y, bB, aN, bC, bD, dt, du int32
	var aO, dv, dw, bE, dx, bF, dy, u, Z, bG, aP, bH, bI, dz, dA, aQ int32
	var dB, dC, dD, j, dE, aa, ab, dF, dG, dH int32
	var bJ, bK, dI, dJ, dK, dL, dM, dN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b9, cp, ct, cB, cE, cG, cV, cX, c1, c3, dg, du, dw, dA, dC, dH
	bL = m.G0
	c = bL - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR == 0 {
		goto o
	}
	k = aR
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(l1) < uint32(aT) {
		goto p
	}
	if uint32(l1) <= uint32(aT) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aV != 0 {
		k = aV
		goto d
	}
	ac = k
	F = k + 4
e:
	m.StepsLeft = b - 1
	v = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l1
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if aW != 0 {
		goto r
	}
	B = v
s:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bP = base.B2i32(G == B)
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(bP)
	if G == B {
		goto a
	}
	H = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bQ != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == d {
		goto u
	}
	if I == 0 {
		goto f
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if bZ != 0 {
		goto f
	}
	aY = I
v:
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(base.B2i32(G == h))
	*(*uint8)(unsafe.Add(a, uint32(aY)+12)) = uint8(aZ)
	if h != G {
		H = h
		goto t
	}
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b6 + a1
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b7 + a1
c:
	e = l0 + 4
	b8 = m.G0
	L = b8 - 16
	m.G0 = L
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto g
	}
	N = g + 4
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai == 0 {
		goto w
	}
	O = ai
	a2 = N
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(O)+16))
	b9 = base.B2i32(uint32(aj) < uint32(l1))
	if uint32(aj) < uint32(l1) {
		goto y
	}
	E = O
z:
	if uint32(aj) < uint32(l1) {
		goto A
	}
	a3 = 0
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(O+a3)))
	if a4 != 0 {
		O = a4
		a2 = E
		goto x
	}
	if E != N {
		goto C
	}
D:
	i = ai
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(l1) < uint32(a5) {
		goto E
	}
	if uint32(l1) <= uint32(a5) {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a7 != 0 {
		i = a7
		goto h
	}
	ak = i
	P = i + 4
i:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	cb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cb
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if a8 != 0 {
		goto H
	}
	a9 = q
I:
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn3977(m, ce, a9)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cf + ba
	cg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cg + ba
	al = q
j:
	ch = *(*int32)(unsafe.Add(a, uint32(al)+20))
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ci == 1 {
		goto J
	}
K:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(cr)
	bb = 1
	m.StepsLeft = b - 1
	cs = Fn3887(m, cq, L+15, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ct = Fn658(m, cs, ch)
	a = m.M
	b = m.StepsLeft
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cu != bb {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	cw = Fn3887(m, cv, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	an = 1
	m.StepsLeft = b - 1
	cx = Fn3887(m, cw, 8578998, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cy = Fn3887(m, cx, 8573190, an)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	cA = Fn658(m, cy, cz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cB = Fn3887(m, cA, 8478658, an)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = L + 16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cC&1 != 0 {
		goto L
	}
M:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	cG = Fn3887(m, cF, 8539854, 1)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bd == 0 {
		goto N
	}
	au = bd
O:
	cR = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if cR <= 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	cS = *(*int32)(unsafe.Add(a, uint32(au)))
	bJ = *(*int64)(unsafe.Add(a, uint32(cS)))
	bg = base.I32_wrap_i64(bJ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg
	bh = c + 12
	cT = m.G0
	r = cT - 48
	m.G0 = r
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	if S <= 65535 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = S
	aw = r + 35
	m.StepsLeft = b - 1
	Fn3707(m, aw, 8389327, r+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cW = Fn1018(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cX = Fn3887(m, bf, aw, cW)
	a = m.M
	b = m.StepsLeft
Q:
	m.G0 = r + 48
	bl = base.I32_wrap_i64(int64(uint64(bJ) >> 32))
	if bg != bl {
		goto R
	}
S:
	az = 1
	aA = 8
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if br != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	U = *(*int32)(unsafe.Add(a, uint32(bq)))
	c4 = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if uint32(c4) <= 11 {
		goto V
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aC = (0-aB)&7 + aB
	aD = aC + 12
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if base.B2i32(uint32(c6) < uint32(aD))|base.B2i32(uint32(aD) < uint32(aB)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aD
	if aC != 0 {
		x = aC
		goto W
	}
l:
	m.StepsLeft = b - 1
	c7 = Fn2611(m, U, 12)
	a = m.M
	b = m.StepsLeft
	aE = c7
X:
	if aE == 0 {
		goto Y
	}
	x = aE
W:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG < aF {
		goto Z
	}
	bs = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if da == 0 {
		goto b
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4079(m, db, x, 0, dc)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = dd
ab:
	de = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if de <= az {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	dg = Fn3887(m, df, 8629913, 1)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bv == 0 {
		goto ac
	}
	bx = bv
ad:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	dr = *(*int32)(unsafe.Add(a, uint32(bx)))
	bK = *(*int64)(unsafe.Add(a, uint32(dr+aA)))
	bz = base.I32_wrap_i64(bK)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	bA = c + 12
	ds = m.G0
	t = ds - 48
	m.G0 = t
	Y = *(*int32)(unsafe.Add(a, uint32(bA)))
	if Y <= 65535 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Y
	aO = t + 35
	m.StepsLeft = b - 1
	Fn3707(m, aO, 8389327, t+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dv = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dw = Fn3887(m, by, aO, dv)
	a = m.M
	b = m.StepsLeft
af:
	m.G0 = t + 48
	bE = base.I32_wrap_i64(int64(uint64(bK) >> 32))
	if bz != bE {
		goto ag
	}
ah:
	az = az + 1
	aA = aA + 8
	goto T
k:
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	dH = Fn3887(m, dG, 8539784, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dD = m.G0
	j = dD + -64
	m.G0 = j
	dE = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(j)+48)) = uint16(dE)
	dI = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(j))) = dN
	aa = 24
	ab = 32
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aa&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(j+ab))) = uint8(dF)
	if uint32(aa) < 16 {
		goto aj
	}
	if 17 < uint32(ab) {
		aa = int32(uint32(aa) >> 4)
		ab = ab - 1
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn10871(m, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aS = f + 4
	ac = aS
	F = aS
	goto e
p:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if aU != 0 {
		k = aU
		goto d
	}
	ac = k
	F = k
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	B = bO
	goto s
ak:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != H {
		goto al
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto am
	}
	D = h
an:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b1 == d {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
ap:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = n
	o = b2
aq:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+12)) = uint8(b3)
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(b4)
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ah
	if ah != 0 {
		goto ar
	}
as:
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = K
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b5 == o {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = A
au:
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	goto a
f:
	goto ak
u:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad == 0 {
		goto av
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+12)))
	if bR == 0 {
		aY = ad
		goto v
	}
av:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if bS == H {
		goto aw
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	if ae != 0 {
		goto ax
	}
	C = h
ay:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU == d {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
aA:
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	bV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = p
	l = bV
aB:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+12)) = uint8(bW)
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bX)
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto aC
	}
aD:
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = J
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if bY == l {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = z
aF:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	goto a
aw:
	aX = d
	l = h
	goto aB
ax:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = d
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = bT
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = l
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(J))) = z
	goto aF
al:
	a0 = d
	o = h
	goto aq
am:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = b0
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = o
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(K))) = A
	goto au
G:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ak = N
	P = N
	goto i
y:
	E = a2
	goto z
A:
	a3 = 4
	goto B
C:
	ca = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if uint32(ca) <= uint32(l1) {
		al = E
		goto j
	}
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 != 0 {
		i = a6
		goto h
	}
	ak = i
	P = i
	goto i
F:
	al = i
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	a9 = cd
	goto I
J:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	ck = Fn3887(m, cj, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	am = 1
	m.StepsLeft = b - 1
	cl = Fn3887(m, ck, 8578743, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cm = Fn3887(m, cl, 8573190, am)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	co = Fn658(m, cm, cn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cp = Fn3887(m, co, 8478658, am)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	cE = Fn3887(m, cD, 8539364, 1)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	Q = *(*int32)(unsafe.Add(a, uint32(bc)))
	cH = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if uint32(cH) <= 11 {
		goto aG
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ap = (0-ao)&7 + ao
	aq = ap + 12
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if base.B2i32(uint32(cJ) < uint32(aq))|base.B2i32(uint32(aq) < uint32(ao)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aq
	if ap != 0 {
		w = ap
		goto aH
	}
m:
	m.StepsLeft = b - 1
	cK = Fn2611(m, Q, 12)
	a = m.M
	b = m.StepsLeft
	ar = cK
aI:
	if ar == 0 {
		goto aJ
	}
	w = ar
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at < as {
		goto aK
	}
	be = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if cN == 0 {
		goto b
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4079(m, cO, w, 0, cP)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = cQ
	goto O
aJ:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	cI = Fn2612(m, Q, 12)
	a = m.M
	b = m.StepsLeft
	ar = cI
	goto aI
aK:
	m.StepsLeft = b - 1
	cM = Fn4037(m, cL, as)
	a = m.M
	b = m.StepsLeft
	be = cM
	goto aL
P:
	bi = S & 65535
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	av = r + 35
	if uint32(bi) < 256 {
		goto aM
	}
	bj = 8401501
aN:
	if uint32((S-33)&65535) < 94 {
		goto aO
	}
	bk = bj
aP:
	m.StepsLeft = b - 1
	Fn3886(m, av, bk, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cU = Fn1018(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn3887(m, bf, av, cU)
	a = m.M
	b = m.StepsLeft
	goto Q
aM:
	bj = 8401508
	goto aN
aO:
	bk = 8534825
	goto aP
R:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bm = Fn3887(m, cY, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	cZ = m.G0
	s = cZ - 48
	m.G0 = s
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	if T <= 65535 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = T
	ay = s + 35
	m.StepsLeft = b - 1
	Fn3707(m, ay, 8389327, s+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c2 = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn3887(m, bm, ay, c2)
	a = m.M
	b = m.StepsLeft
aR:
	m.G0 = s + 48
	goto S
aQ:
	bn = T & 65535
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	ax = s + 35
	if uint32(bn) < 256 {
		goto aS
	}
	bo = 8401501
aT:
	if uint32((T-33)&65535) < 94 {
		goto aU
	}
	bp = bo
aV:
	m.StepsLeft = b - 1
	Fn3886(m, ax, bp, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c0 = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c1 = Fn3887(m, bm, ax, c0)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	bo = 8401508
	goto aT
aU:
	bp = 8534825
	goto aV
U:
	bt = br
	goto ab
Y:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	c5 = Fn2612(m, U, 12)
	a = m.M
	b = m.StepsLeft
	aE = c5
	goto X
Z:
	m.StepsLeft = b - 1
	c9 = Fn4037(m, c8, aF)
	a = m.M
	b = m.StepsLeft
	bs = c9
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(bu)))
	dh = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if uint32(dh) <= 11 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aI = (0-aH)&7 + aH
	aJ = aI + 12
	dj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if base.B2i32(uint32(dj) < uint32(aJ))|base.B2i32(uint32(aJ) < uint32(aH)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aJ
	if aI != 0 {
		y = aI
		goto aX
	}
n:
	m.StepsLeft = b - 1
	dk = Fn2611(m, W, 12)
	a = m.M
	b = m.StepsLeft
	aK = dk
aY:
	if aK == 0 {
		goto aZ
	}
	y = aK
aX:
	dl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM < aL {
		goto a0
	}
	bw = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if dn == 0 {
		goto b
	}
	do = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4079(m, do, y, 0, dp)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = dq
	goto ad
aZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	di = Fn2612(m, W, 12)
	a = m.M
	b = m.StepsLeft
	aK = di
	goto aY
a0:
	m.StepsLeft = b - 1
	dm = Fn4037(m, dl, aL)
	a = m.M
	b = m.StepsLeft
	bw = dm
	goto a1
ae:
	bB = Y & 65535
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	aN = t + 35
	if uint32(bB) < 256 {
		goto a2
	}
	bC = 8401501
a3:
	if uint32((Y-33)&65535) < 94 {
		goto a4
	}
	bD = bC
a5:
	m.StepsLeft = b - 1
	Fn3886(m, aN, bD, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dt = Fn1018(m, aN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	du = Fn3887(m, by, aN, dt)
	a = m.M
	b = m.StepsLeft
	goto af
a2:
	bC = 8401508
	goto a3
a4:
	bD = 8534825
	goto a5
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bF = Fn3887(m, dx, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	dy = m.G0
	u = dy - 48
	m.G0 = u
	Z = *(*int32)(unsafe.Add(a, uint32(bA)))
	if Z <= 65535 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Z
	aQ = u + 35
	m.StepsLeft = b - 1
	Fn3707(m, aQ, 8389327, u+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dB = Fn1018(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dC = Fn3887(m, bF, aQ, dB)
	a = m.M
	b = m.StepsLeft
a7:
	m.G0 = u + 48
	goto ah
a6:
	bG = Z & 65535
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	aP = u + 35
	if uint32(bG) < 256 {
		goto a8
	}
	bH = 8401501
a9:
	if uint32((Z-33)&65535) < 94 {
		goto ba
	}
	bI = bH
bb:
	m.StepsLeft = b - 1
	Fn3886(m, aP, bI, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dz = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dA = Fn3887(m, bF, aP, dz)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	bH = 8401508
	goto a9
ba:
	bI = 8534825
	goto bb
}
func Fn4154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aw, e, j, ax, ay, k, u, v, w, az, aA, x, i, aB, y int32
	var z, aC, W, aD, l, aE, aF, n, A, B, C, aG, aH, D, f, aI int32
	var aJ, o, aK, aL, p, E, F, G, aM, aN, H, c, aO, I, J, aP int32
	var X, K, Y, aQ, aR, Z, aa, L, N, ab, aS, aT, O, aU, q, aV int32
	var aW, r, P, Q, R, aX, aY, S, d, ac, ad, ae, s, af, ag, ah int32
	var ai, aZ, a0, aj, ak, al, am, t, an, a1, a2, ao, ap, aq, ar, a3 int32
	var a4, as, at, au, av, a5, g, T, a6, a7, h, U, a8 int32
	V = l1
	aw = m.G0
	e = aw - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(ax) <= 11 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = (0-u)&7 + u
	w = v + 12
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(az) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	if v != 0 {
		i = v
		goto g
	}
b:
	m.StepsLeft = b - 1
	aA = Fn2611(m, j, 12)
	a = m.M
	b = m.StepsLeft
	x = aA
h:
	if x == 0 {
		goto i
	}
	i = x
g:
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z < y {
		goto j
	}
	W = 0
k:
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(aE) <= 19 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	B = (0-A)&7 + A
	C = B + 20
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(aG) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	if B != 0 {
		f = B
		goto m
	}
c:
	m.StepsLeft = b - 1
	aH = Fn2611(m, l, 20)
	a = m.M
	b = m.StepsLeft
	D = aH
n:
	if D == 0 {
		goto o
	}
	f = D
m:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = 25408692
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aI != 0 {
		goto p
	}
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(aK) <= 11 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = (0-E)&7 + E
	G = F + 12
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(aM) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	if F != 0 {
		c = F
		goto s
	}
d:
	m.StepsLeft = b - 1
	aN = Fn2611(m, o, 12)
	a = m.M
	b = m.StepsLeft
	H = aN
t:
	if H == 0 {
		goto u
	}
	c = H
s:
	aO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J < I {
		goto v
	}
	X = 0
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K < Y {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = 1
	aa = Y<<(uint(Z)%32) | Z
	m.StepsLeft = b - 1
	L = Fn11164(m, aR, aa, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < N {
		goto y
	}
	O = N
z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	*(*int32)(unsafe.Add(a, uint32(L+O<<2))) = f
A:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aV) <= 19 {
		goto B
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Q = (0-P)&7 + P
	R = Q + 20
	aX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aX) < uint32(R))|base.B2i32(uint32(R) < uint32(P)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = R
	if Q != 0 {
		d = Q
		goto C
	}
e:
	m.StepsLeft = b - 1
	aY = Fn2611(m, q, 20)
	a = m.M
	b = m.StepsLeft
	S = aY
D:
	if S == 0 {
		goto E
	}
	d = S
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(d))) = 25408856
	if V != 0 {
		goto F
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae == ad {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	af = ae << 2
	ag = 4
	ah = af - ag
	if ah&ag == 0 {
		goto G
	}
	am = s
H:
	if ah == 0 {
		goto a
	}
	t = am
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	m.StepsLeft = b - 1
	ao = m.T0[a2].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ao < ap {
		goto J
	}
	aq = ao
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(t+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	m.StepsLeft = b - 1
	as = m.T0[a4].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if as < at {
		goto L
	}
	au = as
M:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	av = t + 8
	if av != s+af {
		t = av
		goto I
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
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
	ay = Fn2612(m, j, 12)
	a = m.M
	b = m.StepsLeft
	x = ay
	goto h
j:
	m.StepsLeft = b - 1
	aC = Fn4037(m, aB, y)
	a = m.M
	b = m.StepsLeft
	W = aC
	goto k
E:
	a7 = m.G0
	h = a7 - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8402548
	U = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, U, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	a8 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn973(m, a8, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = U
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a5 = m.G0
	g = a5 - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	T = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, T, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	a6 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn973(m, a6, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = T
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	aF = Fn2612(m, l, 20)
	a = m.M
	b = m.StepsLeft
	D = aF
	goto n
p:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 8589934593
	goto q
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
	aL = Fn2612(m, o, 12)
	a = m.M
	b = m.StepsLeft
	H = aL
	goto t
v:
	m.StepsLeft = b - 1
	aP = Fn3989(m, aO, I)
	a = m.M
	b = m.StepsLeft
	X = aP
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aQ+K<<2))) = f
	goto A
y:
	ab = N << 2
	if ab != 0 {
		goto N
	}
O:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = aT
	goto z
N:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, L, aS, ab)
	goto O
B:
	m.StepsLeft = b - 1
	aW = Fn2612(m, q, 20)
	a = m.M
	b = m.StepsLeft
	S = aW
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	goto a
G:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	m.StepsLeft = b - 1
	aj = m.T0[a0].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj < ak {
		goto P
	}
	al = aj
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	am = s + 4
	goto H
P:
	al = ak
	goto Q
J:
	aq = ap
	goto K
L:
	au = at
	goto M
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, B, b, C, D, g, k, h, E, F, G, i, H, I, e, J int32
	var K, l, L, f, N, O, n, P, o, Q, p, R, S, j, T, U int32
	var d, q, r, s, t, u, V, W, X, Y, Z, aa, ab, v, w, x int32
	var ac, ad, ae, af int32
	var y, z int64
	A = l4
	B = m.G0
	b = B - 352
	m.G0 = b
	m.StepsLeft = c - 1
	Fn4323(m, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if C&3 == 2 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if D&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	k = g & 3
	if 2 <= uint32(k) {
		goto d
	}
	i = g & -4
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if H&1 != 0 {
		goto e
	}
	e = i
f:
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if J&1 != 0 {
		goto g
	}
	l = e
h:
	L = *(*int32)(unsafe.Add(a, uint32(l+32)))
	f = L
b:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1 + 16
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	O = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	n = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if n != 0 {
		goto i
	}
	o = 0
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	j = b + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = j | 4
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25412100
	y = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = y
	U = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(U)
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	q = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = o + O
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -64512
	t = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	u = R & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+315)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+314)) = uint8(base.B2i32(p|u == d))
	m.StepsLeft = c - 1
	V = Fn4729(m, j)
	a = m.M
	c = m.StepsLeft
	if V != s {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+344))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+350)) = uint16(Y)
	m.StepsLeft = c - 1
	Z = Fn4344(m, l1, j, X, W, Q, l3, 1, b+350)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	c = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25412100
	v = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if t != v {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r != w {
		goto n
	}
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != x {
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+336))
	af = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
a:
	m.G0 = b + 352
	m.StepsLeft = c
	return
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if k == 3 {
		goto r
	}
	h = g & -4
	E = 0
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if F&1 == E {
		f = h
		goto b
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	f = G & -8
	goto b
e:
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	e = I & -8
	goto f
g:
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	l = K & -8
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = P + 33
	goto j
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	ab = aa + 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+18)) = uint8(ab)
	goto k
l:
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
	goto m
n:
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	goto o
p:
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
	goto q
}
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, o, B, ab, C, D, p, E, ac, F, ad, ae, k, q, G int32
	var af, H, ag, I, ah, J, ai, h, aj, K, ak, al, am, L, an, ao int32
	var N, l, O, r, ap, P, aq, Q, ar, as, at, au, e, av, aw, R int32
	var ax, s, j, n, ay, t, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var c, S, i, T, aJ, aK, U, u, v, w, V, aL, aM, aN, aO, aP int32
	var aQ, W, aR, aS, f, X, aT, aU, aV, aW, aX, x, Y, aY, aZ, a0 int32
	var y, a1, a2, a3, g, z, a4 int32
	var a5, a6, a7, Z, A int64
	_, _ = aS, a1
	aa = m.G0
	d = aa - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if o == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+1))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ab) <= uint32(B) {
		goto g
	}
	C = 8
	D = o + C
	if D != 0 {
		goto i
	}
	p = 4
j:
	if p != 0 {
		goto k
	}
	E = 4
l:
	ac = *(*int32)(unsafe.Add(a, uint32(B<<2+E)))
	F = ac & -8
	m.StepsLeft = b - 1
	Fn6985(m, d+C, l1, l0, F)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1361)))
	if ad != 1 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ae == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = int32(uint32(k) >> 8)
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = int32(uint32(af)>>6) & 31
	if uint32(q) < uint32(H) {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = ag + (q-H)<<3
o:
	a5 = *(*int64)(unsafe.Add(a, uint32(I)))
	if a5 == -506806140928 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if ah&200 == 0 {
		goto d
	}
	J = d + 4
	ai = m.G0
	h = ai - 16
	m.G0 = h
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aj&1 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if al&128 == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	m.StepsLeft = b - 1
	Fn7027(m, h+8, am+2448, h+4)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if L == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(ao) <= 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7023(m, N, l0, k)
	a = m.M
	b = m.StepsLeft
c:
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if k&16 == 0 {
		goto p
	}
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if ar&64 == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn6409(m, l0, l, as)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = h + 16
d:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if at == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = int32(uint32(au) >> 8)
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	R = int32(uint32(aw)>>6) & 31
	if uint32(e) < uint32(R) {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = ax + (e-R)<<3
t:
	Z = *(*int64)(unsafe.Add(a, uint32(s)))
	if uint64(Z) < 18446743571198377984 {
		goto b
	}
	j = base.I32_wrap_i64(Z)
	n = j & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if ay != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+32))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if az == 0 {
		goto b
	}
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aA)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aB == 1 {
		goto u
	}
v:
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aG, j, aI)
	a = m.M
	b = m.StepsLeft
b:
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(s))) = A
	if uint64(A) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if S != l1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(i) {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+196))
	U = aK + i
	if uint32(U) < uint32(e) {
		goto f
	}
	u = e + 1
	v = U
x:
	if uint32(e) < uint32(i) {
		goto y
	}
	w = i
z:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = w
	if uint32(u) < uint32(v) {
		goto A
	}
	V = u
B:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = V - w
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
C:
	a3 = m.G0
	g = a3 - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8579281
	z = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, z, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	a4 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn973(m, a4, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = z
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = D
	goto j
k:
	E = p
	goto l
n:
	I = l1 + q<<3 + 16
	goto o
p:
	r = int32(uint32(k) >> 8)
	ap = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = int32(uint32(ap)>>6) & 31
	if uint32(r) < uint32(P) {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Q = aq + (r-P)<<3
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(Q)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	if a6 == a7 {
		goto e
	}
	goto q
D:
	Q = l + r<<3 + 16
	goto E
s:
	s = l1 + e<<3 + 16
	goto t
u:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+68))
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE+172)))
	if aD != aF {
		goto b
	}
	goto v
f:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aL != 1 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if aM != 0 {
		goto a
	}
	if S != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aO) < uint32(aP) {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if aQ == 0 {
		goto H
	}
I:
	f = *(*int32)(unsafe.Add(a, uint32(c)+256))
	X = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+968))
	if aU == 3 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if aV != 99 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = aX - 1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(Y) <= uint32(x) {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+x<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ - -1048576
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	y = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	a1 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(y)+1260)), base.Ui32(int32(1))))
	a2 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+1276)), uint32(a2))
	m.StepsLeft = b - 1
	Fn7353(m, y)
	a = m.M
	b = m.StepsLeft
h:
	goto a
w:
	T = e + 1
	if uint32(T) < uint32(i) {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	u = T
	v = aJ + i
	goto x
y:
	w = e
	goto z
A:
	V = v
	goto B
F:
	m.StepsLeft = b - 1
	aN = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto C
	}
	goto G
H:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(W)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aR)+2284)), base.Ui32(W)))
	goto I
J:
	m.StepsLeft = b - 1
	Fn10874(m, x, Y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, j, p, k, h, l, B, C, c, d, D, e, q, E, F, G int32
	var H, I, J, K, L, r, s, N, O, P, i, f, Q, R, n, S int32
	var T, t, U, u, V, v, W, X, Y, Z, aa, w, ab, x, ac, y int32
	var z, ad, am, ae, A, an, af, ao, ap, ag, ah, ai, o int32
	var aj, ak, g int64
	al = m.G0
	j = al - 16
	m.G0 = j
	p = 2
	if 1073741824 < uint32(l1) {
		o = p
		goto a
	}
	aj = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(aj)>>32)) != 0 {
		o = p
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	h = Fn1061(m, base.I32_wrap_i64(aj))
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		o = p
		goto a
	}
	if k != 0 {
		goto d
	}
	l = 0
e:
	if l1 == 0 {
		goto c
	}
	B = l1 & 7
	C = h + l1<<2
	if uint32(l1) < 8 {
		goto f
	}
	c = h
	d = C
	D = l1 & 2147483640
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = e
	q = 8
	*(*int64)(unsafe.Add(a, uint32(d+q))) = g
	*(*int32)(unsafe.Add(a, uint32(c+q))) = e
	E = 16
	*(*int64)(unsafe.Add(a, uint32(d+E))) = g
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	F = 24
	*(*int64)(unsafe.Add(a, uint32(d+F))) = g
	*(*int32)(unsafe.Add(a, uint32(c+E))) = e
	G = 32
	*(*int64)(unsafe.Add(a, uint32(d+G))) = g
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int64)(unsafe.Add(a, uint32(d+40))) = g
	*(*int32)(unsafe.Add(a, uint32(c+F))) = e
	*(*int64)(unsafe.Add(a, uint32(d+48))) = g
	*(*int32)(unsafe.Add(a, uint32(c+28))) = e
	*(*int64)(unsafe.Add(a, uint32(d+56))) = g
	H = c + G
	I = d - -64
	J = D - q
	if J != 0 {
		c = H
		d = I
		D = J
		goto g
	}
	if B == 0 {
		goto c
	}
	K = H
	L = I
h:
	r = K
	s = L
	N = B
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	O = N - 1
	if O != 0 {
		r = r + 4
		s = s + 8
		N = O
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto j
	}
	P = base.I32_clz(l1 - 1)
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(P) | ak&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l0
	if l != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	o = 1
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return o
d:
	l = int32(1) << (uint(32-base.I32_wrap_i64(ak)&255) % 32)
	goto e
f:
	K = h
	L = C
	goto h
j:
	P = 32
	goto k
l:
	i = k
	f = k + l<<2
	Q = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(R) < 2 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(j+12)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = 32 - S
	t = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = R & -2
	u = int32(uint32(U) >> (uint(S) % 32))
	V = 2
	v = t + u<<(uint(V)%32)
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(W) < uint32(V) {
		goto o
	}
	Y = -1
	Z = v
	aa = W
	w = 1
	ab = u
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa | x
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = (w + ab) & int32(int64(Y<<(uint(T)%32))^int64(Y))
	z = ac + y<<2
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(x) < uint32(ad) {
		Z = z
		aa = ad
		w = w + x
		ab = y
		goto p
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ae = z
	A = ac + int32(1)<<(uint(32-am)%32)<<2 + y<<3
q:
	*(*int32)(unsafe.Add(a, uint32(ae))) = U
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ap) < 2 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ag == ah {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ai = Q + 1
	if ai != l {
		i = i + 4
		f = f + 8
		Q = ai
		goto n
	}
	goto m
o:
	if t != 0 {
		goto r
	}
	X = 0
s:
	ae = v
	A = t + X<<2 + u<<3
	goto q
r:
	X = int32(1) << (uint(T) % 32)
	goto s
}
func Fn4371(m *base.Module, l0 int32) {
	a := m.M
	var d, c int32
	var f, b, e int64
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	f = 4
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	e = 27
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b
	c = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+196)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+272)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+340)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+352)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+388)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+368)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+436)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+416)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+408)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+484)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+464)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+456)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+496)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+532)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+504)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+580)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+560)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+592)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+628)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+608)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+600)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+640)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+656)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+648)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = c
	return
}
func Fn4788(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, U, V, W, g, X, p, Y, q, r, c, Z, s, t, u int32
	var i, v, aa, ab, ac, w, ad, ae, af, x, ag, ah, j, ai, aj, ak int32
	var y, al, am, an, ao, ap, z, f, A, aq, ar, as, B, at, au, av int32
	var e, C, D, aw, ax, ay, E, az, aA, aB, F, aC, aD, k, aE, aF int32
	var aG, G, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, H, aR, aS, l int32
	var aT, I, aU, J, aV, aW, aX, aY, K, d, n, L, aZ, a0, a1, N int32
	var a2, a3, a4, O, a5, a6, o, a7, a8, a9, P, ba, bb, bc, bd, be int32
	var Q, bf, bg, bh, R, bi, bj, bk, bl, S int32
	h = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(T)+296))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V<<3)+uint32(_consts[32]))))
	if W&16 != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = int32(uint32(q) >> 8)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch q & 255 {
	case 0, 3, 4, 5, 6:
		goto e
	default:
	case 2:
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = r&255 - 1
	t = Z
g:
	u = s + t
	if u < 256 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(g)+64))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = X + p
	Y = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = Y + p
	goto d
f:
	s = r & 255
	t = 0
	goto g
e:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == aa {
		goto i
	}
	w = v
j:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = 107
	*(*uint8)(unsafe.Add(a, uint32(w+ad))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	j = x
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai == j {
		goto l
	}
	y = j
m:
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(y+al))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an + 1
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+68))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ap + z
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f + z
	m.StepsLeft = b - 1
	Fn4706(m, c, f)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A == aq {
		goto o
	}
	B = A
p:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(B+at))) = uint8(u)
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = e + 16
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if D == aw {
		goto r
	}
	E = D
s:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(E+az))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = aB + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	k = F
t:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aE == k {
		goto u
	}
	G = k
v:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(G+aH))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aJ + 1
w:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aL + 1
	m.StepsLeft = b - 1
	Fn4706(m, e, f)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if aM == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	H = aQ
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+306)))
	if aS != 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if h == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aU&48 == 0 {
		goto a
	}
	J = I
A:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11169(m, aV, f, J, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	K = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.StepsLeft = b - 1
	Fn11172(m, aW, base.B2i32(25493792 <= uint32(K))&base.B2i32(uint32(K) < 25494656), 1, 63)
	a = m.M
	b = m.StepsLeft
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto B
	}
	S = 8398309
C:
	*(*int32)(unsafe.Add(a, uint32(bl)+308)) = S
	m.StepsLeft = b
	return
D:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = ah
	goto k
i:
	m.StepsLeft = b - 1
	ab = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = ac
	goto j
E:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ao)
	goto n
l:
	m.StepsLeft = b - 1
	aj = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = ak
	goto m
F:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(av)
	goto q
o:
	m.StepsLeft = b - 1
	ar = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = as
	goto p
G:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = aD
	goto t
r:
	m.StepsLeft = b - 1
	ax = Fn11088(m, C, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = ay
	goto s
H:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aK)
	goto w
u:
	m.StepsLeft = b - 1
	aF = Fn11088(m, C, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = aG
	goto v
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = aN
	goto y
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = d + 16
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if L == aZ {
		goto I
	}
	N = L
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = 146
	*(*uint8)(unsafe.Add(a, uint32(N+a2))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	o = O
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a7 == o {
		goto L
	}
	P = o
M:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(P+ba))) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bc + 1
N:
	be = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = be + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, f)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Q == bf {
		goto O
	}
	R = Q
P:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(R+bi))) = uint8(h)
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj + 1
	goto b
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	J = aT
	goto A
Q:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = a6
	goto K
I:
	m.StepsLeft = b - 1
	a0 = Fn11088(m, n, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = a1
	goto J
R:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bd)
	goto N
L:
	m.StepsLeft = b - 1
	a8 = Fn11088(m, n, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	P = a9
	goto M
S:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bk)
	goto b
O:
	m.StepsLeft = b - 1
	bg = Fn11088(m, n, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = bh
	goto P
B:
	S = 8398413
	goto C
}
func Fn4792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aj, ak, al, v, w, x, am, an, ao, ap, aq, ar, y, as, at int32
	var au, av, i, aw, z, ax, ay, j, d, A, B, az, aA, aB, C, aC int32
	var aD, aE, D, aF, aG, l, aH, aI, aJ, E, aK, aL, aM, aN, aO, F int32
	var n, aP, aQ, aR, aS, aT, aU, G, H, aV, aW, I, f, e, b, J int32
	var aX, aY, aZ, K, a0, a1, a2, L, a3, a4, o, k, a5, a6, a7, N int32
	var a8, O, a9, ba, P, bb, Q, bc, bd, be, R, bf, bg, S, bh, bi int32
	var p, bj, bk, bl, T, bm, bn, bo, U, bp, bq, q, br, bs, bt, V int32
	var bu, bv, bw, W, bx, by, r, bz, bA, bB, X, bC, bD, bE, bF, Y int32
	var bG, bH, bI, Z, bJ, bK, aa, bL, bM, s, bN, bO, bP, ab, bQ, bR int32
	var bS, ac, bT, bU, t, bV, bW, bX, ad, bY, bZ, b0, ae, b1, b2, u int32
	var b3, b4, b5, af, b6, b7, b8, b9, ca, ag, ah, g int32
	var ai int64
	h = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int64)(unsafe.Add(a, uint32(aj)))
	if ai&-4294967296 != -498216206336 {
		g = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai))))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	if l2&1 == 0 {
		goto b
	}
	if v != 25540488 {
		g = h
		goto a
	}
	w = 20
	x = 24
c:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if am == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq-4)))
	y = ar
e:
	if y != 0 {
		g = h
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as)+296))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au<<3)+uint32(_consts[32]))))
	if av&16 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	ay = Fn4823(m, l0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	j = Fn4832(m, l0, ay)
	a = m.M
	c = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if B == az {
		goto h
	}
	C = B
i:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(C+aC))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = aE + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	l = D
j:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aH == l {
		goto k
	}
	E = l
l:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(E+aK))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM + 1
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+68))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aO + F
	m.StepsLeft = c - 1
	Fn4706(m, d, j)
	a = m.M
	c = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+306)))
	if aP == F {
		goto n
	}
	m.StepsLeft = c - 1
	Fn11171(m, n, j, w, 25)
	a = m.M
	c = m.StepsLeft
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	aU = Fn11175(m, aT, j, x, 87)
	a = m.M
	c = m.StepsLeft
	G = l3 - 1
	if 4 < uint32(G) {
		goto p
	}
	H = G << 2
	aV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	aW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	I = aV
	f = aW
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = e + 16
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if J == aX {
		goto r
	}
	K = J
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a1 = 197
	*(*uint8)(unsafe.Add(a, uint32(K+a0))) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	L = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	o = L
t:
	k = int32(int64(int32(-1)<<(uint(I)%32)) ^ int64(int32(-1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a5 == o {
		goto u
	}
	N = o
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N+a8))) = uint8(O)
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a9 + O
w:
	P = 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bb + P
	m.StepsLeft = c - 1
	Fn4706(m, e, aU)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == bc {
		goto x
	}
	R = Q
y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(R+bf))) = uint8(f)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = bg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	p = S
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bj == p {
		goto A
	}
	T = p
B:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(T+bm))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = bo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	q = U
C:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br == q {
		goto D
	}
	V = q
E:
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	bv = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(V+bu))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = bw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	r = W
F:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bz == r {
		goto G
	}
	X = r
H:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(X+bC))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE + 1
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y == bG {
		goto J
	}
	Z = Y
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(Z+bJ))) = uint8(k)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = bK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	s = aa
L:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bN == s {
		goto M
	}
	ab = s
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = int32(uint32(k) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ab+bQ))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = bS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	t = ac
O:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bV == t {
		goto P
	}
	ad = t
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = int32(uint32(k) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ad+bY))) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	u = ae
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b3 == u {
		goto S
	}
	af = u
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	b7 = int32(uint32(k) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(af+b6))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8 + 1
U:
	if 242 <= uint32(l1) {
		goto V
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[35])))
	if ag != 0 {
		goto W
	}
	ah = 8531279
X:
	*(*int32)(unsafe.Add(a, uint32(ca)+308)) = ah
	g = P
a:
	m.StepsLeft = c
	return g
b:
	if v != 25540560 {
		g = h
		goto a
	}
	w = 19
	x = 16
	goto c
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = an
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+64))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aw + z
	ax = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = ax + z
	goto g
Y:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = aG
	goto j
h:
	m.StepsLeft = c - 1
	aA = Fn11088(m, A, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aA == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = aB
	goto i
Z:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aN)
	goto m
k:
	m.StepsLeft = c - 1
	aI = Fn11088(m, A, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aI == 0 {
		goto Z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = aJ
	goto l
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = c - 1
	Fn11169(m, n, j, aS, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	goto o
p:
	I = 5
	f = 42
	goto q
aa:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = a4
	goto t
r:
	m.StepsLeft = c - 1
	aY = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		goto aa
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = aZ
	goto s
ab:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(ba)
	goto w
u:
	m.StepsLeft = c - 1
	a6 = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if a6 == 0 {
		goto ab
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	N = a7
	goto v
ac:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = bi
	goto z
x:
	m.StepsLeft = c - 1
	bd = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto ac
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = be
	goto y
ad:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = bq
	goto C
A:
	m.StepsLeft = c - 1
	bk = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bk == 0 {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = bl
	goto B
ae:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = by
	goto F
D:
	m.StepsLeft = c - 1
	bs = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bs == 0 {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = bt
	goto E
af:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bF)
	goto I
G:
	m.StepsLeft = c - 1
	bA = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bA == 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = bB
	goto H
ag:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = bM
	goto L
J:
	m.StepsLeft = c - 1
	bH = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = bI
	goto K
ah:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = bU
	goto O
M:
	m.StepsLeft = c - 1
	bO = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bO == 0 {
		goto ah
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = bP
	goto N
ai:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = b2
	goto R
P:
	m.StepsLeft = c - 1
	bW = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if bW == 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = bX
	goto Q
aj:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(b9)
	goto U
S:
	m.StepsLeft = c - 1
	b4 = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if b4 == 0 {
		goto aj
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = b5
	goto T
V:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8597452
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ah = ag
	goto X
}
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, S, T, U, q, V, W, X, r, Y, Z, e, aa, ab, ac int32
	var s, ad, ae, af, ag, ah, c, f, d, ai, aj, t, ak, al, am, u int32
	var an, ao, g, ap, aq, ar, v, as, at, au, av, aw, ax, ay, az, w int32
	var aA, aB, aC, x, aD, aE, h, aF, aG, aH, y, aI, aJ, aK, aL, aM int32
	var z, A, aN, aO, aP, B, aQ, aR, aS, C, aT, aU, i, aV, aW, aX int32
	var D, aY, E, aZ, a0, a1, F, j, a2, a3, G, a4, a5, a6, H, a7 int32
	var a8, k, a9, ba, bb, I, bc, bd, be, bf, bg, J, K, bh, bi, bj int32
	var L, bk, bl, bm, N, bn, bo, l, bp, bq, br, O, bs, P, bt, bu int32
	var bv, Q, n int32
	var R int64
	if uint64(l2) <= 18446743536838639615 {
		goto a
	}
	c = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = l2 & -4294967296
	if R != -532575944704 {
		goto b
	}
	if d == f {
		goto c
	}
	w = d
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = 2
	*(*uint8)(unsafe.Add(a, uint32(w+aA))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	h = x
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aF == h {
		goto f
	}
	y = h
g:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(y+aI))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK + 1
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aM + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = l0 + 16
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == aN {
		goto i
	}
	B = A
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = 66
	*(*uint8)(unsafe.Add(a, uint32(B+aQ))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = aS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	i = C
k:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aV == i {
		goto l
	}
	D = i
m:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(D+aY))) = uint8(E)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aZ + E
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a1 + F
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_reinterpret_f64(float64(0)), 16)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j + F
	m.StepsLeft = b - 1
	Fn4706(m, l0, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return j
a:
	o = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == S {
		goto o
	}
	q = p
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = 10
	*(*uint8)(unsafe.Add(a, uint32(q+V))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = X + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	e = r
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa == e {
		goto r
	}
	s = e
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(s+ad))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + 1
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return l1
u:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = Z
	goto q
o:
	m.StepsLeft = b - 1
	T = Fn11088(m, o, 1, 64)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = U
	goto p
v:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	goto t
r:
	m.StepsLeft = b - 1
	ab = Fn11088(m, o, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = ac
	goto s
w:
	if d == f {
		goto x
	}
	G = d
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = 3
	*(*uint8)(unsafe.Add(a, uint32(G+a4))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	k = H
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a9 == k {
		goto A
	}
	I = k
B:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(I+bc))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = be + 1
C:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bg + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	J = l0 + 16
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == bh {
		goto D
	}
	L = K
E:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = 66
	*(*uint8)(unsafe.Add(a, uint32(L+bk))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	l = N
F:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bp == l {
		goto G
	}
	O = l
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O+bs))) = uint8(P)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt + P
I:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bv + Q
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_reinterpret_f64(math.Float64frombits(uint64(0x7ff8000000000000))), 16)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = n + Q
	m.StepsLeft = b - 1
	Fn4706(m, l0, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return n
b:
	if R != -515396075520 {
		goto w
	}
	if d == f {
		goto J
	}
	t = d
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = 6
	*(*uint8)(unsafe.Add(a, uint32(t+ak))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = am + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	g = u
L:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap == g {
		goto M
	}
	v = g
N:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(v+as))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + 1
O:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aw + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn11177(m, l0, l1, 0, 69)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ax
P:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = ao
	goto L
J:
	m.StepsLeft = b - 1
	ai = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = aj
	goto K
Q:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(av)
	goto O
M:
	m.StepsLeft = b - 1
	aq = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = ar
	goto N
R:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = aE
	goto e
c:
	m.StepsLeft = b - 1
	ay = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = az
	goto d
S:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aL)
	goto h
f:
	m.StepsLeft = b - 1
	aG = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = aH
	goto g
T:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = aU
	goto k
i:
	m.StepsLeft = b - 1
	aO = Fn1773(m, z, 1)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = aP
	goto j
U:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a0)
	goto n
l:
	m.StepsLeft = b - 1
	aW = Fn1773(m, z, 1)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = aX
	goto m
V:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = a8
	goto z
x:
	m.StepsLeft = b - 1
	a2 = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = a3
	goto y
W:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	goto C
A:
	m.StepsLeft = b - 1
	ba = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto W
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = bb
	goto B
X:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = bo
	goto F
D:
	m.StepsLeft = b - 1
	bi = Fn1773(m, J, 1)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = bj
	goto E
Y:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bu)
	goto I
G:
	m.StepsLeft = b - 1
	bq = Fn1773(m, J, 1)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = br
	goto H
}
func Fn4975(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, u, c, ad, ae, af, v, k, f, w, x, g, ag, y, ah, l int32
	var z, A, ai, n, B, o, C, D, aj, ak, al, E, F, G, H, am int32
	var an, I, ao, ap, aq, ar, as, J, at, au, av, h, aw, ax, ay, K int32
	var az, p, L, d, aA, e, N, i, q, O, P, j, aB, Q, aC, r int32
	var R, S, aD, s, T, t, U, V, aE, aF, aG, W, X, Y, Z, aa int32
	var ab int32
	_, _, _, _, _, _ = af, al, aq, av, ay, aG
	ac = m.G0
	u = 16
	c = ac - u
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+u, 8537884)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v&-4 != 108 {
		k = v
		f = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			w = *(*int32)(unsafe.Add(a, uint32(l0+156+f<<2)))
			x = k + (l0 + 48) + f*20
			if w != x {
				g = w
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
					m.StepsLeft = b - 1
					Fn4907(m, l1, g, ag)
					a = m.M
					b = m.StepsLeft
					y = *(*int32)(unsafe.Add(a, uint32(g)+12))
					if y != x {
						g = y
						continue
					}
					break
					break
				}
				ah = *(*int32)(unsafe.Add(a, uint32(l0)+132))
				l = ah
			} else {
				l = k
			}
			z = f + 1
			if uint32(z) < uint32(int32(uint32(l-108)>>2)) {
				k = l
				f = z
				continue
			}
			break
			break
		}
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if A != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		n = ai
		B = A << 2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			o = *(*int32)(unsafe.Add(a, uint32(n)))
			C = *(*int32)(unsafe.Add(a, uint32(o)+4))
			if uint32(C) < 8 {
			} else {
				D = -4
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = C & D
				aj = *(*int32)(unsafe.Add(a, uint32(l1)))
				ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
				m.StepsLeft = b - 1
				al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+8, 8409585)
				a = m.M
				b = m.StepsLeft
				E = *(*int32)(unsafe.Add(a, uint32(c)+8))
				F = *(*int32)(unsafe.Add(a, uint32(o)+4))
				if E == F&D {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+4)) = F&3 | E
				}
			}
			G = 4
			H = B - G
			if H != 0 {
				n = n + G
				B = H
				continue
			}
			break
			break
		}
	} else {
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+48))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l1, l0+24, 8537909)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(l1)))
		ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		m.StepsLeft = b - 1
		aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l1, I, 8521935)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32, int32, int32))(m, c+8, l1, l0+28, 8537833)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != 0 {
		m.StepsLeft = b - 1
		Fn4921(m, J, l1)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, 8402906)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(l1)))
		ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
		m.StepsLeft = b - 1
		ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, 8409426)
		a = m.M
		b = m.StepsLeft
		K = *(*int32)(unsafe.Add(a, uint32(h)+12))
		if K == 0 {
		} else {
			az = *(*int32)(unsafe.Add(a, uint32(h)+8))
			p = az
			L = K << 2
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				d = *(*int32)(unsafe.Add(a, uint32(p)))
				aA = m.G0
				e = aA - 16
				m.G0 = e
				N = *(*int32)(unsafe.Add(a, uint32(d)+84))
				if N&-4 != 108 {
					i = 0
					q = N
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						O = *(*int32)(unsafe.Add(a, uint32(d+108+i<<2)))
						P = d + q + i*20
						if O != P {
							j = O
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
								m.StepsLeft = b - 1
								Fn4907(m, l1, j, aB)
								a = m.M
								b = m.StepsLeft
								Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
								if Q != P {
									j = Q
									continue
								}
								break
								break
							}
							aC = *(*int32)(unsafe.Add(a, uint32(d)+84))
							r = aC
						} else {
							r = q
						}
						R = i + 1
						if uint32(R) < uint32(int32(uint32(r-108)>>2)) {
							i = R
							q = r
							continue
						}
						break
						break
					}
				} else {
				}
				S = *(*int32)(unsafe.Add(a, uint32(d)+64))
				if S != 0 {
					aD = *(*int32)(unsafe.Add(a, uint32(d)+60))
					s = aD
					T = S << 2
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						t = *(*int32)(unsafe.Add(a, uint32(s)))
						U = *(*int32)(unsafe.Add(a, uint32(t)+4))
						if uint32(U) < 8 {
						} else {
							V = -4
							*(*int32)(unsafe.Add(a, uint32(e)+12)) = U & V
							aE = *(*int32)(unsafe.Add(a, uint32(l1)))
							aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
							m.StepsLeft = b - 1
							aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, l1, e+12, 8409585)
							a = m.M
							b = m.StepsLeft
							W = *(*int32)(unsafe.Add(a, uint32(e)+12))
							X = *(*int32)(unsafe.Add(a, uint32(t)+4))
							if W == X&V {
							} else {
								*(*int32)(unsafe.Add(a, uint32(t)+4)) = X&3 | W
							}
						}
						Y = 4
						Z = T - Y
						if Z != 0 {
							s = s + Y
							T = Z
							continue
						}
						break
						break
					}
				} else {
				}
				m.G0 = e + 16
				aa = 4
				ab = L - aa
				if ab != 0 {
					p = p + aa
					L = ab
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn4992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, c, g, X, bd, be, Y, bf, bg, Z, aa, ab, G, bh, ac, ad int32
	var p, y, ae, H, I, af, bi, ag, ah, J, ai, aj, ak, f, q, z int32
	var A, al, am, an, B, h, ao, ap, r, bj, bk, bl, s, t, i, K int32
	var L, aq, ar, C, D, as, bm, at, au, j, av, u, v, bn, bo, d int32
	var bp, aw, bq, N, ax, w, ay, az, k, aA, br, bs, bt, bu, aB, O int32
	var aC, bv, bw, aD, bx, P, aE, aF, l, aG, by, bz, bA, bB, aH, Q int32
	var aI, bC, bD, aJ, aK, R, aL, E, bE, aM, aN, S, aO, aP, aQ, F int32
	var e, bF, aR, bG, T, aS, x, aT, aU, n, aV, bH, bI, bJ, bK, aW int32
	var U, aX, bL, bM, aY, bN, V, aZ, a0, o, a1, bO, bP, bQ, bR, a2 int32
	var W, a3, bS, bT, a4, a5, a6, bU, a7, bV, bW int32
	var a8, a9, ba, bb, bX int64
	bc = m.G0
	c = bc - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+1028))))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+1032))))
	if X == 0 {
		goto s
	}
t:
	Y = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+1032)), uint32(Y))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[36]))))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+548))
	Z = bf | base.B2i32(bg == Y)
	if Z&1 != 0 {
		goto u
	}
	a9 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(l1)+72))))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = G
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	ac = l0 + 84
	ad = l0 + 80
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ae = y << 2
	H = p + ae
	if y == G {
		goto v
	}
	I = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = I + p
	bi = *(*int32)(unsafe.Add(a, uint32(af)))
	ba = *(*int64)(unsafe.Add(a, uint32(bi)+24))
	if base.B2i32(ba == -1)|base.B2i32(uint64(ba) < uint64(a9)) != 0 {
		f = af
		q = H
		z = p
		A = y
		al = ac
		am = ad
		goto j
	}
	ag = I + 4
	if ae != ag {
		I = ag
		goto w
	}
	s = H
	t = p
	i = y
c:
	K = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i - (t+i<<(uint(K)%32)-s)>>(uint(K)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = aq << (uint(K) % 32)
	C = L + ar
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 8
	if aq == 0 {
		j = L
		goto k
	}
	D = L
	as = ar
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bm = Fn4993(m, c+32, D)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		j = D
		goto k
	}
	at = 4
	au = as - at
	if au != 0 {
		D = D + at
		as = au
		goto x
	}
	E = C
d:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = 2
	S = bE + aM<<(uint(aN)%32)
	aO = S - E
	aP = 0
	aQ = aP - aO
	if aQ < aP {
		goto y
	}
	a7 = aM
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7 - aO>>(uint(aN)%32)
	if X == 0 {
		goto A
	}
B:
	bW = base.B2i32(bd != 0)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+1032)), uint32(bW))
	m.G0 = c + 48
	m.StepsLeft = b
	return
s:
	be = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+1028)), uint32(be))
	goto t
j:
	if f == q {
		goto C
	}
	if f+4 == q {
		s = f
		t = z
		i = A
		goto c
	}
	an = 1
	if Z&an != 0 {
		s = f
		t = z
		i = A
		goto c
	}
	B = f + 8
	h = f
	ao = an
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		r = h
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B-4)))
	bb = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	if bb == -1 {
		r = h
		goto e
	}
	bX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(bb) < uint64(bX) {
		r = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	r = h + 4
e:
	if B != q {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	s = r
	t = bl
	i = bk
	goto c
l:
	f = J
	q = ah
	z = J
	A = ai
	al = aj
	am = ak
	goto j
u:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a8
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ah = aa + ab<<2
	J = aa
	ai = ab
	aj = l0 + 84
	ak = l0 + 80
	goto l
v:
	ah = H
	J = p
	ai = 0
	aj = ac
	ak = ad
	goto l
C:
	s = q
	t = z
	i = A
	goto c
E:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	B = B + 4
	h = r
	ao = bj
	goto D
k:
	if j == C {
		E = j
		goto d
	}
	av = j + 4
	if av == C {
		E = j
		goto d
	}
	u = j
	v = av
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bn = Fn4993(m, c+32, v)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto G
	}
	R = u
H:
	aL = v + 4
	if aL != C {
		u = R
		v = aL
		goto F
	}
	E = R
	goto d
G:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if d != 0 {
		goto I
	}
J:
	R = u + 4
	goto H
I:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	switch bp {
	case 0:
		goto K
	case 1, 3, 4:
		goto a
	case 2:
		goto L
	case 5:
		goto M
	default:
	}
N:
	goto J
a:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto N
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aK
	if aJ == aK {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if aE != 12 {
		goto O
	}
P:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	if aF != 0 {
		goto Q
	}
R:
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l == 0 {
		goto m
	}
	aG = 1
	by = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(aG)))
	if by&2147483647 != aG {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bz == 0 {
		goto f
	}
	bA = 0
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if bB < bA {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aH == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Q == 0 {
		goto a
	}
	aI = 1
	bC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Q))), base.Ui32(aI)))
	if bC != aI {
		goto a
	}
	m.StepsLeft = b - 1
	bD = Fn1119(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	m.StepsLeft = b - 1
	Fn1062(m, aw-bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ax != 0 {
		goto S
	}
	P = N
T:
	if d+48 != P {
		goto U
	}
V:
	goto a
S:
	w = N
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = w + 24
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	if az != 0 {
		goto X
	}
Y:
	k = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if k == 0 {
		goto n
	}
	aA = 1
	br = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(aA)))
	if br&2147483647 != aA {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bs == 0 {
		goto g
	}
	bt = 0
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if bu < bt {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aB == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
n:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O == 0 {
		goto o
	}
	aC = 1
	bv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(aC)))
	if bv != aC {
		goto o
	}
	m.StepsLeft = b - 1
	bw = Fn1119(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
o:
	aD = w + 28
	if uint32(aD) < uint32(N+ax*28) {
		w = aD
		goto W
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	P = bx
	goto T
X:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto V
O:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto R
y:
	F = aQ + S
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	if e != 0 {
		goto aa
	}
ab:
	a6 = F + 4
	if uint32(a6) < uint32(S) {
		F = a6
		goto Z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = bU
	goto z
aa:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	switch bF {
	case 0:
		goto ac
	case 1, 3, 4:
		goto b
	case 2:
		goto ad
	case 5:
		goto ae
	default:
	}
af:
	goto ab
b:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto af
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a5
	if a4 == a5 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto b
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if aZ != 12 {
		goto ag
	}
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	if a0 != 0 {
		goto ai
	}
aj:
	o = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if o == 0 {
		goto p
	}
	a1 = 1
	bO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(a1)))
	if bO&2147483647 != a1 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bP == 0 {
		goto h
	}
	bQ = 0
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if bR < bQ {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if a2 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
p:
	W = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if W == 0 {
		goto b
	}
	a3 = 1
	bS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(W))), base.Ui32(a3)))
	if bS != a3 {
		goto b
	}
	m.StepsLeft = b - 1
	bT = Fn1119(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto b
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bG = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.StepsLeft = b - 1
	Fn1062(m, aR-bG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aS != 0 {
		goto ak
	}
	V = T
al:
	if e+48 != V {
		goto am
	}
an:
	goto b
ak:
	x = T
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = x + 24
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	if aU != 0 {
		goto ap
	}
aq:
	n = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if n == 0 {
		goto q
	}
	aV = 1
	bH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(aV)))
	if bH&2147483647 != aV {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bI == 0 {
		goto i
	}
	bJ = 0
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bK < bJ {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aW == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
q:
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		goto r
	}
	aX = 1
	bL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(aX)))
	if bL != aX {
		goto r
	}
	m.StepsLeft = b - 1
	bM = Fn1119(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
r:
	aY = x + 28
	if uint32(aY) < uint32(T+aS*28) {
		x = aY
		goto ao
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	V = bN
	goto al
ap:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto aq
am:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto an
ag:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto aj
A:
	bV = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+1028)), uint32(bV))
	goto B
}
func Fn4994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, v, aR, l, aS, g, c, aT, aU, n, w, P, Q, x, y int32
	var aV, aW, z, A, R, S, T, U, V, B, W, C, X, Y, o, Z int32
	var aa, ab, ac, ad, ae, af, D, p, ag, k, h, aX, E, aY, aZ, a0 int32
	var a1, j, ah, ai, d, f, aj, i, ak, al, am, an, ao, ap, aq, ar int32
	var as, q, F, at, au, av, aw, r, ax, s, ay, az, aA, G, aB, H int32
	var aC, I, aD, aE, aF, J, aG, aH, aI, K, aJ, L, N, aK, a2, aL int32
	var O, aM, aN, t int32
	var aO, a3, a4, e, aP, a5, a6, a7 int64
	u = 2
	if 1073741824 < uint32(l1) {
		t = u
		goto a
	}
	aO = base.I64_extend_i32_u(l1) * 20
	if base.I32_wrap_i64(int64(uint64(aO)>>32)) != 0 {
		t = u
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = base.I32_wrap_i64(aO)
	aS = m.G0
	g = aS - 32
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	Fn2613(m, g+16, c)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(aT) < uint32(l) {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = w & 7
	if P != 0 {
		goto h
	}
	Q = 0
i:
	x = Q + w
	y = x + l
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(aV) < uint32(y))|base.B2i32(uint32(y) < uint32(w)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	if x != 0 {
		z = x
		goto c
	}
b:
	m.StepsLeft = b - 1
	aW = Fn2611(m, c, l)
	a = m.M
	b = m.StepsLeft
	z = aW
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 0 {
		goto j
	}
	W = 0
k:
	C = c + 16
	X = W
	Y = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o != 0 {
		goto m
	}
	af = 16400
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(D) < uint32(af) {
		k = af
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(p) <= 1048575 {
		goto n
	}
	k = (int32(uint32(p)>>3) + 1048575) & 1072693248
d:
	m.StepsLeft = b - 1
	h = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	E = aX + k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	aY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(aY) < uint32(E) {
		goto p
	}
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aZ == 0 {
		goto r
	}
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	*(*int32)(unsafe.Add(a, uint32(C))) = h
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1 - 1
	j = z
t:
	m.G0 = g + 32
	if j == 0 {
		t = u
		goto a
	}
	if l1 == 0 {
		goto f
	}
	ah = l1 & 7
	ai = j + l1<<2
	if uint32(l1) < 8 {
		goto u
	}
	d = ai
	f = j
	aj = l1 & 2147483640
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(f+4))) = i
	ak = 24
	*(*int64)(unsafe.Add(a, uint32(d+ak))) = e
	al = 16
	*(*int64)(unsafe.Add(a, uint32(d+al))) = e
	am = 8
	*(*int32)(unsafe.Add(a, uint32(f+am))) = i
	*(*int64)(unsafe.Add(a, uint32(d+40))) = e
	an = 32
	*(*int64)(unsafe.Add(a, uint32(d+an))) = e
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	*(*int64)(unsafe.Add(a, uint32(d+56))) = e
	*(*int64)(unsafe.Add(a, uint32(d+48))) = e
	*(*int32)(unsafe.Add(a, uint32(f+al))) = i
	*(*int64)(unsafe.Add(a, uint32(d+72))) = e
	*(*int64)(unsafe.Add(a, uint32(d - -64))) = e
	*(*int32)(unsafe.Add(a, uint32(f+20))) = i
	*(*int64)(unsafe.Add(a, uint32(d+88))) = e
	*(*int64)(unsafe.Add(a, uint32(d+80))) = e
	*(*int32)(unsafe.Add(a, uint32(f+ak))) = i
	*(*int64)(unsafe.Add(a, uint32(d+104))) = e
	*(*int64)(unsafe.Add(a, uint32(d+96))) = e
	*(*int32)(unsafe.Add(a, uint32(f+28))) = i
	*(*int64)(unsafe.Add(a, uint32(d+120))) = e
	*(*int64)(unsafe.Add(a, uint32(d+112))) = e
	ao = f + an
	ap = d + 128
	aq = aj - am
	if aq != 0 {
		d = ap
		f = ao
		aj = aq
		goto v
	}
	if ah == 0 {
		goto f
	}
	ar = ap
	as = ao
w:
	q = ar
	F = as
	at = ah
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(q))) = aP
	au = at - 1
	if au != 0 {
		q = q + 16
		F = F + 4
		at = au
		goto x
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if uint32(l1) < 2 {
		goto y
	}
	av = base.I32_clz(l1 - 1)
z:
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(av) | a5&-256 + 256
	if v == 0 {
		goto A
	}
	aw = int32(1) << (uint(32-aQ) % 32)
	r = v + aw<<2
	ax = 0
	s = v
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 2 <= uint32(ay) {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aM = 1
	aN = ax + aM
	if aw != aN {
		r = r + 16
		ax = aN
		s = s + 4
		goto B
	}
	t = aM
a:
	m.StepsLeft = b
	return t
g:
	m.StepsLeft = b - 1
	aU = Fn2612(m, c, l)
	a = m.M
	b = m.StepsLeft
	z = aU
	goto c
h:
	Q = 8 - P
	goto i
o:
	a3 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = a4
	m.StepsLeft = b - 1
	Fn2614(m, c, g)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto t
j:
	R = *(*int32)(unsafe.Add(a, uint32(A)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = S & 7
	if T != 0 {
		goto E
	}
	U = 0
F:
	V = U + S
	if uint32(V) < uint32(R) {
		goto G
	}
	B = 0
H:
	if 16383 < uint32(B) {
		goto e
	}
	W = B
	goto k
E:
	U = 8 - T
	goto F
G:
	B = R - V
	goto H
m:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ac = (aa-ab)&7 + ab
	if uint32(ac) < uint32(Z) {
		goto I
	}
	ad = aa
J:
	ae = X + ad
	if uint32(ae) < 16384 {
		X = ae
		Y = o
		goto l
	}
	goto e
I:
	ad = Z - ac
	goto J
n:
	if uint32(p) < uint32(D) {
		goto K
	}
	ag = p
L:
	k = ag
	goto d
K:
	ag = D
	goto L
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	goto s
u:
	ar = ai
	as = j
	goto w
y:
	av = 32
	goto z
A:
	m.StepsLeft = b
	return 1
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aA = 32 - az
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = ay & -2
	H = int32(uint32(aB) >> (uint(az) % 32))
	aC = 2
	I = G + H<<(uint(aC)%32)
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aD) < uint32(aC) {
		goto M
	}
	aF = -1
	J = 1
	aG = I
	aH = H
	aI = aD
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI | K
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = (J + aH) & int32(int64(aF<<(uint(aA)%32))^int64(aF))
	N = aJ + L<<2
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(K) < uint32(aK) {
		J = J + K
		aG = N
		aH = L
		aI = aK
		goto N
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aL = N
	O = aJ + int32(1)<<(uint(32-a2)%32)<<2 + L<<4
O:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aB
	a6 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(O))) = a7
	goto D
M:
	if G != 0 {
		goto P
	}
	aE = 0
Q:
	aL = I
	O = G + aE<<2 + H<<4
	goto O
P:
	aE = int32(1) << (uint(aA) % 32)
	goto Q
}
func Fn5178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, c, aR, B, T, U, aS, d, C, aT, e, aU, V, aV, D, W int32
	var E, aW, l, n, aX, i, u, aY, X, Y, F, aZ, Z, aa, a0, ab int32
	var ac, G, a1, ad, ae, H, v, af, I, ag, J, a2, o, a3, a4, K int32
	var ah, ai, L, a5, p, q, a6, j, w, a7, aj, ak, N, a8, al, am int32
	var a9, an, ao, O, ba, ap, aq, P, x, ar, as, at, bb, r, f, bc int32
	var bd, be, bf, au, av, s, Q, bg, g, bh, y, aw, bi, bj, bk, ax int32
	var bl, ay, bm, az, bn, aA, aB, aC, aD, bo, bp, aE, aF, aG, R, bq int32
	var br, bs, aH, bt, aI, bu, bv, bw, bx, by, aJ, bz, bA, bB, h, bC int32
	var bD, bE, aK, k, bF, bG, bH, bI, aL, aM, aN int32
	var aO, z, t, bJ, A, S, aP int64
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aO&-4294967296 == -498216206336 {
		goto m
	}
	m.StepsLeft = b - 1
	aR = Fn6873(m, l0, l1, -2, l2)
	a = m.M
	b = m.StepsLeft
	B = aR
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	T = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	if B == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	d = c + 16
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = z & -4294967296
	if t <= -489626271745 {
		goto p
	}
	if t == -485331304448 {
		goto q
	}
	if t != -489626271744 {
		goto e
	}
	K = base.I32_wrap_i64(z)
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if ah&8 == 0 {
		goto r
	}
	p = ah
	q = K
s:
	if p&512 == 0 {
		r = q
		goto d
	}
	if p&2048 != 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if p&64 != 0 {
		goto u
	}
	j = a6
v:
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if p&1024 != 0 {
		goto w
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	an = (a9 + 208) & 255
	if uint32(w) < 2 {
		x = an
		goto f
	}
	ao = an
	O = j + 2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	ap = ao*10 + (ba+208)&255
	aq = O + 2
	if uint32(aq) < uint32(j+w<<1) {
		ao = ap
		O = aq
		goto x
	}
	P = ap
y:
	if P < 0 {
		r = q
		goto d
	}
	x = P
f:
	ar = 1
	r = x<<(uint(ar)%32) | ar
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
h:
	f = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	au = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if au != 0 {
		goto z
	}
A:
	s = c + 4
	Q = 0
	bg = m.G0
	g = bg - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(Q)
	m.StepsLeft = b - 1
	bh = Fn6997(m, l0, f, d, g+8)
	a = m.M
	b = m.StepsLeft
	if bh == Q {
		h = Q
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if aw == 0 {
		goto B
	}
	az = 1
	aP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	switch base.I32_wrap_i64(int64(uint64(aP)>>32))&255 - 3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	R = base.I32_wrap_i64(aP)
i:
	if R&1 == 0 {
		goto E
	}
	if aw == 4 {
		goto F
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	aH = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if aH != 0 {
		goto G
	}
	aI = 0
H:
	m.StepsLeft = b - 1
	bu = Fn7018(m, l0, aI, f, d, s)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		h = 0
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if bv != 0 {
		h = 1
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bw == 3 {
		goto I
	}
	aJ = 0
	m.StepsLeft = b - 1
	bz = Fn5900(m, l0, f, d)
	a = m.M
	b = m.StepsLeft
	if bz == aJ {
		h = aJ
		goto a
	}
J:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bB = Fn6704(m, l0, f, bA)
	a = m.M
	b = m.StepsLeft
	h = bB
a:
	m.G0 = g + 16
	if h != 0 {
		goto j
	}
	k = 0
b:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = k
	aM = bI
	aN = bH
K:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	m.G0 = c + 32
	m.StepsLeft = b
	return aL
m:
	B = base.I32_wrap_i64(aO)
	goto n
o:
	aL = 0
	aM = U
	aN = T
	goto K
q:
	r = base.I32_wrap_i64(z) | 4
	goto d
e:
	m.StepsLeft = b - 1
	bb = Fn6727(m, l0, l2, d)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto h
	}
	k = 0
	goto b
L:
	as = base.I32_wrap_i64(z)
	if as < 0 {
		goto e
	}
	at = 1
	r = as<<(uint(at)%32) | at
	goto d
p:
	if t == -541165879296 {
		goto L
	}
	if t != -498216206336 {
		goto e
	}
	C = 0
	aT = m.G0
	e = aT - 16
	m.G0 = e
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	V = e + 8
	m.StepsLeft = b - 1
	aV = Fn6869(m, l0, 3, V)
	a = m.M
	b = m.StepsLeft
	if aV == C {
		o = C
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	S = A & -4294967296
	if S != -541165879296 {
		goto M
	}
	ag = base.I32_wrap_i64(A)
	if ag < 0 {
		goto k
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag<<(uint(J)%32) | J
	o = J
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	m.G0 = e + 16
	if o != 0 {
		goto h
	}
	k = 0
	goto b
k:
	m.StepsLeft = b - 1
	a2 = Fn6727(m, l0, V, d)
	a = m.M
	b = m.StepsLeft
	o = a2
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_wrap_i64(A) | 4
	o = 1
	goto c
M:
	if S == -485331304448 {
		goto N
	}
	if S != -489626271744 {
		goto k
	}
	D = base.I32_wrap_i64(A)
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if W&8 == 0 {
		goto O
	}
	l = W
	n = D
P:
	if l&512 == 0 {
		I = n
		goto l
	}
	if l&2048 != 0 {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if l&64 != 0 {
		goto R
	}
	i = aX
S:
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if l&1024 != 0 {
		goto T
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ab = (a0 + 208) & 255
	if uint32(u) < 2 {
		v = ab
		goto g
	}
	ac = ab
	G = i + 2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ad = ac*10 + (a1+208)&255
	ae = G + 2
	if uint32(ae) < uint32(i+u<<1) {
		ac = ad
		G = ae
		goto U
	}
	H = ad
V:
	if H < 0 {
		I = n
		goto l
	}
	v = H
g:
	af = 1
	I = v<<(uint(af)%32) | af
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	o = 1
	goto c
O:
	m.StepsLeft = b - 1
	E = Fn6706(m, l0, D)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		o = C
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	l = aW
	n = E
	goto P
Q:
	v = int32(uint32(l) >> 16)
	goto g
R:
	i = n + 8
	goto S
T:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = (aY - 48) & 255
	if uint32(u) < 2 {
		v = X
		goto g
	}
	Y = X
	F = i + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	Z = Y*10 + (aZ-48)&255
	aa = F + 1
	if uint32(aa) < uint32(i+u) {
		Y = Z
		F = aa
		goto W
	}
	H = Z
	goto V
r:
	ai = 0
	m.StepsLeft = b - 1
	L = Fn6706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	if L == ai {
		k = ai
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	p = a5
	q = L
	goto s
t:
	x = int32(uint32(p) >> 16)
	goto f
u:
	j = q + 8
	goto v
w:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aj = (a7 - 48) & 255
	if uint32(w) < 2 {
		x = aj
		goto f
	}
	ak = aj
	N = j + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	al = ak*10 + (a8-48)&255
	am = N + 1
	if uint32(am) < uint32(j+w) {
		ak = al
		N = am
		goto X
	}
	P = al
	goto y
j:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bD != 0 {
		goto Y
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aK)
	k = aK
	goto b
Z:
	m.StepsLeft = b - 1
	bC = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, d, c+4)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto j
	}
	k = 0
	goto b
z:
	av = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if av != 0 {
		goto Z
	}
	goto A
B:
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ax = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if ax != 0 {
		goto aa
	}
	ay = 0
ab:
	m.StepsLeft = b - 1
	bm = Fn7018(m, l0, ay, f, d, s)
	a = m.M
	b = m.StepsLeft
	h = bm
	goto a
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bl
	goto ab
D:
	aD = 7
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(aE) < 25494368 {
		goto ac
	}
	aF = aD
ad:
	if uint32(aE) < 25494080 {
		goto ae
	}
	aG = aF
af:
	R = aG
	goto i
C:
	bn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(bn-16)))
	if aA&32 != 0 {
		goto ag
	}
	aB = 7
ah:
	if aA&64 != 0 {
		goto ai
	}
	aC = aB
aj:
	R = aC
	goto i
ag:
	aB = 6
	goto ah
ai:
	aC = 2
	goto aj
ac:
	aF = 2
	goto ad
ae:
	aG = aD
	goto af
E:
	*(*int32)(unsafe.Add(a, uint32(s))) = 10
	h = az
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(s))) = 10
	h = az
	goto a
G:
	bt = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = bt
	goto H
I:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn1165(m, bx, by)
	a = m.M
	b = m.StepsLeft
	goto J
Y:
	m.StepsLeft = b - 1
	bE = Fn1070(m, c+4, l0, f, d)
	a = m.M
	b = m.StepsLeft
	k = bE
	goto b
}
func Fn5306(m *base.Module, l0 int32, l1 int32) int32 {
	var bm uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, z, aa, i, o, bn, ab, bo, bp, bq, br, bs, ac, j, bt, bu int32
	var ad, ae, af, bv, ag, bw, f, bx, by, bz, bA, ah, ai, bB, aj, ak int32
	var A, g, bC, bD, B, bE, bF, bG, al, am, bH, C, bI, bJ, bK, an int32
	var s, bL, ao, D, ap, E, aq, F, ar, bM, as, at, au, av, d, bN int32
	var h, bO, bP, bQ, bR, bS, bT, bU, aw, bV, bW, bX, bY, bZ, G, b0 int32
	var b1, ax, H, ay, I, b2, b3, J, b4, b5, az, aA, aB, b6, aC, b7 int32
	var e, b8, b9, ca, k, K, cb, c, cc, cd, aD, aE, aF, t, u, aG int32
	var aH, aI, aJ, aK, L, v, w, aL, N, aM, ce, cf, aN, cg, p, aO int32
	var aP, aQ, aR, aS, aT, O, aU, P, aV, aW, x, aX, Q, aY, R, S int32
	var aZ, ch, ci, cj, q, a0, a1, T, a2, U, a3, l, n, ck, a4, r int32
	var a5, cl, V, a6, a7, W, cm, cn, X, co, cp, a8, a9, ba, cq, bb int32
	var bc, bd int32
	var y, be, cr, bf, bg, cs, ct, bh, cu, cv, bi, bj, bk, cw, cx, cy int64
	var Y, bl, cz int64
	_, _, _, _, _, _ = bx, by, bz, bL, bV, b0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(Z+40)))
	if y&8 != 0 {
		goto b
	}
	be = y & 7
	if base.B2i32(be == 6)|base.B2i32(be != 0) != 0 {
		goto b
	}
	if base.B2i32(y&64 == 0) == 0 {
		goto k
	}
	z = Z + 16
	if y&16 == 0 {
		goto l
	}
	aa = 32
m:
	i = *(*int32)(unsafe.Add(a, uint32(z+aa)))
	o = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(i) < uint32(o) {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	ab = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto o
	}
	j = ab
p:
	if o != 0 {
		goto q
	}
r:
	if uint32(i) <= uint32(o) {
		goto d
	}
	ad = i - o
	if ad == 0 {
		goto d
	}
	base.MemoryFill(m, o+j, int32(0), ad)
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ae+16))) = base.I64_extend_i32_u(j)
	af = ae + 40
	cr = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(af))) = cr&4294967288 | -541165879295
	if i == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = bv & -1048576
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bw != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	bx = 48
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	bz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(i)))
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(bA) < uint32(ah) {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+968))
	if bB != 0 {
		goto a
	}
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if ak == -1 {
		goto s
	}
	A = ak
t:
	if uint32(aj) < uint32(A) {
		goto a
	}
	g = ai + 832
	bC = 5
	bD = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bD+172)))
	bE = *(*int32)(unsafe.Add(a, uint32(B)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+968))
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(al)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(aj) | base.I64_extend_i32_u(A)<<32
	if bG == am {
		goto u
	}
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(bX)
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bY != 99 {
		goto a
	}
v:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(bC))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(bZ)+68))
	b0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(G)+1260)), base.Ui32(int32(2))))
	b1 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+1276)), uint32(b1))
	m.StepsLeft = b - 1
	Fn7353(m, G)
	a = m.M
	b = m.StepsLeft
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(ax+32)))
	if bf&-4294967296 != -498216206336 {
		goto b
	}
	H = base.I32_wrap_i64(bf)
	if H == 0 {
		goto b
	}
	ay = base.B2i32(j == bn)
	if ay == 0 {
		goto w
	}
	e = ax
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	k = ca + 104
	K = 0
	cb = m.G0
	c = cb - 16
	m.G0 = c
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cc == K {
		r = K
		goto e
	}
	if e != 0 {
		goto y
	}
	t = -2
z:
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aG = base.I32_wrap_i64(bh) & 255
	aH = 32 - aG
	aI = int32(1) << (uint(aH) % 32)
	if u != 0 {
		goto A
	}
	aJ = 0
B:
	aK = 2
	L = int32(uint32(t) >> (uint(aG) % 32))
	v = u + aJ<<(uint(aK)%32) + L*28
	w = u + L<<(uint(aK)%32)
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if aL == 0 {
		l = v
		n = w
		goto c
	}
	if t == aL&-2 {
		goto C
	}
	p = u
	aO = aH
	aP = aI
	bj = bh
D:
	if p != 0 {
		goto E
	}
	aQ = 0
F:
	aR = 2
	aS = -1
	aT = int32(int64(aS<<(uint(aO)%32)) ^ int64(aS))
	O = aT & (L + 1)
	aU = p + aQ<<(uint(aR)%32) + O*28
	P = p + O<<(uint(aR)%32)
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if aV == 0 {
		l = aU
		n = P
		goto c
	}
	aW = p
	x = aU
	aX = O
	Q = 2
	aY = aV
	R = P
	bk = bj
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == aY&-2 {
		goto H
	}
	q = aW
	Y = bk
I:
	if q != 0 {
		goto J
	}
	a0 = 0
K:
	a1 = 2
	T = (aX + Q) & aT
	a2 = q + a0<<(uint(a1)%32) + T*28
	U = q + T<<(uint(a1)%32)
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a3 != 0 {
		aW = q
		x = a2
		aX = T
		Q = Q + 1
		aY = a3
		R = U
		bk = Y
		goto G
	}
	l = a2
	n = U
c:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1 < uint32(ck) {
		goto L
	}
	a4 = 0
M:
	r = a4
e:
	m.G0 = c + 16
	if base.B2i32(r == 0)|ay != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a5 == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = cl
	a6 = a5 << 2
N:
	bm++
	if bm&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = a7 + 16
	bl = *(*int64)(unsafe.Add(a, uint32(W)))
	if bl&-4294967296 == -498216206336 {
		goto O
	}
	bb = 0
P:
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = base.I64_extend_i32_u(bb + j)
	bc = 4
	bd = a6 - bc
	if bd != 0 {
		V = V + bc
		a6 = bd
		goto N
	}
b:
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8589855
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 604, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
l:
	aa = 8
	goto m
o:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo+172)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+968))
	if br != 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3511(m, bs+832)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto f
	}
	j = ac
	goto p
q:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+16)))
	base.MemoryCopy(m, j, bu, o)
	goto r
s:
	A = ah
	goto t
u:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(bH)+68))
	if C != B {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+968))
	if bJ&-2 == 2 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)+112))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+3668)) = uint8(an)
	s = *(*int32)(unsafe.Add(a, uint32(C)+112))
	bL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+944))
	if ao == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+940))
	ap = ao << 2
	E = ap - 4
	aq = 28
	if E&aq != aq {
		goto Q
	}
	av = D
R:
	if uint32(E) < 28 {
		goto h
	}
	d = av
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+2316)) = uint8(h)
	bO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(bO)+2316)) = uint8(h)
	bP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(h)
	bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(h)
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+2316)) = uint8(h)
	bS = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(h)
	bT = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(bT)+2316)) = uint8(h)
	bU = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2316)) = uint8(h)
	aw = d + 32
	if aw != D+ap {
		d = aw
		goto S
	}
h:
	bV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(int32(1))))
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bW == 99 {
		goto v
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	F = D
	ar = 0 - (int32(uint32(E)>>2)+1)&7
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+2316)) = uint8(as)
	at = F + 4
	au = ar + as
	if au != 0 {
		F = at
		ar = au
		goto T
	}
	av = at
	goto R
w:
	I = H + 16
	bg = *(*int64)(unsafe.Add(a, uint32(I)))
	if bg&-4294967296 == -498216206336 {
		goto U
	}
	aC = 0
V:
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = base.I64_extend_i32_u(aC + j)
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = b7
	goto x
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 != 0 {
		goto W
	}
	J = base.I32_wrap_i64(bg)
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if b4&1 != 0 {
		goto X
	}
	az = J
Y:
	cs = *(*int64)(unsafe.Add(a, uint32(az+40)))
	if cs&24 == 16 {
		goto Z
	}
	aA = 16
aa:
	aB = aA
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB+I)))
	aC = b6
	goto V
W:
	aB = 16
	goto ab
X:
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	az = b5 & -8
	goto Y
Z:
	aA = 48
	goto aa
ac:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	cd = Fn1424(m, e, c+8)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		r = K
		goto e
	}
	aD = -2
	ct = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aE = base.I32_wrap_i64(ct) * -1640531527
	if uint32(aE) <= 1 {
		goto ae
	}
	aF = aE & aD
af:
	t = aF
	goto z
ae:
	aF = aD
	goto af
A:
	aJ = aI
	goto B
C:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if N == e {
		l = v
		n = w
		goto c
	}
	aM = 0
	if base.B2i32(e == aM)|base.B2i32(N == aM) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ce = Fn1424(m, N, c)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto i
	}
	cu = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cf = Fn1423(m, e, c+8)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto ad
	}
	cv = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cu == cv {
		l = v
		n = w
		goto c
	}
i:
	bi = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aN = 32 - base.I32_wrap_i64(bi)&255
	cg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	p = cg
	aO = aN
	aP = int32(1) << (uint(aN) % 32)
	bj = bi
	goto D
E:
	aQ = aP
	goto F
H:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S == e {
		l = x
		n = R
		goto c
	}
	aZ = 0
	if base.B2i32(e == aZ)|base.B2i32(S == aZ) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ch = Fn1424(m, S, c)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto j
	}
	cw = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ci = Fn1423(m, e, c+8)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto ac
	}
	cx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cw == cx {
		l = x
		n = R
		goto c
	}
j:
	cy = *(*int64)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	q = cj
	Y = cy
	goto I
J:
	a0 = int32(1) << (uint(32-base.I32_wrap_i64(Y)&255) % 32)
	goto K
L:
	a4 = l + 4
	goto M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm-16))))
	if cn&8 != 0 {
		goto ag
	}
	X = base.I32_wrap_i64(bl)
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if co&1 != 0 {
		goto ah
	}
	a8 = X
ai:
	cz = *(*int64)(unsafe.Add(a, uint32(a8+40)))
	if cz&24 == 16 {
		goto aj
	}
	a9 = 16
ak:
	ba = a9
al:
	cq = *(*int32)(unsafe.Add(a, uint32(ba+W)))
	bb = cq
	goto P
ag:
	ba = 16
	goto al
ah:
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	a8 = cp & -8
	goto ai
aj:
	a9 = 48
	goto ak
}
func Fn5470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, O, aR, P, s, aS, aT, aU, aV, aW, aX, aY, l, t, c, aZ int32
	var u, v, Q, a0, R, S, T, a1, w, x, U, n, V, W, X, a2 int32
	var y, a3, a4, a5, j, o, Y, h, Z, aa, ab, ac, a6, a7, ad, ae int32
	var a8, z, af, p, ag, ah, q, A, ai, aj, B, ak, al, am, C, an int32
	var ao, ap, D, E, a9, aq, ar, as, ba, at, au, bb, av, aw, bc, bd int32
	var ax, e, be, bf, bg, F, bh, ay, az, bi, aA, aB, G, f, bj, bk int32
	var H, bl, bm, bn, aC, aD, bo, I, bp, bq, br, aE, r, bs, aF, J int32
	var aG, K, aH, L, aI, bt, aJ, aK, aL, aM, d, bu, g, bv, bw, bx int32
	var by, bz, bA, bB, aN, bC, bD, bE, bF, bG, N, bH, bI, aO, k int32
	var aP, aQ int64
	_, _, _, _, _, _ = be, bf, bg, bs, bC, bH
	i = 0
	m.StepsLeft = b - 1
	O = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if O == i {
		goto k
	}
	c = O
l:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 27
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aP
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aZ&16 == 0 {
		goto m
	}
	u = l0
	v = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if Q != 0 {
		goto o
	}
	R = 8
	S = v + R
	T = *(*int32)(unsafe.Add(a, uint32(u)+36))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a1&16 != 0 {
		u = T
		v = S
		goto n
	}
	w = R
	x = S
f:
	U = c + 16
	n = w + x
	if n == 0 {
		goto b
	}
	if uint32(n) <= 536870912 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ax = 0
r:
	if ax != 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aO != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	k = i
a:
	m.StepsLeft = b
	return k
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	P = 0
	s = 40
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS+172)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+968))
	if aV != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aR+832)
	a = m.M
	b = m.StepsLeft
	switch P {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if t == 0 {
		k = i
		goto a
	}
	c = t
	goto l
g:
	goto y
c:
	t = 0
	goto g
d:
	if l != 0 {
		t = l
		goto g
	}
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	m.StepsLeft = b - 1
	aY = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	l = aY
	goto d
x:
	m.StepsLeft = b - 1
	aX = Fn1064(m, P, s)
	a = m.M
	b = m.StepsLeft
	l = aX
	goto d
w:
	m.StepsLeft = b - 1
	aW = Fn1063(m, s, 1)
	a = m.M
	b = m.StepsLeft
	l = aW
	goto d
m:
	w = 8
	x = i
	goto f
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	w = a0
	x = v
	goto f
b:
	j = l0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 2
	h = *(*int32)(unsafe.Add(a, uint32(j+4+o<<(uint(Y)%32))))
	if h != Y {
		goto B
	}
C:
	av = 1
	aw = o + av
	if aw != 8 {
		o = aw
		goto A
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bc&16 == 0 {
		ax = av
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+36))
	j = bd
	goto z
p:
	V = 1
	W = 2
	X = 3
	a2 = base.I32_div_u_s(n<<(uint(W)%32)|W, X)
	if uint32(n) < uint32(X) {
		goto D
	}
	y = V << (uint(0-base.I32_clz(a2-V)) % 32)
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a3 != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	a5 = Fn1135(m, U, y)
	a = m.M
	b = m.StepsLeft
	if a5 != 2 {
		goto b
	}
	goto q
D:
	y = 4
	goto E
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if uint32(y) <= uint32(int32(1)<<(uint(32-a4)%32)) {
		goto b
	}
	goto G
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aa = 32 - Z
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = h & 7
	if ac != 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = 192
	if a7&ad == ad {
		goto I
	}
	ae = 20
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(h+ae)))
	z = a8
h:
	af = z * -1640531527
	if uint32(af) <= 1 {
		goto K
	}
	p = af & -2
L:
	ag = int32(uint32(p) >> (uint(Z) % 32))
	ah = 2
	q = ab + ag<<(uint(ah)%32)
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(A) < uint32(ah) {
		goto M
	}
	aj = -1
	B = 1
	ak = A
	al = q
	am = ag
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | C
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = (B + am) & int32(int64(aj<<(uint(aa)%32))^int64(aj))
	ap = ao << 2
	D = an + ap
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(C) < uint32(E) {
		B = B + C
		ak = E
		al = D
		am = ao
		goto N
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aq = E
	ar = D
	as = an + int32(1)<<(uint(32-a9)%32)<<2 + ap
O:
	if aq == 1 {
		goto P
	}
	au = p
Q:
	*(*int32)(unsafe.Add(a, uint32(ar))) = au
	*(*int32)(unsafe.Add(a, uint32(as))) = j | o
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bb + 1
	goto C
H:
	if ac != 4 {
		z = h * -1640531527
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h^4)+8))
	z = a6
	goto h
I:
	ae = 28
	goto J
K:
	p = -2
	goto L
M:
	if ab != 0 {
		goto R
	}
	ai = 0
S:
	aq = A
	ar = q
	as = q + ai<<2
	goto O
R:
	ai = int32(1) << (uint(aa) % 32)
	goto S
P:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ba - at
	au = p | at
	goto Q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+32))
	be = 48
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	bg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e)+48)), base.Ui32(int32(40))))
	F = 1
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(bh) < uint32(ay) {
		k = F
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)+968))
	if bi != 0 {
		k = F
		goto a
	}
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aB == -1 {
		goto T
	}
	G = aB
U:
	if uint32(aA) < uint32(G) {
		k = F
		goto a
	}
	f = az + 832
	bj = 5
	bk = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bk+172)))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+112))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+968))
	if bm != 0 {
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2349)) = uint16(aC)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2348)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(f)+2351)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(f)+2340)) = base.I64_extend_i32_u(aA) | base.I64_extend_i32_u(G)<<32
	if bn == aD {
		goto V
	}
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2316)) = uint8(bE)
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3196))))
	if bF != 99 {
		goto e
	}
W:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+3196)), uint32(bj))
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bH = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(N)+1260)), base.Ui32(int32(2))))
	bI = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N)+1276)), uint32(bI))
	m.StepsLeft = b - 1
	Fn7353(m, N)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b
	return 1
T:
	G = ay
	goto U
V:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	if I != H {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+968))
	if bq&-2 == 2 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)+112))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+3668)) = uint8(aE)
	r = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+4020)), base.Ui32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+944))
	if aF == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+940))
	aG = aF << 2
	K = aG - 4
	aH = 28
	if K&aH != aH {
		goto X
	}
	aM = J
Y:
	if uint32(K) < 28 {
		goto j
	}
	d = aM
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(bu)+2316)) = uint8(g)
	bv = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(bv)+2316)) = uint8(g)
	bw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2316)) = uint8(g)
	bx = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(bx)+2316)) = uint8(g)
	by = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(by)+2316)) = uint8(g)
	bz = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(bz)+2316)) = uint8(g)
	bA = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(bA)+2316)) = uint8(g)
	bB = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(bB)+2316)) = uint8(g)
	aN = d + 32
	if aN != J+aG {
		d = aN
		goto Z
	}
j:
	bC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+4020)), base.Ui32(int32(1))))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3196))))
	if bD == 99 {
		goto W
	}
	goto e
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
X:
	L = J
	aI = 0 - (int32(uint32(K)>>2)+1)&7
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bt)+2316)) = uint8(aJ)
	aK = L + 4
	aL = aI + aJ
	if aL != 0 {
		L = aK
		aI = aL
		goto aa
	}
	aM = aK
	goto Y
t:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn5661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, bc, an, c, bd, be, E, ao, bf, F, e, j, bg, bh, ap, aq int32
	var ar, bi, bj, bk, as, bl, bm, bn, at, k, f, s, G, bo, bp, o int32
	var p, au, av, bq, g, br, bs, bt, aw, t, ax, ay, H, bu, az, bv int32
	var h, bw, aA, l, aB, bx, by, bz, aC, bA, aD, bB, u, q, d, i int32
	var n, aE, I, bC, J, aF, r, aG, v, K, w, L, N, aH, aI, bD int32
	var aJ, aK, aL, aM, O, aN, P, Q, aO, aP, aQ, R, aR, S, T, x int32
	var y, z, U, aS, aT, aU, bE, aV, V, aW, aX, aY, W, X, Y, Z int32
	var aa, A, B, aZ, a0, a1, ab, ac, ad, ae, af, C, D, a2, a3, a4 int32
	var ag, ah, ai, a5, bF, a6, aj, bG, ak, a7, a8, bH, bI, bJ, bK, a9 int32
	var ba, bL, bb, bM, bN, al, bO, bP, bQ, bR int32
	am = 0
	bc = m.G0
	an = 48
	c = bc - an
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	be = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + an
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = be
	E = c + 24
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ao != bf {
		goto l
	}
m:
	a6 = 16
	if uint32(l3) <= uint32(a6) {
		goto n
	}
	ak = a6
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bH == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 36
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bK
	m.StepsLeft = b - 1
	ba = Fn5879(m, l0, l2, a7, c+44)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto q
	}
	bb = a9
r:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	al = bb
f:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	m.G0 = c + 48
	m.StepsLeft = b
	return al
s:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = c + 8
	e = ao
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if j&7 == 0 {
		h = j
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) < uint32(bg) {
		h = j
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(bh+e<<2)))
	if ap&1 == 0 {
		h = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap & -4
	aq = c + 12
	if j&8 != 0 {
		goto u
	}
	ar = 1
v:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(e) < uint32(bi) {
		k = ar
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(e) < uint32(bj) {
		k = 2
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(e) < uint32(bk) {
		k = 3
		goto b
	}
	if j&32 != 0 {
		goto w
	}
	as = 4
x:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(e) < uint32(bl) {
		k = as
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(e) < uint32(bm) {
		k = 5
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(e) < uint32(bn) {
		goto y
	}
	at = 8
z:
	k = at
b:
	if uint32(k-4) < 5 {
		goto A
	}
	f = 6
B:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	G = c + 28
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
	if uint32(s) < uint32(bo) {
		goto C
	}
	if uint32(s) < 16777215 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607612
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto m
c:
	if h&7 == 0 {
		goto F
	}
	aA = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(h&1 == aA)|base.B2i32(uint32(aB) <= uint32(l)) == aA {
		goto G
	}
H:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(bz+l<<2)))
	if aC&1 != 0 {
		goto I
	}
	aD = 0
	if base.B2i32(h&2 == aD)|(base.B2i32(h&8 == aD)|base.B2i32(uint32(aC) < 4))&base.B2i32(uint32(l) < uint32(aB)) != 0 {
		u = l
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bB + 1
	u = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = u + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if q&16 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d == i {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if q&7 == 0 {
		goto J
	}
	aF = q & 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+42)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q&2 == 0 {
		goto K
	}
	aR = q & 8
	S = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aF != 0 {
		goto L
	}
	if aR != 0 {
		goto M
	}
	ae = d
	af = n + d<<2
	C = S
	D = r
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 3 < uint32(a2) {
		goto a
	}
	if a2&1 != 0 {
		goto O
	}
	if uint32(ae) < uint32(v) {
		ag = C
		ah = D
		goto g
	}
	a4 = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = a4
	ag = a4
	ah = D
g:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ai
	if ai != i {
		ae = ai
		af = af + 4
		C = ag
		D = ah
		goto N
	}
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a5 != bF {
		e = a5
		goto t
	}
	goto E
u:
	ar = 3
	goto v
w:
	as = 6
	goto x
y:
	at = 7
	goto z
A:
	f = 2
	goto B
h:
	if az == 0 {
		goto P
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	h = bv
	goto c
C:
	m.StepsLeft = b - 1
	bp = Fn5464(m, l0, E, aq, F, f, s, G)
	a = m.M
	b = m.StepsLeft
	az = bp
	goto h
D:
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if p&1 == 0 {
		goto Q
	}
R:
	g = o | 4
d:
	if f&28 != 4 {
		goto S
	}
	t = g
T:
	if f&1 != 0 {
		H = t
		goto i
	}
	ax = t | 8192
	if f&4 != 0 {
		goto U
	}
	ay = ax
V:
	if f&8 == 0 {
		H = ay
		goto i
	}
	H = ax
i:
	*(*int32)(unsafe.Add(a, uint32(G))) = H | f<<3&16
	m.StepsLeft = b - 1
	bu = Fn5461(m, l0, E, aq, F, f&255|s<<8)
	a = m.M
	b = m.StepsLeft
	az = bu
	goto h
Q:
	au = p & 6
	if au != 0 {
		goto W
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bq&2 == 0 {
		g = o
		goto d
	}
	goto R
W:
	if au != 4 {
		g = o
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p&-8)+4))
	if base.B2i32(9 < uint32(av))|base.B2i32(int32(1)<<(uint(av)%32)&769 == 0) != 0 {
		g = o
		goto d
	}
	g = o | 8
	goto d
S:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[37])))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+1476))
	if p == bt {
		goto X
	}
	aw = g | 512
Y:
	t = aw
	goto T
X:
	aw = g
	goto Y
U:
	ay = t
	goto V
P:
	al = 0
	goto f
F:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = bw
	goto e
G:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+42)))
	by = bx + 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+42)) = uint16(by)
	goto H
I:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = bA + 1
	u = l
	goto e
J:
	aE = d
	I = n + d<<2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 3 < uint32(bC) {
		goto a
	}
	J = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = J
	if J != i {
		aE = J
		I = I + 4
		goto Z
	}
	goto a
K:
	if aF != 0 {
		goto aa
	}
	aN = d
	P = n + d<<2
	Q = r
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 3 < uint32(aO) {
		goto a
	}
	if aO&1 != 0 {
		goto ac
	}
	aQ = Q
ad:
	R = aN + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = R
	if R != i {
		aN = R
		P = P + 4
		Q = aQ
		goto ab
	}
	goto a
aa:
	K = d
	w = n + d<<2
	L = r
	N = aG
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 3 < uint32(aH) {
		goto a
	}
	if uint32(K) < uint32(v) {
		goto af
	}
	aJ = N
	aK = aH
ag:
	if aK&1 != 0 {
		goto ah
	}
	aM = L
ai:
	O = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = O
	if O != i {
		K = O
		w = w + 4
		L = aM
		N = aJ
		goto ae
	}
	goto a
af:
	aI = N + 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+42)) = uint16(aI)
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = aI
	aK = bD
	goto ag
ah:
	aL = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = aL
	aM = aL
	goto ai
ac:
	aP = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = aP
	aQ = aP
	goto ad
L:
	T = d
	x = n + d<<2
	y = S
	z = r
	U = aG
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 3 < uint32(aS) {
		goto a
	}
	aT = base.B2i32(uint32(v) <= uint32(T))
	if aT == 0 {
		goto ak
	}
	aV = U
	V = aS
al:
	if V&1 != 0 {
		goto am
	}
	aX = 0
	if base.B2i32(aT == aX)&(base.B2i32(aR == aX)|base.B2i32(uint32(V) < 4)) != 0 {
		W = y
		X = z
		goto j
	}
	aY = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aY
	W = aY
	X = z
j:
	Y = T + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = Y
	if Y != i {
		T = Y
		x = x + 4
		y = W
		z = X
		U = aV
		goto aj
	}
	goto a
ak:
	aU = U + 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+42)) = uint16(aU)
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = aU
	V = bE
	goto al
am:
	aW = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = aW
	W = y
	X = aW
	goto j
M:
	Z = d
	aa = n + d<<2
	A = S
	B = r
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 3 < uint32(aZ) {
		goto a
	}
	if aZ&1 != 0 {
		goto ao
	}
	if uint32(Z) < uint32(v) {
		ab = A
		ac = B
		goto k
	}
	a1 = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = a1
	ab = a1
	ac = B
k:
	ad = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ad
	if ad != i {
		Z = ad
		aa = aa + 4
		A = ab
		B = ac
		goto an
	}
	goto a
ao:
	a0 = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = a0
	ab = A
	ac = a0
	goto k
O:
	a3 = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = a3
	ag = C
	ah = a3
	goto g
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[38]))))
	if base.B2i32(27 < uint32(aj))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(aj)%32))&1 == 0) != 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[39])))
	ak = bG
	goto o
p:
	m.StepsLeft = b - 1
	bI = Fn5881(m, l0, l2, a7, 0, ak, a8)
	a = m.M
	b = m.StepsLeft
	al = bI
	goto f
q:
	m.StepsLeft = b - 1
	bL = Fn5880(m, l0, ba, ak, E, bJ, a8, 0)
	a = m.M
	b = m.StepsLeft
	bb = bL
	goto r
}
func Fn5777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, n, ab, ac, g, D, o, ad, E, F, h, j, ae, p, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, q, aq, i, k, ar, r int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, c, l, e, G, s, f int32
	var H, aC, aD, I, t, u, v, J, aE, aF, aG, aH, aI, K, L, N int32
	var w, x, aJ, y, z, O, A, P, Q int32
	var R, S, T, U, V, B, W, X, Y, Z, aa, aK, aL int64
	switch l1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	R = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if R&-4294967296 == -498216206336 {
		goto j
	}
	P = 1
k:
	Q = P
l:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(Q) | -515396075520
	m.StepsLeft = b
	return 1
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
j:
	n = base.I32_wrap_i64(R)
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if ab&1 != 0 {
		goto m
	}
	g = n
n:
	D = 32
	S = *(*int64)(unsafe.Add(a, uint32(d+D)))
	o = base.I32_wrap_i64(S)
	ad = *(*int32)(unsafe.Add(a, uint32(g+D)))
	if uint32(ad) <= uint32(o) {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+24)))
	B = *(*int64)(unsafe.Add(a, uint32(ap+o<<4)))
	q = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(q-16)))
	W = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(W) < 18446743571198377984 {
		goto a
	}
	i = base.I32_wrap_i64(W)
	k = i & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if ar != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+32))
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if as == 0 {
		goto a
	}
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(at)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if au == 1 {
		goto p
	}
q:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, az, i, aB)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(q))) = B
	if uint64(B) < 18446743571198377984 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B)&-1048576)))
	if c == 0 {
		goto c
	}
	l = 1
	e = int32(uint32(aq) >> 21)
	G = *(*int32)(unsafe.Add(a, uint32(c)+188))
	s = C | l
	if G != s {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(f) {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+196))
	I = aD + f
	if uint32(I) < uint32(e) {
		goto d
	}
	t = e + l
	u = I
s:
	if uint32(e) < uint32(f) {
		goto t
	}
	v = f
u:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = v
	if uint32(t) < uint32(u) {
		goto v
	}
	J = t
w:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = J - v
c:
	K = 32
	L = d + K
	X = 1
	Y = S + X
	Z = 4294967295
	aa = -541165879296
	*(*int64)(unsafe.Add(a, uint32(L))) = Y&Z | aa
	N = d + 40
	aK = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(N))) = (aK+X)&Z | aa
	w = base.I32_wrap_i64(Y)
	x = *(*int32)(unsafe.Add(a, uint32(g+K)))
	if uint32(x) <= uint32(w) {
		A = w
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	y = w
	z = aJ + o<<4 + 16
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int64)(unsafe.Add(a, uint32(z)))
	if aL != -506806140922 {
		A = y
		goto f
	}
	O = y + 1
	if x != O {
		y = O
		z = z + 16
		goto x
	}
	A = x
f:
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(A) | -541165879296
	P = 0
	goto k
m:
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	g = ac & -8
	goto n
o:
	T = *(*int64)(unsafe.Add(a, uint32(d+48)))
	U = *(*int64)(unsafe.Add(a, uint32(d+56)))
	*(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(T)))) = U & 4294967295
	E = base.I32_wrap_i64(U)
	if E != 0 {
		goto y
	}
z:
	F = d + 16
	V = *(*int64)(unsafe.Add(a, uint32(F)))
	if uint64(V) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(V)
	j = h & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if ae != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if af == 0 {
		goto b
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ag)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ah == 1 {
		goto A
	}
B:
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, am, h, ao)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(F))) = -523986010112
	Q = 1
	goto l
y:
	*(*int64)(unsafe.Add(a, uint32(E+48))) = T & 4294967295
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	if aj != al {
		goto b
	}
	goto B
p:
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+68))
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax+172)))
	if aw != ay {
		goto a
	}
	goto q
d:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aE != 1 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if aF != 0 {
		goto e
	}
	if G != 0 {
		goto C
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aH) < uint32(aI) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
e:
	goto c
r:
	H = e + l
	if uint32(H) < uint32(f) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+196))
	t = H
	u = aC + f
	goto s
t:
	v = e
	goto u
v:
	J = u
	goto w
D:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	aG = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto D
	}
	goto g
	goto g
}
func Fn5836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, c, aK, A, p, aL, aM, q, B, Y, j, C, Z, aa, ab, ac int32
	var D, ad, h, ae, af, k, aN, ag, E, g, d, ah, aO, r, ai, F int32
	var aj, ak, G, al, am, H, i, I, aP, aQ, J, s, an, aR, t, ao int32
	var u, ap, v, K, aq, aS, aT, L, aU, aV, ar, as, N, at, O, P int32
	var au, av, aW, aw, aX, ax, ay, Q, R, aY, w, S, aZ, l, n, T int32
	var az, aA, aB, aC, U, aD, x, a0, a1, a2, V, a3, a4, a5, aE, aF int32
	var a6, W, a7, a8, X, a9, ba, aG, y int32
	var f, z, aH, bb, bc, bd, be, e, o, aI int64
	var bf float64
	aJ = m.G0
	c = aJ - 128
	m.G0 = c
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	p = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if p == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+40)))
	q = 0
	B = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int64)(unsafe.Add(a, uint32(B)))
	z = f & -4294967296
	if 18446743536838639616 <= uint64(f) {
		goto n
	}
	if z == -541165879296 {
		goto o
	}
	Y = 0
	if 18446743528248705023 < uint64(f) {
		h = Y
		goto a
	}
	j = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(j) < 1023)|base.B2i32(1082 < uint32(j)) != 0 {
		h = Y
		goto a
	}
	C = (j - 1023) & 65535
	Z = 52
	if 1076 <= uint32(j) {
		goto p
	}
	aH = int64(uint64(f) >> (uint(base.I64_extend_i32_u(Z-C)) % 64))
q:
	aa = base.I32_wrap_i64(aH)
	ab = 1
	ac = ab << (uint(C) % 32)
	if uint32(j) < 1031 {
		goto r
	}
	D = aa
s:
	if f < 0 {
		goto t
	}
	ad = D
u:
	h = ad
a:
	*(*uint8)(unsafe.Add(a, uint32(q+aM))) = uint8(h)
	ae = 1
	af = q + ae
	if p != af {
		q = af
		B = B + 8
		goto m
	}
	y = ae
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return y
e:
	if k == p {
		y = 1
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	E = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	g = p - k
	if 9 <= uint32(g) {
		goto v
	}
	ar = E
	as = ag
w:
	N = 3
	at = A + k<<(uint(N)%32)
	O = at
	P = ar + as<<(uint(N)%32)
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(P))) = bd
	au = 8
	av = O + au
	if uint32(av) < uint32(at+g<<(uint(N)%32)) {
		O = av
		P = P + au
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aw = aW + g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	if aw == 0 {
		goto y
	}
	ax = c + 16
	ay = 0
	Q = ay
	R = ay
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	be = *(*int64)(unsafe.Add(a, uint32(aY+Q)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = be
	w = c + 7
	S = 0
	aZ = m.G0
	l = aZ - 16
	m.G0 = l
	e = *(*int64)(unsafe.Add(a, uint32(ax)))
	o = e & -4294967296
	if 18446743536838639616 <= uint64(e) {
		goto A
	}
	if o == -541165879296 {
		goto B
	}
	if 18446743528248705023 < uint64(e) {
		x = S
		goto c
	}
	n = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if base.B2i32(uint32(n) < 1023)|base.B2i32(1082 < uint32(n)) != 0 {
		x = S
		goto c
	}
	T = (n - 1023) & 65535
	az = 52
	if 1076 <= uint32(n) {
		goto C
	}
	aI = int64(uint64(e) >> (uint(base.I64_extend_i32_u(az-T)) % 64))
D:
	aA = base.I32_wrap_i64(aI)
	aB = 1
	aC = aB << (uint(T) % 32)
	if uint32(n) < 1031 {
		goto E
	}
	U = aA
F:
	if e < 0 {
		goto G
	}
	aD = U
H:
	x = aD
c:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
d:
	V = 1
f:
	m.G0 = l + 16
	if V == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+40)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(a4+k+R))) = uint8(a5)
	aE = 1
	aF = R + aE
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aF) < uint32(a6) {
		Q = Q + 8
		R = aF
		goto z
	}
	W = aE
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	X = W
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aG == E {
		y = X
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	y = X
	goto b
l:
	k = 0
	goto e
n:
	if base.B2i32(z == -532575944704)|base.B2i32(z == -523986010112) != 0 {
		h = 0
		goto a
	}
	if z != -515396075520 {
		k = q
		goto e
	}
	h = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto a
o:
	h = base.I32_wrap_i64(f)
	goto a
p:
	aH = f << (uint(base.I64_extend_i32_u(C-Z)) % 64)
	goto q
r:
	D = int32(int64(aa&(ac-ab)) + int64(ac))
	goto s
t:
	ad = 0 - D
	goto u
v:
	d = c + 40
	ah = c + 64
	if g == 1 {
		goto K
	}
L:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = 1
	if g == ai {
		goto M
	}
	G = g + r
	if base.B2i32(uint32(G) < uint32(g))|base.B2i32(134217727 < uint32(G)) != 0 {
		H = 0
		goto h
	}
	al = 1
	am = 3
	H = int32(uint32(al<<(uint(0-base.I32_clz(G<<(uint(am)%32)-al))%32)) >> (uint(am) % 32))
h:
	i = H
i:
	if i == 0 {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ != ah {
		goto O
	}
	J = i
P:
	m.StepsLeft = b - 1
	s = Fn163(m, d, J)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto Q
	}
R:
	L = base.B2i32(s != 0)
j:
	if L == 0 {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ar = aV
	as = aU
	goto w
O:
	m.StepsLeft = b - 1
	u = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto T
	}
U:
	L = base.B2i32(u != 0)
	goto j
K:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO == ah {
		J = 16
		goto P
	}
	goto L
M:
	if r == 0 {
		H = ai
		goto h
	}
	if 134217727 < uint32(r) {
		i = 0
		goto i
	}
	F = 1
	aj = r << (uint(F) % 32)
	ak = aj << 3
	i = base.B2i32(7 < uint32(F<<(uint(0-base.I32_clz(ak-F))%32)-ak)) | aj
	goto i
N:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I&1 != 0 {
		goto V
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+74)) = uint8(aP)
W:
	L = 0
	goto j
V:
	m.StepsLeft = b - 1
	Fn6732(m, I&-2)
	a = m.M
	b = m.StepsLeft
	goto W
Q:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = t + an
	if !(uint32(ao) < uint32(an+aR<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
		goto R
	}
	bb = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(t+s))) = bb
	t = t + 8
	goto X
T:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = 0
	K = ap
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = v + ap
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(aq) < uint32(K+aS<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, K)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		goto U
	}
	bc = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(v+u))) = bc
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = v + 8
	K = aT
	goto Y
S:
	X = 0
	goto J
y:
	W = 1
	goto g
I:
	W = 0
	goto g
Z:
	if o == -489626271744 {
		goto aa
	}
	m.StepsLeft = b - 1
	a1 = Fn1672(m, l0, ax, l+8)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto k
	}
	V = 0
	goto f
A:
	if base.B2i32(o == -532575944704)|base.B2i32(o == -523986010112) != 0 {
		x = S
		goto c
	}
	if o != -515396075520 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(base.B2i32(base.I32_wrap_i64(e) != 0))
	goto d
B:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(e)
	goto d
C:
	aI = e << (uint(base.I64_extend_i32_u(T-az)) % 64)
	goto D
E:
	U = int32(int64(aA&(aC-aB)) + int64(aC))
	goto F
G:
	aD = 0 - U
	goto H
k:
	bf = *(*float64)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	a2 = Fn5863(m, bf)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a2)
	goto d
aa:
	m.StepsLeft = b - 1
	a0 = Fn1806(m, l0, base.I32_wrap_i64(e), l+8)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto k
	}
	V = 0
	goto f
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, c, aK, A, p, aL, aM, q, B, Y, j, C, Z, aa, ab, ac int32
	var D, ad, h, ae, af, k, aN, ag, E, g, d, ah, aO, r, ai, F int32
	var aj, ak, G, al, am, H, i, I, aP, aQ, J, s, an, aR, t, ao int32
	var u, ap, v, K, aq, aS, aT, L, aU, aV, ar, as, N, at, O, P int32
	var au, av, aW, aw, aX, ax, ay, Q, R, aY, w, S, aZ, l, n, T int32
	var az, aA, aB, aC, U, aD, x, a0, a1, a2, V, a3, a4, a5, aE, aF int32
	var a6, W, a7, a8, X, a9, ba, aG, y int32
	var f, z, aH, bb, bc, bd, be, e, o, aI int64
	var bf float64
	aJ = m.G0
	c = aJ - 128
	m.G0 = c
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	p = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if p == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+40)))
	q = 0
	B = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int64)(unsafe.Add(a, uint32(B)))
	z = f & -4294967296
	if 18446743536838639616 <= uint64(f) {
		goto n
	}
	if z == -541165879296 {
		goto o
	}
	Y = 0
	if 18446743528248705023 < uint64(f) {
		h = Y
		goto a
	}
	j = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(j) < 1023)|base.B2i32(1082 < uint32(j)) != 0 {
		h = Y
		goto a
	}
	C = (j - 1023) & 65535
	Z = 52
	if 1076 <= uint32(j) {
		goto p
	}
	aH = int64(uint64(f) >> (uint(base.I64_extend_i32_u(Z-C)) % 64))
q:
	aa = base.I32_wrap_i64(aH)
	ab = 1
	ac = ab << (uint(C) % 32)
	if uint32(j) < 1031 {
		goto r
	}
	D = aa
s:
	if f < 0 {
		goto t
	}
	ad = D
u:
	h = ad
a:
	*(*uint8)(unsafe.Add(a, uint32(q+aM))) = uint8(h)
	ae = 1
	af = q + ae
	if p != af {
		q = af
		B = B + 8
		goto m
	}
	y = ae
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return y
e:
	if k == p {
		y = 1
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	E = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	g = p - k
	if 9 <= uint32(g) {
		goto v
	}
	ar = E
	as = ag
w:
	N = 3
	at = A + k<<(uint(N)%32)
	O = at
	P = ar + as<<(uint(N)%32)
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(P))) = bd
	au = 8
	av = O + au
	if uint32(av) < uint32(at+g<<(uint(N)%32)) {
		O = av
		P = P + au
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aw = aW + g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX
	if aw == 0 {
		goto y
	}
	ax = c + 16
	ay = 0
	Q = ay
	R = ay
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	be = *(*int64)(unsafe.Add(a, uint32(aY+Q)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = be
	w = c + 7
	S = 0
	aZ = m.G0
	l = aZ - 16
	m.G0 = l
	e = *(*int64)(unsafe.Add(a, uint32(ax)))
	o = e & -4294967296
	if 18446743536838639616 <= uint64(e) {
		goto A
	}
	if o == -541165879296 {
		goto B
	}
	if 18446743528248705023 < uint64(e) {
		x = S
		goto c
	}
	n = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if base.B2i32(uint32(n) < 1023)|base.B2i32(1082 < uint32(n)) != 0 {
		x = S
		goto c
	}
	T = (n - 1023) & 65535
	az = 52
	if 1076 <= uint32(n) {
		goto C
	}
	aI = int64(uint64(e) >> (uint(base.I64_extend_i32_u(az-T)) % 64))
D:
	aA = base.I32_wrap_i64(aI)
	aB = 1
	aC = aB << (uint(T) % 32)
	if uint32(n) < 1031 {
		goto E
	}
	U = aA
F:
	if e < 0 {
		goto G
	}
	aD = U
H:
	x = aD
c:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
d:
	V = 1
f:
	m.G0 = l + 16
	if V == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+40)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(a4+k+R))) = uint8(a5)
	aE = 1
	aF = R + aE
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aF) < uint32(a6) {
		Q = Q + 8
		R = aF
		goto z
	}
	W = aE
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	X = W
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aG == E {
		y = X
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	y = X
	goto b
l:
	k = 0
	goto e
n:
	if base.B2i32(z == -532575944704)|base.B2i32(z == -523986010112) != 0 {
		h = 0
		goto a
	}
	if z != -515396075520 {
		k = q
		goto e
	}
	h = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto a
o:
	h = base.I32_wrap_i64(f)
	goto a
p:
	aH = f << (uint(base.I64_extend_i32_u(C-Z)) % 64)
	goto q
r:
	D = int32(int64(aa&(ac-ab)) + int64(ac))
	goto s
t:
	ad = 0 - D
	goto u
v:
	d = c + 40
	ah = c + 64
	if g == 1 {
		goto K
	}
L:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = 1
	if g == ai {
		goto M
	}
	G = g + r
	if base.B2i32(uint32(G) < uint32(g))|base.B2i32(134217727 < uint32(G)) != 0 {
		H = 0
		goto h
	}
	al = 1
	am = 3
	H = int32(uint32(al<<(uint(0-base.I32_clz(G<<(uint(am)%32)-al))%32)) >> (uint(am) % 32))
h:
	i = H
i:
	if i == 0 {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ != ah {
		goto O
	}
	J = i
P:
	m.StepsLeft = b - 1
	s = Fn163(m, d, J)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto Q
	}
R:
	L = base.B2i32(s != 0)
j:
	if L == 0 {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ar = aV
	as = aU
	goto w
O:
	m.StepsLeft = b - 1
	u = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto T
	}
U:
	L = base.B2i32(u != 0)
	goto j
K:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO == ah {
		J = 16
		goto P
	}
	goto L
M:
	if r == 0 {
		H = ai
		goto h
	}
	if 134217727 < uint32(r) {
		i = 0
		goto i
	}
	F = 1
	aj = r << (uint(F) % 32)
	ak = aj << 3
	i = base.B2i32(7 < uint32(F<<(uint(0-base.I32_clz(ak-F))%32)-ak)) | aj
	goto i
N:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I&1 != 0 {
		goto V
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+74)) = uint8(aP)
W:
	L = 0
	goto j
V:
	m.StepsLeft = b - 1
	Fn6732(m, I&-2)
	a = m.M
	b = m.StepsLeft
	goto W
Q:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = t + an
	if !(uint32(ao) < uint32(an+aR<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
		goto R
	}
	bb = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(t+s))) = bb
	t = t + 8
	goto X
T:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = 0
	K = ap
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = v + ap
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(aq) < uint32(K+aS<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, K)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		goto U
	}
	bc = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(v+u))) = bc
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = v + 8
	K = aT
	goto Y
S:
	X = 0
	goto J
y:
	W = 1
	goto g
I:
	W = 0
	goto g
Z:
	if o == -489626271744 {
		goto aa
	}
	m.StepsLeft = b - 1
	a1 = Fn1672(m, l0, ax, l+8)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto k
	}
	V = 0
	goto f
A:
	if base.B2i32(o == -532575944704)|base.B2i32(o == -523986010112) != 0 {
		x = S
		goto c
	}
	if o != -515396075520 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(base.B2i32(base.I32_wrap_i64(e) != 0))
	goto d
B:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(e)
	goto d
C:
	aI = e << (uint(base.I64_extend_i32_u(T-az)) % 64)
	goto D
E:
	U = int32(int64(aA&(aC-aB)) + int64(aC))
	goto F
G:
	aD = 0 - U
	goto H
k:
	bf = *(*float64)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	a2 = Fn5864(m, bf)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a2)
	goto d
aa:
	m.StepsLeft = b - 1
	a0 = Fn1806(m, l0, base.I32_wrap_i64(e), l+8)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto k
	}
	V = 0
	goto f
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aL, c, aM, A, p, aN, aO, B, C, D, aa, j, E, ab, ac int32
	var ad, ae, F, af, h, ag, ah, k, aP, G, g, d, ai, aQ, q, aj int32
	var H, ak, al, I, am, an, J, i, K, aR, aS, L, r, ao, aT, s int32
	var ap, t, aq, u, N, ar, aU, aV, O, aW, aX, as, at, P, au, Q int32
	var R, av, aw, aY, ax, aZ, ay, az, S, T, aA, a0, v, U, a1, l int32
	var n, V, aB, aC, aD, aE, W, aF, w, a2, a3, a4, X, a5, a6, a7 int32
	var aG, aH, a8, Y, a9, ba, Z, bb, bc, aI, x int32
	var f, y, aJ, bd, be, bf, bg, e, o, aK int64
	var bh float64
	z = 0
	aL = m.G0
	c = aL - 128
	m.G0 = c
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	p = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if p == z {
		k = z
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+40)))
	B = A
	C = aO
	D = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int64)(unsafe.Add(a, uint32(B)))
	y = f & -4294967296
	if 18446743536838639616 <= uint64(f) {
		goto m
	}
	if y == -541165879296 {
		goto n
	}
	aa = 0
	if 18446743528248705023 < uint64(f) {
		h = aa
		goto a
	}
	j = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(j) < 1023)|base.B2i32(1090 < uint32(j)) != 0 {
		h = aa
		goto a
	}
	E = (j - 1023) & 65535
	ab = 52
	if 1076 <= uint32(j) {
		goto o
	}
	aJ = int64(uint64(f) >> (uint(base.I64_extend_i32_u(ab-E)) % 64))
p:
	ac = base.I32_wrap_i64(aJ)
	ad = 1
	ae = ad << (uint(E) % 32)
	if uint32(j) < 1039 {
		goto q
	}
	F = ac
r:
	if f < 0 {
		goto s
	}
	af = F
t:
	h = af
a:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(h)
	ag = 1
	ah = D + ag
	if p != ah {
		B = B + 8
		C = C + 2
		D = ah
		goto l
	}
	x = ag
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return x
e:
	if k == p {
		x = 1
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	G = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	g = p - k
	if 9 <= uint32(g) {
		goto u
	}
	as = G
	at = 0
v:
	P = 3
	au = A + k<<(uint(P)%32)
	Q = at<<(uint(P)%32) + as
	R = au
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = bf
	av = 8
	aw = R + av
	if uint32(aw) < uint32(au+g<<(uint(P)%32)) {
		Q = Q + av
		R = aw
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ax = aY + g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	if ax == 0 {
		goto x
	}
	ay = c + 16
	az = 0
	S = az
	T = k << 1
	aA = az
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = *(*int64)(unsafe.Add(a, uint32(a0+S)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg
	v = c + 6
	U = 0
	a1 = m.G0
	l = a1 - 16
	m.G0 = l
	e = *(*int64)(unsafe.Add(a, uint32(ay)))
	o = e & -4294967296
	if 18446743536838639616 <= uint64(e) {
		goto z
	}
	if o == -541165879296 {
		goto A
	}
	if 18446743528248705023 < uint64(e) {
		w = U
		goto c
	}
	n = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if base.B2i32(uint32(n) < 1023)|base.B2i32(1090 < uint32(n)) != 0 {
		w = U
		goto c
	}
	V = (n - 1023) & 65535
	aB = 52
	if 1076 <= uint32(n) {
		goto B
	}
	aK = int64(uint64(e) >> (uint(base.I64_extend_i32_u(aB-V)) % 64))
C:
	aC = base.I32_wrap_i64(aK)
	aD = 1
	aE = aD << (uint(V) % 32)
	if uint32(n) < 1039 {
		goto D
	}
	W = aC
E:
	if e < 0 {
		goto F
	}
	aF = W
G:
	w = aF
c:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
d:
	X = 1
f:
	m.G0 = l + 16
	if X == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+40)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	*(*uint16)(unsafe.Add(a, uint32(a6+T))) = uint16(a7)
	aG = 1
	aH = aA + aG
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aH) < uint32(a8) {
		S = S + 8
		T = T + 2
		aA = aH
		goto y
	}
	Y = aG
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	Z = Y
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aI == G {
		x = Z
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	x = Z
	goto b
m:
	if base.B2i32(y == -532575944704)|base.B2i32(y == -523986010112) != 0 {
		h = 0
		goto a
	}
	if y != -515396075520 {
		k = D
		goto e
	}
	h = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto a
n:
	h = base.I32_wrap_i64(f)
	goto a
o:
	aJ = f << (uint(base.I64_extend_i32_u(E-ab)) % 64)
	goto p
q:
	F = int32(int64(ac&(ae-ad)) + int64(ae))
	goto r
s:
	af = 0 - F
	goto t
u:
	d = c + 40
	ai = c + 64
	if g == 1 {
		goto J
	}
K:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = 1
	if g == aj {
		goto L
	}
	I = g + q
	if base.B2i32(uint32(I) < uint32(g))|base.B2i32(134217727 < uint32(I)) != 0 {
		J = 0
		goto h
	}
	am = 1
	an = 3
	J = int32(uint32(am<<(uint(0-base.I32_clz(I<<(uint(an)%32)-am))%32)) >> (uint(an) % 32))
h:
	i = J
i:
	if i == 0 {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aS != ai {
		goto N
	}
	L = i
O:
	m.StepsLeft = b - 1
	r = Fn163(m, d, L)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto P
	}
Q:
	O = base.B2i32(r != 0)
j:
	if O == 0 {
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	as = aW
	at = aX
	goto v
N:
	m.StepsLeft = b - 1
	t = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto S
	}
T:
	O = base.B2i32(t != 0)
	goto j
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ == ai {
		L = 16
		goto O
	}
	goto K
L:
	if q == 0 {
		J = aj
		goto h
	}
	if 134217727 < uint32(q) {
		i = 0
		goto i
	}
	H = 1
	ak = q << (uint(H) % 32)
	al = ak << 3
	i = base.B2i32(7 < uint32(H<<(uint(0-base.I32_clz(al-H))%32)-al)) | ak
	goto i
M:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&1 != 0 {
		goto U
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+74)) = uint8(aR)
V:
	O = 0
	goto j
U:
	m.StepsLeft = b - 1
	Fn6732(m, K&-2)
	a = m.M
	b = m.StepsLeft
	goto V
P:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = s + ao
	if !(uint32(ap) < uint32(ao+aT<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
		goto Q
	}
	bd = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(s+r))) = bd
	s = s + 8
	goto W
S:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = 0
	N = aq
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = u + aq
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(ar) < uint32(N+aU<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, N)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
		goto T
	}
	be = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(u+t))) = be
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = u + 8
	N = aV
	goto X
R:
	Z = 0
	goto I
x:
	Y = 1
	goto g
H:
	Y = 0
	goto g
Y:
	if o == -489626271744 {
		goto Z
	}
	m.StepsLeft = b - 1
	a3 = Fn1672(m, l0, ay, l+8)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto k
	}
	X = 0
	goto f
z:
	if base.B2i32(o == -532575944704)|base.B2i32(o == -523986010112) != 0 {
		w = U
		goto c
	}
	if o != -515396075520 {
		goto Y
	}
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(base.B2i32(base.I32_wrap_i64(e) != 0))
	goto d
A:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(e)
	goto d
B:
	aK = e << (uint(base.I64_extend_i32_u(V-aB)) % 64)
	goto C
D:
	W = int32(int64(aC&(aE-aD)) + int64(aE))
	goto E
F:
	aF = 0 - W
	goto G
k:
	bh = *(*float64)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	a4 = Fn5865(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(a4)
	goto d
Z:
	m.StepsLeft = b - 1
	a2 = Fn1806(m, l0, base.I32_wrap_i64(e), l+8)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto k
	}
	X = 0
	goto f
}
func Fn5839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aL, c, aM, A, p, aN, aO, B, C, D, aa, j, E, ab, ac int32
	var ad, ae, F, af, h, ag, ah, k, aP, G, g, d, ai, aQ, q, aj int32
	var H, ak, al, I, am, an, J, i, K, aR, aS, L, r, ao, aT, s int32
	var ap, t, aq, u, N, ar, aU, aV, O, aW, aX, as, at, P, au, Q int32
	var R, av, aw, aY, ax, aZ, ay, az, S, T, aA, a0, v, U, a1, l int32
	var n, V, aB, aC, aD, aE, W, aF, w, a2, a3, a4, X, a5, a6, a7 int32
	var aG, aH, a8, Y, a9, ba, Z, bb, bc, aI, x int32
	var f, y, aJ, bd, be, bf, bg, e, o, aK int64
	var bh float64
	z = 0
	aL = m.G0
	c = aL - 128
	m.G0 = c
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	p = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if p == z {
		k = z
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+40)))
	B = A
	C = aO
	D = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int64)(unsafe.Add(a, uint32(B)))
	y = f & -4294967296
	if 18446743536838639616 <= uint64(f) {
		goto m
	}
	if y == -541165879296 {
		goto n
	}
	aa = 0
	if 18446743528248705023 < uint64(f) {
		h = aa
		goto a
	}
	j = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(j) < 1023)|base.B2i32(1090 < uint32(j)) != 0 {
		h = aa
		goto a
	}
	E = (j - 1023) & 65535
	ab = 52
	if 1076 <= uint32(j) {
		goto o
	}
	aJ = int64(uint64(f) >> (uint(base.I64_extend_i32_u(ab-E)) % 64))
p:
	ac = base.I32_wrap_i64(aJ)
	ad = 1
	ae = ad << (uint(E) % 32)
	if uint32(j) < 1039 {
		goto q
	}
	F = ac
r:
	if f < 0 {
		goto s
	}
	af = F
t:
	h = af
a:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(h)
	ag = 1
	ah = D + ag
	if p != ah {
		B = B + 8
		C = C + 2
		D = ah
		goto l
	}
	x = ag
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return x
e:
	if k == p {
		x = 1
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	G = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	g = p - k
	if 9 <= uint32(g) {
		goto u
	}
	as = G
	at = 0
v:
	P = 3
	au = A + k<<(uint(P)%32)
	Q = at<<(uint(P)%32) + as
	R = au
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = bf
	av = 8
	aw = R + av
	if uint32(aw) < uint32(au+g<<(uint(P)%32)) {
		Q = Q + av
		R = aw
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ax = aY + g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	if ax == 0 {
		goto x
	}
	ay = c + 16
	az = 0
	S = az
	T = k << 1
	aA = az
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = *(*int64)(unsafe.Add(a, uint32(a0+S)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg
	v = c + 6
	U = 0
	a1 = m.G0
	l = a1 - 16
	m.G0 = l
	e = *(*int64)(unsafe.Add(a, uint32(ay)))
	o = e & -4294967296
	if 18446743536838639616 <= uint64(e) {
		goto z
	}
	if o == -541165879296 {
		goto A
	}
	if 18446743528248705023 < uint64(e) {
		w = U
		goto c
	}
	n = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if base.B2i32(uint32(n) < 1023)|base.B2i32(1090 < uint32(n)) != 0 {
		w = U
		goto c
	}
	V = (n - 1023) & 65535
	aB = 52
	if 1076 <= uint32(n) {
		goto B
	}
	aK = int64(uint64(e) >> (uint(base.I64_extend_i32_u(aB-V)) % 64))
C:
	aC = base.I32_wrap_i64(aK)
	aD = 1
	aE = aD << (uint(V) % 32)
	if uint32(n) < 1039 {
		goto D
	}
	W = aC
E:
	if e < 0 {
		goto F
	}
	aF = W
G:
	w = aF
c:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
d:
	X = 1
f:
	m.G0 = l + 16
	if X == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+40)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	*(*uint16)(unsafe.Add(a, uint32(a6+T))) = uint16(a7)
	aG = 1
	aH = aA + aG
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aH) < uint32(a8) {
		S = S + 8
		T = T + 2
		aA = aH
		goto y
	}
	Y = aG
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	Z = Y
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aI == G {
		x = Z
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	x = Z
	goto b
m:
	if base.B2i32(y == -532575944704)|base.B2i32(y == -523986010112) != 0 {
		h = 0
		goto a
	}
	if y != -515396075520 {
		k = D
		goto e
	}
	h = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto a
n:
	h = base.I32_wrap_i64(f)
	goto a
o:
	aJ = f << (uint(base.I64_extend_i32_u(E-ab)) % 64)
	goto p
q:
	F = int32(int64(ac&(ae-ad)) + int64(ae))
	goto r
s:
	af = 0 - F
	goto t
u:
	d = c + 40
	ai = c + 64
	if g == 1 {
		goto J
	}
K:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = 1
	if g == aj {
		goto L
	}
	I = g + q
	if base.B2i32(uint32(I) < uint32(g))|base.B2i32(134217727 < uint32(I)) != 0 {
		J = 0
		goto h
	}
	am = 1
	an = 3
	J = int32(uint32(am<<(uint(0-base.I32_clz(I<<(uint(an)%32)-am))%32)) >> (uint(an) % 32))
h:
	i = J
i:
	if i == 0 {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aS != ai {
		goto N
	}
	L = i
O:
	m.StepsLeft = b - 1
	r = Fn163(m, d, L)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto P
	}
Q:
	O = base.B2i32(r != 0)
j:
	if O == 0 {
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	as = aW
	at = aX
	goto v
N:
	m.StepsLeft = b - 1
	t = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto S
	}
T:
	O = base.B2i32(t != 0)
	goto j
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ == ai {
		L = 16
		goto O
	}
	goto K
L:
	if q == 0 {
		J = aj
		goto h
	}
	if 134217727 < uint32(q) {
		i = 0
		goto i
	}
	H = 1
	ak = q << (uint(H) % 32)
	al = ak << 3
	i = base.B2i32(7 < uint32(H<<(uint(0-base.I32_clz(al-H))%32)-al)) | ak
	goto i
M:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&1 != 0 {
		goto U
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+74)) = uint8(aR)
V:
	O = 0
	goto j
U:
	m.StepsLeft = b - 1
	Fn6732(m, K&-2)
	a = m.M
	b = m.StepsLeft
	goto V
P:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = s + ao
	if !(uint32(ap) < uint32(ao+aT<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
		goto Q
	}
	bd = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(s+r))) = bd
	s = s + 8
	goto W
S:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = 0
	N = aq
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = u + aq
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(ar) < uint32(N+aU<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, N)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
		goto T
	}
	be = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(u+t))) = be
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = u + 8
	N = aV
	goto X
R:
	Z = 0
	goto I
x:
	Y = 1
	goto g
H:
	Y = 0
	goto g
Y:
	if o == -489626271744 {
		goto Z
	}
	m.StepsLeft = b - 1
	a3 = Fn1672(m, l0, ay, l+8)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto k
	}
	X = 0
	goto f
z:
	if base.B2i32(o == -532575944704)|base.B2i32(o == -523986010112) != 0 {
		w = U
		goto c
	}
	if o != -515396075520 {
		goto Y
	}
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(base.B2i32(base.I32_wrap_i64(e) != 0))
	goto d
A:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(e)
	goto d
B:
	aK = e << (uint(base.I64_extend_i32_u(V-aB)) % 64)
	goto C
D:
	W = int32(int64(aC&(aE-aD)) + int64(aE))
	goto E
F:
	aF = 0 - W
	goto G
k:
	bh = *(*float64)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	a4 = Fn5866(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(a4)
	goto d
Z:
	m.StepsLeft = b - 1
	a2 = Fn1806(m, l0, base.I32_wrap_i64(e), l+8)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto k
	}
	X = 0
	goto f
}
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aL, c, aM, A, p, aN, aO, B, C, D, aa, j, E, ab, ac int32
	var ad, ae, F, af, h, ag, ah, k, aP, G, g, d, ai, aQ, q, aj int32
	var H, ak, al, I, am, an, J, i, K, aR, aS, L, r, ao, aT, s int32
	var ap, t, aq, u, N, ar, aU, aV, O, aW, aX, as, at, P, au, Q int32
	var R, av, aw, aY, ax, aZ, ay, az, S, T, aA, a0, v, U, a1, l int32
	var n, V, aB, aC, aD, aE, W, aF, w, a2, a3, a4, X, a5, a6, a7 int32
	var aG, aH, a8, Y, a9, ba, Z, bb, bc, aI, x int32
	var f, y, aJ, bd, be, bf, bg, e, o, aK int64
	var bh float64
	z = 0
	aL = m.G0
	c = aL - 128
	m.G0 = c
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	p = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if p == z {
		k = z
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+40)))
	B = A
	C = aO
	D = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int64)(unsafe.Add(a, uint32(B)))
	y = f & -4294967296
	if 18446743536838639616 <= uint64(f) {
		goto m
	}
	if y == -541165879296 {
		goto n
	}
	aa = 0
	if 18446743528248705023 < uint64(f) {
		h = aa
		goto a
	}
	j = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if base.B2i32(uint32(j) < 1023)|base.B2i32(1106 < uint32(j)) != 0 {
		h = aa
		goto a
	}
	E = (j - 1023) & 65535
	ab = 52
	if 1076 <= uint32(j) {
		goto o
	}
	aJ = int64(uint64(f) >> (uint(base.I64_extend_i32_u(ab-E)) % 64))
p:
	ac = base.I32_wrap_i64(aJ)
	ad = 1
	ae = ad << (uint(E) % 32)
	if uint32(j) < 1055 {
		goto q
	}
	F = ac
r:
	if f < 0 {
		goto s
	}
	af = F
t:
	h = af
a:
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	ag = 1
	ah = D + ag
	if p != ah {
		B = B + 8
		C = C + 4
		D = ah
		goto l
	}
	x = ag
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return x
e:
	if k == p {
		x = 1
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	G = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	g = p - k
	if 9 <= uint32(g) {
		goto u
	}
	as = G
	at = 0
v:
	P = 3
	au = A + k<<(uint(P)%32)
	Q = at<<(uint(P)%32) + as
	R = au
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = bf
	av = 8
	aw = R + av
	if uint32(aw) < uint32(au+g<<(uint(P)%32)) {
		Q = Q + av
		R = aw
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ax = aY + g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	if ax == 0 {
		goto x
	}
	ay = c + 16
	az = 0
	S = az
	T = k << 2
	aA = az
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = *(*int64)(unsafe.Add(a, uint32(a0+S)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg
	v = c + 4
	U = 0
	a1 = m.G0
	l = a1 - 16
	m.G0 = l
	e = *(*int64)(unsafe.Add(a, uint32(ay)))
	o = e & -4294967296
	if 18446743536838639616 <= uint64(e) {
		goto z
	}
	if o == -541165879296 {
		goto A
	}
	if 18446743528248705023 < uint64(e) {
		w = U
		goto c
	}
	n = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if base.B2i32(uint32(n) < 1023)|base.B2i32(1106 < uint32(n)) != 0 {
		w = U
		goto c
	}
	V = (n - 1023) & 65535
	aB = 52
	if 1076 <= uint32(n) {
		goto B
	}
	aK = int64(uint64(e) >> (uint(base.I64_extend_i32_u(aB-V)) % 64))
C:
	aC = base.I32_wrap_i64(aK)
	aD = 1
	aE = aD << (uint(V) % 32)
	if uint32(n) < 1055 {
		goto D
	}
	W = aC
E:
	if e < 0 {
		goto F
	}
	aF = W
G:
	w = aF
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
d:
	X = 1
f:
	m.G0 = l + 16
	if X == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+40)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a6+T))) = a7
	aG = 1
	aH = aA + aG
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aH) < uint32(a8) {
		S = S + 8
		T = T + 4
		aA = aH
		goto y
	}
	Y = aG
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	Z = Y
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aI == G {
		x = Z
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	x = Z
	goto b
m:
	if base.B2i32(y == -532575944704)|base.B2i32(y == -523986010112) != 0 {
		h = 0
		goto a
	}
	if y != -515396075520 {
		k = D
		goto e
	}
	h = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto a
n:
	h = base.I32_wrap_i64(f)
	goto a
o:
	aJ = f << (uint(base.I64_extend_i32_u(E-ab)) % 64)
	goto p
q:
	F = int32(int64(ac&(ae-ad)) + int64(ae))
	goto r
s:
	af = 0 - F
	goto t
u:
	d = c + 40
	ai = c + 64
	if g == 1 {
		goto J
	}
K:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = 1
	if g == aj {
		goto L
	}
	I = g + q
	if base.B2i32(uint32(I) < uint32(g))|base.B2i32(134217727 < uint32(I)) != 0 {
		J = 0
		goto h
	}
	am = 1
	an = 3
	J = int32(uint32(am<<(uint(0-base.I32_clz(I<<(uint(an)%32)-am))%32)) >> (uint(an) % 32))
h:
	i = J
i:
	if i == 0 {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aS != ai {
		goto N
	}
	L = i
O:
	m.StepsLeft = b - 1
	r = Fn163(m, d, L)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto P
	}
Q:
	O = base.B2i32(r != 0)
j:
	if O == 0 {
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	as = aW
	at = aX
	goto v
N:
	m.StepsLeft = b - 1
	t = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto S
	}
T:
	O = base.B2i32(t != 0)
	goto j
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ == ai {
		L = 16
		goto O
	}
	goto K
L:
	if q == 0 {
		J = aj
		goto h
	}
	if 134217727 < uint32(q) {
		i = 0
		goto i
	}
	H = 1
	ak = q << (uint(H) % 32)
	al = ak << 3
	i = base.B2i32(7 < uint32(H<<(uint(0-base.I32_clz(al-H))%32)-al)) | ak
	goto i
M:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&1 != 0 {
		goto U
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+74)) = uint8(aR)
V:
	O = 0
	goto j
U:
	m.StepsLeft = b - 1
	Fn6732(m, K&-2)
	a = m.M
	b = m.StepsLeft
	goto V
P:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = s + ao
	if !(uint32(ap) < uint32(ao+aT<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
		goto Q
	}
	bd = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(s+r))) = bd
	s = s + 8
	goto W
S:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = 0
	N = aq
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = u + aq
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(ar) < uint32(N+aU<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, N)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
		goto T
	}
	be = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(u+t))) = be
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = u + 8
	N = aV
	goto X
R:
	Z = 0
	goto I
x:
	Y = 1
	goto g
H:
	Y = 0
	goto g
Y:
	if o == -489626271744 {
		goto Z
	}
	m.StepsLeft = b - 1
	a3 = Fn1672(m, l0, ay, l+8)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto k
	}
	X = 0
	goto f
z:
	if base.B2i32(o == -532575944704)|base.B2i32(o == -523986010112) != 0 {
		w = U
		goto c
	}
	if o != -515396075520 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = base.B2i32(base.I32_wrap_i64(e) != 0)
	goto d
A:
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(e)
	goto d
B:
	aK = e << (uint(base.I64_extend_i32_u(V-aB)) % 64)
	goto C
D:
	W = int32(int64(aC&(aE-aD)) + int64(aE))
	goto E
F:
	aF = 0 - W
	goto G
k:
	bh = *(*float64)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	a4 = Fn5867(m, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	goto d
Z:
	m.StepsLeft = b - 1
	a2 = Fn1806(m, l0, base.I32_wrap_i64(e), l+8)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto k
	}
	X = 0
	goto f
}
func Fn5983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, j, q, N, aA, O, aB, aC, P, Q, R, r, aD, aE, k int32
	var s, S, aF, T, aG, aH, U, V, W, t, aI, aJ, o, X, aK, Y int32
	var aL, aM, aN, aO, aP, aQ, aR, u, y, aS, z, aT, A, Z, B, aU int32
	var C, aa, p, ab, aV, ac, n, v, l, w, ad, aW, ae, aX, aY, af int32
	var ag, d, aZ, ah, e, a0, a1, a2, a3, ai, aj, a4, ak, al, D, f int32
	var a5, a6, E, a7, a8, a9, am, an, ba, F, bb, bc, bd, ao, x, be int32
	var ap, G, aq, H, ar, I, as, bf, at, au, av, aw, c, bg, g, bh int32
	var bi, bj, bk, bl, bm, bn, ax, bo, bp, bq, br, bs, J, bt, bu, bv int32
	var K, ay, bw, bx, az, h int32
	_, _, _, _, _, _, _ = a0, a1, a2, be, bo, bt, bx
	if uint32(l2) <= 20 {
		goto i
	}
	if uint32(l2) <= 513 {
		goto j
	}
	m.StepsLeft = b - 1
	p = Fn1061(m, l2+9)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		h = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	ab = 1
	aV = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(ab))
	ac = p + 8
	*(*uint8)(unsafe.Add(a, uint32(ac+l2))) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2 + ab
	n = ac
e:
	if l2 != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = *(*int32)(unsafe.Add(a, uint32(v)+540))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if uint32(w) < uint32(ad) {
		goto m
	}
	if w == 0 {
		goto n
	}
	ae = l + ad
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aY)
o:
	af = l + w
	if af != 0 {
		d = af
		goto p
	}
n:
	m.StepsLeft = b - 1
	ag = Fn3394(m, v+208, 37, 1)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto q
	}
	d = ag
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+1736))
	*(*int32)(unsafe.Add(a, uint32(v)+1736)) = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l3
	if 513 < uint32(l2) {
		goto r
	}
	ah = 1048
s:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(ah))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a0 = 48
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	a2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e)+48)), base.Ui32(l2)))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(a3) < uint32(ai) {
		h = d
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+968))
	if a4 != 0 {
		h = d
		goto a
	}
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	al = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if al == -1 {
		goto t
	}
	D = al
u:
	if uint32(ak) < uint32(D) {
		h = d
		goto a
	}
	f = aj + 832
	a5 = 5
	a6 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+968))
	if a8 != 0 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2349)) = uint16(am)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2348)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(f)+2351)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(f)+2340)) = base.I64_extend_i32_u(ak) | base.I64_extend_i32_u(D)<<32
	if a9 == an {
		goto v
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2316)) = uint8(bq)
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3196))))
	if br != 99 {
		goto b
	}
w:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+3196)), uint32(a5))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	bt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J)+1260)), base.Ui32(int32(2))))
	bu = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+1276)), uint32(bu))
	m.StepsLeft = b - 1
	Fn7353(m, J)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return h
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = i + 208
	if uint32(l2) <= 12 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+536))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if uint32(s) < uint32(S) {
		goto y
	}
	if s == 0 {
		goto z
	}
	T = k + S
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aH)
A:
	U = k + s
	if U != 0 {
		t = U
		goto B
	}
z:
	V = 0
	m.StepsLeft = b - 1
	W = Fn3394(m, L, 36, 1)
	a = m.M
	b = m.StepsLeft
	if W == V {
		h = V
		goto a
	}
	t = W
B:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+1736))
	*(*int32)(unsafe.Add(a, uint32(i)+1736)) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = l3
	aJ = 1240
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(aJ))
	o = t
C:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	if l2 == 0 {
		goto D
	}
	base.MemoryCopy(m, o+8, l1, l2)
	m.StepsLeft = b
	return o
x:
	j = *(*int32)(unsafe.Add(a, uint32(i)+540))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if uint32(q) < uint32(N) {
		goto E
	}
	if q == 0 {
		goto F
	}
	O = j + N
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aC)
G:
	P = j + q
	if P != 0 {
		r = P
		goto H
	}
F:
	Q = 0
	m.StepsLeft = b - 1
	R = Fn3394(m, L, 37, 1)
	a = m.M
	b = m.StepsLeft
	if R == Q {
		h = Q
		goto a
	}
	r = R
H:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+1736))
	*(*int32)(unsafe.Add(a, uint32(i)+1736)) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l3
	aE = 1112
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(aE))
	o = r
	goto C
E:
	aA = q + 24
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aA)
	goto G
y:
	aF = s + 32
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	goto A
D:
	m.StepsLeft = b
	return o
j:
	m.StepsLeft = b - 1
	X = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		n = X
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Y = 0
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL+172)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+968))
	if aO != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aK+832)
	a = m.M
	b = m.StepsLeft
	switch Y {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if y != 0 {
		n = y
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= aS {
		goto M
	}
N:
	m.StepsLeft = b
	return 0
f:
	goto L
c:
	y = 0
	goto f
d:
	if u != 0 {
		y = u
		goto f
	}
	if l0 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c
I:
	m.StepsLeft = b - 1
	aR = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	u = aR
	goto d
K:
	m.StepsLeft = b - 1
	aQ = Fn1064(m, Y, l2)
	a = m.M
	b = m.StepsLeft
	u = aQ
	goto d
J:
	m.StepsLeft = b - 1
	aP = Fn1063(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	u = aP
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	z = l0 + 1104
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if z == aT {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	B = l0 + 1128
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if B == aU {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = A + 3936
	Z = *(*int32)(unsafe.Add(a, uint32(A)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+3940)) = z
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = C + 3816
	aa = *(*int32)(unsafe.Add(a, uint32(C)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aa
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+3820)) = B
	goto R
k:
	base.MemoryCopy(m, n, l1, l2)
	goto l
q:
	if 514 <= uint32(l2) {
		goto S
	}
	az = n
T:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
m:
	aW = w + 24
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aW)
	goto o
r:
	ah = 5144
	goto s
t:
	D = ai
	goto u
v:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(ba)+68))
	if F != E {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+968))
	if bc&-2 == 2 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)+112))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+3668)) = uint8(ao)
	x = *(*int32)(unsafe.Add(a, uint32(F)+112))
	be = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)+944))
	if ap == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(x)+940))
	aq = ap << 2
	H = aq - 4
	ar = 28
	if H&ar != ar {
		goto U
	}
	aw = G
V:
	if uint32(H) < 28 {
		goto h
	}
	c = aw
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+2316)) = uint8(g)
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+2316)) = uint8(g)
	bi = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(bi)+2316)) = uint8(g)
	bj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+2316)) = uint8(g)
	bk = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(bk)+2316)) = uint8(g)
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+2316)) = uint8(g)
	bm = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(bm)+2316)) = uint8(g)
	bn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(bn)+2316)) = uint8(g)
	ax = c + 32
	if ax != G+aq {
		c = ax
		goto W
	}
h:
	bo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(int32(1))))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3196))))
	if bp == 99 {
		goto w
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
U:
	I = G
	as = 0 - (int32(uint32(H)>>2)+1)&7
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+2316)) = uint8(at)
	au = I + 4
	av = as + at
	if av != 0 {
		I = au
		as = av
		goto X
	}
	aw = au
	goto V
S:
	bv = 0
	K = n - 8
	ay = 1
	bw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(ay)))
	if bw != ay {
		h = bv
		goto a
	}
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	az = K
	goto T
}
func Fn6154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, az, s, C, D, E, aA, aB, aC, F, aD, G, aE, aF, t, aG int32
	var aH, aI, p, aJ, k, aK, u, l, aL, v, H, I, aM, J, K, aN int32
	var aO, aP, c, L, aQ, N, O, d, P, aR, aS, Q, aT, aU, R, S int32
	var T, U, V, g, W, aV, aW, q, aX, n, aY, w, o, aZ, x, X int32
	var Y, a0, Z, aa, a1, a2, a3, e, ab, a4, ac, ad, f, ae, a5, a6 int32
	var af, a7, a8, ag, ah, ai, aj, ak, r, a9, al, am, h, an, ao, ap int32
	var aq, ar, ba, y int32
	var bb, bc, bd, be, as, bf, z, at, i, j, au, av, bg int64
	var A float32
	var B, aw, ax float64
	_, _ = aQ, a4
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	C = 25494368
	if uint32(s) < uint32(C) {
		goto g
	}
	D = C
h:
	if uint32(s) < 25494080 {
		goto i
	}
	E = D
j:
	aA = base.I32_div_s(s-E, int32(24))
	switch aA {
	case 0:
		goto k
	case 1:
		goto l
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
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599220
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return y
a:
	y = 1
	goto b
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	bg = int64(*(*int8)(unsafe.Add(a, uint32(ba+l2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bg&4294967295 | -541165879296
	goto a
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(a9+l2<<1))))
	am = al << 16 & -2147483648
	h = al & 32767
	if h != 0 {
		goto w
	}
	ar = am
x:
	au = base.I64_extend_i32_u(ar) << 32
	ax = base.F64_reinterpret_i64(au)
	if base.F64_ne(ax, ax) != 0 {
		goto y
	}
	av = au
z:
	*(*int64)(unsafe.Add(a, uint32(l3))) = av
	goto a
u:
	q = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	j = *(*int64)(unsafe.Add(a, uint32(aX+l2<<3)))
	if j == 0 {
		goto A
	}
	a4 = base.B2i32(uint64(j) < 4294967296)
	if uint64(j) < 4294967296 {
		goto B
	}
	ac = 2
C:
	ad = 0
	m.StepsLeft = b - 1
	f = Fn5350(m, l1, ac, ad, q)
	a = m.M
	b = m.StepsLeft
	if f == ad {
		ak = q
		goto D
	}
	ae = f + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(a6) < 3 {
		goto E
	}
	af = a5
F:
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(j)
	if uint64(j) < 4294967296 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(a8) < 3 {
		goto H
	}
	ag = a7
I:
	ah = ag
	ai = base.I32_wrap_i64(int64(uint64(j) >> 32))
	aj = f
J:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ai
	ak = aj
D:
	r = ak
e:
	if r == 0 {
		y = q
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(r) | -493921239040
	goto a
t:
	p = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	z = *(*int64)(unsafe.Add(a, uint32(aJ+l2<<3)))
	at = z >> 63
	i = z ^ at - at
	if i == 0 {
		goto K
	}
	aQ = base.B2i32(uint64(i) < 4294967296)
	if uint64(i) < 4294967296 {
		goto L
	}
	N = 2
M:
	O = 0
	m.StepsLeft = b - 1
	d = Fn5350(m, l1, N, O, p)
	a = m.M
	b = m.StepsLeft
	if d == O {
		V = p
		goto N
	}
	P = d + 8
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aS) < 3 {
		goto O
	}
	Q = aR
P:
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(i)
	if uint64(i) < 4294967296 {
		goto Q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aU) < 3 {
		goto R
	}
	R = aT
S:
	S = R
	T = base.I32_wrap_i64(int64(uint64(i) >> 32))
	U = d
T:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	V = U
N:
	g = V
f:
	W = 0
	if base.B2i32(g == W)|base.B2i32(0 <= z) == W {
		goto U
	}
	if g == 0 {
		y = p
		goto b
	}
V:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(g) | -493921239040
	goto a
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(aI+l2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bf | -541165879296
	goto a
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	B = *(*float64)(unsafe.Add(a, uint32(aH+l2<<3)))
	if base.F64_ne(B, B) != 0 {
		goto W
	}
	aw = B
X:
	*(*float64)(unsafe.Add(a, uint32(l3))) = aw
	goto a
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	A = *(*float32)(unsafe.Add(a, uint32(aG+l2<<2)))
	if base.F32_eq(A, A) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	t = *(*int32)(unsafe.Add(a, uint32(aF+l2<<2)))
	if t < 0 {
		goto Z
	}
	as = base.I64_extend_i32_u(t) | -541165879296
aa:
	*(*int64)(unsafe.Add(a, uint32(l3))) = as
	goto a
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	be = int64(*(*uint32)(unsafe.Add(a, uint32(aE+l2<<2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = be | -541165879296
	goto a
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	G = 1
	bd = int64(*(*uint16)(unsafe.Add(a, uint32(aD+l2<<(uint(G)%32)))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bd | -541165879296
	m.StepsLeft = b
	return G
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	F = 1
	bc = int64(*(*int16)(unsafe.Add(a, uint32(aC+l2<<(uint(F)%32)))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bc&4294967295 | -541165879296
	m.StepsLeft = b
	return F
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(aB+l2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bb | -541165879296
	goto a
g:
	D = 25494080
	goto h
i:
	E = 25493792
	goto j
Z:
	as = base.I64_reinterpret_f64(base.F64_convert_i32_u(t))
	goto aa
Y:
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_promote_f32(A)
	goto a
W:
	aw = math.Float64frombits(uint64(0x7ff8000000000000))
	goto X
K:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1313)))
	if uint32(p) < uint32(aK) {
		goto ab
	}
	m.StepsLeft = b - 1
	aP = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	c = aP
c:
	if c == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	L = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(L))
	S = c
	T = L
	U = c
	goto T
ab:
	u = k + 1424
	l = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	H = v + 24
	if !(uint32(H) <= uint32(aL)) {
		m.StepsLeft = b - 1
		aO = Fn3395(m, l1, 1, 42, 16, u)
		a = m.M
		b = m.StepsLeft
		c = aO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	I = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = u | I
	aM = *(*int32)(unsafe.Add(a, uint32(k)+1440))
	J = aM + I
	*(*int32)(unsafe.Add(a, uint32(k)+1440)) = J
	K = v + 8
	if J != 200 {
		c = K
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+1432)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = u
	c = K
	goto c
ac:
	g = 0
	goto f
L:
	N = 1
	goto M
O:
	Q = P
	goto P
Q:
	g = d
	goto f
R:
	R = P
	goto S
U:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = aV | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aW))
	goto V
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if uint32(q) < uint32(aY) {
		goto ad
	}
	m.StepsLeft = b - 1
	a3 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = a3
d:
	if e == 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ab = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ab))
	ah = e
	ai = ab
	aj = e
	goto J
ad:
	w = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	X = x + 24
	if !(uint32(X) <= uint32(aZ)) {
		m.StepsLeft = b - 1
		a2 = Fn3395(m, l1, 1, 42, 16, w)
		a = m.M
		b = m.StepsLeft
		e = a2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = w | Y
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	Z = a0 + Y
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = Z
	aa = x + 8
	if Z != 200 {
		e = aa
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = w
	e = aa
	goto d
ae:
	r = 0
	goto e
B:
	ac = 1
	goto C
E:
	af = ae
	goto F
G:
	r = f
	goto e
H:
	ag = ae
	goto I
w:
	an = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(h)))%32)) | int64(am))
	if uint32(h) <= 1023 {
		goto af
	}
	ap = an
	aq = h
ag:
	ar = ap + aq<<10
	goto x
af:
	ao = base.I32_clz(h) - 21
	ap = an - ao<<20
	aq = h << (uint(ao) % 32)
	goto ag
y:
	av = 9221120237041090560
	goto z
}
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, d, o, W, aA, X, g, Y, Z, aa, l, p, s, aB, aC, aD int32
	var ab, t, aE, u, E, q, k, v, aF, aG, F, G, aH, aI, w, aJ int32
	var x, aK, y, H, n, z, aL, I, J, ac, ad, K, ae, af, A, aM int32
	var aN, aO, aP, aQ, aR, aS, B, aT, aU, aV, aW, ag, ah, aX, ai, aY int32
	var aj, L, f, r, e, ak, aZ, a0, a1, N, al, am, a2, a3, a4, a5 int32
	var a6, an, c, ao, C, a7, a8, ap, O, aq, ar, as, a9, ba, bb, bc int32
	var bd, be, at, bf, bg, h, au, bh, bi, bj, bk, bl, P, av, bm, bn int32
	var bo, Q, bp, bq, br, bs, bt, bu, bv, j, R, bw, i, bx, by, bz int32
	var S, aw, T, bA, bB, bC, U, bD, bE, D, bF, bG, ax, bH, V, bI int32
	var bJ int32
	var ay int64
	_, _, _, _, _, _ = aD, aH, aI, aL, bg, bp
	az = m.G0
	d = az - 32
	m.G0 = d
	o = l2 & -4
	switch l2&3 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	B = o + 12
e:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag
	ah = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + ah
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + ah
	aX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ai = int32(uint32(aX)>>6) & 31
	if uint32(ai) <= 16 {
		goto n
	}
	aj = 25
o:
	L = 0
	m.StepsLeft = b - 1
	f = Fn1633(m, l0, aj&255, L, d+28, L)
	a = m.M
	b = m.StepsLeft
	if f == L {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		goto p
	}
q:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = base.I64_extend_i32_u(an) | -502511173632
	c = *(*int32)(unsafe.Add(a, uint32(an&-1048576)))
	if c == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ao != f {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 2 <= uint32(C) {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ap = a8 + C
	if ap == 0 {
		goto f
	}
	O = ap
s:
	aq = base.B2i32(C != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aq
	ar = 2
	if uint32(O) <= uint32(ar) {
		goto t
	}
	as = O
u:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = as - aq
a:
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	m.G0 = d + 32
	if f == 0 {
		goto c
	}
	i = l2 & -4
	switch l2 & 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = f
c:
	m.StepsLeft = b
	return base.B2i32(f != 0)
x:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
l:
	B = o + 28
	goto e
m:
	W = 0
	aA = m.G0
	X = 32
	g = aA - X
	m.G0 = g
	Y = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	Z = o + X
	m.StepsLeft = b - 1
	aa = Fn7352(m, Y, g+8)
	a = m.M
	b = m.StepsLeft
	if aa == W {
		A = Z
		goto g
	}
	l = Y
	p = aa
	s = Z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+24)))
	if uint32((aC-1)&255) < 2 {
		A = s
		goto g
	}
	aD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(int32(1))))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+276))))
	t = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if t != 0 {
		goto z
	}
A:
	aH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(int32(1))))
d:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	af = Fn7352(m, ae, g+8)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		l = ae
		p = af
		s = K
		goto y
	}
	A = K
g:
	aM = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	aN = Fn7170(m, aM)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	m.G0 = g + 32
	aS = *(*int32)(unsafe.Add(a, uint32(aR+56)))
	B = aS + 836
	goto e
k:
	B = o + 12
	goto e
B:
	m.StepsLeft = b - 1
	Fn10874(m, n, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn10874(m, q, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+280)), base.Ui32(int32(1))))
	w = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if w == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	x = l - aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+128))
	y = 0
	H = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(uint32(H-y)>>1) + y
	if uint32(w) <= uint32(n) {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(aK+n<<2)))
	if z != x {
		goto F
	}
	ac = 12
	m.StepsLeft = b - 1
	Fn7090(m, g+ac, k+104, n, k+84)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if uint32(ac) < uint32(ad) {
		goto d
	}
	if int32(1)<<(uint(ad)%32)&4246 != 0 {
		A = s
		goto g
	}
	goto d
z:
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	u = 0
	E = t
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(uint32(E-u)>>1) + u
	if uint32(t) <= uint32(q) {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(aE+q<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aF = base.B2i32(uint32(l) < uint32(v))
	if aF == 0 {
		goto H
	}
I:
	if uint32(l) < uint32(v) {
		goto J
	}
	F = E
K:
	if uint32(l) < uint32(v) {
		goto L
	}
	G = q + 1
M:
	if F != G {
		u = G
		E = F
		goto G
	}
	goto A
H:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(l) < uint32(v+aG) {
		goto D
	}
	goto I
J:
	F = q
	goto K
L:
	G = u
	goto M
F:
	aL = base.B2i32(uint32(x) < uint32(z))
	if uint32(x) < uint32(z) {
		goto N
	}
	I = H
O:
	if uint32(x) < uint32(z) {
		goto P
	}
	J = n + 1
Q:
	if I != J {
		y = J
		H = I
		goto E
	}
	goto d
N:
	I = n
	goto O
P:
	J = y
	goto Q
R:
	bv = m.G0
	j = bv - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8579281
	R = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, R, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	bw = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn973(m, bw, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = R
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[38]))))
	aj = aY
	goto o
p:
	if r != 0 {
		goto S
	}
	ay = -532575944704
T:
	*(*int64)(unsafe.Add(a, uint32(f+16))) = ay
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if e == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ak != f {
		goto U
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+192))
	switch aZ {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
U:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if a2 != 1 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if a3 != 0 {
		goto b
	}
	if ak != 0 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = f
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(a5) < uint32(a6) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
b:
	goto q
S:
	ay = base.I64_extend_i32_u(r) | -498216206336
	goto T
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	al = 1
	if uint32(N) <= uint32(al) {
		goto aa
	}
	am = N
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = am
	goto b
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	N = a1
	goto h
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	N = a0 + 1
	goto h
aa:
	am = al
	goto ab
X:
	m.StepsLeft = b - 1
	a4 = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto Z
	}
	goto Y
f:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if a9 != 1 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if ba != 0 {
		goto a
	}
	if ao != 0 {
		goto ac
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = f
	bc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bc) < uint32(bd) {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if be == 0 {
		goto ae
	}
af:
	h = *(*int32)(unsafe.Add(a, uint32(c)+256))
	au = *(*int32)(unsafe.Add(a, uint32(h)+144))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+968))
	if bi == 3 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if bj != 99 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	P = bl - 1
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(av) <= uint32(P) {
		goto ag
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+P<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(h))) = bn - -1048576
	bo = *(*int32)(unsafe.Add(a, uint32(au)))
	Q = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	bp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Q)+1260)), base.Ui32(int32(1))))
	bq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+1276)), uint32(bq))
	m.StepsLeft = b - 1
	Fn7353(m, Q)
	a = m.M
	b = m.StepsLeft
i:
	goto a
r:
	if C != 2 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	O = a7 + 2
	goto s
t:
	as = ar
	goto u
ac:
	m.StepsLeft = b - 1
	bb = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto R
	}
	goto ad
ae:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(at)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bf)+2284)), base.Ui32(at)))
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10874(m, P, av)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	S = *(*int32)(unsafe.Add(a, uint32(i)+60))
	aw = S & 3
	if 2 <= uint32(aw) {
		goto ah
	}
	U = S & -4
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if bD&1 != 0 {
		goto ai
	}
	D = U
aj:
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bF&1 != 0 {
		goto ak
	}
	ax = D
al:
	bH = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	V = bH
j:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+40)))
	if bI&1 == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bJ | 4
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+40)))
	if by&1 == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bz | 4
	goto c
ah:
	if aw == 3 {
		goto x
	}
	T = S & -4
	bA = 0
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if bB&1 == bA {
		V = T
		goto j
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	V = bC & -8
	goto j
ai:
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	D = bE & -8
	goto aj
ak:
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	ax = bG & -8
	goto al
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, v, w, x, y, e, z, A, B, g, h, C, D, E, i int32
	var F, G, j, H, I, J, K, f, L, N int32
	var k, l, O, n, o, P, p, q, Q, r, s, R, t, u, S int64
	c = m.G0
	b = c + -64
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		k = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		if 18446743571198377984 <= uint64(k) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
			w = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if x == 0 {
			} else {
				l = *(*int64)(unsafe.Add(a, uint32(b)+24))
				O = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if l == O {
				} else {
					*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
				}
			}
			y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			e = y + 1
		} else {
			e = 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
		n = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		if 18446743571198377984 <= uint64(n) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
			z = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if A == 0 {
			} else {
				o = *(*int64)(unsafe.Add(a, uint32(b)+24))
				P = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if o == P {
				} else {
					*(*int64)(unsafe.Add(a, uint32(l0)+40)) = o
				}
			}
			B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			g = B
		} else {
			g = e
		}
		h = g + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
		p = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		if 18446743571198377984 <= uint64(p) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
			C = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if D == 0 {
			} else {
				q = *(*int64)(unsafe.Add(a, uint32(b)+24))
				Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if q == Q {
				} else {
					*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q
				}
			}
			E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			i = E
		} else {
			i = h
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i + 1
		r = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		if uint64(r) < 18446743571198377984 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
			F = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if G == 0 {
			} else {
				s = *(*int64)(unsafe.Add(a, uint32(b)+24))
				R = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if s == R {
				} else {
					*(*int64)(unsafe.Add(a, uint32(l0)+56)) = s
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
		j = l0 + 24
		t = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		if 18446743571198377984 <= uint64(t) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
			H = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if I == 0 {
			} else {
				u = *(*int64)(unsafe.Add(a, uint32(b)+24))
				S = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if u == S {
				} else {
					*(*int64)(unsafe.Add(a, uint32(j))) = u
				}
			}
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			K = *(*int32)(unsafe.Add(a, uint32(J)+68))
			f = *(*int32)(unsafe.Add(a, uint32(K)+1284))
			if f == 0 {
			} else {
				L = *(*int32)(unsafe.Add(a, uint32(f)))
				N = *(*int32)(unsafe.Add(a, uint32(L)+28))
				m.StepsLeft = d - 1
				m.T0[N].(func(*base.Module, int32, int32, int32))(m, f, l1, j)
				a = m.M
				d = m.StepsLeft
			}
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, c, ax, N, ay, O, az, P, Q, aA, R, aB, t, aC, u, aD int32
	var S, T, U, V, e, aE, aF, aG, h, aH, aI, i, aJ, aK, aL, aM int32
	var aN, v, aO, aP, W, aQ, X, Y, Z, j, o, aR, w, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, aa, a3, a4, a5, k, a6, f, l int32
	var p, a7, x, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, y, bi, n int32
	var bj, bk, bl, ab, bm, ac, bn, bo, bp, bq, br, d, bs, bt, z, bu int32
	var q, bv, bw, bx, A, by, B, ad, C, bz, D, ae, bA, r, bB, bC int32
	var E, bD, F, af, G, bE, H, ag, ah, I, bF, bG, bH, ai, J, aj int32
	var ak, bI, K, al, am, an, ao, bJ, ap, bK, bL, bM, aq, ar, as, bN int32
	var bO, s, bP int32
	var bQ, bR, at, au, av, g, L, bS int64
	aw = m.G0
	c = aw - 32
	m.G0 = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	N = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = N
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	O = base.B2i32(uint32(ay) <= uint32(N))
	if O == 0 {
		goto k
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if P != 0 {
		goto m
	}
n:
	t = 1
h:
	if O == 0 {
		goto o
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1304)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+1304)) = uint8(S)
	T = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, T, S)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(U < 2)|base.B2i32(U == 3) == 0 {
		goto q
	}
r:
	*(*uint8)(unsafe.Add(a, uint32(u)+1304)) = uint8(aD)
	s = T
e:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bP - 1
	m.G0 = c + 32
	m.StepsLeft = b
	return s
i:
	V = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(e+60))))
	if bQ<<32 != -523986010112 {
		s = V
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF&254 == 6 {
		s = V
		goto e
	}
	aG = m.G0
	h = aG - 16
	m.G0 = h
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(e+60))))
	if bR<<32 == -523986010112 {
		goto s
	}
t:
	i = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if i == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[37])))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+412))
	m.StepsLeft = b - 1
	Fn6986(m, h+8, i, aL)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if aM == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = int32(uint32(aN) >> 8)
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	W = int32(uint32(aP)>>6) & 31
	if uint32(v) < uint32(W) {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = aQ + (v-W)<<3
v:
	at = *(*int64)(unsafe.Add(a, uint32(X)))
	if at&-4294967296 != -498216206336 {
		goto a
	}
	Y = base.I32_wrap_i64(at)
	if Y == 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(Y+48)))
	if au&-4294967296 != -541165879296 {
		goto a
	}
	if au&4294967295 != 2147483647 {
		goto w
	}
a:
	Z = e + 16
	av = *(*int64)(unsafe.Add(a, uint32(Z)))
	if uint64(av) < 18446743571198377984 {
		goto c
	}
	j = base.I32_wrap_i64(av)
	o = j & -1048576
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if aR != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aS == 0 {
		goto c
	}
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aT)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if aU == 1 {
		goto x
	}
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aZ, j, a1)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(Z))) = -523986010112
w:
	m.G0 = h + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = a2 + 48
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a4 = 7
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = a5 + 24
	a6 = m.G0
	f = a6 - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(g) < 18446743571198377984 {
		goto d
	}
	l = base.I32_wrap_i64(g)
	p = l & -1048576
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a7 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)+32))
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if a8 == 0 {
		goto d
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(a9)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if ba == 1 {
		goto z
	}
A:
	bf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, bf, l, bh)
	a = m.M
	b = m.StepsLeft
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(k))) = L
	if uint64(L) < 18446743571198377984 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)&-1048576)))
	if y == 0 {
		goto j
	}
	if 18446743571198377984 <= uint64(g) {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, y, y, f+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = 48
	bm = *(*int32)(unsafe.Add(a, uint32(bl+ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40]))) = bn - 1
	*(*int32)(unsafe.Add(a, uint32(bm)+148)) = -2
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+ab)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+152))
	if bq == 0 {
		goto f
	}
	br = m.G0
	d = br - 16
	m.G0 = d
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+48)))
	z = *(*int32)(unsafe.Add(a, uint32(bt)+152))
	if z != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583076
	base.Wasm_trap_unreachable()
	for {
	}
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(az) < uint32(c) {
		goto i
	}
	goto l
m:
	Q = 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+568))
	if R == 0 {
		t = Q
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P)+296))
	if aB != R {
		t = Q
		goto h
	}
	goto n
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+92+t<<2)))
	if uint32(aC) < uint32(c) {
		goto i
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto r
s:
	aH = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if aI < 3 {
		goto a
	}
	goto t
u:
	X = i + v<<3 + 16
	goto v
x:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+68))
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX+172)))
	if aW != aY {
		goto c
	}
	goto y
z:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd+172)))
	if bc != be {
		goto d
	}
	goto A
j:
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if bj != 1 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if k == bk {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1413(m, n, f+12)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	bi = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if bi != 0 {
		goto b
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	goto b
f:
	ah = 12
	I = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+48)))
	ai = *(*int32)(unsafe.Add(a, uint32(bH)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	bI = *(*int32)(unsafe.Add(a, uint32(aj-ah)))
	if bI == J {
		goto F
	}
	K = J
	al = aj
	am = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int64)(unsafe.Add(a, uint32(K+al)))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(bS)
	m.StepsLeft = b - 1
	an = Fn6975(m, l0, c+16, l2)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto H
	}
	ao = am + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ap-12)))
	if uint32(ao) < uint32(bK) {
		K = K + 8
		al = ap
		am = ao
		goto G
	}
H:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = bL
	ar = an
	as = bM
I:
	*(*int32)(unsafe.Add(a, uint32(aq))) = as
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	s = ar
	goto e
J:
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	E = l0 + 1104
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if E == bD {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	G = l0 + 1128
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if G == bE {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	q = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if bv&q != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bA = Fn1950(m, l0, d+12, l2, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	r = bA
g:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	m.G0 = d + 16
	goto J
O:
	m.StepsLeft = b - 1
	bw = Fn6404(m, l0, 681, 0)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		r = q
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bx < 2 {
		r = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	A = l0 + 1104
	by = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if A == by {
		goto P
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	C = l0 + 1128
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if C == bz {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	r = q
	goto g
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = B + 3936
	ad = *(*int32)(unsafe.Add(a, uint32(B)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+3940)) = A
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = D + 3816
	ae = *(*int32)(unsafe.Add(a, uint32(D)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+3820)) = C
	goto S
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = F + 3936
	af = *(*int32)(unsafe.Add(a, uint32(F)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = af
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+3940)) = E
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = H + 3816
	ag = *(*int32)(unsafe.Add(a, uint32(H)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+3820)) = G
	goto N
F:
	aq = I
	ar = 1
	as = ak
	goto I
}
func Fn7025(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, W, n, t, o, X, h, i, Y, p, j, k, c, z, q int32
	var A, d, e, Z, aa, ab, ac, ad, ae, B, af, C, D, ag, ah, ai int32
	var g, E, u, aj, F, G, H, I, ak, v, J, al, K, am, L, an int32
	var N, w, l, r, ao, O, P, ap, Q, R, S, aq, x, ar, as, at int32
	var T, U, au, y, av, aw int32
	var V, ax, ay int64
	s = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f != 0 {
		goto f
	}
	n = s
g:
	t = f + n<<2
	o = t + n<<5
	if f == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(X) {
		p = f
		j = t
		goto b
	}
	h = f + 4
	i = n<<2 + f + 32
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(i) {
		p = h
		j = i
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(Y) < 2 {
		h = h + 4
		i = i + 32
		goto i
	}
	p = h
	j = i
b:
	if j != o {
		goto j
	}
	O = s
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P == 0 {
		goto l
	}
	R = P << 2
	if 12 <= uint32(R) {
		goto m
	}
	x = 4
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(x)>>(uint(32-as)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7020(m, l0, x)
	a = m.M
	b = m.StepsLeft
c:
	if O == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = at << 2
	if 12 <= uint32(T) {
		goto o
	}
	y = 4
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == 0 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(y)>>(uint(32-aw)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7020(m, l0, y)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b
	return
f:
	n = int32(1) << (uint(32-W) % 32)
	goto g
h:
	p = 0
	j = t
	goto b
j:
	k = p
	c = j
	z = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto r
	}
	d = q
	e = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aa)
	if Z == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 8409288)
	a = m.M
	b = m.StepsLeft
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(B)
	if ae == B {
		g = e
		goto a
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if C&3 != 0 {
		g = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if D == 0 {
		g = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+4)))
	V = *(*int64)(unsafe.Add(a, uint32(D)+88))
	if ag != base.I32_wrap_i64(V) {
		g = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ah != base.I32_wrap_i64(int64(uint64(V)>>32)) {
		g = e
		goto a
	}
	if d != e {
		goto v
	}
w:
	g = e + 12
a:
	E = 12
	u = d + E
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != aj+F*E {
		d = u
		e = g
		goto s
	}
	G = u
	H = F
	I = g
x:
	ak = base.I32_div_s(G-I, int32(-12))
	v = ak + H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v == 0 {
		goto y
	}
	w = z
z:
	l = c + 32
	r = k + 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(l) {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ao) < 2 {
		l = l + 32
		r = r + 4
		goto A
	}
B:
	if l != o {
		k = r
		c = l
		z = w
		goto q
	}
	O = w
	goto k
r:
	G = q + A*12
	H = 0
	I = q
	goto x
t:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ab)
	goto u
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	ax = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ax
	goto w
y:
	J = c + 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al&1 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L == J {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an - N
	w = N
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J != K {
		goto D
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am + 1
	goto e
D:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto E
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay&-256 + 286
	goto c
m:
	S = 1
	aq = base.I32_div_u_s(R|2, int32(3))
	x = S << (uint(0-base.I32_clz(aq-S)) % 32)
	goto n
o:
	U = 1
	au = base.I32_div_u_s(T|2, int32(3))
	y = U << (uint(0-base.I32_clz(au-U)) % 32)
	goto p
}
func Fn7072(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, F, f, g, G, ay, H, I, J, az, q, r, K, s, e, L int32
	var aA, N, aB, O, P, aC, t, u, Q, h, aD, R, S, aE, v, w int32
	var T, d, U, V, aF, W, X, aG, x, y, Y, z, Z, aa, aH, A int32
	var B, ab, i, ac, ad, ae, aI, C, c, af, aJ, j, ag, aK, ah, ai int32
	var aj, ak, al, am, an, k, ao, aL, ap, l, aq, aM, ar, n, as, aN int32
	var at, o, au, aO, av, D, aw, aP, aQ, aR, E, ax, aS, aT int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if F != 0 {
		goto n
	}
	q = p
o:
	if q != 16 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if K != 0 {
		goto r
	}
	t = r
s:
	if t != 4 {
		goto t
	}
u:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if Q != 0 {
		goto v
	}
	v = u
w:
	if v != 72 {
		goto x
	}
y:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if T != 0 {
		goto z
	}
	x = w
A:
	if x != 136 {
		goto B
	}
C:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Y != 0 {
		goto D
	}
	A = y
E:
	if A != 20 {
		goto F
	}
G:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ab != 0 {
		goto H
	}
	C = B
I:
	if C != 28 {
		goto J
	}
K:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	af = 1
	aJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(af)))
	if aJ != af {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+148))
	if j == 0 {
		goto b
	}
	ag = 1
	aK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(j))), base.Ui32(ag)))
	if aK != ag {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if ah != 1 {
		goto L
	}
M:
	m.StepsLeft = a - 1
	Fn1062(m, j)
	b = m.M
	a = m.StepsLeft
b:
	ai = *(*int32)(unsafe.Add(b, uint32(c)+144))
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = 0
	if ai != 0 {
		goto N
	}
O:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if aj != 8 {
		goto P
	}
Q:
	ak = *(*int32)(unsafe.Add(b, uint32(c)+120))
	if ak != 8 {
		goto R
	}
S:
	al = *(*int32)(unsafe.Add(b, uint32(c)+108))
	if al != 1 {
		goto T
	}
U:
	am = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if am != 8 {
		goto V
	}
W:
	m.StepsLeft = a - 1
	an = Fn932(m, c - -64)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		goto X
	}
	aR = m.G1
	*(*int32)(unsafe.Add(b, uint32(aR+40))) = an
	m.StepsLeft = a - 1
	Fn990(m, 8529987)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[7])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = p
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(f+12)))
	if g == 0 {
		goto c
	}
	G = 1
	ay = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(g))), base.Ui32(G)))
	if ay != G {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if H != 1 {
		goto Z
	}
aa:
	m.StepsLeft = a - 1
	Fn1062(m, g)
	b = m.M
	a = m.StepsLeft
c:
	I = *(*int32)(unsafe.Add(b, uint32(f)))
	if I != 1 {
		goto ab
	}
ac:
	J = f + 16
	if uint32(J) < uint32(p+F<<4) {
		f = J
		goto Y
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	q = az
	goto o
Z:
	m.StepsLeft = a - 1
	Fn1062(m, H)
	b = m.M
	a = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = a - 1
	Fn1062(m, I)
	b = m.M
	a = m.StepsLeft
	goto ac
p:
	m.StepsLeft = a - 1
	Fn1062(m, q)
	b = m.M
	a = m.StepsLeft
	goto q
r:
	s = r
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(s)))
	if e == 0 {
		goto d
	}
	L = 1
	aA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(e))), base.Ui32(L)))
	if aA != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if N != 1 {
		goto ae
	}
af:
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(e)+56)))
	if aB == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if O == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1062(m, O)
	b = m.M
	a = m.StepsLeft
e:
	m.StepsLeft = a - 1
	Fn1062(m, e)
	b = m.M
	a = m.StepsLeft
d:
	P = s + 4
	if uint32(P) < uint32(r+K<<2) {
		s = P
		goto ad
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	t = aC
	goto s
ae:
	m.StepsLeft = a - 1
	Fn1062(m, N)
	b = m.M
	a = m.StepsLeft
	goto af
t:
	m.StepsLeft = a - 1
	Fn1062(m, t)
	b = m.M
	a = m.StepsLeft
	goto u
v:
	h = u
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(h+56))))
	if aD == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(b, uint32(h+12)))
	if R == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn1062(m, R)
	b = m.M
	a = m.StepsLeft
f:
	S = h + 72
	if uint32(S) < uint32(u+Q*72) {
		h = S
		goto ag
	}
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	v = aE
	goto w
x:
	m.StepsLeft = a - 1
	Fn1062(m, v)
	b = m.M
	a = m.StepsLeft
	goto y
z:
	d = w
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(d+124)))
	if U != 1 {
		goto ai
	}
aj:
	V = *(*int32)(unsafe.Add(b, uint32(d+76)))
	if V != d+88 {
		goto ak
	}
al:
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(d - -64))))
	if aF == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, uint32(d+20)))
	if W == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn1062(m, W)
	b = m.M
	a = m.StepsLeft
g:
	X = d + 136
	if uint32(X) < uint32(w+T*136) {
		d = X
		goto ah
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	x = aG
	goto A
ai:
	m.StepsLeft = a - 1
	Fn1062(m, U)
	b = m.M
	a = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = a - 1
	Fn1062(m, V)
	b = m.M
	a = m.StepsLeft
	goto al
B:
	m.StepsLeft = a - 1
	Fn1062(m, x)
	b = m.M
	a = m.StepsLeft
	goto C
D:
	z = y
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(z)))
	if Z != 1 {
		goto an
	}
ao:
	aa = z + 20
	if uint32(aa) < uint32(y+Y*20) {
		z = aa
		goto am
	}
	aH = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	A = aH
	goto E
an:
	m.StepsLeft = a - 1
	Fn1062(m, Z)
	b = m.M
	a = m.StepsLeft
	goto ao
F:
	m.StepsLeft = a - 1
	Fn1062(m, A)
	b = m.M
	a = m.StepsLeft
	goto G
H:
	i = B
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(i+12)))
	if ac != 1 {
		goto aq
	}
ar:
	ad = *(*int32)(unsafe.Add(b, uint32(i)))
	if ad != 1 {
		goto as
	}
at:
	ae = i + 28
	if uint32(ae) < uint32(B+ab*28) {
		i = ae
		goto ap
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	C = aI
	goto I
aq:
	m.StepsLeft = a - 1
	Fn1062(m, ac)
	b = m.M
	a = m.StepsLeft
	goto ar
as:
	m.StepsLeft = a - 1
	Fn1062(m, ad)
	b = m.M
	a = m.StepsLeft
	goto at
J:
	m.StepsLeft = a - 1
	Fn1062(m, C)
	b = m.M
	a = m.StepsLeft
	goto K
a:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if E == 0 {
		goto h
	}
	ax = 1
	aS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(E))), base.Ui32(ax)))
	if aS != ax {
		goto h
	}
	m.StepsLeft = a - 1
	aT = Fn7071(m, E)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, aT)
	b = m.M
	a = m.StepsLeft
h:
	m.StepsLeft = a
	return l0
au:
	m.StepsLeft = a - 1
	Fn1062(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
L:
	m.StepsLeft = a - 1
	Fn1062(m, ah)
	b = m.M
	a = m.StepsLeft
	goto M
N:
	m.StepsLeft = a - 1
	Fn1062(m, ai)
	b = m.M
	a = m.StepsLeft
	goto O
P:
	m.StepsLeft = a - 1
	Fn1062(m, aj)
	b = m.M
	a = m.StepsLeft
	goto Q
R:
	m.StepsLeft = a - 1
	Fn1062(m, ak)
	b = m.M
	a = m.StepsLeft
	goto S
T:
	m.StepsLeft = a - 1
	Fn1062(m, al)
	b = m.M
	a = m.StepsLeft
	goto U
V:
	m.StepsLeft = a - 1
	Fn1062(m, am)
	b = m.M
	a = m.StepsLeft
	goto W
X:
	k = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if k == 0 {
		goto i
	}
	ao = 1
	aL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(k))), base.Ui32(ao)))
	if aL != ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if ap != 1 {
		goto av
	}
aw:
	m.StepsLeft = a - 1
	Fn1062(m, k)
	b = m.M
	a = m.StepsLeft
i:
	l = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if l == 0 {
		goto j
	}
	aq = 1
	aM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(l))), base.Ui32(aq)))
	if aM != aq {
		goto j
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ar != 1 {
		goto ax
	}
ay:
	m.StepsLeft = a - 1
	Fn1062(m, l)
	b = m.M
	a = m.StepsLeft
j:
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if n == 0 {
		goto k
	}
	as = 1
	aN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(n))), base.Ui32(as)))
	if aN != as {
		goto k
	}
	at = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if at != 1 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	Fn1062(m, n)
	b = m.M
	a = m.StepsLeft
k:
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o == 0 {
		goto l
	}
	au = 1
	aO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(o))), base.Ui32(au)))
	if aO != au {
		goto l
	}
	av = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if av != 1 {
		goto aB
	}
aC:
	m.StepsLeft = a - 1
	Fn1062(m, o)
	b = m.M
	a = m.StepsLeft
l:
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if D == 0 {
		goto m
	}
	aw = 1
	aP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(D))), base.Ui32(aw)))
	if aP != aw {
		goto m
	}
	m.StepsLeft = a - 1
	aQ = Fn7071(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, aQ)
	b = m.M
	a = m.StepsLeft
m:
	goto au
av:
	m.StepsLeft = a - 1
	Fn1062(m, ap)
	b = m.M
	a = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = a - 1
	Fn1062(m, ar)
	b = m.M
	a = m.StepsLeft
	goto ay
az:
	m.StepsLeft = a - 1
	Fn1062(m, at)
	b = m.M
	a = m.StepsLeft
	goto aA
aB:
	m.StepsLeft = a - 1
	Fn1062(m, av)
	b = m.M
	a = m.StepsLeft
	goto aC
}
func Fn7156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, f, h, g, i, c, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, n, o, p, j, av, z, X, aw, Y, ax int32
	var ay, d, q, Z, az, aA, aB, aa, aC, aD, aE, ab, aF, r, ac, A int32
	var aG, ad, k, aH, ae, l, B, af, aI, C, aJ, e, ag, s, aK, ah int32
	var aL, aM, aN, aO, aP, aQ, ai, aj, aR, aS, t, ak, aT, aU, aV, al int32
	var aW, u, am, an, ao, aX, aY, aZ, ap, aq, D, a0, v, a1, w, a2 int32
	var a3, x, a4, ar, a5, y, a6 int32
	var as, E, a7, F, at int64
	au = m.G0
	f = au - 32
	m.G0 = f
	h = 8400648
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if i == c {
		d = h
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	H = c + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	I = G & 255
	if 0 <= G {
		goto g
	}
	if i == H {
		d = h
		goto a
	}
	J = I & 127
	K = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	L = c + 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	N = K & 255
	if 0 <= K {
		goto h
	}
	if i == L {
		d = h
		goto a
	}
	O = N<<7&16256 | J
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	Q = c + 3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	R = P & 255
	if 0 <= P {
		goto i
	}
	if i == Q {
		d = h
		goto a
	}
	S = R<<14&2080768 | O
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	U = c + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	V = T & 255
	if 0 <= T {
		goto j
	}
	if i == U {
		d = h
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c + 5
	if 15 < uint32(W) {
		d = h
		goto a
	}
	j = V<<21&266338304 | W<<28 | S
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(av)+32))
	X = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(X) <= uint32(j) {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)+20))
	Y = 2
	ax = *(*int32)(unsafe.Add(a, uint32(aw+j<<(uint(Y)%32))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+15)))
	if ay == Y {
		r = j
		ac = z
		A = X
		goto m
	}
	d = 8507591
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if Z != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = az + aA - aB
o:
	m.StepsLeft = b - 1
	aC = Fn7050(m, q, aa, d)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	r = aD
	ac = ab
	A = aF
m:
	if uint32(A) <= uint32(r) {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ad = 2
	k = *(*int32)(unsafe.Add(a, uint32(aG+r<<(uint(ad)%32))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if aH != ad {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+20))
	l = ae - 1
	B = ae<<4 - 16
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l < 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(af) <= uint32(l) {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	as = *(*int64)(unsafe.Add(a, uint32(aI+B)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 510
	if uint32(int32(uint32(base.I32_wrap_i64(as))>>1)&255-119) < 2 {
		goto v
	}
	E = as
w:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	C = f + 24
	aJ = m.G0
	e = aJ - 32
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if ag != 0 {
		goto x
	}
f:
	am = 0
	m.StepsLeft = b - 1
	Fn10874(m, am, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ar = 0
	a5 = m.G0
	y = a5 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	m.StepsLeft = b - 1
	a6 = Fn10873(m, 8584077, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = a6
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a3 = m.G0
	x = a3 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	m.StepsLeft = b - 1
	a4 = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = a4
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a1 = m.G0
	w = a1 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	m.StepsLeft = b - 1
	a2 = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = a2
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return v
c:
	j = int32(int64(p<<(uint(n)%32)) | int64(o))
	goto k
g:
	n = 0
	o = 0
	p = I
	goto c
h:
	n = 7
	o = J
	p = N
	goto c
i:
	n = 14
	o = O
	p = R
	goto c
j:
	n = 21
	o = S
	p = V
	goto c
l:
	d = 8517077
	goto a
n:
	aa = Z
	goto o
p:
	v = 0
	goto b
t:
	an = l0 + 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ao == aX {
		goto z
	}
	ap = ao
A:
	aq = 1
	D = ap + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	if D == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(a0+D<<3-8))) = base.I64_extend_i32_u(k)<<9 | 200
	v = aq
	goto b
B:
	v = 0
	goto b
v:
	E = 254
	goto w
C:
	if u != 0 {
		l = l - 1
		B = B - 16
		goto s
	}
	goto B
d:
	m.G0 = e + 32
	goto C
e:
	F = *(*int64)(unsafe.Add(a, uint32(C)))
	if F&510 == 256 {
		u = 1
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ak == 0 {
		goto D
	}
	al = ak
E:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(e))) = at
	m.StepsLeft = b - 1
	aW = Fn7388(m, t, aS, al, e+8, e)
	a = m.M
	b = m.StepsLeft
	u = aW
	goto d
x:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	ah = aK + ag<<4
	aL = *(*int32)(unsafe.Add(a, uint32(ah-8)))
	if s == aL {
		goto F
	}
	if s == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int64)(unsafe.Add(a, uint32(aQ+s<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(C))) = a7
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai - 1
	goto e
G:
	if s != 0 {
		goto H
	}
	aj = 8485692
I:
	m.StepsLeft = b - 1
	aR = Fn7124(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto e
	}
	u = 0
	goto d
F:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ah-4))))
	if aM != 1 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 256
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aO+1) <= uint32(aN) {
		goto e
	}
	m.StepsLeft = b - 1
	aP = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto e
	}
	u = 0
	goto d
H:
	aj = 8484990
	goto I
D:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	al = aT + aU - aV
	goto E
z:
	m.StepsLeft = b - 1
	aY = Fn11044(m, an, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ap = aZ
		goto A
	}
	v = 0
	goto b
}
func Fn7190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, c, aU, f, V, aV, W, aW, aX, aY, aZ, a0, a1, e, H, a2 int32
	var X, a3, Y, Z, a4, a5, aa, ab, a6, a7, h, g, a8, ac, a9, l int32
	var d, ba, i, bb, I, ad, bc, J, j, K, n, ae, L, k, N, af int32
	var O, ag, bd, be, o, ah, bf, ai, p, aj, bg, ak, q, al, bh, am int32
	var bi, r, bj, s, an, bk, ao, t, ap, bl, aq, u, ar, bm, as, at int32
	var bn, P, bo, bp, bq, br, au, av, v, aw, bs, bt, w, ax, bu, ay int32
	var x, az, bv, aA, y, aB, bw, aC, bx, by, bz, z, bA, Q, bB, R int32
	var A, bC, B, aD, bD, aE, C, aF, bE, aG, D, aH, bF, aI, E, aJ int32
	var bG, aK, F, aL, bH, aM, G, aN, bI, aO, bJ, bK, bL, bM, bN, S int32
	var T, aP, aQ, U, bO, bP, bQ, bR, bS, bT, aR, aS, bU, bV, bW, bX int64
	var bY, bZ int64
	_, _, _, _ = by, bA, bB, bL
	aT = m.G0
	c = aT - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = aU
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if aV&48 != 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aW != 25437567 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+672))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if aY == a0 {
		goto v
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if a1 != 0 {
		h = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if e == 0 {
		h = e
		goto a
	}
	H = e & -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a2 != 0 {
		h = e
		goto a
	}
	X = H - -64
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(e)>>6)&16380-256)))))
	Y = int32(uint32(e) >> 3)
	if int32(uint32(a3)>>(uint(Y)%32))&1 != 0 {
		h = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if a4 != 0 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if a5 == 1 {
		h = e
		goto a
	}
	aa = 1
	ab = Y&131071 + aa
	a6 = 0
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(ab)>>3)&32764-256)))))
	if int32(uint32(a7)>>(uint(ab)%32))&aa == a6 {
		h = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
a:
	g = h
b:
	if g != 0 {
		goto x
	}
y:
	if g != 0 {
		goto z
	}
A:
	ac = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 383, ac, 3)
	a = m.M
	b = m.StepsLeft
	S = ac
g:
	m.G0 = c + 112
	m.StepsLeft = b
	return S
t:
	g = f
	goto b
u:
	g = f
	goto b
v:
	g = f
	goto b
w:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	g = e
	goto b
x:
	if g != f {
		f = g
		goto s
	}
	goto y
B:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+103)))
	if a9 == 0 {
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 12
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	P = 1
	m.StepsLeft = b - 1
	bo = Fn5321(m, at, P)
	a = m.M
	b = m.StepsLeft
	bp = bo ^ P
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(bp)
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(c))) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	bq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	br = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	au = Fn7103(m, bq, br, c)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto D
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(av)
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aw
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bs
	bU = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = bW
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+36)))
	if bt != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto h
	}
	ax = 1
	bu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(ax)))
	if bu != ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ay != 1 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x == 0 {
		goto i
	}
	az = 1
	bv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(az)))
	if bv != az {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aA != 1 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
i:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y == 0 {
		goto d
	}
	aB = 1
	bw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y))), base.Ui32(aB)))
	if bw != aB {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aC != 1 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+36)) = uint8(bx)
	if v != 0 {
		goto K
	}
	z = aw
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = z
	if z != 0 {
		goto M
	}
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Q
	if Q != 0 {
		goto O
	}
P:
	R = c + 68
	bX = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+28)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+20)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = bZ
	A = c + 56
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+36)))
	if bC != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B == 0 {
		goto j
	}
	aD = 1
	bD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(aD)))
	if bD != aD {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aE != 1 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
j:
	C = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if C == 0 {
		goto k
	}
	aF = 1
	bE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(aF)))
	if bE != aF {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aG != 1 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
k:
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	if D == 0 {
		goto c
	}
	aH = 1
	bF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(aH)))
	if bF != aH {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aI != 1 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto l
	}
	aJ = 1
	bG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(aJ)))
	if bG != aJ {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aK != 1 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F == 0 {
		goto m
	}
	aL = 1
	bH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(aL)))
	if bH != aL {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aM != 1 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto n
	}
	aN = 1
	bI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G))), base.Ui32(aN)))
	if bI != aN {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aO != 1 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
n:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if bJ == 0 {
		goto ac
	}
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	S = au
	goto g
z:
	m.StepsLeft = b - 1
	a8 = Fn6192(m, l0, g, c+108, c+104, c+103)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto B
	}
	goto A
C:
	l = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ba = m.G0
	i = ba - 16
	m.G0 = i
	T = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	bb = Fn7411(m, l, l+d, i+8)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto ae
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = base.B2i32(uint32(I) <= uint32(d))
	if ad == 0 {
		goto af
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(bc) <= uint32(d) {
		goto ag
	}
	if ad == 0 {
		goto ah
	}
	aQ = base.I64_extend_i32_u(I) | base.I64_extend_i32_u(d)<<32
	J = d
ai:
	if uint32(d) < uint32(J) {
		goto aj
	}
	j = J
	K = I
	U = aQ
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if l != 0 {
		goto al
	}
	n = 1
am:
	if K != 0 {
		goto an
	}
	ae = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	L = base.I32_wrap_i64(int64(uint64(U) >> 32))
	if uint32(d) < uint32(L) {
		goto ap
	}
	k = base.I32_wrap_i64(U)
	if uint32(d) < uint32(k) {
		goto aq
	}
	if k != L {
		goto ar
	}
	N = 0
as:
	if N != 0 {
		goto at
	}
	af = 1
au:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L - k
	if uint32(d) < uint32(j) {
		goto av
	}
	if d != j {
		goto aw
	}
	O = 0
ax:
	if O != 0 {
		goto ay
	}
	ag = 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d - j
	m.G0 = i + 16
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(bd)
	bO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bQ
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+36)))
	if be != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto o
	}
	ah = 1
	bf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(ah)))
	if bf != ah {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ai != 1 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
o:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p == 0 {
		goto p
	}
	aj = 1
	bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(aj)))
	if bg != aj {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ak != 1 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == 0 {
		goto e
	}
	al = 1
	bh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(al)))
	if bh != al {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if am != 1 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
e:
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+36)) = uint8(bi)
	bR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bT
	r = c + 56
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	if bj != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s == 0 {
		goto q
	}
	an = 1
	bk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(an)))
	if bk != an {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ao != 1 {
		goto aG
	}
aH:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
q:
	t = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if t == 0 {
		goto r
	}
	ap = 1
	bl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(ap)))
	if bl != ap {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aq != 1 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
r:
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if u == 0 {
		goto f
	}
	ar = 1
	bm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(ar)))
	if bm != ar {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if as != 1 {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
f:
	S = 1
	goto g
aM:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8618601
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8618601
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8618923
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8595337
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	j = d
	K = d
	U = base.I64_extend_i32_u(d) * 4294967297
	goto ak
ag:
	aP = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aQ = aP
	J = base.I32_wrap_i64(int64(uint64(aP) >> 32))
	goto ai
al:
	n = l
	goto am
an:
	ae = n
	goto ao
ar:
	if uint32(d) <= uint32(k) {
		goto aN
	}
	N = k + n
	goto as
at:
	af = N
	goto au
aw:
	if uint32(d) <= uint32(j) {
		goto aM
	}
	O = j + n
	goto ax
ay:
	ag = O
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto aL
D:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c
E:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	by = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v))), base.Ui32(int32(1))))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = bz
	goto L
M:
	bA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(int32(1))))
	goto N
O:
	bB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Q))), base.Ui32(int32(1))))
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	bL = Fn5321(m, bK, 0)
	a = m.M
	b = m.StepsLeft
	goto ad
}
func Fn7239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, o, C, aC, d, D, aD, aE, aF, E, aG, F, c, aH, G, H int32
	var I, J, K, L, N, O, aI, k, h, P, Q, j, R, p, aJ, t int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, e, S, T, U, V, u int32
	var q, W, l, aU, aV, f, aW, n, X, v, Y, r, Z, aa, ab, ac int32
	var w, ad, ae, af, aX, ag, ah, ai, aj, ak, x, y, z, al, aY, am int32
	var an, ao, A, B, ap, aZ, a0, aq, ar, a1, a2, s, a3, as, a4, at int32
	var a5, a6, a7 int32
	var au, av, aw, ax, g, ay, az, aA, i int64
	_, _, _ = a3, a6, a7
	aB = m.G0
	o = aB - 16
	m.G0 = o
	au = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	if au&-4294967296 == -523986010112 {
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(au))))
	if av&510 != 200 {
		goto e
	}
	C = base.I32_wrap_i64(int64(uint64(av) >> 9))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	d = C - aC
	D = 1
	aD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(D)))
	if aD != D {
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE == 1 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != 0 {
		goto j
	}
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if k == 0 {
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(k)))
	ax = 510
	g = aw & ax
	if g == ax {
		goto a
	}
	h = base.I32_wrap_i64(int64(uint64(aw) >> 1))
	P = h & 255
	if 12 <= uint32(P-105) {
		goto n
	}
o:
	if 237 < uint64(g) {
		e = h
		i = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if j == 0 {
		e = h
		i = g
		goto b
	}
	R = 1
	switch j&(j<<(uint(R)%32)^-1)&3 - R {
	case 0:
		e = h
		i = g
		goto b
	default:
	case 2:
		goto p
	}
	p = j & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aJ != 0 {
		e = h
		i = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if aK == 0 {
		e = h
		i = g
		goto b
	}
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aL)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		e = h
		i = g
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aM == 1 {
		goto q
	}
r:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	Fn3508(m, aR, j&-4, aT)
	a = m.M
	b = m.StepsLeft
	ay = *(*int64)(unsafe.Add(a, uint32(k)))
	az = 510
	aA = ay & az
	if aA == az {
		goto a
	}
	e = base.I32_wrap_i64(int64(uint64(ay) >> 1))
	i = aA
b:
	S = e & 255
	if 12 <= uint32(S-105) {
		goto s
	}
t:
	if 237 < uint64(i) {
		goto a
	}
	U = e & 255
	if 12 <= uint32(U-105) {
		goto u
	}
v:
	u = k + 8
	q = *(*int32)(unsafe.Add(a, uint32(u)))
	if q == 0 {
		goto a
	}
	W = 1
	switch q&(q<<(uint(W)%32)^-1)&3 - W {
	case 0:
		goto a
	default:
	case 2:
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if aU != 1 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+228))
	if u == aV {
		goto x
	}
	f = l + 200
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aW == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = -2
	v = *(*int32)(unsafe.Add(a, uint32(o+12)))
	Y = v * -480352335
	if uint32(Y) <= 1 {
		goto y
	}
	r = Y & X
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aa = int32(uint32(r) >> (uint(Z) % 32))
	ab = aa << 2
	ac = n + ab
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	if w == 0 {
		goto a
	}
	ad = 32 - Z
	if n != 0 {
		goto A
	}
	ae = 0
B:
	af = n + ae<<2
	if r == w&-2 {
		goto C
	}
D:
	ag = -1
	ah = int32(int64(ag<<(uint(ad)%32)) ^ int64(ag))
	ai = ah & (aa + 1)
	aj = n + ai<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		goto a
	}
	x = 2
	y = ak
	z = ai
	al = aj
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == y&-2 {
		goto F
	}
G:
	am = (x + z) & ah
	an = n + am<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		x = x + 1
		y = ao
		z = am
		al = an
		goto E
	}
a:
	as = l1 & -1048576
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a4 == 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = o + 16
	m.StepsLeft = b
	return
h:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aF)
	m.StepsLeft = b - 1
	Fn3820(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto k
l:
	F = 0
	c = d + 16
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	switch aH - 1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
c:
	O = F + 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(O) < uint32(aI) {
		F = O
		c = c + 312
		goto J
	}
	goto m
f:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto c
L:
	I = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if I != 4 {
		goto M
	}
N:
	J = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if J != c+60 {
		goto O
	}
P:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K != c+40 {
		goto Q
	}
R:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L == 16 {
		goto c
	}
	N = L
	goto f
K:
	G = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if G != c+176 {
		goto S
	}
T:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H != c+32 {
		N = H
		goto f
	}
	goto c
S:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto T
M:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto R
n:
	Q = P - 100
	if base.B2i32(27 < uint32(Q))|base.B2i32(int32(1)<<(uint(Q)%32)&251658241 == 0) != 0 {
		e = h
		i = g
		goto b
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+172)))
	if aO != aQ {
		e = h
		i = g
		goto b
	}
	goto r
s:
	T = S - 100
	if base.B2i32(27 < uint32(T))|base.B2i32(int32(1)<<(uint(T)%32)&251658241 == 0) != 0 {
		goto a
	}
	goto t
u:
	V = U - 100
	if base.B2i32(27 < uint32(V))|base.B2i32(int32(1)<<(uint(V)%32)&251658241 == 0) != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l)+228)) = 0
	goto a
y:
	r = X
	goto z
A:
	ae = int32(1) << (uint(ad) % 32)
	goto B
g:
	if uint32(A) < 2 {
		goto a
	}
	if A&1 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = 1
	ar = a0 - aq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a2 != 0 {
		goto W
	}
	s = 0
X:
	if base.B2i32(uint32(s) < 5)|base.B2i32(uint32(int32(uint32(s)>>2)) < uint32(ar)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn1135(m, f, int32(uint32(s)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
C:
	aX = *(*int32)(unsafe.Add(a, uint32(ab+af)))
	if aX == v {
		A = w
		B = ac
		goto g
	}
	goto D
F:
	aY = *(*int32)(unsafe.Add(a, uint32(af+z<<2)))
	if aY == v {
		A = y
		B = al
		goto g
	}
	goto G
U:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aZ + ap
	goto V
W:
	s = aq << (uint(32-a1) % 32)
	goto X
H:
	at = *(*int32)(unsafe.Add(a, uint32(as)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a5 == 5 {
		goto Y
	}
Z:
	a7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(at)+48)), base.Ui32(int32(24))))
	goto I
Y:
	a6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(at)+56)), base.Ui32(int32(24))))
	goto Z
}
func Fn7266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, K, C, f, L, N, O, P, a0, D, Q, R, S, a1, E, F int32
	var T, z, e, U, V, W, X, Y, Z, a2, G, aa, ab, ac, a3, H int32
	var ad, ae, af, ag, ah, c, a4, n, a5, o, ai, aj, ak, a6, al, a7 int32
	var a8, a9, ba, p, q, am, an, ao, bb, ap, bc, bd, be, bf, r, s int32
	var aq, ar, as, bg, at, bh, bi, bj, g, au, h, av, i, aw, ax, ay int32
	var az, aA, aB, aC, aD, I, aE, A, aF, aG, bk, J, aH, aI, aJ, aK int32
	var d, bl, t, bm, u, aL, aM, aN, bn, aO, bo, bp, bq, br, v, w int32
	var aP, aQ, aR, bs, aS, bt, bu, bv, bw, x, y, aT, aU, aV, bx, aW int32
	var by, bz, bA, j, aX, k, aY, l, aZ int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25519632
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1884))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1888))
	if K != 0 {
		C = B
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = C + 4
			*(*int32)(unsafe.Add(a, uint32(f))) = 25412780
			L = *(*int32)(unsafe.Add(a, uint32(f)+24))
			if L != 0 {
				m.StepsLeft = b - 1
				Fn964(m, L)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
			N = *(*int32)(unsafe.Add(a, uint32(f)+4))
			if N != 12 {
				m.StepsLeft = b - 1
				Fn1062(m, N)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = 12
			} else {
			}
			O = *(*int32)(unsafe.Add(a, uint32(f)+32))
			P = 0
			*(*int32)(unsafe.Add(a, uint32(f)+32)) = P
			if O == P {
				a0 = 0
				*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(a0)
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, O)
				a = m.M
				b = m.StepsLeft
				D = 0
				*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(D)
				Q = *(*int32)(unsafe.Add(a, uint32(f)+32))
				*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
				if Q == D {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, Q)
					a = m.M
					b = m.StepsLeft
				}
			}
			R = *(*int32)(unsafe.Add(a, uint32(f)+4))
			if R != 12 {
				m.StepsLeft = b - 1
				Fn1062(m, R)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			S = C + 44
			if uint32(S) < uint32(B+K*44) {
				C = S
				continue
			}
			break
			break
		}
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+1884))
		E = a1
	} else {
		E = B
	}
	if l0+1896 != E {
		m.StepsLeft = b - 1
		Fn1062(m, E)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	if T != 0 {
		z = F
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			e = z + 4
			*(*int32)(unsafe.Add(a, uint32(e))) = 25412812
			U = z + 56
			V = *(*int32)(unsafe.Add(a, uint32(U)))
			*(*int32)(unsafe.Add(a, uint32(U))) = 0
			if V != 0 {
				m.StepsLeft = b - 1
				Fn1062(m, V)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(e))) = 25412780
			W = *(*int32)(unsafe.Add(a, uint32(e)+24))
			if W != 0 {
				m.StepsLeft = b - 1
				Fn964(m, W)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
			X = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if X != 12 {
				m.StepsLeft = b - 1
				Fn1062(m, X)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = 12
			} else {
			}
			Y = *(*int32)(unsafe.Add(a, uint32(e)+32))
			Z = 0
			*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
			if Y == Z {
				a2 = 0
				*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a2)
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Y)
				a = m.M
				b = m.StepsLeft
				G = 0
				*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(G)
				aa = *(*int32)(unsafe.Add(a, uint32(e)+32))
				*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
				if aa == G {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, aa)
					a = m.M
					b = m.StepsLeft
				}
			}
			ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if ab != 12 {
				m.StepsLeft = b - 1
				Fn1062(m, ab)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			ac = z + 60
			if uint32(ac) < uint32(F+T*60) {
				z = ac
				continue
			}
			break
			break
		}
		a3 = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
		H = a3
	} else {
		H = F
	}
	if l0+1404 != H {
		m.StepsLeft = b - 1
		Fn1062(m, H)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if ad != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, ad)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1368))
	if ae != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, ae)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+1356))
	if af != 8 {
		m.StepsLeft = b - 1
		Fn1062(m, af)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+1344))
	if ag != 16 {
		m.StepsLeft = b - 1
		Fn1062(m, ag)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1304))
	if ah != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, ah)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = l0 + 1240
	a4 = m.G0
	n = a4 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a5 != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			ai = 0
			*(*int32)(unsafe.Add(a, uint32(c))) = ai
			aj = *(*int32)(unsafe.Add(a, uint32(o)))
			*(*int32)(unsafe.Add(a, uint32(o))) = ai
			ak = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = aj
			if ak != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, ak)
				a = m.M
				b = m.StepsLeft
				a6 = *(*int32)(unsafe.Add(a, uint32(c)))
				al = a6
			} else {
				al = aj
			}
			if al == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			} else {
			}
			a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
			a8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = a7 + (o - a8)
			*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, o)
			a = m.M
			b = m.StepsLeft
			a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if a9 != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ba != 0 {
		p = l0 + 1248
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			am = 0
			*(*int32)(unsafe.Add(a, uint32(p))) = am
			an = *(*int32)(unsafe.Add(a, uint32(q)))
			*(*int32)(unsafe.Add(a, uint32(q))) = am
			ao = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = an
			if ao != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, ao)
				a = m.M
				b = m.StepsLeft
				bb = *(*int32)(unsafe.Add(a, uint32(p)))
				ap = bb
			} else {
				ap = an
			}
			if ap == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			} else {
			}
			bc = *(*int32)(unsafe.Add(a, uint32(c)+36))
			bd = *(*int32)(unsafe.Add(a, uint32(q)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = bc + (q - bd)
			*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, q)
			a = m.M
			b = m.StepsLeft
			be = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if be != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bf != 0 {
		r = l0 + 1256
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			aq = 0
			*(*int32)(unsafe.Add(a, uint32(r))) = aq
			ar = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(s))) = aq
			as = *(*int32)(unsafe.Add(a, uint32(r)))
			*(*int32)(unsafe.Add(a, uint32(r))) = ar
			if as != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, as)
				a = m.M
				b = m.StepsLeft
				bg = *(*int32)(unsafe.Add(a, uint32(r)))
				at = bg
			} else {
				at = ar
			}
			if at == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
			} else {
			}
			bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
			bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh + (s - bi)
			*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, s)
			a = m.M
			b = m.StepsLeft
			bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if bj != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = n + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1256))
	*(*int32)(unsafe.Add(a, uint32(l0)+1256)) = 0
	if g != 0 {
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
			au = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = 0
			if au != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, au)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1248))
	*(*int32)(unsafe.Add(a, uint32(l0)+1248)) = 0
	if h != 0 {
		if h != 0 {
			*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 16
			av = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = 0
			if av != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, av)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if i != 0 {
		if i != 0 {
			*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 16
			aw = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = 0
			if aw != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, aw)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+1228))
	if ax != 8 {
		m.StepsLeft = b - 1
		Fn1062(m, ax)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+1216))
	if ay != 8 {
		m.StepsLeft = b - 1
		Fn1062(m, ay)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b - 1
	Fn4726(m, l0+544)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if az != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, az)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	if aA != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, aA)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if aB != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, aB)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if aC != 4 {
		m.StepsLeft = b - 1
		Fn1062(m, aC)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aD != 1 {
		m.StepsLeft = b - 1
		Fn1062(m, aD)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	if aE != 0 {
		A = I
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aF = *(*int32)(unsafe.Add(a, uint32(A)))
			if aF != A+12 {
				m.StepsLeft = b - 1
				Fn1062(m, aF)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			aG = A + 28
			if uint32(aG) < uint32(I+aE*28) {
				A = aG
				continue
			}
			break
			break
		}
		bk = *(*int32)(unsafe.Add(a, uint32(l0)+444))
		J = bk
	} else {
		J = I
	}
	if J != 28 {
		m.StepsLeft = b - 1
		Fn1062(m, J)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if aH != 28 {
		m.StepsLeft = b - 1
		Fn1062(m, aH)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	if aI != 1 {
		m.StepsLeft = b - 1
		Fn1062(m, aI)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if aJ != l0+228 {
		m.StepsLeft = b - 1
		Fn1062(m, aJ)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aK != l0+88 {
		m.StepsLeft = b - 1
		Fn1062(m, aK)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = l0 + 24
	bl = m.G0
	t = bl - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bm != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			u = *(*int32)(unsafe.Add(a, uint32(d)))
			aL = 0
			*(*int32)(unsafe.Add(a, uint32(d))) = aL
			aM = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = aL
			aN = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = aM
			if aN != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, aN)
				a = m.M
				b = m.StepsLeft
				bn = *(*int32)(unsafe.Add(a, uint32(d)))
				aO = bn
			} else {
				aO = aM
			}
			if aO == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
			} else {
			}
			bo = *(*int32)(unsafe.Add(a, uint32(d)+36))
			bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+36)) = bo + (u - bp)
			*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, u)
			a = m.M
			b = m.StepsLeft
			bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if bq != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if br != 0 {
		v = l0 + 32
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			aP = 0
			*(*int32)(unsafe.Add(a, uint32(v))) = aP
			aQ = *(*int32)(unsafe.Add(a, uint32(w)))
			*(*int32)(unsafe.Add(a, uint32(w))) = aP
			aR = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = aQ
			if aR != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, aR)
				a = m.M
				b = m.StepsLeft
				bs = *(*int32)(unsafe.Add(a, uint32(v)))
				aS = bs
			} else {
				aS = aQ
			}
			if aS == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
			} else {
			}
			bt = *(*int32)(unsafe.Add(a, uint32(d)+36))
			bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+36)) = bt + (w - bu)
			*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, w)
			a = m.M
			b = m.StepsLeft
			bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if bv != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bw != 0 {
		x = l0 + 40
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			aT = 0
			*(*int32)(unsafe.Add(a, uint32(x))) = aT
			aU = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = aT
			aV = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = aU
			if aV != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, aV)
				a = m.M
				b = m.StepsLeft
				bx = *(*int32)(unsafe.Add(a, uint32(x)))
				aW = bx
			} else {
				aW = aU
			}
			if aW == 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
			} else {
			}
			by = *(*int32)(unsafe.Add(a, uint32(d)+36))
			bz = *(*int32)(unsafe.Add(a, uint32(y)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+36)) = by + (y - bz)
			*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, y)
			a = m.M
			b = m.StepsLeft
			bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
			if bA != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = t + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	if j != 0 {
		if j != 0 {
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 16
			aX = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = 0
			if aX != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, aX)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	if k != 0 {
		if k != 0 {
			*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 16
			aY = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = 0
			if aY != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, aY)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if l != 0 {
		if l != 0 {
			*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 16
			aZ = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = 0
			if aZ != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, aZ)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, l)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, a2, E, a3, a4, F, G, a5, h, a6, a7, n, a8, H, ak int32
	var a9, I, ba, J, al, bb, K, am, an, bc, bd, L, be, bf, bg, d int32
	var N, O, bh, ao, ap, bi, bj, aq, bk, bl, bm, bn, bo, bp, bq, s int32
	var ar, br, bs, bt, as, at, bu, P, au, bv, av, bw, bx, Q, j, i int32
	var by, t, R, u, aw, bz, bA, ax, ay, az, v, bB, aA, aB, k, bC int32
	var o, p, g, S, w, aC, bD, bE, bF, aD, aE, T, U, aF, aG, x int32
	var aH, V, aI, W, y, bG, z, q, aJ, aK, bH, bI, bJ, X, bK, aL int32
	var Y, l, Z, r, aM, aN, aa, aO, aP, aQ, aR, aS, bL, aT, aU, bM int32
	var aV, bN, ab, ac, aW, ad, ae, bO, aX, bP, bQ, bR, bS, bT, bU, e int32
	var af, ag, bV, aY, aZ, bW, bX, a0, bY, bZ, b0, b1, b2, b3, b4, A int32
	var b5, b6, b7, b8, b9, ca, B, cb, cc, cd, ce, ah int32
	var C, cf, ai, cg, a1, ch, D, ci, aj, cj int64
	f = m.G0
	c = f + -64
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a2 == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(bt+40)))
	if a1&-4294967296 != -498216206336 {
		P = 0
		goto h
	}
	as = 0
	at = base.I32_wrap_i64(a1)
	if at == as {
		P = as
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at+16)))
	P = bu
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	au = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + -44
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -32
	Q = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bx
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[41])))
	X = bJ
o:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	if X == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	bK = m.G0
	aL = 16
	Y = bK - aL
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c
	m.StepsLeft = b - 1
	l = Fn5133(m, 8452120, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aL
	if l == 0 {
		goto i
	}
	Z = 0
	m.StepsLeft = b - 1
	r = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	if uint32(r) <= 2 {
		goto p
	}
	if uint32(r) < 1073741823 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bL + aT
	aU = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, aU)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bM - aT
	ac = aU
q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aW
	if ac != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	B = Z
c:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	ah = B
j:
	m.G0 = c - -64
	m.StepsLeft = b
	return ah
m:
	E = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 134, E, 1)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if a3 < 2 {
		ah = E
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a4
	F = f + -24
	G = 0
	a5 = m.G0
	h = a5 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	m.StepsLeft = b - 1
	a7 = Fn6741(m, l0, F)
	a = m.M
	b = m.StepsLeft
	if a7 == G {
		L = G
		goto k
	}
	n = l0 + 1128
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == a8 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a9
	I = l0 + 1104
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if I == ba {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == bb {
		goto w
	}
x:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = an
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bc == an {
		L = 1
		goto k
	}
	m.StepsLeft = b - 1
	bd = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	L = bd
k:
	be = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	m.G0 = h + 16
	if L != 0 {
		goto y
	}
	ar = E
z:
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	ah = ar
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = H + 3816
	ak = *(*int32)(unsafe.Add(a, uint32(H)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+3820)) = n
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = J + 3936
	al = *(*int32)(unsafe.Add(a, uint32(J)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+3940)) = I
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = K + 3816
	am = *(*int32)(unsafe.Add(a, uint32(K)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = n
	*(*int32)(unsafe.Add(a, uint32(K)+3820)) = n
	goto x
y:
	bg = m.G0
	d = bg - 96
	m.G0 = d
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(O+16)))
	if base.I32_wrap_i64(C)&N != 0 {
		s = N
		goto d
	}
	if base.B2i32(C&8 == 0) == 0 {
		goto A
	}
	ao = 32
	cf = *(*int64)(unsafe.Add(a, uint32(O+ao)))
	ap = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	ai = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 60
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0 + 56
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bj
	cg = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = cg
	m.StepsLeft = b - 1
	bk = Fn5157(m, l0, d+ao, 8637704, d+40, d+16, aq)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	s = bk
d:
	m.G0 = d + 96
	ar = s
	goto z
A:
	if C&16 != 0 {
		s = N
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(O+16))) = C&4294967278 | -541165879280
	m.StepsLeft = b - 1
	bh = Fn1950(m, l0, l2, F, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	s = bh
	goto d
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	B = 0
	goto c
B:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	i = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j + i
	by = m.G0
	t = by - 16
	m.G0 = t
	R = i & 2147483632
	if R != 0 {
		goto C
	}
D:
	ay = i & 15
	if ay == 0 {
		k = i
		goto e
	}
	az = ay
	v = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(j+v))))
	if bB < 0 {
		goto F
	}
	aA = 1
	aB = az - aA
	if aB != 0 {
		az = aB
		v = v + aA
		goto E
	}
	k = i
e:
	m.G0 = t + 16
	if k != i {
		goto G
	}
	aK = 0
H:
	m.StepsLeft = b - 1
	bH = Fn5985(m, l0, f+-12, aK)
	a = m.M
	b = m.StepsLeft
	X = bH
	goto o
C:
	u = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = j + u
	m.StepsLeft = b - 1
	bz = Fn311(m, aw)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto J
	}
	ax = u + 16
	if R != ax {
		u = ax
		goto I
	}
	goto D
J:
	m.StepsLeft = b - 1
	Fn312(m, t+8, aw)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = bA + u
	goto e
F:
	k = v
	goto e
G:
	if uint32(i) < uint32(k) {
		goto B
	}
	bC = m.G0
	o = bC - 16
	m.G0 = o
	p = j + k
	g = i - k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = g & -16
	if S != 0 {
		goto L
	}
M:
	aE = g & 15
	if aE != 0 {
		goto N
	}
	q = 1
b:
	m.G0 = o + 16
	if q != 0 {
		goto O
	}
	aJ = 2
P:
	aK = aJ
	goto H
Q:
	m.StepsLeft = b - 1
	Fn237(m, y, g, 21522108)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn226(m, z, g, g, 21522124)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	W = 0
	if aI&254 != 194 {
		q = W
		goto b
	}
	y = V + 1
	if y == g {
		q = W
		goto b
	}
	if uint32(g) <= uint32(y) {
		goto Q
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(p+y))))
	if -64 <= bG {
		q = W
		goto b
	}
	z = V + 2
	if uint32(z) <= uint32(g) {
		goto S
	}
	goto R
L:
	w = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = p + w
	m.StepsLeft = b - 1
	bD = Fn311(m, aC)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		goto U
	}
	aD = w + 16
	if S != aD {
		w = aD
		goto T
	}
	goto M
U:
	m.StepsLeft = b - 1
	Fn312(m, o+8, aC)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	V = bE + w
	aI = bF
	goto l
N:
	T = p + g&2147483632
	U = S
	aF = aE
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if aG < 0 {
		V = U
		aI = aG
		goto l
	}
	x = 1
	aH = aF - x
	if aH != 0 {
		T = T + x
		U = U + x
		aF = aH
		goto V
	}
	q = x
	goto b
S:
	p = p + z
	g = g - z
	goto K
O:
	aJ = 1
	goto P
f:
	ac = ab
	goto q
a:
	m.StepsLeft = b - 1
	bN = Fn5977(m, l0, l, r, Z)
	a = m.M
	b = m.StepsLeft
	ab = bN
	goto f
W:
	aV = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[41])))
	if aV != 0 {
		ab = aV
		goto f
	}
	goto a
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		goto W
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[42])))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == 1 {
		goto X
	}
	if base.I32_extend8_s(aa) < 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[43]))))
	if aO == 255 {
		goto a
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if aP < 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[43]))))
	if aQ == 255 {
		goto a
	}
	aR = aN + aO<<8 + aQ<<2
Y:
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto a
	}
	ab = aS
	goto f
X:
	aR = aN + aa<<2 + 16384
	goto Y
r:
	ad = f + -24
	ae = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	aX = Fn6532(m, l0, 11, f+-36, ad, ae, bO, 1, ae, f+-4, 25494920, 8637760)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX
	bP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if aX == ae {
		B = Z
		goto c
	}
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ch | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bT
	bU = m.G0
	e = bU - 96
	m.G0 = e
	af = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(ag+16)))
	if base.I32_wrap_i64(D)&af != 0 {
		A = af
		goto g
	}
	if base.B2i32(D&8 == 0) == 0 {
		goto Z
	}
	aY = 32
	ci = *(*int64)(unsafe.Add(a, uint32(ag+aY)))
	aZ = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ci
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bW
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aZ
	aj = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0 + 56
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bX
	cj = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = cj
	m.StepsLeft = b - 1
	bY = Fn5157(m, l0, e+aY, 8637704, e+40, e+16, a0)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	A = bY
g:
	m.G0 = e + 96
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	B = A
	goto c
Z:
	if D&16 != 0 {
		A = af
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(ag+16))) = D&4294967278 | -541165879280
	m.StepsLeft = b - 1
	bV = Fn1950(m, l0, l2, ad, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	A = bV
	goto g
}
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var bq uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, br, i, bs, af, B, C, ag, ah, bt, l, ai, bu, aj, bv int32
	var ak, D, r, bw, bx, by, bz, bA, bB, bC, bD, E, bE, s, al, n int32
	var bF, bG, e, bH, o, am, F, an, t, ao, ap, aq, ar, G, as, at int32
	var au, bI, av, aw, ax, ay, az, H, I, J, aA, bJ, aB, aC, aD, K int32
	var L, aE, bK, bL, aF, aG, bM, bN, u, bO, bP, aH, g, aI, p, bQ int32
	var bR, f, bS, q, aJ, N, aK, v, aL, aM, aN, aO, O, aP, aQ, aR int32
	var bT, aS, aT, aU, aV, aW, P, Q, R, aX, bU, aY, aZ, a0, S, T int32
	var a1, bV, bW, a2, a3, bX, bY, w, bZ, j, b0, a4, U, a5, b1, k int32
	var x, a6, b2, d, a7, V, y, a8, b3, a9, ba, z, b4, bb, bc, bd int32
	var be, W, X, Y, bf, Z, b5, aa, A, b6, ab, ac, b7, bg, bh, b8 int32
	var b9, bi, ca, cb, bj, cc, cd, ce, cf, ad, cg, ch, bk, ci, cj, bl int32
	var bm, ck, cl, bn, cm, cn, bo, co, cp, cq, cr, ae, cs, ct, bp, cu int32
	var cv, cw int64
	_, _, _, _, _, _, _ = bO, bZ, b6, cg, ci, cs, cu
	h = m.G0
	c = h + -64
	m.G0 = c
	br = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i != 0 {
		goto k
	}
	af = 0
l:
	B = af << 2
	C = i + B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ag = C + B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	ah = l0 + 16
	if i == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(bt) {
		goto f
	}
	l = i + 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = l + B
	if uint32(ai) < uint32(ag) {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	cv = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cw
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aj)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bv)
	m.StepsLeft = b - 1
	Fn7336(m, h+-56)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ak != D {
		goto p
	}
q:
	if l2 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7336(m, h+-32)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = c - -64
	m.StepsLeft = b
	return br
k:
	af = int32(1) << (uint(32-bs) % 32)
	goto l
n:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bu) < 2 {
		l = l + 4
		goto m
	}
	goto o
p:
	r = ak
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bx)
	if bw == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, 8487296)
	a = m.M
	b = m.StepsLeft
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bC)
	if bB != 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bE&1 != 0 {
		goto w
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == aH {
		j = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(aI&-1048576)))
	if p == 0 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if bQ != 1 {
		j = g
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if g == bR {
		goto x
	}
	f = p + 128
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bS == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = -2
	N = *(*int32)(unsafe.Add(a, uint32(h+-56)))
	aK = N * -480352335
	if uint32(aK) <= 1 {
		goto y
	}
	v = aK & aJ
z:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aM = int32(uint32(v) >> (uint(aL) % 32))
	aN = aM << 2
	aO = q + aN
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if O == 0 {
		goto b
	}
	aP = 32 - aL
	if q != 0 {
		goto A
	}
	aQ = 0
B:
	aR = q + aQ<<2
	if v == O&-2 {
		goto C
	}
D:
	aS = -1
	aT = int32(int64(aS<<(uint(aP)%32)) ^ int64(aS))
	aU = aT & (aM + 1)
	aV = q + aU<<2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		goto b
	}
	P = 2
	Q = aW
	R = aU
	aX = aV
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == Q&-2 {
		goto F
	}
G:
	aY = (P + R) & aT
	aZ = q + aY<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 0 {
		P = P + 1
		Q = a0
		R = aY
		aX = aZ
		goto E
	}
b:
	j = g
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b0 - a4
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(a4)
	U = j
g:
	a5 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	k = U + a5
	x = b1 + a5
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= uint32(k) {
		goto I
	}
	a6 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(b2) < 2 {
		k = k + a6
		x = x + a6
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if k != D {
		r = k
		goto t
	}
	goto q
u:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(by)
	U = r
	goto g
v:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = bD
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if bF != 1 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+156))
	if s == bG {
		goto J
	}
	e = n + 128
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = -2
	F = *(*int32)(unsafe.Add(a, uint32(h+-56)))
	an = F * -480352335
	if uint32(an) <= 1 {
		goto K
	}
	t = an & am
L:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ap = int32(uint32(t) >> (uint(ao) % 32))
	aq = ap << 2
	ar = o + aq
	G = *(*int32)(unsafe.Add(a, uint32(ar)))
	if G == 0 {
		goto a
	}
	as = 32 - ao
	if o != 0 {
		goto M
	}
	at = 0
N:
	au = o + at<<2
	if t == G&-2 {
		goto O
	}
P:
	av = -1
	aw = int32(int64(av<<(uint(as)%32)) ^ int64(av))
	ax = aw & (ap + 1)
	ay = o + ax<<2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 0 {
		goto a
	}
	H = 2
	I = az
	J = ax
	aA = ay
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == I&-2 {
		goto R
	}
S:
	aB = (H + J) & aw
	aC = o + aB<<2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		H = H + 1
		I = aD
		J = aB
		aA = aC
		goto Q
	}
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bP + 1
	j = s
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = 0
	goto a
K:
	t = am
	goto L
M:
	at = int32(1) << (uint(as) % 32)
	goto N
h:
	if uint32(K) < 2 {
		goto a
	}
	if K&1 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
U:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = 1
	aG = bL - aF
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aG
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bN != 0 {
		goto V
	}
	u = 0
W:
	if base.B2i32(uint32(u) < 5)|base.B2i32(uint32(int32(uint32(u)>>2)) < uint32(aG)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn1135(m, e, int32(uint32(u)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
O:
	bI = *(*int32)(unsafe.Add(a, uint32(aq+au)))
	if bI == F {
		K = G
		L = ar
		goto h
	}
	goto P
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(au+J<<2)))
	if bJ == F {
		K = I
		L = aA
		goto h
	}
	goto S
T:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bK + aE
	goto U
V:
	u = aF << (uint(32-bM) % 32)
	goto W
x:
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = 0
	j = g
	goto c
y:
	v = aJ
	goto z
A:
	aQ = int32(1) << (uint(aP) % 32)
	goto B
i:
	if uint32(S) < 2 {
		goto b
	}
	if S&1 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = 1
	a3 = bW - a2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bY != 0 {
		goto Z
	}
	w = 0
aa:
	if base.B2i32(uint32(w) < 5)|base.B2i32(uint32(int32(uint32(w)>>2)) < uint32(a3)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bZ = Fn1135(m, f, int32(uint32(w)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
C:
	bT = *(*int32)(unsafe.Add(a, uint32(aN+aR)))
	if bT == N {
		S = O
		T = aO
		goto i
	}
	goto D
F:
	bU = *(*int32)(unsafe.Add(a, uint32(aR+R<<2)))
	if bU == N {
		S = Q
		T = aX
		goto i
	}
	goto G
X:
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bV + a1
	goto Y
Z:
	w = a2 << (uint(32-bX) % 32)
	goto aa
ab:
	cj = m.G1
	bl = 40
	*(*int32)(unsafe.Add(a, uint32(cj+bl))) = a7
	bm = 8530256
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck+bl)))
	m.StepsLeft = b - 1
	bn = Fn927(m, cl)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, _consts[44]))
	if cm < 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	cn = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bo = cn
ad:
	co = *(*int32)(unsafe.Add(a, _consts[45]))
	cp = *(*int32)(unsafe.Add(a, _consts[46]))
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cq == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cr = Fn1018(m, bm)
	a = m.M
	b = m.StepsLeft
	ae = 25925896
	m.StepsLeft = b - 1
	cs = Fn985(m, bm, cr, 1, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ae)
	a = m.M
	b = m.StepsLeft
ae:
	m.StepsLeft = b - 1
	ct = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	bp = 25925896
	m.StepsLeft = b - 1
	cu = Fn985(m, bn, ct, 1, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cp
	*(*int32)(unsafe.Add(a, _consts[45])) = co
	if base.B2i32(bo == 0) == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a7 = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn7336(m, h+-32)
	a = m.M
	b = m.StepsLeft
	V = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	a8 = y & 128
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	a9 = y & 15
	if a9 == V {
		X = V
		Y = V
		goto d
	}
	ba = m.G1
	z = ba + 52
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if b4 != bb&1073741823 {
		ab = 63
		goto e
	}
	if y&3 != 1 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if bc == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = bc - 1
	ac = 0
ah:
	if ac == 0 {
		goto s
	}
	b7 = m.G1
	bg = 40
	*(*int32)(unsafe.Add(a, uint32(b7+bg))) = ac
	bh = 8530192
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+bg)))
	m.StepsLeft = b - 1
	bi = Fn927(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, _consts[44]))
	if ca < 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	cb = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bj = cb
aj:
	cc = *(*int32)(unsafe.Add(a, _consts[45]))
	cd = *(*int32)(unsafe.Add(a, _consts[46]))
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ce == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	cf = Fn1018(m, bh)
	a = m.M
	b = m.StepsLeft
	ad = 25925896
	m.StepsLeft = b - 1
	cg = Fn985(m, bh, cf, 1, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ad)
	a = m.M
	b = m.StepsLeft
ak:
	m.StepsLeft = b - 1
	ch = Fn1018(m, bi)
	a = m.M
	b = m.StepsLeft
	bk = 25925896
	m.StepsLeft = b - 1
	ci = Fn985(m, bi, ch, 1, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cd
	*(*int32)(unsafe.Add(a, _consts[45])) = cc
	if base.B2i32(bj == 0) == 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = ab
	goto ah
d:
	bf = d + 5332
an:
	bq++
	if bq&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	b5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bf))), base.Ui32(Z), base.Ui32(X)))
	if Z != b5 {
		goto an
	}
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(a8 == aa) == aa {
		goto ao
	}
ap:
	A = 0
	if base.B2i32(b3 == A)&base.B2i32(A <= Z) != 0 {
		ab = A
		goto e
	}
	b6 = base.AtomicNotify(m, bf, int32(0), int32(1))
	ab = A
	goto e
j:
	if a8 != 0 {
		goto aq
	}
ar:
	bd = bb << 1 & (y << 29) >> 31 & 2147483647
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(be))) = W
	if W == ba+124 {
		X = bd
		Y = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W-4))) = be
	X = bd
	Y = z
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = d + 5344
	goto ar
ao:
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = 0
	goto ap
ai:
	bj = 0
	goto aj
al:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto am
ac:
	bo = 0
	goto ad
af:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ag
}
func Fn7381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var bq uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, br, i, bs, af, B, C, ag, ah, bt, l, ai, bu, aj, bv int32
	var ak, D, r, bw, bx, by, bz, bA, bB, bC, bD, E, bE, s, al, n int32
	var bF, bG, e, bH, o, am, F, an, t, ao, ap, aq, ar, G, as, at int32
	var au, bI, av, aw, ax, ay, az, H, I, J, aA, bJ, aB, aC, aD, K int32
	var L, aE, bK, bL, aF, aG, bM, bN, u, bO, bP, aH, g, aI, p, bQ int32
	var bR, f, bS, q, aJ, N, aK, v, aL, aM, aN, aO, O, aP, aQ, aR int32
	var bT, aS, aT, aU, aV, aW, P, Q, R, aX, bU, aY, aZ, a0, S, T int32
	var a1, bV, bW, a2, a3, bX, bY, w, bZ, j, b0, a4, U, a5, b1, k int32
	var x, a6, b2, d, a7, V, y, a8, b3, a9, ba, z, b4, bb, bc, bd int32
	var be, W, X, Y, bf, Z, b5, aa, A, b6, ab, ac, b7, bg, bh, b8 int32
	var b9, bi, ca, cb, bj, cc, cd, ce, cf, ad, cg, ch, bk, ci, cj, bl int32
	var bm, ck, cl, bn, cm, cn, bo, co, cp, cq, cr, ae, cs, ct, bp, cu int32
	var cv, cw int64
	_, _, _, _, _, _, _ = bO, bZ, b6, cg, ci, cs, cu
	h = m.G0
	c = h + -64
	m.G0 = c
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i != 0 {
		goto k
	}
	af = 0
l:
	B = af << 2
	C = i + B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ag = C + B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	ah = l0 + 16
	if i == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(bt) {
		goto f
	}
	l = i + 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = l + B
	if uint32(ai) < uint32(ag) {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	cv = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cw
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aj)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bv)
	m.StepsLeft = b - 1
	Fn7382(m, h+-56)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ak != D {
		goto p
	}
q:
	if l2 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7382(m, h+-32)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = c - -64
	m.StepsLeft = b
	return br
k:
	af = int32(1) << (uint(32-bs) % 32)
	goto l
n:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bu) < 2 {
		l = l + 4
		goto m
	}
	goto o
p:
	r = ak
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bx)
	if bw == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, 8487296)
	a = m.M
	b = m.StepsLeft
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bC)
	if bB != 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bE&1 != 0 {
		goto w
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == aH {
		j = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(aI&-1048576)))
	if p == 0 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if bQ != 1 {
		j = g
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if g == bR {
		goto x
	}
	f = p + 128
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bS == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = -2
	N = *(*int32)(unsafe.Add(a, uint32(h+-56)))
	aK = N * -480352335
	if uint32(aK) <= 1 {
		goto y
	}
	v = aK & aJ
z:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aM = int32(uint32(v) >> (uint(aL) % 32))
	aN = aM << 2
	aO = q + aN
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if O == 0 {
		goto b
	}
	aP = 32 - aL
	if q != 0 {
		goto A
	}
	aQ = 0
B:
	aR = q + aQ<<2
	if v == O&-2 {
		goto C
	}
D:
	aS = -1
	aT = int32(int64(aS<<(uint(aP)%32)) ^ int64(aS))
	aU = aT & (aM + 1)
	aV = q + aU<<2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 0 {
		goto b
	}
	P = 2
	Q = aW
	R = aU
	aX = aV
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == Q&-2 {
		goto F
	}
G:
	aY = (P + R) & aT
	aZ = q + aY<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 0 {
		P = P + 1
		Q = a0
		R = aY
		aX = aZ
		goto E
	}
b:
	j = g
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b0 - a4
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(a4)
	U = j
g:
	a5 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	k = U + a5
	x = b1 + a5
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= uint32(k) {
		goto I
	}
	a6 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(b2) < 2 {
		k = k + a6
		x = x + a6
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if k != D {
		r = k
		goto t
	}
	goto q
u:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(by)
	U = r
	goto g
v:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = bD
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if bF != 1 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+156))
	if s == bG {
		goto J
	}
	e = n + 128
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bH == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = -2
	F = *(*int32)(unsafe.Add(a, uint32(h+-56)))
	an = F * -480352335
	if uint32(an) <= 1 {
		goto K
	}
	t = an & am
L:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ap = int32(uint32(t) >> (uint(ao) % 32))
	aq = ap << 2
	ar = o + aq
	G = *(*int32)(unsafe.Add(a, uint32(ar)))
	if G == 0 {
		goto a
	}
	as = 32 - ao
	if o != 0 {
		goto M
	}
	at = 0
N:
	au = o + at<<2
	if t == G&-2 {
		goto O
	}
P:
	av = -1
	aw = int32(int64(av<<(uint(as)%32)) ^ int64(av))
	ax = aw & (ap + 1)
	ay = o + ax<<2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 0 {
		goto a
	}
	H = 2
	I = az
	J = ax
	aA = ay
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == I&-2 {
		goto R
	}
S:
	aB = (H + J) & aw
	aC = o + aB<<2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		H = H + 1
		I = aD
		J = aB
		aA = aC
		goto Q
	}
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bP + 1
	j = s
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = 0
	goto a
K:
	t = am
	goto L
M:
	at = int32(1) << (uint(as) % 32)
	goto N
h:
	if uint32(K) < 2 {
		goto a
	}
	if K&1 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
U:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = 1
	aG = bL - aF
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aG
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bN != 0 {
		goto V
	}
	u = 0
W:
	if base.B2i32(uint32(u) < 5)|base.B2i32(uint32(int32(uint32(u)>>2)) < uint32(aG)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bO = Fn1135(m, e, int32(uint32(u)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
O:
	bI = *(*int32)(unsafe.Add(a, uint32(aq+au)))
	if bI == F {
		K = G
		L = ar
		goto h
	}
	goto P
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(au+J<<2)))
	if bJ == F {
		K = I
		L = aA
		goto h
	}
	goto S
T:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bK + aE
	goto U
V:
	u = aF << (uint(32-bM) % 32)
	goto W
x:
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = 0
	j = g
	goto c
y:
	v = aJ
	goto z
A:
	aQ = int32(1) << (uint(aP) % 32)
	goto B
i:
	if uint32(S) < 2 {
		goto b
	}
	if S&1 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = 1
	a3 = bW - a2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bY != 0 {
		goto Z
	}
	w = 0
aa:
	if base.B2i32(uint32(w) < 5)|base.B2i32(uint32(int32(uint32(w)>>2)) < uint32(a3)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bZ = Fn1135(m, f, int32(uint32(w)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
C:
	bT = *(*int32)(unsafe.Add(a, uint32(aN+aR)))
	if bT == N {
		S = O
		T = aO
		goto i
	}
	goto D
F:
	bU = *(*int32)(unsafe.Add(a, uint32(aR+R<<2)))
	if bU == N {
		S = Q
		T = aX
		goto i
	}
	goto G
X:
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	bV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bV + a1
	goto Y
Z:
	w = a2 << (uint(32-bX) % 32)
	goto aa
ab:
	cj = m.G1
	bl = 40
	*(*int32)(unsafe.Add(a, uint32(cj+bl))) = a7
	bm = 8530256
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck+bl)))
	m.StepsLeft = b - 1
	bn = Fn927(m, cl)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, _consts[44]))
	if cm < 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	cn = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bo = cn
ad:
	co = *(*int32)(unsafe.Add(a, _consts[45]))
	cp = *(*int32)(unsafe.Add(a, _consts[46]))
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cq == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cr = Fn1018(m, bm)
	a = m.M
	b = m.StepsLeft
	ae = 25925896
	m.StepsLeft = b - 1
	cs = Fn985(m, bm, cr, 1, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ae)
	a = m.M
	b = m.StepsLeft
ae:
	m.StepsLeft = b - 1
	ct = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	bp = 25925896
	m.StepsLeft = b - 1
	cu = Fn985(m, bn, ct, 1, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cp
	*(*int32)(unsafe.Add(a, _consts[45])) = co
	if base.B2i32(bo == 0) == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a7 = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn7382(m, h+-32)
	a = m.M
	b = m.StepsLeft
	V = 0
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	a8 = y & 128
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	a9 = y & 15
	if a9 == V {
		X = V
		Y = V
		goto d
	}
	ba = m.G1
	z = ba + 52
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if b4 != bb&1073741823 {
		ab = 63
		goto e
	}
	if y&3 != 1 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if bc == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = bc - 1
	ac = 0
ah:
	if ac == 0 {
		goto s
	}
	b7 = m.G1
	bg = 40
	*(*int32)(unsafe.Add(a, uint32(b7+bg))) = ac
	bh = 8530192
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+bg)))
	m.StepsLeft = b - 1
	bi = Fn927(m, b9)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, _consts[44]))
	if ca < 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	cb = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bj = cb
aj:
	cc = *(*int32)(unsafe.Add(a, _consts[45]))
	cd = *(*int32)(unsafe.Add(a, _consts[46]))
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ce == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	cf = Fn1018(m, bh)
	a = m.M
	b = m.StepsLeft
	ad = 25925896
	m.StepsLeft = b - 1
	cg = Fn985(m, bh, cf, 1, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ad)
	a = m.M
	b = m.StepsLeft
ak:
	m.StepsLeft = b - 1
	ch = Fn1018(m, bi)
	a = m.M
	b = m.StepsLeft
	bk = 25925896
	m.StepsLeft = b - 1
	ci = Fn985(m, bi, ch, 1, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cd
	*(*int32)(unsafe.Add(a, _consts[45])) = cc
	if base.B2i32(bj == 0) == 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = ab
	goto ah
d:
	bf = d + 5332
an:
	bq++
	if bq&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	b5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bf))), base.Ui32(Z), base.Ui32(X)))
	if Z != b5 {
		goto an
	}
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(a8 == aa) == aa {
		goto ao
	}
ap:
	A = 0
	if base.B2i32(b3 == A)&base.B2i32(A <= Z) != 0 {
		ab = A
		goto e
	}
	b6 = base.AtomicNotify(m, bf, int32(0), int32(1))
	ab = A
	goto e
j:
	if a8 != 0 {
		goto aq
	}
ar:
	bd = bb << 1 & (y << 29) >> 31 & 2147483647
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(be))) = W
	if W == ba+124 {
		X = bd
		Y = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W-4))) = be
	X = bd
	Y = z
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = d + 5344
	goto ar
ao:
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = 0
	goto ap
ai:
	bj = 0
	goto aj
al:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto am
ac:
	bo = 0
	goto ad
af:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ag
}
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, c, j, h, l, d, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, o, p, q, n, aN, D, ab, aO, aP, aQ int32
	var e, r, ac, aR, aS, aT, ad, aU, aV, aW, ae, aX, s, af, E, aY int32
	var F, aZ, G, k, a0, f, ag, t, a1, ah, a2, a3, a4, a5, a6, a7 int32
	var ai, aj, a8, a9, u, ak, ba, bb, bc, al, bd, v, am, be, g, an int32
	var w, bf, ao, bg, bh, bi, bj, bk, bl, ap, aq, bm, bn, x, ar, bo int32
	var bp, bq, as, br, y, at, au, av, aw, z, ax, bs, bt, bu, ay, bv int32
	var A, az, bw, bx, by, aA, bz, aB, aC, bA, bB, bC, aD, aE, H, bD int32
	var i, bE, B, bF, aF, bG, C, bH int32
	var aG, bI, I, aH, aI, bJ, J, aJ, aK, aL int64
	aM = m.G0
	c = aM - 32
	m.G0 = c
	j = 8400648
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == d {
		e = j
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	L = d + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	N = K & 255
	if 0 <= K {
		goto j
	}
	if l == L {
		e = j
		goto a
	}
	O = N & 127
	P = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	Q = d + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	R = P & 255
	if 0 <= P {
		goto k
	}
	if l == Q {
		e = j
		goto a
	}
	S = R<<7&16256 | O
	T = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	U = d + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	V = T & 255
	if 0 <= T {
		goto l
	}
	if l == U {
		e = j
		goto a
	}
	W = V<<14&2080768 | S
	X = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	Y = d + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	Z = X & 255
	if 0 <= X {
		goto m
	}
	if l == Y {
		e = j
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 5
	if 15 < uint32(aa) {
		e = j
		goto a
	}
	n = Z<<21&266338304 | aa<<28 | W
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(ab) <= uint32(n) {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+n<<2)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+15)))
	if aQ == 3 {
		s = n
		af = D
		E = ab
		goto p
	}
	e = 8507291
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ac != 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = aR + aS - aT
r:
	m.StepsLeft = b - 1
	aU = Fn7050(m, r, ad, e)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		i = 0
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	s = aV
	af = ae
	E = aX
p:
	if uint32(E) <= uint32(s) {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(af)+20))
	F = *(*int32)(unsafe.Add(a, uint32(aY+s<<2)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+15)))
	if aZ != 3 {
		goto t
	}
	aG = 254
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	G = 0
	k = c + 24
	a0 = m.G0
	f = a0 - 32
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if ag != 0 {
		goto u
	}
h:
	am = 0
	m.StepsLeft = b - 1
	Fn10874(m, am, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aF = 0
	bG = m.G0
	C = bG - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	m.StepsLeft = b - 1
	bH = Fn10873(m, 8584077, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bH
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bE = m.G0
	B = bE - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(B))) = s
	m.StepsLeft = b - 1
	bF = Fn10873(m, 8584077, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bF
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	n = int32(int64(q<<(uint(o)%32)) | int64(p))
	goto n
j:
	o = 0
	p = 0
	q = N
	goto c
k:
	o = 7
	p = O
	q = R
	goto c
l:
	o = 14
	p = S
	q = V
	goto c
m:
	o = 21
	p = W
	q = Z
	goto c
o:
	e = 8517077
	goto a
q:
	ad = ac
	goto r
w:
	if v == 0 {
		i = G
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	aI = base.I64_extend_i32_u(F)<<9 | 201
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	be = m.G0
	g = be - 32
	m.G0 = g
	an = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if an != 0 {
		goto x
	}
i:
	at = 0
	m.StepsLeft = b - 1
	Fn10874(m, at, at)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = f + 32
	goto w
e:
	I = *(*int64)(unsafe.Add(a, uint32(k)))
	if I&510 == 256 {
		v = 1
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ak == 0 {
		goto y
	}
	al = ak
z:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = aH
	m.StepsLeft = b - 1
	bd = Fn7388(m, u, a9, al, f+8, f)
	a = m.M
	b = m.StepsLeft
	v = bd
	goto d
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	ah = a1 + ag<<4
	a2 = *(*int32)(unsafe.Add(a, uint32(ah-8)))
	if t == a2 {
		goto A
	}
	if t == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = *(*int64)(unsafe.Add(a, uint32(a7+t<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bI
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai - 1
	goto e
B:
	if t != 0 {
		goto C
	}
	aj = 8485692
D:
	m.StepsLeft = b - 1
	a8 = Fn7124(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto e
	}
	v = 0
	goto d
A:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah-4))))
	if a3 != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 256
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a5+1) <= uint32(a4) {
		goto e
	}
	m.StepsLeft = b - 1
	a6 = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		goto e
	}
	v = 0
	goto d
C:
	aj = 8484990
	goto D
y:
	ba = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	al = ba + bb - bc
	goto z
E:
	if y == 0 {
		i = G
		goto b
	}
	au = 0
	aK = *(*int64)(unsafe.Add(a, uint32(F)+16))
	av = int32(uint32(base.I32_wrap_i64(aK))>>1) & 255
	aw = av - 121
	if base.B2i32(l2 == au)|base.B2i32(4294967293 < uint32(aw)) == au {
		goto F
	}
	if l2|base.B2i32(uint32(aw) < 4294967294) == 0 {
		goto G
	}
	aB = l0 + 16
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC == bA {
		goto H
	}
	aD = aC
I:
	aE = 1
	H = aD + aE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	if H == 0 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(av-119) < 2 {
		goto J
	}
	aL = aK
K:
	*(*int64)(unsafe.Add(a, uint32(bD+H<<3-8))) = aL
	i = aE
	goto b
f:
	m.G0 = g + 32
	goto E
g:
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	if J&510 == 256 {
		y = 1
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ar == 0 {
		goto L
	}
	as = ar
M:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(g))) = aJ
	m.StepsLeft = b - 1
	br = Fn7388(m, x, bn, as, g+8, g)
	a = m.M
	b = m.StepsLeft
	y = br
	goto f
x:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	ao = bf + an<<4
	bg = *(*int32)(unsafe.Add(a, uint32(ao-8)))
	if w == bg {
		goto N
	}
	if w == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int64)(unsafe.Add(a, uint32(bl+w<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bJ
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap - 1
	goto g
O:
	if w != 0 {
		goto P
	}
	aq = 8485692
Q:
	m.StepsLeft = b - 1
	bm = Fn7124(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		goto g
	}
	y = 0
	goto f
N:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ao-4))))
	if bh != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 256
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bj+1) <= uint32(bi) {
		goto g
	}
	m.StepsLeft = b - 1
	bk = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto g
	}
	y = 0
	goto f
P:
	aq = 8484990
	goto Q
L:
	bo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	as = bo + bp - bq
	goto M
F:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ax != 0 {
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = bs + bt - bu
S:
	m.StepsLeft = b - 1
	bv = Fn7050(m, z, ay, 8507404)
	a = m.M
	b = m.StepsLeft
	i = bv
	goto b
R:
	ay = ax
	goto S
G:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if az != 0 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = bw + bx - by
U:
	m.StepsLeft = b - 1
	bz = Fn7050(m, A, aA, 8507458)
	a = m.M
	b = m.StepsLeft
	i = bz
	goto b
T:
	aA = az
	goto U
H:
	m.StepsLeft = b - 1
	bB = Fn11044(m, aB, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		i = G
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = bC
	goto I
J:
	aL = 254
	goto K
}
func Fn7448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, b, aj, p, ak, z, A, al, am, an, ao, ap, B, C, q, D int32
	var E, F, G, aq, ar, as, H, at, au, r, av, aw, i, ax, ay, az int32
	var aA, aB, s, I, aC, aD, j, aE, d, aF, k, aG, J, f, aH, K int32
	var aI, aJ, t, L, N, aK, aL, aM, g, aN, aO, O, P, Q, aP, aQ int32
	var aR, R, S, T, l, aS, aT, U, e, V, aU, aV, W, aW, aX, u int32
	var aY, X, aZ, a0, a1, a2, a3, a4, a5, a6, Y, a7, a8, Z, aa, a9 int32
	var ba, bb, bc, ab, ac, bd, be, ad, bf, bg, bh, bi, bj, bk, bl, n int32
	var bm, bn, bo, o, bp, bq, v, w, x int32
	var ae, af, br, bs, y, h, ag, ah, bt, bu, bv int64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	if uint32(l1) < 97 {
		goto i
	}
	bl = m.G0
	n = bl - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	m.StepsLeft = c - 1
	bm = Fn10873(m, 8584077, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bm
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	m.G0 = b + 48
	m.StepsLeft = c
	return v
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = o
	w = bq
	x = bp
	goto c
e:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	o = 0
	goto a
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = aj + 72
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	z = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	A = l1 << 3
	al = *(*int32)(unsafe.Add(a, uint32(z+A)))
	if al != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	am = Fn6632(m, l0, p, l1, 1)
	a = m.M
	c = m.StepsLeft
	if am == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	B = ap
l:
	C = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	if C == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 20
	F = b + 40
	G = E
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if aq != 0 {
		goto o
	}
	H = G
p:
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	r = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if r != 1 {
		goto q
	}
	m.StepsLeft = c - 1
	av = Fn5002(m, l0, F, F)
	a = m.M
	c = m.StepsLeft
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = aw
r:
	if i == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != ax {
		G = i
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	s = *(*int32)(unsafe.Add(a, uint32(aB+56)))
	I = *(*int32)(unsafe.Add(a, uint32(s)+1004))
	if I != 0 {
		Y = I
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[37])))
	j = 0
	aE = m.G0
	d = aE - 32
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aF
	k = *(*int32)(unsafe.Add(a, uint32(aD+888)))
	if k == j {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aG&8 != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	J = Fn6706(m, l0, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	if J != 0 {
		goto d
	}
	l = j
u:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	m.G0 = d + 32
	e = *(*int32)(unsafe.Add(a, uint32(s)+1004))
	if e == 0 {
		goto b
	}
	V = e & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if aU == 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e-8)))
	W = aV & -4
w:
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	if aX == 0 {
		goto b
	}
	u = e & -1048576
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u|int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aY)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if aZ == 1 {
		goto x
	}
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[8])))
	m.StepsLeft = c - 1
	Fn3508(m, a4, e, a6)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(s)+1004)) = l
	if l != 0 {
		Y = l
		goto f
	}
	o = 0
	goto a
j:
	B = z
	goto l
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	v = 0
	w = an
	x = l0 + 12
	goto c
m:
	v = 0
	w = D
	x = q
	goto c
s:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bv | -498216206336
	o = 1
	goto a
o:
	m.StepsLeft = c - 1
	ar = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if ar == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = as
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	i = r
	goto r
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y | 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu | -498216206336
	Z = b + 40
	aa = b + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	if ab == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	bd = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, Z, aa, l3)
	a = m.M
	c = m.StepsLeft
	ad = bd
z:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	o = ad
	goto a
A:
	U = 0
	m.StepsLeft = c - 1
	Fn10874(m, U, U)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+824)))
	if aH == 0 {
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(f)+816))
	bs = *(*int64)(unsafe.Add(a, uint32(f)+808))
	y = bs
	h = br
C:
	*(*int64)(unsafe.Add(a, uint32(f)+808)) = h
	ag = y<<23 ^ y
	ah = int64(uint64(h)>>26) ^ int64(uint64(ag)>>17) ^ h ^ ag
	*(*int64)(unsafe.Add(a, uint32(f)+816)) = ah
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aK = *(*int32)(unsafe.Add(a, uint32(N)+944))
	if aK == L {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)+940))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aM
	m.StepsLeft = c - 1
	g = Fn3396(m, l0, 38)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = t
	if t != 0 {
		goto F
	}
	O = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	P = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	if g != 0 {
		goto H
	}
	R = Q
	S = j
	T = P
I:
	*(*int32)(unsafe.Add(a, uint32(T))) = R
	l = S
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	goto d
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = d + 16
	m.StepsLeft = c - 1
	Fn943(m, K)
	a = m.M
	c = m.StepsLeft
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn943(m, K)
	a = m.M
	c = m.StepsLeft
	af = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if ae|af == 0 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+824)))
	if aI != 0 {
		goto B
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+824)) = uint8(aJ)
	y = ae
	h = af
	goto C
D:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aN))
	bt = ah + h
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(bt)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	goto E
F:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = aO
	goto G
H:
	m.StepsLeft = c - 1
	aP = Fn6029(m, l0, d+24)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aQ
	S = aP
	T = aR
	goto I
v:
	W = V + 32
	goto w
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	if a1 != a3 {
		goto b
	}
	goto y
g:
	m.StepsLeft = c - 1
	be = Fn6978(m, l0, l2, Z, aa, l3)
	a = m.M
	c = m.StepsLeft
	ad = be
	goto z
}
func Fn7462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, T, t, U, l, V, f, u, W, v, X, Y, Z, aa, ab int32
	var ac, d, o, ad, w, ae, x, y, af, ag, z, A, ah, ai, i, g int32
	var B, aj, ak, j, C, e, D, E, al, p, q, r, n, am, F, G int32
	var H, an, I, J, K, L, N, O, s, ao, P, ap, aq, ar, as, at int32
	var Q, au, k, av, aw, ax, ay int32
	var az, R int64
	var aA, aB, S float64
	h = m.G0
	b = h + -64
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 8
	az = *(*int64)(unsafe.Add(a, uint32(T-t)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(az)
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(V-t)))
	if R&-4294967296 != -498216206336 {
		e = 0
		goto a
	}
	f = base.I32_wrap_i64(R)
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if W&48 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if X != 25437567 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+672))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if Z == ab {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if ac != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	o = d & -1048576
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad != 0 {
		i = d
		goto b
	}
	w = o - -64
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(d)>>6)&16380-256)))))
	x = int32(uint32(d) >> 3)
	if int32(uint32(ae)>>(uint(x)%32))&1 != 0 {
		i = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+32))
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if af != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ag == 1 {
		i = d
		goto b
	}
	z = 1
	A = x&131071 + z
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(A)>>3)&32764-256)))))
	if int32(uint32(ai)>>(uint(A)%32))&z == ah {
		i = d
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	i = d
b:
	g = i
d:
	if g != 0 {
		goto l
	}
m:
	B = 0
	if g == B {
		e = B
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	if j == 25536320 {
		e = 1
		goto a
	}
	if j == 25540488 {
		e = 3
		goto a
	}
	if j == 25540560 {
		e = 2
		goto a
	}
	if j == 25540536 {
		e = 4
		goto a
	}
	if j == 25540512 {
		e = 5
		goto a
	}
	if j == 25542440 {
		e = 6
		goto a
	}
	if j == 25536296 {
		goto n
	}
	C = 0
o:
	e = C
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h + -56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	if E != 0 {
		goto p
	}
	p = 8637704
q:
	if uint32(E) <= 1 {
		goto r
	}
	q = D + 8
s:
	r = h + -48
	if e == 6 {
		goto t
	}
	m.StepsLeft = c - 1
	N = Fn7456(m, l0, p, q, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	if N != 0 {
		goto u
	}
	k = 0
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	m.G0 = b - -64
	m.StepsLeft = c
	return k
h:
	g = f
	goto d
i:
	g = f
	goto d
j:
	g = f
	goto d
k:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	g = d
	goto d
l:
	if f != g {
		f = g
		goto g
	}
	goto m
n:
	C = 7
	goto o
p:
	p = D
	goto q
r:
	q = 8637704
	goto s
v:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604163
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	Q = Fn7460(m, l0, r, e)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto w
	}
	m.StepsLeft = c - 1
	au = Fn7461(m, l0, Q, S, at-16)
	a = m.M
	c = m.StepsLeft
	k = au
	goto c
u:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	as = Fn7464(m, l0, r, ar, h+-32)
	a = m.M
	c = m.StepsLeft
	if as == 0 {
		goto x
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+32))
	S = aB
	goto e
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	if O == 0 {
		k = n
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(s+24)))
	aA = *(*float64)(unsafe.Add(a, uint32(s+16)))
	P = int32(*(*int8)(unsafe.Add(a, uint32(s+40))))
	if P == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	ap = Fn7463(m, l0, r, P)
	a = m.M
	c = m.StepsLeft
	if ap != 0 {
		goto f
	}
	k = n
	goto c
t:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	am = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	m.StepsLeft = c - 1
	F = Fn6851(m, l0, 25524944, 8637760, h+-32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	if F != 0 {
		goto z
	}
	K = G
	L = l
A:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	k = n
	goto c
z:
	if 3 <= uint32(l2) {
		goto v
	}
	H = 3
	m.StepsLeft = c - 1
	an = Fn7457(m, l0, h+-4, p, q, base.I32_extend8_s(l2), int32(base.Ui32(int32(65538))>>(uint(l2<<(uint(H)%32)&16777208)%32))&H, l3)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an != 0 {
		goto y
	}
	K = J
	L = I
	goto A
f:
	aq = base.I32_div_s(ao, int32(1000000))
	S = base.F64_convert_i64_s(base.I64_extend_i32_s(aq) + base.I64_trunc_sat_f64_s(aA)*1000)
	goto e
x:
	k = 0
	goto c
w:
	k = 0
	goto c
}
func Fn7608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bV, c, bW, bX, ao, ap, aq, bY, bZ, ar, b0, b1, b2, b3, b4 int32
	var q, d, l, A, as, r, at, au, b5, av, b6, b7, b8, Q, R, aw int32
	var ax, S, ay, az, b9, aA, aB, aC, B, ca, aD, aE, aF, aG, aH, aI int32
	var cb, cc, aJ, cd, aK, ce, cf, T, u, cg, v, ch, aL, w, ci, aM int32
	var aN, U, cj, aO, aP, x, ck, aQ, aR, cl, V, aS, aT, W, aU, cm int32
	var cn, n, co, cp, aV, cq, g, cr, cs, ct, cu, aW, aX, cv, aY, aZ int32
	var X, e, a0, a1, a2, Y, h, i, Z, a3, a4, cw, C, aa, a5, a6 int32
	var cx, a7, cy, cz, cA, a8, cB, cC, ab, a9, cD, cE, cF, ba, cG, cH int32
	var bb, bc, bd, ac, be, bf, bg, cI, ad, ae, bh, af, D, cJ, bi, bj int32
	var bk, ag, bl, E, cK, bm, o, j, cL, k, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, F, bn, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, ah, bo, G, H, bp, bq, br, c8, bs, c9, s, f, p, I int32
	var bt, t, bu, bv, da, bw, db, dc, dd, ai, aj, bx, by, ak, bz, bA int32
	var de, bB, bC, bD, J, df, bE, bF, bG, bH, bI, bJ, dg, dh, bK, di int32
	var bL, dj, dk, al, y, bM, z, dl, K, bN, am, bO, L, bP, bQ, dm int32
	var an, dn, do int32
	var dp, bR, bS, bT, N, bU, O int64
	_, _, _, _, _, _ = cl, cr, cs, ct, cJ, c6
	P = 0
	bV = m.G0
	c = bV - 336
	m.G0 = c
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int64)(unsafe.Add(a, uint32(bW-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+148)) = uint32(dp)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l0 + 12
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bX
	bR = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bR
	ao = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bR
	ap = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	aq = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aq
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bZ != 0 {
		goto n
	}
	ar = 8637704
o:
	m.StepsLeft = b - 1
	b0 = Fn7613(m, l0, ar, 8430141, c+12)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		K = P
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch b1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	u = c + 148
	cg = m.G0
	v = cg - 16
	m.G0 = v
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int64)(unsafe.Add(a, uint32(ch+32)))
	if bT&-4294967296 != -523986010112 {
		goto r
	}
s:
	w = 0
	m.StepsLeft = b - 1
	ci = Fn7612(m, l0, u)
	a = m.M
	b = m.StepsLeft
	if ci == w {
		e = w
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int64)(unsafe.Add(a, uint32(aM+24)))
	aN = 16
	U = *(*int32)(unsafe.Add(a, uint32(aM+aN)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cj&aN == 0 {
		goto t
	}
	aP = U
u:
	m.StepsLeft = b - 1
	x = Fn5993(m, l0, aP)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		e = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	m.StepsLeft = b - 1
	ck = Fn1015(m, x, 8522472)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto v
	}
	aQ = 8637602
w:
	aR = base.I32_wrap_i64(N)
	cl = base.B2i32(N&-4294967296 == -523986010112)
	if N&-4294967296 == -523986010112 {
		goto x
	}
	V = aR & 3
y:
	if V == 2 {
		goto z
	}
	aS = base.B2i32(V == 1)
A:
	aT = 2
	if N&-4294967296 == -523986010112 {
		goto B
	}
	W = int32(uint32(aR)>>(uint(aT)%32)) & 3
C:
	if W == 2 {
		goto D
	}
	aU = base.B2i32(W == 1)
E:
	m.StepsLeft = b - 1
	cm = Fn10790(m, aQ, aS, aU, v+12)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if 0 < cn {
		goto F
	}
	m.StepsLeft = b - 1
	n = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(co+32))) = base.I64_extend_i32_u(n)
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = cp & -1048576
	cq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cq != 0 {
		e = n
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	cr = 48
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	ct = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(int32(24))))
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(cu) < uint32(aW) {
		e = n
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+968))
	if cv != 0 {
		e = n
		goto a
	}
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aZ == -1 {
		goto G
	}
	X = aZ
H:
	if uint32(aY) < uint32(X) {
		e = n
		goto a
	}
	m.StepsLeft = b - 1
	Fn3485(m, aX+832, g, 5, aY, X)
	a = m.M
	b = m.StepsLeft
	e = n
a:
	m.G0 = v + 16
	if e == 0 {
		K = P
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ao
	a0 = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a0
	a1 = c + 304
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = a1
	bU = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = bU
	a2 = c + 260
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = a2
	*(*int64)(unsafe.Add(a, uint32(c)+252)) = bU
	Y = c - -64
	h = c + 292
	i = c + 248
	Z = 0
	a3 = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if a4 != 0 {
		goto I
	}
	ad = Z
	ae = Z
	bh = a3
J:
	af = 7
	O = base.I64_extend_i32_s(ad) * 100
	D = base.I32_wrap_i64(O)
	cJ = base.B2i32(base.I32_wrap_i64(int64(uint64(O)>>32)) != D>>31)
	if base.I32_wrap_i64(int64(uint64(O)>>32)) != D>>31 {
		goto K
	}
	bi = 0
L:
	if ad < 0 {
		goto M
	}
	bj = bi
N:
	if bh != 0 {
		goto O
	}
	bk = 7
P:
	if base.I32_wrap_i64(int64(uint64(O)>>32)) != D>>31 {
		goto Q
	}
	ag = D
R:
	if base.B2i32(ag < 0)^base.B2i32(ag+ae < ae) != 0 {
		goto S
	}
	bl = bk
T:
	E = bl
i:
	if E&1 != 0 {
		H = E
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = h
	bm = 0
	o = c + 152
	j = c + 232
	cL = m.G0
	k = cL - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bm
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	F = Fn10791(m, cN, cP, cR, cS, cT, cU, k+12)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bn == 15 {
		goto U
	}
	ah = bn
V:
	if ah == 7 {
		goto W
	}
	bo = 5
X:
	if 0 < ah {
		G = bo
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	G = 0
k:
	m.G0 = k + 16
	if G&1 == 0 {
		H = bm
		goto j
	}
	H = G
j:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if a2 != bp {
		goto Y
	}
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if a1 != bq {
		goto aa
	}
ab:
	if H&1 != 0 {
		goto ac
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+156))
	f = *(*int32)(unsafe.Add(a, uint32(c)+160))
	p = 0
	if s != 0 {
		goto ad
	}
	I = 2
ae:
	if uint32(f) <= 15 {
		goto af
	}
	m.StepsLeft = b - 1
	dg = Fn330(m, I, f)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		goto e
	}
	if uint32(f) < 1073741823 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dh + bK
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = di - bK
	bL = p
ag:
	al = bL
l:
	y = al
f:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bM == a0 {
		z = y
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	z = y
g:
	if z == 0 {
		K = P
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(dl-16))) = base.I64_extend_i32_u(z) | -489626271744
	K = 1
d:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aq != bN {
		goto ah
	}
ai:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bO != 0 {
		goto aj
	}
	an = am
ak:
	if an != ap {
		goto al
	}
am:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+140))
	do = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	m.G0 = c + 336
	m.StepsLeft = b
	return K
n:
	ar = bY
	goto o
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bS = *(*int64)(unsafe.Add(a, uint32(b4)))
	q = base.I32_wrap_i64(int64(uint64(bS) >> 32))
	d = base.I32_wrap_i64(bS)
	l = 0
	if q != 0 {
		goto an
	}
	A = 2
ao:
	if uint32(d) <= 15 {
		goto ap
	}
	m.StepsLeft = b - 1
	cb = Fn330(m, A, d)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto h
	}
	if uint32(d) < 1073741823 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cc + aJ
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cd - aJ
	aK = l
aq:
	T = aK
m:
	z = T
	goto g
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[41])))
	z = b3
	goto g
an:
	A = q
	goto ao
h:
	m.StepsLeft = b - 1
	cf = Fn5975(m, l0, q, d, l)
	a = m.M
	b = m.StepsLeft
	T = cf
	goto m
c:
	m.StepsLeft = b - 1
	ce = Fn5976(m, l0, q, d, l)
	a = m.M
	b = m.StepsLeft
	T = ce
	goto m
ap:
	if d == 0 {
		goto h
	}
	as = d & 3
	if 4 <= uint32(d) {
		goto ar
	}
	aw = l
	ax = l
as:
	S = A + ax<<1
	ay = aw
	az = as
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aA = b9 | ay
	aB = az - 1
	if aB != 0 {
		S = S + 2
		ay = aA
		az = aB
		goto at
	}
	aC = aA
au:
	if uint32(aC&65535) <= 255 {
		goto h
	}
	if 2 < uint32(d) {
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[42])))
	if d == 1 {
		goto av
	}
	if 127 < uint32(B) {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[43]))))
	if aE == 255 {
		goto c
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if 127 < uint32(aF) {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[43]))))
	if aG == 255 {
		goto c
	}
	aH = aD + aE<<8 + aG<<2
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		aK = aI
		goto aq
	}
	goto c
ar:
	r = A
	at = l
	au = l
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(r+6))))
	av = 4
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(r+av))))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	Q = b5 | (b6 | (b7 | (b8 | at)))
	R = au + av
	if d&12 != R {
		r = r + 8
		at = Q
		au = R
		goto ax
	}
	if as == 0 {
		aC = Q
		goto au
	}
	aw = Q
	ax = R
	goto as
av:
	if 255 < uint32(B) {
		goto c
	}
	aH = aD + B<<2 + 16384
	goto aw
r:
	aL = base.I32_wrap_i64(bT)
	if aL != 0 {
		e = aL
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	aO = Fn5955(m, U, l0)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		e = w
		goto a
	}
	aP = aO
	goto u
v:
	aQ = x
	goto w
x:
	V = 0
	goto y
z:
	aS = 2
	goto A
B:
	W = 0
	goto C
D:
	aU = aT
	goto E
F:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	e = w
	goto a
G:
	X = aW
	goto H
I:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = cw
	aa = Z
	a5 = a3
	a6 = a4 << 3
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(C+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a7 == cy {
		goto az
	}
	a8 = a7
aA:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(cB+a8<<2))) = cx
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cC + 1
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a9 == cD {
		goto aB
	}
	ba = a9
aC:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(cG+ba<<2))) = ab
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cH + 1
	bb = 0
	bc = ab + aa
	bd = base.B2i32(ab < bb) ^ base.B2i32(bc < aa)
	if bd != 0 {
		goto aD
	}
	ac = bc
aE:
	be = base.B2i32(bd == 0) & a5
	bf = 8
	bg = a6 - bf
	if bg != 0 {
		C = C + bf
		aa = ac
		a5 = be
		a6 = bg
		goto ay
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ad = cI
	ae = ac
	bh = be
	goto J
az:
	m.StepsLeft = b - 1
	cz = Fn3515(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
		a8 = cA
		goto aA
	}
	E = 5
	goto i
aB:
	m.StepsLeft = b - 1
	cE = Fn3515(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		cF = *(*int32)(unsafe.Add(a, uint32(i)+4))
		ba = cF
		goto aC
	}
	E = 5
	goto i
aD:
	ac = bb
	goto aE
K:
	bi = af
	goto L
M:
	bj = af
	goto N
O:
	bk = bj
	goto P
Q:
	ag = 0
	goto R
S:
	bl = af
	goto T
U:
	cV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(F) <= uint32(cV) {
		goto aF
	}
	cW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	cX = Fn2167(m, o, F-cW)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		G = 3
		goto k
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	c6 = Fn10791(m, cZ, c1, c3, c4, c5, F, k+12)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = c7
	goto V
W:
	bo = 3
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	switch H&254 - 2 {
	case 0:
		goto aG
	default:
	case 2:
		goto aH
	case 4:
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if l0 != 0 {
		goto aJ
	}
aK:
	y = 0
	goto f
aH:
	br = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, br, 1)
	a = m.M
	b = m.StepsLeft
	y = br
	goto f
aG:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto f
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c8 + bs
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c9 - bs
	goto aK
ad:
	I = s
	goto ae
e:
	m.StepsLeft = b - 1
	dk = Fn5975(m, l0, s, f, p)
	a = m.M
	b = m.StepsLeft
	al = dk
	goto l
b:
	m.StepsLeft = b - 1
	dj = Fn5976(m, l0, s, f, p)
	a = m.M
	b = m.StepsLeft
	al = dj
	goto l
af:
	if f == 0 {
		goto e
	}
	bt = f & 3
	if 4 <= uint32(f) {
		goto aL
	}
	bx = p
	by = p
aM:
	ak = I + by<<1
	bz = bx
	bA = bt
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bB = de | bz
	bC = bA - 1
	if bC != 0 {
		ak = ak + 2
		bz = bB
		bA = bC
		goto aN
	}
	bD = bB
aO:
	if uint32(bD&65535) <= 255 {
		goto e
	}
	if 2 < uint32(f) {
		goto b
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bE = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[42])))
	if f == 1 {
		goto aP
	}
	if 127 < uint32(J) {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[43]))))
	if bF == 255 {
		goto b
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if 127 < uint32(bG) {
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[43]))))
	if bH == 255 {
		goto b
	}
	bI = bE + bF<<8 + bH<<2
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ != 0 {
		bL = bJ
		goto ag
	}
	goto b
aL:
	t = I
	bu = p
	bv = p
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(t+6))))
	bw = 4
	db = int32(*(*uint16)(unsafe.Add(a, uint32(t+bw))))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ai = da | (db | (dc | (dd | bu)))
	aj = bv + bw
	if f&12 != aj {
		t = t + 8
		bu = ai
		bv = aj
		goto aR
	}
	if bt == 0 {
		bD = ai
		goto aO
	}
	bx = ai
	by = aj
	goto aM
aP:
	if 255 < uint32(J) {
		goto b
	}
	bI = bE + J<<2 + 16384
	goto aQ
ah:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	L = am
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	if bP != 0 {
		goto aT
	}
aU:
	bQ = L + 4
	if uint32(bQ) < uint32(am+bO<<2) {
		L = bQ
		goto aS
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = dm
	goto ak
aT:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto aU
al:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto am
}
func Fn7724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, h, g, x, y, c, e, z, d, A, B, C, D, E, F, G int32
	var H, i, o, I, J, K, L, N, j, k, O, P, Q, R, p, S int32
	var q, T, r, U, V, W, s, X, Y, Z, t, aa, u, v, ab, ag int32
	var ac, w, ah, ad, l int32
	var ae, af, f, ai int64
	n = 2
	if 1073741824 < uint32(l1) {
		l = n
		goto a
	}
	ae = base.I64_extend_i32_u(l1) * 14
	if base.I32_wrap_i64(int64(uint64(ae)>>32)) != 0 {
		l = n
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = Fn1061(m, base.I32_wrap_i64(ae))
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		l = n
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = l1 & 7
	y = g + l1<<2
	if uint32(l1) < 8 {
		goto c
	}
	c = y
	e = g
	z = l1 & 2147483640
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(d)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(e+4))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+18))) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(c+10))) = f
	A = 8
	*(*int32)(unsafe.Add(a, uint32(e+A))) = d
	B = 28
	*(*uint16)(unsafe.Add(a, uint32(c+B))) = uint16(d)
	C = 20
	*(*int64)(unsafe.Add(a, uint32(c+C))) = f
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+38))) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(c+30))) = f
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+48))) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(c+40))) = f
	*(*int32)(unsafe.Add(a, uint32(e+C))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+58))) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(c+50))) = f
	*(*int32)(unsafe.Add(a, uint32(e+24))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(c+60))) = f
	*(*int32)(unsafe.Add(a, uint32(e+B))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+78))) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(c+70))) = f
	D = e + 32
	E = c + 80
	F = z - A
	if F != 0 {
		c = E
		e = D
		z = F
		goto d
	}
	if x == 0 {
		goto b
	}
	G = E
	H = D
e:
	i = G
	o = H
	I = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	K = I - 1
	if K != 0 {
		i = i + 10
		o = o + 4
		I = K
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	L = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(L) | af&-256 + 256
	if h != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	l = 1
a:
	m.StepsLeft = b
	return l
c:
	G = y
	H = g
	goto e
g:
	L = 32
	goto h
i:
	N = int32(1) << (uint(32-base.I32_wrap_i64(af)&255) % 32)
	j = h
	k = h + N<<2
	O = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(P) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ad = O + 1
	if N != ad {
		j = j + 4
		k = k + 10
		O = ad
		goto k
	}
	goto j
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = 32 - Q
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = P & -2
	q = int32(uint32(S) >> (uint(Q) % 32))
	T = 2
	r = p + q<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(U) < uint32(T) {
		goto n
	}
	W = -1
	s = 1
	X = r
	Y = q
	Z = U
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | t
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = (s + Y) & int32(int64(W<<(uint(R)%32))^int64(W))
	v = aa + u<<2
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ab) {
		s = s + t
		X = v
		Y = u
		Z = ab
		goto o
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ac = v
	w = aa + int32(1)<<(uint(32-ag)%32)<<2 + u*10
p:
	*(*int32)(unsafe.Add(a, uint32(ac))) = S
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(ah)
	ai = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ai
	goto m
n:
	if p != 0 {
		goto q
	}
	V = 0
r:
	ac = r
	w = p + V<<2 + q*10
	goto p
q:
	V = int32(1) << (uint(R) % 32)
	goto r
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var bX, d, bY, bZ, V, W, b0, b1, b2, h, C, b3, b4, X, q, r int32
	var Y, Z, b5, b, f, aa, ab, ac, ad, b6, b7, b8, ae, D, b9, ca int32
	var cb, af, cc, cd, E, ce, ag, ah, ai, aj, cf, cg, F, ch, ak, al int32
	var am, an, ci, cj, G, ck, ao, ap, aq, H, cl, ar, as, at, au, cm int32
	var cn, s, co, av, aw, ax, cp, ay, az, aA, aB, cq, cr, I, cs, aC int32
	var aD, aE, t, ct, aF, aG, aH, cu, aI, aJ, aK, aL, cv, cw, n, cx int32
	var aM, aN, aO, cy, aP, aQ, aR, cz, aS, aT, aU, aV, cA, cB, i, aW int32
	var J, aX, cC, c, g, aY, aZ, a0, a1, cD, cE, cF, a2, K, cG, cH int32
	var cI, a3, cJ, cK, L, cL, a4, a5, a6, a7, cM, cN, N, cO, a8, a9 int32
	var ba, bb, cP, cQ, O, cR, bc, bd, be, P, cS, bf, bg, bh, bi, cT int32
	var cU, u, cV, bj, bk, bl, cW, bm, bn, bo, bp, cX, cY, Q, cZ, bq int32
	var br, bs, v, c0, bt, bu, bv, c1, bw, bx, by, bz, c2, c3, o, c4 int32
	var bA, bB, bC, c5, bD, bE, bF, c6, bG, bH, bI, bJ, c7, c8, j, bK int32
	var c9, da, bL, db, bM, w, bN, dc, dd, de, x, R, df, k, bO, S int32
	var dg, y, T, bP, bQ, bR, dh, di, bS, dj, dk, dl, dm, dn, do, dp int32
	var bT, dq, U, dr, bU, ds, bV, dt, du, dv, dw, bW, dx, dy, p, dz int32
	var z, A int64
	var B, l float64
	_ = dz
	bX = m.G0
	d = bX - 112
	m.G0 = d
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	if bY != 0 {
		goto f
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bZ == 0 {
		goto g
	}
	V = l3
h:
	z = *(*int64)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if W != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = z
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
	m.StepsLeft = e - 1
	b2 = Fn7817(m, l0, l1, l2, d+32, b1, l5, l7)
	a = m.M
	e = m.StepsLeft
	h = b2
j:
	C = 0
	if h == C {
		p = C
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if b3 == 0 {
		goto d
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	if b4 == 0 {
		goto d
	}
	B = *(*float64)(unsafe.Add(a, uint32(l6)+16))
	X = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(B)&9223372036854775807))|base.B2i32(base.F64_ge(B, float64(-2.147483648e+09)) == X)|base.B2i32(base.F64_le(B, float64(2.147483647e+09)) == X) != 0 {
		goto k
	}
	m.StepsLeft = e - 1
	q = Fn11149(m, h, 24)
	a = m.M
	e = m.StepsLeft
	r = base.I32_trunc_sat_f64_s(B)
	if q == r {
		goto d
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	Z = d + 80
	if r < Y {
		goto l
	}
	b = Z
	f = r
m:
	aa = d + 91
	ab = aa - b
	if ab <= 9 {
		goto n
	}
o:
	if uint32(f) <= 999999 {
		goto p
	}
	if uint32(f) <= 99999999 {
		goto q
	}
	I = base.I32_div_u_s(f, int32(100000000))
	if uint32(f) <= 999999999 {
		goto r
	}
	n = 1
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(n)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cx)
	aM = f - I*100000000
	aN = 1000000
	aO = base.I32_div_u_s(aM, aN)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(n)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cy)
	aP = aM - aO*aN
	aQ = 10000
	aR = base.I32_div_u_s(aP, aQ)
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(n)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cz)
	aS = aP - aR*aQ
	aT = 65535
	aU = 100
	aV = base.I32_div_u_s(aS&aT, aU)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<(uint(n)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(cA)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32((aS-aV*aU)&aT<<(uint(n)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cB)
	i = b + 10
a:
	aW = i
s:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	aX = d - -64
	if q < J {
		goto t
	}
	c = aX
	g = q
u:
	aY = d + 75
	aZ = aY - c
	if aZ <= 9 {
		goto v
	}
w:
	if uint32(g) <= 999999 {
		goto x
	}
	if uint32(g) <= 99999999 {
		goto y
	}
	Q = base.I32_div_u_s(g, int32(100000000))
	if uint32(g) <= 999999999 {
		goto z
	}
	o = 1
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(o)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c4)
	bA = g - Q*100000000
	bB = 1000000
	bC = base.I32_div_u_s(bA, bB)
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<(uint(o)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(c5)
	bD = bA - bC*bB
	bE = 10000
	bF = base.I32_div_u_s(bD, bE)
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<(uint(o)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(c6)
	bG = bD - bF*bE
	bH = 65535
	bI = 100
	bJ = base.I32_div_u_s(bG&bH, bI)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<(uint(o)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(c7)
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32((bG-bJ*bI)&bH<<(uint(o)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(c8)
	j = c + 10
b:
	bK = j
A:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d - -64
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 80
	m.StepsLeft = e - 1
	Fn11038(m, l0, 750, d+16, 1)
	a = m.M
	e = m.StepsLeft
B:
	dw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bW = 1
	dx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dw))), base.Ui32(bW)))
	if dx == bW {
		goto C
	}
D:
	m.StepsLeft = e - 1
	Fn1062(m, h)
	a = m.M
	e = m.StepsLeft
	p = C
c:
	m.G0 = d + 112
	m.StepsLeft = e
	return p
k:
	m.StepsLeft = e - 1
	dz = Fn11149(m, h, 24)
	a = m.M
	e = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = l3 + 12
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = z
	m.StepsLeft = e - 1
	b0 = Fn7812(m, l0, l1, l2, d+40, W, l5, l7)
	a = m.M
	e = m.StepsLeft
	h = b0
	goto j
d:
	da = *(*int32)(unsafe.Add(a, uint32(l4)))
	if da == 0 {
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if bL <= 0 {
		goto F
	}
	db = m.G0
	bM = 16
	w = db - bM
	m.G0 = w
	bN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+8)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bN+9))))
	m.StepsLeft = e - 1
	Fn347(m, w+3, dc, dd, h)
	a = m.M
	e = m.StepsLeft
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w)+15)))
	m.G0 = w + bM
	if de == bL {
		goto G
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = A
	x = d + 80
	l = *(*float64)(unsafe.Add(a, uint32(l6)+24))
	R = 0
	df = m.G0
	k = df - 16
	m.G0 = k
	if base.B2i32(base.F64_ge(l, float64(-2.147483648e+09)) == R)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l)&9223372036854775807))|(base.B2i32(base.F64_le(l, float64(2.147483647e+09)) == R)|base.F64_ne(l, base.F64_trunc(l))) == R {
		goto H
	}
	dk = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if dk&1 != 0 {
		goto e
	}
	m.StepsLeft = e - 1
	dl = Fn894(m, 25959620)
	a = m.M
	e = m.StepsLeft
	if dl == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 6
	*(*int64)(unsafe.Add(a, _consts[58])) = 94489280506
	dm = 101
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(dm)
	*(*int32)(unsafe.Add(a, _consts[60])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[61])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[62])) = 9
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	m.StepsLeft = e - 1
	Fn895(m, 25959620)
	a = m.M
	e = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	m.StepsLeft = e - 1
	Fn10886(m, l, k+4)
	a = m.M
	e = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(dn+do))) = uint8(dp)
I:
	m.G0 = k + 16
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bT)
	dq = 77
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(dq)
	U = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	dr = base.I32_div_u_s(U, int32(20))
	bU = 48
	ds = dr + bU
	*(*uint8)(unsafe.Add(a, uint32(d)+65)) = uint8(ds)
	bV = 1
	dt = (bT - U&bV) & 76
	*(*uint8)(unsafe.Add(a, uint32(d)+67)) = uint8(dt)
	du = base.I32_rem_u_s(int32(uint32(U)>>(uint(bV)%32)), int32(10))
	dv = du | bU
	*(*uint8)(unsafe.Add(a, uint32(d)+66)) = uint8(dv)
	*(*int32)(unsafe.Add(a, uint32(d))) = d - -64
	m.StepsLeft = e - 1
	Fn11038(m, l0, 751, d, 3)
	a = m.M
	e = m.StepsLeft
	goto B
l:
	b5 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(b5)
	b = Z | 1
	f = 0 - r
	goto m
n:
	ac = 1
	ad = int32(uint32((32-base.I32_clz(f|ac))*1233) >> 12)
	b6 = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[55])))
	if ab < ad-base.B2i32(uint32(f) < uint32(b6))+ac {
		aW = aa
		goto s
	}
	goto o
p:
	if uint32(f) <= 9999 {
		goto J
	}
	E = base.I32_div_u_s(f, int32(10000))
	if uint32(f) <= 99999 {
		goto K
	}
	F = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(F)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ch)
	ak = f - E*10000
	al = 65535
	am = 100
	an = base.I32_div_u_s(ak&al, am)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(F)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32((ak-an*am)&al<<(uint(F)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cj)
	i = b + 6
	goto a
J:
	if uint32(f) <= 99 {
		goto L
	}
	ae = f & 65535
	D = base.I32_div_u_s(ae, int32(100))
	if uint32(f) <= 999 {
		goto M
	}
	af = 1
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(af)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cc)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32((f-D*100)&65535<<(uint(af)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cd)
	i = b + 4
	goto a
L:
	if !(uint32(f) <= 9) {
		b8 = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(b8)
		i = b + 2
		goto a
	}
	b7 = f | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b7)
	i = b + 1
	goto a
M:
	b9 = D | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b9)
	ca = base.I32_rem_u_s(ae, int32(100))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cb)
	i = b + 3
	goto a
K:
	ce = E | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ce)
	ag = base.I32_rem_u_s(f, int32(10000))
	ah = 100
	ai = base.I32_div_u_s(ag, ah)
	aj = 1
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(aj)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cf)
	cg = int32(*(*uint16)(unsafe.Add(a, uint32((ag-ai*ah)&65535<<(uint(aj)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cg)
	i = b + 5
	goto a
q:
	G = base.I32_div_u_s(f, int32(1000000))
	if !(uint32(f) <= 9999999) {
		s = 1
		co = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(s)%32))+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(co)
		av = f - G*1000000
		aw = 10000
		ax = base.I32_div_u_s(av, aw)
		cp = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(s)%32))+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cp)
		ay = av - ax*aw
		az = 65535
		aA = 100
		aB = base.I32_div_u_s(ay&az, aA)
		cq = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<(uint(s)%32))+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cq)
		cr = int32(*(*uint16)(unsafe.Add(a, uint32((ay-aB*aA)&az<<(uint(s)%32))+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(cr)
		i = b + 8
		goto a
	}
	ck = G + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ck)
	ao = base.I32_rem_u_s(f, int32(1000000))
	ap = 10000
	aq = base.I32_div_u_s(ao, ap)
	H = 1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(H)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cl)
	ar = ao - aq*ap
	as = 65535
	at = 100
	au = base.I32_div_u_s(ar&as, at)
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(au<<(uint(H)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cm)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32((ar-au*at)&as<<(uint(H)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(cn)
	i = b + 7
	goto a
r:
	cs = I | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cs)
	aC = base.I32_rem_u_s(f, int32(100000000))
	aD = 1000000
	aE = base.I32_div_u_s(aC, aD)
	t = 1
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<(uint(t)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ct)
	aF = aC - aE*aD
	aG = 10000
	aH = base.I32_div_u_s(aF, aG)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(t)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cu)
	aI = aF - aH*aG
	aJ = 65535
	aK = 100
	aL = base.I32_div_u_s(aI&aJ, aK)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<(uint(t)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(cv)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32((aI-aL*aK)&aJ<<(uint(t)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(cw)
	i = b + 9
	goto a
t:
	cC = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(cC)
	c = aX | 1
	g = 0 - q
	goto u
v:
	a0 = 1
	a1 = int32(uint32((32-base.I32_clz(g|a0))*1233) >> 12)
	cD = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[55])))
	if aZ < a1-base.B2i32(uint32(g) < uint32(cD))+a0 {
		bK = aY
		goto A
	}
	goto w
x:
	if uint32(g) <= 9999 {
		goto N
	}
	L = base.I32_div_u_s(g, int32(10000))
	if uint32(g) <= 99999 {
		goto O
	}
	N = 1
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(L<<(uint(N)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cO)
	a8 = g - L*10000
	a9 = 65535
	ba = 100
	bb = base.I32_div_u_s(a8&a9, ba)
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(N)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cP)
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32((a8-bb*ba)&a9<<(uint(N)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cQ)
	j = c + 6
	goto b
N:
	if uint32(g) <= 99 {
		goto P
	}
	a2 = g & 65535
	K = base.I32_div_u_s(a2, int32(100))
	if uint32(g) <= 999 {
		goto Q
	}
	a3 = 1
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(K<<(uint(a3)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cJ)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32((g-K*100)&65535<<(uint(a3)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cK)
	j = c + 4
	goto b
P:
	if !(uint32(g) <= 9) {
		cF = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cF)
		j = c + 2
		goto b
	}
	cE = g | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cE)
	j = c + 1
	goto b
Q:
	cG = K | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cG)
	cH = base.I32_rem_u_s(a2, int32(100))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cH<<1)+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cI)
	j = c + 3
	goto b
O:
	cL = L | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cL)
	a4 = base.I32_rem_u_s(g, int32(10000))
	a5 = 100
	a6 = base.I32_div_u_s(a4, a5)
	a7 = 1
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<(uint(a7)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cM)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32((a4-a6*a5)&65535<<(uint(a7)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cN)
	j = c + 5
	goto b
y:
	O = base.I32_div_u_s(g, int32(1000000))
	if !(uint32(g) <= 9999999) {
		u = 1
		cV = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(u)%32))+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cV)
		bj = g - O*1000000
		bk = 10000
		bl = base.I32_div_u_s(bj, bk)
		cW = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<(uint(u)%32))+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cW)
		bm = bj - bl*bk
		bn = 65535
		bo = 100
		bp = base.I32_div_u_s(bm&bn, bo)
		cX = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(u)%32))+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cX)
		cY = int32(*(*uint16)(unsafe.Add(a, uint32((bm-bp*bo)&bn<<(uint(u)%32))+uint32(_consts[56]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cY)
		j = c + 8
		goto b
	}
	cR = O + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cR)
	bc = base.I32_rem_u_s(g, int32(1000000))
	bd = 10000
	be = base.I32_div_u_s(bc, bd)
	P = 1
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(be<<(uint(P)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cS)
	bf = bc - be*bd
	bg = 65535
	bh = 100
	bi = base.I32_div_u_s(bf&bg, bh)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<(uint(P)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cT)
	cU = int32(*(*uint16)(unsafe.Add(a, uint32((bf-bi*bh)&bg<<(uint(P)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cU)
	j = c + 7
	goto b
z:
	cZ = Q | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cZ)
	bq = base.I32_rem_u_s(g, int32(100000000))
	br = 1000000
	bs = base.I32_div_u_s(bq, br)
	v = 1
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<(uint(v)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(c0)
	bt = bq - bs*br
	bu = 10000
	bv = base.I32_div_u_s(bt, bu)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(v)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(c1)
	bw = bt - bv*bu
	bx = 65535
	by = 100
	bz = base.I32_div_u_s(bw&bx, by)
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<(uint(v)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(c2)
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32((bw-bz*by)&bx<<(uint(v)%32))+uint32(_consts[56]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(c3)
	j = c + 9
	goto b
E:
	p = h
	goto c
F:
	p = h
	goto c
G:
	p = h
	goto c
H:
	bO = d + 111
	S = base.I32_trunc_sat_f64_s(l)
	if 0 <= S {
		goto R
	}
	dg = 45
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(dg)
	y = 0 - S
	T = d + 81
S:
	bP = bO - T
	if bP <= 9 {
		goto T
	}
U:
	m.StepsLeft = e - 1
	di = Fn622(m, T, y)
	a = m.M
	e = m.StepsLeft
	bS = di
V:
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(dj)
	goto I
R:
	y = S
	T = x
	goto S
T:
	bQ = 1
	bR = int32(uint32((32-base.I32_clz(y|bQ))*1233) >> 12)
	dh = *(*int32)(unsafe.Add(a, uint32(bR<<2)+uint32(_consts[55])))
	if bP < bR-base.B2i32(uint32(y) < uint32(dh))+bQ {
		bS = bO
		goto V
	}
	goto U
C:
	dy = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = e - 1
	Fn349(m, dy)
	a = m.M
	e = m.StepsLeft
	goto D
}
func Fn8052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, t, d, u, v, w, x, k, y, n, b, z, A, o, i, B int32
	var C, D, E, F, G, p, f, H, I, J, K, L, N, O, P, q int32
	var Q, r, g, R, S, T, U, V, W, X, Y, s, e, Z, aa, ab int32
	var ac, ad, ae, af, ag, l, j, ah, ai int32
	var aj int64
	h = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	m.StepsLeft = c - 1
	x = Fn8046(m, l0, l1, w+136, d+28)
	a = m.M
	c = m.StepsLeft
	if x == h {
		j = h
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y&16 == 0 {
		goto d
	}
	b = k
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch z - 4 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 4:
		goto i
	}
a:
	m.StepsLeft = c - 1
	l = Fn5450(m, l0, b, 34)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		j = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 8511868
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, d, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	j = h
b:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	m.G0 = d + 32
	m.StepsLeft = c
	return j
c:
	j = 1
	goto b
d:
	m.StepsLeft = c - 1
	n = Fn5955(m, k, l0)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		j = h
		goto b
	}
	b = n
	goto e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&64 != 0 {
		goto j
	}
	e = Y
k:
	if s&1024 == 0 {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	if aj != 7809632533412934243 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto c
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&64 != 0 {
		goto n
	}
	g = Q
o:
	if r&1024 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if W^1702258030|(X^114) != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&64 != 0 {
		goto r
	}
	f = G
s:
	if p&1024 == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if O^1635216481|(P^29561) != 0 {
		goto a
	}
u:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	j = q
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&64 != 0 {
		goto v
	}
	i = A
w:
	if o&1024 == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F != 1869903201 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
v:
	i = b + 8
	goto w
x:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if B != 97 {
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if C != 117 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if D != 116 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if E == 111 {
		goto y
	}
	goto a
r:
	f = b + 8
	goto s
t:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if H != 97 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if I != 108 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if J != 119 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if K != 97 {
		goto a
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if L != 121 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if N == 115 {
		goto u
	}
	goto a
n:
	g = b + 8
	goto o
p:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if R != 110 {
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if S != 101 {
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if T != 118 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if U != 101 {
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if V == 114 {
		goto q
	}
	goto a
j:
	e = b + 8
	goto k
l:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if Z != 99 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if aa != 114 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ab != 105 {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if ac != 116 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if ad != 105 {
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if ae != 99 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if af != 97 {
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if ag == 108 {
		goto m
	}
	goto a
	goto a
}
func Fn8256(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cs, e, ct, u, y, W, g, cu, aR, cv, aS, aT, cw, o, X int32
	var av, aw, aU, aV, aW, aX, aY, aZ, ax, cx, ay, cy, z, az, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, p, ba, cz, cA, cB, H, bb, Y int32
	var cC, bc, cD, bd, aA, be, bf, f, bg, cE, h, Z, A, B, aB, cF int32
	var aC, cG, I, cH, aD, bh, cI, cJ, cK, bi, bj, bk, bl, aE, bm, bn int32
	var cL, cM, bo, bp, cN, cO, cP, cQ, bq, cR, cS, br, J, K, bs, bt int32
	var bu, bv, bw, bx, cT, cU, by, aF, c, bz, q, C, L, aG, aa, cV int32
	var N, bA, aH, cW, r, O, bB, ab, bC, bD, bE, P, aI, ac, bF, bG int32
	var aJ, bH, D, bI, E, cX, aK, ad, ae, bJ, af, aL, bK, bL, bM, bN int32
	var v, F, bO, cY, bP, bQ, Q, cZ, c0, c1, c2, bR, ag, aM, ah, bS int32
	var bT, i, bU, c3, c4, R, ai, aN, c5, bV, bW, bX, bY, s, t, aj int32
	var bZ, ak, b0, al, b1, am, b2, an, b3, ao, b4, ap, b5, n, c6, aO int32
	var c7, aq, b6, b7, b8, l, c8, d, b9, c9, w, ar, G, da, ca, db int32
	var cb, aP, cc, cd, ce, dc, cf, dd, S, T, as, de, df, cg, at, ch int32
	var dg, ci, cj, ck int32
	var cl, cm, dh, cn, co, cp, j, cq, k, di, U, au, x, cr, dj, dk int64
	var dl, aQ int64
	V = 0
	cl = 0
	cs = m.G0
	e = cs - 112
	m.G0 = e
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ct == V {
		goto E
	}
	u = e + 8
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = y + 2
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) < uint32(W) {
		goto i
	}
	if uint32(g) <= uint32(y) {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = cu + y<<1
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if cv != 45 {
		goto i
	}
	aS = g - y
	if uint32(aS) <= uint32(g) {
		goto F
	}
	aT = 0
G:
	if aT == 1 {
		goto j
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+2)))
	if cw != 45 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	o = y + 4
	X = W
H:
	av = 767
	if uint32(g) < uint32(o) {
		p = av
		goto b
	}
	if uint32(g) <= uint32(X) {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = aw + X<<1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if 9 < uint32((aV-48)&65535) {
		p = av
		goto b
	}
	aW = g - X
	if uint32(aW) <= uint32(g) {
		goto I
	}
	aX = 0
J:
	if aX == 1 {
		goto e
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aU+2))))
	if 9 < uint32((aY-48)&65535) {
		p = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	aZ = 15
	ax = aV&aZ*10 + aY&aZ
	cx = base.B2i32(uint32(ax-1) < 12)
	if cx == 0 {
		p = 773
		goto b
	}
	ay = o + 1
	if uint32(g) < uint32(ay) {
		z = o
		goto q
	}
	if uint32(g) <= uint32(o) {
		goto e
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(aw+o<<1))))
	if cy != 45 {
		z = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay
	z = ay
q:
	az = 768
	a0 = z + 2
	if uint32(g) < uint32(a0) {
		p = az
		goto b
	}
	if uint32(g) <= uint32(z) {
		goto e
	}
	a1 = aw + z<<1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if 9 < uint32((a2-48)&65535) {
		p = az
		goto b
	}
	a3 = g - z
	if uint32(a3) <= uint32(g) {
		goto K
	}
	a4 = 0
L:
	if a4 == 1 {
		goto e
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a1+2))))
	if 9 < uint32((a5-48)&65535) {
		p = az
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a0
	a6 = 15
	a7 = a2&a6*10 + a5&a6
	if 31 <= uint32(a7-1) {
		p = 774
		goto b
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a7
	if uint32(ax-1) < 12 {
		goto M
	}
	a9 = a8
N:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(u))) = 2147483647
O:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ba != 0 {
		aO = ba
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = H + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(Y) < uint32(bb) {
		goto l
	}
	if uint32(Y) <= uint32(H) {
		goto P
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = cC + H<<1
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if cD != 91 {
		goto l
	}
	bd = Y
	aA = bc + 2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = bd - 1
	if be != H {
		goto R
	}
S:
	f = e + 8
	bg = 0
	cE = m.G0
	h = cE - 16
	m.G0 = h
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = Z + 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(A) <= uint32(B) {
		goto T
	}
U:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cm
	*(*int64)(unsafe.Add(a, uint32(f))) = cm
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 3345779523584
m:
	m.G0 = h + 16
	bp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bp != 0 {
		aO = bp
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = cR
	K = bq
	bs = cO
	bt = bq + 1
	bu = cN
	bv = cP
	bw = cQ
	bx = cS
V:
	if uint32(J) < uint32(bt) {
		R = J
		ai = K
		U = cl
		goto r
	}
	if uint32(J) <= uint32(K) {
		goto W
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cT+K<<1))))
	if cU != 91 {
		R = J
		ai = K
		U = cl
		goto r
	}
	by = e + 8
	aF = 0
	j = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bz+1) <= uint32(c) {
		goto X
	}
	cq = j
Y:
	i = 0
	k = cq
a:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(by))) = k
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bU != 0 {
		aO = bU
		goto k
	}
	di = *(*int64)(unsafe.Add(a, uint32(e)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = c3
	ai = c4
	U = di
r:
	if R != ai {
		goto Z
	}
	au = int64(uint64(U) >> 32)
	if au == 0 {
		goto s
	}
	aN = base.I32_wrap_i64(U)
	if uint32(R) < uint32(aN) {
		goto t
	}
	c5 = base.B2i32(au == 4294967295)
	bV = base.I32_wrap_i64(au)
	bW = R - aN
	if base.B2i32(c5 == 0)&base.B2i32(uint32(bW) < uint32(bV)) != 0 {
		goto t
	}
	if au == 4294967295 {
		goto aa
	}
	bX = bV
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bY != 0 {
		goto ac
	}
	s = 2
ad:
	t = 0
	if bX != 7 {
		n = t
		goto c
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32((aj-65)&65535) < 26 {
		goto ae
	}
	bZ = aj
af:
	if base.B2i32(128 <= uint32(aj))|base.B2i32(bZ&255 != 105) != 0 {
		n = t
		goto c
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if uint32((ak-65)&65535) < 26 {
		goto ag
	}
	b0 = ak
ah:
	if base.B2i32(127 < uint32(ak))|base.B2i32(b0&255 != 115) != 0 {
		n = t
		goto c
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if uint32((al-65)&65535) < 26 {
		goto ai
	}
	b1 = al
aj:
	if base.B2i32(127 < uint32(al))|base.B2i32(b1&255 != 111) != 0 {
		n = t
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if uint32((am-65)&65535) < 26 {
		goto ak
	}
	b2 = am
al:
	if base.B2i32(127 < uint32(am))|base.B2i32(b2&255 != 56) != 0 {
		n = t
		goto c
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	if uint32((an-65)&65535) < 26 {
		goto am
	}
	b3 = an
an:
	if base.B2i32(127 < uint32(an))|base.B2i32(b3&255 != 54) != 0 {
		n = t
		goto c
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	if uint32((ao-65)&65535) < 26 {
		goto ao
	}
	b4 = ao
ap:
	if base.B2i32(127 < uint32(ao))|base.B2i32(b4&255 != 48) != 0 {
		n = t
		goto c
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	if 127 < uint32(ap) {
		n = t
		goto c
	}
	if uint32((ap-65)&65535) < 26 {
		goto aq
	}
	b5 = ap
ar:
	n = base.B2i32(b5&255 == 49)
c:
	if n != 0 {
		goto s
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 801
g:
	m.G0 = e + 112
	m.StepsLeft = b
	return
t:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 806
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	goto O
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = W
	X = y
	goto H
F:
	aT = aS
	goto G
e:
	goto j
I:
	aX = aW
	goto J
K:
	a4 = a3
	goto L
M:
	a9 = ax
	goto N
u:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b8
	l = e + 8
	c8 = m.G0
	d = c8 - 208
	m.G0 = d
	m.StepsLeft = b - 1
	Fn8277(m, d+24, l1, b8)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if b9 != 0 {
		goto as
	}
	base.MemoryCopy(m, d+124, d+24, int32(84))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	cr = *(*int64)(unsafe.Add(a, uint32(d)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = w + 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(G) < uint32(ar) {
		S = G
		T = w
		as = ar
		goto n
	}
	if uint32(G) <= uint32(w) {
		goto at
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = da + w<<1
	db = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if db != 91 {
		S = G
		T = w
		as = ar
		goto n
	}
	cb = G
	aP = ca + 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = cb - 1
	if cc != w {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn8278(m, d+24, l1)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ce != 0 {
		goto ax
	}
	dj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = dk
	dc = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = dc
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = dd
	T = cf
	as = cf + 1
n:
	if uint32(S) < uint32(as) {
		aQ = cr
		goto v
	}
	if uint32(S) <= uint32(T) {
		goto ay
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de+T<<1))))
	if df != 91 {
		aQ = cr
		goto v
	}
	m.StepsLeft = b - 1
	Fn8279(m, d+24, l1)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cg != 0 {
		goto az
	}
	dl = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aQ = dl
v:
	base.MemoryCopy(m, l, d+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = c9
	*(*int64)(unsafe.Add(a, uint32(l)+84)) = aQ
o:
	m.G0 = d + 208
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ch != 0 {
		ci = ch
		goto w
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at != dg {
		ci = 783
		goto w
	}
	base.MemoryCopy(m, l0, l, int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto g
k:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = c7
	b6 = aO
	b7 = l1 + 8
	goto u
l:
	br = 0
	J = Y
	K = H
	bs = br
	bt = bb
	bu = V
	bv = V
	bw = V
	bx = br
	goto V
R:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bf == 61 {
		goto l
	}
	if bf != 93 {
		bd = be
		aA = aA + 2
		goto Q
	}
	goto S
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	aC = Z + 2
	if uint32(B) < uint32(aC) {
		I = A
		goto x
	}
	if uint32(B) <= uint32(A) {
		goto h
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aB+A<<1))))
	if cG != 33 {
		I = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	I = aC
x:
	if uint32(B) < uint32(I+1) {
		goto y
	}
	if uint32(B) <= uint32(I) {
		goto h
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aB+I<<1))))
	switch cH - 43 {
	case 0:
		aD = h
		goto z
	default:
	case 2:
		goto aB
	}
	aD = h + 2
z:
	if aD-h == 2 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn8251(m, h, l1)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bh != 0 {
		bo = bh
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bj = cI
	bk = cJ
	cn = 0
	bl = cK
aC:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = aE + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bm) <= uint32(bn) {
		goto aD
	}
aE:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(f))) = co
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 3350074490880
	goto m
T:
	if uint32(B) <= uint32(Z) {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aB+Z<<1))))
	if cF == 91 {
		goto aA
	}
	goto U
A:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(f))) = cp
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bo
	goto m
y:
	m.StepsLeft = b - 1
	Fn8252(m, h, l1)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bi != 0 {
		bo = bi
		goto A
	}
	dh = *(*int64)(unsafe.Add(a, uint32(h)))
	bj = bg
	bk = bg
	cn = dh
	bl = 0
	goto aC
aB:
	aD = h + 1
	goto z
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	goto m
aD:
	if uint32(bn) <= uint32(aE) {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL+aE<<1))))
	if cM == 93 {
		goto aF
	}
	goto aE
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
X:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = bz
	L = aF
	aG = aF
	aa = aF
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) < uint32(c) {
		goto aH
	}
	goto d
aI:
	cq = base.I64_extend_i32_u(bT) | base.I64_extend_i32_u(bS)<<32
	goto Y
B:
	goto aI
p:
	if uint32(v+2) <= uint32(c) {
		C = F
		L = ag
		aG = aM
		aa = ah
		goto aG
	}
	bS = ag
	bT = ah
	goto B
aJ:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(q+C<<1))))
	if cV != 91 {
		bS = L
		bT = aa
		goto B
	}
	if uint32(c) <= uint32(C) {
		goto aK
	}
	N = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	bA = 0
	aH = C + 2
	if uint32(c) < uint32(aH) {
		r = N
		O = bA
		goto C
	}
	if uint32(c) <= uint32(N) {
		goto d
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(q+N<<1))))
	if cW != 33 {
		r = N
		O = bA
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aH
	r = aH
	O = 1
C:
	bB = 790
	ab = r + 1
	if uint32(c) < uint32(ab) {
		i = bB
		k = j
		goto a
	}
	if uint32(c) <= uint32(r) {
		goto d
	}
	bC = r << 1
	bD = q + bC
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if base.B2i32(bE != 95)&base.B2i32(25 < uint32((bE-97)&65535)) != 0 {
		i = bB
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	if uint32(c) < uint32(r+2) {
		D = ab
		goto D
	}
	P = ab
	aI = bC + (q + 2)
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(P) {
		goto d
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	bF = 65535
	bG = 0
	if base.B2i32(base.B2i32(uint32((ac-97)&bF) < 26)|base.B2i32(uint32((ac-48)&bF) < 10)|base.B2i32(ac == 95) == bG)&base.B2i32(ac != 45) == bG {
		goto aM
	}
	D = P
D:
	bI = 794
	E = D + 1
	if uint32(c) < uint32(E) {
		i = bI
		k = j
		goto a
	}
	if uint32(c) <= uint32(D) {
		goto d
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(q+D<<1))))
	if cX != 61 {
		i = bI
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	aK = 791
	if uint32(c) <= uint32(E) {
		i = aK
		k = j
		goto a
	}
	ad = D - r
	ae = E
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = c - ae
	af = 0
	aL = q + ae<<1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	bL = 65535
	if base.B2i32(10 <= uint32((bK-48)&bL))&base.B2i32(25 < uint32((bK&-33-65)&bL)) != 0 {
		goto aP
	}
	bM = af + 1
	if bJ != bM {
		af = bM
		aL = aL + 2
		goto aO
	}
	bN = bJ
	v = c
aQ:
	if bN == 0 {
		i = aK
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	F = v + 1
	if uint32(c) < uint32(F) {
		goto aR
	}
	if uint32(c) <= uint32(v) {
		goto d
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(q+v<<1))))
	if bO != 45 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	if uint32(F) < uint32(c) {
		ae = F
		goto aN
	}
	i = aK
	k = j
	goto a
aK:
	i = 792
	k = j
	goto a
aM:
	aJ = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	bH = 2
	if uint32(P+bH) <= uint32(c) {
		P = aJ
		aI = aI + bH
		goto aL
	}
	D = aJ
	goto D
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	cY = base.B2i32(ad == -1)
	bP = c - r
	if base.B2i32(cY == 0)&base.B2i32(uint32(bP) < uint32(ad)) != 0 {
		goto aJ
	}
	if ad == -1 {
		goto aU
	}
	bQ = ad
aV:
	if bQ != 4 {
		goto f
	}
	if q != 0 {
		goto aW
	}
	Q = 2
aX:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if cZ != 117 {
		goto f
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if c0 != 45 {
		goto f
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if c1 != 99 {
		goto f
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	if c2 != 97 {
		goto f
	}
	if L == 0 {
		goto aY
	}
	bR = 0
	if (O|aG)&1 == bR {
		ag = L
		aM = bR
		ah = aa
		goto p
	}
aZ:
	i = 795
	k = j
	goto a
aP:
	bN = af
	v = ae + af
	goto aQ
aR:
	i = 793
	k = j
	goto a
aS:
	if bO == 93 {
		goto aT
	}
	i = 793
	k = j
	goto a
f:
	if O == 0 {
		ag = L
		aM = aG
		ah = aa
		goto p
	}
	goto aZ
aU:
	bQ = bP
	goto aV
aW:
	Q = bD
	goto aX
aY:
	ag = v - E
	aM = O
	ah = E
	goto p
Z:
	aq = ai
	b6 = 783
	b7 = l1 + 8
	goto u
s:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0))) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+49)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = U
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(c6)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bw
	goto g
aa:
	bX = bW
	goto ab
ac:
	s = bY + aN<<1
	goto ad
ae:
	bZ = aj + 32
	goto af
ag:
	b0 = ak + 32
	goto ah
ai:
	b1 = al + 32
	goto aj
ak:
	b2 = am + 32
	goto al
am:
	b3 = an + 32
	goto an
ao:
	b4 = ao + 32
	goto ap
aq:
	b5 = ap + 32
	goto ar
ay:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = b9
	goto o
az:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = cg
	goto o
ax:
	base.MemoryFill(m, l, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = ce
	goto o
av:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if cd == 61 {
		S = G
		T = w
		as = ar
		goto n
	}
	if cd != 93 {
		cb = cc
		aP = aP + 2
		goto au
	}
	goto aw
w:
	if uint32(aq) < uint32(at) {
		goto a0
	}
	cj = aq
a1:
	*(*int32)(unsafe.Add(a, uint32(b7))) = cj
	base.MemoryFill(m, l0, int32(0), int32(96))
	if uint32(at) < uint32(aq) {
		goto a2
	}
	ck = ci
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ck
	goto g
a0:
	cj = at
	goto a1
a2:
	ck = b6
	goto a3
}
func Fn8257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, ce, e, cf, aM, l, cg, E, aN, ch, F, at, v, ci, cj, w int32
	var au, aO, ck, aP, aQ, aR, aS, aT, aU, aV, V, aW, cl, cm, cn, G int32
	var aX, W, co, aY, cp, aZ, av, a0, a1, f, a2, cq, g, X, x, y int32
	var aw, cr, ax, cs, H, ct, ay, a3, cu, cv, cw, a4, a5, a6, a7, az int32
	var a8, a9, cx, cy, ba, bb, cz, cA, cB, cC, bc, cD, cE, bd, I, J int32
	var be, bf, bg, bh, bi, bj, cF, cG, bk, aA, c, bl, o, z, K, aB int32
	var Y, cH, L, bm, aC, cI, p, N, bn, Z, bo, bp, bq, O, aD, aa int32
	var br, bs, aE, bt, A, bu, B, cJ, aF, ab, ac, bv, ad, aG, bw, bx int32
	var by, bz, s, C, bA, cK, bB, bC, P, cL, cM, cN, cO, bD, ae, aH int32
	var af, bE, bF, h, bG, cP, cQ, Q, ag, aI, cR, bH, bI, bJ, bK, q int32
	var r, ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, an, bR, n int32
	var cS, aJ, cT, ao, bS, bT, bU, k, cU, d, bV, cV, t, ap, D, cW int32
	var bW, cX, bX, aK, bY, bZ, b0, cY, b1, cZ, R, S, aq, c0, c1, b2 int32
	var ar, b3, c2, b4, b5, b6 int32
	var b7, b8, c3, b9, ca, cb, i, cc, j, c4, T, as, u, cd, c5, c6 int64
	var c7, aL int64
	U = 0
	b7 = 0
	ce = m.G0
	e = ce - 112
	m.G0 = e
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cf == U {
		goto D
	}
	aM = 8
	l = e + aM
	cg = m.G0
	E = cg - 16
	m.G0 = E
	m.StepsLeft = b - 1
	Fn8320(m, E+aM, l1)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aN != 0 {
		goto E
	}
	ch = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = F + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(v) < uint32(at) {
		w = F
		goto n
	}
	if uint32(v) <= uint32(F) {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci+F<<1))))
	if cj != 45 {
		w = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	w = at
n:
	au = 767
	aO = w + 2
	if uint32(v) < uint32(aO) {
		V = au
		goto g
	}
	if uint32(v) <= uint32(w) {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = ck + w<<1
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if 9 < uint32((aQ-48)&65535) {
		V = au
		goto g
	}
	aR = v - w
	if uint32(aR) <= uint32(v) {
		goto G
	}
	aS = 0
H:
	if aS == 1 {
		goto o
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aP+2))))
	if 9 < uint32((aT-48)&65535) {
		V = au
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aO
	aU = 15
	aV = aQ&aU*10 + aT&aU
	if uint32(aV-1) < 12 {
		goto I
	}
	V = 773
g:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
p:
	m.G0 = E + 16
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aW != 0 {
		aJ = aW
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(W) < uint32(aX) {
		goto i
	}
	if uint32(W) <= uint32(G) {
		goto J
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = co + G<<1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if cp != 91 {
		goto i
	}
	aZ = W
	av = aY + 2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = aZ - 1
	if a0 != G {
		goto L
	}
M:
	f = e + 8
	a2 = 0
	cq = m.G0
	g = cq - 16
	m.G0 = g
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = X + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(x) <= uint32(y) {
		goto N
	}
O:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(f))) = b8
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 3345779523584
j:
	m.G0 = g + 16
	bb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bb != 0 {
		aJ = bb
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = cD
	J = bc
	be = cA
	bf = bc + 1
	bg = cz
	bh = cB
	bi = cC
	bj = cE
P:
	if uint32(I) < uint32(bf) {
		Q = I
		ag = J
		T = b7
		goto q
	}
	if uint32(I) <= uint32(J) {
		goto Q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF+J<<1))))
	if cG != 91 {
		Q = I
		ag = J
		T = b7
		goto q
	}
	bk = e + 8
	aA = 0
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bl+1) <= uint32(c) {
		goto R
	}
	cc = i
S:
	h = 0
	j = cc
a:
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(bk))) = j
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bG != 0 {
		aJ = bG
		goto h
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = cP
	ag = cQ
	T = c4
q:
	if Q != ag {
		goto T
	}
	as = int64(uint64(T) >> 32)
	if as == 0 {
		goto r
	}
	aI = base.I32_wrap_i64(T)
	if uint32(Q) < uint32(aI) {
		goto s
	}
	cR = base.B2i32(as == 4294967295)
	bH = base.I32_wrap_i64(as)
	bI = Q - aI
	if base.B2i32(cR == 0)&base.B2i32(uint32(bI) < uint32(bH)) != 0 {
		goto s
	}
	if as == 4294967295 {
		goto U
	}
	bJ = bH
V:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bK != 0 {
		goto W
	}
	q = 2
X:
	r = 0
	if bJ != 7 {
		n = r
		goto b
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32((ah-65)&65535) < 26 {
		goto Y
	}
	bL = ah
Z:
	if base.B2i32(128 <= uint32(ah))|base.B2i32(bL&255 != 105) != 0 {
		n = r
		goto b
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if uint32((ai-65)&65535) < 26 {
		goto aa
	}
	bM = ai
ab:
	if base.B2i32(127 < uint32(ai))|base.B2i32(bM&255 != 115) != 0 {
		n = r
		goto b
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if uint32((aj-65)&65535) < 26 {
		goto ac
	}
	bN = aj
ad:
	if base.B2i32(127 < uint32(aj))|base.B2i32(bN&255 != 111) != 0 {
		n = r
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if uint32((ak-65)&65535) < 26 {
		goto ae
	}
	bO = ak
af:
	if base.B2i32(127 < uint32(ak))|base.B2i32(bO&255 != 56) != 0 {
		n = r
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	if uint32((al-65)&65535) < 26 {
		goto ag
	}
	bP = al
ah:
	if base.B2i32(127 < uint32(al))|base.B2i32(bP&255 != 54) != 0 {
		n = r
		goto b
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(q)+10)))
	if uint32((am-65)&65535) < 26 {
		goto ai
	}
	bQ = am
aj:
	if base.B2i32(127 < uint32(am))|base.B2i32(bQ&255 != 48) != 0 {
		n = r
		goto b
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(q)+12)))
	if 127 < uint32(an) {
		n = r
		goto b
	}
	if uint32((an-65)&65535) < 26 {
		goto ak
	}
	bR = an
al:
	n = base.B2i32(bR&255 == 49)
b:
	if n != 0 {
		goto r
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 802
e:
	m.G0 = e + 112
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 806
	goto e
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	goto p
I:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	goto p
G:
	aS = aR
	goto H
t:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bU
	k = e + 8
	cU = m.G0
	d = cU - 208
	m.G0 = d
	m.StepsLeft = b - 1
	Fn8277(m, d+24, l1, bU)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if bV != 0 {
		goto am
	}
	base.MemoryCopy(m, d+124, d+24, int32(84))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+116))
	cd = *(*int64)(unsafe.Add(a, uint32(d)+108))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = t + 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(D) < uint32(ap) {
		R = D
		S = t
		aq = ap
		goto k
	}
	if uint32(D) <= uint32(t) {
		goto an
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = cW + t<<1
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if cX != 91 {
		R = D
		S = t
		aq = ap
		goto k
	}
	bX = D
	aK = bW + 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = bX - 1
	if bY != t {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	Fn8278(m, d+24, l1)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if b0 != 0 {
		goto ar
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = c6
	cY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = cY
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = cZ
	S = b1
	aq = b1 + 1
k:
	if uint32(R) < uint32(aq) {
		aL = cd
		goto u
	}
	if uint32(R) <= uint32(S) {
		goto as
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c0+S<<1))))
	if c1 != 91 {
		aL = cd
		goto u
	}
	m.StepsLeft = b - 1
	Fn8279(m, d+24, l1)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if b2 != 0 {
		goto at
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aL = c7
u:
	base.MemoryCopy(m, k, d+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = cV
	*(*int64)(unsafe.Add(a, uint32(k)+84)) = aL
l:
	m.G0 = d + 208
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if b3 != 0 {
		b4 = b3
		goto v
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != c2 {
		b4 = 783
		goto v
	}
	base.MemoryCopy(m, l0, k, int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto e
h:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = cT
	bS = aJ
	bT = l1 + 8
	goto t
i:
	bd = 0
	I = W
	J = G
	be = bd
	bf = aX
	bg = U
	bh = U
	bi = U
	bj = bd
	goto P
L:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if a1 == 61 {
		goto i
	}
	if a1 != 93 {
		aZ = a0
		av = av + 2
		goto K
	}
	goto M
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	ax = X + 2
	if uint32(y) < uint32(ax) {
		H = x
		goto w
	}
	if uint32(y) <= uint32(x) {
		goto f
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aw+x<<1))))
	if cs != 33 {
		H = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	H = ax
w:
	if uint32(y) < uint32(H+1) {
		goto x
	}
	if uint32(y) <= uint32(H) {
		goto f
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aw+H<<1))))
	switch ct - 43 {
	case 0:
		ay = g
		goto y
	default:
	case 2:
		goto av
	}
	ay = g + 2
y:
	if ay-g == 2 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn8251(m, g, l1)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a3 != 0 {
		ba = a3
		goto z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = cu
	a6 = cv
	b9 = 0
	a7 = cw
aw:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = az + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(a8) <= uint32(a9) {
		goto ax
	}
ay:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(f))) = ca
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 3350074490880
	goto j
N:
	if uint32(y) <= uint32(X) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aw+X<<1))))
	if cr == 91 {
		goto au
	}
	goto O
z:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(f))) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ba
	goto j
x:
	m.StepsLeft = b - 1
	Fn8252(m, g, l1)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a4 != 0 {
		ba = a4
		goto z
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(g)))
	a5 = a2
	a6 = a2
	b9 = c3
	a7 = 0
	goto aw
av:
	ay = g + 1
	goto y
az:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	goto j
ax:
	if uint32(a9) <= uint32(az) {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx+az<<1))))
	if cy == 93 {
		goto az
	}
	goto ay
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
R:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = bl
	K = aA
	aB = aA
	Y = aA
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) < uint32(c) {
		goto aB
	}
	goto c
aC:
	cc = base.I64_extend_i32_u(bF) | base.I64_extend_i32_u(bE)<<32
	goto S
A:
	goto aC
m:
	if uint32(s+2) <= uint32(c) {
		z = C
		K = ae
		aB = aH
		Y = af
		goto aA
	}
	bE = ae
	bF = af
	goto A
aD:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(o+z<<1))))
	if cH != 91 {
		bE = K
		bF = Y
		goto A
	}
	if uint32(c) <= uint32(z) {
		goto aE
	}
	L = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	bm = 0
	aC = z + 2
	if uint32(c) < uint32(aC) {
		p = L
		N = bm
		goto B
	}
	if uint32(c) <= uint32(L) {
		goto c
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(o+L<<1))))
	if cI != 33 {
		p = L
		N = bm
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	p = aC
	N = 1
B:
	bn = 790
	Z = p + 1
	if uint32(c) < uint32(Z) {
		h = bn
		j = i
		goto a
	}
	if uint32(c) <= uint32(p) {
		goto c
	}
	bo = p << 1
	bp = o + bo
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if base.B2i32(bq != 95)&base.B2i32(25 < uint32((bq-97)&65535)) != 0 {
		h = bn
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	if uint32(c) < uint32(p+2) {
		A = Z
		goto C
	}
	O = Z
	aD = bo + (o + 2)
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(O) {
		goto c
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	br = 65535
	bs = 0
	if base.B2i32(base.B2i32(uint32((aa-97)&br) < 26)|base.B2i32(uint32((aa-48)&br) < 10)|base.B2i32(aa == 95) == bs)&base.B2i32(aa != 45) == bs {
		goto aG
	}
	A = O
C:
	bu = 794
	B = A + 1
	if uint32(c) < uint32(B) {
		h = bu
		j = i
		goto a
	}
	if uint32(c) <= uint32(A) {
		goto c
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(o+A<<1))))
	if cJ != 61 {
		h = bu
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	aF = 791
	if uint32(c) <= uint32(B) {
		h = aF
		j = i
		goto a
	}
	ab = A - p
	ac = B
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = c - ac
	ad = 0
	aG = o + ac<<1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	bx = 65535
	if base.B2i32(10 <= uint32((bw-48)&bx))&base.B2i32(25 < uint32((bw&-33-65)&bx)) != 0 {
		goto aJ
	}
	by = ad + 1
	if bv != by {
		ad = by
		aG = aG + 2
		goto aI
	}
	bz = bv
	s = c
aK:
	if bz == 0 {
		h = aF
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	C = s + 1
	if uint32(c) < uint32(C) {
		goto aL
	}
	if uint32(c) <= uint32(s) {
		goto c
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(o+s<<1))))
	if bA != 45 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	if uint32(C) < uint32(c) {
		ac = C
		goto aH
	}
	h = aF
	j = i
	goto a
aE:
	h = 792
	j = i
	goto a
aG:
	aE = O + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aE
	bt = 2
	if uint32(O+bt) <= uint32(c) {
		O = aE
		aD = aD + bt
		goto aF
	}
	A = aE
	goto C
aN:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	cK = base.B2i32(ab == -1)
	bB = c - p
	if base.B2i32(cK == 0)&base.B2i32(uint32(bB) < uint32(ab)) != 0 {
		goto aD
	}
	if ab == -1 {
		goto aO
	}
	bC = ab
aP:
	if bC != 4 {
		goto d
	}
	if o != 0 {
		goto aQ
	}
	P = 2
aR:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if cL != 117 {
		goto d
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if cM != 45 {
		goto d
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if cN != 99 {
		goto d
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	if cO != 97 {
		goto d
	}
	if K == 0 {
		goto aS
	}
	bD = 0
	if (N|aB)&1 == bD {
		ae = K
		aH = bD
		af = Y
		goto m
	}
aT:
	h = 795
	j = i
	goto a
aJ:
	bz = ad
	s = ac + ad
	goto aK
aL:
	h = 793
	j = i
	goto a
aM:
	if bA == 93 {
		goto aN
	}
	h = 793
	j = i
	goto a
d:
	if N == 0 {
		ae = K
		aH = aB
		af = Y
		goto m
	}
	goto aT
aO:
	bC = bB
	goto aP
aQ:
	P = bp
	goto aR
aS:
	ae = s - B
	aH = N
	af = B
	goto m
T:
	ao = ag
	bS = 783
	bT = l1 + 8
	goto t
r:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(l0))) = cn
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+49)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = T
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bi
	goto e
U:
	bJ = bI
	goto V
W:
	q = bK + aI<<1
	goto X
Y:
	bL = ah + 32
	goto Z
aa:
	bM = ai + 32
	goto ab
ac:
	bN = aj + 32
	goto ad
ae:
	bO = ak + 32
	goto af
ag:
	bP = al + 32
	goto ah
ai:
	bQ = am + 32
	goto aj
ak:
	bR = an + 32
	goto al
as:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.MemoryFill(m, k, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = bV
	goto l
at:
	base.MemoryFill(m, k, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = b2
	goto l
ar:
	base.MemoryFill(m, k, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = b0
	goto l
ap:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if bZ == 61 {
		R = D
		S = t
		aq = ap
		goto k
	}
	if bZ != 93 {
		bX = bY
		aK = aK + 2
		goto ao
	}
	goto aq
v:
	if uint32(ao) < uint32(ar) {
		goto aU
	}
	b5 = ao
aV:
	*(*int32)(unsafe.Add(a, uint32(bT))) = b5
	base.MemoryFill(m, l0, int32(0), int32(96))
	if uint32(ar) < uint32(ao) {
		goto aW
	}
	b6 = b4
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b6
	goto e
aU:
	b5 = ar
	goto aV
aW:
	b6 = bS
	goto aX
}
func Fn8709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, z, l, d, A, ag, i, g, s, n, B, ah, C, t, e, D int32
	var ai, E, F, aj, G, ak, H, al, I, u, o, J, am, K, L, v int32
	var j, an, N, ao, O, ap, P, aq, Q, w, p, R, q, x, k, ar int32
	var S, as, T, at, U, au, V, h, W, X, f, Y, av, Z, aa, aw int32
	var ab, ax, ac, ay, y, ad, r, ae, az, af int32
	c = l1 & 63
	z = 1
	l = l1 >> 6
	d = z << (uint(l) % 32)
	if l2 == l1+z {
		goto b
	}
	i = l2 & 63
	g = l2 >> 6
	if g == l {
		goto c
	}
	if c != 0 {
		goto d
	}
	w = l
e:
	if w < g {
		goto f
	}
g:
	if i == 0 {
		goto a
	}
	if g == 32 {
		goto h
	}
	h = int32(1) << (uint(g) % 32)
i:
	W = l2 & 3
	X = 0
	if 4 <= uint32(i) {
		goto j
	}
	ad = X
k:
	r = l0 + ad<<2
	ae = W
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = az | h
	af = ae - 1
	if af != 0 {
		r = r + 4
		ae = af
		goto l
	}
a:
	m.StepsLeft = b
	return
b:
	A = l0 + c<<2
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = int32(int64(ag) | int64(d))
	m.StepsLeft = b
	return
c:
	if uint32(i) <= uint32(c) {
		goto a
	}
	s = (l2 - l1) & 3
	if s != 0 {
		goto m
	}
	t = c
n:
	if 4294967292 < uint32(c-i) {
		goto a
	}
	e = l0 + t<<2
	D = i - t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(int64(ai) | int64(d))
	E = 4
	F = e + E
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = int32(int64(aj) | int64(d))
	G = e + 8
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(ak) | int64(d))
	H = e + 12
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(al) | int64(d))
	I = D - E
	if I != 0 {
		e = e + 16
		D = I
		goto o
	}
	goto a
m:
	n = l0 + c<<2
	B = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(ah) | int64(d))
	C = B - 1
	if C != 0 {
		n = n + 4
		B = C
		goto p
	}
	t = c + s
	goto n
d:
	u = (0 - l1) & 3
	if u != 0 {
		goto q
	}
	L = c
r:
	if 3 <= uint32(c^63) {
		goto s
	}
t:
	w = l + 1
	goto e
q:
	o = l0 + c<<2
	J = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(am) | int64(d))
	K = J - 1
	if K != 0 {
		o = o + 4
		J = K
		goto u
	}
	L = c + u
	goto r
s:
	v = L << 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = l0 + v
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = int32(int64(an) | int64(d))
	N = j + 4
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(ao) | int64(d))
	O = j + 8
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = int32(int64(ap) | int64(d))
	P = j + 12
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = int32(int64(aq) | int64(d))
	Q = v + 16
	if Q != 256 {
		v = Q
		goto v
	}
	goto t
f:
	p = -1
	if 32 <= g {
		goto w
	}
	R = int32(int64(p<<(uint(g)%32)) ^ int64(p))
x:
	q = p << (uint(w) % 32) & R
	x = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = l0 + x
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar | q
	S = k + 4
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = as | q
	T = k + 8
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = at | q
	U = k + 12
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = au | q
	V = x + 16
	if V != 256 {
		x = V
		goto y
	}
	goto g
w:
	R = p
	goto x
h:
	h = -2147483648
	goto i
j:
	f = l0
	Y = X
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = av | h
	Z = 4
	aa = f + Z
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw | h
	ab = f + 8
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax | h
	ac = f + 12
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay | h
	y = Y + Z
	if l2&60 != y {
		f = f + 16
		Y = y
		goto z
	}
	if W == 0 {
		goto a
	}
	ad = y
	goto k
}
func Fn8890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, aq, ar, r, o, w, F, as, at, d, h, G, x, au, H int32
	var av, aw, ax, ay, y, az, i, f, s, t, aA, I, aB, J, aC, K int32
	var aD, L, N, aE, aF, O, aG, P, aH, Q, aI, aJ, R, aK, S, aL int32
	var T, z, U, aM, p, V, aN, aO, aP, aQ, j, W, A, X, aR, Y int32
	var aS, aT, k, B, Z, aU, aV, e, l, aa, C, aW, ab, aX, aY, aZ int32
	var a0, D, a1, n, g, u, v, a2, ac, a3, ad, a4, ae, a5, af, ag int32
	var a6, a7, ah, a8, ai, a9, aj, ba, bb, ak, bc, al, bd, am, E, an int32
	var be, q, ao int32
	ap = m.G0
	c = ap - 32
	m.G0 = c
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ar {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o&-268435456 == 1610612736 {
		goto o
	}
	if 268435455 < uint32(o) {
		goto p
	}
	if o != 0 {
		goto q
	}
	y = 25856192
r:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	i = y + 4
	f = az
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if s&16 == 0 {
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
p:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+40))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32, int32, int32))(m, c+12, l1, l2)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aP {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aQ <= 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	k = aT
u:
	if k&-268435456 == 1610612736 {
		goto v
	}
	if 268435455 < uint32(k) {
		goto l
	}
	if k != 0 {
		goto w
	}
	D = 25856192
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	n = D + 4
	g = a1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if u&16 == 0 {
		goto y
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	goto a
o:
	w = o & 268435455
	F = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if w < F {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = at + (w-F)<<1
A:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if h&64512 != 56320 {
		goto B
	}
	if uint32(h) <= 57326 {
		goto C
	}
	if uint32(h) <= 57342 {
		goto D
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	i = d + 6
	f = aw | ax<<16
	goto b
z:
	as = *(*int32)(unsafe.Add(a, uint32(r)+24))
	d = as + w<<1
	goto A
B:
	if h != 0 {
		goto E
	}
	H = d
F:
	i = d
	f = (H - d) >> 1
	goto b
E:
	G = d
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = G + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if au != 0 {
		G = x
		goto G
	}
	H = x
	goto F
C:
	i = d + 2
	f = h & 1023
	goto b
D:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	i = d + 4
	f = av | h<<16 + 537985024
	goto b
q:
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	y = ay + o<<2
	goto r
s:
	t = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if t == 0 {
		goto H
	}
	L = -1
	N = base.B2i32(f == L)
	if N&0|base.B2i32(f < L) == 0 {
		goto I
	}
J:
	if s&4 == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = aF - 4
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aG - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = aH - 4
	if Q == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
f:
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aI)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
H:
	if s&4 == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aB - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = aC - 4
	if K == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
g:
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aD)
	goto d
m:
	if s&4 == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = aJ - 4
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aK - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = aL - 4
	if T == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
h:
	if f == -1 {
		goto K
	}
	p = f
L:
	if p <= 1023 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	V = 65512
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + 1
	goto d
I:
	if N|0 != 0 {
		goto m
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(t+f<<1))))
	if aE == 0 {
		goto m
	}
	goto J
K:
	z = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = z + 2
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(t+z))))
	if aM != 0 {
		z = U
		goto O
	}
	p = (U - 2) >> 1
	goto L
M:
	V = p<<5 | 8
	goto N
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	goto a
t:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	X = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if X <= A {
		goto P
	}
	Y = A
Q:
	k = Y | 1610612736
	goto u
P:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+28))
	Y = aR + (A - X)
	goto Q
v:
	B = k & 268435455
	Z = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if B < Z {
		goto R
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = aV + (B-Z)<<1
S:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if l&64512 != 56320 {
		goto T
	}
	if uint32(l) <= 57326 {
		goto U
	}
	if uint32(l) <= 57342 {
		goto V
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	n = e + 6
	g = aY | aZ<<16
	goto c
R:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	e = aU + B<<1
	goto S
T:
	if l != 0 {
		goto W
	}
	ab = e
X:
	n = e
	g = (ab - e) >> 1
	goto c
W:
	aa = e
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aa + 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aW != 0 {
		aa = C
		goto Y
	}
	ab = C
	goto X
U:
	n = e + 2
	g = l & 1023
	goto c
V:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	n = e + 4
	g = aX | l<<16 + 537985024
	goto c
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = a0 + k<<2
	goto x
y:
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v == 0 {
		goto Z
	}
	af = -1
	ag = base.B2i32(g == af)
	if ag&0|base.B2i32(g < af) == 0 {
		goto aa
	}
ab:
	if u&4 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = a7 - 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = a9 - 4
	if aj == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
i:
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto e
Z:
	if u&4 == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = a2 - 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = a4 - 4
	if ae == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
j:
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a5)
	goto e
n:
	if u&4 == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = bb - 4
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bc - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = bd - 4
	if am == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
k:
	if g == -1 {
		goto ac
	}
	q = g
ad:
	if q <= 1023 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	ao = 65512
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + 1
	goto e
aa:
	if ag|0 != 0 {
		goto n
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(v+g<<1))))
	if a6 == 0 {
		goto n
	}
	goto ab
ac:
	E = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = E + 2
	be = int32(*(*uint16)(unsafe.Add(a, uint32(v+E))))
	if be != 0 {
		E = an
		goto ag
	}
	q = (an - 2) >> 1
	goto ad
ae:
	ao = q<<5 | 8
	goto af
}
func Fn9545(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e int32
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2116)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2114)) = uint8(d)
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2052)) = uint16(b)
	c = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+2048)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1988)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1984)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1924)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1920)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1860)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = c
	e = 25886168
	*(*int32)(unsafe.Add(a, uint32(l0)+1852)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+1850)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1788)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1784)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1724)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1720)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1660)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1656)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1596)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+1586)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1524)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1460)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1456)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1396)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1392)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1332)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1324)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+1322)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1260)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1256)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1196)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1192)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1132)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+1068)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+1064)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1060)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+1058)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+996)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+932)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+928)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+868)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+804)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+800)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+794)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+732)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+668)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+604)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+540)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+530)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+276)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+266)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25886224
	return l0
}
func Fn9632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, Z, aa, v, w, p, i, x, d, ab, y, ac, ad, ae int32
	var g, z, k, af, A, q, B, l, C, D, ag, ah, ai, aj, E, F int32
	var r, j, G, e, ak, H, al, am, I, an, J, K, h, L, n, ao int32
	var N, s, O, o, P, Q, ap, aq, f, R, ar, S, T, U, t, V int32
	var u, W int64
	X = m.G0
	c = X - 16
	m.G0 = c
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	switch Y - 65533 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if R != 65534 {
		goto j
	}
k:
	if R == 65532 {
		goto l
	}
	S = -1
m:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	T = base.I32_wrap_i64(int64(uint64(u) >> 16))
	U = 65535
	if T&U == U {
		goto n
	}
	t = base.I32_wrap_i64(u)
o:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(t)
	W = 281470681743360
	if u&W == W {
		goto p
	}
	V = T
q:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(V)
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	goto i
b:
	j = 0
	G = c + 12
	m.StepsLeft = b - 1
	e = Fn8848(m, j, j, r, j, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	ak = Fn8849(m, e, 8434029, c+8, G)
	a = m.M
	b = m.StepsLeft
	H = 2
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < al {
		h = H
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am != 1 {
		h = H
		goto c
	}
	I = 2
	an = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	J = base.I32_extend16_s(an - 48)
	if J <= I {
		goto s
	}
	K = J
t:
	h = K
c:
	if e == 0 {
		f = h
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L != 0 {
		goto u
	}
v:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = 0
	if base.B2i32(s == O)|base.B2i32(s == 25542640) == O {
		goto w
	}
x:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = 0
	if base.B2i32(o == 25542640)|base.B2i32(o == P)|base.B2i32(o == e+20) == P {
		goto y
	}
z:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(ap != 19700503) != 0 {
		f = h
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aq != 19641227 {
		f = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	f = h
	goto a
A:
	r = l2 + 19
	goto b
d:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch ai {
	case 0:
		r = 8637602
		goto b
	case 1:
		goto A
	case 2:
		goto B
	default:
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch Z {
	case 0:
		p = 8637602
	case 1:
		goto C
	case 2:
		goto D
	default:
		goto d
	}
e:
	i = 0
	x = c + 12
	m.StepsLeft = b - 1
	d = Fn8848(m, i, i, p, i, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	ab = Fn8849(m, d, 8434029, c+8, x)
	a = m.M
	b = m.StepsLeft
	y = 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i < ac {
		g = y
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad != 1 {
		g = y
		goto f
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	g = ae - 48
f:
	if d == 0 {
		f = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 0 {
		goto E
	}
F:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = 0
	if base.B2i32(q == B)|base.B2i32(q == 25542640) == B {
		goto G
	}
H:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = 0
	if base.B2i32(l == 25542640)|base.B2i32(l == C)|base.B2i32(l == d+20) == C {
		goto I
	}
J:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	ag = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(ag != 19700503) != 0 {
		f = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if ah != 19641227 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	f = g
	goto a
C:
	p = l2 + 19
	goto e
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if v != 0 {
		goto K
	}
	w = 8637602
L:
	p = w
	goto e
K:
	w = v
	goto L
E:
	k = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = af - 1
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if A != 0 {
		k = A
		goto M
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto J
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	E = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if E != 0 {
		goto N
	}
	F = 8637602
O:
	r = F
	goto b
N:
	F = E
	goto O
s:
	K = I
	goto t
u:
	n = L
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ao - 1
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if N != 0 {
		n = N
		goto P
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto z
j:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if ar != 65532 {
		goto r
	}
	goto k
l:
	S = 3
	goto m
n:
	t = S
	goto o
p:
	V = t
	goto q
}
func Fn9732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, q, aI, c, g, U, e, z, V, aJ, W, X, aK, A, B, aL int32
	var Y, aM, aN, Z, aa, aO, aP, l, ab, h, r, ac, ad, ae, aQ, aR int32
	var aS, aT, af, aU, ag, aV, w, ah, aW, aX, aY, ai, aj, aZ, ak, a0 int32
	var d, a1, a2, C, a3, D, s, a4, al, t, i, a5, a6, E, a7, a8 int32
	var a9, ba, am, bb, an, bc, n, bd, be, ao, F, bf, x, G, bg, ap int32
	var bh, H, I, f, bi, bj, J, bk, bl, bm, bn, aq, bo, ar, bp, u int32
	var bq, K, L, N, O, br, bs, as, bt, P, at, bu, au, bv, av, bw int32
	var bx, aw, ax, ay, az, o, by, bz, aA, bA, aB, bB, aC, j, bC, bD int32
	var Q, bE, bF, bG, bH, aD, bI, aE, bJ, p, bK, bL, aF, R, bM, y int32
	var S, bN, aG, bO, k, aH, v int32
	var bP, bQ int64
	T = l4
	q = 0
	aI = m.G0
	c = aI - 96
	m.G0 = c
	g = q
	U = q
	e = q
	z = q
	V = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto r
	}
	switch z {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = z
	bP = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bQ
	m.StepsLeft = b - 1
	Fn9733(m, c+16, c, l0, l5)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aO {
		v = e
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h == -15 {
		goto u
	}
	d = l2 + e
	if h < 0 {
		goto v
	}
	if uint32(l) < 65536 {
		goto w
	}
	j = 2
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bC {
		goto e
	}
	if d != 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	Q = bD - j
	if Q < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = Q
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bE + j
	p = Q
g:
	bK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bK {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aF != 0 {
		goto y
	}
	R = l1 + 84
z:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF != 0 {
		goto A
	}
	y = l1 + 4
B:
	if uint32(l) <= 65535 {
		goto C
	}
	S = 1
	bN = int32(uint32(l)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(y+p<<(uint(S)%32)))) = uint16(bN)
	aG = p + S
	bO = l&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(y+aG<<(uint(S)%32)))) = uint16(bO)
	*(*uint8)(unsafe.Add(a, uint32(R+aG))) = uint8(T)
D:
	*(*uint8)(unsafe.Add(a, uint32(R+p))) = uint8(T)
e:
	k = j
a:
	aH = k + e
	if 0 <= ab {
		g = ab
		U = h
		e = aH
		z = aP
		V = l
		goto q
	}
	v = aH
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return v
h:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto E
	}
	X = W >> 5
F:
	if 0 < X {
		goto b
	}
	v = e
	goto c
E:
	X = aJ
	goto F
s:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Z < 0 {
		goto G
	}
	aa = Z >> 5
H:
	if aa <= g {
		v = e
		goto c
	}
	goto b
t:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if A < 0 {
		goto I
	}
	B = A >> 5
J:
	if base.B2i32(uint32(B) <= uint32(g))|base.B2i32(g != B-1) != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A&2 != 0 {
		goto K
	}
	Y = aL
L:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+Y))))
	if aM != 39 {
		goto b
	}
	v = e
	goto c
I:
	B = aK
	goto J
K:
	Y = l0 + 6
	goto L
G:
	aa = aN
	goto H
u:
	r = l2 + e
	if r != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if ac <= 0 {
		goto i
	}
	ad = 1
	ae = ac - ad
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = ae
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aQ + ad
	w = ae
j:
	ah = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aW {
		k = ah
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ai != 0 {
		goto M
	}
	aj = l1 + 4
N:
	aZ = 65533
	*(*uint16)(unsafe.Add(a, uint32(w<<1+aj))) = uint16(aZ)
	if ai != 0 {
		goto O
	}
	ak = l1 + 84
P:
	a0 = 39
	*(*uint8)(unsafe.Add(a, uint32(ak+w))) = uint8(a0)
	k = ah
	goto a
i:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if r != aR {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT != 0 {
		goto R
	}
	af = 40
S:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ag = aU + r
	if !(af-ag <= 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = r + 1
		w = ag
		goto j
	}
Q:
	m.StepsLeft = b - 1
	aV = Fn9499(m, l1, r, 1, l5)
	a = m.M
	b = m.StepsLeft
	w = aV
	goto j
R:
	af = aS
	goto S
M:
	aj = aY
	goto N
O:
	ak = aX
	goto P
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32, int32, int32))(m, c+16, l3, h)
	a = m.M
	b = m.StepsLeft
	if uint32(h) < 4294967281 {
		goto h
	}
	if int32(base.Ui32(int32(32737))>>(uint(h+15)%32))&1 == 0 {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[64]))))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if D < 0 {
		goto T
	}
	s = D >> 5
U:
	switch s {
	case 0:
		o = s
		goto k
	case 1:
		goto V
	default:
	}
	H = c + 16
	I = 0
	f = s - I
	bi = *(*int32)(unsafe.Add(a, uint32(l5)))
	if I < bi {
		u = f
		goto d
	}
	if d != 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	J = bj - f
	if J < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = J
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bk + f
	u = J
d:
	if f <= 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bq {
		goto m
	}
	K = 0
	L = I
	N = u << 1
	O = u
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bs != 0 {
		goto X
	}
	as = l1 + 4
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if P < 0 {
		goto Z
	}
	at = P >> 5
aa:
	if uint32(L) < uint32(at) {
		goto ab
	}
	av = 65535
ac:
	*(*uint16)(unsafe.Add(a, uint32(as+N))) = uint16(av)
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bx != 0 {
		goto ad
	}
	aw = l1 + 84
ae:
	*(*uint8)(unsafe.Add(a, uint32(aw+O))) = uint8(C)
	ax = 2
	ay = 1
	az = L + ay
	if s != az {
		K = K + ax
		L = az
		N = N + ax
		O = O + ay
		goto W
	}
m:
	o = f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if by&4 == 0 {
		k = o
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = bz - 4
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bA - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		k = o
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = bB - 4
	if aC == 25542640 {
		k = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	k = o
	goto a
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if D&2 != 0 {
		goto af
	}
	al = a4
ag:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if uint32(t) < 65536 {
		goto ah
	}
	i = 2
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < a5 {
		goto n
	}
	if d != 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	E = a6 - i
	if E < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = E
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = a7 + i
	n = E
p:
	bd = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bd {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao != 0 {
		goto aj
	}
	F = l1 + 84
ak:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ao != 0 {
		goto al
	}
	x = l1 + 4
am:
	if uint32(t) <= 65535 {
		goto an
	}
	G = 1
	bg = int32(uint32(t)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(x+n<<(uint(G)%32)))) = uint16(bg)
	ap = n + G
	bh = t&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(x+ap<<(uint(G)%32)))) = uint16(bh)
	*(*uint8)(unsafe.Add(a, uint32(F+ap))) = uint8(C)
ao:
	*(*uint8)(unsafe.Add(a, uint32(F+n))) = uint8(C)
n:
	o = i
	goto k
T:
	s = a3
	goto U
af:
	al = c + 22
	goto ag
ah:
	i = 1
	goto ai
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if d != a8 {
		goto ap
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ba != 0 {
		goto aq
	}
	am = 40
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	an = bb + d
	if !(am-an < i) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = d + i
		n = an
		goto p
	}
ap:
	m.StepsLeft = b - 1
	bc = Fn9499(m, l1, d, i, l5)
	a = m.M
	b = m.StepsLeft
	n = bc
	goto p
aq:
	am = a9
	goto ar
aj:
	F = be
	goto ak
al:
	x = bf
	goto am
an:
	*(*uint16)(unsafe.Add(a, uint32(x+n<<1))) = uint16(t)
	goto ao
l:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if d != bl {
		goto as
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bn != 0 {
		goto at
	}
	aq = 40
au:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ar = bo + d
	if !(aq-ar < f) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = d + f
		u = ar
		goto d
	}
as:
	m.StepsLeft = b - 1
	bp = Fn9499(m, l1, d, f, l5)
	a = m.M
	b = m.StepsLeft
	u = bp
	goto d
at:
	aq = bm
	goto au
X:
	as = br
	goto Y
Z:
	at = bt
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if P&2 != 0 {
		goto av
	}
	au = bu
aw:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(au+K))))
	av = bv
	goto ac
av:
	au = c + 22
	goto aw
ad:
	aw = bw
	goto ae
w:
	j = 1
	goto x
f:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if d != bF {
		goto ax
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bH != 0 {
		goto ay
	}
	aD = 40
az:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aE = bI + d
	if !(aD-aE < j) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = d + j
		p = aE
		goto g
	}
ax:
	m.StepsLeft = b - 1
	bJ = Fn9499(m, l1, d, j, l5)
	a = m.M
	b = m.StepsLeft
	p = bJ
	goto g
ay:
	aD = bG
	goto az
y:
	R = bL
	goto z
A:
	y = bM
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(y+p<<1))) = uint16(l)
	goto D
}
func Fn9899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var aW, aX, U, aY, aZ, a0, a1, V, g, z, W, A, a2, X, Y, B int32
	var C, Z, a3, aa, a4, a5, ab, a6, ac, ad, a7, a8, ae, a9, ba, af int32
	var bb, bc, D, bd, s, be, bf, ag, h, ah, ai, aj, bg, bh, ak, bi int32
	var bj, bk, al, am, bl, an, d, E, ao, F, bm, ap, aq, i, G, H int32
	var ar, as, bn, bo, bp, at, au, av, bq, br, bs, bt, aw, bu, bv, bw int32
	var bx, j, t, c, by, I, ax, k, l, bz, n, ay, J, K, o, L int32
	var az, bA, bB, e, aA, bC, aB, aC, bD, u, N, aD, aE, O, aF, v int32
	var aG, P, w, p, q, aH, bE, bF, aI, aJ, aK, f, aL, bG, aM, aN int32
	var bH, x, Q, aO, r, aP, aQ, y, bI, R, S, aR, aS, T, aT, aU int32
	var aV int32
	_ = bz
	if l2 == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch aW {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	default:
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a1 | 64
	m.StepsLeft = b
	return
e:
	c = l0 + 9
	if j <= 49 {
		goto w
	}
	I = j
x:
	ax = 25891572
	k = l0 + 10
	l = I + c
	bz = base.B2i32(uint32(l) < uint32(k))
	if uint32(l) < uint32(k) {
		goto y
	}
	n = l
z:
	ay = 0
	if uint32(l) < uint32(k) {
		goto A
	}
	J = k
B:
	if uint32(c) < uint32(J) {
		goto C
	}
	aF = ax
	v = c
	aG = c
	P = ay
D:
	if uint32(v) < uint32(n) {
		goto E
	}
	aO = v
	r = P
F:
	if r != 0 {
		goto G
	}
c:
	m.StepsLeft = b
	return
g:
	j = g
	t = 1
	goto e
a:
	m.StepsLeft = b
	return
d:
	an = 9
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = l0 + an
	if 2 <= uint32(d) {
		goto H
	}
	i = E
	G = d
	H = an
I:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	as = G << 2
	bn = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65])))
	if ar != bn {
		goto J
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[66]))))
	bp = bo - 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bp)
	if H < 10 {
		goto h
	}
	at = H - 9
	if at == 0 {
		goto h
	}
	base.MemoryFill(m, E, int32(9), at)
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au - av
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au != bq-br+av {
		goto a
	}
	if G == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bs != 1 {
		goto i
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bt)
K:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bx | 14368
	goto a
t:
	if 0 <= l2 {
		goto a
	}
	goto d
b:
	V = 9
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = l0 + V
	if 2 <= uint32(g) {
		goto L
	}
	B = V
	C = z
	Z = g
M:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aa = Z << 2
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[66])))
	if a3 != a4-1 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a5)
	if B < 10 {
		goto j
	}
	ab = B - 9
	if ab == 0 {
		goto j
	}
	base.MemoryFill(m, z, int32(0), ab)
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 1
	ad = a6 + ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a7+ad <= a8+ac {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a9 != 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae&112|base.B2i32(ba != 1) != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bb != 0 {
		goto N
	}
	D = af
O:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bd <= D {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	am = 1024
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = am | bl
P:
	m.StepsLeft = b
	return
s:
	if l2 <= 5 {
		goto a
	}
	goto b
u:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	if 0 <= a0 {
		goto R
	}
	if 0 < l2 {
		goto b
	}
	goto a
o:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	if aZ < 0 {
		goto S
	}
	if 0 < l2 {
		goto b
	}
	goto a
p:
	if 0 < l2 {
		goto b
	}
	goto a
q:
	if 4 < l2 {
		goto b
	}
	goto a
r:
	if 5 < l2 {
		goto b
	}
	if l2 != 5 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aY&1 != 0 {
		goto b
	}
	goto a
v:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	U = base.I32_rem_u_s(aX, int32(5))
	if base.B2i32(U != 1)&base.B2i32(l2 < 0) != 0 {
		goto d
	}
	if l2 <= 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto a
S:
	if l2 < 0 {
		goto d
	}
	goto a
R:
	if l2 < 0 {
		goto d
	}
	goto a
L:
	W = g + 8
	A = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	if a2 != 9 {
		goto g
	}
	X = 1
	Y = A + X
	if g-1 != Y {
		A = Y
		goto T
	}
	B = W
	C = l0 + W
	Z = X
	goto M
k:
	s = ae & -128
	be = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(be)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch bf {
	case 0:
		goto U
	default:
	case 5, 7:
		goto f
	case 6:
		goto V
	}
l:
	al = s | 64
W:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(al)
	am = 2592
	goto Q
N:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = af - bc + 1
	goto O
f:
	ag = l0 + 9
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if 2 <= h {
		goto X
	}
	ai = h
	aj = ag
Y:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[66]))))
	ak = 1
	bi = bh - ak
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj - bk + ak
	al = s
	goto W
U:
	if s&255 != 0 {
		goto f
	}
	goto l
V:
	if s&255 != 0 {
		goto l
	}
	goto f
X:
	ah = h - 1
	if ah != 0 {
		goto Z
	}
aa:
	ai = 1
	aj = l0 + h + 8
	goto Y
Z:
	base.MemoryFill(m, ag, int32(9), ah)
	goto aa
H:
	ao = d + 8
	F = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	if bm != 0 {
		j = d
		t = -1
		goto e
	}
	ap = 1
	aq = F + ap
	if d-1 != aq {
		F = aq
		goto ab
	}
	i = l0 + ao
	G = ap
	H = ao
	goto I
J:
	j = d
	t = -1
	goto e
i:
	aw = 1
	bu = ar - aw
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bv - aw
	goto K
w:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[67]))))
	I = by
	goto x
y:
	n = k
	goto z
A:
	J = l
	goto B
C:
	K = ax
	o = c
	L = c
	az = ay
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	e = az + bA + t*bB
	if uint32(e) <= 9 {
		goto ad
	}
	if 0 <= e {
		goto ae
	}
	aB = e + 100
	aC = int32(uint32(int32(uint32(aB)>>1)*26215) >> 17)
	bD = aC*246 + aB
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bD)
	u = aC - 10
m:
	N = 1
	aD = K + N
	aE = L + N
	O = o + N
	if uint32(O) < uint32(J) {
		K = aD
		o = O
		L = aE
		az = u
		goto ac
	}
	aF = aD
	v = O
	aG = aE
	P = u
	goto D
ad:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(e)
	u = 0
	goto m
ae:
	aA = int32(uint32(int32(uint32(e)>>1)*26215) >> 17)
	bC = e + aA*246
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bC)
	u = aA
	goto m
E:
	w = aF
	p = v
	q = aG
	aH = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(c+I) {
		goto ag
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aI = t * bF
	aJ = w + 1
	aK = q
ah:
	f = aI + aH
	if uint32(f) <= 9 {
		goto ai
	}
	if 0 <= f {
		goto aj
	}
	aM = f + 100
	aN = int32(uint32(int32(uint32(aM)>>1)*26215) >> 17)
	bH = aN*246 + aM
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bH)
	x = aN - 10
n:
	Q = p + 1
	if uint32(Q) < uint32(n) {
		w = aJ
		p = Q
		q = aK
		aH = x
		goto af
	}
	aO = Q
	r = x
	goto F
ag:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aI = bE
	aJ = w
	aK = q + 1
	goto ah
ai:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(f)
	x = 0
	goto n
aj:
	aL = int32(uint32(int32(uint32(f)>>1)*26215) >> 17)
	bG = aL*246 + f
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bG)
	x = aL
	goto n
ak:
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(r)
	goto c
G:
	if 0 < r {
		goto ak
	}
	aP = 1
	if uint32(c) < uint32(n) {
		goto al
	}
	aT = aP
	aU = c
am:
	aV = aT + (r ^ -1)
	if aV == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	goto c
al:
	aQ = aP
	y = c
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	R = 9
	S = aQ - bI + R
	aR = base.B2i32(R < S)
	if R < S {
		goto ao
	}
	aS = S
ap:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aS)
	T = y + 1
	if uint32(T) < uint32(n) {
		aQ = aR
		y = T
		goto an
	}
	aT = aR
	aU = T
	goto am
ao:
	aS = 0
	goto ap
	goto c
}
func Fn10201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aS, d, aT, o, p, Y, aU, aV, g, v, Z, aW, aa, j, ab int32
	var ac, k, w, aX, x, ad, ae, y, af, ag, ah, z, f, ai, aY, A int32
	var aj, aZ, ak, B, C, D, al, am, an, E, ao, F, ap, l, G, a0 int32
	var aq, ar, a1, H, a2, q, as, c, at, au, a3, e, I, a4, av, a5 int32
	var h, a6, aw, a7, n, a8, ax, a9, r, J, ay, K, az, ba, s, aA int32
	var bb, t, bc, aB, u, aC, bd, aD, L, be, bf, bg, N, aE, bh, O int32
	var aF, bi, aG, P, aH, aI, aJ, Q, i, aK, bj, R, aL, bk, aM, S int32
	var T, U, aN, aO, aP, V, aQ, W, aR int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	_ = a4
	X = 0
	aS = m.G0
	d = aS - 80
	m.G0 = d
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if X < aT {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(o) <= 31 {
		goto m
	}
	if o&1 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25896340
o:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bg {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if N == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if p != 0 {
		goto r
	}
	ar = 0
	a1 = m.G0
	H = a1 - 16
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ar
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a2 == ar {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 25896346
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 25896386
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 25896418
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if as != 0 {
		goto s
	}
	K = q
t:
	az = *(*int32)(unsafe.Add(a, uint32(K-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = az
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(az)+121)))
	if ba != 0 {
		goto c
	}
	s = K - 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s+4 == q {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+121)))
	if bb == 0 {
		s = s - 4
		goto u
	}
	t = aA
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = t
c:
	goto a
r:
	Y = 0
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	m.StepsLeft = b - 1
	g = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, Y)
	a = m.M
	b = m.StepsLeft
	if g == Y {
		goto v
	}
	v = X
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = v + 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(v+g))))
	if aW != 0 {
		v = Z
		goto w
	}
	aa = 1
	j = (Z - 2) >> (uint(aa) % 32)
	if j <= 1023 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	ab = 65512
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j + aa
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	ac = j
	k = ab
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	w = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w < aX {
		l = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x == 0 {
		l = w
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if ad != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	l = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l
	if k&4 == 0 {
		goto a
	}
	G = g - 4
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	aq = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	ac = p
	k = 2
	goto z
x:
	ab = j<<5 | 8
	goto y
A:
	ae = base.I32_extend16_s(k)
	if ae < 0 {
		goto C
	}
	y = ae >> 5
D:
	af = y << 1
	if k&2 != 0 {
		goto E
	}
	ag = g
F:
	ah = k & 1
	z = x + 4
	f = ad
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if ai&1 != 0 {
		goto H
	}
	if ah != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = base.I32_extend16_s(ai)
	if A < 0 {
		goto I
	}
	aj = A >> 5
J:
	if aj != y {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A&2 != 0 {
		goto K
	}
	ak = aZ
L:
	B = 0
	if af == B {
		F = B
		goto g
	}
	C = ak
	D = ag
	al = af
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if am == an {
		goto N
	}
	F = am - an
g:
	if F == 0 {
		l = f
		goto b
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap != 0 {
		z = z + 4
		f = ap
		goto G
	}
	goto B
C:
	y = ac
	goto D
E:
	ag = d + 22
	goto F
H:
	if ah == 0 {
		goto e
	}
	l = f
	goto b
I:
	aj = aY
	goto J
K:
	ak = f + 10
	goto L
N:
	E = 1
	ao = al - E
	if ao != 0 {
		C = C + E
		D = D + E
		al = ao
		goto M
	}
	F = B
	goto g
s:
	c = as
	at = q
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if au&1 != 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.I32_extend16_s(au)
	I = e >> 5
	a4 = base.B2i32(e < 0)
	if e < 0 {
		goto P
	}
	av = I
Q:
	if av == 19 {
		goto R
	}
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e < 0 {
		goto T
	}
	aw = I
U:
	if aw == 15 {
		goto V
	}
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e < 0 {
		goto X
	}
	ax = I
Y:
	if ax != 9 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e&2 != 0 {
		goto Z
	}
	r = a9
aa:
	bu = *(*int64)(unsafe.Add(a, uint32(r)))
	bv = *(*int64)(unsafe.Add(a, uint32(r+8)))
	bw = int64(*(*uint16)(unsafe.Add(a, uint32(r+16))))
	if bu^32088649862742053|(bv^31244173394051169)|(bw^110) == 0 {
		t = c
		goto d
	}
h:
	J = at + 4
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if ay != 0 {
		c = ay
		at = J
		goto O
	}
	K = J
	goto t
P:
	av = a3
	goto Q
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e&2 != 0 {
		goto ab
	}
	h = a5
ac:
	bl = *(*int64)(unsafe.Add(a, uint32(h)))
	bm = *(*int64)(unsafe.Add(a, uint32(h+8)))
	bn = *(*int64)(unsafe.Add(a, uint32(h+16)))
	bo = *(*int64)(unsafe.Add(a, uint32(h+24)))
	bp = *(*int64)(unsafe.Add(a, uint32(h+30)))
	if bl^28429453691650085|(bm^32933049023594604)|(bn^32933044724498548|(bo^32088581143134317))|(bp^28992395054481522) == 0 {
		t = c
		goto d
	}
	goto S
ab:
	h = c + 10
	goto ac
T:
	aw = a6
	goto U
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e&2 != 0 {
		goto ad
	}
	n = a7
ae:
	bq = *(*int64)(unsafe.Add(a, uint32(n)))
	br = *(*int64)(unsafe.Add(a, uint32(n+8)))
	bs = *(*int64)(unsafe.Add(a, uint32(n+16)))
	bt = *(*int64)(unsafe.Add(a, uint32(n+22)))
	if bq^28992373579317285|(br^12666867880820841)|(bs^29555302058819695|(bt^30399714103787625)) == 0 {
		t = c
		goto d
	}
	goto W
ad:
	n = c + 10
	goto ae
X:
	ax = a8
	goto Y
Z:
	r = c + 10
	goto aa
n:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = base.I32_extend16_s(o)
	if aB < 0 {
		goto af
	}
	u = aB >> 5
ag:
	aC = u & (u >> 31)
	if u-aC < 2 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o&2 != 0 {
		goto ah
	}
	aD = bd
ai:
	L = aC<<1 + aD
	if L == 25896340 {
		goto j
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if be != 37 {
		goto i
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if bf == 37 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25896340
	goto o
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25896340
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
af:
	u = bc
	goto ag
ah:
	aD = l1 + 6
	goto ai
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = i
	goto a
p:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if O&2 != 0 {
		goto aj
	}
	aF = bh
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = base.I32_extend16_s(O)
	if aG < 0 {
		goto al
	}
	P = aG >> 5
am:
	aH = 1
	aI = P << (uint(aH) % 32)
	aJ = O & aH
	Q = N + 4
	i = aE
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	if aK&1 != 0 {
		goto ao
	}
	if aJ != 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = base.I32_extend16_s(aK)
	if R < 0 {
		goto ap
	}
	aL = R >> 5
aq:
	if aL != P {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if R&2 != 0 {
		goto ar
	}
	aM = bk
as:
	S = 0
	if aI == S {
		W = S
		goto l
	}
	T = aM
	U = aF
	aN = aI
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO == aP {
		goto au
	}
	W = aO - aP
l:
	if W == 0 {
		goto k
	}
f:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aR != 0 {
		Q = Q + 4
		i = aR
		goto an
	}
	goto q
aj:
	aF = l1 + 6
	goto ak
al:
	P = bi
	goto am
ao:
	if aJ == 0 {
		goto f
	}
	goto k
ap:
	aL = bj
	goto aq
ar:
	aM = i + 10
	goto as
au:
	V = 1
	aQ = aN - V
	if aQ != 0 {
		T = T + V
		U = U + V
		aN = aQ
		goto at
	}
	W = S
	goto l
}
func Fn10355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aq, d, ar, as, at, v, au, av, aw, g, ax, ay, h, y, G int32
	var az, H, p, I, J, i, K, L, aA, aB, N, aC, O, aD, P, Q int32
	var z, aE, R, aF, aG, S, q, aH, e, aI, f, A, T, aJ, U, r int32
	var s, aK, V, W, t, B, X, Y, aL, C, Z, aa, aM, ab, aN, j int32
	var w, D, aO, ac, x, ad, ae, aP, aQ, k, aR, aS, l, E, af, aT int32
	var ag, u, ah, ai, n, aj, ak, aU, aV, al, aW, am, aX, an, ao, F int32
	var aY, ap, c int32
	o = 0
	aq = m.G0
	d = aq - 80
	m.G0 = d
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ar != 1 {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	if as&192 != 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+76)))
	if at&1 == 0 {
		c = o
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		c = o
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.StepsLeft = b - 1
	g = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if au == ax {
		c = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if h == 0 {
		goto g
	}
	y = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = y + 2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(y+h))))
	if az != 0 {
		y = G
		goto h
	}
	H = 1
	p = (G - 2) >> (uint(H) % 32)
	I = p + H
	if p <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	J = 65512
j:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	i = J
	K = p
	L = I
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+76)))
	if aA&4 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	N = aB - 4
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aC - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	P = aD - 4
	if P == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
b:
	*(*uint16)(unsafe.Add(a, uint32(l2)+76)) = uint16(i)
	if i&2 == 0 {
		goto l
	}
	Q = base.I32_extend16_s(i) >> 5 << 1
	if Q != 0 {
		goto m
	}
n:
	if i&4 == 0 {
		c = g
		goto a
	}
	z = h - 4
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	R = aE - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	if R != 0 {
		c = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	c = g
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return c
f:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if aF&1 == 0 {
		c = o
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aG == 0 {
		c = o
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = l2 + 72
	aH = m.G0
	e = aH - 80
	m.G0 = e
	if S == 0 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if f != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	t = 2
	B = 0
q:
	X = 0
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if Y&1 != 0 {
		j = X
		w = t
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	C = base.I32_extend16_s(Y)
	if C < 0 {
		goto r
	}
	Z = C >> 5
s:
	if B != Z {
		j = X
		w = t
		goto c
	}
	if t&2 != 0 {
		goto t
	}
	aa = f
u:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C&2 != 0 {
		goto v
	}
	ab = aM
w:
	m.StepsLeft = b - 1
	aN = Fn1011(m, aa, ab, B<<1)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(aN == 0)
	w = t
c:
	if w&4 == 0 {
		x = j
		goto d
	}
	D = f - 4
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = aO - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	if ac != 0 {
		x = j
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	x = j
d:
	m.G0 = e + 80
	if x == 0 {
		c = o
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m.StepsLeft = b - 1
	k = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, ae, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad == aR {
		c = k
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	if l == 0 {
		goto x
	}
	E = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = E + 2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(E+l))))
	if aT != 0 {
		E = af
		goto y
	}
	ag = 1
	u = (af - 2) >> (uint(ag) % 32)
	ah = u + ag
	if u <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	ai = 65512
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	n = ai
	aj = u
	ak = ah
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if aU&4 == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	al = aV - 4
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	am = aW - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	an = aX - 4
	if an == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
e:
	*(*uint16)(unsafe.Add(a, uint32(l2)+140)) = uint16(n)
	if n&2 == 0 {
		goto C
	}
	ao = base.I32_extend16_s(n) >> 5 << 1
	if ao != 0 {
		goto D
	}
E:
	if n&4 == 0 {
		c = k
		goto a
	}
	F = l - 4
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = aY - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	if ap != 0 {
		c = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	c = k
	goto a
g:
	i = 2
	K = l1
	L = v
	goto k
i:
	J = p<<5 | 8
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = h
	if 0 <= base.I32_extend16_s(i) {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = K
	c = g
	goto a
m:
	base.MemoryCopy(m, l2+78, d+22, Q)
	goto n
o:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	x = aI & 1
	goto d
p:
	A = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = A + 2
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(A+f))))
	if aJ != 0 {
		A = T
		goto F
	}
	U = 1
	r = (T - 2) >> (uint(U) % 32)
	if r <= 1023 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	s = 65512
H:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r + U
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if s&1 != 0 {
		goto I
	}
	V = base.I32_extend16_s(s)
	if V < 0 {
		goto J
	}
	W = V >> 5
K:
	t = s
	B = W
	goto q
G:
	s = r<<5 | 8
	goto H
I:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	j = aK & 1
	w = s
	goto c
J:
	W = r
	goto K
r:
	Z = aL
	goto s
t:
	aa = e + 22
	goto u
v:
	ab = l2 + 78
	goto w
x:
	n = 2
	aj = l1
	ak = ad
	goto B
z:
	ai = u<<5 | 8
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l2)+148)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = l
	if 0 <= base.I32_extend16_s(n) {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+144)) = aj
	c = k
	goto a
D:
	base.MemoryCopy(m, l2+142, d+22, ao)
	goto E
}
func Fn10460(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, as, f, o, J, p, K, at, g, q, L, r, N, au, av int32
	var O, aw, P, ax, Q, ay, h, s, R, t, S, az, aA, T, aB, U int32
	var aC, V, n, u, W, i, aD, X, v, w, aE, Y, aF, Z, x, aG int32
	var aH, d, y, aI, aJ, e, aK, aL, aa, aM, ab, aN, ac, z, aO, aP int32
	var aQ, j, A, ad, B, ae, aR, aS, af, aT, ag, aU, ah, aV, aW, ai int32
	var aX, aj, aY, ak, aZ, a0, al, a1, am, a2, an, C, a3, a4, D, a5 int32
	var a6, a7, k, E, ao, F, ap, a8, l, G, aq, H, ar int32
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25903172
	c = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if c == I {
	} else {
		m.StepsLeft = b - 1
		Fn10398(m, c)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+528)) = 25543456
		as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+532)))
		if as != 2 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+556))
			if f == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(f)+8))
				J = 0
				if base.B2i32(o == J)|base.B2i32(o == 25542640) == J {
					m.StepsLeft = b - 1
					Fn1062(m, o)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				p = *(*int32)(unsafe.Add(a, uint32(f)+4))
				K = 0
				if base.B2i32(p == K)|base.B2i32(p == 25542640) == K {
					m.StepsLeft = b - 1
					Fn1062(m, p)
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
		*(*int32)(unsafe.Add(a, uint32(c)+492)) = 25543456
		at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
		if at != 2 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)+520))
			if g == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(g)+8))
				L = 0
				if base.B2i32(q == L)|base.B2i32(q == 25542640) == L {
					m.StepsLeft = b - 1
					Fn1062(m, q)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				r = *(*int32)(unsafe.Add(a, uint32(g)+4))
				N = 0
				if base.B2i32(r == N)|base.B2i32(r == 25542640) == N {
					m.StepsLeft = b - 1
					Fn1062(m, r)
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
		*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25837860
		au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+356)))
		if au&4 == 0 {
		} else {
			av = *(*int32)(unsafe.Add(a, uint32(c)+368))
			O = av - 4
			aw = *(*int32)(unsafe.Add(a, uint32(O)))
			P = aw - 1
			*(*int32)(unsafe.Add(a, uint32(O))) = P
			if P != 0 {
			} else {
				ax = *(*int32)(unsafe.Add(a, uint32(c)+368))
				Q = ax - 4
				if Q == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, Q)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+316)) = 25543456
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
		if ay != 2 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)+344))
			if h == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(h)+8))
				R = 0
				if base.B2i32(s == R)|base.B2i32(s == 25542640) == R {
					m.StepsLeft = b - 1
					Fn1062(m, s)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				t = *(*int32)(unsafe.Add(a, uint32(h)+4))
				S = 0
				if base.B2i32(t == S)|base.B2i32(t == 25542640) == S {
					m.StepsLeft = b - 1
					Fn1062(m, t)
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
		*(*int32)(unsafe.Add(a, uint32(c)+164)) = 25837860
		az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
		if az&4 == 0 {
		} else {
			aA = *(*int32)(unsafe.Add(a, uint32(c)+180))
			T = aA - 4
			aB = *(*int32)(unsafe.Add(a, uint32(T)))
			U = aB - 1
			*(*int32)(unsafe.Add(a, uint32(T))) = U
			if U != 0 {
			} else {
				aC = *(*int32)(unsafe.Add(a, uint32(c)+180))
				V = aC - 4
				if V == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, V)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		if c == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if n == 0 {
	} else {
		u = I
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			W = n + u
			i = *(*int32)(unsafe.Add(a, uint32(W)))
			if i != 0 {
				aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
				X = aD - 1
				*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
				if X == 0 {
					v = *(*int32)(unsafe.Add(a, uint32(i)+12))
					if v != 0 {
						w = v
					} else {
						w = i
					}
					aE = *(*int32)(unsafe.Add(a, uint32(w)))
					if v != 0 {
						Y = 12
					} else {
						Y = 4
					}
					aF = *(*int32)(unsafe.Add(a, uint32(aE+Y)))
					m.StepsLeft = b - 1
					m.T0[aF].(func(*base.Module, int32))(m, w)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(W))) = 0
			} else {
			}
			Z = u + 4
			if Z != 152 {
				u = Z
				continue
			}
			break
			break
		}
		if n == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, n)
			a = m.M
			b = m.StepsLeft
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if x != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(x)))
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
		m.StepsLeft = b - 1
		m.T0[aH].(func(*base.Module, int32))(m, x)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if d == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if y != 0 {
			aI = *(*int32)(unsafe.Add(a, uint32(y)))
			aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
			m.StepsLeft = b - 1
			m.T0[aJ].(func(*base.Module, int32))(m, y)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		e = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if e == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25837860
			aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
			if aK&4 == 0 {
			} else {
				aL = *(*int32)(unsafe.Add(a, uint32(e)+40))
				aa = aL - 4
				aM = *(*int32)(unsafe.Add(a, uint32(aa)))
				ab = aM - 1
				*(*int32)(unsafe.Add(a, uint32(aa))) = ab
				if ab != 0 {
				} else {
					aN = *(*int32)(unsafe.Add(a, uint32(e)+40))
					ac = aN - 4
					if ac == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, ac)
						a = m.M
						b = m.StepsLeft
					}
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
		z = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if z != 0 {
			aO = *(*int32)(unsafe.Add(a, uint32(z)))
			aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
			m.StepsLeft = b - 1
			m.T0[aP].(func(*base.Module, int32))(m, z)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
		if d == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 25543456
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	if aQ != 2 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+312))
		if j == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(j)+8))
			ad = 0
			if base.B2i32(A == ad)|base.B2i32(A == 25542640) == ad {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			B = *(*int32)(unsafe.Add(a, uint32(j)+4))
			ae = 0
			if base.B2i32(B == ae)|base.B2i32(B == 25542640) == ae {
				m.StepsLeft = b - 1
				Fn1062(m, B)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if j == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 25837860
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if aR&4 == 0 {
	} else {
		aS = *(*int32)(unsafe.Add(a, uint32(l0)+236))
		af = aS - 4
		aT = *(*int32)(unsafe.Add(a, uint32(af)))
		ag = aT - 1
		*(*int32)(unsafe.Add(a, uint32(af))) = ag
		if ag != 0 {
		} else {
			aU = *(*int32)(unsafe.Add(a, uint32(l0)+236))
			ah = aU - 4
			if ah == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ah)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 25837860
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if aV&4 == 0 {
	} else {
		aW = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		ai = aW - 4
		aX = *(*int32)(unsafe.Add(a, uint32(ai)))
		aj = aX - 1
		*(*int32)(unsafe.Add(a, uint32(ai))) = aj
		if aj != 0 {
		} else {
			aY = *(*int32)(unsafe.Add(a, uint32(l0)+172))
			ak = aY - 4
			if ak == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ak)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 25837860
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if aZ&4 == 0 {
	} else {
		a0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		al = a0 - 4
		a1 = *(*int32)(unsafe.Add(a, uint32(al)))
		am = a1 - 1
		*(*int32)(unsafe.Add(a, uint32(al))) = am
		if am != 0 {
		} else {
			a2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
			an = a2 - 4
			if an == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, an)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25868204
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C != 0 {
		a3 = *(*int32)(unsafe.Add(a, uint32(C)))
		a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
		m.StepsLeft = b - 1
		m.T0[a4].(func(*base.Module, int32))(m, C)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if D != 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(D)))
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
		m.StepsLeft = b - 1
		m.T0[a6].(func(*base.Module, int32))(m, D)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if a7 != 2 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if k == 0 {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(k)+8))
			ao = 0
			if base.B2i32(E == ao)|base.B2i32(E == 25542640) == ao {
				m.StepsLeft = b - 1
				Fn1062(m, E)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			F = *(*int32)(unsafe.Add(a, uint32(k)+4))
			ap = 0
			if base.B2i32(F == ap)|base.B2i32(F == 25542640) == ap {
				m.StepsLeft = b - 1
				Fn1062(m, F)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a8 != 2 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if l == 0 {
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(l)+8))
			aq = 0
			if base.B2i32(G == aq)|base.B2i32(G == 25542640) == aq {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			H = *(*int32)(unsafe.Add(a, uint32(l)+4))
			ar = 0
			if base.B2i32(H == ar)|base.B2i32(H == 25542640) == ar {
				m.StepsLeft = b - 1
				Fn1062(m, H)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if l == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, l)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gk, c, gl, gm, cr, cs, gn, ct, cu, cv, cw, bS, gp, a4, cx, gq int32
	var gr, cy, gs, cz, gt, cA, gu, cB, gv, gw, gx, cC, gy, cD, gz, cE int32
	var gA, gB, a5, cF, gC, gD, cG, gE, cH, gF, cI, gG, bT, gH, gI, gJ int32
	var cJ, gK, cK, gL, cL, gM, cM, cN, n, gN, gO, bU, bV, bW, gP, bk int32
	var g, gQ, ay, bX, gR, cO, az, gS, cP, j, cQ, o, d, aA, cR, p int32
	var cS, cT, cU, cV, cW, cX, gT, G, ac, cY, cZ, c0, c1, c2, bl, c3 int32
	var c4, ad, c5, c6, c7, aB, aC, Q, x, bY, y, c8, c9, da, gU, ae int32
	var db, dc, dd, de, df, dg, af, dh, bm, a6, bZ, ag, di, dj, aD, dk int32
	var dl, dm, H, dn, do, gV, aE, dp, dq, b0, q, z, I, b1, dr, ds int32
	var a7, bn, gW, dt, du, dv, bo, R, dw, dx, S, dy, dz, dA, b2, aW int32
	var gX, gY, gZ, dB, a8, b3, g0, bp, bq, dC, dD, g1, g2, dE, ah, dF int32
	var dG, T, dH, dI, dJ, b4, aX, g3, g4, g5, dK, a9, b5, g6, br, bs int32
	var dL, dM, g7, g8, dN, dO, dP, dQ, b6, dR, ai, dS, dT, dU, aF, bt int32
	var bu, dV, dW, aY, g9, bv, h, ha, aG, b7, hb, dX, aH, hc, dY, k int32
	var dZ, r, e, aI, d0, s, d1, d2, d3, d4, d5, d6, hd, J, aj, d7 int32
	var d8, d9, ea, eb, bw, ec, ed, ak, ee, ef, eg, aJ, aK, U, A, b8 int32
	var B, eh, ei, ej, he, al, ek, el, em, en, eo, ep, am, eq, bx, ba int32
	var b9, an, er, es, aL, et, eu, ev, K, ew, ex, hf, aM, ey, ez, ca int32
	var t, C, L, cb, eA, eB, bb, by, hg, eC, eD, eE, bz, V, eF, eG int32
	var W, eH, eI, eJ, cc, aZ, hh, hi, hj, eK, bc, cd, hk, bA, bB, eL int32
	var eM, hl, hm, eN, ao, eO, eP, X, eQ, eR, eS, ce, a0, hn, ho, hp int32
	var eT, bd, cf, hq, bC, bD, eU, eV, hr, hs, eW, eX, eY, eZ, cg, e0 int32
	var ap, e1, e2, e3, aN, bE, bF, e4, e5, be, bG, ht, bH, i, hu, aO int32
	var ch, hv, e6, aP, hw, e7, l, e8, u, f, aQ, e9, v, fa, fb, fc int32
	var fd, fe, ff, hx, N, aq, fg, fh, fi, fj, fk, bI, fl, fm, ar, fn int32
	var fo, fp, aR, aS, Y, D, ci, E, fq, fr, fs, hy, as, ft, fu, fv int32
	var fw, fx, fy, at, fz, bJ, bf, cj, au, fA, fB, aT, fC, fD, fE, O int32
	var fF, fG, hz, aU, fH, fI, ck, w, F, P, cl, fJ, fK, bg, bK, hA int32
	var fL, fM, fN, bL, Z, fO, fP, aa, fQ, fR, fS, cm, a1, hB, hC, hD int32
	var fT, bh, cn, hE, bM, bN, fU, fV, hF, hG, fW, av, fX, fY, ab, fZ int32
	var f0, f1, co, a2, hH, hI, hJ, f2, bi, cp, hK, bO, bP, f3, f4, hL int32
	var hM, f5, f6, f7, f8, cq, f9, aw, ga, gb, gc, aV, bQ, bR, gd, ge int32
	var bj, gf, gg, a3, hN, gh, hO, gi, hP, gj, ax int32
	gk = m.G0
	c = gk + -64
	m.G0 = c
	gl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gl)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l2|l3 < 0 {
		ax = l2
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cr < 0 {
		goto az
	}
	cs = cr >> 5
aA:
	if cs < l2 {
		ax = l2
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ct = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if ct < 0 {
		goto aB
	}
	cu = ct >> 5
aC:
	if cu < l3 {
		ax = l2
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cv == 0 {
		ax = l2
		goto d
	}
	cw = 0
	m.StepsLeft = b - 1
	bS = Fn899(m, cv, 25896052, 25895488, cw)
	a = m.M
	b = m.StepsLeft
	if bS == cw {
		ax = l2
		goto d
	}
	if l4 != 0 {
		goto aD
	}
	gB = m.G0
	a5 = gB - 16
	m.G0 = a5
	cF = *(*int32)(unsafe.Add(a, uint32(bS)+112))
	if cF == 0 {
		goto aE
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bT
	m.StepsLeft = b - 1
	Fn9549(m, cF+752, bT, c, a5+12)
	a = m.M
	b = m.StepsLeft
	gH = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if gH <= bT {
		goto ae
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if gI&4 == 0 {
		goto C
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = gJ - 4
	gK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = gK - 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	if cK != 0 {
		goto C
	}
	gL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = gL - 4
	if cL == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
C:
	gM = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gM)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
ae:
	cM = a5
aF:
	m.G0 = cM + 16
	cN = 0
	m.StepsLeft = b - 1
	n = Fn8750(m, c, c, cN)
	a = m.M
	b = m.StepsLeft
	gN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bU = base.I32_extend16_s(gO)
	if bU < cN {
		goto aG
	}
	bV = bU >> 5
aH:
	if bV <= 0 {
		a3 = l2
		goto af
	}
	bW = l0 + 92
	gP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bk < 0 {
		goto aI
	}
	g = bk >> 5
aJ:
	if 0 < g {
		goto aK
	}
	dV = l3
aL:
	dW = dV - l3
aM:
	aY = dW
D:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bv < 0 {
		goto aN
	}
	h = bv >> 5
aO:
	if 0 < h {
		goto aP
	}
	e4 = l2
aQ:
	e5 = e4 - l2
aR:
	be = e5
E:
	if base.B2i32(aY == be)&base.B2i32(0 <= aY|be) != 0 {
		a3 = l2
		goto af
	}
	bG = l2 - bV
	ht = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bH < 0 {
		goto aS
	}
	i = bH >> 5
aT:
	if 0 < i {
		goto aU
	}
	gd = bG
aV:
	ge = gd - bG
aW:
	bj = ge
F:
	if 0 <= bj|aY {
		goto aX
	}
	gf = l2
aY:
	if aY == bj {
		goto aZ
	}
	gg = l2
a0:
	a3 = gg
af:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	if bU&4 == 0 {
		ax = a3
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gh = hN - 4
	hO = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = hO - 1
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	if gi != 0 {
		ax = a3
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gj = hP - 4
	if gj == 25542640 {
		ax = a3
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, gj)
	a = m.M
	b = m.StepsLeft
	ax = a3
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return ax
az:
	cs = gm
	goto aA
aB:
	cu = gn
	goto aC
aD:
	gp = m.G0
	a4 = gp - 16
	m.G0 = a4
	cx = *(*int32)(unsafe.Add(a, uint32(bS)+112))
	if cx == 0 {
		goto a1
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cB
	m.StepsLeft = b - 1
	Fn9549(m, cx+752, 1, c, a4+12)
	a = m.M
	b = m.StepsLeft
	gv = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if gv <= cB {
		goto ag
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if gw&4 == 0 {
		goto G
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cC = gx - 4
	gy = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = gy - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto G
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cE = gz - 4
	if cE == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
G:
	gA = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gA)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
ag:
	cM = a4
	goto aF
a1:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if gq&4 == 0 {
		goto H
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = gr - 4
	gs = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = gs - 1
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	if cz != 0 {
		goto H
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cA = gt - 4
	if cA == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
H:
	gu = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gu)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto ag
aE:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if gC&4 == 0 {
		goto I
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = gD - 4
	gE = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = gE - 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	if cH != 0 {
		goto I
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = gF - 4
	if cI == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
I:
	gG = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gG)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto ae
aG:
	bV = gN
	goto aH
aI:
	g = gP
	goto aJ
aK:
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bk&2 != 0 {
		goto a2
	}
	ay = gQ
a3:
	if bk&17 != 0 {
		goto a4
	}
	bX = ay
a5:
	gR = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+4)))
	if cO&2 != 0 {
		goto a6
	}
	az = gR
a7:
	gS = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	cP = base.I32_extend16_s(cO)
	if cP < 0 {
		goto a8
	}
	j = cP >> 5
a9:
	cQ = 1
	o = 0
	d = l3
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	if uint32(o) < uint32(g) {
		goto bb
	}
	cY = 65535
	cZ = aA
bc:
	if d < j {
		dQ = cY
		b6 = cZ
		goto ah
	}
	aY = -1
	goto D
a2:
	ay = n + 6
	goto a3
a4:
	bX = 0
	goto a5
a6:
	az = l0 + 98
	goto a7
a8:
	j = gS
	goto a9
bd:
	dV = bu
	goto aL
J:
	if bt < g {
		o = bt
		d = bu
		goto ba
	}
	goto bd
ah:
	if uint32(j) <= uint32(d) {
		aF = 65535
		goto e
	}
	dR = az + d<<1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if ai&63488 != 55296 {
		aF = ai
		goto e
	}
	if ai&1024 == 0 {
		goto be
	}
	if d <= 0 {
		aF = ai
		goto e
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(dR-2))))
	if dU&64512 != 55296 {
		aF = ai
		goto e
	}
	aF = ai + dU<<10 - 56613888
e:
	if dQ != aF {
		goto bf
	}
	bt = o + b6
	bu = d + b6
	goto J
ai:
	if dO != 0 {
		dQ = dN
		b6 = dP
		goto ah
	}
	aY = -1
	goto D
aj:
	c3 = 0
	if c2 == c3 {
		goto ak
	}
	if uint32(j) <= uint32(d) {
		aB = 65535
		goto f
	}
	c4 = az + d<<1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	if ad&63488 != 55296 {
		aB = ad
		goto f
	}
	if ad&1024 == 0 {
		goto bg
	}
	if d <= 0 {
		aB = ad
		goto f
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c4-2))))
	if c7&64512 != 55296 {
		aB = ad
		goto f
	}
	aB = ad + c7<<10 - 56613888
f:
	if c1 != aB {
		goto ak
	}
	aC = d + bl
	Q = 1
	x = o + bl
	if g == x {
		goto bh
	}
	if uint32(g) <= uint32(x) {
		goto bi
	}
	bY = ay + x<<1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if y&63488 == 55296 {
		goto bj
	}
	if 255 < uint32(y) {
		ae = y
		goto g
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[68]))))
	if gU&4 != 0 {
		db = y
		goto al
	}
	q = x
	z = aC
	I = Q
a:
	b1 = bX + q<<1
	dr = g - q
	if dr <= 0 {
		bo = b1
		goto K
	}
	ds = g + cQ - q
	a7 = b1
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if uint32(bn) <= 255 {
		goto bl
	}
	dt = 65535
	if base.B2i32(uint32((bn-8234)&dt) < 65508)|base.B2i32(uint32((bn-8208)&dt) < 24) != 0 {
		bo = a7
		goto K
	}
bm:
	du = 1
	dv = ds - du
	if du < dv {
		ds = dv
		a7 = a7 + 2
		goto bk
	}
	bo = b1 + dr<<1
K:
	R = z
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R < j {
		goto bo
	}
bp:
	dE = -1
	if (I^dE)&base.B2i32(R == z) != 0 {
		dW = dE
		goto aM
	}
	ah = (bo - bX) >> 1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= ah {
		bt = ah
		bu = R
		goto J
	}
	dF = 0
	if uint32(g) <= uint32(ah) {
		a9 = 65535
		b5 = dF
		goto L
	}
	dG = ay + ah<<1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	if T&63488 == 55296 {
		goto br
	}
	if 55295 < uint32(T) {
		goto w
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(T)>>4)&4094)+uint32(_consts[69]))))
	br = T
	bs = T&31 + g5<<2
M:
	if uint32(br) < 65536 {
		goto bs
	}
	dL = 2
bt:
	dM = 1
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<(uint(dM)%32))+uint32(_consts[69]))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7<<2)+uint32(_consts[70]))))
	if g8&dM != 0 {
		ah = dL + ah
		goto bq
	}
	bt = ah
	bu = R
	goto J
bu:
	c0 = base.B2i32(d < j)
	if uint32(G-8208) < 24 {
		dN = G
		dO = c0
		dP = ac
		goto ai
	}
	c1 = G
	c2 = c0
	bl = ac
	goto aj
bb:
	cR = ay + o<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	if p&63488 == 55296 {
		goto bv
	}
	if 255 < uint32(p) {
		G = p
		ac = aA
		goto h
	}
	cX = base.B2i32(d < j)
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[68]))))
	if gT&4 != 0 {
		c1 = p
		c2 = cX
		bl = aA
		goto aj
	}
	dN = p
	dO = cX
	dP = aA
	goto ai
h:
	if uint32(G-8206) < 28 {
		goto bu
	}
	cY = G
	cZ = ac
	goto bc
bv:
	if p&1024 == 0 {
		goto bw
	}
	if o <= 0 {
		G = p
		ac = aA
		goto h
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(cR-2))))
	if cU&64512 != 55296 {
		G = p
		ac = aA
		goto h
	}
	cV = p + cU<<10 - 56613888
	if uint32(cV) < 65536 {
		goto bx
	}
	cW = 2
by:
	G = cV
	ac = cW
	goto h
bw:
	cS = o + 1
	if cS == g {
		G = p
		ac = aA
		goto h
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(ay+cS<<1))))
	if cT&64512 != 56320 {
		G = p
		ac = aA
		goto h
	}
	G = p<<10 + cT - 56613888
	ac = 2
	goto h
bx:
	cW = 1
	goto by
ak:
	q = o
	z = d
	I = c3
	goto a
bg:
	c5 = d + 1
	if c5 == j {
		aB = ad
		goto f
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(az+c5<<1))))
	if c6&64512 != 56320 {
		aB = ad
		goto f
	}
	aB = ad<<10 + c6 - 56613888
	goto f
bh:
	q = g
	z = aC
	I = Q
	goto a
bi:
	q = x
	z = aC
	I = Q
	goto a
al:
	if j <= aC {
		goto bz
	}
	dc = x + 1
	if uint32(dc) < uint32(g) {
		goto bA
	}
	dd = dc
bB:
	de = 1
	df = g - o
	dg = x
	af = bl
	dh = db
	bm = bY
	a6 = az + 2 + aC<<(uint(de)%32)
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = d + af
	if uint32(j) <= uint32(bZ) {
		aD = 65535
		goto i
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(a6-2))))
	if ag&63488 != 55296 {
		aD = ag
		goto i
	}
	if ag&1024 == 0 {
		goto bD
	}
	if bZ <= 0 {
		aD = ag
		goto i
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(a6-4))))
	if dj&64512 != 55296 {
		aD = ag
		goto i
	}
	aD = ag + dj<<10 - 56613888
i:
	if dh == aD {
		goto bE
	}
	q = o + af
	z = bZ
	I = Q
	goto a
g:
	if uint32(ae-8234) < 4294967268 {
		goto bF
	}
	if 24 <= uint32(ae-8208) {
		db = ae
		goto al
	}
	q = x
	z = aC
	I = Q
	goto a
bj:
	if y&1024 == 0 {
		goto bG
	}
	if x <= 0 {
		ae = y
		goto g
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bY-2))))
	if da&64512 != 55296 {
		ae = y
		goto g
	}
	ae = y + da<<10 - 56613888
	goto g
bG:
	c8 = x + 1
	if c8 == g {
		ae = y
		goto g
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+c8<<1))))
	if c9&64512 != 56320 {
		ae = y
		goto g
	}
	ae = y<<10 + c9 - 56613888
	goto g
bF:
	q = x
	z = aC
	I = Q
	goto a
bz:
	q = x
	z = aC
	I = Q
	goto a
bA:
	dd = g
	goto bB
N:
	q = b0
	z = d + af + 1
	I = Q
	goto a
bH:
	b0 = dk + 1
	goto N
bI:
	q = o + j - d
	z = j
	I = Q
	goto a
bD:
	if af == j-cQ-d {
		aD = ag
		goto i
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if di&64512 != 56320 {
		aD = ag
		goto i
	}
	aD = ag<<10 + di - 56613888
	goto i
am:
	dq = af + 1
	if d+dq < j {
		dg = dl
		af = dq
		dh = dp
		bm = dm
		a6 = a6 + 2
		goto bC
	}
	goto bI
t:
	if base.B2i32(uint32(aE-8234) < 4294967268)|base.B2i32(uint32(aE-8208) <= 23) != 0 {
		goto bH
	}
	dp = aE
	goto am
bE:
	if af == df-de {
		goto bJ
	}
	dk = o + af
	if uint32(g) <= uint32(dk+1) {
		b0 = dd
		goto N
	}
	dl = dg + 1
	dm = bm + 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(dm))))
	if H&63488 == 55296 {
		goto bK
	}
	if 255 < uint32(H) {
		aE = H
		goto t
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[68]))))
	if gV&4 != 0 {
		dp = H
		goto am
	}
	b0 = dl
	goto N
bJ:
	q = g
	z = d + g - o
	I = Q
	goto a
bK:
	if H&1024 == 0 {
		goto bL
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if do&64512 != 55296 {
		aE = H
		goto t
	}
	aE = H + do<<10 - 56613888
	goto t
bL:
	if af == df-2 {
		aE = H
		goto t
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bm+4))))
	if dn&64512 != 56320 {
		aE = H
		goto t
	}
	aE = H<<10 + dn - 56613888
	goto t
bl:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[68]))))
	if gW&4 != 0 {
		goto bm
	}
	bo = a7
	goto K
bo:
	dw = 0
	if uint32(j) <= uint32(R) {
		a8 = 65535
		b3 = dw
		goto O
	}
	dx = az + R<<1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	if S&63488 == 55296 {
		goto bM
	}
	if 55295 < uint32(S) {
		goto x
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(S)>>4)&4094)+uint32(_consts[69]))))
	bp = S
	bq = S&31 + gZ<<2
P:
	if uint32(bp) < 65536 {
		goto bN
	}
	dC = 2
bO:
	dD = 1
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<(uint(dD)%32))+uint32(_consts[69]))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1<<2)+uint32(_consts[70]))))
	if g2&dD != 0 {
		R = dC + R
		goto bn
	}
	goto bp
O:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a8)>>4)&268435454+b3<<1)+uint32(_consts[69]))))
	bp = a8
	bq = a8&31 + g0<<2
	goto P
x:
	if uint32(S) < 56320 {
		goto bP
	}
	dB = 0
bQ:
	a8 = S
	b3 = dB
	goto O
bM:
	if S&1024 == 0 {
		goto bR
	}
	if R <= 0 {
		goto x
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dx-2))))
	if dA&64512 != 55296 {
		goto x
	}
	b2 = S + dA<<10 - 56613888
	if uint32(b2) < 65536 {
		a8 = b2
		b3 = dw
		goto O
	}
	aW = b2
bS:
	if 1114111 < uint32(aW) {
		bp = aW
		bq = 6052
		goto P
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aW)>>10)&4194302)+uint32(_consts[71]))))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aW)>>4)&126+gX<<1)+uint32(_consts[69]))))
	bp = aW
	bq = aW&31 + gY<<2
	goto P
bR:
	dy = R + 1
	if dy == j {
		goto x
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(az+dy<<1))))
	if dz&64512 != 56320 {
		goto x
	}
	aW = S<<10 + dz - 56613888
	goto bS
bP:
	dB = 320
	goto bQ
bN:
	dC = 1
	goto bO
L:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a9)>>4)&268435454+b5<<1)+uint32(_consts[69]))))
	br = a9
	bs = a9&31 + g6<<2
	goto M
w:
	if uint32(T) < 56320 {
		goto bT
	}
	dK = 0
bU:
	a9 = T
	b5 = dK
	goto L
br:
	if T&1024 == 0 {
		goto bV
	}
	if ah <= 0 {
		goto w
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(dG-2))))
	if dJ&64512 != 55296 {
		goto w
	}
	b4 = T + dJ<<10 - 56613888
	if uint32(b4) < 65536 {
		a9 = b4
		b5 = dF
		goto L
	}
	aX = b4
bW:
	if 1114111 < uint32(aX) {
		br = aX
		bs = 6052
		goto M
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aX)>>10)&4194302)+uint32(_consts[71]))))
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aX)>>4)&126+g3<<1)+uint32(_consts[69]))))
	br = aX
	bs = aX&31 + g4<<2
	goto M
bV:
	dH = ah + 1
	if dH == g {
		goto w
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ay+dH<<1))))
	if dI&64512 != 56320 {
		goto w
	}
	aX = T<<10 + dI - 56613888
	goto bW
bT:
	dK = 320
	goto bU
bs:
	dL = 1
	goto bt
be:
	dS = d + 1
	if dS == j {
		aF = ai
		goto e
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(az+dS<<1))))
	if dT&64512 != 56320 {
		aF = ai
		goto e
	}
	aF = ai<<10 + dT - 56613888
	goto e
bf:
	aY = -1
	goto D
aN:
	h = g9
	goto aO
aP:
	ha = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bv&2 != 0 {
		goto bX
	}
	aG = ha
bY:
	if bv&17 != 0 {
		goto bZ
	}
	b7 = aG
b0:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if dX&2 != 0 {
		goto b1
	}
	aH = hb
b2:
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dY = base.I32_extend16_s(dX)
	if dY < 0 {
		goto b3
	}
	k = dY >> 5
b4:
	dZ = 1
	r = 0
	e = l2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 1
	if uint32(r) < uint32(h) {
		goto b6
	}
	d7 = 65535
	d8 = aI
b7:
	if e < k {
		eZ = d7
		cg = d8
		goto an
	}
	be = -1
	goto E
bX:
	aG = n + 6
	goto bY
bZ:
	b7 = 0
	goto b0
b1:
	aH = l1 + 6
	goto b2
b3:
	k = hc
	goto b4
b8:
	e4 = bF
	goto aQ
Q:
	if bE < h {
		r = bE
		e = bF
		goto b5
	}
	goto b8
an:
	if uint32(k) <= uint32(e) {
		aN = 65535
		goto j
	}
	e0 = aH + e<<1
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	if ap&63488 != 55296 {
		aN = ap
		goto j
	}
	if ap&1024 == 0 {
		goto b9
	}
	if e <= 0 {
		aN = ap
		goto j
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e0-2))))
	if e3&64512 != 55296 {
		aN = ap
		goto j
	}
	aN = ap + e3<<10 - 56613888
j:
	if eZ != aN {
		goto ca
	}
	bE = r + cg
	bF = e + cg
	goto Q
ao:
	if eX != 0 {
		eZ = eW
		cg = eY
		goto an
	}
	be = -1
	goto E
ap:
	ec = 0
	if eb == ec {
		goto aq
	}
	if uint32(k) <= uint32(e) {
		aJ = 65535
		goto k
	}
	ed = aH + e<<1
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	if ak&63488 != 55296 {
		aJ = ak
		goto k
	}
	if ak&1024 == 0 {
		goto cb
	}
	if e <= 0 {
		aJ = ak
		goto k
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ed-2))))
	if eg&64512 != 55296 {
		aJ = ak
		goto k
	}
	aJ = ak + eg<<10 - 56613888
k:
	if ea != aJ {
		goto aq
	}
	aK = e + bw
	U = 1
	A = r + bw
	if h == A {
		goto cc
	}
	if uint32(h) <= uint32(A) {
		goto cd
	}
	b8 = aG + A<<1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	if B&63488 == 55296 {
		goto ce
	}
	if 255 < uint32(B) {
		al = B
		goto l
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[68]))))
	if he&4 != 0 {
		ek = B
		goto ar
	}
	t = A
	C = aK
	L = U
b:
	cb = b7 + t<<1
	eA = h - t
	if eA <= 0 {
		bz = cb
		goto R
	}
	eB = h + dZ - t
	bb = cb
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if uint32(by) <= 255 {
		goto cg
	}
	eC = 65535
	if base.B2i32(uint32((by-8234)&eC) < 65508)|base.B2i32(uint32((by-8208)&eC) < 24) != 0 {
		bz = bb
		goto R
	}
ch:
	eD = 1
	eE = eB - eD
	if eD < eE {
		eB = eE
		bb = bb + 2
		goto cf
	}
	bz = cb + eA<<1
R:
	V = C
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V < k {
		goto cj
	}
ck:
	eN = -1
	if (L^eN)&base.B2i32(V == C) != 0 {
		e5 = eN
		goto aR
	}
	ao = (bz - b7) >> 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h <= ao {
		bE = ao
		bF = V
		goto Q
	}
	eO = 0
	if uint32(h) <= uint32(ao) {
		bd = 65535
		cf = eO
		goto S
	}
	eP = aG + ao<<1
	X = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
	if X&63488 == 55296 {
		goto cm
	}
	if 55295 < uint32(X) {
		goto y
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(X)>>4)&4094)+uint32(_consts[69]))))
	bC = X
	bD = X&31 + hp<<2
T:
	if uint32(bC) < 65536 {
		goto cn
	}
	eU = 2
co:
	eV = 1
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<(uint(eV)%32))+uint32(_consts[69]))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[70]))))
	if hs&eV != 0 {
		ao = eU + ao
		goto cl
	}
	bE = ao
	bF = V
	goto Q
cp:
	d9 = base.B2i32(e < k)
	if uint32(J-8208) < 24 {
		eW = J
		eX = d9
		eY = aj
		goto ao
	}
	ea = J
	eb = d9
	bw = aj
	goto ap
b6:
	d0 = aG + r<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d0))))
	if s&63488 == 55296 {
		goto cq
	}
	if 255 < uint32(s) {
		J = s
		aj = aI
		goto m
	}
	d6 = base.B2i32(e < k)
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[68]))))
	if hd&4 != 0 {
		ea = s
		eb = d6
		bw = aI
		goto ap
	}
	eW = s
	eX = d6
	eY = aI
	goto ao
m:
	if uint32(J-8206) < 28 {
		goto cp
	}
	d7 = J
	d8 = aj
	goto b7
cq:
	if s&1024 == 0 {
		goto cr
	}
	if r <= 0 {
		J = s
		aj = aI
		goto m
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d0-2))))
	if d3&64512 != 55296 {
		J = s
		aj = aI
		goto m
	}
	d4 = s + d3<<10 - 56613888
	if uint32(d4) < 65536 {
		goto cs
	}
	d5 = 2
ct:
	J = d4
	aj = d5
	goto m
cr:
	d1 = r + 1
	if d1 == h {
		J = s
		aj = aI
		goto m
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(aG+d1<<1))))
	if d2&64512 != 56320 {
		J = s
		aj = aI
		goto m
	}
	J = s<<10 + d2 - 56613888
	aj = 2
	goto m
cs:
	d5 = 1
	goto ct
aq:
	t = r
	C = e
	L = ec
	goto b
cb:
	ee = e + 1
	if ee == k {
		aJ = ak
		goto k
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aH+ee<<1))))
	if ef&64512 != 56320 {
		aJ = ak
		goto k
	}
	aJ = ak<<10 + ef - 56613888
	goto k
cc:
	t = h
	C = aK
	L = U
	goto b
cd:
	t = A
	C = aK
	L = U
	goto b
ar:
	if k <= aK {
		goto cu
	}
	el = A + 1
	if uint32(el) < uint32(h) {
		goto cv
	}
	em = el
cw:
	en = 1
	eo = h - r
	ep = A
	am = bw
	eq = ek
	bx = b8
	ba = aH + 2 + aK<<(uint(en)%32)
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = e + am
	if uint32(k) <= uint32(b9) {
		aL = 65535
		goto n
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(ba-2))))
	if an&63488 != 55296 {
		aL = an
		goto n
	}
	if an&1024 == 0 {
		goto cy
	}
	if b9 <= 0 {
		aL = an
		goto n
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(ba-4))))
	if es&64512 != 55296 {
		aL = an
		goto n
	}
	aL = an + es<<10 - 56613888
n:
	if eq == aL {
		goto cz
	}
	t = r + am
	C = b9
	L = U
	goto b
l:
	if uint32(al-8234) < 4294967268 {
		goto cA
	}
	if 24 <= uint32(al-8208) {
		ek = al
		goto ar
	}
	t = A
	C = aK
	L = U
	goto b
ce:
	if B&1024 == 0 {
		goto cB
	}
	if A <= 0 {
		al = B
		goto l
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(b8-2))))
	if ej&64512 != 55296 {
		al = B
		goto l
	}
	al = B + ej<<10 - 56613888
	goto l
cB:
	eh = A + 1
	if eh == h {
		al = B
		goto l
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aG+eh<<1))))
	if ei&64512 != 56320 {
		al = B
		goto l
	}
	al = B<<10 + ei - 56613888
	goto l
cA:
	t = A
	C = aK
	L = U
	goto b
cu:
	t = A
	C = aK
	L = U
	goto b
cv:
	em = h
	goto cw
U:
	t = ca
	C = e + am + 1
	L = U
	goto b
cC:
	ca = et + 1
	goto U
cD:
	t = r + k - e
	C = k
	L = U
	goto b
cy:
	if am == k-dZ-e {
		aL = an
		goto n
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if er&64512 != 56320 {
		aL = an
		goto n
	}
	aL = an<<10 + er - 56613888
	goto n
as:
	ez = am + 1
	if e+ez < k {
		ep = eu
		am = ez
		eq = ey
		bx = ev
		ba = ba + 2
		goto cx
	}
	goto cD
u:
	if base.B2i32(uint32(aM-8234) < 4294967268)|base.B2i32(uint32(aM-8208) <= 23) != 0 {
		goto cC
	}
	ey = aM
	goto as
cz:
	if am == eo-en {
		goto cE
	}
	et = r + am
	if uint32(h) <= uint32(et+1) {
		ca = em
		goto U
	}
	eu = ep + 1
	ev = bx + 2
	K = int32(*(*uint16)(unsafe.Add(a, uint32(ev))))
	if K&63488 == 55296 {
		goto cF
	}
	if 255 < uint32(K) {
		aM = K
		goto u
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[68]))))
	if hf&4 != 0 {
		ey = K
		goto as
	}
	ca = eu
	goto U
cE:
	t = h
	C = e + h - r
	L = U
	goto b
cF:
	if K&1024 == 0 {
		goto cG
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if ex&64512 != 55296 {
		aM = K
		goto u
	}
	aM = K + ex<<10 - 56613888
	goto u
cG:
	if am == eo-2 {
		aM = K
		goto u
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(bx+4))))
	if ew&64512 != 56320 {
		aM = K
		goto u
	}
	aM = K<<10 + ew - 56613888
	goto u
cg:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[68]))))
	if hg&4 != 0 {
		goto ch
	}
	bz = bb
	goto R
cj:
	eF = 0
	if uint32(k) <= uint32(V) {
		bc = 65535
		cd = eF
		goto V
	}
	eG = aH + V<<1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if W&63488 == 55296 {
		goto cH
	}
	if 55295 < uint32(W) {
		goto z
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(W)>>4)&4094)+uint32(_consts[69]))))
	bA = W
	bB = W&31 + hj<<2
W:
	if uint32(bA) < 65536 {
		goto cI
	}
	eL = 2
cJ:
	eM = 1
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<(uint(eM)%32))+uint32(_consts[69]))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl<<2)+uint32(_consts[70]))))
	if hm&eM != 0 {
		V = eL + V
		goto ci
	}
	goto ck
V:
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bc)>>4)&268435454+cd<<1)+uint32(_consts[69]))))
	bA = bc
	bB = bc&31 + hk<<2
	goto W
z:
	if uint32(W) < 56320 {
		goto cK
	}
	eK = 0
cL:
	bc = W
	cd = eK
	goto V
cH:
	if W&1024 == 0 {
		goto cM
	}
	if V <= 0 {
		goto z
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(eG-2))))
	if eJ&64512 != 55296 {
		goto z
	}
	cc = W + eJ<<10 - 56613888
	if uint32(cc) < 65536 {
		bc = cc
		cd = eF
		goto V
	}
	aZ = cc
cN:
	if 1114111 < uint32(aZ) {
		bA = aZ
		bB = 6052
		goto W
	}
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aZ)>>10)&4194302)+uint32(_consts[71]))))
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aZ)>>4)&126+hh<<1)+uint32(_consts[69]))))
	bA = aZ
	bB = aZ&31 + hi<<2
	goto W
cM:
	eH = V + 1
	if eH == k {
		goto z
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aH+eH<<1))))
	if eI&64512 != 56320 {
		goto z
	}
	aZ = W<<10 + eI - 56613888
	goto cN
cK:
	eK = 320
	goto cL
cI:
	eL = 1
	goto cJ
S:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bd)>>4)&268435454+cf<<1)+uint32(_consts[69]))))
	bC = bd
	bD = bd&31 + hq<<2
	goto T
y:
	if uint32(X) < 56320 {
		goto cO
	}
	eT = 0
cP:
	bd = X
	cf = eT
	goto S
cm:
	if X&1024 == 0 {
		goto cQ
	}
	if ao <= 0 {
		goto y
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(eP-2))))
	if eS&64512 != 55296 {
		goto y
	}
	ce = X + eS<<10 - 56613888
	if uint32(ce) < 65536 {
		bd = ce
		cf = eO
		goto S
	}
	a0 = ce
cR:
	if 1114111 < uint32(a0) {
		bC = a0
		bD = 6052
		goto T
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a0)>>10)&4194302)+uint32(_consts[71]))))
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a0)>>4)&126+hn<<1)+uint32(_consts[69]))))
	bC = a0
	bD = a0&31 + ho<<2
	goto T
cQ:
	eQ = ao + 1
	if eQ == h {
		goto y
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(aG+eQ<<1))))
	if eR&64512 != 56320 {
		goto y
	}
	a0 = X<<10 + eR - 56613888
	goto cR
cO:
	eT = 320
	goto cP
cn:
	eU = 1
	goto co
b9:
	e1 = e + 1
	if e1 == k {
		aN = ap
		goto j
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(aH+e1<<1))))
	if e2&64512 != 56320 {
		aN = ap
		goto j
	}
	aN = ap<<10 + e2 - 56613888
	goto j
ca:
	be = -1
	goto E
aS:
	i = ht
	goto aT
aU:
	hu = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bH&2 != 0 {
		goto cS
	}
	aO = hu
cT:
	if bH&17 != 0 {
		goto cU
	}
	ch = aO
cV:
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if e6&2 != 0 {
		goto cW
	}
	aP = hv
cX:
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e7 = base.I32_extend16_s(e6)
	if e7 < 0 {
		goto cY
	}
	l = e7 >> 5
cZ:
	e8 = 1
	u = 0
	f = bG
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 1
	if uint32(u) < uint32(i) {
		goto c1
	}
	fg = 65535
	fh = aQ
c2:
	if f < l {
		f8 = fg
		cq = fh
		goto at
	}
	bj = -1
	goto F
cS:
	aO = n + 6
	goto cT
cU:
	ch = 0
	goto cV
cW:
	aP = l1 + 6
	goto cX
cY:
	l = hw
	goto cZ
c3:
	gd = bR
	goto aV
X:
	if bQ < i {
		u = bQ
		f = bR
		goto c0
	}
	goto c3
at:
	if uint32(l) <= uint32(f) {
		aV = 65535
		goto o
	}
	f9 = aP + f<<1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(f9))))
	if aw&63488 != 55296 {
		aV = aw
		goto o
	}
	if aw&1024 == 0 {
		goto c4
	}
	if f <= 0 {
		aV = aw
		goto o
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(f9-2))))
	if gc&64512 != 55296 {
		aV = aw
		goto o
	}
	aV = aw + gc<<10 - 56613888
o:
	if f8 != aV {
		goto c5
	}
	bQ = u + cq
	bR = f + cq
	goto X
au:
	if f6 != 0 {
		f8 = f5
		cq = f7
		goto at
	}
	bj = -1
	goto F
av:
	fl = 0
	if fk == fl {
		goto aw
	}
	if uint32(l) <= uint32(f) {
		aR = 65535
		goto p
	}
	fm = aP + f<<1
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	if ar&63488 != 55296 {
		aR = ar
		goto p
	}
	if ar&1024 == 0 {
		goto c6
	}
	if f <= 0 {
		aR = ar
		goto p
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(fm-2))))
	if fp&64512 != 55296 {
		aR = ar
		goto p
	}
	aR = ar + fp<<10 - 56613888
p:
	if fj != aR {
		goto aw
	}
	aS = f + bI
	Y = 1
	D = u + bI
	if i == D {
		goto c7
	}
	if uint32(i) <= uint32(D) {
		goto c8
	}
	ci = aO + D<<1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if E&63488 == 55296 {
		goto c9
	}
	if 255 < uint32(E) {
		as = E
		goto q
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[68]))))
	if hy&4 != 0 {
		ft = E
		goto ax
	}
	w = D
	F = aS
	P = Y
c:
	cl = ch + w<<1
	fJ = i - w
	if fJ <= 0 {
		bL = cl
		goto Y
	}
	fK = i + e8 - w
	bg = cl
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if uint32(bK) <= 255 {
		goto db
	}
	fL = 65535
	if base.B2i32(uint32((bK-8234)&fL) < 65508)|base.B2i32(uint32((bK-8208)&fL) < 24) != 0 {
		bL = bg
		goto Y
	}
dc:
	fM = 1
	fN = fK - fM
	if fM < fN {
		fK = fN
		bg = bg + 2
		goto da
	}
	bL = cl + fJ<<1
Y:
	Z = F
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z < l {
		goto de
	}
df:
	fW = -1
	if (P^fW)&base.B2i32(Z == F) != 0 {
		ge = fW
		goto aW
	}
	av = (bL - ch) >> 1
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i <= av {
		bQ = av
		bR = Z
		goto X
	}
	fX = 0
	if uint32(i) <= uint32(av) {
		bi = 65535
		cp = fX
		goto Z
	}
	fY = aO + av<<1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	if ab&63488 == 55296 {
		goto dh
	}
	if 55295 < uint32(ab) {
		goto A
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ab)>>4)&4094)+uint32(_consts[69]))))
	bO = ab
	bP = ab&31 + hJ<<2
aa:
	if uint32(bO) < 65536 {
		goto di
	}
	f3 = 2
dj:
	f4 = 1
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<(uint(f4)%32))+uint32(_consts[69]))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL<<2)+uint32(_consts[70]))))
	if hM&f4 != 0 {
		av = f3 + av
		goto dg
	}
	bQ = av
	bR = Z
	goto X
dk:
	fi = base.B2i32(f < l)
	if uint32(N-8208) < 24 {
		f5 = N
		f6 = fi
		f7 = aq
		goto au
	}
	fj = N
	fk = fi
	bI = aq
	goto av
c1:
	e9 = aO + u<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	if v&63488 == 55296 {
		goto dl
	}
	if 255 < uint32(v) {
		N = v
		aq = aQ
		goto r
	}
	ff = base.B2i32(f < l)
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[68]))))
	if hx&4 != 0 {
		fj = v
		fk = ff
		bI = aQ
		goto av
	}
	f5 = v
	f6 = ff
	f7 = aQ
	goto au
r:
	if uint32(N-8206) < 28 {
		goto dk
	}
	fg = N
	fh = aq
	goto c2
dl:
	if v&1024 == 0 {
		goto dm
	}
	if u <= 0 {
		N = v
		aq = aQ
		goto r
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(e9-2))))
	if fc&64512 != 55296 {
		N = v
		aq = aQ
		goto r
	}
	fd = v + fc<<10 - 56613888
	if uint32(fd) < 65536 {
		goto dn
	}
	fe = 2
do:
	N = fd
	aq = fe
	goto r
dm:
	fa = u + 1
	if fa == i {
		N = v
		aq = aQ
		goto r
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(aO+fa<<1))))
	if fb&64512 != 56320 {
		N = v
		aq = aQ
		goto r
	}
	N = v<<10 + fb - 56613888
	aq = 2
	goto r
dn:
	fe = 1
	goto do
aw:
	w = u
	F = f
	P = fl
	goto c
c6:
	fn = f + 1
	if fn == l {
		aR = ar
		goto p
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(aP+fn<<1))))
	if fo&64512 != 56320 {
		aR = ar
		goto p
	}
	aR = ar<<10 + fo - 56613888
	goto p
c7:
	w = i
	F = aS
	P = Y
	goto c
c8:
	w = D
	F = aS
	P = Y
	goto c
ax:
	if l <= aS {
		goto dp
	}
	fu = D + 1
	if uint32(fu) < uint32(i) {
		goto dq
	}
	fv = fu
dr:
	fw = 1
	fx = i - u
	fy = D
	at = bI
	fz = ft
	bJ = ci
	bf = aP + 2 + aS<<(uint(fw)%32)
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = f + at
	if uint32(l) <= uint32(cj) {
		aT = 65535
		goto s
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bf-2))))
	if au&63488 != 55296 {
		aT = au
		goto s
	}
	if au&1024 == 0 {
		goto dt
	}
	if cj <= 0 {
		aT = au
		goto s
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(bf-4))))
	if fB&64512 != 55296 {
		aT = au
		goto s
	}
	aT = au + fB<<10 - 56613888
s:
	if fz == aT {
		goto du
	}
	w = u + at
	F = cj
	P = Y
	goto c
q:
	if uint32(as-8234) < 4294967268 {
		goto dv
	}
	if 24 <= uint32(as-8208) {
		ft = as
		goto ax
	}
	w = D
	F = aS
	P = Y
	goto c
c9:
	if E&1024 == 0 {
		goto dw
	}
	if D <= 0 {
		as = E
		goto q
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(ci-2))))
	if fs&64512 != 55296 {
		as = E
		goto q
	}
	as = E + fs<<10 - 56613888
	goto q
dw:
	fq = D + 1
	if fq == i {
		as = E
		goto q
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(aO+fq<<1))))
	if fr&64512 != 56320 {
		as = E
		goto q
	}
	as = E<<10 + fr - 56613888
	goto q
dv:
	w = D
	F = aS
	P = Y
	goto c
dp:
	w = D
	F = aS
	P = Y
	goto c
dq:
	fv = i
	goto dr
ab:
	w = ck
	F = f + at + 1
	P = Y
	goto c
dx:
	ck = fC + 1
	goto ab
dy:
	w = u + l - f
	F = l
	P = Y
	goto c
dt:
	if at == l-e8-f {
		aT = au
		goto s
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if fA&64512 != 56320 {
		aT = au
		goto s
	}
	aT = au<<10 + fA - 56613888
	goto s
ay:
	fI = at + 1
	if f+fI < l {
		fy = fD
		at = fI
		fz = fH
		bJ = fE
		bf = bf + 2
		goto ds
	}
	goto dy
v:
	if base.B2i32(uint32(aU-8234) < 4294967268)|base.B2i32(uint32(aU-8208) <= 23) != 0 {
		goto dx
	}
	fH = aU
	goto ay
du:
	if at == fx-fw {
		goto dz
	}
	fC = u + at
	if uint32(i) <= uint32(fC+1) {
		ck = fv
		goto ab
	}
	fD = fy + 1
	fE = bJ + 2
	O = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	if O&63488 == 55296 {
		goto dA
	}
	if 255 < uint32(O) {
		aU = O
		goto v
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[68]))))
	if hz&4 != 0 {
		fH = O
		goto ay
	}
	ck = fD
	goto ab
dz:
	w = i
	F = f + i - u
	P = Y
	goto c
dA:
	if O&1024 == 0 {
		goto dB
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if fG&64512 != 55296 {
		aU = O
		goto v
	}
	aU = O + fG<<10 - 56613888
	goto v
dB:
	if at == fx-2 {
		aU = O
		goto v
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+4))))
	if fF&64512 != 56320 {
		aU = O
		goto v
	}
	aU = O<<10 + fF - 56613888
	goto v
db:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[68]))))
	if hA&4 != 0 {
		goto dc
	}
	bL = bg
	goto Y
de:
	fO = 0
	if uint32(l) <= uint32(Z) {
		bh = 65535
		cn = fO
		goto ac
	}
	fP = aP + Z<<1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if aa&63488 == 55296 {
		goto dC
	}
	if 55295 < uint32(aa) {
		goto B
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aa)>>4)&4094)+uint32(_consts[69]))))
	bM = aa
	bN = aa&31 + hD<<2
ad:
	if uint32(bM) < 65536 {
		goto dD
	}
	fU = 2
dE:
	fV = 1
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<(uint(fV)%32))+uint32(_consts[69]))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF<<2)+uint32(_consts[70]))))
	if hG&fV != 0 {
		Z = fU + Z
		goto dd
	}
	goto df
ac:
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bh)>>4)&268435454+cn<<1)+uint32(_consts[69]))))
	bM = bh
	bN = bh&31 + hE<<2
	goto ad
B:
	if uint32(aa) < 56320 {
		goto dF
	}
	fT = 0
dG:
	bh = aa
	cn = fT
	goto ac
dC:
	if aa&1024 == 0 {
		goto dH
	}
	if Z <= 0 {
		goto B
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(fP-2))))
	if fS&64512 != 55296 {
		goto B
	}
	cm = aa + fS<<10 - 56613888
	if uint32(cm) < 65536 {
		bh = cm
		cn = fO
		goto ac
	}
	a1 = cm
dI:
	if 1114111 < uint32(a1) {
		bM = a1
		bN = 6052
		goto ad
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a1)>>10)&4194302)+uint32(_consts[71]))))
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a1)>>4)&126+hB<<1)+uint32(_consts[69]))))
	bM = a1
	bN = a1&31 + hC<<2
	goto ad
dH:
	fQ = Z + 1
	if fQ == l {
		goto B
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(aP+fQ<<1))))
	if fR&64512 != 56320 {
		goto B
	}
	a1 = aa<<10 + fR - 56613888
	goto dI
dF:
	fT = 320
	goto dG
dD:
	fU = 1
	goto dE
Z:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bi)>>4)&268435454+cp<<1)+uint32(_consts[69]))))
	bO = bi
	bP = bi&31 + hK<<2
	goto aa
A:
	if uint32(ab) < 56320 {
		goto dJ
	}
	f2 = 0
dK:
	bi = ab
	cp = f2
	goto Z
dh:
	if ab&1024 == 0 {
		goto dL
	}
	if av <= 0 {
		goto A
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(fY-2))))
	if f1&64512 != 55296 {
		goto A
	}
	co = ab + f1<<10 - 56613888
	if uint32(co) < 65536 {
		bi = co
		cp = fX
		goto Z
	}
	a2 = co
dM:
	if 1114111 < uint32(a2) {
		bO = a2
		bP = 6052
		goto aa
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a2)>>10)&4194302)+uint32(_consts[71]))))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(a2)>>4)&126+hH<<1)+uint32(_consts[69]))))
	bO = a2
	bP = a2&31 + hI<<2
	goto aa
dL:
	fZ = av + 1
	if fZ == i {
		goto A
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(aO+fZ<<1))))
	if f0&64512 != 56320 {
		goto A
	}
	a2 = ab<<10 + f0 - 56613888
	goto dM
dJ:
	f2 = 320
	goto dK
di:
	f3 = 1
	goto dj
c4:
	ga = f + 1
	if ga == l {
		aV = aw
		goto o
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(aP+ga<<1))))
	if gb&64512 != 56320 {
		aV = aw
		goto o
	}
	aV = aw<<10 + gb - 56613888
	goto o
c5:
	bj = -1
	goto F
aX:
	gf = bG
	goto aY
aZ:
	gg = gf
	goto a0
}
func Fn10534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aT, c, aU, ac, q, aV, r, ad, aW, j, z, h, aX, aY, aZ int32
	var A, ae, a0, B, C, af, ag, ah, ai, aj, ak, D, k, E, al, a1 int32
	var F, G, am, an, l, s, g, ao, ap, aq, H, n, ar, as, f, at int32
	var a2, a3, a4, au, a5, av, aw, a6, I, t, J, ax, ay, K, az, o int32
	var a7, L, N, a8, p, aA, u, O, a9, aB, aC, aD, P, Q, aE, ba int32
	var bb, aF, aG, aH, bc, bd, be, i, bf, bg, bh, aI, bi, bj, d, R int32
	var S, aJ, T, U, v, aK, V, bk, bl, w, bm, bn, bo, bp, aL, aM int32
	var aN, bq, br, e, W, X, aO, Y, Z, x, aP, aa, bs, bt, y, aQ int32
	var aR, aS int32
	_ = a1
	ab = 0
	aT = m.G0
	c = aT - 32
	m.G0 = c
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab < aU {
		goto c
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	q = base.I32_extend16_s(ac)
	if ac&17 != 0 {
		r = 0
		goto e
	}
	if q&2 != 0 {
		r = l1 + 6
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aV
e:
	ad = -2
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q < 0 {
		goto p
	}
	j = q >> 5
q:
	if j <= 0 {
		l = ad
		goto b
	}
	z = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(h) <= 255 {
		goto s
	}
	if uint32(h) < 8206 {
		goto f
	}
	if uint32(h) <= 12336 {
		goto t
	}
	if 264 < uint32((h+706)&65535) {
		goto f
	}
	A = base.B2i32(uint32((h+443)&65535) < 65275)
g:
	if A != 0 {
		l = ad
		goto b
	}
f:
	ae = z + 2
	if uint32(ae) < uint32(r+j<<1) {
		z = ae
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q&2 != 0 {
		goto u
	}
	B = a0
v:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if C == 48 {
		goto w
	}
	if 8 < uint32((C-49)&65535) {
		l = -1
		goto b
	}
	ah = C - 48
	if j == 1 {
		l = ah
		goto b
	}
	ai = 0
	aj = ah
x:
	ak = ai
	D = B + 2
	k = aj
	E = j - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto z
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if 9 < uint32((al-48)&65535) {
		goto A
	}
	a1 = base.B2i32(214748363 < k)
	if 214748363 < k {
		goto B
	}
	F = k*10 + al - 48
C:
	if 214748363 < k {
		goto D
	}
	G = ak
E:
	am = E - 1
	if am != 0 {
		ak = G
		D = D + 2
		k = F
		E = am
		goto y
	}
	if G&255 != 0 {
		goto F
	}
	an = F
G:
	l = an
b:
	s = l
h:
	if s < -1 {
		goto H
	}
	g = ab
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if g != 0 {
		goto I
	}
	H = 0
J:
	n = ao + H<<4
	ar = H
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	f = ar + as
	at = n + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	switch a2 - as {
	case 0:
	default:
		n = at
		ar = f
		goto K
	case 4:
		goto L
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aS
	goto c
p:
	j = aW
	goto q
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[68]))))
	A = aX & 1
	goto g
t:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+-8192)>>5))+uint32(_consts[72]))))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[73])))
	A = int32(uint32(aZ)>>(uint(h)%32)) & 1
	goto g
u:
	B = l1 + 6
	goto v
w:
	af = 1
	ag = 0
	if j != af {
		ai = af
		aj = ag
		goto x
	}
	l = ag
	goto b
z:
	s = -1
	goto h
A:
	s = -1
	goto h
B:
	F = k
	goto C
D:
	G = 1
	goto E
F:
	an = -2
	goto G
H:
	aS = 1
	goto i
I:
	ap = *(*int32)(unsafe.Add(a, uint32(ao+g<<4)+12))
	if g < ap {
		goto M
	}
	aq = g
N:
	H = aq
	goto J
M:
	aq = ap
	goto N
L:
	if f-1 < -1 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a3 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if a4 == 8 {
		goto O
	}
	bc = int32(*(*int16)(unsafe.Add(a, uint32(n+42))))
	if s != bc {
		g = f
		goto a
	}
d:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	m.StepsLeft = b - 1
	i = m.T0[be].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bf {
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aI == 0 {
		goto R
	}
	aL = aI
S:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	m.StepsLeft = b - 1
	Fn8594(m, c+28, aL, c+16, c+12, 2, l3)
	a = m.M
	b = m.StepsLeft
j:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if aM == 0 {
		goto T
	}
	aQ = aM
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR
	m.StepsLeft = b - 1
	Fn8594(m, c+28, aQ, c+8, c+4, 0, l3)
	a = m.M
	b = m.StepsLeft
	g = f
	goto a
O:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if au&1 != 0 {
		goto V
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if av&1 != 0 {
		g = f
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(n+40))))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	I = base.I32_extend16_s(av)
	if I < 0 {
		goto W
	}
	t = I >> 5
X:
	J = *(*int32)(unsafe.Add(a, uint32(n+36)))
	if J < t {
		goto Y
	}
	ax = t
Z:
	ay = 0
	if ay <= J {
		goto aa
	}
	K = ay
ab:
	az = t - K
	if aw < az {
		goto ac
	}
	o = az
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = base.I32_extend16_s(au)
	if L&2 != 0 {
		goto ae
	}
	N = a7
af:
	if N == 0 {
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L < 0 {
		goto ah
	}
	p = L >> 5
ai:
	aA = 0
	if aA < p {
		goto aj
	}
	u = aA
ak:
	if o < u {
		goto al
	}
	O = u
am:
	if O <= 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I&2 != 0 {
		goto an
	}
	aB = a9
ao:
	aC = K<<1 + aB
	aD = N + p>>31&p<<1
	if aC == aD {
		goto k
	}
	P = aD
	Q = aC
	aE = O + 1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if ba != bb {
		g = f
		goto a
	}
	aF = 2
	aG = 1
	aH = aE - aG
	if aG < aH {
		P = P + aF
		Q = Q + aF
		aE = aH
		goto ap
	}
k:
	if o != u {
		g = f
		goto a
	}
	goto d
V:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if a5&1 == 0 {
		g = f
		goto a
	}
	goto d
W:
	t = a6
	goto X
Y:
	ax = J
	goto Z
aa:
	K = ax
	goto ab
ac:
	o = aw
	goto ad
ae:
	N = l1 + 6
	goto af
ag:
	if o != 0 {
		g = f
		goto a
	}
	goto d
ah:
	p = a8
	goto ai
aj:
	u = p
	goto ak
al:
	O = o
	goto am
an:
	aB = l0 + 126
	goto ao
P:
	aS = 7
	goto i
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	goto j
R:
	bi = 4
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bj <= 0 {
		goto aq
	}
ar:
	w = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = w
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bm {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 4771
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aL = bp
	goto S
aq:
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 6326
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1056964608
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	S = R * 12
	if S == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	T = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		goto av
	}
	U = T
aw:
	v = U
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 0
	aK = v + 12
	if uint32(aK) < uint32(S+U) {
		v = aK
		goto ax
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(R), float32(0.5)))
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if V < bl {
		goto m
	}
	w = d
	goto l
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	w = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ar
av:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto m
au:
	aJ = 25542640
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	U = aJ
	goto aw
as:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	goto j
T:
	aN = 0
	bq = 4
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	if br <= aN {
		goto ay
	}
az:
	y = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = y
	aQ = y
	goto U
ay:
	m.StepsLeft = b - 1
	e = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1056964608
	W = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	X = W * 12
	if X == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		goto aC
	}
	Z = Y
aD:
	x = Z
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 0
	aP = x + 12
	if uint32(aP) < uint32(X+Z) {
		x = aP
		goto aE
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+49)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(W), float32(0.5)))
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aa < bt {
		goto o
	}
	y = e
	goto n
aA:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	y = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto az
aC:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto o
aB:
	aO = 25542640
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	Z = aO
	goto aD
}
func Fn10536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ab, c, ac, d, C, D, E, f, F, G, H, n, o, I, p int32
	var J, q, ad, r, ae, K, s, j, L, N, k, O, P, Q, R, S int32
	var T, t, U, u, g, V, v, w, x, y, h, af, W, z, ag, ah int32
	var ai, A, aj, B, ak, al, X, am, Y, an, Z, ao, e, ap, aq, ar int32
	var l int32
	var aa int64
	i = 0
	ab = m.G0
	c = ab - 80
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < ac {
		l = i
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto i
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aa
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	m.StepsLeft = b - 1
	D = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	if D == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4771
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8
	E = l0 + 126
	f = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if f != 0 {
		goto k
	}
	n = 0
l:
	o = F + n<<4 + 24
	I = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + 16
	J = 1
	q = I + J
	ad = *(*int32)(unsafe.Add(a, uint32(o-8)))
	switch ad - J {
	case 0:
		goto d
	default:
		o = p
		I = q
		goto m
	case 4:
		goto n
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return l
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	l = i
	goto a
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
o:
	m.StepsLeft = b - 1
	e = Fn1061(m, 116)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto c
	}
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(e))) = 25905100
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = e + 68
	l = e
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(F+f<<4)+12))
	if f < G {
		goto p
	}
	H = f
q:
	n = H
	goto l
p:
	H = G
	goto q
d:
	goto o
n:
	if q-1 < -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(p-4)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	s = base.I32_extend16_s(K)
	if s < 0 {
		goto r
	}
	j = s >> 5
s:
	if r < j {
		goto t
	}
	L = j
u:
	N = 0
	if N <= r {
		goto v
	}
	k = N
w:
	if K&17 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	Q = 1
	R = 0
	v = E + k<<(uint(Q)%32)
	w = R
	x = R
	y = Q
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	m.StepsLeft = b - 1
	h = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto z
	}
A:
	A = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A < aj {
		B = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	B = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ak&4 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	X = al - 4
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = am - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Z = an - 4
	if Z == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn8933(m, d, B, l1)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao <= 0 {
		f = q
		goto j
	}
	goto e
r:
	j = ae
	goto s
t:
	L = r
	goto u
v:
	k = L
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	T = 1
	t = S + k<<(uint(T)%32)
	U = 0
	u = j - k
	if u < U {
		goto B
	}
	if O < u {
		goto C
	}
	g = u
D:
	if uint32(g) <= 1023 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	V = 65512
F:
	v = t
	w = g
	x = t
	y = V
	goto f
x:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if s&2 != 0 {
		S = E
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if P != 0 {
		S = P
		goto h
	}
	goto y
B:
	v = t
	w = 0
	x = U
	y = T
	goto f
C:
	g = O
	goto D
E:
	V = g<<5 | 8
	goto F
z:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	W = 0
	m.StepsLeft = b - 1
	z = Fn8750(m, h, c+16, W)
	a = m.M
	b = m.StepsLeft
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&1 == W {
		B = z
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn10630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aP, f, aQ, S, T, U, o, V, n, W, X, aR, aS, Y, I int32
	var h, d, e, Z, aT, k, aU, J, aa, ab, ac, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, c, p, g, a7, t, a8, a9, r, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, i, bj, ad, u, bk, ae, K, af int32
	var v, ag, ah, bl, bm, ai, w, bn, aj, L, ak, x, al, am, bo, bp int32
	var an, s, bq, br, j, N, O, bs, ao, P, y, bt, ap, aq, ar, z int32
	var A, B, bu, as, C, bv, at, au, av, bw, bx, D, aw, ax, ay, E int32
	var F, q, by, bz, az, Q, bA, bB, bC, aA, aB, aC, bD, bE, bF, aD int32
	var aE, G, bG, bH, aF, bI, aG, bJ, aH, bK, bL, l, H, bM, aI, aJ int32
	var bN, bO, bP, aK, bQ, bR, aL, aM, aN, bS, bT, bU int32
	var aO int64
	_, _, _ = by, bz, bS
	R = 0
	aP = m.G0
	f = aP - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aQ == R {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, _consts[79]))
	if aE <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bG&4 == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aF = bH - 4
	bI = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bI - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aH = bJ - 4
	if aH == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
c:
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bL <= 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
o:
	m.G0 = f + 16
	m.StepsLeft = b
	return l2
l:
	*(*int32)(unsafe.Add(a, _consts[76])) = 1363
	S = 1
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(S)
	*(*int32)(unsafe.Add(a, _consts[77])) = 6399
	T = 0
	U = f + 4
	m.StepsLeft = b - 1
	o = Fn10594(m, S, T, U)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V <= T {
		goto p
	}
	aC = V
q:
	if o == 0 {
		aD = aC
		goto r
	}
h:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = bF
r:
	*(*int32)(unsafe.Add(a, _consts[79])) = aD
	goto g
p:
	m.StepsLeft = b - 1
	n = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		aB = 7
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
		*(*int32)(unsafe.Add(a, _consts[78])) = 0
		aC = aB
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = n
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aO
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25907660
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aO
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = X
	*(*uint8)(unsafe.Add(a, uint32(n)+24)) = uint8(W)
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	m.StepsLeft = b - 1
	Y = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, o, U)
	a = m.M
	b = m.StepsLeft
	if Y == X {
		goto h
	}
	I = Y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	d = f + 8
	m.StepsLeft = b - 1
	e = Fn8848(m, h, h, 8575778, 2, d)
	a = m.M
	b = m.StepsLeft
	Z = 8445920
	aT = m.G0
	k = aT - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Z
	if d == h {
		c = h
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aU {
		c = h
		goto b
	}
	if e == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(J&-268435456 != 536870912)&base.B2i32(J&-536870912 != 1073741824) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	c = h
b:
	m.G0 = k + 16
	m.StepsLeft = b - 1
	p = Fn10597(m, c, I, d)
	a = m.M
	b = m.StepsLeft
	g = 0
	a7 = m.G0
	t = a7 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	if d == g {
		i = g
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < a8 {
		i = g
		goto a
	}
	if c == 0 {
		goto v
	}
	if p < 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if a9 <= p {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch int32(uint32(r) >> 28) {
	case 0, 6:
		goto w
	case 1, 7, 14:
		goto x
	case 2, 4, 5:
		goto y
	case 3:
		goto z
	case 8, 9:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	i = g
a:
	m.G0 = t + 16
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad != 0 {
		goto B
	}
C:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = 0
	if base.B2i32(K == af)|base.B2i32(K == 25542640) == af {
		goto D
	}
E:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = 0
	if base.B2i32(v == 25542640)|base.B2i32(v == ag)|base.B2i32(v == c+20) == ag {
		goto F
	}
G:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	bl = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(bl != 19700503) != 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bm != 19641227 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
d:
	if e == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai != 0 {
		goto H
	}
I:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = 0
	if base.B2i32(L == ak)|base.B2i32(L == 25542640) == ak {
		goto J
	}
K:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = 0
	if base.B2i32(x == 25542640)|base.B2i32(x == al)|base.B2i32(x == e+20) == al {
		goto L
	}
M:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	bo = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(bo != 19700503) != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if bp != 19641227 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
e:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = an
	m.StepsLeft = b - 1
	s = Fn10816(m, I, f+12)
	a = m.M
	b = m.StepsLeft
	if s == an {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < bq {
		goto f
	}
	br = m.G0
	j = br - 160
	m.G0 = j
	N = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N + 2
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(s+N))))
	if bs != 0 {
		N = O
		goto N
	}
	ao = O - 2
	P = ao >> 1
	if P <= 0 {
		goto j
	}
	if ao&2 != 0 {
		goto O
	}
	aq = s
	ar = j + 16
P:
	if O == 4 {
		goto j
	}
	z = aq
	A = ar
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(B) <= 127 {
		goto R
	}
S:
	as = 0
T:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(as)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(z+2))))
	if uint32(C) <= 127 {
		goto U
	}
V:
	at = 0
W:
	au = A + 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(at)
	if j+P+15 != au {
		z = z + 4
		A = A + 2
		goto Q
	}
j:
	av = j + 16
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(av+P))) = uint8(bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bx != 0 {
		goto X
	}
Y:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	F = j + 12
	m.StepsLeft = b - 1
	q = Fn8848(m, E, E, 25910048, 2, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	by = Fn8855(m, q, 25910060, q, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bz = Fn8855(m, q, 25910068, q, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	az = Fn8857(m, q, j+16, E, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8838(m, q)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 160
	Q = 0
	if base.B2i32(az == Q)|(base.B2i32(i == Q)|base.B2i32(Q < bj)) != 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	Fn10688(m, bA, az, i, f+4)
	a = m.M
	b = m.StepsLeft
f:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	m.StepsLeft = b - 1
	aA = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, o, f+4)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		I = aA
		goto s
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = h
	goto b
u:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = k + 8
	m.StepsLeft = b - 1
	ac = Fn8891(m, aa+20, J, k+4, ab)
	a = m.M
	b = m.StepsLeft
	if ac == -1 {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	a6 = Fn8846(m, aa, ac, a3, -1, a4, a5, 0, h, d)
	a = m.M
	b = m.StepsLeft
	c = a6
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	c = h
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Z
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if aV == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aW = Fn8856(m, e, ab, k+12, d)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aX {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	a2 = Fn8846(m, aW, aY, aZ, -1, a0, a1, 0, h, d)
	a = m.M
	b = m.StepsLeft
	c = a2
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	i = g
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	i = g
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	i = g
	goto a
z:
	m.StepsLeft = b - 1
	bi = Fn8843(m, c, r, p, g, d)
	a = m.M
	b = m.StepsLeft
	i = bi
	goto a
A:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bg = Fn8894(m, bf+20, r, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn8843(m, c, bg, p, g, d)
	a = m.M
	b = m.StepsLeft
	i = bh
	goto a
y:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bd = Fn8892(m, bc+20, r, p, t+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn8843(m, c, bd, p, g, d)
	a = m.M
	b = m.StepsLeft
	i = be
	goto a
w:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bb = Fn8876(m, ba+20, r, g)
	a = m.M
	b = m.StepsLeft
	i = bb
	goto a
B:
	u = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+64))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = bk - 1
	ae = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ae != 0 {
		u = ae
		goto aa
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	w = ai
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)+64))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = bn - 1
	aj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aj != 0 {
		w = aj
		goto ab
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto M
O:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(y) <= 127 {
		goto ac
	}
ad:
	ap = 0
ae:
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ap)
	aq = s + 2
	ar = j + 16 | 1
	goto P
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>3)&8188)+uint32(_consts[80])))
	if int32(uint32(bt)>>(uint(y)%32))&1 != 0 {
		ap = y
		goto ae
	}
	goto ad
R:
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&8188)+uint32(_consts[80])))
	if int32(uint32(bu)>>(uint(B)%32))&1 != 0 {
		as = B
		goto T
	}
	goto S
U:
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&8188)+uint32(_consts[80])))
	if int32(uint32(bv)>>(uint(C)%32))&1 != 0 {
		at = C
		goto W
	}
	goto V
X:
	D = av | 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aw == 47 {
		goto ag
	}
	ay = aw
ah:
	if ay != 0 {
		D = D + 1
		goto af
	}
	goto Y
ag:
	ax = 58
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ax)
	ay = ax
	goto ah
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aK&1 != 0 {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aL = base.I32_extend16_s(aK)
	if aL < 0 {
		goto ak
	}
	aM = aL >> 5
al:
	aN = aM
am:
	m.StepsLeft = b - 1
	bS = Fn8759(m, l2, 0, aN, bP, 0, -1)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aJ + G
	goto o
m:
	m.StepsLeft = b - 1
	l = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto an
	}
ao:
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	bM = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if bM != 0 {
		goto ap
	}
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aI != 0 {
		goto ar
	}
as:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	goto n
an:
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 25906984
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn10689(m, H, f+4)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn10690(m, H, aI, l0, G, G, l, f+4)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 0 < aJ {
		goto ai
	}
	goto as
aj:
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bQ)
	aN = 0
	goto am
ak:
	aM = bR
	goto al
}
func Fn10730(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, K, b, v, h, d, L, w, x, k, e, y, z, A, N, O int32
	var P, Q, i, f, l, B, R, n, C, D, E, o, p, S, T, U int32
	var F, V, G, q, H, g, W, X, I, J, r, j, s, t, Y int32
	var Z int64
	u = 0
	K = m.G0
	b = K - 144
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25907948
	m.StepsLeft = c - 1
	Fn8478(m, l0+8, l1+4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch v {
	case 0:
		h = 8637602
		goto a
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c - 1
	d = Fn1018(m, h)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto j
	}
	I = d + 1
	if I == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	r = Fn1061(m, I)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	if r == 0 {
		goto b
	}
	j = r
l:
	if d == 0 {
		s = d
		t = j
		goto c
	}
	base.MemoryCopy(m, j, h, d)
	s = d
	t = j
c:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(s+t))) = uint8(Y)
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return l0
h:
	h = l0 + 18
	goto a
i:
	h = l0 + 27
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	switch v - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		k = 8637602
	}
d:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	y = 40
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 73
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b - -64
	z = b + 8
	A = b + 120
	m.StepsLeft = c - 1
	Fn8515(m, k, z, A)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 17
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(e)
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N <= e {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = 0
	if base.B2i32(l == B)|base.B2i32(l == 25542640) == B {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if U == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, F)
	a = m.M
	c = m.StepsLeft
f:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if V == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
g:
	if T <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = 0
	if base.B2i32(q == H)|base.B2i32(q == 25542640) == H {
		goto s
	}
t:
	m.StepsLeft = c - 1
	g = Fn1061(m, 4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	if g == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(X)
	s = 3
	t = g
	goto c
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if w != 0 {
		goto u
	}
	x = 8637602
v:
	k = x
	goto d
m:
	k = l0 + 23
	goto d
u:
	x = w
	goto v
w:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = 0
	if base.B2i32(n == C)|base.B2i32(n == 25542640) == C {
		goto x
	}
y:
	D = f + 1
	if D == 0 {
		goto z
	}
	m.StepsLeft = c - 1
	o = Fn1061(m, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	if o == 0 {
		goto e
	}
	p = o
A:
	if f != 0 {
		goto B
	}
C:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(S)
	goto e
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 25543276
	Z = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	i = 0
	m.StepsLeft = c - 1
	Fn8631(m, b, i, i, b+132, i, i, A)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f != 0 {
		goto w
	}
	goto p
q:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	goto r
x:
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	E = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E
	p = E
	goto A
B:
	base.MemoryCopy(m, p, R, f)
	goto C
s:
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto t
k:
	J = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = J
	j = J
	goto l
}
func Fn10843(m *base.Module, l0 float64) float64 {
	J := m.M
	var l, I, r, s, h, t, i, a, u, v, w, x, d, e, y, j float64
	var b, z, A, B float64
	var k, n, C int64
	var f, o, D, E, p, F, g, G, H, c, q int32
	l = float64(0)
	k = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(int64(uint64(k) >> 32))
	if f <= 1071284857 {
		goto e
	}
	if uint64(k) < 9218868437227405312 {
		goto f
	}
	return base.F64_add(l0, l0)
a:
	return B
b:
	j = base.F64_div(d, base.F64_add(d, float64(2)))
	b = base.F64_mul(j, j)
	z = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if q == 0 {
		goto g
	}
	A = base.F64_convert_i32_s(q)
	B = base.F64_sub(base.F64_mul(A, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(e, base.F64_add(base.F64_add(y, base.F64_mul(A, float64(1.9082149292705877e-10))), base.F64_mul(j, base.F64_add(e, z)))), d))
	goto a
c:
	g = F & 1048575
	if uint32(g) <= 434333 {
		goto h
	}
	G = int32(uint32(1048576-g) >> 2)
	H = g | 1071644672
	c = p - 1022
i:
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(H)<<32|C&4294967295), float64(-1))
	u = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	if G != 0 {
		d = a
		q = c
		e = u
		y = i
		goto b
	}
	if base.F64_eq(a, float64(0)) != 0 {
		goto j
	}
	w = base.F64_mul(u, base.F64_add(base.F64_mul(a, float64(-0.6666666666666666)), float64(1)))
	if c == 0 {
		goto k
	}
	x = base.F64_convert_i32_s(c)
	return base.F64_sub(base.F64_mul(x, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(w, base.F64_add(i, base.F64_mul(x, float64(1.9082149292705877e-10)))), a))
l:
	p = int32(uint32(f) >> 20)
	F = f
	i = l
	C = k
	goto c
d:
	s = float64(1)
	h = base.F64_add(l0, s)
	n = base.I64_reinterpret_f64(h)
	E = base.I32_wrap_i64(n >> 52)
	if 1023 < E {
		goto m
	}
	t = base.F64_sub(l0, base.F64_add(h, float64(-1)))
n:
	p = E
	F = base.I32_wrap_i64(int64(uint64(n) >> 32))
	i = base.F64_div(t, h)
	C = n
	goto c
f:
	if 4845873199050653695 < uint64(k) {
		goto l
	}
	goto d
o:
	if 3218259651 < uint32(f-1) {
		goto d
	}
	d = l0
	q = 0
	e = base.F64_mul(l0, base.F64_mul(l0, float64(0.5)))
	y = l
	goto b
e:
	o = f & 2147483647
	if 1072693248 <= uint32(o) {
		goto p
	}
	if 1042284543 < uint32(o) {
		goto o
	}
	D = 0
	if base.B2i32(base.F64_gt(base.F64_add(l0, float64(1.8014398509481984e+16)), float64(0)) == D)|base.B2i32(1016070144 <= uint32(o)) == D {
		goto q
	}
	return base.F64_add(l0, base.F64_mul(base.F64_mul(l0, l0), float64(-0.5)))
p:
	if base.F64_eq(l0, float64(-1)) == 0 {
		r = base.F64_sub(l0, l0)
		return base.F64_div(r, r)
	}
	I = *(*float64)(unsafe.Add(J, _consts[83]))
	return base.F64_div(float64(-1.8014398509481984e+16), I)
q:
	return l0
m:
	t = base.F64_add(base.F64_sub(l0, h), s)
	goto n
h:
	G = g
	H = g | 1072693248
	c = p - 1023
	goto i
j:
	if c == 0 {
		B = l
		goto a
	}
	v = base.F64_convert_i32_s(c)
	return base.F64_add(base.F64_mul(v, float64(0.6931471803691238)), base.F64_add(i, base.F64_mul(v, float64(1.9082149292705877e-10))))
k:
	return base.F64_sub(a, w)
g:
	return base.F64_sub(d, base.F64_sub(e, base.F64_mul(j, base.F64_add(e, z))))
}
func Fn11104(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, P, l, Q, d, e, R, c, S, f, n, s, o, t, T int32
	var U, g, V, W, X, u, v, Y, p, Z, aa, w, ab, x, ac, ad int32
	var ae, y, z, A, q, af, ag, B, ah, C, D, E, F, ai, aj, G int32
	var ak, al, am, an, i, j, ao, H, ap, aq, ar int32
	var I, J, K, as, at, au int64
	var L, k, N, r, av float64
	_, _ = V, ar
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = m.G0
	d = Q - 288
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = h
	m.StepsLeft = b - 1
	e = Fn8485(m, d, l3, h, h, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn10589(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn8957(m, d+40, R, e, d+284)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S != 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 0
	if base.B2i32(n == s)|base.B2i32(n == 25542640) == s {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = 0
	if base.B2i32(o == t)|base.B2i32(o == 25542640) == t {
		goto h
	}
i:
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	T = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if T <= 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25388240
	j = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 0
	if j != 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	ar = Fn8959(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 288
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	U = m.G0
	g = U - 16
	m.G0 = g
	if d != 0 {
		goto n
	}
o:
	m.G0 = g + 16
	as = *(*int64)(unsafe.Add(a, uint32(d)+8))
	at = base.I64_div_s(as, int64(1000))
	X = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < X {
		goto a
	}
	L = float64(1.838821689216e+17)
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	k = base.F64_convert_i64_s(at + au*1000)
	if base.F64_gt(k, L) != 0 {
		goto p
	}
	N = float64(-1.84303902528e+17)
	if base.F64_lt(k, N) != 0 {
		goto q
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807) {
		goto r
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	p = Y
	r = k
d:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = r
	Z = p&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(Z)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(aa)
a:
	w = d + 284
	m.StepsLeft = b - 1
	Fn8980(m, c, 19, -80, w)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < ab {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if x&1 == 0 {
		goto s
	}
	q = x
t:
	av = *(*float64)(unsafe.Add(a, uint32(c)+128))
	*(*float64)(unsafe.Add(a, uint32(l))) = av
	if q&1 == 0 {
		goto u
	}
	F = q
v:
	if F&2 == 0 {
		goto w
	}
x:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = an
c:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i
	goto k
n:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	V = Fn918(m, 0, 1000, g+8)
	a = m.M
	b = m.StepsLeft
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	J = 1000000000
	K = base.I64_div_u_s(I, J)
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	W = base.I32_div_u_s(base.I32_wrap_i64(I-K*J), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(W)
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
p:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if u&16 != 0 {
		p = u
		r = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
q:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if v&16 != 0 {
		p = v
		r = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	i = 0
	goto c
s:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+124))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32))(m, c, w)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < ae {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if y&20 == 4 {
		goto y
	}
	z = -12
z:
	A = z&y | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(A)
	q = A
	goto t
y:
	z = -10
	goto z
u:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+124))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, c, d+284)
	a = m.M
	b = m.StepsLeft
	B = 0
	ah = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if B < ah {
		i = B
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if C&20 == 4 {
		goto A
	}
	D = -12
B:
	E = D&C | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(E)
	F = E
	goto v
A:
	D = -10
	goto B
w:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32))(m, c, d+284)
	a = m.M
	b = m.StepsLeft
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if G < ak {
		i = G
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	am = al | 6
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(am)
	goto x
l:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	H = 1
	ap = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ao))), base.Ui32(H)))
	if ap == H {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto m
C:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn349(m, aq)
	a = m.M
	b = m.StepsLeft
	goto D
}
