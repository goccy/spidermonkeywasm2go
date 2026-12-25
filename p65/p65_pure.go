//go:build !arm64 && !amd64

package p65

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p64"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, fY, d, bi, bG, bH, bj, bI, bJ, bK, as, bL, bM, ak, bN, at int32
	var au, bk, bO, av, fZ, aw, ax, bP, f0, F, bQ, f1, bR, bS, bl, bT int32
	var bm, f2, f3, f4, f5, f6, bn, bo, bU, bV, f7, f8, c, i, bp, g int32
	var bq, f9, ga, al, bW, bX, bY, bZ, b0, b1, b2, br, b3, b4, G, b5 int32
	var b6, b7, j, am, bs, bt, b8, b9, ca, H, cb, ay, k, l, cc, cd int32
	var ce, cf, cg, ch, ci, cj, V, az, bu, ck, aA, aB, bv, bw, cl, cm int32
	var cn, co, cp, n, cq, I, J, cr, cs, ct, bx, aC, o, p, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, by, aD, W, cD, h, cE, cF, an, cG int32
	var cH, cI, cJ, cK, ao, cL, cM, ap, cN, cO, cP, cQ, cR, aq, cS, aE int32
	var cT, aF, cU, cV, cW, e, aG, cX, aH, cY, aI, cZ, aJ, c0, aK, c1 int32
	var aL, c2, aM, c3, aN, c4, K, c5, c6, ar, c7, c8, c9, da, aO, aP int32
	var db, dc, dd, X, bz, de, df, dg, aQ, dh, bA, di, aR, dj, dk, aS int32
	var aT, aU, dl, aV, dm, aW, bB, bC, dn, bD, aX int32
	var gb, gc, gd, ge, do, gf, gg, dp, gh, gi, dq, gj, gk, dr, gl, gm float32
	var ds, gn, gp, dt, gq, gr, q, gs, aY, r, du, dv, dw, dx, dy, dz float32
	var dA, dB, gt, gu, dC, gv, gw, dD, gx, gy, dE, gz, gA, dF, gB, gC float32
	var dG, gD, gE, dH, gF, gG, dI, gH, gI, dJ, dK, dL, dM, dN, f, gJ float32
	var gK, dO, gL, gM, dP, gN, gO, dQ, gP, gQ, dR, gR, gS, dS, gT, gU float32
	var dT, gV, gW, s, dU, dV, dW, dX, dY, dZ, d0, d1, gX, gY, d2, gZ float32
	var g0, d3, g1, g2, d4, g3, g4, d5, g5, g6, d6, g7, g8, d7, g9, ha float32
	var d8, hb, hc, d9, ea, eb, ec, ed, hd, he, L, hf, hg, ee, aZ, hh float32
	var N, hi, hj, ef, a0, eg, hk, O, hl, hm, eh, a1, hn, P, ho, hp float32
	var ei, a2, hq, Q, hr, hs, ej, a3, ek, ht, R, hu, hv, el, a4, em float32
	var t, en, hw, eo, ep, Y, eq, er, u, es, hx, et, eu, Z, ev, ew float32
	var v, ex, hy, ey, ez, aa, eA, eB, w, eC, hz, eD, eE, ab, eF, eG float32
	var x, eH, hA, eI, eJ, ac, eK, eL, y, eM, hB, eN, eO, ad, eP, eQ float32
	var z, eR, hC, eS, eT, ae, eU, eV, A, eW, hD, eX, eY, af, eZ, e0 float32
	var B, e1, hE, e2, e3, ag, e4, hF, S, hG, hH, e5, a5, hI, T, hJ float32
	var hK, e6, a6, e7, hL, U, hM, hN, e8, a7, hO, hP, hQ, hR, hS, hT float32
	var hU, hV, hW, hX, hY, hZ, e9, C, fa, h0, fb, fc, ah, fd, h1, fe float32
	var D, ff, h2, fg, fh, ai, fi, h3, fj, E, fk, h4, fl, fm, aj, fn float32
	var h5 float32
	var bE, bF, fo, h6, fp, h7, fq, h8, fr, h9, fs, ia, ft, ib, fu, ic int64
	var fv, id, fw, ie int64
	var ig, ih, fx, fy, fz, a8, ii, ij, ik, il, fA, fB, fC, a9, im, in float64
	var io, ip, fD, fE, fF, ba, iq, ir, is, it, fG, fH, fI, bb, iu, iv float64
	var iw, ix, fJ, fK, fL, bc, iy, iz, iA, iB, fM, fN, fO, bd, iC, iD float64
	var iE, iF, fP, fQ, fR, be, iG, iH, iI, iJ, fS, fT, fU, bf, iK, iL float64
	var iM, iN, fV, fW, fX, bg, iO, iP float64
	bh = 0
	fY = m.G0
	d = fY - 16
	m.G0 = d
	bi = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	if bi == bh {
		goto W
	}
	bG = 3
	bH = 2
	bj = bi << (uint(bH) % 32)
	bI = int32(uint32(bj-4) >> (uint(bH) % 32))
	if uint32(bI) <= uint32(bG) {
		goto X
	}
	bJ = bI
Y:
	bK = bJ + 1
	as = bK << 2
	if 2147483645 <= uint32(as) {
		goto Z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l8)))
	gb = *(*float32)(unsafe.Add(a, uint32(bL)))
	if as == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bM = Fn1061(m, as)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto ab
	}
	ak = bM
	bN = bK
ac:
	*(*float32)(unsafe.Add(a, uint32(ak))) = gb
	at = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN
	if bi == at {
		c = ak
		i = at
		bp = bh
		goto x
	}
	au = 4
	bk = -8
	bO = ak
	av = at
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*float32)(unsafe.Add(a, uint32(au+bL)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fZ == av {
		goto ae
	}
	bn = bO
af:
	*(*float32)(unsafe.Add(a, uint32(au+bn))) = gc
	bo = av + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	bU = 4
	bV = au + bU
	if bj != bV {
		au = bV
		bk = bk - bU
		bO = bn
		av = bo
		goto ad
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = f8
	i = bo
	bp = base.B2i32(f7 == 0)
x:
	bE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bF = int64(uint64(bE) >> 32)
	g = base.I32_wrap_i64(bF)
	bq = g * base.I32_wrap_i64(bE)
	if bq == 0 {
		goto ag
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bW = 536870904
	bX = al & bW
	bY = 3
	bZ = int32(uint32(bX) >> (uint(bY) % 32))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = b0 & bW
	b2 = int32(uint32(b1) >> (uint(bY) % 32))
	if uint32(bZ) < uint32(b2) {
		goto ah
	}
	br = b2
ai:
	b3 = 2
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = b4 + b1<<(uint(b3)%32)
	b5 = 7
	b6 = al & b5
	b7 = b0 & b5
	if uint32(b6) < uint32(b7) {
		goto aj
	}
	j = b7
ak:
	am = 0
	bs = l4
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = am + 1
	if uint32(i) <= uint32(am) {
		goto y
	}
	b8 = bt * al
	b9 = am * al
	if base.B2i32(uint32(b8) < uint32(b9))|base.B2i32(uint32(l5) < uint32(b8)) != 0 {
		goto y
	}
	if j == 0 {
		q = math.Float32frombits(uint32(0x80000000))
		goto a
	}
	gd = *(*float32)(unsafe.Add(a, uint32(G)))
	ca = 2
	H = l4 + b9<<(uint(ca)%32) + bX<<(uint(ca)%32)
	ge = *(*float32)(unsafe.Add(a, uint32(H)))
	do = base.F32_mul(gd, ge)
	if j == 1 {
		q = do
		goto a
	}
	gf = *(*float32)(unsafe.Add(a, uint32(G)+4))
	gg = *(*float32)(unsafe.Add(a, uint32(H)+4))
	dp = base.F32_add(do, base.F32_mul(gf, gg))
	if j == 2 {
		q = dp
		goto a
	}
	gh = *(*float32)(unsafe.Add(a, uint32(G)+8))
	gi = *(*float32)(unsafe.Add(a, uint32(H)+8))
	dq = base.F32_add(dp, base.F32_mul(gh, gi))
	if j == 3 {
		q = dq
		goto a
	}
	gj = *(*float32)(unsafe.Add(a, uint32(G)+12))
	gk = *(*float32)(unsafe.Add(a, uint32(H)+12))
	dr = base.F32_add(dq, base.F32_mul(gj, gk))
	if j == 4 {
		q = dr
		goto a
	}
	gl = *(*float32)(unsafe.Add(a, uint32(G)+16))
	gm = *(*float32)(unsafe.Add(a, uint32(H)+16))
	ds = base.F32_add(dr, base.F32_mul(gl, gm))
	if j == 5 {
		q = ds
		goto a
	}
	gn = *(*float32)(unsafe.Add(a, uint32(G)+20))
	gp = *(*float32)(unsafe.Add(a, uint32(H)+20))
	dt = base.F32_add(ds, base.F32_mul(gn, gp))
	if j == 6 {
		q = dt
		goto a
	}
	gq = *(*float32)(unsafe.Add(a, uint32(G)+24))
	gr = *(*float32)(unsafe.Add(a, uint32(H)+24))
	q = base.F32_add(dt, base.F32_mul(gq, gr))
a:
	cb = c + am<<2
	gs = *(*float32)(unsafe.Add(a, uint32(cb)))
	if br == 0 {
		goto am
	}
	r = float32(0)
	ay = 0
	du = r
	dv = r
	dw = r
	dx = r
	dy = r
	dz = r
	dA = r
	dB = r
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ay + b4
	gt = *(*float32)(unsafe.Add(a, uint32(k)))
	l = ay + bs
	gu = *(*float32)(unsafe.Add(a, uint32(l)))
	dC = base.F32_add(du, base.F32_mul(gt, gu))
	cc = 28
	gv = *(*float32)(unsafe.Add(a, uint32(k+cc)))
	gw = *(*float32)(unsafe.Add(a, uint32(l+cc)))
	dD = base.F32_add(dB, base.F32_mul(gv, gw))
	cd = 24
	gx = *(*float32)(unsafe.Add(a, uint32(k+cd)))
	gy = *(*float32)(unsafe.Add(a, uint32(l+cd)))
	dE = base.F32_add(dA, base.F32_mul(gx, gy))
	ce = 20
	gz = *(*float32)(unsafe.Add(a, uint32(k+ce)))
	gA = *(*float32)(unsafe.Add(a, uint32(l+ce)))
	dF = base.F32_add(dz, base.F32_mul(gz, gA))
	cf = 16
	gB = *(*float32)(unsafe.Add(a, uint32(k+cf)))
	gC = *(*float32)(unsafe.Add(a, uint32(l+cf)))
	dG = base.F32_add(dy, base.F32_mul(gB, gC))
	cg = 12
	gD = *(*float32)(unsafe.Add(a, uint32(k+cg)))
	gE = *(*float32)(unsafe.Add(a, uint32(l+cg)))
	dH = base.F32_add(dx, base.F32_mul(gD, gE))
	ch = 8
	gF = *(*float32)(unsafe.Add(a, uint32(k+ch)))
	gG = *(*float32)(unsafe.Add(a, uint32(l+ch)))
	dI = base.F32_add(dw, base.F32_mul(gF, gG))
	ci = 4
	gH = *(*float32)(unsafe.Add(a, uint32(k+ci)))
	gI = *(*float32)(unsafe.Add(a, uint32(l+ci)))
	dJ = base.F32_add(dv, base.F32_mul(gH, gI))
	cj = ay + 32
	if br<<5 != cj {
		ay = cj
		du = dC
		dv = dJ
		dw = dI
		dx = dH
		dy = dG
		dz = dF
		dA = dE
		dB = dD
		goto an
	}
	dK = base.F32_add(dC, dG)
	dL = base.F32_add(dJ, dF)
	dM = base.F32_add(dI, dE)
	dN = base.F32_add(dH, dD)
ao:
	*(*float32)(unsafe.Add(a, uint32(cb))) = base.F32_add(gs, base.F32_add(dN, base.F32_add(dM, base.F32_add(dL, base.F32_add(q, dK)))))
y:
	if bt != bq {
		am = bt
		bs = bs + al<<(uint(b3)%32)
		goto al
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = 0
	aA = l6
	aB = c
	bv = ck
	bw = ck
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(bv) {
		goto z
	}
	cl = V + bw
	if base.B2i32(uint32(cl) < uint32(V))|base.B2i32(uint32(l7) < uint32(cl)) != 0 {
		goto z
	}
	f = float32(0)
	cm = V & 536870904
	cn = 7
	co = V & cn
	cp = az & cn
	if uint32(co) < uint32(cp) {
		goto aq
	}
	n = cp
ar:
	if n == 0 {
		s = math.Float32frombits(uint32(0x80000000))
		goto b
	}
	cq = 2
	I = aA + cm<<(uint(cq)%32)
	gJ = *(*float32)(unsafe.Add(a, uint32(I)))
	J = bu + az&536870904<<(uint(cq)%32)
	gK = *(*float32)(unsafe.Add(a, uint32(J)))
	dO = base.F32_mul(gJ, gK)
	if n == 1 {
		s = dO
		goto b
	}
	gL = *(*float32)(unsafe.Add(a, uint32(I)+4))
	gM = *(*float32)(unsafe.Add(a, uint32(J)+4))
	dP = base.F32_add(dO, base.F32_mul(gL, gM))
	if n == 2 {
		s = dP
		goto b
	}
	gN = *(*float32)(unsafe.Add(a, uint32(I)+8))
	gO = *(*float32)(unsafe.Add(a, uint32(J)+8))
	dQ = base.F32_add(dP, base.F32_mul(gN, gO))
	if n == 3 {
		s = dQ
		goto b
	}
	gP = *(*float32)(unsafe.Add(a, uint32(I)+12))
	gQ = *(*float32)(unsafe.Add(a, uint32(J)+12))
	dR = base.F32_add(dQ, base.F32_mul(gP, gQ))
	if n == 4 {
		s = dR
		goto b
	}
	gR = *(*float32)(unsafe.Add(a, uint32(I)+16))
	gS = *(*float32)(unsafe.Add(a, uint32(J)+16))
	dS = base.F32_add(dR, base.F32_mul(gR, gS))
	if n == 5 {
		s = dS
		goto b
	}
	gT = *(*float32)(unsafe.Add(a, uint32(I)+20))
	gU = *(*float32)(unsafe.Add(a, uint32(J)+20))
	dT = base.F32_add(dS, base.F32_mul(gT, gU))
	if n == 6 {
		s = dT
		goto b
	}
	gV = *(*float32)(unsafe.Add(a, uint32(I)+24))
	gW = *(*float32)(unsafe.Add(a, uint32(J)+24))
	s = base.F32_add(dT, base.F32_mul(gV, gW))
b:
	cr = 3
	cs = int32(uint32(cm) >> (uint(cr) % 32))
	ct = int32(uint32(az) >> (uint(cr) % 32))
	if uint32(cs) < uint32(ct) {
		goto as
	}
	bx = ct
at:
	if bx != 0 {
		goto au
	}
	ea = f
	eb = f
	ec = f
	ed = float32(0)
av:
	hd = *(*float32)(unsafe.Add(a, uint32(aB)))
	*(*float32)(unsafe.Add(a, uint32(aB))) = base.F32_add(base.F32_add(ea, base.F32_add(eb, base.F32_add(ec, base.F32_add(s, ed)))), hd)
z:
	cC = bv + 1
	if cC != bq {
		aA = V<<2 + aA
		aB = aB + 4
		bv = cC
		bw = V + bw
		goto ap
	}
	by = bu
	aD = az
aw:
	if uint32(g) <= uint32(i) {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22788556)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn193(m, 4, as)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	c = 4
	i = bh
	bp = 1
	goto x
X:
	bJ = bG
	goto Y
aa:
	ak = 4
	bN = 0
	goto ac
ae:
	aw = 4
	ax = d + aw
	bP = 1
	f0 = m.G0
	F = f0 - 16
	m.G0 = F
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	f1 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bR = av + (int32(uint32(bk+bj)>>2) + bP)
	bS = bQ << (uint(bP) % 32)
	if uint32(bS) < uint32(bR) {
		goto ay
	}
	bl = bS
az:
	bT = 4
	if uint32(bT) < uint32(bl) {
		goto aA
	}
	bm = bT
aB:
	m.StepsLeft = b - 1
	Fn477(m, F+aw, bQ, f1, bm, aw, aw)
	a = m.M
	b = m.StepsLeft
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if f2 == 1 {
		goto aC
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = f5
	m.G0 = F + 16
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = f6
	goto af
ay:
	bl = bR
	goto az
aA:
	bm = bl
	goto aB
aC:
	f3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn191(m, f3, f4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = ga
	aD = f9
	goto aw
ah:
	br = bZ
	goto ai
aj:
	j = b6
	goto ak
am:
	aY = float32(0)
	dK = aY
	dL = aY
	dM = aY
	dN = aY
	goto ao
aq:
	n = co
	goto ar
as:
	bx = cs
	goto at
au:
	aC = 0
	dU = f
	dV = f
	dW = f
	dX = f
	dY = f
	dZ = f
	d0 = f
	d1 = f
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = bu + aC
	gX = *(*float32)(unsafe.Add(a, uint32(o)))
	p = aA + aC
	gY = *(*float32)(unsafe.Add(a, uint32(p)))
	d2 = base.F32_add(dU, base.F32_mul(gX, gY))
	cu = 28
	gZ = *(*float32)(unsafe.Add(a, uint32(o+cu)))
	g0 = *(*float32)(unsafe.Add(a, uint32(p+cu)))
	d3 = base.F32_add(dY, base.F32_mul(gZ, g0))
	cv = 24
	g1 = *(*float32)(unsafe.Add(a, uint32(o+cv)))
	g2 = *(*float32)(unsafe.Add(a, uint32(p+cv)))
	d4 = base.F32_add(dZ, base.F32_mul(g1, g2))
	cw = 20
	g3 = *(*float32)(unsafe.Add(a, uint32(o+cw)))
	g4 = *(*float32)(unsafe.Add(a, uint32(p+cw)))
	d5 = base.F32_add(d0, base.F32_mul(g3, g4))
	cx = 16
	g5 = *(*float32)(unsafe.Add(a, uint32(o+cx)))
	g6 = *(*float32)(unsafe.Add(a, uint32(p+cx)))
	d6 = base.F32_add(d1, base.F32_mul(g5, g6))
	cy = 12
	g7 = *(*float32)(unsafe.Add(a, uint32(o+cy)))
	g8 = *(*float32)(unsafe.Add(a, uint32(p+cy)))
	d7 = base.F32_add(dV, base.F32_mul(g7, g8))
	cz = 8
	g9 = *(*float32)(unsafe.Add(a, uint32(o+cz)))
	ha = *(*float32)(unsafe.Add(a, uint32(p+cz)))
	d8 = base.F32_add(dW, base.F32_mul(g9, ha))
	cA = 4
	hb = *(*float32)(unsafe.Add(a, uint32(o+cA)))
	hc = *(*float32)(unsafe.Add(a, uint32(p+cA)))
	d9 = base.F32_add(dX, base.F32_mul(hb, hc))
	cB = aC + 32
	if bx<<5 != cB {
		aC = cB
		dU = d2
		dV = d7
		dW = d8
		dX = d9
		dY = d3
		dZ = d4
		d0 = d5
		d1 = d6
		goto aD
	}
	ea = base.F32_add(d3, d7)
	eb = base.F32_add(d4, d8)
	ec = base.F32_add(d5, d9)
	ed = base.F32_add(d6, d2)
	goto av
aE:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22788604)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22788588)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 22788572)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if bF == 0 {
		aO = c
		aP = c
		goto B
	}
	W = g << 2
	cD = 4
	h = W - cD
	if h&cD == 0 {
		goto aG
	}
	cF = c
aH:
	an = cF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*float32)(unsafe.Add(a, uint32(an)))
	N = base.F32_neg(hh)
	cG = int32(uint32(base.I32_reinterpret_f32(N))>>20) & 2047
	if uint32(cG) < 1067 {
		goto C
	}
	if base.F32_eq(N, math.Float32frombits(uint32(0xff800000))) != 0 {
		ef = float32(0)
		goto D
	}
	if 2040 <= uint32(cG) {
		goto aJ
	}
	if base.F32_gt(N, float32(88.72283)) != 0 {
		goto aK
	}
	if base.F32_lt(N, float32(-103.97208)) == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	hj = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	a0 = hj
o:
	eg = float32(1)
	*(*float32)(unsafe.Add(a, uint32(an))) = base.F32_div(float32(1), base.F32_add(a0, eg))
	cH = an + 4
	hk = *(*float32)(unsafe.Add(a, uint32(cH)))
	O = base.F32_neg(hk)
	cI = int32(uint32(base.I32_reinterpret_f32(O))>>20) & 2047
	if uint32(cI) < 1067 {
		goto E
	}
	if base.F32_eq(O, math.Float32frombits(uint32(0xff800000))) != 0 {
		eh = float32(0)
		goto F
	}
	if 2040 <= uint32(cI) {
		goto aL
	}
	if base.F32_gt(O, float32(88.72283)) != 0 {
		goto aM
	}
	if base.F32_lt(O, float32(-103.97208)) == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	hm = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	a1 = hm
p:
	*(*float32)(unsafe.Add(a, uint32(cH))) = base.F32_div(eg, base.F32_add(a1, float32(1)))
	cJ = an + 8
	if cJ != W+c {
		an = cJ
		goto aI
	}
aN:
	if bE < 0 {
		goto A
	}
	cK = g << 1
	if uint32(i) < uint32(cK) {
		goto A
	}
	ao = c + g<<2
	if h&4 == 0 {
		goto aO
	}
	cM = ao
aP:
	ap = cM
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*float32)(unsafe.Add(a, uint32(ap)))
	Q = base.F32_neg(hq)
	cN = int32(uint32(base.I32_reinterpret_f32(Q))>>20) & 2047
	if uint32(cN) < 1067 {
		goto G
	}
	if base.F32_eq(Q, math.Float32frombits(uint32(0xff800000))) != 0 {
		ej = float32(0)
		goto H
	}
	if 2040 <= uint32(cN) {
		goto aR
	}
	if base.F32_gt(Q, float32(88.72283)) != 0 {
		goto aS
	}
	if base.F32_lt(Q, float32(-103.97208)) == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	hs = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	a3 = hs
q:
	ek = float32(1)
	*(*float32)(unsafe.Add(a, uint32(ap))) = base.F32_div(float32(1), base.F32_add(a3, ek))
	cO = ap + 4
	ht = *(*float32)(unsafe.Add(a, uint32(cO)))
	R = base.F32_neg(ht)
	cP = int32(uint32(base.I32_reinterpret_f32(R))>>20) & 2047
	if uint32(cP) < 1067 {
		goto I
	}
	if base.F32_eq(R, math.Float32frombits(uint32(0xff800000))) != 0 {
		el = float32(0)
		goto J
	}
	if 2040 <= uint32(cP) {
		goto aT
	}
	if base.F32_gt(R, float32(88.72283)) != 0 {
		goto aU
	}
	if base.F32_lt(R, float32(-103.97208)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	hv = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	a4 = hv
r:
	*(*float32)(unsafe.Add(a, uint32(cO))) = base.F32_div(ek, base.F32_add(a4, float32(1)))
	cQ = ap + 8
	if cQ != ao+W {
		ap = cQ
		goto aQ
	}
aV:
	cR = g * 3
	if uint32(i) < uint32(cR) {
		goto aF
	}
	aq = c + cK<<2
	cS = 28
	if h&cS != cS {
		goto aW
	}
	cW = aq
aX:
	e = cW
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*float32)(unsafe.Add(a, uint32(e)))
	u = base.F32_abs(er)
	aG = base.I32_reinterpret_f32(u)
	if 1057791829 <= uint32(aG) {
		goto aZ
	}
	if 1048757625 <= uint32(aG) {
		goto a0
	}
	if uint32(aG) < 8388608 {
		Z = u
		goto c
	}
	m.StepsLeft = b - 1
	eu = Fn958(m, base.F32_mul(u, float32(-2)))
	a = m.M
	b = m.StepsLeft
	Z = base.F32_div(base.F32_neg(eu), base.F32_add(eu, float32(2)))
c:
	if base.I32_reinterpret_f32(er) < 0 {
		goto a1
	}
	ev = Z
a2:
	*(*float32)(unsafe.Add(a, uint32(e))) = ev
	cX = e + 4
	ew = *(*float32)(unsafe.Add(a, uint32(cX)))
	v = base.F32_abs(ew)
	aH = base.I32_reinterpret_f32(v)
	if 1057791829 <= uint32(aH) {
		goto a3
	}
	if 1048757625 <= uint32(aH) {
		goto a4
	}
	if uint32(aH) < 8388608 {
		aa = v
		goto d
	}
	m.StepsLeft = b - 1
	ez = Fn958(m, base.F32_mul(v, float32(-2)))
	a = m.M
	b = m.StepsLeft
	aa = base.F32_div(base.F32_neg(ez), base.F32_add(ez, float32(2)))
d:
	if base.I32_reinterpret_f32(ew) < 0 {
		goto a5
	}
	eA = aa
a6:
	*(*float32)(unsafe.Add(a, uint32(cX))) = eA
	cY = e + 8
	eB = *(*float32)(unsafe.Add(a, uint32(cY)))
	w = base.F32_abs(eB)
	aI = base.I32_reinterpret_f32(w)
	if 1057791829 <= uint32(aI) {
		goto a7
	}
	if 1048757625 <= uint32(aI) {
		goto a8
	}
	if uint32(aI) < 8388608 {
		ab = w
		goto e
	}
	m.StepsLeft = b - 1
	eE = Fn958(m, base.F32_mul(w, float32(-2)))
	a = m.M
	b = m.StepsLeft
	ab = base.F32_div(base.F32_neg(eE), base.F32_add(eE, float32(2)))
e:
	if base.I32_reinterpret_f32(eB) < 0 {
		goto a9
	}
	eF = ab
ba:
	*(*float32)(unsafe.Add(a, uint32(cY))) = eF
	cZ = e + 12
	eG = *(*float32)(unsafe.Add(a, uint32(cZ)))
	x = base.F32_abs(eG)
	aJ = base.I32_reinterpret_f32(x)
	if 1057791829 <= uint32(aJ) {
		goto bb
	}
	if 1048757625 <= uint32(aJ) {
		goto bc
	}
	if uint32(aJ) < 8388608 {
		ac = x
		goto f
	}
	m.StepsLeft = b - 1
	eJ = Fn958(m, base.F32_mul(x, float32(-2)))
	a = m.M
	b = m.StepsLeft
	ac = base.F32_div(base.F32_neg(eJ), base.F32_add(eJ, float32(2)))
f:
	if base.I32_reinterpret_f32(eG) < 0 {
		goto bd
	}
	eK = ac
be:
	*(*float32)(unsafe.Add(a, uint32(cZ))) = eK
	c0 = e + 16
	eL = *(*float32)(unsafe.Add(a, uint32(c0)))
	y = base.F32_abs(eL)
	aK = base.I32_reinterpret_f32(y)
	if 1057791829 <= uint32(aK) {
		goto bf
	}
	if 1048757625 <= uint32(aK) {
		goto bg
	}
	if uint32(aK) < 8388608 {
		ad = y
		goto g
	}
	m.StepsLeft = b - 1
	eO = Fn958(m, base.F32_mul(y, float32(-2)))
	a = m.M
	b = m.StepsLeft
	ad = base.F32_div(base.F32_neg(eO), base.F32_add(eO, float32(2)))
g:
	if base.I32_reinterpret_f32(eL) < 0 {
		goto bh
	}
	eP = ad
bi:
	*(*float32)(unsafe.Add(a, uint32(c0))) = eP
	c1 = e + 20
	eQ = *(*float32)(unsafe.Add(a, uint32(c1)))
	z = base.F32_abs(eQ)
	aL = base.I32_reinterpret_f32(z)
	if 1057791829 <= uint32(aL) {
		goto bj
	}
	if 1048757625 <= uint32(aL) {
		goto bk
	}
	if uint32(aL) < 8388608 {
		ae = z
		goto h
	}
	m.StepsLeft = b - 1
	eT = Fn958(m, base.F32_mul(z, float32(-2)))
	a = m.M
	b = m.StepsLeft
	ae = base.F32_div(base.F32_neg(eT), base.F32_add(eT, float32(2)))
h:
	if base.I32_reinterpret_f32(eQ) < 0 {
		goto bl
	}
	eU = ae
bm:
	*(*float32)(unsafe.Add(a, uint32(c1))) = eU
	c2 = e + 24
	eV = *(*float32)(unsafe.Add(a, uint32(c2)))
	A = base.F32_abs(eV)
	aM = base.I32_reinterpret_f32(A)
	if 1057791829 <= uint32(aM) {
		goto bn
	}
	if 1048757625 <= uint32(aM) {
		goto bo
	}
	if uint32(aM) < 8388608 {
		af = A
		goto i
	}
	m.StepsLeft = b - 1
	eY = Fn958(m, base.F32_mul(A, float32(-2)))
	a = m.M
	b = m.StepsLeft
	af = base.F32_div(base.F32_neg(eY), base.F32_add(eY, float32(2)))
i:
	if base.I32_reinterpret_f32(eV) < 0 {
		goto bp
	}
	eZ = af
bq:
	*(*float32)(unsafe.Add(a, uint32(c2))) = eZ
	c3 = e + 28
	e0 = *(*float32)(unsafe.Add(a, uint32(c3)))
	B = base.F32_abs(e0)
	aN = base.I32_reinterpret_f32(B)
	if 1057791829 <= uint32(aN) {
		goto br
	}
	if 1048757625 <= uint32(aN) {
		goto bs
	}
	if uint32(aN) < 8388608 {
		ag = B
		goto j
	}
	m.StepsLeft = b - 1
	e3 = Fn958(m, base.F32_mul(B, float32(-2)))
	a = m.M
	b = m.StepsLeft
	ag = base.F32_div(base.F32_neg(e3), base.F32_add(e3, float32(2)))
j:
	if base.I32_reinterpret_f32(e0) < 0 {
		goto bt
	}
	e4 = ag
bu:
	*(*float32)(unsafe.Add(a, uint32(c3))) = e4
	c4 = e + 32
	if c4 != W+aq {
		e = c4
		goto aY
	}
bv:
	if uint32(i) < uint32(W) {
		goto aE
	}
	K = c + cR<<2
	if h&4 == 0 {
		goto bw
	}
	c6 = K
bx:
	ar = c6
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*float32)(unsafe.Add(a, uint32(ar)))
	T = base.F32_neg(hI)
	c7 = int32(uint32(base.I32_reinterpret_f32(T))>>20) & 2047
	if uint32(c7) < 1067 {
		goto K
	}
	if base.F32_eq(T, math.Float32frombits(uint32(0xff800000))) != 0 {
		e6 = float32(0)
		goto L
	}
	if 2040 <= uint32(c7) {
		goto bz
	}
	if base.F32_gt(T, float32(88.72283)) != 0 {
		goto bA
	}
	if base.F32_lt(T, float32(-103.97208)) == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	hK = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	a6 = hK
s:
	e7 = float32(1)
	*(*float32)(unsafe.Add(a, uint32(ar))) = base.F32_div(float32(1), base.F32_add(a6, e7))
	c8 = ar + 4
	hL = *(*float32)(unsafe.Add(a, uint32(c8)))
	U = base.F32_neg(hL)
	c9 = int32(uint32(base.I32_reinterpret_f32(U))>>20) & 2047
	if uint32(c9) < 1067 {
		goto M
	}
	if base.F32_eq(U, math.Float32frombits(uint32(0xff800000))) != 0 {
		e8 = float32(0)
		goto N
	}
	if 2040 <= uint32(c9) {
		goto bB
	}
	if base.F32_gt(U, float32(88.72283)) != 0 {
		goto bC
	}
	if base.F32_lt(U, float32(-103.97208)) == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	hN = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	a7 = hN
t:
	*(*float32)(unsafe.Add(a, uint32(c8))) = base.F32_div(e7, base.F32_add(a7, float32(1)))
	da = ar + 8
	if da != K+W {
		ar = da
		goto by
	}
	aO = K
	aP = aq
B:
	if base.B2i32(l3 == 0)|base.B2i32(l3 != g) != 0 {
		goto O
	}
	db = c + l3<<2
	dc = 0
	if l3 != 1 {
		goto bD
	}
	di = dc
bE:
	aR = di << 2
	dj = l2 + aR
	hW = *(*float32)(unsafe.Add(a, uint32(aR+c)))
	hX = *(*float32)(unsafe.Add(a, uint32(aR+aP)))
	hY = *(*float32)(unsafe.Add(a, uint32(dj)))
	hZ = *(*float32)(unsafe.Add(a, uint32(aR+db)))
	*(*float32)(unsafe.Add(a, uint32(dj))) = base.F32_add(base.F32_mul(hW, hX), base.F32_mul(hY, hZ))
O:
	if base.B2i32(aD == 0)|base.B2i32(aD != g)|base.B2i32(l3 != aD) != 0 {
		goto P
	}
	dk = 0
	if bF != 1 {
		goto bF
	}
	dn = dk
bG:
	bD = dn << 2
	fj = *(*float32)(unsafe.Add(a, uint32(l2+bD)))
	E = base.F32_abs(fj)
	aX = base.I32_reinterpret_f32(E)
	if 1057791829 <= uint32(aX) {
		goto bH
	}
	if 1048757625 <= uint32(aX) {
		goto bI
	}
	if uint32(aX) < 8388608 {
		aj = E
		goto k
	}
	m.StepsLeft = b - 1
	fm = Fn958(m, base.F32_mul(E, float32(-2)))
	a = m.M
	b = m.StepsLeft
	aj = base.F32_div(base.F32_neg(fm), base.F32_add(fm, float32(2)))
k:
	if base.I32_reinterpret_f32(fj) < 0 {
		goto bJ
	}
	fn = aj
bK:
	h5 = *(*float32)(unsafe.Add(a, uint32(aO+bD)))
	*(*float32)(unsafe.Add(a, uint32(by+bD))) = base.F32_mul(fn, h5)
P:
	if bp == 0 {
		goto bL
	}
bM:
	m.G0 = d + 16
	m.StepsLeft = b
	return
aG:
	he = *(*float32)(unsafe.Add(a, uint32(c)))
	L = base.F32_neg(he)
	cE = int32(uint32(base.I32_reinterpret_f32(L))>>20) & 2047
	if uint32(cE) < 1067 {
		goto Q
	}
	if base.F32_eq(L, math.Float32frombits(uint32(0xff800000))) != 0 {
		ee = float32(0)
		goto R
	}
	if 2040 <= uint32(cE) {
		goto bN
	}
	if base.F32_gt(L, float32(88.72283)) != 0 {
		goto bO
	}
	if base.F32_lt(L, float32(-103.97208)) == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	hg = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	aZ = hg
u:
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_div(float32(1), base.F32_add(aZ, float32(1)))
	if h == 0 {
		goto aN
	}
	cF = c + 4
	goto aH
R:
	aZ = ee
	goto u
Q:
	ig = *(*float64)(unsafe.Add(a, _consts[0]))
	ih = *(*float64)(unsafe.Add(a, _consts[1]))
	fx = base.F64_mul(ih, base.F64_promote_f32(L))
	fy = *(*float64)(unsafe.Add(a, _consts[2]))
	fz = base.F64_add(fx, fy)
	a8 = base.F64_sub(fx, base.F64_sub(fz, fy))
	ii = *(*float64)(unsafe.Add(a, _consts[3]))
	ij = *(*float64)(unsafe.Add(a, _consts[4]))
	fo = base.I64_reinterpret_f64(fz)
	h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fo)&31<<3)+uint32(_consts[5])))
	ee = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(ig, a8), ii), base.F64_mul(a8, a8)), base.F64_add(base.F64_mul(ij, a8), float64(1))), base.F64_reinterpret_i64(fo<<47+h6)))
	goto R
bN:
	aZ = base.F32_add(L, L)
	goto u
bO:
	m.StepsLeft = b - 1
	hf = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	aZ = hf
	goto u
D:
	a0 = ef
	goto o
C:
	ik = *(*float64)(unsafe.Add(a, _consts[0]))
	il = *(*float64)(unsafe.Add(a, _consts[1]))
	fA = base.F64_mul(il, base.F64_promote_f32(N))
	fB = *(*float64)(unsafe.Add(a, _consts[2]))
	fC = base.F64_add(fA, fB)
	a9 = base.F64_sub(fA, base.F64_sub(fC, fB))
	im = *(*float64)(unsafe.Add(a, _consts[3]))
	in = *(*float64)(unsafe.Add(a, _consts[4]))
	fp = base.I64_reinterpret_f64(fC)
	h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fp)&31<<3)+uint32(_consts[5])))
	ef = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(ik, a9), im), base.F64_mul(a9, a9)), base.F64_add(base.F64_mul(in, a9), float64(1))), base.F64_reinterpret_i64(fp<<47+h7)))
	goto D
aJ:
	a0 = base.F32_add(N, N)
	goto o
aK:
	m.StepsLeft = b - 1
	hi = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	a0 = hi
	goto o
F:
	a1 = eh
	goto p
E:
	io = *(*float64)(unsafe.Add(a, _consts[0]))
	ip = *(*float64)(unsafe.Add(a, _consts[1]))
	fD = base.F64_mul(ip, base.F64_promote_f32(O))
	fE = *(*float64)(unsafe.Add(a, _consts[2]))
	fF = base.F64_add(fD, fE)
	ba = base.F64_sub(fD, base.F64_sub(fF, fE))
	iq = *(*float64)(unsafe.Add(a, _consts[3]))
	ir = *(*float64)(unsafe.Add(a, _consts[4]))
	fq = base.I64_reinterpret_f64(fF)
	h8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fq)&31<<3)+uint32(_consts[5])))
	eh = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(io, ba), iq), base.F64_mul(ba, ba)), base.F64_add(base.F64_mul(ir, ba), float64(1))), base.F64_reinterpret_i64(fq<<47+h8)))
	goto F
aL:
	a1 = base.F32_add(O, O)
	goto p
aM:
	m.StepsLeft = b - 1
	hl = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	a1 = hl
	goto p
aO:
	hn = *(*float32)(unsafe.Add(a, uint32(ao)))
	P = base.F32_neg(hn)
	cL = int32(uint32(base.I32_reinterpret_f32(P))>>20) & 2047
	if uint32(cL) < 1067 {
		goto S
	}
	if base.F32_eq(P, math.Float32frombits(uint32(0xff800000))) != 0 {
		ei = float32(0)
		goto T
	}
	if 2040 <= uint32(cL) {
		goto bP
	}
	if base.F32_gt(P, float32(88.72283)) != 0 {
		goto bQ
	}
	if base.F32_lt(P, float32(-103.97208)) == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	hp = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	a2 = hp
v:
	*(*float32)(unsafe.Add(a, uint32(ao))) = base.F32_div(float32(1), base.F32_add(a2, float32(1)))
	if h == 0 {
		goto aV
	}
	cM = ao + 4
	goto aP
T:
	a2 = ei
	goto v
S:
	is = *(*float64)(unsafe.Add(a, _consts[0]))
	it = *(*float64)(unsafe.Add(a, _consts[1]))
	fG = base.F64_mul(it, base.F64_promote_f32(P))
	fH = *(*float64)(unsafe.Add(a, _consts[2]))
	fI = base.F64_add(fG, fH)
	bb = base.F64_sub(fG, base.F64_sub(fI, fH))
	iu = *(*float64)(unsafe.Add(a, _consts[3]))
	iv = *(*float64)(unsafe.Add(a, _consts[4]))
	fr = base.I64_reinterpret_f64(fI)
	h9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fr)&31<<3)+uint32(_consts[5])))
	ei = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(is, bb), iu), base.F64_mul(bb, bb)), base.F64_add(base.F64_mul(iv, bb), float64(1))), base.F64_reinterpret_i64(fr<<47+h9)))
	goto T
bP:
	a2 = base.F32_add(P, P)
	goto v
bQ:
	m.StepsLeft = b - 1
	ho = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	a2 = ho
	goto v
H:
	a3 = ej
	goto q
G:
	iw = *(*float64)(unsafe.Add(a, _consts[0]))
	ix = *(*float64)(unsafe.Add(a, _consts[1]))
	fJ = base.F64_mul(ix, base.F64_promote_f32(Q))
	fK = *(*float64)(unsafe.Add(a, _consts[2]))
	fL = base.F64_add(fJ, fK)
	bc = base.F64_sub(fJ, base.F64_sub(fL, fK))
	iy = *(*float64)(unsafe.Add(a, _consts[3]))
	iz = *(*float64)(unsafe.Add(a, _consts[4]))
	fs = base.I64_reinterpret_f64(fL)
	ia = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fs)&31<<3)+uint32(_consts[5])))
	ej = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(iw, bc), iy), base.F64_mul(bc, bc)), base.F64_add(base.F64_mul(iz, bc), float64(1))), base.F64_reinterpret_i64(fs<<47+ia)))
	goto H
aR:
	a3 = base.F32_add(Q, Q)
	goto q
aS:
	m.StepsLeft = b - 1
	hr = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	a3 = hr
	goto q
J:
	a4 = el
	goto r
I:
	iA = *(*float64)(unsafe.Add(a, _consts[0]))
	iB = *(*float64)(unsafe.Add(a, _consts[1]))
	fM = base.F64_mul(iB, base.F64_promote_f32(R))
	fN = *(*float64)(unsafe.Add(a, _consts[2]))
	fO = base.F64_add(fM, fN)
	bd = base.F64_sub(fM, base.F64_sub(fO, fN))
	iC = *(*float64)(unsafe.Add(a, _consts[3]))
	iD = *(*float64)(unsafe.Add(a, _consts[4]))
	ft = base.I64_reinterpret_f64(fO)
	ib = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(ft)&31<<3)+uint32(_consts[5])))
	el = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(iA, bd), iC), base.F64_mul(bd, bd)), base.F64_add(base.F64_mul(iD, bd), float64(1))), base.F64_reinterpret_i64(ft<<47+ib)))
	goto J
aT:
	a4 = base.F32_add(R, R)
	goto r
aU:
	m.StepsLeft = b - 1
	hu = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	a4 = hu
	goto r
aW:
	aE = aq
	cT = (int32(uint32(h)>>2) + 1) & 7
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*float32)(unsafe.Add(a, uint32(aE)))
	t = base.F32_abs(em)
	aF = base.I32_reinterpret_f32(t)
	if 1057791829 <= uint32(aF) {
		goto bS
	}
	if 1048757625 <= uint32(aF) {
		goto bT
	}
	if uint32(aF) < 8388608 {
		Y = t
		goto l
	}
	m.StepsLeft = b - 1
	ep = Fn958(m, base.F32_mul(t, float32(-2)))
	a = m.M
	b = m.StepsLeft
	Y = base.F32_div(base.F32_neg(ep), base.F32_add(ep, float32(2)))
l:
	if base.I32_reinterpret_f32(em) < 0 {
		goto bU
	}
	eq = Y
bV:
	*(*float32)(unsafe.Add(a, uint32(aE))) = eq
	cU = aE + 4
	cV = cT - 1
	if cV != 0 {
		aE = cU
		cT = cV
		goto bR
	}
	if uint32(h) < 28 {
		goto bv
	}
	cW = cU
	goto aX
bS:
	if !(1092616193 <= uint32(aF)) {
		en = float32(2)
		m.StepsLeft = b - 1
		hw = Fn958(m, base.F32_add(t, t))
		a = m.M
		b = m.StepsLeft
		Y = base.F32_sub(float32(1), base.F32_div(en, base.F32_add(hw, en)))
		goto l
	}
	Y = base.F32_add(base.F32_div(float32(0), t), float32(1))
	goto l
bT:
	m.StepsLeft = b - 1
	eo = Fn958(m, base.F32_add(t, t))
	a = m.M
	b = m.StepsLeft
	Y = base.F32_div(eo, base.F32_add(eo, float32(2)))
	goto l
bU:
	eq = base.F32_neg(Y)
	goto bV
aZ:
	if !(1092616193 <= uint32(aG)) {
		es = float32(2)
		m.StepsLeft = b - 1
		hx = Fn958(m, base.F32_add(u, u))
		a = m.M
		b = m.StepsLeft
		Z = base.F32_sub(float32(1), base.F32_div(es, base.F32_add(hx, es)))
		goto c
	}
	Z = base.F32_add(base.F32_div(float32(0), u), float32(1))
	goto c
a0:
	m.StepsLeft = b - 1
	et = Fn958(m, base.F32_add(u, u))
	a = m.M
	b = m.StepsLeft
	Z = base.F32_div(et, base.F32_add(et, float32(2)))
	goto c
a1:
	ev = base.F32_neg(Z)
	goto a2
a3:
	if !(1092616193 <= uint32(aH)) {
		ex = float32(2)
		m.StepsLeft = b - 1
		hy = Fn958(m, base.F32_add(v, v))
		a = m.M
		b = m.StepsLeft
		aa = base.F32_sub(float32(1), base.F32_div(ex, base.F32_add(hy, ex)))
		goto d
	}
	aa = base.F32_add(base.F32_div(float32(0), v), float32(1))
	goto d
a4:
	m.StepsLeft = b - 1
	ey = Fn958(m, base.F32_add(v, v))
	a = m.M
	b = m.StepsLeft
	aa = base.F32_div(ey, base.F32_add(ey, float32(2)))
	goto d
a5:
	eA = base.F32_neg(aa)
	goto a6
a7:
	if !(1092616193 <= uint32(aI)) {
		eC = float32(2)
		m.StepsLeft = b - 1
		hz = Fn958(m, base.F32_add(w, w))
		a = m.M
		b = m.StepsLeft
		ab = base.F32_sub(float32(1), base.F32_div(eC, base.F32_add(hz, eC)))
		goto e
	}
	ab = base.F32_add(base.F32_div(float32(0), w), float32(1))
	goto e
a8:
	m.StepsLeft = b - 1
	eD = Fn958(m, base.F32_add(w, w))
	a = m.M
	b = m.StepsLeft
	ab = base.F32_div(eD, base.F32_add(eD, float32(2)))
	goto e
a9:
	eF = base.F32_neg(ab)
	goto ba
bb:
	if !(1092616193 <= uint32(aJ)) {
		eH = float32(2)
		m.StepsLeft = b - 1
		hA = Fn958(m, base.F32_add(x, x))
		a = m.M
		b = m.StepsLeft
		ac = base.F32_sub(float32(1), base.F32_div(eH, base.F32_add(hA, eH)))
		goto f
	}
	ac = base.F32_add(base.F32_div(float32(0), x), float32(1))
	goto f
bc:
	m.StepsLeft = b - 1
	eI = Fn958(m, base.F32_add(x, x))
	a = m.M
	b = m.StepsLeft
	ac = base.F32_div(eI, base.F32_add(eI, float32(2)))
	goto f
bd:
	eK = base.F32_neg(ac)
	goto be
bf:
	if !(1092616193 <= uint32(aK)) {
		eM = float32(2)
		m.StepsLeft = b - 1
		hB = Fn958(m, base.F32_add(y, y))
		a = m.M
		b = m.StepsLeft
		ad = base.F32_sub(float32(1), base.F32_div(eM, base.F32_add(hB, eM)))
		goto g
	}
	ad = base.F32_add(base.F32_div(float32(0), y), float32(1))
	goto g
bg:
	m.StepsLeft = b - 1
	eN = Fn958(m, base.F32_add(y, y))
	a = m.M
	b = m.StepsLeft
	ad = base.F32_div(eN, base.F32_add(eN, float32(2)))
	goto g
bh:
	eP = base.F32_neg(ad)
	goto bi
bj:
	if !(1092616193 <= uint32(aL)) {
		eR = float32(2)
		m.StepsLeft = b - 1
		hC = Fn958(m, base.F32_add(z, z))
		a = m.M
		b = m.StepsLeft
		ae = base.F32_sub(float32(1), base.F32_div(eR, base.F32_add(hC, eR)))
		goto h
	}
	ae = base.F32_add(base.F32_div(float32(0), z), float32(1))
	goto h
bk:
	m.StepsLeft = b - 1
	eS = Fn958(m, base.F32_add(z, z))
	a = m.M
	b = m.StepsLeft
	ae = base.F32_div(eS, base.F32_add(eS, float32(2)))
	goto h
bl:
	eU = base.F32_neg(ae)
	goto bm
bn:
	if !(1092616193 <= uint32(aM)) {
		eW = float32(2)
		m.StepsLeft = b - 1
		hD = Fn958(m, base.F32_add(A, A))
		a = m.M
		b = m.StepsLeft
		af = base.F32_sub(float32(1), base.F32_div(eW, base.F32_add(hD, eW)))
		goto i
	}
	af = base.F32_add(base.F32_div(float32(0), A), float32(1))
	goto i
bo:
	m.StepsLeft = b - 1
	eX = Fn958(m, base.F32_add(A, A))
	a = m.M
	b = m.StepsLeft
	af = base.F32_div(eX, base.F32_add(eX, float32(2)))
	goto i
bp:
	eZ = base.F32_neg(af)
	goto bq
br:
	if !(1092616193 <= uint32(aN)) {
		e1 = float32(2)
		m.StepsLeft = b - 1
		hE = Fn958(m, base.F32_add(B, B))
		a = m.M
		b = m.StepsLeft
		ag = base.F32_sub(float32(1), base.F32_div(e1, base.F32_add(hE, e1)))
		goto j
	}
	ag = base.F32_add(base.F32_div(float32(0), B), float32(1))
	goto j
bs:
	m.StepsLeft = b - 1
	e2 = Fn958(m, base.F32_add(B, B))
	a = m.M
	b = m.StepsLeft
	ag = base.F32_div(e2, base.F32_add(e2, float32(2)))
	goto j
bt:
	e4 = base.F32_neg(ag)
	goto bu
bw:
	hF = *(*float32)(unsafe.Add(a, uint32(K)))
	S = base.F32_neg(hF)
	c5 = int32(uint32(base.I32_reinterpret_f32(S))>>20) & 2047
	if uint32(c5) < 1067 {
		goto U
	}
	if base.F32_eq(S, math.Float32frombits(uint32(0xff800000))) != 0 {
		e5 = float32(0)
		goto V
	}
	if 2040 <= uint32(c5) {
		goto bW
	}
	if base.F32_gt(S, float32(88.72283)) != 0 {
		goto bX
	}
	if base.F32_lt(S, float32(-103.97208)) == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	hH = Fn954(m, float32(2.524355e-29))
	a = m.M
	b = m.StepsLeft
	a5 = hH
w:
	*(*float32)(unsafe.Add(a, uint32(K))) = base.F32_div(float32(1), base.F32_add(a5, float32(1)))
	if h == 0 {
		aO = K
		aP = aq
		goto B
	}
	c6 = K + 4
	goto bx
V:
	a5 = e5
	goto w
U:
	iE = *(*float64)(unsafe.Add(a, _consts[0]))
	iF = *(*float64)(unsafe.Add(a, _consts[1]))
	fP = base.F64_mul(iF, base.F64_promote_f32(S))
	fQ = *(*float64)(unsafe.Add(a, _consts[2]))
	fR = base.F64_add(fP, fQ)
	be = base.F64_sub(fP, base.F64_sub(fR, fQ))
	iG = *(*float64)(unsafe.Add(a, _consts[3]))
	iH = *(*float64)(unsafe.Add(a, _consts[4]))
	fu = base.I64_reinterpret_f64(fR)
	ic = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fu)&31<<3)+uint32(_consts[5])))
	e5 = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(iE, be), iG), base.F64_mul(be, be)), base.F64_add(base.F64_mul(iH, be), float64(1))), base.F64_reinterpret_i64(fu<<47+ic)))
	goto V
bW:
	a5 = base.F32_add(S, S)
	goto w
bX:
	m.StepsLeft = b - 1
	hG = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	a5 = hG
	goto w
L:
	a6 = e6
	goto s
K:
	iI = *(*float64)(unsafe.Add(a, _consts[0]))
	iJ = *(*float64)(unsafe.Add(a, _consts[1]))
	fS = base.F64_mul(iJ, base.F64_promote_f32(T))
	fT = *(*float64)(unsafe.Add(a, _consts[2]))
	fU = base.F64_add(fS, fT)
	bf = base.F64_sub(fS, base.F64_sub(fU, fT))
	iK = *(*float64)(unsafe.Add(a, _consts[3]))
	iL = *(*float64)(unsafe.Add(a, _consts[4]))
	fv = base.I64_reinterpret_f64(fU)
	id = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fv)&31<<3)+uint32(_consts[5])))
	e6 = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(iI, bf), iK), base.F64_mul(bf, bf)), base.F64_add(base.F64_mul(iL, bf), float64(1))), base.F64_reinterpret_i64(fv<<47+id)))
	goto L
bz:
	a6 = base.F32_add(T, T)
	goto s
bA:
	m.StepsLeft = b - 1
	hJ = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	a6 = hJ
	goto s
N:
	a7 = e8
	goto t
M:
	iM = *(*float64)(unsafe.Add(a, _consts[0]))
	iN = *(*float64)(unsafe.Add(a, _consts[1]))
	fV = base.F64_mul(iN, base.F64_promote_f32(U))
	fW = *(*float64)(unsafe.Add(a, _consts[2]))
	fX = base.F64_add(fV, fW)
	bg = base.F64_sub(fV, base.F64_sub(fX, fW))
	iO = *(*float64)(unsafe.Add(a, _consts[3]))
	iP = *(*float64)(unsafe.Add(a, _consts[4]))
	fw = base.I64_reinterpret_f64(fX)
	ie = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(fw)&31<<3)+uint32(_consts[5])))
	e8 = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(iM, bg), iO), base.F64_mul(bg, bg)), base.F64_add(base.F64_mul(iP, bg), float64(1))), base.F64_reinterpret_i64(fw<<47+ie)))
	goto N
bB:
	a7 = base.F32_add(U, U)
	goto t
bC:
	m.StepsLeft = b - 1
	hM = Fn954(m, float32(1.5845633e+29))
	a = m.M
	b = m.StepsLeft
	a7 = hM
	goto t
bD:
	dd = dc
	X = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = l2 + X
	de = X + c
	hO = *(*float32)(unsafe.Add(a, uint32(de)))
	df = X + aP
	hP = *(*float32)(unsafe.Add(a, uint32(df)))
	hQ = *(*float32)(unsafe.Add(a, uint32(bz)))
	dg = db + X
	hR = *(*float32)(unsafe.Add(a, uint32(dg)))
	*(*float32)(unsafe.Add(a, uint32(bz))) = base.F32_add(base.F32_mul(hO, hP), base.F32_mul(hQ, hR))
	aQ = 4
	dh = bz + aQ
	hS = *(*float32)(unsafe.Add(a, uint32(de+aQ)))
	hT = *(*float32)(unsafe.Add(a, uint32(df+aQ)))
	hU = *(*float32)(unsafe.Add(a, uint32(dh)))
	hV = *(*float32)(unsafe.Add(a, uint32(dg+aQ)))
	*(*float32)(unsafe.Add(a, uint32(dh))) = base.F32_add(base.F32_mul(hS, hT), base.F32_mul(hU, hV))
	bA = dd + 2
	if l3&-2 != bA {
		dd = bA
		X = X + 8
		goto bY
	}
	if l3&1 == 0 {
		goto O
	}
	di = bA
	goto bE
bF:
	aS = l2
	aT = aO
	aU = by
	dl = dk
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*float32)(unsafe.Add(a, uint32(aS)))
	C = base.F32_abs(e9)
	aV = base.I32_reinterpret_f32(C)
	if 1057791829 <= uint32(aV) {
		goto b0
	}
	if 1048757625 <= uint32(aV) {
		goto b1
	}
	if uint32(aV) < 8388608 {
		ah = C
		goto m
	}
	m.StepsLeft = b - 1
	fc = Fn958(m, base.F32_mul(C, float32(-2)))
	a = m.M
	b = m.StepsLeft
	ah = base.F32_div(base.F32_neg(fc), base.F32_add(fc, float32(2)))
m:
	if base.I32_reinterpret_f32(e9) < 0 {
		goto b2
	}
	fd = ah
b3:
	h1 = *(*float32)(unsafe.Add(a, uint32(aT)))
	*(*float32)(unsafe.Add(a, uint32(aU))) = base.F32_mul(fd, h1)
	dm = 4
	fe = *(*float32)(unsafe.Add(a, uint32(aS+dm)))
	D = base.F32_abs(fe)
	aW = base.I32_reinterpret_f32(D)
	if 1057791829 <= uint32(aW) {
		goto b4
	}
	if 1048757625 <= uint32(aW) {
		goto b5
	}
	if uint32(aW) < 8388608 {
		ai = D
		goto n
	}
	m.StepsLeft = b - 1
	fh = Fn958(m, base.F32_mul(D, float32(-2)))
	a = m.M
	b = m.StepsLeft
	ai = base.F32_div(base.F32_neg(fh), base.F32_add(fh, float32(2)))
n:
	if base.I32_reinterpret_f32(fe) < 0 {
		goto b6
	}
	fi = ai
b7:
	h3 = *(*float32)(unsafe.Add(a, uint32(aT+4)))
	*(*float32)(unsafe.Add(a, uint32(aU+dm))) = base.F32_mul(fi, h3)
	bB = 8
	bC = dl + 2
	if g&-2 != bC {
		aS = aS + bB
		aT = aT + bB
		aU = aU + bB
		dl = bC
		goto bZ
	}
	if g&1 == 0 {
		goto P
	}
	dn = bC
	goto bG
b0:
	if !(1092616193 <= uint32(aV)) {
		fa = float32(2)
		m.StepsLeft = b - 1
		h0 = Fn958(m, base.F32_add(C, C))
		a = m.M
		b = m.StepsLeft
		ah = base.F32_sub(float32(1), base.F32_div(fa, base.F32_add(h0, fa)))
		goto m
	}
	ah = base.F32_add(base.F32_div(float32(0), C), float32(1))
	goto m
b1:
	m.StepsLeft = b - 1
	fb = Fn958(m, base.F32_add(C, C))
	a = m.M
	b = m.StepsLeft
	ah = base.F32_div(fb, base.F32_add(fb, float32(2)))
	goto m
b2:
	fd = base.F32_neg(ah)
	goto b3
b4:
	if !(1092616193 <= uint32(aW)) {
		ff = float32(2)
		m.StepsLeft = b - 1
		h2 = Fn958(m, base.F32_add(D, D))
		a = m.M
		b = m.StepsLeft
		ai = base.F32_sub(float32(1), base.F32_div(ff, base.F32_add(h2, ff)))
		goto n
	}
	ai = base.F32_add(base.F32_div(float32(0), D), float32(1))
	goto n
b5:
	m.StepsLeft = b - 1
	fg = Fn958(m, base.F32_add(D, D))
	a = m.M
	b = m.StepsLeft
	ai = base.F32_div(fg, base.F32_add(fg, float32(2)))
	goto n
b6:
	fi = base.F32_neg(ai)
	goto b7
bH:
	if !(1092616193 <= uint32(aX)) {
		fk = float32(2)
		m.StepsLeft = b - 1
		h4 = Fn958(m, base.F32_add(E, E))
		a = m.M
		b = m.StepsLeft
		aj = base.F32_sub(float32(1), base.F32_div(fk, base.F32_add(h4, fk)))
		goto k
	}
	aj = base.F32_add(base.F32_div(float32(0), E), float32(1))
	goto k
bI:
	m.StepsLeft = b - 1
	fl = Fn958(m, base.F32_add(E, E))
	a = m.M
	b = m.StepsLeft
	aj = base.F32_div(fl, base.F32_add(fl, float32(2)))
	goto k
bJ:
	fn = base.F32_neg(aj)
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto bM
}
func Fn1327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, i, c, j, bx, by, bz, at, bA, bB, bC, v, bD, bE, bF, bG int32
	var bH, au, bI, bJ, w, av, aw, l, bK, bL, bM, bN, bO, ax, E, F int32
	var T, bP, bQ, ay, az, bR, bS, bT, bU, bV, aA, bW, x, d, bX, aB int32
	var bY, bZ, aC, U, aD, b0, b1, b2, b3, b4, aE, y, aF, G, p, aG int32
	var b5, H, aH, V, e, W, b6, aI, X, b7, z, I, b8, Y, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, aJ, ci, aK, aL, aM, q, aN, cj, ck int32
	var cl, cm, Z, aO, aP, aQ, aa, cn, aR, co, aS, cp, cq, g, cr, aT int32
	var ab, cs, A, J, ct, ac, cu, cv, cw, cx, cy, cz, cA, cB, cC, aU int32
	var cD, cE, cF, cG, aV, aW, aX, aY, ad, aZ, a0, r, cH, a1, ae, a2 int32
	var a3, a4, s, cI, cJ, cK, cL, af, a5, ag, a6, cM, a7, B, a8, cN int32
	var cO, a9, K, ah, ba, cP, bb, C, L, cQ, ai, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, f, N, n, bc, aj, t, bd, c0, c1, be, ak, al int32
	var am, bf, c2, c3, c4, c5, c6, bg, bh, c7, bi, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, O, dj, o, h, dk, dl, an, ao, P, ap int32
	var aq, dm, dn, do int32
	var ar, bj, bk, dp, k, bl, Q, bm, dq, dr, bn, bo, R, bp, as, bq int64
	var S, br, bs, D, bt, bu, bv int64
	var bw float64
	_, _, _ = bB, bE, dm
	u = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	if j != 0 {
		goto r
	}
s:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bj = ar & -4294967296
	if bj == -498216206336 {
		goto t
	}
	if ar&-17179869184 == -532575944704 {
		goto u
	}
	m.StepsLeft = b - 1
	bJ = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	w = bJ
v:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	av = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aw
	if w == 0 {
		an = u
		ao = av
		P = c
		ap = aw
		goto n
	}
	l = i + -8
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM == 25358736 {
		goto w
	}
	m.StepsLeft = b - 1
	bO = Fn1138(m, l0, l, i+-24)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		o = u
		h = c
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(c)+40))
	k = dp
x:
	if l1 == 0 {
		O = c
		goto h
	}
	ax = l2 + 16
	if uint64(k) <= 4294967295 {
		goto y
	}
z:
	bq = base.I64_extend_i32_u(l1)
	if 9007199254740992 <= uint64(k+bq) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + -40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c7
	bi = c + 32
	S = k - 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if c8 != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	da = Fn1139(m, l0, l, l, S, i+-41, bi)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto f
	}
	br = bq + S
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if db == 1 {
		goto E
	}
	m.StepsLeft = b - 1
	dd = Fn1170(m, l0, l, br, bi)
	a = m.M
	b = m.StepsLeft
	if dd == 0 {
		goto f
	}
F:
	bs = S - 1
	if bs != -1 {
		S = bs
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+24))
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
G:
	m.StepsLeft = b - 1
	dg = Fn1163(m, l0, l, 0, l1, ax)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		O = c
		goto h
	}
	o = 0
	h = c
a:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+52))
	an = o
	ao = dk
	P = h
	ap = dl
n:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(P)+60))
	if aq != 0 {
		goto H
	}
I:
	m.G0 = P - -64
	m.StepsLeft = b
	return an
r:
	bx = 8506399
	by = 8423149
	bz = i + -4
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bA) <= uint32(at) {
		goto J
	}
K:
	bB = 4
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	v = bC + at*40
	bD = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(bx))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+4)), uint32(by))
	bE = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+8)), uint32(bz))
	bF = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+32)), uint32(bF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+24)), uint32(bD))
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	bH = bG + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(bH))
	goto s
J:
	m.StepsLeft = b - 1
	Fn5250(m, j)
	a = m.M
	b = m.StepsLeft
	goto K
t:
	w = base.I32_wrap_i64(ar)
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if bj == -532575944704 {
		goto L
	}
	au = 8529440
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -16
	an = u
	ao = l0 + 12
	P = c
	ap = bI
	goto n
L:
	au = 8480040
	goto M
w:
	bN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(bN-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bk
	k = bk
	goto x
h:
	D = k + base.I64_extend_i32_u(l1)
	m.StepsLeft = b - 1
	dj = Fn1146(m, l0, l, D)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		goto N
	}
	bw = base.F64_convert_i64_u(D)
	bt = base.I64_reinterpret_f64(bw)
	if base.F64_ne(bw, base.F64_convert_i32_s(base.I32_wrap_i64(D))) != 0 {
		goto O
	}
	bu = D | -541165879296
P:
	if 2147483647 < uint64(D) {
		goto Q
	}
	bv = bu
R:
	*(*int64)(unsafe.Add(a, uint32(l2))) = bv
	o = 1
	h = O
	goto a
f:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	o = 0
	h = c
	goto a
y:
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if bP != 25358736 {
		goto i
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if bQ&4 != 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if ay == 0 {
		x = F
		d = E
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(az)+72))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+56)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+36))
	if ay != bT {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(az)+1152))
	if bU == 0 {
		x = F
		d = E
		goto o
	}
i:
	m.StepsLeft = b - 1
	bV = Fn1136(m, E)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	x = bW
	d = aA
o:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(bX-16)))
	if aB&256 == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	U = *(*int32)(unsafe.Add(a, uint32(aC)+96))
	aD = aC + 92
	if U == aD {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if b0 != aD {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if b1 == d {
		goto b
	}
p:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if b2&2 != 0 {
		goto b
	}
	if aB&2 != 0 {
		goto S
	}
T:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = aE - 16
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	G = int32(uint32(aF) >> 21)
	if uint32(G) < uint32(l1) {
		goto U
	}
	ad = y
	aZ = aE
V:
	a0 = aZ - l1<<3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a0
	bn = *(*int64)(unsafe.Add(a, uint32(ad)))
	r = a0 - 16
	bo = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(r))) = bn
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = base.I32_wrap_i64(bo) + l1
	cH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cH + l1
	a1 = base.I32_wrap_i64(bn)
	*(*int32)(unsafe.Add(a, uint32(r))) = (a1-l1<<21)&-2097152 | a1&2097151
	ae = 1
	if l1 == 0 {
		B = ae
		goto g
	}
	a2 = l1 & 3
	a3 = 0
	if 4 <= uint32(l1) {
		goto W
	}
	a5 = a3
X:
	ag = a5 << 3
	a6 = a2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(cM+ag))) = -523986010112
	a7 = a6 - 1
	if a7 != 0 {
		ag = ag + 8
		a6 = a7
		goto Y
	}
	B = ae
g:
	if B != 0 {
		goto j
	}
	a8 = base.I32_wrap_i64(k)
	m.StepsLeft = b - 1
	cN = Fn1141(m, d, l0, a8, l1)
	a = m.M
	b = m.StepsLeft
	switch cN {
	case 0:
		o = 0
		h = c
		goto a
	case 1:
		goto Z
	default:
	}
b:
	if k == 0 {
		goto G
	}
	goto z
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 == 25358736 {
		goto b
	}
	goto T
U:
	p = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aF&2|(base.B2i32(uint32(p) < 11)|base.B2i32(2047 < uint32(l1))) != 0 {
		B = u
		goto g
	}
	aG = l1 - G
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	H = b5 - p
	if uint32(H) < uint32(aG) {
		B = u
		goto g
	}
	aH = int32(uint32(H)>>1) + aG
	if uint32(H) < uint32(aH) {
		goto aa
	}
	V = aH
ab:
	if 2047 < uint32(V+G) {
		goto ac
	}
	e = V
ad:
	W = e + p
	if uint32(W) < uint32(e) {
		goto ae
	}
	aK = y
af:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = W
	if e == 0 {
		goto q
	}
	aL = e & 3
	aM = 0
	if 4 <= uint32(e) {
		goto ag
	}
	aO = aM
ah:
	aP = 3
	aQ = aL
	aa = aO<<(uint(aP)%32) + p<<(uint(aP)%32)
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(cn+aa))) = -523986010112
	aR = aQ - 1
	if aR != 0 {
		aQ = aR
		aa = aa + 8
		goto ai
	}
q:
	m.StepsLeft = b - 1
	Fn1177(m, d, e, 0, p)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = co - 16
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 2048 <= uint32(int32(uint32(cp)>>21)+e) {
		goto aj
	}
	g = aS
ak:
	if e != 0 {
		goto al
	}
am:
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + e<<21
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cE - e
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cF - e
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = cG + e<<3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	dq = *(*int64)(unsafe.Add(a, uint32(g)))
	aW = 16
	aX = aV - aW
	dr = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = dr
	*(*int64)(unsafe.Add(a, uint32(aX))) = dq
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = aY - aW
	aZ = aY
	goto V
aa:
	V = H
	goto ab
ac:
	e = G ^ 2047
	goto ad
ae:
	b6 = m.G1
	aI = e
	X = W << 3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int64)(unsafe.Add(a, uint32(b7+X)))
	if uint64(bl) < 18446743571198377984 {
		goto c
	}
	z = base.I32_wrap_i64(bl)
	I = z & -1048576
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if b8 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I)+32))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if b9 == 0 {
		goto c
	}
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(ca)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if cb == 1 {
		goto ao
	}
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, cf, z, ch)
	a = m.M
	b = m.StepsLeft
c:
	aJ = aI + 1
	if aJ != 0 {
		aI = aJ
		X = X + 8
		goto an
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = ci - 16
	goto af
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+68))
	ce = *(*int32)(unsafe.Add(a, uint32(b6+172)))
	if cd != ce {
		goto c
	}
	goto ap
ag:
	q = p << 3
	aN = aM
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cj+q))) = Q
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(ck+q+8))) = Q
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(cl+q+16))) = Q
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(cm+q+24))) = Q
	Z = aN + 4
	if e&-4 != Z {
		q = q + 32
		aN = Z
		goto aq
	}
	if aL == 0 {
		goto q
	}
	aO = Z
	goto ah
aj:
	m.StepsLeft = b - 1
	Fn6982(m, d)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = cq - 16
	goto ak
al:
	cr = m.G1
	aT = e
	ab = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int64)(unsafe.Add(a, uint32(cs+ab)))
	if uint64(bm) < 18446743571198377984 {
		goto d
	}
	A = base.I32_wrap_i64(bm)
	J = A & -1048576
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if ct != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(J)+32))
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if cu == 0 {
		goto d
	}
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(cv)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto d
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if cw == 1 {
		goto as
	}
at:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, cA, A, cC)
	a = m.M
	b = m.StepsLeft
d:
	aU = aT - 1
	if aU != 0 {
		aT = aU
		ab = ab + 8
		goto ar
	}
	goto am
as:
	cx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	cz = *(*int32)(unsafe.Add(a, uint32(cr+172)))
	if cy != cz {
		goto d
	}
	goto at
W:
	a4 = a3
	s = 24
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = -523986010112
	*(*int64)(unsafe.Add(a, uint32(cI+s-24))) = R
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(cJ+s-16))) = R
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(cK+s-8))) = R
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(cL+s))) = R
	af = a4 + 4
	if l1&-4 != af {
		a4 = af
		s = s + 32
		goto au
	}
	if a2 == 0 {
		B = ae
		goto g
	}
	a5 = af
	goto X
j:
	cO = m.G1
	a9 = 0
	K = a9
	ah = a9
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(ba-16)))
	bb = ba + K
	bp = *(*int64)(unsafe.Add(a, uint32(bb)))
	if uint64(bp) < 18446743571198377984 {
		goto e
	}
	C = base.I32_wrap_i64(bp)
	L = C & -1048576
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if cQ != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(L)+32))
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if cR == 0 {
		goto e
	}
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(cS)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto e
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if cT == 1 {
		goto aw
	}
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, cX, C, cZ)
	a = m.M
	b = m.StepsLeft
e:
	as = *(*int64)(unsafe.Add(a, uint32(K+ax)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = as
	if uint64(as) < 18446743571198377984 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(as)&-1048576)))
	if f == 0 {
		goto k
	}
	N = 1
	n = ah + int32(uint32(cP)>>21)
	bc = *(*int32)(unsafe.Add(a, uint32(f)+188))
	aj = d | N
	if bc != aj {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(n) < uint32(t) {
		goto ay
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	be = c1 + t
	if uint32(be) < uint32(n) {
		goto l
	}
	ak = n + N
	al = be
az:
	if uint32(n) < uint32(t) {
		goto aA
	}
	am = t
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = am
	if uint32(ak) < uint32(al) {
		goto aC
	}
	bf = ak
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bf - am
k:
	bg = ah + 1
	if l1 != bg {
		K = K + 8
		ah = bg
		goto av
	}
	O = c
	goto h
Z:
	if k == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1177(m, d, l1, 0, a8)
	a = m.M
	b = m.StepsLeft
	goto j
aw:
	cU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+68))
	cW = *(*int32)(unsafe.Add(a, uint32(cO+172)))
	if cV != cW {
		goto e
	}
	goto ax
l:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if c2 != 1 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	if c3 != 0 {
		goto m
	}
	if bc != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aj
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(c5) < uint32(c6) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
m:
	goto k
ay:
	bd = n + N
	if uint32(bd) < uint32(t) {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ak = bd
	al = c0 + t
	goto az
aA:
	am = n
	goto aB
aC:
	bf = al
	goto aD
aG:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	c4 = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		goto aG
	}
	goto aF
A:
	bh = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 595, bh, 1)
	a = m.M
	b = m.StepsLeft
	o = bh
	h = c
	goto a
C:
	m.StepsLeft = b - 1
	c9 = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if c9 == 0 {
		goto f
	}
	goto D
E:
	m.StepsLeft = b - 1
	dc = Fn1164(m, l0, l, br)
	a = m.M
	b = m.StepsLeft
	if dc != 0 {
		goto F
	}
	goto f
N:
	o = 0
	h = O
	goto a
O:
	bu = bt
	goto P
Q:
	bv = bt
	goto R
H:
	dm = 8
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)+8))))
	do = dn - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aq)+8)), uint32(do))
	goto I
}
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cQ, c, cR, aL, aM, aN, aO, aP, cS, aQ, aR, cT, i, x, cU int32
	var cV, cW, aS, cX, T, cY, aT, aU, aV, aW, cZ, aX, h, y, U, j int32
	var aY, k, aZ, l, z, a0, c0, c1, a1, a2, V, p, a3, a4, a5, c2 int32
	var c3, c4, c5, a6, a7, c6, a8, W, a9, ba, bb, bc, X, c7, bd, be int32
	var bf, bg, A, bh, bi, Y, bj, c8, bk, bl, f, bm, bn, c9, da, db int32
	var dc, dd, de, df, dg, bo, Z, bp, bq, br, bs, aa, bt, bu, dh, bv int32
	var bw, bx, ab, by, di, ac, bz, bA, dj, dk, bB, bC, bD, bE, bF, bG int32
	var dl, ad, dm, dn, bH, ae, B, af, do, dp, bI, bJ, ag, ah, dq, dr int32
	var ds, bK, ai, dt, du, bL, bM, bN, C, aj, bO, ak, al, am, D, bP int32
	var an, ao, bQ, q, r, dv, bR, bS, d, dw, ap, bT, dx, dy, n, bU int32
	var dz, dA, dB, dC, dD, dE, aq, E, ar, dF, dG, bV, bW, as, g, bX int32
	var bY, dH, at, F, bZ, au, b0, b1, G, s, dI, b2, b3, b4, dJ, b5 int32
	var b6, b7, b8, H, b9, ca, cb, cc, av, cd, ce, aw, I, J, K, dK int32
	var cf, cg, ch, ci, dL, cj, ax, ck, cl, L, cm, cn, dM, ay, az, aA int32
	var co, t, dN, cp, aB, dO, cq, N, cr, aC, cs, ct, O, cu, P, Q int32
	var dP, cv, dQ, aD, dR, cw, dS, cx, aE, cy, cz, cA, aF, aG, dT, cB int32
	var cC, cD, cE, cF, dU, R, dV, u, cG, dW, dX, v, cH, e, o, cI int32
	var aH, cJ, S, cK, cL, dY, aI, cM, aJ, aK int32
	var cN, cO, dZ, d0, cP int64
	_ = dD
	w = 0
	cQ = m.G0
	c = cQ - 240
	m.G0 = c
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cR != 0 {
		aJ = c
		aK = w
		goto f
	}
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = cN
	cO = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = cO
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = cN
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+176)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = aL
	aM = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aM
	aN = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aO != 0 {
		goto p
	}
	aP = 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aP
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cS - aQ
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dZ
	aR = c + 20
	m.StepsLeft = b - 1
	Fn2207(m, aR, c+8, c+160)
	a = m.M
	b = m.StepsLeft
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if cT != aQ {
		e = c
		o = 11
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 137438953477
	x = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	cU = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cU
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aS = 5
	if uint32(i-28) <= 4294967262 {
		goto r
	}
	aT = x
	aU = aS
s:
	if i != 0 {
		goto t
	}
u:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aV != 0 {
		goto v
	}
	aW = 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aW
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = cZ + i
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c))) = d0
	h = c + 160
	cP = *(*int64)(unsafe.Add(a, uint32(c)))
	y = base.I32_wrap_i64(cP)
	U = y + 1
	m.StepsLeft = b - 1
	j = Fn909(m, U)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto x
	}
y:
	if y != 0 {
		goto z
	}
A:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(y+j))) = uint8(aY)
	k = *(*int32)(unsafe.Add(a, uint32(h)+56))
	aZ = k << 2
	l = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if k == aY {
		V = l
		goto h
	}
	z = l
	a0 = aZ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if c1&223 == 85 {
		V = z
		goto h
	}
	a1 = 4
	a2 = a0 - a1
	if a2 != 0 {
		z = z + a1
		a0 = a2
		goto B
	}
C:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if c2 == k {
		goto D
	}
	a6 = l
	a7 = k
E:
	*(*int32)(unsafe.Add(a, uint32(a7<<2+a6))) = j
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = c6 + 1
	W = 0
i:
	a9 = W & 255
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x != ba {
		goto F
	}
G:
	if a9&1 == 0 {
		goto g
	}
	bb = 3
	if a9 == bb {
		goto H
	}
	bc = bb
I:
	e = c
	o = bc
a:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+232))
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = 0
	if cI != 0 {
		goto J
	}
K:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+212))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+216))
	if cJ != 0 {
		goto L
	}
	aI = aH
M:
	if aI != aN {
		goto N
	}
O:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if cM == aM {
		aJ = e
		aK = o
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	aJ = e
	aK = o
f:
	m.G0 = aJ + 240
	m.StepsLeft = b
	return aK
p:
	aP = aO
	goto q
g:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 137438953472
	X = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = X
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+169)))
	if bd != 0 {
		goto P
	}
	be = 0
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	if bf != 0 {
		goto R
	}
	bg = 0
S:
	A = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if bh == A {
		ab = A
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+180))
	Y = 9
	bj = bh*Y - Y
	c8 = base.I32_div_u_s(bj, Y)
	bk = c8 + 1
	bl = bk & 7
	if 63 <= uint32(bj) {
		goto T
	}
	br = bi
	bs = A
U:
	aa = br
	bt = bs
	bu = bl * 9
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bv = bt + dh + 1
	bw = 9
	bx = bu - bw
	if bx != 0 {
		aa = aa + bw
		bt = bv
		bu = bx
		goto V
	}
	ab = bv
j:
	by = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if by != 0 {
		goto W
	}
	bE = w
X:
	bF = ab + (c7 + be + bg) + bE
	bG = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if bG != 0 {
		goto Y
	}
	ad = bF
Z:
	if 33 <= uint32(ad) {
		goto aa
	}
	bH = X
ab:
	m.StepsLeft = b - 1
	ae = Fn2205(m, c+160, bH)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uint32(ae) <= uint32(B) {
		goto ac
	}
	af = ae - B
	do = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(do-B) < uint32(af) {
		goto ad
	}
	bJ = B
ae:
	ag = bJ + af
af:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ag
	ah = ag
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if dq == ah {
		goto ah
	}
	bK = ah
ai:
	ai = 0
	dt = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*uint8)(unsafe.Add(a, uint32(dt+bK))) = uint8(ai)
	du = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = du + bL
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ai
	bM = 2
	bN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bN != 0 {
		goto aj
	}
	C = bL
ak:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(aj == 0)|base.B2i32(aj != bO) != 0 {
		an = aj
		ao = bO
		goto k
	}
	ak = C + 1
	al = 8522473
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if D == 0 {
		an = D
		ao = am
		goto k
	}
	bP = 1
	if D == am {
		ak = ak + bP
		al = al + bP
		goto al
	}
	an = D
	ao = am
k:
	if an-ao != 0 {
		goto am
	}
	bQ = 8637602
an:
	q = 0
	m.StepsLeft = b - 1
	r = Fn10782(m, bM, bM, bQ, q, q, q, q, c+96)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if q < dv {
		v = 3
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 137438953472
	bR = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bS == 0 {
		u = ai
		goto b
	}
	d = l0 + 16
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = w
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(dw+ap<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	n = Fn10786(m, r, l1, bT, dx, dy, c+236)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if bU == 15 {
		goto ap
	}
	aq = bU
aq:
	if 0 < aq {
		goto ar
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(n) <= uint32(E) {
		goto as
	}
	ar = n - E
	dF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(dF-E) < uint32(ar) {
		goto at
	}
	bW = E
au:
	as = ar + bW
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	g = as
aw:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bY == dH {
		goto ax
	}
	cp = bY
ay:
	aB = cp + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB
	if aB == 0 {
		goto az
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	if g < 0 {
		goto aA
	}
	cq = g << 1
aB:
	m.StepsLeft = b - 1
	N = Fn909(m, cq)
	a = m.M
	b = m.StepsLeft
	cr = dO + aB<<3
	*(*int32)(unsafe.Add(a, uint32(cr-4))) = g
	*(*int32)(unsafe.Add(a, uint32(cr-8))) = N
	if g == 0 {
		goto l
	}
	if bX != 0 {
		goto aC
	}
	aC = 2
aD:
	cs = g & 3
	ct = 0
	if 4 <= uint32(g) {
		goto aE
	}
	cy = N
	cz = ct
aF:
	cA = cs
	aF = cy
	aG = aC + cz<<1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(dT)
	cB = 2
	cC = cA - 1
	if cC != 0 {
		cA = cC
		aF = aF + cB
		aG = aG + cB
		goto aG
	}
l:
	cD = ap + 1
	if cD != bS {
		ap = cD
		goto ao
	}
	u = 0
b:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bR != cG {
		goto aH
	}
aI:
	if r != 0 {
		goto aJ
	}
aK:
	v = u
d:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cH == X {
		e = c
		o = v
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	e = c
	o = v
	goto a
aL:
	if T != x {
		goto aM
	}
aN:
	e = c
	o = aS
	goto a
r:
	m.StepsLeft = b - 1
	cX = Fn11088(m, aR, i, 64)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cX == 0 {
		goto aL
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = T
	aU = cY
	goto s
t:
	base.MemoryCopy(m, aT+aU, cW, i)
	goto u
v:
	aW = aV
	goto w
x:
	base.MemoryFill(m, j, int32(0), U)
	goto y
z:
	base.MemoryCopy(m, j, base.I32_wrap_i64(int64(uint64(cP)>>32)), y)
	goto A
m:
	W = a8
	goto i
h:
	if V == aZ+l {
		goto aO
	}
	p = (V - l) >> 2
aP:
	if p < 0 {
		goto C
	}
	if uint32(p) < uint32(k) {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn10874(m, p, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	p = -1
	goto aP
aQ:
	a3 = l + p<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = j
	a5 = 0
	if a4 == a5 {
		a8 = a5
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	W = 0
	goto i
aR:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	a8 = 3
	goto m
D:
	m.StepsLeft = b - 1
	c3 = Fn2186(m, c+212)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		goto aR
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	a6 = c4
	a7 = c5
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	bc = 5
	goto I
aM:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto aN
P:
	be = bd + 1
	goto Q
R:
	bg = bf + 1
	goto S
T:
	f = bi
	bm = A
	bn = bk & 1073741816
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+63))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f+54))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f+45))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f+36))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(f+27))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f+18))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bo = 8
	Z = c9 + (da + (db + (dc + (dd + (de + (df + (bm + dg))))))) + bo
	bp = f + 72
	bq = bn - bo
	if bq != 0 {
		f = bp
		bm = Z
		bn = bq
		goto aS
	}
	if bl == 0 {
		ab = Z
		goto j
	}
	br = bp
	bs = Z
	goto U
W:
	di = *(*int32)(unsafe.Add(a, uint32(c)+212))
	ac = di
	bz = by << 2
	bA = w
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	dk = Fn1018(m, dj)
	a = m.M
	b = m.StepsLeft
	bB = dk + bA + 1
	bC = 4
	bD = bz - bC
	if bD != 0 {
		ac = ac + bC
		bz = bD
		bA = bB
		goto aT
	}
	bE = bB
	goto X
Y:
	m.StepsLeft = b - 1
	dl = Fn1018(m, bG)
	a = m.M
	b = m.StepsLeft
	ad = dl + bF + 1
	goto Z
aa:
	m.StepsLeft = b - 1
	dm = Fn11088(m, c+100, ad, 64)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		v = 5
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bH = dn
	goto ab
ac:
	ag = ae
	goto af
ad:
	m.StepsLeft = b - 1
	dp = Fn11088(m, c+100, af, 64)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dp == 0 {
		ah = bI
		goto ag
	}
	bJ = bI
	goto ae
ah:
	m.StepsLeft = b - 1
	dr = Fn11088(m, c+100, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dr == 0 {
		v = 5
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bK = ds
	goto ai
aj:
	C = bN
	goto ak
am:
	bQ = C
	goto an
az:
	cF = 0
	dU = m.G0
	R = dU - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	m.StepsLeft = b - 1
	dV = Fn10873(m, 8584077, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = dV
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if aq == 7 {
		goto aU
	}
	cE = 3
aV:
	u = cE
	goto b
ap:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(n) <= uint32(dz) {
		goto aW
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	dB = Fn11068(m, c+20, n-dA, 64)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		u = 5
		goto b
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	dD = Fn10786(m, r, l1, bT, dC, n, c+236)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(c)+236))
	aq = dE
	goto aq
as:
	as = n
	goto av
at:
	m.StepsLeft = b - 1
	dG = Fn11068(m, c+20, ar, 64)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dG == 0 {
		g = bV
		goto aw
	}
	bW = bV
	goto au
ax:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 8 {
		goto aX
	}
	bZ = 0
	m.StepsLeft = b - 1
	au = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if au == bZ {
		t = bZ
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b0 == 0 {
		goto n
	}
	b1 = 8
	G = au
	s = b1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	b3 = 4
	b4 = s + b3
	dJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(G+b3))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b4))) = b2
	b5 = 8
	b6 = s + b5
	if uint32(b6) < uint32(b0<<3+b1) {
		G = G + b5
		s = b6
		goto aY
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b7 == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	H = b8
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	if b9 != 0 {
		goto a0
	}
a1:
	ca = H + 8
	if uint32(ca) < uint32(b8+b7<<3) {
		H = ca
		goto aZ
	}
n:
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	t = cb
c:
	if t == 0 {
		goto a2
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cp = dN
	goto ay
o:
	t = co
	goto c
e:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	co = 1
	goto o
a3:
	av = 1
	cd = 0
	ce = F << 4
	aw = F<<(uint(av)%32) | base.B2i32(7 < uint32(av<<(uint(cd-base.I32_clz(ce-av))%32)-ce))
	m.StepsLeft = b - 1
	I = Fn1061(m, aw<<3)
	a = m.M
	b = m.StepsLeft
	if I == cd {
		co = 0
		goto o
	}
	J = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = at + J
	dK = *(*int32)(unsafe.Add(a, uint32(K)))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	cg = J + I
	*(*int32)(unsafe.Add(a, uint32(cg))) = dK
	ch = 4
	ci = K + ch
	dL = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cg+ch))) = dL
	*(*int32)(unsafe.Add(a, uint32(ci))) = cf
	cj = 8
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = ax + ck<<3
	if uint32(K+cj) < uint32(cl) {
		J = J + cj
		goto a4
	}
	if ck == 0 {
		goto a5
	}
	L = ax
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	if cm != 0 {
		goto a7
	}
a8:
	cn = L + 8
	if uint32(cn) < uint32(cl) {
		L = cn
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = dM
	az = I
	aA = aw
	goto e
a9:
	m.StepsLeft = b - 1
	cc = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		ay = at
		az = cc
		aA = 1
		goto e
	}
	t = 0
	goto c
aX:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F == 0 {
		goto a9
	}
	if uint32(F) < 134217728 {
		goto a3
	}
	t = 0
	goto c
a0:
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	goto a1
a5:
	ay = ax
	az = I
	aA = aw
	goto e
a7:
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
	goto a8
a2:
	u = 5
	goto b
aA:
	cq = -1
	goto aB
aC:
	aC = bX
	goto aD
aE:
	O = 0
	cu = ct
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = N + O
	Q = O + aC
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(dP)
	cv = 2
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(Q+cv))))
	*(*uint16)(unsafe.Add(a, uint32(P+cv))) = uint16(dQ)
	aD = 4
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(Q+aD))))
	*(*uint16)(unsafe.Add(a, uint32(P+aD))) = uint16(dR)
	cw = 6
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(Q+cw))))
	*(*uint16)(unsafe.Add(a, uint32(P+cw))) = uint16(dS)
	cx = O + 8
	aE = cu + aD
	if g&-4 != aE {
		O = cx
		cu = aE
		goto ba
	}
	if cs == 0 {
		goto l
	}
	cy = N + cx
	cz = aE
	goto aF
aU:
	cE = 5
	goto aV
aH:
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(r)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	m.StepsLeft = b - 1
	m.T0[dX].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	goto aK
J:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	S = aH
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	if cK != 0 {
		goto bc
	}
bd:
	cL = S + 4
	if uint32(cL) < uint32(aH+cJ<<2) {
		S = cL
		goto bb
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+212))
	aI = dY
	goto M
bc:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto bd
N:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn2485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cr, gc, c, gd, u, cs, aE, ct, cu, ge, gf, aF, gg, gh, gi, gj int32
	var aG, gk, gl, R, gm, gn, cv, cw, aH, gp, gq, cx, gr, cy, aI, cz int32
	var gs, gt, aJ, cA, aK, gu, gv, gw, aL, gx, gy, S, gz, gA, cB, gB int32
	var v, aM, gC, gD, cC, gE, cD, aN, cE, gF, gG, aO, cF, gH, cG, gI int32
	var cH, aP, cI, aQ, gJ, gK, gL, aR, gM, gN, T, gO, gP, cJ, gQ, A int32
	var cK, U, gR, cL, cM, gS, q, cN, cO, gT, cP, j, cQ, cR, cS, w int32
	var B, V, gU, gV, gW, cT, W, gX, X, aS, C, r, Y, gY, gZ, aT int32
	var aU, g0, g1, Z, g2, aa, g3, ab, aV, x, ac, g4, aW, aX, cU, cV int32
	var aY, cW, cX, ad, g5, g6, g7, g8, g9, ha, hb, aZ, cY, a0, hc, hd int32
	var he, a1, hf, hg, ae, hh, hi, cZ, hj, hk, D, hl, hm, hn, ho, hp int32
	var c0, hq, hr, c1, c2, c3, c4, c5, af, ag, hs, f, ah, ht, c6, hu int32
	var hv, hw, hx, hy, c7, hz, c8, c9, da, hA, hB, db, hC, dc, dd, a2 int32
	var a3, hD, k, hE, de, a4, df, dg, dh, a5, hF, hG, di, hH, hI, dj int32
	var hJ, hK, hL, hM, dk, a6, hN, hO, hP, dl, y, hQ, E, dm, ai, a7 int32
	var dn, do, a8, hR, dp, dq, dr, ds, a9, aj, ba, hS, dt, du, dv, dw int32
	var hT, F, bb, hU, G, dx, dy, dz, bc, dA, bd, dB, ak, be, bf, bg int32
	var bh, hV, dC, dD, bi, dE, bj, dF, dG, bk, bl, bm, dH, hW, bn, dI int32
	var bo, dJ, bp, bq, br, dK, dL, s, bs, hX, dM, hY, dN, bt, hZ, h0 int32
	var dO, dP, h1, h2, dQ, h3, dR, dS, h4, h5, bu, dT, h6, h7, h8, z int32
	var l, h9, al, ia, H, dU, bv, dV, am, dW, bw, dX, bx, dY, dZ, d0 int32
	var d1, ib, d2, d3, d4, d5, d6, by, bz, bA, d7, d8, ic, d9, ea, eb int32
	var ec, ed, ee, id, ie, an, ig, ih, n, ii, ao, ij, I, ef, bB, eg int32
	var ap, eh, bC, ei, bD, ej, ek, el, em, ik, en, eo, ep, eq, er, bE int32
	var bF, bG, es, et, il, eu, ev, ew, ex, ey, ez, im, in, aq, io, ip int32
	var eA, iq, ir, ar, bH, bI, is, it, iu, bJ, iv, iw, as, ix, iy, eB int32
	var iz, bK, iA, J, iB, eC, iC, iD, at, iE, iF, eD, iG, eE, iH, g int32
	var eF, iI, iJ, eG, iK, e, iL, eH, iM, eI, eJ, bL, eK, iN, eL, au int32
	var eM, iO, eN, iP, K, iQ, bM, iR, L, eO, eP, eQ, bN, eR, bO, eS int32
	var av, bP, bQ, bR, bS, iS, eT, eU, bT, eV, bU, eW, eX, bV, bW, bX int32
	var eY, iT, bY, eZ, bZ, e0, b0, b1, b2, e1, e2, t, b3, iU, e3, iV int32
	var e4, b4, iW, iX, e5, e6, iY, iZ, e7, i0, e8, e9, i1, i2, fa, fb int32
	var i3, i4, i5, b5, i6, fc, fd, d, fe, aw, ff, b6, fg, fh, ax, fi int32
	var fj, fk, fl, i7, i8, i9, o, b7, ay, fm, b8, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, fn, b9, fo, N, jj, jk, h, jl, O, fp, ca, fq int32
	var az, fr, fs, ft, fu, cb, fv, fw, fx, jm, fy, fz, fA, fB, fC, cc int32
	var cd, ce, fD, jn, fE, fF, fG, cf, cg, fH, jo, jp, fI, fJ, jq, jr int32
	var aA, js, p, ch, aB, fK, ci, jt, ju, jv, jw, jx, jy, jz, jA, jB int32
	var fL, cj, fM, P, jC, jD, i, jE, Q, fN, ck, fO, aC, fP, fQ, fR int32
	var fS, cl, fT, fU, fV, jF, fW, fX, fY, fZ, f0, cm, cn, co, f1, jG int32
	var f2, f3, f4, cp, cq, f5, jH, jI, f6, f7, jJ, jK, aD, jL, f8, jM int32
	var f9, jN, jO, jP, jQ, jR, jS, jT, jU, ga, jV, jW int32
	var gb, jX int64
	_, _, _, _, _, _, _, _, _, _, _ = gW, g0, g1, g4, hN, ih, ip, js, jL, jO, jP
	cr = 0
	gc = m.G0
	c = gc - 32
	m.G0 = c
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(c+24)))
	cs = u & 3
	switch cs - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		U = cr
		goto n
	default:
	}
	cu = u & -4
	ge = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+40)))
	if gf&4 == 0 {
		goto Q
	}
	cF = cu
R:
	gH = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	A = gH
i:
	cK = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if cK&32768 != 0 {
		U = 1
		goto n
	}
	U = int32(uint32(cK&16384) >> 14)
n:
	if U != 0 {
		goto S
	}
	cL = 0
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cL
	cM = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + cM
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + cM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gS
	q = l1 & -4
	cN = l1 & 3
	switch cN - 1 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	hb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	D = hb
j:
	hl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	c0 = hp
X:
	hq = *(*int32)(unsafe.Add(a, uint32(c0)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	c1 = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+824))
	if c2 != 0 {
		goto Y
	}
Z:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	switch cN {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
u:
	aP = *(*int32)(unsafe.Add(a, uint32(cH)+60))
	cI = aP & 3
	if 2 <= uint32(cI) {
		goto ac
	}
	aR = aP & -4
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	if gM&1 != 0 {
		goto ad
	}
	T = aR
ae:
	gO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if gO&1 != 0 {
		goto af
	}
	cJ = T
ag:
	gQ = *(*int32)(unsafe.Add(a, uint32(cJ+32)))
	A = gQ
	goto i
v:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gI = *(*int32)(unsafe.Add(a, uint32(cG)+24))
	A = gI
	goto i
f:
	aM = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if aM == 0 {
		goto v
	}
	gC = *(*int32)(unsafe.Add(a, uint32(v)+52))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	gE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(gE) <= uint32(cC) {
		goto v
	}
	cD = aM + 8
	if cD != 0 {
		goto ah
	}
	aN = 4
ai:
	if aN != 0 {
		goto aj
	}
	cE = 4
ak:
	gF = *(*int32)(unsafe.Add(a, uint32(cC<<2+cE)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF&-8)+4)))
	if gG != 14 {
		U = cr
		goto n
	}
	aO = u & -4
	switch cs {
	case 0:
		cF = aO
		goto R
	case 1:
		cH = aO
		goto u
	default:
		cG = aO
		goto x
	}
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(aE)+60))
	cA = aJ & 3
	if 2 <= uint32(cA) {
		goto al
	}
	aL = aJ & -4
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)))))
	if gx&1 != 0 {
		goto am
	}
	S = aL
an:
	gz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if gz&1 != 0 {
		goto ao
	}
	cB = S
ap:
	gB = *(*int32)(unsafe.Add(a, uint32(cB+32)))
	v = gB
	goto f
aq:
	aG = ct & -4
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if gk&1 != 0 {
		goto ar
	}
	R = aG
as:
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if gm&1 != 0 {
		goto at
	}
	cv = R
au:
	cw = *(*int32)(unsafe.Add(a, uint32(cv+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(cw)+48))
	if aH == 0 {
		goto w
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(gq)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(gr) <= uint32(cx) {
		goto w
	}
	cy = aH + 8
	if cy != 0 {
		goto av
	}
	aI = 4
aw:
	if aI != 0 {
		goto ax
	}
	cz = 4
ay:
	gs = *(*int32)(unsafe.Add(a, uint32(cx<<2+cz)))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(gs&-8)+4)))
	if gt != 14 {
		cH = aE
		goto u
	}
	goto y
Q:
	gj = *(*int32)(unsafe.Add(a, uint32(u&-4)+8))
	v = gj
	goto f
P:
	aF = u & -4
	gg = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+40)))
	if gh&4 != 0 {
		cG = aF
		goto x
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	v = gi
	goto f
O:
	aE = u & -4
	ct = *(*int32)(unsafe.Add(a, uint32(aE)+60))
	if ct&2 == 0 {
		goto aq
	}
	goto y
ar:
	gl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	R = gl & -8
	goto as
at:
	gn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	cv = gn & -8
	goto au
av:
	aI = cy
	goto aw
ax:
	cz = aI
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if cA == 3 {
		goto az
	}
	aK = aJ & -4
	gu = 0
	gv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	if gv&1 == gu {
		v = aK
		goto f
	}
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	v = gw & -8
	goto f
am:
	gy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)))))
	S = gy & -8
	goto an
ao:
	gA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	cB = gA & -8
	goto ap
ah:
	aN = cD
	goto ai
aj:
	cE = aN
	goto ak
aA:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if cI == 3 {
		goto aA
	}
	aQ = aP & -4
	gJ = 0
	gK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	if gK&1 == gJ {
		A = aQ
		goto i
	}
	gL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	A = gL & -8
	goto i
ad:
	gN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)))))
	T = gN & -8
	goto ae
af:
	gP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	cJ = gP & -8
	goto ag
S:
	m.StepsLeft = b - 1
	gR = Fn6613(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cL = gR
	goto T
V:
	hk = *(*int32)(unsafe.Add(a, uint32(q)+24))
	D = hk
	goto j
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+60))
	cY = aZ & 3
	if 2 <= uint32(cY) {
		goto aB
	}
	a1 = aZ & -4
	hf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	if hf&1 != 0 {
		goto aC
	}
	ae = a1
aD:
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if hh&1 != 0 {
		goto aE
	}
	cZ = ae
aF:
	hj = *(*int32)(unsafe.Add(a, uint32(cZ+32)))
	D = hj
	goto j
W:
	cO = 0
	gT = m.G0
	cP = 32
	j = gT - cP
	m.G0 = j
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cO
	cR = q + cP
	m.StepsLeft = b - 1
	cS = Fn7352(m, cQ, j+8)
	a = m.M
	b = m.StepsLeft
	if cS == cO {
		ad = cR
		goto p
	}
	w = cQ
	B = cS
	V = cR
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+24)))
	if uint32((gV-1)&255) < 2 {
		ad = V
		goto p
	}
	gW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+280)), base.Ui32(int32(1))))
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+276))))
	W = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if W != 0 {
		goto aH
	}
aI:
	g0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+280)), base.Ui32(int32(1))))
k:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	cW = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	cX = Fn7352(m, cW, j+8)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		w = cW
		B = cX
		V = aY
		goto aG
	}
	ad = aY
p:
	g5 = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	g6 = Fn7170(m, g5)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	m.G0 = j + 32
	c0 = ha
	goto X
aJ:
	m.StepsLeft = b - 1
	Fn10874(m, x, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn10874(m, C, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	g1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+280)), base.Ui32(int32(1))))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+132))
	if Z == 0 {
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aa = w - g2
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ab = 0
	aV = Z
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(uint32(aV-ab)>>1) + ab
	if uint32(Z) <= uint32(x) {
		goto aJ
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g3+x<<2)))
	if ac != aa {
		goto aN
	}
	cU = 12
	m.StepsLeft = b - 1
	Fn7090(m, j+cU, r+104, x, r+84)
	a = m.M
	b = m.StepsLeft
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if uint32(cU) < uint32(cV) {
		goto k
	}
	if int32(1)<<(uint(cV)%32)&4246 != 0 {
		ad = V
		goto p
	}
	goto k
aH:
	gX = *(*int32)(unsafe.Add(a, uint32(cT)))
	X = 0
	aS = W
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(uint32(aS-X)>>1) + X
	if uint32(W) <= uint32(C) {
		goto aK
	}
	r = *(*int32)(unsafe.Add(a, uint32(gX+C<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gY = base.B2i32(uint32(w) < uint32(Y))
	if gY == 0 {
		goto aP
	}
aQ:
	if uint32(w) < uint32(Y) {
		goto aR
	}
	aT = aS
aS:
	if uint32(w) < uint32(Y) {
		goto aT
	}
	aU = C + 1
aU:
	if aT != aU {
		X = aU
		aS = aT
		goto aO
	}
	goto aI
aP:
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(w) < uint32(Y+gZ) {
		goto aL
	}
	goto aQ
aR:
	aT = C
	goto aS
aT:
	aU = X
	goto aU
aN:
	g4 = base.B2i32(uint32(aa) < uint32(ac))
	if uint32(aa) < uint32(ac) {
		goto aV
	}
	aW = aV
aW:
	if uint32(aa) < uint32(ac) {
		goto aX
	}
	aX = x + 1
aY:
	if aW != aX {
		ab = aX
		aV = aW
		goto aM
	}
	goto k
aV:
	aW = x
	goto aW
aX:
	aX = ab
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if cY == 3 {
		goto aZ
	}
	a0 = aZ & -4
	hc = 0
	hd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0)))))
	if hd&1 == hc {
		D = a0
		goto j
	}
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0)))))
	D = he & -8
	goto j
aC:
	hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)))))
	ae = hg & -8
	goto aD
aE:
	hi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	cZ = hi & -8
	goto aF
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+820))
	c4 = -2
	c5 = l1 * -480352335
	if uint32(c5) <= 1 {
		goto a0
	}
	af = c5 & c4
a1:
	ag = c3
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = *(*int32)(unsafe.Add(a, uint32(hs)+12))
	if f == 0 {
		goto e
	}
	ah = f & -1048576
	ht = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ht != 0 {
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	hu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+8))))
	if hu != 0 {
		goto a3
	}
	c7 = ah - -64
	hz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7+int32(uint32(f)>>6)&16380-256)))))
	c8 = int32(uint32(f) >> 3)
	if int32(uint32(hz)>>(uint(c8)%32))&1 != 0 {
		goto e
	}
	c9 = 1
	da = c8&131071 + c9
	hA = 0
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7+int32(uint32(da)>>3)&32764-256)))))
	if int32(uint32(hB)>>(uint(da)%32))&c9 == hA {
		goto e
	}
	db = 7
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(hC<<2)+uint32(_consts[6])))
	if uint32(db) <= uint32(dc) {
		goto a4
	}
	dd = dc
a5:
	a2 = f | dd
	a3 = 0
	hD = m.G0
	k = hD - 16
	m.G0 = k
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(a3)
	hE = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hE+172)))
	if de != 0 {
		goto a6
	}
	dh = a3
a7:
	a5 = a2 & -1048576
	hF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if hF == 0 {
		goto a8
	}
	hG = *(*int32)(unsafe.Add(a, uint32(a2&-8-8)))
	di = hG & -4
a9:
	hH = *(*int32)(unsafe.Add(a, uint32(di)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	if hI != 1 {
		goto ba
	}
	dk = dh
bb:
	if dk == 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a6 == 0 {
		goto z
	}
	hN = 8
	hO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6)+8))))
	hP = hO - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a6)+8)), uint32(hP))
z:
	m.G0 = k + 16
e:
	y = *(*int32)(unsafe.Add(a, uint32(ag)))
	hQ = *(*int32)(unsafe.Add(a, uint32(y)+220))
	if hQ == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y)+216))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+208)))
	ai = int32(uint32(af) >> (uint(dm) % 32))
	a7 = *(*int32)(unsafe.Add(a, uint32(E+ai<<2)))
	if a7 == 0 {
		goto l
	}
	dn = 32 - dm
	if E != 0 {
		goto bc
	}
	do = 0
bd:
	a8 = E + do<<2
	if af == a7&-2 {
		goto be
	}
bf:
	dp = -1
	dq = int32(int64(dp<<(uint(dn)%32)) ^ int64(dp))
	dr = dq & (ai + 1)
	ds = *(*int32)(unsafe.Add(a, uint32(E+dr<<2)))
	if ds == 0 {
		goto l
	}
	a9 = 2
	aj = dr
	ba = ds
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == ba&-2 {
		goto bh
	}
bi:
	dt = (a9 + aj) & dq
	du = *(*int32)(unsafe.Add(a, uint32(E+dt<<2)))
	if du != 0 {
		a9 = a9 + 1
		aj = dt
		ba = du
		goto bg
	}
l:
	F = c + 4
	bb = y + 232
	hU = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	if hU == 0 {
		goto bj
	}
	G = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+40)))
	dy = 32 - dx
	if G != 0 {
		goto bk
	}
	dz = 0
bl:
	bc = G + dz<<2
	dA = -2
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dB = bd * -480352335
	if uint32(dB) <= 1 {
		goto bm
	}
	ak = dB & dA
bn:
	be = int32(uint32(ak) >> (uint(dx) % 32))
	bf = bc + be<<3
	bg = G + be<<2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		bp = bf
		bq = bg
		goto A
	}
	if ak == bh&-2 {
		goto bo
	}
bp:
	dC = -1
	dD = int32(int64(dC<<(uint(dy)%32)) ^ int64(dC))
	bi = dD & (be + 1)
	dE = bc + bi<<3
	bj = G + bi<<2
	dF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dF == 0 {
		bp = dE
		bq = bj
		goto A
	}
	dG = bi
	bk = 2
	bl = dE
	bm = dF
	dH = bj
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == bm&-2 {
		goto br
	}
bs:
	bn = (dG + bk) & dD
	dI = bc + bn<<3
	bo = G + bn<<2
	dJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dJ != 0 {
		dG = bn
		bk = bk + 1
		bl = dI
		bm = dJ
		dH = bo
		goto bq
	}
	bp = dI
	bq = bo
A:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
q:
	bu = 0
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dT == bu {
		z = bu
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if uint32(h7) < 2 {
		z = bu
		goto r
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	z = h8
r:
	if z != 0 {
		goto bt
	}
bu:
	eA = ag + 8
	if eA != c3+c2<<3 {
		ag = eA
		goto a2
	}
	goto Z
a0:
	af = c4
	goto a1
a3:
	hv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(hv)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, hw, f, hy)
	a = m.M
	b = m.StepsLeft
	goto e
a4:
	dd = db
	goto a5
a6:
	a4 = *(*int32)(unsafe.Add(a, uint32(de)+76))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a4
	if a4 != 0 {
		goto bv
	}
bw:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(dg)
	dh = dg
	goto a7
bv:
	df = 0
	m.StepsLeft = b - 1
	Fn1154(m, a4, 8495374, df, k+8, 31, df)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	dl = 0
	m.StepsLeft = b - 1
	Fn10874(m, dl, dl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	di = a5 + 32
	goto a9
ba:
	dj = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(dj)+3444))
	if hJ == 0 {
		goto bx
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dj)+3440))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	m.StepsLeft = b - 1
	Fn3524(m, hL, a2)
	a = m.M
	b = m.StepsLeft
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	dk = hM
	goto bb
bc:
	do = int32(1) << (uint(dn) % 32)
	goto bd
B:
	if uint32(dw) < 2 {
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(a8+dv<<3)+4))
	z = hT
	goto r
be:
	hR = *(*int32)(unsafe.Add(a, uint32(a8+ai<<3)))
	if hR == l1 {
		dv = ai
		dw = a7
		goto B
	}
	goto bf
bh:
	hS = *(*int32)(unsafe.Add(a, uint32(a8+aj<<3)))
	if hS == l1 {
		dv = aj
		dw = ba
		goto B
	}
	goto bi
bj:
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	goto q
bk:
	dz = int32(1) << (uint(dy) % 32)
	goto bl
bm:
	ak = dA
	goto bn
C:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(F))) = br
	if uint32(dK) < 2 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bs = s & -1048576
	hX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if hX != 0 {
		goto g
	}
	dM = bs - -64
	hY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dM+int32(uint32(s)>>6)&16380-256)))))
	dN = int32(uint32(s) >> 3)
	if int32(uint32(hY)>>(uint(dN)%32))&1 != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+32))
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bt)+8))))
	if hZ != 0 {
		goto by
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if h3 == 1 {
		goto g
	}
	dR = 1
	dS = dN&131071 + dR
	h4 = 0
	h5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dM+int32(uint32(dS)>>3)&32764-256)))))
	if int32(uint32(h5)>>(uint(dS)%32))&dR == h4 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3593(m, s)
	a = m.M
	b = m.StepsLeft
g:
	goto q
bo:
	hV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hV == bd {
		br = bf
		dK = bh
		dL = bg
		goto C
	}
	goto bp
br:
	hW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if hW == bd {
		br = bl
		dK = bm
		dL = dH
		goto C
	}
	goto bs
by:
	h0 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dO = 7
	dP = s & dO
	if dP == dO {
		goto bz
	}
	dQ = dP
bA:
	m.StepsLeft = b - 1
	Fn3508(m, h0, s&-8, dQ)
	a = m.M
	b = m.StepsLeft
	goto q
bz:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1<<2)+uint32(_consts[6])))
	dQ = h2
	goto bA
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if l1 != 0 {
		goto bB
	}
bC:
	gb = *(*int64)(unsafe.Add(a, uint32(z+56)))
	if gb&-4294967296 != -523986010112 {
		goto bD
	}
bE:
	m.StepsLeft = b - 1
	Fn2469(m, z, gd+840, l1)
	a = m.M
	b = m.StepsLeft
	goto bu
bB:
	l = y + 200
	h9 = m.G0
	al = h9 - 16
	m.G0 = al
	ia = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ia == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dU = -2
	bv = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dV = bv * -480352335
	if uint32(dV) <= 1 {
		goto bF
	}
	am = dV & dU
bG:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	bw = int32(uint32(am) >> (uint(dW) % 32))
	dX = H + bw<<2
	bx = *(*int32)(unsafe.Add(a, uint32(dX)))
	if bx == 0 {
		goto c
	}
	dY = 32 - dW
	if H != 0 {
		goto bH
	}
	dZ = 0
bI:
	d0 = H + dZ<<2
	if am == bx&-2 {
		goto bJ
	}
bK:
	d2 = -1
	d3 = int32(int64(d2<<(uint(dY)%32)) ^ int64(d2))
	d4 = d3 & (bw + 1)
	d5 = H + d4<<2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if d6 == 0 {
		goto c
	}
	by = 2
	bz = d4
	bA = d6
	d7 = d5
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == bA&-2 {
		goto bM
	}
bN:
	d9 = (by + bz) & d3
	ea = H + d9<<2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb != 0 {
		by = by + 1
		bz = d9
		bA = eb
		d7 = ea
		goto bL
	}
c:
	m.G0 = al + 16
	goto bC
bF:
	am = dU
	goto bG
bH:
	dZ = int32(1) << (uint(dY) % 32)
	goto bI
D:
	if uint32(ec) < 2 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(ee) | base.I64_extend_i32_u(ed)<<32
	m.StepsLeft = b - 1
	Fn2526(m, l, al+8)
	a = m.M
	b = m.StepsLeft
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	ie = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ie != 0 {
		goto bO
	}
	an = 0
bP:
	if uint32(an) < 5 {
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(int32(uint32(an)>>2)) < uint32(ig) {
		goto c
	}
	m.StepsLeft = b - 1
	ih = Fn2466(m, l, int32(uint32(an)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto c
bJ:
	d1 = d0 + bw<<3
	ib = *(*int32)(unsafe.Add(a, uint32(d1)))
	if ib == bv {
		ec = bx
		ed = dX
		ee = d1
		goto D
	}
	goto bK
bM:
	d8 = d0 + bz<<3
	ic = *(*int32)(unsafe.Add(a, uint32(d8)))
	if ic == bv {
		ec = bA
		ed = d7
		ee = d8
		goto D
	}
	goto bN
bO:
	an = int32(1) << (uint(32-id) % 32)
	goto bP
bD:
	jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(gb))))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(jX)
	n = y + 264
	ii = m.G0
	ao = ii - 16
	m.G0 = ao
	ij = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ij == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ef = -2
	bB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eg = bB * -480352335
	if uint32(eg) <= 1 {
		goto bQ
	}
	ap = eg & ef
bR:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	bC = int32(uint32(ap) >> (uint(eh) % 32))
	ei = I + bC<<2
	bD = *(*int32)(unsafe.Add(a, uint32(ei)))
	if bD == 0 {
		goto d
	}
	ej = 32 - eh
	if I != 0 {
		goto bS
	}
	ek = 0
bT:
	el = I + ek<<2
	if ap == bD&-2 {
		goto bU
	}
bV:
	en = -1
	eo = int32(int64(en<<(uint(ej)%32)) ^ int64(en))
	ep = eo & (bC + 1)
	eq = I + ep<<2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if er == 0 {
		goto d
	}
	bE = 2
	bF = ep
	bG = er
	es = eq
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == bG&-2 {
		goto bX
	}
bY:
	eu = (bE + bF) & eo
	ev = I + eu<<2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew != 0 {
		bE = bE + 1
		bF = eu
		bG = ew
		es = ev
		goto bW
	}
d:
	m.G0 = ao + 16
	goto bE
bQ:
	ap = ef
	goto bR
bS:
	ek = int32(1) << (uint(ej) % 32)
	goto bT
E:
	if uint32(ex) < 2 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = base.I64_extend_i32_u(ez) | base.I64_extend_i32_u(ey)<<32
	m.StepsLeft = b - 1
	Fn2560(m, n, ao+8)
	a = m.M
	b = m.StepsLeft
	im = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	in = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if in != 0 {
		goto bZ
	}
	aq = 0
b0:
	if uint32(aq) < 5 {
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(int32(uint32(aq)>>2)) < uint32(io) {
		goto d
	}
	m.StepsLeft = b - 1
	ip = Fn2497(m, n, int32(uint32(aq)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto d
bU:
	em = el + bC<<3
	ik = *(*int32)(unsafe.Add(a, uint32(em)))
	if ik == bB {
		ex = bD
		ey = ei
		ez = em
		goto E
	}
	goto bV
bX:
	et = el + bF<<3
	il = *(*int32)(unsafe.Add(a, uint32(et)))
	if il == bB {
		ex = bG
		ey = es
		ez = et
		goto E
	}
	goto bY
bZ:
	aq = int32(1) << (uint(32-im) % 32)
	goto b0
b1:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	eF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + eF
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eG = iJ + 840
	iK = m.G0
	e = iK - eF
	m.G0 = e
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+45)))
	if iL&8 == 0 {
		goto F
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if eH == 0 {
		goto b2
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	eJ = eI
	bL = eI + 33
b3:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto F
	}
	iN = m.G1
	eL = iN + 172
	au = bL
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if eM != 0 {
		goto b5
	}
	eN = 0
b6:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+45)))
	if iP&8 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	K = e + 8
	iQ = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(iQ)+1324))
	iR = *(*int32)(unsafe.Add(a, uint32(bM)+52))
	if iR == 0 {
		goto b7
	}
	L = *(*int32)(unsafe.Add(a, uint32(bM)+48))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+40)))
	eP = 32 - eO
	if L != 0 {
		goto b8
	}
	eQ = 0
b9:
	bN = L + eQ<<2
	eR = -2
	bO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	eS = bO * -480352335
	if uint32(eS) <= 1 {
		goto ca
	}
	av = eS & eR
cb:
	bP = int32(uint32(av) >> (uint(eO) % 32))
	bQ = bN + bP<<3
	bR = L + bP<<2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		b0 = bQ
		b1 = bR
		goto G
	}
	if av == bS&-2 {
		goto cc
	}
cd:
	eT = -1
	eU = int32(int64(eT<<(uint(eP)%32)) ^ int64(eT))
	bT = eU & (bP + 1)
	eV = bN + bT<<3
	bU = L + bT<<2
	eW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if eW == 0 {
		b0 = eV
		b1 = bU
		goto G
	}
	eX = bT
	bV = 2
	bW = eV
	bX = eW
	eY = bU
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == bX&-2 {
		goto cf
	}
cg:
	bY = (eX + bV) & eU
	eZ = bN + bY<<3
	bZ = L + bY<<2
	e0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if e0 != 0 {
		eX = bY
		bV = bV + 1
		bW = eZ
		bX = e0
		eY = bZ
		goto ce
	}
	b0 = eZ
	b1 = bZ
G:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
t:
	fa = 16
	fb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fb == 0 {
		b5 = fa
		goto H
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if uint32(i4) < 2 {
		b5 = fa
		goto H
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	b5 = i5 + 16
H:
	i6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	fc = *(*int32)(unsafe.Add(a, uint32(i6+(au-eN)<<2)+16))
	if fc == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	if fd == 0 {
		goto s
	}
	d = fd
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if fg != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ff)+84)) = aw
cj:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aw != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ff)+88)) = fh
cl:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if fj != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = ax
cn:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ax != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = fk
cp:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(fl)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+8))
	m.StepsLeft = b - 1
	i9 = m.T0[i8].(func(*base.Module, int32) int32)(m, fl)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto a
	}
	b7 = d + 12
	ay = o & -1048576
	fm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if fm == 0 {
		goto cq
	}
	N = fm
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b7
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(N)+273)))
	if jj != 1 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(N)+156))
	if b7 == jk {
		goto cs
	}
	h = N + 128
	jl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jl == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fp = -2
	ca = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fq = ca * -480352335
	if uint32(fq) <= 1 {
		goto ct
	}
	az = fq & fp
cu:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	fs = int32(uint32(az) >> (uint(fr) % 32))
	ft = fs << 2
	fu = O + ft
	cb = *(*int32)(unsafe.Add(a, uint32(fu)))
	if cb == 0 {
		goto a
	}
	fv = 32 - fr
	if O != 0 {
		goto cv
	}
	fw = 0
cw:
	fx = O + fw<<2
	if az == cb&-2 {
		goto cx
	}
cy:
	fy = -1
	fz = int32(int64(fy<<(uint(fv)%32)) ^ int64(fy))
	fA = fz & (fs + 1)
	fB = O + fA<<2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC == 0 {
		goto a
	}
	cc = 2
	cd = fC
	ce = fA
	fD = fB
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == cd&-2 {
		goto cA
	}
cB:
	fE = (cc + ce) & fz
	fF = O + fE<<2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != 0 {
		cc = cc + 1
		cd = fG
		ce = fE
		fD = fF
		goto cz
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == 0 {
		goto b
	}
	ch = d + 4
	aB = p & -1048576
	fK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if fK == 0 {
		goto cC
	}
	P = fK
cD:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ch
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+273)))
	if jC != 1 {
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(P)+156))
	if ch == jD {
		goto cE
	}
	i = P + 128
	jE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if jE == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fN = -2
	ck = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fO = ck * -480352335
	if uint32(fO) <= 1 {
		goto cF
	}
	aC = fO & fN
cG:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fQ = int32(uint32(aC) >> (uint(fP) % 32))
	fR = fQ << 2
	fS = Q + fR
	cl = *(*int32)(unsafe.Add(a, uint32(fS)))
	if cl == 0 {
		goto b
	}
	fT = 32 - fP
	if Q != 0 {
		goto cH
	}
	fU = 0
cI:
	fV = Q + fU<<2
	if aC == cl&-2 {
		goto cJ
	}
cK:
	fW = -1
	fX = int32(int64(fW<<(uint(fT)%32)) ^ int64(fW))
	fY = fX & (fQ + 1)
	fZ = Q + fY<<2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if f0 == 0 {
		goto b
	}
	cm = 2
	cn = f0
	co = fY
	f1 = fZ
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == cn&-2 {
		goto cM
	}
cN:
	f2 = (cm + co) & fX
	f3 = Q + f2<<2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if f4 != 0 {
		cm = cm + 1
		cn = f4
		co = f2
		f1 = f3
		goto cL
	}
b:
	f8 = i9 & -1048576
	jM = *(*int32)(unsafe.Add(a, uint32(f8)))
	if jM == 0 {
		goto cO
	}
cP:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if jQ == 0 {
		goto cQ
	}
cR:
	if fe != 0 {
		d = fe
		goto ch
	}
s:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(jT<<3)+uint32(_consts[11]))))
	ga = au + jU
	if eK+bL != ga {
		au = ga
		goto b4
	}
F:
	m.G0 = e + 16
	jV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jW
	goto o
aa:
	eE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+40)))
	if iH&1 == 0 {
		goto o
	}
	g = eE
	goto m
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+60))
	bH = ar & 3
	if 2 <= uint32(bH) {
		goto cS
	}
	bJ = ar & -4
	iv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)))))
	if iv&1 != 0 {
		goto cT
	}
	as = bJ
cU:
	ix = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	if ix&1 != 0 {
		goto cV
	}
	eB = as
cW:
	iz = *(*int32)(unsafe.Add(a, uint32(eB+32)))
	bK = iz
I:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+40)))
	if iA&1 == 0 {
		goto o
	}
	J = ar & -4
	iB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	eC = iB & 1
	if bH == 2 {
		goto cX
	}
	if eC != 0 {
		goto cY
	}
	at = J
cZ:
	iE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	if iE&1 != 0 {
		goto c0
	}
	eD = at
c1:
	iG = *(*int32)(unsafe.Add(a, uint32(eD+32)))
	g = iG
	goto m
cS:
	if bH == 3 {
		goto b1
	}
	bI = ar & -4
	is = 0
	it = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI)))))
	if it&1 == is {
		bK = bI
		goto I
	}
	iu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI)))))
	bK = iu & -8
	goto I
cT:
	iw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)))))
	as = iw & -8
	goto cU
cV:
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	eB = iy & -8
	goto cW
cX:
	if eC == 0 {
		g = J
		goto m
	}
	iC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	g = iC & -8
	goto m
cY:
	iD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	at = iD & -8
	goto cZ
c0:
	iF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	eD = iF & -8
	goto c1
b2:
	iM = *(*int32)(unsafe.Add(a, 8))
	eJ = iM
	bL = 0
	goto b3
b5:
	iO = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	eN = iO + 33
	goto b6
b7:
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	goto t
b8:
	eQ = int32(1) << (uint(eP) % 32)
	goto b9
ca:
	av = eR
	goto cb
J:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if uint32(e1) < 2 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = t & -1048576
	iU = *(*int32)(unsafe.Add(a, uint32(b3)))
	if iU != 0 {
		goto h
	}
	e3 = b3 - -64
	iV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e3+int32(uint32(t)>>6)&16380-256)))))
	e4 = int32(uint32(t) >> 3)
	if int32(uint32(iV)>>(uint(e4)%32))&1 != 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+32))
	iW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)+8))))
	if iW != 0 {
		goto c2
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if i0 == 1 {
		goto h
	}
	e8 = 1
	e9 = e4&131071 + e8
	i1 = 0
	i2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e3+int32(uint32(e9)>>3)&32764-256)))))
	if int32(uint32(i2)>>(uint(e9)%32))&e8 == i1 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3593(m, t)
	a = m.M
	b = m.StepsLeft
h:
	goto t
cc:
	iS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if iS == bO {
		b2 = bQ
		e1 = bS
		e2 = bR
		goto J
	}
	goto cd
cf:
	iT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if iT == bO {
		b2 = bW
		e1 = bX
		e2 = eY
		goto J
	}
	goto cg
c2:
	iX = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	e5 = 7
	e6 = t & e5
	if e6 == e5 {
		goto c3
	}
	e7 = e6
c4:
	m.StepsLeft = b - 1
	Fn3508(m, iX, t&-8, e7)
	a = m.M
	b = m.StepsLeft
	goto t
c3:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY<<2)+uint32(_consts[6])))
	e7 = iZ
	goto c4
ci:
	*(*int32)(unsafe.Add(a, uint32(fg)+16)) = aw
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = fh
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(fj)+24)) = ax
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = fk
	goto cp
cq:
	b8 = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	ja = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)+8))))
	if ja == 0 {
		goto a
	}
	jb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(jb)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		b9 = o
		goto K
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+16)))
	if jc == 1 {
		goto c5
	}
c6:
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, jg, o, ji)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fn == 0 {
		goto a
	}
	b9 = fn
K:
	fo = *(*int32)(unsafe.Add(a, uint32(b9&-1048576)))
	if fo == 0 {
		goto a
	}
	N = fo
	goto cr
c5:
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+68))
	jf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if je != jf {
		b9 = o
		goto K
	}
	goto c6
cs:
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = 0
	goto a
ct:
	az = fp
	goto cu
cv:
	fw = int32(1) << (uint(fv) % 32)
	goto cw
L:
	if uint32(cf) < 2 {
		goto a
	}
	if cf&1 != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
c8:
	jp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fI = 1
	fJ = jp - fI
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fJ
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	jr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jr != 0 {
		goto c9
	}
	aA = 0
da:
	if base.B2i32(uint32(aA) < 5)|base.B2i32(uint32(int32(uint32(aA)>>2)) < uint32(fJ)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	js = Fn1135(m, h, int32(uint32(aA)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
cx:
	jm = *(*int32)(unsafe.Add(a, uint32(ft+fx)))
	if jm == ca {
		cf = cb
		cg = fu
		goto L
	}
	goto cy
cA:
	jn = *(*int32)(unsafe.Add(a, uint32(fx+ce<<2)))
	if jn == ca {
		cf = cd
		cg = fD
		goto L
	}
	goto cB
c7:
	fH = 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = fH
	jo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = jo + fH
	goto c8
c9:
	aA = fI << (uint(32-jq) % 32)
	goto da
cC:
	ci = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	jt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)+8))))
	if jt == 0 {
		goto b
	}
	ju = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(ju)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		cj = p
		goto M
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+16)))
	if jv == 1 {
		goto db
	}
dc:
	jz = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, jz, p, jB)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if fL == 0 {
		goto b
	}
	cj = fL
M:
	fM = *(*int32)(unsafe.Add(a, uint32(cj&-1048576)))
	if fM == 0 {
		goto b
	}
	P = fM
	goto cD
db:
	jw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+68))
	jy = *(*int32)(unsafe.Add(a, uint32(eL)))
	if jx != jy {
		cj = p
		goto M
	}
	goto dc
cE:
	*(*int32)(unsafe.Add(a, uint32(P)+156)) = 0
	goto b
cF:
	aC = fN
	goto cG
cH:
	fU = int32(1) << (uint(fT) % 32)
	goto cI
N:
	if uint32(cp) < 2 {
		goto b
	}
	if cp&1 != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
de:
	jI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f6 = 1
	f7 = jI - f6
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f7
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	jK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jK != 0 {
		goto df
	}
	aD = 0
dg:
	if base.B2i32(uint32(aD) < 5)|base.B2i32(uint32(int32(uint32(aD)>>2)) < uint32(f7)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	jL = Fn1135(m, i, int32(uint32(aD)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
cJ:
	jF = *(*int32)(unsafe.Add(a, uint32(fR+fV)))
	if jF == ck {
		cp = cl
		cq = fS
		goto N
	}
	goto cK
cM:
	jG = *(*int32)(unsafe.Add(a, uint32(fV+co<<2)))
	if jG == ck {
		cp = cn
		cq = f1
		goto N
	}
	goto cN
dd:
	f5 = 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = f5
	jH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = jH + f5
	goto de
df:
	aD = f6 << (uint(32-jJ) % 32)
	goto dg
cO:
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+32))
	jN = *(*int32)(unsafe.Add(a, uint32(eG)+16))
	if jN == 5 {
		goto dh
	}
di:
	jP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f9)+48)), base.Ui32(int32(32))))
	goto cP
dh:
	jO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f9)+56)), base.Ui32(int32(32))))
	goto di
cQ:
	jR = *(*int32)(unsafe.Add(a, uint32(b6)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+16))
	m.StepsLeft = b - 1
	m.T0[jS].(func(*base.Module, int32, int32))(m, b6, eG)
	a = m.M
	b = m.StepsLeft
	goto cR
}
func Fn2504(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cF, c, cG, S, cH, cI, T, cJ, cK, aP, s, aQ, aR, aS, cL, cM int32
	var cN, U, V, cO, cP, cQ, cR, cS, cT, cU, t, cV, q, h, A, cW int32
	var W, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, X, Y, c7, u, c8 int32
	var c9, da, aT, db, dc, dd, de, df, Z, aU, aV, dg, dh, di, aW, aX int32
	var dj, dk, dl, dm, aY, aZ, d, dn, B, a0, do, i, C, dp, a1, dq int32
	var dr, ds, dt, du, a2, dv, a3, a4, a5, dw, dx, a6, dy, a7, a8, aa int32
	var ab, dz, j, dA, a9, ac, ba, bb, bc, ad, dB, dC, bd, dD, dE, be int32
	var dF, dG, dH, dI, bf, ae, dJ, dK, dL, bg, bh, D, bi, dM, dN, bj int32
	var dO, dP, dQ, dR, E, dS, f, bk, af, ag, bl, dT, k, F, bm, dU int32
	var dV, dW, dX, dY, bn, dZ, bo, bp, bq, d0, d1, br, d2, bs, bt, ah int32
	var d3, bu, v, d4, d5, d6, bv, d7, bw, d8, ai, aj, bx, by, r, ak int32
	var d9, ea, al, G, bz, eb, H, bA, I, bB, J, am, bC, ec, ed, an int32
	var ee, bD, ef, eg, bE, bF, bG, eh, ei, n, ej, ek, w, bH, ao, el int32
	var ap, em, aq, en, K, x, bI, o, ar, eo, e, ep, bJ, eq, bK, bL int32
	var bM, L, bN, bO, bP, y, bQ, bR, as, bS, bT, er, es, et, bU, bV int32
	var eu, bW, bX, bY, bZ, at, b0, b1, au, av, b2, b3, b4, aw, b5, b6 int32
	var ev, ew, ex, b7, b8, N, ey, b9, ca, p, ez, ax, eA, eB, cb, eC int32
	var eD, eE, eF, O, eG, g, cc, ay, az, cd, eH, l, P, ce, eI, eJ int32
	var eK, eL, eM, cf, eN, cg, ch, ci, eO, eP, cj, eQ, ck, cl, aA, eR int32
	var cm, z, eS, eT, eU, cn, co, cp, aB, eV, eW, eX, Q, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, cq, R, aC, e6, cr, e7, e8, e9, cs, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, aD, fp, aE int32
	var ct, aF, fq, aG, cu, aH, fr, aI, cv, aJ, fs, aK, cw, ft, fu, cx int32
	var aL, fv, aM, cy, aN, fw, aO, cz int32
	var cA, cB, cC, fx, fy, fz, cD, fA, fB, fC, fD, fE, cE int64
	_, _, _ = dJ, fe, fo
	cF = m.G0
	c = cF - 160
	m.G0 = c
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	T = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+832)))
	if cJ&1 == 0 {
		goto x
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | 1
	aW = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	aX = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aY = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+824))
	if aZ != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	eh = *(*int32)(unsafe.Add(a, uint32(bG)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+32))
	m.StepsLeft = b - 1
	n = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, bG, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = n
	if n == 0 {
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ej != 0 {
		goto A
	}
B:
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.StepsLeft = b - 1
	fe = m.T0[fd].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8637672
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	cx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cx == aW {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 160
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aL = l0 + 1104
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aL == fv {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aN = l0 + 1128
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aN == fw {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aH = l0 + 1104
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aH == fr {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aJ = l0 + 1128
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aJ == fs {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto o
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aD = l0 + 1104
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aD == fp {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aF = l0 + 1128
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aF == fq {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto o
q:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+116))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	m.StepsLeft = b - 1
	fo = m.T0[fn].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto n
P:
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = base.I64_extend_i32_u(Z) | -489626271744
	m.StepsLeft = b - 1
	ff = Fn1173(m, l0, c+8, c+112)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(c)+140))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	if ff == 0 {
		goto p
	}
	goto a
Q:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+836)))
	if cK != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(S+40)))
	if base.B2i32(cA&-4294967296 != -523986010112)&base.B2i32(cA&4294967295 != 0) != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(S+24)))
	if cB&-4294967296 == -523986010112 {
		goto Q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cB))+60))
	if aP == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(aP)))
	if s == 0 {
		goto a
	}
	aQ = 1025
	m.StepsLeft = b - 1
	aR = Fn1010(m, s, 0, aQ)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto R
	}
	aS = aQ
S:
	if 1024 < uint32(aS) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(T)+72))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+56)))
	U = *(*int32)(unsafe.Add(a, uint32(cN)+852))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if U != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	V = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	if V == 0 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = V
	cU = *(*int32)(unsafe.Add(a, uint32(cT+56)))
	t = cU + 852
	cV = m.G0
	q = cV - 16
	m.G0 = q
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if h == 0 {
		goto h
	}
	A = h & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if cW != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(A)+32))
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if cX == 0 {
		goto h
	}
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(cY)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto h
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if cZ == 1 {
		goto V
	}
W:
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, c4, h, c6)
	a = m.M
	b = m.StepsLeft
h:
	X = *(*int32)(unsafe.Add(a, uint32(c+140)))
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	if X == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X&-1048576)))
	if Y == 0 {
		goto r
	}
	if h != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = t
	m.StepsLeft = b - 1
	Fn1422(m, Y, Y+128, q+8, 20)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = q + 16
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = da
Z:
	db = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(db-4)))
	if 100 <= uint32(dc) {
		goto aa
	}
	m.StepsLeft = b - 1
	df = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Z = Fn6724(m, l0, s, df)
	a = m.M
	b = m.StepsLeft
	aU = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = Z
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aV
	if Z != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
U:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	goto p
R:
	aS = aR - s
	goto S
T:
	aT = U
	goto Z
V:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+68))
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+172)))
	if c1 != c3 {
		goto h
	}
	goto W
r:
	if h == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if c8 != 1 {
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+156))
	if t == c9 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1413(m, u+128, q+12)
	a = m.M
	b = m.StepsLeft
	goto d
X:
	c7 = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if c7 != 0 {
		goto d
	}
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = 0
	goto d
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	goto a
y:
	d = c + 16
	dn = *(*int32)(unsafe.Add(a, uint32(aY)+820))
	B = dn
	a0 = aZ << 3
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	i = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if i == 0 {
		goto e
	}
	C = i & -1048576
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if dp != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+8))))
	if dq != 0 {
		goto ad
	}
	a2 = C - -64
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2+int32(uint32(i)>>6)&16380-256)))))
	a3 = int32(uint32(i) >> 3)
	if int32(uint32(dv)>>(uint(a3)%32))&1 != 0 {
		goto e
	}
	a4 = 1
	a5 = a3&131071 + a4
	dw = 0
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2+int32(uint32(a5)>>3)&32764-256)))))
	if int32(uint32(dx)>>(uint(a5)%32))&a4 == dw {
		goto e
	}
	a6 = 7
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(dy<<2)+uint32(_consts[6])))
	if uint32(a6) <= uint32(a7) {
		goto ae
	}
	a8 = a7
af:
	aa = i | a8
	ab = 0
	dz = m.G0
	j = dz - 16
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ab)
	dA = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dA+172)))
	if a9 != 0 {
		goto ag
	}
	bc = ab
ah:
	ad = aa & -1048576
	dB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dB == 0 {
		goto ai
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aa&-8-8)))
	bd = dC & -4
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(bd)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	if dE != 1 {
		goto ak
	}
	bf = bc
al:
	if bf == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ae == 0 {
		goto s
	}
	dJ = 8
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	dL = dK - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+8)), uint32(dL))
s:
	m.G0 = j + 16
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	if bh != D {
		goto am
	}
	bi = 0
an:
	if bi != 0 {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cC = *(*int64)(unsafe.Add(a, uint32(dM+96)))
	if base.B2i32(cC&-4294967296 == -523986010112)|base.B2i32(cC&4294967295 == 0) != 0 {
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bj = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	E = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	dS = m.G0
	f = dS - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	if E == 0 {
		goto b
	}
	bk = E & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(bk)))
	if af != 0 {
		goto ao
	}
	k = E
	F = bk
ap:
	bm = *(*int32)(unsafe.Add(a, uint32(F)+32))
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)+8))))
	if dU != 0 {
		goto aq
	}
	bn = F - -64
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn+int32(uint32(k)>>6)&16380-256)))))
	bo = int32(uint32(k) >> 3)
	if int32(uint32(dZ)>>(uint(bo)%32))&1 != 0 {
		goto b
	}
	bp = 1
	bq = bo&131071 + bp
	d0 = 0
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn+int32(uint32(bq)>>3)&32764-256)))))
	if int32(uint32(d1)>>(uint(bq)%32))&bp == d0 {
		goto b
	}
	br = 7
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(d2<<2)+uint32(_consts[6])))
	if uint32(br) <= uint32(bs) {
		goto ar
	}
	bt = bs
as:
	m.StepsLeft = b - 1
	Fn3593(m, k|bt)
	a = m.M
	b = m.StepsLeft
b:
	ah = f + 4
	m.StepsLeft = b - 1
	d3 = Fn2477(m, D+16, ah)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bu == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(bu&-1048576)))
	if v == 0 {
		goto j
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	if d4 != 1 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if ah == d5 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1413(m, v+128, f+12)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = f + 16
	if d3 == 0 {
		goto i
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+40)))
	if d6&8 != 0 {
		goto i
	}
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(D)+12)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bv == d7 {
		goto au
	}
	bD = bv
av:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ef+bD<<3))) = fx | -498216206336
	eg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eg + 1
i:
	bE = 8
	bF = a0 - bE
	if bF != 0 {
		B = B + bE
		a0 = bF
		goto ac
	}
	goto z
ad:
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(dr)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	du = *(*int32)(unsafe.Add(a, uint32(dt<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, ds, i, du)
	a = m.M
	b = m.StepsLeft
	goto e
ae:
	a8 = a6
	goto af
ag:
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	if ac != 0 {
		goto aw
	}
ax:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(bb)
	bc = bb
	goto ah
aw:
	ba = 0
	m.StepsLeft = b - 1
	Fn1154(m, ac, 8495374, ba, j+8, 31, ba)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	bg = 0
	m.StepsLeft = b - 1
	Fn10874(m, bg, bg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bd = ad + 32
	goto aj
ak:
	be = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(be)+3444))
	if dF == 0 {
		goto ay
	}
	dG = *(*int32)(unsafe.Add(a, uint32(be)+3440))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.StepsLeft = b - 1
	Fn3524(m, dH, aa)
	a = m.M
	b = m.StepsLeft
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bf = dI
	goto al
am:
	bi = bh
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 4
	m.StepsLeft = b - 1
	Fn1422(m, af, af+128, f+8, 20)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag == 0 {
		goto b
	}
	bl = ag & -1048576
	dT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if dT != 0 {
		goto b
	}
	k = ag
	F = bl
	goto ap
aq:
	dV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(dV)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, dW, k, dY)
	a = m.M
	b = m.StepsLeft
	goto b
ar:
	bt = br
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 0
	goto j
au:
	bw = c + 40
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d8 == bw {
		al = 16
		goto az
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 0 {
		goto aA
	}
	if 134217727 < uint32(ai) {
		r = 0
		goto t
	}
	aj = 1
	bx = ai << (uint(aj) % 32)
	by = bx << 3
	r = base.B2i32(7 < uint32(aj<<(uint(0-base.I32_clz(by-aj))%32)-by)) | bx
t:
	if r == 0 {
		goto aB
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ea != bw {
		goto aC
	}
	al = r
az:
	m.StepsLeft = b - 1
	G = Fn163(m, d, al)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto aD
	}
aE:
	an = base.B2i32(G != 0)
u:
	if an == 0 {
		goto G
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = ee
	goto av
aC:
	m.StepsLeft = b - 1
	I = Fn163(m, d, r)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto aF
	}
aG:
	an = base.B2i32(I != 0)
	goto u
aA:
	r = 1
	goto t
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&1 != 0 {
		goto aH
	}
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+74)) = uint8(d9)
aI:
	an = 0
	goto u
aH:
	m.StepsLeft = b - 1
	Fn6732(m, ak&-2)
	a = m.M
	b = m.StepsLeft
	goto aI
aD:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = H + bz
	if !(uint32(bA) < uint32(bz+eb<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
		goto aE
	}
	fy = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(H+G))) = fy
	H = H + 8
	goto aJ
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = 0
	am = bB
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = J + bB
	ec = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(bC) < uint32(am+ec<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, am)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
		goto aG
	}
	fz = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(J+I))) = fz
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = J + 8
	am = ed
	goto aK
A:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = ek + 72
	bH = 152
	ao = l0 + bH
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = el
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(ap)))
	cD = *(*int64)(unsafe.Add(a, uint32(em+72)))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ao
	en = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = en
	K = base.I32_wrap_i64(cD)
	if cD&-4294967296 != -523986010112 {
		goto aM
	}
	x = aq
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = x
	bI = 16
	o = K + bI
	ar = 0
	eo = m.G0
	e = eo - bI
	m.G0 = e
	ep = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ep == ar {
		ax = ar
		goto v
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bJ != 0 {
		goto aO
	}
	L = -2
aP:
	bN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	bP = int32(uint32(L) >> (uint(bO) % 32))
	y = bN + bP<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if bQ == 0 {
		p = y
		goto f
	}
	if bQ&-2 != L {
		goto l
	}
	if bN != 0 {
		goto aQ
	}
	bR = 0
aR:
	as = *(*int32)(unsafe.Add(a, uint32(y+bR<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == bS {
		p = y
		goto f
	}
	bT = 0
	if base.B2i32(as == bT)|base.B2i32(bS == bT) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	er = Fn1424(m, as, e)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto l
	}
	fB = *(*int64)(unsafe.Add(a, uint32(e)))
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	et = Fn1423(m, es, e+8)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto aS
	}
	fC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if fB == fC {
		p = y
		goto f
	}
l:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bV = -1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	bW = 32 - eu
	bX = int32(int64(bV<<(uint(bW)%32)) ^ int64(bV))
	bY = bX & (bP + 1)
	bZ = bY << 2
	at = bU + bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if b0 == 0 {
		p = at
		goto f
	}
	b1 = 2
	au = b1
	av = at
	b2 = b0
	b3 = bU + int32(1)<<(uint(bW)%32)<<(uint(b1)%32) + bZ
	b4 = bY
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2&-2 != L {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if aw == b5 {
		p = av
		goto f
	}
	b6 = 0
	if base.B2i32(aw == b6)|base.B2i32(b5 == b6) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ev = Fn1424(m, aw, e)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		goto m
	}
	fD = *(*int64)(unsafe.Add(a, uint32(e)))
	ew = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	ex = Fn1423(m, ew, e+8)
	a = m.M
	b = m.StepsLeft
	if ex == 0 {
		goto aU
	}
	fE = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if fD == fE {
		p = av
		goto f
	}
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b8 = (au + b4) & bX
	N = b7 + b8<<2
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if b7 != 0 {
		goto aV
	}
	b9 = 0
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if ca != 0 {
		au = au + 1
		av = N
		b2 = ca
		b3 = N + b9<<2
		b4 = b8
		goto aT
	}
	p = N
f:
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = base.B2i32(1 < uint32(ez))
v:
	m.G0 = e + 16
	if ax == 0 {
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cE = *(*int64)(unsafe.Add(a, uint32(eA+96)))
	if base.B2i32(cE&-4294967296 == -523986010112)|base.B2i32(cE&4294967295 == 0) != 0 {
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cb = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	O = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	eG = m.G0
	g = eG - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	if O == 0 {
		goto c
	}
	cc = O & -1048576
	ay = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ay != 0 {
		goto aX
	}
	l = O
	P = cc
aY:
	ce = *(*int32)(unsafe.Add(a, uint32(P)+32))
	eI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ce)+8))))
	if eI != 0 {
		goto aZ
	}
	cf = P - -64
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf+int32(uint32(l)>>6)&16380-256)))))
	cg = int32(uint32(l) >> 3)
	if int32(uint32(eN)>>(uint(cg)%32))&1 != 0 {
		goto c
	}
	ch = 1
	ci = cg&131071 + ch
	eO = 0
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf+int32(uint32(ci)>>3)&32764-256)))))
	if int32(uint32(eP)>>(uint(ci)%32))&ch == eO {
		goto c
	}
	cj = 7
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(eQ<<2)+uint32(_consts[6])))
	if uint32(cj) <= uint32(ck) {
		goto a0
	}
	cl = ck
a1:
	m.StepsLeft = b - 1
	Fn3593(m, l|cl)
	a = m.M
	b = m.StepsLeft
c:
	aA = g + 4
	m.StepsLeft = b - 1
	eR = Fn2477(m, K+16, aA)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cm == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(cm&-1048576)))
	if z == 0 {
		goto k
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA
	if eS != 1 {
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if aA == eT {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn1413(m, z+128, g+12)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = g + 16
	if eR == 0 {
		goto g
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+40)))
	if eU&8 != 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	co = 0
	if base.B2i32(cn == co)|base.B2i32(cn == x) == co {
		goto a3
	}
	cp = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	Q = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+792))
	*(*int32)(unsafe.Add(a, uint32(Q)+792)) = eY + cp
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Q
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 144
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25395932
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = e1
	m.StepsLeft = b - 1
	e3 = Fn2501(m, K, l0, c+bH)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	if e3 != 0 {
		R = cp
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(cq < 2)|base.B2i32(cq == 3) != 0 {
		R = 0
		goto w
	}
	m.StepsLeft = b - 1
	Fn2480(m, l0)
	a = m.M
	b = m.StepsLeft
	R = 1
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aB
	if aB != 0 {
		goto a4
	}
	cr = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cr
	if aC != 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1990(m, c+132)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto q
	}
g:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	cs = ap + 8
	fa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cs != fa+fb<<3 {
		ap = cs
		goto aL
	}
	goto B
aM:
	x = K
	goto aN
aU:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	eq = Fn1424(m, bJ, e+8)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		ax = ar
		goto v
	}
	bK = -2
	fA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bL = base.I32_wrap_i64(fA) * -1640531527
	if uint32(bL) <= 1 {
		goto a7
	}
	bM = bL & bK
a8:
	L = bM
	goto aP
a7:
	bM = bK
	goto a8
aQ:
	bR = int32(1) << (uint(32-bO) % 32)
	goto aR
aV:
	b9 = int32(1) << (uint(32-ey) % 32)
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 4
	m.StepsLeft = b - 1
	Fn1422(m, ay, ay+128, g+8, 20)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if az == 0 {
		goto c
	}
	cd = az & -1048576
	eH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if eH != 0 {
		goto c
	}
	l = az
	P = cd
	goto aY
aZ:
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(eJ)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, eK, l, eM)
	a = m.M
	b = m.StepsLeft
	goto c
a0:
	cl = cj
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 0
	goto k
a3:
	m.StepsLeft = b - 1
	Fn1990(m, c+132)
	a = m.M
	b = m.StepsLeft
	goto g
a4:
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cr = e6
	goto a5
a6:
	e7 = *(*int32)(unsafe.Add(a, uint32(aC)+792))
	*(*int32)(unsafe.Add(a, uint32(aC)+792)) = e7 - 1
	m.StepsLeft = b - 1
	Fn1990(m, c+132)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto g
	}
	goto q
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aE + 3936
	ct = *(*int32)(unsafe.Add(a, uint32(aE)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ct
	*(*int32)(unsafe.Add(a, uint32(ct))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+3940)) = aD
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aG + 3816
	cu = *(*int32)(unsafe.Add(a, uint32(aG)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cu
	*(*int32)(unsafe.Add(a, uint32(cu))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+3820)) = aF
	goto O
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aI + 3936
	cv = *(*int32)(unsafe.Add(a, uint32(aI)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cv
	*(*int32)(unsafe.Add(a, uint32(cv))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+3940)) = aH
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aK + 3816
	cw = *(*int32)(unsafe.Add(a, uint32(aK)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+3820)) = aJ
	goto K
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aM + 3936
	cy = *(*int32)(unsafe.Add(a, uint32(aM)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cy
	*(*int32)(unsafe.Add(a, uint32(cy))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+3940)) = aL
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aO + 3816
	cz = *(*int32)(unsafe.Add(a, uint32(aO)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cz
	*(*int32)(unsafe.Add(a, uint32(cz))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+3820)) = aN
	goto F
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cU, c, g, L, cV, cW, N, au, av, aw, cX, cY, ax, cZ, c0, j int32
	var c1, c2, c3, x, h, u, i, y, c4, z, c5, A, c6, O, c7, P int32
	var bK, Q, ay, bL, bM, R, az, c8, aA, S, aB, aC, v, bN, c9, da int32
	var bO, aD, bP, bQ, bR, bS, bT, db, dc, bU, bV, aE, dd, T, de, bW int32
	var aF, df, U, dg, dh, V, aG, aH, aI, di, dj, aJ, dk, dl, d, dm int32
	var dn, do, bX, dp, B, aK, dq, bY, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, aL, dA, dB, aM, dC, dD, dE, aN, bZ, aO, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, aP, dO, dP, C, W, b0, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, aQ, d1, b1, b2, d2, n, d3, X, d4, d5, Y int32
	var aR, aS, aT, d6, d7, aU, d8, d9, o, ea, aV, eb, ec, ed, Z, b3 int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, aW, ep, D, aa, eq int32
	var er, ab, aX, aY, aZ, es, et, a0, eu, ev, p, ew, ex, ey, ac, ez int32
	var eA, ad, a1, a2, a3, eB, eC, a4, eD, eE, f, eF, eG, eH, ae, eI int32
	var eJ, af, a5, a6, a7, eK, eL, a8, eM, eN, q, eO, b4, eP, eQ, eR int32
	var ag, b5, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, a9, e3, b6 int32
	var ah, e4, e5, ai, ba, bb, bc, e6, e7, bd, e8, e9, r, fa, aj, fb int32
	var fc, fd, fe, ak, ff, fg, al, be, bf, bg, fh, fi, bh, fj, fk, k int32
	var fl, fm, fn, fo, bi, bj, fp, am, fq, fr, an, bk, bl, bm, fs, ft int32
	var bn, fu, fv, s, fw, fx, fy, w, fz, fA, fB, b7, b8, b9, ca, cb int32
	var fC, fD, cc, bo, E, bp, cd, fE, bq, F, fF, fG, G, ce, br, cf int32
	var cg, ch, ci, cj, fH, ck, cl, cm, cn, bs, bt, co, cp, fI, cq, cr int32
	var bu, cs, fJ, fK, fL, fM, fN, fO, ct, cu, cv, cw, bv, fP, ao, H int32
	var bw, fQ, bx, ap, fR, fS, I, cx, by, cy, cz, cA, cB, cC, fT, cD int32
	var cE, cF, cG, bz, bA, cH, cI, fU, cJ, cK, bB, cL, fV, fW, fX, fY int32
	var fZ, cM, cN, cO, cP, bC, f0, aq, f1, cQ, f2, bD, f3, J, f4, f5 int32
	var f6, ar, f7, f8, as, bE, bF, bG, f9, ga, bH, gb, gc, l, gd, ge int32
	var gf, t, gg, cR, K, gh, gi, gj, e, gk, at, gl int32
	var bI, cS, bJ, gm, gn, gp, gq, gr, gs, gt, cT, gu, gv, gw, gx, gy int64
	var gz, gA int64
	_ = c8
	cU = m.G0
	c = cU - 80
	m.G0 = c
	g = l0 + 920
	L = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(cV) <= 31 {
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(N)+4))
	av = (0-au)&7 + au
	aw = av + 32
	cX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(cX) < uint32(aw))|base.B2i32(uint32(aw) < uint32(au)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aw
	if av != 0 {
		j = av
		goto l
	}
k:
	m.StepsLeft = b - 1
	cY = Fn2611(m, L, 32)
	a = m.M
	b = m.StepsLeft
	ax = cY
S:
	if ax != 0 {
		j = ax
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cZ)+73)) = uint8(c0)
	e = 0
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
T:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gk = m.G0
	at = gk - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(at))) = v
	m.StepsLeft = b - 1
	gl = Fn10873(m, 8584077, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = gl
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c1 = 1096
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	c3 = c2 & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(c3)
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cS
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 16
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cS
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = j
	x = l0 + 88
	h = base.I32_wrap_i64(bI)
	u = *(*int32)(unsafe.Add(a, uint32(x)+532))
	i = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(u) < uint32(i) {
		goto V
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	cW = Fn2612(m, L, 32)
	a = m.M
	b = m.StepsLeft
	ax = cW
	goto S
m:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bN) <= uint32(v) {
		goto U
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	da = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	bO = *(*int32)(unsafe.Add(a, uint32(da+v<<2)))
	m.StepsLeft = b - 1
	aD = Fn3281(m, l0+24, v, h, bO, h-bO, l0+1040)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto W
	}
	bS = 1073741823
	if uint32(aD-bS) < 3221225472 {
		aE = bS
		goto n
	}
	bT = 1073741823
	db = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+52))
	bU = dc + aD
	if uint32(bT) <= uint32(bU) {
		goto X
	}
	bV = bU
Y:
	aE = bV
n:
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = c9 + v
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = h
	if l2 != 0 {
		goto Z
	}
	bW = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(l4)+72)) = uint16(bW)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+92)))
	if df == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+96)) = aF + 60
	U = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dg = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if uint32(dg) <= 31 {
		goto ab
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aH = (0-aG)&7 + aG
	aI = aH + 32
	di = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if base.B2i32(uint32(di) < uint32(aI))|base.B2i32(uint32(aI) < uint32(aG)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aI
	if aH != 0 {
		d = aH
		goto p
	}
o:
	m.StepsLeft = b - 1
	dj = Fn2611(m, U, 32)
	a = m.M
	b = m.StepsLeft
	aJ = dj
ac:
	if aJ != 0 {
		d = aJ
		goto p
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(dk)+73)) = uint8(dl)
	e = 0
	goto a
ad:
	m.StepsLeft = b - 1
	Fn10874(m, R, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn10874(m, O, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn10874(m, A, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn10874(m, z, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(y+u<<2)))
	if uint32(c4) <= uint32(h) {
		goto ah
	}
	P = 0
ai:
	bK = i - 2
	if uint32(bK) <= uint32(P) {
		goto aj
	}
	Q = P
	ay = bK
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 1
	bM = int32(uint32(ay-Q)>>(uint(bL)%32)) + Q
	R = bM + bL
	if uint32(i) <= uint32(R) {
		goto ad
	}
	az = *(*int32)(unsafe.Add(a, uint32(y+R<<2)))
	c8 = base.B2i32(uint32(h) < uint32(az))
	if uint32(h) < uint32(az) {
		goto al
	}
	aA = ay
am:
	if uint32(h) < uint32(az) {
		goto an
	}
	S = R
ao:
	if uint32(S) < uint32(aA) {
		Q = S
		ay = aA
		goto ak
	}
	aB = S
ap:
	*(*int32)(unsafe.Add(a, uint32(x)+532)) = aB
	aC = aB
q:
	v = aC
	goto m
ah:
	z = u + 1
	if uint32(i) <= uint32(z) {
		goto ag
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y+z<<2)))
	if uint32(h) < uint32(c5) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x)+532)) = z
	A = u + 2
	if uint32(i) <= uint32(A) {
		goto af
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y+A<<2)))
	if uint32(h) < uint32(c6) {
		aC = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+532)) = A
	O = u + 3
	if uint32(i) <= uint32(O) {
		goto ae
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(y+O<<2)))
	if uint32(h) < uint32(c7) {
		aC = A
		goto q
	}
	P = O
	goto ai
aq:
	v = u
	goto m
aj:
	aB = P
	goto ap
al:
	aA = bM
	goto am
an:
	S = Q
	goto ao
W:
	bP = 1073741823
	bQ = aD + 1
	if uint32(bP) <= uint32(bQ) {
		goto ar
	}
	bR = bQ
as:
	aE = bR
	goto n
ar:
	bR = bP
	goto as
X:
	bV = bT
	goto Y
Z:
	dd = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = dd | 4194304
	T = 0
	m.StepsLeft = b - 1
	de = Fn2717(m, l0, l3, 536871013, h, T, T)
	a = m.M
	b = m.StepsLeft
	if de == T {
		e = T
		goto a
	}
	bW = 1
	goto aa
p:
	dm = 1025
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dm)
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	do = dn & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(do)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bJ
	bX = 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if dp == bX {
		C = bX
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if bY&7 != 0 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)+96))
	if aK != dr {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+460))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+32))
	if du == 0 {
		goto at
	}
r:
	dv = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+160))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dz
	gm = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gm
	aL = 0
	m.StepsLeft = b - 1
	dA = Fn3150(m, dy, dx, 536871021, aL, dw, dv, c+48)
	a = m.M
	b = m.StepsLeft
	if dA == aL {
		e = aL
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if dB != 0 {
		C = 1
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	aN = aM
	bZ = dE
	aO = dC
au:
	if bZ&7 != 0 {
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)+96))
	if aO != dF {
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+460))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+32))
	if dI != 0 {
		goto f
	}
	C = 0
e:
	if l2 != 0 {
		goto av
	}
	cc = C
aw:
	bo = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cd = cc & 1
	fE = m.G0
	bq = fE - 32
	m.G0 = bq
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cd != 0 {
		goto ax
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if fG == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	br = int32(base.Ui32(int32(2107560900)) >> (uint(ce) % 32))
	cf = *(*int32)(unsafe.Add(a, uint32(G+br<<2)))
	if cf == 0 {
		goto b
	}
	cg = 32 - ce
	if G != 0 {
		goto ay
	}
	ch = 0
az:
	ci = G + ch<<2
	if cf&-2 == 2107560900 {
		goto aA
	}
aB:
	ck = -1
	cl = int32(int64(ck<<(uint(cg)%32)) ^ int64(ck))
	cm = cl & (br + 1)
	cn = *(*int32)(unsafe.Add(a, uint32(G+cm<<2)))
	if cn == 0 {
		goto b
	}
	bs = 2
	bt = cm
	co = cn
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co&-2 == 2107560900 {
		goto aD
	}
aE:
	cq = (bs + bt) & cl
	cr = *(*int32)(unsafe.Add(a, uint32(G+cq<<2)))
	if cr != 0 {
		bs = bs + 1
		bt = cq
		co = cr
		goto aC
	}
b:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if fM&16 != 0 {
		goto d
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(F)+68)))
	if fN&7 == 3 {
		goto d
	}
	ao = 1
g:
	m.G0 = bq + 32
	if ao == 0 {
		e = bo
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fQ = m.G0
	bx = fQ - 32
	m.G0 = bx
	ap = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cd != 0 {
		goto aF
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if fS == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	by = int32(base.Ui32(int32(79752416)) >> (uint(cx) % 32))
	cy = *(*int32)(unsafe.Add(a, uint32(I+by<<2)))
	if cy == 0 {
		goto c
	}
	cz = 32 - cx
	if I != 0 {
		goto aG
	}
	cA = 0
aH:
	cB = I + cA<<2
	if cy&-2 == 79752416 {
		goto aI
	}
aJ:
	cD = -1
	cE = int32(int64(cD<<(uint(cz)%32)) ^ int64(cD))
	cF = cE & (by + 1)
	cG = *(*int32)(unsafe.Add(a, uint32(I+cF<<2)))
	if cG == 0 {
		goto c
	}
	bz = 2
	bA = cF
	cH = cG
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH&-2 == 79752416 {
		goto aL
	}
aM:
	cJ = (bz + bA) & cE
	cK = *(*int32)(unsafe.Add(a, uint32(I+cJ<<2)))
	if cK != 0 {
		bz = bz + 1
		bA = cJ
		cH = cK
		goto aK
	}
c:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+5)))
	if fY&16 != 0 {
		goto h
	}
	aq = 1
i:
	m.G0 = bx + 32
	if aq == 0 {
		e = bo
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(f1)+96))
	f2 = 7
	bD = 0
	f3 = m.G0
	J = f3 - 16
	m.G0 = J
	m.StepsLeft = b - 1
	f4 = Fn2617(m, l0, cQ)
	a = m.M
	b = m.StepsLeft
	if f4 == bD {
		t = bD
		goto j
	}
	m.StepsLeft = b - 1
	Fn2678(m, J+8, l0, cQ)
	a = m.M
	b = m.StepsLeft
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if f5 == 0 {
		t = bD
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if uint32(f7) <= 27 {
		goto aN
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bF = (0-bE)&7 + bE
	bG = bF + 28
	f9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if base.B2i32(uint32(f9) < uint32(bG))|base.B2i32(uint32(bG) < uint32(bE)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bG
	if bF != 0 {
		l = bF
		goto t
	}
s:
	m.StepsLeft = b - 1
	ga = Fn2611(m, ar, 28)
	a = m.M
	b = m.StepsLeft
	bH = ga
aO:
	if bH != 0 {
		l = bH
		goto t
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(gb)+73)) = uint8(gc)
	t = 0
j:
	m.G0 = J + 16
	if t == 0 {
		e = bo
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = gg
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cR
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cR
	gh = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(gh))) = t
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = t + 12
	gi = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = gi + 1
	m.StepsLeft = b - 1
	gj = Fn2722(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	e = gj
	goto a
ab:
	m.StepsLeft = b - 1
	dh = Fn2612(m, U, 32)
	a = m.M
	b = m.StepsLeft
	aJ = dh
	goto ac
at:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	aN = B
	bZ = bY
	aO = aK
	goto au
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(aN)+160))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dN
	gn = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gn
	aP = 0
	m.StepsLeft = b - 1
	dO = Fn3150(m, dM, dL, 536871016, aP, dK, dJ, c+32)
	a = m.M
	b = m.StepsLeft
	if dO == aP {
		e = aP
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	C = dP
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if C&1 != 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+4)))
	if dR&7 != 0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(W)+96))
	if b0 != dS {
		goto v
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+460))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+32))
	if dV == 0 {
		goto u
	}
v:
	dW = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	dX = *(*int32)(unsafe.Add(a, uint32(W)+160))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	gp = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gp
	aQ = 0
	m.StepsLeft = b - 1
	d1 = Fn3150(m, dZ, dY, 536871017, aQ, dX, dW, c+16)
	a = m.M
	b = m.StepsLeft
	if d1 == aQ {
		e = aQ
		goto a
	}
u:
	b1 = 0
	b2 = 536871021
	d2 = m.G0
	n = d2 - 32
	m.G0 = n
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gq = *(*int64)(unsafe.Add(a, uint32(l0+d3<<5+628)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if uint32(d4) <= 23 {
		goto aP
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aS = (0-aR)&7 + aR
	aT = aS + 24
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if base.B2i32(uint32(d6) < uint32(aT))|base.B2i32(uint32(aT) < uint32(aR)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aT
	if aS != 0 {
		o = aS
		goto x
	}
w:
	m.StepsLeft = b - 1
	d7 = Fn2611(m, X, 24)
	a = m.M
	b = m.StepsLeft
	aU = d7
aQ:
	if aU != 0 {
		o = aU
		goto x
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d8)+73)) = uint8(d9)
	D = 0
y:
	m.G0 = n + 32
	if D == 0 {
		e = b1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eq = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if uint32(eq) <= 19 {
		goto aR
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aY = (0-aX)&7 + aX
	aZ = aY + 20
	es = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if base.B2i32(uint32(es) < uint32(aZ))|base.B2i32(uint32(aZ) < uint32(aX)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aZ
	if aY != 0 {
		p = aY
		goto A
	}
z:
	m.StepsLeft = b - 1
	et = Fn2611(m, aa, 20)
	a = m.M
	b = m.StepsLeft
	a0 = et
aS:
	if a0 != 0 {
		p = a0
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	ev = 1
	*(*uint8)(unsafe.Add(a, uint32(eu)+73)) = uint8(ev)
	e = b1
	goto a
x:
	ea = 1030
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ea)
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = gq
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	ec = eb & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if ed != 0 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+4)))
	if ef&7 != 0 {
		goto C
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Z)+96))
	if b3 != eg {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+460))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+32))
	if ej == 0 {
		goto B
	}
C:
	ek = *(*int32)(unsafe.Add(a, uint32(b3)+24))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+160))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = eo
	gr = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = gr
	aW = 0
	m.StepsLeft = b - 1
	ep = Fn3150(m, en, em, b2, aW, el, ek, n)
	a = m.M
	b = m.StepsLeft
	if ep == aW {
		D = aW
		goto y
	}
B:
	D = o
	goto y
aP:
	m.StepsLeft = b - 1
	d5 = Fn2612(m, X, 24)
	a = m.M
	b = m.StepsLeft
	aU = d5
	goto aQ
A:
	ew = 1109
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ew)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ey = ex & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(ey)
	gs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = gs
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ez = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if uint32(ez) <= 31 {
		goto aT
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a2 = (0-a1)&7 + a1
	a3 = a2 + 32
	eB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if base.B2i32(uint32(eB) < uint32(a3))|base.B2i32(uint32(a3) < uint32(a1)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = a3
	if a2 != 0 {
		f = a2
		goto E
	}
D:
	m.StepsLeft = b - 1
	eC = Fn2611(m, ac, 32)
	a = m.M
	b = m.StepsLeft
	a4 = eC
aU:
	if a4 != 0 {
		f = a4
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(eD)+73)) = uint8(eE)
	e = 0
	goto a
aR:
	m.StepsLeft = b - 1
	er = Fn2612(m, aa, 20)
	a = m.M
	b = m.StepsLeft
	a0 = er
	goto aS
E:
	eF = 1029
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	eH = eG & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(eH)
	gt = *(*int64)(unsafe.Add(a, uint32(l1)))
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cT
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 16
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cT
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if uint32(eI) <= 23 {
		goto aV
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto F
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a6 = (0-a5)&7 + a5
	a7 = a6 + 24
	eK = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.B2i32(uint32(eK) < uint32(a7))|base.B2i32(uint32(a7) < uint32(a5)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a7
	if a6 != 0 {
		q = a6
		goto G
	}
F:
	m.StepsLeft = b - 1
	eL = Fn2611(m, ae, 24)
	a = m.M
	b = m.StepsLeft
	a8 = eL
aW:
	if a8 != 0 {
		q = a8
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(eM)+73)) = uint8(eN)
	e = 0
	goto a
aT:
	m.StepsLeft = b - 1
	eA = Fn2612(m, ac, 32)
	a = m.M
	b = m.StepsLeft
	a4 = eA
	goto aU
G:
	eO = 1030
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(eO)
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+20)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 2305843443005390848
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = gu
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	eQ = eP & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b4
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if eR != 0 {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+4)))
	if eT&7 != 0 {
		goto I
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ag)+96))
	if b5 != eU {
		goto I
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+460))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+32))
	if eX == 0 {
		goto H
	}
I:
	eY = *(*int32)(unsafe.Add(a, uint32(b5)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e2
	gv = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = gv
	a9 = 0
	m.StepsLeft = b - 1
	e3 = Fn3150(m, e1, e0, 536871013, a9, eZ, eY, c)
	a = m.M
	b = m.StepsLeft
	if e3 == a9 {
		e = a9
		goto a
	}
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gw = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if uint32(e4) <= 19 {
		goto aX
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ai == 0 {
		goto J
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bb = (0-ba)&7 + ba
	bc = bb + 20
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if base.B2i32(uint32(e6) < uint32(bc))|base.B2i32(uint32(bc) < uint32(ba)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bc
	if bb != 0 {
		r = bb
		goto K
	}
J:
	m.StepsLeft = b - 1
	e7 = Fn2611(m, ah, 20)
	a = m.M
	b = m.StepsLeft
	bd = e7
aY:
	if bd != 0 {
		r = bd
		goto K
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e8)+73)) = uint8(e9)
	e = 0
	goto a
aV:
	m.StepsLeft = b - 1
	eJ = Fn2612(m, ae, 24)
	a = m.M
	b = m.StepsLeft
	a8 = eJ
	goto aW
K:
	fa = 1097
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(fa)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	fc = fb & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(fc)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = base.I64_extend_i32_u(b6)<<32 | gw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b6
	fd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(fd))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r + 12
	fe = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = fe + 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	if uint32(ff) <= 27 {
		goto aZ
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al == 0 {
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bf = (0-be)&7 + be
	bg = bf + 28
	fh = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if base.B2i32(uint32(fh) < uint32(bg))|base.B2i32(uint32(bg) < uint32(be)) != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bg
	if bf != 0 {
		k = bf
		goto M
	}
L:
	m.StepsLeft = b - 1
	fi = Fn2611(m, ak, 28)
	a = m.M
	b = m.StepsLeft
	bh = fi
a0:
	if bh != 0 {
		k = bh
		goto M
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(fj)+73)) = uint8(fk)
	bi = 0
a1:
	if bi == 0 {
		e = aj
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn11119(m, g, D, bi, 1111)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		e = aj
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(bj)+4)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if uint32(fq) <= 19 {
		goto a2
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an == 0 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bl = (0-bk)&7 + bk
	bm = bl + 20
	fs = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if base.B2i32(uint32(fs) < uint32(bm))|base.B2i32(uint32(bm) < uint32(bk)) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bm
	if bl != 0 {
		s = bl
		goto O
	}
N:
	m.StepsLeft = b - 1
	ft = Fn2611(m, am, 20)
	a = m.M
	b = m.StepsLeft
	bn = ft
a3:
	if bn != 0 {
		s = bn
		goto O
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(fu)+73)) = uint8(fv)
	w = 0
a4:
	if w == 0 {
		e = aj
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(fA))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w + 12
	fB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fB + 1
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if b7 == 1026 {
		goto a5
	}
	cb = b7
a6:
	if cb == 1047 {
		goto a7
	}
a8:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	cc = fD
	goto aw
aX:
	m.StepsLeft = b - 1
	e5 = Fn2612(m, ah, 20)
	a = m.M
	b = m.StepsLeft
	bd = e5
	goto aY
M:
	gx = int64(*(*uint32)(unsafe.Add(a, uint32(p)+4)))
	gy = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	fl = 1110
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(fl)
	fm = 135
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	fo = fn & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(fo)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = gx | gy<<32
	bi = k
	goto a1
aZ:
	m.StepsLeft = b - 1
	fg = Fn2612(m, ak, 28)
	a = m.M
	b = m.StepsLeft
	bh = fg
	goto a0
O:
	fw = 1002
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	fy = fx & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(fy)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = base.I64_extend_i32_u(fp)<<32 | gz
	w = s
	goto a4
a2:
	m.StepsLeft = b - 1
	fr = Fn2612(m, am, 20)
	a = m.M
	b = m.StepsLeft
	bn = fr
	goto a3
a5:
	b8 = w
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+24))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if ca == 1026 {
		b8 = b9
		goto a9
	}
	cb = ca
	goto a6
a7:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fC | 1
	goto a8
ba:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+92)))
	if fO == 0 {
		goto ba
	}
	ct = bq + 4
	cu = E + 60
	cv = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, ct, cu, cv)
	a = m.M
	b = m.StepsLeft
	cw = 0
	m.StepsLeft = b - 1
	bv = Fn2726(m, cu, E, ct, cv, 3, -1, cw)
	a = m.M
	b = m.StepsLeft
	if bv == cw {
		ao = bv
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = fP | 131072
	ao = bv
	goto g
ax:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if fF&2 != 0 {
		goto d
	}
	ao = 1
	goto g
ay:
	ch = int32(1) << (uint(cg) % 32)
	goto az
P:
	cs = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if cs == 0 {
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+cs<<3-8)))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+160))
	if uint32(fL) <= uint32(fK) {
		goto d
	}
	goto b
aA:
	cj = ci + br*84
	fH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if fH == 536871021 {
		bu = cj
		goto P
	}
	goto aB
aD:
	cp = ci + bt*84
	fI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if fI == 536871021 {
		bu = cp
		goto P
	}
	goto aE
bb:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+92)))
	if fZ == 0 {
		goto bb
	}
	cM = bx + 4
	cN = H + 60
	cO = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, cM, cN, cO)
	a = m.M
	b = m.StepsLeft
	cP = 0
	m.StepsLeft = b - 1
	bC = Fn2726(m, cN, H, cM, cO, 3, -1, cP)
	a = m.M
	b = m.StepsLeft
	if bC == cP {
		aq = bC
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f0 | 536870912
	aq = bC
	goto i
aF:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+7)))
	if fR&32 != 0 {
		goto h
	}
	aq = 1
	goto i
aG:
	cA = int32(1) << (uint(cz) % 32)
	goto aH
Q:
	cL = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if cL == 0 {
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+cL<<3-8)))
	fX = *(*int32)(unsafe.Add(a, uint32(H)+160))
	if uint32(fX) <= uint32(fW) {
		goto h
	}
	goto c
aI:
	cC = cB + by*84
	fT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if fT == 536871017 {
		bB = cC
		goto Q
	}
	goto aJ
aL:
	cI = cB + bA*84
	fU = *(*int32)(unsafe.Add(a, uint32(cI)))
	if fU == 536871017 {
		bB = cI
		goto Q
	}
	goto aM
t:
	gd = 1077
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(gd)
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	gf = ge & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(gf)
	gA = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(f2)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gA
	t = l
	goto j
aN:
	m.StepsLeft = b - 1
	f8 = Fn2612(m, ar, 28)
	a = m.M
	b = m.StepsLeft
	bH = f8
	goto aO
}
func Fn3020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cu, l, P, aO, aP, cv, aQ, s, cw, cx, cy, cz, aR, Q, h int32
	var n, cA, c, aS, f, cB, R, cC, S, cD, cE, cF, cG, cH, t, cI int32
	var cJ, cK, cL, cM, u, cN, aT, o, i, aU, aV, aW, p, aX, v, aY int32
	var T, aZ, U, a0, a1, V, cO, cP, a2, W, a3, X, Y, a4, a5, a6 int32
	var cQ, k, Z, aa, ab, ac, a7, a8, ad, cR, a9, ba, ae, w, bb, cS int32
	var bc, bd, x, af, cT, ag, ah, ai, be, cU, bf, y, z, A, aj, cV int32
	var bg, ak, bh, cW, bi, cX, bj, bk, bl, bm, B, al, j, cY, cZ, q int32
	var bn, am, an, bo, bp, bq, br, c0, bs, bt, bu, bv, ao, ap, aq, bw int32
	var c1, bx, by, bz, C, bA, c2, bB, bC, bD, bE, bF, ar, bG, bH, bI int32
	var D, d, c3, as, at, c4, c5, bJ, bK, c6, bL, c7, bM, au, av, bN int32
	var aw, bO, bP, c8, bQ, bR, c9, bS, E, bT, bU, bV, bW, F, ax, bX int32
	var ay, az, bY, bZ, aA, b0, b1, b2, aB, b3, aC, aD, aE, da, b4, b5 int32
	var aF, b6, db, b7, b8, dc, dd, de, b9, df, dg, dh, di, dj, dk, ca int32
	var dl, g, dm, dn, do, G, cb, dp, dq, cc, dr, ds, dt, cd, du, dv int32
	var dw, aG, dx, dy, ce, dz, H, cf, dA, dB, cg, dC, dD, dE, dF, ch int32
	var dG, dH, dI, aH, dJ, dK, aI, dL, dM, I, ci, dN, dO, cj, dP, dQ int32
	var dR, ck, dS, dT, cl, dU, dV, cm, dW, J, cn, dX, dY, co, dZ, d0 int32
	var d1, d2, cp, d3, d4, cq, d5, d6, aJ, d7, aK, cr, d8, d9, ea, eb int32
	var ec, cs, ed, ee, ef, aL, eg, eh, ei, e, ej, K, ek int32
	var ct, el, em, en, aM, aN, eo, ep, L, N, eq, O int64
	r = 0
	cu = m.G0
	l = cu - 16
	m.G0 = l
	if l1&-268435456 != 268435456 {
		Q = r
		goto h
	}
	P = l1 & 268435455
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+276))
	if uint32(aP) <= uint32(P) {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aO)+272))
	aQ = 2
	s = *(*int32)(unsafe.Add(a, uint32(cv+P<<(uint(aQ)%32))))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(cw) < uint32(aQ) {
		Q = r
		goto h
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if cx&1 == 0 {
		goto y
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	aR = cz
z:
	Q = base.B2i32(aR&65535 == 35)
h:
	if base.B2i32(l1 == 536871016)|Q != 0 {
		e = 1
		goto a
	}
	h = l + 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	cA = m.G0
	c = cA - 48
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aS != 0 {
		i = aS
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if R == 0 {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)+140))
	u = *(*int32)(unsafe.Add(a, uint32(cM+R<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = R - 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+392)))
	if cN == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aT == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
j:
	base.MemoryFill(m, u, int32(0), int32(393))
	o = u
k:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o != 0 {
		i = o
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
d:
	m.G0 = c + 48
	g = 0
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if dm == g {
		e = g
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dn == 0 {
		goto B
	}
	if l3 != 1 {
		goto l
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if do == 5 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cf = H + 6
	if cf < 0 {
		goto D
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dD-H) <= 5 {
		goto E
	}
	ch = cf
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ch
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dH = 194
	*(*uint8)(unsafe.Add(a, uint32(dG+H))) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aH = dI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aH
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dJ) < uint32(aH) {
		goto G
	}
H:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = dK + H
	*(*uint16)(unsafe.Add(a, uint32(aI)+3)) = uint16(cg)
	*(*uint16)(unsafe.Add(a, uint32(aI)+1)) = uint16(dC)
	dL = int32(uint32(cg) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aI+5))) = uint8(dL)
l:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dM == 5 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cn = J + 6
	if cn < 0 {
		goto J
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(d0-J) <= 5 {
		goto K
	}
	cp = cn
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cp
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = 182
	*(*uint8)(unsafe.Add(a, uint32(d3+J))) = uint8(d4)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(d5) < uint32(cq) {
		goto M
	}
N:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = d6 + J
	*(*uint16)(unsafe.Add(a, uint32(aJ)+3)) = uint16(co)
	*(*uint16)(unsafe.Add(a, uint32(aJ)+1)) = uint16(dZ)
	d7 = int32(uint32(co) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aJ+5))) = uint8(d7)
O:
	if l3 != 1 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cr = aK + 1
	if cr < 0 {
		goto P
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aK == ea {
		goto Q
	}
	cs = cr
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cs
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ee = 226
	*(*uint8)(unsafe.Add(a, uint32(ed+aK))) = uint8(ee)
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aL = ef - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aL
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aL) <= uint32(eg) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aL
m:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	m.StepsLeft = b - 1
	ei = Fn3262(m, eh, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	e = ei
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
x:
	ej = m.G0
	K = ej - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(K))) = P
	m.StepsLeft = b - 1
	ek = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = ek
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	aR = cy
	goto z
c:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+392)))
	if aU != 0 {
		goto S
	}
	ba = i + 8
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae != 0 {
		goto T
	}
U:
	x = ba + ae<<4
	af = 0
V:
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(af)
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	if af != 0 {
		bg = x
		ak = ag
		goto n
	}
o:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bk == 0 {
		D = bj
		goto p
	}
	bl = -2
	bm = l1 * -1640531527
	if uint32(bm) <= 1 {
		goto W
	}
	B = bm & bl
X:
	al = bk
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if j == 0 {
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+392)))
	if cY != 0 {
		goto Z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if bz == 0 {
		goto b
	}
	C = j + 8
	bA = bz << 4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c2 == l1 {
		goto ab
	}
	bB = 16
	bC = bA - bB
	if bC != 0 {
		C = C + bB
		bA = bC
		goto aa
	}
b:
	bI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bI != 0 {
		al = bI
		goto Y
	}
	D = 1
p:
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	if aU == 0 {
		goto ac
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if dh == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	di = Fn3261(m, d, c+16, c+40, c+4)
	a = m.M
	b = m.StepsLeft
	if di != 0 {
		goto e
	}
q:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(dj)+73)) = uint8(dk)
	goto d
A:
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = cC + 1
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(cD) < uint32(S) {
		goto ad
	}
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(cF) < uint32(S) {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	t = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		base.MemoryFill(m, t, int32(0), int32(400))
		cI = *(*int32)(unsafe.Add(a, uint32(f)))
		cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(cI+cJ<<2))) = t
		cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = cK + 1
		o = t
		goto k
	}
r:
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(cB)+73)) = uint8(cL)
	o = 0
	goto k
ad:
	m.StepsLeft = b - 1
	cE = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto r
	}
	goto ae
af:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	cH = Fn2953(m, f+140, S-cG)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto r
	}
	goto ag
n:
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+5)) = uint16(bh)
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(bh)
	if ak != 0 {
		goto ah
	}
	bi = bg
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	goto d
f:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	if y == aj {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cV) < 2 {
		goto o
	}
	bg = 0
	ak = A
	goto n
g:
	ah = base.I32_wrap_i64(int64(uint64(O) >> 32))
	ai = base.I32_wrap_i64(O)
	if ai == 0 {
		goto aj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1 < uint32(cU) {
		goto ak
	}
	bf = 0
al:
	y = ai
	z = ah
	A = bf
	goto f
S:
	aV = -2
	aW = l1 * -1640531527
	if uint32(aW) <= 1 {
		goto am
	}
	p = aW & aV
an:
	aX = 0
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v == aX {
		y = 0
		z = r
		A = aX
		goto f
	}
	ct = *(*int64)(unsafe.Add(a, uint32(i)))
	aY = base.I32_wrap_i64(ct) & 255
	T = int32(uint32(p) >> (uint(aY) % 32))
	aZ = 2
	U = v + T<<(uint(aZ)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	a0 = 32 - aY
	a1 = v + int32(1)<<(uint(a0)%32)<<(uint(aZ)%32) + T<<4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto ao
	}
	if V&-2 != p {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if l1 != cO {
		goto s
	}
	em = *(*int64)(unsafe.Add(a, uint32(c)+8))
	O = em
	goto g
am:
	p = aV
	goto an
ao:
	el = *(*int64)(unsafe.Add(a, uint32(c)+8))
	O = el
	goto g
s:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(cP)
	a2 = -1
	en = *(*int64)(unsafe.Add(a, uint32(c)+40))
	W = v
	a3 = T
	X = 1
	Y = V
	a4 = U
	a5 = r
	aM = ct
	aN = en
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = c + 40
	if a5 != 0 {
		k = W
		Z = a6
		L = aM
		N = aN
		aa = 1
		goto t
	}
	if Y == 1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = Y | 1
	ep = *(*int64)(unsafe.Add(a, uint32(i)))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = cQ
	Z = c + 8
	L = ep
	N = aN
	aa = 0
t:
	ab = (a3 + X) & int32(int64(a2<<(uint(a0)%32))^int64(a2))
	ac = k + ab<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	if k != 0 {
		goto ar
	}
	a7 = 0
as:
	a8 = k + a7<<2 + ab<<4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		goto at
	}
	a9 = Z
au:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
	eq = *(*int64)(unsafe.Add(a, uint32(a9)))
	O = eq
	goto g
aq:
	eo = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = W
	Z = a6
	L = aM
	N = eo
	aa = 1
	goto t
ar:
	a7 = int32(1) << (uint(32-base.I32_wrap_i64(L)&255) % 32)
	goto as
u:
	W = k
	a3 = ab
	X = X + 1
	Y = ad
	a4 = ac
	a5 = aa
	aM = L
	aN = N
	goto ap
at:
	if ad&-2 != p {
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if l1 != cR {
		goto u
	}
	a9 = c + 8
	goto au
T:
	w = ba
	bb = ae << 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if cS == l1 {
		x = w
		af = 1
		goto V
	}
	bc = 16
	bd = bb - bc
	if bd != 0 {
		w = w + bc
		bb = bd
		goto av
	}
	goto U
aj:
	be = 0
	y = be
	z = ah
	A = be
	goto f
ak:
	bf = ai
	goto al
ah:
	bi = ak
	goto ai
W:
	B = bl
	goto X
v:
	if ar != 0 {
		goto aw
	}
	bG = bF
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bH
	D = bH
	goto p
w:
	if uint32(bD) < 2 {
		goto b
	}
	bF = 0
	ar = bE
	goto v
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cZ == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	am = int32(uint32(B) >> (uint(bn) % 32))
	an = *(*int32)(unsafe.Add(a, uint32(q+am<<2)))
	if an == 0 {
		goto b
	}
	bo = 32 - bn
	if q != 0 {
		goto ay
	}
	bp = 0
az:
	bq = q + bp<<2
	if B == an&-2 {
		goto aA
	}
aB:
	bs = -1
	bt = int32(int64(bs<<(uint(bo)%32)) ^ int64(bs))
	bu = bt & (am + 1)
	bv = *(*int32)(unsafe.Add(a, uint32(q+bu<<2)))
	if bv == 0 {
		goto b
	}
	ao = 2
	ap = bu
	aq = bv
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == aq&-2 {
		goto aD
	}
aE:
	bx = (ao + ap) & bt
	by = *(*int32)(unsafe.Add(a, uint32(q+bx<<2)))
	if by != 0 {
		ao = ao + 1
		ap = bx
		aq = by
		goto aC
	}
	goto b
ay:
	bp = int32(1) << (uint(bo) % 32)
	goto az
aA:
	br = bq + am<<4
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if l1 == c0 {
		bD = an
		bE = br
		goto w
	}
	goto aB
aD:
	bw = bq + ap<<4
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if l1 == c1 {
		bD = aq
		bE = bw
		goto w
	}
	goto aE
ab:
	bF = C
	ar = 0
	goto v
aw:
	bG = ar
	goto ax
e:
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+5)) = uint16(ca)
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(ca)
	goto d
ac:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if c3 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = d + 392
	if as == at {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = l1
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = base.I64_extend_i32_u(D)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if df != 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
	goto e
aF:
	m.StepsLeft = b - 1
	c4 = Fn2773(m, d)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		goto q
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if c5 == 0 {
		goto c
	}
	bJ = c + 40
	bK = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	au = 32 - bM
	av = int32(1) << (uint(au) % 32)
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN != 0 {
		goto aG
	}
	aw = bK
aH:
	if uint32(int32(uint32(aw*3)>>2)) <= uint32(bL+c7) {
		goto aI
	}
	bS = bM
	E = bN
	bT = au
	bU = av
aJ:
	bV = -2
	bW = c6 * -1640531527
	if uint32(bW) <= 1 {
		goto aK
	}
	F = bW & bV
aL:
	ax = int32(uint32(F) >> (uint(bS) % 32))
	bX = 2
	ay = E + ax<<(uint(bX)%32)
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) < uint32(bX) {
		goto aM
	}
	bZ = -1
	aA = 1
	b0 = ax
	b1 = ay
	b2 = az
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2 | aB
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = (aA + b0) & int32(int64(bZ<<(uint(bT)%32))^int64(bZ))
	aD = b3 + aC<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(aB) < uint32(aE) {
		aA = aA + aB
		b0 = aC
		b1 = aD
		b2 = aE
		goto aN
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b4 = aD
	b5 = aE
	aF = b3 + int32(1)<<(uint(32-da)%32)<<2 + aC<<4
aO:
	b6 = 1
	if b5 == b6 {
		goto aP
	}
	b8 = F
aQ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b8
	dc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de + 1
	b9 = b6
aR:
	if b9 != 0 {
		goto e
	}
	goto q
aG:
	aw = av
	goto aH
aI:
	bO = 2
	if uint32(bL) < uint32(int32(uint32(aw)>>(uint(bO)%32))) {
		goto aS
	}
	bP = av
aT:
	m.StepsLeft = b - 1
	c8 = Fn2954(m, d, bP)
	a = m.M
	b = m.StepsLeft
	if c8 == 2 {
		b9 = bK
		goto aR
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bR = 32 - bQ
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bS = bQ
	E = c9
	bT = bR
	bU = int32(1) << (uint(bR) % 32)
	goto aJ
aS:
	bP = bO << (uint(au) % 32)
	goto aT
aK:
	F = bV
	goto aL
aM:
	if E != 0 {
		goto aU
	}
	bY = 0
aV:
	b4 = ay
	b5 = az
	aF = E + bY<<2 + ax<<4
	goto aO
aU:
	bY = bU
	goto aV
aP:
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = db - b7
	b8 = F | b7
	goto aQ
B:
	e = 1
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cb = G + 4
	if cb < 0 {
		goto aW
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dr-G) <= 3 {
		goto aX
	}
	cd = cb
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cd
	du = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dv = 191
	*(*uint8)(unsafe.Add(a, uint32(du+G))) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aG = dw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aG
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dx) < uint32(aG) {
		goto aZ
	}
a0:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = dy + G
	*(*uint16)(unsafe.Add(a, uint32(ce)+1)) = uint16(cc)
	dz = int32(uint32(cc) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ce+3))) = uint8(dz)
	goto l
aW:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(dp)+74)) = uint8(dq)
	e = g
	goto a
aX:
	m.StepsLeft = b - 1
	ds = Fn11124(m, l0+12, 4, 128)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		e = g
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cd = dt + 4
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aG
	goto a0
D:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(dA)+74)) = uint8(dB)
	e = g
	goto a
E:
	m.StepsLeft = b - 1
	dE = Fn11124(m, l0+12, 6, 128)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		e = g
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ch = dF + 6
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aH
	goto H
I:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ci = I + 4
	if ci < 0 {
		goto a1
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dP-I) <= 3 {
		goto a2
	}
	ck = ci
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ck
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = 181
	*(*uint8)(unsafe.Add(a, uint32(dS+I))) = uint8(dT)
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dU) < uint32(cl) {
		goto a4
	}
a5:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cm = dV + I
	*(*uint16)(unsafe.Add(a, uint32(cm)+1)) = uint16(cj)
	dW = int32(uint32(cj) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cm+3))) = uint8(dW)
	goto O
a1:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(dN)+74)) = uint8(dO)
	e = g
	goto a
a2:
	m.StepsLeft = b - 1
	dQ = Fn11124(m, l0+12, 4, 128)
	a = m.M
	b = m.StepsLeft
	if dQ == 0 {
		e = g
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ck = dR + 4
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cl
	goto a5
J:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(dX)+74)) = uint8(dY)
	e = g
	goto a
K:
	m.StepsLeft = b - 1
	d1 = Fn11124(m, l0+12, 6, 128)
	a = m.M
	b = m.StepsLeft
	if d1 == 0 {
		e = g
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cp = d2 + 6
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cq
	goto N
P:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d8)+74)) = uint8(d9)
	e = g
	goto a
Q:
	m.StepsLeft = b - 1
	eb = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		e = g
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cs = ec + 1
	goto R
}
func Fn3062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c5, d, N, ba, bb, O, c6, as, c7, c8, A, c9, da, z, at int32
	var t, G, B, db, dc, H, bc, bd, P, be, au, av, bf, bg, bh, bi int32
	var dd, bj, bk, bl, bm, aw, ax, ay, bn, de, bo, bp, bq, Q, br, df int32
	var bs, bt, bu, bv, bw, az, bx, dg, by, dh, bz, di, dj, dk, dl, bA int32
	var dm, r, bB, dn, do, aA, R, bC, dp, bD, S, aB, bE, dq, bF, dr int32
	var ds, bG, dt, bH, du, aC, dv, dw, dx, dy, T, bI, dz, dA, dB, dC int32
	var dD, bJ, dE, dF, dG, dH, bK, dI, dJ, bL, dK, dL, aD, dM, aE, dN int32
	var dO, dP, dQ, u, bM, dR, dS, dT, dU, bN, aF, U, bO, V, I, bP int32
	var dV, dW, dX, W, bQ, bR, aG, dY, aH, bS, J, bT, dZ, d0, d1, X int32
	var bU, d2, d3, d4, C, d5, d6, aI, d7, d8, D, c, d9, bV, Y, ea int32
	var eb, ec, ed, ee, ef, k, aJ, bW, eg, eh, ei, ej, ek, bX, el, em int32
	var en, bY, eo, ep, v, eq, aK, er, es, bZ, et, eu, ev, b0, Z, b1 int32
	var b2, b3, ew, aL, ex, g, b4, ey, ez, eA, eB, b5, eC, eD, b6, eE int32
	var eF, eG, eH, E, b7, eI, eJ, eK, eL, eM, eN, b8, eO, eP, b9, eQ int32
	var eR, eS, ca, cb, cc, K, o, aM, cd, eT, eU, eV, eW, eX, ce, eY int32
	var eZ, e0, aN, e1, p, aO, cf, e2, e3, e4, e5, e6, cg, e7, e8, e9 int32
	var aP, fa, fb, e, fc, ch, w, ci, fd, fe, ff, fg, fh, cj, fi, fj int32
	var fk, fl, aQ, ck, cl, fm, cm, fn, fo, cn, fp, fq, aR, fr, aS, co int32
	var aT, aa, cp, ab, cq, fs, ft, fu, fv, fw, fx, cr, fy, fz, cs, fA int32
	var fB, ac, ad, fC, j, fD, fE, ae, ct, fF, fG, fH, fI, fJ, cu, fK int32
	var fL, fM, fN, cv, cw, fO, fP, cx, fQ, fR, aU, fS, aV, fT, aW, f int32
	var cy, fU, af, aX, aY, cz, aZ, fV, fW, fX, cA, fY, fZ, f0, a0, f1 int32
	var ag, ah, cB, f2, f3, f4, cC, f5, f6, cD, f7, f8, cE, f9, cF, a1 int32
	var cG, ga, gb, gc, cH, gd, ge, gf, a2, gg, gh, gi, F, gj, gk, l int32
	var gl, gm, a3, gn, gp, x, gq, L, gr, gs, gt, h, ai, cI, cJ, a4 int32
	var aj, cK, ak, cL, gu, gv, gw, gx, gy, gz, cM, gA, gB, cN, gC, gD int32
	var al, am, cO, cP, gE, an, cQ, cR, a5, ao, cS, cT, gF, n, a6, cU int32
	var gG, gH, gI, gJ, gK, cV, gL, gM, gN, a7, gO, gP, gQ, gR, cW, gS int32
	var cX, q, a8, cY, gT, gU, gV, gW, gX, cZ, gY, gZ, g0, a9, g1, c0 int32
	var g2, c1, ap, g3, g4, g5, g6, g7, g8, g9, ha, s, y, hb, c2, aq int32
	var hc, hd, he, hf, hg, hh, c3, ar, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, c4, ht int64
	_, _, _ = dE, fm, fK
	i = 0
	c5 = m.G0
	d = c5 - 144
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = l2
	*(*uint8)(unsafe.Add(a, uint32(d)+100)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0
	ba = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if base.B2i32(4 <= uint32(bb-1057))&base.B2i32(bb != 1078) != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if c6 != 1148 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(O)+16))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[12]))))
	if c8 != 5 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(O)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	da = Fn2985(m, l0, c9)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(as)+16))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	t = d + 128
	G = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	B = *(*int32)(unsafe.Add(a, uint32(G)+12))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(B)+392)))
	if db != 0 {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if bq == 0 {
		goto e
	}
	Q = B + 8
	br = bq << 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if df == z {
		bw = Q
		az = at
		goto p
	}
	bs = 16
	bt = br - bs
	if bt != 0 {
		Q = Q + bs
		br = bt
		goto D
	}
e:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	bz = 0
	if base.B2i32(dh == bz)|base.B2i32(z == 536871015) == bz {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
q:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if dj != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3088(m, d+32, G, l0, z)
	a = m.M
	b = m.StepsLeft
G:
	m.StepsLeft = b - 1
	dk = Fn3142(m, d+12)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if dl&2 != 0 {
		goto H
	}
	aC = 0
	m.StepsLeft = b - 1
	dv = Fn3021(m, l0, A, aC, aC)
	a = m.M
	b = m.StepsLeft
	if dv == aC {
		goto d
	}
r:
	m.StepsLeft = b - 1
	dx = Fn3143(m, d+12)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		goto d
	}
	dy = 226
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bI = T + 1
	if bI < 0 {
		goto I
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T == dB {
		goto J
	}
	bJ = bI
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bJ
	dE = 25498768
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if dF&1 != 0 {
		goto L
	}
M:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dH+T))) = uint8(dy)
	bK = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if 0 <= bK {
		bL = bK
		goto N
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(dI+T)+1)))
	bL = dJ + 2
N:
	dK = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aD = dK + (dL - bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aD
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dM) < uint32(aD) {
		goto O
	}
P:
	aE = 1
s:
	if aE == 0 {
		goto d
	}
j:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = d + 108
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = l0 + 424
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+80))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(dQ)
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = dP
	bM = *(*int32)(unsafe.Add(a, uint32(N)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.StepsLeft = b - 1
	dS = Fn2985(m, l0, dR)
	a = m.M
	b = m.StepsLeft
	if dS == u {
		y = u
		goto b
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if dT == 0 {
		goto k
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if dU&1 != 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = aF - bN
	if base.B2i32(0 < bN) == base.B2i32(U < aF) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if hb != 0 {
		goto R
	}
S:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if hh != 0 {
		goto T
	}
U:
	m.G0 = d + 144
	m.StepsLeft = b
	return y
d:
	y = 0
	goto b
p:
	bx = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+9)) = uint16(bx)
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(t)+11)) = uint8(bx)
	if az != 0 {
		goto V
	}
	by = bw
W:
	hp = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = hp
	goto q
t:
	if uint32(bu) < 2 {
		goto e
	}
	bw = 0
	az = bv
	goto p
C:
	dc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if dc == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bc = -2
	bd = z * -1640531527
	if uint32(bd) <= 1 {
		goto X
	}
	P = bd & bc
Y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	au = int32(uint32(P) >> (uint(be) % 32))
	av = *(*int32)(unsafe.Add(a, uint32(H+au<<2)))
	if av == 0 {
		goto e
	}
	bf = 32 - be
	if H != 0 {
		goto Z
	}
	bg = 0
aa:
	bh = H + bg<<2
	if P == av&-2 {
		goto ab
	}
ac:
	bj = -1
	bk = int32(int64(bj<<(uint(bf)%32)) ^ int64(bj))
	bl = bk & (au + 1)
	bm = *(*int32)(unsafe.Add(a, uint32(H+bl<<2)))
	if bm == 0 {
		goto e
	}
	aw = 2
	ax = bl
	ay = bm
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == ay&-2 {
		goto ae
	}
af:
	bo = (aw + ax) & bk
	bp = *(*int32)(unsafe.Add(a, uint32(H+bo<<2)))
	if bp != 0 {
		aw = aw + 1
		ax = bo
		ay = bp
		goto ad
	}
	goto e
X:
	P = bc
	goto Y
Z:
	bg = int32(1) << (uint(bf) % 32)
	goto aa
ab:
	bi = bh + au<<4
	dd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if z == dd {
		bu = av
		bv = bi
		goto t
	}
	goto ac
ae:
	bn = bh + ax<<4
	de = *(*int32)(unsafe.Add(a, uint32(bn)))
	if z == de {
		bu = ay
		bv = bn
		goto t
	}
	goto af
V:
	by = az
	goto W
E:
	di = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = di
	hq = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = hq
	goto q
F:
	hr = *(*int64)(unsafe.Add(a, uint32(d)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hr
	goto G
ag:
	m.StepsLeft = b - 1
	dw = Fn3026(m, l0, A, 1, bA)
	a = m.M
	b = m.StepsLeft
	if dw == 0 {
		goto d
	}
	goto r
H:
	bA = *(*int32)(unsafe.Add(a, uint32(as)+16))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if dm != 1047 {
		goto ag
	}
	r = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(r)+68)))
	if bB&2048 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = bA
	dn = bB | 2048
	*(*uint16)(unsafe.Add(a, uint32(r)+68)) = uint16(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(r)+89)))
	if do&1 == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+64))
	R = *(*int32)(unsafe.Add(a, uint32(r)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if uint32(aA) < uint32(bC) {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn10874(m, aA, bC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = 0
	m.StepsLeft = b - 1
	du = Fn3021(m, l0, A, bH, bH)
	a = m.M
	b = m.StepsLeft
	if du != 0 {
		goto r
	}
	goto d
ai:
	m.StepsLeft = b - 1
	Fn10874(m, aB, bE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dp = *(*int32)(unsafe.Add(a, uint32(R)+64))
	bD = dp + aA*20
	S = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if S != 0 {
		goto aj
	}
ak:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(r)+68)))
	*(*uint16)(unsafe.Add(a, uint32(bD)+16)) = uint16(dt)
	goto l
aj:
	if S&-268435456 == 268435456 {
		goto al
	}
	bG = S
am:
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bG
	goto ak
al:
	aB = S & 268435455
	bE = *(*int32)(unsafe.Add(a, uint32(R)+276))
	if uint32(bE) <= uint32(aB) {
		goto ai
	}
	dq = *(*int32)(unsafe.Add(a, uint32(R)+272))
	bF = *(*int32)(unsafe.Add(a, uint32(dq+aB<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = dr | 6
	ds = *(*int32)(unsafe.Add(a, uint32(r)+60))
	bG = ds
	goto am
I:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(dz)+74)) = uint8(dA)
	aE = 0
	goto s
J:
	m.StepsLeft = b - 1
	dC = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		dD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bJ = dD + 1
		goto K
	}
	aE = 0
	goto s
L:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = dG + 1
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aD
	goto P
k:
	aI = 0
	m.StepsLeft = b - 1
	d7 = Fn3021(m, l0, bM, aI, aI)
	a = m.M
	b = m.StepsLeft
	if d7 == aI {
		y = u
		goto b
	}
	d8 = m.G0
	D = d8 - 16
	m.G0 = D
	c = d + 40
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if d9 != 0 {
		goto an
	}
ao:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bW = aJ + 1
	if bW < 0 {
		goto ap
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aJ == ei {
		goto aq
	}
	bX = bW
ar:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bX
	el = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(k)+300)) = el + 1
	em = *(*int32)(unsafe.Add(a, uint32(k)+16))
	en = 96
	*(*uint8)(unsafe.Add(a, uint32(em+aJ))) = uint8(en)
	bY = *(*int32)(unsafe.Add(a, uint32(k)+184))
	eo = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(eo) < uint32(bY) {
		goto as
	}
at:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if ep != 0 {
		goto au
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + 416
	eq = *(*int32)(unsafe.Add(a, uint32(v)+416))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eq
	aK = d + 44
	*(*int32)(unsafe.Add(a, uint32(v)+416)) = aK
	er = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(er)
	es = *(*int32)(unsafe.Add(a, uint32(v)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + 424
	c4 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c4
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = es
	et = *(*int32)(unsafe.Add(a, uint32(v)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = et
	*(*int32)(unsafe.Add(a, uint32(v)+424)) = d + 72
	eu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ev
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0 == bZ {
		aL = 1
		goto u
	}
	Z = b0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if int32(1)<<(uint(b1)%32)&212480 != 0 {
		goto aw
	}
	b2 = 0
ax:
	if b2 != 0 {
		goto ay
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if b3 != 0 {
		Z = b3
		goto av
	}
	aL = 1
u:
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	b4 = g + 12
	ey = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ey != 0 {
		goto v
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ez != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	eA = Fn2959(m, b4, 1)
	a = m.M
	b = m.StepsLeft
	if eA == 0 {
		goto aA
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b5 = eB + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b5
	eC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eD = 234
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(eD)
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	eE = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(b6) <= uint32(eE) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = b6
v:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if eF == 0 {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	eH = Fn2985(m, g, eG)
	a = m.M
	b = m.StepsLeft
	if eH != 0 {
		goto w
	}
	K = 0
i:
	if K == 0 {
		l = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cd = aM + 1
	if cd < 0 {
		goto aC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aM == eV {
		goto aD
	}
	ce = cd
aE:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ce
	eY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eZ = 97
	*(*uint8)(unsafe.Add(a, uint32(eY+aM))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(o)+184))
	aN = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = aN
	e1 = *(*int32)(unsafe.Add(a, uint32(o)+180))
	if uint32(e1) < uint32(aN) {
		goto aF
	}
aG:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cf = aO + 1
	if cf < 0 {
		goto aH
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aO == e4 {
		goto aI
	}
	cg = cf
aJ:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cg
	e7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e8 = 98
	*(*uint8)(unsafe.Add(a, uint32(e7+aO))) = uint8(e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(p)+184))
	aP = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = aP
	fa = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(fa) < uint32(aP) {
		goto aK
	}
aL:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if fb == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	fc = 155
	ch = d + 68
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ci = w + 5
	if ci < 0 {
		goto aM
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(ff-w) <= 4 {
		goto aN
	}
	cj = ci
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cj
	fi = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if fi&1 != 0 {
		goto aP
	}
aQ:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(fk+w))) = uint8(fc)
	fl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if aQ != -1 {
		goto aR
	}
	cl = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(w+fl)+1)) = cl
	*(*int32)(unsafe.Add(a, uint32(ch))) = w
	fm = 25498200
	cm = int32(*(*int8)(unsafe.Add(a, _consts[17])))
	if 0 <= cm {
		cn = cm
		goto aT
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fn+w)+1)))
	cn = fo + 2
aT:
	fp = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+184))
	aR = fp + (fq - cn)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = aR
	fr = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(fr) < uint32(aR) {
		goto aU
	}
aV:
	aS = 1
x:
	if aS == 0 {
		l = i
		goto a
	}
	co = D + 12
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if aa == -1 {
		goto y
	}
	cp = aa + 5
	if cp < aa {
		goto aW
	}
	if aT != cp {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = aa
	ac = 1
m:
	if ac == 0 {
		l = i
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ad != 0 {
		goto aX
	}
aY:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if gj == 0 {
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(gk)+184)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ht | 4294967296
	l = 1
a:
	m.G0 = D + 16
	if l == 0 {
		y = u
		goto b
	}
	m.StepsLeft = b - 1
	gl = Fn3066(m, l0, N)
	a = m.M
	b = m.StepsLeft
	if gl == 0 {
		y = u
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = 0
	m.StepsLeft = b - 1
	gn = Fn3021(m, l0, gm, a3, a3)
	a = m.M
	b = m.StepsLeft
	if gn == a3 {
		y = u
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x = 0
	gq = m.G0
	L = gq - 16
	m.G0 = L
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	gs = Fn2985(m, gr, gp)
	a = m.M
	b = m.StepsLeft
	if gs == x {
		s = x
		goto c
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if gt == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ai != -1 {
		goto aZ
	}
	n = h
a0:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cU = a6 + 1
	if cU < 0 {
		goto a1
	}
	gI = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if a6 == gI {
		goto a2
	}
	cV = cU
a3:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = cV
	gL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gM = 226
	*(*uint8)(unsafe.Add(a, uint32(gL+a6))) = uint8(gM)
	gN = *(*int32)(unsafe.Add(a, uint32(n)+184))
	a7 = gN - 1
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = a7
	gO = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(gO) < uint32(a7) {
		goto a4
	}
a5:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if gP == 0 {
		goto h
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	gR = Fn2989(m, d+44, gQ, 153, 2)
	a = m.M
	b = m.StepsLeft
	if gR == 0 {
		s = x
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	gS = *(*int32)(unsafe.Add(a, uint32(cW)+184))
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(cW)+184)) = gS + cX
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cY = a8 + cX
	if cY < 0 {
		goto a6
	}
	gV = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if a8 == gV {
		goto a7
	}
	cZ = cY
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cZ
	gY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	gZ = 99
	*(*uint8)(unsafe.Add(a, uint32(gY+a8))) = uint8(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(q)+184))
	a9 = g0 - 2
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = a9
	g1 = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(g1) < uint32(a9) {
		goto a9
	}
ba:
	c0 = 1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if g2 == 0 {
		s = c0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if c1 != 0 {
		goto bb
	}
bc:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ha)
	s = c0
c:
	m.G0 = L + 16
	y = s
	goto b
f:
	if C == 0 {
		y = u
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = d6
	hs = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = hs
	goto k
z:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d3)+74)) = uint8(d4)
	C = 0
	goto f
bd:
	m.StepsLeft = b - 1
	Fn10874(m, J, X)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	Fn10874(m, I, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bO = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aF
	if 16 <= U {
		goto bf
	}
	bS = U
bg:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bT = J + 1
	if bT < 0 {
		goto z
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if J == dZ {
		goto bh
	}
	X = bT
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = X
	if uint32(X) <= uint32(J) {
		goto bd
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bU == 0 {
		goto bj
	}
	d2 = bS&15 | 96
	*(*uint8)(unsafe.Add(a, uint32(bU+J))) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	C = 1
	goto f
bf:
	V = U
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bP = I + 1
	if bP < 0 {
		goto z
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if I == dV {
		goto bl
	}
	W = bP
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = W
	if uint32(W) <= uint32(I) {
		goto be
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bQ == 0 {
		goto bn
	}
	bR = 127
	if uint32(bR) <= uint32(V) {
		goto bo
	}
	aG = V
bp:
	dY = aG | 128
	*(*uint8)(unsafe.Add(a, uint32(bQ+I))) = uint8(dY)
	aH = V - aG
	if 15 < aH {
		V = aH
		goto bk
	}
	bS = aH
	goto bg
bl:
	m.StepsLeft = b - 1
	dW = Fn3002(m, bO, 1)
	a = m.M
	b = m.StepsLeft
	if dW != 0 {
		dX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		W = dX + 1
		goto bm
	}
	C = 0
	goto f
bn:
	C = 0
	goto f
bo:
	aG = bR
	goto bp
bh:
	m.StepsLeft = b - 1
	d0 = Fn3002(m, bO, 1)
	a = m.M
	b = m.StepsLeft
	if d0 != 0 {
		d1 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		X = d1 + 1
		goto bi
	}
	C = 0
	goto f
bj:
	C = 0
	goto f
an:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bV != 0 {
		goto bq
	}
br:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(ef)
	goto ao
bq:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+140))
	eb = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(ea+eb<<2))) = bV
	ec = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = ec + 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	goto br
au:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(eg)+74)) = uint8(eh)
	l = i
	goto a
aq:
	m.StepsLeft = b - 1
	ej = Fn11124(m, k+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ej == 0 {
		l = i
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bX = ek + 1
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = bY
	goto at
ay:
	ew = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	aL = ew + 1
	goto u
aw:
	b2 = base.B2i32(uint32(b1) <= 17)
	goto ax
az:
	b5 = 1
	goto aB
aA:
	K = 0
	goto i
w:
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(aK)+44)) = E
	b7 = E + 6
	if b7 < 0 {
		goto bs
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+300))
	eL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(eL-E) <= 5 {
		goto bt
	}
	b8 = b7
bu:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b8
	eO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eP = 152
	*(*uint8)(unsafe.Add(a, uint32(eO+E))) = uint8(eP)
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(eQ) < uint32(b9) {
		goto bv
	}
bw:
	eR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(eR+E)+1)) = eK
	eS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ca = 255
	cb = *(*int32)(unsafe.Add(a, uint32(aK)+48))
	if uint32(ca) <= uint32(cb) {
		goto bx
	}
	cc = cb
by:
	*(*uint8)(unsafe.Add(a, uint32(eS+E)+5)) = uint8(cc)
	K = 1
	goto i
bs:
	eI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(eI)+74)) = uint8(eJ)
	K = 0
	goto i
bt:
	m.StepsLeft = b - 1
	eM = Fn2959(m, b4, 6)
	a = m.M
	b = m.StepsLeft
	if eM != 0 {
		eN = *(*int32)(unsafe.Add(a, uint32(g)+20))
		b8 = eN + 6
		goto bu
	}
	K = 0
	goto i
bv:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = b9
	goto bw
bx:
	cc = ca
	goto by
aC:
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(eT)+74)) = uint8(eU)
	l = i
	goto a
aD:
	m.StepsLeft = b - 1
	eW = Fn11124(m, o+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eW == 0 {
		l = i
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ce = eX + 1
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = aN
	goto aG
aH:
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e2)+74)) = uint8(e3)
	l = i
	goto a
aI:
	m.StepsLeft = b - 1
	e5 = Fn11124(m, p+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		l = i
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cg = e6 + 1
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = aP
	goto aL
aM:
	fd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fe = 1
	*(*uint8)(unsafe.Add(a, uint32(fd)+74)) = uint8(fe)
	aS = 0
	goto x
aN:
	m.StepsLeft = b - 1
	fg = Fn2959(m, e+12, 5)
	a = m.M
	b = m.StepsLeft
	if fg != 0 {
		fh = *(*int32)(unsafe.Add(a, uint32(e)+20))
		cj = fh + 5
		goto aO
	}
	aS = 0
	goto x
aP:
	fj = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = fj + 1
	goto aQ
bz:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	ck = aQ - w
	if base.B2i32(ck < aQ) != base.B2i32(0 < w) {
		goto bz
	}
	cl = ck
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = aR
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(co))) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = aT
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cq = ab + 5
	if cq < 0 {
		goto bA
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)+300))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(fv-ab) <= 4 {
		goto bB
	}
	cr = cq
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cr
	fy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fz = 151
	*(*uint8)(unsafe.Add(a, uint32(fy+ab))) = uint8(fz)
	cs = *(*int32)(unsafe.Add(a, uint32(e)+184))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(fA) < uint32(cs) {
		goto bD
	}
bE:
	fB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(fB+ab)+1)) = fu
	ac = 1
	goto m
bA:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(fs)+74)) = uint8(ft)
	ac = 0
	goto m
bB:
	m.StepsLeft = b - 1
	fw = Fn2959(m, e+12, 5)
	a = m.M
	b = m.StepsLeft
	if fw != 0 {
		fx = *(*int32)(unsafe.Add(a, uint32(e)+20))
		cr = fx + 5
		goto bC
	}
	ac = 0
	goto m
bD:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = cs
	goto bE
aX:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+28)))
	if fC == 1 {
		goto bF
	}
	aW = ad
bG:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	cy = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cy != 0 {
		goto bH
	}
	af = 0
bI:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	if af == aX {
		goto bJ
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cz = aY + 1
	if cz < 0 {
		goto n
	}
	aZ = f + 12
	fV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aY == fV {
		goto bK
	}
	cA = cz
bL:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cA
	fY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fZ = 177
	*(*uint8)(unsafe.Add(a, uint32(fY+aY))) = uint8(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	a0 = f0 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = a0
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(f1) < uint32(a0) {
		goto bM
	}
bN:
	if uint32(af) < uint32(aX) {
		goto bO
	}
bP:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cG = a1 + 1
	if cG < 0 {
		goto n
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if a1 == ga {
		goto bQ
	}
	cH = cG
bR:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cH
	gd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ge = 226
	*(*uint8)(unsafe.Add(a, uint32(gd+a1))) = uint8(ge)
	gf = *(*int32)(unsafe.Add(a, uint32(f)+184))
	a2 = gf - 1
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = a2
	gg = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(gg) < uint32(a2) {
		goto bS
	}
bT:
	F = 1
g:
	if F == 0 {
		l = i
		goto a
	}
	goto aY
bF:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	fD = 212
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ct = ae + 5
	if ct < 0 {
		goto bU
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(fH-ae) <= 4 {
		goto bV
	}
	cu = ct
bW:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cu
	fK = 25498656
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if fL&1 != 0 {
		goto bX
	}
bY:
	fN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cv = fN + ae
	*(*int32)(unsafe.Add(a, uint32(cv)+1)) = fE
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(fD)
	cw = int32(*(*int8)(unsafe.Add(a, _consts[20])))
	if 0 <= cw {
		cx = cw
		goto bZ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(fO+ae)+1)))
	cx = fP + 2
bZ:
	fQ = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	fR = *(*int32)(unsafe.Add(a, uint32(j)+184))
	aU = fQ + (fR - cx)
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = aU
	fS = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(fS) < uint32(aU) {
		goto b0
	}
b1:
	aV = 1
A:
	if aV == 0 {
		l = i
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aW = fT
	goto bG
bU:
	fF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(fF)+74)) = uint8(fG)
	aV = 0
	goto A
bV:
	m.StepsLeft = b - 1
	fI = Fn2959(m, j+12, 5)
	a = m.M
	b = m.StepsLeft
	if fI != 0 {
		fJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
		cu = fJ + 5
		goto bW
	}
	aV = 0
	goto A
bX:
	fM = *(*int32)(unsafe.Add(a, uint32(j)+300))
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = fM + 1
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = aU
	goto b1
bH:
	fU = *(*int32)(unsafe.Add(a, uint32(cy)+52))
	af = fU
	goto bI
bJ:
	F = 1
	goto g
n:
	gh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(gh)+74)) = uint8(gi)
	F = 0
	goto g
bK:
	m.StepsLeft = b - 1
	fW = Fn2959(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if fW != 0 {
		fX = *(*int32)(unsafe.Add(a, uint32(f)+20))
		cA = fX + 1
		goto bL
	}
	F = 0
	goto g
bM:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = a0
	goto bN
bO:
	ag = af
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cB = ah + 4
	if cB < 0 {
		goto n
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(f2-ah) <= 3 {
		goto b3
	}
	cC = cB
b4:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cC
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	f6 = 178
	*(*uint8)(unsafe.Add(a, uint32(f5+ah))) = uint8(f6)
	cD = *(*int32)(unsafe.Add(a, uint32(f)+184))
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(f7) < uint32(cD) {
		goto b5
	}
b6:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cE = f8 + ah
	*(*uint16)(unsafe.Add(a, uint32(cE)+1)) = uint16(ag)
	f9 = int32(uint32(ag) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cE+3))) = uint8(f9)
	cF = ag + 1
	if aX != cF {
		ag = cF
		goto b2
	}
	goto bP
b3:
	m.StepsLeft = b - 1
	f3 = Fn2959(m, aZ, 4)
	a = m.M
	b = m.StepsLeft
	if f3 != 0 {
		f4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
		cC = f4 + 4
		goto b4
	}
	F = 0
	goto g
b5:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = cD
	goto b6
bQ:
	m.StepsLeft = b - 1
	gb = Fn2959(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if gb != 0 {
		gc = *(*int32)(unsafe.Add(a, uint32(f)+20))
		cH = gc + 1
		goto bR
	}
	F = 0
	goto g
bS:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = a2
	goto bT
b7:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	cI = -1
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cI
	cJ = L + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if aj == cI {
		goto B
	}
	cK = aj + 5
	if cK < aj {
		goto b8
	}
	if a4 != cK {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aj
	al = 1
o:
	if al == 0 {
		s = x
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cO = am - ai
	cP = 0
	if base.B2i32(cO < am)^base.B2i32(cP < ai) == cP {
		goto b9
	}
ca:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = a4
	ak = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cL = ak + 5
	if cL < 0 {
		goto cb
	}
	gw = *(*int32)(unsafe.Add(a, uint32(h)+300))
	gx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(gx-ak) <= 4 {
		goto cc
	}
	cM = cL
cd:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cM
	gA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gB = 151
	*(*uint8)(unsafe.Add(a, uint32(gA+ak))) = uint8(gB)
	cN = *(*int32)(unsafe.Add(a, uint32(h)+184))
	gC = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(gC) < uint32(cN) {
		goto ce
	}
cf:
	gD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(gD+ak)+1)) = gw
	al = 1
	goto o
cb:
	gu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(gu)+74)) = uint8(gv)
	al = 0
	goto o
cc:
	m.StepsLeft = b - 1
	gy = Fn2959(m, h+12, 5)
	a = m.M
	b = m.StepsLeft
	if gy != 0 {
		gz = *(*int32)(unsafe.Add(a, uint32(h)+20))
		cM = gz + 5
		goto cd
	}
	al = 0
	goto o
ce:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = cN
	goto cf
cg:
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	n = gF
	goto a0
b9:
	gE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = ai
	cQ = cO
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = an + (gE + 1)
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ
	if a5 == 0 {
		goto cg
	}
	ao = a5 + an
	if base.B2i32(a5 < 0) != base.B2i32(ao < an) {
		goto b7
	}
	cS = am - ao
	cT = 0
	if base.B2i32(cS < am)^base.B2i32(cT < ao) == cT {
		an = ao
		cQ = cS
		goto ch
	}
	goto ca
a1:
	gG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(gG)+74)) = uint8(gH)
	s = x
	goto c
a2:
	m.StepsLeft = b - 1
	gJ = Fn11124(m, n+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		s = x
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cV = gK + 1
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = a7
	goto a5
a6:
	gT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(gT)+74)) = uint8(gU)
	s = x
	goto c
a7:
	m.StepsLeft = b - 1
	gW = Fn11124(m, q+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		s = x
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cZ = gX + 1
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = a9
	goto ba
bb:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(ap)+140))
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)+144))
	*(*int32)(unsafe.Add(a, uint32(g3+g4<<2))) = c1
	g5 = *(*int32)(unsafe.Add(a, uint32(ap)+144))
	*(*int32)(unsafe.Add(a, uint32(ap)+144)) = g5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto bc
R:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if c2 != 0 {
		goto ci
	}
cj:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hg = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg
	goto S
ci:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+116))
	hc = *(*int32)(unsafe.Add(a, uint32(aq)+140))
	hd = *(*int32)(unsafe.Add(a, uint32(aq)+144))
	*(*int32)(unsafe.Add(a, uint32(hc+hd<<2))) = c2
	he = *(*int32)(unsafe.Add(a, uint32(aq)+144))
	*(*int32)(unsafe.Add(a, uint32(aq)+144)) = he + 1
	goto cj
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if c3 != 0 {
		goto ck
	}
cl:
	hl = *(*int32)(unsafe.Add(a, uint32(d)+72))
	hm = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ho = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	goto U
ck:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+80))
	hi = *(*int32)(unsafe.Add(a, uint32(ar)+140))
	hj = *(*int32)(unsafe.Add(a, uint32(ar)+144))
	*(*int32)(unsafe.Add(a, uint32(hi+hj<<2))) = c3
	hk = *(*int32)(unsafe.Add(a, uint32(ar)+144))
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = hk + 1
	goto cl
}
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var U uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, cV, c, cW, d, V, cX, cY, a5, cZ, c0, c1, a6, l, c2, c3 int32
	var r, c4, a7, c5, a8, a9, ba, c6, bb, bc, bd, be, bf, c7, c8, c9 int32
	var da, db, s, bg, dc, dd, bh, de, t, bi, df, bj, dg, bk, bl, dh int32
	var u, di, W, dj, dk, o, dl, k, bm, dm, dn, do, dp, dq, bn, v int32
	var dr, X, ds, B, dt, du, bo, dv, bp, bq, br, w, f, dw, Y, bs int32
	var bt, bu, Z, bv, aa, e, dx, ab, dy, bw, dz, bx, ac, dA, by, bz int32
	var bA, bB, ad, ae, dB, dC, dD, bC, bD, bE, bF, bG, bH, C, dE, dF int32
	var af, dG, bI, bJ, dH, i, ag, D, bK, dI, bL, bM, E, dJ, bN, bO int32
	var bP, bQ, ah, ai, aj, ak, al, dK, am, F, dL, an, ao, dM, bR, ap int32
	var bS, dN, dO, dP, dQ, bT, dR, dS, bU, dT, G, bV, dU, g, dV, dW int32
	var n, x, aq, dX, dY, bW, dZ, d0, d1, bX, bY, d2, bZ, d3, d4, d5 int32
	var d6, d7, d8, b0, d9, ea, b1, eb, b2, ec, ed, b3, ee, ef, eg, eh int32
	var ar, as, ei, ej, ek, el, em, at, au, en, eo, ep, eq, er, av, aw int32
	var es, et, eu, ev, ew, ax, ay, ex, ey, ez, eA, eB, az, aA, eC, eD int32
	var eE, eF, eG, aB, aC, eH, eI, eJ, eK, eL, aD, aE, eM, eN, eO, eP int32
	var eQ, aF, eR, eS, eT, b4, eU, eV, p, j, aG, H, b5, eW, b6, b7 int32
	var I, eX, b8, b9, ca, cb, aH, aI, aJ, aK, aL, eY, aM, J, eZ, aN int32
	var aO, e0, cc, aP, cd, e1, e2, e3, e4, ce, e5, cf, cg, e6, e7, ch int32
	var q, e8, y, e9, ci, fa, cj, ck, cl, fb, cm, cn, co, cp, fc, cq int32
	var fd, fe, ff, h, cr, aQ, aR, fg, aS, fh, cs, fi, fj, fk, fl, fm int32
	var z, fn, aT, fo, K, fp, fq, fr, ct, cu, cv, A, fs, ft, fu, cw int32
	var fv, fw, cx, fx, fy, cy, fz, fA, fB, fC, aU, fD, fE, cz, fF, cA int32
	var fG, fH, cB, fI, fJ, cC, fK, fL, fM, fN, aV, fO, fP, cD, fQ int32
	var fR, fS, cE, aW, L, fT, aX, cF, N, cG, cH, aY, fU, fV, fW, fX int64
	var fY, fZ, aZ, cI, O, cJ, f0, f1, f2, f3, P, f4, f5, cK, a0, Q int64
	var f6, a1, cL, R, cM, cN, a2, f7, f8, cO, f9, cP, ga, gb, cQ, S int64
	var cR, cS, cT, gc, gd, ge, gf, a3, cU, T int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = c4, dm, dq, dL, d8, eZ, e9, fh, fi, fm, fD, fF, fO, fQ
	a4 = 0
	cV = m.G0
	c = cV - 1136
	m.G0 = c
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3604)))
	if cW == a4 {
		goto G
	}
	d = l0 + 144
	V = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if V == 0 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX+V-1))))
	if cY != 0 {
		goto d
	}
	a5 = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	a6 = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c1+a5-a6))))
	*(*uint8)(unsafe.Add(a, uint32(cZ+c0))) = uint8(l)
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = c2 + a6
	c3 = m.G0
	r = c3 - 16
	m.G0 = r
	m.StepsLeft = b - 1
	c4 = Fn914(m, 25349928, r)
	a = m.M
	b = m.StepsLeft
	if uint32(l) < 127 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn10874(m, l, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cA = 8530192
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG+40)))
	m.StepsLeft = b - 1
	cB = Fn927(m, fH)
	a = m.M
	b = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, _consts[22]))
	if fI < 0 {
		goto J
	}
	m.StepsLeft = b - 1
	fJ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cC = fJ
K:
	fK = *(*int32)(unsafe.Add(a, _consts[23]))
	fL = *(*int32)(unsafe.Add(a, _consts[24]))
	fM = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if fM == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	fN = Fn1018(m, cA)
	a = m.M
	b = m.StepsLeft
	aV = 25925896
	m.StepsLeft = b - 1
	fO = Fn985(m, cA, fN, 1, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aV)
	a = m.M
	b = m.StepsLeft
L:
	m.StepsLeft = b - 1
	fP = Fn1018(m, cB)
	a = m.M
	b = m.StepsLeft
	cD = 25925896
	m.StepsLeft = b - 1
	fQ = Fn985(m, cB, fP, 1, cD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = fL
	*(*int32)(unsafe.Add(a, _consts[23])) = fK
	if base.B2i32(cC == 0) == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cw = 8530256
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv+40)))
	m.StepsLeft = b - 1
	cx = Fn927(m, fw)
	a = m.M
	b = m.StepsLeft
	fx = *(*int32)(unsafe.Add(a, _consts[22]))
	if fx < 0 {
		goto O
	}
	m.StepsLeft = b - 1
	fy = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cy = fy
P:
	fz = *(*int32)(unsafe.Add(a, _consts[23]))
	fA = *(*int32)(unsafe.Add(a, _consts[24]))
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if fB == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	fC = Fn1018(m, cw)
	a = m.M
	b = m.StepsLeft
	aU = 25925896
	m.StepsLeft = b - 1
	fD = Fn985(m, cw, fC, 1, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aU)
	a = m.M
	b = m.StepsLeft
Q:
	m.StepsLeft = b - 1
	fE = Fn1018(m, cx)
	a = m.M
	b = m.StepsLeft
	cz = 25925896
	m.StepsLeft = b - 1
	fF = Fn985(m, cx, fE, 1, cz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = fA
	*(*int32)(unsafe.Add(a, _consts[23])) = fz
	if base.B2i32(cy == 0) == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fu = m.G1
	*(*int32)(unsafe.Add(a, uint32(fu+40))) = aO
	goto v
a:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ft = m.G1
	*(*int32)(unsafe.Add(a, uint32(ft+40))) = bU
	goto w
W:
	fs = m.G1
	*(*int32)(unsafe.Add(a, uint32(fs+40))) = ao
	goto v
b:
	m.G0 = c + 1136
	m.StepsLeft = b
	return A
G:
	A = 1
	goto b
d:
	db = m.G0
	s = db - 16
	m.G0 = s
	switch int32(-16) {
	case 0:
		goto X
	case 1:
		o = 128
		goto e
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if bg != 0 {
		goto Y
	}
	bh = 127
Z:
	de = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	t = de
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(t) {
		goto ab
	}
	bi = t << 4
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[28]))))
	if df == bh {
		o = t
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[29]))))
	if bj != 127 {
		t = bj
		goto aa
	}
	m.StepsLeft = b - 1
	dg = Fn3719(m, 50)
	a = m.M
	b = m.StepsLeft
	bk = 66
	bl = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if bl == 0 {
		W = bk
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(dh+bl-1))))
	if base.B2i32(u == 0)|base.B2i32(u == 127) != 0 {
		W = bk
		goto x
	}
	if 127 <= uint32(u) {
		goto ac
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[30]))))
	W = di
x:
	m.StepsLeft = b - 1
	dj = Fn3719(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	m.StepsLeft = b - 1
	dk = Fn10873(m, 8451942, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = dk
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	c9 = 128
	*(*uint8)(unsafe.Add(a, uint32(c7+c8))) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = da + 1
	goto d
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bf != 0 {
		a5 = bf
		goto H
	}
	goto ad
af:
	be = 0
	m.StepsLeft = b - 1
	Fn10874(m, be, be)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bd = 0
	m.StepsLeft = b - 1
	Fn10874(m, bd, bd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fR = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	fS = *(*int64)(unsafe.Add(a, uint32(r)))
	cE = fR + fS*1000000000
	a7 = d - -64 + l<<3
	aW = *(*int64)(unsafe.Add(a, uint32(a7)))
	if uint64(cE) < uint64(aW) {
		goto ah
	}
	L = cE
ai:
	if l != 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = L
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if a9 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = a9 - 1
	fT = *(*int64)(unsafe.Add(a, uint32(d)+64))
	aX = fT
ak:
	cF = 9223372036854775807
	N = L - aX
	if uint64(cF) <= uint64(N) {
		goto al
	}
	cG = N
am:
	if 0 < N {
		goto an
	}
	cH = N
ao:
	if uint64(aX) < uint64(L) {
		goto ap
	}
	aY = cH
aq:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ba != 0 {
		goto ar
	}
as:
	*(*int64)(unsafe.Add(a, uint32(a7))) = 0
	bc = d + l<<3
	fV = *(*int64)(unsafe.Add(a, uint32(bc)+1104))
	*(*int64)(unsafe.Add(a, uint32(bc)+1104)) = fV + aY
	m.G0 = r + 16
	goto ae
ah:
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(c5)
	L = aW
	goto ai
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if a8 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = a8 - 1
	aX = aW
	goto ak
al:
	cG = cF
	goto am
an:
	cH = int64(-9223372036854775807 - 1)
	goto ao
ap:
	aY = cG
	goto aq
ar:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bb = c6 + ba*2176 + l<<3 - 2072
	fU = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = fU + aY
	goto as
at:
	dl = m.G0
	k = dl - 16
	m.G0 = k
	bm = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if bm == 0 {
		goto au
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+bm-1))))
	m.StepsLeft = b - 1
	dq = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	fY = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	fZ = *(*int64)(unsafe.Add(a, uint32(k)))
	aZ = fY + fZ*1000000000
	bn = 127
	v = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if dp == bn {
		goto av
	}
	if v == 0 {
		bo = bn
		goto y
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(dr+v-1))))
	if 127 <= uint32(X) {
		bo = X
		goto y
	}
	cI = *(*int64)(unsafe.Add(a, uint32(d - -64 + X<<3)))
	if uint64(cI) <= uint64(aZ) {
		goto aw
	}
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(ds)
	B = v
	O = cI
f:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	*(*uint8)(unsafe.Add(a, uint32(dt+B))) = uint8(o)
	du = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = du + 1
	if 127 <= uint32(o) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(d+o<<3)+64)) = O
	m.G0 = k + 16
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3604)))
	if dv != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn10874(m, t, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = s + 16
	goto at
X:
	o = 127
	goto e
Y:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc+bg-1))))
	bh = dd
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn10874(m, u, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn10874(m, o, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, bo, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	dm = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	fW = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	fX = *(*int64)(unsafe.Add(a, uint32(k)))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	B = dn
	O = fW + fX*1000000000
	goto f
av:
	B = v
	O = aZ
	goto f
aw:
	B = v
	O = aZ
	goto f
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+1132))
	ag = 0
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = D & 128
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bL = D & 15
	if bL == ag {
		ai = ag
		aj = ag
		goto g
	}
	bM = m.G1
	E = bM + 52
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dJ != bN&1073741823 {
		an = 63
		goto h
	}
	if D&3 != 1 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bO == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bO - 1
	ao = 0
az:
	if ao != 0 {
		goto W
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+1120))
	if dM != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+1120)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(c)+1132))
	m.StepsLeft = b - 1
	bU = Fn1044(m, dS)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto V
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dT != 0 {
		goto aC
	}
aD:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1104)))
	if ef == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 25404564
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1080)))
	if 3 <= uint32(eg) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 25400100
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+988)))
	if eh != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+980))
	as = c + 980
	if ar == as {
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+984))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ar
	ej = *(*int32)(unsafe.Add(a, uint32(c)+984))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+984)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+980)) = as
i:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+968)))
	if ek == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+840)) = 25404564
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c)+944)))
	if 2 < uint32(el) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+840)) = 25400100
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+852)))
	if em != 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+844))
	au = c + 844
	if at == au {
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+848))
	*(*int32)(unsafe.Add(a, uint32(en))) = at
	eo = *(*int32)(unsafe.Add(a, uint32(c)+848))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(c)+848)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = au
j:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+832)))
	if ep == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 25404564
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+808)))
	if 2 < uint32(eq) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 25400100
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+716)))
	if er != 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+708))
	aw = c + 708
	if av == aw {
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(es))) = av
	et = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+708)) = aw
k:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+696)))
	if eu == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 25404564
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+672)))
	if 2 < uint32(ev) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 25400100
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+580)))
	if ew != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+572))
	ay = c + 572
	if ax == ay {
		goto l
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+576))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ax
	ey = *(*int32)(unsafe.Add(a, uint32(c)+576))
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ay
l:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+560)))
	if ez == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 25404564
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+536)))
	if 2 < uint32(eA) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 25400100
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	if eB != 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+436))
	aA = c + 436
	if az == aA {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(eC))) = az
	eD = *(*int32)(unsafe.Add(a, uint32(c)+440))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = aA
m:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+424)))
	if eE == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 25404564
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	if 2 < uint32(eF) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 25400100
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	if eG != 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+300))
	aC = c + 300
	if aB == aC {
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(eH))) = aB
	eI = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = aC
n:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	if eJ == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25404564
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+264)))
	if 2 < uint32(eK) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25400100
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	if eL != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+164))
	aE = c + 164
	if aD == aE {
		goto o
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aD
	eN = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aE
o:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if eO == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25404564
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if 2 < uint32(eP) {
		goto a
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if eQ != 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aF == c+28 {
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aF
	eS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = eS
p:
	eT = *(*int32)(unsafe.Add(a, uint32(w)))
	if eT != 0 {
		p = 0
		goto A
	}
	b4 = 1
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3604)))
	if eU == 0 {
		p = b4
		goto A
	}
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3604)) = uint8(eV)
	p = b4
A:
	j = *(*int32)(unsafe.Add(a, uint32(c)+1132))
	aG = 0
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	b5 = H & 128
	eW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b6 = H & 15
	if b6 == aG {
		aI = aG
		aJ = aG
		goto q
	}
	b7 = m.G1
	I = b7 + 52
	eX = *(*int32)(unsafe.Add(a, uint32(I)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eX != b8&1073741823 {
		aN = 63
		goto r
	}
	if H&3 != 1 {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if b9 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = b9 - 1
	aO = 0
aE:
	if aO != 0 {
		goto T
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+1120))
	if e0 != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+1120)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if bq != cf {
		goto aH
	}
aI:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cg != 0 {
		goto aJ
	}
	ch = 127
aK:
	q = ch & 255
	e8 = m.G0
	y = e8 - 16
	m.G0 = y
	m.StepsLeft = b - 1
	e9 = Fn914(m, 25349928, y)
	a = m.M
	b = m.StepsLeft
	if uint32(q) < 127 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn10874(m, q, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bp = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = bp
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = 4294967296
	bq = c + 1128
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = bq
	m.StepsLeft = b - 1
	br = Fn1044(m, bp)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		dH = m.G1
		*(*int32)(unsafe.Add(a, uint32(dH+40))) = br
		goto w
	}
	w = l0 + 3596
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1104)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+976)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+968)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+840)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+832)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+704)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+696)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+560)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+296)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	dw = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 1116
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+2852))
	if Y == f {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+3596))
	if bs == 0 {
		goto c
	}
	bt = 8
	if uint32(bt) <= uint32(Y) {
		goto aM
	}
	bu = Y
aN:
	Z = l2 + 16
	bv = bs
	aa = a4
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 24 + aa*136
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	if dx == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bu = bt
	goto aN
aP:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cJ
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4
	dy = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cJ
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 1768
	*(*int32)(unsafe.Add(a, uint32(e))) = 25404564
	bw = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bw
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = f0
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = dz
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	*(*uint8)(unsafe.Add(a, uint32(e)+104)) = uint8(bx)
	ac = e + 88
	switch bx {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = bv
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = dA
	by = *(*int32)(unsafe.Add(a, uint32(l0)+3600))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = by
	bz = by + 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+8)))
	if bB != 0 {
		goto aT
	}
	ad = bA - 4
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+3600)) = ad
	if bB != 0 {
		goto C
	}
	ae = ad
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ae)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+20))
	m.StepsLeft = b - 1
	dD = m.T0[dC].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+3600))
	if dD != 0 {
		goto aW
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = bD - 4
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+8)))
	if bF != 0 {
		goto aX
	}
	bG = bE
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+3600)) = bG
	if bF == 0 {
		ae = bE
		goto aV
	}
C:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	C = *(*int32)(unsafe.Add(a, uint32(bH)+192))
	if C != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
a1:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+128)) = uint8(af)
	m.StepsLeft = b - 1
	Fn3763(m, l0, e, c+1116)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dG + af
	bI = aa + af
	if uint32(bu) <= uint32(bI) {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+3596))
	if bJ != 0 {
		bv = bJ
		aa = bI
		goto aO
	}
	goto c
aQ:
	f2 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = f3
	goto s
aR:
	f1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = f1
	goto s
aT:
	ad = 0
	goto aU
a2:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	bz = C + 1816
	goto aS
aW:
	if bC != 0 {
		goto a1
	}
	goto C
aX:
	bG = 0
	goto aY
aZ:
	dE = *(*int32)(unsafe.Add(a, uint32(C)+196))
	dF = *(*int32)(unsafe.Add(a, uint32(bH)+196))
	if dE == dF {
		goto a2
	}
	goto a0
h:
	ao = an
	goto az
g:
	ak = i + 4
a3:
	U++
	if U&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	dK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ak))), base.Ui32(al), base.Ui32(ai)))
	if al != dK {
		goto a3
	}
	am = 0
	if base.B2i32(bL == am)|base.B2i32(bK == am) == am {
		goto a4
	}
a5:
	F = 0
	if base.B2i32(dI == F)&base.B2i32(F <= al) != 0 {
		an = F
		goto h
	}
	dL = base.AtomicNotify(m, ak, int32(0), int32(1))
	an = F
	goto h
z:
	if bK != 0 {
		goto a6
	}
a7:
	bP = bN << 1 & (D << 29) >> 31 & 2147483647
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ah
	if ah == bM+124 {
		ai = bP
		aj = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ah-4))) = bQ
	ai = bP
	aj = E
	goto g
a6:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = i + 16
	goto a7
a4:
	*(*int32)(unsafe.Add(a, uint32(aj)+80)) = 0
	goto a5
aA:
	bR = 0
	ap = bR
	bS = bR
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+ap)))
	dP = *(*int32)(unsafe.Add(a, _consts[31]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+324))
	m.StepsLeft = b - 1
	m.T0[dQ].(func(*base.Module, int32))(m, dO)
	a = m.M
	b = m.StepsLeft
	bT = bS + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+1120))
	if uint32(bT) < uint32(dR) {
		ap = ap + 4
		bS = bT
		goto a8
	}
	goto aB
aC:
	G = c + 152
	bV = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dU == 0 {
		goto U
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dW = m.G0
	n = dW - 32
	m.G0 = n
	x = g + 144
	aq = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if aq == 0 {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+aq-1))))
	if dY != 0 {
		goto D
	}
	bW = aq
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	bX = 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d1+bW-bX))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+d0))) = uint8(bY)
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = d2 + bX
	m.StepsLeft = b - 1
	Fn3729(m, x, bY)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if bZ != 0 {
		bW = bZ
		goto ba
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	d5 = 128
	*(*uint8)(unsafe.Add(a, uint32(d3+d4))) = uint8(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	*(*int32)(unsafe.Add(a, uint32(g)+2404)) = d6 + 1
D:
	m.StepsLeft = b - 1
	d7 = Fn3718(m, x, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3730(m, x, d7)
	a = m.M
	b = m.StepsLeft
	P = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(n))) = P
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = P
	m.StepsLeft = b - 1
	d8 = Fn3478(m, G-128, dV, n)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if b0 != 0 {
		goto bb
	}
	b1 = 127
bc:
	m.StepsLeft = b - 1
	Fn3729(m, x, b1&255)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(g)+2388))
	if eb != 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+2404))
	if b2 == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+2400))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec+b2-1))))
	if ed != 128 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3731(m, x)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = n + 32
	b3 = bV + 1
	ee = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b3) < uint32(ee) {
		G = G + 136
		bV = b3
		goto a9
	}
	goto aD
bb:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+2384))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9+b0-1))))
	b1 = ea
	goto bc
r:
	aO = aN
	goto aE
q:
	aK = j + 4
bd:
	U++
	if U&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	eY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aK))), base.Ui32(aL), base.Ui32(aI)))
	if aL != eY {
		goto bd
	}
	aM = 0
	if base.B2i32(b6 == aM)|base.B2i32(b5 == aM) == aM {
		goto be
	}
bf:
	J = 0
	if base.B2i32(eW == J)&base.B2i32(J <= aL) != 0 {
		aN = J
		goto r
	}
	eZ = base.AtomicNotify(m, aK, int32(0), int32(1))
	aN = J
	goto r
B:
	if b5 != 0 {
		goto bg
	}
bh:
	ca = b8 << 1 & (H << 29) >> 31 & 2147483647
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aH
	if aH == b7+124 {
		aI = ca
		aJ = I
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aH-4))) = cb
	aI = ca
	aJ = I
	goto q
bg:
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = j + 16
	goto bh
be:
	*(*int32)(unsafe.Add(a, uint32(aJ)+80)) = 0
	goto bf
aF:
	cc = 0
	aP = cc
	cd = cc
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+aP)))
	e3 = *(*int32)(unsafe.Add(a, _consts[31]))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+324))
	m.StepsLeft = b - 1
	m.T0[e4].(func(*base.Module, int32))(m, e2)
	a = m.M
	b = m.StepsLeft
	ce = cd + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+1120))
	if uint32(ce) < uint32(e5) {
		aP = aP + 4
		cd = ce
		goto bi
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+cg-1))))
	ch = e7
	goto aK
bj:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if fc != 0 {
		A = p
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if cq == 0 {
		A = p
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+cq-1))))
	if fe != 128 {
		A = p
		goto b
	}
	ff = m.G0
	h = ff - 16
	m.G0 = h
	cr = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if cr != 0 {
		goto bk
	}
	cu = 0
	m.StepsLeft = b - 1
	Fn10874(m, cu, cu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	cp = 0
	m.StepsLeft = b - 1
	Fn10874(m, cp, cp)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	co = 0
	m.StepsLeft = b - 1
	Fn10874(m, co, co)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	f4 = int64(*(*int32)(unsafe.Add(a, uint32(y)+8)))
	f5 = *(*int64)(unsafe.Add(a, uint32(y)))
	cK = f4 + f5*1000000000
	ci = d - -64 + q<<3
	a0 = *(*int64)(unsafe.Add(a, uint32(ci)))
	if uint64(cK) < uint64(a0) {
		goto bn
	}
	Q = cK
bo:
	if q != 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = Q
	ck = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if ck == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ck - 1
	f6 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	a1 = f6
bq:
	cL = 9223372036854775807
	R = Q - a1
	if uint64(cL) <= uint64(R) {
		goto br
	}
	cM = R
bs:
	if 0 < R {
		goto bt
	}
	cN = R
bu:
	if uint64(a1) < uint64(Q) {
		goto bv
	}
	a2 = cN
bw:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if cl != 0 {
		goto bx
	}
by:
	*(*int64)(unsafe.Add(a, uint32(ci))) = 0
	cn = d + q<<3
	f8 = *(*int64)(unsafe.Add(a, uint32(cn)+1104))
	*(*int64)(unsafe.Add(a, uint32(cn)+1104)) = f8 + a2
	m.G0 = y + 16
	goto bj
bn:
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(fa)
	Q = a0
	goto bo
bp:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cj == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = cj - 1
	a1 = a0
	goto bq
br:
	cM = cL
	goto bs
bt:
	cN = int64(-9223372036854775807 - 1)
	goto bu
bv:
	a2 = cM
	goto bw
bx:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cm = fb + cl*2176 + q<<3 - 2072
	f7 = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(cm))) = f7 + a2
	goto by
bz:
	A = p
	goto b
E:
	m.StepsLeft = b - 1
	Fn10874(m, cv, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	aQ = cr - 1
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = aQ
	if aQ == 0 {
		goto F
	}
	aR = aQ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+2256))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(fg+aR-1))))
	if uint32((aS-127)&255) < 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = aR - 1
	if aS != 0 {
		goto bB
	}
	cO = *(*int64)(unsafe.Add(a, uint32(d)+1088))
	m.StepsLeft = b - 1
	fh = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int64)(unsafe.Add(a, uint32(d)+1096))
	cP = 9223372036854775807
	ga = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	gb = *(*int64)(unsafe.Add(a, uint32(h)))
	cQ = ga + gb*1000000000
	S = cQ - cO
	if uint64(cP) <= uint64(S) {
		goto bC
	}
	cR = S
bD:
	if 0 < S {
		goto bE
	}
	cS = S
bF:
	if uint64(cO) < uint64(cQ) {
		goto bG
	}
	cT = cS
bH:
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = f9 + cT
	cs = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if cs == 0 {
		goto bI
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk+cs-1))))
	m.StepsLeft = b - 1
	fm = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	ge = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	gf = *(*int64)(unsafe.Add(a, uint32(h)))
	a3 = ge + gf*1000000000
	z = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if fl == 127 {
		goto bJ
	}
	if z == 0 {
		goto bK
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(fn+z-1))))
	if 127 <= uint32(aT) {
		cv = aT
		goto E
	}
	cU = *(*int64)(unsafe.Add(a, uint32(d - -64 + aT<<3)))
	if uint64(cU) <= uint64(a3) {
		goto bL
	}
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(fo)
	K = z
	T = cU
u:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(fp+K))) = uint8(fq)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = T
	fr = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = fr + 1
bM:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if ct != 0 {
		aR = ct
		goto bA
	}
F:
	m.G0 = h + 16
	goto bz
bB:
	m.StepsLeft = b - 1
	Fn3730(m, d, aS)
	a = m.M
	b = m.StepsLeft
	goto bM
bC:
	cR = cP
	goto bD
bE:
	cS = int64(-9223372036854775807 - 1)
	goto bF
bG:
	cT = cR
	goto bH
bI:
	m.StepsLeft = b - 1
	fi = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	gc = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	gd = *(*int64)(unsafe.Add(a, uint32(h)))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	K = fj
	T = gc + gd*1000000000
	goto u
bJ:
	K = z
	T = a3
	goto u
bK:
	cv = 127
	goto E
bL:
	K = z
	T = a3
	goto u
O:
	cy = 0
	goto P
R:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto S
J:
	cC = 0
	goto K
M:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto N
}
func Fn4299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, v, ea, c, d, J, K, cd, eb, ce, ec, k, W, cf, cg, ch int32
	var ci, a6, at, X, a7, a8, cj, ck, cl, cm, w, au, av, ed, ee, ef int32
	var cn, co, cp, eg, g, cq, cr, l, L, N, Y, cs, ct, Z, a9, cu int32
	var cv, ba, cw, cx, cy, cz, bb, bc, cA, cB, cC, bd, aw, eh, ei, cD int32
	var n, ax, be, cE, cF, bf, bg, bh, ay, cG, bi, bj, O, x, P, Q int32
	var aa, cH, cI, ab, bk, cJ, cK, bl, cL, cM, cN, cO, bm, bn, cP, cQ int32
	var cR, az, bo, ej, cS, cT, bp, ek, bq, cU, cV, br, el, cW, o, aA int32
	var bs, cX, cY, bt, bu, bv, aB, cZ, bw, bx, aC, em, en, ac, c0, c1 int32
	var c2, eo, c3, c4, by, c5, c6, bz, c7, ep, eq, c8, y, p, i, z int32
	var H, er, bA, c9, da, db, es, bB, dc, dd, et, eu, de, ev, ew, A int32
	var ad, ae, af, ag, aD, df, ex, dg, ey, ez, dh, di, dj, aE, dk, dl int32
	var eA, eB, bC, eC, R, aF, aG, aH, aI, aJ, dm, bD, eD, aK, eE, aL int32
	var eF, eG, aM, bE, bF, bG, eH, eI, bH, h, bI, S, bJ, eJ, aN, dn int32
	var ah, ai, do, e, aj, eK, dp, eL, eM, eN, ak, al, dq, dr, q, aO int32
	var ds, dt, du, eO, dv, eP, eQ, bK, dw, dx, dy, eR, dz, eS, eT, am int32
	var an, bL, bM, dA, eU, dB, dC, ao, aP, eV, eW, aQ, bN, bO, bP, eX int32
	var eY, bQ, aR, bR, dD, eZ, e0, bS, e1, B, bT, e2, e3, C, bU, e4 int32
	var e5, D, bV, e6, e7, e8, dE, dF, e9, fa, aS, fb, fc, aT, bW, bX int32
	var bY, fd, fe, bZ, r, aU, I, dG, E, dH, dI, b0, b1, dJ, dK, dL int32
	var dM, b2, dN, b3, dO, dP, dQ, dR, dS, dT, dU, ff, F, b4, fg, T int32
	var dV, dW, dX, b5, b6, aV, ap, fh, dY, fi, aq, aW, fj, aX, f, fk int32
	var j, aY, b7, fl, fm, G, b8, fn, ar, fo, fp, dZ, s, fq, fr, U int32
	var b9, aZ, fs, ft, d0, d1, t, ca, fu, as, fv, fw, d2, u, fx, fy int32
	var V, cb, a0, fz, fA, a1, a2, a3, fB int32
	var cc, d3, d4, a4, d5, d6, fC, d7, d8, fD, d9 int64
	_, _, _ = em, eC, fB
	a5 = l6
	v = 0
	ea = m.G0
	c = ea - 272
	m.G0 = c
	if l1 == 28672 {
		goto N
	}
	d = l1
O:
	if d < 0 {
		goto d
	}
	if uint32(d) < 76 {
		J = v
		K = 4
		goto f
	}
	if uint32(d) < 4096 {
		goto d
	}
	if uint32(d) < 4123 {
		goto P
	}
	if uint32(d) < 8192 {
		goto d
	}
	if d == 8192 {
		goto Q
	}
	if uint32(d) < 12288 {
		goto d
	}
	if d == 12288 {
		goto R
	}
	if uint32(d) < 16384 {
		goto d
	}
	if uint32(d) < 16398 {
		goto S
	}
	if d&2147483646 != 28672 {
		goto d
	}
	J = -28672
	K = 252
f:
	cd = *(*int32)(unsafe.Add(a, uint32((J+d)<<3+K<<2)+uint32(_consts[32])))
	if cd == 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cd<<2)+uint32(_consts[32])))
	ce = 0
	ec = m.G0
	k = ec - 16
	m.G0 = k
	W = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	cf = eb + 25550928
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cf
	if l2 == ce {
		g = W
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cg == 0 {
		g = W
		goto c
	}
	ch = cg
	ci = l2
	a6 = 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = ch
	X = ci + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((at-65)&255) < 26 {
		goto V
	}
	a7 = at
W:
	a8 = a7 & 255
	switch a8 - 32 {
	case 0, 13:
		goto u
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto X
	default:
	}
	if a8 == 95 {
		goto u
	}
X:
	if 4 < uint32((a7-9)&255) {
		goto Y
	}
u:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cj != 0 {
		at = cj
		X = X + 1
		goto U
	}
	cm = a6
Z:
	if cm < 2 {
		g = W
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	av = int32(uint32(au) >> 1)
	if uint32(au) <= 161 {
		goto aa
	}
	if uint32(au) <= 215 {
		goto ab
	}
	if uint32(au) <= 251 {
		goto ac
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if av == 126 {
		goto ad
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	g = eg | (co<<16 | cp<<24 | cn<<8)
c:
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if cq != 25542640 {
		goto ae
	}
af:
	m.G0 = k + 16
	if g != -1 {
		goto ag
	}
d:
	cr = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr
v:
	m.G0 = c + 272
	m.StepsLeft = b
	return
ag:
	l = 0
	if d < l {
		n = l
		goto a
	}
	if uint32(d) < 76 {
		L = l
		N = 4
		goto g
	}
	if uint32(d) < 4096 {
		n = l
		goto a
	}
	if uint32(d) < 4123 {
		goto ah
	}
	if uint32(d) < 8192 {
		n = l
		goto a
	}
	if d == 8192 {
		goto ai
	}
	if uint32(d) < 12288 {
		n = l
		goto a
	}
	if d == 12288 {
		goto aj
	}
	if uint32(d) < 16384 {
		n = l
		goto a
	}
	if uint32(d) < 16398 {
		goto ak
	}
	if d&2147483646 != 28672 {
		n = l
		goto a
	}
	L = -28672
	N = 252
g:
	Y = *(*int32)(unsafe.Add(a, uint32(N<<2+(d+L)<<3)+uint32(_consts[32])))
	if Y == 0 {
		goto h
	}
	cs = 2
	ct = Y + cs
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<(uint(cs)%32))+uint32(_consts[33])))
	if Z <= 15 {
		goto al
	}
	bb = ct
	bc = Y<<2 + 25544888
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g < cA {
		goto h
	}
	if g == cA {
		goto an
	}
	cB = bb + 1
	if cB < Y+Z-14 {
		bb = cB
		bc = bc + 4
		goto am
	}
h:
	ax = 0
ao:
	if ax != 0 {
		goto ap
	}
aq:
	O = 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 0
	if d < x {
		o = x
		goto b
	}
	if uint32(d) < 76 {
		P = x
		Q = 4
		goto i
	}
	if uint32(d) < 4096 {
		o = x
		goto b
	}
	if uint32(d) < 4123 {
		goto as
	}
	if uint32(d) < 8192 {
		o = x
		goto b
	}
	if d == 8192 {
		goto at
	}
	if uint32(d) < 12288 {
		o = x
		goto b
	}
	if d == 12288 {
		goto au
	}
	if uint32(d) < 16384 {
		o = x
		goto b
	}
	if uint32(d) < 16398 {
		goto av
	}
	if d&2147483646 != 28672 {
		o = x
		goto b
	}
	P = -28672
	Q = 252
i:
	aa = *(*int32)(unsafe.Add(a, uint32(Q<<2+(d+P)<<3)+uint32(_consts[32])))
	if aa == 0 {
		goto j
	}
	cH = 2
	cI = aa + cH
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<(uint(cH)%32))+uint32(_consts[33])))
	if ab <= 15 {
		goto aw
	}
	bm = cI
	bn = aa<<2 + 25544888
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if g < cP {
		goto j
	}
	if g == cP {
		goto ay
	}
	cQ = bm + 1
	if cQ < aa+ab-14 {
		bm = cQ
		bn = bn + 4
		goto ax
	}
j:
	aA = 0
az:
	if aA == 0 {
		goto aA
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if base.B2i32(bs == 0)|base.B2i32(bs != cX) != 0 {
		bw = bs
		bx = cX
		goto w
	}
	cY = 1
	bt = l2 + cY
	bu = aA + cY
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if aB == 0 {
		bw = aB
		bx = bv
		goto w
	}
	cZ = 1
	if aB == bv {
		bt = bt + cZ
		bu = bu + cZ
		goto aB
	}
	bw = aB
	bx = bv
w:
	if bw-bx != 0 {
		O = O + 1
		goto ar
	}
aC:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aC
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cc
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(c))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	m.StepsLeft = b - 1
	em = Fn8732(m, c, l1, g, c+152)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if aC < en {
		a2 = v
		a3 = aC
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c0 == 1 {
		goto aD
	}
	if ac != 0 {
		goto x
	}
	a1 = v
q:
	m.StepsLeft = b - 1
	Fn4305(m, c, l3, a5, l4, l7)
	a = m.M
	b = m.StepsLeft
	a2 = a1
	a3 = 1
p:
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b - 1
	fB = Fn8674(m, c)
	a = m.M
	b = m.StepsLeft
	goto v
N:
	d = 4106
	goto O
P:
	J = -4096
	K = 158
	goto f
Q:
	J = -8192
	K = 214
	goto f
R:
	J = -12288
	K = 218
	goto f
S:
	J = -16384
	K = 222
	goto f
Y:
	if a6&1 == 0 {
		g = W
		goto c
	}
	m.StepsLeft = b - 1
	ck = Fn8531(m, k, a8)
	a = m.M
	b = m.StepsLeft
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cl != 0 {
		ch = cl
		ci = X
		a6 = ck
		goto T
	}
	cm = ck
	goto Z
V:
	a7 = at | 32
	goto W
aa:
	g = av - 16
	goto c
ab:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	g = ed | av<<8 - 20736
	goto c
ac:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	g = ee | (av<<16 | ef<<8) - 7077888
	goto c
ad:
	g = co<<8 | cp<<16 | cn
	goto c
ae:
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
	goto af
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if c4 == 0 {
		a1 = v
		goto q
	}
	by = 0
	c5 = base.B2i32(c4 != by)
	d3 = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = d3
	c6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = c + 236
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l7
	bz = l5 + 4
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(a5)
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c + 220
	ep = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eq = base.I32_div_s(c0, int32(2))
	c8 = eq - c7
	y = by
	p = v
	i = v
	z = c8
	H = -1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y <= H {
		goto aE
	}
	if z < c8 {
		goto aF
	}
	if p < ep {
		goto aG
	}
	if i == 0 {
		a1 = c5
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	m.StepsLeft = b - 1
	m.T0[ew].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = c5
	goto q
aA:
	c3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3
	goto v
a:
	ax = n
	goto ao
ah:
	L = -4096
	N = 158
	goto g
ai:
	L = -8192
	N = 214
	goto g
aj:
	L = -12288
	N = 218
	goto g
ak:
	L = -16384
	N = 222
	goto g
z:
	bd = 0
	aw = *(*int32)(unsafe.Add(a, uint32(cC<<2)+uint32(_consts[32])))
	if base.B2i32(aw == bd)|0 != 0 {
		n = bd
		goto a
	}
	eh = int32(*(*int8)(unsafe.Add(a, uint32(aw)+uint32(_consts[34]))))
	if eh <= l {
		n = bd
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[35]))))
	if ei != 0 {
		goto aH
	}
	cD = 0
aI:
	n = cD
	goto a
al:
	if Z <= 0 {
		goto h
	}
	a9 = ct
	cu = Z + 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = a9 << 2
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[32])))
	if g < ba {
		goto h
	}
	cw = a9 + 2
	cx = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[33])))
	if g < cx {
		cC = cw + g - ba
		goto z
	}
	cy = 1
	cz = cu - cy
	if cy < cz {
		a9 = cw - ba + cx
		cu = cz
		goto aJ
	}
	goto h
an:
	cC = bb + Z - 16
	goto z
aH:
	cD = aw + 25567233
	goto aI
ap:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if base.B2i32(be == 0)|base.B2i32(be != cE) != 0 {
		bi = be
		bj = cE
		goto A
	}
	cF = 1
	bf = l2 + cF
	bg = ax + cF
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if ay == 0 {
		bi = ay
		bj = bh
		goto A
	}
	cG = 1
	if ay == bh {
		bf = bf + cG
		bg = bg + cG
		goto aK
	}
	bi = ay
	bj = bh
A:
	if bi-bj == 0 {
		goto aC
	}
	goto aq
b:
	aA = o
	goto az
as:
	P = -4096
	Q = 158
	goto i
at:
	P = -8192
	Q = 214
	goto i
au:
	P = -12288
	Q = 218
	goto i
av:
	P = -16384
	Q = 222
	goto i
B:
	az = 0
	bo = *(*int32)(unsafe.Add(a, uint32(cR<<2)+uint32(_consts[32])))
	if base.B2i32(bo == az)|base.B2i32(O < az) != 0 {
		o = az
		goto b
	}
	ej = int32(*(*int8)(unsafe.Add(a, uint32(bo)+uint32(_consts[34]))))
	if ej <= O {
		o = az
		goto b
	}
	cS = bo + 25567233
	if O != 0 {
		goto aL
	}
	br = cS
aM:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if el != 0 {
		goto aN
	}
	cW = 0
aO:
	o = cW
	goto b
aw:
	if ab <= 0 {
		goto j
	}
	bk = cI
	cJ = ab + 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = bk << 2
	bl = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[32])))
	if g < bl {
		goto j
	}
	cL = bk + 2
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[33])))
	if g < cM {
		cR = cL + g - bl
		goto B
	}
	cN = 1
	cO = cJ - cN
	if cN < cO {
		bk = cL - bl + cM
		cJ = cO
		goto aP
	}
	goto j
ay:
	cR = bm + ab - 16
	goto B
aL:
	cT = O + 1
	bp = cS
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ek = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cU = ek + bp + bq
	cV = cT - bq
	if uint32(bq) < uint32(cV) {
		cT = cV
		bp = cU
		goto aQ
	}
	br = cU
	goto aM
aN:
	cW = br
	goto aO
aD:
	c1 = 0
	if ac == c1 {
		a2 = v
		a3 = c1
		goto p
	}
	c2 = 0
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if eo == c2 {
		a2 = v
		a3 = c2
		goto p
	}
	goto x
r:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	bD = base.I32_extend16_s(dm)
	if dm&17 != 0 {
		aK = 0
		goto C
	}
	if bD&2 != 0 {
		aK = R + 6
		goto C
	}
	eD = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aK = eD
C:
	eE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l7)))
	eF = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if uint32(eF) <= 11 {
		goto aR
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bF = (0-bE)&7 + bE
	bG = bF + 12
	eH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if base.B2i32(uint32(eH) < uint32(bG))|base.B2i32(uint32(bG) < uint32(bE)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bG
	if bF != 0 {
		h = bF
		goto aS
	}
D:
	m.StepsLeft = b - 1
	eI = Fn2611(m, aL, 12)
	a = m.M
	b = m.StepsLeft
	bH = eI
aT:
	if bH == 0 {
		goto aU
	}
	h = bH
aS:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bI
	if bD < bI {
		goto aV
	}
	S = bD >> 5
aW:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if S <= bJ {
		dE = bI
		dF = bJ
		goto aX
	}
	m.StepsLeft = b - 1
	eJ = Fn11164(m, l7, S, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = eJ
	aN = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 1
	ah = aN + dn
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aK+aN<<(uint(dn)%32)))))
	if ai&64512 != 55296 {
		e = ai
		aj = ah
		goto s
	}
	if ah == S {
		e = ai
		aj = ah
		goto s
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(aK+ah<<1))))
	if do&64512 != 56320 {
		e = ai
		aj = ah
		goto s
	}
	e = ai<<10 + do - 56613888
	aj = aN + 2
s:
	m.StepsLeft = b - 1
	Fn4273(m, c+156, e)
	a = m.M
	b = m.StepsLeft
	if a5&c7 != 0 {
		goto aZ
	}
	bL = e
a0:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bM < dA {
		goto a1
	}
	dB = dA << 1
	if 1073741823 < uint32(dB) {
		goto E
	}
	dC = dB | 1
	ao = dC << 2
	if ao < 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l7)))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	if uint32(eV) < uint32(ao) {
		goto a2
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ == 0 {
		goto F
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bO = (0-bN)&7 + bN
	bP = bO + ao
	eX = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if base.B2i32(uint32(eX) < uint32(bP))|base.B2i32(uint32(bP) < uint32(bN)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bP
	if bO != 0 {
		aR = bO
		goto a3
	}
F:
	m.StepsLeft = b - 1
	eY = Fn2611(m, aP, ao)
	a = m.M
	b = m.StepsLeft
	bQ = eY
a4:
	if bQ == 0 {
		goto a5
	}
	aR = bQ
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < bR {
		goto a6
	}
	bS = bR
a7:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bS + 1
	*(*int32)(unsafe.Add(a, uint32(aR+bS<<2))) = bL
a8:
	if aj < S {
		aN = aj
		goto aY
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)))
	dE = e7 & 1073741823
	dF = e8
aX:
	m.StepsLeft = b - 1
	e9 = Fn4301(m, c+156)
	a = m.M
	b = m.StepsLeft
	fa = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	if uint32(fb) <= 27 {
		goto a9
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT == 0 {
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bX = (0-bW)&7 + bW
	bY = bX + 28
	fd = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if base.B2i32(uint32(fd) < uint32(bY))|base.B2i32(uint32(bY) < uint32(bW)) != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bY
	if bX != 0 {
		r = bX
		goto ba
	}
G:
	m.StepsLeft = b - 1
	fe = Fn2611(m, aS, 28)
	a = m.M
	b = m.StepsLeft
	bZ = fe
bb:
	if bZ == 0 {
		goto bc
	}
	r = bZ
ba:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = e9
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = dF
	aU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if aU == 0 {
		aV = bz
		ap = bz
		goto t
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	a4 = int64(uint64(d4) >> 32)
	I = base.I32_wrap_i64(a4)
	if I <= 0 {
		goto bd
	}
	dG = base.I32_wrap_i64(d4)
	E = aU
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	d6 = int64(uint64(d5) >> 32)
	if d6 == a4 {
		goto be
	}
	dS = base.I32_wrap_i64(d6)
	if dS < I {
		goto I
	}
	if dS <= I {
		goto e
	}
bf:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dT != 0 {
		E = dT
		goto H
	}
	b6 = E
bg:
	aV = b6
	ap = b6 + 4
t:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = r
	fh = *(*int32)(unsafe.Add(a, uint32(l5)))
	dY = *(*int32)(unsafe.Add(a, uint32(fh)))
	if dY != 0 {
		goto bh
	}
	aq = r
bi:
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	fj = base.B2i32(aW == aq)
	*(*uint8)(unsafe.Add(a, uint32(aq)+12)) = uint8(fj)
	if aW == aq {
		goto l
	}
	aX = aq
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if fk != 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if aY == f {
		goto bk
	}
	if aY == 0 {
		goto J
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+12)))
	if ft != 0 {
		goto J
	}
	d0 = aY
bl:
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(d1)
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(base.B2i32(aW == j))
	*(*uint8)(unsafe.Add(a, uint32(d0)+12)) = uint8(d1)
	if j != aW {
		aX = j
		goto bj
	}
l:
	fA = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = fA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 0
	y = aF
	p = aG
	i = aH
	z = aI
	H = aJ
	goto y
m:
	if i == 0 {
		goto bm
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if dg&1 != 0 {
		goto bn
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dh = base.I32_extend16_s(dg)
	if dh < 0 {
		goto bo
	}
	di = int32(uint32(dh&65504) >> 5)
bp:
	dj = di
bq:
	aE = i
	dk = dj
br:
	dl = 0
	if uint32(A) <= 65535 {
		goto bs
	}
	if 1114111 < uint32(A) {
		bC = 0
		goto K
	}
	eA = A&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+270)) = uint16(eA)
	eB = int32(uint32(A)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+268)) = uint16(eB)
	bC = 2
K:
	m.StepsLeft = b - 1
	eC = Fn8759(m, aE, dl, dk, c+268, dl, bC)
	a = m.M
	b = m.StepsLeft
	R = aE
	aF = ad
	aG = ae
	aH = aE
	aI = af
	aJ = ag
	goto r
aE:
	A = y
	ad = y + 1
	ae = p
	af = z
	ag = H
	goto m
aF:
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = 1
	c9 = z + bA
	da = er + c9<<3
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	es = *(*int32)(unsafe.Add(a, uint32(da+4)))
	A = db
	ad = db + bA
	ae = p
	af = c9
	ag = es - bA
	goto m
L:
	A = dc
	ad = y
	ae = bB
	af = z
	ag = H
	goto m
aG:
	bB = p + 1
	dc = -1
	if p < 0 {
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	et = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if et <= p {
		goto L
	}
	eu = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = *(*int32)(unsafe.Add(a, uint32(p<<2+eu)))
	if de == 0 {
		A = dc
		ad = y
		ae = bB
		af = z
		ag = H
		goto m
	}
	R = de
	aF = y
	aG = bB
	aH = i
	aI = z
	aJ = H
	goto r
bm:
	m.StepsLeft = b - 1
	aD = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		ex = 2
		*(*uint16)(unsafe.Add(a, uint32(aD)+4)) = uint16(ex)
		*(*int32)(unsafe.Add(a, uint32(aD))) = 25837860
		aE = aD
		dk = 0
		goto br
	}
	df = 0
	R = df
	aF = ad
	aG = ae
	aH = df
	aI = af
	aJ = ag
	goto r
bn:
	ey = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ey)
	dj = 0
	goto bq
bo:
	di = ez
	goto bp
bs:
	*(*uint16)(unsafe.Add(a, uint32(c)+268)) = uint16(A)
	bC = 1
	goto K
a5:
	e5 = m.G0
	D = e5 - 1056
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 8398187
	bV = D + 32
	m.StepsLeft = b - 1
	Fn3720(m, bV, 8452071, D+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	e6 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, e6, 8631474, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bV
	base.Wasm_trap_unreachable()
	for {
	}
E:
	e3 = m.G0
	C = e3 - 1056
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 8398187
	bU = C + 32
	m.StepsLeft = b - 1
	Fn3720(m, bU, 8452071, C+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	e4 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, e4, 8631474, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bU
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	e1 = m.G0
	B = e1 - 1056
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 8402548
	bT = B + 32
	m.StepsLeft = b - 1
	Fn3720(m, bT, 8452071, B+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	e2 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, e2, 8631474, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bT
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	eG = Fn2612(m, aL, 12)
	a = m.M
	b = m.StepsLeft
	bH = eG
	goto aT
aV:
	S = eE
	goto aW
aZ:
	if uint32(e) <= 55295 {
		goto bt
	}
	if uint32(e) <= 65535 {
		goto bu
	}
	if 1114111 < uint32(e) {
		ak = 3596
		goto n
	}
	if 919551 < uint32(e) {
		ak = 13540
		goto n
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[37]))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+eM<<1)+uint32(_consts[38]))))
	ak = e&31 + eN<<2
n:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[38]))))
	if al&8 == 0 {
		goto bv
	}
	dq = int32(uint32(al)>>3) & 8190
	dr = int32(*(*int16)(unsafe.Add(a, uint32(dq)+uint32(_consts[39]))))
	if 0 <= dr {
		goto bw
	}
	if e == 73 {
		goto bx
	}
	if e == 304 {
		am = e
		goto k
	}
bw:
	q = dr & 65535
	if q&512 != 0 {
		am = e
		goto k
	}
	aO = dq + 25593970
	if q&16 != 0 {
		goto by
	}
	ds = 0
bz:
	if ds == 0 {
		goto bA
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[40]))))
	du = 0
	if q&256 == du {
		goto bB
	}
	dv = aO + dt<<2
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(dv)+2)))
	bK = eP<<16 | eQ
bC:
	if q&1024 != 0 {
		goto bD
	}
	dw = bK
bE:
	an = e + dw
o:
	bL = an
	goto a0
k:
	an = am
	goto o
bt:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[38]))))
	ak = e&31 + eK<<2
	goto n
bu:
	if uint32(e) < 56320 {
		goto bF
	}
	dp = 0
bG:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+dp)+uint32(_consts[38]))))
	ak = e&31 + eL<<2
	goto n
bF:
	dp = 640
	goto bG
bv:
	if al&2 == 0 {
		am = e
		goto k
	}
	an = e + base.I32_extend16_s(al)>>7
	goto o
bx:
	an = 105
	goto o
M:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(dx)%32))^int64(int32(-1)))&q)+uint32(_consts[40]))))
	if q&256 == 0 {
		goto bH
	}
	dz = aO + dy<<2
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(dz)+2)))
	am = eS<<16 | eT
	goto k
bI:
	if q&1 == 0 {
		am = e
		goto k
	}
	dx = 0
	goto M
by:
	ds = al & 2
	goto bz
bA:
	if q&2 == 0 {
		goto bI
	}
	dx = 1
	goto M
bB:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(aO+dt<<1))))
	bK = eO
	goto bC
bD:
	dw = du - bK
	goto bE
bH:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(aO+dy<<1))))
	an = eR
	goto o
a1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bM + 1
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(eU+bM<<2))) = bL
	goto a8
a2:
	m.StepsLeft = b - 1
	eW = Fn2612(m, aP, ao)
	a = m.M
	b = m.StepsLeft
	bQ = eW
	goto a4
a6:
	dD = bR << 2
	if dD != 0 {
		goto bJ
	}
bK:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bS = e0
	goto a7
bJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, aR, eZ, dD)
	goto bK
e:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 0
	y = aF
	p = aG
	i = aH
	z = aI
	H = aJ
	goto y
bd:
	fC = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	d7 = int64(uint64(fC) >> 32)
	if a4 == d7 {
		goto e
	}
	T = aU
	d8 = d7
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = base.I32_wrap_i64(d8)
	if I <= dV {
		goto bM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	if dX == 0 {
		aV = T
		ap = T
		goto t
	}
	b5 = dX
bN:
	fD = *(*int64)(unsafe.Add(a, uint32(b5)+16))
	d9 = int64(uint64(fD) >> 32)
	if a4 != d9 {
		T = b5
		d8 = d9
		goto bL
	}
	goto e
bc:
	ff = m.G0
	F = ff - 1056
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8398187
	b4 = F + 32
	m.StepsLeft = b - 1
	Fn3720(m, b4, 8452071, F+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	fg = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, fg, 8631474, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = b4
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	fc = Fn2612(m, aS, 28)
	a = m.M
	b = m.StepsLeft
	bZ = fc
	goto bb
bO:
	aV = E
	ap = E
	goto t
I:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if dU != 0 {
		E = dU
		goto H
	}
	goto bO
be:
	dH = base.I32_wrap_i64(d5)
	dI = I
	b0 = dG
	b1 = dH
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	dK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dJ != dK {
		goto bQ
	}
	dL = 4
	dM = dI - 1
	if dM != 0 {
		dI = dM
		b0 = b0 + dL
		b1 = b1 + dL
		goto bP
	}
bR:
	b2 = dG
	dN = I
	b3 = dH
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b3)))
	dP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dO != dP {
		goto bT
	}
	dQ = 4
	dR = dN - 1
	if dR != 0 {
		b2 = b2 + dQ
		dN = dR
		b3 = b3 + dQ
		goto bS
	}
	goto e
bQ:
	if uint32(dK) <= uint32(dJ) {
		goto bR
	}
	goto I
bT:
	if uint32(dP) <= uint32(dO) {
		goto e
	}
	goto bf
bM:
	if dV <= I {
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if dW == 0 {
		b6 = T
		goto bg
	}
	b5 = dW
	goto bN
bh:
	*(*int32)(unsafe.Add(a, uint32(l5))) = dY
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = fi
	goto bi
bU:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t != aX {
		goto bV
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto bW
	}
	as = j
bX:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = as
	fv = *(*int32)(unsafe.Add(a, uint32(as)))
	if fv == f {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = t
bZ:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	fw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d2 = t
	u = fw
b0:
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(d2)+12)) = uint8(fx)
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(fy)
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cb
	if cb != 0 {
		goto b1
	}
b2:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a0
	fz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fz == u {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = V
b4:
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = V
	goto l
J:
	goto bU
bk:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b7 == 0 {
		goto b5
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+12)))
	if fl == 0 {
		d0 = b7
		goto bl
	}
b5:
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if fm == aX {
		goto b6
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b8
	if b8 != 0 {
		goto b7
	}
	ar = j
b8:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ar
	fo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fo == f {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = G
ca:
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	fp = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dZ = G
	s = fp
cb:
	fq = 1
	*(*uint8)(unsafe.Add(a, uint32(dZ)+12)) = uint8(fq)
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(fr)
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto cc
	}
cd:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aZ
	fs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fs == s {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = U
cf:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = U
	goto l
b6:
	dZ = f
	s = j
	goto cb
b7:
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = f
	fn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = fn
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(ar))) = G
	goto ca
cc:
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = s
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = U
	goto cf
bV:
	d2 = f
	u = j
	goto b0
bW:
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = f
	fu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = fu
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(as))) = t
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = u
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(a0))) = V
	goto b4
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jb, W, jc, jd, E, dJ, je, jf, jg, jh, dK, bk, ji, dL, jj, bl int32
	var bm, dM, jk, jl, jm, jn, jo, jp, az, jq, jr, dN, am, js, dO, bn int32
	var jt, dP, ju, bo, bp, dQ, jv, jw, jx, jy, jz, jA, e, jB, c, bq int32
	var jC, jD, dR, jE, jF, br, jG, jH, jI, jJ, jK, bs, dS, dT, dU, jL int32
	var jM, f, dV, jN, dW, jO, dX, jP, jQ, jR, jS, dY, bt, dZ, d0, d1 int32
	var jT, d2, d3, d4, d5, jU, jV, jW, d6, d7, d8, jX, jY, bu, F, bv int32
	var aP, d9, g, ea, aA, eb, jZ, j0, ec, bw, bx, by, ed, j1, j2, j3 int32
	var j4, j5, j6, j7, bz, ee, j8, Y, j9, ef, eg, aQ, ka, bA, an, bB int32
	var kb, kc, eh, ei, kd, ke, kf, kg, kh, ki, bC, kj, h, ej, kk, ek int32
	var kl, el, km, kn, ko, kp, em, bD, en, eo, ep, kq, eq, er, es, et int32
	var kr, ks, kt, eu, ev, ew, ku, kv, bE, G, bF, aR, ex, i, ey, aB int32
	var ez, kw, kx, eA, bG, bH, bI, eB, ky, kz, kA, kB, kC, kD, kE, bJ int32
	var eC, kF, Z, kG, eD, eE, aS, kH, bK, ao, bL, kI, kJ, eF, eG, kK int32
	var kL, kM, kN, kO, kP, bM, kQ, j, eH, kR, eI, kS, eJ, kT, kU, kV int32
	var kW, eK, bN, eL, eM, eN, kX, eO, eP, eQ, eR, kY, kZ, k0, eS, eT int32
	var eU, k1, k2, bO, H, bP, aT, eV, k, eW, aC, eX, k3, k4, eY, bQ int32
	var bR, bS, eZ, k5, k6, k7, k8, k9, la, lb, bT, e0, lc, aa, ld, e1 int32
	var e2, aU, le, bU, ap, bV, lf, lg, e3, e4, lh, li, lj, lk, ll, lm int32
	var bW, ln, l, e5, lo, e6, lp, e7, lq, lr, ls, lt, e8, bX, e9, fa int32
	var fb, lu, fc, fd, fe, ff, lv, lw, lx, fg, fh, fi, ly, lz, bY, I int32
	var bZ, aV, fj, n, fk, aD, fl, lA, lB, fm, b0, b1, b2, fn, lC, lD int32
	var lE, lF, lG, lH, lI, b3, fo, lJ, ab, lK, fp, fq, aW, lL, b4, aq int32
	var b5, lM, lN, fr, fs, lO, lP, lQ, lR, lS, lT, b6, lU, o, ft, lV int32
	var fu, lW, fv, lX, lY, lZ, l3, fw, b7, fx, fy, fz, l4, fA, fB, fC int32
	var fD, l5, l6, l7, fE, fF, fG, l8, l9, b8, J, b9, aX, fH, p, fI int32
	var aE, fJ, ma, mb, fK, ca, cb, cc, fL, mc, md, me, mf, mg, mh, mi int32
	var cd, fM, mj, ac, mk, fN, fO, aY, ml, ce, ar, cf, mm, mn, fP, fQ int32
	var mo, mp, mq, mr, ms, mt, cg, mu, q, fR, mv, fS, mw, fT, mx, my int32
	var mz, mA, fU, ch, fV, fW, fX, mB, fY, fZ, f0, f1, mC, mD, mE, f2 int32
	var f3, f4, mF, mG, ci, K, cj, aZ, f5, r, f6, aF, f7, mH, mI, f8 int32
	var ck, cl, cm, f9, mJ, mK, mL, mM, mN, mO, mP, cn, ga, mQ, ad, mR int32
	var gb, gc, a0, mS, co, as, cp, mT, mU, gd, ge, mV, mW, mX, mY, mZ int32
	var m0, cq, m1, s, gf, m2, gg, m3, gh, m4, m5, m6, m7, gi, cr, gj int32
	var gk, gl, m8, gm, gn, gp, gq, m9, na, nb, gr, gs, gt, nc, nd, cs int32
	var L, ct, a1, gu, t, gv, aG, gw, ne, nf, gx, cu, cv, cw, gy, ng int32
	var nh, ni, nj, nk, nl, nm, cx, gz, nn, ae, no, gA, gB, a2, np, cy int32
	var at, cz, nq, nr, gC, gD, ns, nt, nu, nv, nw, nx, cA, ny, u, gE int32
	var nz, gF, nA, gG, nB, nC, nD, nE, gH, cB, gI, gJ, gK, nF, gL, gM int32
	var gN, gO, nG, nH, nI, gP, gQ, gR, nJ, nK, cC, N, cD, a3, gS, v int32
	var gT, aH, gU, nL, nM, gV, cE, cF, cG, gW, nN, nO, nP, nQ, nR, nS int32
	var nT, cH, gX, nU, af, nV, gY, gZ, a4, nW, cI, au, cJ, nX, nY, g0 int32
	var g1, nZ, n0, n1, n2, n3, n4, cK, n5, w, g2, n6, g3, n7, g4, n8 int32
	var n9, oa, ob, g5, cL, g6, g7, g8, oc, g9, ha, hb, hc, od, oe, of int32
	var hd, he, hf, og, oh, cM, O, cN, a5, hg, x, hh, aI, hi, oi, oj int32
	var hj, cO, cP, cQ, hk, ok, ol, om, on, oo, op, oq, cR, hl, or, ag int32
	var os, hm, hn, a6, ot, cS, av, cT, ou, ov, ho, hp, ow, ox, oy, oz int32
	var oA, oB, cU, oC, y, hq, oD, hr, oE, hs, oF, oG, oH, oI, ht, cV int32
	var hu, hv, hw, oJ, hx, hy, hz, hA, oK, oL, oM, hB, hC, hD, oN, oO int32
	var cW, P, cX, a7, hE, z, hF, aJ, hG, oP, oQ, hH, cY, cZ, c0, hI int32
	var oR, oS, oT, oU, oV, oW, oX, c1, hJ, oY, ah, oZ, hK, hL, a8, o0 int32
	var c2, aw, c3, o1, o2, hM, hN, o3, o4, o5, o6, o7, o8, c4, o9, A int32
	var hO, pa, hP, pb, hQ, pc, pd, pe, pf, hR, c5, hS, hT, hU, pg, hV int32
	var hW, hX, hY, ph, pi, pj, hZ, h0, h1, pk, pl, c6, Q, c7, a9, h2 int32
	var B, h3, aK, h4, pm, pn, h5, c8, c9, da, h6, po, pp, pq, pr, ps int32
	var pt, pu, db, h7, pv, ai, pw, h8, h9, ba, px, dc, ax, dd, py, pz int32
	var ia, ib, pA, pB, pC, pD, pE, pF, de, pG, C, ic, pH, id, pI, ie int32
	var pJ, pK, pL, pM, ig, df, ih, ii, ij, pN, ik, il, im, in, pO, pP int32
	var pQ, io, ip, iq, pR, pS, dg, R, dh, bb, ir, D, is, aL, it, pT int32
	var pU, iu, di, dj, dk, iv, pV, pW, pX, pY, pZ, p0, p1, dl, iw, p2 int32
	var aj, p3, ix, iy, bc, p4, dm, ay, dn, p5, p6, iz, iA, p7, p8, p9 int32
	var qa, qb, qc, do, d, qd, qe, qf, ak, S, iB, X, qg, qh, iC, qi int32
	var qj, qk, ql, al, iD, qm, qn, iE, qo, qp, qq, qr, qs, qt, qu, qv int32
	var qw, bd, iF, iG, iH, dp, qx, iI, qy, aM, qz, qA, qB, iJ, iK, qC int32
	var qD, dq, iL, iM, iN, dr, T, qE, qF, U, qG, qH, qI, ds, iO, iP int32
	var iQ, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, V, qW int32
	var qX, iR, bh, qY, dt, qZ, iS, iT, q0, be, q1, aN, bf, bi, q2, du int32
	var q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, dv, rd, bg, re, rf, rg int32
	var rh, ri, bj, rj int32
	var iU, iV, rk, dw, iW, rl, dx, iX, rm, dy, iY, rn, dz, iZ, ro, dA int64
	var i0, rp, dB, i1, rq, dC, i2, rr, dD, i3, rs, dE, i4, rt, dF, i5 int64
	var ru, dG, i6, rv, dH, i7, i8, i9, ja, aO, dI int64
	jb = m.G0
	W = jb - 32
	m.G0 = W
	jc = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	jd = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(jc) < uint32(jd) {
		goto au
	}
H:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ri = m.G0
	bj = ri - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = iT
	*(*int32)(unsafe.Add(a, uint32(bj))) = dt
	m.StepsLeft = b - 1
	rj = Fn10873(m, 8584077, bj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = rj
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
au:
	E = W + 16
	m.StepsLeft = b - 1
	Fn4698(m, E, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iU = Fn4943(m, l2, E, 0)
	a = m.M
	b = m.StepsLeft
	if iU&-4294967296 != -498216206336 {
		goto aw
	}
	*(*uint32)(unsafe.Add(a, uint32(W)+12)) = uint32(iU)
	dJ = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dJ
	je = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = W + 4
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(jg) <= uint32(jf) {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4698(m, E, l2)
	a = m.M
	b = m.StepsLeft
	jh = *(*int32)(unsafe.Add(a, uint32(E)))
	switch jh&383 - 12 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2, 3:
		goto az
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	jr = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(jr) <= uint32(jq) {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4698(m, E, l2)
	a = m.M
	b = m.StepsLeft
	dN = 12
	am = W + dN
	js = *(*int32)(unsafe.Add(a, uint32(E)))
	switch js&383 - dN {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2, 3:
		goto aC
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
az:
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	jo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(jn-jo)))
	az = jp
	goto t
aD:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	jl = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	az = jm
	goto t
ay:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	if dM != 1 {
		goto aG
	}
	if bl == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn10874(m, bl, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	ji = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(int32(uint32(ji-dL)>>3)) <= uint32(dK) {
		goto aE
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bk+dL+dK<<3)))
	az = jj
	goto t
aH:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if int32(uint32(jk)>>(uint(bl)%32))&1 == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if dM == 2 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if bh != 0 {
		goto aJ
	}
aK:
	rg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(rg))) = rh
	m.G0 = W + 32
	m.StepsLeft = b
	return base.B2i32(bh != 0)
u:
	jB = m.G0
	c = jB - 32
	m.G0 = c
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	jC = *(*int32)(unsafe.Add(a, uint32(bq)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	dR = *(*int32)(unsafe.Add(a, uint32(jD)))
	if base.B2i32(25494368 <= uint32(dR))&base.B2i32(uint32(dR) < 25494656) == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8621671
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	jy = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	jz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(jy-jz)))
	e = jA
	goto u
aM:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	jw = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	e = jx
	goto u
aB:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if dQ != 1 {
		goto aP
	}
	if bo == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn10874(m, bo, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	jt = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(int32(uint32(jt-dP)>>3)) <= uint32(dO) {
		goto aN
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bn+dP+dO<<3)))
	e = ju
	goto u
aQ:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	if int32(uint32(jv)>>(uint(bo)%32))&1 == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if dQ == 2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8609774
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8609743
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	if az < 0 {
		goto aT
	}
	if e < 0 {
		goto aS
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE-16))))
	if jF&8 != 0 {
		goto s
	}
	iV = *(*int64)(unsafe.Add(a, uint32(bq+16)))
	if iV&-4294967296 == -515396075520 {
		goto s
	}
	br = base.I32_wrap_i64(iV)
	if br == 0 {
		goto s
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(br+40))))
	if jG&8 == 0 {
		goto s
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(am)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bs = *(*int32)(unsafe.Add(a, uint32(jK)))
	dS = 25494368
	if uint32(bs) < uint32(dS) {
		goto aU
	}
	dT = dS
aV:
	if uint32(bs) < 25494080 {
		goto aW
	}
	dU = dT
aX:
	jL = base.I32_div_s(bs-dU, int32(24))
	switch jL {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 6:
		goto a4
	case 7:
		goto a5
	case 8:
		goto a6
	case 9:
		goto a7
	case 10:
		goto a8
	case 11:
		goto a9
	default:
		goto aR
	}
I:
	m.G0 = c + 32
	goto aI
s:
	qf = m.G0
	ak = qf - 16
	m.G0 = ak
	if 0 <= az {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8609743
	base.Wasm_trap_unreachable()
	for {
	}
a:
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qe
	bh = d
	goto I
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	pG = m.G0
	C = pG - 32
	m.G0 = C
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pH = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	id = *(*int32)(unsafe.Add(a, uint32(pH+56)))
	pI = *(*int32)(unsafe.Add(a, uint32(id)+312))
	if pI != 0 {
		goto bb
	}
	ie = ic + 72
	m.StepsLeft = b - 1
	pJ = Fn6632(m, l1, ie, 39, 1)
	a = m.M
	b = m.StepsLeft
	if pJ == 0 {
		goto bc
	}
	pL = *(*int32)(unsafe.Add(a, uint32(ie)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL+56)))
	ig = pM
bd:
	df = *(*int32)(unsafe.Add(a, uint32(ig)+316))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = df
	ih = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C + 8
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ii
	if df == 0 {
		goto be
	}
	ij = 0
	pN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	ik = Fn5881(m, l1, 25494056, pN, df, 4, ij)
	a = m.M
	b = m.StepsLeft
	il = 20
	im = l1 + il
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = im
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = ik
	in = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C + il
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = in
	if ik != 0 {
		goto bf
	}
	io = in
	ip = ij
	iq = im
bg:
	*(*int32)(unsafe.Add(a, uint32(iq))) = io
	pR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	pS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dg = pS
	R = ip
	dh = pR
J:
	*(*int32)(unsafe.Add(a, uint32(dh))) = dg
	m.G0 = C + 32
	if R != 0 {
		goto bh
	}
bi:
	p0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+796))
	if p1 == 0 {
		d = R
		goto a
	}
	dl = c + 28
	iw = 0
	p2 = m.G0
	aj = p2 - 16
	m.G0 = aj
	p3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	ix = *(*int32)(unsafe.Add(a, uint32(p3)+88))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+248))
	*(*int32)(unsafe.Add(a, uint32(ix)+248)) = iw
	if iy == iw {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(dl)))
	p4 = *(*int32)(unsafe.Add(a, uint32(bc)+1100))
	if 1 < p4 {
		goto K
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bc)+160))
	*(*int32)(unsafe.Add(a, uint32(bc)+160)) = dm + 1
	ay = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+1304)))
	if p5 != 0 {
		do = dm
		goto L
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(ay)+1100))
	if p6 == 4 {
		do = dm
		goto L
	}
	iz = 1
	*(*uint8)(unsafe.Add(a, uint32(dn)+1304)) = uint8(iz)
	iA = 12
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ay + iA
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = iy
	p7 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aj + 4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	m.StepsLeft = b - 1
	Fn5501(m, p8, ay, aj+iA)
	a = m.M
	b = m.StepsLeft
	p9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qa
	qb = 0
	*(*uint8)(unsafe.Add(a, uint32(dn)+1304)) = uint8(qb)
	qc = *(*int32)(unsafe.Add(a, uint32(bc)+160))
	do = qc - iz
L:
	*(*int32)(unsafe.Add(a, uint32(bc)+160)) = do
K:
	m.G0 = aj + 16
	d = R
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	o9 = m.G0
	A = o9 - 32
	m.G0 = A
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pa = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	hP = *(*int32)(unsafe.Add(a, uint32(pa+56)))
	pb = *(*int32)(unsafe.Add(a, uint32(hP)+304))
	if pb != 0 {
		goto bj
	}
	hQ = hO + 72
	m.StepsLeft = b - 1
	pc = Fn6632(m, l1, hQ, 38, 1)
	a = m.M
	b = m.StepsLeft
	if pc == 0 {
		goto bk
	}
	pe = *(*int32)(unsafe.Add(a, uint32(hQ)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe+56)))
	hR = pf
bl:
	c5 = *(*int32)(unsafe.Add(a, uint32(hR)+308))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c5
	hS = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A + 8
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = hT
	if c5 == 0 {
		goto bm
	}
	hU = 0
	pg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	hV = Fn5881(m, l1, 25494032, pg, c5, 4, hU)
	a = m.M
	b = m.StepsLeft
	hW = 20
	hX = l1 + hW
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = hX
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = hV
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + hW
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = hY
	if hV != 0 {
		goto bn
	}
	hZ = hY
	h0 = hU
	h1 = hX
bo:
	*(*int32)(unsafe.Add(a, uint32(h1))) = hZ
	pk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c6 = pl
	Q = h0
	c7 = pk
M:
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6
	m.G0 = A + 32
	if Q != 0 {
		goto bp
	}
bq:
	pt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+796))
	if pu == 0 {
		d = Q
		goto a
	}
	db = c + 28
	h7 = 0
	pv = m.G0
	ai = pv - 16
	m.G0 = ai
	pw = *(*int32)(unsafe.Add(a, uint32(db)))
	h8 = *(*int32)(unsafe.Add(a, uint32(pw)+88))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+248))
	*(*int32)(unsafe.Add(a, uint32(h8)+248)) = h7
	if h9 == h7 {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(db)))
	px = *(*int32)(unsafe.Add(a, uint32(ba)+1100))
	if 1 < px {
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ba)+160))
	*(*int32)(unsafe.Add(a, uint32(ba)+160)) = dc + 1
	ax = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	py = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+1304)))
	if py != 0 {
		de = dc
		goto O
	}
	pz = *(*int32)(unsafe.Add(a, uint32(ax)+1100))
	if pz == 4 {
		de = dc
		goto O
	}
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(dd)+1304)) = uint8(ia)
	ib = 12
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ax + ib
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = h9
	pA = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ai + 4
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	m.StepsLeft = b - 1
	Fn5501(m, pB, ax, ai+ib)
	a = m.M
	b = m.StepsLeft
	pC = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pD
	pE = 0
	*(*uint8)(unsafe.Add(a, uint32(dd)+1304)) = uint8(pE)
	pF = *(*int32)(unsafe.Add(a, uint32(ba)+160))
	de = pF - ia
O:
	*(*int32)(unsafe.Add(a, uint32(ba)+160)) = de
N:
	m.G0 = ai + 16
	d = Q
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	oC = m.G0
	y = oC - 32
	m.G0 = y
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oD = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	hr = *(*int32)(unsafe.Add(a, uint32(oD+56)))
	oE = *(*int32)(unsafe.Add(a, uint32(hr)+296))
	if oE != 0 {
		goto br
	}
	hs = hq + 72
	m.StepsLeft = b - 1
	oF = Fn6632(m, l1, hs, 37, 1)
	a = m.M
	b = m.StepsLeft
	if oF == 0 {
		goto bs
	}
	oH = *(*int32)(unsafe.Add(a, uint32(hs)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH+56)))
	ht = oI
bt:
	cV = *(*int32)(unsafe.Add(a, uint32(ht)+300))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cV
	hu = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y + 8
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = hv
	if cV == 0 {
		goto bu
	}
	hw = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	hx = Fn5881(m, l1, 25494008, oJ, cV, 4, hw)
	a = m.M
	b = m.StepsLeft
	hy = 20
	hz = l1 + hy
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = hz
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = hx
	hA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = y + hy
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = hA
	if hx != 0 {
		goto bv
	}
	hB = hA
	hC = hw
	hD = hz
bw:
	*(*int32)(unsafe.Add(a, uint32(hD))) = hB
	oN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cW = oO
	P = hC
	cX = oN
P:
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW
	m.G0 = y + 32
	if P != 0 {
		goto bx
	}
by:
	oW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+796))
	if oX == 0 {
		d = P
		goto a
	}
	c1 = c + 28
	hJ = 0
	oY = m.G0
	ah = oY - 16
	m.G0 = ah
	oZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	hK = *(*int32)(unsafe.Add(a, uint32(oZ)+88))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+248))
	*(*int32)(unsafe.Add(a, uint32(hK)+248)) = hJ
	if hL == hJ {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	o0 = *(*int32)(unsafe.Add(a, uint32(a8)+1100))
	if 1 < o0 {
		goto Q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	*(*int32)(unsafe.Add(a, uint32(a8)+160)) = c2 + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1304)))
	if o1 != 0 {
		c4 = c2
		goto R
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(aw)+1100))
	if o2 == 4 {
		c4 = c2
		goto R
	}
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+1304)) = uint8(hM)
	hN = 12
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aw + hN
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = hL
	o3 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ah + 4
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	m.StepsLeft = b - 1
	Fn5501(m, o4, aw, ah+hN)
	a = m.M
	b = m.StepsLeft
	o5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o6
	o7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c3)+1304)) = uint8(o7)
	o8 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	c4 = o8 - hM
R:
	*(*int32)(unsafe.Add(a, uint32(a8)+160)) = c4
Q:
	m.G0 = ah + 16
	d = P
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	n5 = m.G0
	w = n5 - 32
	m.G0 = w
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	n6 = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	g3 = *(*int32)(unsafe.Add(a, uint32(n6+56)))
	n7 = *(*int32)(unsafe.Add(a, uint32(g3)+288))
	if n7 != 0 {
		goto bz
	}
	g4 = g2 + 72
	m.StepsLeft = b - 1
	n8 = Fn6632(m, l1, g4, 36, 1)
	a = m.M
	b = m.StepsLeft
	if n8 == 0 {
		goto bA
	}
	oa = *(*int32)(unsafe.Add(a, uint32(g4)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa+56)))
	g5 = ob
bB:
	cL = *(*int32)(unsafe.Add(a, uint32(g5)+292))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cL
	g6 = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = w + 8
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g7
	if cL == 0 {
		goto bC
	}
	g8 = 0
	oc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	g9 = Fn5881(m, l1, 25493984, oc, cL, 4, g8)
	a = m.M
	b = m.StepsLeft
	ha = 20
	hb = l1 + ha
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = hb
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = g9
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = w + ha
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = hc
	if g9 != 0 {
		goto bD
	}
	hd = hc
	he = g8
	hf = hb
bE:
	*(*int32)(unsafe.Add(a, uint32(hf))) = hd
	og = *(*int32)(unsafe.Add(a, uint32(w)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cM = oh
	O = he
	cN = og
S:
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM
	m.G0 = w + 32
	if O != 0 {
		goto bF
	}
bG:
	op = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+796))
	if oq == 0 {
		d = O
		goto a
	}
	cR = c + 28
	hl = 0
	or = m.G0
	ag = or - 16
	m.G0 = ag
	os = *(*int32)(unsafe.Add(a, uint32(cR)))
	hm = *(*int32)(unsafe.Add(a, uint32(os)+88))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+248))
	*(*int32)(unsafe.Add(a, uint32(hm)+248)) = hl
	if hn == hl {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	ot = *(*int32)(unsafe.Add(a, uint32(a6)+1100))
	if 1 < ot {
		goto T
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a6)+160))
	*(*int32)(unsafe.Add(a, uint32(a6)+160)) = cS + 1
	av = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(av)+84))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+1304)))
	if ou != 0 {
		cU = cS
		goto U
	}
	ov = *(*int32)(unsafe.Add(a, uint32(av)+1100))
	if ov == 4 {
		cU = cS
		goto U
	}
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(cT)+1304)) = uint8(ho)
	hp = 12
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = av + hp
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = hn
	ow = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ag + 4
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(av)+88))
	m.StepsLeft = b - 1
	Fn5501(m, ox, av, ag+hp)
	a = m.M
	b = m.StepsLeft
	oy = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oz
	oA = 0
	*(*uint8)(unsafe.Add(a, uint32(cT)+1304)) = uint8(oA)
	oB = *(*int32)(unsafe.Add(a, uint32(a6)+160))
	cU = oB - ho
U:
	*(*int32)(unsafe.Add(a, uint32(a6)+160)) = cU
T:
	m.G0 = ag + 16
	d = O
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	ny = m.G0
	u = ny - 32
	m.G0 = u
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nz = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	gF = *(*int32)(unsafe.Add(a, uint32(nz+56)))
	nA = *(*int32)(unsafe.Add(a, uint32(gF)+280))
	if nA != 0 {
		goto bH
	}
	gG = gE + 72
	m.StepsLeft = b - 1
	nB = Fn6632(m, l1, gG, 35, 1)
	a = m.M
	b = m.StepsLeft
	if nB == 0 {
		goto bI
	}
	nD = *(*int32)(unsafe.Add(a, uint32(gG)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD+56)))
	gH = nE
bJ:
	cB = *(*int32)(unsafe.Add(a, uint32(gH)+284))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cB
	gI = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u + 8
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = gJ
	if cB == 0 {
		goto bK
	}
	gK = 0
	nF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	gL = Fn5881(m, l1, 25493960, nF, cB, 4, gK)
	a = m.M
	b = m.StepsLeft
	gM = 20
	gN = l1 + gM
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = gN
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = gL
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u + gM
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = gO
	if gL != 0 {
		goto bL
	}
	gP = gO
	gQ = gK
	gR = gN
bM:
	*(*int32)(unsafe.Add(a, uint32(gR))) = gP
	nJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = nK
	N = gQ
	cD = nJ
V:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cC
	m.G0 = u + 32
	if N != 0 {
		goto bN
	}
bO:
	nS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+796))
	if nT == 0 {
		d = N
		goto a
	}
	cH = c + 28
	gX = 0
	nU = m.G0
	af = nU - 16
	m.G0 = af
	nV = *(*int32)(unsafe.Add(a, uint32(cH)))
	gY = *(*int32)(unsafe.Add(a, uint32(nV)+88))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+248))
	*(*int32)(unsafe.Add(a, uint32(gY)+248)) = gX
	if gZ == gX {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	nW = *(*int32)(unsafe.Add(a, uint32(a4)+1100))
	if 1 < nW {
		goto W
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a4)+160))
	*(*int32)(unsafe.Add(a, uint32(a4)+160)) = cI + 1
	au = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(au)+84))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+1304)))
	if nX != 0 {
		cK = cI
		goto X
	}
	nY = *(*int32)(unsafe.Add(a, uint32(au)+1100))
	if nY == 4 {
		cK = cI
		goto X
	}
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(cJ)+1304)) = uint8(g0)
	g1 = 12
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = au + g1
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = gZ
	nZ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = af + 4
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(au)+88))
	m.StepsLeft = b - 1
	Fn5501(m, n0, au, af+g1)
	a = m.M
	b = m.StepsLeft
	n1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n2
	n3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ)+1304)) = uint8(n3)
	n4 = *(*int32)(unsafe.Add(a, uint32(a4)+160))
	cK = n4 - g0
X:
	*(*int32)(unsafe.Add(a, uint32(a4)+160)) = cK
W:
	m.G0 = af + 16
	d = N
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	m1 = m.G0
	s = m1 - 32
	m.G0 = s
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m2 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	gg = *(*int32)(unsafe.Add(a, uint32(m2+56)))
	m3 = *(*int32)(unsafe.Add(a, uint32(gg)+272))
	if m3 != 0 {
		goto bP
	}
	gh = gf + 72
	m.StepsLeft = b - 1
	m4 = Fn6632(m, l1, gh, 34, 1)
	a = m.M
	b = m.StepsLeft
	if m4 == 0 {
		goto bQ
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(gh)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6+56)))
	gi = m7
bR:
	cr = *(*int32)(unsafe.Add(a, uint32(gi)+276))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cr
	gj = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = s + 8
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = gk
	if cr == 0 {
		goto bS
	}
	gl = 0
	m8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	gm = Fn5881(m, l1, 25493936, m8, cr, 4, gl)
	a = m.M
	b = m.StepsLeft
	gn = 20
	gp = l1 + gn
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = gp
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = gm
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s + gn
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = gq
	if gm != 0 {
		goto bT
	}
	gr = gq
	gs = gl
	gt = gp
bU:
	*(*int32)(unsafe.Add(a, uint32(gt))) = gr
	nc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cs = nd
	L = gs
	ct = nc
Y:
	*(*int32)(unsafe.Add(a, uint32(ct))) = cs
	m.G0 = s + 32
	if L != 0 {
		goto bV
	}
bW:
	nl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+796))
	if nm == 0 {
		d = L
		goto a
	}
	cx = c + 28
	gz = 0
	nn = m.G0
	ae = nn - 16
	m.G0 = ae
	no = *(*int32)(unsafe.Add(a, uint32(cx)))
	gA = *(*int32)(unsafe.Add(a, uint32(no)+88))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+248))
	*(*int32)(unsafe.Add(a, uint32(gA)+248)) = gz
	if gB == gz {
		goto Z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)))
	np = *(*int32)(unsafe.Add(a, uint32(a2)+1100))
	if 1 < np {
		goto Z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+160))
	*(*int32)(unsafe.Add(a, uint32(a2)+160)) = cy + 1
	at = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(at)+84))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+1304)))
	if nq != 0 {
		cA = cy
		goto aa
	}
	nr = *(*int32)(unsafe.Add(a, uint32(at)+1100))
	if nr == 4 {
		cA = cy
		goto aa
	}
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+1304)) = uint8(gC)
	gD = 12
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = at + gD
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = gB
	ns = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ae + 4
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(at)+88))
	m.StepsLeft = b - 1
	Fn5501(m, nt, at, ae+gD)
	a = m.M
	b = m.StepsLeft
	nu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nv
	nw = 0
	*(*uint8)(unsafe.Add(a, uint32(cz)+1304)) = uint8(nw)
	nx = *(*int32)(unsafe.Add(a, uint32(a2)+160))
	cA = nx - gC
aa:
	*(*int32)(unsafe.Add(a, uint32(a2)+160)) = cA
Z:
	m.G0 = ae + 16
	d = L
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	mu = m.G0
	q = mu - 32
	m.G0 = q
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mv = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	fS = *(*int32)(unsafe.Add(a, uint32(mv+56)))
	mw = *(*int32)(unsafe.Add(a, uint32(fS)+264))
	if mw != 0 {
		goto bX
	}
	fT = fR + 72
	m.StepsLeft = b - 1
	mx = Fn6632(m, l1, fT, 33, 1)
	a = m.M
	b = m.StepsLeft
	if mx == 0 {
		goto bY
	}
	mz = *(*int32)(unsafe.Add(a, uint32(fT)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz+56)))
	fU = mA
bZ:
	ch = *(*int32)(unsafe.Add(a, uint32(fU)+268))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ch
	fV = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = fW
	if ch == 0 {
		goto b0
	}
	fX = 0
	mB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	fY = Fn5881(m, l1, 25493912, mB, ch, 4, fX)
	a = m.M
	b = m.StepsLeft
	fZ = 20
	f0 = l1 + fZ
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = f0
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = fY
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = q + fZ
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = f1
	if fY != 0 {
		goto b1
	}
	f2 = f1
	f3 = fX
	f4 = f0
b2:
	*(*int32)(unsafe.Add(a, uint32(f4))) = f2
	mF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ci = mG
	K = f3
	cj = mF
ab:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci
	m.G0 = q + 32
	if K != 0 {
		goto b3
	}
b4:
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+796))
	if mP == 0 {
		d = K
		goto a
	}
	cn = c + 28
	ga = 0
	mQ = m.G0
	ad = mQ - 16
	m.G0 = ad
	mR = *(*int32)(unsafe.Add(a, uint32(cn)))
	gb = *(*int32)(unsafe.Add(a, uint32(mR)+88))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+248))
	*(*int32)(unsafe.Add(a, uint32(gb)+248)) = ga
	if gc == ga {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	mS = *(*int32)(unsafe.Add(a, uint32(a0)+1100))
	if 1 < mS {
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(a0)+160))
	*(*int32)(unsafe.Add(a, uint32(a0)+160)) = co + 1
	as = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+84))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+1304)))
	if mT != 0 {
		cq = co
		goto ad
	}
	mU = *(*int32)(unsafe.Add(a, uint32(as)+1100))
	if mU == 4 {
		cq = co
		goto ad
	}
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(cp)+1304)) = uint8(gd)
	ge = 12
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = as + ge
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = gc
	mV = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ad + 4
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(as)+88))
	m.StepsLeft = b - 1
	Fn5501(m, mW, as, ad+ge)
	a = m.M
	b = m.StepsLeft
	mX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mY
	mZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cp)+1304)) = uint8(mZ)
	m0 = *(*int32)(unsafe.Add(a, uint32(a0)+160))
	cq = m0 - gd
ad:
	*(*int32)(unsafe.Add(a, uint32(a0)+160)) = cq
ac:
	m.G0 = ad + 16
	d = K
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	lU = m.G0
	o = lU - 32
	m.G0 = o
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lV = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	fu = *(*int32)(unsafe.Add(a, uint32(lV+56)))
	lW = *(*int32)(unsafe.Add(a, uint32(fu)+256))
	if lW != 0 {
		goto b5
	}
	fv = ft + 72
	m.StepsLeft = b - 1
	lX = Fn6632(m, l1, fv, 32, 1)
	a = m.M
	b = m.StepsLeft
	if lX == 0 {
		goto b6
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(fv)))
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ+56)))
	fw = l3
b7:
	b7 = *(*int32)(unsafe.Add(a, uint32(fw)+260))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b7
	fx = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o + 8
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fy
	if b7 == 0 {
		goto b8
	}
	fz = 0
	l4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	fA = Fn5881(m, l1, 25493888, l4, b7, 4, fz)
	a = m.M
	b = m.StepsLeft
	fB = 20
	fC = l1 + fB
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = fC
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = fA
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o + fB
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = fD
	if fA != 0 {
		goto b9
	}
	fE = fD
	fF = fz
	fG = fC
ca:
	*(*int32)(unsafe.Add(a, uint32(fG))) = fE
	l8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b8 = l9
	J = fF
	b9 = l8
ae:
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8
	m.G0 = o + 32
	if J != 0 {
		goto cb
	}
cc:
	mh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+796))
	if mi == 0 {
		d = J
		goto a
	}
	cd = c + 28
	fM = 0
	mj = m.G0
	ac = mj - 16
	m.G0 = ac
	mk = *(*int32)(unsafe.Add(a, uint32(cd)))
	fN = *(*int32)(unsafe.Add(a, uint32(mk)+88))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+248))
	*(*int32)(unsafe.Add(a, uint32(fN)+248)) = fM
	if fO == fM {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(cd)))
	ml = *(*int32)(unsafe.Add(a, uint32(aY)+1100))
	if 1 < ml {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aY)+160))
	*(*int32)(unsafe.Add(a, uint32(aY)+160)) = ce + 1
	ar = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+1304)))
	if mm != 0 {
		cg = ce
		goto ag
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ar)+1100))
	if mn == 4 {
		cg = ce
		goto ag
	}
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(cf)+1304)) = uint8(fP)
	fQ = 12
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ar + fQ
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = fO
	mo = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ac + 4
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	m.StepsLeft = b - 1
	Fn5501(m, mp, ar, ac+fQ)
	a = m.M
	b = m.StepsLeft
	mq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(mq))) = mr
	ms = 0
	*(*uint8)(unsafe.Add(a, uint32(cf)+1304)) = uint8(ms)
	mt = *(*int32)(unsafe.Add(a, uint32(aY)+160))
	cg = mt - fP
ag:
	*(*int32)(unsafe.Add(a, uint32(aY)+160)) = cg
af:
	m.G0 = ac + 16
	d = J
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	ln = m.G0
	l = ln - 32
	m.G0 = l
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lo = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	e6 = *(*int32)(unsafe.Add(a, uint32(lo+56)))
	lp = *(*int32)(unsafe.Add(a, uint32(e6)+248))
	if lp != 0 {
		goto cd
	}
	e7 = e5 + 72
	m.StepsLeft = b - 1
	lq = Fn6632(m, l1, e7, 31, 1)
	a = m.M
	b = m.StepsLeft
	if lq == 0 {
		goto ce
	}
	ls = *(*int32)(unsafe.Add(a, uint32(e7)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls+56)))
	e8 = lt
cf:
	bX = *(*int32)(unsafe.Add(a, uint32(e8)+252))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bX
	e9 = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l + 8
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fa
	if bX == 0 {
		goto cg
	}
	fb = 0
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	fc = Fn5881(m, l1, 25493864, lu, bX, 4, fb)
	a = m.M
	b = m.StepsLeft
	fd = 20
	fe = l1 + fd
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = fe
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = fc
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l + fd
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ff
	if fc != 0 {
		goto ch
	}
	fg = ff
	fh = fb
	fi = fe
ci:
	*(*int32)(unsafe.Add(a, uint32(fi))) = fg
	ly = *(*int32)(unsafe.Add(a, uint32(l)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = lz
	I = fh
	bZ = ly
ah:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY
	m.G0 = l + 32
	if I != 0 {
		goto cj
	}
ck:
	lH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+796))
	if lI == 0 {
		d = I
		goto a
	}
	b3 = c + 28
	fo = 0
	lJ = m.G0
	ab = lJ - 16
	m.G0 = ab
	lK = *(*int32)(unsafe.Add(a, uint32(b3)))
	fp = *(*int32)(unsafe.Add(a, uint32(lK)+88))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+248))
	*(*int32)(unsafe.Add(a, uint32(fp)+248)) = fo
	if fq == fo {
		goto ai
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b3)))
	lL = *(*int32)(unsafe.Add(a, uint32(aW)+1100))
	if 1 < lL {
		goto ai
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)+160))
	*(*int32)(unsafe.Add(a, uint32(aW)+160)) = b4 + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1304)))
	if lM != 0 {
		b6 = b4
		goto aj
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aq)+1100))
	if lN == 4 {
		b6 = b4
		goto aj
	}
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(b5)+1304)) = uint8(fr)
	fs = 12
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aq + fs
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = fq
	lO = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ab + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	m.StepsLeft = b - 1
	Fn5501(m, lP, aq, ab+fs)
	a = m.M
	b = m.StepsLeft
	lQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lR
	lS = 0
	*(*uint8)(unsafe.Add(a, uint32(b5)+1304)) = uint8(lS)
	lT = *(*int32)(unsafe.Add(a, uint32(aW)+160))
	b6 = lT - fr
aj:
	*(*int32)(unsafe.Add(a, uint32(aW)+160)) = b6
ai:
	m.G0 = ab + 16
	d = I
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	kQ = m.G0
	j = kQ - 32
	m.G0 = j
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kR = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	eI = *(*int32)(unsafe.Add(a, uint32(kR+56)))
	kS = *(*int32)(unsafe.Add(a, uint32(eI)+240))
	if kS != 0 {
		goto cl
	}
	eJ = eH + 72
	m.StepsLeft = b - 1
	kT = Fn6632(m, l1, eJ, 30, 1)
	a = m.M
	b = m.StepsLeft
	if kT == 0 {
		goto cm
	}
	kV = *(*int32)(unsafe.Add(a, uint32(eJ)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV+56)))
	eK = kW
cn:
	bN = *(*int32)(unsafe.Add(a, uint32(eK)+244))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bN
	eL = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = eM
	if bN == 0 {
		goto co
	}
	eN = 0
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	eO = Fn5881(m, l1, 25493840, kX, bN, 4, eN)
	a = m.M
	b = m.StepsLeft
	eP = 20
	eQ = l1 + eP
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = eQ
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = eO
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j + eP
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = eR
	if eO != 0 {
		goto cp
	}
	eS = eR
	eT = eN
	eU = eQ
cq:
	*(*int32)(unsafe.Add(a, uint32(eU))) = eS
	k1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = k2
	H = eT
	bP = k1
ak:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	m.G0 = j + 32
	if H != 0 {
		goto cr
	}
cs:
	la = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lb = *(*int32)(unsafe.Add(a, uint32(la)+796))
	if lb == 0 {
		d = H
		goto a
	}
	bT = c + 28
	e0 = 0
	lc = m.G0
	aa = lc - 16
	m.G0 = aa
	ld = *(*int32)(unsafe.Add(a, uint32(bT)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ld)+88))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+248))
	*(*int32)(unsafe.Add(a, uint32(e1)+248)) = e0
	if e2 == e0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(bT)))
	le = *(*int32)(unsafe.Add(a, uint32(aU)+1100))
	if 1 < le {
		goto al
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aU)+160))
	*(*int32)(unsafe.Add(a, uint32(aU)+160)) = bU + 1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+1304)))
	if lf != 0 {
		bW = bU
		goto am
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ap)+1100))
	if lg == 4 {
		bW = bU
		goto am
	}
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(bV)+1304)) = uint8(e3)
	e4 = 12
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ap + e4
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = e2
	lh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aa + 4
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	m.StepsLeft = b - 1
	Fn5501(m, li, ap, aa+e4)
	a = m.M
	b = m.StepsLeft
	lj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(lj))) = lk
	ll = 0
	*(*uint8)(unsafe.Add(a, uint32(bV)+1304)) = uint8(ll)
	lm = *(*int32)(unsafe.Add(a, uint32(aU)+160))
	bW = lm - e3
am:
	*(*int32)(unsafe.Add(a, uint32(aU)+160)) = bW
al:
	m.G0 = aa + 16
	d = H
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	kj = m.G0
	h = kj - 32
	m.G0 = h
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kk = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	ek = *(*int32)(unsafe.Add(a, uint32(kk+56)))
	kl = *(*int32)(unsafe.Add(a, uint32(ek)+232))
	if kl != 0 {
		goto ct
	}
	el = ej + 72
	m.StepsLeft = b - 1
	km = Fn6632(m, l1, el, 29, 1)
	a = m.M
	b = m.StepsLeft
	if km == 0 {
		goto cu
	}
	ko = *(*int32)(unsafe.Add(a, uint32(el)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko+56)))
	em = kp
cv:
	bD = *(*int32)(unsafe.Add(a, uint32(em)+236))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bD
	en = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eo
	if bD == 0 {
		goto cw
	}
	ep = 0
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	eq = Fn5881(m, l1, 25493816, kq, bD, 4, ep)
	a = m.M
	b = m.StepsLeft
	er = 20
	es = l1 + er
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = eq
	et = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h + er
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = et
	if eq != 0 {
		goto cx
	}
	eu = et
	ev = ep
	ew = es
cy:
	*(*int32)(unsafe.Add(a, uint32(ew))) = eu
	ku = *(*int32)(unsafe.Add(a, uint32(h)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = kv
	G = ev
	bF = ku
an:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	m.G0 = h + 32
	if G != 0 {
		goto cz
	}
cA:
	kD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+796))
	if kE == 0 {
		d = G
		goto a
	}
	bJ = c + 28
	eC = 0
	kF = m.G0
	Z = kF - 16
	m.G0 = Z
	kG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eD = *(*int32)(unsafe.Add(a, uint32(kG)+88))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+248))
	*(*int32)(unsafe.Add(a, uint32(eD)+248)) = eC
	if eE == eC {
		goto ao
	}
	aS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	kH = *(*int32)(unsafe.Add(a, uint32(aS)+1100))
	if 1 < kH {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aS)+160))
	*(*int32)(unsafe.Add(a, uint32(aS)+160)) = bK + 1
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1304)))
	if kI != 0 {
		bM = bK
		goto ap
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ao)+1100))
	if kJ == 4 {
		bM = bK
		goto ap
	}
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(bL)+1304)) = uint8(eF)
	eG = 12
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ao + eG
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = eE
	kK = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = Z + 4
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	m.StepsLeft = b - 1
	Fn5501(m, kL, ao, Z+eG)
	a = m.M
	b = m.StepsLeft
	kM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kN
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(bL)+1304)) = uint8(kO)
	kP = *(*int32)(unsafe.Add(a, uint32(aS)+160))
	bM = kP - eF
ap:
	*(*int32)(unsafe.Add(a, uint32(aS)+160)) = bM
ao:
	m.G0 = Z + 16
	d = G
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	jM = m.G0
	f = jM - 32
	m.G0 = f
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	jN = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	dW = *(*int32)(unsafe.Add(a, uint32(jN+56)))
	jO = *(*int32)(unsafe.Add(a, uint32(dW)+224))
	if jO != 0 {
		goto cB
	}
	dX = dV + 72
	m.StepsLeft = b - 1
	jP = Fn6632(m, l1, dX, 28, 1)
	a = m.M
	b = m.StepsLeft
	if jP == 0 {
		goto cC
	}
	jR = *(*int32)(unsafe.Add(a, uint32(dX)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR+56)))
	dY = jS
cD:
	bt = *(*int32)(unsafe.Add(a, uint32(dY)+228))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bt
	dZ = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d0
	if bt == 0 {
		goto cE
	}
	d1 = 0
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	d2 = Fn5881(m, l1, 25493792, jT, bt, 4, d1)
	a = m.M
	b = m.StepsLeft
	d3 = 20
	d4 = l1 + d3
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d2
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + d3
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d5
	if d2 != 0 {
		goto cF
	}
	d6 = d5
	d7 = d1
	d8 = d4
cG:
	*(*int32)(unsafe.Add(a, uint32(d8))) = d6
	jX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bu = jY
	F = d7
	bv = jX
aq:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu
	m.G0 = f + 32
	if F != 0 {
		goto cH
	}
cI:
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+796))
	if j7 == 0 {
		d = F
		goto a
	}
	bz = c + 28
	ee = 0
	j8 = m.G0
	Y = j8 - 16
	m.G0 = Y
	j9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	ef = *(*int32)(unsafe.Add(a, uint32(j9)+88))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+248))
	*(*int32)(unsafe.Add(a, uint32(ef)+248)) = ee
	if eg == ee {
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)+1100))
	if 1 < ka {
		goto ar
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)+160))
	*(*int32)(unsafe.Add(a, uint32(aQ)+160)) = bA + 1
	an = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(an)+84))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+1304)))
	if kb != 0 {
		bC = bA
		goto as
	}
	kc = *(*int32)(unsafe.Add(a, uint32(an)+1100))
	if kc == 4 {
		bC = bA
		goto as
	}
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(bB)+1304)) = uint8(eh)
	ei = 12
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = an + ei
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = eg
	kd = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = Y + 4
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(an)+88))
	m.StepsLeft = b - 1
	Fn5501(m, ke, an, Y+ei)
	a = m.M
	b = m.StepsLeft
	kf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kg
	kh = 0
	*(*uint8)(unsafe.Add(a, uint32(bB)+1304)) = uint8(kh)
	ki = *(*int32)(unsafe.Add(a, uint32(aQ)+160))
	bC = ki - eh
as:
	*(*int32)(unsafe.Add(a, uint32(aQ)+160)) = bC
ar:
	m.G0 = Y + 16
	d = F
	goto a
aU:
	dT = 25494080
	goto aV
aW:
	dU = 25493792
	goto aX
cB:
	dY = dW
	goto cD
cC:
	jQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f + 8
	bu = jQ
	F = 0
	bv = l1 + 12
	goto aq
cE:
	bu = d0
	F = 0
	bv = dZ
	goto aq
cF:
	m.StepsLeft = b - 1
	jU = Fn1633(m, l1, 11, 0, f+28, 0)
	a = m.M
	b = m.StepsLeft
	jV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d6 = jW
	d7 = jU
	d8 = jV
	goto cG
cH:
	rk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rk | -498216206336
	aP = 0
	d9 = 16
	dw = *(*int64)(unsafe.Add(a, uint32(c+d9)))
	*(*int64)(unsafe.Add(a, uint32(F+d9))) = dw
	if uint64(dw) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dw)&-1048576)))
	if g == 0 {
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if ea != F {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(aP) < uint32(aA) {
		goto cJ
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ec = j0 + aA
	if uint32(ec) < uint32(aP) {
		goto v
	}
	bw = 1
	bx = ec
cK:
	if uint32(aP) < uint32(aA) {
		goto cL
	}
	by = aA
cM:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = by
	if uint32(bw) < uint32(bx) {
		goto cN
	}
	ed = bw
cO:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ed - by
cP:
	iW = 0
	*(*int64)(unsafe.Add(a, uint32(F+32))) = iW
	*(*int64)(unsafe.Add(a, uint32(F+24))) = iW
	*(*int64)(unsafe.Add(a, uint32(F+40))) = -523986010112
	goto cI
cQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto cP
v:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if j1 != 1 {
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if j2 != 0 {
		goto d
	}
	if ea != 0 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = F
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(j4) < uint32(j5) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
cJ:
	eb = 1
	if uint32(eb) < uint32(aA) {
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bw = eb
	bx = jZ + aA
	goto cK
cL:
	by = aP
	goto cM
cN:
	ed = bx
	goto cO
cR:
	m.StepsLeft = b - 1
	j3 = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if j3 == 0 {
		goto cQ
	}
	goto cS
ct:
	em = ek
	goto cv
cu:
	kn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h + 8
	bE = kn
	G = 0
	bF = l1 + 12
	goto an
cw:
	bE = eo
	G = 0
	bF = en
	goto an
cx:
	m.StepsLeft = b - 1
	kr = Fn1633(m, l1, 11, 0, h+28, 0)
	a = m.M
	b = m.StepsLeft
	ks = *(*int32)(unsafe.Add(a, uint32(h)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eu = kt
	ev = kr
	ew = ks
	goto cy
cz:
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rl | -498216206336
	aR = 0
	ex = 16
	dx = *(*int64)(unsafe.Add(a, uint32(c+ex)))
	*(*int64)(unsafe.Add(a, uint32(G+ex))) = dx
	if uint64(dx) < 18446743571198377984 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dx)&-1048576)))
	if i == 0 {
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if ey != G {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(aR) < uint32(aB) {
		goto cT
	}
	kx = *(*int32)(unsafe.Add(a, uint32(i)+196))
	eA = kx + aB
	if uint32(eA) < uint32(aR) {
		goto w
	}
	bG = 1
	bH = eA
cU:
	if uint32(aR) < uint32(aB) {
		goto cV
	}
	bI = aB
cW:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bI
	if uint32(bG) < uint32(bH) {
		goto cX
	}
	eB = bG
cY:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = eB - bI
cZ:
	iX = 0
	*(*int64)(unsafe.Add(a, uint32(G+32))) = iX
	*(*int64)(unsafe.Add(a, uint32(G+24))) = iX
	*(*int64)(unsafe.Add(a, uint32(G+40))) = -523986010112
	goto cA
c0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto cZ
w:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ky != 1 {
		goto e
	}
	kz = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if kz != 0 {
		goto e
	}
	if ey != 0 {
		goto c1
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = G
	kB = *(*int32)(unsafe.Add(a, uint32(i)+172))
	kC = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(kB) < uint32(kC) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto e
cT:
	ez = 1
	if uint32(ez) < uint32(aB) {
		goto w
	}
	kw = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bG = ez
	bH = kw + aB
	goto cU
cV:
	bI = aR
	goto cW
cX:
	eB = bH
	goto cY
c1:
	m.StepsLeft = b - 1
	kA = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if kA == 0 {
		goto c0
	}
	goto c2
cl:
	eK = eI
	goto cn
cm:
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j + 8
	bO = kU
	H = 0
	bP = l1 + 12
	goto ak
co:
	bO = eM
	H = 0
	bP = eL
	goto ak
cp:
	m.StepsLeft = b - 1
	kY = Fn1633(m, l1, 11, 0, j+28, 0)
	a = m.M
	b = m.StepsLeft
	kZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	eS = k0
	eT = kY
	eU = kZ
	goto cq
cr:
	rm = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rm | -498216206336
	aT = 0
	eV = 16
	dy = *(*int64)(unsafe.Add(a, uint32(c+eV)))
	*(*int64)(unsafe.Add(a, uint32(H+eV))) = dy
	if uint64(dy) < 18446743571198377984 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dy)&-1048576)))
	if k == 0 {
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if eW != H {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(aT) < uint32(aC) {
		goto c3
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+196))
	eY = k4 + aC
	if uint32(eY) < uint32(aT) {
		goto x
	}
	bQ = 1
	bR = eY
c4:
	if uint32(aT) < uint32(aC) {
		goto c5
	}
	bS = aC
c6:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = bS
	if uint32(bQ) < uint32(bR) {
		goto c7
	}
	eZ = bQ
c8:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = eZ - bS
c9:
	iY = 0
	*(*int64)(unsafe.Add(a, uint32(H+32))) = iY
	*(*int64)(unsafe.Add(a, uint32(H+24))) = iY
	*(*int64)(unsafe.Add(a, uint32(H+40))) = -523986010112
	goto cs
da:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto c9
x:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if k5 != 1 {
		goto f
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if k6 != 0 {
		goto f
	}
	if eW != 0 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aT
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = H
	k8 = *(*int32)(unsafe.Add(a, uint32(k)+172))
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(k8) < uint32(k9) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto f
c3:
	eX = 1
	if uint32(eX) < uint32(aC) {
		goto x
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bQ = eX
	bR = k3 + aC
	goto c4
c5:
	bS = aT
	goto c6
c7:
	eZ = bR
	goto c8
db:
	m.StepsLeft = b - 1
	k7 = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if k7 == 0 {
		goto da
	}
	goto dc
cd:
	e8 = e6
	goto cf
ce:
	lr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l + 8
	bY = lr
	I = 0
	bZ = l1 + 12
	goto ah
cg:
	bY = fa
	I = 0
	bZ = e9
	goto ah
ch:
	m.StepsLeft = b - 1
	lv = Fn1633(m, l1, 11, 0, l+28, 0)
	a = m.M
	b = m.StepsLeft
	lw = *(*int32)(unsafe.Add(a, uint32(l)+20))
	lx = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fg = lx
	fh = lv
	fi = lw
	goto ci
cj:
	rn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rn | -498216206336
	aV = 0
	fj = 16
	dz = *(*int64)(unsafe.Add(a, uint32(c+fj)))
	*(*int64)(unsafe.Add(a, uint32(I+fj))) = dz
	if uint64(dz) < 18446743571198377984 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dz)&-1048576)))
	if n == 0 {
		goto g
	}
	fk = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if fk != I {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(aV) < uint32(aD) {
		goto dd
	}
	lB = *(*int32)(unsafe.Add(a, uint32(n)+196))
	fm = lB + aD
	if uint32(fm) < uint32(aV) {
		goto y
	}
	b0 = 1
	b1 = fm
de:
	if uint32(aV) < uint32(aD) {
		goto df
	}
	b2 = aD
dg:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = b2
	if uint32(b0) < uint32(b1) {
		goto dh
	}
	fn = b0
di:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = fn - b2
dj:
	iZ = 0
	*(*int64)(unsafe.Add(a, uint32(I+32))) = iZ
	*(*int64)(unsafe.Add(a, uint32(I+24))) = iZ
	*(*int64)(unsafe.Add(a, uint32(I+40))) = -523986010112
	goto ck
dk:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto dj
y:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if lC != 1 {
		goto g
	}
	lD = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if lD != 0 {
		goto g
	}
	if fk != 0 {
		goto dl
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = I
	lF = *(*int32)(unsafe.Add(a, uint32(n)+172))
	lG = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(lF) < uint32(lG) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 21)
	a = m.M
	b = m.StepsLeft
	goto g
dd:
	fl = 1
	if uint32(fl) < uint32(aD) {
		goto y
	}
	lA = *(*int32)(unsafe.Add(a, uint32(n)+196))
	b0 = fl
	b1 = lA + aD
	goto de
df:
	b2 = aV
	goto dg
dh:
	fn = b1
	goto di
dl:
	m.StepsLeft = b - 1
	lE = Fn1126(m, n+160, n+188)
	a = m.M
	b = m.StepsLeft
	if lE == 0 {
		goto dk
	}
	goto dm
b5:
	fw = fu
	goto b7
b6:
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o + 8
	b8 = lY
	J = 0
	b9 = l1 + 12
	goto ae
b8:
	b8 = fy
	J = 0
	b9 = fx
	goto ae
b9:
	m.StepsLeft = b - 1
	l5 = Fn1633(m, l1, 11, 0, o+28, 0)
	a = m.M
	b = m.StepsLeft
	l6 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	l7 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fE = l7
	fF = l5
	fG = l6
	goto ca
cb:
	ro = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ro | -498216206336
	aX = 0
	fH = 16
	dA = *(*int64)(unsafe.Add(a, uint32(c+fH)))
	*(*int64)(unsafe.Add(a, uint32(J+fH))) = dA
	if uint64(dA) < 18446743571198377984 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dA)&-1048576)))
	if p == 0 {
		goto h
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if fI != J {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if uint32(aX) < uint32(aE) {
		goto dn
	}
	mb = *(*int32)(unsafe.Add(a, uint32(p)+196))
	fK = mb + aE
	if uint32(fK) < uint32(aX) {
		goto z
	}
	ca = 1
	cb = fK
do:
	if uint32(aX) < uint32(aE) {
		goto dp
	}
	cc = aE
dq:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = cc
	if uint32(ca) < uint32(cb) {
		goto dr
	}
	fL = ca
ds:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = fL - cc
dt:
	i0 = 0
	*(*int64)(unsafe.Add(a, uint32(J+32))) = i0
	*(*int64)(unsafe.Add(a, uint32(J+24))) = i0
	*(*int64)(unsafe.Add(a, uint32(J+40))) = -523986010112
	goto cc
du:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto dt
z:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if mc != 1 {
		goto h
	}
	md = *(*int32)(unsafe.Add(a, uint32(J&-1048576)))
	if md != 0 {
		goto h
	}
	if fI != 0 {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = aX
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = J
	mf = *(*int32)(unsafe.Add(a, uint32(p)+172))
	mg = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(mf) < uint32(mg) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 21)
	a = m.M
	b = m.StepsLeft
	goto h
dn:
	fJ = 1
	if uint32(fJ) < uint32(aE) {
		goto z
	}
	ma = *(*int32)(unsafe.Add(a, uint32(p)+196))
	ca = fJ
	cb = ma + aE
	goto do
dp:
	cc = aX
	goto dq
dr:
	fL = cb
	goto ds
dv:
	m.StepsLeft = b - 1
	me = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if me == 0 {
		goto du
	}
	goto dw
bX:
	fU = fS
	goto bZ
bY:
	my = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = q + 8
	ci = my
	K = 0
	cj = l1 + 12
	goto ab
b0:
	ci = fW
	K = 0
	cj = fV
	goto ab
b1:
	m.StepsLeft = b - 1
	mC = Fn1633(m, l1, 11, 0, q+28, 0)
	a = m.M
	b = m.StepsLeft
	mD = *(*int32)(unsafe.Add(a, uint32(q)+20))
	mE = *(*int32)(unsafe.Add(a, uint32(q)+24))
	f2 = mE
	f3 = mC
	f4 = mD
	goto b2
b3:
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rp | -498216206336
	aZ = 0
	f5 = 16
	dB = *(*int64)(unsafe.Add(a, uint32(c+f5)))
	*(*int64)(unsafe.Add(a, uint32(K+f5))) = dB
	if uint64(dB) < 18446743571198377984 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dB)&-1048576)))
	if r == 0 {
		goto i
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if f6 != K {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if uint32(aZ) < uint32(aF) {
		goto dx
	}
	mI = *(*int32)(unsafe.Add(a, uint32(r)+196))
	f8 = mI + aF
	if uint32(f8) < uint32(aZ) {
		goto A
	}
	ck = 1
	cl = f8
dy:
	if uint32(aZ) < uint32(aF) {
		goto dz
	}
	cm = aF
dA:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = cm
	if uint32(ck) < uint32(cl) {
		goto dB
	}
	f9 = ck
dC:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = f9 - cm
dD:
	i1 = 0
	*(*int64)(unsafe.Add(a, uint32(K+32))) = i1
	*(*int64)(unsafe.Add(a, uint32(K+24))) = i1
	*(*int64)(unsafe.Add(a, uint32(K+40))) = -523986010112
	goto b4
dE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto dD
A:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if mJ != 1 {
		goto i
	}
	mK = *(*int32)(unsafe.Add(a, uint32(K&-1048576)))
	if mK != 0 {
		goto i
	}
	if f6 != 0 {
		goto dF
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = aZ
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = K
	mM = *(*int32)(unsafe.Add(a, uint32(r)+172))
	mN = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if uint32(mM) < uint32(mN) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 21)
	a = m.M
	b = m.StepsLeft
	goto i
dx:
	f7 = 1
	if uint32(f7) < uint32(aF) {
		goto A
	}
	mH = *(*int32)(unsafe.Add(a, uint32(r)+196))
	ck = f7
	cl = mH + aF
	goto dy
dz:
	cm = aZ
	goto dA
dB:
	f9 = cl
	goto dC
dF:
	m.StepsLeft = b - 1
	mL = Fn1126(m, r+160, r+188)
	a = m.M
	b = m.StepsLeft
	if mL == 0 {
		goto dE
	}
	goto dG
bP:
	gi = gg
	goto bR
bQ:
	m5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = s + 8
	cs = m5
	L = 0
	ct = l1 + 12
	goto Y
bS:
	cs = gk
	L = 0
	ct = gj
	goto Y
bT:
	m.StepsLeft = b - 1
	m9 = Fn1633(m, l1, 11, 0, s+28, 0)
	a = m.M
	b = m.StepsLeft
	na = *(*int32)(unsafe.Add(a, uint32(s)+20))
	nb = *(*int32)(unsafe.Add(a, uint32(s)+24))
	gr = nb
	gs = m9
	gt = na
	goto bU
bV:
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rq | -498216206336
	a1 = 0
	gu = 16
	dC = *(*int64)(unsafe.Add(a, uint32(c+gu)))
	*(*int64)(unsafe.Add(a, uint32(L+gu))) = dC
	if uint64(dC) < 18446743571198377984 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dC)&-1048576)))
	if t == 0 {
		goto j
	}
	gv = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if gv != L {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if uint32(a1) < uint32(aG) {
		goto dH
	}
	nf = *(*int32)(unsafe.Add(a, uint32(t)+196))
	gx = nf + aG
	if uint32(gx) < uint32(a1) {
		goto B
	}
	cu = 1
	cv = gx
dI:
	if uint32(a1) < uint32(aG) {
		goto dJ
	}
	cw = aG
dK:
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = cw
	if uint32(cu) < uint32(cv) {
		goto dL
	}
	gy = cu
dM:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = gy - cw
dN:
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(L+32))) = i2
	*(*int64)(unsafe.Add(a, uint32(L+24))) = i2
	*(*int64)(unsafe.Add(a, uint32(L+40))) = -523986010112
	goto bW
dO:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto dN
B:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if ng != 1 {
		goto j
	}
	nh = *(*int32)(unsafe.Add(a, uint32(L&-1048576)))
	if nh != 0 {
		goto j
	}
	if gv != 0 {
		goto dP
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = a1
	*(*int32)(unsafe.Add(a, uint32(t)+188)) = L
	nj = *(*int32)(unsafe.Add(a, uint32(t)+172))
	nk = *(*int32)(unsafe.Add(a, uint32(t)+184))
	if uint32(nj) < uint32(nk) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, t, 21)
	a = m.M
	b = m.StepsLeft
	goto j
dH:
	gw = 1
	if uint32(gw) < uint32(aG) {
		goto B
	}
	ne = *(*int32)(unsafe.Add(a, uint32(t)+196))
	cu = gw
	cv = ne + aG
	goto dI
dJ:
	cw = a1
	goto dK
dL:
	gy = cv
	goto dM
dP:
	m.StepsLeft = b - 1
	ni = Fn1126(m, t+160, t+188)
	a = m.M
	b = m.StepsLeft
	if ni == 0 {
		goto dO
	}
	goto dQ
bH:
	gH = gF
	goto bJ
bI:
	nC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u + 8
	cC = nC
	N = 0
	cD = l1 + 12
	goto V
bK:
	cC = gJ
	N = 0
	cD = gI
	goto V
bL:
	m.StepsLeft = b - 1
	nG = Fn1633(m, l1, 11, 0, u+28, 0)
	a = m.M
	b = m.StepsLeft
	nH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	nI = *(*int32)(unsafe.Add(a, uint32(u)+24))
	gP = nI
	gQ = nG
	gR = nH
	goto bM
bN:
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rr | -498216206336
	a3 = 0
	gS = 16
	dD = *(*int64)(unsafe.Add(a, uint32(c+gS)))
	*(*int64)(unsafe.Add(a, uint32(N+gS))) = dD
	if uint64(dD) < 18446743571198377984 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dD)&-1048576)))
	if v == 0 {
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(v)+188))
	if gT != N {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)+192))
	if uint32(a3) < uint32(aH) {
		goto dR
	}
	nM = *(*int32)(unsafe.Add(a, uint32(v)+196))
	gV = nM + aH
	if uint32(gV) < uint32(a3) {
		goto C
	}
	cE = 1
	cF = gV
dS:
	if uint32(a3) < uint32(aH) {
		goto dT
	}
	cG = aH
dU:
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = cG
	if uint32(cE) < uint32(cF) {
		goto dV
	}
	gW = cE
dW:
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = gW - cG
dX:
	i3 = 0
	*(*int64)(unsafe.Add(a, uint32(N+32))) = i3
	*(*int64)(unsafe.Add(a, uint32(N+24))) = i3
	*(*int64)(unsafe.Add(a, uint32(N+40))) = -523986010112
	goto bO
dY:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto dX
C:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if nN != 1 {
		goto k
	}
	nO = *(*int32)(unsafe.Add(a, uint32(N&-1048576)))
	if nO != 0 {
		goto k
	}
	if gT != 0 {
		goto dZ
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = a3
	*(*int32)(unsafe.Add(a, uint32(v)+188)) = N
	nQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	nR = *(*int32)(unsafe.Add(a, uint32(v)+184))
	if uint32(nQ) < uint32(nR) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, v, 21)
	a = m.M
	b = m.StepsLeft
	goto k
dR:
	gU = 1
	if uint32(gU) < uint32(aH) {
		goto C
	}
	nL = *(*int32)(unsafe.Add(a, uint32(v)+196))
	cE = gU
	cF = nL + aH
	goto dS
dT:
	cG = a3
	goto dU
dV:
	gW = cF
	goto dW
dZ:
	m.StepsLeft = b - 1
	nP = Fn1126(m, v+160, v+188)
	a = m.M
	b = m.StepsLeft
	if nP == 0 {
		goto dY
	}
	goto d0
bz:
	g5 = g3
	goto bB
bA:
	n9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = w + 8
	cM = n9
	O = 0
	cN = l1 + 12
	goto S
bC:
	cM = g7
	O = 0
	cN = g6
	goto S
bD:
	m.StepsLeft = b - 1
	od = Fn1633(m, l1, 11, 0, w+28, 0)
	a = m.M
	b = m.StepsLeft
	oe = *(*int32)(unsafe.Add(a, uint32(w)+20))
	of = *(*int32)(unsafe.Add(a, uint32(w)+24))
	hd = of
	he = od
	hf = oe
	goto bE
bF:
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rs | -498216206336
	a5 = 0
	hg = 16
	dE = *(*int64)(unsafe.Add(a, uint32(c+hg)))
	*(*int64)(unsafe.Add(a, uint32(O+hg))) = dE
	if uint64(dE) < 18446743571198377984 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dE)&-1048576)))
	if x == 0 {
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(x)+188))
	if hh != O {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if uint32(a5) < uint32(aI) {
		goto d1
	}
	oj = *(*int32)(unsafe.Add(a, uint32(x)+196))
	hj = oj + aI
	if uint32(hj) < uint32(a5) {
		goto D
	}
	cO = 1
	cP = hj
d2:
	if uint32(a5) < uint32(aI) {
		goto d3
	}
	cQ = aI
d4:
	*(*int32)(unsafe.Add(a, uint32(x)+192)) = cQ
	if uint32(cO) < uint32(cP) {
		goto d5
	}
	hk = cO
d6:
	*(*int32)(unsafe.Add(a, uint32(x)+196)) = hk - cQ
d7:
	i4 = 0
	*(*int64)(unsafe.Add(a, uint32(O+32))) = i4
	*(*int64)(unsafe.Add(a, uint32(O+24))) = i4
	*(*int64)(unsafe.Add(a, uint32(O+40))) = -523986010112
	goto bG
d8:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto d7
D:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if ok != 1 {
		goto l
	}
	ol = *(*int32)(unsafe.Add(a, uint32(O&-1048576)))
	if ol != 0 {
		goto l
	}
	if hh != 0 {
		goto d9
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(x)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+192)) = a5
	*(*int32)(unsafe.Add(a, uint32(x)+188)) = O
	on = *(*int32)(unsafe.Add(a, uint32(x)+172))
	oo = *(*int32)(unsafe.Add(a, uint32(x)+184))
	if uint32(on) < uint32(oo) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, x, 21)
	a = m.M
	b = m.StepsLeft
	goto l
d1:
	hi = 1
	if uint32(hi) < uint32(aI) {
		goto D
	}
	oi = *(*int32)(unsafe.Add(a, uint32(x)+196))
	cO = hi
	cP = oi + aI
	goto d2
d3:
	cQ = a5
	goto d4
d5:
	hk = cP
	goto d6
d9:
	m.StepsLeft = b - 1
	om = Fn1126(m, x+160, x+188)
	a = m.M
	b = m.StepsLeft
	if om == 0 {
		goto d8
	}
	goto ea
br:
	ht = hr
	goto bt
bs:
	oG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y + 8
	cW = oG
	P = 0
	cX = l1 + 12
	goto P
bu:
	cW = hv
	P = 0
	cX = hu
	goto P
bv:
	m.StepsLeft = b - 1
	oK = Fn1633(m, l1, 11, 0, y+28, 0)
	a = m.M
	b = m.StepsLeft
	oL = *(*int32)(unsafe.Add(a, uint32(y)+20))
	oM = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hB = oM
	hC = oK
	hD = oL
	goto bw
bx:
	rt = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rt | -498216206336
	a7 = 0
	hE = 16
	dF = *(*int64)(unsafe.Add(a, uint32(c+hE)))
	*(*int64)(unsafe.Add(a, uint32(P+hE))) = dF
	if uint64(dF) < 18446743571198377984 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dF)&-1048576)))
	if z == 0 {
		goto m
	}
	hF = *(*int32)(unsafe.Add(a, uint32(z)+188))
	if hF != P {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if uint32(a7) < uint32(aJ) {
		goto eb
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(z)+196))
	hH = oQ + aJ
	if uint32(hH) < uint32(a7) {
		goto E
	}
	cY = 1
	cZ = hH
ec:
	if uint32(a7) < uint32(aJ) {
		goto ed
	}
	c0 = aJ
ee:
	*(*int32)(unsafe.Add(a, uint32(z)+192)) = c0
	if uint32(cY) < uint32(cZ) {
		goto ef
	}
	hI = cY
eg:
	*(*int32)(unsafe.Add(a, uint32(z)+196)) = hI - c0
eh:
	i5 = 0
	*(*int64)(unsafe.Add(a, uint32(P+32))) = i5
	*(*int64)(unsafe.Add(a, uint32(P+24))) = i5
	*(*int64)(unsafe.Add(a, uint32(P+40))) = -523986010112
	goto by
ei:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto eh
E:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if oR != 1 {
		goto m
	}
	oS = *(*int32)(unsafe.Add(a, uint32(P&-1048576)))
	if oS != 0 {
		goto m
	}
	if hF != 0 {
		goto ej
	}
ek:
	*(*int32)(unsafe.Add(a, uint32(z)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+192)) = a7
	*(*int32)(unsafe.Add(a, uint32(z)+188)) = P
	oU = *(*int32)(unsafe.Add(a, uint32(z)+172))
	oV = *(*int32)(unsafe.Add(a, uint32(z)+184))
	if uint32(oU) < uint32(oV) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, z, 21)
	a = m.M
	b = m.StepsLeft
	goto m
eb:
	hG = 1
	if uint32(hG) < uint32(aJ) {
		goto E
	}
	oP = *(*int32)(unsafe.Add(a, uint32(z)+196))
	cY = hG
	cZ = oP + aJ
	goto ec
ed:
	c0 = a7
	goto ee
ef:
	hI = cZ
	goto eg
ej:
	m.StepsLeft = b - 1
	oT = Fn1126(m, z+160, z+188)
	a = m.M
	b = m.StepsLeft
	if oT == 0 {
		goto ei
	}
	goto ek
bj:
	hR = hP
	goto bl
bk:
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A + 8
	c6 = pd
	Q = 0
	c7 = l1 + 12
	goto M
bm:
	c6 = hT
	Q = 0
	c7 = hS
	goto M
bn:
	m.StepsLeft = b - 1
	ph = Fn1633(m, l1, 11, 0, A+28, 0)
	a = m.M
	b = m.StepsLeft
	pi = *(*int32)(unsafe.Add(a, uint32(A)+20))
	pj = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hZ = pj
	h0 = ph
	h1 = pi
	goto bo
bp:
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ru | -498216206336
	a9 = 0
	h2 = 16
	dG = *(*int64)(unsafe.Add(a, uint32(c+h2)))
	*(*int64)(unsafe.Add(a, uint32(Q+h2))) = dG
	if uint64(dG) < 18446743571198377984 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dG)&-1048576)))
	if B == 0 {
		goto n
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+188))
	if h3 != Q {
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)+192))
	if uint32(a9) < uint32(aK) {
		goto el
	}
	pn = *(*int32)(unsafe.Add(a, uint32(B)+196))
	h5 = pn + aK
	if uint32(h5) < uint32(a9) {
		goto F
	}
	c8 = 1
	c9 = h5
em:
	if uint32(a9) < uint32(aK) {
		goto en
	}
	da = aK
eo:
	*(*int32)(unsafe.Add(a, uint32(B)+192)) = da
	if uint32(c8) < uint32(c9) {
		goto ep
	}
	h6 = c8
eq:
	*(*int32)(unsafe.Add(a, uint32(B)+196)) = h6 - da
er:
	i6 = 0
	*(*int64)(unsafe.Add(a, uint32(Q+32))) = i6
	*(*int64)(unsafe.Add(a, uint32(Q+24))) = i6
	*(*int64)(unsafe.Add(a, uint32(Q+40))) = -523986010112
	goto bq
es:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto er
F:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if po != 1 {
		goto n
	}
	pp = *(*int32)(unsafe.Add(a, uint32(Q&-1048576)))
	if pp != 0 {
		goto n
	}
	if h3 != 0 {
		goto et
	}
eu:
	*(*int32)(unsafe.Add(a, uint32(B)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+192)) = a9
	*(*int32)(unsafe.Add(a, uint32(B)+188)) = Q
	pr = *(*int32)(unsafe.Add(a, uint32(B)+172))
	ps = *(*int32)(unsafe.Add(a, uint32(B)+184))
	if uint32(pr) < uint32(ps) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3388(m, B, 21)
	a = m.M
	b = m.StepsLeft
	goto n
el:
	h4 = 1
	if uint32(h4) < uint32(aK) {
		goto F
	}
	pm = *(*int32)(unsafe.Add(a, uint32(B)+196))
	c8 = h4
	c9 = pm + aK
	goto em
en:
	da = a9
	goto eo
ep:
	h6 = c9
	goto eq
et:
	m.StepsLeft = b - 1
	pq = Fn1126(m, B+160, B+188)
	a = m.M
	b = m.StepsLeft
	if pq == 0 {
		goto es
	}
	goto eu
bb:
	ig = id
	goto bd
bc:
	pK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C + 8
	dg = pK
	R = 0
	dh = l1 + 12
	goto J
be:
	dg = ii
	R = 0
	dh = ih
	goto J
bf:
	m.StepsLeft = b - 1
	pO = Fn1633(m, l1, 11, 0, C+28, 0)
	a = m.M
	b = m.StepsLeft
	pP = *(*int32)(unsafe.Add(a, uint32(C)+20))
	pQ = *(*int32)(unsafe.Add(a, uint32(C)+24))
	io = pQ
	ip = pO
	iq = pP
	goto bg
bh:
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = rv | -498216206336
	bb = 0
	ir = 16
	dH = *(*int64)(unsafe.Add(a, uint32(c+ir)))
	*(*int64)(unsafe.Add(a, uint32(R+ir))) = dH
	if uint64(dH) < 18446743571198377984 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dH)&-1048576)))
	if D == 0 {
		goto o
	}
	is = *(*int32)(unsafe.Add(a, uint32(D)+188))
	if is != R {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)+192))
	if uint32(bb) < uint32(aL) {
		goto ev
	}
	pU = *(*int32)(unsafe.Add(a, uint32(D)+196))
	iu = pU + aL
	if uint32(iu) < uint32(bb) {
		goto G
	}
	di = 1
	dj = iu
ew:
	if uint32(bb) < uint32(aL) {
		goto ex
	}
	dk = aL
ey:
	*(*int32)(unsafe.Add(a, uint32(D)+192)) = dk
	if uint32(di) < uint32(dj) {
		goto ez
	}
	iv = di
eA:
	*(*int32)(unsafe.Add(a, uint32(D)+196)) = iv - dk
eB:
	i7 = 0
	*(*int64)(unsafe.Add(a, uint32(R+32))) = i7
	*(*int64)(unsafe.Add(a, uint32(R+24))) = i7
	*(*int64)(unsafe.Add(a, uint32(R+40))) = -523986010112
	goto bi
eC:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto eB
G:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(D)+273)))
	if pV != 1 {
		goto o
	}
	pW = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if pW != 0 {
		goto o
	}
	if is != 0 {
		goto eD
	}
eE:
	*(*int32)(unsafe.Add(a, uint32(D)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+192)) = bb
	*(*int32)(unsafe.Add(a, uint32(D)+188)) = R
	pY = *(*int32)(unsafe.Add(a, uint32(D)+172))
	pZ = *(*int32)(unsafe.Add(a, uint32(D)+184))
	if uint32(pY) < uint32(pZ) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3388(m, D, 21)
	a = m.M
	b = m.StepsLeft
	goto o
ev:
	it = 1
	if uint32(it) < uint32(aL) {
		goto G
	}
	pT = *(*int32)(unsafe.Add(a, uint32(D)+196))
	di = it
	dj = pT + aL
	goto ew
ex:
	dk = bb
	goto ey
ez:
	iv = dj
	goto eA
eD:
	m.StepsLeft = b - 1
	pX = Fn1126(m, D+160, D+188)
	a = m.M
	b = m.StepsLeft
	if pX == 0 {
		goto eC
	}
	goto eE
eF:
	bh = iR
	goto I
eG:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599187
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614224
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8609774
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if e < 0 {
		goto eI
	}
	S = *(*int32)(unsafe.Add(a, uint32(am)))
	iB = *(*int32)(unsafe.Add(a, uint32(S+24)))
	if iB != 0 {
		aM = iB
		goto q
	}
	X = 0
	qg = *(*int32)(unsafe.Add(a, uint32(S)+12))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(qg-16))))
	if qh&8 != 0 {
		al = X
		goto c
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(S+16)))
	if i8&-4294967296 == -515396075520 {
		al = X
		goto c
	}
	iC = base.I32_wrap_i64(i8)
	if iC == 0 {
		al = X
		goto c
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(iC+40)))
	if base.B2i32(i9&8 == 0) == 0 {
		goto eJ
	}
	if i9&16 == 0 {
		al = X
		goto c
	}
	qi = *(*int32)(unsafe.Add(a, uint32(S+24)))
	if qi != 0 {
		al = X
		goto c
	}
	qj = *(*int32)(unsafe.Add(a, uint32(S+32)))
	if qj != 0 {
		al = X
		goto c
	}
	qk = *(*int32)(unsafe.Add(a, uint32(S+56)))
	if qk != 0 {
		al = 1
		goto c
	}
	ql = *(*int32)(unsafe.Add(a, uint32(S - -64)))
	al = base.B2i32(ql != 0)
c:
	iD = al
eK:
	if iD != 0 {
		aM = X
		goto q
	}
	qm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm-16))))
	if qn&8 == 0 {
		aM = X
		goto q
	}
	iE = *(*int32)(unsafe.Add(a, uint32(S+16)))
	qo = *(*int32)(unsafe.Add(a, uint32(iE)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	if qq != 25489056 {
		aM = X
		goto q
	}
	qr = *(*int32)(unsafe.Add(a, uint32(S+48)))
	if qr == 0 {
		aM = X
		goto q
	}
	qs = *(*int32)(unsafe.Add(a, uint32(iE+16)))
	qt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qs)+8))))
	qu = *(*int32)(unsafe.Add(a, uint32(S+32)))
	qv = *(*int32)(unsafe.Add(a, uint32(S)))
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	bd = *(*int32)(unsafe.Add(a, uint32(qw)))
	if base.B2i32(uint32(bd) < 25493792)|base.B2i32(25494656 <= uint32(bd)) != 0 {
		goto eL
	}
	iF = 25494368
	if uint32(bd) < uint32(iF) {
		goto eM
	}
	iG = iF
eN:
	if uint32(bd) < 25494080 {
		goto eO
	}
	iH = iG
eP:
	dp = base.I32_div_s(bd-iH, int32(24))
	if base.B2i32(14 < uint32(dp))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(dp)%32))&1 == 0) != 0 {
		goto eQ
	}
	qx = *(*int32)(unsafe.Add(a, uint32(dp<<2)+uint32(_consts[41])))
	iI = qx
eR:
	qy = base.I32_div_u_s(qt-qu, iI)
	aM = qy
q:
	if uint32(aM) < uint32(az+e) {
		goto eH
	}
	m.StepsLeft = b - 1
	qz = Fn6050(m, l1, am)
	a = m.M
	b = m.StepsLeft
	if qz != 0 {
		goto eS
	}
	iR = 0
eT:
	m.G0 = ak + 16
	goto eF
eJ:
	iD = 1
	goto eK
eQ:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	iI = 1
	goto eR
eM:
	iG = 25494080
	goto eN
eO:
	iH = 25493792
	goto eP
eS:
	qA = *(*int32)(unsafe.Add(a, uint32(am)))
	ja = *(*int64)(unsafe.Add(a, uint32(qA+16)))
	qB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ak + 4
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = qB
	if ja&-4294967296 != -515396075520 {
		goto eU
	}
	iJ = 0
eV:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(am)))
	qC = *(*int32)(unsafe.Add(a, uint32(iK)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	dq = *(*int32)(unsafe.Add(a, uint32(qD)))
	iL = 25494368
	if uint32(dq) < uint32(iL) {
		goto eW
	}
	iM = iL
eX:
	if uint32(dq) < 25494080 {
		goto eY
	}
	iN = iM
eZ:
	dr = base.I32_div_s(dq-iN, int32(24))
	if base.B2i32(13 < uint32(dr))|base.B2i32(int32(base.Ui32(int32(12287))>>(uint(dr)%32))&1 == 0) != 0 {
		goto eG
	}
	T = ak + 12
	qE = *(*int32)(unsafe.Add(a, uint32(iK+32)))
	qF = *(*int32)(unsafe.Add(a, uint32(dr<<2)+uint32(_consts[42])))
	U = int32(int64(qE) + int64(az<<(uint(qF)%32)))
	qG = *(*int32)(unsafe.Add(a, uint32(am)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	ds = *(*int32)(unsafe.Add(a, uint32(qI)))
	iO = 25494368
	if uint32(ds) < uint32(iO) {
		goto e0
	}
	iP = iO
e1:
	if uint32(ds) < 25494080 {
		goto e2
	}
	iQ = iP
e3:
	qJ = base.I32_div_s(ds-iQ, int32(24))
	switch qJ {
	case 0:
		goto e4
	case 1:
		goto e5
	case 2:
		goto e6
	case 3:
		goto e7
	case 4:
		goto e8
	case 5:
		goto e9
	case 6:
		goto fa
	case 7:
		goto fb
	case 8:
		goto fc
	case 9:
		goto fd
	case 10:
		goto fe
	case 11:
		goto ff
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	iJ = base.I32_wrap_i64(ja)
	goto eV
eW:
	iM = 25494080
	goto eX
eY:
	iN = 25493792
	goto eZ
b:
	qW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qX
	iR = V
	goto eT
e4:
	m.StepsLeft = b - 1
	qV = Fn6069(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qV
	goto b
ff:
	m.StepsLeft = b - 1
	qU = Fn6080(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qU
	goto b
fe:
	m.StepsLeft = b - 1
	qT = Fn6079(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qT
	goto b
fd:
	m.StepsLeft = b - 1
	qS = Fn6078(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qS
	goto b
fc:
	m.StepsLeft = b - 1
	qR = Fn6077(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qR
	goto b
fb:
	m.StepsLeft = b - 1
	qQ = Fn6076(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qQ
	goto b
fa:
	m.StepsLeft = b - 1
	qP = Fn6075(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qP
	goto b
e9:
	m.StepsLeft = b - 1
	qO = Fn6074(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qO
	goto b
e8:
	m.StepsLeft = b - 1
	qN = Fn6073(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qN
	goto b
e7:
	m.StepsLeft = b - 1
	qM = Fn6072(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qM
	goto b
e6:
	m.StepsLeft = b - 1
	qL = Fn6071(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qL
	goto b
e5:
	m.StepsLeft = b - 1
	qK = Fn6070(m, l1, T, base.I64_extend_i32_u(U), base.I64_extend_i32_u(e), 8637760)
	a = m.M
	b = m.StepsLeft
	V = qK
	goto b
e0:
	iP = 25494080
	goto e1
e2:
	iQ = 25493792
	goto e3
aJ:
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = base.I64_extend_i32_u(bh) | -498216206336
	qY = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	dt = qY - 1
	qZ = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	iS = *(*int32)(unsafe.Add(a, uint32(qZ)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	if uint32(iT) <= uint32(dt) {
		goto av
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(iS)))
	be = q0 + dt<<3
	q1 = m.G0
	aN = q1 - 16
	m.G0 = aN
	aO = *(*int64)(unsafe.Add(a, uint32(be)))
	if uint64(aO) < 18446743571198377984 {
		goto r
	}
	bf = base.I32_wrap_i64(aO)
	bi = bf & -1048576
	q2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if q2 != 0 {
		goto r
	}
	du = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	q3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(du)+8))))
	if q3 == 0 {
		goto r
	}
	q4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi+int32(uint32(bf)>>6)&16380-192)))))
	if int32(uint32(q4)>>(uint(int32(uint32(bf)>>3))%32))&1 != 0 {
		goto r
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(du)+16)))
	if q5 == 1 {
		goto fg
	}
fh:
	ra = *(*int32)(unsafe.Add(a, uint32(du)+4))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bf&-4096)+4)))
	rc = *(*int32)(unsafe.Add(a, uint32(rb<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, ra, bf, rc)
	a = m.M
	b = m.StepsLeft
r:
	dI = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(be))) = dI
	if uint64(dI) < 18446743571198377984 {
		goto at
	}
	dv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dI)&-1048576)))
	if dv == 0 {
		goto at
	}
	if 18446743571198377984 <= uint64(aO) {
		goto fi
	}
fj:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = be
	m.StepsLeft = b - 1
	Fn1422(m, dv, dv, aN+8, 19)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = aN + 16
	goto aK
fg:
	q6 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+68))
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8+172)))
	if q7 != q9 {
		goto r
	}
	goto fh
at:
	if uint64(aO) < 18446743571198377984 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aO)&-1048576)))
	if bg == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = be
	re = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+273)))
	if re != 1 {
		goto p
	}
	rf = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	if be == rf {
		goto fk
	}
	m.StepsLeft = b - 1
	Fn1413(m, bg, aN+12)
	a = m.M
	b = m.StepsLeft
	goto p
fi:
	rd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aO)&-1048576)))
	if rd != 0 {
		goto p
	}
	goto fj
fk:
	*(*int32)(unsafe.Add(a, uint32(bg)+28)) = 0
	goto p
}
func Fn5091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, bs, b, an, bt, bu, ao, ap, bv, bw, i, aq, bx, by, J, bz int32
	var v, bA, bB, bC, bD, ar, as, bE, bF, bG, K, bH, c, at, L, bI int32
	var f, au, z, l, bJ, bK, bL, av, bM, aw, ax, ay, az, bN, aA, bO int32
	var bP, bQ, N, aB, aC, bR, p, bS, q, bT, bU, bV, aD, bW, bX, bY int32
	var bZ, aE, w, O, aF, b0, b1, b2, b3, b4, b5, P, b6, b7, b8, b9 int32
	var ca, cb, Q, cc, cd, ce, cf, cg, ch, A, aG, ci, cj, ck, cl, cm int32
	var cn, R, aH, S, co, cp, cq, cr, cs, r, ct, cu, T, cv, cw, cx int32
	var x, U, aI, cy, aJ, aK, aL, aM, cz, aN, V, aO, y, aP, cA, cB int32
	var W, cC, cD, cE, cF, X, cG, cH, aQ, aR, cI, cJ, cK, aS, aT, aU int32
	var cL, cM, cN, cO, cP, Y, Z, cQ, cR, cS, cT, cU, aa, cV, cW, cX int32
	var cY, aV, cZ, B, s, c0, aW, c1, aX, c2, c3, c4, aY, c5, aZ, c6 int32
	var c7, c8, C, ab, c9, D, ac, a0, da, a1, j, db, t, dc, a2, g int32
	var h, E, ad, a3, a4, a5, a6, a7, a8, ae, dd, de, df, dg, dh, e int32
	var a9, ba, bb, di, af, dj, F, bc, dk, n, G, o, dl, dm, ag, dn int32
	var do, bd, dp, dq, be, dr, ds, H, dt, du, dv, dw, bf, dx, dy int32
	var dz, dA, bg, bh, bi, bj, dB, bk, bl, bm, ah, dC, ai, dD, dE, dF int64
	var aj, bn, bo, bp, dG, u, ak, al, am, I, dH int64
	var bq, br float64
	k = 0
	bs = m.G0
	b = bs - 192
	m.G0 = b
	an = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = *(*int32)(unsafe.Add(a, uint32(bu+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 180
	if ao == k {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(bv+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(dz)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b + 180
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 152
	i = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	aq = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
	J = b + 160
	m.StepsLeft = d - 1
	bz = Fn5083(m, l1, b+188, by+328, J)
	a = m.M
	d = m.StepsLeft
	if bz == aq {
		H = aq
		goto g
	}
	v = b + 176
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+164)))
	if dA<<32 == -523986010112 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -523986010112
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	K = 0
	bH = m.G0
	c = bH - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	at = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	L = c + 8
	bI = m.G0
	f = bI - 16
	m.G0 = f
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if au == at {
		goto u
	}
	z = au
v:
	switch z - 2 {
	case 0:
		l = K
		goto b
	default:
	case 3:
		goto w
	case 7:
		goto x
	case 11:
		goto y
	case 15:
		goto z
	case 19:
		goto A
	case 23:
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	m.G0 = b + 192
	m.StepsLeft = d
	return bf
s:
	ap = 0
	m.StepsLeft = d - 1
	Fn11038(m, l1, 469, ap, 1)
	a = m.M
	d = m.StepsLeft
	bf = ap
	goto k
g:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	du = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	bf = H
	goto k
t:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ar = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if ar == 0 {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as != 0 {
		m.StepsLeft = d - 1
		bE = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, v, l3, l4, l5)
		a = m.M
		d = m.StepsLeft
		H = bE
		goto g
	}
C:
	m.StepsLeft = d - 1
	bF = Fn7000(m, l1, v, l3, l4, l5)
	a = m.M
	d = m.StepsLeft
	H = bF
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bR
	if N == 0 {
		T = k
		goto l
	}
	p = c + 32
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	q = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[43])))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bT&64 != 0 {
		goto E
	}
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bZ
	aE = 16
	w = c + aE
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if O&aE != 0 {
		goto G
	}
	P = O
H:
	if P&128 != 0 {
		goto I
	}
	Q = P
J:
	if Q&256 != 0 {
		goto K
	}
	A = Q
L:
	if A&4 != 0 {
		goto M
	}
	R = A
N:
	aH = 1
	if R&aH == 0 {
		goto m
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(uint32(R)>>(uint(S)%32))&S) | -515396075520
	co = *(*int32)(unsafe.Add(a, uint32(q)+220))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cp
	m.StepsLeft = d - 1
	cq = Fn6838(m, l1, p, c+44, w, S)
	a = m.M
	d = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cq != 0 {
		goto m
	}
	r = 0
d:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	T = r
l:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	m.G0 = c + 48
	if T != 0 {
		goto O
	}
	be = K
P:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	H = be
	goto g
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+56)))
	av = *(*int32)(unsafe.Add(a, uint32(bL+l<<2)+876))
	if av != 0 {
		goto Q
	}
	m.StepsLeft = d - 1
	aw = Fn5434(m, l1, z)
	a = m.M
	d = m.StepsLeft
	ax = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	if aw == 0 {
		goto R
	}
	az = f + 12
S:
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = 0
	m.StepsLeft = d - 1
	bO = Fn1633(m, l1, z, base.B2i32(bN != aA), az, aA)
	a = m.M
	d = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = bO
	aB = bQ
	aC = bP
T:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	m.G0 = f + 16
	goto D
w:
	l = 1
	goto b
B:
	l = 6
	goto b
A:
	l = 5
	goto b
z:
	l = 4
	goto b
y:
	l = 3
	goto b
x:
	l = 2
	goto b
u:
	z = 2
	goto v
R:
	N = 0
	aB = ay
	aC = ax
	goto T
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1 + 20
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bM
	az = f + 12
	goto S
E:
	bU = *(*int32)(unsafe.Add(a, uint32(q)+1976))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	aD = 16
	m.StepsLeft = d - 1
	bW = Fn6838(m, l1, p, c+aD, l4+aD, 1)
	a = m.M
	d = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bW == 0 {
		T = k
		goto l
	}
	goto F
G:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(uint32(O)>>5)&aF) | -515396075520
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+2072))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b1
	m.StepsLeft = d - 1
	b2 = Fn6838(m, l1, p, c+44, w, aF)
	a = m.M
	d = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	if b2 == 0 {
		r = k
		goto d
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	P = b5
	goto H
I:
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+4)))
	if bg == 0 {
		goto U
	}
	bh = bg | -498216206336
V:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+656))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b7
	m.StepsLeft = d - 1
	b8 = Fn6838(m, l1, p, c+44, w, 1)
	a = m.M
	d = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	if b8 == 0 {
		r = k
		goto d
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	Q = cb
	goto J
U:
	bh = -523986010112
	goto V
K:
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if bi == 0 {
		goto W
	}
	bj = bi | -498216206336
X:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bj
	cc = *(*int32)(unsafe.Add(a, uint32(q)+1636))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cd
	m.StepsLeft = d - 1
	ce = Fn6838(m, l1, p, c+44, w, 1)
	a = m.M
	d = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if ce == 0 {
		r = k
		goto d
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	A = ch
	goto L
W:
	bj = -523986010112
	goto X
M:
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(uint32(A)>>3)&aG) | -515396075520
	ci = *(*int32)(unsafe.Add(a, uint32(q)+484))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cj
	m.StepsLeft = d - 1
	ck = Fn6838(m, l1, p, c+44, w, aG)
	a = m.M
	d = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if ck == 0 {
		r = k
		goto d
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	R = cn
	goto N
m:
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b+144))) = dB | -498216206336
	r = aH
	goto d
O:
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x&1 != 0 {
		goto Y
	}
	aJ = x & 6
	if aJ != 0 {
		goto Z
	}
	aK = x
aa:
	if aJ != 0 {
		goto ab
	}
	bk = -489626271744
ac:
	aL = aK
	bl = bk
	aM = b + 120
ad:
	bm = bl | base.I64_extend_i32_u(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ah = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 52
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25358608
	aN = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+176)))
	ai = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dC | ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cz
	dD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + aO
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+188)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dE | ai
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 104
	y = b + 32
	aP = b + 112
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	dF = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(cA-aO))) = dF
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	aj = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, uint32(cB-8))) = aj
	if aj&-4294967296 != ai {
		goto i
	}
	W = base.I32_wrap_i64(aj)
	cC = *(*int32)(unsafe.Add(a, uint32(W)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+6)))
	if cF&2 == 0 {
		goto i
	}
	bn = *(*int64)(unsafe.Add(a, uint32(J)))
	if bn&-4294967296 != -498216206336 {
		goto e
	}
	X = base.I32_wrap_i64(bn)
	cG = *(*int32)(unsafe.Add(a, uint32(X)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if base.B2i32(aQ != 25515568)&base.B2i32(aQ != 25515592) != 0 {
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(X+16)))
	if bo&96 != 0 {
		goto e
	}
	aR = base.I32_wrap_i64(bo)
	if aR&128|base.B2i32(aR&7 == 6) != 0 {
		goto e
	}
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(X+32))))
	if bp == 0 {
		goto e
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bp))+8)))
	if cI&14 == 0 {
		goto i
	}
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(y)))
	cK = *(*int32)(unsafe.Add(a, uint32(W+56)))
	aS = *(*int32)(unsafe.Add(a, uint32(cK)+840))
	if aS != 0 {
		goto ae
	}
	aT = W
af:
	*(*int64)(unsafe.Add(a, uint32(cJ-8))) = base.I64_extend_i32_u(aT) | -498216206336
i:
	m.StepsLeft = d - 1
	aU = Fn5155(m, l1, y, 0, V)
	a = m.M
	d = m.StepsLeft
	if aU != 0 {
		goto ag
	}
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25358608
	cO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if aU == 0 {
		ag = V
		goto n
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ak = u & -4294967296
	if ak != -541165879296 {
		goto ai
	}
	if base.I32_wrap_i64(u) == 0 {
		goto f
	}
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 32 | 4
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cZ
	B = 0
	s = b + 48
	m.StepsLeft = d - 1
	c0 = Fn6846(m, l1, v, l3, s)
	a = m.M
	d = m.StepsLeft
	if c0 == B {
		o = B
		goto c
	}
	aW = b + 15
	c1 = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if c2&48 == 0 {
		goto aj
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(base.B2i32(c4&2 == 0))
	aY = 1
ak:
	if aY == 0 {
		o = B
		goto c
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	aZ = c5 & 3
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if c6 == 0 {
		goto al
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	a1 = 16
	j = b + a1
	db = m.G0
	t = db - a1
	m.G0 = t
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if dc == a0 {
		goto am
	}
	g = 1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if h&469 == 0 {
		e = g
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	ad = E & 2
	if ad != 0 {
		goto o
	}
	a3 = 3
	if h&a3 == a3 {
		goto an
	}
	a4 = 0
	if base.B2i32(h&4 == a4)|base.B2i32((h^E)&8 == a4) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25437056
	e = g
a:
	m.G0 = t + 16
	if e == 0 {
		o = B
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 != 0 {
		F = a9
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aZ == 1 {
		goto ao
	}
	if ba == 0 {
		goto ap
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	af = di
aq:
	if base.B2i32(af&80 == 0)|base.B2i32(af&34 != 32) != 0 {
		goto j
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if dj&48 != 16 {
		goto j
	}
	F = 25436656
p:
	bc = 443
	dk = m.G0
	n = dk - 32
	m.G0 = n
	m.StepsLeft = d - 1
	G = Fn5995(m, l1, l3, 1)
	a = m.M
	d = m.StepsLeft
	if G != 0 {
		goto ar
	}
as:
	m.G0 = n + 32
	o = 0
c:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	ag = o
n:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	do = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	bd = ag
at:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	be = bd
	goto P
Y:
	U = 0
	m.StepsLeft = d - 1
	aI = Fn1778(m, l1, int32(uint32(x)>>1), U)
	a = m.M
	d = m.StepsLeft
	if aI == U {
		bd = U
		goto at
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = aI
	bl = -489626271744
	aM = cy
	goto ad
Z:
	aK = x ^ 4
	goto aa
ab:
	bk = -485331304448
	goto ac
ae:
	aT = aS
	goto af
ag:
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	dG = *(*int64)(unsafe.Add(a, uint32(cL-16)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = dG
	goto ah
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 446
	ag = 1
	goto n
ai:
	if ak == -515396075520 {
		goto au
	}
	if u&-17179869184 == -532575944704 {
		goto f
	}
	if uint64(u) <= 18446743528248705023 {
		goto av
	}
	if ak == -485331304448 {
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(aP)))
	am = al & -4294967296
	if am != -493921239040 {
		goto aw
	}
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(al))+4))
	aV = base.B2i32(cY != 0)
ay:
	if aV != 0 {
		goto h
	}
	goto f
au:
	if base.I32_wrap_i64(u) == 0 {
		goto f
	}
	goto h
av:
	bq = base.F64_reinterpret_i64(u)
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 0 {
		goto f
	}
	goto h
az:
	Y = base.I32_wrap_i64(al)
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if cQ&48 != 0 {
		aa = Z
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if cS != 25437567 {
		aa = Z
		goto q
	}
	m.StepsLeft = d - 1
	cT = Fn5119(m, Y)
	a = m.M
	d = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aa = cU
q:
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+4)))
	aV = base.B2i32(cX&64 == 0)
	goto ay
aw:
	if am == -489626271744 {
		goto ax
	}
	if am == -498216206336 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = d - 1
	c3 = Fn5034(m, l1, v, aW)
	a = m.M
	d = m.StepsLeft
	aY = c3
	goto ak
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	o = 1
	goto c
al:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if c7 == 0 {
		goto aB
	}
	if aZ != 1 {
		goto j
	}
	c9 = m.G0
	D = c9 - 32
	m.G0 = D
	m.StepsLeft = d - 1
	ac = Fn5995(m, l1, l3, 1)
	a = m.M
	d = m.StepsLeft
	if ac != 0 {
		goto aC
	}
aD:
	m.G0 = D + 32
	o = 0
	goto c
aB:
	c8 = m.G0
	C = c8 - 32
	m.G0 = C
	m.StepsLeft = d - 1
	ab = Fn5995(m, l1, l3, 1)
	a = m.M
	d = m.StepsLeft
	if ab != 0 {
		goto aE
	}
aF:
	m.G0 = C + 32
	o = 0
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	m.StepsLeft = d - 1
	Fn1071(m, l1, 444, C)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, ab)
	a = m.M
	d = m.StepsLeft
	goto aF
aC:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	m.StepsLeft = d - 1
	Fn1071(m, l1, 445, D)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, ac)
	a = m.M
	d = m.StepsLeft
	goto aD
am:
	a2 = 1
	if da != 0 {
		e = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25436912
	e = a2
	goto a
o:
	if h&464 == 0 {
		e = g
		goto a
	}
	a5 = 80
	a6 = 0
	a7 = E & a5
	if base.B2i32(h&a5 != a6) != base.B2i32(a7 != a6) {
		goto aG
	}
	if a7 != 0 {
		goto aH
	}
	if ad != 0 {
		e = g
		goto a
	}
	if h&256 == 0 {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	df = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if de == df {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25437408
	e = g
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25436976
	e = g
	goto a
aG:
	if ad != 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25437152
	e = g
	goto a
aH:
	if E&34 != 0 {
		e = g
		goto a
	}
	a8 = 48
	if h&a8 == a8 {
		goto aI
	}
	if h&64 == 0 {
		e = g
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = dH
	m.StepsLeft = d - 1
	ae = Fn6524(m, l1, l4+16, t, t+15)
	a = m.M
	d = m.StepsLeft
	if ae == 0 {
		e = ae
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	if dd == 0 {
		goto aJ
	}
	e = 1
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25437232
	e = g
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25437312
	e = ae
	goto a
r:
	if h&128 == 0 {
		e = g
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dg == dh {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25437488
	e = g
	goto a
ao:
	if ba == 0 {
		goto aA
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if bb&2 == 0 {
		af = bb
		goto aq
	}
	F = 25436576
	goto p
ar:
	if F != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	m.StepsLeft = d - 1
	Fn1071(m, l1, bc, n)
	a = m.M
	d = m.StepsLeft
aL:
	m.StepsLeft = d - 1
	Fn1062(m, G)
	a = m.M
	d = m.StepsLeft
	goto as
aK:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = G
	m.StepsLeft = d - 1
	Fn1071(m, l1, bc, n+16)
	a = m.M
	d = m.StepsLeft
	goto aL
}
func Fn5256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ce, aC, c, cf, cg, ch, ci, cj, ck, aD, aE, Q, aF, cl, d, cm int32
	var aG, cn, co, aH, aI, aJ, aK, aL, aM, R, cp, cq, cr, cs, aN, v int32
	var aO, ct, cu, w, x, aP, aQ, cv, aR, F, aS, cw, S, aT, cx, aU int32
	var aV, aW, cy, T, aX, cz, aY, aZ, cA, cB, cC, cD, cE, U, cF, cG int32
	var a0, cH, cI, G, g, cJ, V, W, i, H, a1, o, y, cK, a2, a3 int32
	var cL, a4, a5, cM, a6, a7, I, p, J, cN, cO, z, a8, a9, ba, C int32
	var X, bb, bc, bd, be, bf, bg, cP, Y, bh, cQ, cR, K, cS, bi, cT int32
	var bj, cU, cV, cW, Z, cX, q, bk, cY, bl, aa, bm, cZ, bn, ab, bo int32
	var L, f, D, e, bp, A, bq, c0, c1, br, ac, ad, ae, bs, c2, c3 int32
	var c4, c5, c6, bt, af, c7, B, ag, c8, bu, bv, ah, bw, bx, ai, by int32
	var bz, aj, bA, bB, bC, bD, N, r, bE, j, bF, bG, bH, bI, bJ, bK int32
	var ak, O, al, bL, h, bM, c9, bN, P, bO, da, am, bP, db, bQ, bR int32
	var bS, dc, an, bT, dd, bU, bV, de, df, dg, dh, di, ao, bW, dj, ap int32
	var aq, bX, bY, ar, k, bZ, b0, b1, as, at, b2, b3, au, l, b4, b5 int32
	var b6, dk, av, dl, dm, b7, aw, b8, dn, n, do, b9, ca, E, dp, ax int32
	var u, ay, dq, dr, cb, cc, ds, dt, du, dv, dw, dx, az, dy, dz, cd int32
	var dA, aA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aB, s, t int64
	_, _, _, _, _ = cQ, cR, cU, cV, cW
	ce = m.G0
	aC = 32
	c = ce - aC
	m.G0 = c
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+aC)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+40))
	aD = ck & 134217728
	if int32(uint32(aD)>>27) != 0 {
		goto s
	}
	aE = 1012
t:
	Q = ch + aE
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aF != 0 {
		U = aF
		goto j
	}
	cl = m.G0
	d = cl - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cm
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cn = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	co = *(*int32)(unsafe.Add(a, uint32(cn+56)))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	if aD != 0 {
		goto u
	}
	aI = 25454104
v:
	aJ = 4
	m.StepsLeft = b - 1
	aK = Fn5881(m, l0, aI, aG, aH, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	aL = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	if aK == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	m.StepsLeft = b - 1
	R = Fn1633(m, l0, 9, 1, d+16, 0)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto x
	}
y:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+796))
	if cq != 0 {
		goto z
	}
A:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = cs
	v = R
	aO = cr
B:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	ct = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	m.G0 = d + 32
	if v == 0 {
		cd = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = v
	w = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if w == 0 {
		U = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	x = w + 128
	aP = 20
	aQ = c + aP
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if cv != 1 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	F = *(*int32)(unsafe.Add(a, uint32(w)+256))
	aS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aS != 0 {
		goto D
	}
E:
	aW = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if aW != 0 {
		goto F
	}
G:
	cA = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if cA != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(cD) < uint32(cE) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, w, aP)
	a = m.M
	b = m.StepsLeft
d:
	U = v
j:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	a0 = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + a0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + a0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cF
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	G = 0
	m.StepsLeft = b - 1
	g = Fn1633(m, l0, 9, G, c+28, G)
	a = m.M
	b = m.StepsLeft
	if g == G {
		av = G
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	V = g & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	i = int32(uint32(cI) >> 16)
	if uint32(i) < uint32(l2) {
		goto J
	}
	H = i
K:
	if uint32(H) <= 1 {
		goto L
	}
	a1 = H
M:
	o = (a1<<3 + 23) & -8
	if base.B2i32(W == 0)|base.B2i32(1024 < uint32(o)) != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	a3 = a2 + o
	if uint32(cK) < uint32(a3) {
		goto N
	}
	a6 = a3
	a7 = a2
O:
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	f = a7
P:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = base.I64_extend_i32_u(f)
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dA | -498216206336
	D = 3
	aA = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(g+40))) = aA
	if uint64(aA) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aA)&-1048576)))
	if e == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bp != g {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(D) < uint32(A) {
		goto Q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	br = c1 + A
	if uint32(br) < uint32(D) {
		goto f
	}
	ac = 4
	ad = br
R:
	if uint32(D) < uint32(A) {
		goto S
	}
	ae = A
T:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ae
	if uint32(ac) < uint32(ad) {
		goto U
	}
	bs = ac
V:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bs - ae
W:
	*(*int64)(unsafe.Add(a, uint32(g+16))) = base.I64_extend_i32_u(l2<<5) | -541165879296
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = bt & -4
	switch bt & 3 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	B = af + 56
l:
	ag = l2 << 3
	c8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if c8 != 0 {
		goto Z
	}
	if l2 == 0 {
		goto m
	}
	O = f + 16
	al = B
	bL = ag
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(O))) = aB
	if uint64(aB) < 18446743571198377984 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aB)&-1048576)))
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	bM = c + 8
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if c9 != 1 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+256))
	bO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bO != 0 {
		goto ab
	}
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if bS != 0 {
		goto ad
	}
ae:
	de = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if de != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	di = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(dh) < uint32(di) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 19)
	a = m.M
	b = m.StepsLeft
b:
	ao = 8
	bW = bL - ao
	if bW != 0 {
		O = O + ao
		al = al + ao
		bL = bW
		goto aa
	}
n:
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	if dj == 0 {
		goto m
	}
ah:
	if uint32(i) <= uint32(l2) {
		goto c
	}
	ap = (i - l2) & 7
	if ap != 0 {
		goto ai
	}
	ar = l2
aj:
	if 4294967288 < uint32(l2-i) {
		goto c
	}
	k = f + ar<<3
	bZ = i - ar
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = -523986010112
	*(*int64)(unsafe.Add(a, uint32(k+72))) = s
	b0 = k - -64
	*(*int64)(unsafe.Add(a, uint32(b0))) = s
	*(*int64)(unsafe.Add(a, uint32(k+56))) = s
	*(*int64)(unsafe.Add(a, uint32(k+48))) = s
	*(*int64)(unsafe.Add(a, uint32(k+40))) = s
	*(*int64)(unsafe.Add(a, uint32(k+32))) = s
	*(*int64)(unsafe.Add(a, uint32(k+24))) = s
	*(*int64)(unsafe.Add(a, uint32(k+16))) = s
	b1 = bZ - 8
	if b1 != 0 {
		k = b0
		bZ = b1
		goto ak
	}
c:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn5252(m, dk, g, f)
	a = m.M
	b = m.StepsLeft
	av = g
k:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+796))
	if dm != 0 {
		goto al
	}
o:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	cd = av
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return cd
s:
	aE = 1008
	goto t
u:
	aI = 25454128
	goto v
w:
	aN = aM
	v = 0
	aO = aL
	goto B
x:
	*(*int64)(unsafe.Add(a, uint32(R+24))) = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn5496(m, d+4)
	a = m.M
	b = m.StepsLeft
	goto A
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	S = cw
	aT = aS << 2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aR-cx) <= 1048575 {
		goto d
	}
	aU = 4
	aV = aT - aU
	if aV != 0 {
		S = S + aU
		aT = aV
		goto an
	}
	goto E
F:
	cy = *(*int32)(unsafe.Add(a, uint32(F)+80))
	T = cy
	aX = aW << 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(aR-cz) <= 1048575 {
		goto d
	}
	aY = 4
	aZ = aX - aY
	if aZ != 0 {
		T = T + aY
		aX = aZ
		goto ao
	}
	goto G
H:
	m.StepsLeft = b - 1
	cB = Fn1535(m, x, w+156)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto am
	}
	goto I
e:
	I = 0
	p = cJ + 996
	J = base.B2i32(W != I)
	if 1044481 <= uint32(o) {
		goto ap
	}
	if uint32(o) <= 4080 {
		goto aq
	}
	z = (o + 4095) & 2093056
	a8 = 28 - base.I32_clz(z-1)
	m.StepsLeft = b - 1
	a9 = Fn3409(m, p, z, a8, 16, J)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto ar
	}
	C = a9
as:
	X = C & -1048576
	bb = int32(uint32(C)>>15) & 28
	bc = X | bb
	bd = 1
	be = 12
	bf = int32(uint32(C) >> (uint(be) % 32))
	bg = bd << (uint(bf) % 32)
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	*(*int32)(unsafe.Add(a, uint32(bc)+52)) = int32(int64(bg) | int64(cP))
	Y = bf&255 + int32(uint32(z)>>(uint(be)%32)) - bd
	bh = int32(uint32(Y) >> 5)
	if uint32(Y) < 256 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn10874(m, bh, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	H = l2
	goto K
L:
	a1 = 1
	goto M
N:
	m.StepsLeft = b - 1
	cL = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if cL != 99 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	a5 = a4 + o
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(cM) < uint32(a5) {
		goto e
	}
	a6 = a5
	a7 = a4
	goto O
g:
	if L != 0 {
		f = L
		goto P
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g+24))) = 0
	av = I
	goto k
ap:
	m.StepsLeft = b - 1
	cN = Fn3407(m, p, o, J, 0)
	a = m.M
	b = m.StepsLeft
	L = cN
	goto g
aq:
	m.StepsLeft = b - 1
	cO = Fn3408(m, p, o, J, 0)
	a = m.M
	b = m.StepsLeft
	L = cO
	goto g
p:
	L = bo
	goto g
ar:
	m.StepsLeft = b - 1
	ba = Fn3410(m, p, z, a8, J)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		bo = I
		goto p
	}
	C = ba
	goto as
h:
	bo = C
	goto p
at:
	cQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(X+bh<<2)+84)), base.Ui32(int32(1)<<(uint(Y)%32))))
	if W != I {
		goto au
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = 48
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+48))))
	cW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bj)+48)), base.Ui32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(Z)+136))
	if cX != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+48))))
	cY = *(*int32)(unsafe.Add(a, uint32(q)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bl == -1 {
		goto av
	}
	aa = bl
aw:
	if uint32(aa) <= uint32(bk) {
		goto ax
	}
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+72))))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+84))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if bn == -1 {
		goto ay
	}
	ab = bn
az:
	if uint32(bm) < uint32(ab) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3485(m, Z, q, 29, bm, ab)
	a = m.M
	b = m.StepsLeft
i:
	goto h
au:
	cR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(X+bb)+116)), base.Ui32(bg)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	bi = cS + z
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44]))) = bi
	cT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	if uint32(bi) <= uint32(cT<<3) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3683(m, K+4992)
	a = m.M
	b = m.StepsLeft
	goto h
av:
	aa = cY
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3485(m, Z, q, 5, bk, aa)
	a = m.M
	b = m.StepsLeft
	goto h
ay:
	ab = cZ
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto W
f:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if c2 != 1 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if c3 != 0 {
		goto a
	}
	if bp != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(c5) < uint32(c6) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	bq = 4
	if uint32(bq) < uint32(A) {
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ac = bq
	ad = c0 + A
	goto R
S:
	ae = D
	goto T
U:
	bs = ad
	goto V
aB:
	m.StepsLeft = b - 1
	c4 = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		goto aA
	}
	goto aC
Y:
	B = af + 72
	goto l
X:
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+44))
	B = c7
	goto l
m:
	if uint32(i) <= uint32(l2) {
		goto c
	}
	as = (i - l2) & 7
	if as != 0 {
		goto aD
	}
	au = l2
aE:
	if 4294967288 < uint32(l2-i) {
		goto c
	}
	l = f + au<<3
	b4 = i - au
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = -523986010112
	*(*int64)(unsafe.Add(a, uint32(l+72))) = t
	b5 = l - -64
	*(*int64)(unsafe.Add(a, uint32(b5))) = t
	*(*int64)(unsafe.Add(a, uint32(l+56))) = t
	*(*int64)(unsafe.Add(a, uint32(l+48))) = t
	*(*int64)(unsafe.Add(a, uint32(l+40))) = t
	*(*int64)(unsafe.Add(a, uint32(l+32))) = t
	*(*int64)(unsafe.Add(a, uint32(l+24))) = t
	*(*int64)(unsafe.Add(a, uint32(l+16))) = t
	b6 = b4 - 8
	if b6 != 0 {
		l = b5
		b4 = b6
		goto aF
	}
	goto c
Z:
	if l2 == 0 {
		goto ah
	}
	bu = 8
	bv = f + bu
	ah = ag - bu
	bw = 56
	if ah&bw == bw {
		goto aG
	}
	bx = 0 - (int32(uint32(ah)>>3)+1)&7
	ai = B
	by = bv
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 8
	aj = by + bz
	dB = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = dB
	bA = ai + bz
	bB = bx + 1
	if bB != 0 {
		bx = bB
		ai = bA
		by = aj
		goto aH
	}
	bC = bA
	bD = aj
aI:
	if uint32(ah) < 56 {
		goto n
	}
	N = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = N + bD
	bE = 8
	j = bC + N
	dC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(r+bE))) = dC
	bF = 16
	dD = *(*int64)(unsafe.Add(a, uint32(j+bE)))
	*(*int64)(unsafe.Add(a, uint32(r+bF))) = dD
	bG = 24
	dE = *(*int64)(unsafe.Add(a, uint32(j+bF)))
	*(*int64)(unsafe.Add(a, uint32(r+bG))) = dE
	bH = 32
	dF = *(*int64)(unsafe.Add(a, uint32(j+bG)))
	*(*int64)(unsafe.Add(a, uint32(r+bH))) = dF
	bI = 40
	dG = *(*int64)(unsafe.Add(a, uint32(j+bH)))
	*(*int64)(unsafe.Add(a, uint32(r+bI))) = dG
	bJ = 48
	dH = *(*int64)(unsafe.Add(a, uint32(j+bI)))
	*(*int64)(unsafe.Add(a, uint32(r+bJ))) = dH
	bK = 56
	dI = *(*int64)(unsafe.Add(a, uint32(j+bJ)))
	*(*int64)(unsafe.Add(a, uint32(r+bK))) = dI
	ak = -64
	dJ = *(*int64)(unsafe.Add(a, uint32(j+bK)))
	*(*int64)(unsafe.Add(a, uint32(r-ak))) = dJ
	if j-ak != B+ag {
		N = N - ak
		goto aJ
	}
	goto n
aG:
	bC = B
	bD = bv
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	da = *(*int32)(unsafe.Add(a, uint32(P)+8))
	am = da
	bP = bO << 2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(bN-db) <= 1048575 {
		goto b
	}
	bQ = 4
	bR = bP - bQ
	if bR != 0 {
		am = am + bQ
		bP = bR
		goto aL
	}
	goto ac
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+80))
	an = dc
	bT = bS << 2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(bN-dd) <= 1048575 {
		goto b
	}
	bU = 4
	bV = bT - bU
	if bV != 0 {
		an = an + bU
		bT = bV
		goto aM
	}
	goto ae
af:
	m.StepsLeft = b - 1
	df = Fn1535(m, h, h+28)
	a = m.M
	b = m.StepsLeft
	if df == 0 {
		goto aK
	}
	goto ag
ai:
	aq = l2<<3 + f + 16
	bX = ap
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aq))) = -523986010112
	bY = bX - 1
	if bY != 0 {
		aq = aq + 8
		bX = bY
		goto aN
	}
	ar = ap + l2
	goto aj
aD:
	at = l2<<3 + f + 16
	b2 = as
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(at))) = -523986010112
	b3 = b2 - 1
	if b3 != 0 {
		at = at + 8
		b2 = b3
		goto aO
	}
	au = as + l2
	goto aE
al:
	b7 = 16
	aw = c + b7
	b8 = 0
	dn = m.G0
	n = dn - b7
	m.G0 = n
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	b9 = *(*int32)(unsafe.Add(a, uint32(do)+88))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+248))
	*(*int32)(unsafe.Add(a, uint32(b9)+248)) = b8
	if ca == b8 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(aw)))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+1100))
	if 1 < dp {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(E)+160))
	*(*int32)(unsafe.Add(a, uint32(E)+160)) = ax + 1
	u = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+84))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1304)))
	if dq != 0 {
		az = ax
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)+1100))
	if dr == 4 {
		az = ax
		goto r
	}
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(ay)+1304)) = uint8(cb)
	cc = 12
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u + cc
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ca
	ds = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(u)+88))
	m.StepsLeft = b - 1
	Fn5501(m, dt, u, n+cc)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(ay)+1304)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(E)+160))
	az = dx - cb
r:
	*(*int32)(unsafe.Add(a, uint32(E)+160)) = az
q:
	m.G0 = n + 16
	goto o
	goto o
}
func Fn6029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cC, i, aR, d, cD, g, aS, aT, aU, aV, q, cE, c, v, aW int32
	var H, aX, I, aY, aZ, J, cF, cG, a0, K, L, a1, a2, N, a3, cH int32
	var O, n, P, Q, R, a4, a5, S, cI, cJ, a6, cK, a7, cL, cM, e int32
	var r, cN, cO, a8, cP, cQ, cR, cS, cT, cU, cV, a9, cW, ba, bb, bc int32
	var cX, cY, bd, cZ, be, bf, T, U, c0, j, c1, bg, V, bh, bi, bj int32
	var W, c2, c3, bk, c4, c5, bl, c6, c7, c8, c9, bm, X, da, db, dc int32
	var bn, bo, bp, dd, de, s, df, dg, bq, dh, di, h, br, bs, bt, bu int32
	var t, w, bv, bw, Y, bx, Z, by, bz, aa, dj, dk, bA, ab, ac, bB int32
	var bC, ad, bD, dl, ae, o, af, ag, ah, bE, bF, ai, dm, dn, bG, bH int32
	var bI, bJ, aj, do, f, x, y, bK, ak, bL, al, bM, bN, am, dp, dq int32
	var dr, bO, bP, an, ao, ap, bQ, bR, ds, aq, p, ar, as, at, bS, bT int32
	var au, dt, du, bU, dv, bV, bW, bX, dw, dx, bY, dy, dz, bZ, b0, av int32
	var dA, aw, b1, ax, b2, b3, b4, b5, ay, b6, b7, az, b8, aA, aB, b9 int32
	var dB, ca, cb, dC, dD, cc, dE, cd, ce, dF, dG, cf, cg, dH, aC, ch int32
	var ci, cj, dI, ck, cl, aD, dJ, aE, cm, aF, cn, co, cp, cq, aG, cr int32
	var cs, aH, ct, aI, aJ, cu, dK, cv, cw, dL, dM, cx, dN, dO, dP, cy int32
	var dQ, l, dR, k int32
	var cz, dS, dT, dU, aK, aL, dV, dW, z, A, dX, aM, dY, dZ, d0, cA int64
	var d1, d2, d3, aN, aO, d4, d5, B, C, d6, D, cB, d7, d8, d9, aP int64
	var aQ, ea, eb, E, F, ec, u int64
	_ = da
	G = 0
	cC = m.G0
	i = cC - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = l1
	aR = 16
	d = i + aR
	cD = m.G0
	g = cD - aR
	aS = -2
	aT = *(*int32)(unsafe.Add(a, uint32(i+44)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = aU * -480352335
	if uint32(aV) <= 1 {
		goto s
	}
	q = aV & aS
t:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = cE + 1896
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v == 0 {
		goto u
	}
	cz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aW = base.I32_wrap_i64(cz) & 255
	H = int32(uint32(q) >> (uint(aW) % 32))
	aX = 2
	I = v + H<<(uint(aX)%32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	aY = 32 - aW
	aZ = v + int32(1)<<(uint(aY)%32)<<(uint(aX)%32) + H<<3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto v
	}
	if J&-2 != q {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cF != aU {
		goto e
	}
	dT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aM = dT
f:
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dY = *(*int64)(unsafe.Add(a, uint32(cK)+4048))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dY
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 == 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if uint32(cM) < 2 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if e == 0 {
		goto x
	}
	r = e & -1048576
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if cN == 0 {
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e-8)))
	a8 = cO & -4
z:
	cP = *(*int32)(unsafe.Add(a, uint32(a8)))
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cP)+8))))
	if cQ != 0 {
		goto A
	}
	a9 = r - -64
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9+int32(uint32(e)>>6)&16380-256)))))
	ba = int32(uint32(e) >> 3)
	if int32(uint32(cW)>>(uint(ba)%32))&1 != 0 {
		k = e
		goto a
	}
	bb = 1
	bc = ba&131071 + bb
	cX = 0
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9+int32(uint32(bc)>>3)&32764-256)))))
	if int32(uint32(cY)>>(uint(bc)%32))&bb == cX {
		k = e
		goto a
	}
	bd = 7
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	be = *(*int32)(unsafe.Add(a, uint32(cZ<<2)+uint32(_consts[6])))
	if uint32(bd) <= uint32(be) {
		goto B
	}
	bf = be
C:
	T = bf | e
	U = 0
	c0 = m.G0
	j = c0 - 16
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(U)
	c1 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c1+172)))
	if bg != 0 {
		goto D
	}
	bj = U
E:
	W = T & -1048576
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if c2 == 0 {
		goto F
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(T&-8-8)))
	bk = c3 & -4
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if c5 != 1 {
		goto H
	}
	bm = bj
I:
	if bm == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X == 0 {
		goto h
	}
	da = 8
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	dc = db - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X)+8)), uint32(dc))
h:
	m.G0 = j + 16
	k = e
a:
	m.G0 = i + 48
	m.StepsLeft = b
	return k
s:
	q = aS
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto w
v:
	dS = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aM = dS
	goto f
e:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cG)
	a0 = -1
	dU = *(*int64)(unsafe.Add(a, uint32(g)))
	K = J
	L = v
	a1 = I
	a2 = H
	N = 1
	a3 = G
	aK = cz
	aL = dU
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 != 0 {
		O = g
		n = L
		z = aK
		A = aL
		P = 1
		goto i
	}
	if K == 1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = K | 1
	dW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = g + 8
	n = cH
	z = dW
	A = aL
	P = 0
i:
	Q = (a2 + N) & int32(int64(a0<<(uint(aY)%32))^int64(a0))
	R = n + Q<<2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R
	if n != 0 {
		goto L
	}
	a4 = 0
M:
	a5 = n + a4<<2 + Q<<3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		goto N
	}
	a6 = O
O:
	*(*int64)(unsafe.Add(a, uint32(g))) = A
	dX = *(*int64)(unsafe.Add(a, uint32(a6)))
	aM = dX
	goto f
K:
	dV = *(*int64)(unsafe.Add(a, uint32(g)+8))
	O = g
	n = L
	z = aK
	A = dV
	P = 1
	goto i
L:
	a4 = int32(1) << (uint(32-base.I32_wrap_i64(z)&255) % 32)
	goto M
j:
	K = S
	L = n
	a1 = R
	a2 = Q
	N = N + 1
	a3 = P
	aK = z
	aL = A
	goto J
N:
	if S&-2 != q {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a5)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cI != cJ {
		goto j
	}
	a6 = g + 8
	goto O
g:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	de = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	m.StepsLeft = b - 1
	s = Fn3396(m, l0, 38)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		k = G
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(bo)))
	dg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(df))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	bq = i + 44
	dZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d0 = *(*int64)(unsafe.Add(a, uint32(dh)+4048))
	if dZ != d0 {
		goto P
	}
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+44))
	aj = 0
	do = m.G0
	f = do - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(x) < 2 {
		l = aj
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(dv) {
		goto k
	}
	l = aj
b:
	m.G0 = f + 16
	if l == 0 {
		goto S
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = dR
	goto a
x:
	k = 0
	goto a
y:
	a8 = r + 32
	goto z
A:
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(cR)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		k = e
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, cT, e, cV)
	a = m.M
	b = m.StepsLeft
	k = e
	goto a
B:
	bf = bd
	goto C
D:
	V = *(*int32)(unsafe.Add(a, uint32(bg)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	if V != 0 {
		goto T
	}
U:
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(bi)
	bj = bi
	goto E
T:
	bh = 0
	m.StepsLeft = b - 1
	Fn1154(m, V, 8495374, bh, j+8, 31, bh)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	bn = 0
	m.StepsLeft = b - 1
	Fn10874(m, bn, bn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bk = W + 32
	goto G
H:
	bl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)+3444))
	if c6 == 0 {
		goto V
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)+3440))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.StepsLeft = b - 1
	Fn3524(m, c8, T)
	a = m.M
	b = m.StepsLeft
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bm = c9
	goto I
P:
	di = m.G0
	h = di - 16
	br = -2
	bs = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = bt * -480352335
	if uint32(bu) <= 1 {
		goto W
	}
	t = bu & br
X:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w == 0 {
		goto Y
	}
	cA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bw = base.I32_wrap_i64(cA) & 255
	Y = int32(uint32(t) >> (uint(bw) % 32))
	bx = 2
	Z = w + Y<<(uint(bx)%32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	by = 32 - bw
	bz = w + int32(1)<<(uint(by)%32)<<(uint(bx)%32) + Y<<3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bz
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		goto Z
	}
	if aa&-2 != t {
		goto l
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if dj != bt {
		goto l
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	D = d2
m:
	bH = base.I32_wrap_i64(int64(uint64(D) >> 32))
	bI = base.I32_wrap_i64(D)
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	goto Q
W:
	t = br
	goto X
Y:
	bv = 0
	bH = bv
	bI = bv
	goto aa
Z:
	d1 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	D = d1
	goto m
l:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dk)
	bA = -1
	d3 = *(*int64)(unsafe.Add(a, uint32(h)))
	ab = w
	ac = aa
	bB = Y
	bC = Z
	ad = 1
	bD = dg
	aN = cA
	aO = d3
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bD != 0 {
		ae = h
		o = ab
		B = aN
		C = aO
		af = 1
		goto n
	}
	if ac == 1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac | 1
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = h + 8
	o = dl
	B = d5
	C = aO
	af = 0
n:
	ag = (bB + ad) & int32(int64(bA<<(uint(by)%32))^int64(bA))
	ah = o + ag<<2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	if o != 0 {
		goto ad
	}
	bE = 0
ae:
	bF = o + bE<<2 + ag<<3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bF
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 0 {
		goto af
	}
	bG = ae
ag:
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	d6 = *(*int64)(unsafe.Add(a, uint32(bG)))
	D = d6
	goto m
ac:
	d4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ae = h
	o = ab
	B = aN
	C = d4
	af = 1
	goto n
ad:
	bE = int32(1) << (uint(32-base.I32_wrap_i64(B)&255) % 32)
	goto ae
o:
	ab = o
	ac = ai
	bB = ag
	bC = ah
	ad = ad + 1
	bD = af
	aN = B
	aO = C
	goto ab
af:
	if ai&-2 != t {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bF)))
	dn = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dm != dn {
		goto o
	}
	bG = h + 8
	goto ag
c:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	dN = *(*int32)(unsafe.Add(a, uint32(bq)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = dP
	cy = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dQ + cy
	l = cy
	goto b
ah:
	dC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dC == 1 {
		goto ai
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	cf = 32 - dG
	cg = int32(1) << (uint(cf) % 32)
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dH != 0 {
		goto aj
	}
	aC = cd
ak:
	if uint32(ce+dF) < uint32(int32(uint32(aC*3)>>2)) {
		goto c
	}
	ch = 2
	if uint32(ce) < uint32(int32(uint32(aC)>>(uint(ch)%32))) {
		goto al
	}
	ci = cg
am:
	cj = 1
	m.StepsLeft = b - 1
	dI = Fn3840(m, c, ci, cj)
	a = m.M
	b = m.StepsLeft
	switch dI - cj {
	case 0:
		goto an
	case 1:
		l = cd
		goto b
	default:
		goto c
	}
k:
	bY = 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	m.StepsLeft = b - 1
	dz = Fn3840(m, c, bY<<(uint(32-dy)%32), bY)
	a = m.M
	b = m.StepsLeft
	if dz == 2 {
		l = 0
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	b0 = 32 - bZ
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = int32(uint32(dA) >> (uint(bZ) % 32))
	b1 = 2
	ax = av + aw<<(uint(b1)%32)
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(b2) < uint32(b1) {
		goto ao
	}
	b4 = -1
	b5 = aw
	ay = 1
	b6 = ax
	b7 = b2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7 | az
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = int32(int64(b4<<(uint(b0)%32))^int64(b4)) & (b5 + ay)
	aB = b8 + aA<<2
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(az) < uint32(b9) {
		b5 = aA
		ay = ay + az
		b6 = aB
		b7 = b9
		goto ap
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ca = aB
	cb = b8 + int32(1)<<(uint(32-dB)%32)<<2 + aA<<3
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	bV = base.I32_wrap_i64(int64(uint64(u) >> 32))
	bW = base.I32_wrap_i64(u)
	if bW != 0 {
		goto ar
	}
as:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dx) <= 1 {
		goto at
	}
	if bW != 0 {
		goto ah
	}
	goto k
R:
	cB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bK = base.I32_wrap_i64(cB) & 255
	ak = int32(uint32(x) >> (uint(bK) % 32))
	bL = 2
	al = y + ak<<(uint(bL)%32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	bM = 32 - bK
	bN = y + int32(1)<<(uint(bM)%32)<<(uint(bL)%32) + ak<<3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto au
	}
	if am&-2 != x {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bN)))
	dq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dp != dq {
		goto p
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	u = d8
	goto d
au:
	d7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	u = d7
	goto d
p:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dr)
	bO = -1
	d9 = *(*int64)(unsafe.Add(a, uint32(f)))
	bP = ak
	an = y
	ao = 1
	ap = am
	bQ = al
	bR = aj
	aP = cB
	aQ = d9
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR != 0 {
		aq = f
		p = an
		E = aP
		F = aQ
		ar = 1
		goto q
	}
	if ap == 1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ap | 1
	eb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = f + 8
	p = ds
	E = eb
	F = aQ
	ar = 0
q:
	as = (bP + ao) & int32(int64(bO<<(uint(bM)%32))^int64(bO))
	at = p + as<<2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	if p != 0 {
		goto ax
	}
	bS = 0
ay:
	bT = p + bS<<2 + as<<3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bT
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != 0 {
		goto az
	}
	bU = aq
aA:
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	ec = *(*int64)(unsafe.Add(a, uint32(bU)))
	u = ec
	goto d
aw:
	ea = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aq = f
	p = an
	E = aP
	F = ea
	ar = 1
	goto q
ax:
	bS = int32(1) << (uint(32-base.I32_wrap_i64(E)&255) % 32)
	goto ay
r:
	bP = as
	an = p
	ao = ao + 1
	ap = au
	bQ = at
	bR = ar
	aP = E
	aQ = F
	goto av
az:
	if au&-2 != x {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bT)))
	du = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dt != du {
		goto r
	}
	bU = f + 8
	goto aA
ar:
	bX = 1
	dw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(bX) < uint32(dw) {
		l = bX
		goto b
	}
	goto as
at:
	l = 0
	goto b
ao:
	if av != 0 {
		goto aB
	}
	b3 = 0
aC:
	ca = ax
	cb = av + b3<<2 + aw<<3
	goto aq
aB:
	b3 = int32(1) << (uint(b0) % 32)
	goto aC
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dD - cc
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dE | cc
	goto c
aj:
	aC = cg
	goto ak
an:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	cl = 32 - ck
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = int32(uint32(dJ) >> (uint(ck) % 32))
	cm = 2
	aF = aD + aE<<(uint(cm)%32)
	cn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(cn) < uint32(cm) {
		goto aD
	}
	cp = -1
	cq = aE
	aG = 1
	cr = aF
	cs = cn
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs | aH
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = int32(int64(cp<<(uint(cl)%32))^int64(cp)) & (cq + aG)
	aJ = ct + aI<<2
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(aH) < uint32(cu) {
		cq = aI
		aG = aG + aH
		cr = aJ
		cs = cu
		goto aE
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	cv = aJ
	cw = ct + int32(1)<<(uint(32-dK)%32)<<2 + aI<<3
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	goto c
al:
	ci = ch << (uint(cf) % 32)
	goto am
aD:
	if aD != 0 {
		goto aG
	}
	co = 0
aH:
	cv = aF
	cw = aD + co<<2 + aE<<3
	goto aF
aG:
	co = int32(1) << (uint(cl) % 32)
	goto aH
S:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	k = G
	goto a
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var ag, bR, o, bS, aO, g, w, c, l, aP, E, ah, F, ai, p, aj int32
	var O, bT, bU, bV, bW, bX, bY, bZ, b0, P, b1, b2, ak, Q, aQ, aR int32
	var aS, R, al, b3, b4, b5, b6, b7, b8, b9, ca, S, cb, cc, G, aT int32
	var x, r, h, H, aU, y, s, i, aV, aW, aX, am, an, aY, T, ao int32
	var U, cd, aZ, a0, t, a1, ce, ap, V, cf, a2, a3, I, cg, a4, a5 int32
	var ch, a6, aq, ci, n, a7, J, ar, q, as, K, at, L, a8, cj, a9 int32
	var ba, ck, bb, bc, cl, bd, be, cm, bf, W, cn, co, bg, au, X, bh int32
	var bi, bj, bk, Y, av, Z, bl, cp, bm, bn, cq, bo, bp, cr, bq, br int32
	var cs, bs, aa, ct, cu, N, bt, z, u, j, A, bu, B, ab, k, v int32
	var aw, bv, bw, bx, ax, ay, by, ac, az, aA, aB, cv, bz, bA, C, bB int32
	var bC, cw, aC, aD, aE, cx, bD, bE, ad, cy, bF, bG, cz, bH, aF, cA int32
	var aG, aH, ae, bI, cB, aI, bJ, cC, aJ, bK, bL, bM, bN, aK, aL, af int32
	var bO, cD, aM, bP, cE, aN, D, bQ, d, e, f int32
	_, _ = cg, cy
	ag = 0
	bR = m.G0
	o = bR - 16
	m.G0 = o
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO&64 != 0 {
		goto x
	}
	g = bS
y:
	w = l4 + l5
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aO&1024 != 0 {
		goto z
	}
	if l5 == 0 {
		goto j
	}
	if l2 != 0 {
		goto A
	}
	n = 25492352
B:
	if 4 <= uint32(c) {
		goto C
	}
	j = l4
	A = ag
D:
	if uint32(A) < uint32(c) {
		goto E
	}
	if A != c {
		goto k
	}
	aJ = j
l:
	D = aJ - l4
b:
	d = c
	e = D
	f = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = o + 16
	m.StepsLeft = b
	return
x:
	g = l1 + 8
	goto y
j:
	bQ = 0
	d = bQ
	e = bQ
	f = ag
	goto a
d:
	D = aN - l4
	goto b
e:
	d = H
	e = h - l4
	f = 0
	goto a
m:
	if aL == 0 {
		aN = h
		goto d
	}
	af = 0
	bO = 3
	switch l3 {
	case 0:
		goto F
	default:
		d = af
		e = af
		f = bO
		goto a
	case 2:
		goto e
	}
n:
	d = 0
	e = bN
	f = 3
	goto a
k:
	bM = 0
	d = bM
	e = bM
	f = 3
	goto a
o:
	d = 0
	e = bL
	f = 4
	goto a
p:
	d = 0
	e = bK
	f = 5
	goto a
f:
	d = A
	e = j - l4
	f = 0
	goto a
q:
	if aG == 0 {
		aJ = j
		goto l
	}
	ae = 0
	bI = 3
	switch l3 {
	case 0:
		goto G
	default:
		d = ae
		e = ae
		f = bI
		goto a
	case 2:
		goto f
	}
r:
	cy = base.B2i32(k == 2)
	if k == 2 {
		goto H
	}
	bF = 3
I:
	if bF&v != 0 {
		goto J
	}
	bG = 0
K:
	if bG != 0 {
		bK = ac
		goto p
	}
	if k == 2 {
		goto L
	}
	cz = int32(uint32(v) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cz)
	bH = 2
	aF = j + 1
M:
	cA = int32(uint32(v) >> (uint(bH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cA)
	D = aF - l4 + 1
	goto b
g:
	if uint32(ad) < uint32(c) {
		d = ad
		e = ac
		f = bB
		goto a
	}
	goto r
s:
	ad = C
	goto g
N:
	d = z
	e = u - l4
	f = 0
	goto a
O:
	d = x
	e = r - l4
	f = 0
	goto a
z:
	if l5 == 0 {
		goto j
	}
	if l2 != 0 {
		goto P
	}
	l = 25492352
Q:
	if 4 <= uint32(c) {
		goto R
	}
	h = l4
	H = ag
S:
	if uint32(H) < uint32(c) {
		goto T
	}
	if H == c {
		aN = h
		goto d
	}
	goto k
P:
	l = 25492608
	goto Q
R:
	aP = 0
	if uint32(l5) < 3 {
		x = aP
		r = l4
		goto h
	}
	ah = aP
	ai = l4 + 3
	aj = l4
	E = ah
	F = ai
	p = aj
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = E + g
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(l+bT))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(l+bV))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(l+bX))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(l+bZ))))
	P = bU<<12 | bW<<18 | bY<<6 | b0
	if 0 <= P {
		goto V
	}
	ak = E
	Q = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+g))))
	aR = aQ - 9
	if int32(1)<<(uint(aR)%32)&8388635 != 0 {
		goto X
	}
	aS = 0
Y:
	if aS == 0 {
		goto Z
	}
	R = Q
aa:
	al = ak + 1
	if base.B2i32(uint32(R) < 4)&base.B2i32(uint32(al) < uint32(c)) != 0 {
		ak = al
		Q = R
		goto W
	}
	if R == 4 {
		goto ab
	}
ac:
	x = E
	r = p
h:
	if x == c {
		aN = r
		goto d
	}
	if uint32(w) < uint32(r+1) {
		goto O
	}
	h = r
	H = x
	goto S
ad:
	x = G
	r = F
	goto h
t:
	aT = F + 3
	if uint32(w) < uint32(aT) {
		x = G
		r = F
		goto h
	}
	if uint32(G) <= uint32(c-4) {
		ah = G
		ai = aT
		aj = F
		E = ah
		F = ai
		p = aj
		goto U
	}
	goto ad
V:
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(P)
	b1 = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(b1)
	b2 = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(b2)
	G = E + 4
	goto t
X:
	aS = base.B2i32(uint32(aR) <= 23)
	goto Y
Z:
	*(*uint8)(unsafe.Add(a, uint32(o+4+Q))) = uint8(aQ)
	R = Q + 1
	goto aa
ae:
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(S)
	cb = int32(uint32(S) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(cb)
	cc = int32(uint32(S) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cc)
	G = al
	goto t
ab:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(l+b3))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(l+b5))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(l+b7))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(l+b9))))
	S = b4 | (b6<<12 | b8<<18 | ca<<6)
	if 0 <= S {
		goto ae
	}
	goto ac
af:
	ao = y + 1
	if uint32(c) <= uint32(ao) {
		t = ao
		goto u
	}
	U = ao
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(U+g))))
	aZ = cd - 9
	if base.B2i32(23 < uint32(aZ))|base.B2i32(int32(1)<<(uint(aZ)%32)&8388635 == 0) != 0 {
		t = U
		goto u
	}
	a0 = U + 1
	if c != a0 {
		U = a0
		goto ag
	}
	t = c
u:
	a1 = 2
	if i != a1 {
		I = t
		goto c
	}
	if t == c {
		goto ah
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(t+g))))
	if ce != 61 {
		I = t
		goto c
	}
	ap = t + 1
	if uint32(c) <= uint32(ap) {
		I = ap
		goto c
	}
	V = ap
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(V+g))))
	a2 = cf - 9
	if base.B2i32(23 < uint32(a2))|base.B2i32(int32(1)<<(uint(a2)%32)&8388635 == 0) != 0 {
		I = V
		goto c
	}
	a3 = V + 1
	if c != a3 {
		V = a3
		goto ai
	}
aj:
	cg = base.B2i32(i == 2)
	if i == 2 {
		goto ak
	}
	a4 = 3
al:
	if a4&s != 0 {
		goto am
	}
	a5 = 0
an:
	if a5 != 0 {
		bK = T
		goto p
	}
	if i == 2 {
		goto ao
	}
	ch = int32(uint32(s) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ch)
	a6 = 2
	aq = h + 1
ap:
	ci = int32(uint32(s) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ci)
	D = aq - l4 + 1
	goto b
T:
	aU = 0
	y = H
	s = aU
	i = aU
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y+g))))
	switch aV - 9 {
	case 0, 1, 3, 4, 23:
		am = s
		an = i
		goto ar
	default:
	case 52:
		goto as
	}
	aW = 0
	aX = int32(*(*int8)(unsafe.Add(a, uint32(l+aV))))
	if aX < aW {
		goto at
	}
	if base.B2i32(uint32(w) < uint32(h+i))&base.B2i32(2 <= uint32(i)) != 0 {
		goto e
	}
	am = aX&255 | s<<6
	an = i + 1
ar:
	aY = y + 1
	if c != aY {
		y = aY
		s = am
		i = an
		goto aq
	}
	aK = am
	aL = an
	goto m
as:
	if y == c {
		aK = s
		aL = i
		goto m
	}
	T = 0
	if 2 <= uint32(i) {
		goto af
	}
	bN = T
	goto n
at:
	d = y
	e = aW
	f = 1
	goto a
c:
	if uint32(I) < uint32(c) {
		d = I
		e = T
		f = a1
		goto a
	}
	goto aj
ah:
	if l3 == 2 {
		goto e
	}
	bL = T
	goto o
ak:
	a4 = 15
	goto al
am:
	a5 = base.B2i32(l3 == 1)
	goto an
ao:
	a6 = 4
	aq = h
	goto ap
A:
	n = 25492608
	goto B
C:
	a7 = 0
	if uint32(l5) < 3 {
		z = a7
		u = l4
		goto i
	}
	ar = a7
	as = l4
	at = l4 + 3
	J = ar
	q = as
	K = at
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = g + J<<1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(a8) <= 255 {
		goto av
	}
	a9 = -262144
aw:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if uint32(ba) <= 255 {
		goto ax
	}
	bb = -4096
ay:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if uint32(bc) <= 255 {
		goto az
	}
	bd = -64
aA:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if uint32(be) <= 255 {
		goto aB
	}
	bf = -1
aC:
	W = bf | (a9 | bb | bd)
	if 0 <= W {
		goto aD
	}
	bg = J
	au = L
	X = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	bi = bh - 9
	if int32(1)<<(uint(bi)%32)&8388635 != 0 {
		goto aF
	}
	bj = 0
aG:
	if bj == 0 {
		goto aH
	}
	Y = X
aI:
	av = bg + 1
	if uint32(av) < uint32(c) {
		goto aJ
	}
aK:
	if Y == 4 {
		goto aL
	}
aM:
	z = J
	u = q
i:
	if z == c {
		aJ = u
		goto l
	}
	if uint32(w) < uint32(u+1) {
		goto N
	}
	j = u
	A = z
	goto D
aN:
	z = N
	u = K
	goto i
av:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(a8+n))))
	a9 = cj << 18
	goto aw
ax:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ba+n))))
	bb = ck << 12
	goto ay
az:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(bc+n))))
	bd = cl << 6
	goto aA
v:
	bt = K + 3
	if uint32(w) < uint32(bt) {
		z = N
		u = K
		goto i
	}
	if uint32(N) <= uint32(c-4) {
		ar = N
		as = K
		at = bt
		J = ar
		q = as
		K = at
		goto au
	}
	goto aN
aB:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(be+n))))
	bf = cm
	goto aC
aD:
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(W)
	cn = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(cn)
	co = int32(uint32(W) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(co)
	N = J + 4
	goto v
aF:
	bj = base.B2i32(uint32(bi) <= 23)
	goto aG
aH:
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(o+8+X<<(uint(bk)%32)))) = uint16(bh)
	Y = X + bk
	goto aI
aJ:
	if uint32(Y) < 4 {
		bg = av
		au = au + 2
		X = Y
		goto aE
	}
	goto aK
aO:
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(aa)
	ct = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(ct)
	cu = int32(uint32(aa) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cu)
	N = av
	goto v
aL:
	Z = o + 8
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if uint32(bl) <= 255 {
		goto aP
	}
	bm = -262144
aQ:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	if uint32(bn) <= 255 {
		goto aR
	}
	bo = -4096
aS:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if uint32(bp) <= 255 {
		goto aT
	}
	bq = -64
aU:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if uint32(br) <= 255 {
		goto aV
	}
	bs = -1
aW:
	aa = bs | (bo | bm | bq)
	if 0 <= aa {
		goto aO
	}
	goto aM
aP:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(n+bl))))
	bm = cp << 18
	goto aQ
aR:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(n+bn))))
	bo = cq << 12
	goto aS
aT:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(n+bp))))
	bq = cr << 6
	goto aU
aV:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(n+br))))
	bs = cs
	goto aW
aX:
	if C == c {
		goto aY
	}
	bC = C << 1
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(g+bC))))
	if cw != 61 {
		goto s
	}
	aC = C + 1
	if uint32(c) <= uint32(aC) {
		ad = aC
		goto g
	}
	aD = aC
	aE = bC + g + 2
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	bD = cx - 9
	if base.B2i32(23 < uint32(bD))|base.B2i32(int32(1)<<(uint(bD)%32)&8388635 == 0) != 0 {
		ad = aD
		goto g
	}
	bE = aD + 1
	if c != bE {
		aD = bE
		aE = aE + 2
		goto aZ
	}
	goto r
E:
	bu = 0
	B = A
	ab = g + A<<1
	k = bu
	v = bu
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	switch aw - 9 {
	case 0, 1, 3, 4, 23:
		ax = k
		ay = v
		goto a1
	default:
	case 52:
		goto a2
	}
	bv = 1
	if 255 < uint32(aw) {
		goto a3
	}
	bw = 0
	bx = int32(*(*int8)(unsafe.Add(a, uint32(aw+n))))
	if bx < bw {
		d = B
		e = bw
		f = bv
		goto a
	}
	if base.B2i32(uint32(w) < uint32(j+k))&base.B2i32(2 <= uint32(k)) != 0 {
		goto f
	}
	ax = k + 1
	ay = bx&255 | v<<6
a1:
	by = B + 1
	if c != by {
		B = by
		ab = ab + 2
		k = ax
		v = ay
		goto a0
	}
	aG = ax
	aH = ay
	goto q
a2:
	if B == c {
		aG = k
		aH = v
		goto q
	}
	ac = 0
	if uint32(k) < 2 {
		bN = ac
		goto n
	}
	az = B + 1
	if uint32(c) <= uint32(az) {
		C = az
		goto w
	}
	aA = ab + 2
	aB = az
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bz = cv - 9
	if base.B2i32(23 < uint32(bz))|base.B2i32(int32(1)<<(uint(bz)%32)&8388635 == 0) != 0 {
		C = aB
		goto w
	}
	bA = aB + 1
	if c != bA {
		aA = aA + 2
		aB = bA
		goto a4
	}
	C = c
w:
	bB = 2
	if k == bB {
		goto aX
	}
	goto s
a3:
	d = B
	e = 0
	f = bv
	goto a
aY:
	if l3 != 2 {
		bL = ac
		goto o
	}
	goto f
H:
	bF = 15
	goto I
J:
	bG = base.B2i32(l3 == 1)
	goto K
L:
	bH = 4
	aF = j
	goto M
G:
	switch aG - 1 {
	case 0:
		d = ae
		e = ae
		f = bI
		goto a
	case 1:
		aI = j
		bJ = 4
		goto a5
	default:
	}
	cB = int32(uint32(aH) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cB)
	aI = j + 1
	bJ = 2
a5:
	cC = int32(uint32(aH) >> (uint(bJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(cC)
	D = aI + 1 - l4
	goto b
F:
	switch aL - 1 {
	case 0:
		d = af
		e = af
		f = bO
		goto a
	case 1:
		aM = h
		bP = 4
		goto a6
	default:
	}
	cD = int32(uint32(aK) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cD)
	aM = h + 1
	bP = 2
a6:
	cE = int32(uint32(aK) >> (uint(bP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cE)
	D = aM + 1 - l4
	goto b
}
func Fn6532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, aq, c8, c9, da, t, a8, db, a9, dc, dd, de, df, dg, dh int32
	var p, ar, di, ba, dj, bb, bc, dk, dl, bd, be, dm, dn, F, u, do int32
	var dp, dq, bf, as, dr, bg, ad, ds, at, dt, bh, bi, du, dv, dw, dx int32
	var bj, bk, dy, bl, ae, bm, N, dz, v, au, bn, bo, dA, s, bp, C int32
	var D, bq, br, bs, dB, dC, bt, av, dD, dE, dF, bu, bv, bw, bx, dG int32
	var by, dH, dI, dJ, af, dK, dL, dM, bz, bA, S, aw, dN, dO, dP, w int32
	var bB, dQ, bC, dR, dS, dT, dU, dV, dW, q, ax, dX, bD, dY, bE, bF int32
	var dZ, d0, bG, bH, d1, d2, G, x, d3, d4, d5, d6, ay, d, d7, bI int32
	var d8, O, d9, ea, eb, az, ec, ed, aA, aB, ee, j, ef, bJ, eg, eh int32
	var ei, ej, ek, el, bK, em, en, bL, eo, ep, eq, er, bM, bN, bO, H int32
	var T, es, et, bP, eu, ev, ew, bQ, ex, ey, ez, eA, eB, eC, eD, eE int32
	var aC, eF, eG, eH, eI, eJ, eK, eL, eM, aD, eN, k, eO, bR, eP, eQ int32
	var eR, eS, eT, eU, bS, eV, eW, bT, eX, eY, eZ, e0, bU, bV, bW, I int32
	var U, e1, e2, bX, e3, e4, e5, bY, e6, e7, e8, e9, fa, fb, fc, fd int32
	var aE, fe, ff, fg, fh, fi, fj, fk, fl, aF, fm, l, fn, bZ, fo, fp int32
	var fq, fr, fs, ft, b0, fu, fv, b1, fw, fx, fy, fz, b2, b3, b4, J int32
	var V, fA, fB, b5, fC, fD, fE, b6, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var aG, fN, fO, fP, fQ, fR, fS, b7, b8, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, b9, aH, f2, n, f3, ca, f4, f5, f6, f7, f8, f9, cb, ga int32
	var gb, cc, gc, gd, ge, gf, cd, ce, cf, K, W, gg, gh, cg, gi, gj int32
	var gk, ch, gl, gm, gn, gp, gq, gr, gs, gt, aI, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, aJ, gD, o, gE, ci, gF, gG, gH, gI, gJ, gK, cj int32
	var gL, gM, ck, gN, gO, gP, gQ, cl, cm, cn, L, X, gR, gS, co, gT int32
	var gU, gV, cp, gW, gX, gY, gZ, g0, g1, g2, g3, aK, g4, g5, g6, g7 int32
	var ag, ah, e, cq, g8, g9, ha, aL, cr, cs, hb, hc, hd, he, hf, hg int32
	var ct, hh, hi, y, cu, hj, hk, hl, hm, hn, aM, cv, ho, hp, hq, aN int32
	var hr, hs, ht, ai, cw, f, cx, Y, hu, hv, cy, aO, cz, aP, cA, cB int32
	var hw, hx, hy, hz, hA, hB, cC, hC, hD, z, cD, hE, hF, hG, hH, hI int32
	var aQ, cE, hJ, hK, hL, aR, hM, hN, P, aS, g, cF, Z, hO, hP, cG int32
	var aT, cH, aU, cI, cJ, hQ, hR, hS, hT, hU, hV, cK, hW, hX, A, cL int32
	var hY, hZ, h0, h1, h2, aV, cM, h3, h4, h5, aW, h6, h7, aa, h8, h int32
	var cN, ab, h9, ia, cO, aX, cP, aY, cQ, cR, ib, ic, id, ie, ig, ih int32
	var cS, ii, ij, B, cT, ik, il, im, in, io, aZ, cU, ip, iq, ir, a0 int32
	var is, it, ac, cV, iu, iv, iw, cW, ix, aj, iy, cX, iz, iA, iB, cY int32
	var iC, iD, cZ, Q, a1, c0, ak, al, iE, iF, c1, iG, a2, iH, iI, iJ int32
	var iK, am, an, iL, iM, i, a3, iN, iO, iP, c2, iQ, iR, c3, R, a4 int32
	var c4, ao, ap, iS, iT, c5, iU, a5, iV, iW, iX, iY, iZ, E, a6, i0 int32
	var c6, c7, a7 int64
	_, _, _, _, _, _, _, _ = hi, hr, hD, hM, hX, h6, ij, is
	r = m.G0
	c = r + -64
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aq == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da == 25488168 {
		goto w
	}
	t = aq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if db&48 != 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if dc != 25437567 {
		goto S
	}
	dd = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+672))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	if de == dg {
		goto T
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+9)))
	if dh != 0 {
		F = 0
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if p == 0 {
		F = p
		goto d
	}
	ar = p & -1048576
	di = *(*int32)(unsafe.Add(a, uint32(ar)))
	if di != 0 {
		F = p
		goto d
	}
	ba = ar - -64
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba+int32(uint32(p)>>6)&16380-256)))))
	bb = int32(uint32(p) >> 3)
	if int32(uint32(dj)>>(uint(bb)%32))&1 != 0 {
		F = p
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if dk != 0 {
		goto U
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if dl == 1 {
		F = p
		goto d
	}
	bd = 1
	be = bb&131071 + bd
	dm = 0
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba+int32(uint32(be)>>3)&32764-256)))))
	if int32(uint32(dn)>>(uint(be)%32))&bd == dm {
		F = p
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, p)
	a = m.M
	b = m.StepsLeft
	F = p
d:
	u = F
h:
	if u != 0 {
		goto V
	}
W:
	if u == 0 {
		goto x
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if dq != 25488168 {
		goto x
	}
w:
	bf = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bf
	as = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = r + -36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dr
	if bf != 0 {
		goto X
	}
	ad = l1 + 12
	if 97 <= uint32(ad) {
		goto Y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	at = ds + 72
	dt = *(*int32)(unsafe.Add(a, uint32(at)))
	bh = *(*int32)(unsafe.Add(a, uint32(dt+56)))
	bi = ad << 3
	du = *(*int32)(unsafe.Add(a, uint32(bh+bi)))
	if du != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	dv = Fn6632(m, l0, at, ad, 1)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+56)))
	bj = dx
ab:
	bk = *(*int32)(unsafe.Add(a, uint32(bj+bi)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	if bk == 0 {
		goto ac
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	bl = dy
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + -48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	bm = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	N = l1 * 24
	dz = m.G0
	v = dz - 16
	m.G0 = v
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bn == bm {
		goto ae
	}
	s = bn
af:
	switch s {
	case 0, 9, 10, 11:
		goto ag
	case 1:
		goto ah
	case 2, 3, 4:
		C = 0
		D = s
		goto a
	case 5, 6, 7:
		goto ai
	default:
	case 13, 14, 15:
		goto aj
	case 17, 18, 19:
		goto ak
	case 21, 22, 23:
		goto al
	case 25, 26, 27:
		bp = s
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iZ = m.G0
	E = iZ - 1056
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 8579281
	a6 = E + 32
	m.StepsLeft = b - 1
	Fn3720(m, a6, 8452071, E+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	i0 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, i0, 8631474, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = a6
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iO
	if i != 0 {
		goto am
	}
an:
	m.G0 = c - -64
	m.StepsLeft = b
	return a3
j:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iM
	i = am
	a3 = an
	goto q
r:
	if l7 != 0 {
		goto ao
	}
ap:
	am = 0
	an = 0
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	iz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	goto r
A:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622166
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ix = m.G0
	aj = ix - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(aj))) = ad
	m.StepsLeft = b - 1
	iy = Fn10873(m, 8584077, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = iy
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622166
	base.Wasm_trap_unreachable()
	for {
	}
R:
	u = t
	goto h
S:
	u = t
	goto h
T:
	u = t
	goto h
U:
	m.StepsLeft = b - 1
	Fn3537(m, p)
	a = m.M
	b = m.StepsLeft
	u = p
	goto h
V:
	if t != u {
		t = u
		goto Q
	}
	goto W
X:
	bl = bg
	goto ad
Z:
	bj = bh
	goto ab
aa:
	i = l7
	a3 = 0
	goto q
ac:
	i = l7
	a3 = 0
	goto q
aq:
	if S == 0 {
		am = l7
		an = ae
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aw == 0 {
		ay = S
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aw)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dP == 25488168 {
		ay = S
		goto B
	}
	w = aw
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if dQ&48 != 0 {
		goto as
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dR != 25437567 {
		goto at
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w&-1048576)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+672))
	dU = *(*int32)(unsafe.Add(a, uint32(bB)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if dT == dV {
		goto au
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+9)))
	if dW != 0 {
		G = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if q == 0 {
		G = q
		goto e
	}
	ax = q & -1048576
	dX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dX != 0 {
		G = q
		goto e
	}
	bD = ax - -64
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD+int32(uint32(q)>>6)&16380-256)))))
	bE = int32(uint32(q) >> 3)
	if int32(uint32(dY)>>(uint(bE)%32))&1 != 0 {
		G = q
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)+8))))
	if dZ != 0 {
		goto av
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if d0 == 1 {
		G = q
		goto e
	}
	bG = 1
	bH = bE&131071 + bG
	d1 = 0
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD+int32(uint32(bH)>>3)&32764-256)))))
	if int32(uint32(d2)>>(uint(bH)%32))&bG == d1 {
		G = q
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, q)
	a = m.M
	b = m.StepsLeft
	G = q
e:
	x = G
k:
	if x != 0 {
		goto aw
	}
ax:
	if x == 0 {
		goto A
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(x)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 != 25488168 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = d6
B:
	d = r + -40
	*(*int64)(unsafe.Add(a, uint32(ay+24))) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	if d8&15 == 0 {
		goto ay
	}
az:
	fX = *(*int32)(unsafe.Add(a, uint32(l8)))
	if fX != 0 {
		goto aA
	}
aB:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+8)))
	if gy != 0 {
		goto aC
	}
aD:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah != 0 {
		goto aE
	}
	c6 = -532575944704
aF:
	*(*int64)(unsafe.Add(a, uint32(ag+16))) = c6
	if ah == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if e == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if cq != ag {
		goto aG
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	switch g8 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
aG:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if hb != 1 {
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)))
	if hc != 0 {
		goto b
	}
	if cq != 0 {
		goto aJ
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = ag
	he = *(*int32)(unsafe.Add(a, uint32(e)+172))
	hf = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(he) < uint32(hf) {
		goto b
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if hg == 0 {
		goto aL
	}
aM:
	y = *(*int32)(unsafe.Add(a, uint32(e)+256))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+144))
	hj = *(*int32)(unsafe.Add(a, uint32(cu)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+968))
	if hk == 3 {
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if hl != 99 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y)+208)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aM = hn - 1
	cv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(cv) <= uint32(aM) {
		goto aN
	}
	ho = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(ho+aM<<2)))
	*(*int32)(unsafe.Add(a, uint32(y)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(y))) = hp - -1048576
	hq = *(*int32)(unsafe.Add(a, uint32(cu)))
	aN = *(*int32)(unsafe.Add(a, uint32(hq)+68))
	hr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aN)+1260)), base.Ui32(int32(1))))
	hs = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aN)+1276)), uint32(hs))
	m.StepsLeft = b - 1
	Fn7353(m, aN)
	a = m.M
	b = m.StepsLeft
b:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ht+24))) = base.I64_extend_i32_u(l7)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(ai+32))) = base.I64_extend_i32_u(cw) | -489626271744
	f = *(*int32)(unsafe.Add(a, uint32(cw&-1048576)))
	if f == 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if cx != ai {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if 3 <= uint32(Y) {
		goto aO
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)+196))
	cy = hv + Y
	if uint32(cy) < 2 {
		goto s
	}
	aO = cy
aP:
	cz = 2
	if uint32(cz) <= uint32(Y) {
		goto aQ
	}
	aP = Y
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aP
	cA = 3
	if uint32(aO) <= uint32(cA) {
		goto aS
	}
	cB = aO
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = cB - aP
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c7 = -541165879296
	*(*int64)(unsafe.Add(a, uint32(P+48))) = base.I64_extend_i32_u(l6) | c7
	*(*int64)(unsafe.Add(a, uint32(P+40))) = base.I64_extend_i32_u(l5) | c7
	aS = *(*int32)(unsafe.Add(a, uint32(l8)))
	if aS == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(P+56))) = base.I64_extend_i32_u(aS) | -489626271744
	g = *(*int32)(unsafe.Add(a, uint32(aS&-1048576)))
	if g == 0 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if cF != P {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if 6 <= uint32(Z) {
		goto aU
	}
	hP = *(*int32)(unsafe.Add(a, uint32(g)+196))
	cG = hP + Z
	if uint32(cG) < 5 {
		goto t
	}
	aT = cG
aV:
	cH = 5
	if uint32(cH) <= uint32(Z) {
		goto aW
	}
	aU = Z
aX:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aU
	cI = 6
	if uint32(aT) <= uint32(cI) {
		goto aY
	}
	cJ = aT
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = cJ - aU
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+8)))
	if h8 != 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(aa - -64))) = -506806140915
c:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ac+72))) = base.I64_extend_i32_u(l4) | -541165879296
	cV = 0
	iu = *(*int32)(unsafe.Add(a, uint32(ac)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	cW = iw - 25511696
	if base.B2i32(cW != 312)&base.B2i32(cW != 24) != 0 {
		am = cV
		an = ac
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(ac+80))) = -515396075520
	am = cV
	an = ac
	goto j
a:
	bq = 0
	br = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	if br == bq {
		av = bq
		goto C
	}
	bs = 0
	dB = *(*int32)(unsafe.Add(a, uint32(br)+24))
	if dB == bs {
		av = bs
		goto C
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[47]))))
	if dC&128 != 0 {
		goto a1
	}
	bt = 1
a2:
	av = bt
C:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dE = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bu = Fn5881(m, l0, N+25511696, dD, dE, C, dF)
	a = m.M
	b = m.StepsLeft
	bv = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bu
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bw
	if bu != 0 {
		goto a3
	}
	bz = bw
	bA = bv
	S = ae
a4:
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz
	m.G0 = v + 16
	goto aq
ai:
	C = 2
	D = s
	goto a
y:
	C = 16
	D = bp
	goto a
ae:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[48]))))
	if 16 < uint32(bo) {
		bp = 25
		goto y
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[49]))))
	s = dA
	goto af
al:
	C = 12
	D = s
	goto a
ak:
	C = 8
	D = s
	goto a
ah:
	C = 7
	D = s
	goto a
aj:
	C = 6
	D = s
	goto a
ag:
	C = 4
	D = s
	goto a
a1:
	bt = 2
	goto a2
a3:
	bx = 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if dG != 0 {
		af = bx
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[46])))
	if by == 0 {
		goto D
	}
	dH = *(*int32)(unsafe.Add(a, uint32(by)+24))
	if dH == 0 {
		goto D
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[47]))))
	if dI&16 == 0 {
		af = bx
		goto u
	}
D:
	if au == 0 {
		goto a5
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	af = dJ & 1
u:
	m.StepsLeft = b - 1
	dK = Fn1633(m, l0, (D+av)&255, af, v+12, au)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bz = dM
	bA = dL
	S = dK
	goto a4
a5:
	af = 0
	goto u
as:
	x = w
	goto k
at:
	x = w
	goto k
au:
	x = w
	goto k
av:
	m.StepsLeft = b - 1
	Fn3537(m, q)
	a = m.M
	b = m.StepsLeft
	x = q
	goto k
aw:
	if x != w {
		w = x
		goto ar
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bI
	O = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[43])))
	az = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ed
	aA = r + -56
	aB = 0
	ee = m.G0
	j = ee - 32
	m.G0 = j
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = eg
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l0 + 44
	eh = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = el & 15
	bK = j + 24
	m.StepsLeft = b - 1
	em = Fn5464(m, l0, bK, j+12, aA, 5, 2, j+28)
	a = m.M
	b = m.StepsLeft
	if em == aB {
		aC = aB
		goto E
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bL)))
	ep = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	er = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bM = 0
	m.StepsLeft = b - 1
	bN = Fn5880(m, l0, eo, int32(uint32(ep)>>6)&31, bK, eq, er, bM)
	a = m.M
	b = m.StepsLeft
	if bN == bM {
		aC = aB
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(bO)))
	if H == 0 {
		goto l
	}
	T = H & -1048576
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if es == 0 {
		goto a6
	}
	et = *(*int32)(unsafe.Add(a, uint32(H-8)))
	bP = et & -4
a7:
	eu = *(*int32)(unsafe.Add(a, uint32(bP)))
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eu)+8))))
	if ev == 0 {
		goto l
	}
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(H)>>6)&16380-192)))))
	if int32(uint32(ew)>>(uint(int32(uint32(H)>>3))%32))&1 != 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+32))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+16)))
	if ex == 1 {
		goto a8
	}
a9:
	eC = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, eC, H, eE)
	a = m.M
	b = m.StepsLeft
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bO))), uint32(bN))
	aC = 1
E:
	eF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	m.G0 = j + 32
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	if aC == 0 {
		goto F
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+1016))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eM
	aD = 0
	eN = m.G0
	k = eN - 32
	m.G0 = k
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = eP
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l0 + 44
	eQ = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = eU & 15
	bS = k + 24
	m.StepsLeft = b - 1
	eV = Fn5464(m, l0, bS, k+12, aA, 5, 3, k+28)
	a = m.M
	b = m.StepsLeft
	if eV == aD {
		aE = aD
		goto G
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bT)))
	eY = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bU = 0
	m.StepsLeft = b - 1
	bV = Fn5880(m, l0, eX, int32(uint32(eY)>>6)&31, bS, eZ, e0, bU)
	a = m.M
	b = m.StepsLeft
	if bV == bU {
		aE = aD
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(bW)))
	if I == 0 {
		goto m
	}
	U = I & -1048576
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if e1 == 0 {
		goto ba
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(I-8)))
	bX = e2 & -4
bb:
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	e4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e3)+8))))
	if e4 == 0 {
		goto m
	}
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(e5)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)+32))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+16)))
	if e6 == 1 {
		goto bc
	}
bd:
	fb = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, fb, I, fd)
	a = m.M
	b = m.StepsLeft
m:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bW))), uint32(bV))
	aE = 1
G:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	m.G0 = k + 32
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	if aE == 0 {
		goto F
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fl
	aF = 0
	fm = m.G0
	l = fm - 32
	m.G0 = l
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = fo
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = l0 + 44
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ft & 15
	b0 = l + 24
	m.StepsLeft = b - 1
	fu = Fn5464(m, l0, b0, l+12, aA, 5, 4, l+28)
	a = m.M
	b = m.StepsLeft
	if fu == aF {
		aG = aF
		goto H
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	b1 = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(b1)))
	fx = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b2 = 0
	m.StepsLeft = b - 1
	b3 = Fn5880(m, l0, fw, int32(uint32(fx)>>6)&31, b0, fy, fz, b2)
	a = m.M
	b = m.StepsLeft
	if b3 == b2 {
		aG = aF
		goto H
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(b4)))
	if J == 0 {
		goto n
	}
	V = J & -1048576
	fA = *(*int32)(unsafe.Add(a, uint32(V)))
	if fA == 0 {
		goto be
	}
	fB = *(*int32)(unsafe.Add(a, uint32(J-8)))
	b5 = fB & -4
bf:
	fC = *(*int32)(unsafe.Add(a, uint32(b5)))
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fC)+8))))
	if fD == 0 {
		goto n
	}
	fE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(fE)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+32))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+16)))
	if fF == 1 {
		goto bg
	}
bh:
	fK = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, fK, J, fM)
	a = m.M
	b = m.StepsLeft
n:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b4))), uint32(b3))
	aG = 1
H:
	fN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO
	m.G0 = l + 32
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fQ
	if aG != 0 {
		goto bi
	}
F:
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	cX = fR
	goto z
a6:
	bP = T + 32
	goto a7
a8:
	ey = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+68))
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA+172)))
	if ez != eB {
		goto l
	}
	goto a9
bi:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = r + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b8
	if b7 == 0 {
		cX = b8
		goto z
	}
	m.StepsLeft = b - 1
	Fn5903(m, l0, r+-16)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	goto az
ba:
	bX = U + 32
	goto bb
bc:
	e7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+68))
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9+172)))
	if e8 != fa {
		goto m
	}
	goto bd
be:
	b5 = V + 32
	goto bf
bg:
	fG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+68))
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+172)))
	if fH != fJ {
		goto n
	}
	goto bh
aA:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 48
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+1088))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f1
	b9 = 5
	aH = 0
	f2 = m.G0
	n = f2 - 32
	m.G0 = n
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = f4
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l0 + 44
	f5 = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(d)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f9 & 15
	cb = n + 24
	m.StepsLeft = b - 1
	ga = Fn5464(m, l0, cb, n+12, r+-56, b9, b9, n+28)
	a = m.M
	b = m.StepsLeft
	if ga == aH {
		aI = aH
		goto I
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cc)))
	gd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cd = 0
	m.StepsLeft = b - 1
	ce = Fn5880(m, l0, gc, int32(uint32(gd)>>6)&31, cb, ge, gf, cd)
	a = m.M
	b = m.StepsLeft
	if ce == cd {
		aI = aH
		goto I
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(cf)))
	if K == 0 {
		goto o
	}
	W = K & -1048576
	gg = *(*int32)(unsafe.Add(a, uint32(W)))
	if gg == 0 {
		goto bj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(K-8)))
	cg = gh & -4
bk:
	gi = *(*int32)(unsafe.Add(a, uint32(cg)))
	gj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gi)+8))))
	if gj == 0 {
		goto o
	}
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(gk)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)+32))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	if gl == 1 {
		goto bl
	}
bm:
	gr = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, gr, K, gt)
	a = m.M
	b = m.StepsLeft
o:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cf))), uint32(ce))
	aI = 1
I:
	gu = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gv
	m.G0 = n + 32
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gx
	if aI == 0 {
		goto r
	}
	goto aB
bj:
	cg = W + 32
	goto bk
bl:
	gm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+68))
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp+172)))
	if gn != gq {
		goto o
	}
	goto bm
aC:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 48
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gC
	aJ = 0
	gD = m.G0
	o = gD - 32
	m.G0 = o
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = gF
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l0 + 44
	gG = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = gK & 15
	cj = o + 24
	m.StepsLeft = b - 1
	gL = Fn5464(m, l0, cj, o+12, r+-56, 5, 6, o+28)
	a = m.M
	b = m.StepsLeft
	if gL == aJ {
		aK = aJ
		goto J
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(ck)))
	gO = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cl = 0
	m.StepsLeft = b - 1
	cm = Fn5880(m, l0, gN, int32(uint32(gO)>>6)&31, cj, gP, gQ, cl)
	a = m.M
	b = m.StepsLeft
	if cm == cl {
		aK = aJ
		goto J
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(cn)))
	if L == 0 {
		goto p
	}
	X = L & -1048576
	gR = *(*int32)(unsafe.Add(a, uint32(X)))
	if gR == 0 {
		goto bn
	}
	gS = *(*int32)(unsafe.Add(a, uint32(L-8)))
	co = gS & -4
bo:
	gT = *(*int32)(unsafe.Add(a, uint32(co)))
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gT)+8))))
	if gU == 0 {
		goto p
	}
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(gV)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(X)+32))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+16)))
	if gW == 1 {
		goto bp
	}
bq:
	g1 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, g1, L, g3)
	a = m.M
	b = m.StepsLeft
p:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cn))), uint32(cm))
	aK = 1
J:
	g4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g5
	m.G0 = o + 32
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7
	if aK == 0 {
		goto r
	}
	goto aD
bn:
	co = X + 32
	goto bo
bp:
	gX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+68))
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+172)))
	if gY != g0 {
		goto p
	}
	goto bq
aE:
	c6 = base.I64_extend_i32_u(ah) | -498216206336
	goto aF
K:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	cr = 1
	if uint32(aL) <= uint32(cr) {
		goto br
	}
	cs = aL
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = cs
	goto b
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aL = ha
	goto K
aI:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aL = g9 + 1
	goto K
br:
	cs = cr
	goto bs
aJ:
	m.StepsLeft = b - 1
	hd = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if hd == 0 {
		goto i
	}
	goto aK
aL:
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(ct)
	hh = *(*int32)(unsafe.Add(a, uint32(e)+252))
	hi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hh)+2284)), base.Ui32(ct)))
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn10874(m, aM, cv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if hw != 1 {
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ai&-1048576)))
	if hx != 0 {
		goto g
	}
	if cx != 0 {
		goto bt
	}
bu:
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = ai
	hz = *(*int32)(unsafe.Add(a, uint32(f)+172))
	hA = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(hz) < uint32(hA) {
		goto g
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if hB == 0 {
		goto bv
	}
bw:
	z = *(*int32)(unsafe.Add(a, uint32(f)+256))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+144))
	hE = *(*int32)(unsafe.Add(a, uint32(cD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+968))
	if hF == 3 {
		goto L
	}
	hG = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if hG != 99 {
		goto L
	}
	hH = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z)+208)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aQ = hI - 1
	cE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(cE) <= uint32(aQ) {
		goto bx
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+aQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(z)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(z))) = hK - -1048576
	hL = *(*int32)(unsafe.Add(a, uint32(cD)))
	aR = *(*int32)(unsafe.Add(a, uint32(hL)+68))
	hM = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aR)+1260)), base.Ui32(int32(1))))
	hN = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aR)+1276)), uint32(hN))
	m.StepsLeft = b - 1
	Fn7353(m, aR)
	a = m.M
	b = m.StepsLeft
L:
	goto g
aO:
	if Y != 3 {
		goto s
	}
	hu = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aO = hu + 3
	goto aP
aQ:
	aP = cz
	goto aR
aS:
	cB = cA
	goto aT
bt:
	m.StepsLeft = b - 1
	hy = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if hy == 0 {
		goto i
	}
	goto bu
bv:
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(cC)
	hC = *(*int32)(unsafe.Add(a, uint32(f)+252))
	hD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hC)+2284)), base.Ui32(cC)))
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, cE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if hQ != 1 {
		goto f
	}
	hR = *(*int32)(unsafe.Add(a, uint32(P&-1048576)))
	if hR != 0 {
		goto f
	}
	if cF != 0 {
		goto by
	}
bz:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967301
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = P
	hT = *(*int32)(unsafe.Add(a, uint32(g)+172))
	hU = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(hT) < uint32(hU) {
		goto f
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if hV == 0 {
		goto bA
	}
bB:
	A = *(*int32)(unsafe.Add(a, uint32(g)+256))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+144))
	hY = *(*int32)(unsafe.Add(a, uint32(cL)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+968))
	if hZ == 3 {
		goto M
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(A)+204))
	if h0 != 99 {
		goto M
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A)+208)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aV = h2 - 1
	cM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(cM) <= uint32(aV) {
		goto bC
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+aV<<2)))
	*(*int32)(unsafe.Add(a, uint32(A)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(A))) = h4 - -1048576
	h5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	aW = *(*int32)(unsafe.Add(a, uint32(h5)+68))
	h6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aW)+1260)), base.Ui32(int32(1))))
	h7 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aW)+1276)), uint32(h7))
	m.StepsLeft = b - 1
	Fn7353(m, aW)
	a = m.M
	b = m.StepsLeft
M:
	goto f
aU:
	if Z != 6 {
		goto t
	}
	hO = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aT = hO + 6
	goto aV
aW:
	aU = cH
	goto aX
aY:
	cJ = cI
	goto aZ
by:
	m.StepsLeft = b - 1
	hS = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if hS == 0 {
		goto i
	}
	goto bz
bA:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(cK)
	hW = *(*int32)(unsafe.Add(a, uint32(g)+252))
	hX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hW)+2284)), base.Ui32(cK)))
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn10874(m, aV, cM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	a7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(aa - -64))) = a7
	if uint64(a7) < 18446743571198377984 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a7)&-1048576)))
	if h == 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if cN != aa {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 7 <= uint32(ab) {
		goto bD
	}
	ia = *(*int32)(unsafe.Add(a, uint32(h)+196))
	cO = ia + ab
	if uint32(cO) < 6 {
		goto v
	}
	aX = cO
bE:
	cP = 6
	if uint32(cP) <= uint32(ab) {
		goto bF
	}
	aY = ab
bG:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aY
	cQ = 7
	if uint32(aX) <= uint32(cQ) {
		goto bH
	}
	cR = aX
bI:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = cR - aY
	goto c
v:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if ib != 1 {
		goto c
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if ic != 0 {
		goto c
	}
	if cN != 0 {
		goto bJ
	}
bK:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = aa
	ie = *(*int32)(unsafe.Add(a, uint32(h)+172))
	ig = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(ie) < uint32(ig) {
		goto c
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	if ih == 0 {
		goto bL
	}
bM:
	B = *(*int32)(unsafe.Add(a, uint32(h)+256))
	cT = *(*int32)(unsafe.Add(a, uint32(B)+144))
	ik = *(*int32)(unsafe.Add(a, uint32(cT)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+968))
	if il == 3 {
		goto N
	}
	im = *(*int32)(unsafe.Add(a, uint32(B)+204))
	if im != 99 {
		goto N
	}
	in = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B)+208)) = in
	io = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aZ = io - 1
	cU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if uint32(cU) <= uint32(aZ) {
		goto bN
	}
	ip = *(*int32)(unsafe.Add(a, uint32(B)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+aZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(B)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(B))) = iq - -1048576
	ir = *(*int32)(unsafe.Add(a, uint32(cT)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ir)+68))
	is = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a0)+1260)), base.Ui32(int32(1))))
	it = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a0)+1276)), uint32(it))
	m.StepsLeft = b - 1
	Fn7353(m, a0)
	a = m.M
	b = m.StepsLeft
N:
	goto c
bD:
	if ab != 7 {
		goto v
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aX = h9 + 7
	goto bE
bF:
	aY = cP
	goto bG
bH:
	cR = cQ
	goto bI
bJ:
	m.StepsLeft = b - 1
	id = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if id == 0 {
		goto i
	}
	goto bK
bL:
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(cS)
	ii = *(*int32)(unsafe.Add(a, uint32(h)+252))
	ij = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ii)+2284)), base.Ui32(cS)))
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn10874(m, aZ, cU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+50)))
	if iB&4 == 0 {
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	if cY == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+50)))
	iD = iC & 251
	*(*uint8)(unsafe.Add(a, uint32(l7)+50)) = uint8(iD)
O:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(l7)+32)) = cZ
	Q = *(*int32)(unsafe.Add(a, uint32(l7)+44))
	*(*int32)(unsafe.Add(a, uint32(l7)+44)) = cZ
	if Q != 0 {
		goto bO
	}
bP:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+28)))
	if iH&1 != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, l7)
	a = m.M
	b = m.StepsLeft
	goto ap
bO:
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if c0 != 0 {
		goto bS
	}
	a2 = a1
bT:
	if Q+12 != a2 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto bP
bS:
	ak = a1
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	if al != 0 {
		goto bX
	}
bY:
	c1 = ak + 4
	if uint32(c1) < uint32(a1+c0<<2) {
		ak = c1
		goto bW
	}
	iG = *(*int32)(unsafe.Add(a, uint32(Q)))
	a2 = iG
	goto bT
bX:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+28)))
	if iE&1 != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	iF = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	Fn1062(m, iF)
	a = m.M
	b = m.StepsLeft
	goto b0
bU:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto bV
bQ:
	iI = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	Fn1062(m, iI)
	a = m.M
	b = m.StepsLeft
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+28)))
	iK = iJ & 254
	*(*uint8)(unsafe.Add(a, uint32(l7)+28)) = uint8(iK)
	goto bR
am:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+50)))
	if iP&4 == 0 {
		goto P
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if c2 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+50)))
	iR = iQ & 251
	*(*uint8)(unsafe.Add(a, uint32(i)+50)) = uint8(iR)
P:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c3
	R = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = c3
	if R != 0 {
		goto b1
	}
b2:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if iV&1 != 0 {
		goto b3
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto an
b1:
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if c4 != 0 {
		goto b5
	}
	a5 = a4
b6:
	if R+12 != a5 {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto b2
b5:
	ao = a4
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	if ap != 0 {
		goto ca
	}
cb:
	c5 = ao + 4
	if uint32(c5) < uint32(a4+c4<<2) {
		ao = c5
		goto b9
	}
	iU = *(*int32)(unsafe.Add(a, uint32(R)))
	a5 = iU
	goto b6
ca:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+28)))
	if iS&1 != 0 {
		goto cc
	}
cd:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto cb
cc:
	iT = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn1062(m, iT)
	a = m.M
	b = m.StepsLeft
	goto cd
b7:
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	goto b8
b3:
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, iW)
	a = m.M
	b = m.StepsLeft
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	iY = iX & 254
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(iY)
	goto b4
}
func Fn6681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, A, c, p, b4, b5, b6, ax, b7, b8, ay, az, b9, aA, ac, ad int32
	var ae, aB, ca, cb, cc, af, aC, aD, cd, aE, d, aF, ce, aG, aH, o int32
	var cf, cg, aI, ch, ci, cj, ck, i, aJ, cl, cm, aK, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, q, aL, aM, aN, ag, cw, aO, cx, B, ah, aP int32
	var aQ, aR, cy, aS, cz, C, cA, aT, cB, cC, D, aU, aV, cD, aW, g int32
	var k, aX, ai, E, cE, cF, cG, cH, aY, cI, F, aj, cJ, cK, G, H int32
	var aZ, cL, cM, cN, a0, cO, a1, cP, r, s, ak, cQ, cR, cS, a2, a3 int32
	var a4, a5, a6, al, a7, cT, cU, a8, a9, am, ba, cV, cW, cX, cY, bb int32
	var cZ, c0, an, c1, I, bc, bd, c2, be, f, l, t, bf, u, J, bg int32
	var c3, c4, bh, ao, ap, bi, aq, c5, c6, c7, bj, ar, c8, c9, bk, bl int32
	var as, at, da, j, K, au, db, dc, L, N, bm, dd, de, df, v, bn int32
	var bo, bp, bq, O, P, dg, dh, br, bs, bt, w, Q, bu, di, bv, bw int32
	var bx, by, R, S, dj, dk, bz, bA, bB, dl, dm, bC, dn, T, bD, bE int32
	var bF, do, bG, h, n, av, bH, bI, dp, dq, dr, bJ, ds, U, aw, dt int32
	var du, V, W, bK, dv, dw, dx, x, bL, bM, bN, bO, X, Y, dy, dz int32
	var bP, bQ, bR, y, z, dA, bS, bT, bU, bV, Z, aa, dB, dC, bW, bX int32
	var bY, dD, dE, bZ, e int32
	var b0, b1, b2, b3 int64
	ab = 0
	A = m.G0
	c = A + -64
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+9)))
	if b5&200 != 0 {
		goto t
	}
u:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if b6&64 == 0 {
		goto v
	}
	bC = p
w:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bF = bE & 15
	if bF == 0 {
		goto x
	}
	do = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bG = 48
	h = do
	n = bF
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = n - 1
	bH = *(*int32)(unsafe.Add(a, uint32(h+n<<2)))
	bI = bH & 7
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dp&8 == 0 {
		goto y
	}
	if bI != 4 {
		goto g
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(h+av<<1)+36)))
	bJ = dr
z:
	m.StepsLeft = b - 1
	ds = Fn6678(m, l0, bH, int32(uint32(bJ&2)>>1), -1073741824)
	a = m.M
	b = m.StepsLeft
	if ds != 0 {
		goto g
	}
	e = 0
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return e
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	goto u
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25358724
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != bZ {
		goto B
	}
C:
	e = ak
	goto a
D:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay-12)))
	if az != 0 {
		goto E
	}
	aE = ab
	d = p
	aF = ax
F:
	ce = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if base.B2i32(uint32(aG) < 25493792)|base.B2i32(25494656 <= uint32(aG)) != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if aH == 0 {
		goto G
	}
	B = aH
H:
	ah = 0
	if ah <= B {
		goto I
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	e = ah
	goto a
b:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aT = cA & 4
	if aT != 0 {
		goto J
	}
	an = C
K:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bd = bc & 15
	if bd == 0 {
		goto L
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	be = 48
	f = c2
	l = bd
	t = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 1
	u = l - bf
	J = *(*int32)(unsafe.Add(a, uint32(f+l<<2)))
	bg = J & 7
	if bg == 4 {
		j = bf
		goto i
	}
	if aT == 0 {
		goto n
	}
	if J&1 != 0 {
		goto o
	}
	if bg != 0 {
		goto n
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if c3&2 != 0 {
		goto o
	}
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = c4 & 8
	if bh == 0 {
		goto M
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f+u<<1)+36)))
	if ap&28 == 4 {
		bi = ap
		goto p
	}
	bk = ap
	bl = -1073741824
N:
	as = bk & 65535
	at = bl
q:
	m.StepsLeft = b - 1
	da = Fn6678(m, l0, J, int32(uint32(as&2)>>1), at)
	a = m.M
	b = m.StepsLeft
	if da != 0 {
		j = t
		goto i
	}
	e = 0
	goto a
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aA = ab
	ac = ay
	ad = 1
	ae = ab
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(ac)))
	b1 = b0 & -4294967296
	if base.B2i32(base.I32_wrap_i64(b0) != 1)&base.B2i32(b1 == -506806140928) != 0 {
		goto D
	}
	if b1 != -506806140928 {
		goto P
	}
	af = 1
Q:
	aC = ae + 1
	if az != aC {
		aA = af
		ac = ac + 8
		ad = ad + 2
		ae = aC
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = af
	d = aD
	aF = cd
	goto F
P:
	if b9&32 != 0 {
		goto R
	}
	aB = ae | -2147483648
S:
	m.StepsLeft = b - 1
	ca = Fn6678(m, l0, ad, 1, aB)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto T
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if cb == 0 {
		goto U
	}
V:
	af = aA
	goto Q
R:
	aB = -1073741824
	goto S
T:
	e = 0
	goto a
U:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+78)) = uint8(cc)
	goto V
G:
	o = 0
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf-16))))
	if cg&8 != 0 {
		i = o
		goto c
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if b2&-4294967296 == -515396075520 {
		i = o
		goto c
	}
	aI = base.I32_wrap_i64(b2)
	if aI == 0 {
		i = o
		goto c
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(aI+40)))
	if base.B2i32(b3&8 == 0) == 0 {
		goto W
	}
	if b3&16 == 0 {
		i = o
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ch != 0 {
		i = o
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if ci != 0 {
		i = o
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if cj != 0 {
		i = 1
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	i = base.B2i32(ck != 0)
c:
	aJ = i
X:
	if aJ != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl-16))))
	if cm&8 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp != 25489056 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if cq == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aK+16)))
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cr)+8))))
	ct = *(*int32)(unsafe.Add(a, uint32(d+32)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	q = *(*int32)(unsafe.Add(a, uint32(cv)))
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		goto Y
	}
	aL = 25494368
	if uint32(q) < uint32(aL) {
		goto Z
	}
	aM = aL
aa:
	if uint32(q) < 25494080 {
		goto ab
	}
	aN = aM
ac:
	ag = base.I32_div_s(q-aN, int32(24))
	if base.B2i32(14 < uint32(ag))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ag)%32))&1 == 0) != 0 {
		goto ad
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[41])))
	aO = cw
ae:
	cx = base.I32_div_u_s(cs-ct, aO)
	B = cx
	goto H
W:
	aJ = 1
	goto X
ad:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aO = 1
	goto ae
Z:
	aM = 25494080
	goto aa
ab:
	aN = 25493792
	goto ac
af:
	aP = B
	aQ = -1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ + 2
	m.StepsLeft = b - 1
	cy = Fn6678(m, l0, aR, 1, -1073741824)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto ah
	}
	e = ah
	goto a
I:
	if B == 0 {
		goto b
	}
	goto af
ah:
	aS = aP - 1
	if aS != 0 {
		aP = aS
		aQ = aR
		goto ag
	}
	goto b
J:
	if aE&1 == 0 {
		goto ai
	}
	D = b8
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aV = aU & 15
	if aV == 0 {
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aW = 48
	g = cD
	k = aV
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	ai = k - aX
	E = *(*int32)(unsafe.Add(a, uint32(g+k<<2)))
	if E&aX == 0 {
		goto ak
	}
al:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cF&8 != 0 {
		goto am
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g+ai<<2)+44))
	aY = cH
an:
	m.StepsLeft = b - 1
	cI = Fn6678(m, l0, E, int32(uint32(aY&2)>>1), -1073741824)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		goto l
	}
	e = 0
	goto a
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	D = cC
	goto aj
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = A + -56
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 | 1
	r = A + -32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cP
	s = a1 - D
	ak = 0
	if a1 != D {
		goto ao
	}
	a8 = r
	a9 = ak
	am = ak
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9
	ba = cO + D<<2
	if am != 0 {
		goto aq
	}
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	cW = Fn6683(m, ba, s, cV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25358724
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != bb {
		goto as
	}
at:
	if cW == 0 {
		goto au
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	an = c0
	goto K
l:
	if base.B2i32(aU&aW != aW) == 0 {
		goto av
	}
	if k != 1 {
		k = ai
		goto k
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cM&16 == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+36))
	g = cN
	k = 8
	goto k
ak:
	if E&6 != 0 {
		goto l
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if cE&2 == 0 {
		goto l
	}
	goto al
am:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(g+ai<<1)+36)))
	aY = cG
	goto an
av:
	F = g
	aj = k
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aj) <= 1 {
		goto ax
	}
	G = F
	H = aj - 1
ay:
	aZ = 2
	cL = *(*int32)(unsafe.Add(a, uint32(H<<(uint(aZ)%32)+G)))
	if cL == aZ {
		F = G
		aj = H
		goto aw
	}
	g = G
	k = H
	goto k
ax:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cJ&16 == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)+36))
	G = cK
	H = 8
	goto ay
ao:
	if 9 <= uint32(s) {
		goto az
	}
	a2 = r
	a3 = 0
aA:
	a4 = 2
	a5 = a3<<(uint(a4)%32) + a2
	a6 = s << (uint(a4) % 32)
	al = a5
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 2
	a7 = al + 4
	if uint32(a7) < uint32(a5+a6) {
		al = a7
		goto aB
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = cU
	a9 = cT + s
	am = a6
	goto ap
az:
	m.StepsLeft = b - 1
	cQ = Fn1084(m, A+-48, s)
	a = m.M
	b = m.StepsLeft
	if cQ == 0 {
		goto A
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = cR
	a3 = cS
	goto aA
aq:
	base.MemoryCopy(m, a8, ba, am)
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	e = 0
	goto a
d:
	bu = 1
	di = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if di != bu {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if I == bw {
		goto m
	}
	bx = bw<<2 - 4
	if bx <= w {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	R = by + bx
	S = w + by
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	bz = 4
	bA = S + bz
	bB = R - bz
	if uint32(bA) < uint32(bB) {
		R = bB
		S = bA
		goto aC
	}
m:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q&int32(uint32(dl&32)>>5) == 0 {
		e = bu
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = dm
	goto w
L:
	w = I << 2
	Q = 0
	goto d
aD:
	v = I << 2
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if I == bo {
		w = v
		Q = j
		goto d
	}
	bp = bo<<2 - 4
	if bp <= v {
		w = v
		Q = j
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	O = bp + bq
	P = bq + v
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	dh = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dh
	*(*int32)(unsafe.Add(a, uint32(O))) = dg
	br = 4
	bs = P + br
	bt = O - br
	if uint32(bs) < uint32(bt) {
		O = bt
		P = bs
		goto aE
	}
	w = v
	Q = j
	goto d
i:
	if base.B2i32(bc&be != be) == 0 {
		goto aF
	}
	if l != 1 {
		l = u
		t = j
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if de&16 == 0 {
		goto r
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+36))
	f = df
	l = 8
	t = j
	goto h
o:
	j = t
	goto i
p:
	aq = int32(uint32(bi) >> 8)
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	bj = int32(uint32(c7)>>6) & 31
	if uint32(aq) < uint32(bj) {
		goto aG
	}
	ar = aq - bj
aH:
	if bh == 0 {
		goto aI
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(f+u<<1)+36)))
	bk = c9
	bl = ar
	goto N
M:
	ao = *(*int32)(unsafe.Add(a, uint32(f+u<<2)+44))
	if ao&28 != 4 {
		as = ao
		at = -1073741824
		goto q
	}
	bi = ao
	goto p
aG:
	ar = aq | 1073741824
	goto aH
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+u<<2)+44))
	as = c8
	at = ar
	goto q
r:
	goto aD
aF:
	K = f
	au = l
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au) <= 1 {
		goto aK
	}
	L = K
	N = au - 1
aL:
	bm = 2
	dd = *(*int32)(unsafe.Add(a, uint32(N<<(uint(bm)%32)+L)))
	if dd == bm {
		K = L
		au = N
		goto aJ
	}
	f = L
	l = N
	t = j
	goto h
aK:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if db&16 == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(K)+36))
	L = dc
	N = 8
	goto aL
e:
	z = 1
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if dA != z {
		e = z
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if T == bT {
		e = z
		goto a
	}
	bU = bT<<2 - 4
	if bU <= y {
		e = z
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	Z = bV + bU
	aa = bV + y
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aa)))
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = dC
	*(*int32)(unsafe.Add(a, uint32(Z))) = dB
	bW = 4
	bX = aa + bW
	bY = Z - bW
	if uint32(bX) < uint32(bY) {
		Z = bY
		aa = bX
		goto aM
	}
	e = z
	goto a
x:
	y = T << 2
	goto e
aN:
	x = T << 2
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if T == bM {
		y = x
		goto e
	}
	bN = bM<<2 - 4
	if bN <= x {
		y = x
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	X = bO + bN
	Y = bO + x
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y)))
	dz = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = dz
	*(*int32)(unsafe.Add(a, uint32(X))) = dy
	bP = 4
	bQ = Y + bP
	bR = X - bP
	if uint32(bQ) < uint32(bR) {
		X = bR
		Y = bQ
		goto aO
	}
	y = x
	goto e
g:
	if base.B2i32(bE&bG != bG) == 0 {
		goto aP
	}
	if n != 1 {
		n = av
		goto f
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dw&16 == 0 {
		goto s
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)+36))
	h = dx
	n = 8
	goto f
y:
	if bI != 4 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h+av<<2)+44))
	bJ = dq
	goto z
s:
	goto aN
aP:
	U = h
	aw = n
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aw) <= 1 {
		goto aR
	}
	V = U
	W = aw - 1
aS:
	bK = 2
	dv = *(*int32)(unsafe.Add(a, uint32(W<<(uint(bK)%32)+V)))
	if dv == bK {
		U = V
		aw = W
		goto aQ
	}
	h = V
	n = W
	goto f
aR:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dt&16 == 0 {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(U)+36))
	V = du
	W = 8
	goto aS
B:
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dS, c, dT, aU, aV, dU, dV, aW, V, dW, aX, aY, aZ, u, a0, dX int32
	var dY, dZ, d0, d1, d2, a1, a2, a3, d3, d4, a4, d5, a5, d6, a6, a7 int32
	var d7, a8, d8, W, d9, a9, X, ea, eb, ba, A, ec, ed, bb, B, ee int32
	var ef, eg, bc, eh, ei, ej, ek, el, em, bd, be, bf, en, C, eo, bg int32
	var bh, ep, bi, v, w, Y, bj, bk, Z, aa, bl, bm, bn, bo, ab, bp int32
	var bq, br, ac, D, bs, bt, bu, bv, x, eq, bw, ad, bx, er, E, es int32
	var et, eu, by, ev, ew, bz, bA, bB, bC, ex, bD, F, ey, bE, bF, ez int32
	var eA, ae, eB, eC, G, H, eD, eE, eF, af, eG, bG, bH, bI, eH, ag int32
	var bJ, bK, bL, bM, ah, q, eI, bN, eJ, eK, ai, eL, r, aj, ak, eM int32
	var bO, bP, eN, bQ, al, am, bR, I, bS, an, ao, bT, bU, ap, bV, bW int32
	var aq, bX, eO, eP, bY, bZ, b0, b1, b2, ar, as, at, b3, au, b4, eQ int32
	var eR, b5, b6, b7, b8, b9, av, eS, eT, eU, eV, ca, f, cb, cc, eW int32
	var eX, g, aw, cd, ce, eY, e, cf, j, k, cg, ch, ci, eZ, e0, cj int32
	var ax, e1, e2, e3, ck, cl, cm, cn, e4, co, e5, e6, e7, J, e8, e9 int32
	var fa, cp, cq, h, cr, d, cs, fb, fc, fd, ay, ct, cu, fe, ff, fg int32
	var fh, fi, fj, cv, fk, fl, i, cw, fm, fn, fo, fp, fq, az, cx, fr int32
	var fs, ft, aA, fu, fv, fw, l, aB, fx, fy, fz, fA, fB, fC, cy, cz int32
	var fD, fE, fF, fG, fH, fI, cA, cB, cC, fJ, K, L, fK, cD, fL, aC int32
	var cE, fM, cF, cG, cH, fN, cI, cJ, aD, aE, cK, fO, fP, aF, fQ, s int32
	var aG, aH, fR, cL, cM, fS, cN, aI, aJ, cO, N, cP, aK, aL, cQ, cR int32
	var aM, cS, cT, aN, cU, fT, fU, cV, cW, cX, cY, cZ, aO, aP, aQ, c0 int32
	var aR, c1, fV, fW, c2, c3, c4, c5, c6, y, fX, fY, fZ, f0, f1, z int32
	var O, c7, f2, f3, c8, c9, da, db, dc, f4, f5, f6, f7, f8, f9, dd int32
	var de, df, ga, P, gb, gc, gd, ge, gf, gg, dg, dh, di, gh, Q, gi int32
	var gj, gk, gl, gm, gn, dj, dk, dl, gp, R, dm, dn, do, gq, S, dp int32
	var aS, dq, gr, gs, gt, gu, gv, gw, dr, ds, dt, gx, T, gy, n, gz int32
	var gA, gB, gC, gD, gE, p, gF, gG, gH, gI, gJ, gK, t, gL, o int32
	var du, dv, dw, dx, dy, gM, gN, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, U, gO, aT, gP, gQ, gR, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	_, _ = fl, fu
	dS = m.G0
	c = dS - 112
	m.G0 = c
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int64)(unsafe.Add(a, uint32(dT+56)))
	if du&-4294967296 != -523986010112 {
		goto K
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	a4 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a4
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a5 = base.B2i32(uint32(d5) <= uint32(a4))
	if a5 == 0 {
		goto L
	}
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a6 != 0 {
		goto N
	}
O:
	W = 1
v:
	if a5 == 0 {
		goto P
	}
Q:
	a9 = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1304)))
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+1304)) = uint8(eb)
	m.StepsLeft = b - 1
	Fn1069(m, l0, 135, a9)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(ba < 2)|base.B2i32(ba == 3) == a9 {
		goto R
	}
S:
	*(*uint8)(unsafe.Add(a, uint32(X)+1304)) = uint8(ea)
	t = 0
f:
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gL - 1
	o = t
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return o
T:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aU = base.I32_wrap_i64(du)
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	dV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = aV << 2
	V = dV
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if dU != dW {
		goto V
	}
	m.StepsLeft = b - 1
	aZ = Fn1697(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		o = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(aZ) | -498216206336
	o = 1
	goto c
w:
	*(*int64)(unsafe.Add(a, uint32(l4))) = -532575944704
	u = 1
	if l5 == 0 {
		o = u
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dv = *(*int64)(unsafe.Add(a, uint32(a0+48)))
	if dv&-4294967296 == -523986010112 {
		goto W
	}
	dX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dv))+36))
	dw = *(*int64)(unsafe.Add(a, uint32(dX+24)))
	if dw&-4294967296 == -523986010112 {
		goto X
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dw))+60))
	if a3 == 0 {
		goto Y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = d3
	o = u
	goto c
V:
	aX = 4
	aY = aW - aX
	if aY != 0 {
		aW = aY
		V = V + aX
		goto U
	}
	goto w
W:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 8601320
	o = u
	goto c
X:
	dY = *(*int32)(unsafe.Add(a, uint32(a0 - -64)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+16)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+288))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	if a1 != 0 {
		goto Z
	}
	a2 = 8592562
aa:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = a2
	o = u
	goto c
Z:
	a2 = a1
	goto aa
Y:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 0
	o = u
	goto c
x:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if A != 0 {
		goto ab
	}
ac:
	ep = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A == ep {
		goto ad
	}
	bw = A
ae:
	ad = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ad
	if ad != 0 {
		goto af
	}
	bx = 0
	er = m.G0
	E = er - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	m.StepsLeft = b - 1
	es = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = es
	base.Wasm_trap_unreachable()
	for {
	}
L:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(d6) < uint32(c) {
		goto x
	}
	goto M
N:
	a7 = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(d7)+568))
	if a8 == 0 {
		W = a7
		goto v
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a6)+296))
	if d8 != a8 {
		W = a7
		goto v
	}
	goto O
P:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+92+W<<2)))
	if uint32(d9) < uint32(c) {
		goto x
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto S
ab:
	ec = *(*int32)(unsafe.Add(a, uint32(l3)))
	ed = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = A << 3
	B = ec
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	if ed != ee {
		goto y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l2)))
	eg = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ef != eg {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = -532575944704
	if l5 == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(bc+48)))
	if dx&-4294967296 == -523986010112 {
		goto ai
	}
	eh = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dx))+36))
	dy = *(*int64)(unsafe.Add(a, uint32(eh+24)))
	if dy&-4294967296 == -523986010112 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dy))+60))
	if bf == 0 {
		goto ak
	}
	en = *(*int32)(unsafe.Add(a, uint32(bf)))
	C = en
j:
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+20)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = C
	t = 1
	goto f
y:
	bg = 8
	bh = bb - bg
	if bh != 0 {
		bb = bh
		B = B + bg
		goto ag
	}
	goto ac
ah:
	t = 1
	goto f
ai:
	C = 8601320
	goto j
aj:
	ei = *(*int32)(unsafe.Add(a, uint32(bc - -64)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+16)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+288))
	em = *(*int32)(unsafe.Add(a, uint32(el)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(em)+8))
	if bd != 0 {
		goto al
	}
	be = 8592562
am:
	C = be
	goto j
al:
	be = bd
	goto am
ak:
	C = 0
	goto j
af:
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	eu = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = eu + ad<<3
	ev = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(by-4))) = ev
	*(*int32)(unsafe.Add(a, uint32(by-8))) = et
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(ew+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if bA == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	if bB != 0 {
		goto an
	}
	bC = 4
ao:
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = bA
	F = bC
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(F)))
	if ey != ex {
		goto aq
	}
	bF = 12
	ez = *(*int32)(unsafe.Add(a, uint32(F+bF)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + bF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eA
	m.StepsLeft = b - 1
	ae = Fn1697(m, l0, l1, c+20)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto ar
	}
as:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	t = base.B2i32(ae != 0)
	goto f
at:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	t = 0
	goto f
ad:
	bi = 0
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v != 8 {
		goto au
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto av
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if bj != 0 {
		goto aw
	}
ax:
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y
	x = bn
g:
	if x == 0 {
		goto at
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bw = eq
	goto ae
A:
	x = bv
	goto g
B:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(l3))) = bt
	bv = 1
	goto A
ay:
	ab = 1
	bp = 0
	bq = w << 4
	br = w<<(uint(ab)%32) | base.B2i32(7 < uint32(ab<<(uint(bp-base.I32_clz(bq-ab))%32)-bq))
	m.StepsLeft = b - 1
	ac = Fn1061(m, br<<3)
	a = m.M
	b = m.StepsLeft
	if ac == bp {
		bv = bi
		goto A
	}
	D = bi
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int64)(unsafe.Add(a, uint32(v+D)))
	*(*int64)(unsafe.Add(a, uint32(D+ac))) = gN
	bs = D + 8
	if uint32(v+bs) < uint32(v+w<<3) {
		D = bs
		goto az
	}
	bt = ac
	bu = br
	goto B
aA:
	m.StepsLeft = b - 1
	bo = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		bt = bo
		bu = 1
		goto B
	}
	x = 0
	goto g
au:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if w == 0 {
		goto aA
	}
	if uint32(w) < 134217728 {
		goto ay
	}
	x = 0
	goto g
av:
	x = 0
	goto g
aw:
	bk = 8
	Z = Y
	aa = bk
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = gM
	bl = 8
	bm = aa + bl
	if uint32(bm) < uint32(bj<<3+bk) {
		Z = Z + bl
		aa = bm
		goto aB
	}
	goto ax
z:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = G
	H = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = H
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 100
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(eF+48)))
	eG = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bH = 28
	bI = (eG - bG) * bH
	eH = base.I32_div_s(bI, bH)
	ag = c + 96
	bJ = c + 108
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bI == G {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(af)+92))
	if bL != 0 {
		goto aC
	}
	bM = 4
aD:
	ah = eH
	q = bM
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if eI != bK {
		goto aF
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(eK+48)))
	eL = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	if eL == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dz = *(*int64)(unsafe.Add(a, uint32(aj+16)))
	ak = base.I32_wrap_i64(dz)
	eM = *(*int32)(unsafe.Add(a, uint32(ak)))
	bO = 192
	if eM&bO == bO {
		goto aG
	}
	bP = 20
aH:
	eN = *(*int32)(unsafe.Add(a, uint32(ak+bP)))
	bQ = 5
	al = *(*int32)(unsafe.Add(a, uint32(aj+32)))
	am = *(*int32)(unsafe.Add(a, uint32(aj+40)))
	bR = (base.I32_rotl((base.I32_rotl(eN, bQ)^al)*-1640531527, bQ) ^ am&255) * -480352335
	if uint32(bR) <= 1 {
		goto aI
	}
	I = bR & -2
aJ:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+56)))
	an = int32(uint32(I) >> (uint(bS) % 32))
	ao = *(*int32)(unsafe.Add(a, uint32(r+an<<2)))
	if ao == 0 {
		goto h
	}
	bT = 32 - bS
	bU = int32(1) << (uint(bT) % 32)
	if dz&-4294967296 != -532575944704 {
		goto aK
	}
	ap = 0
aL:
	if ao&-2 != I {
		goto k
	}
	if r != 0 {
		goto aM
	}
	bV = 0
aN:
	bW = r + bV<<2 + an<<3
	aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	dA = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	if dA&-4294967296 != -532575944704 {
		goto aO
	}
	bX = 0
aP:
	if bX != ap {
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aq+32)))
	if eO != al {
		goto k
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aq+40))))
	if eP == am&255 {
		b7 = ao
		b8 = bW
		goto D
	}
k:
	bY = -1
	bZ = int32(int64(bY<<(uint(bT)%32)) ^ int64(bY))
	b0 = bZ & (an + 1)
	b1 = *(*int32)(unsafe.Add(a, uint32(r+b0<<2)))
	if b1 == 0 {
		goto h
	}
	b2 = 2
	ar = b2
	as = b0
	at = b1
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at&-2 != I {
		goto l
	}
	b3 = r + bU<<(uint(b2)%32) + as<<3
	au = *(*int32)(unsafe.Add(a, uint32(b3)))
	dB = *(*int64)(unsafe.Add(a, uint32(au+16)))
	if dB&-4294967296 != -532575944704 {
		goto aR
	}
	b4 = 0
aS:
	if b4 != ap {
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(au+32)))
	if eQ != al {
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(au+40))))
	if eR == am&255 {
		b7 = at
		b8 = b3
		goto D
	}
l:
	b5 = (as + ar) & bZ
	b6 = *(*int32)(unsafe.Add(a, uint32(r+b5<<2)))
	if b6 != 0 {
		ar = ar + 1
		as = b5
		at = b6
		goto aQ
	}
h:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bC = bB
	goto ao
aq:
	bE = bD - 1
	if bE != 0 {
		bD = bE
		F = F + 28
		goto ap
	}
	goto z
ar:
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(ae) | -498216206336
	goto as
d:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK
	t = p
	goto f
C:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[43])))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+316))
	if fC == bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -523986010112
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cD = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + cD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(fL+cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	fM = *(*int32)(unsafe.Add(a, uint32(aC)+96))
	cF = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	cG = 28
	cH = (fM - cF) * cG
	fN = base.I32_div_s(cH, cG)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c - -64
	if cH == L {
		goto aU
	}
	if cE != 0 {
		goto aV
	}
	cI = 4
aW:
	cJ = c + 20
	aD = fN
	aE = cI + 4
	cK = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bM = bL + bG*28
	goto aD
aF:
	bN = ah - 1
	if bN == 0 {
		goto C
	}
	ah = bN
	q = q + 28
	goto aE
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b9
	av = 0
	if b9 == av {
		p = av
		goto d
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if eS == 1 {
		goto a0
	}
	fy = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fy
	m.StepsLeft = b - 1
	fz = Fn6965(m, l0, ag, c+84, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	p = fz
	goto d
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	goto aZ
aG:
	bP = 28
	goto aH
aI:
	I = -2
	goto aJ
aK:
	ap = ak
	goto aL
D:
	if 1 < uint32(b7) {
		goto a1
	}
	goto h
aM:
	bV = bU
	goto aN
aO:
	bX = base.I32_wrap_i64(dA)
	goto aP
aR:
	b4 = base.I32_wrap_i64(dB)
	goto aS
a0:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+40))))
	eV = m.G0
	ca = 16
	f = eV - ca
	m.G0 = f
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	cc = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cc)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	eW = 25372704
	eX = m.G0
	g = eX - ca
	m.G0 = g
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if cd == cc {
		goto a2
	}
	e = cd
a3:
	switch e {
	case 0, 9, 10, 11:
		goto a4
	case 1:
		goto a5
	case 2, 3, 4:
		j = 0
		k = e
		goto a
	case 5, 6, 7:
		goto a6
	default:
	case 13, 14, 15:
		goto a7
	case 17, 18, 19:
		goto a8
	case 21, 22, 23:
		goto a9
	case 25, 26, 27:
		cf = e
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if h == 0 {
		p = av
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(h) | -498216206336
	p = 1
	goto d
bb:
	fw = m.G0
	l = fw - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8579281
	aB = l + 32
	m.StepsLeft = b - 1
	Fn3720(m, aB, 8452071, l+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	fx = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	Fn973(m, fx, 8631474, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = aB
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	if h != 0 {
		goto bd
	}
be:
	m.G0 = f + 16
	goto ba
a:
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[50]))
	if ch == cg {
		ax = cg
		goto F
	}
	ci = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(ch)+24))
	if eZ == ci {
		ax = ci
		goto F
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if e0&128 != 0 {
		goto bf
	}
	cj = 1
bg:
	ax = cj
F:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e2 = *(*int32)(unsafe.Add(a, _consts[52]))
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	ck = Fn5881(m, l0, eW, e1, e2, j, e3)
	a = m.M
	b = m.StepsLeft
	cl = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ck
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cm
	if ck != 0 {
		goto bh
	}
	cp = cm
	cq = cl
	h = cb
bi:
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp
	m.G0 = g + 16
	goto bc
a6:
	j = 2
	k = e
	goto a
E:
	j = 16
	k = cf
	goto a
a2:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if 16 < uint32(ce) {
		cf = 25
		goto E
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[49]))))
	e = eY
	goto a3
a9:
	j = 12
	k = e
	goto a
a8:
	j = 8
	k = e
	goto a
a5:
	j = 7
	k = e
	goto a
a7:
	j = 6
	k = e
	goto a
a4:
	j = 4
	k = e
	goto a
bf:
	cj = 2
	goto bg
bh:
	cn = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e4 != 0 {
		J = cn
		goto m
	}
	co = *(*int32)(unsafe.Add(a, _consts[50]))
	if co == 0 {
		goto G
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(co)+24))
	if e5 == 0 {
		goto G
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if e6&16 == 0 {
		J = cn
		goto m
	}
G:
	if aw == 0 {
		goto bj
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	J = e7 & 1
m:
	m.StepsLeft = b - 1
	e8 = Fn1633(m, l0, (k+ax)&255, J, g+12, aw)
	a = m.M
	b = m.StepsLeft
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cp = fa
	cq = e9
	h = e8
	goto bi
bj:
	J = 0
	goto m
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(cr) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(cr&-1048576)))
	if d == 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if cs != h {
		goto bk
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch fb {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
bk:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if fe != 1 {
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if ff != 0 {
		goto e
	}
	if cs != 0 {
		goto bn
	}
bo:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = h
	fh = *(*int32)(unsafe.Add(a, uint32(d)+172))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(fh) < uint32(fi) {
		goto e
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if fj == 0 {
		goto bp
	}
bq:
	i = *(*int32)(unsafe.Add(a, uint32(d)+256))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+144))
	fm = *(*int32)(unsafe.Add(a, uint32(cw)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+968))
	if fn == 3 {
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)+204))
	if fo != 99 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	az = fq - 1
	cx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(cx) <= uint32(az) {
		goto br
	}
	fr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(i))) = fs - -1048576
	ft = *(*int32)(unsafe.Add(a, uint32(cw)))
	aA = *(*int32)(unsafe.Add(a, uint32(ft)+68))
	fu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aA)+1260)), base.Ui32(int32(1))))
	fv = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aA)+1276)), uint32(fv))
	m.StepsLeft = b - 1
	Fn7353(m, aA)
	a = m.M
	b = m.StepsLeft
e:
	if eU == 2 {
		goto bs
	}
	dC = -541165879295
bt:
	*(*int64)(unsafe.Add(a, uint32(h+24))) = dC
	goto be
H:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	ct = 1
	if uint32(ay) <= uint32(ct) {
		goto bu
	}
	cu = ay
bv:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = cu
	goto e
bl:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ay = fd
	goto H
bm:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ay = fc + 1
	goto H
bu:
	cu = ct
	goto bv
bn:
	m.StepsLeft = b - 1
	fg = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if fg == 0 {
		goto bb
	}
	goto bo
bp:
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(cv)
	fk = *(*int32)(unsafe.Add(a, uint32(d)+252))
	fl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(fk)+2284)), base.Ui32(cv)))
	goto bq
br:
	m.StepsLeft = b - 1
	Fn10874(m, az, cx)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	dC = -541165879294
	goto bt
aT:
	*(*int64)(unsafe.Add(a, uint32(l4))) = -532575944704
	cy = 1
	if l5 == 0 {
		p = cy
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = *(*int64)(unsafe.Add(a, uint32(cz+48)))
	if dD&-4294967296 == -523986010112 {
		goto bw
	}
	fD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dD))+36))
	dE = *(*int64)(unsafe.Add(a, uint32(fD+24)))
	if dE&-4294967296 == -523986010112 {
		goto bx
	}
	cC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dE))+60))
	if cC == 0 {
		goto by
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	K = fJ
n:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = K
	p = cy
	goto d
bw:
	K = 8601320
	goto n
bx:
	fE = *(*int32)(unsafe.Add(a, uint32(cz - -64)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+16)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+288))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	if cA != 0 {
		goto bz
	}
	cB = 8592562
bA:
	K = cB
	goto n
bz:
	cB = cA
	goto bA
by:
	K = 0
	goto n
b:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gE
	p = n
	goto d
I:
	if S != 0 {
		goto bB
	}
	dP = -532575944704
bC:
	*(*int64)(unsafe.Add(a, uint32(l4))) = dP
	aS = 1
	if base.B2i32(l5 == 0)|S != 0 {
		n = aS
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int64)(unsafe.Add(a, uint32(dq+48)))
	if dQ&-4294967296 == -523986010112 {
		goto bD
	}
	gr = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dQ))+36))
	dR = *(*int64)(unsafe.Add(a, uint32(gr+24)))
	if dR&-4294967296 == -523986010112 {
		goto bE
	}
	dt = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dR))+60))
	if dt == 0 {
		goto bF
	}
	gx = *(*int32)(unsafe.Add(a, uint32(dt)))
	T = gx
o:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = T
	if dp&1 == 0 {
		n = aS
		goto b
	}
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+20)) = uint8(gy)
	n = aS
	goto b
aU:
	S = L
	dp = 0
	goto I
aV:
	cI = cE + cF*28
	goto aW
bG:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	S = gq
	dp = dn
	goto I
p:
	dn = f0&f1 | cK
	do = aD - 1
	if do != 0 {
		aD = do
		aE = aE + 28
		cK = dn
		goto aX
	}
	goto bG
aY:
	fO = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(fP+48)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	if fQ == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	aG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dF = *(*int64)(unsafe.Add(a, uint32(aG+16)))
	aH = base.I32_wrap_i64(dF)
	fR = *(*int32)(unsafe.Add(a, uint32(aH)))
	cL = 192
	if fR&cL == cL {
		goto bH
	}
	cM = 20
bI:
	fS = *(*int32)(unsafe.Add(a, uint32(aH+cM)))
	cN = 5
	aI = *(*int32)(unsafe.Add(a, uint32(aG+32)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aG+40)))
	cO = (base.I32_rotl((base.I32_rotl(fS, cN)^aI)*-1640531527, cN) ^ aJ&255) * -480352335
	if uint32(cO) <= 1 {
		goto bJ
	}
	N = cO & -2
bK:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+56)))
	aK = int32(uint32(N) >> (uint(cP) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(s+aK<<2)))
	if aL == 0 {
		goto i
	}
	cQ = 32 - cP
	cR = int32(1) << (uint(cQ) % 32)
	if dF&-4294967296 != -532575944704 {
		goto bL
	}
	aM = 0
bM:
	if aL&-2 != N {
		goto q
	}
	if s != 0 {
		goto bN
	}
	cS = 0
bO:
	cT = s + cS<<2 + aK<<3
	aN = *(*int32)(unsafe.Add(a, uint32(cT)))
	dG = *(*int64)(unsafe.Add(a, uint32(aN+16)))
	if dG&-4294967296 != -532575944704 {
		goto bP
	}
	cU = 0
bQ:
	if cU != aM {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	if fT != aI {
		goto q
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aN+40))))
	if fU == aJ&255 {
		c4 = aL
		c5 = cT
		goto J
	}
q:
	cV = -1
	cW = int32(int64(cV<<(uint(cQ)%32)) ^ int64(cV))
	cX = cW & (aK + 1)
	cY = *(*int32)(unsafe.Add(a, uint32(s+cX<<2)))
	if cY == 0 {
		goto i
	}
	cZ = 2
	aO = cZ
	aP = cX
	aQ = cY
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ&-2 != N {
		goto r
	}
	c0 = s + cR<<(uint(cZ)%32) + aP<<3
	aR = *(*int32)(unsafe.Add(a, uint32(c0)))
	dH = *(*int64)(unsafe.Add(a, uint32(aR+16)))
	if dH&-4294967296 != -532575944704 {
		goto bS
	}
	c1 = 0
bT:
	if c1 != aM {
		goto r
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aR+32)))
	if fV != aI {
		goto r
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(aR+40))))
	if fW == aJ&255 {
		c4 = aQ
		c5 = c0
		goto J
	}
r:
	c2 = (aP + aO) & cW
	c3 = *(*int32)(unsafe.Add(a, uint32(s+c2<<2)))
	if c3 != 0 {
		aO = aO + 1
		aP = c2
		aQ = c3
		goto bR
	}
i:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c6
	if c6 == 0 {
		goto bV
	}
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(cJ)+5)) = dI
	*(*int64)(unsafe.Add(a, uint32(cJ))) = dI
	m.StepsLeft = b - 1
	y = Fn6965(m, l0, ag, l2, l3, c+56, c+12)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		n = y
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(c)+56))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[43])))
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(fY)+36)))
	aT = gO | -489626271744
	if U == aT {
		goto bW
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	f1 = base.B2i32(U&-4294967296 == -532575944704)
	if U&-4294967296 == -532575944704 {
		goto p
	}
	z = base.I32_wrap_i64(U)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if O == 0 {
		goto bX
	}
	c7 = 16
	f2 = *(*int32)(unsafe.Add(a, uint32(z+c7)))
	f3 = *(*int32)(unsafe.Add(a, uint32(O+c7)))
	if f2 == f3 {
		goto bY
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(l4))) = aT
	if l5 == 0 {
		n = y
		goto b
	}
	c9 = 16
	da = *(*int32)(unsafe.Add(a, uint32(z+c9)))
	db = *(*int32)(unsafe.Add(a, uint32(O+c9)))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int64)(unsafe.Add(a, uint32(dc+48)))
	if dJ&-4294967296 == -523986010112 {
		goto b0
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dJ))+36))
	dK = *(*int64)(unsafe.Add(a, uint32(f4+24)))
	if dK&-4294967296 == -523986010112 {
		goto b1
	}
	df = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dK))+60))
	if df == 0 {
		goto b2
	}
	ga = *(*int32)(unsafe.Add(a, uint32(df)))
	P = ga
s:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = P
	dL = *(*int64)(unsafe.Add(a, uint32(db+48)))
	if dL&-4294967296 == -523986010112 {
		goto b3
	}
	gb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dL))+36))
	dM = *(*int64)(unsafe.Add(a, uint32(gb+24)))
	if dM&-4294967296 == -523986010112 {
		goto b4
	}
	di = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dM))+60))
	if di == 0 {
		goto b5
	}
	gh = *(*int32)(unsafe.Add(a, uint32(di)))
	Q = gh
t:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = Q
	dN = *(*int64)(unsafe.Add(a, uint32(da+48)))
	if dN&-4294967296 == -523986010112 {
		goto b6
	}
	gi = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dN))+36))
	dO = *(*int64)(unsafe.Add(a, uint32(gi+24)))
	if dO&-4294967296 == -523986010112 {
		goto b7
	}
	dl = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dO))+60))
	if dl == 0 {
		goto b8
	}
	gp = *(*int32)(unsafe.Add(a, uint32(dl)))
	R = gp
u:
	dm = R
b9:
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = dm
	n = y
	goto b
ca:
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	goto bU
bH:
	cM = 28
	goto bI
bJ:
	N = -2
	goto bK
bL:
	aM = aH
	goto bM
J:
	if 1 < uint32(c4) {
		goto ca
	}
	goto i
bN:
	cS = cR
	goto bO
bP:
	cU = base.I32_wrap_i64(dG)
	goto bQ
bS:
	c1 = base.I32_wrap_i64(dH)
	goto bT
bV:
	n = 0
	goto b
bW:
	*(*int64)(unsafe.Add(a, uint32(l4))) = aT
	if l5 == 0 {
		n = y
		goto b
	}
	gP = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = gP
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dm = fZ
	goto b9
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = z
	goto p
bY:
	c8 = 24
	gQ = *(*int64)(unsafe.Add(a, uint32(z+c8)))
	gR = *(*int64)(unsafe.Add(a, uint32(O+c8)))
	if gQ == gR {
		goto p
	}
	goto bZ
b0:
	P = 8601320
	goto s
b1:
	f5 = *(*int32)(unsafe.Add(a, uint32(dc - -64)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+288))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	if dd != 0 {
		goto cb
	}
	de = 8592562
cc:
	P = de
	goto s
cb:
	de = dd
	goto cc
b2:
	P = 0
	goto s
b3:
	Q = 8601320
	goto t
b4:
	gc = *(*int32)(unsafe.Add(a, uint32(db - -64)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+16)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+288))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	if dg != 0 {
		goto cd
	}
	dh = 8592562
ce:
	Q = dh
	goto t
cd:
	dh = dg
	goto ce
b5:
	Q = 0
	goto t
b6:
	R = 8601320
	goto u
b7:
	gj = *(*int32)(unsafe.Add(a, uint32(da - -64)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+16)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+288))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	if dj != 0 {
		goto cf
	}
	dk = 8592562
cg:
	R = dk
	goto u
cf:
	dk = dj
	goto cg
b8:
	R = 0
	goto u
bB:
	dP = base.I64_extend_i32_u(S) | -498216206336
	goto bC
bD:
	T = 8601320
	goto o
bE:
	gs = *(*int32)(unsafe.Add(a, uint32(dq - -64)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs+16)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+288))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	if dr != 0 {
		goto ch
	}
	ds = 8592562
ci:
	T = ds
	goto o
ch:
	ds = dr
	goto ci
bF:
	T = 0
	goto o
}
func Fn7237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dR, d, dS, bg, dT, dU, bh, dV, h, bi, bj, ao, c, dW, bk, bl int32
	var bm, dX, f, dY, w, bn, ap, aq, ar, dZ, d0, d1, z, d2, d3, bo int32
	var K, d4, d5, as, at, d6, d7, e, A, B, C, L, d8, i, d9, au int32
	var bp, bq, br, N, O, ea, eb, ec, bs, ed, bt, P, bu, bv, bw, bx int32
	var ee, by, g, u, D, ef, bz, av, aw, bA, bB, bC, bD, bE, ax, Q int32
	var R, bF, bG, S, ay, T, az, aA, aB, eg, bH, bI, aC, bJ, bK, aD int32
	var eh, bL, ei, aE, aF, aG, bM, bN, aH, aI, ej, bO, bP, bQ, bR, aJ int32
	var ek, bS, aK, U, el, bT, em, bU, V, bV, bW, bX, bY, en, bZ, b0 int32
	var b1, eo, b2, x, ep, W, j, b3, X, Y, eq, aL, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, b4, E, Z, aa, F, eB, eC, b5, eD, b6 int32
	var b7, aM, aN, b8, b9, ca, cb, aO, cc, eE, eF, cd, eG, eH, ce, cf int32
	var aP, cg, ch, ci, cj, aQ, ck, eI, o, eJ, eK, eL, eM, cl, cm, eN int32
	var cn, co, aR, p, eO, eP, aS, eQ, eR, eS, cp, cq, eT, aT, eU, eV int32
	var eW, cr, ab, eX, cs, aU, ct, aV, cu, aW, cv, eY, cw, cx, cy, cz int32
	var l, eZ, r, e0, e1, e2, e3, e4, e5, e6, cA, e7, e8, e9, fa, fb int32
	var aX, fc, fd, y, fe, cB, aY, aZ, cC, ff, G, cD, fg, cE, cF, ac int32
	var cG, n, ad, fh, cH, fi, fj, fk, fl, fm, cI, fn, cJ, cK, cL, fo int32
	var fp, cM, fq, cN, cO, a0, a1, fr, q, fs, cP, a2, cQ, cR, cS, a3 int32
	var ft, fu, cT, fv, fw, cU, fx, fy, fz, fA, cV, a4, fB, fC, fD, cW int32
	var fE, ae, cX, fF, fG, a5, af, cY, cZ, fH, fI, c0, c1, a6, c2, c3 int32
	var c4, c5, a7, fJ, c6, c7, fK, ag, ah, c8, fL, c9, da, k, fM, fN int32
	var db, ai, a8, dc, dd, de, fO, fP, aj, df, a9, dg, fQ, dh, di, fR int32
	var fS, ak, H, fT, ba, I, fU, bb, dj, dk, fV, dl, dm, fW, fX, fY int32
	var s, dn, fZ, do, dp, t, dq, f0, f1, dr, f2, f3, ds, dt, du, dv int32
	var dw, al, f4, dx, f5, f6, bc, f7, f8, f9, ga, bd, gb, gc int32
	var am, dy, dz, gd, be, dA, ge, dB, gf, dC, dD, dE, dF, gg, dG, bf int64
	var dH, dI, dJ, dK, gh, dL, dM, v, dN, dO int64
	var dP, gi, an, dQ, J float64
	_, _, _, _, _, _, _, _, _, _, _, _ = d8, eg, ej, eH, eJ, eK, eL, eX, e7, fc, fB, fZ
	dR = m.G0
	d = dR - 96
	m.G0 = d
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(dS-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = l0 + 12
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 84
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dU == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	bk = 25518652
	bl = 8535901
	bm = d - -64
	dX = m.G0
	f = dX - 48
	m.G0 = f
	switch dW {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gb = *(*int32)(unsafe.Add(a, uint32(d)+84))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc
	m.G0 = d + 96
	m.StepsLeft = b
	return bd
S:
	bh = 0
	dV = m.G0
	h = dV - 144
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	bi = h + 96
	m.StepsLeft = b - 1
	Fn1068(m, bi, h+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bh
	bj = h + 48
	m.StepsLeft = b - 1
	Fn1068(m, bj, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(h))) = 8402037
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bi
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 144
	bd = bh
	goto h
V:
	if z == 0 {
		goto W
	}
	dA = *(*int64)(unsafe.Add(a, uint32(d)+64))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(d2) <= 1 {
		goto X
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gf = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	dC = gf
Y:
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = dC
	bo = 52
	K = l0 + bo
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = K
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d - -64
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + bo
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25517672
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d5
	dD = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dD
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dD
	at = d + 60
	m.StepsLeft = b - 1
	d6 = Fn7436(m, l0, d+16, d+72, at)
	a = m.M
	b = m.StepsLeft
	if d6 == as {
		bc = as
		goto i
	}
	d7 = m.G0
	e = d7 - 32
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dE = 4294967295
	if uint64(dE) <= uint64(dA) {
		goto Z
	}
	dF = dA
aa:
	B = base.I32_wrap_i64(dF)
	if B == 0 {
		goto j
	}
	C = -1
	L = B + A
	d8 = base.B2i32(uint32(L) < uint32(A))
	if uint32(L) < uint32(A) {
		k = C
		goto c
	}
	if uint32(L) < uint32(A) {
		goto ab
	}
	i = L
ac:
	if 10000000 < uint32(i) {
		k = C
		goto c
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if d9 != 0 {
		goto ad
	}
ae:
	dG = *(*int64)(unsafe.Add(a, uint32(c)+88))
	au = int32(uint32(base.I32_wrap_i64(dG))>>1)&255 - 100
	if 16 < uint32(au) {
		goto a
	}
	bp = int32(1) << (uint(au) % 32)
	if bp&94176 != 0 {
		goto s
	}
	if bp&36864 != 0 {
		goto t
	}
	if au != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(dG)>>9)))+15)))
	br = 2
	if uint32(bq-br) < uint32(br) {
		goto s
	}
	switch bq {
	case 0:
		goto g
	case 1:
		goto t
	default:
	}
a:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = f + 48
	goto V
af:
	*(*int64)(unsafe.Add(a, uint32(bm))) = base.I64_trunc_sat_f64_u(J) & 4294967295
	z = 1
	goto f
U:
	m.StepsLeft = b - 1
	w = Fn5385(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	bn = 32
	ap = l0 + bn
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = w
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f + bn
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aq
	if w == 0 {
		goto ag
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if 2 < uint32(ar) {
		goto u
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dZ&8 != 0 {
		goto u
	}
	if ar == 0 {
		be = 0
		goto v
	}
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(w)+8)))
	if ar != 2 {
		be = dz
		goto v
	}
	gd = int64(*(*uint32)(unsafe.Add(a, uint32(w)+12)))
	be = gd<<32 | dz
v:
	*(*int64)(unsafe.Add(a, uint32(bm))) = be
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	z = 1
	goto f
T:
	am = *(*int64)(unsafe.Add(a, uint32(ao)))
	if uint64(am) <= 18446743536838639615 {
		goto ah
	}
	m.StepsLeft = b - 1
	dY = Fn1672(m, l0, ao, f+32)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto ai
	}
	gi = *(*float64)(unsafe.Add(a, uint32(f)+32))
	an = gi
aj:
	dy = base.I64_reinterpret_f64(an)
	if dy == int64(-9223372036854775807-1) {
		J = float64(0)
		goto w
	}
	if 9218868437227405311 < uint64(dy&9223372036854775807) {
		goto x
	}
	dQ = float64(0)
	if base.F64_eq(an, dQ) != 0 {
		J = dQ
		goto w
	}
	J = base.F64_add(base.F64_trunc(an), float64(0))
w:
	if base.F64_lt(J, float64(0)) != 0 {
		goto x
	}
	if base.F64_gt(J, float64(4.294967295e+09)) == 0 {
		goto af
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	m.StepsLeft = b - 1
	Fn1071(m, l0, 382, f)
	a = m.M
	b = m.StepsLeft
ai:
	z = 0
	goto f
ah:
	if uint64(am) < 18446743528248705024 {
		goto ak
	}
	dP = base.F64_convert_i32_s(base.I32_wrap_i64(am))
al:
	an = dP
	goto aj
ak:
	dP = base.F64_reinterpret_i64(am)
	goto al
ag:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	z = 0
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bk
	m.StepsLeft = b - 1
	Fn1071(m, l0, 382, f+16)
	a = m.M
	b = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	z = 0
	goto f
W:
	bd = 0
	goto h
X:
	ge = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if ge&510 == 222 {
		goto am
	}
	dB = -532575944704
an:
	dC = dB
	goto Y
am:
	dB = -523986010112
	goto an
i:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ga = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	bd = bc
	goto h
ao:
	if k == -1 {
		goto ap
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if fM != 0 {
		goto aq
	}
ar:
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fR
	v = base.I64_extend_i32_u(k)
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	switch fS {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599583
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 32
	goto ao
j:
	k = A
	goto c
Z:
	dF = dE
	goto aa
ab:
	i = 0
	goto ac
ad:
	gg = *(*int64)(unsafe.Add(a, uint32(c)+104))
	if uint64(gg) < uint64(base.I64_extend_i32_u(i)) {
		k = C
		goto c
	}
	goto ae
y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM == 0 {
		goto au
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+88))
	dH = int64(uint64(bf) >> 1)
	aN = base.I32_wrap_i64(dH)&255 - 100
	if 16 < uint32(aN) {
		goto a
	}
	b8 = int32(1) << (uint(aN) % 32)
	if b8&94176 != 0 {
		goto z
	}
	b9 = 3
	if b8&36864 != 0 {
		aO = b9
		goto k
	}
	if aN != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bf)>>9)))+15)))
	cb = 2
	if uint32(ca-cb) < uint32(cb) {
		goto z
	}
	switch ca {
	case 0:
		goto g
	case 1:
		aO = b9
		goto k
	default:
		goto a
	}
s:
	g = c + 68
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(u) < uint32(i) {
		goto av
	}
	bZ = 0
	b0 = u - i
	b1 = bZ - b0<<2
	if b1 < bZ {
		goto aw
	}
	b6 = u
ax:
	b7 = b6 - b0
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b7
	goto y
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(N) < uint32(i) {
		goto az
	}
	by = i
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = by
	goto y
az:
	O = i - N
	ea = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if uint32(ea-N) < uint32(O) {
		goto aB
	}
	bs = N
aC:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = 3
	P = ed + bs<<(uint(bt)%32)
	bu = P + O<<(uint(bt)%32)
	bv = P + 8
	if uint32(bv) < uint32(bu) {
		goto aD
	}
	bw = bv
aE:
	bx = (bw+(P^-1))&-8 + 8
	if bx != 0 {
		goto aF
	}
aG:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+60))
	by = ee + O
	goto aA
aB:
	m.StepsLeft = b - 1
	eb = Fn11080(m, c+56, O, 8, 3, 7, 4, 134217727)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		k = C
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = ec
	goto aC
aD:
	bw = bu
	goto aE
aF:
	base.MemoryFill(m, P, int32(0), bx)
	goto aG
av:
	D = i - u
	ef = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(ef-u) < uint32(D) {
		goto aH
	}
	bT = u
aI:
	em = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bU = 2
	V = em + bT<<(uint(bU)%32)
	bV = V + D<<(uint(bU)%32)
	bW = V + 4
	if uint32(bW) < uint32(bV) {
		goto aJ
	}
	bX = bW
aK:
	bY = (bX+(V^-1))&-4 + 4
	if bY != 0 {
		goto aL
	}
aM:
	en = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b7 = en + D
	goto ay
aH:
	bz = 1
	if D != bz {
		goto aN
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax == 4 {
		aF = bz
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Q == 0 {
		S = ax
		ay = 0
		T = 1
		goto B
	}
	if 268435455 < uint32(Q) {
		goto aO
	}
	R = 1
	bF = 3
	bG = Q << (uint(bF) % 32)
	S = ax
	ay = R
	T = Q<<(uint(R)%32) | base.B2i32(uint32(bF) < uint32(R<<(uint(0-base.I32_clz(bG-R))%32)-bG))
B:
	m.StepsLeft = b - 1
	az = Fn1061(m, T<<2)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto aP
	}
	if ay == 0 {
		aE = S
		goto C
	}
	aA = az
	aB = S
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eg = Fn7325(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	bH = 4
	bI = aB + bH
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = aC + bJ<<2
	if uint32(bI) < uint32(bK) {
		aA = aA + bH
		aB = bI
		goto aQ
	}
	if bJ == 0 {
		goto aR
	}
	aD = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eh = Fn7172(m, aD)
	a = m.M
	b = m.StepsLeft
	bL = 4
	if uint32(eh+bL) < uint32(bK) {
		aD = aD + bL
		goto aS
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = ei
C:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g))) = az
aT:
	aK = 1
D:
	U = aK
l:
	if U == 0 {
		k = C
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bT = el
	goto aI
A:
	m.StepsLeft = b - 1
	aG = Fn1061(m, aF<<2)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto aU
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bM == 0 {
		goto E
	}
	bN = 4
	aH = bN
	aI = aG
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ej = Fn7325(m, aI, aH)
	a = m.M
	b = m.StepsLeft
	bO = 4
	bP = aH + bO
	if uint32(bP) < uint32(bM<<2+bN) {
		aH = bP
		aI = aI + bO
		goto aV
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bQ == 0 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = bR
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ek = Fn7172(m, aJ)
	a = m.M
	b = m.StepsLeft
	bS = 4
	if uint32(ek+bS) < uint32(bR+bQ<<2) {
		aJ = aJ + bS
		goto aW
	}
E:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	goto aT
aN:
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = av + D
	if base.B2i32(uint32(aw) < uint32(av))|base.B2i32(268435455 < uint32(aw)) != 0 {
		aK = 0
		goto D
	}
	bA = 0
	bB = 2
	bC = (bA - base.I32_clz(aw<<(uint(bB)%32)-1)) & 31
	if uint32(bC) < uint32(bB) {
		aK = bA
		goto D
	}
	bD = int32(uint32(int32(1)<<(uint(bC)%32)) >> 2)
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if bE != 4 {
		S = bE
		ay = av
		T = bD
		goto B
	}
	aF = bD
	goto A
aO:
	U = 0
	goto l
aP:
	U = 0
	goto l
aR:
	aE = aC
	goto C
aU:
	U = 0
	goto l
aJ:
	bX = bV
	goto aK
aL:
	base.MemoryFill(m, V, int32(0), bY)
	goto aM
aw:
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = eo + u<<2
	x = b1 + b2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G0
	W = ep - 16
	m.G0 = W
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	if j == 0 {
		goto d
	}
	b3 = 1
	X = j & (j<<(uint(b3)%32) ^ -1) & 3
	switch X - b3 {
	case 0:
		Z = j
		aa = X
		goto m
	default:
	case 2:
		goto aY
	}
	Y = j & -1048576
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eq != 0 {
		Z = j
		aa = X
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	if er == 0 {
		Z = j
		aa = X
		goto m
	}
	es = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(es)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		E = j
		goto F
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if et == 1 {
		goto aZ
	}
a0:
	ey = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, ey, j&-4, eA)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b4 == 0 {
		goto d
	}
	E = b4
F:
	Z = E
	aa = E & (E<<1 ^ -1) & 3
m:
	switch aa - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto a1
	}
	F = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)))
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = x
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	if eB != 1 {
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(F)+228))
	if x == eC {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn1413(m, F+200, W+12)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = W + 16
	b5 = x + 4
	if uint32(b5) < uint32(b2) {
		x = b5
		goto aX
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b6 = eD
	goto ax
aY:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	eu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+68))
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew+172)))
	if ev != ex {
		E = j
		goto F
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(F)+228)) = 0
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c + 8
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if y != 0 {
		goto a3
	}
	cB = 0
a4:
	aY = cB << 2
	aZ = y + aY
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aZ
	cC = aZ + aY
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cC
	if y == 0 {
		goto G
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1 < uint32(ff) {
		goto G
	}
	G = y + 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = G + aY
	if uint32(cD) < uint32(cC) {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cD
G:
	m.StepsLeft = b - 1
	Fn7373(m, e+12)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cE == cF {
		goto j
	}
	ac = cE
	cG = cF
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	if n == 0 {
		goto e
	}
	ad = n & -1048576
	fh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fh != 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)+8))))
	if fi != 0 {
		goto a9
	}
	cI = ad - -64
	fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI+int32(uint32(n)>>6)&16380-256)))))
	cJ = int32(uint32(n) >> 3)
	if int32(uint32(fn)>>(uint(cJ)%32))&1 != 0 {
		goto e
	}
	cK = 1
	cL = cJ&131071 + cK
	fo = 0
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI+int32(uint32(cL)>>3)&32764-256)))))
	if int32(uint32(fp)>>(uint(cL)%32))&cK == fo {
		goto e
	}
	cM = 7
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(fq<<2)+uint32(_consts[6])))
	if uint32(cM) <= uint32(cN) {
		goto ba
	}
	cO = cN
bb:
	a0 = n | cO
	a1 = 0
	fr = m.G0
	q = fr - 16
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(a1)
	fs = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fs+172)))
	if cP != 0 {
		goto bc
	}
	cS = a1
bd:
	a3 = a0 & -1048576
	ft = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ft == 0 {
		goto be
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a0&-8-8)))
	cT = fu & -4
bf:
	fv = *(*int32)(unsafe.Add(a, uint32(cT)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	if fw != 1 {
		goto bg
	}
	cV = cS
bh:
	if cV == 0 {
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a4 == 0 {
		goto H
	}
	fB = 8
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	fD = fC - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a4)+8)), uint32(fD))
H:
	m.G0 = q + 16
e:
	fE = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(fE+16)))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	if cX != 0 {
		goto bi
	}
bj:
	c7 = 4
	fK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = ac + c7
	ah = fK + c7
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cG) <= uint32(ag) {
		goto bl
	}
	c8 = 4
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(fL) < 2 {
		ag = ag + c8
		ah = ah + c8
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	m.StepsLeft = b - 1
	Fn7373(m, e+12)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	da = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c9 != da {
		ac = c9
		cG = da
		goto a8
	}
	goto j
au:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i
	goto b
k:
	cc = aM & -1048576
	eE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if eE == 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i
	cf = aM
	dJ = dH
	dK = bf
bo:
	aP = base.I32_wrap_i64(dJ)&255 - 100
	if 16 < uint32(aP) {
		goto a
	}
	cg = int32(1) << (uint(aP) % 32)
	if cg&94176 != 0 {
		goto I
	}
	ch = 3
	if cg&36864 != 0 {
		aQ = ch
		goto n
	}
	if aP != 0 {
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(dK)>>9)))+15)))
	cj = 2
	if uint32(ci-cj) < uint32(cj) {
		goto I
	}
	switch ci {
	case 0:
		goto g
	case 1:
		aQ = ch
		goto n
	default:
		goto a
	}
z:
	aO = 2
	goto k
bp:
	eG = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	eH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eG)+48)), base.Ui32(cd)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ce == 0 {
		goto b
	}
	dI = *(*int64)(unsafe.Add(a, uint32(c)+88))
	cf = ce
	dJ = int64(uint64(dI) >> 1)
	dK = dI
	goto bo
bm:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cd = int32(int64(eF<<(uint(aO)%32)) + int64(int32(120)))
	if cd != 0 {
		goto bp
	}
	goto bn
n:
	ck = cf & -1048576
	eI = *(*int32)(unsafe.Add(a, uint32(ck)))
	if eI != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(ck)+32))
	eJ = 48
	eK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	eL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(int32(int64(i<<(uint(aQ)%32))+int64(int32(120))))))
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if uint32(eM) < uint32(cl) {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	eN = *(*int32)(unsafe.Add(a, uint32(cm)+968))
	if eN != 0 {
		goto b
	}
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	co = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if co == -1 {
		goto bq
	}
	aR = co
br:
	if uint32(cn) < uint32(aR) {
		goto b
	}
	p = cm + 832
	eO = 5
	eP = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eP+172)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+968))
	if eR != 0 {
		goto o
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	cp = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+2349)) = uint16(cp)
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+2348)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(p)+2351)) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(p)+2340)) = base.I64_extend_i32_u(cn) | base.I64_extend_i32_u(aR)<<32
	if eS == cq {
		goto bs
	}
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2316)) = uint8(e9)
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+3196))))
	if fa != 99 {
		goto o
	}
bt:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+3196)), uint32(eO))
	fb = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(fb)+68))
	fc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aX)+1260)), base.Ui32(int32(2))))
	fd = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aX)+1276)), uint32(fd))
	m.StepsLeft = b - 1
	Fn7353(m, aX)
	a = m.M
	b = m.StepsLeft
o:
	goto b
I:
	aQ = 2
	goto n
bq:
	aR = cl
	goto br
bs:
	eT = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = *(*int32)(unsafe.Add(a, uint32(eT)+68))
	if aT != aS {
		goto J
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+968))
	if eV&-2 == 2 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(eW)+3668)) = uint8(cr)
	ab = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	eX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ab)+4020)), base.Ui32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+944))
	if cs == 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+940))
	ct = cs << 2
	aV = ct - 4
	cu = 28
	if aV&cu != cu {
		goto bu
	}
	cz = aU
bv:
	if uint32(aV) < 28 {
		goto K
	}
	l = cz
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(eZ)+2316)) = uint8(r)
	e0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*uint8)(unsafe.Add(a, uint32(e0)+2316)) = uint8(r)
	e1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*uint8)(unsafe.Add(a, uint32(e1)+2316)) = uint8(r)
	e2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*uint8)(unsafe.Add(a, uint32(e2)+2316)) = uint8(r)
	e3 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*uint8)(unsafe.Add(a, uint32(e3)+2316)) = uint8(r)
	e4 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*uint8)(unsafe.Add(a, uint32(e4)+2316)) = uint8(r)
	e5 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*uint8)(unsafe.Add(a, uint32(e5)+2316)) = uint8(r)
	e6 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	*(*uint8)(unsafe.Add(a, uint32(e6)+2316)) = uint8(r)
	cA = l + 32
	if cA != aU+ct {
		l = cA
		goto bw
	}
K:
	e7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ab)+4020)), base.Ui32(int32(1))))
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+3196))))
	if e8 == 99 {
		goto bt
	}
	goto o
J:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	aW = aU
	cv = 0 - (int32(uint32(aV)>>2)+1)&7
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(eY)+2316)) = uint8(cw)
	cx = aW + 4
	cy = cv + cw
	if cy != 0 {
		aW = cx
		cv = cy
		goto bx
	}
	cz = cx
	goto bv
a3:
	cB = int32(1) << (uint(32-fe) % 32)
	goto a4
a6:
	fg = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(fg) < 2 {
		G = G + 4
		goto a5
	}
	goto a7
a9:
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(fj)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, fk, n, fm)
	a = m.M
	b = m.StepsLeft
	goto e
ba:
	cO = cM
	goto bb
bc:
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)+76))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a2
	if a2 != 0 {
		goto by
	}
bz:
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(cR)
	cS = cR
	goto bd
by:
	cQ = 0
	m.StepsLeft = b - 1
	Fn1154(m, a2, 8495374, cQ, q+8, 31, cQ)
	a = m.M
	b = m.StepsLeft
	goto bz
bA:
	cW = 0
	m.StepsLeft = b - 1
	Fn10874(m, cW, cW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	cT = a3 + 32
	goto bf
bg:
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(cU)+3444))
	if fx == 0 {
		goto bA
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cU)+3440))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	m.StepsLeft = b - 1
	Fn3524(m, fz, a0)
	a = m.M
	b = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	cV = fA
	goto bh
bi:
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+96))
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+100))
	a5 = ae + 184
	af = fG
	cY = cX
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if c == cZ {
		goto bC
	}
bD:
	c6 = cY - 1
	if c6 != 0 {
		a5 = a5 + 16
		af = af + 4
		cY = c6
		goto bB
	}
	goto bj
bC:
	fH = *(*int32)(unsafe.Add(a, uint32(fF)+288))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+348))
	c0 = a5 + fI
	gh = int64(*(*uint32)(unsafe.Add(a, uint32(cZ)+96)))
	*(*int64)(unsafe.Add(a, uint32(c0-8))) = gh
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	dL = *(*int64)(unsafe.Add(a, uint32(c1)+88))
	a6 = int32(uint32(base.I32_wrap_i64(dL))>>1)&255 - 100
	if 16 < uint32(a6) {
		goto a
	}
	c2 = 68
	c3 = int32(1) << (uint(a6) % 32)
	if c3&94176 != 0 {
		a7 = c2
		goto p
	}
	if c3&36864 != 0 {
		goto L
	}
	if a6 != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(dL)>>9)))+15)))
	c5 = 2
	if uint32(c4-c5) < uint32(c5) {
		a7 = c2
		goto p
	}
	switch c4 {
	case 0:
		goto g
	case 1:
		goto L
	default:
		goto a
	}
p:
	fJ = *(*int32)(unsafe.Add(a, uint32(c1+a7)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = fJ
	goto bD
L:
	a7 = 56
	goto p
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8514814
	m.StepsLeft = b - 1
	Fn11038(m, l0, 379, d, 3)
	a = m.M
	b = m.StepsLeft
	bc = 0
	goto i
aq:
	fN = m.G0
	db = 16
	ai = fN - db
	m.G0 = ai
	dM = *(*int64)(unsafe.Add(a, uint32(c)+88))
	a8 = int32(uint32(base.I32_wrap_i64(dM))>>1)&255 - 100
	if uint32(db) < uint32(a8) {
		goto M
	}
	dc = int32(1) << (uint(a8) % 32)
	if dc&94176 != 0 {
		goto N
	}
	if dc&36864 != 0 {
		goto O
	}
	if a8 != 0 {
		goto M
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(dM)>>9)))+15)))
	de = 2
	if uint32(dd-de) < uint32(de) {
		goto N
	}
	switch dd {
	case 0:
		goto bE
	case 1:
		goto O
	default:
	}
M:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	goto ar
bG:
	m.StepsLeft = b - 1
	Fn10874(m, aj, dg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = ai + 16
	goto bF
N:
	fP = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = fP
	if B == 0 {
		goto q
	}
	aj = k
	df = B
	a9 = k << 2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(dg) <= uint32(aj) {
		goto bG
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn7178(m, fQ+a9, ai+12)
	a = m.M
	b = m.StepsLeft
	dh = 1
	di = df - dh
	if di != 0 {
		aj = aj + dh
		df = di
		a9 = a9 + 4
		goto bH
	}
	goto q
O:
	fO = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	Fn7370(m, c, k, B, fO, l0)
	a = m.M
	b = m.StepsLeft
	goto q
bE:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
P:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	bc = dx
	goto i
Q:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f4-16))) = dO
	dx = 1
	goto P
as:
	if k < 0 {
		goto bI
	}
	dN = v | -541165879296
bJ:
	dO = dN
	goto Q
bK:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	dx = ak
	goto P
at:
	ak = 0
	if v == 0 {
		goto bL
	}
	fZ = base.B2i32(uint64(v) < 4294967296)
	if uint64(v) < 4294967296 {
		goto bM
	}
	do = 2
bN:
	dp = 0
	m.StepsLeft = b - 1
	t = Fn5350(m, l0, do, dp, ak)
	a = m.M
	b = m.StepsLeft
	if t == dp {
		dw = ak
		goto bO
	}
	dq = t + 8
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(f1) < 3 {
		goto bP
	}
	dr = f0
bQ:
	*(*uint32)(unsafe.Add(a, uint32(dr))) = uint32(v)
	if uint64(v) < 4294967296 {
		goto bR
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(f3) < 3 {
		goto bS
	}
	ds = f2
bT:
	dt = ds
	du = base.I32_wrap_i64(int64(uint64(v) >> 32))
	dv = t
bU:
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = du
	dw = dv
bO:
	al = dw
R:
	if al == 0 {
		goto bK
	}
	dO = base.I64_extend_i32_u(al) | -493921239040
	goto Q
bL:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1313)))
	if uint32(ak) < uint32(fT) {
		goto bV
	}
	m.StepsLeft = b - 1
	fY = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	s = fY
r:
	if s == 0 {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	dn = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(dn))
	dt = s
	du = dn
	dv = s
	goto bU
bV:
	ba = H + 1424
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	dj = bb + 24
	if !(uint32(dj) <= uint32(fU)) {
		m.StepsLeft = b - 1
		fX = Fn3395(m, l0, 1, 42, 16, ba)
		a = m.M
		b = m.StepsLeft
		s = fX
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dj
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba | dk
	fV = *(*int32)(unsafe.Add(a, uint32(H)+1440))
	dl = fV + dk
	*(*int32)(unsafe.Add(a, uint32(H)+1440)) = dl
	dm = bb + 8
	if dl != 200 {
		s = dm
		goto r
	}
	fW = *(*int32)(unsafe.Add(a, uint32(I)+156))
	*(*int32)(unsafe.Add(a, uint32(H)+1432)) = fW
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = ba
	s = dm
	goto r
bW:
	al = 0
	goto R
bM:
	do = 1
	goto bN
bP:
	dr = dq
	goto bQ
bR:
	al = t
	goto R
bS:
	ds = dq
	goto bT
bI:
	dN = base.I64_reinterpret_f64(base.F64_convert_i32_u(k))
	goto bJ
}
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ce, b, S, cf, n, cg, T, ch, U, V, ci, f, cj, ck, W, X int32
	var Y, cl, Z, aa, ab, ac, cm, ad, ae, o, cn, af, ag, co, cp, ah int32
	var ai, p, aj, j, cq, e, q, r, cr, ak, s, al, cs, ct, cu, am int32
	var cv, cw, cx, an, ao, t, ap, cy, cz, cA, aq, cB, cC, cD, cE, g int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var cF, aH, aI, cG, aJ, cH, u, aK, cI, aL, aM, aN, aO, aP, v, cJ int32
	var cK, aQ, aR, cL, aS, w, cM, aT, cN, cO, h, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, cP, ba, bb, cQ, bc int32
	var cR, x, bd, cS, be, bf, bg, bh, bi, y, cT, cU, bj, bk, cV, bl int32
	var z, cW, bm, cX, d int32
	var cY, cZ, c0, c1, c2, c3, c4, bn, bo, bp, A, i, bq, B, C, D int64
	var c5, E, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, F, bD int64
	var bE, bF, G, bG, bH, bI, H, bJ, bK, bL, I, bM, bN, bO, J, bP int64
	var bQ, bR, K, bS, c6, bT, k, c7, bU, bV, bW, L, bX, bY, bZ, N int64
	var b0, b1, b2, O, b3, b4, b5, P, b6, b7, b8, Q, b9, ca, cb, R int64
	var cc, c8, cd, l, c9 int64
	ce = m.G0
	b = ce - 80
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch S {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	n = 1
	if uint32(l4) <= uint32(n) {
		goto f
	}
	if l4 == 2 {
		goto g
	}
	U = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 735, U, 1)
	a = m.M
	c = m.StepsLeft
	d = U
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
d:
	if l4 == 3 {
		goto h
	}
	c1 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+24)))
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+16)))
	c3 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	c4 = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ck = base.I32_rem_s(f, int32(100))
	if ck != 0 {
		goto i
	}
	W = 15
j:
	if W&f != 0 {
		goto k
	}
	X = 25534708
l:
	Y = 4
	cl = *(*int32)(unsafe.Add(a, uint32(cj<<2+X-Y)))
	Z = f - 1601
	aa = 400
	ab = base.I32_div_s(Z, aa)
	ac = f - 1901
	cm = base.I32_div_s(ac, int32(-100))
	ad = f - 1969
	ae = base.I32_div_s(ad, Y)
	o = 31
	cn = base.I32_rem_s(ac, int32(100))
	bn = c1 + (c2*60000 + c3*3600000 + c4*1000) + base.I64_extend_i32_s(ci+(f*365+cl+ab+cm+ae)+(Z-ab*aa)>>(uint(o)%32)+int32(uint32(cn)>>(uint(o)%32))+(ad-ae<<2)>>(uint(o)%32)-719051)*86400000
	bo = 1000
	bp = base.I64_div_s(bn, bo)
	A = bn - bp*bo
	af = base.I32_wrap_i64(A)
	if A < 0 {
		goto m
	}
	ag = af
n:
	co = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ah = co + cp*1000
	ai = 0
	if ai < ah {
		goto o
	}
	p = ai
p:
	if 999999 <= p {
		goto q
	}
	aj = p
r:
	j = ag*1000000 + aj
	cq = base.B2i32(999999999 < uint32(j))
	i = A>>63 + bp + base.I64_extend_i32_u(cq)
	if 999999999 < uint32(j) {
		goto s
	}
	e = j
t:
	if e < 0 {
		goto u
	}
	bq = i - 86400
	if 1000000000 <= uint32(e) {
		goto v
	}
	q = e
	B = bq
	r = e
	C = i + 86400
b:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(cr+32)))
	if D&-4294967296 == -541165879296 {
		goto w
	}
	m.StepsLeft = c - 1
	ak = Fn8282(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	if ak == 0 {
		goto x
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	cs = base.I32_div_u_s(r, int32(1000000))
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+24))
	m.StepsLeft = c - 1
	m.T0[cu].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, al, base.F64_convert_i64_s(base.I64_extend_i32_u(cs)+B*1000), s, b, b+40, b+76)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s < am {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(cv+32)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	E = c5
	br = base.I64_extend_i32_s(cw+cx) * -1000000
z:
	if E&-4294967296 != -541165879296 {
		goto A
	}
	bs = base.I64_extend32_s(E) * 60000000000
B:
	bt = bs + br
	bu = int64(*(*int32)(unsafe.Add(a, uint32(l3)+32)))
	bv = int64(*(*int32)(unsafe.Add(a, uint32(l3)+28)))
	bw = int64(*(*int32)(unsafe.Add(a, uint32(l3)+24)))
	bx = int64(*(*int32)(unsafe.Add(a, uint32(l3)+20)))
	by = int64(*(*int32)(unsafe.Add(a, uint32(l3)+16)))
	bz = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	if l4 != 1 {
		goto C
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = bu - bt
	bB = 1000
	bC = base.I64_div_s(bA, bB)
	F = bA - bC*bB
	ar = base.I32_wrap_i64(F)
	if F < 0 {
		goto D
	}
	as = ar
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	bD = bC + bv + F>>63
	bE = 1000
	bF = base.I64_div_s(bD, bE)
	G = bD - bF*bE
	at = base.I32_wrap_i64(G)
	if G < 0 {
		goto F
	}
	au = at
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	bG = bF + bw + G>>63
	bH = 1000
	bI = base.I64_div_s(bG, bH)
	H = bG - bI*bH
	av = base.I32_wrap_i64(H)
	if H < 0 {
		goto H
	}
	aw = av
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	bJ = bI + bx + H>>63
	bK = 60
	bL = base.I64_div_s(bJ, bK)
	I = bJ - bL*bK
	ax = base.I32_wrap_i64(I)
	if I < 0 {
		goto J
	}
	ay = ax
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	bM = bL + by + I>>63
	bN = 60
	bO = base.I64_div_s(bM, bN)
	J = bM - bO*bN
	az = base.I32_wrap_i64(J)
	if J < 0 {
		goto L
	}
	aA = az
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bP = bO + bz + J>>63
	bQ = 24
	bR = base.I64_div_s(bP, bQ)
	K = bP - bR*bQ
	aB = base.I32_wrap_i64(K)
	if K < 0 {
		goto N
	}
	aC = aB
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = g - 1969
	aE = base.I32_div_s(aD, int32(4))
	aF = g - 1601
	aG = base.I32_div_s(aF, int32(400))
	cF = base.I32_rem_s(g, int32(100))
	if cF != 0 {
		goto P
	}
	aH = 15
Q:
	if g&aH != 0 {
		goto R
	}
	aI = 25534708
S:
	cG = *(*int32)(unsafe.Add(a, uint32(cE<<2+aI-4)))
	aJ = g - 1901
	cH = base.I32_div_s(aJ, int32(-100))
	u = 31
	aK = 100
	cI = base.I32_rem_s(aJ, aK)
	aL = 2
	bS = 86400000
	c6 = base.I64_div_u_s(base.I64_extend_i32_s(base.I32_wrap_i64(K>>63+bR)+(cD+(aE+(aG+(cG+g*365)+cH))+(aF-aG*400)>>(uint(u)%32)+int32(uint32(cI)>>(uint(u)%32))+(aD-aE<<(uint(aL)%32))>>(uint(u)%32))-719051)*bS+46387767571200000, bS)
	aM = 3
	aN = base.I32_wrap_i64(c6)<<(uint(aL)%32) | aM
	aO = 146097
	aP = base.I32_div_u_s(aN, aO)
	bT = base.I64_extend_i32_u(aN-aP*aO|aM) * 2939745
	v = base.I32_wrap_i64(bT)
	cJ = base.B2i32(3598247879 < uint32(v))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP*aK + base.I32_wrap_i64(int64(uint64(bT)>>32)) + cJ - 1468000
	cK = base.I32_div_u_s(v, int32(11758980))
	aQ = cK*2141 + 132377
	if 3598247879 < uint32(v) {
		goto T
	}
	aR = 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = int32(uint32(aQ)>>16) + aR
	cL = base.I32_div_u_s(aQ&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL + 1
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	w = Fn8284(m, l0, l2, b+40, b)
	a = m.M
	c = m.StepsLeft
	if w == aS {
		d = w
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = cM
	c7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c7
	d = w
	goto a
e:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = cf
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cY
	d = 1
	goto a
f:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = cg
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cZ
	d = n
	goto a
g:
	T = l1 + S<<4 - 16
	ch = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ch
	c0 = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c0
	d = n
	goto a
h:
	V = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 736, V, 1)
	a = m.M
	c = m.StepsLeft
	d = V
	goto a
i:
	W = 3
	goto j
k:
	X = 25534656
	goto l
m:
	ag = af + 1000
	goto n
o:
	p = ah
	goto p
q:
	aj = 999999
	goto r
s:
	e = j - 1000000000
	goto t
u:
	q = e
	B = i - 86401
	r = e + 1000000000
	C = i + 86400
	goto b
v:
	q = e - 1000000000
	B = bq
	r = e
	C = i + 86401
	goto b
c:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	d = 0
	goto a
C:
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	bU = bt + bu
	bV = 1000
	bW = base.I64_div_s(bU, bV)
	L = bU - bW*bV
	aU = base.I32_wrap_i64(L)
	if L < 0 {
		goto V
	}
	aV = aU
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bX = bW + bv + L>>63
	bY = 1000
	bZ = base.I64_div_s(bX, bY)
	N = bX - bZ*bY
	aW = base.I32_wrap_i64(N)
	if N < 0 {
		goto X
	}
	aX = aW
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	b0 = bZ + bw + N>>63
	b1 = 1000
	b2 = base.I64_div_s(b0, b1)
	O = b0 - b2*b1
	aY = base.I32_wrap_i64(O)
	if O < 0 {
		goto Z
	}
	aZ = aY
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	b3 = b2 + bx + O>>63
	b4 = 60
	b5 = base.I64_div_s(b3, b4)
	P = b3 - b5*b4
	a0 = base.I32_wrap_i64(P)
	if P < 0 {
		goto ab
	}
	a1 = a0
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	b6 = b5 + by + P>>63
	b7 = 60
	b8 = base.I64_div_s(b6, b7)
	Q = b6 - b8*b7
	a2 = base.I32_wrap_i64(Q)
	if Q < 0 {
		goto ad
	}
	a3 = a2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	b9 = b8 + bz + Q>>63
	ca = 24
	cb = base.I64_div_s(b9, ca)
	R = b9 - cb*ca
	a4 = base.I32_wrap_i64(R)
	if R < 0 {
		goto af
	}
	a5 = a4
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	a6 = h - 1969
	a7 = base.I32_div_s(a6, int32(4))
	a8 = h - 1601
	a9 = base.I32_div_s(a8, int32(400))
	cP = base.I32_rem_s(h, int32(100))
	if cP != 0 {
		goto ah
	}
	ba = 15
ai:
	if h&ba != 0 {
		goto aj
	}
	bb = 25534708
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(cO<<2+bb-4)))
	bc = h - 1901
	cR = base.I32_div_s(bc, int32(-100))
	x = 31
	bd = 100
	cS = base.I32_rem_s(bc, bd)
	be = 2
	cc = 86400000
	c8 = base.I64_div_u_s(base.I64_extend_i32_s(base.I32_wrap_i64(R>>63+cb)+(cN+(a7+(a9+(cQ+h*365)+cR))+(a8-a9*400)>>(uint(x)%32)+int32(uint32(cS)>>(uint(x)%32))+(a6-a7<<(uint(be)%32))>>(uint(x)%32))-719051)*cc+46387767571200000, cc)
	bf = 3
	bg = base.I32_wrap_i64(c8)<<(uint(be)%32) | bf
	bh = 146097
	bi = base.I32_div_u_s(bg, bh)
	cd = base.I64_extend_i32_u(bg-bi*bh|bf) * 2939745
	y = base.I32_wrap_i64(cd)
	cT = base.B2i32(3598247879 < uint32(y))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bi*bd + base.I32_wrap_i64(int64(uint64(cd)>>32)) + cT - 1468000
	cU = base.I32_div_u_s(y, int32(11758980))
	bj = cU*2141 + 132377
	if 3598247879 < uint32(y) {
		goto al
	}
	bk = 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = int32(uint32(bj)>>16) + bk
	cV = base.I32_div_u_s(bj&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cV + 1
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	z = Fn8284(m, l0, l2, b+40, b)
	a = m.M
	c = m.StepsLeft
	if z == bl {
		d = z
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bm = b + cW<<4 - 16
	c9 = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = c9
	cX = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = cX
	d = z
	goto a
an:
	if aq == 7 {
		goto c
	}
	aT = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, aT, 1)
	a = m.M
	c = m.StepsLeft
	d = aT
	goto a
A:
	m.StepsLeft = c - 1
	ao = Fn8282(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	if ao == 0 {
		goto ao
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	cy = base.I32_div_s(q, int32(1000000))
	cz = *(*int32)(unsafe.Add(a, uint32(ap)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+24))
	m.StepsLeft = c - 1
	m.T0[cA].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, ap, base.F64_convert_i64_s(base.I64_extend_i32_s(cy)+C*1000), t, b, b+40, b+76)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t < aq {
		goto an
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = base.I64_extend_i32_s(cB+cC) * 1000000
	goto B
y:
	if am == 7 {
		goto c
	}
	an = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, an, 1)
	a = m.M
	c = m.StepsLeft
	d = an
	goto a
w:
	E = D
	br = base.I64_extend32_s(D) * -60000000000
	goto z
x:
	d = 0
	goto a
ao:
	d = 0
	goto a
D:
	as = ar + 1000
	goto E
F:
	au = at + 1000
	goto G
H:
	aw = av + 1000
	goto I
J:
	ay = ax + 60
	goto K
L:
	aA = az + 60
	goto M
N:
	aC = aB + 24
	goto O
P:
	aH = 3
	goto Q
R:
	aI = 25534656
	goto S
T:
	aR = -11
	goto U
V:
	aV = aU + 1000
	goto W
X:
	aX = aW + 1000
	goto Y
Z:
	aZ = aY + 1000
	goto aa
ab:
	a1 = a0 + 60
	goto ac
ad:
	a3 = a2 + 60
	goto ae
af:
	a5 = a4 + 24
	goto ag
ah:
	ba = 3
	goto ai
aj:
	bb = 25534656
	goto ak
al:
	bk = -11
	goto am
}
func Fn8515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a3, b, aa, ab, a4, n, a5, a6, ac, ad, z, ae, A, af, ag, a7 int32
	var ah, ai, a8, a9, j, aj, h, o, k, p, ba, q, r, bb, ak, bc int32
	var B, C, al, am, D, an, ao, ap, bd, be, aq, E, bf, s, bg, F int32
	var G, bh, ar, as, bi, bj, bk, bl, at, bm, t, bn, H, bo, i, u int32
	var bp, bq, br, au, bs, av, bt, bu, f, I, bv, d, bw, aw, ax, ay int32
	var az, aA, aB, aC, bx, by, v, w, g, bz, e, bA, aD, bB, aE, bC int32
	var aF, bD, aG, J, bE, bF, K, bG, aH, aI, bH, bI, bJ, bK, bL, aJ int32
	var bM, aK, bN, aL, bO, aM, bP, bQ, aN, L, x, bR, N, bS, O, P int32
	var aO, Q, R, S, y, aP, T, U, V, aQ, aR, bT, bU, bV, bW, bX int32
	var W, X, bY, l, Y, aS, Z, aT, bZ, aU, b0, aV, b1, aW, b2, aX int32
	var b3, aY int32
	var b4, b5, b6, aZ, a0, a1, a2, b7, b8, b9, ca, cb, cc, cd, ce int64
	_ = br
	a3 = m.G0
	b = a3 - 400
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aa {
		goto d
	}
	if l0 == 0 {
		goto v
	}
	A = l0
	af = aa
	ag = 1
w:
	m.StepsLeft = c - 1
	a7 = Fn1018(m, A)
	a = m.M
	c = m.StepsLeft
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40
	ai = b + 29
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ah)
	if ag != 0 {
		goto x
	}
	j = ai
	aj = af
y:
	if 0 < aj {
		goto c
	}
	if j == 0 {
		goto z
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = h
	o = 40
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(h)
	k = b + 321
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = o
	p = b + 265
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = p
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 209
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 153
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	m.StepsLeft = c - 1
	ba = Fn1018(m, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = j
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(q)
	r = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+396)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 312
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = b + 144
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = b5
	m.StepsLeft = c - 1
	Fn8631(m, b, b+104, b+76, b+388, b+376, b+140, l2)
	a = m.M
	c = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < bb {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if 0 < ak {
		goto A
	}
B:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ap == 4 {
		goto C
	}
	if ap < 9 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if bZ == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aU == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, aU)
	a = m.M
	c = m.StepsLeft
k:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if b0 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aV == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, aV)
	a = m.M
	c = m.StepsLeft
l:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if b1 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aW == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
m:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if b2 == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aX == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
c:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if b3 == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aY == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
d:
	m.G0 = b + 400
	m.StepsLeft = c
	return
v:
	ab = *(*int32)(unsafe.Add(a, _consts[54]))
	if ab == 0 {
		goto D
	}
	n = ab
E:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	switch a5 {
	case 0:
		z = 8637602
		goto e
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	m.StepsLeft = c - 1
	a4 = Fn8475(m, b+312)
	a = m.M
	c = m.StepsLeft
	n = a4
	goto E
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = z
	af = ae
	ag = base.B2i32(ae <= 0)
	goto w
F:
	z = n + 19
	goto e
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if ac != 0 {
		goto H
	}
	ad = 8637602
I:
	z = ad
	goto e
H:
	ad = ac
	goto I
x:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = A
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	m.StepsLeft = c - 1
	Fn8640(m, b+8, b+256, 1, l2)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = a8
	aj = a9
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.StepsLeft = c - 1
	bi = Fn1018(m, as)
	a = m.M
	c = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bj <= 0 {
		goto J
	}
	t = 0
K:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bn {
		goto a
	}
	H = b + 104
	bo = m.G0
	i = bo - 16
	m.G0 = i
	if j != 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, _consts[54]))
	if au == 0 {
		goto M
	}
	av = au
N:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(H))) = 25543456
	m.StepsLeft = c - 1
	Fn8478(m, b+108, av+4)
	a = m.M
	c = m.StepsLeft
O:
	m.G0 = i + 16
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if bu == 0 {
		goto P
	}
	f = b + 76
	I = b + 104
	bv = m.G0
	d = bv - 80
	m.G0 = d
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bw {
		goto Q
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	switch ax {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto n
	default:
	}
T:
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	B = 0
	C = bc
	al = ak
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if am == 45 {
		D = 0
		goto o
	}
	if am == 95 {
		D = 0
		goto o
	}
	if B == 8 {
		goto U
	}
	D = B + 1
o:
	an = 1
	ao = al - an
	if ao != 0 {
		B = D
		C = C + an
		al = ao
		goto V
	}
	goto B
C:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bd != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if be == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aq == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = E
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(bf)
	s = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if k == s {
		goto W
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	F = k
	G = s
q:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = G
	bh = *(*int32)(unsafe.Add(a, uint32(b)+364))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bh
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ar)
	goto j
W:
	if E != 0 {
		base.MemoryCopy(m, p, k, E)
		F = s
		G = p
		goto q
	}
	F = s
	G = p
	goto q
J:
	bk = *(*int32)(unsafe.Add(a, _consts[55]))
	if bk == 0 {
		goto X
	}
	at = *(*int32)(unsafe.Add(a, _consts[56]))
	if at <= 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = at
r:
	bm = *(*int32)(unsafe.Add(a, _consts[57]))
	t = bm
	goto K
X:
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
	m.StepsLeft = c - 1
	Fn8520(m, l2)
	a = m.M
	c = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[56])) = bl
	goto r
L:
	u = 0
	m.StepsLeft = c - 1
	bp = Fn8485(m, H, 8637602, u, u, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	m.StepsLeft = c - 1
	bq = Fn1018(m, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bq
	b6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = b6
	m.StepsLeft = c - 1
	br = Fn8479(m, bp, i, u)
	a = m.M
	c = m.StepsLeft
	goto O
M:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = c - 1
	bs = Fn8475(m, i+8)
	a = m.M
	c = m.StepsLeft
	av = bs
	goto N
f:
	X = b + 104
	*(*int32)(unsafe.Add(a, uint32(X))) = 25543456
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if bY != 2 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if l == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = 0
	if base.B2i32(Y == aS)|base.B2i32(Y == 25542640) == aS {
		goto Y
	}
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = 0
	if base.B2i32(Z == aT)|base.B2i32(Z == 25542640) == aT {
		goto aa
	}
ab:
	if l == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
g:
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto f
b:
	m.G0 = d + 80
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bS <= 0 {
		goto ac
	}
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if base.B2i32(W == 0)|base.B2i32(W == 25542640) != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto f
Q:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = aZ
	aw = 8637602
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(f))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = aZ
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	m.StepsLeft = c - 1
	bR = Fn1018(m, x)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bR
	cc = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d))) = ce
	m.StepsLeft = c - 1
	Fn8535(m, f, d+16, d+8, d, 7, l2)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if base.B2i32(N == 0)|base.B2i32(N == 25542640) != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
	goto b
ae:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aN
	L = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	x = L
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bQ
	ca = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = cb
	goto b
af:
	aL = b + 109
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aL
	m.StepsLeft = c - 1
	bO = Fn1018(m, aL)
	a = m.M
	c = m.StepsLeft
	aM = b + 121
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bO
	m.StepsLeft = c - 1
	bP = Fn1018(m, aM)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bP
	x = b + 127
	goto h
ag:
	aJ = b + 109
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aJ
	m.StepsLeft = c - 1
	bM = Fn1018(m, aJ)
	a = m.M
	c = m.StepsLeft
	aK = b + 113
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bM
	m.StepsLeft = c - 1
	bN = Fn1018(m, aK)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bN
	x = b + 118
	goto h
n:
	az = b + 109
	if ax != 2 {
		goto ah
	}
	aA = b + 127
	aB = b + 121
	aC = *(*int32)(unsafe.Add(a, uint32(I)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if bx == 0 {
		v = aA
		w = aB
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if by == 0 {
	}
	v = aA
	w = aB
s:
	g = d + 52
	bz = m.G0
	e = bz - 48
	m.G0 = e
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bA {
		goto ai
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = c - 1
	aE = Fn8593(m, bB, az)
	a = m.M
	c = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = c - 1
	aF = Fn8593(m, bC, v)
	a = m.M
	c = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bD {
		goto aj
	}
	if aE != 0 {
		goto ak
	}
	J = az
al:
	m.StepsLeft = c - 1
	bE = Fn1018(m, J)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	m.StepsLeft = c - 1
	bF = Fn1018(m, w)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	if aF != 0 {
		goto am
	}
	K = v
an:
	m.StepsLeft = c - 1
	bG = Fn1018(m, K)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	b7 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e))) = b9
	m.StepsLeft = c - 1
	Fn8525(m, g, t, e+16, e+8, e, l2)
	a = m.M
	c = m.StepsLeft
t:
	m.G0 = e + 48
	aH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bH != 0 {
		goto i
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bI != 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK != 0 {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	switch bL {
	case 0:
		goto ae
	case 1:
		goto ag
	case 2:
		goto af
	default:
		goto T
	}
S:
	goto n
R:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = a0
	ay = 8637602
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f))) = 8522472
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = a0
	goto b
ah:
	v = b + 118
	w = b + 113
	goto s
ai:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = a1
	aD = 8637602
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(g))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = a1
	goto t
aj:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = a2
	aG = 8637602
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(g))) = 8522472
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = a2
	goto t
ak:
	J = aE
	goto al
am:
	K = aF
	goto an
ac:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if base.B2i32(P == 0)|base.B2i32(P != aO) != 0 {
		T = P
		U = aO
		goto u
	}
	Q = O + 1
	R = 8522473
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if y == 0 {
		T = y
		U = S
		goto u
	}
	aP = 1
	if y == S {
		Q = Q + aP
		R = R + aP
		goto ao
	}
	T = y
	U = S
u:
	if T-U != 0 {
		goto ap
	}
	V = 8637602
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	bT = Fn1018(m, V)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	bU = Fn1018(m, aQ)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	bV = Fn1018(m, aR)
	a = m.M
	c = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.StepsLeft = c - 1
	Fn8516(m, V, bT, aQ, bU, aR, bV, bW, bX, as, bi, l1, l2)
	a = m.M
	c = m.StepsLeft
	goto ad
ap:
	V = O
	goto aq
Y:
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
	goto ab
}
func Fn8552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ag, J, ah, ai, aj, l, n, o, x, i, g, ak, al, K, am int32
	var an, p, y, ao, z, L, h, ap, N, aq, ar, as, q, A, at, B int32
	var c, au, av, O, aw, ax, r, C, ay, P, Q, d, az, R, aA, aB int32
	var aC, s, D, aD, S, t, e, aE, aF, T, aG, aH, u, E, aI, U int32
	var V, f, aJ, W, aK, aL, aM, v, F, aN, X, Y, Z, G, aO, aa int32
	var aP, aQ, H, ab, ac, aR, ad, aS, aT, I, ae, aU, aV, aW, k, af int32
	var j int32
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	if uint32(l0) <= 55295 {
		goto u
	}
	if uint32(l0) <= 65535 {
		goto v
	}
	if 1114111 < uint32(l0) {
		l = 3596
		goto d
	}
	if 919551 < uint32(l0) {
		l = 13540
		goto d
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[37]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+ai<<1)+uint32(_consts[38]))))
	l = l0&31 + aj<<2
d:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[38]))))
	if n&8 == 0 {
		goto w
	}
	o = int32(uint32(n)>>3) & 8190
	x = o + 25593970
	i = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))))
	if i&16384 != 0 {
		goto x
	}
	if i&128 == 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i&127)+uint32(_consts[40]))))
	Z = 2
	if i&256 != 0 {
		goto y
	}
	G = x + Y<<1
z:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	aa = aO & 15
	if aa == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + 2
	m.StepsLeft = b
	return aa
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25593894
	m.StepsLeft = b
	return 3
b:
	m.StepsLeft = b
	return j
c:
	if l0 == k {
		goto A
	}
	af = w
B:
	j = af ^ k
	goto b
u:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[38]))))
	l = l0&31 + ag<<2
	goto d
v:
	if uint32(l0) < 56320 {
		goto C
	}
	J = 0
D:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+J)+uint32(_consts[38]))))
	l = l0&31 + ah<<2
	goto d
C:
	J = 640
	goto D
w:
	if n&2 == 0 {
		k = l0
		goto c
	}
	k = l0 + base.I32_extend16_s(n)>>7
	goto c
a:
	H = 0
	if base.B2i32(n&2 == H)|base.B2i32(i&16 == H) == H {
		goto E
	}
	if i&1 == 0 {
		k = l0
		goto c
	}
	if i&256 == 0 {
		goto F
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))))
	k = aV<<16 | aW
	goto c
n:
	if l0 != 931 {
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn8553(m, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn8553(m, l1, l2, -1)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto a
	}
	m.StepsLeft = b
	return 962
x:
	if l4 != 3 {
		goto o
	}
	if l0 <= 295 {
		goto G
	}
	switch l0 - 296 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 7:
		goto a
	case 6:
		goto p
	case 8:
	default:
		goto n
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25592320
	m.StepsLeft = b
	return 2
o:
	if base.B2i32(l0 != 304)|base.B2i32(l4 != 2) == 0 {
		goto I
	}
	if base.B2i32(l0 != 775)|base.B2i32(l4 != 2) != 0 {
		goto q
	}
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, -1)
	a = m.M
	b = m.StepsLeft
	if c < 0 {
		goto a
	}
	if c == 73 {
		j = w
		goto b
	}
	if 55296 <= uint32(c) {
		goto J
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[38]))))
	r = c&31 + ax<<2
e:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[38]))))
	if C&8 != 0 {
		goto K
	}
	P = C & 96
L:
	if P != 96 {
		goto a
	}
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 0
	m.StepsLeft = b - 1
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, Q)
	a = m.M
	b = m.StepsLeft
	if d < Q {
		goto q
	}
	if d == 73 {
		goto N
	}
	if uint32(d) <= 55295 {
		goto O
	}
	if uint32(d) <= 65535 {
		goto P
	}
	if 1114111 < uint32(d) {
		s = 3596
		goto f
	}
	if 919551 < uint32(d) {
		s = 13540
		goto f
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[37]))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+aB<<1)+uint32(_consts[38]))))
	s = d&31 + aC<<2
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[38]))))
	if D&8 == 0 {
		goto Q
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8190)+uint32(_consts[39]))))
	S = int32(uint32(aD)>>7) & 96
R:
	if S == 96 {
		goto M
	}
q:
	if base.B2i32(l0 != 73)|base.B2i32(l4 != 2) != 0 {
		goto r
	}
	t = 305
	if l1 == 0 {
		j = t
		goto b
	}
	m.StepsLeft = b - 1
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	if e < 0 {
		j = t
		goto b
	}
	if e == 775 {
		goto a
	}
	if 55296 <= uint32(e) {
		goto S
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[38]))))
	u = e&31 + aH<<2
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[38]))))
	if E&8 != 0 {
		goto T
	}
	U = E & 96
U:
	if U != 96 {
		j = t
		goto b
	}
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 0
	m.StepsLeft = b - 1
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, V)
	a = m.M
	b = m.StepsLeft
	if f < V {
		j = t
		goto b
	}
	if f == 775 {
		goto r
	}
	if uint32(f) <= 55295 {
		goto W
	}
	if uint32(f) <= 65535 {
		goto X
	}
	if 1114111 < uint32(f) {
		v = 3596
		goto h
	}
	if 919551 < uint32(f) {
		v = 13540
		goto h
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[37]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+aL<<1)+uint32(_consts[38]))))
	v = f&31 + aM<<2
h:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[38]))))
	if F&8 == 0 {
		goto Y
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(F)>>3)&8190)+uint32(_consts[39]))))
	X = int32(uint32(aN)>>7) & 96
Z:
	if X == 96 {
		goto V
	}
	j = t
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25593888
	m.StepsLeft = b
	return 3
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25593882
	m.StepsLeft = b
	return 3
p:
	if l1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	if g < 0 {
		goto i
	}
	if 55296 <= uint32(g) {
		goto aa
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[38]))))
	p = g&31 + an<<2
j:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[38]))))
	if y&8 != 0 {
		goto ab
	}
	z = y & 96
ac:
	if z == 64 {
		goto t
	}
	if z != 96 {
		goto i
	}
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	m.StepsLeft = b - 1
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, L)
	a = m.M
	b = m.StepsLeft
	if h < L {
		goto i
	}
	if uint32(h) <= 55295 {
		goto ae
	}
	if uint32(h) <= 65535 {
		goto af
	}
	if 1114111 < uint32(h) {
		q = 3596
		goto k
	}
	if 919551 < uint32(h) {
		q = 13540
		goto k
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[37]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+ar<<1)+uint32(_consts[38]))))
	q = h&31 + as<<2
k:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[38]))))
	if A&8 == 0 {
		goto ag
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8190)+uint32(_consts[39]))))
	B = int32(uint32(at)>>7) & 96
ah:
	if B == 96 {
		goto ad
	}
	if B == 64 {
		goto t
	}
i:
	if l0 == 205 {
		goto m
	}
	if l0 != 296 {
		goto o
	}
	goto l
G:
	if uint32(l0-73) < 2 {
		goto p
	}
	switch l0 - 204 {
	case 0:
		goto s
	case 1:
		goto m
	default:
		goto a
	}
t:
	switch l0 - 73 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	switch l0 - 204 {
	case 0:
		goto s
	case 1:
		goto m
	default:
	}
	switch l0 - 296 {
	case 0:
		goto l
	default:
		j = w
		goto b
	case 6:
		goto ak
	}
aa:
	if 65536 <= uint32(g) {
		goto al
	}
	if uint32(g) < 56320 {
		goto am
	}
	K = 0
an:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+K)+uint32(_consts[38]))))
	p = g&31 + am<<2
	goto j
al:
	if 1114111 < uint32(g) {
		p = 3596
		goto j
	}
	if 919551 < uint32(g) {
		p = 13540
		goto j
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[37]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+ak<<1)+uint32(_consts[38]))))
	p = g&31 + al<<2
	goto j
am:
	K = 640
	goto an
ab:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(y)>>3)&8190)+uint32(_consts[39]))))
	z = int32(uint32(ao)>>7) & 96
	goto ac
ae:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[38]))))
	q = h&31 + ap<<2
	goto k
af:
	if uint32(h) < 56320 {
		goto ao
	}
	N = 0
ap:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+N)+uint32(_consts[38]))))
	q = h&31 + aq<<2
	goto k
ao:
	N = 640
	goto ap
ag:
	B = A & 96
	goto ah
ak:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25593876
	m.StepsLeft = b
	return 2
aj:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25593872
	m.StepsLeft = b
	return 2
ai:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25592320
	m.StepsLeft = b
	return 2
I:
	m.StepsLeft = b
	return 105
J:
	if 65536 <= uint32(c) {
		goto aq
	}
	if uint32(c) < 56320 {
		goto ar
	}
	O = 0
as:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+O)+uint32(_consts[38]))))
	r = c&31 + aw<<2
	goto e
aq:
	if 1114111 < uint32(c) {
		r = 3596
		goto e
	}
	if 919551 < uint32(c) {
		r = 13540
		goto e
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[37]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+au<<1)+uint32(_consts[38]))))
	r = c&31 + av<<2
	goto e
ar:
	O = 640
	goto as
K:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&8190)+uint32(_consts[39]))))
	P = int32(uint32(ay)>>7) & 96
	goto L
N:
	m.StepsLeft = b
	return 0
O:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[38]))))
	s = d&31 + az<<2
	goto f
P:
	if uint32(d) < 56320 {
		goto at
	}
	R = 0
au:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+R)+uint32(_consts[38]))))
	s = d&31 + aA<<2
	goto f
at:
	R = 640
	goto au
Q:
	S = D & 96
	goto R
r:
	if l0 != 304 {
		goto n
	}
	goto H
S:
	if 65536 <= uint32(e) {
		goto av
	}
	if uint32(e) < 56320 {
		goto aw
	}
	T = 0
ax:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+T)+uint32(_consts[38]))))
	u = e&31 + aG<<2
	goto g
av:
	if 1114111 < uint32(e) {
		u = 3596
		goto g
	}
	if 919551 < uint32(e) {
		u = 13540
		goto g
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[37]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+aE<<1)+uint32(_consts[38]))))
	u = e&31 + aF<<2
	goto g
aw:
	T = 640
	goto ax
T:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8190)+uint32(_consts[39]))))
	U = int32(uint32(aI)>>7) & 96
	goto U
W:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[38]))))
	v = f&31 + aJ<<2
	goto h
X:
	if uint32(f) < 56320 {
		goto ay
	}
	W = 0
az:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+W)+uint32(_consts[38]))))
	v = f&31 + aK<<2
	goto h
ay:
	W = 640
	goto az
Y:
	X = F & 96
	goto Z
y:
	G = x + Y<<(uint(Z)%32) + Z
	goto z
E:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[40]))))
	ac = 0
	if i&256 == ac {
		goto aA
	}
	ad = x + ab<<2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	I = aS<<16 | aT
aB:
	if i&1024 != 0 {
		goto aC
	}
	ae = I
aD:
	m.StepsLeft = b
	return l0 + ae
aA:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(x+ab<<1))))
	I = aR
	goto aB
aC:
	ae = ac - I
	goto aD
F:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))))
	k = aU
	goto c
A:
	af = -1
	goto B
}
func Fn9276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, c, aj, be, ak, t, al, am, an, bf, ao, ap, k, r, bg, F int32
	var p, bh, L, N, aq, ar, as, at, G, au, av, aw, ax, n, ay, bi int32
	var O, P, bj, u, az, H, Q, R, aA, S, T, aB, bk, bl, aC, aD int32
	var aE, v, aF, U, bm, aG, bn, bo, q, f, aH, aI, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, h, V, aJ, aK int32
	var aL, w, x, bF, aM, y, aN, bG, bH, bI, W, bJ, I, s, bK, X int32
	var z, aO, aP, Y, aQ, aR, Z, g, aS, aT, A, bL, bM, bN, d, bO int32
	var aa, bP, bQ, bR, aU, aV, aW, aX, aY, B, o, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, l, aZ, b8, ab, ac int32
	var b9, C, a0, J, ad, ae, a1, af, ag, a2, ca, cb, a3, a4, a5, D int32
	var i, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, a6, K, a7, j, a8, a9, E, cs, ct, cu, e, cv, ah, cw, cx int32
	var cy, ai, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, ba, cJ, bb, cK int32
	var bc int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do int64
	_, _, _, _, _, _, _ = bn, bG, bL, bM, cs, ct, cC
	bd = m.G0
	c = bd - 352
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	if 0 < aj {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 25837860
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+292)) = uint16(be)
	ak = 25870780
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ak
	t = c + 220
	al = 0
	am = 65
	base.MemoryFill(m, t, al, am)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25870744
	base.MemoryFill(m, c+84, al, am)
	if l2 != 0 {
		goto p
	}
	an = l1
q:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn9282(m, c+12, an, bf, c+152)
	a = m.M
	b = m.StepsLeft
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+292)))
	if ao&1 != 0 {
		goto r
	}
	ap = ao & 30
s:
	*(*uint16)(unsafe.Add(a, uint32(c)+292)) = uint16(ap)
	m.StepsLeft = b - 1
	k = Fn9285(m, c+116, c+288)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(c)+292)))
	if F < 0 {
		goto t
	}
	p = F >> 5
u:
	if p == 0 {
		q = r
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if F&2 != 0 {
		goto v
	}
	L = bh
w:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if 26 <= uint32((N-65)&65535) {
		goto x
	}
	aq = -65
y:
	ar = 2
	as = *(*int32)(unsafe.Add(a, uint32(r+aq<<(uint(ar)%32)+N<<(uint(ar)%32)+4)))
	if as == 0 {
		q = r
		goto d
	}
	at = 0
	if at < p {
		goto z
	}
	G = at
A:
	au = 31
	av = 1
	aw = F & av
	ax = L + p>>(uint(au)%32)&p<<(uint(av)%32)
	n = as
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	if ay&1 != 0 {
		v = aw
		goto e
	}
	if aw != 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+20))
	O = base.I32_extend16_s(ay)
	if O&2 != 0 {
		goto C
	}
	P = bi
D:
	if P == 0 {
		v = int32(uint32(p) >> (uint(au) % 32))
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if O < 0 {
		goto E
	}
	u = O >> 5
F:
	az = 0
	if az < u {
		goto G
	}
	H = az
H:
	Q = base.B2i32(G == H)
	if G < H {
		goto I
	}
	R = H
J:
	if R == 0 {
		v = Q
		goto e
	}
	aA = P + u>>31&u<<1
	if ax == aA {
		v = Q
		goto e
	}
	S = aA
	T = ax
	aB = R + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if bk != bl {
		goto k
	}
	aC = 2
	aD = 1
	aE = aB - aD
	if aD < aE {
		S = S + aC
		T = T + aC
		aB = aE
		goto K
	}
	v = Q
e:
	if v != 0 {
		goto L
	}
k:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+140))
	if aF != 0 {
		n = aF
		goto B
	}
	q = r
d:
	f = c + 152
	aH = c + 8
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+116)))
	if bp != 0 {
		h = aI
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+117)))
	if bq != 0 {
		h = 1
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+118)))
	if br != 0 {
		h = 2
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+119)))
	if bs != 0 {
		h = 3
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	if bt != 0 {
		h = 4
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+121)))
	if bu != 0 {
		h = 5
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+122)))
	if bv != 0 {
		h = 6
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+123)))
	if bw != 0 {
		h = 7
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if bx != 0 {
		h = 8
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+125)))
	if by != 0 {
		h = 9
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+126)))
	if bz != 0 {
		h = 10
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+127)))
	if bA != 0 {
		h = 11
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	if bB != 0 {
		h = 12
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+129)))
	if bC != 0 {
		h = 13
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+130)))
	if bD != 0 {
		h = 14
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+131)))
	if bE == 0 {
		goto M
	}
	h = 15
b:
	V = int32(*(*int8)(unsafe.Add(a, uint32(c+252+h))))
	if uint32(V-65) < 26 {
		aJ = -65
		goto l
	}
	if uint32(V-97) <= 25 {
		aJ = -71
		goto l
	}
	y = 0
h:
	if y != 0 {
		goto N
	}
	W = q
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(c)+292)))
	if I < 0 {
		goto P
	}
	s = I >> 5
Q:
	if s != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65567
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+292)))
	if cH&4 == 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ba = cI - 4
	cJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = cK - 4
	if bc == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 352
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aj
	goto f
p:
	an = l2
	goto q
r:
	ap = 2
	goto s
t:
	p = bg
	goto u
v:
	L = k + 6
	goto w
x:
	if 25 < uint32((N-97)&65535) {
		q = r
		goto d
	}
	aq = -71
	goto y
z:
	G = p
	goto A
L:
	U = 0
	if base.B2i32(l3 == U)&base.B2i32(l2 != U) == U {
		goto T
	}
U:
	aG = 0
	m.StepsLeft = b - 1
	bn = Fn8750(m, l4, n+72, aG)
	a = m.M
	b = m.StepsLeft
	if l3 == aG {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = bo
	goto d
C:
	P = n + 10
	goto D
E:
	u = bj
	goto F
G:
	H = u
	goto H
I:
	R = G
	goto J
T:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+136)))
	if bm != 0 {
		q = r
		goto d
	}
	goto U
M:
	y = 0
	goto h
l:
	aK = 2
	aL = *(*int32)(unsafe.Add(a, uint32(q+aJ<<(uint(aK)%32)+V&65535<<(uint(aK)%32)+4)))
	if aL != 0 {
		goto V
	}
W:
	y = 0
	goto h
V:
	cL = *(*int64)(unsafe.Add(a, uint32(f)+68))
	w = aL
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+68))
	cM = *(*int64)(unsafe.Add(a, uint32(x)+68))
	cN = *(*int64)(unsafe.Add(a, uint32(x+76)))
	cO = *(*int64)(unsafe.Add(a, uint32(c+228)))
	if cM^cL|(cN^cO) != 0 {
		goto m
	}
	cP = *(*int64)(unsafe.Add(a, uint32(x)+84))
	cQ = *(*int64)(unsafe.Add(a, uint32(f)+84))
	cR = *(*int64)(unsafe.Add(a, uint32(x+92)))
	cS = *(*int64)(unsafe.Add(a, uint32(c+244)))
	if cP^cQ|(cR^cS) != 0 {
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+136)))
	if bF != 0 {
		goto Y
	}
Z:
	y = w + 72
	goto h
m:
	aM = *(*int32)(unsafe.Add(a, uint32(w)+140))
	if aM != 0 {
		w = aM
		goto X
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	goto Z
N:
	aN = 0
	m.StepsLeft = b - 1
	bG = Fn8750(m, l4, y, aN)
	a = m.M
	b = m.StepsLeft
	if l3 == aN {
		goto c
	}
	if l2 != 0 {
		goto aa
	}
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = bI
	goto O
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bH != 0 {
		goto c
	}
	goto ab
n:
	aP = 0
	Y = base.B2i32(l2 != aP)
	aQ = W + 4
	aR = 2
	Z = *(*int32)(unsafe.Add(a, uint32(aQ+aO<<(uint(aR)%32)+z<<(uint(aR)%32))))
	if Z == aP {
		goto ac
	}
	aV = 1
	aW = I & aV
	aX = X + s>>31&s<<(uint(aV)%32)
	aY = 0
	if aY < s {
		goto ad
	}
	B = aY
ae:
	o = c + 156
	bS = *(*int32)(unsafe.Add(a, uint32(c)+216))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+212))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+208))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+204))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+196))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+192))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	l = Z
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	if aZ&1 != 0 {
		D = aW
		goto g
	}
	if aW != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ab = base.I32_extend16_s(aZ)
	if ab&2 != 0 {
		goto ag
	}
	ac = b8
ah:
	if ac == 0 {
		D = base.B2i32(B == 0)
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ab < 0 {
		goto ai
	}
	C = ab >> 5
aj:
	a0 = 0
	if a0 < C {
		goto ak
	}
	J = a0
al:
	ad = base.B2i32(B == J)
	if B < J {
		goto am
	}
	ae = J
an:
	if ae == 0 {
		D = ad
		goto g
	}
	a1 = ac + C>>31&C<<1
	if aX == a1 {
		D = ad
		goto g
	}
	af = aX
	ag = a1
	a2 = ae + 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ca != cb {
		goto a
	}
	a3 = 2
	a4 = 1
	a5 = a2 - a4
	if a4 < a5 {
		af = af + a3
		ag = ag + a3
		a2 = a5
		goto ao
	}
	D = ad
g:
	if D == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)+68))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cc != b7 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd != b6 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ce != b5 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cf != b4 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cg != b3 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ch != b2 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if ci != b1 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if cj != b0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ck != bZ {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if cl != bY {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if cm != bX {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if cn != bW {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if co != bV {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if cp != bU {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if cq != bT {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if cr == bS {
		goto ap
	}
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+140))
	if a6 != 0 {
		l = a6
		goto af
	}
	K = Z
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+140))
	if a7 != 0 {
		K = a7
		goto aq
	}
	m.StepsLeft = b - 1
	j = Fn1061(m, 144)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto ar
	}
	a8 = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(a8)
	a9 = 25837860
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(j))) = 25870796
	E = 0
	m.StepsLeft = b - 1
	cs = Fn8750(m, j+4, k, E)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(j)+76)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = E
	m.StepsLeft = b - 1
	ct = Fn8750(m, j+72, l1, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = E
	cu = *(*int32)(unsafe.Add(a, uint32(l5)))
	if E < cu {
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto as
	}
at:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ah != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = e
	if e == 0 {
		goto aw
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cy {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+136)) = uint8(Y)
	ai = *(*int32)(unsafe.Add(a, uint32(K)+140))
	if ai != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(K)+140)) = j
	goto c
P:
	s = bJ
	goto Q
R:
	bK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if I&2 != 0 {
		goto az
	}
	X = bK
aA:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	if uint32((z-65)&65535) < 26 {
		aO = -65
		goto n
	}
	if uint32((z-97)&65535) < 26 {
		aO = -71
		goto n
	}
	goto S
az:
	X = k + 6
	goto aA
j:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
ac:
	m.StepsLeft = b - 1
	g = Fn1061(m, 144)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto aB
	}
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(aS)
	aT = 25837860
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(g))) = 25870796
	A = 0
	m.StepsLeft = b - 1
	bL = Fn8750(m, g+4, k, A)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(g)+76)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = A
	m.StepsLeft = b - 1
	bM = Fn8750(m, g+72, l1, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = A
	bN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if A < bN {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto aC
	}
aD:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aa != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = d
	if d == 0 {
		goto aG
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bR {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+136)) = uint8(Y)
	aU = aQ + z<<2
	if 97 <= uint32(z) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aU-260))) = g
	goto c
aB:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25870780
	cT = *(*int64)(unsafe.Add(a, uint32(c)+156))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+172))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(c)+180))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(c)+188))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(c)+196))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+204))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+212))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+244))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+236))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+252))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+260))
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+268))
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+276))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = c8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+284)))
	*(*uint8)(unsafe.Add(a, uint32(d)+132)) = uint8(bO)
	goto aD
aE:
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, aa)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto j
aH:
	*(*int32)(unsafe.Add(a, uint32(aU-284))) = g
	goto c
ad:
	B = s
	goto ae
i:
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
ap:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+212)))
	if cB == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cC = Fn8750(m, l+72, l1, 0)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l)+136)) = uint8(Y)
	goto c
ag:
	ac = l + 10
	goto ah
ai:
	C = b9
	goto aj
ak:
	J = C
	goto al
am:
	ae = B
	goto an
ar:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25870780
	c9 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = da
	db = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = de
	df = *(*int64)(unsafe.Add(a, uint32(o)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(o)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(c)+244))
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(c)+236))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(c)+252))
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(c)+260))
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(c)+268))
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(c)+276))
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = do
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+284)))
	*(*uint8)(unsafe.Add(a, uint32(e)+132)) = uint8(cv)
	goto at
au:
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.StepsLeft = b - 1
	m.T0[cx].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto i
ax:
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	goto ay
}
func Fn9937(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, cp, c, cq, cr, aH, aI, h, cs, p, x, ct, f, aJ, U, aK int32
	var V, aL, cu, W, k, y, cv, cw, aM, X, aN, Y, cx, cy, aO, aP int32
	var aQ, cz, aR, cA, Z, aa, aS, aT, q, cB, aU, aV, aW, cC, aX, cD int32
	var aY, aZ, cE, cF, cG, a0, cH, a1, cI, a2, cJ, cK, a3, cL, a4, cM int32
	var a5, cN, r, z, cO, g, a6, ab, a7, ac, a8, cP, ad, l, A, cQ int32
	var cR, a9, ae, ba, af, cS, cT, bb, bc, bd, cU, be, cV, ag, ah, bf int32
	var bg, s, cW, bh, bi, bj, cX, bk, cY, bl, bm, cZ, c0, c1, bn, c2 int32
	var bo, c3, bp, c4, c5, bq, c6, br, c7, bs, bt, bu, c8, i, c9, bv int32
	var bw, da, bx, db, dc, dd, n, de, ai, df, t, by, dg, bz, bA, bB int32
	var B, bC, C, u, aj, dh, bD, di, dj, dk, bE, dl, D, I, E, dm int32
	var ak, bF, bG, j, bH, dn, bI, do, bJ, dp, bK, bL, bM, al, bN, dq int32
	var bO, dr, d, ds, bP, F, dt, bQ, am, J, K, an, bR, ao, L, N int32
	var bS, du, O, bT, dv, dw, dx, dy, P, bU, dz, dA, bV, bW, Q, dB int32
	var v, dC, bX, bY, dD, bZ, ap, b0, dE, dF, b1, b2, dG, dH, dI, dJ int32
	var dK, dL, aq, dM, dN, dO, b3, dP, dQ, G, dR, ar, b4, dS, dT, dU int32
	var b5, dV, dW, as, at, dX, dY, au, dZ, d0, av, d1, d2, aw, d3, d4 int32
	var d5, b6, d6, e, b7, d7, d8, d9, ea, R, b8, w, eb, b9, ca, S int32
	var H, cb, ec, T, ax, ed, ee, ef, eg, ay, eh, o, az, ei, ej, ek int32
	var aA, el, em, cc, aB, en, eo, ep, eq, cd, er, ce, es, cf, et, eu int32
	var cg, ev, ch, ew, ci, ex, ey, cj, ez, ck, eA, cl int32
	var eB, cm, aC, cn, aD float64
	var eC, eD, eE, eF, eG, aE, eH, eI, eJ, eK, eL, aF, co int64
	_, _, _, _, _, _ = cE, cZ, da, dt, dU, eb
	aG = 0
	cp = m.G0
	c = cp - 272
	m.G0 = c
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG < cq {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9922(m, l0)
	a = m.M
	b = m.StepsLeft
	cr = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(cr)
	aH = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aH
	aI = 0
	m.StepsLeft = b - 1
	h = Fn8750(m, c+208, l0+4, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25891962
	cs = 168
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 6
	p = c + 144
	x = c + 80
	ct = m.G0
	f = ct + -64
	m.G0 = f
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	aK = U >> 5
	if U < aI {
		goto w
	}
	V = aK
x:
	aL = 0
	cu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if W < aL {
		goto y
	}
	k = W >> 5
z:
	y = V + k
	if base.B2i32(V < aL) != base.B2i32(y < k) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	if y == 2147483647 {
		goto f
	}
	if y <= 28 {
		goto B
	}
	if 2147483636 < uint32(y) {
		goto f
	}
	aM = (y<<1 + 23) & -16
	m.StepsLeft = b - 1
	X = Fn1061(m, aM)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto f
	}
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aN
	Y = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X + Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32(aM-Y) >> (uint(aN) % 32))
n:
	if k == 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if W&2 != 0 {
		goto D
	}
	aO = cy
E:
	aP = 0
	if aP < k {
		goto F
	}
	aQ = aP
G:
	m.StepsLeft = b - 1
	cz = Fn8749(m, f, aO, k>>31&k, aQ)
	a = m.M
	b = m.StepsLeft
	aR = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Z = cz
	aa = aR
	aS = cA
	aT = aR >> 5
H:
	if aa < 0 {
		goto I
	}
	q = aT
J:
	if q != 0 {
		goto K
	}
	aX = Z
L:
	cD = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(cD)
	aY = 25837860
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	aZ = 0
	m.StepsLeft = b - 1
	cE = Fn8750(m, p, aX, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cF&4 == aZ {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a0 = cG - 4
	cH = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cH - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = cI - 4
	if a2 == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = f - -64
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cJ&4 == 0 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	a3 = cK - 4
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+96))
	a5 = cM - 4
	if a5 == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25891962
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25891974
	cN = 168
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 6
	r = c + 80
	z = c + 16
	cO = m.G0
	g = cO + -64
	m.G0 = g
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	a7 = ab >> 5
	if ab < 0 {
		goto M
	}
	ac = a7
N:
	a8 = 0
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ad < a8 {
		goto O
	}
	l = ad >> 5
P:
	A = ac + l
	if base.B2i32(ac < a8) != base.B2i32(A < l) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	if A == 2147483647 {
		goto h
	}
	if A <= 28 {
		goto R
	}
	if 2147483636 < uint32(A) {
		goto h
	}
	a9 = (A<<1 + 23) & -16
	m.StepsLeft = b - 1
	ae = Fn1061(m, a9)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto h
	}
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	af = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ae + af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = int32(uint32(a9-af) >> (uint(ba) % 32))
o:
	if l == 0 {
		goto S
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad&2 != 0 {
		goto T
	}
	bb = cT
U:
	bc = 0
	if bc < l {
		goto V
	}
	bd = bc
W:
	m.StepsLeft = b - 1
	cU = Fn8749(m, g, bb, l>>31&l, bd)
	a = m.M
	b = m.StepsLeft
	be = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ag = cU
	ah = be
	bf = cV
	bg = be >> 5
X:
	if ah < 0 {
		goto Y
	}
	s = bg
Z:
	if s != 0 {
		goto aa
	}
	bk = ag
ab:
	cY = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(cY)
	bl = 25837860
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	bm = 0
	m.StepsLeft = b - 1
	cZ = Fn8750(m, r, bk, bm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if c0&4 == bm {
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = c1 - 4
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = c2 - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	if bo != 0 {
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bp = c3 - 4
	if bp == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = g - -64
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if c4&4 == 0 {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = c5 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = c7 - 4
	if bs == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25891974
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.StepsLeft = b - 1
	i = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto ac
	}
	c9 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(i))) = 25908572
	if bu != 0 {
		goto ad
	}
	bv = c + 144
ae:
	bw = 0
	m.StepsLeft = b - 1
	da = Fn8750(m, i+4, bv, bw)
	a = m.M
	b = m.StepsLeft
	bx = 1000
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = bu * bx
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = c8 * bx
	*(*int32)(unsafe.Add(a, uint32(i))) = 25908624
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = i
	db = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	n = base.I32_extend16_s(db + (dc + dd))
	if n <= bw {
		goto j
	}
	de = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(de)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if df != 0 {
		goto af
	}
	t = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(t)
	if t == n {
		goto j
	}
	by = t + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(t+ai))))
	if dg == 0 {
		t = by
		goto ag
	}
	bz = 65535
	bA = t
	bB = base.B2i32(n&bz == (by-1)&bz)
ah:
	if bB != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	B = Fn1061(m, n<<3)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto a
	}
	bC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+88)))
	if 0 < bC {
		goto ai
	}
	bV = bA
	bW = ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	Q = base.I32_extend16_s(bV)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bW+Q))))
	m.StepsLeft = b - 1
	v = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto ak
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(dC+dB<<2)))
	bY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	if Q < bY {
		goto al
	}
	ap = base.I32_extend16_s(Q - bY)
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if ap < b0 {
		goto am
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b1 = dF + base.I32_extend16_s(ap-b0)<<3
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(b1))))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(b1+4))))
	aF = eK<<32 | eL
p:
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = base.F64_mul(base.F64_convert_i64_s(aF), float64(1000))
	*(*int32)(unsafe.Add(a, uint32(v))) = 25908952
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	dG = *(*int32)(unsafe.Add(a, uint32(b2)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	m.StepsLeft = b - 1
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	m.StepsLeft = b - 1
	dL = m.T0[dK].(func(*base.Module, int32) int32)(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = dL
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aq == 0 {
		goto b
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aC
	dM = *(*int32)(unsafe.Add(a, uint32(aq)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+36))
	m.StepsLeft = b - 1
	dO = m.T0[dN].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dP = *(*int32)(unsafe.Add(a, uint32(b3)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+48))
	m.StepsLeft = b - 1
	G = m.T0[dQ].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = G
	if dO != 0 {
		goto an
	}
	if G == 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b6 = 0
	m.StepsLeft = b - 1
	d6 = Fn8750(m, h, d5+4, b6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn1061(m, 344)
	a = m.M
	b = m.StepsLeft
	if e == b6 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+32))
	m.StepsLeft = b - 1
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	b = m.StepsLeft
	ea = m.G0
	R = ea - 16
	m.G0 = R
	b8 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25908572
	w = 0
	m.StepsLeft = b - 1
	eb = Fn8750(m, e+4, d6, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = d9
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = b8
	*(*int32)(unsafe.Add(a, uint32(e))) = 25908728
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = w
	b9 = 1
	ca = R + 12
	S = *(*int32)(unsafe.Add(a, uint32(e)+84))
	H = e + 88
	if base.B2i32(S == 25542640)|base.B2i32(S == w)|base.B2i32(S == H) == w {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = H
	base.MemoryCopy(m, H, c+8, int32(8))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = b9
	cb = 0
	m.StepsLeft = b - 1
	Fn8607(m, H, b9, 8, 5165, cb, 1, ca)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(ca)))
	if ec <= cb {
		goto aq
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if base.B2i32(T == 25542640)|base.B2i32(T == 0)|base.B2i32(T == H) != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
aq:
	m.G0 = R + 16
	ax = e
	aD = aC
q:
	if n <= 0 {
		goto as
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee+n-1))))
	eg = *(*int32)(unsafe.Add(a, uint32(ed+ef<<2)))
	ay = eg
at:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	o = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = 25908952
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = o
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = aD
	if ay != 0 {
		goto av
	}
	az = eh
aw:
	ei = *(*int32)(unsafe.Add(a, uint32(az)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	m.StepsLeft = b - 1
	ek = m.T0[ej].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aA != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ek
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if aB != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(cc)+20)) = ax
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if ep&4 == 0 {
		goto k
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cd = eq - 4
	er = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = er - 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if ce != 0 {
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cf = es - 4
	if cf == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if et&4 == 0 {
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+160))
	cg = eu - 4
	ev = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = ev - 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+160))
	ci = ew - 4
	if ci == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if ex&4 == 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cj = ey - 4
	ez = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = ez - 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if ck != 0 {
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cl = eA - 4
	if cl == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 272
	m.StepsLeft = b
	return
w:
	V = aJ
	goto x
y:
	k = cu
	goto z
A:
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	goto d
f:
	cx = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cx)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto n
B:
	cw = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cw)
	goto n
C:
	Z = f
	aa = U
	aS = aJ
	aT = aK
	goto H
D:
	aO = h + 6
	goto E
F:
	aQ = k
	goto G
I:
	q = aS
	goto J
K:
	cB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aa&2 != 0 {
		goto aB
	}
	aU = cB
aC:
	aV = 0
	if aV < q {
		goto aD
	}
	aW = aV
aE:
	m.StepsLeft = b - 1
	cC = Fn8749(m, Z, aU, q>>31&q, aW)
	a = m.M
	b = m.StepsLeft
	aX = cC
	goto L
aB:
	aU = c + 86
	goto aC
aD:
	aW = q
	goto aE
M:
	ac = a6
	goto N
O:
	l = cP
	goto P
Q:
	cQ = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	goto e
h:
	cS = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cS)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto o
R:
	cR = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cR)
	goto o
S:
	ag = g
	ah = ab
	bf = a6
	bg = a7
	goto X
T:
	bb = h + 6
	goto U
V:
	bd = l
	goto W
Y:
	s = bf
	goto Z
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ah&2 != 0 {
		goto aF
	}
	bh = cW
aG:
	bi = 0
	if bi < s {
		goto aH
	}
	bj = bi
aI:
	m.StepsLeft = b - 1
	cX = Fn8749(m, ag, bh, s>>31&s, bj)
	a = m.M
	b = m.StepsLeft
	bk = cX
	goto ab
aF:
	bh = c + 22
	goto aG
aH:
	bj = s
	goto aI
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn9922(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto a
ad:
	bv = c + 80
	goto ae
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn9922(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto b
af:
	bA = aG
	bB = 0
	goto ah
ai:
	C = 0
	u = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	if n <= aj {
		P = u
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	eB = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	D = aj
	I = dh + aj<<3
	E = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(D+dl))))
	if C != dm {
		j = E
		goto s
	}
	if D < bD {
		goto aM
	}
	ak = base.I32_extend16_s(D - bD)
	if ak < bE {
		goto aN
	}
	bF = dk + base.I32_extend16_s(ak-bE)<<3
	eF = int64(*(*uint32)(unsafe.Add(a, uint32(bF))))
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(bF+4))))
	aE = eF<<32 | eG
t:
	cm = base.F64_mul(base.F64_convert_i64_s(aE), float64(1000))
	if base.F64_le(cm, eB) != 0 {
		goto aO
	}
	bG = di
aP:
	if bG != 0 {
		j = E
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(B+E<<3))) = cm
	j = E + 1
s:
	bH = D + 1
	if n != bH {
		D = bH
		I = I + 8
		E = j
		goto aL
	}
	if j <= 0 {
		P = u
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bI = dn + C<<3
	do = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dp != 0 {
		goto m
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(u)
	if u&65535 == 0 {
		goto aQ
	}
	bK = base.I32_extend16_s(u)
	m.StepsLeft = b - 1
	bL = Fn1061(m, bK<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bL
	if bL == 0 {
		goto aJ
	}
	if bK <= 0 {
		goto m
	}
	bM = 0
	al = bM
	bN = bM
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(dq+al))) = 0
	bO = bN + 1
	dr = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if bO < dr {
		al = al + 4
		bN = bO
		goto aR
	}
m:
	m.StepsLeft = b - 1
	d = Fn1061(m, 344)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto aS
	}
aT:
	bT = C << 2
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(bT+dv))) = d
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+bT)))
	if dx == 0 {
		goto a
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	P = dy
r:
	bU = C + 1
	if bU < base.I32_extend16_s(P) {
		C = bU
		u = P
		goto aK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+128)))
	bV = dA
	bW = dz
	goto aj
aM:
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(I+4))))
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	aE = eC | eD<<32
	goto t
aN:
	eE = int64(*(*int32)(unsafe.Add(a, uint32(dj+ak<<2))))
	aE = eE
	goto t
aO:
	bG = 0
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 25542640
	goto m
aS:
	ds = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(ds)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = 25908572
	if bJ != 0 {
		goto aU
	}
	bP = c + 144
aV:
	F = 0
	m.StepsLeft = b - 1
	dt = Fn8750(m, d+4, bP, F)
	a = m.M
	b = m.StepsLeft
	bQ = 1000
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bJ * bQ
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = do * bQ
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 25908728
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	am = c + 16
	J = *(*int32)(unsafe.Add(a, uint32(d)+84))
	K = d + 88
	if base.B2i32(J == 25542640)|base.B2i32(J == F)|base.B2i32(J == K) == F {
		goto aW
	}
aX:
	if 33 <= j {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = K
	L = K
	N = j << 3
u:
	if N != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = j
	bS = 0
	m.StepsLeft = b - 1
	Fn8607(m, L, j, 8, 5165, bS, 1, am)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if du <= bS {
		goto a1
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if base.B2i32(O == 25542640)|base.B2i32(O == 0)|base.B2i32(O == K) != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
a1:
	goto aT
aU:
	bP = c + 80
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	an = j << 3
	if an == 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	ao = Fn1061(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ao
	if ao != 0 {
		L = ao
		N = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 7
	goto v
a2:
	bR = 25542640
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bR
	L = bR
	N = 0
	goto u
aZ:
	base.MemoryCopy(m, L, B, N)
	goto a0
al:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bZ = dD + Q<<3
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(bZ+4))))
	aF = eH<<32 | eI
	goto p
am:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eJ = int64(*(*int32)(unsafe.Add(a, uint32(dE+ap<<2))))
	aF = eJ
	goto p
an:
	if G == 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+116)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(G)+92)) = dR
	co = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25908952
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = co
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	dS = *(*int32)(unsafe.Add(a, uint32(b4)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+56))
	m.StepsLeft = b - 1
	dU = m.T0[dT].(func(*base.Module, int32, float64, int32, int32) int32)(m, b4, aC, ar, c+16)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(b5)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	m.StepsLeft = b - 1
	as = m.T0[dW].(func(*base.Module, int32) int32)(m, b5)
	a = m.M
	b = m.StepsLeft
	if as == ar {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25908952
	cn = *(*float64)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if av != 0 {
		goto a4
	}
a5:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aw == 0 {
		ax = as
		aD = cn
		goto q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	m.StepsLeft = b - 1
	m.T0[d4].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = as
	aD = cn
	goto q
a3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn9922(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25908952
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if at != 0 {
		goto a6
	}
a7:
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if au == 0 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(au)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	goto b
a6:
	dX = *(*int32)(unsafe.Add(a, uint32(at)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	m.StepsLeft = b - 1
	m.T0[dY].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	goto a7
a4:
	d1 = *(*int32)(unsafe.Add(a, uint32(av)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32))(m, av)
	a = m.M
	b = m.StepsLeft
	goto a5
ao:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto ap
as:
	ay = 0
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto a
av:
	az = ay
	goto aw
ax:
	el = *(*int32)(unsafe.Add(a, uint32(aA)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+4))
	m.StepsLeft = b - 1
	m.T0[em].(func(*base.Module, int32))(m, aA)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	en = *(*int32)(unsafe.Add(a, uint32(aB)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+4))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	goto aA
}
func Fn10057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ae, aE, k, af, ag, ah, ai, aj, aF, ak, aG, b, aH, aI, s, I int32
	var j, C, aJ, al, l, o, aK, am, aL, an, aM, D, ao, aN, J, K int32
	var aO, y, L, ap, N, aq, aP, n, f, g, p, e, t, u, aQ, aR int32
	var q, r, c, aS, h, i, O, aT, E, ar, aU, P, Q, aV, z, R int32
	var as, S, at, aW, aX, au, aY, F, av, aZ, T, U, a0, A, V, aw int32
	var W, ax, a1, a2, ay, a3, G, az, a4, X, Y, a5, B, Z, aA, aa int32
	var aB, a6, v, w, H, a7, a8, a9, ba, ab, bb, bc, bd, ac, be, bf int32
	var bg, bh, bi, aC, aD int32
	var bj, x, ad, bk int64
	ae = 0
	aE = m.G0
	k = aE - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	m.StepsLeft = d - 1
	af = Fn8492(m)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	if af != 0 {
		goto i
	}
	ag = ae
j:
	m.StepsLeft = d - 1
	Fn8478(m, l0+8, af+ag+4)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	ah = Fn8492(m)
	a = m.M
	d = m.StepsLeft
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	if ah != 0 {
		goto k
	}
	aj = ai
l:
	m.StepsLeft = d - 1
	Fn8478(m, l0+44, ah+aj+4)
	a = m.M
	d = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 6294967296
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+76)) = uint8(aF)
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = 256
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25895188
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aG <= ak {
		goto m
	}
n:
	if l1 == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = d - 1
	m.T0[aI].(func(*base.Module, int32))(m, l1)
	a = m.M
	d = m.StepsLeft
a:
	m.G0 = k + 32
	m.StepsLeft = d
	return l0
i:
	ag = 648
	goto j
k:
	aj = 648
	goto l
o:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	I = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(I)
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 377962889304
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25882852
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 5789784
	C = k + 28
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	m.StepsLeft = d - 1
	aJ = Fn1018(m, C)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aJ
	bj = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bj
	al = 8
	m.StepsLeft = d - 1
	Fn9512(m, b+20, k+al)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(s)
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+660)) = uint16(l)
	o = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+596)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+532)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+184)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	m.StepsLeft = d - 1
	Fn9834(m, b+al)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+860)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = -2
	aK = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+828)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+790)) = uint8(I)
	*(*uint16)(unsafe.Add(a, uint32(b)+788)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = j
	am = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = am
	*(*uint8)(unsafe.Add(a, uint32(b)+778)) = uint8(I)
	*(*uint16)(unsafe.Add(a, uint32(b)+776)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = am
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	*(*uint16)(unsafe.Add(a, uint32(b)+916)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+908)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+880)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = x
	aL = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+852)) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(b)+904)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = 25543456
	*(*uint8)(unsafe.Add(a, uint32(b)+940)) = uint8(j)
	an = b + 936
	aM = m.G0
	D = aM - 32
	m.G0 = D
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	if ao == 0 {
		goto p
	}
	J = ao
q:
	if an == J {
		goto r
	}
	K = b + 940
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aO != 2 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if y == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ap = 0
	if base.B2i32(L == ap)|base.B2i32(L == 25542640) == ap {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aq = 0
	if base.B2i32(N == aq)|base.B2i32(N == 25542640) == aq {
		goto u
	}
v:
	if y == 25542640 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn1062(m, y)
	a = m.M
	d = m.StepsLeft
b:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aP)
	m.StepsLeft = d - 1
	Fn8478(m, K, J+4)
	a = m.M
	d = m.StepsLeft
r:
	m.G0 = D + 32
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ad
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1266)) = uint8(n)
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1204)) = uint16(f)
	g = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+1140)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+1076)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = g
	p = 25886168
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = p
	e = b + 1268
	*(*uint8)(unsafe.Add(a, uint32(e)+2116)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(e)+2114)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+2052)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+2048)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1988)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1984)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1924)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1920)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1860)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1856)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+1852)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+1850)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+1788)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1784)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1724)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1720)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1660)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1656)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1596)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1592)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+1588)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+1586)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+1524)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1520)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1460)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1456)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1396)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1392)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1332)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1328)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+1324)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+1322)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+1260)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1256)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1196)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1192)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1132)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1128)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+1068)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+1064)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+1060)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+1058)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+996)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+992)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+932)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+928)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+868)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+864)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+804)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+800)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+796)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+794)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+732)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+728)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+668)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+664)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+604)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+600)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+540)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+536)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+530)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+468)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+464)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+404)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+400)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+340)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+276)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+266)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+204)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+140)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+76)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = g
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = 25886224
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3400)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+3392)) = uint8(t)
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = u
	aQ = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+3414)) = uint8(aQ)
	*(*uint16)(unsafe.Add(a, uint32(b)+3412)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+3408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 377962889304
	*(*int32)(unsafe.Add(a, uint32(b)+3404)) = 25882852
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 5789784
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	m.StepsLeft = d - 1
	aR = Fn1018(m, C)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aR
	bk = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(k))) = bk
	m.StepsLeft = d - 1
	Fn9512(m, b+3404, k)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uint8(t)
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4044)) = uint16(q)
	r = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+4040)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+3980)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+3916)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+3912)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+3852)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+3848)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3832)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(b)+3768)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+3764)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3756)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(b)+3696)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+3632)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+3628)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+3568)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+3504)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+3428)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+3424)) = u
	m.StepsLeft = d - 1
	Fn9834(m, b+3392)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = uint8(u)
	if l1 == u {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bd <= 0 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = d - 1
	m.T0[bh].(func(*base.Module, int32))(m, l1)
	a = m.M
	d = m.StepsLeft
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bi <= 0 {
		goto a
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aC == 0 {
		goto h
	}
	m.StepsLeft = d - 1
	aD = Fn10058(m, aC)
	a = m.M
	d = m.StepsLeft
	if aD == 25542640 {
		goto h
	}
	m.StepsLeft = d - 1
	Fn1062(m, aD)
	a = m.M
	d = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto a
m:
	m.StepsLeft = d - 1
	b = Fn1061(m, 4144)
	a = m.M
	d = m.StepsLeft
	if b != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = 0
	m.StepsLeft = d - 1
	aN = Fn8475(m, D+28)
	a = m.M
	d = m.StepsLeft
	J = aN
	goto q
s:
	m.StepsLeft = d - 1
	Fn1062(m, L)
	a = m.M
	d = m.StepsLeft
	goto t
u:
	m.StepsLeft = d - 1
	Fn1062(m, N)
	a = m.M
	d = m.StepsLeft
	goto v
w:
	m.StepsLeft = d - 1
	c = Fn1061(m, 2436)
	a = m.M
	d = m.StepsLeft
	if c != 0 {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ba {
		goto g
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ab != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = c
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto g
y:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1932)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+1928)) = 25543456
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1864)) = uint16(h)
	i = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+1860)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1800)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1796)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1736)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1732)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1672)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1668)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1608)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1544)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1540)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1480)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1476)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1416)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1412)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1352)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1348)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1288)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1284)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1224)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1220)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1160)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1156)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1096)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1092)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+1032)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+1028)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+968)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+964)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+904)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+840)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+836)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+776)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+712)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+708)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+648)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+520)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+456)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+392)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 25871480
	O = c + 1928
	aT = m.G0
	E = aT - 32
	m.G0 = E
	ar = *(*int32)(unsafe.Add(a, _consts[54]))
	if ar == 0 {
		goto C
	}
	P = ar
D:
	if O == P {
		goto E
	}
	Q = c + 1932
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aV != 2 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if z == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(z)+8))
	as = 0
	if base.B2i32(R == as)|base.B2i32(R == 25542640) == as {
		goto F
	}
G:
	S = *(*int32)(unsafe.Add(a, uint32(z)+4))
	at = 0
	if base.B2i32(S == at)|base.B2i32(S == 25542640) == at {
		goto H
	}
I:
	if z == 25542640 {
		goto d
	}
	m.StepsLeft = d - 1
	Fn1062(m, z)
	a = m.M
	d = m.StepsLeft
d:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aW)
	m.StepsLeft = d - 1
	Fn8478(m, Q, P+4)
	a = m.M
	d = m.StepsLeft
E:
	m.G0 = E + 32
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1968)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+1964)) = 25543456
	au = c + 1964
	aY = m.G0
	F = aY - 32
	m.G0 = F
	av = *(*int32)(unsafe.Add(a, _consts[54]))
	if av == 0 {
		goto J
	}
	T = av
K:
	if au == T {
		goto L
	}
	U = c + 1968
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a0 != 2 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if A == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aw = 0
	if base.B2i32(V == aw)|base.B2i32(V == 25542640) == aw {
		goto M
	}
N:
	W = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ax = 0
	if base.B2i32(W == ax)|base.B2i32(W == 25542640) == ax {
		goto O
	}
P:
	if A == 25542640 {
		goto e
	}
	m.StepsLeft = d - 1
	Fn1062(m, A)
	a = m.M
	d = m.StepsLeft
e:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(a1)
	m.StepsLeft = d - 1
	Fn8478(m, U, T+4)
	a = m.M
	d = m.StepsLeft
L:
	m.G0 = F + 32
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2004)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+2000)) = 25543456
	ay = c + 2000
	a3 = m.G0
	G = a3 - 32
	m.G0 = G
	az = *(*int32)(unsafe.Add(a, _consts[54]))
	if az == 0 {
		goto Q
	}
	X = az
R:
	if ay == X {
		goto S
	}
	Y = c + 2004
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a5 != 2 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	if B == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aA = 0
	if base.B2i32(Z == aA)|base.B2i32(Z == 25542640) == aA {
		goto T
	}
U:
	aa = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aB = 0
	if base.B2i32(aa == aB)|base.B2i32(aa == 25542640) == aB {
		goto V
	}
W:
	if B == 25542640 {
		goto f
	}
	m.StepsLeft = d - 1
	Fn1062(m, B)
	a = m.M
	d = m.StepsLeft
f:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a6)
	m.StepsLeft = d - 1
	Fn8478(m, Y, X+4)
	a = m.M
	d = m.StepsLeft
S:
	m.G0 = G + 32
	*(*int64)(unsafe.Add(a, uint32(c)+2426)) = 0
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+2364)) = uint16(v)
	w = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+2360)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+2300)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+2296)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+2236)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+2232)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+2172)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+2168)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+2108)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+2104)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+2044)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+2040)) = w
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+2036)) = H
	*(*uint8)(unsafe.Add(a, uint32(c)+2434)) = uint8(H)
	m.StepsLeft = d - 1
	Fn9307(m, c, O, l2, 1, H)
	a = m.M
	d = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a7 <= H {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = d - 1
	m.T0[a9].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 0
	m.StepsLeft = d - 1
	aU = Fn8475(m, E+28)
	a = m.M
	d = m.StepsLeft
	P = aU
	goto D
F:
	m.StepsLeft = d - 1
	Fn1062(m, R)
	a = m.M
	d = m.StepsLeft
	goto G
H:
	m.StepsLeft = d - 1
	Fn1062(m, S)
	a = m.M
	d = m.StepsLeft
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = 0
	m.StepsLeft = d - 1
	aZ = Fn8475(m, F+28)
	a = m.M
	d = m.StepsLeft
	T = aZ
	goto K
M:
	m.StepsLeft = d - 1
	Fn1062(m, V)
	a = m.M
	d = m.StepsLeft
	goto N
O:
	m.StepsLeft = d - 1
	Fn1062(m, W)
	a = m.M
	d = m.StepsLeft
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = 0
	m.StepsLeft = d - 1
	a4 = Fn8475(m, G+28)
	a = m.M
	d = m.StepsLeft
	X = a4
	goto R
T:
	m.StepsLeft = d - 1
	Fn1062(m, Z)
	a = m.M
	d = m.StepsLeft
	goto U
V:
	m.StepsLeft = d - 1
	Fn1062(m, aa)
	a = m.M
	d = m.StepsLeft
	goto W
A:
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = d - 1
	m.T0[bc].(func(*base.Module, int32))(m, ab)
	a = m.M
	d = m.StepsLeft
	goto B
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ac != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = l1
	goto c
X:
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = d - 1
	m.T0[bf].(func(*base.Module, int32))(m, ac)
	a = m.M
	d = m.StepsLeft
	goto Y
}
func Fn10216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ef, d, eg, eh, bw, ei, bx, by, K, aB, S, bz, e, ej, i, bA int32
	var n, ek, B, T, aC, r, bB, aD, U, bC, bD, bE, bF, aE, el, em int32
	var en, bG, bH, bI, aF, bJ, aG, bK, eo, V, g, bL, bM, bN, bO, aH int32
	var bP, bQ, bR, bS, aI, bT, bU, bV, bW, bX, aJ, C, bY, W, ep, eq int32
	var bZ, aK, b0, L, s, X, b1, er, b2, b3, t, aL, b4, Y, b5, b6 int32
	var z, aM, aN, aO, Z, b7, es, b8, et, eu, ev, aa, b9, ca, cb, cc int32
	var cd, u, ew, ex, ce, ey, aP, cf, cg, o, aQ, aR, ez, ab, eA, eB int32
	var ch, ac, eC, eD, eE, k, N, D, O, aS, ci, ad, f, cj, ck, j int32
	var eF, E, ae, aT, v, cl, aU, af, cm, cn, co, cp, aV, eG, eH, eI int32
	var cq, cr, cs, aW, ct, aX, cu, eJ, ag, h, cv, cw, cx, cy, aY, cz int32
	var cA, cB, cC, aZ, cD, cE, cF, cG, cH, a0, F, cI, ah, eK, eL, cJ int32
	var a1, cK, P, w, ai, cL, eM, cM, cN, x, a2, cO, aj, cP, cQ, A int32
	var a3, a4, a5, ak, cR, eN, cS, eO, eP, eQ, al, cT, cU, cV, cW, cX int32
	var y, eR, eS, cY, eT, a6, cZ, c0, p, a7, a8, eU, am, eV, eW, c1 int32
	var an, eX, eY, eZ, l, Q, G, a9, c2, c3, ao, e0, c4, c5, ap, c6 int32
	var aq, c7, ba, c8, c9, da, db, H, dc, dd, de, bb, ar, df, bc, bd int32
	var dg, as, dh, di, q, e1, e2, e3, e4, e5, e6, e7, e8, e9, dj, at int32
	var fa, fb, dk, fc, dl, fd, dm, fe, be, dn, do, ff, bf, au, dp, bg int32
	var dq, av, dr, fg, ds, bh, bi, bj, dt, du, dv, dw, dx, aw, bk, fh int32
	var fi, dy, fj, dz, fk, dA, dB, dC, fl, dD, bl, ax, ay, dE, dF, bm int32
	var bn, dG, dH, dI, I, dJ, fm, dK, dL, dM, dN, dO, fn, c, dP, dQ int32
	var dR, dS, dT, dU, az, fo, dV, fp, J, dW, bo, fq, dX, fr, R, dY int32
	var fs, dZ, ft, fu, d0, fv, d1, bp, bq, fw, d2, fx, br, fy, aA, fz int32
	var bs, fA, d3, fB, d4, fC, fD, bt, d5, d6, bu, d7, fE, fF, fG, fH int32
	var fI, d8, fJ, d9, fK, ea, fL, fM, eb, fN, ec, fO, ed int32
	var bv int64
	var fP, ee float64
	_, _, _, _, _ = eh, ek, eF, fz, fA
	ef = m.G0
	d = ef - 160
	m.G0 = d
	eg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eg {
		goto c
	}
	m.StepsLeft = b - 1
	eh = Fn8750(m, l0+16, l2, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bw = Fn10220(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bw
	if bw != 0 {
		goto S
	}
	bx = 0
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bx
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if by&1 != 0 {
		goto c
	}
	K = l0 + 22
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = base.I32_extend16_s(by)
	bz = S & 2
	if bz != 0 {
		goto U
	}
	e = aB
V:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S < 0 {
		goto W
	}
	i = S >> 5
X:
	bA = i & (i>>31 ^ -1)
	if bA < i {
		goto Y
	}
	n = i
Z:
	ek = 25896698
	if base.B2i32(e == 0)|base.B2i32(n < -1) != 0 {
		goto a
	}
	if n&-1 < 0 {
		goto aa
	}
	aG = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = aG + 2
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+uint32(_consts[63]))))
	if eo != 0 {
		aG = bK
		goto ab
	}
	V = (bK - 2) >> 1
	if V == 0 {
		N = e
		goto i
	}
	g = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	if base.B2i32(g&-2048 == 55296)|base.B2i32(V != 1) == 0 {
		goto ac
	}
	t = V << 1
	if n < 0 {
		goto ad
	}
	if n < V {
		goto a
	}
	cf = n << 1
	if cf == t-2 {
		goto a
	}
	cg = e + cf
	o = e
	aQ = e + t
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = o + 2
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ez != g {
		goto p
	}
	if t != 2 {
		goto af
	}
	ac = aR
ag:
	if base.B2i32(g&64512 != 56320)|base.B2i32(e == o) == 0 {
		goto ah
	}
ai:
	if ac == cg {
		k = o
		goto d
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(ac-2))))
	if eD&-1024 != 55296 {
		k = o
		goto d
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if eE&64512 != 56320 {
		k = o
		goto d
	}
p:
	if aR != cg-t+2 {
		o = aR
		aQ = aQ + 2
		goto ae
	}
a:
	k = 0
d:
	D = k
m:
	if D == 0 {
		goto c
	}
	O = (D - e) >> 1
	if O < 0 {
		goto c
	}
	if O < i {
		goto aj
	}
	aS = i
ak:
	ci = 0
	if ci <= i {
		goto al
	}
	ad = ci
am:
	f = e + ad<<1
	cj = i - aS
	ck = i - ad
	if cj < ck {
		goto an
	}
	j = ck
ao:
	eF = 25896704
	if base.B2i32(f == 0)|base.B2i32(j < -1) != 0 {
		goto b
	}
	if j&-1 < 0 {
		goto ap
	}
	aX = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = aX + 2
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+uint32(_consts[64]))))
	if eJ != 0 {
		aX = cu
		goto aq
	}
	ag = (cu - 2) >> 1
	if ag == 0 {
		Q = f
		goto j
	}
	h = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	if base.B2i32(h&-2048 == 55296)|base.B2i32(ag != 1) == 0 {
		goto ar
	}
	x = ag << 1
	if j < 0 {
		goto as
	}
	if j < ag {
		goto b
	}
	cZ = j << 1
	if cZ == x-2 {
		goto b
	}
	c0 = f + cZ
	p = f
	a7 = f + x
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = p + 2
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if eU != h {
		goto q
	}
	if x != 2 {
		goto au
	}
	an = a8
av:
	if base.B2i32(h&64512 != 56320)|base.B2i32(f == p) == 0 {
		goto aw
	}
ax:
	if an == c0 {
		l = p
		goto e
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(an-2))))
	if eY&-1024 != 55296 {
		l = p
		goto e
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if eZ&64512 != 56320 {
		l = p
		goto e
	}
q:
	if a8 != c0-x+2 {
		p = a8
		a7 = a7 + 2
		goto at
	}
b:
	l = 0
e:
	G = l
n:
	if G != 0 {
		goto ay
	}
	a9 = -1
az:
	if a9 < 0 {
		goto c
	}
	if j <= 0 {
		goto z
	}
	c2 = 1
	c3 = j << (uint(c2) % 32)
	ao = ad << (uint(c2) % 32)
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+e))))
	if e0 != 44 {
		goto aB
	}
	ap = ao >> 1
	if 0 <= ap {
		goto aC
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
c:
	m.G0 = d + 160
	m.StepsLeft = b
	return
S:
	m.StepsLeft = b - 1
	ei = Fn10220(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	bx = ei
	goto T
U:
	e = K
	goto V
W:
	i = ej
	goto X
Y:
	n = bA
	goto Z
i:
	D = N
	goto m
aa:
	B = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	if B == 0 {
		N = e
		goto i
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	aC = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	if aC|base.B2i32(B&63488 == 55296) == 0 {
		goto aD
	}
	if T&65535 == 0 {
		goto a
	}
	r = e
	bB = T
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = r + 2
	if bB&65535 != B {
		goto r
	}
	if aC != 0 {
		goto aF
	}
	aE = aD
aG:
	if base.B2i32(B&64512 != 56320)|base.B2i32(e == r) == 0 {
		goto aH
	}
aI:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aE-2))))
	if em&64512 != 55296 {
		k = r
		goto d
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if en&64512 != 56320 {
		k = r
		goto d
	}
r:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if bG != 0 {
		r = aD
		bB = bG
		goto aE
	}
	goto a
aJ:
	bH = e
	bI = T
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI&65535 == 0 {
		goto a
	}
	aF = bH + 2
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bJ != B {
		bH = aF
		bI = bJ
		goto aK
	}
	k = aF
	goto d
aD:
	if T&65535 != B {
		goto aJ
	}
	N = e
	goto i
aF:
	U = 2
	bC = aC
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(r+U))))
	if bD == 0 {
		goto a
	}
	if bD != bC&65535 {
		goto r
	}
	bE = U + 2
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[65]))))
	if bF != 0 {
		U = bE
		bC = bF
		goto aL
	}
	aE = r + bE
	goto aG
aH:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(r-2))))
	if el&64512 == 55296 {
		goto r
	}
	goto aI
ac:
	if n < 0 {
		goto aM
	}
	if n == 0 {
		goto a
	}
	X = e
	b1 = n << 1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if g == er {
		N = X
		goto i
	}
	b2 = 2
	b3 = b1 - b2
	if b3 != 0 {
		X = X + b2
		b1 = b3
		goto aN
	}
	goto a
aM:
	if g&63488 != 55296 {
		goto aO
	}
	bQ = 0
	if e == bQ {
		s = bQ
		goto g
	}
	bR = 0
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bS == bR {
		s = bR
		goto g
	}
	aI = e + 2
	if bS == g {
		goto aP
	}
	bV = 0
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if bW == bV {
		s = bV
		goto g
	}
	bX = bW
	aJ = g & 56320
aQ:
	C = e
	bY = bX
	W = aI
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY != g {
		goto A
	}
	if aJ == 55296 {
		goto aS
	}
	if aJ != 56320 {
		s = W
		goto g
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ep&64512 == 55296 {
		goto A
	}
	s = W
g:
	D = s
	goto m
k:
	s = L
	goto g
aO:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bL == g {
		L = e
		goto k
	}
	bM = e
	bN = bL
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 0
	if bN == bO {
		s = bO
		goto g
	}
	aH = bM + 2
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if bP != g {
		bM = aH
		bN = bP
		goto aT
	}
	L = aH
	goto k
aP:
	bT = 55296
	if g&56320 != bT {
		L = e
		goto k
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if bU&64512 == 56320 {
		bX = bU
		aJ = bT
		goto aQ
	}
	L = e
	goto k
aU:
	s = 0
	goto g
B:
	b0 = 2
	if aK != 0 {
		C = C + b0
		bY = aK
		W = W + b0
		goto aR
	}
	goto aU
aS:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	if bZ&64512 == 56320 {
		aK = bZ
		goto B
	}
	L = C + 2
	goto k
A:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	aK = eq
	goto B
ad:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aL == 0 {
		goto a
	}
	b4 = 2
	Y = e + b4
	if t != b4 {
		goto aV
	}
	if aL == g {
		goto aW
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ca != 0 {
		cc = ca
		goto C
	}
	goto a
aV:
	b5 = e + t
	b6 = aL
	z = e
	aM = Y
	aN = b5
	aO = b5 - 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6&65535 != g {
		goto s
	}
	Z = 2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(z+Z))))
	if b7 == 0 {
		goto a
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[63]))))
	if b7 != es {
		goto s
	}
	b8 = Z + 2
	if t != b8 {
		Z = b8
		goto aY
	}
	if base.B2i32(e == z)|base.B2i32(g&64512 != 56320) == 0 {
		goto aZ
	}
a0:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if eu&64512 != 55296 {
		k = z
		goto d
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if ev&64512 != 56320 {
		k = z
		goto d
	}
s:
	aa = 2
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if b9 != 0 {
		b6 = b9
		z = z + aa
		aM = aM + aa
		aN = aN + aa
		aO = aO + aa
		goto aX
	}
	goto a
aZ:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	if et&64512 == 55296 {
		goto s
	}
	goto a0
C:
	cd = cc
	u = Y
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd&65535 != g {
		goto D
	}
	if base.B2i32(g&64512 != 56320) == 0 {
		goto a2
	}
a3:
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ex&64512 != 55296 {
		goto a4
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(u+2))))
	if ce&64512 == 56320 {
		aP = ce
		goto E
	}
	D = u
	goto m
a5:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if cb&64512 != 56320 {
		k = e
		goto d
	}
	cc = cb
	goto C
aW:
	if g&64512 == 55296 {
		goto a5
	}
	N = e
	goto i
E:
	if aP&65535 != 0 {
		cd = aP
		u = u + 2
		goto a1
	}
	goto a
D:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(u+2))))
	aP = ey
	goto E
a2:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if ew&64512 == 55296 {
		goto D
	}
	goto a3
a4:
	D = u
	goto m
af:
	ab = 2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(o+ab))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[63]))))
	if eA != eB {
		goto p
	}
	ch = ab + 2
	if t != ch {
		ab = ch
		goto a6
	}
	ac = aQ
	goto ag
ah:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if eC&64512 == 55296 {
		goto p
	}
	goto ai
aj:
	aS = O
	goto ak
al:
	ad = aS
	goto am
an:
	j = cj
	goto ao
j:
	G = Q
	goto n
ap:
	E = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	if E == 0 {
		Q = f
		goto j
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	aT = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	if aT|base.B2i32(E&63488 == 55296) == 0 {
		goto a7
	}
	if ae&65535 == 0 {
		goto b
	}
	v = f
	cl = ae
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = v + 2
	if cl&65535 != E {
		goto t
	}
	if aT != 0 {
		goto a9
	}
	aV = aU
ba:
	if base.B2i32(E&64512 != 56320)|base.B2i32(f == v) == 0 {
		goto bb
	}
bc:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(aV-2))))
	if eH&64512 != 55296 {
		l = v
		goto e
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if eI&64512 != 56320 {
		l = v
		goto e
	}
t:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if cq != 0 {
		v = aU
		cl = cq
		goto a8
	}
	goto b
bd:
	cr = f
	cs = ae
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cs&65535 == 0 {
		goto b
	}
	aW = cr + 2
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if ct != E {
		cr = aW
		cs = ct
		goto be
	}
	l = aW
	goto e
a7:
	if ae&65535 != E {
		goto bd
	}
	Q = f
	goto j
a9:
	af = 2
	cm = aT
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(v+af))))
	if cn == 0 {
		goto b
	}
	if cn != cm&65535 {
		goto t
	}
	co = af + 2
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(af)+uint32(_consts[66]))))
	if cp != 0 {
		af = co
		cm = cp
		goto bf
	}
	aV = v + co
	goto ba
bb:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if eG&64512 == 55296 {
		goto t
	}
	goto bc
ar:
	if j < 0 {
		goto bg
	}
	if j == 0 {
		goto b
	}
	ai = f
	cL = j << 1
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if h == eM {
		Q = ai
		goto j
	}
	cM = 2
	cN = cL - cM
	if cN != 0 {
		ai = ai + cM
		cL = cN
		goto bh
	}
	goto b
bg:
	if h&63488 != 55296 {
		goto bi
	}
	cA = 0
	if f == cA {
		w = cA
		goto h
	}
	cB = 0
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if cC == cB {
		w = cB
		goto h
	}
	aZ = f + 2
	if cC == h {
		goto bj
	}
	cF = 0
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if cG == cF {
		w = cF
		goto h
	}
	cH = cG
	a0 = h & 56320
bk:
	F = f
	cI = cH
	ah = aZ
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cI != h {
		goto F
	}
	if a0 == 55296 {
		goto bm
	}
	if a0 != 56320 {
		w = ah
		goto h
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if eK&64512 == 55296 {
		goto F
	}
	w = ah
h:
	G = w
	goto n
l:
	w = P
	goto h
bi:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if cv == h {
		P = f
		goto l
	}
	cw = f
	cx = cv
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = 0
	if cx == cy {
		w = cy
		goto h
	}
	aY = cw + 2
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if cz != h {
		cw = aY
		cx = cz
		goto bn
	}
	P = aY
	goto l
bj:
	cD = 55296
	if h&56320 != cD {
		P = f
		goto l
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if cE&64512 == 56320 {
		cH = cE
		a0 = cD
		goto bk
	}
	P = f
	goto l
bo:
	w = 0
	goto h
G:
	cK = 2
	if a1 != 0 {
		F = F + cK
		cI = a1
		ah = ah + cK
		goto bl
	}
	goto bo
bm:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(F+4))))
	if cJ&64512 == 56320 {
		a1 = cJ
		goto G
	}
	P = F + 2
	goto l
F:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(F+4))))
	a1 = eL
	goto G
as:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if a2 == 0 {
		goto b
	}
	cO = 2
	aj = f + cO
	if x != cO {
		goto bp
	}
	if a2 == h {
		goto bq
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if cU != 0 {
		cW = cU
		goto H
	}
	goto b
bp:
	cP = f + x
	cQ = a2
	A = f
	a3 = aj
	a4 = cP
	a5 = cP - 2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ&65535 != h {
		goto u
	}
	ak = 2
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(A+ak))))
	if cR == 0 {
		goto b
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+uint32(_consts[64]))))
	if cR != eN {
		goto u
	}
	cS = ak + 2
	if x != cS {
		ak = cS
		goto bs
	}
	if base.B2i32(f == A)|base.B2i32(h&64512 != 56320) == 0 {
		goto bt
	}
bu:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if eP&64512 != 55296 {
		l = A
		goto e
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if eQ&64512 != 56320 {
		l = A
		goto e
	}
u:
	al = 2
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if cT != 0 {
		cQ = cT
		A = A + al
		a3 = a3 + al
		a4 = a4 + al
		a5 = a5 + al
		goto br
	}
	goto b
bt:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	if eO&64512 == 55296 {
		goto u
	}
	goto bu
H:
	cX = cW
	y = aj
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cX&65535 != h {
		goto I
	}
	if base.B2i32(h&64512 != 56320) == 0 {
		goto bw
	}
bx:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if eS&64512 != 55296 {
		goto by
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if cY&64512 == 56320 {
		a6 = cY
		goto J
	}
	G = y
	goto n
bz:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if cV&64512 != 56320 {
		l = f
		goto e
	}
	cW = cV
	goto H
bq:
	if h&64512 == 55296 {
		goto bz
	}
	Q = f
	goto j
J:
	if a6&65535 != 0 {
		cX = a6
		y = y + 2
		goto bv
	}
	goto b
I:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	a6 = eT
	goto J
bw:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	if eR&64512 == 55296 {
		goto I
	}
	goto bx
by:
	G = y
	goto n
au:
	am = 2
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(p+am))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(am)+uint32(_consts[64]))))
	if eV != eW {
		goto q
	}
	c1 = am + 2
	if x != c1 {
		am = c1
		goto bA
	}
	an = a7
	goto av
aw:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(p-2))))
	if eX&64512 == 55296 {
		goto q
	}
	goto ax
ay:
	a9 = (G - e) >> 1
	goto az
aC:
	c6 = O + 2
	if c6 < i {
		goto bB
	}
	aq = i
bC:
	if S&16 == 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 25837860
	dc = K + aq<<1
bF:
	dd = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(dd)
	de = 0
	ar = dd
	df = dc
	bc = de
	bd = de
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = df
	if ar&1 == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25896710
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25896728
	e9 = 232
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(e9)
	dj = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dj
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 8
	at = d + 32
	*(*int32)(unsafe.Add(a, uint32(at))) = dj
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if fa&4 == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(at)+16))
	dk = fb - 4
	fc = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = fc - 1
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	if dl != 0 {
		goto v
	}
	fd = *(*int32)(unsafe.Add(a, uint32(at)+16))
	dm = fd - 4
	if dm == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25896728
bI:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
o:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 25837860
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if fL&4 == 0 {
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	eb = fM - 4
	fN = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = fN - 1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	if ec != 0 {
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ed = fO - 4
	if ed == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
	goto c
aB:
	c4 = 2
	c5 = c3 - c4
	if c5 != 0 {
		c3 = c5
		ao = ao + c4
		goto aA
	}
	goto z
bB:
	aq = c6
	goto bC
bJ:
	if uint32(H) <= 1023 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = H
	bb = 65512
bL:
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(bb)
	ar = bb
	df = ba
	bc = H
	bd = ba
	goto bG
K:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 25837860
	ba = c7 + aq<<1
	c8 = ap - O
	c9 = c8 - 2
	da = i - aq
	if c9 < da {
		goto bM
	}
	db = da
bN:
	if 2 <= c8 {
		goto bO
	}
	H = 0
bP:
	if 0 <= H {
		goto bJ
	}
	dc = ba
	goto bF
bD:
	if bz != 0 {
		c7 = K
		goto K
	}
	if aB != 0 {
		c7 = aB
		goto K
	}
	goto bE
bM:
	db = c9
	goto bN
bO:
	H = db
	goto bP
bK:
	bb = H<<5 | 8
	goto bL
L:
	dC = ap + 1
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	bl = base.I32_extend16_s(dD)
	if bl < 0 {
		goto bQ
	}
	ax = bl >> 5
bR:
	if dC < ax {
		goto bS
	}
	ay = ax
bT:
	if dD&17 == 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25837860
	dJ = K + ay<<1
bW:
	fm = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(fm)
	dK = 0
	dM = dK
	dN = dJ
	dO = dK
bX:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dM
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dN
	m.StepsLeft = b - 1
	c = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25837860
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if fH&4 == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d8 = fI - 4
	fJ = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = fJ - 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	if d9 != 0 {
		goto o
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ea = fK - 4
	if ea == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, ea)
	a = m.M
	b = m.StepsLeft
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25896710
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25896728
	fe = 232
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 8
	be = d + 96
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(be)+4)))
	if dn&1 != 0 {
		bk = 0
		goto M
	}
	do = 0
	ff = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bf = base.I32_extend16_s(dn)
	if bf < do {
		goto bZ
	}
	au = bf >> 5
b0:
	dp = 0
	if au <= dp {
		goto b1
	}
	bg = dp
b2:
	dq = au - bg
	if 7 < dq {
		goto b3
	}
	av = dq
b4:
	if av != 7 {
		bk = do
		goto M
	}
	dr = 1
	if av <= 0 {
		aw = dr
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if bf&2 != 0 {
		goto b5
	}
	ds = fg
b6:
	bh = bg<<1 + ds
	if bh == 25896728 {
		aw = dr
		goto x
	}
	bi = bh
	bj = 25896728
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	dv = base.B2i32(dt == du)
	if dt != du {
		aw = dv
		goto x
	}
	dw = 2
	dx = bi + dw
	if uint32(dx) < uint32(bh+av<<1) {
		bi = dx
		bj = bj + dw
		goto b7
	}
	aw = dv
x:
	bk = aw
M:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if fh&4 == 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dy = fi - 4
	fj = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = fj - 1
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	if dz != 0 {
		goto y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dA = fk - 4
	if dA == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25896728
	if bk != 0 {
		dB = 1
		goto L
	}
	goto bI
bH:
	dg = base.I32_extend16_s(ar)
	if dg < 0 {
		goto b8
	}
	as = dg >> 5
b9:
	dh = as & (as >> 31)
	if as-dh < 8 {
		goto f
	}
	if ar&2 != 0 {
		goto ca
	}
	di = bd
cb:
	q = dh<<1 + di
	if q != 25896710 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25896710
	dB = 0
	goto L
b8:
	as = bc
	goto b9
ca:
	di = d + 102
	goto cb
cc:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if e1 != 99 {
		goto f
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if e2 != 97 {
		goto f
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if e3 != 114 {
		goto f
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if e4 != 100 {
		goto f
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	if e5 != 105 {
		goto f
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+10)))
	if e6 != 110 {
		goto f
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+12)))
	if e7 != 97 {
		goto f
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+14)))
	if e8 != 108 {
		goto f
	}
	goto cd
bZ:
	au = ff
	goto b0
b1:
	bg = au
	goto b2
b3:
	av = 7
	goto b4
b5:
	ds = d + 102
	goto b6
bQ:
	ax = fl
	goto bR
bS:
	ay = dC
	goto bT
N:
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(dL)
	dM = I
	dN = bm
	dO = bm
	goto bX
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
	dL = 65512
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25837860
	bm = dF + ay<<1
	bn = a9 + (ap ^ -1)
	dG = ax - ay
	if bn < dG {
		goto cf
	}
	dH = dG
cg:
	dI = 0
	if dI <= bn {
		goto ch
	}
	I = dI
ci:
	if I < 0 {
		dJ = bm
		goto bW
	}
	if 1023 < uint32(I) {
		goto ce
	}
	dL = I<<5 | 8
	goto N
bU:
	if bl&2 != 0 {
		goto cj
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if dE != 0 {
		dF = dE
		goto O
	}
	goto bV
cj:
	dF = K
	goto O
cf:
	dH = bn
	goto cg
ch:
	I = dH
	goto ci
bY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
	m.StepsLeft = b - 1
	dP = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25543456
	if dP != 0 {
		goto ck
	}
	dR = dQ
cl:
	m.StepsLeft = b - 1
	Fn8478(m, c+8, dP+dR+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dS = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25543456
	if dS != 0 {
		goto cm
	}
	dU = dT
cn:
	m.StepsLeft = b - 1
	Fn8478(m, c+44, dS+dU+4)
	a = m.M
	b = m.StepsLeft
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c))) = 25897712
	m.StepsLeft = b - 1
	Fn8478(m, c+80, fn+132)
	a = m.M
	b = m.StepsLeft
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = bv
	fo = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(fo)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25897936
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+207)) = az
	dV = c + 184
	fp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if az < fp {
		goto P
	}
	m.StepsLeft = b - 1
	J = Fn1061(m, 524)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto co
	}
	base.MemoryFill(m, J+8, int32(0), int32(516))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 32
	dW = J + 12
	*(*int32)(unsafe.Add(a, uint32(J))) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = J
P:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25897768
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = bo
	fq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bo < fq {
		goto Q
	}
	dX = c + 76
	m.StepsLeft = b - 1
	fr = Fn9975(m, dX, dB, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = fr
	m.StepsLeft = b - 1
	R = Fn11024(m, dX, l4, 25895896)
	a = m.M
	b = m.StepsLeft
	dY = 0
	fs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dY < fs {
		br = dY
		goto R
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(dZ)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+16))
	m.StepsLeft = b - 1
	d0 = m.T0[fu].(func(*base.Module, int32) int32)(m, dZ)
	a = m.M
	b = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d1 = fv - 1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d1
	if d1 == 0 {
		goto cp
	}
cq:
	if d0 != 0 {
		br = d0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	br = 0
R:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = br
	fy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fy {
		goto Q
	}
	aA = 0
	m.StepsLeft = b - 1
	fz = Fn8750(m, c+120, d+32, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+207)) = aA
Q:
	bs = 0
	m.StepsLeft = b - 1
	fA = Fn10302(m, c+112, 3, bs, bs, bs, l4)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if d3 != 0 {
		goto cr
	}
cs:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if d4 != 0 {
		goto ct
	}
cu:
	fD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fD {
		goto cv
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if d7&-2 == 12 {
		goto cw
	}
	ee = float64(0)
cx:
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = ee
	goto w
ck:
	dR = 648
	goto cl
cm:
	dU = 648
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto P
cp:
	bp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bp != 0 {
		goto cy
	}
	bq = R
cz:
	fw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if bp != 0 {
		goto cA
	}
	d2 = 4
cB:
	fx = *(*int32)(unsafe.Add(a, uint32(fw+d2)))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	goto cq
cy:
	bq = bp
	goto cz
cA:
	d2 = 12
	goto cB
cr:
	fB = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = fB
	goto cs
ct:
	fC = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = fC
	goto cu
cv:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+207)) = bt
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+124)))
	if d5&1 != 0 {
		goto cC
	}
	d6 = d5 & 30
cD:
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(d6)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = float64(0)
	goto w
cC:
	d6 = 2
	goto cD
cw:
	if d7 != 12 {
		fF = *(*int32)(unsafe.Add(a, uint32(c)+200))
		fG = int32(*(*int16)(unsafe.Add(a, uint32(bu)+10)))
		fP = *(*float64)(unsafe.Add(a, uint32(fF+fG<<3)))
		ee = fP
		goto cx
	}
	fE = int32(*(*int16)(unsafe.Add(a, uint32(bu)+10)))
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_s(fE)
	goto w
}
func Fn10633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, b9, c, a4, T, ca, aj, a5, a6, az, aA, cb, a7, a8, aB, a9 int32
	var aC, cc, cd, u, ce, ba, ak, bb, bc, aD, aE, cf, bd, be, aF, bf int32
	var aG, cg, ch, U, aH, ci, bg, al, bh, bi, aI, aJ, aK, cj, bj, bk int32
	var bl, bm, aL, ck, v, aM, aN, g, cl, aO, V, bn, aP, cm, bo, cn int32
	var bp, bq, W, co, D, cp, br, bs, bt, bu, cq, h, am, aQ, X, cr int32
	var aR, aS, cs, bv, ct, bw, bx, cu, aT, cv, by, bz, bA, w, cw, n int32
	var Y, cx, aU, aV, cy, bB, cz, bC, bD, cA, aW, cB, bE, bF, bG, bH int32
	var cC, bI, bJ, l, i, j, o, an, ao, Z, bK, cD, bL, bM, x, bN int32
	var e, bO, aX, ap, cE, aq, bP, aa, bQ, bR, bS, bT, cF, ar, as, cG int32
	var aY, aZ, bU, cH, bV, bW, bX, a0, cI, at, ab, E, F, G, ac, ad int32
	var ae, af, f, ag, a1, q, bY, H, k, au, r, s, t, bZ, p, b0 int32
	var y, z, A, B, b1, I, J, K, L, b2, ah, ai, a2, b3, av, aw int32
	var a3, ax, b4, N, O, P, Q, cJ, C, ay, cK, b5, b6, b7, b8, R int32
	var S int32
	_ = cK
	d = 0
	b9 = m.G0
	c = b9 - 48
	m.G0 = c
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	T = base.I32_extend16_s(a4)
	if a4&1 != 0 {
		u = T
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T < 0 {
		goto z
	}
	aj = T >> 5
A:
	if l2 < aj {
		goto B
	}
	a5 = aj
C:
	a6 = 0
	if a6 <= l2 {
		goto D
	}
	az = a6
E:
	aA = aj - az
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if T&2 != 0 {
		goto F
	}
	a7 = cb
G:
	a8 = az<<1 + a7
	if a8 != 25906896 {
		goto H
	}
	if aA <= 2 {
		u = T
		goto m
	}
	v = 3
c:
	aM = 0
	aN = l2 + v
	g = aN + 1
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aO < aM {
		goto I
	}
	V = aO >> 5
J:
	if base.B2i32(V <= g)|base.B2i32(uint32(V) <= uint32(aN)) != 0 {
		R = aM
		S = d
		goto d
	}
	bn = 1
	aP = l1 + 6
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aO&2 != 0 {
		goto K
	}
	bo = cm
L:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<(uint(bn)%32)+bo))))
	switch cn - 43 {
	case 0:
		bp = bn
		goto r
	default:
		R = aM
		S = d
	case 2:
		goto M
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	m.G0 = c + 48
	m.StepsLeft = b
	return S
m:
	if u&1 != 0 {
		U = u
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = base.I32_extend16_s(u)
	if ba < 0 {
		goto N
	}
	ak = ba >> 5
O:
	if l2 < ak {
		goto P
	}
	bb = ak
Q:
	bc = 0
	if bc <= l2 {
		goto R
	}
	aD = bc
S:
	aE = ak - aD
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u&2 != 0 {
		goto T
	}
	bd = cf
U:
	be = aD<<1 + bd
	if be != 25906904 {
		goto V
	}
	if aE <= 2 {
		U = u
		goto n
	}
	v = 3
	goto c
z:
	aj = ca
	goto A
B:
	a5 = l2
	goto C
D:
	az = a5
	goto E
F:
	a7 = l1 + 6
	goto G
H:
	aB = 3
	if aB <= aA {
		goto W
	}
	a9 = aA
X:
	aC = 0
	m.StepsLeft = b - 1
	cc = Fn8901(m, a8, a9, 25906896, 3, 65536, aC, aC)
	a = m.M
	b = m.StepsLeft
	if cc == aC {
		v = aB
		goto c
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	u = cd
	goto m
W:
	a9 = aB
	goto X
n:
	aH = 0
	if U&1 != 0 {
		R = aH
		S = d
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = base.I32_extend16_s(U)
	if bg < 0 {
		goto Y
	}
	al = bg >> 5
Z:
	if l2 < al {
		goto aa
	}
	bh = al
ab:
	bi = 0
	if bi <= l2 {
		goto ac
	}
	aI = bi
ad:
	aJ = al - aI
	aK = 2
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if U&aK != 0 {
		goto ae
	}
	bj = cj
af:
	bk = aI<<1 + bj
	if bk != 25906912 {
		goto ag
	}
	if aJ < 2 {
		R = aH
		S = d
		goto d
	}
	v = aK
	goto c
N:
	ak = ce
	goto O
P:
	bb = l2
	goto Q
R:
	aD = bb
	goto S
T:
	bd = l1 + 6
	goto U
V:
	aF = 3
	if aF <= aE {
		goto ah
	}
	bf = aE
ai:
	aG = 0
	m.StepsLeft = b - 1
	cg = Fn8901(m, be, bf, 25906904, 3, 65536, aG, aG)
	a = m.M
	b = m.StepsLeft
	if cg == aG {
		v = aF
		goto c
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	U = ch
	goto n
ah:
	bf = aF
	goto ai
Y:
	al = ci
	goto Z
aa:
	bh = l2
	goto ab
ac:
	aI = bh
	goto ad
ae:
	bj = l1 + 6
	goto af
ag:
	bl = 2
	if bl <= aJ {
		goto aj
	}
	bm = aJ
ak:
	aL = 0
	m.StepsLeft = b - 1
	ck = Fn8901(m, bk, bm, 25906912, 2, 65536, aL, aL)
	a = m.M
	b = m.StepsLeft
	if ck == aL {
		v = aK
		goto c
	}
	R = aH
	S = d
	goto d
aj:
	bm = bl
	goto ak
I:
	V = cl
	goto J
r:
	bq = 0
	m.StepsLeft = b - 1
	W = Fn10637(m, l0, l1, g, c+16)
	a = m.M
	b = m.StepsLeft
	if bq <= W {
		goto al
	}
	o = bq
	an = d
	ao = d
	Z = 0
o:
	bK = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bL < bK {
		goto am
	}
	bM = bL >> 5
an:
	if bM-g != o {
		goto ao
	}
	b7 = o
	b8 = Z
ap:
	R = b7 + v + 1
	S = b8 * bp
	goto d
M:
	bp = -1
	goto r
K:
	bo = aP
	goto L
g:
	aQ = 0
	if h == g {
		o = aQ
		an = d
		ao = d
		Z = aQ
		goto o
	}
	X = h + 1
	if V <= X {
		l = h
		i = d
		j = d
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aR < 0 {
		goto aq
	}
	aS = aR >> 5
ar:
	if uint32(aS) <= uint32(h) {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aR&2 != 0 {
		goto at
	}
	bv = cs
au:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1+bv))))
	if ct != 58 {
		goto av
	}
	if aS <= X {
		goto h
	}
	bw = c + 16
	m.StepsLeft = b - 1
	bx = Fn10637(m, l0, l1, X, bw)
	a = m.M
	b = m.StepsLeft
	if bx < 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = cu + X
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if by < 0 {
		goto aw
	}
	bz = by >> 5
ax:
	if bz <= aT {
		goto h
	}
	m.StepsLeft = b - 1
	bA = Fn10637(m, l0, l1, aT, bw)
	a = m.M
	b = m.StepsLeft
	if bA < 0 {
		goto h
	}
	w = bA + bx*10
	if uint32(w) < 60 {
		goto ay
	}
h:
	l = h
	i = -1
	j = d
a:
	if l == g {
		o = aQ
		an = i
		ao = j
		Z = 0
		goto o
	}
	o = l - g
	an = i
	ao = j
	Z = i*60000 + am*3600000 + j
	goto o
az:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = cq + D
	am = bu
	goto g
al:
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = co + g
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if br < 0 {
		goto aA
	}
	bs = br >> 5
aB:
	if bs <= D {
		goto aC
	}
	m.StepsLeft = b - 1
	bt = Fn10637(m, l0, l1, D, c+16)
	a = m.M
	b = m.StepsLeft
	if bt < 0 {
		goto aD
	}
	bu = bt + W*10
	if uint32(bu) <= 23 {
		goto az
	}
	h = D
	am = W
	goto g
aA:
	bs = cp
	goto aB
aC:
	h = D
	am = W
	goto g
aD:
	h = D
	am = W
	goto g
aq:
	aS = cr
	goto ar
as:
	l = h
	i = 0
	j = d
	goto a
at:
	bv = aP
	goto au
av:
	l = h
	i = 0
	j = d
	goto a
ay:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = cw + aT
	if X == n {
		l = h
		i = w
		j = d
		goto a
	}
	Y = n + 1
	if V <= Y {
		goto aE
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aU < 0 {
		goto aF
	}
	aV = aU >> 5
aG:
	if uint32(aV) <= uint32(n) {
		goto aH
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aU&2 != 0 {
		goto aI
	}
	bB = cy
aJ:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+bB))))
	if cz != 58 {
		goto aK
	}
	if aV <= Y {
		goto i
	}
	bC = c + 16
	m.StepsLeft = b - 1
	bD = Fn10637(m, l0, l1, Y, bC)
	a = m.M
	b = m.StepsLeft
	if bD < 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = cA + Y
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bE < 0 {
		goto aL
	}
	bF = bE >> 5
aM:
	if bF <= aW {
		goto i
	}
	m.StepsLeft = b - 1
	bG = Fn10637(m, l0, l1, aW, bC)
	a = m.M
	b = m.StepsLeft
	if bG < 0 {
		goto i
	}
	bH = bG + bD*10
	if uint32(bH) < 60 {
		goto aN
	}
i:
	l = n
	i = w
	j = -1000
	goto a
aw:
	bz = cv
	goto ax
aE:
	l = n
	i = w
	j = d
	goto a
aF:
	aV = cx
	goto aG
aH:
	l = n
	i = w
	j = d
	goto a
aI:
	bB = aP
	goto aJ
aK:
	l = n
	i = w
	j = d
	goto a
aN:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = cC + aW
	if Y == bI {
		goto aO
	}
	bJ = bI
aP:
	l = bJ
	i = w
	j = bH * 1000
	goto a
aL:
	bF = cB
	goto aM
aO:
	bJ = n
	goto aP
am:
	bM = cD
	goto an
ao:
	x = 0
	bN = c + 12
	m.StepsLeft = b - 1
	e = Fn10637(m, l0, l1, g, bN)
	a = m.M
	b = m.StepsLeft
	if e < x {
		C = bK
		ay = x
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	aX = bO + g
	m.StepsLeft = b - 1
	ap = Fn10637(m, l0, l1, aX, bN)
	a = m.M
	b = m.StepsLeft
	if ap < 0 {
		goto aQ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = cE + aX
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq - g
	bP = 0
	m.StepsLeft = b - 1
	aa = Fn10637(m, l0, l1, aq, c+12)
	a = m.M
	b = m.StepsLeft
	if bP <= aa {
		goto aR
	}
	bQ = -1
	bR = aq
	bS = bP
	bT = 2
aS:
	ab = l1
	E = bQ
	F = an
	G = bR
	ac = bS
	ad = d
	ae = d
	af = d
	f = bT
j:
	ag = 10
	a1 = G*ag + F
	q = E + ap*ag
	bY = ab + F*ag
	H = E*ag + G
	k = ap + e*ag
	au = 0
	switch f - 1 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	case 5:
		goto aY
	default:
		r = au
		s = au
		t = x
	}
b:
	bZ = 59
	if base.B2i32(base.B2i32(23 < r)|base.B2i32(bZ < s) == 0)&base.B2i32(t <= bZ) != 0 {
		N = r
		O = s
		P = f
		Q = t
		goto e
	}
	p = 0
	if ap < p {
		C = p
		ay = p
		goto p
	}
	switch f - 2 {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto a2
	case 4:
		goto a3
	case 5:
		goto a4
	default:
		y = 0
		z = p
		A = p
	}
f:
	if base.B2i32(23 < y)|base.B2i32(59 < z)|base.B2i32(60 <= A) == 0 {
		goto a5
	}
	if ac == 0 {
		goto k
	}
	B = 0
	switch f - 3 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	default:
		I = B
		J = B
		K = B
	}
l:
	if base.B2i32(23 < I)|base.B2i32(59 < J)|base.B2i32(60 <= K) == 0 {
		goto bb
	}
	if ad == 0 {
		goto k
	}
	L = 0
	switch f - 4 {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	default:
		ah = L
		ai = L
	}
q:
	if base.B2i32(23 < ah)|base.B2i32(59 < ai) == 0 {
		goto bg
	}
	if ae == 0 {
		goto k
	}
	a2 = 0
	switch f - 5 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
		av = a2
		aw = a2
	}
s:
	if base.B2i32(23 < av)|base.B2i32(59 < aw) == 0 {
		goto bk
	}
	if af == 0 {
		goto k
	}
	a3 = 0
	switch f - 6 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
		ax = a3
	}
t:
	if 23 < ax {
		b4 = a3
		goto u
	}
	N = ax
	O = a3
	P = f - 5
	Q = L
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(P<<2+c+12)))
	C = cJ
	ay = O*60000 + N*3600000 + Q*1000
p:
	cK = base.B2i32(C < o)
	if C < o {
		goto bn
	}
	b5 = C
bo:
	if C < o {
		goto bp
	}
	b6 = ay
bq:
	b7 = b5
	b8 = b6
	goto ap
aR:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = cF + aq
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar - g
	m.StepsLeft = b - 1
	as = Fn10637(m, l0, l1, ar, c+12)
	a = m.M
	b = m.StepsLeft
	if as < 0 {
		goto br
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cG + ar
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY - g
	m.StepsLeft = b - 1
	aZ = Fn10637(m, l0, l1, aY, c+12)
	a = m.M
	b = m.StepsLeft
	if aZ < 0 {
		goto bs
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = cH + aY
	bW = bV - g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bW
	m.StepsLeft = b - 1
	bX = Fn10637(m, l0, l1, bV, c+12)
	a = m.M
	b = m.StepsLeft
	if bX < 0 {
		goto bt
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cI + bW
	at = 1
	ab = bX
	E = aa
	F = aZ
	G = as
	ac = at
	ad = at
	ae = at
	af = at
	f = 6
	goto j
aQ:
	bQ = aX
	bR = ao
	bS = 0
	bT = 1
	goto aS
br:
	ab = l1
	E = aa
	F = ar
	G = -1
	ac = 1
	ad = d
	ae = d
	af = d
	f = 3
	goto j
bs:
	bU = 1
	ab = l1
	E = aa
	F = -1
	G = as
	ac = bU
	ad = bU
	ae = d
	af = d
	f = 4
	goto j
bt:
	a0 = 1
	ab = -1
	E = aa
	F = aZ
	G = as
	ac = a0
	ad = a0
	ae = a0
	af = d
	f = 5
	goto j
aY:
	r = k
	s = H
	t = bY
	goto b
aX:
	r = e
	s = q
	t = a1
	goto b
aW:
	r = k
	s = H
	t = x
	goto b
aV:
	r = e
	s = q
	t = x
	goto b
aU:
	r = k
	s = au
	t = x
	goto b
aT:
	r = e
	s = au
	t = x
	goto b
v:
	y = b0
	z = p
	A = p
	goto f
aZ:
	b0 = e
	goto v
a0:
	b0 = k
	goto v
a1:
	y = e
	z = q
	A = p
	goto f
a2:
	y = k
	z = H
	A = p
	goto f
a3:
	y = e
	z = q
	A = a1
	goto f
a4:
	y = k
	z = H
	A = bY
	goto f
a5:
	N = y
	O = z
	P = f - 1
	Q = A
	goto e
u:
	C = b4
	ay = 0
	goto p
k:
	b4 = 0
	goto u
w:
	I = b1
	J = B
	K = B
	goto l
a6:
	b1 = e
	goto w
a7:
	b1 = k
	goto w
a8:
	I = e
	J = q
	K = B
	goto l
a9:
	I = k
	J = H
	K = B
	goto l
ba:
	I = e
	J = q
	K = a1
	goto l
bb:
	N = I
	O = J
	P = f - 2
	Q = K
	goto e
x:
	ah = b2
	ai = L
	goto q
bc:
	b2 = e
	goto x
bd:
	b2 = k
	goto x
be:
	ah = e
	ai = q
	goto q
bf:
	ah = k
	ai = H
	goto q
bg:
	N = ah
	O = ai
	P = f - 3
	Q = L
	goto e
y:
	av = b3
	aw = a2
	goto s
bh:
	b3 = e
	goto y
bi:
	b3 = k
	goto y
bj:
	av = e
	aw = q
	goto s
bk:
	N = av
	O = aw
	P = f - 4
	Q = L
	goto e
bl:
	ax = e
	goto t
bm:
	ax = k
	goto t
bn:
	b5 = o
	goto bo
bp:
	b6 = Z
	goto bq
}
func Fn11096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aN, Y, g, aO, b, e, Z, aP, d, aQ, aR, v, r, h, aS, aT int32
	var i, aa, aU, aV, ab, w, ac, aW, aX, aY, ad, ae, s, x, aZ, a0 int32
	var a1, a2, a3, a4, a5, af, ag, a6, a7, a8, ah, ai, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, y, bk, bl, aj, bm, j, bn, z, ak int32
	var bo, A, bp, B, al, bq, C, am, D, br, bs, bt, bu, o, bv, bw int32
	var bx, by, E, an, bz, F, bA, ao, bB, bC, bD, ap, bE, aq, G, bF int32
	var bG, bH, ar, bI, k, bJ, H, as, bK, I, bL, J, at, bM, K, au int32
	var L, bN, bO, bP, bQ, p, bR, bS, bT, bU, f, bV, av, bW, bX, bY int32
	var aw, ax, bZ, l, b0, N, ay, b1, O, b2, P, az, b3, Q, aA, aB int32
	var b4, b5, R, b6, b7, t, b8, b9, ca, cb, cc, cd, ce, cf, aC, aD int32
	var cg, n, ch, S, aE, ci, T, cj, U, aF, ck, V, aG, aH, cl, cm int32
	var W, cn, co, u, cp, cq, cr, cs, ct, X, cu, cv, q, cw, cx, aI int32
	var cy, cz, cA, cB, aJ int32
	var cC, aK, cD, aL, cE, aM, cF, cG, cH int64
	aN = m.G0
	Y = 16
	g = aN - Y
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2 + Y
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(cC == -506806140923))
	aO = m.G0
	b = aO - 128
	m.G0 = b
	e = g + 4
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int64)(unsafe.Add(a, uint32(Z-8)))
	if aK&-4294967296 != -498216206336 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(aK)
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 68
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25380696
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	r = b + 96
	h = b + 76
	m.StepsLeft = c - 1
	aS = Fn1967(m, l0, r, h, v)
	a = m.M
	c = m.StepsLeft
	if aS != 0 {
		goto m
	}
	aI = v
n:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	aJ = aI
o:
	m.G0 = b + 128
	m.G0 = g + 16
	m.StepsLeft = c
	return aJ
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+32, 1)
	a = m.M
	c = m.StepsLeft
	aJ = 0
	goto o
m:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	i = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+56)))
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+512))
	if ab == 0 {
		goto p
	}
	ae = ab
q:
	s = b + 56
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == x {
		goto r
	}
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[43])))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+1568))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(x) | -498216206336
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	af = b + 108
	ag = b + 120
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if ah != 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	a9 = Fn6978(m, l0, r, ag, af, s)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if a9 == 0 {
		goto h
	}
v:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if aL&-4294967296 != -498216206336 {
		goto e
	}
	E = base.I32_wrap_i64(aL)
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	F = *(*int32)(unsafe.Add(a, uint32(bz)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if bA&48 == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ap == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	if bE != 0 {
		goto a
	}
e:
	aq = 0
	m.StepsLeft = c - 1
	G = Fn6416(m, l0, 1, s, 25355324)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bH < 2 {
		p = aq
		goto b
	}
	ar = b + 120
	m.StepsLeft = c - 1
	bI = Fn6741(m, l0, ar)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		p = aq
		goto b
	}
	k = l0 + 1128
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if k == bJ {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	I = l0 + 1104
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if I == bL {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if k == bM {
		goto D
	}
E:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = L
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bN != 0 {
		goto F
	}
G:
	m.StepsLeft = c - 1
	bP = Fn1948(m, l0, b+84, ar, h, b+108, 1)
	a = m.M
	c = m.StepsLeft
	if bP == 0 {
		p = L
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(bQ-16))) = cE | -498216206336
	p = 1
b:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	q = p
c:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	aI = q
	goto n
p:
	w = 0
	ac = aa + 72
	m.StepsLeft = c - 1
	aW = Fn6632(m, l0, ac, 64, 1)
	a = m.M
	c = m.StepsLeft
	if aW == w {
		q = w
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+56)))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+512))
	if ad == 0 {
		q = w
		goto c
	}
	ae = ad
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV
	if aP != 0 {
		goto H
	}
	av = 8637704
I:
	aM = *(*int64)(unsafe.Add(a, uint32(av)))
	if aM&-4294967296 != -498216206336 {
		goto J
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(aM)
	m.StepsLeft = c - 1
	cc = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+44, r, h, s)
	a = m.M
	c = m.StepsLeft
	if cc == 0 {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(ct-16))) = cH | -498216206336
	X = 1
i:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	q = X
	goto c
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+1080)))
	if a0 == 0 {
		goto a
	}
	goto s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bl < 2 {
		o = y
		goto d
	}
	aj = b + 120
	m.StepsLeft = c - 1
	bm = Fn6741(m, l0, aj)
	a = m.M
	c = m.StepsLeft
	if bm == 0 {
		o = y
		goto d
	}
	j = l0 + 1128
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if j == bn {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	A = l0 + 1104
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if A == bp {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if j == bq {
		goto P
	}
Q:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = D
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if br != 0 {
		goto R
	}
S:
	m.StepsLeft = c - 1
	bt = Fn1948(m, l0, b+84, aj, h, b+108, 1)
	a = m.M
	c = m.StepsLeft
	if bt == 0 {
		o = D
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(bu-16))) = cD | -498216206336
	o = 1
d:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	q = o
	goto c
T:
	m.StepsLeft = c - 1
	be = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, ag, af, s)
	a = m.M
	c = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if be != 0 {
		goto v
	}
	goto h
t:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai != 0 {
		goto T
	}
	goto u
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = z + 3816
	ak = *(*int32)(unsafe.Add(a, uint32(z)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+3820)) = j
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = B + 3936
	al = *(*int32)(unsafe.Add(a, uint32(B)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+3940)) = A
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = C + 3816
	am = *(*int32)(unsafe.Add(a, uint32(C)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+3820)) = j
	goto Q
R:
	m.StepsLeft = c - 1
	bs = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bs == 0 {
		o = D
		goto d
	}
	goto S
w:
	ao = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+132))
	m.StepsLeft = c - 1
	bD = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, ao, E)
	a = m.M
	c = m.StepsLeft
	if bD == 0 {
		goto e
	}
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	m.StepsLeft = c - 1
	Fn11038(m, l0, 12, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = H + 3816
	as = *(*int32)(unsafe.Add(a, uint32(H)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+3820)) = k
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = J + 3936
	at = *(*int32)(unsafe.Add(a, uint32(J)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = at
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+3940)) = I
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = K + 3816
	au = *(*int32)(unsafe.Add(a, uint32(K)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = au
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+3820)) = k
	goto E
F:
	m.StepsLeft = c - 1
	bO = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bO == 0 {
		p = L
		goto b
	}
	goto G
H:
	av = Z
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bY < 2 {
		t = f
		goto f
	}
	aw = b + 120
	ax = b + 108
	m.StepsLeft = c - 1
	bZ = Fn6741(m, l0, aw)
	a = m.M
	c = m.StepsLeft
	if bZ == 0 {
		goto U
	}
	l = l0 + 1128
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == b0 {
		goto V
	}
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(ax))) = b1
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	O = l0 + 1104
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if O == b2 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == b3 {
		goto Z
	}
aa:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aB
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if b4 == aB {
		goto ab
	}
	m.StepsLeft = c - 1
	b5 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	R = b5
j:
	if R == 0 {
		t = f
		goto f
	}
	m.StepsLeft = c - 1
	b6 = Fn1948(m, l0, b+84, aw, h, ax, 1)
	a = m.M
	c = m.StepsLeft
	if b6 == 0 {
		t = f
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(b7-16))) = cF | -498216206336
	t = 1
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	X = t
	goto i
U:
	R = 0
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = N + 3816
	ay = *(*int32)(unsafe.Add(a, uint32(N)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+3820)) = l
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = P + 3936
	az = *(*int32)(unsafe.Add(a, uint32(P)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+3940)) = O
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Q + 3816
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+3820)) = l
	goto aa
ab:
	R = 1
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cf < 2 {
		u = f
		goto g
	}
	aC = b + 120
	aD = b + 108
	m.StepsLeft = c - 1
	cg = Fn6741(m, l0, aC)
	a = m.M
	c = m.StepsLeft
	if cg == 0 {
		goto ac
	}
	n = l0 + 1128
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == ch {
		goto ad
	}
ae:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	T = l0 + 1104
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if T == cj {
		goto af
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == ck {
		goto ah
	}
ai:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aH
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cl == aH {
		goto aj
	}
	m.StepsLeft = c - 1
	cm = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	W = cm
k:
	if W == 0 {
		u = f
		goto g
	}
	m.StepsLeft = c - 1
	cn = Fn1948(m, l0, b+84, aC, h, aD, 1)
	a = m.M
	c = m.StepsLeft
	if cn == 0 {
		u = f
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	*(*int64)(unsafe.Add(a, uint32(co-16))) = cG | -498216206336
	u = 1
g:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	X = u
	goto i
ac:
	W = 0
	goto k
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = S + 3816
	aE = *(*int32)(unsafe.Add(a, uint32(S)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+3820)) = n
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = U + 3936
	aF = *(*int32)(unsafe.Add(a, uint32(U)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+3940)) = T
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = V + 3816
	aG = *(*int32)(unsafe.Add(a, uint32(V)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG))) = n
	*(*int32)(unsafe.Add(a, uint32(V)+3820)) = n
	goto ai
aj:
	W = 1
	goto k
}
