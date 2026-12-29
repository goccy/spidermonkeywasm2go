//go:build !arm64 && !amd64

package p54

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p53"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn1162(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, dA, c, dB, dC, ac, a4, a5, a6, ad, B, C, ae, a7, a8, af int32
	var ag, a9, ba, dD, dE, dF, dG, bb, bc, D, E, ah, bd, be, ai, bf int32
	var dH, dI, dJ, F, bg, dK, dL, bh, dM, u, bi, aj, dN, bj, G, ak int32
	var dO, bk, bl, bm, bn, al, dP, d, k, dQ, bo, bp, dR, dS, bq, dT int32
	var dU, dV, dW, dX, dY, br, dZ, d0, bs, d1, bt, d2, d3, d4, d5, H int32
	var d6, d7, I, d8, d9, J, ea, am, an, ao, K, ap, L, N, aq, ar int32
	var bu, bv, eb, ec, ed, ee, bw, bx, as, by, at, bz, bA, ef, eg, au int32
	var bB, av, bC, bD, aw, bE, bF, eh, ei, ej, ek, bG, bH, bI, el, bJ int32
	var em, bK, bL, en, eo, ep, ax, x, eq, er, es, et, bM, bN, bO, bP int32
	var ay, bQ, bR, bS, bT, az, eu, e, l, ev, bU, bV, ew, ex, bW, ey int32
	var ez, eA, eB, eC, eD, bX, eE, bY, bZ, b0, b1, aA, b2, aB, b3, b4 int32
	var b5, b6, b7, eF, eG, eH, eI, b8, aC, b9, ca, aD, cb, aE, cc, aF int32
	var cd, ce, cf, cg, aG, h, y, z, aH, ch, aI, ci, cj, v, ck, cl int32
	var cm, aJ, cn, co, aK, aL, cp, aM, cq, A, cr, cs, aN, aO, O, P int32
	var ct, cu, cv, cw, cx, aP, eJ, cy, cz, eK, eL, Q, cA, cB, cC, cD int32
	var aQ, eM, f, n, eN, cE, cF, eO, eP, cG, eQ, eR, eS, eT, eU, eV int32
	var cH, eW, cI, cJ, cK, cL, w, aR, cM, aS, eX, cN, aT, cO, cP, eY int32
	var eZ, e0, e1, cQ, cR, R, S, aU, cS, cT, cU, cV, cW, e2, aV, T int32
	var e3, cX, cY, cZ, c0, aW, e4, g, o, e5, c1, c2, e6, e7, c3, e8 int32
	var e9, fa, fb, fc, fd, c4, fe, ff, U, c5, fg, fh, c6, fi, fj, V int32
	var fk, fl, fm, fn, W, fo, fp, X, fq, fr, Y, fs, p, ft, fu, Z int32
	var c7, fv, fw, fx, c8, fy, fz, fA, fB, c9, da, aa, fC, fD, j, aX int32
	var aY, fE, ab, fF int32
	var q, fG, fH, fI, db, dc, dd, de, df, aZ, fJ, fK, fL, fM, r, fN int64
	var s, fO, fP, dg, dh, di, fQ, a0, fR, fS, fT, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, f2, dj, dk, dl, f3, a1, f4, f5, f6, f7, f8, f9, t int64
	var ga, dm, dn, do, dp, dq, a2, gb, gc, gd, ge, gf, a3, dr, gg, gh int64
	var ds, gi, dt, du, gj, dv, dw, gk, dx, dy, gl, dz float64
	i = 0
	dA = m.G0
	c = dA - 32
	m.G0 = c
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	switch dB - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = dC
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(ac) <= 8 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	a5 = i
	a6 = ac
C:
	ad = a5
	B = i
	C = a6
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 0 {
		goto D
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if q&-4294967296 == -541165879296 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	a9 = ag + 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	*(*int32)(unsafe.Add(a, uint32(ag)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	if uint64(q) <= 18446743536838639615 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	dE = Fn1672(m, dD, c+24, c+8)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gi = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bb = dG
	bc = dF
	dt = gi
H:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	if base.F64_gt(dt, float64(0)) == 0 {
		goto h
	}
I:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(E) <= uint32(D) {
		goto J
	}
	ah = D + 1
	if uint32(E) <= uint32(ah) {
		goto K
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	be = 3
	fG = *(*int64)(unsafe.Add(a, uint32(bd+D<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(bd+ah<<(uint(be)%32)))) = fG
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bf = ai - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bf
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(ai) <= uint32(dH) {
		F = ai
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = bf
	ak = dI
L:
	if uint32(ak) <= uint32(G) {
		aX = G
		aY = ak
		goto b
	}
	db = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	dc = -4294967296
	dd = db & dc
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bk = dO + G<<3
	de = *(*int64)(unsafe.Add(a, uint32(bk)))
	if de&dc == -523986010112 {
		goto M
	}
	if dd != -523986010112 {
		goto N
	}
	df = -536870912001
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = df
P:
	ad = 1
	goto g
b:
	fE = m.G0
	ab = fE - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX
	m.StepsLeft = b - 1
	fF = Fn10873(m, 8584077, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fF
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ft = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ft
	Z = 0
	c7 = c + 24
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	m.StepsLeft = b - 1
	fx = Fn1163(m, p, c7, 0, fv, fw)
	a = m.M
	b = m.StepsLeft
	if fx == Z {
		aa = Z
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if uint32(c8) < uint32(fy) {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	da = l0 + 48
	if c9 != da {
		goto S
	}
T:
	gh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gh | -498216206336
	aa = 1
c:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	j = aa
	goto a
k:
	w = cJ
	aR = cK
	cM = cL
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == 0 {
		goto U
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if t&-4294967296 == -541165879296 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	cO = aT + 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	*(*int32)(unsafe.Add(a, uint32(aT)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cP
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	if uint64(t) <= 18446743536838639615 {
		goto W
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	eZ = Fn1672(m, eY, c+24, c+8)
	a = m.M
	b = m.StepsLeft
	if eZ == 0 {
		goto X
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gl = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cQ = e1
	cR = e0
	dz = gl
Y:
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ
	if base.F64_gt(dz, float64(0)) == 0 {
		goto m
	}
Z:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(S) <= uint32(R) {
		goto aa
	}
	aU = R + 1
	if uint32(S) <= uint32(aU) {
		goto ab
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cT = 3
	ga = *(*int64)(unsafe.Add(a, uint32(cS+R<<(uint(cT)%32))))
	*(*int64)(unsafe.Add(a, uint32(cS+aU<<(uint(cT)%32)))) = ga
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cV = cU - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = cV
	cW = 0
	if cU == cW {
		U = cW
		goto n
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = e2
	T = cV
ac:
	if uint32(aV) <= uint32(T) {
		goto ad
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	dn = -4294967296
	do = dm & dn
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cX = e3 + T<<3
	dp = *(*int64)(unsafe.Add(a, uint32(cX)))
	if dp&dn == -523986010112 {
		goto ae
	}
	if do != -523986010112 {
		goto af
	}
	dq = -536870912001
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dq
ah:
	aR = 1
	goto l
d:
	K = am
	ap = i
	L = an
	N = ao
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch K {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if s&-4294967296 == -541165879296 {
		goto ak
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bE = aw + 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+52))
	*(*int32)(unsafe.Add(a, uint32(aw)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	if uint64(s) <= 18446743536838639615 {
		goto al
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	ei = Fn1672(m, eh, c+24, c+8)
	a = m.M
	b = m.StepsLeft
	if ei == 0 {
		goto am
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gk = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bG = ek
	bH = ej
	dx = gk
an:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG
	if base.F64_gt(dx, float64(0)) == 0 {
		goto o
	}
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bI + 1
	el = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bK = el + bI<<3
ap:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bL + 1
	en = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	fO = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(en+bL<<3))) = fO
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ax = eo
	x = ep
aq:
	if uint32(ax) < uint32(x) {
		goto ar
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(bM) <= uint32(bN) {
		goto as
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bZ = 3
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aA = bY + x<<(uint(bZ)%32)
	b2 = x
	aB = b0 + b1<<(uint(bZ)%32)
	b3 = b1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = fV
	b4 = 8
	b5 = 1
	b6 = b3 + b5
	b7 = b2 + b5
	if uint32(b7) <= uint32(ax) {
		aA = aA + b4
		b2 = b7
		aB = aB + b4
		b3 = b6
		goto at
	}
	b8 = b6
	aC = bN
	b9 = bY
	ca = b0
au:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if uint32(aC) < uint32(aD) {
		goto f
	}
	cb = 3
	aE = ca + b8<<(uint(cb)%32)
	cc = aD
	aF = b9 + aD<<(uint(cb)%32)
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = fW
	cd = 8
	ce = cc + 1
	if uint32(ce) <= uint32(aC) {
		aE = aE + cd
		cc = ce
		aF = aF + cd
		goto av
	}
f:
	cf = ap
	cg = 1
aw:
	aG = cg
	h = cf
	y = L
	z = N
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 0 {
		goto ax
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cz = eJ + cy<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cz
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aG = 0
	h = cz
	y = eK
	z = cy
	goto p
A:
	am = 2
	an = i
	ao = i
	goto d
z:
	am = 1
	an = i
	ao = i
	goto d
y:
	a5 = 1
	a6 = i
	goto C
x:
	cJ = i
	cK = 1
	cL = i
	goto k
B:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a4
	cJ = a4
	cK = i
	cL = ac
	goto k
ay:
	ad = 0
	B = bs
	C = d1
	goto g
az:
	d9 = m.G0
	J = d9 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	m.StepsLeft = b - 1
	ea = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ea
	base.Wasm_trap_unreachable()
	for {
	}
K:
	d7 = m.G0
	I = d7 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(I))) = ah
	m.StepsLeft = b - 1
	d8 = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = d8
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d5 = m.G0
	H = d5 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	m.StepsLeft = b - 1
	d6 = Fn10873(m, 8584077, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = d6
	base.Wasm_trap_unreachable()
	for {
	}
G:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	j = 0
	goto a
aA:
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bt
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = d2 + C<<3
	am = 0
	an = C
	ao = bt
	goto d
aB:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bs = d0 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bs
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	goto ay
q:
	if uint32(bi) < uint32(u) {
		goto aB
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aj) <= uint32(u) {
		aX = u
		aY = aj
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fI = *(*int64)(unsafe.Add(a, uint32(dN+u<<3)))
	bj = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = fI
	G = bj
	ak = aj
	goto L
D:
	ae = C - 1
	if uint32(ae) <= uint32(B) {
		goto aA
	}
	a7 = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a7
	a8 = B + 3
	if uint32(ae) < uint32(a8) {
		goto aC
	}
	af = a8
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = af
	u = a7
	bi = af
	goto q
aC:
	af = ae
	goto aD
i:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bg) <= uint32(F) {
		goto az
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fH = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(dK+F<<3))) = fH
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bh = dL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bh
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	u = bh
	bi = dM
	goto q
h:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	F = dJ + 1
	goto i
E:
	if base.I32_wrap_i64(q) <= 0 {
		goto h
	}
	goto I
F:
	if uint64(q) < 18446743528248705024 {
		goto aE
	}
	ds = base.F64_convert_i32_s(base.I32_wrap_i64(q))
aF:
	bb = ba
	bc = a9
	dt = ds
	goto H
aE:
	ds = base.F64_reinterpret_i64(q)
	goto aF
r:
	dZ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(dZ)
	j = br
	goto a
aG:
	br = 0
	goto r
N:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if bl != 0 {
		goto aH
	}
	al = 0
	dP = m.G0
	d = dP - 96
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+56))
	bo = 52
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = d + bo
	aZ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k + 56
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dQ
	fJ = *(*int64)(unsafe.Add(a, uint32(l0+112)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = fK
	bp = k + bo
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bp
	dR = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dR
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fL | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	m.StepsLeft = b - 1
	dS = Fn5157(m, k, d+24, 8637704, d+32, d+8, al)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		goto aI
	}
	bq = al
aJ:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	m.G0 = d + 96
	if bq == 0 {
		goto aG
	}
	goto P
M:
	df = base.I64_extend_i32_u(base.B2i32(dd != -523986010112)) | -541165879296
	goto O
aH:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = de
	bm = 2
	if bl == bm {
		goto aK
	}
	bn = bm
aL:
	br = bn
	goto r
aK:
	bn = 3
	goto aL
aI:
	fM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fM
	bq = 1
	goto aJ
am:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	j = 0
	goto a
aM:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	j = 0
	goto a
aj:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if r&-4294967296 == -541165879296 {
		goto aN
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bu = ar + 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	*(*int32)(unsafe.Add(a, uint32(ar)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	if uint64(r) <= 18446743536838639615 {
		goto aO
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	ec = Fn1672(m, eb, c+24, c+8)
	a = m.M
	b = m.StepsLeft
	if ec == 0 {
		goto aM
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bw = ee
	bx = ed
	dv = gj
aP:
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	if base.F64_gt(dv, float64(0)) == 0 {
		goto s
	}
aQ:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = as
	by = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = by + 1
	ax = by
	x = as
	goto aq
ai:
	if uint32(L) <= uint32(N) {
		goto j
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aq
	cf = aq
	cg = aq
	goto aw
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(bz) < uint32(at) {
		goto f
	}
	bA = at << 3
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	au = bA + ef
	bB = at
	av = eg + bA
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(av))) = fN
	bC = 8
	bD = bB + 1
	if uint32(bD) <= uint32(bz) {
		au = au + bC
		bB = bD
		av = av + bC
		goto aR
	}
	goto f
aN:
	if base.I32_wrap_i64(r) <= 0 {
		goto s
	}
	goto aQ
aO:
	if uint64(r) < 18446743528248705024 {
		goto aS
	}
	du = base.F64_convert_i32_s(base.I32_wrap_i64(r))
aT:
	bw = bv
	bx = bu
	dv = du
	goto aP
aS:
	du = base.F64_reinterpret_i64(r)
	goto aT
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bJ + 1
	em = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bK = em + bJ<<3
	goto ap
ak:
	if base.I32_wrap_i64(s) <= 0 {
		goto o
	}
	goto ao
al:
	if uint64(s) < 18446743528248705024 {
		goto aU
	}
	dw = base.F64_convert_i32_s(base.I32_wrap_i64(s))
aV:
	bG = bF
	bH = bE
	dx = dw
	goto an
aU:
	dw = base.F64_reinterpret_i64(s)
	goto aV
ar:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	et = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b8 = eq
	aC = et
	b9 = er
	ca = es
	goto au
as:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bP = 3
	ay = bO + bM<<(uint(bP)%32)
	fP = int64(*(*uint32)(unsafe.Add(a, uint32(ay)+4)))
	dg = fP << 32
	bQ = bO + x<<(uint(bP)%32)
	dh = *(*int64)(unsafe.Add(a, uint32(bQ)))
	if dh&-4294967296 == -523986010112 {
		goto aW
	}
	if dg != -523986010112 {
		goto aX
	}
	di = -536870912001
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = di
aZ:
	K = 2
	goto e
t:
	eE = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(eE)
	j = bX
	goto a
a0:
	bX = 0
	goto t
aX:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if bR != 0 {
		goto a1
	}
	az = 0
	eu = m.G0
	e = eu - 96
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bU = 52
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = e + bU
	a0 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = a0
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l + 56
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e + 80
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ev
	fR = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = fS
	bV = l + bU
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bV
	ew = *(*int32)(unsafe.Add(a, uint32(l)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ew
	fT = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fT | -498216206336
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
	m.StepsLeft = b - 1
	ex = Fn5157(m, l, e+24, 8637704, e+32, e+8, az)
	a = m.M
	b = m.StepsLeft
	if ex != 0 {
		goto a2
	}
	bW = az
a3:
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	m.G0 = e + 96
	if bW == 0 {
		goto a0
	}
	goto aZ
aW:
	di = base.I64_extend_i32_u(base.B2i32(dg != -523986010112)) | -541165879296
	goto aY
a1:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	fQ = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fQ
	bS = 2
	if bR == bS {
		goto a4
	}
	bT = bS
a5:
	bX = bT
	goto t
a4:
	bT = 3
	goto a5
a2:
	fU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fU
	bW = 1
	goto a3
a6:
	cI = z << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cI
	f8 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = base.I64_rotl(f8, int64(32))
	K = 0
	ap = h
	L = y
	N = cI
	goto e
a7:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Q = eL + aI<<3
	f2 = int64(*(*uint32)(unsafe.Add(a, uint32(Q+12))))
	dj = f2 << 32
	dk = *(*int64)(unsafe.Add(a, uint32(Q)))
	if dk&-4294967296 == -523986010112 {
		goto a8
	}
	if dj != -523986010112 {
		goto a9
	}
	dl = -536870912001
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dl
bb:
	K = 1
	ap = h
	L = y
	N = z
	goto e
ax:
	if uint32(y) <= uint32(h) {
		goto a6
	}
	aH = 1
	ch = h - aH
	aI = ch + z
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = aI
	ci = y - aH
	cj = ch + z<<(uint(aH)%32)
	if uint32(ci) < uint32(cj) {
		goto bc
	}
	v = cj
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = v
	if uint32(aI) < uint32(v) {
		goto a7
	}
	if uint32(v) < uint32(h) {
		aP = h
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cm = v - h
	aJ = (cm + 1) & 3
	if aJ != 0 {
		goto be
	}
	A = h
bf:
	if uint32(cm) < 3 {
		aP = A
		goto u
	}
	cr = A << 3
	cs = v - A + 1
	aN = ck
	aO = cl
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aO + cr
	P = aN + cr
	fY = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(O))) = fY
	ct = 8
	fZ = *(*int64)(unsafe.Add(a, uint32(P+ct)))
	*(*int64)(unsafe.Add(a, uint32(O+ct))) = fZ
	cu = 16
	f0 = *(*int64)(unsafe.Add(a, uint32(P+cu)))
	*(*int64)(unsafe.Add(a, uint32(O+cu))) = f0
	cv = 24
	f1 = *(*int64)(unsafe.Add(a, uint32(P+cv)))
	*(*int64)(unsafe.Add(a, uint32(O+cv))) = f1
	cw = 32
	cx = cs - 4
	if cx != 0 {
		cs = cx
		aN = aN + cw
		aO = aO + cw
		goto bg
	}
	aP = A
u:
	aG = 1
	h = aP
	goto p
bc:
	v = ci
	goto bd
be:
	cn = 3
	co = h << (uint(cn) % 32)
	aK = ck + co
	aL = co + cl
	cp = aJ << (uint(cn) % 32)
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = fX
	aM = 8
	cq = cp - aM
	if cq != 0 {
		aK = aK + aM
		aL = aL + aM
		cp = cq
		goto bh
	}
	A = aJ + h
	goto bf
v:
	eW = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(eW)
	j = cH
	goto a
bi:
	cH = 0
	goto v
a9:
	cA = Q + 8
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if cB != 0 {
		goto bj
	}
	aQ = 0
	eM = m.G0
	f = eM - 96
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	eN = *(*int32)(unsafe.Add(a, uint32(n)+56))
	cE = 52
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = f + cE
	a1 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = a1
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = n + 56
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 80
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = eN
	f4 = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = f5
	cF = n + cE
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cF
	eO = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eO
	f6 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = f6 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	m.StepsLeft = b - 1
	eP = Fn5157(m, n, f+24, 8637704, f+32, f+8, aQ)
	a = m.M
	b = m.StepsLeft
	if eP != 0 {
		goto bk
	}
	cG = aQ
bl:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+52))
	eV = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV
	m.G0 = f + 96
	if cG == 0 {
		goto bi
	}
	goto bb
a8:
	dl = base.I64_extend_i32_u(base.B2i32(dj != -523986010112)) | -541165879296
	goto ba
bj:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dk
	f3 = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f3
	cC = 2
	if cB == cC {
		goto bm
	}
	cD = cC
bn:
	cH = cD
	goto v
bm:
	cD = 3
	goto bn
bk:
	f7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f7
	cG = 1
	goto bl
bo:
	w = c6
	aR = 0
	cM = fi
	goto l
bp:
	fr = m.G0
	Y = fr - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	m.StepsLeft = b - 1
	fs = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fs
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fp = m.G0
	X = fp - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(X))) = aU
	m.StepsLeft = b - 1
	fq = Fn10873(m, 8584077, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fq
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fn = m.G0
	W = fn - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W))) = R
	m.StepsLeft = b - 1
	fo = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fo
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm
	j = 0
	goto a
ad:
	fj = m.G0
	V = fj - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	m.StepsLeft = b - 1
	fk = Fn10873(m, 8584077, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fk
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(c5) <= uint32(U) {
		goto bp
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gf = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(fg+U<<3))) = gf
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	c6 = fh + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c6
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	goto bo
m:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	U = ff + 1
	goto n
U:
	if uint32(cM) <= uint32(w) {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aS) <= uint32(w) {
		aX = w
		aY = aS
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f9 = *(*int64)(unsafe.Add(a, uint32(eX+w<<3)))
	cN = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = cN
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = f9
	aV = aS
	T = cN
	goto ac
V:
	if base.I32_wrap_i64(t) <= 0 {
		goto m
	}
	goto Z
W:
	if uint64(t) < 18446743528248705024 {
		goto bq
	}
	dy = base.F64_convert_i32_s(base.I32_wrap_i64(t))
br:
	cQ = cP
	cR = cO
	dz = dy
	goto Y
bq:
	dy = base.F64_reinterpret_i64(t)
	goto br
w:
	fe = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(fe)
	j = c4
	goto a
bs:
	c4 = 0
	goto w
af:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+173)))
	if cY != 0 {
		goto bt
	}
	aW = 0
	e4 = m.G0
	g = e4 - 96
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	e5 = *(*int32)(unsafe.Add(a, uint32(o)+56))
	c1 = 52
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = g + c1
	a2 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = o + 56
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = g + 80
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = e5
	gb = *(*int64)(unsafe.Add(a, uint32(l0+112)))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = gc
	c2 = o + c1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c2
	e6 = *(*int32)(unsafe.Add(a, uint32(o)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e6
	gd = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gd | -498216206336
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 16
	m.StepsLeft = b - 1
	e7 = Fn5157(m, o, g+24, 8637704, g+32, g+8, aW)
	a = m.M
	b = m.StepsLeft
	if e7 != 0 {
		goto bu
	}
	c3 = aW
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fd = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	m.G0 = g + 96
	if c3 == 0 {
		goto bs
	}
	goto ah
ae:
	dq = base.I64_extend_i32_u(base.B2i32(do != -523986010112)) | -541165879296
	goto ag
bt:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dm
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dp
	cZ = 2
	if cY == cZ {
		goto bw
	}
	c0 = cZ
bx:
	c4 = c0
	goto w
bw:
	c0 = 3
	goto bx
bu:
	ge = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ge
	c3 = 1
	goto bv
Q:
	a3 = base.I64_extend_i32_u(c8)
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+1260))))
	if fz != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	fB = Fn1164(m, p, c7, a3)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		aa = Z
		goto c
	}
	dr = a3 + 1
	gg = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+136)))
	if uint64(dr) < uint64(gg) {
		a3 = dr
		goto by
	}
	goto R
bz:
	m.StepsLeft = b - 1
	fA = Fn5615(m, p)
	a = m.M
	b = m.StepsLeft
	if fA == 0 {
		aa = Z
		goto c
	}
	goto bA
S:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = da
	goto T
}
func Fn1456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, dz, b, dA, aB, dB, aC, dC, aD, aE, dD, aF, dE, U, dF, V int32
	var dG, aG, aH, aI, dH, h, dI, n, aJ, W, dJ, dK, dL, dM, aK, aL int32
	var dN, dO, dP, dQ, dR, dS, F, dT, aM, aN, dU, dV, aO, aP, aQ, X int32
	var dW, aR, dX, aS, dY, dZ, d0, d1, aT, d2, d3, aU, d4, aV, d5, Y int32
	var aW, aX, d6, i, aY, G, u, d7, d8, d9, aZ, ea, a0, a1, a2, a3 int32
	var eb, a4, ec, ed, ee, Z, a5, a6, H, aa, f, a7, ef, eg, eh, ei int32
	var a8, ej, ab, ek, el, em, en, eo, ep, eq, a9, er, ac, ba, bb, k int32
	var bc, bd, be, e, ad, I, es, et, eu, ev, bf, ae, ew, ex, ey, bg int32
	var ez, eA, af, eB, bh, bi, bj, bk, eC, eD, ag, eE, bl, bm, bn, bo int32
	var eF, eG, ah, eH, bp, bq, br, ai, eI, bs, bt, bu, bv, eJ, eK, J int32
	var eL, bw, bx, by, eM, bz, bA, bB, bC, eN, eO, aj, eP, bD, bE, bF int32
	var K, eQ, bG, bH, bI, eR, bJ, bK, bL, bM, eS, eT, x, eU, bN, bO int32
	var bP, eV, bQ, bR, bS, eW, bT, bU, bV, bW, eX, eY, o, bX, ak, eZ int32
	var e0, e1, e2, bY, bZ, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, b0, b1, y, al, fg, p, fh, L, b2, fi, fj, fk, b3, fl int32
	var b4, fm, b5, fn, b6, b7, b8, b9, fo, fp, ca, cb, cc, am, fq, fr int32
	var fs, cd, ft, ce, fu, fv, fw, fx, fy, cf, fz, fA, fB, q, fC, an int32
	var fD, fE, fF, fG, cg, ch, fH, fI, fJ, fK, fL, fM, fN, N, ci, fO int32
	var fP, cj, ck, fQ, cl, O, cm, cn, z, fR, d, fS, fT, co, fU, cp int32
	var fV, fW, fX, cq, fY, fZ, cr, cs, ct, cu, cv, l, cw, P, ao, Q int32
	var f0, f1, cx, f2, f3, cy, ap, f4, f5, f6, f7, cz, cA, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, cB, cC, A, aq, gj, r, gk, R int32
	var cD, gl, gm, gn, cE, gp, cF, gq, cG, gr, cH, cI, cJ, cK, gs, gt int32
	var cL, cM, cN, ar, gu, gv, gw, cO, gx, cP, gy, gz, gA, gB, gC, cQ int32
	var gD, gE, gF, s, as, gG, gH, gI, gJ, cR, cS, gK, gL, gM, gN, gO int32
	var gP, gQ, cT, gR, S, gS, T, cU, gT, gU, cV, cW, gV, gW, cX, gX int32
	var gY, cY, B, cZ, gZ, g0, c0, g1, g, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, c1, ha, c2, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var j, hn, ho, at, hp, hq, C, hr, hs, c3, c4, D, ht, hu, au, hv int32
	var hw, hx, hy, av, hz, hA, c5, c6, hB, hC, hD, c7, c8, c9, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, v, hN, hO, da, hP int32
	var db, aw, hQ, dc, hR, hS, dd, de, df, dg, dh, di, ax, dj, dk, dl int64
	var ay, dm, dn, do, dp, az, hT, t, w, hU, dq, dr, ds, dt, du, dv int64
	var hV, hW, aA, dw, dx, dy, hX int64
	E = 0
	dz = m.G0
	b = dz - 304
	m.G0 = b
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aB
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aC = base.B2i32(uint32(dB) <= uint32(aB))
	if aC == E {
		goto C
	}
D:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aD != 0 {
		goto E
	}
F:
	U = 1
p:
	if aC == 0 {
		goto G
	}
H:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1304)))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+1304)) = uint8(aG)
	aH = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, aH, aG)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(aI < 2)|base.B2i32(aI == 3) == 0 {
		goto I
	}
J:
	*(*uint8)(unsafe.Add(a, uint32(V)+1304)) = uint8(dG)
	da = aH
K:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hP - 1
	m.G0 = b + 304
	m.StepsLeft = c
	return da
q:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 232 | 4
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 25361356
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = db
	aw = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	h = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dH
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	n = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hQ | -498216206336
	aJ = b + 72
	W = b + 248
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aK = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if aK != 0 {
		goto L
	}
M:
	m.StepsLeft = c - 1
	dN = Fn6978(m, l0, l1, aJ, l2, W)
	a = m.M
	c = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	if dN != 0 {
		goto r
	}
a:
	v = 0
i:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	da = v
	goto K
C:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(dC) < uint32(b) {
		goto q
	}
	goto D
E:
	aE = 2
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(dD)+568))
	if aF == 0 {
		U = aE
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aD)+296))
	if dE != aF {
		U = aE
		goto p
	}
	goto F
G:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+92+U<<2)))
	if uint32(dF) < uint32(b) {
		goto q
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto J
r:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if F != 0 {
		goto N
	}
O:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	aW = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aX = b - -64
	d6 = m.G0
	i = d6 - 16
	m.G0 = i
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	if aY == aW {
		goto P
	}
	G = aY
Q:
	switch G - 2 {
	case 0:
		u = Y
		goto e
	default:
	case 3:
		goto R
	case 7:
		goto S
	case 11:
		goto T
	case 15:
		goto U
	case 19:
		goto V
	case 23:
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = c - 1
	dQ = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, aJ, l2, W)
	a = m.M
	c = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	if dQ == 0 {
		goto a
	}
	goto r
L:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL != 0 {
		goto X
	}
	goto M
s:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if dh&-4294967296 != -498216206336 {
		goto m
	}
	H = b + 260
	aa = base.I32_wrap_i64(dh)
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aa
	f = b + 264
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ef = *(*int32)(unsafe.Add(a, uint32(a7)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if eg != 25358736 {
		goto Y
	}
	ab = aa
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(ab)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em == 25358736 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	m.StepsLeft = c - 1
	ep = Fn1138(m, l0, f, b - -64)
	a = m.M
	c = m.StepsLeft
	if ep == 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if 4294967296 <= uint64(di) {
		goto ab
	}
	ac = base.I32_wrap_i64(di)
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b - -64 | 4
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25361376
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ax = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(bb)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	if ac != 0 {
		goto ad
	}
	cj = ba
	ck = h
ae:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj
m:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	cZ = B & 7
	if cZ == 0 {
		C = B
		goto t
	}
	if B&1 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	c0 = 4
	if cZ != c0 {
		goto ag
	}
	dp = base.I64_extend_i32_u(B^c0) | -485331304448
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dp
	g1 = m.G0
	g = g1 - 16
	m.G0 = g
	az = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if az&-4294967296 == -498216206336 {
		goto ai
	}
	t = az
aj:
	w = t & -4294967296
	if w != -541165879296 {
		goto ak
	}
	m.StepsLeft = c - 1
	g6 = Fn1778(m, l0, base.I32_wrap_i64(t), 0)
	a = m.M
	c = m.StepsLeft
	j = g6
c:
	m.G0 = g + 16
	if j == 0 {
		goto al
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hn&16 != 0 {
		at = j
		goto u
	}
	m.StepsLeft = c - 1
	ho = Fn5955(m, j, l0)
	a = m.M
	c = m.StepsLeft
	at = ho
u:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	C = at
t:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = C
	if C == 0 {
		goto a
	}
	hU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+256)))
	dq = -498216206336
	dr = hU | dq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dr
	ds = base.I64_extend_i32_u(C) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if dt == 0 {
		goto am
	}
	du = dt | dq
an:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = du
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 84
	dv = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25358608
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	hV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hV
	c4 = 8
	D = b - -64
	ht = *(*int32)(unsafe.Add(a, uint32(D)))
	hW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(ht-16))) = hW
	hu = *(*int32)(unsafe.Add(a, uint32(D)))
	aA = *(*int64)(unsafe.Add(a, uint32(b+c4)))
	*(*int64)(unsafe.Add(a, uint32(hu-c4))) = aA
	if aA&-4294967296 != -498216206336 {
		goto n
	}
	au = base.I32_wrap_i64(aA)
	hv = *(*int32)(unsafe.Add(a, uint32(au)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+6)))
	if hy&2 == 0 {
		goto n
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	if dw&-4294967296 != -498216206336 {
		goto j
	}
	av = base.I32_wrap_i64(dw)
	hz = *(*int32)(unsafe.Add(a, uint32(av)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	c5 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if base.B2i32(c5 != 25515568)&base.B2i32(c5 != 25515592) != 0 {
		goto j
	}
	dx = *(*int64)(unsafe.Add(a, uint32(av+16)))
	if dx&96 != 0 {
		goto j
	}
	c6 = base.I32_wrap_i64(dx)
	if c6&128|base.B2i32(c6&7 == 6) != 0 {
		goto j
	}
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(av+32))))
	if dy == 0 {
		goto j
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dy))+8)))
	if hB&14 == 0 {
		goto n
	}
j:
	hC = *(*int32)(unsafe.Add(a, uint32(D)))
	hD = *(*int32)(unsafe.Add(a, uint32(au+56)))
	c7 = *(*int32)(unsafe.Add(a, uint32(hD)+840))
	if c7 != 0 {
		goto ao
	}
	c8 = au
ap:
	*(*int64)(unsafe.Add(a, uint32(hC-8))) = base.I64_extend_i32_u(c8) | -498216206336
n:
	m.StepsLeft = c - 1
	c9 = Fn5155(m, l0, D, 0, c3)
	a = m.M
	c = m.StepsLeft
	if c9 != 0 {
		goto aq
	}
ar:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	v = c9
	goto i
N:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(dT)
	dc = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aM = F + 24
	hR = *(*int64)(unsafe.Add(a, uint32(aM)))
	if hR == int64(-9223372036854775807-1) {
		goto as
	}
	if dc == int64(-9223372036854775807-1) {
		goto v
	}
	m.StepsLeft = c - 1
	dU = Fn6525(m, l0, aM, W, b+288)
	a = m.M
	c = m.StepsLeft
	if dU == 0 {
		goto a
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	aP = aO
	aQ = dV
	X = aO + 16
at:
	hS = int64(*(*uint32)(unsafe.Add(a, uint32(X)+12)))
	if base.B2i32(aQ&1 == 0)|base.B2i32(hS<<32 == -523986010112) != 0 {
		goto v
	}
	dd = *(*int64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(dd&-4294967296 == -523986010112)|base.B2i32(dd&4294967295 == 0) != 0 {
		goto au
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b - -64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25362088
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 | aR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(l4)))
	aS = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	de = *(*int64)(unsafe.Add(a, uint32(dX+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+1692))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	df = -489626271744
	if de&-4294967296 == -523986010112 {
		goto av
	}
	dg = de&4294967295 | df
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d1)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	aT = Fn5438(m, l0, b+80, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25362088
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS != aU {
		goto ax
	}
ay:
	if aT == 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aV = d4
az:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aV
v:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if d5 != 0 {
		goto s
	}
	goto O
as:
	aN = base.B2i32(dc == int64(-9223372036854775807-1))
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(aN)
	aP = F
	aQ = aN
	X = F + 16
	goto at
au:
	aV = aP
	goto az
av:
	dg = df
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn1062(m, aU)
	a = m.M
	c = m.StepsLeft
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Z
	if Z == 0 {
		v = Y
		goto i
	}
	goto s
e:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+56)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d9+u<<2)+876))
	if aZ != 0 {
		goto aB
	}
	m.StepsLeft = c - 1
	a0 = Fn5434(m, l0, G)
	a = m.M
	c = m.StepsLeft
	a1 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a2
	if a0 == 0 {
		goto aC
	}
	a3 = i + 12
aD:
	eb = *(*int32)(unsafe.Add(a, uint32(aX)))
	a4 = 0
	m.StepsLeft = c - 1
	ec = Fn1633(m, l0, G, base.B2i32(eb != a4), a3, a4)
	a = m.M
	c = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = ec
	a5 = ee
	a6 = ed
aE:
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	m.G0 = i + 16
	goto aA
R:
	u = 1
	goto e
W:
	u = 6
	goto e
V:
	u = 5
	goto e
U:
	u = 4
	goto e
T:
	u = 3
	goto e
S:
	u = 2
	goto e
P:
	G = 2
	goto Q
aC:
	Z = 0
	a5 = a2
	a6 = a1
	goto aE
aB:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 20
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ea
	a3 = i + 12
	goto aD
d:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	goto a
w:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hK
	goto d
x:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358704
	cl = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	O = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fQ
	cm = 8
	cn = 12
	z = 0
	fR = m.G0
	d = fR - 96
	m.G0 = d
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 27
	co = 25361960
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b + cn
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + cn
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = d + cm
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cl
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = fS
	*(*int32)(unsafe.Add(a, uint32(d)+83)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = z
	m.StepsLeft = c - 1
	fV = Fn6680(m, cp, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = co
	fW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	cq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cq != 0 {
		goto aF
	}
aG:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	m.G0 = d + 96
	if fV != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358724
	gX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gY
	cY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cY == O {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, cY)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto i
Y:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if eh&48 != 0 {
		goto x
	}
	m.StepsLeft = c - 1
	ei = Fn5065(m, l0, f, b - -64)
	a = m.M
	c = m.StepsLeft
	if ei == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 == 2 {
		goto aI
	}
	if a8 != 0 {
		goto x
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ab = ej
	goto Z
aI:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 469, 0, 1)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto i
aa:
	en = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(en-4)))
	ac = eo
	goto ac
ab:
	if l0 != 0 {
		goto aJ
	}
aK:
	v = 0
	goto i
aJ:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eq + a9
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = er - a9
	goto aK
ad:
	k = b + 80
	bc = b + 8
	bd = b + 16
	be = b + 296
	e = 0
	ad = 1
	I = E
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	es = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if es != 0 {
		goto aM
	}
aN:
	if 0 <= e {
		goto aO
	}
	if uint32(e) <= 999999 {
		goto aP
	}
	if uint32(e) <= 99999999 {
		goto aQ
	}
	aj = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto aR
	}
	x = 1
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(x)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eU)
	bN = e - aj*100000000
	bO = 1000000
	bP = base.I32_div_u_s(bN, bO)
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<(uint(x)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eV)
	bQ = bN - bP*bO
	bR = 10000
	bS = base.I32_div_u_s(bQ, bR)
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<(uint(x)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eW)
	bT = bQ - bS*bR
	bU = 65535
	bV = 100
	bW = base.I32_div_u_s(bT&bU, bV)
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<(uint(x)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(eX)
	eY = int32(*(*uint16)(unsafe.Add(a, uint32((bT-bW*bV)&bU<<(uint(x)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(eY)
	o = b + 10
b:
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 0
	m.StepsLeft = c - 1
	bX = Fn6707(m, l0, b, o-b, b+288)
	a = m.M
	c = m.StepsLeft
	if bX == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ak != 0 {
		goto aT
	}
aU:
	m.StepsLeft = c - 1
	fb = Fn1456(m, l0, b+264, k, l3, b+96, b+88)
	a = m.M
	c = m.StepsLeft
	if fb == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -1
	dk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dk&-4294967296 == -523986010112 {
		goto aV
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b | 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fC
	an = I&-1024 | 127
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(an)
	fD = *(*int32)(unsafe.Add(a, uint32(b)+264))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cg = *(*int32)(unsafe.Add(a, uint32(fG)+20))
	if cg != 0 {
		goto aW
	}
aX:
	m.StepsLeft = c - 1
	fH = Fn7000(m, l0, f, k, bd, b+288)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358768
	fI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if fH != 0 {
		N = an
		goto k
	}
	goto d
aY:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cj = fO
	ck = fP
	goto ae
aM:
	m.StepsLeft = c - 1
	et = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if et == 0 {
		goto d
	}
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	goto aS
aP:
	if uint32(e) <= 9999 {
		goto aZ
	}
	af = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto a0
	}
	ag = 1
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(ag)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eE)
	bl = e - af*10000
	bm = 65535
	bn = 100
	bo = base.I32_div_u_s(bl&bm, bn)
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<(uint(ag)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eF)
	eG = int32(*(*uint16)(unsafe.Add(a, uint32((bl-bo*bn)&bm<<(uint(ag)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eG)
	o = b + 6
	goto b
aZ:
	if uint32(e) <= 99 {
		goto a1
	}
	bf = e & 65535
	ae = base.I32_div_u_s(bf, int32(100))
	if uint32(e) <= 999 {
		goto a2
	}
	bg = 1
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<(uint(bg)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ez)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32((e-ae*100)&65535<<(uint(bg)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eA)
	o = b + 4
	goto b
a1:
	if !(uint32(e) <= 9) {
		ev = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ev)
		o = b + 2
		goto b
	}
	eu = e | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eu)
	o = b + 1
	goto b
a2:
	ew = ae | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ew)
	ex = base.I32_rem_u_s(bf, int32(100))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ex<<1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ey)
	o = b + 3
	goto b
a0:
	eB = af | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eB)
	bh = base.I32_rem_u_s(e, int32(10000))
	bi = 100
	bj = base.I32_div_u_s(bh, bi)
	bk = 1
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<(uint(bk)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(eC)
	eD = int32(*(*uint16)(unsafe.Add(a, uint32((bh-bj*bi)&65535<<(uint(bk)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(eD)
	o = b + 5
	goto b
aQ:
	ah = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		J = 1
		eL = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<(uint(J)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eL)
		bw = e - ah*1000000
		bx = 10000
		by = base.I32_div_u_s(bw, bx)
		eM = int32(*(*uint16)(unsafe.Add(a, uint32(by<<(uint(J)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eM)
		bz = bw - by*bx
		bA = 65535
		bB = 100
		bC = base.I32_div_u_s(bz&bA, bB)
		eN = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<(uint(J)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eN)
		eO = int32(*(*uint16)(unsafe.Add(a, uint32((bz-bC*bB)&bA<<(uint(J)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(eO)
		o = b + 8
		goto b
	}
	eH = ah + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eH)
	bp = base.I32_rem_u_s(e, int32(1000000))
	bq = 10000
	br = base.I32_div_u_s(bp, bq)
	ai = 1
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(br<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(eI)
	bs = bp - br*bq
	bt = 65535
	bu = 100
	bv = base.I32_div_u_s(bs&bt, bu)
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(eJ)
	eK = int32(*(*uint16)(unsafe.Add(a, uint32((bs-bv*bu)&bt<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(eK)
	o = b + 7
	goto b
aR:
	eP = aj | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eP)
	bD = base.I32_rem_u_s(e, int32(100000000))
	bE = 1000000
	bF = base.I32_div_u_s(bD, bE)
	K = 1
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<(uint(K)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(eQ)
	bG = bD - bF*bE
	bH = 10000
	bI = base.I32_div_u_s(bG, bH)
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<(uint(K)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(eR)
	bJ = bG - bI*bH
	bK = 65535
	bL = 100
	bM = base.I32_div_u_s(bJ&bK, bL)
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<(uint(K)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(eS)
	eT = int32(*(*uint16)(unsafe.Add(a, uint32((bJ-bM*bL)&bK<<(uint(K)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(eT)
	o = b + 9
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -523986010112
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(ak) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 288
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bY = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if bY != 0 {
		goto a3
	}
a4:
	m.StepsLeft = c - 1
	e3 = Fn6978(m, l0, H, bc, k, be)
	a = m.M
	c = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(b)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	if e3 == 0 {
		goto w
	}
a5:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if dj&-17179869184 != -532575944704 {
		goto a6
	}
a7:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	goto aU
a8:
	m.StepsLeft = c - 1
	e6 = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, H, bc, k, be)
	a = m.M
	c = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(b)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	if e6 == 0 {
		goto w
	}
	goto a5
a3:
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if bZ != 0 {
		goto a8
	}
	goto a4
a6:
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(dj)
	goto a7
k:
	ci = e + 1
	if ac != ci {
		e = ci
		ad = ad + 2
		I = N
		goto aL
	}
	goto aY
a9:
	m.StepsLeft = c - 1
	fN = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, k, b+288)
	a = m.M
	c = m.StepsLeft
	if fN == 0 {
		goto d
	}
	N = I
	goto k
aV:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ff)+20))
	if b0 != 0 {
		goto ba
	}
bb:
	y = b + 288
	al = 0
	fg = m.G0
	p = fg - 16
	m.G0 = p
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(al)
	m.StepsLeft = c - 1
	fh = Fn6997(m, l0, f, k, p+8)
	a = m.M
	c = m.StepsLeft
	if fh == al {
		q = al
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if b2 == 0 {
		goto bc
	}
	b5 = 1
	dl = *(*int64)(unsafe.Add(a, uint32(p)+8))
	switch base.I32_wrap_i64(int64(uint64(dl)>>32))&255 - 3 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	am = base.I32_wrap_i64(dl)
y:
	if am&1 == 0 {
		goto bf
	}
	if b2 == 4 {
		goto bg
	}
	fq = *(*int32)(unsafe.Add(a, uint32(L)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cd = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	if cd != 0 {
		goto bh
	}
	ce = 0
bi:
	m.StepsLeft = c - 1
	fu = Fn7018(m, l0, ce, f, k, y)
	a = m.M
	c = m.StepsLeft
	if fu == 0 {
		q = 0
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(y)))
	if fv != 0 {
		q = 1
		goto f
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if fw == 3 {
		goto bj
	}
	cf = 0
	m.StepsLeft = c - 1
	fz = Fn5900(m, l0, f, k)
	a = m.M
	c = m.StepsLeft
	if fz == cf {
		q = cf
		goto f
	}
bk:
	fA = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	fB = Fn6704(m, l0, f, fA)
	a = m.M
	c = m.StepsLeft
	q = fB
f:
	m.G0 = p + 16
	if q != 0 {
		N = I
		goto k
	}
	goto d
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	if b1 != 0 {
		goto a9
	}
	goto bb
bc:
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b3 = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	if b3 != 0 {
		goto bl
	}
	b4 = 0
bm:
	m.StepsLeft = c - 1
	fm = Fn7018(m, l0, b4, f, k, y)
	a = m.M
	c = m.StepsLeft
	q = fm
	goto f
bl:
	fl = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = fl
	goto bm
be:
	b9 = 7
	fo = *(*int32)(unsafe.Add(a, uint32(L)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ca = *(*int32)(unsafe.Add(a, uint32(fp)))
	if uint32(ca) < 25494368 {
		goto bn
	}
	cb = b9
bo:
	if uint32(ca) < 25494080 {
		goto bp
	}
	cc = cb
bq:
	am = cc
	goto y
bd:
	fn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(fn-16)))
	if b6&32 != 0 {
		goto br
	}
	b7 = 7
bs:
	if b6&64 != 0 {
		goto bt
	}
	b8 = b7
bu:
	am = b8
	goto y
br:
	b7 = 6
	goto bs
bt:
	b8 = 2
	goto bu
bn:
	cb = 2
	goto bo
bp:
	cc = b9
	goto bq
bf:
	*(*int32)(unsafe.Add(a, uint32(y))) = 10
	q = b5
	goto f
bg:
	*(*int32)(unsafe.Add(a, uint32(y))) = 10
	q = b5
	goto f
bh:
	ft = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = ft
	goto bi
bj:
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	fy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = c - 1
	Fn1165(m, fx, fy)
	a = m.M
	c = m.StepsLeft
	goto bk
bv:
	m.StepsLeft = c - 1
	fK = m.T0[ch].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, k, bd, b+288)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358768
	fL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	if fK == 0 {
		goto d
	}
	N = an
	goto k
aW:
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch != 0 {
		goto bv
	}
	goto aX
aF:
	m.StepsLeft = c - 1
	Fn1062(m, cq)
	a = m.M
	c = m.StepsLeft
	goto aG
aH:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b - -64 | 4
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25361376
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ay = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(cs)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ct != 0 {
		goto bw
	}
	cV = cr
	cW = h
bx:
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358724
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gW
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cX == O {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, cX)
	a = m.M
	c = m.StepsLeft
	goto m
bw:
	cu = b + 112
	cv = b + 104
	l = b + 80
	cw = b + 296
	P = 0
	ao = E
	Q = E
by:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if f0 != 0 {
		goto bz
	}
bA:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cx) <= uint32(P) {
		goto bB
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+ao)))
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f3
	ap = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ap == cy {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = n
	f4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 288
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(ap) | -498216206336
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cz = *(*int32)(unsafe.Add(a, uint32(f7)+20))
	if cz != 0 {
		goto bC
	}
bD:
	m.StepsLeft = c - 1
	f8 = Fn6978(m, l0, H, cw, l, cv)
	a = m.M
	c = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	if f8 != 0 {
		goto z
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25361376
	gN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gO
	*(*int32)(unsafe.Add(a, uint32(b))) = 25358724
	gP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gQ
	cT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cT == O {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, cT)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto i
bE:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cV = gT
	cW = gU
	goto bx
l:
	cU = P + 1
	if ct != cU {
		P = cU
		ao = ao + 4
		Q = T
		goto by
	}
	goto bE
bB:
	gR = m.G0
	S = gR - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	m.StepsLeft = c - 1
	gS = Fn10873(m, 8584077, S)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = gS
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.StepsLeft = c - 1
	f1 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if f1 == 0 {
		goto g
	}
	goto bA
o:
	m.StepsLeft = c - 1
	ge = Fn1456(m, l0, b+264, l, l3, b+96, b+88)
	a = m.M
	c = m.StepsLeft
	if ge == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -1
	dn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dn&-4294967296 == -523986010112 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	as = Q&-1024 | 127
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(as)
	gG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cR = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	if cR != 0 {
		goto bG
	}
bH:
	m.StepsLeft = c - 1
	gK = Fn7000(m, l0, f, l, cu, b+288)
	a = m.M
	c = m.StepsLeft
	if gK != 0 {
		T = as
		goto l
	}
	goto g
z:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if dm&-17179869184 == -532575944704 {
		goto o
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(dm)
	goto o
bI:
	m.StepsLeft = c - 1
	gb = m.T0[cA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, H, cw, l, cv)
	a = m.M
	c = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(b)+288))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	if gb == 0 {
		goto g
	}
	goto z
bC:
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	if cA != 0 {
		goto bI
	}
	goto bD
bJ:
	m.StepsLeft = c - 1
	gM = m.T0[cC].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, l, b+288)
	a = m.M
	c = m.StepsLeft
	if gM != 0 {
		T = Q
		goto l
	}
	goto g
bF:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+264))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	cB = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	if cB != 0 {
		goto bK
	}
bL:
	A = b + 288
	aq = 0
	gj = m.G0
	r = gj - 16
	m.G0 = r
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(aq)
	m.StepsLeft = c - 1
	gk = Fn6997(m, l0, f, l, r+8)
	a = m.M
	c = m.StepsLeft
	if gk == aq {
		s = aq
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if cD == 0 {
		goto bM
	}
	cG = 1
	do = *(*int64)(unsafe.Add(a, uint32(r)+8))
	switch base.I32_wrap_i64(int64(uint64(do)>>32))&255 - 3 {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
	}
	ar = base.I32_wrap_i64(do)
A:
	if ar&1 == 0 {
		goto bP
	}
	if cD == 4 {
		goto bQ
	}
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cO = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	if cO != 0 {
		goto bR
	}
	cP = 0
bS:
	m.StepsLeft = c - 1
	gy = Fn7018(m, l0, cP, f, l, A)
	a = m.M
	c = m.StepsLeft
	if gy == 0 {
		s = 0
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	if gz != 0 {
		s = 1
		goto h
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if gA == 3 {
		goto bT
	}
	cQ = 0
	m.StepsLeft = c - 1
	gD = Fn5900(m, l0, f, l)
	a = m.M
	c = m.StepsLeft
	if gD == cQ {
		s = cQ
		goto h
	}
bU:
	gE = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	gF = Fn6704(m, l0, f, gE)
	a = m.M
	c = m.StepsLeft
	s = gF
h:
	m.G0 = r + 16
	if s != 0 {
		T = Q
		goto l
	}
	goto g
bK:
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+24))
	if cC != 0 {
		goto bJ
	}
	goto bL
bM:
	gl = *(*int32)(unsafe.Add(a, uint32(R)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	cE = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	if cE != 0 {
		goto bV
	}
	cF = 0
bW:
	m.StepsLeft = c - 1
	gq = Fn7018(m, l0, cF, f, l, A)
	a = m.M
	c = m.StepsLeft
	s = gq
	goto h
bV:
	gp = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = gp
	goto bW
bO:
	cK = 7
	gs = *(*int32)(unsafe.Add(a, uint32(R)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	cL = *(*int32)(unsafe.Add(a, uint32(gt)))
	if uint32(cL) < 25494368 {
		goto bX
	}
	cM = cK
bY:
	if uint32(cL) < 25494080 {
		goto bZ
	}
	cN = cM
b0:
	ar = cN
	goto A
bN:
	gr = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(gr-16)))
	if cH&32 != 0 {
		goto b1
	}
	cI = 7
b2:
	if cH&64 != 0 {
		goto b3
	}
	cJ = cI
b4:
	ar = cJ
	goto A
b1:
	cI = 6
	goto b2
b3:
	cJ = 2
	goto b4
bX:
	cM = 2
	goto bY
bZ:
	cN = cK
	goto b0
bP:
	*(*int32)(unsafe.Add(a, uint32(A))) = 10
	s = cG
	goto h
bQ:
	*(*int32)(unsafe.Add(a, uint32(A))) = 10
	s = cG
	goto h
bR:
	gx = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = gx
	goto bS
bT:
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	gC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = c - 1
	Fn1165(m, gB, gC)
	a = m.M
	c = m.StepsLeft
	goto bU
b5:
	m.StepsLeft = c - 1
	gL = m.T0[cS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, l, cu, b+288)
	a = m.M
	c = m.StepsLeft
	if gL == 0 {
		goto g
	}
	T = as
	goto l
bG:
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if cS != 0 {
		goto b5
	}
	goto bH
af:
	m.StepsLeft = c - 1
	gZ = Fn1778(m, l0, int32(uint32(B)>>1), 0)
	a = m.M
	c = m.StepsLeft
	C = gZ
	goto t
ag:
	dp = -523986010112
	goto ah
b6:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[1])))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+1300))
	j = hm
	goto c
b7:
	hi = *(*int32)(unsafe.Add(a, uint32(g)))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	j = 0
	goto c
ai:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g2
	m.StepsLeft = c - 1
	g3 = Fn6869(m, l0, 3, g+8)
	a = m.M
	c = m.StepsLeft
	if g3 == 0 {
		goto b7
	}
	hT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(g)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g5
	t = hT
	goto aj
b8:
	if uint64(t) <= 18446743528248705023 {
		goto b9
	}
	if w <= -493921239041 {
		goto ca
	}
	if w != -493921239040 {
		goto cb
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(t)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hb
	m.StepsLeft = c - 1
	hc = Fn5390(m, l0, g+8, 10)
	a = m.M
	c = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	he = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	j = hc
	goto c
ak:
	if w != -489626271744 {
		goto b8
	}
	j = base.I32_wrap_i64(t)
	goto c
b9:
	m.StepsLeft = c - 1
	g7 = Fn1790(m, l0, base.F64_reinterpret_i64(t), 10)
	a = m.M
	c = m.StepsLeft
	j = g7
	goto c
B:
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[1])))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+2112))
	j = hh
	goto c
ca:
	if w == -532575944704 {
		goto b6
	}
	if w != -515396075520 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[1])))
	if base.I32_wrap_i64(t) != 0 {
		goto cc
	}
	c1 = 544
cd:
	ha = *(*int32)(unsafe.Add(a, uint32(g9+c1)))
	j = ha
	goto c
cc:
	c1 = 1876
	goto cd
cb:
	if w != -485331304448 {
		goto B
	}
	c2 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, c2)
	a = m.M
	c = m.StepsLeft
	j = c2
	goto c
al:
	at = 0
	goto u
am:
	du = -532575944704
	goto an
ao:
	c8 = c7
	goto ap
aq:
	hE = *(*int32)(unsafe.Add(a, uint32(D)))
	hX = *(*int64)(unsafe.Add(a, uint32(hE-16)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hX
	goto ar
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var lE, c, lF, dD, lG, dE, dF, D, bM, lH, lI, e, dG, lJ, s, aP int32
	var bN, dH, aQ, ab, dI, dJ, bO, bP, dK, dL, dM, dN, bQ, bR, dO, dP int32
	var aR, lK, dQ, lL, lM, dR, dS, ac, dT, k, dU, lN, dV, aS, dW, lO int32
	var bS, dX, lP, dY, dZ, d0, lQ, bT, d1, lR, d2, d3, lS, lT, lU, lV int32
	var lW, d4, bU, aT, f, lX, lY, lZ, ad, d5, bV, d6, aU, d7, d8, d9 int32
	var ea, bW, eb, ec, ed, l4, ee, ef, eg, eh, ei, bX, bY, bZ, ej, l5 int32
	var ek, el, em, b0, b1, en, l6, l7, eo, ep, l8, l9, aV, ma, l, eq int32
	var mb, er, aW, es, mc, b2, et, md, eu, ev, ew, me, b3, ex, mf, ey int32
	var ez, mg, mh, mi, mj, mk, ml, eA, b4, eB, mm, eC, eD, mn, mo, b5 int32
	var mp, mq, ae, mr, eE, b6, af, eF, E, eG, eH, eI, b7, eJ, eK, eL int32
	var ms, mt, eM, eN, b8, eO, eP, eQ, eR, eS, mu, eT, aX, F, eU, eV int32
	var mv, b9, ca, aY, eW, eX, mw, mx, eY, eZ, e0, e1, e2, cb, my, ag int32
	var mz, cc, e3, e4, e5, ah, e6, G, e7, t, H, mA, mB, mC, mD, mE int32
	var cd, e8, mF, ce, e9, cf, cg, fa, mG, mH, fb, fc, fd, fe, mI, mJ int32
	var mK, I, mL, mM, ff, J, mN, fg, fh, mO, fi, fj, mP, fk, fl, fm int32
	var fn, u, aZ, mQ, mR, mS, mT, mU, fo, fp, ch, fq, mV, fr, fs, mW int32
	var mX, ci, mY, mZ, ai, m0, ft, cj, aj, fu, K, fv, fw, fx, ck, fy int32
	var fz, fA, m1, m2, fB, fC, cl, fD, fE, fF, fG, fH, m3, fI, a0, L int32
	var fJ, fK, m4, cm, cn, a1, fL, fM, m5, m6, fN, fO, fP, fQ, fR, co int32
	var m7, ak, cp, fS, fT, m8, m9, fU, na, fV, nb, a2, N, al, a3, nc int32
	var cq, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, cr, fW, am, a4, nn int32
	var cs, no, np, nq, nr, ns, nt, nu, nv, nw, nx, an, a5, ny, ct, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, v, p, q, nJ, cu, nK, nL int32
	var nM, nN, nO, nP, nQ, nR, nS, nT, nU, cv, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, n4, fX, r, n5, fY, cw, fZ, n6, f0, f1, n7, n8, cx int32
	var n9, oa, ao, ob, f2, cy, ap, f3, O, f4, f5, f6, cz, f7, f8, f9 int32
	var oc, od, ga, gb, cA, gc, gd, ge, gf, gg, oe, gh, a6, P, gi, gj int32
	var of, cB, cC, a7, gk, gl, og, oh, gm, gn, gp, gq, gr, cD, oi, aq int32
	var oj, cE, gs, gt, gu, ar, gv, as, gw, w, Q, ok, ol, om, on, oo int32
	var cF, gx, op, cG, gy, cH, cI, gz, oq, or, gA, gB, gC, gD, os, ot int32
	var ou, gE, R, gF, ov, ow, gG, cJ, a8, S, ox, gH, gI, oy, gJ, gK int32
	var oz, gL, gM, gN, cK, a9, ba, gO, oA, oB, oC, oD, oE, gP, gQ, cL int32
	var gR, oF, gS, gT, oG, oH, cM, oI, oJ, at, oK, gU, cN, au, gV, T int32
	var gW, gX, gY, cO, gZ, g0, g1, oL, oM, g2, g3, cP, g4, g5, g6, g7 int32
	var g8, oN, g9, bb, U, ha, hb, oO, cQ, cR, bc, hc, hd, oP, oQ, he int32
	var hf, hg, hh, hi, cS, oR, av, cT, hj, hk, oS, oT, hl, oU, hm, oV int32
	var bd, cU, hn, g, oW, oX, oY, aw, ho, cV, hp, be, hq, hr, hs, ht int32
	var cW, hu, hv, hw, oZ, hx, hy, hz, hA, hB, cX, cY, cZ, hC, o0, hD int32
	var hE, hF, c0, c1, hG, o1, o2, hH, hI, o3, o4, bf, o5, n, hJ, o6 int32
	var hK, bg, hL, o7, c2, hM, o8, hN, hO, hP, o9, c3, hQ, pa, hR, hS int32
	var pb, pc, pd, pe, pf, c4, hT, ax, bh, pg, c5, ph, pi, pj, pk, pl int32
	var pm, pn, po, pp, pq, h, pr, ps, pt, ay, hU, c6, hV, bi, hW, hX int32
	var hY, hZ, c7, h0, h1, h2, pu, h3, h4, h5, h6, h7, c8, c9, da, h8 int32
	var pv, h9, ia, ib, db, dc, ic, pw, px, id, ie, py, pz, bj, pA, az int32
	var pB, V, aA, bk, pC, dd, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM int32
	var de, pN, aB, pO, pP, df, aC, bl, ig, dg, pQ, pR, pS, pT, pU, pV int32
	var pW, pX, pY, pZ, ih, i, p0, p1, p2, aD, ii, dh, ij, bm, ik, il int32
	var im, in, di, io, ip, iq, p3, ir, is, it, iu, iv, dj, dk, dl, iw int32
	var p4, ix, iy, iz, dm, dn, iA, p5, p6, iB, iC, p7, p8, bn, p9, aE int32
	var bo, qa, do, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, aF, W, iD int32
	var dp, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, dq, iE, j, qv, qw int32
	var qx, aG, iF, dr, iG, bp, iH, iI, iJ, iK, ds, iL, iM, iN, qy, iO int32
	var iP, iQ, iR, iS, dt, du, dv, iT, qz, iU, iV, iW, dw, dx, iX, qA int32
	var qB, iY, iZ, qC, qD, bq, qE, aH, br, qF, dy, qG, qH, qI, qJ, qK int32
	var qL, qM, qN, qO, qP, bs int32
	var aI, qQ, qR, qS, qT, aJ, aK, bt, qU, i0, bu, d, i1, i2, i3, i4 int64
	var bv, i5, i6, i7, i8, i9, ja, x, bw, jb, bx, jc, jd, je, jf, by int64
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int64
	var jw, jx, X, aL, jy, jz, jA, jB, jC, aM, jD, jE, jF, jG, jH, jI int64
	var bz, jJ, jK, jL, jM, jN, jO, y, bA, jP, bB, jQ, jR, jS, jT, bC int64
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int64
	var ka, kb, kc, kd, ke, kf, qV, dz, kg, kh, z, ki, kj, kk, kl, bD int64
	var km, kn, ko, kp, kq, kr, A, bE, ks, bF, kt, ku, kv, kw, bG, kx int64
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, o, Y, aN, kP, kQ, kR, kS, kT, aO, kU, kV, kW, B, kX, kY int64
	var kZ, k0, bH, k1, k2, k3, k4, k5, k6, C, bI, k7, bJ, k8, k9, la int64
	var lb, bK, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int64
	var lq, lr, ls, lt, lu, lv, lw, lx, qW, qX, bL, dA, qY, Z, dB, aa int64
	var dC, ly, lz, lA, lB, lC, lD int64
	_, _, _, _, _, _, _ = ma, mE, oo, o5, pA, p9, qE
	lE = m.G0
	c = lE - 48
	m.G0 = c
	lF = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if lF == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	ml = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ml != 0 {
		goto au
	}
	I = c + 24
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	mM = *(*int32)(unsafe.Add(a, uint32(I)))
	ff = *(*int32)(unsafe.Add(a, uint32(mM&-1048576)))
	if ff == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	mN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	fh = fg + 144
	if uint32(mN) < uint32(fh) {
		goto av
	}
	fk = fg
	fl = fh
aw:
	*(*int32)(unsafe.Add(a, uint32(J))) = fl
	u = fk
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aL = *(*int64)(unsafe.Add(a, uint32(aZ)+288))
	jy = 26
	jz = *(*int64)(unsafe.Add(a, uint32(aZ)+280))
	jA = 23
	jB = jz<<(uint(jA)%64) ^ jz
	jC = 17
	aM = int64(uint64(aL)>>(uint(jy)%64)) ^ int64(uint64(jB)>>(uint(jC)%64)) ^ aL ^ jB
	*(*int64)(unsafe.Add(a, uint32(aZ)+280)) = aM
	jD = aL ^ aL<<(uint(jA)%64)
	jE = int64(uint64(jD)>>(uint(jC)%64)) ^ int64(uint64(aM)>>(uint(jy)%64)) ^ jD ^ aM
	*(*int64)(unsafe.Add(a, uint32(aZ)+288)) = jE
	*(*int64)(unsafe.Add(a, uint32(u)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+128)) = aM + jE
	*(*int64)(unsafe.Add(a, uint32(u)+120)) = aM + aL
	mQ = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(mQ+16))) = base.I64_extend_i32_u(u + 136)
	mR = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(mR+24))) = base.I64_extend_i32_u(u)
	mS = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(mS+40))) = -541165879291
	mT = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(mT+56))) = -541165879265
	mU = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(mU+80))) = base.I64_extend_i32_u(u + 120)
	fo = 1
ay:
	if fo == 0 {
		goto H
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	jF = *(*int64)(unsafe.Add(a, uint32(fp)))
	jG = *(*int64)(unsafe.Add(a, uint32(fp)+8))
	ch = 0
	jH = int64(uint64(d+498216206336) >> 32)
	if uint64(jH) <= 3 {
		goto az
	}
	fF = -1640531527
	ak = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(d)*fF, int32(5))) * fF
o:
	cp = ak * -1640531527
I:
	fS = l0 + 32
	kc = *(*int64)(unsafe.Add(a, uint32(fS)))
	kd = 1
	ke = 4294967295
	kf = -541165879296
	*(*int64)(unsafe.Add(a, uint32(fS))) = (kc+kd)&ke | kf
	fT = l0 + 48
	qV = *(*int64)(unsafe.Add(a, uint32(fT)))
	*(*int64)(unsafe.Add(a, uint32(fT))) = (qV+kd)&ke | kf
	m8 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m9 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	fU = m8 + int32(uint32(cp)>>(uint(m9)%32))<<2
	na = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = 24
	nb = *(*int32)(unsafe.Add(a, uint32(l0+fV)))
	a2 = nb + base.I32_wrap_i64(kc)*fV
	*(*int32)(unsafe.Add(a, uint32(fU))) = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = na
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(a2))) = d
aA:
	v = 1
f:
	if uint64(d) < 18446743571198377984 {
		goto g
	}
	p = base.I32_wrap_i64(d)
	q = p & -1048576
	nJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if nJ != 0 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)+32))
	nK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cu)+8))))
	if nK == 0 {
		goto y
	}
	nL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(nL)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto y
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	if nM == 1 {
		goto aB
	}
aC:
	nR = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, nR, p, nT)
	a = m.M
	b = m.StepsLeft
	nU = *(*int32)(unsafe.Add(a, uint32(q)))
	if nU != 0 {
		goto g
	}
y:
	cv = *(*int32)(unsafe.Add(a, uint32(q)+32))
	nV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cv)+8))))
	if nV == 0 {
		goto g
	}
	nW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(nW)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto g
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+16)))
	if nX == 1 {
		goto aD
	}
aE:
	n2 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, n2, p, n4)
	a = m.M
	b = m.StepsLeft
g:
	if v != 0 {
		goto J
	}
	bs = 0
z:
	m.G0 = c + 48
	m.StepsLeft = b
	return bs
J:
	bs = 1
	goto z
A:
	n5 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if n5 != 0 {
		goto aF
	}
	gE = 0
	R = c + 4
	gF = 31
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ow = *(*int32)(unsafe.Add(a, uint32(R)))
	gG = *(*int32)(unsafe.Add(a, uint32(ow&-1048576)))
	cJ = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(2)), float64(2.6666666666666665)))
	a8 = (cJ*24 + gF) & -8
	if base.B2i32(gG == gE)|base.B2i32(1024 < uint32(a8)) != 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ox = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(S)))
	gI = gH + a8
	if uint32(ox) < uint32(gI) {
		goto aG
	}
	gL = gH
	gM = gI
aH:
	*(*int32)(unsafe.Add(a, uint32(S))) = gM
	cK = gL
aI:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aN = *(*int64)(unsafe.Add(a, uint32(a9)+288))
	kP = 26
	kQ = *(*int64)(unsafe.Add(a, uint32(a9)+280))
	kR = 23
	kS = kQ<<(uint(kR)%64) ^ kQ
	kT = 17
	aO = int64(uint64(aN)>>(uint(kP)%64)) ^ int64(uint64(kS)>>(uint(kT)%64)) ^ aN ^ kS
	*(*int64)(unsafe.Add(a, uint32(a9)+280)) = aO
	kU = aN ^ aN<<(uint(kR)%64)
	kV = int64(uint64(kU)>>(uint(kT)%64)) ^ int64(uint64(aO)>>(uint(kP)%64)) ^ kU ^ aO
	*(*int64)(unsafe.Add(a, uint32(a9)+288)) = kV
	ba = cK + cJ*24
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = aO + kV
	*(*int64)(unsafe.Add(a, uint32(ba))) = aO + aN
	gO = ba + 16
	base.MemoryFill(m, gO, int32(0), int32(8))
	oA = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(oA+16))) = base.I64_extend_i32_u(gO)
	oB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(oB+24))) = base.I64_extend_i32_u(cK)
	oC = *(*int32)(unsafe.Add(a, uint32(R)))
	kW = -541165879296
	*(*int64)(unsafe.Add(a, uint32(oC+40))) = base.I64_extend_i32_u(cJ) | kW
	oD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(oD+56))) = base.I64_extend_i32_u(gF) | kW
	oE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(oE+80))) = base.I64_extend_i32_u(ba)
	gP = 1
aJ:
	if gP == 0 {
		df = gE
		goto K
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	kX = *(*int64)(unsafe.Add(a, uint32(gQ)))
	kY = *(*int64)(unsafe.Add(a, uint32(gQ)+8))
	cL = 0
	kZ = int64(uint64(B+498216206336) >> 32)
	if uint64(kZ) <= 3 {
		goto aK
	}
	g6 = -1640531527
	av = (base.I32_wrap_i64(int64(uint64(B)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(B)*g6, int32(5))) * g6
p:
	cT = av * -1640531527
L:
	hj = l0 + 32
	lu = *(*int64)(unsafe.Add(a, uint32(hj)))
	lv = 1
	lw = 4294967295
	lx = -541165879296
	*(*int64)(unsafe.Add(a, uint32(hj))) = (lu+lv)&lw | lx
	hk = l0 + 48
	qW = *(*int64)(unsafe.Add(a, uint32(hk)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = (qW+lv)&lw | lx
	oS = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	oT = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	hl = oS + int32(uint32(cT)>>(uint(oT)%32))<<2
	oU = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = 24
	oV = *(*int32)(unsafe.Add(a, uint32(l0+hm)))
	bd = oV + base.I32_wrap_i64(lu)*hm
	*(*int32)(unsafe.Add(a, uint32(hl))) = bd
	qX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(bd))) = qX
	bL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	cU = bd + 8
	if 18446743571198377984 <= uint64(bL) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(cU))) = bL
M:
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = oU
aM:
	df = 1
K:
	ly = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if uint64(ly) < 18446743571198377984 {
		goto a
	}
	aC = base.I32_wrap_i64(ly)
	bl = aC & -1048576
	ig = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ig == 0 {
		goto aN
	}
	i = ig
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if p0 != 1 {
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if r == p1 {
		goto aP
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if p2 == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ii = -2
	dh = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ij = dh * -480352335
	if uint32(ij) <= 1 {
		goto aQ
	}
	bm = ij & ii
aR:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	il = int32(uint32(bm) >> (uint(ik) % 32))
	im = il << 2
	in = aD + im
	di = *(*int32)(unsafe.Add(a, uint32(in)))
	if di == 0 {
		goto a
	}
	io = 32 - ik
	if aD != 0 {
		goto aS
	}
	ip = 0
aT:
	iq = aD + ip<<2
	if bm == di&-2 {
		goto aU
	}
aV:
	ir = -1
	is = int32(int64(ir<<(uint(io)%32)) ^ int64(ir))
	it = is & (il + 1)
	iu = aD + it<<2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	if iv == 0 {
		goto a
	}
	dj = 2
	dk = iv
	dl = it
	iw = iu
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == dk&-2 {
		goto aX
	}
aY:
	ix = (dj + dl) & is
	iy = aD + ix<<2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	if iz != 0 {
		dj = dj + 1
		dk = iz
		dl = ix
		iw = iy
		goto aW
	}
a:
	lA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if uint64(lA) < 18446743571198377984 {
		goto k
	}
	aE = base.I32_wrap_i64(lA)
	bo = aE & -1048576
	qa = *(*int32)(unsafe.Add(a, uint32(bo)))
	if qa != 0 {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	qb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(do)+8))))
	if qb == 0 {
		goto k
	}
	qc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo+int32(uint32(aE)>>6)&16380-192)))))
	if int32(uint32(qc)>>(uint(int32(uint32(aE)>>3))%32))&1 != 0 {
		goto k
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(do)+16)))
	if qd == 1 {
		goto aZ
	}
a0:
	qi = *(*int32)(unsafe.Add(a, uint32(do)+4))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(aE&-4096)+4)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, qi, aE, qk)
	a = m.M
	b = m.StepsLeft
k:
	lB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(lB) < 18446743571198377984 {
		goto b
	}
	aF = base.I32_wrap_i64(lB)
	W = aF & -1048576
	iD = *(*int32)(unsafe.Add(a, uint32(W)))
	if iD == 0 {
		goto a1
	}
	j = iD
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if qv != 1 {
		goto b
	}
	qw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if ac == qw {
		goto a3
	}
	qx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if qx == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iF = -2
	dr = *(*int32)(unsafe.Add(a, uint32(c+24)))
	iG = dr * -480352335
	if uint32(iG) <= 1 {
		goto a4
	}
	bp = iG & iF
a5:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	iI = int32(uint32(bp) >> (uint(iH) % 32))
	iJ = iI << 2
	iK = aG + iJ
	ds = *(*int32)(unsafe.Add(a, uint32(iK)))
	if ds == 0 {
		goto b
	}
	iL = 32 - iH
	if aG != 0 {
		goto a6
	}
	iM = 0
a7:
	iN = aG + iM<<2
	if bp == ds&-2 {
		goto a8
	}
a9:
	iO = -1
	iP = int32(int64(iO<<(uint(iL)%32)) ^ int64(iO))
	iQ = iP & (iI + 1)
	iR = aG + iQ<<2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if iS == 0 {
		goto b
	}
	dt = 2
	du = iS
	dv = iQ
	iT = iR
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == du&-2 {
		goto bb
	}
bc:
	iU = (dt + dv) & iP
	iV = aG + iU<<2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	if iW != 0 {
		dt = dt + 1
		du = iW
		dv = iU
		iT = iV
		goto ba
	}
b:
	lD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(lD) < 18446743571198377984 {
		goto l
	}
	aH = base.I32_wrap_i64(lD)
	br = aH & -1048576
	qF = *(*int32)(unsafe.Add(a, uint32(br)))
	if qF != 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(br)+32))
	qG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dy)+8))))
	if qG == 0 {
		goto l
	}
	qH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(br+int32(uint32(aH)>>6)&16380-192)))))
	if int32(uint32(qH)>>(uint(int32(uint32(aH)>>3))%32))&1 != 0 {
		goto l
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+16)))
	if qI == 1 {
		goto bd
	}
N:
	qN = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(aH&-4096)+4)))
	qP = *(*int32)(unsafe.Add(a, uint32(qO<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, qN, aH, qP)
	a = m.M
	b = m.StepsLeft
l:
	if df != 0 {
		goto J
	}
	bs = 0
	goto z
O:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kh
	r = fX
	goto A
h:
	*(*int64)(unsafe.Add(a, uint32(G))) = d
	kg = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if uint64(kg) < 18446743571198377984 {
		goto m
	}
	an = base.I32_wrap_i64(kg)
	a5 = an & -1048576
	ny = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ny != 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	nz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)+8))))
	if nz == 0 {
		goto m
	}
	nA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5+int32(uint32(an)>>6)&16380-192)))))
	if int32(uint32(nA)>>(uint(int32(uint32(an)>>3))%32))&1 != 0 {
		goto m
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	if nB == 1 {
		goto be
	}
bf:
	nG = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(an&-4096)+4)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, nG, an, nI)
	a = m.M
	b = m.StepsLeft
m:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bu
	goto aA
P:
	a4 = am & -1048576
	nn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if nn != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	no = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cs)+8))))
	if no == 0 {
		goto h
	}
	np = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4+int32(uint32(am)>>6)&16380-192)))))
	if int32(uint32(np)>>(uint(int32(uint32(am)>>3))%32))&1 != 0 {
		goto h
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+16)))
	if nq == 1 {
		goto bg
	}
bh:
	nv = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(am&-4096)+4)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, nv, fW, nx)
	a = m.M
	b = m.StepsLeft
	goto h
Q:
	fW = cr
	am = cr
	goto P
R:
	if uint64(dz) < 18446743571198377984 {
		goto h
	}
	cr = base.I32_wrap_i64(dz)
	goto Q
H:
	N = 0
	if uint64(bu) < 18446743571198377984 {
		v = N
		goto f
	}
	al = base.I32_wrap_i64(bu)
	a3 = al & -1048576
	nc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if nc != 0 {
		v = N
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	nd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cq)+8))))
	if nd == 0 {
		v = N
		goto f
	}
	ne = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3+int32(uint32(al)>>6)&16380-192)))))
	if int32(uint32(ne)>>(uint(int32(uint32(al)>>3))%32))&1 != 0 {
		v = N
		goto f
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+16)))
	if nf == 1 {
		goto bi
	}
bj:
	nk = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(al&-4096)+4)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, nk, al, nm)
	a = m.M
	b = m.StepsLeft
	v = N
	goto f
S:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	bs = 0
	goto z
at:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	if aI&-8589934592 != -498216206336 {
		aJ = aI
		goto T
	}
	dD = base.I32_wrap_i64(aI) & -1048576
	lG = *(*int32)(unsafe.Add(a, uint32(dD)))
	if lG == 0 {
		aJ = aI
		goto T
	}
	dE = l0 + 88
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF == 0 {
		goto bk
	}
	e = dF
bl:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dG == lJ {
		goto bm
	}
	dQ = dG
bn:
	lL = *(*int32)(unsafe.Add(a, uint32(e)))
	qS = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(lL+dQ<<3))) = qS
	lM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = lM + dR
	dS = dR
bo:
	if dS == 0 {
		goto S
	}
	qT = *(*int64)(unsafe.Add(a, uint32(l2)))
	aJ = qT
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	ac = c + 16
	if uint64(aK) <= 18446743571198377983 {
		goto bp
	}
	dT = base.I32_wrap_i64(aK) & -1048576
	k = *(*int32)(unsafe.Add(a, uint32(dT)))
	if k == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	dU = c + 24
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if lN != 1 {
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+256))
	dW = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if dW != 0 {
		goto br
	}
bs:
	d0 = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if d0 != 0 {
		goto bt
	}
bu:
	lS = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if lS != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	lU = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(lV) < uint32(lW) {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 19)
	a = m.M
	b = m.StepsLeft
q:
	bt = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	qU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qU
	d4 = c + 32
	if uint64(bt) < 18446743571198377984 {
		fX = d4
		kh = bt
		goto O
	}
	bU = base.I32_wrap_i64(bt) & -1048576
	aT = d4
	i0 = bt
bx:
	f = *(*int32)(unsafe.Add(a, uint32(bU)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if lX != 1 {
		goto d
	}
	lY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ac == lY {
		goto by
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if lZ == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d5 = -2
	bV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	d6 = bV * -480352335
	if uint32(d6) <= 1 {
		goto bz
	}
	aU = d6 & d5
bA:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d8 = int32(uint32(aU) >> (uint(d7) % 32))
	d9 = d8 << 2
	ea = ad + d9
	bW = *(*int32)(unsafe.Add(a, uint32(ea)))
	if bW == 0 {
		goto d
	}
	eb = 32 - d7
	if ad != 0 {
		goto bB
	}
	ec = 0
bC:
	ed = ad + ec<<2
	if aU == bW&-2 {
		goto bD
	}
bE:
	ee = -1
	ef = int32(int64(ee<<(uint(eb)%32)) ^ int64(ee))
	eg = ef & (d8 + 1)
	eh = ad + eg<<2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ei == 0 {
		goto d
	}
	bX = 2
	bY = ei
	bZ = eg
	ej = eh
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == bY&-2 {
		goto bG
	}
bH:
	ek = (bX + bZ) & ef
	el = ad + ek<<2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em != 0 {
		bX = bX + 1
		bY = em
		bZ = ek
		ej = el
		goto bF
	}
d:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i0
	l = *(*int32)(unsafe.Add(a, uint32(bU)))
	if l == 0 {
		r = aT
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aT
	eq = c + 40
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if mb != 1 {
		goto r
	}
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+256))
	es = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if es != 0 {
		goto bI
	}
bJ:
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if ew != 0 {
		goto bK
	}
bL:
	mg = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if mg != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	mi = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	mk = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(mj) < uint32(mk) {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 19)
	a = m.M
	b = m.StepsLeft
r:
	r = aT
	goto A
bk:
	m.StepsLeft = b - 1
	D = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(D))) = D + 16
	*(*int64)(unsafe.Add(a, uint32(dE))) = base.I64_extend_i32_u(D)
	bM = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25375560
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+273)))
	if lH != 1 {
		goto U
	}
	m.StepsLeft = b - 1
	lI = Fn1916(m, bM+244, c+24)
	a = m.M
	b = m.StepsLeft
	if lI == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn3388(m, bM, 18)
	a = m.M
	b = m.StepsLeft
U:
	e = D
	goto bl
bm:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == e+16 {
		aQ = 8
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP == 0 {
		aQ = 1
		goto V
	}
	if 134217727 < uint32(aP) {
		aR = 0
		goto C
	}
	bN = 1
	dH = aP << 4
	aQ = aP<<(uint(bN)%32) | base.B2i32(7 < uint32(bN<<(uint(0-base.I32_clz(dH-bN))%32)-dH))
V:
	m.StepsLeft = b - 1
	ab = Fn1061(m, aQ<<3)
	a = m.M
	b = m.StepsLeft
	if e+16 == s {
		goto bO
	}
	dM = 0
	if ab == dM {
		aR = dM
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dN != 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	aR = 1
C:
	if aR == 0 {
		goto bR
	}
	lK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = lK
	goto bn
bO:
	dI = 0
	if ab == dI {
		aR = dI
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dJ == 0 {
		goto W
	}
	bO = ab
	bP = s
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = qQ
	dK = 8
	dL = bP + dK
	if uint32(dL) < uint32(s+dJ<<3) {
		bO = bO + dK
		bP = dL
		goto bS
	}
	goto W
bP:
	bQ = s
	bR = ab
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = qR
	dO = 8
	dP = bQ + dO
	if uint32(dP) < uint32(s+dN<<3) {
		bQ = dP
		bR = bR + dO
		goto bT
	}
	goto bQ
bR:
	dS = 0
	goto bo
bp:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aJ
	fX = c + 32
	kh = aK
	goto O
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aJ
	bU = dT
	aT = c + 32
	i0 = aK
	goto bx
bU:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	lO = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	bS = lO
	dX = dW << 2
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(dV-lP) <= 1048575 {
		goto q
	}
	dY = 4
	dZ = dX - dY
	if dZ != 0 {
		bS = bS + dY
		dX = dZ
		goto bV
	}
	goto bs
bt:
	lQ = *(*int32)(unsafe.Add(a, uint32(aS)+80))
	bT = lQ
	d1 = d0 << 2
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(dV-lR) <= 1048575 {
		goto q
	}
	d2 = 4
	d3 = d1 - d2
	if d3 != 0 {
		bT = bT + d2
		d1 = d3
		goto bW
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	lT = Fn1535(m, k, k+28)
	a = m.M
	b = m.StepsLeft
	if lT == 0 {
		goto bU
	}
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto d
bz:
	aU = d5
	goto bA
bB:
	ec = int32(1) << (uint(eb) % 32)
	goto bC
X:
	if uint32(b0) < 2 {
		goto d
	}
	if b0&1 != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
bY:
	l7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = 1
	ep = l7 - eo
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ep
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l9 != 0 {
		goto bZ
	}
	aV = 0
b0:
	if base.B2i32(uint32(aV) < 5)|base.B2i32(uint32(int32(uint32(aV)>>2)) < uint32(ep)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ma = Fn1135(m, f, int32(uint32(aV)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
bD:
	l4 = *(*int32)(unsafe.Add(a, uint32(d9+ed)))
	if l4 == bV {
		b0 = bW
		b1 = ea
		goto X
	}
	goto bE
bG:
	l5 = *(*int32)(unsafe.Add(a, uint32(ed+bZ<<2)))
	if l5 == bV {
		b0 = bY
		b1 = ej
		goto X
	}
	goto bH
bX:
	en = 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = en
	l6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l6 + en
	goto bY
bZ:
	aV = eo << (uint(32-l8) % 32)
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	mc = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	b2 = mc
	et = es << 2
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(er-md) <= 1048575 {
		goto r
	}
	eu = 4
	ev = et - eu
	if ev != 0 {
		b2 = b2 + eu
		et = ev
		goto b2
	}
	goto bJ
bK:
	me = *(*int32)(unsafe.Add(a, uint32(aW)+80))
	b3 = me
	ex = ew << 2
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b3)))
	if uint32(er-mf) <= 1048575 {
		goto r
	}
	ey = 4
	ez = ex - ey
	if ez != 0 {
		b3 = b3 + ey
		ex = ez
		goto b3
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	mh = Fn1535(m, l, l+28)
	a = m.M
	b = m.StepsLeft
	if mh == 0 {
		goto b1
	}
	goto bN
au:
	eA = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	i1 = *(*int64)(unsafe.Add(a, uint32(eA)))
	i2 = *(*int64)(unsafe.Add(a, uint32(eA)+8))
	b4 = 0
	i3 = int64(uint64(d+498216206336) >> 32)
	if uint64(i3) <= 3 {
		goto b4
	}
	eQ = -1640531527
	ag = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(d)*eQ, int32(5))) * eQ
s:
	mz = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cc = ag * -1640531527
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	e4 = *(*int32)(unsafe.Add(a, uint32(mz+int32(uint32(cc)>>(uint(e3)%32))<<2)))
	if e4 != 0 {
		goto b5
	}
b6:
	fe = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	mI = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if fe != mI {
		cp = cc
		goto I
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	m.StepsLeft = b - 1
	mK = Fn1627(m, c+24, l1, e3-base.F64_ge(base.F64_convert_i32_u(mJ), base.F64_mul(base.F64_convert_i32_u(fe), float64(0.75))))
	a = m.M
	b = m.StepsLeft
	if mK != 0 {
		cp = cc
		goto I
	}
	goto H
D:
	my = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = (int32(uint32(my)>>3)&1 ^ base.I32_rotl(cb, int32(5))) * -1640531527
	goto s
Y:
	if uint32(E) <= uint32(F) {
		cb = aX
		goto D
	}
	eU = 1
	eV = F + eU
	if F&eU != 0 {
		goto b7
	}
	b9 = F
	ca = aX
b8:
	if eV == E {
		cb = ca
		goto D
	}
	aY = b9 + af
	eW = ca
	eX = b9 - E
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(aY+1))))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	eY = 5
	eZ = -1640531527
	e0 = (mw ^ base.I32_rotl((mx^base.I32_rotl(eW, eY))*eZ, eY)) * eZ
	e1 = 2
	e2 = eX + e1
	if e2 != 0 {
		aY = aY + e1
		eW = e0
		eX = e2
		goto b9
	}
	cb = e0
	goto D
Z:
	aX = eT
	F = (E-1)&-4 + 4
	goto Y
aa:
	mu = *(*int32)(unsafe.Add(a, uint32(eR+af)))
	eT = (mu ^ base.I32_rotl(eS, int32(5))) * -1640531527
	goto Z
ca:
	if eI&eH == 0 {
		eT = b8
		goto Z
	}
	eR = eO
	eS = b8
	goto aa
b4:
	switch base.I32_wrap_i64(i3) - 1 {
	case 0:
		goto cb
	case 1:
		goto cc
	case 2:
		goto cd
	default:
	}
	i4 = i2 ^ 7237128888997146477
	bv = 13
	i5 = i4 + (i1 ^ 8317987319222330741)
	i6 = base.I64_rotl(i4, bv) ^ i5
	i7 = d & 4294967295
	i8 = i7 ^ i2 ^ 8387220255154660723
	i9 = i8 + (i1 ^ 7816392313619706465)
	ja = i6 + i9
	x = 32
	bw = 16
	jb = i9 ^ base.I64_rotl(i8, bw)
	bx = 21
	jc = jb + base.I64_rotl(i5, x)
	jd = base.I64_rotl(jb, bx) ^ jc
	je = base.I64_rotl(ja, x) ^ 255 + jd
	jf = je ^ base.I64_rotl(jd, bw)
	by = 17
	jg = ja ^ base.I64_rotl(i6, by)
	jh = jg + (jc ^ i7)
	ji = jf + base.I64_rotl(jh, x)
	jj = base.I64_rotl(jf, bx) ^ ji
	jk = base.I64_rotl(jg, bv) ^ jh
	jl = je + jk
	jm = jj + base.I64_rotl(jl, x)
	jn = jl ^ base.I64_rotl(jk, by)
	jo = jn + ji
	jp = base.I64_rotl(jn, bv) ^ jo
	jq = jm + jp
	jr = jq ^ base.I64_rotl(jp, by)
	js = base.I64_rotl(jj, bw) ^ jm
	jt = js + base.I64_rotl(jo, x)
	ju = base.I64_rotl(jr, bv) ^ (jr + jt)
	jv = base.I64_rotl(js, bx) ^ jt
	jw = jv + base.I64_rotl(jq, x)
	jx = jw + ju
	ag = base.I32_wrap_i64(base.I64_rotl(ju, by) ^ int64(uint64(jx)>>(uint(x)%64)) ^ base.I64_rotl(base.I64_rotl(jv, bw)^jw, bx) ^ jx)
	goto s
cb:
	b5 = base.I32_wrap_i64(d)
	mp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)))))
	if mp&1 != 0 {
		goto ce
	}
	ae = b5
cf:
	mr = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(eE) < 3 {
		goto cg
	}
	b6 = mr
ch:
	if b6 != 0 {
		goto ci
	}
	af = 4
cj:
	eF = 0
	E = eE << 2
	if E == eF {
		aX = b4
		F = eF
		goto Y
	}
	eG = int32(uint32(E-1) >> 2)
	if eG == 0 {
		goto ck
	}
	eH = 1
	eI = eG + eH
	b7 = 0
	eJ = b4
	eK = eI & 2147483646
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = b7 + af
	ms = *(*int32)(unsafe.Add(a, uint32(eL+4)))
	mt = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = 5
	eN = -1640531527
	b8 = (ms ^ base.I32_rotl((mt^base.I32_rotl(eJ, eM))*eN, eM)) * eN
	eO = b7 + 8
	eP = eK - 2
	if eP != 0 {
		b7 = eO
		eJ = b8
		eK = eP
		goto cl
	}
	goto ca
cd:
	mo = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))+8))
	ag = mo
	goto s
cc:
	eB = base.I32_wrap_i64(d)
	mm = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = 192
	if mm&eC == eC {
		goto cm
	}
	eD = 20
cn:
	mn = *(*int32)(unsafe.Add(a, uint32(eB+eD)))
	ag = mn
	goto s
cm:
	eD = 28
	goto cn
ce:
	mq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)))))
	ae = mq & -8
	goto cf
cg:
	b6 = ae + 8
	goto ch
ci:
	af = b6
	goto cj
ck:
	eR = 0
	eS = b4
	goto aa
b7:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(F+af))))
	b9 = eV
	ca = (mv ^ base.I32_rotl(aX, int32(5))) * -1640531527
	goto b8
b5:
	if 18446743528248705024 <= uint64(d) {
		goto co
	}
	e5 = 0
cp:
	ah = base.I32_wrap_i64(d)
	e6 = ah + 8
	G = e4
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int64)(unsafe.Add(a, uint32(G)))
	if d == X {
		goto cr
	}
	if 18446743528248705024 <= uint64(X) {
		goto cs
	}
	e7 = 0
ct:
	if base.B2i32(e7 != e5)|base.B2i32(X&-4294967296 != -493921239040) != 0 {
		goto t
	}
	t = base.I32_wrap_i64(X)
	if t == ah {
		fW = t
		am = ah
		goto P
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if H != mA {
		goto t
	}
	mB = *(*int32)(unsafe.Add(a, uint32(ah)))
	mC = *(*int32)(unsafe.Add(a, uint32(t)))
	if (mB^mC)&8 != 0 {
		goto t
	}
	if H == 0 {
		cr = t
		goto Q
	}
	mD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	mE = base.B2i32(uint32(H) < 3)
	if uint32(H) < 3 {
		goto cu
	}
	cd = mD
cv:
	if cd != 0 {
		goto cw
	}
	e8 = 4
cx:
	mF = *(*int32)(unsafe.Add(a, uint32(e6)))
	if uint32(H) < 3 {
		goto cy
	}
	ce = mF
cz:
	if ce != 0 {
		goto cA
	}
	e9 = 4
cB:
	cf = e8
	cg = e9
	fa = H
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cf)))
	mH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if mG != mH {
		goto t
	}
	fb = 4
	fc = fa - 1
	if fc != 0 {
		cf = cf + fb
		cg = cg + fb
		fa = fc
		goto cC
	}
	dz = X
	goto R
co:
	e5 = base.I32_wrap_i64(int64(uint64(d)>>32)) & 15
	goto cp
cr:
	dz = d
	goto R
t:
	fd = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if fd != 0 {
		G = fd
		goto cq
	}
	goto b6
cs:
	e7 = base.I32_wrap_i64(int64(uint64(X)>>32)) & 15
	goto ct
cu:
	cd = t + 8
	goto cv
cw:
	e8 = cd
	goto cx
cy:
	ce = e6
	goto cz
cA:
	e9 = ce
	goto cB
x:
	fm = 0
	m.StepsLeft = b - 1
	fn = Fn3408(m, mL+996, 144, base.B2i32(ff != fm), fm)
	a = m.M
	b = m.StepsLeft
	if fn != 0 {
		u = fn
		goto ax
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	fo = 0
	goto ay
av:
	m.StepsLeft = b - 1
	mO = Fn3680(m, J)
	a = m.M
	b = m.StepsLeft
	if mO != 99 {
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(J)))
	fj = fi + 144
	mP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(mP) < uint32(fj) {
		goto x
	}
	fk = fi
	fl = fj
	goto aw
E:
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = (int32(uint32(m7)>>3)&1 ^ base.I32_rotl(co, int32(5))) * -1640531527
	goto o
ab:
	if uint32(K) <= uint32(L) {
		co = a0
		goto E
	}
	fJ = 1
	fK = L + fJ
	if L&fJ != 0 {
		goto cD
	}
	cm = L
	cn = a0
cE:
	if fK == K {
		co = cn
		goto E
	}
	a1 = cm + aj
	fL = cn
	fM = cm - K
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	fN = 5
	fO = -1640531527
	fP = (m5 ^ base.I32_rotl((m6^base.I32_rotl(fL, fN))*fO, fN)) * fO
	fQ = 2
	fR = fM + fQ
	if fR != 0 {
		a1 = a1 + fQ
		fL = fP
		fM = fR
		goto cF
	}
	co = fP
	goto E
ac:
	a0 = fI
	L = (K-1)&-4 + 4
	goto ab
ad:
	m3 = *(*int32)(unsafe.Add(a, uint32(fG+aj)))
	fI = (m3 ^ base.I32_rotl(fH, int32(5))) * -1640531527
	goto ac
cG:
	if fx&fw == 0 {
		fI = cl
		goto ac
	}
	fG = fD
	fH = cl
	goto ad
az:
	switch base.I32_wrap_i64(jH) - 1 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		goto cJ
	default:
	}
	jI = jG ^ 7237128888997146477
	bz = 13
	jJ = jI + (jF ^ 8317987319222330741)
	jK = base.I64_rotl(jI, bz) ^ jJ
	jL = d & 4294967295
	jM = jL ^ jG ^ 8387220255154660723
	jN = jM + (jF ^ 7816392313619706465)
	jO = jK + jN
	y = 32
	bA = 16
	jP = jN ^ base.I64_rotl(jM, bA)
	bB = 21
	jQ = jP + base.I64_rotl(jJ, y)
	jR = base.I64_rotl(jP, bB) ^ jQ
	jS = base.I64_rotl(jO, y) ^ 255 + jR
	jT = jS ^ base.I64_rotl(jR, bA)
	bC = 17
	jU = jO ^ base.I64_rotl(jK, bC)
	jV = jU + (jQ ^ jL)
	jW = jT + base.I64_rotl(jV, y)
	jX = base.I64_rotl(jT, bB) ^ jW
	jY = base.I64_rotl(jU, bz) ^ jV
	jZ = jS + jY
	j0 = jX + base.I64_rotl(jZ, y)
	j1 = jZ ^ base.I64_rotl(jY, bC)
	j2 = j1 + jW
	j3 = base.I64_rotl(j1, bz) ^ j2
	j4 = j0 + j3
	j5 = j4 ^ base.I64_rotl(j3, bC)
	j6 = base.I64_rotl(jX, bA) ^ j0
	j7 = j6 + base.I64_rotl(j2, y)
	j8 = base.I64_rotl(j5, bz) ^ (j5 + j7)
	j9 = base.I64_rotl(j6, bB) ^ j7
	ka = j9 + base.I64_rotl(j4, y)
	kb = ka + j8
	ak = base.I32_wrap_i64(base.I64_rotl(j8, bC) ^ int64(uint64(kb)>>(uint(y)%64)) ^ base.I64_rotl(base.I64_rotl(j9, bA)^ka, bB) ^ kb)
	goto o
cH:
	ci = base.I32_wrap_i64(d)
	mY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)))))
	if mY&1 != 0 {
		goto cK
	}
	ai = ci
cL:
	m0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if uint32(ft) < 3 {
		goto cM
	}
	cj = m0
cN:
	if cj != 0 {
		goto cO
	}
	aj = 4
cP:
	fu = 0
	K = ft << 2
	if K == fu {
		a0 = ch
		L = fu
		goto ab
	}
	fv = int32(uint32(K-1) >> 2)
	if fv == 0 {
		goto cQ
	}
	fw = 1
	fx = fv + fw
	ck = 0
	fy = ch
	fz = fx & 2147483646
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = ck + aj
	m1 = *(*int32)(unsafe.Add(a, uint32(fA+4)))
	m2 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = 5
	fC = -1640531527
	cl = (m1 ^ base.I32_rotl((m2^base.I32_rotl(fy, fB))*fC, fB)) * fC
	fD = ck + 8
	fE = fz - 2
	if fE != 0 {
		ck = fD
		fy = cl
		fz = fE
		goto cR
	}
	goto cG
cJ:
	mX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))+8))
	ak = mX
	goto o
cI:
	fq = base.I32_wrap_i64(d)
	mV = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = 192
	if mV&fr == fr {
		goto cS
	}
	fs = 20
cT:
	mW = *(*int32)(unsafe.Add(a, uint32(fq+fs)))
	ak = mW
	goto o
cS:
	fs = 28
	goto cT
cK:
	mZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)))))
	ai = mZ & -8
	goto cL
cM:
	cj = ai + 8
	goto cN
cO:
	aj = cj
	goto cP
cQ:
	fG = 0
	fH = ch
	goto ad
cD:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(L+aj))))
	cm = fK
	cn = (m4 ^ base.I32_rotl(a0, int32(5))) * -1640531527
	goto cE
bi:
	ng = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+68))
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni+172)))
	if nh != nj {
		v = N
		goto f
	}
	goto bj
bg:
	nr = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+68))
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt+172)))
	if ns != nu {
		goto h
	}
	goto bh
be:
	nC = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+68))
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE+172)))
	if nD != nF {
		goto m
	}
	goto bf
aB:
	nN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+68))
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+172)))
	if nO != nQ {
		goto y
	}
	goto aC
aD:
	nY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+68))
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0+172)))
	if nZ != n1 {
		goto g
	}
	goto aE
i:
	*(*int64)(unsafe.Add(a, uint32(as))) = Z
	dB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	if uint64(dB) < 18446743571198377984 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dB)&-1048576)))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if pr != 1 {
		goto c
	}
	ps = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if r == ps {
		goto cU
	}
	pt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if pt == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hU = -2
	c6 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	hV = c6 * -480352335
	if uint32(hV) <= 1 {
		goto cV
	}
	bi = hV & hU
cW:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	hX = int32(uint32(bi) >> (uint(hW) % 32))
	hY = hX << 2
	hZ = ay + hY
	c7 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if c7 == 0 {
		goto c
	}
	h0 = 32 - hW
	if ay != 0 {
		goto cX
	}
	h1 = 0
cY:
	h2 = ay + h1<<2
	if bi == c7&-2 {
		goto cZ
	}
c0:
	h3 = -1
	h4 = int32(int64(h3<<(uint(h0)%32)) ^ int64(h3))
	h5 = h4 & (hX + 1)
	h6 = ay + h5<<2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if h7 == 0 {
		goto c
	}
	c8 = 2
	c9 = h7
	da = h5
	h8 = h6
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == c9&-2 {
		goto c2
	}
c3:
	h9 = (c8 + da) & h4
	ia = ay + h9<<2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	if ib != 0 {
		c8 = c8 + 1
		c9 = ib
		da = h9
		h8 = ia
		goto c1
	}
c:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dB
	az = as + 8
	pB = m.G0
	V = pB - 16
	m.G0 = V
	aa = *(*int64)(unsafe.Add(a, uint32(az)))
	if uint64(aa) < 18446743571198377984 {
		goto n
	}
	aA = base.I32_wrap_i64(aa)
	bk = aA & -1048576
	pC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if pC != 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bk)+32))
	pD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dd)+8))))
	if pD == 0 {
		goto n
	}
	pE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk+int32(uint32(aA)>>6)&16380-192)))))
	if int32(uint32(pE)>>(uint(int32(uint32(aA)>>3))%32))&1 != 0 {
		goto n
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+16)))
	if pF == 1 {
		goto c4
	}
c5:
	pK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(aA&-4096)+4)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, pK, aA, pM)
	a = m.M
	b = m.StepsLeft
n:
	dC = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(az))) = dC
	if uint64(dC) < 18446743571198377984 {
		goto ae
	}
	de = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dC)&-1048576)))
	if de == 0 {
		goto ae
	}
	if 18446743571198377984 <= uint64(aa) {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = az
	m.StepsLeft = b - 1
	Fn1422(m, de, de, V+8, 19)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = V + 16
	goto aM
af:
	bh = ax & -1048576
	pg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if pg != 0 {
		Z = o
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	ph = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c5)+8))))
	if ph == 0 {
		Z = o
		goto i
	}
	pi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh+int32(uint32(ax)>>6)&16380-192)))))
	if int32(uint32(pi)>>(uint(int32(uint32(ax)>>3))%32))&1 != 0 {
		Z = o
		goto i
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+16)))
	if pj == 1 {
		goto c8
	}
c9:
	po = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(ax&-4096)+4)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, po, hT, pq)
	a = m.M
	b = m.StepsLeft
	qY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Z = qY
	goto i
ag:
	hT = c4
	ax = c4
	goto af
ah:
	if uint64(dA) < 18446743571198377984 {
		Z = o
		goto i
	}
	c4 = base.I32_wrap_i64(dA)
	goto ag
aF:
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	ki = *(*int64)(unsafe.Add(a, uint32(fY)))
	kj = *(*int64)(unsafe.Add(a, uint32(fY)+8))
	cw = 0
	kk = int64(uint64(z+498216206336) >> 32)
	if uint64(kk) <= 3 {
		goto da
	}
	ge = -1640531527
	aq = (base.I32_wrap_i64(int64(uint64(z)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(z)*ge, int32(5))) * ge
u:
	oj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cE = aq * -1640531527
	gs = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	gt = *(*int32)(unsafe.Add(a, uint32(oj+int32(uint32(cE)>>(uint(gs)%32))<<2)))
	if gt != 0 {
		goto db
	}
dc:
	gD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	os = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if gD != os {
		cT = cE
		goto L
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	m.StepsLeft = b - 1
	ou = Fn1629(m, c+4, l1, gs-base.F64_ge(base.F64_convert_i32_u(ot), base.F64_mul(base.F64_convert_i32_u(gD), float64(0.75))))
	a = m.M
	b = m.StepsLeft
	if ou != 0 {
		cT = cE
		goto L
	}
	df = 0
	goto K
F:
	oi = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = (int32(uint32(oi)>>3)&1 ^ base.I32_rotl(cD, int32(5))) * -1640531527
	goto u
ai:
	if uint32(O) <= uint32(P) {
		cD = a6
		goto F
	}
	gi = 1
	gj = P + gi
	if P&gi != 0 {
		goto dd
	}
	cB = P
	cC = a6
de:
	if gj == O {
		cD = cC
		goto F
	}
	a7 = cB + ap
	gk = cC
	gl = cB - O
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(a7+1))))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	gm = 5
	gn = -1640531527
	gp = (og ^ base.I32_rotl((oh^base.I32_rotl(gk, gm))*gn, gm)) * gn
	gq = 2
	gr = gl + gq
	if gr != 0 {
		a7 = a7 + gq
		gk = gp
		gl = gr
		goto df
	}
	cD = gp
	goto F
aj:
	a6 = gh
	P = (O-1)&-4 + 4
	goto ai
ak:
	oe = *(*int32)(unsafe.Add(a, uint32(gf+ap)))
	gh = (oe ^ base.I32_rotl(gg, int32(5))) * -1640531527
	goto aj
dg:
	if f6&f5 == 0 {
		gh = cA
		goto aj
	}
	gf = gc
	gg = cA
	goto ak
da:
	switch base.I32_wrap_i64(kk) - 1 {
	case 0:
		goto dh
	case 1:
		goto di
	case 2:
		goto dj
	default:
	}
	kl = kj ^ 7237128888997146477
	bD = 13
	km = kl + (ki ^ 8317987319222330741)
	kn = base.I64_rotl(kl, bD) ^ km
	ko = z & 4294967295
	kp = ko ^ kj ^ 8387220255154660723
	kq = kp + (ki ^ 7816392313619706465)
	kr = kn + kq
	A = 32
	bE = 16
	ks = kq ^ base.I64_rotl(kp, bE)
	bF = 21
	kt = ks + base.I64_rotl(km, A)
	ku = base.I64_rotl(ks, bF) ^ kt
	kv = base.I64_rotl(kr, A) ^ 255 + ku
	kw = kv ^ base.I64_rotl(ku, bE)
	bG = 17
	kx = kr ^ base.I64_rotl(kn, bG)
	ky = kx + (kt ^ ko)
	kz = kw + base.I64_rotl(ky, A)
	kA = base.I64_rotl(kw, bF) ^ kz
	kB = base.I64_rotl(kx, bD) ^ ky
	kC = kv + kB
	kD = kA + base.I64_rotl(kC, A)
	kE = kC ^ base.I64_rotl(kB, bG)
	kF = kE + kz
	kG = base.I64_rotl(kE, bD) ^ kF
	kH = kD + kG
	kI = kH ^ base.I64_rotl(kG, bG)
	kJ = base.I64_rotl(kA, bE) ^ kD
	kK = kJ + base.I64_rotl(kF, A)
	kL = base.I64_rotl(kI, bD) ^ (kI + kK)
	kM = base.I64_rotl(kJ, bF) ^ kK
	kN = kM + base.I64_rotl(kH, A)
	kO = kN + kL
	aq = base.I32_wrap_i64(base.I64_rotl(kL, bG) ^ int64(uint64(kO)>>(uint(A)%64)) ^ base.I64_rotl(base.I64_rotl(kM, bE)^kN, bF) ^ kO)
	goto u
dh:
	cx = base.I32_wrap_i64(z)
	n9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cx)))))
	if n9&1 != 0 {
		goto dk
	}
	ao = cx
dl:
	ob = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if uint32(f2) < 3 {
		goto dm
	}
	cy = ob
dn:
	if cy != 0 {
		goto do
	}
	ap = 4
dp:
	f3 = 0
	O = f2 << 2
	if O == f3 {
		a6 = cw
		P = f3
		goto ai
	}
	f4 = int32(uint32(O-1) >> 2)
	if f4 == 0 {
		goto dq
	}
	f5 = 1
	f6 = f4 + f5
	cz = 0
	f7 = cw
	f8 = f6 & 2147483646
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = cz + ap
	oc = *(*int32)(unsafe.Add(a, uint32(f9+4)))
	od = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = 5
	gb = -1640531527
	cA = (oc ^ base.I32_rotl((od^base.I32_rotl(f7, ga))*gb, ga)) * gb
	gc = cz + 8
	gd = f8 - 2
	if gd != 0 {
		cz = gc
		f7 = cA
		f8 = gd
		goto dr
	}
	goto dg
dj:
	n8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))+8))
	aq = n8
	goto u
di:
	fZ = base.I32_wrap_i64(z)
	n6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = 192
	if n6&f0 == f0 {
		goto ds
	}
	f1 = 20
dt:
	n7 = *(*int32)(unsafe.Add(a, uint32(fZ+f1)))
	aq = n7
	goto u
ds:
	f1 = 28
	goto dt
dk:
	oa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cx)))))
	ao = oa & -8
	goto dl
dm:
	cy = ao + 8
	goto dn
do:
	ap = cy
	goto dp
dq:
	gf = 0
	gg = cw
	goto ak
dd:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(P+ap))))
	cB = gj
	cC = (of ^ base.I32_rotl(a6, int32(5))) * -1640531527
	goto de
db:
	o = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if 18446743528248705024 <= uint64(o) {
		goto du
	}
	gu = 0
dv:
	ar = base.I32_wrap_i64(o)
	gv = ar + 8
	as = gt
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int64)(unsafe.Add(a, uint32(as)))
	if o == Y {
		goto dx
	}
	if 18446743528248705024 <= uint64(Y) {
		goto dy
	}
	gw = 0
dz:
	if base.B2i32(gw != gu)|base.B2i32(Y&-4294967296 != -493921239040) != 0 {
		goto v
	}
	w = base.I32_wrap_i64(Y)
	if w == ar {
		hT = w
		ax = ar
		goto af
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if Q != ok {
		goto v
	}
	ol = *(*int32)(unsafe.Add(a, uint32(ar)))
	om = *(*int32)(unsafe.Add(a, uint32(w)))
	if (ol^om)&8 != 0 {
		goto v
	}
	if Q == 0 {
		c4 = w
		goto ag
	}
	on = *(*int32)(unsafe.Add(a, uint32(w)+8))
	oo = base.B2i32(uint32(Q) < 3)
	if uint32(Q) < 3 {
		goto dA
	}
	cF = on
dB:
	if cF != 0 {
		goto dC
	}
	gx = 4
dD:
	op = *(*int32)(unsafe.Add(a, uint32(gv)))
	if uint32(Q) < 3 {
		goto dE
	}
	cG = op
dF:
	if cG != 0 {
		goto dG
	}
	gy = 4
dH:
	cH = gx
	cI = gy
	gz = Q
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = *(*int32)(unsafe.Add(a, uint32(cH)))
	or = *(*int32)(unsafe.Add(a, uint32(cI)))
	if oq != or {
		goto v
	}
	gA = 4
	gB = gz - 1
	if gB != 0 {
		cH = cH + gA
		cI = cI + gA
		gz = gB
		goto dI
	}
	dA = Y
	goto ah
du:
	gu = base.I32_wrap_i64(int64(uint64(o)>>32)) & 15
	goto dv
dx:
	dA = o
	goto ah
v:
	gC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if gC != 0 {
		as = gC
		goto dw
	}
	goto dc
dy:
	gw = base.I32_wrap_i64(int64(uint64(Y)>>32)) & 15
	goto dz
dA:
	cF = w + 8
	goto dB
dC:
	gx = cF
	goto dD
dE:
	cG = gv
	goto dF
dG:
	gy = cG
	goto dH
B:
	m.StepsLeft = b - 1
	gN = Fn3406(m, ov+996, a8, base.B2i32(gG != 0))
	a = m.M
	b = m.StepsLeft
	if gN != 0 {
		cK = gN
		goto aI
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	gP = 0
	goto aJ
aG:
	m.StepsLeft = b - 1
	oy = Fn3680(m, S)
	a = m.M
	b = m.StepsLeft
	if oy != 99 {
		goto B
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(S)))
	gK = gJ + a8
	oz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(oz) < uint32(gK) {
		goto B
	}
	gL = gJ
	gM = gK
	goto aH
G:
	oR = *(*int32)(unsafe.Add(a, uint32(at)))
	av = (int32(uint32(oR)>>3)&1 ^ base.I32_rotl(cS, int32(5))) * -1640531527
	goto p
al:
	if uint32(T) <= uint32(U) {
		cS = bb
		goto G
	}
	ha = 1
	hb = U + ha
	if U&ha != 0 {
		goto dJ
	}
	cQ = U
	cR = bb
dK:
	if hb == T {
		cS = cR
		goto G
	}
	bc = cQ + au
	hc = cR
	hd = cQ - T
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(bc+1))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	he = 5
	hf = -1640531527
	hg = (oP ^ base.I32_rotl((oQ^base.I32_rotl(hc, he))*hf, he)) * hf
	hh = 2
	hi = hd + hh
	if hi != 0 {
		bc = bc + hh
		hc = hg
		hd = hi
		goto dL
	}
	cS = hg
	goto G
am:
	bb = g9
	U = (T-1)&-4 + 4
	goto al
an:
	oN = *(*int32)(unsafe.Add(a, uint32(g7+au)))
	g9 = (oN ^ base.I32_rotl(g8, int32(5))) * -1640531527
	goto am
dM:
	if gY&gX == 0 {
		g9 = cP
		goto am
	}
	g7 = g4
	g8 = cP
	goto an
aK:
	switch base.I32_wrap_i64(kZ) - 1 {
	case 0:
		goto dN
	case 1:
		goto dO
	case 2:
		goto dP
	default:
	}
	k0 = kY ^ 7237128888997146477
	bH = 13
	k1 = k0 + (kX ^ 8317987319222330741)
	k2 = base.I64_rotl(k0, bH) ^ k1
	k3 = B & 4294967295
	k4 = k3 ^ kY ^ 8387220255154660723
	k5 = k4 + (kX ^ 7816392313619706465)
	k6 = k2 + k5
	C = 32
	bI = 16
	k7 = k5 ^ base.I64_rotl(k4, bI)
	bJ = 21
	k8 = k7 + base.I64_rotl(k1, C)
	k9 = base.I64_rotl(k7, bJ) ^ k8
	la = base.I64_rotl(k6, C) ^ 255 + k9
	lb = la ^ base.I64_rotl(k9, bI)
	bK = 17
	lc = k6 ^ base.I64_rotl(k2, bK)
	ld = lc + (k8 ^ k3)
	le = lb + base.I64_rotl(ld, C)
	lf = base.I64_rotl(lb, bJ) ^ le
	lg = base.I64_rotl(lc, bH) ^ ld
	lh = la + lg
	li = lf + base.I64_rotl(lh, C)
	lj = lh ^ base.I64_rotl(lg, bK)
	lk = lj + le
	ll = base.I64_rotl(lj, bH) ^ lk
	lm = li + ll
	ln = lm ^ base.I64_rotl(ll, bK)
	lo = base.I64_rotl(lf, bI) ^ li
	lp = lo + base.I64_rotl(lk, C)
	lq = base.I64_rotl(ln, bH) ^ (ln + lp)
	lr = base.I64_rotl(lo, bJ) ^ lp
	ls = lr + base.I64_rotl(lm, C)
	lt = ls + lq
	av = base.I32_wrap_i64(base.I64_rotl(lq, bK) ^ int64(uint64(lt)>>(uint(C)%64)) ^ base.I64_rotl(base.I64_rotl(lr, bI)^ls, bJ) ^ lt)
	goto p
dN:
	cM = base.I32_wrap_i64(B)
	oI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cM)))))
	if oI&1 != 0 {
		goto dQ
	}
	at = cM
dR:
	oK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if uint32(gU) < 3 {
		goto dS
	}
	cN = oK
dT:
	if cN != 0 {
		goto dU
	}
	au = 4
dV:
	gV = 0
	T = gU << 2
	if T == gV {
		bb = cL
		U = gV
		goto al
	}
	gW = int32(uint32(T-1) >> 2)
	if gW == 0 {
		goto dW
	}
	gX = 1
	gY = gW + gX
	cO = 0
	gZ = cL
	g0 = gY & 2147483646
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = cO + au
	oL = *(*int32)(unsafe.Add(a, uint32(g1+4)))
	oM = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = 5
	g3 = -1640531527
	cP = (oL ^ base.I32_rotl((oM^base.I32_rotl(gZ, g2))*g3, g2)) * g3
	g4 = cO + 8
	g5 = g0 - 2
	if g5 != 0 {
		cO = g4
		gZ = cP
		g0 = g5
		goto dX
	}
	goto dM
dP:
	oH = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B))+8))
	av = oH
	goto p
dO:
	gR = base.I32_wrap_i64(B)
	oF = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = 192
	if oF&gS == gS {
		goto dY
	}
	gT = 20
dZ:
	oG = *(*int32)(unsafe.Add(a, uint32(gR+gT)))
	av = oG
	goto p
dY:
	gT = 28
	goto dZ
dQ:
	oJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cM)))))
	at = oJ & -8
	goto dR
dS:
	cN = at + 8
	goto dT
dU:
	au = cN
	goto dV
dW:
	g7 = 0
	g8 = cL
	goto an
dJ:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(U+au))))
	cQ = hb
	cR = (oO ^ base.I32_rotl(bb, int32(5))) * -1640531527
	goto dK
aL:
	hn = base.I32_wrap_i64(bL) & -1048576
	g = *(*int32)(unsafe.Add(a, uint32(hn)))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if oW != 1 {
		goto e
	}
	oX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if r == oX {
		goto d0
	}
	oY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if oY == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ho = -2
	cV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	hp = cV * -480352335
	if uint32(hp) <= 1 {
		goto d1
	}
	be = hp & ho
d2:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	hr = int32(uint32(be) >> (uint(hq) % 32))
	hs = hr << 2
	ht = aw + hs
	cW = *(*int32)(unsafe.Add(a, uint32(ht)))
	if cW == 0 {
		goto e
	}
	hu = 32 - hq
	if aw != 0 {
		goto d3
	}
	hv = 0
d4:
	hw = aw + hv<<2
	if be == cW&-2 {
		goto d5
	}
d6:
	hx = -1
	hy = int32(int64(hx<<(uint(hu)%32)) ^ int64(hx))
	hz = hy & (hr + 1)
	hA = aw + hz<<2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if hB == 0 {
		goto e
	}
	cX = 2
	cY = hB
	cZ = hz
	hC = hA
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == cY&-2 {
		goto d8
	}
d9:
	hD = (cX + cZ) & hy
	hE = aw + hD<<2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	if hF != 0 {
		cX = cX + 1
		cY = hF
		cZ = hD
		hC = hE
		goto d7
	}
e:
	*(*int64)(unsafe.Add(a, uint32(cU))) = bL
	n = *(*int32)(unsafe.Add(a, uint32(hn)))
	if n == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cU
	hJ = c + 40
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if o6 != 1 {
		goto w
	}
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+256))
	hL = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if hL != 0 {
		goto ea
	}
eb:
	hP = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if hP != 0 {
		goto ec
	}
ed:
	pb = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if pb != 0 {
		goto ee
	}
ef:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	pd = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(n)+12))
	pf = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(pe) < uint32(pf) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 19)
	a = m.M
	b = m.StepsLeft
w:
	goto M
d0:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	goto e
d1:
	be = ho
	goto d2
d3:
	hv = int32(1) << (uint(hu) % 32)
	goto d4
ao:
	if uint32(c0) < 2 {
		goto e
	}
	if c0&1 != 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
eh:
	o2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hH = 1
	hI = o2 - hH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hI
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o4 != 0 {
		goto ei
	}
	bf = 0
ej:
	if base.B2i32(uint32(bf) < 5)|base.B2i32(uint32(int32(uint32(bf)>>2)) < uint32(hI)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	o5 = Fn1135(m, g, int32(uint32(bf)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
d5:
	oZ = *(*int32)(unsafe.Add(a, uint32(hs+hw)))
	if oZ == cV {
		c0 = cW
		c1 = ht
		goto ao
	}
	goto d6
d8:
	o0 = *(*int32)(unsafe.Add(a, uint32(hw+cZ<<2)))
	if o0 == cV {
		c0 = cY
		c1 = hC
		goto ao
	}
	goto d9
eg:
	hG = 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hG
	o1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o1 + hG
	goto eh
ei:
	bf = hH << (uint(32-o3) % 32)
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	o7 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	c2 = o7
	hM = hL << 2
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(hK-o8) <= 1048575 {
		goto w
	}
	hN = 4
	hO = hM - hN
	if hO != 0 {
		c2 = c2 + hN
		hM = hO
		goto el
	}
	goto eb
ec:
	o9 = *(*int32)(unsafe.Add(a, uint32(bg)+80))
	c3 = o9
	hQ = hP << 2
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c3)))
	if uint32(hK-pa) <= 1048575 {
		goto w
	}
	hR = 4
	hS = hQ - hR
	if hS != 0 {
		c3 = c3 + hR
		hQ = hS
		goto em
	}
	goto ed
ee:
	m.StepsLeft = b - 1
	pc = Fn1535(m, n, n+28)
	a = m.M
	b = m.StepsLeft
	if pc == 0 {
		goto ek
	}
	goto ef
c8:
	pk = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+68))
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm+172)))
	if pl != pn {
		Z = o
		goto i
	}
	goto c9
cU:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto c
cV:
	bi = hU
	goto cW
cX:
	h1 = int32(1) << (uint(h0) % 32)
	goto cY
ap:
	if uint32(db) < 2 {
		goto c
	}
	if db&1 != 0 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
eo:
	px = *(*int32)(unsafe.Add(a, uint32(h)+12))
	id = 1
	ie = px - id
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ie
	py = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	pz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if pz != 0 {
		goto ep
	}
	bj = 0
eq:
	if base.B2i32(uint32(bj) < 5)|base.B2i32(uint32(int32(uint32(bj)>>2)) < uint32(ie)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	pA = Fn1135(m, h, int32(uint32(bj)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
cZ:
	pu = *(*int32)(unsafe.Add(a, uint32(hY+h2)))
	if pu == c6 {
		db = c7
		dc = hZ
		goto ap
	}
	goto c0
c2:
	pv = *(*int32)(unsafe.Add(a, uint32(h2+da<<2)))
	if pv == c6 {
		db = c9
		dc = h8
		goto ap
	}
	goto c3
en:
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ic
	pw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = pw + ic
	goto eo
ep:
	bj = id << (uint(32-py) % 32)
	goto eq
c4:
	pG = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+68))
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI+172)))
	if pH != pJ {
		goto n
	}
	goto c5
ae:
	if uint64(aa) < 18446743571198377984 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if aB == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+273)))
	if pO != 1 {
		goto j
	}
	pP = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if az == pP {
		goto er
	}
	m.StepsLeft = b - 1
	Fn1413(m, aB, V+12)
	a = m.M
	b = m.StepsLeft
	goto j
c6:
	pN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if pN != 0 {
		goto j
	}
	goto c7
er:
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = 0
	goto j
aN:
	dg = *(*int32)(unsafe.Add(a, uint32(bl)+32))
	pQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dg)+8))))
	if pQ == 0 {
		goto a
	}
	pR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl+int32(uint32(aC)>>6)&16380-192)))))
	if int32(uint32(pR)>>(uint(int32(uint32(aC)>>3))%32))&1 != 0 {
		goto a
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+16)))
	if pS == 1 {
		goto es
	}
et:
	pX = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(aC&-4096)+4)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, pX, aC, pZ)
	a = m.M
	b = m.StepsLeft
	lz = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if uint64(lz) < 18446743571198377984 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(lz)&-1048576)))
	if ih == 0 {
		goto a
	}
	i = ih
	goto aO
es:
	pT = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+68))
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV+172)))
	if pU != pW {
		goto a
	}
	goto et
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
aQ:
	bm = ii
	goto aR
aS:
	ip = int32(1) << (uint(io) % 32)
	goto aT
aq:
	if uint32(dm) < 2 {
		goto a
	}
	if dm&1 != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
ev:
	p6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	iB = 1
	iC = p6 - iB
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = iC
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p8 != 0 {
		goto ew
	}
	bn = 0
ex:
	if base.B2i32(uint32(bn) < 5)|base.B2i32(uint32(int32(uint32(bn)>>2)) < uint32(iC)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p9 = Fn1135(m, i, int32(uint32(bn)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
aU:
	p3 = *(*int32)(unsafe.Add(a, uint32(im+iq)))
	if p3 == dh {
		dm = di
		dn = in
		goto aq
	}
	goto aV
aX:
	p4 = *(*int32)(unsafe.Add(a, uint32(iq+dl<<2)))
	if p4 == dh {
		dm = dk
		dn = iw
		goto aq
	}
	goto aY
eu:
	iA = 1
	*(*int32)(unsafe.Add(a, uint32(dn))) = iA
	p5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p5 + iA
	goto ev
ew:
	bn = iB << (uint(32-p7) % 32)
	goto ex
aZ:
	qe = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+68))
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg+172)))
	if qf != qh {
		goto k
	}
	goto a0
a1:
	dp = *(*int32)(unsafe.Add(a, uint32(W)+32))
	ql = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dp)+8))))
	if ql == 0 {
		goto b
	}
	qm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(aF)>>6)&16380-192)))))
	if int32(uint32(qm)>>(uint(int32(uint32(aF)>>3))%32))&1 != 0 {
		dq = W
		goto ar
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+16)))
	if qn == 1 {
		goto ey
	}
ez:
	qs = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(aF&-4096)+4)))
	qu = *(*int32)(unsafe.Add(a, uint32(qt<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, qs, aF, qu)
	a = m.M
	b = m.StepsLeft
	lC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(lC) < 18446743571198377984 {
		goto b
	}
	dq = base.I32_wrap_i64(lC) & -1048576
ar:
	iE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if iE == 0 {
		goto b
	}
	j = iE
	goto a2
ey:
	qo = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+68))
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq+172)))
	if qp != qr {
		dq = W
		goto ar
	}
	goto ez
a3:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto b
a4:
	bp = iF
	goto a5
a6:
	iM = int32(1) << (uint(iL) % 32)
	goto a7
as:
	if uint32(dw) < 2 {
		goto b
	}
	if dw&1 != 0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
eB:
	qB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iY = 1
	iZ = qB - iY
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = iZ
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	qD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if qD != 0 {
		goto eC
	}
	bq = 0
eD:
	if base.B2i32(uint32(bq) < 5)|base.B2i32(uint32(int32(uint32(bq)>>2)) < uint32(iZ)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	qE = Fn1135(m, j, int32(uint32(bq)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
a8:
	qy = *(*int32)(unsafe.Add(a, uint32(iJ+iN)))
	if qy == dr {
		dw = ds
		dx = iK
		goto as
	}
	goto a9
bb:
	qz = *(*int32)(unsafe.Add(a, uint32(iN+dv<<2)))
	if qz == dr {
		dw = du
		dx = iT
		goto as
	}
	goto bc
eA:
	iX = 1
	*(*int32)(unsafe.Add(a, uint32(dx))) = iX
	qA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = qA + iX
	goto eB
eC:
	bq = iY << (uint(32-qC) % 32)
	goto eD
bd:
	qJ = *(*int32)(unsafe.Add(a, uint32(br)+4))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+68))
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL+172)))
	if qK != qM {
		goto l
	}
	goto N
	goto N
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cH, d, c, a7, ge, cI, gf, cJ, a8, cK, ao, X, ap, gg, a9, gh int32
	var J, aq, gi, ba, gj, gk, cL, l, bb, K, gl, cM, cN, ar, gm, gn int32
	var gp, cO, bc, gq, Y, as, gr, bd, gs, gt, gu, gv, gw, gx, gy, gz int32
	var gA, cP, gB, cQ, be, gC, gD, cR, cS, at, bf, cT, cU, gE, gF, cV int32
	var e, au, t, cW, bg, L, cX, gG, gH, cY, bh, bi, bj, cZ, gI, gJ int32
	var gK, gL, gM, c0, bk, c1, c2, bl, bm, bn, av, bo, gN, c3, bp, gO int32
	var bq, Z, gP, k, aa, gQ, br, c4, gR, c5, c6, gS, bs, gT, ab, c7 int32
	var bt, c8, c9, gU, gV, da, gW, gX, gY, gZ, o, g0, bu, db, dc, g1 int32
	var dd, g2, bv, de, df, g3, g4, dg, dh, g5, aw, bw, di, g6, bx, g7 int32
	var p, g8, dj, dk, by, dl, dm, g9, f, ax, u, dn, bz, N, do, ha int32
	var hb, dp, bA, bB, bC, dq, hc, hd, he, hf, hg, dr, hh, ay, hi, hj int32
	var hk, ds, bD, hl, hm, q, v, bE, az, hn, bF, dt, du, aA, O, dv int32
	var dw, ho, hp, hq, hr, bG, dx, dy, dz, dA, dB, bH, dC, dD, hs, dE int32
	var dF, dG, w, bI, x, ht, dH, dI, hu, bJ, dJ, hv, ac, aB, hw, bK int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, dK, hG, dL, dM, dN, dO, dP int32
	var hH, aC, bL, aD, hI, dQ, dR, bM, dS, dT, P, hJ, hK, dU, ad, bN int32
	var bO, ae, dV, hL, aE, r, dW, s, aF, hM, dX, aG, bP, aH, hN, dY int32
	var aI, bQ, aJ, hO, bR, aK, bS, aL, hP, dZ, d0, y, z, af, d1, hQ int32
	var aM, bT, hR, d2, d3, d4, d5, bU, d6, bV, Q, R, aN, d7, hS, d8 int32
	var d9, aO, bW, ea, bX, eb, ec, hT, g, aP, A, ed, bY, S, ee, hU int32
	var hV, ef, bZ, b0, b1, eg, hW, hX, hY, hZ, h0, eh, b2, ei, b3, h1 int32
	var b4, ej, ek, h2, h, aQ, B, el, b5, T, em, h3, h4, en, b6, b7 int32
	var b8, eo, h5, h6, h7, h8, h9, ia, aR, ib, ic, ep, id, b9, eq, er int32
	var es, et, eu, ev, aS, U, ew, ex, ie, ig, ey, ih, ii, ca, ez, eA int32
	var eB, eC, cb, eD, eE, ij, eF, eG, C, cc, D, ik, eH, eI, il, cd int32
	var eJ, im, ag, aT, in, ce, io, ip, iq, ir, is, it, iu, iv, iw, eK int32
	var ix, eL, eM, eN, eO, eP, iy, aU, cf, aV, iz, eQ, eR, cg, eS, eT int32
	var iA, iB, ah, aW, ai, eU, iC, aX, eV, eW, eX, eY, eZ, aY, e0, iD int32
	var e1, e2, ch, ci, e3, cj, e4, e5, iE, i, aZ, E, e6, ck, V, e7 int32
	var iF, iG, e8, cl, cm, cn, e9, iH, iI, iJ, iK, iL, fa, co, fb, cp int32
	var iM, cq, fc, fd, iN, j, a0, F, fe, cr, W, ff, iO, iP, fg, cs int32
	var ct, cu, fh, iQ, iR, iS, iT, iU, iV, a1, iW, iX, fi, cv, cw, G int32
	var iY, fj, fk, iZ, cx, fl, i0, aj, a2, i1, cy, i2, i3, i4, i5, i6 int32
	var i7, i8, i9, ja, fm, jb, fn, fo, fp, fq, fr, jc, fs, ft, cz, H int32
	var jd, fu, fv, je, cA, fw, jf, ak, a3, jg, cB, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, fx, jq, fy, fz, fA, fB, fC, jr, fD, fE, fF, fG int32
	var I, fH, js, jt, ju, fI, jv, fJ, jw, fK, jx, cC, cD, fL, jy, fM int32
	var fN, jz, fO, jA, jB, cE, al, jC, fP, jD, fQ, jE, jF, fR, a4, fS int32
	var am, cF, fT, fU, an, fV, jG, jH, fW, a5, fX, fY, jI, fZ, cG, f0 int32
	var f1, jJ, jK, f2, f3, f4, n, jL, jM, jN, jO, f5, f6, f7, f8, jP int32
	var a6, jQ int32
	var f9, ga, gb, gc, gd, jR int64
	cH = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ge&16 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	cJ = Fn5955(m, a7, l0)
	a = m.M
	b = m.StepsLeft
	a8 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cK
	if cJ == 0 {
		goto R
	}
	ao = a8
	X = d + -36
S:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gg&16 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	a9 = Fn5955(m, ap, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gh
	if a9 != 0 {
		J = a9
		goto D
	}
	n = 0
a:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f5 = jO
	f6 = n
	f7 = jN
U:
	*(*int32)(unsafe.Add(a, uint32(f7))) = f5
	m.G0 = c - -64
	m.StepsLeft = b
	return f6
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616148
	base.Wasm_trap_unreachable()
	for {
	}
V:
	f8 = 0
	jP = m.G0
	a6 = jP - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = f8
	*(*int32)(unsafe.Add(a, uint32(a6))) = f8
	m.StepsLeft = b - 1
	jQ = Fn10873(m, 8584077, a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = jQ
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591587
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616148
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591587
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aq == 0 {
		goto Z
	}
	if base.B2i32(aq != 1)|base.B2i32(uint32(l3) < 2147483647) == 0 {
		goto aa
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if cv == 0 {
		goto ab
	}
	fs = 0
	m.StepsLeft = b - 1
	ft = Fn2007(m, fi, J, fs)
	a = m.M
	b = m.StepsLeft
	if ft == -1 {
		goto ac
	}
	m.StepsLeft = b - 1
	fD = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	fE = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fD
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fF
	if fD != 0 {
		goto ad
	}
	f2 = fF
	f3 = fs
	f4 = fE
ae:
	*(*int32)(unsafe.Add(a, uint32(f4))) = f2
	n = f3
	goto a
R:
	f5 = cK
	f6 = 0
	f7 = a8
	goto U
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	cI = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cI
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gf
	ao = cI
	X = d + -36
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(ao))) = d + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -44
	J = ap
	goto D
Z:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	if ba == 0 {
		goto af
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cL = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[4])))
	if uint32(l3) < uint32(ba) {
		goto ag
	}
	l = ba
ah:
	bb = 0
	m.StepsLeft = b - 1
	K = Fn1181(m, l0, l, bb, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gl
	if K == bb {
		ay = 0
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cN = cM - 16
	ar = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+1)))
	if gn&4 != 0 {
		goto ai
	}
	if uint32(ar) < uint32(l) {
		goto aj
	}
ak:
	if l3 == 0 {
		goto m
	}
	bl = 0
	bm = bl
	bn = bl
	av = bl
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if c3&64 != 0 {
		goto am
	}
	bp = gN
an:
	if c3&1024 != 0 {
		goto ao
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp+bn))))
	if uint32(bq) < 256 {
		dj = bq
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1312)))
	if gP != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	g7 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	p = g7
n:
	if p == 0 {
		goto aq
	}
	g8 = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(g8))
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1
	by = p
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(dm-16)))
	*(*int64)(unsafe.Add(a, uint32(bm+dm))) = base.I64_extend_i32_u(by) | -489626271744
	f = *(*int32)(unsafe.Add(a, uint32(by&-1048576)))
	if f != 0 {
		goto as
	}
at:
	dr = av + 1
	if l != dr {
		bm = bm + 8
		bn = bn + 2
		av = dr
		goto al
	}
m:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ay = hh
l:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	n = ay
	goto a
af:
	m.StepsLeft = b - 1
	gj = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	n = gj
	goto a
ag:
	l = l3
	goto ah
ai:
	if uint32(l) < uint32(ar) {
		goto au
	}
	cQ = cN
av:
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = l
	if l3 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gC = *(*int32)(unsafe.Add(a, uint32(be)+8))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if gD&64 != 0 {
		goto aw
	}
	cR = gC
ax:
	cS = 0
	at = cS
	bf = cS
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(cU-16)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(cR+at))))
	cV = *(*int32)(unsafe.Add(a, uint32(cL+16384+gF<<2)))
	*(*int64)(unsafe.Add(a, uint32(cU+bf))) = base.I64_extend_i32_u(cV) | -489626271744
	e = *(*int32)(unsafe.Add(a, uint32(cV&-1048576)))
	if e != 0 {
		goto az
	}
aA:
	c0 = at + 1
	if l != c0 {
		at = c0
		bf = bf + 8
		goto ay
	}
	goto m
au:
	gp = m.G1
	cO = ar - l
	bc = l << 3
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f9 = *(*int64)(unsafe.Add(a, uint32(gq+bc)))
	if uint64(f9) < 18446743571198377984 {
		goto b
	}
	Y = base.I32_wrap_i64(f9)
	as = Y & -1048576
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if gr != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(as)+32))
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)+8))))
	if gs == 0 {
		goto b
	}
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as+int32(uint32(Y)>>6)&16380-192)))))
	if int32(uint32(gt)>>(uint(int32(uint32(Y)>>3))%32))&1 != 0 {
		goto b
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+16)))
	if gu == 1 {
		goto aC
	}
aD:
	gy = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(Y&-4096)+4)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gy, Y, gA)
	a = m.M
	b = m.StepsLeft
b:
	cP = cO - 1
	if cP != 0 {
		cO = cP
		bc = bc + 8
		goto aB
	}
	gB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cQ = gB - 16
	goto av
aC:
	gv = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+68))
	gx = *(*int32)(unsafe.Add(a, uint32(gp+172)))
	if gw != gx {
		goto b
	}
	goto aD
aw:
	cR = be + 8
	goto ax
az:
	au = 1
	t = at + int32(uint32(gE)>>21)
	cW = *(*int32)(unsafe.Add(a, uint32(e)+188))
	bg = cT | au
	if cW != bg {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(t) < uint32(L) {
		goto aE
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+196))
	cY = gH + L
	if uint32(cY) < uint32(t) {
		goto o
	}
	bh = t + au
	bi = cY
aF:
	if uint32(t) < uint32(L) {
		goto aG
	}
	bj = L
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = bj
	if uint32(bh) < uint32(bi) {
		goto aI
	}
	cZ = bh
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = cZ - bj
aK:
	goto aA
o:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if gI != 1 {
		goto p
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bg&-1048576)))
	if gJ != 0 {
		goto p
	}
	if cW != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = bg
	gL = *(*int32)(unsafe.Add(a, uint32(e)+172))
	gM = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(gL) < uint32(gM) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
p:
	goto aK
aE:
	cX = t + au
	if uint32(cX) < uint32(L) {
		goto o
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bh = cX
	bi = gG + L
	goto aF
aG:
	bj = t
	goto aH
aI:
	cZ = bi
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	gK = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		goto aN
	}
	goto aM
aj:
	bk = cM + ar<<3
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bk))) = -506806140927
	c1 = bk + 8
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if c1 != c2+l<<3 {
		bk = c1
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c2-12))) = l
	goto ak
am:
	bp = bo + 8
	goto an
F:
	dk = *(*int32)(unsafe.Add(a, uint32(cL+16384+dj<<2)))
	if dk != 0 {
		by = dk
		goto ar
	}
	ay = 0
	goto l
ao:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bp+av))))
	dj = gO
	goto F
ap:
	k = Z + 1448
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	c4 = br + 24
	if uint32(c4) <= uint32(gQ) {
		goto aP
	}
	bs = 2
	gT = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	c7 = Fn3680(m, ab)
	a = m.M
	b = m.StepsLeft
	if c7 == 99 {
		goto aQ
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if gW != 0 {
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, gX+832, c7)
	a = m.M
	b = m.StepsLeft
	gY = *(*int32)(unsafe.Add(a, _consts[5]))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gT+gY))))
	if gZ != 1 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	db = bu + 8
	dc = bu + 24
	if uint32(dc) <= uint32(g0) {
		goto aR
	}
	m.StepsLeft = b - 1
	g2 = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if g2 != 99 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	de = bv + 8
	df = bv + 24
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(g3) < uint32(df) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	*(*int32)(unsafe.Add(a, uint32(bv))) = bs | k
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dg = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dg
	if dg != 200 {
		aw = de
		goto i
	}
	dh = de
aS:
	bw = o
	di = dh
aT:
	g6 = *(*int32)(unsafe.Add(a, uint32(bw)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g6
	*(*int32)(unsafe.Add(a, uint32(bw)+156)) = k
	bx = di
G:
	p = bx
	goto n
aP:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c4
	*(*int32)(unsafe.Add(a, uint32(br))) = k | 2
	gR = *(*int32)(unsafe.Add(a, uint32(Z)+1464))
	c5 = gR + 1
	*(*int32)(unsafe.Add(a, uint32(Z)+1464)) = c5
	c6 = br + 8
	if c5 != 200 {
		p = c6
		goto n
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aa)+156))
	*(*int32)(unsafe.Add(a, uint32(Z)+1456)) = gS
	*(*int32)(unsafe.Add(a, uint32(aa)+156)) = k
	p = c6
	goto n
i:
	bx = aw
	goto G
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	c8 = bt + 8
	c9 = bt + 24
	gU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(gU) < uint32(c9) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs | k
	gV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	da = gV + 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = da
	if da != 200 {
		aw = c8
		goto i
	}
	bw = ab
	di = c8
	goto aT
aU:
	bx = 0
	goto G
h:
	m.StepsLeft = b - 1
	g5 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	aw = g5
	goto i
aR:
	*(*int32)(unsafe.Add(a, uint32(o))) = dc
	*(*int32)(unsafe.Add(a, uint32(bu))) = bs | k
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dd = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dd
	if dd == 200 {
		dh = db
		goto aS
	}
	aw = db
	goto i
aq:
	ay = 0
	goto l
as:
	ax = 1
	u = av + int32(uint32(g9)>>21)
	dn = *(*int32)(unsafe.Add(a, uint32(f)+188))
	bz = dl | ax
	if dn != bz {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(u) < uint32(N) {
		goto aV
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)+196))
	dp = hb + N
	if uint32(dp) < uint32(u) {
		goto q
	}
	bA = u + ax
	bB = dp
aW:
	if uint32(u) < uint32(N) {
		goto aX
	}
	bC = N
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bC
	if uint32(bA) < uint32(bB) {
		goto aZ
	}
	dq = bA
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = dq - bC
a1:
	goto at
q:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if hc != 1 {
		goto r
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bz&-1048576)))
	if hd != 0 {
		goto r
	}
	if dn != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = bz
	hf = *(*int32)(unsafe.Add(a, uint32(f)+172))
	hg = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(hf) < uint32(hg) {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
r:
	goto a1
aV:
	do = u + ax
	if uint32(do) < uint32(N) {
		goto q
	}
	ha = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bA = do
	bB = ha + N
	goto aW
aX:
	bC = u
	goto aY
aZ:
	dq = bB
	goto a0
a4:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	he = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if he == 0 {
		goto a4
	}
	goto a3
aa:
	hk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	if ds&64 != 0 {
		goto a5
	}
	bD = hk
a6:
	if ds&1024 != 0 {
		goto a7
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	q = hm
a8:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if bE&1024 != 0 {
		goto a9
	}
	ep = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ep != 0 {
		goto ba
	}
bb:
	cc = 0
	m.StepsLeft = b - 1
	D = Fn1181(m, l0, 1, cc, cc)
	a = m.M
	b = m.StepsLeft
	if D == cc {
		goto H
	}
	ik = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eH = ik - 16
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if 2 <= uint32(eI) {
		goto bc
	}
	eL = eH
bd:
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = 1
	eM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(eM))) = base.I64_extend_i32_u(eN) | -489626271744
	eO = *(*int32)(unsafe.Add(a, uint32(eN&-1048576)))
	if eO == 0 {
		goto H
	}
	eP = 1
	iy = *(*int32)(unsafe.Add(a, uint32(eM-16)))
	m.StepsLeft = b - 1
	Fn1174(m, eO, D, eP, int32(uint32(iy)>>21), eP)
	a = m.M
	b = m.StepsLeft
H:
	n = D
	goto a
a5:
	bD = J + 8
	goto a6
a7:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	q = hl
	goto a8
a9:
	if 255 < uint32(q&65535) {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if az == 0 {
		goto I
	}
	hn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bE&64 != 0 {
		goto be
	}
	bF = hn
bf:
	dt = az & 3
	du = 0
	if 4 <= uint32(az) {
		goto bg
	}
	dA = bF
	dB = du
bh:
	bH = dA
	dC = dt
	dD = dB
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	dE = dD + base.B2i32(hs == q&255)
	dF = 1
	dG = dC - dF
	if dG != 0 {
		bH = bH + dF
		dC = dG
		dD = dE
		goto bi
	}
	w = dE
bj:
	if w != 0 {
		goto bk
	}
I:
	bI = 0
	m.StepsLeft = b - 1
	x = Fn1181(m, l0, 1, bI, bI)
	a = m.M
	b = m.StepsLeft
	if x == bI {
		goto J
	}
	ht = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dH = ht - 16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if 2 <= uint32(dI) {
		goto bl
	}
	dL = dH
bm:
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = 1
	dM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = base.I64_extend_i32_u(dN) | -489626271744
	dO = *(*int32)(unsafe.Add(a, uint32(dN&-1048576)))
	if dO == 0 {
		goto J
	}
	dP = 1
	hH = *(*int32)(unsafe.Add(a, uint32(dM-16)))
	m.StepsLeft = b - 1
	Fn1174(m, dO, x, dP, int32(uint32(hH)>>21), dP)
	a = m.M
	b = m.StepsLeft
J:
	n = x
	goto a
bk:
	aC = 0
	bL = w + 1
	m.StepsLeft = b - 1
	aD = Fn1181(m, l0, bL, aC, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aD
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hI
	if aD == aC {
		aR = aC
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ-12)))
	if uint32(dR) <= uint32(w) {
		goto bn
	}
bo:
	P = base.I32_extend8_s(q)
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	dU = 0
	ad = dU
	bN = dU
	bO = cH
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dV&1024 == 0 {
		goto Y
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if dV&64 != 0 {
		goto bq
	}
	aE = hL
br:
	r = aE + ad
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = dW - ad
	aF = 0
	if base.B2i32(r&3 == aF)|base.B2i32(s == aF) == aF {
		goto bs
	}
	y = r
	z = s
	af = base.B2i32(s != aF)
j:
	if af == 0 {
		goto K
	}
	d1 = P & 255
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(d1 == hQ)|base.B2i32(uint32(z) < 4) == 0 {
		goto bt
	}
	d6 = y
	bV = z
bu:
	if bV == 0 {
		goto K
	}
	Q = d6
	R = bV
c:
	aN = Q
	d7 = R
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if P&255 == hS {
		goto bw
	}
	d8 = 1
	d9 = d7 - d8
	if d9 != 0 {
		aN = aN + d8
		d7 = d9
		goto bv
	}
K:
	aO = 0
bx:
	if base.B2i32(aO == 0)|base.B2i32(aO == dW+aE) != 0 {
		goto X
	}
	bW = 0
	ea = aO - aE
	m.StepsLeft = b - 1
	bX = Fn5972(m, l0, ae, ad, ea-ad, bW)
	a = m.M
	b = m.StepsLeft
	if bX == bW {
		aR = bW
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(ec-16)))
	*(*int64)(unsafe.Add(a, uint32(bN+ec))) = base.I64_extend_i32_u(bX) | -489626271744
	g = *(*int32)(unsafe.Add(a, uint32(bX&-1048576)))
	if g != 0 {
		goto by
	}
bz:
	eh = 1
	b2 = ea + eh
	ei = bO + eh
	if w != ei {
		ad = b2
		bN = bN + 8
		bO = ei
		goto bp
	}
	b3 = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	b4 = Fn5972(m, l0, h1, b2, hK-b2, b3)
	a = m.M
	b = m.StepsLeft
	if b4 == b3 {
		aR = b3
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(ek-16)))
	*(*int64)(unsafe.Add(a, uint32(ek+w<<3))) = base.I64_extend_i32_u(b4) | -489626271744
	h = *(*int32)(unsafe.Add(a, uint32(b4&-1048576)))
	if h != 0 {
		goto bA
	}
bB:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aR = ia
s:
	ib = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ib))) = ic
	n = aR
	goto a
be:
	bF = v + 8
	goto bf
bg:
	aA = q & 255
	O = bF
	dv = az & -4
	dw = du
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	bG = dw + base.B2i32(ho == aA) + base.B2i32(hp == aA) + base.B2i32(hq == aA) + base.B2i32(hr == aA)
	dx = 4
	dy = O + dx
	dz = dv - dx
	if dz != 0 {
		O = dy
		dv = dz
		dw = bG
		goto bC
	}
	if dt == 0 {
		w = bG
		goto bj
	}
	dA = dy
	dB = bG
	goto bh
bl:
	hu = m.G1
	bJ = 8
	dJ = dI - 1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ga = *(*int64)(unsafe.Add(a, uint32(hv+bJ)))
	if uint64(ga) < 18446743571198377984 {
		goto d
	}
	ac = base.I32_wrap_i64(ga)
	aB = ac & -1048576
	hw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if hw != 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	hx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)+8))))
	if hx == 0 {
		goto d
	}
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(ac)>>6)&16380-192)))))
	if int32(uint32(hy)>>(uint(int32(uint32(ac)>>3))%32))&1 != 0 {
		goto d
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	if hz == 1 {
		goto bE
	}
bF:
	hD = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ac&-4096)+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, hD, ac, hF)
	a = m.M
	b = m.StepsLeft
d:
	dK = dJ - 1
	if dK != 0 {
		bJ = bJ + 8
		dJ = dK
		goto bD
	}
	hG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dL = hG - 16
	goto bm
bE:
	hA = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+68))
	hC = *(*int32)(unsafe.Add(a, uint32(hu+172)))
	if hB != hC {
		goto d
	}
	goto bF
bn:
	bM = dQ + dR<<3
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bM))) = -506806140927
	dS = bM + 8
	dT = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if dS != dT+bL<<3 {
		bM = dS
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dT-12))) = bL
	goto bo
bq:
	aE = ae + 8
	goto br
bs:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if hM == P&255 {
		goto bH
	}
	dX = 1
	aG = s - dX
	bP = 0
	aH = r + dX
	if base.B2i32(aH&3 == bP)|base.B2i32(aG == bP) != 0 {
		y = aH
		z = aG
		af = base.B2i32(aG != bP)
		goto j
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if hN == P&255 {
		Q = aH
		R = aG
		goto c
	}
	dY = 2
	aI = s - dY
	bQ = 0
	aJ = r + dY
	if base.B2i32(aJ&3 == bQ)|base.B2i32(aI == bQ) != 0 {
		y = aJ
		z = aI
		af = base.B2i32(aI != bQ)
		goto j
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if hO == P&255 {
		Q = aJ
		R = aI
		goto c
	}
	bR = 3
	aK = s - bR
	bS = 0
	aL = r + bR
	if base.B2i32(aL&bR == bS)|base.B2i32(aK == bS) != 0 {
		y = aL
		z = aK
		af = base.B2i32(aK != bS)
		goto j
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if hP == P&255 {
		Q = aL
		R = aK
		goto c
	}
	dZ = 4
	d0 = s - dZ
	y = r + dZ
	z = d0
	af = base.B2i32(d0 != 0)
	goto j
bH:
	Q = r
	R = s
	goto c
bt:
	aM = y
	bT = z
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aM)))
	d2 = hR ^ d1*16843009
	d3 = -2139062144
	if (16843008-d2|d2)&d3 != d3 {
		Q = aM
		R = bT
		goto c
	}
	d4 = 4
	d5 = aM + d4
	bU = bT - d4
	if 3 < uint32(bU) {
		aM = d5
		bT = bU
		goto bI
	}
	d6 = d5
	bV = bU
	goto bu
bw:
	aO = aN
	goto bx
by:
	aP = 1
	A = bO + int32(uint32(hT)>>21)
	ed = *(*int32)(unsafe.Add(a, uint32(g)+188))
	bY = eb | aP
	if ed != bY {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(A) < uint32(S) {
		goto bJ
	}
	hV = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ef = hV + S
	if uint32(ef) < uint32(A) {
		goto t
	}
	bZ = A + aP
	b0 = ef
bK:
	if uint32(A) < uint32(S) {
		goto bL
	}
	b1 = S
bM:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = b1
	if uint32(bZ) < uint32(b0) {
		goto bN
	}
	eg = bZ
bO:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = eg - b1
bP:
	goto bz
t:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if hW != 1 {
		goto u
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bY&-1048576)))
	if hX != 0 {
		goto u
	}
	if ed != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = bY
	hZ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	h0 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(hZ) < uint32(h0) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
u:
	goto bP
bJ:
	ee = A + aP
	if uint32(ee) < uint32(S) {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bZ = ee
	b0 = hU + S
	goto bK
bL:
	b1 = A
	goto bM
bN:
	eg = b0
	goto bO
bS:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	hY = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if hY == 0 {
		goto bS
	}
	goto bR
bA:
	aQ = 1
	B = int32(uint32(h2)>>21) + w
	el = *(*int32)(unsafe.Add(a, uint32(h)+188))
	b5 = ej | aQ
	if el != b5 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(B) < uint32(T) {
		goto bT
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	en = h4 + T
	if uint32(en) < uint32(B) {
		goto v
	}
	b6 = B + aQ
	b7 = en
bU:
	if uint32(B) < uint32(T) {
		goto bV
	}
	b8 = T
bW:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = b8
	if uint32(b6) < uint32(b7) {
		goto bX
	}
	eo = b6
bY:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = eo - b8
bZ:
	goto bB
v:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if h5 != 1 {
		goto w
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b5&-1048576)))
	if h6 != 0 {
		goto w
	}
	if el != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = b5
	h8 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(h8) < uint32(h9) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
w:
	goto bZ
bT:
	em = B + aQ
	if uint32(em) < uint32(T) {
		goto v
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	b6 = em
	b7 = h3 + T
	goto bU
bV:
	b8 = B
	goto bW
bX:
	eo = b7
	goto bY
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
	h7 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if h7 == 0 {
		goto b2
	}
	goto b1
b3:
	aU = 0
	cf = C + 1
	m.StepsLeft = b - 1
	aV = Fn1181(m, l0, cf, aU, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aV
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = iz
	if aV == aU {
		a1 = aU
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ-12)))
	if uint32(eR) <= uint32(C) {
		goto b4
	}
b5:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	ah = 0
	aW = cH
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eU&1024 != 0 {
		goto W
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if eU&64 != 0 {
		goto b7
	}
	aX = iC
b8:
	eV = 1
	eW = ah << (uint(eV) % 32)
	eX = aX + eW
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eZ = eY << (uint(eV) % 32)
	if ah == eY {
		ch = eX
		goto L
	}
	aY = eX
	e0 = eZ - eW
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if iD == q&65535 {
		ch = aY
		goto L
	}
	e1 = 2
	e2 = e0 - e1
	if e2 != 0 {
		aY = aY + e1
		e0 = e2
		goto b9
	}
	goto E
ba:
	id = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bE&64 != 0 {
		goto ca
	}
	b9 = id
cb:
	eq = 1
	er = (ep - eq) & 2147483647
	es = er + eq
	et = 3
	eu = es & et
	ev = 0
	if uint32(et) <= uint32(er) {
		goto cc
	}
	eB = b9
	eC = ev
cd:
	cb = eB
	eD = eu
	eE = eC
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	eF = eE + base.B2i32(ij == q&65535)
	eG = eD - 1
	if eG != 0 {
		cb = cb + 2
		eD = eG
		eE = eF
		goto ce
	}
	C = eF
cf:
	if C != 0 {
		goto b3
	}
	goto bb
ca:
	b9 = v + 8
	goto cb
cc:
	aS = q & 65535
	U = b9
	ew = ev
	ex = es & -4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(U+2))))
	ey = 4
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(U+ey))))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(U+6))))
	ca = ew + base.B2i32(ie == aS) + base.B2i32(ig == aS) + base.B2i32(ih == aS) + base.B2i32(ii == aS)
	ez = U + 8
	eA = ex - ey
	if eA != 0 {
		U = ez
		ew = ca
		ex = eA
		goto cg
	}
	if eu == 0 {
		C = ca
		goto cf
	}
	eB = ez
	eC = ca
	goto cd
bc:
	il = m.G1
	cd = 8
	eJ = eI - 1
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gb = *(*int64)(unsafe.Add(a, uint32(im+cd)))
	if uint64(gb) < 18446743571198377984 {
		goto e
	}
	ag = base.I32_wrap_i64(gb)
	aT = ag & -1048576
	in = *(*int32)(unsafe.Add(a, uint32(aT)))
	if in != 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	io = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ce)+8))))
	if io == 0 {
		goto e
	}
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT+int32(uint32(ag)>>6)&16380-192)))))
	if int32(uint32(ip)>>(uint(int32(uint32(ag)>>3))%32))&1 != 0 {
		goto e
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	if iq == 1 {
		goto ci
	}
cj:
	iu = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ag&-4096)+4)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, iu, ag, iw)
	a = m.M
	b = m.StepsLeft
e:
	eK = eJ - 1
	if eK != 0 {
		cd = cd + 8
		eJ = eK
		goto ch
	}
	ix = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eL = ix - 16
	goto bd
ci:
	ir = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+68))
	it = *(*int32)(unsafe.Add(a, uint32(il+172)))
	if is != it {
		goto e
	}
	goto cj
k:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	n = a1
	goto a
b4:
	cg = eQ + eR<<3
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cg))) = -506806140927
	eS = cg + 8
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if eS != eT+cf<<3 {
		cg = eS
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(eT-12))) = cf
	goto b5
cl:
	cp = 0
	iM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	cq = Fn5972(m, l0, iM, co, iB-co, cp)
	a = m.M
	b = m.StepsLeft
	if cq == cp {
		a1 = cp
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(fd-16)))
	*(*int64)(unsafe.Add(a, uint32(fd+C<<3))) = base.I64_extend_i32_u(cq) | -489626271744
	j = *(*int32)(unsafe.Add(a, uint32(cq&-1048576)))
	if j != 0 {
		goto cm
	}
cn:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a1 = iV
	goto k
b7:
	aX = ai + 8
	goto b8
L:
	if ch == eZ+aX {
		goto E
	}
	ci = 0
	e3 = (ch - aX) >> 1
	m.StepsLeft = b - 1
	cj = Fn5972(m, l0, ai, ah, e3-ah, ci)
	a = m.M
	b = m.StepsLeft
	if cj == ci {
		a1 = ci
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(e5-16)))
	*(*int64)(unsafe.Add(a, uint32(e5+aW<<3))) = base.I64_extend_i32_u(cj) | -489626271744
	i = *(*int32)(unsafe.Add(a, uint32(cj&-1048576)))
	if i != 0 {
		goto co
	}
cp:
	fa = 1
	co = e3 + fa
	fb = aW + fa
	if fb != C {
		ah = co
		aW = fb
		goto b6
	}
	goto cl
co:
	aZ = 1
	E = int32(uint32(iE)>>21) + aW
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+188))
	ck = e4 | aZ
	if e6 != ck {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(E) < uint32(V) {
		goto cq
	}
	iG = *(*int32)(unsafe.Add(a, uint32(i)+196))
	e8 = iG + V
	if uint32(e8) < uint32(E) {
		goto x
	}
	cl = E + aZ
	cm = e8
cr:
	if uint32(E) < uint32(V) {
		goto cs
	}
	cn = V
ct:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = cn
	if uint32(cl) < uint32(cm) {
		goto cu
	}
	e9 = cl
cv:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = e9 - cn
cw:
	goto cp
x:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if iH != 1 {
		goto y
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ck&-1048576)))
	if iI != 0 {
		goto y
	}
	if e6 != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = ck
	iK = *(*int32)(unsafe.Add(a, uint32(i)+172))
	iL = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(iK) < uint32(iL) {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
y:
	goto cw
cq:
	e7 = E + aZ
	if uint32(e7) < uint32(V) {
		goto x
	}
	iF = *(*int32)(unsafe.Add(a, uint32(i)+196))
	cl = e7
	cm = iF + V
	goto cr
cs:
	cn = E
	goto ct
cu:
	e9 = cm
	goto cv
cz:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	iJ = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if iJ == 0 {
		goto cz
	}
	goto cy
cm:
	a0 = 1
	F = int32(uint32(iN)>>21) + C
	fe = *(*int32)(unsafe.Add(a, uint32(j)+188))
	cr = fc | a0
	if fe != cr {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(F) < uint32(W) {
		goto cA
	}
	iP = *(*int32)(unsafe.Add(a, uint32(j)+196))
	fg = iP + W
	if uint32(fg) < uint32(F) {
		goto z
	}
	cs = F + a0
	ct = fg
cB:
	if uint32(F) < uint32(W) {
		goto cC
	}
	cu = W
cD:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = cu
	if uint32(cs) < uint32(ct) {
		goto cE
	}
	fh = cs
cF:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = fh - cu
cG:
	goto cn
z:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if iQ != 1 {
		goto A
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cr&-1048576)))
	if iR != 0 {
		goto A
	}
	if fe != 0 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = a0
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = cr
	iT = *(*int32)(unsafe.Add(a, uint32(j)+172))
	iU = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(iT) < uint32(iU) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
A:
	goto cG
cA:
	ff = F + a0
	if uint32(ff) < uint32(W) {
		goto z
	}
	iO = *(*int32)(unsafe.Add(a, uint32(j)+196))
	cs = ff
	ct = iO + W
	goto cB
cC:
	cu = F
	goto cD
cE:
	fh = ct
	goto cF
cJ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	iS = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if iS == 0 {
		goto cJ
	}
	goto cI
ab:
	cw = 0
	m.StepsLeft = b - 1
	G = Fn1181(m, l0, 1, cw, cw)
	a = m.M
	b = m.StepsLeft
	if G == cw {
		goto M
	}
	iY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fj = iY - 16
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	if 2 <= uint32(fk) {
		goto cK
	}
	fn = fj
cL:
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = 1
	fo = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(fo))) = base.I64_extend_i32_u(fp) | -489626271744
	fq = *(*int32)(unsafe.Add(a, uint32(fp&-1048576)))
	if fq == 0 {
		goto M
	}
	fr = 1
	jc = *(*int32)(unsafe.Add(a, uint32(fo-16)))
	m.StepsLeft = b - 1
	Fn1174(m, fq, G, fr, int32(uint32(jc)>>21), fr)
	a = m.M
	b = m.StepsLeft
M:
	n = G
	goto a
cK:
	iZ = m.G1
	cx = 8
	fl = fk - 1
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gc = *(*int64)(unsafe.Add(a, uint32(i0+cx)))
	if uint64(gc) < 18446743571198377984 {
		goto f
	}
	aj = base.I32_wrap_i64(gc)
	a2 = aj & -1048576
	i1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if i1 != 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	i2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cy)+8))))
	if i2 == 0 {
		goto f
	}
	i3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2+int32(uint32(aj)>>6)&16380-192)))))
	if int32(uint32(i3)>>(uint(int32(uint32(aj)>>3))%32))&1 != 0 {
		goto f
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+16)))
	if i4 == 1 {
		goto cN
	}
cO:
	i8 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj&-4096)+4)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, i8, aj, ja)
	a = m.M
	b = m.StepsLeft
f:
	fm = fl - 1
	if fm != 0 {
		cx = cx + 8
		fl = fm
		goto cM
	}
	jb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fn = jb - 16
	goto cL
cN:
	i5 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+68))
	i7 = *(*int32)(unsafe.Add(a, uint32(iZ+172)))
	if i6 != i7 {
		goto f
	}
	goto cO
ac:
	cz = 0
	m.StepsLeft = b - 1
	H = Fn1181(m, l0, 1, cz, cz)
	a = m.M
	b = m.StepsLeft
	if H == cz {
		goto N
	}
	jd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = jd - 16
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if 2 <= uint32(fv) {
		goto cP
	}
	fy = fu
cQ:
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = 1
	fz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(fz))) = base.I64_extend_i32_u(fA) | -489626271744
	fB = *(*int32)(unsafe.Add(a, uint32(fA&-1048576)))
	if fB == 0 {
		goto N
	}
	fC = 1
	jr = *(*int32)(unsafe.Add(a, uint32(fz-16)))
	m.StepsLeft = b - 1
	Fn1174(m, fB, H, fC, int32(uint32(jr)>>21), fC)
	a = m.M
	b = m.StepsLeft
N:
	n = H
	goto a
cP:
	je = m.G1
	cA = 8
	fw = fv - 1
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gd = *(*int64)(unsafe.Add(a, uint32(jf+cA)))
	if uint64(gd) < 18446743571198377984 {
		goto g
	}
	ak = base.I32_wrap_i64(gd)
	a3 = ak & -1048576
	jg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if jg != 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)+8))))
	if jh == 0 {
		goto g
	}
	ji = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3+int32(uint32(ak)>>6)&16380-192)))))
	if int32(uint32(ji)>>(uint(int32(uint32(ak)>>3))%32))&1 != 0 {
		goto g
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+16)))
	if jj == 1 {
		goto cS
	}
cT:
	jn = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ak&-4096)+4)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, jn, ak, jp)
	a = m.M
	b = m.StepsLeft
g:
	fx = fw - 1
	if fx != 0 {
		cA = cA + 8
		fw = fx
		goto cR
	}
	jq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fy = jq - 16
	goto cQ
cS:
	jk = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+68))
	jm = *(*int32)(unsafe.Add(a, uint32(je+172)))
	if jl != jm {
		goto g
	}
	goto cT
ad:
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fG
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	js = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if fH == js {
		goto cU
	}
	fI = fH
cV:
	jv = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
	fJ = jv + fI<<3
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 669
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = d + -24
	jw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = jw + 1
cW:
	fK = d + -4
	jx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = 0
	cD = ft
	fL = jx
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	m.StepsLeft = b - 1
	fM = Fn5972(m, l0, fL, cC, cD-cC, jy)
	a = m.M
	b = m.StepsLeft
	if fM == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(fM) | -489626271744
	fN = 0
	m.StepsLeft = b - 1
	jz = Fn1173(m, l0, fK, d+-32)
	a = m.M
	b = m.StepsLeft
	if jz == fN {
		a4 = fN
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jA = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(jA-4)))
	if jB == l3 {
		a4 = fO
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = cD + aq
	if uint32(al+aq) <= uint32(cv) {
		goto cY
	}
cZ:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	m.StepsLeft = b - 1
	fQ = Fn5972(m, l0, cE, al, cv-al, jD)
	a = m.M
	b = m.StepsLeft
	if fQ == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(fQ) | -489626271744
	m.StepsLeft = b - 1
	jE = Fn1173(m, l0, fK, d+-32)
	a = m.M
	b = m.StepsLeft
	jF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if jE != 0 {
		goto c0
	}
	fR = 0
c1:
	a4 = fR
B:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fS == 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	cF = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	if cF == 0 {
		goto C
	}
	fT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	fU = cF << 3
	an = fT
	fV = fU
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = *(*int32)(unsafe.Add(a, uint32(an)))
	if jG != 669 {
		goto P
	}
	jH = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if jH != d+-24 {
		goto P
	}
	fW = an + 8
	if uint32(fW) < uint32(fT+fU) {
		goto c3
	}
	cG = cF
c4:
	if cG == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6]))) = cG - 1
C:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f2 = jK
	f3 = a4
	f4 = jJ
	goto ae
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto cW
cU:
	m.StepsLeft = b - 1
	jt = Fn11146(m, I+5184, 8)
	a = m.M
	b = m.StepsLeft
	if jt == 0 {
		goto c5
	}
	ju = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	fI = ju
	goto cV
O:
	a4 = 0
	goto B
cY:
	jC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fP = Fn2007(m, cE, jC, al)
	a = m.M
	b = m.StepsLeft
	if fP != -1 {
		cC = al
		cD = fP
		fL = cE
		goto cX
	}
	goto cZ
c0:
	fR = jF
	goto c1
P:
	f0 = 8
	f1 = fV - f0
	if f1 != 0 {
		an = an + f0
		fV = f1
		goto c2
	}
	goto C
c3:
	a5 = fW
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = 8
	jR = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(a5-fX))) = jR
	fY = a5 + fX
	jI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	fZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	if uint32(fY) < uint32(jI+fZ<<3) {
		a5 = fY
		goto c6
	}
	cG = fZ
	goto c4
}
func Fn3353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, dS, d, f, dT, dU, ap, bm, c, l, s, i, r, e, g int32
	var D, o, dV, dW, u, dX, dY, dZ, d0, v, bn, d1, bo, bp, bq, d2 int32
	var br, d3, d4, bs, d5, aq, d6, d7, ar, d8, bt, d9, ea, bu, eb, as int32
	var ec, ed, ac, ee, bv, ef, eg, p, q, bw, eh, ad, ei, ej, ek, bx int32
	var by, U, el, w, bz, em, bA, bB, bC, en, bD, eo, ep, bE, eq, at int32
	var er, es, au, et, bF, eu, ev, bG, ew, av, ex, ey, ae, bH, aw, ez int32
	var eA, eB, eC, bI, eD, eE, V, E, eF, eG, ax, F, ay, G, bJ, az int32
	var W, H, bK, I, bL, aA, bM, bN, bO, bP, bQ, eH, bR, bS, bT, eI int32
	var X, af, ag, bU, aB, eJ, J, bV, bW, aC, eK, bX, eL, aD, bY, eM int32
	var bZ, aE, eN, b0, b1, b2, b3, aF, eO, b4, eP, b5, b6, b7, x, eQ int32
	var b8, eR, b9, eS, eT, aG, eU, Y, ah, ai, ca, aH, eV, K, cb, cc int32
	var aI, eW, cd, eX, aJ, ce, eY, cf, aK, eZ, cg, ch, ci, cj, aL, e0 int32
	var ck, e1, cl, cm, cn, y, e2, co, e3, cp, e4, e5, cq, cr, L, cs int32
	var ct, cu, aM, cv, N, aN, aO, e6, aP, O, cw, cx, cy, aQ, cz, P int32
	var aR, aS, e7, aT, e8, e9, cA, cB, cC, fa, z, fb, fc, fd, fe, ff int32
	var cD, cE, cF, cG, aU, fg, fh, cH, cI, cJ, fi, A, fj, fk, fl, fm int32
	var fn, cK, cL, aV, fo, cM, cN, fp, aW, fq, fr, cO, fs, ft, fu, cP int32
	var fv, fw, fx, aj, cQ, fy, Z, ak, al, cR, aX, fz, Q, cS, cT, aY int32
	var fA, cU, fB, aZ, cV, fC, cW, a0, fD, cX, cY, cZ, c0, a1, fE, c1 int32
	var fF, c2, c3, c4, B, fG, c5, fH, c6, fI, c7, a2, a3, fJ, fK, c8 int32
	var c9, a4, da, db, dc, a5, a6, dd, R, a7, a8, fL, a9, de, ba, bb int32
	var bc, n, df, fM, aa, am, an, dg, bd, fN, S, dh, di, be, fO, dj int32
	var fP, bf, dk, fQ, dl, bg, fR, dm, dn, do, dp, bh, fS, dq, fT, dr int32
	var ds, dt, C, fU, du, fV, dv, fW, fX, fY, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, fZ, f0, dH, dI, dJ, j, k, dK, dL, dM, dN int32
	var f1, f2, bi, bj, ao, f3, f4, f5, f6, bk, dO, f7, f8, ab, f9, dP int32
	var t, dQ, ga, gb, gc, gd, ge, gf, gg, gh, gi, bl int32
	var dR int64
	h = l1
	T = 0
	dS = m.G0
	d = dS - 192
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	f = l0 - 948
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ap) < uint32(bm) {
		goto T
	}
	dM = T
	dN = T
U:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	f2 = f1 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(f2)
	if h != -1 {
		goto V
	}
	bi = dM
	bj = dN
	ao = 23
r:
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bk = Fn3179(m, f3, f4, f5, f6)
	a = m.M
	b = m.StepsLeft
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dO
	if bk == dO {
		goto a
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	f8 = f7 | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(f8)
	ab = 1
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+752))
	dP = (f9 + ab) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = dP
	t = f + dP<<5 + 624
	dR = base.I64_extend_i32_u(dU + int32(uint32(ap-dT)>>(uint(ab)%32)) - ab)
	if h != 96 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ao)
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = base.I64_extend_i32_u(gd+int32(uint32(ge-gf)>>1))<<32 | dR
	bl = ab
s:
	m.G0 = d + 192
	m.StepsLeft = b
	return bl
a:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	gi = gh | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(gi)
	bl = 0
	goto s
V:
	gg = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(gg)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 305, d, 1)
	a = m.M
	b = m.StepsLeft
	goto a
T:
	c = l0 + 8
	l = l0 + 4
	s = base.B2i32(h != 96)
	i = ap
	r = bm
	e = T
	g = T
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = D
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if h == o {
		bi = e
		bj = g
		ao = 23
		goto r
	}
	if 128 <= uint32(o) {
		goto Y
	}
	if o == 92 {
		goto Z
	}
	switch o - 10 {
	case 0, 3:
		goto aa
	default:
	}
	if s|base.B2i32(o != 36) != 0 {
		aj = o
		goto i
	}
	cP = 36
	if uint32(r) <= uint32(D) {
		aj = cP
		goto i
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if fv != 123 {
		aj = cP
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	bi = e
	bj = g
	ao = 22
	goto r
ab:
	dM = j
	dN = k
	goto U
b:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(dK) < uint32(dL) {
		i = dK
		r = dL
		e = j
		g = k
		goto X
	}
	goto ab
Y:
	if base.B2i32(o&64512 != 55296)|base.B2i32(uint32(r) <= uint32(D)) != 0 {
		u = o
		goto t
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if dV&64512 != 56320 {
		u = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	u = dW + o<<10 - 56613888
t:
	if u&-2 == 8232 {
		goto ac
	}
ad:
	d0 = m.G0
	v = d0 - 16
	m.G0 = v
	bn = u - 1114112
	if uint32(bn) <= 4293918719 {
		goto ae
	}
	d1 = int32(uint32(u)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(d1)
	bo = u&1023 | -9216
	bp = v + 12
af:
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(bo)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq == d2 {
		goto ag
	}
	bs = bq
ah:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = 1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+14)))
	*(*uint16)(unsafe.Add(a, uint32(d5+bs<<(uint(aq)%32)))) = uint16(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = d7 + aq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	if uint32(bn) < 4293918720 {
		ac = aq
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d8 == ar {
		goto ai
	}
	bu = ar
aj:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = 1
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(v)+12)))
	*(*uint16)(unsafe.Add(a, uint32(eb+bu<<(uint(as)%32)))) = uint16(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ed + as
	ac = as
j:
	m.G0 = v + 16
	if ac == 0 {
		goto a
	}
	j = e
	k = g
	goto b
ac:
	m.StepsLeft = b - 1
	dX = Fn11134(m, l, 952)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto a
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	dZ = dY & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(dZ)
	goto ad
ae:
	bo = u
	bp = v + 14
	goto af
ag:
	br = 0
	m.StepsLeft = b - 1
	d3 = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if d3 == br {
		ac = br
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = d4
	goto ah
ai:
	bt = 0
	m.StepsLeft = b - 1
	d9 = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if d9 == bt {
		ac = bt
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = ea
	goto aj
u:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	f0 = fZ | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(f0)
	if h == 96 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, F, 243, d+96)
	a = m.M
	b = m.StepsLeft
	goto a
al:
	if s == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, F, 243, d+48)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	if s == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, F, 243, d+80)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dw = fX + int32(uint32(p-fY)>>1) - 2
	if s == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, dw, 243, d+112)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if df == fM {
		goto ap
	}
	du = df
aq:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(fV+du<<(uint(dv)%32)))) = uint16(n)
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fW + dv
	j = e
	k = g
	goto b
k:
	dd = a6 | a5&255
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	a7 = R - 48
	a8 = 65535
	fL = base.B2i32(uint32(a7&a8) < 10)
	if fL|base.B2i32(uint32((R-97)&a8) < 6) == 0 {
		goto ar
	}
	a9 = dd << 4
	if uint32(a7&a8) < 10 {
		ba = a9
		bb = a7
		goto w
	}
	if uint32((R-65)&65535) < 26 {
		de = a9
		goto x
	}
	ba = a9
	bb = R - 87
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 12
	if uint32(cr) <= 9 {
		bc = cq
		goto y
	}
	if uint32((E-65)&65535) <= 25 {
		goto as
	}
	bc = E - 87
y:
	n = ba | bb&255 | bc<<12
	goto c
z:
	a5 = N - 55
	a6 = dc
	goto k
l:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c8 = fJ + int32(uint32(p-fK)>>1) - 2
	if s == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 8482838
	m.StepsLeft = b - 1
	Fn2623(m, l0, c8, 243, d+144)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 8
	n = a3 | a2&255
	goto c
A:
	a2 = P - 55
	a3 = c7
	goto m
i:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cQ == fy {
		goto au
	}
	c5 = cQ
av:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(fH+c5<<(uint(c6)%32)))) = uint16(aj)
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fI + c6
	j = e
	k = g
	goto b
aw:
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fx)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+16, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ax:
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fw)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+32, 1)
	a = m.M
	b = m.StepsLeft
	goto a
Z:
	if uint32(r) <= uint32(D) {
		goto ay
	}
	p = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if 128 <= uint32(q) {
		goto az
	}
	bH = q & 255
	switch bH - 98 {
	case 0:
		n = 8
		goto c
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 21:
		goto aA
	case 4:
		goto aB
	case 12:
		goto aC
	case 16:
		goto aD
	case 18:
		goto aE
	case 19:
		goto aF
	case 20:
		goto aG
	case 22:
		goto aH
	default:
	}
	switch bH - 10 {
	case 0:
		goto B
	default:
	case 3:
		goto aI
	}
aA:
	if q&120 != 48 {
		goto aJ
	}
	if uint32(r) <= uint32(p) {
		goto ax
	}
	cD = 48
	cE = q - cD
	cF = cE & 255
	cG = 0
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if base.B2i32(cF == cG)&base.B2i32(10 <= uint32((aU-cD)&65535)) == cG {
		goto aK
	}
aL:
	cK = cE & 255
	if aU&65528 != 48 {
		n = cK
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aV = cL + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fo) <= uint32(aV) {
		goto aw
	}
	cM = aU&7 | cK<<3
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if base.B2i32(cN&65528 != 48)|base.B2i32(4 <= uint32(cF)) != 0 {
		n = cM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cL + 4
	n = cN&7 | cM<<3
	goto c
ay:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	bv = 1
	ef = ee | bv
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ef)
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(eg)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+160, bv)
	a = m.M
	b = m.StepsLeft
	goto a
az:
	bw = d + 184
	*(*int32)(unsafe.Add(a, uint32(bw))) = q
	if q&64512 != 55296 {
		goto aM
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+100))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if uint32(ei) <= uint32(ad) {
		goto n
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ej&64512 != 56320 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = ad + 2
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bx = ek + q<<10 - 56613888
aN:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
n:
	by = 1
aO:
	if by == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if U == 10 {
		j = e
		k = g
		goto b
	}
	el = m.G0
	w = el - 16
	m.G0 = w
	bz = U - 1114112
	if uint32(bz) <= 4293918719 {
		goto aP
	}
	em = int32(uint32(U)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(em)
	bA = U&1023 | -9216
	bB = w + 12
aQ:
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(bA)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bC == en {
		goto aR
	}
	bE = bC
aS:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = 1
	er = int32(*(*uint16)(unsafe.Add(a, uint32(w)+14)))
	*(*uint16)(unsafe.Add(a, uint32(eq+bE<<(uint(at)%32)))) = uint16(er)
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = es + at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	if uint32(bz) < 4293918720 {
		ae = at
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if et == au {
		goto aT
	}
	bG = au
aU:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = 1
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	*(*uint16)(unsafe.Add(a, uint32(ew+bG<<(uint(av)%32)))) = uint16(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey + av
	ae = av
o:
	m.G0 = w + 16
	if ae != 0 {
		j = e
		k = g
		goto b
	}
	goto a
aM:
	if q&65534 != 8232 {
		goto n
	}
	m.StepsLeft = b - 1
	eh = Fn3293(m, l)
	a = m.M
	b = m.StepsLeft
	if eh != 0 {
		bx = 10
		goto aN
	}
	by = 0
	goto aO
aP:
	bA = U
	bB = w + 14
	goto aQ
aR:
	bD = 0
	m.StepsLeft = b - 1
	eo = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eo == bD {
		ae = bD
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = ep
	goto aS
aT:
	bF = 0
	m.StepsLeft = b - 1
	eu = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eu == bF {
		ae = bF
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = ev
	goto aU
aH:
	if uint32(r-p) < 4 {
		goto l
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	cw = O - 48
	cx = 65535
	cy = cw & cx
	if base.B2i32(uint32(cy) < 10)|base.B2i32(uint32((O-97)&cx) < 6) == 0 {
		goto aV
	}
	if uint32(cy) <= 9 {
		aQ = cw
		goto C
	}
	if 25 < uint32((O-65)&65535) {
		goto aW
	}
aX:
	aQ = O - 55
C:
	cz = aQ & 255
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	aR = P - 48
	aS = 65535
	e7 = base.B2i32(uint32(aR&aS) < 10)
	if e7|base.B2i32(uint32((P-97)&aS) < 6) == 0 {
		goto aY
	}
	aT = cz << 4
	if uint32(aR&aS) < 10 {
		a2 = aR
		a3 = aT
		goto m
	}
	if uint32((P-65)&65535) < 26 {
		c7 = aT
		goto A
	}
	a2 = P - 87
	a3 = aT
	goto m
aF:
	if uint32(r) <= uint32(p) {
		goto aZ
	}
	V = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = V
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if E == 123 {
		goto a0
	}
	cq = E - 48
	cr = cq & 65535
	if uint32(cr) < 10 {
		goto D
	}
	switch E - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
		goto h
	}
B:
	m.StepsLeft = b - 1
	eB = Fn11134(m, l, 952)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		j = e
		k = g
		goto b
	}
	goto a
aI:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+100))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if uint32(ez) <= uint32(aw) {
		goto E
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if eA != 10 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = aw + 2
E:
	goto B
aG:
	n = 11
	goto c
aE:
	n = 9
	goto c
aD:
	n = 13
	goto c
aC:
	n = 10
	goto c
aB:
	n = 12
	goto c
aZ:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	bI = 1
	eD = eC | bI
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(eD)
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(eE)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+128, bI)
	a = m.M
	b = m.StepsLeft
	goto a
a0:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ax = eF + int32(uint32(V-eG)>>1)
	F = ax - 3
	if uint32(r) <= uint32(V) {
		goto u
	}
	ay = i + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ay
	G = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if G == 125 {
		goto al
	}
	bJ = G - 48
	if uint32(bJ&65535) < 10 {
		az = bJ
		goto p
	}
	switch G - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a1
	default:
		dA = ay
		goto v
	}
p:
	W = ay
	H = az & 255
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(W) {
		goto u
	}
	bK = W + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bK
	I = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if I == 125 {
		goto a3
	}
	bL = I - 48
	if uint32(bL&65535) < 10 {
		aA = bL
		goto q
	}
	switch I - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a4
	default:
	}
	dA = W + 2
	goto v
a1:
	if !(91 <= uint32(G)) {
		az = G - 55
		goto p
	}
	az = G - 87
	goto p
a3:
	bQ = H - 1114112
	if uint32(bQ) <= 4293918719 {
		goto a5
	}
	eH = int32(uint32(H)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+184)) = uint16(eH)
	bR = H&1023 | -9216
	bS = d + 190
a6:
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(bR)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bT == eI {
		goto a7
	}
	b8 = bT
a8:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b9 = 1
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+184)))
	*(*uint16)(unsafe.Add(a, uint32(eR+b8<<(uint(b9)%32)))) = uint16(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = eT + b9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aG
	if uint32(bQ) < 4293918720 {
		j = e
		k = g
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if eU == aG {
		goto a9
	}
	co = aG
ba:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = 1
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+190)))
	*(*uint16)(unsafe.Add(a, uint32(e3+co<<(uint(cp)%32)))) = uint16(e4)
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e5 + cp
	j = e
	k = g
	goto b
bb:
	if s == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8520197
	m.StepsLeft = b - 1
	Fn2623(m, l0, ax, 573, d - -64)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	bM = H << 4
	if uint32(bM) < 1114112 {
		W = bK
		H = bM | aA&255
		goto a2
	}
	goto bb
a4:
	if !(uint32(I) <= 90) {
		aA = I - 87
		goto q
	}
	aA = I - 55
	goto q
bc:
	bN = e & 255
	if bN != 0 {
		goto bd
	}
	bO = ax
be:
	if bN != 0 {
		goto bf
	}
	bP = 3
bg:
	j = bP
	k = bO
	goto b
bd:
	bO = g
	goto be
bf:
	bP = e
	goto bg
a5:
	bR = H
	bS = d + 184
	goto a6
a7:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X == l0+24 {
		goto bh
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af == 0 {
		goto bi
	}
	if 536870911 < uint32(af) {
		goto bj
	}
	ag = 1
	bU = af << 2
	J = af<<(uint(ag)%32) | base.B2i32(uint32(ag) < uint32(ag<<(uint(0-base.I32_clz(bU-ag))%32)-bU))
F:
	if l0+24 == X {
		goto bk
	}
	b1 = 1
	b2 = J << (uint(b1) % 32)
	m.StepsLeft = b - 1
	b3 = Fn1064(m, X, b2)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		b6 = b3
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&1 == 0 {
		goto bl
	}
	b4 = aF & -2
	eP = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	m.StepsLeft = b - 1
	b5 = Fn5610(m, eP, 2, b2, X, b4)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		b6 = b5
		goto G
	}
	x = 0
d:
	if x == 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = eQ
	goto a8
bj:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&1 != 0 {
		goto bm
	}
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+74)) = uint8(eJ)
	x = 0
	goto d
bh:
	J = 64
	goto F
bi:
	J = 1
	goto F
bm:
	m.StepsLeft = b - 1
	Fn6732(m, aB&-2)
	a = m.M
	b = m.StepsLeft
	x = 0
	goto d
H:
	x = b7
	goto d
bk:
	bV = J << 1
	m.StepsLeft = b - 1
	bW = Fn1061(m, bV)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto bn
	}
	bZ = X
	aE = bW
bo:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = eN << 1
	if b0 != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE
	x = 1
	goto d
bn:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&1 == 0 {
		goto br
	}
	bX = aC & -2
	eL = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	aD = 0
	m.StepsLeft = b - 1
	bY = Fn5610(m, eL, aD, bV, aD, bX)
	a = m.M
	b = m.StepsLeft
	if bY == aD {
		b7 = 0
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = eM
	aE = bY
	goto bo
br:
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+73)) = uint8(eK)
	x = 0
	goto d
bp:
	base.MemoryCopy(m, aE, bZ, b0)
	goto bq
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b6
	b7 = b1
	goto H
bl:
	eO = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+73)) = uint8(eO)
	x = 0
	goto d
a9:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y == l0+24 {
		goto bs
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 0 {
		goto bt
	}
	if 536870911 < uint32(ah) {
		goto bu
	}
	ai = 1
	ca = ah << 2
	K = ah<<(uint(ai)%32) | base.B2i32(uint32(ai) < uint32(ai<<(uint(0-base.I32_clz(ca-ai))%32)-ca))
I:
	if l0+24 == Y {
		goto bv
	}
	ch = 1
	ci = K << (uint(ch) % 32)
	m.StepsLeft = b - 1
	cj = Fn1064(m, Y, ci)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		cm = cj
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&1 == 0 {
		goto bw
	}
	ck = aL & -2
	e1 = *(*int32)(unsafe.Add(a, uint32(ck)+112))
	m.StepsLeft = b - 1
	cl = Fn5610(m, e1, 2, ci, Y, ck)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		cm = cl
		goto J
	}
	y = 0
e:
	if y == 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	co = e2
	goto ba
bu:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&1 != 0 {
		goto bx
	}
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+74)) = uint8(eV)
	y = 0
	goto e
bs:
	K = 64
	goto I
bt:
	K = 1
	goto I
bx:
	m.StepsLeft = b - 1
	Fn6732(m, aH&-2)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto e
K:
	y = cn
	goto e
bv:
	cb = K << 1
	m.StepsLeft = b - 1
	cc = Fn1061(m, cb)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto by
	}
	cf = Y
	aK = cc
bz:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = eZ << 1
	if cg != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK
	y = 1
	goto e
by:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI&1 == 0 {
		goto bC
	}
	cd = aI & -2
	eX = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	aJ = 0
	m.StepsLeft = b - 1
	ce = Fn5610(m, eX, aJ, cb, aJ, cd)
	a = m.M
	b = m.StepsLeft
	if ce == aJ {
		cn = 0
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = eY
	aK = ce
	goto bz
bC:
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+73)) = uint8(eW)
	y = 0
	goto e
bA:
	base.MemoryCopy(m, aK, cf, cg)
	goto bB
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cm
	cn = ch
	goto K
bw:
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+73)) = uint8(e0)
	y = 0
	goto e
D:
	if uint32(r-V) < 6 {
		goto h
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	cs = L - 48
	ct = 65535
	cu = cs & ct
	if base.B2i32(uint32(cu) < 10)|base.B2i32(uint32((L-97)&ct) < 6) == 0 {
		goto bD
	}
	if uint32(cu) <= 9 {
		aM = cs
		goto L
	}
	if 25 < uint32((L-65)&65535) {
		goto bE
	}
bF:
	aM = L - 55
L:
	cv = aM & 255
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	aN = N - 48
	aO = 65535
	e6 = base.B2i32(uint32(aN&aO) < 10)
	if e6|base.B2i32(uint32((N-97)&aO) < 6) == 0 {
		goto bG
	}
	aP = cv << 4
	if uint32(aN&aO) < 10 {
		a5 = aN
		a6 = aP
		goto k
	}
	if uint32((N-65)&65535) < 26 {
		dc = aP
		goto z
	}
	a5 = N - 87
	a6 = aP
	goto k
bE:
	aM = L - 87
	goto L
bD:
	if uint32((L-65)&65535) <= 5 {
		goto bF
	}
	goto h
bG:
	if 5 < uint32((N-65)&65535) {
		goto h
	}
	dc = cv << 4
	goto z
aW:
	aQ = O - 87
	goto C
aV:
	if uint32((O-65)&65535) <= 5 {
		goto aX
	}
	goto l
aY:
	if 5 < uint32((P-65)&65535) {
		goto l
	}
	c7 = cz << 4
	goto A
aJ:
	if q&126 != 56 {
		goto bH
	}
	if s == 0 {
		goto bI
	}
	fa = m.G0
	z = fa - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fb)
	m.StepsLeft = b - 1
	fc = Fn2739(m, l0, z+4, 210, z+12)
	a = m.M
	b = m.StepsLeft
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if 3 <= uint32(fd) {
		goto bJ
	}
	m.G0 = z + 16
	if fc == 0 {
		goto a
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ff = fe | 24
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ff)
	n = q
	goto c
bH:
	n = q
	goto c
bI:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cA = e & 255
	if cA != 0 {
		goto bK
	}
	cB = e8 + int32(uint32(p-e9)>>1) - 2
bL:
	if cA != 0 {
		goto bM
	}
	cC = 5
bN:
	j = cC
	k = cB
	goto b
bK:
	cB = g
	goto bL
bM:
	cC = e
	goto bN
bJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if s == 0 {
		goto bO
	}
	fi = m.G0
	A = fi - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(fj)
	m.StepsLeft = b - 1
	fk = Fn2739(m, l0, A+4, 209, A+12)
	a = m.M
	b = m.StepsLeft
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if 3 <= uint32(fl) {
		goto bP
	}
	m.G0 = A + 16
	if fk == 0 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	fn = fm&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(fn)
	goto aL
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cH = e & 255
	if cH != 0 {
		goto bQ
	}
	cI = fg + int32(uint32(p-fh)>>1) - 2
bR:
	if cH != 0 {
		goto bS
	}
	cJ = 4
bT:
	j = cJ
	k = cI
	goto b
bQ:
	cI = g
	goto bR
bS:
	cJ = e
	goto bT
bP:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if h != 96 {
		goto bU
	}
	if o == 13 {
		goto bV
	}
	cO = o
bW:
	m.StepsLeft = b - 1
	fs = Fn11134(m, l, 952)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	fu = ft & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(fu)
	aj = cO
	goto i
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fp)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 306, d+176, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bV:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+100))
	fq = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if uint32(fq) <= uint32(aW) {
		goto M
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if fr != 10 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = aW + 2
M:
	cO = 10
	goto bW
au:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z == l0+24 {
		goto bX
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak == 0 {
		goto bY
	}
	if 536870911 < uint32(ak) {
		goto bZ
	}
	al = 1
	cR = ak << 2
	Q = ak<<(uint(al)%32) | base.B2i32(uint32(al) < uint32(al<<(uint(0-base.I32_clz(cR-al))%32)-cR))
N:
	if l0+24 == Z {
		goto b0
	}
	cY = 1
	cZ = Q << (uint(cY) % 32)
	m.StepsLeft = b - 1
	c0 = Fn1064(m, Z, cZ)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		c3 = c0
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&1 == 0 {
		goto b1
	}
	c1 = a1 & -2
	fF = *(*int32)(unsafe.Add(a, uint32(c1)+112))
	m.StepsLeft = b - 1
	c2 = Fn5610(m, fF, 2, cZ, Z, c1)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		c3 = c2
		goto O
	}
	B = 0
f:
	if B == 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = fG
	goto av
bZ:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&1 != 0 {
		goto b2
	}
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+74)) = uint8(fz)
	B = 0
	goto f
bX:
	Q = 64
	goto N
bY:
	Q = 1
	goto N
b2:
	m.StepsLeft = b - 1
	Fn6732(m, aX&-2)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto f
P:
	B = c4
	goto f
b0:
	cS = Q << 1
	m.StepsLeft = b - 1
	cT = Fn1061(m, cS)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		goto b3
	}
	cW = Z
	a0 = cT
b4:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cX = fD << 1
	if cX != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	B = 1
	goto f
b3:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&1 == 0 {
		goto b7
	}
	cU = aY & -2
	fB = *(*int32)(unsafe.Add(a, uint32(cU)+112))
	aZ = 0
	m.StepsLeft = b - 1
	cV = Fn5610(m, fB, aZ, cS, aZ, cU)
	a = m.M
	b = m.StepsLeft
	if cV == aZ {
		c4 = 0
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = fC
	a0 = cV
	goto b4
b7:
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(aY)+73)) = uint8(fA)
	B = 0
	goto f
b5:
	base.MemoryCopy(m, a0, cW, cX)
	goto b6
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
	c4 = cY
	goto P
b1:
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+73)) = uint8(fE)
	B = 0
	goto f
at:
	c9 = 1
	a4 = e & 255
	if uint32(a4) <= uint32(c9) {
		goto b8
	}
	da = a4
b9:
	if a4 != 0 {
		goto ca
	}
	db = c8
cb:
	j = da
	k = db
	goto b
b8:
	da = c9
	goto b9
ca:
	db = g
	goto cb
x:
	ba = de
	bb = R - 55
	goto w
ar:
	if 5 < uint32((R-65)&65535) {
		goto h
	}
	de = dd << 4
	goto x
as:
	bc = E - 55
	goto y
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa == l0+24 {
		goto cc
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 0 {
		goto cd
	}
	if 536870911 < uint32(am) {
		goto ce
	}
	an = 1
	dg = am << 2
	S = am<<(uint(an)%32) | base.B2i32(uint32(an) < uint32(an<<(uint(0-base.I32_clz(dg-an))%32)-dg))
Q:
	if l0+24 == aa {
		goto cf
	}
	dn = 1
	do = S << (uint(dn) % 32)
	m.StepsLeft = b - 1
	dp = Fn1064(m, aa, do)
	a = m.M
	b = m.StepsLeft
	if dp != 0 {
		ds = dp
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&1 == 0 {
		goto cg
	}
	dq = bh & -2
	fT = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	m.StepsLeft = b - 1
	dr = Fn5610(m, fT, 2, do, aa, dq)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		ds = dr
		goto R
	}
	C = 0
g:
	if C == 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	du = fU
	goto aq
ce:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&1 != 0 {
		goto ch
	}
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+74)) = uint8(fN)
	C = 0
	goto g
cc:
	S = 64
	goto Q
cd:
	S = 1
	goto Q
ch:
	m.StepsLeft = b - 1
	Fn6732(m, bd&-2)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto g
S:
	C = dt
	goto g
cf:
	dh = S << 1
	m.StepsLeft = b - 1
	di = Fn1061(m, dh)
	a = m.M
	b = m.StepsLeft
	if di == 0 {
		goto ci
	}
	dl = aa
	bg = di
cj:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = fR << 1
	if dm != 0 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg
	C = 1
	goto g
ci:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&1 == 0 {
		goto cm
	}
	dj = be & -2
	fP = *(*int32)(unsafe.Add(a, uint32(dj)+112))
	bf = 0
	m.StepsLeft = b - 1
	dk = Fn5610(m, fP, bf, dh, bf, dj)
	a = m.M
	b = m.StepsLeft
	if dk == bf {
		dt = 0
		goto S
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = fQ
	bg = dk
	goto cj
cm:
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+73)) = uint8(fO)
	C = 0
	goto g
ck:
	base.MemoryCopy(m, bg, dl, dm)
	goto cl
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ds
	dt = dn
	goto S
cg:
	fS = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+73)) = uint8(fS)
	C = 0
	goto g
ao:
	dx = e & 255
	if dx != 0 {
		goto cn
	}
	dy = dw
co:
	if dx != 0 {
		goto cp
	}
	dz = 2
cq:
	j = dz
	k = dy
	goto b
cn:
	dy = g
	goto co
cp:
	dz = e
	goto cq
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dA - 2
	dB = e & 255
	if dB != 0 {
		goto cr
	}
	dC = F
cs:
	if dB != 0 {
		goto ct
	}
	dD = 2
cu:
	j = dD
	k = dC
	goto b
cr:
	dC = g
	goto cs
ct:
	dD = e
	goto cu
am:
	dE = e & 255
	if dE != 0 {
		goto cv
	}
	dF = F
cw:
	if dE != 0 {
		goto cx
	}
	dG = 2
cy:
	j = dG
	k = dF
	goto b
cv:
	dF = g
	goto cw
cx:
	dG = e
	goto cy
ak:
	dH = e & 255
	if dH != 0 {
		goto cz
	}
	dI = F
cA:
	if dH != 0 {
		goto cB
	}
	dJ = 2
cC:
	j = dJ
	k = dI
	goto b
cz:
	dI = g
	goto cA
cB:
	dJ = e
	goto cC
W:
	dQ = 20
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(dQ)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dQ)
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = base.I64_extend_i32_u(ga+int32(uint32(gb-gc)>>1))<<32 | dR
	bl = ab
	goto s
}
func Fn3361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, dS, d, f, dT, dU, ap, bm, c, l, s, i, r, e, g int32
	var D, o, dV, dW, u, dX, dY, dZ, d0, v, bn, d1, bo, bp, bq, d2 int32
	var br, d3, d4, bs, d5, aq, d6, d7, ar, d8, bt, d9, ea, bu, eb, as int32
	var ec, ed, ac, ee, bv, ef, eg, p, q, bw, eh, ad, ei, ej, ek, bx int32
	var by, U, el, w, bz, em, bA, bB, bC, en, bD, eo, ep, bE, eq, at int32
	var er, es, au, et, bF, eu, ev, bG, ew, av, ex, ey, ae, bH, aw, ez int32
	var eA, eB, eC, bI, eD, eE, V, E, eF, eG, ax, F, ay, G, bJ, az int32
	var W, H, bK, I, bL, aA, bM, bN, bO, bP, bQ, eH, bR, bS, bT, eI int32
	var X, af, ag, bU, aB, eJ, J, bV, bW, aC, eK, bX, eL, aD, bY, eM int32
	var bZ, aE, eN, b0, b1, b2, b3, aF, eO, b4, eP, b5, b6, b7, x, eQ int32
	var b8, eR, b9, eS, eT, aG, eU, Y, ah, ai, ca, aH, eV, K, cb, cc int32
	var aI, eW, cd, eX, aJ, ce, eY, cf, aK, eZ, cg, ch, ci, cj, aL, e0 int32
	var ck, e1, cl, cm, cn, y, e2, co, e3, cp, e4, e5, cq, cr, L, cs int32
	var ct, cu, aM, cv, N, aN, aO, e6, aP, O, cw, cx, cy, aQ, cz, P int32
	var aR, aS, e7, aT, e8, e9, cA, cB, cC, fa, z, fb, fc, fd, fe, ff int32
	var cD, cE, cF, cG, aU, fg, fh, cH, cI, cJ, fi, A, fj, fk, fl, fm int32
	var fn, cK, cL, aV, fo, cM, cN, fp, aW, fq, fr, cO, fs, ft, fu, cP int32
	var fv, fw, fx, aj, cQ, fy, Z, ak, al, cR, aX, fz, Q, cS, cT, aY int32
	var fA, cU, fB, aZ, cV, fC, cW, a0, fD, cX, cY, cZ, c0, a1, fE, c1 int32
	var fF, c2, c3, c4, B, fG, c5, fH, c6, fI, c7, a2, a3, fJ, fK, c8 int32
	var c9, a4, da, db, dc, a5, a6, dd, R, a7, a8, fL, a9, de, ba, bb int32
	var bc, n, df, fM, aa, am, an, dg, bd, fN, S, dh, di, be, fO, dj int32
	var fP, bf, dk, fQ, dl, bg, fR, dm, dn, do, dp, bh, fS, dq, fT, dr int32
	var ds, dt, C, fU, du, fV, dv, fW, fX, fY, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, fZ, f0, dH, dI, dJ, j, k, dK, dL, dM, dN int32
	var f1, f2, bi, bj, ao, f3, f4, f5, f6, bk, dO, f7, f8, ab, f9, dP int32
	var t, dQ, ga, gb, gc, gd, ge, gf, gg, gh, gi, bl int32
	var dR int64
	h = l1
	T = 0
	dS = m.G0
	d = dS - 192
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	f = l0 - 936
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ap) < uint32(bm) {
		goto T
	}
	dM = T
	dN = T
U:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	f2 = f1 | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(f2)
	if h != -1 {
		goto V
	}
	bi = dM
	bj = dN
	ao = 23
r:
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bk = Fn3179(m, f3, f4, f5, f6)
	a = m.M
	b = m.StepsLeft
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dO
	if bk == dO {
		goto a
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	f8 = f7 | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(f8)
	ab = 1
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+752))
	dP = (f9 + ab) & 3
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = dP
	t = f + dP<<5 + 624
	dR = base.I64_extend_i32_u(dU + int32(uint32(ap-dT)>>(uint(ab)%32)) - ab)
	if h != 96 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ao)
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = base.I64_extend_i32_u(gd+int32(uint32(ge-gf)>>1))<<32 | dR
	bl = ab
s:
	m.G0 = d + 192
	m.StepsLeft = b
	return bl
a:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	gi = gh | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(gi)
	bl = 0
	goto s
V:
	gg = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(gg)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 305, d, 1)
	a = m.M
	b = m.StepsLeft
	goto a
T:
	c = l0 + 8
	l = l0 + 4
	s = base.B2i32(h != 96)
	i = ap
	r = bm
	e = T
	g = T
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = D
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if h == o {
		bi = e
		bj = g
		ao = 23
		goto r
	}
	if 128 <= uint32(o) {
		goto Y
	}
	if o == 92 {
		goto Z
	}
	switch o - 10 {
	case 0, 3:
		goto aa
	default:
	}
	if s|base.B2i32(o != 36) != 0 {
		aj = o
		goto i
	}
	cP = 36
	if uint32(r) <= uint32(D) {
		aj = cP
		goto i
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if fv != 123 {
		aj = cP
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	bi = e
	bj = g
	ao = 22
	goto r
ab:
	dM = j
	dN = k
	goto U
b:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(dK) < uint32(dL) {
		i = dK
		r = dL
		e = j
		g = k
		goto X
	}
	goto ab
Y:
	if base.B2i32(o&64512 != 55296)|base.B2i32(uint32(r) <= uint32(D)) != 0 {
		u = o
		goto t
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if dV&64512 != 56320 {
		u = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 4
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	u = dW + o<<10 - 56613888
t:
	if u&-2 == 8232 {
		goto ac
	}
ad:
	d0 = m.G0
	v = d0 - 16
	m.G0 = v
	bn = u - 1114112
	if uint32(bn) <= 4293918719 {
		goto ae
	}
	d1 = int32(uint32(u)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(d1)
	bo = u&1023 | -9216
	bp = v + 12
af:
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(bo)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq == d2 {
		goto ag
	}
	bs = bq
ah:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = 1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+14)))
	*(*uint16)(unsafe.Add(a, uint32(d5+bs<<(uint(aq)%32)))) = uint16(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = d7 + aq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	if uint32(bn) < 4293918720 {
		ac = aq
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d8 == ar {
		goto ai
	}
	bu = ar
aj:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = 1
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(v)+12)))
	*(*uint16)(unsafe.Add(a, uint32(eb+bu<<(uint(as)%32)))) = uint16(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ed + as
	ac = as
j:
	m.G0 = v + 16
	if ac == 0 {
		goto a
	}
	j = e
	k = g
	goto b
ac:
	m.StepsLeft = b - 1
	dX = Fn11134(m, l, 940)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto a
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	dZ = dY & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(dZ)
	goto ad
ae:
	bo = u
	bp = v + 14
	goto af
ag:
	br = 0
	m.StepsLeft = b - 1
	d3 = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if d3 == br {
		ac = br
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = d4
	goto ah
ai:
	bt = 0
	m.StepsLeft = b - 1
	d9 = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if d9 == bt {
		ac = bt
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = ea
	goto aj
u:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	f0 = fZ | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(f0)
	if h == 96 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, F, 243, d+96)
	a = m.M
	b = m.StepsLeft
	goto a
al:
	if s == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, F, 243, d+48)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	if s == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, F, 243, d+80)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dw = fX + int32(uint32(p-fY)>>1) - 2
	if s == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, dw, 243, d+112)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if df == fM {
		goto ap
	}
	du = df
aq:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(fV+du<<(uint(dv)%32)))) = uint16(n)
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fW + dv
	j = e
	k = g
	goto b
k:
	dd = a6 | a5&255
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	a7 = R - 48
	a8 = 65535
	fL = base.B2i32(uint32(a7&a8) < 10)
	if fL|base.B2i32(uint32((R-97)&a8) < 6) == 0 {
		goto ar
	}
	a9 = dd << 4
	if uint32(a7&a8) < 10 {
		ba = a9
		bb = a7
		goto w
	}
	if uint32((R-65)&65535) < 26 {
		de = a9
		goto x
	}
	ba = a9
	bb = R - 87
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 12
	if uint32(cr) <= 9 {
		bc = cq
		goto y
	}
	if uint32((E-65)&65535) <= 25 {
		goto as
	}
	bc = E - 87
y:
	n = ba | bb&255 | bc<<12
	goto c
z:
	a5 = N - 55
	a6 = dc
	goto k
l:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c8 = fJ + int32(uint32(p-fK)>>1) - 2
	if s == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 8482838
	m.StepsLeft = b - 1
	Fn2623(m, l0, c8, 243, d+144)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i + 8
	n = a3 | a2&255
	goto c
A:
	a2 = P - 55
	a3 = c7
	goto m
i:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cQ == fy {
		goto au
	}
	c5 = cQ
av:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(fH+c5<<(uint(c6)%32)))) = uint16(aj)
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fI + c6
	j = e
	k = g
	goto b
aw:
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fx)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+16, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ax:
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fw)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+32, 1)
	a = m.M
	b = m.StepsLeft
	goto a
Z:
	if uint32(r) <= uint32(D) {
		goto ay
	}
	p = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if 128 <= uint32(q) {
		goto az
	}
	bH = q & 255
	switch bH - 98 {
	case 0:
		n = 8
		goto c
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 21:
		goto aA
	case 4:
		goto aB
	case 12:
		goto aC
	case 16:
		goto aD
	case 18:
		goto aE
	case 19:
		goto aF
	case 20:
		goto aG
	case 22:
		goto aH
	default:
	}
	switch bH - 10 {
	case 0:
		goto B
	default:
	case 3:
		goto aI
	}
aA:
	if q&120 != 48 {
		goto aJ
	}
	if uint32(r) <= uint32(p) {
		goto ax
	}
	cD = 48
	cE = q - cD
	cF = cE & 255
	cG = 0
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if base.B2i32(cF == cG)&base.B2i32(10 <= uint32((aU-cD)&65535)) == cG {
		goto aK
	}
aL:
	cK = cE & 255
	if aU&65528 != 48 {
		n = cK
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aV = cL + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aV
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fo) <= uint32(aV) {
		goto aw
	}
	cM = aU&7 | cK<<3
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if base.B2i32(cN&65528 != 48)|base.B2i32(4 <= uint32(cF)) != 0 {
		n = cM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cL + 4
	n = cN&7 | cM<<3
	goto c
ay:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	bv = 1
	ef = ee | bv
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ef)
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(eg)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+160, bv)
	a = m.M
	b = m.StepsLeft
	goto a
az:
	bw = d + 184
	*(*int32)(unsafe.Add(a, uint32(bw))) = q
	if q&64512 != 55296 {
		goto aM
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+100))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if uint32(ei) <= uint32(ad) {
		goto n
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ej&64512 != 56320 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = ad + 2
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bx = ek + q<<10 - 56613888
aN:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
n:
	by = 1
aO:
	if by == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if U == 10 {
		j = e
		k = g
		goto b
	}
	el = m.G0
	w = el - 16
	m.G0 = w
	bz = U - 1114112
	if uint32(bz) <= 4293918719 {
		goto aP
	}
	em = int32(uint32(U)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(em)
	bA = U&1023 | -9216
	bB = w + 12
aQ:
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(bA)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	en = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bC == en {
		goto aR
	}
	bE = bC
aS:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = 1
	er = int32(*(*uint16)(unsafe.Add(a, uint32(w)+14)))
	*(*uint16)(unsafe.Add(a, uint32(eq+bE<<(uint(at)%32)))) = uint16(er)
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = es + at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	if uint32(bz) < 4293918720 {
		ae = at
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if et == au {
		goto aT
	}
	bG = au
aU:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = 1
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	*(*uint16)(unsafe.Add(a, uint32(ew+bG<<(uint(av)%32)))) = uint16(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey + av
	ae = av
o:
	m.G0 = w + 16
	if ae != 0 {
		j = e
		k = g
		goto b
	}
	goto a
aM:
	if q&65534 != 8232 {
		goto n
	}
	m.StepsLeft = b - 1
	eh = Fn3295(m, l)
	a = m.M
	b = m.StepsLeft
	if eh != 0 {
		bx = 10
		goto aN
	}
	by = 0
	goto aO
aP:
	bA = U
	bB = w + 14
	goto aQ
aR:
	bD = 0
	m.StepsLeft = b - 1
	eo = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eo == bD {
		ae = bD
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = ep
	goto aS
aT:
	bF = 0
	m.StepsLeft = b - 1
	eu = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eu == bF {
		ae = bF
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = ev
	goto aU
aH:
	if uint32(r-p) < 4 {
		goto l
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	cw = O - 48
	cx = 65535
	cy = cw & cx
	if base.B2i32(uint32(cy) < 10)|base.B2i32(uint32((O-97)&cx) < 6) == 0 {
		goto aV
	}
	if uint32(cy) <= 9 {
		aQ = cw
		goto C
	}
	if 25 < uint32((O-65)&65535) {
		goto aW
	}
aX:
	aQ = O - 55
C:
	cz = aQ & 255
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	aR = P - 48
	aS = 65535
	e7 = base.B2i32(uint32(aR&aS) < 10)
	if e7|base.B2i32(uint32((P-97)&aS) < 6) == 0 {
		goto aY
	}
	aT = cz << 4
	if uint32(aR&aS) < 10 {
		a2 = aR
		a3 = aT
		goto m
	}
	if uint32((P-65)&65535) < 26 {
		c7 = aT
		goto A
	}
	a2 = P - 87
	a3 = aT
	goto m
aF:
	if uint32(r) <= uint32(p) {
		goto aZ
	}
	V = i + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = V
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if E == 123 {
		goto a0
	}
	cq = E - 48
	cr = cq & 65535
	if uint32(cr) < 10 {
		goto D
	}
	switch E - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto D
	default:
		goto h
	}
B:
	m.StepsLeft = b - 1
	eB = Fn11134(m, l, 940)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		j = e
		k = g
		goto b
	}
	goto a
aI:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+100))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if uint32(ez) <= uint32(aw) {
		goto E
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if eA != 10 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = aw + 2
E:
	goto B
aG:
	n = 11
	goto c
aE:
	n = 9
	goto c
aD:
	n = 13
	goto c
aC:
	n = 10
	goto c
aB:
	n = 12
	goto c
aZ:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	bI = 1
	eD = eC | bI
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(eD)
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(eE)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+128, bI)
	a = m.M
	b = m.StepsLeft
	goto a
a0:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ax = eF + int32(uint32(V-eG)>>1)
	F = ax - 3
	if uint32(r) <= uint32(V) {
		goto u
	}
	ay = i + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ay
	G = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if G == 125 {
		goto al
	}
	bJ = G - 48
	if uint32(bJ&65535) < 10 {
		az = bJ
		goto p
	}
	switch G - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a1
	default:
		dA = ay
		goto v
	}
p:
	W = ay
	H = az & 255
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(W) {
		goto u
	}
	bK = W + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bK
	I = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if I == 125 {
		goto a3
	}
	bL = I - 48
	if uint32(bL&65535) < 10 {
		aA = bL
		goto q
	}
	switch I - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a4
	default:
	}
	dA = W + 2
	goto v
a1:
	if !(91 <= uint32(G)) {
		az = G - 55
		goto p
	}
	az = G - 87
	goto p
a3:
	bQ = H - 1114112
	if uint32(bQ) <= 4293918719 {
		goto a5
	}
	eH = int32(uint32(H)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+184)) = uint16(eH)
	bR = H&1023 | -9216
	bS = d + 190
a6:
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(bR)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bT == eI {
		goto a7
	}
	b8 = bT
a8:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b9 = 1
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+184)))
	*(*uint16)(unsafe.Add(a, uint32(eR+b8<<(uint(b9)%32)))) = uint16(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = eT + b9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aG
	if uint32(bQ) < 4293918720 {
		j = e
		k = g
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if eU == aG {
		goto a9
	}
	co = aG
ba:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = 1
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+190)))
	*(*uint16)(unsafe.Add(a, uint32(e3+co<<(uint(cp)%32)))) = uint16(e4)
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e5 + cp
	j = e
	k = g
	goto b
bb:
	if s == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8520197
	m.StepsLeft = b - 1
	Fn2623(m, l0, ax, 573, d - -64)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	bM = H << 4
	if uint32(bM) < 1114112 {
		W = bK
		H = bM | aA&255
		goto a2
	}
	goto bb
a4:
	if !(uint32(I) <= 90) {
		aA = I - 87
		goto q
	}
	aA = I - 55
	goto q
bc:
	bN = e & 255
	if bN != 0 {
		goto bd
	}
	bO = ax
be:
	if bN != 0 {
		goto bf
	}
	bP = 3
bg:
	j = bP
	k = bO
	goto b
bd:
	bO = g
	goto be
bf:
	bP = e
	goto bg
a5:
	bR = H
	bS = d + 184
	goto a6
a7:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X == l0+24 {
		goto bh
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af == 0 {
		goto bi
	}
	if 536870911 < uint32(af) {
		goto bj
	}
	ag = 1
	bU = af << 2
	J = af<<(uint(ag)%32) | base.B2i32(uint32(ag) < uint32(ag<<(uint(0-base.I32_clz(bU-ag))%32)-bU))
F:
	if l0+24 == X {
		goto bk
	}
	b1 = 1
	b2 = J << (uint(b1) % 32)
	m.StepsLeft = b - 1
	b3 = Fn1064(m, X, b2)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		b6 = b3
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&1 == 0 {
		goto bl
	}
	b4 = aF & -2
	eP = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	m.StepsLeft = b - 1
	b5 = Fn5610(m, eP, 2, b2, X, b4)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		b6 = b5
		goto G
	}
	x = 0
d:
	if x == 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = eQ
	goto a8
bj:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&1 != 0 {
		goto bm
	}
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+74)) = uint8(eJ)
	x = 0
	goto d
bh:
	J = 64
	goto F
bi:
	J = 1
	goto F
bm:
	m.StepsLeft = b - 1
	Fn6732(m, aB&-2)
	a = m.M
	b = m.StepsLeft
	x = 0
	goto d
H:
	x = b7
	goto d
bk:
	bV = J << 1
	m.StepsLeft = b - 1
	bW = Fn1061(m, bV)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto bn
	}
	bZ = X
	aE = bW
bo:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = eN << 1
	if b0 != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE
	x = 1
	goto d
bn:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&1 == 0 {
		goto br
	}
	bX = aC & -2
	eL = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	aD = 0
	m.StepsLeft = b - 1
	bY = Fn5610(m, eL, aD, bV, aD, bX)
	a = m.M
	b = m.StepsLeft
	if bY == aD {
		b7 = 0
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = eM
	aE = bY
	goto bo
br:
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+73)) = uint8(eK)
	x = 0
	goto d
bp:
	base.MemoryCopy(m, aE, bZ, b0)
	goto bq
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b6
	b7 = b1
	goto H
bl:
	eO = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+73)) = uint8(eO)
	x = 0
	goto d
a9:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y == l0+24 {
		goto bs
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 0 {
		goto bt
	}
	if 536870911 < uint32(ah) {
		goto bu
	}
	ai = 1
	ca = ah << 2
	K = ah<<(uint(ai)%32) | base.B2i32(uint32(ai) < uint32(ai<<(uint(0-base.I32_clz(ca-ai))%32)-ca))
I:
	if l0+24 == Y {
		goto bv
	}
	ch = 1
	ci = K << (uint(ch) % 32)
	m.StepsLeft = b - 1
	cj = Fn1064(m, Y, ci)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		cm = cj
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&1 == 0 {
		goto bw
	}
	ck = aL & -2
	e1 = *(*int32)(unsafe.Add(a, uint32(ck)+112))
	m.StepsLeft = b - 1
	cl = Fn5610(m, e1, 2, ci, Y, ck)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		cm = cl
		goto J
	}
	y = 0
e:
	if y == 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	co = e2
	goto ba
bu:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&1 != 0 {
		goto bx
	}
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+74)) = uint8(eV)
	y = 0
	goto e
bs:
	K = 64
	goto I
bt:
	K = 1
	goto I
bx:
	m.StepsLeft = b - 1
	Fn6732(m, aH&-2)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto e
K:
	y = cn
	goto e
bv:
	cb = K << 1
	m.StepsLeft = b - 1
	cc = Fn1061(m, cb)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto by
	}
	cf = Y
	aK = cc
bz:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = eZ << 1
	if cg != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK
	y = 1
	goto e
by:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI&1 == 0 {
		goto bC
	}
	cd = aI & -2
	eX = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	aJ = 0
	m.StepsLeft = b - 1
	ce = Fn5610(m, eX, aJ, cb, aJ, cd)
	a = m.M
	b = m.StepsLeft
	if ce == aJ {
		cn = 0
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = eY
	aK = ce
	goto bz
bC:
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+73)) = uint8(eW)
	y = 0
	goto e
bA:
	base.MemoryCopy(m, aK, cf, cg)
	goto bB
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cm
	cn = ch
	goto K
bw:
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+73)) = uint8(e0)
	y = 0
	goto e
D:
	if uint32(r-V) < 6 {
		goto h
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	cs = L - 48
	ct = 65535
	cu = cs & ct
	if base.B2i32(uint32(cu) < 10)|base.B2i32(uint32((L-97)&ct) < 6) == 0 {
		goto bD
	}
	if uint32(cu) <= 9 {
		aM = cs
		goto L
	}
	if 25 < uint32((L-65)&65535) {
		goto bE
	}
bF:
	aM = L - 55
L:
	cv = aM & 255
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	aN = N - 48
	aO = 65535
	e6 = base.B2i32(uint32(aN&aO) < 10)
	if e6|base.B2i32(uint32((N-97)&aO) < 6) == 0 {
		goto bG
	}
	aP = cv << 4
	if uint32(aN&aO) < 10 {
		a5 = aN
		a6 = aP
		goto k
	}
	if uint32((N-65)&65535) < 26 {
		dc = aP
		goto z
	}
	a5 = N - 87
	a6 = aP
	goto k
bE:
	aM = L - 87
	goto L
bD:
	if uint32((L-65)&65535) <= 5 {
		goto bF
	}
	goto h
bG:
	if 5 < uint32((N-65)&65535) {
		goto h
	}
	dc = cv << 4
	goto z
aW:
	aQ = O - 87
	goto C
aV:
	if uint32((O-65)&65535) <= 5 {
		goto aX
	}
	goto l
aY:
	if 5 < uint32((P-65)&65535) {
		goto l
	}
	c7 = cz << 4
	goto A
aJ:
	if q&126 != 56 {
		goto bH
	}
	if s == 0 {
		goto bI
	}
	fa = m.G0
	z = fa - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fb)
	m.StepsLeft = b - 1
	fc = Fn2739(m, l0, z+4, 210, z+12)
	a = m.M
	b = m.StepsLeft
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if 3 <= uint32(fd) {
		goto bJ
	}
	m.G0 = z + 16
	if fc == 0 {
		goto a
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	ff = fe | 24
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(ff)
	n = q
	goto c
bH:
	n = q
	goto c
bI:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cA = e & 255
	if cA != 0 {
		goto bK
	}
	cB = e8 + int32(uint32(p-e9)>>1) - 2
bL:
	if cA != 0 {
		goto bM
	}
	cC = 5
bN:
	j = cC
	k = cB
	goto b
bK:
	cB = g
	goto bL
bM:
	cC = e
	goto bN
bJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if s == 0 {
		goto bO
	}
	fi = m.G0
	A = fi - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(fj)
	m.StepsLeft = b - 1
	fk = Fn2739(m, l0, A+4, 209, A+12)
	a = m.M
	b = m.StepsLeft
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if 3 <= uint32(fl) {
		goto bP
	}
	m.G0 = A + 16
	if fk == 0 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	fn = fm&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(fn)
	goto aL
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cH = e & 255
	if cH != 0 {
		goto bQ
	}
	cI = fg + int32(uint32(p-fh)>>1) - 2
bR:
	if cH != 0 {
		goto bS
	}
	cJ = 4
bT:
	j = cJ
	k = cI
	goto b
bQ:
	cI = g
	goto bR
bS:
	cJ = e
	goto bT
bP:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if h != 96 {
		goto bU
	}
	if o == 13 {
		goto bV
	}
	cO = o
bW:
	m.StepsLeft = b - 1
	fs = Fn11134(m, l, 940)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f)+764)))
	fu = ft & 253
	*(*uint8)(unsafe.Add(a, uint32(f)+764)) = uint8(fu)
	aj = cO
	goto i
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fp)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 306, d+176, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bV:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+100))
	fq = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if uint32(fq) <= uint32(aW) {
		goto M
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if fr != 10 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = aW + 2
M:
	cO = 10
	goto bW
au:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z == l0+24 {
		goto bX
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak == 0 {
		goto bY
	}
	if 536870911 < uint32(ak) {
		goto bZ
	}
	al = 1
	cR = ak << 2
	Q = ak<<(uint(al)%32) | base.B2i32(uint32(al) < uint32(al<<(uint(0-base.I32_clz(cR-al))%32)-cR))
N:
	if l0+24 == Z {
		goto b0
	}
	cY = 1
	cZ = Q << (uint(cY) % 32)
	m.StepsLeft = b - 1
	c0 = Fn1064(m, Z, cZ)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		c3 = c0
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&1 == 0 {
		goto b1
	}
	c1 = a1 & -2
	fF = *(*int32)(unsafe.Add(a, uint32(c1)+112))
	m.StepsLeft = b - 1
	c2 = Fn5610(m, fF, 2, cZ, Z, c1)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		c3 = c2
		goto O
	}
	B = 0
f:
	if B == 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = fG
	goto av
bZ:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&1 != 0 {
		goto b2
	}
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+74)) = uint8(fz)
	B = 0
	goto f
bX:
	Q = 64
	goto N
bY:
	Q = 1
	goto N
b2:
	m.StepsLeft = b - 1
	Fn6732(m, aX&-2)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto f
P:
	B = c4
	goto f
b0:
	cS = Q << 1
	m.StepsLeft = b - 1
	cT = Fn1061(m, cS)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		goto b3
	}
	cW = Z
	a0 = cT
b4:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cX = fD << 1
	if cX != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	B = 1
	goto f
b3:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&1 == 0 {
		goto b7
	}
	cU = aY & -2
	fB = *(*int32)(unsafe.Add(a, uint32(cU)+112))
	aZ = 0
	m.StepsLeft = b - 1
	cV = Fn5610(m, fB, aZ, cS, aZ, cU)
	a = m.M
	b = m.StepsLeft
	if cV == aZ {
		c4 = 0
		goto P
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = fC
	a0 = cV
	goto b4
b7:
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(aY)+73)) = uint8(fA)
	B = 0
	goto f
b5:
	base.MemoryCopy(m, a0, cW, cX)
	goto b6
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c3
	c4 = cY
	goto P
b1:
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+73)) = uint8(fE)
	B = 0
	goto f
at:
	c9 = 1
	a4 = e & 255
	if uint32(a4) <= uint32(c9) {
		goto b8
	}
	da = a4
b9:
	if a4 != 0 {
		goto ca
	}
	db = c8
cb:
	j = da
	k = db
	goto b
b8:
	da = c9
	goto b9
ca:
	db = g
	goto cb
x:
	ba = de
	bb = R - 55
	goto w
ar:
	if 5 < uint32((R-65)&65535) {
		goto h
	}
	de = dd << 4
	goto x
as:
	bc = E - 55
	goto y
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa == l0+24 {
		goto cc
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 0 {
		goto cd
	}
	if 536870911 < uint32(am) {
		goto ce
	}
	an = 1
	dg = am << 2
	S = am<<(uint(an)%32) | base.B2i32(uint32(an) < uint32(an<<(uint(0-base.I32_clz(dg-an))%32)-dg))
Q:
	if l0+24 == aa {
		goto cf
	}
	dn = 1
	do = S << (uint(dn) % 32)
	m.StepsLeft = b - 1
	dp = Fn1064(m, aa, do)
	a = m.M
	b = m.StepsLeft
	if dp != 0 {
		ds = dp
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&1 == 0 {
		goto cg
	}
	dq = bh & -2
	fT = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	m.StepsLeft = b - 1
	dr = Fn5610(m, fT, 2, do, aa, dq)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		ds = dr
		goto R
	}
	C = 0
g:
	if C == 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	du = fU
	goto aq
ce:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&1 != 0 {
		goto ch
	}
	fN = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+74)) = uint8(fN)
	C = 0
	goto g
cc:
	S = 64
	goto Q
cd:
	S = 1
	goto Q
ch:
	m.StepsLeft = b - 1
	Fn6732(m, bd&-2)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto g
S:
	C = dt
	goto g
cf:
	dh = S << 1
	m.StepsLeft = b - 1
	di = Fn1061(m, dh)
	a = m.M
	b = m.StepsLeft
	if di == 0 {
		goto ci
	}
	dl = aa
	bg = di
cj:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = fR << 1
	if dm != 0 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg
	C = 1
	goto g
ci:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&1 == 0 {
		goto cm
	}
	dj = be & -2
	fP = *(*int32)(unsafe.Add(a, uint32(dj)+112))
	bf = 0
	m.StepsLeft = b - 1
	dk = Fn5610(m, fP, bf, dh, bf, dj)
	a = m.M
	b = m.StepsLeft
	if dk == bf {
		dt = 0
		goto S
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = fQ
	bg = dk
	goto cj
cm:
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+73)) = uint8(fO)
	C = 0
	goto g
ck:
	base.MemoryCopy(m, bg, dl, dm)
	goto cl
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ds
	dt = dn
	goto S
cg:
	fS = 1
	*(*uint8)(unsafe.Add(a, uint32(bh)+73)) = uint8(fS)
	C = 0
	goto g
ao:
	dx = e & 255
	if dx != 0 {
		goto cn
	}
	dy = dw
co:
	if dx != 0 {
		goto cp
	}
	dz = 2
cq:
	j = dz
	k = dy
	goto b
cn:
	dy = g
	goto co
cp:
	dz = e
	goto cq
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dA - 2
	dB = e & 255
	if dB != 0 {
		goto cr
	}
	dC = F
cs:
	if dB != 0 {
		goto ct
	}
	dD = 2
cu:
	j = dD
	k = dC
	goto b
cr:
	dC = g
	goto cs
ct:
	dD = e
	goto cu
am:
	dE = e & 255
	if dE != 0 {
		goto cv
	}
	dF = F
cw:
	if dE != 0 {
		goto cx
	}
	dG = 2
cy:
	j = dG
	k = dF
	goto b
cv:
	dF = g
	goto cw
cx:
	dG = e
	goto cy
ak:
	dH = e & 255
	if dH != 0 {
		goto cz
	}
	dI = F
cA:
	if dH != 0 {
		goto cB
	}
	dJ = 2
cC:
	j = dJ
	k = dI
	goto b
cz:
	dI = g
	goto cA
cB:
	dJ = e
	goto cC
W:
	dQ = 20
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(dQ)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dQ)
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = base.I64_extend_i32_u(ga+int32(uint32(gb-gc)>>1))<<32 | dR
	bl = ab
	goto s
}
func Fn3382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, x, f6, l, E, bG, cY, f7, f8, f9, ga, gb, cZ, gc, gd, ge int32
	var bH, gf, y, bI, c0, gg, gh, gi, gj, gk, c1, gl, gm, gn, c2, gp int32
	var gq, F, bJ, c3, gr, gs, gt, gu, gv, c4, gw, gx, gy, bK, gz, c5 int32
	var gA, i, gB, bL, gC, gD, c6, an, gE, gF, gG, gH, gI, gJ, c7, c8 int32
	var gK, gL, ad, gM, c9, gN, gO, gP, gQ, gR, gS, ao, gT, j, G, bM int32
	var da, gU, gV, gW, gX, gY, db, gZ, g0, g1, bN, g2, ae, g3, k, g4 int32
	var bO, g5, g6, dc, ap, g7, g8, g9, ha, hb, hc, dd, de, hd, he, af int32
	var hf, df, hg, hh, hi, hj, hk, hl, aq, H, bP, dg, hm, hn, ho, hp int32
	var hq, dh, hr, hs, ht, bQ, hu, I, bR, di, hv, hw, hx, hy, hz, dj int32
	var hA, hB, hC, bS, hD, J, bT, dk, hE, hF, hG, hH, hI, dl, hJ, hK int32
	var hL, bU, hM, ag, d, hN, ah, hO, hP, dm, ar, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, bV, as, hY, at, dn, do, hZ, au, dp, dq, bW, av, dr int32
	var ds, h0, dt, h1, du, h2, h3, aw, h4, h5, h6, h7, ax, T, h8, bX int32
	var dv, h9, ia, ib, ic, id, dw, ie, dx, ig, dy, ih, bY, ii, f, K int32
	var bZ, dz, ij, ik, il, im, in, dA, io, ip, b0, iq, b1, ir, ai, z int32
	var L, b2, dB, is, it, iu, iv, iw, dC, ix, iy, iz, b3, iA, N, b4 int32
	var dD, iB, iC, iD, iE, iF, dE, iG, iH, iI, b5, iJ, v, b6, dF, iK int32
	var iL, iM, iN, iO, dG, iP, dH, iQ, iR, iS, b7, iT, O, b8, dI, iU int32
	var iV, iW, iX, iY, dJ, iZ, i0, i1, b9, i2, U, i3, c, i4, ca, i5 int32
	var i6, dK, ay, i7, i8, i9, ja, jb, jc, dL, dM, jd, je, aj, jf, dN int32
	var jg, jh, ji, jj, jk, jl, az, n, jm, aA, dO, jn, jo, jp, jq, jr int32
	var dP, js, jt, ju, jv, dQ, jw, jx, dR, jy, jz, cb, jA, cc, o, jB int32
	var aB, dS, jC, jD, jE, jF, jG, dT, jH, jI, jJ, jK, dU, jL, jM, dV int32
	var jN, jO, cd, jP, ce, p, dW, aC, dX, jQ, jR, jS, jT, jU, dY, jV int32
	var jW, jX, jY, dZ, d0, jZ, j0, d1, j1, j2, cf, j3, cg, q, j4, aD int32
	var d2, j5, j6, j7, j8, j9, d3, ka, kb, kc, kd, d4, ke, kf, d5, kg int32
	var kh, ch, ki, ci, r, kj, aE, d6, kk, kl, km, kn, ko, d7, kp, kq int32
	var kr, ks, d8, kt, ku, d9, kv, kw, cj, kx, ck, ea, ky, ak, kz, kA int32
	var eb, aF, kB, kC, kD, kE, kF, kG, kH, kI, cl, aG, kJ, aH, ec, ed int32
	var kK, aI, ee, ef, cm, aJ, eg, eh, kL, ei, kM, ej, kN, kO, aK, kP int32
	var kQ, kR, kS, aL, s, kT, aM, ek, kU, kV, kW, kX, kY, el, kZ, k0 int32
	var k1, k2, em, k3, k4, en, k5, k6, cn, k7, co, k8, W, k9, la, eo int32
	var aN, lb, lc, ld, le, lf, lg, aO, ep, lh, aP, eq, er, li, aQ, es int32
	var et, cp, aR, eu, ev, aS, ew, cq, aT, ex, ey, lj, aU, ez, eA, cr int32
	var aV, eB, eC, aW, V, lk, eD, aX, ll, lm, ln, lo, lp, A, P, cs int32
	var eE, lq, lr, ls, lt, lu, eF, lv, lw, lx, ct, ly, Q, cu, eG, lz int32
	var lA, lB, lC, lD, eH, lE, lF, lG, cv, lH, w, cw, eI, lI, lJ, lK int32
	var lL, lM, eJ, lN, eK, lO, lP, lQ, cx, lR, R, cy, eL, lS, lT, lU int32
	var lV, lW, eM, lX, lY, lZ, cz, l2, ab, B, eN, l3, eO, aY, eP, l4 int32
	var l5, l6, eQ, l7, l8, l9, cA, ma, mb, eR, eS, mc, md, cB, e, me int32
	var cC, eT, cD, mf, mg, mh, eU, mi, mj, mk, cE, ml, aZ, eV, mm, mn int32
	var mo, eW, mp, mq, mr, cF, ms, mt, eX, mu, eY, eZ, a0, e0, mv, mw int32
	var mx, e1, cG, my, mz, e2, mA, mB, mC, mD, mE, cH, mF, a1, mG, mH int32
	var a2, e3, mI, g, mJ, cI, mK, mL, e4, a3, mM, mN, mO, mP, mQ, mR int32
	var e5, e6, mS, mT, al, mU, e7, mV, mW, mX, mY, mZ, m0, a4, t, m1 int32
	var m2, a5, e8, m3, m4, m5, m6, m7, e9, m8, m9, na, nb, fa, fb, nc int32
	var nd, fc, ne, nf, cJ, ng, cK, nh, X, ni, nj, fd, a6, nk, nl, nm int32
	var nn, no, np, a7, fe, nq, a8, ff, fg, nr, a9, fh, fi, cL, ba, fj int32
	var fk, bb, fl, cM, bc, fm, fn, ns, bd, fo, fp, cN, be, fq, fr, bf int32
	var u, nt, bg, fs, nu, nv, nw, nx, ny, ft, nz, nA, nB, nC, fu, nD int32
	var nE, fv, nF, nG, cO, nH, cP, am, nI, fw, bh, nJ, nK, nL, nM, nN int32
	var h, nO, Y, nP, nQ, fx, bi, nR, nS, nT, nU, nV, nW, bj, fy, nX int32
	var bk, fz, fA, nY, bl, fB, fC, cQ, bm, fD, fE, bn, fF, cR, bo, fG int32
	var fH, nZ, bp, fI, fJ, cS, bq, fK, fL, br, C, n0, fM, bs, n1, n2 int32
	var n3, n4, n5, bt, S, cT, fN, n6, n7, n8, n9, oa, fO, ob, fP, oc int32
	var od, cU, oe, D, of, Z, og, oh, fQ, bu, oi, oj, ok, ol, om, on int32
	var bv, fR, oo, bw, fS, fT, op, bx, fU, fV, cV, by, fW, fX, bz, fY int32
	var cW, bA, fZ, f0, oq, bB, f1, f2, cX, bC, f3, f4, bD, ac, or, f5 int32
	var bE, os, ot, ou, ov, ow, aa int32
	_, _, _, _, _, _, _, _ = js, jH, jV, ka, kp, kZ, m8, nz
	bF = l1
	x = 0
	f6 = m.G0
	l = f6 - 48
	m.G0 = l
	switch bF {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
ab:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	c3 = bJ + 1
	if c3 < 0 {
		goto ac
	}
	gt = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if bJ == gt {
		goto ad
	}
	c4 = c3
ae:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = c4
	gw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gx = 3
	*(*uint8)(unsafe.Add(a, uint32(gw+bJ))) = uint8(gx)
	gy = *(*int32)(unsafe.Add(a, uint32(F)+184))
	bK = gy + 1
	*(*int32)(unsafe.Add(a, uint32(F)+184)) = bK
	gz = *(*int32)(unsafe.Add(a, uint32(F)+180))
	if uint32(bK) <= uint32(gz) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(F)+180)) = bK
p:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(c5)
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -1
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gA
	i = l + 8
	gB = m.G0
	bL = gB - 16
	m.G0 = bL
	gC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if gC != 0 {
		goto A
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if gD == 0 {
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if c6 != 0 {
		goto af
	}
ag:
	gH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gI
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(gJ)
A:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	gK = Fn2990(m, c8, 154, l+12)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		ao = c7
		goto q
	}
	m.StepsLeft = b - 1
	gL = Fn2991(m, c8, bL+12)
	a = m.M
	b = m.StepsLeft
	if gL == 0 {
		ao = c7
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	gM = *(*int32)(unsafe.Add(a, uint32(ad)+184))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gM
	c9 = 1
	gN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if gN != 0 {
		ao = c9
		goto q
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if gO != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad + 424
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+424))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = gP
	*(*int32)(unsafe.Add(a, uint32(ad)+424)) = l + 28
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+80))
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(gS)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gR
	ao = c9
q:
	m.G0 = bL + 16
	if ao == 0 {
		ac = x
		goto e
	}
	gT = m.G0
	j = gT - 48
	m.G0 = j
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+20))
	da = bM + 1
	if da < 0 {
		goto ai
	}
	gW = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if bM == gW {
		goto aj
	}
	db = da
ak:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = db
	gZ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	g0 = 52
	*(*uint8)(unsafe.Add(a, uint32(gZ+bM))) = uint8(g0)
	g1 = *(*int32)(unsafe.Add(a, uint32(G)+184))
	bN = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(G)+184)) = bN
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+180))
	if uint32(g2) < uint32(bN) {
		goto al
	}
am:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -1
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g3
	k = j + 8
	g4 = m.G0
	bO = g4 - 16
	m.G0 = bO
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if g5 != 0 {
		goto B
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if g6 == 0 {
		goto B
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if dc != 0 {
		goto an
	}
ao:
	ha = *(*int32)(unsafe.Add(a, uint32(k)+20))
	hb = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(hc)
B:
	dd = 0
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	hd = Fn2990(m, de, 154, j+12)
	a = m.M
	b = m.StepsLeft
	if hd == 0 {
		aq = dd
		goto r
	}
	m.StepsLeft = b - 1
	he = Fn2991(m, de, bO+12)
	a = m.M
	b = m.StepsLeft
	if he == 0 {
		aq = dd
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	hf = *(*int32)(unsafe.Add(a, uint32(af)+184))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hf
	df = 1
	hg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if hg != 0 {
		aq = df
		goto r
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if hh != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = af + 424
	hi = *(*int32)(unsafe.Add(a, uint32(af)+424))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = hi
	*(*int32)(unsafe.Add(a, uint32(af)+424)) = j + 28
	hj = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+80))
	hl = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(hl)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = hk
	aq = df
r:
	m.G0 = bO + 16
	if aq == 0 {
		C = ae
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(H)+20))
	dg = bP + 1
	if dg < 0 {
		goto aq
	}
	ho = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bP == ho {
		goto ar
	}
	dh = dg
as:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = dh
	hr = *(*int32)(unsafe.Add(a, uint32(H)+16))
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(hr+bP))) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(H)+184))
	bQ = ht + 1
	*(*int32)(unsafe.Add(a, uint32(H)+184)) = bQ
	hu = *(*int32)(unsafe.Add(a, uint32(H)+180))
	if uint32(hu) < uint32(bQ) {
		goto at
	}
au:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(I)+20))
	di = bR + 1
	if di < 0 {
		goto av
	}
	hx = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if bR == hx {
		goto aw
	}
	dj = di
ax:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = dj
	hA = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hB = 0
	*(*uint8)(unsafe.Add(a, uint32(hA+bR))) = uint8(hB)
	hC = *(*int32)(unsafe.Add(a, uint32(I)+184))
	bS = hC + 1
	*(*int32)(unsafe.Add(a, uint32(I)+184)) = bS
	hD = *(*int32)(unsafe.Add(a, uint32(I)+180))
	if uint32(hD) < uint32(bS) {
		goto ay
	}
az:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(J)+20))
	dk = bT + 1
	if dk < 0 {
		goto aA
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if bT == hG {
		goto aB
	}
	dl = dk
aC:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = dl
	hJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hK = 2
	*(*uint8)(unsafe.Add(a, uint32(hJ+bT))) = uint8(hK)
	hL = *(*int32)(unsafe.Add(a, uint32(J)+184))
	bU = hL + 1
	*(*int32)(unsafe.Add(a, uint32(J)+184)) = bU
	hM = *(*int32)(unsafe.Add(a, uint32(J)+180))
	if uint32(hM) < uint32(bU) {
		goto aD
	}
aE:
	ag = 0
	d = j + 8
	hN = m.G0
	ah = hN - 16
	m.G0 = ah
	hO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hO != 0 {
		goto C
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if hP == 0 {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dm != 0 {
		goto aF
	}
aG:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	hV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(hV)
C:
	hW = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	hX = Fn2990(m, hW, 153, j+16)
	a = m.M
	b = m.StepsLeft
	if hX == 0 {
		ax = ag
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as != -1 {
		goto aH
	}
	dt = bV
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dt)+184)) = h1
	du = 1
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h2 != 0 {
		ax = du
		goto s
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if h3 != 0 {
		goto aJ
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw + 424
	h4 = *(*int32)(unsafe.Add(a, uint32(aw)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h4
	*(*int32)(unsafe.Add(a, uint32(aw)+424)) = j + 28
	h5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+80))
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h6
	ax = du
s:
	m.G0 = ah + 16
	if ax == 0 {
		C = ag
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h8 = 5
	bX = *(*int32)(unsafe.Add(a, uint32(T)+20))
	dv = bX + 2
	if dv < 0 {
		goto aK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if uint32(ib-bX) <= 1 {
		goto aL
	}
	dw = dv
aM:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = dw
	ie = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dx = ie + bX
	*(*uint8)(unsafe.Add(a, uint32(dx)+1)) = uint8(h8)
	ig = 102
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(ig)
	dy = *(*int32)(unsafe.Add(a, uint32(T)+184))
	ih = *(*int32)(unsafe.Add(a, uint32(T)+180))
	if uint32(ih) < uint32(dy) {
		goto aN
	}
aO:
	bY = 1
D:
	if bY == 0 {
		C = ag
		goto b
	}
	ii = m.G0
	f = ii - 48
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dz = bZ + 1
	if dz < 0 {
		goto aP
	}
	il = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if bZ == il {
		goto aQ
	}
	dA = dz
aR:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = dA
	io = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ip = 228
	*(*uint8)(unsafe.Add(a, uint32(io+bZ))) = uint8(ip)
	b0 = 1
	iq = *(*int32)(unsafe.Add(a, uint32(K)+184))
	b1 = iq + b0
	*(*int32)(unsafe.Add(a, uint32(K)+184)) = b1
	ir = *(*int32)(unsafe.Add(a, uint32(K)+180))
	if uint32(b1) <= uint32(ir) {
		ai = b0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K)+180)) = b1
	ai = b0
t:
	if bF == 1 {
		goto aS
	}
	A = 0
	if ai == A {
		h = A
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+20))
	eE = cs + 1
	if eE < 0 {
		goto aT
	}
	ls = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if cs == ls {
		goto aU
	}
	eF = eE
aV:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = eF
	lv = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lw = 228
	*(*uint8)(unsafe.Add(a, uint32(lv+cs))) = uint8(lw)
	lx = *(*int32)(unsafe.Add(a, uint32(P)+184))
	ct = lx + 1
	*(*int32)(unsafe.Add(a, uint32(P)+184)) = ct
	ly = *(*int32)(unsafe.Add(a, uint32(P)+180))
	if uint32(ly) < uint32(ct) {
		goto aW
	}
aX:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	eG = cu + 2
	if eG < 0 {
		goto aY
	}
	lB = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if uint32(lB-cu) <= 1 {
		goto aZ
	}
	eH = eG
a0:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = eH
	lE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	lF = 3341
	*(*uint16)(unsafe.Add(a, uint32(lE+cu))) = uint16(lF)
	lG = *(*int32)(unsafe.Add(a, uint32(Q)+184))
	cv = lG + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+184)) = cv
	lH = *(*int32)(unsafe.Add(a, uint32(Q)+180))
	if uint32(lH) < uint32(cv) {
		goto a1
	}
a2:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eI = cw + 1
	if eI < 0 {
		goto a3
	}
	lK = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if cw == lK {
		goto a4
	}
	eJ = eI
a5:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = eJ
	lN = *(*int32)(unsafe.Add(a, uint32(w)+300))
	eK = 1
	*(*int32)(unsafe.Add(a, uint32(w)+300)) = lN + eK
	lO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	lP = 77
	*(*uint8)(unsafe.Add(a, uint32(lO+cw))) = uint8(lP)
	lQ = *(*int32)(unsafe.Add(a, uint32(w)+184))
	cx = lQ - eK
	*(*int32)(unsafe.Add(a, uint32(w)+184)) = cx
	lR = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(lR) < uint32(cx) {
		goto a6
	}
a7:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(R)+20))
	eL = cy + 1
	if eL < 0 {
		goto a8
	}
	lU = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if cy == lU {
		goto a9
	}
	eM = eL
ba:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = eM
	lX = *(*int32)(unsafe.Add(a, uint32(R)+16))
	lY = 2
	*(*uint8)(unsafe.Add(a, uint32(lX+cy))) = uint8(lY)
	lZ = *(*int32)(unsafe.Add(a, uint32(R)+184))
	cz = lZ + 1
	*(*int32)(unsafe.Add(a, uint32(R)+184)) = cz
	l2 = *(*int32)(unsafe.Add(a, uint32(R)+180))
	if uint32(cz) <= uint32(l2) {
		ab = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(R)+180)) = cz
	ab = A
E:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eN = 1
	l3 = 0
	eO = eN
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eP = aY + 4
	if eP < 0 {
		goto bc
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if uint32(l4-aY) <= 3 {
		goto bd
	}
	eQ = eP
be:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = eQ
	l7 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	l8 = 230
	*(*uint8)(unsafe.Add(a, uint32(l7+aY))) = uint8(l8)
	l9 = *(*int32)(unsafe.Add(a, uint32(B)+184))
	cA = l9 + 1
	*(*int32)(unsafe.Add(a, uint32(B)+184)) = cA
	ma = *(*int32)(unsafe.Add(a, uint32(B)+180))
	if uint32(ma) < uint32(cA) {
		goto bf
	}
bg:
	mb = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eR = mb + aY
	*(*uint16)(unsafe.Add(a, uint32(eR)+1)) = uint16(eN)
	*(*uint8)(unsafe.Add(a, uint32(eR+3))) = uint8(l3)
	eS = eO - 1
	if eS != 0 {
		eO = eS
		goto bb
	}
	cB = 1
F:
	if cB == 0 {
		h = ab
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	me = Fn3011(m, e, 198, 536871137)
	a = m.M
	b = m.StepsLeft
	if me == 0 {
		a1 = x
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eT = cC + 1
	if eT < 0 {
		goto v
	}
	cD = e + 12
	mf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cC == mf {
		goto bh
	}
	eU = eT
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eU
	mi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mj = 0
	*(*uint8)(unsafe.Add(a, uint32(mi+cC))) = uint8(mj)
	mk = *(*int32)(unsafe.Add(a, uint32(e)+184))
	cE = mk + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = cE
	ml = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(ml) < uint32(cE) {
		goto bj
	}
bk:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eV = aZ + 4
	if eV < 0 {
		goto v
	}
	mm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(mm-aZ) <= 3 {
		goto bl
	}
	eW = eV
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eW
	mp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mq = 230
	*(*uint8)(unsafe.Add(a, uint32(mp+aZ))) = uint8(mq)
	mr = *(*int32)(unsafe.Add(a, uint32(e)+184))
	cF = mr + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = cF
	ms = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(ms) < uint32(cF) {
		goto bn
	}
bo:
	mt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eX = mt + aZ
	mu = 2
	*(*uint16)(unsafe.Add(a, uint32(eX)+1)) = uint16(mu)
	eY = 3
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(eX+eY))) = uint8(eZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e0 = a0 + eY
	if e0 < eZ {
		goto v
	}
	mv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(mv-a0) <= 2 {
		goto bp
	}
	e1 = e0
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e1
	cG = 1
	my = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = my + cG
	mz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e2 = mz + a0
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(e2)+2)) = uint8(mA)
	mB = 373
	*(*uint16)(unsafe.Add(a, uint32(e2))) = uint16(mB)
	mC = *(*int32)(unsafe.Add(a, uint32(e)+184))
	mD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(mD+a0)+1)))
	cH = mC + (mE ^ -1)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = cH
	mF = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(cH) <= uint32(mF) {
		a1 = cG
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = cH
	a1 = cG
u:
	a2 = a1
w:
	if a2 == 0 {
		h = ab
		goto a
	}
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(e3)
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -1
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = mI
	g = f + 8
	mJ = m.G0
	cI = mJ - 16
	m.G0 = cI
	mK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if mK != 0 {
		goto G
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if mL == 0 {
		goto G
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if e4 != 0 {
		goto br
	}
bs:
	mP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mQ
	mR = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(mR)
G:
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	mS = Fn2990(m, e6, 155, f+12)
	a = m.M
	b = m.StepsLeft
	if mS == 0 {
		a4 = e5
		goto x
	}
	m.StepsLeft = b - 1
	mT = Fn2991(m, e6, cI+12)
	a = m.M
	b = m.StepsLeft
	if mT == 0 {
		a4 = e5
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	mU = *(*int32)(unsafe.Add(a, uint32(al)+184))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = mU
	e7 = 1
	mV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if mV != 0 {
		a4 = e7
		goto x
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if mW != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = al + 424
	mX = *(*int32)(unsafe.Add(a, uint32(al)+424))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = mX
	*(*int32)(unsafe.Add(a, uint32(al)+424)) = f + 28
	mY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+80))
	m0 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(m0)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = mZ
	a4 = e7
x:
	m.G0 = cI + 16
	if a4 == 0 {
		am = ab
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m1 = 170
	m2 = 9
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	e8 = a5 + 2
	if e8 < 0 {
		goto bu
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if uint32(m5-a5) <= 1 {
		goto bv
	}
	e9 = e8
bw:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = e9
	m8 = 25498320
	m9 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if m9&1 != 0 {
		goto bx
	}
by:
	nb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fa = nb + a5
	*(*uint8)(unsafe.Add(a, uint32(fa)+1)) = uint8(m2)
	*(*uint8)(unsafe.Add(a, uint32(fa))) = uint8(m1)
	fb = int32(*(*int8)(unsafe.Add(a, _consts[10])))
	if 0 <= fb {
		fc = fb
		goto bz
	}
	nc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(nc+a5)+1)))
	fc = nd + 2
bz:
	ne = int32(*(*int8)(unsafe.Add(a, _consts[11])))
	nf = *(*int32)(unsafe.Add(a, uint32(t)+184))
	cJ = ne + (nf - fc)
	*(*int32)(unsafe.Add(a, uint32(t)+184)) = cJ
	ng = *(*int32)(unsafe.Add(a, uint32(t)+180))
	if uint32(ng) < uint32(cJ) {
		goto bA
	}
bB:
	cK = 1
H:
	if cK == 0 {
		am = ab
		goto f
	}
	nh = m.G0
	X = nh - 16
	m.G0 = X
	ni = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ni != 0 {
		goto I
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if nj == 0 {
		goto I
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if fd != 0 {
		goto bC
	}
bD:
	nn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	no = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(nn))) = no
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(np)
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a7 == -1 {
		goto J
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = -1
	m.StepsLeft = b - 1
	nq = Fn2991(m, fe, X+8)
	a = m.M
	b = m.StepsLeft
	if nq == 0 {
		goto bE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ff = a8 - a7
	fg = 0
	if base.B2i32(ff < a8)^base.B2i32(fg < a7) == fg {
		goto bF
	}
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = l + 48
	m.StepsLeft = b
	return aa
aa:
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(gq)
	goto ab
Z:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cY = bG + 1
	if cY < 0 {
		goto bG
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bG == f9 {
		goto bH
	}
	cZ = cY
bI:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cZ
	gc = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gd = 52
	*(*uint8)(unsafe.Add(a, uint32(gc+bG))) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(E)+184))
	bH = ge + 1
	*(*int32)(unsafe.Add(a, uint32(E)+184)) = bH
	gf = *(*int32)(unsafe.Add(a, uint32(E)+180))
	if uint32(gf) < uint32(bH) {
		goto bJ
	}
bK:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c0 = bI + 1
	if c0 < 0 {
		goto bL
	}
	gi = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if bI == gi {
		goto bM
	}
	c1 = c0
bN:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c1
	gl = *(*int32)(unsafe.Add(a, uint32(y)+300))
	*(*int32)(unsafe.Add(a, uint32(y)+300)) = gl + 1
	gm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gn = 21
	*(*uint8)(unsafe.Add(a, uint32(gm+bI))) = uint8(gn)
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+184))
	gp = *(*int32)(unsafe.Add(a, uint32(y)+180))
	if uint32(c2) <= uint32(gp) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y)+180)) = c2
	goto p
bG:
	f7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(f7)+74)) = uint8(f8)
	aa = x
	goto d
bH:
	m.StepsLeft = b - 1
	ga = Fn11124(m, E+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ga == 0 {
		aa = x
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cZ = gb + 1
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(E)+180)) = bH
	goto bK
bL:
	gg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(gg)+74)) = uint8(gh)
	aa = x
	goto d
bM:
	m.StepsLeft = b - 1
	gj = Fn11124(m, y+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gj == 0 {
		aa = x
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c1 = gk + 1
	goto bN
ac:
	gr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gs = 1
	*(*uint8)(unsafe.Add(a, uint32(gr)+74)) = uint8(gs)
	aa = x
	goto d
ad:
	m.StepsLeft = b - 1
	gu = Fn11124(m, F+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gu == 0 {
		aa = x
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(F)+20))
	c4 = gv + 1
	goto ae
e:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if or == 0 {
		aa = ac
		goto d
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if f5 != 0 {
		goto bO
	}
bP:
	ov = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ow = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ow
	aa = ac
	goto d
af:
	an = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gE = *(*int32)(unsafe.Add(a, uint32(an)+140))
	gF = *(*int32)(unsafe.Add(a, uint32(an)+144))
	*(*int32)(unsafe.Add(a, uint32(gE+gF<<2))) = c6
	gG = *(*int32)(unsafe.Add(a, uint32(an)+144))
	*(*int32)(unsafe.Add(a, uint32(an)+144)) = gG + 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = j + 48
	if bt == 0 {
		ac = x
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(S)+20))
	fN = cT + 2
	if fN < 0 {
		goto bQ
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if uint32(n8-cT) <= 1 {
		goto bR
	}
	fO = fN
bS:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = fO
	ob = *(*int32)(unsafe.Add(a, uint32(S)+16))
	fP = ob + cT
	*(*uint8)(unsafe.Add(a, uint32(fP)+1)) = uint8(bF)
	oc = 218
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(oc)
	od = *(*int32)(unsafe.Add(a, uint32(S)+184))
	cU = od - 3
	*(*int32)(unsafe.Add(a, uint32(S)+184)) = cU
	oe = *(*int32)(unsafe.Add(a, uint32(S)+180))
	if uint32(oe) < uint32(cU) {
		goto bT
	}
bU:
	D = l + 8
	of = m.G0
	Z = of - 16
	m.G0 = Z
	og = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if og != 0 {
		goto K
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+36)))
	if oh == 0 {
		goto K
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if fQ != 0 {
		goto bV
	}
bW:
	ol = *(*int32)(unsafe.Add(a, uint32(D)+20))
	om = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(ol))) = om
	on = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(on)
K:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bv == -1 {
		goto L
	}
	fR = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = -1
	m.StepsLeft = b - 1
	oo = Fn2991(m, fR, Z+8)
	a = m.M
	b = m.StepsLeft
	if oo == 0 {
		goto bX
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fS = bw - bv
	fT = 0
	if base.B2i32(fS < bw)^base.B2i32(fT < bv) == fT {
		goto bY
	}
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gV = 1
	*(*uint8)(unsafe.Add(a, uint32(gU)+74)) = uint8(gV)
	bt = 0
	goto h
aj:
	m.StepsLeft = b - 1
	gX = Fn11124(m, G+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gX != 0 {
		gY = *(*int32)(unsafe.Add(a, uint32(G)+20))
		db = gY + 1
		goto ak
	}
	bt = 0
	goto h
al:
	*(*int32)(unsafe.Add(a, uint32(G)+180)) = bN
	goto am
b:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if n0 == 0 {
		bt = C
		goto h
	}
	fM = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if fM != 0 {
		goto bZ
	}
b0:
	n4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	n5 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n5
	bt = C
	goto h
an:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+28))
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+140))
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)+144))
	*(*int32)(unsafe.Add(a, uint32(g7+g8<<2))) = dc
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+144))
	*(*int32)(unsafe.Add(a, uint32(ap)+144)) = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(hm)+74)) = uint8(hn)
	C = ae
	goto b
ar:
	m.StepsLeft = b - 1
	hp = Fn11124(m, H+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hp == 0 {
		C = ae
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	dh = hq + 1
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(H)+180)) = bQ
	goto au
av:
	hv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(hv)+74)) = uint8(hw)
	C = 0
	goto b
aw:
	m.StepsLeft = b - 1
	hy = Fn11124(m, I+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hy != 0 {
		hz = *(*int32)(unsafe.Add(a, uint32(I)+20))
		dj = hz + 1
		goto ax
	}
	C = 0
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(I)+180)) = bS
	goto az
aA:
	hE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hF = 1
	*(*uint8)(unsafe.Add(a, uint32(hE)+74)) = uint8(hF)
	C = 0
	goto b
aB:
	m.StepsLeft = b - 1
	hH = Fn11124(m, J+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if hH != 0 {
		hI = *(*int32)(unsafe.Add(a, uint32(J)+20))
		dl = hI + 1
		goto aC
	}
	C = 0
	goto b
aD:
	*(*int32)(unsafe.Add(a, uint32(J)+180)) = bU
	goto aE
aF:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(ar)+140))
	hR = *(*int32)(unsafe.Add(a, uint32(ar)+144))
	*(*int32)(unsafe.Add(a, uint32(hQ+hR<<2))) = dm
	hS = *(*int32)(unsafe.Add(a, uint32(ar)+144))
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = hS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto aG
aJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = -1
	m.StepsLeft = b - 1
	hY = Fn2991(m, bV, ah+12)
	a = m.M
	b = m.StepsLeft
	if hY == 0 {
		ax = ag
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dn = at - as
	do = 0
	if base.B2i32(dn < at)^base.B2i32(do < as) == do {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)))
	dt = h0
	goto aI
b2:
	hZ = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	au = as
	dp = dn
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = au + (hZ + 1)
	bW = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp
	if bW == 0 {
		goto b4
	}
	av = au + bW
	if base.B2i32(bW < 0) != base.B2i32(av < au) {
		goto b1
	}
	dr = at - av
	ds = 0
	if base.B2i32(dr < at)^base.B2i32(ds < av) == ds {
		au = av
		dp = dr
		goto b5
	}
	goto b3
aK:
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(h9)+74)) = uint8(ia)
	bY = 0
	goto D
aL:
	m.StepsLeft = b - 1
	ic = Fn2959(m, T+12, 2)
	a = m.M
	b = m.StepsLeft
	if ic != 0 {
		id = *(*int32)(unsafe.Add(a, uint32(T)+20))
		dw = id + 2
		goto aM
	}
	bY = 0
	goto D
aN:
	*(*int32)(unsafe.Add(a, uint32(T)+180)) = dy
	goto aO
aP:
	ij = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ik = 1
	*(*uint8)(unsafe.Add(a, uint32(ij)+74)) = uint8(ik)
	ai = 0
	goto t
aQ:
	m.StepsLeft = b - 1
	im = Fn11124(m, K+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if im != 0 {
		in = *(*int32)(unsafe.Add(a, uint32(K)+20))
		dA = in + 1
		goto aR
	}
	ai = 0
	goto t
a:
	m.G0 = f + 48
	if h == 0 {
		C = ag
		goto b
	}
	nO = m.G0
	Y = nO - 16
	m.G0 = Y
	nP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if nP != 0 {
		goto M
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if nQ == 0 {
		goto M
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if fx != 0 {
		goto b6
	}
b7:
	nU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nV
	nW = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(nW)
M:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bj == -1 {
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = -1
	m.StepsLeft = b - 1
	nX = Fn2991(m, fy, Y+8)
	a = m.M
	b = m.StepsLeft
	if nX == 0 {
		goto b8
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fz = bk - bj
	fA = 0
	if base.B2i32(fz < bk)^base.B2i32(fA < bj) == fA {
		goto b9
	}
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	z = 0
	if ai == z {
		h = z
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	dB = b2 + 1
	if dB < 0 {
		goto ca
	}
	iu = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if b2 == iu {
		goto cb
	}
	dC = dB
cc:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = dC
	ix = *(*int32)(unsafe.Add(a, uint32(L)+16))
	iy = 228
	*(*uint8)(unsafe.Add(a, uint32(ix+b2))) = uint8(iy)
	iz = *(*int32)(unsafe.Add(a, uint32(L)+184))
	b3 = iz + 1
	*(*int32)(unsafe.Add(a, uint32(L)+184)) = b3
	iA = *(*int32)(unsafe.Add(a, uint32(L)+180))
	if uint32(iA) < uint32(b3) {
		goto cd
	}
ce:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	dD = b4 + 2
	if dD < 0 {
		goto cf
	}
	iD = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if uint32(iD-b4) <= 1 {
		goto cg
	}
	dE = dD
ch:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = dE
	iG = *(*int32)(unsafe.Add(a, uint32(N)+16))
	iH = 3597
	*(*uint16)(unsafe.Add(a, uint32(iG+b4))) = uint16(iH)
	iI = *(*int32)(unsafe.Add(a, uint32(N)+184))
	b5 = iI + 1
	*(*int32)(unsafe.Add(a, uint32(N)+184)) = b5
	iJ = *(*int32)(unsafe.Add(a, uint32(N)+180))
	if uint32(iJ) < uint32(b5) {
		goto ci
	}
cj:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dF = b6 + 1
	if dF < 0 {
		goto ck
	}
	iM = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if b6 == iM {
		goto cl
	}
	dG = dF
cm:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = dG
	iP = *(*int32)(unsafe.Add(a, uint32(v)+300))
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(v)+300)) = iP + dH
	iQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	iR = 77
	*(*uint8)(unsafe.Add(a, uint32(iQ+b6))) = uint8(iR)
	iS = *(*int32)(unsafe.Add(a, uint32(v)+184))
	b7 = iS - dH
	*(*int32)(unsafe.Add(a, uint32(v)+184)) = b7
	iT = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(iT) < uint32(b7) {
		goto cn
	}
co:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	dI = b8 + 1
	if dI < 0 {
		goto cp
	}
	iW = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if b8 == iW {
		goto cq
	}
	dJ = dI
cr:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = dJ
	iZ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	i0 = 52
	*(*uint8)(unsafe.Add(a, uint32(iZ+b8))) = uint8(i0)
	i1 = *(*int32)(unsafe.Add(a, uint32(O)+184))
	b9 = i1 + 1
	*(*int32)(unsafe.Add(a, uint32(O)+184)) = b9
	i2 = *(*int32)(unsafe.Add(a, uint32(O)+180))
	if uint32(i2) < uint32(b9) {
		goto cs
	}
ct:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -1
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i3
	c = f + 8
	i4 = m.G0
	ca = i4 - 16
	m.G0 = ca
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i5 != 0 {
		goto O
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if i6 == 0 {
		goto O
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dK != 0 {
		goto cu
	}
cv:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jb
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(jc)
O:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	jd = Fn2990(m, dM, 154, f+12)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		az = dL
		goto y
	}
	m.StepsLeft = b - 1
	je = Fn2991(m, dM, ca+12)
	a = m.M
	b = m.StepsLeft
	if je == 0 {
		az = dL
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	jf = *(*int32)(unsafe.Add(a, uint32(aj)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jf
	dN = 1
	jg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if jg != 0 {
		az = dN
		goto y
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if jh != 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj + 424
	ji = *(*int32)(unsafe.Add(a, uint32(aj)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ji
	*(*int32)(unsafe.Add(a, uint32(aj)+424)) = f + 28
	jj = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+80))
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(jl)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jk
	az = dN
y:
	m.G0 = ca + 16
	if az == 0 {
		V = U
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jm = 226
	aA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dO = aA + 1
	if dO < 0 {
		goto cx
	}
	jp = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aA == jp {
		goto cy
	}
	dP = dO
cz:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dP
	js = 25498768
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if jt&1 != 0 {
		goto cA
	}
cB:
	jv = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*uint8)(unsafe.Add(a, uint32(jv+aA))) = uint8(jm)
	dQ = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if 0 <= dQ {
		dR = dQ
		goto cC
	}
	jw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(jw+aA)+1)))
	dR = jx + 2
cC:
	jy = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	jz = *(*int32)(unsafe.Add(a, uint32(n)+184))
	cb = jy + (jz - dR)
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = cb
	jA = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(jA) < uint32(cb) {
		goto cD
	}
cE:
	cc = 1
P:
	if cc == 0 {
		V = U
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jB = 228
	aB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dS = aB + 1
	if dS < 0 {
		goto cF
	}
	jE = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aB == jE {
		goto cG
	}
	dT = dS
cH:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dT
	jH = 25498784
	jI = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if jI&1 != 0 {
		goto cI
	}
cJ:
	jK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*uint8)(unsafe.Add(a, uint32(jK+aB))) = uint8(jB)
	dU = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	if 0 <= dU {
		dV = dU
		goto cK
	}
	jL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(jL+aB)+1)))
	dV = jM + 2
cK:
	jN = int32(*(*int8)(unsafe.Add(a, _consts[17])))
	jO = *(*int32)(unsafe.Add(a, uint32(o)+184))
	cd = jN + (jO - dV)
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = cd
	jP = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(jP) < uint32(cd) {
		goto cL
	}
cM:
	ce = 1
Q:
	if ce == 0 {
		V = U
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dW = 13
	aC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dX = aC + 2
	if dX < 0 {
		goto cN
	}
	jS = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(jS-aC) <= 1 {
		goto cO
	}
	dY = dX
cP:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dY
	jV = 25497064
	jW = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if jW&1 != 0 {
		goto cQ
	}
cR:
	jY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dZ = jY + aC
	*(*uint8)(unsafe.Add(a, uint32(dZ)+1)) = uint8(dW)
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(dW)
	d0 = int32(*(*int8)(unsafe.Add(a, _consts[19])))
	if 0 <= d0 {
		d1 = d0
		goto cS
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(jZ+aC)+1)))
	d1 = j0 + 2
cS:
	j1 = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	j2 = *(*int32)(unsafe.Add(a, uint32(p)+184))
	cf = j1 + (j2 - d1)
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = cf
	j3 = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(j3) < uint32(cf) {
		goto cT
	}
cU:
	cg = 1
R:
	if cg == 0 {
		V = U
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j4 = 77
	aD = *(*int32)(unsafe.Add(a, uint32(q)+20))
	d2 = aD + 1
	if d2 < 0 {
		goto cV
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aD == j7 {
		goto cW
	}
	d3 = d2
cX:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = d3
	ka = 25497576
	kb = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if kb&1 != 0 {
		goto cY
	}
cZ:
	kd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*uint8)(unsafe.Add(a, uint32(kd+aD))) = uint8(j4)
	d4 = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	if 0 <= d4 {
		d5 = d4
		goto c0
	}
	ke = *(*int32)(unsafe.Add(a, uint32(q)+16))
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(ke+aD)+1)))
	d5 = kf + 2
c0:
	kg = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	kh = *(*int32)(unsafe.Add(a, uint32(q)+184))
	ch = kg + (kh - d5)
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = ch
	ki = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(ki) < uint32(ch) {
		goto c1
	}
c2:
	ci = 1
S:
	if ci == 0 {
		V = U
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kj = 3
	aE = *(*int32)(unsafe.Add(a, uint32(r)+20))
	d6 = aE + 1
	if d6 < 0 {
		goto c3
	}
	km = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aE == km {
		goto c4
	}
	d7 = d6
c5:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d7
	kp = 25496984
	kq = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if kq&1 != 0 {
		goto c6
	}
c7:
	ks = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*uint8)(unsafe.Add(a, uint32(ks+aE))) = uint8(kj)
	d8 = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	if 0 <= d8 {
		d9 = d8
		goto c8
	}
	kt = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(kt+aE)+1)))
	d9 = ku + 2
c8:
	kv = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	kw = *(*int32)(unsafe.Add(a, uint32(r)+184))
	cj = kv + (kw - d9)
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = cj
	kx = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if uint32(kx) < uint32(cj) {
		goto c9
	}
da:
	ck = 1
T:
	if ck == 0 {
		V = U
		goto c
	}
	ea = 0
	ky = m.G0
	ak = ky - 16
	m.G0 = ak
	kz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if kz != 0 {
		goto U
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if kA == 0 {
		goto U
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eb != 0 {
		goto db
	}
dc:
	kE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kF
	kG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(kG)
U:
	kH = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	kI = Fn2990(m, kH, 153, f+16)
	a = m.M
	b = m.StepsLeft
	if kI == 0 {
		aL = ea
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG != -1 {
		goto dd
	}
	ei = cl
de:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	kM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ei)+184)) = kM
	ej = 1
	kN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if kN != 0 {
		aL = ej
		goto z
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if kO != 0 {
		goto df
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aK + 424
	kP = *(*int32)(unsafe.Add(a, uint32(aK)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kP
	*(*int32)(unsafe.Add(a, uint32(aK)+424)) = f + 28
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+80))
	kS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(kS)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = kR
	aL = ej
z:
	m.G0 = ak + 16
	if aL == 0 {
		V = U
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kT = 2
	aM = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ek = aM + 1
	if ek < 0 {
		goto dg
	}
	kW = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aM == kW {
		goto dh
	}
	el = ek
di:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = el
	kZ = 25496976
	k0 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if k0&1 != 0 {
		goto dj
	}
dk:
	k2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*uint8)(unsafe.Add(a, uint32(k2+aM))) = uint8(kT)
	em = int32(*(*int8)(unsafe.Add(a, _consts[28])))
	if 0 <= em {
		en = em
		goto dl
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(k3+aM)+1)))
	en = k4 + 2
dl:
	k5 = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	k6 = *(*int32)(unsafe.Add(a, uint32(s)+184))
	cn = k5 + (k6 - en)
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = cn
	k7 = *(*int32)(unsafe.Add(a, uint32(s)+180))
	if uint32(k7) < uint32(cn) {
		goto dm
	}
dn:
	co = 1
V:
	if co == 0 {
		V = U
		goto c
	}
	k8 = m.G0
	W = k8 - 16
	m.G0 = W
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k9 != 0 {
		goto W
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if la == 0 {
		goto W
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eo != 0 {
		goto do
	}
dp:
	le = *(*int32)(unsafe.Add(a, uint32(c)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(le))) = lf
	lg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(lg)
W:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO == -1 {
		goto X
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = -1
	m.StepsLeft = b - 1
	lh = Fn2991(m, ep, W+8)
	a = m.M
	b = m.StepsLeft
	if lh == 0 {
		goto dq
	}
	aP = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eq = aP - aO
	er = 0
	if base.B2i32(eq < aP)^base.B2i32(er < aO) == er {
		goto dr
	}
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	is = *(*int32)(unsafe.Add(a, uint32(L)+4))
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(is)+74)) = uint8(it)
	h = z
	goto a
cb:
	m.StepsLeft = b - 1
	iv = Fn11124(m, L+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if iv == 0 {
		h = z
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(L)+20))
	dC = iw + 1
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(L)+180)) = b3
	goto ce
cf:
	iB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iC = 1
	*(*uint8)(unsafe.Add(a, uint32(iB)+74)) = uint8(iC)
	h = z
	goto a
cg:
	m.StepsLeft = b - 1
	iE = Fn11124(m, N+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if iE == 0 {
		h = z
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(N)+20))
	dE = iF + 2
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(N)+180)) = b5
	goto cj
ck:
	iK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iL = 1
	*(*uint8)(unsafe.Add(a, uint32(iK)+74)) = uint8(iL)
	h = z
	goto a
cl:
	m.StepsLeft = b - 1
	iN = Fn11124(m, v+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if iN == 0 {
		h = z
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dG = iO + 1
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = b7
	goto co
cp:
	iU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iV = 1
	*(*uint8)(unsafe.Add(a, uint32(iU)+74)) = uint8(iV)
	h = z
	goto a
cq:
	m.StepsLeft = b - 1
	iX = Fn11124(m, O+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if iX == 0 {
		h = z
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(O)+20))
	dJ = iY + 1
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(O)+180)) = b9
	goto ct
c:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if lk != 0 {
		goto ds
	}
dt:
	if V != 0 {
		ab = z
		goto E
	}
	h = z
	goto a
cu:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i7 = *(*int32)(unsafe.Add(a, uint32(ay)+140))
	i8 = *(*int32)(unsafe.Add(a, uint32(ay)+144))
	*(*int32)(unsafe.Add(a, uint32(i7+i8<<2))) = dK
	i9 = *(*int32)(unsafe.Add(a, uint32(ay)+144))
	*(*int32)(unsafe.Add(a, uint32(ay)+144)) = i9 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto cv
cw:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	jn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jo = 1
	*(*uint8)(unsafe.Add(a, uint32(jn)+74)) = uint8(jo)
	cc = 0
	goto P
cy:
	m.StepsLeft = b - 1
	jq = Fn2959(m, n+12, 1)
	a = m.M
	b = m.StepsLeft
	if jq != 0 {
		jr = *(*int32)(unsafe.Add(a, uint32(n)+20))
		dP = jr + 1
		goto cz
	}
	cc = 0
	goto P
cA:
	ju = *(*int32)(unsafe.Add(a, uint32(n)+300))
	*(*int32)(unsafe.Add(a, uint32(n)+300)) = ju + 1
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = cb
	goto cE
cF:
	jC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jD = 1
	*(*uint8)(unsafe.Add(a, uint32(jC)+74)) = uint8(jD)
	ce = 0
	goto Q
cG:
	m.StepsLeft = b - 1
	jF = Fn2959(m, o+12, 1)
	a = m.M
	b = m.StepsLeft
	if jF != 0 {
		jG = *(*int32)(unsafe.Add(a, uint32(o)+20))
		dT = jG + 1
		goto cH
	}
	ce = 0
	goto Q
cI:
	jJ = *(*int32)(unsafe.Add(a, uint32(o)+300))
	*(*int32)(unsafe.Add(a, uint32(o)+300)) = jJ + 1
	goto cJ
cL:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = cd
	goto cM
cN:
	jQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(jQ)+74)) = uint8(jR)
	cg = 0
	goto R
cO:
	m.StepsLeft = b - 1
	jT = Fn2959(m, p+12, 2)
	a = m.M
	b = m.StepsLeft
	if jT != 0 {
		jU = *(*int32)(unsafe.Add(a, uint32(p)+20))
		dY = jU + 2
		goto cP
	}
	cg = 0
	goto R
cQ:
	jX = *(*int32)(unsafe.Add(a, uint32(p)+300))
	*(*int32)(unsafe.Add(a, uint32(p)+300)) = jX + 1
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = cf
	goto cU
cV:
	j5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j5)+74)) = uint8(j6)
	ci = 0
	goto S
cW:
	m.StepsLeft = b - 1
	j8 = Fn2959(m, q+12, 1)
	a = m.M
	b = m.StepsLeft
	if j8 != 0 {
		j9 = *(*int32)(unsafe.Add(a, uint32(q)+20))
		d3 = j9 + 1
		goto cX
	}
	ci = 0
	goto S
cY:
	kc = *(*int32)(unsafe.Add(a, uint32(q)+300))
	*(*int32)(unsafe.Add(a, uint32(q)+300)) = kc + 1
	goto cZ
c1:
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = ch
	goto c2
c3:
	kk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kl = 1
	*(*uint8)(unsafe.Add(a, uint32(kk)+74)) = uint8(kl)
	ck = 0
	goto T
c4:
	m.StepsLeft = b - 1
	kn = Fn2959(m, r+12, 1)
	a = m.M
	b = m.StepsLeft
	if kn != 0 {
		ko = *(*int32)(unsafe.Add(a, uint32(r)+20))
		d7 = ko + 1
		goto c5
	}
	ck = 0
	goto T
c6:
	kr = *(*int32)(unsafe.Add(a, uint32(r)+300))
	*(*int32)(unsafe.Add(a, uint32(r)+300)) = kr + 1
	goto c7
c9:
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = cj
	goto da
db:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kB = *(*int32)(unsafe.Add(a, uint32(aF)+140))
	kC = *(*int32)(unsafe.Add(a, uint32(aF)+144))
	*(*int32)(unsafe.Add(a, uint32(kB+kC<<2))) = eb
	kD = *(*int32)(unsafe.Add(a, uint32(aF)+144))
	*(*int32)(unsafe.Add(a, uint32(aF)+144)) = kD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto dc
df:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
du:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = -1
	m.StepsLeft = b - 1
	kJ = Fn2991(m, cl, ak+12)
	a = m.M
	b = m.StepsLeft
	if kJ == 0 {
		aL = ea
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ec = aH - aG
	ed = 0
	if base.B2i32(ec < aH)^base.B2i32(ed < aG) == ed {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	kL = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = kL
	goto de
dv:
	kK = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	aI = aG
	ee = ec
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = aI + (kK + 1)
	cm = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = ee
	if cm == 0 {
		goto dx
	}
	aJ = aI + cm
	if base.B2i32(cm < 0) != base.B2i32(aJ < aI) {
		goto du
	}
	eg = aH - aJ
	eh = 0
	if base.B2i32(eg < aH)^base.B2i32(eh < aJ) == eh {
		aI = aJ
		ee = eg
		goto dy
	}
	goto dw
dg:
	kU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kV = 1
	*(*uint8)(unsafe.Add(a, uint32(kU)+74)) = uint8(kV)
	co = 0
	goto V
dh:
	m.StepsLeft = b - 1
	kX = Fn2959(m, s+12, 1)
	a = m.M
	b = m.StepsLeft
	if kX != 0 {
		kY = *(*int32)(unsafe.Add(a, uint32(s)+20))
		el = kY + 1
		goto di
	}
	co = 0
	goto V
dj:
	k1 = *(*int32)(unsafe.Add(a, uint32(s)+300))
	*(*int32)(unsafe.Add(a, uint32(s)+300)) = k1 + 1
	goto dk
dm:
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = cn
	goto dn
dz:
	V = aW
	goto c
do:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lb = *(*int32)(unsafe.Add(a, uint32(aN)+140))
	lc = *(*int32)(unsafe.Add(a, uint32(aN)+144))
	*(*int32)(unsafe.Add(a, uint32(lb+lc<<2))) = eo
	ld = *(*int32)(unsafe.Add(a, uint32(aN)+144))
	*(*int32)(unsafe.Add(a, uint32(aN)+144)) = ld + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto dp
l:
	m.G0 = W + 16
	goto dz
X:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS == -1 {
		goto dA
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = -1
	m.StepsLeft = b - 1
	cq = Fn2991(m, ew, W+12)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		aW = cq
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ex = aT - aS
	ey = 0
	if base.B2i32(ex < aT)^base.B2i32(ey < aS) == ey {
		goto dB
	}
dC:
	goto k
dq:
	aW = 0
	goto l
dr:
	li = *(*int32)(unsafe.Add(a, uint32(ep)+16))
	aQ = aO
	es = eq
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = aQ + (li + 1)
	cp = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = es
	if cp == 0 {
		goto X
	}
	aR = aQ + cp
	if base.B2i32(cp < 0) != base.B2i32(aR < aQ) {
		goto k
	}
	eu = aP - aR
	ev = 0
	if base.B2i32(eu < aP)^base.B2i32(ev < aR) == ev {
		aQ = aR
		es = eu
		goto dD
	}
	goto k
dA:
	aW = 1
	goto l
dB:
	lj = *(*int32)(unsafe.Add(a, uint32(ew)+16))
	aU = aS
	ez = ex
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = aU + (lj + 1)
	cr = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = ez
	if cr == 0 {
		aW = cq
		goto l
	}
	aV = aU + cr
	if base.B2i32(cr < 0) != base.B2i32(aV < aU) {
		goto k
	}
	eB = aT - aV
	eC = 0
	if base.B2i32(eB < aT)^base.B2i32(eC < aV) == eC {
		aU = aV
		ez = eB
		goto dE
	}
	goto dC
ds:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if eD != 0 {
		goto dF
	}
dG:
	lo = *(*int32)(unsafe.Add(a, uint32(f)+28))
	lp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lp
	goto dt
dF:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ll = *(*int32)(unsafe.Add(a, uint32(aX)+140))
	lm = *(*int32)(unsafe.Add(a, uint32(aX)+144))
	*(*int32)(unsafe.Add(a, uint32(ll+lm<<2))) = eD
	ln = *(*int32)(unsafe.Add(a, uint32(aX)+144))
	*(*int32)(unsafe.Add(a, uint32(aX)+144)) = ln + 1
	goto dG
aT:
	lq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lr = 1
	*(*uint8)(unsafe.Add(a, uint32(lq)+74)) = uint8(lr)
	h = A
	goto a
aU:
	m.StepsLeft = b - 1
	lt = Fn11124(m, P+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if lt == 0 {
		h = A
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(P)+20))
	eF = lu + 1
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(P)+180)) = ct
	goto aX
aY:
	lz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(lz)+74)) = uint8(lA)
	h = A
	goto a
aZ:
	m.StepsLeft = b - 1
	lC = Fn11124(m, Q+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if lC == 0 {
		h = A
		goto a
	}
	lD = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	eH = lD + 2
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(Q)+180)) = cv
	goto a2
a3:
	lI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lJ = 1
	*(*uint8)(unsafe.Add(a, uint32(lI)+74)) = uint8(lJ)
	h = A
	goto a
a4:
	m.StepsLeft = b - 1
	lL = Fn11124(m, w+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if lL == 0 {
		h = A
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eJ = lM + 1
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = cx
	goto a7
a8:
	lS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(lS)+74)) = uint8(lT)
	h = A
	goto a
a9:
	m.StepsLeft = b - 1
	lV = Fn11124(m, R+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if lV == 0 {
		h = A
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(R)+20))
	eM = lW + 1
	goto ba
bc:
	mc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(mc)+74)) = uint8(md)
	cB = 0
	goto F
bd:
	m.StepsLeft = b - 1
	l5 = Fn2959(m, B+12, 4)
	a = m.M
	b = m.StepsLeft
	if l5 != 0 {
		l6 = *(*int32)(unsafe.Add(a, uint32(B)+20))
		eQ = l6 + 4
		goto be
	}
	cB = 0
	goto F
bf:
	*(*int32)(unsafe.Add(a, uint32(B)+180)) = cA
	goto bg
v:
	mG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mH = 1
	*(*uint8)(unsafe.Add(a, uint32(mG)+74)) = uint8(mH)
	a2 = 0
	goto w
bh:
	m.StepsLeft = b - 1
	mg = Fn11124(m, cD, 1, 128)
	a = m.M
	b = m.StepsLeft
	if mg == 0 {
		a1 = x
		goto u
	}
	mh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eU = mh + 1
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = cE
	goto bk
bl:
	m.StepsLeft = b - 1
	mn = Fn11124(m, cD, 4, 128)
	a = m.M
	b = m.StepsLeft
	if mn == 0 {
		a2 = 0
		goto w
	}
	mo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eW = mo + 4
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = cF
	goto bo
bp:
	m.StepsLeft = b - 1
	mw = Fn11124(m, cD, 3, 128)
	a = m.M
	b = m.StepsLeft
	if mw == 0 {
		a2 = 0
		goto w
	}
	mx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e1 = mx + 3
	goto bq
f:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if nI == 0 {
		h = am
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if fw != 0 {
		goto dH
	}
dI:
	nM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	nN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nN
	h = am
	goto a
br:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mM = *(*int32)(unsafe.Add(a, uint32(a3)+140))
	mN = *(*int32)(unsafe.Add(a, uint32(a3)+144))
	*(*int32)(unsafe.Add(a, uint32(mM+mN<<2))) = e4
	mO = *(*int32)(unsafe.Add(a, uint32(a3)+144))
	*(*int32)(unsafe.Add(a, uint32(a3)+144)) = mO + 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	goto bs
bt:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	m3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m4 = 1
	*(*uint8)(unsafe.Add(a, uint32(m3)+74)) = uint8(m4)
	cK = 0
	goto H
bv:
	m.StepsLeft = b - 1
	m6 = Fn2959(m, t+12, 2)
	a = m.M
	b = m.StepsLeft
	if m6 != 0 {
		m7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
		e9 = m7 + 2
		goto bw
	}
	cK = 0
	goto H
bx:
	na = *(*int32)(unsafe.Add(a, uint32(t)+300))
	*(*int32)(unsafe.Add(a, uint32(t)+300)) = na + 1
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(t)+180)) = cJ
	goto bB
dJ:
	if bf == 0 {
		am = ab
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nt = 226
	bg = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fs = bg + 1
	if fs < 0 {
		goto dK
	}
	nw = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if bg == nw {
		goto dL
	}
	ft = fs
dM:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ft
	nz = 25498768
	nA = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if nA&1 != 0 {
		goto dN
	}
dO:
	nC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*uint8)(unsafe.Add(a, uint32(nC+bg))) = uint8(nt)
	fu = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if 0 <= fu {
		fv = fu
		goto dP
	}
	nD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD+bg)+1)))
	fv = nE + 2
dP:
	nF = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	nG = *(*int32)(unsafe.Add(a, uint32(u)+184))
	cO = nF + (nG - fv)
	*(*int32)(unsafe.Add(a, uint32(u)+184)) = cO
	nH = *(*int32)(unsafe.Add(a, uint32(u)+180))
	if uint32(nH) < uint32(cO) {
		goto dQ
	}
dR:
	cP = 1
Y:
	am = cP
	goto f
bC:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	nk = *(*int32)(unsafe.Add(a, uint32(a6)+140))
	nl = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	*(*int32)(unsafe.Add(a, uint32(nk+nl<<2))) = fd
	nm = *(*int32)(unsafe.Add(a, uint32(a6)+144))
	*(*int32)(unsafe.Add(a, uint32(a6)+144)) = nm + 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	goto bD
m:
	m.G0 = X + 16
	goto dJ
J:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb == -1 {
		goto dS
	}
	fl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = -1
	m.StepsLeft = b - 1
	cM = Fn2991(m, fl, X+12)
	a = m.M
	b = m.StepsLeft
	if cM == 0 {
		bf = cM
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fm = bc - bb
	fn = 0
	if base.B2i32(fm < bc)^base.B2i32(fn < bb) == fn {
		goto dT
	}
dU:
	goto g
bE:
	bf = 0
	goto m
bF:
	nr = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	a9 = a7
	fh = ff
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = a9 + (nr + 1)
	cL = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fh
	if cL == 0 {
		goto J
	}
	ba = a9 + cL
	if base.B2i32(cL < 0) != base.B2i32(ba < a9) {
		goto g
	}
	fj = a8 - ba
	fk = 0
	if base.B2i32(fj < a8)^base.B2i32(fk < ba) == fk {
		a9 = ba
		fh = fj
		goto dV
	}
	goto g
dS:
	bf = 1
	goto m
dT:
	ns = *(*int32)(unsafe.Add(a, uint32(fl)+16))
	bd = bb
	fo = fm
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = bd + (ns + 1)
	cN = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fo
	if cN == 0 {
		bf = cM
		goto m
	}
	be = bd + cN
	if base.B2i32(cN < 0) != base.B2i32(be < bd) {
		goto g
	}
	fq = bc - be
	fr = 0
	if base.B2i32(fq < bc)^base.B2i32(fr < be) == fr {
		bd = be
		fo = fq
		goto dW
	}
	goto dU
dK:
	nu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nv = 1
	*(*uint8)(unsafe.Add(a, uint32(nu)+74)) = uint8(nv)
	cP = 0
	goto Y
dL:
	m.StepsLeft = b - 1
	nx = Fn2959(m, u+12, 1)
	a = m.M
	b = m.StepsLeft
	if nx != 0 {
		ny = *(*int32)(unsafe.Add(a, uint32(u)+20))
		ft = ny + 1
		goto dM
	}
	cP = 0
	goto Y
dN:
	nB = *(*int32)(unsafe.Add(a, uint32(u)+300))
	*(*int32)(unsafe.Add(a, uint32(u)+300)) = nB + 1
	goto dO
dQ:
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = cO
	goto dR
dH:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	nJ = *(*int32)(unsafe.Add(a, uint32(bh)+140))
	nK = *(*int32)(unsafe.Add(a, uint32(bh)+144))
	*(*int32)(unsafe.Add(a, uint32(nJ+nK<<2))) = fw
	nL = *(*int32)(unsafe.Add(a, uint32(bh)+144))
	*(*int32)(unsafe.Add(a, uint32(bh)+144)) = nL + 1
	goto dI
dX:
	C = br
	goto b
b6:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nR = *(*int32)(unsafe.Add(a, uint32(bi)+140))
	nS = *(*int32)(unsafe.Add(a, uint32(bi)+144))
	*(*int32)(unsafe.Add(a, uint32(nR+nS<<2))) = fx
	nT = *(*int32)(unsafe.Add(a, uint32(bi)+144))
	*(*int32)(unsafe.Add(a, uint32(bi)+144)) = nT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto b7
n:
	m.G0 = Y + 16
	goto dX
N:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn == -1 {
		goto dY
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = -1
	m.StepsLeft = b - 1
	cR = Fn2991(m, fF, Y+12)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		br = cR
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fG = bo - bn
	fH = 0
	if base.B2i32(fG < bo)^base.B2i32(fH < bn) == fH {
		goto dZ
	}
d0:
	goto j
b8:
	br = 0
	goto n
b9:
	nY = *(*int32)(unsafe.Add(a, uint32(fy)+16))
	bl = bj
	fB = fz
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = bl + (nY + 1)
	cQ = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fB
	if cQ == 0 {
		goto N
	}
	bm = bl + cQ
	if base.B2i32(cQ < 0) != base.B2i32(bm < bl) {
		goto j
	}
	fD = bk - bm
	fE = 0
	if base.B2i32(fD < bk)^base.B2i32(fE < bm) == fE {
		bl = bm
		fB = fD
		goto d1
	}
	goto j
dY:
	br = 1
	goto n
dZ:
	nZ = *(*int32)(unsafe.Add(a, uint32(fF)+16))
	bp = bn
	fI = fG
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = bp + (nZ + 1)
	cS = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fI
	if cS == 0 {
		br = cR
		goto n
	}
	bq = bp + cS
	if base.B2i32(cS < 0) != base.B2i32(bq < bp) {
		goto j
	}
	fK = bo - bq
	fL = 0
	if base.B2i32(fK < bo)^base.B2i32(fL < bq) == fL {
		bp = bq
		fI = fK
		goto d2
	}
	goto d0
bZ:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+36))
	n1 = *(*int32)(unsafe.Add(a, uint32(bs)+140))
	n2 = *(*int32)(unsafe.Add(a, uint32(bs)+144))
	*(*int32)(unsafe.Add(a, uint32(n1+n2<<2))) = fM
	n3 = *(*int32)(unsafe.Add(a, uint32(bs)+144))
	*(*int32)(unsafe.Add(a, uint32(bs)+144)) = n3 + 1
	goto b0
bQ:
	n6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n7 = 1
	*(*uint8)(unsafe.Add(a, uint32(n6)+74)) = uint8(n7)
	ac = x
	goto e
bR:
	m.StepsLeft = b - 1
	n9 = Fn11124(m, S+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if n9 == 0 {
		ac = x
		goto e
	}
	oa = *(*int32)(unsafe.Add(a, uint32(S)+20))
	fO = oa + 2
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(S)+180)) = cU
	goto bU
d3:
	ac = bD
	goto e
bV:
	bu = *(*int32)(unsafe.Add(a, uint32(D)+28))
	oi = *(*int32)(unsafe.Add(a, uint32(bu)+140))
	oj = *(*int32)(unsafe.Add(a, uint32(bu)+144))
	*(*int32)(unsafe.Add(a, uint32(oi+oj<<2))) = fQ
	ok = *(*int32)(unsafe.Add(a, uint32(bu)+144))
	*(*int32)(unsafe.Add(a, uint32(bu)+144)) = ok + 1
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = 0
	goto bW
o:
	m.G0 = Z + 16
	goto d3
L:
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bz == -1 {
		goto d4
	}
	fY = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = -1
	m.StepsLeft = b - 1
	cW = Fn2991(m, fY, Z+12)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		bD = cW
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fZ = bA - bz
	f0 = 0
	if base.B2i32(fZ < bA)^base.B2i32(f0 < bz) == f0 {
		goto d5
	}
d6:
	goto i
bX:
	bD = 0
	goto o
bY:
	op = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	bx = bv
	fU = fS
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = bx + (op + 1)
	cV = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fU
	if cV == 0 {
		goto L
	}
	by = bx + cV
	if base.B2i32(cV < 0) != base.B2i32(by < bx) {
		goto i
	}
	fW = bw - by
	fX = 0
	if base.B2i32(fW < bw)^base.B2i32(fX < by) == fX {
		bx = by
		fU = fW
		goto d7
	}
	goto i
d4:
	bD = 1
	goto o
d5:
	oq = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	bB = bz
	f1 = fZ
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = bB + (oq + 1)
	cX = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1
	if cX == 0 {
		bD = cW
		goto o
	}
	bC = bB + cX
	if base.B2i32(cX < 0) != base.B2i32(bC < bB) {
		goto i
	}
	f3 = bA - bC
	f4 = 0
	if base.B2i32(f3 < bA)^base.B2i32(f4 < bC) == f4 {
		bB = bC
		f1 = f3
		goto d8
	}
	goto d6
bO:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+36))
	os = *(*int32)(unsafe.Add(a, uint32(bE)+140))
	ot = *(*int32)(unsafe.Add(a, uint32(bE)+144))
	*(*int32)(unsafe.Add(a, uint32(os+ot<<2))) = f5
	ou = *(*int32)(unsafe.Add(a, uint32(bE)+144))
	*(*int32)(unsafe.Add(a, uint32(bE)+144)) = ou + 1
	goto bP
}
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, cn, af, aM, ft, fu, co, fv, cp, cq, cr, cs, fw, fx, fy int32
	var fz, fA, fB, fC, ct, P, j, fD, fE, fF, cu, fG, cv, cw, cx, cy int32
	var cz, fH, cA, cB, fI, cC, cD, o, Q, cE, fJ, fK, fL, cF, aN, fM int32
	var cG, cH, fN, cI, cJ, ag, ah, cK, cL, E, g, k, h, aO, cM, cN int32
	var cO, aP, cP, cQ, cR, v, fO, ai, fP, fQ, aj, aQ, aR, aS, fR, fS int32
	var aT, ak, aU, aV, cS, cT, cU, cV, al, R, F, fT, aW, fU, fV, cW int32
	var cX, cY, cZ, fW, c0, c1, fX, c2, c3, c4, c5, fY, fZ, aX, f0, aY int32
	var c6, f1, aZ, f2, a0, a1, a2, a3, G, a4, am, c7, c8, c9, a5, da int32
	var db, dc, w, f3, an, f4, f5, ao, a6, a7, a8, f6, f7, a9, ap, ba int32
	var bb, dd, de, df, bc, S, T, f8, bd, f9, ga, dg, dh, di, dj, dk int32
	var gb, dl, dm, gc, dn, do, aq, U, V, dp, gd, dq, dr, be, p, ds int32
	var dt, du, x, bf, ge, ar, gf, gg, as, bg, bh, bi, gh, gi, bj, W int32
	var dv, dw, gj, gk, bk, dx, dy, dz, gl, dA, gm, gn, X, at, gp, gq int32
	var dB, gr, dC, dD, dE, dF, gs, gt, gu, au, dG, gv, gw, dH, dI, bl int32
	var q, dJ, dK, dL, y, bm, gx, av, gy, gz, aw, bn, bo, bp, gA, gB int32
	var bq, Y, dM, dN, gC, gD, br, dO, bs, dP, gE, bt, bu, ax, gF, gG int32
	var gH, dQ, dR, dS, dT, gI, gJ, dU, f, dV, gK, gL, gM, dW, dX, bv int32
	var ay, bw, bx, dY, dZ, by, d0, d1, d2, d3, d4, d5, gN, d6, d7, bz int32
	var az, bA, bB, d8, d9, bC, ea, eb, ec, ed, ee, ef, gO, eg, eh, bD int32
	var aA, bE, bF, ei, ej, bG, ek, el, em, en, eo, ep, gP, gQ, gR, gS int32
	var gT, eq, gU, r, Z, er, es, et, eu, bH, aB, aa, bI, bJ, ev, ew int32
	var ex, ey, z, aC, aD, gV, gW, gX, ez, eA, eB, gY, d, eC, s, H int32
	var I, bK, gZ, g0, eD, l, bL, eE, eF, bM, bN, bO, aE, eG, bP, bQ int32
	var g1, eH, eI, eJ, eK, bR, g2, bS, bT, ab, ac, eL, eM, g3, eN, bU int32
	var g4, eO, bV, bW, eP, g5, bX, eQ, bY, bZ, b0, aF, eR, b1, b2, g6 int32
	var eS, g7, eT, g8, t, ad, eU, eV, eW, eX, b3, aG, ae, b4, b5, eY int32
	var eZ, e0, e1, A, aH, aI, g9, ha, hb, e2, e3, e4, hc, e, e5, e6 int32
	var e7, e8, hd, u, J, K, b6, he, hf, e9, n, b7, fa, fb, b8, b9 int32
	var ca, aJ, fc, cb, cc, L, B, N, O, fd, hg, fe, cd, ff, hh, ce int32
	var fg, fh, cf, hi, fi, C, aK, cg, fj, fk, ch, ci, cj, aL, fl, ck int32
	var cl, hj, fm, hk, hl, hm, hn, ho, fn, fo, hp, hq, fp, fq, fr, hr int32
	var hs, ht, D, cm, hu int32
	var fs int64
	_ = g2
	i = m.G0
	c = i + -64
	m.G0 = c
	switch l2 - 68 {
	case 0, 15, 19, 32, 47, 51:
		goto Q
	default:
	case 12, 44:
		goto R
	}
	gJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gJ)
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return
l:
	ht = m.G0
	D = ht - 1056
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 8398187
	cm = D + 32
	m.StepsLeft = b - 1
	Fn3720(m, cm, 8452071, D+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	hu = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	Fn973(m, hu, 8631474, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cm
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dU + 1
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dV == gK {
		goto S
	}
	eq = 0
	gU = m.G0
	r = gU - 16
	m.G0 = r
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(r))) = eq
	er = 25550928
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = er
	if f == eq {
		d = Z
		goto b
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if es == 0 {
		d = Z
		goto b
	}
	et = es
	eu = f
	bH = 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = et
	aa = eu + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aB-65)&255) < 26 {
		goto V
	}
	bI = aB
W:
	bJ = bI & 255
	switch bJ - 32 {
	case 0, 13:
		goto x
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto X
	default:
	}
	if bJ == 95 {
		goto x
	}
X:
	if 4 < uint32((bI-9)&255) {
		goto Y
	}
x:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ev != 0 {
		aB = ev
		aa = aa + 1
		goto U
	}
	ey = bH
Z:
	if ey < 2 {
		d = Z
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aD = int32(uint32(aC) >> 1)
	if uint32(aC) <= 161 {
		goto aa
	}
	if uint32(aC) <= 215 {
		goto ab
	}
	if uint32(aC) <= 251 {
		goto ac
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if aD == 126 {
		goto ad
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	d = gY | (eA<<16 | eB<<24 | ez<<8)
b:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if eC != 25542640 {
		goto ae
	}
af:
	m.G0 = r + 16
	s = 0
	if d < s {
		l = s
		goto d
	}
	if uint32(d) < 76 {
		H = 3
		I = 0
		goto i
	}
	if uint32(d) < 4096 {
		l = s
		goto d
	}
	if uint32(d) < 4123 {
		goto ag
	}
	if uint32(d) < 8192 {
		l = s
		goto d
	}
	if d == 8192 {
		goto ah
	}
	if uint32(d) < 12288 {
		l = s
		goto d
	}
	if d == 12288 {
		goto ai
	}
	if uint32(d) < 16384 {
		l = s
		goto d
	}
	if uint32(d) < 16398 {
		goto aj
	}
	if d&2147483646 != 28672 {
		l = s
		goto d
	}
	H = 251
	I = -28672
i:
	bK = *(*int32)(unsafe.Add(a, uint32((d+I)<<3+H<<2)+uint32(_consts[31])))
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(bK)+uint32(_consts[32]))))
	if gZ <= s {
		l = s
		goto d
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[33]))))
	if g0 != 0 {
		goto ak
	}
	eD = 0
al:
	l = eD
d:
	if l != 0 {
		goto am
	}
an:
	if d < 0 {
		goto e
	}
	g1 = base.B2i32(16397 < uint32(d))
	if 16397 < uint32(d) {
		goto ao
	}
	eH = 221
ap:
	if 16397 < uint32(d) {
		goto aq
	}
	eI = -16384
ar:
	eJ = 0
	eK = eJ
	bR = 2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < 76 {
		ab = 3
		ac = 0
		goto m
	}
	if uint32(d) < 4096 {
		goto e
	}
	if uint32(d) < 4123 {
		goto at
	}
	if uint32(d) < 8192 {
		goto e
	}
	if d == 8192 {
		goto au
	}
	if uint32(d) < 12288 {
		goto e
	}
	g2 = base.B2i32(d == 12288)
	if d == 12288 {
		goto av
	}
	bS = eH
aw:
	if d == 12288 {
		goto ax
	}
	bT = eI
ay:
	if d == 12288 {
		ab = bS
		ac = bT
		goto m
	}
	if base.B2i32(g1&base.B2i32(d&2147483646 != 28672)|base.B2i32(uint32(d) < 16384) == eJ) == 0 {
		goto e
	}
	ab = bS
	ac = bT
m:
	eL = eK + 1
	eM = *(*int32)(unsafe.Add(a, uint32((d+ac)<<3+ab<<2)+uint32(_consts[31])))
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(eM)+uint32(_consts[32]))))
	if g3 <= eL {
		goto e
	}
	eN = bR
	bU = eM + 25567233
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g4 = Fn1018(m, bU)
	a = m.M
	b = m.StepsLeft
	eO = g4 + bU
	bV = 1
	bW = eO + bV
	eP = eN - bV
	if uint32(bV) < uint32(eP) {
		eN = eP
		bU = bW
		goto az
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if g5 == 0 {
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if base.B2i32(bX == 0)|base.B2i32(bX != eQ) != 0 {
		b1 = bX
		b2 = eQ
		goto y
	}
	bY = f + 1
	bZ = eO + 2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if aF == 0 {
		b1 = aF
		b2 = b0
		goto y
	}
	eR = 1
	if aF == b0 {
		bY = bY + eR
		bZ = bZ + eR
		goto aA
	}
	b1 = aF
	b2 = b0
y:
	if b1-b2 != 0 {
		eK = eL
		bR = bR + 1
		goto as
	}
aB:
	switch d - 4101 {
	case 0:
		eS = 8192
		goto z
	case 1, 2, 3, 4:
		goto aC
	case 5:
		goto A
	default:
	}
	if d == 28672 {
		goto A
	}
aC:
	g6 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g6)
a:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if hl == 0 {
		goto aD
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(hs)
	goto h
n:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if fA&144 != 0 {
		goto B
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if fB&1 != 0 {
		goto B
	}
	fC = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fC)
	goto h
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	af = cn + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = af
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if af < aM {
		goto aE
	}
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fy)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aM + 1
o:
	fz = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fz)
	goto h
aE:
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(ft)) {
		fw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+af))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cn + 2
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = fx
		goto o
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fu != 0 {
		goto o
	}
	co = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = co
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(co)
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aM
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cq = -1
	if 65535 < uint32(cp) {
		goto aF
	}
	cr = cq
aG:
	if cp == 2097152 {
		goto aH
	}
	cs = cr
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cs + af
	goto o
aF:
	cr = -2
	goto aG
aH:
	cs = cq
	goto aI
B:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	P = ct + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = P
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if P < j {
		goto aJ
	}
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fI)
	cC = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cC
	cD = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cD
	o = cD
	Q = cC
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l4
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cE
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fs
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cE
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fs
	if Q != 123 {
		bt = o
		bu = j
		ax = Q
		goto q
	}
	if o < j {
		goto aK
	}
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fN)
	cI = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cI
	cJ = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cJ
	ag = cJ
	ah = cI
r:
	cK = i + -44
	cL = i + -28
	E = 0
	g = ag
	k = j
	h = ah
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 61 {
		goto aL
	}
	if g < k {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aZ = k + 1
aN:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(f2)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aZ
	a0 = aZ
	a1 = 2097152
C:
	a2 = a0
	a3 = k
	G = a1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 255
	if base.B2i32(9 < uint32((G-48)&a4))&base.B2i32(25 < uint32((G&223-65)&a4))&base.B2i32(G&a4 != 95)|base.B2i32(a3 <= a2) != 0 {
		bt = a2
		bu = a3
		ax = G
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(am) < uint32(c7) {
		goto aP
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = am - c8
	a5 = c9 + 1
	if a5 < 0 {
		goto n
	}
	da = c7 - c8
	db = da << 1
	if uint32(a5) < uint32(db) {
		goto aQ
	}
	dc = a5
aR:
	if 1073741823 <= uint32(da) {
		goto aS
	}
	w = dc
aT:
	if w == 0 {
		goto aU
	}
	if w < 0 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if uint32(f4) < uint32(w) {
		goto aV
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a7 = (0-a6)&7 + a6
	a8 = a7 + w
	f6 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if base.B2i32(uint32(f6) < uint32(a8))|base.B2i32(uint32(a8) < uint32(a6)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a8
	if a7 != 0 {
		ap = a7
		goto E
	}
D:
	m.StepsLeft = b - 1
	f7 = Fn2611(m, an, w)
	a = m.M
	b = m.StepsLeft
	a9 = f7
aW:
	if a9 == 0 {
		goto l
	}
	ap = a9
E:
	ba = ap + c9
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(G)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = ba + (bb - dd)
	df = dd - bb
	if df != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de
	bc = ba
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S < T {
		goto a0
	}
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gc)
	dn = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dn
	do = T + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = do
	aq = do
	U = dn
t:
	if U != 125 {
		a2 = aq
		a3 = T
		G = U
		goto aO
	}
	V = bc + 1
a1:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(V) < uint32(dp) {
		goto a2
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = V - dq
	be = dr + 1
	if be < 0 {
		goto n
	}
	p = i + -24
	ds = dp - dq
	dt = ds << 1
	if uint32(be) < uint32(dt) {
		goto a3
	}
	du = be
a4:
	if 1073741823 <= uint32(ds) {
		goto a5
	}
	x = du
a6:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bf
	if x == bf {
		W = bf
		goto F
	}
	if x < 0 {
		goto a7
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cK)))
	ar = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if uint32(gf) < uint32(x) {
		goto a8
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto G
	}
	bg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bh = (0-bg)&7 + bg
	bi = bh + x
	gh = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if base.B2i32(uint32(gh) < uint32(bi))|base.B2i32(uint32(bi) < uint32(bg)) != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bi
	if bh != 0 {
		W = bh
		goto F
	}
G:
	m.StepsLeft = b - 1
	gi = Fn2611(m, ar, x)
	a = m.M
	b = m.StepsLeft
	bj = gi
a9:
	if bj == 0 {
		goto ba
	}
	W = bj
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	dv = dr + W
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x + W
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gj = 0
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(gj)
	gk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dy = gk + (bk - dx)
	dz = dx - bk
	if dz != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dy
	gl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gl
	dA = dw
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dA + 1
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	X = gm
	at = gn
be:
	if X < at {
		goto bf
	}
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gu)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = at + 1
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(au) < uint32(dG) {
		goto bg
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dI = au - dH
	bl = dI + 1
	if bl < 0 {
		goto n
	}
	q = i + -24
	dJ = dG - dH
	dK = dJ << 1
	if uint32(bl) < uint32(dK) {
		goto bh
	}
	dL = bl
bi:
	if 1073741823 <= uint32(dJ) {
		goto bj
	}
	y = dL
bk:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bm
	if y == bm {
		Y = bm
		goto H
	}
	if y < 0 {
		goto bl
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cL)))
	av = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if uint32(gy) < uint32(y) {
		goto bm
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bo = (0-bn)&7 + bn
	bp = bo + y
	gA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if base.B2i32(uint32(gA) < uint32(bp))|base.B2i32(uint32(bp) < uint32(bn)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bp
	if bo != 0 {
		Y = bo
		goto H
	}
I:
	m.StepsLeft = b - 1
	gB = Fn2611(m, av, y)
	a = m.M
	b = m.StepsLeft
	bq = gB
bn:
	if bq == 0 {
		goto bo
	}
	Y = bq
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	dM = dI + Y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y + Y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bs = gD + (br - dO)
	dP = dO - br
	if dP != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bs
	gE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gE
	dU = dN
	f = bs
	goto w
aJ:
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(fD)) {
		fH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(fH+P))))
		cB = ct + 2
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cB
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cA
		o = cB
		Q = cA
		goto p
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fE == 1 {
		goto br
	}
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cu
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cu)
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cw = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cw
	cx = -1
	if 65535 < uint32(cv) {
		goto bs
	}
	cy = cx
bt:
	if cv == 2097152 {
		goto bu
	}
	cz = cy
bv:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cz + P
	o = j
	Q = cw
	goto p
br:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = P
	Q = fF
	goto p
bs:
	cy = -2
	goto bt
bu:
	cz = cx
	goto bv
q:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gF == 0 {
		goto bw
	}
bx:
	gI = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gI)
	goto h
aK:
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(fJ)) {
		fM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		cG = int32(*(*uint8)(unsafe.Add(a, uint32(fM+o))))
		cH = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cH
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cG
		ag = cH
		ah = cG
		goto r
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fK != 0 {
		ag = o
		ah = 123
		goto r
	}
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
	cF = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cF
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o - aN
	ag = j
	ah = cF
	goto r
aL:
	if h == 125 {
		X = g
		at = k
		goto be
	}
	aO = 255
	if base.B2i32(9 < uint32((h-48)&aO))&base.B2i32(25 < uint32((h&223-65)&aO))&base.B2i32(h&aO != 95)|base.B2i32(k <= g) != 0 {
		bt = g
		bu = k
		ax = h
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(E) < uint32(cM) {
		goto by
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cO = E - cN
	aP = cO + 1
	if aP < 0 {
		goto n
	}
	cP = cM - cN
	cQ = cP << 1
	if uint32(aP) < uint32(cQ) {
		goto bz
	}
	cR = aP
bA:
	if 1073741823 <= uint32(cP) {
		goto bB
	}
	v = cR
bC:
	if v == 0 {
		goto bD
	}
	if v < 0 {
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if uint32(fP) < uint32(v) {
		goto bE
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aR = (0-aQ)&7 + aQ
	aS = aR + v
	fR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if base.B2i32(uint32(fR) < uint32(aS))|base.B2i32(uint32(aS) < uint32(aQ)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aS
	if aR != 0 {
		ak = aR
		goto K
	}
J:
	m.StepsLeft = b - 1
	fS = Fn2611(m, ai, v)
	a = m.M
	b = m.StepsLeft
	aT = fS
bF:
	if aT == 0 {
		goto l
	}
	ak = aT
K:
	aU = ak + cO
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(h)
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cT = aU + (aV - cS)
	cU = cS - aV
	if cU != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + ak
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT
	cV = aU
bI:
	al = cV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if R < F {
		goto bJ
	}
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fX)
	c2 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c2
	c3 = F + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = c3
	c4 = c3
	c5 = c2
bK:
	E = al
	g = c4
	k = F
	h = c5
	goto s
by:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(h)
	cV = E
	goto bI
bz:
	cR = cQ
	goto bA
bB:
	v = 2147483647
	goto bC
bD:
	ak = 0
	goto K
bE:
	m.StepsLeft = b - 1
	fQ = Fn2612(m, ai, v)
	a = m.M
	b = m.StepsLeft
	aT = fQ
	goto bF
bG:
	base.MemoryCopy(m, cT, aV, cU)
	goto bH
bJ:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(fT)) {
		fW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		c0 = int32(*(*uint8)(unsafe.Add(a, uint32(fW+R))))
		c1 = R + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = c1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c0
		c4 = c1
		c5 = c0
		goto bK
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fU != 0 {
		E = al
		g = R
		k = F
		h = aW
		goto s
	}
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fV)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cW
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cW)
	cX = -1
	if 65535 < uint32(aW) {
		goto bL
	}
	cY = cX
bM:
	if aW == 2097152 {
		goto bN
	}
	cZ = cY
bO:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cZ + R
	E = al
	g = F
	k = F
	h = 2097152
	goto s
bL:
	cY = -2
	goto bM
bN:
	cZ = cX
	goto bO
aM:
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(c) < uint32(fY) {
		goto bP
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f0+g))))
	c6 = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = c6
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aY
	if aY != 125 {
		a0 = c6
		a1 = aY
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = f1
	goto a1
bP:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fZ != 0 {
		a0 = g
		a1 = 61
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g - aX
	aZ = k
	goto aN
aP:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(G)
	bc = am
	goto aZ
aQ:
	dc = db
	goto aR
aS:
	w = 2147483647
	goto aT
aU:
	ap = 0
	goto E
aV:
	m.StepsLeft = b - 1
	f5 = Fn2612(m, an, w)
	a = m.M
	b = m.StepsLeft
	a9 = f5
	goto aW
aX:
	base.MemoryCopy(m, de, bb, df)
	goto aY
a0:
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(f8)) {
		gb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		dl = int32(*(*uint8)(unsafe.Add(a, uint32(gb+S))))
		dm = S + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dm
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dl
		aq = dm
		U = dl
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if f9 != 0 {
		goto bQ
	}
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ga)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = T
	dg = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dg
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dh
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dh)
	di = -1
	if 65535 < uint32(bd) {
		goto bR
	}
	dj = di
bS:
	if bd == 2097152 {
		goto bT
	}
	dk = dj
bU:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dk + S
	aq = T
	U = dg
	goto t
bQ:
	aq = S
	U = bd
	goto t
bR:
	dj = -2
	goto bS
bT:
	dk = di
	goto bU
a2:
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(gd)
	dA = V
	goto bd
a3:
	du = dt
	goto a4
a5:
	x = 2147483647
	goto a6
ba:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	gg = Fn2612(m, ar, x)
	a = m.M
	b = m.StepsLeft
	bj = gg
	goto a9
bb:
	base.MemoryCopy(m, dy, bk, dz)
	goto bc
bf:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(c) < uint32(gp)) {
		gs = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs+X))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = X + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = gt
		goto u
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gq != 0 {
		goto u
	}
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dB
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dB)
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = at
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dD = -1
	if 65535 < uint32(dC) {
		goto bV
	}
	dE = dD
bW:
	if dC == 2097152 {
		goto bX
	}
	dF = dE
bY:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dF + X
	goto u
bV:
	dE = -2
	goto bW
bX:
	dF = dD
	goto bY
bg:
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(gv)
	gw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dU = au
	f = gw
	goto w
bh:
	dL = dK
	goto bi
bj:
	y = 2147483647
	goto bk
bo:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	gz = Fn2612(m, av, y)
	a = m.M
	b = m.StepsLeft
	bq = gz
	goto bn
bp:
	base.MemoryCopy(m, bs, br, dP)
	goto bq
bw:
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gG)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bu
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(gH)
	if l3 != 0 {
		goto bZ
	}
	dQ = 26
b0:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dQ
	dR = -1
	if 65535 < uint32(ax) {
		goto b1
	}
	dS = dR
b2:
	if ax == 2097152 {
		goto b3
	}
	dT = dS
b4:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dT + bt
	goto bx
bZ:
	dQ = 7
	goto b0
b1:
	dS = -2
	goto b2
b3:
	dT = dR
	goto b4
L:
	eT = 0
	g8 = m.G0
	t = g8 - 16
	m.G0 = t
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(t))) = eT
	eU = 25550928
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = eU
	if f == eT {
		e = ad
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eV == 0 {
		e = ad
		goto c
	}
	eW = eV
	eX = f
	b3 = 1
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = eW
	ae = eX + 1
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((aG-65)&255) < 26 {
		goto b7
	}
	b4 = aG
b8:
	b5 = b4 & 255
	switch b5 - 32 {
	case 0, 13:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto b9
	default:
	}
	if b5 == 95 {
		goto M
	}
b9:
	if 4 < uint32((b4-9)&255) {
		goto ca
	}
M:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if eY != 0 {
		aG = eY
		ae = ae + 1
		goto b6
	}
	e1 = b3
cb:
	if e1 < 2 {
		e = ad
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aI = int32(uint32(aH) >> 1)
	if uint32(aH) <= 161 {
		goto cc
	}
	if uint32(aH) <= 215 {
		goto cd
	}
	if uint32(aH) <= 251 {
		goto ce
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if aI == 126 {
		goto cf
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	e = hc | (e3<<16 | e4<<24 | e2<<8)
c:
	e5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if e5 != 25542640 {
		goto cg
	}
ch:
	m.G0 = t + 16
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	switch e {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 42, 43, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 64:
		e7 = 1
		goto ci
	default:
	case 65, 66, 67, 68, 69, 70, 71:
		goto cj
	}
	e7 = 0
ci:
	e8 = e7
ck:
	if e8 == 0 {
		goto cl
	}
	u = 0
	if e < u {
		n = u
		goto f
	}
	if uint32(e) < 76 {
		J = 3
		K = 0
		goto j
	}
	if uint32(e) < 4096 {
		n = u
		goto f
	}
	if uint32(e) < 4123 {
		goto cm
	}
	if uint32(e) < 8192 {
		n = u
		goto f
	}
	if e == 8192 {
		goto cn
	}
	if uint32(e) < 12288 {
		n = u
		goto f
	}
	if e == 12288 {
		goto co
	}
	if uint32(e) < 16384 {
		n = u
		goto f
	}
	if uint32(e) < 16398 {
		goto cp
	}
	if e&2147483646 != 28672 {
		n = u
		goto f
	}
	J = 251
	K = -28672
j:
	b6 = *(*int32)(unsafe.Add(a, uint32((e+K)<<3+J<<2)+uint32(_consts[31])))
	he = int32(*(*int8)(unsafe.Add(a, uint32(b6)+uint32(_consts[32]))))
	if he <= u {
		n = u
		goto f
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[33]))))
	if hf != 0 {
		goto cq
	}
	e9 = 0
cr:
	n = e9
f:
	if n != 0 {
		goto cs
	}
ct:
	L = 1
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	if e < B {
		C = B
		goto g
	}
	if uint32(e) < 76 {
		N = 3
		O = 0
		goto k
	}
	if uint32(e) < 4096 {
		C = B
		goto g
	}
	if uint32(e) < 4123 {
		goto cv
	}
	if uint32(e) < 8192 {
		C = B
		goto g
	}
	if e == 8192 {
		goto cw
	}
	if uint32(e) < 12288 {
		C = B
		goto g
	}
	if e == 12288 {
		goto cx
	}
	if uint32(e) < 16384 {
		C = B
		goto g
	}
	if uint32(e) < 16398 {
		goto cy
	}
	if e&2147483646 != 28672 {
		C = B
		goto g
	}
	N = 251
	O = -28672
k:
	if L < 0 {
		goto cz
	}
	fd = *(*int32)(unsafe.Add(a, uint32((e+O)<<3+N<<2)+uint32(_consts[31])))
	hg = int32(*(*int8)(unsafe.Add(a, uint32(fd)+uint32(_consts[32]))))
	if hg <= L {
		C = B
		goto g
	}
	fe = fd + 25567233
	if L != 0 {
		goto cA
	}
	cf = fe
cB:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if hi != 0 {
		goto cC
	}
	fi = 0
cD:
	C = fi
g:
	aK = C
cE:
	if aK == 0 {
		goto cF
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if base.B2i32(cg == 0)|base.B2i32(cg != fj) != 0 {
		ck = cg
		cl = fj
		goto N
	}
	fk = 1
	ch = f + fk
	ci = aK + fk
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if aL == 0 {
		ck = aL
		cl = cj
		goto N
	}
	fl = 1
	if aL == cj {
		ch = ch + fl
		ci = ci + fl
		goto cG
	}
	ck = aL
	cl = cj
N:
	if ck-cl != 0 {
		L = L + 1
		goto cu
	}
cH:
	if base.B2i32(l2 != 80)|base.B2i32(6 < uint32(e-65)) == 0 {
		goto cI
	}
	if base.I32_extend8_s(e6) < 0 {
		goto cJ
	}
	if l2 == 80 {
		goto cK
	}
	fm = 8541563
cL:
	m.StepsLeft = b - 1
	Fn4251(m, i+-58, e, fm)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	m.StepsLeft = b - 1
	Fn4251(m, i+-2, 8192, f)
	a = m.M
	b = m.StepsLeft
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	if gL == 1 {
		goto cM
	}
	dW = 8396755
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dX == 0 {
		goto cN
	}
	bv = f + 1
	ay = dW
	bw = 4
	bx = dX
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = 0
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(bw == dY)|(base.B2i32(bx != dZ)|base.B2i32(dZ == dY)) != 0 {
		d2 = ay
		d3 = bx
		goto cP
	}
	by = 1
	d0 = ay + by
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if d1 != 0 {
		bv = bv + by
		ay = d0
		bw = bw - by
		bx = d1
		goto cO
	}
	d2 = d0
	d3 = 0
cP:
	d4 = d2
	d5 = d3
cQ:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d5-gN == 0 {
		goto v
	}
	d6 = 8558739
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d7 == 0 {
		goto cR
	}
	bz = f + 1
	az = d6
	bA = 6
	bB = d7
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = 0
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(bA == d8)|(base.B2i32(bB != d9)|base.B2i32(d9 == d8)) != 0 {
		ec = az
		ed = bB
		goto cT
	}
	bC = 1
	ea = az + bC
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if eb != 0 {
		bz = bz + bC
		az = ea
		bA = bA - bC
		bB = eb
		goto cS
	}
	ec = ea
	ed = 0
cT:
	ee = ec
	ef = ed
cU:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if ef-gO == 0 {
		goto v
	}
	eg = 8529709
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eh == 0 {
		goto cV
	}
	bD = f + 1
	aA = eg
	bE = 9
	bF = eh
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = 0
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if base.B2i32(bE == ei)|(base.B2i32(bF != ej)|base.B2i32(ej == ei)) != 0 {
		em = aA
		en = bF
		goto cX
	}
	bG = 1
	ek = aA + bG
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if el != 0 {
		bD = bD + bG
		aA = ek
		bE = bE - bG
		bF = el
		goto cW
	}
	em = ek
	en = 0
cX:
	eo = em
	ep = en
cY:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if ep-gP == 0 {
		goto cZ
	}
	m.StepsLeft = b - 1
	gR = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gS = Fn533(m, f, gR)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(gS != 0) == 0 {
		goto L
	}
v:
	gT = 256
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(gT)
	goto a
cM:
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+62)))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(gM)
	goto a
cN:
	d4 = dW
	d5 = 0
	goto cQ
cR:
	ee = d6
	ef = 0
	goto cU
cV:
	eo = eg
	ep = 0
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn4251(m, i+-24, 4101, 8529698)
	a = m.M
	b = m.StepsLeft
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if gQ != 0 {
		goto v
	}
	goto L
e:
	g7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g7)
	goto a
Y:
	if bH&1 == 0 {
		d = Z
		goto b
	}
	m.StepsLeft = b - 1
	ew = Fn8531(m, r, bJ)
	a = m.M
	b = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ex != 0 {
		et = ex
		eu = aa
		bH = ew
		goto T
	}
	ey = ew
	goto Z
V:
	bI = aB | 32
	goto W
aa:
	d = aD - 16
	goto b
ab:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	d = gV | aD<<8 - 20736
	goto b
ac:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	d = gW | (aD<<16 | gX<<8) - 7077888
	goto b
ad:
	d = eA<<8 | eB<<16 | ez
	goto b
ae:
	m.StepsLeft = b - 1
	Fn1062(m, eC)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	H = 157
	I = -4096
	goto i
ah:
	H = 213
	I = -8192
	goto i
ai:
	H = 217
	I = -12288
	goto i
aj:
	H = 221
	I = -16384
	goto i
ak:
	eD = bK + 25567233
	goto al
am:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(bL == 0)|base.B2i32(bL != eE) != 0 {
		bP = bL
		bQ = eE
		goto O
	}
	eF = 1
	bM = f + eF
	bN = l + eF
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if aE == 0 {
		bP = aE
		bQ = bO
		goto O
	}
	eG = 1
	if aE == bO {
		bM = bM + eG
		bN = bN + eG
		goto c0
	}
	bP = aE
	bQ = bO
O:
	if bP-bQ == 0 {
		goto aB
	}
	goto an
ao:
	eH = 251
	goto ap
aq:
	eI = -28672
	goto ar
at:
	ab = 157
	ac = -4096
	goto m
au:
	ab = 213
	ac = -8192
	goto m
av:
	bS = 217
	goto aw
ax:
	bT = -12288
	goto ay
z:
	m.StepsLeft = b - 1
	Fn4251(m, i+-58, eS, dV)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	eS = d
	goto z
ca:
	if b3&1 == 0 {
		e = ad
		goto c
	}
	m.StepsLeft = b - 1
	eZ = Fn8531(m, t, b5)
	a = m.M
	b = m.StepsLeft
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if e0 != 0 {
		eW = e0
		eX = ae
		b3 = eZ
		goto b5
	}
	e1 = eZ
	goto cb
b7:
	b4 = aG | 32
	goto b8
cc:
	e = aI - 16
	goto c
cd:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	e = g9 | aI<<8 - 20736
	goto c
ce:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	e = ha | (aI<<16 | hb<<8) - 7077888
	goto c
cf:
	e = e3<<8 | e4<<16 | e2
	goto c
cg:
	m.StepsLeft = b - 1
	Fn1062(m, e5)
	a = m.M
	b = m.StepsLeft
	goto ch
cj:
	e8 = int32(uint32(e6) >> 7)
	goto ck
cl:
	hd = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(hd)
	goto a
cF:
	hk = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(hk)
	goto a
cm:
	J = 157
	K = -4096
	goto j
cn:
	J = 213
	K = -8192
	goto j
co:
	J = 217
	K = -12288
	goto j
cp:
	J = 221
	K = -16384
	goto j
cq:
	e9 = b6 + 25567233
	goto cr
cs:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(b7 == 0)|base.B2i32(b7 != fa) != 0 {
		cb = b7
		cc = fa
		goto P
	}
	fb = 1
	b8 = f + fb
	b9 = n + fb
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if aJ == 0 {
		cb = aJ
		cc = ca
		goto P
	}
	fc = 1
	if aJ == ca {
		b8 = b8 + fc
		b9 = b9 + fc
		goto c1
	}
	cb = aJ
	cc = ca
P:
	if cb-cc == 0 {
		goto cH
	}
	goto ct
cv:
	N = 157
	O = -4096
	goto k
cw:
	N = 213
	O = -8192
	goto k
cx:
	N = 217
	O = -12288
	goto k
cy:
	N = 221
	O = -16384
	goto k
cz:
	aK = 0
	goto cE
cA:
	cd = fe
	ff = L + 1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hh = Fn1018(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fg = hh + cd + ce
	fh = ff - ce
	if uint32(ce) < uint32(fh) {
		cd = fg
		ff = fh
		goto c2
	}
	cf = fg
	goto cB
cC:
	fi = cf
	goto cD
cI:
	hj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(hj)
	goto a
cJ:
	m.StepsLeft = b - 1
	Fn4251(m, i+-58, e, 8541563)
	a = m.M
	b = m.StepsLeft
	goto a
cK:
	fm = 8555944
	goto cL
aD:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if hm == 0 {
		goto c3
	}
c4:
	hr = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(hr)
	goto h
c3:
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(hn)
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ho)
	if l3 != 0 {
		goto c5
	}
	fn = 26
c6:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = hq
	fp = -1
	if 65535 < uint32(fo) {
		goto c7
	}
	fq = fp
c8:
	if fo == 2097152 {
		goto c9
	}
	fr = fq
da:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hp + fr
	goto c4
c5:
	fn = 7
	goto c6
c7:
	fq = -2
	goto c8
c9:
	fr = fp
	goto da
}
func Fn5238(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, P, av, e, aw, ch, ax, ay, w, az, ci, aA, cj, q, r, ck int32
	var aB, cl, d, cm, aC, cn, Q, aD, R, co, cp, cq, S, cr, cs, x int32
	var ct, cu, aE, cv, cw, cx, y, aF, cy, aG, T, cz, cA, cB, cC, U int32
	var aH, V, cD, cE, cF, W, cG, cH, z, cI, cJ, aI, cK, A, cL, cM int32
	var aJ, cN, aK, cO, aL, aM, cP, cQ, b, cR, cS, i, cT, aN, aO, cU int32
	var aP, aQ, cV, cW, aR, cX, B, aS, cY, cZ, c0, aT, c1, c2, c3, aU int32
	var c4, c5, X, c6, c7, c8, aV, c9, da, db, dc, dd, aW, de, df, dg int32
	var aX, dh, di, dj, aY, dk, dl, Y, dm, dn, do, aZ, dp, a0, dq, dr int32
	var a1, ds, a2, a3, a4, a5, dt, a6, du, a7, Z, a8, a9, dv, dw, dx int32
	var ba, dy, dz, dA, bb, dB, dC, aa, dD, dE, dF, bc, dG, dH, dI, dJ int32
	var dK, dL, bd, be, dM, dN, dO, bf, dP, dQ, dR, bg, dS, dT, ab, dU int32
	var dV, dW, bh, dX, bi, dY, dZ, bj, d0, ac, d1, d2, bk, d3, C, bl int32
	var d4, d5, d6, bm, d7, d8, d9, bn, ea, eb, ad, ec, ed, ee, bo, ef int32
	var eg, eh, ei, ej, bp, ek, el, em, bq, en, eo, ep, br, eq, er, ae int32
	var es, et, eu, bs, ev, bt, ew, ex, bu, ey, bv, ez, eA, bw, eB, D int32
	var bx, eC, eD, eE, by, eF, eG, eH, bz, eI, eJ, af, eK, eL, eM, bA int32
	var eN, eO, eP, eQ, eR, bB, eS, eT, eU, bC, eV, eW, eX, bD, eY, eZ int32
	var ag, e0, e1, e2, bE, e3, bF, e4, e5, bG, e6, bH, e7, e8, e9, fa int32
	var fb, fc, bI, bJ, bK, fd, fe, ff, fg, fh, s, ah, fi, f, fj, bL int32
	var fk, ai, bM, aj, fl, j, k, fm, g, E, fn, bN, bO, ak, fo, bP int32
	var bQ, fp, bR, bS, al, fq, bT, bU, am, F, bV, an, bW, ao, fr, l int32
	var fs, ft, ap, bX, bY, aq, fu, n, o, fv, h, G, fw, bZ, ar, b0 int32
	var fx, b1, b2, fy, b3, as, b4, fz, b5, b6, at, H, b7, b8, b9, fA int32
	var t, u, ca, cb, I, fB, fC, cc, fD, fE, cd int32
	var ce, cf, fF, J, fG, fH, fI, cg, K, v, fJ, L, au, N, fK int64
	var p float64
	O = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = l0
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = av
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ax = 8
	*(*int64)(unsafe.Add(a, uint32(O-ax))) = 4294967296
	ay = 12
	w = O - ay
	*(*int32)(unsafe.Add(a, uint32(w))) = ch + 48
	*(*int32)(unsafe.Add(a, uint32(aw))) = w
	az = O - 16
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	ci = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(ci)+36)) = w
	aA = *(*int32)(unsafe.Add(a, uint32(e)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	*(*int32)(unsafe.Add(a, uint32(aA)+60)) = az
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = P + ax
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aB = ck + 72
	cl = m.G0
	d = cl - 352
	m.G0 = d
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cm + av
	aC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	if cn == 0 {
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aC)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	y = cx
e:
	aF = l2 + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cy&32 == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aG&3 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if T == 0 {
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(T)+68)))
	if cz != 1 {
		goto b
	}
	cA = 2
	*(*uint8)(unsafe.Add(a, uint32(T)+68)) = uint8(cA)
b:
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8397431, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4323(m, e, q, l2)
	a = m.M
	c = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cB&3 == 2 {
		goto k
	}
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if cC&1 != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+60))
	aH = U & 3
	if 2 <= uint32(aH) {
		goto r
	}
	W = U & -4
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if cG&1 != 0 {
		goto s
	}
	z = W
t:
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if cI&1 != 0 {
		goto u
	}
	aI = z
v:
	cK = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	A = cK
l:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = e + 16
	cL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = cL
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = A
	cM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if aJ != 0 {
		goto w
	}
	aK = 0
x:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	aM = 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aM))))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b = d + aM
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	cR = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(cR)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	ce = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = ce
	cS = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(cS)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = i
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cf
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(cT)
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cQ
	aN = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aN
	aO = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = i
	cU = 15
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(cU)
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = aK + cM
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+292)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = -64512
	aP = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = aP
	aQ = cP & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+321)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(d)+323)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(d)+322)) = uint8(base.B2i32(aL|aQ == i))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(cV)+4)))
	if fF<<32 == -541165879296 {
		goto y
	}
	a2 = i
z:
	if a2 != 0 {
		goto c
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	J = *(*int64)(unsafe.Add(a, uint32(a4)))
	if 18446743536838639615 < uint64(J) {
		ac = a3
		goto m
	}
	if uint64(J) < 18446743528248705024 {
		goto A
	}
	p = base.F64_convert_i32_s(base.I32_wrap_i64(J))
B:
	a5 = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807))|base.B2i32(base.F64_ge(p, float64(-2.147483648e+09)) == a5)|(base.B2i32(base.F64_le(p, float64(2.147483647e+09)) == a5)|base.F64_ne(p, base.F64_trunc(p))) != 0 {
		ac = a3
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dt + a6
	du = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du + a6
	a7 = d + 32
	fG = *(*int64)(unsafe.Add(a, uint32(a4)))
	Z = 0
	if fG&-4294967296 == -541165879296 {
		goto C
	}
	m.StepsLeft = c - 1
	dL = Fn4795(m, b, Z)
	a = m.M
	c = m.StepsLeft
	bd = dL
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if be == dM {
		goto E
	}
	bf = be
F:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dQ = 48
	*(*uint8)(unsafe.Add(a, uint32(bf+dP))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = dR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg
	ab = bg
G:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dU == ab {
		goto H
	}
	bh = ab
I:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(bh+dX))) = uint8(bi)
	dY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dY + bi
J:
	bj = 1
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0 + bj
	m.StepsLeft = c - 1
	Fn4706(m, b, bd)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8464107
	ac = bj
m:
	if ac != 0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(d1)+4)))
	if fH<<32 == -489626271744 {
		goto K
	}
	bv = 0
L:
	if bv != 0 {
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+312))
	fI = int64(*(*uint32)(unsafe.Add(a, uint32(ez)+4)))
	if fI<<32 == -485331304448 {
		goto M
	}
	bH = 0
N:
	if bH != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = 8531279
O:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	fc = fb + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(fc)
P:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	bI = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if aP != bI {
		goto Q
	}
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if aO != bJ {
		goto S
	}
T:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aN != bK {
		goto U
	}
V:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+336))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+340))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
k:
	cg = *(*int64)(unsafe.Add(a, uint32(r)))
	if cg&-4294967296 == -541165879296 {
		goto W
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e + 48
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fh
	s = d + 24
	K = *(*int64)(unsafe.Add(a, uint32(r)))
	v = K & -4294967296
	if v <= -489626271745 {
		goto X
	}
	if v == -485331304448 {
		goto Y
	}
	if v != -489626271744 {
		goto f
	}
	ap = base.I32_wrap_i64(K)
	bX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bX&8 == 0 {
		goto Z
	}
	n = bX
	o = ap
aa:
	if n&512 == 0 {
		t = o
		goto d
	}
	if n&2048 != 0 {
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if n&64 != 0 {
		goto ac
	}
	h = fv
ad:
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if n&1024 != 0 {
		goto ae
	}
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	b3 = (fy + 208) & 255
	if uint32(G) < 2 {
		H = b3
		goto g
	}
	as = h + 2
	b4 = b3
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	b5 = b4*10 + (fz+208)&255
	b6 = as + 2
	if uint32(b6) < uint32(h+G<<1) {
		as = b6
		b4 = b5
		goto af
	}
	at = b5
ag:
	if at < 0 {
		t = o
		goto d
	}
	H = at
g:
	b7 = 1
	t = H<<(uint(b7)%32) | b7
d:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
n:
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ca = u & 7
	if ca == 0 {
		goto ah
	}
	cb = 1
	if u&cb != 0 {
		N = base.I64_extend_i32_u(int32(uint32(u)>>(uint(cb)%32))) | -541165879296
		goto h
	}
	if ca != 4 {
		N = -523986010112
		goto h
	}
	N = base.I64_extend_i32_u(u&-8) | -485331304448
h:
	*(*int64)(unsafe.Add(a, uint32(aB))) = N
	I = 1
i:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC
	cc = I
ai:
	m.G0 = d + 352
	fD = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(fE)+60)) = cj
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = -523986010112
	if cc != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
q:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+60))
	aD = Q & 3
	if 2 <= uint32(aD) {
		goto ak
	}
	S = Q & -4
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if cr&1 != 0 {
		goto al
	}
	x = S
am:
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if ct&1 != 0 {
		goto an
	}
	aE = x
ao:
	cv = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	y = cv
	goto e
ap:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if aD == 3 {
		goto ap
	}
	R = Q & -4
	co = 0
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if cp&1 == co {
		y = R
		goto e
	}
	cq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	y = cq & -8
	goto e
al:
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	x = cs & -8
	goto am
an:
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	aE = cu & -8
	goto ao
aq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if aH == 3 {
		goto aq
	}
	V = U & -4
	cD = 0
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if cE&1 == cD {
		A = V
		goto l
	}
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	A = cF & -8
	goto l
s:
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	z = cH & -8
	goto t
u:
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	aI = cJ & -8
	goto v
w:
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = cN + 33
	goto x
y:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW + aR
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX + aR
	B = d + 32
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aS == cY {
		goto ar
	}
	aT = aS
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c2 = 11
	*(*uint8)(unsafe.Add(a, uint32(aT+c1))) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	X = aU
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c6 == X {
		goto au
	}
	aV = X
av:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+c9))) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = db + 1
aw:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aW == de {
		goto ax
	}
	aX = aW
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	di = 48
	*(*uint8)(unsafe.Add(a, uint32(aX+dh))) = uint8(di)
	dj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aY = dj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	Y = aY
az:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dm == Y {
		goto aA
	}
	aZ = Y
aB:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ+dp))) = uint8(a0)
	dq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dq + a0
aC:
	a1 = 1
	ds = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds + a1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8577687
	a2 = a1
	goto z
aD:
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = c5
	goto at
ar:
	m.StepsLeft = c - 1
	cZ = Fn11088(m, B, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cZ == 0 {
		goto aD
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = c0
	goto as
aE:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dc)
	goto aw
au:
	m.StepsLeft = c - 1
	c7 = Fn11088(m, B, 1, 64)
	a = m.M
	c = m.StepsLeft
	if c7 == 0 {
		goto aE
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = c8
	goto av
aF:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = dl
	goto az
ax:
	m.StepsLeft = c - 1
	df = Fn11088(m, B, 1, 64)
	a = m.M
	c = m.StepsLeft
	if df == 0 {
		goto aF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = dg
	goto ay
aG:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dr)
	goto aC
aA:
	m.StepsLeft = c - 1
	dn = Fn11088(m, B, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dn == 0 {
		goto aG
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = do
	goto aB
c:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+344))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	e9 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+350)) = uint16(e9)
	m.StepsLeft = c - 1
	fa = Fn4344(m, e, d+16, e8, e7, cO, l2, 1, d+350)
	a = m.M
	c = m.StepsLeft
	if fa != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8397431
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
	goto P
A:
	p = base.F64_reinterpret_i64(J)
	goto B
C:
	a8 = d + 32
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a9 == dv {
		goto aH
	}
	ba = a9
aI:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dz = 11
	*(*uint8)(unsafe.Add(a, uint32(ba+dy))) = uint8(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = dA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	aa = bb
aJ:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dD == aa {
		goto aK
	}
	bc = aa
aL:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(bc+dG))) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dI + 1
aM:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, Z)
	a = m.M
	c = m.StepsLeft
	bd = Z
	goto D
aN:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = dC
	goto aJ
aH:
	m.StepsLeft = c - 1
	dw = Fn1773(m, a8, 1)
	a = m.M
	c = m.StepsLeft
	if dw == 0 {
		goto aN
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = dx
	goto aI
aO:
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dJ)
	goto aM
aK:
	m.StepsLeft = c - 1
	dE = Fn1773(m, a8, 1)
	a = m.M
	c = m.StepsLeft
	if dE == 0 {
		goto aO
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = dF
	goto aL
aP:
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = dT
	goto G
E:
	m.StepsLeft = c - 1
	dN = Fn11088(m, a7, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dN == 0 {
		goto aP
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = dO
	goto F
aQ:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dZ)
	goto J
H:
	m.StepsLeft = c - 1
	dV = Fn11088(m, a7, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dV == 0 {
		goto aQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = dW
	goto I
K:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2 + bk
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3 + bk
	C = d + 32
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bl == d4 {
		goto aR
	}
	bm = bl
aS:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d8 = 7
	*(*uint8)(unsafe.Add(a, uint32(bm+d7))) = uint8(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	ad = bn
aT:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ec == ad {
		goto aU
	}
	bo = ad
aV:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(bo+ef))) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eh + 1
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bp == ek {
		goto aX
	}
	bq = bp
aY:
	en = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eo = 46
	*(*uint8)(unsafe.Add(a, uint32(bq+en))) = uint8(eo)
	ep = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = ep + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	ae = br
aZ:
	es = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if es == ae {
		goto a0
	}
	bs = ae
a1:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(bs+ev))) = uint8(bt)
	ew = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ew + bt
a2:
	bu = 1
	ey = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey + bu
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8494567
	bv = bu
	goto L
a3:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = eb
	goto aT
aR:
	m.StepsLeft = c - 1
	d5 = Fn11088(m, C, 1, 64)
	a = m.M
	c = m.StepsLeft
	if d5 == 0 {
		goto a3
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = d6
	goto aS
a4:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ei)
	goto aW
aU:
	m.StepsLeft = c - 1
	ed = Fn11088(m, C, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ed == 0 {
		goto a4
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = ee
	goto aV
a5:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = er
	goto aZ
aX:
	m.StepsLeft = c - 1
	el = Fn11088(m, C, 1, 64)
	a = m.M
	c = m.StepsLeft
	if el == 0 {
		goto a5
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = em
	goto aY
a6:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ex)
	goto a2
a0:
	m.StepsLeft = c - 1
	et = Fn11088(m, C, 1, 64)
	a = m.M
	c = m.StepsLeft
	if et == 0 {
		goto a6
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bs = eu
	goto a1
M:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eA + bw
	eB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB + bw
	D = d + 32
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bx == eC {
		goto a7
	}
	by = bx
a8:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eG = 8
	*(*uint8)(unsafe.Add(a, uint32(by+eF))) = uint8(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = eH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz
	af = bz
a9:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eK == af {
		goto ba
	}
	bA = af
bb:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(bA+eN))) = uint8(eO)
	eP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eP + 1
bc:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bB == eS {
		goto bd
	}
	bC = bB
be:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eW = 47
	*(*uint8)(unsafe.Add(a, uint32(bC+eV))) = uint8(eW)
	eX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bD = eX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	ag = bD
bf:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e0 == ag {
		goto bg
	}
	bE = ag
bh:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(bE+e3))) = uint8(bF)
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e4 + bF
bi:
	bG = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6 + bG
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8479578
	bH = bG
	goto N
bj:
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eI)
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = eJ
	goto a9
a7:
	m.StepsLeft = c - 1
	eD = Fn11088(m, D, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eD == 0 {
		goto bj
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = eE
	goto a8
bk:
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eQ)
	goto bc
ba:
	m.StepsLeft = c - 1
	eL = Fn11088(m, D, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eL == 0 {
		goto bk
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bA = eM
	goto bb
bl:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = eZ
	goto bf
bd:
	m.StepsLeft = c - 1
	eT = Fn11088(m, D, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eT == 0 {
		goto bl
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bC = eU
	goto be
bm:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(e5)
	goto bi
bg:
	m.StepsLeft = c - 1
	e1 = Fn11088(m, D, 1, 64)
	a = m.M
	c = m.StepsLeft
	if e1 == 0 {
		goto bm
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bE = e2
	goto bh
Q:
	m.StepsLeft = c - 1
	Fn1062(m, bI)
	a = m.M
	c = m.StepsLeft
	goto R
S:
	m.StepsLeft = c - 1
	Fn1062(m, bJ)
	a = m.M
	c = m.StepsLeft
	goto T
U:
	m.StepsLeft = c - 1
	Fn1062(m, bK)
	a = m.M
	c = m.StepsLeft
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(aB))) = cg
	cc = 1
	goto ai
Y:
	t = base.I32_wrap_i64(K) | 4
	goto d
f:
	m.StepsLeft = c - 1
	fA = Fn6727(m, e, r, s)
	a = m.M
	c = m.StepsLeft
	if fA != 0 {
		goto n
	}
	I = 0
	goto i
bn:
	b8 = base.I32_wrap_i64(K)
	if b8 < 0 {
		goto f
	}
	b9 = 1
	t = b8<<(uint(b9)%32) | b9
	goto d
X:
	if v == -541165879296 {
		goto bn
	}
	if v != -498216206336 {
		goto f
	}
	ah = 0
	fi = m.G0
	f = fi - 16
	m.G0 = f
	fJ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 52
	fj = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fj
	bL = f + 8
	m.StepsLeft = c - 1
	fk = Fn6869(m, e, 3, bL)
	a = m.M
	c = m.StepsLeft
	if fk == ah {
		l = ah
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(f)+8))
	au = L & -4294967296
	if au != -541165879296 {
		goto bo
	}
	bW = base.I32_wrap_i64(L)
	if bW < 0 {
		goto o
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW<<(uint(ao)%32) | ao
	l = ao
a:
	fs = *(*int32)(unsafe.Add(a, uint32(f)))
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft
	m.G0 = f + 16
	if l != 0 {
		goto n
	}
	I = 0
	goto i
o:
	m.StepsLeft = c - 1
	fr = Fn6727(m, e, bL, s)
	a = m.M
	c = m.StepsLeft
	l = fr
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(s))) = base.I32_wrap_i64(L) | 4
	l = 1
	goto a
bo:
	if au == -485331304448 {
		goto bp
	}
	if au != -489626271744 {
		goto o
	}
	ai = base.I32_wrap_i64(L)
	bM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bM&8 == 0 {
		goto bq
	}
	j = bM
	k = ai
br:
	if j&512 == 0 {
		an = k
		goto p
	}
	if j&2048 != 0 {
		goto bs
	}
	fm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if j&64 != 0 {
		goto bt
	}
	g = fm
bu:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j&1024 != 0 {
		goto bv
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bR = (fp + 208) & 255
	if uint32(E) < 2 {
		F = bR
		goto j
	}
	bS = bR
	al = g + 2
bw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	bT = bS*10 + (fq+208)&255
	bU = al + 2
	if uint32(bU) < uint32(g+E<<1) {
		bS = bT
		al = bU
		goto bw
	}
	am = bT
bx:
	if am < 0 {
		an = k
		goto p
	}
	F = am
j:
	bV = 1
	an = F<<(uint(bV)%32) | bV
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	l = 1
	goto a
bq:
	m.StepsLeft = c - 1
	aj = Fn6706(m, e, ai)
	a = m.M
	c = m.StepsLeft
	if aj == 0 {
		l = ah
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = fl
	k = aj
	goto br
bs:
	F = int32(uint32(j) >> 16)
	goto j
bt:
	g = k + 8
	goto bu
bv:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bN = (fn - 48) & 255
	if uint32(E) < 2 {
		F = bN
		goto j
	}
	bO = bN
	ak = g + 1
by:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bP = bO*10 + (fo-48)&255
	bQ = ak + 1
	if uint32(bQ) < uint32(g+E) {
		bO = bP
		ak = bQ
		goto by
	}
	am = bP
	goto bx
Z:
	bY = 0
	m.StepsLeft = c - 1
	aq = Fn6706(m, e, ap)
	a = m.M
	c = m.StepsLeft
	if aq == bY {
		I = bY
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aq)))
	n = fu
	o = aq
	goto aa
ab:
	H = int32(uint32(n) >> 16)
	goto g
ac:
	h = o + 8
	goto ad
ae:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bZ = (fw - 48) & 255
	if uint32(G) < 2 {
		H = bZ
		goto g
	}
	ar = h + 1
	b0 = bZ
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b1 = b0*10 + (fx-48)&255
	b2 = ar + 1
	if uint32(b2) < uint32(h+G) {
		ar = b2
		b0 = b1
		goto bz
	}
	at = b1
	goto ag
ah:
	N = base.I64_extend_i32_u(u) | -489626271744
	goto h
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fK = *(*int64)(unsafe.Add(a, uint32(cd)+72))
	*(*int64)(unsafe.Add(a, uint32(cd)+72)) = -523986010112
	m.StepsLeft = c
	return fK
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, eK, c, eL, bB, eM, eN, eO, eP, y, eQ, bC, ab, av, bD, ac int32
	var bE, eR, bF, eS, bG, eT, eU, eV, eW, r, u, I, bH, bI, ad, eX int32
	var bJ, eY, bK, eZ, e0, e1, aw, ax, e2, P, bL, e3, e4, bM, bN, e5 int32
	var ay, bO, ae, bP, bQ, bR, az, bS, bT, bU, bV, bW, af, e6, bX, e7 int32
	var bY, e8, e9, fa, bZ, b0, b1, b2, b3, aA, aB, aC, b4, b5, b6, ag int32
	var fb, b7, fc, b8, fd, fe, ff, b9, ca, cb, cc, cd, ah, fg, ce, aD int32
	var fh, fi, fj, ai, aE, e, l, fk, aF, g, cf, J, cg, fl, fm, ch int32
	var aG, aH, aI, ci, fn, fo, fp, fq, fr, cj, fs, ck, cl, ft, fu, fv int32
	var cm, cn, fw, fx, h, co, K, cp, fy, fz, cq, aJ, aK, aL, cr, fA int32
	var fB, fC, fD, fE, z, Q, fF, fG, cs, fH, fI, fJ, ct, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, cu, A, fT, aj, fU, fV, fW, fX, aM, cv int32
	var B, R, fY, fZ, cw, f0, f1, f2, cx, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, cy, ge, gf, gg, gh, gi, gj, gk, cz, gl, gm, S int32
	var gn, gp, C, T, gq, gr, cA, gs, gt, gu, cB, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, aN, cC int32
	var cD, aO, ak, gO, cE, gP, gQ, gR, aP, cF, cG, cH, U, V, cI, cJ int32
	var gS, D, gT, gU, gV, cK, al, cL, cM, aQ, gW, gX, cN, gY, cO, gZ int32
	var g0, g1, g2, v, n, E, f, g3, W, i, cP, L, cQ, g4, g5, cR int32
	var aR, aS, aT, cS, g6, g7, g8, g9, ha, hb, cT, cU, cV, cW, hc, hd int32
	var aU, cX, cY, aV, he, hf, j, cZ, N, c0, hg, hh, c1, aW, aX, aY int32
	var c2, hi, hj, hk, hl, hm, F, X, hn, ho, c3, hp, hq, hr, c4, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, c5, G, c6, hB, c7, c8, hC, hD int32
	var c9, hE, hF, hG, H, da, aZ, db, hH, k, d, hI, hJ, dc, dd, am int32
	var hK, hL, hM, de, hN, df, dg, dh, hO, Y, di, hP, hQ, dj, dk, hR int32
	var a0, dl, an, dm, dn, ao, a1, do, dp, a2, dq, dr, ds, a3, dt, a4 int32
	var a5, a6, hS, du, dv, dw, dx, hT, dy, dz, hU, hV, hW, dA, dB, ap int32
	var hX, hY, hZ, dC, h0, dD, dE, dF, h1, Z, dG, h2, h3, dH, dI, h4 int32
	var a7, dJ, aq, dK, dL, ar, a8, dM, dN, a9, dO, dP, dQ, ba, dR, bb int32
	var bc, bd, h5, dS, dT, dU, dV, h6, dW, dX, h7, h8, dY, be, dZ, s int32
	var h9, ia, ib, ic, d0, d1, id, d2, d3, bf, t, ie, ig, bg, ih, ii int32
	var ij, d4, d5, ik, bh, il, im, in, d6, as, io, d7, bi, d8, bj, d9 int32
	var bk, ea, ip, eb, ec, ed, ee, q, iq, w, ir, is, it, iu, iv, iw int32
	var ix, ef, iy, iz, iA, iB, iC, bl, iD, iE, iF, o, eg, aa, eh, iG int32
	var iH, ei, ej, iI, bm, iJ, ek, iK, el, bn, bo, em, bp, en, eo, iL int32
	var ep, eq, iM, er, bq, es, et, eu, ev, at, ew, ex, au, br, ey, ez int32
	var eA, bs, eB, eC, bt, eD, bu, bv, bw, iN, eE, eF, eG, eH, iO, eI int32
	var eJ, iP, iQ, O, iR, iS, x int32
	var bx, by, bz, bA int64
	_, _, _, _, _, _ = h9, ia, ib, io, iy, iD
	p = l3
	eK = m.G0
	c = eK - 48
	m.G0 = c
	eL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+8)))
	if eM&18433 != 0 {
		goto J
	}
	y = bB
K:
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bC = 48
	if eQ&bC == bC {
		r = y
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if ab == 0 {
		r = y
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	bD = int32(uint32(av)>>9) & 127
	if uint32(bD) < 32 {
		r = y
		goto i
	}
	if av&256|base.B2i32(100 <= uint32(bD)) != 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	if av&8 != 0 {
		goto L
	}
	bE = 76
M:
	eR = *(*int32)(unsafe.Add(a, uint32(ab+bE)+4))
	if ac != eR&-8 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bF&256 != 0 {
		goto p
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if bF&8 != 0 {
		goto N
	}
	bG = 76
O:
	eT = *(*int32)(unsafe.Add(a, uint32(ac+bG)+4))
	if eS == eT&-8 {
		r = y
		goto i
	}
p:
	m.StepsLeft = b - 1
	eU = Fn5890(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if eU == 0 {
		goto P
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	r = eW
i:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bH = I & 3
	bI = 0
	if bH|base.B2i32(I == bI) == bI {
		goto Q
	}
	if bH != 1 {
		goto a
	}
	ax = I & -4
	e2 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if e2 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bL = u & 7
	if bL != 0 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	bM = 192
	if e4&bM == bM {
		goto S
	}
	bN = 20
T:
	e5 = *(*int32)(unsafe.Add(a, uint32(u+bN)))
	ay = e5
v:
	bO = (p&255 ^ base.I32_rotl(ay, int32(5))) * -480352335
	if uint32(bO) <= 1 {
		goto U
	}
	ae = bO & -2
V:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bQ = int32(uint32(ae) >> (uint(bP) % 32))
	bR = bQ << 2
	az = *(*int32)(unsafe.Add(a, uint32(P+bR)))
	if az == 0 {
		goto a
	}
	bS = 32 - bP
	if P != 0 {
		goto W
	}
	bT = 0
X:
	bU = P + bT<<2
	if az&-2 != ae {
		goto w
	}
	bV = bR + bU
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	af = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = e6 & 15
	e7 = *(*int32)(unsafe.Add(a, uint32(af+bX<<2)))
	if e7 != u {
		goto w
	}
	bY = bX - 1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if e8&8 != 0 {
		goto Y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(af+bY<<2)+44))
	bZ = fa
Z:
	if p&255 == bZ&255 {
		cc = az
		cd = bV
		goto x
	}
w:
	b0 = -1
	b1 = int32(int64(b0<<(uint(bS)%32)) ^ int64(b0))
	b2 = b1 & (bQ + 1)
	b3 = *(*int32)(unsafe.Add(a, uint32(P+b2<<2)))
	if b3 == 0 {
		goto a
	}
	aA = 2
	aB = b2
	aC = b3
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC&-2 != ae {
		goto y
	}
	b4 = 2
	b5 = bU + aB<<(uint(b4)%32)
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ag = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = fb & 15
	fc = *(*int32)(unsafe.Add(a, uint32(ag+b7<<(uint(b4)%32))))
	if fc != u {
		goto y
	}
	b8 = b7 - 1
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if fd&8 != 0 {
		goto ab
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ag+b8<<2)+44))
	b9 = ff
ac:
	if p&255 == b9&255 {
		cc = aC
		cd = b5
		goto x
	}
y:
	ca = (aA + aB) & b1
	cb = *(*int32)(unsafe.Add(a, uint32(P+ca<<2)))
	if cb != 0 {
		aA = aA + 1
		aB = ca
		aC = cb
		goto aa
	}
a:
	fS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cu = 48
	if fS&cu == cu {
		goto ad
	}
	gG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(r)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 44
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(l1)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gN & 15
	aN = c + 32
	cC = c + 16
	cD = c + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(gI+5))))
	ak = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ak != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO
ag:
	U = *(*int32)(unsafe.Add(a, uint32(cD)))
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V&1 == 0 {
		goto ah
	}
ai:
	D = U | 4
j:
	if p&28 != 4 {
		goto aj
	}
	al = D
ak:
	if p&1 != 0 {
		aQ = al
		goto z
	}
	cL = al | 8192
	if p&4 != 0 {
		goto al
	}
	cM = cL
am:
	if p&8 == 0 {
		aQ = cM
		goto z
	}
	aQ = cL
z:
	*(*int32)(unsafe.Add(a, uint32(cD))) = aQ | p<<3&16
	gW = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	gX = Fn5461(m, l0, aN, cC, l2, p&255|gW<<8)
	a = m.M
	b = m.StepsLeft
	cN = gX
an:
	if cN == 0 {
		O = 0
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	g0 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	v = Fn5880(m, l0, gZ, int32(uint32(g0)>>6)&31, aN, g1, g2, c+15)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v == 0 {
		goto ao
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	W = int32(uint32(g3)>>6) & 31
	if uint32(f) < uint32(W) {
		goto ap
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(hb-16)))
	if uint32(cT) <= uint32(f-W) {
		goto aq
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	hf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(hf+(f-W)<<3))) = bA
	if uint64(bA) < 18446743571198377984 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bA)&-1048576)))
	if j == 0 {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if cZ != n {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(f) < uint32(N) {
		goto as
	}
	hh = *(*int32)(unsafe.Add(a, uint32(j)+196))
	c1 = hh + N
	if uint32(c1) < uint32(f) {
		goto q
	}
	aW = f + 1
	aX = c1
at:
	if uint32(f) < uint32(N) {
		goto au
	}
	aY = N
av:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = aY
	if uint32(aW) < uint32(aX) {
		goto aw
	}
	c2 = aW
ax:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = c2 - aY
A:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F == 0 {
		goto k
	}
	X = F & -1048576
	hn = *(*int32)(unsafe.Add(a, uint32(X)))
	if hn == 0 {
		goto ay
	}
	ho = *(*int32)(unsafe.Add(a, uint32(F-8)))
	c3 = ho & -4
az:
	hp = *(*int32)(unsafe.Add(a, uint32(c3)))
	hq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hp)+8))))
	if hq == 0 {
		goto k
	}
	hr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(hr)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+32))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+16)))
	if hs == 1 {
		goto aA
	}
aB:
	hx = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, hx, F, hz)
	a = m.M
	b = m.StepsLeft
k:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(v))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if hA != 0 {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if c5 == 0 {
		goto aC
	}
	H = c5
aD:
	da = H & 3
	aZ = 0
	db = base.B2i32(da == aZ) & base.B2i32(H != aZ)
	if db|base.B2i32(da == 1) == aZ {
		goto aE
	}
	if db != 0 {
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(p)
	iF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iF
	o = H & -4
	eg = c + 40
	aa = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = aa & 7
	if eh != 0 {
		goto aG
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aa)))
	ei = 192
	if iH&ei == ei {
		goto aH
	}
	ej = 20
aI:
	iI = *(*int32)(unsafe.Add(a, uint32(aa+ej)))
	bm = iI
B:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+16))
	iK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bn = 32 - el
	bo = int32(1) << (uint(bn) % 32)
	em = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if em != 0 {
		goto aJ
	}
	bp = 0
aK:
	if uint32(int32(uint32(bp*3)>>2)) <= uint32(ek+iK) {
		goto aL
	}
	er = el
	bq = em
	es = bn
	et = bo
aM:
	eu = -2
	ev = (base.I32_rotl(bm, int32(5)) ^ iJ) * -480352335
	if uint32(ev) <= 1 {
		goto aN
	}
	at = ev & eu
aO:
	ew = int32(uint32(at) >> (uint(er) % 32))
	ex = 2
	au = bq + ew<<(uint(ex)%32)
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(br) < uint32(ex) {
		goto aP
	}
	ez = -1
	eA = au
	bs = 1
	eB = ew
	eC = br
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC | bt
	eD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = (bs + eB) & int32(int64(ez<<(uint(es)%32))^int64(ez))
	bv = eD + bu<<2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(bt) < uint32(bw) {
		eA = bv
		bs = bs + bt
		eB = bu
		eC = bw
		goto aQ
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	eE = 2
	eF = bv
	eG = bw
	eH = eD + int32(1)<<(uint(32-iN)%32)<<(uint(eE)%32) + bu<<(uint(eE)%32)
aR:
	if eG == 1 {
		goto aS
	}
	eJ = at
aT:
	*(*int32)(unsafe.Add(a, uint32(eF))) = eJ
	iP = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = iQ + 1
l:
	O = 1
h:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	x = O
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return x
J:
	m.StepsLeft = b - 1
	eN = Fn6406(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		x = 0
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	y = eP
	goto K
L:
	bE = 52
	goto M
N:
	bG = 52
	goto O
P:
	x = 0
	goto b
r:
	e = int32(uint32(aE) >> 8)
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	fk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aF = int32(uint32(fk)>>6) & 31
	if uint32(e) < uint32(aF) {
		goto aU
	}
	cj = e - aF
	fs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(fs-16)))
	if uint32(cj) < uint32(ck) {
		goto C
	}
	cl = cj + 1
	ft = *(*int32)(unsafe.Add(a, uint32(l)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	if fv != 25358736 {
		goto aV
	}
aW:
	cm = 3
	cn = int32(uint32(int32(1)<<(uint(0-base.I32_clz(cl<<(uint(cm)%32)+15))%32))>>(uint(cm)%32)) - 2
aX:
	m.StepsLeft = b - 1
	fw = Fn6987(m, l, l0, ck, cn)
	a = m.M
	b = m.StepsLeft
	if fw != 0 {
		goto C
	}
	x = 0
	goto b
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bJ = eX & 15
	eY = *(*int32)(unsafe.Add(a, uint32(ad+bJ<<2)))
	if u != eY {
		goto a
	}
	bK = bJ - 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if eZ&8 != 0 {
		goto aY
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ad+bK<<2)+44))
	aw = e1
aZ:
	if p&255 != aw&255 {
		goto a
	}
	ai = I
	aE = aw
	goto r
aY:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(ad+bK<<1)+36)))
	aw = e0
	goto aZ
R:
	if bL != 4 {
		ay = u * -1640531527
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(u^4)+8))
	ay = e3
	goto v
S:
	bN = 28
	goto T
U:
	ae = -2
	goto V
W:
	bT = int32(1) << (uint(bS) % 32)
	goto X
x:
	if uint32(cc) < 2 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cd)))
	fg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ce = fg&15 - 1
	aD = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if fh&8 != 0 {
		goto a0
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aD+ce<<2)+44))
	ai = ah
	aE = fj
	goto r
Y:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(af+bY<<1)+36)))
	bZ = e9
	goto Z
ab:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(ag+b8<<1)+36)))
	b9 = fe
	goto ac
a0:
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(aD+ce<<1)+36)))
	ai = ah
	aE = fi
	goto r
D:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == 0 {
		goto m
	}
	Q = z & -1048576
	fF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fF == 0 {
		goto a1
	}
	fG = *(*int32)(unsafe.Add(a, uint32(z-8)))
	cs = fG & -4
a2:
	fH = *(*int32)(unsafe.Add(a, uint32(cs)))
	fI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fH)+8))))
	if fI == 0 {
		goto m
	}
	fJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(fJ)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	if fK == 1 {
		goto a3
	}
a4:
	fP = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, fP, z, fR)
	a = m.M
	b = m.StepsLeft
m:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(ai))
	x = 1
	goto b
aU:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	bx = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(l+e<<3+16))) = bx
	if uint64(bx) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bx)&-1048576)))
	if g == 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if cf != l {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(e) < uint32(J) {
		goto a5
	}
	fm = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ch = fm + J
	if uint32(ch) < uint32(e) {
		goto s
	}
	aG = e + 1
	aH = ch
a6:
	if uint32(e) < uint32(J) {
		goto a7
	}
	aI = J
a8:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aI
	if uint32(aG) < uint32(aH) {
		goto a9
	}
	ci = aG
ba:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ci - aI
bb:
	goto D
bc:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto bb
s:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if fn != 1 {
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if fo != 0 {
		goto d
	}
	if cf != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = l
	fq = *(*int32)(unsafe.Add(a, uint32(g)+172))
	fr = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(fq) < uint32(fr) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
a5:
	cg = e + 1
	if uint32(cg) < uint32(J) {
		goto s
	}
	fl = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aG = cg
	aH = fl + J
	goto a6
a7:
	aI = e
	goto a8
a9:
	ci = aH
	goto ba
bd:
	m.StepsLeft = b - 1
	fp = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if fp == 0 {
		goto bc
	}
	goto be
C:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	fx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	by = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(fx+(e-aF)<<3))) = by
	if uint64(by) < 18446743571198377984 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(by)&-1048576)))
	if h == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if co != l {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(e) < uint32(K) {
		goto bf
	}
	fz = *(*int32)(unsafe.Add(a, uint32(h)+196))
	cq = fz + K
	if uint32(cq) < uint32(e) {
		goto t
	}
	aJ = e + 1
	aK = cq
bg:
	if uint32(e) < uint32(K) {
		goto bh
	}
	aL = K
bi:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aL
	if uint32(aJ) < uint32(aK) {
		goto bj
	}
	cr = aJ
bk:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = cr - aL
bl:
	goto D
aV:
	if uint32(cl) < 7 {
		cn = 6
		goto aX
	}
	goto aW
bm:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bl
t:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if fA != 1 {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if fB != 0 {
		goto e
	}
	if co != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = l
	fD = *(*int32)(unsafe.Add(a, uint32(h)+172))
	fE = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(fD) < uint32(fE) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto e
bf:
	cp = e + 1
	if uint32(cp) < uint32(K) {
		goto t
	}
	fy = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aJ = cp
	aK = fy + K
	goto bg
bh:
	aL = e
	goto bi
bj:
	cr = aK
	goto bk
bn:
	m.StepsLeft = b - 1
	fC = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		goto bm
	}
	goto bo
a1:
	cs = Q + 32
	goto a2
a3:
	fL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+68))
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN+172)))
	if fM != fO {
		goto m
	}
	goto a4
ad:
	m.StepsLeft = b - 1
	A = Fn3396(m, l0, 29)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto bp
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(aj)))
	aM = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(fX))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fW
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = fU&1999 | 48
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(cv)))
	if B == aM {
		goto n
	}
	R = B & -1048576
	fY = *(*int32)(unsafe.Add(a, uint32(R)))
	if fY == 0 {
		goto bq
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(B-8)))
	cw = fZ & -4
br:
	f0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f0)+8))))
	if f1 == 0 {
		goto n
	}
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(f2)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)+32))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+16)))
	if f3 == 1 {
		goto bs
	}
bt:
	f8 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, f8, B, ga)
	a = m.M
	b = m.StepsLeft
n:
	gb = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cv))), uint32(A))
	m.StepsLeft = b - 1
	gc = Fn6995(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	if gc == gb {
		x = aM
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ge
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 44
	gf = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l1)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gj & 15
	gk = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	cz = Fn5468(m, l0, c+32, c+20, l2, p, gk, c+40)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		goto bu
	}
bv:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gF
	x = cz
	goto b
bp:
	x = 0
	goto b
bq:
	cw = R + 32
	goto br
bs:
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+68))
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+172)))
	if f5 != f7 {
		goto n
	}
	goto bt
bu:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if C == 0 {
		goto o
	}
	T = C & -1048576
	gq = *(*int32)(unsafe.Add(a, uint32(T)))
	if gq == 0 {
		goto bw
	}
	gr = *(*int32)(unsafe.Add(a, uint32(C-8)))
	cA = gr & -4
bx:
	gs = *(*int32)(unsafe.Add(a, uint32(cA)))
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gs)+8))))
	if gt == 0 {
		goto o
	}
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(gu)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)+32))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+16)))
	if gv == 1 {
		goto by
	}
bz:
	gA = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gA, C, gC)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = gl
	gD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = gD&-16 | gp
	goto bv
bw:
	cA = T + 32
	goto bx
by:
	gw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+68))
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy+172)))
	if gx != gz {
		goto o
	}
	goto bz
bA:
	cG = cF + 1
	if uint32(aO) < uint32(cG) {
		goto bB
	}
	cH = aO
bC:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cH
	if uint32(aP) < 4294966784 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn6732(m, l0)
	a = m.M
	b = m.StepsLeft
	cN = 0
	goto an
ae:
	gO = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = gO - 1
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if gP&8 != 0 {
		goto bD
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak+cE<<2)+44))
	aP = gR
bE:
	cF = int32(uint32(aP) >> 8)
	if cF != 16777215 {
		goto bA
	}
	goto af
bD:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ak+cE<<1)+36)))
	aP = gQ
	goto bE
bB:
	cH = cG
	goto bC
ah:
	cI = V & 6
	if cI != 0 {
		goto bF
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if gS&2 == 0 {
		D = U
		goto j
	}
	goto ai
bF:
	if cI != 4 {
		D = U
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(V&-8)+4))
	if base.B2i32(9 < uint32(cJ))|base.B2i32(int32(1)<<(uint(cJ)%32)&769 == 0) != 0 {
		D = U
		goto j
	}
	D = U | 8
	goto j
aj:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[1])))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+1476))
	if V == gV {
		goto bG
	}
	cK = D | 512
bH:
	al = cK
	goto ak
bG:
	cK = D
	goto bH
al:
	cM = al
	goto am
ao:
	O = 0
	goto h
ap:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	bz = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(n+f<<3+16))) = bz
	if uint64(bz) < 18446743571198377984 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bz)&-1048576)))
	if i == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if cP != n {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(f) < uint32(L) {
		goto bI
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	cR = g5 + L
	if uint32(cR) < uint32(f) {
		goto u
	}
	aR = f + 1
	aS = cR
bJ:
	if uint32(f) < uint32(L) {
		goto bK
	}
	aT = L
bL:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aT
	if uint32(aR) < uint32(aS) {
		goto bM
	}
	cS = aR
bN:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = cS - aT
bO:
	goto A
bP:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto bO
u:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if g6 != 1 {
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if g7 != 0 {
		goto f
	}
	if cP != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = n
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	ha = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(g9) < uint32(ha) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto f
bI:
	cQ = f + 1
	if uint32(cQ) < uint32(L) {
		goto u
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aR = cQ
	aS = g4 + L
	goto bJ
bK:
	aT = f
	goto bL
bM:
	cS = aS
	goto bN
bQ:
	m.StepsLeft = b - 1
	g8 = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if g8 == 0 {
		goto bP
	}
	goto bR
aq:
	cU = 0
	cV = f + 1
	if uint32(cV) <= uint32(W) {
		aV = cU
		goto E
	}
	cW = cV - W
	hc = *(*int32)(unsafe.Add(a, uint32(E)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if hd != 25358736 {
		goto bS
	}
bT:
	aU = 16
	cX = cW<<3 + aU
	if uint32(cX) <= uint32(aU) {
		goto bU
	}
	cY = cX
bV:
	aV = int32(uint32(int32(1)<<(uint(0-base.I32_clz(cY-1))%32))>>3) - 2
E:
	m.StepsLeft = b - 1
	he = Fn6987(m, n, l0, cT, aV)
	a = m.M
	b = m.StepsLeft
	if he == 0 {
		O = cU
		goto h
	}
	goto ar
bS:
	if uint32(cW) < 7 {
		aV = 6
		goto E
	}
	goto bT
bU:
	cY = aU
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto A
q:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if hi != 1 {
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if hj != 0 {
		goto c
	}
	if cZ != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = n
	hl = *(*int32)(unsafe.Add(a, uint32(j)+172))
	hm = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(hl) < uint32(hm) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto c
as:
	c0 = f + 1
	if uint32(c0) < uint32(N) {
		goto q
	}
	hg = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aW = c0
	aX = hg + N
	goto at
au:
	aY = f
	goto av
aw:
	c2 = aX
	goto ax
bX:
	m.StepsLeft = b - 1
	hk = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if hk == 0 {
		goto bW
	}
	goto bY
ay:
	c3 = X + 32
	goto az
aA:
	ht = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+68))
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv+172)))
	if hu != hw {
		goto k
	}
	goto aB
aC:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c6 = *(*int32)(unsafe.Add(a, uint32(G)+2292))
	hB = *(*int32)(unsafe.Add(a, uint32(G)+2296))
	if c6 == hB {
		goto bZ
	}
	c9 = c6
b0:
	hE = *(*int32)(unsafe.Add(a, uint32(G)+2288))
	*(*int32)(unsafe.Add(a, uint32(hE+c9<<2))) = E
	hF = *(*int32)(unsafe.Add(a, uint32(G)+2292))
	*(*int32)(unsafe.Add(a, uint32(G)+2292)) = hF + 1
	hG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	H = hG
	goto aD
bZ:
	c7 = 1
	c8 = 3
	m.StepsLeft = b - 1
	hC = Fn11080(m, G+2288, c7, 4, 2, c8, c8, 268435455)
	a = m.M
	b = m.StepsLeft
	if hC == 0 {
		O = c7
		goto h
	}
	hD = *(*int32)(unsafe.Add(a, uint32(G)+2292))
	c9 = hD
	goto b0
aE:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = v
	goto l
aF:
	hH = m.G0
	k = hH - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	m.StepsLeft = b - 1
	d = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto b1
	}
b2:
	be = 0
b3:
	m.G0 = k + 16
	if be == 0 {
		goto l
	}
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = be | dZ
	s = *(*int32)(unsafe.Add(a, uint32(E&-1048576)+32))
	h9 = 48
	ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	ib = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(int32(24))))
	ic = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(ic) < uint32(d0) {
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	id = *(*int32)(unsafe.Add(a, uint32(d1)+968))
	if id != 0 {
		goto g
	}
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	d3 = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if d3 == -1 {
		goto b4
	}
	bf = d3
b5:
	if uint32(d2) < uint32(bf) {
		goto g
	}
	t = d1 + 832
	ie = 5
	ig = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ig+172)))
	ih = *(*int32)(unsafe.Add(a, uint32(bg)+112))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+968))
	if ii != 0 {
		goto g
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	d4 = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+2349)) = uint16(d4)
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+2348)) = uint8(d5)
	*(*uint8)(unsafe.Add(a, uint32(t)+2351)) = uint8(d4)
	*(*int64)(unsafe.Add(a, uint32(t)+2340)) = base.I64_extend_i32_u(d2) | base.I64_extend_i32_u(bf)<<32
	if ij == d5 {
		goto b6
	}
	iA = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2316)) = uint8(iA)
	iB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+3196))))
	if iB != 99 {
		goto g
	}
b7:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+3196)), uint32(ie))
	iC = *(*int32)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(iC)+68))
	iD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bl)+1260)), base.Ui32(int32(2))))
	iE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bl)+1276)), uint32(iE))
	m.StepsLeft = b - 1
	Fn7353(m, bl)
	a = m.M
	b = m.StepsLeft
g:
	O = dZ
	goto h
b1:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 27
	m.StepsLeft = b - 1
	hI = Fn1135(m, d, 4)
	a = m.M
	b = m.StepsLeft
	if hI != 2 {
		goto b8
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dY != 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto b2
b8:
	hJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dc = hJ & 15
	dd = dc - 1
	am = *(*int32)(unsafe.Add(a, uint32(H)+16))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if hK&8 != 0 {
		goto cb
	}
	hM = *(*int32)(unsafe.Add(a, uint32(am+dd<<2)+44))
	de = hM
cc:
	hN = *(*int32)(unsafe.Add(a, uint32(am+dc<<2)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(k))) = hN
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dg = 32 - df
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	di = Y & 7
	if di != 0 {
		goto cd
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	dj = 192
	if hQ&dj == dj {
		goto ce
	}
	dk = 20
cf:
	hR = *(*int32)(unsafe.Add(a, uint32(Y+dk)))
	a0 = hR
F:
	dl = (hO ^ base.I32_rotl(a0, int32(5))) * -480352335
	if uint32(dl) <= 1 {
		goto cg
	}
	an = dl & -2
ch:
	dm = int32(uint32(an) >> (uint(df) % 32))
	dn = 2
	ao = dh + dm<<(uint(dn)%32)
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(a1) < uint32(dn) {
		goto ci
	}
	dp = -1
	a2 = 1
	dq = ao
	dr = dm
	ds = a1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds | a3
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = (a2 + dr) & int32(int64(dp<<(uint(dg)%32))^int64(dp))
	a5 = dt + a4<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(a3) < uint32(a6) {
		a2 = a2 + a3
		dq = a5
		dr = a4
		ds = a6
		goto cj
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	du = 2
	dv = a5
	dw = a6
	dx = dt + int32(1)<<(uint(32-hS)%32)<<(uint(du)%32) + a4<<(uint(du)%32)
ck:
	if dw == 1 {
		goto cl
	}
	dz = an
cm:
	*(*int32)(unsafe.Add(a, uint32(dv))) = dz
	hU = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hV + 1
	hW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dA = hW & 15
	dB = dA - 1
	ap = *(*int32)(unsafe.Add(a, uint32(v)+16))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if hX&8 != 0 {
		goto cn
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ap+dB<<2)+44))
	dC = hZ
co:
	h0 = *(*int32)(unsafe.Add(a, uint32(ap+dA<<2)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(k))) = h0
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dE = 32 - dD
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	dG = Z & 7
	if dG != 0 {
		goto cp
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	dH = 192
	if h3&dH == dH {
		goto cq
	}
	dI = 20
cr:
	h4 = *(*int32)(unsafe.Add(a, uint32(Z+dI)))
	a7 = h4
G:
	dJ = (h1 ^ base.I32_rotl(a7, int32(5))) * -480352335
	if uint32(dJ) <= 1 {
		goto cs
	}
	aq = dJ & -2
ct:
	dK = int32(uint32(aq) >> (uint(dD) % 32))
	dL = 2
	ar = dF + dK<<(uint(dL)%32)
	a8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(a8) < uint32(dL) {
		goto cu
	}
	dN = -1
	a9 = 1
	dO = ar
	dP = dK
	dQ = a8
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ | ba
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = (a9 + dP) & int32(int64(dN<<(uint(dE)%32))^int64(dN))
	bc = dR + bb<<2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(ba) < uint32(bd) {
		a9 = a9 + ba
		dO = bc
		dP = bb
		dQ = bd
		goto cv
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dS = 2
	dT = bc
	dU = bd
	dV = dR + int32(1)<<(uint(32-h5)%32)<<(uint(dS)%32) + bb<<(uint(dS)%32)
cw:
	if dU == 1 {
		goto cx
	}
	dX = aq
cy:
	*(*int32)(unsafe.Add(a, uint32(dT))) = dX
	h7 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h8 + 1
	be = d
	goto b3
cb:
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(am+dd<<1)+36)))
	de = hL
	goto cc
cd:
	if di != 4 {
		a0 = Y * -1640531527
		goto F
	}
	hP = *(*int32)(unsafe.Add(a, uint32(Y^4)+8))
	a0 = hP
	goto F
ce:
	dk = 28
	goto cf
cg:
	an = -2
	goto ch
ci:
	if dh != 0 {
		goto cz
	}
	do = 0
cA:
	dv = ao
	dw = a1
	dx = ao + do<<2
	goto ck
cz:
	do = int32(1) << (uint(dg) % 32)
	goto cA
cl:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hT - dy
	dz = an | dy
	goto cm
cn:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(ap+dB<<1)+36)))
	dC = hY
	goto co
cp:
	if dG != 4 {
		a7 = Z * -1640531527
		goto G
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Z^4)+8))
	a7 = h2
	goto G
cq:
	dI = 28
	goto cr
cs:
	aq = -2
	goto ct
cu:
	if dF != 0 {
		goto cB
	}
	dM = 0
cC:
	dT = ar
	dU = a8
	dV = ar + dM<<2
	goto cw
cB:
	dM = int32(1) << (uint(dE) % 32)
	goto cC
cx:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h6 - dW
	dX = aq | dW
	goto cy
b9:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto ca
b4:
	bf = d0
	goto b5
b6:
	ik = *(*int32)(unsafe.Add(a, uint32(t)))
	bh = *(*int32)(unsafe.Add(a, uint32(ik)+68))
	if bh != bg {
		goto H
	}
	il = *(*int32)(unsafe.Add(a, uint32(bg)+112))
	im = *(*int32)(unsafe.Add(a, uint32(il)+968))
	if im&-2 == 2 {
		goto H
	}
	in = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(in)+3668)) = uint8(d6)
	as = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	io = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(as)+4020)), base.Ui32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+944))
	if d7 == 0 {
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(as)+940))
	d8 = d7 << 2
	bj = d8 - 4
	d9 = 28
	if bj&d9 != d9 {
		goto cD
	}
	ee = bi
cE:
	if uint32(bj) < 28 {
		goto I
	}
	q = ee
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(q)))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(iq)+2316)) = uint8(w)
	ir = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*uint8)(unsafe.Add(a, uint32(ir)+2316)) = uint8(w)
	is = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*uint8)(unsafe.Add(a, uint32(is)+2316)) = uint8(w)
	it = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*uint8)(unsafe.Add(a, uint32(it)+2316)) = uint8(w)
	iu = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*uint8)(unsafe.Add(a, uint32(iu)+2316)) = uint8(w)
	iv = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*uint8)(unsafe.Add(a, uint32(iv)+2316)) = uint8(w)
	iw = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*uint8)(unsafe.Add(a, uint32(iw)+2316)) = uint8(w)
	ix = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*uint8)(unsafe.Add(a, uint32(ix)+2316)) = uint8(w)
	ef = q + 32
	if ef != bi+d8 {
		q = ef
		goto cF
	}
I:
	iy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(as)+4020)), base.Ui32(int32(1))))
	iz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+3196))))
	if iz == 99 {
		goto b7
	}
	goto g
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	bk = bi
	ea = 0 - (int32(uint32(bj)>>2)+1)&7
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bk)))
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(ip)+2316)) = uint8(eb)
	ec = bk + 4
	ed = ea + eb
	if ed != 0 {
		bk = ec
		ea = ed
		goto cG
	}
	ee = ec
	goto cE
aG:
	if eh != 4 {
		bm = aa * -1640531527
		goto B
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aa^4)+8))
	bm = iG
	goto B
aH:
	ej = 28
	goto aI
aJ:
	bp = bo
	goto aK
aL:
	en = 2
	if uint32(ek) < uint32(int32(uint32(bp)>>(uint(en)%32))) {
		goto cH
	}
	eo = bo
cI:
	m.StepsLeft = b - 1
	iL = Fn1135(m, o, eo)
	a = m.M
	b = m.StepsLeft
	if iL == 2 {
		goto l
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	eq = 32 - ep
	iM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	er = ep
	bq = iM
	es = eq
	et = int32(1) << (uint(eq) % 32)
	goto aM
cH:
	eo = en << (uint(bn) % 32)
	goto cI
aN:
	at = eu
	goto aO
aP:
	if bq != 0 {
		goto cJ
	}
	ey = 0
cK:
	eF = au
	eG = br
	eH = au + ey<<2
	goto aR
cJ:
	ey = et
	goto cK
aS:
	iO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = iO - eI
	eJ = at | eI
	goto aT
}
func Fn5897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var eJ, b, eK, eL, i, eM, z, eN, eO, eP, n, f, eQ, bN, eR, bO int32
	var v, eS, eT, bP, eU, aI, eV, N, bQ, bR, bS, aJ, bT, eW, eX, bU int32
	var bV, eY, aK, bW, ap, bX, bY, aL, aM, bZ, b0, eZ, b1, b2, b3, b4 int32
	var b5, aN, b6, aO, aP, b7, b8, b9, ca, e0, cb, cc, cd, aQ, ce, O int32
	var P, aR, cf, e1, e2, aS, e3, e4, aT, e5, aU, e6, aV, cg, aW, e7 int32
	var aX, ch, e8, ci, e9, fa, cj, fb, fc, ck, fd, fe, cl, ff, cm, o int32
	var fg, fh, fi, fj, fk, fl, fm, fn, k, e, fo, cn, fp, fq, fr, fs int32
	var ft, w, fu, fv, fw, fx, co, cp, fy, aY, fz, fA, fB, fC, fD, Q int32
	var cq, cr, aZ, cs, ct, fE, cu, aq, cv, cw, a0, fF, fG, fH, a1, fI int32
	var cx, fJ, fK, cy, cz, cA, x, R, cB, a2, fL, fM, S, T, cC, cD int32
	var fN, A, fO, fP, fQ, cE, ar, cF, cG, a3, fR, cH, cI, cJ, a4, as int32
	var fS, cK, fT, fU, fV, a5, cL, cM, cN, U, V, cO, cP, fW, B, fX int32
	var fY, fZ, cQ, at, cR, cS, a6, f0, f1, cT, f2, f3, f4, au, cU, d int32
	var cV, f5, cW, cX, cY, cZ, c0, c1, c2, W, a7, f6, f7, f8, c3, f9 int32
	var a8, c4, ga, gb, av, a9, gc, gd, ge, c5, gf, c6, c7, gg, gh, ba int32
	var gi, X, bb, c8, c9, gj, gk, gl, h, g, gm, da, gn, db, u, gp int32
	var gq, dc, dd, bc, gr, Y, de, df, dg, bd, dh, gs, gt, di, dj, gu int32
	var be, dk, aw, dl, dm, bf, bg, dn, do, gv, dp, dq, dr, ds, dt, bh int32
	var du, bi, bj, dv, dw, dx, dy, gw, dz, dA, dB, bk, dC, Z, aa, bl int32
	var dD, gx, gy, dE, gz, gA, bm, dF, dG, dH, dI, dJ, gB, bn, gC, bo int32
	var dK, bp, gD, bq, dL, gE, gF, gG, gH, gI, gJ, gK, gL, br, gM, p int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, dM, C, gV, ax, gW, gX, gY, gZ int32
	var dN, dO, D, ab, g0, g1, dP, g2, g3, g4, dQ, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, j, bs, dR, hd, he, dS, ac, dT, ad, dU, dV, hf, E int32
	var hg, hh, hi, dW, ay, dX, dY, bt, hj, hk, hl, hm, az, dZ, hn, bu int32
	var bv, bw, ae, af, aA, d0, d1, d2, ho, d3, hp, hq, bx, hr, hs, ht int32
	var q, d4, d5, aB, hu, d6, hv, hw, hx, d7, d8, ag, ah, d9, ea, hy int32
	var F, hz, hA, hB, eb, aC, ec, ed, by, hC, ee, aD, bz, hD, hE, ai int32
	var aj, ef, eg, hF, G, hG, hH, hI, eh, aE, ei, ej, bA, hJ, ek, hK int32
	var bB, bC, el, em, ak, al, hL, hM, hN, en, hO, hP, aF, hQ, eo, hR int32
	var hS, hT, hU, aG, t, H, am, hV, hW, ep, hX, hY, hZ, eq, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, l, h8, an, r, er, J, es, h9, ia, et int32
	var bD, bE, bF, eu, ib, ic, id, ie, ig, ih, ev, ew, ii, ij, ik, ex int32
	var bG, ey, ez, bH, il, im, s, eA, K, eB, in, io, eC, bI, bJ, bK int32
	var eD, ip, iq, ir, is, it, I, ao, iu, iv, eE, iw, ix, iy, eF, iz int32
	var iA, iB, iC, iD, iE, iF, iG, iH, aH, iI, iJ, iK, eG, iL, iM, L int32
	var iN, iO, y, iP, iQ, iR, iS int32
	var iT, eH, iU, iV, eI, bL, bM int64
	eJ = m.G0
	b = eJ - 144
	m.G0 = b
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	i = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 124
	z = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	eN = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	n = eP & 15
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eQ&64 != 0 {
		goto X
	}
Y:
	if n == 0 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f == e8 {
		goto Z
	}
	ci = 1
	if n == ci {
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e9 == f {
		k = i
		e = ci
		goto b
	}
	if uint32(n) < 3 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if f == fa {
		goto aa
	}
	cj = 3
	if n == cj {
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if fb == f {
		k = i
		e = cj
		goto b
	}
	if uint32(n) < 5 {
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if f == fc {
		goto ab
	}
	ck = 5
	if n == ck {
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if fd == f {
		k = i
		e = ck
		goto b
	}
	if uint32(n) < 7 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if f == fe {
		goto ac
	}
	cl = 7
	if n == cl {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ff == f {
		k = i
		e = cl
		goto b
	}
c:
	cm = i
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = *(*int32)(unsafe.Add(a, uint32(cm)+36))
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f == fg {
		goto ae
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f == fh {
		goto af
	}
	fi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if f == fi {
		goto ag
	}
	fj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if f == fj {
		goto ah
	}
	fk = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f == fk {
		goto ai
	}
	fl = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if f == fl {
		goto aj
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if f == fm {
		goto ak
	}
	fn = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if fn != f {
		cm = o
		goto ad
	}
	k = o
	e = 7
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(cn)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fq
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if fr&8 != 0 {
		goto al
	}
	ft = *(*int32)(unsafe.Add(a, uint32(k+e<<2)+44))
	w = ft
am:
	if l3&255 == w&255 {
		goto s
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cn)))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(fu)+8)))
	if fv&6145 == 0 {
		goto s
	}
	m.StepsLeft = c - 1
	fw = Fn6410(m, l0, l1, l2, w, l3)
	a = m.M
	c = m.StepsLeft
	if fw != 0 {
		goto s
	}
	y = 0
e:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	m.G0 = b + 144
	m.StepsLeft = c
	return y
X:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if bN == 0 {
		goto an
	}
	v = bN
ao:
	eS = *(*int32)(unsafe.Add(a, uint32(v)))
	if f != eS {
		goto ap
	}
	bP = v
aq:
	eU = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aT = eU
ar:
	k = aT & -8
	e = aT & 7
	goto b
x:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= e5 {
		goto as
	}
at:
	goto Y
an:
	m.StepsLeft = c - 1
	eR = Fn5470(m, i, l0)
	a = m.M
	c = m.StepsLeft
	if eR == 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if bO == 0 {
		goto x
	}
	v = bO
	goto ao
au:
	aI = b + 8
	eV = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if eV == 0 {
		goto av
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	bR = 32 - bQ
	if N != 0 {
		goto aw
	}
	bS = 0
ax:
	aJ = N + bS<<2
	bT = f & 7
	if bT != 0 {
		goto ay
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = 192
	if eX&bU == bU {
		goto az
	}
	bV = 20
aA:
	eY = *(*int32)(unsafe.Add(a, uint32(f+bV)))
	aK = eY
y:
	bW = aK * -1640531527
	if uint32(bW) <= 1 {
		goto aB
	}
	ap = bW & -2
aC:
	bX = int32(uint32(ap) >> (uint(bQ) % 32))
	bY = bX << 2
	aL = aJ + bY
	aM = bY + N
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bZ == 0 {
		O = aL
		P = aM
		goto i
	}
	if ap == bZ&-2 {
		goto aD
	}
aE:
	b1 = -1
	b2 = int32(int64(b1<<(uint(bR)%32)) ^ int64(b1))
	b3 = b2 & (bX + 1)
	b4 = b3 << 2
	b5 = aJ + b4
	aN = b4 + N
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b6 == 0 {
		O = b5
		P = aN
		goto i
	}
	aO = 2
	aP = b5
	b7 = b6
	b8 = aN
	b9 = b3
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ap == b7&-2 {
		goto aG
	}
aH:
	cb = (aO + b9) & b2
	cc = cb << 2
	cd = aJ + cc
	aQ = cc + N
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ce != 0 {
		aO = aO + 1
		aP = cd
		b7 = ce
		b8 = aQ
		b9 = cb
		goto aF
	}
	O = cd
	P = aQ
i:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aI))) = O
aI:
	iT = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = iT
	eH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	aR = 0
	cf = base.I32_wrap_i64(eH)
	if cf == aR {
		aS = aR
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(eH)>>32)))))
	if uint32(e1) < 2 {
		aS = aR
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	aS = e2
z:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aS
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aT = e4
	goto ar
ap:
	eT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if eT != f {
		goto au
	}
	bP = v + 8
	goto aq
av:
	*(*int64)(unsafe.Add(a, uint32(aI))) = 0
	goto aI
aw:
	bS = int32(1) << (uint(bR) % 32)
	goto ax
ay:
	if bT != 4 {
		aK = f * -1640531527
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f^4)+8))
	aK = eW
	goto y
az:
	bV = 28
	goto aA
aB:
	ap = -2
	goto aC
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b0&-8+b0&7<<2)+4))
	if eZ == f {
		O = aL
		P = aM
		goto i
	}
	goto aE
aG:
	ca = *(*int32)(unsafe.Add(a, uint32(aP)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ca&-8+ca&7<<2)+4))
	if e0 == f {
		O = aP
		P = b8
		goto i
	}
	goto aH
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aU = l0 + 1104
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aU == e6 {
		goto aJ
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aW = l0 + 1128
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aW == e7 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto at
aJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aV + 3936
	cg = *(*int32)(unsafe.Add(a, uint32(aV)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cg
	*(*int32)(unsafe.Add(a, uint32(cg))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+3940)) = aU
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aX + 3816
	ch = *(*int32)(unsafe.Add(a, uint32(aX)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ch
	*(*int32)(unsafe.Add(a, uint32(ch))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+3820)) = aW
	goto aM
Z:
	k = i
	e = 0
	goto b
aa:
	k = i
	e = 2
	goto b
ab:
	k = i
	e = 4
	goto b
ac:
	k = i
	e = 6
	goto b
ae:
	k = o
	e = 0
	goto b
af:
	k = o
	e = 1
	goto b
ag:
	k = o
	e = 2
	goto b
ah:
	k = o
	e = 3
	goto b
ai:
	k = o
	e = 4
	goto b
aj:
	k = o
	e = 5
	goto b
ak:
	k = o
	e = 6
	goto b
s:
	if w&8 != 0 {
		goto aN
	}
aO:
	co = 255
	if l3&co == w&co {
		goto aP
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aZ = cr & 32
	if aZ == 0 {
		goto aQ
	}
	cu = 0
aR:
	aq = w & 16
	if aZ != 0 {
		goto A
	}
	cv = n - 1
	cw = base.B2i32(Q == cq) & base.B2i32(e == cv)
	a0 = 0
	if base.B2i32(cw|base.B2i32(aq == a0) == a0)|base.B2i32(cu == a0) != 0 {
		goto A
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l1)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	fI = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fI
	if e == 0 {
		goto aS
	}
	cA = e
aT:
	x = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	if aq == 0 {
		goto aU
	}
	cI = b + 92
	cJ = b + 108
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+5))))
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a4
aX:
	U = *(*int32)(unsafe.Add(a, uint32(cJ)))
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V&1 == 0 {
		goto aY
	}
aZ:
	B = U | 4
j:
	if l3&28 != 4 {
		goto a0
	}
	at = B
a1:
	if l3&1 != 0 {
		a6 = at
		goto B
	}
	cR = at | 8192
	if l3&4 != 0 {
		goto a2
	}
	cS = cR
a3:
	if l3&8 == 0 {
		a6 = cS
		goto B
	}
	a6 = cR
B:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a6 | l3<<3&16
	f0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = c - 1
	f1 = Fn5461(m, l0, x, cI, l2, l3&255|f0<<8)
	a = m.M
	c = m.StepsLeft
	cT = f1
a4:
	if cT != 0 {
		goto C
	}
	L = 0
h:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iO
	y = L
	goto e
al:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(k+e<<1)+36)))
	w = fs
	goto am
aN:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fx | 1024
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(uint32(w) >> 8)
	cp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fy = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if cp != fz {
		fA = *(*int32)(unsafe.Add(a, uint32(aY)))
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+8))
		fC = *(*int32)(unsafe.Add(a, uint32(aY)+4))
		m.StepsLeft = c - 1
		fD = Fn5878(m, l0, l1, cp, fB, int32(uint32(fC)>>6)&31)
		a = m.M
		c = m.StepsLeft
		y = fD
		goto e
	}
	y = 1
	goto e
aQ:
	cs = 9
	ct = 127
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	cu = base.B2i32(uint32(int32(uint32(cr)>>(uint(cs)%32))&ct-int32(uint32(fE)>>(uint(cs)%32))&ct) < 5)
	goto aR
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25456072
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iK
	eG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if eG != b+36 {
		goto a5
	}
a6:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iM
	L = 0
	goto h
a7:
	iH = m.G0
	aH = iH - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(aH))) = af
	m.StepsLeft = c - 1
	iI = Fn10873(m, 8584077, aH)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = iI
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aF = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(eo)))
	hS = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = c - 1
	aG = Fn5880(m, l0, hR, int32(uint32(hS)>>6)&31, x, hT, hU, aF)
	a = m.M
	c = m.StepsLeft
	if aG == aF {
		L = aF
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == 0 {
		goto a8
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	an = int32(uint32(h8)>>6) & 31
	if uint32(l) < uint32(an) {
		goto a9
	}
	ih = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(ih-16)))
	if uint32(ev) <= uint32(l-an) {
		goto ba
	}
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	im = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(b+8)))
	*(*int64)(unsafe.Add(a, uint32(im+(l-an)<<3))) = bM
	if uint64(bM) < 18446743571198377984 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bM)&-1048576)))
	if s == 0 {
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(s)+188))
	if eA != t {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if uint32(l) < uint32(K) {
		goto bc
	}
	io = *(*int32)(unsafe.Add(a, uint32(s)+196))
	eC = io + K
	if uint32(eC) < uint32(l) {
		goto t
	}
	bI = l + 1
	bJ = eC
bd:
	if uint32(l) < uint32(K) {
		goto be
	}
	bK = K
bf:
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = bK
	if uint32(bI) < uint32(bJ) {
		goto bg
	}
	eD = bI
bh:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = eD - bK
F:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I == 0 {
		goto k
	}
	ao = I & -1048576
	iu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if iu == 0 {
		goto bi
	}
	iv = *(*int32)(unsafe.Add(a, uint32(I-8)))
	eE = iv & -4
bj:
	iw = *(*int32)(unsafe.Add(a, uint32(eE)))
	ix = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iw)+8))))
	if ix == 0 {
		goto k
	}
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(iy)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto k
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+16)))
	if iz == 1 {
		goto bk
	}
bl:
	iE = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, iE, I, iG)
	a = m.M
	c = m.StepsLeft
k:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(aG))
bm:
	L = 1
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25456072
	hM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hN
	en = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if en != b+36 {
		goto bn
	}
bo:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hP
	goto E
u:
	ae = b + 88
	af = bv
	aA = bw
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(d0) <= uint32(af) {
		goto a7
	}
	d1 = 2
	d2 = aA << (uint(d1) % 32)
	ho = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d3 = ho + af<<(uint(d1)%32)
	hp = *(*int32)(unsafe.Add(a, uint32(d3)))
	hq = *(*int32)(unsafe.Add(a, uint32(d2+hp)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hq
	bx = *(*int32)(unsafe.Add(a, uint32(d3)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if hr&8 != 0 {
		goto bp
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bx+d2)+44))
	q = ht
bq:
	if q&16 != 0 {
		goto br
	}
	ee = b + 92
	aD = int32(uint32(q) >> 8)
	bz = b + 108
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(a1+5))))
	if uint32(aD) < uint32(hD) {
		goto bs
	}
	if uint32(aD) < 16777215 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607612
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dZ = b + 76
	if az != 0 {
		bu = dZ
		bv = az
		bw = X
		goto u
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if uint32(hn) < uint32(X) {
		goto G
	}
	bu = dZ
	bv = az
	bw = X
	goto u
A:
	if aZ == 0 {
		goto bu
	}
	m.StepsLeft = c - 1
	C = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if C == 0 {
		goto bv
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	dN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(gZ))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = gY
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = gW&1999 | 48
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(dO)))
	if D == dN {
		goto l
	}
	ab = D & -1048576
	g0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if g0 == 0 {
		goto bw
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(D-8)))
	dP = g1 & -4
bx:
	g2 = *(*int32)(unsafe.Add(a, uint32(dP)))
	g3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g2)+8))))
	if g3 == 0 {
		goto l
	}
	g4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(g4)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+16)))
	if g5 == 1 {
		goto by
	}
bz:
	ha = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, ha, D, hc)
	a = m.M
	c = m.StepsLeft
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dO))), uint32(C))
	j = e
a:
	if aq != 0 {
		goto bA
	}
	bs = int32(uint32(w) >> 8)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	if bs != 16777215 {
		dS = bs
		goto bB
	}
bC:
	dR = 0
	m.StepsLeft = c - 1
	hd = Fn6995(m, l0, l1, b+8)
	a = m.M
	c = m.StepsLeft
	if hd == dR {
		y = dR
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dS = he
bB:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ad = *(*int32)(unsafe.Add(a, uint32(dT+j<<2)+4))
	if ad&1 == 0 {
		goto bD
	}
bE:
	E = ac | 4
m:
	if l3&28 != 4 {
		goto bF
	}
	ay = E
bG:
	if l3&1 != 0 {
		bt = ay
		goto J
	}
	dX = ay | 8192
	if l3&4 != 0 {
		goto bH
	}
	dY = dX
bI:
	if l3&8 == 0 {
		bt = dY
		goto J
	}
	bt = dX
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt | l3<<3&16
	*(*int32)(unsafe.Add(a, uint32(dT+j<<2)+44)) = l3&255 | dS<<8
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(hk)+8)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = hm
	y = 1
	goto e
aS:
	cx = 0
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if fJ&16 != 0 {
		goto bJ
	}
	cy = cx
	cz = cx
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = cy
	goto aT
bJ:
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	cy = 8
	cz = fK
	goto bK
C:
	if cw != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 48
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+141)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f4 | e
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(au)
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cU)
	iU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = iU
	d = b + 8
	cV = f3 | cv
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d))) = 25456072
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 | cU
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 56
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = 25456052
	cW = 7
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cV & cW
	cX = *(*int32)(unsafe.Add(a, uint32(b)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cY != 0 {
		goto bL
	}
	cZ = au
bM:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cZ
	c0 = cV & -8
	c1 = b + 20
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cY != 0 {
		goto bN
	}
	av = c0
	a9 = c2
bO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if gc == a9 {
		goto bP
	}
	c5 = a9
bQ:
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(gf+c5<<2))) = av
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c7
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gg&16 == 0 {
		ba = c6
		goto v
	}
	gh = *(*int32)(unsafe.Add(a, uint32(av)+36))
	av = gh
	a9 = c7
	goto bO
aU:
	R = int32(uint32(w) >> 8)
	*(*int32)(unsafe.Add(a, uint32(l4))) = R
	cB = b + 92
	a2 = b + 108
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(a1+5))))
	if uint32(R) < uint32(fL) {
		goto bR
	}
	if uint32(R) < 16777215 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607612
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if cH != 0 {
		goto C
	}
	L = 0
	goto h
bR:
	m.StepsLeft = c - 1
	fM = Fn5464(m, l0, x, cB, l2, l3, R, a2)
	a = m.M
	c = m.StepsLeft
	cH = fM
	goto K
bS:
	S = *(*int32)(unsafe.Add(a, uint32(a2)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T&1 == 0 {
		goto bT
	}
bU:
	A = S | 4
n:
	if l3&28 != 4 {
		goto bV
	}
	ar = A
bW:
	if l3&1 != 0 {
		a3 = ar
		goto L
	}
	cF = ar | 8192
	if l3&4 != 0 {
		goto bX
	}
	cG = cF
bY:
	if l3&8 == 0 {
		a3 = cG
		goto L
	}
	a3 = cF
L:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 | l3<<3&16
	m.StepsLeft = c - 1
	fR = Fn5461(m, l0, x, cB, l2, l3&255|R<<8)
	a = m.M
	c = m.StepsLeft
	cH = fR
	goto K
bT:
	cC = T & 6
	if cC != 0 {
		goto bZ
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if fN&2 == 0 {
		A = S
		goto n
	}
	goto bU
bZ:
	if cC != 4 {
		A = S
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(T&-8)+4))
	if base.B2i32(9 < uint32(cD))|base.B2i32(int32(1)<<(uint(cD)%32)&769 == 0) != 0 {
		A = S
		goto n
	}
	A = S | 8
	goto n
bV:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[1])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+1476))
	if T == fQ {
		goto b0
	}
	cE = A | 512
b1:
	ar = cE
	goto bW
b0:
	cE = A
	goto b1
bX:
	cG = ar
	goto bY
b2:
	cM = cL + 1
	if uint32(a4) < uint32(cM) {
		goto b3
	}
	cN = a4
b4:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cN
	if uint32(a5) < 4294966784 {
		goto aX
	}
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	cT = 0
	goto a4
aV:
	fS = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = fS - 1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fT&8 != 0 {
		goto b5
	}
	fV = *(*int32)(unsafe.Add(a, uint32(as+cK<<2)+44))
	a5 = fV
b6:
	cL = int32(uint32(a5) >> 8)
	if cL != 16777215 {
		goto b2
	}
	goto aW
b5:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(as+cK<<1)+36)))
	a5 = fU
	goto b6
b3:
	cN = cM
	goto b4
aY:
	cO = V & 6
	if cO != 0 {
		goto b7
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if fW&2 == 0 {
		B = U
		goto j
	}
	goto aZ
b7:
	if cO != 4 {
		B = U
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(V&-8)+4))
	if base.B2i32(9 < uint32(cP))|base.B2i32(int32(1)<<(uint(cP)%32)&769 == 0) != 0 {
		B = U
		goto j
	}
	B = U | 8
	goto j
a0:
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+1476))
	if V == fZ {
		goto b8
	}
	cQ = B | 512
b9:
	at = cQ
	goto a1
b8:
	cQ = B
	goto b9
a2:
	cS = at
	goto a3
ca:
	gi = *(*int32)(unsafe.Add(a, uint32(d)+64))
	X = gi + 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = X
	bb = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if X != 8 {
		goto cb
	}
	if bb == 0 {
		az = au
		goto I
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c8
	c9 = bb - 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = c9
	bu = b + 76
	bv = c9
	bw = c8
	goto u
bL:
	cZ = cX & cW
	goto bM
v:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ba
	goto ca
M:
	m.StepsLeft = c - 1
	Fn6691(m, 8453581)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	W = c0
	a7 = c2
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if f6 == a7 {
		goto cd
	}
	c3 = a7
ce:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(f9+c3<<2))) = W
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c4 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c4
	if W == cX&-8 {
		ba = a8
		goto v
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ga&16 == 0 {
		ba = a8
		goto v
	}
	gb = *(*int32)(unsafe.Add(a, uint32(W)+36))
	W = gb
	a7 = c4
	goto cc
cd:
	m.StepsLeft = c - 1
	f7 = Fn5473(m, c1)
	a = m.M
	c = m.StepsLeft
	if f7 == 0 {
		goto M
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c3 = f8
	goto ce
bP:
	m.StepsLeft = c - 1
	gd = Fn5473(m, c1)
	a = m.M
	c = m.StepsLeft
	if gd == 0 {
		goto M
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c5 = ge
	goto bQ
cb:
	az = bb
	goto I
bu:
	m.StepsLeft = c - 1
	gj = Fn5890(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if gj == 0 {
		goto cf
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l1)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	h = *(*int32)(unsafe.Add(a, uint32(gl)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gm&64 != 0 {
		goto cg
	}
ch:
	if n == 0 {
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if g == gE {
		goto ci
	}
	if n == 1 {
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g == gF {
		goto cj
	}
	if uint32(n) < 3 {
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g == gG {
		goto ck
	}
	if n == 3 {
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if g == gH {
		goto cl
	}
	if uint32(n) < 5 {
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if g == gI {
		goto cm
	}
	if n == 5 {
		goto d
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if g == gJ {
		goto cn
	}
	if uint32(n) < 7 {
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if g == gK {
		goto co
	}
	if n == 7 {
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if gL == g {
		dM = h
		goto cp
	}
d:
	br = h
cq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if gM&16 == 0 {
		goto cr
	}
	p = *(*int32)(unsafe.Add(a, uint32(br)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if g == gN {
		goto cs
	}
	gO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if g == gO {
		goto ct
	}
	gP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if g == gP {
		goto cu
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if g == gQ {
		goto cv
	}
	gR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if g == gR {
		goto cw
	}
	gS = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if g == gS {
		goto cx
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if g == gT {
		goto cy
	}
	gU = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if gU != g {
		br = p
		goto cq
	}
	dM = p
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	j = 7
	goto a
cf:
	y = 0
	goto e
cg:
	da = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if da == 0 {
		goto cz
	}
	u = da
cA:
	gp = *(*int32)(unsafe.Add(a, uint32(u)))
	if g != gp {
		goto cB
	}
	dc = u
cC:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if dd != 0 {
		bm = dd
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	j = e
	goto a
O:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= gB {
		goto cD
	}
cE:
	goto ch
cz:
	m.StepsLeft = c - 1
	gn = Fn5470(m, h, l0)
	a = m.M
	c = m.StepsLeft
	if gn == 0 {
		goto O
	}
	db = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if db == 0 {
		goto O
	}
	u = db
	goto cA
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	j = e
	goto a
cF:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	goto P
N:
	dF = bm & 7
	dG = bm & -8
	dH = base.B2i32(h != dG) | base.B2i32(uint32(dF) < uint32(n))
	if dH != 0 {
		goto cG
	}
	dI = e
cH:
	if dH != 0 {
		goto cI
	}
	dJ = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	j = dI
	goto a
cK:
	bc = b + 8
	gr = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if gr == 0 {
		goto cL
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+24))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	df = 32 - de
	if Y != 0 {
		goto cM
	}
	dg = 0
cN:
	bd = Y + dg<<2
	dh = g & 7
	if dh != 0 {
		goto cO
	}
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	di = 192
	if gt&di == di {
		goto cP
	}
	dj = 20
cQ:
	gu = *(*int32)(unsafe.Add(a, uint32(g+dj)))
	be = gu
Q:
	dk = be * -1640531527
	if uint32(dk) <= 1 {
		goto cR
	}
	aw = dk & -2
cS:
	dl = int32(uint32(aw) >> (uint(de) % 32))
	dm = dl << 2
	bf = bd + dm
	bg = dm + Y
	dn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dn == 0 {
		Z = bf
		aa = bg
		goto o
	}
	if aw == dn&-2 {
		goto cT
	}
cU:
	dp = -1
	dq = int32(int64(dp<<(uint(df)%32)) ^ int64(dp))
	dr = dq & (dl + 1)
	ds = dr << 2
	dt = bd + ds
	bh = ds + Y
	du = *(*int32)(unsafe.Add(a, uint32(bh)))
	if du == 0 {
		Z = dt
		aa = bh
		goto o
	}
	bi = 2
	bj = dt
	dv = du
	dw = bh
	dx = dr
cV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aw == dv&-2 {
		goto cW
	}
cX:
	dz = (bi + dx) & dq
	dA = dz << 2
	dB = bd + dA
	bk = dA + Y
	dC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dC != 0 {
		bi = bi + 1
		bj = dB
		dv = dC
		dw = bk
		dx = dz
		goto cV
	}
	Z = dB
	aa = bk
o:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
cY:
	iV = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = iV
	eI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	bl = base.I32_wrap_i64(eI)
	if bl == 0 {
		goto cF
	}
	dD = base.I32_wrap_i64(int64(uint64(eI) >> 32))
	gx = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 2 <= uint32(gx) {
		goto cZ
	}
	dE = 0
c0:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dE
	gz = *(*int32)(unsafe.Add(a, uint32(dD)))
	if uint32(gz) < 2 {
		goto P
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = gA
	goto N
cB:
	gq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gq != g {
		goto cK
	}
	dc = u + 8
	goto cC
cL:
	*(*int64)(unsafe.Add(a, uint32(bc))) = 0
	goto cY
cM:
	dg = int32(1) << (uint(df) % 32)
	goto cN
cO:
	if dh != 4 {
		be = g * -1640531527
		goto Q
	}
	gs = *(*int32)(unsafe.Add(a, uint32(g^4)+8))
	be = gs
	goto Q
cP:
	dj = 28
	goto cQ
cR:
	aw = -2
	goto cS
cT:
	do = *(*int32)(unsafe.Add(a, uint32(bf)))
	gv = *(*int32)(unsafe.Add(a, uint32(do&-8+do&7<<2)+4))
	if gv == g {
		Z = bf
		aa = bg
		goto o
	}
	goto cU
cW:
	dy = *(*int32)(unsafe.Add(a, uint32(bj)))
	gw = *(*int32)(unsafe.Add(a, uint32(dy&-8+dy&7<<2)+4))
	if gw == g {
		Z = bj
		aa = dw
		goto o
	}
	goto cX
cZ:
	gy = *(*int32)(unsafe.Add(a, uint32(bl)))
	dE = gy
	goto c0
cG:
	dI = dF
	goto cH
cI:
	dJ = dG
	goto cJ
cD:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bn = l0 + 1104
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bn == gC {
		goto c1
	}
c2:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bp = l0 + 1128
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bp == gD {
		goto c3
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto cE
c1:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bo + 3936
	dK = *(*int32)(unsafe.Add(a, uint32(bo)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dK
	*(*int32)(unsafe.Add(a, uint32(dK))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+3940)) = bn
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bq + 3816
	dL = *(*int32)(unsafe.Add(a, uint32(bq)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dL
	*(*int32)(unsafe.Add(a, uint32(dL))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq)+3820)) = bp
	goto c4
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	j = 0
	goto a
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	j = 1
	goto a
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	j = 2
	goto a
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	j = 3
	goto a
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	j = 4
	goto a
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	j = 5
	goto a
co:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	j = 6
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	j = e
	goto a
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	j = 0
	goto a
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	j = 1
	goto a
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	j = 2
	goto a
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	j = 3
	goto a
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	j = 4
	goto a
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	j = 5
	goto a
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	j = 6
	goto a
bv:
	y = 0
	goto e
bw:
	dP = ab + 32
	goto bx
by:
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+68))
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+172)))
	if g7 != g9 {
		goto l
	}
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16777215
	goto bC
bD:
	dU = ad & 6
	if dU != 0 {
		goto c5
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if hf&2 == 0 {
		E = ac
		goto m
	}
	goto bE
c5:
	if dU != 4 {
		E = ac
		goto m
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad&-8)+4))
	if base.B2i32(9 < uint32(dV))|base.B2i32(int32(1)<<(uint(dV)%32)&769 == 0) != 0 {
		E = ac
		goto m
	}
	E = ac | 8
	goto m
bF:
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[1])))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+1476))
	if ad == hi {
		goto c6
	}
	dW = E | 512
c7:
	ay = dW
	goto bG
c6:
	dW = E
	goto c7
bH:
	dY = ay
	goto bI
R:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bB = hK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bB != 8 {
		ak = bC
		al = bB
		goto S
	}
	if bC == 0 {
		goto c8
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = el
	em = bC - 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = em
	ak = em
	al = el
S:
	if ak != 0 {
		af = ak
		aA = al
		goto H
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(al) <= uint32(hL) {
		af = ak
		aA = al
		goto H
	}
	goto G
bp:
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(bx+aA<<1)+36)))
	q = hs
	goto bq
br:
	d4 = b + 92
	d5 = b + 108
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB != 0 {
		goto c9
	}
	d8 = -256
da:
	ag = *(*int32)(unsafe.Add(a, uint32(d5)))
	ah = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ah&1 == 0 {
		goto db
	}
dc:
	F = ag | 4
p:
	if q&28 != 4 {
		goto dd
	}
	aC = F
de:
	if q&1 != 0 {
		by = aC
		goto T
	}
	ec = aC | 8192
	if q&4 != 0 {
		goto df
	}
	ed = ec
dg:
	if q&8 == 0 {
		by = ed
		goto T
	}
	by = ec
T:
	*(*int32)(unsafe.Add(a, uint32(d5))) = by | q<<3&16
	m.StepsLeft = c - 1
	hC = Fn5461(m, l0, x, d4, ae, d8|q&255)
	a = m.M
	c = m.StepsLeft
	if hC != 0 {
		goto R
	}
	goto D
c9:
	hu = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = hu - 1
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if hv&8 != 0 {
		goto dh
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aB+d6<<2)+44))
	d7 = hx
di:
	d8 = d7 & -256
	goto da
dh:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(aB+d6<<1)+36)))
	d7 = hw
	goto di
db:
	d9 = ah & 6
	if d9 != 0 {
		goto dj
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if hy&2 == 0 {
		F = ag
		goto p
	}
	goto dc
dj:
	if d9 != 4 {
		F = ag
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ah&-8)+4))
	if base.B2i32(9 < uint32(ea))|base.B2i32(int32(1)<<(uint(ea)%32)&769 == 0) != 0 {
		F = ag
		goto p
	}
	F = ag | 8
	goto p
dd:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[1])))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+1476))
	if ah == hB {
		goto dk
	}
	eb = F | 512
dl:
	aC = eb
	goto de
dk:
	eb = F
	goto dl
df:
	ed = aC
	goto dg
U:
	if ek == 0 {
		goto D
	}
	goto R
bs:
	m.StepsLeft = c - 1
	hE = Fn5464(m, l0, x, ee, ae, q, aD, bz)
	a = m.M
	c = m.StepsLeft
	ek = hE
	goto U
bt:
	ai = *(*int32)(unsafe.Add(a, uint32(bz)))
	aj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aj&1 == 0 {
		goto dm
	}
dn:
	G = ai | 4
q:
	if q&28 != 4 {
		goto do
	}
	aE = G
dp:
	if q&1 != 0 {
		bA = aE
		goto V
	}
	ei = aE | 8192
	if q&4 != 0 {
		goto dq
	}
	ej = ei
dr:
	if q&8 == 0 {
		bA = ej
		goto V
	}
	bA = ei
V:
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA | q<<3&16
	m.StepsLeft = c - 1
	hJ = Fn5461(m, l0, x, ee, ae, q&255|aD<<8)
	a = m.M
	c = m.StepsLeft
	ek = hJ
	goto U
dm:
	ef = aj & 6
	if ef != 0 {
		goto ds
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if hF&2 == 0 {
		G = ai
		goto q
	}
	goto dn
ds:
	if ef != 4 {
		G = ai
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aj&-8)+4))
	if base.B2i32(9 < uint32(eg))|base.B2i32(int32(1)<<(uint(eg)%32)&769 == 0) != 0 {
		G = ai
		goto q
	}
	G = ai | 8
	goto q
do:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[1])))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+1476))
	if aj == hI {
		goto dt
	}
	eh = G | 512
du:
	aE = eh
	goto dp
dt:
	eh = G
	goto du
dq:
	ej = aE
	goto dr
c8:
	ak = 0
	al = 8
	goto S
bn:
	m.StepsLeft = c - 1
	Fn1062(m, en)
	a = m.M
	c = m.StepsLeft
	goto bo
a8:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H == 0 {
		goto r
	}
	am = H & -1048576
	hV = *(*int32)(unsafe.Add(a, uint32(am)))
	if hV == 0 {
		goto dv
	}
	hW = *(*int32)(unsafe.Add(a, uint32(H-8)))
	ep = hW & -4
dw:
	hX = *(*int32)(unsafe.Add(a, uint32(ep)))
	hY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hX)+8))))
	if hY == 0 {
		goto r
	}
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(hZ)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		goto r
	}
	eq = *(*int32)(unsafe.Add(a, uint32(am)+32))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+16)))
	if h0 == 1 {
		goto dx
	}
dy:
	h5 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, h5, H, h7)
	a = m.M
	c = m.StepsLeft
r:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(aG))
	goto bm
dv:
	ep = am + 32
	goto dw
dx:
	h1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+68))
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+172)))
	if h2 != h4 {
		goto r
	}
	goto dy
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	bL = *(*int64)(unsafe.Add(a, uint32(b+8)))
	*(*int64)(unsafe.Add(a, uint32(t+l<<3+16))) = bL
	if uint64(bL) < 18446743571198377984 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)&-1048576)))
	if r == 0 {
		goto g
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if er != t {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if uint32(l) < uint32(J) {
		goto dz
	}
	ia = *(*int32)(unsafe.Add(a, uint32(r)+196))
	et = ia + J
	if uint32(et) < uint32(l) {
		goto w
	}
	bD = l + 1
	bE = et
dA:
	if uint32(l) < uint32(J) {
		goto dB
	}
	bF = J
dC:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = bF
	if uint32(bD) < uint32(bE) {
		goto dD
	}
	eu = bD
dE:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = eu - bF
dF:
	goto F
dG:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto dF
w:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if ib != 1 {
		goto g
	}
	ic = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if ic != 0 {
		goto g
	}
	if er != 0 {
		goto dH
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = t
	ie = *(*int32)(unsafe.Add(a, uint32(r)+172))
	ig = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if uint32(ie) < uint32(ig) {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3388(m, r, 21)
	a = m.M
	c = m.StepsLeft
	goto g
dz:
	es = l + 1
	if uint32(es) < uint32(J) {
		goto w
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(r)+196))
	bD = es
	bE = h9 + J
	goto dA
dB:
	bF = l
	goto dC
dD:
	eu = bE
	goto dE
dH:
	m.StepsLeft = c - 1
	id = Fn1126(m, r+160, r+188)
	a = m.M
	c = m.StepsLeft
	if id == 0 {
		goto dG
	}
	goto dI
ba:
	ew = l + 1
	if uint32(ew) <= uint32(an) {
		bH = 0
		goto W
	}
	ii = *(*int32)(unsafe.Add(a, uint32(t)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	ex = ew - an
	if base.B2i32(ik == 25358736)|base.B2i32(7 <= uint32(ex)) == 0 {
		bH = 6
		goto W
	}
	bG = 16
	ey = ex<<3 + bG
	if uint32(ey) <= uint32(bG) {
		goto dJ
	}
	ez = ey
dK:
	bH = int32(uint32(int32(1)<<(uint(0-base.I32_clz(ez-1))%32))>>3) - 2
W:
	m.StepsLeft = c - 1
	il = Fn6987(m, t, l0, ev, bH)
	a = m.M
	c = m.StepsLeft
	if il == 0 {
		L = aF
		goto h
	}
	goto bb
dJ:
	ez = bG
	goto dK
dL:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto F
t:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if ip != 1 {
		goto f
	}
	iq = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if iq != 0 {
		goto f
	}
	if eA != 0 {
		goto dM
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = t
	is = *(*int32)(unsafe.Add(a, uint32(s)+172))
	it = *(*int32)(unsafe.Add(a, uint32(s)+184))
	if uint32(is) < uint32(it) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3388(m, s, 21)
	a = m.M
	c = m.StepsLeft
	goto f
bc:
	eB = l + 1
	if uint32(eB) < uint32(K) {
		goto t
	}
	in = *(*int32)(unsafe.Add(a, uint32(s)+196))
	bI = eB
	bJ = in + K
	goto bd
be:
	bK = l
	goto bf
bg:
	eD = bJ
	goto bh
dM:
	m.StepsLeft = c - 1
	ir = Fn1126(m, s+160, s+188)
	a = m.M
	c = m.StepsLeft
	if ir == 0 {
		goto dL
	}
	goto dN
bi:
	eE = ao + 32
	goto bj
bk:
	iA = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+68))
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC+172)))
	if iB != iD {
		goto k
	}
	goto bl
a5:
	m.StepsLeft = c - 1
	Fn1062(m, eG)
	a = m.M
	c = m.StepsLeft
	goto a6
}
func Fn6509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var ek uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var el, c, em, en, b3, b4, as, eo, at, b5, au, ep, av, b6, eq, o int32
	var er, aw, b7, p, es, ax, b8, e, h, et, ay, b9, az, eu, ev, ew int32
	var aA, ex, ey, D, ez, eA, ca, eB, eC, f, eD, cb, eE, E, cc, eF int32
	var aB, aC, eG, eH, cd, eI, ce, aD, cf, eJ, eK, aE, eL, eM, aF, cg int32
	var aG, eN, eO, eP, eQ, aH, eR, eS, F, eT, eU, ch, eV, ci, eW, cj int32
	var eX, eY, eZ, G, e0, aI, H, e1, e2, e3, ck, cl, aJ, cm, e4, e5 int32
	var cn, co, e6, aK, cp, v, aL, e7, e8, aM, cq, aN, e9, fa, fb, fc int32
	var aO, fd, fe, I, ff, fg, cr, fh, cs, fi, ct, fj, fk, fl, J, fm int32
	var cu, aP, cv, fn, fo, fp, fq, fr, aQ, cw, cx, aR, cy, fs, ft, fu int32
	var fv, aS, fw, aT, cz, aU, fx, aV, cA, fy, w, fz, cB, K, cC, cD int32
	var cE, cF, L, cG, cH, cI, cJ, fA, cK, aW, fB, fC, cL, fD, fE, N int32
	var cM, aX, fF, fG, fH, aY, fI, fJ, O, fK, fL, cN, fM, cO, aZ, a0 int32
	var fN, fO, cP, fP, cQ, a1, cR, fQ, fR, fS, fT, fU, a2, fV, fW, cS int32
	var fX, cT, a3, cU, fY, cV, fZ, f0, P, f1, x, f2, cW, Q, cX, cY int32
	var cZ, c0, R, c1, c2, c3, c4, f3, c5, a4, f4, f5, c6, a5, i, f6 int32
	var S, T, U, V, f7, f8, f9, c7, ga, c8, c9, a6, da, gb, a7, db int32
	var W, X, dc, gc, dd, de, Y, a8, a9, df, gd, dg, dh, di, Z, aa int32
	var dj, ge, gf, gg, gh, ba, gi, dk, dl, dm, gj, bb, gk, bc, dn, bd int32
	var gl, be, do, bf, bg, gm, ab, gn, dp, dq, q, ac, gp, gq, bh, dr int32
	var bi, gr, gs, gt, gu, bj, gv, gw, ad, gx, gy, ds, gz, dt, gA, gB int32
	var gC, gD, ae, gE, gF, du, dv, dw, bk, gG, gH, dx, gI, dy, bl, dz int32
	var gJ, dA, gK, gL, gM, bm, gN, gO, dB, gP, dC, bn, dD, gQ, bo, d int32
	var gR, af, gS, gT, r, bp, gU, gV, gW, gX, dE, gY, k, ag, dF, dG int32
	var gZ, g0, g1, dH, g2, dI, g3, y, g, l, s, dJ, bq, g4, br, dK int32
	var z, dL, ah, bs, ai, bt, bu, dM, dN, g5, dO, dP, dQ, dR, bv, dS int32
	var bw, bx, dT, dU, dV, by, dW, bz, bA, aj, ak, al, bB, dX, dY, dZ int32
	var g6, d0, bC, d1, d2, d3, bD, bE, bF, bG, bH, am, an, d4, d5, d6 int32
	var bI, bJ, bK, bL, bM, ao, ap, d7, d8, d9, bN, bO, bP, bQ, g7, g8 int32
	var g9, ha, ea, eb, hb, hc, hd, he, bR, hf, ec, bS, hg, hh, bT, ed int32
	var hi, bU, ee, hj, A, hk, t, B, aq, hl, bV, hm, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, bW, hw, C, hx, hy, hz, hA, hB, hC, ef, j int32
	var hD, bX, bY, hE, bZ, eg, eh, n, hF, b0, b1, ei, hG, hH, hI, hJ int32
	var hK, ar, hL int32
	var hM, hN, hO, hP, hQ, ej, u, b2, hR int64
	el = m.G0
	c = el - 96
	m.G0 = c
	em = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 56
	en = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = em
	b4 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = en
	if 2 <= b3 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	o = l0 + 1104
	er = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if o == er {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	p = l0 + 1128
	es = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if p == es {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	e = l2 & -4
	h = l2 & 3
	switch h {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = eC
f:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25358512
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eD
	cb = c + 32
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(eE+16)))
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	eF = *(*int32)(unsafe.Add(a, uint32(cc)))
	aB = *(*int32)(unsafe.Add(a, uint32(eF)))
	if aB == 25511584 {
		goto Q
	}
	if aB == 25511608 {
		goto R
	}
	if aB != 25511464 {
		goto w
	}
	switch h - 1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto g
	default:
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+40)))
	if fT&4 != 0 {
		goto j
	}
g:
	fU = *(*int32)(unsafe.Add(a, uint32(E+24)))
	cV = fU
U:
	a5 = cV
	i = 0
x:
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	S = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	T = S - i
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(U) < uint32(T) {
		goto V
	}
	a7 = T
W:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a7
	if uint32(T) <= uint32(i) {
		bR = a7
		goto X
	}
	switch h {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	di = 0
	Z = di
	aa = di
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(dj) <= uint32(Z) {
		bf = Z
		bg = dj
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+40)))
	if gf&4 != 0 {
		goto ab
	}
	ba = 0
ac:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(dk) < uint32(ba) {
		goto ad
	}
	dl = dk
ae:
	hQ = *(*int64)(unsafe.Add(a, uint32(i<<3+e+56+(aa+dl<<3))))
	*(*int64)(unsafe.Add(a, uint32(gi+aa))) = hQ
	dm = Z + 1
	if S-i<<1 != dm {
		Z = dm
		aa = aa + 8
		goto aa
	}
b:
	he = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bR = he
X:
	if bR == 0 {
		goto l
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ec = 0
	m.StepsLeft = b - 1
	bS = Fn1191(m, l0, bR, hf, ec)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bS
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hg
	if bS == ec {
		goto af
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = base.I64_extend_i32_u(bS) | -498216206336
	A = hj + 32
	hk = m.G0
	t = hk - 16
	m.G0 = t
	u = *(*int64)(unsafe.Add(a, uint32(A)))
	if uint64(u) < 18446743571198377984 {
		goto d
	}
	B = base.I32_wrap_i64(u)
	aq = B & -1048576
	hl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if hl != 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	hm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)+8))))
	if hm == 0 {
		goto d
	}
	hn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(hn)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto d
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+16)))
	if ho == 1 {
		goto ag
	}
ah:
	ht = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ht, B, hv)
	a = m.M
	b = m.StepsLeft
d:
	b2 = *(*int64)(unsafe.Add(a, uint32(c+88)))
	*(*int64)(unsafe.Add(a, uint32(A))) = b2
	if uint64(b2) < 18446743571198377984 {
		goto y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b2)&-1048576)))
	if bW == 0 {
		goto y
	}
	if 18446743571198377984 <= uint64(u) {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = A
	m.StepsLeft = b - 1
	Fn1422(m, bW, bW, t+8, 19)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = t + 16
ak:
	hz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25358512
	hB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	ef = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ef != 8 {
		goto al
	}
am:
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hD = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < hD {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bX == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+1100)) = bX
	if bX < 2 {
		goto h
	}
	bY = j + 1104
	hE = *(*int32)(unsafe.Add(a, uint32(j)+1104))
	if bY == hE {
		goto an
	}
ao:
	hR = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(j)+1120)) = hR
	eh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if eh == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hF = *(*int32)(unsafe.Add(a, uint32(n)+1128))
	b0 = n + 1128
	if hF == b0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(n)+1140)) = eh
h:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ
	m.G0 = c + 96
	m.StepsLeft = b
	return
I:
	as = l0 + 1104
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if as == eo {
		goto ar
	}
as:
	hM = *(*int64)(unsafe.Add(a, uint32(l0)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hM
	au = l0 + 1128
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if au == ep {
		goto at
	}
au:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = eq
	goto J
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = at + 3936
	b5 = *(*int32)(unsafe.Add(a, uint32(at)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = b5
	*(*int32)(unsafe.Add(a, uint32(b5))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+3940)) = as
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = av + 3816
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = b6
	*(*int32)(unsafe.Add(a, uint32(b6))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+3820)) = au
	goto au
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aw + 3936
	b7 = *(*int32)(unsafe.Add(a, uint32(aw)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = b7
	*(*int32)(unsafe.Add(a, uint32(b7))) = o
	*(*int32)(unsafe.Add(a, uint32(aw)+3940)) = o
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ax + 3816
	b8 = *(*int32)(unsafe.Add(a, uint32(ax)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = b8
	*(*int32)(unsafe.Add(a, uint32(b8))) = p
	*(*int32)(unsafe.Add(a, uint32(ax)+3820)) = p
	goto N
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+60))
	b9 = ay & 3
	if 2 <= uint32(b9) {
		goto av
	}
	aA = ay & -4
	ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	if ex&1 != 0 {
		goto aw
	}
	D = aA
ax:
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if ez&1 != 0 {
		goto ay
	}
	ca = D
az:
	eB = *(*int32)(unsafe.Add(a, uint32(ca+32)))
	f = eB
	goto f
O:
	et = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = et
	goto f
av:
	if b9 == 3 {
		goto i
	}
	az = ay & -4
	eu = 0
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	if ev&1 == eu {
		f = az
		goto f
	}
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	f = ew & -8
	goto f
aw:
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)))))
	D = ey & -8
	goto ax
ay:
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	ca = eA & -8
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	hK = m.G0
	ar = hK - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(ar))) = q
	m.StepsLeft = b - 1
	hL = Fn10873(m, 8584077, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = hL
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if h == 1 {
		goto aC
	}
	dp = 36
aD:
	if h != 0 {
		goto aE
	}
	dq = 24
aF:
	q = 0
	ac = 16
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch h {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	gB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+40)))
	if gC&4 == 0 {
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ae = gD
n:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(ae+18))))
	if uint32(gE) <= uint32(q) {
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	du = 201326592
	if gF&du != du {
		goto o
	}
	dv = m.G0
	dw = dv + -64
	m.G0 = dw
	bk = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if bk == 0 {
		goto z
	}
	gG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(gI) <= uint32(dx) {
		goto z
	}
	dy = bk + 8
	if dy != 0 {
		goto aJ
	}
	bl = 4
aK:
	if bl != 0 {
		goto aL
	}
	dz = 4
aM:
	gJ = *(*int32)(unsafe.Add(a, uint32(dx<<2+dz)))
	dA = gJ & -8
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+4)))
	if gK == 0 {
		goto aN
	}
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if bm == 0 {
		goto A
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+52))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(gP) <= uint32(dB) {
		goto A
	}
	dC = bm + 8
	if dC != 0 {
		goto aP
	}
	bn = 4
aQ:
	if bn != 0 {
		goto aR
	}
	dD = 4
aS:
	gQ = *(*int32)(unsafe.Add(a, uint32(dB<<2+dD)))
	bo = gQ & -8
	m.StepsLeft = b - 1
	d = Fn5667(m, dv+-56, bo)
	a = m.M
	b = m.StepsLeft
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	if gR == 0 {
		goto aT
	}
aU:
	gV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(gW) <= uint32(gV) {
		goto aV
	}
aW:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dE == gY {
		goto B
	}
	k = dE
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == k&65535 {
		goto aY
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if ag&7 == 0 {
		goto p
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(ag&1 == dF)|base.B2i32(uint32(dG) <= uint32(k)) == dF {
		goto aZ
	}
a0:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(g1+k<<2)))
	if dH&1 != 0 {
		goto a1
	}
	dI = 0
	if base.B2i32(ag&2 == dI)|(base.B2i32(ag&8 == dI)|base.B2i32(uint32(dH) < 4))&base.B2i32(uint32(k) < uint32(dG)) != 0 {
		goto p
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = g3 + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if y&16 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	l = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if g == l {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if y&7 == 0 {
		goto a2
	}
	dK = y & 1
	z = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&2 == 0 {
		goto a3
	}
	dW = y & 8
	bz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if dK != 0 {
		goto a4
	}
	if dW != 0 {
		goto a5
	}
	bL = g
	bM = s + g<<2
	ao = bz
	ap = z
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 3 < uint32(d7) {
		goto a
	}
	if d7&1 != 0 {
		goto a7
	}
	if uint32(bL) < uint32(ah) {
		bN = ao
		bO = ap
		goto C
	}
	d9 = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d9
	bN = d9
	bO = ap
C:
	bP = bL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bP
	if bP != l {
		bL = bP
		bM = bM + 4
		ao = bN
		ap = bO
		goto a6
	}
a:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(g7) <= uint32(bQ) {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bQ != g8 {
		k = bQ
		goto aX
	}
B:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603782
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(E+24)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	switch f2 - 1 {
	case 0:
		goto a8
	case 1, 2, 3, 6:
		goto a9
	case 4, 5:
		c5 = 16777216
		goto ba
	case 7:
		goto bb
	default:
	}
q:
	c5 = 0
ba:
	c6 = c5
bc:
	a5 = x
	i = c6
	goto x
bd:
	f0 = m.G0
	P = f0 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	m.StepsLeft = b - 1
	f1 = Fn10873(m, 8584077, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = f1
	base.Wasm_trap_unreachable()
	for {
	}
be:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fZ&8 != 0 {
		goto m
	}
	goto b
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if aC == 0 {
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(eH)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(eI) <= uint32(cd) {
		goto e
	}
	ce = aC + 8
	if ce != 0 {
		goto bf
	}
	aD = 4
bg:
	if aD != 0 {
		goto bh
	}
	cf = 4
bi:
	eJ = *(*int32)(unsafe.Add(a, uint32(cd<<2+cf)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ&-8)))
	aE = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	switch h {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	}
	cj = 0
	eX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+40)))
	if eY&4 == cj {
		aI = cj
		goto bl
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	G = eZ
r:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(G+18))))
	aI = e0
bl:
	H = aE + aI
	if H == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	e1 = Fn1167(m, cb, H)
	a = m.M
	b = m.StepsLeft
	if e1 == 0 {
		goto bn
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ck = 3
	cl = e2 + e3<<(uint(ck)%32)
	aJ = cl
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aJ))) = -523986010112
	cm = aJ + 8
	if uint32(cm) < uint32(cl+H<<(uint(ck)%32)) {
		aJ = cm
		goto bo
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cn = e4 + H
	co = e5
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cn
	switch h {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	}
	aK = e + 56
D:
	cp = aI << 3
	if cp != 0 {
		goto bs
	}
bt:
	if aE != 0 {
		goto bu
	}
bv:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if fs&4 == 0 {
		goto b
	}
	switch h {
	case 0:
		goto be
	case 1:
		goto bw
	default:
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if fu == 0 {
		goto b
	}
	goto m
bf:
	aD = ce
	goto bg
bh:
	cf = aD
	goto bi
bn:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= fv {
		goto bx
	}
by:
	goto l
bk:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cg = aF & 3
	if 2 <= uint32(cg) {
		goto bz
	}
	aH = aF & -4
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	if eR&1 != 0 {
		goto bA
	}
	F = aH
bB:
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if eT&1 != 0 {
		goto bC
	}
	ch = F
bD:
	eV = *(*int32)(unsafe.Add(a, uint32(ch+32)))
	ci = eV
bE:
	eW = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	G = eW
	goto r
bj:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eM = *(*int32)(unsafe.Add(a, uint32(eL-16)))
	G = eM
	goto r
bz:
	if cg == 3 {
		goto i
	}
	aG = aF & -4
	eN = 0
	eO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if eO&1 == eN {
		ci = aG
		goto bE
	}
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP&-8)+8))
	G = eQ
	goto r
bA:
	eS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	F = eS & -8
	goto bB
bC:
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	ch = eU & -8
	goto bD
bm:
	cn = 0
	co = 8
	goto bp
br:
	aK = e + 72
	goto D
bq:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aK = e6
	goto D
bs:
	base.MemoryCopy(m, co, aK, cp)
	goto bt
bu:
	v = 0
	aL = e + 56
bF:
	ek++
	if ek&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch h {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	ct = 0
	fj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+40)))
	if fk&4 == ct {
		cu = ct
		goto bI
	}
	fl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	J = fl
s:
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(J+18))))
	cu = fm
bI:
	aP = cu + v
	cv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(cv) <= uint32(aP) {
		goto bd
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	switch h {
	case 0:
		goto bJ
	case 1:
		goto bK
	default:
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+40)))
	if fp&4 != 0 {
		goto bL
	}
	aQ = 0
bM:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(cw) < uint32(aQ) {
		goto bN
	}
	cx = cw
bO:
	aR = aL + cx<<3
E:
	hN = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(fn+aP<<3))) = hN
	cy = v + 1
	if aE != cy {
		v = cy
		aL = aL + 8
		goto bF
	}
	goto bv
bH:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cq = aM & 3
	if 2 <= uint32(cq) {
		goto bP
	}
	aO = aM & -4
	fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	if fd&1 != 0 {
		goto bQ
	}
	I = aO
bR:
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if ff&1 != 0 {
		goto bS
	}
	cr = I
bT:
	fh = *(*int32)(unsafe.Add(a, uint32(cr+32)))
	cs = fh
bU:
	fi = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	J = fi
	goto s
bG:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7-16)))
	J = e8
	goto s
bP:
	if cq == 3 {
		goto i
	}
	aN = aM & -4
	e9 = 0
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	if fa&1 == e9 {
		cs = aN
		goto bU
	}
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	fc = *(*int32)(unsafe.Add(a, uint32(fb&-8)+8))
	J = fc
	goto s
bQ:
	fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)))))
	I = fe & -8
	goto bR
bS:
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	cr = fg & -8
	goto bT
bK:
	aR = e + (v^-1)<<3
	goto E
bJ:
	aR = e - -64 + v<<3
	goto E
bL:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(fq+18))))
	aQ = fr
	goto bM
bN:
	cx = aQ
	goto bO
bw:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if ft&16 != 0 {
		goto m
	}
	goto b
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aS = l0 + 1104
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aS == fw {
		goto bV
	}
bW:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aU = l0 + 1128
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aU == fx {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto by
bV:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aT + 3936
	cz = *(*int32)(unsafe.Add(a, uint32(aT)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cz
	*(*int32)(unsafe.Add(a, uint32(cz))) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+3940)) = aS
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aV + 3816
	cA = *(*int32)(unsafe.Add(a, uint32(aV)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cA
	*(*int32)(unsafe.Add(a, uint32(cA))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+3820)) = aU
	goto bY
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if a2 == 0 {
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(fW)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(fX) <= uint32(cS) {
		goto e
	}
	cT = a2 + 8
	if cT != 0 {
		goto bZ
	}
	a3 = 4
b0:
	if a3 != 0 {
		goto b1
	}
	cU = 4
b2:
	fY = *(*int32)(unsafe.Add(a, uint32(cS<<2+cU)))
	cV = fY & -8
	goto U
R:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+8)))
	if fy&2 == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(E+32)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	switch fz - 1 {
	case 0:
		goto b3
	case 1, 2, 3, 6:
		goto b4
	case 4, 5:
		cK = 16777216
		goto b5
	case 7:
		goto b6
	default:
	}
t:
	cK = 0
b5:
	cL = cK
b7:
	a5 = w
	i = cL
	goto x
u:
	fB = *(*int32)(unsafe.Add(a, uint32(aW)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	cL = fC
	goto b7
b3:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+4)))
	if fA != 0 {
		goto t
	}
	aW = cJ
	goto u
b6:
	cF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cF != 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	cB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cB != 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	aW = K
	goto u
ca:
	K = cB
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if uint32(cC) <= 14 {
		goto ce
	}
cf:
	cE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if cE != 0 {
		K = cE
		goto cd
	}
	goto cb
ce:
	cD = int32(1) << (uint(cC) % 32)
	if cD&19871 != 0 {
		goto cc
	}
	if cD&12384 != 0 {
		goto t
	}
	goto cf
cg:
	aW = L
	goto u
b8:
	L = cF
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if uint32(cG) <= 14 {
		goto ci
	}
cj:
	cI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cI != 0 {
		L = cI
		goto ch
	}
	goto b9
ci:
	cH = int32(1) << (uint(cG) % 32)
	if cH&19871 != 0 {
		goto cg
	}
	if cH&12384 != 0 {
		goto t
	}
	goto cj
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if N&2 != 0 {
		goto g
	}
	cM = N & 3
	if 2 <= uint32(cM) {
		goto ck
	}
	aY = N & -4
	fI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	if fI&1 != 0 {
		goto cl
	}
	O = aY
cm:
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if fK&1 != 0 {
		goto cn
	}
	cN = O
co:
	fM = *(*int32)(unsafe.Add(a, uint32(cN+32)))
	cO = fM
cp:
	aZ = cO
cq:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	if a0 != 0 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+40)))
	if fE&4 != 0 {
		goto j
	}
	goto g
ct:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	if cM == 3 {
		goto ct
	}
	aX = N & -4
	fF = 0
	fG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	if fG&1 == fF {
		cO = aX
		goto cp
	}
	fH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	aZ = fH & -8
	goto cq
cl:
	fJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	O = fJ & -8
	goto cm
cn:
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	cN = fL & -8
	goto co
cu:
	if fR == 14 {
		goto g
	}
	goto j
cv:
	cQ = a0 + 8
	if cQ != 0 {
		goto cw
	}
	a1 = 4
cx:
	if a1 != 0 {
		goto cy
	}
	cR = 4
cz:
	fQ = *(*int32)(unsafe.Add(a, uint32(cP<<2+cR)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ&-8)+4)))
	goto cu
cr:
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(fO)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(cP) < uint32(fP) {
		goto cv
	}
	goto cs
cw:
	a1 = cQ
	goto cx
cy:
	cR = a1
	goto cz
bZ:
	a3 = cT
	goto b0
b1:
	cU = a3
	goto b2
v:
	f4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	c6 = f5
	goto bc
a8:
	c4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+4)))
	if f3 != 0 {
		goto q
	}
	a4 = c4
	goto v
bb:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if c0 != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cW != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8600086
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	a4 = Q
	goto v
cC:
	Q = cW
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if uint32(cX) <= 14 {
		goto cG
	}
cH:
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if cZ != 0 {
		Q = cZ
		goto cF
	}
	goto cD
cG:
	cY = int32(1) << (uint(cX) % 32)
	if cY&19871 != 0 {
		goto cE
	}
	if cY&12384 != 0 {
		goto q
	}
	goto cH
cI:
	a4 = R
	goto v
cA:
	R = c0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if uint32(c1) <= 14 {
		goto cK
	}
cL:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if c3 != 0 {
		R = c3
		goto cJ
	}
	goto cB
cK:
	c2 = int32(1) << (uint(c1) % 32)
	if c2&19871 != 0 {
		goto cI
	}
	if c2&12384 != 0 {
		goto q
	}
	goto cL
k:
	gm = m.G0
	ab = gm - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf
	m.StepsLeft = b - 1
	gn = Fn10873(m, 8584077, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = gn
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= gj {
		goto cN
	}
cO:
	goto l
V:
	V = T - U
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(f7-U) < uint32(V) {
		goto cP
	}
	c7 = U
cQ:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c8 = 3
	c9 = ga + c7<<(uint(c8)%32)
	a6 = c9
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(a6))) = -523986010112
	da = a6 + 8
	if uint32(da) < uint32(c9+V<<(uint(c8)%32)) {
		a6 = da
		goto cR
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a7 = gb + V
	goto W
cP:
	m.StepsLeft = b - 1
	f8 = Fn1167(m, cb, V)
	a = m.M
	b = m.StepsLeft
	if f8 == 0 {
		goto cM
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c7 = f9
	goto cQ
Z:
	de = 0
	Y = de
	a8 = e - i<<3 - 8
	a9 = de
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(df) <= uint32(Y) {
		bf = Y
		bg = df
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hP = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(gd+a9))) = hP
	dg = 8
	dh = Y + 1
	if S-i<<1 != dh {
		Y = dh
		a8 = a8 - dg
		a9 = a9 + dg
		goto cS
	}
	goto b
Y:
	db = 0
	W = db
	X = db
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(dc) <= uint32(W) {
		bf = W
		bg = dc
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hO = *(*int64)(unsafe.Add(a, uint32(X+(i<<3+e - -64))))
	*(*int64)(unsafe.Add(a, uint32(gc+X))) = hO
	dd = W + 1
	if S-i<<1 != dd {
		W = dd
		X = X + 8
		goto cT
	}
	goto b
ab:
	gg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(gg+18))))
	ba = gh
	goto ac
ad:
	dl = ba
	goto ae
cN:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bb = l0 + 1104
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bb == gk {
		goto cU
	}
cV:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bd = l0 + 1128
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bd == gl {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto cO
cU:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bc + 3936
	dn = *(*int32)(unsafe.Add(a, uint32(bc)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dn
	*(*int32)(unsafe.Add(a, uint32(dn))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+3940)) = bb
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = be + 3816
	do = *(*int32)(unsafe.Add(a, uint32(be)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = do
	*(*int32)(unsafe.Add(a, uint32(do))) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+3820)) = bd
	goto cX
aC:
	dp = 20
	goto aD
aE:
	dq = dp
	goto aF
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dr = bh & 3
	if 2 <= uint32(dr) {
		goto cY
	}
	bj = bh & -4
	gv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	if gv&1 != 0 {
		goto cZ
	}
	ad = bj
c0:
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if gx&1 != 0 {
		goto c1
	}
	ds = ad
c2:
	gz = *(*int32)(unsafe.Add(a, uint32(ds+32)))
	dt = gz
c3:
	gA = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	ae = gA
	goto n
aH:
	gp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gq = *(*int32)(unsafe.Add(a, uint32(gp-16)))
	ae = gq
	goto n
cY:
	if dr == 3 {
		goto i
	}
	bi = bh & -4
	gr = 0
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	if gs&1 == gr {
		dt = bi
		goto c3
	}
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	gu = *(*int32)(unsafe.Add(a, uint32(gt&-8)+8))
	ae = gu
	goto n
cZ:
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	ad = gw & -8
	goto c0
c1:
	gy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	ds = gy & -8
	goto c2
o:
	q = q + 1
	ac = ac + 8
	goto aG
c4:
	if ea != 0 {
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(eb) <= uint32(q) {
		goto aB
	}
	hb = *(*int32)(unsafe.Add(a, uint32(e+dq)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb+24)))
	ej = *(*int64)(unsafe.Add(a, uint32(hc+ac)))
	if ej&-4294967296 == -506806140928 {
		goto aA
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(hd+ac-16))) = ej
	goto o
z:
	goto e
F:
	m.G0 = dw - -64
	goto c4
aJ:
	bl = dy
	goto aK
aL:
	dz = bl
	goto aM
aN:
	gL = *(*int32)(unsafe.Add(a, uint32(dA)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+8)))
	if gM&1 != 0 {
		ea = 0
		goto F
	}
	goto aO
aY:
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+k<<2)))
	ea = ha & 1
	goto F
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bn = dC
	goto aQ
aR:
	dD = bn
	goto aS
aT:
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(af)+12)))
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(af)+14)))
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = af + 24
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 8589934592
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(bp)
	gU = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(gU)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	m.StepsLeft = b - 1
	Fn2594(m, d)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	gX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = gX
	goto aW
aZ:
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	g0 = gZ + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(g0)
	goto a0
a1:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g2 + 1
	goto p
a2:
	dJ = g
	bq = s + g<<2
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 3 < uint32(g4) {
		goto a
	}
	br = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = br
	if br != l {
		dJ = br
		bq = bq + 4
		goto c5
	}
	goto a
a3:
	if dK != 0 {
		goto c6
	}
	dS = g
	bw = s + g<<2
	bx = z
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 3 < uint32(dT) {
		goto a
	}
	if dT&1 != 0 {
		goto c8
	}
	dV = bx
c9:
	by = dS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = by
	if by != l {
		dS = by
		bw = bw + 4
		bx = dV
		goto c7
	}
	goto a
c6:
	bs = g
	ai = s + g<<2
	bt = z
	bu = dL
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 3 < uint32(dM) {
		goto a
	}
	if uint32(bs) < uint32(ah) {
		goto db
	}
	dO = bu
	dP = dM
dc:
	if dP&1 != 0 {
		goto dd
	}
	dR = bt
de:
	bv = bs + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bv
	if bv != l {
		bs = bv
		ai = ai + 4
		bt = dR
		bu = dO
		goto da
	}
	goto a
db:
	dN = bu + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(dN)
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	dO = dN
	dP = g5
	goto dc
dd:
	dQ = bt + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dQ
	dR = dQ
	goto de
c8:
	dU = bx + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dU
	dV = dU
	goto c9
a4:
	bA = g
	aj = s + g<<2
	ak = bz
	al = z
	bB = dL
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 3 < uint32(dX) {
		goto a
	}
	dY = base.B2i32(uint32(ah) <= uint32(bA))
	if dY == 0 {
		goto dg
	}
	d0 = bB
	bC = dX
dh:
	if bC&1 != 0 {
		goto di
	}
	d2 = 0
	if base.B2i32(dY == d2)&(base.B2i32(dW == d2)|base.B2i32(uint32(bC) < 4)) != 0 {
		bD = ak
		bE = al
		goto G
	}
	d3 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d3
	bD = d3
	bE = al
G:
	bF = bA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bF
	if bF != l {
		bA = bF
		aj = aj + 4
		ak = bD
		al = bE
		bB = d0
		goto df
	}
	goto a
dg:
	dZ = bB + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(dZ)
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	d0 = dZ
	bC = g6
	goto dh
di:
	d1 = al + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d1
	bD = ak
	bE = d1
	goto G
a5:
	bG = g
	bH = s + g<<2
	am = bz
	an = z
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 3 < uint32(d4) {
		goto a
	}
	if d4&1 != 0 {
		goto dk
	}
	if uint32(bG) < uint32(ah) {
		bI = am
		bJ = an
		goto H
	}
	d6 = am + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d6
	bI = d6
	bJ = an
H:
	bK = bG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bK
	if bK != l {
		bG = bK
		bH = bH + 4
		am = bI
		an = bJ
		goto dj
	}
	goto a
dk:
	d5 = an + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d5
	bI = am
	bJ = d5
	goto H
a7:
	d8 = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d8
	bN = ao
	bO = d8
	goto C
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if o == hh {
		goto dl
	}
dm:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if p == hi {
		goto dn
	}
do:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto ak
dl:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bT + 3936
	ed = *(*int32)(unsafe.Add(a, uint32(bT)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ed
	*(*int32)(unsafe.Add(a, uint32(ed))) = o
	*(*int32)(unsafe.Add(a, uint32(bT)+3940)) = o
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bU + 3816
	ee = *(*int32)(unsafe.Add(a, uint32(bU)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ee
	*(*int32)(unsafe.Add(a, uint32(ee))) = p
	*(*int32)(unsafe.Add(a, uint32(bU)+3820)) = p
	goto do
ag:
	hp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+68))
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr+172)))
	if hq != hs {
		goto d
	}
	goto ah
y:
	if uint64(u) < 18446743571198377984 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if hx != 1 {
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if A == hy {
		goto dp
	}
	m.StepsLeft = b - 1
	Fn1413(m, C, t+12)
	a = m.M
	b = m.StepsLeft
	goto c
ai:
	hw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if hw != 0 {
		goto c
	}
	goto aj
dp:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = 0
	goto c
al:
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(j)+1120)) = -523986010112
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+1104)) = bZ + 3936
	eg = *(*int32)(unsafe.Add(a, uint32(bZ)+3940))
	*(*int32)(unsafe.Add(a, uint32(j)+1108)) = eg
	*(*int32)(unsafe.Add(a, uint32(eg))) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+3940)) = bY
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(n)+1140)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+1128)) = b1 + 3816
	ei = *(*int32)(unsafe.Add(a, uint32(b1)+3820))
	*(*int32)(unsafe.Add(a, uint32(n)+1132)) = ei
	*(*int32)(unsafe.Add(a, uint32(ei))) = b0
	*(*int32)(unsafe.Add(a, uint32(b1)+3820)) = b0
	goto aq
}
func Fn7340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cp, b, cq, f, aE, y, cr, cs, aF, aG, aH, z, A, aI, aJ, B int32
	var C, D, E, F, q, aK, aL, G, H, aM, i, ct, aN, cu, cv, I int32
	var cw, aO, aP, J, K, L, N, aQ, O, aR, j, cx, aS, cy, cz, cA int32
	var cB, aT, cC, k, aU, aV, r, aW, P, Q, aX, aY, aZ, a0, cD, a1 int32
	var a2, a3, a4, R, S, T, a5, cE, a6, a7, a8, U, g, a9, V, cF int32
	var cG, ba, bb, bc, W, X, bd, be, Y, Z, aa, ab, ac, s, bf, bg int32
	var ad, ae, bh, l, cH, bi, cI, cJ, bj, bk, cK, cL, bl, af, cM, cN int32
	var cO, bm, cP, cQ, ag, cR, bn, bo, bp, bq, cS, cT, ah, cU, br, bs int32
	var bt, bu, cV, cW, ai, cX, bv, bw, bx, aj, cY, by, bz, bA, bB, cZ int32
	var c0, t, c1, bC, bD, bE, c2, bF, bG, bH, bI, c3, c4, ak, c5, bJ int32
	var bK, bL, u, c6, bM, bN, bO, c7, bP, bQ, bR, bS, c8, c9, n, da int32
	var bT, bU, bV, db, bW, bX, bY, dc, bZ, b0, b1, b2, dd, de, d, df int32
	var dg, b3, b4, al, am, v, b5, b6, b7, an, b8, w, dh, b9, di, ca int32
	var dj, ao, dk, h, cb, cc, ap, aq, cd, ce, ar, as, at, au, av, x int32
	var cf, cg, aw, ax, ch, o, dl, ci, dm, dn, ay, cj, do, ck, cl, az int32
	var aA, aB, aC, cm, aD, cn, p, dp, co, dq, dr, ds, e int32
	var dt, du int64
	cp = m.G0
	b = cp - 16
	m.G0 = b
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+296)))
	if cq == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if f != 0 {
		goto r
	}
	aT = 0
s:
	if aT != 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if cC == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	aU = -2
	aV = l2 * -1640531527
	if uint32(aV) <= 1 {
		goto t
	}
	r = aV & aU
u:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	P = int32(uint32(r) >> (uint(aW) % 32))
	Q = *(*int32)(unsafe.Add(a, uint32(k+P<<2)))
	if Q == 0 {
		goto c
	}
	aX = 32 - aW
	if k != 0 {
		goto v
	}
	aY = 0
w:
	aZ = k + aY<<2
	if r == Q&-2 {
		goto x
	}
y:
	a1 = -1
	a2 = int32(int64(a1<<(uint(aX)%32)) ^ int64(a1))
	a3 = a2 & (P + 1)
	a4 = *(*int32)(unsafe.Add(a, uint32(k+a3<<2)))
	if a4 == 0 {
		goto c
	}
	R = 2
	S = a4
	T = a3
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if r == S&-2 {
		goto A
	}
B:
	a6 = (R + T) & a2
	a7 = *(*int32)(unsafe.Add(a, uint32(k+a6<<2)))
	if a7 != 0 {
		R = R + 1
		S = a7
		T = a6
		goto z
	}
c:
	bj = 1
	if l1 == bj {
		e = bj
		goto b
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if uint32(l2) <= 999999 {
		goto C
	}
	if uint32(l2) <= 99999999 {
		goto D
	}
	ak = base.I32_div_u_s(l2, int32(100000000))
	if uint32(l2) <= 999999999 {
		goto E
	}
	n = 1
	da = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(n)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(da)
	bT = l2 - ak*100000000
	bU = 1000000
	bV = base.I32_div_u_s(bT, bU)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<(uint(n)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(db)
	bW = bT - bV*bU
	bX = 10000
	bY = base.I32_div_u_s(bW, bX)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<(uint(n)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dc)
	bZ = bW - bY*bX
	b0 = 65535
	b1 = 100
	b2 = base.I32_div_u_s(bZ&b0, b1)
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<(uint(n)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(dd)
	de = int32(*(*uint16)(unsafe.Add(a, uint32((bZ-b2*b1)&b0<<(uint(n)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(de)
	d = b + 10
a:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(df)
	dg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(dg) < uint32(b3+14) {
		goto F
	}
	b9 = b3
G:
	di = *(*int32)(unsafe.Add(a, uint32(l4)))
	ca = b9 + di
	dt = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(ca)+6)) = dt
	du = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(ca))) = du
	dj = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ao = dj + 14
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ao
	dk = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	h = d - b
	if uint32(dk) < uint32(ao+h) {
		goto H
	}
	ci = ao
I:
	if h != 0 {
		goto J
	}
K:
	dn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ay = dn + h
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ay
	cj = 1
	do = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(do) < uint32(ay+cj) {
		goto L
	}
	co = ay
M:
	dq = *(*int32)(unsafe.Add(a, uint32(l4)))
	dr = 93
	*(*uint8)(unsafe.Add(a, uint32(co+dq))) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ds + 1
	e = cj
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
N:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606418
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618443
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606418
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618443
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aE = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if uint32(aE) < uint32(y) {
		goto Q
	}
	if uint32(aE-y) < uint32(f) {
		goto P
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(cs) < uint32(aF+f) {
		goto R
	}
	aN = aF
S:
	if f != 0 {
		goto T
	}
U:
	cv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	I = cv + f
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = I
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cw == I {
		goto V
	}
	aS = I
W:
	cy = *(*int32)(unsafe.Add(a, uint32(l4)))
	cz = 46
	*(*uint8)(unsafe.Add(a, uint32(aS+cy))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cA + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+296)))
	aT = base.B2i32(cB == 0)
	goto s
R:
	aG = 1
	if f != aG {
		goto X
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B == 1 {
		G = aG
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if C == 0 {
		goto Y
	}
	if 1073741823 < uint32(C) {
		goto Z
	}
	D = 1
	E = C << (uint(D) % 32)
	F = B
	q = E | base.B2i32(E != D<<(uint(0-base.I32_clz(E-D))%32))
k:
	m.StepsLeft = c - 1
	aK = Fn1064(m, F, q)
	a = m.M
	c = m.StepsLeft
	if aK == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	aL = 1
ab:
	i = aL
d:
	if i == 0 {
		goto ac
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aN = ct
	goto S
j:
	m.StepsLeft = c - 1
	H = Fn1061(m, G)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		goto ad
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aM != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	i = 1
	goto d
X:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	z = aH + f
	if base.B2i32(uint32(z) < uint32(aH))|base.B2i32(1073741823 < uint32(z)) != 0 {
		aL = 0
		goto ab
	}
	A = 1
	aI = A << (uint(0-base.I32_clz(z-A)) % 32)
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aJ != A {
		F = aJ
		q = aI
		goto k
	}
	G = aI
	goto j
Y:
	F = B
	q = 1
	goto k
Z:
	i = 0
	goto d
aa:
	i = 0
	goto d
ad:
	i = 0
	goto d
ae:
	base.MemoryCopy(m, H, int32(1), aM)
	goto af
ac:
	e = 0
	goto b
T:
	cu = *(*int32)(unsafe.Add(a, uint32(l4)))
	base.MemoryCopy(m, cu+aN, y+cr, f)
	goto U
V:
	aO = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aP == 1 {
		goto ag
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if J == 0 {
		goto ah
	}
	if 1073741823 < uint32(J) {
		goto ai
	}
	K = 1
	L = J << (uint(K) % 32)
	N = L | base.B2i32(L != K<<(uint(0-base.I32_clz(L-K))%32))
aj:
	m.StepsLeft = c - 1
	aQ = Fn1064(m, aP, N)
	a = m.M
	c = m.StepsLeft
	if aQ == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l4))) = aQ
	j = 1
e:
	if j == 0 {
		goto al
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aS = cx
	goto W
ag:
	m.StepsLeft = c - 1
	O = Fn1061(m, aO)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		goto am
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aR != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	j = 1
	goto e
ah:
	N = 1
	goto aj
ai:
	j = 0
	goto e
ak:
	j = 0
	goto e
am:
	j = 0
	goto e
an:
	base.MemoryCopy(m, O, int32(1), aR)
	goto ao
al:
	e = 0
	goto b
t:
	r = aU
	goto u
v:
	aY = int32(1) << (uint(aX) % 32)
	goto w
l:
	if uint32(a8) < 2 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if g == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if uint32(a9) < uint32(V) {
		goto O
	}
	if uint32(a9-V) < uint32(g) {
		goto N
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(cG) < uint32(ba+g) {
		goto ap
	}
	bi = ba
aq:
	if g != 0 {
		goto ar
	}
as:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cJ + g
	e = 1
	goto b
x:
	a0 = aZ + P*12
	cD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cD == l2 {
		a8 = Q
		U = a0
		goto l
	}
	goto y
A:
	a5 = aZ + T*12
	cE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cE == l2 {
		a8 = S
		U = a5
		goto l
	}
	goto B
ap:
	bb = 1
	if g != bb {
		goto at
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y == 1 {
		ad = bb
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if Z == 0 {
		goto au
	}
	if 1073741823 < uint32(Z) {
		goto av
	}
	aa = 1
	ab = Z << (uint(aa) % 32)
	ac = Y
	s = ab | base.B2i32(ab != aa<<(uint(0-base.I32_clz(ab-aa))%32))
n:
	m.StepsLeft = c - 1
	bf = Fn1064(m, ac, s)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = bf
	bg = 1
ax:
	l = bg
f:
	if l == 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bi = cH
	goto aq
m:
	m.StepsLeft = c - 1
	ae = Fn1061(m, ad)
	a = m.M
	c = m.StepsLeft
	if ae == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if bh != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l4))) = ae
	l = 1
	goto f
at:
	bc = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	W = bc + g
	if base.B2i32(uint32(W) < uint32(bc))|base.B2i32(1073741823 < uint32(W)) != 0 {
		bg = 0
		goto ax
	}
	X = 1
	bd = X << (uint(0-base.I32_clz(W-X)) % 32)
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if be != X {
		ac = be
		s = bd
		goto n
	}
	ad = bd
	goto m
au:
	ac = Y
	s = 1
	goto n
av:
	l = 0
	goto f
aw:
	l = 0
	goto f
az:
	l = 0
	goto f
aA:
	base.MemoryCopy(m, ae, int32(1), bh)
	goto aB
ay:
	e = 0
	goto b
ar:
	cI = *(*int32)(unsafe.Add(a, uint32(l4)))
	base.MemoryCopy(m, cI+bi, V+cF, g)
	goto as
C:
	if uint32(l2) <= 9999 {
		goto aC
	}
	ag = base.I32_div_u_s(l2, int32(10000))
	if uint32(l2) <= 99999 {
		goto aD
	}
	ah = 1
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(ah)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cU)
	br = l2 - ag*10000
	bs = 65535
	bt = 100
	bu = base.I32_div_u_s(br&bs, bt)
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<(uint(ah)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cV)
	cW = int32(*(*uint16)(unsafe.Add(a, uint32((br-bu*bt)&bs<<(uint(ah)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(cW)
	d = b + 6
	goto a
aC:
	if uint32(l2) <= 99 {
		goto aE
	}
	bl = l2 & 65535
	af = base.I32_div_u_s(bl, int32(100))
	if uint32(l2) <= 999 {
		goto aF
	}
	bm = 1
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(bm)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cP)
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32((l2-af*100)&65535<<(uint(bm)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(cQ)
	d = b + 4
	goto a
aE:
	if !(uint32(l2) <= 9) {
		cL = int32(*(*uint16)(unsafe.Add(a, uint32(l2<<1)+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(cL)
		d = b + 2
		goto a
	}
	cK = l2 | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cK)
	d = b + 1
	goto a
aF:
	cM = af | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cM)
	cN = base.I32_rem_u_s(bl, int32(100))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(cN<<1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cO)
	d = b + 3
	goto a
aD:
	cR = ag | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cR)
	bn = base.I32_rem_u_s(l2, int32(10000))
	bo = 100
	bp = base.I32_div_u_s(bn, bo)
	bq = 1
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(bq)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cS)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32((bn-bp*bo)&65535<<(uint(bq)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cT)
	d = b + 5
	goto a
D:
	ai = base.I32_div_u_s(l2, int32(1000000))
	if !(uint32(l2) <= 9999999) {
		t = 1
		c1 = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(t)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c1)
		bC = l2 - ai*1000000
		bD = 10000
		bE = base.I32_div_u_s(bC, bD)
		c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<(uint(t)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(c2)
		bF = bC - bE*bD
		bG = 65535
		bH = 100
		bI = base.I32_div_u_s(bF&bG, bH)
		c3 = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<(uint(t)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(c3)
		c4 = int32(*(*uint16)(unsafe.Add(a, uint32((bF-bI*bH)&bG<<(uint(t)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(c4)
		d = b + 8
		goto a
	}
	cX = ai + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cX)
	bv = base.I32_rem_u_s(l2, int32(1000000))
	bw = 10000
	bx = base.I32_div_u_s(bv, bw)
	aj = 1
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(aj)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(cY)
	by = bv - bx*bw
	bz = 65535
	bA = 100
	bB = base.I32_div_u_s(by&bz, bA)
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<(uint(aj)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(cZ)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32((by-bB*bA)&bz<<(uint(aj)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(c0)
	d = b + 7
	goto a
E:
	c5 = ak | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c5)
	bJ = base.I32_rem_u_s(l2, int32(100000000))
	bK = 1000000
	bL = base.I32_div_u_s(bJ, bK)
	u = 1
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(c6)
	bM = bJ - bL*bK
	bN = 10000
	bO = base.I32_div_u_s(bM, bN)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(c7)
	bP = bM - bO*bN
	bQ = 65535
	bR = 100
	bS = base.I32_div_u_s(bP&bQ, bR)
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(c8)
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32((bP-bS*bR)&bQ<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(c9)
	d = b + 9
	goto a
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	al = b4 + 14
	if base.B2i32(uint32(al) < uint32(b4))|base.B2i32(1073741823 < uint32(al)) != 0 {
		b7 = 0
		goto o
	}
	am = 1
	v = am << (uint(0-base.I32_clz(al-am)) % 32)
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b5 != am {
		goto aG
	}
	m.StepsLeft = c - 1
	an = Fn1061(m, v)
	a = m.M
	c = m.StepsLeft
	if an == 0 {
		goto aH
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if b8 != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l4))) = an
	w = 1
i:
	if w == 0 {
		e = bk
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	b9 = dh
	goto G
o:
	w = b7
	goto i
aG:
	m.StepsLeft = c - 1
	b6 = Fn1064(m, b5, v)
	a = m.M
	c = m.StepsLeft
	if b6 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4)+8)) = v
		*(*int32)(unsafe.Add(a, uint32(l4))) = b6
		b7 = 1
		goto o
	}
	w = 0
	goto i
aH:
	w = 0
	goto i
aI:
	base.MemoryCopy(m, an, int32(1), b8)
	goto aJ
H:
	cb = 1
	if h != cb {
		goto aK
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ar == 1 {
		aw = cb
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if as == 0 {
		goto aL
	}
	if 1073741823 < uint32(as) {
		goto aM
	}
	at = 1
	au = as << (uint(at) % 32)
	av = ar
	x = au | base.B2i32(au != at<<(uint(0-base.I32_clz(au-at))%32))
q:
	m.StepsLeft = c - 1
	cf = Fn1064(m, av, x)
	a = m.M
	c = m.StepsLeft
	if cf == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l4))) = cf
	cg = 1
aO:
	o = cg
g:
	if o == 0 {
		goto aP
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ci = dl
	goto I
p:
	m.StepsLeft = c - 1
	ax = Fn1061(m, aw)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto aQ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if ch != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l4))) = ax
	o = 1
	goto g
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ap = cc + h
	if base.B2i32(uint32(ap) < uint32(cc))|base.B2i32(1073741823 < uint32(ap)) != 0 {
		cg = 0
		goto aO
	}
	aq = 1
	cd = aq << (uint(0-base.I32_clz(ap-aq)) % 32)
	ce = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ce != aq {
		av = ce
		x = cd
		goto q
	}
	aw = cd
	goto p
aL:
	av = ar
	x = 1
	goto q
aM:
	o = 0
	goto g
aN:
	o = 0
	goto g
aQ:
	o = 0
	goto g
aR:
	base.MemoryCopy(m, ax, int32(1), ch)
	goto aS
aP:
	e = 0
	goto b
J:
	dm = *(*int32)(unsafe.Add(a, uint32(l4)))
	base.MemoryCopy(m, dm+ci, b, h)
	goto K
L:
	ck = 1
	cl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cl == 1 {
		goto aT
	}
	az = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if az == 0 {
		goto aU
	}
	if 1073741823 < uint32(az) {
		goto aV
	}
	aA = 1
	aB = az << (uint(aA) % 32)
	aC = aB | base.B2i32(aB != aA<<(uint(0-base.I32_clz(aB-aA))%32))
aW:
	m.StepsLeft = c - 1
	cm = Fn1064(m, cl, aC)
	a = m.M
	c = m.StepsLeft
	if cm == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l4))) = cm
	p = 1
h:
	if p == 0 {
		goto aY
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	co = dp
	goto M
aT:
	m.StepsLeft = c - 1
	aD = Fn1061(m, ck)
	a = m.M
	c = m.StepsLeft
	if aD == 0 {
		goto aZ
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cn != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD
	p = 1
	goto h
aU:
	aC = 1
	goto aW
aV:
	p = 0
	goto h
aX:
	p = 0
	goto h
aZ:
	p = 0
	goto h
a0:
	base.MemoryCopy(m, aD, int32(1), cn)
	goto a1
aY:
	e = 0
	goto b
}
func Fn7457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, dB, dC, c, dD, bx, C, dE, av, dF, A, dG, by, bz, ad, dH int32
	var aw, bA, dI, P, ae, dJ, ax, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var bB, dT, bC, dU, ay, az, aA, aB, bD, dV, dW, bE, bF, bG, bH, dX int32
	var aC, dY, dZ, bI, af, Q, bJ, R, ag, d0, aD, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, h, bK, D, bL, eb, ec, bM, aE, aF, aG, bN int32
	var ed, ee, ef, eg, eh, bO, bP, bQ, ei, ej, aH, bR, bS, ek, el, e int32
	var em, y, E, en, eo, bT, ah, S, bU, T, ai, ep, aI, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, i, bV, F, bW, eA, eB, bX, aJ, aK int32
	var aL, bY, eC, eD, eE, eF, eG, bZ, eH, eI, b0, aj, U, b1, V, ak int32
	var eJ, aM, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, j, b2, G, b3 int32
	var eU, eV, b4, aN, aO, aP, b5, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, aQ, e6, t, b6, b7, e7, e8, e9, fa, fb, fc, fd, fe, ff, b8 int32
	var fg, aR, fh, fi, b9, ca, cb, fj, al, fk, cc, fl, H, fm, I, q int32
	var am, fn, aS, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, aT, aU, fy int32
	var W, fz, fA, fB, an, fC, f, fD, fE, fF, fG, fH, fI, fJ, fK, cd int32
	var fL, ce, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, u, aV int32
	var cf, fY, d, fZ, cg, ch, f0, ci, aW, f1, aX, cj, aY, f2, aZ, ck int32
	var X, f3, a0, f4, a1, cl, cm, f5, f6, f7, f8, f9, ga, gb, cn, a2 int32
	var gc, co, cp, a3, gd, ao, ge, cq, cr, a4, gf, gg, cs, ct, gh, gi int32
	var gj, J, gk, gl, gm, gn, a5, ap, Y, cu, cv, Z, aq, gp, a6, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, k, cw, K, cx, gA, gB, cy int32
	var a7, a8, a9, cz, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, ba, gS, v, cA, cB, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, bb, cC, hd int32
	var he, cD, hf, hg, hh, w, cE, cF, hi, hj, bc, hk, hl, hm, x, cG int32
	var cH, hn, cI, ho, hp, hq, hr, hs, ht, ar, bd, cJ, o, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, cK, n, cL, r, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, cM, be, hN, hO, bf, hP, cN, hQ, L, hR, N, s int32
	var as, hS, bg, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, bh, bi, h3 int32
	var aa, h4, h5, cO, bj, at, ab, cP, ac, au, h6, bk, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, l, cQ, O, cR, ii, ij, cS, bl, bm, bn int32
	var cT, ik, il, im, in, io, ip, g, cU, iq, ir, cV, is, it, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, iS, iT, cW, cX, p int32
	var cY, cZ, bo, c0, bp, bq, iU, c1, br, c2, bs, iV, iW, c3, c4, bt int64
	var iX, z, B, c5, bu, iY, iZ, i0, i1, i2, c6, bv, i3, i4, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA float64
	bw = l4
	dB = l5
	dC = m.G0
	c = dC - 272
	m.G0 = c
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 148
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l0 | 1
	bx = c + 172
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = dD
	C = c + 156
	m.StepsLeft = b - 1
	dE = Fn7583(m, l0, l2, C)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		goto Q
	}
	aC = 0
R:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25380808
	dY = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	bI = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if bx != bI {
		goto S
	}
T:
	if aC == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = base.I64_extend_i32_u(aC) | -498216206336
	Q = 0
	bJ = af + 16
	cZ = *(*int64)(unsafe.Add(a, uint32(bJ)))
	if uint64(cZ) < 18446743571198377984 {
		goto m
	}
	R = base.I32_wrap_i64(cZ)
	ag = R & -1048576
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if d0 != 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+8))))
	if d1 == 0 {
		goto m
	}
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(R)>>6)&16380-192)))))
	if int32(uint32(d2)>>(uint(int32(uint32(R)>>3))%32))&1 != 0 {
		goto m
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if d3 == 1 {
		goto V
	}
W:
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(R&-4096)+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, d8, R, ea)
	a = m.M
	b = m.StepsLeft
m:
	bo = *(*int64)(unsafe.Add(a, uint32(c+144)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = bo
	if uint64(bo) < 18446743571198377984 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bo)&-1048576)))
	if h == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bK != af {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(Q) < uint32(D) {
		goto X
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bM = ec + D
	if uint32(bM) < uint32(Q) {
		goto v
	}
	aE = 1
	aF = bM
Y:
	if uint32(Q) < uint32(D) {
		goto Z
	}
	aG = D
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aG
	if uint32(aE) < uint32(aF) {
		goto ab
	}
	bN = aE
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bN - aG
ad:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = c0
	*(*uint8)(unsafe.Add(a, uint32(c)+145)) = uint8(dB)
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(bw)
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(bO)
	bP = c + 160
	base.MemoryFill(m, bP, bO, int32(90))
	*(*int64)(unsafe.Add(a, uint32(c)+252)) = c0
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	bq = bp & -4294967296
	if bq != -523986010112 {
		goto ae
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cM != 0 {
		bj = cM
		goto E
	}
	be = 0
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(hO+56)))
	m.StepsLeft = b - 1
	hP = Fn7458(m, bf+936, l0)
	a = m.M
	b = m.StepsLeft
	if hP == be {
		p = be
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bf)+960))
	if cN != 0 {
		bj = cN
		goto E
	}
	m.StepsLeft = b - 1
	hQ = Fn8280(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hQ
	L = bf + 960
	hR = m.G0
	N = hR - 16
	m.G0 = N
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if s == 0 {
		goto n
	}
	as = s & -1048576
	hS = *(*int32)(unsafe.Add(a, uint32(as)))
	if hS != 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(as)+32))
	hT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)+8))))
	if hT == 0 {
		goto n
	}
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(hU)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto n
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if hV == 1 {
		goto af
	}
ag:
	h0 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, h0, s, h2)
	a = m.M
	b = m.StepsLeft
n:
	bh = *(*int32)(unsafe.Add(a, uint32(c+88)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh&-1048576)))
	if bi == 0 {
		goto F
	}
	if s != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	m.StepsLeft = b - 1
	Fn1422(m, bi, bi+32, N+8, 28)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = N + 16
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	if cO == 0 {
		p = be
		goto b
	}
	bj = cO
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = base.I64_extend_i32_u(bj) | -489626271744
	ab = 3
	cP = at + 40
	c6 = *(*int64)(unsafe.Add(a, uint32(cP)))
	if uint64(c6) < 18446743571198377984 {
		goto o
	}
	ac = base.I32_wrap_i64(c6)
	au = ac & -1048576
	h6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if h6 != 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(au)+32))
	h7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	if h7 == 0 {
		goto o
	}
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au+int32(uint32(ac)>>6)&16380-192)))))
	if int32(uint32(h8)>>(uint(int32(uint32(ac)>>3))%32))&1 != 0 {
		goto o
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	if h9 == 1 {
		goto aj
	}
ak:
	ie = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ac&-4096)+4)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ie, ac, ih)
	a = m.M
	b = m.StepsLeft
o:
	bv = *(*int64)(unsafe.Add(a, uint32(c+88)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = bv
	if uint64(bv) < 18446743571198377984 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bv)&-1048576)))
	if l == 0 {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if cQ != at {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(ab) < uint32(O) {
		goto al
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l)+196))
	cS = ij + O
	if uint32(cS) < uint32(ab) {
		goto w
	}
	bl = 4
	bm = cS
am:
	if uint32(ab) < uint32(O) {
		goto an
	}
	bn = O
ao:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = bn
	if uint32(bl) < uint32(bm) {
		goto ap
	}
	cT = bl
aq:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = cT - bn
G:
	ip = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = c + 144
	i3 = int64(*(*int8)(unsafe.Add(a, uint32(g))))
	i4 = int64(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	c7 = *(*int64)(unsafe.Add(a, uint32(g)+4))
	if c7&1095216660480 == 0 {
		goto ar
	}
	c8 = c7 << 32 >> 28
as:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if uint32(cU) < 256 {
		goto at
	}
	c9 = base.I64_extend_i32_u(cU<<7) & 128
au:
	da = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if da&1095216660480 == 0 {
		goto av
	}
	db = da << 32 >> 23
aw:
	dc = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if dc&1095216660480 == 0 {
		goto ax
	}
	dd = dc << 32 >> 20
ay:
	de = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if de&1095216660480 == 0 {
		goto az
	}
	df = de << 32 >> 17
aA:
	dg = *(*int64)(unsafe.Add(a, uint32(g)+40))
	if dg&1095216660480 == 0 {
		goto aB
	}
	dh = dg << 32 >> 15
aC:
	di = *(*int64)(unsafe.Add(a, uint32(g)+48))
	if di&1095216660480 == 0 {
		goto aD
	}
	dj = di << 32 >> 13
aE:
	dk = *(*int64)(unsafe.Add(a, uint32(g)+56))
	if dk&1095216660480 == 0 {
		goto aF
	}
	dl = dk << 32 >> 11
aG:
	dm = *(*int64)(unsafe.Add(a, uint32(g)+64))
	if dm&1095216660480 == 0 {
		goto aH
	}
	dn = dm << 32 >> 8
aI:
	do = *(*int64)(unsafe.Add(a, uint32(g)+72))
	if do&1095216660480 == 0 {
		goto aJ
	}
	dp = do << 32 >> 6
aK:
	dq = *(*int64)(unsafe.Add(a, uint32(g)+80))
	if dq&1095216660480 == 0 {
		goto aL
	}
	dr = dq << 32 >> 4
aM:
	ds = *(*int64)(unsafe.Add(a, uint32(g)+88))
	if ds&1095216660480 == 0 {
		goto aN
	}
	dt = ds << 32 >> 2
aO:
	du = *(*int64)(unsafe.Add(a, uint32(g)+96))
	if du&1095216660480 == 0 {
		goto aP
	}
	dv = du << 32
aQ:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+104)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(g)+105)))
	if ir != 0 {
		goto aR
	}
	cV = 0
aS:
	dw = *(*int64)(unsafe.Add(a, uint32(g)+108))
	if dw&1095216660480 == 0 {
		goto aT
	}
	dx = dw << 36
aU:
	dy = i3 | i4<<2 | c8 | c9 | db | dd | df | dh | dj | dl | dn | dp | dr | dt | dv | base.I64_extend8_s(base.I64_extend_i32_u(cV))<<34 | dx
	dA = base.F64_reinterpret_i64(dy)
	if base.F64_ne(dA, dA) != 0 {
		goto aV
	}
	dz = dy
aW:
	*(*int64)(unsafe.Add(a, uint32(ip+48))) = dz
	p = 1
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return p
Q:
	av = 0
	dF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	A = Fn1181(m, l0, dF, av, av)
	a = m.M
	b = m.StepsLeft
	if A == av {
		goto H
	}
	dG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	by = dG - 16
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(ad) < uint32(bz) {
		goto aX
	}
	bC = by
aY:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ad
	dU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if dU == 0 {
		goto H
	}
	ay = 0
	az = ay
	aA = ay
	aB = ay
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bD-16)))
	dW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dW+az)))
	*(*int64)(unsafe.Add(a, uint32(bD+aA))) = base.I64_extend_i32_u(bE) | -489626271744
	bF = *(*int32)(unsafe.Add(a, uint32(bE&-1048576)))
	if bF != 0 {
		goto a0
	}
a1:
	bH = aB + 1
	dX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bH) < uint32(dX) {
		az = az + 4
		aA = aA + 8
		aB = bH
		goto aZ
	}
H:
	aC = A
	goto R
aX:
	dH = m.G1
	aw = ad << 3
	bA = bz - ad
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int64)(unsafe.Add(a, uint32(dI+aw)))
	if uint64(cY) < 18446743571198377984 {
		goto p
	}
	P = base.I32_wrap_i64(cY)
	ae = P & -1048576
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dJ != 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	if dK == 0 {
		goto p
	}
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(P)>>6)&16380-192)))))
	if int32(uint32(dL)>>(uint(int32(uint32(P)>>3))%32))&1 != 0 {
		goto p
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if dM == 1 {
		goto a3
	}
a4:
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(P&-4096)+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, dQ, P, dS)
	a = m.M
	b = m.StepsLeft
p:
	bB = bA - 1
	if bB != 0 {
		aw = aw + 8
		bA = bB
		goto a2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bC = dT - 16
	goto aY
a3:
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+68))
	dP = *(*int32)(unsafe.Add(a, uint32(dH+172)))
	if dO != dP {
		goto p
	}
	goto a4
a0:
	bG = 1
	m.StepsLeft = b - 1
	Fn1174(m, bF, A, bG, aB+int32(uint32(dV)>>21), bG)
	a = m.M
	b = m.StepsLeft
	goto a1
S:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	p = 0
	goto b
V:
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+68))
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+172)))
	if d5 != d7 {
		goto m
	}
	goto W
a5:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto ad
v:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ed != 1 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if ee != 0 {
		goto f
	}
	if bK != 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = af
	eg = *(*int32)(unsafe.Add(a, uint32(h)+172))
	eh = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(eg) < uint32(eh) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto f
X:
	bL = 1
	if uint32(bL) < uint32(D) {
		goto v
	}
	eb = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aE = bL
	aF = eb + D
	goto Y
Z:
	aG = Q
	goto aa
ab:
	bN = aF
	goto ac
a6:
	m.StepsLeft = b - 1
	ef = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		goto a5
	}
	goto a7
I:
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	p = 0
	goto b
J:
	iM = *(*int32)(unsafe.Add(a, uint32(c)+88))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iT
	p = y
	goto b
a:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+88))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	p = y
	goto b
x:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(c)+132))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	p = y
	goto b
a8:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	p = y
	goto b
a9:
	is = *(*int32)(unsafe.Add(a, uint32(c)+132))
	it = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(is))) = it
	p = 0
	goto b
ae:
	if bq == -498216206336 {
		goto ba
	}
	if bp&-17179869184 == -532575944704 {
		goto bb
	}
	m.StepsLeft = b - 1
	ej = Fn6871(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aH = ej
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aH
	bR = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bS
	if aH == 0 {
		cW = bR
		cX = bS
		goto I
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
	iU = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = iU
	e = c + 140
	m.StepsLeft = b - 1
	em = Fn7685(m, l0, e, el+1032, c+56, 540, c+72)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto a9
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	E = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = E
	en = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = en
	m.StepsLeft = b - 1
	eo = Fn7687(m, l0, e, y, c+128)
	a = m.M
	b = m.StepsLeft
	if eo == y {
		goto a8
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if bT != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = E
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bZ
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eH
	m.StepsLeft = b - 1
	eI = Fn7687(m, l0, e, 6, c+116)
	a = m.M
	b = m.StepsLeft
	if eI == bZ {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if b0 != 0 {
		goto bf
	}
bg:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	e3 = Fn7701(m, l0, e, e2+792, c+156)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		goto x
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	aQ = c + 148
	e6 = m.G0
	t = e6 - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 25523704
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 4
	iV = *(*int64)(unsafe.Add(a, uint32(t)+20))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = iV
	m.StepsLeft = b - 1
	b6 = Fn7685(m, l0, e, e5+796, t+8, 540, t+28)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if uint32(b7) <= 3 {
		goto bh
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if e7 == 0 {
		goto y
	}
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+4)) = uint8(e8)
y:
	m.G0 = t + 32
	if b6 == 0 {
		goto x
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+157)))
	if e9 == 0 {
		goto K
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if fa == 0 {
		goto K
	}
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(fb)
K:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 88
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+1800))
	b8 = c + 96
	m.StepsLeft = b - 1
	fg = Fn2284(m, l0, e, e, ff, b8)
	a = m.M
	b = m.StepsLeft
	if fg == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l6)))
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	c4 = c3 & -4294967296
	if c4 == -523986010112 {
		goto bi
	}
	if aR != 0 {
		goto bj
	}
	if c4 == -489626271744 {
		goto bk
	}
	fC = m.G0
	f = fC - 16
	m.G0 = f
	bt = *(*int64)(unsafe.Add(a, uint32(b8)))
	if bt&-4294967296 == -498216206336 {
		goto bl
	}
	z = bt
bm:
	B = z & -4294967296
	if B != -541165879296 {
		goto bn
	}
	m.StepsLeft = b - 1
	fH = Fn1778(m, l0, base.I32_wrap_i64(z), 0)
	a = m.M
	b = m.StepsLeft
	u = fH
e:
	m.G0 = f + 16
	aV = u
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aV
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cf
	if aV == 0 {
		goto bp
	}
	fY = m.G0
	d = fY - 48
	m.G0 = d
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25542424
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fZ
	cg = c + 80
	ch = d + 40
	m.StepsLeft = b - 1
	f0 = Fn8263(m, l0, cg, ch)
	a = m.M
	b = m.StepsLeft
	if f0 == 0 {
		goto bq
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if f4 != 0 {
		goto br
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gc = 58
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(gc)
	if 0 <= a2 {
		goto bs
	}
	co = 45
bt:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(co)
	cp = a2 >> 31
	a3 = a2 ^ cp - cp
	gd = base.I32_div_u_s(a3, int32(600))
	ao = 48
	ge = gd + ao
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ge)
	cq = 60
	cr = base.I32_div_u_s(a3, cq)
	a4 = 10
	gf = base.I32_rem_u_s(cr, a4)
	gg = gf | ao
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(gg)
	cs = a3 - cr*cq
	ct = base.I32_div_u_s(cs&255, a4)
	gh = ct | ao
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(gh)
	gi = cs - ct*a4 | ao
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(gi)
	m.StepsLeft = b - 1
	gj = Fn5977(m, l0, d+16, 6, 0)
	a = m.M
	b = m.StepsLeft
	J = gj
u:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	m.G0 = d + 48
	gm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	if J == 0 {
		goto a
	}
	a5 = J
L:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(a5) | -489626271744
	Y = 3
	cu = c + 72
	cv = ap + 40
	c5 = *(*int64)(unsafe.Add(a, uint32(cv)))
	if uint64(c5) < 18446743571198377984 {
		goto q
	}
	Z = base.I32_wrap_i64(c5)
	aq = Z & -1048576
	gp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gp != 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	gq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)+8))))
	if gq == 0 {
		goto q
	}
	gr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq+int32(uint32(Z)>>6)&16380-192)))))
	if int32(uint32(gr)>>(uint(int32(uint32(Z)>>3))%32))&1 != 0 {
		goto q
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if gs == 1 {
		goto bu
	}
bv:
	gx = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(Z&-4096)+4)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, gx, Z, gz)
	a = m.M
	b = m.StepsLeft
q:
	bu = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = bu
	if uint64(bu) < 18446743571198377984 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bu)&-1048576)))
	if k == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if cw != ap {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(Y) < uint32(K) {
		goto bw
	}
	gB = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cy = gB + K
	if uint32(cy) < uint32(Y) {
		goto z
	}
	a7 = 4
	a8 = cy
bx:
	if uint32(Y) < uint32(K) {
		goto by
	}
	a9 = K
bz:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = a9
	if uint32(a7) < uint32(a8) {
		goto bA
	}
	cz = a7
bB:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = cz - a9
bC:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	gJ = Fn10929(m, l0, e, gI+2028, 25523736, c+176, 2, 12, 3)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	gM = Fn10929(m, l0, e, gL+488, 25523772, c+184, 2, 12, 3)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	gP = Fn10929(m, l0, e, gO+2080, 25523808, c+192, 1, 8, 2)
	a = m.M
	b = m.StepsLeft
	if gP == 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[1])))
	ba = c + 200
	gS = m.G0
	v = gS - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 25523852
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 5
	iY = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = iY
	m.StepsLeft = b - 1
	cA = Fn7685(m, l0, e, gR+1188, v+8, 540, v+28)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(cB) <= 4 {
		goto bD
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if gT == 0 {
		goto A
	}
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(ba)+4)) = uint8(gU)
A:
	m.G0 = v + 32
	if cA == 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	gX = Fn10929(m, l0, e, gW+284, 25523892, c+208, 1, 8, 2)
	a = m.M
	b = m.StepsLeft
	if gX == 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	g0 = Fn10929(m, l0, e, gZ+288, 25523916, c+216, 2, 12, 3)
	a = m.M
	b = m.StepsLeft
	if g0 == 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	g3 = Fn10929(m, l0, e, g2+788, 25523952, c+224, 1, 8, 2)
	a = m.M
	b = m.StepsLeft
	if g3 == 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	g6 = Fn10929(m, l0, e, g5+1160, 25523976, c+232, 1, 8, 2)
	a = m.M
	b = m.StepsLeft
	if g6 == 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	g9 = Fn10929(m, l0, e, g8+1616, 25524000, c+240, 1, 8, 2)
	a = m.M
	b = m.StepsLeft
	if g9 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	hc = Fn7683(m, l0, e, hb+624, 1, 3, cu)
	a = m.M
	b = m.StepsLeft
	if hc == 0 {
		goto J
	}
	bb = c + 252
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+249)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if hd != 0 {
		goto bE
	}
	if cC == 0 {
		goto M
	}
	cD = 0
bF:
	*(*uint8)(unsafe.Add(a, uint32(c)+249)) = uint8(cD)
M:
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[1])))
	hh = m.G0
	w = hh - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 25524048
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 6
	i0 = *(*int64)(unsafe.Add(a, uint32(w)+20))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = i0
	m.StepsLeft = b - 1
	cE = Fn7685(m, l0, e, hg+1804, w+8, 540, w+28)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if uint32(cF) <= 5 {
		goto bG
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if hi == 0 {
		goto B
	}
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(bb)+4)) = uint8(hj)
B:
	m.G0 = w + 32
	if cE == 0 {
		goto J
	}
	bc = 0
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[1])))
	hm = m.G0
	x = hm - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 25524104
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 2
	i2 = *(*int64)(unsafe.Add(a, uint32(x)+20))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = i2
	m.StepsLeft = b - 1
	cG = Fn7685(m, l0, e, hl+604, x+8, 540, x+28)
	a = m.M
	b = m.StepsLeft
	if cG != 0 {
		goto bH
	}
bI:
	m.G0 = x + 32
	if cG == 0 {
		r = bc
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	hq = Fn10929(m, l0, e, hp+280, 25524120, bP, 3, 16, 4)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		r = bc
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	ht = Fn10929(m, l0, e, hs+1796, 25524168, c+168, 3, 16, 4)
	a = m.M
	b = m.StepsLeft
	if ht == 0 {
		r = bc
		goto d
	}
	ar = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	if bd|cJ == 0 {
		r = ar
		goto d
	}
	o = c + 144
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+36)))
	if hu != 0 {
		n = 8399200
		goto c
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+44)))
	if hv != 0 {
		n = 8536996
		goto c
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	if hw != 0 {
		n = 8464644
		goto c
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+60)))
	if hx != 0 {
		n = 8488334
		goto c
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+68)))
	if hy != 0 {
		n = 8399302
		goto c
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+76)))
	if hz != 0 {
		n = 8521915
		goto c
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+84)))
	if hA != 0 {
		n = 8452592
		goto c
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+92)))
	if hB != 0 {
		n = 8502130
		goto c
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+100)))
	if hC != 0 {
		n = 8522771
		goto c
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+105)))
	if hD != 0 {
		n = 8434066
		goto c
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+112)))
	if hE != 0 {
		goto bJ
	}
	cK = 0
bK:
	n = cK
c:
	if n != 0 {
		goto bL
	}
	switch bw - 1 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
		r = ar
	}
d:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(c)+132))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	if r != 0 {
		goto G
	}
	p = y
	goto b
ba:
	aH = base.I32_wrap_i64(bp)
	goto bc
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8428180
	if bq == -532575944704 {
		goto bO
	}
	bQ = 8529440
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bQ
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cW = l0 + 12
	cX = ei
	goto I
bO:
	bQ = 8480040
	goto bP
bd:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = base.I64_extend_i32_u(bT) | -489626271744
	S = 2
	bU = ah + 32
	c1 = *(*int64)(unsafe.Add(a, uint32(bU)))
	if uint64(c1) < 18446743571198377984 {
		goto r
	}
	T = base.I32_wrap_i64(c1)
	ai = T & -1048576
	ep = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ep != 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)+8))))
	if eq == 0 {
		goto r
	}
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai+int32(uint32(T)>>6)&16380-192)))))
	if int32(uint32(er)>>(uint(int32(uint32(T)>>3))%32))&1 != 0 {
		goto r
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if es == 1 {
		goto bQ
	}
bR:
	ex = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(T&-4096)+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, ex, T, ez)
	a = m.M
	b = m.StepsLeft
r:
	br = *(*int64)(unsafe.Add(a, uint32(c+88)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = br
	if uint64(br) < 18446743571198377984 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(br)&-1048576)))
	if i == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if bV != ah {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(S) < uint32(F) {
		goto bS
	}
	eB = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bX = eB + F
	if uint32(bX) < uint32(S) {
		goto C
	}
	aJ = 3
	aK = bX
bT:
	if uint32(S) < uint32(F) {
		goto bU
	}
	aL = F
bV:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aL
	if uint32(aJ) < uint32(aK) {
		goto bW
	}
	bY = aJ
bX:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = bY - aL
bY:
	goto be
bQ:
	et = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+68))
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev+172)))
	if eu != ew {
		goto r
	}
	goto bR
bZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto bY
C:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if eC != 1 {
		goto j
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if eD != 0 {
		goto j
	}
	if bV != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = ah
	eF = *(*int32)(unsafe.Add(a, uint32(i)+172))
	eG = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(eF) < uint32(eG) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto j
bS:
	bW = 3
	if uint32(bW) < uint32(F) {
		goto C
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aJ = bW
	aK = eA + F
	goto bT
bU:
	aL = S
	goto bV
bW:
	bY = aK
	goto bX
b0:
	m.StepsLeft = b - 1
	eE = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if eE == 0 {
		goto bZ
	}
	goto b1
bf:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = base.I64_extend_i32_u(b0) | -489626271744
	U = 1
	b1 = aj + 24
	c2 = *(*int64)(unsafe.Add(a, uint32(b1)))
	if uint64(c2) < 18446743571198377984 {
		goto s
	}
	V = base.I32_wrap_i64(c2)
	ak = V & -1048576
	eJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if eJ != 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	eK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)+8))))
	if eK == 0 {
		goto s
	}
	eL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(V)>>6)&16380-192)))))
	if int32(uint32(eL)>>(uint(int32(uint32(V)>>3))%32))&1 != 0 {
		goto s
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	if eM == 1 {
		goto b2
	}
b3:
	eR = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, eR, V, eT)
	a = m.M
	b = m.StepsLeft
s:
	bs = *(*int64)(unsafe.Add(a, uint32(c+88)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = bs
	if uint64(bs) < 18446743571198377984 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bs)&-1048576)))
	if j == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if b2 != aj {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(U) < uint32(G) {
		goto b4
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)+196))
	b4 = eV + G
	if uint32(b4) < uint32(U) {
		goto D
	}
	aN = 2
	aO = b4
b5:
	if uint32(U) < uint32(G) {
		goto b6
	}
	aP = G
b7:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = aP
	if uint32(aN) < uint32(aO) {
		goto b8
	}
	b5 = aN
b9:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = b5 - aP
ca:
	goto bg
b2:
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+68))
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+172)))
	if eO != eQ {
		goto s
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
k:
	goto ca
D:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if eW != 1 {
		goto k
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	if eX != 0 {
		goto k
	}
	if b2 != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = aj
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+172))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(eZ) < uint32(e0) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto k
b4:
	b3 = 2
	if uint32(b3) < uint32(G) {
		goto D
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aN = b3
	aO = eU + G
	goto b5
b6:
	aP = U
	goto b7
b8:
	b5 = aO
	goto b9
cc:
	m.StepsLeft = b - 1
	eY = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if eY == 0 {
		goto cb
	}
	goto cd
bh:
	iW = int64(*(*uint32)(unsafe.Add(a, uint32(b7<<2)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = iW | 4294967296
	goto y
bi:
	if aR != 0 {
		a5 = aR
		goto L
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	b9 = *(*int32)(unsafe.Add(a, uint32(fi+56)))
	ca = b9 + 936
	cb = 0
	fj = m.G0
	al = fj - 16
	m.G0 = al
	m.StepsLeft = b - 1
	fk = Fn7458(m, ca, l0)
	a = m.M
	b = m.StepsLeft
	if fk == cb {
		an = cb
		goto N
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	if cc != 0 {
		an = cc
		goto N
	}
	m.StepsLeft = b - 1
	fl = Fn8280(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fl
	H = b9 + 960
	fm = m.G0
	I = fm - 16
	m.G0 = I
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	if q == 0 {
		goto t
	}
	am = q & -1048576
	fn = *(*int32)(unsafe.Add(a, uint32(am)))
	if fn != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(am)+32))
	fo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS)+8))))
	if fo == 0 {
		goto t
	}
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(fp)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto t
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	if fq == 1 {
		goto ce
	}
cf:
	fv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, fv, q, fx)
	a = m.M
	b = m.StepsLeft
t:
	aT = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aT
	if aT == 0 {
		goto O
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT&-1048576)))
	if aU == 0 {
		goto O
	}
	if q != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	m.StepsLeft = b - 1
	Fn1422(m, aU, aU+32, I+8, 28)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = I + 16
	fB = *(*int32)(unsafe.Add(a, uint32(H)))
	an = fB
N:
	m.G0 = al + 16
	if an != 0 {
		a5 = an
		goto L
	}
	goto a
ce:
	fr = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+68))
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft+172)))
	if fs != fu {
		goto t
	}
	goto cf
O:
	if q == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if W == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+273)))
	if fz != 1 {
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(W)+60))
	if H == fA {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn1413(m, W+32, I+12)
	a = m.M
	b = m.StepsLeft
	goto l
cg:
	fy = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if fy != 0 {
		goto l
	}
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(W)+60)) = 0
	goto l
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8494314
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8509552
	m.StepsLeft = b - 1
	Fn11038(m, l0, 541, c+48, 1)
	a = m.M
	b = m.StepsLeft
	goto a
bk:
	aV = base.I32_wrap_i64(c3)
	goto bo
cj:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+1300))
	u = fX
	goto e
ck:
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	fU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	u = 0
	goto e
bl:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fD
	m.StepsLeft = b - 1
	fE = Fn6869(m, l0, 3, f+8)
	a = m.M
	b = m.StepsLeft
	if fE == 0 {
		goto ck
	}
	iX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	fG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	z = iX
	goto bm
cl:
	if uint64(z) <= 18446743528248705023 {
		goto cm
	}
	if B <= -493921239041 {
		goto cn
	}
	if B != -493921239040 {
		goto co
	}
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(z)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 32
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fM
	m.StepsLeft = b - 1
	fN = Fn5390(m, l0, f+8, 10)
	a = m.M
	b = m.StepsLeft
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	fP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	u = fN
	goto e
bn:
	if B != -489626271744 {
		goto cl
	}
	u = base.I32_wrap_i64(z)
	goto e
cm:
	m.StepsLeft = b - 1
	fI = Fn1790(m, l0, base.F64_reinterpret_i64(z), 10)
	a = m.M
	b = m.StepsLeft
	u = fI
	goto e
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+2112))
	u = fS
	goto e
cn:
	if B == -532575944704 {
		goto cj
	}
	if B != -515396075520 {
		goto P
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	if base.I32_wrap_i64(z) != 0 {
		goto cp
	}
	cd = 544
cq:
	fL = *(*int32)(unsafe.Add(a, uint32(fK+cd)))
	u = fL
	goto e
cp:
	cd = 1876
	goto cq
co:
	if B != -485331304448 {
		goto P
	}
	ce = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ce)
	a = m.M
	b = m.StepsLeft
	u = ce
	goto e
bp:
	*(*int32)(unsafe.Add(a, uint32(E))) = cf
	goto a
bq:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(ci < 2)|base.B2i32(ci == 3) != 0 {
		J = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aW = l0 + 1104
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aW == f1 {
		goto cr
	}
cs:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aY = l0 + 1128
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aY == f2 {
		goto ct
	}
cu:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = X
	f3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = b - 1
	a0 = Fn5450(m, l0, f3, X)
	a = m.M
	b = m.StepsLeft
	if a0 == X {
		J = X
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 733, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	J = X
	goto u
cr:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aX + 3936
	cj = *(*int32)(unsafe.Add(a, uint32(aX)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cj
	*(*int32)(unsafe.Add(a, uint32(cj))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+3940)) = aW
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aZ + 3816
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ck
	*(*int32)(unsafe.Add(a, uint32(ck))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+3820)) = aY
	goto cu
br:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a1
	cl = 24
	cm = l0 + cl
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cm
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 16
	m.StepsLeft = b - 1
	f6 = Fn8287(m, l0, ch, d+cl, d+12)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f8))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	if f6 != 0 {
		goto cv
	}
	cn = a1
cw:
	J = cn
	goto u
cv:
	cn = f7
	goto cw
bs:
	co = 43
	goto bt
bu:
	gt = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+68))
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv+172)))
	if gu != gw {
		goto q
	}
	goto bv
cx:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto bC
z:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if gC != 1 {
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ap&-1048576)))
	if gD != 0 {
		goto i
	}
	if cw != 0 {
		goto cy
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = ap
	gF = *(*int32)(unsafe.Add(a, uint32(k)+172))
	gG = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(gF) < uint32(gG) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto i
bw:
	cx = 4
	if uint32(cx) < uint32(K) {
		goto z
	}
	gA = *(*int32)(unsafe.Add(a, uint32(k)+196))
	a7 = cx
	a8 = gA + K
	goto bx
by:
	a9 = Y
	goto bz
bA:
	cz = a8
	goto bB
cy:
	m.StepsLeft = b - 1
	gE = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		goto cx
	}
	goto cz
bD:
	iZ = int64(*(*uint32)(unsafe.Add(a, uint32(cB<<2)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(ba))) = iZ | 4294967296
	goto A
bE:
	he = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(he)
	if cC != 0 {
		goto M
	}
	cD = 1
	goto bF
bG:
	i1 = int64(*(*uint32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(bb))) = i1 | 4294967296
	goto B
bH:
	cH = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if uint32(cH) <= 1 {
		goto cA
	}
	cI = 1
cB:
	*(*int32)(unsafe.Add(a, uint32(c+264))) = cI
	goto bI
cA:
	hn = *(*int32)(unsafe.Add(a, uint32(cH<<2)+uint32(_consts[40])))
	cI = hn
	goto cB
bJ:
	cK = 8512009
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	if bd != 0 {
		goto cC
	}
	cL = 8512270
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cL
	m.StepsLeft = b - 1
	Fn11038(m, l0, 541, c+32, 1)
	a = m.M
	b = m.StepsLeft
	r = 0
	goto d
cC:
	cL = 8512260
	goto cD
bN:
	if bd == 0 {
		r = ar
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8510748
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8512260
	m.StepsLeft = b - 1
	Fn11038(m, l0, 542, c+16, 1)
	a = m.M
	b = m.StepsLeft
	r = 0
	goto d
bM:
	if cJ == 0 {
		r = ar
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8503492
	*(*int32)(unsafe.Add(a, uint32(c))) = 8512270
	m.StepsLeft = b - 1
	Fn11038(m, l0, 542, c, 1)
	a = m.M
	b = m.StepsLeft
	r = 0
	goto d
af:
	hW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+68))
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY+172)))
	if hX != hZ {
		goto n
	}
	goto ag
F:
	if s == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if aa == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = L
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+273)))
	if h4 != 1 {
		goto g
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	if L == h5 {
		goto cE
	}
	m.StepsLeft = b - 1
	Fn1413(m, aa+32, N+12)
	a = m.M
	b = m.StepsLeft
	goto g
ah:
	h3 = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if h3 != 0 {
		goto g
	}
	goto ai
cE:
	*(*int32)(unsafe.Add(a, uint32(aa)+60)) = 0
	goto g
aj:
	ia = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+68))
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic+172)))
	if ib != id {
		goto o
	}
	goto ak
cF:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto G
w:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if ik != 1 {
		goto h
	}
	il = *(*int32)(unsafe.Add(a, uint32(at&-1048576)))
	if il != 0 {
		goto h
	}
	if cQ != 0 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = at
	in = *(*int32)(unsafe.Add(a, uint32(l)+172))
	io = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(in) < uint32(io) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto h
al:
	cR = 4
	if uint32(cR) < uint32(O) {
		goto w
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l)+196))
	bl = cR
	bm = ii + O
	goto am
an:
	bn = ab
	goto ao
ap:
	cT = bm
	goto aq
cG:
	m.StepsLeft = b - 1
	im = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if im == 0 {
		goto cF
	}
	goto cH
ar:
	c8 = 64
	goto as
at:
	c9 = 256
	goto au
av:
	db = 2048
	goto aw
ax:
	dd = 16384
	goto ay
az:
	df = 98304
	goto aA
aB:
	dh = 393216
	goto aC
aD:
	dj = 1048576
	goto aE
aF:
	dl = 10485760
	goto aG
aH:
	dn = 33554432
	goto aI
aJ:
	dp = 201326592
	goto aK
aL:
	dr = 536870912
	goto aM
aN:
	dt = 2147483648
	goto aO
aP:
	dv = 8589934592
	goto aQ
aR:
	cV = iq
	goto aS
aT:
	dx = 412316860416
	goto aU
aV:
	dz = 9221120237041090560
	goto aW
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ih, c, ii, ij, ik, il, im, in, v, aJ, j, aK, cP, cQ, cR, cS int32
	var cT, cU, cV, p, io, ip, iq, cW, ak, F, aL, cX, cY, cZ, al, aM int32
	var ir, bL, bM, bN, am, aN, aO, c0, is, c1, c2, c3, c4, c5, aP, c6 int32
	var c7, bO, c8, aQ, c9, bP, it, iu, da, db, dc, iv, dd, de, df, dg int32
	var dh, di, iw, bQ, dj, ix, U, iy, dk, dl, dm, dn, bR, do, bS, bT int32
	var iz, dp, dq, dr, ds, dt, iA, du, dv, dw, dx, iB, iC, bU, dy, iD int32
	var bV, dz, dA, dB, aR, k, aS, dC, dD, dE, dF, dG, dH, dI, q, iE int32
	var iF, iG, dJ, an, G, aT, dK, dL, dM, ao, aU, iH, bW, bX, bY, ap int32
	var aV, aW, dN, iI, dO, dP, dQ, dR, dS, aX, dT, dU, bZ, dV, aY, dW int32
	var b0, iJ, iK, dX, dY, dZ, iL, d0, d1, d2, d3, d4, d5, iM, b1, d6 int32
	var iN, V, iO, d7, d8, d9, ea, b2, eb, b3, b4, iP, ec, ed, ee, ef int32
	var eg, iQ, eh, ei, ej, ek, iR, iS, b5, el, iT, b6, em, en, eo, z int32
	var ep, b7, iU, iV, iW, H, eq, w, er, aZ, es, a0, a1, iX, I, et int32
	var b8, iY, a2, b9, eu, ev, ew, iZ, i0, ex, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, i9, ja, ey, n, a3, ez, a4, a5, jb, J, eA, ca, jc, a6 int32
	var cb, eB, eC, eD, jd, je, eE, jf, jg, jh, ji, jj, jk, jl, jm, jn int32
	var jo, eF, o, a7, jp, eG, a8, eH, jq, jr, W, eI, eJ, js, eK, jt int32
	var eL, ju, cc, K, X, jv, eM, a9, eN, jw, jx, A, eO, eP, jy, eQ int32
	var jz, eR, jA, cd, Y, eS, eT, eU, r, eV, eW, aq, jB, ce, cf, eX int32
	var cg, ar, ba, bb, eY, eZ, jC, e0, e1, e2, e3, bc, e4, e5, ch, Z int32
	var as, aa, jD, jE, jF, jG, ab, e6, e7, e8, e9, jH, fa, fb, fc, jI int32
	var fd, fe, bd, ff, fg, jJ, fh, jK, fi, jL, ac, jM, fj, jN, jO, fk int32
	var jP, fl, fm, jQ, jR, fn, jS, jT, jU, jV, fo, jW, jX, be, jY, fp int32
	var jZ, j0, at, j1, fq, j2, j3, au, j4, j5, j6, L, fr, h, fs, bf int32
	var ft, bg, bh, j7, N, fu, ci, j8, bi, cj, fv, fw, fx, j9, ka, fy int32
	var kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, fz, f, bj, fA, bk, bl int32
	var kl, O, fB, ck, km, bm, cl, fC, fD, fE, kn, ko, fF, kp, kq, kr int32
	var ks, kt, ku, kv, kw, kx, ky, fG, s, ad, av, e, fH, kz, kA, kB int32
	var fI, fJ, kC, fK, kD, fL, kE, cm, B, fM, i, x, aw, fN, kF, kG int32
	var fO, kH, d, fP, fQ, kI, fR, kJ, fS, kK, cn, C, fT, fU, fV, co int32
	var fW, cp, fX, fY, fZ, g, f0, cq, f1, cr, f2, f3, f4, cs, bn, y int32
	var ct, ax, D, f5, kL, kM, kN, f6, f7, kO, kP, f8, kQ, f9, ae, cu int32
	var ga, ay, gb, gc, cv, gd, ge, gf, bo, cw, az, gg, gh, gi, gj, af int32
	var cx, kR, cy, gk, aA, gl, cz, gm, gn, gp, gq, bp, kS, kT, gr, kU int32
	var kV, kW, gs, bq, gt, kX, kY, kZ, cA, cB, gu, br, gv, t, gw, gx int32
	var k0, k1, gy, k2, k3, k4, k5, gz, bs, k6, gA, k7, k8, gB, gC, cC int32
	var bt, E, k9, gD, bu, gE, la, lb, lc, ld, le, gF, lf, gG, lg, lh int32
	var gH, gI, bv, aB, aC, ag, li, lj, lk, ll, ah, gJ, gK, gL, gM, lm int32
	var gN, gO, gP, ln, gQ, gR, bw, gS, gT, lo, gU, lp, gV, lq, ai, lr int32
	var gW, ls, lt, gX, lu, gY, gZ, lv, lw, g0, lx, ly, aD, lz, g1, lA int32
	var lB, g2, lC, g3, lD, lE, bx, lF, g4, lG, lH, aE, lI, g5, lJ, lK int32
	var by, l, bz, g6, g7, g8, g9, ha, hb, hc, u, lL, lM, lN, hd, aF int32
	var P, bA, he, hf, hg, aG, bB, lO, cD, cE, cF, aH, bC, bD, hh, lP int32
	var hi, hj, hk, hl, hm, bE, hn, ho, cG, hp, bF, hq, cH, lQ, lR, hr int32
	var hs, ht, lS, hu, hv, hw, hx, hy, hz, lT, cI, hA, lU, aj, lV, hB int32
	var hC, hD, hE, cJ, hF, cK, cL, lW, hG, hH, hI, hJ, hK, lX, hL, hM int32
	var hN, hO, lY, lZ, cM, hP, l6, cN, hQ, hR, hS, aI int32
	var bG, hT, hU, hV, hW, hX, hY, l7, l8, l9, ma, hZ, h0, h1, h2, h3 int64
	var h4, mb, mc, md, me, bH, bI, h5, h6, h7, h8, h9, mf, mg, bJ, bK int64
	var mh, cO, mi, mj, mk, ia, ib, ic, id, ie, ig, ml, mm, mn, mo int64
	var Q, R, S, T float64
	_, _, _, _, _, _, _, _ = ir, is, iH, iI, jB, jC, lO, lP
	ih = m.G0
	c = ih - 144
	m.G0 = c
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	ij = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ii != ij {
		goto c
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	il = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ik != il {
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	in = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if im != in {
		goto c
	}
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(l5))) = bG
d:
	aI = 1
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return aI
c:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if v == 0 {
		goto U
	}
	if 4 <= l4 {
		goto V
	}
	switch v&255 - 1 {
	case 0, 6, 12, 14:
		goto W
	case 1:
		au = 10
		goto e
	case 2, 4, 5:
		goto X
	case 3:
		goto Y
	case 7:
		goto Z
	case 8, 9, 10, 11, 13:
		z = 12
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aJ = c + 112
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j != aK {
		goto aa
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if cQ != cR {
		goto ab
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cT == cU {
		p = 0
		goto f
	}
	if cT < cU {
		goto ac
	}
	cV = 1
ad:
	p = cV
f:
	if l4&-2 != 2 {
		goto ae
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != aL {
		goto af
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak == cY {
		al = 0
		goto w
	}
	if ak < cY {
		goto ag
	}
	cZ = -1
ah:
	al = cZ
w:
	aM = 0
	ir = base.B2i32(aM < al*p)
	if aM < al*p {
		goto ai
	}
	bL = aM
aj:
	bM = bL + j
	if aM < al*p {
		goto ak
	}
	bN = 0
al:
	am = bN + F
	if 13 <= am {
		goto am
	}
	if 0 < am {
		aN = bM
		aO = am
		goto x
	}
	aN = bM - 1
	aO = am + 12
x:
	c0 = j - aK + bL
	is = base.B2i32(l4 == 3)
	if l4 == 3 {
		goto an
	}
	c1 = 0
ao:
	if aN < j {
		goto ap
	}
	c2 = -1
aq:
	if aN != j {
		aP = c2
		goto g
	}
	if aO < F {
		goto ar
	}
	c3 = -1
as:
	if F != aO {
		aP = c3
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak == c4 {
		aP = 0
		goto g
	}
	if ak < c4 {
		goto at
	}
	c5 = -1
au:
	aP = c5
g:
	if 0 < aP*p {
		goto av
	}
	c6 = 0
aw:
	if l4 == 3 {
		goto ax
	}
	c7 = c0
ay:
	bO = F - aL + bN + c1 + c6
	c8 = F
	aQ = ak
	c9 = aL
	bP = c7
az:
	it = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	iu = base.I32_rem_s(j, int32(100))
	if iu != 0 {
		goto aA
	}
	da = 15
aB:
	if da&j != 0 {
		goto aC
	}
	db = 25534708
aD:
	dc = 4
	iv = *(*int32)(unsafe.Add(a, uint32(c8<<2+db-dc)))
	dd = j - 1969
	de = base.I32_div_s(dd, dc)
	df = j - 1601
	dg = 400
	dh = base.I32_div_s(df, dg)
	di = j - 1901
	iw = base.I32_div_s(di, int32(-100))
	bQ = 31
	dj = 100
	ix = base.I32_rem_s(di, dj)
	hT = base.I64_extend_i32_s(bO+c9) - 1
	hU = 12
	hV = base.I64_div_s(hT, hU)
	hW = hT - hV*hU
	hX = hW >> 63
	U = base.I32_wrap_i64(hV + base.I64_extend_i32_u(bP+aK) + hX)
	iy = base.I32_rem_s(U, dj)
	if iy != 0 {
		goto aE
	}
	dk = 15
aF:
	dl = dk & U
	if dl != 0 {
		goto aG
	}
	dm = 25534708
aH:
	dn = 12
	bR = 1
	do = base.I32_wrap_i64(hW) + base.I32_wrap_i64(hX)&dn + bR
	if do <= bR {
		goto aI
	}
	bS = do
aJ:
	if 12 <= bS {
		goto aK
	}
	bT = bS
aL:
	iz = *(*int32)(unsafe.Add(a, uint32(dm+bT<<2-4)))
	if dl != 0 {
		goto aM
	}
	dp = 25534637
aN:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+bT))))
	if aQ < dq {
		goto aO
	}
	dr = dq
aP:
	if aQ <= 0 {
		goto aQ
	}
	ds = dr
aR:
	dt = U - 1601
	iA = base.I32_div_s(dt, int32(-400))
	du = U - 1901
	dv = 100
	dw = base.I32_div_s(du, dv)
	dx = U - 1969
	iB = base.I32_div_s(dx, int32(-4))
	iC = base.I32_rem_s(dt, int32(400))
	bU = 31
	dy = 4
	iD = base.I32_rem_s(dx, dy)
	bV = it + (iv + (de + (dh + iw) + (df-dh*dg)>>(uint(bQ)%32) + int32(uint32(ix)>>(uint(bQ)%32)) + (dd-de<<2)>>(uint(bQ)%32))) - (iz + ds) + iA + dw + iB + (j-U)*365 + int32(uint32(iC)>>(uint(bU)%32)) + (du-dw*dv)>>(uint(bU)%32) + int32(uint32(iD)>>(uint(bU)%32))
	if l4 == dy {
		goto aS
	}
	dB = bV
	hY = 0
aT:
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = hY
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = base.I64_extend_i32_s(dB)
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = base.I64_extend_i32_s(bO)
	*(*int64)(unsafe.Add(a, uint32(aJ))) = base.I64_extend_i32_s(bP)
	l7 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ma
	goto d
aa:
	if aK < j {
		goto aU
	}
	cP = 1
aV:
	p = cP
	goto f
aU:
	cP = -1
	goto aV
ab:
	if cQ < cR {
		goto aW
	}
	cS = 1
aX:
	p = cS
	goto f
aW:
	cS = -1
	goto aX
ac:
	cV = -1
	goto ad
ae:
	io = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cW = 0
	bO = cW
	c8 = io
	aQ = ip
	c9 = iq
	bP = cW
	goto az
af:
	if aL < F {
		goto aY
	}
	cX = -1
aZ:
	al = cX
	goto w
aY:
	cX = 1
	goto aZ
ag:
	cZ = 1
	goto ah
ai:
	bL = p
	goto aj
ak:
	bN = p * -12
	goto al
am:
	aN = bM + 1
	aO = am - 12
	goto x
an:
	c1 = c0 * 12
	goto ao
ap:
	c2 = 1
	goto aq
ar:
	c3 = 1
	goto as
at:
	c5 = 1
	goto au
av:
	c6 = p
	goto aw
ax:
	c7 = 0
	goto ay
aA:
	da = 3
	goto aB
aC:
	db = 25534656
	goto aD
aE:
	dk = 3
	goto aF
aG:
	dm = 25534656
	goto aH
aI:
	bS = bR
	goto aJ
aK:
	bT = dn
	goto aL
aM:
	dp = 25534624
	goto aN
aO:
	dr = aQ
	goto aP
aQ:
	ds = 1
	goto aR
aS:
	dz = 7
	dA = base.I32_div_s(bV, dz)
	dB = bV - dA*dz
	hY = base.I64_extend_i32_s(dA)
	goto aT
V:
	aR = c + 112
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k != aS {
		goto a0
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dD != dE {
		goto a1
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dG == dH {
		q = 0
		goto h
	}
	if dG < dH {
		goto a2
	}
	dI = 1
a3:
	q = dI
h:
	if l4&-2 != 2 {
		goto a4
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if G != aT {
		goto a5
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an == dL {
		ao = 0
		goto y
	}
	if an < dL {
		goto a6
	}
	dM = -1
a7:
	ao = dM
y:
	aU = 0
	iH = base.B2i32(aU < ao*q)
	if aU < ao*q {
		goto a8
	}
	bW = aU
a9:
	bX = bW + k
	if aU < ao*q {
		goto ba
	}
	bY = 0
bb:
	ap = bY + G
	if 13 <= ap {
		goto bc
	}
	if 0 < ap {
		aV = bX
		aW = ap
		goto z
	}
	aV = bX - 1
	aW = ap + 12
z:
	dN = k - aS + bW
	iI = base.B2i32(l4 == 3)
	if l4 == 3 {
		goto bd
	}
	dO = 0
be:
	if aV < k {
		goto bf
	}
	dP = -1
bg:
	if aV != k {
		aX = dP
		goto i
	}
	if aW < G {
		goto bh
	}
	dQ = -1
bi:
	if G != aW {
		aX = dQ
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an == dR {
		aX = 0
		goto i
	}
	if an < dR {
		goto bj
	}
	dS = -1
bk:
	aX = dS
i:
	if 0 < aX*q {
		goto bl
	}
	dT = 0
bm:
	if l4 == 3 {
		goto bn
	}
	dU = dN
bo:
	bZ = G - aT + bY + dO + dT
	dV = G
	aY = an
	dW = aT
	b0 = dU
bp:
	iJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	iK = base.I32_rem_s(k, int32(100))
	if iK != 0 {
		goto bq
	}
	dX = 15
br:
	if dX&k != 0 {
		goto bs
	}
	dY = 25534708
bt:
	dZ = 4
	iL = *(*int32)(unsafe.Add(a, uint32(dV<<2+dY-dZ)))
	d0 = k - 1969
	d1 = base.I32_div_s(d0, dZ)
	d2 = k - 1601
	d3 = 400
	d4 = base.I32_div_s(d2, d3)
	d5 = k - 1901
	iM = base.I32_div_s(d5, int32(-100))
	b1 = 31
	d6 = 100
	iN = base.I32_rem_s(d5, d6)
	hZ = base.I64_extend_i32_s(bZ+dW) - 1
	h0 = 12
	h1 = base.I64_div_s(hZ, h0)
	h2 = hZ - h1*h0
	h3 = h2 >> 63
	V = base.I32_wrap_i64(h1 + base.I64_extend_i32_u(b0+aS) + h3)
	iO = base.I32_rem_s(V, d6)
	if iO != 0 {
		goto bu
	}
	d7 = 15
bv:
	d8 = d7 & V
	if d8 != 0 {
		goto bw
	}
	d9 = 25534708
bx:
	ea = 12
	b2 = 1
	eb = base.I32_wrap_i64(h2) + base.I32_wrap_i64(h3)&ea + b2
	if eb <= b2 {
		goto by
	}
	b3 = eb
bz:
	if 12 <= b3 {
		goto bA
	}
	b4 = b3
bB:
	iP = *(*int32)(unsafe.Add(a, uint32(d9+b4<<2-4)))
	if d8 != 0 {
		goto bC
	}
	ec = 25534637
bD:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec+b4))))
	if aY < ed {
		goto bE
	}
	ee = ed
bF:
	if aY <= 0 {
		goto bG
	}
	ef = ee
bH:
	eg = V - 1601
	iQ = base.I32_div_s(eg, int32(-400))
	eh = V - 1901
	ei = 100
	ej = base.I32_div_s(eh, ei)
	ek = V - 1969
	iR = base.I32_div_s(ek, int32(-4))
	iS = base.I32_rem_s(eg, int32(400))
	b5 = 31
	el = 4
	iT = base.I32_rem_s(ek, el)
	b6 = iJ + (iL + (d1 + (d4 + iM) + (d2-d4*d3)>>(uint(b1)%32) + int32(uint32(iN)>>(uint(b1)%32)) + (d0-d1<<2)>>(uint(b1)%32))) - (iP + ef) + iQ + ej + iR + (k-V)*365 + int32(uint32(iS)>>(uint(b5)%32)) + (eh-ej*ei)>>(uint(b5)%32) + int32(uint32(iT)>>(uint(b5)%32))
	if l4 == el {
		goto bI
	}
	eo = b6
	h4 = 0
bJ:
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = h4
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = base.I64_extend_i32_s(eo)
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = base.I64_extend_i32_s(bZ)
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_s(b0)
	mb = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = md
	me = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l5))) = me
	goto d
a0:
	if aS < k {
		goto bK
	}
	dC = 1
bL:
	q = dC
	goto h
bK:
	dC = -1
	goto bL
a1:
	if dD < dE {
		goto bM
	}
	dF = 1
bN:
	q = dF
	goto h
bM:
	dF = -1
	goto bN
a2:
	dI = -1
	goto a3
a4:
	iE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dJ = 0
	bZ = dJ
	dV = iE
	aY = iF
	dW = iG
	b0 = dJ
	goto bp
a5:
	if aT < G {
		goto bO
	}
	dK = -1
bP:
	ao = dK
	goto y
bO:
	dK = 1
	goto bP
a6:
	dM = 1
	goto a7
a8:
	bW = q
	goto a9
ba:
	bY = q * -12
	goto bb
bc:
	aV = bX + 1
	aW = ap - 12
	goto z
bd:
	dO = dN * 12
	goto be
bf:
	dP = 1
	goto bg
bh:
	dQ = 1
	goto bi
bj:
	dS = 1
	goto bk
bl:
	dT = q
	goto bm
bn:
	dU = 0
	goto bo
bq:
	dX = 3
	goto br
bs:
	dY = 25534656
	goto bt
bu:
	d7 = 3
	goto bv
bw:
	d9 = 25534656
	goto bx
by:
	b3 = b2
	goto bz
bA:
	b4 = ea
	goto bB
bC:
	ec = 25534624
	goto bD
bE:
	ee = aY
	goto bF
bG:
	ef = 1
	goto bH
bI:
	em = 7
	en = base.I32_div_s(b6, em)
	eo = b6 - en*em
	h4 = base.I64_extend_i32_s(en)
	goto bJ
W:
	by = c + 112
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l != bz {
		goto bQ
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if g7 != g8 {
		goto bR
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ha == hb {
		u = 0
		goto j
	}
	if ha < hb {
		goto bS
	}
	hc = 1
bT:
	u = hc
j:
	if l4&-2 != 2 {
		goto bU
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if P != bA {
		goto bV
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == hf {
		aG = 0
		goto A
	}
	if aF < hf {
		goto bW
	}
	hg = -1
bX:
	aG = hg
A:
	bB = 0
	lO = base.B2i32(bB < aG*u)
	if bB < aG*u {
		goto bY
	}
	cD = bB
bZ:
	cE = cD + l
	if bB < aG*u {
		goto b0
	}
	cF = 0
b1:
	aH = cF + P
	if 13 <= aH {
		goto b2
	}
	if 0 < aH {
		bC = cE
		bD = aH
		goto B
	}
	bC = cE - 1
	bD = aH + 12
B:
	hh = l - bz + cD
	lP = base.B2i32(l4 == 3)
	if l4 == 3 {
		goto b3
	}
	hi = 0
b4:
	if bC < l {
		goto b5
	}
	hj = -1
b6:
	if bC != l {
		bE = hj
		goto k
	}
	if bD < P {
		goto b7
	}
	hk = -1
b8:
	if P != bD {
		bE = hk
		goto k
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF == hl {
		bE = 0
		goto k
	}
	if aF < hl {
		goto b9
	}
	hm = -1
ca:
	bE = hm
k:
	if 0 < bE*u {
		goto cb
	}
	hn = 0
cc:
	if l4 == 3 {
		goto cd
	}
	ho = hh
ce:
	cG = P - bA + cF + hi + hn
	hp = P
	bF = aF
	hq = bA
	cH = ho
cf:
	lQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	lR = base.I32_rem_s(l, int32(100))
	if lR != 0 {
		goto cg
	}
	hr = 15
ch:
	if hr&l != 0 {
		goto ci
	}
	hs = 25534708
cj:
	ht = 4
	lS = *(*int32)(unsafe.Add(a, uint32(hp<<2+hs-ht)))
	hu = l - 1969
	hv = base.I32_div_s(hu, ht)
	hw = l - 1601
	hx = 400
	hy = base.I32_div_s(hw, hx)
	hz = l - 1901
	lT = base.I32_div_s(hz, int32(-100))
	cI = 31
	hA = 100
	lU = base.I32_rem_s(hz, hA)
	ia = base.I64_extend_i32_s(cG+hq) - 1
	ib = 12
	ic = base.I64_div_s(ia, ib)
	id = ia - ic*ib
	ie = id >> 63
	aj = base.I32_wrap_i64(ic + base.I64_extend_i32_u(cH+bz) + ie)
	lV = base.I32_rem_s(aj, hA)
	if lV != 0 {
		goto ck
	}
	hB = 15
cl:
	hC = hB & aj
	if hC != 0 {
		goto cm
	}
	hD = 25534708
cn:
	hE = 12
	cJ = 1
	hF = base.I32_wrap_i64(id) + base.I32_wrap_i64(ie)&hE + cJ
	if hF <= cJ {
		goto co
	}
	cK = hF
cp:
	if 12 <= cK {
		goto cq
	}
	cL = cK
cr:
	lW = *(*int32)(unsafe.Add(a, uint32(hD+cL<<2-4)))
	if hC != 0 {
		goto cs
	}
	hG = 25534637
ct:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG+cL))))
	if bF < hH {
		goto cu
	}
	hI = hH
cv:
	if bF <= 0 {
		goto cw
	}
	hJ = hI
cx:
	hK = aj - 1601
	lX = base.I32_div_s(hK, int32(-400))
	hL = aj - 1901
	hM = 100
	hN = base.I32_div_s(hL, hM)
	hO = aj - 1969
	lY = base.I32_div_s(hO, int32(-4))
	lZ = base.I32_rem_s(hK, int32(400))
	cM = 31
	hP = 4
	l6 = base.I32_rem_s(hO, hP)
	cN = lQ + (lS + (hv + (hy + lT) + (hw-hy*hx)>>(uint(cI)%32) + int32(uint32(lU)>>(uint(cI)%32)) + (hu-hv<<2)>>(uint(cI)%32))) - (lW + hJ) + lX + hN + lY + (l-aj)*365 + int32(uint32(lZ)>>(uint(cM)%32)) + (hL-hN*hM)>>(uint(cM)%32) + int32(uint32(l6)>>(uint(cM)%32))
	if l4 == hP {
		goto cy
	}
	hS = cN
	ig = 0
cz:
	*(*int64)(unsafe.Add(a, uint32(by)+16)) = ig
	*(*int64)(unsafe.Add(a, uint32(by)+24)) = base.I64_extend_i32_s(hS)
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = base.I64_extend_i32_s(cG)
	*(*int64)(unsafe.Add(a, uint32(by))) = base.I64_extend_i32_s(cH)
	ml = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(l5))) = mo
	goto d
e:
	j4 = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[41])))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[42]))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[43]))))
	m.StepsLeft = b - 1
	L = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	au = 11
	goto e
Y:
	au = 9
	goto e
v:
	ep = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(v<<(uint(ep)%32))+uint32(_consts[44])))
	iU = *(*int32)(unsafe.Add(a, uint32(b7<<(uint(ep)%32))+uint32(_consts[41])))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[42]))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[43]))))
	m.StepsLeft = b - 1
	H = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	z = 13
	goto v
cC:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	es = aZ >> 31
	if 300001 <= uint32(aZ^es-es) {
		goto cD
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, c+112, aZ, i8, i9, w)
	a = m.M
	b = m.StepsLeft
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if ja == 0 {
		goto cE
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if n == 0 {
		goto cF
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ez = a3 >> 31
	if 300001 <= uint32(a3^ez-ez) {
		goto cG
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	m.StepsLeft = b - 1
	Fn362(m, c+112, a3, jm, jn, w)
	a = m.M
	b = m.StepsLeft
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if jo == 0 {
		goto cH
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if o == 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	a7 = Fn11149(m, n, 24)
	a = m.M
	b = m.StepsLeft
	jp = m.G0
	eG = 16
	a8 = jp - eG
	m.G0 = a8
	eH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+8)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eH+9))))
	m.StepsLeft = b - 1
	Fn347(m, a8+3, jq, jr, n)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+15)))
	m.G0 = a8 + eG
	eI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+8)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if eJ != js {
		goto C
	}
	eK = 9
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(eI+eK))))
	eL = int32(1) << (uint(eJ) % 32)
	if eL&63669 != 0 {
		cc = eK
		goto D
	}
	if eL&1610 != 0 {
		goto cJ
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if jt != ju {
		goto C
	}
	cc = 13
D:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n+cc))))
	m.StepsLeft = b - 1
	X = Fn11149(m, o, 24)
	a = m.M
	b = m.StepsLeft
	jv = m.G0
	eM = 16
	a9 = jv - eM
	m.G0 = a9
	eN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+8)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(eN+9))))
	m.StepsLeft = b - 1
	Fn347(m, a9+3, jw, jx, o)
	a = m.M
	b = m.StepsLeft
	A = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+15)))
	m.G0 = a9 + eM
	eO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+8)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if eP != jy {
		goto E
	}
	eQ = 9
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(eO+eQ))))
	eR = int32(1) << (uint(eP) % 32)
	if eR&63669 != 0 {
		cd = eQ
		goto F
	}
	if eR&1610 != 0 {
		goto cK
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if jz != jA {
		goto E
	}
	cd = 13
F:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+cd))))
	if a7 < X {
		goto cL
	}
	eS = 1
cM:
	if X != a7 {
		r = eS
		goto l
	}
	if uint32(W) < uint32(A) {
		goto cN
	}
	eT = 1
cO:
	if A != W {
		r = eT
		goto l
	}
	if K == Y {
		r = 0
		goto l
	}
	if uint32(K) < uint32(Y) {
		goto cP
	}
	eU = 1
cQ:
	r = eU
l:
	if uint32(W) < uint32(A) {
		goto cR
	}
	eV = -1
cS:
	if A != W {
		aq = eV
		goto G
	}
	if K == Y {
		aq = 0
		goto G
	}
	if uint32(K) < uint32(Y) {
		goto cT
	}
	eW = -1
cU:
	aq = eW
G:
	jB = base.B2i32(0 < aq*r)
	if 0 < aq*r {
		goto cV
	}
	ce = 0
cW:
	cf = ce + X
	eX = 0
	if 0 < aq*r {
		goto cX
	}
	cg = eX
cY:
	ar = cg + A
	if z < ar {
		goto cZ
	}
	if 0 < ar {
		ba = cf
		bb = ar
		goto H
	}
	ba = cf - 1
	bb = z + ar
H:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eY
	eZ = X - a7 + ce
	jC = base.B2i32(l4 == 3)
	if l4 == 3 {
		goto c0
	}
	e0 = eY
c1:
	if ba < X {
		goto c2
	}
	e1 = -1
c3:
	if ba != X {
		bc = e1
		goto m
	}
	if bb < A {
		goto c4
	}
	e2 = -1
c5:
	if A != bb {
		bc = e2
		goto m
	}
	if K == Y {
		bc = 0
		goto m
	}
	if uint32(K) < uint32(Y) {
		goto c6
	}
	e3 = -1
c7:
	bc = e3
m:
	if 0 < bc*r {
		goto c8
	}
	e4 = 0
c9:
	e5 = A - W + cg + e0 + e4
	h5 = base.I64_extend_i32_s(W+e5) - 1
	h6 = base.I64_extend_i32_u(z)
	h7 = base.I64_div_s(h5, h6)
	if l4 == 3 {
		goto da
	}
	ch = eZ
db:
	h8 = h5 - h6*h7
	h9 = h8 >> 63
	mf = h7 + base.I64_extend_i32_u(ch+a7) + h9
	*(*uint32)(unsafe.Add(a, uint32(c)+116)) = uint32(mf)
	mg = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mg
	m.StepsLeft = b - 1
	Z = Fn7817(m, l0, v, w, c+24, base.I32_wrap_i64(h8)+base.I32_wrap_i64(h9)&z+1, K, 0)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto dc
	}
dd:
	jU = 0
	jV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fo = 1
	jW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(jV))), base.Ui32(fo)))
	if jW == fo {
		goto de
	}
df:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	be = base.B2i32(Z != jU)
n:
	jY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fp = 1
	jZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(jY))), base.Ui32(fp)))
	if jZ == fp {
		goto dg
	}
dh:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	at = be
o:
	if w == 0 {
		aI = at
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(w)))
	fq = 1
	j2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j1))), base.Ui32(fq)))
	if j2 == fq {
		goto di
	}
dj:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	aI = at
	goto a
dk:
	er = 4
	m.StepsLeft = b - 1
	Fn193(m, er, er)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = iU
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = eq
	*(*uint8)(unsafe.Add(a, uint32(H)+9)) = uint8(iW)
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(iV)
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967297
	m.StepsLeft = b - 1
	w = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if w == eq {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	goto cC
cD:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bH
	a0 = 0
	a1 = c + 112
	Q = base.F64_convert_i32_s(aZ)
	iX = m.G0
	I = iX - 16
	m.G0 = I
	if base.B2i32(base.F64_ge(Q, float64(-2.147483648e+09)) == a0)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(Q)&9223372036854775807))|(base.B2i32(base.F64_le(Q, float64(2.147483647e+09)) == a0)|base.F64_ne(Q, base.F64_trunc(Q))) == a0 {
		goto dl
	}
	i2 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if i2&1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	i3 = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if i3 == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[45])) = 6
	*(*int64)(unsafe.Add(a, _consts[46])) = 94489280506
	i4 = 101
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(i4)
	*(*int32)(unsafe.Add(a, _consts[48])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[49])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[50])) = 9
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
I:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a1
	m.StepsLeft = b - 1
	Fn10886(m, Q, I+4)
	a = m.M
	b = m.StepsLeft
	i5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(i5+i6))) = uint8(i7)
dm:
	m.G0 = I + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c, 1)
	a = m.M
	b = m.StepsLeft
	at = a0
	goto o
dl:
	et = c + 143
	b8 = base.I32_trunc_sat_f64_s(Q)
	if 0 <= b8 {
		goto dn
	}
	iY = 45
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(iY)
	a2 = 0 - b8
	b9 = c + 113
do:
	eu = et - b9
	if eu <= 9 {
		goto dp
	}
dq:
	m.StepsLeft = b - 1
	i0 = Fn622(m, b9, a2)
	a = m.M
	b = m.StepsLeft
	ex = i0
dr:
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(i1)
	goto dm
dn:
	a2 = b8
	b9 = a1
	goto do
dp:
	ev = 1
	ew = int32(uint32((32-base.I32_clz(a2|ev))*1233) >> 12)
	iZ = *(*int32)(unsafe.Add(a, uint32(ew<<2)+uint32(_consts[52])))
	if eu < ew-base.B2i32(uint32(a2) < uint32(iZ))+ev {
		ex = et
		goto dr
	}
	goto dq
cE:
	ey = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, ey, 1)
	a = m.M
	b = m.StepsLeft
	at = ey
	goto o
cF:
	at = 0
	goto o
cG:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bI
	a4 = 0
	a5 = c + 112
	R = base.F64_convert_i32_s(a3)
	jb = m.G0
	J = jb - 16
	m.G0 = J
	if base.B2i32(base.F64_ge(R, float64(-2.147483648e+09)) == a4)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(R)&9223372036854775807))|(base.B2i32(base.F64_le(R, float64(2.147483647e+09)) == a4)|base.F64_ne(R, base.F64_trunc(R))) == a4 {
		goto ds
	}
	jg = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if jg&1 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	jh = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if jh == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[45])) = 6
	*(*int64)(unsafe.Add(a, _consts[46])) = 94489280506
	ji = 101
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(ji)
	*(*int32)(unsafe.Add(a, _consts[48])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[49])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[50])) = 9
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
J:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a5
	m.StepsLeft = b - 1
	Fn10886(m, R, J+4)
	a = m.M
	b = m.StepsLeft
	jj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jl = 0
	*(*uint8)(unsafe.Add(a, uint32(jj+jk))) = uint8(jl)
dt:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c+16, 1)
	a = m.M
	b = m.StepsLeft
	be = a4
	goto n
ds:
	eA = c + 143
	ca = base.I32_trunc_sat_f64_s(R)
	if 0 <= ca {
		goto du
	}
	jc = 45
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(jc)
	a6 = 0 - ca
	cb = c + 113
dv:
	eB = eA - cb
	if eB <= 9 {
		goto dw
	}
dx:
	m.StepsLeft = b - 1
	je = Fn622(m, cb, a6)
	a = m.M
	b = m.StepsLeft
	eE = je
dy:
	jf = 0
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(jf)
	goto dt
du:
	a6 = ca
	cb = a5
	goto dv
dw:
	eC = 1
	eD = int32(uint32((32-base.I32_clz(a6|eC))*1233) >> 12)
	jd = *(*int32)(unsafe.Add(a, uint32(eD<<2)+uint32(_consts[52])))
	if eB < eD-base.B2i32(uint32(a6) < uint32(jd))+eC {
		eE = eA
		goto dy
	}
	goto dx
cH:
	eF = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, eF, 1)
	a = m.M
	b = m.StepsLeft
	be = eF
	goto n
cI:
	be = 0
	goto n
C:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	cc = 13
	goto D
E:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	cd = 13
	goto F
cL:
	eS = -1
	goto cM
cN:
	eT = -1
	goto cO
cP:
	eU = -1
	goto cQ
cR:
	eV = 1
	goto cS
cT:
	eW = 1
	goto cU
cV:
	ce = r
	goto cW
cX:
	cg = eX - z*r
	goto cY
cZ:
	ba = cf + 1
	bb = ar - z
	goto H
c0:
	e0 = eZ * z
	goto c1
c2:
	e1 = 1
	goto c3
c4:
	e2 = 1
	goto c5
c6:
	e3 = 1
	goto c7
c8:
	e4 = r
	goto c9
da:
	ch = 0
	goto db
dc:
	m.StepsLeft = b - 1
	as = Fn366(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(as)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(as)+5)))
	if as != 0 {
		goto dz
	}
dA:
	jF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = base.I64_extend_i32_s(e5)
	*(*int64)(unsafe.Add(a, uint32(l5))) = base.I64_extend_i32_s(ch)
	e6 = ab - 1969
	e7 = base.I32_div_s(e6, int32(4))
	e8 = ab - 1601
	e9 = base.I32_div_s(e8, int32(400))
	jH = base.I32_rem_s(ab, int32(100))
	if jH != 0 {
		goto dB
	}
	fa = 15
dC:
	if ab&fa != 0 {
		goto dD
	}
	fb = 25534708
dE:
	fc = 4
	jI = *(*int32)(unsafe.Add(a, uint32(jG<<2+fb-fc)))
	fd = 1901
	fe = aa - fd
	bd = 100
	ff = base.I32_div_s(fe, bd)
	fg = aa - 1601
	jJ = base.I32_div_s(fg, int32(-400))
	fh = aa - 1969
	jK = base.I32_div_s(fh, int32(-4))
	fi = 400
	jL = base.I32_rem_s(fg, fi)
	ac = 31
	jM = base.I32_rem_s(fh, fc)
	fj = ab - fd
	jN = base.I32_div_s(fj, int32(-100))
	jO = base.I32_rem_s(fj, bd)
	fk = 2
	jP = base.I32_rem_s(aa, bd)
	if jP != 0 {
		goto dF
	}
	fl = 15
dG:
	if fl&aa != 0 {
		goto dH
	}
	fm = 25534708
dI:
	jQ = *(*int32)(unsafe.Add(a, uint32(jD<<(uint(fk)%32)+fm-4)))
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = base.I64_extend_i32_s(jF + (e7 + (e9 + (jI + (ff + jJ + jK - jE + int32(uint32(jL)>>(uint(ac)%32)) + (fe-ff*bd)>>(uint(ac)%32) + int32(uint32(jM)>>(uint(ac)%32)))) + jN) + (ab-aa)*365) + (e8-e9*fi)>>(uint(ac)%32) + int32(uint32(jO)>>(uint(ac)%32)) + (e6-e7<<(uint(fk)%32))>>(uint(ac)%32) - jQ)
	jR = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	fn = 1
	jS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(jR))), base.Ui32(fn)))
	if jS == fn {
		goto dJ
	}
dK:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto dd
dz:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	fa = 3
	goto dC
dD:
	fb = 25534656
	goto dE
dF:
	fl = 3
	goto dG
dH:
	fm = 25534656
	goto dI
dJ:
	jT = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	m.StepsLeft = b - 1
	Fn349(m, jT)
	a = m.M
	b = m.StepsLeft
	goto dK
de:
	jX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn349(m, jX)
	a = m.M
	b = m.StepsLeft
	goto df
dg:
	j0 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	Fn349(m, j0)
	a = m.M
	b = m.StepsLeft
	goto dh
di:
	j3 = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn349(m, j3)
	a = m.M
	b = m.StepsLeft
	goto dj
dL:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	ft = bf >> 31
	if 300001 <= uint32(bf^ft-ft) {
		goto dM
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, c+112, bf, ki, kj, h)
	a = m.M
	b = m.StepsLeft
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if kk == 0 {
		goto dN
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if f == 0 {
		goto dO
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	fA = bj >> 31
	if 300001 <= uint32(bj^fA-fA) {
		goto dP
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	m.StepsLeft = b - 1
	Fn362(m, c+112, bj, kw, kx, h)
	a = m.M
	b = m.StepsLeft
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(c)+116)))
	if ky == 0 {
		goto dQ
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if s == 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	ad = Fn11149(m, f, 24)
	a = m.M
	b = m.StepsLeft
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = av
	e = c + 112
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	m.StepsLeft = b - 1
	Fn363(m, f, e)
	a = m.M
	b = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+1)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+2)))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+120))
	fI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+8)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fJ != kC {
		goto K
	}
	fK = 9
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(fI+fK))))
	fL = int32(1) << (uint(fJ) % 32)
	if fL&63669 != 0 {
		cm = fK
		goto L
	}
	if fL&1610 != 0 {
		goto dS
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if kD != kE {
		goto K
	}
	cm = 13
L:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+cm))))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ad
	if 3 < uint32(kB) {
		goto dT
	}
	fM = 0
dU:
	i = (kA-48)&255 + fM + (kz-48)&255*10
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	m.StepsLeft = b - 1
	x = Fn11149(m, s, 24)
	a = m.M
	b = m.StepsLeft
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	m.StepsLeft = b - 1
	Fn363(m, s, e)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+2)))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if 3 < uint32(kG) {
		goto dV
	}
	fO = 0
dW:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+1)))
	d = (kF-48)&255 + fO + (kH-48)&255*10
	fP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+8)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if fQ != kI {
		goto M
	}
	fR = 9
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+fR))))
	fS = int32(1) << (uint(fQ) % 32)
	if fS&63669 != 0 {
		cn = fR
		goto N
	}
	if fS&1610 != 0 {
		goto dX
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if kJ != kK {
		goto M
	}
	cn = 13
N:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s+cn))))
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fT
	if ad < x {
		goto dY
	}
	fU = 1
dZ:
	if x != ad {
		g = fU
		goto p
	}
	if d != i {
		goto d0
	}
	if B == C {
		g = 0
		goto p
	}
	if uint32(B) < uint32(C) {
		goto d1
	}
	fZ = 1
d2:
	g = fZ
p:
	if d != i {
		goto d3
	}
	if B == C {
		cs = 0
		goto O
	}
	if uint32(B) < uint32(C) {
		goto d4
	}
	f4 = -1
d5:
	cs = f4
O:
	if 0 < cs*g {
		goto d6
	}
	bn = 0
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bn + x
	mh = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = mh
	m.StepsLeft = b - 1
	y = Fn7812(m, l0, v, h, c+80, i, 1, 0)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto d8
	}
	g2 = fT
d9:
	lC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g3 = 1
	lD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lC))), base.Ui32(g3)))
	if lD == g3 {
		goto ea
	}
eb:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	bx = g2
q:
	lF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g4 = 1
	lG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lF))), base.Ui32(g4)))
	if lG == g4 {
		goto ec
	}
ed:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	aE = bx
r:
	if h == 0 {
		aI = aE
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(h)))
	g5 = 1
	lJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lI))), base.Ui32(g5)))
	if lJ == g5 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	aI = aE
	goto a
eg:
	fs = 4
	m.StepsLeft = b - 1
	Fn193(m, fs, fs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = j4
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = fr
	*(*uint8)(unsafe.Add(a, uint32(L)+9)) = uint8(j6)
	*(*uint8)(unsafe.Add(a, uint32(L)+8)) = uint8(j5)
	*(*int64)(unsafe.Add(a, uint32(L))) = 4294967297
	m.StepsLeft = b - 1
	h = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if h == fr {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	goto dL
dM:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bJ
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bJ
	bg = 0
	bh = c + 112
	S = base.F64_convert_i32_s(bf)
	j7 = m.G0
	N = j7 - 16
	m.G0 = N
	if base.B2i32(base.F64_ge(S, float64(-2.147483648e+09)) == bg)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(S)&9223372036854775807))|(base.B2i32(base.F64_le(S, float64(2.147483647e+09)) == bg)|base.F64_ne(S, base.F64_trunc(S))) == bg {
		goto eh
	}
	kc = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if kc&1 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	kd = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if kd == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[45])) = 6
	*(*int64)(unsafe.Add(a, _consts[46])) = 94489280506
	ke = 101
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(ke)
	*(*int32)(unsafe.Add(a, _consts[48])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[49])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[50])) = 9
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
P:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bh
	m.StepsLeft = b - 1
	Fn10886(m, S, N+4)
	a = m.M
	b = m.StepsLeft
	kf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kh = 0
	*(*uint8)(unsafe.Add(a, uint32(kf+kg))) = uint8(kh)
ei:
	m.G0 = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c+32, 1)
	a = m.M
	b = m.StepsLeft
	aE = bg
	goto r
eh:
	fu = c + 143
	ci = base.I32_trunc_sat_f64_s(S)
	if 0 <= ci {
		goto ej
	}
	j8 = 45
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(j8)
	bi = 0 - ci
	cj = c + 113
ek:
	fv = fu - cj
	if fv <= 9 {
		goto el
	}
em:
	m.StepsLeft = b - 1
	ka = Fn622(m, cj, bi)
	a = m.M
	b = m.StepsLeft
	fy = ka
en:
	kb = 0
	*(*uint8)(unsafe.Add(a, uint32(fy))) = uint8(kb)
	goto ei
ej:
	bi = ci
	cj = bh
	goto ek
el:
	fw = 1
	fx = int32(uint32((32-base.I32_clz(bi|fw))*1233) >> 12)
	j9 = *(*int32)(unsafe.Add(a, uint32(fx<<2)+uint32(_consts[52])))
	if fv < fx-base.B2i32(uint32(bi) < uint32(j9))+fw {
		fy = fu
		goto en
	}
	goto em
dN:
	fz = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, fz, 1)
	a = m.M
	b = m.StepsLeft
	aE = fz
	goto r
dO:
	aE = 0
	goto r
dP:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bK
	bk = 0
	bl = c + 112
	T = base.F64_convert_i32_s(bj)
	kl = m.G0
	O = kl - 16
	m.G0 = O
	if base.B2i32(base.F64_ge(T, float64(-2.147483648e+09)) == bk)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(T)&9223372036854775807))|(base.B2i32(base.F64_le(T, float64(2.147483647e+09)) == bk)|base.F64_ne(T, base.F64_trunc(T))) == bk {
		goto eo
	}
	kq = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if kq&1 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	kr = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if kr == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[45])) = 6
	*(*int64)(unsafe.Add(a, _consts[46])) = 94489280506
	ks = 101
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(ks)
	*(*int32)(unsafe.Add(a, _consts[48])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[49])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[50])) = 9
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
Q:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bl
	m.StepsLeft = b - 1
	Fn10886(m, T, O+4)
	a = m.M
	b = m.StepsLeft
	kt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(O)+4))
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(kt+ku))) = uint8(kv)
ep:
	m.G0 = O + 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c+48, 1)
	a = m.M
	b = m.StepsLeft
	bx = bk
	goto q
eo:
	fB = c + 143
	ck = base.I32_trunc_sat_f64_s(T)
	if 0 <= ck {
		goto eq
	}
	km = 45
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(km)
	bm = 0 - ck
	cl = c + 113
er:
	fC = fB - cl
	if fC <= 9 {
		goto es
	}
et:
	m.StepsLeft = b - 1
	ko = Fn622(m, cl, bm)
	a = m.M
	b = m.StepsLeft
	fF = ko
eu:
	kp = 0
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(kp)
	goto ep
eq:
	bm = ck
	cl = bl
	goto er
es:
	fD = 1
	fE = int32(uint32((32-base.I32_clz(bm|fD))*1233) >> 12)
	kn = *(*int32)(unsafe.Add(a, uint32(fE<<2)+uint32(_consts[52])))
	if fC < fE-base.B2i32(uint32(bm) < uint32(kn))+fD {
		fF = fB
		goto eu
	}
	goto et
dQ:
	fG = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, fG, 1)
	a = m.M
	b = m.StepsLeft
	bx = fG
	goto q
dR:
	bx = 0
	goto q
K:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	cm = 13
	goto L
dT:
	fM = 13
	goto dU
dV:
	fO = 13
	goto dW
M:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	cn = 13
	goto N
dY:
	fU = -1
	goto dZ
d0:
	fV = 13
	if uint32(fV) < uint32(i) {
		goto ev
	}
	co = i
ew:
	fW = 13
	if uint32(fW) < uint32(d) {
		goto ex
	}
	cp = d
ey:
	if co == cp {
		goto ez
	}
	fX = base.B2i32(co < cp)
eA:
	if fX != 0 {
		goto eB
	}
	fY = 1
eC:
	g = fY
	goto p
ev:
	co = i - fV
	goto ew
ex:
	cp = d - fW
	goto ey
ez:
	fX = base.B2i32(uint32(i) < uint32(d))
	goto eA
eB:
	fY = -1
	goto eC
d1:
	fZ = -1
	goto d2
d3:
	f0 = 13
	if uint32(f0) < uint32(i) {
		goto eD
	}
	cq = i
eE:
	f1 = 13
	if uint32(f1) < uint32(d) {
		goto eF
	}
	cr = d
eG:
	if cq == cr {
		goto eH
	}
	f2 = base.B2i32(cq < cr)
eI:
	if f2 != 0 {
		goto eJ
	}
	f3 = -1
eK:
	cs = f3
	goto O
eD:
	cq = i - f0
	goto eE
eF:
	cr = d - f1
	goto eG
eH:
	f2 = base.B2i32(uint32(i) < uint32(d))
	goto eI
eJ:
	f3 = 1
	goto eK
d4:
	f4 = 1
	goto d5
d6:
	bn = g
	goto d7
d8:
	m.StepsLeft = b - 1
	ct = Fn11149(m, y, 24)
	a = m.M
	b = m.StepsLeft
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ax
	D = c + 112
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 4
	m.StepsLeft = b - 1
	Fn363(m, y, D)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+1)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+2)))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+120))
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+8)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if f7 != kO {
		goto R
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(f6+9))))
	f8 = int32(1) << (uint(f7) % 32)
	if f8&63669 != 0 {
		goto S
	}
	if f8&1610 != 0 {
		goto eL
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if kP != kQ {
		goto R
	}
S:
	if 3 < uint32(kN) {
		goto eM
	}
	f9 = 0
eN:
	ae = (kM-48)&255 + f9 + (kL-48)&255*10
	cu = 0 - g
	ga = 13
	if uint32(ga) < uint32(d) {
		goto eO
	}
	ay = d
eP:
	if ct < x {
		goto eQ
	}
	gb = -1
eR:
	if ct != x {
		bo = gb
		goto s
	}
	if d != ae {
		goto eS
	}
	if B == C {
		bo = 0
		goto s
	}
	if uint32(B) < uint32(C) {
		goto eT
	}
	gf = -1
eU:
	bo = gf
s:
	if 0 < bo*g {
		goto eV
	}
	cw = 0
eW:
	az = x - ad + bn + cw
	gg = c + 128
	gh = ct
	gi = B
	gj = ae
	af = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cx
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = cO
	*(*int64)(unsafe.Add(a, uint32(gg))) = cO
	*(*int64)(unsafe.Add(a, uint32(gg)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = base.I64_extend_i32_s(af + cu)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = base.I64_extend_i32_s(az)
	m.StepsLeft = b - 1
	kR = Fn7811(m, l0, v, h, c+100, c+112, cx, c+88)
	a = m.M
	b = m.StepsLeft
	if kR == cx {
		goto eY
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if x != cy {
		goto eZ
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if d != aA {
		goto e0
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if gp == C {
		bp = 0
		goto t
	}
	if gp < C {
		goto e1
	}
	gq = -1
e2:
	bp = gq
t:
	if bp*g <= 0 {
		goto e3
	}
	gr = 0
	if base.B2i32(az == gr)|base.B2i32(l4 != 3) == gr {
		goto e4
	}
	gH = af
	gI = az
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = gh
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bv
	mk = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mk
	m.StepsLeft = b - 1
	aB = Fn7812(m, l0, v, h, c+56, gj, gi, bv)
	a = m.M
	b = m.StepsLeft
	if aB == bv {
		aD = bv
		goto b
	}
	m.StepsLeft = b - 1
	aC = Fn366(m, aB)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(aC)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	if aC != 0 {
		goto e6
	}
e7:
	lk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = base.I64_extend_i32_s(gH)
	*(*int64)(unsafe.Add(a, uint32(l5))) = base.I64_extend_i32_s(gI)
	gJ = ah - 1969
	gK = base.I32_div_s(gJ, int32(4))
	gL = ah - 1601
	gM = base.I32_div_s(gL, int32(400))
	lm = base.I32_rem_s(ah, int32(100))
	if lm != 0 {
		goto e8
	}
	gN = 15
e9:
	if ah&gN != 0 {
		goto fa
	}
	gO = 25534708
fb:
	gP = 4
	ln = *(*int32)(unsafe.Add(a, uint32(ll<<2+gO-gP)))
	gQ = 1901
	gR = ag - gQ
	bw = 100
	gS = base.I32_div_s(gR, bw)
	gT = ag - 1601
	lo = base.I32_div_s(gT, int32(-400))
	gU = ag - 1969
	lp = base.I32_div_s(gU, int32(-4))
	gV = 400
	lq = base.I32_rem_s(gT, gV)
	ai = 31
	lr = base.I32_rem_s(gU, gP)
	gW = ah - gQ
	ls = base.I32_div_s(gW, int32(-100))
	lt = base.I32_rem_s(gW, bw)
	gX = 2
	lu = base.I32_rem_s(ag, bw)
	if lu != 0 {
		goto fc
	}
	gY = 15
fd:
	if gY&ag != 0 {
		goto fe
	}
	gZ = 25534708
ff:
	lv = *(*int32)(unsafe.Add(a, uint32(li<<(uint(gX)%32)+gZ-4)))
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = base.I64_extend_i32_s(lk + (gK + (gM + (ln + (gS + lo + lp - lj + int32(uint32(lq)>>(uint(ai)%32)) + (gR-gS*bw)>>(uint(ai)%32) + int32(uint32(lr)>>(uint(ai)%32)))) + ls) + (ah-ag)*365) + (gL-gM*gV)>>(uint(ai)%32) + int32(uint32(lt)>>(uint(ai)%32)) + (gJ-gK<<(uint(gX)%32))>>(uint(ai)%32) - lv)
	lw = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	g0 = 1
	lx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lw))), base.Ui32(g0)))
	if lx == g0 {
		goto fg
	}
fh:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	aD = 1
b:
	lz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	g1 = 1
	lA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lz))), base.Ui32(g1)))
	if lA == g1 {
		goto fi
	}
fj:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	g2 = aD
	goto d9
R:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	goto S
eM:
	f9 = 13
	goto eN
eO:
	ay = d - ga
	goto eP
eQ:
	gb = 1
	goto eR
eS:
	gc = 13
	if uint32(gc) < uint32(ae) {
		goto fk
	}
	cv = ae
fl:
	if ay == cv {
		goto fm
	}
	gd = base.B2i32(cv < ay)
fn:
	if gd != 0 {
		goto fo
	}
	ge = -1
fp:
	bo = ge
	goto s
fk:
	cv = ae - gc
	goto fl
fm:
	gd = base.B2i32(uint32(ae) < uint32(d))
	goto fn
fo:
	ge = 1
	goto fp
eT:
	gf = 1
	goto eU
eV:
	cw = g
	goto eW
eY:
	aD = 0
	goto b
eZ:
	if cy < x {
		goto fq
	}
	gk = -1
fr:
	bp = gk
	goto t
fq:
	gk = 1
	goto fr
e0:
	gl = 13
	if gl < aA {
		goto fs
	}
	cz = aA
ft:
	if cz == ay {
		goto fu
	}
	gm = base.B2i32(cz < ay)
fv:
	if gm != 0 {
		goto fw
	}
	gn = -1
fx:
	bp = gn
	goto t
fs:
	cz = aA - gl
	goto ft
fu:
	gm = base.B2i32(aA < d)
	goto fv
fw:
	gn = 1
	goto fx
e1:
	gq = 1
	goto e2
e3:
	kS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gh = cy
	gi = kS
	gj = kT
	af = af - g
	goto eX
e4:
	if g < 0 {
		goto fy
	}
	kW = m.G0
	gs = 16
	bq = kW - gs
	m.G0 = bq
	gt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+8)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(gt+9))))
	m.StepsLeft = b - 1
	Fn347(m, bq+3, kX, kY, f)
	a = m.M
	b = m.StepsLeft
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+15)))
	m.G0 = bq + gs
	cA = af - kZ + 1
fz:
	if az != cu {
		goto fA
	}
	cC = cA
fB:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = az + ad
	mj = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = mj
	m.StepsLeft = b - 1
	E = Fn7812(m, l0, v, h, c - -64, i, 1, bt)
	a = m.M
	b = m.StepsLeft
	if E == bt {
		aD = bt
		goto b
	}
	if g < 0 {
		goto fC
	}
	m.StepsLeft = b - 1
	ld = Fn365(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	le = Fn364(m, E)
	a = m.M
	b = m.StepsLeft
	gF = cC - (le - ld + 1)
fD:
	lf = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gG = 1
	lg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lf))), base.Ui32(gG)))
	if lg == gG {
		goto fE
	}
fF:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	gH = gF
	gI = 0
	goto e5
fy:
	m.StepsLeft = b - 1
	kU = Fn365(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kV = Fn364(m, f)
	a = m.M
	b = m.StepsLeft
	cA = kV - kU + 1 + af
	goto fz
fA:
	cB = ad - g
	gu = cA
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cB
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = br
	mi = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = mi
	gv = 1
	m.StepsLeft = b - 1
	t = Fn7812(m, l0, v, h, c+72, gv, gv, br)
	a = m.M
	b = m.StepsLeft
	if t == br {
		aD = br
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+8)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if gx != k0 {
		goto T
	}
	switch gx - 1 {
	case 0, 2:
		goto fH
	case 1, 3:
		goto fI
	default:
	case 5:
		goto fJ
	case 7:
		goto fK
	}
fL:
	bs = 12
u:
	k6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	gA = 1
	k7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k6))), base.Ui32(gA)))
	if k7 == gA {
		goto fM
	}
fN:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	gB = bs*cu + gu
	gC = cB - g
	if bn+cw+x != gC {
		cB = gC
		gu = gB
		goto fG
	}
	cC = gB
	goto fB
fH:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if k4<<3&8|int32(uint32(k5)>>5) != 0 {
		goto fO
	}
	gz = 12
fP:
	bs = gz
	goto u
T:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525252)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(gw+9))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if k2 != k3 {
		goto T
	}
	goto fL
fJ:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if 6 < uint32(k1) {
		goto fQ
	}
	gy = 12
fR:
	bs = gy
	goto u
fI:
	bs = 13
	goto u
fQ:
	gy = 13
	goto fR
fO:
	gz = 13
	goto fP
fM:
	k8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	Fn349(m, k8)
	a = m.M
	b = m.StepsLeft
	goto fN
fC:
	k9 = m.G0
	gD = 16
	bu = k9 - gD
	m.G0 = bu
	gE = *(*int32)(unsafe.Add(a, uint32(E)+16))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+8)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(gE+9))))
	m.StepsLeft = b - 1
	Fn347(m, bu+3, la, lb, E)
	a = m.M
	b = m.StepsLeft
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+15)))
	m.G0 = bu + gD
	gF = lc + cC - 1
	goto fD
fE:
	lh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = b - 1
	Fn349(m, lh)
	a = m.M
	b = m.StepsLeft
	goto fF
e6:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto e7
e8:
	gN = 3
	goto e9
fa:
	gO = 25534656
	goto fb
fc:
	gY = 3
	goto fd
fe:
	gZ = 25534656
	goto ff
fg:
	ly = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	m.StepsLeft = b - 1
	Fn349(m, ly)
	a = m.M
	b = m.StepsLeft
	goto fh
fi:
	lB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	m.StepsLeft = b - 1
	Fn349(m, lB)
	a = m.M
	b = m.StepsLeft
	goto fj
ea:
	lE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	Fn349(m, lE)
	a = m.M
	b = m.StepsLeft
	goto eb
ec:
	lH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn349(m, lH)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	lK = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn349(m, lK)
	a = m.M
	b = m.StepsLeft
	goto ef
bQ:
	if bz < l {
		goto fS
	}
	g6 = 1
fT:
	u = g6
	goto j
fS:
	g6 = -1
	goto fT
bR:
	if g7 < g8 {
		goto fU
	}
	g9 = 1
fV:
	u = g9
	goto j
fU:
	g9 = -1
	goto fV
bS:
	hc = -1
	goto bT
bU:
	lL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hd = 0
	cG = hd
	hp = lL
	bF = lM
	hq = lN
	cH = hd
	goto cf
bV:
	if bA < P {
		goto fW
	}
	he = -1
fX:
	aG = he
	goto A
fW:
	he = 1
	goto fX
bW:
	hg = 1
	goto bX
bY:
	cD = u
	goto bZ
b0:
	cF = u * -12
	goto b1
b2:
	bC = cE + 1
	bD = aH - 12
	goto B
b3:
	hi = hh * 12
	goto b4
b5:
	hj = 1
	goto b6
b7:
	hk = 1
	goto b8
b9:
	hm = 1
	goto ca
cb:
	hn = u
	goto cc
cd:
	ho = 0
	goto ce
cg:
	hr = 3
	goto ch
ci:
	hs = 25534656
	goto cj
ck:
	hB = 3
	goto cl
cm:
	hD = 25534656
	goto cn
co:
	cK = cJ
	goto cp
cq:
	cL = hE
	goto cr
cs:
	hG = 25534624
	goto ct
cu:
	hI = bF
	goto cv
cw:
	hJ = 1
	goto cx
cy:
	hQ = 7
	hR = base.I32_div_s(cN, hQ)
	hS = cN - hR*hQ
	ig = base.I64_extend_i32_s(hR)
	goto cz
}
func Fn9521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, eM, i, aP, ak, bU, aQ, bV, j, x, eN, eO, eP, d, bW, t int32
	var bX, C, bY, eQ, eR, D, bZ, b0, aR, b1, T, eS, aS, b2, q, b3 int32
	var K, p, al, L, eT, b4, b5, aT, b6, b7, b8, b9, ca, U, eU, aU int32
	var am, N, cb, eV, cc, cd, E, ce, cf, aV, V, eW, aW, cg, ch, ci int32
	var cj, ck, an, cl, e, g, h, cm, eX, aX, cn, u, co, cp, aY, eY int32
	var aZ, cq, cr, a0, cs, ct, cu, cv, cw, eZ, a1, e0, cx, cy, cz, cA int32
	var e1, W, e2, e3, ao, F, a2, a3, a4, cB, cC, e4, e5, cD, e6, cE int32
	var cF, e7, e8, cG, X, ap, cH, e9, cI, fa, cJ, cK, cL, cM, fb, fc int32
	var aq, fd, a5, ar, cN, cO, cP, cQ, fe, ff, fg, fh, cR, a6, fi, a7 int32
	var cS, fj, fk, cT, fl, a8, cU, o, fm, cV, as, fn, fo, Y, cW, a9 int32
	var ba, cX, cY, bb, cZ, Z, bc, fp, fq, c0, fr, fs, ft, fu, c1, c2 int32
	var bd, fv, fw, fx, fy, fz, G, H, c3, at, O, v, fA, fB, au, k int32
	var c4, fC, aa, be, fD, c5, fE, av, bf, bg, fF, fG, c6, c7, bh, c8 int32
	var fH, bi, c9, da, fI, ab, fJ, aw, bj, db, dc, fK, fL, dd, fM, ac int32
	var fN, ax, bk, de, df, fO, fP, dg, fQ, ad, fR, ay, bl, dh, di, fS int32
	var fT, fU, dj, dk, az, aA, fV, dl, f, dm, fW, dn, bm, fX, do, fY int32
	var bn, dp, bo, bp, bq, fZ, f0, dq, dr, f1, br, f2, f3, f4, ds, f5 int32
	var f6, dt, ae, f7, aB, bs, du, dv, f8, f9 int32
	var ga, gb, dw, dx, aC, bt, dy, dz, dA, bu, bv, dB, dC, dD, bw, bx int64
	var dE, dF, dG, by, bz, dH, dI, dJ, bA, bB, dK, gc, aD, af, dL, gd int64
	var aE, dM, dN, dO, bC, dP, dQ, bD, aF, dR, bE, bF, dS, dT, dU, z int64
	var P, n, bG, dV, dW, I, dX, dY, dZ, d0, d1, bH, bI, d2, Q, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, aG, bJ, ed, ee, ef, eg, bK int64
	var eh, ei, ej, ek, bL, aH, bM, el, ag, w, em, ah, en, aI, eo, bN int64
	var ep, aJ, A, r, eq, aK, ai, aL, aM, aj, er, y, es, R, J, et int64
	var s, eu, aN, bO, bP, bQ, ev, ew, ex, B, ey, ge, S, ez, eA, aO int64
	var eB, gf, eC, gg, bR, bS, eD, bT, gh, eE, eF, gi, gj, gk, gl, eG int64
	var eH, l, eI, gm, eJ int64
	var eK, eL float64
	_, _ = eY, e6
	c = 0
	eM = m.G0
	i = eM - 80
	m.G0 = i
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = l1 - aP
	if l1 < ak {
		goto H
	}
	bU = ak
I:
	if 0 < aP {
		goto J
	}
	aQ = ak
K:
	if ak < l1 {
		goto L
	}
	bV = aQ
M:
	if aP < 0 {
		goto N
	}
	j = aQ
O:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 1 {
		goto P
	}
	if 15 < uint32(j) {
		d = c
		goto f
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	d = base.I32_wrap_i64(int64(uint64(ga)>>(uint(base.I64_extend_i32_u(j<<2))%64))) & 15
f:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if bW|base.B2i32(0 < j) != 0 {
		goto Q
	}
	if l3 == 0 {
		goto d
	}
	switch d {
	case 0, 5:
		goto d
	default:
	}
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto d
	}
	bX = -2147483648
	if j == bX {
		goto R
	}
	C = j - 1
S:
	if x != 0 {
		goto T
	}
	if 15 < uint32(C) {
		D = 0
		goto l
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	D = base.I32_wrap_i64(int64(uint64(gb)>>(uint(base.I64_extend_i32_u(C<<2))%64))) & 15
l:
	if bW == 0 {
		goto U
	}
	aS = t - 14
	b2 = 0
	if b2 < aS {
		goto V
	}
	q = b2
W:
	b3 = -2147483646
	if j <= b3 {
		goto X
	}
	K = j
Y:
	p = K - 2
	switch D & 255 {
	case 0:
		goto Z
	default:
	case 4:
		goto aa
	case 5:
		goto ab
	case 9:
		goto ac
	}
	if l3 == 0 {
		goto g
	}
	switch d - 2 {
	case 0, 5:
		goto g
	default:
	}
h:
	aW = 1
	if base.I32_extend8_s(d) < 2 {
		goto ad
	}
	if uint32(d) < 5 {
		goto ae
	}
	if uint32(d) < 7 {
		goto af
	}
	cg = 3
ag:
	e = cg
	g = aW
	h = c
a:
	cm = base.B2i32(3 < uint32(l2))
	if base.B2i32(cm|g == 0)|base.B2i32(C < aS)|cm&h != 0 {
		goto ah
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(a7)
	if a7 < j {
		G = e
		goto e
	}
	if l3 == 0 {
		goto d
	}
	switch d {
	case 0, 5:
		goto d
	default:
		H = e
	}
s:
	c3 = 1
	if uint32((d-8)&255) < 250 {
		O = c3
		v = H
		goto i
	}
	if d != 2 {
		at = H
		goto t
	}
	if H != 3 {
		O = c3
		v = H
		goto i
	}
	at = H
t:
	O = base.B2i32(d == 7) & base.B2i32(at == 3)
	v = at
i:
	fA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fA {
		goto d
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	au = fB & 1
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto m
	case 3:
		k = 0
		goto c
	case 4:
		goto ak
	case 5:
		goto al
	case 6:
		goto am
	default:
	case 8:
		goto an
	case 9:
		goto ao
	case 10:
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65809
d:
	m.G0 = i + 80
	m.StepsLeft = b
	return
H:
	bU = -2147483648
	goto I
J:
	aQ = bU
	goto K
L:
	bV = 2147483647
	goto M
N:
	j = bV
	goto O
P:
	if j < 0 {
		d = c
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eN <= j {
		d = c
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO+j))))
	d = eP
	goto f
R:
	C = bX
	goto S
T:
	bY = 0
	if base.B2i32(C < bY)|base.B2i32(t <= C) != 0 {
		D = bY
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+C))))
	D = eR
	goto l
e:
	if l3 != 0 {
		H = G
		goto s
	}
	O = base.B2i32(d&1 == 0)
	v = G
	goto i
n:
	G = 2
	goto e
U:
	if l3 == 0 {
		goto u
	}
	switch d - 2 {
	case 0, 5:
		goto u
	default:
	}
	bZ = 1
	if base.I32_extend8_s(d) < 2 {
		O = bZ
		v = bZ
		goto i
	}
	if uint32(d) < 5 {
		at = 3
		goto t
	}
	if uint32(d) < 7 {
		goto aq
	}
	b0 = 3
ar:
	H = b0
	goto s
u:
	if base.I32_extend8_s(D) < 5 {
		G = 1
		goto e
	}
	aR = 3
	if D&255 != 5 {
		G = aR
		goto e
	}
	if j < 2 {
		goto n
	}
	b1 = j - 2
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto as
	}
	dx = base.I64_extend_i32_u(b1)
	aC = dx
	bt = dx << 2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 15
	if base.B2i32(int64(uint64(dw)>>(uint(bt)%64))&dy != 0)&base.B2i32(uint64(aC) <= uint64(dy)) != 0 {
		G = aR
		goto e
	}
	if 0 < aC {
		aC = aC - 1
		bt = bt - 4
		goto at
	}
	goto n
aq:
	b0 = 1
	goto ar
as:
	T = b1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T < t {
		goto av
	}
aw:
	if 0 < T {
		T = T - 1
		goto au
	}
	goto n
av:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(dw)))))
	if eS != 0 {
		G = aR
		goto e
	}
	goto aw
V:
	q = aS
	goto W
X:
	K = b3
	goto Y
j:
	cl = 1
	e = cl
	g = cl
	h = an
	goto a
v:
	e = ck
	g = cj
	h = c
	goto a
w:
	cj = am
	ck = 3
	goto v
g:
	ch = 1
	if base.I32_extend8_s(D) < 5 {
		goto ax
	}
	ci = 3
ay:
	cj = ch
	ck = ci
	goto v
ac:
	if l3 == 0 {
		goto x
	}
	switch d - 2 {
	case 0, 5:
		goto g
	default:
		goto h
	case 2, 7:
		goto x
	}
ab:
	if l3 == 0 {
		goto y
	}
	switch d - 2 {
	case 0, 5:
		goto y
	default:
		goto h
	}
aa:
	if l3 == 0 {
		goto z
	}
	switch d - 2 {
	case 0, 5:
		goto z
	default:
		goto h
	}
Z:
	if l3 == 0 {
		goto az
	}
	switch d {
	case 0, 5:
	default:
		goto h
	case 2, 7:
		goto g
	}
az:
	al = 1
	if p < q {
		e = al
		g = c
		h = c
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto aA
	}
	dA = base.I64_extend_i32_u(p)
	b4 = K - 1
	bu = dA
	bv = dA << 2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = 15
	if base.B2i32(int64(uint64(dz)>>(uint(bv)%64))&dB != 0)&base.B2i32(uint64(bu) <= uint64(dB)) != 0 {
		an = c
		goto j
	}
	b5 = b4 - 1
	if q < b5 {
		b4 = b5
		bu = bu - 1
		bv = bv - 4
		goto aB
	}
	e = al
	g = c
	h = c
	goto a
aA:
	L = p
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(L < 0)|base.B2i32(t <= L) != 0 {
		goto A
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(L+base.I32_wrap_i64(dz)))))
	if eT == 0 {
		goto A
	}
	e = al
	g = 1
	h = c
	goto a
aD:
	e = al
	g = c
	h = c
	goto a
A:
	if q < L {
		L = L - 1
		goto aC
	}
	goto aD
z:
	aT = 2
	if p < q {
		goto aE
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto aF
	}
	ca = 1
	if t <= p {
		goto aG
	}
	U = p
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U < 0 {
		an = c
		goto j
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(U+base.I32_wrap_i64(dC)))))
	if eU != 9 {
		an = c
		goto j
	}
	if q < U {
		U = U - 1
		goto aH
	}
	e = aT
	g = ca
	h = 1
	goto a
aE:
	b6 = 1
	e = aT
	g = b6
	h = b6
	goto a
aF:
	dD = base.I64_extend_i32_u(p)
	b7 = K - 1
	bw = dD
	bx = dD << 2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = 15
	if base.B2i32(int64(uint64(dC)>>(uint(bx)%64))&dE != 9)|base.B2i32(uint64(dE) < uint64(bw)) != 0 {
		an = 0
		goto j
	}
	b8 = 1
	b9 = b7 - b8
	if q < b9 {
		b7 = b9
		bw = bw - 1
		bx = bx - 4
		goto aI
	}
	e = aT
	g = 1
	h = b8
	goto a
aG:
	e = 1
	g = ca
	h = c
	goto a
y:
	aU = 2
	am = 1
	if p < q {
		goto aJ
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto aK
	}
	dG = base.I64_extend_i32_u(p)
	cc = K - 1
	by = dG
	bz = dG << 2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 15
	if base.B2i32(int64(uint64(dF)>>(uint(bz)%64))&dH != 0)&base.B2i32(uint64(by) <= uint64(dH)) != 0 {
		goto w
	}
	cd = cc - 1
	if q < cd {
		cc = cd
		by = by - 1
		bz = bz - 4
		goto aL
	}
	e = aU
	g = am
	h = 1
	goto a
aJ:
	e = aU
	g = am
	h = 1
	goto a
aK:
	N = p
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = 0
	if base.B2i32(N < cb)|base.B2i32(t <= N) == cb {
		goto aN
	}
aO:
	if q < N {
		N = N - 1
		goto aM
	}
	e = aU
	g = am
	h = 1
	goto a
aN:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(N+base.I32_wrap_i64(dF)))))
	if eV != 0 {
		goto w
	}
	goto aO
x:
	E = 3
	if p < q {
		e = E
		g = c
		h = c
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto aP
	}
	aV = 1
	if t <= p {
		e = E
		g = aV
		h = c
		goto a
	}
	V = p
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V < 0 {
		e = E
		g = aV
		h = c
		goto a
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(V+base.I32_wrap_i64(dI)))))
	if eW != 9 {
		e = E
		g = aV
		h = c
		goto a
	}
	if q < V {
		V = V - 1
		goto aQ
	}
	e = E
	g = 0
	h = c
	goto a
aP:
	dJ = base.I64_extend_i32_u(p)
	ce = K - 1
	bA = dJ
	bB = dJ << 2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 15
	if base.B2i32(int64(uint64(dI)>>(uint(bB)%64))&dK != 9)|base.B2i32(uint64(dK) < uint64(bA)) != 0 {
		e = E
		g = 1
		h = c
		goto a
	}
	cf = ce - 1
	if q < cf {
		ce = cf
		bA = bA - 1
		bB = bB - 4
		goto aR
	}
	e = E
	g = 0
	h = c
	goto a
ad:
	e = 1
	g = aW
	h = c
	goto a
ae:
	e = 3
	g = aW
	h = c
	goto a
af:
	cg = 1
	goto ag
ax:
	ci = ch
	goto ay
o:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fk == 1 {
		goto aS
	}
aT:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a8
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = S
	cU = i + 32
	o = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fm = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if o <= 16 {
		goto aU
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fn == 0 {
		goto aV
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o <= Y {
		goto aW
	}
	cW = o << 1
	m.StepsLeft = b - 1
	a9 = Fn1061(m, cW)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Y != 0 {
		goto aX
	}
aY:
	cX = o - Y
	if cX != 0 {
		goto aZ
	}
a0:
	if ba != 25542640 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a9
	cY = cW
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cY
aW:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(bb)
	cZ = cU + o
	Z = 0
	bc = cZ - bb
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	c0 = 48
	fr = fq - c0
	*(*uint8)(unsafe.Add(a, uint32(fp+Z))) = uint8(fr)
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+(Z^-2)))))
	fu = ft - c0
	*(*uint8)(unsafe.Add(a, uint32(fs+Z+1))) = uint8(fu)
	c1 = 2
	c2 = bc - c1
	bd = Z + c1
	if o&2147483646 != bd {
		Z = bd
		bc = c2
		goto a4
	}
	if o&bb == 0 {
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	fx = fw - 48
	*(*uint8)(unsafe.Add(a, uint32(fv+bd))) = uint8(fx)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fm - o
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+57)) = uint8(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fz + eX
	m.StepsLeft = b - 1
	Fn9521(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	goto d
a5:
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cS
	fj = 48
	*(*uint16)(unsafe.Add(a, uint32(i)+32)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cS
	goto o
ah:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eK = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	if base.F64_eq(eK, float64(0)) != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 18
	aX = i + 32
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = aX
	gc = *(*int64)(unsafe.Add(a, uint32(i)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = gc
	eL = base.F64_abs(eK)
	cn = i + 16
	u = i + 28
	co = i + 24
	aD = base.I64_reinterpret_f64(eL)
	af = aD & 4503599627370495
	dL = af | 4503599627370496
	cp = base.I32_wrap_i64(int64(uint64(aD)>>52))&2047 - 1075
	gd = *(*int64)(unsafe.Add(a, uint32(cn)))
	aE = aD & 9218868437227405312
	if aE == 0 {
		goto a6
	}
	aY = cp
	dN = dL
a7:
	dO = dN << 11
	eY = base.B2i32(aE == 0)
	if aE == 0 {
		goto a8
	}
	bC = dL
a9:
	dP = 1
	dQ = bC << (uint(dP) % 64)
	if aE == 0 {
		goto ba
	}
	aZ = cp
bb:
	cq = aZ - 1
	cr = cq
	bD = dQ | dP
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = cr - 10
	aF = bD << 10
	if uint64(bD) < 17592186044416 {
		cr = a0
		bD = aF
		goto bc
	}
	if 0 <= aF {
		goto bd
	}
	cu = a0
	bF = aF
be:
	dS = 0
	cv = base.B2i32(af == dS) & base.B2i32(aD&9214364837600034816 != dS)
	if cv != 0 {
		goto bf
	}
	dT = dQ
bg:
	if cv != 0 {
		goto bh
	}
	cw = cq
bi:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	eZ = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-aY), float64(0.30102999566398114))))+347, int32(8))
	a1 = eZ << 4
	dU = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[53])))
	z = 4294967295
	P = dU & z
	n = 32
	bG = int64(uint64(bF) >> (uint(n) % 64))
	dV = P * bG
	dW = int64(uint64(dV) >> (uint(n) % 64))
	I = int64(uint64(dU) >> (uint(n) % 64))
	dX = bF & z
	dY = I * dX
	dZ = int64(uint64(dY) >> (uint(n) % 64))
	d0 = dW + dZ
	d1 = I * bG
	bH = 2147483648
	bI = int64(uint64(dV&z+int64(uint64(dX*P)>>(uint(n)%64))+dY&z+bH) >> (uint(n) % 64))
	d2 = d0 + d1 + bI
	Q = 1
	d3 = (dT - Q) << (uint(base.I64_extend_i32_u(cw-cu)) % 64)
	d4 = int64(uint64(d3) >> (uint(n) % 64))
	d5 = P * d4
	d6 = d3 & z
	d7 = I * d6
	d8 = int64(uint64(d5)>>(uint(n)%64)) + int64(uint64(d7)>>(uint(n)%64))
	d9 = d4 * I
	ea = int64(uint64(d5&z+int64(uint64(d6*P)>>(uint(n)%64))+d7&z+bH) >> (uint(n) % 64))
	eb = d2 - (d8 + d9 + ea)
	ec = 2
	aG = eb + ec
	bJ = d2 + Q
	ed = 4294965248
	ee = dO & ed
	ef = I * ee
	eg = int64(uint64(ef) >> (uint(n) % 64))
	bK = int64(uint64(dO) >> (uint(n) % 64))
	eh = P * bK
	ei = int64(uint64(eh) >> (uint(n) % 64))
	ej = bK * I
	ek = int64(uint64(ef&ed+int64(uint64(ee*P)>>(uint(n)%64))+eh&z+bH) >> (uint(n) % 64))
	bL = bJ - (eg + (ei + ej) + ek)
	aH = bL + Q
	bM = bL - Q
	el = ei + eg + ek
	e0 = int32(*(*int16)(unsafe.Add(a, uint32(a1)+uint32(_consts[54]))))
	cx = aY + e0
	ag = base.I64_extend_i32_u(-53 - cx)
	w = Q << (uint(ag) % 64)
	em = w - Q
	ah = bJ & em
	cy = (cx*1233 + 145494) >> 12
	cz = cy + 1
	cA = base.I32_wrap_i64(int64(uint64(bJ) >> (uint(ag) % 64)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cz<<2)+uint32(_consts[55])))
	if uint32(cA) < uint32(e1) {
		goto bj
	}
	W = cz
bk:
	e2 = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[55])))
	e3 = int32(*(*int16)(unsafe.Add(a, uint32(a1)+uint32(_consts[56]))))
	ao = base.I32_wrap_i64(gd)
	F = e2
	a2 = W
	a3 = 0
	a4 = cA
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 <= 0 {
		goto bm
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(u)))
	cI = base.I32_div_u_s(a4, F)
	fa = cI + 48
	*(*uint8)(unsafe.Add(a, uint32(ao+e9))) = uint8(fa)
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ + 1
	cK = a4 - F*cI
	R = base.I64_extend_i32_u(cK) << (uint(ag) % 64)
	J = R + ah
	if uint64(J) < uint64(aG) {
		goto bn
	}
	fd = base.I32_div_u_s(F, int32(10))
	a5 = fd
	ar = a3
B:
	cN = a2 - 1
	if uint64(aG) <= uint64(J) {
		F = a5
		a2 = cN
		a3 = ar
		a4 = cK
		goto bl
	}
	cO = cN
	cP = ar
bo:
	cQ = 0
	if cP&1 == cQ {
		cR = cQ
		goto bp
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cn)))
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cO - e3 + ff
	fg = *(*int32)(unsafe.Add(a, uint32(u)))
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(fe+fg))) = uint8(fh)
	cR = 1
bp:
	if cR != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aX
	ge = *(*int64)(unsafe.Add(a, uint32(i)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ge
	a6 = 0
	m.StepsLeft = b - 1
	Fn10875(m, eL, a6, a6, i+8, u, co)
	a = m.M
	b = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*uint8)(unsafe.Add(a, uint32(aX+fi))) = uint8(a6)
	goto o
a6:
	dM = base.I64_clz(af)
	aY = -1063 - base.I32_wrap_i64(dM)
	dN = af << (uint(52-(dM^63)) % 64)
	goto a7
a8:
	bC = af
	goto a9
ba:
	aZ = -1074
	goto bb
bd:
	cs = a0
	dR = aF
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = cs - 1
	bE = dR << 1
	if 0 <= bE {
		cs = ct
		dR = bE
		goto bq
	}
	cu = ct
	bF = bE
	goto be
bf:
	dT = bC << 2
	goto bg
bh:
	cw = aZ - 2
	goto bi
bj:
	W = cy
	goto bk
bm:
	en = ah
	aI = 1
	eo = aG
	cB = W >> 31 & W
	cC = a3
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	bN = 10
	ep = en * bN
	e5 = base.I32_wrap_i64(int64(uint64(ep)>>(uint(ag)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(ao+e4))) = uint8(e5)
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cD + 1
	aJ = aI * bN
	A = eo * bN
	r = ep & em
	e6 = base.B2i32(uint64(A) <= uint64(r))
	if uint64(A) <= uint64(r) {
		ap = cC
		goto C
	}
	eq = aJ * bL
	aK = eq + aJ
	cE = base.B2i32(uint64(A-r) < uint64(w))
	if uint64(A-r) < uint64(w) {
		goto bs
	}
	ai = eq - aJ
	if uint64(ai) <= uint64(r) {
		X = cE
		y = r
		goto k
	}
	cF = cD + ao
	aL = r
	aM = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = aL + w
	if base.B2i32(uint64(aj) < uint64(ai))|base.B2i32(uint64(aL+(w-ai)) <= uint64(aM+(ai-r))) == 0 {
		goto bu
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	e8 = e7 - 1
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(e8)
	er = aM + (A - (r + w))
	cG = base.B2i32(uint64(er) < uint64(w))
	if uint64(ai) <= uint64(aj) {
		X = cG
		y = aj
		goto k
	}
	if uint64(w) <= uint64(er) {
		aL = aj
		aM = aM - w
		goto bt
	}
	X = cG
	y = aj
k:
	if base.B2i32(uint64(aK) <= uint64(y))|X == 0 {
		goto bv
	}
bw:
	ap = base.B2i32(uint64(aI*20) <= uint64(y)) & base.B2i32(uint64(y) <= uint64(aI*-40+A))
C:
	cH = cB - 1
	if uint64(A) <= uint64(r) {
		en = r
		aI = aJ
		eo = A
		cB = cH
		cC = ap
		goto br
	}
	cO = cH
	cP = ap
	goto bo
bs:
	X = cE
	y = r
	goto k
bu:
	X = 0
	y = aL
	goto k
bv:
	es = y + w
	if base.B2i32(uint64(es) < uint64(aK))|base.B2i32(uint64(es-aK) < uint64(aK-y)) != 0 {
		ap = 0
		goto C
	}
	goto bw
bn:
	et = aG - J
	s = base.I64_extend_i32_u(F) << (uint(ag) % 64)
	cL = base.B2i32(uint64(et) < uint64(s))
	if uint64(bM) <= uint64(J) {
		aq = cL
		B = J
		goto q
	}
	if uint64(et) < uint64(s) {
		aq = cL
		B = J
		goto q
	}
	cM = cJ + ao
	eu = ah + s
	aN = d0 + bI + d1
	bO = eu
	bP = ah
	bQ = s + (el + ah + I*(bK-bG) - dW - dZ - bI)
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = bO + R
	if base.B2i32(uint64(aN+(0-(el+ej)-J)) < uint64(R+bQ))&base.B2i32(uint64(bM) <= uint64(ev)) != 0 {
		goto by
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	fc = fb - 1
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(fc)
	ew = bP + s
	ex = aN + (2 - (ea + d8 + d9) - (eu + R))
	if uint64(ev) < uint64(bM) {
		goto bz
	}
bA:
	aq = base.B2i32(uint64(ex) < uint64(s))
	B = ew + R
q:
	if base.B2i32(uint64(aH) <= uint64(B))|aq == 0 {
		goto bB
	}
bC:
	a5 = F
	ar = base.B2i32(uint64(B) <= uint64(eb-ec)) & base.B2i32(1 < uint64(B))
	goto B
by:
	aq = 0
	B = bP + R
	goto q
bz:
	if uint64(s) <= uint64(ex) {
		aN = aN - s
		bO = bO + s
		bP = ew
		bQ = s + bQ
		goto bx
	}
	goto bA
bB:
	ey = B + s
	if base.B2i32(uint64(ey) < uint64(aH))|base.B2i32(uint64(ey-aH) < uint64(aH-B)) != 0 {
		a5 = F
		ar = 0
		goto B
	}
	goto bC
aS:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cT != 25542640 {
		goto bD
	}
bE:
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(fl)
	goto aT
bD:
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	goto bE
aU:
	if o <= 0 {
		goto bF
	}
	cV = cU + o
	if o != 1 {
		goto bG
	}
	eD = S
	bT = S
bH:
	gh = int64(*(*int8)(unsafe.Add(a, uint32(cV+(base.I32_wrap_i64(bT)^-1)))))
	eE = (gh-48)<<(uint(bT<<2)%64) | eD
bI:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = eE
	goto p
bF:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto p
bG:
	ez = base.I64_extend_i32_u(o)
	as = cV - 2
	eA = 0
	aO = 4
	eB = S
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int64(*(*int8)(unsafe.Add(a, uint32(as+1))))
	eC = 48
	gg = int64(*(*int8)(unsafe.Add(a, uint32(as))))
	bR = (gf-eC)<<(uint(aO-4)%64) | eA | (gg-eC)<<(uint(aO)%64)
	bS = eB + 2
	if ez&2147483646 != bS {
		as = as - 2
		eA = bR
		aO = aO + 8
		eB = bS
		goto bJ
	}
	if ez&1 == 0 {
		eE = bR
		goto bI
	}
	eD = bR
	bT = bS
	goto bH
aV:
	m.StepsLeft = b - 1
	fo = Fn1063(m, 1, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fo
	cY = o
	goto a3
aX:
	base.MemoryCopy(m, a9, ba, Y)
	goto aY
aZ:
	base.MemoryFill(m, Y+a9, int32(0), cX)
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto a2
c:
	if t <= j {
		goto bK
	}
	if x != 0 {
		goto bL
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(gi) >> (uint(base.I64_extend_i32_u(j<<2)) % 64))
	bh = t
D:
	c8 = bh - j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c8
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fH + j
	bi = c8
bM:
	if l3 != 0 {
		goto bN
	}
	if k != 0 {
		goto r
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d != 9 {
		goto bO
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if dj&1 != 0 {
		az = bi
		eI = eH
		goto E
	}
	l = eH
bP:
	if l&15 != 9 {
		goto bQ
	}
	if l&240 != 144 {
		goto bR
	}
	if l&3840 != 2304 {
		goto bS
	}
	if l&61440 != 36864 {
		goto bT
	}
	if l&983040 != 589824 {
		goto bU
	}
	if l&15728640 != 9437184 {
		goto bV
	}
	if l&251658240 != 150994944 {
		goto bW
	}
	if l&4026531840 != 2415919104 {
		goto bX
	}
	if l&64424509440 != 38654705664 {
		goto bY
	}
	if l&1030792151040 != 618475290624 {
		goto bZ
	}
	if l&16492674416640 != 9895604649984 {
		goto b0
	}
	if l&263882790666240 != 158329674399744 {
		goto b1
	}
	if l&4222124650659840 != 2533274790395904 {
		goto b2
	}
	if l&67553994410557440 != 40532396646334464 {
		goto b3
	}
	if l&1080863910568919040 != 648518346341351424 {
		goto b4
	}
	if l&-1152921504606846976 == -8070450532247928832 {
		goto b5
	}
	dk = 15
b6:
	f = dk
b:
	dm = 0
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fW == 1 {
		goto b7
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(gm) >> (uint(base.I64_extend_i32_u(f<<2)) % 64))
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = f1
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = br - f
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f2 + f
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f3 != 1 {
		goto G
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ds = f4
b8:
	if 0 < ds {
		goto b9
	}
	dt = 1
ca:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < ae {
		goto cb
	}
	m.StepsLeft = b - 1
	aB = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ae != 0 {
		goto cc
	}
cd:
	du = 1 - ae
	if du != 0 {
		goto ce
	}
cf:
	if bs != 25542640 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	dv = aB
ci:
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(f8)
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(dt)
cj:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f9 + 1
r:
	m.StepsLeft = b - 1
	Fn9517(m, l0)
	a = m.M
	b = m.StepsLeft
	goto d
m:
	k = 1
	goto c
ap:
	switch v - 2 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
		k = 1
		goto c
	}
ao:
	switch v - 2 {
	case 0:
		k = au
		goto c
	case 1:
		goto cm
	default:
		goto m
	}
an:
	switch v - 2 {
	case 0:
		goto cn
	case 1:
		goto co
	default:
		k = 1
		goto c
	}
ak:
	switch v - 2 {
	case 0:
		k = O
		goto c
	case 1:
		goto cp
	default:
		goto m
	}
al:
	k = base.B2i32(uint32(v) < 3)
	goto c
am:
	k = base.B2i32(v&2 == 0)
	goto c
aj:
	k = base.B2i32(au == 0)
	goto c
ai:
	k = au
	goto c
cp:
	k = 0
	goto c
co:
	k = 0
	goto c
cn:
	k = O ^ 1
	goto c
cm:
	k = 0
	goto c
cl:
	k = 0
	goto c
ck:
	k = base.B2i32(au == 0)
	goto c
bK:
	if x != 0 {
		goto cq
	}
cr:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eF
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = eF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	bi = aa
	goto bM
cq:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c4 != 25542640 {
		goto cs
	}
ct:
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(fC)
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	goto ct
bL:
	be = 0
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c5 = fD + be
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c5+j))))
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(fE)
	av = be + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av < bf-j {
		be = av
		goto cu
	}
	if bf <= av {
		bh = bf
		goto D
	}
	bg = av
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(fF+bg))) = uint8(fG)
	c6 = bg + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c6 < c7 {
		bg = c6
		goto cv
	}
	bh = c7
	goto D
G:
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = eJ&15 + 1 | eJ&-16
	goto cj
E:
	if az <= 0 {
		goto cw
	}
	aA = 0
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(eI)+aA))))
	if fV != 9 {
		f = aA
		goto b
	}
	dl = aA + 1
	if az != dl {
		aA = dl
		goto cx
	}
	f = az
	goto b
bO:
	if dj&1 == 0 {
		goto G
	}
	ds = bi
	goto b8
bN:
	c9 = base.B2i32(4 < base.I32_extend8_s(d))
	da = k ^ 1
	if c9|da == 0 {
		goto cy
	}
	if da&c9 == 0 {
		goto cz
	}
	dg = 9
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fQ == 1 {
		goto cA
	}
	gl = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(dg) | gl&-16
cB:
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fT != 1 {
		l = eG
		goto bP
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = fU
	eI = eG
	goto E
cy:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fI != 1 {
		gj = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gj & -16
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < ab {
		goto cC
	}
	m.StepsLeft = b - 1
	aw = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ab != 0 {
		goto cD
	}
cE:
	db = 1 - ab
	if db != 0 {
		goto cF
	}
cG:
	if bj != 25542640 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aw
	dc = aw
cJ:
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(fK)
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(fL)
	goto r
cC:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dc = fJ
	goto cJ
cD:
	base.MemoryCopy(m, aw, bj, ab)
	goto cE
cF:
	base.MemoryFill(m, aw+ab, int32(0), db)
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	goto cI
cz:
	dd = 5
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fM == 1 {
		goto cK
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(dd) | gk&-16
cL:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if fP != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	goto d
cK:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < ac {
		goto cM
	}
	m.StepsLeft = b - 1
	ax = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ac != 0 {
		goto cN
	}
cO:
	de = 1 - ac
	if de != 0 {
		goto cP
	}
cQ:
	if bk != 25542640 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax
	df = ax
cT:
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(fO)
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(dd)
	goto cL
cM:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	df = fN
	goto cT
cN:
	base.MemoryCopy(m, ax, bk, ac)
	goto cO
cP:
	base.MemoryFill(m, ax+ac, int32(0), de)
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto cS
cA:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < ad {
		goto cU
	}
	m.StepsLeft = b - 1
	ay = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ad != 0 {
		goto cV
	}
cW:
	dh = 1 - ad
	if dh != 0 {
		goto cX
	}
cY:
	if bl != 25542640 {
		goto cZ
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	di = ay
c1:
	fS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(fS)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dg)
	goto cB
cU:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	di = fR
	goto c1
cV:
	base.MemoryCopy(m, ay, bl, ad)
	goto cW
cX:
	base.MemoryFill(m, ay+ad, int32(0), dh)
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	goto c0
bQ:
	f = 0
	goto b
bR:
	f = 1
	goto b
bS:
	f = 2
	goto b
bT:
	f = 3
	goto b
bU:
	f = 4
	goto b
bV:
	f = 5
	goto b
bW:
	f = 6
	goto b
bX:
	f = 7
	goto b
bY:
	f = 8
	goto b
bZ:
	f = 9
	goto b
b0:
	f = 10
	goto b
b1:
	f = 11
	goto b
b2:
	f = 12
	goto b
b3:
	f = 13
	goto b
b4:
	f = 14
	goto b
b5:
	dk = 16
	goto b6
cw:
	f = 0
	goto b
b7:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f < dn {
		goto c2
	}
	bo = dn
	bp = dm
c3:
	if bo <= bp {
		br = bo
		goto F
	}
	bq = bp
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fZ+bq))) = uint8(f0)
	dq = bq + 1
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dq < dr {
		bq = dq
		goto c4
	}
	br = dr
	goto F
c2:
	bm = dm
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	do = fX + bm
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(do+f))))
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(fY)
	bn = bm + 1
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bn < dp-f {
		bm = bn
		goto c5
	}
	bo = dp
	bp = bn
	goto c3
b9:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	dt = f6 + 1
	goto ca
cb:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dv = f7
	goto ci
cc:
	base.MemoryCopy(m, aB, bs, ae)
	goto cd
ce:
	base.MemoryFill(m, aB+ae, int32(0), du)
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto ch
}
func Fn9679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var du, hb, b, hc, dv, aE, dw, hd, by, he, G, hf, dx, hg, ah, dy int32
	var hh, bz, hi, hj, bA, bB, dz, bC, aF, dA, dB, hk, hl, dC, dD, bD int32
	var r, d, ai, aj, hm, aG, aH, bE, dE, hn, aI, aJ, dF, dG, aK, dH int32
	var dI, bF, dJ, dK, H, dL, ho, dM, dN, bG, dO, aL, aM, aN, aO, dP int32
	var ak, dQ, I, hp, hq, bH, hr, hs, ht, hu, dR, hv, dS, hw, J, hx int32
	var hy, dT, bI, hz, aP, bJ, hA, dU, hB, s, bK, hC, t, hD, hE, bL int32
	var hF, hG, hH, hI, dV, hJ, dW, hK, al, hL, bM, bN, bO, bP, hM, hN int32
	var dX, hO, bQ, dY, hP, dZ, hQ, d0, hR, hS, d1, d2, d3, d4, bR, hT int32
	var d5, am, e, hU, bS, aQ, aR, hV, d6, an, d7, K, hW, hX, bT, hY int32
	var hZ, h0, h1, d8, h2, d9, h3, L, h4, h5, ea, bU, h6, aS, bV, h7 int32
	var eb, h8, u, h9, v, ia, ib, bW, ic, id, ie, ig, ec, ih, ed, ii int32
	var ao, ij, bX, bY, bZ, b0, ik, il, ee, im, b1, ef, in, eg, io, eh int32
	var ip, iq, ei, ej, ek, el, k, ir, em, en, is, w, eo, ep, eq, b2 int32
	var b3, er, it, iu, b4, iv, x, es, et, eu, ev, ew, b5, aT, ex, iw int32
	var aU, ey, ix, b6, ez, eA, eB, aV, iy, iz, aW, aX, b7, ap, b8, eC int32
	var eD, b9, eE, eF, eG, N, eH, iA, eI, eJ, ca, eK, aY, f, aZ, a0 int32
	var a1, eL, aq, eM, O, iB, iC, cb, iD, iE, iF, iG, eN, iH, eO, iI int32
	var P, iJ, iK, eP, cc, iL, a2, cd, iM, eQ, iN, y, ce, iO, z, iP int32
	var iQ, cf, iR, iS, iT, iU, eR, iV, eS, iW, ar, iX, cg, ch, ci, cj int32
	var iY, iZ, eT, i0, ck, eU, i1, eV, i2, eW, i3, i4, eX, eY, eZ, e0 int32
	var cl, i5, e1, cm, i6, a3, a4, e2, e3, a5, Q, e4, e5, cn, as, e6 int32
	var i7, e7, e8, co, e9, a6, g, n, a7, a8, fa, at, fb, R, i8, i9 int32
	var cp, ja, jb, jc, jd, fc, je, fd, jf, S, jg, jh, fe, cq, ji, a9 int32
	var cr, jj, ff, jk, cs, ct, jl, A, jm, jn, cu, jo, jp, jq, jr, fg int32
	var js, fh, jt, au, ju, cv, cw, cx, cy, jv, jw, fi, jx, cz, fj, jy int32
	var fk, jz, fl, jA, jB, fm, fn, fo, fp, cA, jC, fq, fr, cB, fs, ft int32
	var fu, T, fv, jD, fw, fx, cC, fy, ba, bb, bc, bd, fz, av, fA, U int32
	var jE, jF, cD, jG, jH, jI, jJ, fB, jK, fC, jL, V, jM, jN, fD, cE int32
	var jO, be, cF, jP, fE, jQ, B, cG, jR, C, jS, jT, cH, jU, jV, jW int32
	var jX, fF, jY, fG, jZ, aw, j0, cI, cJ, cK, cL, j1, j2, fH, j3, cM int32
	var fI, j4, fJ, j5, fK, j6, j7, fL, fM, fN, fO, cN, j8, fP, bf, j9 int32
	var bg, bh, fQ, fR, bi, W, ka, fS, fT, cO, cP, fU, fV, fW, X, fX int32
	var kb, fY, fZ, cQ, f0, bj, h, o, bk, bl, f1, ax, f2, Y, kc, kd int32
	var cR, ke, kf, kg, kh, f3, ki, f4, kj, Z, kk, kl, f5, cS, km, bm int32
	var cT, kn, f6, ko, cU, cV, kp, D, kq, kr, cW, ks, kt, ku, kv, f7 int32
	var kw, f8, kx, ay, ky, cX, cY, cZ, c0, kz, kA, f9, kB, c1, ga, kC int32
	var gb, kD, gc, kE, kF, gd, ge, gf, gg, c2, kG, gh, aa, i, p, kH int32
	var c3, bn, kI, gi, az, gj, ab, kJ, kK, c4, kL, kM, kN, kO, gk, kP int32
	var gl, kQ, ac, kR, kS, gm, c5, kT, bo, c6, kU, gn, kV, c7, kW, E int32
	var kX, kY, c8, kZ, k0, k1, k2, gp, k3, gq, k4, aA, k5, c9, da, db int32
	var dc, k6, k7, gr, k8, dd, gs, k9, gt, la, gu, lb, lc, gv, gw, gx int32
	var gy, ld, gz, le, l, ad, gA, lf, gB, gC, bp, de, gD, lg, gE, lh int32
	var gF, li, gG, gH, bq, gI, lj, df, lk, br, bs, gJ, gK, bt, ae, gL int32
	var gM, dg, aB, gN, ll, gO, gP, dh, gQ, bu, j, q, bv, bw, gR, aC int32
	var gS, af, lm, ln, di, lo, lp, lq, lr, gT, ls, gU, lt, ag, lu, lv int32
	var gV, dj, lw, bx, dk, lx, gW, ly, dl, dm, lz, F, lA, lB, dn, lC int32
	var lD, lE, lF, gX, lG, gY, lH, aD, lI, do, dp, dq, dr, lJ, lK, gZ int32
	var lL, ds, g0, lM, g1, lN, g2, lO, lP, g3, g4, g5, g6, dt, lQ, g7 int32
	var lR, lS, g8, lT, g9, lU, ha int32
	var lV, lW, lX, lY, lZ, l5 int64
	_, _ = hi, hk
	du = 0
	hb = m.G0
	b = hb - 160
	m.G0 = b
	hc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if du < hc {
		goto a
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	aE = base.I32_extend16_s(dv)
	dw = dv & 17
	if dw != 0 {
		by = du
		goto s
	}
	if aE&2 != 0 {
		goto aq
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	by = hd
s:
	he = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aE < 0 {
		goto ar
	}
	G = aE >> 5
as:
	if G != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
a:
	m.G0 = b + 160
	m.StepsLeft = c
	return
aq:
	by = l1 + 10
	goto s
av:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dx = b + 88
	if dw != 0 {
		ah = 0
		goto t
	}
	if aE&2 != 0 {
		ah = l1 + 10
		goto t
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = hg
t:
	dy = b + 152
	hh = m.G0
	bz = hh - 16
	m.G0 = bz
	base.MemoryFill(m, dy, int32(255), int32(8))
	if G == 0 {
		goto aw
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	m.StepsLeft = c - 1
	bA = Fn8753(m, dx, G+(hj^-1))
	a = m.M
	c = m.StepsLeft
	if G < 2 {
		goto u
	}
	bB = 1
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = 1
	bC = bB + dz
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ah+bB<<(uint(dz)%32)))))
	if 257 <= uint32(aF) {
		goto ay
	}
	if aF < 2 {
		goto az
	}
aA:
	bD = bC
aB:
	if bD < G {
		bB = bD
		goto ax
	}
u:
	m.G0 = bz + 16
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r + 4
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ai <= aj {
		goto aC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(b)+92)))
	if aI < 0 {
		goto aD
	}
	aJ = aI >> 5
aE:
	if aj < aJ {
		goto aF
	}
	dF = aJ
aG:
	dG = 0
	if dG <= aj {
		goto aH
	}
	aK = dG
aI:
	if aI&17 == 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	dL = aK<<1 + b + 94
aL:
	ho = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ho)
	dM = 0
	bG = dM
	dO = dL
	aL = dM
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if aM < 0 {
		goto aN
	}
	aN = aM >> 5
aO:
	switch aN {
	case 0:
		goto c
	case 1:
		goto aP
	default:
	}
	s = 0
	bK = b + 24
	hC = 48
	t = aN - s
	hD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s < hD {
		al = t
		goto k
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)+124))
	bL = hE - t
	if bL < 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = bL
	hF = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = hF + t
	al = bL
k:
	if t <= 0 {
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hL {
		goto c
	}
	bM = 0
	bN = s
	bO = al << 1
	bP = al
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hN != 0 {
		goto aS
	}
	dX = r + 8
aT:
	hO = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(bK)+4)))
	if bQ < 0 {
		goto aU
	}
	dY = bQ >> 5
aV:
	if uint32(bN) < uint32(dY) {
		goto aW
	}
	d0 = 65535
aX:
	*(*uint16)(unsafe.Add(a, uint32(dX+bO))) = uint16(d0)
	hR = *(*int32)(unsafe.Add(a, uint32(d)+84))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hS != 0 {
		goto aY
	}
	d1 = r + 88
aZ:
	*(*uint8)(unsafe.Add(a, uint32(d1+bP))) = uint8(hC)
	d2 = 2
	d3 = 1
	d4 = bN + d3
	if aN != d4 {
		bM = bM + d2
		bN = d4
		bO = bO + d2
		bP = bP + d3
		goto aR
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	if aM&4 == 0 {
		goto v
	}
	bR = aL - 4
	hT = *(*int32)(unsafe.Add(a, uint32(bR)))
	d5 = hT - 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = d5
	if d5 != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn1062(m, bR)
	a = m.M
	c = m.StepsLeft
v:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = am + 4
	hU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bS < 0 {
		goto a0
	}
	aQ = bS >> 5
a1:
	switch aQ {
	case 0:
		goto d
	case 1:
		goto a2
	default:
	}
	u = 0
	h9 = 49
	v = aQ - u
	ia = *(*int32)(unsafe.Add(a, uint32(l4)))
	if u < ia {
		ao = v
		goto l
	}
	ib = *(*int32)(unsafe.Add(a, uint32(e)+124))
	bW = ib - v
	if bW < 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = bW
	ic = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = ic + v
	ao = bW
l:
	if v <= 0 {
		goto d
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ij {
		goto d
	}
	bX = 0
	bY = u
	bZ = ao << 1
	b0 = ao
a4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(e)+4))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if il != 0 {
		goto a5
	}
	ee = am + 8
a6:
	im = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if b1 < 0 {
		goto a7
	}
	ef = b1 >> 5
a8:
	if uint32(bY) < uint32(ef) {
		goto a9
	}
	eh = 65535
ba:
	*(*uint16)(unsafe.Add(a, uint32(ee+bZ))) = uint16(eh)
	ip = *(*int32)(unsafe.Add(a, uint32(e)+84))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iq != 0 {
		goto bb
	}
	ei = am + 88
bc:
	*(*uint8)(unsafe.Add(a, uint32(ei+b0))) = uint8(h9)
	ej = 2
	ek = 1
	el = bY + ek
	if aQ != el {
		bX = bX + ej
		bY = el
		bZ = bZ + ej
		b0 = b0 + ek
		goto a4
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	ir = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	em = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if em < 0 {
		goto bd
	}
	en = em >> 5
be:
	is = *(*int32)(unsafe.Add(a, uint32(l4)))
	if is <= 0 {
		goto bf
	}
bg:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(b)+92)))
	if aW < 0 {
		goto bh
	}
	aX = aW >> 5
bi:
	b7 = aX >> 31 & aX
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aW&17 == 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	eH = b7<<1 + b + 94
bl:
	iA = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(iA)
	eI = 0
	ca = eI
	eK = eH
	aY = eI
bm:
	f = ap + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if aZ < 0 {
		goto bn
	}
	a0 = aZ >> 5
bo:
	switch a0 {
	case 0:
		goto e
	case 1:
		goto bp
	default:
	}
	y = 0
	ce = b + 24
	iO = 48
	z = a0 - y
	iP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if y < iP {
		ar = z
		goto m
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+124))
	cf = iQ - z
	if cf < 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = cf
	iR = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = iR + z
	ar = cf
m:
	if z <= 0 {
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iX {
		goto e
	}
	cg = 0
	ch = y
	ci = ar << 1
	cj = ar
br:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if iZ != 0 {
		goto bs
	}
	eT = ap + 8
bt:
	i0 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(ce)+4)))
	if ck < 0 {
		goto bu
	}
	eU = ck >> 5
bv:
	if uint32(ch) < uint32(eU) {
		goto bw
	}
	eW = 65535
bx:
	*(*uint16)(unsafe.Add(a, uint32(eT+ci))) = uint16(eW)
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i4 != 0 {
		goto by
	}
	eX = ap + 88
bz:
	*(*uint8)(unsafe.Add(a, uint32(eX+cj))) = uint8(iO)
	eY = 2
	eZ = 1
	e0 = ch + eZ
	if a0 != e0 {
		cg = cg + eY
		ch = e0
		ci = ci + eY
		cj = cj + eZ
		goto br
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	if aZ&4 == 0 {
		goto w
	}
	cl = aY - 4
	i5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	e1 = i5 - 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = e1
	if e1 != 0 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, cl)
	a = m.M
	c = m.StepsLeft
w:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+92)))
	if a3 < 0 {
		goto bA
	}
	a4 = a3 >> 5
bB:
	if cm < a4 {
		goto bC
	}
	e2 = a4
bD:
	e3 = 0
	if e3 <= cm {
		goto bE
	}
	a5 = e3
bF:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3&17 == 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	e6 = a5<<1 + b + 94
bI:
	i7 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i7)
	e7 = 0
	co = e7
	e9 = e6
	a6 = e7
bJ:
	g = Q + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	n = *(*int32)(unsafe.Add(a, uint32(Q)+132))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if a7 < 0 {
		goto bK
	}
	a8 = a7 >> 5
bL:
	switch a8 {
	case 0:
		goto f
	case 1:
		goto bM
	default:
	}
	cs = b + 24
	ct = 0
	jl = 48
	A = a8 - ct
	jm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ct < jm {
		au = A
		goto n
	}
	if n != 0 {
		goto x
	}
	jn = *(*int32)(unsafe.Add(a, uint32(g)+124))
	cu = jn - A
	if cu < 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = cu
	jo = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = jo + A
	au = cu
n:
	if A <= 0 {
		goto f
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ju {
		goto f
	}
	cv = 0
	cw = ct
	cx = au << 1
	cy = au
bN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if jw != 0 {
		goto bO
	}
	fi = Q + 8
bP:
	jx = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(cs)+4)))
	if cz < 0 {
		goto bQ
	}
	fj = cz >> 5
bR:
	if uint32(cw) < uint32(fj) {
		goto bS
	}
	fl = 65535
bT:
	*(*uint16)(unsafe.Add(a, uint32(fi+cx))) = uint16(fl)
	jA = *(*int32)(unsafe.Add(a, uint32(g)+84))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if jB != 0 {
		goto bU
	}
	fm = Q + 88
bV:
	*(*uint8)(unsafe.Add(a, uint32(fm+cy))) = uint8(jl)
	fn = 2
	fo = 1
	fp = cw + fo
	if a8 != fp {
		cv = cv + fn
		cw = fp
		cx = cx + fn
		cy = cy + fo
		goto bN
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	if a7&4 == 0 {
		goto b
	}
	cA = a6 - 4
	jC = *(*int32)(unsafe.Add(a, uint32(cA)))
	fq = jC - 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = fq
	if fq != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, cA)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25837860
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if lR&4 == 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g8 = lS - 4
	lT = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = lT - 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	if g9 != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ha = lU - 4
	if ha == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, ha)
	a = m.M
	c = m.StepsLeft
	goto a
ar:
	G = he
	goto as
at:
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if hf == 2 {
		goto av
	}
	goto au
aw:
	m.StepsLeft = c - 1
	hi = Fn8753(m, dx, -1)
	a = m.M
	c = m.StepsLeft
	goto u
ay:
	dA = ah + bC<<1
	dB = aF - 256
	m.StepsLeft = c - 1
	hk = Fn8749(m, bA, dA, 0, dB)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dA
	bD = dB + bC
	goto aB
az:
	hl = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	dC = int32(*(*int16)(unsafe.Add(a, uint32(bA)+4)))
	if dC < 0 {
		goto bW
	}
	dD = dC >> 5
bX:
	*(*int32)(unsafe.Add(a, uint32(dy+aF<<2))) = dD
	goto aA
bW:
	dD = hl
	goto bX
y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fy
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if bb < 0 {
		goto bY
	}
	bc = bb >> 5
bZ:
	switch bc {
	case 0:
		goto g
	case 1:
		goto b0
	default:
	}
	B = 0
	cG = b + 24
	jR = 48
	C = bc - B
	jS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B < jS {
		aw = C
		goto o
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d)+124))
	cH = jT - C
	if cH < 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = cH
	jU = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = jU + C
	aw = cH
o:
	if C <= 0 {
		goto g
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j0 {
		goto g
	}
	cI = 0
	cJ = B
	cK = aw << 1
	cL = aw
b2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j2 != 0 {
		goto b3
	}
	fH = r + 8
b4:
	j3 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(cG)+4)))
	if cM < 0 {
		goto b5
	}
	fI = cM >> 5
b6:
	if uint32(cJ) < uint32(fI) {
		goto b7
	}
	fK = 65535
b8:
	*(*uint16)(unsafe.Add(a, uint32(fH+cK))) = uint16(fK)
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j7 != 0 {
		goto b9
	}
	fL = r + 88
ca:
	*(*uint8)(unsafe.Add(a, uint32(fL+cL))) = uint8(jR)
	fM = 2
	fN = 1
	fO = cJ + fN
	if bc != fO {
		cI = cI + fM
		cJ = fO
		cK = cK + fM
		cL = cL + fN
		goto b2
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	if bb&4 == 0 {
		goto z
	}
	cN = ba - 4
	j8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	fP = j8 - 1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fP
	if fP != 0 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn1062(m, cN)
	a = m.M
	c = m.StepsLeft
z:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(b)+92)))
	if bg < 0 {
		goto cb
	}
	bh = bg >> 5
cc:
	if bf < bh {
		goto cd
	}
	fQ = bh
ce:
	fR = 0
	if fR <= bf {
		goto cf
	}
	bi = fR
cg:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg&17 == 0 {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	fX = bi<<1 + b + 94
cj:
	kb = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(kb)
	fY = 0
	cQ = fY
	f0 = fX
	bj = fY
ck:
	h = W + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f0
	o = *(*int32)(unsafe.Add(a, uint32(W)+132))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if bk < 0 {
		goto cl
	}
	bl = bk >> 5
cm:
	switch bl {
	case 0:
		goto h
	case 1:
		goto cn
	default:
	}
	cU = b + 24
	cV = 0
	kp = 48
	D = bl - cV
	kq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cV < kq {
		ay = D
		goto p
	}
	if o != 0 {
		goto A
	}
	kr = *(*int32)(unsafe.Add(a, uint32(h)+124))
	cW = kr - D
	if cW < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = cW
	ks = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = ks + D
	ay = cW
p:
	if D <= 0 {
		goto h
	}
	ky = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ky {
		goto h
	}
	cX = 0
	cY = cV
	cZ = ay << 1
	c0 = ay
co:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if kA != 0 {
		goto cp
	}
	f9 = W + 8
cq:
	kB = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(cU)+4)))
	if c1 < 0 {
		goto cr
	}
	ga = c1 >> 5
cs:
	if uint32(cY) < uint32(ga) {
		goto ct
	}
	gc = 65535
cu:
	*(*uint16)(unsafe.Add(a, uint32(f9+cZ))) = uint16(gc)
	kE = *(*int32)(unsafe.Add(a, uint32(h)+84))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if kF != 0 {
		goto cv
	}
	gd = W + 88
cw:
	*(*uint8)(unsafe.Add(a, uint32(gd+c0))) = uint8(kp)
	ge = 2
	gf = 1
	gg = cY + gf
	if bl != gg {
		cX = cX + ge
		cY = gg
		cZ = cZ + ge
		c0 = c0 + gf
		goto co
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	if bk&4 == 0 {
		goto B
	}
	c2 = bj - 4
	kG = *(*int32)(unsafe.Add(a, uint32(c2)))
	gh = kG - 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gh
	if gh != 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn1062(m, c2)
	a = m.M
	c = m.StepsLeft
B:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aa + 4
	p = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	kH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if c3 < 0 {
		goto cx
	}
	bn = c3 >> 5
cy:
	switch bn {
	case 0:
		goto i
	case 1:
		goto cz
	default:
	}
	c7 = 0
	kW = 49
	E = bn - c7
	kX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c7 < kX {
		aA = E
		goto q
	}
	if p != 0 {
		goto C
	}
	kY = *(*int32)(unsafe.Add(a, uint32(i)+124))
	c8 = kY - E
	if c8 < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = c8
	kZ = *(*int32)(unsafe.Add(a, uint32(i)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = kZ + E
	aA = c8
q:
	if E <= 0 {
		goto i
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < k5 {
		goto i
	}
	c9 = 0
	da = c7
	db = aA << 1
	dc = aA
cA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if k7 != 0 {
		goto cB
	}
	gr = aa + 8
cC:
	k8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if dd < 0 {
		goto cD
	}
	gs = dd >> 5
cE:
	if uint32(da) < uint32(gs) {
		goto cF
	}
	gu = 65535
cG:
	*(*uint16)(unsafe.Add(a, uint32(gr+db))) = uint16(gu)
	lb = *(*int32)(unsafe.Add(a, uint32(i)+84))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if lc != 0 {
		goto cH
	}
	gv = aa + 88
cI:
	*(*uint8)(unsafe.Add(a, uint32(gv+dc))) = uint8(kW)
	gw = 2
	gx = 1
	gy = da + gx
	if bn != gy {
		c9 = c9 + gw
		da = gy
		db = db + gw
		dc = dc + gx
		goto cA
	}
i:
	ld = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ld {
		goto D
	}
	gz = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	le = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+144))
	gA = *(*int32)(unsafe.Add(a, uint32(l)+280))
	if ad != gA {
		goto cJ
	}
	if ad <= 0 {
		goto E
	}
	gB = ad << 5
	if gB == 0 {
		goto cK
	}
	m.StepsLeft = c - 1
	gC = Fn1061(m, gB)
	a = m.M
	c = m.StepsLeft
	if gC == 0 {
		goto E
	}
	bp = gC
cL:
	de = *(*int32)(unsafe.Add(a, uint32(l)+140))
	gD = ad << 4
	if gD != 0 {
		goto cM
	}
cN:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+148)))
	gE = 0
	if base.B2i32(lg == gE)|base.B2i32(de == 25542640) == gE {
		goto cO
	}
	gF = ad
cP:
	li = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+148)) = uint8(li)
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = ad << 1
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = bp
	gG = gF
	gH = bp
cQ:
	bq = gH + gG<<4
	if gz < 0 {
		goto cR
	}
	gI = gz >> 5
cS:
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = gI
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(bq))) = 4099
	lj = *(*int32)(unsafe.Add(a, uint32(l)+280))
	*(*int32)(unsafe.Add(a, uint32(l)+280)) = lj + 1
D:
	df = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	br = int32(*(*int16)(unsafe.Add(a, uint32(b)+92)))
	if br < 0 {
		goto cT
	}
	bs = br >> 5
cU:
	if df < bs {
		goto cV
	}
	gJ = bs
cW:
	gK = 0
	if gK <= df {
		goto cX
	}
	bt = gK
cY:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if br&17 == 0 {
		goto cZ
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	gN = bt<<1 + b + 94
c1:
	ll = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ll)
	gO = 0
	dh = gO
	gQ = gN
	bu = gO
c2:
	j = ae + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gQ
	q = *(*int32)(unsafe.Add(a, uint32(ae)+132))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if bv < 0 {
		goto c3
	}
	bw = bv >> 5
c4:
	switch bw {
	case 0:
		goto j
	case 1:
		goto c5
	default:
	}
	dl = b + 24
	dm = 0
	lz = 48
	F = bw - dm
	lA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dm < lA {
		aD = F
		goto r
	}
	if q != 0 {
		goto F
	}
	lB = *(*int32)(unsafe.Add(a, uint32(j)+124))
	dn = lB - F
	if dn < 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = dn
	lC = *(*int32)(unsafe.Add(a, uint32(j)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = lC + F
	aD = dn
r:
	if F <= 0 {
		goto j
	}
	lI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lI {
		goto j
	}
	do = 0
	dp = dm
	dq = aD << 1
	dr = aD
c6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if lK != 0 {
		goto c7
	}
	gZ = ae + 8
c8:
	lL = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	ds = int32(*(*int16)(unsafe.Add(a, uint32(dl)+4)))
	if ds < 0 {
		goto c9
	}
	g0 = ds >> 5
da:
	if uint32(dp) < uint32(g0) {
		goto db
	}
	g2 = 65535
dc:
	*(*uint16)(unsafe.Add(a, uint32(gZ+dq))) = uint16(g2)
	lO = *(*int32)(unsafe.Add(a, uint32(j)+84))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if lP != 0 {
		goto dd
	}
	g3 = ae + 88
de:
	*(*uint8)(unsafe.Add(a, uint32(g3+dr))) = uint8(lz)
	g4 = 2
	g5 = 1
	g6 = dp + g5
	if bw != g6 {
		do = do + g4
		dp = g6
		dq = dq + g4
		dr = dr + g5
		goto c6
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	if bv&4 == 0 {
		goto b
	}
	dt = bu - 4
	lQ = *(*int32)(unsafe.Add(a, uint32(dt)))
	g7 = lQ - 1
	*(*int32)(unsafe.Add(a, uint32(dt))) = g7
	if g7 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, dt)
	a = m.M
	c = m.StepsLeft
	goto b
G:
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(fx)
	cC = T
	fy = cB
	ba = cB
	goto y
df:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	fx = 65512
	goto G
H:
	jD = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(jD)
	fw = 0
	cC = fw
	fy = fv
	ba = fw
	goto y
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	cB = fr + bE<<1
	fs = aH - bE
	if ai < fs {
		goto dg
	}
	ft = fs
dh:
	fu = 0
	if fu <= ai {
		goto di
	}
	T = fu
dj:
	if T < 0 {
		fv = cB
		goto H
	}
	if 1023 < uint32(T) {
		goto df
	}
	fx = T<<5 | 8
	goto G
aC:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(b)+92)))
	if aG < 0 {
		goto dk
	}
	aH = aG >> 5
dl:
	bE = aH >> 31 & aH
	if aG&17 == 0 {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	fv = bE<<1 + b + 94
	goto H
dk:
	aH = hm
	goto dl
dm:
	if aG&2 != 0 {
		goto do
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dE != 0 {
		fr = dE
		goto I
	}
	goto dn
do:
	fr = b + 94
	goto I
aD:
	aJ = hn
	goto aE
aF:
	dF = aj
	goto aG
aH:
	aK = dF
	goto aI
J:
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(dN)
	bG = H
	dO = bF
	aL = bF
	goto aM
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	dN = 65512
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	bF = dI + aK<<1
	dJ = ai - aj
	dK = aJ - aK
	if dJ < dK {
		goto dq
	}
	H = dK
dr:
	if H < 0 {
		dL = bF
		goto aL
	}
	if 1023 < uint32(H) {
		goto dp
	}
	dN = H<<5 | 8
	goto J
aJ:
	if aI&2 != 0 {
		goto ds
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dH != 0 {
		dI = dH
		goto K
	}
	goto aK
ds:
	dI = b + 94
	goto K
dq:
	H = dJ
	goto dr
aP:
	aO = 0
	if aM&2 != 0 {
		goto dt
	}
	dP = aL
du:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	dQ = 48
	if uint32(ak) < 65536 {
		goto dv
	}
	I = 2
dw:
	hp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hp {
		goto L
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+124))
	bH = hq - I
	if bH < 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = bH
	hr = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = hr + I
	J = bH
M:
	hx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hx {
		goto L
	}
	hy = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dT != 0 {
		goto dy
	}
	bI = r + 88
dz:
	hz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dT != 0 {
		goto dA
	}
	aP = r + 8
dB:
	if uint32(ak) <= 65535 {
		goto dC
	}
	bJ = 1
	hA = int32(uint32(ak)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aP+J<<(uint(bJ)%32)))) = uint16(hA)
	dU = J + bJ
	hB = ak&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aP+dU<<(uint(bJ)%32)))) = uint16(hB)
	*(*uint8)(unsafe.Add(a, uint32(bI+dU))) = uint8(dQ)
dD:
	*(*uint8)(unsafe.Add(a, uint32(bI+J))) = uint8(dQ)
L:
	goto c
aN:
	aN = bG
	goto aO
dt:
	dP = b + 30
	goto du
dv:
	I = 1
	goto dw
dx:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aO != hs {
		goto dE
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hu != 0 {
		goto dF
	}
	dR = 40
dG:
	hv = *(*int32)(unsafe.Add(a, uint32(d)+124))
	dS = hv + aO
	if !(dR-dS < I) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = aO + I
		J = dS
		goto M
	}
dE:
	m.StepsLeft = c - 1
	hw = Fn9499(m, d, aO, I, l4)
	a = m.M
	c = m.StepsLeft
	J = hw
	goto M
dF:
	dR = ht
	goto dG
dy:
	bI = hy
	goto dz
dA:
	aP = hz
	goto dB
dC:
	*(*uint16)(unsafe.Add(a, uint32(aP+J<<1))) = uint16(ak)
	goto dD
aQ:
	hG = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if s != hG {
		goto dH
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hI != 0 {
		goto dI
	}
	dV = 40
dJ:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+124))
	dW = hJ + s
	if !(dV-dW < t) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = s + t
		al = dW
		goto k
	}
dH:
	m.StepsLeft = c - 1
	hK = Fn9499(m, d, s, t, l4)
	a = m.M
	c = m.StepsLeft
	al = hK
	goto k
dI:
	dV = hH
	goto dJ
aS:
	dX = hM
	goto aT
aU:
	dY = hO
	goto aV
aW:
	hP = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if bQ&2 != 0 {
		goto dK
	}
	dZ = hP
dL:
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(dZ+bM))))
	d0 = hQ
	goto aX
dK:
	dZ = b + 30
	goto dL
aY:
	d1 = hR
	goto aZ
a2:
	aR = 0
	hV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bS&2 != 0 {
		goto dM
	}
	d6 = hV
dN:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	d7 = 49
	if uint32(an) < 65536 {
		goto dO
	}
	K = 2
dP:
	hW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hW {
		goto N
	}
	hX = *(*int32)(unsafe.Add(a, uint32(e)+124))
	bT = hX - K
	if bT < 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = bT
	hY = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = hY + K
	L = bT
O:
	h4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < h4 {
		goto N
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ea != 0 {
		goto dR
	}
	bU = am + 88
dS:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ea != 0 {
		goto dT
	}
	aS = am + 8
dU:
	if uint32(an) <= 65535 {
		goto dV
	}
	bV = 1
	h7 = int32(uint32(an)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aS+L<<(uint(bV)%32)))) = uint16(h7)
	eb = L + bV
	h8 = an&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aS+eb<<(uint(bV)%32)))) = uint16(h8)
	*(*uint8)(unsafe.Add(a, uint32(bU+eb))) = uint8(d7)
dW:
	*(*uint8)(unsafe.Add(a, uint32(bU+L))) = uint8(d7)
N:
	goto d
a0:
	aQ = hU
	goto a1
dM:
	d6 = l2 + 6
	goto dN
dO:
	K = 1
	goto dP
dQ:
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if aR != hZ {
		goto dX
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h1 != 0 {
		goto dY
	}
	d8 = 40
dZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+124))
	d9 = h2 + aR
	if !(d8-d9 < K) {
		*(*int32)(unsafe.Add(a, uint32(e)+128)) = aR + K
		L = d9
		goto O
	}
dX:
	m.StepsLeft = c - 1
	h3 = Fn9499(m, e, aR, K, l4)
	a = m.M
	c = m.StepsLeft
	L = h3
	goto O
dY:
	d8 = h0
	goto dZ
dR:
	bU = h5
	goto dS
dT:
	aS = h6
	goto dU
dV:
	*(*uint16)(unsafe.Add(a, uint32(aS+L<<1))) = uint16(an)
	goto dW
a3:
	id = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if u != id {
		goto d0
	}
	ie = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ig != 0 {
		goto d1
	}
	ec = 40
d2:
	ih = *(*int32)(unsafe.Add(a, uint32(e)+124))
	ed = ih + u
	if !(ec-ed < v) {
		*(*int32)(unsafe.Add(a, uint32(e)+128)) = u + v
		ao = ed
		goto l
	}
d0:
	m.StepsLeft = c - 1
	ii = Fn9499(m, e, u, v, l4)
	a = m.M
	c = m.StepsLeft
	ao = ii
	goto l
d1:
	ec = ie
	goto d2
a5:
	ee = ik
	goto a6
a7:
	ef = im
	goto a8
a9:
	in = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if b1&2 != 0 {
		goto d3
	}
	eg = in
d4:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(eg+bX))))
	eh = io
	goto ba
d3:
	eg = l2 + 6
	goto d4
bb:
	ei = ip
	goto bc
bd:
	en = ir
	goto be
bf:
	w = *(*int32)(unsafe.Add(a, uint32(k)+144))
	eo = *(*int32)(unsafe.Add(a, uint32(k)+280))
	if w == eo {
		goto d5
	}
	x = eo
d6:
	if x <= 0 {
		goto P
	}
	if x&1 != 0 {
		goto d7
	}
	b5 = x
d8:
	if x == 1 {
		goto P
	}
	aT = b5<<4 - 16
	ex = b5 + 2
d9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iw = *(*int32)(unsafe.Add(a, uint32(k)+140))
	aU = iw + aT
	lX = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(aU+24))) = lX
	ey = 16
	lY = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aU+ey))) = lY
	ix = *(*int32)(unsafe.Add(a, uint32(k)+140))
	b6 = ix + aT
	ez = b6 - ey
	lZ = *(*int64)(unsafe.Add(a, uint32(ez)+8))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(ez)))
	*(*int64)(unsafe.Add(a, uint32(b6))) = l5
	eA = 2
	eB = ex - eA
	if eA < eB {
		aT = aT - 32
		ex = eB
		goto d9
	}
P:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+140))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(aV))) = 4099
	iy = *(*int32)(unsafe.Add(a, uint32(k)+280))
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = iy + 1
ea:
	goto bg
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto ea
d5:
	if w <= 0 {
		goto Q
	}
	ep = w << 5
	if ep == 0 {
		goto eb
	}
	m.StepsLeft = c - 1
	eq = Fn1061(m, ep)
	a = m.M
	c = m.StepsLeft
	if eq == 0 {
		goto Q
	}
	b2 = eq
ec:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+140))
	er = w << 4
	if er != 0 {
		goto ed
	}
ee:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(k)+148)))
	if it == 0 {
		b4 = w
		goto R
	}
	if b3 == 25542640 {
		b4 = w
		goto R
	}
	m.StepsLeft = c - 1
	Fn1062(m, b3)
	a = m.M
	c = m.StepsLeft
	iu = *(*int32)(unsafe.Add(a, uint32(k)+280))
	b4 = iu
R:
	iv = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+148)) = uint8(iv)
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = w << 1
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = b2
	x = b4
	goto d6
eb:
	b2 = 25542640
	goto ec
ed:
	base.MemoryCopy(m, b2, b3, er)
	goto ee
d7:
	es = *(*int32)(unsafe.Add(a, uint32(k)+140))
	et = 4
	eu = es + x<<(uint(et)%32)
	ev = x - 1
	ew = es + ev<<(uint(et)%32)
	lV = *(*int64)(unsafe.Add(a, uint32(ew)+8))
	*(*int64)(unsafe.Add(a, uint32(eu)+8)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(ew)))
	*(*int64)(unsafe.Add(a, uint32(eu))) = lW
	b5 = ev
	goto d8
bh:
	aX = iz
	goto bi
S:
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(eJ)
	ca = N
	eK = b9
	aY = b9
	goto bm
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	eJ = 65512
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	b9 = eD + b7<<1
	eE = aX - b7
	if b8 < eE {
		goto eg
	}
	eF = eE
eh:
	eG = 0
	if eG <= b8 {
		goto ei
	}
	N = eG
ej:
	if N < 0 {
		eH = b9
		goto bl
	}
	if 1023 < uint32(N) {
		goto ef
	}
	eJ = N<<5 | 8
	goto S
bj:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aW&2 != 0 {
		goto ek
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eC != 0 {
		eD = eC
		goto T
	}
	goto bk
ek:
	eD = b + 94
	goto T
eg:
	eF = b8
	goto eh
ei:
	N = eF
	goto ej
bp:
	a1 = 0
	if aZ&2 != 0 {
		goto el
	}
	eL = aY
em:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(eL))))
	eM = 48
	if uint32(aq) < 65536 {
		goto en
	}
	O = 2
eo:
	iB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iB {
		goto U
	}
	iC = *(*int32)(unsafe.Add(a, uint32(f)+124))
	cb = iC - O
	if cb < 0 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = cb
	iD = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = iD + O
	P = cb
V:
	iJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iJ {
		goto U
	}
	iK = *(*int32)(unsafe.Add(a, uint32(f)+84))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eP != 0 {
		goto eq
	}
	cc = ap + 88
er:
	iL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eP != 0 {
		goto es
	}
	a2 = ap + 8
et:
	if uint32(aq) <= 65535 {
		goto eu
	}
	cd = 1
	iM = int32(uint32(aq)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(a2+P<<(uint(cd)%32)))) = uint16(iM)
	eQ = P + cd
	iN = aq&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(a2+eQ<<(uint(cd)%32)))) = uint16(iN)
	*(*uint8)(unsafe.Add(a, uint32(cc+eQ))) = uint8(eM)
ev:
	*(*uint8)(unsafe.Add(a, uint32(cc+P))) = uint8(eM)
U:
	goto e
bn:
	a0 = ca
	goto bo
el:
	eL = b + 30
	goto em
en:
	O = 1
	goto eo
ep:
	iE = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if a1 != iE {
		goto ew
	}
	iF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if iG != 0 {
		goto ex
	}
	eN = 40
ey:
	iH = *(*int32)(unsafe.Add(a, uint32(f)+124))
	eO = iH + a1
	if !(eN-eO < O) {
		*(*int32)(unsafe.Add(a, uint32(f)+128)) = a1 + O
		P = eO
		goto V
	}
ew:
	m.StepsLeft = c - 1
	iI = Fn9499(m, f, a1, O, l4)
	a = m.M
	c = m.StepsLeft
	P = iI
	goto V
ex:
	eN = iF
	goto ey
eq:
	cc = iK
	goto er
es:
	a2 = iL
	goto et
eu:
	*(*uint16)(unsafe.Add(a, uint32(a2+P<<1))) = uint16(aq)
	goto ev
bq:
	iS = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if y != iS {
		goto ez
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if iU != 0 {
		goto eA
	}
	eR = 40
eB:
	iV = *(*int32)(unsafe.Add(a, uint32(f)+124))
	eS = iV + y
	if !(eR-eS < z) {
		*(*int32)(unsafe.Add(a, uint32(f)+128)) = y + z
		ar = eS
		goto m
	}
ez:
	m.StepsLeft = c - 1
	iW = Fn9499(m, f, y, z, l4)
	a = m.M
	c = m.StepsLeft
	ar = iW
	goto m
eA:
	eR = iT
	goto eB
bs:
	eT = iY
	goto bt
bu:
	eU = i0
	goto bv
bw:
	i1 = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if ck&2 != 0 {
		goto eC
	}
	eV = i1
eD:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(eV+cg))))
	eW = i2
	goto bx
eC:
	eV = b + 30
	goto eD
by:
	eX = i3
	goto bz
bA:
	a4 = i6
	goto bB
bC:
	e2 = cm
	goto bD
bE:
	a5 = e2
	goto bF
W:
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(e8)
	co = as
	e9 = cn
	a6 = cn
	goto bJ
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	e8 = 65512
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	cn = e5 + a5<<1
	as = a4 - a5
	if as < 0 {
		e6 = cn
		goto bI
	}
	if 1023 < uint32(as) {
		goto eE
	}
	e8 = as<<5 | 8
	goto W
bG:
	if a3&2 != 0 {
		goto eF
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e4 != 0 {
		e5 = e4
		goto X
	}
	goto bH
eF:
	e5 = b + 94
	goto X
bM:
	if a7&2 != 0 {
		goto eG
	}
	fa = a6
eH:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	fb = 48
	if uint32(at) < 65536 {
		goto eI
	}
	R = 2
eJ:
	i8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i8 {
		goto Y
	}
	if n != 0 {
		goto Z
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(g)+124))
	cp = i9 - R
	if cp < 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = cp
	ja = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = ja + R
	S = cp
aa:
	jg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jg {
		goto Y
	}
	jh = *(*int32)(unsafe.Add(a, uint32(g)+84))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fe != 0 {
		goto eK
	}
	cq = Q + 88
eL:
	ji = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if fe != 0 {
		goto eM
	}
	a9 = Q + 8
eN:
	if uint32(at) <= 65535 {
		goto eO
	}
	cr = 1
	jj = int32(uint32(at)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(a9+S<<(uint(cr)%32)))) = uint16(jj)
	ff = S + cr
	jk = at&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(a9+ff<<(uint(cr)%32)))) = uint16(jk)
	*(*uint8)(unsafe.Add(a, uint32(cq+ff))) = uint8(fb)
eP:
	*(*uint8)(unsafe.Add(a, uint32(cq+S))) = uint8(fb)
Y:
	goto f
bK:
	a8 = co
	goto bL
eG:
	fa = b + 30
	goto eH
eI:
	R = 1
	goto eJ
Z:
	jb = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if n != jb {
		goto eQ
	}
	jc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if jd != 0 {
		goto eR
	}
	fc = 40
eS:
	je = *(*int32)(unsafe.Add(a, uint32(g)+124))
	fd = je + n
	if !(fc-fd < R) {
		*(*int32)(unsafe.Add(a, uint32(g)+128)) = n + R
		S = fd
		goto aa
	}
eQ:
	m.StepsLeft = c - 1
	jf = Fn9499(m, g, n, R, l4)
	a = m.M
	c = m.StepsLeft
	S = jf
	goto aa
eR:
	fc = jc
	goto eS
eK:
	cq = jh
	goto eL
eM:
	a9 = ji
	goto eN
eO:
	*(*uint16)(unsafe.Add(a, uint32(a9+S<<1))) = uint16(at)
	goto eP
x:
	jp = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if n != jp {
		goto eT
	}
	jq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if jr != 0 {
		goto eU
	}
	fg = 40
eV:
	js = *(*int32)(unsafe.Add(a, uint32(g)+124))
	fh = js + n
	if !(fg-fh < A) {
		*(*int32)(unsafe.Add(a, uint32(g)+128)) = n + A
		au = fh
		goto n
	}
eT:
	m.StepsLeft = c - 1
	jt = Fn9499(m, g, n, A, l4)
	a = m.M
	c = m.StepsLeft
	au = jt
	goto n
eU:
	fg = jq
	goto eV
bO:
	fi = jv
	goto bP
bQ:
	fj = jx
	goto bR
bS:
	jy = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if cz&2 != 0 {
		goto eW
	}
	fk = jy
eX:
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(fk+cv))))
	fl = jz
	goto bT
eW:
	fk = b + 30
	goto eX
bU:
	fm = jA
	goto bV
dg:
	ft = ai
	goto dh
di:
	T = ft
	goto dj
b0:
	bd = 0
	if bb&2 != 0 {
		goto eY
	}
	fz = ba
eZ:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	fA = 48
	if uint32(av) < 65536 {
		goto e0
	}
	U = 2
e1:
	jE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jE {
		goto ab
	}
	jF = *(*int32)(unsafe.Add(a, uint32(d)+124))
	cD = jF - U
	if cD < 0 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = cD
	jG = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = jG + U
	V = cD
ac:
	jM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jM {
		goto ab
	}
	jN = *(*int32)(unsafe.Add(a, uint32(d)+84))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fD != 0 {
		goto e3
	}
	cE = r + 88
e4:
	jO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fD != 0 {
		goto e5
	}
	be = r + 8
e6:
	if uint32(av) <= 65535 {
		goto e7
	}
	cF = 1
	jP = int32(uint32(av)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(be+V<<(uint(cF)%32)))) = uint16(jP)
	fE = V + cF
	jQ = av&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(be+fE<<(uint(cF)%32)))) = uint16(jQ)
	*(*uint8)(unsafe.Add(a, uint32(cE+fE))) = uint8(fA)
e8:
	*(*uint8)(unsafe.Add(a, uint32(cE+V))) = uint8(fA)
ab:
	goto g
bY:
	bc = cC
	goto bZ
eY:
	fz = b + 30
	goto eZ
e0:
	U = 1
	goto e1
e2:
	jH = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if bd != jH {
		goto e9
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jJ != 0 {
		goto fa
	}
	fB = 40
fb:
	jK = *(*int32)(unsafe.Add(a, uint32(d)+124))
	fC = jK + bd
	if !(fB-fC < U) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = bd + U
		V = fC
		goto ac
	}
e9:
	m.StepsLeft = c - 1
	jL = Fn9499(m, d, bd, U, l4)
	a = m.M
	c = m.StepsLeft
	V = jL
	goto ac
fa:
	fB = jI
	goto fb
e3:
	cE = jN
	goto e4
e5:
	be = jO
	goto e6
e7:
	*(*uint16)(unsafe.Add(a, uint32(be+V<<1))) = uint16(av)
	goto e8
b1:
	jV = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if B != jV {
		goto fc
	}
	jW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jX != 0 {
		goto fd
	}
	fF = 40
fe:
	jY = *(*int32)(unsafe.Add(a, uint32(d)+124))
	fG = jY + B
	if !(fF-fG < C) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = B + C
		aw = fG
		goto o
	}
fc:
	m.StepsLeft = c - 1
	jZ = Fn9499(m, d, B, C, l4)
	a = m.M
	c = m.StepsLeft
	aw = jZ
	goto o
fd:
	fF = jW
	goto fe
b3:
	fH = j1
	goto b4
b5:
	fI = j3
	goto b6
b7:
	j4 = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	if cM&2 != 0 {
		goto ff
	}
	fJ = j4
fg:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(fJ+cI))))
	fK = j5
	goto b8
ff:
	fJ = b + 30
	goto fg
b9:
	fL = j6
	goto ca
cb:
	bh = j9
	goto cc
cd:
	fQ = bf
	goto ce
cf:
	bi = fQ
	goto cg
ad:
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(fZ)
	cQ = X
	f0 = cO
	bj = cO
	goto ck
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	fZ = 65512
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	cO = fT + bi<<1
	cP = ka - bf
	fU = bh - bi
	if cP < fU {
		goto fi
	}
	fV = fU
fj:
	fW = 0
	if fW <= cP {
		goto fk
	}
	X = fW
fl:
	if X < 0 {
		fX = cO
		goto cj
	}
	if 1023 < uint32(X) {
		goto fh
	}
	fZ = X<<5 | 8
	goto ad
ch:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bg&2 != 0 {
		goto fm
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fS != 0 {
		fT = fS
		goto ae
	}
	goto ci
fm:
	fT = b + 94
	goto ae
fi:
	fV = cP
	goto fj
fk:
	X = fV
	goto fl
cn:
	if bk&2 != 0 {
		goto fn
	}
	f1 = bj
fo:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(f1))))
	f2 = 48
	if uint32(ax) < 65536 {
		goto fp
	}
	Y = 2
fq:
	kc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kc {
		goto af
	}
	if o != 0 {
		goto ag
	}
	kd = *(*int32)(unsafe.Add(a, uint32(h)+124))
	cR = kd - Y
	if cR < 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = cR
	ke = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = ke + Y
	Z = cR
ah:
	kk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kk {
		goto af
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)+84))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if f5 != 0 {
		goto fr
	}
	cS = W + 88
fs:
	km = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f5 != 0 {
		goto ft
	}
	bm = W + 8
fu:
	if uint32(ax) <= 65535 {
		goto fv
	}
	cT = 1
	kn = int32(uint32(ax)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(bm+Z<<(uint(cT)%32)))) = uint16(kn)
	f6 = Z + cT
	ko = ax&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(bm+f6<<(uint(cT)%32)))) = uint16(ko)
	*(*uint8)(unsafe.Add(a, uint32(cS+f6))) = uint8(f2)
fw:
	*(*uint8)(unsafe.Add(a, uint32(cS+Z))) = uint8(f2)
af:
	goto h
cl:
	bl = cQ
	goto cm
fn:
	f1 = b + 30
	goto fo
fp:
	Y = 1
	goto fq
ag:
	kf = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != kf {
		goto fx
	}
	kg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if kh != 0 {
		goto fy
	}
	f3 = 40
fz:
	ki = *(*int32)(unsafe.Add(a, uint32(h)+124))
	f4 = ki + o
	if !(f3-f4 < Y) {
		*(*int32)(unsafe.Add(a, uint32(h)+128)) = o + Y
		Z = f4
		goto ah
	}
fx:
	m.StepsLeft = c - 1
	kj = Fn9499(m, h, o, Y, l4)
	a = m.M
	c = m.StepsLeft
	Z = kj
	goto ah
fy:
	f3 = kg
	goto fz
fr:
	cS = kl
	goto fs
ft:
	bm = km
	goto fu
fv:
	*(*uint16)(unsafe.Add(a, uint32(bm+Z<<1))) = uint16(ax)
	goto fw
A:
	kt = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != kt {
		goto fA
	}
	ku = *(*int32)(unsafe.Add(a, uint32(h)+8))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if kv != 0 {
		goto fB
	}
	f7 = 40
fC:
	kw = *(*int32)(unsafe.Add(a, uint32(h)+124))
	f8 = kw + o
	if !(f7-f8 < D) {
		*(*int32)(unsafe.Add(a, uint32(h)+128)) = o + D
		ay = f8
		goto p
	}
fA:
	m.StepsLeft = c - 1
	kx = Fn9499(m, h, o, D, l4)
	a = m.M
	c = m.StepsLeft
	ay = kx
	goto p
fB:
	f7 = ku
	goto fC
cp:
	f9 = kz
	goto cq
cr:
	ga = kB
	goto cs
ct:
	kC = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	if c1&2 != 0 {
		goto fD
	}
	gb = kC
fE:
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(gb+cX))))
	gc = kD
	goto cu
fD:
	gb = b + 30
	goto fE
cv:
	gd = kE
	goto cw
cz:
	kI = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if c3&2 != 0 {
		goto fF
	}
	gi = kI
fG:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
	gj = 49
	if uint32(az) < 65536 {
		goto fH
	}
	ab = 2
fI:
	kJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kJ {
		goto ai
	}
	if p != 0 {
		goto aj
	}
	kK = *(*int32)(unsafe.Add(a, uint32(i)+124))
	c4 = kK - ab
	if c4 < 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = c4
	kL = *(*int32)(unsafe.Add(a, uint32(i)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = kL + ab
	ac = c4
ak:
	kR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kR {
		goto ai
	}
	kS = *(*int32)(unsafe.Add(a, uint32(i)+84))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if gm != 0 {
		goto fJ
	}
	c5 = aa + 88
fK:
	kT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if gm != 0 {
		goto fL
	}
	bo = aa + 8
fM:
	if uint32(az) <= 65535 {
		goto fN
	}
	c6 = 1
	kU = int32(uint32(az)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(bo+ac<<(uint(c6)%32)))) = uint16(kU)
	gn = ac + c6
	kV = az&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(bo+gn<<(uint(c6)%32)))) = uint16(kV)
	*(*uint8)(unsafe.Add(a, uint32(c5+gn))) = uint8(gj)
fO:
	*(*uint8)(unsafe.Add(a, uint32(c5+ac))) = uint8(gj)
ai:
	goto i
cx:
	bn = kH
	goto cy
fF:
	gi = l2 + 6
	goto fG
fH:
	ab = 1
	goto fI
aj:
	kM = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if p != kM {
		goto fP
	}
	kN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if kO != 0 {
		goto fQ
	}
	gk = 40
fR:
	kP = *(*int32)(unsafe.Add(a, uint32(i)+124))
	gl = kP + p
	if !(gk-gl < ab) {
		*(*int32)(unsafe.Add(a, uint32(i)+128)) = p + ab
		ac = gl
		goto ak
	}
fP:
	m.StepsLeft = c - 1
	kQ = Fn9499(m, i, p, ab, l4)
	a = m.M
	c = m.StepsLeft
	ac = kQ
	goto ak
fQ:
	gk = kN
	goto fR
fJ:
	c5 = kS
	goto fK
fL:
	bo = kT
	goto fM
fN:
	*(*uint16)(unsafe.Add(a, uint32(bo+ac<<1))) = uint16(az)
	goto fO
C:
	k0 = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if p != k0 {
		goto fS
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if k2 != 0 {
		goto fT
	}
	gp = 40
fU:
	k3 = *(*int32)(unsafe.Add(a, uint32(i)+124))
	gq = k3 + p
	if !(gp-gq < E) {
		*(*int32)(unsafe.Add(a, uint32(i)+128)) = p + E
		aA = gq
		goto q
	}
fS:
	m.StepsLeft = c - 1
	k4 = Fn9499(m, i, p, E, l4)
	a = m.M
	c = m.StepsLeft
	aA = k4
	goto q
fT:
	gp = k1
	goto fU
cB:
	gr = k6
	goto cC
cD:
	gs = k8
	goto cE
cF:
	k9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dd&2 != 0 {
		goto fV
	}
	gt = k9
fW:
	la = int32(*(*uint16)(unsafe.Add(a, uint32(gt+c9))))
	gu = la
	goto cG
fV:
	gt = l2 + 6
	goto fW
cH:
	gv = lb
	goto cI
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto D
cJ:
	lf = *(*int32)(unsafe.Add(a, uint32(l)+140))
	gG = gA
	gH = lf
	goto cQ
cK:
	bp = 25542640
	goto cL
cM:
	base.MemoryCopy(m, bp, de, gD)
	goto cN
cO:
	m.StepsLeft = c - 1
	Fn1062(m, de)
	a = m.M
	c = m.StepsLeft
	lh = *(*int32)(unsafe.Add(a, uint32(l)+280))
	gF = lh
	goto cP
cR:
	gI = le
	goto cS
cT:
	bs = lk
	goto cU
cV:
	gJ = df
	goto cW
cX:
	bt = gJ
	goto cY
al:
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(gP)
	dh = aB
	gQ = dg
	bu = dg
	goto c2
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	gP = 65512
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25837860
	dg = gM + bt<<1
	aB = bs - bt
	if aB < 0 {
		gN = dg
		goto c1
	}
	if 1023 < uint32(aB) {
		goto fX
	}
	gP = aB<<5 | 8
	goto al
cZ:
	if br&2 != 0 {
		goto fY
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gL != 0 {
		gM = gL
		goto am
	}
	goto c0
fY:
	gM = b + 94
	goto am
c5:
	if bv&2 != 0 {
		goto fZ
	}
	gR = bu
f0:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(gR))))
	gS = 48
	if uint32(aC) < 65536 {
		goto f1
	}
	af = 2
f2:
	lm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lm {
		goto an
	}
	if q != 0 {
		goto ao
	}
	ln = *(*int32)(unsafe.Add(a, uint32(j)+124))
	di = ln - af
	if di < 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = di
	lo = *(*int32)(unsafe.Add(a, uint32(j)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = lo + af
	ag = di
ap:
	lu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lu {
		goto an
	}
	lv = *(*int32)(unsafe.Add(a, uint32(j)+84))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if gV != 0 {
		goto f3
	}
	dj = ae + 88
f4:
	lw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gV != 0 {
		goto f5
	}
	bx = ae + 8
f6:
	if uint32(aC) <= 65535 {
		goto f7
	}
	dk = 1
	lx = int32(uint32(aC)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(bx+ag<<(uint(dk)%32)))) = uint16(lx)
	gW = ag + dk
	ly = aC&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(bx+gW<<(uint(dk)%32)))) = uint16(ly)
	*(*uint8)(unsafe.Add(a, uint32(dj+gW))) = uint8(gS)
f8:
	*(*uint8)(unsafe.Add(a, uint32(dj+ag))) = uint8(gS)
an:
	goto j
c3:
	bw = dh
	goto c4
fZ:
	gR = b + 30
	goto f0
f1:
	af = 1
	goto f2
ao:
	lp = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != lp {
		goto f9
	}
	lq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if lr != 0 {
		goto ga
	}
	gT = 40
gb:
	ls = *(*int32)(unsafe.Add(a, uint32(j)+124))
	gU = ls + q
	if !(gT-gU < af) {
		*(*int32)(unsafe.Add(a, uint32(j)+128)) = q + af
		ag = gU
		goto ap
	}
f9:
	m.StepsLeft = c - 1
	lt = Fn9499(m, j, q, af, l4)
	a = m.M
	c = m.StepsLeft
	ag = lt
	goto ap
ga:
	gT = lq
	goto gb
f3:
	dj = lv
	goto f4
f5:
	bx = lw
	goto f6
f7:
	*(*uint16)(unsafe.Add(a, uint32(bx+ag<<1))) = uint16(aC)
	goto f8
F:
	lD = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if q != lD {
		goto gc
	}
	lE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if lF != 0 {
		goto gd
	}
	gX = 40
ge:
	lG = *(*int32)(unsafe.Add(a, uint32(j)+124))
	gY = lG + q
	if !(gX-gY < F) {
		*(*int32)(unsafe.Add(a, uint32(j)+128)) = q + F
		aD = gY
		goto r
	}
gc:
	m.StepsLeft = c - 1
	lH = Fn9499(m, j, q, F, l4)
	a = m.M
	c = m.StepsLeft
	aD = lH
	goto r
gd:
	gX = lE
	goto ge
c7:
	gZ = lJ
	goto c8
c9:
	g0 = lL
	goto da
db:
	lM = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	if ds&2 != 0 {
		goto gf
	}
	g1 = lM
gg:
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(g1+do))))
	g2 = lN
	goto dc
gf:
	g1 = b + 30
	goto gg
dd:
	g3 = lO
	goto de
}
func Fn10467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, lj, b0, ft, fu, fv, fw, fx, fy, a7, b1, dm, a8, b2, lk, ll int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, E, lw, c, lx, ly, b3 int32
	var lz, lA, lB, lC, o, lD, fz, fA, fB, fC, dn, lE, fD, b4, b5, s int32
	var lF, do, fE, dp, dq, dr, b6, fF, ds, dt, du, i, a9, aE, dv, X int32
	var lG, dw, ba, fG, lH, fH, lI, lJ, dx, lK, lL, lM, lN, lO, fI, fJ int32
	var lP, lQ, lR, lS, fK, lT, lU, b7, dy, Y, lV, fL, fM, lW, Z, dz int32
	var bb, fN, lX, fO, lY, lZ, dA, l5, l6, l7, dB, l8, fP, fQ, l9, ma int32
	var mb, mc, fR, md, me, p, bc, aF, dC, aa, mf, dD, bd, fS, mg, fT int32
	var mh, mi, dE, mj, mk, ml, mm, mn, fU, fV, mo, mp, mq, mr, fW, ms int32
	var mt, mu, fX, F, mv, fY, dF, fZ, dG, f0, f1, b8, mw, f2, dH, f3 int32
	var b9, f4, f5, mx, my, f6, mz, dI, dJ, dK, mA, f7, d, f8, f9, mB int32
	var mC, mD, mE, mF, dL, mG, ca, cb, mH, mI, be, dM, ga, dN, gb, dO int32
	var cc, mJ, mK, bf, dP, gc, dQ, gd, ge, mL, gf, e, mM, mN, gg, mO int32
	var gh, mP, gi, mQ, r, mR, mS, gj, mT, gk, mU, gl, mV, mW, aG, gm int32
	var aH, mX, u, mY, mZ, gn, gp, dR, cd, m0, m1, gq, m2, m3, ax, m4 int32
	var gr, m5, gs, dS, aI, gt, ce, aJ, m6, v, m7, m8, gu, gv, dT, cf int32
	var m9, na, gw, nb, nc, ay, nd, gx, ne, gy, dU, aK, dV, nf, gz, gA int32
	var gB, gC, dW, ng, gD, dX, bg, dY, gE, dZ, d0, d1, cg, gF, d2, d3 int32
	var bh, N, ch, nh, gG, gH, gI, gJ, ni, gK, nj, nk, gL, gM, d4, nl int32
	var nm, gN, gO, d5, nn, gP, bi, no, np, ci, gQ, d6, cj, d7, d8, gR int32
	var gS, d9, gT, gU, gV, gW, gX, gY, nq, gZ, ck, nr, cl, g0, ea, cm int32
	var eb, ec, g1, g2, ed, g3, g4, g5, g6, g7, g8, ns, g9, cn, nt, ha int32
	var ee, nu, nv, nw, aL, nx, ny, ef, eg, hb, nz, hc, co, hd, H, bj int32
	var he, ao, nA, nB, hf, nC, hg, nD, hh, eh, hi, hj, nE, nF, nG, nH int32
	var nI, nJ, hk, nK, hl, nL, hm, nM, nN, hn, nO, ho, nP, hp, nQ, nR int32
	var ei, nS, bk, ej, hq, ek, hr, nT, bl, el, hs, em, ht, hu, hv, nU int32
	var hw, l, nV, hx, hy, O, nW, bm, nX, nY, en, hz, eo, hA, nZ, hB int32
	var n0, n1, n2, n3, n4, hC, n5, n6, n7, n8, n9, oa, al, P, ob, bn int32
	var oc, od, ep, hD, eq, hE, oe, hF, of, og, oh, oi, oj, hG, ok, ol int32
	var om, on, oo, op, f, oq, or, os, hH, hI, ot, cp, bo, er, hJ, ou int32
	var ov, I, aM, hK, es, ow, hL, ox, oy, oz, oA, et, oB, aN, az, hM int32
	var eu, w, cq, oC, cr, oD, oE, bp, oF, oG, oH, oI, oJ, oK, oL, oM int32
	var oN, ab, aO, cs, ap, oO, ct, oP, oQ, bq, oR, oS, oT, oU, oV, oW int32
	var oX, oY, oZ, Q, br, cu, cv, o0, hN, o1, hO, o2, hP, o3, hQ, hR int32
	var o4, o5, hS, o6, hT, o7, hU, o8, o9, hV, pa, hW, pb, hX, ev, hY int32
	var pc, bs, hZ, ew, bt, cw, cx, pd, h0, pe, h1, pf, h2, pg, h3, h4 int32
	var ph, pi, h5, pj, h6, pk, h7, pl, pm, h8, pn, h9, po, ia, ex, ib int32
	var pp, bu, ic, R, pq, bv, pr, ps, ey, id, ez, ie, pt, ig, pu, pv int32
	var pw, px, py, ih, pz, pA, pB, pC, pD, pE, am, ii, cy, pF, ij, eA int32
	var ik, cz, il, im, pG, pH, k, in, pI, pJ, pK, io, ip, pL, cA, bw int32
	var eB, iq, pM, pN, J, aP, ir, eC, pO, is, pP, pQ, pR, pS, eD, pT int32
	var aQ, aA, it, eE, x, cB, pU, cC, pV, pW, bx, pX, pY, pZ, p0, p1 int32
	var p2, p3, p4, p5, ac, aR, cD, aq, p6, cE, p7, p8, by, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, S, bz, cF, cG, qi, iu, qj, iv, qk, iw int32
	var ql, ix, iy, qm, qn, iz, qo, iA, qp, iB, qq, qr, iC, qs, iD, qt int32
	var iE, eF, iF, qu, bA, iG, eG, y, aS, qv, cH, qw, iH, iI, qx, qy int32
	var eH, iJ, qz, aT, iK, iL, qA, eI, j, bB, aU, eJ, ad, qB, eK, bC int32
	var iM, qC, iN, qD, qE, eL, qF, qG, qH, qI, qJ, iO, iP, qK, qL, qM int32
	var qN, iQ, qO, qP, qQ, bD, eM, ae, qR, iR, iS, qS, af, eN, bE, iT int32
	var qT, iU, qU, qV, eO, qW, qX, qY, eP, qZ, iV, iW, q0, q1, q2, q3 int32
	var iX, q4, q5, q, bF, aV, eQ, ag, q6, eR, bG, iY, q7, iZ, q8, q9 int32
	var eS, ra, rb, rc, rd, re, i0, i1, rf, rg, rh, ri, i2, rj, rk, rl int32
	var i3, G, rm, i4, i5, eT, i6, i7, cI, rn, i8, eU, i9, cJ, ja, jb int32
	var ro, rp, eV, rq, jc, n, jd, rr, aB, cK, ar, rs, cL, rt, ru, bH int32
	var rv, rw, rx, ry, rz, rA, rB, rC, rD, ah, rE, as, cM, at, rF, cN int32
	var rG, rH, bI, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, ai, eW, z, aW int32
	var rR, cO, rS, je, jf, rT, rU, eX, jg, rV, aX, jh, cP, an, ji, eY int32
	var rW, eZ, rX, jj, cQ, jk, rY, e0, rZ, cR, r0, r1, cS, e1, jl, cT int32
	var e2, aY, r2, e3, aZ, r3, jm, jn, jo, r4, jp, jq, r5, cU, r6, r7 int32
	var jr, r8, js, r9, jt, sa, sb, ju, sc, jv, sd, jw, jx, cV, se, jy int32
	var e4, jz, cW, jA, jB, sf, sg, sh, si, jC, sj, jD, sk, jE, sl, sm int32
	var jF, sn, jG, so, jH, e5, A, sp, jI, jJ, T, sq, bJ, sr, ss, e6 int32
	var jK, e7, jL, st, jM, su, sv, sw, sx, sy, jN, sz, sA, sB, sC, sD int32
	var sE, g, sF, sG, sH, B, cX, sI, cY, sJ, sK, bK, sL, sM, sN, sO int32
	var sP, sQ, sR, sS, sT, aj, a0, cZ, au, sU, c0, sV, sW, bL, sX, sY int32
	var sZ, s0, s1, s2, s3, s4, s5, U, bM, c1, c2, s6, jO, s7, jP, s8 int32
	var jQ, s9, jR, jS, ta, tb, jT, tc, jU, td, jV, te, tf, jW, tg, jX int32
	var th, jY, e8, jZ, ti, bN, j0, j1, j2, tj, c3, bO, e9, j3, tk, tl int32
	var K, a1, j4, fa, tm, j5, tn, to, tp, tq, fb, tr, a2, aC, j6, fc int32
	var fd, bP, c4, c5, ts, j7, tt, j8, tu, j9, tv, ka, kb, tw, tx, kc int32
	var ty, kd, tz, ke, tA, tB, kf, tC, kg, tD, kh, fe, ki, tE, bQ, kj int32
	var V, tF, bR, tG, tH, ff, kk, fg, kl, tI, km, tJ, tK, tL, tM, tN int32
	var kn, tO, tP, tQ, tR, tS, tT, h, tU, tV, tW, C, c6, tX, c7, tY int32
	var tZ, bS, t0, t1, t2, t3, t4, t5, t6, t7, t8, ak, a3, c8, av, t9 int32
	var c9, ua, ub, bT, uc, ud, ue, uf, ug, uh, ui, uj, uk, W, bU, da int32
	var db, ul, ko, um, kp, un, kq, uo, kr, ks, up, uq, kt, ur, ku, us int32
	var kv, ut, uu, kw, uv, kx, uw, ky, fh, kz, ux, bV, kA, kB, kC, uy int32
	var dc, bW, fi, kD, uz, uA, L, a4, kE, fj, uB, kF, uC, uD, uE, uF int32
	var fk, uG, a5, aD, kG, fl, fm, D, bX, dd, de, uH, kH, uI, kI, uJ int32
	var kJ, uK, kK, kL, uL, uM, kM, uN, kN, uO, kO, uP, uQ, kP, uR, kQ int32
	var uS, kR, fn, kS, uT, bY, kT, bZ, a6, uU, uV, kU, uW, kV, uX, kW int32
	var t, df, uY, uZ, kX, u0, kY, u1, kZ, k0, dg, u2, k1, fo, k2, dh int32
	var k3, k4, u3, u4, k5, di, u5, k6, fp, k7, dj, k8, k9, u6, u7, la int32
	var dk, u8, lb, fq, lc, dl, ld, le, u9, va, vb, fr, vc, vd, lf, lg int32
	var ve, vf, lh, vg, vh, vi, li int32
	var fs, vj, vk int64
	var vl float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lm, lp, ls, lv, lK, lN, l5, mj, mm, mH, mJ, qF, qI, qW, ra, rd
	_, _ = r4, r5
	aw = 0
	lj = m.G0
	b0 = lj - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	m.StepsLeft = b - 1
	ft = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	if ft != 0 {
		goto bI
	}
	fu = aw
bJ:
	m.StepsLeft = b - 1
	Fn8478(m, l0+8, ft+fu+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fv = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	if fv != 0 {
		goto bK
	}
	fx = fw
bL:
	fy = 4
	m.StepsLeft = b - 1
	Fn8478(m, l0+44, fv+fx+fy)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 1099511627776
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = fs
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 25543456
	b1 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(b1)
	dm = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = dm
	*(*uint16)(unsafe.Add(a, uint32(l0)+160)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dm
	*(*uint16)(unsafe.Add(a, uint32(l0)+96)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25903172
	m.StepsLeft = b - 1
	Fn8478(m, l0+288, l3+fy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = fs
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = fs
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = a7
	a8 = 1
	b2 = b0 + 12
	lk = *(*int32)(unsafe.Add(a, uint32(l0)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+108))
	m.StepsLeft = b - 1
	lm = m.T0[ll].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a7, a8, b2)
	a = m.M
	b = m.StepsLeft
	ln = *(*int32)(unsafe.Add(a, uint32(l0)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+108))
	m.StepsLeft = b - 1
	lp = m.T0[lo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a8, a8, b2)
	a = m.M
	b = m.StepsLeft
	lq = *(*int32)(unsafe.Add(a, uint32(l0)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+108))
	m.StepsLeft = b - 1
	ls = m.T0[lr].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b1, a8, b2)
	a = m.M
	b = m.StepsLeft
	lt = *(*int32)(unsafe.Add(a, uint32(l0)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+108))
	m.StepsLeft = b - 1
	lv = m.T0[lu].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, a8, b2)
	a = m.M
	b = m.StepsLeft
	E = l0 + 284
	lw = m.G0
	c = lw - 432
	m.G0 = c
	lx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a7 < lx {
		goto v
	}
	m.StepsLeft = b - 1
	ly = Fn10589(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b3 = Fn8961(m, ly, E, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b3
	lz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lz {
		goto v
	}
	if b3 != 0 {
		goto bM
	}
	o = 0
bN:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch lD {
	case 0:
		b4 = 8637602
		goto H
	case 1:
		goto bO
	case 2:
		goto bP
	default:
	}
K:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	fu = 648
	goto bJ
bK:
	fx = 648
	goto bL
v:
	m.G0 = c + 432
	vb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < vb {
		goto aT
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if fr == 0 {
		goto aT
	}
	vc = *(*int32)(unsafe.Add(a, uint32(fr)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+208))
	m.StepsLeft = b - 1
	lf = m.T0[vd].(func(*base.Module, int32) int32)(m, fr)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+352)) = uint8(lf)
	if lf != 0 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = 4503599627370496
	li = -1
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = li
aT:
	m.G0 = b0 + 16
	m.StepsLeft = b
	return l0
bM:
	lA = *(*int32)(unsafe.Add(a, uint32(b3)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+92))
	m.StepsLeft = b - 1
	lC = m.T0[lB].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	b = m.StepsLeft
	o = lC
	goto bN
x:
	if s == 0 {
		goto v
	}
	la = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if la != 0 {
		goto bS
	}
bT:
	fq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	lc = 0
	if base.B2i32(fq == lc)|base.B2i32(fq == 25542640) == lc {
		goto bU
	}
bV:
	dl = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ld = 0
	if base.B2i32(dl == 25542640)|base.B2i32(dl == ld)|base.B2i32(dl == s+20) == ld {
		goto bW
	}
bX:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = le
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = le
	u9 = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if base.B2i32(s == 25542640)|base.B2i32(u9 != 19700503) != 0 {
		goto v
	}
	va = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if va != 19641227 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto v
y:
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k5 != 0 {
		goto bY
	}
bZ:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k7 = 0
	if base.B2i32(fp == k7)|base.B2i32(fp == 25542640) == k7 {
		goto b0
	}
b1:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k8 = 0
	if base.B2i32(dj == 25542640)|base.B2i32(dj == k8)|base.B2i32(dj == d+20) == k8 {
		goto b2
	}
b3:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = k9
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k9
	u6 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(u6 != 19700503) != 0 {
		goto x
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if u7 != 19641227 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto x
I:
	hu = -1
	hv = base.B2i32(l1 == hu)
	if hv|base.B2i32(l2 == hu) == 0 {
		goto b4
	}
	if hv == 0 {
		goto b5
	}
	if l2 != -1 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	bZ = 0
J:
	m.StepsLeft = b - 1
	Fn10463(m, l0, E, l4)
	a = m.M
	b = m.StepsLeft
	t = bZ
z:
	df = c + 352
	*(*int32)(unsafe.Add(a, uint32(df))) = 25837860
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(df)+4)))
	if uY&4 == 0 {
		goto L
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(df)+16))
	kX = uZ - 4
	u0 = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = u0 - 1
	*(*int32)(unsafe.Add(a, uint32(kX))) = kY
	if kY != 0 {
		goto L
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(df)+16))
	kZ = u1 - 4
	if kZ == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, kZ)
	a = m.M
	b = m.StepsLeft
L:
	if t == 0 {
		goto y
	}
	if t == 0 {
		goto M
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if k0 != 0 {
		goto b7
	}
b8:
	fo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	k2 = 0
	if base.B2i32(fo == k2)|base.B2i32(fo == 25542640) == k2 {
		goto b9
	}
ca:
	dh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	k3 = 0
	if base.B2i32(dh == 25542640)|base.B2i32(dh == k3)|base.B2i32(dh == t+20) == k3 {
		goto cb
	}
cc:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = k4
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k4
	u3 = *(*int32)(unsafe.Add(a, uint32(t)+96))
	if base.B2i32(t == 25542640)|base.B2i32(u3 != 19700503) != 0 {
		goto M
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if u4 != 19641227 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
M:
	goto y
A:
	ei = c + 72
	*(*int32)(unsafe.Add(a, uint32(ei))) = 25543456
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+4)))
	if nS != 2 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ei)+28))
	if bk == 0 {
		goto N
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	hq = 0
	if base.B2i32(ej == hq)|base.B2i32(ej == 25542640) == hq {
		goto cd
	}
ce:
	ek = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	hr = 0
	if base.B2i32(ek == hr)|base.B2i32(ek == 25542640) == hr {
		goto cf
	}
cg:
	if bk == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(N))) = 25543456
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if nT != 2 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if bl == 0 {
		goto O
	}
	el = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	hs = 0
	if base.B2i32(el == hs)|base.B2i32(el == 25542640) == hs {
		goto ch
	}
ci:
	em = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ht = 0
	if base.B2i32(em == ht)|base.B2i32(em == 25542640) == ht {
		goto cj
	}
ck:
	if bl == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
O:
	goto I
aU:
	g9 = 0
	cn = c + 348
	nt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if nt <= g9 {
		goto cl
	}
cm:
	aL = 0
aV:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if nx <= 0 {
		goto cn
	}
	if aL == 0 {
		goto A
	}
co:
	nQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	m.StepsLeft = b - 1
	m.T0[nR].(func(*base.Module, int32))(m, aL)
	a = m.M
	b = m.StepsLeft
	goto A
P:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if g0 == 0 {
		goto cp
	}
	ea = ck + 1
	cm = cl
	eb = 11
	ec = g0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = 0
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if base.B2i32(eb == g1)|(base.B2i32(ec != g2)|base.B2i32(g2 == g1)) != 0 {
		g5 = cm
		g6 = ec
		goto cr
	}
	ed = 1
	g3 = cm + ed
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if g4 != 0 {
		ea = ea + ed
		cm = g3
		eb = eb - ed
		ec = g4
		goto cq
	}
	g5 = g3
	g6 = 0
cr:
	g7 = g5
	g8 = g6
cs:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if base.B2i32(g8-ns == 0)&(dV^-1) != 0 {
		goto A
	}
	goto aU
ct:
	cl = c + 77
	goto P
H:
	b5 = 0
	m.StepsLeft = b - 1
	s = Fn8848(m, b5, b5, b4, b5, l4)
	a = m.M
	b = m.StepsLeft
	lF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b5 < lF {
		goto x
	}
	if o == 0 {
		goto aW
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if base.B2i32(do == 0)|base.B2i32(do != fE) != 0 {
		ds = do
		dt = fE
		goto aX
	}
	dp = o + 1
	dq = 8477200
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if b6 == 0 {
		ds = b6
		dt = dr
		goto aX
	}
	fF = 1
	if b6 == dr {
		dp = dp + fF
		dq = dq + fF
		goto cu
	}
	ds = b6
	dt = dr
aX:
	if ds-dt == 0 {
		goto aW
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = du
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(du)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c + 145
	i = c + 136
	a9 = 8579076
	aE = 9
	dv = m.G0
	X = dv + -64
	m.G0 = X
	lG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if du < lG {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+52))
	fG = dw + ba
	if fG == a9 {
		goto cv
	}
	if base.B2i32(uint32(a9) < uint32(dw))|base.B2i32(uint32(fG) <= uint32(a9)) != 0 {
		goto aY
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aE < lJ-ba {
		goto aY
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = dx
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(X)+16)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dv + -47
	m.StepsLeft = b - 1
	lK = Fn8440(m, dv+-56, a9, aE, l4)
	a = m.M
	b = m.StepsLeft
	lL = *(*int32)(unsafe.Add(a, uint32(X)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(X)+60))
	m.StepsLeft = b - 1
	lN = Fn8440(m, i, lL, lM, l4)
	a = m.M
	b = m.StepsLeft
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if lO == dx {
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if fI == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, fI)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = X - -64
	m.StepsLeft = b - 1
	b7 = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	dy = m.G0
	Y = dy + -64
	m.G0 = Y
	lV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lV {
		p = i
		goto a
	}
	fL = 0
	if o|base.B2i32(b7 == fL) != 0 {
		goto cw
	}
	fM = fL
cx:
	if fM == 0 {
		goto cy
	}
	if b7 < 0 {
		goto cz
	}
	Z = b7
cA:
	if Z <= 0 {
		p = i
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+52))
	fN = dz + bb
	if fN == o {
		goto cB
	}
	if base.B2i32(uint32(o) < uint32(dz))|base.B2i32(uint32(fN) <= uint32(o)) != 0 {
		goto aZ
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Z < lZ-bb {
		goto aZ
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+60)) = dA
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Y)+16)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dy + -47
	m.StepsLeft = b - 1
	l5 = Fn8440(m, dy+-56, o, Z, l4)
	a = m.M
	b = m.StepsLeft
	l6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	m.StepsLeft = b - 1
	dB = Fn8440(m, i, l6, l7, l4)
	a = m.M
	b = m.StepsLeft
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if l8 == dA {
		p = dB
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fP == 25542640 {
		p = dB
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, fP)
	a = m.M
	b = m.StepsLeft
	p = dB
a:
	m.G0 = Y - -64
	bc = 8440308
	aF = 17
	dC = m.G0
	aa = dC + -64
	m.G0 = aa
	mf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < mf {
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+52))
	fS = dD + bd
	if fS == bc {
		goto cC
	}
	if base.B2i32(uint32(bc) < uint32(dD))|base.B2i32(uint32(fS) <= uint32(bc)) != 0 {
		goto a0
	}
	mi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aF < mi-bd {
		goto a0
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+60)) = dE
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dC + -47
	m.StepsLeft = b - 1
	mj = Fn8440(m, dC+-56, bc, aF, l4)
	a = m.M
	b = m.StepsLeft
	mk = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	m.StepsLeft = b - 1
	mm = Fn8440(m, p, mk, ml, l4)
	a = m.M
	b = m.StepsLeft
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if mn == dE {
		goto s
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if fU == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, fU)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = aa - -64
	mu = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fX = 0
	m.StepsLeft = b - 1
	F = Fn8850(m, s, mu, fX, l4)
	a = m.M
	b = m.StepsLeft
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if mv == fX {
		goto a1
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if fY == 25542640 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, fY)
	a = m.M
	b = m.StepsLeft
a1:
	dF = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if fZ != 2 {
		goto cD
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = dG
	m.StepsLeft = b - 1
	f0 = Fn8850(m, s, 8440290, dG, l4)
	a = m.M
	b = m.StepsLeft
	if F == dG {
		dI = f0
		dJ = dF
		dK = aw
		goto a2
	}
	if F == 0 {
		goto Q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if f1 != 0 {
		goto cE
	}
cF:
	dH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f3 = 0
	if base.B2i32(dH == f3)|base.B2i32(dH == 25542640) == f3 {
		goto cG
	}
cH:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	f4 = 0
	if base.B2i32(b9 == 25542640)|base.B2i32(b9 == f4)|base.B2i32(b9 == F+20) == f4 {
		goto cI
	}
cJ:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = f5
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = f5
	mx = *(*int32)(unsafe.Add(a, uint32(F)+96))
	if base.B2i32(F == 25542640)|base.B2i32(mx != 19700503) != 0 {
		goto Q
	}
	my = *(*int32)(unsafe.Add(a, uint32(F)+100))
	if my != 19641227 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
Q:
	dI = f0
	dJ = dF
	dK = aw
a2:
	mA = *(*int32)(unsafe.Add(a, uint32(l4)))
	f7 = mA
	d = dI
	f8 = dJ
	f9 = dK
cK:
	if f7 <= 0 {
		goto cL
	}
cM:
	if d != 0 {
		goto y
	}
	goto x
bO:
	b4 = l0 + 303
	goto H
bP:
	fz = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	if fA != 0 {
		b4 = fA
		goto H
	}
	fB = 8637602
	fC = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if fC != 0 {
		goto cN
	}
	dn = fB
cO:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if lE == 64 {
		goto cP
	}
	fD = dn
cQ:
	b4 = fD
	goto H
cN:
	dn = fC
	goto cO
cP:
	fD = fB
	goto cQ
aW:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = f6
	m.StepsLeft = b - 1
	mz = Fn8850(m, s, 8440290, f6, l4)
	a = m.M
	b = m.StepsLeft
	dI = mz
	dJ = aw
	dK = 1
	goto a2
cv:
	lH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(lH-ba <= aE) {
		fH = aE + ba
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = fH
		lI = 0
		*(*uint8)(unsafe.Add(a, uint32(fH+dw))) = uint8(lI)
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto r
aY:
	fJ = 0
	m.StepsLeft = b - 1
	lP = Fn8438(m, i, ba+10, fJ, l4)
	a = m.M
	b = m.StepsLeft
	if lP == fJ {
		goto r
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(i)))
	lR = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, lQ+lR, a9, aE)
	lS = *(*int32)(unsafe.Add(a, uint32(i)+52))
	fK = lS + aE
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = fK
	lT = *(*int32)(unsafe.Add(a, uint32(i)))
	lU = 0
	*(*uint8)(unsafe.Add(a, uint32(lT+fK))) = uint8(lU)
	goto r
cw:
	fM = base.B2i32(-1 <= b7)
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	p = i
	goto a
cz:
	m.StepsLeft = b - 1
	lW = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	Z = lW
	goto cA
cB:
	lX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(lX-bb <= Z) {
		fO = Z + bb
		*(*int32)(unsafe.Add(a, uint32(i)+52)) = fO
		lY = 0
		*(*uint8)(unsafe.Add(a, uint32(fO+dz))) = uint8(lY)
		p = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	p = i
	goto a
aZ:
	fQ = 0
	m.StepsLeft = b - 1
	l9 = Fn8438(m, i, Z+bb+1, fQ, l4)
	a = m.M
	b = m.StepsLeft
	if l9 == fQ {
		p = i
		goto a
	}
	if Z != 0 {
		goto cR
	}
cS:
	mc = *(*int32)(unsafe.Add(a, uint32(i)+52))
	fR = mc + Z
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = fR
	md = *(*int32)(unsafe.Add(a, uint32(i)))
	me = 0
	*(*uint8)(unsafe.Add(a, uint32(md+fR))) = uint8(me)
	p = i
	goto a
cR:
	ma = *(*int32)(unsafe.Add(a, uint32(i)))
	mb = *(*int32)(unsafe.Add(a, uint32(i)+52))
	base.MemoryCopy(m, ma+mb, o, Z)
	goto cS
cC:
	mg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(mg-bd <= aF) {
		fT = aF + bd
		*(*int32)(unsafe.Add(a, uint32(p)+52)) = fT
		mh = 0
		*(*uint8)(unsafe.Add(a, uint32(fT+dD))) = uint8(mh)
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto s
a0:
	fV = 0
	m.StepsLeft = b - 1
	mo = Fn8438(m, p, bd+18, fV, l4)
	a = m.M
	b = m.StepsLeft
	if mo == fV {
		goto s
	}
	mp = *(*int32)(unsafe.Add(a, uint32(p)))
	mq = *(*int32)(unsafe.Add(a, uint32(p)+52))
	base.MemoryCopy(m, mp+mq, bc, aF)
	mr = *(*int32)(unsafe.Add(a, uint32(p)+52))
	fW = mr + aF
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = fW
	ms = *(*int32)(unsafe.Add(a, uint32(p)))
	mt = 0
	*(*uint8)(unsafe.Add(a, uint32(ms+fW))) = uint8(mt)
	goto s
cD:
	f7 = fZ
	d = F
	f8 = dF
	f9 = aw
	goto cK
cE:
	b8 = f1
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b8)+64))
	*(*int32)(unsafe.Add(a, uint32(b8)+64)) = mw - 1
	f2 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if f2 != 0 {
		b8 = f2
		goto cT
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	goto cJ
cU:
	mC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	dL = 0
	mG = m.G0
	ca = mG - 48
	m.G0 = ca
	m.StepsLeft = b - 1
	cb = Fn8485(m, ca+12, mF, dL, dL, dL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mH = Fn8486(m, l0+4, cb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cb))) = 25543456
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+4)))
	if mI != 2 {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	if be == 0 {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ga = 0
	if base.B2i32(dM == ga)|base.B2i32(dM == 25542640) == ga {
		goto cV
	}
cW:
	dN = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gb = 0
	if base.B2i32(dN == gb)|base.B2i32(dN == 25542640) == gb {
		goto cX
	}
cY:
	if be == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
R:
	dO = 0
	m.StepsLeft = b - 1
	cc = Fn8485(m, ca+12, mD, dO, dO, dO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mJ = Fn8486(m, l0+40, cc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cc))) = 25543456
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+4)))
	if mK != 2 {
		goto S
	}
	bf = *(*int32)(unsafe.Add(a, uint32(cc)+28))
	if bf == 0 {
		goto S
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	gc = 0
	if base.B2i32(dP == gc)|base.B2i32(dP == 25542640) == gc {
		goto cZ
	}
c0:
	dQ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gd = 0
	if base.B2i32(dQ == gd)|base.B2i32(dQ == 25542640) == gd {
		goto c1
	}
c2:
	if bf == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = ca + 48
	m.StepsLeft = b - 1
	ge = Fn10403(m, E, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = ge
	mL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < mL {
		goto y
	}
	if ge == 0 {
		goto c3
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = gf
	e = l0 + 156
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if mM&4 == gf {
		goto T
	}
	mN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gg = mN - 4
	mO = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = mO - 1
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	if gh != 0 {
		goto T
	}
	mP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gi = mP - 4
	if gi == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, gi)
	a = m.M
	b = m.StepsLeft
T:
	mQ = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mQ)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	r = l0 + 220
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if mR&4 == 0 {
		goto U
	}
	mS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gj = mS - 4
	mT = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = mT - 1
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	if gk != 0 {
		goto U
	}
	mU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gl = mU - 4
	if gl == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, gl)
	a = m.M
	b = m.StepsLeft
U:
	mV = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(mV)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	mW = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+356)) = uint16(mW)
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 25837860
	if 3 < uint32(l1) {
		goto I
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = aG
	gm = 8492283
	aH = c + 424
	mX = m.G0
	u = mX - 48
	m.G0 = u
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch mY {
	case 0:
		dR = 8637602
		goto V
	case 1:
		goto c4
	case 2:
		goto c5
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	if d != 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto cM
c6:
	mB = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 8 < mB {
		goto cU
	}
	goto c7
cV:
	m.StepsLeft = b - 1
	Fn1062(m, dM)
	a = m.M
	b = m.StepsLeft
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn1062(m, dN)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1062(m, dP)
	a = m.M
	b = m.StepsLeft
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto y
a3:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch nf {
	case 0:
		dX = 8637602
		goto W
	case 1:
		goto c8
	case 2:
		goto c9
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
da:
	if aI <= 0 {
		goto db
	}
dc:
	dV = 1
	goto a3
V:
	cd = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cd < m0 {
		aI = cd
		goto B
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if m1 != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 1
	aI = cd
B:
	m.G0 = u + 48
	goto da
c4:
	dR = l0 + 303
	goto V
c5:
	mZ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	gn = *(*int32)(unsafe.Add(a, uint32(mZ)+4))
	if gn != 0 {
		goto de
	}
	gp = 8637602
df:
	dR = gp
	goto V
de:
	gp = gn
	goto df
dd:
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 25543348
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(gq)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = gq
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = gm
	m.StepsLeft = b - 1
	m2 = Fn1018(m, gm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = m2
	vj = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = vj
	m.StepsLeft = b - 1
	Fn8629(m, dR, u+8, u+16, aH)
	a = m.M
	b = m.StepsLeft
	m3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 0 < m3 {
		aI = cd
		goto B
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+32))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+36)))
	if m4 != 0 {
		dS = 15
		goto a4
	}
	if ax < 0 {
		aI = ax
		goto B
	}
	if ax < aG {
		goto dg
	}
	if ax == aG {
		goto dh
	}
	gs = 15
di:
	dS = gs
a4:
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS
	aI = ax
	goto B
dg:
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+aG))) = uint8(gr)
	m5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if m5 == -124 {
		dS = gr
		goto a4
	}
	aI = ax
	goto B
dh:
	gs = -124
	goto di
db:
	gt = 8435058
	ce = 0
	aJ = c + 420
	m6 = m.G0
	v = m6 - 48
	m.G0 = v
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch m7 {
	case 0:
		dT = 8637602
		goto X
	case 1:
		goto dj
	case 2:
		goto dk
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	if aK <= 0 {
		dV = aw
		goto a3
	}
	goto dc
X:
	cf = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cf < m9 {
		aK = cf
		goto C
	}
	na = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if na != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 1
	aK = cf
C:
	m.G0 = v + 48
	goto dl
dj:
	dT = l0 + 303
	goto X
dk:
	m8 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(m8)+4))
	if gu != 0 {
		goto dn
	}
	gv = 8637602
do:
	dT = gv
	goto X
dn:
	gv = gu
	goto do
dm:
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ce
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 25543348
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(gw)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = gw
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = gt
	m.StepsLeft = b - 1
	nb = Fn1018(m, gt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = nb
	vk = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = vk
	m.StepsLeft = b - 1
	Fn8629(m, dT, v+8, v+16, aJ)
	a = m.M
	b = m.StepsLeft
	nc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 0 < nc {
		aK = cf
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+32))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	if nd != 0 {
		dU = 15
		goto a5
	}
	if ay < 0 {
		aK = ay
		goto C
	}
	if ay < ce {
		goto dp
	}
	if ay == ce {
		goto dq
	}
	gy = 15
dr:
	dU = gy
a5:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	aK = ay
	goto C
dp:
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+ce))) = uint8(gx)
	ne = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if ne == -124 {
		dU = gx
		goto a5
	}
	aK = ay
	goto C
dq:
	gy = -124
	goto dr
a6:
	if bg == 0 {
		goto I
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if base.B2i32(dY == 0)|base.B2i32(dY != gE) != 0 {
		d2 = dY
		d3 = gE
		goto a7
	}
	dZ = bg + 1
	d0 = 8522473
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if cg == 0 {
		d2 = cg
		d3 = d1
		goto a7
	}
	gF = 1
	if cg == d1 {
		dZ = dZ + gF
		d0 = d0 + gF
		goto ds
	}
	d2 = cg
	d3 = d1
a7:
	if d2-d3 == 0 {
		goto I
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = bh
	m.StepsLeft = b - 1
	N = Fn8485(m, c+208, bg, bh, bh, bh)
	a = m.M
	b = m.StepsLeft
	ch = c + 72
	nh = *(*int32)(unsafe.Add(a, uint32(c+348)))
	if bh < nh {
		goto dt
	}
	gI = l0 + 40
du:
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ch)+4)) = uint8(gJ)
	*(*int32)(unsafe.Add(a, uint32(ch))) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, c+76, gI+4)
	a = m.M
	b = m.StepsLeft
	if dV == gJ {
		goto dv
	}
dw:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	switch gP {
	case 0:
		bi = 8637602
		goto Y
	case 1:
		goto dx
	case 2:
		goto dy
	default:
		goto K
	}
W:
	bg = dX
	goto a6
c8:
	dX = l0 + 303
	goto W
c9:
	gz = *(*int32)(unsafe.Add(a, uint32(E)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	if gA != 0 {
		dX = gA
		goto W
	}
	gB = 8637602
	gC = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	if gC != 0 {
		goto dz
	}
	dW = gB
dA:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if ng == 64 {
		goto dB
	}
	gD = dW
dC:
	bg = gD
	goto a6
dz:
	dW = gC
	goto dA
dB:
	gD = gB
	goto dC
dt:
	m.StepsLeft = b - 1
	gG = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	if gG != 0 {
		goto dD
	}
	gH = 0
dE:
	gI = gG + gH
	goto du
dD:
	gH = 648
	goto dE
dv:
	ni = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if 0 < ni {
		goto A
	}
	gK = 8637602
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	switch nj {
	case 0:
		d4 = gK
		goto Z
	case 1:
		goto dF
	case 2:
		goto dG
	default:
	}
dH:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	if nn == 0 {
		goto A
	}
	goto dw
aa:
	m.StepsLeft = b - 1
	nn = Fn1015(m, d4, d5)
	a = m.M
	b = m.StepsLeft
	goto dI
dJ:
	d5 = c + 91
	goto aa
Z:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	switch nl {
	case 0:
		d5 = gK
		goto aa
	case 1:
		goto dJ
	case 2:
		goto dK
	default:
		goto dH
	}
dF:
	d4 = N + 19
	goto Z
dG:
	nk = *(*int32)(unsafe.Add(a, uint32(N)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(nk)+4))
	if gL != 0 {
		goto dL
	}
	gM = 8637602
dM:
	d4 = gM
	goto Z
dL:
	gM = gL
	goto dM
dK:
	nm = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(nm)+4))
	if gN != 0 {
		goto dN
	}
	gO = 8637602
dO:
	d5 = gO
	goto aa
dN:
	gO = gN
	goto dO
Y:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if no != 0 {
		goto dP
	}
dQ:
	gZ = 8637602
	switch gP - 1 {
	case 0:
		goto dR
	case 1:
		goto dS
	default:
		ck = gZ
	}
a8:
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	switch nr {
	case 0:
		cl = gZ
		goto P
	case 1:
		goto ct
	case 2:
		goto dT
	default:
		goto K
	}
dx:
	bi = N + 14
	goto Y
dy:
	bi = N + 23
	goto Y
dP:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	switch np {
	case 0:
		ci = 8637602
	case 1:
		goto dU
	case 2:
		goto dV
	default:
		goto K
	}
a9:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if gQ == 0 {
		goto dW
	}
	d6 = bi + 1
	cj = ci
	d7 = 3
	d8 = gQ
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = 0
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if base.B2i32(d7 == gR)|(base.B2i32(d8 != gS)|base.B2i32(gS == gR)) != 0 {
		gV = cj
		gW = d8
		goto dY
	}
	d9 = 1
	gT = cj + d9
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if gU != 0 {
		d6 = d6 + d9
		cj = gT
		d7 = d7 - d9
		d8 = gU
		goto dX
	}
	gV = gT
	gW = 0
dY:
	gX = gV
	gY = gW
dZ:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	if gY-nq != 0 {
		goto aU
	}
	goto dQ
dU:
	ci = c + 86
	goto a9
dV:
	ci = c + 95
	goto a9
dW:
	gX = ci
	gY = 0
	goto dZ
dS:
	ck = N + 5
	goto a8
dR:
	ck = N + 5
	goto a8
dT:
	cl = c + 77
	goto P
cp:
	g7 = cl
	g8 = 0
	goto cs
cl:
	m.StepsLeft = b - 1
	ha = Fn1061(m, 4580)
	a = m.M
	b = m.StepsLeft
	if ha == 0 {
		goto d0
	}
	m.StepsLeft = b - 1
	ee = Fn9275(m, ha, E, cn, 1)
	a = m.M
	b = m.StepsLeft
	nu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if nu <= 0 {
		aL = ee
		goto aV
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ee)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+4))
	m.StepsLeft = b - 1
	m.T0[nw].(func(*base.Module, int32))(m, ee)
	a = m.M
	b = m.StepsLeft
	goto cm
d0:
	*(*int32)(unsafe.Add(a, uint32(cn))) = 7
	aL = 0
	goto aV
cn:
	ny = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(ny)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 25837860
	ef = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[61])))
	eg = g9
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = eg + 2
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(eg+ef))))
	if nz != 0 {
		eg = hb
		goto d1
	}
	hc = 1
	co = (hb - 2) >> (uint(hc) % 32)
	if co <= 1023 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = co
	hd = 65512
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ef
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(hd)
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = co + hc
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ef
	H = c + 284
	bj = c + 136
	he = 0
	m.StepsLeft = b - 1
	Fn9290(m, H, aL, bj, he, c+348)
	a = m.M
	b = m.StepsLeft
	ao = c + 352
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if nA&4 == he {
		goto ab
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	hf = nB - 4
	nC = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = nC - 1
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	if hg != 0 {
		goto ab
	}
	nD = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	hh = nD - 4
	if hh == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, hh)
	a = m.M
	b = m.StepsLeft
ab:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	*(*uint16)(unsafe.Add(a, uint32(ao)+4)) = uint16(eh)
	hi = base.I32_extend16_s(eh)
	if eh&2 != 0 {
		goto d4
	}
	nE = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = nF
	if hi < 0 {
		goto d5
	}
d6:
	nH = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(nH)
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(H))) = 25837860
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if nI&4 == 0 {
		goto ad
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	hk = nJ - 4
	nK = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = nK - 1
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	if hl != 0 {
		goto ad
	}
	nL = *(*int32)(unsafe.Add(a, uint32(H)+16))
	hm = nL - 4
	if hm == 25542640 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, hm)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, uint32(bj))) = 25837860
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	if nM&4 == 0 {
		goto ae
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	hn = nN - 4
	nO = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = nO - 1
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	if ho != 0 {
		goto ae
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	hp = nP - 4
	if hp == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, hp)
	a = m.M
	b = m.StepsLeft
ae:
	goto co
d2:
	hd = co<<5 | 8
	goto d3
d4:
	if ao == H {
		goto ac
	}
	hj = hi >> 5 << 1
	if hj == 0 {
		goto ac
	}
	base.MemoryCopy(m, c+358, c+290, hj)
	goto ac
d5:
	nG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = nG
	goto d6
cd:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	goto ck
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if uU&4 == 0 {
		goto af
	}
	uV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kU = uV - 4
	uW = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = uW - 1
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	if kV != 0 {
		goto af
	}
	uX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kW = uX - 4
	if kW == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, kW)
	a = m.M
	b = m.StepsLeft
af:
	t = a6
	goto z
b4:
	nU = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+288)) = uint16(nU)
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 25837860
	hw = 0
	m.StepsLeft = b - 1
	l = Fn8750(m, c+284, c+352, hw)
	a = m.M
	b = m.StepsLeft
	nV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hx = int32(*(*int16)(unsafe.Add(a, uint32(c)+288)))
	if hx < hw {
		goto d7
	}
	hy = hx >> 5
d8:
	if hy != 0 {
		goto d9
	}
	P = 0
	ob = m.G0
	bn = ob - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = P
	if l4 == P {
		f = P
		goto m
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < oc {
		f = P
		goto m
	}
	if d == 0 {
		goto ea
	}
	if l1 < 0 {
		goto ba
	}
	od = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if od <= l1 {
		goto ba
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+88))
	hD = int32(uint32(ep) >> 28)
	if 14 < uint32(hD) {
		f = P
		goto m
	}
	eq = int32(1) << (uint(hD) % 32)
	if eq&16579 == 0 {
		goto eb
	}
	m.StepsLeft = b - 1
	oi = Fn8839(m, P, d, l4)
	a = m.M
	b = m.StepsLeft
	f = oi
m:
	m.G0 = bn + 16
	oq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < oq {
		a6 = f
		goto w
	}
	if f == 0 {
		goto ec
	}
	or = *(*int32)(unsafe.Add(a, uint32(f)+88))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(or)>>28))+uint32(_consts[62]))))
	switch os {
	case 0:
		goto ed
	default:
		a6 = f
		goto w
	case 8:
		goto ee
	}
bb:
	in = 0
	pI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if in < pI {
		goto ef
	}
	if k == 0 {
		a6 = in
		goto w
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(k)+88))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(pJ)>>28))+uint32(_consts[62]))))
	switch pK {
	case 0:
		goto eg
	default:
		a6 = k
		goto w
	case 8:
		goto eh
	}
d7:
	hy = nV
	goto d8
d9:
	O = 0
	nW = m.G0
	bm = nW - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = O
	if l4 == O {
		al = O
		goto n
	}
	nX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < nX {
		al = O
		goto n
	}
	if d == 0 {
		goto ei
	}
	if l2 < 0 {
		goto bc
	}
	nY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if nY <= l2 {
		goto bc
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+88))
	hz = int32(uint32(en) >> 28)
	if 14 < uint32(hz) {
		al = O
		goto n
	}
	eo = int32(1) << (uint(hz) % 32)
	if eo&16579 == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	n3 = Fn8839(m, O, d, l4)
	a = m.M
	b = m.StepsLeft
	al = n3
n:
	m.G0 = bm + 16
	k = al
	goto bb
ei:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	al = O
	goto n
bc:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	al = O
	goto n
ek:
	n4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hC = 12
	m.StepsLeft = b - 1
	n5 = Fn8892(m, n4+20, en, l2, bm+hC)
	a = m.M
	b = m.StepsLeft
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(d+hC)))
	n9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	oa = Fn8846(m, n6, n5, n7, l2, n8, n9, 0, O, l4)
	a = m.M
	b = m.StepsLeft
	al = oa
	goto n
ej:
	if eo&52 != 0 {
		goto ek
	}
	if eo&768 == 0 {
		al = O
		goto n
	}
	hA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	nZ = Fn8894(m, hA+20, en, l2)
	a = m.M
	b = m.StepsLeft
	hB = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	n2 = Fn8846(m, hA, nZ, hB, l2, n0, n1, hB, O, l4)
	a = m.M
	b = m.StepsLeft
	al = n2
	goto n
ea:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = P
	goto m
ba:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	f = P
	goto m
el:
	oj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = 12
	m.StepsLeft = b - 1
	ok = Fn8892(m, oj+20, ep, l1, bn+hG)
	a = m.M
	b = m.StepsLeft
	ol = *(*int32)(unsafe.Add(a, uint32(d)+4))
	om = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	on = *(*int32)(unsafe.Add(a, uint32(d+hG)))
	oo = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	op = Fn8846(m, ol, ok, om, l1, on, oo, 0, P, l4)
	a = m.M
	b = m.StepsLeft
	f = op
	goto m
eb:
	if eq&52 != 0 {
		goto el
	}
	if eq&768 == 0 {
		f = P
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	oe = Fn8894(m, hE+20, ep, l1)
	a = m.M
	b = m.StepsLeft
	hF = 0
	of = *(*int32)(unsafe.Add(a, uint32(d+12)))
	og = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	oh = Fn8846(m, hE, oe, hF, l1, of, og, hF, P, l4)
	a = m.M
	b = m.StepsLeft
	f = oh
	goto m
ec:
	a6 = 0
	goto w
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = ew
	bt = *(*int32)(unsafe.Add(a, uint32(c)+420))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if cw&16 == 0 {
		goto em
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ew
	R = 0
	pq = m.G0
	bv = pq - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = R
	if l4 == R {
		am = R
		goto o
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < pr {
		am = R
		goto o
	}
	if d == 0 {
		goto en
	}
	if l2 < 0 {
		goto be
	}
	ps = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if ps <= l2 {
		goto be
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+88))
	id = int32(uint32(ey) >> 28)
	if 14 < uint32(id) {
		am = R
		goto o
	}
	ez = int32(1) << (uint(id) % 32)
	if ez&16579 == 0 {
		goto eo
	}
	m.StepsLeft = b - 1
	px = Fn8839(m, R, d, l4)
	a = m.M
	b = m.StepsLeft
	am = px
o:
	m.G0 = bv + 16
	if f == 0 {
		goto ah
	}
	ii = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ii != 0 {
		goto ep
	}
eq:
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ik = 0
	if base.B2i32(eA == ik)|base.B2i32(eA == 25542640) == ik {
		goto er
	}
es:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	il = 0
	if base.B2i32(cz == 25542640)|base.B2i32(cz == il)|base.B2i32(cz == f+20) == il {
		goto et
	}
eu:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = im
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = im
	pG = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(pG != 19700503) != 0 {
		goto ah
	}
	pH = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if pH != 19641227 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
ah:
	k = am
	goto bb
ee:
	w = 0
	cq = c + 420
	oC = m.G0
	cr = oC - 16
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = w
	if l4 == w {
		ab = w
		goto b
	}
	oD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < oD {
		ab = w
		goto b
	}
	if f == 0 {
		goto ev
	}
	oE = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if oE <= w {
		goto ew
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch int32(uint32(bp) >> 28) {
	case 0, 6:
		goto ex
	case 1, 7, 14:
		goto ey
	case 2, 4, 5:
		goto ez
	case 3:
		goto eA
	case 8, 9:
		goto eB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	ab = w
b:
	m.G0 = cr + 16
	aO = 1
	cs = c + 416
	ap = 0
	oO = m.G0
	ct = oO - 16
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = ap
	if l4 == ap {
		Q = ap
		goto c
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < oP {
		Q = ap
		goto c
	}
	if f == 0 {
		goto eC
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if oQ <= aO {
		goto eD
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+88))
	switch int32(uint32(bq) >> 28) {
	case 0, 6:
		goto eE
	case 1, 7, 14:
		goto eF
	case 2, 4, 5:
		goto eG
	case 3:
		goto eH
	case 8, 9:
		goto eI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	Q = ap
c:
	m.G0 = ct + 16
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = Q
	br = *(*int32)(unsafe.Add(a, uint32(c)+416))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if cu&16 == 0 {
		goto eJ
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	ew = ab
	goto bd
ed:
	hH = c + 420
	hI = 0
	if l4 != 0 {
		goto eK
	}
eL:
	eu = 0
bf:
	ew = eu
	goto bd
eK:
	ot = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ot {
		eu = hI
		goto bf
	}
	if f != 0 {
		goto eM
	}
	hM = 1
eN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = hM
	goto eL
eM:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bo&-268435456 == 1610612736 {
		goto eO
	}
	if 268435455 < uint32(bo) {
		aN = 0
		az = hI
		goto D
	}
	if bo != 0 {
		goto eP
	}
	et = 25856192
eQ:
	oB = *(*int32)(unsafe.Add(a, uint32(et)))
	aN = oB
	az = et + 4
D:
	if hH != 0 {
		goto eR
	}
eS:
	if az != 0 {
		eu = az
		goto bf
	}
	hM = 17
	goto eN
eO:
	er = bo & 268435455
	hJ = *(*int32)(unsafe.Add(a, uint32(cp)+48))
	if er < hJ {
		goto eT
	}
	ov = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	I = ov + (er-hJ)<<1
eU:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if aM&64512 != 56320 {
		goto eV
	}
	if uint32(aM) <= 57326 {
		goto eW
	}
	if uint32(aM) <= 57342 {
		goto eX
	}
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	aN = oy | oz<<16
	az = I + 6
	goto D
eT:
	ou = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	I = ou + er<<1
	goto eU
eV:
	if aM != 0 {
		goto eY
	}
	hL = I
eZ:
	aN = (hL - I) >> 1
	az = I
	goto D
eY:
	hK = I
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = hK + 2
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if ow != 0 {
		hK = es
		goto e0
	}
	hL = es
	goto eZ
eW:
	aN = aM & 1023
	az = I + 2
	goto D
eX:
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	aN = ox | aM<<16 + 537985024
	az = I + 4
	goto D
eP:
	oA = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	et = oA + bo<<2
	goto eQ
eR:
	*(*int32)(unsafe.Add(a, uint32(hH))) = aN
	goto eS
ev:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ab = w
	goto b
ew:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	ab = w
	goto b
ey:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	ab = w
	goto b
eA:
	m.StepsLeft = b - 1
	oN = Fn8843(m, f, bp, w, cq, l4)
	a = m.M
	b = m.StepsLeft
	ab = oN
	goto b
eB:
	oK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	oL = Fn8894(m, oK+20, bp, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oM = Fn8843(m, f, oL, w, cq, l4)
	a = m.M
	b = m.StepsLeft
	ab = oM
	goto b
ez:
	oH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	oI = Fn8892(m, oH+20, bp, w, cr+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oJ = Fn8843(m, f, oI, w, cq, l4)
	a = m.M
	b = m.StepsLeft
	ab = oJ
	goto b
ex:
	oF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	oG = Fn8876(m, oF+20, bp, cq)
	a = m.M
	b = m.StepsLeft
	ab = oG
	goto b
eC:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	Q = ap
	goto c
eD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	Q = ap
	goto c
eF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	Q = ap
	goto c
eH:
	m.StepsLeft = b - 1
	oZ = Fn8843(m, f, bq, aO, cs, l4)
	a = m.M
	b = m.StepsLeft
	Q = oZ
	goto c
eI:
	oW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	oX = Fn8894(m, oW+20, bq, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oY = Fn8843(m, f, oX, aO, cs, l4)
	a = m.M
	b = m.StepsLeft
	Q = oY
	goto c
eG:
	oT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	oU = Fn8892(m, oT+20, bq, aO, ct+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oV = Fn8843(m, f, oU, aO, cs, l4)
	a = m.M
	b = m.StepsLeft
	Q = oV
	goto c
eE:
	oR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	oS = Fn8876(m, oR+20, bq, cs)
	a = m.M
	b = m.StepsLeft
	Q = oS
	goto c
eJ:
	cv = *(*int32)(unsafe.Add(a, uint32(c+280)))
	if cv == 0 {
		goto e1
	}
	hQ = -1
	hR = base.B2i32(br == hQ)
	if hR&0|base.B2i32(br < hQ) == 0 {
		goto e2
	}
e3:
	if cu&4 == 0 {
		goto aj
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hS = o5 - 4
	o6 = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = o6 - 1
	*(*int32)(unsafe.Add(a, uint32(hS))) = hT
	if hT != 0 {
		goto aj
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hU = o7 - 4
	if hU == 25542640 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, hU)
	a = m.M
	b = m.StepsLeft
aj:
	o8 = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(o8)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	goto ai
e1:
	if cu&4 == 0 {
		goto ak
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hN = o0 - 4
	o1 = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = o1 - 1
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	if hO != 0 {
		goto ak
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hP = o2 - 4
	if hP == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, hP)
	a = m.M
	b = m.StepsLeft
ak:
	o3 = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(o3)
	goto ai
bg:
	if cu&4 == 0 {
		goto al
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hV = o9 - 4
	pa = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = pa - 1
	*(*int32)(unsafe.Add(a, uint32(hV))) = hW
	if hW != 0 {
		goto al
	}
	pb = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hX = pb - 4
	if hX == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, hX)
	a = m.M
	b = m.StepsLeft
al:
	if br == -1 {
		goto e4
	}
	bs = br
e5:
	if bs <= 1023 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bs
	hZ = 65512
e7:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cv
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(hZ)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bs + 1
	goto ai
e2:
	if hR|0 != 0 {
		goto bg
	}
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(cv+br<<1))))
	if o4 == 0 {
		goto bg
	}
	goto e3
e4:
	ev = 0
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = ev + 2
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(cv+ev))))
	if pc != 0 {
		ev = hY
		goto e8
	}
	bs = (hY - 2) >> 1
	goto e5
e6:
	hZ = bs<<5 | 8
	goto e7
em:
	cx = *(*int32)(unsafe.Add(a, uint32(c+276)))
	if cx == 0 {
		goto e9
	}
	h3 = -1
	h4 = base.B2i32(bt == h3)
	if h4&0|base.B2i32(bt < h3) == 0 {
		goto fa
	}
fb:
	if cw&4 == 0 {
		goto am
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	h5 = pi - 4
	pj = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = pj - 1
	*(*int32)(unsafe.Add(a, uint32(h5))) = h6
	if h6 != 0 {
		goto am
	}
	pk = *(*int32)(unsafe.Add(a, uint32(l)+16))
	h7 = pk - 4
	if h7 == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, h7)
	a = m.M
	b = m.StepsLeft
am:
	pl = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(pl)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto ag
e9:
	if cw&4 == 0 {
		goto an
	}
	pd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	h0 = pd - 4
	pe = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = pe - 1
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1
	if h1 != 0 {
		goto an
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	h2 = pf - 4
	if h2 == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, h2)
	a = m.M
	b = m.StepsLeft
an:
	pg = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(pg)
	goto ag
bh:
	if cw&4 == 0 {
		goto ao
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	h8 = pm - 4
	pn = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = pn - 1
	*(*int32)(unsafe.Add(a, uint32(h8))) = h9
	if h9 != 0 {
		goto ao
	}
	po = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ia = po - 4
	if ia == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, ia)
	a = m.M
	b = m.StepsLeft
ao:
	if bt == -1 {
		goto fc
	}
	bu = bt
fd:
	if bu <= 1023 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bu
	ic = 65512
ff:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cx
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(ic)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bu + 1
	goto ag
fa:
	if h4|0 != 0 {
		goto bh
	}
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(cx+bt<<1))))
	if ph == 0 {
		goto bh
	}
	goto fb
fc:
	ex = 0
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = ex + 2
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(cx+ex))))
	if pp != 0 {
		ex = ib
		goto fg
	}
	bu = (ib - 2) >> 1
	goto fd
fe:
	ic = bu<<5 | 8
	goto ff
en:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	am = R
	goto o
be:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	am = R
	goto o
fh:
	py = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ih = 12
	m.StepsLeft = b - 1
	pz = Fn8892(m, py+20, ey, l2, bv+ih)
	a = m.M
	b = m.StepsLeft
	pA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	pC = *(*int32)(unsafe.Add(a, uint32(d+ih)))
	pD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	pE = Fn8846(m, pA, pz, pB, l2, pC, pD, 0, R, l4)
	a = m.M
	b = m.StepsLeft
	am = pE
	goto o
eo:
	if ez&52 != 0 {
		goto fh
	}
	if ez&768 == 0 {
		am = R
		goto o
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	pt = Fn8894(m, ie+20, ey, l2)
	a = m.M
	b = m.StepsLeft
	ig = 0
	pu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	pv = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	pw = Fn8846(m, ie, pt, ig, l2, pu, pv, ig, R, l4)
	a = m.M
	b = m.StepsLeft
	am = pw
	goto o
ep:
	cy = ii
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	*(*int32)(unsafe.Add(a, uint32(cy)+64)) = pF - 1
	ij = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if ij != 0 {
		cy = ij
		goto fi
	}
	goto eq
er:
	m.StepsLeft = b - 1
	Fn1062(m, eA)
	a = m.M
	b = m.StepsLeft
	goto es
et:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto eu
ef:
	a6 = k
	goto w
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = eG
	y = c + 208
	aS = *(*int32)(unsafe.Add(a, uint32(c)+420))
	qv = 8
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(qv)
	*(*int32)(unsafe.Add(a, uint32(y))) = 25837860
	cH = *(*int32)(unsafe.Add(a, uint32(c+204)))
	if cH == 0 {
		goto fj
	}
	iH = -1
	iI = base.B2i32(aS == iH)
	if iI&0|base.B2i32(aS < iH) == 0 {
		goto fk
	}
fl:
	qy = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(qy)
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eG
	if f8 == 0 {
		goto fm
	}
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = eI
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c + 145
	j = c + 136
	bB = 8579076
	aU = 9
	eJ = m.G0
	ad = eJ + -64
	m.G0 = ad
	qB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eI < qB {
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+52))
	iM = eK + bC
	if iM == bB {
		goto fn
	}
	if base.B2i32(uint32(bB) < uint32(eK))|base.B2i32(uint32(iM) <= uint32(bB)) != 0 {
		goto bk
	}
	qE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aU < qE-bC {
		goto bk
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+60)) = eL
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ad)+16)) = uint16(eL)
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eJ + -47
	m.StepsLeft = b - 1
	qF = Fn8440(m, eJ+-56, bB, aU, l4)
	a = m.M
	b = m.StepsLeft
	qG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	qH = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	m.StepsLeft = b - 1
	qI = Fn8440(m, j, qG, qH, l4)
	a = m.M
	b = m.StepsLeft
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if qJ == eL {
		goto t
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if iO == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, iO)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = ad - -64
	if o != 0 {
		goto fo
	}
	bD = 0
fp:
	eM = m.G0
	ae = eM + -64
	m.G0 = ae
	qR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < qR {
		q = j
		goto d
	}
	iR = 0
	if o|base.B2i32(bD == iR) != 0 {
		goto fq
	}
	iS = iR
fr:
	if iS == 0 {
		goto fs
	}
	if bD < 0 {
		goto ft
	}
	af = bD
fu:
	if af <= 0 {
		q = j
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+52))
	iT = eN + bE
	if iT == o {
		goto fv
	}
	if base.B2i32(uint32(o) < uint32(eN))|base.B2i32(uint32(iT) <= uint32(o)) != 0 {
		goto bl
	}
	qV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if af < qV-bE {
		goto bl
	}
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = eO
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ae)+16)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = eM + -47
	m.StepsLeft = b - 1
	qW = Fn8440(m, eM+-56, o, af, l4)
	a = m.M
	b = m.StepsLeft
	qX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	m.StepsLeft = b - 1
	eP = Fn8440(m, j, qX, qY, l4)
	a = m.M
	b = m.StepsLeft
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if qZ == eO {
		q = eP
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if iV == 25542640 {
		q = eP
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, iV)
	a = m.M
	b = m.StepsLeft
	q = eP
d:
	m.G0 = ae - -64
	bF = 8510799
	aV = 24
	eQ = m.G0
	ag = eQ + -64
	m.G0 = ag
	q6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q6 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+52))
	iY = eR + bG
	if iY == bF {
		goto fw
	}
	if base.B2i32(uint32(bF) < uint32(eR))|base.B2i32(uint32(iY) <= uint32(bF)) != 0 {
		goto bm
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aV < q9-bG {
		goto bm
	}
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+60)) = eS
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ag)+16)) = uint16(eS)
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eQ + -47
	m.StepsLeft = b - 1
	ra = Fn8440(m, eQ+-56, bF, aV, l4)
	a = m.M
	b = m.StepsLeft
	rb = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	m.StepsLeft = b - 1
	rd = Fn8440(m, q, rb, rc, l4)
	a = m.M
	b = m.StepsLeft
	re = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if re == eS {
		goto u
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if i0 == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, i0)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = ag - -64
	rl = *(*int32)(unsafe.Add(a, uint32(c)+136))
	i3 = 0
	m.StepsLeft = b - 1
	G = Fn8850(m, s, rl, i3, l4)
	a = m.M
	b = m.StepsLeft
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if rm == i3 {
		goto bn
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if i4 == 25542640 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn1062(m, i4)
	a = m.M
	b = m.StepsLeft
bn:
	i5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(i5 == 2)|f9 == 0 {
		goto fx
	}
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = eT
	m.StepsLeft = b - 1
	i6 = Fn8850(m, s, 8510781, eT, l4)
	a = m.M
	b = m.StepsLeft
	if G == eT {
		eV = i6
		goto bo
	}
	if G == 0 {
		goto ap
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if i7 != 0 {
		goto fy
	}
fz:
	eU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	i9 = 0
	if base.B2i32(eU == i9)|base.B2i32(eU == 25542640) == i9 {
		goto fA
	}
fB:
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ja = 0
	if base.B2i32(cJ == 25542640)|base.B2i32(cJ == ja)|base.B2i32(cJ == G+20) == ja {
		goto fC
	}
fD:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = jb
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = jb
	ro = *(*int32)(unsafe.Add(a, uint32(G)+96))
	if base.B2i32(G == 25542640)|base.B2i32(ro != 19700503) != 0 {
		goto ap
	}
	rp = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if rp != 19641227 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
ap:
	eV = i6
bo:
	rq = *(*int32)(unsafe.Add(a, uint32(l4)))
	jc = rq
	n = eV
fE:
	jd = 0
	if base.B2i32(n == jd)|base.B2i32(jd < jc) != 0 {
		goto bp
	}
	rr = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if rr < 4 {
		goto bp
	}
	aB = l2 - 4
	cK = c + 420
	ar = 0
	rs = m.G0
	cL = rs - 16
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = ar
	if l4 == ar {
		ah = ar
		goto e
	}
	rt = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < rt {
		ah = ar
		goto e
	}
	if n == 0 {
		goto fF
	}
	if aB < 0 {
		goto bq
	}
	ru = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if ru <= aB {
		goto bq
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)+88))
	switch int32(uint32(bH) >> 28) {
	case 0, 6:
		goto fG
	case 1, 7, 14:
		goto fH
	case 2, 4, 5:
		goto fI
	case 3:
		goto fJ
	case 8, 9:
		goto fK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	ah = ar
e:
	m.G0 = cL + 16
	eW = ah
fL:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eW
	z = c + 72
	aW = *(*int32)(unsafe.Add(a, uint32(c)+420))
	rR = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(rR)
	*(*int32)(unsafe.Add(a, uint32(z))) = 25837860
	cO = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if cO == 0 {
		goto fM
	}
	je = -1
	jf = base.B2i32(aW == je)
	if jf&0|base.B2i32(aW < je) == 0 {
		goto fN
	}
fO:
	rU = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(rU)
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
br:
	cP = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25837860
	an = c + 136
	m.StepsLeft = b - 1
	Fn8545(m, an, z, cP, cP, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = l
	ji = c + 424
	eY = l0 + 92
	rW = m.G0
	eZ = rW - 16
	m.G0 = eZ
	rX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < rX {
		goto aq
	}
	if base.B2i32(ji == 0)&1|0 != 0 {
		goto ar
	}
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(an)+8)))
	cQ = base.I32_extend16_s(jj)
	jk = jj & 17
	if jk != 0 {
		e0 = 0
		goto bs
	}
	if cQ&2 != 0 {
		e0 = c + 146
		goto bs
	}
	rY = *(*int32)(unsafe.Add(a, uint32(an)+20))
	e0 = rY
bs:
	rZ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if cQ < 0 {
		goto fP
	}
	cR = cQ >> 5
fQ:
	if cR != 0 {
		goto fR
	}
fS:
	if jk != 0 {
		cS = 0
		goto bt
	}
	if cQ&2 != 0 {
		cS = c + 146
		goto bt
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	cS = r1
bt:
	if cR < 2 {
		goto aq
	}
	e1 = 1
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = 1
	cT = e1 + jl
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(cS+e1<<(uint(jl)%32)))))
	if uint32(e2) <= 255 {
		goto fU
	}
	jp = cS + cT<<1
	jq = e2 - 256
	m.StepsLeft = b - 1
	r5 = Fn8749(m, eY, jp, 0, jq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = jp
	cU = jq + cT
bu:
	if cU < cR {
		e1 = cU
		goto fT
	}
aq:
	m.G0 = eZ + 16
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 25837860
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if r6&4 == 0 {
		goto as
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	jr = r7 - 4
	r8 = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = r8 - 1
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	if js != 0 {
		goto as
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	jt = r9 - 4
	if jt == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, jt)
	a = m.M
	b = m.StepsLeft
as:
	*(*int32)(unsafe.Add(a, uint32(z))) = 25837860
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if sa&4 == 0 {
		goto at
	}
	sb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ju = sb - 4
	sc = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = sc - 1
	*(*int32)(unsafe.Add(a, uint32(ju))) = jv
	if jv != 0 {
		goto at
	}
	sd = *(*int32)(unsafe.Add(a, uint32(z)+16))
	jw = sd - 4
	if jw == 25542640 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, jw)
	a = m.M
	b = m.StepsLeft
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eW
	if n != 0 {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(y))) = 25837860
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if sh&4 == 0 {
		goto au
	}
	si = *(*int32)(unsafe.Add(a, uint32(y)+16))
	jC = si - 4
	sj = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = sj - 1
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD
	if jD != 0 {
		goto au
	}
	sk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	jE = sk - 4
	if jE == 25542640 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, jE)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if sl&4 == 0 {
		goto av
	}
	sm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	jF = sm - 4
	sn = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = sn - 1
	*(*int32)(unsafe.Add(a, uint32(jF))) = jG
	if jG != 0 {
		goto av
	}
	so = *(*int32)(unsafe.Add(a, uint32(l)+16))
	jH = so - 4
	if jH == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, jH)
	a = m.M
	b = m.StepsLeft
av:
	bZ = k
	goto J
eh:
	x = 0
	cB = c + 420
	pU = m.G0
	cC = pU - 16
	m.G0 = cC
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = x
	if l4 == x {
		ac = x
		goto f
	}
	pV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < pV {
		ac = x
		goto f
	}
	if k == 0 {
		goto fX
	}
	pW = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if pW <= x {
		goto fY
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)+88))
	switch int32(uint32(bx) >> 28) {
	case 0, 6:
		goto fZ
	case 1, 7, 14:
		goto f0
	case 2, 4, 5:
		goto f1
	case 3:
		goto f2
	case 8, 9:
		goto f3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	ac = x
f:
	m.G0 = cC + 16
	aR = 1
	cD = c + 416
	aq = 0
	p6 = m.G0
	cE = p6 - 16
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = aq
	if l4 == aq {
		S = aq
		goto g
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p7 {
		S = aq
		goto g
	}
	if k == 0 {
		goto f4
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if p8 <= aR {
		goto f5
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+88))
	switch int32(uint32(by) >> 28) {
	case 0, 6:
		goto f6
	case 1, 7, 14:
		goto f7
	case 2, 4, 5:
		goto f8
	case 3:
		goto f9
	case 8, 9:
		goto ga
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	S = aq
g:
	m.G0 = cE + 16
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = S
	bz = *(*int32)(unsafe.Add(a, uint32(c)+416))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cF&16 == 0 {
		goto gb
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	eG = ac
	goto bi
eg:
	io = c + 420
	ip = 0
	if l4 != 0 {
		goto gc
	}
gd:
	eE = 0
bv:
	eG = eE
	goto bi
gc:
	pL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < pL {
		eE = ip
		goto bv
	}
	if k != 0 {
		goto ge
	}
	it = 1
gf:
	*(*int32)(unsafe.Add(a, uint32(l4))) = it
	goto gd
ge:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if bw&-268435456 == 1610612736 {
		goto gg
	}
	if 268435455 < uint32(bw) {
		aQ = 0
		aA = ip
		goto E
	}
	if bw != 0 {
		goto gh
	}
	eD = 25856192
gi:
	pT = *(*int32)(unsafe.Add(a, uint32(eD)))
	aQ = pT
	aA = eD + 4
E:
	if io != 0 {
		goto gj
	}
gk:
	if aA != 0 {
		eE = aA
		goto bv
	}
	it = 17
	goto gf
gg:
	eB = bw & 268435455
	iq = *(*int32)(unsafe.Add(a, uint32(cA)+48))
	if eB < iq {
		goto gl
	}
	pN = *(*int32)(unsafe.Add(a, uint32(cA)+28))
	J = pN + (eB-iq)<<1
gm:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aP&64512 != 56320 {
		goto gn
	}
	if uint32(aP) <= 57326 {
		goto gp
	}
	if uint32(aP) <= 57342 {
		goto gq
	}
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	aQ = pQ | pR<<16
	aA = J + 6
	goto E
gl:
	pM = *(*int32)(unsafe.Add(a, uint32(cA)+44))
	J = pM + eB<<1
	goto gm
gn:
	if aP != 0 {
		goto gr
	}
	is = J
gs:
	aQ = (is - J) >> 1
	aA = J
	goto E
gr:
	ir = J
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = ir + 2
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	if pO != 0 {
		ir = eC
		goto gt
	}
	is = eC
	goto gs
gp:
	aQ = aP & 1023
	aA = J + 2
	goto E
gq:
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	aQ = pP | aP<<16 + 537985024
	aA = J + 4
	goto E
gh:
	pS = *(*int32)(unsafe.Add(a, uint32(cA)+24))
	eD = pS + bw<<2
	goto gi
gj:
	*(*int32)(unsafe.Add(a, uint32(io))) = aQ
	goto gk
fX:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ac = x
	goto f
fY:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	ac = x
	goto f
f0:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	ac = x
	goto f
f2:
	m.StepsLeft = b - 1
	p5 = Fn8843(m, k, bx, x, cB, l4)
	a = m.M
	b = m.StepsLeft
	ac = p5
	goto f
f3:
	p2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	p3 = Fn8894(m, p2+20, bx, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p4 = Fn8843(m, k, p3, x, cB, l4)
	a = m.M
	b = m.StepsLeft
	ac = p4
	goto f
f1:
	pZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	p0 = Fn8892(m, pZ+20, bx, x, cC+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p1 = Fn8843(m, k, p0, x, cB, l4)
	a = m.M
	b = m.StepsLeft
	ac = p1
	goto f
fZ:
	pX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	pY = Fn8876(m, pX+20, bx, cB)
	a = m.M
	b = m.StepsLeft
	ac = pY
	goto f
f4:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	S = aq
	goto g
f5:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	S = aq
	goto g
f7:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	S = aq
	goto g
f9:
	m.StepsLeft = b - 1
	qh = Fn8843(m, k, by, aR, cD, l4)
	a = m.M
	b = m.StepsLeft
	S = qh
	goto g
ga:
	qe = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	qf = Fn8894(m, qe+20, by, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qg = Fn8843(m, k, qf, aR, cD, l4)
	a = m.M
	b = m.StepsLeft
	S = qg
	goto g
f8:
	qb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	qc = Fn8892(m, qb+20, by, aR, cE+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qd = Fn8843(m, k, qc, aR, cD, l4)
	a = m.M
	b = m.StepsLeft
	S = qd
	goto g
f6:
	p9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	qa = Fn8876(m, p9+20, by, cD)
	a = m.M
	b = m.StepsLeft
	S = qa
	goto g
gb:
	cG = *(*int32)(unsafe.Add(a, uint32(c+272)))
	if cG == 0 {
		goto gu
	}
	ix = -1
	iy = base.B2i32(bz == ix)
	if iy&0|base.B2i32(bz < ix) == 0 {
		goto gv
	}
gw:
	if cF&4 == 0 {
		goto ax
	}
	qn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iz = qn - 4
	qo = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = qo - 1
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	if iA != 0 {
		goto ax
	}
	qp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iB = qp - 4
	if iB == 25542640 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
ax:
	qq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(qq)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto aw
gu:
	if cF&4 == 0 {
		goto ay
	}
	qi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iu = qi - 4
	qj = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = qj - 1
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv
	if iv != 0 {
		goto ay
	}
	qk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iw = qk - 4
	if iw == 25542640 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
ay:
	ql = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ql)
	goto aw
bw:
	if cF&4 == 0 {
		goto az
	}
	qr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iC = qr - 4
	qs = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = qs - 1
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	if iD != 0 {
		goto az
	}
	qt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iE = qt - 4
	if iE == 25542640 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, iE)
	a = m.M
	b = m.StepsLeft
az:
	if bz == -1 {
		goto gx
	}
	bA = bz
gy:
	if bA <= 1023 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bA
	iG = 65512
gA:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cG
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(iG)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bA + 1
	goto aw
gv:
	if iy|0 != 0 {
		goto bw
	}
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(cG+bz<<1))))
	if qm == 0 {
		goto bw
	}
	goto gw
gx:
	eF = 0
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = eF + 2
	qu = int32(*(*uint16)(unsafe.Add(a, uint32(cG+eF))))
	if qu != 0 {
		eF = iF
		goto gB
	}
	bA = (iF - 2) >> 1
	goto gy
gz:
	iG = bA<<5 | 8
	goto gA
fj:
	qw = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(qw)
	goto bj
aA:
	if aT <= 1023 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aT
	iK = 65512
gD:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cH
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(iK)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aT + 1
	goto bj
gE:
	if aS != -1 {
		aT = aS
		goto aA
	}
	eH = 0
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = eH + 2
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(cH+eH))))
	if qz != 0 {
		eH = iJ
		goto gF
	}
	aT = (iJ - 2) >> 1
	goto aA
fk:
	if iI|0 != 0 {
		goto gE
	}
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(cH+aS<<1))))
	if qx == 0 {
		aT = aS
		goto aA
	}
	goto fl
gC:
	iK = aT<<5 | 8
	goto gD
fm:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = iL
	m.StepsLeft = b - 1
	qA = Fn8850(m, s, 8510781, iL, l4)
	a = m.M
	b = m.StepsLeft
	eV = qA
	goto bo
fn:
	qC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(qC-bC <= aU) {
		iN = aU + bC
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = iN
		qD = 0
		*(*uint8)(unsafe.Add(a, uint32(iN+eK))) = uint8(qD)
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto t
bk:
	iP = 0
	m.StepsLeft = b - 1
	qK = Fn8438(m, j, bC+10, iP, l4)
	a = m.M
	b = m.StepsLeft
	if qK == iP {
		goto t
	}
	qL = *(*int32)(unsafe.Add(a, uint32(j)))
	qM = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, qL+qM, bB, aU)
	qN = *(*int32)(unsafe.Add(a, uint32(j)+52))
	iQ = qN + aU
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = iQ
	qO = *(*int32)(unsafe.Add(a, uint32(j)))
	qP = 0
	*(*uint8)(unsafe.Add(a, uint32(qO+iQ))) = uint8(qP)
	goto t
fo:
	m.StepsLeft = b - 1
	qQ = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	bD = qQ
	goto fp
fq:
	iS = base.B2i32(-1 <= bD)
	goto fr
fs:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	q = j
	goto d
ft:
	m.StepsLeft = b - 1
	qS = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	af = qS
	goto fu
fv:
	qT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(qT-bE <= af) {
		iU = af + bE
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = iU
		qU = 0
		*(*uint8)(unsafe.Add(a, uint32(iU+eN))) = uint8(qU)
		q = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	q = j
	goto d
bl:
	iW = 0
	m.StepsLeft = b - 1
	q0 = Fn8438(m, j, af+bE+1, iW, l4)
	a = m.M
	b = m.StepsLeft
	if q0 == iW {
		q = j
		goto d
	}
	if af != 0 {
		goto gG
	}
gH:
	q3 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	iX = q3 + af
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = iX
	q4 = *(*int32)(unsafe.Add(a, uint32(j)))
	q5 = 0
	*(*uint8)(unsafe.Add(a, uint32(q4+iX))) = uint8(q5)
	q = j
	goto d
gG:
	q1 = *(*int32)(unsafe.Add(a, uint32(j)))
	q2 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, q1+q2, o, af)
	goto gH
fw:
	q7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if !(q7-bG <= aV) {
		iZ = aV + bG
		*(*int32)(unsafe.Add(a, uint32(q)+52)) = iZ
		q8 = 0
		*(*uint8)(unsafe.Add(a, uint32(iZ+eR))) = uint8(q8)
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto u
bm:
	i1 = 0
	m.StepsLeft = b - 1
	rf = Fn8438(m, q, bG+25, i1, l4)
	a = m.M
	b = m.StepsLeft
	if rf == i1 {
		goto u
	}
	rg = *(*int32)(unsafe.Add(a, uint32(q)))
	rh = *(*int32)(unsafe.Add(a, uint32(q)+52))
	base.MemoryCopy(m, rg+rh, bF, aV)
	ri = *(*int32)(unsafe.Add(a, uint32(q)+52))
	i2 = ri + aV
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = i2
	rj = *(*int32)(unsafe.Add(a, uint32(q)))
	rk = 0
	*(*uint8)(unsafe.Add(a, uint32(rj+i2))) = uint8(rk)
	goto u
fx:
	jc = i5
	n = G
	goto fE
fy:
	cI = i7
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = *(*int32)(unsafe.Add(a, uint32(cI)+64))
	*(*int32)(unsafe.Add(a, uint32(cI)+64)) = rn - 1
	i8 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if i8 != 0 {
		cI = i8
		goto gI
	}
	goto fz
fA:
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	goto fB
fC:
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto fD
bp:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	rE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if rE <= 12 {
		goto gJ
	}
	as = l2 + 5
gK:
	cM = c + 420
	at = 0
	rF = m.G0
	cN = rF - 16
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = at
	if l4 == at {
		ai = at
		goto h
	}
	rG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < rG {
		ai = at
		goto h
	}
	if d == 0 {
		goto gL
	}
	if as < 0 {
		goto bx
	}
	rH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if rH <= as {
		goto bx
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(bI) >> 28) {
	case 0, 6:
		goto gM
	case 1, 7, 14:
		goto gN
	case 2, 4, 5:
		goto gO
	case 3:
		goto gP
	case 8, 9:
		goto gQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	ai = at
h:
	m.G0 = cN + 16
	eW = ai
	goto fL
fF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ah = ar
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	ah = ar
	goto e
fH:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	ah = ar
	goto e
fJ:
	m.StepsLeft = b - 1
	rD = Fn8843(m, n, bH, aB, cK, l4)
	a = m.M
	b = m.StepsLeft
	ah = rD
	goto e
fK:
	rA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	rB = Fn8894(m, rA+20, bH, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rC = Fn8843(m, n, rB, aB, cK, l4)
	a = m.M
	b = m.StepsLeft
	ah = rC
	goto e
fI:
	rx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	ry = Fn8892(m, rx+20, bH, aB, cL+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rz = Fn8843(m, n, ry, aB, cK, l4)
	a = m.M
	b = m.StepsLeft
	ah = rz
	goto e
fG:
	rv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	rw = Fn8876(m, rv+20, bH, cK)
	a = m.M
	b = m.StepsLeft
	ah = rw
	goto e
gJ:
	as = 8
	goto gK
gL:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ai = at
	goto h
bx:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	ai = at
	goto h
gN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	ai = at
	goto h
gP:
	m.StepsLeft = b - 1
	rQ = Fn8843(m, d, bI, as, cM, l4)
	a = m.M
	b = m.StepsLeft
	ai = rQ
	goto h
gQ:
	rN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	rO = Fn8894(m, rN+20, bI, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rP = Fn8843(m, d, rO, as, cM, l4)
	a = m.M
	b = m.StepsLeft
	ai = rP
	goto h
gO:
	rK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	rL = Fn8892(m, rK+20, bI, as, cN+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rM = Fn8843(m, d, rL, as, cM, l4)
	a = m.M
	b = m.StepsLeft
	ai = rM
	goto h
gM:
	rI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	rJ = Fn8876(m, rI+20, bI, cM)
	a = m.M
	b = m.StepsLeft
	ai = rJ
	goto h
fM:
	rS = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(rS)
	goto br
aB:
	if aX <= 1023 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aX
	jh = 65512
gS:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cO
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(jh)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aX + 1
	goto br
gT:
	if aW != -1 {
		aX = aW
		goto aB
	}
	eX = 0
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = eX + 2
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(cO+eX))))
	if rV != 0 {
		eX = jg
		goto gU
	}
	aX = (jg - 2) >> 1
	goto aB
fN:
	if jf|0 != 0 {
		goto gT
	}
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(cO+aW<<1))))
	if rT == 0 {
		aX = aW
		goto aB
	}
	goto fO
gR:
	jh = aX<<5 | 8
	goto gS
ar:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto aq
fP:
	cR = rZ
	goto fQ
fR:
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	if uint32(cP) < uint32(r0) {
		goto ar
	}
	goto fS
fU:
	aY = *(*int32)(unsafe.Add(a, uint32(ji+e2<<2)))
	if base.B2i32(aY == 0)|base.B2i32(aY == eY) != 0 {
		goto ar
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	e3 = int32(*(*int16)(unsafe.Add(a, uint32(aY)+4)))
	if e3 < 0 {
		goto gV
	}
	aZ = e3 >> 5
gW:
	if aZ == 0 {
		cU = cT
		goto bu
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if e3&2 != 0 {
		goto gX
	}
	jm = r3
gY:
	jn = 0
	if jn < aZ {
		goto gZ
	}
	jo = jn
g0:
	m.StepsLeft = b - 1
	r4 = Fn8749(m, eY, jm, aZ>>31&aZ, jo)
	a = m.M
	b = m.StepsLeft
	cU = cT
	goto bu
gV:
	aZ = r2
	goto gW
gX:
	jm = aY + 6
	goto gY
gZ:
	jo = aZ
	goto g0
fV:
	if n == 0 {
		goto aC
	}
	jx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if jx != 0 {
		goto g1
	}
g2:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	jz = 0
	if base.B2i32(e4 == jz)|base.B2i32(e4 == 25542640) == jz {
		goto g3
	}
g4:
	cW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jA = 0
	if base.B2i32(cW == 25542640)|base.B2i32(cW == jA)|base.B2i32(cW == n+20) == jA {
		goto g5
	}
g6:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = jB
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = jB
	sf = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if base.B2i32(n == 25542640)|base.B2i32(sf != 19700503) != 0 {
		goto aC
	}
	sg = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if sg != 19641227 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
aC:
	goto fW
g1:
	cV = jx
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	se = *(*int32)(unsafe.Add(a, uint32(cV)+64))
	*(*int32)(unsafe.Add(a, uint32(cV)+64)) = se - 1
	jy = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if jy != 0 {
		cV = jy
		goto g7
	}
	goto g2
g3:
	m.StepsLeft = b - 1
	Fn1062(m, e4)
	a = m.M
	b = m.StepsLeft
	goto g4
g5:
	m.StepsLeft = b - 1
	Fn1062(m, cW)
	a = m.M
	b = m.StepsLeft
	goto g6
b5:
	e5 = 0
	m.StepsLeft = b - 1
	A = Fn8750(m, l0+92, c+352, e5)
	a = m.M
	b = m.StepsLeft
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	jI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if jI < e5 {
		goto g8
	}
	jJ = jI >> 5
g9:
	if jJ != 0 {
		bZ = e5
		goto J
	}
	T = 0
	sq = m.G0
	bJ = sq - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = T
	if l4 == T {
		g = T
		goto p
	}
	sr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < sr {
		g = T
		goto p
	}
	if d == 0 {
		goto ha
	}
	if l1 < 0 {
		goto by
	}
	ss = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if ss <= l1 {
		goto by
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	jK = int32(uint32(e6) >> 28)
	if 14 < uint32(jK) {
		g = T
		goto p
	}
	e7 = int32(1) << (uint(jK) % 32)
	if e7&16579 == 0 {
		goto hb
	}
	m.StepsLeft = b - 1
	sx = Fn8839(m, T, d, l4)
	a = m.M
	b = m.StepsLeft
	g = sx
p:
	m.G0 = bJ + 16
	sF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < sF {
		goto hc
	}
	if g == 0 {
		goto hd
	}
	sG = *(*int32)(unsafe.Add(a, uint32(g)+88))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(sG)>>28))+uint32(_consts[62]))))
	switch sH {
	case 0:
		goto he
	default:
	case 8:
		goto hf
	}
hd:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	t = g
	goto z
g8:
	jJ = sp
	goto g9
ha:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	g = T
	goto p
by:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	g = T
	goto p
hg:
	sy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jN = 12
	m.StepsLeft = b - 1
	sz = Fn8892(m, sy+20, e6, l1, bJ+jN)
	a = m.M
	b = m.StepsLeft
	sA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	sC = *(*int32)(unsafe.Add(a, uint32(d+jN)))
	sD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	sE = Fn8846(m, sA, sz, sB, l1, sC, sD, 0, T, l4)
	a = m.M
	b = m.StepsLeft
	g = sE
	goto p
hb:
	if e7&52 != 0 {
		goto hg
	}
	if e7&768 == 0 {
		g = T
		goto p
	}
	jL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	st = Fn8894(m, jL+20, e6, l1)
	a = m.M
	b = m.StepsLeft
	jM = 0
	su = *(*int32)(unsafe.Add(a, uint32(d+12)))
	sv = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	sw = Fn8846(m, jL, st, jM, l1, su, sv, jM, T, l4)
	a = m.M
	b = m.StepsLeft
	g = sw
	goto p
hc:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	t = g
	goto z
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fd
	bP = *(*int32)(unsafe.Add(a, uint32(c)+420))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if c4&16 == 0 {
		goto hh
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fd
	bZ = g
	goto J
he:
	j1 = c + 420
	j2 = 0
	if l4 != 0 {
		goto hi
	}
hj:
	fc = 0
bA:
	fd = fc
	goto bz
hf:
	B = 0
	cX = c + 420
	sI = m.G0
	cY = sI - 16
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = B
	if l4 == B {
		aj = B
		goto i
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < sJ {
		aj = B
		goto i
	}
	if g == 0 {
		goto hk
	}
	sK = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if sK <= B {
		goto hl
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch int32(uint32(bK) >> 28) {
	case 0, 6:
		goto hm
	case 1, 7, 14:
		goto hn
	case 2, 4, 5:
		goto ho
	case 3:
		goto hp
	case 8, 9:
		goto hq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	aj = B
i:
	m.G0 = cY + 16
	a0 = 1
	cZ = c + 416
	au = 0
	sU = m.G0
	c0 = sU - 16
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = au
	if l4 == au {
		U = au
		goto j
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < sV {
		U = au
		goto j
	}
	if g == 0 {
		goto hr
	}
	sW = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if sW <= a0 {
		goto hs
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch int32(uint32(bL) >> 28) {
	case 0, 6:
		goto ht
	case 1, 7, 14:
		goto hu
	case 2, 4, 5:
		goto hv
	case 3:
		goto hw
	case 8, 9:
		goto hx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	U = au
j:
	m.G0 = c0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	bM = *(*int32)(unsafe.Add(a, uint32(c)+416))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if c1&16 == 0 {
		goto hy
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	fd = aj
	goto bz
hk:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aj = B
	goto i
hl:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	aj = B
	goto i
hn:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	aj = B
	goto i
hp:
	m.StepsLeft = b - 1
	sT = Fn8843(m, g, bK, B, cX, l4)
	a = m.M
	b = m.StepsLeft
	aj = sT
	goto i
hq:
	sQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	sR = Fn8894(m, sQ+20, bK, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sS = Fn8843(m, g, sR, B, cX, l4)
	a = m.M
	b = m.StepsLeft
	aj = sS
	goto i
ho:
	sN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	sO = Fn8892(m, sN+20, bK, B, cY+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sP = Fn8843(m, g, sO, B, cX, l4)
	a = m.M
	b = m.StepsLeft
	aj = sP
	goto i
hm:
	sL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	sM = Fn8876(m, sL+20, bK, cX)
	a = m.M
	b = m.StepsLeft
	aj = sM
	goto i
hr:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	U = au
	goto j
hs:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	U = au
	goto j
hu:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	U = au
	goto j
hw:
	m.StepsLeft = b - 1
	s5 = Fn8843(m, g, bL, a0, cZ, l4)
	a = m.M
	b = m.StepsLeft
	U = s5
	goto j
hx:
	s2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	s3 = Fn8894(m, s2+20, bL, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s4 = Fn8843(m, g, s3, a0, cZ, l4)
	a = m.M
	b = m.StepsLeft
	U = s4
	goto j
hv:
	sZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	s0 = Fn8892(m, sZ+20, bL, a0, c0+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s1 = Fn8843(m, g, s0, a0, cZ, l4)
	a = m.M
	b = m.StepsLeft
	U = s1
	goto j
ht:
	sX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	sY = Fn8876(m, sX+20, bL, cZ)
	a = m.M
	b = m.StepsLeft
	U = sY
	goto j
hy:
	c2 = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if c2 == 0 {
		goto hz
	}
	jR = -1
	jS = base.B2i32(bM == jR)
	if jS&0|base.B2i32(bM < jR) == 0 {
		goto hA
	}
hB:
	if c1&4 == 0 {
		goto aF
	}
	tb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jT = tb - 4
	tc = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = tc - 1
	*(*int32)(unsafe.Add(a, uint32(jT))) = jU
	if jU != 0 {
		goto aF
	}
	td = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jV = td - 4
	if jV == 25542640 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, jV)
	a = m.M
	b = m.StepsLeft
aF:
	te = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(te)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto aE
hz:
	if c1&4 == 0 {
		goto aG
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jO = s6 - 4
	s7 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = s7 - 1
	*(*int32)(unsafe.Add(a, uint32(jO))) = jP
	if jP != 0 {
		goto aG
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jQ = s8 - 4
	if jQ == 25542640 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, jQ)
	a = m.M
	b = m.StepsLeft
aG:
	s9 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(s9)
	goto aE
bB:
	if c1&4 == 0 {
		goto aH
	}
	tf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jW = tf - 4
	tg = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = tg - 1
	*(*int32)(unsafe.Add(a, uint32(jW))) = jX
	if jX != 0 {
		goto aH
	}
	th = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jY = th - 4
	if jY == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, jY)
	a = m.M
	b = m.StepsLeft
aH:
	if bM == -1 {
		goto hC
	}
	bN = bM
hD:
	if bN <= 1023 {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bN
	j0 = 65512
hF:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(j0)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN + 1
	goto aE
hA:
	if jS|0 != 0 {
		goto bB
	}
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(c2+bM<<1))))
	if ta == 0 {
		goto bB
	}
	goto hB
hC:
	e8 = 0
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = e8 + 2
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(c2+e8))))
	if ti != 0 {
		e8 = jZ
		goto hG
	}
	bN = (jZ - 2) >> 1
	goto hD
hE:
	j0 = bN<<5 | 8
	goto hF
hi:
	tj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < tj {
		fc = j2
		goto bA
	}
	if g != 0 {
		goto hH
	}
	j6 = 1
hI:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j6
	goto hj
hH:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if bO&-268435456 == 1610612736 {
		goto hJ
	}
	if 268435455 < uint32(bO) {
		a2 = 0
		aC = j2
		goto F
	}
	if bO != 0 {
		goto hK
	}
	fb = 25856192
hL:
	tr = *(*int32)(unsafe.Add(a, uint32(fb)))
	a2 = tr
	aC = fb + 4
F:
	if j1 != 0 {
		goto hM
	}
hN:
	if aC != 0 {
		fc = aC
		goto bA
	}
	j6 = 17
	goto hI
hJ:
	e9 = bO & 268435455
	j3 = *(*int32)(unsafe.Add(a, uint32(c3)+48))
	if e9 < j3 {
		goto hO
	}
	tl = *(*int32)(unsafe.Add(a, uint32(c3)+28))
	K = tl + (e9-j3)<<1
hP:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if a1&64512 != 56320 {
		goto hQ
	}
	if uint32(a1) <= 57326 {
		goto hR
	}
	if uint32(a1) <= 57342 {
		goto hS
	}
	to = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(K)+2)))
	a2 = to | tp<<16
	aC = K + 6
	goto F
hO:
	tk = *(*int32)(unsafe.Add(a, uint32(c3)+44))
	K = tk + e9<<1
	goto hP
hQ:
	if a1 != 0 {
		goto hT
	}
	j5 = K
hU:
	a2 = (j5 - K) >> 1
	aC = K
	goto F
hT:
	j4 = K
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = j4 + 2
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	if tm != 0 {
		j4 = fa
		goto hV
	}
	j5 = fa
	goto hU
hR:
	a2 = a1 & 1023
	aC = K + 2
	goto F
hS:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(K)+2)))
	a2 = tn | a1<<16 + 537985024
	aC = K + 4
	goto F
hK:
	tq = *(*int32)(unsafe.Add(a, uint32(c3)+24))
	fb = tq + bO<<2
	goto hL
hM:
	*(*int32)(unsafe.Add(a, uint32(j1))) = a2
	goto hN
hh:
	c5 = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if c5 == 0 {
		goto hW
	}
	ka = -1
	kb = base.B2i32(bP == ka)
	if kb&0|base.B2i32(bP < ka) == 0 {
		goto hX
	}
hY:
	if c4&4 == 0 {
		goto aI
	}
	tx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kc = tx - 4
	ty = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = ty - 1
	*(*int32)(unsafe.Add(a, uint32(kc))) = kd
	if kd != 0 {
		goto aI
	}
	tz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ke = tz - 4
	if ke == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, ke)
	a = m.M
	b = m.StepsLeft
aI:
	tA = 1
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(tA)
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = 0
	goto aD
hW:
	if c4&4 == 0 {
		goto aJ
	}
	ts = *(*int32)(unsafe.Add(a, uint32(A)+16))
	j7 = ts - 4
	tt = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = tt - 1
	*(*int32)(unsafe.Add(a, uint32(j7))) = j8
	if j8 != 0 {
		goto aJ
	}
	tu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	j9 = tu - 4
	if j9 == 25542640 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, j9)
	a = m.M
	b = m.StepsLeft
aJ:
	tv = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(tv)
	goto aD
bC:
	if c4&4 == 0 {
		goto aK
	}
	tB = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kf = tB - 4
	tC = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = tC - 1
	*(*int32)(unsafe.Add(a, uint32(kf))) = kg
	if kg != 0 {
		goto aK
	}
	tD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kh = tD - 4
	if kh == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, kh)
	a = m.M
	b = m.StepsLeft
aK:
	if bP == -1 {
		goto hZ
	}
	bQ = bP
h0:
	if bQ <= 1023 {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bQ
	kj = 65512
h2:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c5
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(kj)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bQ + 1
	goto aD
hX:
	if kb|0 != 0 {
		goto bC
	}
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(c5+bP<<1))))
	if tw == 0 {
		goto bC
	}
	goto hY
hZ:
	fe = 0
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = fe + 2
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(c5+fe))))
	if tE != 0 {
		fe = ki
		goto h3
	}
	bQ = (ki - 2) >> 1
	goto h0
h1:
	kj = bQ<<5 | 8
	goto h2
b6:
	V = 0
	tF = m.G0
	bR = tF - 16
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = V
	if l4 == V {
		h = V
		goto q
	}
	tG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < tG {
		h = V
		goto q
	}
	if d == 0 {
		goto h4
	}
	if l2 < 0 {
		goto bD
	}
	tH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if tH <= l2 {
		goto bD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(d)+88))
	kk = int32(uint32(ff) >> 28)
	if 14 < uint32(kk) {
		h = V
		goto q
	}
	fg = int32(1) << (uint(kk) % 32)
	if fg&16579 == 0 {
		goto h5
	}
	m.StepsLeft = b - 1
	tM = Fn8839(m, V, d, l4)
	a = m.M
	b = m.StepsLeft
	h = tM
q:
	m.G0 = bR + 16
	tU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < tU {
		goto h6
	}
	if h == 0 {
		goto h7
	}
	tV = *(*int32)(unsafe.Add(a, uint32(h)+88))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(tV)>>28))+uint32(_consts[62]))))
	switch tW {
	case 0:
		goto h8
	default:
	case 8:
		goto h9
	}
h7:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	t = h
	goto z
h4:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	h = V
	goto q
bD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	h = V
	goto q
ia:
	tN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kn = 12
	m.StepsLeft = b - 1
	tO = Fn8892(m, tN+20, ff, l2, bR+kn)
	a = m.M
	b = m.StepsLeft
	tP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	tR = *(*int32)(unsafe.Add(a, uint32(d+kn)))
	tS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	tT = Fn8846(m, tP, tO, tQ, l2, tR, tS, 0, V, l4)
	a = m.M
	b = m.StepsLeft
	h = tT
	goto q
h5:
	if fg&52 != 0 {
		goto ia
	}
	if fg&768 == 0 {
		h = V
		goto q
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	tI = Fn8894(m, kl+20, ff, l2)
	a = m.M
	b = m.StepsLeft
	km = 0
	tJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	tK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	tL = Fn8846(m, kl, tI, km, l2, tJ, tK, km, V, l4)
	a = m.M
	b = m.StepsLeft
	h = tL
	goto q
h6:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	t = h
	goto z
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fm
	D = l0 + 92
	bX = *(*int32)(unsafe.Add(a, uint32(c)+420))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if dd&16 == 0 {
		goto ib
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fm
	bZ = h
	goto J
h8:
	kB = c + 420
	kC = 0
	if l4 != 0 {
		goto ic
	}
id:
	fl = 0
bF:
	fm = fl
	goto bE
h9:
	C = 0
	c6 = c + 420
	tX = m.G0
	c7 = tX - 16
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = C
	if l4 == C {
		ak = C
		goto k
	}
	tY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < tY {
		ak = C
		goto k
	}
	if h == 0 {
		goto ie
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if tZ <= C {
		goto ig
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+88))
	switch int32(uint32(bS) >> 28) {
	case 0, 6:
		goto ih
	case 1, 7, 14:
		goto ii
	case 2, 4, 5:
		goto ij
	case 3:
		goto ik
	case 8, 9:
		goto il
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	ak = C
k:
	m.G0 = c7 + 16
	a3 = 1
	c8 = c + 416
	av = 0
	t9 = m.G0
	c9 = t9 - 16
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = av
	if l4 == av {
		W = av
		goto l
	}
	ua = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ua {
		W = av
		goto l
	}
	if h == 0 {
		goto im
	}
	ub = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if ub <= a3 {
		goto in
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)+88))
	switch int32(uint32(bT) >> 28) {
	case 0, 6:
		goto io
	case 1, 7, 14:
		goto ip
	case 2, 4, 5:
		goto iq
	case 3:
		goto ir
	case 8, 9:
		goto is
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	W = av
l:
	m.G0 = c9 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = W
	bU = *(*int32)(unsafe.Add(a, uint32(c)+416))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if da&16 == 0 {
		goto it
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	fm = ak
	goto bE
ie:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	ak = C
	goto k
ig:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	ak = C
	goto k
ii:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	ak = C
	goto k
ik:
	m.StepsLeft = b - 1
	t8 = Fn8843(m, h, bS, C, c6, l4)
	a = m.M
	b = m.StepsLeft
	ak = t8
	goto k
il:
	t5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	t6 = Fn8894(m, t5+20, bS, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t7 = Fn8843(m, h, t6, C, c6, l4)
	a = m.M
	b = m.StepsLeft
	ak = t7
	goto k
ij:
	t2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	t3 = Fn8892(m, t2+20, bS, C, c7+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t4 = Fn8843(m, h, t3, C, c6, l4)
	a = m.M
	b = m.StepsLeft
	ak = t4
	goto k
ih:
	t0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	t1 = Fn8876(m, t0+20, bS, c6)
	a = m.M
	b = m.StepsLeft
	ak = t1
	goto k
im:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	W = av
	goto l
in:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	W = av
	goto l
ip:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	W = av
	goto l
ir:
	m.StepsLeft = b - 1
	uk = Fn8843(m, h, bT, a3, c8, l4)
	a = m.M
	b = m.StepsLeft
	W = uk
	goto l
is:
	uh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	ui = Fn8894(m, uh+20, bT, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uj = Fn8843(m, h, ui, a3, c8, l4)
	a = m.M
	b = m.StepsLeft
	W = uj
	goto l
iq:
	ue = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	uf = Fn8892(m, ue+20, bT, a3, c9+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ug = Fn8843(m, h, uf, a3, c8, l4)
	a = m.M
	b = m.StepsLeft
	W = ug
	goto l
io:
	uc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	ud = Fn8876(m, uc+20, bT, c8)
	a = m.M
	b = m.StepsLeft
	W = ud
	goto l
it:
	db = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if db == 0 {
		goto iu
	}
	kr = -1
	ks = base.B2i32(bU == kr)
	if ks&0|base.B2i32(bU < kr) == 0 {
		goto iv
	}
iw:
	if da&4 == 0 {
		goto aN
	}
	uq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kt = uq - 4
	ur = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = ur - 1
	*(*int32)(unsafe.Add(a, uint32(kt))) = ku
	if ku != 0 {
		goto aN
	}
	us = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kv = us - 4
	if kv == 25542640 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1062(m, kv)
	a = m.M
	b = m.StepsLeft
aN:
	ut = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ut)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto aM
iu:
	if da&4 == 0 {
		goto aO
	}
	ul = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ko = ul - 4
	um = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = um - 1
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp
	if kp != 0 {
		goto aO
	}
	un = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kq = un - 4
	if kq == 25542640 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1062(m, kq)
	a = m.M
	b = m.StepsLeft
aO:
	uo = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(uo)
	goto aM
bG:
	if da&4 == 0 {
		goto aP
	}
	uu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kw = uu - 4
	uv = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = uv - 1
	*(*int32)(unsafe.Add(a, uint32(kw))) = kx
	if kx != 0 {
		goto aP
	}
	uw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ky = uw - 4
	if ky == 25542640 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, ky)
	a = m.M
	b = m.StepsLeft
aP:
	if bU == -1 {
		goto ix
	}
	bV = bU
iy:
	if bV <= 1023 {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bV
	kA = 65512
iA:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = db
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(kA)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bV + 1
	goto aM
iv:
	if ks|0 != 0 {
		goto bG
	}
	up = int32(*(*uint16)(unsafe.Add(a, uint32(db+bU<<1))))
	if up == 0 {
		goto bG
	}
	goto iw
ix:
	fh = 0
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = fh + 2
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(db+fh))))
	if ux != 0 {
		fh = kz
		goto iB
	}
	bV = (kz - 2) >> 1
	goto iy
iz:
	kA = bV<<5 | 8
	goto iA
ic:
	uy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < uy {
		fl = kC
		goto bF
	}
	if h != 0 {
		goto iC
	}
	kG = 1
iD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = kG
	goto id
iC:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if bW&-268435456 == 1610612736 {
		goto iE
	}
	if 268435455 < uint32(bW) {
		a5 = 0
		aD = kC
		goto G
	}
	if bW != 0 {
		goto iF
	}
	fk = 25856192
iG:
	uG = *(*int32)(unsafe.Add(a, uint32(fk)))
	a5 = uG
	aD = fk + 4
G:
	if kB != 0 {
		goto iH
	}
iI:
	if aD != 0 {
		fl = aD
		goto bF
	}
	kG = 17
	goto iD
iE:
	fi = bW & 268435455
	kD = *(*int32)(unsafe.Add(a, uint32(dc)+48))
	if fi < kD {
		goto iJ
	}
	uA = *(*int32)(unsafe.Add(a, uint32(dc)+28))
	L = uA + (fi-kD)<<1
iK:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if a4&64512 != 56320 {
		goto iL
	}
	if uint32(a4) <= 57326 {
		goto iM
	}
	if uint32(a4) <= 57342 {
		goto iN
	}
	uD = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	uE = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	a5 = uD | uE<<16
	aD = L + 6
	goto G
iJ:
	uz = *(*int32)(unsafe.Add(a, uint32(dc)+44))
	L = uz + fi<<1
	goto iK
iL:
	if a4 != 0 {
		goto iO
	}
	kF = L
iP:
	a5 = (kF - L) >> 1
	aD = L
	goto G
iO:
	kE = L
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = kE + 2
	uB = int32(*(*uint16)(unsafe.Add(a, uint32(fj))))
	if uB != 0 {
		kE = fj
		goto iQ
	}
	kF = fj
	goto iP
iM:
	a5 = a4 & 1023
	aD = L + 2
	goto G
iN:
	uC = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	a5 = uC | a4<<16 + 537985024
	aD = L + 4
	goto G
iF:
	uF = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	fk = uF + bW<<2
	goto iG
iH:
	*(*int32)(unsafe.Add(a, uint32(kB))) = a5
	goto iI
ib:
	de = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if de == 0 {
		goto iR
	}
	kK = -1
	kL = base.B2i32(bX == kK)
	if kL&0|base.B2i32(bX < kK) == 0 {
		goto iS
	}
iT:
	if dd&4 == 0 {
		goto aQ
	}
	uM = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kM = uM - 4
	uN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = uN - 1
	*(*int32)(unsafe.Add(a, uint32(kM))) = kN
	if kN != 0 {
		goto aQ
	}
	uO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kO = uO - 4
	if kO == 25542640 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, kO)
	a = m.M
	b = m.StepsLeft
aQ:
	uP = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(uP)
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	goto aL
iR:
	if dd&4 == 0 {
		goto aR
	}
	uH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kH = uH - 4
	uI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = uI - 1
	*(*int32)(unsafe.Add(a, uint32(kH))) = kI
	if kI != 0 {
		goto aR
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kJ = uJ - 4
	if kJ == 25542640 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1062(m, kJ)
	a = m.M
	b = m.StepsLeft
aR:
	uK = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(uK)
	goto aL
bH:
	if dd&4 == 0 {
		goto aS
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kP = uQ - 4
	uR = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = uR - 1
	*(*int32)(unsafe.Add(a, uint32(kP))) = kQ
	if kQ != 0 {
		goto aS
	}
	uS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kR = uS - 4
	if kR == 25542640 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn1062(m, kR)
	a = m.M
	b = m.StepsLeft
aS:
	if bX == -1 {
		goto iU
	}
	bY = bX
iV:
	if bY <= 1023 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bY
	kT = 65512
iX:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = de
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kT)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bY + 1
	goto aL
iS:
	if kL|0 != 0 {
		goto bH
	}
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(de+bX<<1))))
	if uL == 0 {
		goto bH
	}
	goto iT
iU:
	fn = 0
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = fn + 2
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(de+fn))))
	if uT != 0 {
		fn = kS
		goto iY
	}
	bY = (kS - 2) >> 1
	goto iV
iW:
	kT = bY<<5 | 8
	goto iX
b7:
	dg = k0
iZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(dg)+64))
	*(*int32)(unsafe.Add(a, uint32(dg)+64)) = u2 - 1
	k1 = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if k1 != 0 {
		dg = k1
		goto iZ
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, fo)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	goto cc
bY:
	di = k5
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(di)+64))
	*(*int32)(unsafe.Add(a, uint32(di)+64)) = u5 - 1
	k6 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	if k6 != 0 {
		di = k6
		goto i0
	}
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto b3
bS:
	dk = la
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(dk)+64))
	*(*int32)(unsafe.Add(a, uint32(dk)+64)) = u8 - 1
	lb = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if lb != 0 {
		dk = lb
		goto i1
	}
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn1062(m, fq)
	a = m.M
	b = m.StepsLeft
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
	goto bX
bQ:
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ve = *(*int32)(unsafe.Add(a, uint32(lg)))
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+212))
	m.StepsLeft = b - 1
	vl = m.T0[vf].(func(*base.Module, int32) float64)(m, lg)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0)+328)) = vl
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	vg = *(*int32)(unsafe.Add(a, uint32(lh)))
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+216))
	m.StepsLeft = b - 1
	vi = m.T0[vh].(func(*base.Module, int32) int32)(m, lh)
	a = m.M
	b = m.StepsLeft
	li = vi
	goto bR
}
func Fn10899(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	a := m.M
	var x, ow, J, fX, fY, fZ, f0, cN, v, f1, ad, i, cO, cP, f2, cQ int32
	var f3, cR, f4, f5, cS, f6, f7, cT, a5, ae, ox, af, f8, f9, ga, cU int32
	var gb, gc, a6, cV, oy, gd, cW, ge, oz, gf, cX, gg, gh, cY, gi, gj int32
	var K, gk, gl, a7, gm, gn, a8, gp, gq, gr, gs, V, cZ, c0, gt, a9 int32
	var c1, gu, oA, ag, oB, d, gv, oC, n, c, c2, c3, f, gw, c4, e int32
	var ba, bb, gx, c5, y, bc, gy, ah, gz, gA, gB, c6, gC, gD, gE, gF int32
	var oD, bd, be, ai, gG, oE, c7, w, gH, c8, c9, oF, oG, oH, gI, aj int32
	var gJ, gK, gL, da, gM, gN, gO, gP, oI, db, ak, dc, al, gQ, oJ, oK int32
	var gR, gS, bf, dd, gT, bg, am, gU, gV, gW, gX, gY, gZ, de, df, g0 int32
	var g1, g2, g3, dg, oL, g4, dh, g5, g6, W, o, X, an, bh, di, g7 int32
	var bi, g8, oM, g9, dj, dk, L, ha, bj, hb, oN, hc, oO, bk, oP, oQ int32
	var hd, oR, oS, he, hf, hg, hh, hi, oT, hj, hk, hl, bl, bm, hm, hn int32
	var dl, ho, hp, ao, hq, oU, hr, hs, ht, hu, bn, hv, dm, hw, oV, oW int32
	var oX, hx, dn, hy, hz, do, oY, hA, dp, bo, hB, oZ, o0, hC, dq, hD int32
	var hE, bp, hF, hG, hH, hI, hJ, h, dr, o1, ds, hK, bq, hL, dt, z int32
	var br, hM, ap, hN, hO, hP, du, hQ, hR, hS, hT, o2, bs, bt, aq, hU int32
	var N, ar, hV, dv, A, bu, hW, as, hX, hY, hZ, dw, h0, h1, h2, h3 int32
	var o3, bv, bw, at, h4, h5, h6, dx, o4, bx, p, h7, dy, dz, o5, o6 int32
	var o7, h8, au, h9, ia, ib, dA, ic, id, ie, ig, o8, dB, av, dC, aw int32
	var ih, o9, pa, ii, ij, by, dD, ik, bz, ax, il, im, in, io, ip, iq int32
	var dE, dF, ir, is, it, iu, dG, pb, iv, dH, iw, ix, Y, q, Z, ay int32
	var bA, dI, iy, bB, iz, pc, iA, dJ, dK, O, iB, bC, iC, pd, iD, pe int32
	var bD, pf, pg, iE, ph, pi, iF, iG, iH, iI, iJ, pj, iK, iL, iM, bE int32
	var bF, iN, iO, dL, iP, iQ, az, iR, pk, iS, iT, iU, iV, bG, iW, dM int32
	var iX, pl, pm, pn, iY, dN, iZ, i0, dO, po, i1, dP, bH, i2, pp, pq int32
	var i3, dQ, i4, i5, bI, i6, i7, bJ, i8, dR, B, bK, i9, aA, ja, jb int32
	var jc, dS, jd, je, jf, jg, pr, bL, bM, aB, jh, P, aC, ji, dT, C int32
	var bN, jj, aD, jk, jl, jm, dU, jn, jo, jp, jq, ps, bO, bP, aE, jr int32
	var js, jt, dV, pt, bQ, r, ju, dW, dX, pu, pv, pw, jv, aF, jw, jx int32
	var jy, dY, jz, jA, jB, jC, px, dZ, aG, d0, aH, jD, py, pz, jE, jF int32
	var bR, d1, jG, bS, aI, jH, jI, jJ, jK, jL, jM, d2, d3, jN, jO, jP int32
	var jQ, d4, pA, d5, bT, pB, jR, jS, pC, pD, d6, d7, jT, jU, j, bU int32
	var jV, d8, D, bV, jW, aJ, jX, jY, jZ, d9, j0, j1, j2, j3, pE, bW int32
	var bX, aK, j4, Q, aL, j5, ea, E, bY, j6, aM, j7, j8, j9, eb, ka int32
	var kb, kc, kd, pF, bZ, b0, aN, ke, kf, kg, ec, pG, b1, s, kh, ed int32
	var ee, pH, pI, pJ, ki, aO, kj, kk, kl, ef, km, kn, ko, kp, pK, eg int32
	var aP, eh, aQ, kq, pL, pM, kr, ks, b2, ei, kt, b3, aR, ku, kv, kw int32
	var kx, ky, kz, ej, ek, kA, kB, kC, kD, el, pN, k, kE, R, b4, kF int32
	var em, F, b5, kG, aS, kH, kI, kJ, en, kK, kL, kM, kN, pO, b6, b7 int32
	var aT, kO, S, aU, kP, eo, G, b8, kQ, aV, kR, kS, kT, ep, kU, kV int32
	var kW, kX, pP, b9, ca, aW, kY, kZ, k0, eq, pQ, cb, t, k1, er, es int32
	var pR, pS, pT, k2, aX, k3, k4, k5, et, k6, k7, k8, k9, pU, eu, aY int32
	var ev, aZ, la, pV, pW, lb, ew, cc, ex, lc, cd, a0, ld, le, lf, lg int32
	var lh, li, ey, ez, lj, lk, ll, lm, eA, pX, H, ln, pY, pZ, lo, ce int32
	var eB, lp, a1, lq, lr, ls, lt, lu, lv, eC, eD, lw, lx, ly, lz, eE int32
	var I, lA, lB, p0, p1, lC, cf, eF, lD, lE, a2, lF, lG, lH, lI, lJ int32
	var lK, eG, eH, lL, lM, lN, lO, eI, lP, lQ, p2, cg, lR, a3, a4, p3 int32
	var eJ, lS, lT, lU, T, eK, eL, lV, p4, eM, p5, ch, lW, aa int32
	var ci, lX, lY, p6, eN, lZ, p7, eO, l2, p8, eP, l3, p9, cj, ck, cl int64
	var l4, eQ, l5, cm, l6, eR, cn, eS, l7, l8, l9, eT, ma, mb, eU, eV int64
	var ab, mc, co, md, me, mf, mg, mh, eW, eX, mi, cp, mj, eY, eZ, mk int64
	var ml, mm, e0, e1, mn, mo, mp, mq, e2, e3, mr, cq, ms, mt, e4, e5 int64
	var mu, e6, mv, mw, mx, l, my, qa, qb, qc, qd, qe, qf, qg, qh, qi int64
	var qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, mz, qt, mA, mB, qu, mC int64
	var e7, e8, mD, qv, e9, mE, mF, cr, fa, mG, mH, qw, mI, qx, mJ, fb int64
	var fc, mK, qy, fd, mL, mM, cs, g, mN, ct, mO, qz, fe, ff, mP, mQ int64
	var mR, mS, mT, mU, cu, mV, mW, fg, fh, mX, mY, mZ, fi, cv, m0, qA int64
	var m1, m2, qB, m3, fj, fk, m4, qC, fl, m5, m6, cw, fm, m7, m8, qD int64
	var m9, qE, na, fn, fo, nb, qF, fp, nc, nd, cx, cy, fq, ne, nf, ng int64
	var nh, ni, nj, cz, nk, nl, fr, fs, nm, nn, no, ft, cA, np, qG, nq int64
	var nr, qH, ns, fu, fv, nt, qI, fw, nu, nv, cB, fx, nw, nx, qJ, ny int64
	var qK, nz, fy, fz, nA, qL, fA, nB, nC, cC, cD, fB, nD, nE, nF, nG int64
	var nH, nI, cE, nJ, nK, fC, fD, nL, nM, nN, fE, cF, nO, qM, nP, nQ int64
	var qN, nR, fF, fG, nS, qO, fH, nT, nU, cG, fI, nV, nW, qP, nX, qQ int64
	var nY, fJ, fK, nZ, qR, fL, n0, n1, cH, fM, n2, n3, n4, n5, n6, n7 int64
	var cI, n8, n9, fN, fO, oa, ob, oc, fP, cJ, od, qS, oe, of, qT, og int64
	var fQ, fR, oh, qU, fS, oi, oj, cK, fT, ok, ol, qV, om, qW, on, fU int64
	var fV, oo, qX, fW, op, oq, cL int64
	var or, qY, os, qZ, ot, q0, q1, cM, U, ac, ou, ov, u float64
	_ = oA
	x = 0
	ow = m.G0
	J = ow - 32
	m.G0 = J
	ci = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = ci
	fX = J + 24
	fY = J + 8
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	if fZ == x {
		U = float64(0)
		goto g
	}
	f0 = -1073741823
	if l1 <= f0 {
		goto Q
	}
	cN = l1
R:
	if 1073741823 <= cN {
		goto S
	}
	v = cN
T:
	f1 = fZ + v
	if 309 < f1 {
		U = math.Float64frombits(uint64(0x7ff0000000000000))
		goto g
	}
	if f1 < -323 {
		goto U
	}
	lX = *(*int64)(unsafe.Add(a, uint32(fY)))
	ad = base.I32_wrap_i64(lX)
	i = base.I32_wrap_i64(int64(uint64(lX) >> 32))
	if 16 <= i {
		goto z
	}
	if 4294967274 <= uint32(v) {
		goto V
	}
	if uint32(v) <= 22 {
		goto W
	}
	cR = 0
	if l1 < cR {
		goto A
	}
	f4 = 15 - i
	f5 = v - f4
	if 22 < f5 {
		goto A
	}
	if i <= 0 {
		goto X
	}
	cS = cR
	l2 = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = int64(*(*int8)(unsafe.Add(a, uint32(cS+ad))))
	eP = p8 + l2*10 - 48
	f6 = cS + 1
	if i <= f6 {
		goto Z
	}
	if uint64(eP) < 1844674407370955161 {
		cS = f6
		l2 = eP
		goto Y
	}
Z:
	ot = base.F64_convert_i64_u(eP)
aa:
	f7 = 3
	q0 = *(*float64)(unsafe.Add(a, uint32(f4<<(uint(f7)%32))+uint32(_consts[63])))
	q1 = *(*float64)(unsafe.Add(a, uint32(f5<<(uint(f7)%32))+uint32(_consts[63])))
	U = base.F64_mul(base.F64_mul(ot, q0), q1)
g:
	*(*float64)(unsafe.Add(a, uint32(fX))) = U
	gu = 1
ab:
	ac = *(*float64)(unsafe.Add(a, uint32(J)+24))
	if gu != 0 {
		u = ac
		goto b
	}
	l = base.I64_reinterpret_f64(ac)
	oA = base.B2i32(l&9218868437227405312 == 0)
	if l&9218868437227405312 == 0 {
		goto ac
	}
	my = 9007199254740993
ad:
	if l&9218868437227405312 == 0 {
		goto ae
	}
	ag = base.I32_wrap_i64(int64(uint64(l)>>52))&2047 - 1076
af:
	oB = m.G0
	d = oB - 1056
	m.G0 = d
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+540)) = gv
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ci
	oC = m.G0
	n = oC - 528
	m.G0 = n
	c = d + 540
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	c2 = d + 8
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if c3 < 19 {
		goto ag
	}
	f = *(*int32)(unsafe.Add(a, uint32(c2)))
	gw = 16
	c4 = c3
	e = x
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qa = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+18)))))
	qb = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+17)))))
	qc = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+gw)))))
	qd = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+15)))))
	qe = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+14)))))
	qf = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+13)))))
	qg = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+12)))))
	qh = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+11)))))
	qi = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+10)))))
	qj = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+9)))))
	qk = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+8)))))
	ql = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+7)))))
	qm = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+6)))))
	qn = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+5)))))
	qo = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+4)))))
	qp = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+3)))))
	qq = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+2)))))
	qr = int64(*(*int8)(unsafe.Add(a, uint32(e+(f+1)))))
	qs = int64(*(*int8)(unsafe.Add(a, uint32(e+f))))
	ba = 19
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bb == 0 {
		goto f
	}
	if bb&65535 != 0 {
		goto ai
	}
	oE = base.I32_rem_u_s(int32(12), int32(13))
	c7 = 19 + oE - 25
	w = 0
aj:
	if c7 <= 0 {
		ak = w
		goto B
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c7<<2)+uint32(_consts[64])))
	switch gH {
	case 0:
		goto ak
	case 1:
		ak = w
		goto B
	default:
	}
	if w&65535 == 0 {
		goto f
	}
	c8 = 0
	c9 = base.I32_extend16_s(w)
	if c9 <= c8 {
		goto al
	}
	gI = d + 544
	fa = base.I64_extend_i32_u(gH)
	mG = 0
	if w&65535 != 1 {
		goto am
	}
	gM = c8
	mK = mG
an:
	gN = gI + gM<<2
	qy = int64(*(*uint32)(unsafe.Add(a, uint32(gN))))
	fd = qy*fa + mK
	*(*int32)(unsafe.Add(a, uint32(gN))) = base.I32_wrap_i64(fd) & 268435455
	mL = int64(uint64(fd) >> 28)
	mM = fd
ao:
	if uint64(mM) < 268435456 {
		dc = w
		al = c9
		goto ap
	}
	gO = w
	cs = mL
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = base.I32_extend16_s(gO)
	if 128 <= gP {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(gI+gP<<2))) = base.I32_wrap_i64(cs) & 268435455
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	db = oI + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(db)
	if 268435455 < uint64(cs) {
		gO = db
		cs = int64(uint64(cs) >> 28)
		goto aq
	}
	ak = db
B:
	if ak&65535 == 0 {
		goto f
	}
	dc = ak
	al = base.I32_extend16_s(ak)
ap:
	gQ = base.I32_div_s(ba, int32(28))
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	oK = gQ + oJ
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(oK)
	gR = base.I32_extend16_s(dc)
	if 128 <= gR {
		goto n
	}
	if gR <= 0 {
		goto f
	}
	gS = 28
	bf = ba - gQ*gS
	dd = gS - bf
	gT = d + 544
	bg = 0
	if al != 1 {
		goto ar
	}
	g0 = bg
	g1 = bg
as:
	g2 = gT + g1<<2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = int32(int64(g3<<(uint(bf)%32))+int64(g0)) & 268435455
	dg = int32(uint32(g3) >> (uint(dd) % 32))
at:
	if dg == 0 {
		goto f
	}
	oL = dc + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(oL)
	*(*int32)(unsafe.Add(a, uint32(gT+al<<2))) = dg
f:
	g = 10
	mN = qa + (qb+(qc+(qd+(qe+(qf+(qg+(qh+(qi+(qj+(qk+(ql+(qm+(qn+(qo+(qp+(qq+(qr+qs*g)*g)*g)*g)*g)*g)*g)*g)*g)*g)*g)*g)*g)*g)*g)*g)*g)*g + 2006898887795321520
	if base.B2i32(mN == 0) == 0 {
		goto au
	}
av:
	hH = 19
	hI = e + hH
	hJ = c4 - hH
	if 37 < uint32(c4) {
		c4 = hJ
		e = hI
		goto ah
	}
	h = hJ
	dr = hI
aw:
	if 0 < h {
		goto ax
	}
	if h == 0 {
		goto a
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bJ == 0 {
		goto a
	}
	if h < 27 {
		goto ay
	}
	i8 = d + 544
	dR = h
	B = bJ
	bK = bJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = B & 65535
	if i9 == 0 {
		goto aA
	}
	if base.I32_extend16_s(B) <= 0 {
		bM = B
		aB = bK
		goto o
	}
	if i9 == 1 {
		goto aB
	}
	aA = d + 548
	ja = 0
	fq = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = aA - 4
	ne = int64(*(*uint32)(unsafe.Add(a, uint32(jb))))
	nf = 4195354525
	ng = 268435455
	nh = ne*nf + fq&ng
	jc = 268435455
	*(*int32)(unsafe.Add(a, uint32(jb))) = base.I32_wrap_i64(nh) & jc
	ni = int64(*(*uint32)(unsafe.Add(a, uint32(aA))))
	nj = 27755575600
	cz = 28
	nk = ne*nj + int64(uint64(fq)>>(uint(cz)%64)) + int64(uint64(nh)>>(uint(cz)%64))
	nl = ni*nf + nk&ng
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.I32_wrap_i64(nl) & jc
	fr = ni*nj + int64(uint64(nk)>>(uint(cz)%64)) + int64(uint64(nl)>>(uint(cz)%64))
	dS = ja + 2
	if B&32766 != dS {
		aA = aA + 8
		ja = dS
		fq = fr
		goto aC
	}
	if B&1 == 0 {
		ft = fr
		goto aD
	}
	jd = dS
	fs = fr
aE:
	je = i8 + jd<<2
	nm = int64(*(*uint32)(unsafe.Add(a, uint32(je))))
	nn = nm*4195354525 + fs&268435455
	*(*int32)(unsafe.Add(a, uint32(je))) = base.I32_wrap_i64(nn) & 268435455
	no = 28
	ft = nm*27755575600 + int64(uint64(fs)>>(uint(no)%64)) + int64(uint64(nn)>>(uint(no)%64))
aD:
	if ft == 0 {
		bM = B
		aB = bK
		goto o
	}
	jf = B
	cA = ft
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = base.I32_extend16_s(jf)
	if 128 <= jg {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i8+jg<<2))) = base.I32_wrap_i64(cA) & 268435455
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bL = pr + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bL)
	if 268435455 < uint64(cA) {
		jf = bL
		cA = int64(uint64(cA) >> 28)
		goto aF
	}
	bM = bL
	aB = bL
o:
	jh = dR - 27
	if 53 < dR {
		dR = jh
		B = bM
		bK = aB
		goto az
	}
	P = jh
	aC = aB
aG:
	if P < 13 {
		bQ = P
		r = aC
		goto C
	}
	if aC&65535 != 0 {
		goto aH
	}
	js = 0
	jt = P - 25
	if uint32(jt) <= uint32(P) {
		goto aI
	}
	dV = js
aJ:
	pt = base.I32_rem_u_s(dV+12, int32(13))
	bQ = P - dV + pt - 25
	r = js
C:
	if bQ <= 0 {
		aG = r
		goto D
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[64])))
	switch ju {
	case 0:
		goto aK
	case 1:
		aG = r
		goto D
	default:
	}
	if r&65535 == 0 {
		goto a
	}
	dW = 0
	dX = base.I32_extend16_s(r)
	if dX <= dW {
		goto aL
	}
	jv = d + 544
	fx = base.I64_extend_i32_u(ju)
	nw = 0
	if r&65535 != 1 {
		goto aM
	}
	jz = dW
	nA = nw
aN:
	jA = jv + jz<<2
	qL = int64(*(*uint32)(unsafe.Add(a, uint32(jA))))
	fA = qL*fx + nA
	*(*int32)(unsafe.Add(a, uint32(jA))) = base.I32_wrap_i64(fA) & 268435455
	nB = int64(uint64(fA) >> 28)
	nC = fA
aO:
	if uint64(nC) < 268435456 {
		d0 = r
		aH = dX
		goto aP
	}
	jB = r
	cC = nB
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = base.I32_extend16_s(jB)
	if 128 <= jC {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(jv+jC<<2))) = base.I32_wrap_i64(cC) & 268435455
	px = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	dZ = px + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dZ)
	if 268435455 < uint64(cC) {
		jB = dZ
		cC = int64(uint64(cC) >> 28)
		goto aQ
	}
	aG = dZ
D:
	if aG&65535 == 0 {
		goto a
	}
	d0 = aG
	aH = base.I32_extend16_s(aG)
aP:
	jD = base.I32_div_s(h, int32(28))
	py = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	pz = jD + py
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(pz)
	jE = base.I32_extend16_s(d0)
	if 128 <= jE {
		goto i
	}
	if jE <= 0 {
		goto a
	}
	jF = 28
	bR = h - jD*jF
	d1 = jF - bR
	jG = d + 544
	bS = 0
	if aH != 1 {
		goto aR
	}
	jN = bS
	jO = bS
aS:
	jP = jG + jO<<2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = int32(int64(jQ<<(uint(bR)%32))+int64(jN)) & 268435455
	d4 = int32(uint32(jQ) >> (uint(d1) % 32))
aT:
	if d4 == 0 {
		goto a
	}
	pA = d0 + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(pA)
	*(*int32)(unsafe.Add(a, uint32(jG+aH<<2))) = d4
a:
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if 0 < d5 {
		goto aU
	}
	if d5 != 0 {
		goto E
	}
aV:
	pC = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(pC)
E:
	m.G0 = n + 528
	pD = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(pD)
	d6 = d + 28
	d7 = d6
	cD = my | l<<1&9007199254740990
	jT = x
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = base.I32_wrap_i64(cD) & 268435455
	jU = jT + 1
	if 268435455 < uint64(cD) {
		d7 = d7 + 4
		cD = int64(uint64(cD) >> 28)
		jT = jU
		goto aW
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(jU)
	if 0 <= l1 {
		goto aX
	}
	k = d + 24
	kE = 0
	R = kE - l1
	if R == kE {
		goto c
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if b4 == 0 {
		goto c
	}
	if R < 27 {
		goto aY
	}
	kF = d + 28
	em = R
	F = b4
	b5 = b4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = F & 65535
	if kG == 0 {
		goto a0
	}
	if base.I32_extend16_s(F) <= 0 {
		b7 = F
		aT = b5
		goto p
	}
	if kG == 1 {
		goto a1
	}
	aS = d + 32
	kH = 0
	fM = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = aS - 4
	n2 = int64(*(*uint32)(unsafe.Add(a, uint32(kI))))
	n3 = 4195354525
	n4 = 268435455
	n5 = n2*n3 + fM&n4
	kJ = 268435455
	*(*int32)(unsafe.Add(a, uint32(kI))) = base.I32_wrap_i64(n5) & kJ
	n6 = int64(*(*uint32)(unsafe.Add(a, uint32(aS))))
	n7 = 27755575600
	cI = 28
	n8 = n2*n7 + int64(uint64(fM)>>(uint(cI)%64)) + int64(uint64(n5)>>(uint(cI)%64))
	n9 = n6*n3 + n8&n4
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.I32_wrap_i64(n9) & kJ
	fN = n6*n7 + int64(uint64(n8)>>(uint(cI)%64)) + int64(uint64(n9)>>(uint(cI)%64))
	en = kH + 2
	if F&32766 != en {
		aS = aS + 8
		kH = en
		fM = fN
		goto a2
	}
	if F&1 == 0 {
		fP = fN
		goto a3
	}
	kK = en
	fO = fN
a4:
	kL = kF + kK<<2
	oa = int64(*(*uint32)(unsafe.Add(a, uint32(kL))))
	ob = oa*4195354525 + fO&268435455
	*(*int32)(unsafe.Add(a, uint32(kL))) = base.I32_wrap_i64(ob) & 268435455
	oc = 28
	fP = oa*27755575600 + int64(uint64(fO)>>(uint(oc)%64)) + int64(uint64(ob)>>(uint(oc)%64))
a3:
	if fP == 0 {
		b7 = F
		aT = b5
		goto p
	}
	kM = F
	cJ = fP
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = base.I32_extend16_s(kM)
	if 128 <= kN {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(kF+kN<<2))) = base.I32_wrap_i64(cJ) & 268435455
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	b6 = pO + 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b6)
	if 268435455 < uint64(cJ) {
		kM = b6
		cJ = int64(uint64(cJ) >> 28)
		goto a5
	}
	b7 = b6
	aT = b6
p:
	kO = em - 27
	if 53 < em {
		em = kO
		F = b7
		b5 = aT
		goto aZ
	}
	S = kO
	aU = aT
a6:
	if S < 13 {
		cb = S
		t = aU
		goto F
	}
	if aU&65535 != 0 {
		goto a7
	}
	kZ = 0
	k0 = S - 25
	if uint32(k0) <= uint32(S) {
		goto a8
	}
	eq = kZ
a9:
	pQ = base.I32_rem_u_s(eq+12, int32(13))
	cb = S - eq + pQ - 25
	t = kZ
F:
	if cb <= 0 {
		aY = t
		goto G
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[64])))
	switch k1 {
	case 0:
		goto ba
	case 1:
		aY = t
		goto G
	default:
	}
	if t&65535 == 0 {
		goto c
	}
	er = 0
	es = base.I32_extend16_s(t)
	if es <= er {
		goto bb
	}
	k2 = d + 28
	fT = base.I64_extend_i32_u(k1)
	ok = 0
	if t&65535 != 1 {
		goto bc
	}
	k6 = er
	oo = ok
bd:
	k7 = k2 + k6<<2
	qX = int64(*(*uint32)(unsafe.Add(a, uint32(k7))))
	fW = qX*fT + oo
	*(*int32)(unsafe.Add(a, uint32(k7))) = base.I32_wrap_i64(fW) & 268435455
	op = int64(uint64(fW) >> 28)
	oq = fW
be:
	if uint64(oq) < 268435456 {
		ev = t
		aZ = es
		goto bf
	}
	k8 = t
	cL = op
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = base.I32_extend16_s(k8)
	if 128 <= k9 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k2+k9<<2))) = base.I32_wrap_i64(cL) & 268435455
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	eu = pU + 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(eu)
	if 268435455 < uint64(cL) {
		k8 = eu
		cL = int64(uint64(cL) >> 28)
		goto bg
	}
	aY = eu
G:
	if aY&65535 == 0 {
		goto c
	}
	ev = aY
	aZ = base.I32_extend16_s(aY)
bf:
	la = base.I32_div_s(R, int32(28))
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	pW = la + pV
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(pW)
	lb = base.I32_extend16_s(ev)
	if 128 <= lb {
		goto j
	}
	if lb <= 0 {
		goto c
	}
	ew = 28
	cc = R - la*ew
	ex = ew - cc
	lc = d + ew
	cd = 0
	if aZ != 1 {
		goto bh
	}
	lj = cd
	lk = cd
bi:
	ll = lc + lk<<2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = int32(int64(lm<<(uint(cc)%32))+int64(lj)) & 268435455
	eA = int32(uint32(lm) >> (uint(ex) % 32))
bj:
	if eA == 0 {
		goto c
	}
	pX = ev + 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(pX)
	*(*int32)(unsafe.Add(a, uint32(lc+aZ<<2))) = eA
c:
	if 0 < ag {
		goto bk
	}
	I = int32(*(*int16)(unsafe.Add(a, uint32(d)+540)))
	if I == 0 {
		goto h
	}
	lA = 0 - ag
	lB = base.I32_div_u_s(lA&65535, int32(28))
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+542)))
	p1 = lB + p0
	*(*uint16)(unsafe.Add(a, uint32(d)+542)) = uint16(p1)
	if 128 <= I {
		goto q
	}
	if I <= 0 {
		goto h
	}
	lC = 28
	cf = (lA - lB*lC) & 65535
	eF = lC - cf
	lD = d + 544
	lE = 0
	if I != 1 {
		goto bl
	}
	lL = lE
	lM = x
bm:
	lN = lD + lM<<2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = int32(int64(lO<<(uint(cf)%32))+int64(lL)) & 268435455
	eI = int32(uint32(lO) >> (uint(eF) % 32))
bn:
	if eI == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(lD+I<<2))) = eI
	lP = I
	lQ = d + 540
bo:
	p2 = lP + 1
	*(*uint16)(unsafe.Add(a, uint32(lQ))) = uint16(p2)
h:
	cg = int32(*(*int16)(unsafe.Add(a, uint32(d)+542)))
	lR = int32(*(*int16)(unsafe.Add(a, uint32(d)+540)))
	a3 = cg + lR
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(d)+26)))
	p3 = int32(*(*int16)(unsafe.Add(a, uint32(d)+24)))
	eJ = a4 + p3
	if a3 < eJ {
		goto bp
	}
	lS = 1
	if eJ < a3 {
		aa = lS
		goto k
	}
	lT = 2
	if a4 < cg {
		goto bq
	}
	lU = cg
br:
	T = a3
	eK = d + 24 + (a3<<(uint(lT)%32) - a4<<(uint(lT)%32))
	eL = d + 540 + lR<<2
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T <= lU {
		goto bt
	}
	lV = 0
	if base.B2i32(T <= a4)|base.B2i32(eJ < T) == lV {
		goto bu
	}
	eM = lV
bv:
	if T <= cg {
		ch = 0
		goto H
	}
	if a3 < T {
		ch = 0
		goto H
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	ch = p5
H:
	if uint32(ch) < uint32(eM) {
		goto bw
	}
	lW = 4
	if uint32(ch) <= uint32(eM) {
		T = T - 1
		eK = eK - lW
		eL = eL - lW
		goto bs
	}
	aa = lS
k:
	m.G0 = d + 1056
	if aa < 0 {
		u = ac
		goto b
	}
	if aa != 0 {
		goto bx
	}
	if l&1 == 0 {
		u = ac
		goto b
	}
	if l < 0 {
		goto by
	}
	u = base.F64_reinterpret_i64(l + 1)
b:
	m.G0 = J + 32
	m.StepsLeft = b
	return u
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cN = f0
	goto R
S:
	v = 1073741823
	goto T
U:
	U = float64(0)
	goto g
r:
	if ae != i {
		goto bz
	}
	cl = ck
	l4 = 0
	af = v
bA:
	f8 = 0
	if uint64(cl) <= 18014398509481983 {
		goto bB
	}
	cU = f8
	cm = cl
bC:
	if 0 <= cm {
		goto bD
	}
	a6 = cU
	cn = cm
bE:
	if af < -348 {
		U = float64(0)
		goto g
	}
	eS = l4 << (uint(base.I64_extend_i32_u(0-a6)) % 64)
	cV = (af<<1 + 696) & -16
	oy = int32(*(*int16)(unsafe.Add(a, uint32(cV)+uint32(_consts[65]))))
	l7 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[66])))
	gd = int32(*(*int16)(unsafe.Add(a, uint32(cV)+uint32(_consts[67]))))
	if gd != af {
		goto bF
	}
	eU = cn
	eV = eS
	gf = a6
bG:
	cX = gf + oy - -64
	ab = 32
	mc = int64(uint64(eU) >> (uint(ab) % 64))
	co = 4294967295
	md = l7 & co
	me = mc * md
	mf = int64(uint64(l7) >> (uint(ab) % 64))
	mg = eU & co
	mh = mf * mg
	eW = int64(uint64(me)>>(uint(ab)%64)) + mc*mf + int64(uint64(mh)>>(uint(ab)%64)) + int64(uint64(me&co+int64(uint64(mg*md)>>(uint(ab)%64))+mh&co+2147483648)>>(uint(ab)%64))
	if 18014398509481983 < uint64(eW) {
		goto bH
	}
	gg = cX
	eX = eW
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = gg - 10
	mi = eX << 10
	if uint64(eX) < 17592186044416 {
		gg = gh
		eX = mi
		goto bI
	}
	cY = gh
	cp = mi
bJ:
	if 0 <= cp {
		goto bK
	}
	K = cY
	eZ = cp
bL:
	if eV == 0 {
		goto bM
	}
	mk = 9
bN:
	ml = (mk + eV) << (uint(base.I64_extend_i32_u(cX-K)) % 64)
	gk = K + 1138
	if uint32(gk) <= uint32(K - -64) {
		goto bO
	}
	gl = 0
bP:
	if -1086 < K {
		goto bQ
	}
	a7 = gl
bR:
	if 3 < uint32(a7) {
		goto bS
	}
	gm = 4 - a7
	mm = base.I64_extend_i32_u(gm)
	gn = gm + K
	e0 = int64(uint64(eZ) >> (uint(mm) % 64))
	e1 = int64(uint64(ml)>>(uint(mm)%64)) + 9
	a8 = 60
bT:
	gp = gn + a8
	mn = base.I64_extend_i32_u(a8)
	mo = -1
	mp = e0 & (mo<<(uint(mn)%64) ^ mo) << 3
	mq = int64(8) << (uint(base.I64_extend_i32_u(a8-1)) % 64)
	gq = base.B2i32(uint64(mq+e1) <= uint64(mp))
	e2 = int64(uint64(e0)>>(uint(mn)%64)) + base.I64_extend_i32_u(gq)
	if 9007199254740992 <= uint64(e2) {
		goto bU
	}
	V = gp
	cq = e2
bV:
	if 971 < V {
		cM = math.Float64frombits(uint64(0x7ff0000000000000))
		goto I
	}
	if V < -1074 {
		cM = float64(0)
		goto I
	}
	ms = cq & 4503599627370496
	mt = 0
	if base.B2i32(V == -1074)|base.B2i32(ms != mt) == 0 {
		goto bW
	}
	a9 = V
	e6 = cq
	c1 = base.B2i32(ms == mt)
J:
	mv = base.I64_extend_i32_u(a9+1075) << 52
	if c1 != 0 {
		goto bX
	}
	mw = mv
bY:
	if a9 == -1074 {
		goto bZ
	}
	mx = mv
b0:
	cM = base.F64_reinterpret_i64(e6&4503599627370495 | mx)
I:
	*(*float64)(unsafe.Add(a, uint32(fX))) = cM
	gu = base.B2i32(uint64(mp) <= uint64(mq-e1)) | gq | base.F64_eq(cM, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto ab
z:
	cT = 0
	l3 = 0
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p9 = int64(*(*int8)(unsafe.Add(a, uint32(cT+ad))))
	cj = p9 + l3*10 - 48
	a5 = cT + 1
	if i <= a5 {
		ae = a5
		ck = cj
		goto r
	}
	if uint64(cj) < 1844674407370955161 {
		cT = a5
		l3 = cj
		goto b1
	}
	ae = a5
	ck = cj
	goto r
V:
	cO = 0
	if i <= cO {
		goto b2
	}
	cP = cO
	lY = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p6 = int64(*(*int8)(unsafe.Add(a, uint32(cP+ad))))
	eN = p6 + lY*10 - 48
	f2 = cP + 1
	if i <= f2 {
		goto b4
	}
	if uint64(eN) < 1844674407370955161 {
		cP = f2
		lY = eN
		goto b3
	}
b4:
	or = base.F64_convert_i64_u(eN)
b5:
	qY = *(*float64)(unsafe.Add(a, uint32((cO-v)<<3)+uint32(_consts[63])))
	U = base.F64_div(or, qY)
	goto g
b2:
	or = float64(0)
	goto b5
W:
	if i <= 0 {
		goto b6
	}
	cQ = 0
	lZ = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = int64(*(*int8)(unsafe.Add(a, uint32(cQ+ad))))
	eO = p7 + lZ*10 - 48
	f3 = cQ + 1
	if i <= f3 {
		goto b8
	}
	if uint64(eO) < 1844674407370955161 {
		cQ = f3
		lZ = eO
		goto b7
	}
b8:
	os = base.F64_convert_i64_u(eO)
b9:
	qZ = *(*float64)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[63])))
	U = base.F64_mul(os, qZ)
	goto g
b6:
	os = float64(0)
	goto b9
A:
	if 0 < i {
		goto z
	}
	ae = cR
	ck = 0
	goto r
X:
	ot = float64(0)
	goto aa
bz:
	ox = int32(*(*int8)(unsafe.Add(a, uint32(ae+ad))))
	cl = ck + base.I64_extend_i32_u(base.B2i32(52 < ox))
	l4 = 4
	af = i + v - ae
	goto bA
bB:
	f9 = f8
	eQ = cl
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = f9 - 10
	l5 = eQ << 10
	if uint64(eQ) < 17592186044416 {
		f9 = ga
		eQ = l5
		goto ca
	}
	cU = ga
	cm = l5
	goto bC
bD:
	gb = cU
	l6 = cm
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = gb - 1
	eR = l6 << 1
	if 0 <= eR {
		gb = gc
		l6 = eR
		goto cb
	}
	a6 = gc
	cn = eR
	goto bE
bF:
	cW = af - gd
	if 8 <= uint32(cW) {
		goto q
	}
	ge = cW - 1
	l8 = *(*int64)(unsafe.Add(a, uint32(ge<<3)+uint32(_consts[68])))
	l9 = l8 * (cn & 4294967295)
	eT = 32
	ma = 2147483648
	if 19-i < cW {
		goto cc
	}
	mb = eS
cd:
	oz = *(*int32)(unsafe.Add(a, uint32(ge<<2)+uint32(_consts[69])))
	eU = int64(uint64(l9)>>(uint(eT)%64)) + l8*int64(uint64(cn)>>(uint(eT)%64)) + int64(uint64(l9&ma+ma)>>(uint(eT)%64))
	eV = mb
	gf = oz + a6
	goto bG
cc:
	mb = eS + 4
	goto cd
bH:
	cY = cX
	cp = eW
	goto bJ
bK:
	gi = cY
	mj = cp
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = gi - 1
	eY = mj << 1
	if 0 <= eY {
		gi = gj
		mj = eY
		goto ce
	}
	K = gj
	eZ = eY
	goto bL
bM:
	mk = 8
	goto bN
bO:
	gl = gk
	goto bP
bQ:
	a7 = 53
	goto bR
bS:
	gn = K
	e0 = eZ
	e1 = ml
	a8 = 64 - a7
	goto bT
bU:
	gr = gp
	e3 = e2
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = gr + 1
	mr = int64(uint64(e3) >> 1)
	if 18014398509481983 < uint64(e3) {
		gr = gs
		e3 = mr
		goto cf
	}
	V = gs
	cq = mr
	goto bV
bW:
	cZ = V
	e4 = cq
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = cZ - 1
	e5 = e4 << 1
	mu = e4 & 2251799813685248
	gt = base.B2i32(mu == 0)
	if cZ < -1072 {
		a9 = c0
		e6 = e5
		c1 = gt
		goto J
	}
	if mu == 0 {
		cZ = c0
		e4 = e5
		goto cg
	}
	a9 = c0
	e6 = e5
	c1 = gt
	goto J
bX:
	mw = 0
	goto bY
bZ:
	mx = mw
	goto b0
ac:
	my = 1
	goto ad
ae:
	ag = -1075
	goto af
ag:
	h = c3
	dr = x
	goto aw
n:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gx = d + 544
	c5 = ba
	y = bb
	bc = bb
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = y & 65535
	if gy == 0 {
		goto ci
	}
	if base.I32_extend16_s(y) <= 0 {
		be = y
		ai = bc
		goto s
	}
	if gy == 1 {
		goto cj
	}
	ah = d + 548
	gz = 0
	mz = 0
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = ah - 4
	qt = int64(*(*uint32)(unsafe.Add(a, uint32(gA))))
	mA = 1220703125
	mB = qt*mA + mz
	gB = 268435455
	*(*int32)(unsafe.Add(a, uint32(gA))) = base.I32_wrap_i64(mB) & gB
	qu = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	mC = 28
	e7 = qu*mA + int64(uint64(mB)>>(uint(mC)%64))
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.I32_wrap_i64(e7) & gB
	e8 = int64(uint64(e7) >> (uint(mC) % 64))
	c6 = gz + 2
	if y&32766 != c6 {
		ah = ah + 8
		gz = c6
		mz = e8
		goto ck
	}
	if y&1 == 0 {
		mE = e8
		mF = e7
		goto cl
	}
	gC = c6
	mD = e8
cm:
	gD = gx + gC<<2
	qv = int64(*(*uint32)(unsafe.Add(a, uint32(gD))))
	e9 = qv*1220703125 + mD
	*(*int32)(unsafe.Add(a, uint32(gD))) = base.I32_wrap_i64(e9) & 268435455
	mE = int64(uint64(e9) >> 28)
	mF = e9
cl:
	if uint64(mF) < 268435456 {
		be = y
		ai = bc
		goto s
	}
	gE = y
	cr = mE
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = base.I32_extend16_s(gE)
	if 128 <= gF {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(gx+gF<<2))) = base.I32_wrap_i64(cr) & 268435455
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bd = oD + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bd)
	if 268435455 < uint64(cr) {
		gE = bd
		cr = int64(uint64(cr) >> 28)
		goto cn
	}
	be = bd
	ai = bd
s:
	gG = c5 - 13
	if 25 < c5 {
		c5 = gG
		y = be
		bc = ai
		goto ch
	}
	c7 = gG
	w = ai
	goto aj
ci:
	be = 0
	ai = bc
	goto s
cj:
	gC = 0
	mD = 0
	goto cm
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto f
al:
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	oG = base.I32_div_s(ba, int32(28))
	oH = oF + oG
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(oH)
	goto f
am:
	aj = d + 548
	gJ = c8
	mH = mG
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = aj - 4
	qw = int64(*(*uint32)(unsafe.Add(a, uint32(gK))))
	mI = qw*fa + mH
	gL = 268435455
	*(*int32)(unsafe.Add(a, uint32(gK))) = base.I32_wrap_i64(mI) & gL
	qx = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	mJ = 28
	fb = qx*fa + int64(uint64(mI)>>(uint(mJ)%64))
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.I32_wrap_i64(fb) & gL
	fc = int64(uint64(fb) >> (uint(mJ) % 64))
	da = gJ + 2
	if c9&32766 != da {
		aj = aj + 8
		gJ = da
		mH = fc
		goto co
	}
	if w&1 == 0 {
		mL = fc
		mM = fb
		goto ao
	}
	gM = da
	mK = fc
	goto an
ar:
	am = d + 548
	gU = bg
	gV = bg
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = am - 4
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = 268435455
	*(*int32)(unsafe.Add(a, uint32(gW))) = int32(int64(gU)+int64(gX<<(uint(bf)%32))) & gY
	gZ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(int64(gZ<<(uint(bf)%32))+int64(int32(uint32(gX)>>(uint(dd)%32)))) & gY
	de = int32(uint32(gZ) >> (uint(dd) % 32))
	df = gV + 2
	if al&-2 != df {
		am = am + 8
		gU = de
		gV = df
		goto cp
	}
	if al&1 == 0 {
		dg = de
		goto at
	}
	g0 = de
	g1 = df
	goto as
au:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g4
	dh = n + gw
	ct = mN
	g5 = g4
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = base.I32_wrap_i64(ct) & 268435455
	g6 = g5 + 1
	if 268435455 < uint64(ct) {
		dh = dh + 4
		ct = int64(uint64(ct) >> 28)
		g5 = g6
		goto cq
	}
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(g6)
	W = n + 12
	o = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	X = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	an = int32(*(*int16)(unsafe.Add(a, uint32(W)+2)))
	if an < X {
		goto cr
	}
	hj = o
	hk = X
	hl = an
cs:
	bl = base.I32_extend16_s(hj)
	bm = base.I32_extend16_s(hk)
	hm = bl + bm
	hn = int32(*(*int16)(unsafe.Add(a, uint32(W))))
	dl = base.I32_extend16_s(hl)
	ho = hn + dl
	if ho < hm {
		goto ct
	}
	hp = ho
cu:
	if hp-bm < 128 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	goto av
cx:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	bh = X - an
	if 128 < bh+o {
		goto cx
	}
	if 0 < o {
		goto cy
	}
	he = o
	hf = X
cz:
	hg = bh << 2
	if hg != 0 {
		goto cA
	}
cB:
	hh = hf - bh
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(hh)
	hi = he + bh
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(hi)
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	hj = hi
	hk = hh
	hl = oT
	goto cs
cy:
	if o&3 == 0 {
		goto cC
	}
	di = 2
	g7 = o & 3
	bi = c + o<<(uint(di)%32)
	g8 = g7
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi+(X<<(uint(di)%32)-an<<(uint(di)%32))))) = oM
	g9 = g8 - 1
	if g9 != 0 {
		bi = bi - 4
		g8 = g9
		goto cD
	}
	dj = o - g7
cE:
	if 4 <= uint32(o) {
		goto cF
	}
cG:
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	he = oS
	hf = oR
	goto cz
cC:
	dj = o
	goto cE
cF:
	dk = 2
	L = dj<<(uint(dk)%32) + c - 12
	ha = dj + 4
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = L + (X<<(uint(dk)%32) - an<<(uint(dk)%32))
	hb = 12
	oN = *(*int32)(unsafe.Add(a, uint32(L+hb)))
	*(*int32)(unsafe.Add(a, uint32(bj+hb))) = oN
	hc = 8
	oO = *(*int32)(unsafe.Add(a, uint32(L+hc)))
	*(*int32)(unsafe.Add(a, uint32(bj+hc))) = oO
	bk = 4
	oP = *(*int32)(unsafe.Add(a, uint32(L+bk)))
	*(*int32)(unsafe.Add(a, uint32(bj+bk))) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = oQ
	hd = ha - bk
	if bk < hd {
		L = L - 16
		ha = hd
		goto cH
	}
	goto cG
cA:
	base.MemoryFill(m, d+544, int32(0), hg)
	goto cB
ct:
	hp = hm
	goto cu
cv:
	ao = dl - bm
	if bl < ao {
		goto cI
	}
	hr = hn
cJ:
	if base.I32_extend16_s(hr) <= 0 {
		bp = ao
		goto K
	}
	hs = 2
	ht = c + (dl<<(uint(hs)%32) - bm<<(uint(hs)%32))
	hu = 0
	bn = 4
	hv = hu
	dm = hu
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = bn + ht
	oV = *(*int32)(unsafe.Add(a, uint32(W+bn)))
	oW = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if ao+dm < oW {
		goto cL
	}
	hx = 0
cM:
	dn = oV + (hx + hv)
	*(*int32)(unsafe.Add(a, uint32(hw))) = dn & 268435455
	hy = int32(uint32(dn) >> 28)
	hz = bn + 4
	do = dm + 1
	oY = int32(*(*int16)(unsafe.Add(a, uint32(W))))
	if do < oY {
		bn = hz
		hv = hy
		dm = do
		goto cK
	}
	hA = ao + do
	if uint32(dn) < 268435456 {
		bp = hA
		goto K
	}
	dp = hA
	bo = hz + ht
	hB = hy
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oZ = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if dp < oZ {
		goto cO
	}
	hC = 0
cP:
	dq = hC + hB
	hD = 268435455
	*(*int32)(unsafe.Add(a, uint32(bo))) = dq & hD
	hE = dp + 1
	if uint32(hD) < uint32(dq) {
		dp = hE
		bo = bo + 4
		hB = int32(uint32(dq) >> 28)
		goto cN
	}
	bp = hE
K:
	hF = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if hF < bp {
		goto cQ
	}
	hG = hF
cR:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(hG)
	goto cw
cI:
	hq = (ao - bl) << 2
	if hq != 0 {
		goto cS
	}
cT:
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	hr = oU
	goto cJ
cS:
	base.MemoryFill(m, c+bl<<2+4, int32(0), hq)
	goto cT
cL:
	oX = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = oX
	goto cM
cO:
	o0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	hC = o0
	goto cP
cQ:
	hG = bp
	goto cR
ax:
	o1 = *(*int32)(unsafe.Add(a, uint32(c2)))
	mO = 0
	ds = dr
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qz = int64(*(*int8)(unsafe.Add(a, uint32(o1+ds))))
	fe = qz + mO*10 - 48
	hK = ds + 1
	if hK < h+dr {
		mO = fe
		ds = hK
		goto cU
	}
	if h == 0 {
		goto d
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bq == 0 {
		goto d
	}
	if h < 27 {
		goto cV
	}
	hL = d + 544
	dt = h
	z = bq
	br = bq
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = z & 65535
	if hM == 0 {
		goto cX
	}
	if base.I32_extend16_s(z) <= 0 {
		bt = z
		aq = br
		goto t
	}
	if hM == 1 {
		goto cY
	}
	ap = d + 548
	hN = 0
	ff = 0
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = ap - 4
	mP = int64(*(*uint32)(unsafe.Add(a, uint32(hO))))
	mQ = 4195354525
	mR = 268435455
	mS = mP*mQ + ff&mR
	hP = 268435455
	*(*int32)(unsafe.Add(a, uint32(hO))) = base.I32_wrap_i64(mS) & hP
	mT = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
	mU = 27755575600
	cu = 28
	mV = mP*mU + int64(uint64(ff)>>(uint(cu)%64)) + int64(uint64(mS)>>(uint(cu)%64))
	mW = mT*mQ + mV&mR
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.I32_wrap_i64(mW) & hP
	fg = mT*mU + int64(uint64(mV)>>(uint(cu)%64)) + int64(uint64(mW)>>(uint(cu)%64))
	du = hN + 2
	if z&32766 != du {
		ap = ap + 8
		hN = du
		ff = fg
		goto cZ
	}
	if z&1 == 0 {
		fi = fg
		goto c0
	}
	hQ = du
	fh = fg
c1:
	hR = hL + hQ<<2
	mX = int64(*(*uint32)(unsafe.Add(a, uint32(hR))))
	mY = mX*4195354525 + fh&268435455
	*(*int32)(unsafe.Add(a, uint32(hR))) = base.I32_wrap_i64(mY) & 268435455
	mZ = 28
	fi = mX*27755575600 + int64(uint64(fh)>>(uint(mZ)%64)) + int64(uint64(mY)>>(uint(mZ)%64))
c0:
	if fi == 0 {
		bt = z
		aq = br
		goto t
	}
	hS = z
	cv = fi
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = base.I32_extend16_s(hS)
	if 128 <= hT {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(hL+hT<<2))) = base.I32_wrap_i64(cv) & 268435455
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bs = o2 + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bs)
	if 268435455 < uint64(cv) {
		hS = bs
		cv = int64(uint64(cv) >> 28)
		goto c2
	}
	bt = bs
	aq = bs
t:
	hU = dt - 27
	if 53 < dt {
		dt = hU
		z = bt
		br = aq
		goto cW
	}
	N = hU
	ar = aq
c3:
	if N < 13 {
		bx = N
		p = ar
		goto L
	}
	if ar&65535 != 0 {
		goto c4
	}
	h5 = 0
	h6 = N - 25
	if uint32(h6) <= uint32(N) {
		goto c5
	}
	dx = h5
c6:
	o4 = base.I32_rem_u_s(dx+12, int32(13))
	bx = N - dx + o4 - 25
	p = h5
L:
	if bx <= 0 {
		av = p
		goto M
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bx<<2)+uint32(_consts[64])))
	switch h7 {
	case 0:
		goto c7
	case 1:
		av = p
		goto M
	default:
	}
	if p&65535 == 0 {
		goto d
	}
	dy = 0
	dz = base.I32_extend16_s(p)
	if dz <= dy {
		goto c8
	}
	h8 = d + 544
	fm = base.I64_extend_i32_u(h7)
	m7 = 0
	if p&65535 != 1 {
		goto c9
	}
	ic = dy
	nb = m7
da:
	id = h8 + ic<<2
	qF = int64(*(*uint32)(unsafe.Add(a, uint32(id))))
	fp = qF*fm + nb
	*(*int32)(unsafe.Add(a, uint32(id))) = base.I32_wrap_i64(fp) & 268435455
	nc = int64(uint64(fp) >> 28)
	nd = fp
db:
	if uint64(nd) < 268435456 {
		dC = p
		aw = dz
		goto dc
	}
	ie = p
	cx = nc
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = base.I32_extend16_s(ie)
	if 128 <= ig {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h8+ig<<2))) = base.I32_wrap_i64(cx) & 268435455
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	dB = o8 + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dB)
	if 268435455 < uint64(cx) {
		ie = dB
		cx = int64(uint64(cx) >> 28)
		goto dd
	}
	av = dB
M:
	if av&65535 == 0 {
		goto d
	}
	dC = av
	aw = base.I32_extend16_s(av)
dc:
	ih = base.I32_div_s(h, int32(28))
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	pa = ih + o9
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(pa)
	ii = base.I32_extend16_s(dC)
	if 128 <= ii {
		goto l
	}
	if ii <= 0 {
		goto d
	}
	ij = 28
	by = h - ih*ij
	dD = ij - by
	ik = d + 544
	bz = 0
	if aw != 1 {
		goto de
	}
	ir = bz
	is = bz
df:
	it = ik + is<<2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(it))) = int32(int64(iu<<(uint(by)%32))+int64(ir)) & 268435455
	dG = int32(uint32(iu) >> (uint(dD) % 32))
dg:
	if dG == 0 {
		goto d
	}
	pb = dC + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(pb)
	*(*int32)(unsafe.Add(a, uint32(ik+aw<<2))) = dG
d:
	if fe == 0 {
		goto a
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iv
	dH = n + 16
	cy = fe
	iw = iv
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = base.I32_wrap_i64(cy) & 268435455
	ix = iw + 1
	if 268435455 < uint64(cy) {
		dH = dH + 4
		cy = int64(uint64(cy) >> 28)
		iw = ix
		goto dh
	}
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(ix)
	Y = n + 12
	q = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(c)+2)))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(Y)+2)))
	if ay < Z {
		goto di
	}
	iK = q
	iL = Z
	iM = ay
dj:
	bE = base.I32_extend16_s(iK)
	bF = base.I32_extend16_s(iL)
	iN = bE + bF
	iO = int32(*(*int16)(unsafe.Add(a, uint32(Y))))
	dL = base.I32_extend16_s(iM)
	iP = iO + dL
	if iP < iN {
		goto dk
	}
	iQ = iP
dl:
	if iQ-bF < 128 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	N = h
	ar = bq
	goto c3
cX:
	bt = 0
	aq = br
	goto t
cY:
	hQ = 0
	fh = 0
	goto c1
c4:
	hV = d + 544
	dv = N
	A = ar
	bu = ar
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = A & 65535
	if hW == 0 {
		goto do
	}
	if base.I32_extend16_s(A) <= 0 {
		bw = A
		at = bu
		goto u
	}
	if hW == 1 {
		goto dp
	}
	as = d + 548
	hX = 0
	m0 = 0
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = as - 4
	qA = int64(*(*uint32)(unsafe.Add(a, uint32(hY))))
	m1 = 1220703125
	m2 = qA*m1 + m0
	hZ = 268435455
	*(*int32)(unsafe.Add(a, uint32(hY))) = base.I32_wrap_i64(m2) & hZ
	qB = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	m3 = 28
	fj = qB*m1 + int64(uint64(m2)>>(uint(m3)%64))
	*(*int32)(unsafe.Add(a, uint32(as))) = base.I32_wrap_i64(fj) & hZ
	fk = int64(uint64(fj) >> (uint(m3) % 64))
	dw = hX + 2
	if A&32766 != dw {
		as = as + 8
		hX = dw
		m0 = fk
		goto dq
	}
	if A&1 == 0 {
		m5 = fk
		m6 = fj
		goto dr
	}
	h0 = dw
	m4 = fk
ds:
	h1 = hV + h0<<2
	qC = int64(*(*uint32)(unsafe.Add(a, uint32(h1))))
	fl = qC*1220703125 + m4
	*(*int32)(unsafe.Add(a, uint32(h1))) = base.I32_wrap_i64(fl) & 268435455
	m5 = int64(uint64(fl) >> 28)
	m6 = fl
dr:
	if uint64(m6) < 268435456 {
		bw = A
		at = bu
		goto u
	}
	h2 = A
	cw = m5
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = base.I32_extend16_s(h2)
	if 128 <= h3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(hV+h3<<2))) = base.I32_wrap_i64(cw) & 268435455
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bv = o3 + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bv)
	if 268435455 < uint64(cw) {
		h2 = bv
		cw = int64(uint64(cw) >> 28)
		goto dt
	}
	bw = bv
	at = bv
u:
	h4 = dv - 13
	if 25 < dv {
		dv = h4
		A = bw
		bu = at
		goto dn
	}
	bx = h4
	p = at
	goto L
do:
	bw = 0
	at = bu
	goto u
dp:
	h0 = 0
	m4 = 0
	goto ds
c5:
	dx = h6
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto d
c8:
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	o6 = base.I32_div_s(h, int32(28))
	o7 = o5 + o6
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(o7)
	goto d
c9:
	au = d + 548
	h9 = dy
	m8 = m7
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = au - 4
	qD = int64(*(*uint32)(unsafe.Add(a, uint32(ia))))
	m9 = qD*fm + m8
	ib = 268435455
	*(*int32)(unsafe.Add(a, uint32(ia))) = base.I32_wrap_i64(m9) & ib
	qE = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	na = 28
	fn = qE*fm + int64(uint64(m9)>>(uint(na)%64))
	*(*int32)(unsafe.Add(a, uint32(au))) = base.I32_wrap_i64(fn) & ib
	fo = int64(uint64(fn) >> (uint(na) % 64))
	dA = h9 + 2
	if dz&32766 != dA {
		au = au + 8
		h9 = dA
		m8 = fo
		goto du
	}
	if p&1 == 0 {
		nc = fo
		nd = fn
		goto db
	}
	ic = dA
	nb = fo
	goto da
de:
	ax = d + 548
	il = bz
	im = bz
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = ax - 4
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = 268435455
	*(*int32)(unsafe.Add(a, uint32(in))) = int32(int64(il)+int64(io<<(uint(by)%32))) & ip
	iq = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = int32(int64(iq<<(uint(by)%32))+int64(int32(uint32(io)>>(uint(dD)%32)))) & ip
	dE = int32(uint32(iq) >> (uint(dD) % 32))
	dF = im + 2
	if aw&-2 != dF {
		ax = ax + 8
		il = dE
		im = dF
		goto dv
	}
	if aw&1 == 0 {
		dG = dE
		goto dg
	}
	ir = dE
	is = dF
	goto df
dw:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
di:
	bA = Z - ay
	if 128 < bA+q {
		goto dw
	}
	if 0 < q {
		goto dx
	}
	iF = q
	iG = Z
dy:
	iH = bA << 2
	if iH != 0 {
		goto dz
	}
dA:
	iI = iG - bA
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(iI)
	iJ = iF + bA
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(iJ)
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	iK = iJ
	iL = iI
	iM = pj
	goto dj
dx:
	if q&3 == 0 {
		goto dB
	}
	dI = 2
	iy = q & 3
	bB = c + q<<(uint(dI)%32)
	iz = iy
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB+(Z<<(uint(dI)%32)-ay<<(uint(dI)%32))))) = pc
	iA = iz - 1
	if iA != 0 {
		bB = bB - 4
		iz = iA
		goto dC
	}
	dJ = q - iy
dD:
	if 4 <= uint32(q) {
		goto dE
	}
dF:
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	iF = pi
	iG = ph
	goto dy
dB:
	dJ = q
	goto dD
dE:
	dK = 2
	O = dJ<<(uint(dK)%32) + c - 12
	iB = dJ + 4
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = O + (Z<<(uint(dK)%32) - ay<<(uint(dK)%32))
	iC = 12
	pd = *(*int32)(unsafe.Add(a, uint32(O+iC)))
	*(*int32)(unsafe.Add(a, uint32(bC+iC))) = pd
	iD = 8
	pe = *(*int32)(unsafe.Add(a, uint32(O+iD)))
	*(*int32)(unsafe.Add(a, uint32(bC+iD))) = pe
	bD = 4
	pf = *(*int32)(unsafe.Add(a, uint32(O+bD)))
	*(*int32)(unsafe.Add(a, uint32(bC+bD))) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = pg
	iE = iB - bD
	if bD < iE {
		O = O - 16
		iB = iE
		goto dG
	}
	goto dF
dz:
	base.MemoryFill(m, d+544, int32(0), iH)
	goto dA
dk:
	iQ = iN
	goto dl
dm:
	az = dL - bF
	if bE < az {
		goto dH
	}
	iS = iO
dI:
	if base.I32_extend16_s(iS) <= 0 {
		bI = az
		goto N
	}
	iT = 2
	iU = c + (dL<<(uint(iT)%32) - bF<<(uint(iT)%32))
	iV = 0
	bG = 4
	iW = iV
	dM = iV
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = bG + iU
	pl = *(*int32)(unsafe.Add(a, uint32(Y+bG)))
	pm = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if az+dM < pm {
		goto dK
	}
	iY = 0
dL:
	dN = pl + (iY + iW)
	*(*int32)(unsafe.Add(a, uint32(iX))) = dN & 268435455
	iZ = int32(uint32(dN) >> 28)
	i0 = bG + 4
	dO = dM + 1
	po = int32(*(*int16)(unsafe.Add(a, uint32(Y))))
	if dO < po {
		bG = i0
		iW = iZ
		dM = dO
		goto dJ
	}
	i1 = az + dO
	if uint32(dN) < 268435456 {
		bI = i1
		goto N
	}
	dP = i1
	bH = i0 + iU
	i2 = iZ
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if dP < pp {
		goto dN
	}
	i3 = 0
dO:
	dQ = i3 + i2
	i4 = 268435455
	*(*int32)(unsafe.Add(a, uint32(bH))) = dQ & i4
	i5 = dP + 1
	if uint32(i4) < uint32(dQ) {
		dP = i5
		bH = bH + 4
		i2 = int32(uint32(dQ) >> 28)
		goto dM
	}
	bI = i5
N:
	i6 = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	if i6 < bI {
		goto dP
	}
	i7 = i6
dQ:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i7)
	goto a
dH:
	iR = (az - bE) << 2
	if iR != 0 {
		goto dR
	}
dS:
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	iS = pk
	goto dI
dR:
	base.MemoryFill(m, c+bE<<2+4, int32(0), iR)
	goto dS
dK:
	pn = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = pn
	goto dL
dN:
	pq = *(*int32)(unsafe.Add(a, uint32(bH)))
	i3 = pq
	goto dO
dP:
	i7 = bI
	goto dQ
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	P = h
	aC = bJ
	goto aG
aA:
	bM = 0
	aB = bK
	goto o
aB:
	jd = 0
	fs = 0
	goto aE
aH:
	ji = d + 544
	dT = P
	C = aC
	bN = aC
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = C & 65535
	if jj == 0 {
		goto dU
	}
	if base.I32_extend16_s(C) <= 0 {
		bP = C
		aE = bN
		goto v
	}
	if jj == 1 {
		goto dV
	}
	aD = d + 548
	jk = 0
	np = 0
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = aD - 4
	qG = int64(*(*uint32)(unsafe.Add(a, uint32(jl))))
	nq = 1220703125
	nr = qG*nq + np
	jm = 268435455
	*(*int32)(unsafe.Add(a, uint32(jl))) = base.I32_wrap_i64(nr) & jm
	qH = int64(*(*uint32)(unsafe.Add(a, uint32(aD))))
	ns = 28
	fu = qH*nq + int64(uint64(nr)>>(uint(ns)%64))
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(fu) & jm
	fv = int64(uint64(fu) >> (uint(ns) % 64))
	dU = jk + 2
	if C&32766 != dU {
		aD = aD + 8
		jk = dU
		np = fv
		goto dW
	}
	if C&1 == 0 {
		nu = fv
		nv = fu
		goto dX
	}
	jn = dU
	nt = fv
dY:
	jo = ji + jn<<2
	qI = int64(*(*uint32)(unsafe.Add(a, uint32(jo))))
	fw = qI*1220703125 + nt
	*(*int32)(unsafe.Add(a, uint32(jo))) = base.I32_wrap_i64(fw) & 268435455
	nu = int64(uint64(fw) >> 28)
	nv = fw
dX:
	if uint64(nv) < 268435456 {
		bP = C
		aE = bN
		goto v
	}
	jp = C
	cB = nu
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = base.I32_extend16_s(jp)
	if 128 <= jq {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ji+jq<<2))) = base.I32_wrap_i64(cB) & 268435455
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bO = ps + 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bO)
	if 268435455 < uint64(cB) {
		jp = bO
		cB = int64(uint64(cB) >> 28)
		goto dZ
	}
	bP = bO
	aE = bO
v:
	jr = dT - 13
	if 25 < dT {
		dT = jr
		C = bP
		bN = aE
		goto dT
	}
	bQ = jr
	r = aE
	goto C
dU:
	bP = 0
	aE = bN
	goto v
dV:
	jn = 0
	nt = 0
	goto dY
aI:
	dV = jt
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
aL:
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	pv = base.I32_div_s(h, int32(28))
	pw = pu + pv
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(pw)
	goto a
aM:
	aF = d + 548
	jw = dW
	nx = nw
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = aF - 4
	qJ = int64(*(*uint32)(unsafe.Add(a, uint32(jx))))
	ny = qJ*fx + nx
	jy = 268435455
	*(*int32)(unsafe.Add(a, uint32(jx))) = base.I32_wrap_i64(ny) & jy
	qK = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	nz = 28
	fy = qK*fx + int64(uint64(ny)>>(uint(nz)%64))
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.I32_wrap_i64(fy) & jy
	fz = int64(uint64(fy) >> (uint(nz) % 64))
	dY = jw + 2
	if dX&32766 != dY {
		aF = aF + 8
		jw = dY
		nx = fz
		goto d0
	}
	if r&1 == 0 {
		nB = fz
		nC = fy
		goto aO
	}
	jz = dY
	nA = fz
	goto aN
aR:
	aI = d + 548
	jH = bS
	jI = bS
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = aI - 4
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = 268435455
	*(*int32)(unsafe.Add(a, uint32(jJ))) = int32(int64(jH)+int64(jK<<(uint(bR)%32))) & jL
	jM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = int32(int64(jM<<(uint(bR)%32))+int64(int32(uint32(jK)>>(uint(d1)%32)))) & jL
	d2 = int32(uint32(jM) >> (uint(d1) % 32))
	d3 = jI + 2
	if aH&-2 != d3 {
		aI = aI + 8
		jH = d2
		jI = d3
		goto d1
	}
	if aH&1 == 0 {
		d4 = d2
		goto aT
	}
	jN = d2
	jO = d3
	goto aS
aU:
	bT = d5
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c+bT&65535<<2)))
	if pB != 0 {
		goto E
	}
	jR = 1
	jS = bT - jR
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(jS)
	if jR < base.I32_extend16_s(bT) {
		bT = jS
		goto d2
	}
	goto aV
aX:
	j = d + 540
	if l1 == 0 {
		goto e
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bU == 0 {
		goto e
	}
	if l1 < 27 {
		goto d3
	}
	jV = d + 544
	d8 = l1
	D = bU
	bV = bU
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = D & 65535
	if jW == 0 {
		goto d5
	}
	if base.I32_extend16_s(D) <= 0 {
		bX = D
		aK = bV
		goto w
	}
	if jW == 1 {
		goto d6
	}
	aJ = d + 548
	jX = 0
	fB = 0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = aJ - 4
	nD = int64(*(*uint32)(unsafe.Add(a, uint32(jY))))
	nE = 4195354525
	nF = 268435455
	nG = nD*nE + fB&nF
	jZ = 268435455
	*(*int32)(unsafe.Add(a, uint32(jY))) = base.I32_wrap_i64(nG) & jZ
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(aJ))))
	nI = 27755575600
	cE = 28
	nJ = nD*nI + int64(uint64(fB)>>(uint(cE)%64)) + int64(uint64(nG)>>(uint(cE)%64))
	nK = nH*nE + nJ&nF
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.I32_wrap_i64(nK) & jZ
	fC = nH*nI + int64(uint64(nJ)>>(uint(cE)%64)) + int64(uint64(nK)>>(uint(cE)%64))
	d9 = jX + 2
	if D&32766 != d9 {
		aJ = aJ + 8
		jX = d9
		fB = fC
		goto d7
	}
	if D&1 == 0 {
		fE = fC
		goto d8
	}
	j0 = d9
	fD = fC
d9:
	j1 = jV + j0<<2
	nL = int64(*(*uint32)(unsafe.Add(a, uint32(j1))))
	nM = nL*4195354525 + fD&268435455
	*(*int32)(unsafe.Add(a, uint32(j1))) = base.I32_wrap_i64(nM) & 268435455
	nN = 28
	fE = nL*27755575600 + int64(uint64(fD)>>(uint(nN)%64)) + int64(uint64(nM)>>(uint(nN)%64))
d8:
	if fE == 0 {
		bX = D
		aK = bV
		goto w
	}
	j2 = D
	cF = fE
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = base.I32_extend16_s(j2)
	if 128 <= j3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(jV+j3<<2))) = base.I32_wrap_i64(cF) & 268435455
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	bW = pE + 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bW)
	if 268435455 < uint64(cF) {
		j2 = bW
		cF = int64(uint64(cF) >> 28)
		goto ea
	}
	bX = bW
	aK = bW
w:
	j4 = d8 - 27
	if 53 < d8 {
		d8 = j4
		D = bX
		bV = aK
		goto d4
	}
	Q = j4
	aL = aK
eb:
	if Q < 13 {
		b1 = Q
		s = aL
		goto O
	}
	if aL&65535 != 0 {
		goto ec
	}
	kf = 0
	kg = Q - 25
	if uint32(kg) <= uint32(Q) {
		goto ed
	}
	ec = kf
ee:
	pG = base.I32_rem_u_s(ec+12, int32(13))
	b1 = Q - ec + pG - 25
	s = kf
O:
	if b1 <= 0 {
		aP = s
		goto P
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[64])))
	switch kh {
	case 0:
		goto ef
	case 1:
		aP = s
		goto P
	default:
	}
	if s&65535 == 0 {
		goto e
	}
	ed = 0
	ee = base.I32_extend16_s(s)
	if ee <= ed {
		goto eg
	}
	ki = d + 544
	fI = base.I64_extend_i32_u(kh)
	nV = 0
	if s&65535 != 1 {
		goto eh
	}
	km = ed
	nZ = nV
ei:
	kn = ki + km<<2
	qR = int64(*(*uint32)(unsafe.Add(a, uint32(kn))))
	fL = qR*fI + nZ
	*(*int32)(unsafe.Add(a, uint32(kn))) = base.I32_wrap_i64(fL) & 268435455
	n0 = int64(uint64(fL) >> 28)
	n1 = fL
ej:
	if uint64(n1) < 268435456 {
		eh = s
		aQ = ee
		goto ek
	}
	ko = s
	cH = n0
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = base.I32_extend16_s(ko)
	if 128 <= kp {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ki+kp<<2))) = base.I32_wrap_i64(cH) & 268435455
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	eg = pK + 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(eg)
	if 268435455 < uint64(cH) {
		ko = eg
		cH = int64(uint64(cH) >> 28)
		goto el
	}
	aP = eg
P:
	if aP&65535 == 0 {
		goto e
	}
	eh = aP
	aQ = base.I32_extend16_s(aP)
ek:
	kq = base.I32_div_s(l1, int32(28))
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	pM = kq + pL
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(pM)
	kr = base.I32_extend16_s(eh)
	if 128 <= kr {
		goto m
	}
	if kr <= 0 {
		goto e
	}
	ks = 28
	b2 = l1 - kq*ks
	ei = ks - b2
	kt = d + 544
	b3 = 0
	if aQ != 1 {
		goto em
	}
	kA = b3
	kB = b3
en:
	kC = kt + kB<<2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = int32(int64(kD<<(uint(b2)%32))+int64(kA)) & 268435455
	el = int32(uint32(kD) >> (uint(ei) % 32))
eo:
	if el == 0 {
		goto e
	}
	pN = eh + 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(pN)
	*(*int32)(unsafe.Add(a, uint32(kt+aQ<<2))) = el
e:
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	Q = l1
	aL = bU
	goto eb
d5:
	bX = 0
	aK = bV
	goto w
d6:
	j0 = 0
	fD = 0
	goto d9
ec:
	j5 = d + 544
	ea = Q
	E = aL
	bY = aL
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = E & 65535
	if j6 == 0 {
		goto eq
	}
	if base.I32_extend16_s(E) <= 0 {
		b0 = E
		aN = bY
		goto x
	}
	if j6 == 1 {
		goto er
	}
	aM = d + 548
	j7 = 0
	nO = 0
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = aM - 4
	qM = int64(*(*uint32)(unsafe.Add(a, uint32(j8))))
	nP = 1220703125
	nQ = qM*nP + nO
	j9 = 268435455
	*(*int32)(unsafe.Add(a, uint32(j8))) = base.I32_wrap_i64(nQ) & j9
	qN = int64(*(*uint32)(unsafe.Add(a, uint32(aM))))
	nR = 28
	fF = qN*nP + int64(uint64(nQ)>>(uint(nR)%64))
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.I32_wrap_i64(fF) & j9
	fG = int64(uint64(fF) >> (uint(nR) % 64))
	eb = j7 + 2
	if E&32766 != eb {
		aM = aM + 8
		j7 = eb
		nO = fG
		goto es
	}
	if E&1 == 0 {
		nT = fG
		nU = fF
		goto et
	}
	ka = eb
	nS = fG
eu:
	kb = j5 + ka<<2
	qO = int64(*(*uint32)(unsafe.Add(a, uint32(kb))))
	fH = qO*1220703125 + nS
	*(*int32)(unsafe.Add(a, uint32(kb))) = base.I32_wrap_i64(fH) & 268435455
	nT = int64(uint64(fH) >> 28)
	nU = fH
et:
	if uint64(nU) < 268435456 {
		b0 = E
		aN = bY
		goto x
	}
	kc = E
	cG = nT
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = base.I32_extend16_s(kc)
	if 128 <= kd {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j5+kd<<2))) = base.I32_wrap_i64(cG) & 268435455
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	bZ = pF + 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bZ)
	if 268435455 < uint64(cG) {
		kc = bZ
		cG = int64(uint64(cG) >> 28)
		goto ev
	}
	b0 = bZ
	aN = bZ
x:
	ke = ea - 13
	if 25 < ea {
		ea = ke
		E = b0
		bY = aN
		goto ep
	}
	b1 = ke
	s = aN
	goto O
eq:
	b0 = 0
	aN = bY
	goto x
er:
	ka = 0
	nS = 0
	goto eu
ed:
	ec = kg
	goto ee
ef:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto e
eg:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	pI = base.I32_div_s(l1, int32(28))
	pJ = pH + pI
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(pJ)
	goto e
eh:
	aO = d + 548
	kj = ed
	nW = nV
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = aO - 4
	qP = int64(*(*uint32)(unsafe.Add(a, uint32(kk))))
	nX = qP*fI + nW
	kl = 268435455
	*(*int32)(unsafe.Add(a, uint32(kk))) = base.I32_wrap_i64(nX) & kl
	qQ = int64(*(*uint32)(unsafe.Add(a, uint32(aO))))
	nY = 28
	fJ = qQ*fI + int64(uint64(nX)>>(uint(nY)%64))
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.I32_wrap_i64(fJ) & kl
	fK = int64(uint64(fJ) >> (uint(nY) % 64))
	ef = kj + 2
	if ee&32766 != ef {
		aO = aO + 8
		kj = ef
		nW = fK
		goto ew
	}
	if s&1 == 0 {
		n0 = fK
		n1 = fJ
		goto ej
	}
	km = ef
	nZ = fK
	goto ei
em:
	aR = d + 548
	ku = b3
	kv = b3
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = aR - 4
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = 268435455
	*(*int32)(unsafe.Add(a, uint32(kw))) = int32(int64(ku)+int64(kx<<(uint(b2)%32))) & ky
	kz = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = int32(int64(kz<<(uint(b2)%32))+int64(int32(uint32(kx)>>(uint(ei)%32)))) & ky
	ej = int32(uint32(kz) >> (uint(ei) % 32))
	ek = kv + 2
	if aQ&-2 != ek {
		aR = aR + 8
		ku = ej
		kv = ek
		goto ex
	}
	if aQ&1 == 0 {
		el = ej
		goto eo
	}
	kA = ej
	kB = ek
	goto en
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	S = R
	aU = b4
	goto a6
a0:
	b7 = 0
	aT = b5
	goto p
a1:
	kK = 0
	fO = 0
	goto a4
a7:
	kP = d + 28
	eo = S
	G = aU
	b8 = aU
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = G & 65535
	if kQ == 0 {
		goto ez
	}
	if base.I32_extend16_s(G) <= 0 {
		ca = G
		aW = b8
		goto y
	}
	if kQ == 1 {
		goto eA
	}
	aV = d + 32
	kR = 0
	od = 0
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = aV - 4
	qS = int64(*(*uint32)(unsafe.Add(a, uint32(kS))))
	oe = 1220703125
	of = qS*oe + od
	kT = 268435455
	*(*int32)(unsafe.Add(a, uint32(kS))) = base.I32_wrap_i64(of) & kT
	qT = int64(*(*uint32)(unsafe.Add(a, uint32(aV))))
	og = 28
	fQ = qT*oe + int64(uint64(of)>>(uint(og)%64))
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.I32_wrap_i64(fQ) & kT
	fR = int64(uint64(fQ) >> (uint(og) % 64))
	ep = kR + 2
	if G&32766 != ep {
		aV = aV + 8
		kR = ep
		od = fR
		goto eB
	}
	if G&1 == 0 {
		oi = fR
		oj = fQ
		goto eC
	}
	kU = ep
	oh = fR
eD:
	kV = kP + kU<<2
	qU = int64(*(*uint32)(unsafe.Add(a, uint32(kV))))
	fS = qU*1220703125 + oh
	*(*int32)(unsafe.Add(a, uint32(kV))) = base.I32_wrap_i64(fS) & 268435455
	oi = int64(uint64(fS) >> 28)
	oj = fS
eC:
	if uint64(oj) < 268435456 {
		ca = G
		aW = b8
		goto y
	}
	kW = G
	cK = oi
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = base.I32_extend16_s(kW)
	if 128 <= kX {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(kP+kX<<2))) = base.I32_wrap_i64(cK) & 268435455
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	b9 = pP + 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b9)
	if 268435455 < uint64(cK) {
		kW = b9
		cK = int64(uint64(cK) >> 28)
		goto eE
	}
	ca = b9
	aW = b9
y:
	kY = eo - 13
	if 25 < eo {
		eo = kY
		G = ca
		b8 = aW
		goto ey
	}
	cb = kY
	t = aW
	goto F
ez:
	ca = 0
	aW = b8
	goto y
eA:
	kU = 0
	oh = 0
	goto eD
a8:
	eq = k0
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto c
bb:
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	pS = base.I32_div_s(R, int32(28))
	pT = pR + pS
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(pT)
	goto c
bc:
	aX = d + 32
	k3 = er
	ol = ok
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = aX - 4
	qV = int64(*(*uint32)(unsafe.Add(a, uint32(k4))))
	om = qV*fT + ol
	k5 = 268435455
	*(*int32)(unsafe.Add(a, uint32(k4))) = base.I32_wrap_i64(om) & k5
	qW = int64(*(*uint32)(unsafe.Add(a, uint32(aX))))
	on = 28
	fU = qW*fT + int64(uint64(om)>>(uint(on)%64))
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.I32_wrap_i64(fU) & k5
	fV = int64(uint64(fU) >> (uint(on) % 64))
	et = k3 + 2
	if es&32766 != et {
		aX = aX + 8
		k3 = et
		ol = fV
		goto eF
	}
	if t&1 == 0 {
		op = fV
		oq = fU
		goto be
	}
	k6 = et
	oo = fV
	goto bd
bh:
	a0 = d + 32
	ld = cd
	le = cd
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = a0 - 4
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = 268435455
	*(*int32)(unsafe.Add(a, uint32(lf))) = int32(int64(ld)+int64(lg<<(uint(cc)%32))) & lh
	li = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(int64(li<<(uint(cc)%32))+int64(int32(uint32(lg)>>(uint(ex)%32)))) & lh
	ey = int32(uint32(li) >> (uint(ex) % 32))
	ez = le + 2
	if aZ&-2 != ez {
		a0 = a0 + 8
		ld = ey
		le = ez
		goto eG
	}
	if aZ&1 == 0 {
		eA = ey
		goto bj
	}
	lj = ey
	lk = ez
	goto bi
bk:
	H = int32(*(*int16)(unsafe.Add(a, uint32(d)+24)))
	if H == 0 {
		goto h
	}
	ln = base.I32_div_u_s(ag&65535, int32(28))
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	pZ = ln + pY
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(pZ)
	if 128 <= H {
		goto q
	}
	if H <= 0 {
		goto h
	}
	lo = 28
	ce = (ag - ln*lo) & 65535
	eB = lo - ce
	lp = 0
	if H != 1 {
		goto eH
	}
	lw = lp
	lx = x
eI:
	ly = d6 + lx<<2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = int32(int64(lz<<(uint(ce)%32))+int64(lw)) & 268435455
	eE = int32(uint32(lz) >> (uint(eB) % 32))
eJ:
	if eE == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d6+H<<2))) = eE
	lP = H
	lQ = d + 24
	goto bo
eH:
	a1 = d + 32
	lq = lp
	lr = x
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ls = a1 - 4
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = 268435455
	*(*int32)(unsafe.Add(a, uint32(ls))) = int32(int64(lq)+int64(lt<<(uint(ce)%32))) & lu
	lv = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = int32(int64(lv<<(uint(ce)%32))+int64(int32(uint32(lt)>>(uint(eB)%32)))) & lu
	eC = int32(uint32(lv) >> (uint(eB) % 32))
	eD = lr + 2
	if H&32766 != eD {
		a1 = a1 + 8
		lq = eC
		lr = eD
		goto eK
	}
	if H&1 == 0 {
		eE = eC
		goto eJ
	}
	lw = eC
	lx = eD
	goto eI
bl:
	a2 = d + 548
	lF = lE
	lG = x
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = a2 - 4
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = 268435455
	*(*int32)(unsafe.Add(a, uint32(lH))) = int32(int64(lF)+int64(lI<<(uint(cf)%32))) & lJ
	lK = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = int32(int64(lK<<(uint(cf)%32))+int64(int32(uint32(lI)>>(uint(eF)%32)))) & lJ
	eG = int32(uint32(lK) >> (uint(eF) % 32))
	eH = lG + 2
	if I&32766 != eH {
		a2 = a2 + 8
		lF = eG
		lG = eH
		goto eL
	}
	if I&1 == 0 {
		eI = eG
		goto bn
	}
	lL = eG
	lM = eH
	goto bm
bp:
	aa = -1
	goto k
bq:
	lU = a4
	goto br
bt:
	aa = 0
	goto k
bu:
	p4 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = p4
	goto bv
bw:
	aa = -1
	goto k
bx:
	if l == 9218868437227405312 {
		u = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if !(l < 0) {
		u = base.F64_reinterpret_i64(l + 1)
		goto b
	}
	ou = float64(0)
	if base.F64_eq(ac, ou) != 0 {
		u = ou
		goto b
	}
	u = base.F64_reinterpret_i64(l - 1)
	goto b
by:
	ov = float64(0)
	if base.F64_eq(ac, ov) != 0 {
		u = ov
		goto b
	}
	u = base.F64_reinterpret_i64(l - 1)
	goto b
}
