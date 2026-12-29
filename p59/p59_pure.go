//go:build !arm64 && !amd64

package p59

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p58"
	"sync/atomic"
	"unsafe"
)

func Fn369(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, eX, O, bL, eY, d, P, eZ, av, q, F, aw, e0, bM, e1, aT int32
	var ax, bN, Q, ay, bO, bP, aU, az, D, aV, bQ, aW, bR, aX, aY, aZ int32
	var bS, bT, bU, R, aA, bV, bW, a0, aB, bX, a1, bY, aC, bZ, a2, b0 int32
	var b1, b2, b3, aD, b4, aE, aF, a3, e2, b5, e3, b6, e4, b7, e5, a4 int32
	var b8, aG, b9, e6, ca, cb, cc, cd, e7, e8, e9, G, ce, cf, a5, cg int32
	var aH, ch, f, S, k, fa, ci, fb, fc, fd, fe, ff, cj, T, fg, ck int32
	var fh, cl, cm, U, cn, co, V, fi, cp, a6, cq, cr, cs, ct, fj, cu int32
	var a7, cv, cw, a8, fk, fl, cx, r, cy, fm, cz, cA, cB, fn, fo, fp int32
	var fq, a9, fr, cC, fs, ft, fu, fv, H, W, fw, cD, fx, cE, cF, X int32
	var cG, cH, Y, fy, cI, ba, cJ, cK, cL, cM, fz, cN, bb, cO, cP, bc int32
	var fA, fB, cQ, s, cR, fC, Z, aI, fD, fE, aJ, fF, fG, fH, fI, fJ int32
	var fK, bd, be, fL, t, fM, cS, E, cT, aK, aL, g, j, fN, cU, fO int32
	var fP, fQ, fR, fS, aa, fT, cV, fU, cW, cX, ab, cY, cZ, ac, fV, c0 int32
	var bf, c1, c2, c3, c4, fW, c5, bg, c6, c7, bh, fX, fY, c8, u, c9 int32
	var fZ, aM, f0, da, f1, f2, f3, f4, f5, I, ad, f6, db, f7, dc, dd int32
	var ae, de, df, af, f8, dg, bi, dh, di, dj, dk, f9, dl, bj, dm, dn int32
	var bk, ga, gb, do, v, dp, gc, p, J, dq, dr, bl, ds, aN, dt, e int32
	var ag, l, gd, du, ge, gf, gg, gh, ah, gi, dv, gj, dw, dx, ai, dy int32
	var dz, aj, gk, dA, bm, dB, dC, dD, dE, gl, dF, bn, dG, dH, bo, gm int32
	var gn, dI, w, dJ, gp, bp, gq, dK, gr, gs, gt, gu, K, ak, gv, dL int32
	var gw, dM, dN, al, dO, dP, am, gx, dQ, bq, dR, dS, dT, dU, gy, dV int32
	var br, dW, dX, bs, gz, gA, dY, x, dZ, gB, bt, bu, d0, gC, gD, gE int32
	var gF, gG, gH, gI, y, gJ, d1, gK, gL, bv, gM, gN, gO, gP, d2, bw int32
	var d3, d4, z, L, aO, d5, d6, d7, bx, d8, aP, d9, c, n, gQ, ea int32
	var gR, gS, gT, gU, an, gV, eb, gW, ec, ed, ao, ee, ef, ap, gX, eg int32
	var by, eh, ei, ej, ek, gY, el, bz, em, en, bA, gZ, g0, eo, A, ep int32
	var g1, bB, g2, eq, g3, g4, g5, g6, N, aq, g7, er, g8, es, et, ar int32
	var eu, ev, as, g9, ew, bC, ex, ey, ez, eA, ha, eB, bD, eC, eD, bE int32
	var hb, hc, eE, B, eF, hd, bF, eG, bG, C, he, eH, hf, hg, bH, hh int32
	var hi, hj, hk, hl, eI, bI, hm, at, eJ, eK, hn, ho, bJ, eL, eM, au int32
	var eN, bK, eO, eP, hp, hq, eQ, hr, hs, ht, hu, hv, hw, hx, eR, aQ int32
	var aR, aS, hy, h, i, eS, hz, eT, eU int32
	var hA, hB, eV, hC, hD, hE, eW, hF int64
	o = 0
	eX = m.G0
	O = eX - 16
	m.G0 = O
	bL = O + 8
	eY = m.G0
	d = eY - 48
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if P == o {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	if q == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aw) <= uint32(F) {
		cz = o
		cA = o
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 65535 < uint32(e0) {
		goto M
	}
	bM = 1
N:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e1&1 != 0 {
		goto O
	}
	aT = 0
P:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bN = 1
	Q = F + bN
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Q
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax+F<<(uint(bN)%32)))))
	if base.B2i32(ay&64512 != 55296)|base.B2i32(uint32(aw) <= uint32(Q)) != 0 {
		aU = Q
		az = ay
		goto q
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(ax+Q<<1))))
	if bO&64512 != 56320 {
		aU = Q
		az = ay
		goto q
	}
	bP = F + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bP
	aU = bP
	az = ay<<10&1047552 | bO&1023 + 65536
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if q == aT {
		goto o
	}
	aV = aU
	aW = F
	aX = aT
	aZ = az
	D = aV
	bQ = aW
	bR = aX
	aY = aZ
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aw) <= uint32(D) {
		cz = aY
		cA = bQ
		goto p
	}
	if 65535 < uint32(aY) {
		goto R
	}
	bS = 1
S:
	bT = bS + bR
	bU = 1
	R = D + bU
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = R
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(ax+D<<(uint(bU)%32)))))
	if base.B2i32(aA&64512 != 55296)|base.B2i32(uint32(aw) <= uint32(R)) != 0 {
		a0 = R
		aB = aA
		goto r
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(ax+R<<1))))
	if bV&64512 != 56320 {
		a0 = R
		aB = aA
		goto r
	}
	bW = D + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bW
	a0 = bW
	aB = aA<<10&1047552 | bV&1023 + 65536
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if q != bT {
		aV = a0
		aW = D
		aX = bT
		aZ = aB
		D = aV
		bQ = aW
		bR = aX
		aY = aZ
		goto Q
	}
o:
	bX = 0
	a1 = P - base.B2i32(P != bX)
	if 536870912 <= uint32(a1) {
		goto T
	}
	if P != 1 {
		goto U
	}
	cb = bX
	cc = 4
	cd = 0
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e7 != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cb
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = e9
	i = e8 & 1
a:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bL))) = i
	m.G0 = d + 48
	eS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.G0 = O + 16
	if eS < 0 {
		goto Y
	}
	eT = eS
Z:
	if hz&1 != 0 {
		goto aa
	}
	eU = -1
ab:
	m.StepsLeft = b
	return eU
k:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fL != 1 {
		h = l0
		i = o
		goto a
	}
	t = l0 - -64
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cS = bd
	E = fM
	cT = be
	aK = o
	aL = o
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if j != 0 {
		goto ad
	}
ae:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+64)))
	if f0 != 0 {
		goto af
	}
	da = 65535
ag:
	if uint32(g) <= uint32(da) {
		goto ah
	}
	if 1114112 <= uint32(g) {
		goto ai
	}
	I = E + 24
	ad = *(*int32)(unsafe.Add(a, uint32(I)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	db = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if uint32(g) < uint32(db) {
		goto aj
	}
	v = ad - 2
b:
	if uint32(v) < uint32(ad) {
		goto ak
	}
	dp = E + 68
al:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	p = gc
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(J) < uint32(dq) {
		goto am
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
s:
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eR = hx
an:
	h = eR
	i = 1
	goto a
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+72)))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+74)))
	aJ = fD*fE + Z&255
	fF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if uint32(fF) <= uint32(aJ) {
		bd = aJ
		be = Z
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+aJ))))
	if 2 <= uint32((fH+3)&255) {
		bd = aJ
		be = Z
		goto k
	}
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = fK
	i = fJ & 1
	goto a
t:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(S)+64)))
	if fr != 0 {
		goto ao
	}
	cC = 65535
ap:
	if uint32(f) <= uint32(cC) {
		goto aq
	}
	H = S + 24
	W = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if uint32(f) < uint32(cD) {
		goto ar
	}
	s = W - 2
c:
	if uint32(s) < uint32(W) {
		goto as
	}
	cR = S + 68
at:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	Z = fC
	goto m
u:
	if a9&255 != 0 {
		Z = a9
		goto m
	}
	goto t
au:
	m.StepsLeft = b - 1
	Fn193(m, 4, bY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(fq)
	h = l0
	i = o
	goto a
p:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0))) = cB
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+76)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = fp
	i = 1
	goto a
aw:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(G) < uint32(ce) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ff != 0 {
		goto av
	}
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cj
	h = 0
	i = cj
	goto a
L:
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eZ == 0 {
		goto aw
	}
	bd = o
	be = o
	goto k
M:
	bM = 2
	goto N
O:
	aT = bM
	goto P
R:
	bS = 2
	goto S
U:
	bY = a1 << 2
	m.StepsLeft = b - 1
	aC = Fn1061(m, bY)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto au
	}
	bZ = 1073741823
	a2 = P + bZ
	b0 = 3
	b1 = a2 & b0
	b2 = 0
	b3 = a2 & bZ
	if uint32(b0) <= uint32(b3-1) {
		goto ay
	}
	b8 = b2
az:
	aG = b8 << 2
	b9 = b1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aG+(av+4))))
	*(*int32)(unsafe.Add(a, uint32(aG+aC))) = e6 - q
	ca = b9 - 1
	if ca != 0 {
		aG = aG + 4
		b9 = ca
		goto aA
	}
aB:
	cb = a1
	cc = aC
	cd = b3
	goto V
ay:
	aD = 0
	b4 = b2
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = aD + aC
	aF = aD + av
	a3 = 4
	e2 = *(*int32)(unsafe.Add(a, uint32(aF+a3)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = e2 - q
	b5 = 8
	e3 = *(*int32)(unsafe.Add(a, uint32(aF+b5)))
	*(*int32)(unsafe.Add(a, uint32(aE+a3))) = e3 - q
	b6 = 12
	e4 = *(*int32)(unsafe.Add(a, uint32(aF+b6)))
	*(*int32)(unsafe.Add(a, uint32(aE+b5))) = e4 - q
	b7 = 16
	e5 = *(*int32)(unsafe.Add(a, uint32(aF+b7)))
	*(*int32)(unsafe.Add(a, uint32(aE+b6))) = e5 - q
	a4 = b4 + a3
	if a2&1073741820 != a4 {
		aD = aD + b7
		b4 = a4
		goto aC
	}
	if b1 == 0 {
		goto aB
	}
	b8 = a4
	goto az
W:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto X
aD:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(f) < uint32(ck) {
		goto aE
	}
	r = T - 2
d:
	if uint32(r) < uint32(T) {
		goto aF
	}
	cy = k + 44
aG:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	a9 = fm
	goto u
ax:
	cf = 1
	a5 = G + cf
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a5
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(cg+G<<(uint(cf)%32)))))
	if base.B2i32(aH&64512 != 55296)|base.B2i32(uint32(ce) <= uint32(a5)) != 0 {
		f = aH
		goto v
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg+a5<<1))))
	if ch&64512 != 56320 {
		f = aH
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = G + 2
	f = aH<<10&1047552 | ch&1023 + 65536
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k == 0 {
		goto t
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if fa != 0 {
		goto aH
	}
	ci = 65535
aI:
	if uint32(ci) < uint32(f) {
		goto aD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(k)))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(fc+int32(uint32(f)>>5)&65534))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fb+(fd+f&63)))))
	a9 = fe
	goto u
aH:
	ci = 4095
	goto aI
w:
	r = cx + f&15
	goto d
aJ:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if fh != 0 {
		goto aK
	}
	cl = 1020
aL:
	cm = cl + int32(uint32(f)>>14)
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(U) <= uint32(cm) {
		r = T - 1
		goto d
	}
	cn = 1
	co = T - cn
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(V+cm<<(uint(cn)%32)))))
	cp = fi + int32(uint32(f)>>9)&31
	if uint32(U) <= uint32(cp) {
		r = co
		goto d
	}
	a6 = int32(uint32(f) >> 4)
	cq = a6 & 31
	cr = int32(*(*int16)(unsafe.Add(a, uint32(V+cp<<1))))
	cs = cr & 65535
	if 0 <= cr {
		goto aM
	}
	cu = T - 1
	a7 = cs&32767 + (a6&24 | int32(uint32(cq)>>3))
	if uint32(U) <= uint32(a7) {
		r = cu
		goto d
	}
	cv = a6 & 7
	cw = cv + a7 + 1
	if uint32(U) <= uint32(cw) {
		r = cu
		goto d
	}
	a8 = 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(V+cw<<(uint(a8)%32)))))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(V+a7<<(uint(a8)%32)))))
	cx = fk | fl<<(uint(cv<<(uint(a8)%32)+2)%32)&196608
	goto w
aK:
	if uint32(ck) < 4097 {
		goto aJ
	}
	cl = 64
	goto aL
aM:
	ct = cs + cq
	if uint32(U) <= uint32(ct) {
		r = co
		goto d
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(V+ct<<1))))
	cx = fj
	goto w
aF:
	cy = fg + r
	goto aG
ao:
	cC = 4095
	goto ap
aq:
	fs = *(*int32)(unsafe.Add(a, uint32(S)+36))
	ft = *(*int32)(unsafe.Add(a, uint32(S)+24))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(ft+int32(uint32(f)>>5)&65534))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fs+(fu+f&63)))))
	Z = fv
	goto m
x:
	s = cQ + f&15
	goto c
aN:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(H)+40)))
	if fx != 0 {
		goto aO
	}
	cE = 1020
aP:
	cF = cE + int32(uint32(f)>>14)
	X = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(X) <= uint32(cF) {
		s = W - 1
		goto c
	}
	cG = 1
	cH = W - cG
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(Y+cF<<(uint(cG)%32)))))
	cI = fy + int32(uint32(f)>>9)&31
	if uint32(X) <= uint32(cI) {
		s = cH
		goto c
	}
	ba = int32(uint32(f) >> 4)
	cJ = ba & 31
	cK = int32(*(*int16)(unsafe.Add(a, uint32(Y+cI<<1))))
	cL = cK & 65535
	if 0 <= cK {
		goto aQ
	}
	cN = W - 1
	bb = cL&32767 + (ba&24 | int32(uint32(cJ)>>3))
	if uint32(X) <= uint32(bb) {
		s = cN
		goto c
	}
	cO = ba & 7
	cP = cO + bb + 1
	if uint32(X) <= uint32(cP) {
		s = cN
		goto c
	}
	bc = 1
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(Y+cP<<(uint(bc)%32)))))
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(Y+bb<<(uint(bc)%32)))))
	cQ = fA | fB<<(uint(cO<<(uint(bc)%32)+2)%32)&196608
	goto x
aO:
	if uint32(cD) < 4097 {
		goto aN
	}
	cE = 64
	goto aP
aQ:
	cM = cL + cJ
	if uint32(X) <= uint32(cM) {
		s = cH
		goto c
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(Y+cM<<1))))
	cQ = fz
	goto x
as:
	cR = fw + s
	goto at
aR:
	h = l0
	i = o
	goto a
ad:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if fN != 0 {
		goto aS
	}
	cU = 65535
aT:
	if uint32(g) <= uint32(cU) {
		goto aU
	}
	if 1114112 <= uint32(g) {
		goto aV
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(g) < uint32(cV) {
		goto aW
	}
	u = aa - 2
e:
	if uint32(u) < uint32(aa) {
		goto aX
	}
	c9 = j + 44
aY:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	aM = fZ
y:
	if aM&255 != 0 {
		p = aM
		goto l
	}
	goto ae
aS:
	cU = 4095
	goto aT
aU:
	fO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(j)))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(fP+int32(uint32(g)>>5)&134217726))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fO+(fQ+g&63)))))
	aM = fR
	goto y
aV:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	aM = fS
	goto y
z:
	u = c8 + g&15
	goto e
aZ:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if fU != 0 {
		goto a0
	}
	cW = 1020
a1:
	cX = cW + int32(uint32(g)>>14)
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ab) <= uint32(cX) {
		u = aa - 1
		goto e
	}
	cY = 1
	cZ = aa - cY
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(ac+cX<<(uint(cY)%32)))))
	c0 = fV + int32(uint32(g)>>9)&31
	if uint32(ab) <= uint32(c0) {
		u = cZ
		goto e
	}
	bf = int32(uint32(g) >> 4)
	c1 = bf & 31
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(ac+c0<<1))))
	c3 = c2 & 65535
	if 0 <= c2 {
		goto a2
	}
	c5 = aa - 1
	bg = c3&32767 + (bf&24 | int32(uint32(c1)>>3))
	if uint32(ab) <= uint32(bg) {
		u = c5
		goto e
	}
	c6 = bf & 7
	c7 = c6 + bg + 1
	if uint32(ab) <= uint32(c7) {
		u = c5
		goto e
	}
	bh = 1
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(ac+c7<<(uint(bh)%32)))))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(ac+bg<<(uint(bh)%32)))))
	c8 = fX | fY<<(uint(c6<<(uint(bh)%32)+2)%32)&196608
	goto z
a0:
	if uint32(cV) < 4097 {
		goto aZ
	}
	cW = 64
	goto a1
a2:
	c4 = c3 + c1
	if uint32(ab) <= uint32(c4) {
		u = cZ
		goto e
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(ac+c4<<1))))
	c8 = fW
	goto z
aX:
	c9 = fT + u
	goto aY
af:
	da = 4095
	goto ag
ah:
	f1 = *(*int32)(unsafe.Add(a, uint32(E)+36))
	f2 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(f2+int32(uint32(g)>>5)&134217726))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f1+(f3+g&63)))))
	p = f4
	goto l
ai:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+68)))
	p = f5
	goto l
A:
	v = do + g&15
	goto b
a3:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+40)))
	if f7 != 0 {
		goto a4
	}
	dc = 1020
a5:
	dd = dc + int32(uint32(g)>>14)
	ae = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(ae) <= uint32(dd) {
		v = ad - 1
		goto b
	}
	de = 1
	df = ad - de
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(af+dd<<(uint(de)%32)))))
	dg = f8 + int32(uint32(g)>>9)&31
	if uint32(ae) <= uint32(dg) {
		v = df
		goto b
	}
	bi = int32(uint32(g) >> 4)
	dh = bi & 31
	di = int32(*(*int16)(unsafe.Add(a, uint32(af+dg<<1))))
	dj = di & 65535
	if 0 <= di {
		goto a6
	}
	dl = ad - 1
	bj = dj&32767 + (bi&24 | int32(uint32(dh)>>3))
	if uint32(ae) <= uint32(bj) {
		v = dl
		goto b
	}
	dm = bi & 7
	dn = dm + bj + 1
	if uint32(ae) <= uint32(dn) {
		v = dl
		goto b
	}
	bk = 1
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(af+dn<<(uint(bk)%32)))))
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(af+bj<<(uint(bk)%32)))))
	do = ga | gb<<(uint(dm<<(uint(bk)%32)+2)%32)&196608
	goto A
a4:
	if uint32(db) < 4097 {
		goto a3
	}
	dc = 64
	goto a5
a6:
	dk = dj + dh
	if uint32(ae) <= uint32(dk) {
		v = df
		goto b
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(af+dk<<1))))
	do = f9
	goto A
ak:
	dp = f6 + v
	goto al
j:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hy&1 != 0 {
		cS = e
		E = aQ
		cT = J
		aK = aR
		aL = aS
		goto ac
	}
	goto aR
n:
	bu = bt & 255
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+76)))
	if bu != gC {
		y = d0
		goto B
	}
	if bu != p&255 {
		goto a7
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	m.T0[gF].(func(*base.Module, int32, int32, int32))(m, d+8, l0, g)
	a = m.M
	b = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gG != 1 {
		goto a8
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eR = gI
	goto an
C:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+64)))
	if gq != 0 {
		goto a9
	}
	dK = 65535
ba:
	if uint32(e) <= uint32(dK) {
		goto bb
	}
	K = ag + 24
	ak = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if uint32(e) < uint32(dL) {
		goto bc
	}
	x = ak - 2
f:
	if uint32(x) < uint32(ak) {
		goto bd
	}
	dZ = ag + 68
be:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	bt = gB
	goto n
D:
	if bp&255 != 0 {
		bt = bp
		goto n
	}
	goto C
bf:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(e) < uint32(dv) {
		goto bg
	}
	w = ah - 2
g:
	if uint32(w) < uint32(ah) {
		goto bh
	}
	dJ = l + 44
bi:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	bp = gp
	goto D
am:
	dr = 1
	bl = J + dr
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bl
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(ds+J<<(uint(dr)%32)))))
	if base.B2i32(aN&64512 != 55296)|base.B2i32(uint32(dq) <= uint32(bl)) != 0 {
		e = aN
		goto E
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds+bl<<1))))
	if dt&64512 != 56320 {
		e = aN
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = J + 2
	e = aN<<10&1047552 | dt&1023 + 65536
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l == 0 {
		goto C
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if gd != 0 {
		goto bj
	}
	du = 65535
bk:
	if uint32(du) < uint32(e) {
		goto bf
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(l)))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(gf+int32(uint32(e)>>5)&65534))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ge+(gg+e&63)))))
	bp = gh
	goto D
bj:
	du = 4095
	goto bk
F:
	w = dI + e&15
	goto g
bl:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if gj != 0 {
		goto bm
	}
	dw = 1020
bn:
	dx = dw + int32(uint32(e)>>14)
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(ai) <= uint32(dx) {
		w = ah - 1
		goto g
	}
	dy = 1
	dz = ah - dy
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(aj+dx<<(uint(dy)%32)))))
	dA = gk + int32(uint32(e)>>9)&31
	if uint32(ai) <= uint32(dA) {
		w = dz
		goto g
	}
	bm = int32(uint32(e) >> 4)
	dB = bm & 31
	dC = int32(*(*int16)(unsafe.Add(a, uint32(aj+dA<<1))))
	dD = dC & 65535
	if 0 <= dC {
		goto bo
	}
	dF = ah - 1
	bn = dD&32767 + (bm&24 | int32(uint32(dB)>>3))
	if uint32(ai) <= uint32(bn) {
		w = dF
		goto g
	}
	dG = bm & 7
	dH = dG + bn + 1
	if uint32(ai) <= uint32(dH) {
		w = dF
		goto g
	}
	bo = 1
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(aj+dH<<(uint(bo)%32)))))
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(aj+bn<<(uint(bo)%32)))))
	dI = gm | gn<<(uint(dG<<(uint(bo)%32)+2)%32)&196608
	goto F
bm:
	if uint32(dv) < 4097 {
		goto bl
	}
	dw = 64
	goto bn
bo:
	dE = dD + dB
	if uint32(ai) <= uint32(dE) {
		w = dz
		goto g
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(aj+dE<<1))))
	dI = gl
	goto F
bh:
	dJ = gi + w
	goto bi
a9:
	dK = 4095
	goto ba
bb:
	gr = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(gs+int32(uint32(e)>>5)&65534))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gr+(gt+e&63)))))
	bt = gu
	goto n
G:
	x = dY + e&15
	goto f
bp:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+40)))
	if gw != 0 {
		goto bq
	}
	dM = 1020
br:
	dN = dM + int32(uint32(e)>>14)
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(al) <= uint32(dN) {
		x = ak - 1
		goto f
	}
	dO = 1
	dP = ak - dO
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(am+dN<<(uint(dO)%32)))))
	dQ = gx + int32(uint32(e)>>9)&31
	if uint32(al) <= uint32(dQ) {
		x = dP
		goto f
	}
	bq = int32(uint32(e) >> 4)
	dR = bq & 31
	dS = int32(*(*int16)(unsafe.Add(a, uint32(am+dQ<<1))))
	dT = dS & 65535
	if 0 <= dS {
		goto bs
	}
	dV = ak - 1
	br = dT&32767 + (bq&24 | int32(uint32(dR)>>3))
	if uint32(al) <= uint32(br) {
		x = dV
		goto f
	}
	dW = bq & 7
	dX = dW + br + 1
	if uint32(al) <= uint32(dX) {
		x = dV
		goto f
	}
	bs = 1
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(am+dX<<(uint(bs)%32)))))
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(am+br<<(uint(bs)%32)))))
	dY = gz | gA<<(uint(dW<<(uint(bs)%32)+2)%32)&196608
	goto G
bq:
	if uint32(dL) < 4097 {
		goto bp
	}
	dM = 64
	goto br
bs:
	dU = dT + dR
	if uint32(al) <= uint32(dU) {
		x = dP
		goto f
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(am+dU<<1))))
	dY = gy
	goto G
bd:
	dZ = gv + x
	goto be
B:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+72)))
	d1 = gJ*(p&255) + bu
	gK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(gK) <= uint32(d1) {
		aQ = y
		aR = aK
		aS = aL
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(y)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(gL+d1))))
	switch bv - 253 {
	case 0, 1:
		goto bt
	case 2:
		aQ = y
		aR = aK
		aS = aL
		goto j
	default:
	}
	gO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gO
	hA = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hB
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gP
	d2 = bv - 120
	if uint32(d2&255) < 133 {
		goto bu
	}
	bw = bv
bv:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(d3) < uint32(d4) {
		goto bw
	}
	au = y
	eN = p
	bK = bw
	eO = aK
	eP = aL
bx:
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(au)+75)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(au)+72)))
	eQ = hp + hq*(bK&255)
	hr = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(hr) <= uint32(eQ) {
		goto s
	}
	hs = *(*int32)(unsafe.Add(a, uint32(au)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs+eQ))))
	if ht != 254 {
		goto s
	}
	eW = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(eN)
	hF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = hF
	hu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = hw
	i = base.I32_wrap_i64(eW) & 1
	goto a
a7:
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(p)
	gD = *(*int32)(unsafe.Add(a, uint32(l0)))
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = gE
	i = gD & 1
	goto a
a8:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	y = gH
	goto B
bt:
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(p)
	gM = *(*int32)(unsafe.Add(a, uint32(l0)))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = gN
	i = gM & 1
	goto a
bu:
	bw = d2
	goto bv
bw:
	z = d3
	L = y
	aO = p
	d5 = bw
	d6 = d4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = 1
	bx = z + d7
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bx
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d8+z<<(uint(d7)%32)))))
	if base.B2i32(aP&64512 != 55296)|base.B2i32(uint32(d6) <= uint32(bx)) != 0 {
		c = aP
		goto H
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(d8+bx<<1))))
	if d9&64512 != 56320 {
		c = aP
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z + 2
	c = aP<<10&1047552 | d9&1023 + 65536
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if n != 0 {
		goto bz
	}
bA:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+64)))
	if g2 != 0 {
		goto bB
	}
	eq = 65535
bC:
	if uint32(c) <= uint32(eq) {
		goto bD
	}
	N = L + 24
	aq = *(*int32)(unsafe.Add(a, uint32(N)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	er = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if uint32(c) < uint32(er) {
		goto bE
	}
	B = aq - 2
h:
	if uint32(B) < uint32(aq) {
		goto bF
	}
	eF = L + 68
bG:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	bF = hd
I:
	eG = 255
	bG = d5 & eG
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(C)+72)))
	eH = bG*he + bF&eG
	hf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(hf) <= uint32(eH) {
		aQ = C
		aR = c
		aS = z
		goto j
	}
	hg = *(*int32)(unsafe.Add(a, uint32(C)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(hg+eH))))
	switch bH - 253 {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		aQ = C
		aR = c
		aS = z
		goto j
	default:
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+73)))
	bI = bH - 120
	hm = base.B2i32(uint32(bI&255) < 133)
	if uint32(bI&255) < 133 {
		goto bJ
	}
	at = bH
bK:
	if hm == 0 {
		goto bL
	}
	if uint32(eI) < uint32(bG) {
		goto bM
	}
	eJ = at
bN:
	eK = eJ
bO:
	hn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hn
	hD = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hE
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ho
	bJ = eK
bP:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(eL) < uint32(eM) {
		z = eL
		L = C
		aO = bJ
		d5 = at
		d6 = eM
		goto by
	}
	au = C
	eN = bJ
	bK = at
	eO = c
	eP = z
	goto bx
bz:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if gQ != 0 {
		goto bQ
	}
	ea = 65535
bR:
	if uint32(c) <= uint32(ea) {
		goto bS
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(c) < uint32(eb) {
		goto bT
	}
	A = an - 2
i:
	if uint32(A) < uint32(an) {
		goto bU
	}
	ep = n + 44
bV:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	bB = g1
bW:
	if bB&255 != 0 {
		bF = bB
		goto I
	}
	goto bA
bQ:
	ea = 4095
	goto bR
bS:
	gR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(n)))
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(gS+int32(uint32(c)>>5)&65534))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gR+(gT+c&63)))))
	bB = gU
	goto bW
J:
	A = eo + c&15
	goto i
bX:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if gW != 0 {
		goto bY
	}
	ec = 1020
bZ:
	ed = ec + int32(uint32(c)>>14)
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(ao) <= uint32(ed) {
		A = an - 1
		goto i
	}
	ee = 1
	ef = an - ee
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(ap+ed<<(uint(ee)%32)))))
	eg = gX + int32(uint32(c)>>9)&31
	if uint32(ao) <= uint32(eg) {
		A = ef
		goto i
	}
	by = int32(uint32(c) >> 4)
	eh = by & 31
	ei = int32(*(*int16)(unsafe.Add(a, uint32(ap+eg<<1))))
	ej = ei & 65535
	if 0 <= ei {
		goto b0
	}
	el = an - 1
	bz = ej&32767 + (by&24 | int32(uint32(eh)>>3))
	if uint32(ao) <= uint32(bz) {
		A = el
		goto i
	}
	em = by & 7
	en = em + bz + 1
	if uint32(ao) <= uint32(en) {
		A = el
		goto i
	}
	bA = 1
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(ap+en<<(uint(bA)%32)))))
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+bz<<(uint(bA)%32)))))
	eo = gZ | g0<<(uint(em<<(uint(bA)%32)+2)%32)&196608
	goto J
bY:
	if uint32(eb) < 4097 {
		goto bX
	}
	ec = 64
	goto bZ
b0:
	ek = ej + eh
	if uint32(ao) <= uint32(ek) {
		A = ef
		goto i
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(ap+ek<<1))))
	eo = gY
	goto J
bU:
	ep = gV + A
	goto bV
bB:
	eq = 4095
	goto bC
bD:
	g3 = *(*int32)(unsafe.Add(a, uint32(L)+36))
	g4 = *(*int32)(unsafe.Add(a, uint32(L)+24))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(g4+int32(uint32(c)>>5)&65534))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+(g5+c&63)))))
	bF = g6
	goto I
K:
	B = eE + c&15
	goto h
b1:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+40)))
	if g8 != 0 {
		goto b2
	}
	es = 1020
b3:
	et = es + int32(uint32(c)>>14)
	ar = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(ar) <= uint32(et) {
		B = aq - 1
		goto h
	}
	eu = 1
	ev = aq - eu
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(as+et<<(uint(eu)%32)))))
	ew = g9 + int32(uint32(c)>>9)&31
	if uint32(ar) <= uint32(ew) {
		B = ev
		goto h
	}
	bC = int32(uint32(c) >> 4)
	ex = bC & 31
	ey = int32(*(*int16)(unsafe.Add(a, uint32(as+ew<<1))))
	ez = ey & 65535
	if 0 <= ey {
		goto b4
	}
	eB = aq - 1
	bD = ez&32767 + (bC&24 | int32(uint32(ex)>>3))
	if uint32(ar) <= uint32(bD) {
		B = eB
		goto h
	}
	eC = bC & 7
	eD = eC + bD + 1
	if uint32(ar) <= uint32(eD) {
		B = eB
		goto h
	}
	bE = 1
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(as+eD<<(uint(bE)%32)))))
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(as+bD<<(uint(bE)%32)))))
	eE = hb | hc<<(uint(eC<<(uint(bE)%32)+2)%32)&196608
	goto K
b2:
	if uint32(er) < 4097 {
		goto b1
	}
	es = 64
	goto b3
b4:
	eA = ez + ex
	if uint32(ar) <= uint32(eA) {
		B = ev
		goto h
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(as+eA<<1))))
	eE = ha
	goto K
bF:
	eF = g7 + B
	goto bG
bI:
	eV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eV
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(aO)
	hC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = hC
	hj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = hl
	i = base.I32_wrap_i64(eV) & 1
	goto a
bH:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = hi
	i = hh & 1
	goto a
bJ:
	at = bI
	goto bK
bL:
	if uint32(eI) < uint32(bG) {
		bJ = aO
		goto bP
	}
	eK = at
	goto bO
bM:
	eJ = aO
	goto bN
Y:
	eT = -1
	goto Z
aa:
	eU = eT
	goto ab
}
func Fn513(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eO, d, F, eP, eQ, ax, p, C, Q, eR, bH, eS, aS, ay, bI int32
	var R, az, bJ, bK, aA, S, bL, G, aT, bM, aB, aC, bN, H, T, bO int32
	var aU, aV, bP, eT, eU, eV, I, bQ, bR, aW, bS, aD, bT, f, U, k int32
	var eW, bU, eX, eY, eZ, e0, e1, bV, V, e2, bW, e3, bX, bY, W, bZ int32
	var b0, X, e4, b1, aX, b2, b3, b4, b5, e5, b6, aY, b7, b8, aZ, e6 int32
	var e7, b9, q, ca, e8, e9, a0, fa, cb, fb, fc, fd, fe, J, Y, ff int32
	var cc, fg, cd, ce, Z, cf, cg, aa, fh, ch, a1, ci, cj, ck, cl, fi int32
	var cm, a2, cn, co, a3, fj, fk, cp, r, cq, fl, a4, ab, fm, fn, a5 int32
	var fo, fp, cr, fq, fr, fs, ft, a6, cs, a7, ct, aE, cu, a8, cv, cw int32
	var cx, cy, aF, cz, aG, aH, a9, fu, cA, fv, cB, fw, cC, fx, ba, cD int32
	var aI, cE, fy, cF, cG, cH, cI, fz, fA, fB, cJ, cK, cL, s, cM, D int32
	var cN, aJ, aK, g, j, fC, cO, fD, fE, fF, fG, fH, ac, fI, cP, fJ int32
	var cQ, cR, ad, cS, cT, ae, fK, cU, bb, cV, cW, cX, cY, fL, cZ, bc int32
	var c0, c1, bd, fM, fN, c2, t, c3, fO, aL, fP, c4, fQ, fR, fS, fT int32
	var fU, K, af, fV, c5, fW, c6, c7, ag, c8, c9, ah, fX, da, be, db int32
	var dc, dd, de, fY, df, bf, dg, dh, bg, fZ, f0, di, u, dj, f1, o int32
	var L, dk, dl, bh, dm, aM, dn, e, ai, l, f2, do, f3, f4, f5, f6 int32
	var aj, f7, dp, f8, dq, dr, ak, ds, dt, al, f9, du, bi, dv, dw, dx int32
	var dy, ga, dz, bj, dA, dB, bk, gb, gc, dC, v, dD, gd, bl, ge, dE int32
	var gf, gg, gh, gi, N, am, gj, dF, gk, dG, dH, an, dI, dJ, ao, gl int32
	var dK, bm, dL, dM, dN, dO, gm, dP, bn, dQ, dR, bo, gn, gp, dS, w int32
	var dT, gq, bp, bq, dU, gr, gs, gt, gu, gv, gw, gx, x, gy, dV, gz int32
	var gA, br, gB, gC, gD, gE, dW, bs, dX, dY, dZ, y, O, aN, d0, d1 int32
	var bt, d2, aO, d3, c, n, gF, d4, gG, gH, gI, gJ, ap, gK, d5, gL int32
	var d6, d7, aq, d8, d9, ar, gM, ea, bu, eb, ec, ed, ee, gN, ef, bv int32
	var eg, eh, bw, gO, gP, ei, z, ej, gQ, bx, gR, ek, gS, gT, gU, gV int32
	var P, as, gW, el, gX, em, en, at, eo, ep, au, gY, eq, by, er, es int32
	var et, eu, gZ, ev, bz, ew, ex, bA, g0, g1, ey, A, ez, g2, bB, eA int32
	var bC, B, g3, eB, g4, g5, av, g6, g7, g8, g9, ha, eC, bD, eD, eE int32
	var eF, hb, hc, bE, bF, eG, eH, bG, aw, eI, eJ, eK, hd, he, eL, hf int32
	var hg, hh, hi, hj, hk, hl, aP, aQ, aR, hm, h, i int32
	var hn, ho, eM, hp, hq, hr, eN, hs int64
	E = 0
	eO = m.G0
	d = eO - 48
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if F == E {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	if p == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if uint32(Q) <= uint32(C) {
		aU = C
		aV = E
		goto o
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 65535 < uint32(eR) {
		goto O
	}
	bH = 1
P:
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eS&1 != 0 {
		goto Q
	}
	aS = 0
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bI = 1
	R = C + bI
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = R
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay+C<<(uint(bI)%32)))))
	if base.B2i32(az&64512 != 55296)|base.B2i32(uint32(Q) <= uint32(R)) != 0 {
		aA = R
		S = az
		goto p
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ay+R<<1))))
	if bJ&64512 != 56320 {
		aA = R
		S = az
		goto p
	}
	bK = C + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = bK
	aA = bK
	S = az<<10&1047552 | bJ&1023 + 65536
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	if aS == p {
		goto k
	}
	if uint32(Q) <= uint32(aA) {
		aU = C
		aV = S
		goto o
	}
	if 65535 < uint32(S) {
		goto S
	}
	bL = 1
T:
	G = aA
	aT = bL + aS
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 1
	aB = G + bM
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(ay+G<<(uint(bM)%32)))))
	if base.B2i32(aC&64512 != 55296)|base.B2i32(uint32(Q) <= uint32(aB)) != 0 {
		H = aB
		T = aC
		goto q
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(ay+aB<<1))))
	if bN&64512 != 56320 {
		H = aB
		T = aC
		goto q
	}
	H = G + 2
	T = aC<<10&1047552 | bN&1023 + 65536
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	if aT == p {
		goto V
	}
	if 65535 < uint32(T) {
		goto W
	}
	bO = 1
X:
	if uint32(H) < uint32(Q) {
		G = H
		aT = bO + aT
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = H
	aU = G
	aV = T
o:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l1))) = bP
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+76)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(eU)
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	h = eV
	i = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = d + 48
	m.StepsLeft = b
	return
r:
	h = l1
	i = 0
	goto a
s:
	s = l1 - -64
	cM = cJ
	D = cK
	cN = cL
	aJ = F
	aK = E
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if j != 0 {
		goto Z
	}
aa:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+64)))
	if fP != 0 {
		goto ab
	}
	c4 = 65535
ac:
	if uint32(g) <= uint32(c4) {
		goto ad
	}
	if 1114112 <= uint32(g) {
		goto ae
	}
	K = D + 24
	af = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if uint32(g) < uint32(c5) {
		goto af
	}
	u = af - 2
b:
	if uint32(u) < uint32(af) {
		goto ag
	}
	dj = D + 68
ah:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	o = f1
l:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if uint32(L) < uint32(dk) {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
t:
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	h = hl
	i = 1
	goto a
k:
	cs = 0
	a7 = F - base.B2i32(F != cs)
	if uint32(a7) < 536870912 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if uint32(I) < uint32(bQ) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if e1 != 0 {
		goto am
	}
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = bV
	h = 0
	i = bV
	goto a
N:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eP == 0 {
		goto ak
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	cJ = E
	cK = eQ
	cL = E
	goto s
O:
	bH = 2
	goto P
Q:
	aS = bH
	goto R
S:
	bL = 2
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = H
	goto k
W:
	bO = 2
	goto X
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+72)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+74)))
	a5 = fm*fn + a4&255
	fo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(fo) <= uint32(a5) {
		goto an
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	fq = *(*int32)(unsafe.Add(a, uint32(ab)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+a5))))
	if 2 <= uint32((fr+3)&255) {
		a6 = cr
		goto u
	}
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(fs)
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = ft
	i = cr & 1
	goto a
v:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(U)+64)))
	if fa != 0 {
		goto ao
	}
	cb = 65535
ap:
	if uint32(f) <= uint32(cb) {
		goto aq
	}
	J = U + 24
	Y = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if uint32(f) < uint32(cc) {
		goto ar
	}
	r = Y - 2
c:
	if uint32(r) < uint32(Y) {
		goto as
	}
	cq = U + 68
at:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	a4 = fl
	goto m
w:
	if a0&255 != 0 {
		a4 = a0
		goto m
	}
	goto v
am:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(e9)
	h = l1
	i = E
	goto a
au:
	V = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(f) < uint32(bW) {
		goto av
	}
	q = V - 2
d:
	if uint32(q) < uint32(V) {
		goto aw
	}
	ca = k + 44
ax:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	a0 = e8
	goto w
al:
	bR = 1
	aW = I + bR
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = aW
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bS+I<<(uint(bR)%32)))))
	if base.B2i32(aD&64512 != 55296)|base.B2i32(uint32(bQ) <= uint32(aW)) != 0 {
		f = aD
		goto x
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS+aW<<1))))
	if bT&64512 != 56320 {
		f = aD
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = I + 2
	f = aD<<10&1047552 | bT&1023 + 65536
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if k == 0 {
		goto v
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if eW != 0 {
		goto ay
	}
	bU = 65535
az:
	if uint32(bU) < uint32(f) {
		goto au
	}
	eX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(eY+int32(uint32(f)>>5)&65534))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eX+(eZ+f&63)))))
	a0 = e0
	goto w
ay:
	bU = 4095
	goto az
y:
	q = b9 + f&15
	goto d
aA:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if e3 != 0 {
		goto aB
	}
	bX = 1020
aC:
	bY = bX + int32(uint32(f)>>14)
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(W) <= uint32(bY) {
		q = V - 1
		goto d
	}
	bZ = 1
	b0 = V - bZ
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(X+bY<<(uint(bZ)%32)))))
	b1 = e4 + int32(uint32(f)>>9)&31
	if uint32(W) <= uint32(b1) {
		q = b0
		goto d
	}
	aX = int32(uint32(f) >> 4)
	b2 = aX & 31
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(X+b1<<1))))
	b4 = b3 & 65535
	if 0 <= b3 {
		goto aD
	}
	b6 = V - 1
	aY = b4&32767 + (aX&24 | int32(uint32(b2)>>3))
	if uint32(W) <= uint32(aY) {
		q = b6
		goto d
	}
	b7 = aX & 7
	b8 = b7 + aY + 1
	if uint32(W) <= uint32(b8) {
		q = b6
		goto d
	}
	aZ = 1
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(X+b8<<(uint(aZ)%32)))))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(X+aY<<(uint(aZ)%32)))))
	b9 = e6 | e7<<(uint(b7<<(uint(aZ)%32)+2)%32)&196608
	goto y
aB:
	if uint32(bW) < 4097 {
		goto aA
	}
	bX = 64
	goto aC
aD:
	b5 = b4 + b2
	if uint32(W) <= uint32(b5) {
		q = b0
		goto d
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(X+b5<<1))))
	b9 = e5
	goto y
aw:
	ca = e2 + q
	goto ax
ao:
	cb = 4095
	goto ap
aq:
	fb = *(*int32)(unsafe.Add(a, uint32(U)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+24))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(fc+int32(uint32(f)>>5)&65534))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fb+(fd+f&63)))))
	a4 = fe
	goto m
z:
	r = cp + f&15
	goto c
aE:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+40)))
	if fg != 0 {
		goto aF
	}
	cd = 1020
aG:
	ce = cd + int32(uint32(f)>>14)
	Z = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(Z) <= uint32(ce) {
		r = Y - 1
		goto c
	}
	cf = 1
	cg = Y - cf
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(aa+ce<<(uint(cf)%32)))))
	ch = fh + int32(uint32(f)>>9)&31
	if uint32(Z) <= uint32(ch) {
		r = cg
		goto c
	}
	a1 = int32(uint32(f) >> 4)
	ci = a1 & 31
	cj = int32(*(*int16)(unsafe.Add(a, uint32(aa+ch<<1))))
	ck = cj & 65535
	if 0 <= cj {
		goto aH
	}
	cm = Y - 1
	a2 = ck&32767 + (a1&24 | int32(uint32(ci)>>3))
	if uint32(Z) <= uint32(a2) {
		r = cm
		goto c
	}
	cn = a1 & 7
	co = cn + a2 + 1
	if uint32(Z) <= uint32(co) {
		r = cm
		goto c
	}
	a3 = 1
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(aa+co<<(uint(a3)%32)))))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(aa+a2<<(uint(a3)%32)))))
	cp = fj | fk<<(uint(cn<<(uint(a3)%32)+2)%32)&196608
	goto z
aF:
	if uint32(cc) < 4097 {
		goto aE
	}
	cd = 64
	goto aG
aH:
	cl = ck + ci
	if uint32(Z) <= uint32(cl) {
		r = cg
		goto c
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(aa+cl<<1))))
	cp = fi
	goto z
as:
	cq = ff + r
	goto at
u:
	if a6 == 1 {
		cJ = a6
		cK = ab
		cL = a5
		goto s
	}
	goto r
an:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = fp
	goto u
aI:
	m.StepsLeft = b - 1
	Fn193(m, 4, ct)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if F != 1 {
		goto aJ
	}
	cG = cs
	cH = 4
	cI = 0
aK:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if fz != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cI
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = cH
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = cG
	fA = *(*int32)(unsafe.Add(a, uint32(l1)))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = fB
	i = fA & 1
	goto a
aJ:
	ct = a7 << 2
	m.StepsLeft = b - 1
	aE = Fn1061(m, ct)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto aI
	}
	cu = 1073741823
	a8 = F + cu
	cv = 3
	cw = a8 & cv
	cx = 0
	cy = a8 & cu
	if uint32(cv) <= uint32(cy-1) {
		goto aN
	}
	cD = cx
aO:
	aI = cD << 2
	cE = cw
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aI+(ax+4))))
	*(*int32)(unsafe.Add(a, uint32(aI+aE))) = fy - p
	cF = cE - 1
	if cF != 0 {
		aI = aI + 4
		cE = cF
		goto aP
	}
aQ:
	cG = a7
	cH = aE
	cI = cy
	goto aK
aN:
	aF = 0
	cz = cx
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = aF + aE
	aH = aF + ax
	a9 = 4
	fu = *(*int32)(unsafe.Add(a, uint32(aH+a9)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = fu - p
	cA = 8
	fv = *(*int32)(unsafe.Add(a, uint32(aH+cA)))
	*(*int32)(unsafe.Add(a, uint32(aG+a9))) = fv - p
	cB = 12
	fw = *(*int32)(unsafe.Add(a, uint32(aH+cB)))
	*(*int32)(unsafe.Add(a, uint32(aG+cA))) = fw - p
	cC = 16
	fx = *(*int32)(unsafe.Add(a, uint32(aH+cC)))
	*(*int32)(unsafe.Add(a, uint32(aG+cB))) = fx - p
	ba = cz + a9
	if a8&1073741820 != ba {
		aF = aF + cC
		cz = ba
		goto aR
	}
	if cw == 0 {
		goto aQ
	}
	cD = ba
	goto aO
aL:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto aM
Z:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if fC != 0 {
		goto aS
	}
	cO = 65535
aT:
	if uint32(g) <= uint32(cO) {
		goto aU
	}
	if 1114112 <= uint32(g) {
		goto aV
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(g) < uint32(cP) {
		goto aW
	}
	t = ac - 2
e:
	if uint32(t) < uint32(ac) {
		goto aX
	}
	c3 = j + 44
aY:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	aL = fO
A:
	if aL&255 != 0 {
		o = aL
		goto l
	}
	goto aa
aS:
	cO = 4095
	goto aT
aU:
	fD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(j)))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE+int32(uint32(g)>>5)&134217726))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fD+(fF+g&63)))))
	aL = fG
	goto A
aV:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	aL = fH
	goto A
B:
	t = c2 + g&15
	goto e
aZ:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if fJ != 0 {
		goto a0
	}
	cQ = 1020
a1:
	cR = cQ + int32(uint32(g)>>14)
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ad) <= uint32(cR) {
		t = ac - 1
		goto e
	}
	cS = 1
	cT = ac - cS
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(ae+cR<<(uint(cS)%32)))))
	cU = fK + int32(uint32(g)>>9)&31
	if uint32(ad) <= uint32(cU) {
		t = cT
		goto e
	}
	bb = int32(uint32(g) >> 4)
	cV = bb & 31
	cW = int32(*(*int16)(unsafe.Add(a, uint32(ae+cU<<1))))
	cX = cW & 65535
	if 0 <= cW {
		goto a2
	}
	cZ = ac - 1
	bc = cX&32767 + (bb&24 | int32(uint32(cV)>>3))
	if uint32(ad) <= uint32(bc) {
		t = cZ
		goto e
	}
	c0 = bb & 7
	c1 = c0 + bc + 1
	if uint32(ad) <= uint32(c1) {
		t = cZ
		goto e
	}
	bd = 1
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(ae+c1<<(uint(bd)%32)))))
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(ae+bc<<(uint(bd)%32)))))
	c2 = fM | fN<<(uint(c0<<(uint(bd)%32)+2)%32)&196608
	goto B
a0:
	if uint32(cP) < 4097 {
		goto aZ
	}
	cQ = 64
	goto a1
a2:
	cY = cX + cV
	if uint32(ad) <= uint32(cY) {
		t = cT
		goto e
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(ae+cY<<1))))
	c2 = fL
	goto B
aX:
	c3 = fI + t
	goto aY
ab:
	c4 = 4095
	goto ac
ad:
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+24))
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(fR+int32(uint32(g)>>5)&134217726))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+(fS+g&63)))))
	o = fT
	goto l
ae:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+68)))
	o = fU
	goto l
C:
	u = di + g&15
	goto b
a3:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+40)))
	if fW != 0 {
		goto a4
	}
	c6 = 1020
a5:
	c7 = c6 + int32(uint32(g)>>14)
	ag = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(ag) <= uint32(c7) {
		u = af - 1
		goto b
	}
	c8 = 1
	c9 = af - c8
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(ah+c7<<(uint(c8)%32)))))
	da = fX + int32(uint32(g)>>9)&31
	if uint32(ag) <= uint32(da) {
		u = c9
		goto b
	}
	be = int32(uint32(g) >> 4)
	db = be & 31
	dc = int32(*(*int16)(unsafe.Add(a, uint32(ah+da<<1))))
	dd = dc & 65535
	if 0 <= dc {
		goto a6
	}
	df = af - 1
	bf = dd&32767 + (be&24 | int32(uint32(db)>>3))
	if uint32(ag) <= uint32(bf) {
		u = df
		goto b
	}
	dg = be & 7
	dh = dg + bf + 1
	if uint32(ag) <= uint32(dh) {
		u = df
		goto b
	}
	bg = 1
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(ah+dh<<(uint(bg)%32)))))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(ah+bf<<(uint(bg)%32)))))
	di = fZ | f0<<(uint(dg<<(uint(bg)%32)+2)%32)&196608
	goto C
a4:
	if uint32(c5) < 4097 {
		goto a3
	}
	c6 = 64
	goto a5
a6:
	de = dd + db
	if uint32(ag) <= uint32(de) {
		u = c9
		goto b
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(ah+de<<1))))
	di = fY
	goto C
ag:
	dj = fV + u
	goto ah
j:
	hm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hm&1 != 0 {
		cM = e
		D = aP
		cN = L
		aJ = aQ
		aK = aR
		goto Y
	}
	goto r
n:
	bq = bp & 255
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+76)))
	if bq != gr {
		x = dU
		goto D
	}
	if bq != o&255 {
		goto a7
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	m.T0[gu].(func(*base.Module, int32, int32, int32))(m, d+8, l1, g)
	a = m.M
	b = m.StepsLeft
	gv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gv != 1 {
		goto a8
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = gx
	i = 1
	goto a
E:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+64)))
	if ge != 0 {
		goto a9
	}
	dE = 65535
ba:
	if uint32(e) <= uint32(dE) {
		goto bb
	}
	N = ai + 24
	am = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if uint32(e) < uint32(dF) {
		goto bc
	}
	w = am - 2
f:
	if uint32(w) < uint32(am) {
		goto bd
	}
	dT = ai + 68
be:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	bp = gq
	goto n
F:
	if bl&255 != 0 {
		bp = bl
		goto n
	}
	goto E
bf:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(e) < uint32(dp) {
		goto bg
	}
	v = aj - 2
g:
	if uint32(v) < uint32(aj) {
		goto bh
	}
	dD = l + 44
bi:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	bl = gd
	goto F
ai:
	dl = 1
	bh = L + dl
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = bh
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(dm+L<<(uint(dl)%32)))))
	if base.B2i32(aM&64512 != 55296)|base.B2i32(uint32(dk) <= uint32(bh)) != 0 {
		e = aM
		goto G
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(dm+bh<<1))))
	if dn&64512 != 56320 {
		e = aM
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = L + 2
	e = aM<<10&1047552 | dn&1023 + 65536
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if l == 0 {
		goto E
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if f2 != 0 {
		goto bj
	}
	do = 65535
bk:
	if uint32(do) < uint32(e) {
		goto bf
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(f4+int32(uint32(e)>>5)&65534))))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f3+(f5+e&63)))))
	bl = f6
	goto F
bj:
	do = 4095
	goto bk
H:
	v = dC + e&15
	goto g
bl:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if f8 != 0 {
		goto bm
	}
	dq = 1020
bn:
	dr = dq + int32(uint32(e)>>14)
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(ak) <= uint32(dr) {
		v = aj - 1
		goto g
	}
	ds = 1
	dt = aj - ds
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(al+dr<<(uint(ds)%32)))))
	du = f9 + int32(uint32(e)>>9)&31
	if uint32(ak) <= uint32(du) {
		v = dt
		goto g
	}
	bi = int32(uint32(e) >> 4)
	dv = bi & 31
	dw = int32(*(*int16)(unsafe.Add(a, uint32(al+du<<1))))
	dx = dw & 65535
	if 0 <= dw {
		goto bo
	}
	dz = aj - 1
	bj = dx&32767 + (bi&24 | int32(uint32(dv)>>3))
	if uint32(ak) <= uint32(bj) {
		v = dz
		goto g
	}
	dA = bi & 7
	dB = dA + bj + 1
	if uint32(ak) <= uint32(dB) {
		v = dz
		goto g
	}
	bk = 1
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(al+dB<<(uint(bk)%32)))))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(al+bj<<(uint(bk)%32)))))
	dC = gb | gc<<(uint(dA<<(uint(bk)%32)+2)%32)&196608
	goto H
bm:
	if uint32(dp) < 4097 {
		goto bl
	}
	dq = 64
	goto bn
bo:
	dy = dx + dv
	if uint32(ak) <= uint32(dy) {
		v = dt
		goto g
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(al+dy<<1))))
	dC = ga
	goto H
bh:
	dD = f7 + v
	goto bi
a9:
	dE = 4095
	goto ba
bb:
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(gg+int32(uint32(e)>>5)&65534))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gf+(gh+e&63)))))
	bp = gi
	goto n
I:
	w = dS + e&15
	goto f
bp:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+40)))
	if gk != 0 {
		goto bq
	}
	dG = 1020
br:
	dH = dG + int32(uint32(e)>>14)
	an = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(an) <= uint32(dH) {
		w = am - 1
		goto f
	}
	dI = 1
	dJ = am - dI
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(ao+dH<<(uint(dI)%32)))))
	dK = gl + int32(uint32(e)>>9)&31
	if uint32(an) <= uint32(dK) {
		w = dJ
		goto f
	}
	bm = int32(uint32(e) >> 4)
	dL = bm & 31
	dM = int32(*(*int16)(unsafe.Add(a, uint32(ao+dK<<1))))
	dN = dM & 65535
	if 0 <= dM {
		goto bs
	}
	dP = am - 1
	bn = dN&32767 + (bm&24 | int32(uint32(dL)>>3))
	if uint32(an) <= uint32(bn) {
		w = dP
		goto f
	}
	dQ = bm & 7
	dR = dQ + bn + 1
	if uint32(an) <= uint32(dR) {
		w = dP
		goto f
	}
	bo = 1
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(ao+dR<<(uint(bo)%32)))))
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(ao+bn<<(uint(bo)%32)))))
	dS = gn | gp<<(uint(dQ<<(uint(bo)%32)+2)%32)&196608
	goto I
bq:
	if uint32(dF) < 4097 {
		goto bp
	}
	dG = 64
	goto br
bs:
	dO = dN + dL
	if uint32(an) <= uint32(dO) {
		w = dJ
		goto f
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(ao+dO<<1))))
	dS = gm
	goto I
bd:
	dT = gj + w
	goto be
D:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+72)))
	dV = gy*(o&255) + bq
	gz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(gz) <= uint32(dV) {
		aP = x
		aQ = aJ
		aR = aK
		goto j
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(gA+dV))))
	switch br - 253 {
	case 0, 1:
		goto bt
	case 2:
		aP = x
		aQ = aJ
		aR = aK
		goto j
	default:
	}
	gD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gD
	hn = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ho
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gE
	dW = br - 120
	if uint32(dW&255) < 133 {
		goto bu
	}
	bs = br
bv:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if uint32(dX) < uint32(dY) {
		goto bw
	}
	bG = bs
	aw = x
	eI = o
	eJ = aJ
	eK = aK
bx:
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+75)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+72)))
	eL = hd + he*(bG&255)
	hf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if uint32(hf) <= uint32(eL) {
		goto t
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aw)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+eL))))
	if hh != 254 {
		goto t
	}
	eN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = eN
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(eI)
	hs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = hs
	hi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = hk
	i = base.I32_wrap_i64(eN) & 1
	goto a
a7:
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(o)
	gs = *(*int32)(unsafe.Add(a, uint32(l1)))
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = gt
	i = gs & 1
	goto a
a8:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	x = gw
	goto D
bt:
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(o)
	gB = *(*int32)(unsafe.Add(a, uint32(l1)))
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = gC
	i = gB & 1
	goto a
bu:
	bs = dW
	goto bv
bw:
	dZ = bs
	y = dX
	O = x
	aN = o
	d0 = dY
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 1
	bt = y + d1
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = bt
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d2+y<<(uint(d1)%32)))))
	if base.B2i32(aO&64512 != 55296)|base.B2i32(uint32(d0) <= uint32(bt)) != 0 {
		c = aO
		goto J
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2+bt<<1))))
	if d3&64512 != 56320 {
		c = aO
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = y + 2
	c = aO<<10&1047552 | d3&1023 + 65536
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if n != 0 {
		goto bz
	}
bA:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+64)))
	if gR != 0 {
		goto bB
	}
	ek = 65535
bC:
	if uint32(c) <= uint32(ek) {
		goto bD
	}
	P = O + 24
	as = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	el = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if uint32(c) < uint32(el) {
		goto bE
	}
	A = as - 2
h:
	if uint32(A) < uint32(as) {
		goto bF
	}
	ez = O + 68
bG:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	bB = g2
K:
	eA = 255
	bC = dZ & eA
	B = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+72)))
	eB = bC*g3 + bB&eA
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(g4) <= uint32(eB) {
		aP = B
		aQ = c
		aR = y
		goto j
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(B)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g5+eB))))
	switch av - 253 {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		aP = B
		aQ = c
		aR = y
		goto j
	default:
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+73)))
	bD = av - 120
	if 133 <= uint32(bD&255) {
		goto bJ
	}
	if uint32(eC) < uint32(bC) {
		goto bK
	}
	eD = bD
bL:
	eE = bD
	eF = eD
bM:
	hb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hb
	hq = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hr
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hc
	bE = eE
	bF = eF
bN:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if uint32(eG) < uint32(eH) {
		dZ = bE
		y = eG
		O = B
		aN = bF
		d0 = eH
		goto by
	}
	bG = bE
	aw = B
	eI = bF
	eJ = c
	eK = y
	goto bx
bz:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if gF != 0 {
		goto bO
	}
	d4 = 65535
bP:
	if uint32(c) <= uint32(d4) {
		goto bQ
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(c) < uint32(d5) {
		goto bR
	}
	z = ap - 2
i:
	if uint32(z) < uint32(ap) {
		goto bS
	}
	ej = n + 44
bT:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	bx = gQ
bU:
	if bx&255 != 0 {
		bB = bx
		goto K
	}
	goto bA
bO:
	d4 = 4095
	goto bP
bQ:
	gG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(gH+int32(uint32(c)>>5)&65534))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gG+(gI+c&63)))))
	bx = gJ
	goto bU
L:
	z = ei + c&15
	goto i
bV:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if gL != 0 {
		goto bW
	}
	d6 = 1020
bX:
	d7 = d6 + int32(uint32(c)>>14)
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(aq) <= uint32(d7) {
		z = ap - 1
		goto i
	}
	d8 = 1
	d9 = ap - d8
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(ar+d7<<(uint(d8)%32)))))
	ea = gM + int32(uint32(c)>>9)&31
	if uint32(aq) <= uint32(ea) {
		z = d9
		goto i
	}
	bu = int32(uint32(c) >> 4)
	eb = bu & 31
	ec = int32(*(*int16)(unsafe.Add(a, uint32(ar+ea<<1))))
	ed = ec & 65535
	if 0 <= ec {
		goto bY
	}
	ef = ap - 1
	bv = ed&32767 + (bu&24 | int32(uint32(eb)>>3))
	if uint32(aq) <= uint32(bv) {
		z = ef
		goto i
	}
	eg = bu & 7
	eh = eg + bv + 1
	if uint32(aq) <= uint32(eh) {
		z = ef
		goto i
	}
	bw = 1
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(ar+eh<<(uint(bw)%32)))))
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(ar+bv<<(uint(bw)%32)))))
	ei = gO | gP<<(uint(eg<<(uint(bw)%32)+2)%32)&196608
	goto L
bW:
	if uint32(d5) < 4097 {
		goto bV
	}
	d6 = 64
	goto bX
bY:
	ee = ed + eb
	if uint32(aq) <= uint32(ee) {
		z = d9
		goto i
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(ar+ee<<1))))
	ei = gN
	goto L
bS:
	ej = gK + z
	goto bT
bB:
	ek = 4095
	goto bC
bD:
	gS = *(*int32)(unsafe.Add(a, uint32(O)+36))
	gT = *(*int32)(unsafe.Add(a, uint32(O)+24))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(gT+int32(uint32(c)>>5)&65534))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gS+(gU+c&63)))))
	bB = gV
	goto K
M:
	A = ey + c&15
	goto h
bZ:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(P)+40)))
	if gX != 0 {
		goto b0
	}
	em = 1020
b1:
	en = em + int32(uint32(c)>>14)
	at = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(at) <= uint32(en) {
		A = as - 1
		goto h
	}
	eo = 1
	ep = as - eo
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(au+en<<(uint(eo)%32)))))
	eq = gY + int32(uint32(c)>>9)&31
	if uint32(at) <= uint32(eq) {
		A = ep
		goto h
	}
	by = int32(uint32(c) >> 4)
	er = by & 31
	es = int32(*(*int16)(unsafe.Add(a, uint32(au+eq<<1))))
	et = es & 65535
	if 0 <= es {
		goto b2
	}
	ev = as - 1
	bz = et&32767 + (by&24 | int32(uint32(er)>>3))
	if uint32(at) <= uint32(bz) {
		A = ev
		goto h
	}
	ew = by & 7
	ex = ew + bz + 1
	if uint32(at) <= uint32(ex) {
		A = ev
		goto h
	}
	bA = 1
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(au+ex<<(uint(bA)%32)))))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(au+bz<<(uint(bA)%32)))))
	ey = g0 | g1<<(uint(ew<<(uint(bA)%32)+2)%32)&196608
	goto M
b0:
	if uint32(el) < 4097 {
		goto bZ
	}
	em = 64
	goto b1
b2:
	eu = et + er
	if uint32(at) <= uint32(eu) {
		A = ep
		goto h
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(au+eu<<1))))
	ey = gZ
	goto M
bF:
	ez = gW + A
	goto bG
bI:
	eM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = eM
	*(*uint8)(unsafe.Add(a, uint32(l1)+92)) = uint8(aN)
	hp = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s))) = hp
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = ha
	i = base.I32_wrap_i64(eM) & 1
	goto a
bH:
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = g7
	i = g6 & 1
	goto a
bJ:
	if uint32(eC) < uint32(bC) {
		bE = av
		bF = aN
		goto bN
	}
	eE = av
	eF = av
	goto bM
bK:
	eD = aN
	goto bL
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cj, c, ck, aw, u, cl, ax, cm, cn, co, ay, cp, az, D, cq int32
	var cr, aA, cs, ct, cu, cv, cw, cx, aB, cy, aC, f, E, cz, cA, cB int32
	var cC, aD, cD, aE, l, cE, aF, aG, v, aH, cF, cG, cH, cI, cJ, aI int32
	var aJ, aK, cK, cL, cM, cN, ae, cO, aL, aM, af, aN, cP, cQ, cR, cS int32
	var cT, aO, aP, aQ, aR, cU, cV, cW, cX, ag, cY, cZ, c0, c1, aS, c2 int32
	var aT, d, S, c3, c4, c5, c6, aU, c7, aV, g, aW, c8, c9, da, db int32
	var dc, aX, aY, aZ, dd, de, df, dg, dh, a0, a1, a2, di, dj, a3, dk int32
	var a4, i, T, dl, dm, dn, do, a5, dp, a6, F, a7, dq, dr, ds, dt int32
	var du, a8, a9, dv, dw, dx, dy, ba, dz, dA, dB, dC, dD, bb, U, bc int32
	var bd, dE, dF, dG, dH, dI, be, bf, bg, dJ, dK, bh, dL, bi, j, V int32
	var dM, dN, dO, dP, bj, dQ, bk, G, bl, dR, dS, dT, dU, dV, bm, bn int32
	var dW, dX, dY, dZ, w, x, y, W, X, z, Y, k, p, n, H, I int32
	var J, d0, d1, d2, d3, bo, d4, bp, h, K, bq, d5, d6, d7, d8, br int32
	var d9, ah, L, bs, ea, eb, ec, ed, ee, bt, bu, e, ef, bv, bw, q int32
	var A, t, bx, by, bz, bA, bB, bC, bD, B, bE, ai, bF, bG, aj, ak int32
	var al, am, bH, eg, eh, ei, ej, o, ek, bI, an, bJ, bK, bL, bM, el int32
	var em, bN, ao, bO, bP, Z, bQ, ap, N, aa, ab, en, eo, bR, bS, bT int32
	var ep, O, eq, er, ac, bU, es, bV, aq, ad, bW, et, bX, bY, bZ, b0 int32
	var eu, ev, ew, ex, ey, b1, ez, b2, C, P, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, r, eK, eL int32
	var ar, s, b3, b4, b5, b6, b7, Q, b8, b9, ca, as, cb, at, eM, au int64
	var cc, cd, ce, cf, cg, av, ch, ci int64
	_, _, _, _, _, _, _, _, _ = cl, cN, cX, df, dy, dG, dZ, ej, er
	R = 0
	cj = m.G0
	c = cj - 208
	m.G0 = c
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = ck & 74
	switch aw {
	case 0:
		goto y
	case 1, 2, 3, 4, 5, 6, 7:
		goto z
	case 8:
		goto A
	default:
	}
	if aw == 64 {
		u = 8
		goto d
	}
z:
	u = 10
d:
	m.StepsLeft = b - 1
	cl = Fn805(m, c+200, l3+28)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cm = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = cm
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if cn != -1 {
		goto B
	}
C:
	co = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = co - 1
	cp = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32((cp-az)>>2) <= uint32(ay) {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(az+ay<<2)))
	if D == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn806(m, c+200)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	m.StepsLeft = b - 1
	aA = m.T0[cr].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	m.StepsLeft = b - 1
	m.T0[ct].(func(*base.Module, int32, int32))(m, c+188, D)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cu != cv {
		f = l1
		E = R
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+36))
	m.StepsLeft = b - 1
	aB = m.T0[cx].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	cy = base.B2i32(aB == -1)
	if aB == -1 {
		goto E
	}
	aC = l1
F:
	f = aC
	E = cy
l:
	if l2 == 0 {
		goto G
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cz != cA {
		goto H
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+36))
	m.StepsLeft = b - 1
	aD = m.T0[cC].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	cD = base.B2i32(aD == -1)
	if E == cD {
		goto e
	}
	if aD == -1 {
		goto I
	}
	aE = l2
J:
	l = aE
m:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+192))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if aF < 0 {
		goto K
	}
	aG = aF
L:
	if aG == 0 {
		goto M
	}
	v = c + 16
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aH == cF {
		goto O
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = cJ
P:
	aJ = 255
	if aI&aJ != aA&aJ {
		af = v
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aK == cK {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK + 1
R:
	if v-(c+16) <= 159 {
		goto S
	}
	ae = v
T:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+192))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if aL < 0 {
		goto U
	}
	aM = aL
V:
	if aM != 0 {
		v = ae
		goto N
	}
	af = ae
n:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aN == cP {
		goto W
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = cT
X:
	aP = aO & 255
	switch aP - 43 {
	case 0, 2:
		goto Y
	default:
		ag = R
	}
o:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cY == cZ {
		goto Z
	}
	d = f
	S = 0
aa:
	if l == 0 {
		goto ab
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if c3 != c4 {
		goto ac
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+36))
	m.StepsLeft = b - 1
	aU = m.T0[c6].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	c7 = base.B2i32(aU == -1)
	if S^c7 == 0 {
		goto f
	}
	if aU == -1 {
		goto ad
	}
	aV = l
ae:
	g = aV
p:
	if u != 0 {
		goto af
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aW == c8 {
		goto ag
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = dc
ah:
	if aX&255 != 48 {
		goto ai
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aY == aZ {
		goto aj
	}
	a0 = aY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a0
	a1 = a0
	a2 = aZ
ak:
	if a1 == a2 {
		goto al
	}
	i = d
	T = 0
am:
	if g == 0 {
		goto an
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dl != dm {
		goto ao
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+36))
	m.StepsLeft = b - 1
	a5 = m.T0[do].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	dp = base.B2i32(a5 == -1)
	if T == dp {
		goto g
	}
	if a5 == -1 {
		goto ap
	}
	a6 = g
aq:
	F = a6
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a7 == dq {
		goto ar
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	a8 = du
as:
	if (a8|32)&255 != 120 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a9 == dv {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a9 + 1
	w = i
	x = F
	y = 16
b:
	W = w
	X = x
	z = y
	Y = 0
h:
	ar = base.I64_extend_i32_u(z)
	k = af
	p = W
	n = X
	H = Y
	I = 0
	J = R
	s = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto aw
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if d0 != d1 {
		goto ax
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+36))
	m.StepsLeft = b - 1
	bo = m.T0[d3].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	d4 = base.B2i32(bo == -1)
	if bo == -1 {
		goto ay
	}
	bp = p
az:
	h = bp
	K = d4
r:
	if n == 0 {
		goto aA
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if d5 != d6 {
		goto aB
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+36))
	m.StepsLeft = b - 1
	br = m.T0[d8].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	d9 = base.B2i32(br == -1)
	if br == -1 {
		goto aC
	}
	ah = n
aD:
	if d9 == K {
		o = ah
		goto c
	}
	L = ah
s:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bs == ea {
		goto aE
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bt = ee
aF:
	bu = 255
	e = bt & bu
	if e != aA&bu {
		goto t
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+192))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if bv < 0 {
		goto aG
	}
	bw = bv
aH:
	if bw == 0 {
		goto t
	}
	if 159 < k-(c+16) {
		aj = k
		ak = H
		al = I
		am = J
		av = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	aj = k + 4
	ak = H
	al = 0
	am = J
	av = s
u:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bH == eg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bH + 1
aJ:
	k = aj
	p = h
	n = L
	H = ak
	I = al
	J = am
	s = av
	goto av
y:
	u = 0
	goto d
A:
	u = 16
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 204
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = c + 16
	m.StepsLeft = b - 1
	Fn605(m, 25946984, c+188, 186)
	a = m.M
	b = m.StepsLeft
	goto C
a:
	eK = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if eK < 0 {
		goto aK
	}
aL:
	m.G0 = c + 208
	m.StepsLeft = b
	return r
e:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eJ | 6
	r = f
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eI | 6
	r = d
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eH | 2
	r = i
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eG | 2
	r = j
	goto a
c:
	if (H^-1|J)&1 != 0 {
		goto aM
	}
	if ag != 0 {
		goto aN
	}
	ch = s
aO:
	ci = ch
aP:
	*(*int64)(unsafe.Add(a, uint32(l5))) = ci
	bI = *(*int32)(unsafe.Add(a, uint32(c)+192))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	if an < 0 {
		goto aQ
	}
	bJ = an
aR:
	bK = 0
	bL = c + 16
	bM = k - bL
	if base.B2i32(bJ == bK)|base.B2i32(159 < bM) == bK {
		goto aS
	}
	ao = k
	bO = bM
	bP = bI
	Z = an
aT:
	if base.I32_extend8_s(Z) < 0 {
		goto aU
	}
	bQ = Z
aV:
	if base.B2i32(bQ == 0)|base.B2i32(bO < 5) != 0 {
		goto j
	}
	ap = c + 16
	N = ao - 4
	if base.B2i32(ap == ao)|base.B2i32(uint32(N) <= uint32(ap)) == 0 {
		goto aW
	}
	O = Z
aX:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+188))
	er = base.B2i32(base.I32_extend8_s(O) < 0)
	if base.I32_extend8_s(O) < 0 {
		goto aY
	}
	ac = c + 188
aZ:
	bU = c + 16
	if uint32(bU) < uint32(N) {
		goto a0
	}
	bZ = ac
a1:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if 125 < uint32((b0-1)&255) {
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(eu-1) < uint32(b0) {
		goto j
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
j:
	if h == 0 {
		goto a3
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ev != ew {
		goto a4
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+36))
	m.StepsLeft = b - 1
	b1 = m.T0[ey].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ez = base.B2i32(b1 == -1)
	if b1 == -1 {
		goto a5
	}
	b2 = h
a6:
	C = b2
	P = ez
v:
	if o == 0 {
		goto a7
	}
	eA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eA != eB {
		goto a8
	}
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+36))
	m.StepsLeft = b - 1
	eE = m.T0[eD].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	if P^base.B2i32(eE == -1) != 0 {
		r = C
		goto a
	}
w:
	eF = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eF | 2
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
	f = 0
	E = 1
	goto l
E:
	aC = 0
	goto F
G:
	if E != 0 {
		goto e
	}
	l = 0
	goto m
H:
	if E != 0 {
		l = l2
		goto m
	}
	goto e
I:
	aE = 0
	goto J
K:
	aG = cE
	goto L
M:
	af = c + 16
	goto n
O:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aI = cI
	goto P
Q:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+40))
	m.StepsLeft = b - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	ae = v + 4
	goto T
U:
	aM = cO
	goto V
W:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aO = cS
	goto X
Y:
	aQ = base.B2i32(aP == 45)
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aR != cU {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = aR + 1
		ag = aQ
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+40))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ag = aQ
	goto o
Z:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+36))
	m.StepsLeft = b - 1
	aS = m.T0[c1].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	c2 = base.B2i32(aS == -1)
	if aS == -1 {
		goto a9
	}
	aT = f
ba:
	d = aT
	S = c2
	goto aa
a9:
	aT = 0
	goto ba
ab:
	if S != 0 {
		goto f
	}
	g = 0
	goto p
ac:
	if S != 0 {
		g = l
		goto p
	}
	goto f
ad:
	aV = 0
	goto ae
bb:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ba == dz {
		goto bc
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bb = dD
bd:
	U = 16
	if bb&255 != 48 {
		w = d
		x = g
		y = U
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bc == bd {
		goto be
	}
	be = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = be
	bf = be
	bg = bd
bf:
	if bf == bg {
		goto bg
	}
	j = d
	V = 0
bh:
	if g == 0 {
		goto bi
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dM != dN {
		goto bj
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+36))
	m.StepsLeft = b - 1
	bj = m.T0[dP].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	dQ = base.B2i32(bj == -1)
	if V^dQ == 0 {
		goto i
	}
	if bj == -1 {
		goto bk
	}
	bk = g
bl:
	G = bk
x:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bl == dR {
		goto bm
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = dV
bn:
	if (bm|32)&255 != 120 {
		goto bo
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bn == dW {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bn + 1
	w = j
	x = G
	y = U
	goto b
af:
	if u == 16 {
		goto bb
	}
	W = d
	X = g
	z = u
	Y = R
	goto h
ag:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aX = db
	goto ah
ai:
	w = d
	x = g
	y = 10
	goto b
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+40))
	m.StepsLeft = b - 1
	df = m.T0[de].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = dh
	a2 = dg
	goto ak
al:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	a3 = m.T0[dj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dk = base.B2i32(a3 == -1)
	if a3 == -1 {
		goto bq
	}
	a4 = d
br:
	i = a4
	T = dk
	goto am
bq:
	a4 = 0
	goto br
an:
	if T != 0 {
		goto g
	}
	F = 0
	goto q
ao:
	if T != 0 {
		F = g
		goto q
	}
	goto g
ap:
	a6 = 0
	goto aq
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+36))
	m.StepsLeft = b - 1
	dt = m.T0[ds].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	a8 = dt
	goto as
at:
	W = i
	X = F
	z = 8
	Y = 1
	goto h
au:
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+40))
	m.StepsLeft = b - 1
	dy = m.T0[dx].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	w = i
	x = F
	y = 16
	goto b
bc:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+36))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bb = dC
	goto bd
be:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+40))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = dI
	bg = dH
	goto bf
bg:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+36))
	m.StepsLeft = b - 1
	bh = m.T0[dK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dL = base.B2i32(bh == -1)
	if bh == -1 {
		goto bs
	}
	bi = d
bt:
	j = bi
	V = dL
	goto bh
bs:
	bi = 0
	goto bt
bi:
	if V != 0 {
		goto i
	}
	G = 0
	goto x
bj:
	if V != 0 {
		G = g
		goto x
	}
	goto i
bk:
	bk = 0
	goto bl
bm:
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+36))
	m.StepsLeft = b - 1
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bm = dU
	goto bn
bo:
	W = j
	X = G
	z = U
	Y = 1
	goto h
bp:
	dX = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+40))
	m.StepsLeft = b - 1
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	w = j
	x = G
	y = U
	goto b
aw:
	h = 0
	K = 1
	goto r
ax:
	h = p
	K = 0
	goto r
ay:
	bp = 0
	goto az
aA:
	bq = 0
	if K != 0 {
		o = bq
		goto c
	}
	L = bq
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
	t = 2
	bx = 4
	by = 12
	bz = 8
	bA = base.B2i32(e == 0)
	bB = bA | bA<<(uint(q)%32)
	bC = bB << (uint(t) % 32)
	bD = base.B2i32(e == 49)<<(uint(q)%32) | base.B2i32(e == 48) | (base.B2i32(e == 51)<<(uint(A)%32) | base.B2i32(e == 50)<<(uint(t)%32)) | (base.B2i32(e == 53)<<(uint(q)%32)|base.B2i32(e == 52)|(base.B2i32(e == 55)<<(uint(A)%32)|base.B2i32(e == 54)<<(uint(t)%32)))<<(uint(bx)%32) | ((base.B2i32(e == 100)<<(uint(q)%32)|base.B2i32(e == 99)|(base.B2i32(e == 102)<<(uint(A)%32)|base.B2i32(e == 101)<<(uint(t)%32)))<<(uint(by)%32) | (base.B2i32(e == 57)<<(uint(q)%32)|base.B2i32(e == 56)|(base.B2i32(e == 98)<<(uint(A)%32)|base.B2i32(e == 97)<<(uint(t)%32)))<<(uint(bz)%32)) | (base.B2i32(e == 66)<<(uint(q)%32)|base.B2i32(e == 65)|(base.B2i32(e == 68)<<(uint(A)%32)|base.B2i32(e == 67)<<(uint(t)%32))|(base.B2i32(e == 70)<<(uint(q)%32)|base.B2i32(e == 69)|(base.B2i32(e == 88)<<(uint(A)%32)|base.B2i32(e == 120)<<(uint(t)%32)))<<(uint(bx)%32)|((bB|bC)<<(uint(by)%32)|(base.B2i32(e == 45)<<(uint(q)%32)|base.B2i32(e == 43)|bC)<<(uint(bz)%32)))<<16
	if bD != 0 {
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
	bE = B
bx:
	if z == 16 {
		goto by
	}
	ai = B
bz:
	if z <= ai {
		o = L
		goto c
	}
	b3 = 0
	b4 = 4294967295
	b5 = s & b4
	b6 = ar & b4
	b7 = b5 * b6
	Q = 32
	b8 = int64(uint64(s) >> (uint(Q) % 64))
	b9 = b6 * b8
	ca = int64(uint64(ar) >> (uint(Q) % 64))
	as = b9 + b5*ca
	cb = b7 + as<<(uint(Q)%64)
	*(*int64)(unsafe.Add(a, uint32(c))) = cb
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(cb) < uint64(b7))) + (b8*ca + (base.I64_extend_i32_u(base.B2i32(uint64(as) < uint64(b9)))<<(uint(Q)%64) | int64(uint64(as)>>(uint(Q)%64)))) + (ar*b3 + b3*s)
	bF = 1
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	eM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if eM == 0 {
		goto bA
	}
	cg = at
	bG = 1
bB:
	aj = k
	ak = bF
	al = I + bF
	am = bG | J&1
	av = cg
	goto u
aE:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+36))
	m.StepsLeft = b - 1
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bt = ed
	goto aF
aG:
	bw = ef
	goto aH
bu:
	B = base.I32_ctz(bD | 67108864)
	goto bv
bw:
	bE = B - 6
	goto bx
by:
	ai = bE
	goto bz
bA:
	au = 0
	cc = base.I64_extend_i32_s(ai)
	cd = at + cc
	ce = base.I64_extend_i32_u(base.B2i32(uint64(cd) < uint64(at))) + cc>>63
	cf = au - ce&1
	cg = cd
	bG = base.B2i32(cf^ce != au) | base.B2i32(cf < au)
	goto bB
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+40))
	m.StepsLeft = b - 1
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	goto aJ
aM:
	ek = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ek | 4
	ci = 0 - base.I64_extend_i32_u(H)
	goto aP
aN:
	ch = 0 - s
	goto aO
aQ:
	bJ = bI
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+199)))
	em = *(*int32)(unsafe.Add(a, uint32(c)+192))
	bN = k + 4
	ao = bN
	bO = bN - bL
	bP = em
	Z = el
	goto aT
aU:
	bQ = bP
	goto aV
aW:
	aa = N
	ab = ap
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	eo = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	*(*int32)(unsafe.Add(a, uint32(aa))) = en
	bR = 4
	bS = ab + bR
	bT = aa - bR
	if uint32(bS) < uint32(bT) {
		aa = bT
		ab = bS
		goto bC
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+199)))
	O = ep
	goto aX
aY:
	ac = eq
	goto aZ
a0:
	es = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if base.I32_extend8_s(O) < 0 {
		goto bD
	}
	bV = O & 255
bE:
	aq = bU
	ad = ac
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32((bW-1)&255) <= 125 {
		goto bG
	}
bH:
	bX = ad + base.B2i32(1 < ac+bV-ad)
	bY = aq + 4
	if uint32(bY) < uint32(N) {
		aq = bY
		ad = bX
		goto bF
	}
	bZ = bX
	goto a1
bD:
	bV = es
	goto bE
bG:
	et = *(*int32)(unsafe.Add(a, uint32(aq)))
	if et != bW {
		goto a2
	}
	goto bH
a3:
	C = 0
	P = 1
	goto v
a4:
	C = h
	P = 0
	goto v
a5:
	b2 = 0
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
	eL = *(*int32)(unsafe.Add(a, uint32(c)+188))
	m.StepsLeft = b - 1
	Fn1062(m, eL)
	a = m.M
	b = m.StepsLeft
	goto aL
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, co, d, cp, aJ, t, cq, aK, cr, cs, ct, aL, cu, aM, w, cv int32
	var cw, aN, cx, cy, h, aO, cz, cA, cB, cC, cD, W, cE, aP, X, c int32
	var aQ, aR, cF, cG, cH, cI, cJ, Y, cK, aS, l, cL, aT, aU, u, aV int32
	var cM, cN, cO, cP, cQ, aW, aX, cR, cS, cT, cU, Z, cV, aY, aZ, aa int32
	var a0, cW, cX, cY, cZ, c0, x, a1, a2, a3, a4, c1, c2, c3, c4, I int32
	var a5, c5, c6, c7, c8, c9, J, a6, da, e, a7, db, dc, dd, de, df int32
	var ab, ac, dg, a8, g, a9, dh, di, dj, dk, dl, ba, dm, bb, bc, dn int32
	var do, dp, dq, dr, bd, be, ad, ds, dt, du, dv, K, bf, dw, n, bg int32
	var dx, dy, dz, dA, dB, ae, af, dC, bh, ag, bi, dD, dE, dF, dG, dH int32
	var ah, dI, dJ, bj, dK, dL, dM, dN, bk, dO, dP, dQ, dR, dS, bl, bm int32
	var dT, bn, bo, bp, dU, dV, dW, dX, dY, bq, br, ai, dZ, d0, d1, d2 int32
	var L, bs, d3, o, bt, d4, d5, d6, d7, d8, aj, ak, d9, bu, bv, bw int32
	var ea, eb, ec, ed, ee, al, ef, eg, bx, eh, ei, ej, ek, by, y, z int32
	var p, A, bz, B, q, r, i, C, N, bA, el, em, en, eo, ep, am int32
	var eq, bB, an, f, ao, bC, er, es, et, eu, ev, ap, ew, aq, O, bD int32
	var ex, ey, ez, eA, eB, ar, eC, bE, bF, P, bG, eD, bH, as, bI, D int32
	var bJ, at, bK, bL, au, av, aw, ax, bM, eE, eF, eG, eH, k, eI, eJ int32
	var eK, eL, bN, ay, bO, bP, bQ, bR, eM, eN, bS, az, Q, bT, bU, aA int32
	var E, R, S, eO, eP, bV, bW, bX, eQ, F, eR, eS, T, bY, eT, bZ int32
	var U, aB, b0, eU, b1, b2, b3, b4, eV, b5, eW, eX, eY, eZ, e0, aC int32
	var e1, b6, aD, V, b7, e2, e3, e4, e5, e6, b8, e7, e8, e9, fa, fb int32
	var s, fc, fd int32
	var aE, j, b9, ca, cb, cc, cd, G, ce, cf, cg, aF, ch, aG, fe, aH int64
	var ci, cj, ck, cl, cm, aI, cn, v int64
	_, _, _, _, _, _, _, _, _ = cq, cU, c4, dp, dN, dW, ek, eH, eS
	H = 0
	co = m.G0
	d = co - 304
	m.G0 = d
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aJ = cp & 74
	switch aJ {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6, 7:
		goto t
	case 8:
		goto u
	default:
	}
	if aJ == 64 {
		t = 8
		goto e
	}
t:
	t = 10
e:
	m.StepsLeft = b - 1
	cq = Fn805(m, d+300, l3+28)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(d)+300))
	cr = 25946992
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = cr
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if cs != -1 {
		goto v
	}
w:
	ct = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = ct - 1
	cu = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32((cu-aM)>>2) <= uint32(aL) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(aM+aL<<2)))
	if w == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn806(m, d+300)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	m.StepsLeft = b - 1
	aN = m.T0[cw].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	m.StepsLeft = b - 1
	m.T0[cy].(func(*base.Module, int32, int32))(m, d+288, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn717(m, l3, d+176)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aO == cz {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aO)))
	W = cD
z:
	cE = base.B2i32(W == -1)
	if W == -1 {
		goto A
	}
	aP = l1
B:
	X = cE
	c = aP
C:
	if l2 == 0 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aR == cF {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	Y = cJ
F:
	cK = base.B2i32(Y == -1)
	if X == cK {
		goto h
	}
	if Y == -1 {
		goto G
	}
	aS = l2
H:
	l = aS
I:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+292))
	aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if aT < 0 {
		goto J
	}
	aU = aT
K:
	if aU == 0 {
		goto L
	}
	u = d + 16
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aV == cM {
		goto N
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cQ
O:
	if aW != aN {
		aa = u
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aX == cR {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX + 4
Q:
	if u-(d+16) <= 159 {
		goto R
	}
	Z = u
S:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+292))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if aY < 0 {
		goto T
	}
	aZ = aY
U:
	if aZ != 0 {
		u = Z
		goto M
	}
	aa = Z
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a0 == cW {
		goto V
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	x = c0
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+96))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if base.B2i32(x != a1)&base.B2i32(a2 != x) != 0 {
		I = H
		goto j
	}
	a3 = base.B2i32(x == a2) | base.B2i32(x != a1)
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a4 == c1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4 + 4
	I = a3
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a5 == c5 {
		goto Y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	J = c9
Z:
	a6 = 0
	da = base.B2i32(J == -1)
	if J == -1 {
		goto aa
	}
	e = c
ab:
	if l == 0 {
		goto ac
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	db = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a7 == db {
		goto ad
	}
	df = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = df
ae:
	ac = -1
	dg = base.B2i32(ab == ac)
	if dg^base.B2i32(J == ac) == 0 {
		goto k
	}
	if ab == ac {
		goto af
	}
	a8 = l
ag:
	g = a8
ah:
	if t != 0 {
		goto ai
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a9 == dh {
		goto aj
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dl
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if ba != dm {
		goto al
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bb == bc {
		goto am
	}
	bd = bb + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bd
	be = bc
	ad = bd
an:
	if be == ad {
		goto ao
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ad)))
	K = dv
ap:
	bf = 0
	dw = base.B2i32(K == -1)
	if K == -1 {
		goto aq
	}
	n = e
ar:
	if g == 0 {
		goto as
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bg == dx {
		goto at
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bg)))
	ae = dB
au:
	af = -1
	dC = base.B2i32(ae == af)
	if dC == base.B2i32(K == af) {
		goto l
	}
	if ae == af {
		goto av
	}
	bh = g
aw:
	ag = bh
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bi == dD {
		goto ay
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bi)))
	ah = dH
az:
	dI = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ah == dI {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ah == dJ {
		goto m
	}
	y = ag
	z = e
	p = 8
	A = 1
c:
	aE = base.I64_extend_i32_u(p)
	bz = 0
	B = bz
	q = y
	r = z
	i = aa
	C = bz
	N = A
	j = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto aB
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	el = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bA == el {
		goto aC
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = ep
aD:
	eq = base.B2i32(am == -1)
	if am == -1 {
		goto aE
	}
	bB = r
aF:
	an = eq
	f = bB
aG:
	if q == 0 {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	er = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bC == er {
		goto aI
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bC)))
	ap = ev
aJ:
	ew = base.B2i32(ap == -1)
	if ap == -1 {
		goto aK
	}
	aq = q
aL:
	if an == ew {
		k = aq
		goto d
	}
	O = aq
aM:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bD == ex {
		goto aN
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bD)))
	ar = eB
aO:
	if aN != ar {
		goto n
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+292))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if bE < 0 {
		goto aP
	}
	bF = bE
aQ:
	if bF == 0 {
		goto n
	}
	if 159 < i-(d+16) {
		au = B
		av = i
		aw = C
		ax = N
		aI = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	au = B
	av = i + 4
	aw = 0
	ax = N
	aI = j
o:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bM == eE {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bM + 4
aS:
	B = au
	q = O
	r = f
	i = av
	C = aw
	N = ax
	j = aI
	goto aA
s:
	t = 0
	goto e
u:
	t = 16
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 288
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d + 16
	m.StepsLeft = b - 1
	Fn605(m, 25946992, d+176, 186)
	a = m.M
	b = m.StepsLeft
	goto w
a:
	fc = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if fc < 0 {
		goto aT
	}
aU:
	m.G0 = d + 304
	m.StepsLeft = b
	return s
h:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fb | 6
	s = c
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	fa = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fa | 6
	s = e
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e9 | 2
	s = n
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e8 | 2
	s = o
	goto a
d:
	if N == 0 {
		goto aV
	}
	if B&1 != 0 {
		goto aW
	}
	if I == 0 {
		goto aX
	}
	if 9223372036854775809 <= uint64(j) {
		goto aY
	}
	v = 0 - j
b:
	*(*int64)(unsafe.Add(a, uint32(l5))) = v
	bN = *(*int32)(unsafe.Add(a, uint32(d)+292))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d)+299)))
	if ay < 0 {
		goto aZ
	}
	bO = ay
a0:
	bP = d + 16
	bQ = i - bP
	if base.B2i32(bO == 0)|base.B2i32(159 < bQ) != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	bR = i + 4
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+299)))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+292))
	bS = bR - bP
	az = bR
	Q = eM
	bT = eN
a2:
	if base.I32_extend8_s(Q) < 0 {
		goto a3
	}
	bU = Q
a4:
	if base.B2i32(bU == 0)|base.B2i32(bS < 5) != 0 {
		goto f
	}
	aA = d + 16
	E = az - 4
	if base.B2i32(aA == az)|base.B2i32(uint32(E) <= uint32(aA)) == 0 {
		goto a5
	}
	F = Q
a6:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+288))
	eS = base.B2i32(base.I32_extend8_s(F) < 0)
	if base.I32_extend8_s(F) < 0 {
		goto a7
	}
	T = d + 288
a8:
	bY = d + 16
	if uint32(bY) < uint32(E) {
		goto a9
	}
	b3 = T
ba:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if 125 < uint32((b4-1)&255) {
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(eV-1) < uint32(b4) {
		goto f
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
f:
	if f == 0 {
		goto bc
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b5 == eW {
		goto bd
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aC = e0
be:
	e1 = base.B2i32(aC == -1)
	if aC == -1 {
		goto bf
	}
	b6 = f
bg:
	aD = e1
	V = b6
bh:
	if k == 0 {
		goto bi
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b7 == e2 {
		goto bj
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = e6
bk:
	if aD^base.B2i32(b8 == -1) != 0 {
		s = V
		goto a
	}
bl:
	e7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e7 | 2
	s = V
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
	X = 1
	c = 0
	goto C
y:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+36))
	m.StepsLeft = b - 1
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	W = cC
	goto z
A:
	aP = 0
	goto B
D:
	aQ = 0
	if X == aQ {
		l = aQ
		goto I
	}
	goto h
E:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = b - 1
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	Y = cI
	goto F
G:
	aS = 0
	goto H
J:
	aU = cL
	goto K
L:
	aa = d + 16
	goto i
N:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+36))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aW = cP
	goto O
P:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	Z = u + 4
	goto S
T:
	aZ = cV
	goto U
V:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+36))
	m.StepsLeft = b - 1
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = cZ
	goto W
X:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	I = a3
	goto j
Y:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+36))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	J = c8
	goto Z
aa:
	e = a6
	goto ab
ac:
	if da == 0 {
		g = a6
		goto ah
	}
	goto k
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(l)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+36))
	m.StepsLeft = b - 1
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ab = de
	goto ae
af:
	a8 = 0
	goto ag
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bo == bp {
		goto bn
	}
	bq = bo + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bq
	br = bp
	ai = bq
bo:
	if br == ai {
		goto bp
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	L = d2
bq:
	bs = 0
	d3 = base.B2i32(L == -1)
	if L == -1 {
		goto br
	}
	o = e
bs:
	if g == 0 {
		goto bt
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bt == d4 {
		goto bu
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	aj = d8
bv:
	ak = -1
	d9 = base.B2i32(aj == ak)
	if d9^base.B2i32(L == ak) == 0 {
		goto p
	}
	if aj == ak {
		goto bw
	}
	bu = g
bx:
	bv = bu
by:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bw == ea {
		goto bz
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bw)))
	al = ee
bA:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if al == ef {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if al == eg {
		goto q
	}
	by = 1
bB:
	y = bv
	z = e
	p = bm
	A = by
	goto c
r:
	y = g
	z = c
	p = bn
	A = H
	goto c
bC:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bk == dO {
		goto bD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dS
bE:
	bm = 16
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bl == dT {
		goto bm
	}
	bn = bm
	goto r
ai:
	if t == 16 {
		goto bC
	}
	y = g
	z = e
	p = t
	A = H
	goto c
aj:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+36))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ba = dk
	goto ak
al:
	bn = 10
	goto r
am:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+40))
	m.StepsLeft = b - 1
	dp = m.T0[do].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = dq
	ad = dr
	goto an
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+36))
	m.StepsLeft = b - 1
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	K = du
	goto ap
aq:
	n = bf
	goto ar
as:
	if dw == 0 {
		ag = bf
		goto ax
	}
	goto l
at:
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+36))
	m.StepsLeft = b - 1
	dA = m.T0[dz].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ae = dA
	goto au
av:
	bh = 0
	goto aw
ay:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+36))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ah = dG
	goto az
m:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bj == dK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bj + 4
bG:
	y = ag
	z = e
	p = 16
	A = H
	goto c
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+40))
	m.StepsLeft = b - 1
	dN = m.T0[dM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bG
bD:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+36))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bl = dR
	goto bE
bn:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+40))
	m.StepsLeft = b - 1
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = dX
	ai = dY
	goto bo
bp:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+36))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	L = d1
	goto bq
br:
	o = bs
	goto bs
bt:
	if d3 == 0 {
		bv = bs
		goto by
	}
	goto p
bu:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+36))
	m.StepsLeft = b - 1
	d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aj = d7
	goto bv
bw:
	bu = 0
	goto bx
bz:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+36))
	m.StepsLeft = b - 1
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	al = ed
	goto bA
q:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bx == eh {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bx + 4
bI:
	by = 0
	goto bB
bH:
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+40))
	m.StepsLeft = b - 1
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	goto bI
aB:
	an = 1
	f = 0
	goto aG
aC:
	em = *(*int32)(unsafe.Add(a, uint32(r)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+36))
	m.StepsLeft = b - 1
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	am = eo
	goto aD
aE:
	bB = 0
	goto aF
aH:
	ao = 0
	if an == ao {
		O = ao
		goto aM
	}
	k = ao
	goto d
aI:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+36))
	m.StepsLeft = b - 1
	eu = m.T0[et].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	ap = eu
	goto aJ
aK:
	aq = 0
	goto aL
n:
	P = h
	bG = 26
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar == eD {
		goto bK
	}
	bH = bG - 1
	if bH != 0 {
		P = P + 4
		bG = bH
		goto bJ
	}
	as = 0
bL:
	if as != 0 {
		goto bM
	}
	bI = h + 104
bN:
	D = (bI - h) >> 2
	if 21 < D {
		k = O
		goto d
	}
	if 15 < D {
		goto bO
	}
	bJ = D
bP:
	if p == 16 {
		goto bQ
	}
	at = D
bR:
	if p <= at {
		k = O
		goto d
	}
	b9 = 0
	ca = 4294967295
	cb = j & ca
	cc = aE & ca
	cd = cb * cc
	G = 32
	ce = int64(uint64(j) >> (uint(G) % 64))
	cf = cc * ce
	cg = int64(uint64(aE) >> (uint(G) % 64))
	aF = cf + cb*cg
	ch = cd + aF<<(uint(G)%64)
	*(*int64)(unsafe.Add(a, uint32(d))) = ch
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(ch) < uint64(cd))) + (ce*cg + (base.I64_extend_i32_u(base.B2i32(uint64(aF) < uint64(cf)))<<(uint(G)%64) | int64(uint64(aF)>>(uint(G)%64)))) + (aE*b9 + b9*j)
	bK = 1
	aG = *(*int64)(unsafe.Add(a, uint32(d)))
	fe = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if fe == 0 {
		goto bS
	}
	cm = aG
	bL = 1
bT:
	au = bL | B&1
	av = i
	aw = C + bK
	ax = bK
	aI = cm
	goto o
aN:
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+36))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ar = eA
	goto aO
aP:
	bF = eC
	goto aQ
bK:
	as = P
	goto bL
bM:
	bI = as
	goto bN
bO:
	bJ = D - 6
	goto bP
bQ:
	at = bJ
	goto bR
bS:
	aH = 0
	ci = base.I64_extend_i32_s(at)
	cj = aG + ci
	ck = base.I64_extend_i32_u(base.B2i32(uint64(cj) < uint64(aG))) + ci>>63
	cl = aH - ck&1
	cm = cj
	bL = base.B2i32(cl^ck != aH) | base.B2i32(cl < aH)
	goto bT
aR:
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+40))
	m.StepsLeft = b - 1
	eH = m.T0[eG].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	goto aS
aV:
	eI = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eI | 4
	v = 0
	goto b
aW:
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eJ | 4
	if I != 0 {
		goto bU
	}
	cn = 9223372036854775807
bV:
	v = cn
	goto b
bU:
	cn = int64(-9223372036854775807 - 1)
	goto bV
aX:
	if 0 <= j {
		v = j
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eK | 4
	v = 9223372036854775807
	goto b
aY:
	eL = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = eL | 4
	v = int64(-9223372036854775807 - 1)
	goto b
aZ:
	bO = bN
	goto a0
a1:
	bS = bQ
	az = i
	Q = ay
	bT = bN
	goto a2
a3:
	bU = bT
	goto a4
a5:
	R = aA
	S = E
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(R)))
	eP = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = eP
	*(*int32)(unsafe.Add(a, uint32(S))) = eO
	bV = 4
	bW = R + bV
	bX = S - bV
	if uint32(bW) < uint32(bX) {
		R = bW
		S = bX
		goto bW
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+299)))
	F = eQ
	goto a6
a7:
	T = eR
	goto a8
a9:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+292))
	if base.I32_extend8_s(F) < 0 {
		goto bX
	}
	bZ = F & 255
bY:
	U = T
	aB = bY
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32((b0-1)&255) <= 125 {
		goto b0
	}
b1:
	b1 = U + base.B2i32(1 < T+bZ-U)
	b2 = aB + 4
	if uint32(b2) < uint32(E) {
		U = b1
		aB = b2
		goto bZ
	}
	b3 = b1
	goto ba
bX:
	bZ = eT
	goto bY
b0:
	eU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eU != b0 {
		goto bb
	}
	goto b1
bc:
	aD = 1
	V = 0
	goto bh
bd:
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+36))
	m.StepsLeft = b - 1
	eZ = m.T0[eY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aC = eZ
	goto be
bf:
	b6 = 0
	goto bg
bi:
	if aD != 0 {
		goto bl
	}
	s = V
	goto a
bj:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+36))
	m.StepsLeft = b - 1
	e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	b8 = e5
	goto bk
aT:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+288))
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
	goto aU
}
func Fn992(m *base.Module, l0 int32, l1 int32) int32 {
	var fi uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, fj, u, fk, cg, b, fl, d, fm, fn, aG, fo, N, ch, fp, ci int32
	var cj, ck, D, cl, fq, cm, fr, cn, co, cp, cq, fs, ft, fu, cr, cs int32
	var i, E, F, o, p, fv, aH, ct, cu, fw, aI, cv, cw, aJ, fx, fy int32
	var cx, cy, cz, aK, fz, fA, aL, cA, O, aM, aN, cB, cC, aO, cD, cE int32
	var cF, fB, aP, fC, aQ, cG, cH, fD, aR, fE, fF, cI, cJ, cK, aS, fG int32
	var fH, aT, cL, P, aU, aV, cM, cN, am, aW, fI, fJ, cO, cP, cQ, aX int32
	var fK, fL, aY, cR, Q, aZ, a0, cS, cT, an, ao, fM, fN, fO, fP, cU int32
	var fQ, a1, fR, fS, f, x, R, a2, cV, cW, cX, cY, cZ, c0, c1, a3 int32
	var a4, S, ap, a5, a6, fT, c2, g, h, q, y, T, a7, fU, c3, c4 int32
	var a8, fV, c5, c6, G, e, U, fW, H, s, c7, c8, fX, a9, c9, da int32
	var ba, fY, fZ, db, dc, dd, bb, f0, f1, bc, de, V, bd, be, df, dg int32
	var bf, dh, di, dj, f2, aq, f3, bg, dk, dl, dm, f4, dn, do, dp, bh int32
	var f5, f6, bi, dq, W, bj, bk, dr, ds, f7, dt, du, f8, bl, bm, ar int32
	var f9, dv, dw, dx, dy, dz, dA, as, ga, gb, dB, gc, gd, ge, bn, dC int32
	var r, bo, dD, at, au, dE, dF, dG, bp, dH, dI, dJ, bq, br, X, gf int32
	var Y, dK, dL, dM, v, bs, Z, bt, gg, gh, dN, dO, dP, bu, gi, gj int32
	var bv, dQ, aa, bw, bx, dR, dS, by, gk, I, bz, dT, ab, av, bA, bB int32
	var gl, gm, gn, dU, gp, dV, dW, aw, dX, bC, dY, ax, dZ, d0, gq, d1 int32
	var d2, z, gr, ay, d3, d4, d5, d6, d7, gs, d8, d9, ea, J, bD, az int32
	var bE, gt, gu, eb, ec, ed, bF, gv, gw, bG, ee, ac, bH, bI, ef, eg int32
	var bJ, gx, bK, eh, ei, ej, aA, bL, gy, gz, ek, el, em, bM, gA, gB int32
	var bN, en, ad, bO, bP, eo, ep, bQ, gC, bR, gD, gE, eq, er, es, bS int32
	var gF, gG, bT, et, ae, bU, bV, eu, ev, ew, gH, aB, aC, af, t, w int32
	var ex, ey, ez, gI, gJ, j, k, l, gK, gL, bW, bX, bY, bZ, eA, eB int32
	var A, B, C, eC, aD, aE, aF, ag, eD, eE, eF, K, ah, ai, aj, b0 int32
	var b1, gM, gN, gO int32
	var n, b2, eG, gP, b3, eH, eI, eJ, gQ, gR, b4, eK, gS, b5, eL, eM int64
	var eN, eO, gT, b6, eP, eQ, eR, gU, gV, b7, eS, gW, b8, eT, eU, eV int64
	var gX, gY, b9, ak, eW, gZ, ca, eX, eY, eZ, g0, al, g1, g2, e0, g3 int64
	var cb, e1, e2, e3, e4, g4, cc, e5, e6, e7, e8, g5, cd, e9, fa, fb int64
	var fc, g6, ce, fd, fe, ff, g7, g8, fg, g9, cf int64
	var fh float64
	_, _, _, _, _, _ = ft, fU, fV, fW, ge, gO
	L = 0
	fj = m.G0
	u = fj - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l1
	fk = m.G0
	cg = 128
	b = fk - cg
	m.G0 = b
	base.MemoryFill(m, b, L, cg)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 468
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	fl = m.G0
	d = fl - 304
	m.G0 = d
	fm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fm < L {
		goto J
	}
	fn = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(fn+52)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == fo&-1073741825 {
		goto K
	}
	N = b + 68
	ch = 0
	fp = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(ch), base.Ui32(aG)))
	if fp == ch {
		goto m
	}
	ci = 0
	cj = aG | 1073741824
	ck = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(ci), base.Ui32(cj)))
	if ck == ci {
		goto m
	}
	D = ck
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D&1073741824 == 0 {
		goto M
	}
	cm = D
N:
	m.StepsLeft = c - 1
	Fn1032(m, N, 0, cm)
	a = m.M
	c = m.StepsLeft
O:
	fr = 0
	cn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(fr), base.Ui32(cj)))
	if cn != 0 {
		D = cn
		goto L
	}
m:
	co = 1
P:
	cp = co
Q:
	cq = 0
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fs == cq {
		goto R
	}
S:
	cr = d + 16
	cs = cr | 10
	i = 8498564
	E = L
	F = L
	o = L
	p = l1
	n = 0
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch fv {
	case 0:
		K = b
		ah = d
		ai = o
		aj = u
		goto e
	default:
	case 9, 10, 11, 12, 13, 32:
		goto T
	case 37:
		goto U
	}
V:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	fC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(fC - aQ)
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(cG-aQ) <= b4) != 0 {
		goto W
	}
	cH = aQ + base.I32_wrap_i64(b4)
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fD == 37 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aW != fI {
		goto Y
	}
	cO = 0
	eO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b6 = gT + base.I64_extend_i32_s(cP-cQ)
	if base.B2i32(base.B2i32(eO == 0) == cO)&base.B2i32(eO <= b6) == cO {
		goto Z
	}
	aY = cP
	cR = cQ
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6 + base.I64_extend_i32_s(cR-aY)
	cT = -1
ab:
	an = i
	ao = cT
o:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fM != ao {
		goto ac
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	i = an + 1
	n = base.I64_extend_i32_s(fO-fP) + (gV + n)
	goto b
J:
	cp = 0
	goto Q
K:
	co = 0
	goto P
M:
	cl = D | 1073741824
	fq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(D), base.Ui32(cl)))
	if D != fq {
		goto O
	}
	cm = cl
	goto N
e:
	if base.B2i32(cp == cq) == 0 {
		goto ad
	}
ae:
	m.G0 = ah + 304
	m.G0 = K + 128
	m.G0 = aj + 16
	m.StepsLeft = c
	return ai
p:
	K = eD
	ah = eE
	ai = -1
	aj = eF
	goto e
R:
	m.StepsLeft = c - 1
	ft = Fn980(m, b)
	a = m.M
	c = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fu == 0 {
		eD = b
		eE = d
		eF = u
		goto p
	}
	goto S
g:
	if aF == 0 {
		K = b
		ah = d
		ai = ag
		aj = u
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aE)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aD)
	a = m.M
	c = m.StepsLeft
	K = b
	ah = d
	ai = ag
	aj = u
	goto e
c:
	if o != 0 {
		goto af
	}
	eC = -1
ag:
	aD = A
	aE = B
	aF = C
	ag = eC
	goto g
q:
	eB = 0
	A = eB
	B = eB
	C = 1
	goto c
r:
	A = v
	B = eA
	C = q
	goto c
ah:
	eA = 0
	goto r
j:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 9 < uint32((a2-48)&255) {
		goto ai
	}
	cV = 0
	cW = R
	cX = a2
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cY = 10
	cZ = 255
	c0 = 48
	c1 = cV*cY + cX&cZ - c0
	a3 = cW + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if uint32((a4-c0)&cZ) < uint32(cY) {
		cV = c1
		cW = a3
		cX = a4
		goto aj
	}
	S = c1
	ap = a3
	a5 = a4
ak:
	if a5&255 != 109 {
		goto al
	}
	a6 = 0
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	c2 = fT
	g = a6
	h = a6
	q = base.B2i32(f != a6)
	y = ap + 1
am:
	T = y + 1
	switch c2&255 - 65 {
	case 0, 2, 4, 5, 6, 18, 23, 26, 32, 34, 35, 36, 37, 38, 40, 45, 46, 47, 50, 52, 55:
		goto an
	default:
		A = g
		B = h
		C = q
		goto c
	case 11:
		goto ao
	case 39:
		goto ap
	case 41:
		G = 3
		e = T
		goto d
	case 43:
		goto aq
	case 51, 57:
		goto ar
	}
as:
	cU = aP - 48
	if 9 < uint32(cU) {
		goto s
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if fQ != 36 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = p
	if 49 < uint32(aP) {
		goto at
	}
	a1 = p
au:
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = a1 + 4
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	f = fR
	x = p
	R = i + 3
	goto j
av:
	f = 0
	x = p
	R = i + 2
	goto j
U:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch aP - 37 {
	case 0:
		goto V
	default:
		goto as
	case 5:
		goto av
	}
T:
	aH = i
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ct = aH + 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if base.B2i32(uint32(cu-9) < 5)|base.B2i32(cu == 32) != 0 {
		aH = ct
		goto aw
	}
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	fw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(fw - aI)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(cv-aI) <= b2) != 0 {
		goto ax
	}
	cw = aI + base.I32_wrap_i64(b2)
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aJ != fx {
		goto aA
	}
	cx = 0
	eG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	gP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b3 = gP + base.I64_extend_i32_s(cy-cz)
	if base.B2i32(base.B2i32(eG == 0) == cx)&base.B2i32(eG <= b3) == cx {
		goto aB
	}
	aL = cy
	cA = cz
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3 + base.I64_extend_i32_s(cA-aL)
	cC = -1
aD:
	aO = cC
aE:
	if base.B2i32(aO == 32)|base.B2i32(uint32(aO-9) < 5) != 0 {
		goto az
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= gQ {
		goto aF
	}
	cF = cD
aG:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	i = aH + 1
	n = base.I64_extend_i32_s(cF-fB) + (gR + n)
	goto b
ax:
	cw = cv
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 1
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aO = fy
	goto aE
aH:
	eH = b3 + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if eI == 0 {
		aN = aM
		goto t
	}
	eJ = eI - eH
	if base.I64_extend_i32_s(aM-O) <= eJ {
		aN = aM
		goto t
	}
	aN = O + base.I32_wrap_i64(eJ)
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	cB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eH + base.I64_extend_i32_s(cB-O)
	if uint32(O) <= uint32(cB) {
		goto aI
	}
aJ:
	cC = aK
	goto aD
aB:
	m.StepsLeft = c - 1
	aK = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= aK {
		goto aH
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aL = fz
	cA = fA
	goto aC
aI:
	*(*uint8)(unsafe.Add(a, uint32(O-1))) = uint8(aK)
	goto aJ
aF:
	cE = cD - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	cF = cE
	goto aG
W:
	cH = cG
	goto X
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aR != fE {
		goto aK
	}
	cI = 0
	eK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	gS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b5 = gS + base.I64_extend_i32_s(cJ-cK)
	if base.B2i32(base.B2i32(eK == 0) == cI)&base.B2i32(eK <= b5) == cI {
		goto aL
	}
	aT = cJ
	cL = cK
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5 + base.I64_extend_i32_s(cL-aT)
	cN = -1
aN:
	am = cN
aO:
	if base.B2i32(am == 32)|base.B2i32(uint32(am-9) < 5) != 0 {
		goto n
	}
	an = i + 1
	ao = am
	goto o
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR + 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	am = fF
	goto aO
aP:
	eL = b5 + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if eM == 0 {
		aV = aU
		goto u
	}
	eN = eM - eL
	if base.I64_extend_i32_s(aU-P) <= eN {
		aV = aU
		goto u
	}
	aV = P + base.I32_wrap_i64(eN)
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eL + base.I64_extend_i32_s(cM-P)
	if uint32(P) <= uint32(cM) {
		goto aQ
	}
aR:
	cN = aS
	goto aN
aL:
	m.StepsLeft = c - 1
	aS = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= aS {
		goto aP
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aT = fG
	cL = fH
	goto aM
aQ:
	*(*uint8)(unsafe.Add(a, uint32(P-1))) = uint8(aS)
	goto aR
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	an = i
	ao = fJ
	goto o
aS:
	eP = b6 + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if eQ == 0 {
		a0 = aZ
		goto v
	}
	eR = eQ - eP
	if base.I64_extend_i32_s(aZ-Q) <= eR {
		a0 = aZ
		goto v
	}
	a0 = Q + base.I32_wrap_i64(eR)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eP + base.I64_extend_i32_s(cS-Q)
	if uint32(Q) <= uint32(cS) {
		goto aT
	}
aU:
	cT = aX
	goto ab
Z:
	m.StepsLeft = c - 1
	aX = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= aX {
		goto aS
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aY = fK
	cR = fL
	goto aa
aT:
	*(*uint8)(unsafe.Add(a, uint32(Q-1))) = uint8(aX)
	goto aU
ac:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= gU {
		goto aV
	}
aW:
	if base.B2i32(0 <= ao)|o != 0 {
		K = b
		ah = d
		ai = o
		aj = u
		goto e
	}
	eD = b
	eE = d
	eF = u
	goto p
aV:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fN - 1
	goto aW
s:
	fS = *(*int32)(unsafe.Add(a, uint32(p)))
	f = fS
	x = p + 4
	R = i + 1
	goto j
at:
	a1 = p + cU<<2 - 4
	goto au
ai:
	S = 0
	ap = R
	a5 = a2
	goto ak
al:
	c2 = a5
	g = E
	h = F
	q = 0
	y = ap
	goto am
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fW = base.B2i32(U&47 == 3)
	if U&47 == 3 {
		goto aX
	}
	H = G
aY:
	if U&47 == 3 {
		goto aZ
	}
	s = U
a0:
	switch s - 91 {
	case 0:
		aq = S
		b9 = n
		goto w
	default:
	case 8:
		goto a1
	case 19:
		goto a2
	}
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	fX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(fX - a9)
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(c9-a9) <= b7) != 0 {
		goto a3
	}
	da = a9 + base.I32_wrap_i64(b7)
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba != fY {
		goto a6
	}
	db = 0
	eS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	gW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b8 = gW + base.I64_extend_i32_s(dc-dd)
	if base.B2i32(base.B2i32(eS == 0) == db)&base.B2i32(eS <= b8) == db {
		goto a7
	}
	bc = dc
	de = dd
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8 + base.I64_extend_i32_s(de-bc)
	dg = -1
a9:
	bf = dg
ba:
	if base.B2i32(bf == 32)|base.B2i32(uint32(bf-9) < 5) != 0 {
		goto a5
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= gX {
		goto bb
	}
	dj = dh
bc:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aq = S
	b9 = base.I64_extend_i32_s(dj-f2) + (gY + n)
w:
	ak = base.I64_extend_i32_s(aq)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(f3 - bg)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(ak == 0)|base.B2i32(base.I64_extend_i32_s(dk-bg) <= ak) != 0 {
		goto bd
	}
	dl = bg + base.I32_wrap_i64(ak)
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dm != f4 {
		goto bf
	}
	dn = 0
	eW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ca = gZ + base.I64_extend_i32_s(do-dp)
	if base.B2i32(base.B2i32(eW == 0) == dn)&base.B2i32(eW <= ca) == dn {
		goto bg
	}
	bi = do
	dq = dp
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca + base.I64_extend_i32_s(dq-bi)
	ds = -1
bi:
	if ds < 0 {
		A = g
		B = h
		C = q
		goto c
	}
bj:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= g0 {
		goto bk
	}
bl:
	switch s - 65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto bm
	default:
		j = e
		k = g
		l = h
	case 23, 47, 55:
		as = 16
		goto h
	case 26, 34, 50:
		goto bn
	case 35, 52:
		goto bo
	case 40:
		goto bp
	case 46:
		goto bq
	}
a:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	bW = j
	bX = k
	bY = l
	bZ = o + base.B2i32(f != 0)
	cf = base.I64_extend_i32_s(gK-gL) + (g9 + b9)
x:
	i = bW + 1
	E = bX
	F = bY
	o = bZ
	p = x
	n = cf
	goto b
an:
	G = 0
	e = y
	goto d
ao:
	G = 2
	e = T
	goto d
ar:
	G = 1
	e = T
	goto d
aq:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	fV = base.B2i32(a8 == 108)
	if a8 == 108 {
		goto br
	}
	c5 = T
bs:
	if a8 == 108 {
		goto bt
	}
	c6 = 1
bu:
	G = c6
	e = c5
	goto d
ap:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	fU = base.B2i32(a7 == 104)
	if a7 == 104 {
		goto bv
	}
	c3 = T
bw:
	if a7 == 104 {
		goto bx
	}
	c4 = -1
by:
	G = c4
	e = c3
	goto d
bv:
	c3 = y + 2
	goto bw
bx:
	c4 = -2
	goto by
br:
	c5 = y + 2
	goto bs
bt:
	c6 = 3
	goto bu
aX:
	H = 1
	goto aY
a2:
	if f == 0 {
		bW = e
		bX = g
		bY = h
		bZ = o
		cf = n
		goto x
	}
	switch H + 2 {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2, 3:
		goto bB
	default:
		bW = e
		bX = g
		bY = h
		bZ = o
		cf = n
		goto x
	case 5:
		goto bC
	}
a1:
	c7 = 1
	if S <= c7 {
		goto bD
	}
	c8 = S
bE:
	aq = c8
	b9 = n
	goto w
aZ:
	s = U | 32
	goto a0
bD:
	c8 = c7
	goto bE
bC:
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	i = e + 1
	E = g
	F = h
	p = x
	goto b
bB:
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(n)
	i = e + 1
	E = g
	F = h
	p = x
	goto b
bA:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	i = e + 1
	E = g
	F = h
	p = x
	goto b
bz:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(n)
	i = e + 1
	E = g
	F = h
	p = x
	goto b
a3:
	da = c9
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bf = fZ
	goto ba
bF:
	eT = b8 + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if eU == 0 {
		be = bd
		goto y
	}
	eV = eU - eT
	if base.I64_extend_i32_s(bd-V) <= eV {
		be = bd
		goto y
	}
	be = V + base.I32_wrap_i64(eV)
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eT + base.I64_extend_i32_s(df-V)
	if uint32(V) <= uint32(df) {
		goto bG
	}
bH:
	dg = bb
	goto a9
a7:
	m.StepsLeft = c - 1
	bb = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= bb {
		goto bF
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = f0
	de = f1
	goto a8
bG:
	*(*uint8)(unsafe.Add(a, uint32(V-1))) = uint8(bb)
	goto bH
bb:
	di = dh - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	dj = di
	goto bc
bd:
	dl = dk
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm + 1
	goto bj
bI:
	eX = ca + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if eY == 0 {
		bk = bj
		goto z
	}
	eZ = eY - eX
	if base.I64_extend_i32_s(bj-W) <= eZ {
		bk = bj
		goto z
	}
	bk = W + base.I32_wrap_i64(eZ)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eX + base.I64_extend_i32_s(dr-W)
	if uint32(W) <= uint32(dr) {
		goto bJ
	}
bK:
	ds = bh
	goto bi
bg:
	m.StepsLeft = c - 1
	bh = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= bh {
		goto bI
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bi = f5
	dq = f6
	goto bh
bJ:
	*(*uint8)(unsafe.Add(a, uint32(W-1))) = uint8(bh)
	goto bK
bk:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f7 - 1
	goto bl
k:
	gf = base.B2i32(s != 99)
	if s != 99 {
		goto bL
	}
	Y = aq + 1
bM:
	if H == 1 {
		goto bN
	}
	if q != 0 {
		goto bO
	}
	if f != 0 {
		goto bP
	}
bQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bR != gD {
		goto bR
	}
	eq = 0
	fc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	es = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ce = g6 + base.I64_extend_i32_s(er-es)
	if base.B2i32(base.B2i32(fc == 0) == eq)&base.B2i32(fc <= ce) == eq {
		goto bS
	}
	bT = er
	et = es
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce + base.I64_extend_i32_s(et-bT)
	ev = -1
bU:
	ew = ev
bV:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ew+d+17))))
	if gH != 0 {
		goto bQ
	}
	aB = 0
	aC = aB
	af = aB
	t = aB
	w = aB
l:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if 0 <= g7 {
		goto bW
	}
	ez = ex
bX:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fg = g8 + base.I64_extend_i32_s(ez-gI)
	if base.B2i32(fg == 0)|base.B2i32(gf|base.B2i32(ak == fg) == 0) != 0 {
		aD = t
		aE = w
		aF = q
		ag = o
		goto g
	}
	if q != 0 {
		goto bY
	}
bZ:
	if s == 99 {
		j = X
		k = t
		l = w
		goto a
	}
	if t != 0 {
		goto b0
	}
b1:
	if w == 0 {
		goto b2
	}
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(af+w))) = uint8(gJ)
	j = X
	k = t
	l = w
	goto a
A:
	r = dv
	bo = dC
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bo == 0 {
		goto b3
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at != 45 {
		goto b4
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if base.B2i32(au == 0)|base.B2i32(au == 93) != 0 {
		bq = r
		br = 45
		goto C
	}
	dE = 1
	dF = r + dE
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(r-dE))))
	if uint32(au) <= uint32(dG) {
		goto b5
	}
	bp = dG
b6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(bp+(cr|1)))) = uint8(bn)
	dH = bp + 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if uint32(dH) < uint32(dI) {
		bp = dH
		goto b6
	}
	dJ = dI
b7:
	bq = dF
	br = dJ
C:
	*(*uint8)(unsafe.Add(a, uint32(d+16+br)+1)) = uint8(bn)
	r = bq
	bo = 0
	goto B
b8:
	bn = base.B2i32(ar == 0)
	dC = 1
	goto A
bm:
	m.StepsLeft = c - 1
	fh = Fn1057(m, b, H, 0)
	a = m.M
	c = m.StepsLeft
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g2 == 0-base.I64_extend_i32_s(gc-gd) {
		aD = g
		aE = h
		aF = q
		ag = o
		goto g
	}
	if f == 0 {
		j = e
		k = g
		l = h
		goto a
	}
	switch H {
	case 0:
		goto b9
	case 1:
		goto ca
	case 2:
		goto cb
	default:
		j = e
		k = g
		l = h
		goto a
	}
h:
	m.StepsLeft = c - 1
	al = Fn1007(m, b, as, 0, -1)
	a = m.M
	c = m.StepsLeft
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g1 == 0-base.I64_extend_i32_s(ga-gb) {
		aD = g
		aE = h
		aF = q
		ag = o
		goto g
	}
	dB = 0
	if base.B2i32(f == dB)|base.B2i32(s != 112) == dB {
		goto cc
	}
	if f == 0 {
		j = e
		k = g
		l = h
		goto a
	}
	switch H + 2 {
	case 0:
		goto cd
	case 1:
		goto ce
	case 2, 3:
		goto cf
	default:
		j = e
		k = g
		l = h
		goto a
	case 5:
		goto cg
	}
bp:
	as = 0
	goto h
bo:
	as = 10
	goto h
bq:
	as = 8
	goto h
bn:
	dt = s - 99
	if dt != 16 {
		goto ch
	}
	du = 0
ci:
	if du == 0 {
		goto cj
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ar = base.B2i32(bm == 94)
	base.MemoryFill(m, d+16, ar, int32(257))
	f9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f9)
	if bm == 94 {
		goto ck
	}
	dv = e + 1
cl:
	if bm == 94 {
		goto cm
	}
	dw = 1
cn:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e+dw))))
	if dx != 45 {
		goto co
	}
	dy = base.B2i32(ar == 0)
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(dy)
	dA = dy
cp:
	bn = dA
	dC = 0
	goto A
ch:
	du = dt
	goto ci
cj:
	base.MemoryFill(m, d+16, int32(255), int32(257))
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f8)
	if s != 115 {
		X = e
		goto k
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(cs))) = bl
	*(*uint8)(unsafe.Add(a, uint32(cs)+4)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(bl)
	X = e
	goto k
ck:
	dv = e + 2
	goto cl
cq:
	dz = base.B2i32(ar == 0)
	*(*uint8)(unsafe.Add(a, uint32(d)+110)) = uint8(dz)
	dA = dz
	goto cp
cm:
	dw = 2
	goto cn
co:
	if dx == 93 {
		goto cq
	}
	goto b8
cc:
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(al)
	j = e
	k = g
	l = h
	goto a
cg:
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	j = e
	k = g
	l = h
	goto a
cf:
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(al)
	j = e
	k = g
	l = h
	goto a
ce:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(al)
	j = e
	k = g
	l = h
	goto a
cd:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(al)
	j = e
	k = g
	l = h
	goto a
cb:
	m.StepsLeft = c - 1
	ge = Fn977(m, 8635263, 25925896)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*float64)(unsafe.Add(a, uint32(f))) = fh
	j = e
	k = g
	l = h
	goto a
b9:
	*(*float32)(unsafe.Add(a, uint32(f))) = base.F32_demote_f64(fh)
	j = e
	k = g
	l = h
	goto a
b3:
	dD = 1
	r = r + dD
	bo = dD
	goto B
b4:
	if at == 0 {
		A = g
		B = h
		C = q
		goto c
	}
	if at != 93 {
		bq = r
		br = at
		goto C
	}
	X = r
	goto k
b5:
	dJ = au
	goto b7
bL:
	Y = 31
	goto bM
bN:
	if q != 0 {
		goto cr
	}
	dL = f
cs:
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = 0
	dM = 0
	v = dL
	bs = Y
ct:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = dM
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt != gg {
		goto cu
	}
	dN = 0
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cb = g3 + base.I64_extend_i32_s(dO-dP)
	if base.B2i32(base.B2i32(e0 == 0) == dN)&base.B2i32(e0 <= cb) == dN {
		goto cv
	}
	bv = dO
	dQ = dP
cw:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb + base.I64_extend_i32_s(dQ-bv)
	dS = -1
cx:
	by = dS
cy:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(d+by+17))))
	if gk == 0 {
		goto cz
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(by)
	I = d + 12
	bz = d + 11
	dT = d + 288
	if dT != 0 {
		goto cA
	}
	ab = 25950260
cB:
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bz == 0 {
		goto cC
	}
	if av != 0 {
		goto cD
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bB = base.I32_extend8_s(bA)
	if 0 <= bB {
		goto cE
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl+52)+92))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	if gn == 0 {
		goto cF
	}
	dU = bA - 194
	if 50 < uint32(dU) {
		goto i
	}
	gp = *(*int32)(unsafe.Add(a, uint32(dU<<2)+uint32(_consts[4])))
	d2 = gp
cG:
	*(*int32)(unsafe.Add(a, uint32(ab))) = d2
	z = -2
f:
	if z == -2 {
		goto D
	}
	if z == -1 {
		goto ah
	}
	if v != 0 {
		goto cH
	}
	ay = Z
cI:
	if base.B2i32(q == 0)|base.B2i32(ay != bs) != 0 {
		Z = ay
		goto D
	}
	d3 = 1
	d4 = bs<<(uint(d3)%32) | d3
	m.StepsLeft = c - 1
	d5 = Fn1064(m, v, d4<<2)
	a = m.M
	c = m.StepsLeft
	if d5 != 0 {
		dM = ay
		v = d5
		bs = d4
		goto ct
	}
	A = v
	B = 0
	C = 1
	goto c
cr:
	m.StepsLeft = c - 1
	dK = Fn1061(m, Y<<2)
	a = m.M
	c = m.StepsLeft
	if dK == 0 {
		goto q
	}
	dL = dK
	goto cs
cz:
	d6 = 0
	d7 = d + 288
	if d7 != 0 {
		goto cJ
	}
	d8 = 0
cK:
	if d8 == 0 {
		aC = v
		af = Z
		t = v
		w = d6
		goto l
	}
	eA = d6
	goto r
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt + 1
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	by = gh
	goto cy
cL:
	e1 = cb + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if e2 == 0 {
		bx = bw
		goto E
	}
	e3 = e2 - e1
	if base.I64_extend_i32_s(bw-aa) <= e3 {
		bx = bw
		goto E
	}
	bx = aa + base.I32_wrap_i64(e3)
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	dR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e1 + base.I64_extend_i32_s(dR-aa)
	if uint32(aa) <= uint32(dR) {
		goto cM
	}
cN:
	dS = bu
	goto cx
cv:
	m.StepsLeft = c - 1
	bu = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= bu {
		goto cL
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bv = gi
	dQ = gj
	goto cw
cM:
	*(*uint8)(unsafe.Add(a, uint32(aa-1))) = uint8(bu)
	goto cN
cA:
	ab = dT
	goto cB
F:
	z = d1
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(gq+40))) = 25
	d1 = -1
	goto F
cC:
	if av != 0 {
		goto i
	}
	z = 0
	goto f
cD:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	dW = int32(uint32(dV) >> 3)
	if 7 < uint32(dW-16|(av>>26+dW)) {
		goto i
	}
	aw = 0
	dX = av
	bC = d + 12
	dY = dV
cO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ax = dY&255 - 128 | dX<<6
	if 0 <= ax {
		goto cP
	}
	if aw == 0 {
		d2 = ax
		goto cG
	}
	dZ = 1
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	if d0 < -64 {
		aw = aw - dZ
		dX = ax
		bC = bC + dZ
		dY = d0
		goto cO
	}
	goto i
cE:
	if I != 0 {
		goto cQ
	}
cR:
	z = base.B2i32(bB != 0)
	goto f
cQ:
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	goto cR
cF:
	if I == 0 {
		d1 = 1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB & 57343
	z = 1
	goto f
cP:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	if I != 0 {
		goto cS
	}
cT:
	z = 1 - aw
	goto f
cS:
	*(*int32)(unsafe.Add(a, uint32(I))) = ax
	goto cT
cH:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(v+Z<<2))) = gr
	ay = Z + 1
	goto cI
cJ:
	gs = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = gs
	goto cK
bO:
	m.StepsLeft = c - 1
	d9 = Fn1061(m, Y)
	a = m.M
	c = m.StepsLeft
	if d9 == 0 {
		goto q
	}
	ea = 0
	J = d9
	bD = Y
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = ea
cV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bE != gt {
		goto cW
	}
	eb = 0
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cc = g4 + base.I64_extend_i32_s(ec-ed)
	if base.B2i32(base.B2i32(e4 == 0) == eb)&base.B2i32(e4 <= cc) == eb {
		goto cX
	}
	bG = ec
	ee = ed
cY:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc + base.I64_extend_i32_s(ee-bG)
	eg = -1
cZ:
	bJ = eg
c0:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(d+bJ+17))))
	if gx == 0 {
		goto c1
	}
	*(*uint8)(unsafe.Add(a, uint32(J+az))) = uint8(bJ)
	bK = az + 1
	if bD != bK {
		az = bK
		goto cV
	}
	eh = 1
	ei = bD<<(uint(eh)%32) | eh
	m.StepsLeft = c - 1
	ej = Fn1064(m, J, ei)
	a = m.M
	c = m.StepsLeft
	if ej != 0 {
		ea = bK
		J = ej
		bD = ei
		goto cU
	}
	A = 0
	B = J
	C = 1
	goto c
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE + 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	bJ = gu
	goto c0
c2:
	e5 = cc + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if e6 == 0 {
		bI = bH
		goto G
	}
	e7 = e6 - e5
	if base.I64_extend_i32_s(bH-ac) <= e7 {
		bI = bH
		goto G
	}
	bI = ac + base.I32_wrap_i64(e7)
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	ef = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e5 + base.I64_extend_i32_s(ef-ac)
	if uint32(ac) <= uint32(ef) {
		goto c3
	}
c4:
	eg = bF
	goto cZ
cX:
	m.StepsLeft = c - 1
	bF = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= bF {
		goto c2
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bG = gv
	ee = gw
	goto cY
c3:
	*(*uint8)(unsafe.Add(a, uint32(ac-1))) = uint8(bF)
	goto c4
c1:
	aC = J
	af = az
	t = 0
	w = J
	goto l
bP:
	aA = 0
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bL != gy {
		goto c6
	}
	ek = 0
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	em = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cd = g5 + base.I64_extend_i32_s(el-em)
	if base.B2i32(base.B2i32(e8 == 0) == ek)&base.B2i32(e8 <= cd) == ek {
		goto c7
	}
	bN = el
	en = em
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd + base.I64_extend_i32_s(en-bN)
	ep = -1
c9:
	bQ = ep
da:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d+bQ+17))))
	if gC != 0 {
		goto db
	}
	aC = f
	af = aA
	t = 0
	w = f
	goto l
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL + 1
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	bQ = gz
	goto da
dc:
	e9 = cd + 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if fa == 0 {
		bP = bO
		goto H
	}
	fb = fa - e9
	if base.I64_extend_i32_s(bO-ad) <= fb {
		bP = bO
		goto H
	}
	bP = ad + base.I32_wrap_i64(fb)
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	eo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9 + base.I64_extend_i32_s(eo-ad)
	if uint32(ad) <= uint32(eo) {
		goto dd
	}
de:
	ep = bM
	goto c9
c7:
	m.StepsLeft = c - 1
	bM = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= bM {
		goto dc
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bN = gA
	en = gB
	goto c8
dd:
	*(*uint8)(unsafe.Add(a, uint32(ad-1))) = uint8(bM)
	goto de
db:
	*(*uint8)(unsafe.Add(a, uint32(aA+f))) = uint8(bQ)
	aA = aA + 1
	goto c5
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	ew = gE
	goto bV
df:
	fd = ce + 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if fe == 0 {
		bV = bU
		goto I
	}
	ff = fe - fd
	if base.I64_extend_i32_s(bU-ae) <= ff {
		bV = bU
		goto I
	}
	bV = ae + base.I32_wrap_i64(ff)
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fd + base.I64_extend_i32_s(eu-ae)
	if uint32(ae) <= uint32(eu) {
		goto dg
	}
dh:
	ev = bS
	goto bU
bS:
	m.StepsLeft = c - 1
	bS = Fn986(m, b)
	a = m.M
	c = m.StepsLeft
	if 0 <= bS {
		goto df
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bT = gF
	et = gG
	goto bT
dg:
	*(*uint8)(unsafe.Add(a, uint32(ae-1))) = uint8(bS)
	goto dh
bW:
	ey = ex - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	ez = ey
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(t+af<<2))) = 0
	goto b1
b2:
	j = X
	k = t
	l = 0
	goto a
af:
	eC = o
	goto ag
ad:
	b0 = K + 68
di:
	fi++
	if fi&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	gM = 0
	gN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(b0))), base.Ui32(b1), base.Ui32(gM)))
	if b1 != gN {
		goto di
	}
	if b1&1073741824 != 0 {
		goto dj
	}
dk:
	goto ae
dj:
	gO = base.AtomicNotify(m, b0, int32(0), int32(1))
	goto dk
}
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, hg, c, hh, ci, cj, ck, F, Q, hi, aL, hj, hk, hl, bh, G int32
	var cl, hm, hn, bi, aM, bj, aN, bk, ho, hp, cm, hq, cn, hr, co, cp int32
	var hs, bl, cq, cr, cs, ct, cu, cv, R, bm, ht, aO, A, cw, hu, aP int32
	var hv, hw, cx, hx, hy, hz, hA, hB, hC, hD, hE, hF, S, cy, hG, cz int32
	var cA, aQ, hH, hI, hJ, bn, cB, cC, cD, hK, cE, aR, hL, aS, hM, T int32
	var bo, cF, cG, cH, cI, bp, cJ, cK, cL, hN, cM, aT, hO, aU, hP, U int32
	var bq, cN, cO, cP, cQ, br, cR, cS, cT, hQ, cU, f, cV, H, hR, hS int32
	var cW, hT, hU, hV, hW, o, cX, bs, hX, hY, cY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, V, cZ, c0, c1, bt, h8, c2, h9, c3, W, c4, ia int32
	var c5, aV, ib, aW, ic, X, bu, c6, c7, c8, c9, bv, da, db, dc, id int32
	var dd, aX, ie, aY, ig, Y, bw, de, df, dg, dh, bx, di, dj, dk, ih int32
	var dl, g, dm, I, ii, ij, dn, ik, il, im, in, p, do, by, io, ip int32
	var dp, iq, ir, is, it, iu, iv, iw, ix, iy, Z, dq, dr, ds, bz, iz int32
	var dt, iA, du, aa, dv, iB, dw, aZ, iC, a0, iD, ab, bA, dx, dy, dz int32
	var dA, bB, dB, dC, dD, iE, dE, a1, iF, a2, iG, ac, bC, dF, dG, dH int32
	var dI, bD, dJ, dK, dL, iH, dM, h, dN, J, iI, iJ, dO, iK, iL, iM int32
	var iN, q, dP, bE, iO, iP, dQ, iQ, iR, iS, iT, iU, iV, iW, iX, iY int32
	var ad, dR, dS, dT, bF, iZ, dU, i0, dV, ae, dW, dX, i1, dY, a3, i2 int32
	var a4, i3, af, bG, dZ, d0, d1, d2, bH, d3, d4, d5, i4, d6, a5, i5 int32
	var a6, i6, ag, bI, d7, d8, d9, ea, bJ, eb, ec, ed, i7, ee, i, ef int32
	var K, i8, i9, eg, ja, jb, jc, jd, r, eh, bK, je, jf, ei, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, ah, ej, ek, el, bL, jp, em, jq, en int32
	var ai, eo, ep, jr, eq, a7, js, a8, jt, aj, bM, er, es, et, eu, bN int32
	var ev, ew, ex, ju, ey, a9, jv, ba, jw, ak, bO, ez, eA, eB, eC, bP int32
	var eD, eE, eF, jx, eG, j, eH, L, jy, jz, eI, jA, jB, jC, jD, s int32
	var eJ, bQ, jE, jF, eK, jG, jH, jI, jJ, jK, jL, jM, jN, jO, al, eL int32
	var eM, eN, bR, jP, eO, jQ, eP, am, eQ, jR, eR, bb, jS, bc, jT, an int32
	var bS, eS, eT, eU, eV, bT, eW, eX, eY, jU, eZ, bd, jV, be, jW, ao int32
	var bU, e0, e1, e2, e3, bV, e4, e5, e6, jX, e7, k, e8, N, jY, jZ int32
	var e9, j0, j1, j2, j3, t, fa, bW, j4, j5, fb, j6, j7, j8, j9, ka int32
	var kb, kc, kd, ke, ap, fc, fd, fe, bX, kf, ff, kg, fg, aq, fh, kh int32
	var fi, fj, ar, bY, ki, bZ, kj, fk, as, b0, kk, b1, kl, fl, l, u int32
	var fm, fn, km, kn, ko, kp, fo, kq, kr, ks, kt, ku, kv, kw, kx, fp int32
	var ky, kz, kA, kB, fq, fr, b2, at, kC, b3, au, kD, b4, fs, ft, kE int32
	var fu, fv, kF, kG, kH, v, fw, kI, fx, fy, w, fz, kJ, kK, fA, kL int32
	var kM, fB, fC, fD, fE, fF, B, fG, kN, kO, fH, fI, av, b5, kP, b6 int32
	var kQ, fJ, aw, b7, kR, b8, kS, fK, n, x, fL, fM, kT, kU, kV, kW int32
	var fN, kX, kY, kZ, k0, k1, k2, k3, k4, fO, k5, k6, k7, k8, fP, fQ int32
	var b9, ax, k9, ca, ay, la, cb, fR, fS, lb, fT, fU, lc, ld, le, y int32
	var fV, lf, fW, fX, z, fY, lg, lh, fZ, li, lj, f0, f1, f2, f3, f4 int32
	var bf, d, lk, ll int32
	var f5, f6, C, cc, bg, f7, f8, lm, az, f9, ga, gb, ln, aA, gc, gd int64
	var ge, gf, gg, gh, lo, aB, gi, gj, gk, lp, aC, gl, gm, gn, gp, gq int64
	var gr, lq, aD, gs, gt, gu, lr, aE, gv, gw, gx, gy, gz, gA, ls, aF int64
	var gB, gC, gD, lt, aG, gE, gF, gG, gH, gI, gJ, lu, aH, gK, gL, gM int64
	var lv, aI, gN, gO, gP, gQ, gR, gS, lw, aJ, gT, gU, gV, lx, aK, gW int64
	var gX, gY, gZ, g0, ly, cd, g1, g2, g3, lz, ce, g4, g5, g6, cf, g7 int64
	var O, g8, lA, cg, g9, ha, hb, lB, ch, hc, hd, he, P int64
	var lC, D, hf, E float64
	_, _ = kI, lf
	e = 0
	hg = m.G0
	c = hg - 32
	m.G0 = c
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ci = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + ci
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + ci
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hh
	if l1 != 0 {
		goto G
	}
	cj = 8637704
H:
	f5 = *(*int64)(unsafe.Add(a, uint32(cj)))
	ck = c + 20
	if f5&-4294967296 != -498216206336 {
		goto s
	}
	F = base.I32_wrap_i64(f5)
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	hi = *(*int32)(unsafe.Add(a, uint32(Q)))
	aL = *(*int32)(unsafe.Add(a, uint32(hi)))
	if base.B2i32(25493792 <= uint32(aL))&base.B2i32(uint32(aL) < 25494656) != 0 {
		aN = F
		bk = Q
		goto B
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if hj&48 != 0 {
		bi = F
		aM = aL
		bj = Q
		goto C
	}
	hk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if hl != 25437567 {
		bi = F
		aM = aL
		bj = Q
		goto C
	}
	bh = F
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	G = Fn5120(m, bh)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto J
	}
K:
	if G == 0 {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	hm = *(*int32)(unsafe.Add(a, uint32(cl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	bi = G
	aM = hn
	bj = cl
C:
	if uint32(aM) < 25493792 {
		goto s
	}
	if uint32(aM) < 25494656 {
		aN = bi
		bk = bj
		goto B
	}
s:
	cv = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 636, cv)
	a = m.M
	b = m.StepsLeft
	R = cv
i:
	if R == 0 {
		d = e
		goto a
	}
	if uint32(l1) <= 1 {
		goto M
	}
	bm = l2 + 24
N:
	ht = m.G0
	aO = ht - 16
	m.G0 = aO
	A = *(*int32)(unsafe.Add(a, uint32(ck)))
	cw = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if cw != 0 {
		S = cw
		goto j
	}
	m.StepsLeft = b - 1
	hu = Fn5319(m, A)
	a = m.M
	b = m.StepsLeft
	if hu != 0 {
		goto O
	}
	aP = 0
	hv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv-16))))
	if hw&8 == aP {
		S = aP
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A+16)))
	hx = *(*int32)(unsafe.Add(a, uint32(cx)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hz != 25489056 {
		S = aP
		goto j
	}
	hA = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if hA == 0 {
		S = aP
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cx+16)))
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hB)+8))))
	hD = *(*int32)(unsafe.Add(a, uint32(A+32)))
	m.StepsLeft = b - 1
	hE = Fn5317(m, A)
	a = m.M
	b = m.StepsLeft
	hF = base.I32_div_u_s(hC-hD, hE)
	S = hF
j:
	C = *(*int64)(unsafe.Add(a, uint32(bm)))
	if C&-2147483648 == -541165879296 {
		goto P
	}
	cc = C & -4294967296
	if cc == -523986010112 {
		bg = 0
		goto t
	}
	if cc == -541165879296 {
		E = base.F64_convert_i32_s(base.I32_wrap_i64(C))
		goto k
	}
	if uint64(C) < 18446743528248705024 {
		goto Q
	}
	if cc != -489626271744 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))))
	if cy&2048 == 0 {
		goto D
	}
	E = base.F64_convert_i32_u(int32(uint32(cy) >> 16))
k:
	if base.F64_lt(E, float64(0))|base.F64_ge(E, float64(9.007199254740992e+15)) == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, 0)
	a = m.M
	b = m.StepsLeft
S:
	aQ = 0
u:
	m.G0 = aO + 16
	if aQ == 0 {
		d = e
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	bn = *(*int32)(unsafe.Add(a, uint32(hJ)))
	cB = 25494368
	if uint32(bn) < uint32(cB) {
		goto T
	}
	cC = cB
U:
	if uint32(bn) < 25494080 {
		goto V
	}
	cD = cC
W:
	hK = base.I32_div_s(bn-cD, int32(24))
	switch hK {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	default:
	case 9:
		goto ad
	case 10:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(lk))) = ll
	m.G0 = c + 32
	m.StepsLeft = b
	return d
G:
	cj = l2 + 16
	goto H
L:
	cu = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, cu)
	a = m.M
	b = m.StepsLeft
	R = cu
	goto i
B:
	ho = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho-16))))
	if hp&8 != 0 {
		goto l
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(aN+16)))
	if f6&-4294967296 == -515396075520 {
		goto l
	}
	cm = base.I32_wrap_i64(f6)
	if cm == 0 {
		goto l
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(cm+40))))
	if hq&8 == 0 {
		goto l
	}
	cn = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 602, cn)
	a = m.M
	b = m.StepsLeft
	R = cn
	goto i
J:
	if bh != G {
		bh = G
		goto I
	}
	goto K
l:
	hr = *(*int32)(unsafe.Add(a, uint32(bk)))
	co = *(*int32)(unsafe.Add(a, uint32(hr)))
	if base.B2i32(uint32(co) < 25494080)|base.B2i32(25494368 <= uint32(co)) == 0 {
		cp = 0
		m.StepsLeft = b - 1
		Fn1069(m, l0, 603, cp)
		a = m.M
		b = m.StepsLeft
		R = cp
		goto i
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(hs)))
	cq = 25494368
	if uint32(bl) < uint32(cq) {
		goto af
	}
	cr = cq
ag:
	if uint32(bl) < 25494080 {
		goto ah
	}
	cs = cr
ai:
	ct = base.I32_div_s(bl-cs, int32(24))
	if base.B2i32(uint32(ct) < 6)|base.B2i32(uint32(ct-9) < 2) != 0 {
		goto aj
	}
	goto s
af:
	cr = 25494080
	goto ag
ah:
	cs = 25493792
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(ck))) = aN
	R = 1
	goto i
M:
	bm = 8637704
	goto N
O:
	cA = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 605, cA)
	a = m.M
	b = m.StepsLeft
	aQ = cA
	goto u
t:
	if uint64(base.I64_extend_i32_u(S)) <= uint64(bg) {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(c+8))) = uint32(bg)
	aQ = 1
	goto u
P:
	bg = C & 2147483647
	goto t
R:
	bg = base.I64_trunc_sat_f64_u(E)
	goto t
Q:
	D = base.F64_reinterpret_i64(C)
al:
	if base.F64_eq(D, float64(0)) != 0 {
		E = float64(0)
		goto k
	}
	if base.F64_eq(D, D) != 0 {
		goto am
	}
	hf = float64(0)
an:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(D)&9223372036854775807) {
		E = hf
		goto k
	}
	E = base.F64_add(base.F64_trunc(D), float64(0))
	goto k
D:
	m.StepsLeft = b - 1
	hG = Fn1672(m, l0, bm, aO+8)
	a = m.M
	b = m.StepsLeft
	if hG == 0 {
		goto S
	}
	lC = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	D = lC
	goto al
am:
	hf = D
	goto an
ak:
	cz = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, cz)
	a = m.M
	b = m.StepsLeft
	aQ = cz
	goto u
h:
	d = 1
	goto a
ae:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto ao
	}
	fI = l2 + 32
ap:
	m.StepsLeft = b - 1
	av = Fn5385(m, l0, fI)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		d = e
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if b5 == 0 {
		goto aq
	}
	kP = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(b5) < 3 {
		goto ar
	}
	b6 = kP
as:
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(b6))))
	if b5 != 1 {
		goto at
	}
	cg = g8
au:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if kQ&8 != 0 {
		goto av
	}
	g9 = cg
aw:
	ha = g9
ax:
	if uint32(l1) <= 3 {
		goto ay
	}
	fJ = l2 + 40
az:
	m.StepsLeft = b - 1
	aw = Fn5385(m, l0, fJ)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		d = e
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if b7 == 0 {
		goto aA
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(b7) < 3 {
		goto aB
	}
	b8 = kR
aC:
	hb = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	if b7 != 1 {
		goto aD
	}
	ch = hb
aE:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if kS&8 != 0 {
		goto aF
	}
	hc = ch
aG:
	hd = hc
aH:
	fK = 24
	n = c + fK
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(x+fK)))
	if fL != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	kU = Fn5319(m, x)
	a = m.M
	b = m.StepsLeft
	if kU != 0 {
		goto aJ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(kV-16))))
	if kW&8 == 0 {
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x+16)))
	kX = *(*int32)(unsafe.Add(a, uint32(fN)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	if kZ != 25489056 {
		goto v
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(x+48)))
	if k0 == 0 {
		goto v
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fN+16)))
	k2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k1)+8))))
	k3 = *(*int32)(unsafe.Add(a, uint32(x+32)))
	m.StepsLeft = b - 1
	k4 = Fn5317(m, x)
	a = m.M
	b = m.StepsLeft
	fO = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(fO)
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(k5)
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(fO)
	k6 = base.I32_div_u_s(k2-k3, k4)
	*(*int32)(unsafe.Add(a, uint32(n))) = k6
w:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if k7 != 0 {
		goto aK
	}
	fP = 602
aL:
	m.StepsLeft = b - 1
	Fn11038(m, l0, fP, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ad:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto aM
	}
	fj = l2 + 32
aN:
	m.StepsLeft = b - 1
	ar = Fn5385(m, l0, fj)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		d = e
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bY == 0 {
		goto aO
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(bY) < 3 {
		goto aP
	}
	bZ = ki
aQ:
	g0 = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	if bY != 1 {
		goto aR
	}
	cd = g0
aS:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if kj&8 != 0 {
		goto aT
	}
	g1 = cd
aU:
	g2 = g1
aV:
	if uint32(l1) <= 3 {
		goto aW
	}
	fk = l2 + 40
aX:
	m.StepsLeft = b - 1
	as = Fn5385(m, l0, fk)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		d = e
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if b0 == 0 {
		goto aY
	}
	kk = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(b0) < 3 {
		goto aZ
	}
	b1 = kk
a0:
	g3 = int64(*(*uint32)(unsafe.Add(a, uint32(b1))))
	if b0 != 1 {
		goto a1
	}
	ce = g3
a2:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if kl&8 != 0 {
		goto a3
	}
	g4 = ce
a4:
	g5 = g4
a5:
	fl = 24
	l = c + fl
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(u+fl)))
	if fm != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	kn = Fn5319(m, u)
	a = m.M
	b = m.StepsLeft
	if kn != 0 {
		goto a7
	}
	ko = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko-16))))
	if kp&8 == 0 {
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, uint32(u+16)))
	kq = *(*int32)(unsafe.Add(a, uint32(fo)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	if ks != 25489056 {
		goto x
	}
	kt = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if kt == 0 {
		goto x
	}
	ku = *(*int32)(unsafe.Add(a, uint32(fo+16)))
	kv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ku)+8))))
	kw = *(*int32)(unsafe.Add(a, uint32(u+32)))
	m.StepsLeft = b - 1
	kx = Fn5317(m, u)
	a = m.M
	b = m.StepsLeft
	fp = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(fp)
	ky = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(ky)
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(fp)
	kz = base.I32_div_u_s(kv-kw, kx)
	*(*int32)(unsafe.Add(a, uint32(l))) = kz
y:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if kA != 0 {
		goto a8
	}
	fq = 602
a9:
	m.StepsLeft = b - 1
	Fn11038(m, l0, fq, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ac:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto ba
	}
	bb = l2 + 32
bb:
	gR = *(*int64)(unsafe.Add(a, uint32(bb)))
	if gR&-4294967296 == -541165879296 {
		goto bc
	}
	jS = m.G0
	bc = jS - 16
	m.G0 = bc
	gS = *(*int64)(unsafe.Add(a, uint32(bb)))
	if 18446743528248705024 <= uint64(gS) {
		goto bd
	}
	aJ = gS
be:
	an = base.I32_wrap_i64(int64(uint64(aJ)>>52)) & 2047
	if base.B2i32(uint32(an) < 1023)|base.B2i32(1106 < uint32(an)) != 0 {
		goto bf
	}
	bS = (an - 1023) & 65535
	eS = 52
	if 1076 <= uint32(an) {
		goto bg
	}
	gT = int64(uint64(aJ) >> (uint(base.I64_extend_i32_u(eS-bS)) % 64))
bh:
	eT = base.I32_wrap_i64(gT)
	eU = 1
	eV = eU << (uint(bS) % 32)
	if uint32(an) < 1055 {
		goto bi
	}
	bT = eT
bj:
	if aJ < 0 {
		goto bk
	}
	eW = bT
bl:
	eX = eW
bm:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = eX
	eY = 1
bn:
	m.G0 = bc + 16
	if eY == 0 {
		d = e
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eZ = jU
bo:
	if uint32(l1) <= 3 {
		goto bp
	}
	bd = l2 + 40
bq:
	gU = *(*int64)(unsafe.Add(a, uint32(bd)))
	if gU&-4294967296 == -541165879296 {
		goto br
	}
	jV = m.G0
	be = jV - 16
	m.G0 = be
	gV = *(*int64)(unsafe.Add(a, uint32(bd)))
	if 18446743528248705024 <= uint64(gV) {
		goto bs
	}
	aK = gV
bt:
	ao = base.I32_wrap_i64(int64(uint64(aK)>>52)) & 2047
	if base.B2i32(uint32(ao) < 1023)|base.B2i32(1106 < uint32(ao)) != 0 {
		goto bu
	}
	bU = (ao - 1023) & 65535
	e0 = 52
	if 1076 <= uint32(ao) {
		goto bv
	}
	gW = int64(uint64(aK) >> (uint(base.I64_extend_i32_u(e0-bU)) % 64))
bw:
	e1 = base.I32_wrap_i64(gW)
	e2 = 1
	e3 = e2 << (uint(bU) % 32)
	if uint32(ao) < 1055 {
		goto bx
	}
	bV = e1
by:
	if aK < 0 {
		goto bz
	}
	e4 = bV
bA:
	e5 = e4
bB:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e5
	e6 = 1
bC:
	m.G0 = be + 16
	if e6 == 0 {
		d = e
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e7 = jX
bD:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if e8 != 0 {
		goto bE
	}
	N = 0
	jY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY-16))))
	if jZ&8 != 0 {
		t = N
		goto b
	}
	gX = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if gX&-4294967296 == -515396075520 {
		t = N
		goto b
	}
	e9 = base.I32_wrap_i64(gX)
	if e9 == 0 {
		t = N
		goto b
	}
	gY = *(*int64)(unsafe.Add(a, uint32(e9+40)))
	if base.B2i32(gY&8 == 0) == 0 {
		goto bF
	}
	if gY&16 == 0 {
		t = N
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if j0 != 0 {
		t = N
		goto b
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if j1 != 0 {
		t = N
		goto b
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if j2 != 0 {
		t = 1
		goto b
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	t = base.B2i32(j3 != 0)
b:
	fa = t
bG:
	if fa != 0 {
		goto bH
	}
	bW = 596
	j4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4-16))))
	if j5&8 == 0 {
		aq = bW
		goto m
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k+16)))
	j6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if j8 != 25489056 {
		aq = bW
		goto m
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if j9 == 0 {
		aq = bW
		goto m
	}
	ka = *(*int32)(unsafe.Add(a, uint32(fb+16)))
	kb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ka)+8))))
	kc = *(*int32)(unsafe.Add(a, uint32(k+32)))
	kd = *(*int32)(unsafe.Add(a, uint32(k)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	ap = *(*int32)(unsafe.Add(a, uint32(ke)))
	if base.B2i32(uint32(ap) < 25493792)|base.B2i32(25494656 <= uint32(ap)) != 0 {
		goto bI
	}
	fc = 25494368
	if uint32(ap) < uint32(fc) {
		goto bJ
	}
	fd = fc
bK:
	if uint32(ap) < 25494080 {
		goto bL
	}
	fe = fd
bM:
	bX = base.I32_div_s(ap-fe, int32(24))
	if base.B2i32(14 < uint32(bX))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bX)%32))&1 == 0) != 0 {
		goto bN
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bX<<2)+uint32(_consts[6])))
	ff = kf
bO:
	kg = base.I32_div_u_s(kb-kc, ff)
	fg = kg
bP:
	if uint32(eR) < uint32(fg) {
		goto bQ
	}
	aq = 596
m:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aq, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
ab:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto bR
	}
	a7 = l2 + 32
bS:
	gI = *(*int64)(unsafe.Add(a, uint32(a7)))
	if gI&-4294967296 == -541165879296 {
		goto bT
	}
	js = m.G0
	a8 = js - 16
	m.G0 = a8
	gJ = *(*int64)(unsafe.Add(a, uint32(a7)))
	if 18446743528248705024 <= uint64(gJ) {
		goto bU
	}
	aH = gJ
bV:
	aj = base.I32_wrap_i64(int64(uint64(aH)>>52)) & 2047
	if base.B2i32(uint32(aj) < 1023)|base.B2i32(1106 < uint32(aj)) != 0 {
		goto bW
	}
	bM = (aj - 1023) & 65535
	er = 52
	if 1076 <= uint32(aj) {
		goto bX
	}
	gK = int64(uint64(aH) >> (uint(base.I64_extend_i32_u(er-bM)) % 64))
bY:
	es = base.I32_wrap_i64(gK)
	et = 1
	eu = et << (uint(bM) % 32)
	if uint32(aj) < 1055 {
		goto bZ
	}
	bN = es
b0:
	if aH < 0 {
		goto b1
	}
	ev = bN
b2:
	ew = ev
b3:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ew
	ex = 1
b4:
	m.G0 = a8 + 16
	if ex == 0 {
		d = e
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ey = ju
b5:
	if uint32(l1) <= 3 {
		goto b6
	}
	a9 = l2 + 40
b7:
	gL = *(*int64)(unsafe.Add(a, uint32(a9)))
	if gL&-4294967296 == -541165879296 {
		goto b8
	}
	jv = m.G0
	ba = jv - 16
	m.G0 = ba
	gM = *(*int64)(unsafe.Add(a, uint32(a9)))
	if 18446743528248705024 <= uint64(gM) {
		goto b9
	}
	aI = gM
ca:
	ak = base.I32_wrap_i64(int64(uint64(aI)>>52)) & 2047
	if base.B2i32(uint32(ak) < 1023)|base.B2i32(1106 < uint32(ak)) != 0 {
		goto cb
	}
	bO = (ak - 1023) & 65535
	ez = 52
	if 1076 <= uint32(ak) {
		goto cc
	}
	gN = int64(uint64(aI) >> (uint(base.I64_extend_i32_u(ez-bO)) % 64))
cd:
	eA = base.I32_wrap_i64(gN)
	eB = 1
	eC = eB << (uint(bO) % 32)
	if uint32(ak) < 1055 {
		goto ce
	}
	bP = eA
cf:
	if aI < 0 {
		goto cg
	}
	eD = bP
ch:
	eE = eD
ci:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = eE
	eF = 1
cj:
	m.G0 = ba + 16
	if eF == 0 {
		d = e
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eG = jx
ck:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if eH != 0 {
		goto cl
	}
	L = 0
	jy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(jy-16))))
	if jz&8 != 0 {
		s = L
		goto c
	}
	gO = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if gO&-4294967296 == -515396075520 {
		s = L
		goto c
	}
	eI = base.I32_wrap_i64(gO)
	if eI == 0 {
		s = L
		goto c
	}
	gP = *(*int64)(unsafe.Add(a, uint32(eI+40)))
	if base.B2i32(gP&8 == 0) == 0 {
		goto cm
	}
	if gP&16 == 0 {
		s = L
		goto c
	}
	jA = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if jA != 0 {
		s = L
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if jB != 0 {
		s = L
		goto c
	}
	jC = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if jC != 0 {
		s = 1
		goto c
	}
	jD = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(jD != 0)
c:
	eJ = s
cn:
	if eJ != 0 {
		goto co
	}
	bQ = 596
	jE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE-16))))
	if jF&8 == 0 {
		am = bQ
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j+16)))
	jG = *(*int32)(unsafe.Add(a, uint32(eK)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	if jI != 25489056 {
		am = bQ
		goto n
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if jJ == 0 {
		am = bQ
		goto n
	}
	jK = *(*int32)(unsafe.Add(a, uint32(eK+16)))
	jL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jK)+8))))
	jM = *(*int32)(unsafe.Add(a, uint32(j+32)))
	jN = *(*int32)(unsafe.Add(a, uint32(j)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	al = *(*int32)(unsafe.Add(a, uint32(jO)))
	if base.B2i32(uint32(al) < 25493792)|base.B2i32(25494656 <= uint32(al)) != 0 {
		goto cp
	}
	eL = 25494368
	if uint32(al) < uint32(eL) {
		goto cq
	}
	eM = eL
cr:
	if uint32(al) < 25494080 {
		goto cs
	}
	eN = eM
ct:
	bR = base.I32_div_s(al-eN, int32(24))
	if base.B2i32(14 < uint32(bR))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bR)%32))&1 == 0) != 0 {
		goto cu
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bR<<2)+uint32(_consts[6])))
	eO = jP
cv:
	jQ = base.I32_div_u_s(jL-jM, eO)
	eP = jQ
cw:
	if uint32(eq) < uint32(eP) {
		goto cx
	}
	am = 596
n:
	m.StepsLeft = b - 1
	Fn11038(m, l0, am, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
aa:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto cy
	}
	a3 = l2 + 32
cz:
	gz = *(*int64)(unsafe.Add(a, uint32(a3)))
	if gz&-4294967296 == -541165879296 {
		goto cA
	}
	i2 = m.G0
	a4 = i2 - 16
	m.G0 = a4
	gA = *(*int64)(unsafe.Add(a, uint32(a3)))
	if 18446743528248705024 <= uint64(gA) {
		goto cB
	}
	aF = gA
cC:
	af = base.I32_wrap_i64(int64(uint64(aF)>>52)) & 2047
	if base.B2i32(uint32(af) < 1023)|base.B2i32(1106 < uint32(af)) != 0 {
		goto cD
	}
	bG = (af - 1023) & 65535
	dZ = 52
	if 1076 <= uint32(af) {
		goto cE
	}
	gB = int64(uint64(aF) >> (uint(base.I64_extend_i32_u(dZ-bG)) % 64))
cF:
	d0 = base.I32_wrap_i64(gB)
	d1 = 1
	d2 = d1 << (uint(bG) % 32)
	if uint32(af) < 1055 {
		goto cG
	}
	bH = d0
cH:
	if aF < 0 {
		goto cI
	}
	d3 = bH
cJ:
	d4 = d3
cK:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d4
	d5 = 1
cL:
	m.G0 = a4 + 16
	if d5 == 0 {
		d = e
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d6 = i4
cM:
	if uint32(l1) <= 3 {
		goto cN
	}
	a5 = l2 + 40
cO:
	gC = *(*int64)(unsafe.Add(a, uint32(a5)))
	if gC&-4294967296 == -541165879296 {
		goto cP
	}
	i5 = m.G0
	a6 = i5 - 16
	m.G0 = a6
	gD = *(*int64)(unsafe.Add(a, uint32(a5)))
	if 18446743528248705024 <= uint64(gD) {
		goto cQ
	}
	aG = gD
cR:
	ag = base.I32_wrap_i64(int64(uint64(aG)>>52)) & 2047
	if base.B2i32(uint32(ag) < 1023)|base.B2i32(1106 < uint32(ag)) != 0 {
		goto cS
	}
	bI = (ag - 1023) & 65535
	d7 = 52
	if 1076 <= uint32(ag) {
		goto cT
	}
	gE = int64(uint64(aG) >> (uint(base.I64_extend_i32_u(d7-bI)) % 64))
cU:
	d8 = base.I32_wrap_i64(gE)
	d9 = 1
	ea = d9 << (uint(bI) % 32)
	if uint32(ag) < 1055 {
		goto cV
	}
	bJ = d8
cW:
	if aG < 0 {
		goto cX
	}
	eb = bJ
cY:
	ec = eb
cZ:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ec
	ed = 1
c0:
	m.G0 = a6 + 16
	if ed == 0 {
		d = e
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ee = i7
c1:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if ef != 0 {
		goto c2
	}
	K = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8-16))))
	if i9&8 != 0 {
		r = K
		goto d
	}
	gF = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if gF&-4294967296 == -515396075520 {
		r = K
		goto d
	}
	eg = base.I32_wrap_i64(gF)
	if eg == 0 {
		r = K
		goto d
	}
	gG = *(*int64)(unsafe.Add(a, uint32(eg+40)))
	if base.B2i32(gG&8 == 0) == 0 {
		goto c3
	}
	if gG&16 == 0 {
		r = K
		goto d
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if ja != 0 {
		r = K
		goto d
	}
	jb = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if jb != 0 {
		r = K
		goto d
	}
	jc = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if jc != 0 {
		r = 1
		goto d
	}
	jd = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	r = base.B2i32(jd != 0)
d:
	eh = r
c4:
	if eh != 0 {
		goto c5
	}
	bK = 596
	je = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je-16))))
	if jf&8 == 0 {
		ai = bK
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(i+16)))
	jg = *(*int32)(unsafe.Add(a, uint32(ei)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	if ji != 25489056 {
		ai = bK
		goto o
	}
	jj = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if jj == 0 {
		ai = bK
		goto o
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ei+16)))
	jl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jk)+8))))
	jm = *(*int32)(unsafe.Add(a, uint32(i+32)))
	jn = *(*int32)(unsafe.Add(a, uint32(i)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	ah = *(*int32)(unsafe.Add(a, uint32(jo)))
	if base.B2i32(uint32(ah) < 25493792)|base.B2i32(25494656 <= uint32(ah)) != 0 {
		goto c6
	}
	ej = 25494368
	if uint32(ah) < uint32(ej) {
		goto c7
	}
	ek = ej
c8:
	if uint32(ah) < 25494080 {
		goto c9
	}
	el = ek
da:
	bL = base.I32_div_s(ah-el, int32(24))
	if base.B2i32(14 < uint32(bL))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bL)%32))&1 == 0) != 0 {
		goto db
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[6])))
	em = jp
dc:
	jq = base.I32_div_u_s(jl-jm, em)
	en = jq
dd:
	if uint32(dY) < uint32(en) {
		goto de
	}
	ai = 596
o:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ai, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto df
	}
	aZ = l2 + 32
dg:
	gq = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if gq&-4294967296 == -541165879296 {
		goto dh
	}
	iC = m.G0
	a0 = iC - 16
	m.G0 = a0
	gr = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if 18446743528248705024 <= uint64(gr) {
		goto di
	}
	aD = gr
dj:
	ab = base.I32_wrap_i64(int64(uint64(aD)>>52)) & 2047
	if base.B2i32(uint32(ab) < 1023)|base.B2i32(1106 < uint32(ab)) != 0 {
		goto dk
	}
	bA = (ab - 1023) & 65535
	dx = 52
	if 1076 <= uint32(ab) {
		goto dl
	}
	gs = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(dx-bA)) % 64))
dm:
	dy = base.I32_wrap_i64(gs)
	dz = 1
	dA = dz << (uint(bA) % 32)
	if uint32(ab) < 1055 {
		goto dn
	}
	bB = dy
do:
	if aD < 0 {
		goto dp
	}
	dB = bB
dq:
	dC = dB
dr:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = dC
	dD = 1
ds:
	m.G0 = a0 + 16
	if dD == 0 {
		d = e
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dE = iE
dt:
	if uint32(l1) <= 3 {
		goto du
	}
	a1 = l2 + 40
dv:
	gt = *(*int64)(unsafe.Add(a, uint32(a1)))
	if gt&-4294967296 == -541165879296 {
		goto dw
	}
	iF = m.G0
	a2 = iF - 16
	m.G0 = a2
	gu = *(*int64)(unsafe.Add(a, uint32(a1)))
	if 18446743528248705024 <= uint64(gu) {
		goto dx
	}
	aE = gu
dy:
	ac = base.I32_wrap_i64(int64(uint64(aE)>>52)) & 2047
	if base.B2i32(uint32(ac) < 1023)|base.B2i32(1106 < uint32(ac)) != 0 {
		goto dz
	}
	bC = (ac - 1023) & 65535
	dF = 52
	if 1076 <= uint32(ac) {
		goto dA
	}
	gv = int64(uint64(aE) >> (uint(base.I64_extend_i32_u(dF-bC)) % 64))
dB:
	dG = base.I32_wrap_i64(gv)
	dH = 1
	dI = dH << (uint(bC) % 32)
	if uint32(ac) < 1055 {
		goto dC
	}
	bD = dG
dD:
	if aE < 0 {
		goto dE
	}
	dJ = bD
dF:
	dK = dJ
dG:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = dK
	dL = 1
dH:
	m.G0 = a2 + 16
	if dL == 0 {
		d = e
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dM = iH
dI:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if dN != 0 {
		goto dJ
	}
	J = 0
	iI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(iI-16))))
	if iJ&8 != 0 {
		q = J
		goto e
	}
	gw = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if gw&-4294967296 == -515396075520 {
		q = J
		goto e
	}
	dO = base.I32_wrap_i64(gw)
	if dO == 0 {
		q = J
		goto e
	}
	gx = *(*int64)(unsafe.Add(a, uint32(dO+40)))
	if base.B2i32(gx&8 == 0) == 0 {
		goto dK
	}
	if gx&16 == 0 {
		q = J
		goto e
	}
	iK = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if iK != 0 {
		q = J
		goto e
	}
	iL = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if iL != 0 {
		q = J
		goto e
	}
	iM = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if iM != 0 {
		q = 1
		goto e
	}
	iN = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	q = base.B2i32(iN != 0)
e:
	dP = q
dL:
	if dP != 0 {
		goto dM
	}
	bE = 596
	iO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO-16))))
	if iP&8 == 0 {
		ae = bE
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if iS != 25489056 {
		ae = bE
		goto p
	}
	iT = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if iT == 0 {
		ae = bE
		goto p
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dQ+16)))
	iV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iU)+8))))
	iW = *(*int32)(unsafe.Add(a, uint32(h+32)))
	iX = *(*int32)(unsafe.Add(a, uint32(h)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	ad = *(*int32)(unsafe.Add(a, uint32(iY)))
	if base.B2i32(uint32(ad) < 25493792)|base.B2i32(25494656 <= uint32(ad)) != 0 {
		goto dN
	}
	dR = 25494368
	if uint32(ad) < uint32(dR) {
		goto dO
	}
	dS = dR
dP:
	if uint32(ad) < 25494080 {
		goto dQ
	}
	dT = dS
dR:
	bF = base.I32_div_s(ad-dT, int32(24))
	if base.B2i32(14 < uint32(bF))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bF)%32))&1 == 0) != 0 {
		goto dS
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bF<<2)+uint32(_consts[6])))
	dU = iZ
dT:
	i0 = base.I32_div_u_s(iV-iW, dU)
	dV = i0
dU:
	if uint32(dw) < uint32(dV) {
		goto dV
	}
	ae = 596
p:
	m.StepsLeft = b - 1
	Fn11038(m, l0, ae, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
Y:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto dW
	}
	aV = l2 + 32
dX:
	gg = *(*int64)(unsafe.Add(a, uint32(aV)))
	if gg&-4294967296 == -541165879296 {
		goto dY
	}
	ib = m.G0
	aW = ib - 16
	m.G0 = aW
	gh = *(*int64)(unsafe.Add(a, uint32(aV)))
	if 18446743528248705024 <= uint64(gh) {
		goto dZ
	}
	aB = gh
d0:
	X = base.I32_wrap_i64(int64(uint64(aB)>>52)) & 2047
	if base.B2i32(uint32(X) < 1023)|base.B2i32(1106 < uint32(X)) != 0 {
		goto d1
	}
	bu = (X - 1023) & 65535
	c6 = 52
	if 1076 <= uint32(X) {
		goto d2
	}
	gi = int64(uint64(aB) >> (uint(base.I64_extend_i32_u(c6-bu)) % 64))
d3:
	c7 = base.I32_wrap_i64(gi)
	c8 = 1
	c9 = c8 << (uint(bu) % 32)
	if uint32(X) < 1055 {
		goto d4
	}
	bv = c7
d5:
	if aB < 0 {
		goto d6
	}
	da = bv
d7:
	db = da
d8:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = db
	dc = 1
d9:
	m.G0 = aW + 16
	if dc == 0 {
		d = e
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dd = id
ea:
	if uint32(l1) <= 3 {
		goto eb
	}
	aX = l2 + 40
ec:
	gj = *(*int64)(unsafe.Add(a, uint32(aX)))
	if gj&-4294967296 == -541165879296 {
		goto ed
	}
	ie = m.G0
	aY = ie - 16
	m.G0 = aY
	gk = *(*int64)(unsafe.Add(a, uint32(aX)))
	if 18446743528248705024 <= uint64(gk) {
		goto ee
	}
	aC = gk
ef:
	Y = base.I32_wrap_i64(int64(uint64(aC)>>52)) & 2047
	if base.B2i32(uint32(Y) < 1023)|base.B2i32(1106 < uint32(Y)) != 0 {
		goto eg
	}
	bw = (Y - 1023) & 65535
	de = 52
	if 1076 <= uint32(Y) {
		goto eh
	}
	gl = int64(uint64(aC) >> (uint(base.I64_extend_i32_u(de-bw)) % 64))
ei:
	df = base.I32_wrap_i64(gl)
	dg = 1
	dh = dg << (uint(bw) % 32)
	if uint32(Y) < 1055 {
		goto ej
	}
	bx = df
ek:
	if aC < 0 {
		goto el
	}
	di = bx
em:
	dj = di
en:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = dj
	dk = 1
eo:
	m.G0 = aY + 16
	if dk == 0 {
		d = e
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dl = ih
ep:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if dm != 0 {
		goto eq
	}
	I = 0
	ii = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii-16))))
	if ij&8 != 0 {
		p = I
		goto f
	}
	gm = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if gm&-4294967296 == -515396075520 {
		p = I
		goto f
	}
	dn = base.I32_wrap_i64(gm)
	if dn == 0 {
		p = I
		goto f
	}
	gn = *(*int64)(unsafe.Add(a, uint32(dn+40)))
	if base.B2i32(gn&8 == 0) == 0 {
		goto er
	}
	if gn&16 == 0 {
		p = I
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if ik != 0 {
		p = I
		goto f
	}
	il = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if il != 0 {
		p = I
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if im != 0 {
		p = 1
		goto f
	}
	in = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	p = base.B2i32(in != 0)
f:
	do = p
es:
	if do != 0 {
		goto et
	}
	by = 596
	io = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io-16))))
	if ip&8 == 0 {
		aa = by
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g+16)))
	iq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	if is != 25489056 {
		aa = by
		goto q
	}
	it = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if it == 0 {
		aa = by
		goto q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(dp+16)))
	iv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iu)+8))))
	iw = *(*int32)(unsafe.Add(a, uint32(g+32)))
	ix = *(*int32)(unsafe.Add(a, uint32(g)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	Z = *(*int32)(unsafe.Add(a, uint32(iy)))
	if base.B2i32(uint32(Z) < 25493792)|base.B2i32(25494656 <= uint32(Z)) != 0 {
		goto eu
	}
	dq = 25494368
	if uint32(Z) < uint32(dq) {
		goto ev
	}
	dr = dq
ew:
	if uint32(Z) < 25494080 {
		goto ex
	}
	ds = dr
ey:
	bz = base.I32_div_s(Z-ds, int32(24))
	if base.B2i32(14 < uint32(bz))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bz)%32))&1 == 0) != 0 {
		goto ez
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[6])))
	dt = iz
eA:
	iA = base.I32_div_u_s(iv-iw, dt)
	du = iA
eB:
	if uint32(c5) < uint32(du) {
		goto eC
	}
	aa = 596
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, aa, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
X:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l1) <= 2 {
		goto eD
	}
	aR = l2 + 32
eE:
	f7 = *(*int64)(unsafe.Add(a, uint32(aR)))
	if f7&-4294967296 == -541165879296 {
		goto eF
	}
	hL = m.G0
	aS = hL - 16
	m.G0 = aS
	f8 = *(*int64)(unsafe.Add(a, uint32(aR)))
	if 18446743528248705024 <= uint64(f8) {
		goto eG
	}
	az = f8
eH:
	T = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if base.B2i32(uint32(T) < 1023)|base.B2i32(1106 < uint32(T)) != 0 {
		goto eI
	}
	bo = (T - 1023) & 65535
	cF = 52
	if 1076 <= uint32(T) {
		goto eJ
	}
	f9 = int64(uint64(az) >> (uint(base.I64_extend_i32_u(cF-bo)) % 64))
eK:
	cG = base.I32_wrap_i64(f9)
	cH = 1
	cI = cH << (uint(bo) % 32)
	if uint32(T) < 1055 {
		goto eL
	}
	bp = cG
eM:
	if az < 0 {
		goto eN
	}
	cJ = bp
eO:
	cK = cJ
eP:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = cK
	cL = 1
eQ:
	m.G0 = aS + 16
	if cL == 0 {
		d = e
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cM = hN
eR:
	if uint32(l1) <= 3 {
		goto eS
	}
	aT = l2 + 40
eT:
	ga = *(*int64)(unsafe.Add(a, uint32(aT)))
	if ga&-4294967296 == -541165879296 {
		goto eU
	}
	hO = m.G0
	aU = hO - 16
	m.G0 = aU
	gb = *(*int64)(unsafe.Add(a, uint32(aT)))
	if 18446743528248705024 <= uint64(gb) {
		goto eV
	}
	aA = gb
eW:
	U = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if base.B2i32(uint32(U) < 1023)|base.B2i32(1106 < uint32(U)) != 0 {
		goto eX
	}
	bq = (U - 1023) & 65535
	cN = 52
	if 1076 <= uint32(U) {
		goto eY
	}
	gc = int64(uint64(aA) >> (uint(base.I64_extend_i32_u(cN-bq)) % 64))
eZ:
	cO = base.I32_wrap_i64(gc)
	cP = 1
	cQ = cP << (uint(bq) % 32)
	if uint32(U) < 1055 {
		goto e0
	}
	br = cO
e1:
	if aA < 0 {
		goto e2
	}
	cR = br
e3:
	cS = cR
e4:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = cS
	cT = 1
e5:
	m.G0 = aU + 16
	if cT == 0 {
		d = e
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cU = hQ
e6:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if cV != 0 {
		goto e7
	}
	H = 0
	hR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR-16))))
	if hS&8 != 0 {
		o = H
		goto g
	}
	gd = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if gd&-4294967296 == -515396075520 {
		o = H
		goto g
	}
	cW = base.I32_wrap_i64(gd)
	if cW == 0 {
		o = H
		goto g
	}
	ge = *(*int64)(unsafe.Add(a, uint32(cW+40)))
	if base.B2i32(ge&8 == 0) == 0 {
		goto e8
	}
	if ge&16 == 0 {
		o = H
		goto g
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if hT != 0 {
		o = H
		goto g
	}
	hU = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if hU != 0 {
		o = H
		goto g
	}
	hV = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if hV != 0 {
		o = 1
		goto g
	}
	hW = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	o = base.B2i32(hW != 0)
g:
	cX = o
e9:
	if cX != 0 {
		goto fa
	}
	bs = 596
	hX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hX-16))))
	if hY&8 == 0 {
		W = bs
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f+16)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if h1 != 25489056 {
		W = bs
		goto r
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if h2 == 0 {
		W = bs
		goto r
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cY+16)))
	h4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h3)+8))))
	h5 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	h6 = *(*int32)(unsafe.Add(a, uint32(f)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	V = *(*int32)(unsafe.Add(a, uint32(h7)))
	if base.B2i32(uint32(V) < 25493792)|base.B2i32(25494656 <= uint32(V)) != 0 {
		goto fb
	}
	cZ = 25494368
	if uint32(V) < uint32(cZ) {
		goto fc
	}
	c0 = cZ
fd:
	if uint32(V) < 25494080 {
		goto fe
	}
	c1 = c0
ff:
	bt = base.I32_div_s(V-c1, int32(24))
	if base.B2i32(14 < uint32(bt))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bt)%32))&1 == 0) != 0 {
		goto fg
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[6])))
	c2 = h8
fh:
	h9 = base.I32_div_u_s(h4-h5, c2)
	c3 = h9
fi:
	if uint32(cE) < uint32(c3) {
		goto fj
	}
	W = 596
r:
	m.StepsLeft = b - 1
	Fn11038(m, l0, W, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
T:
	cC = 25494080
	goto U
V:
	cD = 25493792
	goto W
eD:
	aR = 8637704
	goto eE
eF:
	cM = base.I32_wrap_i64(f7)
	goto eR
eG:
	m.StepsLeft = b - 1
	hM = Fn1672(m, l0, aR, aS+8)
	a = m.M
	b = m.StepsLeft
	if hM == 0 {
		cL = 0
		goto eQ
	}
	lm = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	az = lm
	goto eH
eI:
	cK = 0
	goto eP
eJ:
	f9 = az << (uint(base.I64_extend_i32_u(bo-cF)) % 64)
	goto eK
eL:
	bp = int32(int64(cG&(cI-cH)) + int64(cI))
	goto eM
eN:
	cJ = 0 - bp
	goto eO
eS:
	aT = 8637704
	goto eT
eU:
	cU = base.I32_wrap_i64(ga)
	goto e6
eV:
	m.StepsLeft = b - 1
	hP = Fn1672(m, l0, aT, aU+8)
	a = m.M
	b = m.StepsLeft
	if hP == 0 {
		cT = 0
		goto e5
	}
	ln = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	aA = ln
	goto eW
eX:
	cS = 0
	goto e4
eY:
	gc = aA << (uint(base.I64_extend_i32_u(bq-cN)) % 64)
	goto eZ
e0:
	br = int32(int64(cO&(cQ-cP)) + int64(cQ))
	goto e1
e2:
	cR = 0 - br
	goto e3
fj:
	gf = *(*int64)(unsafe.Add(a, uint32(f+40)))
	if gf&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	c4 = base.I32_wrap_i64(gf)
	if c4 == 0 {
		d = e
		goto a
	}
	ia = int32(base.AtomicRmwCmpxchgLane(unsafe.Add(a, uint32(c4+cE)), 255, base.Ui32(cM), base.Ui32(cU)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend8_s(base.I64_extend_i32_u(ia))&4294967295 | -541165879296
	goto h
e7:
	c3 = cV
	goto fi
e8:
	cX = 1
	goto e9
fa:
	W = 602
	goto r
fg:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
fb:
	c2 = 1
	goto fh
fc:
	c0 = 25494080
	goto fd
fe:
	c1 = 25493792
	goto ff
dW:
	aV = 8637704
	goto dX
dY:
	dd = base.I32_wrap_i64(gg)
	goto ea
dZ:
	m.StepsLeft = b - 1
	ic = Fn1672(m, l0, aV, aW+8)
	a = m.M
	b = m.StepsLeft
	if ic == 0 {
		dc = 0
		goto d9
	}
	lo = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	aB = lo
	goto d0
d1:
	db = 0
	goto d8
d2:
	gi = aB << (uint(base.I64_extend_i32_u(bu-c6)) % 64)
	goto d3
d4:
	bv = int32(int64(c7&(c9-c8)) + int64(c9))
	goto d5
d6:
	da = 0 - bv
	goto d7
eb:
	aX = 8637704
	goto ec
ed:
	dl = base.I32_wrap_i64(gj)
	goto ep
ee:
	m.StepsLeft = b - 1
	ig = Fn1672(m, l0, aX, aY+8)
	a = m.M
	b = m.StepsLeft
	if ig == 0 {
		dk = 0
		goto eo
	}
	lp = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	aC = lp
	goto ef
eg:
	dj = 0
	goto en
eh:
	gl = aC << (uint(base.I64_extend_i32_u(bw-de)) % 64)
	goto ei
ej:
	bx = int32(int64(df&(dh-dg)) + int64(dh))
	goto ek
el:
	di = 0 - bx
	goto em
eC:
	gp = *(*int64)(unsafe.Add(a, uint32(g+40)))
	if gp&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dv = base.I32_wrap_i64(gp)
	if dv == 0 {
		d = e
		goto a
	}
	iB = int32(base.AtomicRmwCmpxchgLane(unsafe.Add(a, uint32(dv+c5)), 255, base.Ui32(dd), base.Ui32(dl)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(iB) | -541165879296
	goto h
eq:
	du = dm
	goto eB
er:
	do = 1
	goto es
et:
	aa = 602
	goto q
ez:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	dt = 1
	goto eA
ev:
	dr = 25494080
	goto ew
ex:
	ds = 25493792
	goto ey
df:
	aZ = 8637704
	goto dg
dh:
	dE = base.I32_wrap_i64(gq)
	goto dt
di:
	m.StepsLeft = b - 1
	iD = Fn1672(m, l0, aZ, a0+8)
	a = m.M
	b = m.StepsLeft
	if iD == 0 {
		dD = 0
		goto ds
	}
	lq = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	aD = lq
	goto dj
dk:
	dC = 0
	goto dr
dl:
	gs = aD << (uint(base.I64_extend_i32_u(bA-dx)) % 64)
	goto dm
dn:
	bB = int32(int64(dy&(dA-dz)) + int64(dA))
	goto do
dp:
	dB = 0 - bB
	goto dq
du:
	a1 = 8637704
	goto dv
dw:
	dM = base.I32_wrap_i64(gt)
	goto dI
dx:
	m.StepsLeft = b - 1
	iG = Fn1672(m, l0, a1, a2+8)
	a = m.M
	b = m.StepsLeft
	if iG == 0 {
		dL = 0
		goto dH
	}
	lr = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	aE = lr
	goto dy
dz:
	dK = 0
	goto dG
dA:
	gv = aE << (uint(base.I64_extend_i32_u(bC-dF)) % 64)
	goto dB
dC:
	bD = int32(int64(dG&(dI-dH)) + int64(dI))
	goto dD
dE:
	dJ = 0 - bD
	goto dF
dV:
	gy = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if gy&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	dW = base.I32_wrap_i64(gy)
	if dW == 0 {
		d = e
		goto a
	}
	dX = 1
	i1 = int32(base.AtomicRmwCmpxchgLane(unsafe.Add(a, uint32(dW+dw<<(uint(dX)%32))), 65535, base.Ui32(dE), base.Ui32(dM)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend16_s(base.I64_extend_i32_u(i1))&4294967295 | -541165879296
	d = dX
	goto a
dJ:
	dV = dN
	goto dU
dK:
	dP = 1
	goto dL
dM:
	ae = 602
	goto p
dS:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	dU = 1
	goto dT
dO:
	dS = 25494080
	goto dP
dQ:
	dT = 25493792
	goto dR
cy:
	a3 = 8637704
	goto cz
cA:
	d6 = base.I32_wrap_i64(gz)
	goto cM
cB:
	m.StepsLeft = b - 1
	i3 = Fn1672(m, l0, a3, a4+8)
	a = m.M
	b = m.StepsLeft
	if i3 == 0 {
		d5 = 0
		goto cL
	}
	ls = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	aF = ls
	goto cC
cD:
	d4 = 0
	goto cK
cE:
	gB = aF << (uint(base.I64_extend_i32_u(bG-dZ)) % 64)
	goto cF
cG:
	bH = int32(int64(d0&(d2-d1)) + int64(d2))
	goto cH
cI:
	d3 = 0 - bH
	goto cJ
cN:
	a5 = 8637704
	goto cO
cP:
	ee = base.I32_wrap_i64(gC)
	goto c1
cQ:
	m.StepsLeft = b - 1
	i6 = Fn1672(m, l0, a5, a6+8)
	a = m.M
	b = m.StepsLeft
	if i6 == 0 {
		ed = 0
		goto c0
	}
	lt = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	aG = lt
	goto cR
cS:
	ec = 0
	goto cZ
cT:
	gE = aG << (uint(base.I64_extend_i32_u(bI-d7)) % 64)
	goto cU
cV:
	bJ = int32(int64(d8&(ea-d9)) + int64(ea))
	goto cW
cX:
	eb = 0 - bJ
	goto cY
de:
	gH = *(*int64)(unsafe.Add(a, uint32(i+40)))
	if gH&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	eo = base.I32_wrap_i64(gH)
	if eo == 0 {
		d = e
		goto a
	}
	ep = 1
	jr = int32(base.AtomicRmwCmpxchgLane(unsafe.Add(a, uint32(eo+dY<<(uint(ep)%32))), 65535, base.Ui32(d6), base.Ui32(ee)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(jr) | -541165879296
	d = ep
	goto a
c2:
	en = ef
	goto dd
c3:
	eh = 1
	goto c4
c5:
	ai = 602
	goto o
db:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	em = 1
	goto dc
c7:
	ek = 25494080
	goto c8
c9:
	el = 25493792
	goto da
bR:
	a7 = 8637704
	goto bS
bT:
	ey = base.I32_wrap_i64(gI)
	goto b5
bU:
	m.StepsLeft = b - 1
	jt = Fn1672(m, l0, a7, a8+8)
	a = m.M
	b = m.StepsLeft
	if jt == 0 {
		ex = 0
		goto b4
	}
	lu = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	aH = lu
	goto bV
bW:
	ew = 0
	goto b3
bX:
	gK = aH << (uint(base.I64_extend_i32_u(bM-er)) % 64)
	goto bY
bZ:
	bN = int32(int64(es&(eu-et)) + int64(eu))
	goto b0
b1:
	ev = 0 - bN
	goto b2
b6:
	a9 = 8637704
	goto b7
b8:
	eG = base.I32_wrap_i64(gL)
	goto ck
b9:
	m.StepsLeft = b - 1
	jw = Fn1672(m, l0, a9, ba+8)
	a = m.M
	b = m.StepsLeft
	if jw == 0 {
		eF = 0
		goto cj
	}
	lv = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	aI = lv
	goto ca
cb:
	eE = 0
	goto ci
cc:
	gN = aI << (uint(base.I64_extend_i32_u(bO-ez)) % 64)
	goto cd
ce:
	bP = int32(int64(eA&(eC-eB)) + int64(eC))
	goto cf
cg:
	eD = 0 - bP
	goto ch
cx:
	gQ = *(*int64)(unsafe.Add(a, uint32(j+40)))
	if gQ&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	eQ = base.I32_wrap_i64(gQ)
	if eQ == 0 {
		d = e
		goto a
	}
	jR = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(eQ+eq<<2))), base.Ui32(ey), base.Ui32(eG)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(jR) | -541165879296
	goto h
cl:
	eP = eH
	goto cw
cm:
	eJ = 1
	goto cn
co:
	am = 602
	goto n
cu:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	eO = 1
	goto cv
cq:
	eM = 25494080
	goto cr
cs:
	eN = 25493792
	goto ct
ba:
	bb = 8637704
	goto bb
bc:
	eZ = base.I32_wrap_i64(gR)
	goto bo
bd:
	m.StepsLeft = b - 1
	jT = Fn1672(m, l0, bb, bc+8)
	a = m.M
	b = m.StepsLeft
	if jT == 0 {
		eY = 0
		goto bn
	}
	lw = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	aJ = lw
	goto be
bf:
	eX = 0
	goto bm
bg:
	gT = aJ << (uint(base.I64_extend_i32_u(bS-eS)) % 64)
	goto bh
bi:
	bT = int32(int64(eT&(eV-eU)) + int64(eV))
	goto bj
bk:
	eW = 0 - bT
	goto bl
bp:
	bd = 8637704
	goto bq
br:
	e7 = base.I32_wrap_i64(gU)
	goto bD
bs:
	m.StepsLeft = b - 1
	jW = Fn1672(m, l0, bd, be+8)
	a = m.M
	b = m.StepsLeft
	if jW == 0 {
		e6 = 0
		goto bC
	}
	lx = *(*int64)(unsafe.Add(a, uint32(be)+8))
	aK = lx
	goto bt
bu:
	e5 = 0
	goto bB
bv:
	gW = aK << (uint(base.I64_extend_i32_u(bU-e0)) % 64)
	goto bw
bx:
	bV = int32(int64(e1&(e3-e2)) + int64(e3))
	goto by
bz:
	e4 = 0 - bV
	goto bA
bQ:
	gZ = *(*int64)(unsafe.Add(a, uint32(k+40)))
	if gZ&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	fh = base.I32_wrap_i64(gZ)
	if fh == 0 {
		d = e
		goto a
	}
	kh = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(fh+eR<<2))), base.Ui32(eZ), base.Ui32(e7)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(kh)
	goto h
bE:
	fg = e8
	goto bP
bF:
	fa = 1
	goto bG
bH:
	aq = 602
	goto m
bN:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	ff = 1
	goto bO
bJ:
	fd = 25494080
	goto bK
bL:
	fe = 25493792
	goto bM
aM:
	fj = 8637704
	goto aN
aO:
	g2 = 0
	goto aV
aP:
	bZ = ar + 8
	goto aQ
aR:
	ly = int64(*(*uint32)(unsafe.Add(a, uint32(bZ)+4)))
	cd = ly<<32 | g0
	goto aS
aT:
	g1 = 0 - cd
	goto aU
aW:
	fk = 8637704
	goto aX
aY:
	g5 = 0
	goto a5
aZ:
	b1 = as + 8
	goto a0
a1:
	lz = int64(*(*uint32)(unsafe.Add(a, uint32(b1)+4)))
	ce = lz<<32 | g3
	goto a2
a3:
	g4 = 0 - ce
	goto a4
a6:
	fn = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(fn)
	km = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(km)
	*(*int32)(unsafe.Add(a, uint32(l))) = fm
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(fn)
	goto y
a7:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto y
x:
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967296
	goto y
fk:
	g6 = *(*int64)(unsafe.Add(a, uint32(u+40)))
	if g6&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	fr = base.I32_wrap_i64(g6)
	if fr == 0 {
		d = e
		goto a
	}
	b2 = 0
	cf = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint32(fr+fi<<3))), base.Ui64(g2), base.Ui64(g5)))
	g7 = cf >> 63
	O = cf ^ g7 - g7
	if O == 0 {
		goto fl
	}
	kI = base.B2i32(uint64(O) < 4294967296)
	if uint64(O) < 4294967296 {
		goto fm
	}
	fx = 2
fn:
	fy = 0
	m.StepsLeft = b - 1
	w = Fn5350(m, l0, fx, fy, b2)
	a = m.M
	b = m.StepsLeft
	if w == fy {
		fF = b2
		goto fo
	}
	fz = w + 8
	kJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(kK) < 3 {
		goto fp
	}
	fA = kJ
fq:
	*(*uint32)(unsafe.Add(a, uint32(fA))) = uint32(O)
	if uint64(O) < 4294967296 {
		goto fr
	}
	kL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(kM) < 3 {
		goto fs
	}
	fB = kL
ft:
	fC = fB
	fD = base.I32_wrap_i64(int64(uint64(O) >> 32))
	fE = w
fu:
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = fD
	fF = fE
fo:
	B = fF
E:
	fG = 0
	if base.B2i32(B == fG)|base.B2i32(0 <= cf) == fG {
		goto fv
	}
	if B == 0 {
		d = e
		goto a
	}
fw:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(B) | -493921239040
	goto h
a8:
	kB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(fi) < uint32(kB) {
		goto fk
	}
	fq = 596
	goto a9
fl:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1313)))
	if uint32(b2) < uint32(kC) {
		goto fx
	}
	m.StepsLeft = b - 1
	kH = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = kH
z:
	if v == 0 {
		goto fy
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	fw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(fw))
	fC = v
	fD = fw
	fE = v
	goto fu
fx:
	b3 = at + 1424
	au = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	kD = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	fs = b4 + 24
	if !(uint32(fs) <= uint32(kD)) {
		m.StepsLeft = b - 1
		kG = Fn3395(m, l0, 1, 42, 16, b3)
		a = m.M
		b = m.StepsLeft
		v = kG
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fs
	ft = 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 | ft
	kE = *(*int32)(unsafe.Add(a, uint32(at)+1440))
	fu = kE + ft
	*(*int32)(unsafe.Add(a, uint32(at)+1440)) = fu
	fv = b4 + 8
	if fu != 200 {
		v = fv
		goto z
	}
	kF = *(*int32)(unsafe.Add(a, uint32(au)+156))
	*(*int32)(unsafe.Add(a, uint32(at)+1432)) = kF
	*(*int32)(unsafe.Add(a, uint32(au)+156)) = b3
	v = fv
	goto z
fy:
	B = 0
	goto E
fm:
	fx = 1
	goto fn
fp:
	fA = fz
	goto fq
fr:
	B = w
	goto E
fs:
	fB = fz
	goto ft
fv:
	kN = *(*int32)(unsafe.Add(a, uint32(B)))
	kO = kN | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(kO))
	goto fw
ao:
	fI = 8637704
	goto ap
aq:
	ha = 0
	goto ax
ar:
	b6 = av + 8
	goto as
at:
	lA = int64(*(*uint32)(unsafe.Add(a, uint32(b6)+4)))
	cg = lA<<32 | g8
	goto au
av:
	g9 = 0 - cg
	goto aw
ay:
	fJ = 8637704
	goto az
aA:
	hd = 0
	goto aH
aB:
	b8 = aw + 8
	goto aC
aD:
	lB = int64(*(*uint32)(unsafe.Add(a, uint32(b8)+4)))
	ch = lB<<32 | hb
	goto aE
aF:
	hc = 0 - ch
	goto aG
aI:
	fM = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(fM)
	kT = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(kT)
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(fM)
	goto w
aJ:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto w
v:
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967296
	goto w
fz:
	he = *(*int64)(unsafe.Add(a, uint32(x+40)))
	if he&-4294967296 == -523986010112 {
		d = e
		goto a
	}
	fQ = base.I32_wrap_i64(he)
	if fQ == 0 {
		d = e
		goto a
	}
	b9 = 0
	P = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint32(fQ+fH<<3))), base.Ui64(ha), base.Ui64(hd)))
	if P == 0 {
		goto fA
	}
	lf = base.B2i32(uint64(P) < 4294967296)
	if uint64(P) < 4294967296 {
		goto fB
	}
	fW = 2
fC:
	fX = 0
	m.StepsLeft = b - 1
	z = Fn5350(m, l0, fW, fX, b9)
	a = m.M
	b = m.StepsLeft
	if z == fX {
		f4 = b9
		goto fD
	}
	fY = z + 8
	lg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(lh) < 3 {
		goto fE
	}
	fZ = lg
fF:
	*(*uint32)(unsafe.Add(a, uint32(fZ))) = uint32(P)
	if uint64(P) < 4294967296 {
		goto fG
	}
	li = *(*int32)(unsafe.Add(a, uint32(z)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(lj) < 3 {
		goto fH
	}
	f0 = li
fI:
	f1 = f0
	f2 = base.I32_wrap_i64(int64(uint64(P) >> 32))
	f3 = z
fJ:
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = f2
	f4 = f3
fD:
	bf = f4
F:
	if bf == 0 {
		d = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bf) | -493921239040
	goto h
aK:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(fH) < uint32(k8) {
		goto fz
	}
	fP = 596
	goto aL
fA:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1313)))
	if uint32(b9) < uint32(k9) {
		goto fK
	}
	m.StepsLeft = b - 1
	le = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	y = le
A:
	if y == 0 {
		goto fL
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	fV = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(fV))
	f1 = y
	f2 = fV
	f3 = y
	goto fJ
fK:
	ca = ax + 1424
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	la = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ay)))
	fR = cb + 24
	if !(uint32(fR) <= uint32(la)) {
		m.StepsLeft = b - 1
		ld = Fn3395(m, l0, 1, 42, 16, ca)
		a = m.M
		b = m.StepsLeft
		y = ld
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fR
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca | fS
	lb = *(*int32)(unsafe.Add(a, uint32(ax)+1440))
	fT = lb + fS
	*(*int32)(unsafe.Add(a, uint32(ax)+1440)) = fT
	fU = cb + 8
	if fT != 200 {
		y = fU
		goto A
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ay)+156))
	*(*int32)(unsafe.Add(a, uint32(ax)+1432)) = lc
	*(*int32)(unsafe.Add(a, uint32(ay)+156)) = ca
	y = fU
	goto A
fL:
	bf = 0
	goto F
fB:
	fW = 1
	goto fC
fE:
	fZ = fY
	goto fF
fG:
	bf = z
	goto F
fH:
	f0 = fY
	goto fI
}
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aA, b, E, g, F, f, l, G, H, n, q, aB, t, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, d, I, h, J, aM, aN, K, u, v int32
	var w, L, aO, aP, aQ, aR, aS, N, aT, aU, O, o, aV, aW, P, Q int32
	var aX, i, R, aY, aZ, a0, a1, a2, a3, e, x, a4, S, a5, T, y int32
	var a6, a7, U, V, a8, a9, W, ba, X, Y, bb, bc, Z, bd, j, be int32
	var bf, bg, bh, aa, ab, r, ac, bi, bj, ad, bk, ae, bl, af, ag, ah int32
	var ai, aj, bm, ak, bn, al, bo, k, bp, z, am, bq, A, br, B, an int32
	var bs, C, ao, s, bt, bu, ap, bv, bw, aq, ar, as, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, at, p, bM, bN, bO int32
	var bP, au, av, aw int32
	var ax, bQ, ay, az, D, bR, bS, bT int64
	aA = m.G0
	b = aA - 112
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(F+48)))
	if ax&-4294967296 == -498216206336 {
		goto i
	}
	f = F
j:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(f+52))))
	if bQ<<32 == -541165879296 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622642
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(aw))) = au
	m.G0 = b + 112
	m.StepsLeft = c
	return av
c:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	au = bP
	av = p
	aw = bO
	goto g
l:
	at = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, at, 1)
	a = m.M
	c = m.StepsLeft
	p = at
	goto c
i:
	f = base.I32_wrap_i64(ax)
	goto j
k:
	ay = *(*int64)(unsafe.Add(a, uint32(f+56)))
	if ay&-4294967296 == -523986010112 {
		goto m
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+108)) = uint32(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	l = 5
	G = b - -64
	H = f + 56
	az = *(*int64)(unsafe.Add(a, uint32(H)))
	if uint64(az) < 18446743571198377984 {
		goto d
	}
	n = base.I32_wrap_i64(az)
	q = n & -1048576
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if aB != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if aC == 0 {
		goto d
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(aD)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aE == 1 {
		goto n
	}
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, aJ, n, aL)
	a = m.M
	c = m.StepsLeft
d:
	D = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(H))) = D
	if uint64(D) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)&-1048576)))
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if I != f {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(l) < uint32(h) {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+196))
	K = aN + h
	if uint32(K) < uint32(l) {
		goto e
	}
	u = 6
	v = K
q:
	if uint32(l) < uint32(h) {
		goto r
	}
	w = h
s:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = w
	if uint32(u) < uint32(v) {
		goto t
	}
	L = u
u:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = L - w
v:
	N = 48
	aT = *(*int32)(unsafe.Add(a, uint32(f+N)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G | 4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25380716
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = *(*int32)(unsafe.Add(a, uint32(O+32)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	P = aW & N
	if P != 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aX&48 != 0 {
		j = o
		goto f
	}
	i = o
	R = Q
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ != 25437567 {
		j = i
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+672))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a1 == a3 {
		j = i
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if e == 0 {
		goto b
	}
	x = e & -1048576
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a4 != 0 {
		goto b
	}
	S = x - -64
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(e)>>6)&16380-256)))))
	T = int32(uint32(e) >> 3)
	if int32(uint32(a5)>>(uint(T)%32))&1 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if a6 != 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ba == 1 {
		goto b
	}
	X = 1
	Y = T&131071 + X
	bb = 0
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(bc)>>(uint(Y)%32))&X == bb {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if bd&48 == 0 {
		i = e
		R = Z
		goto x
	}
	j = e
f:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	if bf&48 == 0 {
		goto z
	}
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aa = j
	ab = bh + 16
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	bR = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(base.B2i32(P == r))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	if l1 != 0 {
		goto C
	}
	ac = 8637704
D:
	m.StepsLeft = c - 1
	bi = Fn2064(m, b - -64, l0, aT, ac)
	a = m.M
	c = m.StepsLeft
	if bi == 0 {
		p = r
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = bj + 24
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bk - 1
	*(*int64)(unsafe.Add(a, uint32(ad))) = base.I64_extend_i32_u(ae) | -541165879296
	if ae == 0 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	p = 1
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	au = E
	av = 1
	aw = g
	goto g
n:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH+172)))
	if aG != aI {
		goto d
	}
	goto o
G:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto v
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aO != 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if aP != 0 {
		goto a
	}
	if I != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = f
	aR = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aR) < uint32(aS) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
p:
	J = 6
	if uint32(J) < uint32(h) {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+196))
	u = J
	v = aM + h
	goto q
r:
	w = l
	goto s
t:
	L = v
	goto u
H:
	m.StepsLeft = c - 1
	aQ = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aQ == 0 {
		goto G
	}
	goto I
w:
	aa = o
	ab = O + 16
	goto B
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	U = 7
	V = e & U
	if V == U {
		goto J
	}
	W = V
K:
	m.StepsLeft = c - 1
	Fn3508(m, a7, e&-8, W)
	a = m.M
	c = m.StepsLeft
	goto b
J:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[7])))
	W = a9
	goto K
z:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bg == 25436536 {
		goto l
	}
	goto A
C:
	ac = l2 + 16
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ag = 40
	bS = *(*int64)(unsafe.Add(a, uint32(af+ag)))
	*(*uint32)(unsafe.Add(a, uint32(b)+60)) = uint32(bS)
	ah = 52
	ai = b + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	bT = *(*int64)(unsafe.Add(a, uint32(af+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(bT)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + ag
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	aj = b + 48
	m.StepsLeft = c - 1
	Fn2114(m, l0, b+80, aj)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= bn {
		goto L
	}
	aq = ak
	ar = r
	as = g
M:
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	p = ar
	goto c
h:
	m.StepsLeft = c - 1
	bD = Fn1948(m, l0, b+60, al, aj, b+20, 1)
	a = m.M
	c = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	if bD == 0 {
		p = s
		goto c
	}
	goto F
L:
	al = b + 32
	m.StepsLeft = c - 1
	bo = Fn6741(m, l0, al)
	a = m.M
	c = m.StepsLeft
	if bo != 0 {
		goto N
	}
	ap = r
O:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = bw
	ar = ap
	as = bv
	goto M
N:
	k = l0 + 1128
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if k == bp {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	A = l0 + 1104
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if A == br {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if k == bs {
		goto T
	}
U:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = s
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bt == s {
		goto h
	}
	m.StepsLeft = c - 1
	bu = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bu != 0 {
		goto h
	}
	ap = s
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = z + 3816
	am = *(*int32)(unsafe.Add(a, uint32(z)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+3820)) = k
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = B + 3936
	an = *(*int32)(unsafe.Add(a, uint32(B)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = an
	*(*int32)(unsafe.Add(a, uint32(an))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+3940)) = A
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = C + 3816
	ao = *(*int32)(unsafe.Add(a, uint32(C)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+3820)) = k
	goto U
}
func Fn2642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var er, hB, d, al, b9, hC, hD, aU, es, ca, hE, hF, cb, cc, et, hG int32
	var e, eu, ev, hH, ew, ex, ey, hI, hJ, cd, hK, aV, ez, hL, eA, hM int32
	var aW, hN, hO, aX, ce, cf, cg, hP, hQ, ch, hR, hS, F, hT, hU, hV int32
	var aa, hW, ci, hX, cj, hY, hZ, aY, h0, h1, aZ, ck, cl, cm, h2, h3 int32
	var cn, h4, h5, v, h6, h7, h8, co, eB, h9, ia, eC, eD, ib, ic, id int32
	var eE, ie, ig, eF, ih, ii, eG, ij, ab, ik, cp, il, cq, im, in, a0 int32
	var io, ip, a1, cr, cs, ct, iq, ir, cu, is, it, w, iu, iv, iw, cv int32
	var eH, ix, iy, eI, iz, iA, iB, iC, eJ, iD, eK, iE, iF, ac, iG, iH int32
	var iI, cw, eL, ad, iJ, eM, iK, eN, cx, eO, iL, eP, iM, a2, eQ, cy int32
	var eR, iN, iO, eS, eT, eU, iP, eV, iQ, iR, iS, eW, am, eX, cz, iT int32
	var eY, iU, iV, eZ, iW, e0, e1, f, G, H, j, an, iX, ao, iY, ap int32
	var iZ, a3, i0, a4, e2, a5, cA, e3, e4, a6, cB, i1, cC, a7, cD, cE int32
	var e5, e6, I, J, k, aq, i2, ar, i3, as, i4, a8, i5, a9, e7, ba int32
	var cF, e8, e9, bb, cG, i6, cH, bc, cI, cJ, fa, i7, fb, fc, fd, i8 int32
	var i9, ja, jb, cK, s, fe, ff, jc, fg, fh, jd, fi, je, jf, fj, jg int32
	var jh, fk, ji, fl, cL, fm, jj, fn, jk, bd, fo, cM, fp, jl, jm, fq int32
	var fr, fs, jn, ft, jo, jp, jq, fu, fv, at, fw, cN, jr, fx, js, jt int32
	var fy, ju, fz, fA, g, K, L, l, au, jv, av, jw, aw, jx, be, jy int32
	var bf, fB, bg, cO, fC, fD, bh, cP, jz, cQ, bi, cR, cS, fE, fF, N int32
	var O, n, ax, jA, ay, jB, az, jC, bj, jD, bk, fG, bl, cT, fH, fI int32
	var bm, cU, jE, cV, bn, cW, cX, fJ, jF, fK, cY, fL, jG, jH, fM, jI int32
	var ae, jJ, cZ, jK, c0, jL, jM, bo, jN, jO, bp, c1, c2, c3, jP, jQ int32
	var c4, jR, jS, x, jT, jU, jV, c5, fN, fO, af, jW, c6, jX, c7, jY int32
	var jZ, bq, j0, j1, br, c8, c9, da, j2, j3, db, j4, j5, y, j6, j7 int32
	var j8, dc, fP, dd, j9, fQ, ka, de, kb, kc, fR, fS, kd, fT, ke, fU int32
	var fV, fW, aA, kf, df, fX, fY, dg, fZ, kg, f0, kh, bs, f1, dh, f2 int32
	var ki, kj, f3, f4, f5, kk, f6, kl, km, kn, f7, f8, aB, f9, di, ko int32
	var ga, kp, kq, gb, kr, gc, gd, h, P, Q, o, aC, ks, aD, kt, aE int32
	var ku, bt, kv, bu, ge, bv, dj, gf, gg, bw, dk, kw, dl, bx, dm, dn int32
	var gh, gi, R, S, p, aF, kx, aG, ky, aH, kz, by, kA, bz, gj, bA int32
	var do, gk, gl, bB, dp, kB, dq, bC, dr, ds, gm, kC, gn, kD, kE, kF int32
	var dt, t, gp, gq, kG, gr, gs, kH, gt, kI, kJ, gu, kK, kL, kM, gv int32
	var kN, ag, kO, du, kP, dv, kQ, kR, bD, kS, kT, bE, dw, dx, dy, kU int32
	var kV, dz, kW, kX, z, kY, kZ, k0, dA, gw, bF, aI, k1, k2, dB, k3 int32
	var k4, bG, k5, k6, bH, dC, dD, dE, k7, k8, dF, k9, la, A, lb, lc int32
	var ld, dG, gx, le, lf, dH, lg, gy, B, lh, li, dI, lj, gz, dJ, bI int32
	var lk, ll, bJ, dK, dL, dM, lm, ln, dN, lo, lp, u, lq, lr, ls, bK int32
	var lt, lu, lv, lw, T, lx, aJ, gA, ly, lz, lA, bL, dO, dP, gB, gC int32
	var gD, aK, gE, gF, gG, gH, gI, aL, lB, lC, lD, lE, bM, lF, lG, bN int32
	var dQ, dR, dS, lH, lI, dT, lJ, lK, C, lL, lM, lN, ah, ai, lO, aM int32
	var gJ, lP, lQ, lR, bO, dU, bP, lS, lT, gK, dV, gL, gM, gN, lU, lV int32
	var bQ, lW, lX, bR, dW, dX, dY, lY, lZ, dZ, l2, l3, D, l4, l5, l6 int32
	var aj, l7, gO, l8, l9, ma, mb, mc, md, gP, me, mf, mg, bS, mh, mi int32
	var bT, d0, d1, d2, mj, mk, d3, ml, mm, U, mn, mo, mp, gQ, gR, mq int32
	var mr, gS, ms, gT, mt, mu, mv, mw, mx, gU, bU, gV, my, gW, d4, mz int32
	var gX, mA, gY, d5, gZ, mB, g0, mC, bV, g1, d6, g2, mD, mE, g3, g4 int32
	var g5, mF, g6, mG, mH, mI, g7, g8, aN, g9, d7, mJ, ha, mK, mL, hb int32
	var mM, hc, hd, i, V, W, q, aO, mN, aP, mO, aQ, mP, bW, mQ, bX int32
	var he, bY, d8, hf, hg, bZ, d9, mR, ea, b0, eb, ec, hh, hi, X, Y int32
	var r, aR, mS, aS, mT, aT, mU, b1, mV, b2, hj, b3, ed, hk, hl, b4 int32
	var ee, mW, ef, b5, eg, eh, hm, mX, hn, b6, ho, hp, hq, mY, mZ, m0 int32
	var hr, hs, Z, m1, m2, ht, m3, m4, m5, ei, m6, hu, hv, m7, m8, ak int32
	var m9, ej, na, ek, nb, nc, b7, nd, ne, b8, el, em, en, nf, ng, eo int32
	var nh, ni, E, nj, nk, nl, ep, hw, nm, nn, hx, hy, no, c, eq, np int32
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, hz int64
	var nF, hA, nG, nH, nI, nJ, nK int64
	_, _, _, _, _, _, _, _ = i1, i6, jz, jE, kw, kB, mR, mW
	er = 0
	hB = m.G0
	d = hB - 16
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if b9 == er {
		goto as
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b9)+104))
	*(*int32)(unsafe.Add(a, uint32(b9)+104)) = hD + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if ca == 0 {
		cb = es
		cc = aU
		goto o
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ca)+104))
	hF = *(*int32)(unsafe.Add(a, uint32(ca)+108))
	if uint32(hF) <= uint32(hE) {
		et = aU
		goto at
	}
	cb = es
	cc = aU
o:
	if uint32(cb) < uint32(d) {
		goto au
	}
	et = cc
at:
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(et)+72)) = uint8(hG)
	c = 0
a:
	eq = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if eq != 0 {
		goto av
	}
aw:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
au:
	e = l0 + 948
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eu != 0 {
		goto ax
	}
	ey = 0
	m.StepsLeft = b - 1
	hI = Fn3324(m, e, d+13, 1)
	a = m.M
	b = m.StepsLeft
	if hI == ey {
		c = ey
		goto a
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	cd = hJ
ay:
	switch cd&255 - 2 {
	case 0:
		goto az
	default:
		ac = cd
	case 11:
		goto aA
	case 18:
		goto aB
	case 27:
		goto aC
	case 28:
		goto aD
	case 30:
		goto aE
	case 33:
		goto aF
	case 34:
		goto aG
	case 35:
		goto aH
	case 36:
		goto aI
	case 37:
		goto aJ
	case 38:
		goto aK
	case 39:
		goto aL
	case 40:
		goto aM
	case 41:
		goto aN
	case 42:
		goto aO
	case 44:
		goto aP
	case 45:
		goto aQ
	case 46:
		goto aR
	case 47:
		goto aS
	case 48:
		goto aT
	case 49:
		goto aU
	case 50:
		goto aV
	case 51:
		goto aW
	case 56:
		goto aX
	case 68:
		goto aY
	case 69:
		goto aZ
	}
a0:
	if ac&255 != 58 {
		goto a1
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	cw = iI
a2:
	eL = 0
	if base.B2i32(cw&6 == eL)|base.B2i32(cw&16384 == eL) != 0 {
		dd = 58
		goto f
	}
	ad = l0 + 624
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eM = ad + iJ<<5
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iK == 0 {
		goto p
	}
	eN = d + 14
	cx = l0 + 88
	eO = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	eP = 0
	iM = *(*int32)(unsafe.Add(a, uint32(cx)+528))
	a2 = iL - iM
	eQ = a2 + 1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(eQ) < uint32(cy) {
		goto a3
	}
	eT = eP
	eU = eP
a4:
	*(*uint8)(unsafe.Add(a, uint32(eN)+1)) = uint8(eU)
	*(*uint8)(unsafe.Add(a, uint32(eN))) = uint8(eT)
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if iP == 0 {
		goto a5
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if iQ == 0 {
		goto p
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(iR+1)&3<<5))))
	fb = iS
a6:
	if fb&255 != 70 {
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	if fd == 0 {
		goto a7
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+8)))
	if ja == 3 {
		goto b
	}
a8:
	jb = m.G0
	cK = jb - 16
	m.G0 = cK
	s = e - 948
	fe = *(*int32)(unsafe.Add(a, uint32(s)+756))
	if fe != 0 {
		goto a9
	}
	fh = cK + 15
	m.StepsLeft = b - 1
	jd = Fn3324(m, e, fh, 1)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		goto q
	}
	fi = fh
ba:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if je == 70 {
		goto q
	}
	jf = *(*int32)(unsafe.Add(a, uint32(s)+756))
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = jf + fj
	jg = *(*int32)(unsafe.Add(a, uint32(s)+752))
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = (jg - fj) & 3
q:
	m.G0 = cK + 16
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fk = ad + jh<<5
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ji == 0 {
		goto r
	}
	fl = d + 14
	cL = l0 + 88
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	fn = 0
	jk = *(*int32)(unsafe.Add(a, uint32(cL)+528))
	bd = jj - jk
	fo = bd + 1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if uint32(fo) < uint32(cM) {
		goto bb
	}
	fr = fn
	fs = fn
bc:
	*(*uint8)(unsafe.Add(a, uint32(fl)+1)) = uint8(fs)
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(fr)
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if jn == 0 {
		goto bd
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if jo == 0 {
		goto r
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(jp+1)&3<<5))))
	cY = jq
be:
	if uint32((cY-56)&255) < 16 {
		goto s
	}
	fL = cY & 255
	if uint32(fL-73) < 6 {
		goto s
	}
	if fL != 17 {
		goto bf
	}
s:
	m.StepsLeft = b - 1
	jG = Fn2659(m, l0, l1, 7)
	a = m.M
	b = m.StepsLeft
	c = jG
	goto a
as:
	hC = *(*int32)(unsafe.Add(a, uint32(al)+92))
	cb = hC
	cc = al
	goto o
ax:
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eu - ev
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ew = (hH + ev) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ew<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ex)
	cd = ex
	goto ay
t:
	m.StepsLeft = b - 1
	no = Fn2659(m, l0, l1, 6)
	a = m.M
	b = m.StepsLeft
	c = no
	goto a
bg:
	c = 0
	goto a
aR:
	hy = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 219, hy, 1)
	a = m.M
	b = m.StepsLeft
	c = hy
	goto a
aQ:
	hx = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 185, hx, 1)
	a = m.M
	b = m.StepsLeft
	c = hx
	goto a
aU:
	m.StepsLeft = b - 1
	nn = Fn2676(m, l0)
	a = m.M
	b = m.StepsLeft
	c = nn
	goto a
aV:
	m.StepsLeft = b - 1
	nm = Fn2675(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = nm
	goto a
aY:
	d4 = l0 + 624
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gX = d4 + mz<<5
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if mA == 0 {
		goto u
	}
	gY = d + 14
	d5 = l0 + 88
	gZ = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	g0 = 0
	mC = *(*int32)(unsafe.Add(a, uint32(d5)+528))
	bV = mB - mC
	g1 = bV + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	if uint32(g1) < uint32(d6) {
		goto bh
	}
	g4 = g0
	g5 = g0
bi:
	*(*uint8)(unsafe.Add(a, uint32(gY)+1)) = uint8(g5)
	*(*uint8)(unsafe.Add(a, uint32(gY))) = uint8(g4)
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if mF == 0 {
		goto bj
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if mG == 0 {
		goto u
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(d4+(mH+1)&3<<5))))
	b6 = mI
bk:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(b6)
	if uint32((b6-56)&255) < 16 {
		goto v
	}
	ho = b6 & 255
	if uint32(ho-73) < 6 {
		goto v
	}
	if ho != 17 {
		goto w
	}
v:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+16))
	if hq == 0 {
		goto bl
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+8)))
	if m0 != 3 {
		goto t
	}
w:
	hr = 0
	hs = d + 12
	Z = e - 948
	m1 = *(*int32)(unsafe.Add(a, uint32(Z)+756))
	if m1 != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	m4 = Fn3324(m, e, hs, hr)
	a = m.M
	b = m.StepsLeft
	if m4 != 0 {
		goto bn
	}
	hu = 0
bo:
	hv = hu
bp:
	if hv == 0 {
		c = hr
		goto a
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if m7 == 5 {
		goto bq
	}
	ak = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ej = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = m9 + ej
	na = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (na - ej) & 3
	m.StepsLeft = b - 1
	ek = Fn2649(m, l0, ak, l1, ej, ak, ak)
	a = m.M
	b = m.StepsLeft
	if ek == ak {
		ep = ak
		goto g
	}
	m.StepsLeft = b - 1
	nb = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if nb == 0 {
		ep = ak
		goto g
	}
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nJ = *(*int64)(unsafe.Add(a, uint32(l0+nc<<5+628)))
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(ek)+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	nd = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	if uint32(nd) <= 19 {
		goto br
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	em = (0-el)&7 + el
	en = em + 20
	nf = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if base.B2i32(uint32(nf) < uint32(en))|base.B2i32(uint32(en) < uint32(el)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = en
	if em != 0 {
		E = em
		goto y
	}
x:
	m.StepsLeft = b - 1
	ng = Fn2611(m, b7, 20)
	a = m.M
	b = m.StepsLeft
	eo = ng
bs:
	if eo != 0 {
		E = eo
		goto y
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ni = 1
	*(*uint8)(unsafe.Add(a, uint32(nh)+73)) = uint8(ni)
	hw = 0
bt:
	c = hw
	goto a
aL:
	mu = *(*int32)(unsafe.Add(a, uint32(l0)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	m.StepsLeft = b - 1
	mw = m.T0[mv].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+20)))
	if mx == 1 {
		goto bu
	}
	bU = 0
	m.StepsLeft = b - 1
	gV = Fn2653(m, l0, l1, 1058, bU, bU)
	a = m.M
	b = m.StepsLeft
	if gV == bU {
		c = bU
		goto a
	}
	m.StepsLeft = b - 1
	my = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if my != 0 {
		goto bv
	}
	gW = 0
bw:
	c = gW
	goto a
aW:
	gT = 0
	m.StepsLeft = b - 1
	mt = Fn2673(m, l0, l1, gT, gT)
	a = m.M
	b = m.StepsLeft
	c = mt
	goto a
aC:
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mr = *(*int32)(unsafe.Add(a, uint32(l0+mq<<5+628)))
	gS = 0
	m.StepsLeft = b - 1
	ms = Fn2660(m, l0, mr, l1, gS, gS)
	a = m.M
	b = m.StepsLeft
	c = ms
	goto a
aT:
	gP = l0 + 628
	me = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(gP+me<<5))))
	m.StepsLeft = b - 1
	mf = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if mf != 0 {
		goto bx
	}
	gQ = 0
by:
	gR = gQ
bz:
	c = gR
	goto a
aP:
	m.StepsLeft = b - 1
	md = Fn2671(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = md
	goto a
aS:
	m.StepsLeft = b - 1
	mc = Fn2670(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = mc
	goto a
aM:
	m.StepsLeft = b - 1
	mb = Fn2669(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = mb
	goto a
aN:
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+4)))
	if l8&4 != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8469615
	m.StepsLeft = b - 1
	Fn11114(m, l0, 170, d, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
aI:
	ai = 0
	lO = m.G0
	aM = lO - 16
	m.G0 = aM
	gJ = l0 + 628
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hA = *(*int64)(unsafe.Add(a, uint32(gJ+lP<<5)))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ai
	m.StepsLeft = b - 1
	lQ = Fn2692(m, l0, l1, aM+12)
	a = m.M
	b = m.StepsLeft
	if lQ == ai {
		aj = ai
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(lR)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if dU != 0 {
		goto bC
	}
	if bO != 0 {
		goto bD
	}
bE:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(hA), 295, 0)
	a = m.M
	b = m.StepsLeft
	aj = ai
c:
	m.G0 = aM + 16
	c = aj
	goto a
aJ:
	T = 0
	lx = m.G0
	aJ = lx - 16
	m.G0 = aJ
	gA = l0 + 628
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hz = *(*int64)(unsafe.Add(a, uint32(gA+ly<<5)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = T
	m.StepsLeft = b - 1
	lz = Fn2692(m, l0, l1, aJ+12)
	a = m.M
	b = m.StepsLeft
	if lz == T {
		ah = T
		goto d
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(lA)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if dO == 0 {
		goto bF
	}
	if bL == 0 {
		goto e
	}
	aK = bL
	gE = T
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if int32(1)<<(uint(gF)%32)&212480 != 0 {
		goto bG
	}
	gG = 0
bH:
	if gG == 0 {
		goto bI
	}
	gI = aK
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	if aL == 0 {
		goto A
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if lB != 0 {
		goto bK
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if lC != dO {
		gI = aL
		goto bJ
	}
bL:
	m.StepsLeft = b - 1
	lD = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if lD == 0 {
		ah = T
		goto d
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nF = *(*int64)(unsafe.Add(a, uint32(gA+lE<<5)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lF = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	if uint32(lF) <= 19 {
		goto bM
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dR = (0-dQ)&7 + dQ
	dS = dR + 20
	lH = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if base.B2i32(uint32(lH) < uint32(dS))|base.B2i32(uint32(dS) < uint32(dQ)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = dS
	if dR != 0 {
		C = dR
		goto C
	}
B:
	m.StepsLeft = b - 1
	lI = Fn2611(m, bM, 20)
	a = m.M
	b = m.StepsLeft
	dT = lI
bN:
	if dT != 0 {
		C = dT
		goto C
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lK = 1
	*(*uint8)(unsafe.Add(a, uint32(lJ)+73)) = uint8(lK)
	ah = 0
d:
	m.G0 = aJ + 16
	c = ah
	goto a
aE:
	m.StepsLeft = b - 1
	lw = Fn2665(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = lw
	goto a
aH:
	m.StepsLeft = b - 1
	lv = Fn2664(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = lv
	goto a
aF:
	dH = 0
	lg = m.G0
	gy = 16
	B = lg - gy
	m.G0 = B
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nD = int64(*(*uint32)(unsafe.Add(a, uint32(l0+lh<<5+628))))
	li = 13
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(li)
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = dI + gy
	lj = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	*(*int32)(unsafe.Add(a, uint32(dI)+16)) = B + 4
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = lj
	m.StepsLeft = b - 1
	gz = Fn2684(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gz == dH {
		bK = dH
		goto h
	}
	m.StepsLeft = b - 1
	dJ = Fn2680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		bK = dH
		goto h
	}
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(dJ)+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lk = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	if uint32(lk) <= 23 {
		goto bO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	dL = (0-dK)&7 + dK
	dM = dL + 24
	lm = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if base.B2i32(uint32(lm) < uint32(dM))|base.B2i32(uint32(dM) < uint32(dK)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dM
	if dL != 0 {
		u = dL
		goto E
	}
D:
	m.StepsLeft = b - 1
	ln = Fn2611(m, bI, 24)
	a = m.M
	b = m.StepsLeft
	dN = ln
bP:
	if dN != 0 {
		u = dN
		goto E
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lp = 1
	*(*uint8)(unsafe.Add(a, uint32(lo)+73)) = uint8(lp)
	bK = 0
h:
	lt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lu
	m.G0 = B + 16
	c = bK
	goto a
aG:
	m.StepsLeft = b - 1
	lf = Fn2662(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = lf
	goto a
aD:
	m.StepsLeft = b - 1
	le = Fn2661(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = le
	goto a
aO:
	bF = 1
	aI = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k1 + bF
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (k2 - bF) & 3
	m.StepsLeft = b - 1
	dB = Fn2649(m, l0, aI, l1, bF, aI, bF)
	a = m.M
	b = m.StepsLeft
	if dB == aI {
		dG = aI
		goto i
	}
	m.StepsLeft = b - 1
	k3 = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if k3 == 0 {
		dG = aI
		goto i
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nB = *(*int64)(unsafe.Add(a, uint32(l0+k4<<5+628)))
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(dB)+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	k5 = *(*int32)(unsafe.Add(a, uint32(bG)+32))
	if uint32(k5) <= 19 {
		goto bQ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if bH == 0 {
		goto F
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dD = (0-dC)&7 + dC
	dE = dD + 20
	k7 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if base.B2i32(uint32(k7) < uint32(dE))|base.B2i32(uint32(dE) < uint32(dC)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dE
	if dD != 0 {
		A = dD
		goto G
	}
F:
	m.StepsLeft = b - 1
	k8 = Fn2611(m, bG, 20)
	a = m.M
	b = m.StepsLeft
	dF = k8
bR:
	if dF != 0 {
		A = dF
		goto G
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	la = 1
	*(*uint8)(unsafe.Add(a, uint32(k9)+73)) = uint8(la)
	gx = 0
bS:
	c = gx
	goto a
f:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if j9 != 0 {
		goto bT
	}
	de = 0
	m.StepsLeft = b - 1
	kb = Fn3324(m, e, d+12, de)
	a = m.M
	b = m.StepsLeft
	if kb == de {
		c = de
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fR = 1
	fS = kc + fR
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fS
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fT = (kd - fR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fT
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	fU = ke
	fV = fT
	fW = base.B2i32(fS == 0)
bU:
	switch fU&255 - 57 {
	case 0:
		goto bV
	default:
	case 6:
		goto bW
	}
H:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	gv = kM
bX:
	if gv&255 == 5 {
		goto bY
	}
	ag = 0
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kO + du
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kP - du) & 3
	m.StepsLeft = b - 1
	dv = Fn2649(m, l0, ag, l1, du, ag, ag)
	a = m.M
	b = m.StepsLeft
	if dv == ag {
		dA = ag
		goto j
	}
	m.StepsLeft = b - 1
	kQ = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if kQ == 0 {
		dA = ag
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nz = *(*int64)(unsafe.Add(a, uint32(l0+kR<<5+628)))
	nA = int64(*(*uint32)(unsafe.Add(a, uint32(dv)+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kS = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	if uint32(kS) <= 19 {
		goto bZ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE == 0 {
		goto I
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dx = (0-dw)&7 + dw
	dy = dx + 20
	kU = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if base.B2i32(uint32(kU) < uint32(dy))|base.B2i32(uint32(dy) < uint32(dw)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = dy
	if dx != 0 {
		z = dx
		goto J
	}
I:
	m.StepsLeft = b - 1
	kV = Fn2611(m, bD, 20)
	a = m.M
	b = m.StepsLeft
	dz = kV
b0:
	if dz != 0 {
		z = dz
		goto J
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kX = 1
	*(*uint8)(unsafe.Add(a, uint32(kW)+73)) = uint8(kX)
	gw = 0
b1:
	c = gw
	goto a
a1:
	if uint32((ac-56)&255) < 16 {
		dd = ac
		goto f
	}
	fO = ac & 255
	if base.B2i32(uint32(fO-73) < 6)|base.B2i32(fO == 17) != 0 {
		dd = ac
		goto f
	}
	af = 0
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jW + c6
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jX - c6) & 3
	m.StepsLeft = b - 1
	c7 = Fn2649(m, l0, af, l1, c6, af, af)
	a = m.M
	b = m.StepsLeft
	if c7 == af {
		dc = af
		goto k
	}
	m.StepsLeft = b - 1
	jY = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		dc = af
		goto k
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nx = *(*int64)(unsafe.Add(a, uint32(l0+jZ<<5+628)))
	ny = int64(*(*uint32)(unsafe.Add(a, uint32(c7)+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	j0 = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	if uint32(j0) <= 19 {
		goto b2
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto K
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c9 = (0-c8)&7 + c8
	da = c9 + 20
	j2 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if base.B2i32(uint32(j2) < uint32(da))|base.B2i32(uint32(da) < uint32(c8)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = da
	if c9 != 0 {
		y = c9
		goto L
	}
K:
	m.StepsLeft = b - 1
	j3 = Fn2611(m, bq, 20)
	a = m.M
	b = m.StepsLeft
	db = j3
b3:
	if db != 0 {
		y = db
		goto L
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(j4)+73)) = uint8(j5)
	fP = 0
b4:
	c = fP
	goto a
aX:
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if eI&16390 != 2 {
		cw = eI
		goto a2
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	m.StepsLeft = b - 1
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+26)))
	if iC == 0 {
		goto b5
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(iD)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = iE | 16384
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	ac = iF
	goto a0
aZ:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if h9 != 0 {
		goto b6
	}
	eD = 0
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	eE = 32772
	m.StepsLeft = b - 1
	ie = Fn3324(m, e, d+14, base.B2i32(id&eE == eE))
	a = m.M
	b = m.StepsLeft
	if ie == eD {
		c = eD
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ig + eF
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ih - eF) & 3
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	eG = ii
b7:
	if eG&255 == 5 {
		goto b8
	}
	ab = 0
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ik + cp
	il = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (il - cp) & 3
	m.StepsLeft = b - 1
	cq = Fn2649(m, l0, ab, l1, cp, ab, ab)
	a = m.M
	b = m.StepsLeft
	if cq == ab {
		cv = ab
		goto l
	}
	m.StepsLeft = b - 1
	im = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if im == 0 {
		cv = ab
		goto l
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nt = *(*int64)(unsafe.Add(a, uint32(l0+in<<5+628)))
	nu = int64(*(*uint32)(unsafe.Add(a, uint32(cq)+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	io = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if uint32(io) <= 19 {
		goto b9
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cs = (0-cr)&7 + cr
	ct = cs + 20
	iq = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if base.B2i32(uint32(iq) < uint32(ct))|base.B2i32(uint32(ct) < uint32(cr)) != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ct
	if cs != 0 {
		w = cs
		goto N
	}
M:
	m.StepsLeft = b - 1
	ir = Fn2611(m, a0, 20)
	a = m.M
	b = m.StepsLeft
	cu = ir
ca:
	if cu != 0 {
		w = cu
		goto N
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(is)+73)) = uint8(it)
	eH = 0
cb:
	c = eH
	goto a
aB:
	aa = 0
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hW + ci
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hX - ci) & 3
	m.StepsLeft = b - 1
	cj = Fn2649(m, l0, aa, l1, ci, aa, aa)
	a = m.M
	b = m.StepsLeft
	if cj == aa {
		co = aa
		goto m
	}
	m.StepsLeft = b - 1
	hY = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if hY == 0 {
		co = aa
		goto m
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nr = *(*int64)(unsafe.Add(a, uint32(l0+hZ<<5+628)))
	ns = int64(*(*uint32)(unsafe.Add(a, uint32(cj)+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	h0 = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	if uint32(h0) <= 19 {
		goto cc
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ == 0 {
		goto O
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cl = (0-ck)&7 + ck
	cm = cl + 20
	h2 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if base.B2i32(uint32(h2) < uint32(cm))|base.B2i32(uint32(cm) < uint32(ck)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cm
	if cl != 0 {
		v = cl
		goto P
	}
O:
	m.StepsLeft = b - 1
	h3 = Fn2611(m, aY, 20)
	a = m.M
	b = m.StepsLeft
	cn = h3
cd:
	if cn != 0 {
		v = cn
		goto P
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	h5 = 1
	*(*uint8)(unsafe.Add(a, uint32(h4)+73)) = uint8(h5)
	eB = 0
ce:
	c = eB
	goto a
az:
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nq = *(*int64)(unsafe.Add(a, uint32(l0+hM<<5+628)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hN = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	if uint32(hN) <= 15 {
		goto cf
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto Q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cf = (0-ce)&7 + ce
	cg = cf + 16
	hP = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if base.B2i32(uint32(hP) < uint32(cg))|base.B2i32(uint32(cg) < uint32(ce)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cg
	if cf != 0 {
		F = cf
		goto R
	}
Q:
	m.StepsLeft = b - 1
	hQ = Fn2611(m, aW, 16)
	a = m.M
	b = m.StepsLeft
	ch = hQ
cg:
	if ch != 0 {
		F = ch
		goto R
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(hR)+73)) = uint8(hS)
	c = 0
	goto a
aK:
	aV = 0
	m.StepsLeft = b - 1
	ez = Fn2653(m, l0, l1, 1057, aV, aV)
	a = m.M
	b = m.StepsLeft
	if ez == aV {
		c = aV
		goto a
	}
	m.StepsLeft = b - 1
	hL = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if hL != 0 {
		goto ch
	}
	eA = 0
ci:
	c = eA
	goto a
aA:
	m.StepsLeft = b - 1
	hK = Fn2652(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = hK
	goto a
ch:
	eA = ez
	goto ci
R:
	hT = 1001
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(hT)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = nq
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	hV = hU & 248
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(hV)
	c = F
	goto a
cf:
	m.StepsLeft = b - 1
	hO = Fn2612(m, aW, 16)
	a = m.M
	b = m.StepsLeft
	ch = hO
	goto cg
m:
	eB = co
	goto ce
P:
	h6 = 1002
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(h6)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cj
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	h8 = h7 & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(h8)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = nr&-4294967296 | ns
	co = v
	goto m
cc:
	m.StepsLeft = b - 1
	h1 = Fn2612(m, aY, 20)
	a = m.M
	b = m.StepsLeft
	cn = h1
	goto cd
b6:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(ia+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(eC)
	eG = eC
	goto b7
b8:
	m.StepsLeft = b - 1
	ij = Fn2656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ij
	goto a
l:
	eH = cv
	goto cb
N:
	iu = 1002
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(iu)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	iw = iv & 248
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(iw)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = nt&-4294967296 | nu
	cv = w
	goto l
b9:
	m.StepsLeft = b - 1
	ip = Fn2612(m, a0, 20)
	a = m.M
	b = m.StepsLeft
	cu = ip
	goto ca
b5:
	eJ = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, eJ, 1)
	a = m.M
	b = m.StepsLeft
	c = eJ
	goto a
b:
	ae = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jJ + cZ
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jK - cZ) & 3
	m.StepsLeft = b - 1
	c0 = Fn2649(m, l0, ae, l1, cZ, ae, ae)
	a = m.M
	b = m.StepsLeft
	if c0 == ae {
		c5 = ae
		goto n
	}
	m.StepsLeft = b - 1
	jL = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if jL == 0 {
		c5 = ae
		goto n
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nv = *(*int64)(unsafe.Add(a, uint32(l0+jM<<5+628)))
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(c0)+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jN = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	if uint32(jN) <= 19 {
		goto cj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto S
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	c2 = (0-c1)&7 + c1
	c3 = c2 + 20
	jP = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if base.B2i32(uint32(jP) < uint32(c3))|base.B2i32(uint32(c3) < uint32(c1)) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = c3
	if c2 != 0 {
		x = c2
		goto T
	}
S:
	m.StepsLeft = b - 1
	jQ = Fn2611(m, bo, 20)
	a = m.M
	b = m.StepsLeft
	c4 = jQ
ck:
	if c4 != 0 {
		x = c4
		goto T
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(jR)+73)) = uint8(jS)
	fN = 0
cl:
	c = fN
	goto a
p:
	eW = d + 14
	am = e - 948
	eX = *(*int32)(unsafe.Add(a, uint32(am)+756))
	if eX != 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	iV = Fn3324(m, e, eW, 1)
	a = m.M
	b = m.StepsLeft
	eZ = iV
cn:
	if eZ == 0 {
		goto bg
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iW + e0
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (e1 - e0) & 3
	f = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+532))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(H) < uint32(j) {
		goto co
	}
	m.StepsLeft = b - 1
	Fn10874(m, H, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	Fn10874(m, a2, cy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if uint32(cy) <= uint32(a2) {
		goto cp
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(eR+a2<<2)))
	if uint32(iN) <= uint32(eO) {
		goto cq
	}
	eS = 0
cr:
	eT = eS
	eU = 1
	goto a4
cq:
	iO = *(*int32)(unsafe.Add(a, uint32(eR+eQ<<2)))
	eS = base.B2i32(uint32(eO) < uint32(iO))
	goto cr
a5:
	eV = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, eV, 1)
	a = m.M
	b = m.StepsLeft
	c = eV
	goto a
cm:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(am)+756)) = eX - cz
	iT = *(*int32)(unsafe.Add(a, uint32(am)+752))
	eY = (iT + cz) & 3
	*(*int32)(unsafe.Add(a, uint32(am)+752)) = eY
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(am+eY<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(iU)
	eZ = cz
	goto cn
U:
	e6 = ad + e1<<5
	I = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+532))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(J) < uint32(k) {
		goto cs
	}
	m.StepsLeft = b - 1
	Fn10874(m, J, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10874(m, a6, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	m.StepsLeft = b - 1
	Fn10874(m, a3, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	Fn10874(m, ap, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn10874(m, ao, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(an+H<<2)))
	if uint32(iX) <= uint32(G) {
		goto cx
	}
	a4 = 0
cy:
	e2 = j - 2
	if uint32(e2) <= uint32(a4) {
		goto cz
	}
	a5 = a4
	cA = e2
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	e4 = int32(uint32(cA-a5)>>(uint(e3)%32)) + a5
	a6 = e4 + e3
	if uint32(j) <= uint32(a6) {
		goto ct
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an+a6<<2)))
	i1 = base.B2i32(uint32(G) < uint32(cB))
	if uint32(G) < uint32(cB) {
		goto cB
	}
	cC = cA
cC:
	if uint32(G) < uint32(cB) {
		goto cD
	}
	a7 = a6
cE:
	if uint32(a7) < uint32(cC) {
		a5 = a7
		cA = cC
		goto cA
	}
	cD = a7
cF:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = cD
	cE = cD
V:
	e5 = cE
	goto U
cx:
	ao = H + 1
	if uint32(j) <= uint32(ao) {
		goto cw
	}
	iY = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	if uint32(G) < uint32(iY) {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ao
	ap = H + 2
	if uint32(j) <= uint32(ap) {
		goto cv
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(an+ap<<2)))
	if uint32(G) < uint32(iZ) {
		cE = ao
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ap
	a3 = H + 3
	if uint32(j) <= uint32(a3) {
		goto cu
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(an+a3<<2)))
	if uint32(G) < uint32(i0) {
		cE = ap
		goto V
	}
	a4 = a3
	goto cy
cG:
	e5 = H
	goto U
cz:
	cD = a4
	goto cF
cB:
	cC = e4
	goto cC
cD:
	a7 = a5
	goto cE
W:
	if e5 != fa {
		goto b
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	fb = i7
	goto a6
cH:
	m.StepsLeft = b - 1
	Fn10874(m, bb, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn10874(m, a8, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	m.StepsLeft = b - 1
	Fn10874(m, as, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	m.StepsLeft = b - 1
	Fn10874(m, ar, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(aq+J<<2)))
	if uint32(i2) <= uint32(I) {
		goto cL
	}
	a9 = 0
cM:
	e7 = k - 2
	if uint32(e7) <= uint32(a9) {
		goto cN
	}
	ba = a9
	cF = e7
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 1
	e9 = int32(uint32(cF-ba)>>(uint(e8)%32)) + ba
	bb = e9 + e8
	if uint32(k) <= uint32(bb) {
		goto cH
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aq+bb<<2)))
	i6 = base.B2i32(uint32(I) < uint32(cG))
	if uint32(I) < uint32(cG) {
		goto cP
	}
	cH = cF
cQ:
	if uint32(I) < uint32(cG) {
		goto cR
	}
	bc = bb
cS:
	if uint32(bc) < uint32(cH) {
		ba = bc
		cF = cH
		goto cO
	}
	cI = bc
cT:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = cI
	cJ = cI
X:
	fa = cJ
	goto W
cL:
	ar = J + 1
	if uint32(k) <= uint32(ar) {
		goto cK
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aq+ar<<2)))
	if uint32(I) < uint32(i3) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ar
	as = J + 2
	if uint32(k) <= uint32(as) {
		goto cJ
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aq+as<<2)))
	if uint32(I) < uint32(i4) {
		cJ = ar
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = as
	a8 = J + 3
	if uint32(k) <= uint32(a8) {
		goto cI
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aq+a8<<2)))
	if uint32(I) < uint32(i5) {
		cJ = as
		goto X
	}
	a9 = a8
	goto cM
cU:
	fa = J
	goto W
cN:
	cI = a9
	goto cT
cP:
	cH = e9
	goto cQ
cR:
	bc = ba
	goto cS
a7:
	i8 = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+4)))
	if i9&6 != 0 {
		goto a8
	}
	goto b
a9:
	ff = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = fe - ff
	jc = *(*int32)(unsafe.Add(a, uint32(s)+752))
	fg = (jc + ff) & 3
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = fg
	fi = s + fg<<5 + 624
	goto ba
bf:
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jH + fM
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jI - fM) & 3
	goto b
r:
	fu = 0
	fv = d + 14
	at = e - 948
	fw = *(*int32)(unsafe.Add(a, uint32(at)+756))
	if fw != 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	jt = Fn3324(m, e, fv, fu)
	a = m.M
	b = m.StepsLeft
	fy = jt
cW:
	if fy == 0 {
		c = fu
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ju + fz
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fA - fz) & 3
	g = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+532))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(L) < uint32(l) {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn10874(m, L, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn10874(m, bd, cM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if uint32(cM) <= uint32(bd) {
		goto cY
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(fp+bd<<2)))
	if uint32(jl) <= uint32(fm) {
		goto cZ
	}
	fq = 0
c0:
	fr = fq
	fs = 1
	goto bc
cZ:
	jm = *(*int32)(unsafe.Add(a, uint32(fp+fo<<2)))
	fq = base.B2i32(uint32(fm) < uint32(jm))
	goto c0
bd:
	ft = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, ft, 1)
	a = m.M
	b = m.StepsLeft
	c = ft
	goto a
cV:
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(at)+756)) = fw - cN
	jr = *(*int32)(unsafe.Add(a, uint32(at)+752))
	fx = (jr + cN) & 3
	*(*int32)(unsafe.Add(a, uint32(at)+752)) = fx
	js = int32(*(*uint8)(unsafe.Add(a, uint32(at+fx<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(js)
	fy = cN
	goto cW
Y:
	fF = ad + fA<<5
	N = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+532))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) < uint32(n) {
		goto c1
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	Fn10874(m, bh, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	m.StepsLeft = b - 1
	Fn10874(m, be, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.StepsLeft = b - 1
	Fn10874(m, aw, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.StepsLeft = b - 1
	Fn10874(m, av, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(au+L<<2)))
	if uint32(jv) <= uint32(K) {
		goto c6
	}
	bf = 0
c7:
	fB = l - 2
	if uint32(fB) <= uint32(bf) {
		goto c8
	}
	bg = bf
	cO = fB
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = 1
	fD = int32(uint32(cO-bg)>>(uint(fC)%32)) + bg
	bh = fD + fC
	if uint32(l) <= uint32(bh) {
		goto c2
	}
	cP = *(*int32)(unsafe.Add(a, uint32(au+bh<<2)))
	jz = base.B2i32(uint32(K) < uint32(cP))
	if uint32(K) < uint32(cP) {
		goto da
	}
	cQ = cO
db:
	if uint32(K) < uint32(cP) {
		goto dc
	}
	bi = bh
dd:
	if uint32(bi) < uint32(cQ) {
		bg = bi
		cO = cQ
		goto c9
	}
	cR = bi
de:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = cR
	cS = cR
Z:
	fE = cS
	goto Y
c6:
	av = L + 1
	if uint32(l) <= uint32(av) {
		goto c5
	}
	jw = *(*int32)(unsafe.Add(a, uint32(au+av<<2)))
	if uint32(K) < uint32(jw) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = av
	aw = L + 2
	if uint32(l) <= uint32(aw) {
		goto c4
	}
	jx = *(*int32)(unsafe.Add(a, uint32(au+aw<<2)))
	if uint32(K) < uint32(jx) {
		cS = av
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = aw
	be = L + 3
	if uint32(l) <= uint32(be) {
		goto c3
	}
	jy = *(*int32)(unsafe.Add(a, uint32(au+be<<2)))
	if uint32(K) < uint32(jy) {
		cS = aw
		goto Z
	}
	bf = be
	goto c7
df:
	fE = L
	goto Y
c8:
	cR = bf
	goto de
da:
	cQ = fD
	goto db
dc:
	bi = bg
	goto dd
aa:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if fJ != fE {
		goto dg
	}
	fK = jF
dh:
	cY = fK
	goto be
di:
	m.StepsLeft = b - 1
	Fn10874(m, bm, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	m.StepsLeft = b - 1
	Fn10874(m, bj, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	m.StepsLeft = b - 1
	Fn10874(m, az, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	m.StepsLeft = b - 1
	Fn10874(m, ay, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(ax+O<<2)))
	if uint32(jA) <= uint32(N) {
		goto dm
	}
	bk = 0
dn:
	fG = n - 2
	if uint32(fG) <= uint32(bk) {
		goto do
	}
	bl = bk
	cT = fG
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = 1
	fI = int32(uint32(cT-bl)>>(uint(fH)%32)) + bl
	bm = fI + fH
	if uint32(n) <= uint32(bm) {
		goto di
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax+bm<<2)))
	jE = base.B2i32(uint32(N) < uint32(cU))
	if uint32(N) < uint32(cU) {
		goto dq
	}
	cV = cT
dr:
	if uint32(N) < uint32(cU) {
		goto ds
	}
	bn = bm
dt:
	if uint32(bn) < uint32(cV) {
		bl = bn
		cT = cV
		goto dp
	}
	cW = bn
du:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = cW
	cX = cW
ab:
	fJ = cX
	goto aa
dm:
	ay = O + 1
	if uint32(n) <= uint32(ay) {
		goto dl
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ax+ay<<2)))
	if uint32(N) < uint32(jB) {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ay
	az = O + 2
	if uint32(n) <= uint32(az) {
		goto dk
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ax+az<<2)))
	if uint32(N) < uint32(jC) {
		cX = ay
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = az
	bj = O + 3
	if uint32(n) <= uint32(bj) {
		goto dj
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ax+bj<<2)))
	if uint32(N) < uint32(jD) {
		cX = az
		goto ab
	}
	bk = bj
	goto dn
dv:
	fJ = O
	goto aa
do:
	cW = bk
	goto du
dq:
	cV = fI
	goto dr
ds:
	bn = bl
	goto dt
dg:
	fK = 1
	goto dh
n:
	fN = c5
	goto cl
T:
	jT = 1002
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(jT)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	jV = jU & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(jV)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = nv&-4294967296 | nw
	c5 = x
	goto n
cj:
	m.StepsLeft = b - 1
	jO = Fn2612(m, bo, 20)
	a = m.M
	b = m.StepsLeft
	c4 = jO
	goto ck
k:
	fP = dc
	goto b4
L:
	j6 = 1002
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(j6)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	j8 = j7 & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(j8)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = nx&-4294967296 | ny
	dc = y
	goto k
b2:
	m.StepsLeft = b - 1
	j1 = Fn2612(m, bq, 20)
	a = m.M
	b = m.StepsLeft
	db = j1
	goto b3
bT:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(fQ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ka)
	fU = dd
	fV = fQ
	fW = er
	goto bU
bV:
	df = l0 + 624
	fX = df + fV<<5
	if fW != 0 {
		goto ac
	}
	fY = d + 14
	dg = l0 + 88
	fZ = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	f0 = 0
	kh = *(*int32)(unsafe.Add(a, uint32(dg)+528))
	bs = kg - kh
	f1 = bs + 1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if uint32(f1) < uint32(dh) {
		goto dw
	}
	f4 = f0
	f5 = f0
dx:
	*(*uint8)(unsafe.Add(a, uint32(fY)+1)) = uint8(f5)
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(f4)
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if kk == 0 {
		goto dy
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if kl == 0 {
		goto ac
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(df+(km+1)&3<<5))))
	gn = kn
dz:
	if gn&255 != 29 {
		goto H
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kE = *(*int32)(unsafe.Add(a, uint32(l0+kD<<5+628)))
	kF = m.G0
	dt = kF - 16
	m.G0 = dt
	t = e - 948
	gp = *(*int32)(unsafe.Add(a, uint32(t)+756))
	if gp != 0 {
		goto dA
	}
	gs = dt + 15
	m.StepsLeft = b - 1
	kH = Fn3324(m, e, gs, 0)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto ad
	}
	gt = gs
dB:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if kI == 29 {
		goto ad
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(t)+756))
	gu = 1
	*(*int32)(unsafe.Add(a, uint32(t)+756)) = kJ + gu
	kK = *(*int32)(unsafe.Add(a, uint32(t)+752))
	*(*int32)(unsafe.Add(a, uint32(t)+752)) = (kK - gu) & 3
ad:
	m.G0 = dt + 16
	m.StepsLeft = b - 1
	kL = Fn2660(m, l0, kE, l1, 0, 1)
	a = m.M
	b = m.StepsLeft
	c = kL
	goto a
bW:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch aA - 11 {
	case 0, 2:
		goto ae
	default:
	}
	if base.B2i32(uint32((aA-56)&255) < 16)|base.B2i32(uint32(aA-73) < 6) != 0 {
		goto ae
	}
	if aA != 17 {
		gv = aA
		goto bX
	}
ae:
	m.StepsLeft = b - 1
	kf = Fn2659(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	c = kf
	goto a
ac:
	f7 = 0
	f8 = d + 14
	aB = e - 948
	f9 = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	if f9 != 0 {
		goto dC
	}
	m.StepsLeft = b - 1
	kq = Fn3324(m, e, f8, f7)
	a = m.M
	b = m.StepsLeft
	gb = kq
dD:
	if gb == 0 {
		c = f7
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kr + gc
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gd - gc) & 3
	h = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+532))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(Q) < uint32(o) {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn10874(m, Q, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = b - 1
	Fn10874(m, bs, dh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	if uint32(dh) <= uint32(bs) {
		goto dF
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(f2+bs<<2)))
	if uint32(ki) <= uint32(fZ) {
		goto dG
	}
	f3 = 0
dH:
	f4 = f3
	f5 = 1
	goto dx
dG:
	kj = *(*int32)(unsafe.Add(a, uint32(f2+f1<<2)))
	f3 = base.B2i32(uint32(fZ) < uint32(kj))
	goto dH
dy:
	f6 = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, f6, 1)
	a = m.M
	b = m.StepsLeft
	c = f6
	goto a
dC:
	di = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+756)) = f9 - di
	ko = *(*int32)(unsafe.Add(a, uint32(aB)+752))
	ga = (ko + di) & 3
	*(*int32)(unsafe.Add(a, uint32(aB)+752)) = ga
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ga<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(kp)
	gb = di
	goto dD
af:
	gi = df + gd<<5
	R = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+532))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(S) < uint32(p) {
		goto dI
	}
	m.StepsLeft = b - 1
	Fn10874(m, S, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	m.StepsLeft = b - 1
	Fn10874(m, bw, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.StepsLeft = b - 1
	Fn10874(m, bt, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	Fn10874(m, aE, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	m.StepsLeft = b - 1
	Fn10874(m, aD, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(aC+Q<<2)))
	if uint32(ks) <= uint32(P) {
		goto dN
	}
	bu = 0
dO:
	ge = o - 2
	if uint32(ge) <= uint32(bu) {
		goto dP
	}
	bv = bu
	dj = ge
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = 1
	gg = int32(uint32(dj-bv)>>(uint(gf)%32)) + bv
	bw = gg + gf
	if uint32(o) <= uint32(bw) {
		goto dJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aC+bw<<2)))
	kw = base.B2i32(uint32(P) < uint32(dk))
	if uint32(P) < uint32(dk) {
		goto dR
	}
	dl = dj
dS:
	if uint32(P) < uint32(dk) {
		goto dT
	}
	bx = bw
dU:
	if uint32(bx) < uint32(dl) {
		bv = bx
		dj = dl
		goto dQ
	}
	dm = bx
dV:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = dm
	dn = dm
ag:
	gh = dn
	goto af
dN:
	aD = Q + 1
	if uint32(o) <= uint32(aD) {
		goto dM
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aC+aD<<2)))
	if uint32(P) < uint32(kt) {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aD
	aE = Q + 2
	if uint32(o) <= uint32(aE) {
		goto dL
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aC+aE<<2)))
	if uint32(P) < uint32(ku) {
		dn = aD
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aE
	bt = Q + 3
	if uint32(o) <= uint32(bt) {
		goto dK
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aC+bt<<2)))
	if uint32(P) < uint32(kv) {
		dn = aE
		goto ag
	}
	bu = bt
	goto dO
dW:
	gh = Q
	goto af
dP:
	dm = bu
	goto dV
dR:
	dl = gg
	goto dS
dT:
	bx = bv
	goto dU
ah:
	if gh != gm {
		goto H
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	gn = kC
	goto dz
dX:
	m.StepsLeft = b - 1
	Fn10874(m, bB, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	m.StepsLeft = b - 1
	Fn10874(m, by, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	m.StepsLeft = b - 1
	Fn10874(m, aH, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	m.StepsLeft = b - 1
	Fn10874(m, aG, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(aF+S<<2)))
	if uint32(kx) <= uint32(R) {
		goto d1
	}
	bz = 0
d2:
	gj = p - 2
	if uint32(gj) <= uint32(bz) {
		goto d3
	}
	bA = bz
	do = gj
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = 1
	gl = int32(uint32(do-bA)>>(uint(gk)%32)) + bA
	bB = gl + gk
	if uint32(p) <= uint32(bB) {
		goto dX
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aF+bB<<2)))
	kB = base.B2i32(uint32(R) < uint32(dp))
	if uint32(R) < uint32(dp) {
		goto d5
	}
	dq = do
d6:
	if uint32(R) < uint32(dp) {
		goto d7
	}
	bC = bB
d8:
	if uint32(bC) < uint32(dq) {
		bA = bC
		do = dq
		goto d4
	}
	dr = bC
d9:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = dr
	ds = dr
ai:
	gm = ds
	goto ah
d1:
	aG = S + 1
	if uint32(p) <= uint32(aG) {
		goto d0
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aF+aG<<2)))
	if uint32(R) < uint32(ky) {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aG
	aH = S + 2
	if uint32(p) <= uint32(aH) {
		goto dZ
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aF+aH<<2)))
	if uint32(R) < uint32(kz) {
		ds = aG
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aH
	by = S + 3
	if uint32(p) <= uint32(by) {
		goto dY
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aF+by<<2)))
	if uint32(R) < uint32(kA) {
		ds = aH
		goto ai
	}
	bz = by
	goto d2
ea:
	gm = S
	goto ah
d3:
	dr = bz
	goto d9
d5:
	dq = gl
	goto d6
d7:
	bC = bA
	goto d8
dA:
	gq = 1
	*(*int32)(unsafe.Add(a, uint32(t)+756)) = gp - gq
	kG = *(*int32)(unsafe.Add(a, uint32(t)+752))
	gr = (kG + gq) & 3
	*(*int32)(unsafe.Add(a, uint32(t)+752)) = gr
	gt = t + gr<<5 + 624
	goto dB
bY:
	m.StepsLeft = b - 1
	kN = Fn2656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = kN
	goto a
j:
	gw = dA
	goto b1
J:
	kY = 1002
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(kY)
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	k0 = kZ & 248
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(k0)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = nz&-4294967296 | nA
	dA = z
	goto j
bZ:
	m.StepsLeft = b - 1
	kT = Fn2612(m, bD, 20)
	a = m.M
	b = m.StepsLeft
	dz = kT
	goto b0
i:
	gx = dG
	goto bS
G:
	lb = 1002
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(lb)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ld = lc & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(ld)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = nB&-4294967296 | nC
	dG = A
	goto i
bQ:
	m.StepsLeft = b - 1
	k6 = Fn2612(m, bG, 20)
	a = m.M
	b = m.StepsLeft
	dF = k6
	goto bR
E:
	lq = 1052
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(lq)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dJ
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = gz
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ls = lr & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(ls)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = nE<<32 | nD
	bK = u
	goto h
bO:
	m.StepsLeft = b - 1
	ll = Fn2612(m, bI, 24)
	a = m.M
	b = m.StepsLeft
	dN = ll
	goto bP
e:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(hz), 156, 0)
	a = m.M
	b = m.StepsLeft
	ah = T
	goto d
A:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, 0)
	a = m.M
	b = m.StepsLeft
	ah = T
	goto d
bF:
	if bL == 0 {
		goto e
	}
	dP = bL
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+8)))
	if int32(1)<<(uint(gB)%32)&212480 != 0 {
		goto ec
	}
	gC = 0
ed:
	if gC != 0 {
		goto bL
	}
	gD = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if gD != 0 {
		dP = gD
		goto eb
	}
	goto e
ec:
	gC = base.B2i32(uint32(gB) <= 17)
	goto ed
bG:
	gG = base.B2i32(uint32(gF) <= 17)
	goto bH
bI:
	gH = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if gH != 0 {
		aK = gH
		goto z
	}
	if gE != 0 {
		goto A
	}
	goto e
bK:
	aK = aL
	gE = 1
	goto z
C:
	lL = 1056
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(lL)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dO
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	lN = lM & 248
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(lN)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = nF&-4294967296 | hz&4294967295
	ah = C
	goto d
bM:
	m.StepsLeft = b - 1
	lG = Fn2612(m, bM, 20)
	a = m.M
	b = m.StepsLeft
	dT = lG
	goto bN
aj:
	m.StepsLeft = b - 1
	lU = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if lU == 0 {
		aj = ai
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nG = *(*int64)(unsafe.Add(a, uint32(gJ+lV<<5)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lW = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	if uint32(lW) <= 19 {
		goto ee
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto ak
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	dX = (0-dW)&7 + dW
	dY = dX + 20
	lY = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if base.B2i32(uint32(lY) < uint32(dY))|base.B2i32(uint32(dY) < uint32(dW)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = dY
	if dX != 0 {
		D = dX
		goto al
	}
ak:
	m.StepsLeft = b - 1
	lZ = Fn2611(m, bQ, 20)
	a = m.M
	b = m.StepsLeft
	dZ = lZ
ef:
	if dZ != 0 {
		D = dZ
		goto al
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	l3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+73)) = uint8(l3)
	aj = 0
	goto c
bC:
	if bO != 0 {
		goto eg
	}
eh:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, 0)
	a = m.M
	b = m.StepsLeft
	aj = ai
	goto c
eg:
	bP = bO
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+8)))
	if lS == 0 {
		goto ej
	}
ek:
	gK = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if gK != 0 {
		bP = gK
		goto ei
	}
	goto eh
ej:
	lT = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if lT == dU {
		goto aj
	}
	goto ek
bD:
	dV = bO
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+8)))
	if int32(1)<<(uint(gL)%32)&212488 != 0 {
		goto em
	}
	gM = 0
en:
	if gM != 0 {
		goto aj
	}
	gN = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if gN != 0 {
		dV = gN
		goto el
	}
	goto bE
em:
	gM = base.B2i32(uint32(gL) <= 17)
	goto en
al:
	l4 = 1055
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(l4)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dU
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	l6 = l5 & 248
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(l6)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = nG&-4294967296 | hA&4294967295
	aj = D
	goto c
ee:
	m.StepsLeft = b - 1
	lX = Fn2612(m, bQ, 20)
	a = m.M
	b = m.StepsLeft
	dZ = lX
	goto ef
eo:
	m.StepsLeft = b - 1
	ma = Fn2668(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ma
	goto a
bA:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+88)))
	if l9&128 != 0 {
		goto eo
	}
	goto bB
bx:
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nI = *(*int64)(unsafe.Add(a, uint32(gP+mg<<5)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	mh = *(*int32)(unsafe.Add(a, uint32(bS)+32))
	if uint32(mh) <= 15 {
		goto ep
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto am
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	d1 = (0-d0)&7 + d0
	d2 = d1 + 16
	mj = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if base.B2i32(uint32(mj) < uint32(d2))|base.B2i32(uint32(d2) < uint32(d0)) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = d2
	if d1 != 0 {
		U = d1
		goto an
	}
am:
	m.StepsLeft = b - 1
	mk = Fn2611(m, bS, 16)
	a = m.M
	b = m.StepsLeft
	d3 = mk
eq:
	if d3 != 0 {
		U = d3
		goto an
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	mm = 1
	*(*uint8)(unsafe.Add(a, uint32(ml)+73)) = uint8(mm)
	gR = 0
	goto bz
an:
	mn = 1072
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(mn)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	mp = mo & 248
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(mp)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = nI&-4294967296 | nH
	gQ = U
	goto by
ep:
	m.StepsLeft = b - 1
	mi = Fn2612(m, bS, 16)
	a = m.M
	b = m.StepsLeft
	d3 = mi
	goto eq
bu:
	gU = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 280, gU, 1)
	a = m.M
	b = m.StepsLeft
	c = gU
	goto a
bv:
	gW = gV
	goto bw
u:
	g7 = 0
	g8 = d + 14
	aN = e - 948
	g9 = *(*int32)(unsafe.Add(a, uint32(aN)+756))
	if g9 != 0 {
		goto er
	}
	m.StepsLeft = b - 1
	mL = Fn3324(m, e, g8, g7)
	a = m.M
	b = m.StepsLeft
	hb = mL
es:
	if hb == 0 {
		c = g7
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mM + hc
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hd - hc) & 3
	i = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+532))
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(W) < uint32(q) {
		goto et
	}
	m.StepsLeft = b - 1
	Fn10874(m, W, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	m.StepsLeft = b - 1
	Fn10874(m, bV, d6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if uint32(d6) <= uint32(bV) {
		goto eu
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(g2+bV<<2)))
	if uint32(mD) <= uint32(gZ) {
		goto ev
	}
	g3 = 0
ew:
	g4 = g3
	g5 = 1
	goto bi
ev:
	mE = *(*int32)(unsafe.Add(a, uint32(g2+g1<<2)))
	g3 = base.B2i32(uint32(gZ) < uint32(mE))
	goto ew
bj:
	g6 = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, g6, 1)
	a = m.M
	b = m.StepsLeft
	c = g6
	goto a
er:
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(aN)+756)) = g9 - d7
	mJ = *(*int32)(unsafe.Add(a, uint32(aN)+752))
	ha = (mJ + d7) & 3
	*(*int32)(unsafe.Add(a, uint32(aN)+752)) = ha
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(aN+ha<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(mK)
	hb = d7
	goto es
ao:
	hi = d4 + hd<<5
	X = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+532))
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(Y) < uint32(r) {
		goto ex
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	m.StepsLeft = b - 1
	Fn10874(m, bW, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	m.StepsLeft = b - 1
	Fn10874(m, aP, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
et:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(aO+W<<2)))
	if uint32(mN) <= uint32(V) {
		goto eC
	}
	bX = 0
eD:
	he = q - 2
	if uint32(he) <= uint32(bX) {
		goto eE
	}
	bY = bX
	d8 = he
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = 1
	hg = int32(uint32(d8-bY)>>(uint(hf)%32)) + bY
	bZ = hg + hf
	if uint32(q) <= uint32(bZ) {
		goto ey
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aO+bZ<<2)))
	mR = base.B2i32(uint32(V) < uint32(d9))
	if uint32(V) < uint32(d9) {
		goto eG
	}
	ea = d8
eH:
	if uint32(V) < uint32(d9) {
		goto eI
	}
	b0 = bZ
eJ:
	if uint32(b0) < uint32(ea) {
		bY = b0
		d8 = ea
		goto eF
	}
	eb = b0
eK:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = eb
	ec = eb
ap:
	hh = ec
	goto ao
eC:
	aP = W + 1
	if uint32(q) <= uint32(aP) {
		goto eB
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aO+aP<<2)))
	if uint32(V) < uint32(mO) {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aP
	aQ = W + 2
	if uint32(q) <= uint32(aQ) {
		goto eA
	}
	mP = *(*int32)(unsafe.Add(a, uint32(aO+aQ<<2)))
	if uint32(V) < uint32(mP) {
		ec = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aQ
	bW = W + 3
	if uint32(q) <= uint32(bW) {
		goto ez
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(aO+bW<<2)))
	if uint32(V) < uint32(mQ) {
		ec = aQ
		goto ap
	}
	bX = bW
	goto eD
eL:
	hh = W
	goto ao
eE:
	eb = bX
	goto eK
eG:
	ea = hg
	goto eH
eI:
	b0 = bY
	goto eJ
aq:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if hm != hh {
		goto eM
	}
	hn = mX
eN:
	b6 = hn
	goto bk
eO:
	m.StepsLeft = b - 1
	Fn10874(m, b4, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	m.StepsLeft = b - 1
	Fn10874(m, b1, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	m.StepsLeft = b - 1
	Fn10874(m, aT, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	m.StepsLeft = b - 1
	Fn10874(m, aS, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(aR+Y<<2)))
	if uint32(mS) <= uint32(X) {
		goto eS
	}
	b2 = 0
eT:
	hj = r - 2
	if uint32(hj) <= uint32(b2) {
		goto eU
	}
	b3 = b2
	ed = hj
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = 1
	hl = int32(uint32(ed-b3)>>(uint(hk)%32)) + b3
	b4 = hl + hk
	if uint32(r) <= uint32(b4) {
		goto eO
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aR+b4<<2)))
	mW = base.B2i32(uint32(X) < uint32(ee))
	if uint32(X) < uint32(ee) {
		goto eW
	}
	ef = ed
eX:
	if uint32(X) < uint32(ee) {
		goto eY
	}
	b5 = b4
eZ:
	if uint32(b5) < uint32(ef) {
		b3 = b5
		ed = ef
		goto eV
	}
	eg = b5
e0:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = eg
	eh = eg
ar:
	hm = eh
	goto aq
eS:
	aS = Y + 1
	if uint32(r) <= uint32(aS) {
		goto eR
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aR+aS<<2)))
	if uint32(X) < uint32(mT) {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aS
	aT = Y + 2
	if uint32(r) <= uint32(aT) {
		goto eQ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(aR+aT<<2)))
	if uint32(X) < uint32(mU) {
		eh = aS
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aT
	b1 = Y + 3
	if uint32(r) <= uint32(b1) {
		goto eP
	}
	mV = *(*int32)(unsafe.Add(a, uint32(aR+b1<<2)))
	if uint32(X) < uint32(mV) {
		eh = aT
		goto ar
	}
	b2 = b1
	goto eT
e1:
	hm = Y
	goto aq
eU:
	eg = b2
	goto e0
eW:
	ef = hl
	goto eX
eY:
	b5 = b3
	goto eZ
eM:
	hn = 1
	goto eN
bl:
	mY = *(*int32)(unsafe.Add(a, uint32(hp)+8))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY)+4)))
	if mZ&6 == 0 {
		goto w
	}
	goto t
bm:
	m2 = *(*int32)(unsafe.Add(a, uint32(Z)+752))
	ht = 1
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+(m2+ht)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(m3)
	hv = ht
	goto bp
bn:
	m5 = *(*int32)(unsafe.Add(a, uint32(Z)+756))
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+756)) = m5 + ei
	m6 = *(*int32)(unsafe.Add(a, uint32(Z)+752))
	*(*int32)(unsafe.Add(a, uint32(Z)+752)) = (m6 - ei) & 3
	hu = ei
	goto bo
bq:
	m.StepsLeft = b - 1
	m8 = Fn2656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = m8
	goto a
g:
	hw = ep
	goto bt
y:
	nj = 1002
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(nj)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	nl = nk & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(nl)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = nJ&-4294967296 | nK
	ep = E
	goto g
br:
	m.StepsLeft = b - 1
	ne = Fn2612(m, b7, 20)
	a = m.M
	b = m.StepsLeft
	eo = ne
	goto bs
av:
	np = *(*int32)(unsafe.Add(a, uint32(eq)+104))
	*(*int32)(unsafe.Add(a, uint32(eq)+104)) = np - 1
	goto aw
}
func Fn2834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var er, hB, d, al, b9, hC, hD, aU, es, ca, hE, hF, cb, cc, et, hG int32
	var e, eu, ev, hH, ew, ex, ey, hI, hJ, cd, hK, aV, ez, hL, eA, hM int32
	var aW, hN, hO, aX, ce, cf, cg, hP, hQ, ch, hR, hS, F, hT, hU, hV int32
	var aa, hW, ci, hX, cj, hY, hZ, aY, h0, h1, aZ, ck, cl, cm, h2, h3 int32
	var cn, h4, h5, v, h6, h7, h8, co, eB, h9, ia, eC, eD, ib, ic, id int32
	var eE, ie, ig, eF, ih, ii, eG, ij, ab, ik, cp, il, cq, im, in, a0 int32
	var io, ip, a1, cr, cs, ct, iq, ir, cu, is, it, w, iu, iv, iw, cv int32
	var eH, ix, iy, eI, iz, iA, iB, iC, eJ, iD, eK, iE, iF, ac, iG, iH int32
	var iI, cw, eL, ad, iJ, eM, iK, eN, cx, eO, iL, eP, iM, a2, eQ, cy int32
	var eR, iN, iO, eS, eT, eU, iP, eV, iQ, iR, iS, eW, am, eX, cz, iT int32
	var eY, iU, iV, eZ, iW, e0, e1, f, G, H, j, an, iX, ao, iY, ap int32
	var iZ, a3, i0, a4, e2, a5, cA, e3, e4, a6, cB, i1, cC, a7, cD, cE int32
	var e5, e6, I, J, k, aq, i2, ar, i3, as, i4, a8, i5, a9, e7, ba int32
	var cF, e8, e9, bb, cG, i6, cH, bc, cI, cJ, fa, i7, fb, fc, fd, i8 int32
	var i9, ja, jb, cK, s, fe, ff, jc, fg, fh, jd, fi, je, jf, fj, jg int32
	var jh, fk, ji, fl, cL, fm, jj, fn, jk, bd, fo, cM, fp, jl, jm, fq int32
	var fr, fs, jn, ft, jo, jp, jq, fu, fv, at, fw, cN, jr, fx, js, jt int32
	var fy, ju, fz, fA, g, K, L, l, au, jv, av, jw, aw, jx, be, jy int32
	var bf, fB, bg, cO, fC, fD, bh, cP, jz, cQ, bi, cR, cS, fE, fF, N int32
	var O, n, ax, jA, ay, jB, az, jC, bj, jD, bk, fG, bl, cT, fH, fI int32
	var bm, cU, jE, cV, bn, cW, cX, fJ, jF, fK, cY, fL, jG, jH, fM, jI int32
	var ae, jJ, cZ, jK, c0, jL, jM, bo, jN, jO, bp, c1, c2, c3, jP, jQ int32
	var c4, jR, jS, x, jT, jU, jV, c5, fN, fO, af, jW, c6, jX, c7, jY int32
	var jZ, bq, j0, j1, br, c8, c9, da, j2, j3, db, j4, j5, y, j6, j7 int32
	var j8, dc, fP, dd, j9, fQ, ka, de, kb, kc, fR, fS, kd, fT, ke, fU int32
	var fV, fW, aA, kf, df, fX, fY, dg, fZ, kg, f0, kh, bs, f1, dh, f2 int32
	var ki, kj, f3, f4, f5, kk, f6, kl, km, kn, f7, f8, aB, f9, di, ko int32
	var ga, kp, kq, gb, kr, gc, gd, h, P, Q, o, aC, ks, aD, kt, aE int32
	var ku, bt, kv, bu, ge, bv, dj, gf, gg, bw, dk, kw, dl, bx, dm, dn int32
	var gh, gi, R, S, p, aF, kx, aG, ky, aH, kz, by, kA, bz, gj, bA int32
	var do, gk, gl, bB, dp, kB, dq, bC, dr, ds, gm, kC, gn, kD, kE, kF int32
	var dt, t, gp, gq, kG, gr, gs, kH, gt, kI, kJ, gu, kK, kL, kM, gv int32
	var kN, ag, kO, du, kP, dv, kQ, kR, bD, kS, kT, bE, dw, dx, dy, kU int32
	var kV, dz, kW, kX, z, kY, kZ, k0, dA, gw, bF, aI, k1, k2, dB, k3 int32
	var k4, bG, k5, k6, bH, dC, dD, dE, k7, k8, dF, k9, la, A, lb, lc int32
	var ld, dG, gx, le, lf, dH, lg, gy, B, lh, li, dI, lj, gz, dJ, bI int32
	var lk, ll, bJ, dK, dL, dM, lm, ln, dN, lo, lp, u, lq, lr, ls, bK int32
	var lt, lu, lv, lw, T, lx, aJ, gA, ly, lz, lA, bL, dO, dP, gB, gC int32
	var gD, aK, gE, gF, gG, gH, gI, aL, lB, lC, lD, lE, bM, lF, lG, bN int32
	var dQ, dR, dS, lH, lI, dT, lJ, lK, C, lL, lM, lN, ah, ai, lO, aM int32
	var gJ, lP, lQ, lR, bO, dU, bP, lS, lT, gK, dV, gL, gM, gN, lU, lV int32
	var bQ, lW, lX, bR, dW, dX, dY, lY, lZ, dZ, l2, l3, D, l4, l5, l6 int32
	var aj, l7, gO, l8, l9, ma, mb, mc, md, gP, me, mf, mg, bS, mh, mi int32
	var bT, d0, d1, d2, mj, mk, d3, ml, mm, U, mn, mo, mp, gQ, gR, mq int32
	var mr, gS, ms, gT, mt, mu, mv, mw, mx, gU, bU, gV, my, gW, d4, mz int32
	var gX, mA, gY, d5, gZ, mB, g0, mC, bV, g1, d6, g2, mD, mE, g3, g4 int32
	var g5, mF, g6, mG, mH, mI, g7, g8, aN, g9, d7, mJ, ha, mK, mL, hb int32
	var mM, hc, hd, i, V, W, q, aO, mN, aP, mO, aQ, mP, bW, mQ, bX int32
	var he, bY, d8, hf, hg, bZ, d9, mR, ea, b0, eb, ec, hh, hi, X, Y int32
	var r, aR, mS, aS, mT, aT, mU, b1, mV, b2, hj, b3, ed, hk, hl, b4 int32
	var ee, mW, ef, b5, eg, eh, hm, mX, hn, b6, ho, hp, hq, mY, mZ, m0 int32
	var hr, hs, Z, m1, m2, ht, m3, m4, m5, ei, m6, hu, hv, m7, m8, ak int32
	var m9, ej, na, ek, nb, nc, b7, nd, ne, b8, el, em, en, nf, ng, eo int32
	var nh, ni, E, nj, nk, nl, ep, hw, nm, nn, hx, hy, no, c, eq, np int32
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, hz int64
	var nF, hA, nG, nH, nI, nJ, nK int64
	_, _, _, _, _, _, _, _ = i1, i6, jz, jE, kw, kB, mR, mW
	er = 0
	hB = m.G0
	d = hB - 16
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if b9 == er {
		goto as
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b9)+104))
	*(*int32)(unsafe.Add(a, uint32(b9)+104)) = hD + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if ca == 0 {
		cb = es
		cc = aU
		goto o
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ca)+104))
	hF = *(*int32)(unsafe.Add(a, uint32(ca)+108))
	if uint32(hF) <= uint32(hE) {
		et = aU
		goto at
	}
	cb = es
	cc = aU
o:
	if uint32(cb) < uint32(d) {
		goto au
	}
	et = cc
at:
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(et)+72)) = uint8(hG)
	c = 0
a:
	eq = *(*int32)(unsafe.Add(a, uint32(al)+100))
	if eq != 0 {
		goto av
	}
aw:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
au:
	e = l0 + 948
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if eu != 0 {
		goto ax
	}
	ey = 0
	m.StepsLeft = b - 1
	hI = Fn3351(m, e, d+13, 1)
	a = m.M
	b = m.StepsLeft
	if hI == ey {
		c = ey
		goto a
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	cd = hJ
ay:
	switch cd&255 - 2 {
	case 0:
		goto az
	default:
		ac = cd
	case 11:
		goto aA
	case 18:
		goto aB
	case 27:
		goto aC
	case 28:
		goto aD
	case 30:
		goto aE
	case 33:
		goto aF
	case 34:
		goto aG
	case 35:
		goto aH
	case 36:
		goto aI
	case 37:
		goto aJ
	case 38:
		goto aK
	case 39:
		goto aL
	case 40:
		goto aM
	case 41:
		goto aN
	case 42:
		goto aO
	case 44:
		goto aP
	case 45:
		goto aQ
	case 46:
		goto aR
	case 47:
		goto aS
	case 48:
		goto aT
	case 49:
		goto aU
	case 50:
		goto aV
	case 51:
		goto aW
	case 56:
		goto aX
	case 68:
		goto aY
	case 69:
		goto aZ
	}
a0:
	if ac&255 != 58 {
		goto a1
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	cw = iI
a2:
	eL = 0
	if base.B2i32(cw&6 == eL)|base.B2i32(cw&16384 == eL) != 0 {
		dd = 58
		goto f
	}
	ad = l0 + 624
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eM = ad + iJ<<5
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iK == 0 {
		goto p
	}
	eN = d + 14
	cx = l0 + 88
	eO = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	eP = 0
	iM = *(*int32)(unsafe.Add(a, uint32(cx)+528))
	a2 = iL - iM
	eQ = a2 + 1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uint32(eQ) < uint32(cy) {
		goto a3
	}
	eT = eP
	eU = eP
a4:
	*(*uint8)(unsafe.Add(a, uint32(eN)+1)) = uint8(eU)
	*(*uint8)(unsafe.Add(a, uint32(eN))) = uint8(eT)
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if iP == 0 {
		goto a5
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if iQ == 0 {
		goto p
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(iR+1)&3<<5))))
	fb = iS
a6:
	if fb&255 != 70 {
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	if fd == 0 {
		goto a7
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+8)))
	if ja == 3 {
		goto b
	}
a8:
	jb = m.G0
	cK = jb - 16
	m.G0 = cK
	s = e - 948
	fe = *(*int32)(unsafe.Add(a, uint32(s)+756))
	if fe != 0 {
		goto a9
	}
	fh = cK + 15
	m.StepsLeft = b - 1
	jd = Fn3351(m, e, fh, 1)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		goto q
	}
	fi = fh
ba:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if je == 70 {
		goto q
	}
	jf = *(*int32)(unsafe.Add(a, uint32(s)+756))
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = jf + fj
	jg = *(*int32)(unsafe.Add(a, uint32(s)+752))
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = (jg - fj) & 3
q:
	m.G0 = cK + 16
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fk = ad + jh<<5
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ji == 0 {
		goto r
	}
	fl = d + 14
	cL = l0 + 88
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	fn = 0
	jk = *(*int32)(unsafe.Add(a, uint32(cL)+528))
	bd = jj - jk
	fo = bd + 1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if uint32(fo) < uint32(cM) {
		goto bb
	}
	fr = fn
	fs = fn
bc:
	*(*uint8)(unsafe.Add(a, uint32(fl)+1)) = uint8(fs)
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(fr)
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if jn == 0 {
		goto bd
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if jo == 0 {
		goto r
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(jp+1)&3<<5))))
	cY = jq
be:
	if uint32((cY-56)&255) < 16 {
		goto s
	}
	fL = cY & 255
	if uint32(fL-73) < 6 {
		goto s
	}
	if fL != 17 {
		goto bf
	}
s:
	m.StepsLeft = b - 1
	jG = Fn2847(m, l0, l1, 7)
	a = m.M
	b = m.StepsLeft
	c = jG
	goto a
as:
	hC = *(*int32)(unsafe.Add(a, uint32(al)+92))
	cb = hC
	cc = al
	goto o
ax:
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eu - ev
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ew = (hH + ev) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ew<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ex)
	cd = ex
	goto ay
t:
	m.StepsLeft = b - 1
	no = Fn2847(m, l0, l1, 6)
	a = m.M
	b = m.StepsLeft
	c = no
	goto a
bg:
	c = 0
	goto a
aR:
	hy = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 219, hy, 1)
	a = m.M
	b = m.StepsLeft
	c = hy
	goto a
aQ:
	hx = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 185, hx, 1)
	a = m.M
	b = m.StepsLeft
	c = hx
	goto a
aU:
	m.StepsLeft = b - 1
	nn = Fn2864(m, l0)
	a = m.M
	b = m.StepsLeft
	c = nn
	goto a
aV:
	m.StepsLeft = b - 1
	nm = Fn2863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = nm
	goto a
aY:
	d4 = l0 + 624
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gX = d4 + mz<<5
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if mA == 0 {
		goto u
	}
	gY = d + 14
	d5 = l0 + 88
	gZ = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	g0 = 0
	mC = *(*int32)(unsafe.Add(a, uint32(d5)+528))
	bV = mB - mC
	g1 = bV + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	if uint32(g1) < uint32(d6) {
		goto bh
	}
	g4 = g0
	g5 = g0
bi:
	*(*uint8)(unsafe.Add(a, uint32(gY)+1)) = uint8(g5)
	*(*uint8)(unsafe.Add(a, uint32(gY))) = uint8(g4)
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if mF == 0 {
		goto bj
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if mG == 0 {
		goto u
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(d4+(mH+1)&3<<5))))
	b6 = mI
bk:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(b6)
	if uint32((b6-56)&255) < 16 {
		goto v
	}
	ho = b6 & 255
	if uint32(ho-73) < 6 {
		goto v
	}
	if ho != 17 {
		goto w
	}
v:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+16))
	if hq == 0 {
		goto bl
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+8)))
	if m0 != 3 {
		goto t
	}
w:
	hr = 0
	hs = d + 12
	Z = e - 948
	m1 = *(*int32)(unsafe.Add(a, uint32(Z)+756))
	if m1 != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	m4 = Fn3351(m, e, hs, hr)
	a = m.M
	b = m.StepsLeft
	if m4 != 0 {
		goto bn
	}
	hu = 0
bo:
	hv = hu
bp:
	if hv == 0 {
		c = hr
		goto a
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if m7 == 5 {
		goto bq
	}
	ak = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ej = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = m9 + ej
	na = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (na - ej) & 3
	m.StepsLeft = b - 1
	ek = Fn2838(m, l0, ak, l1, ej, ak, ak)
	a = m.M
	b = m.StepsLeft
	if ek == ak {
		ep = ak
		goto g
	}
	m.StepsLeft = b - 1
	nb = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if nb == 0 {
		ep = ak
		goto g
	}
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nJ = *(*int64)(unsafe.Add(a, uint32(l0+nc<<5+628)))
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(ek)+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	nd = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	if uint32(nd) <= 19 {
		goto br
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	em = (0-el)&7 + el
	en = em + 20
	nf = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if base.B2i32(uint32(nf) < uint32(en))|base.B2i32(uint32(en) < uint32(el)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = en
	if em != 0 {
		E = em
		goto y
	}
x:
	m.StepsLeft = b - 1
	ng = Fn2611(m, b7, 20)
	a = m.M
	b = m.StepsLeft
	eo = ng
bs:
	if eo != 0 {
		E = eo
		goto y
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ni = 1
	*(*uint8)(unsafe.Add(a, uint32(nh)+73)) = uint8(ni)
	hw = 0
bt:
	c = hw
	goto a
aL:
	mu = *(*int32)(unsafe.Add(a, uint32(l0)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	m.StepsLeft = b - 1
	mw = m.T0[mv].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+20)))
	if mx == 1 {
		goto bu
	}
	bU = 0
	m.StepsLeft = b - 1
	gV = Fn2842(m, l0, l1, 1058, bU, bU)
	a = m.M
	b = m.StepsLeft
	if gV == bU {
		c = bU
		goto a
	}
	m.StepsLeft = b - 1
	my = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if my != 0 {
		goto bv
	}
	gW = 0
bw:
	c = gW
	goto a
aW:
	gT = 0
	m.StepsLeft = b - 1
	mt = Fn2861(m, l0, l1, gT, gT)
	a = m.M
	b = m.StepsLeft
	c = mt
	goto a
aC:
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mr = *(*int32)(unsafe.Add(a, uint32(l0+mq<<5+628)))
	gS = 0
	m.StepsLeft = b - 1
	ms = Fn2848(m, l0, mr, l1, gS, gS)
	a = m.M
	b = m.StepsLeft
	c = ms
	goto a
aT:
	gP = l0 + 628
	me = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(gP+me<<5))))
	m.StepsLeft = b - 1
	mf = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if mf != 0 {
		goto bx
	}
	gQ = 0
by:
	gR = gQ
bz:
	c = gR
	goto a
aP:
	m.StepsLeft = b - 1
	md = Fn2859(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = md
	goto a
aS:
	m.StepsLeft = b - 1
	mc = Fn2858(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = mc
	goto a
aM:
	m.StepsLeft = b - 1
	mb = Fn2857(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = mb
	goto a
aN:
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+4)))
	if l8&4 != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8469615
	m.StepsLeft = b - 1
	Fn11114(m, l0, 170, d, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
aI:
	ai = 0
	lO = m.G0
	aM = lO - 16
	m.G0 = aM
	gJ = l0 + 628
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hA = *(*int64)(unsafe.Add(a, uint32(gJ+lP<<5)))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ai
	m.StepsLeft = b - 1
	lQ = Fn2871(m, l0, l1, aM+12)
	a = m.M
	b = m.StepsLeft
	if lQ == ai {
		aj = ai
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(lR)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if dU != 0 {
		goto bC
	}
	if bO != 0 {
		goto bD
	}
bE:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(hA), 295, 0)
	a = m.M
	b = m.StepsLeft
	aj = ai
c:
	m.G0 = aM + 16
	c = aj
	goto a
aJ:
	T = 0
	lx = m.G0
	aJ = lx - 16
	m.G0 = aJ
	gA = l0 + 628
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hz = *(*int64)(unsafe.Add(a, uint32(gA+ly<<5)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = T
	m.StepsLeft = b - 1
	lz = Fn2871(m, l0, l1, aJ+12)
	a = m.M
	b = m.StepsLeft
	if lz == T {
		ah = T
		goto d
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(lA)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if dO == 0 {
		goto bF
	}
	if bL == 0 {
		goto e
	}
	aK = bL
	gE = T
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if int32(1)<<(uint(gF)%32)&212480 != 0 {
		goto bG
	}
	gG = 0
bH:
	if gG == 0 {
		goto bI
	}
	gI = aK
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	if aL == 0 {
		goto A
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if lB != 0 {
		goto bK
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if lC != dO {
		gI = aL
		goto bJ
	}
bL:
	m.StepsLeft = b - 1
	lD = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if lD == 0 {
		ah = T
		goto d
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nF = *(*int64)(unsafe.Add(a, uint32(gA+lE<<5)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lF = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	if uint32(lF) <= 19 {
		goto bM
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dR = (0-dQ)&7 + dQ
	dS = dR + 20
	lH = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if base.B2i32(uint32(lH) < uint32(dS))|base.B2i32(uint32(dS) < uint32(dQ)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = dS
	if dR != 0 {
		C = dR
		goto C
	}
B:
	m.StepsLeft = b - 1
	lI = Fn2611(m, bM, 20)
	a = m.M
	b = m.StepsLeft
	dT = lI
bN:
	if dT != 0 {
		C = dT
		goto C
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lK = 1
	*(*uint8)(unsafe.Add(a, uint32(lJ)+73)) = uint8(lK)
	ah = 0
d:
	m.G0 = aJ + 16
	c = ah
	goto a
aE:
	m.StepsLeft = b - 1
	lw = Fn2853(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = lw
	goto a
aH:
	m.StepsLeft = b - 1
	lv = Fn2852(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = lv
	goto a
aF:
	dH = 0
	lg = m.G0
	gy = 16
	B = lg - gy
	m.G0 = B
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nD = int64(*(*uint32)(unsafe.Add(a, uint32(l0+lh<<5+628))))
	li = 13
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(li)
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = dI + gy
	lj = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	*(*int32)(unsafe.Add(a, uint32(dI)+16)) = B + 4
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = lj
	m.StepsLeft = b - 1
	gz = Fn2869(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gz == dH {
		bK = dH
		goto h
	}
	m.StepsLeft = b - 1
	dJ = Fn2866(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		bK = dH
		goto h
	}
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(dJ)+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lk = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	if uint32(lk) <= 23 {
		goto bO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	dL = (0-dK)&7 + dK
	dM = dL + 24
	lm = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if base.B2i32(uint32(lm) < uint32(dM))|base.B2i32(uint32(dM) < uint32(dK)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = dM
	if dL != 0 {
		u = dL
		goto E
	}
D:
	m.StepsLeft = b - 1
	ln = Fn2611(m, bI, 24)
	a = m.M
	b = m.StepsLeft
	dN = ln
bP:
	if dN != 0 {
		u = dN
		goto E
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	lp = 1
	*(*uint8)(unsafe.Add(a, uint32(lo)+73)) = uint8(lp)
	bK = 0
h:
	lt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lu
	m.G0 = B + 16
	c = bK
	goto a
aG:
	m.StepsLeft = b - 1
	lf = Fn2850(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = lf
	goto a
aD:
	m.StepsLeft = b - 1
	le = Fn2849(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = le
	goto a
aO:
	bF = 1
	aI = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k1 + bF
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (k2 - bF) & 3
	m.StepsLeft = b - 1
	dB = Fn2838(m, l0, aI, l1, bF, aI, bF)
	a = m.M
	b = m.StepsLeft
	if dB == aI {
		dG = aI
		goto i
	}
	m.StepsLeft = b - 1
	k3 = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if k3 == 0 {
		dG = aI
		goto i
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nB = *(*int64)(unsafe.Add(a, uint32(l0+k4<<5+628)))
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(dB)+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	k5 = *(*int32)(unsafe.Add(a, uint32(bG)+32))
	if uint32(k5) <= 19 {
		goto bQ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if bH == 0 {
		goto F
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dD = (0-dC)&7 + dC
	dE = dD + 20
	k7 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if base.B2i32(uint32(k7) < uint32(dE))|base.B2i32(uint32(dE) < uint32(dC)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dE
	if dD != 0 {
		A = dD
		goto G
	}
F:
	m.StepsLeft = b - 1
	k8 = Fn2611(m, bG, 20)
	a = m.M
	b = m.StepsLeft
	dF = k8
bR:
	if dF != 0 {
		A = dF
		goto G
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	la = 1
	*(*uint8)(unsafe.Add(a, uint32(k9)+73)) = uint8(la)
	gx = 0
bS:
	c = gx
	goto a
f:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if j9 != 0 {
		goto bT
	}
	de = 0
	m.StepsLeft = b - 1
	kb = Fn3351(m, e, d+12, de)
	a = m.M
	b = m.StepsLeft
	if kb == de {
		c = de
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fR = 1
	fS = kc + fR
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fS
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fT = (kd - fR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fT
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	fU = ke
	fV = fT
	fW = base.B2i32(fS == 0)
bU:
	switch fU&255 - 57 {
	case 0:
		goto bV
	default:
	case 6:
		goto bW
	}
H:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	gv = kM
bX:
	if gv&255 == 5 {
		goto bY
	}
	ag = 0
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kO + du
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kP - du) & 3
	m.StepsLeft = b - 1
	dv = Fn2838(m, l0, ag, l1, du, ag, ag)
	a = m.M
	b = m.StepsLeft
	if dv == ag {
		dA = ag
		goto j
	}
	m.StepsLeft = b - 1
	kQ = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if kQ == 0 {
		dA = ag
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nz = *(*int64)(unsafe.Add(a, uint32(l0+kR<<5+628)))
	nA = int64(*(*uint32)(unsafe.Add(a, uint32(dv)+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kS = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	if uint32(kS) <= 19 {
		goto bZ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE == 0 {
		goto I
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dx = (0-dw)&7 + dw
	dy = dx + 20
	kU = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if base.B2i32(uint32(kU) < uint32(dy))|base.B2i32(uint32(dy) < uint32(dw)) != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = dy
	if dx != 0 {
		z = dx
		goto J
	}
I:
	m.StepsLeft = b - 1
	kV = Fn2611(m, bD, 20)
	a = m.M
	b = m.StepsLeft
	dz = kV
b0:
	if dz != 0 {
		z = dz
		goto J
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	kX = 1
	*(*uint8)(unsafe.Add(a, uint32(kW)+73)) = uint8(kX)
	gw = 0
b1:
	c = gw
	goto a
a1:
	if uint32((ac-56)&255) < 16 {
		dd = ac
		goto f
	}
	fO = ac & 255
	if base.B2i32(uint32(fO-73) < 6)|base.B2i32(fO == 17) != 0 {
		dd = ac
		goto f
	}
	af = 0
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jW + c6
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jX - c6) & 3
	m.StepsLeft = b - 1
	c7 = Fn2838(m, l0, af, l1, c6, af, af)
	a = m.M
	b = m.StepsLeft
	if c7 == af {
		dc = af
		goto k
	}
	m.StepsLeft = b - 1
	jY = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		dc = af
		goto k
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nx = *(*int64)(unsafe.Add(a, uint32(l0+jZ<<5+628)))
	ny = int64(*(*uint32)(unsafe.Add(a, uint32(c7)+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	j0 = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	if uint32(j0) <= 19 {
		goto b2
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto K
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c9 = (0-c8)&7 + c8
	da = c9 + 20
	j2 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if base.B2i32(uint32(j2) < uint32(da))|base.B2i32(uint32(da) < uint32(c8)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = da
	if c9 != 0 {
		y = c9
		goto L
	}
K:
	m.StepsLeft = b - 1
	j3 = Fn2611(m, bq, 20)
	a = m.M
	b = m.StepsLeft
	db = j3
b3:
	if db != 0 {
		y = db
		goto L
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(j4)+73)) = uint8(j5)
	fP = 0
b4:
	c = fP
	goto a
aX:
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if eI&16390 != 2 {
		cw = eI
		goto a2
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	m.StepsLeft = b - 1
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+26)))
	if iC == 0 {
		goto b5
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(iD)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = iE | 16384
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	ac = iF
	goto a0
aZ:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if h9 != 0 {
		goto b6
	}
	eD = 0
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	eE = 32772
	m.StepsLeft = b - 1
	ie = Fn3351(m, e, d+14, base.B2i32(id&eE == eE))
	a = m.M
	b = m.StepsLeft
	if ie == eD {
		c = eD
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ig + eF
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ih - eF) & 3
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	eG = ii
b7:
	if eG&255 == 5 {
		goto b8
	}
	ab = 0
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ik + cp
	il = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (il - cp) & 3
	m.StepsLeft = b - 1
	cq = Fn2838(m, l0, ab, l1, cp, ab, ab)
	a = m.M
	b = m.StepsLeft
	if cq == ab {
		cv = ab
		goto l
	}
	m.StepsLeft = b - 1
	im = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if im == 0 {
		cv = ab
		goto l
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nt = *(*int64)(unsafe.Add(a, uint32(l0+in<<5+628)))
	nu = int64(*(*uint32)(unsafe.Add(a, uint32(cq)+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	io = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	if uint32(io) <= 19 {
		goto b9
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cs = (0-cr)&7 + cr
	ct = cs + 20
	iq = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if base.B2i32(uint32(iq) < uint32(ct))|base.B2i32(uint32(ct) < uint32(cr)) != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ct
	if cs != 0 {
		w = cs
		goto N
	}
M:
	m.StepsLeft = b - 1
	ir = Fn2611(m, a0, 20)
	a = m.M
	b = m.StepsLeft
	cu = ir
ca:
	if cu != 0 {
		w = cu
		goto N
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(is)+73)) = uint8(it)
	eH = 0
cb:
	c = eH
	goto a
aB:
	aa = 0
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hW + ci
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hX - ci) & 3
	m.StepsLeft = b - 1
	cj = Fn2838(m, l0, aa, l1, ci, aa, aa)
	a = m.M
	b = m.StepsLeft
	if cj == aa {
		co = aa
		goto m
	}
	m.StepsLeft = b - 1
	hY = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if hY == 0 {
		co = aa
		goto m
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nr = *(*int64)(unsafe.Add(a, uint32(l0+hZ<<5+628)))
	ns = int64(*(*uint32)(unsafe.Add(a, uint32(cj)+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	h0 = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	if uint32(h0) <= 19 {
		goto cc
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ == 0 {
		goto O
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cl = (0-ck)&7 + ck
	cm = cl + 20
	h2 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if base.B2i32(uint32(h2) < uint32(cm))|base.B2i32(uint32(cm) < uint32(ck)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cm
	if cl != 0 {
		v = cl
		goto P
	}
O:
	m.StepsLeft = b - 1
	h3 = Fn2611(m, aY, 20)
	a = m.M
	b = m.StepsLeft
	cn = h3
cd:
	if cn != 0 {
		v = cn
		goto P
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	h5 = 1
	*(*uint8)(unsafe.Add(a, uint32(h4)+73)) = uint8(h5)
	eB = 0
ce:
	c = eB
	goto a
az:
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nq = *(*int64)(unsafe.Add(a, uint32(l0+hM<<5+628)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hN = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	if uint32(hN) <= 15 {
		goto cf
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto Q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cf = (0-ce)&7 + ce
	cg = cf + 16
	hP = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if base.B2i32(uint32(hP) < uint32(cg))|base.B2i32(uint32(cg) < uint32(ce)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cg
	if cf != 0 {
		F = cf
		goto R
	}
Q:
	m.StepsLeft = b - 1
	hQ = Fn2611(m, aW, 16)
	a = m.M
	b = m.StepsLeft
	ch = hQ
cg:
	if ch != 0 {
		F = ch
		goto R
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(hR)+73)) = uint8(hS)
	c = 0
	goto a
aK:
	aV = 0
	m.StepsLeft = b - 1
	ez = Fn2842(m, l0, l1, 1057, aV, aV)
	a = m.M
	b = m.StepsLeft
	if ez == aV {
		c = aV
		goto a
	}
	m.StepsLeft = b - 1
	hL = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if hL != 0 {
		goto ch
	}
	eA = 0
ci:
	c = eA
	goto a
aA:
	m.StepsLeft = b - 1
	hK = Fn2841(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = hK
	goto a
ch:
	eA = ez
	goto ci
R:
	hT = 1001
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(hT)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = nq
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	hV = hU & 248
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(hV)
	c = F
	goto a
cf:
	m.StepsLeft = b - 1
	hO = Fn2612(m, aW, 16)
	a = m.M
	b = m.StepsLeft
	ch = hO
	goto cg
m:
	eB = co
	goto ce
P:
	h6 = 1002
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(h6)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cj
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	h8 = h7 & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(h8)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = nr&-4294967296 | ns
	co = v
	goto m
cc:
	m.StepsLeft = b - 1
	h1 = Fn2612(m, aY, 20)
	a = m.M
	b = m.StepsLeft
	cn = h1
	goto cd
b6:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(ia+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(eC)
	eG = eC
	goto b7
b8:
	m.StepsLeft = b - 1
	ij = Fn2845(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ij
	goto a
l:
	eH = cv
	goto cb
N:
	iu = 1002
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(iu)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	iw = iv & 248
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(iw)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = nt&-4294967296 | nu
	cv = w
	goto l
b9:
	m.StepsLeft = b - 1
	ip = Fn2612(m, a0, 20)
	a = m.M
	b = m.StepsLeft
	cu = ip
	goto ca
b5:
	eJ = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, eJ, 1)
	a = m.M
	b = m.StepsLeft
	c = eJ
	goto a
b:
	ae = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jJ + cZ
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jK - cZ) & 3
	m.StepsLeft = b - 1
	c0 = Fn2838(m, l0, ae, l1, cZ, ae, ae)
	a = m.M
	b = m.StepsLeft
	if c0 == ae {
		c5 = ae
		goto n
	}
	m.StepsLeft = b - 1
	jL = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if jL == 0 {
		c5 = ae
		goto n
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nv = *(*int64)(unsafe.Add(a, uint32(l0+jM<<5+628)))
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(c0)+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jN = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	if uint32(jN) <= 19 {
		goto cj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto S
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	c2 = (0-c1)&7 + c1
	c3 = c2 + 20
	jP = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if base.B2i32(uint32(jP) < uint32(c3))|base.B2i32(uint32(c3) < uint32(c1)) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = c3
	if c2 != 0 {
		x = c2
		goto T
	}
S:
	m.StepsLeft = b - 1
	jQ = Fn2611(m, bo, 20)
	a = m.M
	b = m.StepsLeft
	c4 = jQ
ck:
	if c4 != 0 {
		x = c4
		goto T
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(jR)+73)) = uint8(jS)
	fN = 0
cl:
	c = fN
	goto a
p:
	eW = d + 14
	am = e - 948
	eX = *(*int32)(unsafe.Add(a, uint32(am)+756))
	if eX != 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	iV = Fn3351(m, e, eW, 1)
	a = m.M
	b = m.StepsLeft
	eZ = iV
cn:
	if eZ == 0 {
		goto bg
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iW + e0
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (e1 - e0) & 3
	f = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+532))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(H) < uint32(j) {
		goto co
	}
	m.StepsLeft = b - 1
	Fn10874(m, H, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	Fn10874(m, a2, cy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if uint32(cy) <= uint32(a2) {
		goto cp
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(eR+a2<<2)))
	if uint32(iN) <= uint32(eO) {
		goto cq
	}
	eS = 0
cr:
	eT = eS
	eU = 1
	goto a4
cq:
	iO = *(*int32)(unsafe.Add(a, uint32(eR+eQ<<2)))
	eS = base.B2i32(uint32(eO) < uint32(iO))
	goto cr
a5:
	eV = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, eV, 1)
	a = m.M
	b = m.StepsLeft
	c = eV
	goto a
cm:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(am)+756)) = eX - cz
	iT = *(*int32)(unsafe.Add(a, uint32(am)+752))
	eY = (iT + cz) & 3
	*(*int32)(unsafe.Add(a, uint32(am)+752)) = eY
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(am+eY<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(iU)
	eZ = cz
	goto cn
U:
	e6 = ad + e1<<5
	I = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+532))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(J) < uint32(k) {
		goto cs
	}
	m.StepsLeft = b - 1
	Fn10874(m, J, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10874(m, a6, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	m.StepsLeft = b - 1
	Fn10874(m, a3, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	Fn10874(m, ap, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	Fn10874(m, ao, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(an+H<<2)))
	if uint32(iX) <= uint32(G) {
		goto cx
	}
	a4 = 0
cy:
	e2 = j - 2
	if uint32(e2) <= uint32(a4) {
		goto cz
	}
	a5 = a4
	cA = e2
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	e4 = int32(uint32(cA-a5)>>(uint(e3)%32)) + a5
	a6 = e4 + e3
	if uint32(j) <= uint32(a6) {
		goto ct
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an+a6<<2)))
	i1 = base.B2i32(uint32(G) < uint32(cB))
	if uint32(G) < uint32(cB) {
		goto cB
	}
	cC = cA
cC:
	if uint32(G) < uint32(cB) {
		goto cD
	}
	a7 = a6
cE:
	if uint32(a7) < uint32(cC) {
		a5 = a7
		cA = cC
		goto cA
	}
	cD = a7
cF:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = cD
	cE = cD
V:
	e5 = cE
	goto U
cx:
	ao = H + 1
	if uint32(j) <= uint32(ao) {
		goto cw
	}
	iY = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	if uint32(G) < uint32(iY) {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ao
	ap = H + 2
	if uint32(j) <= uint32(ap) {
		goto cv
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(an+ap<<2)))
	if uint32(G) < uint32(iZ) {
		cE = ao
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ap
	a3 = H + 3
	if uint32(j) <= uint32(a3) {
		goto cu
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(an+a3<<2)))
	if uint32(G) < uint32(i0) {
		cE = ap
		goto V
	}
	a4 = a3
	goto cy
cG:
	e5 = H
	goto U
cz:
	cD = a4
	goto cF
cB:
	cC = e4
	goto cC
cD:
	a7 = a5
	goto cE
W:
	if e5 != fa {
		goto b
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	fb = i7
	goto a6
cH:
	m.StepsLeft = b - 1
	Fn10874(m, bb, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn10874(m, a8, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	m.StepsLeft = b - 1
	Fn10874(m, as, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	m.StepsLeft = b - 1
	Fn10874(m, ar, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(aq+J<<2)))
	if uint32(i2) <= uint32(I) {
		goto cL
	}
	a9 = 0
cM:
	e7 = k - 2
	if uint32(e7) <= uint32(a9) {
		goto cN
	}
	ba = a9
	cF = e7
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 1
	e9 = int32(uint32(cF-ba)>>(uint(e8)%32)) + ba
	bb = e9 + e8
	if uint32(k) <= uint32(bb) {
		goto cH
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aq+bb<<2)))
	i6 = base.B2i32(uint32(I) < uint32(cG))
	if uint32(I) < uint32(cG) {
		goto cP
	}
	cH = cF
cQ:
	if uint32(I) < uint32(cG) {
		goto cR
	}
	bc = bb
cS:
	if uint32(bc) < uint32(cH) {
		ba = bc
		cF = cH
		goto cO
	}
	cI = bc
cT:
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = cI
	cJ = cI
X:
	fa = cJ
	goto W
cL:
	ar = J + 1
	if uint32(k) <= uint32(ar) {
		goto cK
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aq+ar<<2)))
	if uint32(I) < uint32(i3) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = ar
	as = J + 2
	if uint32(k) <= uint32(as) {
		goto cJ
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aq+as<<2)))
	if uint32(I) < uint32(i4) {
		cJ = ar
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = as
	a8 = J + 3
	if uint32(k) <= uint32(a8) {
		goto cI
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aq+a8<<2)))
	if uint32(I) < uint32(i5) {
		cJ = as
		goto X
	}
	a9 = a8
	goto cM
cU:
	fa = J
	goto W
cN:
	cI = a9
	goto cT
cP:
	cH = e9
	goto cQ
cR:
	bc = ba
	goto cS
a7:
	i8 = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+4)))
	if i9&6 != 0 {
		goto a8
	}
	goto b
a9:
	ff = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = fe - ff
	jc = *(*int32)(unsafe.Add(a, uint32(s)+752))
	fg = (jc + ff) & 3
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = fg
	fi = s + fg<<5 + 624
	goto ba
bf:
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jH + fM
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jI - fM) & 3
	goto b
r:
	fu = 0
	fv = d + 14
	at = e - 948
	fw = *(*int32)(unsafe.Add(a, uint32(at)+756))
	if fw != 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	jt = Fn3351(m, e, fv, fu)
	a = m.M
	b = m.StepsLeft
	fy = jt
cW:
	if fy == 0 {
		c = fu
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ju + fz
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fA - fz) & 3
	g = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+532))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(L) < uint32(l) {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn10874(m, L, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn10874(m, bd, cM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if uint32(cM) <= uint32(bd) {
		goto cY
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(fp+bd<<2)))
	if uint32(jl) <= uint32(fm) {
		goto cZ
	}
	fq = 0
c0:
	fr = fq
	fs = 1
	goto bc
cZ:
	jm = *(*int32)(unsafe.Add(a, uint32(fp+fo<<2)))
	fq = base.B2i32(uint32(fm) < uint32(jm))
	goto c0
bd:
	ft = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, ft, 1)
	a = m.M
	b = m.StepsLeft
	c = ft
	goto a
cV:
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(at)+756)) = fw - cN
	jr = *(*int32)(unsafe.Add(a, uint32(at)+752))
	fx = (jr + cN) & 3
	*(*int32)(unsafe.Add(a, uint32(at)+752)) = fx
	js = int32(*(*uint8)(unsafe.Add(a, uint32(at+fx<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(js)
	fy = cN
	goto cW
Y:
	fF = ad + fA<<5
	N = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+532))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) < uint32(n) {
		goto c1
	}
	m.StepsLeft = b - 1
	Fn10874(m, O, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	Fn10874(m, bh, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	m.StepsLeft = b - 1
	Fn10874(m, be, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.StepsLeft = b - 1
	Fn10874(m, aw, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.StepsLeft = b - 1
	Fn10874(m, av, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(au+L<<2)))
	if uint32(jv) <= uint32(K) {
		goto c6
	}
	bf = 0
c7:
	fB = l - 2
	if uint32(fB) <= uint32(bf) {
		goto c8
	}
	bg = bf
	cO = fB
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = 1
	fD = int32(uint32(cO-bg)>>(uint(fC)%32)) + bg
	bh = fD + fC
	if uint32(l) <= uint32(bh) {
		goto c2
	}
	cP = *(*int32)(unsafe.Add(a, uint32(au+bh<<2)))
	jz = base.B2i32(uint32(K) < uint32(cP))
	if uint32(K) < uint32(cP) {
		goto da
	}
	cQ = cO
db:
	if uint32(K) < uint32(cP) {
		goto dc
	}
	bi = bh
dd:
	if uint32(bi) < uint32(cQ) {
		bg = bi
		cO = cQ
		goto c9
	}
	cR = bi
de:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = cR
	cS = cR
Z:
	fE = cS
	goto Y
c6:
	av = L + 1
	if uint32(l) <= uint32(av) {
		goto c5
	}
	jw = *(*int32)(unsafe.Add(a, uint32(au+av<<2)))
	if uint32(K) < uint32(jw) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = av
	aw = L + 2
	if uint32(l) <= uint32(aw) {
		goto c4
	}
	jx = *(*int32)(unsafe.Add(a, uint32(au+aw<<2)))
	if uint32(K) < uint32(jx) {
		cS = av
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = aw
	be = L + 3
	if uint32(l) <= uint32(be) {
		goto c3
	}
	jy = *(*int32)(unsafe.Add(a, uint32(au+be<<2)))
	if uint32(K) < uint32(jy) {
		cS = aw
		goto Z
	}
	bf = be
	goto c7
df:
	fE = L
	goto Y
c8:
	cR = bf
	goto de
da:
	cQ = fD
	goto db
dc:
	bi = bg
	goto dd
aa:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if fJ != fE {
		goto dg
	}
	fK = jF
dh:
	cY = fK
	goto be
di:
	m.StepsLeft = b - 1
	Fn10874(m, bm, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	m.StepsLeft = b - 1
	Fn10874(m, bj, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	m.StepsLeft = b - 1
	Fn10874(m, az, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	m.StepsLeft = b - 1
	Fn10874(m, ay, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(ax+O<<2)))
	if uint32(jA) <= uint32(N) {
		goto dm
	}
	bk = 0
dn:
	fG = n - 2
	if uint32(fG) <= uint32(bk) {
		goto do
	}
	bl = bk
	cT = fG
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = 1
	fI = int32(uint32(cT-bl)>>(uint(fH)%32)) + bl
	bm = fI + fH
	if uint32(n) <= uint32(bm) {
		goto di
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax+bm<<2)))
	jE = base.B2i32(uint32(N) < uint32(cU))
	if uint32(N) < uint32(cU) {
		goto dq
	}
	cV = cT
dr:
	if uint32(N) < uint32(cU) {
		goto ds
	}
	bn = bm
dt:
	if uint32(bn) < uint32(cV) {
		bl = bn
		cT = cV
		goto dp
	}
	cW = bn
du:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = cW
	cX = cW
ab:
	fJ = cX
	goto aa
dm:
	ay = O + 1
	if uint32(n) <= uint32(ay) {
		goto dl
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ax+ay<<2)))
	if uint32(N) < uint32(jB) {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ay
	az = O + 2
	if uint32(n) <= uint32(az) {
		goto dk
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ax+az<<2)))
	if uint32(N) < uint32(jC) {
		cX = ay
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = az
	bj = O + 3
	if uint32(n) <= uint32(bj) {
		goto dj
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ax+bj<<2)))
	if uint32(N) < uint32(jD) {
		cX = az
		goto ab
	}
	bk = bj
	goto dn
dv:
	fJ = O
	goto aa
do:
	cW = bk
	goto du
dq:
	cV = fI
	goto dr
ds:
	bn = bl
	goto dt
dg:
	fK = 1
	goto dh
n:
	fN = c5
	goto cl
T:
	jT = 1002
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(jT)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	jV = jU & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(jV)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = nv&-4294967296 | nw
	c5 = x
	goto n
cj:
	m.StepsLeft = b - 1
	jO = Fn2612(m, bo, 20)
	a = m.M
	b = m.StepsLeft
	c4 = jO
	goto ck
k:
	fP = dc
	goto b4
L:
	j6 = 1002
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(j6)
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	j8 = j7 & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(j8)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = nx&-4294967296 | ny
	dc = y
	goto k
b2:
	m.StepsLeft = b - 1
	j1 = Fn2612(m, bq, 20)
	a = m.M
	b = m.StepsLeft
	db = j1
	goto b3
bT:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(fQ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ka)
	fU = dd
	fV = fQ
	fW = er
	goto bU
bV:
	df = l0 + 624
	fX = df + fV<<5
	if fW != 0 {
		goto ac
	}
	fY = d + 14
	dg = l0 + 88
	fZ = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	f0 = 0
	kh = *(*int32)(unsafe.Add(a, uint32(dg)+528))
	bs = kg - kh
	f1 = bs + 1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if uint32(f1) < uint32(dh) {
		goto dw
	}
	f4 = f0
	f5 = f0
dx:
	*(*uint8)(unsafe.Add(a, uint32(fY)+1)) = uint8(f5)
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(f4)
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if kk == 0 {
		goto dy
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if kl == 0 {
		goto ac
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(df+(km+1)&3<<5))))
	gn = kn
dz:
	if gn&255 != 29 {
		goto H
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kE = *(*int32)(unsafe.Add(a, uint32(l0+kD<<5+628)))
	kF = m.G0
	dt = kF - 16
	m.G0 = dt
	t = e - 948
	gp = *(*int32)(unsafe.Add(a, uint32(t)+756))
	if gp != 0 {
		goto dA
	}
	gs = dt + 15
	m.StepsLeft = b - 1
	kH = Fn3351(m, e, gs, 0)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto ad
	}
	gt = gs
dB:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	if kI == 29 {
		goto ad
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(t)+756))
	gu = 1
	*(*int32)(unsafe.Add(a, uint32(t)+756)) = kJ + gu
	kK = *(*int32)(unsafe.Add(a, uint32(t)+752))
	*(*int32)(unsafe.Add(a, uint32(t)+752)) = (kK - gu) & 3
ad:
	m.G0 = dt + 16
	m.StepsLeft = b - 1
	kL = Fn2848(m, l0, kE, l1, 0, 1)
	a = m.M
	b = m.StepsLeft
	c = kL
	goto a
bW:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch aA - 11 {
	case 0, 2:
		goto ae
	default:
	}
	if base.B2i32(uint32((aA-56)&255) < 16)|base.B2i32(uint32(aA-73) < 6) != 0 {
		goto ae
	}
	if aA != 17 {
		gv = aA
		goto bX
	}
ae:
	m.StepsLeft = b - 1
	kf = Fn2847(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	c = kf
	goto a
ac:
	f7 = 0
	f8 = d + 14
	aB = e - 948
	f9 = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	if f9 != 0 {
		goto dC
	}
	m.StepsLeft = b - 1
	kq = Fn3351(m, e, f8, f7)
	a = m.M
	b = m.StepsLeft
	gb = kq
dD:
	if gb == 0 {
		c = f7
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kr + gc
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gd - gc) & 3
	h = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+532))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(Q) < uint32(o) {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn10874(m, Q, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = b - 1
	Fn10874(m, bs, dh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	if uint32(dh) <= uint32(bs) {
		goto dF
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(f2+bs<<2)))
	if uint32(ki) <= uint32(fZ) {
		goto dG
	}
	f3 = 0
dH:
	f4 = f3
	f5 = 1
	goto dx
dG:
	kj = *(*int32)(unsafe.Add(a, uint32(f2+f1<<2)))
	f3 = base.B2i32(uint32(fZ) < uint32(kj))
	goto dH
dy:
	f6 = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, f6, 1)
	a = m.M
	b = m.StepsLeft
	c = f6
	goto a
dC:
	di = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+756)) = f9 - di
	ko = *(*int32)(unsafe.Add(a, uint32(aB)+752))
	ga = (ko + di) & 3
	*(*int32)(unsafe.Add(a, uint32(aB)+752)) = ga
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ga<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(kp)
	gb = di
	goto dD
af:
	gi = df + gd<<5
	R = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+532))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(S) < uint32(p) {
		goto dI
	}
	m.StepsLeft = b - 1
	Fn10874(m, S, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	m.StepsLeft = b - 1
	Fn10874(m, bw, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.StepsLeft = b - 1
	Fn10874(m, bt, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	Fn10874(m, aE, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	m.StepsLeft = b - 1
	Fn10874(m, aD, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(aC+Q<<2)))
	if uint32(ks) <= uint32(P) {
		goto dN
	}
	bu = 0
dO:
	ge = o - 2
	if uint32(ge) <= uint32(bu) {
		goto dP
	}
	bv = bu
	dj = ge
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = 1
	gg = int32(uint32(dj-bv)>>(uint(gf)%32)) + bv
	bw = gg + gf
	if uint32(o) <= uint32(bw) {
		goto dJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aC+bw<<2)))
	kw = base.B2i32(uint32(P) < uint32(dk))
	if uint32(P) < uint32(dk) {
		goto dR
	}
	dl = dj
dS:
	if uint32(P) < uint32(dk) {
		goto dT
	}
	bx = bw
dU:
	if uint32(bx) < uint32(dl) {
		bv = bx
		dj = dl
		goto dQ
	}
	dm = bx
dV:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = dm
	dn = dm
ag:
	gh = dn
	goto af
dN:
	aD = Q + 1
	if uint32(o) <= uint32(aD) {
		goto dM
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aC+aD<<2)))
	if uint32(P) < uint32(kt) {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aD
	aE = Q + 2
	if uint32(o) <= uint32(aE) {
		goto dL
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aC+aE<<2)))
	if uint32(P) < uint32(ku) {
		dn = aD
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aE
	bt = Q + 3
	if uint32(o) <= uint32(bt) {
		goto dK
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aC+bt<<2)))
	if uint32(P) < uint32(kv) {
		dn = aE
		goto ag
	}
	bu = bt
	goto dO
dW:
	gh = Q
	goto af
dP:
	dm = bu
	goto dV
dR:
	dl = gg
	goto dS
dT:
	bx = bv
	goto dU
ah:
	if gh != gm {
		goto H
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	gn = kC
	goto dz
dX:
	m.StepsLeft = b - 1
	Fn10874(m, bB, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	m.StepsLeft = b - 1
	Fn10874(m, by, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	m.StepsLeft = b - 1
	Fn10874(m, aH, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	m.StepsLeft = b - 1
	Fn10874(m, aG, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(aF+S<<2)))
	if uint32(kx) <= uint32(R) {
		goto d1
	}
	bz = 0
d2:
	gj = p - 2
	if uint32(gj) <= uint32(bz) {
		goto d3
	}
	bA = bz
	do = gj
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = 1
	gl = int32(uint32(do-bA)>>(uint(gk)%32)) + bA
	bB = gl + gk
	if uint32(p) <= uint32(bB) {
		goto dX
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aF+bB<<2)))
	kB = base.B2i32(uint32(R) < uint32(dp))
	if uint32(R) < uint32(dp) {
		goto d5
	}
	dq = do
d6:
	if uint32(R) < uint32(dp) {
		goto d7
	}
	bC = bB
d8:
	if uint32(bC) < uint32(dq) {
		bA = bC
		do = dq
		goto d4
	}
	dr = bC
d9:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = dr
	ds = dr
ai:
	gm = ds
	goto ah
d1:
	aG = S + 1
	if uint32(p) <= uint32(aG) {
		goto d0
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aF+aG<<2)))
	if uint32(R) < uint32(ky) {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aG
	aH = S + 2
	if uint32(p) <= uint32(aH) {
		goto dZ
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aF+aH<<2)))
	if uint32(R) < uint32(kz) {
		ds = aG
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aH
	by = S + 3
	if uint32(p) <= uint32(by) {
		goto dY
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aF+by<<2)))
	if uint32(R) < uint32(kA) {
		ds = aH
		goto ai
	}
	bz = by
	goto d2
ea:
	gm = S
	goto ah
d3:
	dr = bz
	goto d9
d5:
	dq = gl
	goto d6
d7:
	bC = bA
	goto d8
dA:
	gq = 1
	*(*int32)(unsafe.Add(a, uint32(t)+756)) = gp - gq
	kG = *(*int32)(unsafe.Add(a, uint32(t)+752))
	gr = (kG + gq) & 3
	*(*int32)(unsafe.Add(a, uint32(t)+752)) = gr
	gt = t + gr<<5 + 624
	goto dB
bY:
	m.StepsLeft = b - 1
	kN = Fn2845(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = kN
	goto a
j:
	gw = dA
	goto b1
J:
	kY = 1002
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(kY)
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	k0 = kZ & 248
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(k0)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = nz&-4294967296 | nA
	dA = z
	goto j
bZ:
	m.StepsLeft = b - 1
	kT = Fn2612(m, bD, 20)
	a = m.M
	b = m.StepsLeft
	dz = kT
	goto b0
i:
	gx = dG
	goto bS
G:
	lb = 1002
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(lb)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ld = lc & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(ld)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = nB&-4294967296 | nC
	dG = A
	goto i
bQ:
	m.StepsLeft = b - 1
	k6 = Fn2612(m, bG, 20)
	a = m.M
	b = m.StepsLeft
	dF = k6
	goto bR
E:
	lq = 1052
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(lq)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dJ
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = gz
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ls = lr & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(ls)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = nE<<32 | nD
	bK = u
	goto h
bO:
	m.StepsLeft = b - 1
	ll = Fn2612(m, bI, 24)
	a = m.M
	b = m.StepsLeft
	dN = ll
	goto bP
e:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(hz), 156, 0)
	a = m.M
	b = m.StepsLeft
	ah = T
	goto d
A:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, 0)
	a = m.M
	b = m.StepsLeft
	ah = T
	goto d
bF:
	if bL == 0 {
		goto e
	}
	dP = bL
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+8)))
	if int32(1)<<(uint(gB)%32)&212480 != 0 {
		goto ec
	}
	gC = 0
ed:
	if gC != 0 {
		goto bL
	}
	gD = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if gD != 0 {
		dP = gD
		goto eb
	}
	goto e
ec:
	gC = base.B2i32(uint32(gB) <= 17)
	goto ed
bG:
	gG = base.B2i32(uint32(gF) <= 17)
	goto bH
bI:
	gH = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if gH != 0 {
		aK = gH
		goto z
	}
	if gE != 0 {
		goto A
	}
	goto e
bK:
	aK = aL
	gE = 1
	goto z
C:
	lL = 1056
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(lL)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dO
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	lN = lM & 248
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(lN)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = nF&-4294967296 | hz&4294967295
	ah = C
	goto d
bM:
	m.StepsLeft = b - 1
	lG = Fn2612(m, bM, 20)
	a = m.M
	b = m.StepsLeft
	dT = lG
	goto bN
aj:
	m.StepsLeft = b - 1
	lU = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if lU == 0 {
		aj = ai
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nG = *(*int64)(unsafe.Add(a, uint32(gJ+lV<<5)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	lW = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	if uint32(lW) <= 19 {
		goto ee
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto ak
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	dX = (0-dW)&7 + dW
	dY = dX + 20
	lY = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if base.B2i32(uint32(lY) < uint32(dY))|base.B2i32(uint32(dY) < uint32(dW)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = dY
	if dX != 0 {
		D = dX
		goto al
	}
ak:
	m.StepsLeft = b - 1
	lZ = Fn2611(m, bQ, 20)
	a = m.M
	b = m.StepsLeft
	dZ = lZ
ef:
	if dZ != 0 {
		D = dZ
		goto al
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	l3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+73)) = uint8(l3)
	aj = 0
	goto c
bC:
	if bO != 0 {
		goto eg
	}
eh:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 238, 0)
	a = m.M
	b = m.StepsLeft
	aj = ai
	goto c
eg:
	bP = bO
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+8)))
	if lS == 0 {
		goto ej
	}
ek:
	gK = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if gK != 0 {
		bP = gK
		goto ei
	}
	goto eh
ej:
	lT = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if lT == dU {
		goto aj
	}
	goto ek
bD:
	dV = bO
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+8)))
	if int32(1)<<(uint(gL)%32)&212488 != 0 {
		goto em
	}
	gM = 0
en:
	if gM != 0 {
		goto aj
	}
	gN = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if gN != 0 {
		dV = gN
		goto el
	}
	goto bE
em:
	gM = base.B2i32(uint32(gL) <= 17)
	goto en
al:
	l4 = 1055
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(l4)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dU
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	l6 = l5 & 248
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(l6)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = nG&-4294967296 | hA&4294967295
	aj = D
	goto c
ee:
	m.StepsLeft = b - 1
	lX = Fn2612(m, bQ, 20)
	a = m.M
	b = m.StepsLeft
	dZ = lX
	goto ef
eo:
	m.StepsLeft = b - 1
	ma = Fn2856(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = ma
	goto a
bA:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+88)))
	if l9&128 != 0 {
		goto eo
	}
	goto bB
bx:
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	nI = *(*int64)(unsafe.Add(a, uint32(gP+mg<<5)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	mh = *(*int32)(unsafe.Add(a, uint32(bS)+32))
	if uint32(mh) <= 15 {
		goto ep
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto am
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	d1 = (0-d0)&7 + d0
	d2 = d1 + 16
	mj = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if base.B2i32(uint32(mj) < uint32(d2))|base.B2i32(uint32(d2) < uint32(d0)) != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = d2
	if d1 != 0 {
		U = d1
		goto an
	}
am:
	m.StepsLeft = b - 1
	mk = Fn2611(m, bS, 16)
	a = m.M
	b = m.StepsLeft
	d3 = mk
eq:
	if d3 != 0 {
		U = d3
		goto an
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	mm = 1
	*(*uint8)(unsafe.Add(a, uint32(ml)+73)) = uint8(mm)
	gR = 0
	goto bz
an:
	mn = 1072
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(mn)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	mp = mo & 248
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(mp)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = nI&-4294967296 | nH
	gQ = U
	goto by
ep:
	m.StepsLeft = b - 1
	mi = Fn2612(m, bS, 16)
	a = m.M
	b = m.StepsLeft
	d3 = mi
	goto eq
bu:
	gU = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 280, gU, 1)
	a = m.M
	b = m.StepsLeft
	c = gU
	goto a
bv:
	gW = gV
	goto bw
u:
	g7 = 0
	g8 = d + 14
	aN = e - 948
	g9 = *(*int32)(unsafe.Add(a, uint32(aN)+756))
	if g9 != 0 {
		goto er
	}
	m.StepsLeft = b - 1
	mL = Fn3351(m, e, g8, g7)
	a = m.M
	b = m.StepsLeft
	hb = mL
es:
	if hb == 0 {
		c = g7
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = mM + hc
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hd - hc) & 3
	i = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+532))
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(W) < uint32(q) {
		goto et
	}
	m.StepsLeft = b - 1
	Fn10874(m, W, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	m.StepsLeft = b - 1
	Fn10874(m, bV, d6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if uint32(d6) <= uint32(bV) {
		goto eu
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(g2+bV<<2)))
	if uint32(mD) <= uint32(gZ) {
		goto ev
	}
	g3 = 0
ew:
	g4 = g3
	g5 = 1
	goto bi
ev:
	mE = *(*int32)(unsafe.Add(a, uint32(g2+g1<<2)))
	g3 = base.B2i32(uint32(gZ) < uint32(mE))
	goto ew
bj:
	g6 = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, g6, 1)
	a = m.M
	b = m.StepsLeft
	c = g6
	goto a
er:
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(aN)+756)) = g9 - d7
	mJ = *(*int32)(unsafe.Add(a, uint32(aN)+752))
	ha = (mJ + d7) & 3
	*(*int32)(unsafe.Add(a, uint32(aN)+752)) = ha
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(aN+ha<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(mK)
	hb = d7
	goto es
ao:
	hi = d4 + hd<<5
	X = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+532))
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(Y) < uint32(r) {
		goto ex
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	m.StepsLeft = b - 1
	Fn10874(m, bW, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	m.StepsLeft = b - 1
	Fn10874(m, aP, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
et:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(aO+W<<2)))
	if uint32(mN) <= uint32(V) {
		goto eC
	}
	bX = 0
eD:
	he = q - 2
	if uint32(he) <= uint32(bX) {
		goto eE
	}
	bY = bX
	d8 = he
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = 1
	hg = int32(uint32(d8-bY)>>(uint(hf)%32)) + bY
	bZ = hg + hf
	if uint32(q) <= uint32(bZ) {
		goto ey
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aO+bZ<<2)))
	mR = base.B2i32(uint32(V) < uint32(d9))
	if uint32(V) < uint32(d9) {
		goto eG
	}
	ea = d8
eH:
	if uint32(V) < uint32(d9) {
		goto eI
	}
	b0 = bZ
eJ:
	if uint32(b0) < uint32(ea) {
		bY = b0
		d8 = ea
		goto eF
	}
	eb = b0
eK:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = eb
	ec = eb
ap:
	hh = ec
	goto ao
eC:
	aP = W + 1
	if uint32(q) <= uint32(aP) {
		goto eB
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aO+aP<<2)))
	if uint32(V) < uint32(mO) {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aP
	aQ = W + 2
	if uint32(q) <= uint32(aQ) {
		goto eA
	}
	mP = *(*int32)(unsafe.Add(a, uint32(aO+aQ<<2)))
	if uint32(V) < uint32(mP) {
		ec = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aQ
	bW = W + 3
	if uint32(q) <= uint32(bW) {
		goto ez
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(aO+bW<<2)))
	if uint32(V) < uint32(mQ) {
		ec = aQ
		goto ap
	}
	bX = bW
	goto eD
eL:
	hh = W
	goto ao
eE:
	eb = bX
	goto eK
eG:
	ea = hg
	goto eH
eI:
	b0 = bY
	goto eJ
aq:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if hm != hh {
		goto eM
	}
	hn = mX
eN:
	b6 = hn
	goto bk
eO:
	m.StepsLeft = b - 1
	Fn10874(m, b4, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	m.StepsLeft = b - 1
	Fn10874(m, b1, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	m.StepsLeft = b - 1
	Fn10874(m, aT, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	m.StepsLeft = b - 1
	Fn10874(m, aS, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(aR+Y<<2)))
	if uint32(mS) <= uint32(X) {
		goto eS
	}
	b2 = 0
eT:
	hj = r - 2
	if uint32(hj) <= uint32(b2) {
		goto eU
	}
	b3 = b2
	ed = hj
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = 1
	hl = int32(uint32(ed-b3)>>(uint(hk)%32)) + b3
	b4 = hl + hk
	if uint32(r) <= uint32(b4) {
		goto eO
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aR+b4<<2)))
	mW = base.B2i32(uint32(X) < uint32(ee))
	if uint32(X) < uint32(ee) {
		goto eW
	}
	ef = ed
eX:
	if uint32(X) < uint32(ee) {
		goto eY
	}
	b5 = b4
eZ:
	if uint32(b5) < uint32(ef) {
		b3 = b5
		ed = ef
		goto eV
	}
	eg = b5
e0:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = eg
	eh = eg
ar:
	hm = eh
	goto aq
eS:
	aS = Y + 1
	if uint32(r) <= uint32(aS) {
		goto eR
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aR+aS<<2)))
	if uint32(X) < uint32(mT) {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aS
	aT = Y + 2
	if uint32(r) <= uint32(aT) {
		goto eQ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(aR+aT<<2)))
	if uint32(X) < uint32(mU) {
		eh = aS
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = aT
	b1 = Y + 3
	if uint32(r) <= uint32(b1) {
		goto eP
	}
	mV = *(*int32)(unsafe.Add(a, uint32(aR+b1<<2)))
	if uint32(X) < uint32(mV) {
		eh = aT
		goto ar
	}
	b2 = b1
	goto eT
e1:
	hm = Y
	goto aq
eU:
	eg = b2
	goto e0
eW:
	ef = hl
	goto eX
eY:
	b5 = b3
	goto eZ
eM:
	hn = 1
	goto eN
bl:
	mY = *(*int32)(unsafe.Add(a, uint32(hp)+8))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY)+4)))
	if mZ&6 == 0 {
		goto w
	}
	goto t
bm:
	m2 = *(*int32)(unsafe.Add(a, uint32(Z)+752))
	ht = 1
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+(m2+ht)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(m3)
	hv = ht
	goto bp
bn:
	m5 = *(*int32)(unsafe.Add(a, uint32(Z)+756))
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(Z)+756)) = m5 + ei
	m6 = *(*int32)(unsafe.Add(a, uint32(Z)+752))
	*(*int32)(unsafe.Add(a, uint32(Z)+752)) = (m6 - ei) & 3
	hu = ei
	goto bo
bq:
	m.StepsLeft = b - 1
	m8 = Fn2845(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = m8
	goto a
g:
	hw = ep
	goto bt
y:
	nj = 1002
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(nj)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	nl = nk & 248
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(nl)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = nJ&-4294967296 | nK
	ep = E
	goto g
br:
	m.StepsLeft = b - 1
	ne = Fn2612(m, b7, 20)
	a = m.M
	b = m.StepsLeft
	eo = ne
	goto bs
av:
	np = *(*int32)(unsafe.Add(a, uint32(eq)+104))
	*(*int32)(unsafe.Add(a, uint32(eq)+104)) = np - 1
	goto aw
}
func Fn2903(m *base.Module, l0 int32, l1 int32) int32 {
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
	hU = Fn3359(m, e, d+19, 1)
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
	iV = Fn3359(m, e, ee, 1)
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
	jo = Fn2914(m, l0, l1, 7)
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
	mW = Fn2914(m, l0, l1, 6)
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
	mP = Fn3359(m, l0+936, aN+15, hG)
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
	mE = Fn3359(m, e, hz, hy)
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
	hD = Fn2906(m, l0, aM, l1, dj, aM)
	a = m.M
	b = m.StepsLeft
	if hD == aM {
		dk = aM
		goto v
	}
	m.StepsLeft = b - 1
	mL = Fn2910(m, l0)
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
	g2 = Fn2909(m, l0, l1, 1058, bD, bD)
	a = m.M
	b = m.StepsLeft
	if g2 == bD {
		c = bD
		goto a
	}
	m.StepsLeft = b - 1
	l8 = Fn2910(m, l0)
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
	l3 = Fn2928(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	c = l3
	goto a
aj:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lZ = *(*int32)(unsafe.Add(a, uint32(l0+lY<<5+628)))
	m.StepsLeft = b - 1
	l2 = Fn2915(m, l0, lZ, l1, 0)
	a = m.M
	b = m.StepsLeft
	c = l2
	goto a
aA:
	m.StepsLeft = b - 1
	lX = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	c = lX
	goto a
aw:
	m.StepsLeft = b - 1
	lW = Fn2927(m, l0, l1)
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
	lM = Fn3359(m, gN, bz+15, 1)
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
	lU = Fn2906(m, l0, bC, l1, 1, bC)
	a = m.M
	b = m.StepsLeft
	if lU == bC {
		W = bC
		goto d
	}
	m.StepsLeft = b - 1
	lV = Fn2910(m, l0)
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
	ls = Fn3359(m, gA, f+14, 2)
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
	kX = Fn2933(m, l0, l1, aE+12)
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
	kP = Fn2933(m, l0, l1, aB+12)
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
	kT = Fn2910(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = kT
j:
	m.G0 = aB + 16
	c = bq
	goto a
al:
	m.StepsLeft = b - 1
	kL = Fn2921(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = kL
	goto a
ao:
	m.StepsLeft = b - 1
	kK = Fn2920(m, l0, l1)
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
	kC = Fn3359(m, fM, w+14, 2)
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
	km = Fn2919(m, l0, l1)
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
	ko = Fn3359(m, fz, j+14, 2)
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
	kq = Fn2918(m, l0, l1)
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
	ks = Fn3359(m, fz, fI, 1)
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
	ki = Fn2916(m, l0, l1)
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
	fw = Fn2906(m, l0, az, l1, cN, az)
	a = m.M
	b = m.StepsLeft
	if fw == az {
		c = az
		goto a
	}
	m.StepsLeft = b - 1
	kh = Fn2910(m, l0)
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
	jz = Fn3359(m, e, d+18, cv)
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
	fu = Fn2906(m, l0, ay, l1, cL, ay)
	a = m.M
	b = m.StepsLeft
	if fu == ay {
		cM = ay
		goto A
	}
	m.StepsLeft = b - 1
	ke = Fn2910(m, l0)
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
	eM = Fn2906(m, l0, ap, l1, ct, ap)
	a = m.M
	b = m.StepsLeft
	if eM == ap {
		cu = ap
		goto B
	}
	m.StepsLeft = b - 1
	jw = Fn2910(m, l0)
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
	h6 = Fn3359(m, e, d+20, base.B2i32(h5&dA == dA))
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
	dD = Fn2906(m, l0, Z, l1, bW, Z)
	a = m.M
	b = m.StepsLeft
	if dD == Z {
		bX = Z
		goto C
	}
	m.StepsLeft = b - 1
	id = Fn2910(m, l0)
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
	dw = Fn2906(m, l0, Y, l1, bV, Y)
	a = m.M
	b = m.StepsLeft
	if dw == Y {
		c = Y
		goto a
	}
	m.StepsLeft = b - 1
	h0 = Fn2910(m, l0)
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
	du = Fn2909(m, l0, l1, 1057, aR, aR)
	a = m.M
	b = m.StepsLeft
	if du == aR {
		c = aR
		goto a
	}
	m.StepsLeft = b - 1
	hX = Fn2910(m, l0)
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
	hW = Fn2908(m, l0, l1)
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
	ia = Fn2911(m, l0, l1)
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
	eK = Fn2906(m, l0, ao, l1, cr, ao)
	a = m.M
	b = m.StepsLeft
	if eK == ao {
		cs = ao
		goto D
	}
	m.StepsLeft = b - 1
	jt = Fn2910(m, l0)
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
	iD = Fn3359(m, e, dT, 1)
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
	jb = Fn3359(m, e, es, er)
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
	j5 = Fn3359(m, e, fq, 0)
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
	j9 = Fn2915(m, l0, j2, l1, 1)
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
	jD = Fn2914(m, l0, l1, 4)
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
	jO = Fn3359(m, e, e7, e6)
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
	kb = Fn2911(m, l0, l1)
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
	fS = Fn2906(m, l0, V, l1, 1, V)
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
	kF = Fn3359(m, fM, w+15, 2)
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
	kH = Fn2919(m, l0, l1)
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
	k1 = Fn2910(m, l0)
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
	lc = Fn3359(m, gk, bu+15, 1)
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
	lk = Fn2906(m, l0, bx, l1, 1, bx)
	a = m.M
	b = m.StepsLeft
	if lk == bx {
		by = bx
		goto k
	}
U:
	m.StepsLeft = b - 1
	ll = Fn2910(m, l0)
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
	lu = Fn2906(m, l0, J, l1, 1, J)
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
	lw = Fn3359(m, gA, f+15, 2)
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
	lA = Fn2919(m, l0, l1)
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
	ml = Fn3359(m, e, hf, he)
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
	mI = Fn2911(m, l0, l1)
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
	hJ = Fn2906(m, l0, aO, l1, dl, aO)
	a = m.M
	b = m.StepsLeft
	if hJ == aO {
		aP = aO
		goto f
	}
	m.StepsLeft = b - 1
	mV = Fn2910(m, l0)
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
func Fn3702(m *base.Module, l0 int32) {
	var c uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b7, d, b8, b9, ca, cb, cc, cd, C, ce, aH, cf, cg, u, T, ch int32
	var U, V, ci, aI, aJ, cj, aK, aL, aM, ck, W, l, cl, aN, aO, aP int32
	var aQ, aR, cm, cn, D, X, co, cp, cq, e, cr, cs, ct, cu, cv, cw int32
	var E, cx, aS, cy, cz, v, Y, cA, Z, aa, cB, aT, aU, cC, aV, aW int32
	var aX, cD, ab, n, cE, aY, aZ, a0, a1, a2, cF, cG, F, ac, cH, cI int32
	var cJ, f, cK, cL, cM, cN, cO, cP, G, cQ, a3, cR, cS, w, ad, cT int32
	var ae, af, cU, a4, a5, cV, a6, a7, a8, cW, ag, o, cX, a9, ba, bb int32
	var bc, bd, cY, cZ, H, ah, c0, c1, c2, g, c3, c4, c5, c6, c7, c8 int32
	var I, c9, be, da, db, x, ai, dc, aj, ak, dd, bf, bg, de, bh, bi int32
	var bj, df, al, p, dg, bk, bl, bm, bn, bo, dh, di, J, am, dj, dk int32
	var dl, h, dm, dn, do, dp, dq, dr, K, ds, bp, dt, du, y, an, dv int32
	var ao, ap, dw, bq, br, dx, bs, bt, bu, dy, aq, q, dz, bv, bw, bx int32
	var by, bz, dA, dB, L, ar, dC, dD, dE, i, dF, dG, dH, dI, dJ, dK int32
	var N, dL, bA, dM, dN, z, as, dO, at, au, dP, bB, bC, dQ, bD, bE int32
	var bF, dR, av, r, dS, bG, bH, bI, bJ, bK, dT, dU, O, aw, dV, dW int32
	var dX, j, dY, dZ, d0, d1, d2, d3, P, d4, bL, d5, d6, A, ax, d7 int32
	var ay, az, d8, bM, bN, d9, bO, bP, bQ, ea, aA, s, eb, bR, bS, bT int32
	var bU, bV, ec, ed, Q, aB, ee, ef, eg, k, eh, ei, ej, ek, el, em int32
	var R, en, bW, eo, ep, B, aC, eq, aD, aE, er, bX, bY, es, bZ, b0 int32
	var b1, et, aF, t, eu, b2, b3, b4, b5, b6, ev, ew, S, aG, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cd, cj, cw, cC, cP, cV, c8, de, dr, dx, dK, dQ, d3, d9, em, es
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2560)))
	if b7 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2304)) = 25401252
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2368))
	b8 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(b8)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if 5 <= uint32(b9) {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+52))
	m.StepsLeft = b - 1
	cd = m.T0[cc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(C)
	ce = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(ce)
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25400680
	aH = l0 + 2432
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cf == C {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if cg == 0 {
		goto c
	}
	u = l0 + 2444
z:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	ch = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(T), base.Ui32(T|-2147483648)))
	if T != ch {
		goto z
	}
	U = l0 + 2440
A:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	ci = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(V), base.Ui32(V+1)))
	if V != ci {
		goto A
	}
	aI = 2147483647
	aJ = 0
	cj = base.AtomicNotify(m, U, aJ, aI)
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if aK&aI == aJ {
		goto c
	}
	aL = aK
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, u, 0, aL)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if aM&2147483647 != 0 {
		aL = aM
		goto B
	}
c:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2416)))
	if 3 <= uint32(ck) {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2376)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2372))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+69)))
	if W == cl {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+69)) = uint8(W)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+68)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if aO|aP != 0 {
		goto C
	}
	if W != 2 {
		goto d
	}
	aQ = 0
	if aN&1 == aQ {
		goto d
	}
	aR = aQ
D:
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aP
	ez = *(*int64)(unsafe.Add(a, uint32(l)+36))
	eA = *(*int64)(unsafe.Add(a, uint32(l)+52))
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = eA
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = ez
	cm = aR & 1
	*(*uint8)(unsafe.Add(a, uint32(l)+68)) = uint8(cm)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+2304)) = 25400100
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2316)))
	if cn != 0 {
		goto b
	}
	D = l0 + 2308
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if X == D {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	*(*int32)(unsafe.Add(a, uint32(co))) = X
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+2312)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+2308)) = D
b:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2240)))
	if cq == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1984)) = 25401252
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2048))
	cr = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if 5 <= uint32(cs) {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+52))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ct
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(E)
	cx = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+25)) = uint16(cx)
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25400680
	aS = l0 + 2112
	cy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cy == E {
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if cz == 0 {
		goto f
	}
	v = l0 + 2124
E:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	cA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(v))), base.Ui32(Y), base.Ui32(Y|-2147483648)))
	if Y != cA {
		goto E
	}
	Z = l0 + 2120
F:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	cB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Z))), base.Ui32(aa), base.Ui32(aa+1)))
	if aa != cB {
		goto F
	}
	aT = 2147483647
	aU = 0
	cC = base.AtomicNotify(m, Z, aU, aT)
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if aV&aT == aU {
		goto f
	}
	aW = aV
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, v, 0, aW)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if aX&2147483647 != 0 {
		aW = aX
		goto G
	}
f:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2096)))
	if 2 < uint32(cD) {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2056)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+69)))
	if ab == cE {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+69)) = uint8(ab)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+68)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	if aZ|a0 != 0 {
		goto H
	}
	if ab != 2 {
		goto g
	}
	a1 = 0
	if aY&1 == a1 {
		goto g
	}
	a2 = a1
I:
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = aZ
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = a0
	eB = *(*int64)(unsafe.Add(a, uint32(n)+36))
	eC = *(*int64)(unsafe.Add(a, uint32(n)+52))
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = eC
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = eB
	cF = a2 & 1
	*(*uint8)(unsafe.Add(a, uint32(n)+68)) = uint8(cF)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+1984)) = 25400100
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1996)))
	if cG != 0 {
		goto e
	}
	F = l0 + 1988
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac == F {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ac
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0)+1992)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+1988)) = F
e:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1920)))
	if cJ == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1664)) = 25401252
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1728))
	cK = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if 5 <= uint32(cL) {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+52))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cM
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(G)
	cQ = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+25)) = uint16(cQ)
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25400680
	a3 = l0 + 1792
	cR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cR == G {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if cS == 0 {
		goto i
	}
	w = l0 + 1804
J:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	cT = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(ad), base.Ui32(ad|-2147483648)))
	if ad != cT {
		goto J
	}
	ae = l0 + 1800
K:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	cU = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(af), base.Ui32(af+1)))
	if af != cU {
		goto K
	}
	a4 = 2147483647
	a5 = 0
	cV = base.AtomicNotify(m, ae, a5, a4)
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a6&a4 == a5 {
		goto i
	}
	a7 = a6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, w, 0, a7)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a8&2147483647 != 0 {
		a7 = a8
		goto L
	}
i:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1776)))
	if 2 < uint32(cW) {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1736)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1732))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+69)))
	if ag == cX {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+69)) = uint8(ag)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+68)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if ba|bb != 0 {
		goto M
	}
	if ag != 2 {
		goto j
	}
	bc = 0
	if a9&1 == bc {
		goto j
	}
	bd = bc
N:
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = ba
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = bb
	eD = *(*int64)(unsafe.Add(a, uint32(o)+36))
	eE = *(*int64)(unsafe.Add(a, uint32(o)+52))
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = eE
	*(*int64)(unsafe.Add(a, uint32(o)+52)) = eD
	cY = bd & 1
	*(*uint8)(unsafe.Add(a, uint32(o)+68)) = uint8(cY)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+1664)) = 25400100
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1676)))
	if cZ != 0 {
		goto h
	}
	H = l0 + 1668
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah == H {
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+1672))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ah
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+1672))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0)+1672)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+1668)) = H
h:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1600)))
	if c2 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1344)) = 25401252
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	c3 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if 5 <= uint32(c4) {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+52))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c5
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(I)
	c9 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+25)) = uint16(c9)
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25400680
	be = l0 + 1472
	da = *(*int32)(unsafe.Add(a, uint32(be)))
	if da == I {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if db == 0 {
		goto l
	}
	x = l0 + 1484
O:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	dc = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(x))), base.Ui32(ai), base.Ui32(ai|-2147483648)))
	if ai != dc {
		goto O
	}
	aj = l0 + 1480
P:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	dd = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aj))), base.Ui32(ak), base.Ui32(ak+1)))
	if ak != dd {
		goto P
	}
	bf = 2147483647
	bg = 0
	de = base.AtomicNotify(m, aj, bg, bf)
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if bh&bf == bg {
		goto l
	}
	bi = bh
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, x, 0, bi)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if bj&2147483647 != 0 {
		bi = bj
		goto Q
	}
l:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1456)))
	if 2 < uint32(df) {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1416)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1412))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+69)))
	if al == dg {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(p)+69)) = uint8(al)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+68)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if bl|bm != 0 {
		goto R
	}
	if al != 2 {
		goto m
	}
	bn = 0
	if bk&1 == bn {
		goto m
	}
	bo = bn
S:
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bm
	eF = *(*int64)(unsafe.Add(a, uint32(p)+36))
	eG = *(*int64)(unsafe.Add(a, uint32(p)+52))
	*(*int64)(unsafe.Add(a, uint32(p)+36)) = eG
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = eF
	dh = bo & 1
	*(*uint8)(unsafe.Add(a, uint32(p)+68)) = uint8(dh)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1344)) = 25400100
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1356)))
	if di != 0 {
		goto k
	}
	J = l0 + 1348
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if am == J {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	*(*int32)(unsafe.Add(a, uint32(dj))) = am
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0)+1352)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = J
k:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1280)))
	if dl == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1024)) = 25401252
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1088))
	dm = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(dm)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if 5 <= uint32(dn) {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+52))
	m.StepsLeft = b - 1
	dr = m.T0[dq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = do
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(K)
	ds = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+25)) = uint16(ds)
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25400680
	bp = l0 + 1152
	dt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dt == K {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if du == 0 {
		goto o
	}
	y = l0 + 1164
T:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	dv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(y))), base.Ui32(an), base.Ui32(an|-2147483648)))
	if an != dv {
		goto T
	}
	ao = l0 + 1160
U:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	dw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ao))), base.Ui32(ap), base.Ui32(ap+1)))
	if ap != dw {
		goto U
	}
	bq = 2147483647
	br = 0
	dx = base.AtomicNotify(m, ao, br, bq)
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if bs&bq == br {
		goto o
	}
	bt = bs
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, y, 0, bt)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if bu&2147483647 != 0 {
		bt = bu
		goto V
	}
o:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1136)))
	if 2 < uint32(dy) {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1096)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1092))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+69)))
	if aq == dz {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+69)) = uint8(aq)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+68)))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+48))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if bw|bx != 0 {
		goto W
	}
	if aq != 2 {
		goto p
	}
	by = 0
	if bv&1 == by {
		goto p
	}
	bz = by
X:
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = bx
	eH = *(*int64)(unsafe.Add(a, uint32(q)+36))
	eI = *(*int64)(unsafe.Add(a, uint32(q)+52))
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = eI
	*(*int64)(unsafe.Add(a, uint32(q)+52)) = eH
	dA = bz & 1
	*(*uint8)(unsafe.Add(a, uint32(q)+68)) = uint8(dA)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1024)) = 25400100
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1036)))
	if dB != 0 {
		goto n
	}
	L = l0 + 1028
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if ar == L {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ar
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+1032)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = L
n:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+960)))
	if dE == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 25401252
	i = *(*int32)(unsafe.Add(a, uint32(l0)+768))
	dF = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+84)) = uint8(dF)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if 5 <= uint32(dG) {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+52))
	m.StepsLeft = b - 1
	dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dH
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(N)
	dL = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+25)) = uint16(dL)
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25400680
	bA = l0 + 832
	dM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dM == N {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if dN == 0 {
		goto r
	}
	z = l0 + 844
Y:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	dO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(as), base.Ui32(as|-2147483648)))
	if as != dO {
		goto Y
	}
	at = l0 + 840
Z:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	dP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(at))), base.Ui32(au), base.Ui32(au+1)))
	if au != dP {
		goto Z
	}
	bB = 2147483647
	bC = 0
	dQ = base.AtomicNotify(m, at, bC, bB)
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if bD&bB == bC {
		goto r
	}
	bE = bD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, z, 0, bE)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if bF&2147483647 != 0 {
		bE = bF
		goto aa
	}
r:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+816)))
	if 2 < uint32(dR) {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+776)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+69)))
	if av == dS {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+69)) = uint8(av)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+68)))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if bH|bI != 0 {
		goto ab
	}
	if av != 2 {
		goto s
	}
	bJ = 0
	if bG&1 == bJ {
		goto s
	}
	bK = bJ
ac:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bH
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = bI
	eJ = *(*int64)(unsafe.Add(a, uint32(r)+36))
	eK = *(*int64)(unsafe.Add(a, uint32(r)+52))
	*(*int64)(unsafe.Add(a, uint32(r)+36)) = eK
	*(*int64)(unsafe.Add(a, uint32(r)+52)) = eJ
	dT = bK & 1
	*(*uint8)(unsafe.Add(a, uint32(r)+68)) = uint8(dT)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 25400100
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+716)))
	if dU != 0 {
		goto q
	}
	O = l0 + 708
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if aw == O {
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aw
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = O
q:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+640)))
	if dX == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 25401252
	j = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	dY = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(dY)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if 5 <= uint32(dZ) {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+52))
	m.StepsLeft = b - 1
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d0
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(P)
	d4 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+25)) = uint16(d4)
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(j))) = 25400680
	bL = l0 + 512
	d5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if d5 == P {
		goto u
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if d6 == 0 {
		goto u
	}
	A = l0 + 524
ad:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	d7 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(A))), base.Ui32(ax), base.Ui32(ax|-2147483648)))
	if ax != d7 {
		goto ad
	}
	ay = l0 + 520
ae:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	d8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ay))), base.Ui32(az), base.Ui32(az+1)))
	if az != d8 {
		goto ae
	}
	bM = 2147483647
	bN = 0
	d9 = base.AtomicNotify(m, ay, bN, bM)
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if bO&bM == bN {
		goto u
	}
	bP = bO
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, A, 0, bP)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if bQ&2147483647 != 0 {
		bP = bQ
		goto af
	}
u:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+496)))
	if 2 < uint32(ea) {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+456)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+69)))
	if aA == eb {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+69)) = uint8(aA)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+68)))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if bS|bT != 0 {
		goto ag
	}
	if aA != 2 {
		goto v
	}
	bU = 0
	if bR&1 == bU {
		goto v
	}
	bV = bU
ah:
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = bS
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = bT
	eL = *(*int64)(unsafe.Add(a, uint32(s)+36))
	eM = *(*int64)(unsafe.Add(a, uint32(s)+52))
	*(*int64)(unsafe.Add(a, uint32(s)+36)) = eM
	*(*int64)(unsafe.Add(a, uint32(s)+52)) = eL
	ec = bV & 1
	*(*uint8)(unsafe.Add(a, uint32(s)+68)) = uint8(ec)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 25400100
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+396)))
	if ed != 0 {
		goto t
	}
	Q = l0 + 388
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aB == Q {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aB
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = Q
t:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+320)))
	if eg == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 25401252
	k = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+84)) = uint8(eh)
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if 5 <= uint32(ei) {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+52))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ej
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(R)
	en = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+25)) = uint16(en)
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25400680
	bW = l0 + 192
	eo = *(*int32)(unsafe.Add(a, uint32(bW)))
	if eo == R {
		goto x
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if ep == 0 {
		goto x
	}
	B = l0 + 204
ai:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	eq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(aC), base.Ui32(aC|-2147483648)))
	if aC != eq {
		goto ai
	}
	aD = l0 + 200
aj:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	er = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aD))), base.Ui32(aE), base.Ui32(aE+1)))
	if aE != er {
		goto aj
	}
	bX = 2147483647
	bY = 0
	es = base.AtomicNotify(m, aD, bY, bX)
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if bZ&bX == bY {
		goto x
	}
	b0 = bZ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, B, 0, b0)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b1&2147483647 != 0 {
		b0 = b1
		goto ak
	}
x:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+176)))
	if 2 < uint32(et) {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+69)))
	if aF == eu {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+69)) = uint8(aF)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+68)))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if b3|b4 != 0 {
		goto al
	}
	if aF != 2 {
		goto y
	}
	b5 = 0
	if b2&1 == b5 {
		goto y
	}
	b6 = b5
am:
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = b3
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = b4
	eN = *(*int64)(unsafe.Add(a, uint32(t)+36))
	eO = *(*int64)(unsafe.Add(a, uint32(t)+52))
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = eO
	*(*int64)(unsafe.Add(a, uint32(t)+52)) = eN
	ev = b6 & 1
	*(*uint8)(unsafe.Add(a, uint32(t)+68)) = uint8(ev)
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 25400100
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if ew != 0 {
		goto w
	}
	S = l0 + 68
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if aG == S {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aG
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = S
w:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aR = aN ^ 1
	goto D
H:
	a2 = aY ^ 1
	goto I
M:
	bd = a9 ^ 1
	goto N
R:
	bo = bk ^ 1
	goto S
W:
	bz = bv ^ 1
	goto X
ab:
	bK = bG ^ 1
	goto ac
ag:
	bV = bR ^ 1
	goto ah
al:
	b6 = b2 ^ 1
	goto am
}
func Fn4079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dV, e, h, dW, dX, i, w, x, y, dY, dZ, z, c, d0, A, B int32
	var d1, bG, j, C, bH, d2, bI, bJ, D, E, bK, d3, d4, F, G, bL int32
	var bM, bN, H, I, bO, d5, d6, J, d7, K, bP, bQ, bR, L, N, bS int32
	var d8, d9, O, ea, P, bT, bU, bV, Q, R, bW, eb, ec, S, ed, ee int32
	var ef, k, eg, eh, l, T, U, V, ei, ej, W, d, ek, X, Y, el int32
	var bX, bY, n, Z, bZ, em, en, b0, o, f, aa, ab, b1, eo, b2, ac int32
	var b3, ep, b4, b5, ad, ae, b6, eq, er, af, b7, b8, b9, p, ag, ca int32
	var es, cb, cc, ah, ai, cd, et, eu, aj, ak, ce, al, am, ev, q, ew int32
	var ex, cf, cg, ch, ey, ci, cj, g, ez, eA, ck, cl, eB, eC, cm, an int32
	var cn, co, cp, eD, eE, r, cq, eF, cr, cs, ao, ct, eG, cu, cv, ap int32
	var aq, cw, eH, eI, ar, cx, cy, s, as, cz, eJ, cA, at, cB, eK, cC int32
	var cD, au, av, cE, eL, eM, aw, ax, cF, ay, cG, eN, cH, cI, az, aA int32
	var cJ, eO, eP, aB, aC, cK, eQ, cL, cM, aD, aE, cN, eR, eS, aF, aG int32
	var cO, cP, cQ, aH, aI, cR, eT, eU, aJ, eV, aK, cS, cT, cU, aL, aM int32
	var cV, eW, eX, aN, eY, aO, cW, cX, cY, aP, aQ, cZ, eZ, e0, aR, e1 int32
	var c0, t, aS, c1, e2, c2, aT, c3, e3, c4, c5, aU, aV, c6, e4, e5 int32
	var aW, aX, c7, aY, c8, e6, c9, da, aZ, a0, db, e7, e8, a1, a2, dc int32
	var e9, dd, de, a3, a4, df, fa, fb, a5, dg, u, a6, dh, fc, di, a7 int32
	var dj, fd, dk, dl, a8, a9, dm, fe, ff, ba, bb, dn, bc, do, fg, dp int32
	var dq, bd, be, dr, fh, fi, bf, bg, ds, fj, dt, du, bh, bi, dv, fk int32
	var fl, bj, bk, dw, dx, dy, bl, bm, dz, fm, fn, bn, fo, bo, dA, dB int32
	var dC, bp, bq, dD, fp, fq, br, fr, dE, v, bs, dF, fs, dG, bt, dH int32
	var ft, dI, dJ, bu, bv, dK, fu, fv, bw, bx, dL, by, dM, fw, dN, dO int32
	var bz, bA, dP, fx, fy, bB, bC, dQ, fz, dR, dS, bD, bE, dT, fA, fB int32
	var bF int32
	var dU, fC, fD, fE int64
	dV = m.G0
	e = dV - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	if l2 != 0 {
		goto o
	}
	switch l0 - 42 {
	case 0:
		goto b
	default:
	case 4:
		goto c
	case 26:
		goto d
	case 41:
		goto e
	case 45:
		goto p
	case 58:
		goto f
	case 68:
		goto g
	case 73:
		goto h
	case 77:
		goto q
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bC < dQ {
		goto r
	}
	dR = 1
	dS = dQ<<(uint(dR)%32) | dR
	m.StepsLeft = b - 1
	bD = Fn11164(m, l3, dS, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < bE {
		goto s
	}
	bF = bE
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bF + 1
	*(*int64)(unsafe.Add(a, uint32(bD+bF<<3))) = 4785070309113856
	goto a
c:
	dE = 0
	v = 25408192
	bs = dE
	dF = dE
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(v)))
	dG = fs - 1
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bt < dH {
		goto v
	}
	dI = 1
	dJ = dH<<(uint(dI)%32) | dI
	m.StepsLeft = b - 1
	bu = Fn4037(m, l3, dJ)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < bv {
		goto w
	}
	bw = bv
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = bu
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bw + 1
	*(*int64)(unsafe.Add(a, uint32(bu+bw<<3))) = base.I64_extend_i32_u(bs)&65535 | base.I64_extend_i32_u(dG)<<32
y:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(v+4))))
	dL = dF + 2
	if uint32(dL) < 6 {
		v = v + 8
		bs = bx
		dF = dL
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if by < dM {
		goto z
	}
	dN = 1
	dO = dM<<(uint(dN)%32) | dN
	m.StepsLeft = b - 1
	bz = Fn4037(m, l3, dO)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < bA {
		goto A
	}
	bB = bA
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bB + 1
	*(*int64)(unsafe.Add(a, uint32(bz+bB<<3))) = base.I64_extend_i32_u(bx) | 4785070309113856
C:
	goto a
g:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bg < ds {
		goto D
	}
	dt = 1
	du = ds<<(uint(dt)%32) | dt
	m.StepsLeft = b - 1
	bh = Fn11164(m, l3, du, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < bi {
		goto E
	}
	bj = bi
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bj + 1
	*(*int64)(unsafe.Add(a, uint32(bh+bj<<3))) = 42949672970
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dw <= bk {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk + 1
	fo = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fo+bk<<3))) = 55834574861
I:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dA <= bo {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bo + 1
	fr = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fr+bo<<3))) = 35360465756200
	goto a
d:
	dg = 0
	u = 25408260
	a6 = dg
	dh = dg
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(u)))
	di = fc - 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a7 < dj {
		goto L
	}
	dk = 1
	dl = dj<<(uint(dk)%32) | dk
	m.StepsLeft = b - 1
	a8 = Fn4037(m, l3, dl)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < a9 {
		goto M
	}
	ba = a9
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ba + 1
	*(*int64)(unsafe.Add(a, uint32(a8+ba<<3))) = base.I64_extend_i32_u(a6)&65535 | base.I64_extend_i32_u(di)<<32
O:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(u+4))))
	dn = dh + 2
	if uint32(dn) < 2 {
		u = u + 8
		a6 = bb
		dh = dn
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bc < do {
		goto P
	}
	dp = 1
	dq = do<<(uint(dp)%32) | dp
	m.StepsLeft = b - 1
	bd = Fn4037(m, l3, dq)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < be {
		goto Q
	}
	bf = be
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf + 1
	*(*int64)(unsafe.Add(a, uint32(bd+bf<<3))) = base.I64_extend_i32_u(bb) | 4785070309113856
S:
	goto a
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 < dc {
		goto T
	}
	dd = 1
	de = dc<<(uint(dd)%32) | dd
	m.StepsLeft = b - 1
	a3 = Fn11164(m, l3, de, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < a4 {
		goto U
	}
	a5 = a4
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a5 + 1
	*(*int64)(unsafe.Add(a, uint32(a3+a5<<3))) = 244813135920
	goto a
p:
	c0 = 0
	t = 25408224
	aS = c0
	c1 = c0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(t)))
	c2 = e2 - 1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aT < c3 {
		goto X
	}
	c4 = 1
	c5 = c3<<(uint(c4)%32) | c4
	m.StepsLeft = b - 1
	aU = Fn4037(m, l3, c5)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aV {
		goto Y
	}
	aW = aV
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW + 1
	*(*int64)(unsafe.Add(a, uint32(aU+aW<<3))) = base.I64_extend_i32_u(aS)&65535 | base.I64_extend_i32_u(c2)<<32
aa:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(t+4))))
	c7 = c1 + 2
	if uint32(c7) < 8 {
		t = t + 8
		aS = aX
		c1 = c7
		goto W
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aY < c8 {
		goto ab
	}
	c9 = 1
	da = c8<<(uint(c9)%32) | c9
	m.StepsLeft = b - 1
	aZ = Fn4037(m, l3, da)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < a0 {
		goto ac
	}
	a1 = a0
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1 + 1
	*(*int64)(unsafe.Add(a, uint32(aZ+a1<<3))) = base.I64_extend_i32_u(aX) | 4785070309113856
ae:
	goto a
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aC < cK {
		goto af
	}
	cL = 1
	cM = cK<<(uint(cL)%32) | cL
	m.StepsLeft = b - 1
	aD = Fn11164(m, l3, cM, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aE {
		goto ag
	}
	aF = aE
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF + 1
	*(*int64)(unsafe.Add(a, uint32(aD+aF<<3))) = 244813135920
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cO <= aG {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG + 1
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eV+aG<<3))) = 386547056705
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cS <= aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK + 1
	eY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eY+aK<<3))) = 408021893215
am:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cW <= aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aO + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e1+aO<<3))) = 523986010209
	goto a
e:
	cy = 0
	s = 25408096
	as = cy
	cz = cy
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(s)))
	cA = eJ - 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if at < cB {
		goto ap
	}
	cC = 1
	cD = cB<<(uint(cC)%32) | cC
	m.StepsLeft = b - 1
	au = Fn4037(m, l3, cD)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < av {
		goto aq
	}
	aw = av
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw + 1
	*(*int64)(unsafe.Add(a, uint32(au+aw<<3))) = base.I64_extend_i32_u(as)&65535 | base.I64_extend_i32_u(cA)<<32
as:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(s+4))))
	cF = cz + 2
	if uint32(cF) < 20 {
		s = s + 8
		as = ax
		cz = cF
		goto ao
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ay < cG {
		goto at
	}
	cH = 1
	cI = cG<<(uint(cH)%32) | cH
	m.StepsLeft = b - 1
	az = Fn4037(m, l3, cI)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aA {
		goto au
	}
	aB = aA
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB + 1
	*(*int64)(unsafe.Add(a, uint32(az+aB<<3))) = base.I64_extend_i32_u(ax) | 4785070309113856
aw:
	goto a
h:
	r = 25408096
	cq = -2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cr = eF - 1
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ao < ct {
		goto ay
	}
	cu = 1
	cv = ct<<(uint(cu)%32) | cu
	m.StepsLeft = b - 1
	ap = Fn11164(m, l3, cv, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aq {
		goto az
	}
	ar = aq
aA:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar + 1
	*(*int64)(unsafe.Add(a, uint32(ap+ar<<3))) = base.I64_extend_i32_u(cs) | base.I64_extend_i32_u(cr)<<32
aB:
	cx = cq + 2
	if uint32(cx) < 18 {
		r = r + 8
		cq = cx
		goto ax
	}
	goto a
o:
	switch l0 - 42 {
	case 0:
		goto b
	default:
		goto a
	case 4:
		goto c
	case 26:
		goto d
	case 41:
		goto e
	case 45, 77:
	case 58:
		goto f
	case 68:
		goto g
	case 73:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(dW) <= 11 {
		goto aC
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = (0-w)&7 + w
	y = x + 12
	dY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(dY) < uint32(y))|base.B2i32(uint32(y) < uint32(w)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	if x != 0 {
		c = x
		goto aD
	}
i:
	m.StepsLeft = b - 1
	dZ = Fn2611(m, h, 12)
	a = m.M
	b = m.StepsLeft
	z = dZ
aE:
	if z == 0 {
		goto aF
	}
	c = z
aD:
	d0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	A = *(*int32)(unsafe.Add(a, uint32(e+8)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B < A {
		goto aG
	}
	bG = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C < bH {
		goto aI
	}
	bI = 1
	bJ = bH<<(uint(bI)%32) | bI
	m.StepsLeft = b - 1
	D = Fn11164(m, j, bJ, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < E {
		goto aJ
	}
	F = E
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F + 1
	*(*int64)(unsafe.Add(a, uint32(D+F<<3))) = 244813135920
aL:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bL <= G {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d7+G<<3))) = 386547056705
aN:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bP <= K {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ea+K<<3))) = 408021893215
aP:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bT <= P {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ed+P<<3))) = 523986010209
aR:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn4080(m, c, ee)
	a = m.M
	b = m.StepsLeft
	if l0 != 87 {
		goto aS
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	k = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(eg) <= 11 {
		goto aT
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = (0-T)&7 + T
	V = U + 12
	ei = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(ei) < uint32(V))|base.B2i32(uint32(V) < uint32(T)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	if U != 0 {
		d = U
		goto aU
	}
j:
	m.StepsLeft = b - 1
	ej = Fn2611(m, k, 12)
	a = m.M
	b = m.StepsLeft
	W = ej
aV:
	if W == 0 {
		goto aW
	}
	d = W
aU:
	ek = *(*int32)(unsafe.Add(a, uint32(e+12)))
	X = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y < X {
		goto aX
	}
	bX = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z <= n {
		o = n
		f = n
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if em != 0 {
		o = n
		f = 0
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = 1
	o = en + b0
	f = b0
k:
	if f < Z {
		goto aZ
	}
	p = o
a0:
	if uint32(p) <= 1114110 {
		goto a1
	}
l:
	ak = d
a2:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	am = al & 536870911
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = am + ev
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ew < q {
		goto a3
	}
a4:
	if am == 0 {
		goto m
	}
	ci = 0
	if am != 1 {
		goto a5
	}
	cn = ci
a6:
	co = 3
	cp = cn << (uint(co) % 32)
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fE = *(*int64)(unsafe.Add(a, uint32(cp+ce)))
	*(*int64)(unsafe.Add(a, uint32(cp+(eD+eE<<(uint(co)%32))))) = fE
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto a
aF:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	dX = Fn2612(m, h, 12)
	a = m.M
	b = m.StepsLeft
	z = dX
	goto aE
aG:
	m.StepsLeft = b - 1
	d1 = Fn4037(m, d0, A)
	a = m.M
	b = m.StepsLeft
	bG = d1
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d2+C<<3))) = 244813135920
	goto aL
aJ:
	bK = E << 3
	if bK != 0 {
		goto a7
	}
a8:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = d4
	goto aK
a7:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, D, d3, bK)
	goto a8
aM:
	bM = 1
	bN = bL<<(uint(bM)%32) | bM
	m.StepsLeft = b - 1
	H = Fn11164(m, j, bN, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < I {
		goto a9
	}
	J = I
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + 1
	*(*int64)(unsafe.Add(a, uint32(H+J<<3))) = 386547056705
	goto aN
a9:
	bO = I << 3
	if bO != 0 {
		goto bb
	}
bc:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = d6
	goto ba
bb:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, H, d5, bO)
	goto bc
aO:
	bQ = 1
	bR = bP<<(uint(bQ)%32) | bQ
	m.StepsLeft = b - 1
	L = Fn11164(m, j, bR, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < N {
		goto bd
	}
	O = N
be:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	*(*int64)(unsafe.Add(a, uint32(L+O<<3))) = 408021893215
	goto aP
bd:
	bS = N << 3
	if bS != 0 {
		goto bf
	}
bg:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = d9
	goto be
bf:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, L, d8, bS)
	goto bg
aQ:
	bU = 1
	bV = bT<<(uint(bU)%32) | bU
	m.StepsLeft = b - 1
	Q = Fn11164(m, j, bV, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < R {
		goto bh
	}
	S = R
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S + 1
	*(*int64)(unsafe.Add(a, uint32(Q+S<<3))) = 523986010209
	goto aR
bh:
	bW = R << 3
	if bW != 0 {
		goto bj
	}
bk:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = ec
	goto bi
bj:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, Q, eb, bW)
	goto bk
aS:
	ak = c
	goto a2
aW:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	eh = Fn2612(m, k, 12)
	a = m.M
	b = m.StepsLeft
	W = eh
	goto aV
aX:
	m.StepsLeft = b - 1
	el = Fn4037(m, ek, X)
	a = m.M
	b = m.StepsLeft
	bX = el
	goto aY
aZ:
	aa = o
	ab = f << 3
	b1 = Z - f
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	dU = *(*int64)(unsafe.Add(a, uint32(eo+ab)))
	b2 = base.I32_wrap_i64(dU) - 1
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac < b3 {
		goto bm
	}
	b4 = 1
	b5 = b3<<(uint(b4)%32) | b4
	m.StepsLeft = b - 1
	ad = Fn4037(m, bY, b5)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ae {
		goto bn
	}
	af = ae
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af + 1
	*(*int64)(unsafe.Add(a, uint32(ad+af<<3))) = base.I64_extend_i32_u(aa) | base.I64_extend_i32_u(b2)<<32
bp:
	b7 = 1
	b8 = base.I32_wrap_i64(int64(uint64(dU)>>32)) + b7
	b9 = b1 - b7
	if b9 != 0 {
		aa = b8
		ab = ab + 8
		b1 = b9
		goto bl
	}
	p = b8
	goto a0
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac + 1
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ep+ac<<3))) = base.I64_extend_i32_u(aa) | base.I64_extend_i32_u(b2)<<32
	goto bp
bn:
	b6 = ae << 3
	if b6 != 0 {
		goto bq
	}
br:
	er = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = er
	goto bo
bq:
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ad, eq, b6)
	goto br
a1:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag < ca {
		goto bs
	}
	cb = 1
	cc = ca<<(uint(cb)%32) | cb
	m.StepsLeft = b - 1
	ah = Fn4037(m, bY, cc)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ai {
		goto bt
	}
	aj = ai
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj + 1
	*(*int64)(unsafe.Add(a, uint32(ah+aj<<3))) = base.I64_extend_i32_u(p) | 4785070309113856
	goto l
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag + 1
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(es+ag<<3))) = base.I64_extend_i32_u(p) | 4785070309113856
	goto l
bt:
	cd = ai << 3
	if cd != 0 {
		goto bv
	}
bw:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = eu
	goto bu
bv:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ah, et, cd)
	goto bw
a3:
	ex = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	cf = Fn11164(m, ex, q, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cg <= 0 {
		goto n
	}
	ch = cg << 3
	if ch == 0 {
		goto n
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, cf, ey, ch)
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l1))) = cf
	goto a4
a5:
	cj = ci
	g = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l1)))
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = 3
	cl = g + ce
	fC = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(ez+eA<<(uint(ck)%32)+g))) = fC
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cm = 8
	fD = *(*int64)(unsafe.Add(a, uint32(cl+cm)))
	*(*int64)(unsafe.Add(a, uint32(eB+eC<<(uint(ck)%32)+g+cm))) = fD
	an = cj + 2
	if al&536870910 != an {
		cj = an
		g = g + 16
		goto bx
	}
	if al&1 == 0 {
		goto m
	}
	cn = an
	goto a6
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao + 1
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eG+ao<<3))) = base.I64_extend_i32_u(cs) | base.I64_extend_i32_u(cr)<<32
	goto aB
az:
	cw = aq << 3
	if cw != 0 {
		goto by
	}
bz:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = eI
	goto aA
by:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, ap, eH, cw)
	goto bz
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at + 1
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eK+at<<3))) = base.I64_extend_i32_u(as)&65535 | base.I64_extend_i32_u(cA)<<32
	goto as
aq:
	cE = av << 3
	if cE != 0 {
		goto bA
	}
bB:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = eM
	goto ar
bA:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, au, eL, cE)
	goto bB
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay + 1
	eN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eN+ay<<3))) = base.I64_extend_i32_u(ax) | 4785070309113856
	goto aw
au:
	cJ = aA << 3
	if cJ != 0 {
		goto bC
	}
bD:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = eP
	goto av
bC:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, az, eO, cJ)
	goto bD
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eQ+aC<<3))) = 244813135920
	goto ai
ag:
	cN = aE << 3
	if cN != 0 {
		goto bE
	}
bF:
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = eS
	goto ah
bE:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aD, eR, cN)
	goto bF
aj:
	cP = 1
	cQ = cO<<(uint(cP)%32) | cP
	m.StepsLeft = b - 1
	aH = Fn11164(m, l3, cQ, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aI {
		goto bG
	}
	aJ = aI
bH:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ + 1
	*(*int64)(unsafe.Add(a, uint32(aH+aJ<<3))) = 386547056705
	goto ak
bG:
	cR = aI << 3
	if cR != 0 {
		goto bI
	}
bJ:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = eU
	goto bH
bI:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aH, eT, cR)
	goto bJ
al:
	cT = 1
	cU = cS<<(uint(cT)%32) | cT
	m.StepsLeft = b - 1
	aL = Fn11164(m, l3, cU, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aM {
		goto bK
	}
	aN = aM
bL:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN + 1
	*(*int64)(unsafe.Add(a, uint32(aL+aN<<3))) = 408021893215
	goto am
bK:
	cV = aM << 3
	if cV != 0 {
		goto bM
	}
bN:
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = eX
	goto bL
bM:
	eW = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aL, eW, cV)
	goto bN
an:
	cX = 1
	cY = cW<<(uint(cX)%32) | cX
	m.StepsLeft = b - 1
	aP = Fn11164(m, l3, cY, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aQ {
		goto bO
	}
	aR = aQ
bP:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aR + 1
	*(*int64)(unsafe.Add(a, uint32(aP+aR<<3))) = 523986010209
	goto a
bO:
	cZ = aQ << 3
	if cZ != 0 {
		goto bQ
	}
bR:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = e0
	goto bP
bQ:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aP, eZ, cZ)
	goto bR
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aT + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e3+aT<<3))) = base.I64_extend_i32_u(aS)&65535 | base.I64_extend_i32_u(c2)<<32
	goto aa
Y:
	c6 = aV << 3
	if c6 != 0 {
		goto bS
	}
bT:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = e5
	goto Z
bS:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aU, e4, c6)
	goto bT
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e6+aY<<3))) = base.I64_extend_i32_u(aX) | 4785070309113856
	goto ae
ac:
	db = a0 << 3
	if db != 0 {
		goto bU
	}
bV:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = e8
	goto ad
bU:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, aZ, e7, db)
	goto bV
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2 + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e9+a2<<3))) = 244813135920
	goto a
U:
	df = a4 << 3
	if df != 0 {
		goto bW
	}
bX:
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = fb
	goto V
bW:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, a3, fa, df)
	goto bX
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a7 + 1
	fd = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fd+a7<<3))) = base.I64_extend_i32_u(a6)&65535 | base.I64_extend_i32_u(di)<<32
	goto O
M:
	dm = a9 << 3
	if dm != 0 {
		goto bY
	}
bZ:
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = ff
	goto N
bY:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, a8, fe, dm)
	goto bZ
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bc + 1
	fg = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fg+bc<<3))) = base.I64_extend_i32_u(bb) | 4785070309113856
	goto S
Q:
	dr = be << 3
	if dr != 0 {
		goto b0
	}
b1:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = fi
	goto R
b0:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bd, fh, dr)
	goto b1
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bg + 1
	fj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fj+bg<<3))) = 42949672970
	goto G
E:
	dv = bi << 3
	if dv != 0 {
		goto b2
	}
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = fl
	goto F
b2:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bh, fk, dv)
	goto b3
H:
	dx = 1
	dy = dw<<(uint(dx)%32) | dx
	m.StepsLeft = b - 1
	bl = Fn11164(m, l3, dy, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < bm {
		goto b4
	}
	bn = bm
b5:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(l1))) = bl
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bn + 1
	*(*int64)(unsafe.Add(a, uint32(bl+bn<<3))) = 55834574861
	goto I
b4:
	dz = bm << 3
	if dz != 0 {
		goto b6
	}
b7:
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = fn
	goto b5
b6:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bl, fm, dz)
	goto b7
J:
	dB = 1
	dC = dA<<(uint(dB)%32) | dB
	m.StepsLeft = b - 1
	bp = Fn11164(m, l3, dC, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < bq {
		goto b8
	}
	br = bq
b9:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(l1))) = bp
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = br + 1
	*(*int64)(unsafe.Add(a, uint32(bp+br<<3))) = 35360465756200
	goto a
b8:
	dD = bq << 3
	if dD != 0 {
		goto ca
	}
cb:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = fq
	goto b9
ca:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bp, fp, dD)
	goto cb
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bt + 1
	ft = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ft+bt<<3))) = base.I64_extend_i32_u(bs)&65535 | base.I64_extend_i32_u(dG)<<32
	goto y
w:
	dK = bv << 3
	if dK != 0 {
		goto cc
	}
cd:
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = fv
	goto x
cc:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bu, fu, dK)
	goto cd
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = by + 1
	fw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fw+by<<3))) = base.I64_extend_i32_u(bx) | 4785070309113856
	goto C
A:
	dP = bA << 3
	if dP != 0 {
		goto ce
	}
cf:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = fy
	goto B
ce:
	fx = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bz, fx, dP)
	goto cf
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bC + 1
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fz+bC<<3))) = 4785070309113856
	goto a
s:
	dT = bE << 3
	if dT != 0 {
		goto cg
	}
ch:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = fB
	goto t
cg:
	fA = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, bD, fA, dT)
	goto ch
}
func Fn4375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, a4, R, d, e, f, S, T, U, V, W, a5, X, a6, Y, a7 int32
	var Z, aa, ab, a8, ac, ad, g, ae, af, h, ag, i, j, ah, ai, aj int32
	var k, ak, al, am, a9, ba, l, an, n, o, ao, ap, aq, bb, ar, as int32
	var p, q, r, at, au, s, av, bc, aw, ax, bd, ay, be, bf, az, aA int32
	var t, u, v, aB, aC, aD, aE, bg, bh, aF, aG, w, x, y, aH, aI int32
	var z, aJ, bi, c, bj, A, aK, B, C, aL, aM, aN, bk, aO, D, aP int32
	var E, F, aQ, aR, G, H, bl, bm, aS, bn, aT, bo, bp, aU, aV, I int32
	var J, K, aW, aX, aY, aZ, bq, br, a0, a1, L, N, O, a2, a3, P int32
	Q = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Q
	d = a4
	e = Q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 1
	S = d + f
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	U = int32(int64(int32(uint32(T)>>(uint(f)%32))<<(uint(e)%32)) | int64(R))
	if T&f != 0 {
		R = U
		d = S
		e = e + 7
		goto h
	}
	switch U {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	case 18:
		goto A
	case 19:
		goto B
	case 20:
		goto C
	case 21:
		goto D
	case 22:
		goto E
	case 23:
		goto F
	case 24:
		goto G
	case 25:
		goto H
	case 26:
		goto I
	case 27:
		goto J
	case 28:
		goto K
	case 29:
		goto L
	case 30:
		goto M
	case 31:
		goto N
	case 32:
		goto O
	case 33:
		goto P
	case 34:
		goto Q
	case 35:
		goto R
	case 36:
		goto S
	case 37:
		goto T
	case 38:
		goto U
	case 39:
		goto V
	case 40:
		goto W
	case 41:
		goto X
	case 42:
		goto Y
	case 43:
		goto Z
	case 44:
		goto aa
	case 45:
		goto ab
	case 46:
		goto ac
	case 47:
		goto ad
	case 48:
		goto ae
	case 49:
		goto af
	case 50:
		goto ag
	case 51:
		goto ah
	case 52:
		goto ai
	case 53:
		goto aj
	case 54:
		goto ak
	case 55:
		goto al
	case 56:
		goto am
	case 57:
		goto an
	case 58:
		goto ao
	case 59:
		goto ap
	case 60:
		goto aq
	case 61:
		goto ar
	case 62:
		goto as
	case 63:
		goto at
	case 64:
		goto au
	case 65:
		goto av
	case 66:
		goto aw
	case 67:
		goto ax
	case 68:
		goto ay
	case 69:
		goto az
	case 70:
		goto aA
	case 71:
		goto aB
	case 72:
		goto aC
	case 73:
		goto aD
	case 74:
		goto aE
	case 75:
		goto aF
	case 76:
		goto aG
	case 77:
		goto aH
	case 78:
		goto aI
	case 79:
		goto aJ
	case 80:
		goto aK
	case 81:
		goto aL
	case 82:
		goto aM
	case 83:
		goto aN
	case 84:
		goto aO
	case 85:
		goto aP
	case 86:
		goto aQ
	case 87:
		goto aR
	case 88:
		goto aS
	case 89:
		goto aT
	case 90:
		goto aU
	case 91:
		goto aV
	case 92:
		goto aW
	case 93:
		goto aX
	case 94:
		goto aY
	case 95:
		goto aZ
	case 96:
		goto a0
	case 97:
		goto a1
	case 98:
		goto a2
	case 99:
		goto a3
	case 100:
		goto a4
	case 101:
		goto a5
	case 102:
		goto a6
	case 103:
		goto a7
	case 104:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8608311
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = 0
	a1 = a0
	L = br
	N = a0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	a2 = L + O
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	P = int32(int64(int32(uint32(a3)>>(uint(O)%32))<<(uint(N)%32)) | int64(a1))
	if a3&O != 0 {
		a1 = P
		L = a2
		N = N + 7
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	m.StepsLeft = b
	return P + 2
b:
	m.StepsLeft = b
	return 2
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(base.B2i32(bq != 0))
	goto b
a:
	m.StepsLeft = b
	return 1
f:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = 0
	aV = aU
	I = bp
	J = aU
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	aW = I + K
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aY = int32(int64(int32(uint32(aX)>>(uint(K)%32))<<(uint(J)%32)) | int64(aV))
	if aX&K != 0 {
		aV = aY
		I = aW
		J = J + 7
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aY
	goto a
g:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT + 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(base.B2i32(bo != 0))
	goto a
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(bn)
	goto a
i:
	aJ = 0
	bi = m.G0
	c = bi - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25412864
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = bj
	aK = aJ
	B = aJ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	aL = A + C
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aN = int32(int64(int32(uint32(aM)>>(uint(C)%32))<<(uint(B)%32)) | int64(aK))
	if aM&C != 0 {
		A = aL
		aK = aN
		B = B + 7
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aN
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = 0
	D = bk
	aP = aO
	E = aO
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	aQ = D + F
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	G = int32(int64(int32(uint32(aR)>>(uint(F)%32))<<(uint(E)%32)) | int64(aP))
	if aR&F != 0 {
		D = aQ
		aP = G
		E = E + 7
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H&8 != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(H) >> 4)
	bl = *(*int32)(unsafe.Add(a, uint32(H&7<<2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8584706, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b
	return bm
a8:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415120
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415360
	m.StepsLeft = b
	return 3
a6:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415336
	goto f
a5:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415312
	goto e
a4:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415288
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415264
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415240
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415216
	goto g
a0:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415192
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415096
	goto e
aY:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415072
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = 0
	aG = aF
	w = bh
	x = aF
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	aH = w + y
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	z = int32(int64(int32(uint32(aI)>>(uint(y)%32))<<(uint(x)%32)) | int64(aG))
	if aI&y != 0 {
		aG = z
		w = aH
		x = x + 7
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	m.StepsLeft = b
	return z + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415048
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415000
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414976
	m.StepsLeft = b
	return 0
aU:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414952
	m.StepsLeft = b
	return 3
aT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414928
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415024
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414880
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414904
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414856
	goto d
aO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414832
	goto f
aN:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414808
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414784
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = 0
	aA = az
	t = bf
	u = az
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 1
	aB = t + v
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aD = int32(int64(int32(uint32(aC)>>(uint(v)%32))<<(uint(u)%32)) | int64(aA))
	if aC&v != 0 {
		aA = aD
		t = aB
		u = u + 7
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(bg)
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414760
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw + ax
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(bd)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay + ax
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(be)
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414736
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414712
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414688
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414664
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414640
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414616
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414592
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414568
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414544
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415168
	m.StepsLeft = b
	return 3
aA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25415144
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = av + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(base.B2i32(bc != 0))
	m.StepsLeft = b
	return 3
az:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414520
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414496
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414472
	m.StepsLeft = b
	return 0
aw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414448
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414424
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414400
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = 0
	as = ar
	p = bb
	q = ar
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	at = p + r
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	s = int32(int64(int32(uint32(au)>>(uint(r)%32))<<(uint(q)%32)) | int64(as))
	if au&r != 0 {
		as = s
		p = at
		q = q + 7
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	m.StepsLeft = b
	return s
at:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414376
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414352
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414328
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414304
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414280
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414256
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414232
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414208
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414184
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414160
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414136
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414112
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414088
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414064
	m.StepsLeft = b
	return 0
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414040
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25414016
	goto b
ad:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413992
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ba
	an = al
	n = al
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 1
	ao = l + o
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aq = int32(int64(int32(uint32(ap)>>(uint(o)%32))<<(uint(n)%32)) | int64(an))
	if ap&o != 0 {
		l = ao
		an = aq
		n = n + 7
		goto bh
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(base.B2i32(aq != 0))
	goto a
ac:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413968
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa + ab
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a8)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = ac + ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	g = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = 2
	af = int32(uint32(g) >> (uint(ae) % 32))
	if g&ae != 0 {
		goto bi
	}
	k = af
bj:
	if g&1 != 0 {
		goto bk
	}
	ak = k
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413944
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a7)
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413920
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413896
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413872
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413848
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413824
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413800
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413776
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413752
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413728
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413704
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413680
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413656
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413632
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413608
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413584
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413560
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413536
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413512
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413488
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413464
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413440
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413416
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413392
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413368
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413344
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413320
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413296
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413272
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413248
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413224
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413200
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413176
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413152
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + W
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(base.B2i32(a5 != 0))
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + W
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(a6)
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413128
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413104
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413080
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413056
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413032
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25413008
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25412984
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25412960
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25412936
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25412912
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25412888
	goto a
bi:
	h = ad
	ag = Z
	i = Z
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	ah = h + j
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aj = int32(int64(int32(uint32(ai)>>(uint(j)%32))<<(uint(i)%32)) | int64(ag))
	if ai&j != 0 {
		h = ah
		ag = aj
		i = i + 7
		goto bm
	}
	k = aj<<6 | af
	goto bj
bk:
	ak = 0 - k
	goto bl
bd:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8602492
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5223(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, aG, aH, bu, d, bv, dE, bw, bx, W, by, dF, bz, dG, aI, f int32
	var g, dH, e, dI, c, dJ, bA, dK, aJ, bB, aK, dL, dM, dN, aL, dO int32
	var dP, X, dQ, dR, bC, dS, dT, dU, Y, dV, bD, aM, dW, dX, bE, bF int32
	var bG, aN, bH, k, K, dY, dZ, d0, d1, bI, bJ, d2, l, Z, bK, d3 int32
	var d4, aO, d5, aP, aQ, L, d6, aR, N, d7, aS, bL, d8, bM, bN, d9 int32
	var ea, bO, eb, ec, ed, j, ee, O, ef, aa, ab, bP, bQ, aT, aU, ac int32
	var ad, eg, eh, ei, bR, ej, bS, bT, bU, ek, el, bV, bW, em, bX, en int32
	var eo, ep, bY, bZ, eq, er, es, et, eu, ev, aV, ew, y, ae, ex, b0 int32
	var n, af, ey, b1, b2, aW, ez, b3, b4, eA, b5, b6, aX, eB, b7, b8 int32
	var ag, ah, b9, eC, eD, eE, ca, eF, cb, eG, cc, eH, eI, eJ, cd, eK int32
	var eL, eM, o, aY, eN, h, eO, ce, eP, aZ, cf, a0, eQ, z, A, eR int32
	var p, ai, eS, cg, ch, a1, eT, ci, cj, eU, ck, cl, a2, eV, cm, cn int32
	var a3, aj, co, a4, cp, a5, eW, B, eX, eY, a6, cq, a7, eZ, ak, q int32
	var e0, cr, r, al, e1, cs, ct, a8, e2, cu, cv, e3, cw, cx, a9, e4 int32
	var cy, cz, P, cA, cB, cC, cD, Q, e5, e6, e7, e8, e9, fa, fb, cE int32
	var cF, fc, fd, fe, ff, fg, fh, cG, fi, fj, R, fk, C, am, cH, cI int32
	var ba, bb, an, ao, fl, fm, fn, cJ, fo, cK, cL, cM, fp, fq, cN, cO int32
	var fr, cP, fs, ft, fu, cQ, cR, fv, fw, fx, fy, fz, fA, bc, fB, ap int32
	var D, fC, cS, s, aq, fD, cT, cU, bd, fE, cV, cW, fF, cX, cY, be int32
	var fG, cZ, c0, ar, as, c1, fH, fI, fJ, c2, fK, c3, fL, c4, fM, fN int32
	var fO, c5, fP, fQ, fR, t, bf, fS, i, fT, c6, fU, bg, c7, bh, fV int32
	var E, F, fW, u, at, fX, c8, c9, bi, fY, da, db, fZ, dc, dd, bj int32
	var f0, de, df, bk, au, dg, bl, dh, bm, f1, G, f2, f3, bn, di, bo int32
	var f4, av, v, f5, dj, w, aw, f6, dk, dl, bp, f7, dm, dn, f8, do int32
	var dp, bq, f9, dq, dr, S, ds, dt, du, dv, ga, T, gb, gc, gd, ge int32
	var dw, dx, gf, gg, gh, gi, gj, gk, x, gl, gm, ax, gn, gp, dy int32
	var br, dz, H, dA, I, dB, ay, U, gq, az, bs, J, dC, aA, V, gr int64
	var aB, bt, dD, gs int64
	var aC, aD, aE float64
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = l0
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = l1
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = bu
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	dE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bw = 8
	*(*int64)(unsafe.Add(a, uint32(aF-bw))) = 4294967296
	bx = 12
	W = aF - bx
	*(*int32)(unsafe.Add(a, uint32(W))) = dE + 48
	*(*int32)(unsafe.Add(a, uint32(bv))) = W
	by = aF - 16
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	dF = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(dF)+36)) = W
	bz = *(*int32)(unsafe.Add(a, uint32(d)+112))
	dG = *(*int32)(unsafe.Add(a, uint32(bz)+60))
	*(*int32)(unsafe.Add(a, uint32(bz)+60)) = by
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = aG + bw
	g = aH + 24
	dH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = dH + 72
	dI = m.G0
	c = dI - 32
	m.G0 = c
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dJ + bu
	bA = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	if dK == 0 {
		goto P
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	Y = dU
o:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if dV&32 == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if bD&3 != 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(bD)+28))
	if aM == 0 {
		goto k
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+68)))
	if dW != 1 {
		goto k
	}
	dX = 2
	*(*uint8)(unsafe.Add(a, uint32(aM)+68)) = uint8(dX)
k:
	bE = 8478287
	m.StepsLeft = b - 1
	Fn4321(m, d, l2, bE, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4324(m, bE, d, aI, l2, 1, f, g, f)
	a = m.M
	b = m.StepsLeft
	br = *(*int64)(unsafe.Add(a, uint32(f)))
	dz = br & -4294967296
	if dz != -498216206336 {
		goto Q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 12
	aa = base.I32_wrap_i64(br)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ef
	ab = c + 16
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	dB = I & -4294967296
	if dB == -541165879296 {
		goto R
	}
	if 18446743528248705023 < uint64(I) {
		goto p
	}
	aD = base.F64_reinterpret_i64(I)
	bQ = 0
	if base.B2i32(base.F64_ge(aD, float64(-2.147483648e+09)) == bQ)|base.B2i32(9218868437227405311 < uint64(I&9223372036854775807))|base.B2i32(base.F64_le(aD, float64(2.147483647e+09)) == bQ) != 0 {
		goto p
	}
	aT = base.I32_trunc_sat_f64_s(aD)
	if aT < 0 {
		goto p
	}
	if base.F64_eq(aD, base.F64_convert_i32_s(aT)) != 0 {
		ad = aT
		goto D
	}
p:
	if dB != -489626271744 {
		goto a
	}
	aU = base.I32_wrap_i64(I)
	ac = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ac&2048 == 0 {
		goto S
	}
	ad = int32(uint32(ac) >> 16)
D:
	eg = *(*int32)(unsafe.Add(a, uint32(aa)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bR = *(*int32)(unsafe.Add(a, uint32(ei)+20))
	if bR == 0 {
		goto E
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if ej == 0 {
		goto E
	}
	bS = 1
	bV = ad<<(uint(bS)%32) | bS
	bW = aa
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + 48
	em = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = em
	bX = c + 28
	en = *(*int32)(unsafe.Add(a, uint32(bW)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bY = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	if bY != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	eq = Fn6978(m, d, ab, f, bX, e)
	a = m.M
	b = m.StepsLeft
	er = *(*int32)(unsafe.Add(a, uint32(c)+20))
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	if eq != 0 {
		goto c
	}
e:
	cG = 0
W:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	ax = cG
q:
	m.G0 = c + 32
	gn = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(gp)+60)) = dG
	dD = -523986010112
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = dD
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = dD
	if ax != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = b
	return -506806140916
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+60))
	bB = aJ & 3
	if 2 <= uint32(bB) {
		goto Y
	}
	aL = aJ & -4
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)))))
	if dO&1 != 0 {
		goto Z
	}
	X = aL
aa:
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	if dQ&1 != 0 {
		goto ab
	}
	bC = X
ac:
	dS = *(*int32)(unsafe.Add(a, uint32(bC+32)))
	Y = dS
	goto o
ad:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if bB == 3 {
		goto ad
	}
	aK = aJ & -4
	dL = 0
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	if dM&1 == dL {
		Y = aK
		goto o
	}
	dN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	Y = dN & -8
	goto o
Z:
	dP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)))))
	X = dP & -8
	goto aa
ab:
	dR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)))))
	bC = dR & -8
	goto ac
f:
	m.StepsLeft = b - 1
	R = Fn6873(m, d, f, 1, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fk
	C = 0
	if R == C {
		x = C
		goto d
	}
	am = c + 16
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	dC = J & -4294967296
	if dC == -541165879296 {
		goto ae
	}
	if 18446743528248705023 < uint64(J) {
		goto r
	}
	aE = base.F64_reinterpret_i64(J)
	cI = 0
	if base.B2i32(base.F64_ge(aE, float64(-2.147483648e+09)) == cI)|base.B2i32(9218868437227405311 < uint64(J&9223372036854775807))|base.B2i32(base.F64_le(aE, float64(2.147483647e+09)) == cI) != 0 {
		goto r
	}
	ba = base.I32_trunc_sat_f64_s(aE)
	if ba < 0 {
		goto r
	}
	if base.F64_eq(aE, base.F64_convert_i32_s(ba)) != 0 {
		ao = ba
		goto F
	}
r:
	if dC != -489626271744 {
		goto b
	}
	bb = base.I32_wrap_i64(J)
	an = *(*int32)(unsafe.Add(a, uint32(bb)))
	if an&2048 == 0 {
		goto af
	}
	ao = int32(uint32(an) >> 16)
F:
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cJ = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	if cJ == 0 {
		goto G
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if fo == 0 {
		goto G
	}
	cK = 1
	cN = ao<<(uint(cK)%32) | cK
	cO = R
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + 48
	fr = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fr
	cP = c + 28
	fs = *(*int32)(unsafe.Add(a, uint32(cO)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cQ = *(*int32)(unsafe.Add(a, uint32(fu)+20))
	if cQ != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	fv = Fn6978(m, d, am, f, cP, e)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	if fv != 0 {
		goto g
	}
	x = C
d:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gm
	ax = x
	goto q
Q:
	if dz != -489626271744 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	dA = H & -4294967296
	if dA == -541165879296 {
		goto aj
	}
	if 18446743528248705023 < uint64(H) {
		goto s
	}
	aC = base.F64_reinterpret_i64(H)
	bG = 0
	if base.B2i32(base.F64_ge(aC, float64(-2.147483648e+09)) == bG)|base.B2i32(9218868437227405311 < uint64(H&9223372036854775807))|base.B2i32(base.F64_le(aC, float64(2.147483647e+09)) == bG) != 0 {
		goto s
	}
	aN = base.I32_trunc_sat_f64_s(aC)
	if aN < 0 {
		goto s
	}
	if base.F64_eq(aC, base.F64_convert_i32_s(aN)) != 0 {
		k = aN
		goto H
	}
s:
	if dA != -489626271744 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H))))
	if bH&2048 == 0 {
		goto f
	}
	k = int32(uint32(bH) >> 16)
H:
	K = base.I32_wrap_i64(br)
	dY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(dY) <= uint32(k) {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[9])))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if d1&16 != 0 {
		l = K
		Z = k
		goto I
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if uint32(k) < uint32(bJ) {
		goto ak
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = d2
	Z = k - bJ
I:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if bK&16 == 0 {
		goto al
	}
	aO = bK
am:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aO&64 != 0 {
		goto an
	}
	aP = d5
ao:
	if aO&1024 == 0 {
		goto ap
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aP+Z))))
	bO = ea
aq:
	eb = *(*int32)(unsafe.Add(a, uint32(d0+bO<<2)+uint32(_consts[10])))
	O = eb
t:
	if O == 0 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(O) | -489626271744
	ax = 1
	goto q
aj:
	bF = base.I32_wrap_i64(H)
	if 0 <= bF {
		k = bF
		goto H
	}
	goto f
ak:
	l = bI
	Z = k
	goto I
al:
	m.StepsLeft = b - 1
	d3 = Fn5955(m, l, d)
	a = m.M
	b = m.StepsLeft
	if d3 != 0 {
		d4 = *(*int32)(unsafe.Add(a, uint32(l)))
		aO = d4
		goto am
	}
	O = 0
	goto t
an:
	aP = l + 8
	goto ao
l:
	if j == 0 {
		goto as
	}
	ee = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ee))
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	O = j
	goto t
at:
	m.StepsLeft = b - 1
	ed = Fn3396(m, d, 44)
	a = m.M
	b = m.StepsLeft
	j = ed
	goto l
au:
	m.StepsLeft = b - 1
	ec = Fn3395(m, d, 2, 44, 16, aR)
	a = m.M
	b = m.StepsLeft
	j = ec
	goto l
ap:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+Z<<1))))
	if uint32(aQ) < 256 {
		bO = aQ
		goto aq
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+84))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1312)))
	if d6 == 0 {
		goto at
	}
	aR = L + 1448
	N = *(*int32)(unsafe.Add(a, uint32(d)+80))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	bL = aS + 24
	if uint32(d7) < uint32(bL) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | 2
	d8 = *(*int32)(unsafe.Add(a, uint32(L)+1464))
	bM = d8 + 1
	*(*int32)(unsafe.Add(a, uint32(L)+1464)) = bM
	bN = aS + 8
	if bM != 200 {
		j = bN
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+156))
	*(*int32)(unsafe.Add(a, uint32(L)+1456)) = d9
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = aR
	j = bN
	goto l
as:
	O = 0
	goto t
ar:
	ax = 0
	goto q
c:
	cG = 1
	goto W
a:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eM
	o = c + 28
	ay = *(*int64)(unsafe.Add(a, uint32(g)))
	U = ay & -4294967296
	if U <= -489626271745 {
		goto av
	}
	if U == -485331304448 {
		goto aw
	}
	if U != -489626271744 {
		goto u
	}
	a6 = base.I32_wrap_i64(ay)
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cq&8 == 0 {
		goto ax
	}
	ak = cq
	q = a6
ay:
	if ak&512 == 0 {
		Q = q
		goto m
	}
	if ak&2048 != 0 {
		goto az
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if cr&64 != 0 {
		goto aA
	}
	r = e0
aB:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cr&1024 != 0 {
		goto aC
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	cw = (e3 + 208) & 255
	if uint32(al) < 2 {
		P = cw
		goto v
	}
	cx = cw
	a9 = r + 2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	cy = cx*10 + (e4+208)&255
	cz = a9 + 2
	if uint32(cz) < uint32(r+al<<1) {
		cx = cy
		a9 = cz
		goto aD
	}
	P = cy
v:
	if P < 0 {
		Q = q
		goto m
	}
	cA = P
aE:
	cB = 1
	Q = cA<<(uint(cB)%32) | cB
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
J:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cE = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	if cE != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	fc = Fn6978(m, d, ab, f, o, e)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	if fc != 0 {
		goto c
	}
	goto e
S:
	if ac&8 == 0 {
		goto aH
	}
	y = aU
	ae = ac
aI:
	if ae&512 != 0 {
		goto aJ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(cc)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	cd = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	if cd != 0 {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	eL = Fn7011(m, d, cc, y, e)
	a = m.M
	b = m.StepsLeft
	if eL != 0 {
		goto c
	}
	goto a
R:
	bP = base.I32_wrap_i64(I)
	if 0 <= bP {
		ad = bP
		goto D
	}
	goto a
E:
	bT = 1
	bU = ad<<(uint(bT)%32) | bT
	m.StepsLeft = b - 1
	ek = Fn7011(m, d, aa, bU, e)
	a = m.M
	b = m.StepsLeft
	if ek != 0 {
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = bU
	bW = el
	goto T
aM:
	m.StepsLeft = b - 1
	et = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ab, f, bX, e)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	if et != 0 {
		goto c
	}
	goto e
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if bZ != 0 {
		goto aM
	}
	goto V
aH:
	m.StepsLeft = b - 1
	aV = Fn6706(m, d, aU)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aV)))
	y = aV
	ae = ew
	goto aI
aJ:
	if ae&2048 != 0 {
		goto aN
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b0&64 != 0 {
		goto aO
	}
	n = ex
aP:
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if b0&1024 != 0 {
		goto aQ
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	b5 = (eA + 208) & 255
	if uint32(af) < 2 {
		ag = b5
		goto w
	}
	b6 = b5
	aX = n + 2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	b7 = b6*10 + (eB+208)&255
	b8 = aX + 2
	if uint32(b8) < uint32(n+af<<1) {
		b6 = b7
		aX = b8
		goto aR
	}
	ag = b7
w:
	ah = ag
aS:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(b9)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+20))
	if ca == 0 {
		goto aT
	}
	if ah < 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if eF != 0 {
		goto a
	}
aU:
	cb = 1
	m.StepsLeft = b - 1
	eG = Fn7011(m, d, b9, ah<<(uint(cb)%32)|cb, e)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto a
	}
	goto c
aN:
	ah = int32(uint32(ae) >> 16)
	goto aS
aO:
	n = y + 8
	goto aP
aQ:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	b1 = (ey - 48) & 255
	if uint32(af) < 2 {
		ag = b1
		goto w
	}
	b2 = b1
	aW = n + 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	b3 = b2*10 + (ez-48)&255
	b4 = aW + 1
	if uint32(b4) < uint32(n+af) {
		b2 = b3
		aW = b4
		goto aV
	}
	ag = b3
	goto w
aT:
	if 0 <= ah {
		goto aU
	}
	goto a
aK:
	eK = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if eK != 0 {
		goto a
	}
	goto aL
x:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	goto e
u:
	m.StepsLeft = b - 1
	e5 = Fn6727(m, d, g, o)
	a = m.M
	b = m.StepsLeft
	if e5 != 0 {
		goto J
	}
	goto x
aw:
	Q = base.I32_wrap_i64(ay) | 4
	goto m
aW:
	cC = base.I32_wrap_i64(ay)
	if cC < 0 {
		goto u
	}
	cD = 1
	Q = cC<<(uint(cD)%32) | cD
	goto m
av:
	if U == -541165879296 {
		goto aW
	}
	if U != -498216206336 {
		goto u
	}
	aY = 0
	eN = m.G0
	h = eN - 16
	m.G0 = h
	gq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 52
	eO = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eO
	ce = h + 8
	m.StepsLeft = b - 1
	eP = Fn6869(m, d, 3, ce)
	a = m.M
	b = m.StepsLeft
	if eP == aY {
		B = aY
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bs = az & -4294967296
	if bs != -541165879296 {
		goto aX
	}
	cp = base.I32_wrap_i64(az)
	if cp < 0 {
		goto K
	}
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp<<(uint(a5)%32) | a5
	B = a5
h:
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	m.G0 = h + 16
	if B != 0 {
		goto J
	}
	goto x
K:
	m.StepsLeft = b - 1
	eW = Fn6727(m, d, ce, o)
	a = m.M
	b = m.StepsLeft
	B = eW
	goto h
aY:
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(az) | 4
	B = 1
	goto h
aX:
	if bs == -485331304448 {
		goto aY
	}
	if bs != -489626271744 {
		goto K
	}
	aZ = base.I32_wrap_i64(az)
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cf&8 == 0 {
		goto aZ
	}
	z = cf
	A = aZ
a0:
	if z&512 == 0 {
		a4 = A
		goto L
	}
	if z&2048 != 0 {
		goto a1
	}
	eR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if z&64 != 0 {
		goto a2
	}
	p = eR
a3:
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if z&1024 != 0 {
		goto a4
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ck = (eU + 208) & 255
	if uint32(ai) < 2 {
		aj = ck
		goto y
	}
	cl = ck
	a2 = p + 2
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	cm = cl*10 + (eV+208)&255
	cn = a2 + 2
	if uint32(cn) < uint32(p+ai<<1) {
		cl = cm
		a2 = cn
		goto a5
	}
	a3 = cm
a6:
	if a3 < 0 {
		a4 = A
		goto L
	}
	aj = a3
y:
	co = 1
	a4 = aj<<(uint(co)%32) | co
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	B = 1
	goto h
aZ:
	m.StepsLeft = b - 1
	a0 = Fn6706(m, d, aZ)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		B = aY
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	z = eQ
	A = a0
	goto a0
a1:
	aj = int32(uint32(z) >> 16)
	goto y
a2:
	p = A + 8
	goto a3
a4:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cg = (eS - 48) & 255
	if uint32(ai) < 2 {
		aj = cg
		goto y
	}
	ch = cg
	a1 = p + 1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	ci = ch*10 + (eT-48)&255
	cj = a1 + 1
	if uint32(cj) < uint32(p+ai) {
		ch = ci
		a1 = cj
		goto a7
	}
	a3 = ci
	goto a6
ax:
	m.StepsLeft = b - 1
	a7 = Fn6706(m, d, a6)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto x
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	ak = eZ
	q = a7
	goto ay
az:
	cA = int32(uint32(ak) >> 16)
	goto aE
aA:
	r = q + 8
	goto aB
aC:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cs = (e1 - 48) & 255
	if uint32(al) < 2 {
		P = cs
		goto v
	}
	ct = cs
	a8 = r + 1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cu = ct*10 + (e2-48)&255
	cv = a8 + 1
	if uint32(cv) < uint32(r+al) {
		ct = cu
		a8 = cv
		goto a8
	}
	P = cu
	goto v
a9:
	m.StepsLeft = b - 1
	ff = m.T0[cF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ab, f, o, e)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	if ff != 0 {
		goto c
	}
	goto e
aF:
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if cF != 0 {
		goto a9
	}
	goto aG
g:
	x = 1
	goto d
b:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fR
	t = c + 28
	aA = *(*int64)(unsafe.Add(a, uint32(g)))
	V = aA & -4294967296
	if V <= -489626271745 {
		goto ba
	}
	if V == -485331304448 {
		goto bb
	}
	if V != -489626271744 {
		goto z
	}
	bn = base.I32_wrap_i64(aA)
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	if di&8 == 0 {
		goto bc
	}
	av = di
	v = bn
bd:
	if av&512 == 0 {
		T = v
		goto n
	}
	if av&2048 != 0 {
		goto be
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if dj&64 != 0 {
		goto bf
	}
	w = f5
bg:
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dj&1024 != 0 {
		goto bh
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	do = (f8 + 208) & 255
	if uint32(aw) < 2 {
		S = do
		goto A
	}
	dp = do
	bq = w + 2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	dq = dp*10 + (f9+208)&255
	dr = bq + 2
	if uint32(dr) < uint32(w+aw<<1) {
		dp = dq
		bq = dr
		goto bi
	}
	S = dq
A:
	if S < 0 {
		T = v
		goto n
	}
	ds = S
bj:
	dt = 1
	T = ds<<(uint(dt)%32) | dt
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
M:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	dw = *(*int32)(unsafe.Add(a, uint32(ge)+20))
	if dw != 0 {
		goto bk
	}
bl:
	m.StepsLeft = b - 1
	gf = Fn6978(m, d, am, f, t, e)
	a = m.M
	b = m.StepsLeft
	if gf == 0 {
		goto i
	}
bm:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	x = 1
	goto d
af:
	if an&8 == 0 {
		goto bn
	}
	ap = an
	D = bb
bo:
	if ap&512 != 0 {
		goto bp
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(c4)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	c5 = *(*int32)(unsafe.Add(a, uint32(fO)+20))
	if c5 != 0 {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	fQ = Fn7011(m, d, c4, D, e)
	a = m.M
	b = m.StepsLeft
	if fQ != 0 {
		goto g
	}
	goto b
ae:
	cH = base.I32_wrap_i64(J)
	if 0 <= cH {
		ao = cH
		goto F
	}
	goto b
G:
	cL = 1
	cM = ao<<(uint(cL)%32) | cL
	m.StepsLeft = b - 1
	fp = Fn7011(m, d, R, cM, e)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cN = cM
	cO = fq
	goto ag
bs:
	m.StepsLeft = b - 1
	fy = m.T0[cR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, am, f, cP, e)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	if fy != 0 {
		goto g
	}
	x = C
	goto d
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	if cR != 0 {
		goto bs
	}
	goto ai
bn:
	m.StepsLeft = b - 1
	bc = Fn6706(m, d, bb)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		x = C
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bc)))
	ap = fB
	D = bc
	goto bo
bp:
	if ap&2048 != 0 {
		goto bt
	}
	fC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if cS&64 != 0 {
		goto bu
	}
	s = fC
bv:
	aq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if cS&1024 != 0 {
		goto bw
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	cX = (fF + 208) & 255
	if uint32(aq) < 2 {
		ar = cX
		goto B
	}
	cY = cX
	be = s + 2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	cZ = cY*10 + (fG+208)&255
	c0 = be + 2
	if uint32(c0) < uint32(s+aq<<1) {
		cY = cZ
		be = c0
		goto bx
	}
	ar = cZ
B:
	as = ar
by:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(c1)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	c2 = *(*int32)(unsafe.Add(a, uint32(fJ)+20))
	if c2 == 0 {
		goto bz
	}
	if as < 0 {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if fK != 0 {
		goto b
	}
bA:
	c3 = 1
	m.StepsLeft = b - 1
	fL = Fn7011(m, d, c1, as<<(uint(c3)%32)|c3, e)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		goto b
	}
	goto g
bt:
	as = int32(uint32(ap) >> 16)
	goto by
bu:
	s = D + 8
	goto bv
bw:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	cT = (fD - 48) & 255
	if uint32(aq) < 2 {
		ar = cT
		goto B
	}
	cU = cT
	bd = s + 1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cV = cU*10 + (fE-48)&255
	cW = bd + 1
	if uint32(cW) < uint32(s+aq) {
		cU = cV
		bd = cW
		goto bB
	}
	ar = cV
	goto B
bz:
	if 0 <= as {
		goto bA
	}
	goto b
bq:
	fP = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if fP != 0 {
		goto b
	}
	goto br
i:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	x = C
	goto d
bb:
	T = base.I32_wrap_i64(aA) | 4
	goto n
z:
	m.StepsLeft = b - 1
	ga = Fn6727(m, d, g, t)
	a = m.M
	b = m.StepsLeft
	if ga != 0 {
		goto M
	}
	goto i
bC:
	du = base.I32_wrap_i64(aA)
	if du < 0 {
		goto z
	}
	dv = 1
	T = du<<(uint(dv)%32) | dv
	goto n
ba:
	if V == -541165879296 {
		goto bC
	}
	if V != -498216206336 {
		goto z
	}
	bf = 0
	fS = m.G0
	i = fS - 16
	m.G0 = i
	gr = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 52
	fT = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fT
	c6 = i + 8
	m.StepsLeft = b - 1
	fU = Fn6869(m, d, 3, c6)
	a = m.M
	b = m.StepsLeft
	if fU == bf {
		G = bf
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bt = aB & -4294967296
	if bt != -541165879296 {
		goto bD
	}
	dh = base.I32_wrap_i64(aB)
	if dh < 0 {
		goto N
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh<<(uint(bm)%32) | bm
	G = bm
j:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)))
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	m.G0 = i + 16
	if G != 0 {
		goto M
	}
	goto i
N:
	m.StepsLeft = b - 1
	f1 = Fn6727(m, d, c6, t)
	a = m.M
	b = m.StepsLeft
	G = f1
	goto j
bE:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(aB) | 4
	G = 1
	goto j
bD:
	if bt == -485331304448 {
		goto bE
	}
	if bt != -489626271744 {
		goto N
	}
	bg = base.I32_wrap_i64(aB)
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if c7&8 == 0 {
		goto bF
	}
	E = c7
	F = bg
bG:
	if E&512 == 0 {
		bl = F
		goto O
	}
	if E&2048 != 0 {
		goto bH
	}
	fW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if E&64 != 0 {
		goto bI
	}
	u = fW
bJ:
	at = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if E&1024 != 0 {
		goto bK
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	dc = (fZ + 208) & 255
	if uint32(at) < 2 {
		au = dc
		goto C
	}
	dd = dc
	bj = u + 2
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	de = dd*10 + (f0+208)&255
	df = bj + 2
	if uint32(df) < uint32(u+at<<1) {
		dd = de
		bj = df
		goto bL
	}
	bk = de
bM:
	if bk < 0 {
		bl = F
		goto O
	}
	au = bk
C:
	dg = 1
	bl = au<<(uint(dg)%32) | dg
O:
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	G = 1
	goto j
bF:
	m.StepsLeft = b - 1
	bh = Fn6706(m, d, bg)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		G = bf
		goto j
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bh)))
	E = fV
	F = bh
	goto bG
bH:
	au = int32(uint32(E) >> 16)
	goto C
bI:
	u = F + 8
	goto bJ
bK:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	c8 = (fX - 48) & 255
	if uint32(at) < 2 {
		au = c8
		goto C
	}
	c9 = c8
	bi = u + 1
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	da = c9*10 + (fY-48)&255
	db = bi + 1
	if uint32(db) < uint32(u+at) {
		c9 = da
		bi = db
		goto bN
	}
	bk = da
	goto bM
bc:
	m.StepsLeft = b - 1
	bo = Fn6706(m, d, bn)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto i
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	av = f4
	v = bo
	goto bd
be:
	ds = int32(uint32(av) >> 16)
	goto bj
bf:
	w = v + 8
	goto bg
bh:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	dk = (f6 - 48) & 255
	if uint32(aw) < 2 {
		S = dk
		goto A
	}
	dl = dk
	bp = w + 1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	dm = dl*10 + (f7-48)&255
	dn = bp + 1
	if uint32(dn) < uint32(w+aw) {
		dl = dm
		bp = dn
		goto bO
	}
	S = dm
	goto A
bP:
	m.StepsLeft = b - 1
	gg = m.T0[dx].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, am, f, t, e)
	a = m.M
	b = m.StepsLeft
	if gg != 0 {
		goto bm
	}
	goto i
bk:
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if dx != 0 {
		goto bP
	}
	goto bl
X:
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	gs = *(*int64)(unsafe.Add(a, uint32(dy)+72))
	*(*int64)(unsafe.Add(a, uint32(dy)+72)) = -523986010112
	m.StepsLeft = b
	return gs
}
func Fn6151(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ei, f, ej, e, ek, aV, u, el, em, aW, en, eo, ep, eq, g, aX int32
	var V, er, es, aY, et, eu, ev, ew, ex, ey, ez, eA, eB, H, aZ, a0 int32
	var a1, aG, eC, a2, eD, d, b, a3, eE, eF, a4, eG, a5, eH, eI, eJ int32
	var aH, a6, a7, a8, eK, a9, v, eL, eM, ba, eN, eO, eP, eQ, h, bb int32
	var eR, eS, bc, eT, eU, eV, eW, eX, eY, eZ, e0, e1, I, bd, be, bf int32
	var aI, e2, bg, e3, bh, W, bi, X, Y, e4, e5, bj, bk, bl, bm, w int32
	var e6, e7, bn, e8, e9, fa, fb, i, bo, fc, fd, bp, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, J, bq, br, bs, aJ, fn, bt, fo, bu, Z, bv int32
	var aa, ab, fp, fq, bw, bx, by, bz, x, fr, fs, bA, ft, fu, fv, fw int32
	var j, bB, fx, fy, bC, fz, fA, fB, fC, fD, fE, fF, fG, fH, K, bD int32
	var bE, bF, aK, fI, bG, fJ, bH, ac, bI, ad, ae, fK, fL, bJ, bK, bL int32
	var bM, y, fM, fN, bN, fO, fP, fQ, fR, k, bO, fS, fT, bP, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, L, bQ, bR, bS, aL, f3, bT, f4, bU int32
	var af, bV, ag, ah, f5, f6, bW, bX, bY, bZ, z, f7, f8, b0, f9, ga int32
	var gb, gc, l, b1, gd, ge, b2, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var N, b3, b4, b5, aM, gp, b6, gq, b7, ai, b8, aj, ak, gr, gs, b9 int32
	var ca, cb, cc, A, gt, gu, cd, gv, gw, gx, gy, n, ce, gz, gA, cf int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, O, cg, ch, ci, aN, gK, cj int32
	var gL, ck, al, cl, am, an, gM, gN, cm, cn, co, cp, B, gO, gP, cq int32
	var gQ, gR, gS, gT, o, cr, gU, gV, cs, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, P, ct, cu, cv, aO, g5, cw, g6, cx, ao, cy, ap, aq, cz int32
	var cA, cB, cC, C, g7, g8, cD, g9, ha, hb, hc, p, cE, hd, he, cF int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, Q, cG, cH, cI, aP, ho, cJ int32
	var hp, cK, ar, cL, as, at, cM, cN, cO, cP, D, hq, hr, cQ, hs, ht int32
	var hu, hv, q, cR, hw, hx, cS, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var R, cT, cU, cV, aQ, hH, cW, hI, cX, au, cY, av, aw, hJ, hK, cZ int32
	var c0, c1, c2, E, hL, hM, c3, hN, hO, hP, hQ, r, c4, hR, hS, c5 int32
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, S, c6, c7, c8, aR, h2, c9 int32
	var h3, da, ax, db, ay, az, dc, dd, de, df, F, h4, h5, dg, h6, h7 int32
	var h8, h9, s, dh, ia, ib, di, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var T, dj, dk, dl, aS, im, dm, in, dn, aA, do, aB, aC, dp, dq, dr int32
	var ds, G, io, ip, dt, iq, ir, is, it, t, du, iu, iv, dv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, U, dw, dx, dy, aT, iF, dz, iG, dA int32
	var aD, dB, aE, aF, iH, iI, dC, dD, dE, iJ, aU, iK, iL int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var eb, iM, iN, ec, ed, ee, iO, iP, ef, eg, eh int64
	var iQ, iR float32
	var iS, iT float64
	ei = m.G0
	f = ei - 16
	m.G0 = f
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(ej-8)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ek
	aV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if aV != 0 {
		d = aV
		goto p
	}
	u = 0
	el = *(*int32)(unsafe.Add(a, uint32(e)+12))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el-16))))
	if em&8 != 0 {
		g = u
		goto c
	}
	dF = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if dF&-4294967296 == -515396075520 {
		g = u
		goto c
	}
	aW = base.I32_wrap_i64(dF)
	if aW == 0 {
		g = u
		goto c
	}
	dG = *(*int64)(unsafe.Add(a, uint32(aW+40)))
	if base.B2i32(dG&8 == 0) == 0 {
		goto s
	}
	if dG&16 == 0 {
		g = u
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if en != 0 {
		g = u
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if eo != 0 {
		g = u
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if ep != 0 {
		g = 1
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	g = base.B2i32(eq != 0)
c:
	aX = g
t:
	if aX != 0 {
		goto u
	}
	V = 0
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er-16))))
	if es&8 == V {
		d = V
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	et = *(*int32)(unsafe.Add(a, uint32(aY)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev != 25489056 {
		d = V
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if ew == 0 {
		d = V
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ex)+8))))
	ez = *(*int32)(unsafe.Add(a, uint32(e+32)))
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	H = *(*int32)(unsafe.Add(a, uint32(eB)))
	if base.B2i32(uint32(H) < 25493792)|base.B2i32(25494656 <= uint32(H)) != 0 {
		goto v
	}
	aZ = 25494368
	if uint32(H) < uint32(aZ) {
		goto w
	}
	a0 = aZ
x:
	if uint32(H) < 25494080 {
		goto y
	}
	a1 = a0
z:
	aG = base.I32_div_s(H-a1, int32(24))
	if base.B2i32(14 < uint32(aG))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aG)%32))&1 == 0) != 0 {
		goto A
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[6])))
	a2 = eC
B:
	eD = base.I32_div_u_s(ey-ez, a2)
	d = eD
p:
	m.StepsLeft = c - 1
	b = Fn6330(m, l0, f+12, d)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto C
	}
	aU = 0
r:
	iK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	m.G0 = f + 16
	m.StepsLeft = c
	return aU
a:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if d == 0 {
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = c - 1
	Fn6331(m, eH, b, d)
	a = m.M
	c = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(b)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aH = *(*int32)(unsafe.Add(a, uint32(eJ)))
	a6 = 25494368
	if uint32(aH) < uint32(a6) {
		goto E
	}
	a7 = a6
F:
	if uint32(aH) < 25494080 {
		goto G
	}
	a8 = a7
H:
	eK = base.I32_div_s(aH-a8, int32(24))
	switch eK {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto P
	case 8:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	default:
		goto D
	}
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE-16))))
	if eF&8 != 0 {
		goto q
	}
	dH = *(*int64)(unsafe.Add(a, uint32(a3+16)))
	if dH&-4294967296 == -515396075520 {
		goto q
	}
	a4 = base.I32_wrap_i64(dH)
	if a4 == 0 {
		goto q
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(a4+40))))
	if eG&8 != 0 {
		a5 = 602
		goto U
	}
q:
	a5 = 605
U:
	m.StepsLeft = c - 1
	Fn11038(m, l0, a5, 0, 1)
	a = m.M
	c = m.StepsLeft
	aU = 0
	goto r
s:
	aX = 1
	goto t
A:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a2 = 1
	goto B
w:
	a0 = 25494080
	goto x
y:
	a1 = 25493792
	goto z
b:
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(iJ-16))) = base.I64_extend_i32_u(b) | -498216206336
	aU = 1
	goto r
T:
	ds = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ds != 0 {
		goto V
	}
	G = 0
	io = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io-16))))
	if ip&8 != 0 {
		t = G
		goto d
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if ef&-4294967296 == -515396075520 {
		t = G
		goto d
	}
	dt = base.I32_wrap_i64(ef)
	if dt == 0 {
		t = G
		goto d
	}
	eg = *(*int64)(unsafe.Add(a, uint32(dt+40)))
	if base.B2i32(eg&8 == 0) == 0 {
		goto W
	}
	if eg&16 == 0 {
		t = G
		goto d
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if iq != 0 {
		t = G
		goto d
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ir != 0 {
		t = G
		goto d
	}
	is = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if is != 0 {
		t = 1
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	t = base.B2i32(it != 0)
d:
	du = t
X:
	if du != 0 {
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu-16))))
	if iv&8 == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b+16)))
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if iy != 25489056 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if iz == 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(dv+16)))
	iB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iA)+8))))
	iC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	iD = *(*int32)(unsafe.Add(a, uint32(b)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	U = *(*int32)(unsafe.Add(a, uint32(iE)))
	if base.B2i32(uint32(U) < 25493792)|base.B2i32(25494656 <= uint32(U)) != 0 {
		goto Y
	}
	dw = 25494368
	if uint32(U) < uint32(dw) {
		goto Z
	}
	dx = dw
aa:
	if uint32(U) < 25494080 {
		goto ab
	}
	dy = dx
ac:
	aT = base.I32_div_s(U-dy, int32(24))
	if base.B2i32(14 < uint32(aT))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aT)%32))&1 == 0) != 0 {
		goto ad
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aT<<2)+uint32(_consts[6])))
	dz = iF
ae:
	iG = base.I32_div_u_s(iB-iC, dz)
	dA = iG
af:
	if uint32(dA) < uint32(d) {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eh&-4294967296 != -523986010112 {
		goto ag
	}
	aD = 0
ah:
	dB = aD + d<<1 - 2
	if uint32(dB) <= uint32(aD) {
		goto b
	}
	aE = aD
	aF = dB
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(iI)
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(iH)
	dC = 2
	dD = aE + dC
	dE = aF - dC
	if uint32(dD) < uint32(dE) {
		aE = dD
		aF = dE
		goto ai
	}
	goto b
S:
	df = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if df != 0 {
		goto aj
	}
	F = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4-16))))
	if h5&8 != 0 {
		s = F
		goto e
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if ec&-4294967296 == -515396075520 {
		s = F
		goto e
	}
	dg = base.I32_wrap_i64(ec)
	if dg == 0 {
		s = F
		goto e
	}
	ed = *(*int64)(unsafe.Add(a, uint32(dg+40)))
	if base.B2i32(ed&8 == 0) == 0 {
		goto ak
	}
	if ed&16 == 0 {
		s = F
		goto e
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if h6 != 0 {
		s = F
		goto e
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if h7 != 0 {
		s = F
		goto e
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if h8 != 0 {
		s = 1
		goto e
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	s = base.B2i32(h9 != 0)
e:
	dh = s
al:
	if dh != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ia-16))))
	if ib&8 == 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ic = *(*int32)(unsafe.Add(a, uint32(di)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie != 25489056 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ig == 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(di+16)))
	ii = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ih)+8))))
	ij = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ik = *(*int32)(unsafe.Add(a, uint32(b)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	T = *(*int32)(unsafe.Add(a, uint32(il)))
	if base.B2i32(uint32(T) < 25493792)|base.B2i32(25494656 <= uint32(T)) != 0 {
		goto am
	}
	dj = 25494368
	if uint32(T) < uint32(dj) {
		goto an
	}
	dk = dj
ao:
	if uint32(T) < 25494080 {
		goto ap
	}
	dl = dk
aq:
	aS = base.I32_div_s(T-dl, int32(24))
	if base.B2i32(14 < uint32(aS))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aS)%32))&1 == 0) != 0 {
		goto ar
	}
	im = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[6])))
	dm = im
as:
	in = base.I32_div_u_s(ii-ij, dm)
	dn = in
at:
	if uint32(dn) < uint32(d) {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ee&-4294967296 != -523986010112 {
		goto au
	}
	aA = 0
av:
	do = aA + d<<3 - 8
	if uint32(do) <= uint32(aA) {
		goto b
	}
	aB = aA
	aC = do
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iO = *(*int64)(unsafe.Add(a, uint32(aB)))
	iP = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = iP
	*(*int64)(unsafe.Add(a, uint32(aC))) = iO
	dp = 8
	dq = aB + dp
	dr = aC - dp
	if uint32(dq) < uint32(dr) {
		aB = dq
		aC = dr
		goto aw
	}
	goto b
R:
	c2 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if c2 != 0 {
		goto ax
	}
	E = 0
	hL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL-16))))
	if hM&8 != 0 {
		r = E
		goto f
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if d9&-4294967296 == -515396075520 {
		r = E
		goto f
	}
	c3 = base.I32_wrap_i64(d9)
	if c3 == 0 {
		r = E
		goto f
	}
	ea = *(*int64)(unsafe.Add(a, uint32(c3+40)))
	if base.B2i32(ea&8 == 0) == 0 {
		goto ay
	}
	if ea&16 == 0 {
		r = E
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hN != 0 {
		r = E
		goto f
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if hO != 0 {
		r = E
		goto f
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if hP != 0 {
		r = 1
		goto f
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	r = base.B2i32(hQ != 0)
f:
	c4 = r
az:
	if c4 != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR-16))))
	if hS&8 == 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hT = *(*int32)(unsafe.Add(a, uint32(c5)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	if hV != 25489056 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if hW == 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c5+16)))
	hY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hX)+8))))
	hZ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	S = *(*int32)(unsafe.Add(a, uint32(h1)))
	if base.B2i32(uint32(S) < 25493792)|base.B2i32(25494656 <= uint32(S)) != 0 {
		goto aA
	}
	c6 = 25494368
	if uint32(S) < uint32(c6) {
		goto aB
	}
	c7 = c6
aC:
	if uint32(S) < 25494080 {
		goto aD
	}
	c8 = c7
aE:
	aR = base.I32_div_s(S-c8, int32(24))
	if base.B2i32(14 < uint32(aR))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aR)%32))&1 == 0) != 0 {
		goto aF
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[6])))
	c9 = h2
aG:
	h3 = base.I32_div_u_s(hY-hZ, c9)
	da = h3
aH:
	if uint32(da) < uint32(d) {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eb&-4294967296 != -523986010112 {
		goto aI
	}
	ax = 0
aJ:
	db = ax + d<<3 - 8
	if uint32(db) <= uint32(ax) {
		goto b
	}
	ay = ax
	az = db
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iM = *(*int64)(unsafe.Add(a, uint32(ay)))
	iN = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = iN
	*(*int64)(unsafe.Add(a, uint32(az))) = iM
	dc = 8
	dd = ay + dc
	de = az - dc
	if uint32(dd) < uint32(de) {
		ay = dd
		az = de
		goto aK
	}
	goto b
Q:
	cP = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cP != 0 {
		goto aL
	}
	D = 0
	hq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq-16))))
	if hr&8 != 0 {
		q = D
		goto g
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if d6&-4294967296 == -515396075520 {
		q = D
		goto g
	}
	cQ = base.I32_wrap_i64(d6)
	if cQ == 0 {
		q = D
		goto g
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(cQ+40)))
	if base.B2i32(d7&8 == 0) == 0 {
		goto aM
	}
	if d7&16 == 0 {
		q = D
		goto g
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hs != 0 {
		q = D
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ht != 0 {
		q = D
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if hu != 0 {
		q = 1
		goto g
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	q = base.B2i32(hv != 0)
g:
	cR = q
aN:
	if cR != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw-16))))
	if hx&8 == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hy = *(*int32)(unsafe.Add(a, uint32(cS)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	if hA != 25489056 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if hB == 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cS+16)))
	hD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hC)+8))))
	hE = *(*int32)(unsafe.Add(a, uint32(b+32)))
	hF = *(*int32)(unsafe.Add(a, uint32(b)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	R = *(*int32)(unsafe.Add(a, uint32(hG)))
	if base.B2i32(uint32(R) < 25493792)|base.B2i32(25494656 <= uint32(R)) != 0 {
		goto aO
	}
	cT = 25494368
	if uint32(R) < uint32(cT) {
		goto aP
	}
	cU = cT
aQ:
	if uint32(R) < 25494080 {
		goto aR
	}
	cV = cU
aS:
	aQ = base.I32_div_s(R-cV, int32(24))
	if base.B2i32(14 < uint32(aQ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aQ)%32))&1 == 0) != 0 {
		goto aT
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[6])))
	cW = hH
aU:
	hI = base.I32_div_u_s(hD-hE, cW)
	cX = hI
aV:
	if uint32(cX) < uint32(d) {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if d8&-4294967296 != -523986010112 {
		goto aW
	}
	au = 0
aX:
	cY = au + d - 1
	if uint32(cY) <= uint32(au) {
		goto b
	}
	av = au
	aw = cY
aY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(hK)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(hJ)
	cZ = 1
	c0 = av + cZ
	c1 = aw - cZ
	if uint32(c0) < uint32(c1) {
		av = c0
		aw = c1
		goto aY
	}
	goto b
P:
	cC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cC != 0 {
		goto aZ
	}
	C = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7-16))))
	if g8&8 != 0 {
		p = C
		goto h
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if d3&-4294967296 == -515396075520 {
		p = C
		goto h
	}
	cD = base.I32_wrap_i64(d3)
	if cD == 0 {
		p = C
		goto h
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(cD+40)))
	if base.B2i32(d4&8 == 0) == 0 {
		goto a0
	}
	if d4&16 == 0 {
		p = C
		goto h
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if g9 != 0 {
		p = C
		goto h
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ha != 0 {
		p = C
		goto h
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if hb != 0 {
		p = 1
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	p = base.B2i32(hc != 0)
h:
	cE = p
a1:
	if cE != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd-16))))
	if he&8 == 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hf = *(*int32)(unsafe.Add(a, uint32(cF)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	if hh != 25489056 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if hi == 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cF+16)))
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hj)+8))))
	hl = *(*int32)(unsafe.Add(a, uint32(b+32)))
	hm = *(*int32)(unsafe.Add(a, uint32(b)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	Q = *(*int32)(unsafe.Add(a, uint32(hn)))
	if base.B2i32(uint32(Q) < 25493792)|base.B2i32(25494656 <= uint32(Q)) != 0 {
		goto a2
	}
	cG = 25494368
	if uint32(Q) < uint32(cG) {
		goto a3
	}
	cH = cG
a4:
	if uint32(Q) < 25494080 {
		goto a5
	}
	cI = cH
a6:
	aP = base.I32_div_s(Q-cI, int32(24))
	if base.B2i32(14 < uint32(aP))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aP)%32))&1 == 0) != 0 {
		goto a7
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[6])))
	cJ = ho
a8:
	hp = base.I32_div_u_s(hk-hl, cJ)
	cK = hp
a9:
	if uint32(cK) < uint32(d) {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if d5&-4294967296 != -523986010112 {
		goto ba
	}
	ar = 0
bb:
	cL = ar + d<<3 - 8
	if uint32(cL) <= uint32(ar) {
		goto b
	}
	as = ar
	at = cL
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iS = *(*float64)(unsafe.Add(a, uint32(as)))
	iT = *(*float64)(unsafe.Add(a, uint32(at)))
	*(*float64)(unsafe.Add(a, uint32(as))) = iT
	*(*float64)(unsafe.Add(a, uint32(at))) = iS
	cM = 8
	cN = as + cM
	cO = at - cM
	if uint32(cN) < uint32(cO) {
		as = cN
		at = cO
		goto bc
	}
	goto b
O:
	cp = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cp != 0 {
		goto bd
	}
	B = 0
	gO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO-16))))
	if gP&8 != 0 {
		o = B
		goto i
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if d0&-4294967296 == -515396075520 {
		o = B
		goto i
	}
	cq = base.I32_wrap_i64(d0)
	if cq == 0 {
		o = B
		goto i
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(cq+40)))
	if base.B2i32(d1&8 == 0) == 0 {
		goto be
	}
	if d1&16 == 0 {
		o = B
		goto i
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if gQ != 0 {
		o = B
		goto i
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if gR != 0 {
		o = B
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if gS != 0 {
		o = 1
		goto i
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	o = base.B2i32(gT != 0)
i:
	cr = o
bf:
	if cr != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU-16))))
	if gV&8 == 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gW = *(*int32)(unsafe.Add(a, uint32(cs)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if gY != 25489056 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gZ == 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cs+16)))
	g1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g0)+8))))
	g2 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	P = *(*int32)(unsafe.Add(a, uint32(g4)))
	if base.B2i32(uint32(P) < 25493792)|base.B2i32(25494656 <= uint32(P)) != 0 {
		goto bg
	}
	ct = 25494368
	if uint32(P) < uint32(ct) {
		goto bh
	}
	cu = ct
bi:
	if uint32(P) < 25494080 {
		goto bj
	}
	cv = cu
bk:
	aO = base.I32_div_s(P-cv, int32(24))
	if base.B2i32(14 < uint32(aO))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aO)%32))&1 == 0) != 0 {
		goto bl
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[6])))
	cw = g5
bm:
	g6 = base.I32_div_u_s(g1-g2, cw)
	cx = g6
bn:
	if uint32(cx) < uint32(d) {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if d2&-4294967296 != -523986010112 {
		goto bo
	}
	ao = 0
bp:
	cy = ao + d<<2 - 4
	if uint32(cy) <= uint32(ao) {
		goto b
	}
	ap = ao
	aq = cy
bq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iQ = *(*float32)(unsafe.Add(a, uint32(ap)))
	iR = *(*float32)(unsafe.Add(a, uint32(aq)))
	*(*float32)(unsafe.Add(a, uint32(ap))) = iR
	*(*float32)(unsafe.Add(a, uint32(aq))) = iQ
	cz = 4
	cA = ap + cz
	cB = aq - cz
	if uint32(cA) < uint32(cB) {
		ap = cA
		aq = cB
		goto bq
	}
	goto b
N:
	cc = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if cc != 0 {
		goto br
	}
	A = 0
	gt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt-16))))
	if gu&8 != 0 {
		n = A
		goto j
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dX&-4294967296 == -515396075520 {
		n = A
		goto j
	}
	cd = base.I32_wrap_i64(dX)
	if cd == 0 {
		n = A
		goto j
	}
	dY = *(*int64)(unsafe.Add(a, uint32(cd+40)))
	if base.B2i32(dY&8 == 0) == 0 {
		goto bs
	}
	if dY&16 == 0 {
		n = A
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if gv != 0 {
		n = A
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if gw != 0 {
		n = A
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if gx != 0 {
		n = 1
		goto j
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	n = base.B2i32(gy != 0)
j:
	ce = n
bt:
	if ce != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz-16))))
	if gA&8 == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gB = *(*int32)(unsafe.Add(a, uint32(cf)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if gD != 25489056 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gE == 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cf+16)))
	gG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gF)+8))))
	gH = *(*int32)(unsafe.Add(a, uint32(b+32)))
	gI = *(*int32)(unsafe.Add(a, uint32(b)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	O = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if base.B2i32(uint32(O) < 25493792)|base.B2i32(25494656 <= uint32(O)) != 0 {
		goto bu
	}
	cg = 25494368
	if uint32(O) < uint32(cg) {
		goto bv
	}
	ch = cg
bw:
	if uint32(O) < 25494080 {
		goto bx
	}
	ci = ch
by:
	aN = base.I32_div_s(O-ci, int32(24))
	if base.B2i32(14 < uint32(aN))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aN)%32))&1 == 0) != 0 {
		goto bz
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[6])))
	cj = gK
bA:
	gL = base.I32_div_u_s(gG-gH, cj)
	ck = gL
bB:
	if uint32(ck) < uint32(d) {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dZ&-4294967296 != -523986010112 {
		goto bC
	}
	al = 0
bD:
	cl = al + d<<2 - 4
	if uint32(cl) <= uint32(al) {
		goto b
	}
	am = al
	an = cl
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gM = *(*int32)(unsafe.Add(a, uint32(am)))
	gN = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = gN
	*(*int32)(unsafe.Add(a, uint32(an))) = gM
	cm = 4
	cn = am + cm
	co = an - cm
	if uint32(cn) < uint32(co) {
		am = cn
		an = co
		goto bE
	}
	goto b
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bZ != 0 {
		goto bF
	}
	z = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7-16))))
	if f8&8 != 0 {
		l = z
		goto k
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dU&-4294967296 == -515396075520 {
		l = z
		goto k
	}
	b0 = base.I32_wrap_i64(dU)
	if b0 == 0 {
		l = z
		goto k
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b0+40)))
	if base.B2i32(dV&8 == 0) == 0 {
		goto bG
	}
	if dV&16 == 0 {
		l = z
		goto k
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if f9 != 0 {
		l = z
		goto k
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ga != 0 {
		l = z
		goto k
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if gb != 0 {
		l = 1
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	l = base.B2i32(gc != 0)
k:
	b1 = l
bH:
	if b1 != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd-16))))
	if ge&8 == 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gf = *(*int32)(unsafe.Add(a, uint32(b2)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if gh != 25489056 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gi == 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b2+16)))
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gj)+8))))
	gl = *(*int32)(unsafe.Add(a, uint32(b+32)))
	gm = *(*int32)(unsafe.Add(a, uint32(b)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	N = *(*int32)(unsafe.Add(a, uint32(gn)))
	if base.B2i32(uint32(N) < 25493792)|base.B2i32(25494656 <= uint32(N)) != 0 {
		goto bI
	}
	b3 = 25494368
	if uint32(N) < uint32(b3) {
		goto bJ
	}
	b4 = b3
bK:
	if uint32(N) < 25494080 {
		goto bL
	}
	b5 = b4
bM:
	aM = base.I32_div_s(N-b5, int32(24))
	if base.B2i32(14 < uint32(aM))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aM)%32))&1 == 0) != 0 {
		goto bN
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[6])))
	b6 = gp
bO:
	gq = base.I32_div_u_s(gk-gl, b6)
	b7 = gq
bP:
	if uint32(b7) < uint32(d) {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dW&-4294967296 != -523986010112 {
		goto bQ
	}
	ai = 0
bR:
	b8 = ai + d<<2 - 4
	if uint32(b8) <= uint32(ai) {
		goto b
	}
	aj = ai
	ak = b8
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aj)))
	gs = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = gs
	*(*int32)(unsafe.Add(a, uint32(ak))) = gr
	b9 = 4
	ca = aj + b9
	cb = ak - b9
	if uint32(ca) < uint32(cb) {
		aj = ca
		ak = cb
		goto bS
	}
	goto b
L:
	bM = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bM != 0 {
		goto bT
	}
	y = 0
	fM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM-16))))
	if fN&8 != 0 {
		k = y
		goto l
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dR&-4294967296 == -515396075520 {
		k = y
		goto l
	}
	bN = base.I32_wrap_i64(dR)
	if bN == 0 {
		k = y
		goto l
	}
	dS = *(*int64)(unsafe.Add(a, uint32(bN+40)))
	if base.B2i32(dS&8 == 0) == 0 {
		goto bU
	}
	if dS&16 == 0 {
		k = y
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if fO != 0 {
		k = y
		goto l
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if fP != 0 {
		k = y
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if fQ != 0 {
		k = 1
		goto l
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	k = base.B2i32(fR != 0)
l:
	bO = k
bV:
	if bO != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS-16))))
	if fT&8 == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fU = *(*int32)(unsafe.Add(a, uint32(bP)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if fW != 25489056 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fX == 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bP+16)))
	fZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fY)+8))))
	f0 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	L = *(*int32)(unsafe.Add(a, uint32(f2)))
	if base.B2i32(uint32(L) < 25493792)|base.B2i32(25494656 <= uint32(L)) != 0 {
		goto bW
	}
	bQ = 25494368
	if uint32(L) < uint32(bQ) {
		goto bX
	}
	bR = bQ
bY:
	if uint32(L) < 25494080 {
		goto bZ
	}
	bS = bR
b0:
	aL = base.I32_div_s(L-bS, int32(24))
	if base.B2i32(14 < uint32(aL))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aL)%32))&1 == 0) != 0 {
		goto b1
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[6])))
	bT = f3
b2:
	f4 = base.I32_div_u_s(fZ-f0, bT)
	bU = f4
b3:
	if uint32(bU) < uint32(d) {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dT&-4294967296 != -523986010112 {
		goto b4
	}
	af = 0
b5:
	bV = af + d<<1 - 2
	if uint32(bV) <= uint32(af) {
		goto b
	}
	ag = af
	ah = bV
b6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(f6)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(f5)
	bW = 2
	bX = ag + bW
	bY = ah - bW
	if uint32(bX) < uint32(bY) {
		ag = bX
		ah = bY
		goto b6
	}
	goto b
K:
	bz = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bz != 0 {
		goto b7
	}
	x = 0
	fr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr-16))))
	if fs&8 != 0 {
		j = x
		goto m
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dO&-4294967296 == -515396075520 {
		j = x
		goto m
	}
	bA = base.I32_wrap_i64(dO)
	if bA == 0 {
		j = x
		goto m
	}
	dP = *(*int64)(unsafe.Add(a, uint32(bA+40)))
	if base.B2i32(dP&8 == 0) == 0 {
		goto b8
	}
	if dP&16 == 0 {
		j = x
		goto m
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ft != 0 {
		j = x
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if fu != 0 {
		j = x
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if fv != 0 {
		j = 1
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	j = base.B2i32(fw != 0)
m:
	bB = j
b9:
	if bB != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx-16))))
	if fy&8 == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fz = *(*int32)(unsafe.Add(a, uint32(bC)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if fB != 25489056 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fC == 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	fE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fD)+8))))
	fF = *(*int32)(unsafe.Add(a, uint32(b+32)))
	fG = *(*int32)(unsafe.Add(a, uint32(b)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	K = *(*int32)(unsafe.Add(a, uint32(fH)))
	if base.B2i32(uint32(K) < 25493792)|base.B2i32(25494656 <= uint32(K)) != 0 {
		goto ca
	}
	bD = 25494368
	if uint32(K) < uint32(bD) {
		goto cb
	}
	bE = bD
cc:
	if uint32(K) < 25494080 {
		goto cd
	}
	bF = bE
ce:
	aK = base.I32_div_s(K-bF, int32(24))
	if base.B2i32(14 < uint32(aK))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aK)%32))&1 == 0) != 0 {
		goto cf
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[6])))
	bG = fI
cg:
	fJ = base.I32_div_u_s(fE-fF, bG)
	bH = fJ
ch:
	if uint32(bH) < uint32(d) {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dQ&-4294967296 != -523986010112 {
		goto ci
	}
	ac = 0
cj:
	bI = ac + d<<1 - 2
	if uint32(bI) <= uint32(ac) {
		goto b
	}
	ad = ac
	ae = bI
ck:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(fL)
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(fK)
	bJ = 2
	bK = ad + bJ
	bL = ae - bJ
	if uint32(bK) < uint32(bL) {
		ad = bK
		ae = bL
		goto ck
	}
	goto b
J:
	bm = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bm != 0 {
		goto cl
	}
	w = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6-16))))
	if e7&8 != 0 {
		i = w
		goto n
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dL&-4294967296 == -515396075520 {
		i = w
		goto n
	}
	bn = base.I32_wrap_i64(dL)
	if bn == 0 {
		i = w
		goto n
	}
	dM = *(*int64)(unsafe.Add(a, uint32(bn+40)))
	if base.B2i32(dM&8 == 0) == 0 {
		goto cm
	}
	if dM&16 == 0 {
		i = w
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if e8 != 0 {
		i = w
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if e9 != 0 {
		i = w
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if fa != 0 {
		i = 1
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	i = base.B2i32(fb != 0)
n:
	bo = i
cn:
	if bo != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc-16))))
	if fd&8 == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fe = *(*int32)(unsafe.Add(a, uint32(bp)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg != 25489056 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fh == 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bp+16)))
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fi)+8))))
	fk = *(*int32)(unsafe.Add(a, uint32(b+32)))
	fl = *(*int32)(unsafe.Add(a, uint32(b)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	J = *(*int32)(unsafe.Add(a, uint32(fm)))
	if base.B2i32(uint32(J) < 25493792)|base.B2i32(25494656 <= uint32(J)) != 0 {
		goto co
	}
	bq = 25494368
	if uint32(J) < uint32(bq) {
		goto cp
	}
	br = bq
cq:
	if uint32(J) < 25494080 {
		goto cr
	}
	bs = br
cs:
	aJ = base.I32_div_s(J-bs, int32(24))
	if base.B2i32(14 < uint32(aJ))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aJ)%32))&1 == 0) != 0 {
		goto ct
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[6])))
	bt = fn
cu:
	fo = base.I32_div_u_s(fj-fk, bt)
	bu = fo
cv:
	if uint32(bu) < uint32(d) {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dN&-4294967296 != -523986010112 {
		goto cw
	}
	Z = 0
cx:
	bv = Z + d - 1
	if uint32(bv) <= uint32(Z) {
		goto b
	}
	aa = Z
	ab = bv
cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(fq)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(fp)
	bw = 1
	bx = aa + bw
	by = ab - bw
	if uint32(bx) < uint32(by) {
		aa = bx
		ab = by
		goto cy
	}
	goto b
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if a9 != 0 {
		goto cz
	}
	v = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL-16))))
	if eM&8 != 0 {
		h = v
		goto o
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if dI&-4294967296 == -515396075520 {
		h = v
		goto o
	}
	ba = base.I32_wrap_i64(dI)
	if ba == 0 {
		h = v
		goto o
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(ba+40)))
	if base.B2i32(dJ&8 == 0) == 0 {
		goto cA
	}
	if dJ&16 == 0 {
		h = v
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if eN != 0 {
		h = v
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if eO != 0 {
		h = v
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if eP != 0 {
		h = 1
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	h = base.B2i32(eQ != 0)
o:
	bb = h
cB:
	if bb != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR-16))))
	if eS&8 == 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	eT = *(*int32)(unsafe.Add(a, uint32(bc)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV != 25489056 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if eW == 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bc+16)))
	eY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eX)+8))))
	eZ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	I = *(*int32)(unsafe.Add(a, uint32(e1)))
	if base.B2i32(uint32(I) < 25493792)|base.B2i32(25494656 <= uint32(I)) != 0 {
		goto cC
	}
	bd = 25494368
	if uint32(I) < uint32(bd) {
		goto cD
	}
	be = bd
cE:
	if uint32(I) < 25494080 {
		goto cF
	}
	bf = be
cG:
	aI = base.I32_div_s(I-bf, int32(24))
	if base.B2i32(14 < uint32(aI))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aI)%32))&1 == 0) != 0 {
		goto cH
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[6])))
	bg = e2
cI:
	e3 = base.I32_div_u_s(eY-eZ, bg)
	bh = e3
cJ:
	if uint32(bh) < uint32(d) {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if dK&-4294967296 != -523986010112 {
		goto cK
	}
	W = 0
cL:
	bi = W + d - 1
	if uint32(bi) <= uint32(W) {
		goto b
	}
	X = W
	Y = bi
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(e4)
	bj = 1
	bk = X + bj
	bl = Y - bj
	if uint32(bk) < uint32(bl) {
		X = bk
		Y = bl
		goto cM
	}
	goto b
E:
	a7 = 25494080
	goto F
G:
	a8 = 25493792
	goto H
cz:
	bh = a9
	goto cJ
cA:
	bb = 1
	goto cB
cH:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	bg = 1
	goto cI
cD:
	be = 25494080
	goto cE
cF:
	bf = 25493792
	goto cG
cK:
	W = base.I32_wrap_i64(dK)
	goto cL
cl:
	bu = bm
	goto cv
cm:
	bo = 1
	goto cn
ct:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
co:
	bt = 1
	goto cu
cp:
	br = 25494080
	goto cq
cr:
	bs = 25493792
	goto cs
cw:
	Z = base.I32_wrap_i64(dN)
	goto cx
b7:
	bH = bz
	goto ch
b8:
	bB = 1
	goto b9
cf:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	bG = 1
	goto cg
cb:
	bE = 25494080
	goto cc
cd:
	bF = 25493792
	goto ce
ci:
	ac = base.I32_wrap_i64(dQ)
	goto cj
bT:
	bU = bM
	goto b3
bU:
	bO = 1
	goto bV
b1:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	bT = 1
	goto b2
bX:
	bR = 25494080
	goto bY
bZ:
	bS = 25493792
	goto b0
b4:
	af = base.I32_wrap_i64(dT)
	goto b5
bF:
	b7 = bZ
	goto bP
bG:
	b1 = 1
	goto bH
bN:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	b6 = 1
	goto bO
bJ:
	b4 = 25494080
	goto bK
bL:
	b5 = 25493792
	goto bM
bQ:
	ai = base.I32_wrap_i64(dW)
	goto bR
br:
	ck = cc
	goto bB
bs:
	ce = 1
	goto bt
bz:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cj = 1
	goto bA
bv:
	ch = 25494080
	goto bw
bx:
	ci = 25493792
	goto by
bC:
	al = base.I32_wrap_i64(dZ)
	goto bD
bd:
	cx = cp
	goto bn
be:
	cr = 1
	goto bf
bl:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cw = 1
	goto bm
bh:
	cu = 25494080
	goto bi
bj:
	cv = 25493792
	goto bk
bo:
	ao = base.I32_wrap_i64(d2)
	goto bp
aZ:
	cK = cC
	goto a9
a0:
	cE = 1
	goto a1
a7:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	cJ = 1
	goto a8
a3:
	cH = 25494080
	goto a4
a5:
	cI = 25493792
	goto a6
ba:
	ar = base.I32_wrap_i64(d5)
	goto bb
aL:
	cX = cP
	goto aV
aM:
	cR = 1
	goto aN
aT:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	cW = 1
	goto aU
aP:
	cU = 25494080
	goto aQ
aR:
	cV = 25493792
	goto aS
aW:
	au = base.I32_wrap_i64(d8)
	goto aX
ax:
	da = c2
	goto aH
ay:
	c4 = 1
	goto az
aF:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	c9 = 1
	goto aG
aB:
	c7 = 25494080
	goto aC
aD:
	c8 = 25493792
	goto aE
aI:
	ax = base.I32_wrap_i64(eb)
	goto aJ
aj:
	dn = df
	goto at
ak:
	dh = 1
	goto al
ar:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dm = 1
	goto as
an:
	dk = 25494080
	goto ao
ap:
	dl = 25493792
	goto aq
au:
	aA = base.I32_wrap_i64(ee)
	goto av
V:
	dA = ds
	goto af
W:
	du = 1
	goto X
ad:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dz = 1
	goto ae
Z:
	dx = 25494080
	goto aa
ab:
	dy = 25493792
	goto ac
ag:
	aD = base.I32_wrap_i64(eh)
	goto ah
}
func Fn6531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var c4, b, c5, av, aw, ax, bf, c6, d, c7, c8, c9, da, db, dc, dd int32
	var de, bg, df, bh, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var g, ay, ds, dt, az, aA, y, bi, du, bj, dv, dw, bk, dx, dy, dz int32
	var dA, dB, bl, dC, bm, Q, dD, dE, dF, bn, bo, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, bp, bq, dO, dP, dQ, br, dR, bs, bt, bu, dS, dT, dU int32
	var bv, bw, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bx, d5, d6, d7 int32
	var d8, d9, ea, eb, k, by, aB, ec, ed, ee, ef, eg, eh, aC, bz, aD int32
	var ei, ej, ek, aE, el, em, R, en, eo, bA, ep, A, eq, er, bB, es int32
	var et, eu, l, bC, aF, ev, ew, ex, ey, ez, eA, aG, bD, aH, eB, eC int32
	var eD, aI, eE, eF, S, eG, eH, bE, eI, B, eJ, eK, bF, eL, eM, eN int32
	var bG, eO, e, eP, eQ, eR, eS, eT, eU, eV, eW, bH, eX, bI, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, h, aJ, fa, bJ, bK, fb int32
	var r, aK, bL, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aL, bM, aM int32
	var fm, fn, fo, aN, fp, fq, T, fr, fs, bN, ft, C, fu, bO, fv, i int32
	var n, fw, U, aO, V, bP, fx, fy, bQ, bR, bS, W, fz, bT, bU, s int32
	var fA, D, E, f, aP, X, bV, fB, fC, fD, bW, bX, aQ, aR, bY, bZ int32
	var Y, b0, aS, b1, aT, Z, fE, aa, F, b2, b3, fF, b4, fG, fH, fI int32
	var fJ, fK, fL, aU, b5, aV, fM, fN, fO, aW, fP, fQ, ab, fR, fS, b6 int32
	var fT, G, fU, fV, b7, fW, aX, b8, b9, H, I, ca, fX, fY, cb, fZ int32
	var cc, J, aY, cd, ce, cf, cg, aZ, ch, ci, ac, ad, cj, f0, j, ae int32
	var f1, K, a0, ck, f2, f3, f4, cl, f5, f6, f7, f8, f9, a1, cm, a2 int32
	var ga, gb, gc, a3, gd, ge, af, gf, gg, cn, gh, t, co, gi, gj, gk int32
	var ag, cp, cq, cr, cs, gl, gm, ct, gn, a4, gp, a5, cu, cv, ah, ai int32
	var aj, ak, gq, gr, gs, cw, gt, gu, gv, al, am, gw, o, gx, gy, an int32
	var L, gz, gA, a6, gB, gC, cx, gD, cy, ao, ap, u, v, a7, cz, aq int32
	var gE, cA, gF, cB, cC, cD, gG, N, cE, gH, gI, cF, gJ, gK, a8, cG int32
	var cH, a9, gL, gM, gN, ar, gO, gP, gQ, cI, ba, gR, cJ, gS, gT, gU int32
	var cK, cL, bb, cM, gV, gW, gX, gY, gZ, g0, g1, g2, cN, g3, g4, cO int32
	var cP, cQ, cR, g5, g6, as, g7, g8, g9, ha, hb, hc, hd, he, hf, cS int32
	var hg, hh, cT, hi, hj int32
	var cU, cV, bc, hk, p, w, hl, cW, hm, at, cX, bd, hn, q, x, cY int64
	var cZ, z, be, ho, O, c0, c1, hp, hq, P int64
	var au, c2, c3 float64
	_, _, _ = er, eK, gL
	c4 = m.G0
	b = c4 - 512
	m.G0 = b
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 468
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = 0
	av = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = c5
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ax) <= uint32(l2) {
		az = aw
		aA = ax
		goto v
	}
	bf = aw + l2<<3
	cU = *(*int64)(unsafe.Add(a, uint32(bf)))
	cV = cU & -4294967296
	if cV == -523986010112 {
		az = aw
		aA = ax
		goto v
	}
	if cV == -489626271744 {
		goto H
	}
	c6 = m.G0
	d = c6 - 16
	m.G0 = d
	bc = *(*int64)(unsafe.Add(a, uint32(bf)))
	if bc&-4294967296 == -498216206336 {
		goto I
	}
	p = bc
J:
	w = p & -4294967296
	if w != -541165879296 {
		goto K
	}
	m.StepsLeft = c - 1
	db = Fn1778(m, l0, base.I32_wrap_i64(p), 0)
	a = m.M
	c = m.StepsLeft
	g = db
a:
	m.G0 = d + 16
	ay = g
L:
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ay
	if ay == 0 {
		goto M
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = ds
	aA = dt
v:
	y = l2 + 1
	if uint32(aA) <= uint32(y) {
		goto N
	}
	bi = az + y<<3
O:
	hl = int64(*(*uint32)(unsafe.Add(a, uint32(bi)+4)))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 432 | 4
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 25489324
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = du
	bj = base.B2i32(l3 != 6) & base.B2i32(hl<<32 == -498216206336)
	if bj != 0 {
		goto P
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+296))
	m.StepsLeft = c - 1
	l = Fn6592(m, b+24, l0, eu)
	a = m.M
	c = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bC == 0 {
		goto k
	}
	aF = bC
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aF == 2 {
		goto R
	}
S:
	if aF == 1 {
		goto T
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if ey == 0 {
		goto U
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bD = aG & 3
	if 2 <= uint32(bD) {
		goto V
	}
	aI = aG & -4
	eE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)))))
	if eE&1 != 0 {
		goto W
	}
	S = aI
X:
	eG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if eG&1 != 0 {
		goto Y
	}
	bE = S
Z:
	eI = *(*int32)(unsafe.Add(a, uint32(bE+32)))
	B = eI
d:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	if eJ&8 == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	eK = Fn6593(m, l)
	a = m.M
	c = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bF != 0 {
		aF = bF
		goto Q
	}
k:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 420
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(eM) <= uint32(y) {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = eN + y<<3
	at = *(*int64)(unsafe.Add(a, uint32(bG)))
	if uint64(at) < 18446743536838639616 {
		goto w
	}
	cX = at & -4294967296
	if cX == -515396075520 {
		goto w
	}
	if cX == -489626271744 {
		goto aa
	}
	if at&-17179869184 != -532575944704 {
		goto l
	}
w:
	eO = m.G0
	e = eO - 16
	m.G0 = e
	bd = *(*int64)(unsafe.Add(a, uint32(bG)))
	if bd&-4294967296 == -498216206336 {
		goto ab
	}
	q = bd
ac:
	x = q & -4294967296
	if x != -541165879296 {
		goto ad
	}
	m.StepsLeft = c - 1
	eT = Fn1778(m, l0, base.I32_wrap_i64(q), 0)
	a = m.M
	c = m.StepsLeft
	h = eT
b:
	m.G0 = e + 16
	aJ = h
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aJ
	if aJ != 0 {
		goto af
	}
	as = 0
m:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25432296
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	if 3 <= uint32(g9) {
		goto ag
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	cS = as
ah:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+436))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	cT = cS
ai:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+468))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	m.G0 = b + 512
	m.StepsLeft = c
	return cT
H:
	ay = base.I32_wrap_i64(cU)
	goto L
aj:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[11])))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+1300))
	g = dr
	goto a
ak:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	g = 0
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c7
	m.StepsLeft = c - 1
	c8 = Fn6869(m, l0, 3, d+8)
	a = m.M
	c = m.StepsLeft
	if c8 == 0 {
		goto ak
	}
	hk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	p = hk
	goto J
al:
	if uint64(p) <= 18446743528248705023 {
		goto am
	}
	if w <= -493921239041 {
		goto an
	}
	if w != -493921239040 {
		goto ao
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dg
	m.StepsLeft = c - 1
	dh = Fn5390(m, l0, d+8, 10)
	a = m.M
	c = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	g = dh
	goto a
K:
	if w != -489626271744 {
		goto al
	}
	g = base.I32_wrap_i64(p)
	goto a
am:
	m.StepsLeft = c - 1
	dc = Fn1790(m, l0, base.F64_reinterpret_i64(p), 10)
	a = m.M
	c = m.StepsLeft
	g = dc
	goto a
x:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[11])))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+2112))
	g = dm
	goto a
an:
	if w == -532575944704 {
		goto aj
	}
	if w != -515396075520 {
		goto x
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[11])))
	if base.I32_wrap_i64(p) != 0 {
		goto ap
	}
	bg = 544
aq:
	df = *(*int32)(unsafe.Add(a, uint32(de+bg)))
	g = df
	goto a
ap:
	bg = 1876
	goto aq
ao:
	if w != -485331304448 {
		goto x
	}
	bh = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, bh)
	a = m.M
	c = m.StepsLeft
	g = bh
	goto a
M:
	cT = 0
	goto ai
N:
	bi = 8637704
	goto O
n:
	he = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(he))) = hf
	cS = 0
	goto ah
y:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+480))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd
	goto n
ag:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+56)))
	cw = *(*int32)(unsafe.Add(a, uint32(gs)+96))
	if cw == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = -523986010112
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[11])))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+1700))
	al = b + 480
	am = 0
	gw = m.G0
	o = gw - 16
	m.G0 = o
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(am)
	m.StepsLeft = c - 1
	gx = Fn6859(m, l0, cw, gv, o+12, o)
	a = m.M
	c = m.StepsLeft
	if gx == am {
		ao = am
		goto o
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if gy == 0 {
		goto au
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(o)))
	an = base.I32_wrap_i64(c1)
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	switch base.I32_wrap_i64(int64(uint64(c1)>>32))&255 - 3 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	if an&24 != 0 {
		ao = am
		goto o
	}
	a6 = int32(uint32(an) >> 8)
	gB = *(*int32)(unsafe.Add(a, uint32(L)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	cx = int32(uint32(gC)>>6) & 31
	if uint32(a6) < uint32(cx) {
		goto ax
	}
	gD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cy = gD + (a6-cx)<<3
ay:
	hq = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(al))) = hq
z:
	ao = 1
o:
	m.G0 = o + 16
	if ao == 0 {
		goto az
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+480))
	if P&-4294967296 == -523986010112 {
		goto aA
	}
	ap = 0
	if 18446743536838639615 < uint64(P) {
		u = ap
		v = ap
		goto c
	}
	if uint64(P) < 18446743528248705024 {
		goto aB
	}
	au = base.F64_convert_i32_s(base.I32_wrap_i64(P))
aC:
	if base.F64_ge(au, float64(0)) == 0 {
		u = ap
		v = 0
		goto c
	}
	c2 = float64(128)
	if base.F64_gt(au, c2) != 0 {
		goto aD
	}
	c3 = au
aE:
	u = ap
	v = base.I32_trunc_sat_f64_u(c3)
c:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	cz = 12
	aq = l0 + cz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cA = b + cz
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gE
	if u|base.B2i32(v == a7) == a7 {
		goto aF
	}
aG:
	cL = 0
	m.StepsLeft = c - 1
	bb = Fn6532(m, l0, l3, b+20, ak, ai, ah, aj, cL, b+476, b+448, l4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bb
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 500
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cM
	if base.B2i32(bb == cL)|(u^1) != 0 {
		goto aH
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[11])))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+1696))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gY
	m.StepsLeft = c - 1
	gZ = Fn6838(m, l0, b+508, b+488, 8637704, 1)
	a = m.M
	c = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if gZ != 0 {
		goto aI
	}
	cN = 0
aJ:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	cO = g3
	cP = cN
	cQ = g4
aK:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cO
	cR = cP
aL:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6
	as = cR
	goto m
p:
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cj
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f0 == 0 {
		goto aM
	}
	j = b + 24
	ae = b + 480
	f1 = m.G0
	K = f1 - 16
	m.G0 = K
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ck = 1
	if uint32(a0-ck) <= uint32(ck) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ca = l2 + 2
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(fX) <= uint32(ca) {
		ac = H
		ad = I
		goto p
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = fY + ca<<3
	z = *(*int64)(unsafe.Add(a, uint32(cb)))
	be = z & -4294967296
	if 18446743536838639616 <= uint64(z) {
		goto aR
	}
	if be == -541165879296 {
		goto aS
	}
	if uint64(z) < 18446743528248705024 {
		O = z
		goto aT
	}
B:
	m.StepsLeft = c - 1
	fZ = Fn1672(m, l0, cb, b+480)
	a = m.M
	c = m.StepsLeft
	if fZ == 0 {
		goto aU
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+480))
	O = ho
aT:
	cc = 0
	J = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if base.B2i32(uint32(J) < 1023)|base.B2i32(1106 < uint32(J)) == cc {
		goto aV
	}
	ci = cc
aW:
	ah = ci
	ai = H
	aj = 1
	ak = I
	goto e
l:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	bK = 0
	fb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fb != 0 {
		goto aX
	}
	aX = bK
	b8 = bJ
aY:
	if b8 == 0 {
		as = bK
		goto m
	}
	b9 = b + 428
	if bj != 0 {
		ac = aX
		ad = b9
		goto p
	}
	H = aX
	I = b9
	goto A
aZ:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dv) <= uint32(y) {
		goto aZ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(dw+y<<3)))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l0 + 12
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 420
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dx
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[11])))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+172))
	bl = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dC
	bm = b + 32
	Q = b + 428
	dD = *(*int32)(unsafe.Add(a, uint32(bk)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bn = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if bn != 0 {
		goto a0
	}
a1:
	m.StepsLeft = c - 1
	dG = Fn7006(m, l0, Q, bm, b+12)
	a = m.M
	c = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	if dG == 0 {
		goto n
	}
a2:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if dM == 1 {
		goto a3
	}
a4:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+296))
	m.StepsLeft = c - 1
	k = Fn6592(m, b+24, l0, eb)
	a = m.M
	c = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if by == 0 {
		goto q
	}
	aB = by
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aB == 2 {
		goto a6
	}
a7:
	if aB == 1 {
		goto a8
	}
	ef = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if ef == 0 {
		goto a9
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bz = aC & 3
	if 2 <= uint32(bz) {
		goto ba
	}
	aE = aC & -4
	el = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	if el&1 != 0 {
		goto bb
	}
	R = aE
bc:
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if en&1 != 0 {
		goto bd
	}
	bA = R
be:
	ep = *(*int32)(unsafe.Add(a, uint32(bA+32)))
	A = ep
f:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+40)))
	if eq&8 == 0 {
		goto q
	}
	m.StepsLeft = c - 1
	er = Fn6593(m, k)
	a = m.M
	c = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bB != 0 {
		aB = bB
		goto a5
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = av
	es = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 420
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = es
	goto l
bf:
	m.StepsLeft = c - 1
	dJ = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, Q, bm, b+12)
	a = m.M
	c = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	if dJ == 0 {
		goto n
	}
	goto a2
a0:
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if bo != 0 {
		goto bf
	}
	goto a1
a3:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bp = b + 480
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = -523986010112
	bq = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[11])))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+172))
	br = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(br) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 500
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dR
	bs = b + 508
	bt = b + 32
	bu = b + 488
	dS = *(*int32)(unsafe.Add(a, uint32(br)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bv = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	if bv != 0 {
		goto bg
	}
bh:
	m.StepsLeft = c - 1
	dV = Fn6978(m, l0, Q, bt, bs, bu)
	a = m.M
	c = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(b)+500))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	if dV == 0 {
		goto y
	}
bi:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+457)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bx
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(d5)
	hm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hm
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	goto a4
bj:
	m.StepsLeft = c - 1
	d0 = m.T0[bw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, Q, bt, bs, bu)
	a = m.M
	c = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	if d0 == 0 {
		goto y
	}
	goto bi
bg:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if bw != 0 {
		goto bj
	}
	goto bh
bk:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ec = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if ec == 2 {
		goto q
	}
	goto a7
a8:
	ed = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	A = ee
	goto f
a9:
	eg = *(*int32)(unsafe.Add(a, uint32(k)+360))
	A = eg
	goto f
ba:
	if bz == 3 {
		goto bk
	}
	aD = aC & -4
	ei = 0
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	if ej&1 == ei {
		A = aD
		goto f
	}
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	A = ek & -8
	goto f
bb:
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)))))
	R = em & -8
	goto bc
bd:
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	bA = eo & -8
	goto be
bl:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ev = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if ev == 2 {
		goto k
	}
	goto S
T:
	ew = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	B = ex
	goto d
U:
	ez = *(*int32)(unsafe.Add(a, uint32(l)+360))
	B = ez
	goto d
V:
	if bD == 3 {
		goto bl
	}
	aH = aG & -4
	eB = 0
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	if eC&1 == eB {
		B = aH
		goto d
	}
	eD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	B = eD & -8
	goto d
W:
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)))))
	S = eF & -8
	goto X
Y:
	eH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	bE = eH & -8
	goto Z
aa:
	aJ = base.I32_wrap_i64(at)
	goto ae
bm:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[11])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+1300))
	h = e9
	goto b
bn:
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6
	h = 0
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eP
	m.StepsLeft = c - 1
	eQ = Fn6869(m, l0, 3, e+8)
	a = m.M
	c = m.StepsLeft
	if eQ == 0 {
		goto bn
	}
	hn = *(*int64)(unsafe.Add(a, uint32(e)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	q = hn
	goto ac
bo:
	if uint64(q) <= 18446743528248705023 {
		goto bp
	}
	if x <= -493921239041 {
		goto bq
	}
	if x != -493921239040 {
		goto br
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eY
	m.StepsLeft = c - 1
	eZ = Fn5390(m, l0, e+8, 10)
	a = m.M
	c = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(e)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	h = eZ
	goto b
ad:
	if x != -489626271744 {
		goto bo
	}
	h = base.I32_wrap_i64(q)
	goto b
bp:
	m.StepsLeft = c - 1
	eU = Fn1790(m, l0, base.F64_reinterpret_i64(q), 10)
	a = m.M
	c = m.StepsLeft
	h = eU
	goto b
C:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[11])))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+2112))
	h = e4
	goto b
bq:
	if x == -532575944704 {
		goto bm
	}
	if x != -515396075520 {
		goto C
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[11])))
	if base.I32_wrap_i64(q) != 0 {
		goto bs
	}
	bH = 544
bt:
	eX = *(*int32)(unsafe.Add(a, uint32(eW+bH)))
	h = eX
	goto b
bs:
	bH = 1876
	goto bt
br:
	if x != -485331304448 {
		goto C
	}
	bI = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, bI)
	a = m.M
	c = m.StepsLeft
	h = bI
	goto b
af:
	H = 0
	I = b + 428
	goto A
aX:
	r = b + 24
	aK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bL = 1
	if uint32(aK-bL) <= uint32(bL) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if i != 0 {
		goto bv
	}
bw:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b4 == 2 {
		goto bx
	}
by:
	if b4 == 1 {
		goto bz
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fJ == 0 {
		goto bA
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	b5 = aU & 3
	if 2 <= uint32(b5) {
		goto bB
	}
	aW = aU & -4
	fP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)))))
	if fP&1 != 0 {
		goto bC
	}
	ab = aW
bD:
	fR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	if fR&1 != 0 {
		goto bE
	}
	b6 = ab
bF:
	fT = *(*int32)(unsafe.Add(a, uint32(b6+32)))
	G = fT
g:
	fU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cZ = *(*int64)(unsafe.Add(a, uint32(fU+24)))
	if cZ&-4294967296 == -523986010112 {
		goto aO
	}
	fV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cZ))+4))
	b7 = fV
bG:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+428))
	aX = b7
	b8 = fW
	goto aY
bH:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	fv = *(*int32)(unsafe.Add(a, uint32(bO)))
	i = fv
	goto r
bu:
	if aK != 2 {
		goto bK
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)+108))
	if fc == 2 {
		fd = *(*int32)(unsafe.Add(a, uint32(r)+60))
		fe = *(*int32)(unsafe.Add(a, uint32(fd)+288))
		ff = *(*int32)(unsafe.Add(a, uint32(fe)+4))
		fg = *(*int32)(unsafe.Add(a, uint32(ff)+8))
		i = fg
		goto r
	}
bK:
	if aK == 1 {
		goto bL
	}
	fj = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if fj == 0 {
		goto bM
	}
	fl = *(*int32)(unsafe.Add(a, uint32(r)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	bM = aL & 3
	if 2 <= uint32(bM) {
		goto bN
	}
	aN = aL & -4
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	if fp&1 != 0 {
		goto bO
	}
	T = aN
bP:
	fr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if fr&1 != 0 {
		goto bQ
	}
	bN = T
bR:
	ft = *(*int32)(unsafe.Add(a, uint32(bN+32)))
	C = ft
h:
	fu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cY = *(*int64)(unsafe.Add(a, uint32(fu+24)))
	if cY&-4294967296 == -523986010112 {
		goto bH
	}
	bO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cY))+60))
	if bO != 0 {
		goto bJ
	}
	i = 0
	goto r
bL:
	fh = *(*int32)(unsafe.Add(a, uint32(r)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	C = fi
	goto h
bM:
	fk = *(*int32)(unsafe.Add(a, uint32(r)+360))
	C = fk
	goto h
bN:
	if bM == 3 {
		goto bI
	}
	aM = aL & -4
	fm = 0
	fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	if fn&1 == fm {
		C = aM
		goto h
	}
	fo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	C = fo & -8
	goto h
bO:
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	T = fq & -8
	goto bP
bQ:
	fs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	bN = fs & -8
	goto bR
bv:
	m.StepsLeft = c - 1
	n = Fn1018(m, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = i + n
	fw = m.G0
	U = fw - 16
	m.G0 = U
	aO = n & 2147483632
	if aO != 0 {
		goto bS
	}
bT:
	bR = n & 15
	if bR == 0 {
		s = n
		goto s
	}
	bS = bR
	W = aO
bU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fz = int32(*(*int8)(unsafe.Add(a, uint32(i+W))))
	if fz < 0 {
		goto bV
	}
	bT = 1
	bU = bS - bT
	if bU != 0 {
		bS = bU
		W = W + bT
		goto bU
	}
	s = n
s:
	m.G0 = U + 16
	if s != n {
		goto bW
	}
	b3 = 0
bX:
	m.StepsLeft = c - 1
	fF = Fn5985(m, l0, b+480, b3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fF
	goto bw
bS:
	V = 0
bY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = i + V
	m.StepsLeft = c - 1
	fx = Fn311(m, bP)
	a = m.M
	c = m.StepsLeft
	if fx == 0 {
		goto bZ
	}
	bQ = V + 16
	if aO != bQ {
		V = bQ
		goto bY
	}
	goto bT
bZ:
	m.StepsLeft = c - 1
	Fn312(m, U+8, bP)
	a = m.M
	c = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	s = fy + V
	goto s
bV:
	s = W
	goto s
bW:
	if uint32(n) < uint32(s) {
		goto aQ
	}
	fA = m.G0
	D = fA - 16
	m.G0 = D
	E = i + s
	f = n - s
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = f & -16
	if aP != 0 {
		goto b1
	}
b2:
	bX = f & 15
	if bX != 0 {
		goto b3
	}
	F = 1
i:
	m.G0 = D + 16
	if F != 0 {
		goto b4
	}
	b2 = 2
b5:
	b3 = b2
	goto bX
b6:
	m.StepsLeft = c - 1
	Fn237(m, Z, f, 21522108)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	m.StepsLeft = c - 1
	Fn226(m, aa, f, f, 21522124)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aT = 0
	if b1&254 != 194 {
		F = aT
		goto i
	}
	Z = aS + 1
	if Z == f {
		F = aT
		goto i
	}
	if uint32(f) <= uint32(Z) {
		goto b6
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(E+Z))))
	if -64 <= fE {
		F = aT
		goto i
	}
	aa = aS + 2
	if uint32(aa) <= uint32(f) {
		goto b8
	}
	goto b7
b1:
	X = 0
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = E + X
	m.StepsLeft = c - 1
	fB = Fn311(m, bV)
	a = m.M
	c = m.StepsLeft
	if fB == 0 {
		goto ca
	}
	bW = X + 16
	if aP != bW {
		X = bW
		goto b9
	}
	goto b2
ca:
	m.StepsLeft = c - 1
	Fn312(m, D+8, bV)
	a = m.M
	c = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	aS = fC + X
	b1 = fD
	goto D
b3:
	aQ = E + f&2147483632
	aR = aP
	bY = bX
cb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if bZ < 0 {
		aS = aR
		b1 = bZ
		goto D
	}
	Y = 1
	b0 = bY - Y
	if b0 != 0 {
		aQ = aQ + Y
		aR = aR + Y
		bY = b0
		goto cb
	}
	F = Y
	goto i
b8:
	E = E + aa
	f = f - aa
	goto b0
b4:
	b2 = 1
	goto b5
bx:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if fG == 2 {
		b7 = 0
		goto bG
	}
	goto by
bz:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	G = fI
	goto g
bA:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+384))
	G = fK
	goto g
bB:
	if b5 == 3 {
		goto aP
	}
	aV = aU & -4
	fM = 0
	fN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	if fN&1 == fM {
		G = aV
		goto g
	}
	fO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)))))
	G = fO & -8
	goto g
bC:
	fQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)))))
	ab = fQ & -8
	goto bD
bE:
	fS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	b6 = fS & -8
	goto bF
aU:
	as = 0
	goto m
aR:
	if base.B2i32(be == -515396075520)|base.B2i32(be == -489626271744) != 0 {
		goto B
	}
	if z&-17179869184 != -532575944704 {
		ac = H
		ad = I
		goto p
	}
	goto B
aS:
	ah = base.I32_wrap_i64(z)
	ai = H
	aj = 1
	ak = I
	goto e
aV:
	aY = (J - 1023) & 65535
	cd = 52
	if 1076 <= uint32(J) {
		goto cc
	}
	c0 = int64(uint64(O) >> (uint(base.I64_extend_i32_u(cd-aY)) % 64))
cd:
	ce = base.I32_wrap_i64(c0)
	cf = 1
	cg = cf << (uint(aY) % 32)
	if uint32(J) < 1055 {
		goto ce
	}
	aZ = ce
cf:
	if O < 0 {
		goto cg
	}
	ch = aZ
ch:
	ci = ch
	goto aW
cc:
	c0 = O << (uint(base.I64_extend_i32_u(aY-cd)) % 64)
	goto cd
ce:
	aZ = int32(int64(ce&(cg-cf)) + int64(cg))
	goto cf
cg:
	ch = 0 - aZ
	goto ch
aM:
	ah = 0
	ai = ac
	aj = cj
	ak = ad
	goto e
ci:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if cu < 0 {
		goto cj
	}
	cv = cu
ck:
	ah = a5
	ai = ac
	aj = cv
	ak = ad
	goto e
aN:
	if a0 != 2 {
		goto E
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if f2 != 2 {
		goto E
	}
	if ae != 0 {
		goto cl
	}
cm:
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	a5 = f4
F:
	m.G0 = K + 16
	goto ci
cn:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cl
	if a0 == cl {
		goto co
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if f7 == 0 {
		goto cp
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	cm = a1 & 3
	if 2 <= uint32(cm) {
		goto cq
	}
	a3 = a1 & -4
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)))))
	if gd&1 != 0 {
		goto cr
	}
	af = a3
cs:
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	if gf&1 != 0 {
		goto ct
	}
	cn = af
cu:
	gh = *(*int32)(unsafe.Add(a, uint32(cn+32)))
	t = gh
j:
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if co != 0 {
		goto cv
	}
	a4 = 0
cw:
	if ae == 0 {
		a5 = a4
		goto F
	}
	gp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(ae))) = gp
	a5 = a4
	goto F
cl:
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(ae))) = f3 | -2147483648
	goto cm
co:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	t = f6
	goto j
cp:
	f8 = *(*int32)(unsafe.Add(a, uint32(j)+360))
	t = f8
	goto j
cq:
	if cm == 3 {
		goto cn
	}
	a2 = a1 & -4
	ga = 0
	gb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	if gb&1 == ga {
		t = a2
		goto j
	}
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	t = gc & -8
	goto j
cr:
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)))))
	af = ge & -8
	goto cs
ct:
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	cn = gg & -8
	goto cu
cv:
	gi = *(*int32)(unsafe.Add(a, uint32(t)+32))
	gj = *(*int32)(unsafe.Add(a, uint32(t)+36))
	gk = *(*int32)(unsafe.Add(a, uint32(t)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	cp = 33
	cq = ag + cp
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cs = cq + cr
	gl = *(*int32)(unsafe.Add(a, uint32(ag)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(ag+32))))
	ct = 12
	m.StepsLeft = c - 1
	gn = Fn6877(m, gi, gj, cs, cs+(gl-(cr+int32(uint32(gm)>>2)&ct))-cp, cq, co, K+ct)
	a = m.M
	c = m.StepsLeft
	a4 = gn
	goto cw
cj:
	cv = 1
	goto ck
at:
	u = 0
	v = 128
	goto c
au:
	*(*int64)(unsafe.Add(a, uint32(al))) = -523986010112
	goto z
aw:
	m.StepsLeft = c - 1
	gA = Fn6155(m, L, an, al)
	a = m.M
	c = m.StepsLeft
	ao = gA
	goto o
av:
	gz = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hp = *(*int64)(unsafe.Add(a, uint32(gz+an<<3)))
	*(*int64)(unsafe.Add(a, uint32(al))) = hp
	goto z
ax:
	cy = L + a6<<3 + 16
	goto ay
az:
	u = 0
	v = 128
	goto c
aA:
	u = 1
	v = 0
	goto c
aB:
	au = base.F64_reinterpret_i64(P)
	goto aC
aD:
	c3 = c2
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = v
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(gF)
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cB == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 500
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cA
	cC = cB + 664
	cD = b + 508
	gG = m.G0
	N = gG - 16
	m.G0 = N
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cE != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	if ar != 0 {
		goto cz
	}
cA:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+500))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gQ
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	if uint32(cI) < 2 {
		goto t
	}
	if cI != 2 {
		goto ar
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if ba == 0 {
		goto t
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+480))
	cJ = 1
	gS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ba)+4)), base.Ui32(cJ)))
	if gS != cJ {
		goto t
	}
	gT = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+348))
	m.StepsLeft = c - 1
	m.T0[gU].(func(*base.Module, int32))(m, ba)
	a = m.M
	c = m.StepsLeft
t:
	cK = 0
	if ar == cK {
		cR = cK
		goto aL
	}
	goto aG
cx:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+72)))
	if gH != 0 {
		goto u
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < gI {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if cF == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cF+56)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	if gK != 0 {
		goto cB
	}
u:
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	ar = 1
G:
	m.G0 = N + 16
	goto cy
cB:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a8
	if a8 != 0 {
		goto cC
	}
cD:
	m.StepsLeft = c - 1
	cH = Fn5648(m, cC, l0, cD, b+480, 8637760)
	a = m.M
	c = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if a9 == 0 {
		ar = cH
		goto G
	}
	gL = 8
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)+8))))
	gN = gM - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a9)+8)), uint32(gN))
	ar = cH
	goto G
cC:
	cG = 0
	m.StepsLeft = c - 1
	Fn1154(m, a8, 8485822, cG, N+12, 13, cG)
	a = m.M
	c = m.StepsLeft
	goto cD
cz:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gO
	goto cA
aH:
	cO = cM
	cP = bb
	cQ = aq
	goto aK
aI:
	cN = g2
	goto aJ
}
func Fn6964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bL, fJ, c, fK, bM, fL, bN, fM, bO, bP, fN, bQ, fO, aq, fP, ar int32
	var fQ, bR, bS, d, bT, bU, fR, bV, r, fS, fT, as, bW, fU, at, au int32
	var fV, bX, bY, fW, bZ, fX, s, b0, b1, fY, fZ, f0, b2, f1, f2, f3 int32
	var f4, b3, av, f5, t, b4, b5, K, b6, L, aw, b7, b8, ax, f6, b9 int32
	var ca, cb, cc, N, ay, az, f7, cd, ce, cf, cg, u, aA, ch, ci, cj int32
	var O, ck, cl, cm, P, cn, co, e, cp, v, cq, cr, f8, f9, ga, cs int32
	var gb, gc, gd, ge, ct, aB, gf, w, cu, cv, Q, cw, R, aC, cx, cy int32
	var aD, gg, cz, cA, cB, cC, S, aE, aF, gh, cD, cE, cF, cG, x, aG int32
	var gi, cH, cI, gj, cJ, cK, cL, cM, cN, cO, cP, aH, aI, cQ, cR, cS int32
	var f, cT, y, cU, cV, gk, gl, gm, cW, gn, gp, gq, gr, cX, aJ, gs int32
	var z, cY, cZ, T, c0, U, aK, c1, c2, aL, gt, c3, c4, c5, c6, V int32
	var aM, aN, gu, c7, c8, c9, da, A, aO, gv, db, dc, aP, gw, dd, de int32
	var W, df, gx, i, gy, dg, dh, di, k, dj, dk, aQ, dl, B, dm, dn int32
	var g, do, C, dp, dq, gz, gA, gB, dr, gC, gD, gE, gF, ds, aR, gG int32
	var D, dt, du, X, dv, Y, aS, dw, dx, aT, gH, dy, dz, dA, dB, Z int32
	var aU, aV, gI, dC, dD, dE, dF, E, aW, gJ, gK, dG, dH, aX, dI, dJ int32
	var aY, dK, aa, dL, dM, ab, gL, dN, dO, dP, h, F, dQ, dR, gM, gN int32
	var gO, dS, gP, gQ, gR, gS, dT, aZ, gT, G, dU, dV, ac, dW, ad, a0 int32
	var dX, dY, a1, gU, dZ, d0, d1, d2, ae, a2, a3, gV, d3, d4, d5, d6 int32
	var H, a4, gW, a5, d7, d8, a6, d9, a7, ea, eb, af, ec, ed, ee, gX int32
	var ef, eg, eh, gY, ei, gZ, ej, ek, el, em, en, a8, eo, g0, ep, g1 int32
	var g2, g3, eq, g4, g5, er, es, g6, et, a9, g7, eu, ev, ew, g8, ex int32
	var ey, ba, bb, g9, ez, ha, hb, hc, eA, hd, he, eB, eC, ag, eD, hf int32
	var hg, eE, hh, bc, hi, eF, eG, eH, eI, eJ, eK, hj, eL, ah, hk, hl int32
	var bd, hm, l, be, bf, hn, eM, eN, ho, eO, bg, bh, eP, ai, eQ, bi int32
	var bj, eR, eS, bk, eT, eU, bl, eV, hp, hq, eW, eX, eY, eZ, e0, bm int32
	var bn, bo, e1, bp, e2, hr, hs, e3, e4, e5, e6, bq, e7, e8, ht, e9 int32
	var hu, fa, fb, br, bs, hv, hw, hx, fc, aj, ak, bt, fd, hy, fe, ff int32
	var hz, hA, hB, hC, fg, fh, hD, hE, hF, bu, fi, bv, n, al, hG, bw int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, fj, hQ, bx, fk, hR, hS, by int32
	var fl, bz, o, am, hT, bA, hU, hV, hW, hX, hY, hZ, h0, h1, h2, fm int32
	var h3, bB, fn, h4, h5, bC, fo, h6, bD, p, an, h7, bE, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, fp, ii, bF, ao, ij, ik, il, im, in, io int32
	var I, ip, iq, j, bG, ir int32
	var fq, fr, is, fs, it, ft, iu, fu, iv, iw, fv, ix, fw, iy, iz, iA int64
	var iB, fx, iC, fy, iD, iE, iF, fz, fA, bH, iG, q, fB, iH, fC, iI int64
	var iJ, bI, fD, iK, iL, fE, ap, bJ, fF, bK, iM, J, fG, fH, fI int64
	bL = 0
	fJ = m.G0
	c = fJ - 80
	m.G0 = c
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bM = fK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bN = base.B2i32(uint32(fL) <= uint32(bM))
	if bN == bL {
		goto ab
	}
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bO != 0 {
		goto ad
	}
ae:
	aq = 1
x:
	if bN == 0 {
		goto af
	}
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1304)))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+1304)) = uint8(bR)
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, 0, bR)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(bS < 2)|base.B2i32(bS == 3) == 0 {
		goto ah
	}
ai:
	*(*uint8)(unsafe.Add(a, uint32(ar)+1304)) = uint8(fQ)
	I = bL
j:
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ip - 1
	m.G0 = c + 80
	m.StepsLeft = b
	return I
k:
	iq = m.G0
	j = iq - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8524949
	bG = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, bG, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	ir = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn973(m, ir, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = bG
	base.Wasm_trap_unreachable()
	for {
	}
y:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	fq = *(*int64)(unsafe.Add(a, uint32(d+56)))
	if fq&-4294967296 != -523986010112 {
		goto aj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if fX == 0 {
		goto a
	}
	if d != 0 {
		goto ak
	}
	O = -2
al:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	cm = int32(uint32(O) >> (uint(cl) % 32))
	P = ck + cm<<2
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if cn == 0 {
		goto a
	}
	if cn&-2 != O {
		goto q
	}
	if ck != 0 {
		goto am
	}
	co = 0
an:
	e = *(*int32)(unsafe.Add(a, uint32(P+co<<2)))
	if e == d {
		W = P
		goto l
	}
	cp = 0
	if base.B2i32(d == cp)|base.B2i32(e == cp) != 0 {
		goto q
	}
	v = 0
	cq = e & -1048576
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr == v {
		goto ao
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e-8)))
	cs = ga & 3
ap:
	if cs != 0 {
		goto z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+4)))
	if gc&16 == 0 {
		goto z
	}
	gd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ft = *(*int64)(unsafe.Add(a, uint32(gd-8)))
	if 1 < uint64(ft) {
		fu = ft
		goto A
	}
	aG = 0
B:
	if aG == 0 {
		goto q
	}
	iv = *(*int64)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	gi = Fn1423(m, d, c)
	a = m.M
	b = m.StepsLeft
	if gi == 0 {
		goto k
	}
	iw = *(*int64)(unsafe.Add(a, uint32(c)))
	if iv == iw {
		W = P
		goto l
	}
q:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cI = -1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	cJ = 32 - gj
	cK = int32(int64(cI<<(uint(cJ)%32)) ^ int64(cI))
	cL = cK & (cm + 1)
	cM = cL << 2
	cN = cH + cM
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO == 0 {
		goto a
	}
	cP = 2
	aH = cP
	aI = cN
	cQ = cO
	cR = cL
	cS = cH + int32(1)<<(uint(cJ)%32)<<(uint(cP)%32) + cM
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ&-2 != O {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(cS)))
	if f == d {
		W = aI
		goto l
	}
	cT = 0
	if base.B2i32(d == cT)|base.B2i32(f == cT) != 0 {
		goto r
	}
	y = 0
	cU = f & -1048576
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if cV == y {
		goto ar
	}
	gm = *(*int32)(unsafe.Add(a, uint32(f-8)))
	cW = gm & 3
as:
	if cW != 0 {
		goto C
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+4)))
	if gp&16 == 0 {
		goto C
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fv = *(*int64)(unsafe.Add(a, uint32(gq-8)))
	if 1 < uint64(fv) {
		fw = fv
		goto D
	}
	aO = 0
E:
	if aO == 0 {
		goto r
	}
	iy = *(*int64)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	gv = Fn1423(m, d, c)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto k
	}
	iz = *(*int64)(unsafe.Add(a, uint32(c)))
	if iy == iz {
		W = aI
		goto l
	}
r:
	db = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dc = (aH + cR) & cK
	aP = db + dc<<2
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if db != 0 {
		goto at
	}
	dd = 0
au:
	de = *(*int32)(unsafe.Add(a, uint32(aP)))
	if de != 0 {
		aH = aH + 1
		aI = aP
		cQ = de
		cR = dc
		cS = aP + dd<<2
		goto aq
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto av
	}
	k = -2
aw:
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dj == 0 {
		ei = k
		goto F
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aQ = int32(uint32(k) >> (uint(dk) % 32))
	dl = 2
	B = dj + aQ<<(uint(dl)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	dm = B + int32(1)<<(uint(32-dk)%32)<<(uint(dl)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if dn == 0 {
		goto ax
	}
	if dn&-2 != k {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(dm)))
	if i != g {
		goto ay
	}
az:
	iF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	J = iF
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	if base.I32_wrap_i64(J) == 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(J)>>32)))))
	if 2 <= uint32(gY) {
		goto aA
	}
H:
	m.StepsLeft = b - 1
	gZ = Fn6971(m, l2, c, c+68)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		goto n
	}
aA:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+48)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	if el == 0 {
		goto aB
	}
	em = *(*int32)(unsafe.Add(a, uint32(ek)+92))
	if em != 0 {
		goto aC
	}
	en = 4
aD:
	a8 = en
	eo = el
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ep = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ep == g1 {
		goto aF
	}
	eq = ep
aG:
	g4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(g4+eq<<2))) = g0
	g5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	er = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = g5 + er
	es = eo - er
	if es != 0 {
		a8 = a8 + 28
		eo = es
		goto aE
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = g6 + 16
aH:
	a9 = *(*int32)(unsafe.Add(a, uint32(et)+32))
	g7 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ev = 28
	ew = (g7 - eu) * ev
	g8 = base.I32_div_s(ew, ev)
	if ew != 0 {
		goto aI
	}
aJ:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ag
	eD = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eD
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hf
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 56
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eE = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + eE
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + eE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(hh+48)))
	hi = *(*int32)(unsafe.Add(a, uint32(bc)+96))
	eF = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	eG = 28
	eH = (hi - eF) * eG
	eI = base.I32_div_s(eH, eG)
	if eH == ag {
		goto aK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	if eJ != 0 {
		goto aL
	}
	eK = 4
aM:
	hj = m.G1
	eL = hj + 172
	ah = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != eI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(fM) < uint32(c) {
		goto y
	}
	goto ac
ad:
	bP = 2
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(fN)+568))
	if bQ == 0 {
		aq = bP
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bO)+296))
	if fO != bQ {
		aq = bP
		goto x
	}
	goto ae
af:
	fP = *(*int32)(unsafe.Add(a, uint32(l0+92+aq<<2)))
	if uint32(fP) < uint32(c) {
		goto y
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto ai
o:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ij))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(c)+40))
	im = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(il))) = im
	in = *(*int32)(unsafe.Add(a, uint32(c)+56))
	io = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	I = ao
	goto j
s:
	ao = 0
	goto o
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25516892
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fo != 0 {
		goto aQ
	}
	bF = bC
aR:
	if bF != 4 {
		goto aS
	}
aT:
	goto s
aU:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	I = 0
	goto j
aj:
	bT = base.I32_wrap_i64(fq)
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if uint32(fR) < uint32(bV+r) {
		goto aV
	}
	as = bV
aW:
	if r != 0 {
		goto aX
	}
	bZ = as
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bZ + r
	I = 1
	goto j
aV:
	m.StepsLeft = b - 1
	fS = Fn6955(m, l3, r)
	a = m.M
	b = m.StepsLeft
	if fS == 0 {
		goto n
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	as = fT
	goto aW
aX:
	bW = 2
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	at = bU
	au = fU + as<<(uint(bW)%32)
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = fV
	bX = 4
	bY = at + bX
	if uint32(bY) < uint32(bU+r<<(uint(bW)%32)) {
		at = bY
		au = au + bX
		goto aZ
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bZ = fW
	goto aY
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto H
I:
	iM = *(*int64)(unsafe.Add(a, uint32(eh)))
	J = iM
	goto G
ak:
	s = 0
	b0 = d & -1048576
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b1 == s {
		goto a0
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d-8)))
	b2 = f0 & 3
a1:
	if b2 != 0 {
		goto J
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(d)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+4)))
	if f2&16 == 0 {
		goto J
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(f3-8)))
	if 1 < uint64(fr) {
		fs = fr
		goto K
	}
	aA = 0
L:
	if aA == 0 {
		goto a
	}
	ch = -2
	it = *(*int64)(unsafe.Add(a, uint32(c)))
	ci = base.I32_wrap_i64(it) * -1640531527
	if uint32(ci) <= 1 {
		goto a2
	}
	cj = ci & ch
a3:
	O = cj
	goto al
b:
	aA = u
	goto L
K:
	*(*int64)(unsafe.Add(a, uint32(c))) = fs
	u = 1
	goto b
J:
	if b1 != 0 {
		goto a4
	}
	b3 = b0 + 32
a5:
	av = *(*int32)(unsafe.Add(a, uint32(b3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(av)+1724))
	if f5 == 0 {
		goto a6
	}
	t = *(*int32)(unsafe.Add(a, uint32(av)+1720))
	b4 = -2
	b5 = d * -480352335
	if uint32(b5) <= 1 {
		goto a7
	}
	K = b5 & b4
a8:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1712)))
	L = int32(uint32(K) >> (uint(b6) % 32))
	aw = *(*int32)(unsafe.Add(a, uint32(t+L<<2)))
	if aw == 0 {
		u = s
		goto b
	}
	b7 = 32 - b6
	if t != 0 {
		goto a9
	}
	b8 = 0
ba:
	ax = t + b8<<2
	if K == aw&-2 {
		goto bb
	}
bc:
	b9 = -1
	ca = int32(int64(b9<<(uint(b7)%32)) ^ int64(b9))
	cb = ca & (L + 1)
	cc = *(*int32)(unsafe.Add(a, uint32(t+cb<<2)))
	if cc == 0 {
		u = s
		goto b
	}
	N = cb
	ay = cc
	az = 2
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == ay&-2 {
		goto be
	}
bf:
	cd = (N + az) & ca
	ce = *(*int32)(unsafe.Add(a, uint32(t+cd<<2)))
	if ce != 0 {
		N = cd
		ay = ce
		az = az + 1
		goto bd
	}
	u = s
	goto b
a0:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY<<2)+uint32(_consts[14])))
	b2 = fZ
	goto a1
a4:
	f4 = *(*int32)(unsafe.Add(a, uint32(d-8)))
	b3 = f4 & -4
	goto a5
a6:
	aA = 0
	goto L
a7:
	K = b4
	goto a8
a9:
	b8 = int32(1) << (uint(b7) % 32)
	goto ba
M:
	if uint32(cg) < 2 {
		u = s
		goto b
	}
	is = *(*int64)(unsafe.Add(a, uint32(ax+cf<<4)+8))
	fs = is
	goto K
bb:
	f6 = *(*int32)(unsafe.Add(a, uint32(ax+L<<4)))
	if f6 == d {
		cf = L
		cg = aw
		goto M
	}
	goto bc
be:
	f7 = *(*int32)(unsafe.Add(a, uint32(ax+N<<4)))
	if f7 == d {
		cf = N
		cg = ay
		goto M
	}
	goto bf
a2:
	cj = ch
	goto a3
l:
	df = 1
	gx = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(df) < uint32(gx) {
		I = df
		goto j
	}
	goto a
am:
	co = int32(1) << (uint(32-cl) % 32)
	goto an
c:
	aG = x
	goto B
A:
	*(*int64)(unsafe.Add(a, uint32(c+56))) = fu
	x = 1
	goto c
z:
	if cr != 0 {
		goto bg
	}
	ct = cq + 32
bh:
	aB = *(*int32)(unsafe.Add(a, uint32(ct)))
	gf = *(*int32)(unsafe.Add(a, uint32(aB)+1724))
	if gf == 0 {
		goto bi
	}
	w = *(*int32)(unsafe.Add(a, uint32(aB)+1720))
	cu = -2
	cv = e * -480352335
	if uint32(cv) <= 1 {
		goto bj
	}
	Q = cv & cu
bk:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1712)))
	R = int32(uint32(Q) >> (uint(cw) % 32))
	aC = *(*int32)(unsafe.Add(a, uint32(w+R<<2)))
	if aC == 0 {
		x = v
		goto c
	}
	cx = 32 - cw
	if w != 0 {
		goto bl
	}
	cy = 0
bm:
	aD = w + cy<<2
	if Q == aC&-2 {
		goto bn
	}
bo:
	cz = -1
	cA = int32(int64(cz<<(uint(cx)%32)) ^ int64(cz))
	cB = cA & (R + 1)
	cC = *(*int32)(unsafe.Add(a, uint32(w+cB<<2)))
	if cC == 0 {
		x = v
		goto c
	}
	S = cB
	aE = cC
	aF = 2
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == aE&-2 {
		goto bq
	}
br:
	cD = (S + aF) & cA
	cE = *(*int32)(unsafe.Add(a, uint32(w+cD<<2)))
	if cE != 0 {
		S = cD
		aE = cE
		aF = aF + 1
		goto bp
	}
	x = v
	goto c
ao:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8<<2)+uint32(_consts[14])))
	cs = f9
	goto ap
bg:
	ge = *(*int32)(unsafe.Add(a, uint32(e-8)))
	ct = ge & -4
	goto bh
bi:
	aG = 0
	goto B
bj:
	Q = cu
	goto bk
bl:
	cy = int32(1) << (uint(cx) % 32)
	goto bm
N:
	if uint32(cG) < 2 {
		x = v
		goto c
	}
	iu = *(*int64)(unsafe.Add(a, uint32(aD+cF<<4)+8))
	fu = iu
	goto A
bn:
	gg = *(*int32)(unsafe.Add(a, uint32(aD+R<<4)))
	if gg == e {
		cF = R
		cG = aC
		goto N
	}
	goto bo
bq:
	gh = *(*int32)(unsafe.Add(a, uint32(aD+S<<4)))
	if gh == e {
		cF = S
		cG = aE
		goto N
	}
	goto br
d:
	aO = A
	goto E
D:
	*(*int64)(unsafe.Add(a, uint32(c+56))) = fw
	A = 1
	goto d
C:
	if cV != 0 {
		goto bs
	}
	cX = cU + 32
bt:
	aJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+1724))
	if gs == 0 {
		goto bu
	}
	z = *(*int32)(unsafe.Add(a, uint32(aJ)+1720))
	cY = -2
	cZ = f * -480352335
	if uint32(cZ) <= 1 {
		goto bv
	}
	T = cZ & cY
bw:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1712)))
	U = int32(uint32(T) >> (uint(c0) % 32))
	aK = *(*int32)(unsafe.Add(a, uint32(z+U<<2)))
	if aK == 0 {
		A = y
		goto d
	}
	c1 = 32 - c0
	if z != 0 {
		goto bx
	}
	c2 = 0
by:
	aL = z + c2<<2
	if T == aK&-2 {
		goto bz
	}
bA:
	c3 = -1
	c4 = int32(int64(c3<<(uint(c1)%32)) ^ int64(c3))
	c5 = c4 & (U + 1)
	c6 = *(*int32)(unsafe.Add(a, uint32(z+c5<<2)))
	if c6 == 0 {
		A = y
		goto d
	}
	V = c5
	aM = c6
	aN = 2
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == aM&-2 {
		goto bC
	}
bD:
	c7 = (V + aN) & c4
	c8 = *(*int32)(unsafe.Add(a, uint32(z+c7<<2)))
	if c8 != 0 {
		V = c7
		aM = c8
		aN = aN + 1
		goto bB
	}
	A = y
	goto d
ar:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk<<2)+uint32(_consts[14])))
	cW = gl
	goto as
bs:
	gr = *(*int32)(unsafe.Add(a, uint32(f-8)))
	cX = gr & -4
	goto bt
bu:
	aO = 0
	goto E
bv:
	T = cY
	goto bw
bx:
	c2 = int32(1) << (uint(c1) % 32)
	goto by
O:
	if uint32(da) < 2 {
		A = y
		goto d
	}
	ix = *(*int64)(unsafe.Add(a, uint32(aL+c9<<4)+8))
	fw = ix
	goto D
bz:
	gt = *(*int32)(unsafe.Add(a, uint32(aL+U<<4)))
	if gt == f {
		c9 = U
		da = aK
		goto O
	}
	goto bA
bC:
	gu = *(*int32)(unsafe.Add(a, uint32(aL+V<<4)))
	if gu == f {
		c9 = V
		da = aM
		goto O
	}
	goto bD
at:
	dd = int32(1) << (uint(32-gw) % 32)
	goto au
av:
	m.StepsLeft = b - 1
	gy = Fn1423(m, i, c+56)
	a = m.M
	b = m.StepsLeft
	if gy == 0 {
		goto bE
	}
	dg = -2
	iA = *(*int64)(unsafe.Add(a, uint32(c)+56))
	dh = base.I32_wrap_i64(iA) * -1640531527
	if uint32(dh) <= 1 {
		goto bF
	}
	di = dh & dg
bG:
	k = di
	goto aw
bE:
	ei = 0
	goto F
bF:
	di = dg
	goto bG
ax:
	iB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	J = iB
	goto G
m:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(gK)
	dG = -1
	dH = int32(int64(dG<<(uint(32-base.I32_wrap_i64(fz)&255)%32)) ^ int64(dG))
	fA = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if i != 0 {
		goto bH
	}
	a5 = B
	d7 = aQ
	d8 = 0
	a6 = 1
	bI = fA
	fD = fz
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8 == 0 {
		goto bJ
	}
	fE = bI
bK:
	ap = fE
	bJ = fD
	a7 = 1
bL:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eb = (d7 + a6) & dH
	af = ea + eb<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	if ea != 0 {
		goto bM
	}
	ec = 0
bN:
	ed = af + ec<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(af)))
	if ee == 0 {
		ef = a7
		fF = ap
		goto P
	}
	if k == ee&-2 {
		goto bO
	}
bP:
	a5 = af
	d7 = eb
	d8 = a7
	a6 = a6 + 1
	bI = ap
	fD = bJ
	goto bI
ay:
	do = 0
	if base.B2i32(i == do)|base.B2i32(g == do) != 0 {
		goto m
	}
	C = 0
	dp = g & -1048576
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if dq == C {
		goto bQ
	}
	gB = *(*int32)(unsafe.Add(a, uint32(g-8)))
	dr = gB & 3
bR:
	if dr != 0 {
		goto Q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+4)))
	if gD&16 == 0 {
		goto Q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fx = *(*int64)(unsafe.Add(a, uint32(gE-8)))
	if 1 < uint64(fx) {
		fy = fx
		goto R
	}
	aW = 0
S:
	if aW == 0 {
		goto m
	}
	iD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	gJ = Fn1423(m, i, c+56)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto k
	}
	iE = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if iD != iE {
		goto m
	}
	goto az
e:
	aW = E
	goto S
R:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = fy
	E = 1
	goto e
Q:
	if dq != 0 {
		goto bS
	}
	ds = dp + 32
bT:
	aR = *(*int32)(unsafe.Add(a, uint32(ds)))
	gG = *(*int32)(unsafe.Add(a, uint32(aR)+1724))
	if gG == 0 {
		goto bU
	}
	D = *(*int32)(unsafe.Add(a, uint32(aR)+1720))
	dt = -2
	du = g * -480352335
	if uint32(du) <= 1 {
		goto bV
	}
	X = du & dt
bW:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1712)))
	Y = int32(uint32(X) >> (uint(dv) % 32))
	aS = *(*int32)(unsafe.Add(a, uint32(D+Y<<2)))
	if aS == 0 {
		E = C
		goto e
	}
	dw = 32 - dv
	if D != 0 {
		goto bX
	}
	dx = 0
bY:
	aT = D + dx<<2
	if X == aS&-2 {
		goto bZ
	}
b0:
	dy = -1
	dz = int32(int64(dy<<(uint(dw)%32)) ^ int64(dy))
	dA = dz & (Y + 1)
	dB = *(*int32)(unsafe.Add(a, uint32(D+dA<<2)))
	if dB == 0 {
		E = C
		goto e
	}
	Z = dA
	aU = dB
	aV = 2
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == aU&-2 {
		goto b2
	}
b3:
	dC = (Z + aV) & dz
	dD = *(*int32)(unsafe.Add(a, uint32(D+dC<<2)))
	if dD != 0 {
		Z = dC
		aU = dD
		aV = aV + 1
		goto b1
	}
	E = C
	goto e
bQ:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz<<2)+uint32(_consts[14])))
	dr = gA
	goto bR
bS:
	gF = *(*int32)(unsafe.Add(a, uint32(g-8)))
	ds = gF & -4
	goto bT
bU:
	aW = 0
	goto S
bV:
	X = dt
	goto bW
bX:
	dx = int32(1) << (uint(dw) % 32)
	goto bY
T:
	if uint32(dF) < 2 {
		E = C
		goto e
	}
	iC = *(*int64)(unsafe.Add(a, uint32(aT+dE<<4)+8))
	fy = iC
	goto R
bZ:
	gH = *(*int32)(unsafe.Add(a, uint32(aT+Y<<4)))
	if gH == g {
		dE = Y
		dF = aS
		goto T
	}
	goto b0
b2:
	gI = *(*int32)(unsafe.Add(a, uint32(aT+Z<<4)))
	if gI == g {
		dE = Z
		dF = aU
		goto T
	}
	goto b3
t:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bK
	eh = c + 24
	goto I
P:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fF
	if ef != 0 {
		goto b4
	}
	eg = c + 24
b5:
	eh = eg
	goto I
bH:
	aX = B
	dI = aQ
	dJ = 0
	aY = 1
	bH = fA
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dJ != 0 {
		q = bH
		aa = 1
		goto U
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dK == 1 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dK | 1
	q = bH
	aa = 0
U:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dM = (dI + aY) & dH
	ab = dL + dM<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dL != 0 {
		goto b8
	}
	dN = 0
b9:
	dO = ab + dN<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dP == 0 {
		ef = aa
		fF = q
		goto P
	}
	if dP&-2 != k {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(dO)))
	if h == i {
		bK = q
		goto t
	}
	if h == 0 {
		goto u
	}
	F = 0
	dQ = h & -1048576
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if dR == F {
		goto ca
	}
	gO = *(*int32)(unsafe.Add(a, uint32(h-8)))
	dS = gO & 3
cb:
	if dS != 0 {
		goto V
	}
	gP = *(*int32)(unsafe.Add(a, uint32(h)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+4)))
	if gQ&16 == 0 {
		goto V
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fB = *(*int64)(unsafe.Add(a, uint32(gR-8)))
	if 1 < uint64(fB) {
		fC = fB
		goto W
	}
	a4 = 0
X:
	if a4 == 0 {
		goto u
	}
	iI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	gW = Fn1423(m, i, c+56)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		goto k
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if iI == iJ {
		bK = q
		goto t
	}
u:
	aX = ab
	dI = dM
	dJ = aa
	aY = aY + 1
	bH = q
	goto b6
b7:
	iG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	q = iG
	aa = 1
	goto U
b8:
	dN = int32(1) << (uint(32-gL) % 32)
	goto b9
f:
	a4 = H
	goto X
W:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = fC
	H = 1
	goto f
V:
	if dR != 0 {
		goto cc
	}
	dT = dQ + 32
cd:
	aZ = *(*int32)(unsafe.Add(a, uint32(dT)))
	gT = *(*int32)(unsafe.Add(a, uint32(aZ)+1724))
	if gT == 0 {
		goto ce
	}
	G = *(*int32)(unsafe.Add(a, uint32(aZ)+1720))
	dU = -2
	dV = h * -480352335
	if uint32(dV) <= 1 {
		goto cf
	}
	ac = dV & dU
cg:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1712)))
	ad = int32(uint32(ac) >> (uint(dW) % 32))
	a0 = *(*int32)(unsafe.Add(a, uint32(G+ad<<2)))
	if a0 == 0 {
		H = F
		goto f
	}
	dX = 32 - dW
	if G != 0 {
		goto ch
	}
	dY = 0
ci:
	a1 = G + dY<<2
	if ac == a0&-2 {
		goto cj
	}
ck:
	dZ = -1
	d0 = int32(int64(dZ<<(uint(dX)%32)) ^ int64(dZ))
	d1 = d0 & (ad + 1)
	d2 = *(*int32)(unsafe.Add(a, uint32(G+d1<<2)))
	if d2 == 0 {
		H = F
		goto f
	}
	ae = d1
	a2 = d2
	a3 = 2
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == a2&-2 {
		goto cm
	}
cn:
	d3 = (ae + a3) & d0
	d4 = *(*int32)(unsafe.Add(a, uint32(G+d3<<2)))
	if d4 != 0 {
		ae = d3
		a2 = d4
		a3 = a3 + 1
		goto cl
	}
	H = F
	goto f
ca:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM<<2)+uint32(_consts[14])))
	dS = gN
	goto cb
cc:
	gS = *(*int32)(unsafe.Add(a, uint32(h-8)))
	dT = gS & -4
	goto cd
ce:
	a4 = 0
	goto X
cf:
	ac = dU
	goto cg
ch:
	dY = int32(1) << (uint(dX) % 32)
	goto ci
Y:
	if uint32(d6) < 2 {
		H = F
		goto f
	}
	iH = *(*int64)(unsafe.Add(a, uint32(a1+d5<<4)+8))
	fC = iH
	goto W
cj:
	gU = *(*int32)(unsafe.Add(a, uint32(a1+ad<<4)))
	if gU == h {
		d5 = ad
		d6 = a0
		goto Y
	}
	goto ck
cm:
	gV = *(*int32)(unsafe.Add(a, uint32(a1+ae<<4)))
	if gV == h {
		d5 = ae
		d6 = a2
		goto Y
	}
	goto cn
bJ:
	d9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if d9 == 1 {
		iL = *(*int64)(unsafe.Add(a, uint32(c)+24))
		fE = iL
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d9 | 1
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	ap = bI
	bJ = iK
	a7 = 0
	goto bL
bM:
	ec = int32(1) << (uint(32-base.I32_wrap_i64(bJ)&255) % 32)
	goto bN
bO:
	gX = *(*int32)(unsafe.Add(a, uint32(ed)))
	if gX == 0 {
		bK = ap
		goto t
	}
	goto bP
b4:
	eg = c + 72
	goto b5
aB:
	et = ej + 16
	goto aH
aC:
	en = em
	goto aD
aF:
	m.StepsLeft = b - 1
	g2 = Fn6955(m, l3, 1)
	a = m.M
	b = m.StepsLeft
	if g2 == 0 {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eq = g3
	goto aG
aI:
	ex = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	if ex != 0 {
		goto co
	}
	ey = 4
cp:
	ba = g8
	bb = ey
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == 0 {
		goto aU
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ez == ha {
		goto cr
	}
	eA = ez
cs:
	hd = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(hd+eA<<2))) = g9
	he = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eB = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = he + eB
	eC = ba - eB
	if eC != 0 {
		ba = eC
		bb = bb + 28
		goto cq
	}
	goto aJ
co:
	ey = ex + eu*28
	goto cp
cr:
	m.StepsLeft = b - 1
	hb = Fn6955(m, l3, 1)
	a = m.M
	b = m.StepsLeft
	if hb == 0 {
		goto n
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eA = hc
	goto cs
aK:
	ao = 1
	goto o
aL:
	eK = eJ + eF*28
	goto aM
aO:
	hk = *(*int32)(unsafe.Add(a, uint32(eK+ah*28)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(hl+48)))
	hm = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	if hm == 0 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(bd)+64))
	be = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	fG = *(*int64)(unsafe.Add(a, uint32(be+16)))
	bf = base.I32_wrap_i64(fG)
	hn = *(*int32)(unsafe.Add(a, uint32(bf)))
	eM = 192
	if hn&eM == eM {
		goto ct
	}
	eN = 20
cu:
	ho = *(*int32)(unsafe.Add(a, uint32(bf+eN)))
	eO = 5
	bg = *(*int32)(unsafe.Add(a, uint32(be+32)))
	bh = *(*int32)(unsafe.Add(a, uint32(be+40)))
	eP = (base.I32_rotl((base.I32_rotl(ho, eO)^bg)*-1640531527, eO) ^ bh&255) * -480352335
	if uint32(eP) <= 1 {
		goto cv
	}
	ai = eP & -2
cw:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+56)))
	bi = int32(uint32(ai) >> (uint(eQ) % 32))
	bj = *(*int32)(unsafe.Add(a, uint32(l+bi<<2)))
	if bj == 0 {
		goto p
	}
	eR = 32 - eQ
	eS = int32(1) << (uint(eR) % 32)
	if fG&-4294967296 != -532575944704 {
		goto cx
	}
	bk = 0
cy:
	if bj&-2 != ai {
		goto v
	}
	if l != 0 {
		goto cz
	}
	eT = 0
cA:
	eU = l + eT<<2 + bi<<3
	bl = *(*int32)(unsafe.Add(a, uint32(eU)))
	fH = *(*int64)(unsafe.Add(a, uint32(bl+16)))
	if fH&-4294967296 != -532575944704 {
		goto cB
	}
	eV = 0
cC:
	if eV != bk {
		goto v
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bl+32)))
	if hp != bg {
		goto v
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(bl+40))))
	if hq == bh&255 {
		e5 = bj
		e6 = eU
		goto Z
	}
v:
	eW = -1
	eX = int32(int64(eW<<(uint(eR)%32)) ^ int64(eW))
	eY = eX & (bi + 1)
	eZ = *(*int32)(unsafe.Add(a, uint32(l+eY<<2)))
	if eZ == 0 {
		goto p
	}
	e0 = 2
	bm = e0
	bn = eY
	bo = eZ
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo&-2 != ai {
		goto w
	}
	e1 = l + eS<<(uint(e0)%32) + bn<<3
	bp = *(*int32)(unsafe.Add(a, uint32(e1)))
	fI = *(*int64)(unsafe.Add(a, uint32(bp+16)))
	if fI&-4294967296 != -532575944704 {
		goto cE
	}
	e2 = 0
cF:
	if e2 != bk {
		goto w
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bp+32)))
	if hr != bg {
		goto w
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bp+40))))
	if hs == bh&255 {
		e5 = bo
		e6 = e1
		goto Z
	}
w:
	e3 = (bn + bm) & eX
	e4 = *(*int32)(unsafe.Add(a, uint32(l+e3<<2)))
	if e4 != 0 {
		bm = bm + 1
		bn = e3
		bo = e4
		goto cD
	}
p:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bq
	e7 = 0
	e8 = base.B2i32(bq != e7)
	if bq == e7 {
		ao = e8
		goto o
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 4
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e9
	*(*int32)(unsafe.Add(a, uint32(c))) = 25516892
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ht
	m.StepsLeft = b - 1
	hu = Fn6964(m, l0, c+48, l2, c+12)
	a = m.M
	b = m.StepsLeft
	if hu == e9 {
		goto aP
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fa != 0 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25516892
	hR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hS
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fl != 0 {
		goto cJ
	}
	bB = by
cK:
	if bB != 4 {
		goto cL
	}
cM:
	fn = ah + 1
	if fn != eI {
		ah = fn
		goto aN
	}
	ao = e8
	goto o
cN:
	bq = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	goto cG
ct:
	eN = 28
	goto cu
cv:
	ai = -2
	goto cw
cx:
	bk = bf
	goto cy
Z:
	if 1 < uint32(e5) {
		goto cN
	}
	goto p
cz:
	eT = eS
	goto cA
cB:
	eV = base.I32_wrap_i64(fH)
	goto cC
cE:
	e2 = base.I32_wrap_i64(fI)
	goto cF
cH:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = fb
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[11])))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+316))
	if bs == hx {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = l3 + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		goto cP
	}
cQ:
	hz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hz == ak {
		goto cR
	}
	fg = fc
	fh = ak
cS:
	*(*int32)(unsafe.Add(a, uint32(fg+fh<<2))) = bs
	hD = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = hD + 1
aa:
	fk = br + 4
	if fk != fb+fa<<2 {
		br = fk
		goto cO
	}
	goto cI
cP:
	bt = fc
	fd = ak << 2
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if hy == bs {
		goto aa
	}
	fe = 4
	ff = fd - fe
	if ff != 0 {
		bt = bt + fe
		fd = ff
		goto cT
	}
	goto cQ
cU:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = 25516892
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fi != 0 {
		goto cV
	}
	bx = bu
cW:
	if bx == 4 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	goto s
cR:
	m.StepsLeft = b - 1
	hA = Fn6955(m, l3, 1)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto cU
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	hC = *(*int32)(unsafe.Add(a, uint32(l3)))
	fg = hC
	fh = hB
	goto cS
cV:
	bv = bu
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(bv)))
	if n == 0 {
		goto g
	}
	al = n & -1048576
	hG = *(*int32)(unsafe.Add(a, uint32(al)))
	if hG != 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(al)+32))
	hH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bw)+8))))
	if hH == 0 {
		goto g
	}
	hI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(hI)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto g
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+16)))
	if hJ == 1 {
		goto cY
	}
cZ:
	hN = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, hN, n, hP)
	a = m.M
	b = m.StepsLeft
g:
	fj = bv + 4
	if uint32(fj) < uint32(bu+fi<<2) {
		bv = fj
		goto cX
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = hQ
	goto cW
cY:
	hK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+68))
	hM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if hL != hM {
		goto g
	}
	goto cZ
cJ:
	bz = by
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(bz)))
	if o == 0 {
		goto h
	}
	am = o & -1048576
	hT = *(*int32)(unsafe.Add(a, uint32(am)))
	if hT != 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(am)+32))
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)+8))))
	if hU == 0 {
		goto h
	}
	hV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(hV)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto h
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+16)))
	if hW == 1 {
		goto c1
	}
c2:
	h0 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, h0, o, h2)
	a = m.M
	b = m.StepsLeft
h:
	fm = bz + 4
	if uint32(fm) < uint32(by+fl<<2) {
		bz = fm
		goto c0
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = h3
	goto cK
c1:
	hX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+68))
	hZ = *(*int32)(unsafe.Add(a, uint32(eL)))
	if hY != hZ {
		goto h
	}
	goto c2
cL:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto cM
aQ:
	h6 = m.G1
	bD = bC
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == 0 {
		goto i
	}
	an = p & -1048576
	h7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if h7 != 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(an)+32))
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)+8))))
	if h8 == 0 {
		goto i
	}
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(h9)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto i
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+16)))
	if ia == 1 {
		goto c4
	}
c5:
	ie = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ie, p, ih)
	a = m.M
	b = m.StepsLeft
i:
	fp = bD + 4
	if uint32(fp) < uint32(bC+fo<<2) {
		bD = fp
		goto c3
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = ii
	goto aR
c4:
	ib = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+68))
	id = *(*int32)(unsafe.Add(a, uint32(h6+172)))
	if ic != id {
		goto i
	}
	goto c5
aS:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	goto aT
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, dz, b, F, dA, dB, f, dC, V, dD, bA, bB, bC, dE, dF, dG int32
	var aH, dH, dI, dJ, dK, dL, bD, W, bE, aI, dM, dN, dO, dP, aJ, aK int32
	var X, dQ, h, dR, dS, dT, dU, dV, dW, dX, dY, bF, dZ, bG, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, p, G, l, bH, ec, bI int32
	var bJ, aL, bK, ed, bL, ee, H, ef, q, Y, j, bM, eg, eh, ei, aM int32
	var bN, bO, ej, ek, el, em, en, eo, bP, r, bQ, ep, eq, er, es, s int32
	var bR, u, et, bS, Z, eu, ev, ew, ex, bT, bU, aN, bV, ey, ez, eA int32
	var bW, bX, eB, eC, eD, eE, eF, eG, bY, eH, eI, eJ, eK, bZ, v, eL int32
	var eM, b0, b1, b2, aO, b3, Q, eN, g, eO, eP, b4, eQ, b5, eR, eS int32
	var eT, b6, eU, eV, aa, eW, eX, eY, eZ, e0, ab, e1, b7, aP, b8, ac int32
	var aQ, b9, e2, e3, ca, e4, e5, e6, e7, cb, cc, e8, e9, fa, fb, fc int32
	var fd, cd, fe, ff, fg, fh, ce, w, ad, x, fi, i, aR, cf, fj, fk int32
	var fl, cg, ch, ci, cj, ck, fm, aS, aT, cl, ae, cm, cn, co, fn, fo int32
	var cp, cq, fp, cr, af, aU, ag, fq, fr, I, ah, fs, ft, fu, ai, aV int32
	var fv, aW, fw, cs, ct, aX, J, K, cu, fx, cv, aj, cw, fy, aY, cx int32
	var fz, cy, cz, cA, fA, aZ, cB, fB, cC, cD, fC, fD, fE, fF, fG, cE int32
	var cF, C, fH, fI, fJ, fK, fL, fM, fN, fO, ak, fP, fQ, cG, fR, fS int32
	var R, fT, fU, fV, fW, fX, fY, fZ, n, cH, cI, f0, cJ, f1, f2, al int32
	var cK, f3, am, f4, cL, cM, a0, a1, a2, f5, k, cN, cO, cP, cQ, a3 int32
	var an, a4, f6, f7, f8, f9, cR, ao, ga, gb, gc, gd, ap, a5, ge, gf int32
	var gg, gh, y, cS, cT, a6, gi, cU, gj, gk, gl, aq, a7, cV, gm, cW int32
	var ar, as, z, at, cX, a8, gn, gp, gq, gr, gs, gt, gu, gv, gw, cY int32
	var a9, cZ, S, gx, gy, L, au, gz, ba, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, c0, gJ, bb, gK, c1, c2, gL, bc, bd, gM, gN, c3, gO, c4 int32
	var be, c5, gP, c6, av, gQ, c7, gR, c8, gS, gT, gU, aw, gV, c9, gW int32
	var ax, gX, gY, da, gZ, g0, g1, g2, g3, g4, g5, g6, ay, bf, db, g7 int32
	var dc, az, aA, A, aB, dd, bg, g8, g9, ha, hb, hc, hd, he, hf, hg int32
	var de, bh, df, T, hh, hi, N, aC, hj, bi, hk, hl, hm, hn, ho, hp int32
	var hq, hr, hs, dg, ht, bj, dh, hu, hv, hw, hx, hy, hz, aD, hA, hB int32
	var hC, d, bk, hD, di, dj, hE, hF, dk, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, bl, bm, hO, t, hP, hQ, O, hR, bn, dl, hS, bo, hT, bp, dm int32
	var hU, bq, dn, do, hV, hW, br, hX, hY, hZ, h0, h1, e, bs, bt, h2 int32
	var dp, dq, h3, h4, dr, h5, h6, h7, h8, h9, ia, ib, aE, ic, id, bu int32
	var ie, D, U, ig, ih int32
	var ds, bv, ii, B, E, dt, du, P, dv, dw, dx, bw, ij, bx, ik, il int64
	var im, dy, aF, in, by, io, aG, ip, bz, iq int64
	var ir float64
	_, _, _ = gZ, hD, hG
	o = 0
	dz = m.G0
	b = dz - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	F = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
	dB = m.G0
	f = dB - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	dC = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(dC)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	m.StepsLeft = c - 1
	V = Fn6851(m, l0, 25380976, 8637760, f+16)
	a = m.M
	c = m.StepsLeft
	if V == o {
		goto O
	}
	bA = V + 16
	*(*int64)(unsafe.Add(a, uint32(bA))) = -541165879296
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if bB&512 != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dG
	aI = bA
R:
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(o|dM) | -541165879288
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aJ = dO
	aK = dN
	X = dP
v:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	if X == 0 {
		D = b
		U = o
		goto m
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ds&-4294967296 == -489626271744 {
		goto S
	}
	dQ = m.G0
	h = dQ - 16
	m.G0 = h
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	if bv&-4294967296 == -498216206336 {
		goto T
	}
	B = bv
U:
	E = B & -4294967296
	if E != -541165879296 {
		goto V
	}
	m.StepsLeft = c - 1
	dV = Fn1778(m, l0, base.I32_wrap_i64(B), 0)
	a = m.M
	c = m.StepsLeft
	p = dV
b:
	m.G0 = h + 16
	G = p
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	l = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	if G == 0 {
		goto X
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ec&8 != 0 {
		goto Y
	}
	m.StepsLeft = c - 1
	bI = Fn6706(m, l0, G)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	if bI == 0 {
		goto Z
	}
	aL = b + 128
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	ed = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ed
	if l4 == bK {
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25377376
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 8
	bP = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eo
	r = b + 92
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	dv = P & -4294967296
	if dv != -523986010112 {
		goto ac
	}
ad:
	fZ = m.G0
	n = fZ - 16
	m.G0 = n
	cH = 1
	cI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cI == 0 {
		a6 = cH
		goto w
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(r)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f1 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+1888))
	al = f0
	cK = cI << 3
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if f2 == f3 {
		goto af
	}
	cS = 8
	cT = cK - cS
	if cT != 0 {
		al = al + cS
		cK = cT
		goto ae
	}
	a6 = cH
w:
	m.StepsLeft = c - 1
	gi = Fn1699(m, l0, aL, a6, l4)
	a = m.M
	c = m.StepsLeft
	cU = gi
ag:
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25377376
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	gj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	gl = m.G0
	aq = gl - 16
	m.G0 = aq
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	cV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cV != 0 {
		goto ah
	}
	bb = a7
ai:
	if bb != 8 {
		goto aj
	}
ak:
	m.G0 = aq + 16
	gK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c1 = gK
al:
	if c1 == 0 {
		goto x
	}
	il = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = il | -498216206336
	c2 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gL
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+48)))
	if bd == 0 {
		goto y
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bc+52)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM+8)))
	c3 = *(*int32)(unsafe.Add(a, uint32(gN+20)))
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(gO) <= uint32(c3) {
		goto y
	}
	c4 = bd + 8
	if c4 != 0 {
		goto am
	}
	be = 4
an:
	if be != 0 {
		goto ao
	}
	c5 = 4
ap:
	gP = *(*int32)(unsafe.Add(a, uint32(c3<<2+c5)))
	c6 = gP & -8
	if c6 == 0 {
		goto o
	}
	av = c6
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if gQ != 14 {
		goto ar
	}
	gR = *(*int32)(unsafe.Add(a, uint32(av)))
	c8 = *(*int32)(unsafe.Add(a, uint32(gR)+24))
	if c8 == 0 {
		goto o
	}
	dy = base.I64_extend_i32_u(c8) | -498216206336
as:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 200
	da = 1
	m.StepsLeft = c - 1
	gZ = Fn6969(m, l0, b+88, b+116, 8637704, b+208, 0, da)
	a = m.M
	c = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3
	dh = da
at:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hz
	if dh != 0 {
		bu = b
		goto au
	}
z:
	aD = b + 76
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if hA <= 1 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l0 + 52
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hN
	bl = b + 208
	bm = 0
	hO = m.G0
	t = hO - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l0 + 12
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + 4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hP
	m.StepsLeft = c - 1
	hQ = Fn6741(m, l0, bl)
	a = m.M
	c = m.StepsLeft
	if hQ == bm {
		br = bm
		goto A
	}
	O = l0 + 1128
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if O == hR {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = hS
	bo = l0 + 1104
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bo == hT {
		goto ay
	}
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if O == hU {
		goto aA
	}
aB:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = do
	hV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if hV == do {
		br = 1
		goto A
	}
	m.StepsLeft = c - 1
	hW = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	br = hW
A:
	hX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hY
	m.G0 = t + 16
	if br == 0 {
		goto aC
	}
	h1 = m.G0
	e = h1 - 96
	m.G0 = e
	bs = 1
	bt = *(*int32)(unsafe.Add(a, uint32(aD)))
	aG = *(*int64)(unsafe.Add(a, uint32(bt+16)))
	if base.I32_wrap_i64(aG)&bs != 0 {
		aE = bs
		goto p
	}
	if base.B2i32(aG&8 == 0) == 0 {
		goto aD
	}
	dp = 32
	ip = *(*int64)(unsafe.Add(a, uint32(bt+dp)))
	dq = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dq
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ip
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dq
	bz = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = bz
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0 + 56
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = h4
	iq = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = iq
	m.StepsLeft = c - 1
	h5 = Fn5157(m, l0, e+dp, 8637704, e+40, e+16, dr)
	a = m.M
	c = m.StepsLeft
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h8))) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	aE = h5
p:
	m.G0 = e + 96
	ic = *(*int32)(unsafe.Add(a, uint32(b)+200))
	id = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
	if aE == 0 {
		D = b
		U = o
		goto m
	}
	bu = b
au:
	ie = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	D = bu
	U = ie
m:
	ig = *(*int32)(unsafe.Add(a, uint32(D)+68))
	ih = *(*int32)(unsafe.Add(a, uint32(D)+72))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ih
	m.G0 = D + 336
	m.StepsLeft = c
	return U
O:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	aJ = dD
	aK = l0 + 12
	X = o
	goto v
q:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	aH = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aH
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dH
	m.StepsLeft = c - 1
	dI = Fn1962(m, l0, f+24)
	a = m.M
	c = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bD = 0
	if dI != 0 {
		goto aE
	}
	W = bD
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aH
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bE
	if W == 0 {
		aJ = bE
		aK = aH
		X = bD
		goto v
	}
	aI = W + 16
	goto R
P:
	if bB&1024 == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+832)))
	if dE&1 != 0 {
		goto q
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+961)))
	if dF != 0 {
		goto q
	}
	goto Q
aE:
	W = dJ
	goto aF
S:
	G = base.I32_wrap_i64(ds)
	goto W
aG:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[11])))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+1300))
	p = eb
	goto b
aH:
	d7 = *(*int32)(unsafe.Add(a, uint32(h)))
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	p = 0
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 52
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dR
	m.StepsLeft = c - 1
	dS = Fn6869(m, l0, 3, h+8)
	a = m.M
	c = m.StepsLeft
	if dS == 0 {
		goto aH
	}
	ii = *(*int64)(unsafe.Add(a, uint32(h)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	B = ii
	goto U
aI:
	if uint64(B) <= 18446743528248705023 {
		goto aJ
	}
	if E <= -493921239041 {
		goto aK
	}
	if E != -493921239040 {
		goto aL
	}
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(B)
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 32
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d0
	m.StepsLeft = c - 1
	d1 = Fn5390(m, l0, h+8, 10)
	a = m.M
	c = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	p = d1
	goto b
V:
	if E != -489626271744 {
		goto aI
	}
	p = base.I32_wrap_i64(B)
	goto b
aJ:
	m.StepsLeft = c - 1
	dW = Fn1790(m, l0, base.F64_reinterpret_i64(B), 10)
	a = m.M
	c = m.StepsLeft
	p = dW
	goto b
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[11])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+2112))
	p = d6
	goto b
aK:
	if E == -532575944704 {
		goto aG
	}
	if E != -515396075520 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[11])))
	if base.I32_wrap_i64(B) != 0 {
		goto aM
	}
	bF = 544
aN:
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+bF)))
	p = dZ
	goto b
aM:
	bF = 1876
	goto aN
aL:
	if E != -485331304448 {
		goto B
	}
	bG = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, bG)
	a = m.M
	c = m.StepsLeft
	p = bG
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	goto z
x:
	dh = 0
	goto at
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25377376
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g5
	g6 = m.G0
	ay = g6 - 16
	m.G0 = ay
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	db = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if db != 0 {
		goto aO
	}
	bj = bf
aP:
	if bj != 8 {
		goto aQ
	}
aR:
	m.G0 = ay + 16
	goto x
o:
	gY = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	im = *(*int64)(unsafe.Add(a, uint32(gY+16)))
	dy = im
	goto as
y:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	c9 = 0
	gW = m.G0
	ax = gW - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(ax))) = c9
	m.StepsLeft = c - 1
	gX = Fn10873(m, 8584077, ax)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = gX
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	gU = m.G0
	aw = gU - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(aw))) = ac
	m.StepsLeft = c - 1
	gV = Fn10873(m, 8584077, aw)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = gV
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	gS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	goto z
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int32)(unsafe.Add(a, uint32(l))) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 132
	aL = b + 128
	goto aa
ab:
	bL = 0
	ee = m.G0
	H = ee - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bL
	ef = 45
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(ef)
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	m.StepsLeft = c - 1
	q = Fn6850(m, l0, 25372728, 8637760, H)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto aU
	}
aV:
	m.G0 = H + 16
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	c1 = q
	goto al
aW:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	if Y != 0 {
		goto aX
	}
	dt = -532575944704
aY:
	*(*int64)(unsafe.Add(a, uint32(q+16))) = dt
	if Y == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)))
	if j == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if bM != q {
		goto aZ
	}
	eg = *(*int32)(unsafe.Add(a, uint32(j)+192))
	switch eg {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
aZ:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if ej != 1 {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if ek != 0 {
		goto f
	}
	if bM != 0 {
		goto a2
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(j)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = q
	em = *(*int32)(unsafe.Add(a, uint32(j)+172))
	en = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(em) < uint32(en) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3388(m, j, 21)
	a = m.M
	c = m.StepsLeft
f:
	du = -541165879296
	*(*int64)(unsafe.Add(a, uint32(q+40))) = base.I64_extend_i32_u(bL) | du
	*(*int64)(unsafe.Add(a, uint32(q+32))) = base.I64_extend_i32_u(int32(1)) | du
	goto aV
aX:
	dt = base.I64_extend_i32_u(Y) | -489626271744
	goto aY
D:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = 0
	bN = 1
	if uint32(aM) <= uint32(bN) {
		goto a4
	}
	bO = aM
a5:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = bO
	goto f
a0:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aM = ei
	goto D
a1:
	eh = *(*int32)(unsafe.Add(a, uint32(j)+196))
	aM = eh + 1
	goto D
a4:
	bO = bN
	goto a5
a2:
	m.StepsLeft = c - 1
	el = Fn1126(m, j+160, j+188)
	a = m.M
	c = m.StepsLeft
	if el == 0 {
		goto aW
	}
	goto a3
ac:
	if dv != -498216206336 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b + 108
	bR = base.I32_wrap_i64(P)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bR
	u = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -523986010112
	et = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bS = b + 288
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = et
	Z = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Z
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[11])))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+2052))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ex
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 276
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P&4294967295 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bS
	bT = b + 208
	bU = b + 284
	aN = b + 296
	bV = b + 316
	ey = *(*int32)(unsafe.Add(a, uint32(bR)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bW = *(*int32)(unsafe.Add(a, uint32(eA)+20))
	if bW != 0 {
		goto a7
	}
a8:
	m.StepsLeft = c - 1
	eB = Fn6978(m, l0, bV, bT, bU, aN)
	a = m.M
	c = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	if eB != 0 {
		goto E
	}
	R = 0
n:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	if R == 0 {
		goto C
	}
	goto ad
a6:
	if 18446743528248705024 <= uint64(P) {
		goto a9
	}
	bQ = 0
ba:
	switch bQ {
	case 0, 2:
		s = 8463970
		goto a
	default:
	case 4:
		goto bb
	case 6:
		goto bc
	case 8:
		goto bd
	case 10:
		goto be
	case 12:
		goto bf
	case 13:
		goto bg
	case 14:
		goto bh
	case 15:
		goto bi
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8529355
	*(*int32)(unsafe.Add(a, uint32(b))) = 8408791
	m.StepsLeft = c - 1
	Fn11038(m, l0, 69, b, 1)
	a = m.M
	c = m.StepsLeft
	goto C
bd:
	s = 8477382
	goto a
be:
	s = 8534366
	goto a
bf:
	ep = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P))))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	s = es
	goto a
bg:
	s = 8411591
	goto a
bi:
	s = 8479425
	goto a
bh:
	s = 8493787
	goto a
bb:
	s = 8480040
	goto a
bc:
	s = 8529440
	goto a
a9:
	bQ = base.I32_wrap_i64(int64(uint64(P)>>32)) & 15
	goto ba
E:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	dx = dw & -4294967296
	if dx == -523986010112 {
		goto bj
	}
	if dx != -498216206336 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = F
	*(*uint32)(unsafe.Add(a, uint32(b)+272)) = uint32(dw)
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 204
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = 34359738368
	b0 = 1
	b1 = l0 | b0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b1
	b2 = b + 228
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eM
	aO = b + 272
	b3 = 8
	Q = 0
	eN = m.G0
	g = eN - 96
	m.G0 = g
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 36
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 27
	b4 = 25361960
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b + 212
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eP
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b5 = g + b3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b3
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = eO
	*(*int32)(unsafe.Add(a, uint32(g)+83)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = Q
	m.StepsLeft = c - 1
	eR = Fn6680(m, b5, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b4
	eS = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if b6 != 0 {
		goto bl
	}
bm:
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV
	m.G0 = g + 96
	if eR == 0 {
		goto bn
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aa == 0 {
		ak = b0
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(aa) <= uint32(eW) {
		goto F
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	eY = Fn1749(m, r, aa-eX)
	a = m.M
	c = m.StepsLeft
	if eY != 0 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	ak = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 25358724
	fP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	cG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if b2 != cG {
		goto bo
	}
bp:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	R = ak
	goto n
bq:
	m.StepsLeft = c - 1
	eE = m.T0[bX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bV, bT, bU, aN)
	a = m.M
	c = m.StepsLeft
	eF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	if eE != 0 {
		goto E
	}
	R = 0
	goto n
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if bX != 0 {
		goto bq
	}
	goto a8
bj:
	R = 1
	goto n
bk:
	bw = *(*int64)(unsafe.Add(a, uint32(aN)))
	if 18446743528248705024 <= uint64(bw) {
		goto br
	}
	bY = 0
bs:
	switch bY {
	case 0, 2:
		bZ = 8463970
		goto G
	default:
	case 4:
		goto bt
	case 6:
		goto bu
	case 8:
		goto bv
	case 10:
		goto bw
	case 12:
		goto bx
	case 13:
		goto by
	case 14:
		goto bz
	case 15:
		goto bA
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8529355
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8408791
	m.StepsLeft = c - 1
	Fn11038(m, l0, 69, b+16, 1)
	a = m.M
	c = m.StepsLeft
	R = 0
	goto n
G:
	v = bZ
	goto c
bv:
	bZ = 8477382
	goto G
bw:
	v = 8534366
	goto c
bx:
	eH = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bw))))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	v = eK
	goto c
by:
	v = 8411591
	goto c
bA:
	v = 8479425
	goto c
bz:
	v = 8493787
	goto c
bt:
	v = 8480040
	goto c
bu:
	v = 8529440
	goto c
br:
	bY = base.I32_wrap_i64(int64(uint64(bw)>>32)) & 15
	goto bs
bl:
	m.StepsLeft = c - 1
	Fn1062(m, b6)
	a = m.M
	c = m.StepsLeft
	goto bm
bn:
	ak = 0
	goto r
F:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 2
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = -523986010112
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	e1 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int32)(unsafe.Add(a, uint32(l))) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 156
	b7 = b + 328
	aP = b + 176
	b8 = b + 196
	ac = ab
	aQ = ab
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(b9) <= uint32(ac) {
		goto aT
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+aQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e3
	ca = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(ca) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = u
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b + 320
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	if cb != 0 {
		goto bC
	}
bD:
	m.StepsLeft = c - 1
	e8 = Fn6978(m, l0, aO, b7, b8, aP)
	a = m.M
	c = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	if e8 != 0 {
		goto H
	}
	C = 0
g:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO
	ak = C
	goto r
H:
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(b)+180)))
	if ij<<32 != -489626271744 {
		goto bE
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ad&1 != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad
	ah = ad
bG:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[11])))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+1888))
	if fu != ah {
		goto bH
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*uint32)(unsafe.Add(a, uint32(b)+152)) = uint32(ik)
	fv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aW = fv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	if aW == 0 {
		goto aS
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cs = fw + aW<<3
	*(*int32)(unsafe.Add(a, uint32(cs-8))) = ah
	ct = cs - 4
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aX
	if aX == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(aX&-1048576)))
	if J == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ct
	K = J + 32
	cu = b + 320
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(J)+273)))
	if fx != 1 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+256))
	cw = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cw != 0 {
		goto bI
	}
bJ:
	cA = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if cA != 0 {
		goto bK
	}
bL:
	fC = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if fC != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if uint32(fF) < uint32(fG) {
		goto h
	}
	m.StepsLeft = c - 1
	Fn3388(m, J, 28)
	a = m.M
	c = m.StepsLeft
h:
	cE = 1
	cF = ac + cE
	if aa != cF {
		ac = cF
		aQ = aQ + 4
		goto bB
	}
	C = cE
	goto g
bO:
	m.StepsLeft = c - 1
	fb = m.T0[cc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aO, b7, b8, aP)
	a = m.M
	c = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	if fb != 0 {
		goto H
	}
	C = 0
	goto g
bC:
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if cc != 0 {
		goto bO
	}
	goto bD
bE:
	bx = *(*int64)(unsafe.Add(a, uint32(aP)))
	if 18446743528248705024 <= uint64(bx) {
		goto bP
	}
	cd = 0
bQ:
	switch cd {
	case 0, 2:
		ce = 8463970
		goto I
	default:
	case 4:
		goto bR
	case 6:
		goto bS
	case 8:
		goto bT
	case 10:
		goto bU
	case 12:
		goto bV
	case 13:
		goto bW
	case 14:
		goto bX
	case 15:
		goto bY
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8493787
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8408791
	m.StepsLeft = c - 1
	Fn11038(m, l0, 69, b+48, 1)
	a = m.M
	c = m.StepsLeft
	C = 0
	goto g
I:
	w = ce
	goto d
bT:
	ce = 8477382
	goto I
bU:
	w = 8534366
	goto d
bV:
	fe = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bx))))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	w = fh
	goto d
bW:
	w = 8411591
	goto d
bY:
	w = 8479425
	goto d
bX:
	w = 8493787
	goto d
bR:
	w = 8480040
	goto d
bS:
	w = 8529440
	goto d
bP:
	cd = base.I32_wrap_i64(int64(uint64(bx)>>32)) & 15
	goto bQ
bF:
	x = int32(uint32(ad) >> 1)
	fi = m.G0
	i = fi - 32
	m.G0 = i
	if 256 <= uint32(x) {
		goto bZ
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[9])))
	cg = *(*int32)(unsafe.Add(a, uint32(fl+x<<2)+uint32(_consts[15])))
	if cg != 0 {
		ag = cg
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	cj = i + 28
	ck = i + 16
b0:
	aS = cj
	aT = ck
	cl = 1
	ae = x
b1:
	cm = aS - aT
	if cm <= 9 {
		goto b2
	}
b3:
	m.StepsLeft = c - 1
	fo = Fn622(m, aT, ae)
	a = m.M
	c = m.StepsLeft
	cp = fo
b4:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cq
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cq)
	if cl != 0 {
		goto b5
	}
b6:
	cr = i + 16
	m.StepsLeft = c - 1
	af = Fn6707(m, l0, cr, cp-cr, i+8)
	a = m.M
	c = m.StepsLeft
	if af == 0 {
		I = af
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(aU)+892)) = af
	*(*float64)(unsafe.Add(a, uint32(aU)+880)) = base.F64_convert_i32_s(x)
	*(*int32)(unsafe.Add(a, uint32(aU)+888)) = 10
	I = af
s:
	m.G0 = i + 32
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	if I != 0 {
		ah = I
		goto bG
	}
	C = 0
	goto g
J:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if fq&8 != 0 {
		I = ag
		goto s
	}
	m.StepsLeft = c - 1
	fr = Fn6706(m, l0, ag)
	a = m.M
	c = m.StepsLeft
	I = fr
	goto s
b7:
	fm = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(fm)
	aS = ci
	aT = i + 16 | 1
	cl = 0
	ae = 0 - x
	goto b1
t:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	ci = i + 28
	if x < ch {
		goto b7
	}
	cj = ci
	ck = i + 16
	goto b0
bZ:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cf = *(*int32)(unsafe.Add(a, uint32(aR)+892))
	if cf == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)+888))
	if fj != 10 {
		goto t
	}
	ir = *(*float64)(unsafe.Add(a, uint32(aR)+880))
	if base.F64_ne(ir, base.F64_convert_i32_s(x)) != 0 {
		goto t
	}
	ag = cf
	goto J
b2:
	cn = 1
	co = int32(uint32((32-base.I32_clz(ae|cn))*1233) >> 12)
	fn = *(*int32)(unsafe.Add(a, uint32(co<<2)+uint32(_consts[16])))
	if cm < co-base.B2i32(uint32(ae) < uint32(fn))+cn {
		cp = aS
		goto b4
	}
	goto b3
b5:
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	goto b6
bH:
	ai = 0
	m.StepsLeft = c - 1
	aV = Fn5450(m, l0, ah, ai)
	a = m.M
	c = m.StepsLeft
	if aV == ai {
		C = ai
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	m.StepsLeft = c - 1
	Fn11038(m, l0, 672, b+32, 1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aV)
	a = m.M
	c = m.StepsLeft
	C = ai
	goto g
b8:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	fy = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aY = fy
	cx = cw << 2
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(cv-fz) <= 1048575 {
		goto h
	}
	cy = 4
	cz = cx - cy
	if cz != 0 {
		aY = aY + cy
		cx = cz
		goto b9
	}
	goto bJ
bK:
	fA = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	aZ = fA
	cB = cA << 2
ca:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(cv-fB) <= 1048575 {
		goto h
	}
	cC = 4
	cD = cB - cC
	if cD != 0 {
		aZ = aZ + cC
		cB = cD
		goto ca
	}
	goto bL
bM:
	m.StepsLeft = c - 1
	fD = Fn1535(m, K, J+60)
	a = m.M
	c = m.StepsLeft
	if fD == 0 {
		goto b8
	}
	goto bN
bo:
	m.StepsLeft = c - 1
	Fn1062(m, cG)
	a = m.M
	c = m.StepsLeft
	goto bp
cb:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	cU = 0
	goto ag
af:
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if f4&16 != 0 {
		goto cc
	}
	m.StepsLeft = c - 1
	a0 = Fn5955(m, am, l0)
	a = m.M
	c = m.StepsLeft
	a1 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a2
	if a0 == 0 {
		goto cb
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = a0
	cN = f5
	cO = a2
	cP = a1
cd:
	cQ = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[11])))
	an = *(*int32)(unsafe.Add(a, uint32(a3)+972))
	if k == an {
		y = cQ
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if a4 != f6 {
		goto K
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f7&8 != 0 {
		goto ce
	}
cf:
	m.StepsLeft = c - 1
	f9 = Fn5958(m, k, an)
	a = m.M
	c = m.StepsLeft
	if f9 != 0 {
		y = cQ
		goto e
	}
K:
	cR = 3
	ao = *(*int32)(unsafe.Add(a, uint32(a3)+272))
	if k == ao {
		y = cR
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if a4 != ga {
		goto L
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gb&8 != 0 {
		goto cg
	}
ch:
	m.StepsLeft = c - 1
	gd = Fn5958(m, k, ao)
	a = m.M
	c = m.StepsLeft
	if gd != 0 {
		y = cR
		goto e
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(a3)+1768))
	if ap != k {
		goto ci
	}
cj:
	y = 5
e:
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO
	a6 = y
	goto w
cc:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = am
	cL = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cM
	k = am
	cN = cJ
	cO = cM
	cP = cL
	goto cd
ce:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if f8&8 != 0 {
		goto K
	}
	goto cf
cg:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if gc&8 != 0 {
		goto L
	}
	goto ch
ci:
	a5 = 0
	ge = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a4 != ge {
		y = a5
		goto e
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gf&8 != 0 {
		goto ck
	}
cl:
	m.StepsLeft = c - 1
	gh = Fn5958(m, k, ap)
	a = m.M
	c = m.StepsLeft
	if gh == 0 {
		y = a5
		goto e
	}
	goto cj
ck:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gg&8 != 0 {
		y = a5
		goto e
	}
	goto cl
ah:
	gm = m.G1
	cW = gm + 172
	ar = a7
cm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = ar + 4
	z = *(*int32)(unsafe.Add(a, uint32(as)))
	if z == 0 {
		goto i
	}
	at = z & -1048576
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if cX == 0 {
		goto cn
	}
	S = cX
co:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = as
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(S)+273)))
	if gx != 1 {
		goto i
	}
	gy = *(*int32)(unsafe.Add(a, uint32(S)+60))
	if gy == as {
		goto cp
	}
	m.StepsLeft = c - 1
	Fn1413(m, S+32, aq+12)
	a = m.M
	c = m.StepsLeft
i:
	L = *(*int32)(unsafe.Add(a, uint32(ar)))
	if L == 0 {
		goto k
	}
	au = L & -1048576
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if gz != 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(au)+32))
	gA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)+8))))
	if gA == 0 {
		goto k
	}
	gB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(gB)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto k
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if gC == 1 {
		goto cq
	}
cr:
	gG = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, gG, L, gI)
	a = m.M
	c = m.StepsLeft
k:
	c0 = ar + 8
	if uint32(c0) < uint32(a7+cV<<3) {
		ar = c0
		goto cm
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = gJ
	goto ai
cn:
	a8 = *(*int32)(unsafe.Add(a, uint32(at)+32))
	gn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)+8))))
	if gn == 0 {
		goto i
	}
	gp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(gp)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		a9 = z
		goto M
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	if gq == 1 {
		goto cs
	}
ct:
	gu = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, gu, z, gw)
	a = m.M
	c = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	if cY == 0 {
		goto i
	}
	a9 = cY
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(a9&-1048576)))
	if cZ == 0 {
		goto i
	}
	S = cZ
	goto co
cs:
	gr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+68))
	gt = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gs != gt {
		a9 = z
		goto M
	}
	goto ct
cp:
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = 0
	goto i
cq:
	gD = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+68))
	gF = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gE != gF {
		goto k
	}
	goto cr
aj:
	m.StepsLeft = c - 1
	Fn1062(m, bb)
	a = m.M
	c = m.StepsLeft
	goto ak
am:
	be = c4
	goto an
ao:
	c5 = be
	goto ap
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if c7 != 0 {
		av = c7
		goto aq
	}
	goto o
aO:
	g7 = m.G1
	dc = g7 + 172
	az = bf
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = az + 4
	A = *(*int32)(unsafe.Add(a, uint32(aA)))
	if A == 0 {
		goto j
	}
	aB = A & -1048576
	dd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dd == 0 {
		goto cv
	}
	T = dd
cw:
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aA
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(T)+273)))
	if hh != 1 {
		goto j
	}
	hi = *(*int32)(unsafe.Add(a, uint32(T)+60))
	if hi == aA {
		goto cx
	}
	m.StepsLeft = c - 1
	Fn1413(m, T+32, ay+12)
	a = m.M
	c = m.StepsLeft
j:
	N = *(*int32)(unsafe.Add(a, uint32(az)))
	if N == 0 {
		goto l
	}
	aC = N & -1048576
	hj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if hj != 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	if hk == 0 {
		goto l
	}
	hl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC+int32(uint32(N)>>6)&16380-192)))))
	if int32(uint32(hl)>>(uint(int32(uint32(N)>>3))%32))&1 != 0 {
		goto l
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	if hm == 1 {
		goto cy
	}
cz:
	hq = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(N&-4096)+4)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, hq, N, hs)
	a = m.M
	c = m.StepsLeft
l:
	dg = az + 8
	if uint32(dg) < uint32(bf+db<<3) {
		az = dg
		goto cu
	}
	ht = *(*int32)(unsafe.Add(a, uint32(r)))
	bj = ht
	goto aP
cv:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	g8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)+8))))
	if g8 == 0 {
		goto j
	}
	g9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(g9)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		bh = A
		goto N
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if ha == 1 {
		goto cA
	}
cB:
	he = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, he, A, hg)
	a = m.M
	c = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	if de == 0 {
		goto j
	}
	bh = de
N:
	df = *(*int32)(unsafe.Add(a, uint32(bh&-1048576)))
	if df == 0 {
		goto j
	}
	T = df
	goto cw
cA:
	hb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+68))
	hd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if hc != hd {
		bh = A
		goto N
	}
	goto cB
cx:
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = 0
	goto j
cy:
	hn = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+68))
	hp = *(*int32)(unsafe.Add(a, uint32(dc)))
	if ho != hp {
		goto l
	}
	goto cz
aQ:
	m.StepsLeft = c - 1
	Fn1062(m, bj)
	a = m.M
	c = m.StepsLeft
	goto aR
av:
	hB = 8637704
	hC = m.G0
	d = hC - 96
	m.G0 = d
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int64)(unsafe.Add(a, uint32(bk+16)))
	if base.I32_wrap_i64(aF)&1 != 0 {
		goto u
	}
	if base.B2i32(aF&8 == 0) == 0 {
		goto cC
	}
	di = 32
	in = *(*int64)(unsafe.Add(a, uint32(bk+di)))
	dj = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = in
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = hE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dj
	by = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 60
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0 + 56
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hF
	io = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = io
	m.StepsLeft = c - 1
	hG = Fn5157(m, l0, d+di, 8637704, d+40, d+16, dk)
	a = m.M
	c = m.StepsLeft
	hH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	hI = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
u:
	m.G0 = d + 96
	D = b
	U = o
	goto m
cC:
	if aF&16 != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(bk+16))) = aF&4294967278 | -541165879280
	m.StepsLeft = c - 1
	hD = Fn1950(m, l0, aD, hB, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	goto u
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bn + 3816
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dl
	*(*int32)(unsafe.Add(a, uint32(dl))) = O
	*(*int32)(unsafe.Add(a, uint32(bn)+3820)) = O
	goto ax
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bp + 3936
	dm = *(*int32)(unsafe.Add(a, uint32(bp)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dm
	*(*int32)(unsafe.Add(a, uint32(dm))) = bo
	*(*int32)(unsafe.Add(a, uint32(bp)+3940)) = bo
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bq + 3816
	dn = *(*int32)(unsafe.Add(a, uint32(bq)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dn
	*(*int32)(unsafe.Add(a, uint32(dn))) = O
	*(*int32)(unsafe.Add(a, uint32(bq)+3820)) = O
	goto aB
aC:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h0
	D = b
	U = o
	goto m
aD:
	if aG&16 != 0 {
		aE = bs
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(bt+16))) = aG&4294967278 | -541165879280
	m.StepsLeft = c - 1
	h2 = Fn1950(m, l0, aD, bl, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	aE = h2
	goto p
}
func Fn7628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cZ, c, c0, S, c1, c2, ao, c3, c4, ap, a4, B, c5, c6, c7, c8 int32
	var l, d, a5, aq, a6, a7, a8, c9, a9, e, J, T, i, ba, bb, bc int32
	var v, s, da, n, db, ar, bd, be, bf, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, f, bg, bh, bi, w, j, do, o, dp, as, bj int32
	var bk, bl, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, C, bm int32
	var t, bn, dC, p, dD, at, bo, bp, bq, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, D, br, bs, dQ, au, bt, bu, dR, av, h, bv int32
	var bw, dS, bx, by, bz, bA, K, dT, dU, dV, bB, x, u, dW, q, dX int32
	var aw, bC, bD, bE, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var g, bF, ea, eb, U, ax, y, ec, bG, ed, P, Q, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, z, bH, bI, bJ, bK, L, bL, eo, ep, eq int32
	var bM, er, es, bN, et, ay, bO, bP, bQ, bR, V, eu, bS, az, bT, W int32
	var bU, bV, ev, ew, bW, bX, X, ex, bY, aA, bZ, Y, b0, b1, ey, ez int32
	var b2, Z, eA, b3, aB, b4, aa, b5, b6, eB, eC, b7, ab, eD, b8, aC int32
	var b9, ac, ca, cb, eE, eF, cc, eG, aD, eH, eI, cd, eJ, eK, aE, E int32
	var eL, ce, cf, eM, aF, cg, eN, R, ad, eO, aG, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, ch, eY, ci, cj, ck, cl, eZ, e0, cm, e1, ae, cn int32
	var af, co, ag, ah, aH, ai, cp, F, aI, aj, aJ, cq, cr, aK, cs, aL int32
	var e2, ct, e3, e4, cu, cv, cw, e5, cx, cy, aM, A, e6, cz, cA, ak int32
	var e7, aN, cB, cC, e8, r, al, e9, aO, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, G, cD, fj, cE, cF, cG, fk, cH, aP, aQ, aR, cI, cJ, cK int32
	var fl, fm, fn, am, cL, fo, k, an, H, cM, aS, N, cN, fp, fq, cO int32
	var aT, aU, aV, cP, fr, fs, ft, fu, fv, cQ, cR, cS, I, fw, cT, O int32
	var fx, fy, fz, aW, fA, fB int32
	var cU, cV, cW, aX, aY, aZ, a0, a1, a2, cX, a3, cY int64
	cZ = m.G0
	c = cZ - 112
	m.G0 = c
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(c0-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c2
	cU = *(*int64)(unsafe.Add(a, uint32(S+32)))
	cV = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = cV
	if cU&-4294967296 == cV {
		ap = S
		goto v
	}
	ao = base.I32_wrap_i64(cU)
	if ao == 0 {
		ap = S
		goto v
	}
	m.StepsLeft = b - 1
	Fn7638(m, c+44, ao, 8534389)
	a = m.M
	b = m.StepsLeft
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if c3 != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = -523986010112
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = c4
v:
	a4 = c + 87
	m.StepsLeft = b - 1
	Fn7643(m, a4, ap)
	a = m.M
	b = m.StepsLeft
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = B
	m.StepsLeft = b - 1
	c5 = Fn7639(m, l0, c+12, c+80)
	a = m.M
	b = m.StepsLeft
	if c5 == B {
		O = B
		goto f
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(c6)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+81)))
	*(*uint16)(unsafe.Add(a, uint32(c)+77)) = uint16(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(c8)
	l = m.G0
	d = l + -64
	m.G0 = d
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(d)+45)) = cW
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cW
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+76))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a6 = 0
	a7 = base.B2i32(aq == a6)
	if a7|a7 == a6 {
		goto I
	}
J:
	a8 = l + -24 + aq
	c9 = 95
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(c9)
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a9
	if a5 != 0 {
		goto K
	}
L:
	e = c + 44
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 17179869184
	J = l + -40
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	m.StepsLeft = b - 1
	i = Fn8848(m, T, T, 8536756, 2, l+-56)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T < ba {
		goto M
	}
	bc = 8536810
	v = 0
	s = l + -56
	da = m.G0
	n = da - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bc
	if s == v {
		f = v
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 < db {
		f = v
		goto b
	}
	if i == 0 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if base.B2i32(ar&-268435456 != 536870912)&base.B2i32(ar&-536870912 != 1073741824) == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 17
	f = v
b:
	m.G0 = n + 16
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bg {
		goto P
	}
	bi = l + -24
	w = 0
	j = l + -56
	do = m.G0
	o = do - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bi
	if j == w {
		C = w
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dp {
		C = w
		goto c
	}
	if f == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(as&-268435456 != 536870912)&base.B2i32(as&-536870912 != 1073741824) == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 17
	C = w
c:
	m.G0 = o + 16
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bm != 2 {
		av = bm
		h = C
		goto w
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	bn = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dC = m.G0
	p = dC - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bn
	if j == t {
		D = t
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dD {
		D = t
		goto d
	}
	if f == 0 {
		goto S
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(at&-268435456 != 536870912)&base.B2i32(at&-536870912 != 1073741824) == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 17
	D = t
d:
	m.G0 = p + 16
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br != 2 {
		av = br
		h = D
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bs
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dQ
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 17179869184
x:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(dR)
g:
	if f == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b2 != 0 {
		goto V
	}
W:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = 0
	if base.B2i32(aB == b4)|base.B2i32(aB == 25542640) == b4 {
		goto X
	}
Y:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b5 = 0
	if base.B2i32(aa == 25542640)|base.B2i32(aa == b5)|base.B2i32(aa == f+20) == b5 {
		goto Z
	}
aa:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b6
	eB = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(eB != 19700503) != 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if eC != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
k:
	if i == 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b7 != 0 {
		goto ab
	}
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b9 = 0
	if base.B2i32(aC == b9)|base.B2i32(aC == 25542640) == b9 {
		goto ad
	}
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ca = 0
	if base.B2i32(ac == 25542640)|base.B2i32(ac == ca)|base.B2i32(ac == i+20) == ca {
		goto af
	}
ag:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = cb
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cb
	eE = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if base.B2i32(i == 25542640)|base.B2i32(eE != 19700503) != 0 {
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if eF != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
l:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != cc {
		goto ah
	}
ai:
	m.G0 = d - -64
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	switch eG {
	case 0:
		goto aj
	default:
	case 2:
		goto ak
	case 4:
		goto al
	case 6:
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB
	m.G0 = c + 112
	m.StepsLeft = b
	return aW
f:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	if O == 0 {
		goto an
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fz-16))) = base.I64_extend_i32_u(O) | -498216206336
	aW = 1
	goto p
h:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if fw != 0 {
		O = I
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cT == c+56 {
		O = I
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	O = I
	goto f
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cn
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	co = c + 56
	if af == co {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 17179869184
	aH = af
	ai = 0
y:
	if ae == 0 {
		goto ap
	}
	cy = ae
aq:
	aM = 0
	m.StepsLeft = b - 1
	A = Fn1181(m, l0, cy, aM, aM)
	a = m.M
	b = m.StepsLeft
	if A == aM {
		goto z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cz = e6 - 16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ak) < uint32(cA) {
		goto ar
	}
	cE = ai
	cF = cz
as:
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = ak
	cG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cG == 0 {
		goto z
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cH = 0
	aP = fk
	aQ = cH
	aR = cH
	cI = cG << 2
	cJ = cE
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(cK) <= 3 {
		goto au
	}
	am = cJ
av:
	cL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(cL-16)))
	*(*int64)(unsafe.Add(a, uint32(aQ+cL))) = base.I64_extend_i32_u(am) | -489626271744
	k = *(*int32)(unsafe.Add(a, uint32(am&-1048576)))
	if k != 0 {
		goto aw
	}
ax:
	cQ = 4
	cR = cI - cQ
	if cR != 0 {
		aP = aP + cQ
		aQ = aQ + 8
		aR = aR + 1
		cI = cR
		cJ = am
		goto at
	}
z:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cS == c+28 {
		I = A
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	I = A
	goto h
am:
	if l0 != 0 {
		goto ay
	}
az:
	I = B
	goto h
al:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	I = B
	goto h
ak:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	I = B
	goto h
H:
	aD = 0
	eH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	cd = Fn5972(m, l0, ao, eH, eI, aD)
	a = m.M
	b = m.StepsLeft
	if cd == aD {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = base.I64_extend_i32_u(cd) | -489626271744
	aE = 0
	m.StepsLeft = b - 1
	E = Fn1181(m, l0, 1, aE, aE)
	a = m.M
	b = m.StepsLeft
	if E == aE {
		goto q
	}
	eL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ce = eL - 16
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if 2 <= uint32(cf) {
		goto aB
	}
	ci = ce
aC:
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = 1
	cj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	a3 = *(*int64)(unsafe.Add(a, uint32(c+104)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = a3
	if uint64(a3) < 18446743571198377984 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a3)&-1048576)))
	if ck == 0 {
		goto q
	}
	cl = 1
	eZ = *(*int32)(unsafe.Add(a, uint32(cj-16)))
	m.StepsLeft = b - 1
	Fn1174(m, ck, E, cl, int32(uint32(eZ)>>21), cl)
	a = m.M
	b = m.StepsLeft
q:
	O = E
	goto f
I:
	base.MemoryCopy(m, l+-24, c+88, aq)
	goto J
K:
	base.MemoryCopy(m, a9, c+77, a5)
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(e))) = aX
	if ba == 7 {
		goto aD
	}
	bb = 4
aE:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(bb)
	goto l
aD:
	bb = 2
	goto aE
N:
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	f = v
	goto b
O:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = n + 8
	m.StepsLeft = b - 1
	bf = Fn8891(m, bd+20, ar, n+4, be)
	a = m.M
	b = m.StepsLeft
	if bf == -1 {
		goto aF
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dm = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	dn = Fn8846(m, bd, bf, dk, -1, dl, dm, 0, v, s)
	a = m.M
	b = m.StepsLeft
	f = dn
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	f = v
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bc
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if dc == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	dd = Fn8856(m, i, be, n+12, s)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 < de {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(i+12)))
	di = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	dj = Fn8846(m, dd, df, dg, -1, dh, di, 0, v, s)
	a = m.M
	b = m.StepsLeft
	f = dj
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	if bg == 7 {
		goto aG
	}
	bh = 4
aH:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(bh)
	goto k
aG:
	bh = 2
	goto aH
Q:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	C = w
	goto c
R:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = o + 8
	m.StepsLeft = b - 1
	bl = Fn8891(m, bj+20, as, o+4, bk)
	a = m.M
	b = m.StepsLeft
	if bl == -1 {
		goto aI
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	dB = Fn8846(m, bj, bl, dy, -1, dz, dA, 0, w, j)
	a = m.M
	b = m.StepsLeft
	C = dB
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	C = w
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bi
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if dq == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	dr = Fn8856(m, f, bk, o+12, j)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < ds {
		goto B
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	du = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dw = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	dx = Fn8846(m, dr, dt, du, -1, dv, dw, 0, w, j)
	a = m.M
	b = m.StepsLeft
	C = dx
	goto c
w:
	if 0 < av {
		goto aJ
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bw
	m.StepsLeft = b - 1
	dS = Fn8857(m, h, 8528004, l+-60, l+-56)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bw < bx {
		goto aK
	}
	bz = 2
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	switch bA - 104 {
	case 0:
		goto aL
	case 1, 2:
		K = bz
		goto m
	case 3:
		goto aM
	default:
	}
	if bA != 75 {
		K = bz
		goto m
	}
	K = 0
m:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(dT+dU<<2))) = K
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dV + 1
	bB = 8525966
	x = 0
	u = l + -56
	dW = m.G0
	q = dW - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bB
	if u == x {
		g = x
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < dX {
		g = x
		goto e
	}
	if h == 0 {
		goto aN
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if base.B2i32(aw&-268435456 != 536870912)&base.B2i32(aw&-536870912 != 1073741824) == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 17
	g = x
e:
	m.G0 = q + 16
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bF <= 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(e))) = a2
	if bF == 7 {
		goto aQ
	}
	bW = 4
aR:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(bW)
r:
	if h == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bX != 0 {
		goto aS
	}
aT:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bZ = 0
	if base.B2i32(aA == bZ)|base.B2i32(aA == 25542640) == bZ {
		goto aU
	}
aV:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b0 = 0
	if base.B2i32(Y == 25542640)|base.B2i32(Y == b0)|base.B2i32(Y == h+20) == b0 {
		goto aW
	}
aX:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = b1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b1
	ey = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(ey != 19700503) != 0 {
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if ez != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	D = t
	goto d
T:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = p + 8
	m.StepsLeft = b - 1
	bq = Fn8891(m, bo+20, at, p+4, bp)
	a = m.M
	b = m.StepsLeft
	if bq == -1 {
		goto aY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	dP = Fn8846(m, bo, bq, dM, -1, dN, dO, 0, t, j)
	a = m.M
	b = m.StepsLeft
	D = dP
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	D = t
	goto d
aY:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bn
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if dE == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	dF = Fn8856(m, f, bp, p+12, j)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < dG {
		goto C
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	dL = Fn8846(m, dF, dH, dI, -1, dJ, dK, 0, t, j)
	a = m.M
	b = m.StepsLeft
	D = dL
	goto d
U:
	bt = c + 56
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	bu = bs << 2
	if bu == 0 {
		goto x
	}
	base.MemoryCopy(m, bt, au, bu)
	goto x
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(e))) = aZ
	if av == 7 {
		goto aZ
	}
	bv = 4
a0:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(bv)
	goto g
aZ:
	bv = 2
	goto a0
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(e))) = a0
	if bx == 7 {
		goto a1
	}
	by = 4
a2:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(by)
	goto r
a1:
	by = 2
	goto a2
aM:
	K = 3
	goto m
aL:
	K = 1
	goto m
aN:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	g = x
	goto e
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = q + 8
	m.StepsLeft = b - 1
	bE = Fn8891(m, bC+20, aw, q+4, bD)
	a = m.M
	b = m.StepsLeft
	if bE == -1 {
		goto a3
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d8 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	d9 = Fn8846(m, bC, bE, d6, -1, d7, d8, 0, x, u)
	a = m.M
	b = m.StepsLeft
	g = d9
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u))) = 2
	g = x
	goto e
a3:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bB
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+92)))
	if dY == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	dZ = Fn8856(m, h, bD, q+12, u)
	a = m.M
	b = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 < d0 {
		goto D
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	d4 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	d5 = Fn8846(m, dZ, d1, d2, -1, d3, d4, 0, x, u)
	a = m.M
	b = m.StepsLeft
	g = d5
	goto e
aP:
	if g == 0 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)+104))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if eb-1 <= ea {
		goto E
	}
	U = int32(1) << (uint(K) % 32)
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	y = l + -56
	if y == ax {
		goto a5
	}
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < ec {
		goto F
	}
	if g == 0 {
		goto a6
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+104))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if bG == ed-1 {
		goto a7
	}
	P = bG + 1
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+88))
	switch int32(uint32(Q) >> 28) {
	case 0, 6:
		goto a8
	case 1, 7, 14:
		goto a9
	case 2, 4, 5:
		goto ba
	case 3:
		goto bb
	case 8, 9:
		goto bc
	default:
	}
F:
	z = 0
a:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < bH {
		goto bd
	}
	bJ = 2
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	switch bK - 104 {
	case 0:
		goto be
	case 1, 2:
		L = bJ
		goto n
	case 3:
		goto bf
	default:
	}
	if bK != 75 {
		L = bJ
		goto n
	}
	L = 0
n:
	bL = int32(1) << (uint(L) % 32)
	if bL&U == 0 {
		goto bg
	}
	bM = U
bh:
	er = *(*int32)(unsafe.Add(a, uint32(g)+104))
	es = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if er < es-1 {
		U = bM
		goto a4
	}
E:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bN
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = et
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == ay {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 17179869184
G:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(bQ)
	if g == bQ {
		goto r
	}
bj:
	if g == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bR != 0 {
		goto bk
	}
bl:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bT = 0
	if base.B2i32(az == bT)|base.B2i32(az == 25542640) == bT {
		goto bm
	}
bn:
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bU = 0
	if base.B2i32(W == 25542640)|base.B2i32(W == bU)|base.B2i32(W == g+20) == bU {
		goto bo
	}
bp:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = bV
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bV
	ev = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(ev != 19700503) != 0 {
		goto s
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if ew != 19641227 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
s:
	goto r
a5:
	z = 0
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	z = 0
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(y))) = 8
	z = 0
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(y))) = 17
	goto F
bb:
	m.StepsLeft = b - 1
	en = Fn8843(m, g, Q, P, d, y)
	a = m.M
	b = m.StepsLeft
	z = en
	goto a
bc:
	ek = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	el = Fn8894(m, ek+20, Q, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	em = Fn8843(m, g, el, P, d, y)
	a = m.M
	b = m.StepsLeft
	z = em
	goto a
ba:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	eh = Fn8892(m, eg+20, Q, P, ax)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(g)+104))
	m.StepsLeft = b - 1
	ej = Fn8843(m, g, eh, ei, d, y)
	a = m.M
	b = m.StepsLeft
	z = ej
	goto a
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	ef = Fn8876(m, ee+20, Q, d)
	a = m.M
	b = m.StepsLeft
	z = ef
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(e))) = a1
	if bH == 7 {
		goto bq
	}
	bI = 4
br:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(bI)
	goto bj
bq:
	bI = 2
	goto br
bf:
	L = 3
	goto n
be:
	L = 1
	goto n
bg:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(eo+ep<<2))) = L
	eq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eq + 1
	bM = int32(int64(U) | int64(bL))
	goto bh
bi:
	bO = c + 56
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	bP = bN << 2
	if bP == 0 {
		goto G
	}
	base.MemoryCopy(m, bO, ay, bP)
	goto G
bk:
	V = bR
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(V)+64))
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = eu - 1
	bS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bS != 0 {
		V = bS
		goto bs
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto bp
aQ:
	bW = 2
	goto aR
aS:
	X = bX
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)+64))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = ex - 1
	bY = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if bY != 0 {
		X = bY
		goto bt
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto aX
V:
	Z = b2
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = eA - 1
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if b3 != 0 {
		Z = b3
		goto bu
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	ab = b7
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = eD - 1
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if b8 != 0 {
		ab = b8
		goto bv
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
	goto ai
aA:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	aW = aD
	goto p
aB:
	eM = m.G1
	aF = 8
	cg = cf - 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cX = *(*int64)(unsafe.Add(a, uint32(eN+aF)))
	if uint64(cX) < 18446743571198377984 {
		goto i
	}
	R = base.I32_wrap_i64(cX)
	ad = R & -1048576
	eO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if eO != 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if eP == 0 {
		goto i
	}
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(R)>>6)&16380-192)))))
	if int32(uint32(eQ)>>(uint(int32(uint32(R)>>3))%32))&1 != 0 {
		goto i
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if eR == 1 {
		goto bx
	}
by:
	eV = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(R&-4096)+4)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, eV, R, eX)
	a = m.M
	b = m.StepsLeft
i:
	ch = cg - 1
	if ch != 0 {
		aF = aF + 8
		cg = ch
		goto bw
	}
	eY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ci = eY - 16
	goto aC
bx:
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+68))
	eU = *(*int32)(unsafe.Add(a, uint32(eM+172)))
	if eT != eU {
		goto i
	}
	goto by
ay:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e0 + cm
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e1 - cm
	goto az
ao:
	ag = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	ah = ae << 2
	if ah == 0 {
		aH = ag
		ai = ah
		goto y
	}
	base.MemoryCopy(m, ag, af, ah)
	aH = ag
	ai = ah
	goto y
ap:
	cp = 0
	if cn == cp {
		goto bz
	}
	cu = aH
	cv = cp
bA:
	cw = 2
	*(*int32)(unsafe.Add(a, uint32(cu+cv<<(uint(cw)%32)))) = cw
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cx = e5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cx
	cy = cx
	goto aq
bz:
	F = c + 16
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if aI != c+28 {
		goto bB
	}
	m.StepsLeft = b - 1
	aL = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto o
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ct = e2 << 2
	if ct != 0 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(F))) = aL
o:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = e4
	cv = e3
	goto bA
bB:
	aj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aj != 0 {
		goto bE
	}
	aK = 1
bF:
	m.StepsLeft = b - 1
	cs = Fn1064(m, aI, aK<<2)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	goto o
bE:
	if 268435455 < uint32(aj) {
		goto o
	}
	aJ = 1
	cq = 3
	cr = aj << (uint(cq) % 32)
	aK = aj<<(uint(aJ)%32) | base.B2i32(uint32(cq) < uint32(aJ<<(uint(0-base.I32_clz(cr-aJ))%32)-cr))
	goto bF
bC:
	base.MemoryCopy(m, aL, aI, ct)
	goto bD
ar:
	e7 = m.G1
	aN = ak << 3
	cB = cA - ak
	cC = ai
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int64)(unsafe.Add(a, uint32(e8+aN)))
	if uint64(cY) < 18446743571198377984 {
		G = cC
		goto j
	}
	r = base.I32_wrap_i64(cY)
	al = r & -1048576
	e9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if e9 != 0 {
		G = r
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(al)+32))
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)+8))))
	if fa == 0 {
		G = r
		goto j
	}
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(fb)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		G = r
		goto j
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	if fc == 1 {
		goto bH
	}
bI:
	fg = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, fg, r, fi)
	a = m.M
	b = m.StepsLeft
	G = r
j:
	cD = cB - 1
	if cD != 0 {
		aN = aN + 8
		cB = cD
		cC = G
		goto bG
	}
	fj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cE = G
	cF = fj - 16
	goto as
bH:
	fd = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+68))
	ff = *(*int32)(unsafe.Add(a, uint32(e7+172)))
	if fe != ff {
		G = r
		goto j
	}
	goto bI
au:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[11])))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+cK<<2)+752))
	am = fn
	goto av
aw:
	an = 1
	H = aR + int32(uint32(fo)>>21)
	cM = *(*int32)(unsafe.Add(a, uint32(k)+188))
	aS = A | an
	if cM != aS {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(H) < uint32(N) {
		goto bJ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cO = fq + N
	if uint32(cO) < uint32(H) {
		goto t
	}
	aT = H + an
	aU = cO
bK:
	if uint32(H) < uint32(N) {
		goto bL
	}
	aV = N
bM:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aV
	if uint32(aT) < uint32(aU) {
		goto bN
	}
	cP = aT
bO:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = cP - aV
bP:
	goto ax
t:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if fr != 1 {
		goto u
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aS&-1048576)))
	if fs != 0 {
		goto u
	}
	if cM != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = aS
	fu = *(*int32)(unsafe.Add(a, uint32(k)+172))
	fv = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(fu) < uint32(fv) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
u:
	goto bP
bJ:
	cN = H + an
	if uint32(cN) < uint32(N) {
		goto t
	}
	fp = *(*int32)(unsafe.Add(a, uint32(k)+196))
	aT = cN
	aU = fp + N
	goto bK
bL:
	aV = H
	goto bM
bN:
	cP = aU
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
	ft = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if ft == 0 {
		goto bS
	}
	goto bR
an:
	aW = 0
	goto p
}
func Fn8570(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, dw, c, dx, dy, bw, d, bx, dz, au, A, aa, s, R, ab, dA int32
	var S, dB, by, bz, bA, dC, B, bB, dD, bC, bD, dE, bE, bF, dF, dG int32
	var bG, bH, av, g, e, f, i, h, dH, aw, bI, bJ, bK, dI, ax, bL int32
	var bM, dJ, dK, bN, n, ac, ad, ae, af, ay, dL, bO, dM, dN, bP, bQ int32
	var bR, ag, bS, bT, dO, dP, az, dQ, bU, T, o, U, V, W, dR, j int32
	var bV, p, aA, bW, bX, C, dS, aB, dT, bY, dU, bZ, dV, b0, b1, aC int32
	var aD, aE, b2, b3, b4, aF, b5, aG, D, dW, dX, b6, aH, dY, b7, dZ int32
	var b8, d0, b9, ca, aI, aJ, aK, cb, cc, cd, aL, ce, aM, ah, ai, d1 int32
	var t, cf, cg, d2, ch, d3, aN, aO, d4, aP, ci, d5, cj, d6, ck, cl int32
	var aQ, aR, aS, cm, cn, co, aT, cp, aU, k, aj, d7, q, cq, ak, cr int32
	var cs, E, d8, aV, d9, ct, ea, cu, eb, cv, cw, aW, aX, aY, cx, cy int32
	var cz, aZ, cA, a0, al, u, v, F, w, x, cB, ec, a1, a2, ed, cC int32
	var cD, ee, cE, ef, cF, cG, a3, a4, a5, cH, cI, cJ, a6, cK, a7, eg int32
	var cL, eh, cM, a8, ei, a9, cN, ej, cO, ek, cP, cQ, ba, bb, bc, cR int32
	var cS, cT, bd, cU, be, am, el, y, cV, em, cW, en, bf, bg, eo, bh int32
	var cX, ep, cY, eq, cZ, c0, bi, bj, bk, c1, c2, c3, bl, c4, bm, l int32
	var G, er, r, c5, H, c6, c7, X, es, bn, et, c8, eu, c9, ev, da int32
	var db, bo, bp, bq, dc, dd, de, br, df, bs, z, I, ew, ex, an, ey int32
	var ez, J, eA, eB, ao, eC, eD, dg, K, eE, eF, ap, eG, eH, L, eI int32
	var eJ, aq, eK, eL, N, O, eM, P, eN, eO, eP, Q, eQ, eR, eS, eT int32
	var bt, eU, dh, eV, di, eW, dj, eX, eY, ar, eZ, e0, dk, e1, dl, e2 int32
	var dm, dn, Y, bu, e3, e4, e5, e6, do, e7, dp, e8, dq, e9, fa, as int32
	var fb, fc, dr, fd, ds, fe, dt, at, ff, du, Z, fg int32
	var dv int64
	_, _, _, _, _, _, _ = dQ, ex, eB, eF, eJ, eO, eR
	bv = 0
	dw = m.G0
	c = dw - 160
	m.G0 = c
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if dx != 0 {
		Z = c
		goto c
	}
	dy = 1
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(dy)
	*(*int32)(unsafe.Add(a, _consts[19])) = 4774
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	m.StepsLeft = b - 1
	d = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if d == bw {
		Z = c
		goto c
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4770
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4776
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	dz = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(dz)
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 127
	m.StepsLeft = b - 1
	au = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	if au != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	Z = c
c:
	fg = *(*int32)(unsafe.Add(a, _consts[20]))
	m.G0 = Z + 160
	m.StepsLeft = b
	return fg
M:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4777
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 4
	R = c + 26
	ab = bv
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25837860
	S = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	if uint32(S) <= 65535 {
		goto O
	}
	if 1114111 < uint32(S) {
		goto P
	}
	dB = int32(uint32(S)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+90)) = uint16(dB)
	by = S&1023 | -9216
	bz = c + 92
	bA = 66
Q:
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(by)
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(bA)
P:
	dC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	B = Fn8579(m, dC)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dD = base.I32_div_s(bB, int32(2))
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if bD != 0 {
		goto R
	}
	bE = bC
S:
	if 2 <= bB {
		goto T
	}
	bG = bC
	bH = -1
U:
	av = 0
	g = bG
	e = av
	f = av
	i = bH
	h = av
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= i {
		goto V
	}
	if h < dD-1 {
		goto W
	}
	if bE <= f {
		goto X
	}
	ax = f + 1
	bL = -1
	if 0 <= f {
		goto Y
	}
Z:
	n = bL
	ac = g
	ad = ax
	ae = i
	af = h
g:
	if e == 0 {
		goto aa
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bO&1 != 0 {
		goto ab
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bP = base.I32_extend16_s(bO)
	if bP < 0 {
		goto ac
	}
	bQ = int32(uint32(bP&65504) >> 5)
ad:
	bR = bQ
ae:
	ag = e
	bS = bR
af:
	bT = 0
	if uint32(n) <= 65535 {
		goto ag
	}
	if 1114111 < uint32(n) {
		az = 0
		goto x
	}
	dO = n&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+158)) = uint16(dO)
	dP = int32(uint32(n)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(dP)
	az = 2
x:
	m.StepsLeft = b - 1
	dQ = Fn8759(m, ag, bT, bS, c+156, bT, az)
	a = m.M
	b = m.StepsLeft
	bU = ag
	T = ac
	o = ag
	U = ad
	V = ae
	W = af
ah:
	dR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(dR)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	m.StepsLeft = b - 1
	j = Fn8750(m, c+20, bU, 0)
	a = m.M
	b = m.StepsLeft
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	p = base.I32_extend16_s(bV)
	aA = bV & 1
	if aA != 0 {
		goto ai
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	C = base.I32_extend16_s(bX)
	if bX&1 != 0 {
		D = C
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p < 0 {
		goto aj
	}
	aB = p >> 5
ak:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if C < 0 {
		goto al
	}
	bY = C >> 5
am:
	if aB != bY {
		D = C
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&2 != 0 {
		goto an
	}
	bZ = dU
ao:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if C&2 != 0 {
		goto ap
	}
	b0 = dV
aq:
	b1 = aB << 1
	aC = 0
	if b1 == aC {
		aG = aC
		goto y
	}
	aD = bZ
	aE = b0
	b2 = b1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if b3 == b4 {
		goto as
	}
	aG = b3 - b4
y:
	if aG == 0 {
		bt = p
		goto z
	}
	D = C
h:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < dW {
		goto i
	}
	if D&1 != 0 {
		goto at
	}
	if aA != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b6 = base.I32_extend16_s(D)
	if b6 < 0 {
		goto au
	}
	aH = b6 >> 5
av:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p < 0 {
		goto aw
	}
	b7 = p >> 5
ax:
	if aH != b7 {
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if D&2 != 0 {
		goto ay
	}
	b8 = dZ
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&2 != 0 {
		goto aA
	}
	b9 = d0
aB:
	ca = aH << 1
	aI = 0
	if ca == aI {
		aM = aI
		goto A
	}
	aJ = b8
	aK = b9
	cb = ca
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cc == cd {
		goto aD
	}
	aM = cc - cd
A:
	if aM == 0 {
		goto a
	}
j:
	ah = 0
	ai = c + 84
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	t = Fn8593(m, d1, ai)
	a = m.M
	b = m.StepsLeft
	if t == ah {
		goto aE
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if cf&1 != 0 {
		goto aF
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if ch&1 != 0 {
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aN = base.I32_extend16_s(cf)
	if aN < 0 {
		goto aG
	}
	aO = aN >> 5
aH:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aP = base.I32_extend16_s(ch)
	if aP < 0 {
		goto aI
	}
	ci = aP >> 5
aJ:
	if aO != ci {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aN&2 != 0 {
		goto aK
	}
	cj = d5
aL:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aP&2 != 0 {
		goto aM
	}
	ck = d6
aN:
	cl = aO << 1
	aQ = 0
	if cl == aQ {
		aU = aQ
		goto B
	}
	aR = cj
	aS = ck
	cm = cl
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cn == co {
		goto aP
	}
	aU = cn - co
B:
	if aU == 0 {
		k = 0
		aj = ai
		goto l
	}
k:
	k = t
	aj = t
l:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	q = Fn8593(m, d7, j)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		z = ah
		goto m
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	ak = base.I32_extend16_s(cq)
	if cq&1 != 0 {
		goto aQ
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	E = base.I32_extend16_s(cs)
	if cs&1 != 0 {
		al = E
		goto n
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ak < 0 {
		goto aR
	}
	aV = ak >> 5
aS:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if E < 0 {
		goto aT
	}
	ct = E >> 5
aU:
	if aV != ct {
		al = E
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ak&2 != 0 {
		goto aV
	}
	cu = ea
aW:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if E&2 != 0 {
		goto aX
	}
	cv = eb
aY:
	cw = aV << 1
	aW = 0
	if cw == aW {
		a0 = aW
		goto C
	}
	aX = cu
	aY = cv
	cx = cw
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cy == cz {
		goto a0
	}
	a0 = cy - cz
C:
	if a0 == 0 {
		z = ah
		goto m
	}
	al = E
n:
	if k == 0 {
		dg = q
		goto a1
	}
	u = q
	v = k
	F = ak
	w = al
	x = aj
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if cB&1 != 0 {
		goto a2
	}
	if w&1 != 0 {
		goto p
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a1 = base.I32_extend16_s(cB)
	if a1 < 0 {
		goto a3
	}
	a2 = a1 >> 5
a4:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = base.I32_extend16_s(w)
	if cC < 0 {
		goto a5
	}
	cD = cC >> 5
a6:
	if a2 != cD {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a1&2 != 0 {
		goto a7
	}
	cE = ee
a8:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if w&2 != 0 {
		goto a9
	}
	cF = ef
ba:
	cG = a2 << 1
	a3 = 0
	if cG == a3 {
		a7 = a3
		goto D
	}
	a4 = cE
	a5 = cF
	cH = cG
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cI == cJ {
		goto bc
	}
	a7 = cI - cJ
D:
	if a7 == 0 {
		goto a
	}
p:
	if F&1 != 0 {
		goto bd
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if cL&1 != 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cM = base.I32_extend16_s(F)
	if cM < 0 {
		goto be
	}
	a8 = cM >> 5
bf:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+92))
	a9 = base.I32_extend16_s(cL)
	if a9 < 0 {
		goto bg
	}
	cN = a9 >> 5
bh:
	if a8 != cN {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if F&2 != 0 {
		goto bi
	}
	cO = ej
bj:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if a9&2 != 0 {
		goto bk
	}
	cP = ek
bl:
	cQ = a8 << 1
	ba = 0
	if cQ == ba {
		be = ba
		goto E
	}
	bb = cO
	bc = cP
	cR = cQ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cS == cT {
		goto bn
	}
	be = cS - cT
E:
	if be == 0 {
		goto a
	}
q:
	am = 0
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	y = Fn8593(m, el, x)
	a = m.M
	b = m.StepsLeft
	if y == am {
		l = am
		G = x
		goto r
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if cV&1 != 0 {
		goto bo
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if cW&1 != 0 {
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bf = base.I32_extend16_s(cV)
	if bf < 0 {
		goto bp
	}
	bg = bf >> 5
bq:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bh = base.I32_extend16_s(cW)
	if bh < 0 {
		goto br
	}
	cX = bh >> 5
bs:
	if bg != cX {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bf&2 != 0 {
		goto bt
	}
	cY = ep
bu:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bh&2 != 0 {
		goto bv
	}
	cZ = eq
bw:
	c0 = bg << 1
	bi = 0
	if c0 == bi {
		bm = bi
		goto F
	}
	bj = cY
	bk = cZ
	c1 = c0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if c2 == c3 {
		goto by
	}
	bm = c2 - c3
F:
	if bm == 0 {
		l = am
		G = x
		goto r
	}
s:
	l = y
	G = y
r:
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	r = Fn8593(m, er, u)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto b
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	H = base.I32_extend16_s(c5)
	if c5&1 != 0 {
		goto bz
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	X = base.I32_extend16_s(c7)
	if c7&1 != 0 {
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 0 {
		goto bA
	}
	bn = H >> 5
bB:
	et = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if X < 0 {
		goto bC
	}
	c8 = X >> 5
bD:
	if bn != c8 {
		goto G
	}
	eu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if H&2 != 0 {
		goto bE
	}
	c9 = eu
bF:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if X&2 != 0 {
		goto bG
	}
	da = ev
bH:
	db = bn << 1
	bo = 0
	if db == bo {
		bs = bo
		goto H
	}
	bp = c9
	bq = da
	dc = db
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if dd == de {
		goto bJ
	}
	bs = dd - de
H:
	if l == 0 {
		goto b
	}
	if bs != 0 {
		u = r
		v = l
		F = H
		w = X
		x = G
		goto o
	}
b:
	z = q
m:
	if z|k == 0 {
		goto bK
	}
	if z == 0 {
		goto bL
	}
	if k != 0 {
		goto bM
	}
	dg = z
a1:
	m.StepsLeft = b - 1
	K = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto bN
	}
bO:
	m.StepsLeft = b - 1
	ap = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		Y = K
		goto e
	}
	eG = 2
	*(*uint16)(unsafe.Add(a, uint32(ap)+4)) = uint16(eG)
	*(*int32)(unsafe.Add(a, uint32(ap))) = 25837860
	m.StepsLeft = b - 1
	eH = Fn8750(m, ap, c+84, 0)
	a = m.M
	b = m.StepsLeft
	N = K
	O = eH
t:
	if N == 0 {
		goto bP
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	P = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = N
	m.StepsLeft = b - 1
	Fn8594(m, c+156, eM, c+12, c+8, 3, c+16)
	a = m.M
	b = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Q = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto bS
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = O
	m.StepsLeft = b - 1
	Fn8594(m, c+156, eP, c+4, c, 3, c+16)
	a = m.M
	b = m.StepsLeft
a:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < eS {
		goto i
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	bt = eT
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	if bt&4 == 0 {
		g = T
		e = o
		f = U
		i = V
		h = W
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dh = eU - 4
	eV = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = eV - 1
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	if di != 0 {
		g = T
		e = o
		f = U
		i = V
		h = W
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dj = eW - 4
	if dj == 25542640 {
		g = T
		e = o
		f = U
		i = V
		h = W
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	g = T
	e = o
	f = U
	i = V
	h = W
	goto d
L:
	A = c + 90
	aa = bv
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = aa + au
	dv = 2147483649
	*(*int64)(unsafe.Add(a, uint32(s))) = dv
	*(*int64)(unsafe.Add(a, uint32(s+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(s+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(s+24))) = dv
	if 1487 < uint32(aa) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(s+36))) = 2147483649
	aa = aa + 48
	goto bU
I:
	ff = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if 0 < ff {
		goto bV
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	Z = at
	goto c
f:
	as = c + 84
	*(*int32)(unsafe.Add(a, uint32(as))) = 25837860
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if fb&4 == 0 {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(as)+16))
	dr = fc - 4
	fd = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = fd - 1
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	if ds != 0 {
		goto u
	}
	fe = *(*int32)(unsafe.Add(a, uint32(as)+16))
	dt = fe - 4
	if dt == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
u:
	at = c
	goto I
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if e5&4 == 0 {
		goto v
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	do = e6 - 4
	e7 = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	if dp != 0 {
		goto v
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dq = e8 - 4
	if dq == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, dq)
	a = m.M
	b = m.StepsLeft
v:
	if o == 0 {
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(o)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	m.StepsLeft = b - 1
	m.T0[fa].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	goto i
K:
	e3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, bu)
	a = m.M
	b = m.StepsLeft
	goto J
bW:
	if Y == 0 {
		goto J
	}
	bu = Y
	goto K
O:
	by = S
	bz = A
	bA = 34
	goto Q
R:
	dE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = dE
	goto S
T:
	bF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dG
	bH = dF - 1
	goto U
e:
	goto bW
X:
	if e != 0 {
		goto bX
	}
bY:
	ar = c + 84
	*(*int32)(unsafe.Add(a, uint32(ar))) = 25837860
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if eZ&4 == 0 {
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	dk = e0 - 4
	e1 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	if dl != 0 {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	dm = e2 - 4
	if dm == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
w:
	dn = ab + 8
	if dn != 40 {
		ab = dn
		goto N
	}
	at = c
	goto I
V:
	n = g
	ac = g + 1
	ad = f
	ae = i
	af = h
	goto g
W:
	dH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aw = 1
	bI = h + aw
	bJ = dH + bI<<3
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dI = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	n = bK
	ac = bK + aw
	ad = f
	ae = dI - aw
	af = bI
	goto g
bZ:
	dK = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(dK+f<<2)))
	if bN != 0 {
		goto b0
	}
	n = bL
	ac = g
	ad = ax
	ae = i
	af = h
	goto g
Y:
	bM = *(*int32)(unsafe.Add(a, uint32(B)+44))
	dJ = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if f < dJ {
		goto bZ
	}
	goto Z
b0:
	bU = bN
	T = g
	o = e
	U = ax
	V = i
	W = h
	goto ah
aa:
	m.StepsLeft = b - 1
	ay = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	dL = 2
	*(*uint16)(unsafe.Add(a, uint32(ay)+4)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(ay))) = 25837860
	ag = ay
	bS = 0
	goto af
ab:
	dM = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dM)
	bR = 0
	goto ae
ac:
	bQ = dN
	goto ad
ag:
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(n)
	az = 1
	goto x
ai:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if bW&1 == 0 {
		D = bW
		goto h
	}
	bt = p
	goto z
aj:
	aB = dS
	goto ak
al:
	bY = dT
	goto am
an:
	bZ = R
	goto ao
ap:
	b0 = A
	goto aq
as:
	aF = 1
	b5 = b2 - aF
	if b5 != 0 {
		aD = aD + aF
		aE = aE + aF
		b2 = b5
		goto ar
	}
	aG = aC
	goto y
at:
	if aA == 0 {
		goto j
	}
	goto a
au:
	aH = dX
	goto av
aw:
	b7 = dY
	goto ax
ay:
	b8 = A
	goto az
aA:
	b9 = R
	goto aB
aD:
	aL = 1
	ce = cb - aL
	if ce != 0 {
		aJ = aJ + aL
		aK = aK + aL
		cb = ce
		goto aC
	}
	aM = aI
	goto A
aE:
	k = 0
	aj = ai
	goto l
aF:
	cg = 0
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if d2&1 == cg {
		goto k
	}
	k = cg
	aj = ai
	goto l
aG:
	aO = d3
	goto aH
aI:
	ci = d4
	goto aJ
aK:
	cj = t + 6
	goto aL
aM:
	ck = A
	goto aN
aP:
	aT = 1
	cp = cm - aT
	if cp != 0 {
		aR = aR + aT
		aS = aS + aT
		cm = cp
		goto aO
	}
	aU = aQ
	goto B
bM:
	m.StepsLeft = b - 1
	L = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto b1
	}
b2:
	m.StepsLeft = b - 1
	aq = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		Y = L
		goto e
	}
	eK = 2
	*(*uint16)(unsafe.Add(a, uint32(aq)+4)) = uint16(eK)
	*(*int32)(unsafe.Add(a, uint32(aq))) = 25837860
	m.StepsLeft = b - 1
	eL = Fn8750(m, aq, k, 0)
	a = m.M
	b = m.StepsLeft
	N = L
	O = eL
	goto t
aQ:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if cr&1 == 0 {
		al = cr
		goto n
	}
	z = ah
	goto m
aR:
	aV = d8
	goto aS
aT:
	ct = d9
	goto aU
aV:
	cu = q + 6
	goto aW
aX:
	cv = R
	goto aY
a0:
	aZ = 1
	cA = cx - aZ
	if cA != 0 {
		aX = aX + aZ
		aY = aY + aZ
		cx = cA
		goto aZ
	}
	a0 = aW
	goto C
a2:
	if w&1 == 0 {
		goto p
	}
	goto a
a3:
	a2 = ec
	goto a4
a5:
	cD = ed
	goto a6
a7:
	cE = v + 6
	goto a8
a9:
	cF = R
	goto ba
bc:
	a6 = 1
	cK = cH - a6
	if cK != 0 {
		a4 = a4 + a6
		a5 = a5 + a6
		cH = cK
		goto bb
	}
	a7 = a3
	goto D
bd:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if eg&1 == 0 {
		goto q
	}
	goto a
be:
	a8 = eh
	goto bf
bg:
	cN = ei
	goto bh
bi:
	cO = u + 6
	goto bj
bk:
	cP = A
	goto bl
bn:
	bd = 1
	cU = cR - bd
	if cU != 0 {
		bb = bb + bd
		bc = bc + bd
		cR = cU
		goto bm
	}
	be = ba
	goto E
bo:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if em&1 == 0 {
		goto s
	}
	l = am
	G = x
	goto r
bp:
	bg = en
	goto bq
br:
	cX = eo
	goto bs
bt:
	cY = y + 6
	goto bu
bv:
	cZ = A
	goto bw
by:
	bl = 1
	c4 = c1 - bl
	if c4 != 0 {
		bj = bj + bl
		bk = bk + bl
		c1 = c4
		goto bx
	}
	bm = bi
	goto F
bz:
	if l == 0 {
		goto b
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if c6&1 == 0 {
		u = r
		v = l
		F = H
		w = c6
		x = G
		goto o
	}
	goto b
G:
	if l != 0 {
		u = r
		v = l
		F = H
		w = X
		x = G
		goto o
	}
	goto b
bA:
	bn = es
	goto bB
bC:
	c8 = et
	goto bD
bE:
	c9 = r + 6
	goto bF
bG:
	da = R
	goto bH
bJ:
	br = 1
	df = dc - br
	if df != 0 {
		bp = bp + br
		bq = bq + br
		dc = df
		goto bI
	}
	bs = bo
	goto H
bK:
	m.StepsLeft = b - 1
	I = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	an = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		Y = I
		goto e
	}
	ey = 2
	*(*uint16)(unsafe.Add(a, uint32(an)+4)) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(an))) = 25837860
	m.StepsLeft = b - 1
	ez = Fn8750(m, an, c+84, 0)
	a = m.M
	b = m.StepsLeft
	N = I
	O = ez
	goto t
b3:
	ew = 2
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(ew)
	*(*int32)(unsafe.Add(a, uint32(I))) = 25837860
	m.StepsLeft = b - 1
	ex = Fn8750(m, I, j, 0)
	a = m.M
	b = m.StepsLeft
	goto b4
bL:
	m.StepsLeft = b - 1
	J = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto b5
	}
b6:
	m.StepsLeft = b - 1
	ao = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		Y = J
		goto e
	}
	eC = 2
	*(*uint16)(unsafe.Add(a, uint32(ao)+4)) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(ao))) = 25837860
	m.StepsLeft = b - 1
	eD = Fn8750(m, ao, k, 0)
	a = m.M
	b = m.StepsLeft
	N = J
	O = eD
	goto t
b5:
	eA = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(eA)
	*(*int32)(unsafe.Add(a, uint32(J))) = 25837860
	m.StepsLeft = b - 1
	eB = Fn8750(m, J, j, 0)
	a = m.M
	b = m.StepsLeft
	goto b6
bN:
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(K))) = 25837860
	m.StepsLeft = b - 1
	eF = Fn8750(m, K, dg, 0)
	a = m.M
	b = m.StepsLeft
	goto bO
b1:
	eI = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(L))) = 25837860
	m.StepsLeft = b - 1
	eJ = Fn8750(m, L, z, 0)
	a = m.M
	b = m.StepsLeft
	goto b2
bP:
	bu = O
	goto K
bQ:
	eN = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(eN)
	*(*int32)(unsafe.Add(a, uint32(P))) = 25837860
	m.StepsLeft = b - 1
	eO = Fn8750(m, P, c+84, 0)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(eQ)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25837860
	m.StepsLeft = b - 1
	eR = Fn8750(m, Q, j, 0)
	a = m.M
	b = m.StepsLeft
	goto bT
bX:
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	m.StepsLeft = b - 1
	m.T0[eY].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	goto bY
bV:
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if du != 0 {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	Z = at
	goto c
b7:
	m.StepsLeft = b - 1
	Fn8591(m, du)
	a = m.M
	b = m.StepsLeft
	goto b8
}
func Fn9205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, cz, b, s, ar, cA, t, cB, u, cC, o, as, cD, p, at, cE int32
	var aa, cF, cG, ab, ac, au, ad, v, av, aw, cH, cI, ax, ay, ae, w int32
	var x, az, cJ, y, z, af, aA, cK, cL, A, B, ag, aB, aC, ah, aD int32
	var aE, aF, d, aG, cM, aH, aI, aJ, aK, aL, cN, C, e, cO, aM, aN int32
	var aO, cP, cQ, aP, cR, aQ, cS, aR, cT, aS, cU, cV, D, cW, E, F int32
	var aT, aU, G, cX, aV, aW, ai, aj, aX, aY, aZ, f, a0, cY, a1, a2 int32
	var a3, a4, a5, cZ, H, g, c0, a6, a7, a8, c1, c2, a9, c3, ba, c4 int32
	var bb, c5, bc, bd, c6, c7, c8, c9, I, da, J, K, be, bf, L, bg int32
	var bh, ak, al, bi, q, bj, db, bk, bl, bm, bn, bo, dc, N, h, dd int32
	var bp, bq, br, de, df, bs, dg, bt, dh, bu, di, bv, bw, am, bx, by int32
	var bz, i, bA, dj, bB, bC, bD, bE, bF, dk, O, j, dl, bG, bH, bI int32
	var dm, dn, bJ, do, bK, dp, bL, dq, bM, dr, ds, P, dt, Q, R, bN int32
	var bO, S, du, bP, bQ, an, ao, bR, bS, bT, k, bU, dv, bV, bW, bX int32
	var bY, bZ, dw, T, l, dx, b0, b1, b2, dy, dz, b3, dA, b4, dB, b5 int32
	var dC, b6, b7, dD, dE, dF, dG, U, dH, V, W, b8, b9, X, ca, cb int32
	var ap, aq, cc, r, cd, dI, ce, cf, cg, ch, ci, dJ, Y, n, dK, cj int32
	var ck, cl, dL, dM, cm, dN, cn, dO, co, dP, cp, dQ, dR, cq, dS, cr int32
	var dT, cs, dU, dV, ct, dW, cu, dX, cv, dY, dZ, cw, d0, cx, d1, cy int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cF, cH, cP, cV, c1, c9, de, dm, ds, dy, dG, dL
	Z = 0
	cz = m.G0
	b = cz - 304
	m.G0 = b
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+244)) = uint16(s)
	ar = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ar
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = c - 1
	t = Fn8750(m, b+240, cA+4, Z)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+180)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	m.StepsLeft = c - 1
	Fn8545(m, b+172, t, s, s, l6)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if Z < cB {
		goto b
	}
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+180)))
	if u&17 != 0 {
		o = Z
		goto i
	}
	if u&2 != 0 {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	o = cC
i:
	as = b + 100
	cD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if u < 0 {
		goto z
	}
	p = u >> 5
A:
	at = b + 164
	cE = m.G0
	aa = cE - 16
	m.G0 = aa
	base.MemoryFill(m, at, int32(255), int32(8))
	if p == 0 {
		goto B
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	m.StepsLeft = c - 1
	ab = Fn8753(m, as, p+(cG^-1))
	a = m.M
	c = m.StepsLeft
	if p < 2 {
		goto j
	}
	ac = 1
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = 1
	ad = ac + au
	v = int32(*(*uint16)(unsafe.Add(a, uint32(o+ac<<(uint(au)%32)))))
	if 257 <= uint32(v) {
		goto D
	}
	if v < 2 {
		goto E
	}
F:
	ae = ad
G:
	if ae < p {
		ac = ae
		goto C
	}
j:
	m.G0 = aa + 16
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+164))
	x = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if w < x {
		goto H
	}
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+104)))
	if A < 0 {
		goto I
	}
	B = A >> 5
J:
	ag = B >> 31 & B
	if A&17 == 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	aG = ag<<1 + b + 106
M:
	cM = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(cM)
	aH = 0
	aJ = aG
	aK = aH
	aL = aH
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if C < 0 {
		goto O
	}
	e = C >> 5
P:
	if e != 0 {
		goto Q
	}
	aP = C
R:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if aP&4 == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aQ = cR - 4
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cS - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = cT - 4
	if aS == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, aS)
	a = m.M
	c = m.StepsLeft
c:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	cV = Fn10473(m, cU, l2, l3, l5, l6)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = int32(*(*int16)(unsafe.Add(a, uint32(b)+104)))
	if E < 0 {
		goto S
	}
	F = E >> 5
T:
	if D < F {
		goto U
	}
	aT = F
V:
	aU = 0
	if aU <= D {
		goto W
	}
	G = aU
X:
	if E&17 == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	a0 = G<<1 + b + 106
aa:
	cY = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(cY)
	a1 = 0
	a3 = a0
	a4 = a1
	a5 = a1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if H < 0 {
		goto ac
	}
	g = H >> 5
ad:
	if g != 0 {
		goto ae
	}
	a9 = H
af:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if a9&4 == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = c3 - 4
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bc = c5 - 4
	if bc == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, bc)
	a = m.M
	c = m.StepsLeft
d:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+100))
	m.StepsLeft = c - 1
	m.T0[c7].(func(*base.Module, int32, int32, int32))(m, bd, 256, b+96)
	a = m.M
	c = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	c9 = Fn10473(m, c8, l1, l3, l5, l6)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+164))
	da = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+104)))
	if J < 0 {
		goto ag
	}
	K = J >> 5
ah:
	if I < K {
		goto ai
	}
	be = K
aj:
	bf = 0
	if bf <= I {
		goto ak
	}
	L = bf
al:
	if J&17 == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	bj = L<<1 + b + 106
ao:
	db = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(db)
	bk = 0
	bm = bk
	bn = bj
	bo = bk
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	dc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if N < 0 {
		goto aq
	}
	h = N >> 5
ar:
	if h != 0 {
		goto as
	}
	bs = N
at:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if bs&4 == 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bt = dg - 4
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dh - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bv = di - 4
	if bv == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bv)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 25837860
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if dQ&4 == 0 {
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cq = dR - 4
	dS = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = dS - 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if cr != 0 {
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cs = dT - 4
	if cs == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, cs)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25837860
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	if dU&4 == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ct = dV - 4
	dW = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = dW - 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cu != 0 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cv = dX - 4
	if cv == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, cv)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = 25837860
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	if dY&4 == 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cw = dZ - 4
	d0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	if cx != 0 {
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cy = d1 - 4
	if cy == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, cy)
	a = m.M
	c = m.StepsLeft
f:
	m.G0 = b + 304
	m.StepsLeft = c
	return
y:
	o = b + 182
	goto i
z:
	p = cD
	goto A
B:
	m.StepsLeft = c - 1
	cF = Fn8753(m, as, -1)
	a = m.M
	c = m.StepsLeft
	goto j
D:
	av = o + ad<<1
	aw = v - 256
	m.StepsLeft = c - 1
	cH = Fn8749(m, ab, av, 0, aw)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = av
	ae = aw + ad
	goto G
E:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if ax < 0 {
		goto au
	}
	ay = ax >> 5
av:
	*(*int32)(unsafe.Add(a, uint32(at+v<<2))) = ay
	goto F
au:
	ay = cI
	goto av
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if O < 0 {
		goto aw
	}
	j = O >> 5
ax:
	if j != 0 {
		goto ay
	}
	bJ = O
az:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if bJ&4 == 0 {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bK = do - 4
	dp = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = dp - 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	if bL != 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bM = dq - 4
	if bM == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, bM)
	a = m.M
	c = m.StepsLeft
g:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	ds = Fn10473(m, dr, l1, l3, l5, l6)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(b)+104)))
	if Q < 0 {
		goto aA
	}
	R = Q >> 5
aB:
	if P < R {
		goto aC
	}
	bN = R
aD:
	bO = 0
	if bO <= P {
		goto aE
	}
	S = bO
aF:
	if Q&17 == 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	bU = S<<1 + b + 106
aI:
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(dv)
	bV = 0
	bX = bU
	bY = bV
	bZ = bV
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	dw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if T < 0 {
		goto aK
	}
	l = T >> 5
aL:
	if l != 0 {
		goto aM
	}
	b3 = T
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if b3&4 == 0 {
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b4 = dA - 4
	dB = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = dB - 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b6 = dC - 4
	if b6 == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, b6)
	a = m.M
	c = m.StepsLeft
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dD = *(*int32)(unsafe.Add(a, uint32(b7)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+100))
	m.StepsLeft = c - 1
	m.T0[dE].(func(*base.Module, int32, int32, int32))(m, b7, 256, b+96)
	a = m.M
	c = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	dG = Fn10473(m, dF, l2, l3, l5, l6)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = int32(*(*int16)(unsafe.Add(a, uint32(b)+104)))
	if V < 0 {
		goto aO
	}
	W = V >> 5
aP:
	if U < W {
		goto aQ
	}
	b8 = W
aR:
	b9 = 0
	if b9 <= U {
		goto aS
	}
	X = b9
aT:
	if V&17 == 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	cd = X<<1 + b + 106
aW:
	dI = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(dI)
	ce = 0
	cg = ce
	ch = cd
	ci = ce
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(b)+36)))
	if Y < 0 {
		goto aY
	}
	n = Y >> 5
aZ:
	if n != 0 {
		goto a0
	}
	cm = Y
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	if cm&4 == 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cn = dN - 4
	dO = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = dO - 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if co != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cp = dP - 4
	if cp == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, cp)
	a = m.M
	c = m.StepsLeft
	goto a
l:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bC)
	bD = am
	bE = i
	bF = am
	goto k
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	bC = 65512
	goto l
m:
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(dj)
	bB = 0
	bD = bA
	bE = bB
	bF = bB
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	am = bw + af<<1
	bx = z - af
	if w < bx {
		goto a3
	}
	by = bx
a4:
	bz = 0
	if bz <= w {
		goto a5
	}
	i = bz
a6:
	if i < 0 {
		bA = am
		goto m
	}
	if 1023 < uint32(i) {
		goto a2
	}
	bC = i<<5 | 8
	goto l
H:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(az)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+104)))
	if y < az {
		goto a7
	}
	z = y >> 5
a8:
	af = z >> 31 & z
	if y&17 == 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	bA = af<<1 + b + 106
	goto m
a7:
	z = cJ
	goto a8
a9:
	if y&2 != 0 {
		goto bb
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA != 0 {
		bw = aA
		goto n
	}
	goto ba
bb:
	bw = b + 106
	goto n
I:
	B = cL
	goto J
o:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(aI)
	aJ = ah
	aK = d
	aL = ah
	goto N
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	aI = 65512
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ah = aC + ag<<1
	aD = B - ag
	if x < aD {
		goto bd
	}
	aE = aD
be:
	aF = 0
	if aF <= x {
		goto bf
	}
	d = aF
bg:
	if d < 0 {
		aG = ah
		goto M
	}
	if 1023 < uint32(d) {
		goto bc
	}
	aI = d<<5 | 8
	goto o
K:
	if A&2 != 0 {
		goto bh
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aB != 0 {
		aC = aB
		goto p
	}
	goto L
bh:
	aC = b + 106
	goto p
bd:
	aE = x
	goto be
bf:
	d = aE
	goto bg
O:
	e = cN
	goto P
Q:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C&2 != 0 {
		goto bi
	}
	aM = cO
bj:
	aN = 0
	if aN < e {
		goto bk
	}
	aO = aN
bl:
	m.StepsLeft = c - 1
	cP = Fn8749(m, l3, aM, e>>31&e, aO)
	a = m.M
	c = m.StepsLeft
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	aP = cQ
	goto R
bi:
	aM = b + 38
	goto bj
bk:
	aO = e
	goto bl
S:
	F = cW
	goto T
U:
	aT = D
	goto V
W:
	G = aT
	goto X
q:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(a2)
	a3 = ai
	a4 = f
	a5 = ai
	goto ab
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	a2 = 65512
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ai = aW + G<<1
	aj = cX - D
	aX = F - G
	if aj < aX {
		goto bn
	}
	aY = aX
bo:
	aZ = 0
	if aZ <= aj {
		goto bp
	}
	f = aZ
bq:
	if f < 0 {
		a0 = ai
		goto aa
	}
	if 1023 < uint32(f) {
		goto bm
	}
	a2 = f<<5 | 8
	goto q
Y:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if E&2 != 0 {
		goto br
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aV != 0 {
		aW = aV
		goto r
	}
	goto Z
br:
	aW = b + 106
	goto r
bn:
	aY = aj
	goto bo
bp:
	f = aY
	goto bq
ac:
	g = cZ
	goto ad
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H&2 != 0 {
		goto bs
	}
	a6 = c0
bt:
	a7 = 0
	if a7 < g {
		goto bu
	}
	a8 = a7
bv:
	m.StepsLeft = c - 1
	c1 = Fn8749(m, l3, a6, g>>31&g, a8)
	a = m.M
	c = m.StepsLeft
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	a9 = c2
	goto af
bs:
	a6 = b + 38
	goto bt
bu:
	a8 = g
	goto bv
ag:
	K = da
	goto ah
ai:
	be = I
	goto aj
ak:
	L = be
	goto al
s:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bl)
	bm = q
	bn = ak
	bo = ak
	goto ap
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	bl = 65512
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ak = bh + L<<1
	al = K - L
	if al < 0 {
		bj = ak
		goto ao
	}
	bi = I ^ 2147483647
	if bi < al {
		goto bx
	}
	q = al
by:
	if 1023 < uint32(q) {
		goto bw
	}
	bl = q<<5 | 8
	goto s
am:
	if J&2 != 0 {
		goto bz
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bg != 0 {
		bh = bg
		goto t
	}
	goto an
bz:
	bh = b + 106
	goto t
bx:
	q = bi
	goto by
aq:
	h = dc
	goto ar
as:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if N&2 != 0 {
		goto bA
	}
	bp = dd
bB:
	bq = 0
	if bq < h {
		goto bC
	}
	br = bq
bD:
	m.StepsLeft = c - 1
	de = Fn8749(m, l3, bp, h>>31&h, br)
	a = m.M
	c = m.StepsLeft
	df = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	bs = df
	goto at
bA:
	bp = b + 38
	goto bB
bC:
	br = h
	goto bD
a3:
	by = w
	goto a4
a5:
	i = by
	goto a6
aw:
	j = dk
	goto ax
ay:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if O&2 != 0 {
		goto bE
	}
	bG = dl
bF:
	bH = 0
	if bH < j {
		goto bG
	}
	bI = bH
bH:
	m.StepsLeft = c - 1
	dm = Fn8749(m, l3, bG, j>>31&j, bI)
	a = m.M
	c = m.StepsLeft
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	bJ = dn
	goto az
bE:
	bG = b + 38
	goto bF
bG:
	bI = j
	goto bH
aA:
	R = dt
	goto aB
aC:
	bN = P
	goto aD
aE:
	S = bN
	goto aF
u:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bW)
	bX = an
	bY = k
	bZ = an
	goto aJ
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	bW = 65512
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	an = bQ + S<<1
	ao = du - P
	bR = R - S
	if ao < bR {
		goto bJ
	}
	bS = bR
bK:
	bT = 0
	if bT <= ao {
		goto bL
	}
	k = bT
bM:
	if k < 0 {
		bU = an
		goto aI
	}
	if 1023 < uint32(k) {
		goto bI
	}
	bW = k<<5 | 8
	goto u
aG:
	du = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Q&2 != 0 {
		goto bN
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bP != 0 {
		bQ = bP
		goto v
	}
	goto aH
bN:
	bQ = b + 106
	goto v
bJ:
	bS = ao
	goto bK
bL:
	k = bS
	goto bM
aK:
	l = dw
	goto aL
aM:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T&2 != 0 {
		goto bO
	}
	b0 = dx
bP:
	b1 = 0
	if b1 < l {
		goto bQ
	}
	b2 = b1
bR:
	m.StepsLeft = c - 1
	dy = Fn8749(m, l3, b0, l>>31&l, b2)
	a = m.M
	c = m.StepsLeft
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	b3 = dz
	goto aN
bO:
	b0 = b + 38
	goto bP
bQ:
	b2 = l
	goto bR
aO:
	W = dH
	goto aP
aQ:
	b8 = U
	goto aR
aS:
	X = b8
	goto aT
w:
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(cf)
	cg = r
	ch = ap
	ci = ap
	goto aX
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	cf = 65512
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	ap = cb + X<<1
	aq = W - X
	if aq < 0 {
		cd = ap
		goto aW
	}
	cc = U ^ 2147483647
	if cc < aq {
		goto bT
	}
	r = aq
bU:
	if 1023 < uint32(r) {
		goto bS
	}
	cf = r<<5 | 8
	goto w
aU:
	if V&2 != 0 {
		goto bV
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ca != 0 {
		cb = ca
		goto x
	}
	goto aV
bV:
	cb = b + 106
	goto x
bT:
	r = cc
	goto bU
aY:
	n = dJ
	goto aZ
a0:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y&2 != 0 {
		goto bW
	}
	cj = dK
bX:
	ck = 0
	if ck < n {
		goto bY
	}
	cl = ck
bZ:
	m.StepsLeft = c - 1
	dL = Fn8749(m, l3, cj, n>>31&n, cl)
	a = m.M
	c = m.StepsLeft
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	cm = dM
	goto a1
bW:
	cj = b + 38
	goto bX
bY:
	cl = n
	goto bZ
}
func Fn9542(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, cH, ar, O, cI, bh, cJ, bi, cK, bj, bk, bl, as, bm, at, bn int32
	var bo, cL, au, P, x, cM, bp, cN, I, cO, cP, C, j, cQ, Q, cR int32
	var av, L, cS, cT, R, aw, cU, bq, br, ax, bs, cV, bt, cW, bu, bv int32
	var ay, az, k, bw, n, o, bx, by, bz, aA, aB, S, T, aC, bA, aD int32
	var aE, U, V, aF, bB, W, aG, X, Y, aH, bC, aI, bD, s, y, t int32
	var J, cX, aJ, Z, aa, aK, bE, aL, bF, bG, aM, ab, aN, ac, bH, bI int32
	var bJ, aO, aP, ad, bK, aQ, bL, bM, aR, z, D, N, bN, cY, cZ, bO int32
	var bP, aS, l, bQ, p, q, bR, bS, bT, aT, aU, ae, af, aV, bU, aW int32
	var aX, ag, ah, aY, bV, ai, aZ, aj, ak, a0, bW, a1, bX, u, A, v int32
	var K, c0, a2, al, am, a3, bY, a4, bZ, b0, a5, an, a6, ao, b1, b2 int32
	var b3, a7, a8, ap, b4, a9, b5, b6, ba, B, E, c1, bb, b7, F, b8 int32
	var b9, i, bc, c2, c3, c4, c5, c6, ca, c7, cb, c8, cc, c9, da, cd int32
	var db, ce, dc, cf, dd, de, cg, df, ch, dg, ci, dh, di, cj, dj, ck int32
	var dk, cl, dl, dm, bd, d, dn, cm, do, r, f, g, w, c, cn, dp int32
	var be, G, aq, dq, dr, ds, dt, du, dv, e, h, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, co, cp, H int32
	var cq, cr, ek, el, em, en, bf, eo, ep, eq, cs, er, es, et, ct, eu int32
	var cu, ev, cv, ew, ex, cw, ey, cx, ez, cy, eA, eB, cz, eC, cA, eD int32
	var cB, eE, eF, cC, eG, cD, eH, cE int32
	var eI, eJ, eK, eL, eM, cF, eN, eO, eP, eQ, eR, cG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cJ, cK, cN, c4, dq, dr, ds, dt, dw, dx, dy, dz, dC, dD, dE, dF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dI, dJ, dK, dL, dO, dP, dQ, dR, dU, dV, dW, dX, d0, d1, d2, d3
	_, _, _, _, _, _, _, _, _ = d6, d7, d8, d9, ec, ed, ee, ef, er
	bg = 0
	cH = m.G0
	ar = 16
	O = cH - ar
	m.G0 = O
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cI
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bg
	bh = 25879776
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bh
	m.StepsLeft = b - 1
	cJ = Fn9504(m, l0+ar, l1+ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bh
	bi = 28
	m.StepsLeft = b - 1
	cK = Fn9504(m, l0+bi, l1+bi)
	a = m.M
	b = m.StepsLeft
	bj = 40
	base.MemoryCopy(m, l0+bj, l1+bj, int32(69))
	bk = 112
	bl = l0 + bk
	as = l1 + bk
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	switch bm - 1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
F:
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = eM
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cP
	C = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if C != 0 {
		goto G
	}
H:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = ax
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ax
	if l0 != l1 {
		goto I
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = az
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = az
f:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = c1
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = eR
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 25543456
	b7 = 188
	m.StepsLeft = b - 1
	Fn8478(m, l0+b7, l1+b7)
	a = m.M
	b = m.StepsLeft
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = cG
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bb
	F = O + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if b8 == bb {
		goto s
	}
	m.StepsLeft = b - 1
	b9 = Fn9543(m, b8)
	a = m.M
	b = m.StepsLeft
	if b9 == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if i == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+2388))
	if bc != 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	c4 = Fn9544(m, i+268)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+200)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25886168
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+204)))
	if c5&4 == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+216))
	ca = c6 - 4
	c7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	if cb != 0 {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+216))
	cc = c8 - 4
	if cc == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = 25837860
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+140)))
	if c9&4 == 0 {
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)+152))
	cd = da - 4
	db = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = db - 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if ce != 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)+152))
	cf = dc - 4
	if cf == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 25837860
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+76)))
	if dd&4 == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)+88))
	cg = de - 4
	df = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = df - 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)+88))
	ci = dg - 4
	if ci == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25837860
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if dh&4 == 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cj = di - 4
	dj = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = dj - 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if ck != 0 {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cl = dk - 4
	if cl == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
j:
	if i == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
t:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if dl|dm != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
k:
	m.G0 = O + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = I
	goto F
E:
	au = 0
	P = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if P == au {
		I = au
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn1061(m, 84)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		I = au
		goto a
	}
	cM = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(x))) = 25891684
	bp = 4
	m.StepsLeft = b - 1
	cN = Fn8750(m, x+bp, P+bp, 0)
	a = m.M
	b = m.StepsLeft
	eJ = *(*int64)(unsafe.Add(a, uint32(P)+74))
	*(*int64)(unsafe.Add(a, uint32(x)+74)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(P)+68))
	*(*int64)(unsafe.Add(a, uint32(x)+68)) = eK
	I = x
	goto a
D:
	at = 0
	bn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if bn == at {
		I = at
		goto a
	}
	m.StepsLeft = b - 1
	bo = Fn1061(m, 2436)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		I = at
		goto a
	}
	m.StepsLeft = b - 1
	cL = Fn9313(m, bo, bn)
	a = m.M
	b = m.StepsLeft
	I = cL
	goto a
G:
	m.StepsLeft = b - 1
	j = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto l
	}
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 34
	Q = j + 12
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	cF = *(*int64)(unsafe.Add(a, uint32(C)+60))
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = cF
	eN = *(*int64)(unsafe.Add(a, uint32(C)+68))
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(C)+76))
	*(*int64)(unsafe.Add(a, uint32(j)+76)) = eO
	cR = *(*int32)(unsafe.Add(a, uint32(C)+84))
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = cR
	av = base.I32_wrap_i64(cF)
	if av < 35 {
		goto M
	}
	m.StepsLeft = b - 1
	L = Fn1061(m, av+12)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto l
	}
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cT
	eP = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(L))) = eP
	R = L
N:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	cU = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cU
	eQ = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(R))) = eQ
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bq == 0 {
		goto l
	}
	br = 12
	base.MemoryCopy(m, R+br, aw+br, bq)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j
	goto H
M:
	R = Q
	goto N
m:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = N
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = N
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bN
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if base.B2i32(cY == N)|base.B2i32(N < bN) != 0 {
		goto f
	}
	cZ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+164)))
	bO = cZ + 1
	if bO == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aS = Fn1061(m, bO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aS
	if aS != 0 {
		l = aS
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 7
	goto f
v:
	bw = int32(*(*int16)(unsafe.Add(a, uint32(l1)+152)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(bw)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	o = bw + 1
	if (k^n)&3 != 0 {
		goto P
	}
	bx = 0
	by = base.B2i32(o != bx)
	if n&3 == bx {
		goto Q
	}
	if o == 0 {
		goto R
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bz)
	if bz == 0 {
		goto S
	}
	aA = 1
	aB = k + aA
	S = o - aA
	T = 0
	aC = n + aA
	if base.B2i32(aC&3 == T)|base.B2i32(S == T) == T {
		goto T
	}
	s = S
	y = aC
	t = aB
	J = base.B2i32(S != T)
d:
	if J == 0 {
		aR = t
		goto w
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cX == 0 {
		goto U
	}
	if uint32(s) < 4 {
		ab = s
		aN = y
		ac = t
		goto x
	}
	aJ = s
	Z = y
	aa = t
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	bE = -2139062144
	if (16843008-aK|aK)&bE != bE {
		bH = aJ
		bI = Z
		bJ = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK
	aL = 4
	bF = aa + aL
	bG = Z + aL
	aM = aJ - aL
	if 3 < uint32(aM) {
		aJ = aM
		Z = bG
		aa = bF
		goto V
	}
	ab = aM
	aN = bG
	ac = bF
x:
	if ab == 0 {
		aR = ac
		goto w
	}
	bH = ab
	bI = aN
	bJ = ac
W:
	aO = bH
	aP = bI
	ad = bJ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bK)
	if bK == 0 {
		goto Y
	}
	aQ = 1
	bL = ad + aQ
	bM = aO - aQ
	if bM != 0 {
		aO = bM
		aP = aP + aQ
		ad = bL
		goto X
	}
	aR = bL
w:
	z = 0
	D = aR
b:
	if z != 0 {
		goto Z
	}
aa:
	goto m
I:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bs
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	bt = 0
	if base.B2i32(cV == bt)|base.B2i32(bt < bs) != 0 {
		goto m
	}
	cW = int32(*(*int16)(unsafe.Add(a, uint32(l1)+152)))
	bu = cW + 1
	if bu == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	ay = Fn1061(m, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ay
	if ay != 0 {
		k = ay
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 7
	goto m
ab:
	bv = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bv
	k = bv
	goto v
P:
	ab = o
	aN = n
	ac = k
	goto x
Q:
	s = o
	y = n
	t = k
	J = by
	goto d
R:
	s = o
	y = n
	t = k
	J = by
	goto d
S:
	z = o
	D = k
	goto b
T:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bA)
	if bA == 0 {
		z = S
		D = aB
		goto b
	}
	aD = 2
	aE = k + aD
	U = o - aD
	V = 0
	aF = n + aD
	if base.B2i32(aF&3 == V)|base.B2i32(U == V) != V {
		s = U
		y = aF
		t = aE
		J = base.B2i32(U != V)
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bB)
	if bB == 0 {
		z = U
		D = aE
		goto b
	}
	W = 3
	aG = k + W
	X = o - W
	Y = 0
	aH = n + W
	if base.B2i32(aH&W == Y)|base.B2i32(X == Y) != Y {
		s = X
		y = aH
		t = aG
		J = base.B2i32(X != Y)
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bC)
	if bC == 0 {
		z = X
		D = aG
		goto b
	}
	aI = 4
	bD = o - aI
	s = bD
	y = n + aI
	t = k + aI
	J = base.B2i32(bD != 0)
	goto d
U:
	z = s
	D = t
	goto b
Y:
	z = aO
	D = ad
	goto b
Z:
	base.MemoryFill(m, D, int32(0), z)
	goto aa
u:
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+164)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(bQ)
	p = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	q = bQ + 1
	if (l^p)&3 != 0 {
		goto ac
	}
	bR = 0
	bS = base.B2i32(q != bR)
	if p&3 == bR {
		goto ad
	}
	if q == 0 {
		goto ae
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bT)
	if bT == 0 {
		goto af
	}
	aT = 1
	aU = l + aT
	ae = q - aT
	af = 0
	aV = p + aT
	if base.B2i32(aV&3 == af)|base.B2i32(ae == af) == af {
		goto ag
	}
	u = ae
	A = aV
	v = aU
	K = base.B2i32(ae != af)
e:
	if K == 0 {
		ba = v
		goto y
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if c0 == 0 {
		goto ah
	}
	if uint32(u) < 4 {
		an = u
		a6 = A
		ao = v
		goto z
	}
	a2 = u
	al = A
	am = v
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	bY = -2139062144
	if (16843008-a3|a3)&bY != bY {
		b1 = a2
		b2 = al
		b3 = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3
	a4 = 4
	bZ = am + a4
	b0 = al + a4
	a5 = a2 - a4
	if 3 < uint32(a5) {
		a2 = a5
		al = b0
		am = bZ
		goto ai
	}
	an = a5
	a6 = b0
	ao = bZ
z:
	if an == 0 {
		ba = ao
		goto y
	}
	b1 = an
	b2 = a6
	b3 = ao
aj:
	a7 = b1
	a8 = b2
	ap = b3
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(b4)
	if b4 == 0 {
		goto al
	}
	a9 = 1
	b5 = ap + a9
	b6 = a7 - a9
	if b6 != 0 {
		a7 = b6
		a8 = a8 + a9
		ap = b5
		goto ak
	}
	ba = b5
y:
	B = 0
	E = ba
c:
	if B != 0 {
		goto am
	}
an:
	goto f
O:
	bP = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bP
	l = bP
	goto u
ac:
	an = q
	a6 = p
	ao = l
	goto z
ad:
	u = q
	A = p
	v = l
	K = bS
	goto e
ae:
	u = q
	A = p
	v = l
	K = bS
	goto e
af:
	B = q
	E = l
	goto c
ag:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bU)
	if bU == 0 {
		B = ae
		E = aU
		goto c
	}
	aW = 2
	aX = l + aW
	ag = q - aW
	ah = 0
	aY = p + aW
	if base.B2i32(aY&3 == ah)|base.B2i32(ag == ah) != ah {
		u = ag
		A = aY
		v = aX
		K = base.B2i32(ag != ah)
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bV)
	if bV == 0 {
		B = ag
		E = aX
		goto c
	}
	ai = 3
	aZ = l + ai
	aj = q - ai
	ak = 0
	a0 = p + ai
	if base.B2i32(a0&ai == ak)|base.B2i32(aj == ak) != ak {
		u = aj
		A = a0
		v = aZ
		K = base.B2i32(aj != ak)
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(bW)
	if bW == 0 {
		B = aj
		E = aZ
		goto c
	}
	a1 = 4
	bX = q - a1
	u = bX
	A = p + a1
	v = l + a1
	K = base.B2i32(bX != 0)
	goto e
ah:
	B = u
	E = v
	goto c
al:
	B = a7
	E = ap
	goto c
am:
	base.MemoryFill(m, E, int32(0), B)
	goto an
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	m.StepsLeft = b - 1
	m.T0[c3].(func(*base.Module, int32))(m, bc)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	bd = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(2392)))
	m.StepsLeft = b - 1
	d = Fn1061(m, bd)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto A
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	cm = 0
	if base.B2i32(dn&3 == cm)|base.B2i32(bd == cm) != 0 {
		goto A
	}
	base.MemoryFill(m, d, int32(0), bd)
A:
	if d == 0 {
		goto ao
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+266)) = uint8(r)
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+204)) = uint16(f)
	g = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = g
	*(*uint16)(unsafe.Add(a, uint32(d)+140)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = g
	*(*uint16)(unsafe.Add(a, uint32(d)+76)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	w = 25886168
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	c = d + 268
	*(*uint8)(unsafe.Add(a, uint32(c)+2116)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+2114)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+2052)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+2048)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1988)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1984)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1924)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1920)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1860)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1856)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+1852)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+1850)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+1788)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1784)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1724)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1720)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1660)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1656)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1596)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+1588)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+1586)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+1524)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1520)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1460)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1456)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1396)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1328)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+1324)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+1322)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+1260)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1196)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1192)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1132)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+1068)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+1060)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+1058)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+996)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+992)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+932)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+868)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+794)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+732)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+668)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+604)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+530)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+404)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+266)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = 25886224
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+2388)) = cn
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if cn < dp {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if be != 0 {
		goto aq
	}
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if cp == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	H = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto as
	}
	en = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < en {
		goto n
	}
at:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+2388))
	if bf != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(d)+2388)) = H
	if H != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 7
n:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+2388))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = eq
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = d
	goto k
ap:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = cs
	m.StepsLeft = b - 1
	er = Fn9544(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25886168
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+204)))
	if es&4 == cs {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+216))
	ct = et - 4
	eu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = eu - 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cu != 0 {
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+216))
	cv = ev - 4
	if cv == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = 25837860
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if ew&4 == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+152))
	cw = ex - 4
	ey = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = ey - 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	if cx != 0 {
		goto p
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)+152))
	cy = ez - 4
	if cy == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 25837860
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if eA&4 == 0 {
		goto q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cz = eB - 4
	eC = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = eC - 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cA != 0 {
		goto q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cB = eD - 4
	if cB == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25837860
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if eE&4 == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cC = eF - 4
	eG = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = eG - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cE = eH - 4
	if cE == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
r:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto k
ao:
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < do {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = d
	goto k
aq:
	m.StepsLeft = b - 1
	G = Fn899(m, be, 25888100, 25886096, 0)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	e = Fn899(m, be, 25888100, 25886128, 0)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 5
C:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2384)))
	if ej != 0 {
		goto ay
	}
	co = 264
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = d + 4 + co
	goto ar
aw:
	aq = 0
	m.StepsLeft = b - 1
	dq = Fn8750(m, d+8, G+4, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dr = Fn8750(m, d+72, G+68, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ds = Fn8750(m, d+136, G+132, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dt = Fn8750(m, d+200, G+196, aq)
	a = m.M
	b = m.StepsLeft
	du = int32(*(*uint8)(unsafe.Add(a, uint32(G)+262)))
	*(*uint8)(unsafe.Add(a, uint32(d)+266)) = uint8(du)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(G)+260)))
	*(*uint16)(unsafe.Add(a, uint32(d)+264)) = uint16(dv)
	goto C
ax:
	h = 0
	m.StepsLeft = b - 1
	dw = Fn8750(m, d+276, e+8, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn8750(m, d+340, e+72, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dy = Fn8750(m, d+404, e+136, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dz = Fn8750(m, d+468, e+200, h)
	a = m.M
	b = m.StepsLeft
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+266)))
	*(*uint8)(unsafe.Add(a, uint32(c)+266)) = uint8(dA)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+264)))
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(dB)
	m.StepsLeft = b - 1
	dC = Fn8750(m, d+540, e+272, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dD = Fn8750(m, d+604, e+336, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dE = Fn8750(m, d+668, e+400, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dF = Fn8750(m, d+732, e+464, h)
	a = m.M
	b = m.StepsLeft
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+530)))
	*(*uint8)(unsafe.Add(a, uint32(c)+530)) = uint8(dG)
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+528)))
	*(*uint16)(unsafe.Add(a, uint32(c)+528)) = uint16(dH)
	m.StepsLeft = b - 1
	dI = Fn8750(m, d+804, e+536, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dJ = Fn8750(m, d+868, e+600, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dK = Fn8750(m, d+932, e+664, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dL = Fn8750(m, d+996, e+728, h)
	a = m.M
	b = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+794)))
	*(*uint8)(unsafe.Add(a, uint32(c)+794)) = uint8(dM)
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+792)))
	*(*uint16)(unsafe.Add(a, uint32(c)+792)) = uint16(dN)
	m.StepsLeft = b - 1
	dO = Fn8750(m, d+1068, e+800, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dP = Fn8750(m, d+1132, e+864, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dQ = Fn8750(m, d+1196, e+928, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dR = Fn8750(m, d+1260, e+992, h)
	a = m.M
	b = m.StepsLeft
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1058)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1058)) = uint8(dS)
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1056)))
	*(*uint16)(unsafe.Add(a, uint32(c)+1056)) = uint16(dT)
	m.StepsLeft = b - 1
	dU = Fn8750(m, d+1332, e+1064, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dV = Fn8750(m, d+1396, e+1128, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dW = Fn8750(m, d+1460, e+1192, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dX = Fn8750(m, d+1524, e+1256, h)
	a = m.M
	b = m.StepsLeft
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1322)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1322)) = uint8(dY)
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1320)))
	*(*uint16)(unsafe.Add(a, uint32(c)+1320)) = uint16(dZ)
	m.StepsLeft = b - 1
	d0 = Fn8750(m, d+1596, e+1328, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d1 = Fn8750(m, d+1660, e+1392, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d2 = Fn8750(m, d+1724, e+1456, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d3 = Fn8750(m, d+1788, e+1520, h)
	a = m.M
	b = m.StepsLeft
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1586)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1586)) = uint8(d4)
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1584)))
	*(*uint16)(unsafe.Add(a, uint32(c)+1584)) = uint16(d5)
	m.StepsLeft = b - 1
	d6 = Fn8750(m, d+1860, e+1592, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d7 = Fn8750(m, d+1924, e+1656, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d8 = Fn8750(m, d+1988, e+1720, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d9 = Fn8750(m, d+2052, e+1784, h)
	a = m.M
	b = m.StepsLeft
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1850)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1850)) = uint8(ea)
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1848)))
	*(*uint16)(unsafe.Add(a, uint32(c)+1848)) = uint16(eb)
	m.StepsLeft = b - 1
	ec = Fn8750(m, d+2124, e+1856, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ed = Fn8750(m, d+2188, e+1920, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ee = Fn8750(m, d+2252, e+1984, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ef = Fn8750(m, d+2316, e+2048, h)
	a = m.M
	b = m.StepsLeft
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2112)))
	*(*uint16)(unsafe.Add(a, uint32(c)+2112)) = uint16(eg)
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2114)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2114)) = uint8(eh)
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2116)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2116)) = uint8(ei)
	goto C
ay:
	co = 0
	goto az
as:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cq
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = 25893048
	m.StepsLeft = b - 1
	cr = Fn9963(m, H, cp)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	if ek <= cq {
		goto at
	}
	el = *(*int32)(unsafe.Add(a, uint32(cr)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+4))
	m.StepsLeft = b - 1
	m.T0[em].(func(*base.Module, int32))(m, cr)
	a = m.M
	b = m.StepsLeft
	goto n
au:
	eo = *(*int32)(unsafe.Add(a, uint32(bf)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	m.StepsLeft = b - 1
	m.T0[ep].(func(*base.Module, int32))(m, bf)
	a = m.M
	b = m.StepsLeft
	goto av
}
func Fn9813(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cm, cn, ab, eD, aS, co, eE, cp, eF, cq, eG, eH, eI, G, ac, eJ int32
	var aT, ad, eK, aU, cr, aV, cs, eL, ct, ae, cu, eM, eN, eO, eP, eQ int32
	var cv, eR, H, af, eS, aW, ag, eT, aX, cw, j, cx, cy, cz, s, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, cA, ah, e6, aY, cB int32
	var e7, cC, e8, cD, e9, fa, fb, I, ai, fc, aZ, aj, fd, a0, cE, a1 int32
	var cF, fe, cG, ak, cH, ff, fg, fh, fi, c, a2, al, cI, a3, cJ, f int32
	var T, cK, z, a4, cL, a5, fj, a6, cM, k, cN, cO, cP, t, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, ft, a7, fu, fv, fw, fx, a8, fy, fz int32
	var J, A, K, fA, fB, a9, ba, cQ, fC, cR, fD, bb, bc, am, fE, bd int32
	var an, cS, cT, cU, ao, cV, be, fF, fG, cW, cX, cY, cZ, fH, U, fI int32
	var ap, bf, c0, c1, fJ, fK, bg, L, u, fL, bh, aq, fM, bi, c2, bj int32
	var c3, fN, c4, ar, as, c5, bk, c6, g, v, c7, fO, fP, bl, bm, fQ int32
	var c8, c9, bn, fR, da, fS, fT, fU, at, fV, bo, bp, fW, bq, db, l int32
	var dc, dd, de, B, br, fX, au, fY, fZ, df, f0, N, C, f1, dg, dh int32
	var f2, bs, bt, f3, bu, di, n, dj, dk, dl, D, dm, dn, do, dp, av int32
	var bv, dq, bw, dr, d, e, bx, by, V, aw, ds, dt, bz, f4, bA, du int32
	var o, dv, dw, dx, w, f5, ax, f6, f7, f8, f9, bB, ga, gb, bC, ay int32
	var gc, bD, bE, gd, bF, W, dy, dz, dA, bG, dB, bH, dC, dD, dE, x int32
	var X, ge, dF, dG, gf, bI, gg, gh, dH, bJ, gi, O, az, Y, dI, bK int32
	var bL, dJ, gj, dK, dL, gk, bM, dM, gl, gm, dN, dO, gn, gp, Z, gq int32
	var aA, bN, dP, dQ, gr, bO, bP, P, E, gs, bQ, aB, gt, bR, dR, bS int32
	var dS, gu, dT, aC, bT, dU, bU, dV, gv, bV, aD, gw, bW, dW, gx, dX int32
	var gy, h, dY, gz, p, i, bX, aa, bY, dZ, gA, d0, gB, gC, bZ, b0 int32
	var gD, b1, d1, q, d2, d3, d4, F, d5, d6, d7, gE, b2, d8, gF, gG int32
	var b3, aE, aF, aG, b4, d9, b5, b6, ea, aH, eb, ec, gH, ed, gI, b7 int32
	var gJ, gK, ee, b8, ef, b9, eg, gL, eh, aI, gM, ca, ei, gN, ej, gO int32
	var ek, gP, gQ, gR, Q, aJ, gS, cb, aK, gT, cc, el, cd, em, gU, en int32
	var aL, eo, gV, gW, gX, gY, gZ, ep, g0, R, aM, g1, ce, aN, g2, cf int32
	var eq, r, er, es, et, y, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, eu, aO, hf, cg, ev, hg, ew, hh, ex, hi, hj, hk, S, aP int32
	var hl, ch, aQ, hm, ci, ey, cj, ez, hn, eA, aR, eB, ho, hp, hq int32
	var hr, hs, ht, hu, hv, ck, eC, hw, cl, hx, hy, hz int64
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if aS < cm {
		goto O
	}
	co = aS >> 5
P:
	if uint32(co) <= uint32(cn) {
		goto u
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if aS&2 != 0 {
		goto Q
	}
	cp = eE
R:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1+cp))))
	if eF != 42 {
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+48)))
	if eG == 1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(cq)+52)) = cm
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(eH)+48)) = uint8(eI)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(ac)+4)))
	if aT < 0 {
		goto T
	}
	ad = aT >> 5
U:
	if G == ad {
		ae = 2
		goto v
	}
	if uint32(ad) <= uint32(G) {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if aT&2 != 0 {
		goto V
	}
	aU = eK
W:
	cr = aU + G<<1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if aV&63488 != 55296 {
		goto e
	}
	if aV&1024 == 0 {
		goto X
	}
	if G <= 0 {
		goto e
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cr-2))))
	if base.B2i32(ct&64512 != 55296)|base.B2i32(uint32(aV+ct<<10-56613888) <= 65535) != 0 {
		goto e
	}
	ae = 2
v:
	cu = ae + G
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = cu
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*int32)(unsafe.Add(a, uint32(eM)+152)) = cu
	m.StepsLeft = b - 1
	Fn9827(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(eN)+156)) = eO
u:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eP {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	cv = eQ + 136
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(cv))) = eR
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	eS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(af)+4)))
	if aW < 0 {
		goto Z
	}
	ag = aW >> 5
aa:
	if H == ag {
		goto F
	}
	if uint32(ag) <= uint32(H) {
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if aW&2 != 0 {
		goto ab
	}
	aX = eT
ac:
	cw = aX + H<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	if j&63488 != 55296 {
		s = j
		goto f
	}
	if j&1024 == 0 {
		goto ad
	}
	if H <= 0 {
		s = j
		goto f
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cw-2))))
	if cz&64512 != 55296 {
		s = j
		goto f
	}
	s = j + cz<<10 - 56613888
f:
	switch s - 35 {
	case 0, 7, 9, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 29:
		goto F
	case 1, 3, 4, 5, 6, 12, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128:
		goto b
	case 2:
		goto ae
	case 8:
		goto af
	case 10:
		goto ag
	case 129:
		goto ah
	default:
	}
	if s != 8240 {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(eW)+129)) = uint8(eX)
b:
	m.StepsLeft = b - 1
	Fn9827(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e4 <= 0 {
		goto Y
	}
ai:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < e5 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(ah)+4)))
	if aY < 0 {
		goto aj
	}
	cB = aY >> 5
ak:
	if uint32(cB) <= uint32(cA) {
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if aY&2 != 0 {
		goto al
	}
	cC = e7
am:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1+cC))))
	if e8 != 42 {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+48)))
	if e9 == 1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cD)+52)) = 1
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(fa)+48)) = uint8(fb)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	fc = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(ai)+4)))
	if aZ < 0 {
		goto ao
	}
	aj = aZ >> 5
ap:
	if I == aj {
		ak = 2
		goto x
	}
	if uint32(aj) <= uint32(I) {
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if aZ&2 != 0 {
		goto aq
	}
	a0 = fd
ar:
	cE = a0 + I<<1
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if a1&63488 != 55296 {
		goto g
	}
	if a1&1024 == 0 {
		goto as
	}
	if I <= 0 {
		goto g
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cE-2))))
	if base.B2i32(cG&64512 != 55296)|base.B2i32(uint32(a1+cG<<10-56613888) <= 65535) != 0 {
		goto g
	}
	ak = 2
x:
	cH = ak + I
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = cH
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*int32)(unsafe.Add(a, uint32(ff)+152)) = cH
	m.StepsLeft = b - 1
	Fn9827(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(fg)+156)) = fh
w:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fi {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	cI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(al)+4)))
	if a3 < 0 {
		goto at
	}
	cJ = a3 >> 5
au:
	if a2 == cJ {
		g = al
		v = a2
		goto y
	}
	f = c + 56
	T = al
	cK = cI
	z = a2
	a4 = a3
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = base.I32_extend16_s(a4)
	if cL < 0 {
		goto aw
	}
	a5 = cL >> 5
ax:
	if uint32(a5) <= uint32(z) {
		g = T
		v = z
		goto y
	}
	fj = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if a4&2 != 0 {
		goto ay
	}
	a6 = fj
az:
	cM = a6 + z<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	if k&63488 != 55296 {
		t = k
		goto h
	}
	if k&1024 == 0 {
		goto aA
	}
	if z <= 0 {
		t = k
		goto h
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cM-2))))
	if cP&64512 != 55296 {
		t = k
		goto h
	}
	t = k + cP<<10 - 56613888
h:
	if 10 <= uint32(t-48) {
		goto aB
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < fw {
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fx + a8
	hu = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = hu + 1
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fy + a8
	fz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fz + a8
	J = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	K = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if fA != 0 {
		goto aC
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ba = K >> 5
	if K < 0 {
		goto aD
	}
	cQ = ba
aE:
	if uint32(cQ) <= uint32(J) {
		bb = a9
		bc = ba
		goto G
	}
	fC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if K&2 != 0 {
		goto aF
	}
	cR = fC
aG:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1+cR))))
	if fD == 48 {
		goto j
	}
	bb = a9
	bc = ba
G:
	if K < 0 {
		goto aH
	}
	am = bc
aI:
	if am != J {
		goto aJ
	}
	cV = 207
aK:
	be = base.I32_extend8_s(cV)
	if be == 0 {
		goto aL
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < cW {
		goto aM
	}
	cX = 0
aN:
	cY = 1
	cZ = cX + cY
	m.StepsLeft = b - 1
	Fn9537(m, f, cZ)
	a = m.M
	b = m.StepsLeft
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if fH == cY {
		goto aO
	}
	hv = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = base.I64_extend_i32_s(be) | hv&-16
aP:
	fK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fK + cZ
j:
	bg = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	fL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bh = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if bh < 0 {
		goto aQ
	}
	aq = bh >> 5
aR:
	if L == aq {
		ar = bg
		goto z
	}
	if uint32(aq) <= uint32(L) {
		goto k
	}
	fM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bh&2 != 0 {
		goto aS
	}
	bi = fM
aT:
	c2 = bi + L<<1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	if bj&63488 != 55296 {
		goto k
	}
	if bj&1024 == 0 {
		goto aU
	}
	if L <= 0 {
		goto k
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c2-2))))
	if c4&64512 != 55296 {
		goto k
	}
	if 65535 < uint32(bj+c4<<10-56613888) {
		ar = bg
		goto z
	}
k:
	ar = 1
z:
	as = L + ar
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = as
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	if bk < 0 {
		goto aV
	}
	c6 = bk >> 5
aW:
	if as != c6 {
		T = u
		cK = c5
		z = as
		a4 = bk
		goto av
	}
	g = u
	v = as
y:
	ck = *(*int64)(unsafe.Add(a, uint32(c)))
	c7 = base.I32_wrap_i64(ck)
	if base.B2i32(ck&65535 == 0)&base.B2i32(uint32(c7) < 4294901760) != 0 {
		goto i
	}
	eC = 281470681743360
	if base.B2i32(65535 < uint32(c7))|base.B2i32(ck&eC == eC) == 0 {
		goto aX
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fO {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if bl < 0 {
		goto aY
	}
	bm = bl >> 5
aZ:
	if uint32(bm) <= uint32(v) {
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bl&2 != 0 {
		goto a0
	}
	c8 = fQ
a1:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1+c8))))
	if c9 != 164 {
		goto a2
	}
	at = v + 1
	if at == bm {
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if bo < 0 {
		goto a3
	}
	bp = bo >> 5
a4:
	if uint32(bp) <= uint32(at) {
		B = 65535
		goto l
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bo&2 != 0 {
		goto a5
	}
	bq = fW
a6:
	db = bq + at<<1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	if l&63488 != 55296 {
		B = l
		goto l
	}
	if l&1024 == 0 {
		goto a7
	}
	if at <= 0 {
		B = l
		goto l
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(db-2))))
	if de&64512 != 55296 {
		B = l
		goto l
	}
	B = l + de<<10 - 56613888
l:
	br = B
a8:
	if base.B2i32(10 <= uint32(br-48))&base.B2i32(br != 35) != 0 {
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(fX)+130)) = uint8(au)
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*uint8)(unsafe.Add(a, uint32(fY)+131)) = uint8(au)
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*uint8)(unsafe.Add(a, uint32(fZ)+40)) = uint8(au)
	df = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	f0 = *(*int32)(unsafe.Add(a, uint32(df)+44))
	*(*int32)(unsafe.Add(a, uint32(df)+44)) = f0 + au
	N = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	f1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dg = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if dg < 0 {
		goto a9
	}
	dh = dg >> 5
ba:
	if N != dh {
		goto bb
	}
	do = 2
bc:
	dp = do + N
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = dp
	av = C
	bv = dp
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(av)+8))
	bw = int32(*(*int16)(unsafe.Add(a, uint32(av)+4)))
	if bw < 0 {
		goto be
	}
	dr = bw >> 5
bf:
	if bv == dr {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	e = d + 56
	bx = av
	by = bw
	V = bv
	aw = 0
	ds = dq
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = base.I32_extend16_s(by)
	if dt < 0 {
		goto bh
	}
	bz = dt >> 5
bi:
	if uint32(bz) <= uint32(V) {
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if by&2 != 0 {
		goto bj
	}
	bA = f4
bk:
	du = bA + V<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if o&63488 != 55296 {
		w = o
		goto m
	}
	if o&1024 == 0 {
		goto bl
	}
	if V <= 0 {
		w = o
		goto m
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(du-2))))
	if dx&64512 != 55296 {
		w = o
		goto m
	}
	w = o + dx<<10 - 56613888
m:
	if 10 <= uint32(w-48) {
		goto bm
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 0 < f8 {
		goto i
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f9 + bB
	ga = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ga + bB
	gb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = gb + bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gc = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(ay)+4)))
	if bD < 0 {
		goto bn
	}
	bE = bD >> 5
bo:
	if uint32(bC) < uint32(bE) {
		goto bp
	}
	bH = 207
bq:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dD = 0
	if dD < dC {
		goto br
	}
	dE = dD
bs:
	x = aw + dE + 1
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if ge != 0 {
		O = X
		goto H
	}
	if x+X < 16 {
		dN = X
		goto I
	}
	hw = *(*int64)(unsafe.Add(a, uint32(e)+48))
	dF = 1
	dG = 40
	m.StepsLeft = b - 1
	gf = Fn1063(m, dF, dG)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dG
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gf
	if X <= 0 {
		O = X
		goto H
	}
	bI = 0
	cl = hw
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	gh = base.I32_wrap_i64(cl) & 15
	*(*uint8)(unsafe.Add(a, uint32(gg+bI))) = uint8(gh)
	dH = bI + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dH < bJ {
		bI = dH
		cl = int64(uint64(cl) >> 4)
		goto bt
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if gi != 1 {
		dN = bJ
		goto I
	}
	O = bJ
H:
	az = x + O
	if az != 0 {
		goto bu
	}
	bM = O
bv:
	if bM != 0 {
		goto bw
	}
bx:
	if x != 0 {
		goto by
	}
bz:
	gm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dO = gm
bA:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x + dO
	gn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gn - x
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	if gp == 1 {
		goto bB
	}
	hy = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = base.I64_extend8_s(base.I64_extend_i32_u(bH)) | hy&-16
J:
	bO = 0
K:
	bP = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if bQ < 0 {
		goto bC
	}
	aB = bQ >> 5
bD:
	if P == aB {
		aC = bP
		goto A
	}
	if uint32(aB) <= uint32(P) {
		goto n
	}
	gt = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bQ&2 != 0 {
		goto bE
	}
	bR = gt
bF:
	dR = bR + P<<1
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if bS&63488 != 55296 {
		goto n
	}
	if bS&1024 == 0 {
		goto bG
	}
	if P <= 0 {
		goto n
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(dR-2))))
	if dT&64512 != 55296 {
		goto n
	}
	if 65535 < uint32(bS+dT<<10-56613888) {
		aC = bP
		goto A
	}
n:
	aC = 1
A:
	bT = aC + P
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = bT
	dU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if bU < 0 {
		goto bH
	}
	dV = bU >> 5
bI:
	if bT != dV {
		bx = E
		by = bU
		V = bT
		aw = bO
		ds = dU
		goto bg
	}
c:
	gv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gv {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gw = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	bW = int32(*(*int16)(unsafe.Add(a, uint32(aD)+4)))
	if bW < 0 {
		goto bJ
	}
	dW = bW >> 5
bK:
	if uint32(dW) <= uint32(bV) {
		goto o
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if bW&2 != 0 {
		goto bL
	}
	dX = gx
bM:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1+dX))))
	if gy != 69 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	hz = int64(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if hz<<16 != 4294901760 {
		goto bN
	}
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = bV + dY
	gz = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = gz + dY
	p = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	bY = aa >> 5
	if aa < 0 {
		goto bO
	}
	dZ = bY
bP:
	if uint32(dZ) <= uint32(p) {
		b3 = i
		aE = aa
		aF = bX
		aG = p
		b4 = bY
		goto L
	}
	gA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aa&2 != 0 {
		goto bQ
	}
	d0 = gA
bR:
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1+d0))))
	if gB != 43 {
		b3 = i
		aE = aa
		aF = bX
		aG = p
		b4 = bY
		goto L
	}
	gC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if bZ < 0 {
		goto bS
	}
	b0 = bZ >> 5
bT:
	if uint32(b0) <= uint32(p) {
		F = 65535
		goto p
	}
	gD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bZ&2 != 0 {
		goto bU
	}
	b1 = gD
bV:
	d1 = b1 + p<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	if q&63488 != 55296 {
		F = q
		goto p
	}
	if q&1024 == 0 {
		goto bW
	}
	if p <= 0 {
		F = q
		goto p
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d1-2))))
	if d4&64512 != 55296 {
		F = q
		goto p
	}
	F = q + d4<<10 - 56613888
p:
	d5 = F
bX:
	if uint32(d5) < 65536 {
		goto bY
	}
	d6 = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = d6 + p
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+120)) = uint8(d7)
	gE = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = gE + d7
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(b2)+4)))
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	gG = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b3 = b2
	aE = d8
	aF = gG
	aG = gF
	b4 = d8 >> 5
L:
	if aE < 0 {
		goto b0
	}
	d9 = b4
b1:
	if aG == d9 {
		goto o
	}
	b5 = b3
	b6 = aE
	ea = aF
	aH = aG
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = base.I32_extend16_s(b6)
	if eb < 0 {
		goto b3
	}
	ec = eb >> 5
b4:
	if uint32(ec) <= uint32(aH) {
		goto o
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if b6&2 != 0 {
		goto b5
	}
	ed = gH
b6:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1+ed))))
	if gI != 48 {
		goto o
	}
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = aH + b7
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+124))
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = gJ + b7
	gK = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = gK + b7
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	ef = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(b8)+4)))
	if b9 < 0 {
		goto b7
	}
	eg = b9 >> 5
b8:
	if ee != eg {
		b5 = b8
		b6 = b9
		ea = ef
		aH = ee
		goto b2
	}
o:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gL {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gM = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(aI)+4)))
	if ca < 0 {
		goto b9
	}
	ei = ca >> 5
ca:
	if uint32(ei) <= uint32(eh) {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if ca&2 != 0 {
		goto cb
	}
	ej = gN
cc:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(eh<<1+ej))))
	if gO != 42 {
		goto B
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+48)))
	if gP == 1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ek)+52)) = 2
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(gQ)+48)) = uint8(gR)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	gS = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cb = int32(*(*int16)(unsafe.Add(a, uint32(aJ)+4)))
	if cb < 0 {
		goto ce
	}
	aK = cb >> 5
cf:
	if Q == aK {
		aL = 2
		goto C
	}
	if uint32(aK) <= uint32(Q) {
		goto q
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if cb&2 != 0 {
		goto cg
	}
	cc = gT
ch:
	el = cc + Q<<1
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	if cd&63488 != 55296 {
		goto q
	}
	if cd&1024 == 0 {
		goto ci
	}
	if Q <= 0 {
		goto q
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(el-2))))
	if base.B2i32(en&64512 != 55296)|base.B2i32(uint32(cd+en<<10-56613888) <= 65535) != 0 {
		goto q
	}
	aL = 2
C:
	eo = aL + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = eo
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*int32)(unsafe.Add(a, uint32(gV)+152)) = eo
	m.StepsLeft = b - 1
	Fn9827(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(gW)+156)) = gX
B:
	gY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gY {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ep = gZ + 144
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(ep))) = g0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	g1 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(aM)+4)))
	if ce < 0 {
		goto ck
	}
	aN = ce >> 5
cl:
	if R == aN {
		goto M
	}
	if uint32(aN) <= uint32(R) {
		goto d
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if ce&2 != 0 {
		goto cm
	}
	cf = g2
cn:
	eq = cf + R<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	if r&63488 != 55296 {
		y = r
		goto r
	}
	if r&1024 == 0 {
		goto co
	}
	if R <= 0 {
		y = r
		goto r
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(eq-2))))
	if et&64512 != 55296 {
		y = r
		goto r
	}
	y = r + et<<10 - 56613888
r:
	switch y - 35 {
	case 0, 7, 9, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 29:
		goto M
	case 1, 3, 4, 5, 6, 12, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128:
		goto d
	case 2:
		goto cp
	case 8:
		goto cq
	case 10:
		goto cr
	case 129:
		goto cs
	default:
	}
	if y != 8240 {
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g5)+129)) = uint8(g6)
d:
	m.StepsLeft = b - 1
	Fn9827(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	hd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hd <= 0 {
		goto cj
	}
ct:
	he = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < he {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hf = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(aO)+4)))
	if cg < 0 {
		goto cu
	}
	ev = cg >> 5
cv:
	if uint32(ev) <= uint32(eu) {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if cg&2 != 0 {
		goto cw
	}
	ew = hg
cx:
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(eu<<1+ew))))
	if hh != 42 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+48)))
	if hi == 1 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ex)+52)) = 3
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(hj)+48)) = uint8(hk)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	hl = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ch = int32(*(*int16)(unsafe.Add(a, uint32(aP)+4)))
	if ch < 0 {
		goto cz
	}
	aQ = ch >> 5
cA:
	if S == aQ {
		aR = 2
		goto D
	}
	if uint32(aQ) <= uint32(S) {
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if ch&2 != 0 {
		goto cB
	}
	ci = hm
cC:
	ey = ci + S<<1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ey))))
	if cj&63488 != 55296 {
		goto s
	}
	if cj&1024 == 0 {
		goto cD
	}
	if S <= 0 {
		goto s
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ey-2))))
	if base.B2i32(eA&64512 != 55296)|base.B2i32(uint32(cj+eA<<10-56613888) <= 65535) != 0 {
		goto s
	}
	aR = 2
D:
	eB = aR + S
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = eB
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*int32)(unsafe.Add(a, uint32(ho)+152)) = eB
	m.StepsLeft = b - 1
	Fn9827(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(hp)+156)) = hq
a:
	m.StepsLeft = b
	return
O:
	co = eD
	goto P
Q:
	cp = ab + 6
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto u
T:
	ad = eJ
	goto U
e:
	ae = 1
	goto v
V:
	aU = ac + 6
	goto W
X:
	cs = G + 1
	if cs == ad {
		goto e
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(aU+cs<<1))))
	if eL&64512 != 56320 {
		goto e
	}
	ae = 2
	goto v
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65792
	m.StepsLeft = b
	return
cE:
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = H
	goto ai
F:
	goto cE
Z:
	ag = eS
	goto aa
ab:
	aX = af + 6
	goto ac
ad:
	cx = H + 1
	if ag == cx {
		s = j
		goto f
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(aX+cx<<1))))
	if cy&64512 != 56320 {
		s = j
		goto f
	}
	s = j<<10 + cy - 56613888
	goto f
af:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e2)+133)) = uint8(e3)
	goto b
ag:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	e1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e0)+132)) = uint8(e1)
	goto b
ah:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(eY)+130)) = uint8(eZ)
	goto b
ae:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU)+128)) = uint8(eV)
	goto b
aj:
	cB = e6
	goto ak
al:
	cC = ah + 6
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto w
ao:
	aj = fc
	goto ap
g:
	ak = 1
	goto x
aq:
	a0 = ai + 6
	goto ar
as:
	cF = I + 1
	if cF == aj {
		goto g
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(a0+cF<<1))))
	if fe&64512 != 56320 {
		goto g
	}
	ak = 2
	goto x
at:
	cJ = cI
	goto au
aw:
	a5 = cK
	goto ax
ay:
	a6 = T + 6
	goto az
aA:
	cN = z + 1
	if a5 == cN {
		t = k
		goto h
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(a6+cN<<1))))
	if cO&64512 != 56320 {
		t = k
		goto h
	}
	t = k<<10 + cO - 56613888
	goto h
aB:
	switch t - 35 {
	case 0:
		goto cF
	default:
		g = T
		v = z
		goto y
	case 9:
		goto cG
	case 29:
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < fr {
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < fs {
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ft + a7
	ht = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ht + 1
	fu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fu + a7
	fv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fv + a7
	goto j
cF:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < fl {
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fm + 1
	hs = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = hs + 1
	fn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < fn {
		goto cH
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fp + 1
cI:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fq + 1
	goto j
cG:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fk + 1
	hr = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = hr << 16
	goto j
cH:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fo + 1
	goto cI
aC:
	fB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bb = fB
	bc = K >> 5
	goto G
aD:
	cQ = a9
	goto aE
aF:
	cR = A + 6
	goto aG
aH:
	am = bb
	goto aI
aJ:
	if uint32(am) <= uint32(J) {
		ao = 255
		goto E
	}
	fE = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if K&2 != 0 {
		goto cJ
	}
	bd = fE
cK:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(bd+J<<1))))
	if an&64512 != 55296 {
		ao = an
		goto E
	}
	cS = J + 1
	if cS == am {
		ao = an
		goto E
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(bd+cS<<1))))
	if cT&64512 == 56320 {
		goto cL
	}
	cU = an
cM:
	ao = cU
E:
	cV = ao - 48
	goto aK
cJ:
	bd = A + 6
	goto cK
cL:
	cU = cT
	goto cM
aL:
	fF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fF == 0 {
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fG + 1
	goto j
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	cX = cW
	goto aN
aO:
	U = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if 0 < U {
		goto cN
	}
	m.StepsLeft = b - 1
	ap = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if U != 0 {
		goto cO
	}
cP:
	c0 = 1 - U
	if c0 != 0 {
		goto cQ
	}
cR:
	if bf != 25542640 {
		goto cS
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ap
	c1 = ap
cU:
	fJ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(be)
	goto aP
cN:
	fI = *(*int32)(unsafe.Add(a, uint32(f)+48))
	c1 = fI
	goto cU
cO:
	base.MemoryCopy(m, ap, bf, U)
	goto cP
cQ:
	base.MemoryFill(m, ap+U, int32(0), c0)
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto cT
aQ:
	aq = fL
	goto aR
aS:
	bi = u + 6
	goto aT
aU:
	c3 = L + 1
	if c3 == aq {
		goto k
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(bi+c3<<1))))
	if fN&64512 != 56320 {
		goto k
	}
	ar = bg
	goto z
aV:
	c6 = c5
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65799
	m.StepsLeft = b
	return
aY:
	bm = fP
	goto aZ
a0:
	c8 = g + 6
	goto a1
a2:
	if c9 != 46 {
		goto c
	}
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = v + bn
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	*(*uint8)(unsafe.Add(a, uint32(fR)+40)) = uint8(bn)
	da = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	fS = *(*int32)(unsafe.Add(a, uint32(da)+44))
	*(*int32)(unsafe.Add(a, uint32(da)+44)) = fS + bn
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	av = fT
	bv = fU
	goto bd
a3:
	bp = fV
	goto a4
a5:
	bq = g + 6
	goto a6
a7:
	dc = v + 2
	if dc == bp {
		B = l
		goto l
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bq+dc<<1))))
	if dd&64512 != 56320 {
		B = l
		goto l
	}
	br = l<<10 + dd - 56613888
	goto a8
a9:
	dh = f1
	goto ba
bb:
	f2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if bs < 0 {
		goto cV
	}
	bt = bs >> 5
cW:
	if uint32(bt) <= uint32(N) {
		D = 65535
		goto t
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bs&2 != 0 {
		goto cX
	}
	bu = f3
cY:
	di = bu + N<<1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if n&63488 != 55296 {
		D = n
		goto t
	}
	if n&1024 == 0 {
		goto cZ
	}
	if N <= 0 {
		D = n
		goto t
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(di-2))))
	if dl&64512 != 55296 {
		D = n
		goto t
	}
	D = n + dl<<10 - 56613888
t:
	dm = D
c0:
	if uint32(dm) < 65536 {
		goto c1
	}
	dn = 2
c2:
	do = dn
	goto bc
cV:
	bt = f2
	goto cW
cX:
	bu = C + 6
	goto cY
cZ:
	dj = N + 1
	if dj == bt {
		D = n
		goto t
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bu+dj<<1))))
	if dk&64512 != 56320 {
		D = n
		goto t
	}
	dm = n<<10 + dk - 56613888
	goto c0
c1:
	dn = 1
	goto c2
be:
	dr = dq
	goto bf
bh:
	bz = ds
	goto bi
bj:
	bA = bx + 6
	goto bk
bl:
	dv = V + 1
	if dv == bz {
		w = o
		goto m
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bA+dv<<1))))
	if dw&64512 != 56320 {
		w = o
		goto m
	}
	w = o<<10 + dw - 56613888
	goto m
bm:
	if w != 35 {
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f5 + ax
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f6 + ax
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f7 + ax
	bO = aw + ax
	goto K
bn:
	bE = gc
	goto bo
bp:
	gd = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if bD&2 != 0 {
		goto c3
	}
	bF = gd
c4:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(bF+bC<<1))))
	if W == 48 {
		bO = aw + 1
		goto K
	}
	if W&64512 != 55296 {
		bG = W
		goto N
	}
	dy = bC + 1
	if dy == bE {
		bG = W
		goto N
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bF+dy<<1))))
	if dz&64512 == 56320 {
		goto c5
	}
	dA = W
c6:
	bG = dA
N:
	dB = bG - 48
	if dB&255 == 0 {
		goto J
	}
	bH = dB
	goto bq
c3:
	bF = ay + 6
	goto c4
c5:
	dA = dz
	goto c6
br:
	dE = dC
	goto bs
I:
	hx = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = hx << (uint(base.I64_extend_i32_u(x<<2)) % 64)
	dO = dN
	goto bA
bu:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if Y < az {
		goto c7
	}
	dL = O
c8:
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(gk)
	bM = dL
	goto bv
c7:
	dI = az << 1
	m.StepsLeft = b - 1
	bK = Fn1061(m, dI)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if Y != 0 {
		goto c9
	}
da:
	dJ = az - Y
	if dJ != 0 {
		goto db
	}
dc:
	if bL != 25542640 {
		goto dd
	}
	dK = O
de:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dI
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bK
	dL = dK
	goto c8
c9:
	base.MemoryCopy(m, bK, bL, Y)
	goto da
db:
	base.MemoryFill(m, Y+bK, int32(0), dJ)
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn1062(m, bL)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dK = gj
	goto de
bw:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+48))
	base.MemoryCopy(m, dM+x, dM, bM)
	goto bx
by:
	gl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	base.MemoryFill(m, gl, int32(0), x)
	goto bz
bB:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < Z {
		goto df
	}
	m.StepsLeft = b - 1
	aA = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if Z != 0 {
		goto dg
	}
dh:
	dP = 1 - Z
	if dP != 0 {
		goto di
	}
dj:
	if bN != 25542640 {
		goto dk
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aA
	dQ = aA
dm:
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(gr)
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(bH)
	goto J
df:
	gq = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dQ = gq
	goto dm
dg:
	base.MemoryCopy(m, aA, bN, Z)
	goto dh
di:
	base.MemoryFill(m, aA+Z, int32(0), dP)
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto dl
bC:
	aB = gs
	goto bD
bE:
	bR = E + 6
	goto bF
bG:
	dS = P + 1
	if dS == aB {
		goto n
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(bR+dS<<1))))
	if gu&64512 != 56320 {
		goto n
	}
	aC = bP
	goto A
bH:
	dV = dU
	goto bI
bJ:
	dW = gw
	goto bK
bL:
	dX = aD + 6
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65795
	goto o
bO:
	dZ = bX
	goto bP
bQ:
	d0 = i + 6
	goto bR
bS:
	b0 = gC
	goto bT
bU:
	b1 = i + 6
	goto bV
bW:
	d2 = p + 1
	if d2 == b0 {
		F = q
		goto p
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(b1+d2<<1))))
	if d3&64512 != 56320 {
		F = q
		goto p
	}
	d5 = q<<10 + d3 - 56613888
	goto bX
bY:
	d6 = 1
	goto bZ
b0:
	d9 = aF
	goto b1
b3:
	ec = ea
	goto b4
b5:
	ed = b5 + 6
	goto b6
b7:
	eg = ef
	goto b8
b9:
	ei = gM
	goto ca
cb:
	ej = aI + 6
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto B
ce:
	aK = gS
	goto cf
q:
	aL = 1
	goto C
cg:
	cc = aJ + 6
	goto ch
ci:
	em = Q + 1
	if em == aK {
		goto q
	}
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(cc+em<<1))))
	if gU&64512 != 56320 {
		goto q
	}
	aL = 2
	goto C
dn:
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = R
	goto ct
M:
	goto dn
ck:
	aN = g1
	goto cl
cm:
	cf = aM + 6
	goto cn
co:
	er = R + 1
	if aN == er {
		y = r
		goto r
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(cf+er<<1))))
	if es&64512 != 56320 {
		y = r
		goto r
	}
	y = r<<10 + es - 56613888
	goto r
cq:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	hc = 1
	*(*uint8)(unsafe.Add(a, uint32(hb)+133)) = uint8(hc)
	goto d
cr:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ha = 1
	*(*uint8)(unsafe.Add(a, uint32(g9)+132)) = uint8(ha)
	goto d
cs:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(g7)+130)) = uint8(g8)
	goto d
cp:
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g3)+128)) = uint8(g4)
	goto d
cu:
	ev = hf
	goto cv
cw:
	ew = aO + 6
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65798
	goto a
cz:
	aQ = hl
	goto cA
s:
	aR = 1
	goto D
cB:
	ci = aP + 6
	goto cC
cD:
	ez = S + 1
	if ez == aQ {
		goto s
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(ci+ez<<1))))
	if hn&64512 != 56320 {
		goto s
	}
	aR = 2
	goto D
}
