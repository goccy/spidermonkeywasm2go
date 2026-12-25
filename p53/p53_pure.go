//go:build !arm64 && !amd64

package p53

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p52"
	"sync/atomic"
	"unsafe"
)

func Fn484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, eK, c, cF, cG, aK, aL, by, ai, aM, aN, eL, cH, aB, aC, aD int32
	var as, cI, bz, cJ, cK, bA, z, bB, eM, cL, eN, eO, aE, cM, aO, cN int32
	var bC, aj, d, aF, bD, bE, A, o, p, B, cO, bF, bG, C, bH, eP int32
	var cP, aG, cQ, cR, cS, cT, cU, eQ, at, bI, cV, D, bJ, au, eR, cW int32
	var eS, eT, cX, l, cY, bK, bL, aH, bM, bN, bO, cZ, bP, c0, c1, bQ int32
	var E, bR, eU, c2, aP, aQ, aR, aS, aT, aU, aV, aW, eV, c3, eW, c4 int32
	var bS, bT, bU, bV, c5, bW, Q, c6, c7, c8, c9, da, db, dc, dd, R int32
	var S, de, bX, df, dg, dh, bY, F, bZ, eX, di, dj, eY, av, b0, dk int32
	var G, b1, aw, eZ, dl, e0, e1, dm, n, dn, b2, b3, aI, b4, b5, b6 int32
	var do, b7, aX, aY, aZ, a0, a1, a2, a3, a4, e2, dp, e3, dq, b8, b9 int32
	var ca, cb, dr, cc, T, ds, dt, du, dv, dw, dx, dy, dz, U, V, dA int32
	var cd, dB, a5, ce, W, dC, dD, dE, dF, dG, dH, dI, dJ, H, X, dK int32
	var q, Y, ak, e4, e, r, a6, dL, cf, cg, ch, ci, dM, cj, a7, e5 int32
	var dN, dO, dP, i, e6, e7, a8, a9, ba, dQ, e8, e9, dR, dS, ck, I int32
	var cl, fa, dT, bb, bc, bd, be, bf, bg, bh, bi, fb, dU, fc, dV, cm int32
	var cn, co, cp, dW, cq, Z, dX, dY, dZ, d0, d1, d2, d3, d4, aa, ab int32
	var d5, cr, d6, cs, bj, ac, d7, d8, d9, ea, eb, ec, ed, ee, J, ad int32
	var ef, s, ae, al, fd, f, t, bk, eg, ct, cu, cv, cw, eh, cx, bl int32
	var fe, ei, ej, ek, j, ff, fg, bm, bn, bo, el, fh, fi, cy, bp, af int32
	var em, en, eo, ep, eq, er, es, et, K, ag, eu, u, ah, am, fj, g int32
	var v, bq, ev, cz, cA, cB, cC, ew, cD, br, fk, ex, ey, ez, k, fl int32
	var fm, bs, bt, bu, eA, fn, fo, ax, an, ao, ap, aq, cE, bv, aJ, eB int32
	var bw, fp, eC, bx, L, fq, fr, fs, ft, ay, az, ar, aA, fu, eD, fv int32
	var fw int32
	var N, eE, w, O, eF, x, fx, fy, fz, eG, P, eH, y, fA, fB, fC int64
	var eI, fD, fE, fF, eJ, fG int64
	h = 0
	eK = m.G0
	c = eK - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+13)) = 128
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(h)
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cF == h {
		L = h
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aL) <= uint32(aK) {
		aB = h
		aC = aL
		aD = cG
		as = 0
		goto u
	}
	by = aK + 1
	ai = cG + by
	if by == aL {
		goto P
	}
	aM = aL - by
	aN = h
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aN+ai))))
	if eL == 45 {
		aB = aN
		aC = aM
		aD = ai
		as = ai
		goto u
	}
	cH = aN + 1
	if aM != cH {
		aN = cH
		goto Q
	}
	aB = aM
	aC = aM
	aD = ai
	as = ai
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	if aK&2147483646 != 2 {
		L = h
		goto a
	}
	cI = 1
	bz = c + 12 | cI
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(cJ)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cJ)
	cK = aK - cI
	bA = h
	z = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(z+cF))))
	if bB != 0 {
		goto R
	}
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(c+24+z))) = uint8(eM)
	if cK == z {
		goto v
	}
	cL = 1
	bA = cL
	z = z + cL
	goto C
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(ar)
	fu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fu
	fG = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(aA)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ay)
	eD = 16
	fv = int32(uint32(aO) >> (uint(eD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(fv)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(az)
	fw = int32(uint32(ar) >> (uint(eD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(fw)
	goto q
a:
	fq = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(L)
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if fr == 0 {
		goto q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fs == 0 {
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
	goto q
P:
	aB = h
	aC = 0
	aD = ai
	as = ai
	goto u
v:
	L = 0
	goto a
S:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	aE = eN | eO<<16
	cM = aE | 538976288
	if (aE+2139062143)&(-522133280-cM|(cM+84215045))&-2139062144 != 0 {
		goto v
	}
	aO = int32(uint32((aE+4144959)&(14342874-aE))>>2)&2105376 | aE
	cN = int32(uint32(aO) >> 8)
	bC = 128
	if aO&255 == bC {
		L = cN
		goto a
	}
	if as == 0 {
		goto T
	}
	aj = as
	d = aB
	aF = aC
	bD = h
	bE = aD
	A = 128
	o = bC
	p = h
	B = h
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 1 {
		goto V
	}
	cO = 0
W:
	if cO != 0 {
		ay = A
		az = o
		ar = p
		aA = B
		goto h
	}
	switch bD {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	if uint32(d-9) < 4294967291 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	dg = d - 1
	dh = 0
	bY = dh
	F = dh
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(F+aj))))
	if bZ != 0 {
		goto Z
	}
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(c+24+F))) = uint8(eX)
	if F == dg {
		goto j
	}
	di = 1
	bY = di
	F = F + di
	goto D
R:
	if (bA|base.B2i32(bB < 0))&1 != 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(c+24+z))) = uint8(bB)
	if cK == z {
		goto S
	}
	bA = 0
	z = z + 1
	goto C
T:
	ay = 128
	az = bC
	ar = h
	aA = h
	goto h
V:
	cO = l2 & 255
	goto W
i:
	if uint32(aF) <= uint32(d) {
		goto aa
	}
	cE = d + 1
	bv = aF - cE
	aJ = cE + bE
	eB = 0
	if cE == aF {
		bx = eB
		goto E
	}
	bw = eB
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+bw))))
	if fp == 45 {
		bx = bw
		goto E
	}
	eC = bw + 1
	if bv != eC {
		bw = eC
		goto ab
	}
	bx = bv
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
	aj = aJ
	d = bx
	aF = bv
	bD = ax
	bE = aJ
	A = an
	o = ao
	p = ap
	B = aq
	goto U
k:
	ax = 2
	an = A
	ao = o
	ap = p
	aq = B
	goto i
w:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	ah = c + 12
	am = c + 24
	fj = m.G0
	g = fj - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ev != 0 {
		goto ac
	}
	cz = base.B2i32(bq != 128)
ad:
	if uint32(u) <= uint32(cz) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cz
	eJ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | eJ
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | eJ
	m.StepsLeft = b - 1
	Fn197(m, 8623441, g+16, 22688996)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	af = cy + bp<<3
	em = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if em != aW&255 {
		K = em
		ag = aW
		goto f
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if en != aV&255 {
		K = en
		ag = aV
		goto f
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	if eo != aU&255 {
		K = eo
		ag = aU
		goto f
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	if ep != aT&255 {
		K = ep
		ag = aT
		goto f
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if eq != aS&255 {
		K = eq
		ag = aS
		goto f
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(af)+5)))
	if er != aR&255 {
		K = er
		ag = aR
		goto f
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(af)+6)))
	if es != aQ&255 {
		K = es
		ag = aQ
		goto f
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(af)+7)))
	if aP == et {
		goto k
	}
	K = et
	ag = aP
f:
	eu = ag & 255
	if K == eu {
		goto k
	}
	u = bp + base.B2i32(uint32(K) < uint32(eu))
	goto w
af:
	if uint32(d-9) < 4294967291 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	dR = d - 1
	dS = 0
	ck = dS
	I = dS
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(I+aj))))
	if cl != 0 {
		goto ag
	}
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(c+24+I))) = uint8(fa)
	if I == dR {
		goto l
	}
	dT = 1
	ck = dT
	I = I + dT
	goto F
y:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	Y = c + 12
	ak = c + 24
	e4 = m.G0
	e = e4 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dL != 0 {
		goto ah
	}
	cf = base.B2i32(a6 != 128)
ai:
	if uint32(q) <= uint32(cf) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cf
	eG = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | eG
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | eG
	m.StepsLeft = b - 1
	Fn197(m, 8623441, e+16, 22688996)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	W = ce + a5<<3
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dC != a4&255 {
		H = dC
		X = a4
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if dD != a3&255 {
		H = dD
		X = a3
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if dE != a2&255 {
		H = dE
		X = a2
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	if dF != a1&255 {
		H = dF
		X = a1
		goto b
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if dG != a0&255 {
		H = dG
		X = a0
		goto b
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	if dH != aZ&255 {
		H = dH
		X = aZ
		goto b
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+6)))
	if dI != aY&255 {
		H = dI
		X = aY
		goto b
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+7)))
	if aX != dJ {
		H = dJ
		X = aX
		goto b
	}
	L = 1
	goto a
ak:
	ax = 2
	an = bP
	ao = o
	ap = p
	aq = int32(uint32(bP&16776960) >> 8)
	goto i
al:
	aX = base.I32_wrap_i64(int64(uint64(x) >> 56))
	aY = base.I32_wrap_i64(int64(uint64(x) >> 48))
	aZ = base.I32_wrap_i64(int64(uint64(x) >> 40))
	a0 = base.I32_wrap_i64(int64(uint64(x) >> 32))
	a1 = base.I32_wrap_i64(int64(uint64(x) >> 24))
	a2 = base.I32_wrap_i64(int64(uint64(x) >> 16))
	a3 = base.I32_wrap_i64(int64(uint64(x) >> 8))
	a4 = base.I32_wrap_i64(x)
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if e2 == 0 {
		goto am
	}
	dq = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch b9 {
	case 0:
		q = b9
		goto y
	case 1:
		a5 = dq
		ce = b8
		goto z
	default:
	}
	ca = b9
	cb = dq
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(uint32(ca) >> 1)
	cc = dr + cb
	T = b8 + cc<<3
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ds != a4&255 {
		U = a4
		V = ds
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if dt != a3&255 {
		U = a3
		V = dt
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if du != a2&255 {
		U = a2
		V = du
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	if dv != a1&255 {
		U = a1
		V = dv
		goto c
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if dw != a0&255 {
		U = a0
		V = dw
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if dx != aZ&255 {
		U = aZ
		V = dx
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	if dy != aY&255 {
		U = aY
		V = dy
		goto c
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(T)+7)))
	if aX != dz {
		U = aX
		V = dz
		goto c
	}
	cd = cc
ao:
	dB = ca - dr
	if 1 < uint32(dB) {
		ca = dB
		cb = cd
		goto an
	}
	a5 = cd
	ce = b8
	goto z
Y:
	dj = 0
	eY = m.G0
	av = eY - 16
	if d&2147483646 != 2 {
		aI = dj
		goto m
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+14)) = uint8(b0)
	*(*uint16)(unsafe.Add(a, uint32(av)+12)) = uint16(b0)
	dk = d - 1
	G = b0
	b1 = dj
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(aj+G))))
	if aw != 0 {
		goto ap
	}
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(av+12+G))) = uint8(eZ)
	if G == dk {
		aI = aw
		goto m
	}
	dl = 1
	G = G + dl
	b1 = dl
	goto G
X:
	if d != 4 {
		goto n
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	bG = bF
	C = bF
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(C+aj))))
	if bH != 0 {
		goto aq
	}
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(c+24+C))) = uint8(eP)
	if C == 3 {
		goto n
	}
	cP = 1
	bG = cP
	C = C + cP
	goto H
ar:
	ax = 1
	an = A
	ao = cT
	ap = int32(uint32(cS) >> 8)
	aq = B
	goto i
n:
	cU = 0
	eQ = m.G0
	at = eQ - 16
	if d&2147483646 != 2 {
		aH = cU
		goto o
	}
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+14)) = uint8(bI)
	*(*uint16)(unsafe.Add(a, uint32(at)+12)) = uint16(bI)
	cV = d - 1
	D = bI
	bJ = cU
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(aj+D))))
	if au != 0 {
		goto as
	}
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(at+12+D))) = uint8(eR)
	if D == cV {
		aH = au
		goto o
	}
	cW = 1
	D = D + cW
	bJ = cW
	goto I
at:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cQ = aG | 538976288
	if (aG+2139062143)&(-522133280-cQ|(cQ+84215045))&-2139062144 != 0 {
		goto n
	}
	cR = int32(uint32((aG+1061109535)&(-623191302-aG)) >> 2)
	cS = aG | cR&538976288
	cT = cS & (cR ^ -1 | -33)
	if cT&255 != 128 {
		goto ar
	}
	goto n
aq:
	if (bG|base.B2i32(bH < 0))&1 != 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(c+24+C))) = uint8(bH)
	if C == 3 {
		goto at
	}
	bG = 0
	C = C + 1
	goto H
au:
	if bP&255 != 128 {
		goto ak
	}
	if uint32(d-9) < 4294967291 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	c0 = d - 1
	c1 = 0
	bQ = c1
	E = c1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(E+aj))))
	if bR != 0 {
		goto av
	}
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(c+24+E))) = uint8(eU)
	if E == c0 {
		goto p
	}
	c2 = 1
	bQ = c2
	E = E + c2
	goto J
A:
	cZ = 255
	bP = bN&cZ | (bO&cZ<<8 | bM<<16)
	goto au
o:
	bM = aH
	bN = 128
	bO = 1
	goto A
aw:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(at)+12)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(at)+14)))
	cX = 16
	l = eS | eT<<(uint(cX)%32)
	cY = (l + 2139062143) & -2139062144
	if base.I32_clz(l)&56 == cX {
		goto ax
	}
	if cY&(l+1179010630|(-1347440721-l)) != 0 {
		aH = au
		goto o
	}
	bM = int32(uint32(l) >> 16)
	bN = l
	bO = int32(uint32(l) >> 8)
	goto A
as:
	if base.B2i32(au < 0)|bJ != 0 {
		aH = au
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(at+12+D))) = uint8(au)
	if D == cV {
		goto aw
	}
	D = D + 1
	bJ = 0
	goto I
ax:
	bK = l | 538976288
	if cY&(-522133280-bK|(bK+84215045)) != 0 {
		aH = bK
		goto o
	}
	bL = (int32(uint32((l+2039583)&(16448250-l)^-1)>>2) | 14671839) & l
	bM = int32(uint32(bL) >> 16)
	bN = bL
	bO = int32(uint32(bL) >> 8)
	goto A
ay:
	aP = base.I32_wrap_i64(int64(uint64(w) >> 56))
	aQ = base.I32_wrap_i64(int64(uint64(w) >> 48))
	aR = base.I32_wrap_i64(int64(uint64(w) >> 40))
	aS = base.I32_wrap_i64(int64(uint64(w) >> 32))
	aT = base.I32_wrap_i64(int64(uint64(w) >> 24))
	aU = base.I32_wrap_i64(int64(uint64(w) >> 16))
	aV = base.I32_wrap_i64(int64(uint64(w) >> 8))
	aW = base.I32_wrap_i64(w)
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if eV == 0 {
		goto az
	}
	c4 = 0
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch bT {
	case 0:
		u = bT
		goto w
	case 1:
		cy = bS
		bp = c4
		goto x
	default:
	}
	bU = bT
	bV = c4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(uint32(bU) >> 1)
	bW = c5 + bV
	Q = bS + bW<<3
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c6 != aW&255 {
		R = aW
		S = c6
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if c7 != aV&255 {
		R = aV
		S = c7
		goto d
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if c8 != aU&255 {
		R = aU
		S = c8
		goto d
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	if c9 != aT&255 {
		R = aT
		S = c9
		goto d
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if da != aS&255 {
		R = aS
		S = da
		goto d
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	if db != aR&255 {
		R = aR
		S = db
		goto d
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+6)))
	if dc != aQ&255 {
		R = aQ
		S = dc
		goto d
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+7)))
	if aP != dd {
		R = aP
		S = dd
		goto d
	}
	bX = bW
aB:
	df = bU - c5
	if 1 < uint32(df) {
		bU = df
		bV = bX
		goto aA
	}
	cy = bS
	bp = bX
	goto x
p:
	if l2&255 == 2 {
		ay = A
		az = o
		ar = p
		aA = B
		goto h
	}
	L = 1
	goto a
aC:
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	eE = N | 2314885530818453536
	if base.B2i32((N+9187201950435737471)&(N+5063812098665367110|(-5787213827046133841-N))&(-2242545357980376864-eE|(eE+361700864190383365))&-9187201950435737472 != 0)|base.B2i32(9 < uint32((base.I32_wrap_i64(N)-48)&255))&base.B2i32(base.I64_clz(N)&120 == 32) != 0 {
		goto p
	}
	w = int64(uint64((N+4557430888798830399)&(-2676586395008836902-N))>>2)&2314885530818453536 | N
	if w&255 != 128 {
		goto ay
	}
	goto p
av:
	if (bQ|base.B2i32(bR < 0))&1 != 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(c+24+E))) = uint8(bR)
	if E == c0 {
		goto aC
	}
	bQ = 0
	E = E + 1
	goto J
az:
	c3 = 0
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if eW == 128 {
		u = c3
		goto w
	}
	cy = bz
	bp = c3
	goto x
d:
	if uint32(R&255) < uint32(S) {
		goto aD
	}
	de = bW
aE:
	bX = de
	goto aB
aD:
	de = bV
	goto aE
j:
	if l2&255 == 2 {
		ay = A
		az = o
		ar = p
		aA = B
		goto h
	}
	L = 1
	goto a
aF:
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	eF = O | 2314885530818453536
	if base.B2i32((O+9187201950435737471)&(O+5063812098665367110|(-5787213827046133841-O))&(-2242545357980376864-eF|(eF+361700864190383365))&-9187201950435737472 != 0)|base.B2i32(9 < uint32((base.I32_wrap_i64(O)-48)&255))&base.B2i32(base.I64_clz(O)&120 == 32) != 0 {
		goto j
	}
	x = int64(uint64((O+4557430888798830399)&(-2676586395008836902-O))>>2)&2314885530818453536 | O
	if x&255 != 128 {
		goto al
	}
	goto j
Z:
	if (bY|base.B2i32(bZ < 0))&1 != 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(c+24+F))) = uint8(bZ)
	if F == dg {
		goto aF
	}
	bY = 0
	F = F + 1
	goto D
aG:
	if b7&255 == 128 {
		goto af
	}
	ax = 2
	an = b7
	ao = o
	ap = p
	aq = int32(uint32(b7&16776960) >> 8)
	goto i
B:
	do = 255
	b7 = b5&do | (b6&do<<8 | b4<<16)
	goto aG
m:
	b4 = aI
	b5 = 128
	b6 = 1
	goto B
aH:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(av)+12)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+14)))
	dm = 16
	n = e0 | e1<<(uint(dm)%32)
	dn = (n + 2139062143) & -2139062144
	if base.I32_clz(n)&56 == dm {
		goto aI
	}
	if dn&(n+1179010630|(-1347440721-n)) != 0 {
		aI = aw
		goto m
	}
	b4 = int32(uint32(n) >> 16)
	b5 = n
	b6 = int32(uint32(n) >> 8)
	goto B
ap:
	if base.B2i32(aw < 0)|b1 != 0 {
		aI = aw
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(av+12+G))) = uint8(aw)
	if G == dk {
		goto aH
	}
	G = G + 1
	b1 = 0
	goto G
aI:
	b2 = n | 538976288
	if dn&(-522133280-b2|(b2+84215045)) != 0 {
		aI = b2
		goto m
	}
	b3 = (int32(uint32((n+2039583)&(16448250-n)^-1)>>2) | 14671839) & n
	b4 = int32(uint32(b3) >> 16)
	b5 = b3
	b6 = int32(uint32(b3) >> 8)
	goto B
am:
	dp = 0
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if e3 == 128 {
		q = dp
		goto y
	}
	a5 = dp
	ce = bz
	goto z
c:
	if uint32(U&255) < uint32(V) {
		goto aJ
	}
	dA = cc
aK:
	cd = dA
	goto ao
aJ:
	dA = cb
	goto aK
b:
	dK = X & 255
	if dK != H {
		q = a5 + base.B2i32(uint32(H) < uint32(dK))
		goto y
	}
	L = 1
	goto a
aL:
	ax = bD
	an = A
	ao = o
	ap = p
	aq = B
	goto i
r:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a9
	dQ = c + 13
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	*(*uint16)(unsafe.Add(a, uint32(dQ))) = uint16(e8)
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	*(*uint8)(unsafe.Add(a, uint32(dQ)+2)) = uint8(e9)
	m.G0 = e + 32
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+7)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+3))
	a8 = e6
	a9 = e7
	ba = 0
	goto r
aP:
	m.StepsLeft = b - 1
	Fn199(m, q, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cf = r
	goto ai
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dL != 0 {
		goto aQ
	}
	if a6 == 128 {
		goto aO
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	m.StepsLeft = b - 1
	i = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto aR
	}
	if i == 0 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(i)+3)) = cg
	*(*uint16)(unsafe.Add(a, uint32(i)+1)) = uint16(dP)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a6)
	fz = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fz
aS:
	a8 = 2
	a9 = i
	ba = 1
	goto r
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	if uint32(r) < uint32(q) {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn479(m, e+16)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ci = ch + q<<3
	if uint32(r) <= uint32(q) {
		goto K
	}
	dM = (r - q) << 3
	if dM == 0 {
		goto K
	}
	base.MemoryCopy(m, ci+8, ci, dM)
K:
	fx = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = fx
	cj = 1
	a7 = r + cj
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(e5) <= uint32(a7) {
		a8 = a7
		a9 = ch
		ba = cj
		goto r
	}
	dN = a7 << 3
	m.StepsLeft = b - 1
	dO = Fn1064(m, ch, dN)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		a8 = a7
		a9 = dO
		ba = cj
		goto r
	}
	m.StepsLeft = b - 1
	Fn191(m, 1, dN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if i == 0 {
		goto aN
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(i)+11)) = cg
	*(*uint16)(unsafe.Add(a, uint32(i)+9)) = uint16(dP)
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(a6)
	fy = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(i))) = fy
	goto aS
aT:
	bb = base.I32_wrap_i64(int64(uint64(y) >> 56))
	bc = base.I32_wrap_i64(int64(uint64(y) >> 48))
	bd = base.I32_wrap_i64(int64(uint64(y) >> 40))
	be = base.I32_wrap_i64(int64(uint64(y) >> 32))
	bf = base.I32_wrap_i64(int64(uint64(y) >> 24))
	bg = base.I32_wrap_i64(int64(uint64(y) >> 16))
	bh = base.I32_wrap_i64(int64(uint64(y) >> 8))
	bi = base.I32_wrap_i64(y)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if fb == 0 {
		goto aU
	}
	dV = 0
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch cn {
	case 0:
		s = cn
		goto L
	case 1:
		cs = cm
		bj = dV
		goto M
	default:
	}
	co = cn
	cp = dV
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(uint32(co) >> 1)
	cq = dW + cp
	Z = cm + cq<<3
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dX != bi&255 {
		aa = bi
		ab = dX
		goto e
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if dY != bh&255 {
		aa = bh
		ab = dY
		goto e
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if dZ != bg&255 {
		aa = bg
		ab = dZ
		goto e
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if d0 != bf&255 {
		aa = bf
		ab = d0
		goto e
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if d1 != be&255 {
		aa = be
		ab = d1
		goto e
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if d2 != bd&255 {
		aa = bd
		ab = d2
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+6)))
	if d3 != bc&255 {
		aa = bc
		ab = d3
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+7)))
	if bb != d4 {
		aa = bb
		ab = d4
		goto e
	}
	cr = cq
aW:
	d6 = co - dW
	if 1 < uint32(d6) {
		co = d6
		cp = cr
		goto aV
	}
	cs = cm
	bj = cr
M:
	ac = cs + bj<<3
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if d7 != bi&255 {
		J = d7
		ad = bi
		goto g
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if d8 != bh&255 {
		J = d8
		ad = bh
		goto g
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if d9 != bg&255 {
		J = d9
		ad = bg
		goto g
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	if ea != bf&255 {
		J = ea
		ad = bf
		goto g
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if eb != be&255 {
		J = eb
		ad = be
		goto g
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	if ec != bd&255 {
		J = ec
		ad = bd
		goto g
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	if ed != bc&255 {
		J = ed
		ad = bc
		goto g
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+7)))
	if bb == ee {
		goto k
	}
	J = ee
	ad = bb
g:
	ef = ad & 255
	if J == ef {
		goto k
	}
	s = bj + base.B2i32(uint32(J) < uint32(ef))
L:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	ae = c + 12
	al = c + 24
	fd = m.G0
	f = fd - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if eg != 0 {
		goto aX
	}
	ct = base.B2i32(bk != 128)
aY:
	if uint32(s) <= uint32(ct) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ct
	eI = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+12) | eI
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+8) | eI
	m.StepsLeft = b - 1
	Fn197(m, 8623441, f+16, 22688996)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if l2&255 == 2 {
		ay = A
		az = o
		ar = p
		aA = B
		goto h
	}
	L = 1
	goto a
a0:
	P = *(*int64)(unsafe.Add(a, uint32(c)+24))
	eH = P | 2314885530818453536
	if base.B2i32((P+9187201950435737471)&(P+5063812098665367110|(-5787213827046133841-P))&(-2242545357980376864-eH|(eH+361700864190383365))&-9187201950435737472 != 0)|base.B2i32(9 < uint32((base.I32_wrap_i64(P)-48)&255))&base.B2i32(base.I64_clz(P)&120 == 32) != 0 {
		goto l
	}
	y = int64(uint64((P+4557430888798830399)&(-2676586395008836902-P))>>2)&2314885530818453536 | P
	if y&255 != 128 {
		goto aT
	}
	goto l
ag:
	if (ck|base.B2i32(cl < 0))&1 != 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(c+24+I))) = uint8(cl)
	if I == dR {
		goto a0
	}
	ck = 0
	I = I + 1
	goto F
aU:
	dU = 0
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if fc == 128 {
		s = dU
		goto L
	}
	cs = bz
	bj = dU
	goto M
e:
	if uint32(aa&255) < uint32(ab) {
		goto a1
	}
	d5 = cq
a2:
	cr = d5
	goto aW
a1:
	d5 = cp
	goto a2
a3:
	ax = 2
	an = A
	ao = o
	ap = p
	aq = B
	goto i
s:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bn
	el = c + 13
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	*(*uint16)(unsafe.Add(a, uint32(el))) = uint16(fh)
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	*(*uint8)(unsafe.Add(a, uint32(el)+2)) = uint8(fi)
	m.G0 = f + 32
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(al)+7)))
	fg = *(*int32)(unsafe.Add(a, uint32(al)+3))
	bm = ff
	bn = fg
	bo = 0
	goto s
a7:
	m.StepsLeft = b - 1
	Fn199(m, s, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	ct = t
	goto aY
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if eg != 0 {
		goto a8
	}
	if bk == 128 {
		goto a6
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+2)))
	m.StepsLeft = b - 1
	j = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto a9
	}
	if j == 0 {
		goto a4
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(j)+3)) = cu
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(ek)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bk)
	fC = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fC
ba:
	bm = 2
	bn = j
	bo = 1
	goto s
a8:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cu
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	if uint32(t) < uint32(s) {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn479(m, f+16)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cw = cv + s<<3
	if uint32(t) <= uint32(s) {
		goto N
	}
	eh = (t - s) << 3
	if eh == 0 {
		goto N
	}
	base.MemoryCopy(m, cw+8, cw, eh)
N:
	fA = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fA
	cx = 1
	bl = t + cx
	fe = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(fe) <= uint32(bl) {
		bm = bl
		bn = cv
		bo = cx
		goto s
	}
	ei = bl << 3
	m.StepsLeft = b - 1
	ej = Fn1064(m, cv, ei)
	a = m.M
	b = m.StepsLeft
	if ej != 0 {
		bm = bl
		bn = ej
		bo = cx
		goto s
	}
	m.StepsLeft = b - 1
	Fn191(m, 1, ei)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if j == 0 {
		goto a5
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(j)+11)) = cu
	*(*uint16)(unsafe.Add(a, uint32(j)+9)) = uint16(ek)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bk)
	fB = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(j))) = fB
	goto ba
t:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bt
	eA = c + 13
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	*(*uint16)(unsafe.Add(a, uint32(eA))) = uint16(fn)
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	*(*uint8)(unsafe.Add(a, uint32(eA)+2)) = uint8(fo)
	m.G0 = g + 32
	goto k
bb:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(am)+7)))
	fm = *(*int32)(unsafe.Add(a, uint32(am)+3))
	bs = fl
	bt = fm
	bu = 0
	goto t
be:
	m.StepsLeft = b - 1
	Fn199(m, u, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cz = v
	goto ad
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ev != 0 {
		goto bf
	}
	if bq == 128 {
		goto bd
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	m.StepsLeft = b - 1
	k = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto bg
	}
	if k == 0 {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(k)+3)) = cA
	*(*uint16)(unsafe.Add(a, uint32(k)+1)) = uint16(ez)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bq)
	fF = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fF
bh:
	bs = 2
	bt = k
	bu = 1
	goto t
bf:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	if uint32(v) < uint32(u) {
		goto be
	}
	m.StepsLeft = b - 1
	Fn479(m, g+16)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cC = cB + u<<3
	if uint32(v) <= uint32(u) {
		goto O
	}
	ew = (v - u) << 3
	if ew == 0 {
		goto O
	}
	base.MemoryCopy(m, cC+8, cC, ew)
O:
	fD = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(cC))) = fD
	cD = 1
	br = v + cD
	fk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(fk) <= uint32(br) {
		bs = br
		bt = cB
		bu = cD
		goto t
	}
	ex = br << 3
	m.StepsLeft = b - 1
	ey = Fn1064(m, cB, ex)
	a = m.M
	b = m.StepsLeft
	if ey != 0 {
		bs = br
		bt = ey
		bu = cD
		goto t
	}
	m.StepsLeft = b - 1
	Fn191(m, 1, ex)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if k == 0 {
		goto bc
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(k)+11)) = cA
	*(*uint16)(unsafe.Add(a, uint32(k)+9)) = uint16(ez)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bq)
	fE = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(k))) = fE
	goto bh
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1))) = bE
	ay = an
	az = ao
	ar = ap
	aA = aq
	goto h
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ej uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ek, c, bR, el, em, bS, en, eo, ep, eq, er, aw, es, et, t, eu int32
	var ev, ew, bT, ax, ex, ey, ez, z, eA, eB, bU, eC, bV, bW, eD, eE int32
	var bX, eF, eG, bY, ay, eH, bZ, eI, b0, eJ, b1, eK, eL, az, b2, eM int32
	var eN, b3, eO, b4, b5, b6, eP, e, eQ, b7, eR, aA, b8, eS, b9, ca int32
	var eT, eU, cb, cc, aB, aC, cd, eV, eW, ce, cf, A, aD, aE, aF, eX int32
	var aG, eY, cg, l, eZ, e0, e1, e2, p, B, e3, e4, e5, ch, e6, ci int32
	var aH, e7, e8, e9, fa, fb, cj, ck, fc, fd, fe, ff, fg, fh, fi, i int32
	var C, fj, fk, fl, cl, fm, cm, aI, fn, fo, fp, fq, fr, cn, co, fs int32
	var ft, fu, fv, fw, aJ, fx, fy, fz, D, fA, fB, cp, fC, cq, cr, fD int32
	var fE, cs, fF, fG, ct, cu, aK, fH, cv, fI, fJ, f, fK, cw, fL, aL int32
	var cx, fM, cy, cz, fN, fO, cA, cB, aM, aN, cC, fP, fQ, cD, cE, E int32
	var aO, aP, aQ, fR, aR, fS, cF, aS, cG, cH, aT, cI, fT, fU, cJ, cK int32
	var fV, cL, cM, fW, cN, aU, cO, fX, cP, cQ, fY, cR, fZ, aV, aW, cS int32
	var f0, f1, cT, cU, F, aX, aY, aZ, f2, a0, g, cV, cW, G, f3, H int32
	var I, cX, cY, a1, a2, f4, cZ, c0, f5, f6, f7, c1, f8, f9, c2, c3 int32
	var J, a3, u, a4, ga, a5, gb, gc, K, L, a6, gd, a7, a8, N, a9 int32
	var ge, c4, ba, c5, c6, gf, c7, c8, c9, bb, O, P, bc, Q, gg, bd int32
	var R, gh, S, da, db, be, dc, dd, T, gi, bf, bg, de, gj, df, bh int32
	var dg, dh, gk, di, dj, dk, U, bi, V, bj, W, gl, bk, X, gm, Y int32
	var dl, dm, gn, Z, gp, gq, aa, gr, bl, dn, do, ab, gs, bm, bn, dp int32
	var dq, dr, ac, gt, ds, bo, bp, bq, dt, br, bs, du, bt, k, gu, gv int32
	var d, bu, dv, gw, gx, dw, dx, gy, gz, gA, gB, gC, dy, dz, gD, gE int32
	var dA, gF, gG, dB, gH, bv, gI, dC, gJ, dD, gK, dE, gL, gM, bw, dF int32
	var gN, gO, dG, gP, bx, dH, by, gQ, gR, gS, bz, gT, gU, ad, gV, gW int32
	var dI, gX, ae, gY, gZ, g0, g1, g2, g3, bA, dJ, bB, g4, g5, g6, bC int32
	var g7, g8, af, g9, ha, dK, hb, ag, hc, hd, he, hf, hg, j, hh, hi int32
	var hj, hk, hl, dL, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var bD, hy, hz, hA, hB, dM, ah, dN, hC, hD, hE, hF, dO, hG, bE, hH int32
	var dP, hI, dQ, hJ, hK, hL, dR, dS, hM, hN, dT, hO, ai, hP, dU, aj int32
	var hQ, dV, hR, dW, dX, ak, dY, al, am, hS, hT, hU, n, hV, hW, q int32
	var v, hX, hY, dZ, hZ, h0, h1, d0, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var d1, d2, ia, ib, w, d3, ic, id, ie, d4, bF, d5, bG, an, d6, ig int32
	var bH, d7, ao, ih, bI, d8, r, ii, d9, bJ, bK, ap, ij, s, bL, ik int32
	var x, aq, bM, ea, eb, ar, il, ec, ed, as, y, ee, im, bN, ef, in int32
	var at, bO, bP, io, eg, au, eh, ip, bQ, iq, av, ir, o, ei, is, it int32
	var h int64
	_, _ = gK, hJ
	ek = m.G0
	c = ek - 688
	m.G0 = c
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1028))))
	el = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1032))))
	if bR == 0 {
		goto Q
	}
R:
	bS = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1032)), uint32(bS))
	en = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	eo = *(*int32)(unsafe.Add(a, uint32(l1+2308)))
	if eo == bS {
		goto x
	}
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if ep&1 != 0 {
		goto x
	}
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn6654(m, eq, c+88)
	a = m.M
	b = m.StepsLeft
x:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = l0 | 1
	*(*int64)(unsafe.Add(a, uint32(c)+676)) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	aw = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	es = *(*int32)(unsafe.Add(a, uint32(l2)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+4))
	m.StepsLeft = b - 1
	t = m.T0[et].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto S
	}
	b0 = c + 88
	base.MemoryFill(m, b0, int32(0), int32(582))
	m.StepsLeft = b - 1
	Fn2508(m, b0, l1, 28)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+664)))
	if eJ != 0 {
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	em = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1028)), uint32(em))
	goto R
a:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+676))
	if ei != 4 {
		goto T
	}
U:
	if bR == 0 {
		goto V
	}
W:
	it = base.B2i32(el != 0)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1032)), uint32(it))
	m.G0 = c + 688
	m.StepsLeft = b
	return o
c:
	dp = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, c+12, dp, dp)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw != dq {
		goto X
	}
Y:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if dr == 0 {
		goto o
	}
	ac = dr
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+34)))
	if gt == 0 {
		goto aa
	}
	bo = l0 + 68
	bp = c + 320
	bq = c + 280
	dt = c + 248
	br = c + 208
	bs = c + 184
	du = c + 152
	bt = c + 112
	k = ac
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if gv != l1 {
		goto h
	}
	d = c + 12
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bu
	dv = c + 16
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if gw&1 == bu {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	gz = Fn7120(m, dv, k, 0)
	a = m.M
	b = m.StepsLeft
	gA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch gA - 1 {
	case 0:
		goto p
	case 1:
		goto ad
	default:
	}
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if dE != 2 {
		goto ae
	}
	gL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if gL == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn6589(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bn == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(dg))) = bn
	goto c
A:
	do = dn << 2
	ab = *(*int32)(unsafe.Add(a, uint32(do+(c+92))))
	if ab == 0 {
		goto af
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(do+dg))) = ab
	bm = gs
	goto q
ag:
	if dk&dj == 0 {
		goto ah
	}
	bl = Y
	dn = bj + 3
	goto A
ai:
	gq = m.G0
	aa = gq - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX
	m.StepsLeft = b - 1
	gr = Fn10873(m, 8584077, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = gr
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gn = m.G0
	Z = gn - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV
	m.StepsLeft = b - 1
	gp = Fn10873(m, 8584077, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = gp
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dg = L + 4
	dh = 1
	gk = *(*int32)(unsafe.Add(a, uint32(L)))
	di = int32(uint32(gk) >> (uint(dh) % 32))
	if di == 0 {
		bl = bh
		dn = dh
		goto A
	}
	dj = 1
	dk = di + dj
	U = L + 12
	bi = bh
	V = c + 100
	bj = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if W == 0 {
		goto al
	}
	gl = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(U-4))) = W
	bk = gl
am:
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	if X == 0 {
		goto an
	}
	gm = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	Y = gm
ao:
	dl = 8
	dm = bj + 2
	if dm != dk&-2 {
		U = U + dl
		bi = Y
		V = V + dl
		bj = dm
		goto ak
	}
	goto ag
ap:
	gj = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	df = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = df
	bh = gj
	goto B
r:
	de = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw != de {
		goto aq
	}
ar:
	o = 0
	goto a
S:
	eu = *(*int32)(unsafe.Add(a, uint32(l2)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	m.StepsLeft = b - 1
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l2, t)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		goto c
	}
	bT = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ex = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	z = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(z)+792))
	*(*int32)(unsafe.Add(a, uint32(z)+792)) = eA + bT
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = z
	eB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eB
	m.StepsLeft = b - 1
	Fn4919(m, c+12, t)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(c)+680))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if bU == eC {
		goto as
	}
	bX = bU
at:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+676))
	*(*int32)(unsafe.Add(a, uint32(eF+bX<<2))) = t
	eG = *(*int32)(unsafe.Add(a, uint32(c)+680))
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = eG + 1
	bY = bT
au:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ax
	if ax != 0 {
		goto av
	}
	bZ = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bZ
	if ay != 0 {
		goto ax
	}
ay:
	if bY == 0 {
		goto r
	}
	goto c
as:
	bV = 1
	bW = 3
	m.StepsLeft = b - 1
	eD = Fn11042(m, c+672, bV, 2, bW, bW, 268435455, 4, bV)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		eE = *(*int32)(unsafe.Add(a, uint32(c)+680))
		bX = eE
		goto at
	}
	bY = 0
	goto au
av:
	eH = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bZ = eH
	goto aw
ax:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)+792))
	*(*int32)(unsafe.Add(a, uint32(ay)+792)) = eI - 1
	goto ay
i:
	if b1 == 0 {
		goto s
	}
	cg = c + 612
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c + 88
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+576)))
	if eZ != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+660)))
	if b1 == 0 {
		goto i
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+656)))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+648))
	az = eK + eL
	b2 = az & -1048576
	eM = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	if eN != 4 {
		goto i
	}
	b3 = b2 - -64
	eO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b3+int32(uint32(az)>>6)&16380-256)))))
	b4 = int32(uint32(az) >> 3)
	if int32(uint32(eO)>>(uint(b4)%32))&1 != 0 {
		goto i
	}
	b5 = 1
	b6 = b4&131071 + b5
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b3+int32(uint32(b6)>>3)&32764-256)))))
	if int32(uint32(eP)>>(uint(b6)%32))&b5 != 0 {
		goto i
	}
	e = c + 88
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+572)))
	if eQ != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	goto g
aC:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+664)))
	if eY != 0 {
		goto y
	}
	goto aB
aD:
	m.StepsLeft = b - 1
	Fn10874(m, aD, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn10874(m, aB, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+556))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+568)))
	aA = b7 + eR
	*(*uint16)(unsafe.Add(a, uint32(e)+568)) = uint16(aA)
	b8 = aA & 65535
	if uint32(b8) <= 4095 {
		goto aF
	}
	cb = aA
aG:
	if cb&65535 != 4096 {
		goto C
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+572)) = uint8(cc)
	aB = *(*int32)(unsafe.Add(a, uint32(e)+548))
	if 3 <= uint32(aB) {
		goto aE
	}
	aC = c + 612 + aB<<3
	cd = *(*int32)(unsafe.Add(a, uint32(aC)))
	eV = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if cd != eV {
		goto aH
	}
	ce = cc
aI:
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce
	cf = 3
	A = *(*int32)(unsafe.Add(a, uint32(e)+548))
	if uint32(A) <= uint32(cf) {
		goto aJ
	}
	aD = A
aK:
	aE = A
	aF = A<<3 + e + 524
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == aD {
		goto aD
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if eX == 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn2511(m, e)
	a = m.M
	b = m.StepsLeft
C:
	goto aC
aF:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+564)))
	if b8 != eS {
		goto C
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+566)))
	ca = b7 + b9
	*(*uint16)(unsafe.Add(a, uint32(e)+568)) = uint16(ca)
	eT = *(*int32)(unsafe.Add(a, uint32(e)+560))
	eU = *(*int32)(unsafe.Add(a, uint32(b9+eT)))
	*(*int32)(unsafe.Add(a, uint32(e)+564)) = eU
	cb = ca
	goto aG
aH:
	eW = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	ce = eW
	goto aI
aJ:
	aD = cf
	goto aK
aM:
	aG = aE + 1
	*(*int32)(unsafe.Add(a, uint32(e)+548)) = aG
	if aG != 3 {
		aE = aG
		aF = aF + 8
		goto aL
	}
	goto aN
aO:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+664)))
	if gd == 0 {
		goto r
	}
	a7 = 0
	a8 = c + 88
	N = *(*int32)(unsafe.Add(a, uint32(a8)))
	if N == a7 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+520))
	if a9 != 0 {
		goto aP
	}
	ba = a7
aQ:
	c5 = c + 92
	c6 = N + 4
	gf = *(*int32)(unsafe.Add(a, uint32(N)))
	c7 = int32(uint32(gf) >> 1)
	if c7 != 0 {
		goto aR
	}
	be = ba
	dc = 1
aS:
	dd = dc << 2
	T = *(*int32)(unsafe.Add(a, uint32(c5+dd)))
	if T == 0 {
		goto aT
	}
	gi = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(dd+c6))) = T
	bf = gi
E:
	bg = *(*int32)(unsafe.Add(a, uint32(c5)))
	if bg == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(c6))) = bg
D:
	goto r
s:
	L = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if L == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+608))
	if a6 != 0 {
		goto ap
	}
	bh = 0
	goto B
u:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+664)))
	if fJ == 0 {
		goto g
	}
	f = c + 88
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+572)))
	if fK != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if fe&3 != 0 {
		goto u
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l)+576)))
	if ff != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
az:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+572)))
	if e0 == 0 {
		goto aW
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+568)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l)+560))
	p = e1 + e2
	B = p & -1048576
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+968))
	if e4&-2 == 2 {
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e5 != 0 {
		goto d
	}
	ch = B - -64
	e6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch+int32(uint32(p)>>6)&16380-256)))))
	ci = int32(uint32(p) >> 3)
	if int32(uint32(e6)>>(uint(ci)%32))&1 != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)+32))
	e7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if e7 != 0 {
		goto aX
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if fb == 1 {
		goto d
	}
	cj = 1
	ck = ci&131071 + cj
	fc = 0
	fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch+int32(uint32(ck)>>3)&32764-256)))))
	if int32(uint32(fd)>>(uint(ck)%32))&cj == fc {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, p|7)
	a = m.M
	b = m.StepsLeft
d:
	goto F
aX:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, e8, p&-8, fa)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	fu = *(*int32)(unsafe.Add(a, uint32(l2)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	m.StepsLeft = b - 1
	fw = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, l2, i)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	D = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(D)+792))
	*(*int32)(unsafe.Add(a, uint32(D)+792)) = fA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = D
	fB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fB
	m.StepsLeft = b - 1
	Fn4919(m, c+12, i)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(c)+680))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+684))
	if cp == fC {
		goto aY
	}
	cs = cp
aZ:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+676))
	*(*int32)(unsafe.Add(a, uint32(fF+cs<<2))) = i
	fG = *(*int32)(unsafe.Add(a, uint32(c)+680))
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = fG + ct
	cu = ct
a0:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aJ
	if aJ != 0 {
		goto a1
	}
	cv = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cv
	if aK != 0 {
		goto a3
	}
a4:
	if cu == 0 {
		goto aO
	}
	goto u
a5:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+572)))
	if fg == 0 {
		goto a5
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(l)+568)))
	fi = *(*int32)(unsafe.Add(a, uint32(l)+560))
	i = fh + fi
	C = i & -1048576
	fj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+968))
	if fk&-2 == 2 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(C)))
	if fl != 0 {
		goto e
	}
	cl = C - -64
	fm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(i)>>6)&16380-256)))))
	cm = int32(uint32(i) >> 3)
	if int32(uint32(fm)>>(uint(cm)%32))&1 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)+8))))
	if fn != 0 {
		goto a6
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if fr == 1 {
		goto e
	}
	cn = 1
	co = cm&131071 + cn
	fs = 0
	ft = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(co)>>3)&32764-256)))))
	if int32(uint32(ft)>>(uint(co)%32))&cn == fs {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, i|7)
	a = m.M
	b = m.StepsLeft
e:
	goto G
a6:
	fo = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, fo, i&-8, fq)
	a = m.M
	b = m.StepsLeft
	goto G
aY:
	cq = 1
	cr = 3
	m.StepsLeft = b - 1
	fD = Fn11042(m, c+672, cq, 2, cr, cr, 268435455, 4, cq)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		cu = 0
		goto a0
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+680))
	cs = fE
	goto aZ
a1:
	fH = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cv = fH
	goto a2
a3:
	fI = *(*int32)(unsafe.Add(a, uint32(aK)+792))
	*(*int32)(unsafe.Add(a, uint32(aK)+792)) = fI - 1
	goto a4
a7:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+664)))
	if fS == 0 {
		goto g
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+660)))
	if cF == 0 {
		goto s
	}
	aS = cF
a8:
	ej++
	if ej&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+656)))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+648))
	aT = cG + cH
	cI = aT & -1048576
	fT = *(*int32)(unsafe.Add(a, uint32(cI)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if fU != 4 {
		goto t
	}
	cJ = int32(uint32(aT) >> 3)
	cK = cI - -64
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK+int32(uint32(aT)>>6)&16380-256)))))
	if int32(uint32(fV)>>(uint(cJ)%32))&1 != 0 {
		goto t
	}
	cL = 1
	cM = cJ&131071 + cL
	fW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK+int32(uint32(cM)>>3)&32764-256)))))
	if int32(uint32(fW)>>(uint(cM)%32))&cL != 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+644))
	aU = cG + cN
	*(*uint16)(unsafe.Add(a, uint32(c)+656)) = uint16(aU)
	cO = aU & 65535
	if uint32(cO) <= 4095 {
		goto a9
	}
	cR = aU
ba:
	if cR&65535 != 4096 {
		K = aS
		goto H
	}
	fZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+660)) = uint8(fZ)
	aV = *(*int32)(unsafe.Add(a, uint32(c)+636))
	if 3 <= uint32(aV) {
		goto aj
	}
	aW = cg + aV<<3
	cS = *(*int32)(unsafe.Add(a, uint32(aW)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cS == f0 {
		goto bb
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	cT = f1
bc:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cT
	cU = 3
	F = *(*int32)(unsafe.Add(a, uint32(c)+636))
	if uint32(F) <= uint32(cU) {
		goto bd
	}
	aX = F
be:
	aY = cg + F<<3
	aZ = F
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == aZ {
		goto ai
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if f2 == 0 {
		goto bg
	}
bh:
	g = c + 88
	cV = *(*int32)(unsafe.Add(a, uint32(g)+548))
	if cV == 3 {
		goto j
	}
	cW = c + 612
	G = cV
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3 <= uint32(G) {
		goto bj
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+572)))
	if f3 != 0 {
		goto bk
	}
	H = cW + G<<3
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+560)) = I
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[4]))))
	*(*int32)(unsafe.Add(a, uint32(g)+556)) = cY
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[5]))))
	*(*int32)(unsafe.Add(a, uint32(g)+552)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*uint16)(unsafe.Add(a, uint32(g)+568)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(g)+564)) = a2
	if a2&65535 != a1 {
		goto bl
	}
	cZ = int32(uint32(a2) >> 16)
	c0 = cZ + cY
	*(*uint16)(unsafe.Add(a, uint32(g)+568)) = uint16(c0)
	f5 = *(*int32)(unsafe.Add(a, uint32(I+cZ)))
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+572)) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(g)+564)) = f5
	if c0&65535 != 4096 {
		goto j
	}
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+572)) = uint8(f7)
	c1 = *(*int32)(unsafe.Add(a, uint32(H)))
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if c1 != f8 {
		goto bm
	}
	c2 = 0
bn:
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	c3 = 3
	J = *(*int32)(unsafe.Add(a, uint32(g)+548))
	if uint32(J) <= uint32(c3) {
		goto bo
	}
	a3 = J
bp:
	u = J
	a4 = cW + J<<3
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == a3 {
		goto br
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ga == 0 {
		goto bs
	}
	if u != 3 {
		G = u
		goto bi
	}
j:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+664)))
	if gb == 0 {
		goto g
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+660)))
	K = gc
H:
	if K&255 != 0 {
		aS = K
		goto a8
	}
	goto s
bt:
	m.StepsLeft = b - 1
	Fn10874(m, aO, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	m.StepsLeft = b - 1
	Fn10874(m, aM, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+556))
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+568)))
	aL = cw + fL
	*(*uint16)(unsafe.Add(a, uint32(f)+568)) = uint16(aL)
	cx = aL & 65535
	if uint32(cx) <= 4095 {
		goto bv
	}
	cA = aL
bw:
	if cA&65535 != 4096 {
		goto I
	}
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+572)) = uint8(cB)
	aM = *(*int32)(unsafe.Add(a, uint32(f)+548))
	if 3 <= uint32(aM) {
		goto bu
	}
	aN = c + 612 + aM<<3
	cC = *(*int32)(unsafe.Add(a, uint32(aN)))
	fP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if cC != fP {
		goto bx
	}
	cD = cB
by:
	*(*int32)(unsafe.Add(a, uint32(aN))) = cD
	cE = 3
	E = *(*int32)(unsafe.Add(a, uint32(f)+548))
	if uint32(E) <= uint32(cE) {
		goto bz
	}
	aO = E
bA:
	aP = E
	aQ = E<<3 + f + 524
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == aO {
		goto bt
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fR == 0 {
		goto bC
	}
bD:
	m.StepsLeft = b - 1
	Fn2511(m, f)
	a = m.M
	b = m.StepsLeft
I:
	goto a7
bv:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+564)))
	if cx != fM {
		goto I
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(f)+566)))
	cz = cw + cy
	*(*uint16)(unsafe.Add(a, uint32(f)+568)) = uint16(cz)
	fN = *(*int32)(unsafe.Add(a, uint32(f)+560))
	fO = *(*int32)(unsafe.Add(a, uint32(cy+fN)))
	*(*int32)(unsafe.Add(a, uint32(f)+564)) = fO
	cA = cz
	goto bw
bx:
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	cD = fQ
	goto by
bz:
	aO = cE
	goto bA
bC:
	aR = aP + 1
	*(*int32)(unsafe.Add(a, uint32(f)+548)) = aR
	if aR != 3 {
		aP = aR
		aQ = aQ + 8
		goto bB
	}
	goto bD
a9:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+652)))
	if cO != fX {
		K = aS
		goto H
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+654)))
	cQ = cN + cP
	*(*uint16)(unsafe.Add(a, uint32(c)+656)) = uint16(cQ)
	fY = *(*int32)(unsafe.Add(a, uint32(cP+cH)))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = fY
	cR = cQ
	goto ba
bb:
	cT = 0
	goto bc
bd:
	aX = cU
	goto be
bg:
	a0 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = a0
	if a0 != 3 {
		aY = aY + 8
		aZ = a0
		goto bf
	}
	goto bh
br:
	m.StepsLeft = b - 1
	Fn10874(m, a3, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn10874(m, G, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+572)) = uint8(f4)
	goto j
bm:
	f9 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c2 = f9
	goto bn
bo:
	a3 = c3
	goto bp
bs:
	a5 = u + 1
	*(*int32)(unsafe.Add(a, uint32(g)+548)) = a5
	if a5 != 3 {
		u = a5
		a4 = a4 + 8
		goto bq
	}
	goto j
aP:
	ge = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(a8)+520)) = c4
	ba = ge
	goto aQ
aR:
	c8 = 1
	c9 = c7 + c8
	bb = ba
	O = N + 8
	P = c + 100
	bc = a7
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if Q == 0 {
		goto bF
	}
	gg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	bd = gg
bG:
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	if R == 0 {
		goto bH
	}
	gh = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(O+4))) = R
	S = gh
bI:
	da = 8
	db = bc + 2
	if c9&-2 != db {
		bb = S
		O = O + da
		P = P + da
		bc = db
		goto bE
	}
	if c9&c8 == 0 {
		goto bJ
	}
	be = S
	dc = bc + 3
	goto aS
bF:
	bd = bb
	goto bG
bH:
	S = bd
	goto bI
bJ:
	bf = S
	goto E
aT:
	bf = be
	goto E
aq:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	goto ar
al:
	bk = bi
	goto am
an:
	Y = bk
	goto ao
ah:
	bm = Y
	goto q
af:
	bm = bl
	goto q
X:
	m.StepsLeft = b - 1
	Fn1062(m, dq)
	a = m.M
	b = m.StepsLeft
	goto Y
o:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+680))
	if dV != 0 {
		goto bK
	}
bL:
	bF = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+1756))
	if d5 == 0 {
		o = bF
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+1752))
	an = bG
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(an)))
	ig = *(*int32)(unsafe.Add(a, uint32(d6)+64))
	if ig == 0 {
		goto bN
	}
	d7 = an
	ao = d6
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	bI = ih
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	r = *(*int32)(unsafe.Add(a, uint32(d8)+864))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+856)))
	if r != 0 {
		goto bQ
	}
	d9 = 0
bR:
	bJ = d9 << 2
	bK = r + bJ
	ap = bK + bJ
	if r == 0 {
		goto bS
	}
	ij = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1 < uint32(ij) {
		x = bK
		aq = r
		goto v
	}
	s = r + 4
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = s + bJ
	if uint32(ap) <= uint32(bL) {
		x = bL
		aq = s
		goto v
	}
	ik = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ik) < 2 {
		s = s + 4
		goto bT
	}
	x = bL
	aq = s
v:
	if x != ap {
		goto bU
	}
bV:
	bN = bI + 4
	ef = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if uint32(ef) <= uint32(bN) {
		goto bW
	}
bX:
	at = 1
	bO = d7 + 4
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+1752))
	if uint32(bO) < uint32(bP) {
		o = at
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(l1)+1756))
	eg = bP + io<<2
	if uint32(eg) <= uint32(bO) {
		o = at
		goto a
	}
	au = bO
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(au)))
	ip = *(*int32)(unsafe.Add(a, uint32(eh)+64))
	if ip != 0 {
		d7 = au
		ao = eh
		goto bO
	}
	bQ = au + 4
	if uint32(bQ) < uint32(bP) {
		o = at
		goto a
	}
	if uint32(bQ) < uint32(eg) {
		au = bQ
		goto bY
	}
	o = at
	goto a
aa:
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ds != 0 {
		ac = ds
		goto Z
	}
	goto o
h:
	dU = k
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if aj == 0 {
		goto o
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+34)))
	if hQ == 0 {
		dU = aj
		goto bZ
	}
	k = aj
	goto ab
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bw = gM
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bw {
	case 0:
		goto h
	case 1:
		goto b1
	case 2:
		goto b2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gG != 8 {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	gH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if gI == 1 {
		goto b3
	}
	dD = dB
b4:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	gK = Fn7120(m, dv, dD, bv)
	a = m.M
	b = m.StepsLeft
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	gx = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(dw)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gx
	dx = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if dx == dw {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gy
	goto p
ad:
	gB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if gB != 0 {
		goto b
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if gC&1 == 0 {
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if gD == 1 {
		goto b5
	}
	dA = dy
b6:
	*(*int32)(unsafe.Add(a, uint32(gz))) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dA
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(gF)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	goto b
b5:
	*(*int32)(unsafe.Add(a, uint32(dy)+36)) = dz
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	dA = gE
	goto b6
b3:
	if bv != 0 {
		goto b7
	}
	dC = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(dB)+36)) = dC
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = gJ
	goto b4
b7:
	dC = bv | 1
	goto b8
z:
	goto b0
ae:
	if uint32(dE) < 2 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
K:
	switch dG {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch hx - 1 {
	case 0:
		goto cd
	case 1:
		goto ce
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if gN == 0 {
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dG = gO
	goto K
b1:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch dF - 3 {
	case 0, 5:
		goto h
	default:
		dG = dF
		goto K
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25432296
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+356)))
	if 3 <= uint32(hu) {
		goto b9
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c)+96))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	goto k
cf:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	dJ = bA & 3
	if 2 <= uint32(dJ) {
		goto ch
	}
	bC = bA & -4
	g7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC)))))
	if g7&1 != 0 {
		goto ci
	}
	af = bC
cj:
	g9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	if g9&1 != 0 {
		goto ck
	}
	dK = af
cl:
	hb = *(*int32)(unsafe.Add(a, uint32(dK+32)))
	ag = hb
L:
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	m.StepsLeft = b - 1
	he = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, l2, ag)
	a = m.M
	b = m.StepsLeft
	if he != 0 {
		goto cm
	}
cn:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(du))) = h
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(dt))) = h
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(bt))) = h
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = h
	j = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(bs))) = h
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = j
	hh = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = c + 88 | 4
	hi = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25432296
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hh
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(br))) = h
	*(*int64)(unsafe.Add(a, uint32(bq))) = h
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(bp))) = h
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 256
	*(*uint8)(unsafe.Add(a, uint32(c)+356)) = uint8(j)
	m.StepsLeft = b - 1
	Fn4940(m, c+88, c+16)
	a = m.M
	b = m.StepsLeft
	hj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hj == j {
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+304))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if uint32(hl) <= uint32(hk) {
		goto l
	}
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+328))
	hm = *(*int32)(unsafe.Add(a, uint32(l2)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+12))
	m.StepsLeft = b - 1
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, l2, dL)
	a = m.M
	b = m.StepsLeft
	if ho != 0 {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	Fn4946(m, c+88)
	a = m.M
	b = m.StepsLeft
	hr = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hr == 0 {
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+304))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if uint32(hs) < uint32(ht) {
		goto co
	}
	goto l
cc:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	dH = bx & 3
	if 2 <= uint32(dH) {
		goto cr
	}
	bz = bx & -4
	gT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	if gT&1 != 0 {
		goto cs
	}
	ad = bz
ct:
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if gV&1 != 0 {
		goto cu
	}
	dI = ad
cv:
	gX = *(*int32)(unsafe.Add(a, uint32(dI+32)))
	ae = gX
M:
	gY = *(*int32)(unsafe.Add(a, uint32(l2)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	m.StepsLeft = b - 1
	g0 = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, l2, ae)
	a = m.M
	b = m.StepsLeft
	if g0 == 0 {
		goto k
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(g1&-4)+152)) = uint8(g2)
	goto k
cr:
	if dH == 3 {
		goto cg
	}
	by = bx & -4
	gQ = 0
	gR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)))))
	if gR&1 == gQ {
		ae = by
		goto M
	}
	gS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)))))
	ae = gS & -8
	goto M
cs:
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	ad = gU & -8
	goto ct
cu:
	gW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	dI = gW & -8
	goto cv
ch:
	if dJ == 3 {
		goto cf
	}
	bB = bA & -4
	g4 = 0
	g5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	if g5&1 == g4 {
		ag = bB
		goto L
	}
	g6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	ag = g6 & -8
	goto L
ci:
	g8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC)))))
	af = g8 & -8
	goto cj
ck:
	ha = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	dK = ha & -8
	goto cl
cm:
	hf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hg = 1
	*(*uint8)(unsafe.Add(a, uint32(hf&-4)+152)) = uint8(hg)
	goto cn
cp:
	hp = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(hp&-4)+152)) = uint8(hq)
	goto cq
cw:
	if uint32(ai) < 2 {
		bw = ai
		goto J
	}
	goto ca
N:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ai != 2 {
		goto cw
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if hP != 0 {
		goto k
	}
	bw = ai
	goto J
f:
	hE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch hE - 1 {
	case 0:
		goto cx
	case 1:
		goto cy
	default:
	}
m:
	goto N
O:
	m.StepsLeft = b - 1
	Fn4934(m, bD)
	a = m.M
	b = m.StepsLeft
	goto f
ce:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, c+16, hD)
	a = m.M
	b = m.StepsLeft
	goto f
cd:
	bD = c + 16
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if hy != 1 {
		goto O
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch hz {
	case 0, 1:
		dM = bD
	default:
		goto O
	case 7:
		goto cz
	}
cA:
	ah = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.StepsLeft = b - 1
	Fn4934(m, bD)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	hC = *(*int32)(unsafe.Add(a, uint32(dN)+36))
	if hC == ah {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(dN)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(ah-4))) = 9
	goto f
cz:
	hA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+120))
	dM = hB + 20
	goto cA
cy:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if hK != 0 {
		goto m
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if hL&1 == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+60))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if hM == 1 {
		goto cB
	}
	dT = dR
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dT
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	hO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(hO)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	goto m
cx:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hF != 8 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	hG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if hH == 1 {
		goto cD
	}
	dQ = dO
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	hJ = Fn7120(m, c+16, dQ, bE)
	a = m.M
	b = m.StepsLeft
	goto N
cD:
	if bE != 0 {
		goto cF
	}
	dP = 0
cG:
	*(*int32)(unsafe.Add(a, uint32(dO)+36)) = dP
	hI = *(*int32)(unsafe.Add(a, uint32(d)))
	dQ = hI
	goto cE
cF:
	dP = bE | 1
	goto cG
cB:
	*(*int32)(unsafe.Add(a, uint32(dR)+36)) = dS
	hN = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = hN
	goto cC
cH:
	iq = m.G0
	av = iq - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(av))) = ak
	m.StepsLeft = b - 1
	ir = Fn10873(m, 8584077, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ir
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+676))
	dW = 0
	dX = hR
	ak = dW
	dY = dV
	al = dW
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(dX+al)))
	hS = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS&-4)+152)))
	if hT == 0 {
		goto cJ
	}
	w = dY
cK:
	if uint32(w) <= uint32(ak) {
		goto cH
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+676))
	ic = *(*int32)(unsafe.Add(a, uint32(d3+al)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(id&-4)+152)) = uint8(ie)
	d4 = ak + 1
	if uint32(d4) < uint32(w) {
		dX = d3
		ak = d4
		dY = w
		al = al + 4
		goto cI
	}
	goto bL
cJ:
	hU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	n = Fn4980(m, hU&-4, am)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, uint32(er+840)+16))
	if hV == 2 {
		goto w
	}
	hW = *(*int32)(unsafe.Add(a, uint32(am&-1048576)+32))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if q == 0 {
		goto n
	}
	v = q & -1048576
	hX = *(*int32)(unsafe.Add(a, uint32(v)))
	if hX == 0 {
		goto cL
	}
	hY = *(*int32)(unsafe.Add(a, uint32(q-8)))
	dZ = hY & -4
cM:
	hZ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hZ)+8))))
	if h0 == 0 {
		goto n
	}
	h1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(h1)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+16)))
	if h2 == 1 {
		goto cN
	}
cO:
	h7 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, h7, q, h9)
	a = m.M
	b = m.StepsLeft
n:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	d2 = hW + 996
	if n&1048575 == d1 {
		goto cP
	}
	ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n&-1048576|int32(uint32(n)>>17)&4)+192))))
	if int32(uint32(ia)>>(uint(int32(uint32(n)>>14))%32))&1 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3417(m, d2, n)
	a = m.M
	b = m.StepsLeft
w:
	ib = *(*int32)(unsafe.Add(a, uint32(c)+680))
	w = ib
	goto cK
cL:
	dZ = v + 32
	goto cM
cN:
	h3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+68))
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+172)))
	if h4 != h6 {
		goto n
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn3416(m, d2, n)
	a = m.M
	b = m.StepsLeft
	goto w
bN:
	bH = an + 4
	if uint32(bH) < uint32(bG) {
		o = bF
		goto a
	}
	if uint32(bH) < uint32(bG+d5<<2) {
		an = bH
		goto bM
	}
	o = bF
	goto a
bQ:
	d9 = int32(1) << (uint(32-ii) % 32)
	goto bR
bS:
	x = bK
	aq = 0
	goto v
bU:
	bM = x
	ea = aq
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bM)))
	ar = *(*int32)(unsafe.Add(a, uint32(eb)+136))
	if ar == 0 {
		goto P
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if il != 0 {
		goto P
	}
	ec = 1
	m.StepsLeft = b - 1
	Fn7115(m, ar, eb, ec)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(ar)+8)) = uint8(ec)
P:
	ed = 4
	as = ea + ed
	y = bM + ed
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ap) <= uint32(y) {
		goto cS
	}
	ee = 4
	im = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(im) < 2 {
		as = as + ee
		y = y + ee
		goto cR
	}
cS:
	if y != ap {
		bM = y
		ea = as
		goto cQ
	}
	goto bV
bW:
	in = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	if uint32(bN) < uint32(ef+in<<2) {
		bI = bN
		goto bP
	}
	goto bX
T:
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	is = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+1028)), uint32(is))
	goto W
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cT, c, Y, a3, cU, cV, g, cW, cX, cY, a4, cZ, c0, a5, c1 int32
	var c2, c3, c4, D, E, Z, a6, c5, c6, a7, a8, a9, F, ba, c7, aa int32
	var G, c8, c9, H, ab, bb, bc, da, bd, db, n, dc, dd, be, bf, bg int32
	var bh, bi, bj, bk, bl, de, df, dg, bm, dh, di, dj, bn, bo, dk, dl int32
	var dm, bp, dn, do, dp, u, dq, dr, ds, bq, ac, dt, br, du, I, dv int32
	var dw, bs, dx, ad, bt, dy, dz, dA, dB, dC, dD, bu, J, dE, dF, bv int32
	var dG, dH, ae, dI, af, bw, dJ, dK, dL, bx, dM, by, dN, dO, dP, ag int32
	var dQ, dR, K, dS, dT, s, bz, bA, L, dU, ah, dV, dW, ai, dX, N int32
	var aj, bB, dY, dZ, d0, bC, d1, d2, d3, ak, d4, al, bD, d5, d6, d7 int32
	var bE, d8, d9, ea, eb, am, ec, ed, bF, an, bG, ee, ef, eg, eh, ei int32
	var bH, ej, ek, bI, bJ, el, v, bK, l, em, en, ao, bL, eo, ep, ap int32
	var eq, aq, bM, er, es, et, bN, eu, ev, bO, ar, ew, ex, ey, bP, ez int32
	var O, t, eA, eB, eC, w, o, bQ, e, eD, bR, eE, eF, bS, eG, bT int32
	var p, x, as, bU, eH, eI, eJ, bV, eK, eL, eM, at, eN, au, bW, eO int32
	var eP, eQ, bX, eR, eS, eT, av, eU, eV, bY, P, bZ, eW, eX, eY, b0 int32
	var eZ, e0, e1, aw, e2, e3, b1, b2, ax, e4, e5, q, e6, e7, e8, ay int32
	var b3, e9, fa, fb, fc, fd, b4, fe, b5, ff, fg, fh, az, fi, aA, b6 int32
	var fj, fk, fl, fm, fn, b7, fo, fp, fq, aB, fr, aC, b8, fs, ft, fu int32
	var fv, fw, b9, fx, fy, ca, fz, aD, cb, fA, fB, fC, fD, fE, cc, fF int32
	var cd, fG, fH, ce, fI, fJ, fK, cf, fL, aE, fM, fN, fO, fP, aF, cg int32
	var fQ, fR, fS, fT, fU, ch, fV, ci, fW, fX, cj, fY, y, aG, ck, fZ int32
	var f0, f1, cl, f2, f3, f4, aH, f5, aI, cm, f6, f7, f8, cn, f9, ga int32
	var gb, aJ, gc, gd, co, Q, cp, ge, gf, gg, cq, gh, gi, gj, aK, gk int32
	var gl, cr, cs, aL, gm, gn, r, R, ct, gp, gq, gr, gs, gt, cu, gu int32
	var gv, gw, aM, gx, gy, cv, cw, cx, aN, cy, gz, gA, gB, gC, gD, cz int32
	var gE, gF, gG, aO, gH, aP, cA, gI, gJ, gK, gL, gM, cB, gN, gO, gP int32
	var gQ, aQ, gR, aR, cC, gS, gT, gU, gV, gW, cD, gX, gY, gZ, aS, g0 int32
	var aT, cE, g1, g2, g3, g4, g5, cF, g6, cG, g7, g8, g9, aU, ha, z int32
	var f, hb, aV, cH, i, aW, cI, hc, hd, he, hf, hg, cJ, hh, hi, hj int32
	var aX, hk, A, hl, hm, hn, cK, ho, k, aY, cL, hp, hq, hr, hs, ht int32
	var cM, hu, hv, hw, aZ, a0, hx, B, S, hy, cN, hz, C, cO, hA, hB int32
	var a1, hC, hD, T, hE, U, hF, cP, hG, hH, cQ, V, hI, hJ, hK, hL int32
	var hM, hN, a2, hO, hP, cR, W, hQ, hR, hS, hT, hU, hV, d, hW, cS int32
	var X, hX, hY, h int32
	var hZ, h0 float64
	j = 0
	cT = m.G0
	c = cT - 656
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a3 = Y + 1
	if a3 < j {
		goto I
	}
	g = l0 + 12
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y == cW {
		goto J
	}
	a4 = a3
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a4
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c0 = 103
	*(*uint8)(unsafe.Add(a, uint32(cZ+Y))) = uint8(c0)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(c1) < uint32(a5) {
		goto L
	}
M:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(c2) < 2 {
		v = j
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c3-12))))
	if c4 != 1097 {
		v = j
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if D != 0 {
		goto N
	}
O:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+130)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 274877906944
	ba = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ba
	base.MemoryFill(m, c+132, F, int32(524))
	c7 = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+129)) = uint8(c7)
	if D == F {
		goto k
	}
	aa = c + 144
	G = D
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	switch c8 - 1097 {
	case 0:
		goto k
	case 1:
		n = 536871281
		goto x
	default:
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if H&-268435456 != 268435456 {
		n = H
		goto x
	}
	ab = H & 268435455
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+276))
	if uint32(bc) <= uint32(ab) {
		goto Q
	}
	da = *(*int32)(unsafe.Add(a, uint32(bb)+272))
	bd = *(*int32)(unsafe.Add(a, uint32(da+ab<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = db | 6
	n = H
x:
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = base.I64_extend_i32_u(n) | 4294967296
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+130)))
	if dc&1 != 0 {
		goto l
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if dd&1 != 0 {
		goto l
	}
	be = 511
	bf = int32(uint32(n)>>19) & be
	bg = 1
	bh = 7
	bi = bg << (uint(int32(uint32(n)>>16)&bh) % 32)
	bj = bg << (uint(n&bh) % 32)
	bk = aa + int32(uint32(n)>>3)&be
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if bj&bl == 0 {
		goto y
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bf+aa))))
	if bi&de == 0 {
		goto y
	}
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(df)
l:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dj + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bo == dk {
		goto R
	}
	bp = bo
S:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	do = 4
	*(*uint8)(unsafe.Add(a, uint32(bp+dn))) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	u = dp + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	dq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(dq-u) <= 3 {
		goto T
	}
	bq = u
U:
	ac = bq + 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	if uint32(u) < uint32(ac) {
		goto V
	}
	du = m.G0
	I = du - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	m.StepsLeft = b - 1
	dv = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 656
	m.StepsLeft = b
	return h
I:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(cU)+74)) = uint8(cV)
	h = j
	goto b
J:
	m.StepsLeft = b - 1
	cX = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		h = j
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a4 = cY + 1
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = a5
	goto M
m:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hY = 1
	*(*uint8)(unsafe.Add(a, uint32(hX)+74)) = uint8(hY)
	h = 0
	goto b
g:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bK == 0 {
		goto W
	}
	l = bK
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32((em-1097)&65535) <= 1 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if eo != 1033 {
		O = 0
		t = ao
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	ap = 0
	m.StepsLeft = b - 1
	eq = Fn3021(m, l0, ep, ap, ap)
	a = m.M
	b = m.StepsLeft
	if eq == ap {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = aq + 1
	if bM < 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aq == et {
		goto ab
	}
	bO = bM
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bO
	ar = 1
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = ew + ar
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ey = 49
	*(*uint8)(unsafe.Add(a, uint32(ex+aq))) = uint8(ey)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bP) <= uint32(ez) {
		O = ar
		t = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bP
	O = ar
	t = ao
n:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if eA == 1148 {
		goto ad
	}
	w = t
	o = 0
ae:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(bQ)
	e = 1
	m.StepsLeft = b - 1
	eD = Fn3047(m, l0, w, l2, c+12)
	a = m.M
	b = m.StepsLeft
	if eD == bQ {
		d = e
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	switch bR {
	case 0:
		p = bR
		goto f
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bA = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bA == 0 {
		goto z
	}
	L = bA
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	switch dU - 1097 {
	case 0:
		goto z
	case 1:
		N = 536871281
		goto p
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	switch dV - 1031 {
	case 0, 5:
		goto ak
	default:
	case 3:
		goto al
	}
q:
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bF != 0 {
		L = bF
		goto aj
	}
z:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bG = an + 1
	if bG < 0 {
		goto am
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if an == eg {
		goto an
	}
	bH = bG
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bH
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ek = 231
	*(*uint8)(unsafe.Add(a, uint32(ej+an))) = uint8(ek)
	bI = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bJ) <= uint32(el) {
		v = bI
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bJ
	v = bI
	goto g
c:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ba != bz {
		goto ap
	}
aq:
	if s != 0 {
		goto o
	}
	h = 0
	goto b
ar:
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+73)) = uint8(dT)
	s = j
	goto c
Q:
	dR = m.G0
	K = dR - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(K))) = ab
	m.StepsLeft = b - 1
	dS = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = dS
	base.Wasm_trap_unreachable()
	for {
	}
A:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bw = af + 2
	if bw < 0 {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dJ-af) <= 1 {
		goto as
	}
	bx = bw
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bx
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = dM + by
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dO = 1082
	*(*uint16)(unsafe.Add(a, uint32(dN+af))) = uint16(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ag = dP + by
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ag
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ag) <= uint32(dQ) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ag
	goto o
N:
	E = D
	Z = j
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if a6 != 1097 {
		goto av
	}
	a9 = Z
aw:
	if 256 < uint32(a9) {
		goto A
	}
	goto O
av:
	if a6 == 1098 {
		goto ax
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	switch c6 - 1031 {
	case 0, 5:
	default:
		goto A
	}
ax:
	a7 = Z + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a8 != 0 {
		E = a8
		Z = a7
		goto au
	}
	a9 = a7
	goto aw
k:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	m.StepsLeft = b - 1
	dx = Fn3017(m, l0, c+52, c+12)
	a = m.M
	b = m.StepsLeft
	if dx == bs {
		s = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = ad + 5
	if bt < 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dB-ad) <= 4 {
		goto az
	}
	bu = bt
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu
	J = 1
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = dE + J
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = dF + ad
	*(*int32)(unsafe.Add(a, uint32(bv)+1)) = dA
	dG = 59
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ae = dH + J
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ae
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ae) <= uint32(dI) {
		s = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ae
	s = J
	goto c
aB:
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+73)) = uint8(dw)
	s = j
	goto c
y:
	dg = int32(int64(bj) | int64(bl))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(dg)
	bm = bf + aa
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	di = int32(int64(dh) | int64(bi))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(di)
	goto l
R:
	m.StepsLeft = b - 1
	dl = Fn11088(m, c+52, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dl == 0 {
		goto ar
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = dm
	goto S
T:
	m.StepsLeft = b - 1
	dr = Fn11088(m, c+52, 4, 128)
	a = m.M
	b = m.StepsLeft
	if dr == 0 {
		goto aB
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bq = ds
	goto U
V:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dt+u))) = n
	br = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if br == 0 {
		goto k
	}
	G = br
	goto P
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(dy)+74)) = uint8(dz)
	s = j
	goto c
az:
	m.StepsLeft = b - 1
	dC = Fn11124(m, g, 5, 128)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		s = j
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bu = dD + 5
	goto aA
as:
	m.StepsLeft = b - 1
	dK = Fn11124(m, g, 2, 128)
	a = m.M
	b = m.StepsLeft
	if dK != 0 {
		dL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bx = dL + 2
		goto at
	}
	h = 0
	goto b
ap:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto aq
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = aj + 1
	if bB < 0 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj == dY {
		goto aC
	}
	bC = bB
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bC
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d1+aj))) = uint8(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ak = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ak
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(d4) < uint32(ak) {
		goto aE
	}
aF:
	if N == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	ed = Fn3011(m, l0, 62, N)
	a = m.M
	b = m.StepsLeft
	if ed != 0 {
		goto q
	}
	h = 0
	goto b
al:
	ai = 0
	hZ = *(*float64)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	dX = Fn3000(m, l0, hZ)
	a = m.M
	b = m.StepsLeft
	if dX == ai {
		h = ai
		goto b
	}
	N = ai
	goto p
ak:
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	N = dW
	goto p
aC:
	m.StepsLeft = b - 1
	dZ = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dZ != 0 {
		d0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bC = d0 + 1
		goto aD
	}
	h = 0
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ak
	goto aF
aG:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bD = al + 1
	if bD < 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al == d5 {
		goto aH
	}
	bE = bD
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bE
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = d8 + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ea = 65
	*(*uint8)(unsafe.Add(a, uint32(d9+al))) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	am = eb - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = am
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(am) <= uint32(ec) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = am
	goto q
aH:
	m.StepsLeft = b - 1
	d6 = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		d7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bE = d7 + 1
		goto aI
	}
	h = 0
	goto b
am:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(ee)+74)) = uint8(ef)
	h = 0
	goto b
an:
	m.StepsLeft = b - 1
	eh = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eh != 0 {
		ei = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bH = ei + 1
		goto ao
	}
	h = 0
	goto b
W:
	h = 1
	goto b
aJ:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = base.B2i32(X == 6)
	goto b
aK:
	X = 6
	goto h
Y:
	en = *(*int32)(unsafe.Add(a, uint32(l)+16))
	O = 0
	t = en
	goto n
Z:
	X = 1
	goto h
aa:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(er)+74)) = uint8(es)
	h = 0
	goto b
ab:
	bN = 1
	m.StepsLeft = b - 1
	eu = Fn11124(m, g, bN, 128)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		X = bN
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bO = ev + 1
	goto ac
ad:
	eB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	w = eC
	o = eB
	goto ae
a:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if 5 <= uint32(hW) {
		goto aJ
	}
	if d != 0 {
		X = d
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cS != 0 {
		l = cS
		goto X
	}
	goto aK
f:
	x = O + p
	if x|0 == 0 {
		goto aL
	}
	if base.B2i32(x != 1)|1 == 0 {
		goto aM
	}
	if 16777215 < uint32(x) {
		goto aN
	}
	eV = int32(uint32(x) >> 16)
	bY = 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bZ = P + 4
	if bZ < 0 {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(eW-P) <= 3 {
		goto aP
	}
	b0 = bZ
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b0
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e0 = 230
	*(*uint8)(unsafe.Add(a, uint32(eZ+P))) = uint8(e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aw = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aw
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(e2) < uint32(aw) {
		goto aR
	}
aS:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b1 = e3 + P
	*(*uint16)(unsafe.Add(a, uint32(b1)+1)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(b1+3))) = uint8(eV)
	b2 = bY - 1
	if b2 != 0 {
		bY = b2
		goto aO
	}
B:
	q = 1
d:
	if q == 0 {
		d = e
		goto a
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	switch e6 - 1097 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	switch fM - 1031 {
	case 0, 5:
		goto aV
	default:
	case 3:
		goto aW
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = aF + 2
	if cg < 0 {
		goto aX
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(fS-aF) <= 1 {
		goto aY
	}
	ch = cg
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ch
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ci = fV + aF
	fW = p + 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+1)) = uint8(fW)
	fX = 232
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(fX)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fY) < uint32(cj) {
		goto a0
	}
a1:
	if v == 0 {
		goto s
	}
	y = p + 3
	if y|0 == 0 {
		goto a2
	}
	if base.B2i32(y != 1)|1 == 0 {
		goto a3
	}
	if 16777215 < uint32(y) {
		goto a4
	}
	gd = int32(uint32(y) >> 16)
	co = 1
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cp = Q + 4
	if cp < 0 {
		goto t
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ge-Q) <= 3 {
		goto a6
	}
	cq = cp
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cq
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gi = 230
	*(*uint8)(unsafe.Add(a, uint32(gh+Q))) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aK = gj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aK
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(gk) < uint32(aK) {
		goto a8
	}
a9:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = gl + Q
	*(*uint16)(unsafe.Add(a, uint32(cr)+1)) = uint16(y)
	*(*uint8)(unsafe.Add(a, uint32(cr+3))) = uint8(gd)
	cs = co - 1
	if cs != 0 {
		co = cs
		goto a5
	}
C:
	r = 1
e:
	if r == 0 {
		d = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = R + 4
	if ct < 0 {
		goto ba
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(gr-R) <= 3 {
		goto bb
	}
	cu = ct
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cu
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gv = 230
	*(*uint8)(unsafe.Add(a, uint32(gu+R))) = uint8(gv)
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aM = gw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aM
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(gx) < uint32(aM) {
		goto bd
	}
be:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cv = gy + R
	cw = 1
	*(*uint16)(unsafe.Add(a, uint32(cv)+1)) = uint16(cw)
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(cv+3))) = uint8(cx)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cy = aN + cw
	if cy < cx {
		goto bf
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aN == gB {
		goto bg
	}
	cz = cy
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cz
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(gE+aN))) = uint8(gF)
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aO = gG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aO
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(gH) < uint32(aO) {
		goto bi
	}
bj:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cA = aP + 1
	if cA < 0 {
		goto bk
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP == gK {
		goto bl
	}
	cB = cA
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cB
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = gN + 1
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gP = 65
	*(*uint8)(unsafe.Add(a, uint32(gO+aP))) = uint8(gP)
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aQ = gQ - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aQ
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(gR) < uint32(aQ) {
		goto bn
	}
bo:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cC = aR + 1
	if cC < 0 {
		goto bp
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aR == gU {
		goto bq
	}
	cD = cC
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cD
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gY = 226
	*(*uint8)(unsafe.Add(a, uint32(gX+aR))) = uint8(gY)
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aS = gZ - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aS
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aS) <= uint32(g0) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aS
s:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cE = aT + 1
	if cE < 0 {
		goto bs
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT == g3 {
		goto bt
	}
	cF = cE
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cF
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	cG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = g6 + cG
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g8 = 77
	*(*uint8)(unsafe.Add(a, uint32(g7+aT))) = uint8(g8)
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aU = g9 - cG
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aU
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aU) <= uint32(ha) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aU
u:
	if o != 0 {
		goto bv
	}
bw:
	m.StepsLeft = b - 1
	hV = Fn3048(m, l0, w, l2, c+12)
	a = m.M
	b = m.StepsLeft
	d = hV ^ 1
	goto a
ai:
	p = 2
	goto f
ah:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eG != 0 {
		goto bx
	}
	bT = 3
by:
	p = bT
	goto f
ag:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eF != 0 {
		goto bz
	}
	bS = 2
bA:
	p = bS
	goto f
af:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	p = eE
	goto f
bz:
	bS = 1
	goto bA
bx:
	bT = 2
	goto by
r:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e4)+74)) = uint8(e5)
	q = 0
	goto d
aN:
	ax = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, ax, 293, ax)
	a = m.M
	b = m.StepsLeft
	q = ax
	goto d
aL:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bU = as + 1
	if bU < 0 {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if as == eH {
		goto bB
	}
	bV = bU
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bV
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eL = 228
	*(*uint8)(unsafe.Add(a, uint32(eK+as))) = uint8(eL)
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	at = eM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = at
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(at) <= uint32(eN) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = at
	q = 1
	goto d
bB:
	m.StepsLeft = b - 1
	eI = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if eI != 0 {
		eJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bV = eJ + 1
		goto bC
	}
	q = 0
	goto d
aM:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bW = au + 1
	if bW < 0 {
		goto r
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au == eO {
		goto bD
	}
	bX = bW
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bX
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eS = 229
	*(*uint8)(unsafe.Add(a, uint32(eR+au))) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	av = eT + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = av
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(av) <= uint32(eU) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = av
	q = 1
	goto d
bD:
	m.StepsLeft = b - 1
	eP = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if eP != 0 {
		eQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bX = eQ + 1
		goto bE
	}
	q = 0
	goto d
aP:
	m.StepsLeft = b - 1
	eX = Fn2959(m, l0+12, 4)
	a = m.M
	b = m.StepsLeft
	if eX != 0 {
		eY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		b0 = eY + 4
		goto aQ
	}
	q = 0
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aw
	goto aS
aU:
	m.StepsLeft = b - 1
	fL = Fn3011(m, l0, 76, 536871281)
	a = m.M
	b = m.StepsLeft
	if fL != 0 {
		goto u
	}
	d = e
	goto a
aT:
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	e8 = Fn2985(m, l0, e7)
	a = m.M
	b = m.StepsLeft
	if e8 == 0 {
		d = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b3 = ay + 2
	if b3 < 0 {
		goto bF
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(fb-ay) <= 1 {
		goto bG
	}
	b4 = b3
bH:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b4
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = fe + b5
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fg = 1082
	*(*uint16)(unsafe.Add(a, uint32(ff+ay))) = uint16(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	az = fh + b5
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = az
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fi) < uint32(az) {
		goto bI
	}
bJ:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b6 = aA + 1
	if b6 < 0 {
		goto bK
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aA == fl {
		goto bL
	}
	b7 = b6
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b7
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fp = 228
	*(*uint8)(unsafe.Add(a, uint32(fo+aA))) = uint8(fp)
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aB = fq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aB
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fr) < uint32(aB) {
		goto bN
	}
bO:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = aC + 2
	if b8 < 0 {
		goto bP
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(fu-aC) <= 1 {
		goto bQ
	}
	b9 = b8
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b9
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fy = 744
	*(*uint16)(unsafe.Add(a, uint32(fx+aC))) = uint16(fy)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fz) < uint32(ca) {
		goto bS
	}
bT:
	if v == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cb = aD + 2
	if cb < 0 {
		goto bU
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(fC-aD) <= 1 {
		goto bV
	}
	cc = cb
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cc
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = fF + aD
	fG = p + 4
	*(*uint8)(unsafe.Add(a, uint32(cd)+1)) = uint8(fG)
	fH = 232
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(fH)
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ce) <= uint32(fI) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ce
D:
	m.StepsLeft = b - 1
	fJ = Fn3059(m, l0, base.B2i32(v == 0))
	a = m.M
	b = m.StepsLeft
	if fJ == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	fK = Fn3048(m, l0, w, l2, c+12)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		goto bX
	}
	cf = 1
bY:
	d = cf
	goto a
bF:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(e9)+74)) = uint8(fa)
	d = e
	goto a
bG:
	m.StepsLeft = b - 1
	fc = Fn11124(m, g, 2, 128)
	a = m.M
	b = m.StepsLeft
	if fc == 0 {
		d = e
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b4 = fd + 2
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = az
	goto bJ
bK:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(fj)+74)) = uint8(fk)
	d = e
	goto a
bL:
	m.StepsLeft = b - 1
	fm = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		d = e
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b7 = fn + 1
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aB
	goto bO
bP:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(fs)+74)) = uint8(ft)
	d = e
	goto a
bQ:
	m.StepsLeft = b - 1
	fv = Fn11124(m, g, 2, 128)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		d = e
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b9 = fw + 2
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ca
	goto bT
bU:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(fA)+74)) = uint8(fB)
	d = e
	goto a
bV:
	m.StepsLeft = b - 1
	fD = Fn11124(m, g, 2, 128)
	a = m.M
	b = m.StepsLeft
	if fD == 0 {
		d = e
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cc = fE + 2
	goto bW
bX:
	cf = 6
	goto bY
aW:
	h0 = *(*float64)(unsafe.Add(a, uint32(aE)+16))
	m.StepsLeft = b - 1
	fP = Fn3000(m, l0, h0)
	a = m.M
	b = m.StepsLeft
	if fP != 0 {
		goto s
	}
	d = e
	goto a
aV:
	fN = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	m.StepsLeft = b - 1
	fO = Fn3011(m, l0, 76, fN)
	a = m.M
	b = m.StepsLeft
	if fO != 0 {
		goto u
	}
	d = e
	goto a
aX:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ)+74)) = uint8(fR)
	d = e
	goto a
aY:
	m.StepsLeft = b - 1
	fT = Fn11124(m, g, 2, 128)
	a = m.M
	b = m.StepsLeft
	if fT == 0 {
		d = e
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ch = fU + 2
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cj
	goto a1
t:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(gm)+74)) = uint8(gn)
	r = 0
	goto e
a4:
	aL = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, aL, 293, aL)
	a = m.M
	b = m.StepsLeft
	r = aL
	goto e
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ck = aG + 1
	if ck < 0 {
		goto t
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aG == fZ {
		goto bZ
	}
	cl = ck
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cl
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f3 = 228
	*(*uint8)(unsafe.Add(a, uint32(f2+aG))) = uint8(f3)
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aH = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aH
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aH) <= uint32(f5) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aH
	r = 1
	goto e
bZ:
	m.StepsLeft = b - 1
	f0 = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if f0 != 0 {
		f1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		cl = f1 + 1
		goto b0
	}
	r = 0
	goto e
a3:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cm = aI + 1
	if cm < 0 {
		goto t
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aI == f6 {
		goto b1
	}
	cn = cm
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cn
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ga = 229
	*(*uint8)(unsafe.Add(a, uint32(f9+aI))) = uint8(ga)
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aJ = gb + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aJ
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aJ) <= uint32(gc) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aJ
	r = 1
	goto e
b1:
	m.StepsLeft = b - 1
	f7 = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if f7 != 0 {
		f8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		cn = f8 + 1
		goto b2
	}
	r = 0
	goto e
a6:
	m.StepsLeft = b - 1
	gf = Fn2959(m, l0+12, 4)
	a = m.M
	b = m.StepsLeft
	if gf != 0 {
		gg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		cq = gg + 4
		goto a7
	}
	r = 0
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aK
	goto a9
ba:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(gp)+74)) = uint8(gq)
	d = e
	goto a
bb:
	m.StepsLeft = b - 1
	gs = Fn11124(m, g, 4, 128)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		d = e
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cu = gt + 4
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aM
	goto be
bf:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(gz)+74)) = uint8(gA)
	d = e
	goto a
bg:
	m.StepsLeft = b - 1
	gC = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gC == 0 {
		d = e
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cz = gD + 1
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aO
	goto bj
bk:
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(gI)+74)) = uint8(gJ)
	d = e
	goto a
bl:
	m.StepsLeft = b - 1
	gL = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gL == 0 {
		d = e
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cB = gM + 1
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aQ
	goto bo
bp:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(gS)+74)) = uint8(gT)
	d = e
	goto a
bq:
	m.StepsLeft = b - 1
	gV = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gV == 0 {
		d = e
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cD = gW + 1
	goto br
bs:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(g1)+74)) = uint8(g2)
	d = e
	goto a
bt:
	m.StepsLeft = b - 1
	g4 = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		d = e
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cF = g5 + 1
	goto bu
bv:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0
	f = c + 52
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if hb == z {
		goto b3
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if hO == 0 {
		goto E
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if hP == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cR != 0 {
		goto b4
	}
b5:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
E:
	if a2 == 0 {
		d = 1
		goto a
	}
	goto bw
i:
	if S == 0 {
		a2 = z
		goto v
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if hy&2 != 0 {
		goto b6
	}
	T = 0
	m.StepsLeft = b - 1
	hE = Fn3021(m, l0, o, T, T)
	a = m.M
	b = m.StepsLeft
	if hE == T {
		U = T
		goto w
	}
F:
	U = 1
w:
	if U == 0 {
		a2 = z
		goto v
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if hF != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(aV)
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(cH)
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	aW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cI = aW + cH
	if cI < aV {
		goto b9
	}
	he = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aW == he {
		goto ca
	}
	cJ = cI
cb:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cJ
	hh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hi = 228
	*(*uint8)(unsafe.Add(a, uint32(hh+aW))) = uint8(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(i)+184))
	aX = hj + 1
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = aX
	hk = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(hk) < uint32(aX) {
		goto cc
	}
cd:
	A = 0
	hl = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	hm = Fn3005(m, hl, 29, A, 6)
	a = m.M
	b = m.StepsLeft
	if hm == A {
		B = A
		goto j
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if hn == 0 {
		goto b8
	}
	cK = 0
	m.StepsLeft = b - 1
	ho = Fn3129(m, c+56, cK)
	a = m.M
	b = m.StepsLeft
	if ho == cK {
		B = A
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cL = aY + 1
	if cL < 0 {
		goto ce
	}
	hr = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aY == hr {
		goto cf
	}
	cM = cL
cg:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cM
	hu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hv = 226
	*(*uint8)(unsafe.Add(a, uint32(hu+aY))) = uint8(hv)
	hw = *(*int32)(unsafe.Add(a, uint32(k)+184))
	aZ = 1
	a0 = hw - aZ
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = a0
	hx = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(a0) <= uint32(hx) {
		B = aZ
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = a0
	B = aZ
j:
	S = B
	goto i
b9:
	hc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(hc)+74)) = uint8(hd)
	S = 0
	goto i
ca:
	m.StepsLeft = b - 1
	hf = Fn2959(m, i+12, 1)
	a = m.M
	b = m.StepsLeft
	if hf != 0 {
		hg = *(*int32)(unsafe.Add(a, uint32(i)+20))
		cJ = hg + 1
		goto cb
	}
	S = 0
	goto i
cc:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = aX
	goto cd
ce:
	hp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(hp)+74)) = uint8(hq)
	S = 0
	goto i
cf:
	m.StepsLeft = b - 1
	hs = Fn2959(m, k+12, 1)
	a = m.M
	b = m.StepsLeft
	if hs == 0 {
		B = A
		goto j
	}
	ht = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cM = ht + 1
	goto cg
b6:
	cN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if hz == 1047 {
		goto ch
	}
	m.StepsLeft = b - 1
	hD = Fn3026(m, l0, o, 1, cN)
	a = m.M
	b = m.StepsLeft
	if hD != 0 {
		goto F
	}
	U = 0
	goto w
ch:
	C = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(C)+68)))
	if cO&2048 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = cN
	hA = cO | 2048
	*(*uint16)(unsafe.Add(a, uint32(C)+68)) = uint16(hA)
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(C)+89)))
	if hB&1 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3197(m, C)
	a = m.M
	b = m.StepsLeft
G:
	a1 = 0
	m.StepsLeft = b - 1
	hC = Fn3021(m, l0, o, a1, a1)
	a = m.M
	b = m.StepsLeft
	if hC != 0 {
		goto F
	}
	U = a1
	goto w
ci:
	a2 = cP
	goto v
b7:
	m.StepsLeft = b - 1
	cP = Fn3128(m, c+56)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto H
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if hG == 0 {
		goto H
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if hH != 0 {
		goto cj
	}
ck:
	hN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(hN)
H:
	goto ci
cj:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cQ != 0 {
		goto cl
	}
cm:
	hL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	goto ck
cl:
	V = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hI = *(*int32)(unsafe.Add(a, uint32(V)+140))
	hJ = *(*int32)(unsafe.Add(a, uint32(V)+144))
	*(*int32)(unsafe.Add(a, uint32(hI+hJ<<2))) = cQ
	hK = *(*int32)(unsafe.Add(a, uint32(V)+144))
	*(*int32)(unsafe.Add(a, uint32(V)+144)) = hK + 1
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	goto cm
b4:
	W = *(*int32)(unsafe.Add(a, uint32(c)+84))
	hQ = *(*int32)(unsafe.Add(a, uint32(W)+140))
	hR = *(*int32)(unsafe.Add(a, uint32(W)+144))
	*(*int32)(unsafe.Add(a, uint32(hQ+hR<<2))) = cR
	hS = *(*int32)(unsafe.Add(a, uint32(W)+144))
	*(*int32)(unsafe.Add(a, uint32(W)+144)) = hS + 1
	goto b5
}
func Fn3139(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a4, cw, Q, ao, a5, cx, r, R, C, cy, a6, ap, aq, cz, ar int32
	var cA, cB, cC, a7, as, a8, a9, at, cD, S, cE, cF, cG, au, ba, p int32
	var D, bb, cH, bc, cI, bd, av, cJ, cK, cL, T, aw, U, V, E, be int32
	var cM, cN, W, cO, cP, cQ, X, q, G, ax, bf, ay, bg, bh, az, cR int32
	var aA, cS, cT, cU, bi, bj, aB, bk, bl, aC, cV, Y, cW, cX, cY, aD int32
	var bm, aE, bn, aF, cZ, aG, c0, c1, c2, aH, c3, H, bo, bp, bq, Z int32
	var s, br, aa, c4, c5, e, c6, ab, c7, bs, bt, ac, c8, c9, da, bu int32
	var db, dc, dd, de, bv, df, dg, dh, di, dj, bw, d, b, aI, bx, dk int32
	var ad, by, F, dl, j, dm, I, bz, dn, do, bA, dp, aJ, aK, bB, dq int32
	var bC, dr, ds, bD, dt, du, t, u, dv, J, bE, dw, dx, bF, dy, aL int32
	var aM, bG, bH, ae, bI, bJ, bK, dz, dA, dB, dC, dD, dE, aN, bL, dF int32
	var dG, dH, dI, bM, dJ, dK, af, bN, dL, dM, v, aO, bO, bP, bQ, k int32
	var dN, K, bR, dO, dP, bS, dQ, aP, aQ, bT, bU, dR, bV, dS, dT, bW int32
	var dU, dV, w, l, dW, L, bX, dX, dY, bY, dZ, aR, aS, bZ, b0, d0 int32
	var d1, d2, b1, d3, d4, x, N, b2, b3, b4, ag, y, b5, ah, n, d5 int32
	var O, b6, d6, d7, b7, d8, aT, aU, b8, d9, ea, eb, b9, ec, ed, z int32
	var ca, ee, aV, ef, aW, cb, eg, eh, ei, o, ej, P, cc, ek, el, cd int32
	var em, aX, aY, ce, en, eo, ep, cf, eq, er, A, g, es, et, ai, eu int32
	var aj, cg, ak, ev, ew, ex, ch, ey, ez, eA, eB, ci, eC, eD, eE, cj int32
	var aZ, h, eF, ck, i, cl, B, eG, eH, eI, eJ, cm, eK, eL, eM, eN int32
	var eO, cn, a0, al, co, cp, cq, a1, a2, eP, cr, a3, cs, am, eQ, eR int32
	var eS, ct, eT, eU, eV, eW, cu, eX, eY, cv, eZ, an, e0, e1 int32
	f = l1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = m.G0
	Q = cw - 16
	m.G0 = Q
	if f&-268435456 == 268435456 {
		goto y
	}
	G = 0
	ax = f & -268238848
	if ax != 537001984 {
		goto z
	}
	H = int32(uint32(f) >> 6)
	bo = H & 255
	if uint32(bo) <= 9 {
		goto A
	}
	if uint32(bo) <= 35 {
		Z = H + 87
		goto j
	}
	bp = H & 255
	if uint32(bp) <= 61 {
		Z = H + 29
		goto j
	}
	if bp == 62 {
		goto B
	}
	bq = 95
C:
	Z = bq
j:
	s = f & 63
	if uint32(s) <= 9 {
		goto D
	}
	if uint32(s) <= 35 {
		aa = s + 87
		goto k
	}
	if uint32(s) <= 61 {
		aa = s + 29
		goto k
	}
	if s == 62 {
		goto E
	}
	br = 95
F:
	aa = br
k:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z&255)+uint32(_consts[6]))))
	if c4 != 1 {
		e = G
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[7]))))
	e = c5
a:
	m.G0 = Q + 16
	if e&1 != 0 {
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G0
	b = d + -64
	m.G0 = b
	if f&-268435456 == 268435456 {
		goto H
	}
	aO = f & -268238848
	if aO != 537001984 {
		goto I
	}
	N = int32(uint32(f) >> 6)
	b2 = N & 255
	if uint32(b2) <= 9 {
		goto J
	}
	if uint32(b2) <= 35 {
		ag = N + 87
		goto l
	}
	b3 = N & 255
	if uint32(b3) <= 61 {
		ag = N + 29
		goto l
	}
	if b3 == 62 {
		goto K
	}
	b4 = 95
L:
	ag = b4
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ag)
	y = f & 63
	if uint32(y) <= 9 {
		goto M
	}
	if uint32(y) <= 35 {
		ah = y + 87
		goto m
	}
	if uint32(y) <= 61 {
		ah = y + 29
		goto m
	}
	if y == 62 {
		goto N
	}
	b5 = 95
O:
	ah = b5
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(ah)
	n = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25397120
	m.StepsLeft = c - 1
	O = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	if O == n {
		goto P
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(O)+63)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967360
	aU = 34
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -7
	b8 = d + -56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	m.StepsLeft = c - 1
	Fn5440(m, d+-24, d+-59, 2)
	a = m.M
	c = m.StepsLeft
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	m.StepsLeft = c - 1
	m.T0[ea].(func(*base.Module, int32, int32))(m, b8, aU)
	a = m.M
	c = m.StepsLeft
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if eb == 1 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = ed
c:
	g = z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25455760
	es = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1062(m, es)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	if g != 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e0)+73)) = uint8(e1)
	m.StepsLeft = c
	return 0
S:
	c6 = m.G0
	ab = c6 - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ab))) = ao
	m.StepsLeft = c - 1
	c7 = Fn10873(m, 8584077, ab)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = c7
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ao = f & 268435455
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+36))
	if uint32(a5) <= uint32(ao) {
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	r = *(*int32)(unsafe.Add(a, uint32(cx+ao<<2)))
	R = r + 12
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cy&1 == 0 {
		goto T
	}
	p = 0
	if C == p {
		q = p
		goto b
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if D&64512 == 55296 {
		goto U
	}
	bc = r + 14
	if 127 < uint32(D) {
		bd = bc
		goto s
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))))
	if cI != 0 {
		T = bc
		goto n
	}
	q = p
b:
	e = q
	goto a
T:
	if C == 0 {
		goto V
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	ap = a6 & 255
	aq = 0
	if aq <= a6 {
		goto W
	}
	ar = 6
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ar)%32)))+uint32(_consts[9]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ap&63|cA<<(uint(ar)%32))+uint32(_consts[10]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB*ar)+uint32(_consts[11]))))
	if cC&2 == 0 {
		e = aq
		goto a
	}
X:
	a7 = 1
	if C == a7 {
		e = a7
		goto a
	}
	as = r + 13
	a8 = C - 1
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	at = a9 & 255
	if 0 <= a9 {
		goto Z
	}
	S = 6
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(S)%32)))+uint32(_consts[9]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(at&63|cE<<(uint(S)%32))+uint32(_consts[10]))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF*S)+uint32(_consts[11]))))
	if cG&S != 0 {
		goto t
	}
	e = 0
	goto a
V:
	e = 0
	goto a
W:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[6]))))
	if cz != 0 {
		goto X
	}
	e = aq
	goto a
aa:
	e = au
	goto a
t:
	au = 1
	ba = a8 - au
	if ba != 0 {
		as = as + au
		a8 = ba
		goto Y
	}
	goto aa
Z:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[7]))))
	if cD != 0 {
		goto t
	}
	e = 0
	goto a
n:
	aw = R + C<<1
	if uint32(T) < uint32(aw) {
		goto ab
	}
ac:
	q = 1
	goto b
s:
	av = 6
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(av)%32)))+uint32(_consts[9]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(D&63|cJ<<(uint(av)%32))+uint32(_consts[10]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK*av)+uint32(_consts[11]))))
	if cL&2 == 0 {
		q = p
		goto b
	}
	T = bd
	goto n
u:
	bd = r + 14
	goto s
U:
	if C == 1 {
		goto u
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(R)+2)))
	if bb&64512 != 56320 {
		goto u
	}
	m.StepsLeft = c - 1
	cH = Fn5146(m, D<<10+bb-56613888)
	a = m.M
	c = m.StepsLeft
	if cH == 0 {
		q = p
		goto b
	}
	T = r + 16
	goto n
ab:
	U = T
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = U + 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if E&64512 == 55296 {
		goto ae
	}
	if 127 < uint32(E) {
		goto o
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[7]))))
	if cN != 0 {
		X = V
		goto p
	}
	q = p
	goto b
p:
	if uint32(X) < uint32(aw) {
		U = X
		goto ad
	}
	goto ac
o:
	W = 6
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(W)%32)))+uint32(_consts[9]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(E&63|cO<<(uint(W)%32))+uint32(_consts[10]))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP*W)+uint32(_consts[11]))))
	if cQ&W == 0 {
		q = p
		goto b
	}
	X = V
	goto p
ae:
	if uint32(aw) <= uint32(V) {
		goto o
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if be&64512 != 56320 {
		goto o
	}
	m.StepsLeft = c - 1
	cM = Fn5147(m, E<<10+be-56613888)
	a = m.M
	c = m.StepsLeft
	if cM == 0 {
		q = p
		goto b
	}
	X = U + 4
	goto p
z:
	if ax != 536936448 {
		goto af
	}
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(f)
	if base.I32_extend8_s(f) < 0 {
		goto ag
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(f&127)+uint32(_consts[6]))))
	e = c3
	goto a
af:
	if ax != 536870912 {
		e = G
		goto a
	}
	bf = f & 65535 * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[12])))
	if ay == 0 {
		e = G
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[13])))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	az = bh & 255
	if 0 <= bh {
		goto ah
	}
	aA = 6
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32)))+uint32(_consts[9]))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(az&63|cS<<(uint(aA)%32))+uint32(_consts[10]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT*aA)+uint32(_consts[11]))))
	if cU&2 == 0 {
		e = G
		goto a
	}
ai:
	bi = 1
	if ay == bi {
		e = bi
		goto a
	}
	bj = 1
	aB = bg + bj
	bk = ay - bj
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	aC = bl & 255
	if 0 <= bl {
		goto ak
	}
	Y = 6
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(Y)%32)))+uint32(_consts[9]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aC&63|cW<<(uint(Y)%32))+uint32(_consts[10]))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX*Y)+uint32(_consts[11]))))
	if cY&Y != 0 {
		goto v
	}
	e = 0
	goto a
ah:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[6]))))
	if cR != 0 {
		goto ai
	}
	e = G
	goto a
al:
	e = aD
	goto a
v:
	aD = 1
	bm = bk - aD
	if bm != 0 {
		aB = aB + aD
		bk = bm
		goto aj
	}
	goto al
ak:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[7]))))
	if cV != 0 {
		goto v
	}
	e = 0
	goto a
ag:
	aE = 0
	bn = int32(*(*int8)(unsafe.Add(a, uint32(Q+15))))
	aF = bn & 255
	if aE <= bn {
		goto am
	}
	aG = 6
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aG)%32)))+uint32(_consts[9]))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aF&63|c0<<(uint(aG)%32))+uint32(_consts[10]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1*aG)+uint32(_consts[11]))))
	if c2&2 == 0 {
		aH = aE
		goto w
	}
an:
	aH = 1
w:
	e = aH
	goto a
am:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[6]))))
	if cZ != 0 {
		goto an
	}
	aH = aE
	goto w
A:
	Z = H | 48
	goto j
B:
	bq = 36
	goto C
D:
	aa = s | 48
	goto k
E:
	br = 36
	goto F
G:
	bs = l0 + 424
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if c8 == 1 {
		goto ao
	}
	if ac == bt {
		goto ap
	}
	bv = ac
aq:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	dg = 46
	*(*uint16)(unsafe.Add(a, uint32(df+bv<<1))) = uint16(dg)
ar:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = dh + 1
	di = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	dj = Fn3185(m, di, l0+420, f)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return dj
ao:
	if ac == bt {
		goto as
	}
	bu = ac
at:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	dc = 46
	*(*uint8)(unsafe.Add(a, uint32(bu+db))) = uint8(dc)
	goto ar
as:
	m.StepsLeft = c - 1
	c9 = Fn1105(m, bs, 1)
	a = m.M
	c = m.StepsLeft
	if c9 != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(l0)+436))
		bu = da
		goto at
	}
	m.StepsLeft = c
	return 0
ap:
	m.StepsLeft = c - 1
	dd = Fn1106(m, bs, 1)
	a = m.M
	c = m.StepsLeft
	if dd != 0 {
		de = *(*int32)(unsafe.Add(a, uint32(l0)+436))
		bv = de
		goto aq
	}
	m.StepsLeft = c
	return 0
au:
	et = m.G0
	ai = et - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI
	m.StepsLeft = c - 1
	eu = Fn10873(m, 8584077, ai)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = eu
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aI = f & 268435455
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+36))
	if uint32(bx) <= uint32(aI) {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(dk+aI<<2)))
	by = ad + 12
	F = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if dl&1 == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25397120
	dv = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dv
	m.StepsLeft = c - 1
	J = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	if J == u {
		goto aw
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(J)+63)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967360
	aM = 34
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(aM)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -59
	bG = d + -56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	if F != 0 {
		goto ax
	}
	bM = 25397120
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	m.StepsLeft = c - 1
	m.T0[dJ].(func(*base.Module, int32, int32))(m, bG, aM)
	a = m.M
	c = m.StepsLeft
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if dK == 1 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	v = dM
d:
	g = v
	goto i
av:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25397120
	dm = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	m.StepsLeft = c - 1
	I = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	if I == j {
		goto aA
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(I)+63)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967360
	aK = 34
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(aK)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -59
	bB = d + -56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	if F != 0 {
		goto aB
	}
	bC = 25397120
aC:
	dr = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	m.StepsLeft = c - 1
	m.T0[dr].(func(*base.Module, int32, int32))(m, bB, aK)
	a = m.M
	c = m.StepsLeft
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ds == 1 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = du
e:
	g = t
	goto i
aA:
	bz = d + -56
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	if dn == 0 {
		goto aE
	}
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bA == 0 {
		t = j
		goto e
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dp&1 == 0 {
		t = j
		goto e
	}
	m.StepsLeft = c - 1
	Fn6684(m, bA)
	a = m.M
	c = m.StepsLeft
	t = j
	goto e
aE:
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+4)) = uint8(do)
	goto aF
aB:
	m.StepsLeft = c - 1
	Fn5440(m, d+-24, by, F)
	a = m.M
	c = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = dq
	goto aC
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bD == 0 {
		t = j
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dt&1 == 0 {
		t = j
		goto e
	}
	m.StepsLeft = c - 1
	Fn6684(m, bD)
	a = m.M
	c = m.StepsLeft
	t = j
	goto e
aw:
	bE = d + -56
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	if dw == 0 {
		goto aG
	}
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bF == 0 {
		v = u
		goto d
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dy&1 == 0 {
		v = u
		goto d
	}
	m.StepsLeft = c - 1
	Fn6684(m, bF)
	a = m.M
	c = m.StepsLeft
	v = u
	goto d
aG:
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+4)) = uint8(dx)
	goto aH
ax:
	bH = 0
	if F != 1 {
		goto aI
	}
	bL = bH
aJ:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(by+bL<<1))))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	m.StepsLeft = c - 1
	m.T0[dH].(func(*base.Module, int32, int32))(m, d+-24, dF)
	a = m.M
	c = m.StepsLeft
aK:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = dI
	goto ay
aI:
	ae = ad + 14
	bI = bH
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bJ = d + -24
	bK = 2
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(ae-bK))))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	m.StepsLeft = c - 1
	m.T0[dB].(func(*base.Module, int32, int32))(m, bJ, dz)
	a = m.M
	c = m.StepsLeft
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	m.StepsLeft = c - 1
	m.T0[dE].(func(*base.Module, int32, int32))(m, bJ, dC)
	a = m.M
	c = m.StepsLeft
	aN = bI + bK
	if F&-2 != aN {
		ae = ae + 4
		bI = aN
		goto aL
	}
	if F&1 == 0 {
		goto aK
	}
	bL = aN
	goto aJ
az:
	af = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bN == af {
		v = af
		goto d
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dL&1 == 0 {
		v = af
		goto d
	}
	m.StepsLeft = c - 1
	Fn6684(m, bN)
	a = m.M
	c = m.StepsLeft
	v = af
	goto d
aM:
	ca = f & 255
	ee = base.I32_div_u_s(ca, int32(100))
	aV = 48
	ef = ee | aV
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ef)
	aW = 10
	cb = base.I32_div_u_s(ca, aW)
	eg = base.I32_rem_u_s(cb, aW)
	eh = eg | aV
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(eh)
	ei = f - cb*aW | aV
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ei)
	o = 0
	ej = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25397120
	m.StepsLeft = c - 1
	P = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	if P == o {
		goto aN
	}
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(P)+63)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967360
	aY = 34
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -7
	ce = d + -56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	m.StepsLeft = c - 1
	Fn5440(m, d+-24, d+-59, 3)
	a = m.M
	c = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+12))
	m.StepsLeft = c - 1
	m.T0[eo].(func(*base.Module, int32, int32))(m, ce, aY)
	a = m.M
	c = m.StepsLeft
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ep == 1 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = er
f:
	g = A
	goto i
I:
	if aO != 536936448 {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(f)
	l = 0
	dW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25397120
	m.StepsLeft = c - 1
	L = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	if L == l {
		goto aQ
	}
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(L)+63)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967360
	aS = 34
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aS)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -59
	bZ = d + -56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = 1
	m.StepsLeft = c - 1
	Fn5440(m, d+-24, d+-7, b0)
	a = m.M
	c = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	m.StepsLeft = c - 1
	m.T0[d1].(func(*base.Module, int32, int32))(m, bZ, aS)
	a = m.M
	c = m.StepsLeft
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if d2 == b0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	x = d4
g:
	g = x
	goto i
aP:
	if aO != 536870912 {
		goto aM
	}
	bO = f & 65535 * 12
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[12])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[13])))
	k = 0
	dN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25397120
	m.StepsLeft = c - 1
	K = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	if K == k {
		goto aS
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(K)+63)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967360
	aQ = 34
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aQ)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25455992
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + -59
	bT = d + -56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	if bP != 0 {
		goto aT
	}
	bV = 25397120
aU:
	dS = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	m.StepsLeft = c - 1
	m.T0[dS].(func(*base.Module, int32, int32))(m, bT, aQ)
	a = m.M
	c = m.StepsLeft
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if dT == 1 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	w = dV
h:
	g = w
	goto i
aS:
	bR = d + -56
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+4)))
	if dO == 0 {
		goto aW
	}
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bS == 0 {
		w = k
		goto h
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dQ&1 == 0 {
		w = k
		goto h
	}
	m.StepsLeft = c - 1
	Fn6684(m, bS)
	a = m.M
	c = m.StepsLeft
	w = k
	goto h
aW:
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+4)) = uint8(dP)
	goto aX
aT:
	if bQ != 0 {
		goto aY
	}
	bU = 1
aZ:
	m.StepsLeft = c - 1
	Fn5440(m, d+-24, bU, bP)
	a = m.M
	c = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = dR
	goto aU
aY:
	bU = bQ
	goto aZ
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bW == 0 {
		w = k
		goto h
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dU&1 == 0 {
		w = k
		goto h
	}
	m.StepsLeft = c - 1
	Fn6684(m, bW)
	a = m.M
	c = m.StepsLeft
	w = k
	goto h
aQ:
	bX = d + -56
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	if dX == 0 {
		goto a0
	}
a1:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bY == 0 {
		x = l
		goto g
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if dZ&1 == 0 {
		x = l
		goto g
	}
	m.StepsLeft = c - 1
	Fn6684(m, bY)
	a = m.M
	c = m.StepsLeft
	x = l
	goto g
a0:
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+4)) = uint8(dY)
	goto a1
aR:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b1 == 0 {
		x = l
		goto g
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if d3&1 == 0 {
		x = l
		goto g
	}
	m.StepsLeft = c - 1
	Fn6684(m, b1)
	a = m.M
	c = m.StepsLeft
	x = l
	goto g
J:
	ag = N | 48
	goto l
K:
	b4 = 36
	goto L
M:
	ah = y | 48
	goto m
N:
	b5 = 36
	goto O
P:
	b6 = d + -56
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+4)))
	if d6 == 0 {
		goto a2
	}
a3:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b7 == 0 {
		z = n
		goto c
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if d8&1 == 0 {
		z = n
		goto c
	}
	m.StepsLeft = c - 1
	Fn6684(m, b7)
	a = m.M
	c = m.StepsLeft
	z = n
	goto c
a2:
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b6)+4)) = uint8(d7)
	goto a3
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b9 == 0 {
		z = n
		goto c
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ec&1 == 0 {
		z = n
		goto c
	}
	m.StepsLeft = c - 1
	Fn6684(m, b9)
	a = m.M
	c = m.StepsLeft
	z = n
	goto c
aN:
	cc = d + -56
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+4)))
	if ek == 0 {
		goto a4
	}
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cd == 0 {
		A = o
		goto f
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if em&1 == 0 {
		A = o
		goto f
	}
	m.StepsLeft = c - 1
	Fn6684(m, cd)
	a = m.M
	c = m.StepsLeft
	A = o
	goto f
a4:
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(cc)+4)) = uint8(el)
	goto a5
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cf == 0 {
		A = o
		goto f
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if eq&1 == 0 {
		A = o
		goto f
	}
	m.StepsLeft = c - 1
	Fn6684(m, cf)
	a = m.M
	c = m.StepsLeft
	A = o
	goto f
R:
	aj = l0 + 424
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if ev == 1 {
		goto a6
	}
	if ak == cg {
		goto a7
	}
	ci = ak
a8:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	eD = 91
	*(*uint16)(unsafe.Add(a, uint32(eC+ci<<1))) = uint16(eD)
a9:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = eE + cj
	aZ = 0
	h = l0 + 420
	m.StepsLeft = c - 1
	eF = Fn1018(m, g)
	a = m.M
	c = m.StepsLeft
	ck = eF + g
	i = ck - g
	cl = l0 + 424
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if eG == cj {
		goto ba
	}
	eM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(eM-B) < uint32(i) {
		goto bb
	}
	cn = B
bc:
	a0 = cn + i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a0
	if uint32(a0) < uint32(B) {
		goto bd
	}
	if g != 0 {
		goto be
	}
	al = 1
bf:
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if co != 0 {
		goto bg
	}
	cp = 2
bh:
	cq = B<<1 + cp
	if uint32(i) <= 15 {
		goto bi
	}
	m.StepsLeft = c - 1
	Fn315(m, al, i, cq, a0-B)
	a = m.M
	c = m.StepsLeft
q:
	a3 = 1
x:
	if a3 == 0 {
		an = aZ
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if eQ == 1 {
		goto bj
	}
	if am == cs {
		goto bk
	}
	cu = am
bl:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	eY = 93
	*(*uint16)(unsafe.Add(a, uint32(eX+cu<<1))) = uint16(eY)
bm:
	cv = 1
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = eZ + cv
	an = cv
r:
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return an
a6:
	if ak == cg {
		goto bn
	}
	ch = ak
bo:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	ez = 91
	*(*uint8)(unsafe.Add(a, uint32(ch+ey))) = uint8(ez)
	goto a9
bn:
	m.StepsLeft = c - 1
	ew = Fn1105(m, aj, 1)
	a = m.M
	c = m.StepsLeft
	if ew != 0 {
		ex = *(*int32)(unsafe.Add(a, uint32(l0)+436))
		ch = ex
		goto bo
	}
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return 0
a7:
	m.StepsLeft = c - 1
	eA = Fn1106(m, aj, 1)
	a = m.M
	c = m.StepsLeft
	if eA != 0 {
		eB = *(*int32)(unsafe.Add(a, uint32(l0)+436))
		ci = eB
		goto a8
	}
	m.StepsLeft = c - 1
	Fn1062(m, g)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return 0
bd:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	eH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(eH) < uint32(i+B) {
		goto bp
	}
	cm = B
bq:
	if i != 0 {
		goto br
	}
bs:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = eL + i
	goto q
bp:
	m.StepsLeft = c - 1
	eI = Fn1105(m, cl, i)
	a = m.M
	c = m.StepsLeft
	if eI != 0 {
		eJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
		cm = eJ
		goto bq
	}
	a3 = 0
	goto x
br:
	eK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, eK+cm, g, i)
	goto bs
bb:
	m.StepsLeft = c - 1
	eN = Fn1106(m, cl, i)
	a = m.M
	c = m.StepsLeft
	if eN != 0 {
		eO = *(*int32)(unsafe.Add(a, uint32(h)+16))
		cn = eO
		goto bc
	}
	a3 = 0
	goto x
be:
	al = g
	goto bf
bg:
	cp = co
	goto bh
bi:
	if g == ck {
		goto q
	}
	a1 = cq
	a2 = al
bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(eP)
	cr = a2 + 1
	if uint32(cr) < uint32(i+al) {
		a1 = a1 + 2
		a2 = cr
		goto bt
	}
	goto q
bj:
	if am == cs {
		goto bu
	}
	ct = am
bv:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	eU = 93
	*(*uint8)(unsafe.Add(a, uint32(ct+eT))) = uint8(eU)
	goto bm
bu:
	m.StepsLeft = c - 1
	eR = Fn1105(m, aj, 1)
	a = m.M
	c = m.StepsLeft
	if eR == 0 {
		an = aZ
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	ct = eS
	goto bv
bk:
	m.StepsLeft = c - 1
	eV = Fn1106(m, aj, 1)
	a = m.M
	c = m.StepsLeft
	if eV == 0 {
		an = aZ
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	cu = eW
	goto bl
}
func Fn3229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dV, j, b7, dW, dX, dY, aQ, b8, aR, b9, dZ, aS, d0, d1, aT int32
	var ca, d2, cb, d3, cc, cd, ce, d4, aU, x, cf, d5, aV, aW, d6, d7 int32
	var cg, J, d8, d9, aX, ch, ea, eb, aY, ci, ec, ed, aZ, ee, ef, eg int32
	var eh, k, ei, cj, a0, ck, ej, ek, g, q, K, el, cl, em, L, en int32
	var eo, ep, cm, eq, cn, N, co, cp, cq, cr, er, a1, es, et, a2, a3 int32
	var eu, y, cs, ev, ct, cu, ew, ex, cv, cw, cx, ey, cy, cz, ez, eA int32
	var O, cA, eB, eC, eD, cB, cC, eE, eF, a4, cD, a5, cE, eG, P, eH int32
	var eI, Q, eJ, eK, R, eL, cF, cG, eM, S, eN, cH, eO, eP, a6, a7 int32
	var T, cI, a8, a9, ba, U, bb, cJ, eQ, eR, eS, eT, cK, cL, e, V int32
	var eU, eV, W, bc, bd, be, eW, eX, r, X, eY, eZ, Y, bf, bg, bh int32
	var e0, e1, s, Z, e2, e3, aa, bi, bj, bk, e4, e5, z, bl, d, bm int32
	var l, ab, bn, e6, bo, n, e7, cM, bp, cN, e8, e9, h, t, ac, fa int32
	var cO, fb, ad, fc, fd, fe, cP, ff, cQ, ae, cR, cS, cT, cU, fg, bq int32
	var fh, fi, br, af, cV, ag, fj, cW, bs, cX, fk, bt, fl, ah, bu, cY int32
	var cZ, fm, bv, ai, aj, ak, fn, fo, al, bw, bx, by, fp, fq, A, c0 int32
	var bz, c1, bA, fr, o, fs, c2, bB, c3, ft, fu, i, u, am, fv, c4 int32
	var fw, an, fx, fy, fz, c5, fA, c6, ao, c7, c8, c9, da, fB, bC, fC int32
	var fD, bD, ap, db, dc, dd, fE, de, df, dg, fF, aq, fG, dh, fH, di int32
	var bE, ar, fI, dj, B, dk, bF, bG, bH, fJ, dl, f, dm, as, fK, fL int32
	var at, bI, bJ, bK, fM, fN, v, au, fO, fP, av, bL, bM, bN, fQ, fR int32
	var w, aw, fS, fT, ax, bO, bP, bQ, fU, fV, C, bR, c, p, bS, ay int32
	var bT, fW, az, aA, dn, fX, fY, do, aB, fZ, f0, f1, dp, aC, dq, f2 int32
	var f3, bU, f4, f5, f6, aD, dr, f7, ds, f8, f9, dt, D, ga, du, dv int32
	var gb, gc, gd, aE, ge, bV, dw, gf, aF, gg, dx, gh, dy, bW, aG, gi int32
	var dz, E, aH, aI, dA, aJ, gj, gk, aK, bX, bY, bZ, gl, gm, F, dB int32
	var dC, dD, dE, b0, dF, b1, b2, aL, dG, aM, gn, gp, gq, dH, gr, gs int32
	var b3, gt, gu, gv, aN, gw, gx, aO, gy, dI, dJ, dK, dL, gz, b4, aP int32
	var dM, dN, gA, gB, gC, b5, dO, dP, dQ, G, dR, gD, gE, gF, gG, b6 int64
	var dS, dT, dU, H, gH, gI, gJ, gK int64
	I = 0
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if dV != 0 {
		goto S
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l5)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+8)))
	dN = *(*int64)(unsafe.Add(a, uint32(eh+40)))
	if dN&-4294967296 == -523986010112 {
		goto b
	}
	k = base.I32_wrap_i64(dN)
	if k == 0 {
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if cj&64 != 0 {
		goto T
	}
	a0 = ei
U:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cj&1024 != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	ek = Fn3179(m, l3, l1, a0, ck)
	a = m.M
	b = m.StepsLeft
	g = ek
W:
	if g != 0 {
		goto X
	}
Y:
	a2 = 0
l:
	a3 = a2
m:
	y = a3
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	if y != 0 {
		goto b
	}
	cH = 0
Z:
	if cH == 0 {
		aP = I
		goto c
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if eO == 0 {
		goto aa
	}
	b6 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	dg = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(l5)))
	aq = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+76))
	if uint32(dg) < uint32(fG) {
		goto ab
	}
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return aP
n:
	eM = m.G0
	S = eM - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(S))) = cF
	m.StepsLeft = b - 1
	eN = Fn10873(m, 8584077, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = eN
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eK = m.G0
	R = eK - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(R))) = aX
	m.StepsLeft = b - 1
	eL = Fn10873(m, 8584077, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = eL
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	eI = m.G0
	Q = eI - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT
	m.StepsLeft = b - 1
	eJ = Fn10873(m, 8584077, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = eJ
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eG = m.G0
	P = eG - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ
	m.StepsLeft = b - 1
	eH = Fn10873(m, 8584077, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = eH
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cs = *(*int32)(unsafe.Add(a, uint32(l5)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if ev != 0 {
		goto af
	}
	cv = cs + 40
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l5)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if ey != 0 {
		goto ah
	}
	O = cx + 16
ai:
	gA = *(*int64)(unsafe.Add(a, uint32(O)))
	gB = *(*int64)(unsafe.Add(a, uint32(O)+8))
	gC = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = gC
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gB
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gA
	if cw&2097152 != 0 {
		goto aj
	}
ak:
	cH = 1
	goto Z
al:
	m.StepsLeft = b - 1
	eu = Fn3175(m, l3, l1, aZ)
	a = m.M
	b = m.StepsLeft
	y = eu
	goto d
S:
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if b7 == 0 {
		goto am
	}
	aQ = b7 - 1
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if uint32(b8) <= uint32(aQ) {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+68))
	dM = *(*int64)(unsafe.Add(a, uint32(dZ+aQ<<3)))
	aS = base.I32_wrap_i64(dM)
	if uint32(b9) <= uint32(aS) {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aR)+80))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+aS*20)+18)))
	if d1&4 == 0 {
		goto an
	}
	cc = aR
	cd = b9
ao:
	ce = base.I32_wrap_i64(int64(uint64(dM) >> 32))
	if uint32(cd) <= uint32(ce) {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aU = d4 - 1
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if uint32(cf) <= uint32(aU) {
		cF = aU
		cG = cf
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(d5+aU<<3)))
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if uint32(d6) <= uint32(aV) {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(cc)+80))
	cg = 20
	J = *(*int32)(unsafe.Add(a, uint32(d7+ce*cg)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)+80))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+aV*cg)+18)))
	if d9&4 == 0 {
		goto ap
	}
	aY = aW
aq:
	if J == 0 {
		goto b
	}
	if J&-268435456 != 268435456 {
		y = J
		goto d
	}
	ci = J & 268435455
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+140))
	if uint32(ec) <= uint32(ci) {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aY)+144))
	aZ = *(*int32)(unsafe.Add(a, uint32(ed+ci<<2)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if ee&1 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	ef = Fn3174(m, l3, l1, aZ)
	a = m.M
	b = m.StepsLeft
	y = ef
	goto d
am:
	dW = *(*int32)(unsafe.Add(a, uint32(j)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+76))
	if dX == 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j)+72))
	cF = -1
	cG = dY
	goto n
an:
	aT = aS - 1
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ca) <= uint32(aT) {
		goto ad
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d2+aT<<2)))))
	d3 = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	cc = cb
	cd = d3
	goto ao
ap:
	aX = aV - 1
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(ch) <= uint32(aX) {
		goto ac
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ea+aX<<2)))))
	aY = eb
	goto aq
T:
	a0 = k + 8
	goto U
ar:
	m.StepsLeft = b - 1
	Fn10874(m, q, a1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	ej = Fn3173(m, l3, l1, a0, ck)
	a = m.M
	b = m.StepsLeft
	g = ej
	goto W
X:
	if g&-268435456 != 268435456 {
		a2 = g
		goto l
	}
	q = g & 268435455
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(q) < uint32(K) {
		goto as
	}
	L = q - K + 1
	en = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(en-K) < uint32(L) {
		goto at
	}
	cm = K
au:
	eq = *(*int32)(unsafe.Add(a, uint32(l4)))
	cn = 2
	N = eq + cm<<(uint(cn)%32)
	co = N + L<<(uint(cn)%32)
	cp = N + 4
	if uint32(cp) < uint32(co) {
		goto av
	}
	cq = cp
aw:
	cr = (cq+(N^-1))&-4 + 4
	if cr != 0 {
		goto ax
	}
ay:
	er = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a1 = er + L
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = a1
	if uint32(a1) <= uint32(q) {
		goto ar
	}
	es = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(es+q<<2))) = k
	a3 = g
	goto m
as:
	el = *(*int32)(unsafe.Add(a, uint32(l4)))
	cl = el + q<<2
	em = *(*int32)(unsafe.Add(a, uint32(cl)))
	if em != 0 {
		a2 = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = k
	a3 = g
	goto m
az:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(et)
	goto Y
at:
	m.StepsLeft = b - 1
	eo = Fn1587(m, l4, L)
	a = m.M
	b = m.StepsLeft
	if eo == 0 {
		goto az
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cm = ep
	goto au
av:
	cq = co
	goto aw
ax:
	base.MemoryFill(m, N, int32(0), cr)
	goto ay
af:
	ct = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(cs)))
	ew = *(*int32)(unsafe.Add(a, uint32(cu)+84))
	if uint32(ew) <= uint32(ct) {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cu)+88))
	cv = ex + ct*36
	goto ag
ah:
	cy = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cx)))
	ez = *(*int32)(unsafe.Add(a, uint32(cz)+84))
	if uint32(ez) <= uint32(cy) {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cz)+88))
	O = eA + cy*36 + 4
	goto ai
aj:
	cA = *(*int32)(unsafe.Add(a, uint32(l5)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if eB == 0 {
		goto aA
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(cA)))
	eE = *(*int32)(unsafe.Add(a, uint32(cC)+84))
	if uint32(eE) <= uint32(cB) {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cC)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(eF+cB*36)+28))
	cD = 2
	a5 = int32(uint32(a4)>>31) | int32(uint32(a4)>>29)&cD | a4<<(uint(cD)%32)
aB:
	cE = base.I32_rotr(a5&3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cE<<5&1073741824 | cE<<7 | int32(uint32(a5)>>2)
	goto ak
aA:
	eC = *(*int32)(unsafe.Add(a, uint32(cA)+48))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	a5 = eD
	goto aB
aa:
	eP = *(*int32)(unsafe.Add(a, uint32(l5)))
	a6 = 0
	b5 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	a7 = *(*int32)(unsafe.Add(a, uint32(eP)+48))
	if a7 == a6 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(a7)))
	if T == 0 {
		goto o
	}
	cI = a7 + 8
	if cI != 0 {
		goto aC
	}
	a8 = 4
aD:
	if a8 != 0 {
		goto aE
	}
	a9 = 4
aF:
	ba = a9
	U = a6
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	cJ = bb & -8
	if cJ == 0 {
		e = U
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bb&-1048576)))
	if eQ == 0 {
		goto aH
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cJ-8)))
	cK = eT & 3
aI:
	if cK != 0 {
		e = U
		goto p
	}
	cL = U + 1
	if T != cL {
		ba = ba + 4
		U = cL
		goto aG
	}
	e = T
p:
	if 1073741823 < uint32(e) {
		r = a6
		goto e
	}
	V = e << 2
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(eU) < uint32(V) {
		goto aJ
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if W == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bd = (0-bc)&7 + bc
	be = bd + V
	eW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if base.B2i32(uint32(eW) < uint32(be))|base.B2i32(uint32(be) < uint32(bc)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = be
	if bd != 0 {
		r = bd
		goto e
	}
q:
	m.StepsLeft = b - 1
	eX = Fn2611(m, l2, V)
	a = m.M
	b = m.StepsLeft
	r = eX
e:
	dO = base.I64_extend_i32_u(e)
	dP = dO * 20
	if base.I32_wrap_i64(int64(uint64(dP)>>32)) != 0 {
		s = 0
		goto f
	}
	X = base.I32_wrap_i64(dP)
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(eY) < uint32(X) {
		goto aK
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y == 0 {
		goto r
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bg = (0-bf)&7 + bf
	bh = bg + X
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if base.B2i32(uint32(e0) < uint32(bh))|base.B2i32(uint32(bh) < uint32(bf)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bh
	if bg != 0 {
		s = bg
		goto f
	}
r:
	m.StepsLeft = b - 1
	e1 = Fn2611(m, l2, X)
	a = m.M
	b = m.StepsLeft
	s = e1
f:
	dQ = dO * 36
	if base.I32_wrap_i64(int64(uint64(dQ)>>32)) != 0 {
		goto s
	}
	Z = base.I32_wrap_i64(dQ)
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(e2) < uint32(Z) {
		goto aL
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aa == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bj = (0-bi)&7 + bi
	bk = bj + Z
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if base.B2i32(uint32(e4) < uint32(bk))|base.B2i32(uint32(bk) < uint32(bi)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bk
	if bj != 0 {
		z = bj
		goto u
	}
t:
	m.StepsLeft = b - 1
	e5 = Fn2611(m, l2, Z)
	a = m.M
	b = m.StepsLeft
	z = e5
u:
	bl = 0
	if base.B2i32(z == bl)|(base.B2i32(r == bl)|base.B2i32(s == bl)) != 0 {
		goto s
	}
	if e != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
o:
	bt = 1
v:
	if bt == 0 {
		aP = I
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 17179869184
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(fl)+48))
	if bu == 0 {
		goto aO
	}
	cY = bu + 8
	if cY != 0 {
		goto aP
	}
	cZ = 4
aQ:
	fm = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = cZ
	ai = fm
aR:
	if ah != ai {
		goto aS
	}
	de = 1
aT:
	df = de
aU:
	m.StepsLeft = b
	return df
s:
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(fk)
	bt = 0
	goto v
aC:
	a8 = cI
	goto aD
aE:
	a9 = a8
	goto aF
aH:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bb&-4096)+4)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR<<2)+uint32(_consts[14])))
	cK = eS
	goto aI
aJ:
	m.StepsLeft = b - 1
	eV = Fn2612(m, l2, V)
	a = m.M
	b = m.StepsLeft
	r = eV
	goto e
aK:
	m.StepsLeft = b - 1
	eZ = Fn2612(m, l2, X)
	a = m.M
	b = m.StepsLeft
	s = eZ
	goto f
aL:
	m.StepsLeft = b - 1
	e3 = Fn2612(m, l2, Z)
	a = m.M
	b = m.StepsLeft
	z = e3
	goto u
aM:
	d = z
	bm = r
	l = s
	ab = 0
	bn = a9
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == ab {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ab | 1879048192
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l))) = G
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	*(*int64)(unsafe.Add(a, uint32(d+28))) = G
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967296
	bo = e6 & -8
	dR = *(*int64)(unsafe.Add(a, uint32(bo+40)))
	if dR&-4294967296 == -523986010112 {
		goto w
	}
	n = base.I32_wrap_i64(dR)
	if n == 0 {
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if cM&64 != 0 {
		goto aW
	}
	bp = e7
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cM&1024 != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	e9 = Fn3179(m, l3, l1, bp, cN)
	a = m.M
	b = m.StepsLeft
	h = e9
aZ:
	if h != 0 {
		goto a0
	}
a1:
	br = 0
x:
	af = br
y:
	if af == 0 {
		bt = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l+8))) = af
w:
	cV = 16
	gD = *(*int64)(unsafe.Add(a, uint32(bo+cV)))
	*(*uint16)(unsafe.Add(a, uint32(l+cV))) = uint16(gD)
	ag = *(*int32)(unsafe.Add(a, uint32(bo+32)))
	fj = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	*(*int32)(unsafe.Add(a, uint32(d))) = fj
	gE = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	gF = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	cW = 20
	gG = *(*int64)(unsafe.Add(a, uint32(ag)+32))
	*(*int64)(unsafe.Add(a, uint32(d+cW))) = gG
	*(*int64)(unsafe.Add(a, uint32(d+12))) = gF
	bs = 4
	*(*int64)(unsafe.Add(a, uint32(d+bs))) = gE
	cX = ab + 1
	if e != cX {
		d = d + 36
		bm = bm + bs
		l = l + cW
		ab = cX
		bn = bn + bs
		goto aV
	}
	goto aN
aW:
	bp = n + 8
	goto aX
a2:
	m.StepsLeft = b - 1
	Fn10874(m, t, bq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	e8 = Fn3173(m, l3, l1, bp, cN)
	a = m.M
	b = m.StepsLeft
	h = e8
	goto aZ
a0:
	if h&-268435456 != 268435456 {
		br = h
		goto x
	}
	t = h & 268435455
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(t) < uint32(ac) {
		goto a3
	}
	ad = t - ac + 1
	fc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(fc-ac) < uint32(ad) {
		goto a4
	}
	cP = ac
a5:
	ff = *(*int32)(unsafe.Add(a, uint32(l4)))
	cQ = 2
	ae = ff + cP<<(uint(cQ)%32)
	cR = ae + ad<<(uint(cQ)%32)
	cS = ae + 4
	if uint32(cS) < uint32(cR) {
		goto a6
	}
	cT = cS
a7:
	cU = (cT+(ae^-1))&-4 + 4
	if cU != 0 {
		goto a8
	}
a9:
	fg = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bq = fg + ad
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bq
	if uint32(bq) <= uint32(t) {
		goto a2
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(fh+t<<2))) = n
	af = h
	goto y
a3:
	fa = *(*int32)(unsafe.Add(a, uint32(l4)))
	cO = fa + t<<2
	fb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fb != 0 {
		br = h
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = n
	af = h
	goto y
ba:
	fi = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(fi)
	goto a1
a4:
	m.StepsLeft = b - 1
	fd = Fn1587(m, l4, ad)
	a = m.M
	b = m.StepsLeft
	if fd == 0 {
		goto ba
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cP = fe
	goto a5
a6:
	cT = cR
	goto a7
a8:
	base.MemoryFill(m, ae, int32(0), cU)
	goto a9
aO:
	bv = 4
	ai = 0
	goto aR
aP:
	cZ = cY
	goto aQ
aS:
	aj = ai - ah
	if 1073741823 < uint32(aj) {
		goto z
	}
	ak = aj << 2
	fn = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(fn) < uint32(ak) {
		goto bb
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if al == 0 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bx = (0-bw)&7 + bw
	by = bx + ak
	fp = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if base.B2i32(uint32(fp) < uint32(by))|base.B2i32(uint32(by) < uint32(bw)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = by
	if bx != 0 {
		A = bx
		goto B
	}
A:
	m.StepsLeft = b - 1
	fq = Fn2611(m, l2, ak)
	a = m.M
	b = m.StepsLeft
	A = fq
B:
	if A == 0 {
		goto z
	}
	if uint32(ah) < uint32(ai) {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	df = 1
	goto aU
C:
	de = 0
	goto aT
z:
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(fE)
	goto C
bb:
	m.StepsLeft = b - 1
	fo = Fn2612(m, l2, ak)
	a = m.M
	b = m.StepsLeft
	A = fo
	goto B
bc:
	if bv != 0 {
		goto be
	}
	c0 = 4
bf:
	bz = A
	c1 = aj
	bA = ah<<2 + c0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bA)))
	o = fr & -8
	if o == 0 {
		goto bh
	}
	fs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if c2&64 != 0 {
		goto bi
	}
	bB = fs
bj:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c2&1024 != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	fu = Fn3179(m, l3, l1, bB, c3)
	a = m.M
	b = m.StepsLeft
	i = fu
bl:
	if i != 0 {
		goto bm
	}
bn:
	bD = 0
D:
	ap = bD
E:
	if ap == 0 {
		goto C
	}
	db = ap
bo:
	*(*int32)(unsafe.Add(a, uint32(bz))) = db
	dc = 4
	dd = c1 - 1
	if dd != 0 {
		bz = bz + dc
		c1 = dd
		bA = bA + dc
		goto bg
	}
	goto bd
be:
	c0 = bv
	goto bf
bh:
	db = 0
	goto bo
bi:
	bB = o + 8
	goto bj
bp:
	m.StepsLeft = b - 1
	Fn10874(m, u, bC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	ft = Fn3173(m, l3, l1, bB, c3)
	a = m.M
	b = m.StepsLeft
	i = ft
	goto bl
bm:
	if i&-268435456 != 268435456 {
		bD = i
		goto D
	}
	u = i & 268435455
	am = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(u) < uint32(am) {
		goto bq
	}
	an = u - am + 1
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(fx-am) < uint32(an) {
		goto br
	}
	c5 = am
bs:
	fA = *(*int32)(unsafe.Add(a, uint32(l4)))
	c6 = 2
	ao = fA + c5<<(uint(c6)%32)
	c7 = ao + an<<(uint(c6)%32)
	c8 = ao + 4
	if uint32(c8) < uint32(c7) {
		goto bt
	}
	c9 = c8
bu:
	da = (c9+(ao^-1))&-4 + 4
	if da != 0 {
		goto bv
	}
bw:
	fB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bC = fB + an
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bC
	if uint32(bC) <= uint32(u) {
		goto bp
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(fC+u<<2))) = o
	ap = i
	goto E
bq:
	fv = *(*int32)(unsafe.Add(a, uint32(l4)))
	c4 = fv + u<<2
	fw = *(*int32)(unsafe.Add(a, uint32(c4)))
	if fw != 0 {
		bD = i
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = o
	ap = i
	goto E
bx:
	fD = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(fD)
	goto bn
br:
	m.StepsLeft = b - 1
	fy = Fn1587(m, l4, an)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		goto bx
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	c5 = fz
	goto bs
bt:
	c9 = c7
	goto bu
bv:
	base.MemoryFill(m, ao, int32(0), da)
	goto bw
g:
	if bV == 0 {
		aP = I
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 17179869184
	dw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(l5)))
	aF = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if uint32(dw) < uint32(gg) {
		goto by
	}
bz:
	goto a
bA:
	gc = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gd = m.G0
	aE = gd - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(aE))) = -1
	m.StepsLeft = b - 1
	ge = Fn10873(m, 8584077, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ge
	base.Wasm_trap_unreachable()
	for {
	}
F:
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(gb)
	bV = 0
	goto g
G:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+80))
	di = fH + dg*20
	bE = *(*int32)(unsafe.Add(a, uint32(di)))
	if uint32(dh) < uint32(bE) {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(di)+4))
	fI = base.B2i32(ar == -1)
	dj = dh - bE
	if base.B2i32(fI == 0)&base.B2i32(uint32(dj) < uint32(ar)) != 0 {
		goto G
	}
	if ar == -1 {
		goto bB
	}
	B = ar
bC:
	if B != 0 {
		goto bD
	}
bE:
	bV = 1
	goto g
bB:
	B = dj
	goto bC
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(aq)+96))
	if dk != 0 {
		goto bF
	}
	bF = 4
bG:
	bG = bF
	bH = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if fJ&-268435456 != 1879048192 {
		f = bH
		goto bI
	}
	dl = bH + 1
	if B != dl {
		bG = bG + 4
		bH = dl
		goto bH
	}
	f = B
bI:
	dm = 0
	if 1073741823 < uint32(f) {
		v = dm
		goto h
	}
	as = f << 2
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(fK) < uint32(as) {
		goto bJ
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if at == 0 {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bJ = (0-bI)&7 + bI
	bK = bJ + as
	fM = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if base.B2i32(uint32(fM) < uint32(bK))|base.B2i32(uint32(bK) < uint32(bI)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bK
	if bJ != 0 {
		v = bJ
		goto h
	}
H:
	m.StepsLeft = b - 1
	fN = Fn2611(m, l2, as)
	a = m.M
	b = m.StepsLeft
	v = fN
h:
	dS = base.I64_extend_i32_u(f)
	dT = dS * 20
	if base.I32_wrap_i64(int64(uint64(dT)>>32)) != 0 {
		w = dm
		goto i
	}
	au = base.I32_wrap_i64(dT)
	fO = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(fO) < uint32(au) {
		goto bK
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if av == 0 {
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bM = (0-bL)&7 + bL
	bN = bM + au
	fQ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if base.B2i32(uint32(fQ) < uint32(bN))|base.B2i32(uint32(bN) < uint32(bL)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bN
	if bM != 0 {
		w = bM
		goto i
	}
I:
	m.StepsLeft = b - 1
	fR = Fn2611(m, l2, au)
	a = m.M
	b = m.StepsLeft
	w = fR
i:
	dU = dS * 36
	if base.I32_wrap_i64(int64(uint64(dU)>>32)) != 0 {
		goto F
	}
	aw = base.I32_wrap_i64(dU)
	fS = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(fS) < uint32(aw) {
		goto bL
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ax == 0 {
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bP = (0-bO)&7 + bO
	bQ = bP + aw
	fU = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if base.B2i32(uint32(fU) < uint32(bQ))|base.B2i32(uint32(bQ) < uint32(bO)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bQ
	if bP != 0 {
		C = bP
		goto K
	}
J:
	m.StepsLeft = b - 1
	fV = Fn2611(m, l2, aw)
	a = m.M
	b = m.StepsLeft
	C = fV
K:
	bR = 0
	if base.B2i32(C == bR)|(base.B2i32(v == bR)|base.B2i32(w == bR)) != 0 {
		goto F
	}
	if f != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto bE
bF:
	bF = dk + bE<<2
	goto bG
bJ:
	m.StepsLeft = b - 1
	fL = Fn2612(m, l2, as)
	a = m.M
	b = m.StepsLeft
	v = fL
	goto h
bK:
	m.StepsLeft = b - 1
	fP = Fn2612(m, l2, au)
	a = m.M
	b = m.StepsLeft
	w = fP
	goto i
bL:
	m.StepsLeft = b - 1
	fT = Fn2612(m, l2, aw)
	a = m.M
	b = m.StepsLeft
	C = fT
	goto K
bM:
	c = C
	p = w
	bS = v
	ay = I
	bT = bF
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == ay {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bT)))
	az = fW & 268435455
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	dn = *(*int32)(unsafe.Add(a, uint32(aA)))
	fX = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if uint32(fX) <= uint32(az) {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(dn)+80))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ay | 1879048192
	do = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = do
	H = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(p))) = H
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	*(*int64)(unsafe.Add(a, uint32(c+28))) = H
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if fZ == do {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aB)+80))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+18)))
	if f1&4 == 0 {
		goto bA
	}
	dp = fY + az*20
	aC = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if aC != 0 {
		goto bP
	}
bQ:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(dp)+16)))
	*(*uint16)(unsafe.Add(a, uint32(p+16))) = uint16(f7)
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ds)+84))
	if uint32(f8) <= uint32(az) {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ds)+88))
	dt = 36
	D = f9 + az*dt
	ga = *(*int32)(unsafe.Add(a, uint32(D)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ga
	gH = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(c))) = gK
	du = 4
	dv = ay + 1
	if f != dv {
		c = c + dt
		p = p + 20
		bS = bS + du
		ay = dv
		bT = bT + du
		goto bO
	}
	goto bN
bP:
	if aC&-268435456 != 268435456 {
		aD = aC
		goto L
	}
	dq = aC & 268435455
	f2 = *(*int32)(unsafe.Add(a, uint32(aB)+140))
	if uint32(f2) <= uint32(dq) {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aB)+144))
	bU = *(*int32)(unsafe.Add(a, uint32(f3+dq<<2)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+8)))
	if f4&1 == 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	f6 = Fn3175(m, l3, l1, bU)
	a = m.M
	b = m.StepsLeft
	aD = f6
L:
	dr = 0
	if aD == dr {
		bV = dr
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aD
	goto bQ
bR:
	m.StepsLeft = b - 1
	f5 = Fn3174(m, l3, l1, bU)
	a = m.M
	b = m.StepsLeft
	aD = f5
	goto L
j:
	aP = b4
	goto c
by:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	gh = *(*int32)(unsafe.Add(a, uint32(aF)+80))
	dy = gh + dw*20
	bW = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(dx) < uint32(bW) {
		goto M
	}
	aG = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	gi = base.B2i32(aG == -1)
	dz = dx - bW
	if base.B2i32(gi == 0)&base.B2i32(uint32(dz) < uint32(aG)) != 0 {
		goto M
	}
	if aG == -1 {
		goto bS
	}
	E = aG
bT:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != aH {
		goto bU
	}
bV:
	b4 = 1
	goto j
k:
	goto bz
M:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
N:
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(gz)
	b4 = 0
	goto j
bS:
	E = dz
	goto bT
bU:
	aI = E - aH
	if 1073741823 < uint32(aI) {
		goto N
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)+96))
	aJ = aI << 2
	gj = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(gj) < uint32(aJ) {
		goto bW
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aK == 0 {
		goto O
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bY = (0-bX)&7 + bX
	bZ = bY + aJ
	gl = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if base.B2i32(uint32(gl) < uint32(bZ))|base.B2i32(uint32(bZ) < uint32(bX)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bZ
	if bY != 0 {
		F = bY
		goto P
	}
O:
	m.StepsLeft = b - 1
	gm = Fn2611(m, l2, aJ)
	a = m.M
	b = m.StepsLeft
	F = gm
P:
	if F == 0 {
		goto N
	}
	dB = E - aH
	if uint32(dB) <= uint32(E) {
		goto bX
	}
	dC = 0
bY:
	dD = 2
	if dA != 0 {
		goto bZ
	}
	dE = 4
b0:
	b0 = F
	dF = aI
	b1 = dC
	b2 = aH<<(uint(dD)%32) + dE
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b1 != 0 {
		goto b2
	}
	goto k
bW:
	m.StepsLeft = b - 1
	gk = Fn2612(m, l2, aJ)
	a = m.M
	b = m.StepsLeft
	F = gk
	goto P
bX:
	dC = dB
	goto bY
bZ:
	dE = dA + bW<<(uint(dD)%32)
	goto b0
b3:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI
	goto bV
Q:
	*(*int32)(unsafe.Add(a, uint32(b0))) = dI
	dJ = 1
	dK = 4
	dL = dF - dJ
	if dL != 0 {
		b0 = b0 + dK
		dF = dL
		b1 = b1 - dJ
		b2 = b2 + dK
		goto b1
	}
	goto b3
b4:
	gw = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	gx = m.G0
	aO = gx - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(aO))) = -1
	m.StepsLeft = b - 1
	gy = Fn10873(m, 8584077, aO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = gy
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	aL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if aL == 0 {
		goto b5
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l5)))
	aM = *(*int32)(unsafe.Add(a, uint32(dG)))
	gn = *(*int32)(unsafe.Add(a, uint32(aM)+76))
	if gn == 0 {
		goto k
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aM)+80))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+18)))
	if gq&4 == 0 {
		goto b4
	}
	if aL&-268435456 != 268435456 {
		aN = aL
		goto R
	}
	dH = aL & 268435455
	gr = *(*int32)(unsafe.Add(a, uint32(aM)+140))
	if uint32(gr) <= uint32(dH) {
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aM)+144))
	b3 = *(*int32)(unsafe.Add(a, uint32(gs+dH<<2)))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+8)))
	if gt&1 == 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	gv = Fn3175(m, l3, l1, b3)
	a = m.M
	b = m.StepsLeft
	aN = gv
R:
	if aN != 0 {
		dI = aN
		goto Q
	}
	b4 = 0
	goto j
b5:
	dI = 0
	goto Q
b6:
	m.StepsLeft = b - 1
	gu = Fn3174(m, l3, l1, b3)
	a = m.M
	b = m.StepsLeft
	aN = gu
	goto R
}
func Fn4231(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var dj, k, X, c, ai, q, dk, dl, bb, bc, bd, be, bf, az, dm, dn int32
	var bg, bh, Y, d, bi, do, dp, aA, dq, dr, ds, bj, dt, du, aB, dv int32
	var dw, dx, bk, dy, dz, aC, dA, dB, dC, bl, dD, dE, aD, dF, dG, dH int32
	var bm, dI, dJ, aE, dK, dL, dM, bn, aF, aG, dN, dO, bo, dP, dQ, aj int32
	var dR, dS, dT, bp, bq, dU, br, ak, aH, dV, dW, bs, dX, bt, bu, bv int32
	var bw, dY, dZ, d0, d1, bx, d2, by, aI, bz, d3, d4, d5, bA, bB, al int32
	var d6, d7, aJ, d8, d9, bC, bD, H, am, Z, ea, eb, aK, ec, ed, bE int32
	var bF, aa, aL, an, ee, ef, aM, eg, eh, ei, ej, ek, aN, el, em, en int32
	var aO, I, u, ao, ap, aP, aQ, B, aR, bG, bH, bI, eo, bJ, bK, bL int32
	var bM, bN, bO, bP, ep, bQ, C, D, ab, aS, bR, bS, eq, er, es, bT int32
	var bU, bV, bW, aT, bX, bY, bZ, b0, J, et, eu, b1, b2, b3, b4, ev int32
	var b5, b6, aq, ew, ex, ey, ez, eA, b7, b8, eB, eC, b9, ca, cb, eD int32
	var eE, aU, eF, eG, eH, eI, eJ, eK, eL, eM, eN, cc, cd, eO, eP, ce int32
	var cf, cg, f, j, ch, eQ, eR, eS, aV, eT, eU, eV, eW, eX, eY, eZ int32
	var ci, cj, ck, e0, e1, e2, aW, e3, e4, e5, e6, cl, cm, e7, e8, e9 int32
	var cn, co, cp, cq, fa, fb, fc, cr, fd, y, aX, cs, K, ct, fe, cu int32
	var L, cv, N, aY, ff, cw, cx, O, ar, as, fg, cy, aZ, cz, cA, cB int32
	var fh, cC, r, z, P, cD, cE, a0, at, a1, cF, cG, cH, cI, cJ, cK int32
	var a2, fi, e, Q, fj, R, ac, S, ad, au, h, fk, cL, a3, cM, cN int32
	var cO, fl, cP, l, i, n, cQ, T, av, aw, E, ax, fm, a4, cR, a5 int32
	var cS, fn, cT, cU, cV, cW, cX, F, p, A, ae, G, cY, cZ, c0, c1 int32
	var a6, c2, U, V, W, af, ag, a7, a8, ay, fo, c3, ah, a9, c4, c5 int32
	var fp, c6, c7, c8, c9, da, db, dc, dd, v, s, w, t, fq, o, x int32
	var fr, fs, ft, fu, fv, ba, fw, fx, fy, fz, fA, fB, de, df, fC, fD int32
	var dg, dh, di, b int32
	_ = fe
	dj = m.G0
	k = dj - 16
	m.G0 = k
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if X < c {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	az = c + 1
G:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = az
	f = 2097152
	j = az
H:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(l0)+40)))
	if l1|base.B2i32(0 <= ch) != 0 {
		goto I
	}
	switch f - 33 {
	case 0, 2, 4, 5, 11, 12, 25, 26, 27, 28, 29, 31, 63, 93:
		goto J
	default:
	}
I:
	if ch&-112 == 0 {
		goto K
	}
L:
	switch f - 36 {
	case 0, 4, 5, 6, 7, 10, 11, 27, 55, 56, 57, 58, 87, 88, 89:
		goto M
	default:
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eX != 0 {
		goto N
	}
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(eZ)
	ci = -1
	if 65535 < uint32(f) {
		goto O
	}
	cj = ci
P:
	if f == 2097152 {
		goto Q
	}
	ck = cj
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ck + j
	b = 0
a:
	m.G0 = k + 16
	m.StepsLeft = g
	return b
q:
	switch Y - 48 {
	case 0:
		goto S
	case 1, 2, 3, 4, 5, 6, 7:
		goto r
	default:
		f = Y
		j = d
		goto H
	case 51:
		goto T
	case 54:
		goto U
	case 62:
		goto V
	case 66:
		goto W
	case 68:
		goto X
	case 69:
		goto Y
	case 70:
		goto Z
	case 72:
		goto aa
	}
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(dn+X))))
	bh = X + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg
	Y = bg
	d = bh
	goto q
F:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = base.B2i32(uint32(ai) <= uint32(k))
	if uint32(ai) <= uint32(k) {
		goto ab
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dk == 1 {
		goto ac
	}
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bb)
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bd = -1
	if 65535 < uint32(bc) {
		goto ad
	}
	be = bd
ae:
	if bc == 2097152 {
		goto af
	}
	bf = be
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bf + X
	az = c
	goto G
ac:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = dl
	d = X
	goto q
ad:
	be = -2
	goto ae
af:
	bf = bd
	goto ag
Y:
	if d < c {
		goto ah
	}
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
e:
	m.StepsLeft = g - 1
	eI = Fn4254(m, l0, k+8)
	a = m.M
	g = m.StepsLeft
	if eI != 0 {
		goto ai
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if eK&144 != 0 {
		goto s
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if eL&1 != 0 {
		goto s
	}
	b = 117
	goto a
aa:
	if d < c {
		goto aj
	}
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
f:
	aO = m.G0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = u + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aR = B - 48
	if 10 <= uint32(aR) {
		goto ak
	}
	bH = aR
al:
	if I < u {
		goto am
	}
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao
	bQ = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ
	C = ao
	D = bQ
	ab = ap
g:
	aS = D - 48
	if 10 <= uint32(aS) {
		goto an
	}
	bS = aS
ao:
	if u <= C {
		goto ap
	}
	if uint32(aQ) <= uint32(aO) {
		goto aq
	}
	if ab&1 != 0 {
		goto h
	}
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bT
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bT)
	bU = -1
	if 65535 < uint32(D) {
		goto ar
	}
	bV = bU
as:
	if D == 2097152 {
		goto at
	}
	bW = bV
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bW + C
h:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bS + bH<<4
	b6 = 1
av:
	aq = b6
i:
	if aq != 0 {
		goto aw
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ex&144 != 0 {
		goto t
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if ey&1 != 0 {
		goto t
	}
	b = 120
	goto a
r:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if d3&144 == 0 {
		goto ax
	}
ay:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if d5 != 0 {
		goto az
	}
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 9
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - bB
	b = bA
	goto a
S:
	if d < c {
		goto aA
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = bz
	goto a
T:
	if c <= d {
		aj = 2097152
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bn+d))))
	if 25 < uint32(aF&223-65) {
		aj = aF
		goto u
	}
	aG = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aG
	if aG < c {
		goto aB
	}
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
j:
	b = aF & 31
	goto a
Z:
	if d < c {
		goto aC
	}
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = 11
	goto a
X:
	if d < c {
		goto aD
	}
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = 9
	goto a
W:
	if d < c {
		goto aE
	}
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = 13
	goto a
V:
	if d < c {
		goto aF
	}
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = 10
	goto a
U:
	if !(d < c) {
		ds = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ds)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
		b = 12
		goto a
	}
	if q != 0 {
		dq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dr
		b = 12
		goto a
	}
	bi = 12
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if do != 0 {
		b = bi
		goto a
	}
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aA
	b = bi
	goto a
aF:
	if q != 0 {
		dv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dw
		b = 10
		goto a
	}
	bj = 10
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dt != 0 {
		b = bj
		goto a
	}
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aB
	b = bj
	goto a
aE:
	if q != 0 {
		dA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dB
		b = 13
		goto a
	}
	bk = 13
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dy != 0 {
		b = bk
		goto a
	}
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aC
	b = bk
	goto a
aD:
	if q != 0 {
		dF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dG
		b = 9
		goto a
	}
	bl = 9
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dD != 0 {
		b = bl
		goto a
	}
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aD
	b = bl
	goto a
aC:
	if q != 0 {
		dK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dL
		b = 11
		goto a
	}
	bm = 11
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dI != 0 {
		b = bm
		goto a
	}
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aE
	b = bm
	goto a
u:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if dR&144 == 0 {
		goto aG
	}
aH:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dT != 0 {
		goto aI
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - bq
	b = bp
	goto a
aB:
	if q != 0 {
		dP = int32(*(*uint8)(unsafe.Add(a, uint32(aG+bn))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dP
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 2
		goto j
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dN != 0 {
		goto j
	}
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dO)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bo)
	goto j
aJ:
	if base.B2i32(aj != 95)&base.B2i32(9 < uint32(aj-48))|l1 != 0 {
		b = 92
		goto a
	}
	dU = m.G0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ak = br + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ak
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ak < aH {
		goto aK
	}
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aH + 1
k:
	b = aj & 31
	goto a
aG:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if dS&1 == 0 {
		goto aJ
	}
	goto aH
aI:
	b = 0
	goto a
aK:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(dU) < uint32(dV)) {
		dY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+ak))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = br + 2
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dZ
		goto k
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dW != 0 {
		goto k
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bs
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bs)
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aH
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bu = -1
	if 65535 < uint32(bt) {
		goto aL
	}
	bv = bu
aM:
	if bt == 2097152 {
		goto aN
	}
	bw = bv
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bw + ak
	goto k
aL:
	bv = -2
	goto aM
aN:
	bw = bu
	goto aO
aA:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d1+d))))
	if 245 < uint32((bx-58)&255) {
		goto r
	}
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		b = 0
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if d2 == 0 {
		by = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(by)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		aI = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aI)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aI
		b = by
		goto a
	}
	b = 0
	goto a
aP:
	al = Y - 48
	if d < c {
		goto aQ
	}
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(d8)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = al
	goto a
ax:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if d4&1 == 0 {
		goto aP
	}
	goto ay
az:
	b = 0
	goto a
v:
	if am&-8 != 48 {
		goto aR
	}
	Z = al<<3 + am - 48
	if H < c {
		goto aS
	}
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = Z
	goto a
aT:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d9+d))))
	bD = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bC
	H = bD
	am = bC
	goto v
aQ:
	if uint32(ai) <= uint32(k) {
		goto aT
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if d6 == 0 {
		d7 = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(d7)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		aJ = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aJ)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aJ
		b = al
		goto a
	}
	H = d
	am = Y
	goto v
aR:
	b = al
	goto a
w:
	if base.B2i32(aL&248 != 48)|base.B2i32(31 < uint32(Z)) != 0 {
		b = Z
		goto a
	}
	an = Z<<3 + aL - 48
	if aa < c {
		goto aU
	}
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ei)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = an
	goto a
aV:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ed+H))))
	bF = H + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bE
	aa = bF
	aL = bE
	goto w
aS:
	if uint32(ai) <= uint32(k) {
		goto aV
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ea != 0 {
		aa = H
		aL = am
		goto w
	}
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eb)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H - aK
	b = Z
	goto a
aU:
	if q != 0 {
		eg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg+aa))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eh
		b = an
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ee != 0 {
		b = an
		goto a
	}
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa - aM
	b = an
	goto a
aj:
	if q != 0 {
		el = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		em = int32(*(*uint8)(unsafe.Add(a, uint32(el+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = em
		goto f
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ej != 0 {
		goto f
	}
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aN
	goto f
x:
	bY = -1
	if 65535 < uint32(B) {
		goto aW
	}
	bZ = bY
aX:
	if B == 2097152 {
		goto aY
	}
	b0 = bZ
aZ:
	J = b0 + I
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	et = base.B2i32(J < u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(et)
	if J < u {
		goto a0
	}
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aq = b5
	goto i
ak:
	bG = aR | 32
	if 6 <= uint32(bG-49) {
		aT = B
		bX = ap
		goto x
	}
	bH = bG - 39
	goto al
am:
	if !(uint32(aO) < uint32(aQ)) {
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(I+aP))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO
		bP = I + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bP
		C = bP
		D = bO
		ab = ap
		goto g
	}
	bI = 1
	if ap&bI != 0 {
		C = I
		D = B
		ab = bI
		goto g
	}
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	bJ = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bK)
	bL = -1
	if 65535 < uint32(B) {
		goto a1
	}
	bM = bL
a2:
	if B == 2097152 {
		goto a3
	}
	bN = bM
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bN + I
	C = u
	D = bJ
	ab = 1
	goto g
a1:
	bM = -2
	goto a2
a3:
	bN = bL
	goto a4
an:
	bR = aS | 32
	if !(5 < uint32(bR-49)) {
		bS = bR - 39
		goto ao
	}
	aT = D
	bX = ab
	goto x
ap:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto h
aq:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(C+aP))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = er
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C + 1
	goto h
ar:
	bV = -2
	goto as
at:
	bW = bU
	goto au
aW:
	bZ = -2
	goto aX
aY:
	b0 = bY
	goto aZ
a0:
	if !(uint32(aO) < uint32(aQ)) {
		ev = int32(*(*uint8)(unsafe.Add(a, uint32(J+aP))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ev
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J + 1
		aq = 0
		goto i
	}
	if bX&1 != 0 {
		b6 = 0
		goto av
	}
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eu)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(b1)
	b2 = -1
	if 65535 < uint32(aT) {
		goto a5
	}
	b3 = b2
a6:
	if aT == 2097152 {
		goto a7
	}
	b4 = b3
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b4 + J
	aq = 0
	goto i
a5:
	b3 = -2
	goto a6
a7:
	b4 = b2
	goto a8
aw:
	ew = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = ew
	goto a
t:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ez != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(eA)
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eC
	b9 = -1
	if 65535 < uint32(b8) {
		goto ba
	}
	ca = b9
bb:
	if b8 == 2097152 {
		goto bc
	}
	cb = ca
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eB + cb
	b = b7
	goto a
a9:
	b = 0
	goto a
ba:
	ca = -2
	goto bb
bc:
	cb = b9
	goto bd
ah:
	if q != 0 {
		eF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eG
		goto e
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eD != 0 {
		goto e
	}
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eE)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aU
	goto e
ai:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b = eJ
	goto a
s:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eM != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(eN)
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eP
	ce = -1
	if 65535 < uint32(cd) {
		goto bf
	}
	cf = ce
bg:
	if cd == 2097152 {
		goto bh
	}
	cg = cf
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eO + cg
	b = cc
	goto a
be:
	b = 0
	goto a
bf:
	cf = -2
	goto bg
bh:
	cg = ce
	goto bi
J:
	if !(j < c) {
		eV = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eV)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
		b = f
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(k) < uint32(eQ)) {
		eT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+j))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eU
		b = f
		goto a
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eR != 0 {
		b = f
		goto a
	}
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j - aV
	b = f
	goto a
bj:
	if f == 99 {
		goto bk
	}
	if j < c {
		goto bl
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
l:
	if f != 107 {
		b = f
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if cr != 0 {
		goto y
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+67)))
	if fd&1 != 0 {
		goto y
	}
	y = m.G0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cs = -1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 65535 < uint32(K) {
		goto bm
	}
	ct = cs
bn:
	fe = base.B2i32(K == 2097152)
	if K == 2097152 {
		goto bo
	}
	cu = ct
bp:
	L = aX + cu
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != 0 {
		cK = aX
		a2 = K
		goto z
	}
	if K == 2097152 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = N + 1
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	O = aX
	ar = K
	as = ff
bq:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if O < N {
		goto br
	}
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aY
	cC = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cC
	r = aY
	z = cC
	P = as
n:
	switch ar - 92 {
	case 0:
		goto bs
	case 1:
		cK = r
		a2 = z
		goto z
	default:
		a0 = r
		at = z
		a1 = P
	}
A:
	if at != 2097152 {
		O = a0
		ar = at
		as = a1
		goto bq
	}
m:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = fq
	x = cv
b:
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	fs = base.B2i32(L < o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fs)
	if L < o {
		goto bt
	}
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fy)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o + 1
o:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if fz != 0 {
		goto B
	}
	b = 107
	goto a
K:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if eW&1 == 0 {
		goto bj
	}
	goto L
M:
	if j < c {
		goto bu
	}
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = f
	goto a
N:
	b = 0
	goto a
O:
	cj = -2
	goto P
Q:
	ck = ci
	goto R
bu:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(k) < uint32(e0)) {
		e3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+j))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e4
		b = f
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if e1 != 0 {
		b = f
		goto a
	}
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j - aW
	b = f
	goto a
bk:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if e6 == 0 {
		cl = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cl)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
		cm = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cm)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j - cm
		b = cl
		goto a
	}
	b = 0
	goto a
bl:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(k) < uint32(e7)) {
		fa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+j))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fb
		goto l
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if e8 != 0 {
		goto l
	}
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e9)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cn)
	co = -1
	if 65535 < uint32(f) {
		goto bv
	}
	cp = co
bw:
	if f == 2097152 {
		goto bx
	}
	cq = cp
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cq + j
	goto l
bv:
	cp = -2
	goto bw
bx:
	cq = co
	goto by
B:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fA != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fB)
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(de)
	df = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fD
	dg = -1
	if 65535 < uint32(df) {
		goto bA
	}
	dh = dg
bB:
	if df == 2097152 {
		goto bC
	}
	di = dh
bD:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fC + di
	b = de
	goto a
y:
	if cr != 0 {
		goto B
	}
	b = 107
	goto a
bm:
	ct = -2
	goto bn
bo:
	cu = cs
	goto bp
z:
	if a2 == 2097152 {
		goto m
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = e + 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	S = cK
	ad = a2
	au = fj
	h = cv
bE:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if S < e {
		goto bF
	}
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fl)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Q
	cP = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cP
	l = cP
	i = Q
	n = au
p:
	switch ad - 91 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	if ad == 40 {
		goto bI
	}
	v = i
	s = l
	w = n
	t = h
c:
	if s != 2097152 {
		S = v
		ad = s
		au = w
		h = t
		goto bE
	}
	o = e
	x = t
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto m
bJ:
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cF
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cF)
	cG = -1
	if 65535 < uint32(z) {
		goto bK
	}
	cH = cG
bL:
	if z == 2097152 {
		goto bM
	}
	cI = cH
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cI + r
	cJ = N
	goto C
br:
	if !(uint32(y) < uint32(cx)) {
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(O+cw))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cA
		cB = O + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cB
		r = cB
		z = cA
		P = as
		goto n
	}
	if as&1 != 0 {
		goto bO
	}
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fg)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	cy = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cy
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aZ)
	if 65535 < uint32(ar) {
		goto bP
	}
	cz = -1
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cz + O
	r = N
	z = cy
	P = aZ
	goto n
bO:
	r = O
	z = ar
	P = 1
	goto n
bP:
	cz = -2
	goto bQ
bs:
	if N <= r {
		goto bR
	}
	if uint32(y) < uint32(cx) {
		goto bS
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(r+cw))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cD
	cE = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cE
	a0 = cE
	at = cD
	a1 = P
	goto A
bR:
	cJ = aY
	goto C
bS:
	if P&1 == 0 {
		goto bJ
	}
	a0 = r
	at = z
	a1 = 1
	goto A
bK:
	cH = -2
	goto bL
bM:
	cI = cG
	goto bN
bF:
	if !(uint32(y) < uint32(ac)) {
		cN = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cN
		cO = S + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cO
		l = cN
		i = cO
		n = au
		goto p
	}
	if au&1 != 0 {
		goto bT
	}
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fk)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	cL = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cL
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a3)
	if 65535 < uint32(ad) {
		goto bU
	}
	cM = -1
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cM + S
	l = cL
	i = e
	n = a3
	goto p
bT:
	l = ad
	i = S
	n = 1
	goto p
bU:
	cM = -2
	goto bV
bH:
	if i < e {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	o = e
	x = h
	goto b
bI:
	if l != 63 {
		goto bX
	}
	if i < e {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	o = e
	x = h
	goto b
bG:
	if l == 2097152 {
		o = e
		x = h
		goto b
	}
	cQ = l
	T = i
	av = l
	aw = n
	E = 0
	ax = n
bZ:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if T < e {
		goto b0
	}
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Q
	cT = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cT
	cU = Q
	cV = aw
	cW = ax
	cX = cT
b1:
	F = cX
	p = cU
	A = 2097152
	ae = cV
	G = cW
D:
	switch av - 91 {
	case 0:
		goto b2
	case 1:
		goto b3
	case 2:
		goto b4
	default:
		U = F
		V = p
		W = A
		af = E
		ag = G
	}
d:
	if W != 2097152 {
		cQ = U
		T = V
		av = W
		aw = ae
		E = af
		ax = ag
		goto bZ
	}
	v = V
	s = U
	w = ae
	t = h
	goto c
b0:
	if !(uint32(y) < uint32(ac)) {
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+R))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
		cS = T + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cS
		F = a5
		p = cS
		A = a5
		ae = aw
		G = ax
		goto D
	}
	if ax&1 != 0 {
		goto b5
	}
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a4)
	if 65535 < uint32(av) {
		goto b6
	}
	cR = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cR + T
	cU = e
	cV = a4
	cW = 1
	cX = 2097152
	goto b1
b5:
	F = cQ
	p = T
	A = av
	ae = aw
	G = 1
	goto D
b6:
	cR = -2
	goto b7
b4:
	if E == 0 {
		goto b8
	}
	U = F
	V = p
	W = A
	af = E - 1
	ag = G
	goto d
b2:
	U = F
	V = p
	W = A
	af = E + int32(uint32(fi)>>7)
	ag = G
	goto d
b3:
	if !(p < e) {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		o = e
		x = h
		goto b
	}
	if !(uint32(y) < uint32(ac)) {
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+R))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
		c2 = p + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c2
		U = a6
		V = c2
		W = a6
		af = E
		ag = G
		goto d
	}
	if G&1 != 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cY)
	cZ = -1
	if 65535 < uint32(A) {
		goto ca
	}
	c0 = cZ
cb:
	if A == 2097152 {
		goto cc
	}
	c1 = c0
cd:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c1 + p
	o = e
	x = h
	goto b
b9:
	U = F
	V = p
	W = A
	af = E
	ag = 1
	goto d
ca:
	c0 = -2
	goto cb
cc:
	c1 = cZ
	goto cd
b8:
	v = p
	s = F
	w = ae
	t = h
	goto c
E:
	v = c6
	s = c7
	w = n
	t = h + 1
	goto c
bX:
	c6 = i
	c7 = l
	goto E
ce:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+R))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
	ay = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ay
	if a8 != 60 {
		goto cf
	}
	if e <= ay {
		goto cg
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ay+R))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah
	a9 = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a9
	if base.B2i32(ah == 33)|base.B2i32(ah == 61) != 0 {
		v = a9
		s = ah
		w = n
		t = h
		goto c
	}
	c4 = a9
	c5 = ah
ch:
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(fp)
	c6 = c4
	c7 = c5
	goto E
bY:
	if uint32(ac) <= uint32(y) {
		goto ce
	}
	if n&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		a7 = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a7)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i - a7
		o = e
		x = h
		goto b
	}
	v = i
	s = 63
	w = 1
	t = h
	goto c
cf:
	v = ay
	s = a8
	w = n
	t = h
	goto c
cg:
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fo)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Q
	c3 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c3
	c4 = Q
	c5 = c3
	goto ch
bW:
	if !(uint32(y) < uint32(ac)) {
		dc = int32(*(*uint8)(unsafe.Add(a, uint32(i+R))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dc
		dd = i + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dd
		v = dd
		s = dc
		w = n
		t = h
		goto c
	}
	if n&1 != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c8
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(c8)
	c9 = -1
	if 65535 < uint32(l) {
		goto cj
	}
	da = c9
ck:
	if l == 2097152 {
		goto cl
	}
	db = da
cm:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = db + i
	o = e
	x = h
	goto b
ci:
	v = i
	s = l
	w = 1
	t = h
	goto c
cj:
	da = -2
	goto ck
cl:
	db = c9
	goto cm
bt:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(y) < uint32(ft)) {
		fw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+L))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fx
		goto o
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fu != 0 {
		goto o
	}
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L - ba
	goto o
bz:
	b = 0
	goto a
bA:
	dh = -2
	goto bB
bC:
	di = dg
	goto bD
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, b9, af, aJ, eV, eW, ca, eX, cb, cc, cd, ce, eY, eZ, e0 int32
	var e1, e2, e3, cf, cg, P, i, e4, e5, e6, ch, e7, ci, cj, ck, cl int32
	var cm, e8, cn, co, e9, cp, cq, n, Q, cr, fa, fb, fc, cs, aK, fd int32
	var ct, cu, fe, cv, cw, ag, ah, cx, cy, D, g, j, h, aL, cz, cA int32
	var cB, aM, cC, cD, cE, u, ff, ai, fg, fh, aj, aN, aO, aP, fi, fj int32
	var aQ, ak, aR, aS, cF, cG, cH, cI, al, R, E, fk, aT, fl, fm, cJ int32
	var cK, cL, cM, fn, cN, cO, fo, cP, cQ, cR, cS, fp, fq, aU, fr, aV int32
	var cT, fs, aW, ft, aX, aY, aZ, a0, F, a1, am, cU, cV, cW, a2, cX int32
	var cY, cZ, v, fu, an, fv, fw, ao, a3, a4, a5, fx, fy, a6, ap, a7 int32
	var a8, c0, c1, c2, a9, S, T, fz, ba, fA, fB, c3, c4, c5, c6, c7 int32
	var fC, c8, c9, fD, da, db, aq, U, V, dc, fE, dd, de, bb, o, df int32
	var dg, dh, w, bc, fF, ar, fG, fH, as, bd, be, bf, fI, fJ, bg, W int32
	var di, dj, fK, fL, bh, dk, dl, dm, fM, dn, fN, fO, X, at, fP, fQ int32
	var do, fR, dp, dq, dr, ds, fS, fT, fU, au, dt, fV, fW, du, dv, bi int32
	var p, dw, dx, dy, x, bj, fX, av, fY, fZ, aw, bk, bl, bm, f0, f1 int32
	var bn, Y, dz, dA, f2, f3, bo, dB, bp, dC, f4, bq, br, ax, f5, f6 int32
	var f7, dD, dE, dF, dG, dH, dI, dJ, f, dK, f8, dL, f9, ga, gb, gc int32
	var gd, ge, gf, dM, gg, q, Z, dN, dO, dP, dQ, bs, ay, aa, bt, bu int32
	var dR, dS, dT, dU, y, az, aA, gh, gi, gj, dV, dW, dX, gk, e, dY int32
	var dZ, d0, d1, d2, r, H, I, bv, gl, gm, d3, k, bw, d4, d5, bx int32
	var by, bz, aB, d6, bA, bB, J, z, K, L, d7, gn, d8, bC, d9, gp int32
	var bD, ea, eb, bE, gq, ec, A, aC, bF, ed, ee, bG, bH, bI, aD, ef int32
	var bJ, bK, eg, bL, gr, eh, gs, ei, gt, s, ab, ej, ek, el, em, bM int32
	var aE, ac, bN, bO, en, eo, ep, eq, B, aF, aG, gu, gv, gw, er, es int32
	var et, gx, d, eu, t, N, O, bP, gy, gz, ev, l, bQ, ew, ex, bR int32
	var bS, bT, aH, ey, bU, bV, gA, ez, eA, eB, bW, eC, gB, bX, bY, ad int32
	var ae, eD, eE, gC, eF, bZ, gD, eG, b0, b1, eH, gE, b2, eI, b3, b4 int32
	var b5, aI, eJ, b6, b7, eK, eL, gF, gG, eM, eN, gH, gI, gJ, gK, eO int32
	var eP, gL, gM, eQ, eR, eS, eT, gN, C, b8, gO int32
	var eU, gP, gQ int64
	_ = gB
	G = m.G0
	c = G + -64
	m.G0 = c
	switch l2 - 68 {
	case 0, 15, 19, 32, 47, 51:
		goto O
	default:
	case 12, 44:
		goto P
	}
	dI = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return
l:
	gN = m.G0
	C = gN - 1056
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 8398187
	b8 = C + 32
	m.StepsLeft = b - 1
	Fn3720(m, b8, 8452071, C+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	gO = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, gO, 8631474, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = b8
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dJ + 1
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dK == f8 {
		goto Q
	}
	ei = 0
	gt = m.G0
	s = gt - 16
	m.G0 = s
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	ej = 25550928
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ej
	if f == ei {
		d = ab
		goto b
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ek == 0 {
		d = ab
		goto b
	}
	el = ek
	em = f
	bM = 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = el
	ac = em + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aE-65)&255) < 26 {
		goto T
	}
	bN = aE
U:
	bO = bN & 255
	switch bO - 32 {
	case 0, 13:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto V
	default:
	}
	if bO == 95 {
		goto w
	}
V:
	if 4 < uint32((bN-9)&255) {
		goto W
	}
w:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if en != 0 {
		aE = en
		ac = ac + 1
		goto S
	}
	eq = bM
X:
	if eq < 2 {
		d = ab
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aG = int32(uint32(aF) >> 1)
	if uint32(aF) <= 161 {
		goto Y
	}
	if uint32(aF) <= 215 {
		goto Z
	}
	if uint32(aF) <= 251 {
		goto aa
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if aG == 126 {
		goto ab
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	d = gx | (es<<16 | et<<24 | er<<8)
b:
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	if eu != 25542640 {
		goto ac
	}
ad:
	m.G0 = s + 16
	t = 0
	if d < t {
		l = t
		goto d
	}
	if uint32(d) < 76 {
		N = 3
		O = 0
		goto i
	}
	if uint32(d) < 4096 {
		l = t
		goto d
	}
	if uint32(d) < 4123 {
		goto ae
	}
	if uint32(d) < 8192 {
		l = t
		goto d
	}
	if d == 8192 {
		goto af
	}
	if uint32(d) < 12288 {
		l = t
		goto d
	}
	if d == 12288 {
		goto ag
	}
	if uint32(d) < 16384 {
		l = t
		goto d
	}
	if uint32(d) < 16398 {
		goto ah
	}
	if d&2147483646 != 28672 {
		l = t
		goto d
	}
	N = 251
	O = -28672
i:
	bP = *(*int32)(unsafe.Add(a, uint32((d+O)<<3+N<<2)+uint32(_consts[16])))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(bP)+uint32(_consts[17]))))
	if gy <= t {
		l = t
		goto d
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[18]))))
	if gz != 0 {
		goto ai
	}
	ev = 0
aj:
	l = ev
d:
	if l != 0 {
		goto ak
	}
al:
	if d < 0 {
		goto e
	}
	gA = base.B2i32(16397 < uint32(d))
	if 16397 < uint32(d) {
		goto am
	}
	ez = 221
an:
	if 16397 < uint32(d) {
		goto ao
	}
	eA = -16384
ap:
	eB = 0
	bW = 2
	eC = eB
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < 76 {
		ad = 3
		ae = 0
		goto m
	}
	if uint32(d) < 4096 {
		goto e
	}
	if uint32(d) < 4123 {
		goto ar
	}
	if uint32(d) < 8192 {
		goto e
	}
	if d == 8192 {
		goto as
	}
	if uint32(d) < 12288 {
		goto e
	}
	gB = base.B2i32(d == 12288)
	if d == 12288 {
		goto at
	}
	bX = ez
au:
	if d == 12288 {
		goto av
	}
	bY = eA
aw:
	if d == 12288 {
		ad = bX
		ae = bY
		goto m
	}
	if base.B2i32(gA&base.B2i32(d&2147483646 != 28672)|base.B2i32(uint32(d) < 16384) == eB) == 0 {
		goto e
	}
	ad = bX
	ae = bY
m:
	eD = eC + 1
	eE = *(*int32)(unsafe.Add(a, uint32((d+ae)<<3+ad<<2)+uint32(_consts[16])))
	gC = int32(*(*int8)(unsafe.Add(a, uint32(eE)+uint32(_consts[17]))))
	if gC <= eD {
		goto e
	}
	eF = bW
	bZ = eE + 25567233
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gD = Fn1018(m, bZ)
	a = m.M
	b = m.StepsLeft
	eG = gD + bZ
	b0 = 1
	b1 = eG + b0
	eH = eF - b0
	if uint32(b0) < uint32(eH) {
		eF = eH
		bZ = b1
		goto ax
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gE == 0 {
		goto e
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if base.B2i32(b2 == 0)|base.B2i32(b2 != eI) != 0 {
		b6 = b2
		b7 = eI
		goto x
	}
	b3 = f + 1
	b4 = eG + 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if aI == 0 {
		b6 = aI
		b7 = b5
		goto x
	}
	eJ = 1
	if aI == b5 {
		b3 = b3 + eJ
		b4 = b4 + eJ
		goto ay
	}
	b6 = aI
	b7 = b5
x:
	if b6-b7 != 0 {
		bW = bW + 1
		eC = eD
		goto aq
	}
az:
	switch d - 4101 {
	case 0:
		eL = 8192
		goto y
	case 1, 2, 3, 4:
		goto aA
	case 5:
		goto z
	default:
	}
	if d == 28672 {
		goto z
	}
aA:
	eK = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(eK)
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
a:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if gH == 0 {
		goto aB
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gQ
	goto h
n:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if e2&144 != 0 {
		goto A
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if e3&1 != 0 {
		goto A
	}
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cf)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cf
	goto h
O:
	m.StepsLeft = b - 1
	Fn4079(m, l2, l4, l7, l6)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	af = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = af
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if af < aJ {
		goto aC
	}
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(e0)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aJ + 1
o:
	e1 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto h
aC:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(eV)) {
		eY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+af))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b9 + 2
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = eZ
		goto o
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if eW != 0 {
		goto o
	}
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ca
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ca)
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aJ
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cc = -1
	if 65535 < uint32(cb) {
		goto aD
	}
	cd = cc
aE:
	if cb == 2097152 {
		goto aF
	}
	ce = cd
aG:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ce + af
	goto o
aD:
	cd = -2
	goto aE
aF:
	ce = cc
	goto aG
A:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	P = cg + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = P
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if P < i {
		goto aH
	}
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(e9)
	cp = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cp
	cq = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cq
	n = cq
	Q = cp
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l6
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cr
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eU
	if Q != 123 {
		bq = n
		br = i
		ax = Q
		goto q
	}
	if n < i {
		goto aI
	}
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fe)
	cv = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cv
	cw = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cw
	ag = cw
	ah = cv
r:
	cx = G + -44
	cy = G + -28
	D = 0
	g = ag
	j = i
	h = ah
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 61 {
		goto aJ
	}
	if g < j {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aW = j + 1
aL:
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aW
	aX = aW
	aY = 2097152
B:
	aZ = aX
	a0 = j
	F = aY
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 255
	if base.B2i32(9 < uint32((F-48)&a1))&base.B2i32(25 < uint32((F&223-65)&a1))&base.B2i32(F&a1 != 95)|base.B2i32(a0 <= aZ) != 0 {
		bq = aZ
		br = a0
		ax = F
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(am) < uint32(cU) {
		goto aN
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = am - cV
	a2 = cW + 1
	if a2 < 0 {
		goto n
	}
	cX = cU - cV
	cY = cX << 1
	if uint32(a2) < uint32(cY) {
		goto aO
	}
	cZ = a2
aP:
	if 1073741823 <= uint32(cX) {
		goto aQ
	}
	v = cZ
aR:
	if v == 0 {
		goto aS
	}
	if v < 0 {
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if uint32(fv) < uint32(v) {
		goto aT
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a4 = (0-a3)&7 + a3
	a5 = a4 + v
	fx = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if base.B2i32(uint32(fx) < uint32(a5))|base.B2i32(uint32(a5) < uint32(a3)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a5
	if a4 != 0 {
		ap = a4
		goto D
	}
C:
	m.StepsLeft = b - 1
	fy = Fn2611(m, an, v)
	a = m.M
	b = m.StepsLeft
	a6 = fy
aU:
	if a6 == 0 {
		goto l
	}
	ap = a6
D:
	a7 = ap + cW
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(F)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = a7 + (a8 - c0)
	c2 = c0 - a8
	if c2 != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v + ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1
	a9 = a7
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S < T {
		goto aY
	}
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fD)
	da = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = da
	db = T + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = db
	aq = db
	U = da
t:
	if U != 125 {
		aZ = aq
		a0 = T
		F = U
		goto aM
	}
	V = a9 + 1
aZ:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(V) < uint32(dc) {
		goto a0
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	de = V - dd
	bb = de + 1
	if bb < 0 {
		goto n
	}
	o = G + -24
	df = dc - dd
	dg = df << 1
	if uint32(bb) < uint32(dg) {
		goto a1
	}
	dh = bb
a2:
	if 1073741823 <= uint32(df) {
		goto a3
	}
	w = dh
a4:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc
	if w == bc {
		W = bc
		goto E
	}
	if w < 0 {
		goto a5
	}
	fF = *(*int32)(unsafe.Add(a, uint32(cx)))
	ar = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if uint32(fG) < uint32(w) {
		goto a6
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(as)+4))
	be = (0-bd)&7 + bd
	bf = be + w
	fI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if base.B2i32(uint32(fI) < uint32(bf))|base.B2i32(uint32(bf) < uint32(bd)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bf
	if be != 0 {
		W = be
		goto E
	}
F:
	m.StepsLeft = b - 1
	fJ = Fn2611(m, ar, w)
	a = m.M
	b = m.StepsLeft
	bg = fJ
a7:
	if bg == 0 {
		goto a8
	}
	W = bg
E:
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	di = de + W
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w + W
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(fK)
	fL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dl = fL + (bh - dk)
	dm = dk - bh
	if dm != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dl
	fM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fM
	dn = dj
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dn + 1
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	X = fN
	at = fO
bc:
	if X < at {
		goto bd
	}
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fU)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = at + 1
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(au) < uint32(dt) {
		goto be
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dv = au - du
	bi = dv + 1
	if bi < 0 {
		goto n
	}
	p = G + -24
	dw = dt - du
	dx = dw << 1
	if uint32(bi) < uint32(dx) {
		goto bf
	}
	dy = bi
bg:
	if 1073741823 <= uint32(dw) {
		goto bh
	}
	x = dy
bi:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cy
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bj
	if x == bj {
		Y = bj
		goto G
	}
	if x < 0 {
		goto bj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cy)))
	av = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if uint32(fY) < uint32(x) {
		goto bk
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bl = (0-bk)&7 + bk
	bm = bl + x
	f0 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if base.B2i32(uint32(f0) < uint32(bm))|base.B2i32(uint32(bm) < uint32(bk)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bm
	if bl != 0 {
		Y = bl
		goto G
	}
H:
	m.StepsLeft = b - 1
	f1 = Fn2611(m, av, x)
	a = m.M
	b = m.StepsLeft
	bn = f1
bl:
	if bn == 0 {
		goto bm
	}
	Y = bn
G:
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	dz = dv + Y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x + Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = f3 + (bo - dB)
	dC = dB - bo
	if dC != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bp
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f4
	dJ = dA
	f = bp
	goto v
aH:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(e4)) {
		e8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(e8+P))))
		co = cg + 2
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = co
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cn
		n = co
		Q = cn
		goto p
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if e5 == 1 {
		goto bp
	}
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ch
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ch)
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cj = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cj
	ck = -1
	if 65535 < uint32(ci) {
		goto bq
	}
	cl = ck
br:
	if ci == 2097152 {
		goto bs
	}
	cm = cl
bt:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cm + P
	n = i
	Q = cj
	goto p
bp:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = P
	Q = e6
	goto p
bq:
	cl = -2
	goto br
bs:
	cm = ck
	goto bt
q:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if f5 == 0 {
		goto bu
	}
bv:
	dH = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dH
	goto h
aI:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(fa)) {
		fd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		ct = int32(*(*uint8)(unsafe.Add(a, uint32(fd+n))))
		cu = n + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cu
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ct
		ag = cu
		ah = ct
		goto r
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fb != 0 {
		ag = n
		ah = 123
		goto r
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
	cs = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cs
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n - aK
	ag = i
	ah = cs
	goto r
aJ:
	if h == 125 {
		X = g
		at = j
		goto bc
	}
	aL = 255
	if base.B2i32(9 < uint32((h-48)&aL))&base.B2i32(25 < uint32((h&223-65)&aL))&base.B2i32(h&aL != 95)|base.B2i32(j <= g) != 0 {
		bq = g
		br = j
		ax = h
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(D) < uint32(cz) {
		goto bw
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cB = D - cA
	aM = cB + 1
	if aM < 0 {
		goto n
	}
	cC = cz - cA
	cD = cC << 1
	if uint32(aM) < uint32(cD) {
		goto bx
	}
	cE = aM
by:
	if 1073741823 <= uint32(cC) {
		goto bz
	}
	u = cE
bA:
	if u == 0 {
		goto bB
	}
	if u < 0 {
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if uint32(fg) < uint32(u) {
		goto bC
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aO = (0-aN)&7 + aN
	aP = aO + u
	fi = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if base.B2i32(uint32(fi) < uint32(aP))|base.B2i32(uint32(aP) < uint32(aN)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aP
	if aO != 0 {
		ak = aO
		goto J
	}
I:
	m.StepsLeft = b - 1
	fj = Fn2611(m, ai, u)
	a = m.M
	b = m.StepsLeft
	aQ = fj
bD:
	if aQ == 0 {
		goto l
	}
	ak = aQ
J:
	aR = ak + cB
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(h)
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cG = aR + (aS - cF)
	cH = cF - aS
	if cH != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + ak
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cG
	cI = aR
bG:
	al = cI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if R < E {
		goto bH
	}
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fo)
	cP = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cP
	cQ = E + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cQ
	cR = cQ
	cS = cP
bI:
	D = al
	g = cR
	j = E
	h = cS
	goto s
bw:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(h)
	cI = D
	goto bG
bx:
	cE = cD
	goto by
bz:
	u = 2147483647
	goto bA
bB:
	ak = 0
	goto J
bC:
	m.StepsLeft = b - 1
	fh = Fn2612(m, ai, u)
	a = m.M
	b = m.StepsLeft
	aQ = fh
	goto bD
bE:
	base.MemoryCopy(m, cG, aS, cH)
	goto bF
bH:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(fk)) {
		fn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		cN = int32(*(*uint8)(unsafe.Add(a, uint32(fn+R))))
		cO = R + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cO
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cN
		cR = cO
		cS = cN
		goto bI
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fl != 0 {
		D = al
		g = R
		j = E
		h = aT
		goto s
	}
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cJ
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cJ)
	cK = -1
	if 65535 < uint32(aT) {
		goto bJ
	}
	cL = cK
bK:
	if aT == 2097152 {
		goto bL
	}
	cM = cL
bM:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cM + R
	D = al
	g = E
	j = E
	h = 2097152
	goto s
bJ:
	cL = -2
	goto bK
bL:
	cM = cK
	goto bM
aK:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(fp) {
		goto bN
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(fr+g))))
	cT = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cT
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aV
	if aV != 125 {
		aX = cT
		aY = aV
		goto B
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = fs
	goto aZ
bN:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fq != 0 {
		aX = g
		aY = 61
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aU
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g - aU
	aW = j
	goto aL
aN:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(F)
	a9 = am
	goto aX
aO:
	cZ = cY
	goto aP
aQ:
	v = 2147483647
	goto aR
aS:
	ap = 0
	goto D
aT:
	m.StepsLeft = b - 1
	fw = Fn2612(m, an, v)
	a = m.M
	b = m.StepsLeft
	a6 = fw
	goto aU
aV:
	base.MemoryCopy(m, c1, a8, c2)
	goto aW
aY:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(fz)) {
		fC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		c8 = int32(*(*uint8)(unsafe.Add(a, uint32(fC+S))))
		c9 = S + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = c9
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c8
		aq = c9
		U = c8
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fA != 0 {
		goto bO
	}
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fB)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = T
	c3 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c3
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c4
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(c4)
	c5 = -1
	if 65535 < uint32(ba) {
		goto bP
	}
	c6 = c5
bQ:
	if ba == 2097152 {
		goto bR
	}
	c7 = c6
bS:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c7 + S
	aq = T
	U = c3
	goto t
bO:
	aq = S
	U = ba
	goto t
bP:
	c6 = -2
	goto bQ
bR:
	c7 = c5
	goto bS
a0:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(fE)
	dn = V
	goto bb
a1:
	dh = dg
	goto a2
a3:
	w = 2147483647
	goto a4
a8:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.StepsLeft = b - 1
	fH = Fn2612(m, ar, w)
	a = m.M
	b = m.StepsLeft
	bg = fH
	goto a7
a9:
	base.MemoryCopy(m, dl, bh, dm)
	goto ba
bd:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(fP)) {
		fS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS+X))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = X + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = fT
		goto u
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fQ != 0 {
		goto u
	}
	do = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = do
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(do)
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fR)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = at
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dq = -1
	if 65535 < uint32(dp) {
		goto bT
	}
	dr = dq
bU:
	if dp == 2097152 {
		goto bV
	}
	ds = dr
bW:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ds + X
	goto u
bT:
	dr = -2
	goto bU
bV:
	ds = dq
	goto bW
be:
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dJ = au
	f = fW
	goto v
bf:
	dy = dx
	goto bg
bh:
	x = 2147483647
	goto bi
bm:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.StepsLeft = b - 1
	fZ = Fn2612(m, av, x)
	a = m.M
	b = m.StepsLeft
	bn = fZ
	goto bl
bn:
	base.MemoryCopy(m, bp, bo, dC)
	goto bo
bu:
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = br
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	f7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(f7)
	if l3 != 0 {
		goto bX
	}
	dD = 26
bY:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dD
	dE = -1
	if 65535 < uint32(ax) {
		goto bZ
	}
	dF = dE
b0:
	if ax == 2097152 {
		goto b1
	}
	dG = dF
b2:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dG + bq
	goto bv
bX:
	dD = 7
	goto bY
bZ:
	dF = -2
	goto b0
b1:
	dG = dE
	goto b2
e:
	eN = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(eN)
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	goto a
b3:
	eM = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(eM)
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	goto a
Q:
	dL = base.B2i32(l2 == 80)
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4299(m, G+-24, 8192, f, dL, l4, l5, f9, ga)
	a = m.M
	b = m.StepsLeft
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	if gb == 1 {
		goto b4
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	ge = Fn4300(m, f, l4, dL, gc, gd)
	a = m.M
	b = m.StepsLeft
	if ge != 0 {
		goto b5
	}
	dM = 0
	gg = m.G0
	q = gg - 16
	m.G0 = q
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	dN = 25550928
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dN
	if f == dM {
		e = Z
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dO == 0 {
		e = Z
		goto c
	}
	dP = dO
	dQ = f
	bs = 1
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = dP
	aa = dQ + 1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((ay-65)&255) < 26 {
		goto b8
	}
	bt = ay
b9:
	bu = bt & 255
	switch bu - 32 {
	case 0, 13:
		goto K
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto ca
	default:
	}
	if bu == 95 {
		goto K
	}
ca:
	if 4 < uint32((bt-9)&255) {
		goto cb
	}
K:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dR != 0 {
		ay = dR
		aa = aa + 1
		goto b7
	}
	dU = bs
cc:
	if dU < 2 {
		e = Z
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aA = int32(uint32(az) >> 1)
	if uint32(az) <= 161 {
		goto cd
	}
	if uint32(az) <= 215 {
		goto ce
	}
	if uint32(az) <= 251 {
		goto cf
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if aA == 126 {
		goto cg
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	e = gk | (dW<<16 | dX<<24 | dV<<8)
c:
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if dY != 25542640 {
		goto ch
	}
ci:
	m.G0 = q + 16
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	switch e {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 42, 43, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 64:
		d0 = 1
		goto cj
	default:
	case 65, 66, 67, 68, 69, 70, 71:
		goto ck
	}
	d0 = 0
cj:
	d1 = d0
cl:
	if d1 == 0 {
		goto cm
	}
	r = 0
	if e < r {
		k = r
		goto f
	}
	if uint32(e) < 76 {
		H = 3
		I = 0
		goto j
	}
	if uint32(e) < 4096 {
		k = r
		goto f
	}
	if uint32(e) < 4123 {
		goto cn
	}
	if uint32(e) < 8192 {
		k = r
		goto f
	}
	if e == 8192 {
		goto co
	}
	if uint32(e) < 12288 {
		k = r
		goto f
	}
	if e == 12288 {
		goto cp
	}
	if uint32(e) < 16384 {
		k = r
		goto f
	}
	if uint32(e) < 16398 {
		goto cq
	}
	if e&2147483646 != 28672 {
		k = r
		goto f
	}
	H = 251
	I = -28672
j:
	bv = *(*int32)(unsafe.Add(a, uint32((e+I)<<3+H<<2)+uint32(_consts[16])))
	gl = int32(*(*int8)(unsafe.Add(a, uint32(bv)+uint32(_consts[17]))))
	if gl <= r {
		k = r
		goto f
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[18]))))
	if gm != 0 {
		goto cr
	}
	d3 = 0
cs:
	k = d3
f:
	if k != 0 {
		goto ct
	}
cu:
	J = 1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 0
	if e < z {
		A = z
		goto g
	}
	if uint32(e) < 76 {
		K = 3
		L = 0
		goto k
	}
	if uint32(e) < 4096 {
		A = z
		goto g
	}
	if uint32(e) < 4123 {
		goto cw
	}
	if uint32(e) < 8192 {
		A = z
		goto g
	}
	if e == 8192 {
		goto cx
	}
	if uint32(e) < 12288 {
		A = z
		goto g
	}
	if e == 12288 {
		goto cy
	}
	if uint32(e) < 16384 {
		A = z
		goto g
	}
	if uint32(e) < 16398 {
		goto cz
	}
	if e&2147483646 != 28672 {
		A = z
		goto g
	}
	K = 251
	L = -28672
k:
	if J < 0 {
		goto cA
	}
	d7 = *(*int32)(unsafe.Add(a, uint32((e+L)<<3+K<<2)+uint32(_consts[16])))
	gn = int32(*(*int8)(unsafe.Add(a, uint32(d7)+uint32(_consts[17]))))
	if gn <= J {
		A = z
		goto g
	}
	d8 = d7 + 25567233
	if J != 0 {
		goto cB
	}
	bE = d8
cC:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if gq != 0 {
		goto cD
	}
	ec = 0
cE:
	A = ec
g:
	aC = A
cF:
	if aC == 0 {
		goto b3
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(bF == 0)|base.B2i32(bF != ed) != 0 {
		bJ = bF
		bK = ed
		goto L
	}
	ee = 1
	bG = f + ee
	bH = aC + ee
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if aD == 0 {
		bJ = aD
		bK = bI
		goto L
	}
	ef = 1
	if aD == bI {
		bG = bG + ef
		bH = bH + ef
		goto cG
	}
	bJ = aD
	bK = bI
L:
	if bJ-bK != 0 {
		J = J + 1
		goto cv
	}
cH:
	if base.B2i32(l2 != 80)|base.B2i32(6 < uint32(e-65)) == 0 {
		goto cI
	}
	bL = base.I32_extend8_s(dZ)
	if bL < 0 {
		goto cJ
	}
	if l2 == 80 {
		goto cK
	}
	eh = 8541563
cL:
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4299(m, c, e, eh, 0, l4, l5, bL, gs)
	a = m.M
	b = m.StepsLeft
	goto a
b4:
	gP = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = gP
	goto a
b5:
	gf = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gf)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
cb:
	if bs&1 == 0 {
		e = Z
		goto c
	}
	m.StepsLeft = b - 1
	dS = Fn8531(m, q, bu)
	a = m.M
	b = m.StepsLeft
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dT != 0 {
		dP = dT
		dQ = aa
		bs = dS
		goto b6
	}
	dU = dS
	goto cc
b8:
	bt = ay | 32
	goto b9
cd:
	e = aA - 16
	goto c
ce:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	e = gh | aA<<8 - 20736
	goto c
cf:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	e = gi | (aA<<16 | gj<<8) - 7077888
	goto c
cg:
	e = dW<<8 | dX<<16 | dV
	goto c
ch:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto ci
ck:
	d1 = int32(uint32(dZ) >> 7)
	goto cl
cm:
	d2 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(d2)
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	goto a
cn:
	H = 157
	I = -4096
	goto j
co:
	H = 213
	I = -8192
	goto j
cp:
	H = 217
	I = -12288
	goto j
cq:
	H = 221
	I = -16384
	goto j
cr:
	d3 = bv + 25567233
	goto cs
ct:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(bw == 0)|base.B2i32(bw != d4) != 0 {
		bA = bw
		bB = d4
		goto M
	}
	d5 = 1
	bx = f + d5
	by = k + d5
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if aB == 0 {
		bA = aB
		bB = bz
		goto M
	}
	d6 = 1
	if aB == bz {
		bx = bx + d6
		by = by + d6
		goto cM
	}
	bA = aB
	bB = bz
M:
	if bA-bB == 0 {
		goto cH
	}
	goto cu
cw:
	K = 157
	L = -4096
	goto k
cx:
	K = 213
	L = -8192
	goto k
cy:
	K = 217
	L = -12288
	goto k
cz:
	K = 221
	L = -16384
	goto k
cA:
	aC = 0
	goto cF
cB:
	bC = d8
	d9 = J + 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gp = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	ea = gp + bC + bD
	eb = d9 - bD
	if uint32(bD) < uint32(eb) {
		bC = ea
		d9 = eb
		goto cN
	}
	bE = ea
	goto cC
cD:
	ec = bE
	goto cE
cI:
	eg = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(eg)
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	goto a
cJ:
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4299(m, c, e, 8541563, base.B2i32(l2 == 80), l4, l5, bL, gr)
	a = m.M
	b = m.StepsLeft
	goto a
cK:
	eh = 8555944
	goto cL
W:
	if bM&1 == 0 {
		d = ab
		goto b
	}
	m.StepsLeft = b - 1
	eo = Fn8531(m, s, bO)
	a = m.M
	b = m.StepsLeft
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ep != 0 {
		el = ep
		em = ac
		bM = eo
		goto R
	}
	eq = eo
	goto X
T:
	bN = aE | 32
	goto U
Y:
	d = aG - 16
	goto b
Z:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	d = gu | aG<<8 - 20736
	goto b
aa:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	d = gv | (aG<<16 | gw<<8) - 7077888
	goto b
ab:
	d = es<<8 | et<<16 | er
	goto b
ac:
	m.StepsLeft = b - 1
	Fn1062(m, eu)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	N = 157
	O = -4096
	goto i
af:
	N = 213
	O = -8192
	goto i
ag:
	N = 217
	O = -12288
	goto i
ah:
	N = 221
	O = -16384
	goto i
ai:
	ev = bP + 25567233
	goto aj
ak:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(bQ == 0)|base.B2i32(bQ != ew) != 0 {
		bU = bQ
		bV = ew
		goto N
	}
	ex = 1
	bR = f + ex
	bS = l + ex
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if aH == 0 {
		bU = aH
		bV = bT
		goto N
	}
	ey = 1
	if aH == bT {
		bR = bR + ey
		bS = bS + ey
		goto cO
	}
	bU = aH
	bV = bT
N:
	if bU-bV == 0 {
		goto az
	}
	goto al
am:
	ez = 251
	goto an
ao:
	eA = -28672
	goto ap
ar:
	ad = 157
	ae = -4096
	goto m
as:
	ad = 213
	ae = -8192
	goto m
at:
	bX = 217
	goto au
av:
	bY = -12288
	goto aw
y:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4299(m, c, eL, dK, base.B2i32(l2 == 80), l4, l5, gF, gG)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	eL = d
	goto y
aB:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gI == 0 {
		goto cP
	}
cQ:
	eT = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eT)
	*(*int32)(unsafe.Add(a, uint32(l0))) = eT
	goto h
cP:
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(gJ)
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gK)
	if l3 != 0 {
		goto cR
	}
	eO = 26
cS:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = gM
	eQ = -1
	if 65535 < uint32(eP) {
		goto cT
	}
	eR = eQ
cU:
	if eP == 2097152 {
		goto cV
	}
	eS = eR
cW:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = gL + eS
	goto cQ
cR:
	eO = 7
	goto cS
cT:
	eR = -2
	goto cU
cV:
	eS = eQ
	goto cW
}
func Fn5900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, ep, c, eq, er, t, es, bI, bJ, et, eu, ev, ew, ex, R, ey int32
	var ez, bK, eA, aj, ak, eB, eC, eD, j, K, eE, bL, eF, eG, i, eH int32
	var eI, aH, eJ, aI, aJ, u, v, bM, eK, aK, eL, aL, aM, w, x, bN int32
	var aN, eM, bO, bP, bQ, bR, eN, eO, aO, aP, eP, bS, eQ, eR, bT, bU int32
	var eS, eT, bV, eU, eV, f, aQ, eW, bW, bX, eX, eY, bY, bZ, eZ, S int32
	var b0, aR, b1, al, b2, aS, b3, aT, b4, b5, b6, b7, e0, b8, b9, ca int32
	var cb, cc, aU, cd, aV, aW, ce, e1, cf, cg, ch, am, aX, ci, aY, cj int32
	var e2, ck, e3, cl, e4, cm, cn, e5, e6, an, co, cp, e7, cq, e8, e9 int32
	var cr, fa, fb, fc, fd, T, cs, ct, fe, cu, C, ff, d, fg, cv, cw int32
	var cx, cy, fh, aZ, cz, fi, cA, fj, a0, cB, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, D, cC, ft, fu, fv, cD, fw, fx, cE, fy, L, fz, fA int32
	var fB, fC, cF, cG, cH, fD, fE, cI, cJ, fF, a1, cK, fG, fH, cL, cM int32
	var fI, U, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, cN, fS, cO, ao, cP int32
	var fT, fU, fV, fW, fX, fY, fZ, cQ, f0, f1, E, f2, ap, f3, f4, f5 int32
	var f6, cR, cS, F, V, f7, f8, cT, f9, ga, gb, cU, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, W, y, aq, gm, gn, gp, cV, gq, cW, gr int32
	var a2, X, ar, gs, a3, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var cX, gE, a4, Y, as, gF, a5, gG, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, N, o, cY, gQ, a6, cZ, G, gR, c0, gS, c1, c2, c3, O, c4 int32
	var Z, gT, gU, c5, gV, gW, gX, c6, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var c7, g6, c8, a7, g7, c9, g8, g9, da, db, ha, hb, at, hc, hd, a8 int32
	var a9, dc, he, hf, dd, hg, ba, z, aa, de, df, hh, dg, hi, hj, p int32
	var hk, hl, hm, dh, di, hn, dj, dk, bb, q, ho, hp, bc, hq, hr, hs int32
	var dl, dm, ht, bd, hu, hv, hw, dn, au, hx, do, be, dp, bf, dq, bg int32
	var dr, hy, ds, dt, du, dv, l, hz, A, hA, hB, hC, hD, hE, hF, hG int32
	var dw, hH, hI, hJ, hK, hL, bh, hM, hN, hO, hP, hQ, hR, dx, hS, hT int32
	var hU, av, H, ab, hV, hW, dy, hX, hY, hZ, dz, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, k, h9, ia, bi, dA, ib, ic, id, dB, bj, dC, ie int32
	var ig, B, ih, bk, bl, ii, ij, ik, dD, dE, ac, aw, il, bm, im, in int32
	var io, ip, iq, ir, is, it, iu, dF, iv, iw, bn, bo, dG, ix, dH, dI int32
	var iy, iz, dJ, ax, iA, bp, iB, dK, iC, iD, iE, dL, iF, iG, dM, iH int32
	var dN, iI, iJ, iK, ay, bq, iL, iM, iN, iO, iP, iQ, n, iR, dO, dP int32
	var iS, iT, az, aA, iU, dQ, iV, iW, iX, dR, dS, dT, dU, br, dV, e int32
	var h, iY, aB, iZ, bs, dW, ad, aC, i0, bt, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, i9, ja, g, dX, P, dY, jb, jc, dZ, bu, bv, bw, d0, jd int32
	var je, jf, jg, jh, ji, bx, d1, ae, aD, jj, by, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, d2, jv, jw, jx, d3, Q, jy, r, d4, d5 int32
	var jz, jA, jB, jC, jD, jE, jF, d6, d7, d8, jG, bz, jH, bA, d9, bB int32
	var jI, bC, ea, jJ, af, bD, jK, jL, I, ag, jM, jN, eb, jO, jP, jQ int32
	var ec, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, ed, j1, bE, ah, aE int32
	var j2, bF, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, ee, J, ai, kd int32
	var ke, ef, kf, kg, kh, eg, ki, kj, kk, kl, km, kn, ko, kp, kq, kr int32
	var s, ks, kt, ku, kv, kw int32
	var aF, kx, ky, kz, eh, ei, ej, ek, kA, el, bG, em, en, bH, eo int64
	_, _, _, _, _, _, _, _ = hc, hi, hj, hk, hl, hx, hH, hM
	aG = 0
	ep = m.G0
	c = ep - 80
	m.G0 = c
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	t = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	es = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = es
	bI = *(*int32)(unsafe.Add(a, uint32(er)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 56
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+2318)))
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+2318)) = uint8(ex)
	R = ew & 15
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aG
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l2)))
	bK = c + 36
	m.StepsLeft = b - 1
	eA = Fn5901(m, l0, bI, R, ez, bK, c+24, c+48, c+40)
	a = m.M
	b = m.StepsLeft
	if eA == aG {
		s = aG
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aj == 0 {
		s = 1
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eB&8 != 0 {
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aj+ak<<2)+44))
	j = eD
O:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(K)
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+8)))
	if eF&55297 != 0 {
		goto P
	}
Q:
	if j&8 == 0 {
		goto z
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fF)))
	cK = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if cK&1024 != 0 {
		goto z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a1)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cM = 31
	m.StepsLeft = b - 1
	fI = Fn5878(m, l0, l1, cK|1024, fH, int32(uint32(cL)>>6)&(cL<<27>>(uint(cM)%32))&cM)
	a = m.M
	b = m.StepsLeft
	if fI == 0 {
		s = K
		goto a
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if fJ&32 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	E = Fn3396(m, l0, 29)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		s = K
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	cR = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(f6))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = f3&1999 | 48
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(cS)))
	if F == cR {
		goto m
	}
	V = F & -1048576
	f7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f7 == 0 {
		goto S
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(F-8)))
	cT = f8 & -4
T:
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	ga = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f9)+8))))
	if ga == 0 {
		goto m
	}
	gb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(gb)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(V)+32))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+16)))
	if gc == 1 {
		goto U
	}
V:
	gh = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gh, F, gj)
	a = m.M
	b = m.StepsLeft
m:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cS))), uint32(E))
W:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gk
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	gl = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gl
	if j&16 == 0 {
		goto X
	}
Y:
	N = c + 52
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cY = c + 40
	gQ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a6 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cZ = a6 & -8
	G = c + 16
	gR = *(*int32)(unsafe.Add(a, uint32(G)))
	if cZ != gR {
		goto Z
	}
	c0 = a6 & 7
	gS = *(*int32)(unsafe.Add(a, uint32(N)))
	c1 = c0
	c2 = base.B2i32(c0 == gS-1)
aa:
	c3 = cZ + c1<<2
	O = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	switch O & 7 {
	case 0, 4:
		goto ab
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c3+4))) = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	g6 = *(*int32)(unsafe.Add(a, uint32(c7)+80))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(c7)+80)) = g6 + c8
	a7 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if g7&c8 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
ad:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	da = 1
	db = g9 - da
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = db
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	hb = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if hb != 0 {
		goto ae
	}
	at = 0
af:
	if base.B2i32(uint32(at) < 5)|base.B2i32(uint32(int32(uint32(at)>>2)) < uint32(db)) == 0 {
		goto ag
	}
ah:
	ej = 2
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ej
	*(*int64)(unsafe.Add(a, uint32(o))) = ej
	if c2 == 0 {
		goto u
	}
	hd = *(*int32)(unsafe.Add(a, uint32(N)))
	a8 = hd
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	dc = 2
	he = *(*int32)(unsafe.Add(a, uint32(a9+a8<<(uint(dc)%32))))
	if he != dc {
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(a9)+80))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(a9)+80)) = hf - dd
	hg = *(*int32)(unsafe.Add(a, uint32(N)))
	ba = hg - dd
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		a8 = ba
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(G)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if aa == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if de == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+40)) = de
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = 0
	df = -1048576
	hh = *(*int32)(unsafe.Add(a, uint32(z&df)+32))
	dg = 40
	hi = 48
	hj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hh)+48)), base.Ui32(dg)))
	p = *(*int32)(unsafe.Add(a, uint32(aa&df)+32))
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	hl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(dg)))
	hm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	dh = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if uint32(hm) < uint32(dh) {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	hn = *(*int32)(unsafe.Add(a, uint32(di)+968))
	if hn != 0 {
		goto b
	}
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if dk == -1 {
		goto ai
	}
	bb = dk
aj:
	if uint32(dj) < uint32(bb) {
		goto b
	}
	q = di + 832
	ho = 5
	hp = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(hp+172)))
	hq = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+968))
	if hr != 0 {
		goto b
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	dl = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+2349)) = uint16(dl)
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+2348)) = uint8(dm)
	*(*uint8)(unsafe.Add(a, uint32(q)+2351)) = uint8(dl)
	*(*int64)(unsafe.Add(a, uint32(q)+2340)) = base.I64_extend_i32_u(dj) | base.I64_extend_i32_u(bb)<<32
	if hs == dm {
		goto ak
	}
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+2316)) = uint8(hJ)
	hK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+3196))))
	if hK != 99 {
		goto b
	}
al:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q)+3196)), uint32(ho))
	hL = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(hL)+68))
	hM = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bh)+1260)), base.Ui32(int32(2))))
	hN = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bh)+1276)), uint32(hN))
	m.StepsLeft = b - 1
	Fn7353(m, bh)
	a = m.M
	b = m.StepsLeft
b:
	hO = *(*int32)(unsafe.Add(a, uint32(z)+76))
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = hO
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = 16777215
	hP = *(*int32)(unsafe.Add(a, uint32(z)+80))
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = hP
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(G)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+36))
	*(*int32)(unsafe.Add(a, uint32(G))) = hR
	dx = 8
	*(*int32)(unsafe.Add(a, uint32(N))) = dx
	a8 = dx
	goto A
a:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ks))) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*uint8)(unsafe.Add(a, uint32(ku)+2318)) = uint8(et)
	kv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kw
	m.G0 = c + 80
	m.StepsLeft = b
	return s
N:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(aj+ak<<1)+36)))
	j = eC
	goto O
P:
	eG = m.G0
	i = eG - 32
	m.G0 = i
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if eH&1 == 0 {
		goto v
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eI&1 != 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+uint32(_consts[19]))))
	aI = eJ + 1
	*(*uint16)(unsafe.Add(a, uint32(aH)+uint32(_consts[19]))) = uint16(aI)
	if aI != aI&65535 {
		goto am
	}
an:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aK = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[20])))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+uint32(_consts[21]))))
	aL = eL + 1
	*(*uint16)(unsafe.Add(a, uint32(aK)+uint32(_consts[21]))) = uint16(aL)
	if aL&65535 == aL {
		goto v
	}
	aM = -20480
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = aM + aK
	x = 0
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22]))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23]))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28]))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21]))) = x
	bN = aM + 160
	if bN != 0 {
		aM = bN
		goto ao
	}
v:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	eM = *(*int32)(unsafe.Add(a, uint32(aN)))
	bO = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	if bO&4096 != 0 {
		goto ap
	}
	aO = aN
	aP = bO
aq:
	if aP&16384 != 0 {
		goto ar
	}
	bT = aO
	bU = aP
as:
	if bU&32768 == 0 {
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eS&1 != 0 {
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bT
	m.StepsLeft = b - 1
	Fn7027(m, i+8, eT+2448, i+28)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bV == 0 {
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if uint32(eV) <= 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if base.B2i32(f == 0)|j&16 != 0 {
		goto c
	}
	aQ = int32(uint32(j) >> 12)
	eW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(eW) <= uint32(aQ) {
		goto c
	}
	bW = int32(uint32(j)>>7) & 30
	bX = int32(3) << (uint(bW) % 32)
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+aQ<<2)))
	if bX&eY == 0 {
		goto c
	}
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(c+23))) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bZ != -1 {
		goto at
	}
au:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if eZ == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b0 = -2
	aR = int32(uint32(j) >> 8)
	b1 = aR * -1640531527
	if uint32(b1) <= 1 {
		goto av
	}
	al = b1 & b0
aw:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	aS = int32(uint32(al) >> (uint(b2) % 32))
	b3 = S + aS<<2
	aT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if aT == 0 {
		goto d
	}
	b4 = 32 - b2
	if S != 0 {
		goto ax
	}
	b5 = 0
ay:
	b6 = S + b5<<2
	if al == aT&-2 {
		goto az
	}
aA:
	b8 = -1
	b9 = int32(int64(b8<<(uint(b4)%32)) ^ int64(b8))
	ca = b9 & (aS + 1)
	cb = S + ca<<2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc == 0 {
		goto d
	}
	aU = 2
	cd = cb
	aV = cc
	aW = ca
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == aV&-2 {
		goto aC
	}
aD:
	cf = (aU + aW) & b9
	cg = S + cf<<2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch != 0 {
		aU = aU + 1
		cd = cg
		aV = ch
		aW = cf
		goto aB
	}
d:
	co = 2
	cp = aQ << (uint(co) % 32)
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	cq = cp + e7
	e8 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = e8 & int32(int64(bX)^int64(int32(-1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)))
	cr = e9 + cp
	fa = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = int32(int64(fa) | int64(co<<(uint(bW)%32)))
c:
	fb = *(*int32)(unsafe.Add(a, uint32(l1)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+9)))
	if fd&8 != 0 {
		goto aE
	}
aF:
	cJ = 1
aG:
	m.G0 = i + 32
	if cJ == 0 {
		s = K
		goto a
	}
	goto Q
am:
	aJ = -16384
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aJ + aH
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[29]))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30]))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31]))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[32]))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33]))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34]))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35]))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = v
	bM = aJ + 128
	if bM != 0 {
		aJ = bM
		goto aH
	}
	goto an
aI:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612294
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bP = *(*int32)(unsafe.Add(a, uint32(aN+56)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+1032))
	if bQ == -1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+1032)) = bQ + 1
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(bR)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	aO = bR
	aP = eO
	goto aq
ar:
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6409(m, l0, aO, eP)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	bT = bS
	bU = eR
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bZ + 1
	goto au
av:
	al = b0
	goto aw
ax:
	b5 = int32(1) << (uint(b4) % 32)
	goto ay
B:
	if uint32(ci) < 2 {
		goto d
	}
	aY = aX + 4
	m.StepsLeft = b - 1
	Fn6677(m, aY, l0, 8394883)
	a = m.M
	b = m.StepsLeft
	cj = aX + 16
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if e2&1 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cj == cl {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
C:
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cm = 1
	cn = e4 - cm
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cn
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e6 != 0 {
		goto aK
	}
	an = 0
aL:
	if base.B2i32(uint32(an) < 5)|base.B2i32(uint32(int32(uint32(an)>>2)) < uint32(cn)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7020(m, f+16, int32(uint32(an)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
az:
	b7 = b6 + aS<<5
	e0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if e0 == aR {
		am = b3
		aX = b7
		ci = aT
		goto B
	}
	goto aA
aC:
	ce = b6 + aW<<5
	e1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if e1 == aR {
		am = cd
		aX = ce
		ci = aV
		goto B
	}
	goto aD
aJ:
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	ck = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cj != ck {
		goto aM
	}
aN:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e3 + 1
	goto C
aM:
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto aN
aK:
	an = cm << (uint(32-e5) % 32)
	goto aL
aE:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	cs = T & 7
	if cs == 0 {
		goto aO
	}
	ct = 1
	if T&ct != 0 {
		aF = base.I64_extend_i32_u(int32(uint32(T)>>(uint(ct)%32))) | -541165879296
		goto w
	}
	if cs != 4 {
		aF = -523986010112
		goto w
	}
	aF = base.I64_extend_i32_u(T&-8) | -485331304448
w:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0 + 52
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = fe
	cu = 8466209
	C = 0
	ff = m.G0
	d = ff - 48
	m.G0 = d
	m.StepsLeft = b - 1
	fg = Fn1018(m, cu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cv = Fn5980(m, l0, cu, fg, C)
	a = m.M
	b = m.StepsLeft
	cw = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cx
	if cv != 0 {
		goto aP
	}
	cF = cx
	cG = cw
	cH = C
aQ:
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF
	m.G0 = d + 48
	fD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	cI = 0
	if cH == cI {
		cJ = cI
		goto aG
	}
	goto aF
aO:
	aF = base.I64_extend_i32_u(T) | -489626271744
	goto w
aP:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cy
	fh = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(fh)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	aZ = d + 32
	m.StepsLeft = b - 1
	cz = Fn5436(m, l0, 8637760, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cz
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fi
	if cz == cy {
		L = C
		goto f
	}
	kx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = kx | -489626271744
	cA = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cA
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fj
	a0 = d + 16
	cB = d + 40
	m.StepsLeft = b - 1
	fk = Fn5491(m, l0, a0, 8523187, cB)
	a = m.M
	b = m.StepsLeft
	fl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm
	if fk == 0 {
		L = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cA
	ky = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fn
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ky | -498216206336
	m.StepsLeft = b - 1
	fo = Fn5491(m, l0, a0, 8428180, cB)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	if fo == 0 {
		L = C
		goto f
	}
	m.StepsLeft = b - 1
	fr = Fn5491(m, l0, a0, 8536946, i+16)
	a = m.M
	b = m.StepsLeft
	if fr == 0 {
		L = C
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(fs)+748))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if cC == ft {
		goto aR
	}
	cD = cC
aS:
	fw = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(fw+cD<<2))) = fx
	cE = 1
	fy = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = fy + cE
	L = cE
f:
	fz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cF = fC
	cG = fB
	cH = L
	goto aQ
aT:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	L = C
	goto f
aR:
	m.StepsLeft = b - 1
	fu = Fn1539(m, D+16)
	a = m.M
	b = m.StepsLeft
	if fu == 0 {
		goto aT
	}
	fv = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cD = fv
	goto aS
x:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kq))) = kr
	s = base.B2i32(n != 0)
	goto a
D:
	if n == 0 {
		goto x
	}
	if j&16 == 0 {
		goto aU
	}
aV:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(ee)))
	if J == 0 {
		goto o
	}
	ai = J & -1048576
	kd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if kd == 0 {
		goto aW
	}
	ke = *(*int32)(unsafe.Add(a, uint32(J-8)))
	ef = ke & -4
aX:
	kf = *(*int32)(unsafe.Add(a, uint32(ef)))
	kg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kf)+8))))
	if kg == 0 {
		goto o
	}
	kh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(kh)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+16)))
	if ki == 1 {
		goto aY
	}
E:
	kn = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, kn, J, kp)
	a = m.M
	b = m.StepsLeft
o:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ee))), uint32(n))
	goto x
F:
	bq = *(*int32)(unsafe.Add(a, uint32(ay)))
	iL = *(*int32)(unsafe.Add(a, uint32(bq)))
	iM = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	iQ = Fn5881(m, l0, iL, iM, iN, int32(uint32(iO)>>6)&31, iP)
	a = m.M
	b = m.StepsLeft
	n = iQ
	goto D
R:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(fK != U)|base.B2i32(ak != R-1) != 0 {
		goto G
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if fL&1 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	fM = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fM
	if 2 <= uint32(R) {
		goto aZ
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if fP&16 == 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(U)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cN
	fS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(fS)))
	if cN == 0 {
		ay = cO
		goto F
	}
	ao = cO
	cP = 8
a1:
	fT = *(*int32)(unsafe.Add(a, uint32(ao)))
	fU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.StepsLeft = b - 1
	fW = Fn5880(m, l0, fT, int32(uint32(fU)>>6)&31, c+16, cP, fV, 0)
	a = m.M
	b = m.StepsLeft
	n = fW
	goto D
G:
	m.StepsLeft = b - 1
	fX = Fn5890(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if fX == 0 {
		s = K
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cQ = *(*int32)(unsafe.Add(a, uint32(fZ)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cQ
	f0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	f1 = Fn5901(m, l0, cQ, R, f0, bK, c+24, c+48, c+40)
	a = m.M
	b = m.StepsLeft
	if f1 != 0 {
		goto W
	}
	s = K
	goto a
aZ:
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	ao = fO
	cP = ak
	goto a1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ay = fR
	goto F
S:
	cT = V + 32
	goto T
U:
	gd = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+68))
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf+172)))
	if ge != gg {
		goto m
	}
	goto V
X:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(uint32(j) >> 8)
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	gm = *(*int32)(unsafe.Add(a, uint32(aq)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn+5))))
	if uint32(gp) <= uint32(y) {
		goto a2
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cX = int32(uint32(gD)>>6) & 31
	if uint32(y) < uint32(cX) {
		goto a3
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	a4 = gE + (y-cX)<<3
a4:
	ei = *(*int64)(unsafe.Add(a, uint32(a4)))
	if uint64(ei) < 18446743571198377984 {
		goto g
	}
	Y = base.I32_wrap_i64(ei)
	as = Y & -1048576
	gF = *(*int32)(unsafe.Add(a, uint32(as)))
	if gF != 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(as)+32))
	gG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)+8))))
	if gG == 0 {
		goto g
	}
	gH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as+int32(uint32(Y)>>6)&16380-192)))))
	if int32(uint32(gH)>>(uint(int32(uint32(Y)>>3))%32))&1 != 0 {
		goto g
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+16)))
	if gI == 1 {
		goto a5
	}
a6:
	gN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(Y&-4096)+4)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gN, Y, gP)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(a4))) = -523986010112
a7:
	goto Y
a2:
	cV = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	kz = int64(*(*uint32)(unsafe.Add(a, uint32(cV)+76)))
	gq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cW = int32(uint32(gq)>>6) & 31
	if uint32(y) < uint32(cW) {
		goto a8
	}
	gr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	a2 = gr + (y-cW)<<3
a9:
	eh = *(*int64)(unsafe.Add(a, uint32(a2)))
	if uint64(eh) < 18446743571198377984 {
		goto h
	}
	X = base.I32_wrap_i64(eh)
	ar = X & -1048576
	gs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gs != 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)+8))))
	if gt == 0 {
		goto h
	}
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar+int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(gu)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto h
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if gv == 1 {
		goto ba
	}
bb:
	gA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gA, X, gC)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(a2))) = kz | -541165879296
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = y
	goto a7
a8:
	a2 = W + y<<3 + 16
	goto a9
ba:
	gw = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+68))
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy+172)))
	if gx != gz {
		goto h
	}
	goto bb
a3:
	a4 = W + y<<3 + 16
	goto a4
a5:
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+68))
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL+172)))
	if gK != gM {
		goto g
	}
	goto a6
Z:
	c1 = a6 & 7
	c2 = 0
	goto aa
ab:
	c4 = O & -8
	Z = O & -1048576
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gT == 0 {
		goto bc
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c4-8)))
	c5 = gU & -4
bd:
	gV = *(*int32)(unsafe.Add(a, uint32(c5)))
	gW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gV)+8))))
	if gW == 0 {
		goto n
	}
	gX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(O)>>6)&16380-192)))))
	if int32(uint32(gX)>>(uint(int32(uint32(O)>>3))%32))&1 != 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+16)))
	if gY == 1 {
		goto be
	}
bf:
	g3 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(O&-4096)+4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, g3, c4, g5)
	a = m.M
	b = m.StepsLeft
	goto n
bc:
	c5 = Z + 32
	goto bd
be:
	gZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+68))
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1+172)))
	if g0 != g2 {
		goto n
	}
	goto bf
ac:
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = c9
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = g8 + c9
	goto ad
ae:
	at = da << (uint(32-ha) % 32)
	goto af
ag:
	m.StepsLeft = b - 1
	hc = Fn1135(m, o+16, int32(uint32(at)>>1))
	a = m.M
	b = m.StepsLeft
	goto ah
u:
	m.StepsLeft = b - 1
	Fn5469(m, l0, G, N)
	a = m.M
	b = m.StepsLeft
	hS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(hU)))
	H = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if H == 0 {
		goto p
	}
	ab = H & -1048576
	hV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if hV == 0 {
		goto bg
	}
	hW = *(*int32)(unsafe.Add(a, uint32(H-8)))
	dy = hW & -4
bh:
	hX = *(*int32)(unsafe.Add(a, uint32(dy)))
	hY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hX)+8))))
	if hY == 0 {
		goto p
	}
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(hZ)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+16)))
	if h0 == 1 {
		goto bi
	}
bj:
	h5 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, h5, H, h7)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = hT
	h8 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = h8&-16 | hS
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(h9-12)))
	if 64 <= uint32(ia) {
		goto bk
	}
bl:
	dK = 1
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if iC != dK {
		goto q
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	iE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iE
	m.StepsLeft = b - 1
	Fn7027(m, c+72, iD+2448, c+68)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dL == 0 {
		goto q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if uint32(iG) <= 1 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM == 0 {
		goto q
	}
	iH = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = iH + int32(uint32(j)>>10)&4194300
	iI = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = iI & int32(int64(int32(3)<<(uint(int32(uint32(j)>>7)&30)%32))^int64(int32(-1)))
q:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iK
	s = dK
	goto a
ai:
	bb = dh
	goto aj
ak:
	ht = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(ht)+68))
	if bd != bc {
		goto H
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+968))
	if hv&-2 == 2 {
		goto H
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(hw)+3668)) = uint8(dn)
	au = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	hx = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(au)+4020)), base.Ui32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(au)+944))
	if do == 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(au)+940))
	dp = do << 2
	bf = dp - 4
	dq = 28
	if bf&dq != dq {
		goto bm
	}
	dv = be
bn:
	if uint32(bf) < 28 {
		goto I
	}
	l = dv
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(hz)+2316)) = uint8(A)
	hA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*uint8)(unsafe.Add(a, uint32(hA)+2316)) = uint8(A)
	hB = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*uint8)(unsafe.Add(a, uint32(hB)+2316)) = uint8(A)
	hC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*uint8)(unsafe.Add(a, uint32(hC)+2316)) = uint8(A)
	hD = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*uint8)(unsafe.Add(a, uint32(hD)+2316)) = uint8(A)
	hE = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*uint8)(unsafe.Add(a, uint32(hE)+2316)) = uint8(A)
	hF = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*uint8)(unsafe.Add(a, uint32(hF)+2316)) = uint8(A)
	hG = *(*int32)(unsafe.Add(a, uint32(l+28)))
	*(*uint8)(unsafe.Add(a, uint32(hG)+2316)) = uint8(A)
	dw = l + 32
	if dw != be+dp {
		l = dw
		goto bo
	}
I:
	hH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(au)+4020)), base.Ui32(int32(1))))
	hI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+3196))))
	if hI == 99 {
		goto al
	}
	goto b
H:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	bg = be
	dr = 0 - (int32(uint32(bf)>>2)+1)&7
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bg)))
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(hy)+2316)) = uint8(ds)
	dt = bg + 4
	du = dr + ds
	if du != 0 {
		bg = dt
		dr = du
		goto bp
	}
	dv = dt
	goto bn
bg:
	dy = ab + 32
	goto bh
bi:
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+68))
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+172)))
	if h2 != h4 {
		goto p
	}
	goto bj
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 1 < uint32(dA) {
		goto r
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bi)+36))
	if ib != 0 {
		goto r
	}
	if dA == 1 {
		goto bq
	}
br:
	id = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dB = id - 16
	bj = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	ie = *(*int32)(unsafe.Add(a, uint32(dC)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ig+5))))
	if bj == B {
		goto r
	}
	if uint32(B) < uint32(bj) {
		goto bs
	}
	bn = dB
	bo = dC
bt:
	dG = *(*int32)(unsafe.Add(a, uint32(bn)))
	ix = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dH = int32(uint32(ix)>>6) & 31
	if uint32(B) <= uint32(dH) {
		ax = 0
		goto J
	}
	dI = B - dH
	iy = *(*int32)(unsafe.Add(a, uint32(bo)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	if iz != 25358736 {
		goto bu
	}
bv:
	dJ = 3
	ax = int32(uint32(int32(1)<<(uint(0-base.I32_clz(dI<<(uint(dJ)%32)+15))%32))>>(uint(dJ)%32)) - 2
J:
	if uint32(ax) < uint32(dG) {
		goto bw
	}
	bp = bn
bx:
	kA = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if kA == 1 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = B
bz:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = 16777215
r:
	goto bl
bq:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+44)))
	if ic&16 == 0 {
		goto r
	}
	goto br
bs:
	ih = m.G1
	bk = B << 3
	bl = B
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(k)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	dD = int32(uint32(ik)>>6) & 31
	if uint32(bl) < uint32(dD) {
		goto bB
	}
	dE = ii - dD<<3
bC:
	ek = *(*int64)(unsafe.Add(a, uint32(dE+bk)))
	if uint64(ek) < 18446743571198377984 {
		goto i
	}
	ac = base.I32_wrap_i64(ek)
	aw = ac & -1048576
	il = *(*int32)(unsafe.Add(a, uint32(aw)))
	if il != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	im = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)+8))))
	if im == 0 {
		goto i
	}
	in = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(ac)>>6)&16380-192)))))
	if int32(uint32(in)>>(uint(int32(uint32(ac)>>3))%32))&1 != 0 {
		goto i
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	if io == 1 {
		goto bD
	}
bE:
	is = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(ac&-4096)+4)))
	iu = *(*int32)(unsafe.Add(a, uint32(it<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, is, ac, iu)
	a = m.M
	b = m.StepsLeft
i:
	dF = bl + 1
	if bj != dF {
		bk = bk + 8
		bl = dF
		goto bA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(k)))
	iw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = iw - 16
	bo = iv
	goto bt
bB:
	dE = k + 16
	goto bC
bD:
	ip = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+68))
	ir = *(*int32)(unsafe.Add(a, uint32(ih+172)))
	if iq != ir {
		goto i
	}
	goto bE
bu:
	if uint32(dI) < 7 {
		ax = 6
		goto J
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn6991(m, k, l0, dG, ax)
	a = m.M
	b = m.StepsLeft
	iA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bp = iA - 16
	goto bx
by:
	iB = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = iB
	goto bz
aU:
	iR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dO = 1023
	dP = int32(uint32(iR)>>11) & dO
	if dP == dO {
		goto bF
	}
	dV = dP
bG:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(uint32(j) >> 8)
	if dV == h {
		goto bH
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	ed = int32(uint32(j0)>>6) & 31
	if uint32(h) < uint32(ed) {
		goto bI
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = j1 + (h-ed)<<3
bJ:
	eo = *(*int64)(unsafe.Add(a, uint32(bE)))
	if uint64(eo) < 18446743571198377984 {
		goto j
	}
	ah = base.I32_wrap_i64(eo)
	aE = ah & -1048576
	j2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if j2 != 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	j3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)+8))))
	if j3 == 0 {
		goto j
	}
	j4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE+int32(uint32(ah)>>6)&16380-192)))))
	if int32(uint32(j4)>>(uint(int32(uint32(ah)>>3))%32))&1 != 0 {
		goto j
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+16)))
	if j5 == 1 {
		goto bK
	}
bL:
	ka = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ah&-4096)+4)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ka, ah, kc)
	a = m.M
	b = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(bE))) = -523986010112
	goto aV
bF:
	iS = *(*int32)(unsafe.Add(a, uint32(n)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(iT+5))))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aA == 0 {
		br = az
		goto K
	}
	iU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dQ = iU&15 - 1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if iV&8 != 0 {
		goto bM
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aA+dQ<<2)+44))
	dR = iX
bN:
	dS = int32(uint32(dR) >> 8)
	if dS == 16777215 {
		br = az
		goto K
	}
	dT = dS + 1
	if uint32(az) < uint32(dT) {
		goto bO
	}
	dU = az
bP:
	br = dU
K:
	dV = br
	goto bG
bM:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(aA+dQ<<1)+36)))
	dR = iW
	goto bN
bO:
	dU = dT
	goto bP
bH:
	iY = m.G0
	aB = iY - 16
	m.G0 = aB
	iZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bs = int32(uint32(iZ)>>6) & 31
	if uint32(h) < uint32(bs) {
		goto bQ
	}
	ji = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = h - bs
	d1 = ji + bx<<3
	em = *(*int64)(unsafe.Add(a, uint32(d1)))
	if uint64(em) < 18446743571198377984 {
		goto k
	}
	ae = base.I32_wrap_i64(em)
	aD = ae & -1048576
	jj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if jj != 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	jk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)+8))))
	if jk == 0 {
		goto k
	}
	jl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD+int32(uint32(ae)>>6)&16380-192)))))
	if int32(uint32(jl)>>(uint(int32(uint32(ae)>>3))%32))&1 != 0 {
		goto k
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	if jm == 1 {
		goto bR
	}
bS:
	jr = *(*int32)(unsafe.Add(a, uint32(by)+4))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ae&-4096)+4)))
	jt = *(*int32)(unsafe.Add(a, uint32(js<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, jr, ae, jt)
	a = m.M
	b = m.StepsLeft
k:
	*(*int64)(unsafe.Add(a, uint32(d1))) = -523986010112
	ju = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ju-16)))
	if uint32(h) <= uint32(bs) {
		Q = 0
		goto L
	}
	jv = *(*int32)(unsafe.Add(a, uint32(e)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	if base.B2i32(jx == 25358736)|base.B2i32(7 <= uint32(bx)) == 0 {
		Q = 6
		goto L
	}
	d3 = 3
	Q = int32(uint32(int32(1)<<(uint(0-base.I32_clz(bx<<(uint(d3)%32)+15))%32))>>(uint(d3)%32)) - 2
L:
	if uint32(d2) <= uint32(Q) {
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = jy - 16
	en = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if 1 < uint64(en) {
		goto bT
	}
	bH = 0
bU:
	if Q|base.B2i32(bH != 0) == 0 {
		goto bV
	}
	jD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d6 = 3
	d7 = 16
	m.StepsLeft = b - 1
	d8 = Fn3686(m, jE, jF, e, r, d2<<(uint(d6)%32)+d7, Q<<(uint(d6)%32)+d7)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		goto bW
	}
	af = d8
bX:
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(af))) = Q
	bD = af + 16
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD
s:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I == 0 {
		goto t
	}
	ag = I & -1048576
	jM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if jM == 0 {
		goto bY
	}
	jN = *(*int32)(unsafe.Add(a, uint32(I-8)))
	eb = jN & -4
bZ:
	jO = *(*int32)(unsafe.Add(a, uint32(eb)))
	jP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jO)+8))))
	if jP == 0 {
		goto t
	}
	jQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(jQ)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+16)))
	if jR == 1 {
		goto b0
	}
b1:
	jW = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, jW, I, jY)
	a = m.M
	b = m.StepsLeft
t:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(n))
	m.G0 = aB + 16
	goto x
bQ:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = -523986010112
	dW = e + h<<3 + 16
	el = *(*int64)(unsafe.Add(a, uint32(dW)))
	if uint64(el) < 18446743571198377984 {
		goto l
	}
	ad = base.I32_wrap_i64(el)
	aC = ad & -1048576
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if i0 != 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	i1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bt)+8))))
	if i1 == 0 {
		goto l
	}
	i2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC+int32(uint32(ad)>>6)&16380-192)))))
	if int32(uint32(i2)>>(uint(int32(uint32(ad)>>3))%32))&1 != 0 {
		goto l
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	if i3 == 1 {
		goto b2
	}
b3:
	i8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad&-4096)+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, i8, ad, ja)
	a = m.M
	b = m.StepsLeft
l:
	bG = *(*int64)(unsafe.Add(a, uint32(aB+8)))
	*(*int64)(unsafe.Add(a, uint32(dW))) = bG
	if uint64(bG) < 18446743571198377984 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bG)&-1048576)))
	if g == 0 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dX != e {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(h) < uint32(P) {
		goto b4
	}
	jc = *(*int32)(unsafe.Add(a, uint32(g)+196))
	dZ = jc + P
	if uint32(dZ) < uint32(h) {
		goto y
	}
	bu = h + 1
	bv = dZ
b5:
	if uint32(h) < uint32(P) {
		goto b6
	}
	bw = P
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = bw
	if uint32(bu) < uint32(bv) {
		goto b8
	}
	d0 = bu
b9:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = d0 - bw
ca:
	goto s
b2:
	i4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+68))
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+172)))
	if i5 != i7 {
		goto l
	}
	goto b3
cb:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ca
y:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if jd != 1 {
		goto e
	}
	je = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if je != 0 {
		goto e
	}
	if dX != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = e
	jg = *(*int32)(unsafe.Add(a, uint32(g)+172))
	jh = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(jg) < uint32(jh) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto e
b4:
	dY = h + 1
	if uint32(dY) < uint32(P) {
		goto y
	}
	jb = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bu = dY
	bv = jb + P
	goto b5
b6:
	bw = h
	goto b7
b8:
	d0 = bv
	goto b9
cc:
	m.StepsLeft = b - 1
	jf = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if jf == 0 {
		goto cb
	}
	goto cd
bR:
	jn = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+68))
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+172)))
	if jo != jq {
		goto k
	}
	goto bS
ce:
	jK = *(*int32)(unsafe.Add(a, uint32(e)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK&-1048576)+32))
	m.StepsLeft = b - 1
	Fn3416(m, jL+996, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25516624
	goto s
bT:
	bH = en & 4294967295
	goto bU
bV:
	if r&1048575 == 0 {
		goto ce
	}
	d4 = 25516624
	d5 = r & -1048576
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+8)))
	if jz != 2 {
		bD = d4
		goto M
	}
	jA = *(*int32)(unsafe.Add(a, uint32(e)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA&-1048576)+32))
	jC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5+int32(uint32(r)>>17)&4)+192))))
	if int32(uint32(jC)>>(uint(int32(uint32(r)>>14))%32))&1 != 0 {
		bD = d4
		goto M
	}
	m.StepsLeft = b - 1
	Fn3417(m, jB+996, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25516624
	goto s
bW:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= jG {
		goto cf
	}
cg:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = jJ - 16
	goto bX
cf:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bz = l0 + 1104
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bz == jH {
		goto ch
	}
ci:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bB = l0 + 1128
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bB == jI {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto cg
ch:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bA + 3936
	d9 = *(*int32)(unsafe.Add(a, uint32(bA)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = d9
	*(*int32)(unsafe.Add(a, uint32(d9))) = bz
	*(*int32)(unsafe.Add(a, uint32(bA)+3940)) = bz
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bC + 3816
	ea = *(*int32)(unsafe.Add(a, uint32(bC)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ea
	*(*int32)(unsafe.Add(a, uint32(ea))) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+3820)) = bB
	goto ck
bY:
	eb = ag + 32
	goto bZ
b0:
	jS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+68))
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU+172)))
	if jT != jV {
		goto t
	}
	goto b1
bI:
	bE = e + h<<3 + 16
	goto bJ
bK:
	j6 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+68))
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8+172)))
	if j7 != j9 {
		goto j
	}
	goto bL
aW:
	ef = ai + 32
	goto aX
aY:
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+68))
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl+172)))
	if kk != km {
		goto o
	}
	goto E
	goto E
}
func Fn6378(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var P, d1, b, d2, al, q, d3, d4, bc, d5, bd, d6, be, bf, am, d7 int32
	var d8, d9, ea, bg, bh, eb, ec, ed, bi, ee, bj, bk, an, ef, eg, eh int32
	var bl, bm, ei, ej, ek, el, em, en, eo, ep, eq, er, ao, ap, es, et int32
	var eu, ev, ew, aq, ex, ey, ez, eA, bn, x, eB, eC, eD, eE, eF, h int32
	var r, bo, y, eG, eH, bp, eI, eJ, eK, eL, n, bq, Q, eM, eN, br int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, D, bs, bt, bu, ar, eX, bv int32
	var eY, e, as, eZ, e0, s, bw, bx, by, e1, e2, bz, e3, bA, at, e4 int32
	var bB, bC, k, bD, e5, bE, e6, e7, bF, t, e8, bG, bH, e9, fa, fb int32
	var au, z, fc, bI, bJ, fd, bK, bL, fe, bM, bN, bO, bP, av, ff, bQ int32
	var E, bR, fg, bS, R, S, fh, fi, fj, aw, bT, fk, fl, bU, ax, ay int32
	var fm, c, bV, g, f, az, aA, l, fn, fo, fp, bW, bX, bY, bZ, aB int32
	var fq, fr, b0, fs, ft, b1, aC, b2, fu, b3, b4, b5, aD, aE, fv, fw int32
	var b6, fx, fy, aF, b7, b8, b9, fz, ca, cb, cc, cd, ce, aG, fA, fB int32
	var cf, fC, fD, cg, T, U, F, ch, ci, cj, G, V, ck, u, cl, cm int32
	var A, aH, W, cn, aI, i, aJ, co, cp, cq, X, cr, Y, cs, ct, cu int32
	var cv, aK, cw, cx, aL, Z, aa, H, I, aM, cy, fE, cz, cA, cB, cC int32
	var aN, fF, aO, fG, cD, fH, fI, cE, cF, cG, aP, ab, o, cH, cI, cJ int32
	var cK, fJ, fK, fL, fM, cL, fN, fO, fP, fQ, cM, cN, cO, cP, aQ, fR int32
	var fS, cQ, fT, fU, cR, aR, cS, fV, cT, cU, cV, aS, aT, fW, fX, cW int32
	var fY, fZ, aU, cX, cY, cZ, f0, c0, c1, c2, c3, c4, aV, f1, f2, c5 int32
	var f3, f4, c6, ac, ad, J, c7, c8, c9, K, ae, da, v, db, dc, B int32
	var aW, af, dd, aX, j, aY, de, df, dg, ag, dh, ah, di, dj, dk, dl int32
	var aZ, dm, dn, a0, ai, aj, L, N, a1, do, f5, dp, dq, dr, ds, a2 int32
	var f6, a3, f7, dt, f8, f9, du, dv, dw, a4, ak, p, dx, dy, dz, dA int32
	var ga, gb, gc, gd, dB, ge, gf, gg, a5, dC, gh, O, gi, gj, gk, gl int32
	var gm, a6, dD, gn, gp, dE, gq, gr, gs, gt, a7, a8, w, gu, gv int32
	var dF, dG, C, a9, ba, bb, dH, dI, dJ, dK, gw, dL, gx, gy, dM, gz int64
	var dN, gA, dO, gB, dP, gC, dQ, gD, dR, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, dS, gN, gO, dT, gP, dU, gQ, dV, gR, dW, gS, dX, gT, dY int64
	var gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var dZ, d0 float64
	_, _ = fl, gp
	P = 0
	d1 = m.G0
	b = d1 - 128
	m.G0 = b
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(d2-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d4 == P {
		h = al
		r = P
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int64)(unsafe.Add(a, uint32(bc)))
	dG = dF & -4294967296
	if dG == -523986010112 {
		h = al
		r = P
		goto g
	}
	if dG != -498216206336 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 68
	be = base.I32_wrap_i64(dF)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	bf = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	if be == 0 {
		a7 = bf
		a8 = q
		goto h
	}
	am = b + 76
	m.StepsLeft = d - 1
	d7 = Fn6364(m, l0, am, b+80)
	a = m.M
	d = m.StepsLeft
	if d7 == 0 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bg = b + 96
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	bh = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[37])))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+1388))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(bi) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	bj = b + 124
	bk = b + 24
	an = b + 104
	ef = *(*int32)(unsafe.Add(a, uint32(bi)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bl = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	if bl != 0 {
		goto y
	}
z:
	m.StepsLeft = d - 1
	ei = Fn6978(m, l0, am, bk, bj, an)
	a = m.M
	d = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b)+16))
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	if ei != 0 {
		goto k
	}
A:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gt
	w = 0
c:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	m.G0 = b + 128
	m.StepsLeft = d
	return w
h:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	w = 0
	goto c
g:
	bo = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if bo != 0 {
		e = bo
		goto e
	}
	y = 0
	eG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG-16))))
	if eH&8 != 0 {
		n = y
		goto b
	}
	dH = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if dH&-4294967296 == -515396075520 {
		n = y
		goto b
	}
	bp = base.I32_wrap_i64(dH)
	if bp == 0 {
		n = y
		goto b
	}
	dI = *(*int64)(unsafe.Add(a, uint32(bp+40)))
	if base.B2i32(dI&8 == 0) == 0 {
		goto B
	}
	if dI&16 == 0 {
		n = y
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if eI != 0 {
		n = y
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if eJ != 0 {
		n = y
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if eK != 0 {
		n = 1
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	n = base.B2i32(eL != 0)
b:
	bq = n
C:
	if bq != 0 {
		goto D
	}
	Q = 0
	eM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM-16))))
	if eN&8 == Q {
		e = Q
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(h+16)))
	eO = *(*int32)(unsafe.Add(a, uint32(br)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if eQ != 25489056 {
		e = Q
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if eR == 0 {
		e = Q
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(br+16)))
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eS)+8))))
	eU = *(*int32)(unsafe.Add(a, uint32(h+32)))
	eV = *(*int32)(unsafe.Add(a, uint32(h)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	D = *(*int32)(unsafe.Add(a, uint32(eW)))
	if base.B2i32(uint32(D) < 25493792)|base.B2i32(25494656 <= uint32(D)) != 0 {
		goto E
	}
	bs = 25494368
	if uint32(D) < uint32(bs) {
		goto F
	}
	bt = bs
G:
	if uint32(D) < 25494080 {
		goto H
	}
	bu = bt
I:
	ar = base.I32_div_s(D-bu, int32(24))
	if base.B2i32(14 < uint32(ar))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ar)%32))&1 == 0) != 0 {
		goto J
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[38])))
	bv = eX
K:
	eY = base.I32_div_u_s(eT-eU, bv)
	e = eY
e:
	as = e + 2
	eZ = base.I32_div_u_s(as, int32(3))
	e0 = base.B2i32(uint32(as) < uint32(e))
	if uint32(as) < uint32(e) {
		goto L
	}
	s = eZ
M:
	if r != 0 {
		goto N
	}
	bw = 1073741824
	if uint32(bw) <= uint32(s) {
		goto O
	}
	bx = s
P:
	bC = base.B2i32(1073741823 < uint32(s))
	k = bx << 2
Q:
	bD = 0
	if base.B2i32(bC|e0 == bD)&base.B2i32(uint32(k) < 1073741823) == bD {
		goto R
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 44
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	t = b + 16
	if uint32(k) < 25 {
		ax = 1
		goto l
	}
	if 1073741823 <= uint32(k) {
		goto S
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+1308)))
	if fb != 1 {
		goto f
	}
	au = (k + 7) & 2147483640
	if 1024 < uint32(au) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	bJ = bI + au
	if uint32(fc) < uint32(bJ) {
		goto T
	}
	bM = bI
	bN = bJ
U:
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	R = bM
	S = 1
i:
	fh = *(*int32)(unsafe.Add(a, uint32(t)+44))
	switch fh - 2 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = k
	ax = 1
l:
	ay = ax
n:
	if ay == 0 {
		O = bF
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if fm != 0 {
		goto X
	}
	c = 25493120
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dK = *(*int64)(unsafe.Add(a, uint32(bV+40)))
	g = base.I32_wrap_i64(dK)
	if dK&-4294967296 != -523986010112 {
		goto Z
	}
	f = 0
aa:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA != 0 {
		goto ab
	}
	l = t
ac:
	fn = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn-16))))
	if fo&8 != 0 {
		goto ad
	}
	if uint32(e) < 12 {
		goto ae
	}
	if f&3 == 0 {
		goto af
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cM = 8
	cN = fQ << (uint(cM) % 32)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cP = 16
	aQ = 63
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cN|cO<<(uint(cP)%32))>>12)&aQ))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cO)>>2)))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cN|cQ)>>6)&aQ))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c+cQ&aQ))))
	*(*int32)(unsafe.Add(a, uint32(l))) = fR<<(uint(cM)%32) | fS | fT<<(uint(cP)%32) | fU<<24
	cR = l + 4
	aR = 3
	cS = f + aR
	if cS&aR == 0 {
		ac = cS
		ad = cR
		J = e - aR
		goto p
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	cT = 8
	cU = fV << (uint(cT) % 32)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	aS = 16
	aT = 63
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cU|cV<<(uint(aS)%32))>>12)&aT))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cV)>>2)))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cU|cW)>>6)&aT))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+cW&aT))))
	*(*int32)(unsafe.Add(a, uint32(cR))) = fW<<(uint(cT)%32) | fX | fY<<(uint(aS)%32) | fZ<<24
	if aA != 0 {
		goto ag
	}
	aU = b + aS
ah:
	cX = aU + 8
	cY = 6
	cZ = f + cY
	if cZ&3 == 0 {
		ac = cZ
		ad = cX
		J = e - cY
		goto p
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	c0 = 8
	c1 = f0 << (uint(c0) % 32)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	c3 = 16
	c4 = 12
	aV = 63
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(c1|c2<<(uint(c3)%32))>>(uint(c4)%32))&aV))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(c2)>>2)))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(c1|c5)>>6)&aV))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+c5&aV))))
	*(*int32)(unsafe.Add(a, uint32(cX))) = f1<<(uint(c0)%32) | f2 | f3<<(uint(c3)%32) | f4<<24
	c6 = 9
	ac = f + c6
	ad = aU + c4
	J = e - c6
p:
	if uint32(J) < 12 {
		ai = ac
		aj = ad
		L = J
		goto q
	}
	c7 = ac
	c8 = ad
	c9 = J
ai:
	K = c7
	ae = c8
	da = c9
aj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = 8
	db = *(*int32)(unsafe.Add(a, uint32(K+v)))
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	B = 16711935
	aW = base.I32_rotr(dc&B, v)
	af = 24
	dd = base.I32_rotr(dc, af)
	aX = aW | dd&B
	j = 63
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aX)>>20)&j))))
	dS = 8
	gN = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aW)>>26)))))
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aX)>>14)&j))))
	dT = 16
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aW)>>(uint(v)%32))&j))))
	dU = 24
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dd)>>2)&j))))
	dV = 32
	aY = 16
	de = 4
	df = *(*int32)(unsafe.Add(a, uint32(K+de)))
	dg = base.I32_rotr(df&B, v)
	ag = dg | base.I32_rotr(df, af)&B
	dh = aX<<(uint(aY)%32) | int32(uint32(ag)>>(uint(aY)%32))
	ah = 12
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dh)>>(uint(ah)%32))&j))))
	dW = 40
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ag)>>22)&j))))
	dX = 48
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(c+dh&j))))
	dY = 56
	*(*int64)(unsafe.Add(a, uint32(ae))) = gM<<(uint(dS)%64) | gN | gO<<(uint(dT)%64) | gP<<(uint(dU)%64) | gQ<<(uint(dV)%64) | gR<<(uint(dW)%64) | gS<<(uint(dX)%64) | gT<<(uint(dY)%64)
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dg)>>10)&j))))
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ag)>>(uint(de)%32))&j))))
	di = base.I32_rotr(db&B, v)
	dj = ag<<(uint(v)%32) | int32(uint32(di)>>(uint(af)%32))
	dk = 6
	gW = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dj)>>(uint(dk)%32))&j))))
	gX = int64(*(*uint8)(unsafe.Add(a, uint32(c+dj&j))))
	dl = base.I32_rotr(db, af) & B
	gY = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dl)>>18)))))
	aZ = di | dl
	gZ = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aZ)>>(uint(ah)%32))&j))))
	g0 = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aZ)>>(uint(dk)%32))&j))))
	g1 = int64(*(*uint8)(unsafe.Add(a, uint32(c+aZ&j))))
	*(*int64)(unsafe.Add(a, uint32(ae+v))) = gU | gV<<(uint(dS)%64) | gW<<(uint(dT)%64) | gX<<(uint(dU)%64) | gY<<(uint(dV)%64) | gZ<<(uint(dW)%64) | g0<<(uint(dX)%64) | g1<<(uint(dY)%64)
	dm = K + ah
	dn = ae + aY
	a0 = da - ah
	if 11 < uint32(a0) {
		K = dm
		ae = dn
		da = a0
		goto aj
	}
	ai = dm
	aj = dn
	L = a0
q:
	if 3 <= uint32(L) {
		goto ak
	}
	ak = ai
	p = aj
	dx = L
al:
	switch dx - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
a:
	a5 = 0
	m.StepsLeft = d - 1
	dC = Fn5990(m, b+16, l0, k, a5)
	a = m.M
	d = m.StepsLeft
	if dC == a5 {
		O = a5
		goto o
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(gh-16))) = base.I64_extend_i32_u(dC) | -489626271744
	O = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25380888
	gi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch gk - 2 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
		w = O
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = d - 1
	d5 = Fn6542(m, l0, bc, b+16)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8575918
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = d - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	d = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if bd != 0 {
		goto aq
	}
ar:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 68
	a7 = d6
	a8 = q
	goto h
aq:
	m.StepsLeft = d - 1
	Fn1062(m, bd)
	a = m.M
	d = m.StepsLeft
	goto ar
x:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7 = d9
	a8 = d8
	goto h
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a9 = C & -4294967296
	if a9 != -541165879296 {
		goto as
	}
	x = base.B2i32(base.I32_wrap_i64(C) != 0)
d:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h = eF
	r = x
	goto g
at:
	m.StepsLeft = d - 1
	en = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, am, bk, bj, an)
	a = m.M
	d = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	if en == 0 {
		goto A
	}
	goto k
y:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bm != 0 {
		goto at
	}
	goto z
as:
	if a9 == -515396075520 {
		x = base.B2i32(base.I32_wrap_i64(C) != 0)
		goto d
	}
	if C&-17179869184 == -532575944704 {
		x = 0
		goto d
	}
	if uint64(C) <= 18446743528248705023 {
		goto au
	}
	if a9 == -485331304448 {
		x = 1
		goto d
	}
	ba = *(*int64)(unsafe.Add(a, uint32(an)))
	bb = ba & -4294967296
	if bb != -493921239040 {
		goto av
	}
aw:
	eA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ba))+4))
	bn = base.B2i32(eA != 0)
ax:
	x = bn
	goto d
au:
	dZ = base.F64_reinterpret_i64(C)
	d0 = float64(0)
	x = base.F64_gt(dZ, d0) | base.F64_lt(dZ, d0)
	goto d
ay:
	ao = base.I32_wrap_i64(ba)
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if es&48 != 0 {
		aq = ap
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu != 25437567 {
		aq = ap
		goto r
	}
	m.StepsLeft = d - 1
	ev = Fn5119(m, ao)
	a = m.M
	d = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aq = ew
r:
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+4)))
	bn = base.B2i32(ez&64 == 0)
	goto ax
av:
	if bb == -489626271744 {
		goto aw
	}
	if bb == -498216206336 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
N:
	at = s + e
	e4 = base.B2i32(uint32(at) < uint32(s))
	if uint32(at) < uint32(s) {
		goto az
	}
	bB = at
aA:
	bC = e4
	k = bB
	goto Q
D:
	by = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1-16))))
	if e2&8 != 0 {
		goto j
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(by+16)))
	if dJ&-4294967296 == -515396075520 {
		goto j
	}
	bz = base.I32_wrap_i64(dJ)
	if bz == 0 {
		goto j
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+40))))
	if e3&8 != 0 {
		bA = 602
		goto aB
	}
j:
	bA = 605
aB:
	m.StepsLeft = d - 1
	Fn11038(m, l0, bA, 0, 1)
	a = m.M
	d = m.StepsLeft
	w = 0
	goto c
B:
	bq = 1
	goto C
J:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bv = 1
	goto K
F:
	bt = 25494080
	goto G
H:
	bu = 25493792
	goto I
L:
	s = 0
	goto M
O:
	bx = bw
	goto P
az:
	bB = 0
	goto aA
R:
	if l0 != 0 {
		goto aC
	}
aD:
	w = 0
	goto c
aC:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e5 + bE
	m.StepsLeft = d - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	d = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e6 - bE
	goto aD
S:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e8 + bG
	bH = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 129, bH)
	a = m.M
	d = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e9 - bG
	ay = bH
	goto n
f:
	if uint32(k) <= 513 {
		goto aE
	}
	m.StepsLeft = d - 1
	E = Fn1061(m, k+9)
	a = m.M
	d = m.StepsLeft
	if E == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	bR = 1
	fg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E))), uint32(bR))
	bS = E + 8
	*(*uint8)(unsafe.Add(a, uint32(bS+k))) = uint8(fg)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k + bR
	R = bS
	S = 3
	goto i
T:
	m.StepsLeft = d - 1
	fd = Fn3680(m, z)
	a = m.M
	d = m.StepsLeft
	if fd != 99 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	bL = bK + au
	fe = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(fe) < uint32(bL) {
		goto f
	}
	bM = bK
	bN = bL
	goto U
aE:
	bO = 2
	m.StepsLeft = d - 1
	bP = Fn1061(m, k)
	a = m.M
	d = m.StepsLeft
	if bP != 0 {
		R = bP
		S = bO
		goto i
	}
	av = 0
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = d - 1
	bQ = Fn5610(m, ff, av, k, av, l0)
	a = m.M
	d = m.StepsLeft
	if bQ != 0 {
		R = bQ
		S = bO
		goto i
	}
	ax = av
	goto l
aF:
	m.StepsLeft = d - 1
	Fn6684(m, l0)
	a = m.M
	d = m.StepsLeft
	ay = 0
	goto n
s:
	m.StepsLeft = d - 1
	Fn1062(m, bU)
	a = m.M
	d = m.StepsLeft
	goto m
W:
	fj = *(*int32)(unsafe.Add(a, uint32(t)+40))
	aw = fj - 8
	bT = 1
	fk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aw))), base.Ui32(bT)))
	if fk != bT {
		goto m
	}
	fl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	bU = aw
	goto s
V:
	fi = *(*int32)(unsafe.Add(a, uint32(t)+40))
	bU = fi
	goto s
X:
	c = 25493200
	goto Y
Z:
	f = g
	goto aa
ab:
	l = az
	goto ac
ad:
	if uint32(e) < 12 {
		goto aG
	}
	if f&3 == 0 {
		goto aH
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bW = 8
	bX = fp << (uint(bW) % 32)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bZ = 16
	aB = 63
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(bX|bY<<(uint(bZ)%32))>>12)&aB))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(bY)>>2)))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(bX|b0)>>6)&aB))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c+b0&aB))))
	*(*int32)(unsafe.Add(a, uint32(l))) = fq<<(uint(bW)%32) | fr | fs<<(uint(bZ)%32) | ft<<24
	b1 = l + 4
	aC = 3
	b2 = f + aC
	if b2&aC == 0 {
		T = b2
		U = b1
		F = e - aC
		goto t
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	b3 = 8
	b4 = fu << (uint(b3) % 32)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	aD = 16
	aE = 63
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(b4|b5<<(uint(aD)%32))>>12)&aE))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(b5)>>2)))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(b4|b6)>>6)&aE))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(c+b6&aE))))
	*(*int32)(unsafe.Add(a, uint32(b1))) = fv<<(uint(b3)%32) | fw | fx<<(uint(aD)%32) | fy<<24
	if aA != 0 {
		goto aI
	}
	aF = b + aD
aJ:
	b7 = aF + 8
	b8 = 6
	b9 = f + b8
	if b9&3 == 0 {
		T = b9
		U = b7
		F = e - b8
		goto t
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	ca = 8
	cb = fz << (uint(ca) % 32)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	cd = 16
	ce = 12
	aG = 63
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cb|cc<<(uint(cd)%32))>>(uint(ce)%32))&aG))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cc)>>2)))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cb|cf)>>6)&aG))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c+cf&aG))))
	*(*int32)(unsafe.Add(a, uint32(b7))) = fA<<(uint(ca)%32) | fB | fC<<(uint(cd)%32) | fD<<24
	cg = 9
	T = f + cg
	U = aF + ce
	F = e - cg
t:
	if uint32(F) < 12 {
		Z = T
		aa = U
		H = F
		goto u
	}
	ch = T
	ci = U
	cj = F
aK:
	G = ch
	V = ci
	ck = cj
aL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	u = 8
	cl = *(*int32)(unsafe.Add(a, uint32(G+u)))
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	A = 16711935
	aH = base.I32_rotr(cm&A, u)
	W = 24
	cn = base.I32_rotr(cm, W)
	aI = aH | cn&A
	i = 63
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aI)>>20)&i))))
	dL = 8
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aH)>>26)))))
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aI)>>14)&i))))
	dM = 16
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aH)>>(uint(u)%32))&i))))
	dN = 24
	gA = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cn)>>2)&i))))
	dO = 32
	aJ = 16
	co = 4
	cp = *(*int32)(unsafe.Add(a, uint32(G+co)))
	cq = base.I32_rotr(cp&A, u)
	X = cq | base.I32_rotr(cp, W)&A
	cr = aI<<(uint(aJ)%32) | int32(uint32(X)>>(uint(aJ)%32))
	Y = 12
	gB = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cr)>>(uint(Y)%32))&i))))
	dP = 40
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(X)>>22)&i))))
	dQ = 48
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(c+cr&i))))
	dR = 56
	*(*int64)(unsafe.Add(a, uint32(V))) = gw<<(uint(dL)%64) | gx | gy<<(uint(dM)%64) | gz<<(uint(dN)%64) | gA<<(uint(dO)%64) | gB<<(uint(dP)%64) | gC<<(uint(dQ)%64) | gD<<(uint(dR)%64)
	gE = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cq)>>10)&i))))
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(co)%32))&i))))
	cs = base.I32_rotr(cl&A, u)
	ct = X<<(uint(u)%32) | int32(uint32(cs)>>(uint(W)%32))
	cu = 6
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ct)>>(uint(cu)%32))&i))))
	gH = int64(*(*uint8)(unsafe.Add(a, uint32(c+ct&i))))
	cv = base.I32_rotr(cl, W) & A
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cv)>>18)))))
	aK = cs | cv
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(Y)%32))&i))))
	gK = int64(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(cu)%32))&i))))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(c+aK&i))))
	*(*int64)(unsafe.Add(a, uint32(V+u))) = gE | gF<<(uint(dL)%64) | gG<<(uint(dM)%64) | gH<<(uint(dN)%64) | gI<<(uint(dO)%64) | gJ<<(uint(dP)%64) | gK<<(uint(dQ)%64) | gL<<(uint(dR)%64)
	cw = G + Y
	cx = V + aJ
	aL = ck - Y
	if 11 < uint32(aL) {
		G = cw
		V = cx
		ck = aL
		goto aL
	}
	Z = cw
	aa = cx
	H = aL
u:
	if 3 <= uint32(H) {
		goto aM
	}
	ab = Z
	o = aa
	cH = H
aN:
	switch cH - 1 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		goto a
	}
aG:
	Z = f
	aa = l
	H = e
	goto u
aH:
	ch = f
	ci = l
	cj = e
	goto aK
aI:
	aF = az
	goto aJ
aM:
	I = Z
	aM = aa
	cy = H
aQ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	cz = 8
	cA = fE << (uint(cz) % 32)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cC = 16
	aN = 63
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cA|cB<<(uint(cC)%32))>>12)&aN))))
	aO = 2
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cB)>>(uint(aO)%32))))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(I+aO))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cA|cD)>>6)&aN))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(c+cD&aN))))
	*(*int32)(unsafe.Add(a, uint32(aM))) = fF<<(uint(cz)%32) | fG | fH<<(uint(cC)%32) | fI<<24
	cE = 3
	cF = I + cE
	cG = aM + 4
	aP = cy - cE
	if uint32(aO) < uint32(aP) {
		I = cF
		aM = cG
		cy = aP
		goto aQ
	}
	ab = cF
	o = cG
	cH = aP
	goto aN
aO:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cL)>>2)))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fN)
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c+cL<<4&48))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(fO)
	if r != 0 {
		goto a
	}
	fP = 15677
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(fP)
	goto a
aP:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cK = 2
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cJ)>>(uint(cK)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fJ)
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c+cI<<(uint(cK)%32)&60))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(fK)
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(cI<<8|cJ<<16)>>12)&63))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(fL)
	if r != 0 {
		goto a
	}
	fM = 61
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(fM)
	goto a
ae:
	ai = f
	aj = l
	L = e
	goto q
af:
	c7 = f
	c8 = l
	c9 = e
	goto ai
ag:
	aU = az
	goto ah
ak:
	N = ai
	a1 = aj
	do = L
aR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	dp = 8
	dq = f5 << (uint(dp) % 32)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ds = 16
	a2 = 63
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dq|dr<<(uint(ds)%32))>>12)&a2))))
	a3 = 2
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dr)>>(uint(a3)%32))))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(N+a3))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dq|dt)>>6)&a2))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+dt&a2))))
	*(*int32)(unsafe.Add(a, uint32(a1))) = f6<<(uint(dp)%32) | f7 | f8<<(uint(ds)%32) | f9<<24
	du = 3
	dv = N + du
	dw = a1 + 4
	a4 = do - du
	if uint32(a3) < uint32(a4) {
		N = dv
		a1 = dw
		do = a4
		goto aR
	}
	ak = dv
	p = dw
	dx = a4
	goto al
am:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dB)>>2)))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ge)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c+dB<<4&48))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(gf)
	if r != 0 {
		goto a
	}
	gg = 15677
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(gg)
	goto a
an:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dA = 2
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dz)>>(uint(dA)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ga)
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(c+dy<<(uint(dA)%32)&60))))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(gb)
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(dy<<8|dz<<16)>>12)&63))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(gc)
	if r != 0 {
		goto a
	}
	gd = 61
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(gd)
	goto a
v:
	m.StepsLeft = d - 1
	Fn1062(m, dE)
	a = m.M
	d = m.StepsLeft
	w = O
	goto c
ap:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = gm - 8
	dD = 1
	gn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a6))), base.Ui32(dD)))
	if gn != dD {
		w = O
		goto c
	}
	gp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)))))
	dE = a6
	goto v
ao:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dE = gl
	goto v
}
func Fn6434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bA, C, ai, z, n, bB, bC, bD, bE, aj, ak, bF, al, am, H int32
	var o, bG, bH, I, bI, bJ, bK, an, ao, bL, J, bM, bN, bO, ap, D int32
	var bP, aq, K, ar, L, as, N, at, bQ, au, av, aw, ax, i, bR, r int32
	var bS, bT, bU, bV, bW, bX, bY, ay, bZ, b0, b1, b2, b3, O, b4, b5 int32
	var w, A, j, b6, b7, b8, b9, az, aA, ca, aB, aC, P, p, cb, cc int32
	var Q, cd, ce, cf, aD, aE, cg, R, ch, ci, cj, aF, E, ck, aG, S int32
	var aH, T, aI, U, aJ, cl, aK, aL, aM, aN, k, cm, s, cn, co, cp int32
	var cq, cr, cs, ct, aO, cu, cv, cw, cx, cy, V, cz, cA, F, cB, aP int32
	var aQ, cC, cD, cE, cF, cG, cH, W, G, t, cI, cJ, cK, cL, aR, aS int32
	var cM, aT, aU, X, f, aV, aW, c, l, aX, u, aY, aZ, a0, a1, a2 int32
	var a3, q, Y, a4, a5, a6, a7, a8, e, B, a9, ba, bb, bc, Z, bd int32
	var aa, be, ab, bf, bg, bh, ac, bi, bj, bk, ad, bl, ae, af, bm, cN int32
	var bn, g, cO, cP, ag, cQ, cR, cS, h, bo, bp, cT, cU, cV, bq, br int32
	var bs, cW, ah, cX, cY, cZ, c0, c1, c2, bt, c3, bu, c4, c5, bv, c6 int32
	var c7, c8, bw, c9, da, db, bx, dc, dd, x int32
	var by, bz, d, v, de, df, dg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bC, bD, bP, bZ, b4, b6, b7, b8, ck, cu, cz, cI, cJ, cK, cV
	_, _, _, _ = cZ, c8, db, dd
	y = 2
	if 1073741824 < uint32(l1) {
		x = y
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto p
	}
	bz = base.I64_extend_i32_u(l1) * 60
	if base.I32_wrap_i64(int64(uint64(bz)>>32)) != 0 {
		x = y
		goto b
	}
	w = base.I32_wrap_i64(bz)
	m.StepsLeft = b - 1
	A = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto q
	}
	F = 0
	cB = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cB+172)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cC = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	if aP != cC {
		W = F
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+968))
	if cE != 0 {
		W = F
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aQ+832)
	a = m.M
	b = m.StepsLeft
	switch F {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return x
a:
	if l1 == 0 {
		goto j
	}
	aV = l1 & 7
	aW = f + l1<<2
	if uint32(l1) < 8 {
		goto u
	}
	c = aW
	l = f
	aX = l1 & 2147483640
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(l+4))) = u
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	aY = 8
	*(*int32)(unsafe.Add(a, uint32(l+aY))) = u
	*(*int64)(unsafe.Add(a, uint32(c+160))) = d
	*(*int64)(unsafe.Add(a, uint32(c+152))) = d
	*(*int64)(unsafe.Add(a, uint32(c+144))) = d
	*(*int64)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = d
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	*(*int32)(unsafe.Add(a, uint32(l+12))) = u
	*(*int64)(unsafe.Add(a, uint32(c+216))) = d
	*(*int64)(unsafe.Add(a, uint32(c+208))) = d
	*(*int64)(unsafe.Add(a, uint32(c+200))) = d
	*(*int64)(unsafe.Add(a, uint32(c+192))) = d
	*(*int64)(unsafe.Add(a, uint32(c+184))) = d
	*(*int64)(unsafe.Add(a, uint32(c+176))) = d
	*(*int64)(unsafe.Add(a, uint32(c+168))) = d
	*(*int32)(unsafe.Add(a, uint32(l+16))) = u
	*(*int64)(unsafe.Add(a, uint32(c+272))) = d
	*(*int64)(unsafe.Add(a, uint32(c+264))) = d
	*(*int64)(unsafe.Add(a, uint32(c+256))) = d
	*(*int64)(unsafe.Add(a, uint32(c+248))) = d
	*(*int64)(unsafe.Add(a, uint32(c+240))) = d
	*(*int64)(unsafe.Add(a, uint32(c+232))) = d
	*(*int64)(unsafe.Add(a, uint32(c+224))) = d
	*(*int32)(unsafe.Add(a, uint32(l+20))) = u
	*(*int64)(unsafe.Add(a, uint32(c+328))) = d
	*(*int64)(unsafe.Add(a, uint32(c+320))) = d
	*(*int64)(unsafe.Add(a, uint32(c+312))) = d
	*(*int64)(unsafe.Add(a, uint32(c+304))) = d
	*(*int64)(unsafe.Add(a, uint32(c+296))) = d
	*(*int64)(unsafe.Add(a, uint32(c+288))) = d
	*(*int64)(unsafe.Add(a, uint32(c+280))) = d
	*(*int32)(unsafe.Add(a, uint32(l+24))) = u
	*(*int64)(unsafe.Add(a, uint32(c+384))) = d
	*(*int64)(unsafe.Add(a, uint32(c+376))) = d
	*(*int64)(unsafe.Add(a, uint32(c+368))) = d
	*(*int64)(unsafe.Add(a, uint32(c+360))) = d
	*(*int64)(unsafe.Add(a, uint32(c+352))) = d
	*(*int64)(unsafe.Add(a, uint32(c+344))) = d
	*(*int64)(unsafe.Add(a, uint32(c+336))) = d
	*(*int32)(unsafe.Add(a, uint32(l+28))) = u
	*(*int64)(unsafe.Add(a, uint32(c+440))) = d
	*(*int64)(unsafe.Add(a, uint32(c+432))) = d
	*(*int64)(unsafe.Add(a, uint32(c+424))) = d
	*(*int64)(unsafe.Add(a, uint32(c+416))) = d
	*(*int64)(unsafe.Add(a, uint32(c+408))) = d
	*(*int64)(unsafe.Add(a, uint32(c+400))) = d
	*(*int64)(unsafe.Add(a, uint32(c+392))) = d
	aZ = l + 32
	a0 = c + 448
	a1 = aX - aY
	if a1 != 0 {
		c = a0
		l = aZ
		aX = a1
		goto v
	}
	if aV == 0 {
		goto j
	}
	a2 = a0
	a3 = aZ
w:
	q = a2
	Y = a3
	a4 = aV
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(q))) = v
	a5 = a4 - 1
	if a5 != 0 {
		q = q + 56
		Y = Y + 4
		a4 = a5
		goto x
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	if uint32(l1) < 2 {
		goto y
	}
	a6 = base.I32_clz(l1 - 1)
z:
	de = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(a6) | de&-256 + 256
	if C != 0 {
		goto A
	}
B:
	x = 1
	goto b
p:
	by = base.I64_extend_i32_u(l1) * 60
	if base.I32_wrap_i64(int64(uint64(by)>>32)) != 0 {
		x = y
		goto b
	}
	ai = base.I32_wrap_i64(by)
	m.StepsLeft = b - 1
	z = Fn1061(m, ai)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		x = y
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = 48
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	bD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(ai)))
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(bE) < uint32(aj) {
		f = z
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+968))
	if bF != 0 {
		f = z
		goto a
	}
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	am = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if am == -1 {
		goto C
	}
	H = am
D:
	if uint32(al) < uint32(H) {
		f = z
		goto a
	}
	o = ak + 832
	bG = 5
	bH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bH+172)))
	bI = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+968))
	if bJ != 0 {
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+2349)) = uint16(an)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2348)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(o)+2351)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(o)+2340)) = base.I64_extend_i32_u(al) | base.I64_extend_i32_u(H)<<32
	if bK == ao {
		goto E
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2316)) = uint8(b1)
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if b2 != 99 {
		goto d
	}
F:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+3196)), uint32(bG))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(b3)+68))
	b4 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O)+1260)), base.Ui32(int32(2))))
	b5 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+1276)), uint32(b5))
	m.StepsLeft = b - 1
	Fn7353(m, O)
	a = m.M
	b = m.StepsLeft
d:
	f = z
	goto a
C:
	H = aj
	goto D
E:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(bL)+68))
	if J != I {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+968))
	if bN&-2 == 2 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)+112))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+3668)) = uint8(ap)
	D = *(*int32)(unsafe.Add(a, uint32(J)+112))
	bP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+944))
	if aq == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(D)+940))
	ar = aq << 2
	L = ar - 4
	as = 28
	if L&as != as {
		goto G
	}
	ax = K
H:
	if uint32(L) < 28 {
		goto l
	}
	i = ax
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+2316)) = uint8(r)
	bS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(r)
	bT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*uint8)(unsafe.Add(a, uint32(bT)+2316)) = uint8(r)
	bU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2316)) = uint8(r)
	bV = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*uint8)(unsafe.Add(a, uint32(bV)+2316)) = uint8(r)
	bW = *(*int32)(unsafe.Add(a, uint32(i+20)))
	*(*uint8)(unsafe.Add(a, uint32(bW)+2316)) = uint8(r)
	bX = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*uint8)(unsafe.Add(a, uint32(bX)+2316)) = uint8(r)
	bY = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*uint8)(unsafe.Add(a, uint32(bY)+2316)) = uint8(r)
	ay = i + 32
	if ay != K+ar {
		i = ay
		goto I
	}
l:
	bZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(int32(1))))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if b0 == 99 {
		goto F
	}
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
G:
	N = K
	at = 0 - (int32(uint32(L)>>2)+1)&7
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(au)
	av = N + 4
	aw = at + au
	if aw != 0 {
		N = av
		at = aw
		goto J
	}
	ax = av
	goto H
q:
	b6 = 48
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(w)))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	az = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(b9) < uint32(az) {
		f = A
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+968))
	if ca != 0 {
		f = A
		goto a
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if aC == -1 {
		goto K
	}
	P = aC
L:
	if uint32(aB) < uint32(P) {
		f = A
		goto a
	}
	p = aA + 832
	cb = 5
	cc = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cc+172)))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+968))
	if ce != 0 {
		goto e
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+2349)) = uint16(aD)
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+2348)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(p)+2351)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(p)+2340)) = base.I64_extend_i32_u(aB) | base.I64_extend_i32_u(P)<<32
	if cf == aE {
		goto M
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2316)) = uint8(cw)
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+3196))))
	if cx != 99 {
		goto e
	}
N:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+3196)), uint32(cb))
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(cy)+68))
	cz = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(V)+1260)), base.Ui32(int32(2))))
	cA = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+1276)), uint32(cA))
	m.StepsLeft = b - 1
	Fn7353(m, V)
	a = m.M
	b = m.StepsLeft
e:
	f = A
	goto a
K:
	P = az
	goto L
M:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(cg)+68))
	if R != Q {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+968))
	if ci&-2 == 2 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)+112))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(cj)+3668)) = uint8(aF)
	E = *(*int32)(unsafe.Add(a, uint32(R)+112))
	ck = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(E)+4020)), base.Ui32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+944))
	if aG == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(E)+940))
	aH = aG << 2
	T = aH - 4
	aI = 28
	if T&aI != aI {
		goto O
	}
	aN = S
P:
	if uint32(T) < 28 {
		goto n
	}
	k = aN
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+2316)) = uint8(s)
	cn = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*uint8)(unsafe.Add(a, uint32(cn)+2316)) = uint8(s)
	co = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*uint8)(unsafe.Add(a, uint32(co)+2316)) = uint8(s)
	cp = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*uint8)(unsafe.Add(a, uint32(cp)+2316)) = uint8(s)
	cq = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*uint8)(unsafe.Add(a, uint32(cq)+2316)) = uint8(s)
	cr = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*uint8)(unsafe.Add(a, uint32(cr)+2316)) = uint8(s)
	cs = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*uint8)(unsafe.Add(a, uint32(cs)+2316)) = uint8(s)
	ct = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*uint8)(unsafe.Add(a, uint32(ct)+2316)) = uint8(s)
	aO = k + 32
	if aO != S+aH {
		k = aO
		goto Q
	}
n:
	cu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E)+4020)), base.Ui32(int32(1))))
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+3196))))
	if cv == 99 {
		goto N
	}
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
O:
	U = S
	aJ = 0 - (int32(uint32(T)>>2)+1)&7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(cl)+2316)) = uint8(aK)
	aL = U + 4
	aM = aJ + aK
	if aM != 0 {
		U = aL
		aJ = aM
		goto R
	}
	aN = aL
	goto P
f:
	if G == 0 {
		x = y
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = 48
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	cK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(w)))
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if uint32(cL) < uint32(aR) {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(aS)+968))
	if cM != 0 {
		goto g
	}
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if aU == -1 {
		goto S
	}
	X = aU
T:
	if uint32(aT) < uint32(X) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3485(m, aS+832, t, 5, aT, X)
	a = m.M
	b = m.StepsLeft
g:
	f = G
	goto a
c:
	G = W
	goto f
r:
	m.StepsLeft = b - 1
	cH = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	W = cH
	goto c
t:
	m.StepsLeft = b - 1
	cG = Fn1064(m, F, w)
	a = m.M
	b = m.StepsLeft
	G = cG
	goto f
s:
	m.StepsLeft = b - 1
	cF = Fn1063(m, w, 1)
	a = m.M
	b = m.StepsLeft
	G = cF
	goto f
S:
	X = aR
	goto T
u:
	a2 = aW
	a3 = f
	goto w
y:
	a6 = 32
	goto z
A:
	a7 = 32 - bA
	a8 = int32(1) << (uint(a7) % 32)
	e = C + a8<<2
	B = C
	a9 = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(ba) < 2 {
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bc = 32 - bb
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = ba & -2
	aa = int32(uint32(bd) >> (uint(bb) % 32))
	be = 2
	ab = Z + aa<<(uint(be)%32)
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(bf) < uint32(be) {
		goto V
	}
	bh = -1
	ac = 1
	bi = ab
	bj = aa
	bk = bf
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk | ad
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = (ac + bj) & int32(int64(bh<<(uint(bc)%32))^int64(bh))
	af = bl + ae<<2
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ad) < uint32(bm) {
		ac = ac + ad
		bi = af
		bj = ae
		bk = bm
		goto W
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bn = af
	g = bl + int32(1)<<(uint(32-cN)%32)<<2 + ae*56
X:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bd
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cP
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	df = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = df
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cS
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	h = e + 8
	bo = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bo == ag {
		goto Y
	}
	br = bo << 2
	if 12 <= uint32(br) {
		goto Z
	}
	ah = 4
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cX == 0 {
		goto i
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if int32(uint32(ah)>>(uint(32-cY)%32)) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	cZ = Fn1130(m, h, ah, 0)
	a = m.M
	b = m.StepsLeft
i:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = c0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = c2
	bt = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bt == 4 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bt
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 4
o:
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(c5) < 2 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch bv {
	case 0, 4:
		goto ac
	default:
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	c8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c6)+48)), base.Ui32(c7<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bw == 0 {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	db = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c9)+48)), base.Ui32(int32(12)<<(uint(32-da)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	bx = a9 + 1
	if bx != a8 {
		e = e + 56
		B = B + 4
		a9 = bx
		goto U
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dc)+48)), base.Ui32(int32(60)<<(uint(a7)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto B
V:
	if Z != 0 {
		goto ad
	}
	bg = 0
ae:
	bn = ab
	g = Z + bg<<2 + aa*56
	goto X
ad:
	bg = int32(1) << (uint(bc) % 32)
	goto ae
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bp != 0 {
		goto af
	}
ag:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bq
	dg = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dg&-256 + 286
	goto i
af:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	cV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cT)+48)), base.Ui32(int32(12)<<(uint(32-cU)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto ag
Z:
	bs = 1
	cW = base.I32_div_u_s(br|2, int32(3))
	ah = bs << (uint(0-base.I32_clz(cW-bs)) % 32)
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 4
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bu = c3 << 2
	if bu == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	base.MemoryCopy(m, int32(4), c4, bu)
	goto o
}
func Fn6760(m *base.Module, l0 int32, l1 int32) int32 {
	var ai uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, eK, d, aj, eL, eM, eN, x, eO, eP, eQ, eR, br, bs, eS, eT int32
	var u, eU, f, ak, eV, al, eW, eX, H, eY, eZ, bt, e0, e1, bu, am int32
	var bv, e2, e3, bw, e4, e5, bx, e6, an, e7, e8, e9, fa, ao, ap, aq int32
	var ar, fb, by, fc, bz, fd, fe, ff, fg, I, y, bA, bB, fh, bC, bD int32
	var fi, as, fj, c, bE, n, fk, fl, fm, bF, fn, fo, fp, z, fq, fr int32
	var fs, ft, fu, fv, fw, bG, fx, fy, fz, g, e, bH, bI, bJ, at, au int32
	var bK, bL, fA, av, bM, aw, J, bN, fB, bO, bP, K, fC, bQ, bR, bS int32
	var bT, ax, ay, az, aA, aB, fD, aC, L, fE, aD, aE, bU, bV, bW, fF int32
	var aF, fG, N, fH, bX, fI, aG, fJ, bY, fK, fL, fM, bZ, fN, aH, fO int32
	var fP, fQ, fR, s, fS, fT, fU, b0, fV, b1, fW, fX, fY, b2, fZ, b3 int32
	var b4, aI, f0, f1, aJ, o, f2, f3, b5, aK, f4, f5, h, p, f6, f7 int32
	var f8, b6, f9, b7, b8, ga, gb, O, gc, A, b9, gd, ca, aL, cb, P int32
	var cc, Q, aM, cd, ce, aN, ge, cf, cg, ch, ci, aO, R, aP, gf, cj int32
	var ck, cl, cm, gg, aQ, cn, gh, co, gi, gj, gk, gl, gm, gn, cp, cq int32
	var gp, gq, cr, cs, ct, gr, cu, cv, cw, gs, aR, cx, cy, S, gt, cz int32
	var gu, cA, gv, aS, cB, gw, cC, T, gx, gy, cD, gz, gA, cE, gB, cF int32
	var cG, cH, cI, U, gC, gD, cJ, gE, gF, gG, aT, gH, aU, gI, V, gJ int32
	var cK, gK, aV, gL, cL, gM, gN, gO, cM, gP, aW, gQ, gR, gS, gT, t int32
	var gU, gV, gW, cN, gX, cO, gY, gZ, g0, cP, g1, cQ, cR, aX, g2, g3 int32
	var aY, q, g4, g5, cS, aZ, g6, g7, i, r, g8, g9, ha, cT, hb, cU int32
	var cV, hc, hd, W, he, B, cW, hf, cX, a0, cY, X, cZ, Y, a1, c0 int32
	var c1, a2, hg, c2, c3, c4, c5, a3, Z, a4, hh, c6, c7, c8, c9, hi int32
	var a5, da, hj, db, hk, hl, hm, hn, ho, hp, dc, dd, hq, hr, de, df int32
	var dg, hs, dh, di, dj, ht, a6, dk, dl, aa, hu, dm, hv, dn, hw, a7 int32
	var do, hx, dp, ab, hy, hz, dq, hA, hB, dr, hC, ds, dt, du, dv, ac int32
	var hD, hE, dw, hF, hG, hH, a8, dx, a9, hI, hJ, hK, j, dy, hL, hM int32
	var hN, hO, hP, dz, hQ, dA, dB, hR, hS, dC, ba, hT, ad, hU, dD, hV int32
	var dE, k, hW, v, hX, dF, hY, dG, dH, dI, dJ, hZ, dK, h0, h1, h2 int32
	var dL, h3, h4, dM, h5, h6, h7, dN, h8, bb, ae, dO, h9, dP, dQ, af int32
	var ia, dR, dS, dT, dU, bc, bd, be, bf, bg, ib, bh, ag, ic, bi, bj int32
	var id, ie, ig, bk, ih, ii, ij, dV, ik, dW, dX, il, im, dY, in, io int32
	var dZ, ip, iq, ir, is, bl, it, iu, d0, iv, d1, iw, d2, d3, ix, iy int32
	var d4, iz, iA, d5, iB, iC, iD, iE, bm, iF, iG, d6, iH, d7, iI, w int32
	var iJ, l, d8, d9, bn, ea, bo, iK, eb, iL, bp, iM, iN, ec, iO, iP int32
	var iQ, iR, bq, iS, ed, iT int32
	var ee, ef, eg, eh, ei, ej, iU, iV, iW, C, ek, el, em, en, eo, iX int64
	var iY, iZ, D, ep, eq, er, es, i0, i1, i2, E, et, eu, ev, ew, ex int64
	var i3, i4, i5, F, ey, ez, eA, eB, eC, eD, eE, i6, i7, eF, i8, i9 int64
	var eG, ah, eH, eI, eJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fo, fr, fE, fL, f6, gN, g8, hM, hN, hO, hP, hQ, hR, h1, h3, h6
	_, _, _, _, _, _, _, _ = h8, ic, ih, it, iv, iF, iH, iN
	G = 0
	eK = m.G0
	d = eK - 144
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eL = *(*int32)(unsafe.Add(a, uint32(l1)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	x = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = eO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = x
	eP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eP
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = l0 + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(eR+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 132
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eT != bs {
		goto K
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = y
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l0 + 184
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bA + 7456
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 8
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+568))
	if bB != 0 {
		goto L
	}
	bD = 2
M:
	fi = *(*int32)(unsafe.Add(a, uint32(l0+bD<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = fi
	as = d + 8
	fj = m.G0
	c = fj - 224
	m.G0 = c
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bE)
	if l0 != 0 {
		goto N
	}
O:
	fw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(fw+32)))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	eg = *(*int64)(unsafe.Add(a, uint32(fy+24)))
	if eg&-4294967296 != -523986010112 {
		goto P
	}
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iO = *(*int32)(unsafe.Add(a, uint32(d)+120))
	iP = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+132))
	iR = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iR
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aj
	if aj != 0 {
		goto Q
	}
	ed = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ed
	if bq != 0 {
		goto S
	}
T:
	m.G0 = d + 144
	m.StepsLeft = b
	return ec
K:
	u = d + 128
	eU = m.G0
	f = eU - 48
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if eV&64 != 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	fd = *(*int32)(unsafe.Add(a, uint32(bz)+52))
	if fd != 0 {
		I = bz
		goto e
	}
	m.StepsLeft = b - 1
	fe = Fn6760(m, l0, u)
	a = m.M
	b = m.StepsLeft
	if fe != 0 {
		goto t
	}
	I = 0
e:
	m.G0 = f + 48
	ec = base.B2i32(I != 0)
	goto s
V:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+32)))
	I = fg
	goto e
U:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eW = *(*int32)(unsafe.Add(a, uint32(ak)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	H = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(H)+792))
	*(*int32)(unsafe.Add(a, uint32(H)+792)) = eY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eZ
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bt+16))))
	if e0&8 != 0 {
		goto W
	}
X:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 12
	ao = e1
	ap = l0 + 24
	aq = 0
u:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = al
	if al != 0 {
		goto Y
	}
	by = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = by
	if ar != 0 {
		goto aa
	}
ab:
	if aq != 0 {
		goto t
	}
	I = 0
	goto e
ac:
	bu = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bu
	am = base.I32_wrap_i64(ee)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bv
	if am == 0 {
		goto ad
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5688(m, f+32, e2, am)
	a = m.M
	b = m.StepsLeft
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if e3 == 0 {
		goto V
	}
	ef = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ef
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e4 = *(*int32)(unsafe.Add(a, uint32(bw)+376))
	e5 = *(*int32)(unsafe.Add(a, uint32(bw)+372))
	*(*int64)(unsafe.Add(a, uint32(f))) = ef
	m.StepsLeft = b - 1
	bx = Fn3242(m, e4, l0, e5+8, f, u)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto v
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	an = *(*int32)(unsafe.Add(a, uint32(e6+32)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+41)))
	if e7&236 != 0 {
		goto v
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(an)+44))
	*(*int32)(unsafe.Add(a, uint32(an)+44)) = e8 | 16384
v:
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = fa
	ap = e9
	aq = bx
	goto u
W:
	ee = *(*int64)(unsafe.Add(a, uint32(bt+48)))
	if ee&-4294967296 == -489626271744 {
		goto ac
	}
	goto X
ad:
	ao = bv
	ap = bu
	aq = 0
	goto u
Y:
	fb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	by = fb
	goto Z
aa:
	fc = *(*int32)(unsafe.Add(a, uint32(ar)+792))
	*(*int32)(unsafe.Add(a, uint32(ar)+792)) = fc - 1
	goto ab
L:
	fh = *(*int32)(unsafe.Add(a, uint32(x)+296))
	if fh == bB {
		goto ae
	}
	bC = 2
af:
	bD = bC
	goto M
ae:
	bC = 1
	goto af
ag:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if d7 != 0 {
		goto ah
	}
ai:
	w = d + 8
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+84)))
	if iJ != 1 {
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)+80))
	if l == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3108(m, l+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, l+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, l)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+140))
	if d8 != l+152 {
		goto aj
	}
ak:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if d9 != l+12 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
w:
	bn = *(*int32)(unsafe.Add(a, uint32(w)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(w)+64))
	if ea != 0 {
		goto an
	}
	bp = bn
ao:
	if bp != 52 {
		goto ap
	}
aq:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+56)))
	if iM != 0 {
		goto ar
	}
as:
	ec = dx
	goto s
N:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	if n != 0 {
		goto at
	}
au:
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(fv)
	goto O
at:
	fk = 8397078
	fl = 0
	fm = c + 24
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	fn = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(fn) <= uint32(bF) {
		goto av
	}
aw:
	fo = 4
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	z = fp + bF*40
	fq = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(fk))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+4)), uint32(fl))
	fr = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+8)), uint32(fm))
	fs = 917505
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+32)), uint32(fs))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+24)), uint32(fq))
	ft = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	fu = ft + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(fu))
	goto au
av:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto aw
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iw = m.G1
	d2 = 40
	*(*int32)(unsafe.Add(a, uint32(iw+d2))) = d1
	d3 = 8530192
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix+d2)))
	m.StepsLeft = b - 1
	d4 = Fn927(m, iy)
	a = m.M
	b = m.StepsLeft
	iz = *(*int32)(unsafe.Add(a, _consts[39]))
	if iz < 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	iA = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	d5 = iA
ay:
	iB = *(*int32)(unsafe.Add(a, _consts[40]))
	iC = *(*int32)(unsafe.Add(a, _consts[41]))
	iD = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if iD == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	iE = Fn1018(m, d3)
	a = m.M
	b = m.StepsLeft
	bm = 25925896
	m.StepsLeft = b - 1
	iF = Fn985(m, d3, iE, 1, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bm)
	a = m.M
	b = m.StepsLeft
az:
	m.StepsLeft = b - 1
	iG = Fn1018(m, d4)
	a = m.M
	b = m.StepsLeft
	d6 = 25925896
	m.StepsLeft = b - 1
	iH = Fn985(m, d4, iG, 1, d6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, d6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[41])) = iC
	*(*int32)(unsafe.Add(a, _consts[40])) = iB
	if base.B2i32(d5 == 0) == 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ik = m.G1
	dW = 40
	*(*int32)(unsafe.Add(a, uint32(ik+dW))) = dV
	dX = 8530256
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il+dW)))
	m.StepsLeft = b - 1
	dY = Fn927(m, im)
	a = m.M
	b = m.StepsLeft
	in = *(*int32)(unsafe.Add(a, _consts[39]))
	if in < 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	io = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dZ = io
aD:
	ip = *(*int32)(unsafe.Add(a, _consts[40]))
	iq = *(*int32)(unsafe.Add(a, _consts[41]))
	ir = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if ir == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	is = Fn1018(m, dX)
	a = m.M
	b = m.StepsLeft
	bl = 25925896
	m.StepsLeft = b - 1
	it = Fn985(m, dX, is, 1, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bl)
	a = m.M
	b = m.StepsLeft
aE:
	m.StepsLeft = b - 1
	iu = Fn1018(m, dY)
	a = m.M
	b = m.StepsLeft
	d0 = 25925896
	m.StepsLeft = b - 1
	iv = Fn985(m, dY, iu, 1, d0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, d0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[41])) = iq
	*(*int32)(unsafe.Add(a, _consts[40])) = ip
	if base.B2i32(dZ == 0) == 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g = base.I32_wrap_i64(eg)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	e = g + 20
	m.StepsLeft = b - 1
	bH = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		dV = bH
		goto y
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if 4 <= uint32(bI) {
		goto aJ
	}
	bL = G
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(g)+44))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = fA + av
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bL)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(av)
	bM = av
aL:
	aw = 0
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	bN = J & 128
	fB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = J & 15
	if bO == aw {
		ay = aw
		az = aw
		goto f
	}
	bP = m.G1
	K = bP + 52
	fC = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fC != bQ&1073741823 {
		aD = 63
		goto g
	}
	if J&3 != 1 {
		goto A
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bR == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bR - 1
	aE = 0
aM:
	if aE != 0 {
		d1 = aE
		goto x
	}
	bU = fz + 24128
	bV = g + 8
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if 4 <= uint32(bW) {
		goto aN
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = c + 32
	fG = m.G0
	N = fG - 16
	m.G0 = N
	fH = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	bX = Fn918(m, fH, 1, N+8)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = 0
	eh = *(*int64)(unsafe.Add(a, uint32(N)+8))
	ei = 1000000000
	ej = base.I64_div_u_s(eh, ei)
	*(*int64)(unsafe.Add(a, uint32(aF))) = ej
	iU = eh - ej*ei
	*(*uint32)(unsafe.Add(a, uint32(aF)+8)) = uint32(iU)
aP:
	m.G0 = N + 16
	iV = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	iW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+119)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = C
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+131)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(c)+127)) = 16777217
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+133)))
	bY = 1
	fK = fJ | bY
	*(*uint8)(unsafe.Add(a, uint32(c)+133)) = uint8(fK)
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(c)+141)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = C
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4294967297
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	*(*uint8)(unsafe.Add(a, uint32(c)+133)) = uint8(fM)
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bZ == bY {
		goto aQ
	}
aR:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aH != 0 {
		goto aS
	}
aT:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if fQ&1 != 0 {
		goto aU
	}
aV:
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ek = *(*int64)(unsafe.Add(a, uint32(fS+24)))
	if ek&-4294967296 == -523986010112 {
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ek))+104)))
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(fT)
	fU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	el = *(*int64)(unsafe.Add(a, uint32(fU+24)))
	if el&-4294967296 == -523986010112 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(el))+60))
	if b0 != 0 {
		goto aW
	}
	b1 = 0
aX:
	fW = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(s)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fY
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b1
	fZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	em = *(*int64)(unsafe.Add(a, uint32(fZ+24)))
	if em&-4294967296 == -523986010112 {
		goto a
	}
	b3 = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(em))+105)))
	if base.B2i32(bZ == b3)|base.B2i32(b4 == 4) == b3 {
		goto aY
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+122)) = uint8(b4)
	aJ = s
aZ:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+123)) = uint8(o)
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	*(*uint8)(unsafe.Add(a, uint32(c)+127)) = uint8(base.B2i32(f2&512 == o))
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25380828
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(o)
	en = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = en
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = en
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	b5 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 104
	aK = c + 44
	m.StepsLeft = b - 1
	Fn2975(m, aK, aJ, g)
	a = m.M
	b = m.StepsLeft
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	eo = *(*int64)(unsafe.Add(a, uint32(f5+48)))
	h = base.I32_wrap_i64(eo) & -4
	if eo&-4294967296 != -523986010112 {
		goto a0
	}
	p = o
a1:
	if p == 0 {
		goto h
	}
	f6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+80)), base.Ui32(int32(1))))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+18)))
	if f8&254 != 2 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if f9 != 0 {
		goto a2
	}
	O = b6 + 16
a3:
	iX = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = iZ
	gc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if gc == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b9 = -2
	gd = *(*int32)(unsafe.Add(a, uint32(c+168)))
	ca = 1
	aL = gd + ca
	cb = aL * -1640531527
	if uint32(cb) <= uint32(ca) {
		goto a4
	}
	P = cb & b9
a5:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	Q = int32(uint32(P) >> (uint(cc) % 32))
	aM = *(*int32)(unsafe.Add(a, uint32(A+Q<<2)))
	if aM == 0 {
		goto c
	}
	cd = 32 - cc
	if A != 0 {
		goto a6
	}
	ce = 0
a7:
	aN = A + ce<<2
	if P == aM&-2 {
		goto a8
	}
a9:
	cf = -1
	cg = int32(int64(cf<<(uint(cd)%32)) ^ int64(cf))
	ch = cg & (Q + 1)
	ci = *(*int32)(unsafe.Add(a, uint32(A+ch<<2)))
	if ci == 0 {
		goto c
	}
	aO = 2
	R = ch
	aP = ci
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == aP&-2 {
		goto bb
	}
bc:
	cj = (aO + R) & cg
	ck = *(*int32)(unsafe.Add(a, uint32(A+cj<<2)))
	if ck != 0 {
		aO = aO + 1
		R = cj
		aP = ck
		goto ba
	}
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	switch bI - 4 {
	case 0, 1, 2, 3:
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		at = G
		au = G
		goto i
	default:
		goto z
	}
	bL = 1
	goto aK
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(au)
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bK)
	bM = bK
	goto aL
be:
	bJ = 1
	at = bJ
	au = bJ
	goto i
bd:
	at = G
	au = 1
	goto i
g:
	aE = aD
	goto aM
f:
	aA = g + 24
bf:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	fD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aA))), base.Ui32(aB), base.Ui32(ay)))
	if aB != fD {
		goto bf
	}
	aC = 0
	if base.B2i32(bO == aC)|base.B2i32(bN == aC) == aC {
		goto bg
	}
bh:
	L = 0
	if base.B2i32(fB == L)&base.B2i32(L <= aB) != 0 {
		aD = L
		goto g
	}
	fE = base.AtomicNotify(m, aA, int32(0), int32(1))
	aD = L
	goto g
A:
	if bN != 0 {
		goto bi
	}
bj:
	bS = bQ << 1 & (J << 29) >> 31 & 2147483647
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax
	if ax == bP+124 {
		ay = bS
		az = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ax-4))) = bT
	ay = bS
	az = K
	goto f
bi:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = g + 36
	goto bj
bg:
	*(*int32)(unsafe.Add(a, uint32(az)+80)) = 0
	goto bh
B:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25380828
	hI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if 3 <= uint32(hK) {
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if j == 0 {
		goto j
	}
	dy = 1
	hL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(dy)))
	if hL != dy {
		goto j
	}
	m.StepsLeft = b - 1
	hM = Fn5928(m, j+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hN = Fn5928(m, j+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hO = Fn5928(m, j+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hP = Fn5928(m, j+60)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if dz != 0 {
		goto bk
	}
bl:
	m.StepsLeft = b - 1
	dA = Fn932(m, j+20)
	a = m.M
	b = m.StepsLeft
	if dA == 0 {
		goto bm
	}
	hS = m.G1
	*(*int32)(unsafe.Add(a, uint32(hS+40))) = dA
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = c + 32
	gI = m.G0
	V = gI - 16
	m.G0 = V
	gJ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	cK = Fn918(m, gJ, 1, V+8)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 0
	eq = *(*int64)(unsafe.Add(a, uint32(V)+8))
	er = 1000000000
	es = base.I64_div_u_s(eq, er)
	*(*int64)(unsafe.Add(a, uint32(aU))) = es
	i0 = eq - es*er
	*(*uint32)(unsafe.Add(a, uint32(aU)+8)) = uint32(i0)
bp:
	m.G0 = V + 16
	i1 = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	i2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+119)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = E
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+131)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+127)) = 16777217
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+133)))
	cL = 1
	gM = gL | cL
	*(*uint8)(unsafe.Add(a, uint32(c)+133)) = uint8(gM)
	gN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(c)+141)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 4294967297
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	*(*uint8)(unsafe.Add(a, uint32(c)+133)) = uint8(gO)
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if cM == cL {
		goto bq
	}
br:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aW != 0 {
		goto bs
	}
bt:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if gS&1 != 0 {
		goto bu
	}
bv:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = *(*int64)(unsafe.Add(a, uint32(gU+24)))
	if et&-4294967296 == -523986010112 {
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(et))+104)))
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(gV)
	gW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eu = *(*int64)(unsafe.Add(a, uint32(gW+24)))
	if eu&-4294967296 == -523986010112 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eu))+60))
	if cN != 0 {
		goto bw
	}
	cO = 0
bx:
	gY = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g0
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cO
	g1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ev = *(*int64)(unsafe.Add(a, uint32(g1+24)))
	if ev&-4294967296 == -523986010112 {
		goto a
	}
	cQ = 0
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ev))+105)))
	if base.B2i32(cM == cQ)|base.B2i32(cR == 4) == cQ {
		goto by
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+122)) = uint8(cR)
	aY = t
bz:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+123)) = uint8(q)
	g4 = *(*int32)(unsafe.Add(a, uint32(aY)+40))
	*(*uint8)(unsafe.Add(a, uint32(c)+127)) = uint8(base.B2i32(g4&512 == q))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25380828
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(q)
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = ew
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ew
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q
	cS = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 104
	aZ = c + 44
	m.StepsLeft = b - 1
	Fn2975(m, aZ, aY, g)
	a = m.M
	b = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	ex = *(*int64)(unsafe.Add(a, uint32(g7+48)))
	i = base.I32_wrap_i64(ex) & -4
	if ex&-4294967296 != -523986010112 {
		goto bA
	}
	r = q
bB:
	if r == 0 {
		goto k
	}
	g8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+80)), base.Ui32(int32(1))))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+18)))
	if ha&254 != 2 {
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if hb != 0 {
		goto bC
	}
	W = cT + 16
bD:
	i3 = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = i5
	he = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if he == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cW = -2
	hf = *(*int32)(unsafe.Add(a, uint32(c+168)))
	cX = 1
	a0 = hf + cX
	cY = a0 * -1640531527
	if uint32(cY) <= uint32(cX) {
		goto bE
	}
	X = cY & cW
bF:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	Y = int32(uint32(X) >> (uint(cZ) % 32))
	a1 = *(*int32)(unsafe.Add(a, uint32(B+Y<<2)))
	if a1 == 0 {
		goto d
	}
	c0 = 32 - cZ
	if B != 0 {
		goto bG
	}
	c1 = 0
bH:
	a2 = B + c1<<2
	if X == a1&-2 {
		goto bI
	}
bJ:
	c2 = -1
	c3 = int32(int64(c2<<(uint(c0)%32)) ^ int64(c2))
	c4 = c3 & (Y + 1)
	c5 = *(*int32)(unsafe.Add(a, uint32(B+c4<<2)))
	if c5 == 0 {
		goto d
	}
	a3 = 2
	Z = c4
	a4 = c5
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == a4&-2 {
		goto bL
	}
bM:
	c6 = (a3 + Z) & c3
	c7 = *(*int32)(unsafe.Add(a, uint32(B+c6<<2)))
	if c7 != 0 {
		a3 = a3 + 1
		Z = c6
		a4 = c7
		goto bK
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	switch bW - 4 {
	case 0, 1, 2, 3, 5:
		goto bn
	case 4:
		goto bN
	case 6:
		goto bO
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fI = m.G1
	*(*int32)(unsafe.Add(a, uint32(fI+40))) = bX
	goto aP
aQ:
	fN = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+122)) = uint8(fN)
	goto aR
aS:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+48)))
	*(*uint8)(unsafe.Add(a, uint32(c)+118)) = uint8(fO)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+66)))
	*(*uint8)(unsafe.Add(a, uint32(c)+125)) = uint8(fP)
	goto aT
aU:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+119)) = uint8(fR)
	goto aV
aW:
	fV = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = fV
	goto aX
aY:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aI)
	f0 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25456220
	m.StepsLeft = b - 1
	Fn5445(m, c+32, 8636499, aI)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = f1
	goto aZ
l:
	dx = aT
	a9 = fF
	ez = iV
	eA = iW
	goto B
m:
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+80))))
	if gt == 0 {
		goto aI
	}
	cz = 1
	gu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+80)), base.Ui32(cz)))
	if gu != cz {
		aT = S
		goto l
	}
	cA = 0
	gv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gv != 0 {
		goto bP
	}
bQ:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if cF != 8 {
		goto bR
	}
bS:
	m.StepsLeft = b - 1
	cG = Fn932(m, h+40)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto bT
	}
	gG = m.G1
	*(*int32)(unsafe.Add(a, uint32(gG+40))) = cG
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(ct)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = ep
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = ep
	cv = gr - cu
	m.StepsLeft = b - 1
	cw = Fn6896(m, bV, l0, c+168, cu, cv)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto bU
	}
	aR = o
bV:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if cx != 0 {
		goto bW
	}
bX:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 0
	if cy != 0 {
		goto bY
	}
bZ:
	if p == 0 {
		aT = aR
		goto l
	}
	S = aR
	goto m
a0:
	p = h
	goto a1
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ga = *(*int32)(unsafe.Add(a, uint32(b8)+84))
	if uint32(ga) <= uint32(b7) {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b8)+88))
	O = gb + b7*36 + 4
	goto a3
b0:
	if co == 0 {
		goto h
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if gi != 0 {
		goto b1
	}
b2:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 172
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = D
	cp = 25396552
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = gn
	m.StepsLeft = b - 1
	cq = Fn3236(m, l0, aK, co, c+180)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cp
	gp = *(*int32)(unsafe.Add(a, uint32(c)+172))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gq
	cr = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if cr != 0 {
		goto b3
	}
b4:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cs == 0 {
		S = cq
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	S = cq
	goto m
a4:
	P = b9
	goto a5
a6:
	ce = int32(1) << (uint(cd) % 32)
	goto a7
C:
	if uint32(cm) <= 1 {
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aN+cl<<3)+4))
	aQ = gg - 1
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aQ) < uint32(cn) {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn10874(m, aQ, cn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	ge = *(*int32)(unsafe.Add(a, uint32(aN+Q<<3)))
	if ge == aL {
		cl = Q
		cm = aM
		goto C
	}
	goto a9
bb:
	gf = *(*int32)(unsafe.Add(a, uint32(aN+R<<3)))
	if gf == aL {
		cl = R
		cm = aP
		goto C
	}
	goto bc
b5:
	gh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gh+aQ<<2)))))
	goto b0
b1:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if uint32(gm) <= uint32(gj) {
		goto b
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	goto b4
bU:
	m.StepsLeft = b - 1
	gs = Fn2976(m, l0, as, l0+1044, aK, bU, cw, cv, p, 0)
	a = m.M
	b = m.StepsLeft
	aR = gs
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = 0
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	goto bZ
b6:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	aT = S
	goto l
b7:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	aS = cA
	cB = cA
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = 0
	T = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(gw+aS))), base.Ui32(cC)))
	if T == cC {
		goto D
	}
	gx = 0
	gy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if gy == gx {
		goto b7
	}
	cD = 1
	gz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(T))), base.Ui32(cD)))
	if gz != cD {
		goto D
	}
	m.StepsLeft = b - 1
	gA = Fn2964(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, gA)
	a = m.M
	b = m.StepsLeft
D:
	cE = cB + 1
	gB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(cE) < uint32(gB) {
		aS = aS + 4
		cB = cE
		goto b8
	}
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	goto bS
b9:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	cH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cH != 0 {
		goto ca
	}
cb:
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cI != 4 {
		goto cc
	}
cd:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U == 0 {
		goto E
	}
	gC = 0
	gD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if gD == gC {
		goto b9
	}
	cJ = 1
	gE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(cJ)))
	if gE != cJ {
		goto E
	}
	m.StepsLeft = b - 1
	gF = Fn2964(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
E:
	goto b6
ca:
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto cd
bo:
	gK = m.G1
	*(*int32)(unsafe.Add(a, uint32(gK+40))) = cK
	goto bp
bq:
	gP = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+122)) = uint8(gP)
	goto br
bs:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+48)))
	*(*uint8)(unsafe.Add(a, uint32(c)+118)) = uint8(gQ)
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+66)))
	*(*uint8)(unsafe.Add(a, uint32(c)+125)) = uint8(gR)
	goto bt
bu:
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+119)) = uint8(gT)
	goto bv
bw:
	gX = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = gX
	goto bx
by:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aX)
	g2 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25456220
	m.StepsLeft = b - 1
	Fn5445(m, c+32, 8636499, aX)
	a = m.M
	b = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = g3
	goto bz
n:
	dx = a8
	a9 = gH
	ez = i1
	eA = i2
	goto B
o:
	hu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+80))))
	if hu == 0 {
		goto aH
	}
	dm = 1
	hv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+80)), base.Ui32(dm)))
	if hv != dm {
		a8 = aa
		goto n
	}
	dn = 0
	hw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hw != 0 {
		goto ce
	}
cf:
	ds = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ds != 8 {
		goto cg
	}
ch:
	m.StepsLeft = b - 1
	dt = Fn932(m, i+40)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		goto ci
	}
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(hH+40))) = dt
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(dg)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = ey
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = ey
	di = hs - dh
	m.StepsLeft = b - 1
	dj = Fn6897(m, bV, l0, c+168, dh, di)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		goto cj
	}
	a6 = q
ck:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if dk != 0 {
		goto cl
	}
cm:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 0
	if dl != 0 {
		goto cn
	}
co:
	if r == 0 {
		a8 = a6
		goto n
	}
	aa = a6
	goto o
bA:
	r = i
	goto bB
bC:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cV = *(*int32)(unsafe.Add(a, uint32(cT)))
	hc = *(*int32)(unsafe.Add(a, uint32(cV)+84))
	if uint32(hc) <= uint32(cU) {
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cV)+88))
	W = hd + cU*36 + 4
	goto bD
cp:
	if db == 0 {
		goto k
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if hk != 0 {
		goto cq
	}
cr:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 172
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = F
	dc = 25396552
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = dc
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = hp
	m.StepsLeft = b - 1
	dd = Fn3236(m, l0, aZ, db, c+180)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = dc
	hq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	de = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if de != 0 {
		goto cs
	}
ct:
	df = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if df == 0 {
		aa = dd
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	aa = dd
	goto o
bE:
	X = cW
	goto bF
bG:
	c1 = int32(1) << (uint(c0) % 32)
	goto bH
F:
	if uint32(c9) <= 1 {
		goto d
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a2+c8<<3)+4))
	a5 = hi - 1
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(a5) < uint32(da) {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn10874(m, a5, da)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	hg = *(*int32)(unsafe.Add(a, uint32(a2+Y<<3)))
	if hg == a0 {
		c8 = Y
		c9 = a1
		goto F
	}
	goto bJ
bL:
	hh = *(*int32)(unsafe.Add(a, uint32(a2+Z<<3)))
	if hh == a0 {
		c8 = Z
		c9 = a4
		goto F
	}
	goto bM
cu:
	hj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hj+a5<<2)))))
	goto cp
cq:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+84))
	if uint32(ho) <= uint32(hl) {
		goto b
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	goto ct
cj:
	m.StepsLeft = b - 1
	ht = Fn2977(m, l0, as, l0+1044, aZ, bU, dj, di, r, 0)
	a = m.M
	b = m.StepsLeft
	a6 = ht
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = 0
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
	goto co
cv:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	a8 = aa
	goto n
cw:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	a7 = dn
	do = dn
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dp = 0
	ab = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, uint32(hx+a7))), base.Ui32(dp)))
	if ab == dp {
		goto G
	}
	hy = 0
	hz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	if hz == hy {
		goto cw
	}
	dq = 1
	hA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ab))), base.Ui32(dq)))
	if hA != dq {
		goto G
	}
	m.StepsLeft = b - 1
	hB = Fn2964(m, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, hB)
	a = m.M
	b = m.StepsLeft
G:
	dr = do + 1
	hC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(dr) < uint32(hC) {
		a7 = a7 + 4
		do = dr
		goto cx
	}
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn1062(m, ds)
	a = m.M
	b = m.StepsLeft
	goto ch
cy:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609622
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	du = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if du != 0 {
		goto cz
	}
cA:
	dv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dv != 4 {
		goto cB
	}
cC:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac == 0 {
		goto H
	}
	hD = 0
	hE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	if hE == hD {
		goto cy
	}
	dw = 1
	hF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ac))), base.Ui32(dw)))
	if hF != dw {
		goto H
	}
	m.StepsLeft = b - 1
	hG = Fn2964(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, hG)
	a = m.M
	b = m.StepsLeft
H:
	goto cv
cz:
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn1062(m, dv)
	a = m.M
	b = m.StepsLeft
	goto cC
j:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dC != 4 {
		goto cD
	}
cE:
	eB = ez + eA*1000000000
	ba = c + 32
	hT = m.G0
	ad = hT - 16
	m.G0 = ad
	hU = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	dD = Fn918(m, hU, 1, ad+8)
	a = m.M
	b = m.StepsLeft
	if dD != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = 0
	eC = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	eD = 1000000000
	eE = base.I64_div_u_s(eC, eD)
	*(*int64)(unsafe.Add(a, uint32(ba))) = eE
	i6 = eC - eE*eD
	*(*uint32)(unsafe.Add(a, uint32(ba)+8)) = uint32(i6)
cG:
	m.G0 = ad + 16
	i7 = *(*int64)(unsafe.Add(a, uint32(a9)+808))
	eF = 9223372036854775807
	i8 = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	i9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	eG = i8 + i9*1000000000
	ah = eG - eB
	if uint64(eF) <= uint64(ah) {
		goto cH
	}
	eH = ah
cI:
	if 0 < ah {
		goto cJ
	}
	eI = ah
cK:
	if uint64(eB) < uint64(eG) {
		goto cL
	}
	eJ = eI
cM:
	*(*int64)(unsafe.Add(a, uint32(a9)+808)) = i7 + eJ
	if bM != 0 {
		goto cN
	}
cO:
	id = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(id))) = ie
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ig == 0 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bk == 0 {
		goto I
	}
	ih = 8
	ii = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	ij = ii - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bk)+8)), uint32(ij))
I:
	m.G0 = c + 224
	goto ag
cP:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto j
bk:
	if uint32(dz) <= 2 {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 0
	goto bl
cQ:
	m.StepsLeft = b - 1
	hQ = Fn5928(m, j+48)
	a = m.M
	b = m.StepsLeft
	goto cR
bm:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if 8 <= uint32(dB) {
		goto cS
	}
	m.StepsLeft = b - 1
	hR = Fn5928(m, j+8)
	a = m.M
	b = m.StepsLeft
cT:
	goto cP
cS:
	if uint32(dB) < 11 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	m.StepsLeft = b - 1
	Fn1062(m, dC)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	hV = m.G1
	*(*int32)(unsafe.Add(a, uint32(hV+40))) = dD
	goto cG
cH:
	eH = eF
	goto cI
cJ:
	eI = int64(-9223372036854775807 - 1)
	goto cK
cL:
	eJ = eH
	goto cM
cN:
	m.StepsLeft = b - 1
	dE = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		dV = dE
		goto y
	}
	k = g + 44
	hW = m.G0
	v = hW - 16
	m.G0 = v
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	dF = hX - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	if dF != 0 {
		goto p
	}
	hY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if hY == 0 {
		goto p
	}
	dG = g + 48
	dH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dI = dH + 8
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+16)))
	if 4 <= uint32(dJ) {
		goto cU
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = hZ
	dK = v + 8
	h0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn6900(m, dI, dK, h0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h1 = Fn5928(m, dK)
	a = m.M
	b = m.StepsLeft
	h2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dL = 1
	if uint32(h2-dL) <= uint32(dL) {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
p:
	m.G0 = v + 16
	bb = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	dO = ae & 128
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dP = ae & 15
	if dP == bb {
		bd = bb
		be = bb
		goto q
	}
	dQ = m.G1
	af = dQ + 52
	ia = *(*int32)(unsafe.Add(a, uint32(af)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ia != dR&1073741823 {
		bi = 63
		goto r
	}
	if ae&3 != 1 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dS == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dS - 1
	bj = 0
cX:
	if bj != 0 {
		d1 = bj
		goto x
	}
	goto cO
cY:
	h4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h4
	dM = v + 12
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	Fn6901(m, dI, dM, h5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h6 = Fn5928(m, dM)
	a = m.M
	b = m.StepsLeft
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dN = 1
	if uint32(h7-dN) <= uint32(dN) {
		goto cZ
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto p
cU:
	switch dJ - 4 {
	case 0, 1, 2, 3, 5:
		goto cY
	case 4:
		goto c1
	case 6:
		goto c2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	h3 = Fn5928(m, dG)
	a = m.M
	b = m.StepsLeft
	goto cW
cZ:
	m.StepsLeft = b - 1
	h8 = Fn5928(m, dG)
	a = m.M
	b = m.StepsLeft
	goto c0
r:
	bj = bi
	goto cX
q:
	bf = g + 24
c3:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ib = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bf))), base.Ui32(bg), base.Ui32(bd)))
	if bg != ib {
		goto c3
	}
	bh = 0
	if base.B2i32(dP == bh)|base.B2i32(dO == bh) == bh {
		goto c4
	}
c5:
	ag = 0
	if base.B2i32(h9 == ag)&base.B2i32(ag <= bg) != 0 {
		bi = ag
		goto r
	}
	ic = base.AtomicNotify(m, bf, int32(0), int32(1))
	bi = ag
	goto r
J:
	if dO != 0 {
		goto c6
	}
c7:
	dT = dR << 1 & (ae << 29) >> 31 & 2147483647
	dU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bc
	if bc == dQ+124 {
		bd = dT
		be = af
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bc-4))) = dU
	bd = dT
	be = af
	goto q
c6:
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = g + 36
	goto c7
c4:
	*(*int32)(unsafe.Add(a, uint32(be)+80)) = 0
	goto c5
aC:
	dZ = 0
	goto aD
aF:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aG
ax:
	d5 = 0
	goto ay
aA:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aB
ah:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+116))
	m.StepsLeft = b - 1
	Fn3111(m, as, d7, iI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	bo = bn
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	iK = Fn3110(m, bo)
	a = m.M
	b = m.StepsLeft
	eb = 52
	if uint32(iK+eb) < uint32(bn+ea*52) {
		bo = bo + eb
		goto c8
	}
	iL = *(*int32)(unsafe.Add(a, uint32(w)+60))
	bp = iL
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	m.StepsLeft = b - 1
	iN = Fn3110(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto as
Q:
	iS = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ed = iS
	goto R
S:
	iT = *(*int32)(unsafe.Add(a, uint32(bq)+792))
	*(*int32)(unsafe.Add(a, uint32(bq)+792)) = iT - 1
	goto T
}
func Fn6844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cZ, c, c0, aV, c1, F, aW, c2, ap, c3, g, aX, c4, c5, aq int32
	var c6, ar, as, j, k, aY, c7, c8, c9, l, aZ, da, e, db, a0, a1 int32
	var a2, a3, dc, at, a4, dd, a5, de, au, a6, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, p, a7, do, dp, dq, a8, dr, ds, a9, dt, B, du, dv int32
	var dw, dx, ba, bb, bc, bd, dy, be, dz, bf, Z, dA, dB, bg, aa, bh int32
	var q, dC, ab, dD, dE, dF, dG, bi, bj, r, G, dH, dI, bk, dJ, dK int32
	var dL, bl, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, bm, bn, av, aw int32
	var bo, H, n, ac, dW, bp, bq, s, I, br, bs, dX, t, dY, dZ, d0 int32
	var bt, ad, bu, bv, ax, bw, bx, d1, J, d2, u, K, d3, d4, by, d5 int32
	var d6, d7, bz, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, bA, ei, L int32
	var N, ej, f, ek, el, bB, bC, ay, em, d, bD, bE, bF, en, bG, bH int32
	var bI, bJ, bK, bL, bM, O, az, eo, ep, eq, bN, er, aA, bO, es, et int32
	var ae, aB, eu, ev, ew, bP, ex, bQ, bR, ey, ez, aC, bS, bT, eA, P int32
	var af, ag, Q, bU, bV, bW, eB, bX, eC, aD, aE, eD, eE, eF, C, eG int32
	var bY, bZ, h, b0, ah, eH, b1, eI, eJ, eK, b2, b3, R, S, b4, b5 int32
	var eL, v, eM, eN, eO, b6, ai, b7, b8, aF, eP, b9, aj, eQ, eR, T int32
	var U, ca, cb, eS, w, eT, eU, eV, cc, ak, cd, ce, aG, eW, cf, eX int32
	var aH, aI, cg, ch, V, W, eY, eZ, e0, ci, e1, e2, al, e3, e4, e5 int32
	var cj, ck, e6, e7, e8, e9, fa, cl, fb, fc, fd, cm, cn, co, x, X int32
	var fe, ff, cp, fg, fh, fi, cq, fj, fk, fl, fm, fn, fo, fp, fq, aJ int32
	var fr, fs, am, y, ft, fu, fv, fw, cr, fx, fy, aK, aL, fz, fA, fB int32
	var cs, fC, fD, ct, cu, cv, D, fE, Y, cw, fF, cx, fG, fH, fI, cy int32
	var fJ, fK, cz, fL, fM, cA, fN, an, o, E, aM, aN, cB, fO, fP, fQ int32
	var fR, fS, fT, fU, cC, cD, fV, fW, fX, aO, fY, cE, fZ, f0, f1, f2 int32
	var f3, f4, f5, cF, cG, f6, f7, f8, f9, ga, gb, aP, cH, cI, gc, cJ int32
	var aQ, cK, gd, ge, gf, gg, gh, gi, gj, gk, cL, cM, gl, gm, gn, gp int32
	var cN, cO, gq, gr, gs, z, gt, gu, gv, gw, cP, gx, gy, cQ, aR, cR int32
	var aS, cS, aT, cT, gz, gA, gB, gC, gD, cU, cV, cW, aU, gE, gF, cX int32
	var gG, i int32
	var gH, gI, cY, ao int64
	A = 0
	cZ = m.G0
	c = cZ - 208
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = -1
	m.StepsLeft = b - 1
	c0 = Fn6845(m, l0, l1, c+120)
	a = m.M
	b = m.StepsLeft
	if c0 == A {
		i = A
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if aV != 0 {
		goto J
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(c1)))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aW&16 == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(c2)))
	if base.B2i32(ap == 25454128)|base.B2i32(uint32(ap) < 25494656)&base.B2i32(25493792 <= uint32(ap)) != 0 {
		goto o
	}
	if aW&15 == 0 {
		goto p
	}
	c3 = m.G0
	g = c3 - 16
	m.G0 = g
	aX = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aX&2049 != 0 {
		goto K
	}
	bf = aX
	Z = F
L:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bf
	aa = bg & 15
	bh = 48
	if bg&bh == bh {
		goto M
	}
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eh
	bA = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ei
	L = 0
	N = g + 12
	ej = m.G0
	f = ej - 128
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = bA
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f + 108
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = ek
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = L
	el = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 92
	bB = 48
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = l0 + bB
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = el
	bC = 8
	ay = g + bC
	em = *(*int32)(unsafe.Add(a, uint32(ay)))
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = cY
	d = f + 20
	bD = f + bC
	bE = 1
	bF = em | (aa - bE)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d))) = 25456072
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 | bE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f + bB
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 56
	en = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = en
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = 25456052
	bG = 7
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bF & bG
	bH = *(*int32)(unsafe.Add(a, uint32(bD)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	if bI != 0 {
		goto N
	}
	bJ = L
O:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bJ
	bK = bF & -8
	bL = f + 32
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bI != 0 {
		goto P
	}
	ae = bK
	aB = bM
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eu == aB {
		goto R
	}
	bP = aB
S:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ex+bP<<2))) = ae
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bR
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ey&16 == 0 {
		aC = bQ
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	ae = ez
	aB = bR
	goto Q
a:
	m.G0 = c + 208
	m.StepsLeft = b
	return i
J:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aV, 0, 1)
	a = m.M
	b = m.StepsLeft
	i = A
	goto a
d:
	aR = 1
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cS&16 == 0 {
		i = aR
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if base.B2i32(aT == 25516576)|base.B2i32(aT == 25516600) != 0 {
		i = aR
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if cT&32 != 0 {
		i = aR
		goto a
	}
	if l2 == 1 {
		goto T
	}
	cU = aT
U:
	cV = cU - 16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW&32 == 0 {
		goto V
	}
W:
	aU = 1
	if l2 != aU {
		i = aU
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l1)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	cX = gF - 16
	gG = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = gG | 64
	i = aU
	goto a
o:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ct = c - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ct
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25358704
	cu = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cu
	cv = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cv
	D = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l0 + 12
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cu
	cw = 25361960
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cw
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 240518168576
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+195)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cx = c + 120
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = fF
	m.StepsLeft = b - 1
	fG = Fn6680(m, cx, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cw
	fH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	cy = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if cy != 0 {
		goto X
	}
Y:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	if fG != 0 {
		goto Z
	}
	cP = Y
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25358724
	gx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cv != cQ {
		goto ab
	}
ac:
	if cP != 0 {
		goto d
	}
	i = 0
	goto a
p:
	if l2 != 1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ft = *(*int32)(unsafe.Add(a, uint32(y)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	if fv != 25358736 {
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cr = fw - 16
	fx = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 2097152 <= uint32(fx) {
		goto ad
	}
	aK = cr
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if aL != fz {
		goto af
	}
ag:
	fB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cs = fB - 16
	fC = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fC | 2
	goto d
e:
	m.G0 = g + 16
	if am != 0 {
		goto p
	}
	i = 0
	goto a
K:
	if l2 != 1 {
		goto m
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if c4&1 == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[20])))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+uint32(_consts[21]))))
	ar = c6 + 1
	*(*uint16)(unsafe.Add(a, uint32(aq)+uint32(_consts[21]))) = uint16(ar)
	if ar&65535 == ar {
		goto m
	}
	as = -20480
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = as + aq
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = k
	aY = as + 160
	if aY != 0 {
		as = aY
		goto ah
	}
m:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+9)))
	if c9&8 != 0 {
		goto ai
	}
aj:
	bd = 1
ak:
	if bd == 0 {
		am = 0
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bf = dz
	Z = be
	goto L
ai:
	l = 0
	aZ = 8483036
	da = m.G0
	e = da - 48
	m.G0 = e
	m.StepsLeft = b - 1
	db = Fn1018(m, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a0 = Fn5980(m, l0, aZ, db, l)
	a = m.M
	b = m.StepsLeft
	a1 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a2
	if a0 != 0 {
		goto al
	}
	ba = a2
	bb = a1
	bc = l
am:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	m.G0 = e + 48
	if bc == 0 {
		bd = l
		goto ak
	}
	goto aj
al:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = a3
	dc = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	at = e + 32
	m.StepsLeft = b - 1
	a4 = Fn5436(m, l0, 8637760, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a4
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dd
	if a4 == a3 {
		B = l
		goto c
	}
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gH | -489626271744
	a5 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	de = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = de
	au = e + 16
	a6 = e + 40
	m.StepsLeft = b - 1
	df = Fn5491(m, l0, au, 8523187, a6)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	if df == 0 {
		B = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	gI = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = di
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = gI | -498216206336
	m.StepsLeft = b - 1
	dj = Fn5491(m, l0, au, 8428180, a6)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	if dj == 0 {
		B = l
		goto c
	}
	m.StepsLeft = b - 1
	dm = Fn5491(m, l0, au, 8536946, 8637704)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		B = l
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(dn)+748))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	do = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if a7 == do {
		goto an
	}
	a8 = a7
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(dr+a8<<2))) = ds
	a9 = 1
	dt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dt + a9
	B = a9
c:
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ba = dx
	bb = dw
	bc = B
	goto am
ap:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	B = l
	goto c
an:
	m.StepsLeft = b - 1
	dp = Fn1539(m, p+16)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto ap
	}
	dq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a8 = dq
	goto ao
M:
	m.StepsLeft = b - 1
	q = Fn3396(m, l0, 29)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto aq
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(dG))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dF
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dD&1999 | 48
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(bj)))
	if r == bi {
		goto f
	}
	G = r & -1048576
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if dH == 0 {
		goto ar
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r-8)))
	bk = dI & -4
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dJ)+8))))
	if dK == 0 {
		goto f
	}
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(dL)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	if dM == 1 {
		goto at
	}
au:
	dR = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, dR, r, dT)
	a = m.M
	b = m.StepsLeft
f:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bj))), uint32(q))
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bm = *(*int32)(unsafe.Add(a, uint32(dV)+16))
	bn = g + 12
	av = aa
	aw = bm
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 0 {
		goto aw
	}
ax:
	bx = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	if bx != 0 {
		av = 8
		aw = bx
		goto av
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = d2
	u = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if u == 0 {
		goto g
	}
	K = u & -1048576
	d3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d3 == 0 {
		goto ay
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(u-8)))
	by = d4 & -4
az:
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)+8))))
	if d6 == 0 {
		goto g
	}
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(d7)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+32))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	if d8 == 1 {
		goto aA
	}
aB:
	ed = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ed, u, ef)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bm
	eg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = eg&-16 | aa
	am = 1
	goto e
aq:
	am = 0
	goto e
ar:
	bk = G + 32
	goto as
at:
	dN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+68))
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+172)))
	if dO != dQ {
		goto f
	}
	goto au
aw:
	bo = av
	H = aw + 44
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(H-40)))
	if n != 2 {
		goto aD
	}
aE:
	bw = bo - 1
	if bw != 0 {
		bo = bw
		H = H + 4
		goto aC
	}
	goto ax
aD:
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if n&7 == 4 {
		goto aF
	}
aG:
	if ac&8 != 0 {
		goto aH
	}
	bp = -6
aI:
	if l2 == 1 {
		goto aJ
	}
	bq = -2
aK:
	s = bq & ac
aL:
	I = *(*int32)(unsafe.Add(a, uint32(bn)))
	if n&1 == 0 {
		goto aM
	}
aN:
	t = I | 4
h:
	if s&28 != 4 {
		goto aO
	}
	ad = t
aP:
	if s&1 != 0 {
		ax = ad
		goto q
	}
	bu = ad | 8192
	if s&4 != 0 {
		goto aQ
	}
	bv = bu
aR:
	if s&8 == 0 {
		ax = bv
		goto q
	}
	ax = bu
q:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ax | s<<3&16
	*(*int32)(unsafe.Add(a, uint32(H))) = ac&-256 | s&255
	goto aE
aF:
	dW = *(*int32)(unsafe.Add(a, uint32(n&-8)+4))
	if dW == -3 {
		s = ac
		goto aL
	}
	goto aG
aH:
	bp = -2
	goto aI
aJ:
	bq = bp
	goto aK
aM:
	br = n & 6
	if br != 0 {
		goto aS
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if dX&2 == 0 {
		t = I
		goto h
	}
	goto aN
aS:
	if br != 4 {
		t = I
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n&-8)+4))
	if base.B2i32(9 < uint32(bs))|base.B2i32(int32(1)<<(uint(bs)%32)&769 == 0) != 0 {
		t = I
		goto h
	}
	t = I | 8
	goto h
aO:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[37])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+1476))
	if n == d0 {
		goto aT
	}
	bt = t | 512
aU:
	ad = bt
	goto aP
aT:
	bt = t
	goto aU
aQ:
	bv = ad
	goto aR
ay:
	by = K + 32
	goto az
aA:
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+68))
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb+172)))
	if ea != ec {
		goto g
	}
	goto aB
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bT == 0 {
		goto aW
	}
aX:
	P = f + 100
	af = f + 116
	ag = bS
	Q = bT
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bU) <= uint32(Q) {
		goto aY
	}
	bV = 2
	bW = ag << (uint(bV) % 32)
	eB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = eB + Q<<(uint(bV)%32)
	eC = *(*int32)(unsafe.Add(a, uint32(bX)))
	aD = *(*int32)(unsafe.Add(a, uint32(bW+eC)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(bX)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eD&8 != 0 {
		goto aZ
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aE+bW)+44))
	C = eF
a0:
	if aD&7 == 4 {
		goto a1
	}
a2:
	if C&8 != 0 {
		goto a3
	}
	bY = -6
a4:
	if l2 == 1 {
		goto a5
	}
	bZ = -2
a6:
	h = bZ & C
a7:
	if C&16 != 0 {
		goto a8
	}
	b9 = f + 104
	aj = int32(uint32(C) >> 8)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(dB+5))))
	if uint32(aj) < uint32(eQ) {
		goto a9
	}
	if uint32(aj) < 16777215 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607612
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bJ = bH & bG
	goto O
l:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aC
	goto aV
s:
	m.StepsLeft = b - 1
	Fn6691(m, 8453581)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	O = bK
	az = bM
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eo == az {
		goto bc
	}
	bN = az
bd:
	er = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(er+bN<<2))) = O
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bO = aA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bO
	if O == bH&-8 {
		aC = aA
		goto l
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if es&16 == 0 {
		aC = aA
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(O)+36))
	O = et
	az = bO
	goto bb
bc:
	m.StepsLeft = b - 1
	ep = Fn5473(m, bL)
	a = m.M
	b = m.StepsLeft
	if ep == 0 {
		goto s
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = eq
	goto bd
R:
	m.StepsLeft = b - 1
	ev = Fn5473(m, bL)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		goto s
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = ew
	goto S
t:
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	m.G0 = f + 128
	if ck == 0 {
		aJ = L
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(cl)))
	fc = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cm = 0
	m.StepsLeft = b - 1
	cn = Fn5880(m, l0, fb, int32(uint32(fc)>>6)&31, ay, aa, fd, cm)
	a = m.M
	b = m.StepsLeft
	if cn == cm {
		aJ = L
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(co)))
	if x == 0 {
		goto i
	}
	X = x & -1048576
	fe = *(*int32)(unsafe.Add(a, uint32(X)))
	if fe == 0 {
		goto be
	}
	ff = *(*int32)(unsafe.Add(a, uint32(x-8)))
	cp = ff & -4
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(cp)))
	fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fg)+8))))
	if fh == 0 {
		goto i
	}
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(fi)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)+32))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+16)))
	if fj == 1 {
		goto bg
	}
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, fo, x, fq)
	a = m.M
	b = m.StepsLeft
i:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(co))), uint32(cn))
	aJ = 1
u:
	fr = *(*int32)(unsafe.Add(a, uint32(g)))
	fs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	am = aJ
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25456072
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cj != f+48 {
		goto bi
	}
bj:
	ck = 0
	goto t
aY:
	e2 = m.G0
	al = e2 - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(al))) = Q
	m.StepsLeft = b - 1
	e3 = Fn10873(m, 8584077, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = e3
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25456072
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ci != f+48 {
		goto bk
	}
bl:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(ay))) = e1
	ck = 1
	goto t
aW:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(eA) < uint32(bS) {
		goto w
	}
	goto aX
aZ:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aE+ag<<1)+36)))
	C = eE
	goto a0
a1:
	eG = *(*int32)(unsafe.Add(a, uint32(aD&-8)+4))
	if eG == -3 {
		h = C
		goto a7
	}
	goto a2
a3:
	bY = -2
	goto a4
a5:
	bZ = bY
	goto a6
x:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aH = eX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aH != 8 {
		V = aH
		W = aI
		goto y
	}
	if aI == 0 {
		goto bm
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cg
	ch = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ch
	V = cg
	W = ch
y:
	if W != 0 {
		ag = V
		Q = W
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(V) <= uint32(eY) {
		ag = V
		Q = W
		goto r
	}
	goto w
a8:
	b0 = f + 104
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	if ah != 0 {
		goto bn
	}
	b3 = -256
bo:
	R = *(*int32)(unsafe.Add(a, uint32(N)))
	S = *(*int32)(unsafe.Add(a, uint32(P)))
	if S&1 == 0 {
		goto bp
	}
bq:
	v = R | 4
j:
	if h&28 != 4 {
		goto br
	}
	ai = v
bs:
	if h&1 != 0 {
		aF = ai
		goto z
	}
	b7 = ai | 8192
	if h&4 != 0 {
		goto bt
	}
	b8 = b7
bu:
	if h&8 == 0 {
		aF = b8
		goto z
	}
	aF = b7
z:
	*(*int32)(unsafe.Add(a, uint32(N))) = aF | h<<3&16
	m.StepsLeft = b - 1
	eP = Fn5461(m, l0, af, b0, P, b3|h&255)
	a = m.M
	b = m.StepsLeft
	if eP != 0 {
		goto x
	}
	goto v
bn:
	eH = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = eH - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eI&8 != 0 {
		goto bv
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ah+b1<<2)+44))
	b2 = eK
bw:
	b3 = b2 & -256
	goto bo
bv:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ah+b1<<1)+36)))
	b2 = eJ
	goto bw
bp:
	b4 = S & 6
	if b4 != 0 {
		goto bx
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if eL&2 == 0 {
		v = R
		goto j
	}
	goto bq
bx:
	if b4 != 4 {
		v = R
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S&-8)+4))
	if base.B2i32(9 < uint32(b5))|base.B2i32(int32(1)<<(uint(b5)%32)&769 == 0) != 0 {
		v = R
		goto j
	}
	v = R | 8
	goto j
br:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[37])))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+1476))
	if S == eO {
		goto by
	}
	b6 = v | 512
bz:
	ai = b6
	goto bs
by:
	b6 = v
	goto bz
bt:
	b8 = ai
	goto bu
A:
	if cf == 0 {
		goto v
	}
	goto x
a9:
	m.StepsLeft = b - 1
	eR = Fn5464(m, l0, af, b9, P, h, aj, N)
	a = m.M
	b = m.StepsLeft
	cf = eR
	goto A
ba:
	T = *(*int32)(unsafe.Add(a, uint32(N)))
	U = *(*int32)(unsafe.Add(a, uint32(P)))
	if U&1 == 0 {
		goto bA
	}
bB:
	w = T | 4
k:
	if h&28 != 4 {
		goto bC
	}
	ak = w
bD:
	if h&1 != 0 {
		aG = ak
		goto B
	}
	cd = ak | 8192
	if h&4 != 0 {
		goto bE
	}
	ce = cd
bF:
	if h&8 == 0 {
		aG = ce
		goto B
	}
	aG = cd
B:
	*(*int32)(unsafe.Add(a, uint32(N))) = aG | h<<3&16
	m.StepsLeft = b - 1
	eW = Fn5461(m, l0, af, b9, P, h&255|aj<<8)
	a = m.M
	b = m.StepsLeft
	cf = eW
	goto A
bA:
	ca = U & 6
	if ca != 0 {
		goto bG
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if eS&2 == 0 {
		w = T
		goto k
	}
	goto bB
bG:
	if ca != 4 {
		w = T
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U&-8)+4))
	if base.B2i32(9 < uint32(cb))|base.B2i32(int32(1)<<(uint(cb)%32)&769 == 0) != 0 {
		w = T
		goto k
	}
	w = T | 8
	goto k
bC:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[37])))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+1476))
	if U == eV {
		goto bH
	}
	cc = w | 512
bI:
	ak = cc
	goto bD
bH:
	cc = w
	goto bI
bE:
	ce = ak
	goto bF
bm:
	V = 8
	W = 0
	goto y
bk:
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
	goto bl
bi:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto bj
be:
	cp = X + 32
	goto bf
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+68))
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm+172)))
	if fl != fn {
		goto i
	}
	goto bh
ad:
	m.StepsLeft = b - 1
	Fn6982(m, y)
	a = m.M
	b = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aK = fy - 16
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6983(m, y, l0, aL)
	a = m.M
	b = m.StepsLeft
	fA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(fA-8))) = aL
	goto ag
X:
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 2
	cz = 48
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 + cz
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + cz
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	cA = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cA)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if fN == cA {
		goto bJ
	}
	an = c + 24
	o = c + 56
	if l2 != 0 {
		goto bK
	}
	cJ = 0
	aQ = cJ
	cK = cJ
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+aQ)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ge
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	gg = gf&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gg)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = -1
	gh = *(*int32)(unsafe.Add(a, uint32(l1)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cL = *(*int32)(unsafe.Add(a, uint32(gk)+20))
	if cL == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if cM == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	gl = m.T0[cM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, o, an, c+120)
	a = m.M
	b = m.StepsLeft
	if gl != 0 {
		goto D
	}
n:
	z = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25358768
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	cP = z
	goto aa
bJ:
	z = 1
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25377396
	gr = *(*int32)(unsafe.Add(a, uint32(c)+124))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	z = 0
	goto b
bK:
	E = c + 136
	aM = A
	aN = A
	cB = A
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+aM)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 120 | 4
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(E))) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(l1)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	cC = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	if cC != 0 {
		goto bN
	}
bO:
	m.StepsLeft = b - 1
	fV = Fn7007(m, l0, l1, o, E)
	a = m.M
	b = m.StepsLeft
	if fV != 0 {
		goto F
	}
	goto E
bP:
	z = cH
	goto b
F:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	if fX != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25377396
	ga = *(*int32)(unsafe.Add(a, uint32(c)+124))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	aP = aN
G:
	cH = 1
	cI = cB + cH
	gc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(cI) < uint32(gc) {
		aM = aM + 4
		aN = aP
		cB = cI
		goto bM
	}
	goto bP
bR:
	m.StepsLeft = b - 1
	fW = m.T0[cD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, o, E)
	a = m.M
	b = m.StepsLeft
	if fW == 0 {
		goto E
	}
	goto F
bN:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	if cD != 0 {
		goto bR
	}
	goto bO
bQ:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25377396
	aO = aN & 64512
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+136)))
	if fY&384 != 0 {
		goto bS
	}
	cE = 17
bT:
	fZ = aO | cE
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = -1
	f2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cF = *(*int32)(unsafe.Add(a, uint32(f5)+20))
	if cF != 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	f6 = Fn7000(m, l0, l1, o, an, c+120)
	a = m.M
	b = m.StepsLeft
	if f6 != 0 {
		goto H
	}
	goto n
bS:
	cE = 1
	goto bT
H:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if f8 == 0 {
		aP = aO
		goto G
	}
	m.StepsLeft = b - 1
	f9 = Fn1070(m, c+120, l0, l1, o)
	a = m.M
	b = m.StepsLeft
	if f9 != 0 {
		aP = aO
		goto G
	}
	z = 0
	goto b
bW:
	m.StepsLeft = b - 1
	f7 = m.T0[cG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, o, an, c+120)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		goto n
	}
	goto H
bU:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cG != 0 {
		goto bW
	}
	goto bV
bX:
	z = cN
	goto b
D:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if gn == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	gp = Fn1070(m, c+120, l0, l1, o)
	a = m.M
	b = m.StepsLeft
	if gp != 0 {
		goto I
	}
	z = 0
	goto b
C:
	m.StepsLeft = b - 1
	gm = Fn7000(m, l0, l1, o, an, c+120)
	a = m.M
	b = m.StepsLeft
	if gm == 0 {
		goto n
	}
	goto D
I:
	cN = 1
	cO = cK + cN
	gq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if uint32(cO) < uint32(gq) {
		aQ = aQ + 4
		cK = cO
		goto bL
	}
	goto bX
ab:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto ac
T:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	m.StepsLeft = b - 1
	gB = Fn5878(m, l0, l1, cT|8224, gA, int32(uint32(cS)>>6)&31)
	a = m.M
	b = m.StepsLeft
	if gB != 0 {
		gC = *(*int32)(unsafe.Add(a, uint32(l1)))
		gD = *(*int32)(unsafe.Add(a, uint32(gC)+12))
		cU = gD
		goto U
	}
	i = 0
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW | 32
	goto W
}
func Fn6993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, j, aL, b1, b2, O, eQ, b3, eR, b4, eS, H, P, aj, ak, y int32
	var Q, eT, z, al, eU, b5, b6, aM, eV, b7, b8, eW, b9, ca, aN, eX int32
	var cb, cc, I, cd, eY, eZ, e0, ce, cf, cg, R, am, an, aO, e1, e2 int32
	var ao, ap, ch, e3, A, ci, e4, e5, e6, e7, cj, e8, e9, aq, fa, ar int32
	var fb, fc, fd, fe, aP, ff, fg, fh, k, o, fi, as, fj, fk, fl, fm int32
	var ck, cl, B, S, fn, fo, cm, fp, fq, fr, cn, fs, ft, fu, fv, fw int32
	var fx, fy, fz, at, fA, aQ, co, fB, fC, aR, cp, cq, fD, au, aS, fE int32
	var fF, cr, aT, cs, fG, fH, fI, ct, fJ, fK, fL, aU, fM, fN, T, fO int32
	var fP, fQ, fR, cu, cv, fS, aV, aW, aX, aY, aZ, a0, a1, U, a2, a3 int32
	var a4, a5, a6, fT, fU, c, fV, fW, p, cw, fX, fY, a7, a8, a9, cx int32
	var cy, fZ, f0, cz, ba, f, V, f1, C, av, f2, cA, cB, bb, f3, cC int32
	var cD, f4, cE, cF, bc, f5, cG, cH, D, cI, f6, f7, h, f8, f9, cJ int32
	var ga, cK, cL, W, aw, gb, bd, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var d, E, cM, J, cN, gl, gm, cO, be, bf, bg, cP, gn, gp, gq, gr int32
	var gs, gt, cQ, gu, gv, q, cR, gw, gx, gy, gz, gA, bh, cS, gB, gC int32
	var gD, bi, gE, gF, ax, gG, gH, gI, cT, gJ, cU, gK, bj, X, ay, gL int32
	var bk, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, cV, gX, bl, Y int32
	var az, gY, bm, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, cW, g9, ha int32
	var t, bn, hb, hc, cX, cY, hd, bo, Z, cZ, c0, aA, c1, c2, c3, bp int32
	var bq, c4, c5, c6, c7, he, c8, c9, da, br, db, bs, bt, dc, bu, dd int32
	var de, hf, df, bv, dg, bw, dh, di, hg, aB, hh, dj, dk, bx, aa, ab int32
	var ac, ad, dl, dm, dn, by, i, do, e, u, dp, bz, dq, dr, ds, dt int32
	var du, bA, dv, dw, dx, bB, bC, dy, dz, dA, dB, aC, bD, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, aD, dK, dL, dM, bE, dN, dO, dP, bF, dQ, dR int32
	var dS, bG, dT, hi, dU, dV, hj, dW, dX, K, dY, ae, hk, hl, dZ, hm int32
	var hn, ho, d0, hp, hq, hr, hs, ht, hu, hv, d1, hw, d2, aE, g, d3 int32
	var aF, bH, d4, F, d5, d6, d7, d8, d9, ea, hx, bI, bJ, eb, hy, hz int32
	var ec, hA, bK, v, af, ed, ee, hB, ef, hC, hD, r, hE, hF, hG, eg int32
	var eh, hH, ei, ej, bL, s, hI, hJ, bM, hK, hL, hM, ek, el, hN, bN int32
	var hO, hP, hQ, em, aG, hR, en, bO, eo, bP, ep, bQ, eq, hS, er, es int32
	var et, eu, l, hT, w, hU, hV, hW, hX, hY, hZ, h0, ev, h1, h2, h3 int32
	var h4, h5, bR, h6, h7, h8, h9, ia, ib, ew, ic, id, L, ie, ag, G int32
	var ah, ig, ih, ex, ii, ij, ik, ey, il, im, in, io, ip, iq, ir, is int32
	var it, N, iu, n, bS, iv, iw, ix, ez, bT, eA, iy, iz, x, iA, bU int32
	var bV, iB, iC, iD, eB, eC, ai, aH, iE, bW, iF, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, eD, iO, iP, bX, bY, eE, iQ, eF, eG, iR, iS, eH, aI int32
	var iT, bZ, iU, iV, iW, eI, eJ, aJ int32
	var b0, eK, iX, eL, eM, eN, eO, eP, iY int64
	_, _, _, _, _, _, _, _, _ = gv, gE, hC, hD, hE, hF, hR, h1, h6
	aK = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	b2 = 48
	if b1&b2 != b2 {
		goto E
	}
	O = 1
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(eQ-12)))
	if b3 != O<<(uint(0-base.I32_clz(b3-O))%32) {
		aJ = O
		goto i
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if eR&2 != 0 {
		aJ = O
		goto i
	}
	b4 = b1 & 15
	if b4 != 0 {
		goto F
	}
	A = aK
	ci = 0
G:
	if ci|base.B2i32(268435453 < uint32(A)) != 0 {
		aJ = O
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4-8)))
	if uint32(A) <= uint32(e5) {
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6-8)))
	if e7 != 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+9)))
	if e8&64 == 0 {
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	aq = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(fa+56)))
	fb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if fb != j {
		goto H
	}
	aP = aq + 1140
r:
	ff = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if ff != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, j)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	fg = Fn6989(m, j, l0, A)
	a = m.M
	b = m.StepsLeft
	if fg != 0 {
		goto q
	}
	m.StepsLeft = b
	return 0
E:
	m.StepsLeft = b
	return 1
i:
	m.StepsLeft = b
	return aJ
F:
	eS = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	H = eS
	P = aK
	aj = b4
	ak = aK
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(H+aj<<2)))
	if y&1 != 0 {
		goto J
	}
	if y&6 != 0 {
		R = P
		am = ak
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if Q&512 == 0 {
		R = P
		am = ak
		goto s
	}
	if Q&2048 != 0 {
		goto K
	}
	eT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if Q&64 != 0 {
		goto L
	}
	z = eT
M:
	al = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Q&1024 != 0 {
		goto N
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	b9 = (eW + 208) & 255
	if uint32(al) < 2 {
		I = b9
		goto c
	}
	ca = b9
	aN = z + 2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	cb = ca*10 + (eX+208)&255
	cc = aN + 2
	if uint32(cc) < uint32(z+al<<1) {
		ca = cb
		aN = cc
		goto O
	}
	I = cb
c:
	cd = aj - 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if eY&8 != 0 {
		goto P
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(H+cd<<2)+44)))
	ce = e0
Q:
	if ce&255 != 7 {
		goto R
	}
	cf = I + 1
	if uint32(cf) < uint32(P) {
		goto S
	}
	cg = cf
T:
	R = cg
	am = ak + 1
s:
	an = H
	aO = aj
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aO) <= 1 {
		goto V
	}
	ao = an
	ap = aO - 1
W:
	ch = 2
	e3 = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(ch)%32)+ao)))
	if e3 == ch {
		an = ao
		aO = ap
		goto U
	}
	H = ao
	P = R
	aj = ap
	ak = am
	goto I
X:
	A = R
	ci = base.B2i32(uint32(am<<3) < uint32(R))
	goto G
J:
	I = int32(uint32(y) >> 1)
	goto c
K:
	I = int32(uint32(Q) >> 16)
	goto c
L:
	z = y + 8
	goto M
N:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	b5 = (eU - 48) & 255
	if uint32(al) < 2 {
		I = b5
		goto c
	}
	b6 = b5
	aM = z + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	b7 = b6*10 + (eV-48)&255
	b8 = aM + 1
	if uint32(b8) < uint32(z+al) {
		b6 = b7
		aM = b8
		goto Y
	}
	I = b7
	goto c
P:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(H+cd<<1)+36)))
	ce = eZ
	goto Q
R:
	m.StepsLeft = b
	return 1
S:
	cg = P
	goto T
V:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if e1&16 == 0 {
		goto X
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(an)+36))
	ao = e2
	ap = 8
	goto W
q:
	fh = m.G0
	k = fh - 16
	m.G0 = k
	m.StepsLeft = b - 1
	o = Fn3396(m, l0, 29)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto Z
	}
	eI = k
	eJ = o
aa:
	m.G0 = eI + 16
	aJ = base.B2i32(eJ != 0)
	goto i
ab:
	aP = aq + 1148
	goto r
H:
	fc = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if fc != 0 {
		goto ac
	}
ad:
	fe = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if j != fe {
		goto j
	}
	aP = aq + 1156
	goto r
ac:
	fd = *(*int32)(unsafe.Add(a, uint32(ar)+36))
	if j == fd {
		goto ab
	}
	goto ad
Z:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(as)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	ck = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(fm))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fl
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = fj&1999 | 48
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(cl)))
	if B == ck {
		goto k
	}
	S = B & -1048576
	fn = *(*int32)(unsafe.Add(a, uint32(S)))
	if fn == 0 {
		goto ae
	}
	fo = *(*int32)(unsafe.Add(a, uint32(B-8)))
	cm = fo & -4
af:
	fp = *(*int32)(unsafe.Add(a, uint32(cm)))
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fp)+8))))
	if fq == 0 {
		goto k
	}
	fr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(fr)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)+32))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+16)))
	if fs == 1 {
		goto ag
	}
ah:
	fx = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, fx, B, fz)
	a = m.M
	b = m.StepsLeft
k:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cl))), uint32(o))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	fA = *(*int32)(unsafe.Add(a, uint32(at)+12))
	aQ = fA - 16
	co = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if uint32(co) < uint32(A) {
		goto ai
	}
	au = at
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(au)))
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fF)))
	aT = *(*int32)(unsafe.Add(a, uint32(cr)+96))
	cs = cr + 92
	if aT == cs {
		aU = aS
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if cs == fG {
		goto ak
	}
al:
	fI = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ct = fI - 16
	fJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = fJ | 256
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	aU = fL
t:
	fM = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fM
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0 + 44
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fN
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	fO = *(*int32)(unsafe.Add(a, uint32(T)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = fP & 15
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(k)))
	cu = k + 12
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	fS = *(*int32)(unsafe.Add(a, uint32(cv)+40))
	aV = l1
	aW = k
	aX = fS
	aY = l0
	aZ = o
	a0 = T
	a1 = cu
	U = cv
	a2 = fR
	a3 = fQ + 172
	a4 = T | 1
	a5 = T & -1048576
	a6 = T + 16
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 != 0 {
		goto an
	}
	aE = aV
	g = aW
	d3 = aX
	aF = aY
	bH = aZ
	d4 = a0
	F = a1
	d5 = U
	d6 = a3
	d7 = a4
	d8 = a5
	d9 = a6
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(d5)+36))
	if ea != 0 {
		aV = aE
		aW = g
		aX = d3
		aY = aF
		aZ = bH
		a0 = d4
		a1 = F
		U = ea
		a2 = 8
		a3 = d6
		a4 = d7
		a5 = d8
		a6 = d9
		goto am
	}
	hx = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = hx
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	eb = 2
	hy = *(*int32)(unsafe.Add(a, uint32(bJ+bI<<(uint(eb)%32))))
	if hy != eb {
		goto v
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bJ)+80))
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(bJ)+80)) = hz - ec
	hA = *(*int32)(unsafe.Add(a, uint32(g)))
	bK = hA - ec
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		bI = bK
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(F)))
	af = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if af == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if ed == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = ed
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = 0
	ee = -1048576
	hB = *(*int32)(unsafe.Add(a, uint32(v&ee)+32))
	ef = 40
	hC = 48
	hD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hB)+48)), base.Ui32(ef)))
	r = *(*int32)(unsafe.Add(a, uint32(af&ee)+32))
	hE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	hF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(ef)))
	hG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	eg = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if uint32(hG) < uint32(eg) {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	hH = *(*int32)(unsafe.Add(a, uint32(eh)+968))
	if hH != 0 {
		goto a
	}
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if ej == -1 {
		goto ap
	}
	bL = ej
aq:
	if uint32(ei) < uint32(bL) {
		goto a
	}
	s = eh + 832
	hI = 5
	hJ = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(hJ+172)))
	hK = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+968))
	if hL != 0 {
		goto a
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	ek = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+2349)) = uint16(ek)
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2348)) = uint8(el)
	*(*uint8)(unsafe.Add(a, uint32(s)+2351)) = uint8(ek)
	*(*int64)(unsafe.Add(a, uint32(s)+2340)) = base.I64_extend_i32_u(ei) | base.I64_extend_i32_u(bL)<<32
	if hM == el {
		goto ar
	}
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2316)) = uint8(h3)
	h4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+3196))))
	if h4 != 99 {
		goto a
	}
as:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+3196)), uint32(hI))
	h5 = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = *(*int32)(unsafe.Add(a, uint32(h5)+68))
	h6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bR)+1260)), base.Ui32(int32(2))))
	h7 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bR)+1276)), uint32(h7))
	m.StepsLeft = b - 1
	Fn7353(m, bR)
	a = m.M
	b = m.StepsLeft
a:
	h8 = *(*int32)(unsafe.Add(a, uint32(v)+76))
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = h8
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = 16777215
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+80))
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = h9
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(F)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+36))
	*(*int32)(unsafe.Add(a, uint32(F))) = ib
	ew = 8
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	bI = ew
	goto u
ae:
	cm = S + 32
	goto af
ag:
	ft = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+68))
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv+172)))
	if fu != fw {
		goto k
	}
	goto ah
ai:
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fB | 128
	fC = *(*int32)(unsafe.Add(a, uint32(at)+12))
	aR = fC + co<<3
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aR))) = -506806140927
	cp = aR + 8
	cq = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if cp != cq+A<<3 {
		aR = cp
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cq-12))) = A
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = fD
	goto aj
ak:
	fH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if fH != au {
		aU = aS
		goto t
	}
	goto al
an:
	fT = aV
	fU = aW
	c = aX
	fV = aY
	fW = aZ
	p = a0
	cw = a1
	fX = U
	fY = a2
	a7 = 0
	a8 = a3
	a9 = a4
	cx = a5
	cy = a6
	fZ = U + 44
	f0 = U + 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = a7 << 2
	ba = f0 + cz
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	if f&1 != 0 {
		goto av
	}
	if f&6 != 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V&512 == 0 {
		goto w
	}
	if V&2048 != 0 {
		goto aw
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if V&64 != 0 {
		goto ax
	}
	C = f1
ay:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V&1024 != 0 {
		goto az
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	cE = (f4 + 208) & 255
	if uint32(av) < 2 {
		D = cE
		goto d
	}
	cF = cE
	bc = C + 2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	cG = cF*10 + (f5+208)&255
	cH = bc + 2
	if uint32(cH) < uint32(C+av<<1) {
		cF = cG
		bc = cH
		goto aA
	}
	D = cG
d:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(cI-16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cz+fZ)))
	h = int32(uint32(f7) >> 8)
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	cJ = int32(uint32(f9)>>6) & 31
	if uint32(h) < uint32(cJ) {
		goto aB
	}
	ga = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cK = ga + (h-cJ)<<3
aC:
	b0 = *(*int64)(unsafe.Add(a, uint32(cK)))
	cL = cI + D<<3
	eK = *(*int64)(unsafe.Add(a, uint32(cL)))
	if uint64(eK) < 18446743571198377984 {
		goto e
	}
	W = base.I32_wrap_i64(eK)
	aw = W & -1048576
	gb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gb != 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)+8))))
	if gc == 0 {
		goto e
	}
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(W)>>6)&16380-192)))))
	if int32(uint32(gd)>>(uint(int32(uint32(W)>>3))%32))&1 != 0 {
		goto e
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+16)))
	if ge == 1 {
		goto aD
	}
aE:
	gi = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(W&-4096)+4)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gi, W, gk)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(cL))) = b0
	if uint64(b0) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b0)&-1048576)))
	if d == 0 {
		goto b
	}
	E = int32(uint32(f6)>>21) + D
	cM = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if cM != a9 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(E) < uint32(J) {
		goto aF
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)+196))
	cO = gm + J
	if uint32(cO) < uint32(E) {
		goto o
	}
	be = cO
	bf = E + 1
aG:
	if uint32(E) < uint32(J) {
		goto aH
	}
	bg = J
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = bg
	if uint32(bf) < uint32(be) {
		goto aJ
	}
	cP = bf
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = cP - bg
b:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	gG = *(*int32)(unsafe.Add(a, uint32(ax)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH+5))))
	if uint32(gI) <= uint32(h) {
		goto aL
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = int32(uint32(gW)>>6) & 31
	if uint32(h) < uint32(cV) {
		goto aM
	}
	gX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bl = gX + (h-cV)<<3
aN:
	eM = *(*int64)(unsafe.Add(a, uint32(bl)))
	if uint64(eM) < 18446743571198377984 {
		goto f
	}
	Y = base.I32_wrap_i64(eM)
	az = Y & -1048576
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	if gY != 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(az)+32))
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)+8))))
	if gZ == 0 {
		goto f
	}
	g0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az+int32(uint32(Y)>>6)&16380-192)))))
	if int32(uint32(g0)>>(uint(int32(uint32(Y)>>3))%32))&1 != 0 {
		goto f
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	if g1 == 1 {
		goto aO
	}
aP:
	g6 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y&-4096)+4)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, g6, Y, g8)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(bl))) = -523986010112
aQ:
	if c == 0 {
		goto aR
	}
	cW = f & 7
	if cW == 0 {
		goto aS
	}
	if cW == 4 {
		goto aT
	}
	bo = f * -1640531527
x:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cZ = -2
	c0 = bo * -1640531527
	if uint32(c0) <= 1 {
		goto aU
	}
	aA = c0 & cZ
aV:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	c2 = int32(uint32(aA) >> (uint(c1) % 32))
	c3 = c2 << 2
	bp = Z + c3
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		aB = bp
		goto p
	}
	c4 = 32 - c1
	if Z != 0 {
		goto aW
	}
	c5 = 0
aX:
	c6 = Z + c5<<2
	if aA == bq&-2 {
		goto aY
	}
aZ:
	c8 = -1
	c9 = int32(int64(c8<<(uint(c4)%32)) ^ int64(c8))
	da = c9 & (c2 + 1)
	br = Z + da<<2
	db = *(*int32)(unsafe.Add(a, uint32(br)))
	if db == 0 {
		aB = br
		goto p
	}
	bs = 2
	bt = da
	dc = br
	bu = db
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == bu&-2 {
		goto a1
	}
a2:
	df = (bs + bt) & c9
	bv = Z + df<<2
	dg = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dg != 0 {
		bs = bs + 1
		bt = df
		dc = bv
		bu = dg
		goto a0
	}
	aB = bv
p:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
a3:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dj = 1
	dk = hh - dj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dk
	eN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bx = dj << (uint(32-base.I32_wrap_i64(eN)&255) % 32)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa != 0 {
		goto a4
	}
	ab = 0
a5:
	if base.B2i32(uint32(ab) < 5)|base.B2i32(uint32(int32(uint32(ab)>>2)) < uint32(dk))|base.B2i32(1073741823 < uint32(ab)) != 0 {
		goto y
	}
	ac = int32(uint32(ab) >> 1)
	m.StepsLeft = b - 1
	ad = Fn1061(m, ac<<3)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto y
	}
	dl = ac - 1
	dm = 7
	dn = ac & dm
	by = ac << 2
	if uint32(dl) < uint32(dm) {
		goto a6
	}
	i = ad
	do = ac & 536870904
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	u = i + by
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	dp = 4
	*(*int32)(unsafe.Add(a, uint32(i+dp))) = e
	*(*int32)(unsafe.Add(a, uint32(u+dp))) = e
	bz = 8
	*(*int32)(unsafe.Add(a, uint32(i+bz))) = e
	*(*int32)(unsafe.Add(a, uint32(u+bz))) = e
	dq = 12
	*(*int32)(unsafe.Add(a, uint32(i+dq))) = e
	*(*int32)(unsafe.Add(a, uint32(u+dq))) = e
	dr = 16
	*(*int32)(unsafe.Add(a, uint32(i+dr))) = e
	*(*int32)(unsafe.Add(a, uint32(u+dr))) = e
	ds = 20
	*(*int32)(unsafe.Add(a, uint32(i+ds))) = e
	*(*int32)(unsafe.Add(a, uint32(u+ds))) = e
	dt = 24
	*(*int32)(unsafe.Add(a, uint32(i+dt))) = e
	*(*int32)(unsafe.Add(a, uint32(u+dt))) = e
	du = 28
	*(*int32)(unsafe.Add(a, uint32(i+du))) = e
	*(*int32)(unsafe.Add(a, uint32(u+du))) = e
	bA = i + 32
	dv = do - bz
	if dv != 0 {
		i = bA
		do = dv
		goto a7
	}
	if dn == 0 {
		goto a8
	}
	dw = bA
	dx = bA + by
a9:
	bB = dw
	bC = dx
	dy = dn
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = dz
	*(*int32)(unsafe.Add(a, uint32(bC))) = dz
	dA = 4
	dB = dy - 1
	if dB != 0 {
		bB = bB + dA
		bC = bC + dA
		dy = dB
		goto ba
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(base.I32_clz(dl)) | eN&-256 + 256
	if aa != 0 {
		goto bb
	}
bc:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
y:
	eO = 2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eO
	*(*int64)(unsafe.Add(a, uint32(c))) = eO
aR:
	K = *(*int32)(unsafe.Add(a, uint32(ba)))
	switch K & 7 {
	case 0, 4:
		goto bd
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(ba))) = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	hw = *(*int32)(unsafe.Add(a, uint32(d1)+80))
	*(*int32)(unsafe.Add(a, uint32(d1)+80)) = hw + 1
w:
	d2 = a7 + 1
	if d2 != fY {
		a7 = d2
		goto au
	}
	aE = fT
	g = fU
	d3 = c
	aF = fV
	bH = fW
	d4 = p
	F = cw
	d5 = fX
	d6 = a8
	d7 = a9
	d8 = cx
	d9 = cy
	goto ao
av:
	D = int32(uint32(f) >> 1)
	goto d
aw:
	D = int32(uint32(V) >> 16)
	goto d
ax:
	C = f + 8
	goto ay
az:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cA = (f2 - 48) & 255
	if uint32(av) < 2 {
		D = cA
		goto d
	}
	cB = cA
	bb = C + 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cC = cB*10 + (f3-48)&255
	cD = bb + 1
	if uint32(cD) < uint32(C+av) {
		cB = cC
		bb = cD
		goto be
	}
	D = cC
	goto d
aB:
	cK = cy + h<<3
	goto aC
aD:
	gf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+68))
	gh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if gg != gh {
		goto e
	}
	goto aE
aS:
	hc = *(*int32)(unsafe.Add(a, uint32(f)))
	cX = 192
	if hc&cX == cX {
		goto bf
	}
	cY = 20
bg:
	hd = *(*int32)(unsafe.Add(a, uint32(f+cY)))
	bo = hd
	goto x
bh:
	ha = m.G0
	t = ha - 1056
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 8579281
	bn = t + 32
	m.StepsLeft = b - 1
	Fn3720(m, bn, 8452071, t+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	hb = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, hb, 8631474, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bn
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if gn != 1 {
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cx)))
	if gp != 0 {
		goto b
	}
	if cM != 0 {
		goto bi
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = a9
	gr = *(*int32)(unsafe.Add(a, uint32(d)+172))
	gs = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(gr) < uint32(gs) {
		goto b
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if gt == 0 {
		goto bk
	}
bl:
	q = *(*int32)(unsafe.Add(a, uint32(d)+256))
	cR = *(*int32)(unsafe.Add(a, uint32(q)+144))
	gw = *(*int32)(unsafe.Add(a, uint32(cR)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+968))
	if gx == 3 {
		goto z
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+204))
	if gy != 99 {
		goto z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bh = gA - 1
	cS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(cS) <= uint32(bh) {
		goto bm
	}
	gB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+bh<<2)))
	*(*int32)(unsafe.Add(a, uint32(q)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(q))) = gC - -1048576
	gD = *(*int32)(unsafe.Add(a, uint32(cR)))
	bi = *(*int32)(unsafe.Add(a, uint32(gD)+68))
	gE = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bi)+1260)), base.Ui32(int32(1))))
	gF = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bi)+1276)), uint32(gF))
	m.StepsLeft = b - 1
	Fn7353(m, bi)
	a = m.M
	b = m.StepsLeft
z:
	goto b
aF:
	cN = E + 1
	if uint32(cN) < uint32(J) {
		goto o
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)+196))
	be = gl + J
	bf = cN
	goto aG
aH:
	bg = E
	goto aI
aJ:
	cP = be
	goto aK
bi:
	m.StepsLeft = b - 1
	gq = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if gq == 0 {
		goto bh
	}
	goto bj
bk:
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(cQ)
	gu = *(*int32)(unsafe.Add(a, uint32(d)+252))
	gv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(gu)+2284)), base.Ui32(cQ)))
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn10874(m, bh, cS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	iX = int64(*(*uint32)(unsafe.Add(a, uint32(cT)+76)))
	gJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cU = int32(uint32(gJ)>>6) & 31
	if uint32(h) < uint32(cU) {
		goto bn
	}
	gK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = gK + (h-cU)<<3
bo:
	eL = *(*int64)(unsafe.Add(a, uint32(bj)))
	if uint64(eL) < 18446743571198377984 {
		goto g
	}
	X = base.I32_wrap_i64(eL)
	ay = X & -1048576
	gL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gL != 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	if gM == 0 {
		goto g
	}
	gN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(gN)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto g
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	if gO == 1 {
		goto bp
	}
bq:
	gT = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gT, X, gV)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(bj))) = iX | -541165879296
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = h
	goto aQ
bn:
	bj = p + h<<3 + 16
	goto bo
bp:
	gP = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+68))
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR+172)))
	if gQ != gS {
		goto g
	}
	goto bq
aM:
	bl = p + h<<3 + 16
	goto aN
aO:
	g2 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+68))
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+172)))
	if g3 != g5 {
		goto f
	}
	goto aP
aT:
	g9 = *(*int32)(unsafe.Add(a, uint32(f^4)+8))
	bo = g9
	goto x
bf:
	cY = 28
	goto bg
aU:
	aA = cZ
	goto aV
aW:
	c5 = int32(1) << (uint(c4) % 32)
	goto aX
A:
	if dh&1 == 0 {
		aB = bw
		goto p
	}
	di = 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = di
	hg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hg + di
	goto a3
aY:
	c7 = *(*int32)(unsafe.Add(a, uint32(c3+c6)))
	he = *(*int32)(unsafe.Add(a, uint32(c7&-8+c7&7<<2)+4))
	if he == f {
		bw = bp
		dh = bq
		goto A
	}
	goto aZ
a1:
	dd = 2
	de = *(*int32)(unsafe.Add(a, uint32(c6+bt<<(uint(dd)%32))))
	hf = *(*int32)(unsafe.Add(a, uint32(de&-8+de&7<<(uint(dd)%32))+4))
	if hf == f {
		bw = dc
		dh = bu
		goto A
	}
	goto a2
a4:
	ab = bx
	goto a5
a6:
	dw = ad
	dx = by + ad
	goto a9
bb:
	aC = aa
	bD = aa + bx<<2
	dC = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 2 <= uint32(dD) {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	dW = 4
	dX = dC + 1
	if bx != dX {
		aC = aC + dW
		bD = bD + dW
		dC = dX
		goto br
	}
	goto bc
bs:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dF = 32 - dE
	dG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dH = dD & -2
	dI = int32(uint32(dH) >> (uint(dE) % 32))
	dJ = 2
	aD = dG + dI<<(uint(dJ)%32)
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(dK) < uint32(dJ) {
		goto bu
	}
	dM = -1
	bE = 1
	dN = aD
	dO = dI
	dP = dK
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP | bF
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dR = (bE + dO) & int32(int64(dM<<(uint(dF)%32))^int64(dM))
	dS = dR << 2
	bG = dQ + dS
	dT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(bF) < uint32(dT) {
		bE = bE + bF
		dN = bG
		dO = dR
		dP = dT
		goto bv
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dU = bG
	dV = dQ + int32(1)<<(uint(32-hi)%32)<<2 + dS
bw:
	*(*int32)(unsafe.Add(a, uint32(dU))) = dH
	hj = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = hj
	goto bt
bu:
	if dG != 0 {
		goto bx
	}
	dL = 0
by:
	dU = aD
	dV = aD + dL<<2
	goto bw
bx:
	dL = int32(1) << (uint(dF) % 32)
	goto by
bd:
	dY = K & -8
	ae = K & -1048576
	hk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hk == 0 {
		goto bz
	}
	hl = *(*int32)(unsafe.Add(a, uint32(dY-8)))
	dZ = hl & -4
bA:
	hm = *(*int32)(unsafe.Add(a, uint32(dZ)))
	hn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hm)+8))))
	if hn == 0 {
		goto l
	}
	ho = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(ho)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+16)))
	if hp == 1 {
		goto bB
	}
bC:
	ht = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ht, dY, hv)
	a = m.M
	b = m.StepsLeft
	goto l
bz:
	dZ = ae + 32
	goto bA
bB:
	hq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+68))
	hs = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hr != hs {
		goto l
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5469(m, aF, F, g)
	a = m.M
	b = m.StepsLeft
	ic = *(*int32)(unsafe.Add(a, uint32(g)+12))
	id = *(*int32)(unsafe.Add(a, uint32(aE)))
	L = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ie & -5
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if G == 0 {
		N = ag
		goto m
	}
	ah = G & -1048576
	ig = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ig == 0 {
		goto bE
	}
	ih = *(*int32)(unsafe.Add(a, uint32(G-8)))
	ex = ih & -4
bF:
	ii = *(*int32)(unsafe.Add(a, uint32(ex)))
	ij = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ii)+8))))
	if ij == 0 {
		N = ag
		goto m
	}
	ik = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(G)>>6)&16380-192)))))
	if int32(uint32(ik)>>(uint(int32(uint32(G)>>3))%32))&1 != 0 {
		N = ag
		goto m
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+16)))
	if il == 1 {
		goto bG
	}
bH:
	iq = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(G&-4096)+4)))
	is = *(*int32)(unsafe.Add(a, uint32(ir<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, iq, G, is)
	a = m.M
	b = m.StepsLeft
	it = *(*int32)(unsafe.Add(a, uint32(g)))
	N = it
m:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = ic
	iu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = iu&-16 | ag
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 1 < uint32(N) {
		goto n
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bS)+36))
	if iv != 0 {
		goto n
	}
	if N == 1 {
		goto bI
	}
bJ:
	ix = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ez = ix - 16
	bT = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(n)))
	iy = *(*int32)(unsafe.Add(a, uint32(eA)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(iz+5))))
	if bT == x {
		goto n
	}
	if uint32(x) < uint32(bT) {
		goto bK
	}
	bX = ez
	bY = eA
bL:
	eE = *(*int32)(unsafe.Add(a, uint32(bX)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	eF = int32(uint32(iQ)>>6) & 31
	if uint32(x) <= uint32(eF) {
		aI = 0
		goto B
	}
	eG = x - eF
	iR = *(*int32)(unsafe.Add(a, uint32(bY)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if iS != 25358736 {
		goto bM
	}
bN:
	eH = 3
	aI = int32(uint32(int32(1)<<(uint(0-base.I32_clz(eG<<(uint(eH)%32)+15))%32))>>(uint(eH)%32)) - 2
B:
	if uint32(aI) < uint32(eE) {
		goto bO
	}
	bZ = bX
bP:
	iY = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	if iY == 1 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = x
bR:
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = 16777215
n:
	iV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iW
	eI = g
	eJ = bH
	goto aa
v:
	goto bD
ap:
	bL = eg
	goto aq
ar:
	hN = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = *(*int32)(unsafe.Add(a, uint32(hN)+68))
	if bN != bM {
		goto C
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bM)+112))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+968))
	if hP&-2 == 2 {
		goto C
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bN)+112))
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(hQ)+3668)) = uint8(em)
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+112))
	hR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aG)+4020)), base.Ui32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aG)+944))
	if en == 0 {
		goto D
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aG)+940))
	eo = en << 2
	bP = eo - 4
	ep = 28
	if bP&ep != ep {
		goto bS
	}
	eu = bO
bT:
	if uint32(bP) < 28 {
		goto D
	}
	l = eu
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l)))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(hT)+2316)) = uint8(w)
	hU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*uint8)(unsafe.Add(a, uint32(hU)+2316)) = uint8(w)
	hV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*uint8)(unsafe.Add(a, uint32(hV)+2316)) = uint8(w)
	hW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*uint8)(unsafe.Add(a, uint32(hW)+2316)) = uint8(w)
	hX = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*uint8)(unsafe.Add(a, uint32(hX)+2316)) = uint8(w)
	hY = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*uint8)(unsafe.Add(a, uint32(hY)+2316)) = uint8(w)
	hZ = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*uint8)(unsafe.Add(a, uint32(hZ)+2316)) = uint8(w)
	h0 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	*(*uint8)(unsafe.Add(a, uint32(h0)+2316)) = uint8(w)
	ev = l + 32
	if ev != bO+eo {
		l = ev
		goto bU
	}
D:
	h1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aG)+4020)), base.Ui32(int32(1))))
	h2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+3196))))
	if h2 == 99 {
		goto as
	}
	goto a
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	bQ = bO
	eq = 0 - (int32(uint32(bP)>>2)+1)&7
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(hS)+2316)) = uint8(er)
	es = bQ + 4
	et = eq + er
	if et != 0 {
		bQ = es
		eq = et
		goto bV
	}
	eu = es
	goto bT
bE:
	ex = ah + 32
	goto bF
bG:
	im = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+68))
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io+172)))
	if in != ip {
		N = ag
		goto m
	}
	goto bH
bI:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+44)))
	if iw&16 == 0 {
		goto n
	}
	goto bJ
bK:
	iA = m.G1
	bU = x << 3
	bV = x
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(n)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	eB = int32(uint32(iD)>>6) & 31
	if uint32(bV) < uint32(eB) {
		goto bX
	}
	eC = iB - eB<<3
bY:
	eP = *(*int64)(unsafe.Add(a, uint32(eC+bU)))
	if uint64(eP) < 18446743571198377984 {
		goto h
	}
	ai = base.I32_wrap_i64(eP)
	aH = ai & -1048576
	iE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if iE != 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	iF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)+8))))
	if iF == 0 {
		goto h
	}
	iG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH+int32(uint32(ai)>>6)&16380-192)))))
	if int32(uint32(iG)>>(uint(int32(uint32(ai)>>3))%32))&1 != 0 {
		goto h
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+16)))
	if iH == 1 {
		goto bZ
	}
b0:
	iL = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(ai&-4096)+4)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, iL, ai, iN)
	a = m.M
	b = m.StepsLeft
h:
	eD = bV + 1
	if bT != eD {
		bU = bU + 8
		bV = eD
		goto bW
	}
	iO = *(*int32)(unsafe.Add(a, uint32(n)))
	iP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bX = iP - 16
	bY = iO
	goto bL
bX:
	eC = n + 16
	goto bY
bZ:
	iI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+68))
	iK = *(*int32)(unsafe.Add(a, uint32(iA+172)))
	if iJ != iK {
		goto h
	}
	goto b0
bM:
	if uint32(eG) < 7 {
		aI = 6
		goto B
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn6991(m, n, aF, eE, aI)
	a = m.M
	b = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = iT - 16
	goto bP
bQ:
	iU = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = iU
	goto bR
}
func Fn7838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var eZ, b, cf, Y, cg, aS, ch, e0, e1, e2, Z, ci, aT, aU, e3, k int32
	var cj, e4, d, ck, cl, e5, aV, cm, p, aa, aW, e6, aX, cn, ab, aY int32
	var e7, co, aZ, e8, a0, cp, a1, a2, cq, q, i, a3, e9, cr, fa, x int32
	var cs, ct, cu, cv, fb, cw, cx, fc, cy, fd, a4, cz, fe, cA, cB, cC int32
	var cD, cE, a5, ff, cF, ac, fg, cG, ad, fh, cH, cI, ae, af, fi, cJ int32
	var fj, fk, fl, fm, fn, fo, cK, cL, cM, cN, fp, fq, ag, fr, l, cO int32
	var cP, fs, ft, cQ, ah, ai, aj, a6, fu, a7, cR, cS, cT, fv, e, cU int32
	var cV, fw, a8, cW, E, ak, a9, fx, F, cX, ba, cY, bb, cZ, fy, f int32
	var c0, c1, fz, bc, c2, bd, al, be, fA, am, bf, fB, an, fC, c3, c4 int32
	var c5, c6, bg, c7, bh, ao, c8, j, bi, bj, c9, bk, da, ap, bl, bm int32
	var fD, fE, db, fF, fG, y, fH, fI, dc, dd, de, fJ, df, dg, dh, di int32
	var fK, dj, dk, bn, fL, dl, dm, fM, fN, dn, do, bo, dp, aq, fO, dq int32
	var dr, ds, dt, fP, du, fQ, fR, bp, ar, bq, fS, br, bs, bt, dv, bu int32
	var dw, as, n int32
	var r, dx, z, fT, fU, fV, fW, dy, dz, dA, dB, fX, dC, dD, G, bv int64
	var dE, dF, g, bw, bx, A, by, dG, dH, dI, at, au, bz, dJ, fY, fZ int64
	var H, dK, dL, bA, dM, dN, dO, s, dP, dQ, f0, bB, f1, dR, dS, t int64
	var I, bC, dT, dU, bD, dV, J, dW, K, bE, dX, dY, dZ, d0, L, bF int64
	var d1, d2, bG, bH, bI, d3, f2, f3, f4, f5, f6, f7, f8, d4, f9, d5 int64
	var N, O, av, aw, P, bJ, d6, d7, bK, ax, bL, bM, B, bN, d8, d9 int64
	var ea, ay, az, bO, eb, ga, gb, Q, ec, ed, bP, ee, ef, eg, u, eh int64
	var ei, gc, bQ, gd, ej, ek, aA, R, bR, el, em, o, bS, bT, bU, C int64
	var bV, en, eo, ep, aB, aC, bW, eq, ge, gf, S, er, es, bX, et, eu int64
	var ev, v, ew, ex, gg, bY, gh, ey, ez, bZ, T, b0, eA, eB, U, b1 int64
	var eC, eD, eE, aD, aE, gi, gj, eF, gk, gl, gm, aF, aG, aH, aI, b2 int64
	var eG, b3, eH, eI, eJ, eK, h, eL, b4, w, D, b5, aJ, aK, V, eM int64
	var b6, eN, eO, eP, eQ, eR, eS, eT, gn, gp, gq, gr, gs, gt, gu, gv int64
	var eU, eV, eW, b7, aL, gw, b8, W, b9, eX, eY, aM, X, ca, cb, cc int64
	var cd, ce, aN, aO, aP, aQ, aR int64
	_, _, _ = e5, fw, fz
	eZ = m.G0
	b = eZ - 256
	m.G0 = b
	if 5 <= l9 {
		goto n
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
o:
	ch = 0
	m.StepsLeft = c - 1
	e0 = Fn7839(m, l0, l1, l2, l3, l4, l5, l6, l8, l9, l10, b)
	a = m.M
	c = m.StepsLeft
	if e0 == ch {
		n = ch
		goto d
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fW = *(*int64)(unsafe.Add(a, uint32(b)))
	c5 = e1
	c6 = e2
	aF = fT
	aG = fV
	aH = fU
	aI = fW
p:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if base.B2i32(c5&1 == 0)|base.B2i32(l9 == 4) != 0 {
		as = bg
		aN = aF
		aO = aI
		aP = aG
		aQ = b2
		aR = aH
		goto g
	}
	c7 = 5
	if c7 <= l9 {
		goto q
	}
	bh = l9
r:
	if bh <= l7 {
		as = bg
		aN = aF
		aO = aI
		aP = aG
		aQ = b2
		aR = aH
		goto g
	}
	ao = 1
	eG = *(*int64)(unsafe.Add(a, uint32(l1)))
	if eG < 0 {
		goto s
	}
	b3 = 1
	if base.B2i32(eG == 0) == 0 {
		goto t
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eH < 0 {
		goto u
	}
	if base.B2i32(eH == 0) == 0 {
		goto v
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if eI < 0 {
		goto w
	}
	if base.B2i32(eI == 0) == 0 {
		goto x
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if eJ < 0 {
		j = ao
		h = -1
		goto c
	}
	if eJ != 0 {
		j = -1
		h = 1
		goto c
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if 0 <= eK {
		goto y
	}
	c8 = 1
z:
	j = c8
	h = eK>>63 | 1
c:
	bi = l4 + 12
	bj = b + 188
	c9 = b + 128
	bk = b + 120
	da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ap = bh
	bl = bg
	b4 = aF
	w = aI
	D = aG
	b5 = b2
	aJ = aH
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(l7 == 4)|base.B2i32(ap != 5) == 0 {
		goto B
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	switch ap - 3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	eO = h + aJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	eP = D
	eQ = eO
E:
	eR = eP
	eS = w
	eT = eQ
F:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	m.StepsLeft = c - 1
	fD = Fn7809(m, l0, l6, l4, b+112, bm, b+96)
	a = m.M
	c = m.StepsLeft
	if fD == bm {
		goto G
	}
	gn = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = gq
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fE
	gr = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gr
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fF == db {
		goto H
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dr
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	ds = b + 176
	dt = b + 216
	m.StepsLeft = c - 1
	fP = Fn8284(m, l0, l5, ds, dt)
	a = m.M
	c = m.StepsLeft
	if fP == dr {
		goto j
	}
	du = 0
	m.StepsLeft = c - 1
	fQ = Fn8292(m, l0, dt, l5, ds, du, b+160)
	a = m.M
	c = m.StepsLeft
	if fQ == du {
		goto j
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bp = fR
	b8 = gw
I:
	ar = da - bp
	if base.B2i32(0 < bp) != base.B2i32(ar < da) {
		goto a
	}
	W = eL - b8
	bq = base.B2i32(W < eL) ^ base.B2i32(0 < b8)
	if ar < 0 {
		goto J
	}
	if bq != 0 {
		goto a
	}
	br = ar
	aM = W
K:
	X = 0
	bs = 0
	if aM == X {
		goto L
	}
	bt = base.B2i32(X < aM) - base.B2i32(aM < X)
M:
	dv = 0
	if base.B2i32(dv < bt)-base.B2i32(bt < dv) == j {
		as = bl
		aN = b4
		aO = w
		aP = D
		aQ = b5
		aR = aJ
		goto g
	}
	bu = bs
	ca = eR
	cb = X
	cc = eS
	cd = eT
	ce = X
N:
	dw = ap - 1
	if l7 < dw {
		ap = dw
		bl = bu
		b4 = ce
		w = cc
		D = ca
		b5 = cb
		aJ = cd
		goto A
	}
	as = bu
	aN = ce
	aO = cc
	aP = ca
	aQ = cb
	aR = cd
g:
	*(*int32)(unsafe.Add(a, uint32(l11)+44)) = c6
	*(*int32)(unsafe.Add(a, uint32(l11)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(l11)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l11)+24)) = aN
	*(*int64)(unsafe.Add(a, uint32(l11)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(l11)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l11))) = aO
	n = 1
d:
	m.G0 = b + 256
	m.StepsLeft = c
	return n
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gk = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	gl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gm = *(*int64)(unsafe.Add(a, uint32(l1)))
	c5 = c3
	c6 = c4
	aF = eF
	aG = gl
	aH = gk
	aI = gm
	goto p
e:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
	m.StepsLeft = c - 1
	e9 = Fn7809(m, l0, l6, l4, l1, a3, b+148)
	a = m.M
	c = m.StepsLeft
	if e9 == a3 {
		goto O
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cr
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l4)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = f5
	fa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f6 = *(*int64)(unsafe.Add(a, uint32(l4)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l4)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l4)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = f8
	cs = x - 1969
	ct = base.I32_div_s(cs, int32(4))
	cu = x - 1601
	cv = base.I32_div_s(cu, int32(400))
	fb = base.I32_rem_s(x, int32(100))
	if fb != 0 {
		goto P
	}
	cw = 15
Q:
	if x&cw != 0 {
		goto R
	}
	cx = 25534708
S:
	fc = *(*int32)(unsafe.Add(a, uint32(fa<<2+cx-4)))
	cy = x - 1901
	fd = base.I32_div_s(cy, int32(-100))
	a4 = 31
	cz = 100
	fe = base.I32_rem_s(cy, cz)
	cA = 2
	d4 = 86400000
	f9 = base.I64_div_u_s(base.I64_extend_i32_s(cr+(ct+(cv+(fc+(i+x*365))+fd))+(cu-cv*400)>>(uint(a4)%32)+int32(uint32(fe)>>(uint(a4)%32))+(cs-ct<<(uint(cA)%32))>>(uint(a4)%32)-719051)*d4+46387767571200000, d4)
	cB = 3
	cC = base.I32_wrap_i64(f9)<<(uint(cA)%32) | cB
	cD = 146097
	cE = base.I32_div_u_s(cC, cD)
	d5 = base.I64_extend_i32_u(cC-cE*cD|cB) * 2939745
	a5 = base.I32_wrap_i64(d5)
	ff = base.B2i32(3598247879 < uint32(a5))
	cF = cE*cz + base.I32_wrap_i64(int64(uint64(d5)>>32)) + ff
	ac = cF - 1468000
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	fg = base.I32_div_u_s(a5, int32(11758980))
	cG = 2141
	ad = fg*cG + 132377
	fh = base.I32_div_u_s(ad&65535, cG)
	cH = fh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cH
	cI = int32(uint32(ad) >> 16)
	if 3598247879 < uint32(a5) {
		goto T
	}
	ae = cI
U:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	if uint32(cF-1196180) < 547580 {
		goto b
	}
	if ac < 0 {
		goto V
	}
	if ac != 275760 {
		goto f
	}
	if af == 9 {
		goto W
	}
	if ae < 9 {
		goto b
	}
f:
	cK = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, cK, 1)
	a = m.M
	c = m.StepsLeft
	n = cK
	goto d
h:
	q = 0
	i = -1
	goto e
X:
	fX = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dC = fX * 86400
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	G = dC + dD
	aT = base.B2i32(dC < 0) ^ base.B2i32(G < dD)
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if 1000000000 <= aU {
		goto Y
	}
	if aT != 0 {
		goto a
	}
	k = aU
	g = G
Z:
	cj = b + 216
	e4 = m.G0
	d = e4 - 96
	m.G0 = d
	ck = l9 - 5
	if 7 <= uint32(ck) {
		goto aa
	}
	bw = *(*int64)(unsafe.Add(a, uint32(ck<<3)+uint32(_consts[47])))
	bx = base.I64_extend_i32_u(l8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bw * bx
	A = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(int64(uint64(bw)>>(uint(A)%64))*bx+int64(uint64(bw&4227857385*bx)>>(uint(A)%64))) >> (uint(A) % 64))
	by = 1000000000
	dG = g * by
	dH = dG + base.I64_extend_i32_s(k)
	*(*int64)(unsafe.Add(a, uint32(d))) = dH
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(dH) < uint64(dG))) + (base.I64_extend_i32_s(k>>31) + g>>63&-1000000000 + int64(uint64(int64(uint64(g)>>(uint(A)%64))*by+int64(uint64(g&4294967295*by)>>(uint(A)%64)))>>(uint(A)%64)))
	cl = d - -64
	m.StepsLeft = c - 1
	Fn8051(m, cl, d, d+16, l10)
	a = m.M
	c = m.StepsLeft
	dI = 0
	at = *(*int64)(unsafe.Add(a, uint32(d)+16))
	au = *(*int64)(unsafe.Add(a, uint32(d)+64))
	bz = at * au
	if bz != dI {
		goto ab
	}
	dJ = dI
ac:
	fY = *(*int64)(unsafe.Add(a, uint32(d)+24))
	fZ = *(*int64)(unsafe.Add(a, uint32(d)+72))
	H = 32
	dK = int64(uint64(at) >> (uint(H) % 64))
	dL = int64(uint64(au) >> (uint(H) % 64))
	bA = 4294967295
	dM = at & bA
	dN = au & bA
	dO = int64(uint64(dM*dN)>>(uint(H)%64)) + dM*dL
	s = fY*au + at*fZ + dK*dL + int64(uint64(dO)>>(uint(H)%64)) + int64(uint64(dN*dK+dO&bA)>>(uint(H)%64))
	e5 = base.B2i32(s < 0)
	if s < 0 {
		goto ad
	}
	dP = s
ae:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dP
	if s < 0 {
		goto af
	}
	dQ = bz
ag:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dQ
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, cl, d+48, d+32)
	a = m.M
	c = m.StepsLeft
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	bB = s >> 63
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+80))
	dR = bB ^ f1 - bB
	aV = base.I32_wrap_i64(dR)
	if aV < 0 {
		goto ah
	}
	cm = aV
ai:
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = cm
	dS = 63
	*(*int64)(unsafe.Add(a, uint32(cj))) = bB ^ f0 + int64(uint64(s)>>(uint(dS)%64)) + dR<<32>>(uint(dS)%64)
	m.G0 = d + 96
	p = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aa = p - k
	if base.B2i32(aa < p) != base.B2i32(0 < k) {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	I = t - g
	aW = base.B2i32(I < t) ^ base.B2i32(0 < g)
	if aa < 0 {
		goto aj
	}
	if aW != 0 {
		goto a
	}
	aX = aa
	bD = I
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ab = cn + aX
	if base.B2i32(aX < 0) != base.B2i32(ab < cn) {
		goto a
	}
	dV = 0
	J = base.I64_div_s(t+base.I64_extend_i32_u(base.B2i32(0 < p)&base.B2i32(t < dV)), int64(86400))
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	K = dW + bD
	aY = base.B2i32(bD < dV) ^ base.B2i32(K < dW)
	if 1000000000 <= ab {
		goto al
	}
	if aY != 0 {
		goto a
	}
	co = ab
	dZ = K
am:
	if 5 < l7 {
		goto an
	}
	d0 = J * 86400
	L = t - d0
	aZ = base.B2i32(0 < d0) ^ base.B2i32(L < t)
	if p < 0 {
		goto ao
	}
	if aZ != 0 {
		goto l
	}
	a0 = p
	bG = J
	bH = L
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bH
	bI = 0
	cp = base.B2i32(g < bI)
	a1 = 0
	d3 = base.I64_div_s(g+base.I64_extend_i32_u(cp&base.B2i32(k != a1)), int64(86400))
	if g == bI {
		goto ap
	}
	a2 = base.B2i32(bI < g) - cp
aq:
	cq = 0
	c3 = base.B2i32(base.B2i32(d3 < J)-base.B2i32(J < d3) == base.B2i32(cq < a2)-base.B2i32(a2 < cq))
	c4 = 0
	eF = bG
	goto k
ar:
	Z = 1
	if base.B2i32(dx == 0) == 0 {
		q = Z
		i = Z
		goto e
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dy < 0 {
		goto h
	}
	if dy != 0 {
		q = Z
		i = 1
		goto e
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if dz < 0 {
		goto h
	}
	if dz != 0 {
		q = Z
		i = 1
		goto e
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if dA < 0 {
		q = 0
		i = -1
		goto e
	}
	ci = 1
	if dA != 0 {
		q = ci
		i = ci
		goto e
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	q = base.B2i32(0 <= dB)
	i = base.I32_wrap_i64(dB>>63) | 1
	goto e
n:
	cf = *(*int32)(unsafe.Add(a, uint32(l5)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	if cf != 0 {
		goto as
	}
	cg = Y
at:
	if cg != 0 {
		goto o
	}
	if cf == 0 {
		goto X
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 0 <= dx {
		goto ar
	}
	goto h
as:
	cg = base.B2i32(l9 == 5)
	goto at
Y:
	bv = G + 1
	e3 = base.B2i32(bv < G)
	if aT|e3 != 0 {
		goto a
	}
	if bv < G {
		goto au
	}
	dE = bv
av:
	if aT != 0 {
		goto aw
	}
	dF = dE
ax:
	k = aU - 1000000000
	g = dF
	goto Z
au:
	dE = 0
	goto av
aw:
	dF = 1
	goto ax
aa:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dJ = -1
	goto ac
ad:
	dP = dJ - s
	goto ae
af:
	dQ = 0 - bz
	goto ag
ah:
	cm = aV + 1000000000
	goto ai
aj:
	bC = I - 1
	e6 = base.B2i32(I <= bC)
	if aW|e6 != 0 {
		goto a
	}
	if I <= bC {
		goto ay
	}
	dT = bC
az:
	if aW != 0 {
		goto aA
	}
	dU = dT
aB:
	aX = aa + 1000000000
	bD = dU
	goto ak
ay:
	dT = 0
	goto az
aA:
	dU = -1
	goto aB
al:
	bE = K + 1
	e7 = base.B2i32(bE < K)
	if aY|e7 != 0 {
		goto a
	}
	if bE < K {
		goto aC
	}
	dX = bE
aD:
	if aY != 0 {
		goto aE
	}
	dY = dX
aF:
	co = ab - 1000000000
	dZ = dY
	goto am
aC:
	dX = 0
	goto aD
aE:
	dY = 1
	goto aF
l:
	goto a
an:
	a0 = p
	bG = 0
	bH = t
	goto m
ao:
	bF = L - 1
	e8 = base.B2i32(L <= bF)
	if aZ|e8 != 0 {
		goto l
	}
	if L <= bF {
		goto aG
	}
	d1 = bF
aH:
	if aZ != 0 {
		goto aI
	}
	d2 = d1
aJ:
	a0 = p + 1000000000
	bG = J
	bH = d2
	goto m
aG:
	d1 = 0
	goto aH
aI:
	d2 = -1
	goto aJ
ap:
	a2 = base.B2i32(a1 < k) - base.B2i32(k < a1)
	goto aq
O:
	n = 0
	goto d
P:
	cw = 3
	goto Q
R:
	cx = 25534656
	goto S
T:
	ae = cI - 12
	goto U
b:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	cM = b + 176
	cN = b + 216
	m.StepsLeft = c - 1
	fp = Fn8284(m, l0, l5, cM, cN)
	a = m.M
	c = m.StepsLeft
	if fp != 0 {
		goto aK
	}
aL:
	n = 0
	goto d
V:
	if ac != -271821 {
		goto f
	}
	fi = base.B2i32(af == 4)
	if fi&base.B2i32(cH == 19) == 0 {
		goto aM
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if fj != 0 {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fk != 0 {
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if fl != 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if fm != 0 {
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fn != 0 {
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fo != 0 {
		goto b
	}
	goto f
aM:
	if af == 4 {
		goto aN
	}
	cJ = base.B2i32(3 < ae)
aO:
	if cJ != 0 {
		goto b
	}
	goto f
aN:
	cJ = base.B2i32(40678 < uint32(ad&65535))
	goto aO
W:
	if 27833 <= uint32(ad&65535) {
		goto f
	}
	goto b
aP:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ag
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	fr = m.G0
	l = fr - 48
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = O
	cO = b + 112
	cP = l + 8
	m.StepsLeft = c - 1
	fs = Fn8284(m, l0, l5, cO, cP)
	a = m.M
	c = m.StepsLeft
	if fs != 0 {
		goto aQ
	}
	cQ = ag
aR:
	m.G0 = l + 48
	if cQ == 0 {
		n = ag
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aj = ai - ah
	if base.B2i32(0 < ah) != base.B2i32(aj < ai) {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+160))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	P = aw - av
	a6 = base.B2i32(0 < av) ^ base.B2i32(P < aw)
	if aj < 0 {
		goto aS
	}
	if a6 != 0 {
		goto a
	}
	a7 = aj
	bK = P
aT:
	cR = 96
	cS = b + cR
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fv = m.G0
	e = fv - cR
	m.G0 = e
	cU = l9 - 5
	if 7 <= uint32(cU) {
		goto aU
	}
	bL = *(*int64)(unsafe.Add(a, uint32(cU<<3)+uint32(_consts[47])))
	bM = base.I64_extend_i32_u(l8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bL * bM
	B = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = int64(uint64(int64(uint64(bL)>>(uint(B)%64))*bM+int64(uint64(bL&4227857385*bM)>>(uint(B)%64))) >> (uint(B) % 64))
	bN = 1000000000
	d8 = ax * bN
	d9 = d8 + base.I64_extend_i32_s(cT)
	*(*int64)(unsafe.Add(a, uint32(e))) = d9
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(d9) < uint64(d8))) + (base.I64_extend_i32_s(cT>>31) + ax>>63&-1000000000 + int64(uint64(int64(uint64(ax)>>(uint(B)%64))*bN+int64(uint64(ax&4294967295*bN)>>(uint(B)%64)))>>(uint(B)%64)))
	cV = e - -64
	m.StepsLeft = c - 1
	Fn8051(m, cV, e, e+16, l10)
	a = m.M
	c = m.StepsLeft
	ea = 0
	ay = *(*int64)(unsafe.Add(a, uint32(e)+16))
	az = *(*int64)(unsafe.Add(a, uint32(e)+64))
	bO = ay * az
	if bO != ea {
		goto aV
	}
	eb = ea
aW:
	ga = *(*int64)(unsafe.Add(a, uint32(e)+24))
	gb = *(*int64)(unsafe.Add(a, uint32(e)+72))
	Q = 32
	ec = int64(uint64(ay) >> (uint(Q) % 64))
	ed = int64(uint64(az) >> (uint(Q) % 64))
	bP = 4294967295
	ee = ay & bP
	ef = az & bP
	eg = int64(uint64(ee*ef)>>(uint(Q)%64)) + ee*ed
	u = ga*az + ay*gb + ec*ed + int64(uint64(eg)>>(uint(Q)%64)) + int64(uint64(ef*ec+eg&bP)>>(uint(Q)%64))
	fw = base.B2i32(u < 0)
	if u < 0 {
		goto aX
	}
	eh = u
aY:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = eh
	if u < 0 {
		goto aZ
	}
	ei = bO
a0:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ei
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, cV, e+48, e+32)
	a = m.M
	c = m.StepsLeft
	gc = *(*int64)(unsafe.Add(a, uint32(e)+64))
	bQ = u >> 63
	gd = *(*int64)(unsafe.Add(a, uint32(e)+80))
	ej = bQ ^ gd - bQ
	a8 = base.I32_wrap_i64(ej)
	if a8 < 0 {
		goto a1
	}
	cW = a8
a2:
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = cW
	ek = 63
	*(*int64)(unsafe.Add(a, uint32(cS))) = bQ ^ gc + int64(uint64(u)>>(uint(ek)%64)) + ej<<32>>(uint(ek)%64)
	m.G0 = e + 96
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = E - a7
	if base.B2i32(0 < a7) != base.B2i32(ak < E) {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	R = aA - bK
	a9 = base.B2i32(0 < bK) ^ base.B2i32(R < aA)
	if ak < 0 {
		goto a3
	}
	if a9 != 0 {
		goto a
	}
	F = ak
	o = R
a4:
	cX = 0
	bS = 0
	if o == bS {
		goto a5
	}
	ba = base.B2i32(bS < o) - base.B2i32(o < bS)
a6:
	cY = 0
	if q != 0 {
		goto a7
	}
	bb = base.B2i32(ba <= cY)
a8:
	if bb == 1 {
		goto a9
	}
	am = ah + E
	if base.B2i32(E < 0) != base.B2i32(am < ah) {
		goto a
	}
	U = av + aA
	bf = base.B2i32(aA < 0) ^ base.B2i32(U < av)
	if 1000000000 <= am {
		goto ba
	}
	if bf != 0 {
		goto a
	}
	an = am
	aD = U
	aE = 0
i:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gi
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	c3 = bb
	c4 = E
	eF = gj + aE
	goto k
aK:
	m.StepsLeft = c - 1
	fq = Fn8292(m, l0, cN, l5, cM, 0, b+160)
	a = m.M
	c = m.StepsLeft
	if fq != 0 {
		goto aP
	}
	goto aL
aQ:
	m.StepsLeft = c - 1
	ft = Fn8292(m, l0, cP, l5, cO, 0, b+216)
	a = m.M
	c = m.StepsLeft
	cQ = ft
	goto aR
aS:
	bJ = P - 1
	fu = base.B2i32(P <= bJ)
	if a6|fu != 0 {
		goto a
	}
	if P <= bJ {
		goto bb
	}
	d6 = bJ
bc:
	if a6 != 0 {
		goto bd
	}
	d7 = d6
be:
	a7 = aj + 1000000000
	bK = d7
	goto aT
bb:
	d6 = 0
	goto bc
bd:
	d7 = -1
	goto be
aU:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	eb = -1
	goto aW
aX:
	eh = eb - u
	goto aY
aZ:
	ei = 0 - bO
	goto a0
a1:
	cW = a8 + 1000000000
	goto a2
a3:
	bR = R - 1
	fx = base.B2i32(R <= bR)
	if a9|fx != 0 {
		goto a
	}
	if R <= bR {
		goto bf
	}
	el = bR
bg:
	if a9 != 0 {
		goto bh
	}
	em = el
bi:
	F = ak + 1000000000
	o = em
	goto a4
bf:
	el = 0
	goto bg
bh:
	em = -1
	goto bi
a5:
	ba = base.B2i32(cX < F) - base.B2i32(F < cX)
	goto a6
a7:
	bb = base.B2i32(cY <= ba)
	goto a8
a9:
	cZ = b + 80
	fy = m.G0
	f = fy - 96
	m.G0 = f
	c0 = l9 - 5
	if 7 <= uint32(c0) {
		goto bj
	}
	bT = *(*int64)(unsafe.Add(a, uint32(c0<<3)+uint32(_consts[47])))
	bU = base.I64_extend_i32_u(l8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bT * bU
	C = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = int64(uint64(int64(uint64(bT)>>(uint(C)%64))*bU+int64(uint64(bT&4227857385*bU)>>(uint(C)%64))) >> (uint(C) % 64))
	bV = 1000000000
	en = o * bV
	eo = en + base.I64_extend_i32_s(F)
	*(*int64)(unsafe.Add(a, uint32(f))) = eo
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(eo) < uint64(en))) + (base.I64_extend_i32_s(F>>31) + o>>63&-1000000000 + int64(uint64(int64(uint64(o)>>(uint(C)%64))*bV+int64(uint64(o&4294967295*bV)>>(uint(C)%64)))>>(uint(C)%64)))
	c1 = f - -64
	m.StepsLeft = c - 1
	Fn8051(m, c1, f, f+16, l10)
	a = m.M
	c = m.StepsLeft
	ep = 0
	aB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int64)(unsafe.Add(a, uint32(f)+64))
	bW = aB * aC
	if bW != ep {
		goto bk
	}
	eq = ep
bl:
	ge = *(*int64)(unsafe.Add(a, uint32(f)+24))
	gf = *(*int64)(unsafe.Add(a, uint32(f)+72))
	S = 32
	er = int64(uint64(aB) >> (uint(S) % 64))
	es = int64(uint64(aC) >> (uint(S) % 64))
	bX = 4294967295
	et = aB & bX
	eu = aC & bX
	ev = int64(uint64(et*eu)>>(uint(S)%64)) + et*es
	v = ge*aC + aB*gf + er*es + int64(uint64(ev)>>(uint(S)%64)) + int64(uint64(eu*er+ev&bX)>>(uint(S)%64))
	fz = base.B2i32(v < 0)
	if v < 0 {
		goto bm
	}
	ew = v
bn:
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ew
	if v < 0 {
		goto bo
	}
	ex = bW
bp:
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ex
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, c1, f+48, f+32)
	a = m.M
	c = m.StepsLeft
	gg = *(*int64)(unsafe.Add(a, uint32(f)+64))
	bY = v >> 63
	gh = *(*int64)(unsafe.Add(a, uint32(f)+80))
	ey = bY ^ gh - bY
	bc = base.I32_wrap_i64(ey)
	if bc < 0 {
		goto bq
	}
	c2 = bc
br:
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = c2
	ez = 63
	*(*int64)(unsafe.Add(a, uint32(cZ))) = bY ^ gg + int64(uint64(v)>>(uint(ez)%64)) + ey<<32>>(uint(ez)%64)
	m.G0 = f + 96
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	al = bd + ai
	if base.B2i32(bd < 0) != base.B2i32(al < ai) {
		goto a
	}
	T = bZ + aw
	be = base.B2i32(bZ < 0) ^ base.B2i32(T < aw)
	if 1000000000 <= al {
		goto bs
	}
	if be != 0 {
		goto a
	}
	an = al
	aD = T
	aE = base.I64_extend_i32_s(i)
	goto i
bj:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	eq = -1
	goto bl
bm:
	ew = eq - v
	goto bn
bo:
	ex = 0 - bW
	goto bp
bq:
	c2 = bc + 1000000000
	goto br
bs:
	b0 = T + 1
	fA = base.B2i32(b0 < T)
	if be|fA != 0 {
		goto a
	}
	if b0 < T {
		goto bt
	}
	eA = b0
bu:
	if be != 0 {
		goto bv
	}
	eB = eA
bw:
	an = al - 1000000000
	aD = eB
	aE = base.I64_extend_i32_s(i)
	goto i
bt:
	eA = 0
	goto bu
bv:
	eB = 1
	goto bw
ba:
	b1 = U + 1
	fB = base.B2i32(b1 < U)
	if bf|fB != 0 {
		goto a
	}
	eC = 0
	if b1 < U {
		goto bx
	}
	eD = b1
by:
	if bf != 0 {
		goto bz
	}
	eE = eD
bA:
	an = am - 1000000000
	aD = eE
	aE = eC
	goto i
bx:
	eD = eC
	goto by
bz:
	eE = 1
	goto bA
j:
	n = 0
	goto d
q:
	bh = c7
	goto r
s:
	j = ao
	h = -1
	goto c
t:
	j = -1
	h = b3
	goto c
u:
	j = ao
	h = -1
	goto c
v:
	j = -1
	h = b3
	goto c
w:
	j = ao
	h = -1
	goto c
x:
	j = -1
	h = b3
	goto c
y:
	c8 = -1
	goto z
B:
	bu = bl
	ca = D
	cb = b5
	cc = w
	cd = aJ
	ce = b4
	goto N
D:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(c9))) = b6
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	eN = D + h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eN
	eP = eN
	eQ = b6
	goto E
C:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(bk))) = V
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = V
	eM = w + h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	eR = V
	eS = eM
	eT = V
	goto F
G:
	n = 0
	goto d
H:
	gs = int64(*(*int32)(unsafe.Add(a, uint32(b)+200)))
	gt = int64(*(*int32)(unsafe.Add(a, uint32(b)+192)))
	gu = int64(*(*int32)(unsafe.Add(a, uint32(b)+188)))
	gv = int64(*(*int32)(unsafe.Add(a, uint32(b)+196)))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	y = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fI = base.I32_rem_s(y, int32(100))
	if fI != 0 {
		goto bB
	}
	dc = 15
bC:
	if dc&y != 0 {
		goto bD
	}
	dd = 25534708
bE:
	de = 4
	fJ = *(*int32)(unsafe.Add(a, uint32(fH<<2+dd-de)))
	df = y - 1601
	dg = 400
	dh = base.I32_div_s(df, dg)
	di = y - 1901
	fK = base.I32_div_s(di, int32(-100))
	dj = y - 1969
	dk = base.I32_div_s(dj, de)
	bn = 31
	fL = base.I32_rem_s(di, int32(100))
	eU = gs + (gt*60000 + gu*3600000 + gv*1000) + base.I64_extend_i32_s(fG+(y*365+fJ+dh+fK+dk)+(df-dh*dg)>>(uint(bn)%32)+int32(uint32(fL)>>(uint(bn)%32))+(dj-dk<<2)>>(uint(bn)%32)-719051)*86400000
	eV = 1000
	eW = base.I64_div_s(eU, eV)
	b7 = eU - eW*eV
	dl = base.I32_wrap_i64(b7)
	if b7 < 0 {
		goto bF
	}
	dm = dl
bG:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dn = fM + fN*1000
	do = 0
	if do < dn {
		goto bH
	}
	bo = do
bI:
	if 999999 <= bo {
		goto bJ
	}
	dp = bo
bK:
	aq = dm*1000000 + dp
	fO = base.B2i32(999999999 < uint32(aq))
	if 999999999 < uint32(aq) {
		goto bL
	}
	dq = aq
bM:
	bp = dq
	b8 = base.I64_extend_i32_u(fO) + (b7>>63 + eW)
	goto I
bB:
	dc = 3
	goto bC
bD:
	dd = 25534656
	goto bE
bF:
	dm = dl + 1000
	goto bG
bH:
	bo = dn
	goto bI
bJ:
	dp = 999999
	goto bK
bL:
	dq = aq - 1000000000
	goto bM
J:
	b9 = W - 1
	fS = base.B2i32(W <= b9)
	if bq|fS != 0 {
		goto a
	}
	if W <= b9 {
		goto bN
	}
	eX = b9
bO:
	if bq != 0 {
		goto bP
	}
	eY = eX
bQ:
	br = ar + 1000000000
	aM = eY
	goto K
bN:
	eX = 0
	goto bO
bP:
	eY = -1
	goto bQ
L:
	bt = base.B2i32(bs < br) - base.B2i32(br < bs)
	goto M
}
func Fn8035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, dy, b, g, U, dz, dA, dB, dC, u, aU, dD, aV, dE, dF, dG int32
	var dH, dI, dJ, h, aj, dK, aW, dL, aX, aY, dM, dN, aZ, a0, dO, dP int32
	var B, l, dQ, dR, dS, a1, a2, dT, a3, dU, a4, a5, dV, dW, dX, ak int32
	var al, a6, am, dY, dZ, d0, v, a7, d1, a8, d2, d3, d4, d5, d6, d7 int32
	var i, an, d8, a9, d9, ba, bb, ea, eb, bc, bd, ec, ed, C, n, ee int32
	var ef, eg, be, bf, eh, o, ei, bg, ej, bh, bi, ek, el, em, ao, ap int32
	var bj, aq, en, eo, ep, w, bk, eq, bl, er, es, et, eu, ev, ew, j int32
	var ar, ex, bm, ey, bn, bo, ez, eA, bp, bq, eB, eC, D, p, eD, eE int32
	var eF, E, as, eG, br, bs, eH, eI, eJ, bt, F, at, bu, eK, eL, bv int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, V, W, q, bw, N, x, bx, by int32
	var au, bz, X, av, eU, aw, bA, ax, bB, bC, bD, bE, bF, bG, bH, bI int32
	var ay, eV, eW, bJ, bK, eX, eY, bL, eZ, r, e0, bM, e1, bN, bO, e2 int32
	var e3, e4, k, e5, f, e6, bP, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, bQ int32
	var fv, z, fw, fx, bR, fy, s, fz, bS, fA, bT, bU, bV, fB, fC, fD int32
	var fE, fF, fG, fH, bW, az, bX, fI, fJ, d, Y, fK, fL, aA, bY, bZ int32
	var O, fM, b0, P, aB, b1, b2, b3, fN, fO, b4, b5, fP, fQ, fR, b6 int32
	var b7, b8, fS, fT, b9, ca, fU, fV, fW, y, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, aC, fX, e, aD, Q, cl, fY, cm, fZ, f0, aE, cn int32
	var f1, co, cp, cq, H, cr, f2, cs, f3, f4, R, f5, aF, f6, f7, ct int32
	var cu, cv, f8, cw, f9, cx, cy, cz, ga, gb, gc, aG, aH, aI, aJ, gd int32
	var ge, gf, gg, cA, cB, S, gh, gi, cC, cD, t, gj, gk, Z int32
	var aK, cE, aa, cF, cG, ab, cH, cI, gl, gm, gn, gp, gq, gr, ac, gs int64
	var gt, cJ, cK, cL, aL, cM, cN, T, aM, cO, cP, cQ, aN, G, cR, I int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, gu, c0, gv, gw, gx, gy, c1, c2 int64
	var gz, gA, gB, J, c3, c4, c5, c6, c7, gC, gD, K, L, gE, gF, gG int64
	var gH, gI, gJ, gK, c8, c9 int64
	var gL, gM, gN, gO, gP, gQ, gR, aO, aP, aQ, aR, aS, aT, ad, ae, af float64
	var ag, ah, ai, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm float64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx float64
	A = 0
	dy = m.G0
	b = dy - 176
	m.G0 = b
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	cE = aK & -4294967296
	if cE != -489626271744 {
		goto E
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(aK)
	bX = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bX
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fI
	fJ = m.G0
	d = fJ - 256
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if fK&16 != 0 {
		goto F
	}
	m.StepsLeft = c - 1
	aA = Fn5955(m, Y, l0)
	a = m.M
	c = m.StepsLeft
	bY = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bY
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = aA
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 140
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = bZ
	if aA != 0 {
		O = aA
		goto m
	}
	ct = bZ
	cu = bY
	cv = A
G:
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct
	m.G0 = d + 256
	if cv == 0 {
		aJ = A
		goto n
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c9 = c8 & -4294967296
	if c9 == -523986010112 {
		goto H
	}
	if c9 != -498216206336 {
		goto I
	}
	cx = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cx
	cy = base.I32_wrap_i64(c8)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	if cy == 0 {
		aG = cz
		aH = cx
		aI = A
		goto o
	}
	m.StepsLeft = c - 1
	ga = Fn8036(m, l0, b+104, b+160)
	a = m.M
	c = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aG = gc
	aH = gb
	aI = ga
o:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	aJ = aI
n:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	Z = aJ
k:
	m.G0 = b + 176
	m.StepsLeft = c
	return Z
a:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	Z = t
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	t = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	t = 0
	goto a
g:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	t = S
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	S = V
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	t = k
	goto a
J:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	S = 0
	goto g
E:
	if cE == -498216206336 {
		goto K
	}
	bW = 0
	m.StepsLeft = c - 1
	az = Fn6416(m, l0, bW, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if az == bW {
		Z = A
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, az)
	a = m.M
	c = m.StepsLeft
	Z = A
	goto k
K:
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	U = base.I32_wrap_i64(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(U)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == 25540560 {
		goto L
	}
	u = U
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if dD&48 != 0 {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if dE != 25437567 {
		goto O
	}
	dF = *(*int32)(unsafe.Add(a, uint32(u&-1048576)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+672))
	dH = *(*int32)(unsafe.Add(a, uint32(aU)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dG == dI {
		goto P
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+9)))
	if dJ != 0 {
		B = 0
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if h == 0 {
		B = h
		goto d
	}
	aj = h & -1048576
	dK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dK != 0 {
		B = h
		goto d
	}
	aW = aj - -64
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW+int32(uint32(h)>>6)&16380-256)))))
	aX = int32(uint32(h) >> 3)
	if int32(uint32(dL)>>(uint(aX)%32))&1 != 0 {
		B = h
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)+8))))
	if dM != 0 {
		goto Q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if dN == 1 {
		B = h
		goto d
	}
	aZ = 1
	a0 = aX&131071 + aZ
	dO = 0
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW+int32(uint32(a0)>>3)&32764-256)))))
	if int32(uint32(dP)>>(uint(a0)%32))&aZ == dO {
		B = h
		goto d
	}
	m.StepsLeft = c - 1
	Fn3593(m, h)
	a = m.M
	c = m.StepsLeft
	B = h
d:
	l = B
h:
	if l != 0 {
		goto R
	}
S:
	if l == 0 {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS != 25540560 {
		goto t
	}
	a1 = l
T:
	aa = *(*int64)(unsafe.Add(a, uint32(a1+16)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	cG = cF & -4294967296
	if cG == -523986010112 {
		goto u
	}
	if cG != -498216206336 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	a4 = base.I32_wrap_i64(cF)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	if a4 == 0 {
		cD = a5
		goto p
	}
	m.StepsLeft = c - 1
	dV = Fn8036(m, l0, b+104, b+56)
	a = m.M
	c = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	if dV != 0 {
		goto u
	}
	t = 0
	goto a
l:
	t = 1
	goto a
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dY = *(*int32)(unsafe.Add(a, uint32(am)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if d0 == 25540488 {
		goto V
	}
	v = am
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if d1&48 != 0 {
		goto X
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if d2 != 25437567 {
		goto Y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(v&-1048576)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+672))
	d5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if d4 == d6 {
		goto Z
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+9)))
	if d7 != 0 {
		C = 0
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if i == 0 {
		C = i
		goto e
	}
	an = i & -1048576
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if d8 != 0 {
		C = i
		goto e
	}
	a9 = an - -64
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9+int32(uint32(i)>>6)&16380-256)))))
	ba = int32(uint32(i) >> 3)
	if int32(uint32(d9)>>(uint(ba)%32))&1 != 0 {
		C = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(an)+32))
	ea = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)+8))))
	if ea != 0 {
		goto aa
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if eb == 1 {
		C = i
		goto e
	}
	bc = 1
	bd = ba&131071 + bc
	ec = 0
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9+int32(uint32(bd)>>3)&32764-256)))))
	if int32(uint32(ed)>>(uint(bd)%32))&bc == ec {
		C = i
		goto e
	}
	m.StepsLeft = c - 1
	Fn3593(m, i)
	a = m.M
	c = m.StepsLeft
	C = i
e:
	n = C
i:
	if n != 0 {
		goto ab
	}
ac:
	if n == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if eg != 25540488 {
		goto v
	}
	be = n
ad:
	ab = *(*int64)(unsafe.Add(a, uint32(be+24)))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	cI = cH & -4294967296
	if cI == -523986010112 {
		goto w
	}
	if cI != -498216206336 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	bh = base.I32_wrap_i64(cH)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	if bh == 0 {
		cC = bi
		goto q
	}
	m.StepsLeft = c - 1
	ek = Fn8036(m, l0, b+104, b+56)
	a = m.M
	c = m.StepsLeft
	el = *(*int32)(unsafe.Add(a, uint32(b)+96))
	em = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	if ek != 0 {
		goto w
	}
	t = 0
	goto a
L:
	a1 = U
	goto T
N:
	l = u
	goto h
O:
	l = u
	goto h
P:
	l = u
	goto h
Q:
	m.StepsLeft = c - 1
	Fn3537(m, h)
	a = m.M
	c = m.StepsLeft
	l = h
	goto h
R:
	if u != l {
		u = l
		goto M
	}
	goto S
u:
	ak = base.I32_wrap_i64(aa)
	al = 1023
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = ak & al
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = int32(uint32(ak)>>10) & al
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = int32(uint32(ak)>>20) & al
	a6 = 63
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = base.I32_wrap_i64(int64(uint64(aa)>>30)) & a6
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = base.I32_wrap_i64(int64(uint64(aa)>>36)) & a6
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_wrap_i64(int64(uint64(aa)>>42)) & 31
	goto l
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a2 = 56
	m.StepsLeft = c - 1
	dT = Fn6542(m, l0, l2, b+a2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, a2, b+16, 2)
	a = m.M
	c = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if a3 != 0 {
		goto af
	}
ag:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	cD = dU
	goto p
af:
	m.StepsLeft = c - 1
	Fn1062(m, a3)
	a = m.M
	c = m.StepsLeft
	goto ag
v:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ep == 25542440 {
		goto ah
	}
	w = aq
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if eq&48 != 0 {
		goto aj
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	er = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if er != 25437567 {
		goto ak
	}
	es = *(*int32)(unsafe.Add(a, uint32(w&-1048576)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+672))
	eu = *(*int32)(unsafe.Add(a, uint32(bk)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if et == ev {
		goto al
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+9)))
	if ew != 0 {
		D = 0
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if j == 0 {
		D = j
		goto f
	}
	ar = j & -1048576
	ex = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ex != 0 {
		D = j
		goto f
	}
	bm = ar - -64
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm+int32(uint32(j)>>6)&16380-256)))))
	bn = int32(uint32(j) >> 3)
	if int32(uint32(ey)>>(uint(bn)%32))&1 != 0 {
		D = j
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)+8))))
	if ez != 0 {
		goto am
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if eA == 1 {
		D = j
		goto f
	}
	bp = 1
	bq = bn&131071 + bp
	eB = 0
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm+int32(uint32(bq)>>3)&32764-256)))))
	if int32(uint32(eC)>>(uint(bq)%32))&bp == eB {
		D = j
		goto f
	}
	m.StepsLeft = c - 1
	Fn3593(m, j)
	a = m.M
	c = m.StepsLeft
	D = j
f:
	p = D
j:
	if p != 0 {
		goto an
	}
ao:
	if p == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF != 25542440 {
		goto x
	}
	E = p
ap:
	gl = int64(*(*int8)(unsafe.Add(a, uint32(E+40))))
	gL = *(*float64)(unsafe.Add(a, uint32(E+16)))
	gm = *(*int64)(unsafe.Add(a, uint32(E+24)))
	as = *(*int32)(unsafe.Add(a, uint32(E+32)))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = b + 96 | 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*uint32)(unsafe.Add(a, uint32(b)+120)) = uint32(gm)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25536176
	bs = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_trunc_sat_f64_s(gL)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gl&4294967295 | -541165879296
	eH = *(*int32)(unsafe.Add(a, uint32(as)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(eJ)))
	F = b + 112
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if at == 0 {
		goto aq
	}
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	if bt != eK {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(at)))
	bv = eL
ar:
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if bv == eP {
		goto as
	}
y:
	gn = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gp
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	m.StepsLeft = c - 1
	eQ = Fn8289(m, l0, b+172)
	a = m.M
	c = m.StepsLeft
	if eQ == 0 {
		goto J
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(F))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
as:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	W = m.G0
	q = W + -64
	m.G0 = q
	gs = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = gt
	m.StepsLeft = c - 1
	bw = Fn8290(m, l0, F, W+-24)
	a = m.M
	c = m.StepsLeft
	if bw != 0 {
		goto at
	}
au:
	m.G0 = q - -64
	if bw == 0 {
		S = V
		goto g
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c2 = c1 & -4294967296
	if c2 != -523986010112 {
		goto av
	}
aw:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gB
	S = 1
	goto g
V:
	be = am
	goto ad
X:
	n = v
	goto i
Y:
	n = v
	goto i
Z:
	n = v
	goto i
aa:
	m.StepsLeft = c - 1
	Fn3537(m, i)
	a = m.M
	c = m.StepsLeft
	n = i
	goto i
ab:
	if n != v {
		v = n
		goto W
	}
	goto ac
w:
	ao = base.I32_wrap_i64(ab)
	ap = 1023
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = ao & ap
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = int32(uint32(ao)>>10) & ap
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = int32(uint32(ao)>>20) & ap
	bj = 63
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = base.I32_wrap_i64(int64(uint64(ab)>>30)) & bj
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = base.I32_wrap_i64(int64(uint64(ab)>>36)) & bj
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_wrap_i64(int64(uint64(ab)>>42)) & 31
	goto l
ae:
	bf = 0
	eh = m.G0
	o = eh - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bf
	m.StepsLeft = c - 1
	ei = Fn6542(m, l0, l2, o+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(o))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, o)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bf
	if bg != 0 {
		goto ax
	}
ay:
	m.G0 = o + 16
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cC = ej
	goto q
ax:
	m.StepsLeft = c - 1
	Fn1062(m, bg)
	a = m.M
	c = m.StepsLeft
	goto ay
x:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	k = 0
	e5 = m.G0
	f = e5 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = b + 52
	*(*uint8)(unsafe.Add(a, uint32(f)+39)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -523986010112
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bP = f + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bP
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 39
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 44
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 40
	m.StepsLeft = c - 1
	e9 = Fn8165(m, f, e8+788, 8452592, b+96)
	a = m.M
	c = m.StepsLeft
	if e9 == k {
		z = k
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+112))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[37])))
	m.StepsLeft = c - 1
	fd = Fn8165(m, f, fc+1100, 8522480, b+128)
	a = m.M
	c = m.StepsLeft
	if fd == 0 {
		z = k
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+112))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[37])))
	m.StepsLeft = c - 1
	fh = Fn8165(m, f, fg+1112, 8522593, b+120)
	a = m.M
	c = m.StepsLeft
	if fh == 0 {
		z = k
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+112))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[37])))
	m.StepsLeft = c - 1
	fl = Fn8165(m, f, fk+1160, 8502130, b+104)
	a = m.M
	c = m.StepsLeft
	if fl == 0 {
		z = k
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[37])))
	m.StepsLeft = c - 1
	fp = Fn8165(m, f, fo+1224, 8522538, b+136)
	a = m.M
	c = m.StepsLeft
	if fp == 0 {
		z = k
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+112))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[37])))
	m.StepsLeft = c - 1
	ft = Fn8165(m, f, fs+1616, 8522771, b+112)
	a = m.M
	c = m.StepsLeft
	if ft == 0 {
		z = k
		goto b
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	if fu != 0 {
		z = 1
		goto b
	}
	bQ = 0
	fv = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = c - 1
	Fn1069(m, fv, 758, bQ)
	a = m.M
	c = m.StepsLeft
	z = bQ
b:
	fw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	m.G0 = f + 48
	if z == 0 {
		t = k
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c4 = c3 & -4294967296
	if c4 == -523986010112 {
		goto az
	}
	if c4 != -498216206336 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bT = base.I32_wrap_i64(c3)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	if bT == 0 {
		cA = bU
		goto s
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	m.StepsLeft = c - 1
	fB = Fn8036(m, l0, b - -64, b+160)
	a = m.M
	c = m.StepsLeft
	if fB == bV {
		goto aB
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	aO = *(*float64)(unsafe.Add(a, uint32(b)+136))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+128))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+120))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+112))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+104))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if fE != 0 {
		goto aC
	}
	ad = aO
	ae = aP
	af = aQ
	ag = aR
	ah = aS
	ai = aT
aD:
	da = float64(999)
	if base.F64_gt(ad, da) != 0 {
		goto aE
	}
	db = ad
aF:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aG
	}
	dc = db
aH:
	dd = float64(999)
	if base.F64_gt(ae, dd) != 0 {
		goto aI
	}
	de = ae
aJ:
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aK
	}
	df = de
aL:
	dg = float64(999)
	if base.F64_gt(af, dg) != 0 {
		goto aM
	}
	dh = af
aN:
	if base.F64_lt(af, float64(0)) != 0 {
		goto aO
	}
	di = dh
aP:
	dj = float64(59)
	if base.F64_gt(ag, dj) != 0 {
		goto aQ
	}
	dk = ag
aR:
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aS
	}
	dl = dk
aT:
	dm = float64(59)
	if base.F64_gt(ah, dm) != 0 {
		goto aU
	}
	dn = ah
aV:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto aW
	}
	do = dn
aX:
	dp = float64(23)
	if base.F64_gt(ai, dp) != 0 {
		goto aY
	}
	dq = ai
aZ:
	if base.F64_lt(ai, float64(0)) != 0 {
		goto a0
	}
	dr = dq
a1:
	ds = dc
	dt = df
	du = di
	dv = dl
	dw = do
	dx = dr
a2:
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = base.I32_trunc_sat_f64_s(ds)
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = base.I32_trunc_sat_f64_s(dt)
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = base.I32_trunc_sat_f64_s(du)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = base.I32_trunc_sat_f64_s(dv)
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = base.I32_trunc_sat_f64_s(dw)
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_trunc_sat_f64_s(dx)
	goto l
ah:
	E = aq
	goto ap
aj:
	p = w
	goto j
ak:
	p = w
	goto j
al:
	p = w
	goto j
am:
	m.StepsLeft = c - 1
	Fn3537(m, j)
	a = m.M
	c = m.StepsLeft
	p = j
	goto j
an:
	if p != w {
		w = p
		goto ai
	}
	goto ao
aq:
	bu = 0
	if bt == bu {
		bv = bu
		goto ar
	}
	goto y
at:
	N = b + 56
	x = W + -60
	bx = W + -16
	cJ = *(*int64)(unsafe.Add(a, uint32(q)+40))
	cK = 1000000000
	cL = base.I64_div_s(cJ, cK)
	aL = cJ - cL*cK
	by = base.I32_wrap_i64(aL)
	if aL < 0 {
		goto a3
	}
	au = by
a4:
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	X = bz + au
	if base.B2i32(au < 0) == base.B2i32(X < bz) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	eY = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = eY
	gv = *(*int64)(unsafe.Add(a, uint32(q)+28))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(q)+20))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(q)+12))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(N))) = gy
	goto au
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	au = by + 1000000000
	goto a4
a5:
	cM = aL>>63 + cL
	cN = *(*int64)(unsafe.Add(a, uint32(bx)))
	T = cN + cM
	av = base.B2i32(cM < 0) ^ base.B2i32(T < cN)
	if 1000000000 <= X {
		goto a7
	}
	if av != 0 {
		goto z
	}
	cQ = T
	aw = X
a8:
	bA = 1000000
	ax = base.I32_div_s(aw, bA)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ax
	bB = aw - ax*bA
	bC = 1000
	bD = base.I32_div_s(bB, bC)
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bD
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = bB - bD*bC
	aN = 1000
	G = base.I64_extend_i32_s(ax) + cQ*aN
	cR = base.I64_div_s(G, aN)
	I = 63
	cS = 60
	cT = base.I64_rem_s((G-cR*aN)>>(uint(I)%64)+cR, cS)
	bE = 60
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = base.I32_wrap_i64(cT>>(uint(I)%64))&bE + base.I32_wrap_i64(cT)
	cU = 60000
	cV = base.I64_div_s(G, cU)
	cW = base.I64_rem_s((G-cV*cU)>>(uint(I)%64)+cV, cS)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = base.I32_wrap_i64(cW>>(uint(I)%64))&bE + base.I32_wrap_i64(cW)
	cX = 3600000
	cY = base.I64_div_s(G, cX)
	cZ = base.I64_rem_s((G-cY*cX)>>(uint(I)%64)+cY, int64(24))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = base.I32_wrap_i64(cZ>>(uint(I)%64))&24 + base.I32_wrap_i64(cZ)
	gu = base.I64_div_u_s(G+46387767571200000, int64(86400000))
	bF = 3
	bG = base.I32_wrap_i64(gu)<<2 | bF
	bH = 146097
	bI = base.I32_div_u_s(bG, bH)
	c0 = base.I64_extend_i32_u(bG-bI*bH|bF) * 2939745
	ay = base.I32_wrap_i64(c0)
	eV = base.B2i32(3598247879 < uint32(ay))
	*(*int32)(unsafe.Add(a, uint32(x))) = bI*100 + base.I32_wrap_i64(int64(uint64(c0)>>32)) + eV - 1468000
	eW = base.I32_div_u_s(ay, int32(11758980))
	bJ = eW*2141 + 132377
	if 3598247879 < uint32(ay) {
		goto a9
	}
	bK = 1
ba:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = int32(uint32(bJ)>>16) + bK
	eX = base.I32_div_u_s(bJ&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = eX + 1
	goto a6
a7:
	aM = T + 1
	eU = base.B2i32(aM < T)
	if av|eU != 0 {
		goto z
	}
	if aM < T {
		goto bb
	}
	cO = aM
bc:
	if av != 0 {
		goto bd
	}
	cP = cO
be:
	cQ = cP
	aw = X - 1000000000
	goto a8
bb:
	cO = 0
	goto bc
bd:
	cP = 1
	goto be
a9:
	bK = -11
	goto ba
av:
	if c2 != -498216206336 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	bN = base.I32_wrap_i64(c1)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	if bN == 0 {
		cB = bO
		goto r
	}
	m.StepsLeft = c - 1
	e2 = Fn8036(m, l0, b+168, b+156)
	a = m.M
	c = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	if e2 == 0 {
		S = V
		goto g
	}
	goto aw
bf:
	bL = 0
	eZ = m.G0
	r = eZ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bL
	m.StepsLeft = c - 1
	e0 = Fn6542(m, l0, l2, r+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(r))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, r)
	a = m.M
	c = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bL
	if bM != 0 {
		goto bg
	}
bh:
	m.G0 = r + 16
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cB = e1
	goto r
bg:
	m.StepsLeft = c - 1
	Fn1062(m, bM)
	a = m.M
	c = m.StepsLeft
	goto bh
aC:
	m.StepsLeft = c - 1
	fH = Fn8025(m, l0, aT, aS, aR, aQ, aP, aO)
	a = m.M
	c = m.StepsLeft
	if fH == 0 {
		t = k
		goto a
	}
	ds = aO
	dt = aP
	du = aQ
	dv = aR
	dw = aS
	dx = aT
	goto a2
az:
	gM = *(*float64)(unsafe.Add(a, uint32(b)+136))
	gN = *(*float64)(unsafe.Add(a, uint32(b)+128))
	gO = *(*float64)(unsafe.Add(a, uint32(b)+120))
	gP = *(*float64)(unsafe.Add(a, uint32(b)+112))
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+104))
	gR = *(*float64)(unsafe.Add(a, uint32(b)+96))
	ad = gM
	ae = gN
	af = gO
	ag = gP
	ah = gQ
	ai = gR
	goto aD
aA:
	bR = 0
	fy = m.G0
	s = fy - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bR
	m.StepsLeft = c - 1
	fz = Fn6542(m, l0, l2, s+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = fz
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(s))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, s)
	a = m.M
	c = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bR
	if bS != 0 {
		goto bi
	}
bj:
	m.G0 = s + 16
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cA = fA
	goto s
bi:
	m.StepsLeft = c - 1
	Fn1062(m, bS)
	a = m.M
	c = m.StepsLeft
	goto bj
aB:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	t = k
	goto a
aE:
	db = da
	goto aF
aG:
	dc = float64(0)
	goto aH
aI:
	de = dd
	goto aJ
aK:
	df = float64(0)
	goto aL
aM:
	dh = dg
	goto aN
aO:
	di = float64(0)
	goto aP
aQ:
	dk = dj
	goto aR
aS:
	dl = float64(0)
	goto aT
aU:
	dn = dm
	goto aV
aW:
	do = float64(0)
	goto aX
aY:
	dq = dp
	goto aZ
a0:
	dr = float64(0)
	goto a1
m:
	fM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b0&64 != 0 {
		goto bk
	}
	P = fM
bl:
	aB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c5 = base.I64_extend_i32_u(aB)
	if b0&1024 != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if P != 0 {
		goto bn
	}
	b6 = 2
bo:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(b6)<<32 | c5
	if aB == 0 {
		goto bp
	}
	b7 = d + 152
	m.StepsLeft = c - 1
	Fn8254(m, b7, d+8)
	a = m.M
	c = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if b8 != 0 {
		b9 = b8
		goto A
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fS != fT {
		b9 = 783
		goto A
	}
	base.MemoryCopy(m, d+44, b7, int32(96))
	y = 0
c:
	if y != 0 {
		goto bq
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+172)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = c7
	gC = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+164)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = gD
	cb = 1
	cc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(cc) <= uint32(cb) {
		goto br
	}
	cd = cc
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = cd
	ce = base.I32_wrap_i64(c6)
	if ce == 60 {
		goto bt
	}
	cf = ce
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = cf
	cg = base.I32_wrap_i64(c7)
	if cg != 2147483647 {
		goto bv
	}
	ch = 0
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = ch
	ci = 1
	cj = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if uint32(cj) <= uint32(ci) {
		goto bx
	}
	ck = cj
by:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = ck
	aC = d + 152
	fX = m.G0
	e = fX - 96
	m.G0 = e
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if 12 <= uint32(aD-1) {
		goto bz
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aC)))
	f1 = base.I32_rem_s(cn, int32(100))
	if f1 != 0 {
		goto bA
	}
	co = 15
bB:
	if co&cn != 0 {
		goto bC
	}
	cp = 25534637
bD:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aD+cp))))
	if base.B2i32(0 < aE)&base.B2i32(aE <= cq) != 0 {
		R = 1
		goto B
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = H
	L = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = L
	cr = e + 80
	m.StepsLeft = c - 1
	f2 = Fn622(m, cr, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(f2))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = L
	cs = e - -64
	m.StepsLeft = c - 1
	f3 = Fn622(m, cs, cq)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(f3))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = L
	m.StepsLeft = c - 1
	f4 = Fn1788(m, e+32, base.F64_convert_i32_s(aE), H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cr
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, e)
	a = m.M
	c = m.StepsLeft
	R = H
B:
	m.G0 = e + 96
	if R == 0 {
		aF = R
		goto C
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f5
	gE = *(*int64)(unsafe.Add(a, uint32(d)+176))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(l3))) = gK
	aF = R
C:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ct = f7
	cu = f6
	cv = aF
	goto G
F:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bX
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 140
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = fL
	O = Y
	goto m
bk:
	P = O + 8
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if P != 0 {
		goto bE
	}
	b1 = 1
bF:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(b1)<<32 | c5
	if aB == 0 {
		goto bG
	}
	b2 = d + 152
	m.StepsLeft = c - 1
	Fn8259(m, b2, d+8)
	a = m.M
	c = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if b3 != 0 {
		b4 = b3
		goto D
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fN != fO {
		b4 = 783
		goto D
	}
	base.MemoryCopy(m, d+44, b2, int32(96))
	y = 0
	goto c
bE:
	b1 = P
	goto bF
bG:
	base.MemoryFill(m, d+44, int32(0), int32(96))
	y = 806
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	b5 = d + 152
	m.StepsLeft = c - 1
	Fn8260(m, b5, d+8)
	a = m.M
	c = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if fP != 0 {
		goto bH
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fQ == fR {
		base.MemoryCopy(m, d+44, b5, int32(96))
		y = 0
		goto c
	}
bH:
	base.MemoryFill(m, d+44, int32(0), int32(96))
	y = b4
	goto c
bn:
	b6 = P
	goto bo
bp:
	base.MemoryFill(m, d+44, int32(0), int32(96))
	y = 806
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	ca = d + 152
	m.StepsLeft = c - 1
	Fn8255(m, ca, d+8)
	a = m.M
	c = m.StepsLeft
	fU = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if fU != 0 {
		goto bI
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fV == fW {
		base.MemoryCopy(m, d+44, ca, int32(96))
		y = 0
		goto c
	}
bI:
	base.MemoryFill(m, d+44, int32(0), int32(96))
	y = b9
	goto c
bq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8510748
	m.StepsLeft = c - 1
	Fn11038(m, l0, y, d, 1)
	a = m.M
	c = m.StepsLeft
	aF = A
	goto C
br:
	cd = cb
	goto bs
bt:
	cf = 59
	goto bu
bv:
	ch = cg
	goto bw
bx:
	ck = ci
	goto by
bz:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = Q
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = K
	cl = e + 80
	m.StepsLeft = c - 1
	fY = Fn622(m, cl, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = K
	cm = e - -64
	m.StepsLeft = c - 1
	fZ = Fn622(m, cm, 12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = K
	m.StepsLeft = c - 1
	f0 = Fn1788(m, e+32, base.F64_convert_i32_s(aD), Q)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cm
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cl
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, e+16)
	a = m.M
	c = m.StepsLeft
	R = 0
	goto B
bA:
	co = 3
	goto bB
bC:
	cp = 25534624
	goto bD
H:
	aJ = 1
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	m.StepsLeft = c - 1
	f8 = Fn6542(m, l0, l2, b+96)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+32, 2)
	a = m.M
	c = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if cw != 0 {
		goto bJ
	}
bK:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	aG = f9
	aH = l0 + 12
	aI = A
	goto o
bJ:
	m.StepsLeft = c - 1
	Fn1062(m, cw)
	a = m.M
	c = m.StepsLeft
	goto bK
}
func Fn8065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, cy, b, d, L, cz, cA, cB, cC, aF, p, aG, cD, aH, cE, cF int32
	var cG, cH, cI, cJ, f, ae, cK, aI, cL, aJ, aK, cM, cN, aL, aM, cO int32
	var cP, t, i, cQ, cR, cS, N, af, cT, O, cU, cV, cW, cX, aN, cY int32
	var aO, aP, cZ, c0, c1, ag, ah, aQ, ai, c2, c3, c4, q, aR, c5, aS int32
	var c6, c7, c8, c9, da, db, g, aj, dc, aT, dd, aU, aV, de, df, aW int32
	var aX, dg, dh, u, j, di, dj, dk, v, ak, dl, aY, aZ, dm, dn, do int32
	var a0, w, al, a1, dp, dq, a2, dr, ds, dt, du, dv, dw, dx, dy, D int32
	var dz, r, a3, a4, am, a5, P, an, dA, ao, a6, ap, a7, a8, a9, ba int32
	var bb, bc, bd, be, aq, dB, dC, bf, bg, dD, bh, dE, k, dF, bi, dG int32
	var bj, bk, dH, dI, dJ, dK, ar, dL, dM, dN, s, bl, dO, bm, dP, dQ int32
	var dR, dS, dT, dU, h, as, dV, bn, dW, bo, bp, dX, dY, bq, br, dZ int32
	var d0, x, l, d1, d2, d3, at, au, d4, Q, d5, d6, d7, bs, d8, n int32
	var d9, bt, ea, bu, bv, eb, ec, ed, R, z, E, ee, bw, bx, ef, by int32
	var A, S, eg, av, T, eh, ei, bz, ej, o, ek, bA, el, bB, bC, bD int32
	var em, en, eo, ep, bE, bF, e, eq, U, aw, bG, bH, bI, er, es, et int32
	var eu, ev, ew, bJ, ex, ey, bK, bL, ax, bM, ez, ay, bN, eA, eB, eC int32
	var eD, eE, bO, eF, bP, bQ, bR, eG, eH, eI, V, az, bS, bT, bU, eJ int32
	var eK, eL, eM, eN, eO, bV, eP, bW, eQ, eR, eS, eT, eU, bX, bY, F int32
	var eV, eW, bZ, eX, eY, eZ, e0, b0, G, e1, e2, b1, e3, e4, b2, H int32
	var e5, e6, b3, I, e7, e8, b4, W, e9, fa, X, fb, fc, Y int32
	var aA, b5, Z, fd, b6, b7, fe, ff, fg, fh, fi, fj, fk, aa, fl, fm int64
	var b8, b9, ca, aB, cb, cc, J, aC, cd, ce, cf, aD, y, cg, B, ch int64
	var ci, cj, ck, cl, cm, cn, co, fn, cp, cq, cr, fo, fp, fq, fr, fs int64
	var ft, cs, ct, ab, C, cu, cv, ac, fu, fv, fw, fx, fy, ad, cw, cx int64
	var fz, fA, fB, fC, fD, aE, fE int64
	var fF float64
	K = 0
	cy = m.G0
	b = cy - 272
	m.G0 = b
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	b5 = aA & -4294967296
	if b5 != -489626271744 {
		goto F
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(aA)
	bM = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	bN = b - -64
	m.StepsLeft = c - 1
	eA = Fn8272(m, l0, b+76, b+80, bN)
	a = m.M
	c = m.StepsLeft
	if eA == ay {
		bZ = K
		goto G
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 232 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eC == 0 {
		goto t
	}
	m.StepsLeft = c - 1
	eD = Fn7777(m, l0, bN, b+248)
	a = m.M
	c = m.StepsLeft
	if eD != 0 {
		goto t
	}
	F = K
k:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	bZ = F
G:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	Y = bZ
s:
	m.G0 = b + 272
	m.StepsLeft = c
	return Y
l:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	Y = X
	goto s
m:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	X = W
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	W = O
	goto m
f:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	X = I
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	I = D
	goto f
g:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6
	X = H
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	H = Q
	goto g
n:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = aE
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = aE
	fE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = fE
	H = 1
	goto g
x:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	X = b1
	goto l
h:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e2
	b1 = G
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	G = A
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	F = 0
	goto k
a:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = fC
	eU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = eU
	fD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = fD
	F = 1
	goto k
H:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	G = A
	goto h
I:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	I = 0
	goto f
F:
	if b5 == -498216206336 {
		goto J
	}
	bL = 0
	m.StepsLeft = c - 1
	ax = Fn6416(m, l0, bL, l1, 25355324)
	a = m.M
	c = m.StepsLeft
	if ax == bL {
		Y = K
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ax)
	a = m.M
	c = m.StepsLeft
	Y = K
	goto s
J:
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	L = base.I32_wrap_i64(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cC == 25540488 {
		goto K
	}
	aF = b + 76
	p = L
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if cD&48 != 0 {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if cE != 25437567 {
		goto N
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+672))
	cH = *(*int32)(unsafe.Add(a, uint32(aG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cG == cI {
		goto O
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+9)))
	if cJ != 0 {
		t = 0
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if f == 0 {
		t = f
		goto c
	}
	ae = f & -1048576
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cK != 0 {
		t = f
		goto c
	}
	aI = ae - -64
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(f)>>6)&16380-256)))))
	aJ = int32(uint32(f) >> 3)
	if int32(uint32(cL)>>(uint(aJ)%32))&1 != 0 {
		t = f
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)+8))))
	if cM != 0 {
		goto P
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if cN == 1 {
		t = f
		goto c
	}
	aL = 1
	aM = aJ&131071 + aL
	cO = 0
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(aM)>>3)&32764-256)))))
	if int32(uint32(cP)>>(uint(aM)%32))&aL == cO {
		t = f
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	t = f
c:
	i = t
o:
	if i != 0 {
		goto Q
	}
R:
	if i == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS != 25540488 {
		goto A
	}
	N = i
S:
	Z = *(*int64)(unsafe.Add(a, uint32(N+24)))
	af = *(*int32)(unsafe.Add(a, uint32(N+16)))
	fd = *(*int64)(unsafe.Add(a, uint32(N+32)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
	O = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.StepsLeft = c - 1
	cW = Fn1079(m, cV, l0, b+96)
	a = m.M
	c = m.StepsLeft
	if cW == O {
		W = O
		goto m
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b7 = b6 & -4294967296
	if b7 != -523986010112 {
		goto T
	}
U:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = fe
	ag = base.I32_wrap_i64(Z)
	ah = 1023
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = ag & ah
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = int32(uint32(ag)>>10) & ah
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = int32(uint32(ag)>>20) & ah
	aQ = 63
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = base.I32_wrap_i64(int64(uint64(Z)>>30)) & aQ
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = base.I32_wrap_i64(int64(uint64(Z)>>36)) & aQ
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = base.I32_wrap_i64(int64(uint64(Z)>>42)) & 31
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = af & 255
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = int32(uint32(af)>>8) & 15
	*(*int32)(unsafe.Add(a, uint32(l3))) = af >> 12
	W = 1
	goto m
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == 25542440 {
		goto V
	}
	q = ai
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if c5&48 != 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if c6 != 25437567 {
		goto Y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+672))
	c9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if c8 == da {
		goto Z
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+9)))
	if db != 0 {
		u = 0
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if g == 0 {
		u = g
		goto d
	}
	aj = g & -1048576
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dc != 0 {
		u = g
		goto d
	}
	aT = aj - -64
	dd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT+int32(uint32(g)>>6)&16380-256)))))
	aU = int32(uint32(g) >> 3)
	if int32(uint32(dd)>>(uint(aU)%32))&1 != 0 {
		u = g
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+8))))
	if de != 0 {
		goto aa
	}
	df = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if df == 1 {
		u = g
		goto d
	}
	aW = 1
	aX = aU&131071 + aW
	dg = 0
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT+int32(uint32(aX)>>3)&32764-256)))))
	if int32(uint32(dh)>>(uint(aX)%32))&aW == dg {
		u = g
		goto d
	}
	m.StepsLeft = c - 1
	Fn3593(m, g)
	a = m.M
	c = m.StepsLeft
	u = g
d:
	j = u
p:
	if j != 0 {
		goto ab
	}
ac:
	if j == 0 {
		goto B
	}
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk != 25542440 {
		goto B
	}
	v = j
ad:
	ff = int64(*(*int8)(unsafe.Add(a, uint32(v+40))))
	fF = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fg = *(*int64)(unsafe.Add(a, uint32(v+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(v+32)))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(fg)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25536176
	aZ = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_trunc_sat_f64_s(fF)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ff&4294967295 | -541165879296
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(do)))
	w = b + 96
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if al == 0 {
		goto ae
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if a0 != dp {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(al)))
	a2 = dq
af:
	dr = *(*int32)(unsafe.Add(a, uint32(v)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if a2 == du {
		goto ag
	}
C:
	fh = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fi
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 212
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aZ
	m.StepsLeft = c - 1
	dv = Fn8289(m, l0, b+220)
	a = m.M
	c = m.StepsLeft
	if dv == 0 {
		goto I
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(w))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
ag:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = D
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	fl = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fm
	m.StepsLeft = c - 1
	dz = Fn8290(m, l0, w, b+56)
	a = m.M
	c = m.StepsLeft
	if dz == D {
		I = D
		goto f
	}
	r = b + 232
	a3 = b + 208
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	b9 = 1000000000
	ca = base.I64_div_s(b8, b9)
	aB = b8 - ca*b9
	a4 = base.I32_wrap_i64(aB)
	if aB < 0 {
		goto ah
	}
	am = a4
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	P = a5 + am
	if base.B2i32(am < 0) == base.B2i32(P < a5) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
K:
	N = L
	goto S
M:
	i = p
	goto o
N:
	i = p
	goto o
O:
	i = p
	goto o
P:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	i = f
	goto o
Q:
	if p != i {
		p = i
		goto L
	}
	goto R
T:
	if b7 != -498216206336 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	aO = base.I32_wrap_i64(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aP
	if aO == 0 {
		b4 = aP
		goto u
	}
	m.StepsLeft = c - 1
	cZ = Fn8036(m, l0, b+240, b+208)
	a = m.M
	c = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	if cZ == 0 {
		W = O
		goto m
	}
	goto U
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	m.StepsLeft = c - 1
	cX = Fn6542(m, l0, l2, b+208)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	if aN != 0 {
		goto al
	}
am:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = cY
	goto u
al:
	m.StepsLeft = c - 1
	Fn1062(m, aN)
	a = m.M
	c = m.StepsLeft
	goto am
B:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if dN == 25536320 {
		goto an
	}
	s = ar
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+4)))
	if dO&48 != 0 {
		goto ap
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if dP != 25437567 {
		goto aq
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+672))
	dS = *(*int32)(unsafe.Add(a, uint32(bl)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dR == dT {
		goto ar
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+9)))
	if dU != 0 {
		x = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if h == 0 {
		x = h
		goto e
	}
	as = h & -1048576
	dV = *(*int32)(unsafe.Add(a, uint32(as)))
	if dV != 0 {
		x = h
		goto e
	}
	bn = as - -64
	dW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn+int32(uint32(h)>>6)&16380-256)))))
	bo = int32(uint32(h) >> 3)
	if int32(uint32(dW)>>(uint(bo)%32))&1 != 0 {
		x = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(as)+32))
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)+8))))
	if dX != 0 {
		goto as
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if dY == 1 {
		x = h
		goto e
	}
	bq = 1
	br = bo&131071 + bq
	dZ = 0
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn+int32(uint32(br)>>3)&32764-256)))))
	if int32(uint32(d0)>>(uint(br)%32))&bq == dZ {
		x = h
		goto e
	}
	m.StepsLeft = c - 1
	Fn3593(m, h)
	a = m.M
	c = m.StepsLeft
	x = h
e:
	l = x
q:
	if l != 0 {
		goto at
	}
au:
	if l == 0 {
		goto D
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d3 != 25536320 {
		goto D
	}
	at = l
av:
	au = *(*int32)(unsafe.Add(a, uint32(at+16)))
	ft = *(*int64)(unsafe.Add(a, uint32(at+24)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d4
	Q = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.StepsLeft = c - 1
	d7 = Fn1079(m, d6, l0, b+96)
	a = m.M
	c = m.StepsLeft
	if d7 == Q {
		H = Q
		goto g
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = cs & -4294967296
	if ct != -523986010112 {
		goto aw
	}
ax:
	R = au & 255
	z = int32(uint32(au)>>8) & 15
	E = au >> 12
	if uint32(E+271820) < 547580 {
		goto n
	}
	if E < 0 {
		goto ay
	}
	if E != 275760 {
		goto r
	}
	if z == 9 {
		goto az
	}
	if uint32(z) < 10 {
		goto n
	}
r:
	bx = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, bx, 1)
	a = m.M
	c = m.StepsLeft
	H = bx
	goto g
V:
	v = ai
	goto ad
X:
	j = q
	goto p
Y:
	j = q
	goto p
Z:
	j = q
	goto p
aa:
	m.StepsLeft = c - 1
	Fn3537(m, g)
	a = m.M
	c = m.StepsLeft
	j = g
	goto p
ab:
	if q != j {
		q = j
		goto W
	}
	goto ac
ae:
	a1 = 0
	if a0 == a1 {
		a2 = a1
		goto af
	}
	goto C
aA:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	cr = cq & -4294967296
	if cr != -523986010112 {
		goto aB
	}
aC:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = fr
	dK = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = dK
	fs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = fs
	I = 1
	goto f
E:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	am = a4 + 1000000000
	goto ai
aj:
	cb = aB>>63 + ca
	cc = *(*int64)(unsafe.Add(a, uint32(a3)))
	J = cc + cb
	an = base.B2i32(cb < 0) ^ base.B2i32(J < cc)
	if 1000000000 <= P {
		goto aD
	}
	if an != 0 {
		goto E
	}
	cf = J
	ao = P
aE:
	a6 = 1000000
	ap = base.I32_div_s(ao, a6)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ap
	a7 = ao - ap*a6
	a8 = 1000
	a9 = base.I32_div_s(a7, a8)
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = a7 - a9*a8
	aD = 1000
	y = base.I64_extend_i32_s(ap) + cf*aD
	cg = base.I64_div_s(y, aD)
	B = 63
	ch = 60
	ci = base.I64_rem_s((y-cg*aD)>>(uint(B)%64)+cg, ch)
	ba = 60
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = base.I32_wrap_i64(ci>>(uint(B)%64))&ba + base.I32_wrap_i64(ci)
	cj = 60000
	ck = base.I64_div_s(y, cj)
	cl = base.I64_rem_s((y-ck*cj)>>(uint(B)%64)+ck, ch)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = base.I32_wrap_i64(cl>>(uint(B)%64))&ba + base.I32_wrap_i64(cl)
	cm = 3600000
	cn = base.I64_div_s(y, cm)
	co = base.I64_rem_s((y-cn*cm)>>(uint(B)%64)+cn, int64(24))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = base.I32_wrap_i64(co>>(uint(B)%64))&24 + base.I32_wrap_i64(co)
	fn = base.I64_div_u_s(y+46387767571200000, int64(86400000))
	bb = 3
	bc = base.I32_wrap_i64(fn)<<2 | bb
	bd = 146097
	be = base.I32_div_u_s(bc, bd)
	cp = base.I64_extend_i32_u(bc-be*bd|bb) * 2939745
	aq = base.I32_wrap_i64(cp)
	dB = base.B2i32(3598247879 < uint32(aq))
	*(*int32)(unsafe.Add(a, uint32(r))) = be*100 + base.I32_wrap_i64(int64(uint64(cp)>>32)) + dB - 1468000
	dC = base.I32_div_u_s(aq, int32(11758980))
	bf = dC*2141 + 132377
	if 3598247879 < uint32(aq) {
		goto aF
	}
	bg = 1
aG:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = int32(uint32(bf)>>16) + bg
	dD = base.I32_div_u_s(bf&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dD + 1
	goto aA
aD:
	aC = J + 1
	dA = base.B2i32(aC < J)
	if an|dA != 0 {
		goto E
	}
	if aC < J {
		goto aH
	}
	cd = aC
aI:
	if an != 0 {
		goto aJ
	}
	ce = cd
aK:
	cf = ce
	ao = P - 1000000000
	goto aE
aH:
	cd = 0
	goto aI
aJ:
	ce = 1
	goto aK
aF:
	bg = -11
	goto aG
aB:
	if cr != -498216206336 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	bj = base.I32_wrap_i64(cq)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bk
	if bj == 0 {
		b3 = bk
		goto v
	}
	m.StepsLeft = c - 1
	dH = Fn8036(m, l0, b+216, b+56)
	a = m.M
	c = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	if dH == 0 {
		I = D
		goto f
	}
	goto aC
aL:
	bh = 0
	dE = m.G0
	k = dE - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	m.StepsLeft = c - 1
	dF = Fn6542(m, l0, l2, k+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(k))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, k)
	a = m.M
	c = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	if bi != 0 {
		goto aM
	}
aN:
	m.G0 = k + 16
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b3 = dG
	goto v
aM:
	m.StepsLeft = c - 1
	Fn1062(m, bi)
	a = m.M
	c = m.StepsLeft
	goto aN
D:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 208 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25524824
	by = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ef
	A = 0
	S = b + 224
	m.StepsLeft = c - 1
	eg = Fn7780(m, l0, aF, S)
	a = m.M
	c = m.StepsLeft
	if eg == A {
		b1 = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25536196
	av = b + 96
	T = 0
	base.MemoryFill(m, av, T, int32(112))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | 4
	ab = -1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	m.StepsLeft = c - 1
	ei = Fn7820(m, l0, S, aF, 11257, T, T, av)
	a = m.M
	c = m.StepsLeft
	if ei == T {
		G = A
		goto h
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	cv = cu & -4294967296
	if cv != -523986010112 {
		goto aO
	}
	bE = 0
aP:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bF
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	e = b + 232
	m.StepsLeft = c - 1
	eq = Fn8024(m, l0, S, av, bE, e)
	a = m.M
	c = m.StepsLeft
	if eq == bF {
		G = A
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(U+271820) < 547580 {
		goto b
	}
	if U < 0 {
		goto aQ
	}
	if U != 275760 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bJ == 9 {
		goto aR
	}
	if bJ < 10 {
		goto b
	}
i:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, 0, 1)
	a = m.M
	c = m.StepsLeft
	bK = 0
aS:
	G = bK
	goto h
an:
	at = ar
	goto av
ap:
	l = s
	goto q
aq:
	l = s
	goto q
ar:
	l = s
	goto q
as:
	m.StepsLeft = c - 1
	Fn3537(m, h)
	a = m.M
	c = m.StepsLeft
	l = h
	goto q
at:
	if s != l {
		s = l
		goto ao
	}
	goto au
aw:
	if ct != -498216206336 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	bu = base.I32_wrap_i64(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bv
	if bu == 0 {
		b2 = bv
		goto w
	}
	m.StepsLeft = c - 1
	eb = Fn8036(m, l0, b+240, b+208)
	a = m.M
	c = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	if eb == 0 {
		H = Q
		goto g
	}
	goto ax
aT:
	bs = 0
	d8 = m.G0
	n = d8 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bs
	m.StepsLeft = c - 1
	d9 = Fn6542(m, l0, l2, n+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(n))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, n)
	a = m.M
	c = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bs
	if bt != 0 {
		goto aU
	}
aV:
	m.G0 = n + 16
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = ea
	goto w
aU:
	m.StepsLeft = c - 1
	Fn1062(m, bt)
	a = m.M
	c = m.StepsLeft
	goto aV
ay:
	ee = base.B2i32(z == 4)
	if ee&base.B2i32(R == 19)|base.B2i32(E != -271821) != 0 {
		goto r
	}
	if z == 4 {
		goto aW
	}
	bw = base.B2i32(4 < uint32(z))
aX:
	if bw != 0 {
		goto n
	}
	goto r
aW:
	bw = base.B2i32(19 < uint32(R))
	goto aX
az:
	if 14 <= uint32(R) {
		goto r
	}
	goto n
aO:
	if cv != -498216206336 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d
	bB = base.I32_wrap_i64(cu)
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bC
	if bB == 0 {
		b0 = bC
		goto y
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	m.StepsLeft = c - 1
	em = Fn8036(m, l0, b+240, b+56)
	a = m.M
	c = m.StepsLeft
	if em == bD {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	bE = en
	goto aP
aY:
	bz = 0
	ej = m.G0
	o = ej - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bz
	m.StepsLeft = c - 1
	ek = Fn6542(m, l0, l2, o+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ek
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(o))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, o)
	a = m.M
	c = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bz
	if bA != 0 {
		goto aZ
	}
a0:
	m.G0 = o + 16
	el = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b0 = el
	goto y
aZ:
	m.StepsLeft = c - 1
	Fn1062(m, bA)
	a = m.M
	c = m.StepsLeft
	goto a0
b:
	fu = *(*int64)(unsafe.Add(a, uint32(S)))
	fv = *(*int64)(unsafe.Add(a, uint32(e)))
	fw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	fx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	fy = *(*int64)(unsafe.Add(a, uint32(e)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = ey
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = fy
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = fx
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = fw
	*(*int64)(unsafe.Add(a, uint32(l3))) = fv
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = fu
	bK = 1
	goto aS
aQ:
	if U != -271821 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(aw == 4)&base.B2i32(bG == 19) == 0 {
		goto a1
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if er != 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if es != 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if et != 0 {
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if eu != 0 {
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ev != 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ew != 0 {
		goto b
	}
	goto i
a1:
	bH = 4
	if aw == bH {
		goto a2
	}
	bI = base.B2i32(bH < aw)
a3:
	if bI != 0 {
		goto b
	}
	goto i
a2:
	bI = base.B2i32(19 < bG)
	goto a3
aR:
	ex = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 14 <= ex {
		goto i
	}
	goto b
t:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	cx = cw & -4294967296
	if cx == -523986010112 {
		goto a4
	}
	if cx != -498216206336 {
		goto a5
	}
	bP = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = base.I32_wrap_i64(cw)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bR
	if bQ == 0 {
		bX = bP
		bY = bR
		goto z
	}
	m.StepsLeft = c - 1
	eG = Fn8036(m, l0, b+216, b+268)
	a = m.M
	c = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, uint32(b)+208))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	if eG == 0 {
		F = 0
		goto k
	}
a4:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(V+271820) < 547580 {
		goto a
	}
	if V < 0 {
		goto a6
	}
	if V != 275760 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bV == 9 {
		goto a7
	}
	if bV < 10 {
		goto a
	}
j:
	bW = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, bW, 1)
	a = m.M
	c = m.StepsLeft
	F = bW
	goto k
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	m.StepsLeft = c - 1
	eE = Fn6542(m, l0, l2, b+268)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8477868
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+32, 2)
	a = m.M
	c = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	if bO != 0 {
		goto a8
	}
a9:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bX = l0 + 12
	bY = eF
	goto z
a8:
	m.StepsLeft = c - 1
	Fn1062(m, bO)
	a = m.M
	c = m.StepsLeft
	goto a9
a6:
	if V != -271821 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if base.B2i32(az == 4)&base.B2i32(bS == 19) == 0 {
		goto ba
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eM != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eO != 0 {
		goto a
	}
	goto j
ba:
	bT = 4
	if az == bT {
		goto bb
	}
	bU = base.B2i32(bT < az)
bc:
	if bU != 0 {
		goto a
	}
	goto j
bb:
	bU = base.B2i32(19 < bS)
	goto bc
a7:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 14 <= eP {
		goto j
	}
	goto a
	goto a
}
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cg, iz, d, ej, ek, iA, iB, el, em, P, j, ch, q, ci, t, iC int32
	var en, Q, cj, aN, eo, iD, ep, iE, iF, ck, iG, iH, iI, iJ, iK, eq int32
	var er, iL, iM, iN, iO, es, iP, iQ, et, iR, iS, iT, r, u, bg, iU int32
	var eu, bh, cl, bi, iV, ev, bj, cm, bk, iW, cn, bl, co, bm, iX, ew int32
	var ex, ab, ac, aO, iY, bn, cp, iZ, ey, ez, eA, eB, cq, eC, cr, as int32
	var at, bo, eD, i0, eE, eF, cs, eG, au, eH, bp, i1, ct, cu, eI, eJ int32
	var eK, s, eL, i2, c, eM, eN, eO, k, i3, cv, i, i4, eP, eQ, bq int32
	var cw, eR, aP, eS, i5, i6, eT, i7, eU, i8, i9, ja, eV, eW, eX, eY int32
	var eZ, cx, jb, e0, jc, e1, jd, e2, je, e3, e4, jf, cy, e5, aQ, e6 int32
	var e7, e8, o, jg, T, e9, jh, av, cz, br, aw, cA, cB, cC, ji, jj int32
	var fa, fb, cD, cE, cF, jk, jl, fc, fd, cG, cH, fe, jm, jn, jo, jp int32
	var ff, fg, jq, l, fh, v, fi, bs, U, R, jr, fj, js, jt, cI, ju int32
	var aR, V, W, bt, jv, fk, bu, cJ, bv, jw, fl, bw, cK, bx, jx, cL int32
	var by, cM, bz, jy, fm, fn, ad, ae, aS, jz, bA, cN, jA, fo, fp, fq int32
	var fr, cO, fs, cP, ax, ay, bB, ft, jB, fu, fv, bC, af, bD, jC, fw int32
	var S, fx, bE, fy, jD, aT, fz, bF, aU, fA, jE, X, fB, jF, az, cQ int32
	var bG, aA, cR, cS, cT, jG, jH, fC, fD, cU, cV, cW, jI, jJ, fE, fF int32
	var cX, cY, fG, jK, fH, jL, jM, jN, fI, cZ, c0, jO, Y, Z, bH, jP int32
	var fJ, bI, c1, bJ, jQ, fK, bK, c2, bL, jR, c3, bM, c4, bN, jS, fL int32
	var fM, ag, ah, aV, jT, bO, c5, jU, fN, fO, fP, fQ, c6, fR, c7, aB int32
	var aC, bP, fS, jV, fT, fU, c8, fV, aW, w, jW, bQ, fW, bR, fX, jX int32
	var c9, fY, fZ, da, f0, f1, db, dc, dd, bS, f2, de, df, f3, f4, jY int32
	var e, jZ, j0, j1, f5, j2, j3, j4, j5, ai, bT, dg, x, j6, f6, f7 int32
	var j7, y, dh, aX, f8, j8, f9, j9, ka, di, kb, kc, kd, ke, kf, ga int32
	var gb, kg, kh, ki, kj, gc, kk, kl, km, kn, ko, gd, kp, kq, kr, ks int32
	var aj, bU, dj, z, kt, ge, gf, ku, A, dk, aY, gg, kv, gh, kw, kx int32
	var dl, ky, kz, kA, kB, kC, gi, gj, kD, kE, kF, kG, gk, kH, kI, kJ int32
	var f, kK, kL, kM, gl, kN, kO, kP, kQ, ak, bV, dm, B, kR, gm, gn int32
	var kS, C, dn, aZ, gp, kT, gq, kU, kV, do, kW, kX, kY, kZ, k0, gr int32
	var gs, k1, k2, k3, k4, gt, k5, k6, k7, k8, k9, gu, la, lb, lc, ld int32
	var al, bW, dp, D, le, gv, gw, lf, E, dq, a0, gx, lg, gy, lh, li int32
	var dr, lj, lk, ll, lm, ln, gz, gA, lo, lp, lq, lr, gB, ls, lt, ds int32
	var dt, g, lu, lv, lw, gC, lx, ly, lz, lA, am, bX, du, F, lB, gD int32
	var gE, lC, G, dv, a1, gF, lD, gG, lE, lF, dw, lG, lH, lI, lJ, lK int32
	var gH, gI, lL, lM, lN, lO, gJ, lP, lQ, lR, lS, lT, gK, lU, lV, lW int32
	var lX, an, bY, dx, H, lY, gL, gM, lZ, I, dy, a2, gN, l4, gO, l5 int32
	var l6, dz, l7, l8, l9, ma, mb, gP, gQ, mc, md, me, mf, gR, mg, mh int32
	var gS, bZ, a3, dA, gT, mi, h, mj, mk, ml, gU, mm, mn, mo, mp, ao int32
	var b0, dB, J, mq, gV, gW, mr, K, dC, a4, gX, ms, gY, mt, mu, dD int32
	var mv, mw, mx, my, mz, gZ, g0, mA, mB, mC, mD, g1, mE, mF, mG, mH int32
	var mI, g2, mJ, mK, mL, mM, ap, b1, dE, L, mN, g3, g4, mO, N, dF int32
	var a5, g5, mP, g6, mQ, mR, dG, mS, mT, mU, mV, mW, g7, g8, mX, mY int32
	var mZ, m0, g9, m1, m2, aD, aE, aF, aG, m3, ha, m4, m5, m6, aa, dH int32
	var m7, m8, dI, m9, na, nb, nc, hb, nd, hc, a6, ne, nf, b2, ng, nh int32
	var hd, he, ni, nj, hf, nk, hg, nl, nm, nn, no, hh, np, hi, nq, hj int32
	var hk, hl, nr, a7, dJ, hm, dK, hn, ns, p, O, b3, nt, ho, b4, dL int32
	var b5, nu, hp, b6, dM, b7, nv, dN, b8, dO, b9, nw, hq, hr, aq, ar int32
	var a8, nx, ca, dP, ny, hs, ht, hu, hv, dQ, hw, dR, aH, aI, cb, hx int32
	var nz, hy, hz, dS, dT, hA, dU, dV, hB, hC, nA, hD, hE, nB, hF, nC int32
	var nD, nE, nF, nG, a9, dW, hG, dX, hH, nH, nI, hI, hJ, dY, hK, hL int32
	var dZ, hM, hN, d0, hO, d1, d2, cc, hP, hQ, ba, hR, nJ, nK, bb, hS int32
	var hT, hU, nL, hV, hW, cd, hX, d3, hY, nM, hZ, h0, nN, nO, aJ, h1 int32
	var bc, d4, h2, d5, h3, h4, h5, d6, h6, nP, nQ, nR, nS, nT, h7, h8 int32
	var h9, ia, ib, d7, d8, d9, nU, ce, ic, nV, id, nW, ie, nX, ig, nY int32
	var nZ, ih, n0, n1, ii, aK, cf, aL, ea, ij, eb, ik, il, im, ec, in int32
	var n2, n3, ed, io, n4, ip, aM, iq, bd, ee, ir, ef, is, it, iu, eg int32
	var iv, n5, n6, n7, n8, n9, oa, be, eh, iw, ei, ix, ob, n, oc, iy int32
	var bf int32
	var od, oe, of, og, oh, oi, oj, ok, ol int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iG, iJ, kb, ke, ky, kB, kW, kZ, lj, lm, lG, lJ, l7, ma, mv, my
	_, _ = mS, mV
	cg = 0
	iz = m.G0
	d = iz - 176
	m.G0 = d
	ej = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cg < ej {
		bf = d
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ek == 0 {
		goto aw
	}
	if ej == -124 {
		goto ax
	}
ay:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch iA {
	case 0:
		P = 8637602
		goto x
	case 1:
		goto az
	case 2:
		goto aA
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = bf + 176
	m.StepsLeft = b
	return
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	bf = d
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto ay
x:
	j = l0 + 4
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = ch
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+104)) = uint16(ch)
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d + 105
	q = d + 96
	ci = m.G0
	t = ci + -64
	m.G0 = t
	iC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ch < iC {
		goto c
	}
	if P|0 != 0 {
		goto aB
	}
	en = 0
aC:
	if en == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Q = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	if Q <= 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+52))
	eo = cj + aN
	if eo == P {
		goto aE
	}
	if base.B2i32(uint32(P) < uint32(cj))|base.B2i32(uint32(eo) <= uint32(P)) != 0 {
		goto H
	}
	iF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Q < iF-aN {
		goto H
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ci + -47
	m.StepsLeft = b - 1
	iG = Fn8440(m, ci+-56, P, Q, l3)
	a = m.M
	b = m.StepsLeft
	iH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(t)+60))
	m.StepsLeft = b - 1
	iJ = Fn8440(m, q, iH, iI, l3)
	a = m.M
	b = m.StepsLeft
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if iK == ck {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eq == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, eq)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = t - -64
	et = *(*int32)(unsafe.Add(a, uint32(l3)))
	if et <= 0 {
		goto aF
	}
	hl = et
aG:
	if hl != 7 {
		n = d
		goto b
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if nr != 2 {
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a7 == 0 {
		goto y
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hm = 0
	if base.B2i32(dJ == hm)|base.B2i32(dJ == 25542640) == hm {
		goto aH
	}
aI:
	dK = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	hn = 0
	if base.B2i32(dK == hn)|base.B2i32(dK == 25542640) == hn {
		goto aJ
	}
aK:
	if a7 == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
y:
	ns = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ns)
	n = d
b:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+104)))
	if oc == 0 {
		bf = n
		goto l
	}
	iy = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if iy == 25542640 {
		bf = n
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, iy)
	a = m.M
	b = m.StepsLeft
	bf = n
	goto l
az:
	P = l0 + 19
	goto x
aA:
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	el = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	if el != 0 {
		goto aL
	}
	em = 8637602
aM:
	P = em
	goto x
aL:
	em = el
	goto aM
aB:
	en = 1
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
aE:
	iD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if !(iD-aN <= Q) {
		ep = Q + aN
		*(*int32)(unsafe.Add(a, uint32(q)+52)) = ep
		iE = 0
		*(*uint8)(unsafe.Add(a, uint32(ep+cj))) = uint8(iE)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto c
H:
	er = 0
	m.StepsLeft = b - 1
	iL = Fn8438(m, q, Q+aN+1, er, l3)
	a = m.M
	b = m.StepsLeft
	if iL == er {
		goto c
	}
	if Q != 0 {
		goto aN
	}
aO:
	iO = *(*int32)(unsafe.Add(a, uint32(q)+52))
	es = iO + Q
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = es
	iP = *(*int32)(unsafe.Add(a, uint32(q)))
	iQ = 0
	*(*uint8)(unsafe.Add(a, uint32(iP+es))) = uint8(iQ)
	goto c
aN:
	iM = *(*int32)(unsafe.Add(a, uint32(q)))
	iN = *(*int32)(unsafe.Add(a, uint32(q)+52))
	base.MemoryCopy(m, iM+iN, P, Q)
	goto aO
aP:
	p = *(*int32)(unsafe.Add(a, uint32(d)+96))
	O = *(*int32)(unsafe.Add(a, uint32(d)+148))
	b3 = 0
	if base.B2i32(p&3 == b3)|base.B2i32(O == b3) == b3 {
		goto aQ
	}
	aq = p
	ar = O
	a8 = base.B2i32(O != b3)
r:
	if a8 == 0 {
		goto I
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if base.B2i32(64 == nx)|base.B2i32(uint32(ar) < 4) == 0 {
		goto aR
	}
	hw = aq
	dR = ar
aS:
	if dR == 0 {
		goto I
	}
	aH = hw
	aI = dR
m:
	cb = aH
	hx = aI
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if 64 == nz {
		goto aU
	}
	hy = 1
	hz = hx - hy
	if hz != 0 {
		cb = cb + hy
		hx = hz
		goto aT
	}
I:
	dS = 0
aV:
	if p != 0 {
		goto aW
	}
aX:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hA != 1 {
		hE = hA
		goto J
	}
	n = d
	goto b
aF:
	iR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(l2)))
	iT = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+96))
	u = *(*int32)(unsafe.Add(a, uint32(d)+148))
	bg = 0
	if base.B2i32(r&3 == bg)|base.B2i32(u == bg) == bg {
		goto aY
	}
	ab = r
	ac = u
	aO = base.B2i32(u != bg)
s:
	if aO == 0 {
		goto K
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(64 == iY)|base.B2i32(uint32(ac) < 4) == 0 {
		goto aZ
	}
	eC = ab
	cr = ac
a0:
	if cr == 0 {
		goto K
	}
	as = eC
	at = cr
n:
	bo = as
	eD = at
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if 64 == i0 {
		goto a2
	}
	eE = 1
	eF = eD - eE
	if eF != 0 {
		bo = bo + eE
		eD = eF
		goto a1
	}
K:
	cs = 0
a3:
	eG = 0
	if r == eG {
		ct = cg
		cu = eG
		goto L
	}
	if cs != 0 {
		goto a4
	}
	au = -1
a5:
	if au == -1 {
		ct = cg
		cu = 0
		goto L
	}
	eH = 0
	if eH < au {
		goto a6
	}
	bp = eH
a7:
	if bp < u {
		goto a8
	}
a9:
	ct = r + au
	cu = u - au
L:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ct
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = ek
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = iT
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = iR
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = iS
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25543276
	od = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = of
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d + 96
	eI = d + 40
	eJ = d + 32
	eK = d + 24
	s = d + 56
	eL = 0
	i2 = m.G0
	c = i2 - 224
	m.G0 = c
	eM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eL < eM {
		goto t
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = eN
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(eN)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c + 177
	if eM == -124 {
		goto ba
	}
bb:
	eO = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eO == 0 {
		goto bc
	}
	k = c + 112
	i3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	cv = m.G0
	i = cv + -64
	m.G0 = i
	i4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i4 {
		goto bd
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = eQ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(eQ)
	bq = cv + -47
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bq
	cw = i3
	eR = eO
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	eS = 255
	if base.B2i32(10 <= uint32((aP-48)&eS))&base.B2i32(25 < uint32((aP&-33-65)&eS)) != 0 {
		goto bf
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	i6 = Fn8438(m, cv+-56, i5+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if i6 != 0 {
		goto bg
	}
bh:
	eV = 1
	eW = eR - eV
	if eW != 0 {
		cw = cw + eV
		eR = eW
		goto be
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if eX == 0 {
		goto bi
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	cx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cx
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(jb)
	if eZ == bq {
		goto bj
	}
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(jc)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bq
M:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eX
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 0
N:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if jd == 0 {
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e2 == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, e2)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = i - -64
	je = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < je {
		goto A
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(e3)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 65
	e4 = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if e4 != 0 {
		goto bk
	}
bl:
	l = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if 2 <= uint32(l) {
		goto bm
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if hb == 0 {
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+164))
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	a6 = hb + nd + 2
	ne = *(*int32)(unsafe.Add(a, uint32(s)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+12))
	m.StepsLeft = b - 1
	b2 = m.T0[nf].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, s, a6, a6, hc, a6, c)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
a:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if no == 0 {
		goto A
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if hh == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, hh)
	a = m.M
	b = m.StepsLeft
A:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if np == 0 {
		goto O
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hi == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, hi)
	a = m.M
	b = m.StepsLeft
O:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if nq == 0 {
		goto t
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if hj == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, hj)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = c + 224
	hk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hk <= 0 {
		goto aP
	}
	hl = hk
	goto aG
aY:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if iU == 64 {
		goto bp
	}
	eu = 1
	bh = u - eu
	cl = 0
	bi = r + eu
	if base.B2i32(bi&3 == cl)|base.B2i32(bh == cl) != 0 {
		ab = bi
		ac = bh
		aO = base.B2i32(bh != cl)
		goto s
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if iV == 64 {
		as = bi
		at = bh
		goto n
	}
	ev = 2
	bj = u - ev
	cm = 0
	bk = r + ev
	if base.B2i32(bk&3 == cm)|base.B2i32(bj == cm) != 0 {
		ab = bk
		ac = bj
		aO = base.B2i32(bj != cm)
		goto s
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if iW == 64 {
		as = bk
		at = bj
		goto n
	}
	cn = 3
	bl = u - cn
	co = 0
	bm = r + cn
	if base.B2i32(bm&cn == co)|base.B2i32(bl == co) != 0 {
		ab = bm
		ac = bl
		aO = base.B2i32(bl != co)
		goto s
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if iX == 64 {
		as = bm
		at = bl
		goto n
	}
	ew = 4
	ex = u - ew
	ab = r + ew
	ac = ex
	aO = base.B2i32(ex != 0)
	goto s
bp:
	as = r
	at = u
	goto n
aZ:
	bn = ab
	cp = ac
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	ey = iZ ^ 1077952576
	ez = -2139062144
	if (16843008-ey|ey)&ez != ez {
		as = bn
		at = cp
		goto n
	}
	eA = 4
	eB = bn + eA
	cq = cp - eA
	if 3 < uint32(cq) {
		bn = eB
		cp = cq
		goto bq
	}
	eC = eB
	cr = cq
	goto a0
a2:
	cs = bo
	goto a3
a4:
	au = cs - r
	goto a5
a6:
	bp = au
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = bp
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(r+bp))) = uint8(i1)
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto t
bd:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eP
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(eP)
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 121
	goto z
bf:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = e1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(e1)
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 121
	goto N
bg:
	eT = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = eT + 1
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32((aP-65)&255) < 26 {
		goto br
	}
	eU = aP
bs:
	*(*uint8)(unsafe.Add(a, uint32(eT+i7))) = uint8(eU)
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	ja = 0
	*(*uint8)(unsafe.Add(a, uint32(i8+i9))) = uint8(ja)
	goto bh
br:
	eU = aP | 32
	goto bs
bi:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = eY
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(eY)
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 121
	goto N
bj:
	e0 = c + 121
	*(*int32)(unsafe.Add(a, uint32(k))) = e0
	if cx == 0 {
		goto M
	}
	base.MemoryCopy(m, e0, bq, cx)
	goto M
bk:
	jf = *(*int32)(unsafe.Add(a, uint32(eK)))
	cy = jf
	e5 = e4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	e6 = 255
	if base.B2i32(uint32((aQ-48)&e6) < 10)|base.B2i32(uint32((aQ&223-65)&e6) < 26) != 0 {
		goto P
	}
	e7 = aQ - 43
	if int32(1)<<(uint(e7)%32)&21 != 0 {
		goto bu
	}
	e8 = 0
bv:
	if base.B2i32(aQ == 95)|e8 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
bw:
	jq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jq {
		goto a
	}
	goto bl
P:
	o = c + 56
	jg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = jg + 2
	e9 = 0
	jh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e9 < jh {
		cG = e9
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if T <= av {
		cG = 1
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+52))
	br = cz + 1
	aw = T + av
	if base.B2i32(aw <= T)|base.B2i32(aw <= 0) != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	cA = Fn1061(m, aw)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto Q
	}
	if cz < 0 {
		goto R
	}
	if br < av {
		goto bx
	}
	cB = av
by:
	if cB < aw {
		goto bz
	}
	cC = aw
bA:
	if cC == 0 {
		goto R
	}
	ji = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, cA, ji, cC)
R:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if jj == 0 {
		goto S
	}
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	if fa == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, fa)
	a = m.M
	b = m.StepsLeft
S:
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	cH = fb
T:
	if cH != 0 {
		goto bB
	}
bC:
	ff = 1
	fg = e5 - ff
	if fg != 0 {
		cy = cy + ff
		e5 = fg
		goto bt
	}
	goto bw
bu:
	e8 = base.B2i32(uint32(e7) <= 4)
	goto bv
B:
	cH = cG
	goto T
Q:
	if T <= 0 {
		goto U
	}
	m.StepsLeft = b - 1
	cD = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto U
	}
	if cz < 0 {
		goto V
	}
	if br < av {
		goto bD
	}
	cE = av
bE:
	if cE < T {
		goto bF
	}
	cF = T
bG:
	if cF == 0 {
		goto V
	}
	jk = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, cD, jk, cF)
V:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if jl == 0 {
		goto W
	}
	fc = *(*int32)(unsafe.Add(a, uint32(o)))
	if fc == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, fc)
	a = m.M
	b = m.StepsLeft
W:
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	cH = fd
	goto T
bx:
	cB = br
	goto by
bz:
	cC = cB
	goto bA
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	cG = 0
	goto B
bD:
	cE = br
	goto bE
bF:
	cF = cE
	goto bG
bB:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fe + 1
	jm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(fe+jm))) = uint8(aQ)
	jn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jp = 0
	*(*uint8)(unsafe.Add(a, uint32(jn+jo))) = uint8(jp)
	goto bC
bm:
	fh = 1
	v = *(*int32)(unsafe.Add(a, uint32(eI)))
	fi = v - fh
	bs = 0
	U = eL
	R = 64
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs == -1 {
		goto bI
	}
	if uint32(l) <= uint32(bs) {
		goto C
	}
	aR = bs + 1
	V = v + aR
	W = l - aR
	bt = 0
	if base.B2i32(V&3 == bt)|base.B2i32(W == bt) == bt {
		goto bJ
	}
	ad = V
	ae = W
	aS = base.B2i32(W != bt)
u:
	if aS == 0 {
		goto X
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(61 == jz)|base.B2i32(uint32(ae) < 4) == 0 {
		goto bK
	}
	fs = ad
	cP = ae
bL:
	if cP == 0 {
		goto X
	}
	ax = fs
	ay = cP
o:
	bB = ax
	ft = ay
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if 61 == jB {
		goto bN
	}
	fu = 1
	fv = ft - fu
	if fv != 0 {
		bB = bB + fu
		ft = fv
		goto bM
	}
X:
	bC = 0
bO:
	if bC == 0 {
		goto C
	}
	af = bC - v
	if af == -1 {
		goto C
	}
	if uint32(l) <= uint32(aR) {
		S = aR
		goto Y
	}
	bD = aR
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(bD+v))))
	if jC != 32 {
		S = bD
		goto Y
	}
	fw = bD + 1
	if l != fw {
		bD = fw
		goto bP
	}
	S = l
Y:
	if uint32(S) < uint32(af) {
		goto bQ
	}
	fx = af
bR:
	bE = af
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bE) <= uint32(S) {
		aT = fx
		goto bT
	}
	fy = bE - 1
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(bE+fi))))
	if jD == 32 {
		bE = fy
		goto bS
	}
	aT = fy + 1
bT:
	if S == aT {
		goto bU
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fz
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(fz)
	if uint32(S) < uint32(aT) {
		goto bV
	}
	cZ = S
bW:
	c0 = 0
	jO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c0 < jO {
		aD = cZ
		aE = U
		aF = c0
		aG = R
		goto p
	}
	if uint32(af) <= uint32(l) {
		goto bX
	}
	aW = -1
bY:
	w = bC + (fh - v)
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) < uint32(l) {
		goto b0
	}
b1:
	if aW == -1 {
		goto b2
	}
	bQ = aW
b3:
	if uint32(bQ) < uint32(w) {
		goto b4
	}
	fW = w
b5:
	bR = bQ
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bR) <= uint32(w) {
		c9 = fW
		goto b7
	}
	fX = bR - 1
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bR+fi))))
	if jX == 32 {
		bR = fX
		goto b6
	}
	c9 = fX + 1
b7:
	if w == c9 {
		goto b8
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	if base.B2i32(da == 0)|base.B2i32(da != f0) != 0 {
		de = da
		df = f0
		goto Z
	}
	f1 = 1
	db = fY + f1
	dc = fZ + f1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if bS == 0 {
		de = bS
		df = dd
		goto Z
	}
	f2 = 1
	if bS == dd {
		db = db + f2
		dc = dc + f2
		goto b9
	}
	de = bS
	df = dd
Z:
	f3 = de - df
	if f3 == 0 {
		goto ca
	}
	if 0 <= f3 {
		ds = U
		dt = R
		goto aa
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if U|base.B2i32(kJ == 0) != 0 {
		ds = U
		dt = R
		goto aa
	}
	f = c + 168
	kK = base.I32_extend8_s(R)
	kL = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m.StepsLeft = b - 1
	kM = Fn8438(m, f, kL+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if kM != 0 {
		goto cb
	}
cc:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dm = m.G0
	B = dm + -64
	m.G0 = B
	kR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < kR {
		goto d
	}
	gm = 0
	if ak|base.B2i32(bV == gm) != 0 {
		goto cd
	}
	gn = gm
ce:
	if gn == 0 {
		goto cf
	}
	if bV < 0 {
		goto cg
	}
	C = bV
ch:
	if C <= 0 {
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	gp = dn + aZ
	if gp == ak {
		goto ci
	}
	if base.B2i32(uint32(ak) < uint32(dn))|base.B2i32(uint32(gp) <= uint32(ak)) != 0 {
		goto ab
	}
	kV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C < kV-aZ {
		goto ab
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = do
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(do)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dm + -47
	m.StepsLeft = b - 1
	kW = Fn8440(m, dm+-56, ak, C, l3)
	a = m.M
	b = m.StepsLeft
	kX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	kZ = Fn8440(m, f, kX, kY, l3)
	a = m.M
	b = m.StepsLeft
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if k0 == do {
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if gr == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, gr)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = B - -64
	k7 = 61
	k8 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m.StepsLeft = b - 1
	k9 = Fn8438(m, f, k8+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if k9 != 0 {
		goto cj
	}
ck:
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dp = m.G0
	D = dp + -64
	m.G0 = D
	le = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < le {
		goto e
	}
	gv = 0
	if al|base.B2i32(bW == gv) != 0 {
		goto cl
	}
	gw = gv
cm:
	if gw == 0 {
		goto cn
	}
	if bW < 0 {
		goto co
	}
	E = bW
cp:
	if E <= 0 {
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	gx = dq + a0
	if gx == al {
		goto cq
	}
	if base.B2i32(uint32(al) < uint32(dq))|base.B2i32(uint32(gx) <= uint32(al)) != 0 {
		goto ac
	}
	li = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if E < li-a0 {
		goto ac
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = dr
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dp + -47
	m.StepsLeft = b - 1
	lj = Fn8440(m, dp+-56, al, E, l3)
	a = m.M
	b = m.StepsLeft
	lk = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(D)+60))
	m.StepsLeft = b - 1
	lm = Fn8440(m, f, lk, ll, l3)
	a = m.M
	b = m.StepsLeft
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if ln == dr {
		goto e
	}
	gz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if gz == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, gz)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = D - -64
	ds = 1
	dt = 59
aa:
	g = c + 168
	lu = base.I32_extend8_s(dt)
	lv = *(*int32)(unsafe.Add(a, uint32(g)+52))
	m.StepsLeft = b - 1
	lw = Fn8438(m, g, lv+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if lw != 0 {
		goto cr
	}
cs:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	du = m.G0
	F = du + -64
	m.G0 = F
	lB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < lB {
		goto f
	}
	gD = 0
	if am|base.B2i32(bX == gD) != 0 {
		goto ct
	}
	gE = gD
cu:
	if gE == 0 {
		goto cv
	}
	if bX < 0 {
		goto cw
	}
	G = bX
cx:
	if G <= 0 {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	gF = dv + a1
	if gF == am {
		goto cy
	}
	if base.B2i32(uint32(am) < uint32(dv))|base.B2i32(uint32(gF) <= uint32(am)) != 0 {
		goto ad
	}
	lF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G < lF-a1 {
		goto ad
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = dw
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = du + -47
	m.StepsLeft = b - 1
	lG = Fn8440(m, du+-56, am, G, l3)
	a = m.M
	b = m.StepsLeft
	lH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	lJ = Fn8440(m, g, lH, lI, l3)
	a = m.M
	b = m.StepsLeft
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if lK == dw {
		goto f
	}
	gH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if gH == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, gH)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = F - -64
	lR = 61
	lS = *(*int32)(unsafe.Add(a, uint32(g)+52))
	m.StepsLeft = b - 1
	lT = Fn8438(m, g, lS+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if lT != 0 {
		goto cz
	}
cA:
	an = w + v
	bY = c9 - w
	dx = m.G0
	H = dx + -64
	m.G0 = H
	lY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < lY {
		goto g
	}
	gL = 0
	if an|base.B2i32(bY == gL) != 0 {
		goto cB
	}
	gM = gL
cC:
	if gM == 0 {
		goto cD
	}
	if bY < 0 {
		goto cE
	}
	I = bY
cF:
	if I <= 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	gN = dy + a2
	if gN == an {
		goto cG
	}
	if base.B2i32(uint32(an) < uint32(dy))|base.B2i32(uint32(gN) <= uint32(an)) != 0 {
		goto ae
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I < l6-a2 {
		goto ae
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = dz
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(dz)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dx + -47
	m.StepsLeft = b - 1
	l7 = Fn8440(m, dx+-56, an, I, l3)
	a = m.M
	b = m.StepsLeft
	l8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(H)+60))
	m.StepsLeft = b - 1
	ma = Fn8440(m, g, l8, l9, l3)
	a = m.M
	b = m.StepsLeft
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if mb == dz {
		goto g
	}
	gP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if gP == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, gP)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = H - -64
	gS = ds
cH:
	bZ = gS
	a3 = 59
cI:
	dA = 1
	if aW != -1 {
		goto cJ
	}
	gT = -1
	mi = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bZ|base.B2i32(mi == 0) != 0 {
		aD = gT
		aE = bZ
		aF = dA
		aG = a3
		goto p
	}
	h = c + 168
	mj = base.I32_extend8_s(a3)
	mk = *(*int32)(unsafe.Add(a, uint32(h)+52))
	m.StepsLeft = b - 1
	ml = Fn8438(m, h, mk+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if ml != 0 {
		goto cK
	}
cL:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dB = m.G0
	J = dB + -64
	m.G0 = J
	mq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < mq {
		goto h
	}
	gV = 0
	if ao|base.B2i32(b0 == gV) != 0 {
		goto cM
	}
	gW = gV
cN:
	if gW == 0 {
		goto cO
	}
	if b0 < 0 {
		goto cP
	}
	K = b0
cQ:
	if K <= 0 {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	gX = dC + a4
	if gX == ao {
		goto cR
	}
	if base.B2i32(uint32(ao) < uint32(dC))|base.B2i32(uint32(gX) <= uint32(ao)) != 0 {
		goto af
	}
	mu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K < mu-a4 {
		goto af
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = dD
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(dD)
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dB + -47
	m.StepsLeft = b - 1
	mv = Fn8440(m, dB+-56, ao, K, l3)
	a = m.M
	b = m.StepsLeft
	mw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(J)+60))
	m.StepsLeft = b - 1
	my = Fn8440(m, h, mw, mx, l3)
	a = m.M
	b = m.StepsLeft
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if mz == dD {
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if gZ == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, gZ)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = J - -64
	mG = 61
	mH = *(*int32)(unsafe.Add(a, uint32(h)+52))
	m.StepsLeft = b - 1
	mI = Fn8438(m, h, mH+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if mI != 0 {
		goto cS
	}
cT:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dE = m.G0
	L = dE + -64
	m.G0 = L
	mN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < mN {
		goto i
	}
	g3 = 0
	if ap|base.B2i32(b1 == g3) != 0 {
		goto cU
	}
	g4 = g3
cV:
	if g4 == 0 {
		goto cW
	}
	if b1 < 0 {
		goto cX
	}
	N = b1
cY:
	if N <= 0 {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	g5 = dF + a5
	if g5 == ap {
		goto cZ
	}
	if base.B2i32(uint32(ap) < uint32(dF))|base.B2i32(uint32(g5) <= uint32(ap)) != 0 {
		goto ag
	}
	mR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N < mR-a5 {
		goto ag
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = dG
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dE + -47
	m.StepsLeft = b - 1
	mS = Fn8440(m, dE+-56, ap, N, l3)
	a = m.M
	b = m.StepsLeft
	mT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(L)+60))
	m.StepsLeft = b - 1
	mV = Fn8440(m, h, mT, mU, l3)
	a = m.M
	b = m.StepsLeft
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if mW == dG {
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if g7 == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, g7)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = L - -64
	aD = gT
	aE = 1
	aF = dA
	aG = a3
p:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if m3 == 0 {
		goto ah
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if ha == 25542640 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, ha)
	a = m.M
	b = m.StepsLeft
ah:
	if aF != 0 {
		bs = aD
		U = aE
		R = aG
		goto bH
	}
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
c0:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if aa <= 0 {
		goto a
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	m7 = *(*int32)(unsafe.Add(a, uint32(s)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+12))
	m.StepsLeft = b - 1
	dI = m.T0[m8].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, s, aa, aa, dH, aa, c)
	a = m.M
	b = m.StepsLeft
	if dI == dH {
		goto ai
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if m9 < aa {
		goto ai
	}
	if aa != 0 {
		goto c1
	}
c2:
	nb = *(*int32)(unsafe.Add(a, uint32(s)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+8))
	m.StepsLeft = b - 1
	m.T0[nc].(func(*base.Module, int32, int32, int32))(m, s, dI, aa)
	a = m.M
	b = m.StepsLeft
	goto a
c3:
	m4 = 64
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(m4)
	m5 = *(*int32)(unsafe.Add(a, uint32(s)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+8))
	m.StepsLeft = b - 1
	m.T0[m6].(func(*base.Module, int32, int32, int32))(m, s, cI, l)
	a = m.M
	b = m.StepsLeft
	goto a
bI:
	jr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if U&base.B2i32(jr <= 0) != 0 {
		goto c0
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	js = *(*int32)(unsafe.Add(a, uint32(s)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	m.StepsLeft = b - 1
	cI = m.T0[jt].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, s, l, l, fj, l, c)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		goto c4
	}
c5:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto a
c4:
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= ju {
		goto c3
	}
	goto c5
bJ:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if jv == 61 {
		goto c6
	}
	fk = 1
	bu = W - fk
	cJ = 0
	bv = V + fk
	if base.B2i32(bv&3 == cJ)|base.B2i32(bu == cJ) != 0 {
		ad = bv
		ae = bu
		aS = base.B2i32(bu != cJ)
		goto u
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if jw == 61 {
		ax = bv
		ay = bu
		goto o
	}
	fl = 2
	bw = W - fl
	cK = 0
	bx = V + fl
	if base.B2i32(bx&3 == cK)|base.B2i32(bw == cK) != 0 {
		ad = bx
		ae = bw
		aS = base.B2i32(bw != cK)
		goto u
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if jx == 61 {
		ax = bx
		ay = bw
		goto o
	}
	cL = 3
	by = W - cL
	cM = 0
	bz = V + cL
	if base.B2i32(bz&cL == cM)|base.B2i32(by == cM) != 0 {
		ad = bz
		ae = by
		aS = base.B2i32(by != cM)
		goto u
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if jy == 61 {
		ax = bz
		ay = by
		goto o
	}
	fm = 4
	fn = W - fm
	ad = V + fm
	ae = fn
	aS = base.B2i32(fn != 0)
	goto u
c6:
	ax = V
	ay = W
	goto o
bK:
	bA = ad
	cN = ae
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bA)))
	fo = jA ^ 1027423549
	fp = -2139062144
	if (16843008-fo|fo)&fp != fp {
		ax = bA
		ay = cN
		goto o
	}
	fq = 4
	fr = bA + fq
	cO = cN - fq
	if 3 < uint32(cO) {
		bA = fr
		cN = cO
		goto c7
	}
	fs = fr
	cP = cO
	goto bL
bN:
	bC = bB
	goto bO
bQ:
	fx = S
	goto bR
bU:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
bV:
	bF = S
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(bF+v))))
	fA = 255
	if base.B2i32(uint32((aU-48)&fA) < 10)|base.B2i32(uint32((aU&-33-65)&fA) < 26) == 0 {
		goto c9
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	X = jE + 2
	fB = 0
	jF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fB < jF {
		cX = fB
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X <= az {
		cX = 1
		goto D
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bG = cQ + 1
	aA = X + az
	if base.B2i32(aA <= X)|base.B2i32(aA <= 0) != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	cR = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto aj
	}
	if cQ < 0 {
		goto ak
	}
	if bG < az {
		goto da
	}
	cS = az
db:
	if cS < aA {
		goto dc
	}
	cT = aA
dd:
	if cT == 0 {
		goto ak
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, cR, jG, cT)
ak:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if jH == 0 {
		goto al
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if fC == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, fC)
	a = m.M
	b = m.StepsLeft
al:
	fD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	cY = fD
am:
	if cY != 0 {
		goto de
	}
df:
	fI = bF + 1
	if aT != fI {
		bF = fI
		goto c8
	}
	cZ = aT
	goto bW
c9:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aD = bF
	aE = U
	aF = 0
	aG = R
	goto p
D:
	cY = cX
	goto am
aj:
	if X <= 0 {
		goto an
	}
	m.StepsLeft = b - 1
	cU = Fn1061(m, X)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto an
	}
	if cQ < 0 {
		goto ao
	}
	if bG < az {
		goto dg
	}
	cV = az
dh:
	if cV < X {
		goto di
	}
	cW = X
dj:
	if cW == 0 {
		goto ao
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, cU, jI, cW)
ao:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if jJ == 0 {
		goto ap
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	if fE == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, fE)
	a = m.M
	b = m.StepsLeft
ap:
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(fF)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c))) = cU
	cY = fF
	goto am
da:
	cS = bG
	goto db
dc:
	cT = cS
	goto dd
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	cX = 0
	goto D
dg:
	cV = bG
	goto dh
di:
	cW = cV
	goto dj
de:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fG + 1
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32((aU-65)&255) < 26 {
		goto dk
	}
	fH = aU
dl:
	*(*uint8)(unsafe.Add(a, uint32(fG+jK))) = uint8(fH)
	jL = *(*int32)(unsafe.Add(a, uint32(c)))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(jL+jM))) = uint8(jN)
	goto df
dk:
	fH = aU | 32
	goto dl
bX:
	Y = af + v
	Z = l - af
	bH = 0
	if base.B2i32(Y&3 == bH)|base.B2i32(Z == bH) == bH {
		goto dm
	}
	ag = Y
	ah = Z
	aV = base.B2i32(Z != bH)
v:
	if aV == 0 {
		goto aq
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(59 == jT)|base.B2i32(uint32(ah) < 4) == 0 {
		goto dn
	}
	fR = ag
	c7 = ah
do:
	if c7 == 0 {
		goto aq
	}
	aB = fR
	aC = c7
q:
	bP = aB
	fS = aC
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if 59 == jV {
		goto dq
	}
	fT = 1
	fU = fS - fT
	if fU != 0 {
		bP = bP + fT
		fS = fU
		goto dp
	}
aq:
	c8 = 0
dr:
	if c8 != 0 {
		goto ds
	}
	fV = -1
dt:
	aW = fV
	goto bY
dm:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if jP == 59 {
		goto du
	}
	fJ = 1
	bI = Z - fJ
	c1 = 0
	bJ = Y + fJ
	if base.B2i32(bJ&3 == c1)|base.B2i32(bI == c1) != 0 {
		ag = bJ
		ah = bI
		aV = base.B2i32(bI != c1)
		goto v
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if jQ == 59 {
		aB = bJ
		aC = bI
		goto q
	}
	fK = 2
	bK = Z - fK
	c2 = 0
	bL = Y + fK
	if base.B2i32(bL&3 == c2)|base.B2i32(bK == c2) != 0 {
		ag = bL
		ah = bK
		aV = base.B2i32(bK != c2)
		goto v
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if jR == 59 {
		aB = bL
		aC = bK
		goto q
	}
	c3 = 3
	bM = Z - c3
	c4 = 0
	bN = Y + c3
	if base.B2i32(bN&c3 == c4)|base.B2i32(bM == c4) != 0 {
		ag = bN
		ah = bM
		aV = base.B2i32(bM != c4)
		goto v
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if jS == 59 {
		aB = bN
		aC = bM
		goto q
	}
	fL = 4
	fM = Z - fL
	ag = Y + fL
	ah = fM
	aV = base.B2i32(fM != 0)
	goto v
du:
	aB = Y
	aC = Z
	goto q
dn:
	bO = ag
	c5 = ah
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bO)))
	fN = jU ^ 993737531
	fO = -2139062144
	if (16843008-fN|fN)&fO != fO {
		aB = bO
		aC = c5
		goto q
	}
	fP = 4
	fQ = bO + fP
	c6 = c5 - fP
	if 3 < uint32(c6) {
		bO = fQ
		c5 = c6
		goto dv
	}
	fR = fQ
	c7 = c6
	goto do
dq:
	c8 = bP
	goto dr
ds:
	fV = c8 - v
	goto dt
b0:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	if jW == 32 {
		w = w + 1
		goto bZ
	}
	goto b1
b2:
	bQ = l
	goto b3
b4:
	fW = bQ
	goto b5
b8:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aD = cZ
	aE = U
	aF = c0
	aG = R
	goto p
ca:
	f4 = 1
	jY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if jY == 0 {
		bZ = f4
		a3 = R
		goto cI
	}
	e = c + 168
	jZ = base.I32_extend8_s(R)
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	m.StepsLeft = b - 1
	j1 = Fn8438(m, e, j0+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if j1 != 0 {
		goto dw
	}
dx:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dg = m.G0
	x = dg + -64
	m.G0 = x
	j6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j6 {
		goto j
	}
	f6 = 0
	if ai|base.B2i32(bT == f6) != 0 {
		goto dy
	}
	f7 = f6
dz:
	if f7 == 0 {
		goto dA
	}
	if bT < 0 {
		goto dB
	}
	y = bT
dC:
	if y <= 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+52))
	f8 = dh + aX
	if f8 == ai {
		goto dD
	}
	if base.B2i32(uint32(ai) < uint32(dh))|base.B2i32(uint32(f8) <= uint32(ai)) != 0 {
		goto ar
	}
	ka = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y < ka-aX {
		goto ar
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = di
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dg + -47
	m.StepsLeft = b - 1
	kb = Fn8440(m, dg+-56, ai, y, l3)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(x)+60))
	m.StepsLeft = b - 1
	ke = Fn8440(m, e, kc, kd, l3)
	a = m.M
	b = m.StepsLeft
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if kf == di {
		goto j
	}
	ga = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ga == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ga)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = x - -64
	km = 61
	kn = *(*int32)(unsafe.Add(a, uint32(e)+52))
	m.StepsLeft = b - 1
	ko = Fn8438(m, e, kn+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if ko != 0 {
		goto dE
	}
dF:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dj = m.G0
	z = dj + -64
	m.G0 = z
	kt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < kt {
		goto k
	}
	ge = 0
	if aj|base.B2i32(bU == ge) != 0 {
		goto dG
	}
	gf = ge
dH:
	if gf == 0 {
		goto dI
	}
	if bU < 0 {
		goto dJ
	}
	A = bU
dK:
	if A <= 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gg = dk + aY
	if gg == aj {
		goto dL
	}
	if base.B2i32(uint32(aj) < uint32(dk))|base.B2i32(uint32(gg) <= uint32(aj)) != 0 {
		goto as
	}
	kx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A < kx-aY {
		goto as
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = dl
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dj + -47
	m.StepsLeft = b - 1
	ky = Fn8440(m, dj+-56, aj, A, l3)
	a = m.M
	b = m.StepsLeft
	kz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(z)+60))
	m.StepsLeft = b - 1
	kB = Fn8440(m, e, kz, kA, l3)
	a = m.M
	b = m.StepsLeft
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if kC == dl {
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gi == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, gi)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = z - -64
	gS = f4
	goto cH
dw:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f5 + 1
	j2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(f5+j2))) = uint8(jZ)
	j3 = *(*int32)(unsafe.Add(a, uint32(e)))
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	j5 = 0
	*(*uint8)(unsafe.Add(a, uint32(j3+j4))) = uint8(j5)
	goto dx
dy:
	f7 = base.B2i32(-1 <= bT)
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
dB:
	m.StepsLeft = b - 1
	j7 = Fn1018(m, ai)
	a = m.M
	b = m.StepsLeft
	y = j7
	goto dC
dD:
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(j8-aX <= y) {
		f9 = y + aX
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = f9
		j9 = 0
		*(*uint8)(unsafe.Add(a, uint32(f9+dh))) = uint8(j9)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto j
ar:
	gb = 0
	m.StepsLeft = b - 1
	kg = Fn8438(m, e, y+aX+1, gb, l3)
	a = m.M
	b = m.StepsLeft
	if kg == gb {
		goto j
	}
	if y != 0 {
		goto dM
	}
dN:
	kj = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gc = kj + y
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gc
	kk = *(*int32)(unsafe.Add(a, uint32(e)))
	kl = 0
	*(*uint8)(unsafe.Add(a, uint32(kk+gc))) = uint8(kl)
	goto j
dM:
	kh = *(*int32)(unsafe.Add(a, uint32(e)))
	ki = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, kh+ki, ai, y)
	goto dN
dE:
	gd = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gd + 1
	kp = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(gd+kp))) = uint8(km)
	kq = *(*int32)(unsafe.Add(a, uint32(e)))
	kr = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ks = 0
	*(*uint8)(unsafe.Add(a, uint32(kq+kr))) = uint8(ks)
	goto dF
dG:
	gf = base.B2i32(-1 <= bU)
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
dJ:
	m.StepsLeft = b - 1
	ku = Fn1018(m, aj)
	a = m.M
	b = m.StepsLeft
	A = ku
	goto dK
dL:
	kv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(kv-aY <= A) {
		gh = A + aY
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = gh
		kw = 0
		*(*uint8)(unsafe.Add(a, uint32(gh+dk))) = uint8(kw)
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto k
as:
	gj = 0
	m.StepsLeft = b - 1
	kD = Fn8438(m, e, A+aY+1, gj, l3)
	a = m.M
	b = m.StepsLeft
	if kD == gj {
		goto k
	}
	if A != 0 {
		goto dO
	}
dP:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gk = kG + A
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gk
	kH = *(*int32)(unsafe.Add(a, uint32(e)))
	kI = 0
	*(*uint8)(unsafe.Add(a, uint32(kH+gk))) = uint8(kI)
	goto k
dO:
	kE = *(*int32)(unsafe.Add(a, uint32(e)))
	kF = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, kE+kF, aj, A)
	goto dP
cb:
	gl = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = gl + 1
	kN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(gl+kN))) = uint8(kK)
	kO = *(*int32)(unsafe.Add(a, uint32(f)))
	kP = *(*int32)(unsafe.Add(a, uint32(f)+52))
	kQ = 0
	*(*uint8)(unsafe.Add(a, uint32(kO+kP))) = uint8(kQ)
	goto cc
cd:
	gn = base.B2i32(-1 <= bV)
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
cg:
	m.StepsLeft = b - 1
	kS = Fn1018(m, ak)
	a = m.M
	b = m.StepsLeft
	C = kS
	goto ch
ci:
	kT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(kT-aZ <= C) {
		gq = C + aZ
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = gq
		kU = 0
		*(*uint8)(unsafe.Add(a, uint32(gq+dn))) = uint8(kU)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto d
ab:
	gs = 0
	m.StepsLeft = b - 1
	k1 = Fn8438(m, f, C+aZ+1, gs, l3)
	a = m.M
	b = m.StepsLeft
	if k1 == gs {
		goto d
	}
	if C != 0 {
		goto dQ
	}
dR:
	k4 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	gt = k4 + C
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = gt
	k5 = *(*int32)(unsafe.Add(a, uint32(f)))
	k6 = 0
	*(*uint8)(unsafe.Add(a, uint32(k5+gt))) = uint8(k6)
	goto d
dQ:
	k2 = *(*int32)(unsafe.Add(a, uint32(f)))
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, k2+k3, ak, C)
	goto dR
cj:
	gu = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = gu + 1
	la = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(gu+la))) = uint8(k7)
	lb = *(*int32)(unsafe.Add(a, uint32(f)))
	lc = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ld = 0
	*(*uint8)(unsafe.Add(a, uint32(lb+lc))) = uint8(ld)
	goto ck
cl:
	gw = base.B2i32(-1 <= bW)
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
co:
	m.StepsLeft = b - 1
	lf = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	E = lf
	goto cp
cq:
	lg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(lg-a0 <= E) {
		gy = E + a0
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = gy
		lh = 0
		*(*uint8)(unsafe.Add(a, uint32(gy+dq))) = uint8(lh)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto e
ac:
	gA = 0
	m.StepsLeft = b - 1
	lo = Fn8438(m, f, E+a0+1, gA, l3)
	a = m.M
	b = m.StepsLeft
	if lo == gA {
		goto e
	}
	if E != 0 {
		goto dS
	}
dT:
	lr = *(*int32)(unsafe.Add(a, uint32(f)+52))
	gB = lr + E
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = gB
	ls = *(*int32)(unsafe.Add(a, uint32(f)))
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(ls+gB))) = uint8(lt)
	goto e
dS:
	lp = *(*int32)(unsafe.Add(a, uint32(f)))
	lq = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, lp+lq, al, E)
	goto dT
cr:
	gC = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gC + 1
	lx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(gC+lx))) = uint8(lu)
	ly = *(*int32)(unsafe.Add(a, uint32(g)))
	lz = *(*int32)(unsafe.Add(a, uint32(g)+52))
	lA = 0
	*(*uint8)(unsafe.Add(a, uint32(ly+lz))) = uint8(lA)
	goto cs
ct:
	gE = base.B2i32(-1 <= bX)
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
cw:
	m.StepsLeft = b - 1
	lC = Fn1018(m, am)
	a = m.M
	b = m.StepsLeft
	G = lC
	goto cx
cy:
	lD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(lD-a1 <= G) {
		gG = G + a1
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = gG
		lE = 0
		*(*uint8)(unsafe.Add(a, uint32(gG+dv))) = uint8(lE)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto f
ad:
	gI = 0
	m.StepsLeft = b - 1
	lL = Fn8438(m, g, G+a1+1, gI, l3)
	a = m.M
	b = m.StepsLeft
	if lL == gI {
		goto f
	}
	if G != 0 {
		goto dU
	}
dV:
	lO = *(*int32)(unsafe.Add(a, uint32(g)+52))
	gJ = lO + G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gJ
	lP = *(*int32)(unsafe.Add(a, uint32(g)))
	lQ = 0
	*(*uint8)(unsafe.Add(a, uint32(lP+gJ))) = uint8(lQ)
	goto f
dU:
	lM = *(*int32)(unsafe.Add(a, uint32(g)))
	lN = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, lM+lN, am, G)
	goto dV
cz:
	gK = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gK + 1
	lU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(gK+lU))) = uint8(lR)
	lV = *(*int32)(unsafe.Add(a, uint32(g)))
	lW = *(*int32)(unsafe.Add(a, uint32(g)+52))
	lX = 0
	*(*uint8)(unsafe.Add(a, uint32(lV+lW))) = uint8(lX)
	goto cA
cB:
	gM = base.B2i32(-1 <= bY)
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
cE:
	m.StepsLeft = b - 1
	lZ = Fn1018(m, an)
	a = m.M
	b = m.StepsLeft
	I = lZ
	goto cF
cG:
	l4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(l4-a2 <= I) {
		gO = I + a2
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = gO
		l5 = 0
		*(*uint8)(unsafe.Add(a, uint32(gO+dy))) = uint8(l5)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto g
ae:
	gQ = 0
	m.StepsLeft = b - 1
	mc = Fn8438(m, g, I+a2+1, gQ, l3)
	a = m.M
	b = m.StepsLeft
	if mc == gQ {
		goto g
	}
	if I != 0 {
		goto dW
	}
dX:
	mf = *(*int32)(unsafe.Add(a, uint32(g)+52))
	gR = mf + I
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gR
	mg = *(*int32)(unsafe.Add(a, uint32(g)))
	mh = 0
	*(*uint8)(unsafe.Add(a, uint32(mg+gR))) = uint8(mh)
	goto g
dW:
	md = *(*int32)(unsafe.Add(a, uint32(g)))
	me = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, md+me, an, I)
	goto dX
cJ:
	aD = aW
	aE = bZ
	aF = dA
	aG = a3
	goto p
cK:
	gU = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = gU + 1
	mm = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(gU+mm))) = uint8(mj)
	mn = *(*int32)(unsafe.Add(a, uint32(h)))
	mo = *(*int32)(unsafe.Add(a, uint32(h)+52))
	mp = 0
	*(*uint8)(unsafe.Add(a, uint32(mn+mo))) = uint8(mp)
	goto cL
cM:
	gW = base.B2i32(-1 <= b0)
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
cP:
	m.StepsLeft = b - 1
	mr = Fn1018(m, ao)
	a = m.M
	b = m.StepsLeft
	K = mr
	goto cQ
cR:
	ms = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(ms-a4 <= K) {
		gY = K + a4
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = gY
		mt = 0
		*(*uint8)(unsafe.Add(a, uint32(gY+dC))) = uint8(mt)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto h
af:
	g0 = 0
	m.StepsLeft = b - 1
	mA = Fn8438(m, h, K+a4+1, g0, l3)
	a = m.M
	b = m.StepsLeft
	if mA == g0 {
		goto h
	}
	if K != 0 {
		goto dY
	}
dZ:
	mD = *(*int32)(unsafe.Add(a, uint32(h)+52))
	g1 = mD + K
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = g1
	mE = *(*int32)(unsafe.Add(a, uint32(h)))
	mF = 0
	*(*uint8)(unsafe.Add(a, uint32(mE+g1))) = uint8(mF)
	goto h
dY:
	mB = *(*int32)(unsafe.Add(a, uint32(h)))
	mC = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, mB+mC, ao, K)
	goto dZ
cS:
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = g2 + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(g2+mJ))) = uint8(mG)
	mK = *(*int32)(unsafe.Add(a, uint32(h)))
	mL = *(*int32)(unsafe.Add(a, uint32(h)+52))
	mM = 0
	*(*uint8)(unsafe.Add(a, uint32(mK+mL))) = uint8(mM)
	goto cT
cU:
	g4 = base.B2i32(-1 <= b1)
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
cX:
	m.StepsLeft = b - 1
	mO = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	N = mO
	goto cY
cZ:
	mP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(mP-a5 <= N) {
		g6 = N + a5
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = g6
		mQ = 0
		*(*uint8)(unsafe.Add(a, uint32(g6+dF))) = uint8(mQ)
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto i
ag:
	g8 = 0
	m.StepsLeft = b - 1
	mX = Fn8438(m, h, N+a5+1, g8, l3)
	a = m.M
	b = m.StepsLeft
	if mX == g8 {
		goto i
	}
	if N != 0 {
		goto d0
	}
d1:
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	g9 = m0 + N
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = g9
	m1 = *(*int32)(unsafe.Add(a, uint32(h)))
	m2 = 0
	*(*uint8)(unsafe.Add(a, uint32(m1+g9))) = uint8(m2)
	goto i
d0:
	mY = *(*int32)(unsafe.Add(a, uint32(h)))
	mZ = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, mY+mZ, ap, N)
	goto d1
ai:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto a
c1:
	na = *(*int32)(unsafe.Add(a, uint32(c)+168))
	base.MemoryCopy(m, dI, na, aa)
	goto c2
d2:
	nh = 64
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(nh)
	hd = b2 + 1
	he = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if he != 0 {
		goto d3
	}
d4:
	nj = *(*int32)(unsafe.Add(a, uint32(c)+164))
	hf = hd + nj
	nk = 61
	*(*uint8)(unsafe.Add(a, uint32(hf))) = uint8(nk)
	hg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if hg != 0 {
		goto d5
	}
d6:
	nm = *(*int32)(unsafe.Add(a, uint32(s)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+8))
	m.StepsLeft = b - 1
	m.T0[nn].(func(*base.Module, int32, int32, int32))(m, s, b2, a6)
	a = m.M
	b = m.StepsLeft
	goto a
bn:
	ng = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= ng {
		goto d2
	}
	goto bo
d3:
	ni = *(*int32)(unsafe.Add(a, uint32(c)+112))
	base.MemoryCopy(m, hd, ni, he)
	goto d4
d5:
	nl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	base.MemoryCopy(m, hf+1, nl, hg)
	goto d6
aH:
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, dK)
	a = m.M
	b = m.StepsLeft
	goto aK
aQ:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if nt == 64 {
		goto d7
	}
	ho = 1
	b4 = O - ho
	dL = 0
	b5 = p + ho
	if base.B2i32(b5&3 == dL)|base.B2i32(b4 == dL) != 0 {
		aq = b5
		ar = b4
		a8 = base.B2i32(b4 != dL)
		goto r
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if nu == 64 {
		aH = b5
		aI = b4
		goto m
	}
	hp = 2
	b6 = O - hp
	dM = 0
	b7 = p + hp
	if base.B2i32(b7&3 == dM)|base.B2i32(b6 == dM) != 0 {
		aq = b7
		ar = b6
		a8 = base.B2i32(b6 != dM)
		goto r
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if nv == 64 {
		aH = b7
		aI = b6
		goto m
	}
	dN = 3
	b8 = O - dN
	dO = 0
	b9 = p + dN
	if base.B2i32(b9&dN == dO)|base.B2i32(b8 == dO) != 0 {
		aq = b9
		ar = b8
		a8 = base.B2i32(b8 != dO)
		goto r
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if nw == 64 {
		aH = b9
		aI = b8
		goto m
	}
	hq = 4
	hr = O - hq
	aq = p + hq
	ar = hr
	a8 = base.B2i32(hr != 0)
	goto r
d7:
	aH = p
	aI = O
	goto m
aR:
	ca = aq
	dP = ar
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ca)))
	hs = ny ^ 1077952576
	ht = -2139062144
	if (16843008-hs|hs)&ht != ht {
		aH = ca
		aI = dP
		goto m
	}
	hu = 4
	hv = ca + hu
	dQ = dP - hu
	if 3 < uint32(dQ) {
		ca = hv
		dP = dQ
		goto d8
	}
	hw = hv
	dR = dQ
	goto aS
aU:
	dS = cb
	goto aV
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if oa != 2 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if be == 0 {
		goto F
	}
	eh = *(*int32)(unsafe.Add(a, uint32(be)+8))
	iw = 0
	if base.B2i32(eh == iw)|base.B2i32(eh == 25542640) == iw {
		goto d9
	}
ea:
	ei = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ix = 0
	if base.B2i32(ei == ix)|base.B2i32(ei == 25542640) == ix {
		goto eb
	}
ec:
	if be == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
F:
	ob = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ob)
	n = d
	goto b
ed:
	h7 = dU & 255
	if h7 == 1 {
		goto ee
	}
	if h7 == 2 {
		goto ef
	}
	ih = 0
eg:
	ii = p
	aK = O
	cf = ih
eh:
	aL = *(*int32)(unsafe.Add(a, uint32(cf)+24))
	if aK == 0 {
		goto ei
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ik = 0
	if base.B2i32(eb == ik)|base.B2i32(eb == 25542640) == ik {
		goto ej
	}
ek:
	il = aK + 1
	if il == 0 {
		goto el
	}
	m.StepsLeft = b - 1
	ec = Fn1061(m, il)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ec
	if ec == 0 {
		goto at
	}
	in = ec
em:
	if aK != 0 {
		goto en
	}
eo:
	n2 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	n3 = 0
	*(*uint8)(unsafe.Add(a, uint32(n2+aK))) = uint8(n3)
at:
	ed = *(*int32)(unsafe.Add(a, uint32(cf)+24))
	io = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if io == 0 {
		goto E
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	if n4 != 0 {
		n = d
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if dV == ip {
		n = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = io
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dV - ip
	ol = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ol
	aM = ed + 8
	iq = d + 16
	bd = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	if bd == 0 {
		goto ep
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	is = 0
	if base.B2i32(ef == is)|base.B2i32(ef == 25542640) == is {
		goto eq
	}
er:
	it = bd + 1
	if it == 0 {
		goto es
	}
	m.StepsLeft = b - 1
	eg = Fn1061(m, it)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg
	if eg == 0 {
		goto au
	}
	iv = eg
et:
	if bd != 0 {
		goto eu
	}
ev:
	n6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	n7 = 0
	*(*uint8)(unsafe.Add(a, uint32(n6+bd))) = uint8(n7)
au:
	n8 = *(*int32)(unsafe.Add(a, uint32(cf)+24))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+8))
	if n9 != 0 {
		n = d
		goto b
	}
	goto E
J:
	m.StepsLeft = b - 1
	nB = Fn1018(m, l0+5)
	a = m.M
	b = m.StepsLeft
	hF = 3
	m.StepsLeft = b - 1
	nC = Fn1018(m, l0+17)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nD = Fn1018(m, l0+23)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(16 < O)|base.B2i32(uint32(hF) < uint32(nB))|(base.B2i32(4 < uint32(nC))|base.B2i32(uint32(hF) < uint32(nD))) == 0 {
		goto ew
	}
	if hE&255 == 2 {
		goto ex
	}
	cd = 0
ey:
	hX = *(*int32)(unsafe.Add(a, uint32(cd)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(hX)+8))
	hY = 0
	if base.B2i32(d3 == hY)|base.B2i32(d3 == 25542640) == hY {
		goto ez
	}
	hZ = p
eA:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = hZ
	nN = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(cd)+24))
	og = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = og
	aJ = nO + 4
	h1 = d + 8
	bc = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	if bc == h0 {
		goto eB
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h3 = 0
	if base.B2i32(d5 == h3)|base.B2i32(d5 == 25542640) == h3 {
		goto eC
	}
eD:
	h4 = bc + 1
	if h4 == 0 {
		goto eE
	}
	m.StepsLeft = b - 1
	d6 = Fn1061(m, h4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d6
	if d6 == 0 {
		goto av
	}
	h6 = d6
eF:
	if bc != 0 {
		goto eG
	}
eH:
	nQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(nQ+bc))) = uint8(nR)
av:
	nS = *(*int32)(unsafe.Add(a, uint32(cd)+24))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	if nT != 0 {
		n = d
		goto b
	}
	goto E
eI:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	dV = p + dT
	hB = 61
	m.StepsLeft = b - 1
	hC = Fn1014(m, dV+1, hB)
	a = m.M
	b = m.StepsLeft
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if nA == hB {
		goto eJ
	}
	hD = 0
eK:
	if hD != 0 {
		goto ed
	}
	if dU&255 == 1 {
		n = d
		goto b
	}
	hE = dU
	goto J
aW:
	if dS != 0 {
		goto eL
	}
	dT = -1
eM:
	if dT != -1 {
		goto eI
	}
	goto aX
eL:
	dT = dS - p
	goto eM
eJ:
	hD = hC
	goto eK
ew:
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(nF)
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if nG != 2 {
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if a9 == 0 {
		goto G
	}
	dW = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hG = 0
	if base.B2i32(dW == hG)|base.B2i32(dW == 25542640) == hG {
		goto eN
	}
eO:
	dX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hH = 0
	if base.B2i32(dX == hH)|base.B2i32(dX == 25542640) == hH {
		goto eP
	}
eQ:
	if a9 == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
G:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(d+56))))
	nI = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(nI)
	hI = l0 + 9
	hJ = l0 + 17
	m.StepsLeft = b - 1
	dY = Fn1018(m, hJ)
	a = m.M
	b = m.StepsLeft
	hK = 0
	hL = base.B2i32(dY == hK)
	if hL|hL == hK {
		goto eR
	}
eS:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(dY+hI))) = uint8(dZ)
	hM = l0 + 14
	hN = l0 + 23
	m.StepsLeft = b - 1
	d0 = Fn1018(m, hN)
	a = m.M
	b = m.StepsLeft
	hO = base.B2i32(d0 == dZ)
	if hO|hO == dZ {
		goto eT
	}
eU:
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d0+hM))) = uint8(d1)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(d1)
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(nH)
	d2 = d + 96
	cc = l0 + 19
	hP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d1 < hP {
		goto w
	}
	if cc == 0 {
		goto eV
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d2)))
	ba = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	hR = 0
	if base.B2i32(hQ == cc)|base.B2i32(ba <= hR)|base.B2i32(17 < ba) == hR {
		goto eW
	}
	bb = ba
	hS = hP
eX:
	hT = 0
	if base.B2i32(bb < hT)|base.B2i32(hT < hS) != 0 {
		goto w
	}
	if uint32(bb) < 17 {
		goto eY
	}
	if bb == 17 {
		goto eZ
	}
	hV = 15
e0:
	hW = hV
e1:
	*(*int32)(unsafe.Add(a, uint32(l3))) = hW
w:
	n = d
	goto b
eN:
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
	goto eQ
eR:
	base.MemoryCopy(m, hI, hJ, dY)
	goto eS
eT:
	base.MemoryCopy(m, hM, hN, d0)
	goto eU
eV:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto w
eW:
	if ba != 0 {
		goto e2
	}
e3:
	nJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	nK = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	bb = nK
	hS = nJ
	goto eX
e2:
	base.MemoryCopy(m, cc, hQ, ba)
	goto e3
eY:
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+cc))) = uint8(hU)
	nL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nL == -124 {
		hW = hU
		goto e1
	}
	goto w
eZ:
	hV = -124
	goto e0
ex:
	cd = j
	goto ey
ez:
	m.StepsLeft = b - 1
	Fn1062(m, d3)
	a = m.M
	b = m.StepsLeft
	nM = *(*int32)(unsafe.Add(a, uint32(d)+96))
	hZ = nM
	goto eA
eB:
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h2 = 0
	if base.B2i32(d4 == h2)|base.B2i32(d4 == 25542640) == h2 {
		goto e4
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	goto av
e4:
	m.StepsLeft = b - 1
	Fn1062(m, d4)
	a = m.M
	b = m.StepsLeft
	goto e5
eC:
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
	goto eD
eE:
	h5 = 25542640
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h5
	h6 = h5
	goto eF
eG:
	nP = *(*int32)(unsafe.Add(a, uint32(h1)))
	base.MemoryCopy(m, h6, nP, bc)
	goto eH
e6:
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	ii = n1
	aK = n0
	cf = j
	goto eh
ee:
	oh = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ok
	h8 = d + 56
	h9 = h8 | 1
	ia = h8 | 5
	ib = d + 66
	m.StepsLeft = b - 1
	d7 = Fn1018(m, h9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d8 = Fn1018(m, ia)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d9 = Fn1018(m, ib)
	a = m.M
	b = m.StepsLeft
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(d+70))))
	m.StepsLeft = b - 1
	ce = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = nU
	*(*int64)(unsafe.Add(a, uint32(ce)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ce
	nV = 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(nV)
	id = l0 + 5
	if d7 != 0 {
		goto e8
	}
e9:
	nW = 0
	*(*uint8)(unsafe.Add(a, uint32(d7+id))) = uint8(nW)
	ie = l0 + 17
	if d8 != 0 {
		goto fa
	}
fb:
	nX = 0
	*(*uint8)(unsafe.Add(a, uint32(ie+d8))) = uint8(nX)
	ig = l0 + 23
	if d9 != 0 {
		goto fc
	}
fd:
	nY = 0
	*(*uint8)(unsafe.Add(a, uint32(ig+d9))) = uint8(nY)
fe:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if nZ != 0 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	n = d
	goto b
e7:
	ic = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ic)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ic
	goto fe
e8:
	base.MemoryCopy(m, id, h9, d7)
	goto e9
fa:
	base.MemoryCopy(m, ie, ia, d8)
	goto fb
fc:
	base.MemoryCopy(m, ig, ib, d9)
	goto fd
ef:
	ih = j
	goto eg
ei:
	ea = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ij = 0
	if base.B2i32(ea == ij)|base.B2i32(ea == 25542640) == ij {
		goto ff
	}
fg:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 0
	goto at
ff:
	m.StepsLeft = b - 1
	Fn1062(m, ea)
	a = m.M
	b = m.StepsLeft
	goto fg
ej:
	m.StepsLeft = b - 1
	Fn1062(m, eb)
	a = m.M
	b = m.StepsLeft
	goto ek
el:
	im = 25542640
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = im
	in = im
	goto em
en:
	base.MemoryCopy(m, in, ii, aK)
	goto eo
ep:
	ee = *(*int32)(unsafe.Add(a, uint32(aM)))
	ir = 0
	if base.B2i32(ee == ir)|base.B2i32(ee == 25542640) == ir {
		goto fh
	}
fi:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	goto au
fh:
	m.StepsLeft = b - 1
	Fn1062(m, ee)
	a = m.M
	b = m.StepsLeft
	goto fi
eq:
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
	goto er
es:
	iu = 25542640
	*(*int32)(unsafe.Add(a, uint32(aM))) = iu
	iv = iu
	goto et
eu:
	n5 = *(*int32)(unsafe.Add(a, uint32(iq)))
	base.MemoryCopy(m, iv, n5, bd)
	goto ev
d9:
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
	goto ec
}
func Fn8525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d4, hJ, c, hK, d5, v, cz, hL, d6, hM, d7, hN, d8, f, n, ba int32
	var hO, d9, hP, ea, hQ, eb, hR, ec, e, bb, cA, ed, hS, hT, ee, bc int32
	var cB, ef, eg, bd, eh, hU, hV, ei, y, cC, cD, cE, ej, z, be, bf int32
	var cF, bg, cG, cH, ek, ar, bh, bi, as, hW, el, em, en, eo, ab, ep int32
	var cI, eq, er, hX, es, at, et, bj, cJ, bk, bl, cK, bm, cL, cM, eu int32
	var au, bn, bo, av, hY, ev, ew, ex, ey, ac, ez, cN, eA, eB, hZ, eC int32
	var aw, eD, bp, A, cO, cP, cQ, eE, B, bq, br, cR, bs, cS, cT, eF int32
	var ax, bt, bu, ay, h0, eG, eH, eI, eJ, ad, eK, cU, eL, eM, h1, eN int32
	var az, eO, bv, cV, bw, bx, cW, by, cX, cY, eP, aA, bz, bA, aB, h2 int32
	var eQ, eR, eS, eT, ae, eU, cZ, eV, eW, h3, eX, aC, eY, bB, w, bC int32
	var bD, h4, h5, h6, eZ, e0, e1, h7, c0, h8, h9, ia, ib, e2, ic, id int32
	var ie, e3, e4, aD, ig, ih, c1, e5, c2, aE, aF, aG, aH, c3, c4, c5 int32
	var e6, C, bE, bF, c6, bG, c7, c8, e7, aI, bH, bI, aJ, ii, e8, e9 int32
	var fa, fb, af, fc, c9, fd, fe, ij, ff, aK, fg, bJ, da, fh, D, bK int32
	var bL, db, bM, dc, dd, fi, aL, bN, bO, aM, ik, fj, fk, fl, fm, ag int32
	var fn, de, fo, fp, il, fq, aN, fr, bP, E, bQ, bR, im, in, io, fs int32
	var ft, fu, ip, df, fv, iq, ir, bS, fw, F, bT, bU, dg, bV, dh, di int32
	var fx, aO, bW, bX, aP, is, fy, fz, fA, fB, ah, fC, dj, fD, fE, it int32
	var fF, aQ, fG, bY, fH, fI, O, iu, P, iv, iw, ix, fJ, fK, fL, iy int32
	var aR, o, p, iz, iA, iB, fM, fN, fO, fP, fQ, fR, q, h, r, i int32
	var dk, dl, dm, fS, G, bZ, b0, dn, b1, do, dp, fT, aS, b2, b3, aT int32
	var iC, fU, fV, fW, fX, ai, fY, dq, fZ, f0, iD, f1, aU, f2, b4, dr int32
	var b5, H, b6, b7, ds, b8, dt, du, f3, aV, b9, ca, aW, iE, f4, f5 int32
	var f6, f7, aj, f8, dv, f9, ga, iF, gb, aX, gc, cb, gd, ge, Q, iG int32
	var R, iH, iI, iJ, gf, gg, gh, iK, ak, aY, aZ, iL, iM, gi, gj, iN int32
	var S, al, dw, iO, dx, gk, iP, gl, iQ, gm, gn, gp, iR, iS, dy, dz int32
	var gq, gr, x, iT, iU, gs, iV, gt, iW, gu, T, iX, iY, dA, U, I int32
	var cc, cd, dB, ce, dC, dD, gv, a0, cf, cg, a1, iZ, gw, gx, gy, gz int32
	var am, gA, dE, gB, gC, i0, gD, a2, gE, ch, gF, gG, V, i1, W, i2 int32
	var i3, i4, gH, gI, gJ, i5, an, i6, d, i7, i8, ci, gK, gL, gM, gN int32
	var i9, ja, jb, gO, gP, jc, dF, dG, dH, gQ, cj, ck, dI, cl, dJ, dK int32
	var gR, a3, cm, cn, a4, jd, gS, gT, gU, gV, ao, gW, dL, gX, gY, je int32
	var gZ, a5, g0, co, dM, g1, cp, cq, dN, cr, dO, dP, g2, a6, cs, ct int32
	var a7, jf, g3, g4, g5, g6, ap, g7, dQ, g8, g9, jg, ha, a8, hb, cu int32
	var J, cv, cw, jh, ji, jj, hc, hd, he, jk, dR, K, hf, jl, hg, jm int32
	var L, cx, cy, jn, jo, jp, hh, hi, hj, jq, hk, X, g, j, k, s int32
	var t, l, u, dS, dT, jr, dU, js, Y, Z, dV, hl, hm, jt, hn, ho int32
	var ju, hp, jv, N, jw, dW, jx, hq, jy, dX, jz, hr, jA, dY, jB, hs int32
	var ht, hu int32
	var hv, hw, hx, hy, jC, dZ, hz, hA, d0, hB, hC, a9, d1, hD, aq, aa int64
	var d2, hE, hF, jD, jE, jF, jG, jH, hG, d3, hH, hI int64
	d4 = 0
	hJ = m.G0
	c = hJ - 272
	m.G0 = c
	hK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if d4 < hK {
		goto aM
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v <= 0 {
		goto aN
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if hL != 117 {
		goto aO
	}
	d6 = 1
	if v == d6 {
		f = d6
		goto d
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+1)))
	if hM != 110 {
		goto aP
	}
	d7 = 2
	if v == d7 {
		f = d7
		goto d
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+2)))
	if hN != 100 {
		goto aQ
	}
	if v != 3 {
		f = v
		goto d
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8637602
	f = d8
d:
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n <= 0 {
		goto aR
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if hO != 90 {
		goto aS
	}
	d9 = 1
	if n == d9 {
		e = d9
		goto a
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
	if hP != 122 {
		goto aT
	}
	ea = 2
	if n == ea {
		e = ea
		goto a
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+2)))
	if hQ != 122 {
		goto aU
	}
	eb = 3
	if n == eb {
		e = eb
		goto a
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+3)))
	if hR != 122 {
		goto aV
	}
	if n != 4 {
		e = n
		goto a
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8637602
	e = ec
a:
	bb = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if bb <= 0 {
		goto aW
	}
	cA = 1
	ed = *(*int32)(unsafe.Add(a, uint32(l4)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if base.B2i32(bb == cA)|base.B2i32(hS != 90) != 0 {
		bc = cA
		goto B
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+1)))
	if base.B2i32(hT != 90)|base.B2i32(bb != 2) != 0 {
		bc = cA
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 8637602
	ee = 0
	eg = ee
	bd = base.B2i32(f == ee)
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = eh
	jC = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = jC
	hU = *(*int32)(unsafe.Add(a, uint32(l2)))
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU))))
	ei = hV - 97
	if base.B2i32(f < 2)|base.B2i32(25 < uint32(ei)) != 0 {
		goto ap
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l1+ei<<3)+56))
	if dZ == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = eh + base.I32_wrap_i64(dZ)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = base.I32_wrap_i64(int64(uint64(dZ)>>59)) - 2
	y = c + 152
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	hA = int64(uint64(hz) >> 32)
	if hA != 1 {
		goto aY
	}
	cJ = 42
aZ:
	bk = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bk == 0 {
		goto a0
	}
	bl = bk + 1
	cK = int32(uint32(cJ)>>23)&256 + cJ
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	cL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if 0 <= cL {
		goto a1
	}
	if 16 <= uint32(bm) {
		goto a2
	}
	eA = bm
	eB = bl
a3:
	m.StepsLeft = b - 1
	hZ = Fn8530(m, y, eB, eA, cK)
	a = m.M
	b = m.StepsLeft
	bp = hZ
C:
	switch bp - 1 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	default:
	}
w:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h8 + base.I32_wrap_i64(hB)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = base.I32_wrap_i64(int64(uint64(hB)>>59)) - 2
	aF = 0
	aG = 1
	aH = d4
	a9 = 0
at:
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 4294967296 <= uint64(d1) {
		goto a4
	}
	da = 42
a5:
	fh = 0
	D = c + 152
	bK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bK == fh {
		goto a6
	}
	bL = bK + 1
	db = int32(uint32(da)>>23)&256 + da
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	dc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if 0 <= dc {
		goto a7
	}
	if 16 <= uint32(bM) {
		goto a8
	}
	fo = bM
	fp = bL
a9:
	m.StepsLeft = b - 1
	il = Fn8530(m, D, fp, fo, db)
	a = m.M
	b = m.StepsLeft
	bP = il
D:
	switch bP - 1 {
	case 0:
		fv = fh
		goto au
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
av:
	if a9 == 0 {
		goto bc
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ir + base.I32_wrap_i64(a9)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = base.I32_wrap_i64(int64(uint64(a9)>>59)) - 2
	bS = 1
	fw = 0
	F = c + 152
	bT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bT == fw {
		goto bd
	}
	bU = bT + 1
	dg = 42
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	dh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if 0 <= dh {
		goto be
	}
	if 16 <= uint32(bV) {
		goto bf
	}
	fD = bV
	fE = bU
bg:
	m.StepsLeft = b - 1
	it = Fn8530(m, F, fE, fD, dg)
	a = m.M
	b = m.StepsLeft
	bY = it
E:
	switch bY - 1 {
	case 0:
		o = fw
		p = bS
		goto c
	case 1:
		goto bh
	case 2:
		goto bi
	default:
	}
	o = -1
	p = bS
c:
	if 0 < o {
		fM = o
		fN = p
		fO = aF
		fP = aG
		fQ = aH
		goto aw
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+160))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+164))
	q = p
	h = aF
	r = aG
	i = aH
	aq = base.I64_extend_i32_s(iz-iA) | base.I64_extend_i32_u(iB+2)<<59
F:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	d2 = int64(uint64(aa) >> 32)
	if 4294967296 <= uint64(aa) {
		goto bj
	}
	dr = 42
bk:
	b5 = 0
	H = c + 152
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if b6 == b5 {
		goto bl
	}
	b7 = b6 + 1
	ds = int32(uint32(dr)>>23)&256 + dr
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	dt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if 0 <= dt {
		goto bm
	}
	if 16 <= uint32(b8) {
		goto bn
	}
	f9 = b8
	ga = b7
bo:
	m.StepsLeft = b - 1
	iF = Fn8530(m, H, ga, f9, ds)
	a = m.M
	b = m.StepsLeft
	cb = iF
G:
	switch cb - 1 {
	case 0:
		aY = b5
		goto H
	case 1:
		goto bp
	case 2:
		goto bq
	default:
	}
ax:
	if aq == 0 {
		goto br
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = iY + base.I32_wrap_i64(aq)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = base.I32_wrap_i64(int64(uint64(aq)>>59)) - 2
	dA = 1
	U = 0
	I = c + 152
	cc = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if cc == U {
		goto bs
	}
	cd = cc + 1
	dB = 42
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	dC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 0 <= dC {
		goto bt
	}
	if 16 <= uint32(ce) {
		goto bu
	}
	gB = ce
	gC = cd
bv:
	m.StepsLeft = b - 1
	i0 = Fn8530(m, I, gC, gB, dB)
	a = m.M
	b = m.StepsLeft
	ch = i0
I:
	switch ch - 1 {
	case 0:
		g = U
		j = q
		k = dA
		s = U
		t = h
		l = r
		u = i
		goto b
	case 1:
		goto bw
	case 2:
		goto bx
	default:
	}
by:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hE = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = i6 + base.I32_wrap_i64(hE)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = base.I32_wrap_i64(int64(uint64(hE)>>59)) - 2
	d = c + 152
	m.StepsLeft = b - 1
	i7 = Fn8531(m, d, 42)
	a = m.M
	b = m.StepsLeft
	switch i7 - 1 {
	case 0:
	case 1:
		goto bz
	case 2:
	default:
	}
h:
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aa
	gK = base.B2i32(d2 != 0)
	gL = 0
	gM = base.B2i32(e != gL)
	gN = base.B2i32(f != gL)
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+160))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+164))
	gO = c - -64
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	if gP != 0 {
		goto bA
	}
	dM = 42
bB:
	g1 = 0
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cp == g1 {
		goto bC
	}
	cq = cp + 1
	dN = int32(uint32(dM)>>23)&256 + dM
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= dO {
		goto bD
	}
	if 16 <= uint32(cr) {
		goto bE
	}
	g8 = cr
	g9 = cq
bF:
	m.StepsLeft = b - 1
	jg = Fn8530(m, d, g9, g8, dN)
	a = m.M
	b = m.StepsLeft
	cu = jg
J:
	switch cu - 1 {
	case 0:
		dR = g1
		goto ay
	case 1:
		goto bG
	case 2:
		goto bH
	default:
	}
	dR = -1
ay:
	K = dR
f:
	if 0 <= K {
		g = K
		j = gM
		k = gK
		s = U
		t = h
		l = gN
		u = i
		goto b
	}
	hf = ja - i9
	jl = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hf + jl
	hg = 2
	hF = 59
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(hf)|base.I64_extend_i32_u(jb+hg)<<(uint(hF)%64))>>(uint(hF)%64))) - hg
	m.StepsLeft = b - 1
	jm = Fn8531(m, d, 42)
	a = m.M
	b = m.StepsLeft
	switch jm - 1 {
	case 0:
		hk = 0
		goto bI
	case 1:
		goto bJ
	case 2:
		goto bK
	default:
	}
	hk = -1
bI:
	X = hk
g:
	g = X
	j = gM
	k = gK
	s = U
	t = h
	l = gN
	u = i
b:
	if t|u == 0 {
		goto bL
	}
	if bd == 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8522472
bM:
	if k|(j|l) == 0 {
		goto bO
	}
	if l == 0 {
		goto bP
	}
bQ:
	if j == 0 {
		goto bR
	}
bS:
	if k != 0 {
		goto bT
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	dY = *(*int32)(unsafe.Add(a, uint32(jA+g*28)+8))
	if dY != 0 {
		goto bU
	}
	hG = 0
bV:
	d3 = hG | base.I64_extend_i32_u(dY)
bW:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = d3
	hH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hI
	*(*int64)(unsafe.Add(a, uint32(c))) = d3
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hH
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = hI
	if j != 0 {
		goto bX
	}
	hs = 0
bY:
	if l != 0 {
		goto bZ
	}
	ht = 0
b0:
	m.StepsLeft = b - 1
	Fn8535(m, l0, c+16, c+8, c, hs|k|ht, l5)
	a = m.M
	b = m.StepsLeft
az:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if hu == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, hu)
	a = m.M
	b = m.StepsLeft
K:
	m.G0 = c + 272
	m.StepsLeft = b
	return
aM:
	hv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hv
	d5 = 8637602
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hv
	goto K
aN:
	f = v
	goto d
aO:
	f = v
	goto d
aP:
	f = v
	goto d
aQ:
	f = v
	goto d
aR:
	e = n
	goto a
aS:
	e = n
	goto a
aT:
	e = n
	goto a
aU:
	e = n
	goto a
aV:
	e = n
	goto a
B:
	cB = 0
	ef = base.B2i32(f == cB)
	if ef|(base.B2i32(bc == cB)|base.B2i32(e == cB)) != 0 {
		eg = bc
		bd = ef
		goto aX
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)))
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = hy
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = hw
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hx
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = hy
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = hx
	m.StepsLeft = b - 1
	Fn8535(m, l0, c+88, c+80, c+72, 7, l5)
	a = m.M
	b = m.StepsLeft
	goto K
aW:
	bc = bb
	goto B
aw:
	fR = 0
	g = fM
	j = fN
	k = base.B2i32(eg != fR)
	s = fR
	t = fO
	l = fP
	u = fQ
	goto b
x:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+164))
	hC = base.I64_extend_i32_s(w-ig) | base.I64_extend_i32_u(ih+2)<<59
	c1 = 1
	e5 = 0
	c2 = base.B2i32(f != e5)
	aE = base.B2i32(e != e5)
	switch aD {
	case 0:
		aF = aE
		aG = c2
		aH = c1
		a9 = hC
		goto at
	case 1:
		q = aE
		h = aE
		r = c2
		i = c1
		aq = hC
		goto F
	default:
		fM = aD
		fN = aE
		fO = aE
		fP = c2
		fQ = c1
		goto aw
	}
as:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+160))
	id = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+164))
	e3 = 0
	e4 = base.B2i32(e != e3)
	q = e4
	h = e4
	r = base.B2i32(f != e3)
	i = 1
	aq = base.I64_extend_i32_s(ic-id) | base.I64_extend_i32_u(ie+2)<<59
	goto F
aq:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ib = *(*int32)(unsafe.Add(a, uint32(c)+164))
	e2 = 0
	aF = base.B2i32(e != e2)
	aG = base.B2i32(f != e2)
	aH = 1
	a9 = base.I64_extend_i32_s(h9-ia) | base.I64_extend_i32_u(ib+2)<<59
	goto at
ar:
	w = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bD = int32(uint32(bC) >> 1)
	if uint32(bC) <= 161 {
		goto b1
	}
	if uint32(bC) <= 215 {
		goto b2
	}
	if uint32(bC) <= 251 {
		goto b3
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bD == 126 {
		goto b4
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	c0 = h7 | (e0<<16 | e1<<24 | eZ<<8)
b5:
	if 0 <= c0 {
		aD = c0
		goto x
	}
	goto w
ap:
	A = c + 152
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	if 4294967296 <= uint64(d0) {
		goto b6
	}
	cV = 42
b7:
	bw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bw == 0 {
		goto b8
	}
	bx = bw + 1
	cW = int32(uint32(cV)>>23)&256 + cV
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if 0 <= cX {
		goto b9
	}
	if 16 <= uint32(by) {
		goto ca
	}
	eV = by
	eW = bx
cb:
	m.StepsLeft = b - 1
	h3 = Fn8530(m, A, eW, eV, cW)
	a = m.M
	b = m.StepsLeft
	bB = h3
L:
	switch bB - 1 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	default:
		goto w
	}
aY:
	cC = base.I32_wrap_i64(hz) + 1
	cD = base.I32_wrap_i64(hA) - 2
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if cD == 0 {
		goto cd
	}
	ej = 1
	z = c + 152
	be = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if be == 0 {
		goto ce
	}
	bf = be + 1
	cF = int32(uint32(cE)>>23)&256 + cE
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if 0 <= cG {
		goto cf
	}
	if 16 <= uint32(bg) {
		goto cg
	}
	eq = bg
	er = bf
ch:
	m.StepsLeft = b - 1
	hX = Fn8530(m, z, er, eq, cF)
	a = m.M
	b = m.StepsLeft
	bj = hX
M:
	if bj&1 != 0 {
		cC = cC + ej
		cD = cD - ej
		goto cc
	}
	goto w
cd:
	cJ = cE | 128
	goto aZ
ce:
	bj = 0
	goto M
aA:
	bj = et&1 ^ 3
	goto M
i:
	bj = at
	goto M
N:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = es
	at = es
	goto i
cf:
	if bg != cF {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bf
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cG - cH
	if cG != 0 {
		at = cH
		goto i
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if uint32(ek) < 32 {
		at = cH
		goto i
	}
	et = ek
	goto aA
cg:
	ar = bg
	bh = be
	bi = bf
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = ar & 255
	if uint32(as) <= 31 {
		goto cj
	}
	if ar&1 != 0 {
		goto N
	}
	if uint32(as) < 162 {
		ab = bi
		goto O
	}
	if uint32(as) <= 215 {
		ab = bh + 2
		goto O
	}
	if uint32(as) <= 251 {
		ab = bh + 3
		goto O
	}
	eo = 1
	ab = bi + int32(uint32(ar)>>(uint(eo)%32))&eo + 3
O:
	ep = ab + 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 16 <= uint32(cI) {
		ar = cI
		bh = ab
		bi = ep
		goto ci
	}
	eq = cI
	er = ep
	goto ch
cj:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cF != hW {
		goto N
	}
	el = bh + 2
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ar - 17
	em = 1
	if as != 16 {
		at = em
		goto i
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if uint32(en) < 32 {
		at = em
		goto i
	}
	et = en
	goto aA
a0:
	bp = 0
	goto C
aB:
	bp = eD&1 ^ 3
	goto C
j:
	bp = aw
	goto C
P:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = eC
	aw = eC
	goto j
a1:
	if bm != cK {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bl
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cL - cM
	if cL != 0 {
		aw = cM
		goto j
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if uint32(eu) < 32 {
		aw = cM
		goto j
	}
	eD = eu
	goto aB
a2:
	au = bm
	bn = bk
	bo = bl
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = au & 255
	if uint32(av) <= 31 {
		goto cl
	}
	if au&1 != 0 {
		goto P
	}
	if uint32(av) < 162 {
		ac = bo
		goto Q
	}
	if uint32(av) <= 215 {
		ac = bn + 2
		goto Q
	}
	if uint32(av) <= 251 {
		ac = bn + 3
		goto Q
	}
	ey = 1
	ac = bo + int32(uint32(au)>>(uint(ey)%32))&ey + 3
Q:
	ez = ac + 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if 16 <= uint32(cN) {
		au = cN
		bn = ac
		bo = ez
		goto ck
	}
	eA = cN
	eB = ez
	goto a3
cl:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cK != hY {
		goto P
	}
	ev = bn + 2
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = au - 17
	ew = 1
	if av != 16 {
		aw = ew
		goto j
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if uint32(ex) < 32 {
		aw = ew
		goto j
	}
	eD = ex
	goto aB
b6:
	cO = base.I32_wrap_i64(d0)
	cP = base.I32_wrap_i64(int64(uint64(d0)>>32)) - 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if cP == 0 {
		goto cn
	}
	eE = 1
	B = c + 152
	bq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bq == 0 {
		goto co
	}
	br = bq + 1
	cR = int32(uint32(cQ)>>23)&256 + cQ
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	cS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if 0 <= cS {
		goto cp
	}
	if 16 <= uint32(bs) {
		goto cq
	}
	eL = bs
	eM = br
cr:
	m.StepsLeft = b - 1
	h1 = Fn8530(m, B, eM, eL, cR)
	a = m.M
	b = m.StepsLeft
	bv = h1
R:
	if bv&1 != 0 {
		cO = cO + eE
		cP = cP - eE
		goto cm
	}
	goto w
cn:
	cV = cQ | 128
	goto b7
co:
	bv = 0
	goto R
aC:
	bv = eO&1 ^ 3
	goto R
k:
	bv = az
	goto R
S:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = eN
	az = eN
	goto k
cp:
	if bs != cR {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = br
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cS - cT
	if cS != 0 {
		az = cT
		goto k
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if uint32(eF) < 32 {
		az = cT
		goto k
	}
	eO = eF
	goto aC
cq:
	ax = bs
	bt = bq
	bu = br
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax & 255
	if uint32(ay) <= 31 {
		goto ct
	}
	if ax&1 != 0 {
		goto S
	}
	if uint32(ay) < 162 {
		ad = bu
		goto T
	}
	if uint32(ay) <= 215 {
		ad = bt + 2
		goto T
	}
	if uint32(ay) <= 251 {
		ad = bt + 3
		goto T
	}
	eJ = 1
	ad = bu + int32(uint32(ax)>>(uint(eJ)%32))&eJ + 3
T:
	eK = ad + 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 16 <= uint32(cU) {
		ax = cU
		bt = ad
		bu = eK
		goto cs
	}
	eL = cU
	eM = eK
	goto cr
ct:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if cR != h0 {
		goto S
	}
	eG = bt + 2
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ax - 17
	eH = 1
	if ay != 16 {
		az = eH
		goto k
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if uint32(eI) < 32 {
		az = eH
		goto k
	}
	eO = eI
	goto aC
b8:
	bB = 0
	goto L
aD:
	bB = eY&1 ^ 3
	goto L
l:
	bB = aC
	goto L
U:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eX
	aC = eX
	goto l
b9:
	if by != cW {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bx
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cX - cY
	if cX != 0 {
		aC = cY
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if uint32(eP) < 32 {
		aC = cY
		goto l
	}
	eY = eP
	goto aD
ca:
	aA = by
	bz = bw
	bA = bx
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = aA & 255
	if uint32(aB) <= 31 {
		goto cv
	}
	if aA&1 != 0 {
		goto U
	}
	if uint32(aB) < 162 {
		ae = bA
		goto V
	}
	if uint32(aB) <= 215 {
		ae = bz + 2
		goto V
	}
	if uint32(aB) <= 251 {
		ae = bz + 3
		goto V
	}
	eT = 1
	ae = bA + int32(uint32(aA)>>(uint(eT)%32))&eT + 3
V:
	eU = ae + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 16 <= uint32(cZ) {
		aA = cZ
		bz = ae
		bA = eU
		goto cu
	}
	eV = cZ
	eW = eU
	goto cb
cv:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if cW != h2 {
		goto U
	}
	eQ = bz + 2
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aA - 17
	eR = 1
	if aB != 16 {
		aC = eR
		goto l
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if uint32(eS) < 32 {
		aC = eR
		goto l
	}
	eY = eS
	goto aD
b1:
	c0 = bD - 16
	goto b5
b2:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	aD = h4 | bD<<8 - 20736
	goto x
b3:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	aD = h5 | (bD<<16 | h6<<8) - 7077888
	goto x
b4:
	aD = e0<<8 | e1<<16 | eZ
	goto x
a4:
	c3 = base.I32_wrap_i64(d1)
	c4 = base.I32_wrap_i64(int64(uint64(d1)>>32)) - 1
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if c4 == 0 {
		goto cx
	}
	e6 = 1
	C = c + 152
	bE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bE == 0 {
		goto cy
	}
	bF = bE + 1
	c6 = int32(uint32(c5)>>23)&256 + c5
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 <= c7 {
		goto cz
	}
	if 16 <= uint32(bG) {
		goto cA
	}
	fd = bG
	fe = bF
cB:
	m.StepsLeft = b - 1
	ij = Fn8530(m, C, fe, fd, c6)
	a = m.M
	b = m.StepsLeft
	bJ = ij
W:
	if bJ&1 != 0 {
		c3 = c3 + e6
		c4 = c4 - e6
		goto cw
	}
	goto av
cx:
	da = c5 | 128
	goto a5
cy:
	bJ = 0
	goto W
aE:
	bJ = fg&1 ^ 3
	goto W
m:
	bJ = aK
	goto W
X:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ff
	aK = ff
	goto m
cz:
	if bG != c6 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bF
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c7 - c8
	if c7 != 0 {
		aK = c8
		goto m
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if uint32(e7) < 32 {
		aK = c8
		goto m
	}
	fg = e7
	goto aE
cA:
	aI = bG
	bH = bE
	bI = bF
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = aI & 255
	if uint32(aJ) <= 31 {
		goto cD
	}
	if aI&1 != 0 {
		goto X
	}
	if uint32(aJ) < 162 {
		af = bI
		goto Y
	}
	if uint32(aJ) <= 215 {
		af = bH + 2
		goto Y
	}
	if uint32(aJ) <= 251 {
		af = bH + 3
		goto Y
	}
	fb = 1
	af = bI + int32(uint32(aI)>>(uint(fb)%32))&fb + 3
Y:
	fc = af + 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if 16 <= uint32(c9) {
		aI = c9
		bH = af
		bI = fc
		goto cC
	}
	fd = c9
	fe = fc
	goto cB
cD:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if c6 != ii {
		goto X
	}
	e8 = bH + 2
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aI - 17
	e9 = 1
	if aJ != 16 {
		aK = e9
		goto m
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if uint32(fa) < 32 {
		aK = e9
		goto m
	}
	fg = fa
	goto aE
au:
	o = fv
	p = base.B2i32(e != 0)
	goto c
ba:
	E = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bR = int32(uint32(bQ) >> 1)
	if uint32(bQ) <= 161 {
		goto cE
	}
	if uint32(bQ) <= 215 {
		goto cF
	}
	if uint32(bQ) <= 251 {
		goto cG
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if bR == 126 {
		goto cH
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	df = ip | (ft<<16 | fu<<24 | fs<<8)
cI:
	if df < 0 {
		goto av
	}
	fv = df
	goto au
bb:
	o = 1
	p = base.B2i32(e != 0)
	goto c
a6:
	bP = 0
	goto D
aF:
	bP = fr&1 ^ 3
	goto D
n:
	bP = aN
	goto D
Z:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fq
	aN = fq
	goto n
a7:
	if bM != db {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bL
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = dc - dd
	if dc != 0 {
		aN = dd
		goto n
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if uint32(fi) < 32 {
		aN = dd
		goto n
	}
	fr = fi
	goto aF
a8:
	aL = bM
	bN = bK
	bO = bL
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aL & 255
	if uint32(aM) <= 31 {
		goto cK
	}
	if aL&1 != 0 {
		goto Z
	}
	if uint32(aM) < 162 {
		ag = bO
		goto aa
	}
	if uint32(aM) <= 215 {
		ag = bN + 2
		goto aa
	}
	if uint32(aM) <= 251 {
		ag = bN + 3
		goto aa
	}
	fm = 1
	ag = bO + int32(uint32(aL)>>(uint(fm)%32))&fm + 3
aa:
	fn = ag + 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 16 <= uint32(de) {
		aL = de
		bN = ag
		bO = fn
		goto cJ
	}
	fo = de
	fp = fn
	goto a9
cK:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if db != ik {
		goto Z
	}
	fj = bN + 2
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aL - 17
	fk = 1
	if aM != 16 {
		aN = fk
		goto n
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if uint32(fl) < 32 {
		aN = fk
		goto n
	}
	fr = fl
	goto aF
cE:
	df = bR - 16
	goto cI
cF:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	o = im | bR<<8 - 20736
	p = base.B2i32(e != 0)
	goto c
cG:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	o = in | (bR<<16 | io<<8) - 7077888
	p = base.B2i32(e != 0)
	goto c
cH:
	o = ft<<8 | fu<<16 | fs
	p = base.B2i32(e != 0)
	goto c
bc:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = iq + base.I32_wrap_i64(hD)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = base.I32_wrap_i64(int64(uint64(hD)>>59)) - 2
	q = 1
	h = aF
	r = aG
	i = aH
	aq = 0
	goto F
bh:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+160))
	fI = 1
	O = fH + fI
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	P = int32(uint32(iu) >> (uint(fI) % 32))
	if P <= 80 {
		goto cL
	}
	if uint32(P) <= 107 {
		goto cM
	}
	if uint32(P) <= 125 {
		goto cN
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if P == 126 {
		goto cO
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	aR = iy | (fK<<16 | fL<<24 | fJ<<8)
y:
	o = aR
	p = bS
	goto c
bi:
	o = 1
	p = bS
	goto c
bd:
	bY = 0
	goto E
aG:
	bY = fG&1 ^ 3
	goto E
o:
	bY = aQ
	goto E
ab:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fF
	aQ = fF
	goto o
be:
	if bV != dg {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bU
	di = 1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dh - di
	if dh != 0 {
		aQ = di
		goto o
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if uint32(fx) < 32 {
		aQ = di
		goto o
	}
	fG = fx
	goto aG
bf:
	aO = bV
	bW = bT
	bX = bU
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO & 255
	if uint32(aP) <= 31 {
		goto cQ
	}
	if aO&1 != 0 {
		goto ab
	}
	if uint32(aP) < 162 {
		ah = bX
		goto ac
	}
	if uint32(aP) <= 215 {
		ah = bW + 2
		goto ac
	}
	if uint32(aP) <= 251 {
		ah = bW + 3
		goto ac
	}
	fB = 1
	ah = bX + int32(uint32(aO)>>(uint(fB)%32))&fB + 3
ac:
	fC = ah + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 16 <= uint32(dj) {
		aO = dj
		bW = ah
		bX = fC
		goto cP
	}
	fD = dj
	fE = fC
	goto bg
cQ:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if dg != is {
		goto ab
	}
	fy = bW + 2
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aO - 17
	fz = 1
	if aP != 16 {
		aQ = fz
		goto o
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if uint32(fA) < 32 {
		aQ = fz
		goto o
	}
	fG = fA
	goto aG
cL:
	aR = P - 16
	goto y
cM:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aR = iv | P<<8 - 20736
	goto y
cN:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aR = iw | (P<<16 | ix<<8) - 7077888
	goto y
cO:
	aR = fK<<8 | fL<<16 | fJ
	goto y
bj:
	dk = base.I32_wrap_i64(aa)
	dl = base.I32_wrap_i64(d2) - 1
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if dl == 0 {
		goto cS
	}
	fS = 1
	G = c + 152
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if bZ == 0 {
		goto cT
	}
	b0 = bZ + 1
	dn = int32(uint32(dm)>>23)&256 + dm
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	do = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if 0 <= do {
		goto cU
	}
	if 16 <= uint32(b1) {
		goto cV
	}
	fZ = b1
	f0 = b0
cW:
	m.StepsLeft = b - 1
	iD = Fn8530(m, G, f0, fZ, dn)
	a = m.M
	b = m.StepsLeft
	b4 = iD
ad:
	if b4&1 != 0 {
		dk = dk + fS
		dl = dl - fS
		goto cR
	}
	goto ax
cS:
	dr = dm | 128
	goto bk
cT:
	b4 = 0
	goto ad
aH:
	b4 = f2&1 ^ 3
	goto ad
p:
	b4 = aU
	goto ad
ae:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f1
	aU = f1
	goto p
cU:
	if b1 != dn {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b0
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = do - dp
	if do != 0 {
		aU = dp
		goto p
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if uint32(fT) < 32 {
		aU = dp
		goto p
	}
	f2 = fT
	goto aH
cV:
	aS = b1
	b2 = bZ
	b3 = b0
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aS & 255
	if uint32(aT) <= 31 {
		goto cY
	}
	if aS&1 != 0 {
		goto ae
	}
	if uint32(aT) < 162 {
		ai = b3
		goto af
	}
	if uint32(aT) <= 215 {
		ai = b2 + 2
		goto af
	}
	if uint32(aT) <= 251 {
		ai = b2 + 3
		goto af
	}
	fX = 1
	ai = b3 + int32(uint32(aS)>>(uint(fX)%32))&fX + 3
af:
	fY = ai + 1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if 16 <= uint32(dq) {
		aS = dq
		b2 = ai
		b3 = fY
		goto cX
	}
	fZ = dq
	f0 = fY
	goto cW
cY:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dn != iC {
		goto ae
	}
	fU = b2 + 2
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aS - 17
	fV = 1
	if aT != 16 {
		aU = fV
		goto p
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if uint32(fW) < 32 {
		aU = fV
		goto p
	}
	f2 = fW
	goto aH
H:
	if d2 == 0 {
		goto cZ
	}
	aZ = 1
	iL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < iL {
		T = aZ
		goto q
	}
	iM = *(*int32)(unsafe.Add(a, _consts[48]))
	if iM != 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 1
	m.StepsLeft = b - 1
	Fn8520(m, l5)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, _consts[49])) = gj
	if 0 < gj {
		T = aZ
		goto q
	}
c1:
	iN = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+196)) = uint16(iN)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 25837860
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = aa
	m.StepsLeft = b - 1
	S = Fn8758(m, c+192, c+56)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, _consts[50]))
	dw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if iO != 0 {
		goto c2
	}
	if dw <= 0 {
		x = aZ
		goto r
	}
	iS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dy = dw - 1
	dz = iS
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dz)))
	gr = base.B2i32(S != gq)
	if S == gq {
		x = gr
		goto r
	}
	if dy != 0 {
		dy = dy - 1
		dz = dz + 4
		goto c3
	}
	x = gr
r:
	*(*int32)(unsafe.Add(a, uint32(S))) = 25837860
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if iT&4 == 0 {
		T = x
		goto q
	}
	iU = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gs = iU - 4
	iV = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = iV - 1
	*(*int32)(unsafe.Add(a, uint32(gs))) = gt
	if gt != 0 {
		T = x
		goto q
	}
	iW = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gu = iW - 4
	if gu == 25542640 {
		T = x
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	T = x
q:
	g = aY
	j = q
	k = T
	s = T & bd
	t = h
	l = r
	u = i
	goto b
bp:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+160))
	ge = 1
	Q = gd + ge
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	R = int32(uint32(iG) >> (uint(ge) % 32))
	if R <= 80 {
		goto c4
	}
	if uint32(R) <= 107 {
		goto c5
	}
	if uint32(R) <= 125 {
		goto c6
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R == 126 {
		goto c7
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	ak = iK | (gg<<16 | gh<<24 | gf<<8)
z:
	if ak < 0 {
		goto ax
	}
	aY = ak
	goto H
bq:
	aY = 1
	goto H
bl:
	cb = 0
	goto G
aI:
	cb = gc&1 ^ 3
	goto G
s:
	cb = aX
	goto G
ag:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = gb
	aX = gb
	goto s
bm:
	if b8 != ds {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b7
	du = 1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dt - du
	if dt != 0 {
		aX = du
		goto s
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if uint32(f3) < 32 {
		aX = du
		goto s
	}
	gc = f3
	goto aI
bn:
	aV = b8
	b9 = b6
	ca = b7
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aV & 255
	if uint32(aW) <= 31 {
		goto c9
	}
	if aV&1 != 0 {
		goto ag
	}
	if uint32(aW) < 162 {
		aj = ca
		goto ah
	}
	if uint32(aW) <= 215 {
		aj = b9 + 2
		goto ah
	}
	if uint32(aW) <= 251 {
		aj = b9 + 3
		goto ah
	}
	f7 = 1
	aj = ca + int32(uint32(aV)>>(uint(f7)%32))&f7 + 3
ah:
	f8 = aj + 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if 16 <= uint32(dv) {
		aV = dv
		b9 = aj
		ca = f8
		goto c8
	}
	f9 = dv
	ga = f8
	goto bo
c9:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if ds != iE {
		goto ag
	}
	f4 = b9 + 2
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aV - 17
	f5 = 1
	if aW != 16 {
		aX = f5
		goto s
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	if uint32(f6) < 32 {
		aX = f5
		goto s
	}
	gc = f6
	goto aI
c4:
	ak = R - 16
	goto z
c5:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ak = iH | R<<8 - 20736
	goto z
c6:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ak = iI | (R<<16 | iJ<<8) - 7077888
	goto z
c7:
	ak = gg<<8 | gh<<16 | gf
	goto z
cZ:
	g = aY
	j = q
	k = 0
	s = b5
	t = h
	l = r
	u = i
	goto b
c0:
	gi = *(*int32)(unsafe.Add(a, _consts[49]))
	if gi <= 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gi
	g = aY
	j = q
	k = aZ
	s = bd
	t = h
	l = r
	u = i
	goto b
c2:
	if dw <= 0 {
		x = aZ
		goto r
	}
	dx = 0
	gk = b5
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = S
	iP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(iP+dx)))
	iQ = *(*int32)(unsafe.Add(a, uint32(al)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gl
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = gl
	m.StepsLeft = b - 1
	gm = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, c+52, c+48)
	a = m.M
	b = m.StepsLeft
	gn = base.B2i32(gm == 0)
	if gm != 0 {
		x = gn
		goto r
	}
	gp = gk + 1
	iR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if gp < iR {
		dx = dx + 4
		gk = gp
		goto da
	}
	x = gn
	goto r
br:
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	g = iX
	j = q
	k = 1
	s = 0
	t = h
	l = r
	u = i
	goto b
bw:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+160))
	gG = 1
	V = gF + gG
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	W = int32(uint32(i1) >> (uint(gG) % 32))
	if W <= 80 {
		goto db
	}
	if uint32(W) <= 107 {
		goto dc
	}
	if uint32(W) <= 125 {
		goto dd
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W == 126 {
		goto de
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	an = i5 | (gI<<16 | gJ<<24 | gH<<8)
A:
	if 0 <= an {
		g = an
		j = q
		k = dA
		s = U
		t = h
		l = r
		u = i
		goto b
	}
	goto by
bx:
	g = 1
	j = q
	k = dA
	s = U
	t = h
	l = r
	u = i
	goto b
bs:
	ch = 0
	goto I
aJ:
	ch = gE&1 ^ 3
	goto I
t:
	ch = a2
	goto I
ai:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gD
	a2 = gD
	goto t
bt:
	if ce != dB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cd
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = dC - dD
	if dC != 0 {
		a2 = dD
		goto t
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if uint32(gv) < 32 {
		a2 = dD
		goto t
	}
	gE = gv
	goto aJ
bu:
	a0 = ce
	cf = cc
	cg = cd
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 & 255
	if uint32(a1) <= 31 {
		goto dg
	}
	if a0&1 != 0 {
		goto ai
	}
	if uint32(a1) < 162 {
		am = cg
		goto aj
	}
	if uint32(a1) <= 215 {
		am = cf + 2
		goto aj
	}
	if uint32(a1) <= 251 {
		am = cf + 3
		goto aj
	}
	gz = 1
	am = cg + int32(uint32(a0)>>(uint(gz)%32))&gz + 3
aj:
	gA = am + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if 16 <= uint32(dE) {
		a0 = dE
		cf = am
		cg = gA
		goto df
	}
	gB = dE
	gC = gA
	goto bv
dg:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if dB != iZ {
		goto ai
	}
	gw = cf + 2
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a0 - 17
	gx = 1
	if a1 != 16 {
		a2 = gx
		goto t
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if uint32(gy) < 32 {
		a2 = gx
		goto t
	}
	gE = gy
	goto aJ
db:
	an = W - 16
	goto A
dc:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	an = i2 | W<<8 - 20736
	goto A
dd:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	an = i3 | (W<<16 | i4<<8) - 7077888
	goto A
de:
	an = gI<<8 | gJ<<16 | gH
	goto A
bz:
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	if uint32(ci) <= 161 {
		goto h
	}
	if uint32(ci) <= 215 {
		goto h
	}
	if uint32(ci) <= 251 {
		goto h
	}
	if int32(uint32(ci)>>1) == 126 {
		goto h
	}
	goto h
bA:
	jc = *(*int32)(unsafe.Add(a, uint32(gO)))
	dF = gP - 1
	dG = jc
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if dF == 0 {
		goto di
	}
	gQ = 1
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cj == 0 {
		goto dj
	}
	ck = cj + 1
	dI = int32(uint32(dH)>>23)&256 + dH
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= dJ {
		goto dk
	}
	if 16 <= uint32(cl) {
		goto dl
	}
	gX = cl
	gY = ck
dm:
	m.StepsLeft = b - 1
	je = Fn8530(m, d, gY, gX, dI)
	a = m.M
	b = m.StepsLeft
	co = je
ak:
	if co&1 != 0 {
		dF = dF - gQ
		dG = dG + gQ
		goto dh
	}
	dR = -1
	goto ay
di:
	dM = dH | 128
	goto bB
dj:
	co = 0
	goto ak
aK:
	co = g0&1 ^ 3
	goto ak
u:
	co = a5
	goto ak
al:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gZ
	a5 = gZ
	goto u
dk:
	if cl != dI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ck
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dJ - dK
	if dJ != 0 {
		a5 = dK
		goto u
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if uint32(gR) < 32 {
		a5 = dK
		goto u
	}
	g0 = gR
	goto aK
dl:
	a3 = cl
	cm = cj
	cn = ck
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a3 & 255
	if uint32(a4) <= 31 {
		goto do
	}
	if a3&1 != 0 {
		goto al
	}
	if uint32(a4) < 162 {
		ao = cn
		goto am
	}
	if uint32(a4) <= 215 {
		ao = cm + 2
		goto am
	}
	if uint32(a4) <= 251 {
		ao = cm + 3
		goto am
	}
	gV = 1
	ao = cn + int32(uint32(a3)>>(uint(gV)%32))&gV + 3
am:
	gW = ao + 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 16 <= uint32(dL) {
		a3 = dL
		cm = ao
		cn = gW
		goto dn
	}
	gX = dL
	gY = gW
	goto dm
do:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if dI != jd {
		goto al
	}
	gS = cm + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gS
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a3 - 17
	gT = 1
	if a4 != 16 {
		a5 = gT
		goto u
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if uint32(gU) < 32 {
		a5 = gT
		goto u
	}
	g0 = gU
	goto aK
bG:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	cw = int32(uint32(cv) >> 1)
	if uint32(cv) <= 161 {
		K = cw - 16
		goto f
	}
	if uint32(cv) <= 215 {
		goto dp
	}
	if uint32(cv) <= 251 {
		goto dq
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if cw == 126 {
		K = hc | (hd<<8 | he<<16)
		goto f
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	K = jk | (hd<<16 | he<<24 | hc<<8)
	goto f
bH:
	K = 1
	goto f
bC:
	cu = 0
	goto J
aL:
	cu = hb&1 ^ 3
	goto J
v:
	cu = a8
	goto J
an:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ha
	a8 = ha
	goto v
bD:
	if cr != dN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cq
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dO - dP
	if dO != 0 {
		a8 = dP
		goto v
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if uint32(g2) < 32 {
		a8 = dP
		goto v
	}
	hb = g2
	goto aL
bE:
	a6 = cr
	cs = cp
	ct = cq
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 & 255
	if uint32(a7) <= 31 {
		goto ds
	}
	if a6&1 != 0 {
		goto an
	}
	if uint32(a7) < 162 {
		ap = ct
		goto ao
	}
	if uint32(a7) <= 215 {
		ap = cs + 2
		goto ao
	}
	if uint32(a7) <= 251 {
		ap = cs + 3
		goto ao
	}
	g6 = 1
	ap = ct + int32(uint32(a6)>>(uint(g6)%32))&g6 + 3
ao:
	g7 = ap + 1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 16 <= uint32(dQ) {
		a6 = dQ
		cs = ap
		ct = g7
		goto dr
	}
	g8 = dQ
	g9 = g7
	goto bF
ds:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if dN != jf {
		goto an
	}
	g3 = cs + 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6 - 17
	g4 = 1
	if a7 != 16 {
		a8 = g4
		goto v
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if uint32(g5) < 32 {
		a8 = g4
		goto v
	}
	hb = g5
	goto aL
dp:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	K = jh | cw<<8 - 20736
	goto f
dq:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	K = ji | (cw<<16 | jj<<8) - 7077888
	goto f
bJ:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cy = int32(uint32(cx) >> 1)
	if uint32(cx) <= 161 {
		goto dt
	}
	if uint32(cx) <= 215 {
		goto du
	}
	if uint32(cx) <= 251 {
		goto dv
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if cy == 126 {
		goto dw
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	X = jq | (hi<<16 | hj<<24 | hh<<8)
	goto g
bK:
	X = 1
	goto g
dt:
	X = cy - 16
	goto g
du:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	X = jn | cy<<8 - 20736
	goto g
dv:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	X = jo | (cy<<16 | jp<<8) - 7077888
	goto g
dw:
	X = hi<<8 | hj<<16 | hh
	goto g
bL:
	if s != 0 {
		goto bN
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dS
	dT = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dT
	jD = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jF
	m.StepsLeft = b - 1
	Fn8535(m, l0, c+40, c+32, c+24, 7, l5)
	a = m.M
	b = m.StepsLeft
	goto az
bO:
	jr = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	dU = jr + g*28
	js = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	jG = *(*int64)(unsafe.Add(a, uint32(dU)))
	Y = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	dV = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if uint32((dV-48)&255) <= 9 {
		goto dx
	}
	ho = dV - 65
	if 25 < uint32(ho) {
		N = Z
		goto e
	}
	ju = int32(*(*int8)(unsafe.Add(a, uint32(Y)+1)))
	hp = ju - 65
	if 25 < uint32(hp) {
		N = Z
		goto e
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+2)))
	if jv != 0 {
		N = Z
		goto e
	}
	N = ho*26 + hp + 1001
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = js
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	goto az
dx:
	hl = int32(*(*int8)(unsafe.Add(a, uint32(Y)+1)))
	if uint32((hl-58)&255) < 246 {
		N = Z
		goto e
	}
	hm = int32(*(*int8)(unsafe.Add(a, uint32(Y)+2)))
	if uint32((hm-58)&255) < 246 {
		N = Z
		goto e
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+3)))
	if jt != 0 {
		N = Z
		goto e
	}
	hn = 10
	N = (dV*hn+hl)*hn + hm - 5327
	goto e
bP:
	jw = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	dW = *(*int32)(unsafe.Add(a, uint32(jw+g*28)))
	if dW != 0 {
		goto dy
	}
	hq = 0
dz:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = hq
	*(*int32)(unsafe.Add(a, uint32(l2))) = dW
	goto bQ
dy:
	m.StepsLeft = b - 1
	jx = Fn1018(m, dW)
	a = m.M
	b = m.StepsLeft
	hq = jx
	goto dz
bR:
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	dX = *(*int32)(unsafe.Add(a, uint32(jy+g*28)+4))
	if dX != 0 {
		goto dA
	}
	hr = 0
dB:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(l3))) = dX
	goto bS
dA:
	m.StepsLeft = b - 1
	jz = Fn1018(m, dX)
	a = m.M
	b = m.StepsLeft
	hr = jz
	goto dB
bT:
	jH = *(*int64)(unsafe.Add(a, uint32(l4)))
	d3 = jH
	goto bW
bU:
	m.StepsLeft = b - 1
	jB = Fn1018(m, dY)
	a = m.M
	b = m.StepsLeft
	hG = base.I64_extend_i32_u(jB) << 32
	goto bV
bX:
	hs = 2
	goto bY
bZ:
	ht = 4
	goto b0
}
