//go:build !arm64 && !amd64

package p55

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p54"
	"sync/atomic"
	"unsafe"
)

func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cb, e2, c, aN, e3, cc, cd, e4, ce, e5, cf, F, ae, e6, af, e7 int32
	var ag, aO, cg, e8, ch, e9, fa, aP, aQ, ci, fb, cj, fc, ck, fd, cl int32
	var ah, S, aR, cm, aS, aT, aU, aV, aW, cn, co, aX, cp, cq, aY, aZ int32
	var cr, cs, ai, fe, ct, ff, fg, fh, cu, fi, T, a0, x, fj, aj, cv int32
	var cw, fk, fl, cx, cy, cz, cA, cB, a1, cC, ak, cD, a2, al, cE, cF int32
	var cG, G, fm, fn, fo, fp, fq, fr, fs, am, an, cH, ft, fu, cI, fv int32
	var fw, cJ, cK, cL, cM, cN, cO, fx, fy, a3, ao, cP, H, fz, fA, fB int32
	var fC, fD, ap, aq, cQ, fE, fF, cR, fG, fH, cS, cT, cU, cV, cW, ar int32
	var as, fI, e, J, fJ, at, au, av, cX, cY, a4, cZ, a5, aw, I, K int32
	var fK, c0, fL, c1, c2, fM, c3, c4, fN, c5, c6, c7, c8, c9, da, db int32
	var fO, a6, dc, dd, de, df, a7, dg, dh, di, fP, a8, dj, a9, dk, ba int32
	var l, h, fQ, fR, bb, fS, dl, dm, dn, do, fT, dp, dq, dr, ds, bc int32
	var dt, du, dv, ax, fU, dw, fV, i, fW, fX, fY, U, dx, n, bd, be int32
	var bf, dy, dz, dA, dB, dC, bg, V, bh, dD, ay, W, az, bi, bj, bk int32
	var dE, dF, bl, bm, dG, dH, bn, bo, dI, dJ, bp, aA, dK, fZ, f0, bq int32
	var br, dL, dM, f1, dN, f2, L, dO, X, f3, aB, dP, dQ, f4, f5, dR int32
	var dS, dT, dU, dV, dW, dX, f, bs, N, dY, dZ, bt, d0, bu, d1, O int32
	var bv, f6, f7, f8, f9, ga, gb, gc, aC, aD, d2, gd, ge, d3, gf, gg int32
	var d4, d5, bw, d6, o, y, z, A, p, B, d7, gh, g, bx, q, d8 int32
	var C, r, s, d9, P, t, gi, gj, gk, gl, by, gm, gn, gp, ea, gq int32
	var gr, aE, aF, eb, gs, gt, ec, gu, gv, ed, ee, bz, gw, D, bA, gx int32
	var aG, bB, bC, gy, bD, Y, Z, gz, gA, ef, eg, bE, bF, eh, bG, ei int32
	var ej, ek, bH, el, em, en, bI, eo, bJ, bK, ep, gB, gC, gD, eq, er int32
	var gE, gF, es, et, bL, eu, ev, gG, ew, ex, bM, bN, ey, bO, ez, eA int32
	var eB, bP, eC, eD, eE, bQ, eF, bR, bS, eG, gH, Q, d, R, gI, eH int32
	var gJ, gK, aa, eI, u, bT, bU, bV, eJ, eK, eL, eM, eN, bW, ab, bX int32
	var eO, aH, ac, aI, bY, bZ, b0, eP, eQ, b1, b2, eR, eS, b3, b4, eT int32
	var eU, b5, aJ, eV, gL, gM, b6, b7, eW, eX, gN, eY, gO, eZ, gP, gQ int32
	var gR, E, b8, gS, ad, aK, e0, b9, ca, gT, aL, gU int32
	var gV, gW, gX, gY, gZ, e1, g0, g1, v, w, g2, g3, j, k, g4, g5 int64
	var aM, g6, g7, g8 int64
	cb = l3
	e2 = m.G0
	c = e2 - 48
	m.G0 = c
	if l1&-268435456 == 268435456 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 34359738368
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(cb)
	if cb != 1 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cf == 0 {
		goto o
	}
	F = c + 16
	ae = cf
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	if ag&-268435456 == 268435456 {
		goto I
	}
	if ag != 536871384 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	if aP&-268435456 == 268435456 {
		goto J
	}
K:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ck == fd {
		goto L
	}
	ct = ck
M:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ff+ct<<3))) = base.I64_extend_i32_u(aP)<<32 | 536871384
	fg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fg + 1
q:
	cu = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cu != 0 {
		ae = cu
		goto H
	}
o:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if fi == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x != 0 {
		goto N
	}
	cB = 0
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cC = (a0 ^ base.I32_rotl((cB^a1)*-1640531527, int32(5))) * -480352335
	if uint32(cC) <= 1 {
		goto P
	}
	ak = cC & -2
Q:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	a2 = int32(uint32(ak) >> (uint(cD) % 32))
	al = *(*int32)(unsafe.Add(a, uint32(T+a2<<2)))
	if al == 0 {
		goto e
	}
	cE = 32 - cD
	if T != 0 {
		goto R
	}
	cF = 0
S:
	cG = T + cF<<2
	if al&-2 != ak {
		goto a
	}
	G = cG + a2*28
	fm = *(*int32)(unsafe.Add(a, uint32(G)))
	if fm != a1 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fn != fo {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if fp != x {
		goto a
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	if fq != a0 {
		goto a
	}
	if x == 0 {
		ar = al
		as = G
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = fs
	an = fr
	cH = x
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(an)))
	fu = *(*int32)(unsafe.Add(a, uint32(am)))
	if ft != fu {
		goto a
	}
	cI = 4
	fv = *(*int32)(unsafe.Add(a, uint32(an+cI)))
	fw = *(*int32)(unsafe.Add(a, uint32(am+cI)))
	if fv != fw {
		goto a
	}
	cJ = 8
	cK = cH - 1
	if cK != 0 {
		am = am + cJ
		an = an + cJ
		cH = cK
		goto T
	}
	ar = al
	as = G
h:
	if uint32(ar) < 2 {
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(as)+24))
	ad = c
	aK = fI
i:
	e0 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if e0 != 8 {
		goto U
	}
V:
	m.G0 = ad + 48
	m.StepsLeft = b
	return aK
j:
	gT = m.G0
	aL = gT - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca
	m.StepsLeft = b - 1
	gU = Fn10873(m, 8584077, aL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = gU
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aN = l1 & 268435455
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+276))
	if uint32(cd) <= uint32(aN) {
		b9 = cd
		ca = aN
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cc)+272))
	ce = *(*int32)(unsafe.Add(a, uint32(e4+aN<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = e5 | 6
	goto G
W:
	gR = m.G0
	E = gR - 1056
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 8408335
	b8 = E + 32
	m.StepsLeft = b - 1
	Fn3720(m, b8, 8452071, E+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(E))) = b8
	gS = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn973(m, gS, 8631474, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b8
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = J
	ad = c
	aK = J
	goto i
r:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(gP)+73)) = uint8(gQ)
	ad = eZ
	aK = -1
	goto i
p:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fh != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	goto q
I:
	aO = ag & 268435455
	cg = *(*int32)(unsafe.Add(a, uint32(af)+276))
	if uint32(cg) <= uint32(aO) {
		b9 = cg
		ca = aO
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(af)+272))
	ch = *(*int32)(unsafe.Add(a, uint32(e8+aO<<2)))
	e9 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = e9 | 6
	goto p
J:
	aQ = aP & 268435455
	ci = *(*int32)(unsafe.Add(a, uint32(af)+276))
	if uint32(ci) <= uint32(aQ) {
		b9 = ci
		ca = aQ
		goto j
	}
	fb = *(*int32)(unsafe.Add(a, uint32(af)+272))
	cj = *(*int32)(unsafe.Add(a, uint32(fb+aQ<<2)))
	fc = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = fc | 6
	goto K
L:
	cl = 1
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if ah == 8 {
		goto Y
	}
	S = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if S == 0 {
		goto Z
	}
	if 134217727 < uint32(S) {
		goto aa
	}
	aR = 1
	cm = S << 4
	aS = S
	aT = S<<(uint(aR)%32) | base.B2i32(7 < uint32(aR<<(uint(0-base.I32_clz(cm-aR))%32)-cm))
ab:
	m.StepsLeft = b - 1
	aU = Fn1061(m, aT<<3)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto ac
	}
	if aS != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
af:
	ai = 1
k:
	if ai == 0 {
		eZ = c
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ct = fe
	goto M
Y:
	m.StepsLeft = b - 1
	aX = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto ag
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cp != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	goto af
Z:
	aS = 0
	aT = cl
	goto ab
aa:
	ai = 0
	goto k
ac:
	ai = 0
	goto k
ad:
	aV = ah
	aW = aU
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = gV
	cn = 8
	co = aV + cn
	if uint32(co) < uint32(ah+aS<<3) {
		aV = co
		aW = aW + cn
		goto aj
	}
	goto ae
ag:
	ai = 0
	goto k
ah:
	cq = 8
	aY = cq
	aZ = aX
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = gW
	cr = 8
	cs = aY + cr
	if uint32(cs) < uint32(cp<<3+cq) {
		aY = cs
		aZ = aZ + cr
		goto ak
	}
	goto ai
e:
	e = l0 + 12
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if fJ == J {
		goto al
	}
	dw = J
am:
	fV = *(*int32)(unsafe.Add(a, uint32(e)))
	i = fV + dw*24
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fX
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 8
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(fY)
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U != 0 {
		goto an
	}
	dN = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dN + U
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f2 + 1
	L = l0 + 24
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if X != 0 {
		goto ap
	}
	dV = 0
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dX = (dO ^ base.I32_rotl((dV^dW)*-1640531527, int32(5))) * -480352335
	if uint32(dX) <= 1 {
		goto ar
	}
	f = dX & -2
as:
	bs = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N == bs {
		goto at
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(L)))
	dZ = base.I32_wrap_i64(e1) & 255
	bt = int32(uint32(f) >> (uint(dZ) % 32))
	d0 = 2
	bu = N + bt<<(uint(d0)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bu
	d1 = 32 - dZ
	O = N + int32(1)<<(uint(d1)%32)<<(uint(d0)%32) + bt*28
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		goto au
	}
	if bv&-2 != f {
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if f6 != dW {
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f7 != f8 {
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if f9 != X {
		goto b
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(O)+20)))
	if ga != dO {
		goto b
	}
	if X == 0 {
		goto av
	}
	gb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = gc
	aD = gb
	d2 = X
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aD)))
	ge = *(*int32)(unsafe.Add(a, uint32(aC)))
	if gd != ge {
		goto b
	}
	d3 = 4
	gf = *(*int32)(unsafe.Add(a, uint32(aD+d3)))
	gg = *(*int32)(unsafe.Add(a, uint32(aC+d3)))
	if gf != gg {
		goto b
	}
	d4 = 8
	d5 = d2 - 1
	if d5 != 0 {
		aC = aC + d4
		aD = aD + d4
		d2 = d5
		goto aw
	}
av:
	g5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aG = N
	aM = g5
s:
	bB = base.I32_wrap_i64(int64(uint64(aM) >> 32))
	bC = base.I32_wrap_i64(aM)
	if bC == 0 {
		bD = aG
		Y = bB
		Z = bs
		goto t
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 2 <= uint32(gy) {
		goto X
	}
	bD = aG
	Y = bB
	Z = bC
t:
	if f == 0 {
		goto g
	}
	if Z == 0 {
		goto ax
	}
	gC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gC == 1 {
		goto ay
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	es = 32 - gF
	et = int32(1) << (uint(es) % 32)
	if bD != 0 {
		goto az
	}
	bL = 0
aA:
	if uint32(er+gE) < uint32(int32(uint32(bL*3)>>2)) {
		Q = Y
		d = Z
		R = f
		goto f
	}
	eu = 2
	if uint32(er) < uint32(int32(uint32(bL)>>(uint(eu)%32))) {
		goto aB
	}
	ev = et
aC:
	m.StepsLeft = b - 1
	gG = Fn1759(m, L, ev)
	a = m.M
	b = m.StepsLeft
	if gG == 2 {
		goto g
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ex = 32 - ew
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bN = int32(uint32(f) >> (uint(ew) % 32))
	ey = 2
	bO = bM + bN<<(uint(ey)%32)
	ez = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(ez) < uint32(ey) {
		goto aD
	}
	eB = -1
	bP = 1
	eC = bN
	eD = bO
	eE = ez
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE | bQ
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bR = (bP + eC) & int32(int64(eB<<(uint(ex)%32))^int64(eB))
	bS = eF + bR<<2
	eG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(bQ) < uint32(eG) {
		bP = bP + bQ
		eC = bR
		eD = bS
		eE = eG
		goto aE
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	Q = bS
	d = eF + int32(1)<<(uint(32-gH)%32)<<2 + bR*28
	R = f
f:
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	gI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = gI
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eH
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 8
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gJ
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(gK)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aa != 0 {
		goto aF
	}
	eY = eH
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eY + aa
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gO + 1
	ad = c
	aK = J
	goto i
N:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = fj
	cv = x
	cw = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	fl = *(*int32)(unsafe.Add(a, uint32(aj)))
	cx = 5
	cy = -1640531527
	cz = (fk ^ base.I32_rotl((fl^base.I32_rotl(cw, cx))*cy, cx)) * cy
	cA = cv - 1
	if cA != 0 {
		aj = aj + 8
		cv = cA
		cw = cz
		goto aH
	}
	cB = base.I32_rotl(cz, int32(5))
	goto O
P:
	ak = -2
	goto Q
R:
	cF = int32(1) << (uint(cE) % 32)
	goto S
a:
	cL = -1
	cM = int32(int64(cL<<(uint(cE)%32)) ^ int64(cL))
	cN = cM & (a2 + 1)
	cO = *(*int32)(unsafe.Add(a, uint32(T+cN<<2)))
	if cO == 0 {
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = cN
	ao = cO
	cP = 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao&-2 != ak {
		goto c
	}
	H = cG + a3*28
	fz = *(*int32)(unsafe.Add(a, uint32(H)))
	if fz != a1 {
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fA != fy {
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if fB != x {
		goto c
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(H)+20)))
	if fC != a0 {
		goto c
	}
	if x == 0 {
		ar = ao
		as = H
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ap = fD
	aq = fx
	cQ = x
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ap)))
	fF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fE != fF {
		goto c
	}
	cR = 4
	fG = *(*int32)(unsafe.Add(a, uint32(ap+cR)))
	fH = *(*int32)(unsafe.Add(a, uint32(aq+cR)))
	if fG != fH {
		goto c
	}
	cS = 8
	cT = cQ - 1
	if cT != 0 {
		ap = ap + cS
		aq = aq + cS
		cQ = cT
		goto aJ
	}
	ar = ao
	as = H
	goto h
c:
	cU = cP + 1
	cV = (cU + a3) & cM
	cW = *(*int32)(unsafe.Add(a, uint32(T+cV<<2)))
	if cW != 0 {
		a3 = cV
		ao = cW
		cP = cU
		goto aI
	}
	goto e
g:
	eZ = c
	goto r
al:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at != 24 {
		goto aK
	}
	dj = 0
	m.StepsLeft = b - 1
	a9 = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if a9 == dj {
		ax = dj
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dk == 0 {
		goto u
	}
	ba = 24
	l = a9
	h = ba
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = fR
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bb
	fS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = fS
	dl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dl == 8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8
v:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(fT)
	dp = 24
	dq = h + dp
	if uint32(dq) < uint32(dk*ba+ba) {
		l = l + dp
		h = dq
		goto aL
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dr == 0 {
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = ds
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 8
	du = *(*int32)(unsafe.Add(a, uint32(bc+dt)))
	if du != dt {
		goto aO
	}
aP:
	dv = bc + 24
	if uint32(dv) < uint32(ds+dr*24) {
		bc = dv
		goto aN
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
aQ:
	ax = 1
l:
	if ax == 0 {
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dw = fU
	goto am
aK:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au != 0 {
		goto aR
	}
	cY = 0
	a4 = 1
aS:
	cZ = 0
	m.StepsLeft = b - 1
	a5 = Fn1061(m, a4*24)
	a = m.M
	b = m.StepsLeft
	if a5 == cZ {
		ax = cZ
		goto l
	}
	if cY == 0 {
		a8 = at
		goto w
	}
	aw = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = aw + a5
	K = aw + at
	fK = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(I))) = fK
	c0 = 4
	fL = *(*int32)(unsafe.Add(a, uint32(K+c0)))
	*(*int32)(unsafe.Add(a, uint32(I+c0))) = fL
	c1 = 12
	c2 = K + c1
	fM = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(I+c1))) = fM
	c3 = 16
	c4 = K + c3
	fN = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(I+c3))) = fN
	c5 = 8
	c6 = K + c5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7 == c5 {
		goto aU
	}
	c9 = 8
	*(*int32)(unsafe.Add(a, uint32(I+c9))) = c7
	da = 0
	*(*int32)(unsafe.Add(a, uint32(c4))) = da
	*(*int32)(unsafe.Add(a, uint32(c6))) = c9
	*(*int32)(unsafe.Add(a, uint32(c2))) = da
aV:
	db = 20
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(K+db))))
	*(*uint8)(unsafe.Add(a, uint32(I+db))) = uint8(fO)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = 24
	de = a6 + dc*dd
	df = aw + dd
	if uint32(at+df) < uint32(de) {
		aw = df
		goto aT
	}
	if dc == 0 {
		goto aW
	}
	a7 = a6
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 8
	dh = *(*int32)(unsafe.Add(a, uint32(a7+dg)))
	if dh != dg {
		goto aY
	}
aZ:
	di = a7 + 24
	if uint32(di) < uint32(de) {
		a7 = di
		goto aX
	}
	fP = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = fP
w:
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	goto aQ
aR:
	if 44739242 < uint32(au) {
		ax = 0
		goto l
	}
	av = 1
	cX = au * 48
	cY = av
	a4 = au<<(uint(av)%32) | base.B2i32(23 < uint32(av<<(uint(0-base.I32_clz(cX-av))%32)-cX))
	goto aS
aU:
	c8 = 8
	*(*int32)(unsafe.Add(a, uint32(I+c8))) = c8
	goto aV
aW:
	a8 = a6
	goto w
aY:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	goto aZ
aM:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 8
	if bb == 0 {
		goto v
	}
	dm = 8
	dn = dm
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = dn + 8
	if uint32(do) < uint32(bb<<3+dm) {
		dn = do
		goto a0
	}
	goto v
aO:
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	goto aP
a1:
	gw = m.G0
	D = gw - 1056
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 8408335
	bA = D + 32
	m.StepsLeft = b - 1
	Fn3720(m, bA, 8452071, D+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn973(m, gx, 8631474, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bA
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = i + 8
	bd = 1
	if U != bd {
		goto a2
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if bg == 8 {
		bl = bd
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if V == 0 {
		goto a3
	}
	if 134217727 < uint32(V) {
		goto a4
	}
	bh = 1
	dD = V << 4
	ay = V
	W = bg
	az = V<<(uint(bh)%32) | base.B2i32(7 < uint32(bh<<(uint(0-base.I32_clz(dD-bh))%32)-dD))
y:
	m.StepsLeft = b - 1
	bi = Fn1061(m, az<<3)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto a5
	}
	if ay != 0 {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
a8:
	bp = 1
z:
	aA = bp
m:
	if aA == 0 {
		goto a1
	}
	dK = 3
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = dx
	br = fZ + f0<<(uint(dK)%32)
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(br))) = gZ
	dL = 8
	dM = bq + dL
	if uint32(dM) < uint32(dx+U<<(uint(dK)%32)) {
		bq = dM
		br = br + dL
		goto a9
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dN = f1
	goto ao
x:
	m.StepsLeft = b - 1
	bm = Fn1061(m, bl<<3)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto ba
	}
	dG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dG != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	goto a8
a2:
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = U + be
	if base.B2i32(uint32(bf) < uint32(be))|base.B2i32(134217727 < uint32(bf)) != 0 {
		bp = 0
		goto z
	}
	dy = 0
	dz = 3
	dA = (dy - base.I32_clz(bf<<(uint(dz)%32)-1)) & 31
	if uint32(dA) < uint32(dz) {
		bp = dy
		goto z
	}
	dB = int32(uint32(int32(1)<<(uint(dA)%32)) >> 3)
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if dC != 8 {
		ay = be
		W = dC
		az = dB
		goto y
	}
	bl = dB
	goto x
a3:
	ay = 0
	W = bg
	az = bd
	goto y
a4:
	aA = 0
	goto m
a5:
	aA = 0
	goto m
a6:
	bj = W
	bk = bi
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = gX
	dE = 8
	dF = bj + dE
	if uint32(dF) < uint32(W+ay<<3) {
		bj = dF
		bk = bk + dE
		goto bd
	}
	goto a7
ba:
	aA = 0
	goto m
bb:
	dH = 8
	bn = dH
	bo = bm
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = gY
	dI = 8
	dJ = bn + dI
	if uint32(dJ) < uint32(dG<<3+dH) {
		bn = dJ
		bo = bo + dI
		goto be
	}
	goto bc
ap:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = f3
	dP = X
	dQ = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	dR = 5
	dS = -1640531527
	dT = (f4 ^ base.I32_rotl((f5^base.I32_rotl(dQ, dR))*dS, dR)) * dS
	dU = dP - 1
	if dU != 0 {
		aB = aB + 8
		dP = dU
		dQ = dT
		goto bf
	}
	dV = base.I32_rotl(dT, int32(5))
	goto aq
ar:
	f = -2
	goto as
at:
	dY = 0
	bD = dY
	Y = dY
	Z = bs
	goto t
au:
	g0 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aG = N
	aM = g0
	goto s
b:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bw)
	d6 = -1
	g1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	o = N
	y = bu
	z = bt
	A = bw
	p = bv
	B = bw
	v = e1
	w = g1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = c + 32
	if B != 0 {
		g = o
		bx = d7
		j = v
		k = w
		q = 1
		goto A
	}
	if p == 1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = p | 1
	g3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = gh
	bx = c + 40
	j = g3
	k = w
	q = 0
A:
	d8 = 1
	C = A + d8
	r = (C + z) & int32(int64(d6<<(uint(d1)%32))^int64(d6))
	s = g + r<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if g != 0 {
		goto bh
	}
	d9 = 0
bi:
	P = g + d9<<2 + r*28
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		bz = bx
		goto B
	}
	if t&-2 != f {
		o = g
		y = s
		z = r
		A = C
		p = t
		B = q
		v = j
		w = k
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(P)))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gi != gj {
		o = g
		y = s
		z = r
		A = C
		p = t
		B = q
		v = j
		w = k
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gk != gl {
		o = g
		y = s
		z = r
		A = C
		p = t
		B = q
		v = j
		w = k
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if by != gm {
		o = g
		y = s
		z = r
		A = C
		p = t
		B = q
		v = j
		w = k
		goto d
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(P)+20)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if gn != gp {
		o = g
		y = s
		z = r
		A = C
		p = t
		B = q
		v = j
		w = k
		goto d
	}
	ea = c + 40
	if by == 0 {
		bz = ea
		goto B
	}
	gq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = gr
	aF = gq
	eb = by
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aF)))
	gt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if gs != gt {
		o = g
		y = s
		z = r
		A = C
		p = t
		B = q
		v = j
		w = k
		goto d
	}
	ec = 4
	gu = *(*int32)(unsafe.Add(a, uint32(aF+ec)))
	gv = *(*int32)(unsafe.Add(a, uint32(aE+ec)))
	if gu != gv {
		o = g
		y = s
		z = r
		A = C
		p = t
		B = q
		v = j
		w = k
		goto d
	}
	ed = 8
	ee = eb - 1
	if ee != 0 {
		aE = aE + ed
		aF = aF + ed
		eb = ee
		goto bj
	}
	bz = ea
B:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	g4 = *(*int64)(unsafe.Add(a, uint32(bz)))
	aG = g
	aM = g4
	goto s
bg:
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	g = o
	bx = d7
	j = v
	k = g2
	q = 1
	goto A
bh:
	d9 = d8 << (uint(32-base.I32_wrap_i64(j)&255) % 32)
	goto bi
ax:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	m.StepsLeft = b - 1
	gA = Fn1759(m, L, int32(1)<<(uint(32-gz)%32))
	a = m.M
	b = m.StepsLeft
	if gA == 2 {
		goto g
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	eg = 32 - ef
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bF = int32(uint32(f) >> (uint(ef) % 32))
	eh = 2
	bG = bE + bF<<(uint(eh)%32)
	ei = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(ei) < uint32(eh) {
		goto bk
	}
	ek = -1
	bH = 1
	el = bF
	em = bG
	en = ei
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(em))) = en | bI
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bJ = (bH + el) & int32(int64(ek<<(uint(eg)%32))^int64(ek))
	bK = eo + bJ<<2
	ep = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(bI) < uint32(ep) {
		bH = bH + bI
		el = bJ
		em = bK
		en = ep
		goto bl
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	Q = bK
	d = eo + int32(1)<<(uint(32-gB)%32)<<2 + bJ*28
	R = f
	goto f
bk:
	if bE != 0 {
		goto bm
	}
	ej = 0
bn:
	Q = bG
	d = bE + ej<<2 + bF*28
	R = f
	goto f
bm:
	ej = int32(1) << (uint(eg) % 32)
	goto bn
ay:
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = gD - eq
	Q = Y
	d = Z
	R = f | eq
	goto f
az:
	bL = et
	goto aA
aB:
	ev = eu << (uint(es) % 32)
	goto aC
aD:
	if bM != 0 {
		goto bo
	}
	eA = 0
bp:
	Q = bO
	d = bM + eA<<2 + bN*28
	R = f
	goto f
bo:
	eA = int32(1) << (uint(ex) % 32)
	goto bp
aF:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = d + 8
	bT = 1
	if aa != bT {
		goto bq
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if bW == 8 {
		b1 = bT
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ab == 0 {
		goto br
	}
	if 134217727 < uint32(ab) {
		goto bs
	}
	bX = 1
	eO = ab << 4
	aH = ab
	ac = bW
	aI = ab<<(uint(bX)%32) | base.B2i32(7 < uint32(bX<<(uint(0-base.I32_clz(eO-bX))%32)-eO))
D:
	m.StepsLeft = b - 1
	bY = Fn1061(m, aI<<3)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto bt
	}
	if aH != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
bw:
	b5 = 1
E:
	aJ = b5
n:
	if aJ == 0 {
		goto W
	}
	eV = 3
	gL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = eI
	b7 = gL + gM<<(uint(eV)%32)
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = g8
	eW = 8
	eX = b6 + eW
	if uint32(eX) < uint32(eI+aa<<(uint(eV)%32)) {
		b6 = eX
		b7 = b7 + eW
		goto bx
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eY = gN
	goto aG
C:
	m.StepsLeft = b - 1
	b2 = Fn1061(m, b1<<3)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto by
	}
	eR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eR != 0 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	goto bw
bq:
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bV = aa + bU
	if base.B2i32(uint32(bV) < uint32(bU))|base.B2i32(134217727 < uint32(bV)) != 0 {
		b5 = 0
		goto E
	}
	eJ = 0
	eK = 3
	eL = (eJ - base.I32_clz(bV<<(uint(eK)%32)-1)) & 31
	if uint32(eL) < uint32(eK) {
		b5 = eJ
		goto E
	}
	eM = int32(uint32(int32(1)<<(uint(eL)%32)) >> 3)
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if eN != 8 {
		aH = bU
		ac = eN
		aI = eM
		goto D
	}
	b1 = eM
	goto C
br:
	aH = 0
	ac = bW
	aI = bT
	goto D
bs:
	aJ = 0
	goto n
bt:
	aJ = 0
	goto n
bu:
	bZ = ac
	b0 = bY
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(b0))) = g6
	eP = 8
	eQ = bZ + eP
	if uint32(eQ) < uint32(ac+aH<<3) {
		bZ = eQ
		b0 = b0 + eP
		goto bB
	}
	goto bv
by:
	aJ = 0
	goto n
bz:
	eS = 8
	b3 = eS
	b4 = b2
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = g7
	eT = 8
	eU = b3 + eT
	if uint32(eU) < uint32(eR<<3+eS) {
		b3 = eU
		b4 = b4 + eT
		goto bC
	}
	goto bA
U:
	m.StepsLeft = b - 1
	Fn1062(m, e0)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var hh, dW, d, hi, dX, af, dY, dZ, hj, f, c, e, L, ay, hk, d0 int32
	var az, b5, aA, hl, d1, aB, b6, aC, hm, b7, aD, b8, aE, hn, d2, d3 int32
	var x, y, ag, d4, ho, aF, b9, hp, d5, d6, d7, d8, ca, d9, cb, N int32
	var O, aG, ea, hq, eb, ec, cc, hr, ed, q, aH, ee, P, cd, aI, hs int32
	var ef, ht, eg, hu, eh, hv, hw, hx, hy, ei, ej, ce, cf, cg, ek, hz int32
	var ch, el, hA, ah, em, aJ, ci, hB, en, hC, hD, eo, cj, ck, ep, eq int32
	var er, cl, cm, Q, hE, k, s, aK, hF, es, aL, cn, aM, hG, et, aN int32
	var co, aO, hH, cp, aP, cq, aQ, hI, eu, ev, z, A, ai, ew, hJ, aR int32
	var cr, hK, ex, ey, ez, eA, cs, eB, ct, R, S, aS, eC, hL, eD, eE int32
	var aj, hM, cu, cv, cw, cx, eF, eG, eH, cy, eI, aT, aU, eJ, eK, aV int32
	var i, eL, cz, eM, l, t, aW, hN, eN, aX, cA, aY, hO, eO, aZ, cB int32
	var a0, hP, cC, a1, cD, a2, hQ, eP, eQ, B, C, ak, eR, hR, a3, cE int32
	var hS, eS, eT, eU, eV, cF, eW, cG, T, U, a4, eX, hT, eY, eZ, al int32
	var hU, cH, cI, cJ, e0, hV, hW, cK, e1, e2, n, u, a5, hX, e3, a6 int32
	var cL, a7, hY, e4, a8, cM, a9, hZ, cN, ba, cO, bb, h0, e5, e6, D int32
	var E, am, e7, h1, bc, cP, h2, e8, e9, fa, fb, cQ, fc, cR, V, W int32
	var bd, fd, h3, fe, ff, an, h4, cS, fg, X, be, h5, fh, bf, cT, bg int32
	var h6, fi, bh, cU, bi, h7, cV, bj, cW, bk, h8, fj, fk, F, G, ao int32
	var fl, h9, bl, cX, ia, fm, fn, fo, fp, cY, fq, cZ, Y, Z, bm, fr int32
	var ib, fs, ft, c0, ic, id, fu, ap, c1, c2, c3, fv, fw, c4, ie, aq int32
	var fx, bn, c5, ig, ih, ii, fy, bo, fz, fA, bp, j, fB, fC, fD, o int32
	var v, bq, ij, fE, br, c6, bs, ik, fF, bt, c7, bu, il, c8, bv, c9 int32
	var bw, im, fG, fH, H, I, ar, fI, in, bx, da, io, fJ, fK, fL, fM int32
	var db, fN, dc, aa, ab, by, fO, ip, fP, fQ, as, iq, dd, de, df, fR int32
	var ir, is, fS, fT, fU, p, w, bz, it, fV, bA, dg, bB, iu, fW, bC int32
	var dh, bD, iv, di, bE, dj, bF, iw, fX, fY, J, K, at, fZ, ix, bG int32
	var dk, iy, f0, f1, f2, f3, dl, f4, dm, ac, ad, bH, f5, iz, f6, f7 int32
	var au, iA, dn, g, iB, bI, iC, f8, iD, f9, r, bJ, ga, ae, do, bK int32
	var iE, gb, iF, gc, iG, gd, iH, iI, iJ, iK, ge, gf, dp, dq, dr, gg int32
	var iL, ds, gh, gi, iM, bL, gj, dt, bM, du, iN, iO, iP, gk, gl, dv int32
	var gm, gn, gp, bN, gq, gr, gs, gt, gu, av, bO, dw, dx, iQ, dy, gv int32
	var gw, iR, gx, dz, gy, dA, iS, iT, gz, gA, gB, iU, bP, iV, gC, iW int32
	var gD, aw, dB, dC, dD, gE, gF, gG, iX, bQ, gH, dE, dF, dG, gI, iY int32
	var iZ, i0, gJ, gK, bR, gL, dH, gM, dI, gN, gO, dJ, dK, i1, i2, bS int32
	var bT, bU, i3, gP, gQ, gR, i4, gS, dL, dM, dN, gT, gU, gV, dO, gW int32
	var bV, bW, gX, gY, gZ, bX, g0, g1, dP, g2, g3, bY, bZ, b0, i5, g4 int32
	var g5, g6, i6, g7, dQ, g8, dR, i7, i8, dS, g9, ha, b1, b2, dT, i9 int32
	var hb, hc, hd, ja, dU, b3, dV, b4, jb, he, hf, hg, jc, h, ax int32
	hh = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(b, uint32(l1)))
	if dW&64 != 0 {
		goto K
	}
	d = hh
L:
	hi = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	dX = *(*int32)(unsafe.Add(b, uint32(l0)))
	if dX&64 != 0 {
		goto M
	}
	af = hi
N:
	dY = 1024
	dZ = dW & dY
	hj = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = hj - l2
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if dX&dY != 0 {
		goto O
	}
	g = af + l2<<1
	if dZ != 0 {
		goto P
	}
	if c == 0 {
		ax = l2
		goto f
	}
	if uint32(f) < uint32(c) {
		goto a
	}
	if c == 1 {
		goto Q
	}
	if base.B2i32(uint32(f) < 512)|base.B2i32(244 < uint32(c-11)) == 0 {
		goto R
	}
S:
	if 129 <= uint32(c) {
		goto T
	}
	gX = f - c
	gY = gX + 1
	if gY == 0 {
		goto c
	}
	gZ = 2
	bX = g + gX<<1 + gZ
	g0 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	g1 = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if c != gZ {
		goto U
	}
	b1 = g
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bX) <= uint32(b1) {
		goto c
	}
	b2 = b1
	dT = 0 - g + b1
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i9 = int32(*(*uint16)(unsafe.Add(b, uint32(b2))))
	if g1 != i9 {
		goto X
	}
	hd = b2 + 2
	ja = int32(*(*uint16)(unsafe.Add(b, uint32(hd))))
	if ja != g0 {
		b1 = hd
		goto V
	}
	dU = dT >> 1
w:
	h = dU
b:
	if h == -1 {
		goto a
	}
	m.StepsLeft = a
	return l2 + h
K:
	d = l1 + 8
	goto L
M:
	af = l0 + 8
	goto N
f:
	m.StepsLeft = a
	return ax
a:
	ax = -1
	goto f
O:
	e = l2 + af
	if dZ != 0 {
		goto Y
	}
	if c == 0 {
		ax = l2
		goto f
	}
	if uint32(f) < uint32(c) {
		goto a
	}
	fg = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if 255 < uint32(fg) {
		goto a
	}
	if c == 1 {
		goto Z
	}
	ic = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	if 255 < uint32(ic) {
		goto a
	}
	if base.B2i32(uint32(f) < 512)|base.B2i32(244 < uint32(c-11)) == 0 {
		goto aa
	}
ab:
	fz = f - c
	fA = fz + 1
	if fA == 0 {
		goto d
	}
	bp = e + fz + 1
	j = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	fB = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	if c != 2 {
		goto ac
	}
	p = e
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bp) <= uint32(p) {
		goto d
	}
	w = bp - p
	bz = 0
	if base.B2i32(p&3 == bz)|base.B2i32(w == bz) == bz {
		goto ae
	}
	J = p
	K = w
	at = base.B2i32(w != bz)
n:
	if at == 0 {
		goto x
	}
	fZ = j & 255
	ix = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if base.B2i32(fZ == ix)|base.B2i32(uint32(K) < 4) == 0 {
		goto af
	}
	f4 = J
	dm = K
ag:
	if dm == 0 {
		goto x
	}
	ac = f4
	ad = dm
g:
	bH = ac
	f5 = ad
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iz = int32(*(*uint8)(unsafe.Add(b, uint32(bH))))
	if j&255 == iz {
		goto ai
	}
	f6 = 1
	f7 = f5 - f6
	if f7 != 0 {
		bH = bH + f6
		f5 = f7
		goto ah
	}
x:
	au = 0
aj:
	if au == 0 {
		goto d
	}
	iA = int32(*(*uint8)(unsafe.Add(b, uint32(au)+1)))
	if iA != fB&255 {
		p = au + 1
		goto ad
	}
	dn = au - e
y:
	h = dn
	goto b
Y:
	if c == 0 {
		ax = l2
		goto f
	}
	if uint32(f) < uint32(c) {
		goto a
	}
	if c == 1 {
		goto ak
	}
	if base.B2i32(uint32(f) < 512)|base.B2i32(244 < uint32(c-11)) == 0 {
		goto al
	}
am:
	if 129 <= uint32(c) {
		goto an
	}
	eJ = f - c
	eK = eJ + 1
	if eK == 0 {
		goto e
	}
	aV = e + eJ + 1
	i = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	eL = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if c != 2 {
		goto ao
	}
	n = e
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aV) <= uint32(n) {
		goto e
	}
	u = aV - n
	a5 = 0
	if base.B2i32(n&3 == a5)|base.B2i32(u == a5) == a5 {
		goto aq
	}
	D = n
	E = u
	am = base.B2i32(u != a5)
o:
	if am == 0 {
		goto z
	}
	e7 = i & 255
	h1 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if base.B2i32(e7 == h1)|base.B2i32(uint32(E) < 4) == 0 {
		goto ar
	}
	fc = D
	cR = E
as:
	if cR == 0 {
		goto z
	}
	V = fc
	W = cR
h:
	bd = V
	fd = W
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h3 = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if i&255 == h3 {
		goto au
	}
	fe = 1
	ff = fd - fe
	if ff != 0 {
		bd = bd + fe
		fd = ff
		goto at
	}
z:
	an = 0
av:
	if an == 0 {
		goto e
	}
	h4 = int32(*(*uint8)(unsafe.Add(b, uint32(an)+1)))
	if h4 != eL {
		n = an + 1
		goto ap
	}
	cS = an - e
A:
	h = cS
	goto b
ak:
	L = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	ay = 0
	if base.B2i32(e&3 == ay)|base.B2i32(f == ay) == ay {
		goto aw
	}
	x = e
	y = f
	ag = base.B2i32(f != ay)
p:
	if ag == 0 {
		goto B
	}
	d4 = L & 255
	ho = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if base.B2i32(d4 == ho)|base.B2i32(uint32(y) < 4) == 0 {
		goto ax
	}
	d9 = x
	cb = y
ay:
	if cb == 0 {
		goto B
	}
	N = d9
	O = cb
i:
	aG = N
	ea = O
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hq = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if L&255 == hq {
		goto aA
	}
	eb = 1
	ec = ea - eb
	if ec != 0 {
		aG = aG + eb
		ea = ec
		goto az
	}
B:
	cc = 0
aB:
	if cc == 0 {
		goto a
	}
	h = cc - e
	goto b
aw:
	hk = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if hk == L&255 {
		goto aC
	}
	d0 = 1
	az = f - d0
	b5 = 0
	aA = e + d0
	if base.B2i32(aA&3 == b5)|base.B2i32(az == b5) != 0 {
		x = aA
		y = az
		ag = base.B2i32(az != b5)
		goto p
	}
	hl = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if hl == L&255 {
		N = aA
		O = az
		goto i
	}
	d1 = 2
	aB = f - d1
	b6 = 0
	aC = e + d1
	if base.B2i32(aC&3 == b6)|base.B2i32(aB == b6) != 0 {
		x = aC
		y = aB
		ag = base.B2i32(aB != b6)
		goto p
	}
	hm = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if hm == L&255 {
		N = aC
		O = aB
		goto i
	}
	b7 = 3
	aD = f - b7
	b8 = 0
	aE = e + b7
	if base.B2i32(aE&b7 == b8)|base.B2i32(aD == b8) != 0 {
		x = aE
		y = aD
		ag = base.B2i32(aD != b8)
		goto p
	}
	hn = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if hn == L&255 {
		N = aE
		O = aD
		goto i
	}
	d2 = 4
	d3 = f - d2
	x = e + d2
	y = d3
	ag = base.B2i32(d3 != 0)
	goto p
aC:
	N = e
	O = f
	goto i
ax:
	aF = x
	b9 = y
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hp = *(*int32)(unsafe.Add(b, uint32(aF)))
	d5 = hp ^ d4*16843009
	d6 = -2139062144
	if (16843008-d5|d5)&d6 != d6 {
		N = aF
		O = b9
		goto i
	}
	d7 = 4
	d8 = aF + d7
	ca = b9 - d7
	if 3 < uint32(ca) {
		aF = d8
		b9 = ca
		goto aD
	}
	d9 = d8
	cb = ca
	goto ay
aA:
	cc = aG
	goto aB
al:
	hr = m.G0
	ed = 256
	q = hr - ed
	m.G0 = q
	base.MemoryFill(m, q, c, ed)
	aH = c - 1
	ee = aH & 3
	P = c - 4
	cd = 0
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = cd + d
	hs = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	ef = 3
	ht = P + ef
	*(*uint8)(unsafe.Add(b, uint32(q+hs))) = uint8(ht)
	eg = 1
	hu = int32(*(*uint8)(unsafe.Add(b, uint32(aI+eg))))
	eh = 2
	hv = P + eh
	*(*uint8)(unsafe.Add(b, uint32(q+hu))) = uint8(hv)
	hw = int32(*(*uint8)(unsafe.Add(b, uint32(aI+eh))))
	hx = P + eg
	*(*uint8)(unsafe.Add(b, uint32(q+hw))) = uint8(hx)
	hy = int32(*(*uint8)(unsafe.Add(b, uint32(aI+ef))))
	*(*uint8)(unsafe.Add(b, uint32(q+hy))) = uint8(P)
	ei = 4
	ej = P - ei
	ce = cd + ei
	if aH&-4 != ce {
		P = ej
		cd = ce
		goto aE
	}
	if ee != 0 {
		goto aF
	}
aG:
	hA = int32(*(*uint8)(unsafe.Add(b, uint32(aH+d))))
	ah = aH
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	em = int32(*(*uint8)(unsafe.Add(b, uint32(e+ah))))
	if hA == em {
		goto aI
	}
aJ:
	hD = int32(*(*uint8)(unsafe.Add(b, uint32(q+em))))
	eo = ah + hD
	if uint32(eo) < uint32(f) {
		ah = eo
		goto aH
	}
	cj = -1
aK:
	m.G0 = q + 256
	if cj != -2 {
		h = cj
		goto b
	}
	goto am
aF:
	cf = ej + 3
	cg = ce + d
	ek = ee
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hz = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	*(*uint8)(unsafe.Add(b, uint32(q+hz))) = uint8(cf)
	ch = 1
	el = ek - ch
	if el != 0 {
		cf = cf - ch
		cg = cg + ch
		ek = el
		goto aL
	}
	goto aG
aM:
	cj = ah - c + 1
	goto aK
aI:
	aJ = c
	ci = e - 1 + ah
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aJ == 1 {
		goto aM
	}
	hB = int32(*(*uint8)(unsafe.Add(b, uint32(ci))))
	en = 1
	hC = int32(*(*uint8)(unsafe.Add(b, uint32(aJ+(d-2)))))
	if hB == hC {
		aJ = aJ - en
		ci = ci - en
		goto aN
	}
	goto aJ
an:
	ck = 2
	ep = c - ck
	eq = f - c + 1
	er = eq + e
	cl = 0
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = -1
	if uint32(eq) <= uint32(cl) {
		aU = cm
		goto u
	}
	Q = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	hE = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	k = e + cl
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(er) <= uint32(k) {
		aU = cm
		goto u
	}
	s = er - k
	aK = 0
	if base.B2i32(k&3 == aK)|base.B2i32(s == aK) == aK {
		goto aQ
	}
	z = k
	A = s
	ai = base.B2i32(s != aK)
q:
	if ai == 0 {
		goto C
	}
	ew = Q & 255
	hJ = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if base.B2i32(ew == hJ)|base.B2i32(uint32(A) < 4) == 0 {
		goto aR
	}
	eB = z
	ct = A
aS:
	if ct == 0 {
		goto C
	}
	R = eB
	S = ct
j:
	aS = R
	eC = S
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hL = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if Q&255 == hL {
		goto aU
	}
	eD = 1
	eE = eC - eD
	if eE != 0 {
		aS = aS + eD
		eC = eE
		goto aT
	}
C:
	aj = 0
aV:
	if aj == 0 {
		aU = cm
		goto u
	}
	hM = int32(*(*uint8)(unsafe.Add(b, uint32(aj)+1)))
	if hM != hE {
		k = aj + 1
		goto aP
	}
	cu = aj - e
	cv = 0
	if ep == cv {
		aT = cv
		goto D
	}
	cw = d + ck
	cx = cu + (e + ck)
	eF = ep
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(cw))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(cx))))
	if eG == eH {
		goto aX
	}
	aT = eG - eH
D:
	if aT != 0 {
		cl = base.B2i32(aT != 0) + cu
		goto aO
	}
	aU = cu
u:
	h = aU
	goto b
aQ:
	hF = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if hF == Q&255 {
		goto aY
	}
	es = 1
	aL = s - es
	cn = 0
	aM = k + es
	if base.B2i32(aM&3 == cn)|base.B2i32(aL == cn) != 0 {
		z = aM
		A = aL
		ai = base.B2i32(aL != cn)
		goto q
	}
	hG = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if hG == Q&255 {
		R = aM
		S = aL
		goto j
	}
	et = 2
	aN = s - et
	co = 0
	aO = k + et
	if base.B2i32(aO&3 == co)|base.B2i32(aN == co) != 0 {
		z = aO
		A = aN
		ai = base.B2i32(aN != co)
		goto q
	}
	hH = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if hH == Q&255 {
		R = aO
		S = aN
		goto j
	}
	cp = 3
	aP = s - cp
	cq = 0
	aQ = k + cp
	if base.B2i32(aQ&cp == cq)|base.B2i32(aP == cq) != 0 {
		z = aQ
		A = aP
		ai = base.B2i32(aP != cq)
		goto q
	}
	hI = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if hI == Q&255 {
		R = aQ
		S = aP
		goto j
	}
	eu = 4
	ev = s - eu
	z = k + eu
	A = ev
	ai = base.B2i32(ev != 0)
	goto q
aY:
	R = k
	S = s
	goto j
aR:
	aR = z
	cr = A
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hK = *(*int32)(unsafe.Add(b, uint32(aR)))
	ex = hK ^ ew*16843009
	ey = -2139062144
	if (16843008-ex|ex)&ey != ey {
		R = aR
		S = cr
		goto j
	}
	ez = 4
	eA = aR + ez
	cs = cr - ez
	if 3 < uint32(cs) {
		aR = eA
		cr = cs
		goto aZ
	}
	eB = eA
	ct = cs
	goto aS
aU:
	aj = aS
	goto aV
aX:
	cy = 1
	eI = eF - cy
	if eI != 0 {
		cw = cw + cy
		cx = cx + cy
		eF = eI
		goto aW
	}
	aT = cv
	goto D
e:
	cS = -1
	goto A
ao:
	cz = 2
	eM = 0
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = e + eM
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aV) <= uint32(l) {
		goto e
	}
	t = aV - l
	aW = 0
	if base.B2i32(l&3 == aW)|base.B2i32(t == aW) == aW {
		goto a2
	}
	B = l
	C = t
	ak = base.B2i32(t != aW)
r:
	if ak == 0 {
		goto E
	}
	eR = i & 255
	hR = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if base.B2i32(eR == hR)|base.B2i32(uint32(C) < 4) == 0 {
		goto a3
	}
	eW = B
	cG = C
a4:
	if cG == 0 {
		goto E
	}
	T = eW
	U = cG
k:
	a4 = T
	eX = U
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hT = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if i&255 == hT {
		goto a6
	}
	eY = 1
	eZ = eX - eY
	if eZ != 0 {
		a4 = a4 + eY
		eX = eZ
		goto a5
	}
E:
	al = 0
a7:
	if al == 0 {
		goto e
	}
	hU = int32(*(*uint8)(unsafe.Add(b, uint32(al)+1)))
	if hU != eL {
		l = al + 1
		goto a1
	}
	cH = al - e
	cI = e + cz + cH
	cJ = d + cz
	e0 = c - cz
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hV = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	hW = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	if hV != hW {
		goto a9
	}
	cK = 1
	e1 = e0 - cK
	if e1 != 0 {
		cI = cI + cK
		cJ = cJ + cK
		e0 = e1
		goto a8
	}
	cS = cH
	goto A
a2:
	hN = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if hN == i&255 {
		goto ba
	}
	eN = 1
	aX = t - eN
	cA = 0
	aY = l + eN
	if base.B2i32(aY&3 == cA)|base.B2i32(aX == cA) != 0 {
		B = aY
		C = aX
		ak = base.B2i32(aX != cA)
		goto r
	}
	hO = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if hO == i&255 {
		T = aY
		U = aX
		goto k
	}
	eO = 2
	aZ = t - eO
	cB = 0
	a0 = l + eO
	if base.B2i32(a0&3 == cB)|base.B2i32(aZ == cB) != 0 {
		B = a0
		C = aZ
		ak = base.B2i32(aZ != cB)
		goto r
	}
	hP = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if hP == i&255 {
		T = a0
		U = aZ
		goto k
	}
	cC = 3
	a1 = t - cC
	cD = 0
	a2 = l + cC
	if base.B2i32(a2&cC == cD)|base.B2i32(a1 == cD) != 0 {
		B = a2
		C = a1
		ak = base.B2i32(a1 != cD)
		goto r
	}
	hQ = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if hQ == i&255 {
		T = a2
		U = a1
		goto k
	}
	eP = 4
	eQ = t - eP
	B = l + eP
	C = eQ
	ak = base.B2i32(eQ != 0)
	goto r
ba:
	T = l
	U = t
	goto k
a3:
	a3 = B
	cE = C
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hS = *(*int32)(unsafe.Add(b, uint32(a3)))
	eS = hS ^ eR*16843009
	eT = -2139062144
	if (16843008-eS|eS)&eT != eT {
		T = a3
		U = cE
		goto k
	}
	eU = 4
	eV = a3 + eU
	cF = cE - eU
	if 3 < uint32(cF) {
		a3 = eV
		cE = cF
		goto bb
	}
	eW = eV
	cG = cF
	goto a4
a6:
	al = a4
	goto a7
a9:
	e2 = cH + 1
	if uint32(e2) < uint32(eK) {
		eM = e2
		goto a0
	}
	goto e
aq:
	hX = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if hX == i&255 {
		goto bc
	}
	e3 = 1
	a6 = u - e3
	cL = 0
	a7 = n + e3
	if base.B2i32(a7&3 == cL)|base.B2i32(a6 == cL) != 0 {
		D = a7
		E = a6
		am = base.B2i32(a6 != cL)
		goto o
	}
	hY = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if hY == i&255 {
		V = a7
		W = a6
		goto h
	}
	e4 = 2
	a8 = u - e4
	cM = 0
	a9 = n + e4
	if base.B2i32(a9&3 == cM)|base.B2i32(a8 == cM) != 0 {
		D = a9
		E = a8
		am = base.B2i32(a8 != cM)
		goto o
	}
	hZ = int32(*(*uint8)(unsafe.Add(b, uint32(a9))))
	if hZ == i&255 {
		V = a9
		W = a8
		goto h
	}
	cN = 3
	ba = u - cN
	cO = 0
	bb = n + cN
	if base.B2i32(bb&cN == cO)|base.B2i32(ba == cO) != 0 {
		D = bb
		E = ba
		am = base.B2i32(ba != cO)
		goto o
	}
	h0 = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if h0 == i&255 {
		V = bb
		W = ba
		goto h
	}
	e5 = 4
	e6 = u - e5
	D = n + e5
	E = e6
	am = base.B2i32(e6 != 0)
	goto o
bc:
	V = n
	W = u
	goto h
ar:
	bc = D
	cP = E
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h2 = *(*int32)(unsafe.Add(b, uint32(bc)))
	e8 = h2 ^ e7*16843009
	e9 = -2139062144
	if (16843008-e8|e8)&e9 != e9 {
		V = bc
		W = cP
		goto h
	}
	fa = 4
	fb = bc + fa
	cQ = cP - fa
	if 3 < uint32(cQ) {
		bc = fb
		cP = cQ
		goto bd
	}
	fc = fb
	cR = cQ
	goto as
au:
	an = bd
	goto av
Z:
	X = base.I32_extend8_s(fg)
	be = 0
	if base.B2i32(e&3 == be)|base.B2i32(f == be) == be {
		goto be
	}
	F = e
	G = f
	ao = base.B2i32(f != be)
s:
	if ao == 0 {
		goto F
	}
	fl = X & 255
	h9 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if base.B2i32(fl == h9)|base.B2i32(uint32(G) < 4) == 0 {
		goto bf
	}
	fq = F
	cZ = G
bg:
	if cZ == 0 {
		goto F
	}
	Y = fq
	Z = cZ
l:
	bm = Y
	fr = Z
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ib = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if X&255 == ib {
		goto bi
	}
	fs = 1
	ft = fr - fs
	if ft != 0 {
		bm = bm + fs
		fr = ft
		goto bh
	}
F:
	c0 = 0
bj:
	if c0 == 0 {
		goto a
	}
	h = c0 - e
	goto b
be:
	h5 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if h5 == X&255 {
		goto bk
	}
	fh = 1
	bf = f - fh
	cT = 0
	bg = e + fh
	if base.B2i32(bg&3 == cT)|base.B2i32(bf == cT) != 0 {
		F = bg
		G = bf
		ao = base.B2i32(bf != cT)
		goto s
	}
	h6 = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	if h6 == X&255 {
		Y = bg
		Z = bf
		goto l
	}
	fi = 2
	bh = f - fi
	cU = 0
	bi = e + fi
	if base.B2i32(bi&3 == cU)|base.B2i32(bh == cU) != 0 {
		F = bi
		G = bh
		ao = base.B2i32(bh != cU)
		goto s
	}
	h7 = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if h7 == X&255 {
		Y = bi
		Z = bh
		goto l
	}
	cV = 3
	bj = f - cV
	cW = 0
	bk = e + cV
	if base.B2i32(bk&cV == cW)|base.B2i32(bj == cW) != 0 {
		F = bk
		G = bj
		ao = base.B2i32(bj != cW)
		goto s
	}
	h8 = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if h8 == X&255 {
		Y = bk
		Z = bj
		goto l
	}
	fj = 4
	fk = f - fj
	F = e + fj
	G = fk
	ao = base.B2i32(fk != 0)
	goto s
bk:
	Y = e
	Z = f
	goto l
bf:
	bl = F
	cX = G
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ia = *(*int32)(unsafe.Add(b, uint32(bl)))
	fm = ia ^ fl*16843009
	fn = -2139062144
	if (16843008-fm|fm)&fn != fn {
		Y = bl
		Z = cX
		goto l
	}
	fo = 4
	fp = bl + fo
	cY = cX - fo
	if 3 < uint32(cY) {
		bl = fp
		cX = cY
		goto bl
	}
	fq = fp
	cZ = cY
	goto bg
bi:
	c0 = bm
	goto bj
aa:
	id = m.G0
	fu = 256
	ap = id - fu
	m.G0 = ap
	base.MemoryFill(m, ap, c, fu)
	c1 = c - 1
	c2 = d
	c3 = c1
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fv = int32(*(*uint16)(unsafe.Add(b, uint32(c2))))
	if 255 < uint32(fv) {
		bo = -2
		goto G
	}
	*(*uint8)(unsafe.Add(b, uint32(fv+ap))) = uint8(c3)
	fw = c3 - 1
	if fw != 0 {
		c2 = c2 + 2
		c3 = fw
		goto bm
	}
	c4 = 1
	ie = int32(*(*uint16)(unsafe.Add(b, uint32(d+c1<<(uint(c4)%32)))))
	aq = c1
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(e+aq))))
	if fx == ie {
		goto bo
	}
bp:
	ii = int32(*(*uint8)(unsafe.Add(b, uint32(ap+fx))))
	fy = aq + ii
	if uint32(fy) < uint32(f) {
		aq = fy
		goto bn
	}
	bo = -1
G:
	m.G0 = ap + 256
	if bo != -2 {
		h = bo
		goto b
	}
	goto ab
bq:
	bo = aq - c + 1
	goto G
bo:
	bn = c << (uint(c4) % 32)
	c5 = e - c4 + aq
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bn == 2 {
		goto bq
	}
	ig = int32(*(*uint8)(unsafe.Add(b, uint32(c5))))
	ih = int32(*(*uint16)(unsafe.Add(b, uint32(bn+(d-4)))))
	if ig == ih {
		bn = bn - 2
		c5 = c5 - 1
		goto br
	}
	goto bp
d:
	dn = -1
	goto y
ac:
	fC = 4
	fD = 0
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = e + fD
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bp) <= uint32(o) {
		goto d
	}
	v = bp - o
	bq = 0
	if base.B2i32(o&3 == bq)|base.B2i32(v == bq) == bq {
		goto bu
	}
	H = o
	I = v
	ar = base.B2i32(v != bq)
t:
	if ar == 0 {
		goto H
	}
	fI = j & 255
	in = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if base.B2i32(fI == in)|base.B2i32(uint32(I) < 4) == 0 {
		goto bv
	}
	fN = H
	dc = I
bw:
	if dc == 0 {
		goto H
	}
	aa = fN
	ab = dc
m:
	by = aa
	fO = ab
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ip = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	if j&255 == ip {
		goto by
	}
	fP = 1
	fQ = fO - fP
	if fQ != 0 {
		by = by + fP
		fO = fQ
		goto bx
	}
H:
	as = 0
bz:
	if as == 0 {
		goto d
	}
	iq = int32(*(*uint8)(unsafe.Add(b, uint32(as)+1)))
	if iq != fB&255 {
		o = as + 1
		goto bt
	}
	dd = as - e
	de = e + 2 + dd
	df = d + fC
	fR = c<<1 - fC
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ir = int32(*(*uint16)(unsafe.Add(b, uint32(df))))
	is = int32(*(*uint8)(unsafe.Add(b, uint32(de))))
	if ir != is {
		goto bB
	}
	fS = 2
	fT = fR - fS
	if fT != 0 {
		de = de + 1
		df = df + fS
		fR = fT
		goto bA
	}
	dn = dd
	goto y
bu:
	ij = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ij == j&255 {
		goto bC
	}
	fE = 1
	br = v - fE
	c6 = 0
	bs = o + fE
	if base.B2i32(bs&3 == c6)|base.B2i32(br == c6) != 0 {
		H = bs
		I = br
		ar = base.B2i32(br != c6)
		goto t
	}
	ik = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if ik == j&255 {
		aa = bs
		ab = br
		goto m
	}
	fF = 2
	bt = v - fF
	c7 = 0
	bu = o + fF
	if base.B2i32(bu&3 == c7)|base.B2i32(bt == c7) != 0 {
		H = bu
		I = bt
		ar = base.B2i32(bt != c7)
		goto t
	}
	il = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	if il == j&255 {
		aa = bu
		ab = bt
		goto m
	}
	c8 = 3
	bv = v - c8
	c9 = 0
	bw = o + c8
	if base.B2i32(bw&c8 == c9)|base.B2i32(bv == c9) != 0 {
		H = bw
		I = bv
		ar = base.B2i32(bv != c9)
		goto t
	}
	im = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if im == j&255 {
		aa = bw
		ab = bv
		goto m
	}
	fG = 4
	fH = v - fG
	H = o + fG
	I = fH
	ar = base.B2i32(fH != 0)
	goto t
bC:
	aa = o
	ab = v
	goto m
bv:
	bx = H
	da = I
bD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	io = *(*int32)(unsafe.Add(b, uint32(bx)))
	fJ = io ^ fI*16843009
	fK = -2139062144
	if (16843008-fJ|fJ)&fK != fK {
		aa = bx
		ab = da
		goto m
	}
	fL = 4
	fM = bx + fL
	db = da - fL
	if 3 < uint32(db) {
		bx = fM
		da = db
		goto bD
	}
	fN = fM
	dc = db
	goto bw
by:
	as = by
	goto bz
bB:
	fU = dd + 1
	if uint32(fU) < uint32(fA) {
		fD = fU
		goto bs
	}
	goto d
ae:
	it = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if it == j&255 {
		goto bE
	}
	fV = 1
	bA = w - fV
	dg = 0
	bB = p + fV
	if base.B2i32(bB&3 == dg)|base.B2i32(bA == dg) != 0 {
		J = bB
		K = bA
		at = base.B2i32(bA != dg)
		goto n
	}
	iu = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if iu == j&255 {
		ac = bB
		ad = bA
		goto g
	}
	fW = 2
	bC = w - fW
	dh = 0
	bD = p + fW
	if base.B2i32(bD&3 == dh)|base.B2i32(bC == dh) != 0 {
		J = bD
		K = bC
		at = base.B2i32(bC != dh)
		goto n
	}
	iv = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	if iv == j&255 {
		ac = bD
		ad = bC
		goto g
	}
	di = 3
	bE = w - di
	dj = 0
	bF = p + di
	if base.B2i32(bF&di == dj)|base.B2i32(bE == dj) != 0 {
		J = bF
		K = bE
		at = base.B2i32(bE != dj)
		goto n
	}
	iw = int32(*(*uint8)(unsafe.Add(b, uint32(bF))))
	if iw == j&255 {
		ac = bF
		ad = bE
		goto g
	}
	fX = 4
	fY = w - fX
	J = p + fX
	K = fY
	at = base.B2i32(fY != 0)
	goto n
bE:
	ac = p
	ad = w
	goto g
af:
	bG = J
	dk = K
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iy = *(*int32)(unsafe.Add(b, uint32(bG)))
	f0 = iy ^ fZ*16843009
	f1 = -2139062144
	if (16843008-f0|f0)&f1 != f1 {
		ac = bG
		ad = dk
		goto g
	}
	f2 = 4
	f3 = bG + f2
	dl = dk - f2
	if 3 < uint32(dl) {
		bG = f3
		dk = dl
		goto bF
	}
	f4 = f3
	dm = dl
	goto ag
ai:
	au = bH
	goto aj
bG:
	b3 = g
bH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bN) <= uint32(b3) {
		goto a
	}
	dV = b3 + (0 - (af + l2<<1))
	b4 = b3
bI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jb = int32(*(*uint16)(unsafe.Add(b, uint32(b4))))
	if gr != jb {
		goto bJ
	}
	hg = b4 + 2
	jc = int32(*(*uint16)(unsafe.Add(b, uint32(hg))))
	if jc != gq {
		b3 = hg
		goto bH
	}
	h = dV >> 1
	goto b
P:
	if c == 0 {
		ax = l2
		goto f
	}
	if uint32(f) < uint32(c) {
		goto a
	}
	if c == 1 {
		goto bK
	}
	if base.B2i32(uint32(f) < 512)|base.B2i32(244 < uint32(c-11)) == 0 {
		goto bL
	}
bM:
	gm = f - c
	gn = gm + 1
	if gn == 0 {
		goto a
	}
	gp = 2
	bN = g + gm<<1 + gp
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if c == gp {
		goto bG
	}
	gs = 2
	gt = 0
	gu = gt
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = g + gu<<1
bO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bN) <= uint32(av) {
		goto a
	}
	bO = av
	dw = av + (gt - (af + l2<<1))
	dx = av + 4
bP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iQ = int32(*(*uint16)(unsafe.Add(b, uint32(bO))))
	if gr != iQ {
		goto bQ
	}
	gw = bO + 2
	iR = int32(*(*uint16)(unsafe.Add(b, uint32(gw))))
	if iR != gq {
		av = gw
		goto bO
	}
	gx = dw >> 1
	dz = d + gs
	gy = c - gs
	dA = dx
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iS = int32(*(*uint16)(unsafe.Add(b, uint32(dA))))
	iT = int32(*(*uint8)(unsafe.Add(b, uint32(dz))))
	if iS == iT {
		goto bS
	}
	gB = gx + 1
	if uint32(gB) < uint32(gn) {
		gu = gB
		goto bN
	}
	goto a
bK:
	iB = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	bI = 0
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iC = int32(*(*uint16)(unsafe.Add(b, uint32(bI+g))))
	if iB == iC {
		h = bI >> 1
		goto b
	}
	f8 = bI + 2
	if uint32(g+f8) < uint32(g+f<<1) {
		bI = f8
		goto bT
	}
	goto a
bL:
	iD = m.G0
	f9 = 256
	r = iD - f9
	m.G0 = r
	base.MemoryFill(m, r, c, f9)
	bJ = c - 1
	ga = bJ & 3
	ae = c - 4
	do = 0
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = do + d
	iE = int32(*(*uint8)(unsafe.Add(b, uint32(bK))))
	gb = 3
	iF = ae + gb
	*(*uint8)(unsafe.Add(b, uint32(r+iE))) = uint8(iF)
	gc = 1
	iG = int32(*(*uint8)(unsafe.Add(b, uint32(bK+gc))))
	gd = 2
	iH = ae + gd
	*(*uint8)(unsafe.Add(b, uint32(r+iG))) = uint8(iH)
	iI = int32(*(*uint8)(unsafe.Add(b, uint32(bK+gd))))
	iJ = ae + gc
	*(*uint8)(unsafe.Add(b, uint32(r+iI))) = uint8(iJ)
	iK = int32(*(*uint8)(unsafe.Add(b, uint32(bK+gb))))
	*(*uint8)(unsafe.Add(b, uint32(r+iK))) = uint8(ae)
	ge = 4
	gf = ae - ge
	dp = do + ge
	if bJ&-4 != dp {
		ae = gf
		do = dp
		goto bU
	}
	if ga != 0 {
		goto bV
	}
bW:
	gi = 2
	iM = int32(*(*uint8)(unsafe.Add(b, uint32(bJ+d))))
	bL = bJ
bX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gj = bL << 1
	dt = int32(*(*uint16)(unsafe.Add(b, uint32(g+gj))))
	if iM == dt {
		goto bY
	}
bZ:
	if uint32(dt) <= 255 {
		goto b0
	}
	gk = c
b1:
	gl = gk + bL
	if uint32(gl) < uint32(f) {
		bL = gl
		goto bX
	}
	dv = -1
b2:
	m.G0 = r + 256
	if dv != -2 {
		h = dv
		goto b
	}
	goto bM
bV:
	dq = gf + 3
	dr = dp + d
	gg = ga
b3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iL = int32(*(*uint8)(unsafe.Add(b, uint32(dr))))
	*(*uint8)(unsafe.Add(b, uint32(r+iL))) = uint8(dq)
	ds = 1
	gh = gg - ds
	if gh != 0 {
		dq = dq - ds
		dr = dr + ds
		gg = gh
		goto b3
	}
	goto bW
b4:
	dv = bL - c + 1
	goto b2
bY:
	bM = c
	du = gj + (g - gi)
b5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bM == 1 {
		goto b4
	}
	iN = int32(*(*uint16)(unsafe.Add(b, uint32(du))))
	iO = int32(*(*uint8)(unsafe.Add(b, uint32(bM+(d-gi)))))
	if iN == iO {
		bM = bM - 1
		du = du - 2
		goto b5
	}
	goto bZ
b0:
	iP = int32(*(*uint8)(unsafe.Add(b, uint32(r+dt))))
	gk = iP
	goto b1
bQ:
	dy = 2
	gv = bO + dy
	if uint32(gv) < uint32(bN) {
		bO = gv
		dw = dw + dy
		dx = dx + dy
		goto bP
	}
	goto a
bS:
	gz = 1
	gA = gy - gz
	if gA != 0 {
		dz = dz + gz
		gy = gA
		dA = dA + 2
		goto bR
	}
	h = gx
	goto b
Q:
	iU = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	bP = 0
b6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iV = int32(*(*uint16)(unsafe.Add(b, uint32(bP+g))))
	if iU == iV {
		h = bP >> 1
		goto b
	}
	gC = bP + 2
	if uint32(g+gC) < uint32(g+f<<1) {
		bP = gC
		goto b6
	}
	goto a
R:
	iW = m.G0
	gD = 256
	aw = iW - gD
	m.G0 = aw
	base.MemoryFill(m, aw, c, gD)
	dB = c - 1
	dC = d
	dD = dB
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gE = int32(*(*uint16)(unsafe.Add(b, uint32(dC))))
	if 255 < uint32(gE) {
		bR = -2
		goto I
	}
	*(*uint8)(unsafe.Add(b, uint32(gE+aw))) = uint8(dD)
	gF = dD - 1
	if gF != 0 {
		dC = dC + 2
		dD = gF
		goto b7
	}
	gG = 1
	iX = int32(*(*uint16)(unsafe.Add(b, uint32(d+dB<<(uint(gG)%32)))))
	bQ = dB
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gH = bQ << 1
	dE = int32(*(*uint16)(unsafe.Add(b, uint32(g+gH))))
	if iX == dE {
		goto b9
	}
ca:
	if uint32(dE) <= 255 {
		goto cb
	}
	gJ = c
cc:
	gK = gJ + bQ
	if uint32(gK) < uint32(f) {
		bQ = gK
		goto b8
	}
	bR = -1
I:
	m.G0 = aw + 256
	if bR != -2 {
		h = bR
		goto b
	}
	goto S
cd:
	bR = bQ - c + 1
	goto I
b9:
	dF = c << (uint(gG) % 32)
	dG = gH + (g - 2)
ce:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gI = dF - 2
	if gI == 0 {
		goto cd
	}
	iY = int32(*(*uint16)(unsafe.Add(b, uint32(dG))))
	iZ = int32(*(*uint16)(unsafe.Add(b, uint32(dF+(d-4)))))
	if iY == iZ {
		dF = gI
		dG = dG - 2
		goto ce
	}
	goto ca
cb:
	i0 = int32(*(*uint8)(unsafe.Add(b, uint32(aw+dE))))
	gJ = i0
	goto cc
T:
	gL = 0
	dH = 4
	gM = f - c
	dI = 1
	gN = c<<(uint(dI)%32) - dH
	gO = g + gM<<(uint(dI)%32) + 2
	dJ = gL
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dK = -1
	if uint32(gM+dI) <= uint32(dJ) {
		bW = dK
		goto v
	}
	i1 = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	i2 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	bS = g + dJ<<1
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(gO) <= uint32(bS) {
		bW = dK
		goto v
	}
	bT = bS
	bU = bS + (gL - g)
ch:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i3 = int32(*(*uint16)(unsafe.Add(b, uint32(bT))))
	if i1 != i3 {
		goto ci
	}
	gR = bT + 2
	i4 = int32(*(*uint16)(unsafe.Add(b, uint32(gR))))
	if i4 != i2 {
		bS = gR
		goto cg
	}
	gS = bU >> 1
	dL = 0
	if gN == dL {
		bV = dL
		goto J
	}
	dM = d + dH
	dN = bU + (g + dH)
	gT = gN
cj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gU = int32(*(*uint8)(unsafe.Add(b, uint32(dM))))
	gV = int32(*(*uint8)(unsafe.Add(b, uint32(dN))))
	if gU == gV {
		goto ck
	}
	bV = gU - gV
J:
	if bV != 0 {
		dJ = gS + base.B2i32(bV != 0)
		goto cf
	}
	bW = gS
v:
	h = bW
	goto b
ci:
	gP = 2
	gQ = bT + gP
	if uint32(gQ) < uint32(gO) {
		bT = gQ
		bU = bU + gP
		goto ch
	}
	bW = dK
	goto v
ck:
	dO = 1
	gW = gT - dO
	if gW != 0 {
		dM = dM + dO
		dN = dN + dO
		gT = gW
		goto cj
	}
	bV = dL
	goto J
c:
	dU = -1
	goto w
U:
	dP = 4
	g2 = 0
	g3 = g2
cl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bY = g + g3<<1
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bX) <= uint32(bY) {
		goto c
	}
	bZ = bY + (g2 - g)
	b0 = bY
cn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i5 = int32(*(*uint16)(unsafe.Add(b, uint32(b0))))
	if g1 != i5 {
		goto co
	}
	g6 = b0 + 2
	i6 = int32(*(*uint16)(unsafe.Add(b, uint32(g6))))
	if i6 != g0 {
		bY = g6
		goto cm
	}
	g7 = bZ >> 1
	dQ = d + dP
	g8 = c<<1 - dP
	dR = bZ + (g + dP)
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i7 = int32(*(*uint16)(unsafe.Add(b, uint32(dQ))))
	i8 = int32(*(*uint16)(unsafe.Add(b, uint32(dR))))
	if i7 != i8 {
		goto cq
	}
	dS = 2
	g9 = g8 - dS
	if g9 != 0 {
		dQ = dQ + dS
		g8 = g9
		dR = dR + dS
		goto cp
	}
	dU = g7
	goto w
co:
	g4 = 2
	g5 = b0 + g4
	if uint32(g5) < uint32(bX) {
		bZ = bZ + g4
		b0 = g5
		goto cn
	}
	goto c
cq:
	ha = g7 + 1
	if uint32(ha) < uint32(gY) {
		g3 = ha
		goto cl
	}
	goto c
X:
	hb = 2
	hc = b2 + hb
	if uint32(hc) < uint32(bX) {
		b2 = hc
		dT = dT + hb
		goto W
	}
	goto c
bJ:
	he = 2
	hf = b4 + he
	if uint32(hf) < uint32(bN) {
		dV = dV + he
		b4 = hf
		goto bI
	}
	goto a
	goto a
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, fy, c, fz, fA, fB, fC, fD, fE, fF, aA, fG, fH, b9, s, W int32
	var fI, N, ca, cb, X, cc, aB, aC, cd, ce, cf, cg, fJ, ch, ci, cj int32
	var ck, aD, aE, aF, cl, fK, cm, cn, co, aG, fL, fM, fN, l, cp, d int32
	var cq, cr, g, Y, cs, aH, ct, aI, cu, cv, aJ, fO, fP, cw, aK, cx int32
	var aL, cy, aM, cz, cA, fQ, aN, C, aO, aP, aQ, cB, cC, aR, fR, cD int32
	var aS, aT, fS, O, P, aU, t, fT, D, cE, aV, cF, cG, fU, fV, aW int32
	var fW, fX, fY, fZ, aX, f0, f1, Z, f2, f3, cH, cI, aY, f4, f5, cJ int32
	var f6, cK, aZ, cL, f7, f8, a0, cM, a1, f9, ga, gb, a2, gc, gd, aa int32
	var ge, gf, cN, gg, E, a3, gh, gi, cO, gj, cP, a4, cQ, gk, gl, a5 int32
	var cR, gm, cS, gn, cT, a6, cU, a7, gp, gq, gr, a8, gs, gt, ab, gu int32
	var gv, cV, gw, Q, cW, ac, F, cX, gx, gy, gz, R, gA, gB, gC, gD int32
	var ad, gE, gF, ae, gG, gH, cY, cZ, a9, gI, gJ, c0, gK, c1, ba, c2 int32
	var gL, gM, bb, bc, gN, gO, af, gP, gQ, bd, c3, gR, c4, c5, be, gS int32
	var gT, gU, bf, gV, gW, ag, gX, gY, c6, gZ, G, bg, g0, g1, c7, g2 int32
	var bh, c8, bi, c9, g3, g4, g5, g6, g7, ah, g8, g9, bj, da, ha, db int32
	var dc, bk, hb, ai, S, hc, dd, hd, de, he, z, df, hf, hg, n, bl int32
	var dg, dh, hh, i, di, u, v, dj, dk, dl, hi, hj, dm, bm, hk, hl int32
	var hm, dn, do, dp, dq, hn, dr, ho, hp, hq, aj, hr, hs, ht, ds, dt int32
	var A, hu, du, dv, T, ak, hv, bn, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, e, dw, al, hG, hH, dx, bo, dy, dz, dA, hI, hJ, hK, hL int32
	var hM, hN, dB, hO, hP, o, dC, hQ, hR, hS, hT, hU, bp, dD, hV, hW int32
	var hX, bq, hY, hZ, dE, dF, h0, dG, dH, f, br, h1, h2, h, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, bs, dI, dJ, ib, p, ic, id, ie, ig, dK int32
	var dL, ih, dM, dN, bt, q, ii, ij, bu, ik, il, im, dO, dP, in, bv int32
	var io, ip, iq, dQ, am, ir, dR, bw, dS, bx, dT, by, dU, is, dV, dW int32
	var dX, dY, j, it, w, iu, iv, iw, ix, iy, iz, iA, dZ, iB, iC, iD int32
	var iE, iF, bz, iG, iH, iI, iJ, bA, an, iK, iL, d0, iM, d1, iN, iO int32
	var iP, d2, H, d3, iQ, iR, iS, bB, iT, d4, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, B, i3, i4, d5, k, i5, d6, i6, d7, i7, ao, i8, i9 int32
	var ja, jb, jc, d8, jd, je, d9, ea, bC, bD, eb, bE, ec, ed, ee, ef int32
	var bF, eg, eh, bG, ei, bH, bI, ej, jf, jg, jh, ek, el, ji, jj, em int32
	var en, jk, bJ, eo, ep, jl, eq, er, bK, bL, es, bM, et, eu, ev, ew int32
	var bN, ex, ey, bO, ez, bP, bQ, eA, jm, r, I, J, bR, K, L, jn int32
	var eB, ap, eC, jo, bS, eD, jp, eE, eF, eG, jq, bT, eH, jr, eI, eJ int32
	var js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, eK, jG int32
	var jH, eL, jI, aq, jJ, U, eM, bU, eN, ar, eO, bV, eP, bW, eQ, eR int32
	var eS, eT, jK, eU, eV, eW, eX, eY, bX, bY, bZ, eZ, e0, jL, e1, e2 int32
	var e3, e4, e5, e6, jM, jN, as, jO, jP, x, jQ, at, jR, V, e7, b0 int32
	var e8, au, e9, b1, fa, b2, fb, fc, fd, fe, jS, ff, fg, fh, fi, fj int32
	var b3, b4, b5, fk, fl, jT, fm, fn, fo, fp, fq, fr, jU, jV, av, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, j4, j5, fs, j6, y, b6, j7 int32
	var ft, j8, j9, ka, b7, b8, kb, kc, aw, ax, kd, ay, ke, kf, fu, kg int64
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, fv int64
	var fw, kw, fx, kx int64
	_, _, _, _, _, _, _, _, _, _, _, _ = hP, hY, ic, id, ie, ir, iB, iG, iO, iP, jP, jX
	az = 0
	fy = m.G0
	c = fy - 96
	m.G0 = c
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch fz - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	cq = -2
	cr = d * -480352335
	if uint32(cr) <= 1 {
		goto ag
	}
	g = cr & cq
ah:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if Y == 0 {
		O = az
		P = az
		goto x
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l0)+208))
	cs = base.I32_wrap_i64(ft) & 255
	aH = int32(uint32(g) >> (uint(cs) % 32))
	ct = 2
	aI = Y + aH<<(uint(ct)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	cu = 32 - cs
	cv = Y + int32(1)<<(uint(cu)%32)<<(uint(ct)%32) + aH<<3
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto ai
	}
	if aJ&-2 != g {
		goto y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fO != d {
		goto y
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(c)))
	ay = j9
z:
	aS = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	aT = base.I32_wrap_i64(ay)
	if aT == 0 {
		goto aj
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 2 <= uint32(fS) {
		eK = aT
		goto A
	}
	O = aT
	P = aS
x:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aU
	t = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fT
	D = *(*int32)(unsafe.Add(a, uint32(c+76)))
	cE = D & 3
	switch cE - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		ac = aU
		goto s
	default:
	}
	cG = D & -4
	fU = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+40)))
	if fV&4 == 0 {
		goto am
	}
	cR = cG
an:
	gm = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	Q = gm
o:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	if cW&32768 != 0 {
		ac = 1
		goto s
	}
	ac = int32(uint32(cW&16384) >> 14)
s:
	if ac == 0 {
		goto t
	}
	F = d & -4
	switch d&3 - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto B
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+40)))
	if gx&4 == 0 {
		G = cX
		goto g
	}
	gy = *(*int32)(unsafe.Add(a, uint32(F)+44))
	gz = *(*int32)(unsafe.Add(a, uint32(gy-16)))
	bb = gz
C:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gN = *(*int32)(unsafe.Add(a, uint32(bb)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	af = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(af)+792))
	*(*int32)(unsafe.Add(a, uint32(af)+792)) = gP + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = af
	gQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = gQ
	m.StepsLeft = b - 1
	bd = Fn6613(m, l1, d)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bd
	if bc != 0 {
		goto aq
	}
	c4 = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = c4
	if c3 != 0 {
		dc = bd
		bk = c3
		goto D
	}
	ai = bd
E:
	if ai == 0 {
		goto t
	}
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(ai+20))))
	if ke<<32 != -532575944704 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
t:
	S = c + 72
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dd = 16
	kf = *(*int64)(unsafe.Add(a, uint32(hc+dd)))
	*(*uint32)(unsafe.Add(a, uint32(c)+60)) = uint32(kf)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	de = c + 52
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hd
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	he = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = he
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = de
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	df = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(df)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	hf = 25395288
	hg = m.G0
	n = hg - dd
	m.G0 = n
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dg == df {
		goto as
	}
	i = dg
at:
	switch i {
	case 0, 9, 10, 11:
		goto au
	case 1:
		goto av
	case 2, 3, 4:
		u = 0
		v = i
		goto a
	case 5, 6, 7:
		goto aw
	default:
	case 13, 14, 15:
		goto ax
	case 17, 18, 19:
		goto ay
	case 21, 22, 23:
		goto az
	case 25, 26, 27:
		di = i
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	fF = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+340))
	fH = *(*int32)(unsafe.Add(a, uint32(l2)+336))
	b9 = fG - fH
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(fF)+48))
	if W == s {
		l = s
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if fI == 0 {
		l = s
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ca = -2
	cb = aA * -480352335
	if uint32(cb) <= 1 {
		goto aB
	}
	X = cb & ca
aC:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	aB = int32(uint32(X) >> (uint(cc) % 32))
	aC = *(*int32)(unsafe.Add(a, uint32(N+aB<<2)))
	if aC == 0 {
		l = s
		goto b
	}
	cd = 32 - cc
	if N != 0 {
		goto aD
	}
	ce = 0
aE:
	cf = N + ce<<2
	if X == aC&-2 {
		goto aF
	}
aG:
	ch = -1
	ci = int32(int64(ch<<(uint(cd)%32)) ^ int64(ch))
	cj = ci & (aB + 1)
	ck = *(*int32)(unsafe.Add(a, uint32(N+cj<<2)))
	if ck == 0 {
		l = s
		goto b
	}
	aD = 2
	aE = ck
	aF = cj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == aE&-2 {
		goto aI
	}
aJ:
	cm = (aD + aF) & ci
	cn = *(*int32)(unsafe.Add(a, uint32(N+cm<<2)))
	if cn != 0 {
		aD = aD + 1
		aE = cn
		aF = cm
		goto aH
	}
	l = s
b:
	if l != 0 {
		goto aK
	}
	cp = 0
aL:
	d = cp
	goto n
ae:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = fE
	goto n
af:
	fA = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if fA != 1 {
		fD = *(*int32)(unsafe.Add(a, uint32(l2)+80))
		d = fD - 32 | 3
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if fB != 1 {
		goto aA
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	d = fC - 48 | 1
	goto n
aB:
	X = ca
	goto aC
aD:
	ce = int32(1) << (uint(cd) % 32)
	goto aE
G:
	if uint32(co) < 2 {
		l = s
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if uint32(fL) <= uint32(b9) {
		l = s
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+b9<<2)))
	l = fN
	goto b
aF:
	cg = cf + aB*20
	fJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if fJ == aA {
		co = aC
		aG = cg
		goto G
	}
	goto aG
aI:
	cl = cf + aF*20
	fK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fK == aA {
		co = aE
		aG = cl
		goto G
	}
	goto aJ
aK:
	cp = l | 2
	goto aL
ag:
	g = cq
	goto ah
aM:
	j6 = m.G0
	y = j6 - 1056
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 8579281
	b6 = y + 32
	m.StepsLeft = b - 1
	Fn3720(m, b6, 8452071, y+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	j7 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn973(m, j7, 8631474, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b6
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = c + 96
	m.StepsLeft = b
	return fs
K:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j5
	fs = 0
	goto J
aN:
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	goto K
L:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto aO
	}
aP:
	fx = *(*int64)(unsafe.Add(a, uint32(eL+56)))
	if fx&-4294967296 != -523986010112 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	Fn2469(m, eL, jH+840, d)
	a = m.M
	b = m.StepsLeft
	jY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(jY))) = jZ
	goto K
p:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto L
A:
	jG = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = jG
	fs = 1
	goto J
ai:
	j8 = *(*int64)(unsafe.Add(a, uint32(c)))
	ay = j8
	goto z
y:
	fP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(fP)
	cw = -1
	ka = *(*int64)(unsafe.Add(a, uint32(c)+80))
	aK = 1
	cx = az
	aL = Y
	cy = aI
	aM = aJ
	cz = aH
	b7 = ka
	b8 = ft
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = c + 80
	if cx != 0 {
		aN = cA
		C = aL
		aw = b7
		ax = b8
		aO = 1
		goto M
	}
	if aM == 1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = aM | 1
	kc = *(*int64)(unsafe.Add(a, uint32(l0)+208))
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aN = c
	C = fQ
	aw = b7
	ax = kc
	aO = 0
M:
	aP = (aK + cz) & int32(int64(cw<<(uint(cu)%32))^int64(cw))
	aQ = C + aP<<2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aQ
	if C != 0 {
		goto aU
	}
	cB = 0
aV:
	cC = C + cB<<2 + aP<<3
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 0 {
		goto aW
	}
	cD = aN
aX:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aw
	kd = *(*int64)(unsafe.Add(a, uint32(cD)))
	ay = kd
	goto z
aT:
	kb = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = cA
	C = aL
	aw = kb
	ax = b8
	aO = 1
	goto M
aU:
	cB = int32(1) << (uint(32-base.I32_wrap_i64(ax)&255) % 32)
	goto aV
N:
	aK = aK + 1
	cx = aO
	aL = C
	cy = aQ
	aM = aR
	cz = aP
	b7 = aw
	b8 = ax
	goto aS
aW:
	if aR&-2 != g {
		goto N
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cC)))
	if fR != d {
		goto N
	}
	cD = c
	goto aX
aj:
	O = 0
	P = aS
	goto x
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(cT)+60))
	cU = a6 & 3
	if 2 <= uint32(cU) {
		goto aY
	}
	a8 = a6 & -4
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	if gs&1 != 0 {
		goto aZ
	}
	ab = a8
a0:
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	if gu&1 != 0 {
		goto a1
	}
	cV = ab
a2:
	gw = *(*int32)(unsafe.Add(a, uint32(cV+32)))
	Q = gw
	goto o
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gn = *(*int32)(unsafe.Add(a, uint32(cS)+24))
	Q = gn
	goto o
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if a3 == 0 {
		goto P
	}
	gh = *(*int32)(unsafe.Add(a, uint32(E)+52))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	gj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(gj) <= uint32(cO) {
		goto P
	}
	cP = a3 + 8
	if cP != 0 {
		goto a3
	}
	a4 = 4
a4:
	if a4 != 0 {
		goto a5
	}
	cQ = 4
a6:
	gk = *(*int32)(unsafe.Add(a, uint32(cO<<2+cQ)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk&-8)+4)))
	if gl != 14 {
		ac = aU
		goto s
	}
	a5 = D & -4
	switch cE {
	case 0:
		cR = a5
		goto an
	case 1:
		cT = a5
		goto O
	default:
		cS = a5
		goto R
	}
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(aV)+60))
	cM = a0 & 3
	if 2 <= uint32(cM) {
		goto a7
	}
	a2 = a0 & -4
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	if gc&1 != 0 {
		goto a8
	}
	aa = a2
a9:
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	if ge&1 != 0 {
		goto ba
	}
	cN = aa
bb:
	gg = *(*int32)(unsafe.Add(a, uint32(cN+32)))
	E = gg
	goto h
bc:
	aX = cF & -4
	f0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	if f0&1 != 0 {
		goto bd
	}
	Z = aX
be:
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if f2&1 != 0 {
		goto bf
	}
	cH = Z
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(cH+32)))
	aY = *(*int32)(unsafe.Add(a, uint32(cI)+48))
	if aY == 0 {
		goto Q
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cI)+52))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(f6) <= uint32(cJ) {
		goto Q
	}
	cK = aY + 8
	if cK != 0 {
		goto bh
	}
	aZ = 4
bi:
	if aZ != 0 {
		goto bj
	}
	cL = 4
bk:
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ<<2+cL)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7&-8)+4)))
	if f8 != 14 {
		cT = aV
		goto O
	}
	goto S
am:
	fZ = *(*int32)(unsafe.Add(a, uint32(D&-4)+8))
	E = fZ
	goto h
al:
	aW = D & -4
	fW = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+40)))
	if fX&4 != 0 {
		cS = aW
		goto R
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	E = fY
	goto h
ak:
	aV = D & -4
	cF = *(*int32)(unsafe.Add(a, uint32(aV)+60))
	if cF&2 == 0 {
		goto bc
	}
	goto S
bd:
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)))))
	Z = f1 & -8
	goto be
bf:
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	cH = f3 & -8
	goto bg
bh:
	aZ = cK
	goto bi
bj:
	cL = aZ
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	if cM == 3 {
		goto bl
	}
	a1 = a0 & -4
	f9 = 0
	ga = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	if ga&1 == f9 {
		E = a1
		goto h
	}
	gb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	E = gb & -8
	goto h
a8:
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	aa = gd & -8
	goto a9
ba:
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	cN = gf & -8
	goto bb
a3:
	a4 = cP
	goto a4
a5:
	cQ = a4
	goto a6
bm:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if cU == 3 {
		goto bm
	}
	a7 = a6 & -4
	gp = 0
	gq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	if gq&1 == gp {
		Q = a7
		goto o
	}
	gr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	Q = gr & -8
	goto o
aZ:
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	ab = gt & -8
	goto a0
a1:
	gv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	cV = gv & -8
	goto a2
D:
	hb = *(*int32)(unsafe.Add(a, uint32(bk)+792))
	*(*int32)(unsafe.Add(a, uint32(bk)+792)) = hb - 1
	ai = dc
	goto E
g:
	bg = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if bg == 0 {
		goto H
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(g2) <= uint32(c7) {
		goto H
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c8 = bg + 8
	if c8 != 0 {
		goto bn
	}
	bi = 4
bo:
	if bi != 0 {
		goto bp
	}
	c9 = 4
bq:
	g3 = *(*int32)(unsafe.Add(a, uint32(c7<<2+c9)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3&-8)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+24))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	ah = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+792))
	*(*int32)(unsafe.Add(a, uint32(ah)+792)) = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ah
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g9
	m.StepsLeft = b - 1
	bj = Fn6613(m, l1, d)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bj
	if bh != 0 {
		goto br
	}
	db = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = db
	if da == 0 {
		ai = bj
		goto E
	}
	dc = bj
	bk = da
	goto D
T:
	c5 = R & 3
	if 2 <= uint32(c5) {
		goto bt
	}
	bf = R & -4
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	if gV&1 != 0 {
		goto bu
	}
	ag = bf
bv:
	gX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	if gX&1 != 0 {
		goto bw
	}
	c6 = ag
bx:
	gZ = *(*int32)(unsafe.Add(a, uint32(c6+32)))
	G = gZ
	goto g
by:
	ad = R & -4
	gE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if gE&1 != 0 {
		goto bz
	}
	ae = ad
bA:
	gG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if gG&1 != 0 {
		goto bB
	}
	cY = ae
bC:
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+32)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cZ)+48))
	if a9 == 0 {
		goto I
	}
	gI = *(*int32)(unsafe.Add(a, uint32(cZ)+52))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(gK) <= uint32(c0) {
		goto I
	}
	c1 = a9 + 8
	if c1 != 0 {
		goto bD
	}
	ba = 4
bE:
	if ba != 0 {
		goto bF
	}
	c2 = 4
bG:
	gL = *(*int32)(unsafe.Add(a, uint32(c0<<2+c2)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL&-8)+4)))
	if gM == 14 {
		goto T
	}
	bb = ad
	goto C
bH:
	gD = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bb = gD
	goto C
B:
	gC = *(*int32)(unsafe.Add(a, uint32(F)+24))
	G = gC
	goto g
ap:
	gA = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+40)))
	if gB&4 != 0 {
		goto bH
	}
	goto B
ao:
	R = *(*int32)(unsafe.Add(a, uint32(F)+60))
	if R&2 == 0 {
		goto by
	}
	goto T
bz:
	gF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	ae = gF & -8
	goto bA
bB:
	gH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	cY = gH & -8
	goto bC
bD:
	ba = c1
	goto bE
bF:
	c2 = ba
	goto bG
aq:
	gR = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	c4 = gR
	goto ar
bI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	if c5 == 3 {
		goto bI
	}
	be = R & -4
	gS = 0
	gT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	if gT&1 == gS {
		G = be
		goto g
	}
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)))))
	G = gU & -8
	goto g
bu:
	gW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	ag = gW & -8
	goto bv
bw:
	gY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	c6 = gY & -8
	goto bx
bn:
	bi = c8
	goto bo
bp:
	c9 = bi
	goto bq
br:
	ha = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	db = ha
	goto bs
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hu
	if A == 0 {
		B = z
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dv = A + 24
	fu = *(*int64)(unsafe.Add(a, uint32(dv)))
	if uint64(fu) < 18446743571198377984 {
		goto j
	}
	T = base.I32_wrap_i64(fu)
	ak = T & -1048576
	hv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hv != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	hw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)+8))))
	if hw == 0 {
		goto j
	}
	hx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(T)>>6)&16380-192)))))
	if int32(uint32(hx)>>(uint(int32(uint32(T)>>3))%32))&1 != 0 {
		goto j
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+16)))
	if hy == 1 {
		goto bK
	}
bL:
	hD = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(T&-4096)+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, hD, T, hF)
	a = m.M
	b = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(dv))) = base.I64_extend_i32_u(du) | -498216206336
	e = *(*int32)(unsafe.Add(a, uint32(du&-1048576)))
	if e == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if dw != A {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if 2 <= uint32(al) {
		goto bM
	}
	hH = *(*int32)(unsafe.Add(a, uint32(e)+196))
	dx = hH + al
	if dx == 0 {
		goto u
	}
	bo = dx
bN:
	dy = base.B2i32(al != 0)
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = dy
	dz = 2
	if uint32(bo) <= uint32(dz) {
		goto bO
	}
	dA = bo
bP:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = dA - dy
k:
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	dF = Fn1061(m, 120)
	a = m.M
	b = m.StepsLeft
	if dF != 0 {
		f = dF
		goto U
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	dG = 0
	m.StepsLeft = b - 1
	dH = Fn5610(m, h0, dG, 120, dG, dE)
	a = m.M
	b = m.StepsLeft
	if dH != 0 {
		f = dH
		goto U
	}
	bs = 0
bQ:
	if bs == 0 {
		B = z
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dJ = dI & -1048576
	ib = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if ib != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(dJ)+32))
	ic = 48
	id = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	ie = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(int32(120))))
	ig = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if uint32(ig) < uint32(dK) {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(p)))
	ih = *(*int32)(unsafe.Add(a, uint32(dL)+968))
	if ih != 0 {
		goto c
	}
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+48))))
	dN = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if dN == -1 {
		goto bR
	}
	bt = dN
bS:
	if uint32(dM) < uint32(bt) {
		goto c
	}
	q = dL + 832
	ii = 5
	ij = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ij+172)))
	ik = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+968))
	if il != 0 {
		goto c
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	dO = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+2349)) = uint16(dO)
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+2348)) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(q)+2351)) = uint8(dO)
	*(*int64)(unsafe.Add(a, uint32(q)+2340)) = base.I64_extend_i32_u(dM) | base.I64_extend_i32_u(bt)<<32
	if im == dP {
		goto bT
	}
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+2316)) = uint8(iD)
	iE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+3196))))
	if iE != 99 {
		goto c
	}
bU:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q)+3196)), uint32(ii))
	iF = *(*int32)(unsafe.Add(a, uint32(q)))
	bz = *(*int32)(unsafe.Add(a, uint32(iF)+68))
	iG = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bz)+1260)), base.Ui32(int32(2))))
	iH = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bz)+1276)), uint32(iH))
	m.StepsLeft = b - 1
	Fn7353(m, bz)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(dI+16))) = base.I64_extend_i32_u(bs)
	iI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if iI == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	iJ = Fn2461(m, l1, c+88, S)
	a = m.M
	b = m.StepsLeft
	if iJ != 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fv = *(*int64)(unsafe.Add(a, uint32(bA+16)))
	if fv&-4294967296 == -523986010112 {
		B = z
		goto i
	}
	an = base.I32_wrap_i64(fv)
	if an == 0 {
		B = z
		goto i
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	iL = *(*int32)(unsafe.Add(a, uint32(an)+108))
	if iL != 0 {
		goto bV
	}
bW:
	d0 = bA & -1048576
	iM = *(*int32)(unsafe.Add(a, uint32(d0)))
	if iM == 0 {
		goto bX
	}
bY:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	d2 = bA + 16
	fw = *(*int64)(unsafe.Add(a, uint32(d2)))
	if uint64(fw) < 18446743571198377984 {
		goto l
	}
	H = base.I32_wrap_i64(fw)
	d3 = H & -1048576
	iQ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iQ != 0 {
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d3)+32))
	iS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iR)+8))))
	if iS == 0 {
		goto l
	}
	bB = H & -1048576
	iT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB|int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(iT)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+16)))
	if iU == 1 {
		goto bZ
	}
b0:
	iZ = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, iZ, H, i1)
	a = m.M
	b = m.StepsLeft
l:
	*(*int64)(unsafe.Add(a, uint32(d2))) = -523986010112
	B = z
i:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d5
	if B == 0 {
		goto aN
	}
	k = l0 + 200
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if i5 != 0 {
		goto b1
	}
b2:
	ao = d & -4
	switch d&3 - 1 {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2:
		goto b5
	default:
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if i8&64 == 0 {
		goto q
	}
r:
	if g == 0 {
		goto p
	}
	if O == 0 {
		goto b6
	}
	jg = *(*int32)(unsafe.Add(a, uint32(P)))
	if jg == 1 {
		goto b7
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	em = 32 - jj
	en = int32(1) << (uint(em) % 32)
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if jk != 0 {
		goto b8
	}
	bJ = 0
b9:
	if uint32(el+ji) < uint32(int32(uint32(bJ*3)>>2)) {
		r = O
		I = P
		J = g
		goto m
	}
	eo = 2
	if uint32(el) < uint32(int32(uint32(bJ)>>(uint(eo)%32))) {
		goto ca
	}
	ep = en
cb:
	m.StepsLeft = b - 1
	jl = Fn2466(m, k, ep, 1)
	a = m.M
	b = m.StepsLeft
	if jl == 2 {
		goto p
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	er = 32 - eq
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bL = int32(uint32(g) >> (uint(eq) % 32))
	es = 2
	bM = bK + bL<<(uint(es)%32)
	et = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(et) < uint32(es) {
		goto cc
	}
	ev = -1
	ew = bL
	bN = 1
	ex = et
	ey = bM
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ex | bO
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bP = (ew + bN) & int32(int64(ev<<(uint(er)%32))^int64(ev))
	bQ = ez + bP<<2
	eA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(bO) < uint32(eA) {
		ew = bP
		bN = bN + bO
		ex = eA
		ey = bQ
		goto cd
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	r = ez + int32(1)<<(uint(32-jm)%32)<<2 + bP<<3
	I = bQ
	J = g
m:
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bR
	if bR == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(bR&-1048576)))
	if K == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 4
	L = K + 128
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(K)+273)))
	if jn != 1 {
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(K)+256))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if eC != 0 {
		goto ce
	}
cf:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if eG != 0 {
		goto cg
	}
ch:
	js = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if js != 0 {
		goto ci
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if uint32(jv) < uint32(jw) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, K, 20)
	a = m.M
	b = m.StepsLeft
f:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jx + 1
	jy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF
	eK = r
	goto A
a:
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[3]))
	if dk == dj {
		bm = dj
		goto W
	}
	dl = 0
	hi = *(*int32)(unsafe.Add(a, uint32(dk)+24))
	if hi == dl {
		bm = dl
		goto W
	}
	hj = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if hj&128 != 0 {
		goto ck
	}
	dm = 1
cl:
	bm = dm
W:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hl = *(*int32)(unsafe.Add(a, uint32(c+60)))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	dn = Fn5881(m, l1, hf, hk, hl, u, hm)
	a = m.M
	b = m.StepsLeft
	do = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dn
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dp
	if dn != 0 {
		goto cm
	}
	ds = dp
	dt = do
	A = z
cn:
	*(*int32)(unsafe.Add(a, uint32(dt))) = ds
	m.G0 = n + 16
	goto bJ
aw:
	u = 2
	v = i
	goto a
F:
	u = 16
	v = di
	goto a
as:
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if 16 < uint32(dh) {
		di = 25
		goto F
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[6]))))
	i = hh
	goto at
az:
	u = 12
	v = i
	goto a
ay:
	u = 8
	v = i
	goto a
av:
	u = 7
	v = i
	goto a
ax:
	u = 6
	v = i
	goto a
au:
	u = 4
	v = i
	goto a
ck:
	dm = 2
	goto cl
cm:
	dq = 1
	hn = *(*int32)(unsafe.Add(a, uint32(c)))
	if hn != 0 {
		aj = dq
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	if dr == 0 {
		goto X
	}
	ho = *(*int32)(unsafe.Add(a, uint32(dr)+24))
	if ho == 0 {
		goto X
	}
	hp = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if hp&16 == 0 {
		aj = dq
		goto v
	}
X:
	if bl == 0 {
		goto co
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aj = hq & 1
v:
	m.StepsLeft = b - 1
	hr = Fn1633(m, l1, (v+bm)&255, aj, n+12, bl)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ds = ht
	dt = hs
	A = hr
	goto cn
co:
	aj = 0
	goto v
bK:
	hz = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+68))
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB+172)))
	if hA != hC {
		goto j
	}
	goto bL
u:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if hI != 1 {
		goto k
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(A&-1048576)))
	if hJ != 0 {
		goto k
	}
	if dw != 0 {
		goto cp
	}
cq:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = A
	hL = *(*int32)(unsafe.Add(a, uint32(e)+172))
	hM = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(hL) < uint32(hM) {
		goto k
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if hN == 0 {
		goto cr
	}
cs:
	o = *(*int32)(unsafe.Add(a, uint32(e)+256))
	dC = *(*int32)(unsafe.Add(a, uint32(o)+144))
	hQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+968))
	if hR == 3 {
		goto Y
	}
	hS = *(*int32)(unsafe.Add(a, uint32(o)+204))
	if hS != 99 {
		goto Y
	}
	hT = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bp = hU - 1
	dD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(dD) <= uint32(bp) {
		goto ct
	}
	hV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(hV+bp<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(o))) = hW - -1048576
	hX = *(*int32)(unsafe.Add(a, uint32(dC)))
	bq = *(*int32)(unsafe.Add(a, uint32(hX)+68))
	hY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bq)+1260)), base.Ui32(int32(1))))
	hZ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bq)+1276)), uint32(hZ))
	m.StepsLeft = b - 1
	Fn7353(m, bq)
	a = m.M
	b = m.StepsLeft
Y:
	goto k
bM:
	if al != 2 {
		goto u
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bo = hG + 2
	goto bN
bO:
	dA = dz
	goto bP
cp:
	m.StepsLeft = b - 1
	hK = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		goto aM
	}
	goto cq
cr:
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(dB)
	hO = *(*int32)(unsafe.Add(a, uint32(e)+252))
	hP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hO)+2284)), base.Ui32(dB)))
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn10874(m, bp, dD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	kg = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f))) = kk
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+112)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = br
	h1 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = h1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+112)))
	*(*uint8)(unsafe.Add(a, uint32(f)+112)) = uint8(h2)
	h = f + 44
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	switch h3 {
	case 0:
		goto Z
	case 1:
		goto cu
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 2
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+44))
	*(*int64)(unsafe.Add(a, uint32(h))) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l2)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+60))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+68))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+76))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l2)+84))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+92))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)+100))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = kv
Z:
	h5 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if h6 != 2 {
		goto w
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if h7 != 1 {
		goto w
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	switch h8 {
	case 0, 7:
		goto cv
	default:
	}
w:
	bs = f
	goto bQ
cu:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = 1
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+44))
	*(*int64)(unsafe.Add(a, uint32(h))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l2)+60))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = kn
	h4 = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h4
	goto Z
cv:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)+340))
	ia = *(*int32)(unsafe.Add(a, uint32(l2)+336))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = h9 - ia
	goto w
bR:
	bt = dK
	goto bS
bT:
	in = *(*int32)(unsafe.Add(a, uint32(q)))
	bv = *(*int32)(unsafe.Add(a, uint32(in)+68))
	if bv != bu {
		goto aa
	}
	io = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+968))
	if ip&-2 == 2 {
		goto aa
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bv)+112))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(iq)+3668)) = uint8(dQ)
	am = *(*int32)(unsafe.Add(a, uint32(bv)+112))
	ir = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(am)+4020)), base.Ui32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(am)+944))
	if dR == 0 {
		goto ab
	}
	bw = *(*int32)(unsafe.Add(a, uint32(am)+940))
	dS = dR << 2
	bx = dS - 4
	dT = 28
	if bx&dT != dT {
		goto cw
	}
	dY = bw
cx:
	if uint32(bx) < 28 {
		goto ab
	}
	j = dY
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = *(*int32)(unsafe.Add(a, uint32(j)))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(it)+2316)) = uint8(w)
	iu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(iu)+2316)) = uint8(w)
	iv = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(iv)+2316)) = uint8(w)
	iw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(iw)+2316)) = uint8(w)
	ix = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(ix)+2316)) = uint8(w)
	iy = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(iy)+2316)) = uint8(w)
	iz = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(iz)+2316)) = uint8(w)
	iA = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(iA)+2316)) = uint8(w)
	dZ = j + 32
	if dZ != bw+dS {
		j = dZ
		goto cy
	}
ab:
	iB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(am)+4020)), base.Ui32(int32(1))))
	iC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+3196))))
	if iC == 99 {
		goto bU
	}
	goto c
aa:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	by = bw
	dU = 0 - (int32(uint32(bx)>>2)+1)&7
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = *(*int32)(unsafe.Add(a, uint32(by)))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(is)+2316)) = uint8(dV)
	dW = by + 4
	dX = dU + dV
	if dX != 0 {
		by = dW
		dU = dX
		goto cz
	}
	dY = dW
	goto cx
V:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	B = i2
	goto i
bV:
	*(*int32)(unsafe.Add(a, uint32(an)+108)) = 0
	goto bW
bX:
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+32))
	iN = *(*int32)(unsafe.Add(a, uint32(iK)+856))
	if iN == 5 {
		goto cA
	}
cB:
	iP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d1)+48)), base.Ui32(int32(120))))
	goto bY
cA:
	iO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d1)+56)), base.Ui32(int32(120))))
	goto cB
bZ:
	iV = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+68))
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX+172)))
	if iW != iY {
		goto l
	}
	goto b0
b1:
	d6 = l0 + 232
	m.StepsLeft = b - 1
	Fn2462(m, c, d6, S)
	a = m.M
	b = m.StepsLeft
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	kw = *(*int64)(unsafe.Add(a, uint32(i6)+4048))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = kw
	d7 = c + 36
	m.StepsLeft = b - 1
	Fn2463(m, d6, S, d7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i7 = Fn2464(m, l0+264, c, S, S, d7)
	a = m.M
	b = m.StepsLeft
	if i7 == 0 {
		goto p
	}
	goto b2
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 25395712
	m.StepsLeft = b - 1
	jc = Fn2465(m, l1, c)
	a = m.M
	b = m.StepsLeft
	if jc == 0 {
		goto L
	}
	goto r
b4:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if jb != 0 {
		goto r
	}
	goto q
b5:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+24)))
	if ja&2 == 0 {
		goto q
	}
	goto r
b3:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+32)))
	if i9&64 == 0 {
		goto q
	}
	goto r
b6:
	d8 = 1
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	m.StepsLeft = b - 1
	je = Fn2466(m, k, d8<<(uint(32-jd)%32), d8)
	a = m.M
	b = m.StepsLeft
	if je == 2 {
		goto p
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	ea = 32 - d9
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bD = int32(uint32(g) >> (uint(d9) % 32))
	eb = 2
	bE = bC + bD<<(uint(eb)%32)
	ec = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(ec) < uint32(eb) {
		goto cC
	}
	ee = -1
	ef = bD
	bF = 1
	eg = ec
	eh = bE
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(eh))) = eg | bG
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bH = (ef + bF) & int32(int64(ee<<(uint(ea)%32))^int64(ee))
	bI = ei + bH<<2
	ej = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(bG) < uint32(ej) {
		ef = bH
		bF = bF + bG
		eg = ej
		eh = bI
		goto cD
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	r = ei + int32(1)<<(uint(32-jf)%32)<<2 + bH<<3
	I = bI
	J = g
	goto m
cC:
	if bC != 0 {
		goto cE
	}
	ed = 0
cF:
	r = bC + ed<<2 + bD<<3
	I = bE
	J = g
	goto m
cE:
	ed = int32(1) << (uint(ea) % 32)
	goto cF
b7:
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	ek = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = jh - ek
	r = O
	I = P
	J = g | ek
	goto m
b8:
	bJ = en
	goto b9
ca:
	ep = eo << (uint(em) % 32)
	goto cb
cc:
	if bK != 0 {
		goto cG
	}
	eu = 0
cH:
	r = bK + eu<<2 + bL<<3
	I = bM
	J = g
	goto m
cG:
	eu = int32(1) << (uint(er) % 32)
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	jo = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bS = jo
	eD = eC << 2
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(eB-jp) <= 1048575 {
		goto f
	}
	eE = 4
	eF = eD - eE
	if eF != 0 {
		bS = bS + eE
		eD = eF
		goto cJ
	}
	goto cf
cg:
	jq = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	bT = jq
	eH = eG << 2
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(eB-jr) <= 1048575 {
		goto f
	}
	eI = 4
	eJ = eH - eI
	if eJ != 0 {
		bT = bT + eI
		eH = eJ
		goto cK
	}
	goto ch
ci:
	m.StepsLeft = b - 1
	jt = Fn1535(m, L, K+156)
	a = m.M
	b = m.StepsLeft
	if jt == 0 {
		goto cI
	}
	goto cj
aO:
	jI = m.G0
	aq = jI - 16
	m.G0 = aq
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if jJ == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eM = -2
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	eN = bU * -480352335
	if uint32(eN) <= 1 {
		goto cL
	}
	ar = eN & eM
cM:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	bV = int32(uint32(ar) >> (uint(eO) % 32))
	eP = U + bV<<2
	bW = *(*int32)(unsafe.Add(a, uint32(eP)))
	if bW == 0 {
		goto d
	}
	eQ = 32 - eO
	if U != 0 {
		goto cN
	}
	eR = 0
cO:
	eS = U + eR<<2
	if ar == bW&-2 {
		goto cP
	}
cQ:
	eU = -1
	eV = int32(int64(eU<<(uint(eQ)%32)) ^ int64(eU))
	eW = eV & (bV + 1)
	eX = U + eW<<2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if eY == 0 {
		goto d
	}
	bX = 2
	bY = eW
	bZ = eY
	eZ = eX
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == bZ&-2 {
		goto cS
	}
cT:
	e1 = (bX + bY) & eV
	e2 = U + e1<<2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if e3 != 0 {
		bX = bX + 1
		bY = e1
		bZ = e3
		eZ = e2
		goto cR
	}
d:
	m.G0 = aq + 16
	goto aP
cL:
	ar = eM
	goto cM
cN:
	eR = int32(1) << (uint(eQ) % 32)
	goto cO
ac:
	if uint32(e4) < 2 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = base.I64_extend_i32_u(e6) | base.I64_extend_i32_u(e5)<<32
	m.StepsLeft = b - 1
	Fn2526(m, k, aq+8)
	a = m.M
	b = m.StepsLeft
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	jN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if jN != 0 {
		goto cU
	}
	as = 0
cV:
	if uint32(as) < 5 {
		goto d
	}
	jO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(int32(uint32(as)>>2)) < uint32(jO) {
		goto d
	}
	m.StepsLeft = b - 1
	jP = Fn2466(m, k, int32(uint32(as)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto d
cP:
	eT = eS + bV<<3
	jK = *(*int32)(unsafe.Add(a, uint32(eT)))
	if jK == bU {
		e4 = bW
		e5 = eP
		e6 = eT
		goto ac
	}
	goto cQ
cS:
	e0 = eS + bY<<3
	jL = *(*int32)(unsafe.Add(a, uint32(e0)))
	if jL == bU {
		e4 = bZ
		e5 = eZ
		e6 = e0
		goto ac
	}
	goto cT
cU:
	as = int32(1) << (uint(32-jM) % 32)
	goto cV
aQ:
	kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fx))))
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(kx)
	x = l0 + 264
	jQ = m.G0
	at = jQ - 16
	m.G0 = at
	jR = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if jR == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e7 = -2
	b0 = *(*int32)(unsafe.Add(a, uint32(c+80)))
	e8 = b0 * -480352335
	if uint32(e8) <= 1 {
		goto cW
	}
	au = e8 & e7
cX:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	b1 = int32(uint32(au) >> (uint(e9) % 32))
	fa = V + b1<<2
	b2 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if b2 == 0 {
		goto e
	}
	fb = 32 - e9
	if V != 0 {
		goto cY
	}
	fc = 0
cZ:
	fd = V + fc<<2
	if au == b2&-2 {
		goto c0
	}
c1:
	ff = -1
	fg = int32(int64(ff<<(uint(fb)%32)) ^ int64(ff))
	fh = fg & (b1 + 1)
	fi = V + fh<<2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if fj == 0 {
		goto e
	}
	b3 = 2
	b4 = fh
	b5 = fj
	fk = fi
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == b5&-2 {
		goto c3
	}
c4:
	fm = (b3 + b4) & fg
	fn = V + fm<<2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fo != 0 {
		b3 = b3 + 1
		b4 = fm
		b5 = fo
		fk = fn
		goto c2
	}
e:
	m.G0 = at + 16
	goto aR
cW:
	au = e7
	goto cX
cY:
	fc = int32(1) << (uint(fb) % 32)
	goto cZ
ad:
	if uint32(fp) < 2 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(fr) | base.I64_extend_i32_u(fq)<<32
	m.StepsLeft = b - 1
	Fn2560(m, x, at+8)
	a = m.M
	b = m.StepsLeft
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	jV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if jV != 0 {
		goto c5
	}
	av = 0
c6:
	if uint32(av) < 5 {
		goto e
	}
	jW = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(int32(uint32(av)>>2)) < uint32(jW) {
		goto e
	}
	m.StepsLeft = b - 1
	jX = Fn2497(m, x, int32(uint32(av)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto e
c0:
	fe = fd + b1<<3
	jS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if jS == b0 {
		fp = b2
		fq = fa
		fr = fe
		goto ad
	}
	goto c1
c3:
	fl = fd + b4<<3
	jT = *(*int32)(unsafe.Add(a, uint32(fl)))
	if jT == b0 {
		fp = b5
		fq = fk
		fr = fl
		goto ad
	}
	goto c4
c5:
	av = int32(1) << (uint(32-jU) % 32)
	goto c6
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, dT, e, bn, dU, bo, dV, bp, t, bq, dW, dX, dY, br, bs, j int32
	var dZ, P, bt, d0, o, Q, d1, bu, d2, d3, d4, d5, d6, bv, d7, bw int32
	var bx, by, d8, d9, bz, ea, bA, bB, ap, aq, eb, q, ec, bC, ar, bD int32
	var bE, bF, as, ed, ee, bG, ef, eg, bH, eh, ei, ej, ek, bI, at, el int32
	var em, en, bJ, bK, bL, bM, bN, bO, eo, bP, ep, au, av, bQ, bR, A int32
	var aw, eq, er, ax, R, bS, es, S, bT, T, bU, U, ay, bV, et, eu int32
	var az, ev, bW, ew, ex, bX, bY, ey, V, bZ, ez, b0, eA, b1, b2, eB int32
	var eC, W, b3, eD, eE, eF, eG, d, B, b, h, X, b4, aA, aB, C int32
	var aC, aD, b5, b6, b7, b8, Y, b9, H, eH, eI, eJ, eK, eL, eM, eN int32
	var aE, eO, n, aF, ca, u, aG, eP, l, eQ, cb, eR, cc, cd, ce, Z int32
	var cf, cg, ch, I, ci, cj, aH, ck, cl, eS, eT, eU, cm, cn, eV, co int32
	var cp, cq, cr, aI, cs, ct, aJ, aK, cu, cv, cw, aL, cx, cy, eW, eX int32
	var eY, cz, cA, aa, eZ, cB, cC, v, e0, aM, ab, cD, cE, cF, aN, e1 int32
	var e2, ac, e3, e4, e5, e6, cG, aO, e7, cH, e8, e9, fa, fb, fc, fd int32
	var cI, fe, ff, fg, fh, fi, D, cJ, J, cK, cL, cM, aP, cN, cO, cP int32
	var ad, ae, fj, fk, cQ, fl, fm, cR, cS, fn, cT, K, af, fo, aQ, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, i, ag, w, cU, aR, E, cV, fy int32
	var fz, cW, aS, aT, aU, cX, fA, fB, fC, fD, fE, fF, fG, cY, fH, cZ int32
	var fI, c0, c1, fJ, fK, fL, L, fM, fN, aV, fO, fP, fQ, fR, aW, fS int32
	var fT, c2, c3, fU, fV, fW, c4, c5, c6, fX, fY, fZ, f0, f1, c7, f2 int32
	var f3, f4, f5, f6, f7, aX, f8, f9, ga, gb, gc, c8, c9, gd, ge, gf int32
	var aY, F, gg, gh, aZ, gi, gj, gk, gl, a0, gm, gn, da, db, gp, gq int32
	var gr, dc, dd, de, gs, gt, gu, gv, gw, a1, gx, ah, gy, k, gz, df int32
	var dg, gA, gB, dh, gC, di, gD, gE, gF, gG, gH, gI, gJ, gK, ai, gL int32
	var a2, aj, ak, dj, gM, f, a3, gN, dk, a4, gO, gP, dl, dm, gQ, dn int32
	var gR, gS, gT, gU, gV, a5, do, gW, dp, gX, gY, al, gZ, g0, g1, g2 int32
	var am, g3, g4, g5, g6, dq, g7, g8, g9, ha, hb, hc, dr, an, a6, hd int32
	var ds, he, hf, hg, dt, hh, hi, hj, g, a7, r, a8, ao, a9, x, hk int32
	var hl, hm, hn, du, ho, dv, ba, hp, hq, hr, bb, hs, bc, dw, bd, ht int32
	var be, dx, hu, hv, hw, hx, hy, hz, dy, dz, s, y, z, hA, hB, p int32
	var G, N, hC, hD, dA, bf, bg int32
	var dB, hE, hF, dC, hG, hH, hI, hJ, hK, dD, dE, hL, hM, bh, bi, hN int64
	var dF, bj, dG, hO, hP, hQ, hR, dH, dI, hS, bk, dJ, dK, dL, hT, dM int64
	var dN, dO, hU, hV, bl, dP, dQ, dR, hW, dS, bm, hX, hY, hZ, h0 int64
	_, _, _ = el, hm, hz
	O = 0
	dT = m.G0
	e = dT - 400
	m.G0 = e
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dU = *(*int32)(unsafe.Add(a, uint32(bn)+832))
	bo = 17
	if dU&bo != bo {
		bf = e
		bg = O
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 32 | 4
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 8
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dV
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0 | 1
	t = e + 72
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
	bq = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bq
	dW = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	br = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+824))
	if bs == bp {
		p = e
		G = O
		N = t
		goto g
	}
	j = e + 48
	dZ = *(*int32)(unsafe.Add(a, uint32(br)+820))
	P = dZ
	bt = bs << 3
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	o = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	if o == 0 {
		goto a
	}
	Q = o & -1048576
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if d1 != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+8))))
	if d2 != 0 {
		goto G
	}
	bv = Q - -64
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv+int32(uint32(o)>>6)&16380-256)))))
	bw = int32(uint32(o) >> 3)
	if int32(uint32(d7)>>(uint(bw)%32))&1 != 0 {
		goto a
	}
	bx = 1
	by = bw&131071 + bx
	d8 = 0
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv+int32(uint32(by)>>3)&32764-256)))))
	if int32(uint32(d9)>>(uint(by)%32))&bx == d8 {
		goto a
	}
	bz = 7
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(ea<<2)+uint32(_consts[2])))
	if uint32(bz) <= uint32(bA) {
		goto H
	}
	bB = bA
I:
	ap = o | bB
	aq = 0
	eb = m.G0
	q = eb - 16
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(aq)
	ec = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ec+172)))
	if bC != 0 {
		goto J
	}
	bF = aq
K:
	as = ap & -1048576
	ed = *(*int32)(unsafe.Add(a, uint32(as)))
	if ed == 0 {
		goto L
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ap&-8-8)))
	bG = ee & -4
M:
	ef = *(*int32)(unsafe.Add(a, uint32(bG)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	if eg != 1 {
		goto N
	}
	bI = bF
O:
	if bI == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if at == 0 {
		goto v
	}
	el = 8
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)+8))))
	en = em - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(at)+8)), uint32(en))
v:
	m.G0 = q + 16
a:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if bK != bL {
		goto P
	}
	bM = 0
Q:
	if bM != 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	dB = *(*int64)(unsafe.Add(a, uint32(bN+112)))
	if base.B2i32(dB&-4294967296 == -523986010112)|base.B2i32(dB&4294967295 == 0) != 0 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if bO == eo {
		goto R
	}
	bW = bO
S:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(ew+bW<<3))) = base.I64_extend_i32_u(bN) | -498216206336
	ex = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ex + 1
w:
	bX = 8
	bY = bt - bX
	if bY != 0 {
		P = P + bX
		bt = bY
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ey == 0 {
		p = e
		G = O
		N = t
		goto g
	}
	V = 0
	m.StepsLeft = c - 1
	bZ = Fn6750(m, l0, V, V)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(bZ == V)|base.B2i32(4294967291 < uint32(l2-5)) == V {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -523986010112
	b0 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b0
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eA
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = l0
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	eB = *(*int32)(unsafe.Add(a, uint32(b2)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+32))
	m.StepsLeft = c - 1
	W = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, b2, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = W
	if W != 0 {
		goto V
	}
	dy = e
	dz = t
W:
	s = dy
	y = 2
	z = dz
b:
	hA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	p = s
	G = y
	N = z
g:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 8637672
	hC = *(*int32)(unsafe.Add(a, uint32(p)+36))
	hD = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hD
	dA = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if dA == N {
		bf = p
		bg = G
		goto u
	}
	m.StepsLeft = c - 1
	Fn1062(m, dA)
	a = m.M
	c = m.StepsLeft
	bf = p
	bg = G
u:
	m.G0 = bf + 400
	m.StepsLeft = c
	return bg
G:
	d3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(d3)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5<<2)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	Fn3508(m, d4, o, d6)
	a = m.M
	c = m.StepsLeft
	goto a
H:
	bB = bz
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	if ar != 0 {
		goto X
	}
Y:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(bE)
	bF = bE
	goto K
X:
	bD = 0
	m.StepsLeft = c - 1
	Fn1154(m, ar, 8495374, bD, q+8, 31, bD)
	a = m.M
	c = m.StepsLeft
	goto Y
Z:
	bJ = 0
	m.StepsLeft = c - 1
	Fn10874(m, bJ, bJ)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bG = as + 32
	goto M
N:
	bH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bH)+3444))
	if eh == 0 {
		goto Z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bH)+3440))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.StepsLeft = c - 1
	Fn3524(m, ej, ap)
	a = m.M
	c = m.StepsLeft
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	bI = ek
	goto O
P:
	bM = bK
	goto Q
R:
	bP = e + 72
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ep == bP {
		ax = 16
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if au == 0 {
		goto ab
	}
	if 134217727 < uint32(au) {
		A = 0
		goto x
	}
	av = 1
	bQ = au << (uint(av) % 32)
	bR = bQ << 3
	A = base.B2i32(7 < uint32(av<<(uint(0-base.I32_clz(bR-av))%32)-bR)) | bQ
x:
	if A == 0 {
		goto ac
	}
	er = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if er != bP {
		goto ad
	}
	ax = A
aa:
	m.StepsLeft = c - 1
	R = Fn163(m, j, ax)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto ae
	}
af:
	az = base.B2i32(R != 0)
y:
	if az == 0 {
		goto ag
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bW = ev
	goto S
ad:
	m.StepsLeft = c - 1
	T = Fn163(m, j, A)
	a = m.M
	c = m.StepsLeft
	if T != 0 {
		goto ah
	}
ai:
	az = base.B2i32(T != 0)
	goto y
ab:
	A = 1
	goto x
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if aw&1 != 0 {
		goto aj
	}
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+74)) = uint8(eq)
ak:
	az = 0
	goto y
aj:
	m.StepsLeft = c - 1
	Fn6732(m, aw&-2)
	a = m.M
	c = m.StepsLeft
	goto ak
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = 0
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = S + bS
	if !(uint32(bT) < uint32(bS+es<<3)) {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = ax
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
		goto af
	}
	hE = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(S+R))) = hE
	S = S + 8
	goto al
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = 0
	ay = bU
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = U + bU
	et = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if !(uint32(bV) < uint32(ay+et<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, ay)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
		goto ai
	}
	hF = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(U+T))) = hF
	eu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = U + 8
	ay = eu
	goto am
ag:
	p = e
	G = 2
	N = t
	goto g
T:
	ez = *(*int32)(unsafe.Add(a, uint32(bZ)+40))
	if ez&8 != 0 {
		p = e
		G = O
		N = t
		goto g
	}
	goto U
V:
	b3 = e + 24
	eD = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if eD != 0 {
		goto an
	}
	g = l0
	a7 = l1
	r = e
	a8 = b1
	ao = W
	a9 = b3
	x = t
ao:
	hk = *(*int32)(unsafe.Add(a, uint32(ao)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.StepsLeft = c - 1
	hm = m.T0[hl].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
	if a8 != 3 {
		goto i
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	if hn&1 == 0 {
		goto i
	}
	hZ = int64(*(*uint32)(unsafe.Add(a, uint32(r)+28)))
	if hZ<<32 == -498216206336 {
		goto i
	}
	du = 0
	ho = m.G0
	dv = 16
	ba = ho - dv
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = du
	m.StepsLeft = c - 1
	Fn6549(m, g, 8480522, 1, du)
	a = m.M
	c = m.StepsLeft
	m.G0 = ba + dv
	s = r
	y = 2
	z = x
	goto b
z:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(X)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	m.StepsLeft = c - 1
	hz = m.T0[hy].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, X)
	a = m.M
	c = m.StepsLeft
	dy = b
	dz = b9
	goto W
an:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	d = l0
	B = l1
	b = e
	h = b0
	X = W
	b4 = b3
	aA = l0 + 12
	aB = l0 + 152
	C = e + 200
	aC = e + 312
	aD = eG
	b5 = bq
	b6 = e + 212
	b7 = e + 240
	b8 = e + 392
	Y = e + 360
	b9 = t
	H = eE + 72
	eH = eF + 172
	eI = l2<<2 + 25395948
	eJ = e + 184
	eK = e + 280
	eL = e + 344
	eM = base.B2i32(4 < uint32(l2))
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	dC = *(*int64)(unsafe.Add(a, uint32(eN+72)))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eO
	n = base.I32_wrap_i64(dC)
	if dC&-4294967296 != -523986010112 {
		goto aq
	}
	aF = aE
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	ca = 16
	u = n + ca
	aG = 0
	eP = m.G0
	l = eP - ca
	m.G0 = l
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if eQ == aG {
		aM = aG
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if cb != 0 {
		goto as
	}
	Z = -2
at:
	cf = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	ch = int32(uint32(Z) >> (uint(cg) % 32))
	I = cf + ch<<2
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if ci == 0 {
		v = I
		goto c
	}
	if ci&-2 != Z {
		goto j
	}
	if cf != 0 {
		goto au
	}
	cj = 0
av:
	aH = *(*int32)(unsafe.Add(a, uint32(I+cj<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if aH == ck {
		v = I
		goto c
	}
	cl = 0
	if base.B2i32(aH == cl)|base.B2i32(ck == cl) != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	eS = Fn1424(m, aH, l)
	a = m.M
	c = m.StepsLeft
	if eS == 0 {
		goto j
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l)))
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = c - 1
	eU = Fn1423(m, eT, l+8)
	a = m.M
	c = m.StepsLeft
	if eU == 0 {
		goto aw
	}
	hI = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if hH == hI {
		v = I
		goto c
	}
j:
	cm = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cn = -1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	co = 32 - eV
	cp = int32(int64(cn<<(uint(co)%32)) ^ int64(cn))
	cq = cp & (ch + 1)
	cr = cq << 2
	aI = cm + cr
	cs = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cs == 0 {
		v = aI
		goto c
	}
	ct = 2
	aJ = ct
	aK = aI
	cu = cs
	cv = cm + int32(1)<<(uint(co)%32)<<(uint(ct)%32) + cr
	cw = cq
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cu&-2 != Z {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(H)))
	if aL == cx {
		v = aK
		goto c
	}
	cy = 0
	if base.B2i32(aL == cy)|base.B2i32(cx == cy) != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	eW = Fn1424(m, aL, l)
	a = m.M
	c = m.StepsLeft
	if eW == 0 {
		goto k
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l)))
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = c - 1
	eY = Fn1423(m, eX, l+8)
	a = m.M
	c = m.StepsLeft
	if eY == 0 {
		goto ay
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if hJ == hK {
		v = aK
		goto c
	}
k:
	cz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cA = (aJ + cw) & cp
	aa = cz + cA<<2
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if cz != 0 {
		goto az
	}
	cB = 0
aA:
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cC != 0 {
		aJ = aJ + 1
		aK = aa
		cu = cC
		cv = aa + cB<<2
		cw = cA
		goto ax
	}
	v = aa
c:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = base.B2i32(1 < uint32(e0))
A:
	m.G0 = l + 16
	if aM == 0 {
		goto h
	}
	ab = n + 12
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	dD = *(*int64)(unsafe.Add(a, uint32(cD+112)))
	if base.B2i32(dD&-4294967296 == -523986010112)|base.B2i32(dD&4294967295 == 0) != 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+1364))
	cF = 0
	if base.B2i32(cE == cF)|base.B2i32(aF == cE) == cF {
		goto aB
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+88))
	e1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ac = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)+792))
	*(*int32)(unsafe.Add(a, uint32(ac)+792)) = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ac
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aA
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e6
	dE = *(*int64)(unsafe.Add(a, uint32(e5+112)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 372
	cG = 0
	if dE&-4294967296 != -523986010112 {
		goto aC
	}
	aO = cG
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_extend_i32_u(aO) | -498216206336
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cH = b + 352
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(B)))
	hL = *(*int64)(unsafe.Add(a, uint32(e8-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hL
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cH
	m.StepsLeft = c - 1
	e9 = Fn2488(m, n, d, eL)
	a = m.M
	c = m.StepsLeft
	if e9 != 0 {
		goto aE
	}
	dq = cG
aF:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(b)+372))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	if dq != 0 {
		an = 1
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if base.B2i32(dr < 2)|base.B2i32(dr == 3) != 0 {
		an = 0
		goto B
	}
	m.StepsLeft = c - 1
	Fn2480(m, d)
	a = m.M
	c = m.StepsLeft
	an = 1
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aN
	if aN != 0 {
		goto aG
	}
	ds = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ds
	if a6 != 0 {
		goto aI
	}
	m.StepsLeft = c - 1
	Fn1990(m, b+168)
	a = m.M
	c = m.StepsLeft
	if an == 0 {
		goto z
	}
h:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	dt = aD + 8
	hh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dt != hh+hi<<3 {
		aD = dt
		goto ap
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = d
	a7 = B
	r = b
	a8 = hj
	ao = X
	a9 = b4
	x = b9
	goto ao
aq:
	aF = n
	goto ar
ay:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = c - 1
	eR = Fn1424(m, cb, l+8)
	a = m.M
	c = m.StepsLeft
	if eR == 0 {
		aM = aG
		goto A
	}
	cc = -2
	hG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	cd = base.I32_wrap_i64(hG) * -1640531527
	if uint32(cd) <= 1 {
		goto aJ
	}
	ce = cd & cc
aK:
	Z = ce
	goto at
aJ:
	ce = cc
	goto aK
au:
	cj = int32(1) << (uint(32-cg) % 32)
	goto av
az:
	cB = int32(1) << (uint(32-eZ) % 32)
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn1990(m, b+168)
	a = m.M
	c = m.StepsLeft
	goto h
aC:
	aO = base.I32_wrap_i64(dE)
	goto aD
aE:
	if eM == 0 {
		goto aL
	}
	bh = -489626271744
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fd
	cI = b + 304
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -523986010112
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(n)+78)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 320
	if fe == 1 {
		goto aN
	}
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 384
	if dM == 0 {
		goto aO
	}
	dN = dM | -498216206336
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b + 304
	gf = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b6
	dO = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b5
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	hU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gf
	F = b + 192
	gg = *(*int32)(unsafe.Add(a, uint32(F)))
	hV = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(gg-16))) = hV
	gh = *(*int32)(unsafe.Add(a, uint32(F)))
	bl = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(gh-8))) = bl
	if bl&-4294967296 != -498216206336 {
		goto l
	}
	aZ = base.I32_wrap_i64(bl)
	gi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+6)))
	if gl&2 == 0 {
		goto l
	}
	dP = *(*int64)(unsafe.Add(a, uint32(Y)))
	if dP&-4294967296 != -498216206336 {
		goto d
	}
	a0 = base.I32_wrap_i64(dP)
	gm = *(*int32)(unsafe.Add(a, uint32(a0)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	da = *(*int32)(unsafe.Add(a, uint32(gn)))
	if base.B2i32(da != 25515568)&base.B2i32(da != 25515592) != 0 {
		goto d
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(a0+16)))
	if dQ&96 != 0 {
		goto d
	}
	db = base.I32_wrap_i64(dQ)
	if db&128|base.B2i32(db&7 == 6) != 0 {
		goto d
	}
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(a0+32))))
	if dR == 0 {
		goto d
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dR))+8)))
	if gp&14 == 0 {
		goto l
	}
d:
	gq = *(*int32)(unsafe.Add(a, uint32(F)))
	gr = *(*int32)(unsafe.Add(a, uint32(aZ+56)))
	dc = *(*int32)(unsafe.Add(a, uint32(gr)+840))
	if dc != 0 {
		goto aQ
	}
	dd = aZ
aR:
	*(*int64)(unsafe.Add(a, uint32(gq-8))) = base.I64_extend_i32_u(dd) | -498216206336
l:
	m.StepsLeft = c - 1
	de = Fn5155(m, d, F, 0, aY)
	a = m.M
	c = m.StepsLeft
	if de != 0 {
		goto aS
	}
aT:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+212))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(b)+384))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -523986010112
	gx = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gx
	if de == a1 {
		a2 = a1
		aj = aY
		goto C
	}
aU:
	ah = b + 384
	gy = m.G0
	k = gy - 16
	m.G0 = k
	dS = *(*int64)(unsafe.Add(a, uint32(aC)))
	bm = dS & -4294967296
	if bm != -532575944704 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = -523986010112
	ai = 1
m:
	m.G0 = k + 16
	gL = *(*int32)(unsafe.Add(a, uint32(b)+384))
	a2 = ai
	aj = gL
C:
	ak = 0
	dj = b + 12
	gM = m.G0
	f = gM - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aj
	a3 = d + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a3
	hX = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hX
	gN = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dk = f + 24
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dk
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = gN
	a4 = f + 32
	if a2 != 0 {
		goto aW
	}
	dl = dk
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f + 8
	dm = f + 16
	m.StepsLeft = c - 1
	gQ = Fn2500(m, n, d, dm)
	a = m.M
	c = m.StepsLeft
	if gQ == 0 {
		goto n
	}
	dn = f + 44
	m.StepsLeft = c - 1
	gR = Fn2478(m, d, dm, dn, a4)
	a = m.M
	c = m.StepsLeft
	if gR == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	gS = Fn2499(m, n, d, ak, ak, dn, a4)
	a = m.M
	c = m.StepsLeft
	if gS == 0 {
		goto n
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(f)+44))
	a5 = gV
aY:
	do = 1
	if a5 == 0 {
		al = do
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if gW != 0 {
		goto aZ
	}
	hY = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b4))) = hY
	*(*int32)(unsafe.Add(a, uint32(dj))) = a5
	al = do
o:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	m.G0 = f + 48
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g2
	am = al
p:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6
	dq = am
	goto aF
aL:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+112))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[7])))
	fc = *(*int32)(unsafe.Add(a, uint32(eI)))
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(fb+fc))))
	bh = hM | -489626271744
	goto aM
aN:
	ff = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = *(*int64)(unsafe.Add(a, uint32(ff-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cI
	if bi&-4294967296 != -506806140928 {
		goto D
	}
	switch base.I32_wrap_i64(bi) {
	case 0, 10:
		goto D
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -506806140919
D:
	m.StepsLeft = c - 1
	fg = Fn2488(m, n, d, b8)
	a = m.M
	c = m.StepsLeft
	if fg == 0 {
		goto a0
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cJ = 0
	m.StepsLeft = c - 1
	J = Fn1181(m, d, D, cJ, cJ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = J
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 292
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cK
	if J != 0 {
		goto a1
	}
	c8 = cK
	c9 = aA
a2:
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8
	gd = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	am = 0
	goto p
a0:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	am = 0
	goto p
a1:
	cL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(cL-12)))
	if uint32(cM) < uint32(D) {
		goto a3
	}
	if D == 0 {
		cZ = J
		goto a4
	}
a5:
	cP = 0
	ad = cP
	ae = cP
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	fk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(fk) <= uint32(ad) {
		goto a7
	}
	cQ = fj + ae
a8:
	hN = *(*int64)(unsafe.Add(a, uint32(cQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	fl = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fl
	m.StepsLeft = c - 1
	fm = Fn2488(m, n, d, C)
	a = m.M
	c = m.StepsLeft
	if fm == 0 {
		goto a9
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(cS-16)))
	cT = ae + cS
	dF = *(*int64)(unsafe.Add(a, uint32(cT)))
	if uint64(dF) < 18446743571198377984 {
		goto e
	}
	K = base.I32_wrap_i64(dF)
	af = K & -1048576
	fo = *(*int32)(unsafe.Add(a, uint32(af)))
	if fo != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(af)+32))
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if fp == 0 {
		goto e
	}
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(fq)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto e
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if fr == 1 {
		goto ba
	}
bb:
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw<<2)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	Fn3508(m, fv, K, fx)
	a = m.M
	c = m.StepsLeft
e:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(cT))) = bj
	if uint64(bj) < 18446743571198377984 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bj)&-1048576)))
	if i == 0 {
		goto q
	}
	ag = 1
	w = ad + int32(uint32(fn)>>21)
	cU = *(*int32)(unsafe.Add(a, uint32(i)+188))
	aR = cR | ag
	if cU != aR {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(w) < uint32(E) {
		goto bc
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i)+196))
	cW = fz + E
	if uint32(cW) < uint32(w) {
		goto r
	}
	aS = w + ag
	aT = cW
bd:
	if uint32(w) < uint32(E) {
		goto be
	}
	aU = E
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aU
	if uint32(aS) < uint32(aT) {
		goto bg
	}
	cX = aS
bh:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = cX - aU
q:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	cY = ad + 1
	if D != cY {
		ad = cY
		ae = ae + 8
		goto a6
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	cZ = fH
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h
	fI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_extend_i32_u(cZ) | -498216206336
	c0 = 0
	m.StepsLeft = c - 1
	c1 = Fn2488(m, n, d, eK)
	a = m.M
	c = m.StepsLeft
	if c1 != 0 {
		goto bi
	}
	c7 = c0
bj:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f7
	if c1 == 0 {
		am = c0
		goto p
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -523986010112
	f8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	if c7 != 0 {
		goto aU
	}
	a2 = aX
	aj = aX
	goto C
a9:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	c8 = gb
	c9 = gc
	goto a2
a3:
	aP = cL + cM<<3
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(aP))) = -506806140927
	cN = aP + 8
	cO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if cN != cO+D<<3 {
		aP = cN
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cO-12))) = D
	goto a5
a7:
	cQ = 8637704
	goto a8
ba:
	fs = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+68))
	fu = *(*int32)(unsafe.Add(a, uint32(eH)))
	if ft != fu {
		goto e
	}
	goto bb
r:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if fA != 1 {
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aR&-1048576)))
	if fB != 0 {
		goto s
	}
	if cU != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aR
	fD = *(*int32)(unsafe.Add(a, uint32(i)+172))
	fE = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(fD) < uint32(fE) {
		goto s
	}
	m.StepsLeft = c - 1
	Fn3388(m, i, 21)
	a = m.M
	c = m.StepsLeft
s:
	goto q
bc:
	cV = w + ag
	if uint32(cV) < uint32(E) {
		goto r
	}
	fy = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aS = cV
	aT = fy + E
	goto bd
be:
	aU = w
	goto bf
bg:
	cX = aT
	goto bh
bn:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = c - 1
	fC = Fn1126(m, i+160, i+188)
	a = m.M
	c = m.StepsLeft
	if fC == 0 {
		goto bn
	}
	goto bm
bi:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b6
	dG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25358380
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b5
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(fK)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7
	hO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fJ
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	fL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fL
	if dH == 0 {
		goto bo
	}
	dI = dH | -498216206336
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dI
	L = b + 192
	fM = *(*int32)(unsafe.Add(a, uint32(L)))
	hS = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(fM-16))) = hS
	fN = *(*int32)(unsafe.Add(a, uint32(L)))
	bk = *(*int64)(unsafe.Add(a, uint32(eJ)))
	*(*int64)(unsafe.Add(a, uint32(fN-8))) = bk
	if bk&-4294967296 != -498216206336 {
		goto t
	}
	aV = base.I32_wrap_i64(bk)
	fO = *(*int32)(unsafe.Add(a, uint32(aV)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+6)))
	if fR&2 == 0 {
		goto t
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(Y)))
	if dJ&-4294967296 != -498216206336 {
		goto f
	}
	aW = base.I32_wrap_i64(dJ)
	fS = *(*int32)(unsafe.Add(a, uint32(aW)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	c2 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if base.B2i32(c2 != 25515568)&base.B2i32(c2 != 25515592) != 0 {
		goto f
	}
	dK = *(*int64)(unsafe.Add(a, uint32(aW+16)))
	if dK&96 != 0 {
		goto f
	}
	c3 = base.I32_wrap_i64(dK)
	if c3&128|base.B2i32(c3&7 == 6) != 0 {
		goto f
	}
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(aW+32))))
	if dL == 0 {
		goto f
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dL))+8)))
	if fU&14 == 0 {
		goto t
	}
f:
	fV = *(*int32)(unsafe.Add(a, uint32(L)))
	fW = *(*int32)(unsafe.Add(a, uint32(aV+56)))
	c4 = *(*int32)(unsafe.Add(a, uint32(fW)+840))
	if c4 != 0 {
		goto bq
	}
	c5 = aV
br:
	*(*int64)(unsafe.Add(a, uint32(fV-8))) = base.I64_extend_i32_u(c5) | -498216206336
t:
	m.StepsLeft = c - 1
	c6 = Fn5155(m, d, L, 0, 0)
	a = m.M
	c = m.StepsLeft
	if c6 != 0 {
		goto bs
	}
bt:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25358380
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	c7 = c6
	goto bj
bo:
	dI = -532575944704
	goto bp
bq:
	c5 = c4
	goto br
bs:
	fX = *(*int32)(unsafe.Add(a, uint32(L)))
	hT = *(*int64)(unsafe.Add(a, uint32(fX-16)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = hT
	goto bt
aO:
	dN = -532575944704
	goto aP
aQ:
	dd = dc
	goto aR
aS:
	gs = *(*int32)(unsafe.Add(a, uint32(F)))
	hW = *(*int64)(unsafe.Add(a, uint32(gs-16)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = hW
	goto aT
bu:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	if bm == -498216206336 {
		goto bv
	}
bw:
	m.StepsLeft = c - 1
	Fn1069(m, d, 488, 0)
	a = m.M
	c = m.StepsLeft
E:
	ai = 0
	goto m
aV:
	if bm != -523986010112 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = -523986010112
	ai = 1
	goto m
bx:
	gJ = *(*int32)(unsafe.Add(a, uint32(k)))
	gK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	goto E
bv:
	gz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(dS)
	df = 12
	*(*int32)(unsafe.Add(a, uint32(k))) = d + df
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = gz
	dg = k + 8
	gA = *(*int32)(unsafe.Add(a, uint32(d)+112))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[7])))
	dh = k + df
	m.StepsLeft = c - 1
	gC = Fn2498(m, d, dg, gB+1584, 3, ah, C, dh)
	a = m.M
	c = m.StepsLeft
	if gC == 0 {
		goto bx
	}
	di = 1
	gD = *(*int32)(unsafe.Add(a, uint32(d)+112))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	gF = Fn2498(m, d, dg, gE+1780, di, ah, C, dh)
	a = m.M
	c = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(k)))
	gH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	if gF == 0 {
		goto E
	}
	gI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if gI == 1 {
		ai = di
		goto m
	}
	goto bw
n:
	gX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gY
	al = 0
	goto o
aW:
	m.StepsLeft = c - 1
	gO = Fn2499(m, n, d, ak, ak, f+44, a4)
	a = m.M
	c = m.StepsLeft
	if gO != 0 {
		a5 = aj
		goto aY
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a3)))
	dl = gP
	goto aX
aZ:
	dp = 0
	m.StepsLeft = c - 1
	Fn1069(m, d, 489, dp)
	a = m.M
	c = m.StepsLeft
	al = dp
	goto o
aG:
	hd = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ds = hd
	goto aH
aI:
	he = *(*int32)(unsafe.Add(a, uint32(a6)+792))
	*(*int32)(unsafe.Add(a, uint32(a6)+792)) = he - 1
	m.StepsLeft = c - 1
	Fn1990(m, b+168)
	a = m.M
	c = m.StepsLeft
	if an != 0 {
		goto h
	}
	goto z
i:
	hp = *(*int32)(unsafe.Add(a, uint32(g)+88))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.StepsLeft = c - 1
	hr = Fn1079(m, hq, g, a9)
	a = m.M
	c = m.StepsLeft
	if hr == 0 {
		s = r
		y = 2
		z = x
		goto b
	}
	switch a8 - 1 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
	default:
		s = r
		y = 0
		z = x
		goto b
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a7)))
	h0 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(hu-16))) = h0
	s = r
	y = 1
	z = x
	goto b
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+1100)) = 0
	bb = g + 1104
	hs = *(*int32)(unsafe.Add(a, uint32(g)+1104))
	if bb == hs {
		goto bA
	}
bB:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	bd = g + 1128
	ht = *(*int32)(unsafe.Add(a, uint32(g)+1128))
	if bd == ht {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	s = r
	y = 2
	z = x
	goto b
by:
	m.StepsLeft = c - 1
	Fn6748(m, g, a9, 1)
	a = m.M
	c = m.StepsLeft
	s = r
	y = 2
	z = x
	goto b
bA:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	bc = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1104)) = bc + 3936
	dw = *(*int32)(unsafe.Add(a, uint32(bc)+3940))
	*(*int32)(unsafe.Add(a, uint32(g)+1108)) = dw
	*(*int32)(unsafe.Add(a, uint32(dw))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+3940)) = bb
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1128)) = be + 3816
	dx = *(*int32)(unsafe.Add(a, uint32(be)+3820))
	*(*int32)(unsafe.Add(a, uint32(g)+1132)) = dx
	*(*int32)(unsafe.Add(a, uint32(dx))) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+3820)) = bd
	goto bD
}
func Fn2488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var dj uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dk, d, ba, dl, bb, bc, dm, c, ag, h, dn, bd, do, dp, dq int32
	var dr, ah, ds, be, dt, ai, du, i, dv, dw, K, bf, dx, dy, k, aj int32
	var bg, bh, dz, j, bi, o, p, bj, bk, bl, dA, dB, bm, ak, dC, dD int32
	var dE, bn, bo, bp, bq, dF, br, dG, dH, dI, L, dJ, dK, dL, bs, bt int32
	var e, al, dM, dN, dO, bu, y, bv, bw, bx, dP, dQ, dR, by, bz, dS int32
	var v, dT, N, dU, dV, O, bA, am, dW, z, dX, P, dY, dZ, Q, an int32
	var ao, ap, d0, d1, aq, A, R, S, ar, d2, d3, d4, T, bB, U, bC int32
	var d5, bD, bE, bF, d6, d7, bG, d8, d9, l, bH, ea, eb, ec, ed, ee int32
	var as, bI, ef, eg, eh, at, ei, ej, au, bJ, bK, ek, bL, bM, B, V int32
	var el, av, em, en, eo, ep, eq, er, es, et, eu, ev, f, bN, W, ew int32
	var ex, bO, aw, bP, bQ, bR, ey, ez, eA, eB, eC, eD, bS, eE, eF, n int32
	var bT, eG, eH, eI, eJ, eK, ax, bU, eL, eM, eN, ay, eO, eP, eQ, q int32
	var az, eR, eS, eT, X, eU, eV, eW, r, bV, eX, eY, eZ, e0, e1, e2 int32
	var e3, aA, Y, e4, e5, aB, C, bW, e6, e7, e8, bX, e9, bY, fa, bZ int32
	var fb, fc, fd, t, b0, fe, b1, ff, fg, b2, fh, fi, b3, fj, aC, fk int32
	var fl, fm, fn, b4, fo, fp, fq, b5, D, b6, Z, b7, aD, b8, aE, b9 int32
	var ca, aF, fr, fs, ft, cb, aG, cc, aH, aI, cd, ce, cf, fu, w, aJ int32
	var aK, aL, aM, cg, ch, aN, fv, fw, ci, fx, s, aO, fy, aP, cj, fz int32
	var E, fA, ck, cl, fB, aQ, cm, cn, co, fC, cp, cq, aR, aS, cr, aT int32
	var cs, ct, cu, cv, cw, cx, aU, aV, cy, aW, aX, cz, fD, cA, cB, cC int32
	var aa, cD, fE, cE, cF, aY, aZ, cG, a0, cH, cI, cJ, cK, cL, cM, a1 int32
	var a2, cN, a3, a4, cO, fF, F, G, cP, fG, cQ, fH, ab, cR, cS, cT int32
	var fI, fJ, fK, cU, cV, fL, fM, fN, fO, fP, fQ, fR, cW, fS, fT, fU int32
	var fV, fW, fX, a5, fY, fZ, f0, f1, cX, cY, cZ, f2, g, c0, ac, u int32
	var f3, f4, f5, c1, f6, c2, c3, c4, c5, f7, c6, f8, f9, ga, a6, c7 int32
	var c8, c9, da, gb, a7, gc, gd, ge, gf, gg, db, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, x int32
	var dc, dd, de, gA, df, dg, gB, ad, gC, gD, gE, a8, a9, gF, gG, ae int64
	var H, gH, gI, I, af, dh, di, gJ, gK int64
	_, _, _, _ = d9, ei, eF, eO
	J = 0
	dk = m.G0
	d = dk - 48
	m.G0 = d
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	dd = dc & -4294967296
	if dd != -506806140928 {
		goto G
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cX
	cY = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	cZ = d + 8
	f2 = m.G0
	g = f2 - 16
	m.G0 = g
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+8)))
	if c0 == cY {
		goto H
	}
	ac = c0
I:
	switch ac - 2 {
	case 0:
		u = cX
		goto b
	default:
	case 3:
		goto J
	case 7:
		goto K
	case 11:
		goto L
	case 15:
		goto M
	case 19:
		goto N
	case 23:
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 48
	m.StepsLeft = b
	return x
s:
	x = 0
	goto d
P:
	gw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gz
	goto s
Q:
	gs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	x = J
	goto d
R:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.StepsLeft = b - 1
	gr = Fn1079(m, gq, l1, l2)
	a = m.M
	b = m.StepsLeft
	if gr != 0 {
		x = 1
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto s
G:
	if dd != -498216206336 {
		goto R
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(dc)
	ba = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ba
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 8
	bc = d + 44
	dm = m.G0
	c = dm - 80
	m.G0 = c
	ag = l0 + 496
	h = d + 16
	m.StepsLeft = b - 1
	Fn2462(m, c+40, ag, h)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	de = *(*int64)(unsafe.Add(a, uint32(dn)+4048))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = de
	bd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bd == bb {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if uint32(dp) < 2 {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dq
	a5 = 1
u:
	m.G0 = c + 80
	if a5 == 0 {
		goto Q
	}
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+44)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gJ | -498216206336
	fY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	x = 1
	goto d
t:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dr
	ah = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = c + 28
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ds
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gA = *(*int64)(unsafe.Add(a, uint32(dt+32)))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(gA)
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + ai
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	du = m.G0
	i = du - ai
	m.G0 = i
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv&-1048576)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	bf = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = base.B2i32(dw == K)
	dx = 25396072
	dy = m.G0
	k = dy - ai
	m.G0 = k
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bg == bf {
		goto S
	}
	j = bg
T:
	switch j {
	case 0, 9, 10, 11:
		goto U
	case 1:
		goto V
	case 2, 3, 4:
		o = 0
		p = j
		goto a
	case 5, 6, 7:
		goto W
	default:
	case 13, 14, 15:
		goto X
	case 17, 18, 19:
		goto Y
	case 21, 22, 23:
		goto Z
	case 25, 26, 27:
		bi = j
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eS
	if e == 0 {
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	gB = *(*int64)(unsafe.Add(a, uint32(eT)+4048))
	if gB != de {
		goto ab
	}
ac:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	eU = *(*int32)(unsafe.Add(a, uint32(X)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+4)))
	if eV&48 != 0 {
		goto n
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+520)))
	if eW != 0 {
		goto n
	}
	r = X
ad:
	dj++
	if dj&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	if eX&48 != 0 {
		goto ae
	}
	eY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	if eZ != 25437567 {
		goto af
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(r&-1048576)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+672))
	e2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if e1 == e3 {
		goto ag
	}
	aA = 0
	Y = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if Y == aA {
		C = aA
		goto h
	}
	e4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if e4&1 != 0 {
		goto ah
	}
	aB = Y
ai:
	if aB != 0 {
		r = aB
		goto ad
	}
	C = aA
h:
	if C == X {
		goto aj
	}
ak:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+520)) = uint8(bX)
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	*(*uint8)(unsafe.Add(a, uint32(e9)+2320)) = uint8(bX)
n:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if bY != 0 {
		goto al
	}
am:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bZ == 0 {
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bZ&-1048576)))
	if fb == 0 {
		goto i
	}
an:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+522)))
	if fc == 0 {
		goto ao
	}
ap:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+523)))
	if fj != 1 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+568))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if uint32(int32(uint32(fk)>>1)) <= uint32(aC) {
		goto w
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if fl == aC {
		goto aq
	}
	b4 = aC
ar:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(fo+b4<<2))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+568))
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = fq + 1
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(D) < 2 {
		goto f
	}
	b6 = l0 + 528
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if Z == 0 {
		goto as
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+536))
	b7 = base.I32_wrap_i64(ad) & 255
	aD = int32(uint32(D) >> (uint(b7) % 32))
	b8 = 2
	aE = Z + aD<<(uint(b8)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aE
	b9 = 32 - b7
	ca = Z + int32(1)<<(uint(b9)%32)<<(uint(b8)%32) + aD<<3
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ca
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		goto at
	}
	if aF&-2 != D {
		goto x
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ca)))
	fs = *(*int32)(unsafe.Add(a, uint32(h)))
	if fr != fs {
		goto x
	}
	gD = *(*int64)(unsafe.Add(a, uint32(c)+72))
	I = gD
	af = ad
y:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
	if base.I32_wrap_i64(I) != 0 {
		goto au
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(cC) <= 1 {
		goto f
	}
	aa = cC
	dh = af
av:
	cD = 1
	m.StepsLeft = b - 1
	fE = Fn2497(m, b6, cD<<(uint(32-base.I32_wrap_i64(dh)&255)%32), cD)
	a = m.M
	b = m.StepsLeft
	if fE == 2 {
		goto f
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+536)))
	cF = 32 - cE
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	aZ = int32(uint32(aa) >> (uint(cE) % 32))
	cG = 2
	a0 = aY + aZ<<(uint(cG)%32)
	cH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(cH) < uint32(cG) {
		goto aw
	}
	cJ = -1
	cK = a0
	cL = aZ
	cM = cH
	a1 = 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM | a2
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	a3 = (cL + a1) & int32(int64(cJ<<(uint(cF)%32))^int64(cJ))
	a4 = cN + a3<<2
	cO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(a2) < uint32(cO) {
		cK = a4
		cL = a3
		cM = cO
		a1 = a1 + a2
		goto ax
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+536)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cN + int32(1)<<(uint(32-fF)%32)<<2 + a3<<3
	F = a4
	G = aa
j:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	cP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fG = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fG
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = cQ
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = fH + 1
	cW = cQ
ay:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cW
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	a5 = 1
	goto u
az:
	eQ = m.G0
	q = eQ - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8579281
	az = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, az, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn973(m, eR, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = i + 16
	goto aa
aA:
	if e == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(dM)+4)))
	if dN&1984 != 0 {
		goto aB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = dO
aC:
	df = *(*int64)(unsafe.Add(a, uint32(bu)))
	if df&-4294967296 == -523986010112 {
		v = J
		goto k
	}
	y = base.I32_wrap_i64(df)
	bv = 0
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	bx = *(*int32)(unsafe.Add(a, uint32(bw&-1048576)+32))
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)+8))))
	if base.B2i32(y == bv)|base.B2i32(dP == bv) != 0 {
		v = y
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	by = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if by == 0 {
		v = y
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+36))
	if bz == 0 {
		v = y
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32, int32))(m, dS, e)
	a = m.M
	b = m.StepsLeft
	v = y
k:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = base.I64_extend_i32_u(al)
	if al == 0 {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dT != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(al&-1048576)))
	if N == 0 {
		goto e
	}
	if v != 0 {
		goto aD
	}
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(N)+240))
	if e == dV {
		goto e
	}
	O = e & -4096
	bA = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if bA == 25952916 {
		goto aF
	}
	bJ = bA
aG:
	bK = bJ + int32(uint32(e)>>6)&60
	ek = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = int32(int64(ek) | int64(int32(1)<<(uint(int32(uint32(e)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(N)+240)) = e
e:
	bL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bM = e + 24
	dg = *(*int64)(unsafe.Add(a, uint32(bM)))
	if uint64(dg) < 18446743571198377984 {
		goto g
	}
	B = base.I32_wrap_i64(dg)
	V = B & -1048576
	el = *(*int32)(unsafe.Add(a, uint32(V)))
	if el != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(V)+32))
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)+8))))
	if em == 0 {
		goto g
	}
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(en)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto g
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if eo == 1 {
		goto aH
	}
aI:
	et = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu<<2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Fn3508(m, et, B, ev)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(bM))) = base.I64_extend_i32_u(bL) | -498216206336
	f = *(*int32)(unsafe.Add(a, uint32(bL&-1048576)))
	if f == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bN != e {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if 2 <= uint32(W) {
		goto aJ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bO = ex + W
	if bO == 0 {
		goto o
	}
	aw = bO
aK:
	bP = base.B2i32(W != 0)
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bP
	bQ = 2
	if uint32(aw) <= uint32(bQ) {
		goto aL
	}
	bR = aw
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bR - bP
	goto c
a:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[8]))
	if bk == bj {
		ak = bj
		goto z
	}
	bl = 0
	dA = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	if dA == bl {
		ak = bl
		goto z
	}
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if dB&128 != 0 {
		goto aN
	}
	bm = 1
aO:
	ak = bm
z:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dD = *(*int32)(unsafe.Add(a, uint32(c+24)))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	bn = Fn5881(m, l1, dx, dC, dD, o, dE)
	a = m.M
	b = m.StepsLeft
	bo = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bn
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bp
	if bn != 0 {
		goto aP
	}
	bs = bp
	bt = bo
	e = K
aQ:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs
	m.G0 = k + 16
	goto aA
W:
	o = 2
	p = j
	goto a
v:
	o = 16
	p = bi
	goto a
S:
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if 16 < uint32(bh) {
		bi = 25
		goto v
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[6]))))
	j = dz
	goto T
Z:
	o = 12
	p = j
	goto a
Y:
	o = 8
	p = j
	goto a
V:
	o = 7
	p = j
	goto a
X:
	o = 6
	p = j
	goto a
U:
	o = 4
	p = j
	goto a
aN:
	bm = 2
	goto aO
aP:
	bq = 1
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if dF != 0 {
		L = bq
		goto p
	}
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	if br == 0 {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(br)+24))
	if dG == 0 {
		goto A
	}
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if dH&16 == 0 {
		L = bq
		goto p
	}
A:
	if aj == 0 {
		goto aR
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	L = dI & 1
p:
	m.StepsLeft = b - 1
	dJ = Fn1633(m, l1, (p+ak)&255, L, k+12, aj)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = dL
	bt = dK
	e = dJ
	goto aQ
aR:
	L = 0
	goto p
aB:
	bu = e + 16
	goto aC
aD:
	dU = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if dU != 0 {
		goto e
	}
	goto aE
aF:
	am = N + 232
	dW = *(*int32)(unsafe.Add(a, uint32(O&-1048576)+32))
	z = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	if dX == 0 {
		goto aS
	}
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	dY = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if uint32(dY) <= 71 {
		goto aT
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ao = (0-an)&7 + an
	ap = ao + 72
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if base.B2i32(uint32(d0) < uint32(ap))|base.B2i32(uint32(ap) < uint32(an)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ap
	if ao != 0 {
		A = ao
		goto aU
	}
B:
	m.StepsLeft = b - 1
	d1 = Fn2611(m, P, 72)
	a = m.M
	b = m.StepsLeft
	aq = d1
aV:
	if aq == 0 {
		goto aW
	}
	A = aq
aU:
	*(*int32)(unsafe.Add(a, uint32(A))) = O
	base.MemoryFill(m, A+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = A
	R = *(*int32)(unsafe.Add(a, uint32(am)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S != 0 {
		goto aX
	}
aY:
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if d3 == 0 {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	T = d4
C:
	bB = 0
	if T != 0 {
		goto aZ
	}
	bF = bB
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if uint32(bF) < uint32(d6) {
		goto l
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[12]))))
	if d7 == 0 {
		goto a1
	}
a2:
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+144))
	ea = *(*int32)(unsafe.Add(a, uint32(bH)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+968))
	if eb == 3 {
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l)+204))
	if ec != 99 {
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l)+208)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(l)+20))
	as = ee - 1
	bI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(bI) <= uint32(as) {
		goto a3
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+as<<2)))
	*(*int32)(unsafe.Add(a, uint32(l)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(l))) = eg - -1048576
	eh = *(*int32)(unsafe.Add(a, uint32(bH)))
	at = *(*int32)(unsafe.Add(a, uint32(eh)+68))
	ei = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(at)+1260)), base.Ui32(int32(1))))
	ej = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(at)+1276)), uint32(ej))
	m.StepsLeft = b - 1
	Fn7353(m, at)
	a = m.M
	b = m.StepsLeft
l:
	au = A
a4:
	if au == 0 {
		goto e
	}
	bJ = au
	goto aG
aS:
	au = 0
	goto a4
a3:
	m.StepsLeft = b - 1
	Fn10874(m, as, bI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	dZ = Fn2612(m, P, 72)
	a = m.M
	b = m.StepsLeft
	aq = dZ
	goto aV
aX:
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if ar != S {
		T = ar
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if d2 != S+16 {
		T = ar
		goto C
	}
	goto aY
aZ:
	U = T
	bC = bB
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bD = d5 + (bC - U) - 16
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if bE != 0 {
		U = bE
		bC = bD
		goto a5
	}
	bF = bD
	goto a0
a1:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[12]))) = uint8(bG)
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	d9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d8)+2284)), base.Ui32(bG)))
	goto a2
aH:
	ep = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+68))
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er+172)))
	if eq != es {
		goto g
	}
	goto aI
o:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ey != 1 {
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if ez != 0 {
		goto c
	}
	if bN != 0 {
		goto a6
	}
a7:
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = e
	eB = *(*int32)(unsafe.Add(a, uint32(f)+172))
	eC = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(eB) < uint32(eC) {
		goto c
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if eD == 0 {
		goto a8
	}
a9:
	n = *(*int32)(unsafe.Add(a, uint32(f)+256))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+144))
	eG = *(*int32)(unsafe.Add(a, uint32(bT)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+968))
	if eH == 3 {
		goto D
	}
	eI = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if eI != 99 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = eK - 1
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(bU) <= uint32(ax) {
		goto ba
	}
	eL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+ax<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(n))) = eM - -1048576
	eN = *(*int32)(unsafe.Add(a, uint32(bT)))
	ay = *(*int32)(unsafe.Add(a, uint32(eN)+68))
	eO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ay)+1260)), base.Ui32(int32(1))))
	eP = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay)+1276)), uint32(eP))
	m.StepsLeft = b - 1
	Fn7353(m, ay)
	a = m.M
	b = m.StepsLeft
D:
	goto c
aJ:
	if W != 2 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aw = ew + 2
	goto aK
aL:
	bR = bQ
	goto aM
a6:
	m.StepsLeft = b - 1
	eA = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if eA == 0 {
		goto az
	}
	goto a7
a8:
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(bS)
	eE = *(*int32)(unsafe.Add(a, uint32(f)+252))
	eF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(eE)+2284)), base.Ui32(bS)))
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn10874(m, ax, bU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	a5 = 0
	goto u
ab:
	m.StepsLeft = b - 1
	Fn2462(m, c+40, ag, h)
	a = m.M
	b = m.StepsLeft
	goto ac
ae:
	C = r
	goto h
af:
	C = r
	goto h
ag:
	C = r
	goto h
ah:
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	aB = e5 & -8
	goto ai
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+148))
	m.StepsLeft = b - 1
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, bW)
	a = m.M
	b = m.StepsLeft
	if e8 == 0 {
		goto n
	}
	goto ak
f:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	di = *(*int64)(unsafe.Add(a, uint32(ab+16)))
	if di&-4294967296 == -523986010112 {
		goto m
	}
	cR = 0
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	cT = *(*int32)(unsafe.Add(a, uint32(cS&-1048576)+32))
	fI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)+8))))
	if base.B2i32(base.I32_wrap_i64(di) == cR)|base.B2i32(fI == cR) != 0 {
		goto q
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cU = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	if cU == 0 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+36))
	if cV == 0 {
		goto q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	m.StepsLeft = b - 1
	m.T0[cV].(func(*base.Module, int32, int32))(m, fL, ab)
	a = m.M
	b = m.StepsLeft
q:
	*(*int64)(unsafe.Add(a, uint32(ab+16))) = -523986010112
	goto m
as:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	gI = *(*int64)(unsafe.Add(a, uint32(l0)+536))
	aa = D
	dh = gI
	goto av
bb:
	fx = m.G0
	s = fx - 1056
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8446657
	aO = s + 32
	m.StepsLeft = b - 1
	Fn3720(m, aO, 8452071, s+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	fy = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn973(m, fy, 8631474, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aO
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fa = *(*int32)(unsafe.Add(a, uint32(bY&-1048576)))
	if fa != 0 {
		goto an
	}
	goto am
ao:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	t = *(*int32)(unsafe.Add(a, uint32(fd)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	fe = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	if b0 == fe {
		goto bc
	}
	b2 = b0
bd:
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(fh+b2<<2))) = ag
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15]))) = fi + b3
	*(*uint8)(unsafe.Add(a, uint32(l0)+522)) = uint8(b3)
	goto ap
bc:
	b1 = 3
	m.StepsLeft = b - 1
	ff = Fn11080(m, t+6840, 1, 4, 2, b1, b1, 268435455)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto bb
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	b2 = fg
	goto bd
w:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+523)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = b5
	goto i
aq:
	m.StepsLeft = b - 1
	fm = Fn2496(m, l0+560)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		goto w
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+568))
	b4 = fn
	goto ar
at:
	gC = *(*int64)(unsafe.Add(a, uint32(c)+72))
	I = gC
	af = ad
	goto y
x:
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ft)
	cb = -1
	gE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aG = Z
	cc = aD
	aH = 1
	aI = aF
	cd = aE
	ce = J
	a8 = gE
	a9 = ad
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = c - -64
	if ce != 0 {
		w = aG
		aJ = cf
		ae = a8
		H = a9
		aK = 1
		goto E
	}
	if aI == 1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = aI | 1
	gG = *(*int64)(unsafe.Add(a, uint32(l0)+536))
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	w = fu
	aJ = c + 72
	ae = a8
	H = gG
	aK = 0
E:
	aL = (cc + aH) & int32(int64(cb<<(uint(b9)%32))^int64(cb))
	aM = w + aL<<2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aM
	if w != 0 {
		goto bg
	}
	cg = 0
bh:
	ch = w + cg<<2 + aL<<3
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ch
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		goto bi
	}
	ci = aJ
bj:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ae
	gH = *(*int64)(unsafe.Add(a, uint32(ci)))
	I = gH
	af = H
	goto y
bf:
	gF = *(*int64)(unsafe.Add(a, uint32(c)+72))
	w = aG
	aJ = cf
	ae = gF
	H = a9
	aK = 1
	goto E
bg:
	cg = int32(1) << (uint(32-base.I32_wrap_i64(H)&255) % 32)
	goto bh
F:
	aG = w
	cc = aL
	aH = aH + 1
	aI = aN
	cd = aM
	ce = aK
	a8 = ae
	a9 = H
	goto be
bi:
	if aN&-2 != D {
		goto F
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ch)))
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	if fv != fw {
		goto F
	}
	ci = c + 72
	goto bj
au:
	aP = base.I32_wrap_i64(int64(uint64(I) >> 32))
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 2 <= uint32(cj) {
		goto bk
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(E) <= 1 {
		goto f
	}
	if cj == 1 {
		goto bl
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	aQ = 32 - base.I32_wrap_i64(af)&255
	if uint32(cl+fB) < uint32(int32(uint32(int32(3)<<(uint(aQ)%32))>>2)) {
		F = aP
		G = E
		goto j
	}
	cm = 2
	cn = int32(1) << (uint(aQ) % 32)
	if uint32(cl) < uint32(int32(uint32(cn)>>(uint(cm)%32))) {
		goto bm
	}
	co = cn
bn:
	m.StepsLeft = b - 1
	fC = Fn2497(m, b6, co, 1)
	a = m.M
	b = m.StepsLeft
	if fC == 2 {
		goto f
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+536)))
	cq = 32 - cp
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	aS = int32(uint32(E) >> (uint(cp) % 32))
	cr = 2
	aT = aR + aS<<(uint(cr)%32)
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(cs) < uint32(cr) {
		goto bo
	}
	cu = -1
	cv = aT
	cw = aS
	cx = cs
	aU = 1
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx | aV
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	aW = (cw + aU) & int32(int64(cu<<(uint(cq)%32))^int64(cu))
	aX = cy + aW<<2
	cz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(aV) < uint32(cz) {
		cv = aX
		cw = aW
		cx = cz
		aU = aU + aV
		goto bp
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+536)))
	cA = aX
	cB = cy + int32(1)<<(uint(32-fD)%32)<<2 + aW<<3
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cB
	F = cA
	G = E
	goto j
bk:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = fz
	goto ay
bl:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = fA - ck
	F = aP
	G = E | ck
	goto j
bm:
	co = cm << (uint(aQ) % 32)
	goto bn
bo:
	if aR != 0 {
		goto br
	}
	ct = 0
bs:
	cA = aT
	cB = aR + ct<<2 + aS<<3
	goto bq
br:
	ct = int32(1) << (uint(cq) % 32)
	goto bs
aw:
	if aY != 0 {
		goto bt
	}
	cI = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aY + cI<<2 + aZ<<3
	F = a0
	G = aa
	goto j
bt:
	cI = int32(1) << (uint(cF) % 32)
	goto bu
bv:
	c9 = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a6
	da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = da
	if a6 == 0 {
		goto bw
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch gb {
	case 0:
		goto bx
	default:
	case 9:
		goto by
	case 10:
		a7 = 1172
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591532
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+56)))
	c1 = *(*int32)(unsafe.Add(a, uint32(f5+u<<2)+876))
	if c1 != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	c2 = Fn5434(m, l1, ac)
	a = m.M
	b = m.StepsLeft
	c3 = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c2
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c4
	if c2 == 0 {
		goto bA
	}
	c5 = g + 12
bB:
	f7 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c6 = 0
	m.StepsLeft = b - 1
	f8 = Fn1633(m, l1, ac, base.B2i32(f7 != c6), c5, c6)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = f8
	c7 = ga
	c8 = f9
bC:
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7
	m.G0 = g + 16
	goto bv
J:
	u = 1
	goto b
O:
	u = 6
	goto b
N:
	u = 5
	goto b
M:
	u = 4
	goto b
L:
	u = 3
	goto b
K:
	u = 2
	goto b
H:
	ac = 2
	goto I
bA:
	a6 = 0
	c7 = c4
	c8 = c3
	goto bC
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1 + 20
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f6
	c5 = g + 12
	goto bB
bw:
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	x = J
	goto d
r:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[7])))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+a7)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -515396075519
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ge
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gg
	db = 1
	m.StepsLeft = b - 1
	gh = Fn6838(m, l1, d+32, d+44, d+16, db)
	a = m.M
	b = m.StepsLeft
	gi = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	if gh == 0 {
		goto P
	}
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gK | -498216206336
	gk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	x = db
	goto d
by:
	a7 = 1396
	goto r
bx:
	a7 = 1912
	goto r
}
func Fn2495(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ds, b, Y, dt, a8, a9, Z, du, aa, ba, ab, dv, dw, dx, ac, dy int32
	var dz, D, dA, dB, bb, dC, dD, w, dE, dF, bc, bd, be, dG, dH, dI int32
	var dJ, bf, bg, f, dK, bh, E, dL, j, F, dM, bi, dN, dO, dP, dQ int32
	var dR, bj, dS, bk, bl, bm, dT, dU, bn, dV, bo, bp, ad, ae, dW, l int32
	var dX, bq, af, br, bs, bt, ag, dY, dZ, bu, d0, d1, bv, d2, d3, d4 int32
	var d5, bw, ah, d6, d7, d8, bx, by, bz, bA, bB, bC, d9, bD, ea, ai int32
	var aj, bE, bF, t, ak, eb, ec, al, G, bG, ed, H, bH, I, bI, J int32
	var am, bJ, ee, ef, an, eg, bK, eh, ei, bL, bM, ej, k, ek, u, el int32
	var ao, bN, em, bO, K, en, bP, bQ, eo, ap, ep, aq, bR, eq, ar, bS int32
	var as, er, bT, es, et, o, bU, eu, ev, x, at, v, bV, bW, au, av int32
	var bX, aw, ax, bY, ay, L, ew, az, ex, aA, ey, p, aB, bZ, r, aC int32
	var ez, i, eA, b0, eB, b1, b2, b3, N, b4, b5, b6, y, b7, b8, aD int32
	var b9, ca, eC, eD, eE, cb, cc, eF, cd, ce, cf, cg, aE, ch, ci, aF int32
	var aG, cj, ck, cl, aH, cm, cn, eG, eH, eI, co, cp, O, eJ, cq, cr int32
	var s, eK, aI, aJ, cs, ct, cu, aK, eL, eM, P, eN, eO, eP, eQ, cv int32
	var eR, eS, g, eT, eU, cw, eV, eW, eX, eY, eZ, e0, cx, e1, e2, cy int32
	var e3, cz, z, e4, e5, aL, e6, e7, e8, e9, aM, fa, fb, cA, cB, fc int32
	var fd, fe, cC, cD, cE, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, aN, fr, fs, cF, q, Q, ft, A, cG, cH, R, cI, aO, aP, cJ int32
	var cK, cL, cM, fu, cN, cO, cP, cQ, aQ, aR, aS, cR, fv, cS, cT, cU int32
	var aT, fw, fx, fy, n, cV, B, cW, aU, fz, S, fA, h, fB, cX, cY int32
	var fC, fD, cZ, fE, c0, fF, fG, fH, fI, fJ, fK, fL, fM, T, fN, c1 int32
	var aV, c2, fO, d, aW, fP, c3, aX, fQ, fR, c4, c5, fS, c6, fT, fU int32
	var fV, fW, fX, aY, c7, fY, c8, fZ, f0, U, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, aZ, f9, ga, gb, gc, gd, ge, gf, gg, gh, c9, V, a0, gi int32
	var da, gj, gk, gl, db, gm, gn, gp, dc, gq, gr, gs, a1, gt, gu, gv int32
	var gw, gx, gy, a2, gz, a3, dd, gA, a4, gB, a5, de, gC, gD, gE, gF int32
	var gG, gH, gI, W, gJ, gK, gL, gM, C, gN, gO, df, X int32
	var dg, gP, gQ, dh, gR, gS, gT, gU, gV, di, dj, gW, e, gX, gY, dk int64
	var dl, dm, dn, gZ, g0, g1, a6, do, dp, dq, g2, dr, a7, g3, g4, g5 int64
	_, _, _ = d6, gs, gG
	ds = m.G0
	b = ds - 752
	m.G0 = b
	Y = 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if uint32(dt-3) < 2 {
		X = Y
		goto h
	}
	a8 = 3
	a9 = l1 & a8
	if a9 != a8 {
		goto A
	}
B:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 | 1
	bd = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	be = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bf = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+824))
	if bg == bc {
		C = Y
		goto i
	}
	f = b + 56
	dK = *(*int32)(unsafe.Add(a, uint32(bf)+820))
	bh = bg << 3
	E = dK
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	j = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if j == 0 {
		goto b
	}
	F = j & -1048576
	dM = *(*int32)(unsafe.Add(a, uint32(F)))
	if dM != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+32))
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	if dN != 0 {
		goto D
	}
	bj = F - -64
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj+int32(uint32(j)>>6)&16380-256)))))
	bk = int32(uint32(j) >> 3)
	if int32(uint32(dS)>>(uint(bk)%32))&1 != 0 {
		goto b
	}
	bl = 1
	bm = bk&131071 + bl
	dT = 0
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj+int32(uint32(bm)>>3)&32764-256)))))
	if int32(uint32(dU)>>(uint(bm)%32))&bl == dT {
		goto b
	}
	bn = 7
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(dV<<2)+uint32(_consts[2])))
	if uint32(bn) <= uint32(bo) {
		goto E
	}
	bp = bo
F:
	ad = j | bp
	ae = 0
	dW = m.G0
	l = dW - 16
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(ae)
	dX = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dX+172)))
	if bq != 0 {
		goto G
	}
	bt = ae
H:
	ag = ad & -1048576
	dY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dY == 0 {
		goto I
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ad&-8-8)))
	bu = dZ & -4
J:
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	if d1 != 1 {
		goto K
	}
	bw = bt
L:
	if bw == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ah == 0 {
		goto r
	}
	d6 = 8
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+8))))
	d8 = d7 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ah)+8)), uint32(d8))
r:
	m.G0 = l + 16
b:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if by != bz {
		goto M
	}
	bA = 0
N:
	if bA != 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	dg = *(*int64)(unsafe.Add(a, uint32(bB+88)))
	if base.B2i32(dg&-4294967296 == -523986010112)|base.B2i32(dg&4294967295 == 0) != 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bC == d9 {
		goto O
	}
	bK = bC
P:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(eh+bK<<3))) = base.I64_extend_i32_u(bB) | -498216206336
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ei + 1
s:
	bL = 8
	bM = bh - bL
	if bM != 0 {
		bh = bM
		E = E + bL
		goto C
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ej == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	k = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ek
	u = l0 + 1128
	el = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if u == el {
		goto R
	}
S:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = em
	bO = 12
	K = l0 + bO
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	en = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + bO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	bP = 0
	bQ = b + 32
	m.StepsLeft = c - 1
	eo = Fn6741(m, l0, bQ)
	a = m.M
	c = m.StepsLeft
	if eo == bP {
		W = bP
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ap = l0 + 1104
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ap == ep {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if u == eq {
		goto V
	}
W:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = -523986010112
	er = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	es = *(*int32)(unsafe.Add(a, uint32(bT)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+32))
	m.StepsLeft = c - 1
	o = m.T0[et].(func(*base.Module, int32, int32) int32)(m, bT, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o
	if o != 0 {
		goto X
	}
Y:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gI
	W = 0
j:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM
	C = W
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8637672
	gN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gO
	df = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if df == bd {
		X = C
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, df)
	a = m.M
	c = m.StepsLeft
	X = C
h:
	m.G0 = b + 752
	m.StepsLeft = c
	return X
A:
	Z = l1 & -4
	switch a9 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	w = dD
f:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if dE&8 != 0 {
		X = Y
		goto h
	}
	goto B
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	ba = aa & 3
	if 2 <= uint32(ba) {
		goto ab
	}
	ac = aa & -4
	dy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	if dy&1 != 0 {
		goto ac
	}
	D = ac
ad:
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if dA&1 != 0 {
		goto ae
	}
	bb = D
af:
	dC = *(*int32)(unsafe.Add(a, uint32(bb+32)))
	w = dC
	goto f
Z:
	du = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	w = du
	goto f
ag:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if ba == 3 {
		goto ag
	}
	ab = aa & -4
	dv = 0
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	if dw&1 == dv {
		w = ab
		goto f
	}
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	w = dx & -8
	goto f
ac:
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	D = dz & -8
	goto ad
ae:
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	bb = dB & -8
	goto af
D:
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(dO)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	Fn3508(m, dP, j, dR)
	a = m.M
	c = m.StepsLeft
	goto b
E:
	bp = bn
	goto F
G:
	af = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	if af != 0 {
		goto ah
	}
ai:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bs)
	bt = bs
	goto H
ah:
	br = 0
	m.StepsLeft = c - 1
	Fn1154(m, af, 8495374, br, l+8, 31, br)
	a = m.M
	c = m.StepsLeft
	goto ai
aj:
	bx = 0
	m.StepsLeft = c - 1
	Fn10874(m, bx, bx)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bu = ag + 32
	goto J
K:
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)+3444))
	if d2 == 0 {
		goto aj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bv)+3440))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.StepsLeft = c - 1
	Fn3524(m, d4, ad)
	a = m.M
	c = m.StepsLeft
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	bw = d5
	goto L
M:
	bA = by
	goto N
O:
	bD = b + 80
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ea == bD {
		al = 16
		goto ak
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai == 0 {
		goto al
	}
	if 134217727 < uint32(ai) {
		t = 0
		goto t
	}
	aj = 1
	bE = ai << (uint(aj) % 32)
	bF = bE << 3
	t = base.B2i32(7 < uint32(aj<<(uint(0-base.I32_clz(bF-aj))%32)-bF)) | bE
t:
	if t == 0 {
		goto am
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ec != bD {
		goto an
	}
	al = t
ak:
	m.StepsLeft = c - 1
	G = Fn163(m, f, al)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		goto ao
	}
ap:
	an = base.B2i32(G != 0)
u:
	if an == 0 {
		goto aq
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bK = eg
	goto P
an:
	m.StepsLeft = c - 1
	I = Fn163(m, f, t)
	a = m.M
	c = m.StepsLeft
	if I != 0 {
		goto ar
	}
as:
	an = base.B2i32(I != 0)
	goto u
al:
	t = 1
	goto t
am:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak&1 != 0 {
		goto at
	}
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+74)) = uint8(eb)
au:
	an = 0
	goto u
at:
	m.StepsLeft = c - 1
	Fn6732(m, ak&-2)
	a = m.M
	c = m.StepsLeft
	goto au
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = 0
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bH = H + bG
	if !(uint32(bH) < uint32(bG+ed<<3)) {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = al
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
		goto ap
	}
	gP = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(H+G))) = gP
	H = H + 8
	goto av
ar:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = 0
	am = bI
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bJ = J + bI
	ee = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(uint32(bJ) < uint32(am+ee<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, am)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
		goto as
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(J+I))) = gQ
	ef = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = J + 8
	am = ef
	goto aw
aq:
	C = 0
	goto i
Q:
	C = 1
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ao + 3816
	bN = *(*int32)(unsafe.Add(a, uint32(ao)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN))) = u
	*(*int32)(unsafe.Add(a, uint32(ao)+3820)) = u
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aq + 3936
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+3940)) = ap
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ar + 3816
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bS
	*(*int32)(unsafe.Add(a, uint32(bS))) = u
	*(*int32)(unsafe.Add(a, uint32(ar)+3820)) = u
	goto W
X:
	bU = b + 160
	eu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eu != 0 {
		goto ax
	}
	dc = as
ay:
	gq = *(*int32)(unsafe.Add(a, uint32(o)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	m.StepsLeft = c - 1
	gs = m.T0[gr].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = K
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a1
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gt
	m.StepsLeft = c - 1
	gu = Fn2481(m, l0, l1, dc, bU, b+240)
	a = m.M
	c = m.StepsLeft
	gv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy
	if gu == a1 {
		W = a1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	a2 = l0 + 1104
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a2 == gz {
		goto az
	}
aA:
	g5 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = g5
	gA = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a4 = l0 + 1128
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if a4 == gB {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = gA
	W = 1
	goto j
v:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	m.StepsLeft = c - 1
	gG = m.T0[gF].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	goto Y
aD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = ev + 72
	at = l0 + 152
	v = b + 680
	bV = b + 208
	bW = b + 224
	au = b + 584
	av = b + 544
	bX = b + 512
	aw = b + 472
	ax = b + 448
	bY = b + 416
	ay = b + 376
	L = b + 232 | 4
	ew = *(*int32)(unsafe.Add(a, uint32(b)+60))
	az = ew
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(az)))
	dh = *(*int64)(unsafe.Add(a, uint32(ex+72)))
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	ey = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ey
	p = base.I32_wrap_i64(dh)
	if dh&-4294967296 != -523986010112 {
		goto aF
	}
	aB = aA
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aB
	bZ = 16
	r = p + bZ
	aC = 0
	ez = m.G0
	i = ez - bZ
	m.G0 = i
	eA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eA == aC {
		aI = aC
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b0 != 0 {
		goto aH
	}
	N = -2
aI:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	b6 = int32(uint32(N) >> (uint(b5) % 32))
	y = b4 + b6<<2
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b7 == 0 {
		s = y
		goto c
	}
	if b7&-2 != N {
		goto k
	}
	if b4 != 0 {
		goto aJ
	}
	b8 = 0
aK:
	aD = *(*int32)(unsafe.Add(a, uint32(y+b8<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if aD == b9 {
		s = y
		goto c
	}
	ca = 0
	if base.B2i32(aD == ca)|base.B2i32(b9 == ca) != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	eC = Fn1424(m, aD, i)
	a = m.M
	c = m.StepsLeft
	if eC == 0 {
		goto k
	}
	gS = *(*int64)(unsafe.Add(a, uint32(i)))
	eD = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = c - 1
	eE = Fn1423(m, eD, i+8)
	a = m.M
	c = m.StepsLeft
	if eE == 0 {
		goto aL
	}
	gT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if gS == gT {
		s = y
		goto c
	}
k:
	cb = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cc = -1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	cd = 32 - eF
	ce = int32(int64(cc<<(uint(cd)%32)) ^ int64(cc))
	cf = ce & (b6 + 1)
	cg = cf << 2
	aE = cb + cg
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ch == 0 {
		s = aE
		goto c
	}
	ci = 2
	aF = ci
	aG = aE
	cj = ch
	ck = cb + int32(1)<<(uint(cd)%32)<<(uint(ci)%32) + cg
	cl = cf
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cj&-2 != N {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if aH == cm {
		s = aG
		goto c
	}
	cn = 0
	if base.B2i32(aH == cn)|base.B2i32(cm == cn) != 0 {
		goto l
	}
	m.StepsLeft = c - 1
	eG = Fn1424(m, aH, i)
	a = m.M
	c = m.StepsLeft
	if eG == 0 {
		goto l
	}
	gU = *(*int64)(unsafe.Add(a, uint32(i)))
	eH = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = c - 1
	eI = Fn1423(m, eH, i+8)
	a = m.M
	c = m.StepsLeft
	if eI == 0 {
		goto aN
	}
	gV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if gU == gV {
		s = aG
		goto c
	}
l:
	co = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cp = (aF + cl) & ce
	O = co + cp<<2
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if co != 0 {
		goto aO
	}
	cq = 0
aP:
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if cr != 0 {
		aF = aF + 1
		aG = O
		cj = cr
		ck = O + cq<<2
		cl = cp
		goto aM
	}
	s = O
c:
	eK = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = base.B2i32(1 < uint32(eK))
w:
	m.G0 = i + 16
	if aI == 0 {
		goto d
	}
	aJ = p + 12
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	di = *(*int64)(unsafe.Add(a, uint32(cs+88)))
	if base.B2i32(di&-4294967296 == -523986010112)|base.B2i32(di&4294967295 == 0) != 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	cu = 0
	if base.B2i32(ct == cu)|base.B2i32(aB == ct) == cu {
		goto aQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eL = *(*int32)(unsafe.Add(a, uint32(cs)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	P = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(P)+792))
	*(*int32)(unsafe.Add(a, uint32(P)+792)) = eN + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = P
	eO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = K
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eQ
	dj = *(*int64)(unsafe.Add(a, uint32(eP+88)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 660
	if dj&-4294967296 != -523986010112 {
		goto aR
	}
	cv = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = -523986010112
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 624
	gW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = b + 640
	e = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = e
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(bY))) = e
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = e
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 356
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l0
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	eT = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+364)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 25432296
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eS
	*(*int64)(unsafe.Add(a, uint32(bX))) = e
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(ay))) = e
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(ax))) = e
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(aw))) = e
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(av))) = e
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(au))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+620)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g
	cw = b + 232
	m.StepsLeft = c - 1
	Fn6591(m, cw)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 672
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eV
	m.StepsLeft = c - 1
	eW = Fn2459(m, p, l0, cw, v)
	a = m.M
	c = m.StepsLeft
	if eW == g {
		goto aT
	}
	gX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+680)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gX | -498216206336
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+672))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+676))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	cx = 0
	m.StepsLeft = c - 1
	e1 = Fn2488(m, p, l0, b+632)
	a = m.M
	c = m.StepsLeft
	if e1 == cx {
		aZ = cx
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k
	gY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+668)))
	dk = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gY | dk
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -523986010112
	cy = b + 200
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 216
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(aJ))))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 736
	if dl == 0 {
		goto aU
	}
	dm = dl | dk
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = cy
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 692
	dn = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = 25358400
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = be
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+680)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = b + 720
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = e3
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g0
	z = b + 672
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	g1 = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(e4-16))) = g1
	e5 = *(*int32)(unsafe.Add(a, uint32(z)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b+744)))
	*(*int64)(unsafe.Add(a, uint32(e5-8))) = a6
	if a6&-4294967296 != -498216206336 {
		goto n
	}
	aL = base.I32_wrap_i64(a6)
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+6)))
	if e9&2 == 0 {
		goto n
	}
	do = *(*int64)(unsafe.Add(a, uint32(bW)))
	if do&-4294967296 != -498216206336 {
		goto e
	}
	aM = base.I32_wrap_i64(do)
	fa = *(*int32)(unsafe.Add(a, uint32(aM)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cA = *(*int32)(unsafe.Add(a, uint32(fb)))
	if base.B2i32(cA != 25515568)&base.B2i32(cA != 25515592) != 0 {
		goto e
	}
	dp = *(*int64)(unsafe.Add(a, uint32(aM+16)))
	if dp&96 != 0 {
		goto e
	}
	cB = base.I32_wrap_i64(dp)
	if cB&128|base.B2i32(cB&7 == 6) != 0 {
		goto e
	}
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(aM+32))))
	if dq == 0 {
		goto e
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dq))+8)))
	if fc&14 == 0 {
		goto n
	}
e:
	fd = *(*int32)(unsafe.Add(a, uint32(z)))
	fe = *(*int32)(unsafe.Add(a, uint32(aL+56)))
	cC = *(*int32)(unsafe.Add(a, uint32(fe)+840))
	if cC != 0 {
		goto aW
	}
	cD = aL
aX:
	*(*int64)(unsafe.Add(a, uint32(fd-8))) = base.I64_extend_i32_u(cD) | -498216206336
n:
	m.StepsLeft = c - 1
	cE = Fn5155(m, l0, z, 0, cz)
	a = m.M
	c = m.StepsLeft
	if cE != 0 {
		goto aY
	}
aZ:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+692))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+736))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	switch fk - 1 {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dc = gp
	goto ay
aF:
	aB = p
	goto aG
d:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	db = az + 8
	gm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if db != gm+gn<<3 {
		az = db
		goto aE
	}
	goto a2
aN:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = c - 1
	Fn6691(m, 8524949)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = c - 1
	eB = Fn1424(m, b0, i+8)
	a = m.M
	c = m.StepsLeft
	if eB == 0 {
		aI = aC
		goto w
	}
	b1 = -2
	gR = *(*int64)(unsafe.Add(a, uint32(i)+8))
	b2 = base.I32_wrap_i64(gR) * -1640531527
	if uint32(b2) <= 1 {
		goto a3
	}
	b3 = b2 & b1
a4:
	N = b3
	goto aI
a3:
	b3 = b1
	goto a4
aJ:
	b8 = int32(1) << (uint(32-b5) % 32)
	goto aK
aO:
	cq = int32(1) << (uint(32-eJ) % 32)
	goto aP
aQ:
	m.StepsLeft = c - 1
	Fn1990(m, b+192)
	a = m.M
	c = m.StepsLeft
	goto d
aR:
	cv = base.I32_wrap_i64(dj)
	goto aS
m:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 25432296
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+620)))
	if 3 <= uint32(f9) {
		goto aD
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+360))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(b)+624))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+640))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(b)+660))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	if aZ != 0 {
		V = 1
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(c9 < 2)|base.B2i32(c9 == 3) != 0 {
		V = 0
		goto x
	}
	m.StepsLeft = c - 1
	Fn2480(m, l0)
	a = m.M
	c = m.StepsLeft
	V = 1
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aK
	if aK != 0 {
		goto a5
	}
	da = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = da
	if a0 != 0 {
		goto a7
	}
	m.StepsLeft = c - 1
	Fn1990(m, b+192)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto v
	}
	goto d
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+672))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+676))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	aZ = 0
	goto m
aU:
	dm = -532575944704
	goto aV
aW:
	cD = cC
	goto aX
aY:
	ff = *(*int32)(unsafe.Add(a, uint32(z)))
	g2 = *(*int64)(unsafe.Add(a, uint32(ff-16)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = g2
	goto aZ
g:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = -523986010112
	fz = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 672
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fz
	if cE != 0 {
		goto a8
	}
	c1 = aU
	aV = aU
a9:
	c2 = b + 168
	fO = m.G0
	d = fO - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aV
	aW = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	g3 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g3
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c3 = d + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c3
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fP
	aX = d + 32
	if c1 != 0 {
		goto ba
	}
	c4 = c3
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	c5 = d + 16
	m.StepsLeft = c - 1
	fS = Fn2500(m, p, l0, c5)
	a = m.M
	c = m.StepsLeft
	if fS == 0 {
		goto o
	}
	c6 = d + 44
	m.StepsLeft = c - 1
	fT = Fn2478(m, l0, c5, c6, aX)
	a = m.M
	c = m.StepsLeft
	if fT == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	fU = Fn2499(m, p, l0, B, cW, c6, aX)
	a = m.M
	c = m.StepsLeft
	if fU == 0 {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aY = fX
bc:
	c7 = 1
	if aY == 0 {
		U = c7
		goto p
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fY != 0 {
		goto bd
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(bU))) = g4
	*(*int32)(unsafe.Add(a, uint32(c2))) = aY
	U = c7
p:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2
	m.G0 = d + 48
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+676))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8
	aZ = U
	goto m
be:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+276))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+572))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+568))
	cF = fr - fs
	q = 0
	Q = *(*int32)(unsafe.Add(a, uint32(fq)+48))
	if Q == q {
		n = q
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if ft == 0 {
		n = q
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	cG = -2
	cH = aN * -480352335
	if uint32(cH) <= 1 {
		goto bf
	}
	R = cH & cG
bg:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	aO = int32(uint32(R) >> (uint(cI) % 32))
	aP = *(*int32)(unsafe.Add(a, uint32(A+aO<<2)))
	if aP == 0 {
		n = q
		goto a
	}
	cJ = 32 - cI
	if A != 0 {
		goto bh
	}
	cK = 0
bi:
	cL = A + cK<<2
	if R == aP&-2 {
		goto bj
	}
bk:
	cN = -1
	cO = int32(int64(cN<<(uint(cJ)%32)) ^ int64(cN))
	cP = cO & (aO + 1)
	cQ = *(*int32)(unsafe.Add(a, uint32(A+cP<<2)))
	if cQ == 0 {
		n = q
		goto a
	}
	aQ = 2
	aR = cQ
	aS = cP
bl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if R == aR&-2 {
		goto bm
	}
bn:
	cS = (aQ + aS) & cO
	cT = *(*int32)(unsafe.Add(a, uint32(A+cS<<2)))
	if cT != 0 {
		aQ = aQ + 1
		aR = cT
		aS = cS
		goto bl
	}
	n = q
a:
	if n != 0 {
		goto bo
	}
	cV = 0
bp:
	B = cV
	goto g
a0:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	B = fp
	goto g
a1:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if fl != 1 {
		fo = *(*int32)(unsafe.Add(a, uint32(b)+312))
		B = fo - 32 | 3
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if fm != 1 {
		goto be
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+276))
	B = fn - 48 | 1
	goto g
bf:
	R = cG
	goto bg
bh:
	cK = int32(1) << (uint(cJ) % 32)
	goto bi
y:
	if uint32(cU) < 2 {
		n = q
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if uint32(fw) <= uint32(cF) {
		n = q
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+cF<<2)))
	n = fy
	goto a
bj:
	cM = cL + aO*20
	fu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if fu == aN {
		cU = aP
		aT = cM
		goto y
	}
	goto bk
bm:
	cR = cL + aS*20
	fv = *(*int32)(unsafe.Add(a, uint32(cR)))
	if fv == aN {
		cU = aR
		aT = cR
		goto y
	}
	goto bn
bo:
	cV = n | 2
	goto bp
a8:
	S = b + 736
	fA = m.G0
	h = fA - 16
	m.G0 = h
	dr = *(*int64)(unsafe.Add(a, uint32(bV)))
	a7 = dr & -4294967296
	if a7 != -532575944704 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = -523986010112
	T = 1
q:
	m.G0 = h + 16
	fN = *(*int32)(unsafe.Add(a, uint32(b)+736))
	c1 = T
	aV = fN
	goto a9
br:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	if a7 == -498216206336 {
		goto bs
	}
bt:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 488, 0)
	a = m.M
	c = m.StepsLeft
z:
	T = 0
	goto q
bq:
	if a7 != -523986010112 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = -523986010112
	T = 1
	goto q
bu:
	fL = *(*int32)(unsafe.Add(a, uint32(h)))
	fM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	goto z
bs:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(dr)
	cX = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + cX
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fB
	cY = h + 8
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[7])))
	cZ = h + cX
	m.StepsLeft = c - 1
	fE = Fn2498(m, l0, cY, fD+1584, 3, S, v, cZ)
	a = m.M
	c = m.StepsLeft
	if fE == 0 {
		goto bu
	}
	c0 = 1
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	fH = Fn2498(m, l0, cY, fG+1780, c0, S, v, cZ)
	a = m.M
	c = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if fH == 0 {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fK == 1 {
		T = c0
		goto q
	}
	goto bt
o:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	U = 0
	goto p
ba:
	m.StepsLeft = c - 1
	fQ = Fn2499(m, p, l0, B, cW, d+44, aX)
	a = m.M
	c = m.StepsLeft
	if fQ != 0 {
		aY = aV
		goto bc
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aW)))
	c4 = fR
	goto bb
bd:
	c8 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 489, c8)
	a = m.M
	c = m.StepsLeft
	U = c8
	goto p
a5:
	gi = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	da = gi
	goto a6
a7:
	gj = *(*int32)(unsafe.Add(a, uint32(a0)+792))
	*(*int32)(unsafe.Add(a, uint32(a0)+792)) = gj - 1
	m.StepsLeft = c - 1
	Fn1990(m, b+192)
	a = m.M
	c = m.StepsLeft
	if V != 0 {
		goto d
	}
	goto v
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a3 + 3936
	dd = *(*int32)(unsafe.Add(a, uint32(a3)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dd
	*(*int32)(unsafe.Add(a, uint32(dd))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3)+3940)) = a2
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a5 + 3816
	de = *(*int32)(unsafe.Add(a, uint32(a5)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = de
	*(*int32)(unsafe.Add(a, uint32(de))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+3820)) = a4
	goto aC
}
func Fn3326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, ep, d, g, eq, er, aA, bN, c, e, s, n, q, f, h int32
	var ag, X, t, bO, aB, bP, E, aC, aD, aE, es, u, bQ, aF, bR, aG int32
	var bS, bT, aH, aI, bU, bV, aJ, aK, bW, aL, ah, bX, ai, F, aj, aM int32
	var bY, bZ, b0, et, G, Y, eu, ev, ew, ex, w, b1, ey, b2, b3, b4 int32
	var ez, b5, eA, eB, b6, eC, aN, eD, eE, aO, eF, b7, eG, eH, b8, eI int32
	var aP, eJ, eK, ak, eL, b9, eM, eN, p, r, ca, aQ, eO, i, cb, eP int32
	var cc, eQ, cd, aR, Z, eR, x, ce, eS, cf, cg, ch, eT, ci, eU, eV int32
	var cj, eW, aS, eX, eY, aT, eZ, ck, e0, e1, cl, e2, aU, e3, e4, al int32
	var aV, e5, e6, e7, e8, cm, e9, fa, aa, H, fb, fc, aW, I, aX, J int32
	var cn, aY, ab, K, co, L, cp, aZ, cq, cr, cs, ct, cu, fd, cv, cw int32
	var cx, fe, ac, am, an, cy, a0, ff, N, cz, cA, a1, fg, cB, fh, a2 int32
	var cC, fi, cD, a3, fj, cE, cF, cG, cH, a4, fk, cI, fl, cJ, cK, cL int32
	var y, fm, cM, fn, cN, fo, fp, a5, fq, ad, ao, ap, cO, a6, fr, O int32
	var cP, cQ, a7, fs, cR, ft, a8, cS, fu, cT, a9, fv, cU, cV, cW, cX int32
	var ba, fw, cY, fx, cZ, c0, c1, z, fy, c2, fz, c3, fA, fB, aq, fC int32
	var P, bb, bc, fD, bd, ar, c4, Q, be, fE, bf, R, bg, bh, fF, bi int32
	var as, c5, S, bj, fG, bk, fH, fI, c6, c7, c8, fJ, A, fK, fL, fM int32
	var fN, fO, c9, da, db, dc, dd, de, fP, fQ, df, dg, dh, fR, B, fS int32
	var fT, fU, fV, fW, di, dj, bl, fX, dk, bm, fY, bn, fZ, f0, dl, f1 int32
	var f2, f3, dm, f4, f5, f6, at, dn, f7, ae, au, av, do, bo, f8, T int32
	var dp, dq, bp, f9, dr, ga, bq, ds, gb, dt, br, gc, du, dv, dw, dx int32
	var bs, gd, dy, ge, dz, dA, dB, C, gf, dC, gg, dD, gh, dE, bt, bu int32
	var gi, gj, dF, dG, bv, dH, dI, dJ, bw, bx, aw, dK, U, by, gk, bz int32
	var dL, bA, bB, bC, o, dM, gl, af, ax, ay, dN, bD, gm, V, dO, dP int32
	var bE, gn, dQ, gp, bF, dR, gq, dS, bG, gr, dT, dU, dV, dW, bH, gs int32
	var dX, gt, dY, dZ, d0, D, gu, d1, gv, d2, gw, gx, gy, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, gz, gA, ee, ef, eg, k, l, eh int32
	var ei, ej, ek, gB, gC, gD, az, bI, bJ, gE, gF, gG, gH, bK, el, gI int32
	var gJ, bL, gK, em, v, en, gL, gM, gN, gO, gP, gQ, gR, gS, bM int32
	var gT, gU, eo int64
	_ = fC
	j = l1
	W = 0
	ep = m.G0
	d = ep - 192
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	g = l0 - 948
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(aA) < uint32(bN) {
		goto W
	}
	ej = W
	ek = W
X:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	gC = gB | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(gC)
	if j == -1 {
		goto Y
	}
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(gD)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 305, d, 1)
	a = m.M
	b = m.StepsLeft
a:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	gS = gR | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(gS)
	bM = 0
u:
	m.G0 = d + 192
	m.StepsLeft = b
	return bM
k:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bK = Fn3179(m, gE, gF, gG, gH)
	a = m.M
	b = m.StepsLeft
	el = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = el
	if bK == el {
		goto a
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	gJ = gI | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(gJ)
	bL = 1
	gK = *(*int32)(unsafe.Add(a, uint32(g)+752))
	em = (gK + bL) & 3
	*(*int32)(unsafe.Add(a, uint32(g)+752)) = em
	v = g + em<<5 + 624
	eo = base.I64_extend_i32_u(er + (eq ^ -1) + aA)
	if j != 96 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*uint8)(unsafe.Add(a, uint32(v)+24)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = base.I64_extend_i32_u(gO+(gQ-gP))<<32 | eo
	bM = bL
	goto u
W:
	c = l0 + 8
	e = l0 + 4
	s = base.B2i32(j != 96)
	n = aA
	q = bN
	f = W
	h = W
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ag
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if j == X {
		goto ab
	}
	t = base.I32_extend8_s(X)
	if t < 0 {
		goto ac
	}
	if t == 92 {
		goto ad
	}
	switch X - 10 {
	case 0, 3:
		goto ae
	default:
	}
	if s|base.B2i32(t != 36) != 0 {
		at = X
		goto j
	}
	dm = 36
	if uint32(q) <= uint32(ag) {
		at = dm
		goto j
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if f4 != 123 {
		at = dm
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = n + 2
	az = 22
	bI = f
	bJ = h
	goto k
af:
	ej = k
	ek = l
	goto X
ab:
	az = 23
	bI = f
	bJ = h
	goto k
b:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(eh) < uint32(ei) {
		n = eh
		q = ei
		f = k
		h = l
		goto aa
	}
	goto af
ac:
	bO = 0
	aB = t & 255
	bP = t & 224
	if bP == 192 {
		goto ag
	}
	if aB&240 == 224 {
		goto ah
	}
	if aB&248 != 240 {
		goto ai
	}
	E = 3
	aC = 65536
	aD = 1
	aE = 7
v:
	es = *(*int32)(unsafe.Add(a, uint32(e)+96))
	u = *(*int32)(unsafe.Add(a, uint32(e)+100))
	bQ = es - u
	if uint32(E) <= uint32(bQ) {
		goto aj
	}
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = u - aG
	m.StepsLeft = b - 1
	Fn3299(m, e, t, (bQ+aG)&255, E+aG)
	a = m.M
	b = m.StepsLeft
	G = 0
h:
	if G == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if Y&-2 == 8232 {
		goto ak
	}
al:
	ex = m.G0
	w = ex - 16
	m.G0 = w
	b1 = Y - 1114112
	if uint32(b1) <= 4293918719 {
		goto am
	}
	ey = int32(uint32(Y)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(ey)
	b2 = Y&1023 | -9216
	b3 = w + 12
an:
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(b2)
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b4 == ez {
		goto ao
	}
	b6 = b4
ap:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = 1
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(w)+14)))
	*(*uint16)(unsafe.Add(a, uint32(eC+b6<<(uint(aN)%32)))) = uint16(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = eE + aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	if uint32(b1) < 4293918720 {
		ak = aN
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eF == aO {
		goto aq
	}
	b8 = aO
ar:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = 1
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	*(*uint16)(unsafe.Add(a, uint32(eI+b8<<(uint(aP)%32)))) = uint16(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eK + aP
	ak = aP
l:
	m.G0 = w + 16
	if ak == 0 {
		goto a
	}
	k = f
	l = h
	goto b
ai:
	et = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = et - 1
	m.StepsLeft = b - 1
	Fn3298(m, e, t)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto h
ag:
	E = 1
	aC = 128
	aD = bO
	aE = 31
	goto v
ah:
	E = 2
	aC = 2048
	aD = bO
	aE = 15
	goto v
m:
	if base.B2i32(ai&32736 != 864)&base.B2i32(uint32(aM) <= 1114111) == 0 {
		goto as
	}
	if uint32(F) < uint32(aC) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d+184))) = F
	G = 1
	goto h
au:
	bX = aJ << 6
	ai = aJ
	F = bX | bW&63
	aj = aK
	aM = bX
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aL - ah
	m.StepsLeft = b - 1
	Fn3300(m, e, ah)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto h
av:
	bS = aB & aE
	bT = bS << 6
	aH = bT | bR&63
	if bP == 192 {
		goto aw
	}
	aI = u + 2
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aI
	bU = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if -65 < bU {
		aL = aI
		ah = 3
		goto n
	}
	bV = aH << 6
	aJ = bV | bU&63
	if aD == 0 {
		goto ax
	}
	aK = u + 3
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aK
	bW = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if bW <= -65 {
		goto au
	}
	aL = aK
	ah = 4
	goto n
aj:
	aF = u + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aF
	bR = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if bR < -64 {
		goto av
	}
	aL = aF
	ah = 2
	goto n
aw:
	ai = bS
	F = aH
	aj = aF
	aM = bT
	goto m
ax:
	ai = aH
	F = aJ
	aj = aI
	aM = bV
	goto m
as:
	bY = E + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aj - bY
	if ai&131040 == 864 {
		goto ay
	}
	bZ = 8561246
az:
	m.StepsLeft = b - 1
	Fn3301(m, e, F, bY, bZ)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto h
ay:
	bZ = 8502864
	goto az
at:
	b0 = E + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aj - b0
	m.StepsLeft = b - 1
	Fn3301(m, e, F, b0, 8477703)
	a = m.M
	b = m.StepsLeft
	G = 0
	goto h
ak:
	m.StepsLeft = b - 1
	eu = Fn11132(m, e, 952)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		goto a
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	ew = ev & 253
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(ew)
	goto al
am:
	b2 = Y
	b3 = w + 14
	goto an
ao:
	b5 = 0
	m.StepsLeft = b - 1
	eA = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eA == b5 {
		ak = b5
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b6 = eB
	goto ap
aq:
	b7 = 0
	m.StepsLeft = b - 1
	eG = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eG == b7 {
		ak = b7
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = eH
	goto ar
w:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	gA = gz | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(gA)
	if j == 96 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, I, 243, d+96)
	a = m.M
	b = m.StepsLeft
	goto a
aB:
	if s == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, I, 243, d+48)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	if s == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, I, 243, d+80)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d3 = p + gx - gy - 2
	if s == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, d3, 243, d+112)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dM == gl {
		goto aF
	}
	d1 = dM
aG:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d2 = 1
	*(*uint16)(unsafe.Add(a, uint32(gv+d1<<(uint(d2)%32)))) = uint16(o)
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gw + d2
	k = f
	l = h
	goto b
o:
	aw = 255
	dK = bx | bw&aw
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	by = U - 48
	gk = base.B2i32(uint32(by&aw) < 10)
	if gk|base.B2i32(uint32((U-97)&aw) < 6) == 0 {
		goto aH
	}
	bz = dK << 4
	if uint32(by&aw) < 10 {
		bA = bz
		bB = by
		goto y
	}
	if uint32((U-65)&255) < 26 {
		dL = bz
		goto z
	}
	bA = bz
	bB = U - 87
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = n + 6
	if uint32(aq&255) < 10 {
		bC = aq
		goto A
	}
	if uint32((H-65)&255) <= 25 {
		goto aI
	}
	bC = H - 87
A:
	o = bC&255<<12 | (bA | bB&255)
	goto c
B:
	bw = Q - 55
	bx = dJ
	goto o
p:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dF = p + gi - gj - 2
	if s == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 8482838
	m.StepsLeft = b - 1
	Fn2623(m, l0, dF, 243, d+144)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = n + 4
	o = bu | bt&255
	goto c
C:
	bt = S - 55
	bu = dE
	goto q
j:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dn == f7 {
		goto aK
	}
	dC = dn
aL:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dD = 1
	*(*uint16)(unsafe.Add(a, uint32(gg+dC<<(uint(dD)%32)))) = uint16(at)
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gh + dD
	k = f
	l = h
	goto b
aM:
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(f6)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+16, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aN:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(f5)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+32, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ad:
	if uint32(q) <= uint32(ag) {
		goto aO
	}
	p = n + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	ca = base.I32_extend8_s(r)
	if ca < 0 {
		goto aP
	}
	switch r - 98 {
	case 0:
		o = 8
		goto c
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 21:
		goto aQ
	case 4:
		goto aR
	case 12:
		goto aS
	case 16:
		goto aT
	case 18:
		goto aU
	case 19:
		goto aV
	case 20:
		goto aW
	case 22:
		goto aX
	default:
	}
	switch r - 10 {
	case 0:
		goto D
	default:
	case 3:
		goto aY
	}
aQ:
	if r&120 != 48 {
		goto aZ
	}
	if uint32(q) <= uint32(p) {
		goto aN
	}
	c9 = 48
	da = ca - c9
	db = 255
	dc = 0
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	de = dd - c9
	if base.B2i32(da&db == dc)&base.B2i32(10 <= uint32(de&db)) == dc {
		goto a0
	}
a1:
	di = da & 255
	if dd&248 != 48 {
		o = di
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bl = dj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bl
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fX) <= uint32(bl) {
		goto aM
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = de&255 | di<<3
	if base.B2i32(dk&248 != 48)|base.B2i32(32 <= uint32(bm)) != 0 {
		o = bm
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dj + 2
	o = (dk-48)&255 | bm<<3
	goto c
aO:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	b9 = 1
	eM = eL | b9
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(eM)
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(eN)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+160, b9)
	a = m.M
	b = m.StepsLeft
	goto a
aP:
	aQ = 0
	eO = m.G0
	i = eO - 48
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l0 + 92
	cb = i + 47
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cb
	gT = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cb
	gU = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = gU
	m.StepsLeft = b - 1
	Fn3304(m, i+32, r, i+40, i+8, i, e, e, e)
	a = m.M
	b = m.StepsLeft
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if eP == aQ {
		aR = aQ
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if cc&-2 == 8232 {
		goto a2
	}
	cd = cc
a3:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = cd
	aR = 1
E:
	m.G0 = i + 48
	if aR == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if Z == 10 {
		k = f
		l = h
		goto b
	}
	eR = m.G0
	x = eR - 16
	m.G0 = x
	ce = Z - 1114112
	if uint32(ce) <= 4293918719 {
		goto a4
	}
	eS = int32(uint32(Z)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(eS)
	cf = Z&1023 | -9216
	cg = x + 12
a5:
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(cf)
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ch == eT {
		goto a6
	}
	cj = ch
a7:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = 1
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(x)+14)))
	*(*uint16)(unsafe.Add(a, uint32(eW+cj<<(uint(aS)%32)))) = uint16(eX)
	eY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = eY + aS
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	if uint32(ce) < 4293918720 {
		al = aS
		goto r
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eZ == aT {
		goto a8
	}
	cl = aT
a9:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = 1
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+12)))
	*(*uint16)(unsafe.Add(a, uint32(e2+cl<<(uint(aU)%32)))) = uint16(e3)
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e4 + aU
	al = aU
r:
	m.G0 = x + 16
	if al != 0 {
		k = f
		l = h
		goto b
	}
	goto a
a2:
	m.StepsLeft = b - 1
	eQ = Fn3283(m, e)
	a = m.M
	b = m.StepsLeft
	if eQ == 0 {
		aR = aQ
		goto E
	}
	cd = 10
	goto a3
a4:
	cf = Z
	cg = x + 14
	goto a5
a6:
	ci = 0
	m.StepsLeft = b - 1
	eU = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eU == ci {
		al = ci
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = eV
	goto a7
a8:
	ck = 0
	m.StepsLeft = b - 1
	e0 = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if e0 == ck {
		al = ck
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = e1
	goto a9
aX:
	if uint32(q-p) < 2 {
		goto p
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bg = R - 48
	bh = 255
	fF = base.B2i32(uint32(bg&bh) < 10)
	if fF|base.B2i32(uint32((R-97)&bh) < 6) == 0 {
		goto ba
	}
	if uint32(bg&bh) < 10 {
		bi = bg
		goto F
	}
	if 25 < uint32((R-65)&255) {
		goto bb
	}
bc:
	bi = R - 55
F:
	as = 255
	c5 = bi & as
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	bj = S - 48
	fG = base.B2i32(uint32(bj&as) < 10)
	if fG|base.B2i32(uint32((S-97)&as) < 6) == 0 {
		goto bd
	}
	bk = c5 << 4
	if uint32(bj&as) < 10 {
		bt = bj
		bu = bk
		goto q
	}
	if uint32((S-65)&255) < 26 {
		dE = bk
		goto C
	}
	bt = S - 87
	bu = bk
	goto q
aV:
	if uint32(q) <= uint32(p) {
		goto be
	}
	aa = n + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aa
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if H == 123 {
		goto bf
	}
	aq = H - 48
	fC = base.B2i32(uint32(aq&255) < 10)
	if uint32(aq&255) < 10 {
		goto G
	}
	switch H - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto G
	default:
		goto i
	}
D:
	m.StepsLeft = b - 1
	e7 = Fn11132(m, e, 952)
	a = m.M
	b = m.StepsLeft
	if e7 != 0 {
		k = f
		l = h
		goto b
	}
	goto a
aY:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+100))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if uint32(e5) <= uint32(aV) {
		goto H
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e6 != 10 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aV + 1
H:
	goto D
aW:
	o = 11
	goto c
aU:
	o = 9
	goto c
aT:
	o = 13
	goto c
aS:
	o = 10
	goto c
aR:
	o = 12
	goto c
be:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	cm = 1
	e9 = e8 | cm
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(e9)
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fa)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+128, cm)
	a = m.M
	b = m.StepsLeft
	goto a
bf:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aW = fb - fc + aa
	I = aW - 3
	if uint32(q) <= uint32(aa) {
		goto w
	}
	aX = n + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aX
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if J == 125 {
		goto aB
	}
	cn = J - 48
	if uint32(cn&255) < 10 {
		aY = cn
		goto s
	}
	switch J - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto bg
	default:
		d7 = aX
		goto x
	}
s:
	ab = aX
	K = aY & 255
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(ab) {
		goto w
	}
	co = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = co
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if L == 125 {
		goto bi
	}
	cp = L - 48
	if uint32(cp&255) < 10 {
		aZ = cp
		goto t
	}
	switch L - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto bj
	default:
	}
	d7 = ab + 1
	goto x
bg:
	if !(91 <= uint32(J)) {
		aY = J - 55
		goto s
	}
	aY = J - 87
	goto s
bi:
	cu = K - 1114112
	if uint32(cu) <= 4293918719 {
		goto bk
	}
	fd = int32(uint32(K)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+184)) = uint16(fd)
	cv = K&1023 | -9216
	cw = d + 190
bl:
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(cv)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cx == fe {
		goto bm
	}
	cM = cx
bn:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cN = 1
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+184)))
	*(*uint16)(unsafe.Add(a, uint32(fn+cM<<(uint(cN)%32)))) = uint16(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = fp + cN
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a5
	if uint32(cu) < 4293918720 {
		k = f
		l = h
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if fq == a5 {
		goto bo
	}
	c2 = a5
bp:
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c3 = 1
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+190)))
	*(*uint16)(unsafe.Add(a, uint32(fz+c2<<(uint(c3)%32)))) = uint16(fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fB + c3
	k = f
	l = h
	goto b
bq:
	if s == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8520197
	m.StepsLeft = b - 1
	Fn2623(m, l0, aW, 573, d - -64)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	cq = K << 4
	if uint32(cq) < 1114112 {
		ab = co
		K = cq | aZ&255
		goto bh
	}
	goto bq
bj:
	if !(uint32(L) <= 90) {
		aZ = L - 87
		goto t
	}
	aZ = L - 55
	goto t
br:
	cr = f & 255
	if cr != 0 {
		goto bs
	}
	cs = aW
bt:
	if cr != 0 {
		goto bu
	}
	ct = 3
bv:
	k = ct
	l = cs
	goto b
bs:
	cs = h
	goto bt
bu:
	ct = f
	goto bv
bk:
	cv = K
	cw = d + 184
	goto bl
bm:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == l0+24 {
		goto bw
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 0 {
		goto bx
	}
	if 536870911 < uint32(am) {
		goto by
	}
	an = 1
	cy = am << 2
	N = am<<(uint(an)%32) | base.B2i32(uint32(an) < uint32(an<<(uint(0-base.I32_clz(cy-an))%32)-cy))
I:
	if l0+24 == ac {
		goto bz
	}
	cF = 1
	cG = N << (uint(cF) % 32)
	m.StepsLeft = b - 1
	cH = Fn1064(m, ac, cG)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		cK = cH
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&1 == 0 {
		goto bA
	}
	cI = a4 & -2
	fl = *(*int32)(unsafe.Add(a, uint32(cI)+112))
	m.StepsLeft = b - 1
	cJ = Fn5610(m, fl, 2, cG, ac, cI)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		cK = cJ
		goto J
	}
	y = 0
d:
	if y == 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cM = fm
	goto bn
by:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&1 != 0 {
		goto bB
	}
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+74)) = uint8(ff)
	y = 0
	goto d
bw:
	N = 64
	goto I
bx:
	N = 1
	goto I
bB:
	m.StepsLeft = b - 1
	Fn6732(m, a0&-2)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto d
K:
	y = cL
	goto d
bz:
	cz = N << 1
	m.StepsLeft = b - 1
	cA = Fn1061(m, cz)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto bC
	}
	cD = ac
	a3 = cA
bD:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = fj << 1
	if cE != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a3
	y = 1
	goto d
bC:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&1 == 0 {
		goto bG
	}
	cB = a1 & -2
	fh = *(*int32)(unsafe.Add(a, uint32(cB)+112))
	a2 = 0
	m.StepsLeft = b - 1
	cC = Fn5610(m, fh, a2, cz, a2, cB)
	a = m.M
	b = m.StepsLeft
	if cC == a2 {
		cL = 0
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = fi
	a3 = cC
	goto bD
bG:
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+73)) = uint8(fg)
	y = 0
	goto d
bE:
	base.MemoryCopy(m, a3, cD, cE)
	goto bF
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cK
	cL = cF
	goto K
bA:
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(a4)+73)) = uint8(fk)
	y = 0
	goto d
bo:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad == l0+24 {
		goto bH
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao == 0 {
		goto bI
	}
	if 536870911 < uint32(ao) {
		goto bJ
	}
	ap = 1
	cO = ao << 2
	O = ao<<(uint(ap)%32) | base.B2i32(uint32(ap) < uint32(ap<<(uint(0-base.I32_clz(cO-ap))%32)-cO))
L:
	if l0+24 == ad {
		goto bK
	}
	cV = 1
	cW = O << (uint(cV) % 32)
	m.StepsLeft = b - 1
	cX = Fn1064(m, ad, cW)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		c0 = cX
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&1 == 0 {
		goto bL
	}
	cY = ba & -2
	fx = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	m.StepsLeft = b - 1
	cZ = Fn5610(m, fx, 2, cW, ad, cY)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		c0 = cZ
		goto M
	}
	z = 0
e:
	if z == 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c2 = fy
	goto bp
bJ:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&1 != 0 {
		goto bM
	}
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+74)) = uint8(fr)
	z = 0
	goto e
bH:
	O = 64
	goto L
bI:
	O = 1
	goto L
bM:
	m.StepsLeft = b - 1
	Fn6732(m, a6&-2)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto e
N:
	z = c1
	goto e
bK:
	cP = O << 1
	m.StepsLeft = b - 1
	cQ = Fn1061(m, cP)
	a = m.M
	b = m.StepsLeft
	if cQ == 0 {
		goto bN
	}
	cT = ad
	a9 = cQ
bO:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cU = fv << 1
	if cU != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	z = 1
	goto e
bN:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&1 == 0 {
		goto bR
	}
	cR = a7 & -2
	ft = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	a8 = 0
	m.StepsLeft = b - 1
	cS = Fn5610(m, ft, a8, cP, a8, cR)
	a = m.M
	b = m.StepsLeft
	if cS == a8 {
		c1 = 0
		goto N
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = fu
	a9 = cS
	goto bO
bR:
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+73)) = uint8(fs)
	z = 0
	goto e
bP:
	base.MemoryCopy(m, a9, cT, cU)
	goto bQ
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c0
	c1 = cV
	goto N
bL:
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+73)) = uint8(fw)
	z = 0
	goto e
G:
	if uint32(q-aa) < 3 {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bb = P - 48
	bc = 255
	fD = base.B2i32(uint32(bb&bc) < 10)
	if fD|base.B2i32(uint32((P-97)&bc) < 6) == 0 {
		goto bS
	}
	if uint32(bb&bc) < 10 {
		bd = bb
		goto O
	}
	if 25 < uint32((P-65)&255) {
		goto bT
	}
bU:
	bd = P - 55
O:
	ar = 255
	c4 = bd & ar
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	be = Q - 48
	fE = base.B2i32(uint32(be&ar) < 10)
	if fE|base.B2i32(uint32((Q-97)&ar) < 6) == 0 {
		goto bV
	}
	bf = c4 << 4
	if uint32(be&ar) < 10 {
		bw = be
		bx = bf
		goto o
	}
	if uint32((Q-65)&255) < 26 {
		dJ = bf
		goto B
	}
	bw = Q - 87
	bx = bf
	goto o
bT:
	bd = P - 87
	goto O
bS:
	if uint32((P-65)&255) < 6 {
		goto bU
	}
	goto i
bV:
	if 5 < uint32((Q-65)&255) {
		goto i
	}
	dJ = c4 << 4
	goto B
bb:
	bi = R - 87
	goto F
ba:
	if uint32((R-65)&255) < 6 {
		goto bc
	}
	goto p
bd:
	if 5 < uint32((S-65)&255) {
		goto p
	}
	dE = c5 << 4
	goto C
aZ:
	if r&126 != 56 {
		goto bW
	}
	if s == 0 {
		goto bX
	}
	fJ = m.G0
	A = fJ - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(fK)
	m.StepsLeft = b - 1
	fL = Fn2739(m, l0, A+4, 210, A+12)
	a = m.M
	b = m.StepsLeft
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if 3 <= uint32(fM) {
		goto bY
	}
	m.G0 = A + 16
	if fL == 0 {
		goto a
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	fO = fN | 24
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(fO)
	o = r
	goto c
bW:
	o = r
	goto c
bX:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c6 = f & 255
	if c6 != 0 {
		goto bZ
	}
	c7 = p + fH - fI - 2
b0:
	if c6 != 0 {
		goto b1
	}
	c8 = 5
b2:
	k = c8
	l = c7
	goto b
bZ:
	c7 = h
	goto b0
b1:
	c8 = f
	goto b2
bY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if s == 0 {
		goto b3
	}
	fR = m.G0
	B = fR - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	fS = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(fS)
	m.StepsLeft = b - 1
	fT = Fn2739(m, l0, B+4, 209, B+12)
	a = m.M
	b = m.StepsLeft
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if 3 <= uint32(fU) {
		goto b4
	}
	m.G0 = B + 16
	if fT == 0 {
		goto a
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	fW = fV&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(fW)
	goto a1
b3:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	df = f & 255
	if df != 0 {
		goto b5
	}
	dg = p + fP - fQ - 2
b6:
	if df != 0 {
		goto b7
	}
	dh = 4
b8:
	k = dh
	l = dg
	goto b
b5:
	dg = h
	goto b6
b7:
	dh = f
	goto b8
b4:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if j != 96 {
		goto b9
	}
	if t == 13 {
		goto ca
	}
	dl = X
cb:
	m.StepsLeft = b - 1
	f1 = Fn11132(m, e, 952)
	a = m.M
	b = m.StepsLeft
	if f1 == 0 {
		goto a
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	f3 = f2 & 253
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(f3)
	at = dl
	goto j
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = n
	fY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fY)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 306, d+176, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ca:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+100))
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if uint32(fZ) <= uint32(bn) {
		goto P
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if f0 != 10 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = bn + 1
P:
	dl = 10
	goto cb
aK:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae == l0+24 {
		goto cc
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au == 0 {
		goto cd
	}
	if 536870911 < uint32(au) {
		goto ce
	}
	av = 1
	do = au << 2
	T = au<<(uint(av)%32) | base.B2i32(uint32(av) < uint32(av<<(uint(0-base.I32_clz(do-av))%32)-do))
Q:
	if l0+24 == ae {
		goto cf
	}
	dv = 1
	dw = T << (uint(dv) % 32)
	m.StepsLeft = b - 1
	dx = Fn1064(m, ae, dw)
	a = m.M
	b = m.StepsLeft
	if dx != 0 {
		dA = dx
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs&1 == 0 {
		goto cg
	}
	dy = bs & -2
	ge = *(*int32)(unsafe.Add(a, uint32(dy)+112))
	m.StepsLeft = b - 1
	dz = Fn5610(m, ge, 2, dw, ae, dy)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		dA = dz
		goto R
	}
	C = 0
f:
	if C == 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dC = gf
	goto aL
ce:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo&1 != 0 {
		goto ch
	}
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(bo)+74)) = uint8(f8)
	C = 0
	goto f
cc:
	T = 64
	goto Q
cd:
	T = 1
	goto Q
ch:
	m.StepsLeft = b - 1
	Fn6732(m, bo&-2)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto f
S:
	C = dB
	goto f
cf:
	dp = T << 1
	m.StepsLeft = b - 1
	dq = Fn1061(m, dp)
	a = m.M
	b = m.StepsLeft
	if dq == 0 {
		goto ci
	}
	dt = ae
	br = dq
cj:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = gc << 1
	if du != 0 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	C = 1
	goto f
ci:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&1 == 0 {
		goto cm
	}
	dr = bp & -2
	ga = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	bq = 0
	m.StepsLeft = b - 1
	ds = Fn5610(m, ga, bq, dp, bq, dr)
	a = m.M
	b = m.StepsLeft
	if ds == bq {
		dB = 0
		goto S
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = gb
	br = ds
	goto cj
cm:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+73)) = uint8(f9)
	C = 0
	goto f
ck:
	base.MemoryCopy(m, br, dt, du)
	goto cl
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	dB = dv
	goto S
cg:
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+73)) = uint8(gd)
	C = 0
	goto f
aJ:
	dG = 1
	bv = f & 255
	if uint32(bv) <= uint32(dG) {
		goto cn
	}
	dH = bv
co:
	if bv != 0 {
		goto cp
	}
	dI = dF
cq:
	k = dH
	l = dI
	goto b
cn:
	dH = dG
	goto co
cp:
	dI = h
	goto cq
z:
	bA = dL
	bB = U - 55
	goto y
aH:
	if 5 < uint32((U-65)&255) {
		goto i
	}
	dL = dK << 4
	goto z
aI:
	bC = H - 55
	goto A
aF:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == l0+24 {
		goto cr
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax == 0 {
		goto cs
	}
	if 536870911 < uint32(ax) {
		goto ct
	}
	ay = 1
	dN = ax << 2
	V = ax<<(uint(ay)%32) | base.B2i32(uint32(ay) < uint32(ay<<(uint(0-base.I32_clz(dN-ay))%32)-dN))
T:
	if l0+24 == af {
		goto cu
	}
	dU = 1
	dV = V << (uint(dU) % 32)
	m.StepsLeft = b - 1
	dW = Fn1064(m, af, dV)
	a = m.M
	b = m.StepsLeft
	if dW != 0 {
		dZ = dW
		goto U
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH&1 == 0 {
		goto cv
	}
	dX = bH & -2
	gt = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	m.StepsLeft = b - 1
	dY = Fn5610(m, gt, 2, dV, af, dX)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		dZ = dY
		goto U
	}
	D = 0
g:
	if D == 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d1 = gu
	goto aG
ct:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&1 != 0 {
		goto cw
	}
	gm = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+74)) = uint8(gm)
	D = 0
	goto g
cr:
	V = 64
	goto T
cs:
	V = 1
	goto T
cw:
	m.StepsLeft = b - 1
	Fn6732(m, bD&-2)
	a = m.M
	b = m.StepsLeft
	D = 0
	goto g
V:
	D = d0
	goto g
cu:
	dO = V << 1
	m.StepsLeft = b - 1
	dP = Fn1061(m, dO)
	a = m.M
	b = m.StepsLeft
	if dP == 0 {
		goto cx
	}
	dS = af
	bG = dP
cy:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dT = gr << 1
	if dT != 0 {
		goto cz
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bG
	D = 1
	goto g
cx:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&1 == 0 {
		goto cB
	}
	dQ = bE & -2
	gp = *(*int32)(unsafe.Add(a, uint32(dQ)+112))
	bF = 0
	m.StepsLeft = b - 1
	dR = Fn5610(m, gp, bF, dO, bF, dQ)
	a = m.M
	b = m.StepsLeft
	if dR == bF {
		d0 = 0
		goto V
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = gq
	bG = dR
	goto cy
cB:
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+73)) = uint8(gn)
	D = 0
	goto g
cz:
	base.MemoryCopy(m, bG, dS, dT)
	goto cA
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dZ
	d0 = dU
	goto V
cv:
	gs = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+73)) = uint8(gs)
	D = 0
	goto g
aE:
	d4 = f & 255
	if d4 != 0 {
		goto cC
	}
	d5 = d3
cD:
	if d4 != 0 {
		goto cE
	}
	d6 = 2
cF:
	k = d6
	l = d5
	goto b
cC:
	d5 = h
	goto cD
cE:
	d6 = f
	goto cF
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d7 - 1
	d8 = f & 255
	if d8 != 0 {
		goto cG
	}
	d9 = I
cH:
	if d8 != 0 {
		goto cI
	}
	ea = 2
cJ:
	k = ea
	l = d9
	goto b
cG:
	d9 = h
	goto cH
cI:
	ea = f
	goto cJ
aC:
	eb = f & 255
	if eb != 0 {
		goto cK
	}
	ec = I
cL:
	if eb != 0 {
		goto cM
	}
	ed = 2
cN:
	k = ed
	l = ec
	goto b
cK:
	ec = h
	goto cL
cM:
	ed = f
	goto cN
aA:
	ee = f & 255
	if ee != 0 {
		goto cO
	}
	ef = I
cP:
	if ee != 0 {
		goto cQ
	}
	eg = 2
cR:
	k = eg
	l = ef
	goto b
cO:
	ef = h
	goto cP
cQ:
	eg = f
	goto cR
Y:
	az = 23
	bI = ej
	bJ = ek
	goto k
Z:
	en = 20
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(en)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(en)
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = base.I64_extend_i32_u(gL+(gN-gM))<<32 | eo
	bM = bL
	goto u
}
func Fn3343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, V, ej, d, g, ek, el, az, bK, c, e, q, l, p, f, h int32
	var af, W, r, bL, aA, bM, D, aB, aC, aD, em, s, bN, aE, bO, aF int32
	var bP, bQ, aG, aH, bR, bS, aI, aJ, bT, aK, ag, bU, ah, E, ai, aL int32
	var bV, bW, bX, en, F, X, eo, ep, eq, er, v, bY, es, bZ, b0, b1 int32
	var et, b2, eu, ev, b3, ew, aM, ex, ey, aN, ez, b4, eA, eB, b5, eC int32
	var aO, eD, eE, aj, eF, b6, eG, eH, o, t, b7, eI, Y, eJ, w, b8 int32
	var eK, b9, ca, cb, eL, cc, eM, eN, cd, eO, aP, eP, eQ, aQ, eR, ce int32
	var eS, eT, cf, eU, aR, eV, eW, ak, aS, eX, eY, eZ, e0, cg, e1, e2 int32
	var Z, G, e3, e4, aT, H, aU, I, ch, aV, aa, J, ci, K, cj, aW int32
	var ck, cl, cm, cn, co, e5, cp, cq, cr, e6, ab, al, am, cs, aX, e7 int32
	var L, ct, cu, aY, e8, cv, e9, aZ, cw, fa, cx, a0, fb, cy, cz, cA int32
	var cB, a1, fc, cC, fd, cD, cE, cF, x, fe, cG, ff, cH, fg, fh, a2 int32
	var fi, ac, an, ao, cI, a3, fj, N, cJ, cK, a4, fk, cL, fl, a5, cM int32
	var fm, cN, a6, fn, cO, cP, cQ, cR, a7, fo, cS, fp, cT, cU, cV, y int32
	var fq, cW, fr, cX, fs, ft, ap, fu, O, a8, a9, fv, ba, aq, cY, P int32
	var bb, fw, bc, Q, bd, be, fx, bf, ar, cZ, R, bg, fy, bh, fz, fA int32
	var c0, c1, c2, fB, z, fC, fD, fE, fF, fG, c3, c4, c5, c6, c7, c8 int32
	var fH, fI, c9, da, db, fJ, A, fK, fL, fM, fN, fO, dc, dd, bi, fP int32
	var de, bj, fQ, bk, fR, fS, df, fT, fU, fV, dg, fW, fX, fY, as, dh int32
	var fZ, ad, at, au, di, bl, f0, S, dj, dk, bm, f1, dl, f2, bn, dm int32
	var f3, dn, bo, f4, do, dp, dq, dr, bp, f5, ds, f6, dt, du, dv, B int32
	var f7, dw, f8, dx, f9, dy, bq, br, ga, gb, dz, dA, bs, dB, dC, dD int32
	var bt, bu, av, dE, T, bv, gc, bw, dF, bx, by, bz, n, dG, gd, ae int32
	var aw, ax, dH, bA, ge, U, dI, dJ, bB, gf, dK, gg, bC, dL, gh, dM int32
	var bD, gi, dN, dO, dP, dQ, bE, gj, dR, gk, dS, dT, dU, C, gl, dV int32
	var gm, dW, gn, gp, gq, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var gr, gs, d8, d9, ea, j, k, eb, ec, ed, ee, gt, gu, gv, ay, bF int32
	var bG, gw, gx, gy, gz, bH, ef, gA, gB, bI, gC, eg, u, eh, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, bJ int32
	var ei int64
	_ = fu
	i = l1
	V = 0
	ej = m.G0
	d = ej - 192
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	g = l0 - 936
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(az) < uint32(bK) {
		goto V
	}
	ed = V
	ee = V
W:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	gu = gt | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(gu)
	if i == -1 {
		goto X
	}
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(gv)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 305, d, 1)
	a = m.M
	b = m.StepsLeft
a:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	gK = gJ | 4
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(gK)
	bJ = 0
u:
	m.G0 = d + 192
	m.StepsLeft = b
	return bJ
k:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bH = Fn3179(m, gw, gx, gy, gz)
	a = m.M
	b = m.StepsLeft
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ef
	if bH == ef {
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	gB = gA | 2
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(gB)
	bI = 1
	gC = *(*int32)(unsafe.Add(a, uint32(g)+752))
	eg = (gC + bI) & 3
	*(*int32)(unsafe.Add(a, uint32(g)+752)) = eg
	u = g + eg<<5 + 624
	ei = base.I64_extend_i32_u(el + (ek ^ -1) + az)
	if i != 96 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ay)
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = base.I64_extend_i32_u(gG+(gI-gH))<<32 | ei
	bJ = bI
	goto u
V:
	c = l0 + 8
	e = l0 + 4
	q = base.B2i32(i != 96)
	l = az
	p = bK
	f = V
	h = V
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = af
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if i == W {
		goto aa
	}
	r = base.I32_extend8_s(W)
	if r < 0 {
		goto ab
	}
	if r == 92 {
		goto ac
	}
	switch W - 10 {
	case 0, 3:
		goto ad
	default:
	}
	if q|base.B2i32(r != 36) != 0 {
		as = W
		goto j
	}
	dg = 36
	if uint32(p) <= uint32(af) {
		as = dg
		goto j
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if fW != 123 {
		as = dg
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l + 2
	ay = 22
	bF = f
	bG = h
	goto k
ae:
	ed = j
	ee = k
	goto W
aa:
	ay = 23
	bF = f
	bG = h
	goto k
b:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(eb) < uint32(ec) {
		l = eb
		p = ec
		f = j
		h = k
		goto Z
	}
	goto ae
ab:
	bL = 0
	aA = r & 255
	bM = r & 224
	if bM == 192 {
		goto af
	}
	if aA&240 == 224 {
		goto ag
	}
	if aA&248 != 240 {
		goto ah
	}
	D = 3
	aB = 65536
	aC = 1
	aD = 7
v:
	em = *(*int32)(unsafe.Add(a, uint32(e)+96))
	s = *(*int32)(unsafe.Add(a, uint32(e)+100))
	bN = em - s
	if uint32(D) <= uint32(bN) {
		goto ai
	}
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = s - aF
	m.StepsLeft = b - 1
	Fn3307(m, e, r, (bN+aF)&255, D+aF)
	a = m.M
	b = m.StepsLeft
	F = 0
h:
	if F == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if X&-2 == 8232 {
		goto aj
	}
ak:
	er = m.G0
	v = er - 16
	m.G0 = v
	bY = X - 1114112
	if uint32(bY) <= 4293918719 {
		goto al
	}
	es = int32(uint32(X)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(es)
	bZ = X&1023 | -9216
	b0 = v + 12
am:
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(bZ)
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b1 == et {
		goto an
	}
	b3 = b1
ao:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = 1
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(v)+14)))
	*(*uint16)(unsafe.Add(a, uint32(ew+b3<<(uint(aM)%32)))) = uint16(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = ey + aM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	if uint32(bY) < 4293918720 {
		aj = aM
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ez == aN {
		goto ap
	}
	b5 = aN
aq:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = 1
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(v)+12)))
	*(*uint16)(unsafe.Add(a, uint32(eC+b5<<(uint(aO)%32)))) = uint16(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eE + aO
	aj = aO
l:
	m.G0 = v + 16
	if aj == 0 {
		goto a
	}
	j = f
	k = h
	goto b
ah:
	en = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = en - 1
	m.StepsLeft = b - 1
	Fn3306(m, e, r)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto h
af:
	D = 1
	aB = 128
	aC = bL
	aD = 31
	goto v
ag:
	D = 2
	aB = 2048
	aC = bL
	aD = 15
	goto v
m:
	if base.B2i32(ah&32736 != 864)&base.B2i32(uint32(aL) <= 1114111) == 0 {
		goto ar
	}
	if uint32(E) < uint32(aB) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d+184))) = E
	F = 1
	goto h
at:
	bU = aI << 6
	ah = aI
	E = bU | bT&63
	ai = aJ
	aL = bU
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aK - ag
	m.StepsLeft = b - 1
	Fn3308(m, e, ag)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto h
au:
	bP = aA & aD
	bQ = bP << 6
	aG = bQ | bO&63
	if bM == 192 {
		goto av
	}
	aH = s + 2
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aH
	bR = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if -65 < bR {
		aK = aH
		ag = 3
		goto n
	}
	bS = aG << 6
	aI = bS | bR&63
	if aC == 0 {
		goto aw
	}
	aJ = s + 3
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aJ
	bT = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	if bT <= -65 {
		goto at
	}
	aK = aJ
	ag = 4
	goto n
ai:
	aE = s + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aE
	bO = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if bO < -64 {
		goto au
	}
	aK = aE
	ag = 2
	goto n
av:
	ah = bP
	E = aG
	ai = aE
	aL = bQ
	goto m
aw:
	ah = aG
	E = aI
	ai = aH
	aL = bS
	goto m
ar:
	bV = D + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = ai - bV
	if ah&131040 == 864 {
		goto ax
	}
	bW = 8561246
ay:
	m.StepsLeft = b - 1
	Fn3309(m, e, E, bV, bW)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto h
ax:
	bW = 8502864
	goto ay
as:
	bX = D + 1
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = ai - bX
	m.StepsLeft = b - 1
	Fn3309(m, e, E, bX, 8477703)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto h
aj:
	m.StepsLeft = b - 1
	eo = Fn11132(m, e, 940)
	a = m.M
	b = m.StepsLeft
	if eo == 0 {
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	eq = ep & 253
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(eq)
	goto ak
al:
	bZ = X
	b0 = v + 14
	goto am
an:
	b2 = 0
	m.StepsLeft = b - 1
	eu = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eu == b2 {
		aj = b2
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b3 = ev
	goto ao
ap:
	b4 = 0
	m.StepsLeft = b - 1
	eA = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eA == b4 {
		aj = b4
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = eB
	goto aq
w:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	gs = gr | 1
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(gs)
	if i == 96 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, H, 243, d+96)
	a = m.M
	b = m.StepsLeft
	goto a
aA:
	if q == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, H, 243, d+48)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	if q == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, H, 243, d+80)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dX = o + gp - gq - 2
	if q == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8518779
	m.StepsLeft = b - 1
	Fn2623(m, l0, dX, 243, d+112)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dG == gd {
		goto aE
	}
	dV = dG
aF:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(gm+dV<<(uint(dW)%32)))) = uint16(n)
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gn + dW
	j = f
	k = h
	goto b
o:
	av = 255
	dE = bu | bt&av
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	bv = T - 48
	gc = base.B2i32(uint32(bv&av) < 10)
	if gc|base.B2i32(uint32((T-97)&av) < 6) == 0 {
		goto aG
	}
	bw = dE << 4
	if uint32(bv&av) < 10 {
		bx = bw
		by = bv
		goto y
	}
	if uint32((T-65)&255) < 26 {
		dF = bw
		goto z
	}
	bx = bw
	by = T - 87
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l + 6
	if uint32(ap&255) < 10 {
		bz = ap
		goto A
	}
	if uint32((G-65)&255) <= 25 {
		goto aH
	}
	bz = G - 87
A:
	n = bz&255<<12 | (bx | by&255)
	goto c
B:
	bt = P - 55
	bu = dD
	goto o
p:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dz = o + ga - gb - 2
	if q == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 8482838
	m.StepsLeft = b - 1
	Fn2623(m, l0, dz, 243, d+144)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l + 4
	n = br | bq&255
	goto c
C:
	bq = R - 55
	br = dy
	goto q
j:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dh == fZ {
		goto aJ
	}
	dw = dh
aK:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dx = 1
	*(*uint16)(unsafe.Add(a, uint32(f8+dw<<(uint(dx)%32)))) = uint16(as)
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f9 + dx
	j = f
	k = h
	goto b
aL:
	fY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fY)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+16, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aM:
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fX)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+32, 1)
	a = m.M
	b = m.StepsLeft
	goto a
ac:
	if uint32(p) <= uint32(af) {
		goto aN
	}
	o = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	b7 = base.I32_extend8_s(t)
	if b7 < 0 {
		goto aO
	}
	switch t - 98 {
	case 0:
		n = 8
		goto c
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 21:
		goto aP
	case 4:
		goto aQ
	case 12:
		goto aR
	case 16:
		goto aS
	case 18:
		goto aT
	case 19:
		goto aU
	case 20:
		goto aV
	case 22:
		goto aW
	default:
	}
	switch t - 10 {
	case 0:
		goto D
	default:
	case 3:
		goto aX
	}
aP:
	if t&120 != 48 {
		goto aY
	}
	if uint32(p) <= uint32(o) {
		goto aM
	}
	c3 = 48
	c4 = b7 - c3
	c5 = 255
	c6 = 0
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c8 = c7 - c3
	if base.B2i32(c4&c5 == c6)&base.B2i32(10 <= uint32(c8&c5)) == c6 {
		goto aZ
	}
a0:
	dc = c4 & 255
	if c7&248 != 48 {
		n = dc
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bi = dd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bi
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fP) <= uint32(bi) {
		goto aL
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = c8&255 | dc<<3
	if base.B2i32(de&248 != 48)|base.B2i32(32 <= uint32(bj)) != 0 {
		n = bj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dd + 2
	n = (de-48)&255 | bj<<3
	goto c
aN:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	b6 = 1
	eG = eF | b6
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(eG)
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(eH)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+160, b6)
	a = m.M
	b = m.StepsLeft
	goto a
aO:
	m.StepsLeft = b - 1
	eI = Fn3311(m, e, t, d+184)
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if Y == 10 {
		j = f
		k = h
		goto b
	}
	eJ = m.G0
	w = eJ - 16
	m.G0 = w
	b8 = Y - 1114112
	if uint32(b8) <= 4293918719 {
		goto a1
	}
	eK = int32(uint32(Y)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(eK)
	b9 = Y&1023 | -9216
	ca = w + 12
a2:
	*(*uint16)(unsafe.Add(a, uint32(ca))) = uint16(b9)
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cb == eL {
		goto a3
	}
	cd = cb
a4:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = 1
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(w)+14)))
	*(*uint16)(unsafe.Add(a, uint32(eO+cd<<(uint(aP)%32)))) = uint16(eP)
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = eQ + aP
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	if uint32(b8) < 4293918720 {
		ak = aP
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eR == aQ {
		goto a5
	}
	cf = aQ
a6:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = 1
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	*(*uint16)(unsafe.Add(a, uint32(eU+cf<<(uint(aR)%32)))) = uint16(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eW + aR
	ak = aR
r:
	m.G0 = w + 16
	if ak != 0 {
		j = f
		k = h
		goto b
	}
	goto a
a1:
	b9 = Y
	ca = w + 14
	goto a2
a3:
	cc = 0
	m.StepsLeft = b - 1
	eM = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eM == cc {
		ak = cc
		goto r
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cd = eN
	goto a4
a5:
	ce = 0
	m.StepsLeft = b - 1
	eS = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if eS == ce {
		ak = ce
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = eT
	goto a6
aW:
	if uint32(p-o) < 2 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bd = Q - 48
	be = 255
	fx = base.B2i32(uint32(bd&be) < 10)
	if fx|base.B2i32(uint32((Q-97)&be) < 6) == 0 {
		goto a7
	}
	if uint32(bd&be) < 10 {
		bf = bd
		goto E
	}
	if 25 < uint32((Q-65)&255) {
		goto a8
	}
a9:
	bf = Q - 55
E:
	ar = 255
	cZ = bf & ar
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	bg = R - 48
	fy = base.B2i32(uint32(bg&ar) < 10)
	if fy|base.B2i32(uint32((R-97)&ar) < 6) == 0 {
		goto ba
	}
	bh = cZ << 4
	if uint32(bg&ar) < 10 {
		bq = bg
		br = bh
		goto q
	}
	if uint32((R-65)&255) < 26 {
		dy = bh
		goto C
	}
	bq = R - 87
	br = bh
	goto q
aU:
	if uint32(p) <= uint32(o) {
		goto bb
	}
	Z = l + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Z
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if G == 123 {
		goto bc
	}
	ap = G - 48
	fu = base.B2i32(uint32(ap&255) < 10)
	if uint32(ap&255) < 10 {
		goto F
	}
	switch G - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto F
	default:
		goto i
	}
D:
	m.StepsLeft = b - 1
	eZ = Fn11132(m, e, 940)
	a = m.M
	b = m.StepsLeft
	if eZ != 0 {
		j = f
		k = h
		goto b
	}
	goto a
aX:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+100))
	eX = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if uint32(eX) <= uint32(aS) {
		goto G
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if eY != 10 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aS + 1
G:
	goto D
aV:
	n = 11
	goto c
aT:
	n = 9
	goto c
aS:
	n = 13
	goto c
aR:
	n = 10
	goto c
aQ:
	n = 12
	goto c
bb:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	cg = 1
	e1 = e0 | cg
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(e1)
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(e2)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 307, d+128, cg)
	a = m.M
	b = m.StepsLeft
	goto a
bc:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aT = e3 - e4 + Z
	H = aT - 3
	if uint32(p) <= uint32(Z) {
		goto w
	}
	aU = l + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aU
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if I == 125 {
		goto aA
	}
	ch = I - 48
	if uint32(ch&255) < 10 {
		aV = ch
		goto s
	}
	switch I - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto bd
	default:
		d1 = aU
		goto x
	}
s:
	aa = aU
	J = aV & 255
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(aa) {
		goto w
	}
	ci = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ci
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if K == 125 {
		goto bf
	}
	cj = K - 48
	if uint32(cj&255) < 10 {
		aW = cj
		goto t
	}
	switch K - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto bg
	default:
	}
	d1 = aa + 1
	goto x
bd:
	if !(91 <= uint32(I)) {
		aV = I - 55
		goto s
	}
	aV = I - 87
	goto s
bf:
	co = J - 1114112
	if uint32(co) <= 4293918719 {
		goto bh
	}
	e5 = int32(uint32(J)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+184)) = uint16(e5)
	cp = J&1023 | -9216
	cq = d + 190
bi:
	*(*uint16)(unsafe.Add(a, uint32(cq))) = uint16(cp)
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cr == e6 {
		goto bj
	}
	cG = cr
bk:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cH = 1
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+184)))
	*(*uint16)(unsafe.Add(a, uint32(ff+cG<<(uint(cH)%32)))) = uint16(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = fh + cH
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a2
	if uint32(co) < 4293918720 {
		j = f
		k = h
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if fi == a2 {
		goto bl
	}
	cW = a2
bm:
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cX = 1
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+190)))
	*(*uint16)(unsafe.Add(a, uint32(fr+cW<<(uint(cX)%32)))) = uint16(fs)
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ft + cX
	j = f
	k = h
	goto b
bn:
	if q == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 8520197
	m.StepsLeft = b - 1
	Fn2623(m, l0, aT, 573, d - -64)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	ck = J << 4
	if uint32(ck) < 1114112 {
		aa = ci
		J = ck | aW&255
		goto be
	}
	goto bn
bg:
	if !(uint32(K) <= 90) {
		aW = K - 87
		goto t
	}
	aW = K - 55
	goto t
bo:
	cl = f & 255
	if cl != 0 {
		goto bp
	}
	cm = aT
bq:
	if cl != 0 {
		goto br
	}
	cn = 3
bs:
	j = cn
	k = cm
	goto b
bp:
	cm = h
	goto bq
br:
	cn = f
	goto bs
bh:
	cp = J
	cq = d + 184
	goto bi
bj:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == l0+24 {
		goto bt
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al == 0 {
		goto bu
	}
	if 536870911 < uint32(al) {
		goto bv
	}
	am = 1
	cs = al << 2
	L = al<<(uint(am)%32) | base.B2i32(uint32(am) < uint32(am<<(uint(0-base.I32_clz(cs-am))%32)-cs))
H:
	if l0+24 == ab {
		goto bw
	}
	cz = 1
	cA = L << (uint(cz) % 32)
	m.StepsLeft = b - 1
	cB = Fn1064(m, ab, cA)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		cE = cB
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&1 == 0 {
		goto bx
	}
	cC = a1 & -2
	fd = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	m.StepsLeft = b - 1
	cD = Fn5610(m, fd, 2, cA, ab, cC)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		cE = cD
		goto I
	}
	x = 0
d:
	if x == 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cG = fe
	goto bk
bv:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&1 != 0 {
		goto by
	}
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+74)) = uint8(e7)
	x = 0
	goto d
bt:
	L = 64
	goto H
bu:
	L = 1
	goto H
by:
	m.StepsLeft = b - 1
	Fn6732(m, aX&-2)
	a = m.M
	b = m.StepsLeft
	x = 0
	goto d
J:
	x = cF
	goto d
bw:
	ct = L << 1
	m.StepsLeft = b - 1
	cu = Fn1061(m, ct)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto bz
	}
	cx = ab
	a0 = cu
bA:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cy = fb << 1
	if cy != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	x = 1
	goto d
bz:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&1 == 0 {
		goto bD
	}
	cv = aY & -2
	e9 = *(*int32)(unsafe.Add(a, uint32(cv)+112))
	aZ = 0
	m.StepsLeft = b - 1
	cw = Fn5610(m, e9, aZ, ct, aZ, cv)
	a = m.M
	b = m.StepsLeft
	if cw == aZ {
		cF = 0
		goto J
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = fa
	a0 = cw
	goto bA
bD:
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aY)+73)) = uint8(e8)
	x = 0
	goto d
bB:
	base.MemoryCopy(m, a0, cx, cy)
	goto bC
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cE
	cF = cz
	goto J
bx:
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+73)) = uint8(fc)
	x = 0
	goto d
bl:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == l0+24 {
		goto bE
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an == 0 {
		goto bF
	}
	if 536870911 < uint32(an) {
		goto bG
	}
	ao = 1
	cI = an << 2
	N = an<<(uint(ao)%32) | base.B2i32(uint32(ao) < uint32(ao<<(uint(0-base.I32_clz(cI-ao))%32)-cI))
K:
	if l0+24 == ac {
		goto bH
	}
	cP = 1
	cQ = N << (uint(cP) % 32)
	m.StepsLeft = b - 1
	cR = Fn1064(m, ac, cQ)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		cU = cR
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&1 == 0 {
		goto bI
	}
	cS = a7 & -2
	fp = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	m.StepsLeft = b - 1
	cT = Fn5610(m, fp, 2, cQ, ac, cS)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		cU = cT
		goto L
	}
	y = 0
e:
	if y == 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cW = fq
	goto bm
bG:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&1 != 0 {
		goto bJ
	}
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(a3)+74)) = uint8(fj)
	y = 0
	goto e
bE:
	N = 64
	goto K
bF:
	N = 1
	goto K
bJ:
	m.StepsLeft = b - 1
	Fn6732(m, a3&-2)
	a = m.M
	b = m.StepsLeft
	y = 0
	goto e
M:
	y = cV
	goto e
bH:
	cJ = N << 1
	m.StepsLeft = b - 1
	cK = Fn1061(m, cJ)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		goto bK
	}
	cN = ac
	a6 = cK
bL:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = fn << 1
	if cO != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	y = 1
	goto e
bK:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&1 == 0 {
		goto bO
	}
	cL = a4 & -2
	fl = *(*int32)(unsafe.Add(a, uint32(cL)+112))
	a5 = 0
	m.StepsLeft = b - 1
	cM = Fn5610(m, fl, a5, cJ, a5, cL)
	a = m.M
	b = m.StepsLeft
	if cM == a5 {
		cV = 0
		goto M
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = fm
	a6 = cM
	goto bL
bO:
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(a4)+73)) = uint8(fk)
	y = 0
	goto e
bM:
	base.MemoryCopy(m, a6, cN, cO)
	goto bN
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cU
	cV = cP
	goto M
bI:
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+73)) = uint8(fo)
	y = 0
	goto e
F:
	if uint32(p-Z) < 3 {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a8 = O - 48
	a9 = 255
	fv = base.B2i32(uint32(a8&a9) < 10)
	if fv|base.B2i32(uint32((O-97)&a9) < 6) == 0 {
		goto bP
	}
	if uint32(a8&a9) < 10 {
		ba = a8
		goto N
	}
	if 25 < uint32((O-65)&255) {
		goto bQ
	}
bR:
	ba = O - 55
N:
	aq = 255
	cY = ba & aq
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	bb = P - 48
	fw = base.B2i32(uint32(bb&aq) < 10)
	if fw|base.B2i32(uint32((P-97)&aq) < 6) == 0 {
		goto bS
	}
	bc = cY << 4
	if uint32(bb&aq) < 10 {
		bt = bb
		bu = bc
		goto o
	}
	if uint32((P-65)&255) < 26 {
		dD = bc
		goto B
	}
	bt = P - 87
	bu = bc
	goto o
bQ:
	ba = O - 87
	goto N
bP:
	if uint32((O-65)&255) < 6 {
		goto bR
	}
	goto i
bS:
	if 5 < uint32((P-65)&255) {
		goto i
	}
	dD = cY << 4
	goto B
a8:
	bf = Q - 87
	goto E
a7:
	if uint32((Q-65)&255) < 6 {
		goto a9
	}
	goto p
ba:
	if 5 < uint32((R-65)&255) {
		goto p
	}
	dy = cZ << 4
	goto C
aY:
	if t&126 != 56 {
		goto bT
	}
	if q == 0 {
		goto bU
	}
	fB = m.G0
	z = fB - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fC)
	m.StepsLeft = b - 1
	fD = Fn2739(m, l0, z+4, 210, z+12)
	a = m.M
	b = m.StepsLeft
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if 3 <= uint32(fE) {
		goto bV
	}
	m.G0 = z + 16
	if fD == 0 {
		goto a
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	fG = fF | 24
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(fG)
	n = t
	goto c
bT:
	n = t
	goto c
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c0 = f & 255
	if c0 != 0 {
		goto bW
	}
	c1 = o + fz - fA - 2
bX:
	if c0 != 0 {
		goto bY
	}
	c2 = 5
bZ:
	j = c2
	k = c1
	goto b
bW:
	c1 = h
	goto bX
bY:
	c2 = f
	goto bZ
bV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if q == 0 {
		goto b0
	}
	fJ = m.G0
	A = fJ - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(fK)
	m.StepsLeft = b - 1
	fL = Fn2739(m, l0, A+4, 209, A+12)
	a = m.M
	b = m.StepsLeft
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if 3 <= uint32(fM) {
		goto b1
	}
	m.G0 = A + 16
	if fL == 0 {
		goto a
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	fO = fN&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(fO)
	goto a0
b0:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c9 = f & 255
	if c9 != 0 {
		goto b2
	}
	da = o + fH - fI - 2
b3:
	if c9 != 0 {
		goto b4
	}
	db = 4
b5:
	j = db
	k = da
	goto b
b2:
	da = h
	goto b3
b4:
	db = f
	goto b5
b1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if i != 96 {
		goto b6
	}
	if r == 13 {
		goto b7
	}
	df = W
b8:
	m.StepsLeft = b - 1
	fT = Fn11132(m, e, 940)
	a = m.M
	b = m.StepsLeft
	if fT == 0 {
		goto a
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+764)))
	fV = fU & 253
	*(*uint8)(unsafe.Add(a, uint32(g)+764)) = uint8(fV)
	as = df
	goto j
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+186)) = uint8(fQ)
	*(*uint8)(unsafe.Add(a, uint32(d)+185)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+184)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d + 184
	m.StepsLeft = b - 1
	Fn11114(m, l0, 306, d+176, 1)
	a = m.M
	b = m.StepsLeft
	goto a
b7:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+100))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if uint32(fR) <= uint32(bk) {
		goto O
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if fS != 10 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = bk + 1
O:
	df = 10
	goto b8
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad == l0+24 {
		goto b9
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 0 {
		goto ca
	}
	if 536870911 < uint32(at) {
		goto cb
	}
	au = 1
	di = at << 2
	S = at<<(uint(au)%32) | base.B2i32(uint32(au) < uint32(au<<(uint(0-base.I32_clz(di-au))%32)-di))
P:
	if l0+24 == ad {
		goto cc
	}
	dp = 1
	dq = S << (uint(dp) % 32)
	m.StepsLeft = b - 1
	dr = Fn1064(m, ad, dq)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		du = dr
		goto Q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&1 == 0 {
		goto cd
	}
	ds = bp & -2
	f6 = *(*int32)(unsafe.Add(a, uint32(ds)+112))
	m.StepsLeft = b - 1
	dt = Fn5610(m, f6, 2, dq, ad, ds)
	a = m.M
	b = m.StepsLeft
	if dt != 0 {
		du = dt
		goto Q
	}
	B = 0
f:
	if B == 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dw = f7
	goto aK
cb:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl&1 != 0 {
		goto ce
	}
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+74)) = uint8(f0)
	B = 0
	goto f
b9:
	S = 64
	goto P
ca:
	S = 1
	goto P
ce:
	m.StepsLeft = b - 1
	Fn6732(m, bl&-2)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto f
R:
	B = dv
	goto f
cc:
	dj = S << 1
	m.StepsLeft = b - 1
	dk = Fn1061(m, dj)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto cf
	}
	dn = ad
	bo = dk
cg:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = f4 << 1
	if do != 0 {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bo
	B = 1
	goto f
cf:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&1 == 0 {
		goto cj
	}
	dl = bm & -2
	f2 = *(*int32)(unsafe.Add(a, uint32(dl)+112))
	bn = 0
	m.StepsLeft = b - 1
	dm = Fn5610(m, f2, bn, dj, bn, dl)
	a = m.M
	b = m.StepsLeft
	if dm == bn {
		dv = 0
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = f3
	bo = dm
	goto cg
cj:
	f1 = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+73)) = uint8(f1)
	B = 0
	goto f
ch:
	base.MemoryCopy(m, bo, dn, do)
	goto ci
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = du
	dv = dp
	goto R
cd:
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+73)) = uint8(f5)
	B = 0
	goto f
aI:
	dA = 1
	bs = f & 255
	if uint32(bs) <= uint32(dA) {
		goto ck
	}
	dB = bs
cl:
	if bs != 0 {
		goto cm
	}
	dC = dz
cn:
	j = dB
	k = dC
	goto b
ck:
	dB = dA
	goto cl
cm:
	dC = h
	goto cn
z:
	bx = dF
	by = T - 55
	goto y
aG:
	if 5 < uint32((T-65)&255) {
		goto i
	}
	dF = dE << 4
	goto z
aH:
	bz = G - 55
	goto A
aE:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae == l0+24 {
		goto co
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw == 0 {
		goto cp
	}
	if 536870911 < uint32(aw) {
		goto cq
	}
	ax = 1
	dH = aw << 2
	U = aw<<(uint(ax)%32) | base.B2i32(uint32(ax) < uint32(ax<<(uint(0-base.I32_clz(dH-ax))%32)-dH))
S:
	if l0+24 == ae {
		goto cr
	}
	dO = 1
	dP = U << (uint(dO) % 32)
	m.StepsLeft = b - 1
	dQ = Fn1064(m, ae, dP)
	a = m.M
	b = m.StepsLeft
	if dQ != 0 {
		dT = dQ
		goto T
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&1 == 0 {
		goto cs
	}
	dR = bE & -2
	gk = *(*int32)(unsafe.Add(a, uint32(dR)+112))
	m.StepsLeft = b - 1
	dS = Fn5610(m, gk, 2, dP, ae, dR)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		dT = dS
		goto T
	}
	C = 0
g:
	if C == 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dV = gl
	goto aF
cq:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA&1 != 0 {
		goto ct
	}
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+74)) = uint8(ge)
	C = 0
	goto g
co:
	U = 64
	goto S
cp:
	U = 1
	goto S
ct:
	m.StepsLeft = b - 1
	Fn6732(m, bA&-2)
	a = m.M
	b = m.StepsLeft
	C = 0
	goto g
U:
	C = dU
	goto g
cr:
	dI = U << 1
	m.StepsLeft = b - 1
	dJ = Fn1061(m, dI)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto cu
	}
	dM = ae
	bD = dJ
cv:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dN = gi << 1
	if dN != 0 {
		goto cw
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bD
	C = 1
	goto g
cu:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB&1 == 0 {
		goto cy
	}
	dK = bB & -2
	gg = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	bC = 0
	m.StepsLeft = b - 1
	dL = Fn5610(m, gg, bC, dI, bC, dK)
	a = m.M
	b = m.StepsLeft
	if dL == bC {
		dU = 0
		goto U
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = gh
	bD = dL
	goto cv
cy:
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+73)) = uint8(gf)
	C = 0
	goto g
cw:
	base.MemoryCopy(m, bD, dM, dN)
	goto cx
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dT
	dU = dO
	goto U
cs:
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+73)) = uint8(gj)
	C = 0
	goto g
aD:
	dY = f & 255
	if dY != 0 {
		goto cz
	}
	dZ = dX
cA:
	if dY != 0 {
		goto cB
	}
	d0 = 2
cC:
	j = d0
	k = dZ
	goto b
cz:
	dZ = h
	goto cA
cB:
	d0 = f
	goto cC
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d1 - 1
	d2 = f & 255
	if d2 != 0 {
		goto cD
	}
	d3 = H
cE:
	if d2 != 0 {
		goto cF
	}
	d4 = 2
cG:
	j = d4
	k = d3
	goto b
cD:
	d3 = h
	goto cE
cF:
	d4 = f
	goto cG
aB:
	d5 = f & 255
	if d5 != 0 {
		goto cH
	}
	d6 = H
cI:
	if d5 != 0 {
		goto cJ
	}
	d7 = 2
cK:
	j = d7
	k = d6
	goto b
cH:
	d6 = h
	goto cI
cJ:
	d7 = f
	goto cK
az:
	d8 = f & 255
	if d8 != 0 {
		goto cL
	}
	d9 = H
cM:
	if d8 != 0 {
		goto cN
	}
	ea = 2
cO:
	j = ea
	k = d9
	goto b
cL:
	d9 = h
	goto cM
cN:
	ea = f
	goto cO
X:
	ay = 23
	bF = ed
	bG = ee
	goto k
Y:
	eh = 20
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(eh)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(eh)
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = base.I64_extend_i32_u(gD+(gF-gE))<<32 | ei
	bJ = bI
	goto u
}
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	o := m.StepsLeft
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	a := m.M
	var a8, a9, i, ba, bb, ac, bc, b, c, f, bd, be, bf, bg, bh, t int32
	var z, ad, ae, af, j, e, k, A, ag, B, ah, C, ai, D, aj, E int32
	var ak, F, al, am, an, l, u, ao, g, ap, bi, bj, bk, bl, bm, aq int32
	var ar, bn, bo, bp, bq, as, br, bs, G, at, v, p, bt, bu, bv, bw int32
	var au, av, H, bx, by, I, aw, bz, bA, bB, n, bC, ax, ay, bD, az int32
	var aA, bE, w, bF int32
	var d, J, aB, h, q, aC, aD, bG, bH, bI, bJ, K, bK, aE, aF, L int64
	var aG, bL, aH, aI, N, aJ int64
	var bM, bN, O, P, Q, aK, aL, r, aM, bO, aN, aO, aP, x, aQ, bP float64
	var bQ, aR, bR, aS, aT, aU, aV, aW, aX, R, aY, aZ, bS, a0, a1, y float64
	var S, T, a2, a3, U, bT, bU, V, W, X, a4, a5, s, Y, Z, aa float64
	var a6, a7, ab float64
	_ = bf
	a8 = l2
	a9 = m.G0
	i = a9 - 32
	m.G0 = i
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+3444))
	if ba != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(l1)+3440))
		ac = *(*int32)(unsafe.Add(a, uint32(bb)))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+28)))
		if 5 <= uint32(bc) {
			*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			d = 0
			*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d
			*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(a8)
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
			*(*int32)(unsafe.Add(a, uint32(l0))) = l1
			*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d
			J = -1
			*(*int64)(unsafe.Add(a, uint32(l0)+88)) = J
			*(*int64)(unsafe.Add(a, uint32(l0)+76)) = d
			aB = 4294967295
			*(*int64)(unsafe.Add(a, uint32(l0)+68)) = aB
			*(*int64)(unsafe.Add(a, uint32(l0)+60)) = J
			*(*int64)(unsafe.Add(a, uint32(l0)+52)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+44)) = aB
			*(*int64)(unsafe.Add(a, uint32(l0)+36)) = J
			*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 117440512
			h = 27
			*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h
			b = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+104)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+152)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+144)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+136)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+128)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+120)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+168)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+184)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+192)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+200)) = d
			c = l0 + 208
			f = 25953020
			*(*int32)(unsafe.Add(a, uint32(c)+360)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+356)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+352)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+348)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+344)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+340)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+332)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+328)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+324)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+320)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+316)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+312)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+308)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+304)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+300)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+296)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+292)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+288)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+284)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+280)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+276)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+272)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+268)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+264)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+260)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+256)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+252)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+248)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+244)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+240)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+236)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+232)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+228)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+224)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+220)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+216)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+212)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+208)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+204)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+200)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+196)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+192)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+188)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+184)) = f
			*(*int64)(unsafe.Add(a, uint32(c)+176)) = d
			*(*int32)(unsafe.Add(a, uint32(c))) = l0
			base.MemoryFill(m, l0+572, b, int32(372))
			bd = 4
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+4)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+8)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+12)), uint32(b))
			be = 16
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+16)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+20)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+24)), uint32(b))
			bf = 28
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+28)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+32)), uint32(b))
			bg = 36
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+36)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+40)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+44)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+48)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+52)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+56)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+60)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+64)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+68)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+72)), uint32(b))
			bh = 76
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+76)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+80)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+84)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+88)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+92)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+96)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+100)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+104)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+108)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+112)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+116)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+120)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+124)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+128)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+132)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+136)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+140)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+144)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+148)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+152)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+156)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+160)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+164)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+168)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+172)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+176)), uint32(b))
			atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+180)), uint32(b))
			*(*int32)(unsafe.Add(a, uint32(l0)+1000)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+992)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+984)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+976)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+968)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+960)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+952)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+944)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = l1 + 832
			*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = l0
			base.MemoryFill(m, l0+1012, b, int32(283))
			*(*int64)(unsafe.Add(a, uint32(l0)+1296)) = d
			t = 1
			*(*uint8)(unsafe.Add(a, uint32(l0)+1295)) = uint8(t)
			*(*int32)(unsafe.Add(a, uint32(l0)+1303)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1404)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1316)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1307)) = 16843009
			*(*int64)(unsafe.Add(a, uint32(l0)+1324)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1336)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1344)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1360)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1368)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1376)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1384)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1392)) = d
			z = 1073741823
			*(*int32)(unsafe.Add(a, uint32(l0)+1412)) = z
			*(*int64)(unsafe.Add(a, uint32(l0)+1416)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1424)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1432)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1440)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1436)) = z
			*(*int64)(unsafe.Add(a, uint32(l0)+1448)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1464)) = d
			q = 4611686014132420608
			*(*int64)(unsafe.Add(a, uint32(l0)+1456)) = q
			*(*int64)(unsafe.Add(a, uint32(l0)+1472)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1488)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1480)) = q
			*(*int64)(unsafe.Add(a, uint32(l0)+1496)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1504)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1512)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1520)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1528)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1536)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1552)) = q
			*(*int32)(unsafe.Add(a, uint32(l0)+1576)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1568)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1560)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1580)) = z
			*(*int64)(unsafe.Add(a, uint32(l0)+1592)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1584)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1600)) = q
			*(*int64)(unsafe.Add(a, uint32(l0)+1616)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1608)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1624)) = q
			base.MemoryFill(m, l0+1632, b, bh)
			ad = 268435456
			*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = ad
			*(*int32)(unsafe.Add(a, uint32(l0)+1444)) = ad
			ae = 536870912
			*(*int32)(unsafe.Add(a, uint32(l0)+1612)) = ae
			*(*int32)(unsafe.Add(a, uint32(l0)+1468)) = ae
			af = 805306368
			*(*int32)(unsafe.Add(a, uint32(l0)+1636)) = af
			*(*int32)(unsafe.Add(a, uint32(l0)+1492)) = af
			*(*int32)(unsafe.Add(a, uint32(l0)+1756)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+1728)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1720)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1712)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+1532)) = -1610612737
			*(*int32)(unsafe.Add(a, uint32(l0)+1524)) = t
			*(*int32)(unsafe.Add(a, uint32(l0)+1508)) = 1610612735
			*(*int32)(unsafe.Add(a, uint32(l0)+1544)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1568)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1424)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1592)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1448)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1616)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1472)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1496)) = l0
			*(*int64)(unsafe.Add(a, uint32(l0)+1744)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1736)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1760)) = t
			*(*int32)(unsafe.Add(a, uint32(l0)+1752)) = l0 + 1764
			*(*int64)(unsafe.Add(a, uint32(l0)+1776)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+1792)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1784)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1808)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1804)) = bd
			j = l0 + 1816
			*(*int32)(unsafe.Add(a, uint32(l0)+1816)) = j
			*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = j
			*(*int64)(unsafe.Add(a, uint32(l0)+1832)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+1848)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1840)) = d
			*(*uint8)(unsafe.Add(a, uint32(l0)+1824)) = uint8(t)
			*(*int32)(unsafe.Add(a, uint32(l0)+1768)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1800)) = l0
			*(*int32)(unsafe.Add(a, uint32(l0)+1920)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1912)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1904)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+1888)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1872)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1864)) = h
			*(*int64)(unsafe.Add(a, uint32(l0)+1968)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1960)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1952)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1944)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1936)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1928)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+1984)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+1992)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+1976)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = l0
			e = l0 + 2000
			*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(b)
			k = 25457524
			*(*int32)(unsafe.Add(a, uint32(e))) = k
			A = l0 + 2004
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
			ag = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
			*(*int32)(unsafe.Add(a, uint32(ag))) = A
			*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = A
			*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(b)
			B = l0 + 2052
			*(*int32)(unsafe.Add(a, uint32(e)+56)) = B
			*(*int32)(unsafe.Add(a, uint32(e)+40)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+32)) = b
			*(*int64)(unsafe.Add(a, uint32(e)+24)) = d
			*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
			*(*int32)(unsafe.Add(a, uint32(e))) = 25488720
			*(*int32)(unsafe.Add(a, uint32(e)+52)) = j
			*(*int32)(unsafe.Add(a, uint32(e)+48)) = k
			ah = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
			*(*int32)(unsafe.Add(a, uint32(e)+56)) = ah
			*(*int32)(unsafe.Add(a, uint32(ah))) = B
			*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = B
			*(*uint8)(unsafe.Add(a, uint32(e)+108)) = uint8(b)
			C = l0 + 2100
			*(*int32)(unsafe.Add(a, uint32(e)+104)) = C
			*(*int32)(unsafe.Add(a, uint32(e)+88)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+80)) = b
			*(*int64)(unsafe.Add(a, uint32(e)+72)) = d
			*(*int64)(unsafe.Add(a, uint32(e)+64)) = h
			*(*int32)(unsafe.Add(a, uint32(e)+48)) = 25488752
			*(*int32)(unsafe.Add(a, uint32(e)+100)) = j
			*(*int32)(unsafe.Add(a, uint32(e)+96)) = k
			ai = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
			*(*int32)(unsafe.Add(a, uint32(e)+104)) = ai
			*(*int32)(unsafe.Add(a, uint32(ai))) = C
			*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = C
			*(*uint8)(unsafe.Add(a, uint32(e)+156)) = uint8(b)
			D = l0 + 2148
			*(*int32)(unsafe.Add(a, uint32(e)+152)) = D
			*(*int32)(unsafe.Add(a, uint32(e)+136)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+128)) = b
			*(*int64)(unsafe.Add(a, uint32(e)+120)) = d
			*(*int64)(unsafe.Add(a, uint32(e)+112)) = h
			*(*int32)(unsafe.Add(a, uint32(e)+96)) = 25488784
			*(*int32)(unsafe.Add(a, uint32(e)+148)) = j
			*(*int32)(unsafe.Add(a, uint32(e)+144)) = k
			aj = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
			*(*int32)(unsafe.Add(a, uint32(e)+152)) = aj
			*(*int32)(unsafe.Add(a, uint32(aj))) = D
			*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = D
			*(*uint8)(unsafe.Add(a, uint32(e)+204)) = uint8(b)
			E = l0 + 2196
			*(*int32)(unsafe.Add(a, uint32(e)+200)) = E
			*(*int32)(unsafe.Add(a, uint32(e)+184)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+176)) = b
			*(*int64)(unsafe.Add(a, uint32(e)+168)) = d
			*(*int64)(unsafe.Add(a, uint32(e)+160)) = h
			*(*int32)(unsafe.Add(a, uint32(e)+144)) = 25488816
			*(*int32)(unsafe.Add(a, uint32(e)+196)) = j
			*(*int32)(unsafe.Add(a, uint32(e)+192)) = k
			ak = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
			*(*int32)(unsafe.Add(a, uint32(e)+200)) = ak
			*(*int32)(unsafe.Add(a, uint32(ak))) = E
			*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = E
			*(*uint8)(unsafe.Add(a, uint32(e)+252)) = uint8(b)
			F = l0 + 2244
			*(*int32)(unsafe.Add(a, uint32(e)+248)) = F
			*(*int32)(unsafe.Add(a, uint32(e)+232)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+224)) = b
			*(*int64)(unsafe.Add(a, uint32(e)+216)) = d
			*(*int64)(unsafe.Add(a, uint32(e)+208)) = h
			*(*int32)(unsafe.Add(a, uint32(e)+192)) = 25488848
			*(*int32)(unsafe.Add(a, uint32(e)+244)) = j
			*(*int32)(unsafe.Add(a, uint32(e)+240)) = k
			al = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
			*(*int32)(unsafe.Add(a, uint32(e)+248)) = al
			*(*int32)(unsafe.Add(a, uint32(al))) = F
			*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = F
			*(*int32)(unsafe.Add(a, uint32(e)+296)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+280)) = b
			*(*int32)(unsafe.Add(a, uint32(e)+272)) = b
			*(*int64)(unsafe.Add(a, uint32(e)+264)) = d
			*(*int64)(unsafe.Add(a, uint32(e)+256)) = h
			*(*int32)(unsafe.Add(a, uint32(e)+240)) = 25488880
			*(*uint16)(unsafe.Add(a, uint32(e)+300)) = uint16(b)
			aC = 4
			*(*int64)(unsafe.Add(a, uint32(e)+288)) = aC
			*(*int64)(unsafe.Add(a, uint32(l0)+2324)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+2304)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+2312)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+2319)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+2384)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+2368)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+2360)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+2352)) = h
			aD = 4294967296
			*(*int64)(unsafe.Add(a, uint32(l0)+2332)) = aD
			*(*int64)(unsafe.Add(a, uint32(l0)+2392)) = aD
			*(*int64)(unsafe.Add(a, uint32(l0)+2376)) = aC
			*(*uint8)(unsafe.Add(a, uint32(l0)+2460)) = uint8(b)
			*(*int32)(unsafe.Add(a, uint32(l0)+2388)) = l0 + 2400
			*(*int32)(unsafe.Add(a, uint32(l0)+2452)) = j
			am = *(*int32)(unsafe.Add(a, uint32(l0)+1820))
			*(*int32)(unsafe.Add(a, uint32(l0)+2456)) = am
			*(*int32)(unsafe.Add(a, uint32(l0)+2344)) = l0
			an = l0 + 2452
			*(*int32)(unsafe.Add(a, uint32(am))) = an
			*(*int32)(unsafe.Add(a, uint32(l0)+2488)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+2480)) = b
			*(*int64)(unsafe.Add(a, uint32(l0)+2472)) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+2464)) = h
			*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = 25516992
			*(*int32)(unsafe.Add(a, uint32(l0)+1820)) = an
			l = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+28))))
			bG = *(*int64)(unsafe.Add(a, uint32(l0)+152))
			*(*int64)(unsafe.Add(a, uint32(i)+24)) = bG
			bH = *(*int64)(unsafe.Add(a, uint32(l0)+144))
			*(*int64)(unsafe.Add(a, uint32(i)+16)) = bH
			bI = *(*int64)(unsafe.Add(a, uint32(l0)+120))
			*(*int64)(unsafe.Add(a, uint32(i))) = bI
			bJ = *(*int64)(unsafe.Add(a, uint32(l0)+128))
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = bJ
			u = l0 + bg
			ao = i + be
			g = l1 + 3504
			ap = l1 + 3664
			bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+104)))
			if bi == b {
				if uint32(l) <= 1048575 {
					bM = *(*float64)(unsafe.Add(a, uint32(g)+48))
					r = bM
				} else {
					bj = 0
					bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
					if bk == bj {
						bN = *(*float64)(unsafe.Add(a, uint32(g)+48))
						r = bN
					} else {
						O = *(*float64)(unsafe.Add(a, uint32(g)+56))
						P = base.F64_convert_i32_u(l)
						bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
						Q = base.F64_convert_i32_u(bl)
						if base.F64_lt(P, Q) != 0 {
							r = O
						} else {
							aK = *(*float64)(unsafe.Add(a, uint32(g)+64))
							bm = *(*int32)(unsafe.Add(a, uint32(g)+20))
							aL = base.F64_convert_i32_u(bm)
							if base.F64_lt(P, aL) == 0 {
								r = aK
							} else {
								r = base.F64_add(O, base.F64_mul(base.F64_sub(aK, O), base.F64_div(base.F64_sub(P, Q), base.F64_sub(aL, Q))))
							}
						}
					}
				}
				aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
				if uint32(aq) < uint32(l) {
					ar = l
				} else {
					ar = aq
				}
				aM = base.F64_mul(r, base.F64_convert_i32_u(ar))
				bn = *(*int32)(unsafe.Add(a, uint32(g)))
				bO = *(*float64)(unsafe.Add(a, uint32(g)+32))
				aN = base.F64_div(base.F64_convert_i32_u(bn), bO)
				if base.F64_gt(aN, aM) != 0 {
					aO = aM
				} else {
					aO = aN
				}
				y = base.F64_convert_i32_u(l)
				K = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aO))
			} else {
				aP = base.F64_convert_i32_u(l)
				x = base.F64_mul(aP, float64(9.5367431640625e-07))
				aQ = base.F64_mul(x, float64(3))
				bP = *(*float64)(unsafe.Add(a, uint32(g)+112))
				bQ = *(*float64)(unsafe.Add(a, uint32(ao)))
				bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
				if bo != 0 {
					aR = bQ
				} else {
					aR = float64(0)
				}
				bR = *(*float64)(unsafe.Add(a, uint32(i)))
				bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
				if bp != 0 {
					aS = bR
				} else {
					aS = float64(200)
				}
				aT = base.F64_mul(bP, base.F64_sqrt(base.F64_mul(base.F64_add(x, float64(5)), base.F64_div(aR, aS))))
				if base.F64_lt(aQ, aT) != 0 {
					aU = aQ
				} else {
					aU = aT
				}
				aV = base.F64_add(x, aU)
				aW = base.F64_add(x, float64(3))
				aX = float64(10)
				if base.F64_gt(aW, aX) != 0 {
					R = aW
				} else {
					R = aX
				}
				if base.F64_lt(R, aV) != 0 {
					aY = aV
				} else {
					aY = R
				}
				aZ = base.F64_mul(aY, float64(1.048576e+06))
				bq = *(*int32)(unsafe.Add(a, uint32(g)))
				bS = *(*float64)(unsafe.Add(a, uint32(g)+32))
				a0 = base.F64_div(base.F64_convert_i32_u(bq), bS)
				if base.F64_lt(aZ, a0) != 0 {
					a1 = aZ
				} else {
					a1 = a0
				}
				y = aP
				K = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(a1))
			}
			as = base.I32_wrap_i64(K)
			*(*int32)(unsafe.Add(a, uint32(u))) = as
			bK = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
			aE = K + bK
			S = *(*float64)(unsafe.Add(a, uint32(g)+24))
			br = *(*int32)(unsafe.Add(a, uint32(g)+16))
			T = base.F64_convert_i32_u(br)
			if base.F64_lt(y, T) != 0 {
				U = S
			} else {
				a2 = *(*float64)(unsafe.Add(a, uint32(g)+32))
				bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
				a3 = base.F64_convert_i32_u(bs)
				if base.F64_lt(y, a3) == 0 {
					U = a2
				} else {
					U = base.F64_add(S, base.F64_mul(base.F64_sub(a2, S), base.F64_div(base.F64_sub(y, T), base.F64_sub(a3, T))))
				}
			}
			aF = base.I64_trunc_sat_f64_u(base.F64_mul(U, base.F64_convert_i32_u(as)))
			if uint64(aF) < uint64(aE) {
				L = aE
			} else {
				L = aF
			}
			if 4294967295 <= uint64(L) {
				aG = 4294967295
			} else {
				aG = L
			}
			G = base.I32_wrap_i64(aG)
			*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
			at = *(*int32)(unsafe.Add(a, uint32(u)+8))
			if base.B2i32(at == -1)|base.B2i32(uint32(at) <= uint32(G)) == 0 {
				*(*int32)(unsafe.Add(a, uint32(u)+8)) = G
			} else {
			}
			v = l0 + 60
			p = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+56))))
			if uint32(p) <= 1048575 {
				bT = *(*float64)(unsafe.Add(a, uint32(g)+48))
				s = bT
			} else {
				bt = 0
				bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
				if bu == bt {
					bU = *(*float64)(unsafe.Add(a, uint32(g)+48))
					s = bU
				} else {
					V = *(*float64)(unsafe.Add(a, uint32(g)+56))
					W = base.F64_convert_i32_u(p)
					bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
					X = base.F64_convert_i32_u(bv)
					if base.F64_lt(W, X) != 0 {
						s = V
					} else {
						a4 = *(*float64)(unsafe.Add(a, uint32(g)+64))
						bw = *(*int32)(unsafe.Add(a, uint32(g)+20))
						a5 = base.F64_convert_i32_u(bw)
						if base.F64_lt(W, a5) == 0 {
							s = a4
						} else {
							s = base.F64_add(V, base.F64_mul(base.F64_sub(a4, V), base.F64_div(base.F64_sub(W, X), base.F64_sub(a5, X))))
						}
					}
				}
			}
			au = *(*int32)(unsafe.Add(a, uint32(g)+72))
			if uint32(au) < uint32(p) {
				av = p
			} else {
				av = au
			}
			H = base.I32_trunc_sat_f64_u(base.F64_mul(s, base.F64_convert_i32_u(av)))
			*(*int32)(unsafe.Add(a, uint32(v))) = H
			bL = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
			aH = bL + base.I64_extend_i32_u(H)
			Y = *(*float64)(unsafe.Add(a, uint32(g)+24))
			Z = base.F64_convert_i32_u(p)
			bx = *(*int32)(unsafe.Add(a, uint32(g)+16))
			aa = base.F64_convert_i32_u(bx)
			if base.F64_lt(Z, aa) != 0 {
				ab = Y
			} else {
				a6 = *(*float64)(unsafe.Add(a, uint32(g)+32))
				by = *(*int32)(unsafe.Add(a, uint32(g)+20))
				a7 = base.F64_convert_i32_u(by)
				if base.F64_lt(Z, a7) == 0 {
					ab = a6
				} else {
					ab = base.F64_add(Y, base.F64_mul(base.F64_sub(a6, Y), base.F64_div(base.F64_sub(Z, aa), base.F64_sub(a7, aa))))
				}
			}
			aI = base.I64_trunc_sat_f64_u(base.F64_mul(ab, base.F64_convert_i32_u(H)))
			if uint64(aI) < uint64(aH) {
				N = aH
			} else {
				N = aI
			}
			if 4294967295 <= uint64(N) {
				aJ = 4294967295
			} else {
				aJ = N
			}
			I = base.I32_wrap_i64(aJ)
			*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
			aw = *(*int32)(unsafe.Add(a, uint32(v)+8))
			if base.B2i32(aw == -1)|base.B2i32(uint32(aw) <= uint32(I)) == 0 {
				*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
			} else {
			}
			bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[18]))))
			bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[19]))))
			bB = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[11])))
			n = base.B2i32(bB != 0)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1314)) = uint8(n)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1311)) = uint8(n)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1310)) = uint8(n)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1307)) = uint8(n)
			bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1306)))
			ax = 1
			ay = n & bA & (bC ^ ax)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1313)) = uint8(ay)
			bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1305)))
			az = n & bz & (bD ^ ax)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1312)) = uint8(az)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1309)) = uint8(ay)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1308)) = uint8(az)
			m.G0 = i + 32
			m.StepsLeft = o
			return l0
		}
	} else {
		aA = 0
		bE = m.G0
		w = bE - 16
		m.G0 = w
		*(*int32)(unsafe.Add(a, uint32(w)+4)) = aA
		*(*int32)(unsafe.Add(a, uint32(w))) = aA
		m.StepsLeft = o - 1
		bF = Fn10873(m, 8584077, w)
		a = m.M
		o = m.StepsLeft
		*(*int32)(unsafe.Add(a, _consts[0])) = bF
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn5232(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, C, D, E, ae, d, af, bf, ag, ah, r, ai, bg, aj, bh, f int32
	var i, j, bi, b, bj, ak, bk, F, al, G, bl, bm, bn, H, bo, bp int32
	var s, bq, br, am, bs, bt, bu, t, bv, an, I, bw, bx, J, ao, K int32
	var by, bz, bA, L, bB, bC, u, bD, bE, ap, bF, v, bG, bH, aq, bI int32
	var ar, k, o, bJ, bK, N, as, bL, at, O, au, bM, bN, av, aw, bO int32
	var w, bP, bQ, x, ax, ay, az, bR, bS, aA, bT, aB, bU, bV, aC, bW int32
	var bX, aD, bY, l, aE, aF, aG, bZ, b0, aH, aI, b1, b2, b3, P, aJ int32
	var Q, b4, b5, b6, R, b7, b8, y, b9, ca, aK, cb, S, cc, aL, cd int32
	var ce, cf, cg, z, A, aM, aN, aO, ch, ci, cj, ck, T, U, p, cl int32
	var aP, cm, cn, co, cp, cq, cr, cs, ct, aQ, cu, cv, g, V, aR, e int32
	var cw, aS, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, aT, cI, cJ int32
	var cK, cL, aU, aV, cM, cN, cO, cP, aW, cQ, aX, cR, cS, aY, cT, cU int32
	var aZ, cV, cW, n, a0, a1, cX, cY, a2, a3, cZ, c0, c1, W, a4, X int32
	var c2, c3, c4, Y, c5, c6, B, c7, c8, a5, c9, Z, da, db, dc, dd int32
	var a6, a7, a8, de, df, dg, dh, q, di, dj, dk, dl, aa, ab, ac, dm int32
	var dn, do, dp, dq, dr, ds, dt, a9 int32
	var ad, du, ba, bb, dv, bc, bd, be, dw int64
	h = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = l1
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ae
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ag = 8
	*(*int64)(unsafe.Add(a, uint32(C-ag))) = 4294967296
	ah = 12
	r = C - ah
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 48
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	ai = C - 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	bg = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(bg)+36)) = r
	aj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	*(*int32)(unsafe.Add(a, uint32(aj)+60)) = ai
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = D + ag
	j = E + 24
	bi = m.G0
	b = bi - 416
	m.G0 = b
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bj + ae
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	if bk == h {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	t = bu
f:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bv&32 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if an&3 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if I == 0 {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(I)+68)))
	if bw != 1 {
		goto b
	}
	bx = 2
	*(*uint8)(unsafe.Add(a, uint32(I)+68)) = uint8(bx)
b:
	J = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ao = J & 3
	if 2 <= uint32(ao) {
		goto u
	}
	L = J & -4
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if bB&1 != 0 {
		goto v
	}
	u = L
w:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if bD&1 != 0 {
		goto x
	}
	ap = u
y:
	bF = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	v = bF
h:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d + 16
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 400
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = v
	bH = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if aq != 0 {
		goto z
	}
	ar = 0
A:
	k = ar + bH
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bJ = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	m.StepsLeft = c - 1
	Fn4321(m, d, l2, 8590550, b)
	a = m.M
	c = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(b)+408))
	N = *(*int32)(unsafe.Add(a, uint32(bK)+48))
	if N == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+1))
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bL) <= uint32(as) {
		goto i
	}
	at = N + 8
	if at != 0 {
		goto B
	}
	O = 4
C:
	if O != 0 {
		goto D
	}
	au = 4
E:
	bM = *(*int32)(unsafe.Add(a, uint32(as<<2+au)))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d + 24
	bN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b + 388
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bN
	av = bM & -8
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = av
	aw = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = av
	bO = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bO
	w = b + 384
	ad = *(*int64)(unsafe.Add(a, uint32(i)))
	if ad&-4294967296 == -498216206336 {
		goto F
	}
	if ad&-17179869184 == -532575944704 {
		goto G
	}
	m.StepsLeft = c - 1
	bQ = Fn6871(m, d, i)
	a = m.M
	c = m.StepsLeft
	x = bQ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = x
	ax = d + 12
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 364
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ay
	if x == 0 {
		goto I
	}
	az = b + 408
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bS
	m.StepsLeft = c - 1
	Fn4323(m, d, f, l2)
	a = m.M
	c = m.StepsLeft
	aA = 0
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bT&3 == 2 {
		T = aA
		U = h
		goto j
	}
	aB = 1
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bU&aB != 0 {
		T = aA
		U = h
		goto j
	}
	du = int64(*(*uint32)(unsafe.Add(a, uint32(b)+396)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = du | -489626271744
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d + 52
	bV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bV
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aD = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aD | 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 68
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25412100
	ba = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ba
	bY = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(bY)
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aE)
	aF = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l
	aG = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	bZ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l
	b0 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -64512
	aH = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aH
	aI = bW & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(b)+315)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(b)+314)) = uint8(base.B2i32(aC|aI == l))
	m.StepsLeft = c - 1
	b1 = Fn4806(m, aD)
	a = m.M
	c = m.StepsLeft
	switch b1 - aE {
	case 0:
		goto J
	case 1:
		z = aB
		A = h
		goto g
	case 2:
		goto K
	default:
	}
k:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	cg = cf + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(cg)
	z = 0
	A = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25412100
	aM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aH != aM {
		goto L
	}
M:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG != aN {
		goto N
	}
O:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aF != aO {
		goto P
	}
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	T = z
	U = A
j:
	p = b + 372
	if uint32((o-62)&255) <= 2 {
		goto R
	}
	if uint32((o+55)&255) <= 3 {
		goto S
	}
	if o == 179 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aU = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if aU == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if aV == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	cM = m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, d, p, w, j, i, b+8)
	a = m.M
	c = m.StepsLeft
	if cM != 0 {
		goto m
	}
n:
	q = 0
c:
	di = *(*int32)(unsafe.Add(a, uint32(b)+352))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aa = dl
	ab = dk
	ac = q
o:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	dm = *(*int32)(unsafe.Add(a, uint32(b)+376))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+388))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(b)+400))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	m.G0 = b + 416
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(dt)+60)) = bh
	be = -523986010112
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = be
	if ac != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = *(*int32)(unsafe.Add(a, uint32(f)+60))
	al = F & 3
	if 2 <= uint32(al) {
		goto V
	}
	H = F & -4
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bo&1 != 0 {
		goto W
	}
	s = H
X:
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if bq&1 != 0 {
		goto Y
	}
	am = s
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(am+32)))
	t = bs
	goto f
V:
	if al == 3 {
		goto d
	}
	G = F & -4
	bl = 0
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bm&1 == bl {
		t = G
		goto f
	}
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	t = bn & -8
	goto f
W:
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	s = bp & -8
	goto X
Y:
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	am = br & -8
	goto Z
u:
	if ao == 3 {
		goto d
	}
	K = J & -4
	by = 0
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if bz&1 == by {
		v = K
		goto h
	}
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	v = bA & -8
	goto h
v:
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	u = bC & -8
	goto w
x:
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	ap = bE & -8
	goto y
z:
	bI = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = bI + 33
	goto A
a:
	if T == 0 {
		goto aa
	}
ab:
	q = 1
	goto c
ac:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591783
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
B:
	O = at
	goto C
D:
	au = O
	goto E
F:
	x = base.I32_wrap_i64(ad)
	goto H
G:
	m.StepsLeft = c - 1
	Fn6735(m, d, i, 0, w)
	a = m.M
	c = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 364
	aa = bP
	ab = d + 12
	ac = h
	goto o
I:
	aa = ay
	ab = ax
	ac = 0
	goto o
K:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ce == 0 {
		goto k
	}
	z = 0
	A = 1
	goto g
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aJ = P & 3
	if 2 <= uint32(aJ) {
		goto ad
	}
	R = P & -4
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if b7&1 != 0 {
		goto ae
	}
	y = R
af:
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if b9&1 != 0 {
		goto ag
	}
	aK = y
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(aK+32)))
	S = cb
p:
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+414)) = uint16(cc)
	aL = 1
	m.StepsLeft = c - 1
	cd = Fn4344(m, d, b+8, b3, S, b2, l2, aL, b+414)
	a = m.M
	c = m.StepsLeft
	if cd != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535035, 0)
	a = m.M
	c = m.StepsLeft
	z = aL
	A = h
	goto g
ad:
	if aJ == 3 {
		goto d
	}
	Q = P & -4
	b4 = 0
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if b5&1 == b4 {
		S = Q
		goto p
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	S = b6 & -8
	goto p
ae:
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	y = b8 & -8
	goto af
ag:
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	aK = ca & -8
	goto ah
L:
	m.StepsLeft = c - 1
	Fn1062(m, aM)
	a = m.M
	c = m.StepsLeft
	goto M
N:
	m.StepsLeft = c - 1
	Fn1062(m, aN)
	a = m.M
	c = m.StepsLeft
	goto O
P:
	m.StepsLeft = c - 1
	Fn1062(m, aO)
	a = m.M
	c = m.StepsLeft
	goto Q
R:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aP = cl - 62
	if 6 <= uint32(aP&255) {
		goto ac
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(aP&255<<2)+uint32(_consts[22])))
	m.StepsLeft = c - 1
	cp = Fn6838(m, d, p, b+16, j, co)
	a = m.M
	c = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if cp != 0 {
		goto a
	}
	q = 0
	goto c
S:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	ct = Fn4331(m, d, cs, k, p, j)
	a = m.M
	c = m.StepsLeft
	if ct != 0 {
		goto a
	}
	q = 0
	goto c
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+40)))
	if cu&32 != 0 {
		goto ai
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+56)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+836))
	aT = cH
aj:
	m.StepsLeft = c - 1
	Fn4332(m, d, aT, aQ, k, j)
	a = m.M
	c = m.StepsLeft
	goto a
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = cv
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	if e == 25511608 {
		goto ak
	}
al:
	aS = 0
	if base.B2i32(base.B2i32(e == 25511608)|base.B2i32(e == 25511560)|(base.B2i32(e == 25511672)|base.B2i32(e == 25511648))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584))) == aS)&base.B2i32(e != 25511464) == aS {
		goto am
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if cy&48 != 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cz != 25500332 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g+24)))
	g = cA
	goto e
ak:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if cw&2 == 0 {
		aT = g
		goto aj
	}
	goto al
am:
	cx = *(*int32)(unsafe.Add(a, uint32(g+16)))
	g = cx
	goto e
q:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if cB&2 != 0 {
		g = 0
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	g = cD
	goto e
m:
	if o != 79 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cO == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cP = Fn1070(m, b+8, d, p, w)
	a = m.M
	c = m.StepsLeft
	if cP != 0 {
		goto a
	}
	goto n
l:
	m.StepsLeft = c - 1
	cN = Fn7013(m, d, p, w, j, i, b+8)
	a = m.M
	c = m.StepsLeft
	if cN == 0 {
		goto n
	}
	goto m
aa:
	m.StepsLeft = c - 1
	Fn4323(m, d, f, l2)
	a = m.M
	c = m.StepsLeft
	aW = 1
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aX = l2 + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if U&((cQ^aW)&base.B2i32(cR&3 != 2)) == 0 {
		q = aW
		goto c
	}
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+396)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dv | -489626271744
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d + 52
	cS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cS
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aZ = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aZ | 4
	cV = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 68
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25412100
	bc = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bc
	cW = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(cW)
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	a0 = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = n
	a1 = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = n
	cY = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = -64512
	a2 = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
	a3 = cT & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(b)+315)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+314)) = uint8(base.B2i32(aY|a3 == n))
	m.StepsLeft = c - 1
	cZ = Fn4821(m, aZ, b+360)
	a = m.M
	c = m.StepsLeft
	switch cZ {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
r:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	dd = dc + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(dd)
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25412100
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if a2 != a6 {
		goto aq
	}
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 != a7 {
		goto as
	}
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a0 != a8 {
		goto au
	}
av:
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+336))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	goto ab
an:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 8531279
	goto r
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a4 = W & 3
	if 2 <= uint32(a4) {
		goto aw
	}
	Y = W & -4
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if c5&1 != 0 {
		goto ax
	}
	B = Y
ay:
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if c7&1 != 0 {
		goto az
	}
	a5 = B
aA:
	c9 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	Z = c9
s:
	da = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+414)) = uint16(da)
	m.StepsLeft = c - 1
	db = Fn4344(m, d, b+8, c1, Z, c0, l2, 1, b+414)
	a = m.M
	c = m.StepsLeft
	if db != 0 {
		goto r
	}
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535067, 0)
	a = m.M
	c = m.StepsLeft
	goto ap
aw:
	if a4 == 3 {
		goto d
	}
	X = W & -4
	c2 = 0
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if c3&1 == c2 {
		Z = X
		goto s
	}
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	Z = c4 & -8
	goto s
ax:
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	B = c6 & -8
	goto ay
az:
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	a5 = c8 & -8
	goto aA
aq:
	m.StepsLeft = c - 1
	Fn1062(m, a6)
	a = m.M
	c = m.StepsLeft
	goto ar
as:
	m.StepsLeft = c - 1
	Fn1062(m, a7)
	a = m.M
	c = m.StepsLeft
	goto at
au:
	m.StepsLeft = c - 1
	Fn1062(m, a8)
	a = m.M
	c = m.StepsLeft
	goto av
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dw = *(*int64)(unsafe.Add(a, uint32(a9)+72))
	*(*int64)(unsafe.Add(a, uint32(a9)+72)) = -523986010112
	m.StepsLeft = c
	return dw
}
func Fn5549(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b0, b, H, b1, b2, b3, b4, aj, I, b5, ay, f, e, x, s int32
	var g, b6, h, ak, al, j, t, az, b7, V, b8, b9, J, aA, ca, cb int32
	var cc, aB, aC, cd, aD, W, ce, cf, am, u, aE, aF, aG, aH, an, ao int32
	var cg, aI, aJ, X, ch, ci, cj, aK, ck, cl, cm, cn, aL, co, cp, cq int32
	var aM, v, aN, r, K, cr, aO, cs, ct, cu, Y, cv, cw, L, aP, cx int32
	var cy, cz, aQ, aR, cA, aS, Z, cB, cC, cD, aT, cE, cF, cG, aU, cH int32
	var y, cI, aV, cJ, ap, w, aW, aX, aY, aZ, aq, ar, cK, a0, a1, aa int32
	var cL, cM, cN, a2, cO, cP, cQ, cR, a3, cS, cT, cU, a4, ab, cV, cW int32
	var cX, a5, cY, cZ, c0, c1, a6, c2, c3, a7, ac, c4, c5, c6, a8, c7 int32
	var c8, c9, da, a9, db, dc, z, dd, ba, as, bb, bc, bd, i, de, p int32
	var at, au, n, be, bf, av, df, dg, dh, bg, ad, di, dj, N, bh, dk int32
	var dl, dm, dn, do, dp, dq, dr, bi, ds, O, bj, bk, dt, du, bl, dv int32
	var dw, dx, dy, bm, dz, dA, dB, o, bn, aw, dC, dD, dE, dF, bo, ae int32
	var dG, dH, P, bp, dI, dJ, dK, dL, dM, dN, dO, dP, bq, A, br, dQ int32
	var dR, dS, bs, dT, dU, dV, dW, bt, dX, dY, dZ, bu, q, bv, d0, d1 int32
	var d2, bw, d3, d4, d5, d6, bx, d7, d8, by, d9, ea, eb, bz, ec, ed int32
	var ee, ef, bA, eg, eh, k, ei, bB, B, ej, ek, el, em, bC, en, bD int32
	var eo, ep, eq, er, es, et, bE, bF, bG, bH, Q, eu, ev, ew, ex, ey int32
	var af, l, ez, bI, C, eA, eB, eC, eD, bJ, eE, bK, eF, eG, eH, eI int32
	var eJ, eK, bL, bM, bN, bO, R, eL, eM, eN, eO, eP, ag, D, eQ, bP int32
	var eR, E, ah, eS, eT, eU, eV, eW, bQ, eX, eY, eZ, ax, e0, e1, e2 int32
	var bR, e3, F, e4, ai, bS, e5, S, bT, e6, T, e7, bU, bV, e8, bW int32
	var e9, fa, fb, d, fc, bX, bY, bZ, U int32
	_, _, _, _, _, _, _, _ = b6, b8, cv, de, di, dG, ei, ez
	G = 0
	b0 = m.G0
	b = b0 - 128
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if b1 == G {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383688
	aj = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | 1
	I = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(I)
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if ay&64 != 0 {
		goto C
	}
	f = b5
D:
	e = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ay&1024 != 0 {
		goto E
	}
	if x == 0 {
		S = I
		goto m
	}
	bd = 1
	i = x + bd
	de = base.B2i32(1073741822 < uint32(i))
	p = 0
	at = G
	au = G
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(p+f))))
	be = au & 1
	if be != 0 {
		o = at
		goto n
	}
	if at != 0 {
		goto G
	}
	if n == 91 {
		goto H
	}
	if n != 47 {
		o = 0
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if av == df {
		goto I
	}
	O = av
	bj = bf
J:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bj == 1 {
		goto K
	}
	if O == bk {
		goto L
	}
	bm = O
M:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dA = 92
	*(*uint16)(unsafe.Add(a, uint32(dz+bm<<1))) = uint16(dA)
N:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dB + 1
	E = 0
o:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if ah == eS {
		ai = E
		goto p
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eT == 1 {
		goto O
	}
	ax = ah
P:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e0 == ax {
		goto Q
	}
	bR = ax
R:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint16)(unsafe.Add(a, uint32(e3+bR<<1))) = uint16(n)
	F = E
c:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e4 + 1
	ai = F
p:
	bS = p + 2
	if uint32(f+bS) < uint32(f+x<<(uint(bd)%32)) {
		p = bS
		at = ai
		au = (au ^ -1) & base.B2i32(n == 92)
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = e5
m:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if bT == S {
		goto S
	}
	if 1073741823 <= uint32(S-bT) {
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e9 == 1 {
		goto U
	}
	m.StepsLeft = c - 1
	fb = Fn5138(m, b+12, bW, 0)
	a = m.M
	c = m.StepsLeft
	d = fb
a:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch fc - 1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		U = d
	}
f:
	m.G0 = b + 128
	m.StepsLeft = c
	return U
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[7])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+452))
	U = b4
	goto f
C:
	f = H + I
	goto D
E:
	if x == 0 {
		S = I
		goto m
	}
	if f != 0 {
		goto X
	}
	s = 1
Y:
	g = x + 1
	b6 = base.B2i32(1073741822 < uint32(g))
	h = I
	ak = G
	al = G
	j = f
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	az = al & 1
	if az != 0 {
		v = ak
		goto q
	}
	if ak != 0 {
		goto aa
	}
	if t == 91 {
		goto ab
	}
	if t != 47 {
		v = 0
		goto q
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if h != b7 {
		goto d
	}
	if 1073741822 < uint32(g) {
		goto g
	}
	V = h + g
	b8 = base.B2i32(uint32(V) < uint32(g))
	if uint32(V) < uint32(g) {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(b9) < uint32(g) {
		goto ac
	}
ad:
	if uint32(V) < uint32(g) {
		goto ae
	}
	J = V
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ca == 1 {
		goto ag
	}
	if uint32(J) <= uint32(aA) {
		goto ah
	}
	m.StepsLeft = c - 1
	cc = Fn1106(m, e, J-h)
	a = m.M
	c = m.StepsLeft
	if cc != 0 {
		goto s
	}
	d = 0
	goto a
X:
	s = f
	goto Y
ai:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	goto ai
t:
	bc = j + 1
	if uint32(bc) < uint32(x+f) {
		h = as
		ak = bb
		al = (al ^ -1) & base.B2i32(t == 92)
		j = bc
		goto Z
	}
	S = as
	goto m
b:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ba = dd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	as = ba
	bb = z
	goto t
e:
	if az == 0 {
		goto ak
	}
al:
	switch aN {
	case 0:
		goto am
	default:
	case 3:
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590802
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aW = ap + w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	if uint32(aW) < uint32(w) {
		goto aj
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aX != 0 {
		goto ao
	}
	aY = 2
ap:
	aZ = ap<<1 + aY
	if uint32(w) <= 15 {
		goto aq
	}
	m.StepsLeft = c - 1
	Fn316(m, s, w, aZ, w)
	a = m.M
	c = m.StepsLeft
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto ar
	}
as:
	d = 0
	goto a
at:
	if r == aO {
		goto au
	}
	aU = r
av:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint16)(unsafe.Add(a, uint32(cH+aU<<1))) = uint16(t)
	z = K
	goto b
v:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(cE+aT))) = uint8(t)
	z = K
	goto b
aw:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aT = cD
	goto v
ax:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if h != cu {
		goto e
	}
	if 1073741822 < uint32(g) {
		goto g
	}
	Y = h + g
	cv = base.B2i32(uint32(Y) < uint32(g))
	if uint32(Y) < uint32(g) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(cw) < uint32(g) {
		goto ay
	}
az:
	if uint32(Y) < uint32(g) {
		goto aA
	}
	L = Y
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cx == 1 {
		goto aC
	}
	if uint32(L) <= uint32(aP) {
		goto aD
	}
	m.StepsLeft = c - 1
	cz = Fn1106(m, e, L-h)
	a = m.M
	c = m.StepsLeft
	if cz != 0 {
		goto w
	}
	d = 0
	goto a
r:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if r == cr {
		as = r
		bb = K
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cs != 1 {
		goto at
	}
	if r != aO {
		aT = r
		goto v
	}
	m.StepsLeft = c - 1
	ct = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if ct != 0 {
		goto aw
	}
	d = 0
	goto a
q:
	aN = t - 10
	switch aN {
	case 0, 3:
		goto ax
	default:
		r = h
		K = v
		goto r
	}
aa:
	v = base.B2i32(t != 93)
	goto q
ab:
	r = h
	K = 1
	goto r
aE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ch == 1 {
		goto aF
	}
	if X == aJ {
		goto aG
	}
	aL = X
aH:
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cp = 92
	*(*uint16)(unsafe.Add(a, uint32(co+aL<<1))) = uint16(cp)
aI:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = cq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	r = aM
	K = 0
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	goto ad
ae:
	J = 0
	goto af
x:
	aE = am + u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	if uint32(aE) < uint32(u) {
		goto aE
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aF != 0 {
		goto aJ
	}
	aG = 2
aK:
	aH = am<<1 + aG
	if uint32(u) <= 15 {
		goto aL
	}
	m.StepsLeft = c - 1
	Fn316(m, s, u, aH, u)
	a = m.M
	c = m.StepsLeft
	goto d
y:
	if W != 0 {
		goto aM
	}
aN:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cf + W
	goto d
s:
	aB = j - f
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cd != 1 {
		am = aC
		u = aB
		goto x
	}
	aD = aC
	W = aB
	goto y
ag:
	if uint32(J) <= uint32(aA) {
		goto aO
	}
	m.StepsLeft = c - 1
	cb = Fn1105(m, e, J-h)
	a = m.M
	c = m.StepsLeft
	if cb != 0 {
		goto s
	}
	d = 0
	goto a
aO:
	aD = h
	W = j - f
	goto y
ah:
	am = h
	u = j - f
	goto x
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ce+aD, f, W)
	goto aN
aJ:
	aG = aF
	goto aK
aL:
	if f == j {
		goto d
	}
	an = aH
	ao = s
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(cg)
	aI = ao + 1
	if uint32(aI) < uint32(u+s) {
		an = an + 2
		ao = aI
		goto aP
	}
	goto d
aF:
	if X == aJ {
		goto aQ
	}
	aK = X
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = 92
	*(*uint8)(unsafe.Add(a, uint32(aK+ck))) = uint8(cl)
	goto aI
aQ:
	m.StepsLeft = c - 1
	ci = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if ci != 0 {
		cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aK = cj
		goto aR
	}
	d = 0
	goto a
aG:
	m.StepsLeft = c - 1
	cm = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if cm != 0 {
		cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aL = cn
		goto aH
	}
	d = 0
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	goto az
aA:
	L = 0
	goto aB
z:
	if Z != 0 {
		goto aS
	}
aT:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC + Z
	goto e
w:
	aQ = j - f
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cA != 1 {
		ap = aR
		w = aQ
		goto u
	}
	aS = aR
	Z = aQ
	goto z
aC:
	if uint32(L) <= uint32(aP) {
		goto aU
	}
	m.StepsLeft = c - 1
	cy = Fn1105(m, e, L-h)
	a = m.M
	c = m.StepsLeft
	if cy != 0 {
		goto w
	}
	d = 0
	goto a
aU:
	aS = h
	Z = j - f
	goto z
aD:
	ap = h
	w = j - f
	goto u
aS:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, cB+aS, f, Z)
	goto aT
au:
	m.StepsLeft = c - 1
	cF = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if cF != 0 {
		cG = *(*int32)(unsafe.Add(a, uint32(b)+28))
		aU = cG
		goto av
	}
	d = 0
	goto a
ar:
	cI = *(*int32)(unsafe.Add(a, uint32(y)+160))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(y)+160)) = cI + aV
	m.StepsLeft = c - 1
	Fn1069(m, y, 129, 0)
	a = m.M
	c = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+160))
	*(*int32)(unsafe.Add(a, uint32(y)+160)) = cJ - aV
	goto as
ao:
	aY = aX
	goto ap
aq:
	if f == j {
		goto e
	}
	aq = aZ
	ar = s
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(cK)
	a0 = ar + 1
	if uint32(a0) < uint32(w+s) {
		aq = aq + 2
		ar = a0
		goto aV
	}
	goto e
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cL == 1 {
		goto aW
	}
	if aa == a1 {
		goto aX
	}
	a3 = aa
aY:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cT = 92
	*(*uint16)(unsafe.Add(a, uint32(cS+a3<<1))) = uint16(cT)
aZ:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cU + 1
	goto al
aW:
	if aa == a1 {
		goto a0
	}
	a2 = aa
a1:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cP = 92
	*(*uint8)(unsafe.Add(a, uint32(a2+cO))) = uint8(cP)
	goto aZ
a0:
	m.StepsLeft = c - 1
	cM = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if cM != 0 {
		cN = *(*int32)(unsafe.Add(a, uint32(b)+28))
		a2 = cN
		goto a1
	}
	d = 0
	goto a
aX:
	m.StepsLeft = c - 1
	cQ = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if cQ != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
		a3 = cR
		goto aY
	}
	d = 0
	goto a
an:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 == 1 {
		goto a2
	}
	if ac == a7 {
		goto a3
	}
	a9 = ac
a4:
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dc = 114
	*(*uint16)(unsafe.Add(a, uint32(db+a9<<1))) = uint16(dc)
	z = v
	goto b
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cV == 1 {
		goto a5
	}
	if ab == a4 {
		goto a6
	}
	a6 = ab
a7:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c3 = 110
	*(*uint16)(unsafe.Add(a, uint32(c2+a6<<1))) = uint16(c3)
	z = v
	goto b
a5:
	if ab == a4 {
		goto a8
	}
	a5 = ab
a9:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cZ = 110
	*(*uint8)(unsafe.Add(a, uint32(a5+cY))) = uint8(cZ)
	z = v
	goto b
a8:
	m.StepsLeft = c - 1
	cW = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if cW != 0 {
		cX = *(*int32)(unsafe.Add(a, uint32(b)+28))
		a5 = cX
		goto a9
	}
	d = 0
	goto a
a6:
	m.StepsLeft = c - 1
	c0 = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if c0 != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		a6 = c1
		goto a7
	}
	d = 0
	goto a
a2:
	if ac == a7 {
		goto ba
	}
	a8 = ac
bb:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = 114
	*(*uint8)(unsafe.Add(a, uint32(a8+c7))) = uint8(c8)
	z = v
	goto b
ba:
	m.StepsLeft = c - 1
	c5 = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if c5 != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		a8 = c6
		goto bb
	}
	d = 0
	goto a
a3:
	m.StepsLeft = c - 1
	c9 = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if c9 != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(b)+28))
		a9 = da
		goto a4
	}
	d = 0
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D != 0 {
		goto bc
	}
bd:
	d = 0
	goto a
n:
	bn = n - 10
	switch bn {
	case 0, 3:
		goto be
	case 1, 2:
		E = o
		goto o
	default:
	}
	if 2 <= uint32(n-8232) {
		E = o
		goto o
	}
be:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if aw == dC {
		goto bf
	}
	A = aw
bg:
	if be == 0 {
		goto bh
	}
	q = A
bi:
	switch bn {
	case 0:
		goto bj
	case 1, 2:
		goto bk
	case 3:
		goto bl
	default:
	}
	switch n - 8232 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590802
	base.Wasm_trap_unreachable()
	for {
	}
G:
	o = base.B2i32(n != 93)
	goto n
H:
	E = 1
	goto o
I:
	if bf != 2 {
		goto bo
	}
	bg = av
bp:
	if 1073741822 < uint32(i) {
		goto h
	}
	ad = bg + i
	di = base.B2i32(uint32(ad) < uint32(i))
	if uint32(ad) < uint32(i) {
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(dj) < uint32(i) {
		goto bq
	}
br:
	if uint32(ad) < uint32(i) {
		goto bs
	}
	N = ad
bt:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dk == 1 {
		goto bu
	}
	if uint32(N) <= uint32(bh) {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	do = Fn1106(m, e, N-dn)
	a = m.M
	c = m.StepsLeft
	if do != 0 {
		goto i
	}
	d = 0
	goto a
bo:
	m.StepsLeft = c - 1
	dg = Fn5134(m, b+12)
	a = m.M
	c = m.StepsLeft
	if dg != 0 {
		dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
		bg = dh
		goto bp
	}
	d = 0
	goto a
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	goto br
bs:
	N = 0
	goto bt
i:
	if p != 0 {
		goto bv
	}
bw:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bi = dr + p>>1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
	ds = *(*int32)(unsafe.Add(a, uint32(b)+116))
	O = bi
	bj = ds
	goto J
bu:
	if uint32(N) <= uint32(bh) {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	dm = Fn1105(m, e, N-dl)
	a = m.M
	c = m.StepsLeft
	if dm != 0 {
		goto i
	}
	d = 0
	goto a
bv:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, dp+dq<<1, f, p)
	goto bw
K:
	if O == bk {
		goto bx
	}
	bl = O
by:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dw = 92
	*(*uint8)(unsafe.Add(a, uint32(bl+dv))) = uint8(dw)
	goto N
bx:
	m.StepsLeft = c - 1
	dt = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if dt != 0 {
		du = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bl = du
		goto by
	}
	d = 0
	goto a
L:
	m.StepsLeft = c - 1
	dx = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if dx != 0 {
		dy = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bm = dy
		goto M
	}
	d = 0
	goto a
bf:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dD != 2 {
		goto bz
	}
	bo = aw
bA:
	if 1073741822 < uint32(i) {
		goto h
	}
	ae = bo + i
	dG = base.B2i32(uint32(ae) < uint32(i))
	if uint32(ae) < uint32(i) {
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uint32(dH) < uint32(i) {
		goto bB
	}
bC:
	if uint32(ae) < uint32(i) {
		goto bD
	}
	P = ae
bE:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dI == 1 {
		goto bF
	}
	if uint32(P) <= uint32(bp) {
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	dM = Fn1106(m, e, P-dL)
	a = m.M
	c = m.StepsLeft
	if dM != 0 {
		goto j
	}
	d = 0
	goto a
bz:
	m.StepsLeft = c - 1
	dE = Fn5134(m, b+12)
	a = m.M
	c = m.StepsLeft
	if dE != 0 {
		dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
		bo = dF
		goto bA
	}
	d = 0
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	goto bC
bD:
	P = 0
	goto bE
j:
	if p != 0 {
		goto bG
	}
bH:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = dP + p>>1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	A = bq
	goto bg
bF:
	if uint32(P) <= uint32(bp) {
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	dK = Fn1105(m, e, P-dJ)
	a = m.M
	c = m.StepsLeft
	if dK != 0 {
		goto j
	}
	d = 0
	goto a
bG:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, dN+dO<<1, f, p)
	goto bH
bh:
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dQ == 1 {
		goto bI
	}
	if A == br {
		goto bJ
	}
	bt = A
bK:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dY = 92
	*(*uint16)(unsafe.Add(a, uint32(dX+bt<<1))) = uint16(dY)
bL:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	q = bu
	goto bi
bI:
	if A == br {
		goto bM
	}
	bs = A
bN:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dU = 92
	*(*uint8)(unsafe.Add(a, uint32(bs+dT))) = uint8(dU)
	goto bL
bM:
	m.StepsLeft = c - 1
	dR = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if dR != 0 {
		dS = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bs = dS
		goto bN
	}
	d = 0
	goto a
bJ:
	m.StepsLeft = c - 1
	dV = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if dV != 0 {
		dW = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bt = dW
		goto bK
	}
	d = 0
	goto a
bn:
	l = b + 12
	ez = 8573658
	bI = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if eA == 1 {
		goto bO
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(eI-C) <= 4 {
		goto bP
	}
	bL = C
bQ:
	bM = bL + 5
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bM
	if uint32(C) <= uint32(bM) {
		goto bR
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	k = b + 12
	ei = 8574319
	bB = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if ej == 1 {
		goto bS
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(er-B) <= 4 {
		goto bT
	}
	bE = B
bU:
	bF = bE + 5
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bF
	if uint32(B) <= uint32(bF) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d9 == 1 {
		goto bW
	}
	if q == by {
		goto bX
	}
	bA = q
bY:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eh = 114
	*(*uint16)(unsafe.Add(a, uint32(eg+bA<<1))) = uint16(eh)
	F = o
	goto c
bj:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d0 == 1 {
		goto bZ
	}
	if q == bv {
		goto b0
	}
	bx = q
b1:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d8 = 110
	*(*uint16)(unsafe.Add(a, uint32(d7+bx<<1))) = uint16(d8)
	F = o
	goto c
bZ:
	if q == bv {
		goto b2
	}
	bw = q
b3:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d4 = 110
	*(*uint8)(unsafe.Add(a, uint32(bw+d3))) = uint8(d4)
	F = o
	goto c
b2:
	m.StepsLeft = c - 1
	d1 = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if d1 != 0 {
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bw = d2
		goto b3
	}
	d = 0
	goto a
b0:
	m.StepsLeft = c - 1
	d5 = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if d5 != 0 {
		d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bx = d6
		goto b1
	}
	d = 0
	goto a
bW:
	if q == by {
		goto b4
	}
	bz = q
b5:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ed = 114
	*(*uint8)(unsafe.Add(a, uint32(bz+ec))) = uint8(ed)
	F = o
	goto c
b4:
	m.StepsLeft = c - 1
	ea = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if ea != 0 {
		eb = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bz = eb
		goto b5
	}
	d = 0
	goto a
bX:
	m.StepsLeft = c - 1
	ee = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if ee != 0 {
		ef = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bA = ef
		goto bY
	}
	d = 0
	goto a
k:
	if af != 0 {
		ai = o
		goto p
	}
	d = 0
	goto a
bS:
	ek = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(ek) < uint32(B+5) {
		goto b6
	}
	bC = B
b7:
	en = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = bC + en
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(bD)+4)) = uint8(eo)
	ep = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = eq + 5
	af = 1
	goto k
b6:
	m.StepsLeft = c - 1
	el = Fn1105(m, bB, 5)
	a = m.M
	c = m.StepsLeft
	if el != 0 {
		em = *(*int32)(unsafe.Add(a, uint32(k)+16))
		bC = em
		goto b7
	}
	af = 0
	goto k
bT:
	m.StepsLeft = c - 1
	es = Fn1106(m, bB, 5)
	a = m.M
	c = m.StepsLeft
	if es != 0 {
		et = *(*int32)(unsafe.Add(a, uint32(k)+16))
		bE = et
		goto bU
	}
	af = 0
	goto k
bV:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bG != 0 {
		goto b8
	}
	bH = 2
b9:
	Q = B<<1 + bH
	eu = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(eu)
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(ew)
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(ey)
	af = 1
	goto k
b8:
	bH = bG
	goto b9
l:
	if ag != 0 {
		ai = o
		goto p
	}
	d = 0
	goto a
bO:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(eB) < uint32(C+5) {
		goto ca
	}
	bJ = C
cb:
	eE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = bJ + eE
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(bK)+4)) = uint8(eF)
	eG = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(bK))) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = eH + 5
	ag = 1
	goto l
ca:
	m.StepsLeft = c - 1
	eC = Fn1105(m, bI, 5)
	a = m.M
	c = m.StepsLeft
	if eC != 0 {
		eD = *(*int32)(unsafe.Add(a, uint32(l)+16))
		bJ = eD
		goto cb
	}
	ag = 0
	goto l
bP:
	m.StepsLeft = c - 1
	eJ = Fn1106(m, bI, 5)
	a = m.M
	c = m.StepsLeft
	if eJ != 0 {
		eK = *(*int32)(unsafe.Add(a, uint32(l)+16))
		bL = eK
		goto bQ
	}
	ag = 0
	goto l
bR:
	bN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bN != 0 {
		goto cc
	}
	bO = 2
cd:
	R = C<<1 + bO
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(eL)
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(eM)
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(eN)
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(eO)
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(R)+8)) = uint16(eP)
	ag = 1
	goto l
cc:
	bO = bN
	goto cd
bc:
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+160))
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = eQ + bP
	m.StepsLeft = c - 1
	Fn1069(m, D, 129, 0)
	a = m.M
	c = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, uint32(D)+160))
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = eR - bP
	goto bd
O:
	if uint32(n) <= 255 {
		goto ce
	}
	m.StepsLeft = c - 1
	eY = Fn5134(m, b+12)
	a = m.M
	c = m.StepsLeft
	if eY == 0 {
		goto cf
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = eZ
	goto P
ce:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if eU == ah {
		goto cg
	}
	bQ = ah
ch:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(bQ+eX))) = uint8(n)
	F = E
	goto c
cg:
	m.StepsLeft = c - 1
	eV = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if eV != 0 {
		eW = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bQ = eW
		goto ch
	}
	d = 0
	goto a
cf:
	d = 0
	goto a
Q:
	m.StepsLeft = c - 1
	e1 = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if e1 != 0 {
		e2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bR = e2
		goto R
	}
	d = 0
	goto a
S:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = e6
	goto a
T:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+160))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(T)+160)) = e7 + bU
	bV = 0
	m.StepsLeft = c - 1
	Fn11038(m, T, 129, bV, bU)
	a = m.M
	c = m.StepsLeft
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+160))
	*(*int32)(unsafe.Add(a, uint32(T)+160)) = e8 - 1
	d = bV
	goto a
U:
	m.StepsLeft = c - 1
	fa = Fn5137(m, b+12, bW, 0)
	a = m.M
	c = m.StepsLeft
	d = fa
	goto a
A:
	m.StepsLeft = c - 1
	Fn1062(m, bZ)
	a = m.M
	c = m.StepsLeft
	U = d
	goto f
W:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bY == aj {
		U = d
		goto f
	}
	bZ = bY
	goto A
V:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bX != aj {
		bZ = bX
		goto A
	}
	U = d
	goto f
}
func Fn6247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, U, eo, ep, eq, er, aW, es, aX, aY, et, aZ, V, a0, g, f int32
	var eu, ev, W, a1, a2, a3, a4, a5, P, a6, a7, i, a8, j, a9, ba int32
	var bb, bc, bd, be, bf, bg, X, bh, Y, bi, bj, bk, k, bl, l, ew int32
	var Z, ex, bm, ey, bn, ez, bo, bp, bq, br, bs, bt, aa, bu, ab, eA int32
	var bv, bw, bx, by, n, bz, o, eB, ac, eC, bA, eD, bB, eE, bC, bD int32
	var bE, bF, bG, bH, ad, bI, ae, eF, bJ, bK, bL, bM, p, bN, q, eG int32
	var af, eH, bO, eI, eJ, bP, bQ, bR, bS, bT, ag, bU, ah, eK, bV, bW int32
	var bX, r, bY, s, eL, ai, eM, bZ, eN, eO, b0, b1, b2, b3, b4, aj int32
	var b5, ak, eP, b6, b7, b8, t, b9, u, eQ, al, eR, eS, eT, ca, cb int32
	var cc, am, an, cd, ao, eU, ce, cf, cg, ch, ci, cj, ck, v, cl, w int32
	var eV, ap, eW, eX, eY, cm, aq, cn, ar, co, cp, x, cq, cr, cs, ct int32
	var cu, cv, cw, cx, as, cy, at, eZ, cz, cA, cB, h, e0, e1, au, cC int32
	var cD, cE, e2, cF, cG, Q, e3, e4, y, cH, R, e5, cI, cJ, e6, e7 int32
	var e8, e9, fa, fb, av, T, c, cK, fc, fd, aw, cL, cM, cN, S, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, ax, ay, c0, az, fe int32
	var c1, c2, c3, c4, c5, c6, c7, z, c8, A, ff, aA, fg, fh, fi, c9 int32
	var B, da, C, fj, aB, fk, fl, fm, db, dc, dd, D, de, E, fn, aC int32
	var fo, df, fp, fq, dg, dh, di, F, dj, G, fr, aD, fs, dk, ft, fu int32
	var dl, dm, dn, H, do, I, fv, aE, fw, dp, fx, dq, fy, dr, ds, dt int32
	var du, J, dv, K, fz, aF, fA, dw, fB, dx, fC, dy, dz, dA, dB, dC int32
	var aG, aH, dD, dE, L, dF, dG, dH, dI, dJ, dK, N, dL, O, dM, dN int32
	var dO, dP, dQ, dR, d, dS, dT, aI, dU, aJ, fD, dV, dW, dX, dY, aK int32
	var dZ, aL, fE, d0, d1, d2, aM, d3, aN, fF, d4, d5, d6, aO, d7, aP int32
	var fG, d8, d9, ea, eb, aQ, ec, aR, fH, ed, ee, ef, eg, aS, eh, aT int32
	var ei int32
	var aU, aV, ej, ek, el, em, en int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR float64
	e = 1
	if l2 == 0 {
		d = e
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aU&-4294967296 != -498216206336 {
		goto g
	}
	U = l1 + 16
	aV = *(*int64)(unsafe.Add(a, uint32(U)))
	if aV&-4294967296 != -498216206336 {
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo-16))))
	if ep&8 == 0 {
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq-16))))
	if er&8 == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aU)+16)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if es != 0 {
		goto q
	}
	aX = 24
r:
	aY = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aV)+16)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if et != 0 {
		goto s
	}
	aZ = 24
t:
	if aW+aX != aY+aZ {
		V = U
		goto d
	}
i:
	el = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if el&-4294967296 != -523986010112 {
		goto u
	}
	cB = 0
v:
	h = l3<<2 + cB
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	au = *(*int32)(unsafe.Add(a, uint32(e1)))
	cC = 25494368
	if uint32(au) < uint32(cC) {
		goto w
	}
	cD = cC
x:
	if uint32(au) < 25494080 {
		goto y
	}
	cE = cD
z:
	e2 = base.I32_div_s(au-cE, int32(24))
	switch e2 {
	case 0, 1, 8:
		Q = 1
		goto c
	case 2, 3, 11:
		goto A
	case 4, 5:
		goto B
	case 6:
		goto C
	case 7, 9, 10, 13:
		goto D
	default:
	case 14:
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
j:
	aS = ef
	eh = cP
	aT = eg
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*float64)(unsafe.Add(a, uint32(aS)))
	*(*float32)(unsafe.Add(a, uint32(aT))) = base.F32_demote_f64(fR)
	ei = eh - 1
	if ei != 0 {
		aS = aS + 8
		eh = ei
		aT = aT + 4
		goto F
	}
	goto b
k:
	aQ = ea
	ec = cR
	aR = eb
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*float32)(unsafe.Add(a, uint32(aR))) = base.F32_convert_i32_u(fH)
	ed = 4
	ee = ec - 1
	if ee != 0 {
		aQ = aQ + ed
		ec = ee
		aR = aR + ed
		goto G
	}
	goto b
l:
	aO = d5
	d7 = cT
	aP = d6
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*float32)(unsafe.Add(a, uint32(aP))) = base.F32_convert_i32_s(fG)
	d8 = 4
	d9 = d7 - 1
	if d9 != 0 {
		aO = aO + d8
		d7 = d9
		aP = aP + d8
		goto H
	}
	goto b
m:
	aM = d1
	d3 = cV
	aN = d2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	*(*float32)(unsafe.Add(a, uint32(aN))) = base.F32_convert_i32_u(fF)
	d4 = d3 - 1
	if d4 != 0 {
		aM = aM + 2
		d3 = d4
		aN = aN + 4
		goto I
	}
	goto b
n:
	aK = dX
	dZ = cX
	aL = dY
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*int16)(unsafe.Add(a, uint32(aK))))
	*(*float32)(unsafe.Add(a, uint32(aL))) = base.F32_convert_i32_s(fE)
	d0 = dZ - 1
	if d0 != 0 {
		aK = aK + 2
		dZ = d0
		aL = aL + 4
		goto J
	}
	goto b
o:
	aI = dS
	dU = cZ
	aJ = dT
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*float32)(unsafe.Add(a, uint32(aJ))) = base.F32_convert_i32_u(fD)
	dV = 1
	dW = dU - dV
	if dW != 0 {
		aI = aI + dV
		dU = dW
		aJ = aJ + 4
		goto K
	}
	goto b
a:
	m.StepsLeft = b
	return d
d:
	ej = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if ej&-4294967296 != -523986010112 {
		goto L
	}
	a0 = 0
M:
	g = l3<<2 + a0
	ek = *(*int64)(unsafe.Add(a, uint32(V)+24))
	if ek&-4294967296 != -523986010112 {
		goto N
	}
	f = 0
O:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	W = *(*int32)(unsafe.Add(a, uint32(ev)))
	a1 = 25494368
	if uint32(W) < uint32(a1) {
		goto P
	}
	a2 = a1
Q:
	if uint32(W) < 25494080 {
		goto R
	}
	a3 = a2
S:
	a4 = W - a3
	if a4 == 144 {
		goto T
	}
	P = base.I32_div_s(a4, int32(24))
	switch P {
	case 0:
		goto U
	case 1, 8:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		d = e
		goto a
	case 7:
		goto aa
	default:
	case 11:
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.I32_wrap_i64(aU) == base.I32_wrap_i64(aV) {
		goto i
	}
	V = U
	goto d
g:
	if l0 == l1 {
		goto i
	}
	V = l1 + 16
	goto d
q:
	aX = 96
	goto r
s:
	aZ = 96
	goto t
L:
	a0 = base.I32_wrap_i64(ej)
	goto M
N:
	f = base.I32_wrap_i64(ek)
	goto O
P:
	a2 = 25494080
	goto Q
R:
	a3 = 25493792
	goto S
T:
	a5 = l2 << 2
	if a5 == 0 {
		d = e
		goto a
	}
	base.MemoryCopy(m, g, f, a5)
	m.StepsLeft = b
	return 1
p:
	as = cw
	cy = b8
	at = cx
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*float32)(unsafe.Add(a, uint32(at))) = base.F32_convert_i32_u(eZ)
	cz = 1
	cA = cy - cz
	if cA != 0 {
		as = as + cz
		cy = cA
		at = at + 4
		goto ac
	}
	d = e
	goto a
ab:
	aq = f
	cn = l2
	ar = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	cp = co << 16 & -2147483648
	x = co & 32767
	if x != 0 {
		goto ae
	}
	cu = cp
af:
	*(*float32)(unsafe.Add(a, uint32(ar))) = base.F32_demote_f64(base.F64_reinterpret_i64(base.I64_extend_i32_u(cu) << 32))
	cv = cn - 1
	if cv != 0 {
		aq = aq + 2
		cn = cv
		ar = ar + 4
		goto ad
	}
	d = e
	goto a
U:
	am = (l2 - P) & 3
	if am == 0 {
		goto ag
	}
	an = f
	cd = am
	ao = g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	*(*float32)(unsafe.Add(a, uint32(ao))) = base.F32_convert_i32_s(eU)
	ce = 1
	cf = an + ce
	cg = ao + 4
	ch = cd - ce
	if ch != 0 {
		an = cf
		cd = ch
		ao = cg
		goto ah
	}
	ci = cf
	cj = cg
	ck = am + P
ai:
	if 4294967292 < uint32(P-l2) {
		d = e
		goto a
	}
	v = ci
	cl = l2 - ck
	w = cj
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	*(*float32)(unsafe.Add(a, uint32(w))) = base.F32_convert_i32_s(eV)
	ap = 4
	eW = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	*(*float32)(unsafe.Add(a, uint32(w+ap))) = base.F32_convert_i32_s(eW)
	eX = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	*(*float32)(unsafe.Add(a, uint32(w+8))) = base.F32_convert_i32_s(eX)
	eY = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	*(*float32)(unsafe.Add(a, uint32(w+12))) = base.F32_convert_i32_s(eY)
	cm = cl - ap
	if cm != 0 {
		v = v + ap
		cl = cm
		w = w + 16
		goto aj
	}
	d = e
	goto a
V:
	b7 = 3
	b8 = l2 & b7
	if uint32(l2-1) < uint32(b7) {
		cw = f
		cx = g
		goto p
	}
	t = f
	b9 = l2 & -4
	u = g
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*float32)(unsafe.Add(a, uint32(u))) = base.F32_convert_i32_u(eQ)
	al = 4
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*float32)(unsafe.Add(a, uint32(u+al))) = base.F32_convert_i32_u(eR)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	*(*float32)(unsafe.Add(a, uint32(u+8))) = base.F32_convert_i32_u(eS)
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*float32)(unsafe.Add(a, uint32(u+12))) = base.F32_convert_i32_u(eT)
	ca = u + 16
	cb = t + al
	cc = b9 - al
	if cc != 0 {
		t = cb
		b9 = cc
		u = ca
		goto ak
	}
	if b8 != 0 {
		cw = cb
		cx = ca
		goto p
	}
	m.StepsLeft = b
	return 1
W:
	bW = 3
	bX = l2 & bW
	if uint32(bW) <= uint32(l2-1) {
		goto al
	}
	b3 = f
	b4 = g
am:
	aj = b3
	b5 = bX
	ak = b4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*int16)(unsafe.Add(a, uint32(aj))))
	*(*float32)(unsafe.Add(a, uint32(ak))) = base.F32_convert_i32_s(eP)
	b6 = b5 - 1
	if b6 != 0 {
		aj = aj + 2
		b5 = b6
		ak = ak + 4
		goto an
	}
	d = e
	goto a
X:
	bL = 3
	bM = l2 & bL
	if uint32(bL) <= uint32(l2-1) {
		goto ao
	}
	bS = f
	bT = g
ap:
	ag = bS
	bU = bM
	ah = bT
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	*(*float32)(unsafe.Add(a, uint32(ah))) = base.F32_convert_i32_u(eK)
	bV = bU - 1
	if bV != 0 {
		ag = ag + 2
		bU = bV
		ah = ah + 4
		goto aq
	}
	d = e
	goto a
Y:
	bx = 3
	by = l2 & bx
	if uint32(bx) <= uint32(l2-1) {
		goto ar
	}
	bG = f
	bH = g
as:
	ad = bG
	bI = by
	ae = bH
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*float32)(unsafe.Add(a, uint32(ae))) = base.F32_convert_i32_s(eF)
	bJ = 4
	bK = bI - 1
	if bK != 0 {
		ad = ad + bJ
		bI = bK
		ae = ae + bJ
		goto at
	}
	d = e
	goto a
Z:
	bj = 3
	bk = l2 & bj
	if uint32(bj) <= uint32(l2-1) {
		goto au
	}
	bs = f
	bt = g
av:
	aa = bs
	bu = bk
	ab = bt
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*float32)(unsafe.Add(a, uint32(ab))) = base.F32_convert_i32_u(eA)
	bv = 4
	bw = bu - 1
	if bw != 0 {
		aa = aa + bv
		bu = bw
		ab = ab + bv
		goto aw
	}
	d = e
	goto a
aa:
	a6 = 3
	a7 = l2 & a6
	if uint32(a6) <= uint32(l2-1) {
		goto ax
	}
	bf = f
	bg = g
ay:
	X = bf
	bh = a7
	Y = bg
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*float64)(unsafe.Add(a, uint32(X)))
	*(*float32)(unsafe.Add(a, uint32(Y))) = base.F32_demote_f64(fM)
	bi = bh - 1
	if bi != 0 {
		X = X + 8
		bh = bi
		Y = Y + 4
		goto az
	}
	d = e
	goto a
ax:
	i = f
	a8 = l2 & -4
	j = g
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*float64)(unsafe.Add(a, uint32(i)))
	*(*float32)(unsafe.Add(a, uint32(j))) = base.F32_demote_f64(fI)
	a9 = 4
	ba = 8
	fJ = *(*float64)(unsafe.Add(a, uint32(i+ba)))
	*(*float32)(unsafe.Add(a, uint32(j+a9))) = base.F32_demote_f64(fJ)
	bb = 16
	fK = *(*float64)(unsafe.Add(a, uint32(i+bb)))
	*(*float32)(unsafe.Add(a, uint32(j+ba))) = base.F32_demote_f64(fK)
	fL = *(*float64)(unsafe.Add(a, uint32(i+24)))
	*(*float32)(unsafe.Add(a, uint32(j+12))) = base.F32_demote_f64(fL)
	bc = j + bb
	bd = i + 32
	be = a8 - a9
	if be != 0 {
		i = bd
		a8 = be
		j = bc
		goto aA
	}
	if a7 == 0 {
		d = e
		goto a
	}
	bf = bd
	bg = bc
	goto ay
au:
	k = f
	bl = l2 & -4
	l = g
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float32)(unsafe.Add(a, uint32(l))) = base.F32_convert_i32_u(ew)
	Z = 4
	ex = *(*int32)(unsafe.Add(a, uint32(k+Z)))
	*(*float32)(unsafe.Add(a, uint32(l+Z))) = base.F32_convert_i32_u(ex)
	bm = 8
	ey = *(*int32)(unsafe.Add(a, uint32(k+bm)))
	*(*float32)(unsafe.Add(a, uint32(l+bm))) = base.F32_convert_i32_u(ey)
	bn = 12
	ez = *(*int32)(unsafe.Add(a, uint32(k+bn)))
	*(*float32)(unsafe.Add(a, uint32(l+bn))) = base.F32_convert_i32_u(ez)
	bo = 16
	bp = l + bo
	bq = k + bo
	br = bl - Z
	if br != 0 {
		k = bq
		bl = br
		l = bp
		goto aB
	}
	if bk == 0 {
		d = e
		goto a
	}
	bs = bq
	bt = bp
	goto av
ar:
	n = f
	bz = l2 & -4
	o = g
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float32)(unsafe.Add(a, uint32(o))) = base.F32_convert_i32_s(eB)
	ac = 4
	eC = *(*int32)(unsafe.Add(a, uint32(n+ac)))
	*(*float32)(unsafe.Add(a, uint32(o+ac))) = base.F32_convert_i32_s(eC)
	bA = 8
	eD = *(*int32)(unsafe.Add(a, uint32(n+bA)))
	*(*float32)(unsafe.Add(a, uint32(o+bA))) = base.F32_convert_i32_s(eD)
	bB = 12
	eE = *(*int32)(unsafe.Add(a, uint32(n+bB)))
	*(*float32)(unsafe.Add(a, uint32(o+bB))) = base.F32_convert_i32_s(eE)
	bC = 16
	bD = o + bC
	bE = n + bC
	bF = bz - ac
	if bF != 0 {
		n = bE
		bz = bF
		o = bD
		goto aC
	}
	if by == 0 {
		d = e
		goto a
	}
	bG = bE
	bH = bD
	goto as
ao:
	p = f
	bN = l2 & -4
	q = g
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*float32)(unsafe.Add(a, uint32(q))) = base.F32_convert_i32_u(eG)
	af = 4
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	*(*float32)(unsafe.Add(a, uint32(q+af))) = base.F32_convert_i32_u(eH)
	bO = 8
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(p+af))))
	*(*float32)(unsafe.Add(a, uint32(q+bO))) = base.F32_convert_i32_u(eI)
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	*(*float32)(unsafe.Add(a, uint32(q+12))) = base.F32_convert_i32_u(eJ)
	bP = q + 16
	bQ = p + bO
	bR = bN - af
	if bR != 0 {
		p = bQ
		bN = bR
		q = bP
		goto aD
	}
	if bM == 0 {
		d = e
		goto a
	}
	bS = bQ
	bT = bP
	goto ap
al:
	r = f
	bY = l2 & -4
	s = g
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*int16)(unsafe.Add(a, uint32(r))))
	*(*float32)(unsafe.Add(a, uint32(s))) = base.F32_convert_i32_s(eL)
	ai = 4
	eM = int32(*(*int16)(unsafe.Add(a, uint32(r+2))))
	*(*float32)(unsafe.Add(a, uint32(s+ai))) = base.F32_convert_i32_s(eM)
	bZ = 8
	eN = int32(*(*int16)(unsafe.Add(a, uint32(r+ai))))
	*(*float32)(unsafe.Add(a, uint32(s+bZ))) = base.F32_convert_i32_s(eN)
	eO = int32(*(*int16)(unsafe.Add(a, uint32(r+6))))
	*(*float32)(unsafe.Add(a, uint32(s+12))) = base.F32_convert_i32_s(eO)
	b0 = s + 16
	b1 = r + bZ
	b2 = bY - ai
	if b2 != 0 {
		r = b1
		bY = b2
		s = b0
		goto aE
	}
	if bX == 0 {
		d = e
		goto a
	}
	b3 = b1
	b4 = b0
	goto am
ag:
	ci = f
	cj = g
	ck = P
	goto ai
ae:
	cq = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(x)))%32)) | int64(cp))
	if uint32(x) <= 1023 {
		goto aF
	}
	cs = x
	ct = cq
aG:
	cu = ct + cs<<10
	goto af
aF:
	cr = base.I32_clz(x) - 21
	cs = x << (uint(cr) % 32)
	ct = cq - cr<<20
	goto aG
u:
	cB = base.I32_wrap_i64(el)
	goto v
c:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3&-1048576)+32))
	y = l2 * Q
	m.StepsLeft = b - 1
	cH = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto aH
	}
	c = cH
aI:
	if y != 0 {
		goto aJ
	}
aK:
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	aw = *(*int32)(unsafe.Add(a, uint32(fd)))
	cL = 25494368
	if uint32(aw) < uint32(cL) {
		goto aL
	}
	cM = cL
aM:
	if uint32(aw) < 25494080 {
		goto aN
	}
	cN = cM
aO:
	S = base.I32_div_s(aw-cN, int32(24))
	switch S {
	case 0:
		goto aP
	case 1, 8:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	case 6:
		goto b
	case 7:
		goto aV
	default:
	case 11:
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Q = 2
	goto c
E:
	Q = 16
	goto c
D:
	Q = 8
	goto c
B:
	Q = 4
	goto c
C:
	cF = l2 << 2
	if cF != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b
	return 1
w:
	cD = 25494080
	goto x
y:
	cE = 25493792
	goto z
aX:
	em = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if em&-4294967296 != -523986010112 {
		goto aZ
	}
	cG = 0
a0:
	base.MemoryCopy(m, h, cG, cF)
	goto aY
aZ:
	cG = base.I32_wrap_i64(em)
	goto a0
aH:
	R = 0
	e5 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e5+172)))
	cJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cJ)+68))
	if cI != e6 {
		av = R
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cI)+112))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+968))
	if e8 != 0 {
		av = R
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, cJ+832)
	a = m.M
	b = m.StepsLeft
	switch R {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if T == 0 {
		d = R
		goto a
	}
	c = T
	goto aI
e:
	T = av
	goto f
a1:
	m.StepsLeft = b - 1
	fb = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	av = fb
	goto e
a3:
	m.StepsLeft = b - 1
	fa = Fn1064(m, R, y)
	a = m.M
	b = m.StepsLeft
	T = fa
	goto f
a2:
	m.StepsLeft = b - 1
	e9 = Fn1063(m, y, 1)
	a = m.M
	b = m.StepsLeft
	T = e9
	goto f
aJ:
	en = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if en&-4294967296 != -523986010112 {
		goto a4
	}
	cK = 0
a5:
	base.MemoryCopy(m, c, cK, y)
	goto aK
a4:
	cK = base.I32_wrap_i64(en)
	goto a5
a6:
	N = c
	dL = l2 & -4
	O = h
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*float64)(unsafe.Add(a, uint32(N)))
	*(*float32)(unsafe.Add(a, uint32(O))) = base.F32_demote_f64(fN)
	dM = 4
	dN = 8
	fO = *(*float64)(unsafe.Add(a, uint32(N+dN)))
	*(*float32)(unsafe.Add(a, uint32(O+dM))) = base.F32_demote_f64(fO)
	dO = 16
	fP = *(*float64)(unsafe.Add(a, uint32(N+dO)))
	*(*float32)(unsafe.Add(a, uint32(O+dN))) = base.F32_demote_f64(fP)
	fQ = *(*float64)(unsafe.Add(a, uint32(N+24)))
	*(*float32)(unsafe.Add(a, uint32(O+12))) = base.F32_demote_f64(fQ)
	dP = O + dO
	dQ = N + 32
	dR = dL - dM
	if dR != 0 {
		N = dQ
		dL = dR
		O = dP
		goto a7
	}
	if cP != 0 {
		ef = dQ
		eg = dP
		goto j
	}
	goto b
aW:
	dC = l2
	aG = h
	aH = c
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	dE = dD << 16 & -2147483648
	L = dD & 32767
	if L != 0 {
		goto a9
	}
	dJ = dE
ba:
	*(*float32)(unsafe.Add(a, uint32(aG))) = base.F32_demote_f64(base.F64_reinterpret_i64(base.I64_extend_i32_u(dJ) << 32))
	dK = dC - 1
	if dK != 0 {
		dC = dK
		aG = aG + 4
		aH = aH + 2
		goto a8
	}
	goto b
bb:
	J = c
	dv = l2 & -4
	K = h
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*float32)(unsafe.Add(a, uint32(K))) = base.F32_convert_i32_u(fz)
	aF = 4
	fA = *(*int32)(unsafe.Add(a, uint32(J+aF)))
	*(*float32)(unsafe.Add(a, uint32(K+aF))) = base.F32_convert_i32_u(fA)
	dw = 8
	fB = *(*int32)(unsafe.Add(a, uint32(J+dw)))
	*(*float32)(unsafe.Add(a, uint32(K+dw))) = base.F32_convert_i32_u(fB)
	dx = 12
	fC = *(*int32)(unsafe.Add(a, uint32(J+dx)))
	*(*float32)(unsafe.Add(a, uint32(K+dx))) = base.F32_convert_i32_u(fC)
	dy = 16
	dz = K + dy
	dA = J + dy
	dB = dv - aF
	if dB != 0 {
		J = dA
		dv = dB
		K = dz
		goto bc
	}
	if cR != 0 {
		ea = dA
		eb = dz
		goto k
	}
	goto b
bd:
	H = c
	do = l2 & -4
	I = h
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*float32)(unsafe.Add(a, uint32(I))) = base.F32_convert_i32_s(fv)
	aE = 4
	fw = *(*int32)(unsafe.Add(a, uint32(H+aE)))
	*(*float32)(unsafe.Add(a, uint32(I+aE))) = base.F32_convert_i32_s(fw)
	dp = 8
	fx = *(*int32)(unsafe.Add(a, uint32(H+dp)))
	*(*float32)(unsafe.Add(a, uint32(I+dp))) = base.F32_convert_i32_s(fx)
	dq = 12
	fy = *(*int32)(unsafe.Add(a, uint32(H+dq)))
	*(*float32)(unsafe.Add(a, uint32(I+dq))) = base.F32_convert_i32_s(fy)
	dr = 16
	ds = I + dr
	dt = H + dr
	du = do - aE
	if du != 0 {
		H = dt
		do = du
		I = ds
		goto be
	}
	if cT != 0 {
		d5 = dt
		d6 = ds
		goto l
	}
	goto b
bf:
	F = c
	dj = l2 & -4
	G = h
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*float32)(unsafe.Add(a, uint32(G))) = base.F32_convert_i32_u(fr)
	aD = 4
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	*(*float32)(unsafe.Add(a, uint32(G+aD))) = base.F32_convert_i32_u(fs)
	dk = 8
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(F+aD))))
	*(*float32)(unsafe.Add(a, uint32(G+dk))) = base.F32_convert_i32_u(ft)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(F+6))))
	*(*float32)(unsafe.Add(a, uint32(G+12))) = base.F32_convert_i32_u(fu)
	dl = G + 16
	dm = F + dk
	dn = dj - aD
	if dn != 0 {
		F = dm
		dj = dn
		G = dl
		goto bg
	}
	if cV != 0 {
		d1 = dm
		d2 = dl
		goto m
	}
	goto b
bh:
	D = c
	de = l2 & -4
	E = h
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*int16)(unsafe.Add(a, uint32(D))))
	*(*float32)(unsafe.Add(a, uint32(E))) = base.F32_convert_i32_s(fn)
	aC = 4
	fo = int32(*(*int16)(unsafe.Add(a, uint32(D+2))))
	*(*float32)(unsafe.Add(a, uint32(E+aC))) = base.F32_convert_i32_s(fo)
	df = 8
	fp = int32(*(*int16)(unsafe.Add(a, uint32(D+aC))))
	*(*float32)(unsafe.Add(a, uint32(E+df))) = base.F32_convert_i32_s(fp)
	fq = int32(*(*int16)(unsafe.Add(a, uint32(D+6))))
	*(*float32)(unsafe.Add(a, uint32(E+12))) = base.F32_convert_i32_s(fq)
	dg = E + 16
	dh = D + df
	di = de - aC
	if di != 0 {
		D = dh
		de = di
		E = dg
		goto bi
	}
	if cX != 0 {
		dX = dh
		dY = dg
		goto n
	}
	goto b
bj:
	B = c
	da = l2 & -4
	C = h
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*float32)(unsafe.Add(a, uint32(C))) = base.F32_convert_i32_u(fj)
	aB = 4
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	*(*float32)(unsafe.Add(a, uint32(C+aB))) = base.F32_convert_i32_u(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	*(*float32)(unsafe.Add(a, uint32(C+8))) = base.F32_convert_i32_u(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	*(*float32)(unsafe.Add(a, uint32(C+12))) = base.F32_convert_i32_u(fm)
	db = C + 16
	dc = B + aB
	dd = da - aB
	if dd != 0 {
		B = dc
		da = dd
		C = db
		goto bk
	}
	if cZ != 0 {
		dS = dc
		dT = db
		goto o
	}
	goto b
aP:
	ax = (l2 - S) & 3
	if ax == 0 {
		goto bl
	}
	ay = c
	c0 = ax
	az = h
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	*(*float32)(unsafe.Add(a, uint32(az))) = base.F32_convert_i32_s(fe)
	c1 = 1
	c2 = ay + c1
	c3 = az + 4
	c4 = c0 - c1
	if c4 != 0 {
		ay = c2
		c0 = c4
		az = c3
		goto bm
	}
	c5 = c2
	c6 = c3
	c7 = ax + S
bn:
	if 4294967292 < uint32(S-l2) {
		goto b
	}
	z = c5
	c8 = l2 - c7
	A = c6
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	*(*float32)(unsafe.Add(a, uint32(A))) = base.F32_convert_i32_s(ff)
	aA = 4
	fg = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	*(*float32)(unsafe.Add(a, uint32(A+aA))) = base.F32_convert_i32_s(fg)
	fh = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	*(*float32)(unsafe.Add(a, uint32(A+8))) = base.F32_convert_i32_s(fh)
	fi = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	*(*float32)(unsafe.Add(a, uint32(A+12))) = base.F32_convert_i32_s(fi)
	c9 = c8 - aA
	if c9 != 0 {
		z = z + aA
		c8 = c9
		A = A + 16
		goto bo
	}
	goto b
aQ:
	cY = 3
	cZ = l2 & cY
	if uint32(cY) <= uint32(l2-1) {
		goto bj
	}
	dS = c
	dT = h
	goto o
aR:
	cW = 3
	cX = l2 & cW
	if uint32(cW) <= uint32(l2-1) {
		goto bh
	}
	dX = c
	dY = h
	goto n
aS:
	cU = 3
	cV = l2 & cU
	if uint32(cU) <= uint32(l2-1) {
		goto bf
	}
	d1 = c
	d2 = h
	goto m
aT:
	cS = 3
	cT = l2 & cS
	if uint32(cS) <= uint32(l2-1) {
		goto bd
	}
	d5 = c
	d6 = h
	goto l
aU:
	cQ = 3
	cR = l2 & cQ
	if uint32(cQ) <= uint32(l2-1) {
		goto bb
	}
	ea = c
	eb = h
	goto k
aV:
	cO = 3
	cP = l2 & cO
	if uint32(cO) <= uint32(l2-1) {
		goto a6
	}
	ef = c
	eg = h
	goto j
aL:
	cM = 25494080
	goto aM
aN:
	cN = 25493792
	goto aO
bl:
	c5 = c
	c6 = h
	c7 = S
	goto bn
a9:
	dF = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(L)))%32)) | int64(dE))
	if uint32(L) <= 1023 {
		goto bp
	}
	dH = L
	dI = dF
bq:
	dJ = dI + dH<<10
	goto ba
bp:
	dG = base.I32_clz(L) - 21
	dH = L << (uint(dG) % 32)
	dI = dF - dG<<20
	goto bq
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, U, eg, eh, ei, ej, aK, ek, aL, aM, el, aN, V, aO, g, f int32
	var em, en, W, aP, aQ, aR, aS, aT, P, aU, aV, i, aW, j, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, X, a5, Y, a6, a7, a8, k, a9, l, eo int32
	var ba, bb, ep, bc, eq, er, bd, be, bf, bg, bh, Z, bi, aa, es, bj int32
	var bk, bl, n, bm, o, et, bn, bo, eu, bp, ev, ew, bq, br, bs, bt int32
	var bu, ab, bv, ac, ex, bw, bx, by, p, bz, q, ey, bA, ez, bB, eA int32
	var eB, bC, bD, bE, bF, bG, ad, bH, ae, eC, bI, bJ, bK, r, bL, s int32
	var eD, bM, eE, bN, eF, eG, bO, bP, bQ, bR, bS, af, bT, ag, eH, bU int32
	var bV, bW, t, bX, u, eI, eJ, eK, eL, bY, bZ, b0, b1, ah, ai, b2 int32
	var aj, eM, b3, b4, b5, b6, b7, b8, b9, v, ca, w, eN, eO, eP, eQ int32
	var cb, cc, ak, cd, al, ce, cf, x, cg, ch, ci, cj, ck, cl, cm, cn int32
	var am, co, an, eR, cp, cq, cr, h, eS, eT, ao, cs, ct, cu, eU, cv int32
	var cw, Q, eV, eW, y, cx, R, eX, cy, cz, eY, eZ, e0, e1, e2, e3 int32
	var ap, T, c, cA, e4, e5, aq, cB, cC, cD, S, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, ar, as, cQ, at, e6, cR, cS, cT, cU int32
	var cV, cW, cX, z, cY, A, e7, e8, e9, fa, cZ, c0, B, c1, C, fb int32
	var fc, fd, fe, c2, c3, c4, c5, D, c6, E, ff, c7, fg, c8, fh, fi int32
	var c9, da, db, F, dc, G, fj, dd, fk, de, fl, fm, df, dg, dh, H int32
	var di, I, fn, dj, dk, fo, dl, fp, fq, dm, dn, do, J, dp, K, fr int32
	var dq, dr, fs, ds, ft, fu, dt, du, dv, dw, au, av, dx, dy, L, dz int32
	var dA, dB, dC, dD, dE, N, dF, O, dG, dH, dI, dJ, dK, dL, d, dM int32
	var dN, aw, dO, ax, fv, dP, dQ, dR, dS, ay, dT, az, fw, dU, dV, dW int32
	var aA, dX, aB, fx, dY, dZ, d0, aC, d1, aD, fy, d2, d3, d4, aE, d5 int32
	var aF, fz, d6, d7, d8, aG, d9, aH, ea int32
	var aI, aJ, eb, ec, ed, ee, ef int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ float32
	e = 1
	if l2 == 0 {
		d = e
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aI&-4294967296 != -498216206336 {
		goto g
	}
	U = l1 + 16
	aJ = *(*int64)(unsafe.Add(a, uint32(U)))
	if aJ&-4294967296 != -498216206336 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg-16))))
	if eh&8 == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei-16))))
	if ej&8 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aI)+16)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ek != 0 {
		goto q
	}
	aL = 24
r:
	aM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aJ)+16)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if el != 0 {
		goto s
	}
	aN = 24
t:
	if aK+aL != aM+aN {
		V = U
		goto d
	}
i:
	ed = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if ed&-4294967296 != -523986010112 {
		goto u
	}
	cr = 0
v:
	h = l3<<3 + cr
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	ao = *(*int32)(unsafe.Add(a, uint32(eT)))
	cs = 25494368
	if uint32(ao) < uint32(cs) {
		goto w
	}
	ct = cs
x:
	if uint32(ao) < 25494080 {
		goto y
	}
	cu = ct
z:
	eU = base.I32_div_s(ao-cu, int32(24))
	switch eU {
	case 0, 1, 8:
		Q = 1
		goto c
	case 2, 3, 11:
		goto A
	case 4, 5, 6:
		goto B
	case 7:
		goto C
	case 9, 10, 13:
		goto D
	default:
	case 14:
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
j:
	aG = d7
	d9 = cF
	aH = d8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*float32)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_promote_f32(fJ)
	ea = d9 - 1
	if ea != 0 {
		aG = aG + 4
		d9 = ea
		aH = aH + 8
		goto F
	}
	goto b
k:
	aE = d3
	d5 = cH
	aF = d4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_convert_i32_u(fz)
	d6 = d5 - 1
	if d6 != 0 {
		aE = aE + 4
		d5 = d6
		aF = aF + 8
		goto G
	}
	goto b
l:
	aC = dZ
	d1 = cJ
	aD = d0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_s(fy)
	d2 = d1 - 1
	if d2 != 0 {
		aC = aC + 4
		d1 = d2
		aD = aD + 8
		goto H
	}
	goto b
m:
	aA = dV
	dX = cL
	aB = dW
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_convert_i32_u(fx)
	dY = dX - 1
	if dY != 0 {
		aA = aA + 2
		dX = dY
		aB = aB + 8
		goto I
	}
	goto b
n:
	ay = dR
	dT = cN
	az = dS
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*int16)(unsafe.Add(a, uint32(ay))))
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_s(fw)
	dU = dT - 1
	if dU != 0 {
		ay = ay + 2
		dT = dU
		az = az + 8
		goto J
	}
	goto b
o:
	aw = dM
	dO = cP
	ax = dN
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_convert_i32_u(fv)
	dP = 1
	dQ = dO - dP
	if dQ != 0 {
		aw = aw + dP
		dO = dQ
		ax = ax + 8
		goto K
	}
	goto b
a:
	m.StepsLeft = b
	return d
d:
	eb = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if eb&-4294967296 != -523986010112 {
		goto L
	}
	aO = 0
M:
	g = l3<<3 + aO
	ec = *(*int64)(unsafe.Add(a, uint32(V)+24))
	if ec&-4294967296 != -523986010112 {
		goto N
	}
	f = 0
O:
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	W = *(*int32)(unsafe.Add(a, uint32(en)))
	aP = 25494368
	if uint32(W) < uint32(aP) {
		goto P
	}
	aQ = aP
Q:
	if uint32(W) < 25494080 {
		goto R
	}
	aR = aQ
S:
	aS = W - aR
	if aS == 168 {
		goto T
	}
	P = base.I32_div_s(aS, int32(24))
	switch P {
	case 0:
		goto U
	case 1, 8:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		d = e
		goto a
	default:
	case 11:
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.I32_wrap_i64(aI) == base.I32_wrap_i64(aJ) {
		goto i
	}
	V = U
	goto d
g:
	if l0 == l1 {
		goto i
	}
	V = l1 + 16
	goto d
q:
	aL = 96
	goto r
s:
	aN = 96
	goto t
L:
	aO = base.I32_wrap_i64(eb)
	goto M
N:
	f = base.I32_wrap_i64(ec)
	goto O
P:
	aQ = 25494080
	goto Q
R:
	aR = 25493792
	goto S
T:
	aT = l2 << 3
	if aT == 0 {
		d = e
		goto a
	}
	base.MemoryCopy(m, g, f, aT)
	m.StepsLeft = b
	return 1
p:
	am = cm
	co = bW
	an = cn
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_convert_i32_u(eR)
	cp = 1
	cq = co - cp
	if cq != 0 {
		am = am + cp
		co = cq
		an = an + 8
		goto ac
	}
	d = e
	goto a
ab:
	ak = f
	cd = l2
	al = g
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	cf = ce << 16 & -2147483648
	x = ce & 32767
	if x != 0 {
		goto ae
	}
	ck = cf
af:
	*(*int64)(unsafe.Add(a, uint32(al))) = base.I64_extend_i32_u(ck) << 32
	cl = cd - 1
	if cl != 0 {
		ak = ak + 2
		cd = cl
		al = al + 8
		goto ad
	}
	d = e
	goto a
U:
	ah = (l2 - P) & 3
	if ah == 0 {
		goto ag
	}
	ai = f
	b2 = ah
	aj = g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_s(eM)
	b3 = 1
	b4 = ai + b3
	b5 = aj + 8
	b6 = b2 - b3
	if b6 != 0 {
		ai = b4
		b2 = b6
		aj = b5
		goto ah
	}
	b7 = b4
	b8 = b5
	b9 = ah + P
ai:
	if 4294967292 < uint32(P-l2) {
		d = e
		goto a
	}
	v = b7
	ca = l2 - b9
	w = b8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_s(eN)
	eO = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	*(*float64)(unsafe.Add(a, uint32(w+8))) = base.F64_convert_i32_s(eO)
	eP = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	*(*float64)(unsafe.Add(a, uint32(w+16))) = base.F64_convert_i32_s(eP)
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	*(*float64)(unsafe.Add(a, uint32(w+24))) = base.F64_convert_i32_s(eQ)
	cb = 4
	cc = ca - cb
	if cc != 0 {
		v = v + cb
		ca = cc
		w = w + 32
		goto aj
	}
	d = e
	goto a
V:
	bV = 3
	bW = l2 & bV
	if uint32(l2-1) < uint32(bV) {
		cm = f
		cn = g
		goto p
	}
	t = f
	bX = l2 & -4
	u = g
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(eI)
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*float64)(unsafe.Add(a, uint32(u+8))) = base.F64_convert_i32_u(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	*(*float64)(unsafe.Add(a, uint32(u+16))) = base.F64_convert_i32_u(eK)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*float64)(unsafe.Add(a, uint32(u+24))) = base.F64_convert_i32_u(eL)
	bY = u + 32
	bZ = 4
	b0 = t + bZ
	b1 = bX - bZ
	if b1 != 0 {
		t = b0
		bX = b1
		u = bY
		goto ak
	}
	if bW != 0 {
		cm = b0
		cn = bY
		goto p
	}
	m.StepsLeft = b
	return 1
W:
	bJ = 3
	bK = l2 & bJ
	if uint32(bJ) <= uint32(l2-1) {
		goto al
	}
	bR = f
	bS = g
am:
	af = bR
	bT = bK
	ag = bS
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = int32(*(*int16)(unsafe.Add(a, uint32(af))))
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_convert_i32_s(eH)
	bU = bT - 1
	if bU != 0 {
		af = af + 2
		bT = bU
		ag = ag + 8
		goto an
	}
	d = e
	goto a
X:
	bx = 3
	by = l2 & bx
	if uint32(bx) <= uint32(l2-1) {
		goto ao
	}
	bF = f
	bG = g
ap:
	ad = bF
	bH = by
	ae = bG
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_convert_i32_u(eC)
	bI = bH - 1
	if bI != 0 {
		ad = ad + 2
		bH = bI
		ae = ae + 8
		goto aq
	}
	d = e
	goto a
Y:
	bk = 3
	bl = l2 & bk
	if uint32(bk) <= uint32(l2-1) {
		goto ar
	}
	bt = f
	bu = g
as:
	ab = bt
	bv = bl
	ac = bu
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_s(ex)
	bw = bv - 1
	if bw != 0 {
		ab = ab + 4
		bv = bw
		ac = ac + 8
		goto at
	}
	d = e
	goto a
Z:
	a7 = 3
	a8 = l2 & a7
	if uint32(a7) <= uint32(l2-1) {
		goto au
	}
	bg = f
	bh = g
av:
	Z = bg
	bi = a8
	aa = bh
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(es)
	bj = bi - 1
	if bj != 0 {
		Z = Z + 4
		bi = bj
		aa = aa + 8
		goto aw
	}
	d = e
	goto a
aa:
	aU = 3
	aV = l2 & aU
	if uint32(aU) <= uint32(l2-1) {
		goto ax
	}
	a3 = f
	a4 = g
ay:
	X = a3
	a5 = aV
	Y = a4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*float32)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_promote_f32(fE)
	a6 = a5 - 1
	if a6 != 0 {
		X = X + 4
		a5 = a6
		Y = Y + 8
		goto az
	}
	d = e
	goto a
ax:
	i = f
	aW = l2 & -4
	j = g
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*float32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_promote_f32(fA)
	aX = 8
	aY = 4
	fB = *(*float32)(unsafe.Add(a, uint32(i+aY)))
	*(*float64)(unsafe.Add(a, uint32(j+aX))) = base.F64_promote_f32(fB)
	aZ = 16
	fC = *(*float32)(unsafe.Add(a, uint32(i+aX)))
	*(*float64)(unsafe.Add(a, uint32(j+aZ))) = base.F64_promote_f32(fC)
	fD = *(*float32)(unsafe.Add(a, uint32(i+12)))
	*(*float64)(unsafe.Add(a, uint32(j+24))) = base.F64_promote_f32(fD)
	a0 = j + 32
	a1 = i + aZ
	a2 = aW - aY
	if a2 != 0 {
		i = a1
		aW = a2
		j = a0
		goto aA
	}
	if aV == 0 {
		d = e
		goto a
	}
	a3 = a1
	a4 = a0
	goto ay
au:
	k = f
	a9 = l2 & -4
	l = g
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(eo)
	ba = 8
	bb = 4
	ep = *(*int32)(unsafe.Add(a, uint32(k+bb)))
	*(*float64)(unsafe.Add(a, uint32(l+ba))) = base.F64_convert_i32_u(ep)
	bc = 16
	eq = *(*int32)(unsafe.Add(a, uint32(k+ba)))
	*(*float64)(unsafe.Add(a, uint32(l+bc))) = base.F64_convert_i32_u(eq)
	er = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*float64)(unsafe.Add(a, uint32(l+24))) = base.F64_convert_i32_u(er)
	bd = l + 32
	be = k + bc
	bf = a9 - bb
	if bf != 0 {
		k = be
		a9 = bf
		l = bd
		goto aB
	}
	if a8 == 0 {
		d = e
		goto a
	}
	bg = be
	bh = bd
	goto av
ar:
	n = f
	bm = l2 & -4
	o = g
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_s(et)
	bn = 8
	bo = 4
	eu = *(*int32)(unsafe.Add(a, uint32(n+bo)))
	*(*float64)(unsafe.Add(a, uint32(o+bn))) = base.F64_convert_i32_s(eu)
	bp = 16
	ev = *(*int32)(unsafe.Add(a, uint32(n+bn)))
	*(*float64)(unsafe.Add(a, uint32(o+bp))) = base.F64_convert_i32_s(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*float64)(unsafe.Add(a, uint32(o+24))) = base.F64_convert_i32_s(ew)
	bq = o + 32
	br = n + bp
	bs = bm - bo
	if bs != 0 {
		n = br
		bm = bs
		o = bq
		goto aC
	}
	if bl == 0 {
		d = e
		goto a
	}
	bt = br
	bu = bq
	goto as
ao:
	p = f
	bz = l2 & -4
	q = g
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(ey)
	bA = 8
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	*(*float64)(unsafe.Add(a, uint32(q+bA))) = base.F64_convert_i32_u(ez)
	bB = 4
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(p+bB))))
	*(*float64)(unsafe.Add(a, uint32(q+16))) = base.F64_convert_i32_u(eA)
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(p+6))))
	*(*float64)(unsafe.Add(a, uint32(q+24))) = base.F64_convert_i32_u(eB)
	bC = q + 32
	bD = p + bA
	bE = bz - bB
	if bE != 0 {
		p = bD
		bz = bE
		q = bC
		goto aD
	}
	if by == 0 {
		d = e
		goto a
	}
	bF = bD
	bG = bC
	goto ap
al:
	r = f
	bL = l2 & -4
	s = g
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*int16)(unsafe.Add(a, uint32(r))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_s(eD)
	bM = 8
	eE = int32(*(*int16)(unsafe.Add(a, uint32(r+2))))
	*(*float64)(unsafe.Add(a, uint32(s+bM))) = base.F64_convert_i32_s(eE)
	bN = 4
	eF = int32(*(*int16)(unsafe.Add(a, uint32(r+bN))))
	*(*float64)(unsafe.Add(a, uint32(s+16))) = base.F64_convert_i32_s(eF)
	eG = int32(*(*int16)(unsafe.Add(a, uint32(r+6))))
	*(*float64)(unsafe.Add(a, uint32(s+24))) = base.F64_convert_i32_s(eG)
	bO = s + 32
	bP = r + bM
	bQ = bL - bN
	if bQ != 0 {
		r = bP
		bL = bQ
		s = bO
		goto aE
	}
	if bK == 0 {
		d = e
		goto a
	}
	bR = bP
	bS = bO
	goto am
ag:
	b7 = f
	b8 = g
	b9 = P
	goto ai
ae:
	cg = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(x)))%32)) | int64(cf))
	if uint32(x) <= 1023 {
		goto aF
	}
	ci = x
	cj = cg
aG:
	ck = cj + ci<<10
	goto af
aF:
	ch = base.I32_clz(x) - 21
	ci = x << (uint(ch) % 32)
	cj = cg - ch<<20
	goto aG
u:
	cr = base.I32_wrap_i64(ed)
	goto v
c:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV&-1048576)+32))
	y = l2 * Q
	m.StepsLeft = b - 1
	cx = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if cx == 0 {
		goto aH
	}
	c = cx
aI:
	if y != 0 {
		goto aJ
	}
aK:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aq = *(*int32)(unsafe.Add(a, uint32(e5)))
	cB = 25494368
	if uint32(aq) < uint32(cB) {
		goto aL
	}
	cC = cB
aM:
	if uint32(aq) < 25494080 {
		goto aN
	}
	cD = cC
aO:
	S = base.I32_div_s(aq-cD, int32(24))
	switch S {
	case 0:
		goto aP
	case 1, 8:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	case 6:
		goto aV
	case 7:
		goto b
	default:
	case 11:
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Q = 2
	goto c
E:
	Q = 16
	goto c
D:
	Q = 8
	goto c
B:
	Q = 4
	goto c
C:
	cv = l2 << 3
	if cv != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b
	return 1
w:
	ct = 25494080
	goto x
y:
	cu = 25493792
	goto z
aX:
	ee = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if ee&-4294967296 != -523986010112 {
		goto aZ
	}
	cw = 0
a0:
	base.MemoryCopy(m, h, cw, cv)
	goto aY
aZ:
	cw = base.I32_wrap_i64(ee)
	goto a0
aH:
	R = 0
	eX = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eX+172)))
	cz = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(cz)+68))
	if cy != eY {
		ap = R
		goto e
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(cy)+112))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+968))
	if e0 != 0 {
		ap = R
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, cz+832)
	a = m.M
	b = m.StepsLeft
	switch R {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if T == 0 {
		d = R
		goto a
	}
	c = T
	goto aI
e:
	T = ap
	goto f
a1:
	m.StepsLeft = b - 1
	e3 = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	ap = e3
	goto e
a3:
	m.StepsLeft = b - 1
	e2 = Fn1064(m, R, y)
	a = m.M
	b = m.StepsLeft
	T = e2
	goto f
a2:
	m.StepsLeft = b - 1
	e1 = Fn1063(m, y, 1)
	a = m.M
	b = m.StepsLeft
	T = e1
	goto f
aJ:
	ef = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if ef&-4294967296 != -523986010112 {
		goto a4
	}
	cA = 0
a5:
	base.MemoryCopy(m, c, cA, y)
	goto aK
a4:
	cA = base.I32_wrap_i64(ef)
	goto a5
a6:
	N = c
	dF = l2 & -4
	O = h
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*float32)(unsafe.Add(a, uint32(N)))
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_promote_f32(fF)
	dG = 8
	dH = 4
	fG = *(*float32)(unsafe.Add(a, uint32(N+dH)))
	*(*float64)(unsafe.Add(a, uint32(O+dG))) = base.F64_promote_f32(fG)
	dI = 16
	fH = *(*float32)(unsafe.Add(a, uint32(N+dG)))
	*(*float64)(unsafe.Add(a, uint32(O+dI))) = base.F64_promote_f32(fH)
	fI = *(*float32)(unsafe.Add(a, uint32(N+12)))
	*(*float64)(unsafe.Add(a, uint32(O+24))) = base.F64_promote_f32(fI)
	dJ = O + 32
	dK = N + dI
	dL = dF - dH
	if dL != 0 {
		N = dK
		dF = dL
		O = dJ
		goto a7
	}
	if cF != 0 {
		d7 = dK
		d8 = dJ
		goto j
	}
	goto b
aW:
	dw = l2
	au = h
	av = c
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	dy = dx << 16 & -2147483648
	L = dx & 32767
	if L != 0 {
		goto a9
	}
	dD = dy
ba:
	*(*int64)(unsafe.Add(a, uint32(au))) = base.I64_extend_i32_u(dD) << 32
	dE = dw - 1
	if dE != 0 {
		dw = dE
		au = au + 8
		av = av + 2
		goto a8
	}
	goto b
bb:
	J = c
	dp = l2 & -4
	K = h
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(fr)
	dq = 8
	dr = 4
	fs = *(*int32)(unsafe.Add(a, uint32(J+dr)))
	*(*float64)(unsafe.Add(a, uint32(K+dq))) = base.F64_convert_i32_u(fs)
	ds = 16
	ft = *(*int32)(unsafe.Add(a, uint32(J+dq)))
	*(*float64)(unsafe.Add(a, uint32(K+ds))) = base.F64_convert_i32_u(ft)
	fu = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*float64)(unsafe.Add(a, uint32(K+24))) = base.F64_convert_i32_u(fu)
	dt = K + 32
	du = J + ds
	dv = dp - dr
	if dv != 0 {
		J = du
		dp = dv
		K = dt
		goto bc
	}
	if cH != 0 {
		d3 = du
		d4 = dt
		goto k
	}
	goto b
bd:
	H = c
	di = l2 & -4
	I = h
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_s(fn)
	dj = 8
	dk = 4
	fo = *(*int32)(unsafe.Add(a, uint32(H+dk)))
	*(*float64)(unsafe.Add(a, uint32(I+dj))) = base.F64_convert_i32_s(fo)
	dl = 16
	fp = *(*int32)(unsafe.Add(a, uint32(H+dj)))
	*(*float64)(unsafe.Add(a, uint32(I+dl))) = base.F64_convert_i32_s(fp)
	fq = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*float64)(unsafe.Add(a, uint32(I+24))) = base.F64_convert_i32_s(fq)
	dm = I + 32
	dn = H + dl
	do = di - dk
	if do != 0 {
		H = dn
		di = do
		I = dm
		goto be
	}
	if cJ != 0 {
		dZ = dn
		d0 = dm
		goto l
	}
	goto b
bf:
	F = c
	dc = l2 & -4
	G = h
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(fj)
	dd = 8
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	*(*float64)(unsafe.Add(a, uint32(G+dd))) = base.F64_convert_i32_u(fk)
	de = 4
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(F+de))))
	*(*float64)(unsafe.Add(a, uint32(G+16))) = base.F64_convert_i32_u(fl)
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(F+6))))
	*(*float64)(unsafe.Add(a, uint32(G+24))) = base.F64_convert_i32_u(fm)
	df = G + 32
	dg = F + dd
	dh = dc - de
	if dh != 0 {
		F = dg
		dc = dh
		G = df
		goto bg
	}
	if cL != 0 {
		dV = dg
		dW = df
		goto m
	}
	goto b
bh:
	D = c
	c6 = l2 & -4
	E = h
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*int16)(unsafe.Add(a, uint32(D))))
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_s(ff)
	c7 = 8
	fg = int32(*(*int16)(unsafe.Add(a, uint32(D+2))))
	*(*float64)(unsafe.Add(a, uint32(E+c7))) = base.F64_convert_i32_s(fg)
	c8 = 4
	fh = int32(*(*int16)(unsafe.Add(a, uint32(D+c8))))
	*(*float64)(unsafe.Add(a, uint32(E+16))) = base.F64_convert_i32_s(fh)
	fi = int32(*(*int16)(unsafe.Add(a, uint32(D+6))))
	*(*float64)(unsafe.Add(a, uint32(E+24))) = base.F64_convert_i32_s(fi)
	c9 = E + 32
	da = D + c7
	db = c6 - c8
	if db != 0 {
		D = da
		c6 = db
		E = c9
		goto bi
	}
	if cN != 0 {
		dR = da
		dS = c9
		goto n
	}
	goto b
bj:
	B = c
	c1 = l2 & -4
	C = h
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(fb)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	*(*float64)(unsafe.Add(a, uint32(C+8))) = base.F64_convert_i32_u(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	*(*float64)(unsafe.Add(a, uint32(C+16))) = base.F64_convert_i32_u(fd)
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	*(*float64)(unsafe.Add(a, uint32(C+24))) = base.F64_convert_i32_u(fe)
	c2 = C + 32
	c3 = 4
	c4 = B + c3
	c5 = c1 - c3
	if c5 != 0 {
		B = c4
		c1 = c5
		C = c2
		goto bk
	}
	if cP != 0 {
		dM = c4
		dN = c2
		goto o
	}
	goto b
aP:
	ar = (l2 - S) & 3
	if ar == 0 {
		goto bl
	}
	as = c
	cQ = ar
	at = h
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_s(e6)
	cR = 1
	cS = as + cR
	cT = at + 8
	cU = cQ - cR
	if cU != 0 {
		as = cS
		cQ = cU
		at = cT
		goto bm
	}
	cV = cS
	cW = cT
	cX = ar + S
bn:
	if 4294967292 < uint32(S-l2) {
		goto b
	}
	z = cV
	cY = l2 - cX
	A = cW
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_s(e7)
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	*(*float64)(unsafe.Add(a, uint32(A+8))) = base.F64_convert_i32_s(e8)
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	*(*float64)(unsafe.Add(a, uint32(A+16))) = base.F64_convert_i32_s(e9)
	fa = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	*(*float64)(unsafe.Add(a, uint32(A+24))) = base.F64_convert_i32_s(fa)
	cZ = 4
	c0 = cY - cZ
	if c0 != 0 {
		z = z + cZ
		cY = c0
		A = A + 32
		goto bo
	}
	goto b
aQ:
	cO = 3
	cP = l2 & cO
	if uint32(cO) <= uint32(l2-1) {
		goto bj
	}
	dM = c
	dN = h
	goto o
aR:
	cM = 3
	cN = l2 & cM
	if uint32(cM) <= uint32(l2-1) {
		goto bh
	}
	dR = c
	dS = h
	goto n
aS:
	cK = 3
	cL = l2 & cK
	if uint32(cK) <= uint32(l2-1) {
		goto bf
	}
	dV = c
	dW = h
	goto m
aT:
	cI = 3
	cJ = l2 & cI
	if uint32(cI) <= uint32(l2-1) {
		goto bd
	}
	dZ = c
	d0 = h
	goto l
aU:
	cG = 3
	cH = l2 & cG
	if uint32(cG) <= uint32(l2-1) {
		goto bb
	}
	d3 = c
	d4 = h
	goto k
aV:
	cE = 3
	cF = l2 & cE
	if uint32(cE) <= uint32(l2-1) {
		goto a6
	}
	d7 = c
	d8 = h
	goto j
aL:
	cC = 25494080
	goto aM
aN:
	cD = 25493792
	goto aO
bl:
	cV = c
	cW = h
	cX = S
	goto bn
a9:
	dz = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(L)))%32)) | int64(dy))
	if uint32(L) <= 1023 {
		goto bp
	}
	dB = L
	dC = dz
bq:
	dD = dC + dB<<10
	goto ba
bp:
	dA = base.I32_clz(L) - 21
	dB = L << (uint(dA) % 32)
	dC = dz - dA<<20
	goto bq
}
func Fn6383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cJ, e, cK, cL, aZ, a0, B, b, ar, as, C, cM, cN, cO, at, a1 int32
	var au, av, cP, cQ, cR, cS, s, K, D, Y, cT, a2, cU, cV, h, p int32
	var l, cW, cX, w, Z, aa, cY, L, aw, cZ, ab, c0, c1, c2, c3, ac int32
	var c4, bp, c5, c6, bq, c7, c8, c9, br, bs, bt, N, bu, bv, bw, bx int32
	var da, a3, by, db, bz, dc, bA, bB, dd, de, bC, df, a4, dg, bD, dh int32
	var di, dj, dk, bE, dl, dm, a5, dn, do, dp, bF, bG, bH, O, bI, bJ int32
	var bK, bL, dq, bM, bN, dr, bO, ds, bP, bQ, dt, bR, du, a6, dv, dw int32
	var dx, dy, dz, bS, ad, dA, dB, bT, ae, dC, bU, dD, fJ, ax, ay, fK int32
	var dE, dF, dG, dH, dI, bV, bW, bX, bY, bZ, dJ, b0, dK, b1, dL, dM int32
	var b2, af, dN, fL, az, aA, fM, dO, dP, dQ, dR, dS, b3, dT, aB, dU int32
	var b4, b5, b6, dV, dW, dX, a7, dY, fN, aC, dZ, aD, fO, d0, d1, d2 int32
	var E, b7, d3, a8, fP, d4, d5, d6, d7, b8, d8, b9, ca, cb, cc, cd int32
	var d9, ce, ea, eb, ec, ed, f, F, aE, a9, ee, ef, eg, ba, t, aF int32
	var bb, eh, ei, ej, bc, aG, bd, ek, el, em, x, P, y, aH, fQ, aI int32
	var be, en, eo, ep, eq, aJ, i, er, fR, fS, ag, fT, es, cf, fU, Q int32
	var et, cg, fV, bf, fW, fX, ch, ci, eu, ev, ew, aK, ex, ey, bg, ez int32
	var cj, ck, fY, cl, eA, cm, eB, aL, bh, cn, fZ, eC, co, f0, ah, f1 int32
	var cp, cq, eD, eE, eF, aM, eG, eH, bi, eI, g, f2, eJ, eK, eL, aN int32
	var bj, aO, aP, eM, eN, eO, eP, u, R, G, ai, eQ, bk, eR, eS, j int32
	var q, n, eT, eU, z, aj, ak, eV, S, aQ, eW, al, eX, eY, eZ, H int32
	var aR, T, e0, e1, cr, cs, ct, aS, cu, cv, cw, cx, e2, e3, bl, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, cy, cz, U, d, fd, fe, ff, aT int32
	var bm, aU, aV, fg, fh, fi, fj, v, V, I, am, fk, bn, fl, fm, k int32
	var r, o, fn, fo, A, an, ao, fp, W, aW, fq, ap, fr, fs, ft, J int32
	var aX, X, fu, fv, cA, cB, cC, aY, cD, cE, cF, cG, fw, fx, bo, fy int32
	var fz, fA, fB, fC, fD, fE, fF, fG, cH, cI, aq, fH, fI int32
	_, _, _ = fK, fM, fO
	cJ = l0
	e = l1
	cK = l2
	cL = l3
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = e - 3
	a0 = e - 2
	B = e - 1
	b = cJ
	ar = cK
	as = cL
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = e - b
	switch C {
	case 0, 1:
		goto a
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	default:
	}
	if C <= 23 {
		goto L
	}
	if ar == 0 {
		goto M
	}
	f = b + int32(uint32(C)>>1)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 129 <= uint32(C) {
		goto N
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(be) <= uint32(aI) {
		goto O
	}
	if uint32(F) < uint32(aI) {
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(be)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(be) <= uint32(ep) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ep)
Q:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(be)
d:
	eq = 1
	aJ = ar - eq
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	er = as & eq
	if er != 0 {
		goto z
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	if uint32(fR) < uint32(i) {
		goto z
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(fS) <= uint32(i) {
		goto R
	}
	es = b
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cf = es + 1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if uint32(fU) <= uint32(i) {
		es = cf
		goto S
	}
	Q = cf
A:
	if uint32(Q) < uint32(e) {
		goto T
	}
	bf = e
U:
	if uint32(Q) < uint32(bf) {
		goto V
	}
	cj = Q
W:
	ck = cj - 1
	if ck != b {
		goto X
	}
Y:
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(i)
	b = cj
	ar = aJ
	as = 0
	goto s
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fH)
	m.StepsLeft = c
	return
Z:
	m.StepsLeft = c
	return
a:
	goto Z
K:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(l) <= uint32(p) {
		goto aa
	}
	if uint32(h) < uint32(p) {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if uint32(l) <= uint32(h) {
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(h)
	cW = h
	cX = p
ad:
	w = l
	Z = cX
	aa = cW
i:
	cY = e - 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(w&255) <= uint32(L) {
		goto ae
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(L)
	if uint32(aa&255) <= uint32(L) {
		aw = w
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(L)
	if uint32(Z&255) <= uint32(L) {
		aw = w
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	aw = w
t:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if uint32(aw&255) <= uint32(cZ) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(aw)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(c0) <= uint32(ab) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c0)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ab)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(c1) <= uint32(ab) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ab)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(c2) <= uint32(ab) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
	goto a
J:
	cS = e - 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(D) <= uint32(K) {
		goto af
	}
	if uint32(s) < uint32(K) {
		goto ag
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	if uint32(D) <= uint32(s) {
		goto ah
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(s)
ai:
	Y = D
j:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if uint32(Y&255) <= uint32(cT) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(Y)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(cU) <= uint32(a2) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a2)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(cV) <= uint32(a2) {
		goto a
	}
	fH = a2
	fI = cV
	goto B
I:
	at = e - 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(av) <= uint32(au) {
		goto aj
	}
	if uint32(a1) < uint32(au) {
		goto ak
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if uint32(av) <= uint32(cR) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(av)
	m.StepsLeft = c
	return
H:
	cM = e - 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(cO) <= uint32(cN) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(cO)
	m.StepsLeft = c
	return
aj:
	if uint32(au) <= uint32(a1) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(au)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(cQ) <= uint32(cP) {
		goto a
	}
	fH = cP
	fI = cQ
	goto B
ak:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(av)
	m.StepsLeft = c
	return
af:
	if uint32(K) <= uint32(s) {
		goto al
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(s)
	if uint32(D) <= uint32(s) {
		Y = K
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	Y = K
	goto j
al:
	Y = s
	goto j
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	goto ai
ah:
	Y = s
	goto j
aa:
	if uint32(p) <= uint32(h) {
		goto am
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(h)
	if uint32(l) <= uint32(h) {
		goto an
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	w = p
	Z = h
	aa = l
	goto i
am:
	w = h
	Z = l
	aa = p
	goto i
an:
	w = p
	Z = l
	aa = h
	goto i
ab:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	cW = p
	cX = h
	goto ad
ac:
	w = h
	Z = p
	aa = l
	goto i
ae:
	aw = L
	goto t
L:
	c3 = 1
	ac = b + c3
	c4 = base.B2i32(e == b) | base.B2i32(ac == e)
	if as&c3 != 0 {
		goto ao
	}
	if c4 != 0 {
		goto a
	}
	if (b-e)&1 != 0 {
		goto ap
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(bE) < uint32(dl) {
		goto aq
	}
ar:
	dp = ac
	bF = b + 2
as:
	if e-2 == b {
		goto a
	}
	bH = dp
	bI = bF
	bK = bF + 1
	bG = bH
	O = bI
	bJ = bK
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if uint32(bL) < uint32(dq) {
		goto au
	}
av:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32(bR) < uint32(du) {
		goto aw
	}
ax:
	dy = 2
	dz = O + dy
	if e != dz {
		bH = O + 1
		bI = dz
		bK = bJ + dy
		bG = bH
		O = bI
		bJ = bK
		goto at
	}
	goto a
ao:
	if c4 != 0 {
		goto a
	}
	if (b-e)&1 != 0 {
		goto ay
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(bp) < uint32(c5) {
		goto az
	}
aA:
	c9 = ac
	br = b + 2
aB:
	if e-2 == b {
		goto a
	}
	bt = c9
	bu = br
	bw = br + 1
	bs = bt
	N = bu
	bv = bw
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if uint32(bx) < uint32(da) {
		goto aD
	}
aE:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if uint32(bC) < uint32(df) {
		goto aF
	}
aG:
	dj = 2
	dk = N + dj
	if e != dk {
		bt = N + 1
		bu = dk
		bw = bv + dj
		bs = bt
		N = bu
		bv = bw
		goto aC
	}
	goto a
ay:
	c9 = b
	br = ac
	goto aB
az:
	c6 = c5
	bq = 0
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c7 = b + bq
	*(*uint8)(unsafe.Add(a, uint32(c7+1))) = uint8(c6)
	if bq == 0 {
		goto aI
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7-1))))
	if uint32(bp) < uint32(c8) {
		c6 = c8
		bq = -1
		goto aH
	}
aI:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bp)
	goto aA
aD:
	by = bs
	bz = N
	bA = da
	a3 = by
	db = bz
	dc = bA
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(dc)
	if a3 == b {
		de = b
		goto aK
	}
	bB = a3 - 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if uint32(bx) < uint32(dd) {
		by = bB
		bz = a3
		bA = dd
		a3 = by
		db = bz
		dc = bA
		goto aJ
	}
	de = bB + 1
aK:
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(bx)
	goto aE
aF:
	a4 = bv
	dg = df
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(dg)
	bD = a4 - 1
	if b == bD {
		goto aM
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(a4-2))))
	if uint32(bC) < uint32(dh) {
		a4 = bD
		dg = dh
		goto aL
	}
	di = bD
aN:
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(bC)
	goto aG
aM:
	di = b
	goto aN
ap:
	dp = b
	bF = ac
	goto as
aq:
	dm = dl
	a5 = ac
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dm)
	dn = a5 - 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(a5-2))))
	if uint32(bE) < uint32(do) {
		dm = do
		a5 = dn
		goto aO
	}
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(bE)
	goto ar
au:
	bN = bG
	bO = O
	bP = dq
	bM = bN
	dr = bO
	ds = bP
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(ds)
	bQ = bM - 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if uint32(bL) < uint32(dt) {
		bN = bQ
		bO = bM
		bP = dt
		bM = bN
		dr = bO
		ds = bP
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(bQ+1))) = uint8(bL)
	goto av
aw:
	a6 = bJ
	dv = du
aQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(dv)
	dw = a6 - 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(a6-2))))
	if uint32(bR) < uint32(dx) {
		a6 = dw
		dv = dx
		goto aQ
	}
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(bR)
	goto ax
M:
	if e == b {
		goto a
	}
	bS = int32(uint32(C-2) >> 1)
	ad = bS
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bS) < uint32(ad) {
		goto C
	}
	dA = 1
	dB = ad << (uint(dA) % 32)
	bT = dB | dA
	ae = b + bT
	dC = ad + b
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dD = dB + 2
	if C <= dD {
		goto aS
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	fK = base.B2i32(uint32(ax) < uint32(ay))
	if uint32(ax) < uint32(ay) {
		goto aT
	}
	dE = ae
aU:
	if uint32(ax) < uint32(ay) {
		goto aV
	}
	dF = bT
aW:
	if uint32(ay) < uint32(ax) {
		goto aX
	}
	dG = ay
aY:
	dH = dE
	dI = dF
	bV = dG
aZ:
	if uint32(bV&255) < uint32(bU) {
		goto C
	}
	bX = dH
	bZ = dI
	b0 = dC
	b1 = bV
	bW = bX
	bY = bZ
	dJ = b0
	dK = b1
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(dK)
	if bS < bY {
		goto a1
	}
	dL = 1
	dM = bY << (uint(dL) % 32)
	b2 = dM | dL
	af = b + b2
	dN = dM + 2
	if C <= dN {
		goto a2
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	fM = base.B2i32(uint32(az) < uint32(aA))
	if uint32(az) < uint32(aA) {
		goto a3
	}
	dO = af
a4:
	if uint32(az) < uint32(aA) {
		goto a5
	}
	dP = b2
a6:
	if uint32(aA) < uint32(az) {
		goto a7
	}
	dQ = aA
a8:
	dR = dO
	dS = dP
	b3 = dQ
a9:
	if uint32(bU) <= uint32(b3&255) {
		bX = dR
		bZ = dS
		b0 = bW
		b1 = b3
		bW = bX
		bY = bZ
		dJ = b0
		dK = b1
		goto a0
	}
a1:
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(bU)
C:
	if 0 < ad {
		ad = ad - 1
		goto aR
	}
	dT = e
	aB = C
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	b4 = b
	b5 = 0
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = 1
	dV = b5 << (uint(b6) % 32)
	dW = dV | b6
	dX = b4 + b5
	a7 = dX + b6
	dY = dV + 2
	if aB <= dY {
		goto bc
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	dZ = dX + 2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	fO = base.B2i32(uint32(aC) < uint32(aD))
	if uint32(aC) < uint32(aD) {
		goto bd
	}
	d0 = dW
be:
	if uint32(aC) < uint32(aD) {
		goto bf
	}
	d1 = a7
bg:
	if uint32(aD) < uint32(aC) {
		goto bh
	}
	d2 = aD
bi:
	E = d1
	b7 = d0
	d3 = d2
bj:
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(d3)
	if b7 <= int32(uint32(aB-2)>>1) {
		b4 = E
		b5 = b7
		goto bb
	}
	a8 = dT - 1
	if a8 == E {
		goto bk
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(dU)
	d4 = E - b + 1
	if d4 < 2 {
		goto u
	}
	d5 = int32(uint32(d4-2) >> 1)
	d6 = b + d5
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32(b8) <= uint32(d7) {
		goto u
	}
	b9 = E
	cb = d6
	cd = d5
	ce = d7
	d8 = b9
	ca = cb
	cc = cd
	d9 = ce
bl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(d8))) = uint8(d9)
	if cc == 0 {
		goto bm
	}
	ea = 1
	eb = int32(uint32(cc-ea) >> (uint(ea) % 32))
	ec = b + eb
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if uint32(ed) < uint32(b8) {
		b9 = ca
		cb = ec
		cd = eb
		ce = ed
		d8 = b9
		ca = cb
		cc = cd
		d9 = ce
		goto bl
	}
bm:
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(b8)
u:
	if 2 < aB {
		dT = a8
		aB = aB - 1
		goto ba
	}
	goto a
aS:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	dH = ae
	dI = bT
	bV = fJ
	goto aZ
aT:
	dE = ae + 1
	goto aU
aV:
	dF = dD
	goto aW
aX:
	dG = ax
	goto aY
a2:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	dR = af
	dS = b2
	b3 = fL
	goto a9
a3:
	dO = af + 1
	goto a4
a5:
	dP = dN
	goto a6
a7:
	dQ = az
	goto a8
bc:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	E = a7
	b7 = dW
	d3 = fN
	goto bj
bd:
	d0 = dY
	goto be
bf:
	d1 = dZ
	goto bg
bh:
	d2 = aC
	goto bi
bk:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dU)
	goto u
N:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(a9) <= uint32(aE) {
		goto bn
	}
	if uint32(F) < uint32(aE) {
		goto bo
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a9)
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(a9) <= uint32(eg) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eg)
bp:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(a9)
k:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	t = f - 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(bb) <= uint32(aF) {
		goto bq
	}
	if uint32(ba) < uint32(aF) {
		goto br
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bb)
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32(bb) <= uint32(ej) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ej)
bs:
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bb)
l:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(bd) <= uint32(aG) {
		goto bt
	}
	if uint32(bc) < uint32(aG) {
		goto bu
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bd)
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if uint32(bd) <= uint32(em) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(em)
bv:
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(bd)
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32(y) <= uint32(P) {
		goto bw
	}
	if uint32(x) < uint32(P) {
		goto bx
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(P)
	if uint32(y) <= uint32(x) {
		aH = y
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
by:
	aH = x
n:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(fQ)
	goto d
bn:
	if uint32(aE) <= uint32(F) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aE)
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(ef) <= uint32(ee) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ee)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ef)
	goto k
bo:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
	goto bp
bq:
	if uint32(aF) <= uint32(ba) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(aF)
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(ei) <= uint32(eh) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(eh)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ei)
	goto l
br:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ba)
	goto bs
bt:
	if uint32(aG) <= uint32(bc) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(aG)
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(el) <= uint32(ek) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ek)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(el)
	goto m
bu:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bc)
	goto bv
bw:
	if uint32(P) <= uint32(x) {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	if uint32(y) <= uint32(x) {
		goto by
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(x)
	aH = y
	goto n
bz:
	aH = P
	goto n
bx:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(x)
	aH = P
	goto n
O:
	if uint32(aI) <= uint32(F) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aI)
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(eo) <= uint32(en) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(en)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eo)
	goto d
P:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	goto Q
z:
	cl = 0
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eA = 1
	cm = cl + eA
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b+cl+eA))))
	if uint32(eB) < uint32(i) {
		cl = cm
		goto bA
	}
	aL = b + cm
	if cm == 1 {
		goto bB
	}
	eC = e
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	co = eC - 1
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if uint32(i) <= uint32(f0) {
		eC = co
		goto bC
	}
	ah = co
D:
	if uint32(ah) <= uint32(aL) {
		goto bD
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cp = ah
	cq = aL
	eD = f1
	eE = eB
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(eD)
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(eE)
	eF = cq
bF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = eF + 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if uint32(eG) < uint32(i) {
		eF = aM
		goto bF
	}
	eH = cp
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bi = eH - 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if uint32(i) <= uint32(eI) {
		eH = bi
		goto bG
	}
	if uint32(aM) < uint32(bi) {
		cp = bi
		cq = aM
		eD = eI
		eE = eG
		goto bE
	}
	g = aM - 1
bH:
	if g != b {
		goto bI
	}
bJ:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(i)
	if uint32(ah) <= uint32(aL) {
		goto bK
	}
bL:
	m.StepsLeft = c - 1
	Fn6383(m, b, g, aJ, er)
	a = m.M
	c = m.StepsLeft
	b = g + 1
	ar = aJ
	as = 0
	goto s
R:
	ag = b + 1
bM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(ag) {
		Q = ag
		goto A
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(fT) <= uint32(i) {
		ag = ag + 1
		goto bM
	}
	Q = ag
	goto A
T:
	et = e
bN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cg = et - 1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if uint32(i) < uint32(fV) {
		et = cg
		goto bN
	}
	bf = cg
	goto U
V:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ch = Q
	ci = bf
	eu = fX
	ev = fW
bO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(ev)
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(eu)
	ew = ch
bP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = ew + 1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if uint32(ex) <= uint32(i) {
		ew = aK
		goto bP
	}
	ey = ci
bQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = ey - 1
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if uint32(i) < uint32(ez) {
		ey = bg
		goto bQ
	}
	if uint32(aK) < uint32(bg) {
		ch = aK
		ci = bg
		eu = ex
		ev = ez
		goto bO
	}
	cj = aK
	goto W
X:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fY)
	goto Y
bB:
	bh = e
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bh) <= uint32(aL) {
		ah = bh
		goto D
	}
	cn = bh - 1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if uint32(i) <= uint32(fZ) {
		bh = cn
		goto bR
	}
	ah = cn
	goto D
bD:
	g = aL - 1
	goto bH
bI:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f2)
	goto bJ
bK:
	switch g - b {
	case 0, 1:
		goto b
	case 2:
		goto bS
	case 3:
		goto bT
	case 4:
		goto bU
	case 5:
		goto bV
	default:
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(T) <= uint32(aR) {
		goto bW
	}
	if uint32(H) < uint32(aR) {
		goto bX
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aR)
	if uint32(T) <= uint32(H) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(H)
e:
	e0 = b + 3
	if e0 == g {
		goto b
	}
	cr = b + 2
	ct = 0
	cu = e0
	cw = 0
	e1 = cr
	cs = ct
	aS = cu
	cv = cw
bY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if uint32(e2) <= uint32(cx) {
		fa = cv
		goto E
	}
	e3 = e2
	bl = cs
bZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e4 = b + bl
	*(*uint8)(unsafe.Add(a, uint32(e4+3))) = uint8(e3)
	if bl == -2 {
		e8 = b
		goto b0
	}
	e5 = 1
	e6 = bl - e5
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+e5))))
	if uint32(cx) < uint32(e7) {
		e3 = e7
		bl = e6
		goto bZ
	}
	e8 = b + e6 + 3
b0:
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(cx)
	e9 = cv + 1
	if e9 != 8 {
		fa = e9
		goto E
	}
	U = base.B2i32(aS+1 == g)
f:
	d = g + 1
	switch e - d {
	case 0, 1:
		goto c
	case 2:
		goto b1
	case 3:
		goto b2
	case 4:
		goto b3
	case 5:
		goto b4
	default:
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(X) <= uint32(aX) {
		goto b5
	}
	if uint32(J) < uint32(aX) {
		goto b6
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aX)
	if uint32(X) <= uint32(J) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(J)
g:
	fu = g + 4
	if fu == e {
		goto c
	}
	cA = g + 3
	cC = 0
	cD = fu
	cF = 0
	fv = cA
	cB = cC
	aY = cD
	cE = cF
b7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if uint32(fw) <= uint32(cG) {
		fE = cE
		goto F
	}
	fx = fw
	bo = cB
b8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fy = d + bo
	*(*uint8)(unsafe.Add(a, uint32(fy+3))) = uint8(fx)
	if bo == -2 {
		fC = d
		goto b9
	}
	fz = 1
	fA = bo - fz
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fy+fz))))
	if uint32(cG) < uint32(fB) {
		fx = fB
		bo = fA
		goto b8
	}
	fC = d + fA + 3
b9:
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(cG)
	fD = cE + 1
	if fD != 8 {
		fE = fD
		goto F
	}
	aq = base.B2i32(aY+1 == e)
h:
	if aq != 0 {
		goto ca
	}
	if U != 0 {
		b = d
		ar = aJ
		goto s
	}
	goto bL
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cy)
	U = 1
	goto f
b:
	U = 1
	goto f
bV:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(n) <= uint32(q) {
		goto cb
	}
	if uint32(j) < uint32(q) {
		goto cc
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	if uint32(n) <= uint32(j) {
		goto cd
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(j)
	eT = q
	eU = j
ce:
	z = n
	aj = eT
	ak = eU
o:
	eV = g - 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(z&255) <= uint32(S) {
		goto cf
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(S)
	if uint32(ak&255) <= uint32(S) {
		aQ = z
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
	if uint32(aj&255) <= uint32(S) {
		aQ = z
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	aQ = z
w:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if uint32(aQ&255) <= uint32(eW) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(aQ)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(eX) <= uint32(al) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(eX)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(al)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(eY) <= uint32(al) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(eY)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(al)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(eZ) <= uint32(al) {
		goto b
	}
	cy = al
	cz = eZ
	goto v
bU:
	eP = g - 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(G) <= uint32(R) {
		goto cg
	}
	if uint32(u) < uint32(R) {
		goto ch
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if uint32(G) <= uint32(u) {
		goto ci
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(u)
cj:
	ai = G
p:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if uint32(ai&255) <= uint32(eQ) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(eQ)
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(ai)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(eR) <= uint32(bk) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(eR)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bk)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(eS) <= uint32(bk) {
		goto b
	}
	cy = bk
	cz = eS
	goto v
bT:
	aN = g - 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(aP) <= uint32(aO) {
		goto ck
	}
	if uint32(bj) < uint32(aO) {
		goto cl
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aO)
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(aP) <= uint32(eO) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(eO)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aP)
	U = 1
	goto f
bS:
	eJ = g - 1
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(eL) <= uint32(eK) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eK)
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(eL)
	U = 1
	goto f
ck:
	if uint32(aO) <= uint32(bj) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(eN) <= uint32(eM) {
		goto b
	}
	cy = eM
	cz = eN
	goto v
cl:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aP)
	U = 1
	goto f
cg:
	if uint32(R) <= uint32(u) {
		goto cm
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(u)
	if uint32(G) <= uint32(u) {
		ai = R
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	ai = R
	goto p
cm:
	ai = u
	goto p
ch:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	goto cj
ci:
	ai = u
	goto p
cb:
	if uint32(q) <= uint32(j) {
		goto cn
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(j)
	if uint32(n) <= uint32(j) {
		goto co
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	z = q
	aj = j
	ak = n
	goto o
cn:
	z = j
	aj = n
	ak = q
	goto o
co:
	z = q
	aj = n
	ak = j
	goto o
cc:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	eT = j
	eU = q
	goto ce
cd:
	z = j
	aj = q
	ak = n
	goto o
cf:
	aQ = S
	goto w
bW:
	if uint32(aR) <= uint32(H) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(H)
	if uint32(T) <= uint32(H) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	goto e
bX:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	goto e
E:
	fb = 1
	fc = aS + fb
	if fc != g {
		cr = aS
		ct = cs + fb
		cu = fc
		cw = fa
		e1 = cr
		cs = ct
		aS = cu
		cv = cw
		goto bY
	}
	goto b
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cH)
	aq = 1
	goto h
c:
	aq = 1
	goto h
b4:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(o) <= uint32(r) {
		goto cp
	}
	if uint32(k) < uint32(r) {
		goto cq
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
	if uint32(o) <= uint32(k) {
		goto cr
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(k)
	fn = r
	fo = k
cs:
	A = o
	an = fn
	ao = fo
q:
	fp = e - 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if uint32(A&255) <= uint32(W) {
		goto ct
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(W)
	if uint32(ao&255) <= uint32(W) {
		aW = A
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(W)
	if uint32(an&255) <= uint32(W) {
		aW = A
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(W)
	aW = A
y:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if uint32(aW&255) <= uint32(fq) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(fq)
	*(*uint8)(unsafe.Add(a, uint32(fp))) = uint8(aW)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(fr) <= uint32(ap) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(fr)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ap)
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(fs) <= uint32(ap) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(fs)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ap)
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(ft) <= uint32(ap) {
		goto c
	}
	cH = ap
	cI = ft
	goto x
b3:
	fj = e - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(I) <= uint32(V) {
		goto cu
	}
	if uint32(v) < uint32(V) {
		goto cv
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(V)
	if uint32(I) <= uint32(v) {
		goto cw
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(v)
cx:
	am = I
r:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if uint32(am&255) <= uint32(fk) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(fk)
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(am)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(fl) <= uint32(bn) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bn)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(fm) <= uint32(bn) {
		goto c
	}
	cH = bn
	cI = fm
	goto x
b2:
	aT = e - 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(aV) <= uint32(aU) {
		goto cy
	}
	if uint32(bm) < uint32(aU) {
		goto cz
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aU)
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32(aV) <= uint32(fi) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aV)
	aq = 1
	goto h
b1:
	fd = e - 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(ff) <= uint32(fe) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fe)
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(ff)
	aq = 1
	goto h
cy:
	if uint32(aU) <= uint32(bm) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(fh) <= uint32(fg) {
		goto c
	}
	cH = fg
	cI = fh
	goto x
cz:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aV)
	aq = 1
	goto h
cu:
	if uint32(V) <= uint32(v) {
		goto cA
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(v)
	if uint32(I) <= uint32(v) {
		am = V
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	am = V
	goto r
cA:
	am = v
	goto r
cv:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	goto cx
cw:
	am = v
	goto r
cp:
	if uint32(r) <= uint32(k) {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(k)
	if uint32(o) <= uint32(k) {
		goto cC
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(k)
	A = r
	an = k
	ao = o
	goto q
cB:
	A = k
	an = o
	ao = r
	goto q
cC:
	A = r
	an = o
	ao = k
	goto q
cq:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(k)
	fn = k
	fo = r
	goto cs
cr:
	A = k
	an = r
	ao = o
	goto q
ct:
	aW = W
	goto y
b5:
	if uint32(aX) <= uint32(J) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(J)
	if uint32(X) <= uint32(J) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(J)
	goto g
b6:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(J)
	goto g
F:
	fF = 1
	fG = aY + fF
	if fG != e {
		cA = aY
		cC = cB + fF
		cD = fG
		cF = fE
		fv = cA
		cB = cC
		aY = cD
		cE = cF
		goto b7
	}
	goto c
ca:
	if U == 0 {
		cJ = b
		e = g
		cK = aJ
		cL = as
		goto G
	}
	goto a
	goto a
}
func Fn7883(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dq, b, dr, p, bp, h, bq, br, ds, bs, aA, ab, bt, bu, aB, ac int32
	var dt, du, bv, bw, bx, dv, z, dw, dx, dy, by, dz, bz, dA, dB, G int32
	var dC, dD, dE, ad, dF, dG, dH, bA, dI, dJ, bB, dK, dL, dM, dN, dO int32
	var dP, ae, dQ, q, dR, dS, dT, dU, dV, af, dW, bC, bD, dX, ag, dY int32
	var dZ, s, d0, H, bE, d1, d2, d3, d4, d5, aC, j, aD, aE, ah, ai int32
	var d6, k, bF, bG, bH, bI, d7, aj, aF, bJ, bK, bL, d8, d9, bM, bN int32
	var bO, ak, bP, aG, bQ, ea, al, aH, bR, bS, bT, eb, ec, bU, ed, ee int32
	var ef, eg, eh, aI, I, t, ei, w, A, bV, ej, ek, el, f, em, bW int32
	var bX, bY, en, bZ, l, eo, ep, b0, aJ, aK, eq, J, B, b1, aL, C int32
	var b2, am, b3, b4, b5, an, b6, b7, ao, aM, b8, er, es, et, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, eu, ev, g, K, ew, aN, aO, ex, n int32
	var ey, ez, ci, D, r, eA, L, aP, aQ, eB, cj, aR, ck, cl, cm, eC int32
	var eD, eE, cn, u, co, cp, cq, eF, eG, cr, eH, v, eI, d, cs, ct int32
	var eJ, aS, cu, eK, cv, cw, eL, cx, eM, N, i, aT, ap, eN, o, eO int32
	var eP, cy, aU, aV, cz, eQ, eR, eS, e, eT, eU, eV, eW int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, E, cA, cB, cC, cD, a6 int64
	var cE, eX, eY, cF, cG, cH, eZ, e0, e1, e2, cI, cJ, O, a7, cK, cL int64
	var aq, cM, cN, cO, cP, cQ, ar, cR, a8, as, cS, cT, a9, cU, cV, cW int64
	var ba, bb, cX, bc, e3, e4, cY, cZ, c0, e5, e6, e7, c1, c2, P, bd int64
	var c3, c4, c5, at, be, c6, c7, bf, x, Q, bg, e8, bh, c8, au, av int64
	var bi, bj, F, bk, c9, da, db, aw, ax, bl, dc, e9, fa, R, dd, de int64
	var bm, df, dg, dh, y, di, dj, fb, bn, fc, dk, dl, bo, dm, fd, fe int64
	var ay, dn, do, dp, ff, fg, fh int64
	var S, T, U, V, W, X, Y, Z, aa, az, fi, fj, fk, fl, fm, fn float64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD float64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM float64
	_, _ = d1, eJ
	dq = m.G0
	b = dq - 512
	m.G0 = b
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(dr-8)))
	aW = *(*int64)(unsafe.Add(a, uint32(p+16)))
	if uint64(aW) < 18446743528248705024 {
		goto n
	}
	S = base.F64_convert_i32_s(base.I32_wrap_i64(aW))
o:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = S
	aX = *(*int64)(unsafe.Add(a, uint32(p+24)))
	if uint64(aX) < 18446743528248705024 {
		goto p
	}
	T = base.F64_convert_i32_s(base.I32_wrap_i64(aX))
q:
	*(*float64)(unsafe.Add(a, uint32(b)+440)) = T
	aY = *(*int64)(unsafe.Add(a, uint32(p+32)))
	if uint64(aY) < 18446743528248705024 {
		goto r
	}
	U = base.F64_convert_i32_s(base.I32_wrap_i64(aY))
s:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = U
	aZ = *(*int64)(unsafe.Add(a, uint32(p+40)))
	if uint64(aZ) < 18446743528248705024 {
		goto t
	}
	V = base.F64_convert_i32_s(base.I32_wrap_i64(aZ))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = V
	a0 = *(*int64)(unsafe.Add(a, uint32(p+48)))
	if uint64(a0) < 18446743528248705024 {
		goto v
	}
	W = base.F64_convert_i32_s(base.I32_wrap_i64(a0))
w:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = W
	a1 = *(*int64)(unsafe.Add(a, uint32(p+56)))
	if uint64(a1) < 18446743528248705024 {
		goto x
	}
	X = base.F64_convert_i32_s(base.I32_wrap_i64(a1))
y:
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = X
	a2 = *(*int64)(unsafe.Add(a, uint32(p - -64)))
	if uint64(a2) < 18446743528248705024 {
		goto z
	}
	Y = base.F64_convert_i32_s(base.I32_wrap_i64(a2))
A:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = Y
	a3 = *(*int64)(unsafe.Add(a, uint32(p+72)))
	if uint64(a3) < 18446743528248705024 {
		goto B
	}
	Z = base.F64_convert_i32_s(base.I32_wrap_i64(a3))
C:
	*(*float64)(unsafe.Add(a, uint32(b)+488)) = Z
	a4 = *(*int64)(unsafe.Add(a, uint32(p+80)))
	if uint64(a4) < 18446743528248705024 {
		goto D
	}
	aa = base.F64_convert_i32_s(base.I32_wrap_i64(a4))
E:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aa
	a5 = *(*int64)(unsafe.Add(a, uint32(p+88)))
	if uint64(a5) < 18446743528248705024 {
		goto F
	}
	az = base.F64_convert_i32_s(base.I32_wrap_i64(a5))
G:
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = az
	if base.F64_ne(S, float64(0)) != 0 {
		h = 2
		goto c
	}
	if base.F64_ne(T, float64(0)) != 0 {
		h = 3
		goto c
	}
	if base.F64_ne(U, float64(0)) != 0 {
		h = 4
		goto c
	}
	if base.F64_ne(V, float64(0)) != 0 {
		h = 5
		goto c
	}
	if base.F64_ne(W, float64(0)) != 0 {
		h = 6
		goto c
	}
	if base.F64_ne(X, float64(0)) != 0 {
		h = 7
		goto c
	}
	if base.F64_ne(Y, float64(0)) != 0 {
		h = 8
		goto c
	}
	if base.F64_ne(Z, float64(0)) != 0 {
		h = 9
		goto c
	}
	if base.F64_ne(aa, float64(0)) != 0 {
		goto H
	}
	bp = 11
I:
	h = bp
c:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 1
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	cA = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cA
	br = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = br
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ds
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 320 | bs
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 25536176
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b + 376 | bs
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = br
	aA = b + 336
	ab = b + 392
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bu != 0 {
		goto J
	}
	aB = 8637704
K:
	cB = *(*int64)(unsafe.Add(a, uint32(aB)))
	cC = cB & -4294967296
	if cC == -489626271744 {
		goto L
	}
	if cC != -498216206336 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0 + 12
	bz = base.I32_wrap_i64(cB)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bz
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dA
	if bz == 0 {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dB
	G = b + 280
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	dE = Fn8046(m, l0, G, dD+992, b+200)
	a = m.M
	c = m.StepsLeft
	if dE != 0 {
		goto N
	}
O:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
b:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	e = 0
a:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(b)+380))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	m.G0 = b + 512
	m.StepsLeft = c
	return e
n:
	S = base.F64_reinterpret_i64(aW)
	goto o
p:
	T = base.F64_reinterpret_i64(aX)
	goto q
r:
	U = base.F64_reinterpret_i64(aY)
	goto s
t:
	V = base.F64_reinterpret_i64(aZ)
	goto u
v:
	W = base.F64_reinterpret_i64(a0)
	goto w
x:
	X = base.F64_reinterpret_i64(a1)
	goto y
z:
	Y = base.F64_reinterpret_i64(a2)
	goto A
B:
	Z = base.F64_reinterpret_i64(a3)
	goto C
D:
	aa = base.F64_reinterpret_i64(a4)
	goto E
F:
	az = base.F64_reinterpret_i64(a5)
	goto G
H:
	bp = 10
	goto I
e:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ei == 0 {
		goto f
	}
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+364)))
	if eY<<32 == -523986010112 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_trunc_sat_f64_s(V)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_trunc_sat_f64_s(U)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_trunc_sat_f64_s(T)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = base.I64_trunc_sat_f64_s(S)
	m.StepsLeft = c - 1
	Fn7823(m, b+304, W, X, Y, Z, aa, az)
	a = m.M
	c = m.StepsLeft
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	A = b + 272
	bV = b + 112
	m.StepsLeft = c - 1
	ej = Fn8308(m, l0, aA, A, w, bV)
	a = m.M
	c = m.StepsLeft
	if ej == w {
		e = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	ek = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = el
	f = b + 192
	m.StepsLeft = c - 1
	em = Fn8309(m, l0, aA, bV, f, A)
	a = m.M
	c = m.StepsLeft
	if em == 0 {
		e = w
		goto a
	}
	base.MemoryFill(m, f, int32(0), int32(80))
	bW = 6
	if t <= bW {
		goto P
	}
	bX = t
Q:
	bY = 0
	en = m.G0
	bZ = 80
	l = en - bZ
	m.G0 = l
	base.MemoryFill(m, l, bY, bZ)
	m.StepsLeft = c - 1
	eo = Fn7825(m, l0, b+304, bX, l)
	a = m.M
	c = m.StepsLeft
	if eo != 0 {
		goto R
	}
	b0 = bY
S:
	m.G0 = l + 80
	if b0 == 0 {
		e = w
		goto a
	}
	aU = f
	aV = w
g:
	m.StepsLeft = c - 1
	cz = Fn7832(m, l0, aU)
	a = m.M
	c = m.StepsLeft
	if cz == 0 {
		e = aV
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eQ-16))) = base.I64_extend_i32_u(cz) | -498216206336
	e = 1
	goto a
T:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	if uint32(z) < uint32(h) {
		goto U
	}
	aI = h
V:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aI
	I = z
	t = aI
	goto e
W:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aB = bt
	goto K
L:
	if bu == 0 {
		goto X
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ac
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dt
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if du&16 == 0 {
		goto Y
	}
	bw = ac
Z:
	bx = 0
	m.StepsLeft = c - 1
	dv = Fn8047(m, l0, bw, bx, b+428)
	a = m.M
	c = m.StepsLeft
	if dv == bx {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if base.B2i32(z == 0)|base.B2i32(4294967285 < uint32(z-12)) != 0 {
		goto T
	}
	if z != 1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8468080
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
h:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	e = 0
	goto a
Y:
	m.StepsLeft = c - 1
	bv = Fn5955(m, ac, l0)
	a = m.M
	c = m.StepsLeft
	if bv == 0 {
		goto h
	}
	bw = bv
	goto Z
M:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	m.StepsLeft = c - 1
	dy = Fn6542(m, l0, aB, b+192)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8522300
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8469305
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+48, 2)
	a = m.M
	c = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if by != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0 + 12
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dz
	goto b
aa:
	m.StepsLeft = c - 1
	Fn1062(m, by)
	a = m.M
	c = m.StepsLeft
	goto ab
i:
	m.StepsLeft = c - 1
	dN = Fn7856(m, l0, G, ab, aA)
	a = m.M
	c = m.StepsLeft
	if dN == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	dO = Fn8042(m, l0, G, b+416)
	a = m.M
	c = m.StepsLeft
	if dO == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	dP = Fn8050(m, l0, G, b+420)
	a = m.M
	c = m.StepsLeft
	if dP == 0 {
		goto b
	}
	ae = 0
	dQ = m.G0
	q = dQ - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l0 + 24
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q + 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[7])))
	dU = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = c - 1
	dV = Fn8046(m, l0, G, dT+dU, q+12)
	a = m.M
	c = m.StepsLeft
	if dV == ae {
		ag = ae
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if af == 0 {
		goto ac
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dW&16 == 0 {
		goto ad
	}
	bD = af
ae:
	m.StepsLeft = c - 1
	dX = Fn8047(m, l0, bD, 0, b+428)
	a = m.M
	c = m.StepsLeft
	ag = dX
d:
	dY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	m.G0 = q + 16
	if ag == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+428))
	d0 = m.G0
	H = d0 - 16
	m.G0 = H
	bE = 1
	if s == 0 {
		aC = bE
		goto j
	}
	d1 = 8
	d2 = *(*int32)(unsafe.Add(a, _consts[34]))
	if d2 <= s {
		goto af
	}
ag:
	if 12 <= uint32(s) {
		goto ah
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(H))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d5
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, H)
	a = m.M
	c = m.StepsLeft
	aC = 0
j:
	m.G0 = H + 16
	if aC == 0 {
		goto b
	}
	if s != 0 {
		goto ai
	}
	j = 11
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = j
	aD = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if uint32(aD) <= 1 {
		goto ak
	}
	ah = aD
al:
	if s|aD == 0 {
		goto am
	}
	if j < ah {
		goto an
	}
	if 6 <= j {
		goto ao
	}
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(uint32(ak) < 2)|base.B2i32(5 < j)|base.B2i32(j == ah) == 0 {
		goto aq
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	I = j
	t = ah
	goto e
k:
	m.StepsLeft = c - 1
	dK = Fn8047(m, l0, bB, 1, b+424)
	a = m.M
	c = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	if dK == 0 {
		goto b
	}
	goto i
N:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ad == 0 {
		goto ar
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dH&16 != 0 {
		bB = ad
		goto k
	}
	m.StepsLeft = c - 1
	bA = Fn5955(m, ad, l0)
	a = m.M
	c = m.StepsLeft
	if bA != 0 {
		bB = bA
		goto k
	}
	goto O
ar:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	goto i
ac:
	ag = 1
	goto d
ad:
	m.StepsLeft = c - 1
	bC = Fn5955(m, af, l0)
	a = m.M
	c = m.StepsLeft
	if bC == 0 {
		ag = ae
		goto d
	}
	bD = bC
	goto ae
ah:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
af:
	d3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if s <= d3 {
		aC = bE
		goto j
	}
	goto ag
ai:
	j = s
	goto aj
ak:
	if j < h {
		goto as
	}
	aE = h
at:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aE
	ah = aE
	goto al
as:
	aE = j
	goto at
am:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 742, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto b
an:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 722, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto b
ao:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if uint32(j) < 9 {
		goto au
	}
	cD = 1000
av:
	if j == 6 {
		goto aw
	}
	a6 = cD
ax:
	d6 = m.G0
	k = d6 - 32
	m.G0 = k
	bF = 1
	cE = base.I64_extend_i32_u(ai)
	if cE <= a6-base.I64_extend_i32_u(bF) {
		goto ay
	}
az:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	bH = k + 27
	bI = k + 16
	if ai < bG {
		goto aA
	}
	aj = ai
	aF = bI
aB:
	bJ = bH - aF
	if bJ <= 9 {
		goto aC
	}
aD:
	m.StepsLeft = c - 1
	d9 = Fn622(m, aF, aj)
	a = m.M
	c = m.StepsLeft
	bM = d9
aE:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(k))) = 8413265
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 16
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, k)
	a = m.M
	c = m.StepsLeft
	bO = bN
aF:
	m.G0 = k + 32
	if bO == 0 {
		goto b
	}
	goto ap
au:
	cD = 60
	goto av
aw:
	a6 = 24
	goto ax
ay:
	eX = base.I64_rem_s(a6, cE)
	if eX == 0 {
		bO = bF
		goto aF
	}
	goto az
aA:
	d7 = 45
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(d7)
	aj = 0 - ai
	aF = bI | 1
	goto aB
aC:
	bK = 1
	bL = int32(uint32((32-base.I32_clz(aj|bK))*1233) >> 12)
	d8 = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[38])))
	if bJ < bL-base.B2i32(uint32(aj) < uint32(d8))+bK {
		bM = bH
		goto aE
	}
	goto aD
aq:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	aG = b + 192
	bQ = b + 203
	if bP <= ak {
		goto aG
	}
	ea = 45
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(ea)
	al = 0 - ak
	aH = b + 193
aH:
	bR = bQ - aH
	if bR <= 9 {
		goto aI
	}
aJ:
	m.StepsLeft = c - 1
	ec = Fn622(m, aH, al)
	a = m.M
	c = m.StepsLeft
	bU = ec
aK:
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(ed)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8413265
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b+32, 1)
	a = m.M
	c = m.StepsLeft
	goto b
aG:
	al = ak
	aH = aG
	goto aH
aI:
	bS = 1
	bT = int32(uint32((32-base.I32_clz(al|bS))*1233) >> 12)
	eb = *(*int32)(unsafe.Add(a, uint32(bT<<2)+uint32(_consts[38])))
	if bR < bT-base.B2i32(uint32(al) < uint32(eb))+bS {
		bU = bQ
		goto aK
	}
	goto aJ
U:
	aI = z
	goto V
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+412)))
	if e2<<32 != -523986010112 {
		goto aL
	}
	if base.B2i32(4 < t)&base.B2i32(5 <= uint32(h)) == 0 {
		goto aM
	}
	D = b + 272
	r = b + 432
	eA = m.G0
	L = eA - 16
	m.G0 = L
	fw = *(*float64)(unsafe.Add(a, uint32(r)+32))
	fx = *(*float64)(unsafe.Add(a, uint32(r)+40))
	fy = *(*float64)(unsafe.Add(a, uint32(r)+48))
	fz = *(*float64)(unsafe.Add(a, uint32(r)+56))
	fA = *(*float64)(unsafe.Add(a, uint32(r)+64))
	fB = *(*float64)(unsafe.Add(a, uint32(r)+72))
	m.StepsLeft = c - 1
	Fn7823(m, L, fw, fx, fy, fz, fA, fB)
	a = m.M
	c = m.StepsLeft
	fC = *(*float64)(unsafe.Add(a, uint32(r)+24))
	c1 = base.I64_trunc_sat_f64_s(fC) * 86400
	c2 = *(*int64)(unsafe.Add(a, uint32(L)))
	P = c2 + c1
	aP = base.B2i32(c1 < 0) ^ base.B2i32(P < c2)
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if 1000000000 <= aQ {
		goto aN
	}
	if aP == 0 {
		c5 = P
		cj = aQ
		goto m
	}
aO:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bX = bW
	goto Q
aP:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fi = *(*float64)(unsafe.Add(a, uint32(l)+24))
	cF = base.I64_trunc_sat_f64_s(fi)
	cG = *(*int64)(unsafe.Add(a, uint32(A)+24))
	cH = cF + cG
	if base.B2i32(cF < 0) != base.B2i32(cH < cG) {
		goto aP
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(A)))
	e0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	e1 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	fj = *(*float64)(unsafe.Add(a, uint32(l)+72))
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = fj
	fk = *(*float64)(unsafe.Add(a, uint32(l)+64))
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = fk
	fl = *(*float64)(unsafe.Add(a, uint32(l)+56))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = fl
	fm = *(*float64)(unsafe.Add(a, uint32(l)+48))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = fm
	fn = *(*float64)(unsafe.Add(a, uint32(l)+40))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = fn
	fo = *(*float64)(unsafe.Add(a, uint32(l)+32))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = fo
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i64_s(cH)
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i64_s(e1)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_convert_i64_s(e0)
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i64_s(eZ)
	m.StepsLeft = c - 1
	ep = Fn7827(m, l0, f)
	a = m.M
	c = m.StepsLeft
	b0 = ep
	goto S
aL:
	m.StepsLeft = c - 1
	Fn7823(m, b+192, W, X, Y, Z, aa, az)
	a = m.M
	c = m.StepsLeft
	cI = base.I64_trunc_sat_f64_s(V) * 86400
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	O = cJ + cI
	aJ = base.B2i32(cI < 0) ^ base.B2i32(O < cJ)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 1000000000 <= aK {
		goto aQ
	}
	if aJ != 0 {
		goto l
	}
	J = aK
	aq = O
aR:
	cM = base.I64_trunc_sat_f64_s(U)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	cN = base.I64_trunc_sat_f64_s(T)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cN
	cO = base.I64_trunc_sat_f64_s(S)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = J
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	b1 = base.B2i32(B < J) & base.B2i32(aq < cP)
	if b1 != 0 {
		goto aS
	}
	aL = J
aT:
	C = 1000
	b2 = base.I32_div_s(aL, C)
	am = aL - b2*C
	b3 = 31
	b4 = am>>(uint(b3)%32) + b2
	b5 = base.I32_div_s(b4, C)
	an = b4 - b5*C
	b6 = an>>(uint(b3)%32) + b5
	b7 = base.I32_div_s(base.I32_extend16_s(b6), C)
	ao = base.I32_extend16_s(b6 - b7*C)
	cQ = aq + base.I64_extend_i32_u(b1) + base.I64_extend16_s(base.I64_extend_i32_u(b7)) + base.I64_extend_i32_s(ao>>15)
	ar = 60
	cR = base.I64_div_s(cQ, ar)
	a8 = cQ - cR*ar
	as = 63
	cS = a8>>(uint(as)%64) + cR
	cT = base.I64_div_s(cS, ar)
	a9 = cS - cT*ar
	cU = a9>>(uint(as)%64) + cT
	cV = 24
	cW = base.I64_div_s(cU, cV)
	ba = cU - cW*cV
	bb = ba>>(uint(as)%64) + cW
	cX = bb >> (uint(as) % 64)
	if 104249991375 <= uint64(bb^cX-cX) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
	b8 = b + 408
	m.StepsLeft = c - 1
	er = Fn7809(m, l0, b8, ab, b+160, aM, b+148)
	a = m.M
	c = m.StepsLeft
	if er == aM {
		e = B
		goto a
	}
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bc
	es = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	e3 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e3
	et = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = et
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e4
	if am < 0 {
		goto aV
	}
	b9 = am
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	if an < 0 {
		goto aX
	}
	ca = an
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if ao < 0 {
		goto aZ
	}
	cb = ao
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = base.I32_wrap_i64(a8)
	if a8 < 0 {
		goto a1
	}
	cd = cc
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	ce = base.I32_wrap_i64(a9)
	if a9 < 0 {
		goto a3
	}
	cf = ce
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = base.I32_wrap_i64(ba)
	if ba < 0 {
		goto a5
	}
	ch = cg
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	eu = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ev
	g = b + 192
	K = b + 272
	m.StepsLeft = c - 1
	ew = Fn8028(m, l0, b+112, b+72, b8, g, K)
	a = m.M
	c = m.StepsLeft
	if ew == 0 {
		e = B
		goto a
	}
	aN = 0
	aO = 80
	base.MemoryFill(m, g, aN, aO)
	ex = m.G0
	n = ex - aO
	m.G0 = n
	base.MemoryFill(m, n, aN, aO)
	m.StepsLeft = c - 1
	ey = Fn7825(m, l0, b+304, t, n)
	a = m.M
	c = m.StepsLeft
	if ey != 0 {
		goto a7
	}
	ci = aN
a8:
	m.G0 = n + 80
	if ci == 0 {
		e = B
		goto a
	}
	aU = g
	aV = B
	goto g
aQ:
	a7 = O + 1
	eq = base.B2i32(a7 < O)
	if aJ|eq != 0 {
		goto l
	}
	if a7 < O {
		goto a9
	}
	cK = a7
ba:
	if aJ != 0 {
		goto bb
	}
	cL = cK
bc:
	J = aK - 1000000000
	aq = cL
	goto aR
a9:
	cK = 0
	goto ba
bb:
	cL = 1
	goto bc
aS:
	aL = J - 1000000000
	goto aT
aU:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 739, 0, 1)
	a = m.M
	c = m.StepsLeft
	e = B
	goto a
aV:
	b9 = am + 1000
	goto aW
aX:
	ca = an + 1000
	goto aY
aZ:
	cb = ao + 1000
	goto a0
a1:
	cd = cc + 60
	goto a2
a3:
	cf = ce + 60
	goto a4
a5:
	ch = cg + 24
	goto a6
bd:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fp = *(*float64)(unsafe.Add(a, uint32(n)+24))
	cY = base.I64_trunc_sat_f64_s(fp)
	cZ = *(*int64)(unsafe.Add(a, uint32(K)+24))
	c0 = cY + cZ
	if base.B2i32(cY < 0) != base.B2i32(c0 < cZ) {
		goto bd
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(K)))
	e6 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(K)+16))
	fq = *(*float64)(unsafe.Add(a, uint32(n)+72))
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = fq
	fr = *(*float64)(unsafe.Add(a, uint32(n)+64))
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = fr
	fs = *(*float64)(unsafe.Add(a, uint32(n)+56))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = fs
	ft = *(*float64)(unsafe.Add(a, uint32(n)+48))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ft
	fu = *(*float64)(unsafe.Add(a, uint32(n)+40))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fu
	fv = *(*float64)(unsafe.Add(a, uint32(n)+32))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = fv
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i64_s(c0)
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i64_s(e7)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_convert_i64_s(e6)
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i64_s(e5)
	m.StepsLeft = c - 1
	ez = Fn7827(m, l0, g)
	a = m.M
	c = m.StepsLeft
	ci = ez
	goto a8
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8469294
	m.StepsLeft = c - 1
	Fn11038(m, l0, 743, b+16, 1)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto a
be:
	if I == 5 {
		goto bf
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+416))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cr = b + 192
	eH = m.G0
	v = eH - 16
	m.G0 = v
	eI = m.G0
	d = eI - 96
	m.G0 = d
	cs = I - 5
	if 7 <= uint32(cs) {
		goto bg
	}
	bi = *(*int64)(unsafe.Add(a, uint32(cs<<3)+uint32(_consts[39])))
	bj = base.I64_extend_i32_u(eF)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi * bj
	F = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(int64(uint64(bi)>>(uint(F)%64))*bj+int64(uint64(bi&4227857385*bj)>>(uint(F)%64))) >> (uint(F) % 64))
	bk = 1000000000
	c9 = av * bk
	da = c9 + base.I64_extend_i32_s(cq)
	*(*int64)(unsafe.Add(a, uint32(d))) = da
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(da) < uint64(c9))) + (base.I64_extend_i32_s(cq>>31) + av>>63&-1000000000 + int64(uint64(int64(uint64(av)>>(uint(F)%64))*bk+int64(uint64(av&4294967295*bk)>>(uint(F)%64)))>>(uint(F)%64)))
	ct = d - -64
	m.StepsLeft = c - 1
	Fn8051(m, ct, d, d+16, eG)
	a = m.M
	c = m.StepsLeft
	db = 0
	aw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int64)(unsafe.Add(a, uint32(d)+64))
	bl = aw * ax
	if bl != db {
		goto bh
	}
	dc = db
bi:
	e9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	fa = *(*int64)(unsafe.Add(a, uint32(d)+72))
	R = 32
	dd = int64(uint64(aw) >> (uint(R) % 64))
	de = int64(uint64(ax) >> (uint(R) % 64))
	bm = 4294967295
	df = aw & bm
	dg = ax & bm
	dh = int64(uint64(df*dg)>>(uint(R)%64)) + df*de
	y = e9*ax + aw*fa + dd*de + int64(uint64(dh)>>(uint(R)%64)) + int64(uint64(dg*dd+dh&bm)>>(uint(R)%64))
	eJ = base.B2i32(y < 0)
	if y < 0 {
		goto bj
	}
	di = y
bk:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = di
	if y < 0 {
		goto bl
	}
	dj = bl
bm:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dj
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, ct, d+48, d+32)
	a = m.M
	c = m.StepsLeft
	fb = *(*int64)(unsafe.Add(a, uint32(d)+64))
	bn = y >> 63
	fc = *(*int64)(unsafe.Add(a, uint32(d)+80))
	dk = bn ^ fc - bn
	aS = base.I32_wrap_i64(dk)
	if aS < 0 {
		goto bn
	}
	cu = aS
bo:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cu
	dl = 63
	*(*int64)(unsafe.Add(a, uint32(v))) = bn ^ fb + int64(uint64(y)>>(uint(dl)%64)) + dk<<32>>(uint(dl)%64)
	m.G0 = d + 96
	bo = *(*int64)(unsafe.Add(a, uint32(v)))
	eK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dm = -9007199254740992
	if bo == dm {
		goto bp
	}
	cv = base.B2i32(dm < bo)
bq:
	cw = base.B2i32(bo < 9007199254740992) & cv
	if cw == 0 {
		goto br
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = eL
	fd = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(cr))) = fd
bs:
	m.G0 = v + 16
	if cw == 0 {
		e = cp
		goto a
	}
	cx = b + 304
	eM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = eM
	fe = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(cx))) = fe
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
bt:
	N = 0
	i = b + 192
	aT = 80
	base.MemoryFill(m, i, N, aT)
	ap = b + 272
	eN = m.G0
	o = eN - aT
	m.G0 = o
	base.MemoryFill(m, o, N, aT)
	m.StepsLeft = c - 1
	eO = Fn7825(m, l0, b+304, t, o)
	a = m.M
	c = m.StepsLeft
	if eO != 0 {
		goto bu
	}
	cy = N
bv:
	m.G0 = o + 80
	if cy == 0 {
		e = N
		goto a
	}
	aU = i
	aV = N
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = c5
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = cj
	fD = *(*float64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = base.I64_trunc_sat_f64_s(fD)
	fE = *(*float64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_trunc_sat_f64_s(fE)
	fF = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(D))) = base.I64_trunc_sat_f64_s(fF)
	m.G0 = L + 16
	goto be
aN:
	bd = P + 1
	eB = base.B2i32(bd < P)
	if aP|eB != 0 {
		goto aO
	}
	if bd < P {
		goto bw
	}
	c3 = bd
bx:
	if aP != 0 {
		goto by
	}
	c4 = c3
bz:
	c5 = c4
	cj = aQ - 1000000000
	goto m
bw:
	c3 = 0
	goto bx
by:
	c4 = 1
	goto bz
bf:
	aR = b + 112
	ck = b + 304
	at = *(*int64)(unsafe.Add(a, uint32(ck)))
	be = 1000000000
	c6 = at * be
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	c7 = c6 + base.I64_extend_i32_s(cl)
	*(*int64)(unsafe.Add(a, uint32(aR))) = c7
	bf = 32
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(c7) < uint64(c6))) + (base.I64_extend_i32_s(cl>>31) + at>>63&-1000000000 + int64(uint64(int64(uint64(at)>>(uint(bf)%64))*be+int64(uint64(at&4294967295*be)>>(uint(bf)%64)))>>(uint(bf)%64)))
	cm = b + 192
	eC = *(*int32)(unsafe.Add(a, uint32(b)+416))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+420))
	eE = m.G0
	cn = 32
	u = eE - cn
	m.G0 = u
	x = base.I64_extend_i32_u(eC)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = x * 86400000000000
	Q = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = int64(uint64(x*20116+int64(uint64(x*2437873664)>>(uint(Q)%64))) >> (uint(Q) % 64))
	m.StepsLeft = c - 1
	Fn8051(m, u, aR, u+16, eD)
	a = m.M
	c = m.StepsLeft
	bg = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(cm))) = bg * x
	e8 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = e8*x + int64(uint64(int64(uint64(bg)>>(uint(Q)%64))*x+int64(uint64(bg&4294967295*x)>>(uint(Q)%64)))>>(uint(Q)%64))
	m.G0 = u + cn
	bh = *(*int64)(unsafe.Add(a, uint32(b)+192))
	c8 = bh >> 63
	if !(104249991375 <= uint64(bh^c8-c8)) {
		au = 0
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
		*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
		goto bt
	}
	co = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 739, co, 1)
	a = m.M
	c = m.StepsLeft
	e = co
	goto a
bg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dc = -1
	goto bi
bj:
	di = dc - y
	goto bk
bl:
	dj = 0 - bl
	goto bm
bn:
	cu = aS + 1000000000
	goto bo
bp:
	cv = base.B2i32(eK != 0)
	goto bq
br:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 739, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto bs
bA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	fG = *(*float64)(unsafe.Add(a, uint32(o)+24))
	dn = base.I64_trunc_sat_f64_s(fG)
	do = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	dp = dn + do
	if base.B2i32(dn < 0) != base.B2i32(dp < do) {
		goto bA
	}
	ff = *(*int64)(unsafe.Add(a, uint32(ap)))
	fg = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	fH = *(*float64)(unsafe.Add(a, uint32(o)+72))
	*(*float64)(unsafe.Add(a, uint32(i)+72)) = fH
	fI = *(*float64)(unsafe.Add(a, uint32(o)+64))
	*(*float64)(unsafe.Add(a, uint32(i)+64)) = fI
	fJ = *(*float64)(unsafe.Add(a, uint32(o)+56))
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = fJ
	fK = *(*float64)(unsafe.Add(a, uint32(o)+48))
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = fK
	fL = *(*float64)(unsafe.Add(a, uint32(o)+40))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = fL
	fM = *(*float64)(unsafe.Add(a, uint32(o)+32))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = fM
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i64_s(dp)
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i64_s(fh)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = base.F64_convert_i64_s(fg)
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i64_s(ff)
	m.StepsLeft = c - 1
	eP = Fn7827(m, l0, i)
	a = m.M
	c = m.StepsLeft
	cy = eP
	goto bv
}
func Fn8469(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, v, N, o, p, w, O, e, q, c, h, f, P, x, i, y int32
	var z, j, A, Q, B, r, C, D, R, E, s, d, k, g, S, F int32
	var l, G, H, T, n, I, U, J, K, t, u, V int32
	if l1 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < L {
		goto a
	}
	if l1 < 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v <= 0 {
		e = l1
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = N + v<<1 - 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if 4094 < uint32(p) {
		e = l1
		goto c
	}
	w = (4095 - p) & 65535
	if uint32(l1) <= uint32(w) {
		goto i
	}
	O = 4095
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(O)
	e = l1 - w
c:
	if 4096 <= uint32(e) {
		goto j
	}
	s = e
k:
	if s <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k < g {
		goto l
	}
	S = base.B2i32(d == l0+24)
	if d == l0+24 {
		goto m
	}
	if g == 2147483647 {
		goto n
	}
	if 1073741822 < g {
		goto o
	}
	F = g << 1
p:
	l = F
q:
	if l-g <= 4 {
		goto r
	}
	G = l << 1
	if G == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	H = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		n = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
a:
	m.StepsLeft = b
	return
e:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t + u
	V = s - u
	*(*uint16)(unsafe.Add(a, uint32(K+t<<(uint(u)%32)))) = uint16(V)
	m.StepsLeft = b
	return
d:
	I = k << 1
	if I != 0 {
		goto t
	}
u:
	if S|base.B2i32(d == 25542640) == 0 {
		goto v
	}
	J = k
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	K = n
	t = J
	goto e
i:
	T = l1 + p
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(T)
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	m.StepsLeft = b
	return
j:
	q = e
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h < f {
		goto y
	}
	P = base.B2i32(c == l0+24)
	if c == l0+24 {
		goto z
	}
	if f == 2147483647 {
		goto A
	}
	if 1073741822 < f {
		goto B
	}
	x = f << 1
C:
	i = x
D:
	if i-f <= 4 {
		goto E
	}
	y = i << 1
	if y == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	z = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		j = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
b:
	E = q - 4096
	if 8191 < q {
		q = E
		goto x
	}
	s = E
	goto k
g:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + D
	R = 4095
	*(*uint16)(unsafe.Add(a, uint32(C+r<<(uint(D)%32)))) = uint16(R)
	goto b
y:
	r = h
	C = c
	goto g
z:
	i = 2000
	goto D
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	goto b
B:
	x = 2147483647
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	goto b
f:
	A = h << 1
	if A != 0 {
		goto G
	}
H:
	if P|base.B2i32(c == 25542640) == 0 {
		goto I
	}
	B = h
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	r = B
	C = j
	goto g
F:
	j = 25542640
	goto f
G:
	base.MemoryCopy(m, j, c, A)
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = Q
	goto J
l:
	K = d
	t = k
	goto e
m:
	l = 2000
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	m.StepsLeft = b
	return
o:
	F = 2147483647
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	m.StepsLeft = b
	return
s:
	n = 25542640
	goto d
t:
	base.MemoryCopy(m, n, d, I)
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = U
	goto w
}
func Fn8640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, i4, c, aC, ab, fd, cI, f, d, i5, fe, br, cJ, bs, i6, ff int32
	var bt, cK, bu, i7, cL, bv, cM, bw, i8, fg, fh, am, an, a7, i9, bx int32
	var cN, ja, fi, fj, fk, fl, cO, fm, cP, aD, aE, by, fn, jb, fo, fp int32
	var cQ, cR, fq, a8, aF, cS, fr, fs, ft, fu, fv, fw, fx, a9, aG, fy int32
	var fz, fA, fB, fC, fD, bz, cT, fE, cU, ba, bA, fF, fG, fH, fI, cV int32
	var bB, jc, fJ, bC, cW, bD, jd, fK, bE, cX, bF, je, cY, bG, cZ, bH int32
	var jf, fL, fM, ao, ap, bb, jg, bI, c0, jh, fN, fO, fP, fQ, c1, fR int32
	var c2, aH, aI, bJ, fS, ji, fT, fU, c3, fV, s, aq, bK, c4, B, jj int32
	var fW, fX, jk, C, c5, bc, fY, jl, fZ, jm, jn, c6, jo, jp, jq, jr int32
	var js, f0, f1, jt, ju, jv, jw, f2, jx, jy, jz, f3, f4, jA, bL, f5 int32
	var jB, jC, jD, jE, aJ, aK, bM, c7, c8, bd, bN, bO, jF, f6, c9, f7 int32
	var da, f8, jG, jH, f9, db, jI, dc, ga, gb, W, aL, bP, D, bQ, bR int32
	var bS, gc, jJ, gd, ge, gf, gg, gh, dd, bT, de, df, gi, gj, dg, gk int32
	var gl, gm, gn, gp, gq, jK, dh, jL, gr, jM, bU, jN, jO, gs, gt, E int32
	var t, bV, di, F, jP, gu, gv, jQ, G, dj, be, gw, jR, gx, jS, jT int32
	var dk, jU, jV, jW, jX, jY, gy, gz, jZ, j0, j1, j2, gA, j3, j4, j5 int32
	var l, ac, gB, j6, aM, dl, bW, aN, dm, dn, do, j7, j8, gC, gD, dp int32
	var dq, dr, j9, ka, gE, gF, ds, dt, gG, kb, kc, kd, ke, kf, u, ar int32
	var bX, du, H, kg, gH, gI, kh, I, dv, bf, gJ, ki, gK, kj, kk, dw int32
	var kl, km, kn, ko, kp, gL, gM, kq, kr, ks, kt, gN, ku, kv, dx, kw int32
	var n, kx, ad, gO, ky, aO, dy, bY, aP, dz, dA, dB, kz, kA, gP, gQ int32
	var dC, dD, dE, kB, kC, gR, gS, dF, dG, gT, kD, kE, kF, kG, kH, v int32
	var as, bZ, dH, J, kI, gU, gV, kJ, K, dI, bg, gW, kK, gX, kL, kM int32
	var dJ, kN, kO, kP, kQ, kR, gY, gZ, kS, kT, kU, kV, g0, kW, kX, dK int32
	var kY, e, g1, kZ, ae, g2, k0, aQ, dL, b0, aR, dM, dN, dO, k1, k2 int32
	var g3, g4, dP, dQ, dR, k3, k4, g5, g6, dS, dT, dU, k5, k6, k7, k8 int32
	var k9, la, dV, af, g7, lb, aS, dW, b1, aT, dX, dY, dZ, lc, ld, g8 int32
	var g9, d0, d1, d2, le, lf, ha, hb, d3, d4, hc, lg, lh, li, lj, lk int32
	var w, at, b2, d5, L, ll, hd, he, lm, N, d6, bh, hf, ln, hg, lo int32
	var lp, d7, lq, lr, ls, lt, lu, hh, hi, lv, lw, lx, ly, hj, lz, lA int32
	var bi, d8, b3, X, hk, lB, o, lC, ag, hl, lD, aU, d9, b4, aV, ea int32
	var eb, ec, lE, lF, hm, hn, ed, ee, ef, lG, lH, ho, hp, eg, eh, hq int32
	var lI, lJ, lK, lL, lM, hr, x, p, b5, lN, b6, ei, b7, lO, b8, ej int32
	var b9, lP, hs, ca, ek, cb, lQ, ht, au, av, bj, lR, cc, el, lS, hu int32
	var hv, hw, hx, em, hy, en, aW, aX, cd, hz, lT, hA, hB, eo, hC, hD int32
	var Y, y, ep, O, lU, hE, hF, lV, P, eq, bk, hG, lW, hH, lX, lY int32
	var er, lZ, l4, l5, l6, l7, hI, hJ, l8, l9, ma, mb, hK, mc, md, r int32
	var j, ce, me, hL, cf, es, cg, mf, hM, ch, et, ci, mg, eu, cj, ev int32
	var ck, mh, hN, hO, aw, ax, bl, mi, cl, ew, mj, hP, hQ, hR, hS, ex int32
	var hT, ey, aY, aZ, cm, hU, mk, hV, hW, ez, eA, eB, eC, cn, g, h int32
	var co, ml, hX, cp, eD, cq, mm, hY, cr, eE, cs, mn, eF, ct, eG, cu int32
	var mo, hZ, h0, ay, az, bm, mp, cv, eH, mq, h1, h2, h3, h4, eI, h5 int32
	var eJ, a0, a1, cw, h6, mr, h7, h8, eK, cx, ms, h9, cy, eL, cz, mt int32
	var ia, cA, eM, cB, mu, eN, cC, eO, cD, mv, ib, ic, aA, aB, bn, mw int32
	var cE, eP, mx, id, ie, ig, ih, eQ, ii, eR, a2, a3, cF, ij, my, ik int32
	var il, eS, im, eT, k, i, eU, eV, in, io, z, eW, Q, mz, ip, iq int32
	var mA, R, eX, bo, ir, mB, is, mC, mD, eY, mE, mF, mG, mH, mI, it int32
	var iu, mJ, mK, mL, mM, iv, mN, mO, iw, mP, ix, iy, iz, iA, q, mQ int32
	var ah, iB, mR, a4, eZ, cG, a5, e0, e1, e2, mS, mT, iC, iD, e3, e4 int32
	var e5, mU, mV, iE, iF, e6, e7, iG, mW, mX, mY, mZ, m0, iH, iI, m1 int32
	var iJ, m2, m3, m4, ai, iK, aj, iL, ak, m5, iM, m6, e8, m7, m8, m9 int32
	var na, S, T, e9, Z, nb, bp, A, fa, U, nc, iN, iO, nd, V, fb int32
	var bq, iP, ne, iQ, nf, ng, fc, nh, ni, nj, nk, nl, iR, iS, nm, nn int32
	var no, np, iT, nq, nr, aa, al, ns, nt, nu, nv, iU, cH, nw, nx, ny int32
	var iV, nz, iW, nA, iX, nB, iY, nC, iZ, nD, i0, i1 int32
	var i2, i3, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR int64
	var nS, nT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jo, jr, jU, jX, kl, ko, kN, kQ, lq, lt, lZ, l6, mE, mH, m2, nh
	_ = nk
	a6 = 0
	i4 = m.G0
	c = i4 - 448
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 < aC {
		goto r
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = ab
	fd = 40
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = fd
	*(*uint16)(unsafe.Add(a, uint32(c)+344)) = uint16(ab)
	cI = c + 345
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = fd
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = c + 289
	*(*uint16)(unsafe.Add(a, uint32(c)+288)) = uint16(ab)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(f&3 == ab)|base.B2i32(d == ab) == ab {
		goto a0
	}
	am = f
	an = d
	a7 = base.B2i32(d != ab)
s:
	if a7 == 0 {
		goto K
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(64 == i9)|base.B2i32(uint32(an) < 4) == 0 {
		goto a1
	}
	fm = am
	cP = an
a2:
	if cP == 0 {
		goto K
	}
	aD = fm
	aE = cP
l:
	by = aD
	fn = aE
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if 64 == jb {
		goto a4
	}
	fo = 1
	fp = fn - fo
	if fp != 0 {
		by = by + fo
		fn = fp
		goto a3
	}
K:
	cQ = 0
a5:
	cR = 0
	if base.B2i32(base.B2i32(cQ == cR)|base.B2i32(cQ-f == -1) == cR)|base.B2i32(d <= cR) != 0 {
		W = f
		aL = d
		bP = aC
		goto t
	}
	if d != 1 {
		goto a6
	}
	ba = d
	bA = a6
	fF = a6
a7:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF+f))))
	if base.B2i32(fG != 95)&base.B2i32(fG != 45) != 0 {
		cV = ba
		goto L
	}
	if bA < ba {
		goto a8
	}
	fH = ba
a9:
	if bA != 0 {
		goto ba
	}
	fI = ba
bb:
	cV = fI
L:
	if cV != 1 {
		W = f
		aL = d
		bP = aC
		goto t
	}
	if uint32(d) < 2 {
		goto bc
	}
	bB = 0
	if base.B2i32(f&3 == bB)|base.B2i32(d == bB) == bB {
		goto bd
	}
	ao = f
	ap = d
	bb = base.B2i32(d != bB)
u:
	if bb == 0 {
		goto M
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if base.B2i32(95 == jg)|base.B2i32(uint32(ap) < 4) == 0 {
		goto be
	}
	fR = ao
	c2 = ap
bf:
	if c2 == 0 {
		goto M
	}
	aH = fR
	aI = c2
m:
	bJ = aH
	fS = aI
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if 95 == ji {
		goto bh
	}
	fT = 1
	fU = fS - fT
	if fU != 0 {
		bJ = bJ + fT
		fS = fU
		goto bg
	}
M:
	c3 = 0
bi:
	if base.B2i32(c3 == 0)|base.B2i32(c3-f == -1) != 0 {
		aJ = f
		aK = d
		bM = aC
		goto v
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if base.B2i32(fV == 45)|base.B2i32(fV == 95) != 0 {
		aJ = f
		aK = d
		bM = aC
		goto v
	}
	s = c + 280
	i2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	aq = base.I32_wrap_i64(i2)
	bK = base.I32_wrap_i64(int64(uint64(i2) >> 32))
	c4 = m.G0
	B = c4 + -64
	m.G0 = B
	jj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jj {
		goto b
	}
	fW = 0
	if aq|base.B2i32(bK == fW) != 0 {
		goto bj
	}
	fX = fW
bk:
	if fX == 0 {
		goto bl
	}
	if bK < 0 {
		goto bm
	}
	C = bK
bn:
	if C <= 0 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+52))
	fY = c5 + bc
	if fY == aq {
		goto bo
	}
	if base.B2i32(uint32(aq) < uint32(c5))|base.B2i32(uint32(fY) <= uint32(aq)) != 0 {
		goto N
	}
	jn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if C < jn-bc {
		goto N
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = c6
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c4 + -47
	m.StepsLeft = b - 1
	jo = Fn8440(m, c4+-56, aq, C, l3)
	a = m.M
	b = m.StepsLeft
	jp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	jr = Fn8440(m, s, jp, jq, l3)
	a = m.M
	b = m.StepsLeft
	js = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if js == c6 {
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if f0 == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = B - -64
	jz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jz {
		goto bp
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+280))
	bL = jA
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if f5 != 95 {
		goto br
	}
	jE = 45
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(jE)
bs:
	bL = bL + 1
	goto bq
r:
	m.G0 = c + 448
	m.StepsLeft = b
	return
t:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = D
	bQ = 40
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = bQ
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = c + 233
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c + 177
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 121
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 65
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	if D < bP {
		goto k
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+444)) = uint8(bR)
	bS = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = bS
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = bS
	*(*uint8)(unsafe.Add(a, uint32(c)+420)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = bS
	*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = bS
	i3 = base.I64_extend_i32_u(W) | base.I64_extend_i32_u(aL)<<32
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = i3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i3
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = c + 56
	gc = c + 436
	m.StepsLeft = b - 1
	Fn8631(m, c+24, gc, c+424, c+412, c+400, c+52, l3)
	a = m.M
	b = m.StepsLeft
	jJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jJ {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+276))
	gf = 9
	if base.B2i32(ge != gf)|base.B2i32(uint32(aL) < uint32(gf)) != 0 {
		goto O
	}
	gg = 25806808
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if gh == 0 {
		goto bt
	}
	dd = W + 1
	bT = gg
	de = 8
	df = gh
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = 0
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if base.B2i32(de == gi)|(base.B2i32(df != gj)|base.B2i32(gj == gi)) != 0 {
		gm = bT
		gn = df
		goto bv
	}
	dg = 1
	gk = bT + dg
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if gl != 0 {
		dd = dd + dg
		bT = gk
		de = de - dg
		df = gl
		goto bu
	}
	gm = gk
	gn = 0
bv:
	gp = gm
	gq = gn
bw:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if gq-jK != 0 {
		goto O
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dh
	jL = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*uint8)(unsafe.Add(a, uint32(jL))) = uint8(dh)
	gr = *(*int32)(unsafe.Add(a, _consts[40]))
	if gr == dh {
		goto bx
	}
	bU = gr
by:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	switch jN {
	case 0:
		E = 8637602
		goto B
	case 1:
		goto bz
	case 2:
		goto bA
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i5 == 64 {
		goto bB
	}
	fe = 1
	br = d - fe
	cJ = 0
	bs = f + fe
	if base.B2i32(bs&3 == cJ)|base.B2i32(br == cJ) != 0 {
		am = bs
		an = br
		a7 = base.B2i32(br != cJ)
		goto s
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if i6 == 64 {
		aD = bs
		aE = br
		goto l
	}
	ff = 2
	bt = d - ff
	cK = 0
	bu = f + ff
	if base.B2i32(bu&3 == cK)|base.B2i32(bt == cK) != 0 {
		am = bu
		an = bt
		a7 = base.B2i32(bt != cK)
		goto s
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if i7 == 64 {
		aD = bu
		aE = bt
		goto l
	}
	cL = 3
	bv = d - cL
	cM = 0
	bw = f + cL
	if base.B2i32(bw&cL == cM)|base.B2i32(bv == cM) != 0 {
		am = bw
		an = bv
		a7 = base.B2i32(bv != cM)
		goto s
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if i8 == 64 {
		aD = bw
		aE = bv
		goto l
	}
	fg = 4
	fh = d - fg
	am = f + fg
	an = fh
	a7 = base.B2i32(fh != 0)
	goto s
bB:
	aD = f
	aE = d
	goto l
a1:
	bx = am
	cN = an
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bx)))
	fi = ja ^ 1077952576
	fj = -2139062144
	if (16843008-fi|fi)&fj != fj {
		aD = bx
		aE = cN
		goto l
	}
	fk = 4
	fl = bx + fk
	cO = cN - fk
	if 3 < uint32(cO) {
		bx = fl
		cN = cO
		goto bC
	}
	fm = fl
	cP = cO
	goto a2
a4:
	cQ = by
	goto a5
a6:
	fq = 1
	a8 = d
	aF = a6
	cS = a6
	fr = fq
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = cS + f
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if base.B2i32(ft == 45)|base.B2i32(ft == 95) == 0 {
		goto bE
	}
	if aF < a8 {
		goto bF
	}
	fw = a8
bG:
	if aF != 0 {
		goto bH
	}
	fx = a8
bI:
	a9 = fx
	aG = aF
	fy = 1
bJ:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fs+1))))
	if base.B2i32(fz != 95)&base.B2i32(fz != 45) == 0 {
		goto bK
	}
	fC = 1
	if fy != 0 {
		goto bL
	}
	fD = aG + fC
bM:
	bz = a9
	cT = fD
	fE = 0
bN:
	cU = cS + 2
	if d&2147483646 != cU {
		a8 = bz
		aF = cT
		cS = cU
		fr = fE
		goto bD
	}
	if d&fq == 0 {
		cV = bz
		goto L
	}
	ba = bz
	bA = cT
	fF = cU
	goto a7
bE:
	fu = 1
	if fr != 0 {
		goto bO
	}
	fv = aF + fu
bP:
	a9 = a8
	aG = fv
	fy = 0
	goto bJ
bO:
	fv = fu
	goto bP
bF:
	fw = aF
	goto bG
bH:
	fx = fw
	goto bI
bK:
	if aG < a9 {
		goto bQ
	}
	fA = a9
bR:
	if aG != 0 {
		goto bS
	}
	fB = a9
bT:
	bz = fB
	cT = aG
	fE = 1
	goto bN
bQ:
	fA = aG
	goto bR
bS:
	fB = fA
	goto bT
bL:
	fD = fC
	goto bM
a8:
	fH = bA
	goto a9
ba:
	fI = fH
	goto bb
C:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if jF == 0 {
		goto P
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if f6 == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, f6)
	a = m.M
	b = m.StepsLeft
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = c9
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	*(*uint8)(unsafe.Add(a, uint32(c)+344)) = uint8(f7)
	da = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bd != da {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cI
	if c9 != 0 {
		goto bV
	}
bW:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = jH
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = f9
	if f7 == f9 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, da)
	a = m.M
	b = m.StepsLeft
Q:
	db = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < db {
		W = bN
		aL = bO
		bP = db
		goto t
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)+336))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if dc != 0 {
		goto bX
	}
	ga = bN
bY:
	if dc != 0 {
		goto bZ
	}
	gb = bO
b0:
	W = ga
	aL = gb
	bP = db
	goto t
v:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(c7)
	c8 = c + 233
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = c8
	if c7 < bM {
		bd = c8
		bN = aJ
		bO = aK
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c + 224
	m.StepsLeft = b - 1
	Fn8663(m, aJ, aK, c+168, 0, l3)
	a = m.M
	b = m.StepsLeft
	bd = c8
	bN = aJ
	bO = aK
	goto C
bc:
	aJ = f
	aK = 1
	bM = aC
	goto v
bd:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if jc == 95 {
		goto b1
	}
	fJ = 1
	bC = d - fJ
	cW = 0
	bD = f + fJ
	if base.B2i32(bD&3 == cW)|base.B2i32(bC == cW) != 0 {
		ao = bD
		ap = bC
		bb = base.B2i32(bC != cW)
		goto u
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if jd == 95 {
		aH = bD
		aI = bC
		goto m
	}
	fK = 2
	bE = d - fK
	cX = 0
	bF = f + fK
	if base.B2i32(bF&3 == cX)|base.B2i32(bE == cX) != 0 {
		ao = bF
		ap = bE
		bb = base.B2i32(bE != cX)
		goto u
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if je == 95 {
		aH = bF
		aI = bE
		goto m
	}
	cY = 3
	bG = d - cY
	cZ = 0
	bH = f + cY
	if base.B2i32(bH&cY == cZ)|base.B2i32(bG == cZ) != 0 {
		ao = bH
		ap = bG
		bb = base.B2i32(bG != cZ)
		goto u
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if jf == 95 {
		aH = bH
		aI = bG
		goto m
	}
	fL = 4
	fM = d - fL
	ao = f + fL
	ap = fM
	bb = base.B2i32(fM != 0)
	goto u
b1:
	aH = f
	aI = d
	goto m
be:
	bI = ao
	c0 = ap
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bI)))
	fN = jh ^ 1600085855
	fO = -2139062144
	if (16843008-fN|fN)&fO != fO {
		aH = bI
		aI = c0
		goto m
	}
	fP = 4
	fQ = bI + fP
	c1 = c0 - fP
	if 3 < uint32(c1) {
		bI = fQ
		c0 = c1
		goto b2
	}
	fR = fQ
	c2 = c1
	goto bf
bh:
	c3 = bJ
	goto bi
bj:
	fX = base.B2i32(-1 <= bK)
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
bm:
	m.StepsLeft = b - 1
	jk = Fn1018(m, aq)
	a = m.M
	b = m.StepsLeft
	C = jk
	goto bn
bo:
	jl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if !(jl-bc <= C) {
		fZ = C + bc
		*(*int32)(unsafe.Add(a, uint32(s)+52)) = fZ
		jm = 0
		*(*uint8)(unsafe.Add(a, uint32(fZ+c5))) = uint8(jm)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
N:
	f1 = 0
	m.StepsLeft = b - 1
	jt = Fn8438(m, s, C+bc+1, f1, l3)
	a = m.M
	b = m.StepsLeft
	if jt == f1 {
		goto b
	}
	if C != 0 {
		goto b3
	}
b4:
	jw = *(*int32)(unsafe.Add(a, uint32(s)+52))
	f2 = jw + C
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = f2
	jx = *(*int32)(unsafe.Add(a, uint32(s)))
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(jx+f2))) = uint8(jy)
	goto b
b3:
	ju = *(*int32)(unsafe.Add(a, uint32(s)))
	jv = *(*int32)(unsafe.Add(a, uint32(s)+52))
	base.MemoryCopy(m, ju+jv, aq, C)
	goto b4
bp:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(f3)
	f4 = c + 233
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = f4
	bd = f4
	bN = f
	bO = d
	goto C
br:
	if f5 != 0 {
		goto bs
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l3)))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+332))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+280))
	aJ = jD
	aK = jC
	bM = jB
	goto v
bU:
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = da
	jG = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = f8
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = jG
	goto Q
bV:
	base.MemoryCopy(m, cI, bd, c9)
	goto bW
bX:
	ga = jI
	goto bY
bZ:
	gb = dc
	goto b0
k:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if ny == 0 {
		goto R
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if iV == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, iV)
	a = m.M
	b = m.StepsLeft
R:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if nz == 0 {
		goto S
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if iW == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, iW)
	a = m.M
	b = m.StepsLeft
S:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if nA == 0 {
		goto T
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if iX == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, iX)
	a = m.M
	b = m.StepsLeft
T:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	if nB == 0 {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if iY == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, iY)
	a = m.M
	b = m.StepsLeft
U:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if nC == 0 {
		goto V
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if iZ == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, iZ)
	a = m.M
	b = m.StepsLeft
V:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+344)))
	if nD == 0 {
		goto r
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if i0 == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, i0)
	a = m.M
	b = m.StepsLeft
	goto r
D:
	if uint32(W) < uint32(gd) {
		goto b5
	}
	d8 = 0
b6:
	b3 = aL - d8
	X = d8 + W
	hk = l2 & 1
	if hk != 0 {
		r = b3
		j = X
		goto w
	}
	if b3 == 0 {
		goto b7
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if lB != 46 {
		r = b3
		j = X
		goto w
	}
	o = c + 224
	lC = *(*int32)(unsafe.Add(a, uint32(c)+276))
	ag = lC + 2
	hl = 0
	lD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if hl < lD {
		eg = hl
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ag <= aU {
		eg = 1
		goto E
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+52))
	b4 = d9 + 1
	aV = ag + aU
	if base.B2i32(aV <= ag)|base.B2i32(aV <= 0) != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	ea = Fn1061(m, aV)
	a = m.M
	b = m.StepsLeft
	if ea == 0 {
		goto W
	}
	if d9 < 0 {
		goto X
	}
	if b4 < aU {
		goto b8
	}
	eb = aU
b9:
	if eb < aV {
		goto ca
	}
	ec = aV
cb:
	if ec == 0 {
		goto X
	}
	lE = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, ea, lE, ec)
X:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if lF == 0 {
		goto Y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(o)))
	if hm == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, hm)
	a = m.M
	b = m.StepsLeft
Y:
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	eh = hn
Z:
	if eh != 0 {
		goto cc
	}
cd:
	hr = 1
	x = b3 - hr
	p = X + hr
	b5 = 0
	if base.B2i32(p&3 == b5)|base.B2i32(x == b5) == b5 {
		goto ce
	}
	au = p
	av = x
	bj = base.B2i32(x != b5)
x:
	if bj == 0 {
		goto aa
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if base.B2i32(64 == lR)|base.B2i32(uint32(av) < 4) == 0 {
		goto cf
	}
	hy = au
	en = av
cg:
	if en == 0 {
		goto aa
	}
	aW = hy
	aX = en
n:
	cd = aW
	hz = aX
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if 64 == lT {
		goto ci
	}
	hA = 1
	hB = hz - hA
	if hB != 0 {
		cd = cd + hA
		hz = hB
		goto ch
	}
aa:
	eo = 0
cj:
	hC = eo - p
	if hC == -1 {
		goto ck
	}
	hD = hC
cl:
	if eo != 0 {
		goto cm
	}
	Y = x
cn:
	if 64 < uint32(Y) {
		goto co
	}
	if Y == 0 {
		r = x
		j = p
		goto w
	}
	y = c + 224
	ep = m.G0
	O = ep + -64
	m.G0 = O
	lU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < lU {
		goto c
	}
	hE = 0
	if p|base.B2i32(Y == hE) != 0 {
		goto cp
	}
	hF = hE
cq:
	if hF == 0 {
		goto cr
	}
	if Y < 0 {
		goto cs
	}
	P = Y
ct:
	if P <= 0 {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+52))
	hG = eq + bk
	if hG == p {
		goto cu
	}
	if base.B2i32(uint32(p) < uint32(eq))|base.B2i32(uint32(hG) <= uint32(p)) != 0 {
		goto ab
	}
	lY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if P < lY-bk {
		goto ab
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = er
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(er)
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ep + -47
	m.StepsLeft = b - 1
	lZ = Fn8440(m, ep+-56, p, P, l3)
	a = m.M
	b = m.StepsLeft
	l4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(O)+60))
	m.StepsLeft = b - 1
	l6 = Fn8440(m, y, l4, l5, l3)
	a = m.M
	b = m.StepsLeft
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if l7 == er {
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hI == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, hI)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = O - -64
	r = x - Y
	j = p + Y
w:
	ce = 0
	if base.B2i32(j&3 == ce)|base.B2i32(r == ce) == ce {
		goto cv
	}
	aw = j
	ax = r
	bl = base.B2i32(r != ce)
y:
	if bl == 0 {
		goto ac
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if base.B2i32(64 == mi)|base.B2i32(uint32(ax) < 4) == 0 {
		goto cw
	}
	hT = aw
	ey = ax
cx:
	if ey == 0 {
		goto ac
	}
	aY = hT
	aZ = ey
o:
	cm = aY
	hU = aZ
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if 64 == mk {
		goto cz
	}
	hV = 1
	hW = hU - hV
	if hW != 0 {
		cm = cm + hV
		hU = hW
		goto cy
	}
ac:
	ez = 0
cA:
	eA = 0
	if j == eA {
		goto cB
	}
	eC = 0
	if ez != 0 {
		goto cC
	}
	cn = -1
cD:
	if cn == -1 {
		k = eC
		i = eA
		eU = eC
		eV = eC
		goto ad
	}
	g = j + cn
	h = r - cn
	co = 0
	if base.B2i32(g&3 == co)|base.B2i32(h == co) == co {
		goto cE
	}
	ay = g
	az = h
	bm = base.B2i32(h != co)
z:
	if bm == 0 {
		goto ae
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(61 == mp)|base.B2i32(uint32(az) < 4) == 0 {
		goto cF
	}
	h5 = ay
	eJ = az
cG:
	if eJ == 0 {
		goto ae
	}
	a0 = h5
	a1 = eJ
p:
	cw = a0
	h6 = a1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if 61 == mr {
		goto cI
	}
	h7 = 1
	h8 = h6 - h7
	if h8 != 0 {
		cw = cw + h7
		h6 = h8
		goto cH
	}
ae:
	eK = 0
cJ:
	cx = 0
	if base.B2i32(g&3 == cx)|base.B2i32(h == cx) == cx {
		goto cK
	}
	aA = g
	aB = h
	bn = base.B2i32(h != cx)
A:
	if bn == 0 {
		goto af
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if base.B2i32(59 == mw)|base.B2i32(uint32(aB) < 4) == 0 {
		goto cL
	}
	ii = aA
	eR = aB
cM:
	if eR == 0 {
		goto af
	}
	a2 = ii
	a3 = eR
q:
	cF = a2
	ij = a3
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if 59 == my {
		goto cO
	}
	ik = 1
	il = ij - ik
	if il != 0 {
		cF = cF + ik
		ij = il
		goto cN
	}
af:
	eS = 0
cP:
	if eS != 0 {
		goto cQ
	}
	im = -1
cR:
	if eK != 0 {
		goto cS
	}
	eT = -1
cT:
	k = h
	i = g
	eU = base.B2i32(uint32(eT) < uint32(im))
	eV = base.B2i32(eT != -1)
ad:
	in = 0
	io = eV | base.B2i32(k == in)
	if hk == in {
		goto cU
	}
	if io == 0 {
		goto cV
	}
cW:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	switch m4 - 6 {
	case 0:
		goto cX
	default:
		aa = k
		al = i
	case 3:
		goto cY
	case 4:
		goto cZ
	case 5:
		goto c0
	}
j:
	ns = *(*int32)(unsafe.Add(a, uint32(c)+224))
	nt = *(*int32)(unsafe.Add(a, uint32(c)+276))
	nu = *(*int32)(unsafe.Add(a, uint32(l1)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+8))
	m.StepsLeft = b - 1
	m.T0[nv].(func(*base.Module, int32, int32, int32))(m, l1, ns, nt)
	a = m.M
	b = m.StepsLeft
	iU = 0
	if base.B2i32(eU&base.B2i32(aa != iU) == iU)|base.B2i32(1 < uint32(l2)) != 0 {
		goto k
	}
	cH = 1
	nw = *(*int32)(unsafe.Add(a, uint32(l1)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+8))
	m.StepsLeft = b - 1
	m.T0[nx].(func(*base.Module, int32, int32, int32))(m, l1, 8572878, cH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa - cH
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = al + cH
	nT = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = nT
	m.StepsLeft = b - 1
	Fn8627(m, c+8, l1, cH, l3)
	a = m.M
	b = m.StepsLeft
	goto k
O:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if j5 != 0 {
		goto c1
	}
	dx = 0
c2:
	kw = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if kw != 0 {
		goto c3
	}
	dK = dx
c4:
	kY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if kY == 0 {
		bi = dK
		goto D
	}
	e = c + 224
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if kZ != 0 {
		dV = g1
		goto ag
	}
	ae = g1 + 2
	g2 = 0
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g2 < k0 {
		dS = g2
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae <= aQ {
		dS = 1
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b0 = dL + 1
	aR = ae + aQ
	if base.B2i32(aR <= ae)|base.B2i32(aR <= 0) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	dM = Fn1061(m, aR)
	a = m.M
	b = m.StepsLeft
	if dM == 0 {
		goto ah
	}
	if dL < 0 {
		goto ai
	}
	if b0 < aQ {
		goto c5
	}
	dN = aQ
c6:
	if dN < aR {
		goto c7
	}
	dO = aR
c8:
	if dO == 0 {
		goto ai
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, dM, k1, dO)
ai:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k2 == 0 {
		goto aj
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g3 == 25542640 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, g3)
	a = m.M
	b = m.StepsLeft
aj:
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(g4)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	dT = g4
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if dT == 0 {
		dV = dU
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dU + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	k6 = 95
	*(*uint8)(unsafe.Add(a, uint32(k5+dU))) = uint8(k6)
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	k9 = 0
	*(*uint8)(unsafe.Add(a, uint32(k7+k8))) = uint8(k9)
	la = *(*int32)(unsafe.Add(a, uint32(c)+276))
	dV = la
ag:
	af = dV + 2
	g7 = 0
	lb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g7 < lb {
		d3 = g7
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af <= aS {
		d3 = 1
		goto G
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b1 = dW + 1
	aT = af + aS
	if base.B2i32(aT <= af)|base.B2i32(aT <= 0) != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	dX = Fn1061(m, aT)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto al
	}
	if dW < 0 {
		goto am
	}
	if b1 < aS {
		goto c9
	}
	dY = aS
da:
	if dY < aT {
		goto db
	}
	dZ = aT
dc:
	if dZ == 0 {
		goto am
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, dX, lc, dZ)
am:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ld == 0 {
		goto an
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g8 == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, g8)
	a = m.M
	b = m.StepsLeft
an:
	g9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(g9)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	d4 = g9
ao:
	if d4 != 0 {
		goto dd
	}
de:
	w = c + 224
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d5 = m.G0
	L = d5 + -64
	m.G0 = L
	ll = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ll {
		goto d
	}
	hd = 0
	if at|base.B2i32(b2 == hd) != 0 {
		goto df
	}
	he = hd
dg:
	if he == 0 {
		goto dh
	}
	if b2 < 0 {
		goto di
	}
	N = b2
dj:
	if N <= 0 {
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)+52))
	hf = d6 + bh
	if hf == at {
		goto dk
	}
	if base.B2i32(uint32(at) < uint32(d6))|base.B2i32(uint32(hf) <= uint32(at)) != 0 {
		goto ap
	}
	lp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if N < lp-bh {
		goto ap
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = d7
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(d7)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d5 + -47
	m.StepsLeft = b - 1
	lq = Fn8440(m, d5+-56, at, N, l3)
	a = m.M
	b = m.StepsLeft
	lr = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(L)+60))
	m.StepsLeft = b - 1
	lt = Fn8440(m, w, lr, ls, l3)
	a = m.M
	b = m.StepsLeft
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if lu == d7 {
		goto d
	}
	hh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if hh == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, hh)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = L - -64
	bi = dK + 1
	goto D
bt:
	gp = gg
	gq = 0
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	m.StepsLeft = b - 1
	jM = Fn8475(m, gc)
	a = m.M
	b = m.StepsLeft
	bU = jM
	goto by
B:
	t = c + 224
	m.StepsLeft = b - 1
	bV = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	di = m.G0
	F = di + -64
	m.G0 = F
	jP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < jP {
		goto e
	}
	gu = 0
	if E|base.B2i32(bV == gu) != 0 {
		goto dl
	}
	gv = gu
dm:
	if gv == 0 {
		goto dn
	}
	if bV < 0 {
		goto do
	}
	G = bV
dp:
	if G <= 0 {
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(t)+52))
	gw = dj + be
	if gw == E {
		goto dq
	}
	if base.B2i32(uint32(E) < uint32(dj))|base.B2i32(uint32(gw) <= uint32(E)) != 0 {
		goto aq
	}
	jT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if G < jT-be {
		goto aq
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = dk
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = di + -47
	m.StepsLeft = b - 1
	jU = Fn8440(m, di+-56, E, G, l3)
	a = m.M
	b = m.StepsLeft
	jV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	jX = Fn8440(m, t, jV, jW, l3)
	a = m.M
	b = m.StepsLeft
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if jY == dk {
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if gy == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, gy)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = F - -64
	bi = 0
	goto D
bz:
	E = bU + 19
	goto B
bA:
	jO = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	if gs != 0 {
		goto dr
	}
	gt = 8637602
ds:
	E = gt
	goto B
dr:
	gt = gs
	goto ds
dl:
	gv = base.B2i32(-1 <= bV)
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
do:
	m.StepsLeft = b - 1
	jQ = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	G = jQ
	goto dp
dq:
	jR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if !(jR-be <= G) {
		gx = G + be
		*(*int32)(unsafe.Add(a, uint32(t)+52)) = gx
		jS = 0
		*(*uint8)(unsafe.Add(a, uint32(gx+dj))) = uint8(jS)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto e
aq:
	gz = 0
	m.StepsLeft = b - 1
	jZ = Fn8438(m, t, G+be+1, gz, l3)
	a = m.M
	b = m.StepsLeft
	if jZ == gz {
		goto e
	}
	if G != 0 {
		goto dt
	}
du:
	j2 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	gA = j2 + G
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = gA
	j3 = *(*int32)(unsafe.Add(a, uint32(t)))
	j4 = 0
	*(*uint8)(unsafe.Add(a, uint32(j3+gA))) = uint8(j4)
	goto e
dt:
	j0 = *(*int32)(unsafe.Add(a, uint32(t)))
	j1 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	base.MemoryCopy(m, j0+j1, E, G)
	goto du
c1:
	l = c + 224
	ac = ge + 2
	gB = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gB < j6 {
		ds = gB
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ac <= aM {
		ds = 1
		goto H
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)+52))
	bW = dl + 1
	aN = ac + aM
	if base.B2i32(aN <= ac)|base.B2i32(aN <= 0) != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	dm = Fn1061(m, aN)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		goto ar
	}
	if dl < 0 {
		goto as
	}
	if bW < aM {
		goto dv
	}
	dn = aM
dw:
	if dn < aN {
		goto dx
	}
	do = aN
dy:
	if do == 0 {
		goto as
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, dm, j7, do)
as:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if j8 == 0 {
		goto at
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if gC == 25542640 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, gC)
	a = m.M
	b = m.StepsLeft
at:
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(gD)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	dt = gD
au:
	if dt != 0 {
		goto dz
	}
dA:
	u = c + 224
	ar = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+220))
	du = m.G0
	H = du + -64
	m.G0 = H
	kg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < kg {
		goto f
	}
	gH = 0
	if ar|base.B2i32(bX == gH) != 0 {
		goto dB
	}
	gI = gH
dC:
	if gI == 0 {
		goto dD
	}
	if bX < 0 {
		goto dE
	}
	I = bX
dF:
	if I <= 0 {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+52))
	gJ = dv + bf
	if gJ == ar {
		goto dG
	}
	if base.B2i32(uint32(ar) < uint32(dv))|base.B2i32(uint32(gJ) <= uint32(ar)) != 0 {
		goto av
	}
	kk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if I < kk-bf {
		goto av
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = dw
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = du + -47
	m.StepsLeft = b - 1
	kl = Fn8440(m, du+-56, ar, I, l3)
	a = m.M
	b = m.StepsLeft
	km = *(*int32)(unsafe.Add(a, uint32(H)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(H)+60))
	m.StepsLeft = b - 1
	ko = Fn8440(m, u, km, kn, l3)
	a = m.M
	b = m.StepsLeft
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if kp == dw {
		goto f
	}
	gL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if gL == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, gL)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = H - -64
	dx = 1
	goto c2
H:
	dt = ds
	goto au
ar:
	if ac <= 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	dp = Fn1061(m, ac)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto aw
	}
	if dl < 0 {
		goto ax
	}
	if bW < aM {
		goto dH
	}
	dq = aM
dI:
	if dq < ac {
		goto dJ
	}
	dr = ac
dK:
	if dr == 0 {
		goto ax
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, dp, j9, dr)
ax:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ka == 0 {
		goto ay
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l)))
	if gE == 25542640 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, gE)
	a = m.M
	b = m.StepsLeft
ay:
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(gF)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	dt = gF
	goto au
dv:
	dn = bW
	goto dw
dx:
	do = dn
	goto dy
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	ds = 0
	goto H
dH:
	dq = bW
	goto dI
dJ:
	dr = dq
	goto dK
dz:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = gG + 1
	kb = *(*int32)(unsafe.Add(a, uint32(c)+224))
	kc = 95
	*(*uint8)(unsafe.Add(a, uint32(gG+kb))) = uint8(kc)
	kd = *(*int32)(unsafe.Add(a, uint32(c)+224))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+276))
	kf = 0
	*(*uint8)(unsafe.Add(a, uint32(kd+ke))) = uint8(kf)
	goto dA
dB:
	gI = base.B2i32(-1 <= bX)
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
dE:
	m.StepsLeft = b - 1
	kh = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	I = kh
	goto dF
dG:
	ki = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if !(ki-bf <= I) {
		gK = I + bf
		*(*int32)(unsafe.Add(a, uint32(u)+52)) = gK
		kj = 0
		*(*uint8)(unsafe.Add(a, uint32(gK+dv))) = uint8(kj)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto f
av:
	gM = 0
	m.StepsLeft = b - 1
	kq = Fn8438(m, u, I+bf+1, gM, l3)
	a = m.M
	b = m.StepsLeft
	if kq == gM {
		goto f
	}
	if I != 0 {
		goto dL
	}
dM:
	kt = *(*int32)(unsafe.Add(a, uint32(u)+52))
	gN = kt + I
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = gN
	ku = *(*int32)(unsafe.Add(a, uint32(u)))
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(ku+gN))) = uint8(kv)
	goto f
dL:
	kr = *(*int32)(unsafe.Add(a, uint32(u)))
	ks = *(*int32)(unsafe.Add(a, uint32(u)+52))
	base.MemoryCopy(m, kr+ks, ar, I)
	goto dM
c3:
	n = c + 224
	kx = *(*int32)(unsafe.Add(a, uint32(c)+276))
	ad = kx + 2
	gO = 0
	ky = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gO < ky {
		dF = gO
		goto I
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ad <= aO {
		dF = 1
		goto I
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)+52))
	bY = dy + 1
	aP = ad + aO
	if base.B2i32(aP <= ad)|base.B2i32(aP <= 0) != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	dz = Fn1061(m, aP)
	a = m.M
	b = m.StepsLeft
	if dz == 0 {
		goto az
	}
	if dy < 0 {
		goto aA
	}
	if bY < aO {
		goto dN
	}
	dA = aO
dO:
	if dA < aP {
		goto dP
	}
	dB = aP
dQ:
	if dB == 0 {
		goto aA
	}
	kz = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, dz, kz, dB)
aA:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if kA == 0 {
		goto aB
	}
	gP = *(*int32)(unsafe.Add(a, uint32(n)))
	if gP == 25542640 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, gP)
	a = m.M
	b = m.StepsLeft
aB:
	gQ = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(gQ)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(n))) = dz
	dG = gQ
aC:
	if dG != 0 {
		goto dR
	}
dS:
	v = c + 224
	as = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dH = m.G0
	J = dH + -64
	m.G0 = J
	kI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < kI {
		goto g
	}
	gU = 0
	if as|base.B2i32(bZ == gU) != 0 {
		goto dT
	}
	gV = gU
dU:
	if gV == 0 {
		goto dV
	}
	if bZ < 0 {
		goto dW
	}
	K = bZ
dX:
	if K <= 0 {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+52))
	gW = dI + bg
	if gW == as {
		goto dY
	}
	if base.B2i32(uint32(as) < uint32(dI))|base.B2i32(uint32(gW) <= uint32(as)) != 0 {
		goto aD
	}
	kM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if K < kM-bg {
		goto aD
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = dJ
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(dJ)
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dH + -47
	m.StepsLeft = b - 1
	kN = Fn8440(m, dH+-56, as, K, l3)
	a = m.M
	b = m.StepsLeft
	kO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(J)+60))
	m.StepsLeft = b - 1
	kQ = Fn8440(m, v, kO, kP, l3)
	a = m.M
	b = m.StepsLeft
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if kR == dJ {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if gY == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, gY)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = J - -64
	dK = dx + 1
	goto c4
I:
	dG = dF
	goto aC
az:
	if ad <= 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	dC = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto aE
	}
	if dy < 0 {
		goto aF
	}
	if bY < aO {
		goto dZ
	}
	dD = aO
d0:
	if dD < ad {
		goto d1
	}
	dE = ad
d2:
	if dE == 0 {
		goto aF
	}
	kB = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, dC, kB, dE)
aF:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if kC == 0 {
		goto aG
	}
	gR = *(*int32)(unsafe.Add(a, uint32(n)))
	if gR == 25542640 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, gR)
	a = m.M
	b = m.StepsLeft
aG:
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(gS)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	dG = gS
	goto aC
dN:
	dA = bY
	goto dO
dP:
	dB = dA
	goto dQ
aE:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	dF = 0
	goto I
dZ:
	dD = bY
	goto d0
d1:
	dE = dD
	goto d2
dR:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = gT + 1
	kD = *(*int32)(unsafe.Add(a, uint32(c)+224))
	kE = 95
	*(*uint8)(unsafe.Add(a, uint32(gT+kD))) = uint8(kE)
	kF = *(*int32)(unsafe.Add(a, uint32(c)+224))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+276))
	kH = 0
	*(*uint8)(unsafe.Add(a, uint32(kF+kG))) = uint8(kH)
	goto dS
dT:
	gV = base.B2i32(-1 <= bZ)
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
dW:
	m.StepsLeft = b - 1
	kJ = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	K = kJ
	goto dX
dY:
	kK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if !(kK-bg <= K) {
		gX = K + bg
		*(*int32)(unsafe.Add(a, uint32(v)+52)) = gX
		kL = 0
		*(*uint8)(unsafe.Add(a, uint32(gX+dI))) = uint8(kL)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto g
aD:
	gZ = 0
	m.StepsLeft = b - 1
	kS = Fn8438(m, v, K+bg+1, gZ, l3)
	a = m.M
	b = m.StepsLeft
	if kS == gZ {
		goto g
	}
	if K != 0 {
		goto d3
	}
d4:
	kV = *(*int32)(unsafe.Add(a, uint32(v)+52))
	g0 = kV + K
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = g0
	kW = *(*int32)(unsafe.Add(a, uint32(v)))
	kX = 0
	*(*uint8)(unsafe.Add(a, uint32(kW+g0))) = uint8(kX)
	goto g
d3:
	kT = *(*int32)(unsafe.Add(a, uint32(v)))
	kU = *(*int32)(unsafe.Add(a, uint32(v)+52))
	base.MemoryCopy(m, kT+kU, as, K)
	goto d4
F:
	dT = dS
	goto ak
ah:
	if ae <= 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	dP = Fn1061(m, ae)
	a = m.M
	b = m.StepsLeft
	if dP == 0 {
		goto aH
	}
	if dL < 0 {
		goto aI
	}
	if b0 < aQ {
		goto d5
	}
	dQ = aQ
d6:
	if dQ < ae {
		goto d7
	}
	dR = ae
d8:
	if dR == 0 {
		goto aI
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, dP, k3, dR)
aI:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k4 == 0 {
		goto aJ
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g5 == 25542640 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn1062(m, g5)
	a = m.M
	b = m.StepsLeft
aJ:
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	dT = g6
	goto ak
c5:
	dN = b0
	goto c6
c7:
	dO = dN
	goto c8
aH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	dS = 0
	goto F
d5:
	dQ = b0
	goto d6
d7:
	dR = dQ
	goto d8
G:
	d4 = d3
	goto ao
al:
	if af <= 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	d0 = Fn1061(m, af)
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		goto aK
	}
	if dW < 0 {
		goto aL
	}
	if b1 < aS {
		goto d9
	}
	d1 = aS
ea:
	if d1 < af {
		goto eb
	}
	d2 = af
ec:
	if d2 == 0 {
		goto aL
	}
	le = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, d0, le, d2)
aL:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if lf == 0 {
		goto aM
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if ha == 25542640 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1062(m, ha)
	a = m.M
	b = m.StepsLeft
aM:
	hb = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(hb)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	d4 = hb
	goto ao
c9:
	dY = b1
	goto da
db:
	dZ = dY
	goto dc
aK:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	d3 = 0
	goto G
d9:
	d1 = b1
	goto ea
eb:
	d2 = d1
	goto ec
dd:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = hc + 1
	lg = *(*int32)(unsafe.Add(a, uint32(c)+224))
	lh = 95
	*(*uint8)(unsafe.Add(a, uint32(hc+lg))) = uint8(lh)
	li = *(*int32)(unsafe.Add(a, uint32(c)+224))
	lj = *(*int32)(unsafe.Add(a, uint32(c)+276))
	lk = 0
	*(*uint8)(unsafe.Add(a, uint32(li+lj))) = uint8(lk)
	goto de
df:
	he = base.B2i32(-1 <= b2)
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto d
di:
	m.StepsLeft = b - 1
	lm = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	N = lm
	goto dj
dk:
	ln = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if !(ln-bh <= N) {
		hg = N + bh
		*(*int32)(unsafe.Add(a, uint32(w)+52)) = hg
		lo = 0
		*(*uint8)(unsafe.Add(a, uint32(hg+d6))) = uint8(lo)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto d
ap:
	hi = 0
	m.StepsLeft = b - 1
	lv = Fn8438(m, w, N+bh+1, hi, l3)
	a = m.M
	b = m.StepsLeft
	if lv == hi {
		goto d
	}
	if N != 0 {
		goto ed
	}
ee:
	ly = *(*int32)(unsafe.Add(a, uint32(w)+52))
	hj = ly + N
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = hj
	lz = *(*int32)(unsafe.Add(a, uint32(w)))
	lA = 0
	*(*uint8)(unsafe.Add(a, uint32(lz+hj))) = uint8(lA)
	goto d
ed:
	lw = *(*int32)(unsafe.Add(a, uint32(w)))
	lx = *(*int32)(unsafe.Add(a, uint32(w)+52))
	base.MemoryCopy(m, lw+lx, at, N)
	goto ee
b5:
	d8 = gd - W
	goto b6
a:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = e9
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(e9)
	Z = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if Z != 0 {
		goto ef
	}
	bp = e9
eg:
	A = c + 224
	fa = m.G0
	U = fa + -64
	m.G0 = U
	nc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < nc {
		goto h
	}
	iN = 0
	if Z|base.B2i32(bp == iN) != 0 {
		goto eh
	}
	iO = iN
ei:
	if iO == 0 {
		goto ej
	}
	if bp < 0 {
		goto ek
	}
	V = bp
el:
	if V <= 0 {
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(A)+52))
	iP = fb + bq
	if iP == Z {
		goto em
	}
	if base.B2i32(uint32(Z) < uint32(fb))|base.B2i32(uint32(iP) <= uint32(Z)) != 0 {
		goto aN
	}
	ng = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if V < ng-bq {
		goto aN
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(U)+60)) = fc
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(U)+16)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = fa + -47
	m.StepsLeft = b - 1
	nh = Fn8440(m, fa+-56, Z, V, l3)
	a = m.M
	b = m.StepsLeft
	ni = *(*int32)(unsafe.Add(a, uint32(U)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(U)+60))
	m.StepsLeft = b - 1
	nk = Fn8440(m, A, ni, nj, l3)
	a = m.M
	b = m.StepsLeft
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if nl == fc {
		goto h
	}
	iR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if iR == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, iR)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = U - -64
	aa = k
	al = i
	goto j
co:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
b7:
	r = 0
	j = X
	goto w
E:
	eh = eg
	goto Z
W:
	if ag <= 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	ed = Fn1061(m, ag)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto aO
	}
	if d9 < 0 {
		goto aP
	}
	if b4 < aU {
		goto en
	}
	ee = aU
eo:
	if ee < ag {
		goto ep
	}
	ef = ag
eq:
	if ef == 0 {
		goto aP
	}
	lG = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, ed, lG, ef)
aP:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if lH == 0 {
		goto aQ
	}
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	if ho == 25542640 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
aQ:
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(hp)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	eh = hp
	goto Z
b8:
	eb = b4
	goto b9
ca:
	ec = eb
	goto cb
aO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	eg = 0
	goto E
en:
	ee = b4
	goto eo
ep:
	ef = ee
	goto eq
cc:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = hq + 1
	lI = *(*int32)(unsafe.Add(a, uint32(c)+224))
	lJ = 46
	*(*uint8)(unsafe.Add(a, uint32(hq+lI))) = uint8(lJ)
	lK = *(*int32)(unsafe.Add(a, uint32(c)+224))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+276))
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(lK+lL))) = uint8(lM)
	goto cd
ce:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lN == 64 {
		goto er
	}
	b6 = x - 1
	ei = 0
	b7 = X + 2
	if base.B2i32(b7&3 == ei)|base.B2i32(b6 == ei) != 0 {
		au = b7
		av = b6
		bj = base.B2i32(b6 != ei)
		goto x
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if lO == 64 {
		aW = b7
		aX = b6
		goto n
	}
	b8 = x - 2
	ej = 0
	i1 = 3
	b9 = X + i1
	if base.B2i32(b9&i1 == ej)|base.B2i32(b8 == ej) != 0 {
		au = b9
		av = b8
		bj = base.B2i32(b8 != ej)
		goto x
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if lP == 64 {
		aW = b9
		aX = b8
		goto n
	}
	hs = 3
	ca = x - hs
	ek = 0
	cb = X + 4
	if base.B2i32(cb&hs == ek)|base.B2i32(ca == ek) != 0 {
		au = cb
		av = ca
		bj = base.B2i32(ca != ek)
		goto x
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if lQ == 64 {
		aW = cb
		aX = ca
		goto n
	}
	ht = x - 4
	au = X + 5
	av = ht
	bj = base.B2i32(ht != 0)
	goto x
er:
	aW = p
	aX = x
	goto n
cf:
	cc = au
	el = av
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cc)))
	hu = lS ^ 1077952576
	hv = -2139062144
	if (16843008-hu|hu)&hv != hv {
		aW = cc
		aX = el
		goto n
	}
	hw = 4
	hx = cc + hw
	em = el - hw
	if 3 < uint32(em) {
		cc = hx
		el = em
		goto es
	}
	hy = hx
	en = em
	goto cg
ci:
	eo = cd
	goto cj
ck:
	hD = x
	goto cl
cm:
	Y = hD
	goto cn
cp:
	hF = base.B2i32(-1 <= Y)
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
cs:
	m.StepsLeft = b - 1
	lV = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	P = lV
	goto ct
cu:
	lW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if !(lW-bk <= P) {
		hH = P + bk
		*(*int32)(unsafe.Add(a, uint32(y)+52)) = hH
		lX = 0
		*(*uint8)(unsafe.Add(a, uint32(hH+eq))) = uint8(lX)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto c
ab:
	hJ = 0
	m.StepsLeft = b - 1
	l8 = Fn8438(m, y, P+bk+1, hJ, l3)
	a = m.M
	b = m.StepsLeft
	if l8 == hJ {
		goto c
	}
	if P != 0 {
		goto et
	}
eu:
	mb = *(*int32)(unsafe.Add(a, uint32(y)+52))
	hK = mb + P
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = hK
	mc = *(*int32)(unsafe.Add(a, uint32(y)))
	md = 0
	*(*uint8)(unsafe.Add(a, uint32(mc+hK))) = uint8(md)
	goto c
et:
	l9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ma = *(*int32)(unsafe.Add(a, uint32(y)+52))
	base.MemoryCopy(m, l9+ma, p, P)
	goto eu
cv:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if me == 64 {
		goto ev
	}
	hL = 1
	cf = r - hL
	es = 0
	cg = j + hL
	if base.B2i32(cg&3 == es)|base.B2i32(cf == es) != 0 {
		aw = cg
		ax = cf
		bl = base.B2i32(cf != es)
		goto y
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if mf == 64 {
		aY = cg
		aZ = cf
		goto o
	}
	hM = 2
	ch = r - hM
	et = 0
	ci = j + hM
	if base.B2i32(ci&3 == et)|base.B2i32(ch == et) != 0 {
		aw = ci
		ax = ch
		bl = base.B2i32(ch != et)
		goto y
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if mg == 64 {
		aY = ci
		aZ = ch
		goto o
	}
	eu = 3
	cj = r - eu
	ev = 0
	ck = j + eu
	if base.B2i32(ck&eu == ev)|base.B2i32(cj == ev) != 0 {
		aw = ck
		ax = cj
		bl = base.B2i32(cj != ev)
		goto y
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if mh == 64 {
		aY = ck
		aZ = cj
		goto o
	}
	hN = 4
	hO = r - hN
	aw = j + hN
	ax = hO
	bl = base.B2i32(hO != 0)
	goto y
ev:
	aY = j
	aZ = r
	goto o
cw:
	cl = aw
	ew = ax
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cl)))
	hP = mj ^ 1077952576
	hQ = -2139062144
	if (16843008-hP|hP)&hQ != hQ {
		aY = cl
		aZ = ew
		goto o
	}
	hR = 4
	hS = cl + hR
	ex = ew - hR
	if 3 < uint32(ex) {
		cl = hS
		ew = ex
		goto ew
	}
	hT = hS
	ey = ex
	goto cx
cz:
	ez = cm
	goto cA
cB:
	eB = 0
	k = eB
	i = eA
	eU = eB
	eV = eB
	goto ad
cC:
	cn = ez - j
	goto cD
cE:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ml == 61 {
		goto ex
	}
	hX = 1
	cp = h - hX
	eD = 0
	cq = g + hX
	if base.B2i32(cq&3 == eD)|base.B2i32(cp == eD) != 0 {
		ay = cq
		az = cp
		bm = base.B2i32(cp != eD)
		goto z
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if mm == 61 {
		a0 = cq
		a1 = cp
		goto p
	}
	hY = 2
	cr = h - hY
	eE = 0
	cs = g + hY
	if base.B2i32(cs&3 == eE)|base.B2i32(cr == eE) != 0 {
		ay = cs
		az = cr
		bm = base.B2i32(cr != eE)
		goto z
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if mn == 61 {
		a0 = cs
		a1 = cr
		goto p
	}
	eF = 3
	ct = h - eF
	eG = 0
	cu = g + eF
	if base.B2i32(cu&eF == eG)|base.B2i32(ct == eG) != 0 {
		ay = cu
		az = ct
		bm = base.B2i32(ct != eG)
		goto z
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if mo == 61 {
		a0 = cu
		a1 = ct
		goto p
	}
	hZ = 4
	h0 = h - hZ
	ay = g + hZ
	az = h0
	bm = base.B2i32(h0 != 0)
	goto z
ex:
	a0 = g
	a1 = h
	goto p
cF:
	cv = ay
	eH = az
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cv)))
	h1 = mq ^ 1027423549
	h2 = -2139062144
	if (16843008-h1|h1)&h2 != h2 {
		a0 = cv
		a1 = eH
		goto p
	}
	h3 = 4
	h4 = cv + h3
	eI = eH - h3
	if 3 < uint32(eI) {
		cv = h4
		eH = eI
		goto ey
	}
	h5 = h4
	eJ = eI
	goto cG
cI:
	eK = cw
	goto cJ
cK:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ms == 59 {
		goto ez
	}
	h9 = 1
	cy = h - h9
	eL = 0
	cz = g + h9
	if base.B2i32(cz&3 == eL)|base.B2i32(cy == eL) != 0 {
		aA = cz
		aB = cy
		bn = base.B2i32(cy != eL)
		goto A
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if mt == 59 {
		a2 = cz
		a3 = cy
		goto q
	}
	ia = 2
	cA = h - ia
	eM = 0
	cB = g + ia
	if base.B2i32(cB&3 == eM)|base.B2i32(cA == eM) != 0 {
		aA = cB
		aB = cA
		bn = base.B2i32(cA != eM)
		goto A
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if mu == 59 {
		a2 = cB
		a3 = cA
		goto q
	}
	eN = 3
	cC = h - eN
	eO = 0
	cD = g + eN
	if base.B2i32(cD&eN == eO)|base.B2i32(cC == eO) != 0 {
		aA = cD
		aB = cC
		bn = base.B2i32(cC != eO)
		goto A
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if mv == 59 {
		a2 = cD
		a3 = cC
		goto q
	}
	ib = 4
	ic = h - ib
	aA = g + ib
	aB = ic
	bn = base.B2i32(ic != 0)
	goto A
ez:
	a2 = g
	a3 = h
	goto q
cL:
	cE = aA
	eP = aB
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cE)))
	id = mx ^ 993737531
	ie = -2139062144
	if (16843008-id|id)&ie != ie {
		a2 = cE
		a3 = eP
		goto q
	}
	ig = 4
	ih = cE + ig
	eQ = eP - ig
	if 3 < uint32(eQ) {
		cE = ih
		eP = eQ
		goto eA
	}
	ii = ih
	eR = eQ
	goto cM
cO:
	eS = cF
	goto cP
cQ:
	im = eS - g
	goto cR
cS:
	eT = eK - g
	goto cT
cU:
	if io != 0 {
		aa = k
		al = i
		goto j
	}
	z = c + 224
	eW = m.G0
	Q = eW + -64
	m.G0 = Q
	mz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < mz {
		goto i
	}
	ip = 0
	if i|base.B2i32(k == ip) != 0 {
		goto eB
	}
	iq = ip
eC:
	if iq == 0 {
		goto eD
	}
	if k < 0 {
		goto eE
	}
	R = k
eF:
	if R <= 0 {
		goto i
	}
	eX = *(*int32)(unsafe.Add(a, uint32(z)))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+52))
	ir = eX + bo
	if ir == i {
		goto eG
	}
	if base.B2i32(uint32(i) < uint32(eX))|base.B2i32(uint32(ir) <= uint32(i)) != 0 {
		goto aR
	}
	mD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if R < mD-bo {
		goto aR
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = eY
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Q)+16)) = uint16(eY)
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = eW + -47
	m.StepsLeft = b - 1
	mE = Fn8440(m, eW+-56, i, R, l3)
	a = m.M
	b = m.StepsLeft
	mF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	mG = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	m.StepsLeft = b - 1
	mH = Fn8440(m, z, mF, mG, l3)
	a = m.M
	b = m.StepsLeft
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if mI == eY {
		goto i
	}
	it = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if it == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, it)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = Q - -64
	iw = 0
	aa = iw
	al = iw
	goto j
eB:
	iq = base.B2i32(-1 <= k)
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
eE:
	m.StepsLeft = b - 1
	mA = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	R = mA
	goto eF
eG:
	mB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if !(mB-bo <= R) {
		is = R + bo
		*(*int32)(unsafe.Add(a, uint32(z)+52)) = is
		mC = 0
		*(*uint8)(unsafe.Add(a, uint32(is+eX))) = uint8(mC)
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto i
aR:
	iu = 0
	m.StepsLeft = b - 1
	mJ = Fn8438(m, z, R+bo+1, iu, l3)
	a = m.M
	b = m.StepsLeft
	if mJ == iu {
		goto i
	}
	if R != 0 {
		goto eH
	}
eI:
	mM = *(*int32)(unsafe.Add(a, uint32(z)+52))
	iv = mM + R
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = iv
	mN = *(*int32)(unsafe.Add(a, uint32(z)))
	mO = 0
	*(*uint8)(unsafe.Add(a, uint32(mN+iv))) = uint8(mO)
	goto i
eH:
	mK = *(*int32)(unsafe.Add(a, uint32(z)))
	mL = *(*int32)(unsafe.Add(a, uint32(z)+52))
	base.MemoryCopy(m, mK+mL, i, R)
	goto eI
cV:
	if 2 <= uint32(bi) {
		goto eJ
	}
eK:
	ix = 1
	iy = ix - bi
	if uint32(iy) <= uint32(ix) {
		goto eL
	}
	iz = 0
eM:
	iA = iz + 1
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = c + 224
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+276))
	ah = mQ + 2
	iB = 0
	mR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if iB < mR {
		e6 = iB
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ah <= a4 {
		e6 = 1
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	cG = eZ + 1
	a5 = ah + a4
	if base.B2i32(a5 <= ah)|base.B2i32(a5 <= 0) != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	e0 = Fn1061(m, a5)
	a = m.M
	b = m.StepsLeft
	if e0 == 0 {
		goto aS
	}
	if eZ < 0 {
		goto aT
	}
	if cG < a4 {
		goto eO
	}
	e1 = a4
eP:
	if e1 < a5 {
		goto eQ
	}
	e2 = a5
eR:
	if e2 == 0 {
		goto aT
	}
	mS = *(*int32)(unsafe.Add(a, uint32(q)))
	base.MemoryCopy(m, e0, mS, e2)
aT:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if mT == 0 {
		goto aU
	}
	iC = *(*int32)(unsafe.Add(a, uint32(q)))
	if iC == 25542640 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1062(m, iC)
	a = m.M
	b = m.StepsLeft
aU:
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(q))) = e0
	e7 = iD
aV:
	if e7 != 0 {
		goto eS
	}
eT:
	iH = iA - 1
	if iH != 0 {
		iA = iH
		goto eN
	}
aW:
	iI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k - iI
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + iI
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 25543276
	nE = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = nE
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = c + 224
	iJ = 0
	m.StepsLeft = b - 1
	m2 = Fn8636(m, c+16, 64, c+436, base.B2i32(m1 != iJ), l3)
	a = m.M
	b = m.StepsLeft
	m3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if iJ < m3 {
		goto k
	}
	goto cW
eJ:
	if bi != 2 {
		goto aW
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if mP == 0 {
		goto aW
	}
	goto eK
eL:
	iz = iy
	goto eM
J:
	e7 = e6
	goto aV
aS:
	if ah <= 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	e3 = Fn1061(m, ah)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		goto aX
	}
	if eZ < 0 {
		goto aY
	}
	if cG < a4 {
		goto eU
	}
	e4 = a4
eV:
	if e4 < ah {
		goto eW
	}
	e5 = ah
eX:
	if e5 == 0 {
		goto aY
	}
	mU = *(*int32)(unsafe.Add(a, uint32(q)))
	base.MemoryCopy(m, e3, mU, e5)
aY:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if mV == 0 {
		goto aZ
	}
	iE = *(*int32)(unsafe.Add(a, uint32(q)))
	if iE == 25542640 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn1062(m, iE)
	a = m.M
	b = m.StepsLeft
aZ:
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(iF)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(q))) = e3
	e7 = iF
	goto aV
eO:
	e1 = cG
	goto eP
eQ:
	e2 = e1
	goto eR
aX:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	e6 = 0
	goto J
eU:
	e4 = cG
	goto eV
eW:
	e5 = e4
	goto eX
eS:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = iG + 1
	mW = *(*int32)(unsafe.Add(a, uint32(c)+224))
	mX = 95
	*(*uint8)(unsafe.Add(a, uint32(iG+mW))) = uint8(mX)
	mY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m0 = 0
	*(*uint8)(unsafe.Add(a, uint32(mY+mZ))) = uint8(m0)
	goto eT
eY:
	m7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	if m7^1465870458|(m8^21845) == 0 {
		goto eZ
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	na = int32(*(*uint16)(unsafe.Add(a, uint32(ak+4))))
	if m9^1499424890|(na^17749) != 0 {
		aa = k
		al = i
		goto j
	}
	S = 25806904
	T = ak
	goto a
cZ:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	nR = *(*int64)(unsafe.Add(a, uint32(e8)))
	nS = int64(*(*uint16)(unsafe.Add(a, uint32(e8+8))))
	if base.B2i32(nR^5647318534483568762|(nS^20033) == 0) == 0 {
		aa = k
		al = i
		goto j
	}
	S = 25806888
	T = e8
	goto a
cX:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+224))
	m5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	iM = ak + 4
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	if m5^1197435002|(m6^20033) != 0 {
		goto eY
	}
	S = 25806880
	T = ak
	goto a
cY:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+224))
	nL = *(*int64)(unsafe.Add(a, uint32(aj)))
	iL = aj + 8
	nM = int64(*(*uint8)(unsafe.Add(a, uint32(iL))))
	if nL^6435456157566855290|(nM^85) == 0 {
		goto e0
	}
	nN = *(*int64)(unsafe.Add(a, uint32(aj)))
	nO = int64(*(*uint8)(unsafe.Add(a, uint32(iL))))
	if nN^5425501955191433338|(nO^65) == 0 {
		goto e1
	}
	nP = *(*int64)(unsafe.Add(a, uint32(aj)))
	nQ = int64(*(*uint8)(unsafe.Add(a, uint32(aj+8))))
	if base.B2i32(nP^5638868852350609530|(nQ^71) == 0) == 0 {
		aa = k
		al = i
		goto j
	}
	S = 25806872
	T = aj
	goto a
c0:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+224))
	nF = *(*int64)(unsafe.Add(a, uint32(ai)))
	iK = ai + 3
	nG = *(*int64)(unsafe.Add(a, uint32(iK)))
	if nF^5354582454473880161|(nG^5638861095369989983) == 0 {
		goto e2
	}
	nH = *(*int64)(unsafe.Add(a, uint32(ai)))
	nI = *(*int64)(unsafe.Add(a, uint32(iK)))
	if nH^6216465301381282152|(nI^4705211947527848287) == 0 {
		goto e3
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(ai)))
	nK = *(*int64)(unsafe.Add(a, uint32(ai+3)))
	if base.B2i32(nJ^6216465301381282152|(nK^4702968943807185247) == 0) == 0 {
		aa = k
		al = i
		goto j
	}
	S = 25806848
	T = ai
	goto a
e2:
	S = 25806832
	T = ai
	goto a
e3:
	S = 25806840
	T = ai
	goto a
e0:
	S = 25806856
	T = aj
	goto a
e1:
	S = 25806864
	T = aj
	goto a
eZ:
	S = 25806896
	T = ak
	goto a
ef:
	m.StepsLeft = b - 1
	nb = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	bp = nb
	goto eg
eh:
	iO = base.B2i32(-1 <= bp)
	goto ei
ej:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
ek:
	m.StepsLeft = b - 1
	nd = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	V = nd
	goto el
em:
	ne = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if !(ne-bq <= V) {
		iQ = V + bq
		*(*int32)(unsafe.Add(a, uint32(A)+52)) = iQ
		nf = 0
		*(*uint8)(unsafe.Add(a, uint32(iQ+fb))) = uint8(nf)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto h
aN:
	iS = 0
	m.StepsLeft = b - 1
	nm = Fn8438(m, A, V+bq+1, iS, l3)
	a = m.M
	b = m.StepsLeft
	if nm == iS {
		goto h
	}
	if V != 0 {
		goto e4
	}
e5:
	np = *(*int32)(unsafe.Add(a, uint32(A)+52))
	iT = np + V
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = iT
	nq = *(*int32)(unsafe.Add(a, uint32(A)))
	nr = 0
	*(*uint8)(unsafe.Add(a, uint32(nq+iT))) = uint8(nr)
	goto h
e4:
	nn = *(*int32)(unsafe.Add(a, uint32(A)))
	no = *(*int32)(unsafe.Add(a, uint32(A)+52))
	base.MemoryCopy(m, nn+no, Z, V)
	goto e5
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, dK, c, dL, bg, dM, dN, dO, ae, dP, dQ, dR, A, bh, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, B, d2, d3, d4, d5, r, s, t int32
	var aA, d, f, bi, L, d6, aB, bj, bk, aC, d7, g, bl, d8, bm, bn int32
	var af, C, bo, bp, u, d9, ea, aD, eb, ec, ed, ee, bq, ef, br, eg int32
	var N, eh, aE, aF, aG, aH, ei, ej, bs, ek, aI, bt, el, bu, em, bv int32
	var en, eo, bw, bx, by, bz, bA, ep, O, ag, aJ, aK, h, bB, bC, bD int32
	var eq, bE, bF, bG, P, bH, aL, bI, v, er, es, aM, et, eu, ev, ew int32
	var bJ, ex, bK, ey, Q, ez, bL, aN, aO, aP, aQ, eA, eB, bM, eC, aR int32
	var bN, eD, bO, eE, bP, eF, eG, bQ, bR, bS, bT, bU, eH, R, aS, bV int32
	var bW, n, bX, aT, eI, bY, eJ, ah, ai, bZ, b0, w, eK, eL, aU, eM int32
	var eN, eO, eP, b1, eQ, b2, eR, S, eS, b3, aV, aW, aX, aY, eT, eU int32
	var b4, eV, aZ, b5, eW, b6, eX, b7, eY, eZ, b8, b9, ca, cb, cc, cd int32
	var ce, e0, e1, e2, cf, e3, e4, e5, cg, ch, e6, e7, e8, ci, cj, e9 int32
	var fa, fb, ck, aj, i, ak, T, x, al, D, cl, am, fc, fd, cm, cn int32
	var co, fe, ff, fg, cp, cq, fh, fi, fj, an, ao, ap, fk, fl, cr, cs int32
	var ct, fm, cu, fn, fo, fp, aq, a0, cv, fq, fr, E, y, a1, F, a2 int32
	var a3, ar, fs, ft, U, cw, cx, cy, fu, fv, fw, cz, cA, fx, as, fy int32
	var fz, fA, cB, cC, fB, cD, fC, fD, at, j, cE, au, G, k, fE, cF int32
	var fF, V, fG, l, fH, a4, fI, fJ, fK, fL, cG, fM, cH, fN, av, fO int32
	var aw, ax, fP, fQ, cI, fR, fS, fT, cJ, fU, fV, fW, cK, fX, fY, fZ int32
	var cL, f0, cM, a5, W, H, cN, cO, cP, f1, f2, f3, f4, f5, f6, a6 int32
	var cQ, cR, f7, f8, X, cS, f9, ga, gb, cT, a7, gc, gd, ge, gf, o int32
	var cU, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, cV, gu int32
	var gv, gw, cW, gx, cX, cY, gy, gz, gA, gB, Y, Z, I, cZ, c0, c1 int32
	var gC, gD, gE, gF, gG, gH, a8, c2, c3, gI, gJ, aa, c4, gK, gL, gM int32
	var c5, a9, gN, gO, gP, gQ, p, c6, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, c7, g4, g5, g6, c8, g7, c9, da, g8, g9, ha int32
	var hb, ab, ac, J, db, dc, dd, hc, hd, he, hf, hg, hh, ba, de, df int32
	var hi, hj, ad, dg, hk, hl, hm, dh, bb, hn, ho, hp, hq, q, di, hr int32
	var dj, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, dk, hE, hF int32
	var hG, dl, dm, dn, hH, do, hI, hJ, hK, hL, dp, dq, dr, hM, hN, K int32
	var ds, hO, dt, du, ay, bc, dv, hP, dw, hQ, dx, hR, dy, dz, bd, dA int32
	var z, hS, hT, hU, hV, dB, dC, az, be, dD, hW, dE, hX, dF, hY, dG int32
	var dH, bf, hZ, h0, dI, dJ int32
	_ = fE
	e = 0
	dK = m.G0
	c = dK - 160
	m.G0 = c
	dL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < dL {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if base.B2i32(3 < uint32(bg))|base.B2i32(bg == 1) != 0 {
		r = e
		s = e
		t = e
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	m.StepsLeft = b - 1
	dO = Fn9738(m, dM, dN)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		r = e
		s = e
		t = e
		goto a
	}
	ae = 1
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	m.StepsLeft = b - 1
	dR = Fn9738(m, dP, dQ)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		r = e
		s = e
		t = ae
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	bh = 1
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	switch dS {
	case 0:
		goto M
	default:
		B = bh
	case 2:
		goto N
	}
d:
	if B == 0 {
		r = e
		s = B
		t = ae
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if d2 != 3 {
		r = e
		s = B
		t = ae
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	m.StepsLeft = b - 1
	d5 = Fn9738(m, d3, d4)
	a = m.M
	b = m.StepsLeft
	r = d5
	s = 1
	t = ae
a:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aA
	d = l1 + 4
	f = l0 + 948
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	L = base.I32_extend16_s(bi)
	if bi&17 != 0 {
		aB = aA
		goto i
	}
	if L&2 != 0 {
		aB = l0 + 958
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = d6
i:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = L >> 5
	if L < 0 {
		goto O
	}
	aC = bk
P:
	if aC != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	ce = 0
S:
	e0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < e0 {
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if r == 0 {
		goto T
	}
	cg = e
U:
	if s == 0 {
		goto V
	}
	ci = e
W:
	if t == 0 {
		goto X
	}
	ck = e
Y:
	aj = ce - (e1 + e2)
	i = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cg|ci|ck == 0 {
		at = i
		j = aj
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = l1 + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if x != 0 {
		goto Z
	}
	al = T
aa:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cl = 1
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al+D<<(uint(cl)%32)+i<<(uint(cl)%32)))))
	if uint32(am) <= 255 {
		goto ab
	}
	if uint32((am-8234)&65535) < 65508 {
		goto j
	}
	if 23 < uint32((am-8208)&65535) {
		E = i
		y = aj
		a1 = x
		F = D
		a2 = al
		goto k
	}
j:
	fd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fd {
		aq = x
		a0 = ak
		goto l
	}
	cm = 0
	if i|base.B2i32(D <= cm) == cm {
		goto ac
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if i != ff {
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x != 0 {
		goto ad
	}
	cp = 40
ae:
	cq = i + D
	if cp-cq <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = i + 1
	an = x
	ao = cq
	ap = ak
n:
	fk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fk {
		aq = an
		a0 = ap
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cr = 1
	cs = an & cr
	if cs != 0 {
		goto af
	}
	ct = T
ag:
	fm = 32
	*(*uint16)(unsafe.Add(a, uint32(ao<<(uint(cr)%32)+ct))) = uint16(fm)
	if cs != 0 {
		goto ah
	}
	cu = l1 + 88
ai:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(cu+ao))) = uint8(fn)
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = fo
	a0 = fp
l:
	if aq&1 != 0 {
		goto aj
	}
	cv = T
ak:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+144))
	E = fr
	y = aj + 1
	a1 = aq
	F = fq
	a2 = cv
k:
	a3 = 1
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(a2+F<<(uint(a3)%32)+E<<(uint(a3)%32)+y<<(uint(a3)%32)-2))))
	if uint32(ar) <= 255 {
		goto al
	}
	if uint32((ar-8234)&65535) < 65508 {
		goto o
	}
	if 23 < uint32((ar-8208)&65535) {
		at = E
		j = y
		goto e
	}
o:
	ft = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ft {
		goto p
	}
	U = E + y
	cw = 0
	if U|base.B2i32(F <= cw) == cw {
		goto am
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if U != fv {
		goto q
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a1&1 != 0 {
		goto an
	}
	cz = 40
ao:
	cA = U + F
	if cz-cA <= 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = U + 1
	as = cA
r:
	fy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fy {
		goto p
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cB != 0 {
		goto ap
	}
	cC = T
aq:
	fB = 32
	*(*uint16)(unsafe.Add(a, uint32(as<<1+cC))) = uint16(fB)
	if cB != 0 {
		goto ar
	}
	cD = l1 + 88
as:
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(cD+as))) = uint8(fC)
p:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+144))
	at = fD
	j = y + 1
e:
	cE = 4
	m.StepsLeft = b - 1
	au = Fn9554(m, l2+cE, l1+288, d, at, l4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = 20
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	k = c + 8
	m.StepsLeft = b - 1
	fE = Fn9554(m, l3+cE, l1+352, k, G, l4)
	a = m.M
	b = m.StepsLeft
	cF = j + au
	fF = *(*int32)(unsafe.Add(a, uint32(c)+144))
	V = cF + fF
	fG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G < fG {
		a5 = G
		goto s
	}
	if d == k {
		goto at
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if l == 0 {
		a5 = G
		goto s
	}
	if V != 0 {
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)+124))
	a4 = fH - l
	if a4 < 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = a4
	fI = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = fI + l
	av = a4
u:
	if l <= 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fO {
		goto v
	}
	aw = 0
	ax = G
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fQ != 0 {
		goto av
	}
	cI = l1 + 8
aw:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+124))
	fS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if fT != 0 {
		goto ax
	}
	cJ = c + 12
ay:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fR<<1+cJ+ax))))
	*(*uint16)(unsafe.Add(a, uint32(cI+av<<1+ax))) = uint16(fU)
	fV = *(*int32)(unsafe.Add(a, uint32(d)+84))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fW != 0 {
		goto az
	}
	cK = l1 + 88
aA:
	fX = *(*int32)(unsafe.Add(a, uint32(k)+124))
	fY = *(*int32)(unsafe.Add(a, uint32(k)+84))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if fZ != 0 {
		goto aB
	}
	cL = c + 92
aC:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fX+cL+aw))))
	*(*uint8)(unsafe.Add(a, uint32(cK+av+aw))) = uint8(f0)
	cM = aw + 1
	if l != cM {
		aw = cM
		ax = ax + 2
		goto au
	}
v:
	a5 = l
s:
	W = a5
aD:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	if r != 0 {
		goto aE
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+144))
	gu = *(*int32)(unsafe.Add(a, uint32(H)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	m.StepsLeft = b - 1
	gw = m.T0[gv].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H, d, cV, cV+au, l4)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+144))
	cX = gw + au
	cY = gx + (cX + j)
	gy = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gz = *(*int32)(unsafe.Add(a, uint32(cW)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	m.StepsLeft = b - 1
	gB = m.T0[gA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, cW, d, cY, cY+(gy+W), l4)
	a = m.M
	b = m.StepsLeft
	Y = gB + W
	Z = cX
aF:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if s != 0 {
		goto aG
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	g4 = *(*int32)(unsafe.Add(a, uint32(I)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	m.StepsLeft = b - 1
	g6 = m.T0[g5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, d, c7, c7+Z, l4)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	c9 = g6 + Z
	da = g7 + (c9 + j)
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	g9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	m.StepsLeft = b - 1
	hb = m.T0[ha].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c8, d, da, da+(g8+Y), l4)
	a = m.M
	b = m.StepsLeft
	ab = hb + Y
	ac = c9
aH:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if t != 0 {
		goto aI
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+144))
	hE = *(*int32)(unsafe.Add(a, uint32(J)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+8))
	m.StepsLeft = b - 1
	hG = m.T0[hF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, J, d, dk, dk+ac, l4)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dm = hG + ac
	dn = dm + j
	hH = *(*int32)(unsafe.Add(a, uint32(c)+144))
	do = dn + hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+140))
	hJ = *(*int32)(unsafe.Add(a, uint32(dl)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+8))
	m.StepsLeft = b - 1
	hL = m.T0[hK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, dl, d, do, do+(hI+ab), l4)
	a = m.M
	b = m.StepsLeft
	dp = dn
	dq = hL + ab
	dr = dm
aJ:
	hM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hM {
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	if K != ds {
		goto aK
	}
	if K <= 0 {
		goto w
	}
	dt = K << 5
	if dt == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	du = Fn1061(m, dt)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto w
	}
	ay = du
aM:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	dv = K << 4
	if dv != 0 {
		goto aN
	}
aO:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+148)))
	dw = 0
	if base.B2i32(hP == dw)|base.B2i32(bc == 25542640) == dw {
		goto aP
	}
	dx = K
aQ:
	hR = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+148)) = uint8(hR)
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = K << 1
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ay
	dy = ay
	dz = dx
aR:
	bd = dy + dz<<4
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = hN
	*(*int64)(unsafe.Add(a, uint32(bd))) = 4098
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	z = dA + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = z
	hS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hS {
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c)+144))
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if z != hU {
		goto aS
	}
	if dA < 0 {
		goto x
	}
	dB = z << 5
	if dB == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	dC = Fn1061(m, dB)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto x
	}
	az = dC
aU:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	dD = z << 4
	if dD != 0 {
		goto aV
	}
aW:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+148)))
	dE = 0
	if base.B2i32(hW == dE)|base.B2i32(be == 25542640) == dE {
		goto aX
	}
	dF = z
aY:
	hY = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+148)) = uint8(hY)
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = z << 1
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = az
	dG = az
	dH = dF
aZ:
	bf = dG + dH<<4
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = dp + hT
	*(*int64)(unsafe.Add(a, uint32(bf))) = 4294971394
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = hZ + 1
c:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h0 != 1 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dI != 25542640 {
		goto a0
	}
a1:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if dJ == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
M:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+16))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	B = base.B2i32(1 < d1)
	goto d
N:
	dT = *(*int32)(unsafe.Add(a, uint32(A)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+24))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, A, 39)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		B = bh
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+24))
	m.StepsLeft = b - 1
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, A, 40)
	a = m.M
	b = m.StepsLeft
	B = dY
	goto d
a2:
	g = l0 + 952
	if aC != 1 {
		goto a3
	}
	af = 65535
a4:
	C = 0
	bo = 2
	bp = af - 254
	u = bp - bo
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C < d9 {
		N = u
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aD = ea - u
	if aD < 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aD
	eb = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = eb + u
	N = aD
f:
	if u <= 0 {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eh {
		goto y
	}
	aE = 4
	aF = bo
	aG = N << 1
	aH = N
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ej != 0 {
		goto a7
	}
	bs = l1 + 8
a8:
	ek = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if aI < 0 {
		goto a9
	}
	bt = aI >> 5
ba:
	if uint32(aF) < uint32(bt) {
		goto bb
	}
	bv = 65535
bc:
	*(*uint16)(unsafe.Add(a, uint32(bs+aG))) = uint16(bv)
	en = *(*int32)(unsafe.Add(a, uint32(d)+84))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eo != 0 {
		goto bd
	}
	bw = l1 + 88
be:
	*(*uint8)(unsafe.Add(a, uint32(bw+aH))) = uint8(C)
	bx = 2
	by = 1
	bz = aF + by
	if bp != bz {
		aE = aE + bx
		aF = bz
		aG = aG + bx
		aH = aH + by
		goto a6
	}
y:
	bA = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = af - 253
	ag = bA
	aJ = ep
	aK = bA >> 5
	h = af - 256
bf:
	if ag < 0 {
		goto bg
	}
	bB = aK
bh:
	if uint32(bB) <= uint32(O) {
		goto bi
	}
	bC = 1
	bD = O + bC
	eq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ag&2 != 0 {
		goto bj
	}
	bE = eq
bk:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(bC)%32)+bE))))
	if uint32(bF) < 256 {
		R = bD
		aS = ag
		bV = aJ
		bW = aK
		n = h
		goto bl
	}
	bG = bF
	P = bD
bm:
	bH = bG - 256
	aL = bH + P
	bI = 0
	v = aL - P
	er = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bI < er {
		Q = v
		goto g
	}
	if h != 0 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aM = es - v
	if aM < 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aM
	et = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = et + v
	Q = aM
g:
	if v <= 0 {
		goto A
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ez {
		goto A
	}
	bL = 1
	aN = P << (uint(bL) % 32)
	aO = P
	aP = Q << (uint(bL) % 32)
	aQ = Q
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eB != 0 {
		goto bo
	}
	bM = l1 + 8
bp:
	eC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if aR < 0 {
		goto bq
	}
	bN = aR >> 5
br:
	if uint32(aO) < uint32(bN) {
		goto bs
	}
	bP = 65535
bt:
	*(*uint16)(unsafe.Add(a, uint32(bM+aP))) = uint16(bP)
	eF = *(*int32)(unsafe.Add(a, uint32(d)+84))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eG != 0 {
		goto bu
	}
	bQ = l1 + 88
bv:
	*(*uint8)(unsafe.Add(a, uint32(bQ+aQ))) = uint8(bI)
	bR = 2
	bS = 1
	bT = aO + bS
	if aL != bT {
		aN = aN + bR
		aO = bT
		aP = aP + bR
		aQ = aQ + bS
		goto bn
	}
A:
	bU = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = aL + 1
	aS = bU
	bV = eH
	bW = bU >> 5
	n = bH + h
bl:
	bX = 0
	if aS < bX {
		goto bw
	}
	aT = bW
bx:
	if aT != R {
		goto by
	}
	cc = bX
	cd = n
bz:
	*(*int32)(unsafe.Add(a, uint32(c+144))) = h
	*(*int32)(unsafe.Add(a, uint32(c+140))) = cc
	ce = cd
	goto S
O:
	aC = bj
	goto P
Q:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if d7 == 2 {
		goto a2
	}
	goto R
a3:
	bl = 2
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if L&bl != 0 {
		goto bA
	}
	bm = d8
bB:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+2)))
	if uint32(bn) < 256 {
		O = bl
		ag = L
		aJ = bj
		aK = bk
		h = 0
		goto bf
	}
	af = bn
	goto a4
bA:
	bm = l0 + 958
	goto bB
a5:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if C != ec {
		goto bC
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ee != 0 {
		goto bD
	}
	bq = 40
bE:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+124))
	br = ef + C
	if !(bq-br < u) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = C + u
		N = br
		goto f
	}
bC:
	m.StepsLeft = b - 1
	eg = Fn9499(m, d, C, u, l4)
	a = m.M
	b = m.StepsLeft
	N = eg
	goto f
bD:
	bq = ed
	goto bE
a7:
	bs = ei
	goto a8
a9:
	bt = ek
	goto ba
bb:
	el = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aI&2 != 0 {
		goto bF
	}
	bu = el
bG:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(bu+aE))))
	bv = em
	goto bc
bF:
	bu = l0 + 958
	goto bG
bd:
	bw = en
	goto be
bg:
	bB = aJ
	goto bh
bi:
	bG = 65535
	P = O + 1
	goto bm
bj:
	bE = l0 + 958
	goto bk
z:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if h != eu {
		goto bH
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ew != 0 {
		goto bI
	}
	bJ = 40
bJ:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+124))
	bK = ex + h
	if !(bJ-bK < v) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = h + v
		Q = bK
		goto g
	}
bH:
	m.StepsLeft = b - 1
	ey = Fn9499(m, d, h, v, l4)
	a = m.M
	b = m.StepsLeft
	Q = ey
	goto g
bI:
	bJ = ev
	goto bJ
bo:
	bM = eA
	goto bp
bq:
	bN = eC
	goto br
bs:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aR&2 != 0 {
		goto bK
	}
	bO = eD
bL:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(bO+aN))))
	bP = eE
	goto bt
bK:
	bO = l0 + 958
	goto bL
bu:
	bQ = eF
	goto bv
bw:
	aT = bV
	goto bx
by:
	if uint32(R) < uint32(aT) {
		goto bM
	}
	ah = 65279
bN:
	ai = R + 1
	bZ = ai + ah
	b0 = 0
	w = bZ - ai
	eK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b0 < eK {
		S = w
		goto h
	}
	if n != 0 {
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aU = eL - w
	if aU < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aU
	eM = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = eM + w
	S = aU
h:
	if w <= 0 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eS {
		goto C
	}
	b3 = 1
	aV = ai << (uint(b3) % 32)
	aW = ai
	aX = S << (uint(b3) % 32)
	aY = S
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eU != 0 {
		goto bP
	}
	b4 = l1 + 8
bQ:
	eV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if aZ < 0 {
		goto bR
	}
	b5 = aZ >> 5
bS:
	if uint32(aW) < uint32(b5) {
		goto bT
	}
	b7 = 65535
bU:
	*(*uint16)(unsafe.Add(a, uint32(b4+aX))) = uint16(b7)
	eY = *(*int32)(unsafe.Add(a, uint32(d)+84))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eZ != 0 {
		goto bV
	}
	b8 = l1 + 88
bW:
	*(*uint8)(unsafe.Add(a, uint32(b8+aY))) = uint8(b0)
	b9 = 2
	ca = 1
	cb = aW + ca
	if bZ != cb {
		aV = aV + b9
		aW = cb
		aX = aX + b9
		aY = aY + ca
		goto bO
	}
C:
	cc = ah
	cd = ah + n
	goto bz
bM:
	eI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aS&2 != 0 {
		goto bX
	}
	bY = eI
bY:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1+bY))))
	ah = eJ - 256
	goto bN
bX:
	bY = l0 + 958
	goto bY
B:
	eN = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if n != eN {
		goto bZ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eP != 0 {
		goto b0
	}
	b1 = 40
b1:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+124))
	b2 = eQ + n
	if !(b1-b2 < w) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = n + w
		S = b2
		goto h
	}
bZ:
	m.StepsLeft = b - 1
	eR = Fn9499(m, d, n, w, l4)
	a = m.M
	b = m.StepsLeft
	S = eR
	goto h
b0:
	b1 = eO
	goto b1
bP:
	b4 = eT
	goto bQ
bR:
	b5 = eV
	goto bS
bT:
	eW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aZ&2 != 0 {
		goto b2
	}
	b6 = eW
b3:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(b6+aV))))
	b7 = eX
	goto bU
b2:
	b6 = l0 + 958
	goto b3
bV:
	b8 = eY
	goto bW
T:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	e3 = *(*int32)(unsafe.Add(a, uint32(cf)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+16))
	m.StepsLeft = b - 1
	e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, cf)
	a = m.M
	b = m.StepsLeft
	cg = base.B2i32(0 < e5)
	goto U
V:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	e6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+16))
	m.StepsLeft = b - 1
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, ch)
	a = m.M
	b = m.StepsLeft
	ci = base.B2i32(0 < e8)
	goto W
X:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	e9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	m.StepsLeft = b - 1
	fb = m.T0[fa].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = base.B2i32(0 < fb)
	goto Y
Z:
	al = ak
	goto aa
ab:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[41]))))
	if fc&4 == 0 {
		goto j
	}
	E = i
	y = aj
	a1 = x
	F = D
	a2 = al
	goto k
ac:
	cn = 1
	co = D - cn
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = co
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = fe + cn
	an = x
	ao = co
	ap = ak
	goto n
m:
	m.StepsLeft = b - 1
	fh = Fn9499(m, d, i, 1, l4)
	a = m.M
	b = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fj = *(*int32)(unsafe.Add(a, uint32(T)))
	an = fi
	ao = fh
	ap = fj
	goto n
ad:
	cp = fg
	goto ae
af:
	ct = ap
	goto ag
ah:
	cu = fl
	goto ai
aj:
	cv = a0
	goto ak
al:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[41]))))
	if fs&4 == 0 {
		goto o
	}
	at = E
	j = y
	goto e
am:
	cx = 1
	cy = F - cx
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = cy
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = fu + cx
	as = cy
	goto r
q:
	m.StepsLeft = b - 1
	fx = Fn9499(m, d, U, 1, l4)
	a = m.M
	b = m.StepsLeft
	as = fx
	goto r
an:
	cz = fw
	goto ao
ap:
	cC = fA
	goto aq
ar:
	cD = fz
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	W = 0
	goto aD
t:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if V != fJ {
		goto b4
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fL != 0 {
		goto b5
	}
	cG = 40
b6:
	fM = *(*int32)(unsafe.Add(a, uint32(d)+124))
	cH = fM + V
	if !(cG-cH < l) {
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = V + l
		av = cH
		goto u
	}
b4:
	m.StepsLeft = b - 1
	fN = Fn9499(m, d, V, l, l4)
	a = m.M
	b = m.StepsLeft
	av = fN
	goto u
b5:
	cG = fK
	goto b6
av:
	cI = fP
	goto aw
ax:
	cJ = fS
	goto ay
az:
	cK = fV
	goto aA
aB:
	cL = fY
	goto aC
aE:
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cO
	cP = c + 148
	f1 = *(*int32)(unsafe.Add(a, uint32(H)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+28))
	m.StepsLeft = b - 1
	m.T0[f2].(func(*base.Module, int32, int32))(m, H, cP)
	a = m.M
	b = m.StepsLeft
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if f3 == cO {
		o = H
		goto D
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	f5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+28))
	m.StepsLeft = b - 1
	m.T0[f6].(func(*base.Module, int32, int32))(m, cN, cP)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if a6 == 0 {
		o = H
		goto D
	}
	cQ = 5
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+1528))
	if cR <= 0 {
		a7 = cQ
		goto E
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+1480))
	X = f8
	cS = cR
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if f9 != f4 {
		goto F
	}
	ga = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if ga != f7 {
		goto F
	}
	gb = *(*int32)(unsafe.Add(a, uint32(X+8)))
	a7 = gb
E:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+152))
	gd = *(*int32)(unsafe.Add(a, uint32(a6)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	m.StepsLeft = b - 1
	gf = m.T0[ge].(func(*base.Module, int32, int32, int32) int32)(m, a6, gc, a7)
	a = m.M
	b = m.StepsLeft
	o = gf
D:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+144))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gh = *(*int32)(unsafe.Add(a, uint32(o)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	m.StepsLeft = b - 1
	gj = m.T0[gi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, d, cU, gg+(cU+(W+cF)), l4)
	a = m.M
	b = m.StepsLeft
	gk = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = gj + gk
	gl = *(*int32)(unsafe.Add(a, uint32(o)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	m.StepsLeft = b - 1
	gn = m.T0[gm].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	gp = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = gn + gp
	gq = *(*int32)(unsafe.Add(a, uint32(o)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	m.StepsLeft = b - 1
	gs = m.T0[gr].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	gt = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = gt - gs
	Y = W
	Z = au
	goto aF
b8:
	a7 = cQ
	goto E
F:
	cT = cS - 1
	if cT != 0 {
		X = X + 12
		cS = cT
		goto b7
	}
	goto b8
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c0
	c1 = c + 148
	gC = *(*int32)(unsafe.Add(a, uint32(I)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+28))
	m.StepsLeft = b - 1
	m.T0[gD].(func(*base.Module, int32, int32))(m, I, c1)
	a = m.M
	b = m.StepsLeft
	gE = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if gE == c0 {
		p = I
		goto G
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+156))
	gG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+28))
	m.StepsLeft = b - 1
	m.T0[gH].(func(*base.Module, int32, int32))(m, cZ, c1)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if a8 == 0 {
		p = I
		goto G
	}
	c2 = 5
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+1528))
	if c3 <= 0 {
		a9 = c2
		goto H
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+156))
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+1480))
	aa = gJ
	c4 = c3
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gK != gF {
		goto I
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if gL != gI {
		goto I
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	a9 = gM
H:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+152))
	gO = *(*int32)(unsafe.Add(a, uint32(a8)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	m.StepsLeft = b - 1
	gQ = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, a8, gN, a9)
	a = m.M
	b = m.StepsLeft
	p = gQ
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gS = *(*int32)(unsafe.Add(a, uint32(p)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	m.StepsLeft = b - 1
	gU = m.T0[gT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, d, c6, gR+(c6+(Y+j+Z)), l4)
	a = m.M
	b = m.StepsLeft
	gV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = gU + gV
	gW = *(*int32)(unsafe.Add(a, uint32(p)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	m.StepsLeft = b - 1
	gY = m.T0[gX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = gY + gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(p)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	m.StepsLeft = b - 1
	g2 = m.T0[g1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g3 - g2
	ab = Y
	ac = Z
	goto aH
ca:
	a9 = c2
	goto H
I:
	c5 = c4 - 1
	if c5 != 0 {
		aa = aa + 12
		c4 = c5
		goto b9
	}
	goto ca
aI:
	db = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = dc
	dd = c + 148
	hc = *(*int32)(unsafe.Add(a, uint32(J)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+28))
	m.StepsLeft = b - 1
	m.T0[hd].(func(*base.Module, int32, int32))(m, J, dd)
	a = m.M
	b = m.StepsLeft
	he = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if he == dc {
		q = J
		goto J
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hg = *(*int32)(unsafe.Add(a, uint32(db)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+28))
	m.StepsLeft = b - 1
	m.T0[hh].(func(*base.Module, int32, int32))(m, db, dd)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if ba == 0 {
		q = J
		goto J
	}
	de = 5
	df = *(*int32)(unsafe.Add(a, uint32(l0)+1528))
	if df <= 0 {
		bb = de
		goto K
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+1480))
	ad = hj
	dg = df
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if hk != hf {
		goto L
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if hl != hi {
		goto L
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	bb = hm
K:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ho = *(*int32)(unsafe.Add(a, uint32(ba)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+8))
	m.StepsLeft = b - 1
	hq = m.T0[hp].(func(*base.Module, int32, int32, int32) int32)(m, ba, hn, bb)
	a = m.M
	b = m.StepsLeft
	q = hq
J:
	di = *(*int32)(unsafe.Add(a, uint32(c)+144))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dj = j + ac
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+8))
	m.StepsLeft = b - 1
	hu = m.T0[ht].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, d, di, hr+(di+(dj+ab)), l4)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hu + hv
	hw = *(*int32)(unsafe.Add(a, uint32(q)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+12))
	m.StepsLeft = b - 1
	hy = m.T0[hx].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	hz = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hy + hz
	hA = *(*int32)(unsafe.Add(a, uint32(q)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	m.StepsLeft = b - 1
	hC = m.T0[hB].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	hD = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hD - hC
	dp = dj
	dq = ab
	dr = ac
	goto aJ
cc:
	bb = de
	goto K
L:
	dh = dg - 1
	if dh != 0 {
		ad = ad + 12
		dg = dh
		goto cb
	}
	goto cc
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
aK:
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	dy = hO
	dz = ds
	goto aR
aL:
	ay = 25542640
	goto aM
aN:
	base.MemoryCopy(m, ay, bc, dv)
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	dx = hQ
	goto aQ
aS:
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	dG = hV
	dH = z
	goto aZ
aT:
	az = 25542640
	goto aU
aV:
	base.MemoryCopy(m, az, be, dD)
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	dF = hX
	goto aY
a0:
	m.StepsLeft = b - 1
	Fn1062(m, dI)
	a = m.M
	b = m.StepsLeft
	goto a1
}
func Fn10416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, dZ, c, d0, d1, d2, d3, d4, b5, Y, B, h, b6, P, b7, as int32
	var d5, d6, Z, d7, at, d8, d9, Q, d, b8, au, b9, ea, ca, eb, ec int32
	var cb, e, ed, k, av, ee, aw, ef, ax, cc, ay, az, cd, eg, ce, cf int32
	var cg, ch, ci, cj, ck, l, n, cl, eh, cm, ei, cn, ej, co, ek, aa int32
	var el, em, en, eo, cp, cq, cr, ep, eq, er, cs, es, ct, et, cu, eu int32
	var ev, ew, r, cv, aA, ex, R, S, ey, cw, aB, ez, eA, eB, cx, eC int32
	var aC, eD, eE, eF, eG, eH, T, eI, cy, aD, eJ, eK, eL, aE, eM, aF int32
	var eN, U, eO, cz, aG, eP, eQ, eR, cA, eS, aH, eT, y, ab, eU, cB int32
	var cC, aI, eV, eW, cD, cE, eX, cF, eY, eZ, aJ, cG, e0, cH, aK, cI int32
	var aL, aM, aN, ac, cJ, aO, aP, aQ, cK, aR, aS, aT, ad, cL, aU, aV int32
	var aW, cM, aX, aY, aZ, ae, cN, a0, a1, a2, cO, a3, a4, a5, af, cP int32
	var a6, a7, e1, e2, e3, e4, s, cQ, cR, a8, C, cS, ag, cT, e5, cU int32
	var cV, cW, f, u, v, cX, a9, e6, z, e7, e8, e9, fa, D, fb, fc int32
	var fd, E, fe, ff, fg, ba, cY, bb, bc, bd, ah, cZ, be, bf, bg, c0 int32
	var bh, bi, bj, ai, c1, bk, bl, bm, c2, bn, bo, bp, aj, c3, bq, br int32
	var bs, c4, bt, bu, bv, ak, c5, bw, bx, by, c6, bz, bA, bB, al, c7 int32
	var bC, bD, bE, c8, bF, bG, bH, am, c9, bI, bJ, bK, da, bL, bM, bN int32
	var an, db, bO, bP, j, fh, fi, dc, fj, dd, fk, de, df, fl, o, fm int32
	var fn, dg, fo, dh, fp, di, A, dj, dk, dl, dm, i, fq, bQ, fr, bR int32
	var dn, bS, fs, ft, fu, ao, fv, fw, fx, p, do, dp, F, G, dq, ap int32
	var dr, fy, ds, dt, du, g, w, x, dv, fz, bT, dw, bU, fA, dx, dy int32
	var dz, fB, fC, fD, H, fE, fF, fG, I, fH, fI, dA, bV, bW, fJ, dB int32
	var fK, dC, fL, dD, fM, dE, dF, fN, bX, bY, fO, fP, fQ, bZ, fR, fS int32
	var fT, J, fU, fV, K, fW, b0, fX, dG, dH, b1, dI, fY, dJ, dK, fZ int32
	var dL, dM, f0, dN, aq, dO, f1, V, ar, f2, dP, dQ, dR, b2, f3, dS int32
	var dT, f4, dU, dV, f5, dW, dX, dY, L, N, b3, W, b4, f6, f7, t int32
	var q, f8, f9, O int32
	_, _, _, _, _, _, _ = e9, fc, ff, fA, fF, fI, fV
	X = 0
	dZ = m.G0
	c = dZ - 176
	m.G0 = c
	d0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if X < d0 {
		O = c
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32, int32, int32))(m, c+140, l2, l4)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < d3 {
		O = c
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if d4 <= 0 {
		A = X
		goto s
	}
	b5 = l0 + 220
	Y = l0 + 376
	B = X
	h = X
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if b6 != 0 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	at = *(*int32)(unsafe.Add(a, uint32(d7+B<<2)))
	if 0 <= at {
		goto L
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Q = Z
	d = d9 + at&2147483647
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if b8 != 0 {
		goto M
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+B<<2)))
	cb = ec
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cb
	e = c + 76
	ed = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ed)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	if d != 0 {
		goto O
	}
j:
	m.StepsLeft = b - 1
	ev = Fn10417(m, l0, e, l2, l4)
	a = m.M
	b = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ew {
		o = h
		goto c
	}
	switch ev - 1 {
	case 0:
		goto P
	case 1:
		j = h
		goto a
	case 2:
		goto Q
	default:
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	eF = Fn8593(m, eE, Y)
	a = m.M
	b = m.StepsLeft
	if eF != 0 {
		j = h
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	eH = Fn8593(m, eG, Y)
	a = m.M
	b = m.StepsLeft
	if eH != 0 {
		j = h
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto R
	}
S:
	aE = 0
	eM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aE < eM {
		aF = aE
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aF = aE
t:
	m.StepsLeft = b - 1
	Fn8933(m, b5, aF, l4)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eN {
		o = h
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aH = 0
u:
	m.StepsLeft = b - 1
	Fn8933(m, b5, aH, l4)
	a = m.M
	b = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eT <= 0 {
		j = h
		goto a
	}
	o = h
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if fm&4 == 0 {
		t = c
		q = o
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dg = fn - 4
	fo = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = fo - 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	if dh != 0 {
		t = c
		q = o
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+92))
	di = fp - 4
	if di == 25542640 {
		t = c
		q = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	t = c
	q = o
b:
	if q == 0 {
		O = t
		goto e
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(q)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	m.StepsLeft = b - 1
	m.T0[f9].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	O = t
e:
	m.G0 = O + 176
	m.StepsLeft = b
	return
s:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if dj <= 0 {
		W = c
		goto k
	}
	dk = dj
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk <= 0 {
		W = c
		goto k
	}
	dl = 0
	dm = dl
	i = dl
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = i << 2
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+fr)))
	m.StepsLeft = b - 1
	dn = Fn8593(m, fq, bR)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		goto X
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	bX = Fn8593(m, fN, bR)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto Y
	}
	bY = i + 1
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bY < fO {
		goto Z
	}
	bZ = 0
aa:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	fS = Fn8593(m, fR, bZ)
	a = m.M
	b = m.StepsLeft
	if fS == 0 {
		goto ab
	}
ac:
	K = bY
ad:
	fW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fW {
		t = c
		q = A
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(K < 0)|base.B2i32(b0 <= K) != 0 {
		V = b0
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	dG = *(*int32)(unsafe.Add(a, uint32(fX+K<<2)))
	dH = b0 - 1
	if uint32(K) < uint32(dH) {
		goto ae
	}
	aq = dH
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aq
	if dG == 0 {
		V = aq
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if dO == 0 {
		V = aq
		goto l
	}
	m.StepsLeft = b - 1
	m.T0[dO].(func(*base.Module, int32))(m, dG)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	V = f1
l:
	ar = 1
	if V <= i {
		L = ar
		N = i
		goto f
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	dP = *(*int32)(unsafe.Add(a, uint32(f2+bQ)))
	dQ = V - 1
	if uint32(i) < uint32(dQ) {
		goto ag
	}
	dX = dQ
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = dX
	if dP == 0 {
		L = ar
		N = i
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if dY == 0 {
		L = ar
		N = i
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[dY].(func(*base.Module, int32))(m, dP)
	a = m.M
	b = m.StepsLeft
	L = ar
	N = i
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if N < b3 {
		dm = L
		i = N
		goto W
	}
	if L&255 == 0 {
		W = c
		goto k
	}
	if b3 != 0 {
		dk = b3
		goto V
	}
	W = c
k:
	if A == 0 {
		O = W
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if b4 != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = A
	O = W
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	o = 0
	goto c
K:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b6+B<<1))))
	if !(as < b7) {
		d6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
		Q = P
		d = d6 + as - b7
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = P
	d = d5 + as
	goto i
L:
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	Q = Z
	d = d8 + at
	goto i
M:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b8+B<<1))))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if b9 <= au {
		goto al
	}
	ca = au
am:
	cb = ca | 1610612736
	goto N
al:
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	ca = ea + (au - b9)
	goto am
O:
	m.StepsLeft = b - 1
	k = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	av = 0
	m.StepsLeft = b - 1
	ee = Fn8754(m, e, k, k, av, av, av)
	a = m.M
	b = m.StepsLeft
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ee != 0 {
		goto an
	}
	if aw&4 == 0 {
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cs = er - 4
	es = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = es - 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cu = et - 4
	if cu == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
m:
	eu = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eu)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto j
an:
	if 0 < k {
		goto ao
	}
	cr = aw
ap:
	ep = cr&31 | k<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ep)
	goto j
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	eq = cq | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eq)
	goto j
ao:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aw&2 != 0 {
		goto ar
	}
	ax = ef
as:
	cc = k & 7
	if cc == 0 {
		goto at
	}
	ay = d
	az = ax
	cd = cc
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(eg)
	ce = az + 2
	cf = 1
	cg = ay + cf
	ch = cd - cf
	if ch != 0 {
		ay = cg
		az = ce
		cd = ch
		goto au
	}
	ci = cg
	cj = ce
	ck = k & -8
av:
	if 8 <= uint32(k) {
		goto aw
	}
ax:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(k) {
		goto aq
	}
	cr = cq
	goto ap
ar:
	ax = c + 82
	goto as
at:
	ci = d
	cj = ax
	ck = k
	goto av
aw:
	l = ci
	n = cj
	cl = ck + 8
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(eh)
	cm = 2
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	*(*uint16)(unsafe.Add(a, uint32(n+cm))) = uint16(ei)
	cn = 4
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l+cm))))
	*(*uint16)(unsafe.Add(a, uint32(n+cn))) = uint16(ej)
	co = 6
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	*(*uint16)(unsafe.Add(a, uint32(n+co))) = uint16(ek)
	aa = 8
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l+cn))))
	*(*uint16)(unsafe.Add(a, uint32(n+aa))) = uint16(el)
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(em)
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l+co))))
	*(*uint16)(unsafe.Add(a, uint32(n+12))) = uint16(en)
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+14))) = uint16(eo)
	cp = cl - aa
	if aa < cp {
		l = l + aa
		n = n + 16
		cl = cp
		goto ay
	}
	goto ax
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if fh&4 == 0 {
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dc = fi - 4
	fj = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = fj - 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	if dd != 0 {
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+92))
	de = fk - 4
	if de == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
n:
	df = B + 1
	fl = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if fl <= df {
		A = j
		goto s
	}
	B = df
	h = j
	goto J
Q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if y == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ab == 0 {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if eU != 0 {
		goto az
	}
	if ab <= 0 {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aJ = eZ
	cG = ab
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if e == e0 {
		goto g
	}
	cH = cG - 1
	if cH != 0 {
		aJ = aJ + 4
		cG = cH
		goto aA
	}
o:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if base.B2i32(aK == 0)|base.B2i32(aK != cI) != 0 {
		aO = aK
		aP = cI
		goto v
	}
	aL = d + 1
	aM = 25901889
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if ac == 0 {
		aO = ac
		aP = aN
		goto v
	}
	cJ = 1
	if ac == aN {
		aL = aL + cJ
		aM = aM + cJ
		goto aB
	}
	aO = ac
	aP = aN
v:
	if aO-aP != 0 {
		j = h
		goto a
	}
g:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if base.B2i32(aQ == 0)|base.B2i32(aQ != cK) != 0 {
		aU = aQ
		aV = cK
		goto w
	}
	aR = d + 1
	aS = 25901923
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ad == 0 {
		aU = ad
		aV = aT
		goto w
	}
	cL = 1
	if ad == aT {
		aR = aR + cL
		aS = aS + cL
		goto aC
	}
	aU = ad
	aV = aT
w:
	if aU-aV == 0 {
		goto x
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if base.B2i32(aW == 0)|base.B2i32(aW != cM) != 0 {
		a0 = aW
		a1 = cM
		goto y
	}
	aX = d + 1
	aY = 25901889
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if ae == 0 {
		a0 = ae
		a1 = aZ
		goto y
	}
	cN = 1
	if ae == aZ {
		aX = aX + cN
		aY = aY + cN
		goto aD
	}
	a0 = ae
	a1 = aZ
y:
	if a0-a1 == 0 {
		goto x
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if base.B2i32(a2 == 0)|base.B2i32(a2 != cO) != 0 {
		a6 = a2
		a7 = cO
		goto z
	}
	a3 = d + 1
	a4 = 25901905
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if af == 0 {
		a6 = af
		a7 = a5
		goto z
	}
	cP = 1
	if af == a5 {
		a3 = a3 + cP
		a4 = a4 + cP
		goto aE
	}
	a6 = af
	a7 = a5
z:
	if a6-a7 != 0 {
		goto aF
	}
x:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	e2 = Fn8593(m, e1, e)
	a = m.M
	b = m.StepsLeft
	if e2 != 0 {
		j = h
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+40))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32, int32, int32))(m, c+60, l2, l4)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cQ = s << 6
	if 67108863 < uint32(s) {
		goto aG
	}
	cR = cQ | 4
aH:
	m.StepsLeft = b - 1
	a8 = Fn1061(m, cR)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto aI
	}
	a9 = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a9 < e6 {
		z = a9
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	z = a9
h:
	e7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+52))
	m.StepsLeft = b - 1
	e9 = m.T0[e8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, z, s, l4)
	a = m.M
	b = m.StepsLeft
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	D = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = z
	m.StepsLeft = b - 1
	Fn8594(m, c+172, fa, c+48, c+44, 3, l4)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	E = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = s
	m.StepsLeft = b - 1
	Fn8594(m, c+172, fd, c+40, c+36, 1, l4)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if fg <= 0 {
		j = h
		goto a
	}
	o = h
	goto c
P:
	if h != 0 {
		R = h
		goto A
	}
	m.StepsLeft = b - 1
	r = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = 25857440
	m.StepsLeft = b - 1
	cv = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cv
	if cv != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b - 1
	Fn8930(m, r)
	a = m.M
	b = m.StepsLeft
	aA = 0
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aA < ex {
		o = aA
		goto c
	}
	R = aA
A:
	m.StepsLeft = b - 1
	S = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aC = 0
B:
	m.StepsLeft = b - 1
	Fn8933(m, R, aC, l4)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eD <= 0 {
		j = R
		goto a
	}
	o = R
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 8
	R = r
	goto A
aO:
	ey = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(S))) = 25837860
	cw = 0
	m.StepsLeft = b - 1
	aB = Fn8750(m, S, Y, cw)
	a = m.M
	b = m.StepsLeft
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if ez&1 == cw {
		aC = aB
		goto B
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aB)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	m.StepsLeft = b - 1
	m.T0[eB].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	cx = 0
	eC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cx < eC {
		aC = cx
		goto B
	}
	goto aP
R:
	eI = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(T))) = 25837860
	cy = 0
	m.StepsLeft = b - 1
	aD = Fn8750(m, T, Y, cy)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if eJ&1 == cy {
		aF = aD
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aD)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	m.StepsLeft = b - 1
	m.T0[eL].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	eO = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(U))) = 25837860
	cz = 0
	m.StepsLeft = b - 1
	aG = Fn8750(m, U, e, cz)
	a = m.M
	b = m.StepsLeft
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if eP&1 == cz {
		aH = aG
		goto u
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	m.StepsLeft = b - 1
	m.T0[eR].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	cA = 0
	eS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cA < eS {
		aH = cA
		goto u
	}
	goto U
az:
	if ab <= 0 {
		goto o
	}
	cB = 0
	cC = cB
	aI = cB
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(eW+aI)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cD
	cE = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cE
	m.StepsLeft = b - 1
	eX = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, c+56, c+52)
	a = m.M
	b = m.StepsLeft
	if eX != 0 {
		goto g
	}
	cF = cC + 1
	eY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cF < eY {
		cC = cF
		aI = aI + 4
		goto aQ
	}
	goto o
aF:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(ba == 0)|base.B2i32(ba != cY) != 0 {
		be = ba
		bf = cY
		goto C
	}
	bb = d + 1
	bc = 25901866
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if ah == 0 {
		be = ah
		bf = bd
		goto C
	}
	cZ = 1
	if ah == bd {
		bb = bb + cZ
		bc = bc + cZ
		goto aR
	}
	be = ah
	bf = bd
C:
	if be-bf == 0 {
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(bg == 0)|base.B2i32(bg != c0) != 0 {
		bk = bg
		bl = c0
		goto D
	}
	bh = d + 1
	bi = 25901944
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if ai == 0 {
		bk = ai
		bl = bj
		goto D
	}
	c1 = 1
	if ai == bj {
		bh = bh + c1
		bi = bi + c1
		goto aS
	}
	bk = ai
	bl = bj
D:
	if bk-bl == 0 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if base.B2i32(bm == 0)|base.B2i32(bm != c2) != 0 {
		bq = bm
		br = c2
		goto E
	}
	bn = d + 1
	bo = 25901871
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if aj == 0 {
		bq = aj
		br = bp
		goto E
	}
	c3 = 1
	if aj == bp {
		bn = bn + c3
		bo = bo + c3
		goto aT
	}
	bq = aj
	br = bp
E:
	if bq-br == 0 {
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if base.B2i32(bs == 0)|base.B2i32(bs != c4) != 0 {
		bw = bs
		bx = c4
		goto F
	}
	bt = d + 1
	bu = 25901935
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if ak == 0 {
		bw = ak
		bx = bv
		goto F
	}
	c5 = 1
	if ak == bv {
		bt = bt + c5
		bu = bu + c5
		goto aU
	}
	bw = ak
	bx = bv
F:
	if bw-bx == 0 {
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(by == 0)|base.B2i32(by != c6) != 0 {
		bC = by
		bD = c6
		goto G
	}
	bz = d + 1
	bA = 25901846
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if al == 0 {
		bC = al
		bD = bB
		goto G
	}
	c7 = 1
	if al == bB {
		bz = bz + c7
		bA = bA + c7
		goto aV
	}
	bC = al
	bD = bB
G:
	if bC-bD == 0 {
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if base.B2i32(bE == 0)|base.B2i32(bE != c8) != 0 {
		bI = bE
		bJ = c8
		goto H
	}
	bF = d + 1
	bG = 25901555
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if am == 0 {
		bI = am
		bJ = bH
		goto H
	}
	c9 = 1
	if am == bH {
		bF = bF + c9
		bG = bG + c9
		goto aW
	}
	bI = am
	bJ = bH
H:
	if bI-bJ == 0 {
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	da = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if base.B2i32(bK == 0)|base.B2i32(bK != da) != 0 {
		bO = bK
		bP = da
		goto I
	}
	bL = d + 1
	bM = 25901624
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if an == 0 {
		bO = an
		bP = bN
		goto I
	}
	db = 1
	if an == bN {
		bL = bL + db
		bM = bM + db
		goto aX
	}
	bO = an
	bP = bN
I:
	if bO-bP != 0 {
		j = h
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn10418(m, l0, e, l2, l4)
	a = m.M
	b = m.StepsLeft
	j = h
	goto a
aG:
	cR = -1
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(a8))) = s
	C = a8 + 4
	if s == 0 {
		z = C
		goto h
	}
	cS = s & 7
	if cS != 0 {
		goto aY
	}
	cW = C
aZ:
	if uint32((s-1)&67108863) < 7 {
		z = C
		goto h
	}
	f = cW
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 25837860
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(f+452))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+448))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+388))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+384))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+324))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+320))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+260))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+256))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+196))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+192))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+132))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+128))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+68))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+4))) = uint16(v)
	cX = f + 512
	if cX != C+cQ {
		f = cX
		goto a0
	}
	z = C
	goto h
aY:
	ag = C
	cT = cS
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 25837860
	e5 = 2
	*(*uint16)(unsafe.Add(a, uint32(ag+4))) = uint16(e5)
	cU = ag - -64
	cV = cT - 1
	if cV != 0 {
		ag = cU
		cT = cV
		goto a1
	}
	cW = cU
	goto aZ
aJ:
	fb = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(fb)
	*(*int32)(unsafe.Add(a, uint32(D))) = 25837860
	m.StepsLeft = b - 1
	fc = Fn8750(m, D, e, 0)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	fe = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(E))) = 25837860
	m.StepsLeft = b - 1
	ff = Fn8750(m, E, e, 0)
	a = m.M
	b = m.StepsLeft
	goto aM
Y:
	L = dm
	N = i + 2
	goto f
X:
	bS = i + 1
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bS < fs {
		goto a2
	}
	ao = 0
a3:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	fw = Fn8593(m, fv, ao)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		goto a4
	}
a5:
	K = bS
	goto ad
a2:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+bS<<2)))
	ao = fu
	goto a3
p:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	t = c
	q = A
	goto b
a6:
	dA = *(*int32)(unsafe.Add(a, uint32(F)))
	if dA == 0 {
		goto p
	}
	bV = dA << 6
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = bV + F
	*(*int32)(unsafe.Add(a, uint32(bW-60))) = 25837860
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bW-56))))
	if fJ&4 == 0 {
		goto q
	}
	dB = bW - 44
	fK = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = fK - 4
	fL = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = fL - 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	if dD != 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(dB)))
	dE = fM - 4
	if dE == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
q:
	dF = bV + -64
	if dF != 0 {
		bV = dF
		goto a7
	}
	goto p
a4:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	p = Fn8593(m, fx, bR)
	a = m.M
	b = m.StepsLeft
	do = p << 6
	if 67108863 < uint32(p) {
		goto a8
	}
	dp = do | 4
a9:
	m.StepsLeft = b - 1
	F = Fn1061(m, dp)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto ba
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fB {
		t = c
		q = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	t = c
	q = A
	goto b
r:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	H = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = G
	m.StepsLeft = b - 1
	Fn8594(m, c+76, fD, c+32, c+28, 3, l4)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	I = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = p
	m.StepsLeft = b - 1
	Fn8594(m, c+76, fG, c+24, c+20, 1, l4)
	a = m.M
	b = m.StepsLeft
	goto a5
bf:
	fC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fC {
		goto p
	}
	goto r
a8:
	dp = -1
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	G = F + 4
	if p == 0 {
		goto bf
	}
	dq = p & 7
	if dq != 0 {
		goto bg
	}
	du = G
bh:
	if 7 <= uint32((p-1)&67108863) {
		goto bi
	}
bj:
	fz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fz {
		goto a6
	}
	if p <= 0 {
		goto r
	}
	bT = G
	dw = p + 1
	bU = dn
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fA = Fn8750(m, bT, bU, 0)
	a = m.M
	b = m.StepsLeft
	dx = -64
	dy = 1
	dz = dw - dy
	if uint32(dy) < uint32(dz) {
		bT = bT - dx
		dw = dz
		bU = bU - dx
		goto bk
	}
	goto r
bg:
	ap = G
	dr = dq
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 25837860
	fy = 2
	*(*uint16)(unsafe.Add(a, uint32(ap+4))) = uint16(fy)
	ds = ap - -64
	dt = dr - 1
	if dt != 0 {
		ap = ds
		dr = dt
		goto bl
	}
	du = ds
	goto bh
bi:
	g = du
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 25837860
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(g+452))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(g+448))) = w
	*(*uint16)(unsafe.Add(a, uint32(g+388))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(g+384))) = w
	*(*uint16)(unsafe.Add(a, uint32(g+324))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(g+320))) = w
	*(*uint16)(unsafe.Add(a, uint32(g+260))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(g+256))) = w
	*(*uint16)(unsafe.Add(a, uint32(g+196))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(g+192))) = w
	*(*uint16)(unsafe.Add(a, uint32(g+132))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(g+128))) = w
	*(*uint16)(unsafe.Add(a, uint32(g+68))) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(g - -64))) = w
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(x)
	dv = g + 512
	if dv != G+do {
		g = dv
		goto bm
	}
	goto bj
bb:
	fE = 2
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(fE)
	*(*int32)(unsafe.Add(a, uint32(H))) = 25837860
	m.StepsLeft = b - 1
	fF = Fn8750(m, H, ao, 0)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	fH = 2
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(fH)
	*(*int32)(unsafe.Add(a, uint32(I))) = 25837860
	m.StepsLeft = b - 1
	fI = Fn8750(m, I, ao, 0)
	a = m.M
	b = m.StepsLeft
	goto be
Z:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP+bY<<2)))
	bZ = fQ
	goto aa
ab:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	J = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bX
	m.StepsLeft = b - 1
	Fn8594(m, c+76, fT, c+16, c+12, 3, l4)
	a = m.M
	b = m.StepsLeft
	goto ac
bn:
	fU = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(fU)
	*(*int32)(unsafe.Add(a, uint32(J))) = 25837860
	m.StepsLeft = b - 1
	fV = Fn8750(m, J, bZ, 0)
	a = m.M
	b = m.StepsLeft
	goto bo
ae:
	b1 = i<<2 + 4
	dI = K
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	dJ = fY + b1
	dK = 4
	fZ = *(*int32)(unsafe.Add(a, uint32(dJ+dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fZ
	dL = 1
	dM = dI + dL
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dN = f0 - dL
	if dM < dN {
		b1 = b1 + dK
		dI = dM
		goto bp
	}
	aq = dN
	goto af
ag:
	dR = i
	b2 = bQ
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	dS = f3 + b2
	dT = 4
	f4 = *(*int32)(unsafe.Add(a, uint32(dS+dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = f4
	dU = 1
	dV = dR + dU
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dW = f5 - dU
	if dV < dW {
		dR = dV
		b2 = b2 + dT
		goto bq
	}
	dX = dW
	goto ah
ai:
	f6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	m.StepsLeft = b - 1
	m.T0[f7].(func(*base.Module, int32))(m, b4)
	a = m.M
	b = m.StepsLeft
	goto aj
}
func Fn10583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, er, c, es, q, f, bt, et, r, eu, az, bu, bv, bw, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, n, K, eH, bx, eI, s int32
	var eJ, aA, by, bz, bA, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, k, bB, eW, T, eX, eY, aB, bC, aC, bD, eZ, bE, e0, e1, e2 int32
	var e3, e4, bF, e5, e6, e7, e8, e9, fa, p, bG, Z, fb, bH, aD, bI int32
	var aa, bJ, bK, fc, fd, bL, fe, bM, H, ff, t, fg, aE, bN, bO, bP int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, h, bQ, L, bR int32
	var ft, U, fu, fv, aF, bS, aG, bT, fw, bU, fx, fy, fz, fA, fB, bV int32
	var fC, fD, fE, fF, fG, fH, bW, ab, fI, bX, aH, bY, ac, bZ, b0, fJ int32
	var fK, fL, e, fM, g, fN, D, fO, aI, aJ, b1, b2, fP, u, fQ, aK int32
	var b3, b4, b5, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var b6, b7, f4, f5, aL, b8, b9, V, aM, f6, ca, aN, cb, cc, cd, f7 int32
	var v, f8, aO, ce, cf, cg, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, ch, gl, ci, cj, gm, gn, aP, ck, aQ, W, aR, cl, aS, cm int32
	var cn, co, gp, w, gq, aT, cp, cq, cr, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, cs, gD, ct, cu, gE, gF, aU, cv, aV, X, aW int32
	var gG, cw, aX, cx, cy, cz, gH, x, gI, aY, cA, cB, cC, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, cD, gV, cE, cF, gW, gX, aZ int32
	var cG, a0, P, a1, a2, gY, ad, gZ, g0, g1, g2, cH, cI, g3, y, g4 int32
	var a3, cJ, cK, cL, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, cM, cN, hi, hj, a4, cO, cP, a5, a6, cQ, hk, hl, hm, hn, cR int32
	var cS, cT, ho, z, hp, a7, cU, cV, cW, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, cX, hC, cY, cZ, a8, c0, c1, hD, A, hE, a9 int32
	var c2, c3, c4, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, c5 int32
	var c6, l, Q, hR, ae, hS, c7, c8, hT, hU, ba, c9, hV, R, da, hW int32
	var E, hX, bb, af, db, ag, Y, hY, dc, bc, ah, hZ, dd, de, df, ai int32
	var aj, ak, h0, dg, al, h1, dh, di, h2, dj, I, h3, B, h4, bd, dk int32
	var dl, dm, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, i, ii int32
	var C, ij, be, dn, do, dp, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, j, dq, iw, dr, ds, ix, iy, bf, iz, dt, bg, du, o, iA int32
	var iB, iC, d, iD, iE, iF, iG, bh, iH, iI, iJ, iK, iL, iM, iN, dv int32
	var iO, am, iP, iQ, J, dw, dx, dy, iR, dz, iS, iT, an, dA, dB, dC int32
	var dD, dE, dF, dG, iU, bi, iV, dH, N, dI, iW, dJ, iX, iY, ao, dK int32
	var dL, dM, dN, dO, dP, dQ, iZ, dR, O, dS, i0, i1, bj, i2, dT, i3 int32
	var i4, i5, dU, bk, ap, i6, i7, dV, i8, dW, i9, dX, dY, aq, ja, dZ int32
	var bl, d0, ar, d1, d2, jb, jc, jd, je, d3, jf, d4, jg, d5, jh, F int32
	var d6, as, ji, d7, bm, d8, at, d9, ea, jj, jk, jl, au, jm, S, eb int32
	var av, jn, ec, bn, ed, aw, ee, ef, jo, jp, jq, bo, jr, js, bp, eg int32
	var ax, jt, eh, bq, ei, ay, ej, ek, ju, jv, el int32
	var br, em, bs, en, eo, ep, jw, eq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e2, e3, fa, fz, fA, fH, fO, fY, f2, gg, gk, gy, gC, gQ, gU, hc
	_, _, _, _, _, _ = hg, hx, hB, hM, hQ, iP
	G = 0
	er = m.G0
	c = er - 112
	m.G0 = c
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	if es <= G {
		goto aj
	}
	el = G
ak:
	m.G0 = c + 112
	m.StepsLeft = b
	return el
aj:
	q = 0
	base.MemoryFill(m, c, q, int32(112))
	m.StepsLeft = b - 1
	f = Fn8848(m, q, q, 8575778, 2, l1)
	a = m.M
	b = m.StepsLeft
	bt = 8445920
	et = m.G0
	r = et - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bt
	if l1 == q {
		n = q
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eu {
		n = q
		goto e
	}
	if f == 0 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(az&-268435456 != 536870912)&base.B2i32(az&-536870912 != 1073741824) == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	n = q
e:
	m.G0 = r + 16
	m.StepsLeft = b - 1
	K = Fn10597(m, n, l0, l1)
	a = m.M
	b = m.StepsLeft
	if K != -1 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eH {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	p = n
an:
	if p == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bG != 0 {
		goto ao
	}
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bI = 0
	if base.B2i32(aD == bI)|base.B2i32(aD == 25542640) == bI {
		goto aq
	}
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bJ = 0
	if base.B2i32(aa == 25542640)|base.B2i32(aa == bJ)|base.B2i32(aa == p+20) == bJ {
		goto as
	}
at:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bK
	fc = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if base.B2i32(p == 25542640)|base.B2i32(fc != 19700503) != 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if fd != 19641227 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
s:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bL&-268435456 == 1879048192 {
		goto au
	}
av:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fL {
		S = G
		goto A
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	S = G
A:
	if f == 0 {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eb != 0 {
		goto ax
	}
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ed = 0
	if base.B2i32(bn == ed)|base.B2i32(bn == 25542640) == ed {
		goto az
	}
aA:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ee = 0
	if base.B2i32(aw == 25542640)|base.B2i32(aw == ee)|base.B2i32(aw == f+20) == ee {
		goto aB
	}
aC:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = ef
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ef
	jo = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(jo != 19700503) != 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if jp != 19641227 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
t:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jq <= 0 {
		goto aD
	}
	bo = 0
	if S == bo {
		bp = bo
		goto B
	}
	jr = *(*int32)(unsafe.Add(a, uint32(S)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	m.StepsLeft = b - 1
	m.T0[js].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	bp = bo
B:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eg != 0 {
		goto aE
	}
aF:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ei = 0
	if base.B2i32(bq == ei)|base.B2i32(bq == 25542640) == ei {
		goto aG
	}
aH:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ej = 0
	if base.B2i32(ay == 25542640)|base.B2i32(ay == ej)|base.B2i32(ay == c+20) == ej {
		goto aI
	}
aJ:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ek
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ek
	ju = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(ju != 19700503) != 0 {
		goto C
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if jv != 19641227 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
C:
	el = bp
	goto ak
z:
	bx = 8445751
	eI = m.G0
	s = eI - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bx
	if l1 == 0 {
		k = n
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eJ {
		k = n
		goto f
	}
	if f == 0 {
		goto aK
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(aA&-268435456 != 536870912)&base.B2i32(aA&-536870912 != 1073741824) == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	k = n
f:
	m.G0 = s + 16
	bB = 0
	eW = m.G0
	T = eW - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bB
	if l1 == bB {
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eX {
		goto b
	}
	if k == 0 {
		goto aM
	}
	if K < 0 {
		goto D
	}
	eY = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if eY <= K {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bC = int32(uint32(aB) >> 28)
	if 14 < uint32(bC) {
		goto b
	}
	aC = int32(1) << (uint(bC) % 32)
	if aC&16579 == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	e3 = Fn8839(m, c, k, l1)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = T + 16
	p = k
	goto an
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	n = q
	goto e
am:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = r + 8
	m.StepsLeft = b - 1
	bw = Fn8891(m, bu+20, az, r+4, bv)
	a = m.M
	b = m.StepsLeft
	if bw == -1 {
		goto aO
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eF = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	eG = Fn8846(m, bu, bw, eD, -1, eE, eF, 0, q, l1)
	a = m.M
	b = m.StepsLeft
	n = eG
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	n = q
	goto e
aO:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bt
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if ev == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ew = Fn8856(m, f, bv, r+12, l1)
	a = m.M
	b = m.StepsLeft
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ex {
		goto E
	}
	ey = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eB = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	eC = Fn8846(m, ew, ey, ez, -1, eA, eB, 0, q, l1)
	a = m.M
	b = m.StepsLeft
	n = eC
	goto e
aK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	k = n
	goto f
aL:
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = s + 8
	m.StepsLeft = b - 1
	bA = Fn8891(m, by+20, aA, s+4, bz)
	a = m.M
	b = m.StepsLeft
	if bA == -1 {
		goto aP
	}
	eS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eU = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	eV = Fn8846(m, by, bA, eS, -1, eT, eU, 0, n, l1)
	a = m.M
	b = m.StepsLeft
	k = eV
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	k = n
	goto f
aP:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bx
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if eK == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	eL = Fn8856(m, f, bz, s+12, l1)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eM {
		goto F
	}
	eN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eQ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	eR = Fn8846(m, eL, eN, eO, -1, eP, eQ, 0, n, l1)
	a = m.M
	b = m.StepsLeft
	k = eR
	goto f
aM:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto b
aQ:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bF = 12
	m.StepsLeft = b - 1
	e5 = Fn8892(m, e4+20, aB, K, T+bF)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(k+bF)))
	e9 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	fa = Fn8846(m, e6, e5, e7, K, e8, e9, 0, c, l1)
	a = m.M
	b = m.StepsLeft
	goto b
aN:
	if aC&52 != 0 {
		goto aQ
	}
	if aC&768 == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	eZ = Fn8894(m, bD+20, aB, K)
	a = m.M
	b = m.StepsLeft
	bE = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	e1 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	m.StepsLeft = b - 1
	e2 = Fn8846(m, bD, eZ, bE, K, e0, e1, bE, c, l1)
	a = m.M
	b = m.StepsLeft
	goto b
ao:
	Z = bG
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = fb - 1
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bH != 0 {
		Z = bH
		goto aR
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = 8445751
	H = 0
	ff = m.G0
	t = ff - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bM
	if l1 == H {
		h = H
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fg {
		h = H
		goto g
	}
	if f == 0 {
		goto aS
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(aE&-268435456 != 536870912)&base.B2i32(aE&-536870912 != 1073741824) == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	h = H
g:
	m.G0 = t + 16
	bQ = 4
	if 0 < fe {
		goto aU
	}
	L = bL << (uint(bQ) % 32) >> (uint(bQ) % 32)
aV:
	bR = 0
	ft = m.G0
	U = ft - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bR
	if l1 == bR {
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fu {
		goto c
	}
	if h == 0 {
		goto aW
	}
	if L < 0 {
		goto G
	}
	fv = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if fv <= L {
		goto G
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bS = int32(uint32(aF) >> 28)
	if 14 < uint32(bS) {
		goto c
	}
	aG = int32(1) << (uint(bS) % 32)
	if aG&16579 == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	fA = Fn8839(m, c, h, l1)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = U + 16
	if h == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bW != 0 {
		goto aY
	}
aZ:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bY = 0
	if base.B2i32(aH == bY)|base.B2i32(aH == 25542640) == bY {
		goto a0
	}
a1:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bZ = 0
	if base.B2i32(ac == 25542640)|base.B2i32(ac == bZ)|base.B2i32(ac == h+20) == bZ {
		goto a2
	}
a3:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = b0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b0
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(fJ != 19700503) != 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if fK != 19641227 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
u:
	goto av
aS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	h = H
	goto g
aT:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = t + 8
	m.StepsLeft = b - 1
	bP = Fn8891(m, bN+20, aE, t+4, bO)
	a = m.M
	b = m.StepsLeft
	if bP == -1 {
		goto a4
	}
	fp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fr = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	fs = Fn8846(m, bN, bP, fp, -1, fq, fr, 0, H, l1)
	a = m.M
	b = m.StepsLeft
	h = fs
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	h = H
	goto g
a4:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bM
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if fh == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	fi = Fn8856(m, f, bO, t+12, l1)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fj {
		goto H
	}
	fk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fn = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	fo = Fn8846(m, fi, fk, fl, -1, fm, fn, 0, H, l1)
	a = m.M
	b = m.StepsLeft
	h = fo
	goto g
aU:
	L = -1
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto c
a5:
	fB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = 12
	m.StepsLeft = b - 1
	fC = Fn8892(m, fB+20, aF, L, U+bV)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(h+bV)))
	fG = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	fH = Fn8846(m, fD, fC, fE, L, fF, fG, 0, c, l1)
	a = m.M
	b = m.StepsLeft
	goto c
aX:
	if aG&52 != 0 {
		goto a5
	}
	if aG&768 == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	fw = Fn8894(m, bT+20, aF, L)
	a = m.M
	b = m.StepsLeft
	bU = 0
	fx = *(*int32)(unsafe.Add(a, uint32(h+12)))
	fy = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	fz = Fn8846(m, bT, fw, bU, L, fx, fy, bU, c, l1)
	a = m.M
	b = m.StepsLeft
	goto c
aY:
	ab = bW
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = fI - 1
	bX = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bX != 0 {
		ab = bX
		goto a6
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto a3
aw:
	fM = m.G0
	g = fM - 256
	m.G0 = g
	fN = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(fN)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25906288
	D = 0
	m.StepsLeft = b - 1
	fO = Fn8750(m, e+4, l0, D)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(e)+140)) = uint16(D)
	br = 0
	*(*int64)(unsafe.Add(a, uint32(e)+132)) = br
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = br
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = 25891840
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = br
	*(*uint16)(unsafe.Add(a, uint32(e)+128)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = D
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(f != D)&base.B2i32(c != D)|base.B2i32(D < aI) == D {
		goto a7
	}
	if 0 < aI {
		goto I
	}
	aJ = g + 140
	b1 = 0
	base.MemoryFill(m, aJ, b1, int32(112))
	b2 = 8577996
	fP = m.G0
	u = fP - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b2
	if l1 == b1 {
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fQ {
		goto h
	}
	if c == 0 {
		goto a8
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aK&-268435456 != 536870912)&base.B2i32(aK&-536870912 != 1073741824) == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
h:
	m.G0 = u + 16
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f3 {
		V = aI
		aM = G
		goto J
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if b6&-268435456 == -536870912 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = b9
	V = b9
	aM = G
J:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aM
	f6 = int32(uint32(V) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(f6)
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ca == 2 {
		goto bb
	}
	if 0 < ca {
		goto K
	}
	if V&-32767 == 0 {
		goto K
	}
	cb = 3
bc:
	*(*int32)(unsafe.Add(a, uint32(l1))) = cb
K:
	cc = 8441330
	cd = g + 140
	f7 = m.G0
	v = f7 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cc
	if l1 == 0 {
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f8 {
		goto i
	}
	if c == 0 {
		goto bd
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aO&-268435456 != 536870912)&base.B2i32(aO&-536870912 != 1073741824) == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
i:
	m.G0 = v + 16
	ch = 0
	gl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ch < gl {
		W = V
		aR = ch
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if ci&-268435456 == -536870912 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = aQ
	W = aQ
	aR = aQ
L:
	*(*uint16)(unsafe.Add(a, uint32(e)+70)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aR
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cl == 2 {
		goto bg
	}
	if 0 < cl {
		goto M
	}
	if uint32(W) < 32768 {
		goto M
	}
	cm = 3
bh:
	*(*int32)(unsafe.Add(a, uint32(l1))) = cm
M:
	cn = 8577160
	co = g + 140
	gp = m.G0
	w = gp - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cn
	if l1 == 0 {
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gq {
		goto j
	}
	if c == 0 {
		goto bi
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aT&-268435456 != 536870912)&base.B2i32(aT&-536870912 != 1073741824) == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
j:
	m.G0 = w + 16
	cs = 0
	gD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cs < gD {
		X = W
		aW = cs
		goto N
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if ct&-268435456 == -536870912 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = aV
	X = aV
	aW = aV
N:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = aW
	gG = int32(uint32(X) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(e)+72)) = uint16(gG)
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cw == 2 {
		goto bl
	}
	if 0 < cw {
		goto O
	}
	if X&-32767 == 0 {
		goto O
	}
	cx = 3
bm:
	*(*int32)(unsafe.Add(a, uint32(l1))) = cx
O:
	cy = 8434107
	cz = g + 140
	gH = m.G0
	x = gH - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cy
	if l1 == 0 {
		goto k
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gI {
		goto k
	}
	if c == 0 {
		goto bn
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aY&-268435456 != 536870912)&base.B2i32(aY&-536870912 != 1073741824) == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
k:
	m.G0 = x + 16
	cD = 0
	gV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cD < gV {
		P = X
		a1 = cD
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if cE&-268435456 == -536870912 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = a0
	P = a0
	a1 = a0
P:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = a1
	a2 = 0
	gY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(P&1 == a2)&base.B2i32(uint32(P-2) <= 32764)|base.B2i32(a2 < gY) == a2 {
		goto bq
	}
br:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = ad
	gZ = P << 16 >> 17
	*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(gZ)
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+72)))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+70)))
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	if ad < base.I32_extend16_s(g0+(g1+g2)) {
		goto bs
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hn {
		goto d
	}
bt:
	m.StepsLeft = b - 1
	cR = Fn8857(m, c, 8512719, g+252, l1)
	a = m.M
	b = m.StepsLeft
	cS = 8402705
	cT = g + 140
	ho = m.G0
	z = ho - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cS
	if l1 == 0 {
		goto l
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hp {
		goto l
	}
	if c == 0 {
		goto bu
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(a7&-268435456 != 536870912)&base.B2i32(a7&-536870912 != 1073741824) == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
l:
	m.G0 = z + 16
	cX = -1000
	hC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hC {
		a8 = cX
		goto Q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if cY&-268435456 != 1879048192 {
		goto bw
	}
	cZ = 4
	a8 = cY << (uint(cZ) % 32) >> (uint(cZ) % 32) * 1000
Q:
	c0 = 8464877
	c1 = g + 140
	hD = m.G0
	A = hD - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c0
	if l1 == 0 {
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hE {
		goto m
	}
	if c == 0 {
		goto bx
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(a9&-268435456 != 536870912)&base.B2i32(a9&-536870912 != 1073741824) == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
m:
	m.G0 = A + 16
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c5 <= 0 {
		goto bz
	}
	if c5 != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
d:
	m.StepsLeft = b - 1
	jh = Fn10816(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = jh
	F = g + 140
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if d6 != 0 {
		goto bA
	}
bB:
	bm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d8 = 0
	if base.B2i32(bm == d8)|base.B2i32(bm == 25542640) == d8 {
		goto bC
	}
bD:
	at = *(*int32)(unsafe.Add(a, uint32(F)+16))
	d9 = 0
	if base.B2i32(at == 25542640)|base.B2i32(at == d9)|base.B2i32(at == g+160) == d9 {
		goto bE
	}
bF:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = ea
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ea
	jj = *(*int32)(unsafe.Add(a, uint32(F)+96))
	if base.B2i32(F == 25542640)|base.B2i32(jj != 19700503) != 0 {
		goto R
	}
	jk = *(*int32)(unsafe.Add(a, uint32(F)+100))
	if jk != 19641227 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
R:
	jl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if jl <= 0 {
		goto bG
	}
I:
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+72)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = au
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = eq
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = eq
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 25891824
	jm = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(jm)
bG:
	m.G0 = g + 256
	S = e
	goto A
a7:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto I
a8:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto h
a9:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = u + 8
	m.StepsLeft = b - 1
	b5 = Fn8891(m, b3+20, aK, u+4, b4)
	a = m.M
	b = m.StepsLeft
	if b5 == -1 {
		goto bH
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	f2 = Fn8846(m, b3, b5, fZ, -1, f0, f1, 0, aJ, l1)
	a = m.M
	b = m.StepsLeft
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto h
bH:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b2
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if fR == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	fS = Fn8856(m, c, b4, u+12, l1)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fT {
		goto S
	}
	fU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	fY = Fn8846(m, fS, fU, fV, -1, fW, fX, 0, aJ, l1)
	a = m.M
	b = m.StepsLeft
	goto h
ba:
	b7 = b6 & 268435455
	if b7 != 0 {
		goto bI
	}
	aL = 25856200
bJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = b8
	V = b8
	aM = aL + 4
	goto J
bI:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+144))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+24))
	aL = f5 + b7<<2
	goto bJ
bb:
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aN
	cb = aN
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto i
be:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = v + 8
	m.StepsLeft = b - 1
	cg = Fn8891(m, ce+20, aO, v+4, cf)
	a = m.M
	b = m.StepsLeft
	if cg == -1 {
		goto bK
	}
	gh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	gk = Fn8846(m, ce, cg, gh, -1, gi, gj, 0, cd, l1)
	a = m.M
	b = m.StepsLeft
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto i
bK:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cc
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if f9 == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	ga = Fn8856(m, c, cf, v+12, l1)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gb {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	gg = Fn8846(m, ga, gc, gd, -1, ge, gf, 0, cd, l1)
	a = m.M
	b = m.StepsLeft
	goto i
bf:
	cj = ci & 268435455
	if cj != 0 {
		goto bL
	}
	aP = 25856200
bM:
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = ck
	W = ck
	aR = aP + 4
	goto L
bL:
	gm = *(*int32)(unsafe.Add(a, uint32(g)+144))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+24))
	aP = gn + cj<<2
	goto bM
bg:
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+70)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aS
	cm = aS
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto j
bj:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = w + 8
	m.StepsLeft = b - 1
	cr = Fn8891(m, cp+20, aT, w+4, cq)
	a = m.M
	b = m.StepsLeft
	if cr == -1 {
		goto bN
	}
	gz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	gC = Fn8846(m, cp, cr, gz, -1, gA, gB, 0, co, l1)
	a = m.M
	b = m.StepsLeft
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto j
bN:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cn
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if gr == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	gs = Fn8856(m, c, cq, w+12, l1)
	a = m.M
	b = m.StepsLeft
	gt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gt {
		goto U
	}
	gu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gx = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	gy = Fn8846(m, gs, gu, gv, -1, gw, gx, 0, co, l1)
	a = m.M
	b = m.StepsLeft
	goto j
bk:
	cu = ct & 268435455
	if cu != 0 {
		goto bO
	}
	aU = 25856200
bP:
	cv = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = cv
	X = cv
	aW = aU + 4
	goto N
bO:
	gE = *(*int32)(unsafe.Add(a, uint32(g)+144))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+24))
	aU = gF + cu<<2
	goto bP
bl:
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+72)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = aX
	cx = aX
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto k
bo:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = x + 8
	m.StepsLeft = b - 1
	cC = Fn8891(m, cA+20, aY, x+4, cB)
	a = m.M
	b = m.StepsLeft
	if cC == -1 {
		goto bQ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	gU = Fn8846(m, cA, cC, gR, -1, gS, gT, 0, cz, l1)
	a = m.M
	b = m.StepsLeft
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto k
bQ:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cy
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if gJ == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	gK = Fn8856(m, c, cB, x+12, l1)
	a = m.M
	b = m.StepsLeft
	gL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gL {
		goto V
	}
	gM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	gQ = Fn8846(m, gK, gM, gN, -1, gO, gP, 0, cz, l1)
	a = m.M
	b = m.StepsLeft
	goto k
bp:
	cF = cE & 268435455
	if cF != 0 {
		goto bR
	}
	aZ = 25856200
bS:
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = cG
	P = cG
	a1 = aZ + 4
	goto P
bR:
	gW = *(*int32)(unsafe.Add(a, uint32(g)+144))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+24))
	aZ = gX + cF<<2
	goto bS
bq:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto br
bs:
	cH = 8467423
	cI = g + 140
	g3 = m.G0
	y = g3 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cH
	if l1 == 0 {
		goto n
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < g4 {
		goto n
	}
	if c == 0 {
		goto bT
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(a3&-268435456 != 536870912)&base.B2i32(a3&-536870912 != 1073741824) == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
n:
	m.G0 = y + 16
	hh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hh {
		a5 = P
		a6 = ad
		goto W
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if cM&-268435456 == 268435456 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = cP
	a5 = cP
	a6 = ad
W:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = a6
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cQ == 2 {
		goto bW
	}
	if 0 < cQ {
		goto d
	}
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+72)))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+70)))
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	if a5 == base.I32_extend16_s(hk+(hl+hm)) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto n
bU:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = y + 8
	m.StepsLeft = b - 1
	cL = Fn8891(m, cJ+20, a3, y+4, cK)
	a = m.M
	b = m.StepsLeft
	if cL == -1 {
		goto bX
	}
	hd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	he = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	hg = Fn8846(m, cJ, cL, hd, -1, he, hf, 0, cI, l1)
	a = m.M
	b = m.StepsLeft
	goto n
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto n
bX:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cH
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if g5 == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	g6 = Fn8856(m, c, cK, y+12, l1)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < g7 {
		goto X
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	hc = Fn8846(m, g6, g8, g9, -1, ha, hb, 0, cI, l1)
	a = m.M
	b = m.StepsLeft
	goto n
bV:
	cN = cM & 268435455
	if cN != 0 {
		goto bY
	}
	a4 = 25856200
bZ:
	cO = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = cO
	a5 = cO
	a6 = a4 + 4
	goto W
bY:
	hi = *(*int32)(unsafe.Add(a, uint32(g)+144))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+24))
	a4 = hj + cN<<2
	goto bZ
bW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto d
bu:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto l
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = z + 8
	m.StepsLeft = b - 1
	cW = Fn8891(m, cU+20, a7, z+4, cV)
	a = m.M
	b = m.StepsLeft
	if cW == -1 {
		goto b0
	}
	hy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	hB = Fn8846(m, cU, cW, hy, -1, hz, hA, 0, cT, l1)
	a = m.M
	b = m.StepsLeft
	goto l
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto l
b0:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cS
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if hq == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	hr = Fn8856(m, c, cV, z+12, l1)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hs {
		goto Y
	}
	ht = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	hx = Fn8846(m, hr, ht, hu, -1, hv, hw, 0, cT, l1)
	a = m.M
	b = m.StepsLeft
	goto l
bw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	a8 = cX
	goto Q
bx:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto m
by:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = A + 8
	m.StepsLeft = b - 1
	c4 = Fn8891(m, c2+20, a9, A+4, c3)
	a = m.M
	b = m.StepsLeft
	if c4 == -1 {
		goto b1
	}
	hN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	hQ = Fn8846(m, c2, c4, hN, -1, hO, hP, 0, c1, l1)
	a = m.M
	b = m.StepsLeft
	goto m
Z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto m
b1:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c0
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if hF == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	hG = Fn8856(m, c, c3, A+12, l1)
	a = m.M
	b = m.StepsLeft
	hH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hH {
		goto Z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	hM = Fn8846(m, hG, hI, hJ, -1, hK, hL, 0, c1, l1)
	a = m.M
	b = m.StepsLeft
	goto m
bz:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if c6&-268435456 != 1879048192 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = cR
	l = g + 76
	Q = *(*int32)(unsafe.Add(a, uint32(g)+252))
	hR = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(hR)
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	ae = *(*int32)(unsafe.Add(a, uint32(g+72)))
	if ae == 0 {
		goto b3
	}
	c7 = -1
	c8 = base.B2i32(Q == c7)
	if c8&0|base.B2i32(Q < c7) == 0 {
		goto b4
	}
b5:
	hU = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(hU)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cR
	hW = m.G0
	E = hW + -64
	m.G0 = E
	hX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bb < 0 {
		goto b6
	}
	af = bb >> 5
b7:
	db = af & (af >> 31)
	ag = af - db
	if 63 <= ag {
		goto b8
	}
	Y = ag
b9:
	if ag <= 0 {
		goto ab
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bb&2 != 0 {
		goto ca
	}
	dc = hY
cb:
	bc = db<<1 + dc
	if Y&1 != 0 {
		goto cc
	}
	de = E
	df = bc
cd:
	if ag == 1 {
		goto ab
	}
	ai = de
	aj = df
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if uint32(ak) <= 127 {
		goto cf
	}
cg:
	dg = 0
ch:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(dg)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj+2))))
	if uint32(al) <= 127 {
		goto ci
	}
cj:
	dh = 0
ck:
	di = ai + 1
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dh)
	if E+Y-1 != di {
		ai = ai + 2
		aj = aj + 4
		goto ce
	}
ab:
	if uint32(Y) <= 62 {
		goto cl
	}
cm:
	dj = 8446123
	I = 0
	h3 = m.G0
	B = h3 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dj
	if l1 == I {
		i = I
		goto o
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < h4 {
		i = I
		goto o
	}
	if f == 0 {
		goto cn
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(bd&-268435456 != 536870912)&base.B2i32(bd&-536870912 != 1073741824) == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	i = I
o:
	m.G0 = B + 16
	ii = m.G0
	C = ii - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = E
	if l1 == 0 {
		j = i
		goto p
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ij {
		j = i
		goto p
	}
	if i == 0 {
		goto cp
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if base.B2i32(be&-268435456 != 536870912)&base.B2i32(be&-536870912 != 1073741824) == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	j = i
p:
	m.G0 = C + 16
	m.G0 = E - -64
	dq = g + 252
	if l1 != 0 {
		goto cr
	}
cs:
	o = 0
ac:
	iA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < iA {
		goto ad
	}
	iB = *(*int32)(unsafe.Add(a, uint32(g)+252))
	if iB != 11 {
		goto ad
	}
	iC = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(iC)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25837860
	m.StepsLeft = b - 1
	d = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto ct
	}
	iD = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	iE = int32(*(*int8)(unsafe.Add(a, uint32(o)+4)))
	iF = int32(*(*int8)(unsafe.Add(a, uint32(o)+8)))
	iG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bh = 1000
	iH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	iI = int32(*(*int8)(unsafe.Add(a, uint32(o)+20)))
	iJ = int32(*(*int8)(unsafe.Add(a, uint32(o)+24)))
	iK = int32(*(*int8)(unsafe.Add(a, uint32(o)+28)))
	iL = *(*int32)(unsafe.Add(a, uint32(o)+32))
	iM = *(*int32)(unsafe.Add(a, uint32(o)+36))
	iN = *(*int32)(unsafe.Add(a, uint32(o)+40))
	dv = iN * bh
	iO = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(iO)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = 25906288
	am = 0
	m.StepsLeft = b - 1
	iP = Fn8750(m, d+4, g+8, am)
	a = m.M
	b = m.StepsLeft
	em = 0
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = em
	*(*uint8)(unsafe.Add(a, uint32(d)+116)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = em
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = iL * bh
	*(*uint8)(unsafe.Add(a, uint32(d)+86)) = uint8(iK)
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(iJ)
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(iI)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = iH
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = iG * bh
	*(*uint8)(unsafe.Add(a, uint32(d)+70)) = uint8(iF)
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(iE)
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dv
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = iM
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = am
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am < iQ {
		goto q
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+69)))
	dw = 0
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	dy = base.B2i32(J != dw) & base.B2i32(dx != dw)
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(dy)
	if dy != 0 {
		goto cu
	}
	if J != 0 {
		goto v
	}
	bi = 0
ae:
	iV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < iV {
		goto q
	}
	dH = 0
	N = base.I32_extend8_s(dx)
	dI = base.B2i32(bi != dH) & base.B2i32(N&255 != dH)
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(dI)
	if dI != 0 {
		goto cv
	}
	if N == 0 {
		goto q
	}
af:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if 11 < uint32(dJ) {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if 86400000 < uint32(iX) {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 2 < uint32(iY) {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+86)))
	if ao == 0 {
		goto cw
	}
	if 0 < base.I32_extend8_s(ao) {
		goto cx
	}
	dK = 0
	dL = dK - ao
	*(*uint8)(unsafe.Add(a, uint32(d)+86)) = uint8(dL)
	if N <= dK {
		goto cy
	}
	dN = N
	dO = 3
cz:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = dO
	if 7 < base.I32_extend8_s(dL) {
		goto a
	}
	dP = dN
cA:
	dQ = base.I32_extend8_s(dP)
	if dQ <= 0 {
		goto a
	}
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[52]))))
	if iZ < dQ {
		goto a
	}
q:
	if dv == 0 {
		goto cB
	}
cC:
	dR = 4
	O = c6 << (uint(dR) % 32) >> (uint(dR) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = d
	bs = base.I64_extend_i32_s(O) - 1
	en = bs * 365
	if 0 < O {
		goto cD
	}
	bj = 0 - O
	i2 = base.I32_div_u_s(bj, int32(400))
	dT = -1
	i3 = base.I32_div_u_s(bj, int32(100))
	eo = base.I64_extend_i32_s(1721422-int32(uint32(bj)>>2)) + base.I64_extend_i32_s(i2^dT) + en
	ep = base.I64_extend_i32_s(i3 ^ dT)
cE:
	if O&3 != 0 {
		bk = 0
		goto ag
	}
	i4 = base.I32_rem_s(O, int32(100))
	if i4 != 0 {
		bk = 12
		goto ag
	}
	i5 = base.I32_rem_s(O, int32(400))
	if i5 != 0 {
		goto cF
	}
	dU = 12
cG:
	bk = dU
ag:
	jw = int64(*(*int16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[53]))))
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = base.F64_convert_i64_s((jw + (eo - ep) - 2440585) * 86400000)
cH:
	ap = g + 8
	*(*int32)(unsafe.Add(a, uint32(ap))) = 25837860
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if i6&4 == 0 {
		goto r
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	dV = i7 - 4
	i8 = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = i8 - 1
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	if dW != 0 {
		goto r
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	dX = i9 - 4
	if dX == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
r:
	if j == 0 {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dY != 0 {
		goto cI
	}
cJ:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d0 = 0
	if base.B2i32(bl == d0)|base.B2i32(bl == 25542640) == d0 {
		goto cK
	}
cL:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d1 = 0
	if base.B2i32(ar == 25542640)|base.B2i32(ar == d1)|base.B2i32(ar == j+20) == d1 {
		goto cM
	}
cN:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = d2
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d2
	jb = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if base.B2i32(j == 25542640)|base.B2i32(jb != 19700503) != 0 {
		goto w
	}
	jc = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if jc != 19641227 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if jd&4 == 0 {
		goto x
	}
	je = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d3 = je - 4
	jf = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = jf - 1
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	if d4 != 0 {
		goto x
	}
	jg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d5 = jg - 4
	if d5 == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
x:
	goto d
b2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	goto d
b3:
	hS = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(hS)
	goto aa
y:
	if R <= 1023 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	da = 65512
cP:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ae
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R + 1
	goto aa
cQ:
	if Q != -1 {
		R = Q
		goto y
	}
	ba = 0
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = ba + 2
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(ae+ba))))
	if hV != 0 {
		ba = c9
		goto cR
	}
	R = (c9 - 2) >> 1
	goto y
b4:
	if c8|0 != 0 {
		goto cQ
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(ae+Q<<1))))
	if hT == 0 {
		R = Q
		goto y
	}
	goto b5
cO:
	da = R<<5 | 8
	goto cP
b6:
	af = hX
	goto b7
b8:
	Y = 63
	goto b9
ca:
	dc = g + 82
	goto cb
cc:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if uint32(ah) <= 127 {
		goto cS
	}
cT:
	dd = 0
cU:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dd)
	de = E | 1
	df = bc + 2
	goto cd
cS:
	hZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(hZ)>>(uint(ah)%32))&1 != 0 {
		dd = ah
		goto cU
	}
	goto cT
cf:
	h0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(h0)>>(uint(ak)%32))&1 != 0 {
		dg = ak
		goto ch
	}
	goto cg
ci:
	h1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(h1)>>(uint(al)%32))&1 != 0 {
		dh = al
		goto ck
	}
	goto cj
cl:
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(E+Y))) = uint8(h2)
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = I
	goto o
co:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dl = B + 8
	m.StepsLeft = b - 1
	dm = Fn8891(m, dk+20, bd, B+4, dl)
	a = m.M
	b = m.StepsLeft
	if dm == -1 {
		goto cV
	}
	id = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ig = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	ih = Fn8846(m, dk, dm, id, -1, ie, ig, 0, I, l1)
	a = m.M
	b = m.StepsLeft
	i = ih
	goto o
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	i = I
	goto o
cV:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dj
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if h5 == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	h6 = Fn8856(m, f, dl, B+12, l1)
	a = m.M
	b = m.StepsLeft
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < h7 {
		goto ah
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ib = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	ic = Fn8846(m, h6, h8, h9, -1, ia, ib, 0, I, l1)
	a = m.M
	b = m.StepsLeft
	i = ic
	goto o
cp:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	j = i
	goto p
cq:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = C + 8
	m.StepsLeft = b - 1
	dp = Fn8891(m, dn+20, be, C+4, do)
	a = m.M
	b = m.StepsLeft
	if dp == -1 {
		goto cW
	}
	is = *(*int32)(unsafe.Add(a, uint32(C)+8))
	it = *(*int32)(unsafe.Add(a, uint32(i+12)))
	iu = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	iv = Fn8846(m, dn, dp, is, -1, it, iu, 0, i, l1)
	a = m.M
	b = m.StepsLeft
	j = iv
	goto p
ai:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	j = i
	goto p
cW:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = E
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if ik == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	il = Fn8856(m, i, do, C+12, l1)
	a = m.M
	b = m.StepsLeft
	im = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < im {
		goto ai
	}
	in = *(*int32)(unsafe.Add(a, uint32(C)+12))
	io = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(i+12)))
	iq = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	ir = Fn8846(m, il, in, io, -1, ip, iq, 0, i, l1)
	a = m.M
	b = m.StepsLeft
	j = ir
	goto p
cr:
	iw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < iw {
		o = G
		goto ac
	}
	if j != 0 {
		goto cX
	}
	du = 1
cY:
	*(*int32)(unsafe.Add(a, uint32(l1))) = du
	goto cs
cX:
	dr = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if dr&-268435456 == -536870912 {
		goto cZ
	}
	dt = 0
	bg = G
c0:
	if dq != 0 {
		goto c1
	}
c2:
	if bg != 0 {
		o = bg
		goto ac
	}
	du = 17
	goto cY
cZ:
	ds = dr & 268435455
	if ds != 0 {
		goto c3
	}
	bf = 25856200
c4:
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	dt = iz
	bg = bf + 4
	goto c0
c3:
	ix = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+24))
	bf = iy + ds<<2
	goto c4
c1:
	*(*int32)(unsafe.Add(a, uint32(dq))) = dt
	goto c2
ad:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto r
ct:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto cH
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto q
v:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if 11 < uint32(dz) {
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if 86400000 < uint32(iS) {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if 2 < uint32(iT) {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+70)))
	if an == 0 {
		goto c5
	}
	if 0 < base.I32_extend8_s(an) {
		goto c6
	}
	dA = 0
	dB = dA - an
	*(*uint8)(unsafe.Add(a, uint32(d)+70)) = uint8(dB)
	if J <= dA {
		goto c7
	}
	dD = J
	dE = 3
c8:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = dE
	if 7 < base.I32_extend8_s(dB) {
		goto a
	}
	dF = dD
c9:
	dG = base.I32_extend8_s(dF)
	if dG <= 0 {
		goto a
	}
	iU = int32(*(*int8)(unsafe.Add(a, uint32(dz)+uint32(_consts[52]))))
	if dG <= iU {
		bi = 1
		goto ae
	}
	goto a
cu:
	iR = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iR != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 3600000
	goto v
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 2
	if base.B2i32(uint32((J-6)&255) < 245)|base.B2i32(7 < uint32(an)) != 0 {
		goto a
	}
	bi = J
	goto ae
c5:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 1
	dF = J
	goto c9
c7:
	dC = 0 - J
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(dC)
	dD = dC
	dE = 4
	goto c8
cv:
	iW = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iW != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 3600000
	goto af
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 2
	if 7 < uint32(ao) {
		goto a
	}
	if 245 <= uint32((N-6)&255) {
		goto q
	}
	goto a
cw:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 1
	dP = N
	goto cA
cy:
	dM = 0 - N
	*(*uint8)(unsafe.Add(a, uint32(d)+85)) = uint8(dM)
	dN = dM
	dO = 4
	goto cz
cB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto cC
cD:
	dS = base.I32_wrap_i64(bs)
	i0 = base.I32_div_u_s(dS, int32(400))
	i1 = base.I32_div_u_s(dS, int32(100))
	eo = base.I64_extend_i32_u(i0) + (en + int64(uint64(bs)>>2)&1073741823) + 1721423
	ep = base.I64_extend_i32_u(i1)
	goto cE
cF:
	dU = 0
	goto cG
cI:
	aq = dY
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aq)+64))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = ja - 1
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if dZ != 0 {
		aq = dZ
		goto da
	}
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto cN
bA:
	as = d6
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(as)+64))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = ji - 1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if d7 != 0 {
		as = d7
		goto db
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto bF
ax:
	av = eb
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(av)+64))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = jn - 1
	ec = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if ec != 0 {
		av = ec
		goto dc
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	bp = S
	goto B
aE:
	ax = eg
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ax)+64))
	*(*int32)(unsafe.Add(a, uint32(ax)+64)) = jt - 1
	eh = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if eh != 0 {
		ax = eh
		goto dd
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto aJ
}
