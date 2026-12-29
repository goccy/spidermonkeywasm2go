//go:build !arm64 && !amd64

package p21

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p20"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn543(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10871(m, 8630079)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jB, Y, aP, e, aQ, aR, j, aS, aT, b, dc, Z, aU, eC, eD, eE int32
	var aV, aW, aX, eF, eG, aY, aZ, eH, a0, a1, eI, jC, eJ, a2, a3, eK int32
	var eL, a4, a5, a6, eM, a7, aa, eN, eO, a8, a9, eP, ba, ab, eQ, eR int32
	var bb, bc, eS, eT, z, bd, be, eU, eV, bf, bg, eW, bh, bi, eX, jD int32
	var eY, bj, bk, eZ, bl, ac, ad, A, e0, bm, bn, e1, bo, ae, e2, e3 int32
	var dd, e4, de, df, dg, dh, di, dj, dk, e5, bp, e6, e7, e8, e9, fa int32
	var fb, fc, dl, dm, bq, dn, do, fd, br, fe, ff, fg, fh, dp, fi, k int32
	var fj, dq, fk, fl, fm, jE, l, fn, fo, dr, jF, jG, fp, fq, ds, B int32
	var dt, fr, du, fs, dv, ft, fu, fv, jH, jI, fw, fx, fy, fz, fA, fB int32
	var fC, dw, dx, dy, dz, dA, fD, dB, fE, dC, fF, fG, fH, fI, fJ, bs int32
	var af, fK, jJ, jK, fL, dD, fM, ag, dE, fN, dF, fO, dG, fP, fQ, dH int32
	var dI, fR, jL, jM, fS, dJ, fT, fU, fV, ah, fW, dK, dL, fX, fY, fZ int32
	var f0, f1, bt, f2, jN, ai, f3, aj, jO, f4, f5, f6, n, dM, f7, bu int32
	var jP, f8, f9, ga, gb, gc, gd, dN, ge, dO, dP, dQ, gf, dR, dS, dT int32
	var gg, gh, gi, gj, g, o, bv, gk, gl, bw, bx, gm, jQ, by, ak, jR int32
	var gn, jS, gp, v, bz, bA, gq, gr, bB, bC, gs, jT, bD, al, jU, gt int32
	var jV, gu, bE, bF, gv, gw, bG, bH, gx, jW, bI, am, jX, gy, bJ, jY int32
	var an, ao, p, gz, C, jZ, gA, gB, dU, j0, bK, gC, gD, bL, bM, gE int32
	var j1, bN, ap, j2, gF, j3, gG, gH, aq, gI, q, j4, j5, D, j6, gJ int32
	var dV, j7, w, gK, dW, j8, bO, j9, ka, gL, dX, dY, gM, gN, ar, gO int32
	var gP, bP, gQ, dZ, d0, kb, f, kc, E, kd, gR, d1, ke, r, gS, d2 int32
	var kf, as, gT, kg, kh, bQ, d3, gU, bR, bS, F, ki, kj, kk, kl, G int32
	var km, kn, ko, kp, gV, gW, kq, gX, kr, d4, gY, at, gZ, au, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, bT, av, ha, hb, hc, H, ks, kt int32
	var ku, kv, hd, he, d5, kw, aw, I, J, hf, d6, K, kx, ky, kz, kA int32
	var hg, hh, d7, kB, hi, hj, kC, hk, kD, kE, d8, kF, hl, hm, hn, ax int32
	var d9, kG, kH, ho, kI, ea, hp, hq, ay, hr, eb, kJ, kK, hs, bU, bV int32
	var kL, ht, h, kM, hu, hv, hw, bW, bX, bY, hx, hy, bZ, b0, hz, b1 int32
	var b2, hA, kN, hB, b3, b4, hC, hD, b5, b6, b7, hE, b8, az, hF, hG int32
	var b9, ca, hH, cb, aA, hI, hJ, cc, cd, hK, hL, L, ce, cf, hM, hN int32
	var cg, ch, hO, ci, cj, hP, kO, hQ, ck, cl, hR, cm, aB, aC, N, hS int32
	var cn, co, hT, cp, aD, hU, hV, cq, cr, aE, s, hW, O, kP, hX, hY int32
	var hZ, h0, h1, h2, ec, aF, ed, ee, ef, eg, eh, ei, h3, cs, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, x, d, id, ie, ig, ct, cu, cv, ih int32
	var ii, cw, cx, ij, cy, cz, ik, kQ, il, cA, cB, im, in, cC, cD, cE int32
	var io, cF, aG, ip, iq, cG, cH, ir, cI, aH, is, it, cJ, cK, iu, iv int32
	var P, cL, cM, iw, ix, cN, cO, iy, cP, cQ, iz, kR, iA, cR, cS, iB int32
	var cT, aI, aJ, Q, iC, cU, cV, iD, cW, aK, iE, iF, cX, cY, aL, t int32
	var iG, R, kS, iH, iI, iJ, iK, iL, ej, aM, ek, el, em, en, eo, ep int32
	var iM, cZ, iN, iO, iP, iQ, iR, iS, iT, iU, iV, S int32
	var eq, er, es, iW, T, iX, iY, iZ, c0, i0, U, i1, i2, i3, c1, i4 int64
	var c2, c3, i5, c4, c5, y, i, i6, i7, i8, i9, c6, V, ja, et, eu int64
	var jb, jc, ev, jd, je, jf, jg, jh, ew, u, ji, jj, jk, c7, W, jl int64
	var ex, ey, jm, jn, ez, jo, jp, jq, jr, js, aN, jt, c8, c9, ju, da int64
	var db, aO, X, eA, jv, jw, jx, jy, eB, jz, jA int64
	_, _, _, _, _, _, _, _, _, _ = jO, jR, jU, jX, jZ, j2, kF, kI, kP, kS
	jB = m.G0
	Y = jB - 16
	m.G0 = Y
	aP = l0
	e = l1
	aQ = l2
	aR = l3
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = e - 4
	aS = e - 12
	aT = e - 8
	b = aP
	dc = aQ
	Z = aR
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = (e - b) >> 2
	switch aU {
	case 0, 1:
		goto a
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	default:
	}
	if aU <= 23 {
		goto B
	}
	if dc == 0 {
		goto C
	}
	g = b + aU<<1&-4
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 129 <= uint32(aU) {
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if o < bK {
		goto E
	}
	gC = o
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if bK < o {
		goto G
	}
	gD = o
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if bM < bL {
		goto I
	}
	gE = bM
J:
	*(*int32)(unsafe.Add(a, uint32(j))) = gE
	j1 = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if bL < bM {
		goto K
	}
	ap = bM
L:
	j2 = base.B2i32(ap < bN)
	if ap < bN {
		goto M
	}
	gF = bN
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = gF
	j3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap < bN {
		goto O
	}
	gG = ap
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
Q:
	gH = 1
	aq = dc - gH
	gI = Z & gH
	if gI != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	j4 = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if j4 < q {
		goto j
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if j5 <= q {
		goto R
	}
	gJ = b
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dV = gJ + 4
	j7 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if j7 <= q {
		gJ = dV
		goto S
	}
	w = dV
k:
	if uint32(w) < uint32(e) {
		goto T
	}
	bO = e
U:
	if uint32(w) < uint32(bO) {
		goto V
	}
	dZ = w
W:
	d0 = dZ - 4
	if d0 != b {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d0))) = q
	b = dZ
	dc = aq
	Z = 0
	goto w
Z:
	m.G0 = Y + 16
	m.StepsLeft = c
	return
a:
	goto Z
aa:
	eq = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	kc = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if kc <= f {
		goto ab
	}
	gR = b
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d1 = gR + 4
	ke = *(*int32)(unsafe.Add(a, uint32(d1)))
	if ke <= f {
		gR = d1
		goto ac
	}
	r = d1
l:
	if uint32(r) < uint32(e) {
		goto ad
	}
	as = e
ae:
	gT = base.B2i32(uint32(as) <= uint32(r))
	if gT == 0 {
		goto af
	}
	bQ = r
ag:
	d3 = as - 4
	gU = d3 - bQ
	if 505 <= gU {
		goto ah
	}
	g4 = bQ
	g5 = d3
	g6 = 1
	i6 = eq
	g7 = gU >> 2
ai:
	g8 = g7 + 1
	g9 = base.I32_div_s(g8, int32(2))
	bT = g4
	av = g9
	ha = g5
	hb = g6
	i7 = i6
	hc = g8 - g9
aj:
	if av <= 0 {
		goto ak
	}
	i8 = base.I64_extend_i32_u(av)
	i9 = i8 & 3
	c6 = 0
	if 4 <= uint32(av) {
		goto al
	}
	he = bT
	jb = c6
	jc = c6
am:
	d5 = he
	ev = jb
	jd = jc
	je = i9
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kw = *(*int32)(unsafe.Add(a, uint32(d5)))
	jf = base.I64_extend_i32_u(base.B2i32(f <= kw))<<(uint(ev)%64) | jd
	jg = 1
	jh = je - jg
	if jh != 0 {
		d5 = d5 + 4
		ev = ev + jg
		jd = jf
		je = jh
		goto an
	}
	ew = jf
m:
	aw = bT
	I = hc
	J = ha
	hf = hb
	d6 = av
	u = ew
	ji = i7
ao:
	if hf == 0 {
		aN = ji
		goto n
	}
	if I <= 0 {
		goto ap
	}
	jj = base.I64_extend_i32_u(I)
	jk = jj & 3
	c7 = 0
	if 4 <= uint32(I) {
		goto aq
	}
	hh = J
	jm = c7
	jn = c7
ar:
	d7 = hh
	ez = jm
	jo = jn
	jp = jk
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kB = *(*int32)(unsafe.Add(a, uint32(d7)))
	jq = base.I64_extend_i32_u(base.B2i32(kB < f))<<(uint(ez)%64) | jo
	jr = 1
	js = jp - jr
	if js != 0 {
		d7 = d7 - 4
		ez = ez + jr
		jo = jq
		jp = js
		goto as
	}
	aN = jq
n:
	jt = 0
	if base.B2i32(u == jt)|base.B2i32(aN == jt) != 0 {
		aO = u
		X = aN
		goto o
	}
	c8 = u
	c9 = aN
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hi = 2
	hj = aw + base.I32_wrap_i64(base.I64_ctz(c8))<<(uint(hi)%32)
	kC = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = J - base.I32_wrap_i64(base.I64_ctz(c9))<<(uint(hi)%32)
	kD = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = kD
	*(*int32)(unsafe.Add(a, uint32(hk))) = kC
	ju = 1
	da = (c8 - ju) & c8
	db = (c9 - ju) & c9
	if db == 0 {
		aO = da
		X = db
		goto o
	}
	if da != 0 {
		c8 = da
		c9 = db
		goto at
	}
	aO = da
	X = db
o:
	kE = base.B2i32(aO == 0)
	if aO == 0 {
		goto au
	}
	d8 = 0
av:
	kF = base.B2i32(X == 0)
	if X == 0 {
		goto aw
	}
	hl = 0
ax:
	hm = J - hl<<2
	if kE == 0 {
		hp = d8
		jy = aO
		hq = hm
		goto p
	}
	hn = aw + d8<<2
	if X == 0 {
		bU = hn
		goto g
	}
	ax = hn
	eA = X
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jv = -1
	jw = base.I64_clz(eA)
	jx = eA & (jv<<(uint(jw^63)%64) ^ jv)
	d9 = hm + base.I32_wrap_i64(jw)<<2 - 252
	if d9 != ax {
		goto az
	}
aA:
	ho = ax + 4
	if base.B2i32(jx == 0) == 0 {
		ax = ho
		eA = jx
		goto ay
	}
	bU = ho
g:
	bV = bU - 4
	if bV != b {
		goto aB
	}
aC:
	ht = Y + 4
	*(*int32)(unsafe.Add(a, uint32(ht))) = bV
	*(*int32)(unsafe.Add(a, uint32(bV))) = f
	*(*uint8)(unsafe.Add(a, uint32(ht)+4)) = uint8(gT)
	h = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if kM != 1 {
		goto q
	}
	switch (h - b) >> 2 {
	case 0, 1:
		goto d
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto aF
	case 5:
		goto aG
	default:
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cr < cq {
		goto aH
	}
	aE = cr
aI:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s < aE {
		goto aJ
	}
	hW = s
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hW
	if cq < cr {
		goto aL
	}
	O = cr
aM:
	kP = base.B2i32(s < O)
	if s < O {
		goto aN
	}
	hX = O
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = hX
	if aE < s {
		goto aP
	}
	hY = s
aQ:
	if s < O {
		goto aR
	}
	hZ = hY
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hZ
	h0 = b + 12
	if h0 == h {
		goto d
	}
	h1 = 8
	ec = b + h1
	ed = h0
	ef = h1
	eh = 0
	h2 = ec
	aF = ed
	ee = ef
	eg = eh
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aF)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if h3 <= ei {
		ia = eg
		goto r
	}
	cs = ee
	h4 = h3
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b+cs+4))) = h4
	if cs == 0 {
		h8 = b
		goto aV
	}
	h5 = cs - 4
	h6 = h5 + b
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if ei < h7 {
		cs = h5
		h4 = h7
		goto aU
	}
	h8 = h6 + 4
aV:
	*(*int32)(unsafe.Add(a, uint32(h8))) = ei
	h9 = eg + 1
	if h9 != 8 {
		ia = h9
		goto r
	}
	x = base.B2i32(aF+4 == h)
b:
	d = h + 4
	switch (e - d) >> 2 {
	case 0, 1:
		goto e
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	case 5:
		goto aZ
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cY < cX {
		goto a0
	}
	aL = cY
a1:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t < aL {
		goto a2
	}
	iG = t
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iG
	if cX < cY {
		goto a4
	}
	R = cY
a5:
	kS = base.B2i32(t < R)
	if t < R {
		goto a6
	}
	iH = R
a7:
	*(*int32)(unsafe.Add(a, uint32(d))) = iH
	if aL < t {
		goto a8
	}
	iI = t
a9:
	if t < R {
		goto ba
	}
	iJ = iI
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iJ
	iK = h + 16
	if iK == e {
		goto e
	}
	ej = h + 12
	ek = iK
	em = 8
	eo = 0
	iL = ej
	aM = ek
	el = em
	en = eo
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aM)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	if iM <= ep {
		iT = en
		goto s
	}
	cZ = el
	iN = iM
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(d+cZ+4))) = iN
	if cZ == 0 {
		iR = d
		goto be
	}
	iO = cZ - 4
	iP = iO + d
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	if ep < iQ {
		cZ = iO
		iN = iQ
		goto bd
	}
	iR = iP + 4
be:
	*(*int32)(unsafe.Add(a, uint32(iR))) = ep
	iS = en + 1
	if iS != 8 {
		iT = iS
		goto s
	}
	S = base.B2i32(aM+4 == e)
c:
	if S != 0 {
		goto bf
	}
	if x == 0 {
		goto q
	}
	aP = d
	aQ = aq
	aR = Z
	goto f
A:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bc < bb {
		goto bg
	}
	eS = bc
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	if bb < bc {
		goto bi
	}
	eT = bc
bj:
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	z = e - 4
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if be < bd {
		goto bk
	}
	eU = be
bl:
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if bd < be {
		goto bm
	}
	eV = be
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eV
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg < bf {
		goto bo
	}
	eW = bg
bp:
	*(*int32)(unsafe.Add(a, uint32(z))) = eW
	if bf < bg {
		goto bq
	}
	bh = bg
br:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bi < bh {
		goto bs
	}
	eX = bi
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eX
	jD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh < bi {
		goto bu
	}
	eY = bi
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if bk < bj {
		goto bw
	}
	eZ = bk
bx:
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac < bl {
		goto by
	}
	ad = ac
bz:
	if bj < bk {
		goto bA
	}
	A = bk
bB:
	if A < ad {
		goto bC
	}
	e0 = A
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bl < ac {
		goto bE
	}
	bn = ac
bF:
	if bn < bm {
		goto bG
	}
	e1 = bm
bH:
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if ad < A {
		goto bI
	}
	bo = A
bJ:
	if bm < bn {
		goto bK
	}
	ae = bm
bL:
	if ae < bo {
		goto bM
	}
	e2 = ae
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e2
	if bo < ae {
		goto bO
	}
	e3 = ae
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	goto a
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 < a2 {
		goto bQ
	}
	eK = a3
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eK
	if a2 < a3 {
		goto bS
	}
	eL = a3
bT:
	*(*int32)(unsafe.Add(a, uint32(b))) = eL
	a4 = e - 4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a6 < a5 {
		goto bU
	}
	eM = a6
bV:
	*(*int32)(unsafe.Add(a, uint32(a4))) = eM
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5 < a6 {
		goto bW
	}
	aa = a6
bX:
	if aa < a7 {
		goto bY
	}
	eN = aa
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	if a7 < aa {
		goto b0
	}
	eO = aa
b1:
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a9 < a8 {
		goto b2
	}
	eP = a9
b3:
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a8 < a9 {
		goto b4
	}
	ab = a9
b5:
	if ab < ba {
		goto b6
	}
	eQ = ab
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	if ba < ab {
		goto b8
	}
	eR = ab
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eR
	goto a
y:
	aV = e - 4
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aX < aW {
		goto ca
	}
	eF = aX
cb:
	*(*int32)(unsafe.Add(a, uint32(aV))) = eF
	if aW < aX {
		goto cc
	}
	eG = aX
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eG
	aY = *(*int32)(unsafe.Add(a, uint32(aV)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aZ < aY {
		goto ce
	}
	eH = aZ
cf:
	*(*int32)(unsafe.Add(a, uint32(aV))) = eH
	if aY < aZ {
		goto cg
	}
	a0 = aZ
ch:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a1 < a0 {
		goto ci
	}
	eI = a1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	jC = *(*int32)(unsafe.Add(a, uint32(b)))
	if a0 < a1 {
		goto ck
	}
	eJ = a1
cl:
	*(*int32)(unsafe.Add(a, uint32(b))) = eJ
	goto a
x:
	eC = e - 4
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	if eE <= eD {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE
	goto a
ca:
	eF = aW
	goto cb
cc:
	eG = aW
	goto cd
ce:
	eH = aY
	goto cf
cg:
	a0 = aY
	goto ch
ci:
	eI = a0
	goto cj
ck:
	eJ = jC
	goto cl
bQ:
	eK = a2
	goto bR
bS:
	eL = a2
	goto bT
bU:
	eM = a5
	goto bV
bW:
	aa = a5
	goto bX
bY:
	eN = a7
	goto bZ
b0:
	eO = a7
	goto b1
b2:
	eP = a8
	goto b3
b4:
	ab = a8
	goto b5
b6:
	eQ = ba
	goto b7
b8:
	eR = ba
	goto b9
bg:
	eS = bb
	goto bh
bi:
	eT = bb
	goto bj
bk:
	eU = bd
	goto bl
bm:
	eV = bd
	goto bn
bo:
	eW = bf
	goto bp
bq:
	bh = bf
	goto br
bs:
	eX = bh
	goto bt
bu:
	eY = jD
	goto bv
bw:
	eZ = bj
	goto bx
by:
	ad = bl
	goto bz
bA:
	A = bj
	goto bB
bC:
	e0 = ad
	goto bD
bE:
	bn = bl
	goto bF
bG:
	e1 = ac
	goto bH
bI:
	bo = ad
	goto bJ
bK:
	ae = bn
	goto bL
bM:
	e2 = bo
	goto bN
bO:
	e3 = A
	goto bP
B:
	dd = b + 4
	e4 = base.B2i32(b == e) | base.B2i32(dd == e)
	if Z&1 != 0 {
		goto cm
	}
	if e4 != 0 {
		goto a
	}
	dm = b
	dn = dd
	dl = dm
	bq = dn
cn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	do = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if do < fd {
		goto co
	}
cp:
	fh = bq + 4
	if e != fh {
		dm = bq
		dn = fh
		dl = dm
		bq = dn
		goto cn
	}
	goto a
cm:
	if e4 != 0 {
		goto a
	}
	df = 0
	dh = dd
	dj = b
	de = df
	dg = dh
	di = dj
cq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(di)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if dk < e5 {
		goto cr
	}
cs:
	fb = 4
	fc = dg + fb
	if e != fc {
		df = de + fb
		dh = fc
		dj = dg
		de = df
		dg = dh
		di = dj
		goto cq
	}
	goto a
cr:
	bp = de
	e6 = e5
ct:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b+bp+4))) = e6
	if bp == 0 {
		fa = b
		goto cu
	}
	e7 = bp - 4
	e8 = e7 + b
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if dk < e9 {
		bp = e7
		e6 = e9
		goto ct
	}
	fa = e8 + 4
cu:
	*(*int32)(unsafe.Add(a, uint32(fa))) = dk
	goto cs
co:
	br = bq
	fe = fd
cv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fe
	ff = br - 4
	fg = *(*int32)(unsafe.Add(a, uint32(br-8)))
	if do < fg {
		br = ff
		fe = fg
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = do
	goto cp
C:
	if b == e {
		goto a
	}
	if b != e {
		goto cw
	}
cx:
	goto a
cw:
	dp = e - b
	fi = 2
	k = dp >> (uint(fi) % 32)
	if k < fi {
		goto t
	}
	fj = 1
	dq = k + int32(uint32(dp)>>2)&fj - fj
	if 0 < dq {
		goto cy
	}
cz:
	fy = 2
	fz = int32(uint32(k-fy) >> 1)
	fA = b + fz<<(uint(fy)%32)
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = e - 4
	dw = *(*int32)(unsafe.Add(a, uint32(fC)))
	if dw <= fB {
		goto t
	}
	dy = fz
	dA = fA
	dB = fC
	dC = fB
	dx = dy
	dz = dA
	fD = dB
	fE = dC
cA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE
	if dx == 0 {
		goto cB
	}
	fF = 1
	fG = int32(uint32(dx-fF) >> (uint(fF) % 32))
	fH = b + fG<<2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if fI < dw {
		dy = fG
		dA = fH
		dB = dz
		dC = fI
		dx = dy
		dz = dA
		fD = dB
		fE = dC
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(dz))) = dw
t:
	if e != e {
		goto cC
	}
cD:
	if 2 <= k {
		goto cE
	}
cF:
	goto cx
cy:
	fk = 2
	fl = dq - fk
	fm = int32(uint32(fl) >> 1)
	jE = base.I32_div_s(fl, fk)
	l = jE
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(dq == 1)|base.B2i32(uint32(fm) < uint32(l)) != 0 {
		goto u
	}
	fn = 1
	fo = l<<(uint(fn)%32) | fn
	dr = 2
	jF = *(*int32)(unsafe.Add(a, uint32(b+fo<<(uint(dr)%32))))
	jG = *(*int32)(unsafe.Add(a, uint32(b+l<<3+8)))
	fp = fo + base.B2i32(jF < jG)
	fq = *(*int32)(unsafe.Add(a, uint32(b+fp<<(uint(dr)%32))))
	ds = *(*int32)(unsafe.Add(a, uint32(b+l<<(uint(dr)%32))))
	if fq < ds {
		goto u
	}
	dt = fp
	du = l
	dv = fq
	B = dt
	fr = du
	fs = dv
cH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b+fr<<2))) = fs
	if fm < B {
		goto cI
	}
	ft = 1
	fu = B<<(uint(ft)%32) | ft
	fv = 2
	jH = *(*int32)(unsafe.Add(a, uint32(b+fu<<(uint(fv)%32))))
	jI = *(*int32)(unsafe.Add(a, uint32(b+B<<3+8)))
	fw = fu + base.B2i32(jH < jI)
	fx = *(*int32)(unsafe.Add(a, uint32(b+fw<<(uint(fv)%32))))
	if ds <= fx {
		dt = fw
		du = B
		dv = fx
		B = dt
		fr = du
		fs = dv
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(b+B<<2))) = ds
u:
	if 0 < l {
		l = l - 1
		goto cG
	}
	goto cz
cC:
	fJ = 2
	bs = e
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bs)))
	fK = *(*int32)(unsafe.Add(a, uint32(b)))
	if fK <= af {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fK
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if k < fJ {
		goto h
	}
	if base.B2i32(dp == 8) == 0 {
		goto cK
	}
	dD = 1
cL:
	fM = *(*int32)(unsafe.Add(a, uint32(b+dD<<2)))
	if fM < af {
		goto h
	}
	dE = dD
	dF = 0
	dG = fM
	ag = dE
	fN = dF
	fO = dG
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b+fN<<2))) = fO
	if int32(uint32(k-fJ)>>1) < ag {
		goto cN
	}
	fP = 1
	fQ = ag << (uint(fP) % 32)
	dH = fQ | fP
	dI = fQ + 2
	if dI < k {
		goto cO
	}
	dJ = dH
cP:
	fT = *(*int32)(unsafe.Add(a, uint32(b+dJ<<2)))
	if af <= fT {
		dE = dJ
		dF = ag
		dG = fT
		ag = dE
		fN = dF
		fO = dG
		goto cM
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(b+ag<<2))) = af
h:
	fU = bs + 4
	if fU != e {
		bs = fU
		goto cJ
	}
	goto cD
cK:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jJ < jK {
		goto cQ
	}
	fL = 1
cR:
	dD = fL
	goto cL
cQ:
	fL = 2
	goto cR
cO:
	fR = 2
	jL = *(*int32)(unsafe.Add(a, uint32(b+dH<<(uint(fR)%32))))
	jM = *(*int32)(unsafe.Add(a, uint32(b+dI<<(uint(fR)%32))))
	if jL < jM {
		goto cS
	}
	fS = dH
cT:
	dJ = fS
	goto cP
cS:
	fS = dI
	goto cT
cE:
	fV = e
	ah = k
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)))
	dK = 0
	dL = b
cV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fX = 1
	fY = dK << (uint(fX) % 32)
	fZ = fY | fX
	f0 = 2
	f1 = dL + dK<<(uint(f0)%32)
	bt = f1 + 4
	f2 = fY + f0
	if ah <= f2 {
		goto cW
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bt)))
	f3 = f1 + 8
	aj = *(*int32)(unsafe.Add(a, uint32(f3)))
	jO = base.B2i32(ai < aj)
	if ai < aj {
		goto cX
	}
	f4 = fZ
cY:
	if ai < aj {
		goto cZ
	}
	f5 = bt
c0:
	if aj < ai {
		goto c1
	}
	f6 = aj
c2:
	n = f5
	dM = f4
	f7 = f6
c3:
	*(*int32)(unsafe.Add(a, uint32(dL))) = f7
	if dM <= int32(uint32(ah-2)>>1) {
		dK = dM
		dL = n
		goto cV
	}
	bu = fV - 4
	if bu == n {
		goto c4
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(n))) = jP
	*(*int32)(unsafe.Add(a, uint32(bu))) = fW
	f8 = 2
	f9 = (n - b + 4) >> (uint(f8) % 32)
	if f9 < f8 {
		goto i
	}
	ga = 2
	gb = int32(uint32(f9-ga) >> 1)
	gc = b + gb<<(uint(ga)%32)
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if dN <= gd {
		goto i
	}
	dO = n
	dQ = gb
	dR = gd
	dT = gc
	ge = dO
	dP = dQ
	gf = dR
	dS = dT
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	if dP == 0 {
		goto c6
	}
	gg = 1
	gh = int32(uint32(dP-gg) >> (uint(gg) % 32))
	gi = b + gh<<2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	if gj < dN {
		dO = dS
		dQ = gh
		dR = gj
		dT = gi
		ge = dO
		dP = dQ
		gf = dR
		dS = dT
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(dS))) = dN
i:
	if 2 < ah {
		fV = bu
		ah = ah - 1
		goto cU
	}
	goto cF
cW:
	jN = *(*int32)(unsafe.Add(a, uint32(bt)))
	n = bt
	dM = fZ
	f7 = jN
	goto c3
cX:
	f4 = f2
	goto cY
cZ:
	f5 = f3
	goto c0
c1:
	f6 = ai
	goto c2
c4:
	*(*int32)(unsafe.Add(a, uint32(n))) = fW
	goto i
D:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if o < bv {
		goto c7
	}
	gk = o
c8:
	*(*int32)(unsafe.Add(a, uint32(j))) = gk
	if bv < o {
		goto c9
	}
	gl = o
da:
	*(*int32)(unsafe.Add(a, uint32(g))) = gl
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if bx < bw {
		goto db
	}
	gm = bx
dc:
	*(*int32)(unsafe.Add(a, uint32(j))) = gm
	jQ = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if bw < bx {
		goto dd
	}
	ak = bx
de:
	jR = base.B2i32(ak < by)
	if ak < by {
		goto df
	}
	gn = by
dg:
	*(*int32)(unsafe.Add(a, uint32(b))) = gn
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak < by {
		goto dh
	}
	gp = ak
di:
	*(*int32)(unsafe.Add(a, uint32(g))) = gp
	v = g - 4
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bA < bz {
		goto dj
	}
	gq = bA
dk:
	*(*int32)(unsafe.Add(a, uint32(aT))) = gq
	if bz < bA {
		goto dl
	}
	gr = bA
dm:
	*(*int32)(unsafe.Add(a, uint32(v))) = gr
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bC < bB {
		goto dn
	}
	gs = bC
do:
	*(*int32)(unsafe.Add(a, uint32(aT))) = gs
	jT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if bB < bC {
		goto dp
	}
	al = bC
dq:
	jU = base.B2i32(al < bD)
	if al < bD {
		goto dr
	}
	gt = bD
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gt
	jV = *(*int32)(unsafe.Add(a, uint32(v)))
	if al < bD {
		goto dt
	}
	gu = al
du:
	*(*int32)(unsafe.Add(a, uint32(v))) = gu
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bF < bE {
		goto dv
	}
	gv = bF
dw:
	*(*int32)(unsafe.Add(a, uint32(aS))) = gv
	if bE < bF {
		goto dx
	}
	gw = bF
dy:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gw
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH < bG {
		goto dz
	}
	gx = bH
dA:
	*(*int32)(unsafe.Add(a, uint32(aS))) = gx
	jW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bG < bH {
		goto dB
	}
	am = bH
dC:
	jX = base.B2i32(am < bI)
	if am < bI {
		goto dD
	}
	gy = bI
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gy
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	jY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if am < bI {
		goto dF
	}
	an = am
dG:
	if an < bJ {
		goto dH
	}
	ao = an
dI:
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	if p < ao {
		goto dJ
	}
	gz = p
dK:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gz
	if bJ < an {
		goto dL
	}
	C = an
dM:
	jZ = base.B2i32(p < C)
	if p < C {
		goto dN
	}
	gA = C
dO:
	*(*int32)(unsafe.Add(a, uint32(v))) = gA
	if ao < p {
		goto dP
	}
	gB = p
dQ:
	if p < C {
		goto dR
	}
	dU = gB
dS:
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	j0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	*(*int32)(unsafe.Add(a, uint32(g))) = j0
	goto Q
c7:
	gk = bv
	goto c8
c9:
	gl = bv
	goto da
db:
	gm = bw
	goto dc
dd:
	ak = bw
	goto de
df:
	gn = jQ
	goto dg
dh:
	gp = jS
	goto di
dj:
	gq = bz
	goto dk
dl:
	gr = bz
	goto dm
dn:
	gs = bB
	goto do
dp:
	al = bB
	goto dq
dr:
	gt = jT
	goto ds
dt:
	gu = jV
	goto du
dv:
	gv = bE
	goto dw
dx:
	gw = bE
	goto dy
dz:
	gx = bG
	goto dA
dB:
	am = bG
	goto dC
dD:
	gy = jW
	goto dE
dF:
	an = jY
	goto dG
dH:
	ao = bJ
	goto dI
dJ:
	gz = ao
	goto dK
dL:
	C = bJ
	goto dM
dN:
	gA = p
	goto dO
dP:
	gB = ao
	goto dQ
dR:
	dU = C
	goto dS
E:
	gC = bK
	goto F
G:
	gD = bK
	goto H
I:
	gE = bL
	goto J
K:
	ap = bL
	goto L
M:
	gF = j1
	goto N
O:
	gG = j3
	goto P
j:
	goto aa
R:
	D = b + 4
dT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(D) {
		w = D
		goto k
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if j6 <= q {
		D = D + 4
		goto dT
	}
	w = D
	goto k
T:
	gK = e
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dW = gK - 4
	j8 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if q < j8 {
		gK = dW
		goto dU
	}
	bO = dW
	goto U
V:
	j9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	ka = *(*int32)(unsafe.Add(a, uint32(w)))
	gL = j9
	dX = w
	dY = bO
	gM = ka
dV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gL
	*(*int32)(unsafe.Add(a, uint32(dY))) = gM
	gN = dX
dW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = gN + 4
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gO <= q {
		gN = ar
		goto dW
	}
	gP = dY
dX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = gP - 4
	gQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if q < gQ {
		gP = bP
		goto dX
	}
	if uint32(ar) < uint32(bP) {
		gL = gQ
		dX = ar
		dY = bP
		gM = gO
		goto dV
	}
	dZ = ar
	goto W
X:
	kb = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kb
	goto Y
ab:
	E = b + 4
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(E) {
		r = E
		goto l
	}
	kd = *(*int32)(unsafe.Add(a, uint32(E)))
	if kd <= f {
		E = E + 4
		goto dY
	}
	r = E
	goto l
ad:
	gS = e
dZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d2 = gS - 4
	kf = *(*int32)(unsafe.Add(a, uint32(d2)))
	if f < kf {
		gS = d2
		goto dZ
	}
	as = d2
	goto ae
af:
	kg = *(*int32)(unsafe.Add(a, uint32(r)))
	kh = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(r))) = kh
	*(*int32)(unsafe.Add(a, uint32(as))) = kg
	bQ = r + 4
	goto ag
ah:
	bR = bQ
	bS = d3
	er = eq
	es = eq
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if er == 0 {
		goto d1
	}
	c0 = er
d2:
	if es == 0 {
		goto d3
	}
	c1 = es
d4:
	i4 = 0
	if base.B2i32(c0 == i4)|base.B2i32(c1 == i4) != 0 {
		y = c0
		i = c1
		goto v
	}
	c2 = c0
	c3 = c1
d5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gV = 2
	gW = bR + base.I32_wrap_i64(base.I64_ctz(c2))<<(uint(gV)%32)
	kq = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = bS - base.I32_wrap_i64(base.I64_ctz(c3))<<(uint(gV)%32)
	kr = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = kr
	*(*int32)(unsafe.Add(a, uint32(gX))) = kq
	i5 = 1
	c4 = (c2 - i5) & c2
	c5 = (c3 - i5) & c3
	if c5 == 0 {
		y = c4
		i = c5
		goto v
	}
	if c4 != 0 {
		c2 = c4
		c3 = c5
		goto d5
	}
	y = c4
	i = c5
v:
	d4 = base.B2i32(i == 0)
	if i == 0 {
		goto d6
	}
	gY = 0
d7:
	at = bS + gY
	if y == 0 {
		goto d8
	}
	gZ = 0
d9:
	au = bR + gZ
	g0 = at - au
	if 504 < g0 {
		bR = au
		bS = at
		er = y
		es = i
		goto d0
	}
	g1 = g0 >> 2
	if y|i == 0 {
		g4 = au
		g5 = at
		g6 = d4
		i6 = i
		g7 = g1
		goto ai
	}
	g2 = g1 - 63
	g3 = 64
	if y == 0 {
		bT = au
		av = g2
		ha = at
		hb = d4
		i7 = i
		hc = g3
		goto aj
	}
	aw = au
	I = g2
	J = at
	hf = d4
	d6 = g3
	u = y
	ji = i
	goto ao
d1:
	iW = 0
	F = bR
	T = iW
	iX = iW
ea:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(F)))
	kj = *(*int32)(unsafe.Add(a, uint32(F+4)))
	kk = *(*int32)(unsafe.Add(a, uint32(F+8)))
	kl = *(*int32)(unsafe.Add(a, uint32(F+12)))
	iY = base.I64_extend_i32_u(base.B2i32(f <= ki))<<(uint(T)%64) | iX | base.I64_extend_i32_u(base.B2i32(f <= kj))<<(uint(T+1)%64) | base.I64_extend_i32_u(base.B2i32(f <= kk))<<(uint(T+2)%64) | base.I64_extend_i32_u(base.B2i32(f <= kl))<<(uint(T+3)%64)
	iZ = T + 4
	if iZ != 64 {
		F = F + 16
		T = iZ
		iX = iY
		goto ea
	}
	c0 = iY
	goto d2
d3:
	i0 = 0
	G = bS
	U = i0
	i1 = i0
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	km = *(*int32)(unsafe.Add(a, uint32(G)))
	kn = *(*int32)(unsafe.Add(a, uint32(G-4)))
	ko = *(*int32)(unsafe.Add(a, uint32(G-8)))
	kp = *(*int32)(unsafe.Add(a, uint32(G-12)))
	i2 = base.I64_extend_i32_u(base.B2i32(km < f))<<(uint(U)%64) | i1 | base.I64_extend_i32_u(base.B2i32(kn < f))<<(uint(U+1)%64) | base.I64_extend_i32_u(base.B2i32(ko < f))<<(uint(U+2)%64) | base.I64_extend_i32_u(base.B2i32(kp < f))<<(uint(U+3)%64)
	i3 = U + 4
	if i3 != 64 {
		G = G - 16
		U = i3
		i1 = i2
		goto eb
	}
	c1 = i2
	goto d4
d6:
	gY = -256
	goto d7
d8:
	gZ = 256
	goto d9
ak:
	ew = 0
	goto m
al:
	H = bT
	V = c6
	ja = c6
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ks = *(*int32)(unsafe.Add(a, uint32(H)))
	kt = *(*int32)(unsafe.Add(a, uint32(H+4)))
	ku = *(*int32)(unsafe.Add(a, uint32(H+8)))
	kv = *(*int32)(unsafe.Add(a, uint32(H+12)))
	et = base.I64_extend_i32_u(base.B2i32(f <= ks))<<(uint(V)%64) | ja | base.I64_extend_i32_u(base.B2i32(f <= kt))<<(uint(V+1)%64) | base.I64_extend_i32_u(base.B2i32(f <= ku))<<(uint(V+2)%64) | base.I64_extend_i32_u(base.B2i32(f <= kv))<<(uint(V+3)%64)
	hd = H + 16
	eu = V + 4
	if eu != i8&2147483644 {
		H = hd
		V = eu
		ja = et
		goto ec
	}
	if i9 == 0 {
		ew = et
		goto m
	}
	he = hd
	jb = eu
	jc = et
	goto am
p:
	ay = hq
	eB = jy
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jz = -1
	hr = base.I32_wrap_i64(base.I64_clz(eB)) ^ 63
	jA = eB & (jz<<(uint(base.I64_extend_i32_u(hr))%64) ^ jz)
	eb = aw + hp<<2 + hr<<2
	if eb != ay {
		goto ee
	}
ef:
	hs = ay - 4
	if base.B2i32(jA == 0) == 0 {
		ay = hs
		eB = jA
		goto ed
	}
	bU = hs + 4
	goto g
ap:
	kI = base.B2i32(u == 0)
	if u == 0 {
		goto eg
	}
	ea = 0
eh:
	if u == 0 {
		goto ei
	}
	hp = ea
	jy = u
	hq = J - I<<2
	goto p
aq:
	K = J
	W = c7
	jl = c7
ej:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kx = *(*int32)(unsafe.Add(a, uint32(K)))
	ky = *(*int32)(unsafe.Add(a, uint32(K-4)))
	kz = *(*int32)(unsafe.Add(a, uint32(K-8)))
	kA = *(*int32)(unsafe.Add(a, uint32(K-12)))
	ex = base.I64_extend_i32_u(base.B2i32(kx < f))<<(uint(W)%64) | jl | base.I64_extend_i32_u(base.B2i32(ky < f))<<(uint(W+1)%64) | base.I64_extend_i32_u(base.B2i32(kz < f))<<(uint(W+2)%64) | base.I64_extend_i32_u(base.B2i32(kA < f))<<(uint(W+3)%64)
	hg = K - 16
	ey = W + 4
	if ey != jj&2147483644 {
		K = hg
		W = ey
		jl = ex
		goto ej
	}
	if jk == 0 {
		aN = ex
		goto n
	}
	hh = hg
	jm = ey
	jn = ex
	goto ar
au:
	d8 = d6
	goto av
aw:
	hl = I
	goto ax
az:
	kG = *(*int32)(unsafe.Add(a, uint32(d9)))
	kH = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = kH
	*(*int32)(unsafe.Add(a, uint32(ax))) = kG
	goto aA
eg:
	ea = d6
	goto eh
ei:
	bU = aw + ea<<2
	goto g
ee:
	kJ = *(*int32)(unsafe.Add(a, uint32(eb)))
	kK = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = kK
	*(*int32)(unsafe.Add(a, uint32(ay))) = kJ
	goto ef
aB:
	kL = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kL
	goto aC
q:
	m.StepsLeft = c - 1
	Fn594(m, b, h, aq, gI)
	a = m.M
	c = m.StepsLeft
	aP = h + 4
	aQ = aq
	aR = 0
	goto f
d:
	x = 1
	goto b
aG:
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cd < cc {
		goto ek
	}
	hK = cd
el:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hK
	if cc < cd {
		goto em
	}
	hL = cd
en:
	*(*int32)(unsafe.Add(a, uint32(b))) = hL
	L = h - 4
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if cf < ce {
		goto eo
	}
	hM = cf
ep:
	*(*int32)(unsafe.Add(a, uint32(L))) = hM
	if ce < cf {
		goto eq
	}
	hN = cf
er:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hN
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ch < cg {
		goto es
	}
	hO = ch
et:
	*(*int32)(unsafe.Add(a, uint32(L))) = hO
	if cg < ch {
		goto eu
	}
	ci = ch
ev:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cj < ci {
		goto ew
	}
	hP = cj
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hP
	kO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ci < cj {
		goto ey
	}
	hQ = cj
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hQ
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if cl < ck {
		goto eA
	}
	hR = cl
eB:
	*(*int32)(unsafe.Add(a, uint32(L))) = hR
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB < cm {
		goto eC
	}
	aC = aB
eD:
	if ck < cl {
		goto eE
	}
	N = cl
eF:
	if N < aC {
		goto eG
	}
	hS = N
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hS
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cm < aB {
		goto eI
	}
	co = aB
eJ:
	if co < cn {
		goto eK
	}
	hT = cn
eL:
	*(*int32)(unsafe.Add(a, uint32(b))) = hT
	if aC < N {
		goto eM
	}
	cp = N
eN:
	if cn < co {
		goto eO
	}
	aD = cn
eP:
	if aD < cp {
		goto eQ
	}
	hU = aD
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hU
	if cp < aD {
		goto eS
	}
	hV = aD
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hV
	x = 1
	goto b
aF:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b4 < b3 {
		goto eU
	}
	hC = b4
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hC
	if b3 < b4 {
		goto eW
	}
	hD = b4
eX:
	*(*int32)(unsafe.Add(a, uint32(b))) = hD
	b5 = h - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b7 < b6 {
		goto eY
	}
	hE = b7
eZ:
	*(*int32)(unsafe.Add(a, uint32(b5))) = hE
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6 < b7 {
		goto e0
	}
	az = b7
e1:
	if az < b8 {
		goto e2
	}
	hF = az
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hF
	if b8 < az {
		goto e4
	}
	hG = az
e5:
	*(*int32)(unsafe.Add(a, uint32(b))) = hG
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ca < b9 {
		goto e6
	}
	hH = ca
e7:
	*(*int32)(unsafe.Add(a, uint32(b5))) = hH
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b9 < ca {
		goto e8
	}
	aA = ca
e9:
	if aA < cb {
		goto fa
	}
	hI = aA
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hI
	if cb < aA {
		goto fc
	}
	hJ = aA
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hJ
	x = 1
	goto b
aE:
	bW = h - 4
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bY < bX {
		goto fe
	}
	hx = bY
ff:
	*(*int32)(unsafe.Add(a, uint32(bW))) = hx
	if bX < bY {
		goto fg
	}
	hy = bY
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hy
	bZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b0 < bZ {
		goto fi
	}
	hz = b0
fj:
	*(*int32)(unsafe.Add(a, uint32(bW))) = hz
	if bZ < b0 {
		goto fk
	}
	b1 = b0
fl:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b2 < b1 {
		goto fm
	}
	hA = b2
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hA
	kN = *(*int32)(unsafe.Add(a, uint32(b)))
	if b1 < b2 {
		goto fo
	}
	hB = b2
fp:
	*(*int32)(unsafe.Add(a, uint32(b))) = hB
	x = 1
	goto b
aD:
	hu = h - 4
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(b)))
	if hw <= hv {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = hv
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw
	x = 1
	goto b
fe:
	hx = bX
	goto ff
fg:
	hy = bX
	goto fh
fi:
	hz = bZ
	goto fj
fk:
	b1 = bZ
	goto fl
fm:
	hA = b1
	goto fn
fo:
	hB = kN
	goto fp
eU:
	hC = b3
	goto eV
eW:
	hD = b3
	goto eX
eY:
	hE = b6
	goto eZ
e0:
	az = b6
	goto e1
e2:
	hF = b8
	goto e3
e4:
	hG = b8
	goto e5
e6:
	hH = b9
	goto e7
e8:
	aA = b9
	goto e9
fa:
	hI = cb
	goto fb
fc:
	hJ = cb
	goto fd
ek:
	hK = cc
	goto el
em:
	hL = cc
	goto en
eo:
	hM = ce
	goto ep
eq:
	hN = ce
	goto er
es:
	hO = cg
	goto et
eu:
	ci = cg
	goto ev
ew:
	hP = ci
	goto ex
ey:
	hQ = kO
	goto ez
eA:
	hR = ck
	goto eB
eC:
	aC = cm
	goto eD
eE:
	N = ck
	goto eF
eG:
	hS = aC
	goto eH
eI:
	co = cm
	goto eJ
eK:
	hT = aB
	goto eL
eM:
	cp = aC
	goto eN
eO:
	aD = co
	goto eP
eQ:
	hU = cp
	goto eR
eS:
	hV = N
	goto eT
aH:
	aE = cq
	goto aI
aJ:
	hW = aE
	goto aK
aL:
	O = cq
	goto aM
aN:
	hX = s
	goto aO
aP:
	hY = aE
	goto aQ
aR:
	hZ = O
	goto aS
r:
	ib = 4
	ic = aF + ib
	if ic != h {
		ec = aF
		ed = ic
		ef = ee + ib
		eh = ia
		h2 = ec
		aF = ed
		ee = ef
		eg = eh
		goto aT
	}
	goto d
e:
	S = 1
	goto c
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cK < cJ {
		goto fq
	}
	iu = cK
fr:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iu
	if cJ < cK {
		goto fs
	}
	iv = cK
ft:
	*(*int32)(unsafe.Add(a, uint32(d))) = iv
	P = e - 4
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if cM < cL {
		goto fu
	}
	iw = cM
fv:
	*(*int32)(unsafe.Add(a, uint32(P))) = iw
	if cL < cM {
		goto fw
	}
	ix = cM
fx:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ix
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cO < cN {
		goto fy
	}
	iy = cO
fz:
	*(*int32)(unsafe.Add(a, uint32(P))) = iy
	if cN < cO {
		goto fA
	}
	cP = cO
fB:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cQ < cP {
		goto fC
	}
	iz = cQ
fD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iz
	kR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cP < cQ {
		goto fE
	}
	iA = cQ
fF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iA
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if cS < cR {
		goto fG
	}
	iB = cS
fH:
	*(*int32)(unsafe.Add(a, uint32(P))) = iB
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI < cT {
		goto fI
	}
	aJ = aI
fJ:
	if cR < cS {
		goto fK
	}
	Q = cS
fL:
	if Q < aJ {
		goto fM
	}
	iC = Q
fN:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iC
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cT < aI {
		goto fO
	}
	cV = aI
fP:
	if cV < cU {
		goto fQ
	}
	iD = cU
fR:
	*(*int32)(unsafe.Add(a, uint32(d))) = iD
	if aJ < Q {
		goto fS
	}
	cW = Q
fT:
	if cU < cV {
		goto fU
	}
	aK = cU
fV:
	if aK < cW {
		goto fW
	}
	iE = aK
fX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iE
	if cW < aK {
		goto fY
	}
	iF = aK
fZ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iF
	S = 1
	goto c
aY:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cB < cA {
		goto f0
	}
	im = cB
f1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = im
	if cA < cB {
		goto f2
	}
	in = cB
f3:
	*(*int32)(unsafe.Add(a, uint32(d))) = in
	cC = e - 4
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cE < cD {
		goto f4
	}
	io = cE
f5:
	*(*int32)(unsafe.Add(a, uint32(cC))) = io
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if cD < cE {
		goto f6
	}
	aG = cE
f7:
	if aG < cF {
		goto f8
	}
	ip = aG
f9:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ip
	if cF < aG {
		goto ga
	}
	iq = aG
gb:
	*(*int32)(unsafe.Add(a, uint32(d))) = iq
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cH < cG {
		goto gc
	}
	ir = cH
gd:
	*(*int32)(unsafe.Add(a, uint32(cC))) = ir
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cG < cH {
		goto ge
	}
	aH = cH
gf:
	if aH < cI {
		goto gg
	}
	is = aH
gh:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = is
	if cI < aH {
		goto gi
	}
	it = aH
gj:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = it
	S = 1
	goto c
aX:
	ct = e - 4
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cv < cu {
		goto gk
	}
	ih = cv
gl:
	*(*int32)(unsafe.Add(a, uint32(ct))) = ih
	if cu < cv {
		goto gm
	}
	ii = cv
gn:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ii
	cw = *(*int32)(unsafe.Add(a, uint32(ct)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx < cw {
		goto gp
	}
	ij = cx
gq:
	*(*int32)(unsafe.Add(a, uint32(ct))) = ij
	if cw < cx {
		goto gr
	}
	cy = cx
gs:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cz < cy {
		goto gt
	}
	ik = cz
gu:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ik
	kQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy < cz {
		goto gv
	}
	il = cz
gw:
	*(*int32)(unsafe.Add(a, uint32(d))) = il
	S = 1
	goto c
aW:
	id = e - 4
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(d)))
	if ig <= ie {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ie
	*(*int32)(unsafe.Add(a, uint32(id))) = ig
	S = 1
	goto c
gk:
	ih = cu
	goto gl
gm:
	ii = cu
	goto gn
gp:
	ij = cw
	goto gq
gr:
	cy = cw
	goto gs
gt:
	ik = cy
	goto gu
gv:
	il = kQ
	goto gw
f0:
	im = cA
	goto f1
f2:
	in = cA
	goto f3
f4:
	io = cD
	goto f5
f6:
	aG = cD
	goto f7
f8:
	ip = cF
	goto f9
ga:
	iq = cF
	goto gb
gc:
	ir = cG
	goto gd
ge:
	aH = cG
	goto gf
gg:
	is = cI
	goto gh
gi:
	it = cI
	goto gj
fq:
	iu = cJ
	goto fr
fs:
	iv = cJ
	goto ft
fu:
	iw = cL
	goto fv
fw:
	ix = cL
	goto fx
fy:
	iy = cN
	goto fz
fA:
	cP = cN
	goto fB
fC:
	iz = cP
	goto fD
fE:
	iA = kR
	goto fF
fG:
	iB = cR
	goto fH
fI:
	aJ = cT
	goto fJ
fK:
	Q = cR
	goto fL
fM:
	iC = aJ
	goto fN
fO:
	cV = cT
	goto fP
fQ:
	iD = aI
	goto fR
fS:
	cW = aJ
	goto fT
fU:
	aK = cV
	goto fV
fW:
	iE = cW
	goto fX
fY:
	iF = Q
	goto fZ
a0:
	aL = cX
	goto a1
a2:
	iG = aL
	goto a3
a4:
	R = cX
	goto a5
a6:
	iH = t
	goto a7
a8:
	iI = aL
	goto a9
ba:
	iJ = R
	goto bb
s:
	iU = 4
	iV = aM + iU
	if iV != e {
		ej = aM
		ek = iV
		em = el + iU
		eo = iT
		iL = ej
		aM = ek
		el = em
		en = eo
		goto bc
	}
	goto e
bf:
	if x == 0 {
		aP = b
		e = h
		aQ = aq
		aR = Z
		goto f
	}
	goto a
	goto a
}
func Fn4729(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, rb, c, cp, gf, cq, gg, gh, gi, cr, rc, gj, gk, d, gl, rd int32
	var gm, cs, gn, ct, re, bp, bq, gp, gq, gr, br, gs, gt, gu, gv, rf int32
	var rg, aW, rh, ri, aX, z, cu, rj, cv, gw, cw, rk, cx, gx, rl, gy int32
	var cy, rm, B, gz, rn, ro, rp, gA, rq, rr, rs, gB, rt, ru, cz, rv int32
	var rw, rx, gC, ry, rz, rA, rB, rC, e, aY, rD, aA, rE, gD, gE, gF int32
	var gG, aB, rF, rG, gH, rH, rI, rJ, rK, ag, gI, bs, rL, rM, gJ, rN int32
	var rO, rP, rQ, rR, rS, rT, rU, rV, aZ, gK, gL, gM, cA, rW, gN, rX int32
	var a0, cB, rY, cC, gO, gP, gQ, L, I, rZ, r0, cD, gR, gS, gT, r1 int32
	var r2, r3, r4, r5, r6, cE, r7, r8, r9, sa, gU, gV, aC, gW, gX, gY int32
	var gZ, g0, sb, g1, g2, sc, ap, aD, aE, g3, sd, se, sf, sg, X, bt int32
	var sh, g4, si, g5, sj, g6, sk, sl, sm, g7, sn, so, sp, g8, sq, sr int32
	var cF, ss, st, su, g9, sv, ha, sw, sx, sy, hb, sz, sA, sB, hc, sC int32
	var sD, hd, sE, sF, cG, sG, sH, sI, he, sJ, sK, hf, sL, sM, cH, sN int32
	var sO, sP, hg, sQ, sR, hh, sS, sT, cI, sU, sV, sW, hi, sX, hj, hk int32
	var cJ, hl, hm, sY, sZ, hn, bu, k, s0, s1, s2, s3, cK, s4, s5, s6 int32
	var s7, s8, s9, ho, ta, tb, hp, hq, tc, td, te, hr, tf, tg, th, hs int32
	var ti, tj, cL, tk, tl, tm, ht, tn, hu, to, tp, tq, tr, ts, tt, tu int32
	var tv, tw, hv, hw, hx, tx, ty, tz, hy, tA, tB, tC, hz, tD, tE, cM int32
	var tF, tG, tH, hA, tI, hB, tJ, tK, cN, hC, tL, Y, tM, j, t, cO int32
	var tN, cP, hD, hE, hF, cQ, cR, tO, Z, tP, tQ, tR, a1, cS, tS, cT int32
	var tT, tU, hG, tV, hH, tW, cU, tX, tY, hI, hJ, tZ, cV, t0, t1, t2 int32
	var hK, p, aF, t3, t4, t5, t6, hL, hM, t7, t8, t9, hN, ua, ub, uc int32
	var hO, ud, ue, cW, uf, ug, uh, hP, ui, uj, uk, ul, um, hQ, hR, un int32
	var uo, up, hS, uq, ur, us, hT, ut, uu, cX, uv, uw, ux, hU, uy, uz int32
	var uA, uB, uC, hV, uD, uE, uF, uG, aG, uH, cY, a2, uI, a3, uJ, uK int32
	var uL, hW, uM, hX, cZ, uN, uO, hY, bv, uP, uQ, uR, hZ, bw, h0, c0 int32
	var uS, uT, c1, uU, uV, uW, h1, h2, h3, uX, uY, uZ, h4, u0, u1, u2 int32
	var h5, u3, u4, c2, u5, u6, u7, h6, u8, h7, u9, va, vb, c3, vc, vd int32
	var ve, vf, h8, h9, vg, N, aH, O, vh, vi, ia, vj, ib, ah, vk, c4 int32
	var ic, id, vl, vm, vn, vo, c5, vp, ie, vq, ig, vr, vs, vt, vu, vv int32
	var vw, vx, vy, ih, a4, c6, vz, vA, ii, vB, ij, vC, vD, vE, ik, vF int32
	var vG, vH, aa, J, ab, il, vI, vJ, g, bx, vK, c7, c8, vL, vM, im int32
	var vN, in, vO, io, c9, vP, ip, vQ, vR, vS, vT, vU, iq, ir, is, it int32
	var vV, vW, vX, vY, vZ, aq, da, v0, v1, by, v2, C, bz, v3, v4, v5 int32
	var P, bA, ar, v6, v7, a5, iu, v8, v9, iv, iw, wa, db, ix, bB, iy int32
	var dc, dd, iz, iA, iB, iC, wb, iD, iE, iF, iG, de, df, dg, iH, wc int32
	var iI, iJ, iK, dh, wd, as, we, wf, di, dj, wg, wh, iL, wi, iM, wj int32
	var iN, wk, wl, wm, iO, wn, iP, iQ, wo, wp, wq, iR, wr, ws, wt, iS int32
	var wu, wv, dk, ww, wx, wy, iT, wz, wA, wB, wC, wD, iU, bC, wE, wF int32
	var dl, wG, wH, wI, iV, a6, dm, wJ, l, iW, wK, wL, wM, iX, wN, wO int32
	var wP, wQ, wR, wS, wT, wU, wV, wW, wX, bD, ai, dn, u, wY, iY, iZ int32
	var i0, do, dp, wZ, ac, w0, w1, w2, a7, dq, w3, dr, w4, w5, i1, w6 int32
	var i2, w7, ds, w8, w9, i3, i4, xa, dt, xb, xc, xd, i5, q, xe, xf int32
	var xg, xh, du, i6, xi, xj, xk, i7, xl, xm, xn, i8, xo, xp, dv, xq int32
	var xr, xs, i9, xt, xu, xv, xw, xx, ja, at, jb, xy, xz, xA, jc, xB int32
	var xC, xD, xE, xF, bE, aI, xG, dw, xH, a8, xI, xJ, xK, jd, xL, je int32
	var dx, xM, xN, jf, xO, xP, xQ, xR, dy, jg, xS, xT, xU, jh, xV, xW int32
	var xX, ji, xY, xZ, dz, x0, x1, x2, jj, x3, x4, x5, x6, x7, jk, aJ int32
	var jl, x8, x9, ya, jm, yb, yc, yd, ye, jn, yf, yg, yh, jo, bF, jp int32
	var dA, yi, yj, dB, yk, yl, ym, jq, jr, js, yn, yo, yp, jt, yq, yr int32
	var ys, ju, yt, yu, dC, yv, yw, yx, jv, yy, jw, yz, yA, yB, jx, yC int32
	var jy, a9, ad, dD, yD, yE, jz, yF, jA, yG, jB, jC, yH, dE, yI, yJ int32
	var yK, dF, jD, yL, yM, yN, jE, yO, yP, yQ, jF, yR, yS, dG, yT, yU int32
	var yV, jG, yW, yX, yY, yZ, y0, jH, au, jI, y1, y2, y3, jJ, y4, y5 int32
	var y6, y7, y8, Q, y9, za, jK, zb, jL, aj, zc, dH, jM, jN, zd, ze int32
	var zf, zg, dI, zh, jO, zi, jP, zj, zk, zl, zm, zn, zo, zp, zq, jQ int32
	var ba, zr, zs, jR, zt, jS, zu, zv, zw, jT, ak, al, jU, dJ, zx, zy int32
	var h, bG, zz, dK, dL, zA, zB, jV, zC, jW, zD, jX, dM, zE, jY, zF int32
	var zG, zH, zI, zJ, jZ, j0, j1, j2, zK, zL, zM, zN, zO, bb, dN, zP int32
	var zQ, bH, dO, zR, j3, f, dP, zS, zT, j4, zU, zV, R, dQ, zW, j5 int32
	var zX, j6, dR, zY, zZ, j7, j8, z0, z1, j9, z2, ka, kb, z3, z4, dS int32
	var kc, kd, z5, z6, ke, z7, z8, bI, z9, Aa, Ab, Ac, Ad, kf, Ae, Af int32
	var Ag, A, dT, Ah, dU, kg, dV, Ai, dW, kh, ki, v, aK, dX, dY, Aj int32
	var Ak, bJ, Al, Am, kj, kk, kl, km, dZ, An, ae, Ao, Ap, Aq, bc, d0 int32
	var Ar, d1, As, At, kn, Au, ko, Av, d2, Aw, Ax, kp, kq, Ay, d3, Az int32
	var AA, AB, kr, D, d4, AC, ks, AD, kt, aL, AE, AF, AG, ku, kv, AH int32
	var AI, AJ, kw, AK, AL, AM, kx, AN, AO, d5, AP, AQ, AR, ky, AS, AT int32
	var AU, AV, AW, AX, AY, kz, kA, AZ, A0, A1, kB, A2, A3, A4, kC, A5 int32
	var A6, d6, A7, A8, A9, kD, Ba, Bb, Bc, Bd, Be, kE, d7, kF, Bf, Bg int32
	var Bh, kG, Bi, Bj, Bk, kH, Bl, Bm, d8, Bn, Bo, Bp, kI, Bq, Br, Bs int32
	var Bt, Bu, kJ, am, kK, Bv, Bw, Bx, kL, By, Bz, BA, BB, BC, BD, BE int32
	var BF, BG, kM, kN, BH, BI, BJ, kO, BK, BL, BM, kP, BN, BO, d9, BP int32
	var BQ, BR, kQ, BS, BT, BU, BV, BW, kR, bd, BX, BY, BZ, B0, B1, ea int32
	var kS, eb, ec, B2, B3, B4, ed, kT, ee, kU, B5, ef, eg, B6, B7, kV int32
	var kW, kX, B8, B9, Ca, kY, Cb, Cc, Cd, kZ, Ce, Cf, eh, Cg, Ch, Ci int32
	var k0, Cj, k1, Ck, Cl, Cm, Cn, Co, Cp, k2, k3, ei, k4, Cq, Cr, Cs int32
	var k5, k6, k7, Ct, Cu, Cv, k8, Cw, Cx, Cy, k9, Cz, CA, ej, CB, CC int32
	var CD, la, CE, lb, CF, CG, CH, lc, ek, CI, CJ, CK, CL, ld, le, lf int32
	var bK, aM, CM, aN, lg, CN, CO, lh, bL, li, CP, lj, lk, CQ, ll, CR int32
	var lm, ln, CS, CT, CU, CV, CW, bM, lo, bN, CX, CY, lp, CZ, C0, C1 int32
	var lq, C2, C3, el, C4, C5, C6, lr, C7, ls, C8, C9, Da, Db, lt, Dc int32
	var Dd, De, lu, Df, Dg, em, Dh, Di, Dj, lv, Dk, lw, Dl, Dm, en, lx int32
	var Dn, av, be, Do, r, ly, Dp, lz, lA, lB, Dq, Dr, bO, Ds, Dt, Du int32
	var S, Dv, lC, Dw, Dx, Dy, lD, bP, eo, ep, Dz, T, DA, DB, bQ, DC int32
	var DD, DE, eq, DF, DG, lE, DH, lF, er, DI, lG, es, lH, et, lI, lJ int32
	var DJ, eu, DK, DL, ev, DM, DN, DO, DP, DQ, lK, DR, lL, bf, DS, DT int32
	var w, DU, ew, DV, ex, lM, ey, DW, ez, lN, lO, DX, DY, DZ, D0, D1 int32
	var D2, D3, lP, bR, lQ, D4, D5, D6, lR, D7, D8, D9, lS, Ea, Eb, eA int32
	var Ec, Ed, Ee, lT, Ef, Eg, Eh, Ei, Ej, Ek, lU, lV, El, Em, En, lW int32
	var Eo, Ep, Eq, lX, Er, Es, eB, Et, Eu, Ev, lY, Ew, Ex, Ey, Ez, EA int32
	var lZ, eC, l1, EB, EC, ED, l2, EE, EF, EG, l3, EH, EI, eD, EJ, EK int32
	var EL, l4, EM, l5, EN, EO, l6, EP, eE, EQ, ER, aO, eF, l7, ES, ET int32
	var EU, EV, EW, EX, l8, EY, EZ, E0, E1, l9, bS, ma, E2, E3, E4, E5 int32
	var mb, E6, bT, mc, E7, E8, E9, md, Fa, Fb, Fc, me, Fd, Fe, eG, Ff int32
	var Fg, Fh, mf, Fi, Fj, Fk, Fl, Fm, mg, mh, Fn, Fo, Fp, mi, Fq, Fr int32
	var Fs, mj, Ft, Fu, eH, Fv, Fw, Fx, mk, Fy, Fz, FA, FB, FC, ml, FD int32
	var FE, FF, FG, mm, mn, FH, FI, FJ, mo, FK, FL, FM, mp, FN, FO, eI int32
	var FP, FQ, FR, mq, FS, mr, FT, FU, FV, ms, mt, FW, FX, FY, mu, FZ int32
	var F0, F1, mv, F2, F3, eJ, F4, F5, F6, mw, F7, mx, F8, F9, Ga, my int32
	var eK, Gb, Gc, Gd, Ge, Gf, bU, mz, bV, Gg, Gh, Gi, mA, Gj, Gk, Gl int32
	var mB, Gm, Gn, eL, Go, Gp, Gq, mC, Gr, Gs, Gt, Gu, Gv, Gw, Gx, mD int32
	var Gy, Gz, GA, mE, GB, GC, eM, GD, GE, GF, mF, GG, GH, GI, GJ, GK int32
	var mG, GL, GM, mH, GN, GO, GP, mI, GQ, GR, GS, mJ, GT, GU, eN, GV int32
	var GW, GX, mK, GY, GZ, G1, G2, mL, G3, mM, mN, G4, G5, G6, mO, G7 int32
	var G8, G9, mP, Ha, Hb, eO, Hc, Hd, He, mQ, Hf, mR, Hg, Hh, Hi, mS int32
	var Hj, aw, Hk, Hl, K, U, bW, eP, mT, Hm, mU, Hn, Ho, Hp, mV, mW int32
	var Hq, Hr, Hs, mX, Ht, Hu, Hv, mY, Hw, Hx, eQ, Hy, Hz, HA, mZ, HB int32
	var HC, HD, HE, HF, m0, m1, eR, HG, HH, m2, HI, HJ, HK, m3, HL, HM int32
	var HN, m4, HO, HP, eS, HQ, HR, HS, m5, HT, m6, HU, HV, HW, m7, HX int32
	var HY, HZ, m8, H0, H1, H2, bX, bY, bZ, m9, H3, na, H4, nb, H5, nc int32
	var b0, nd, H6, eT, H7, H8, eU, ne, H9, Ia, Ib, eV, Ic, nf, b1, ng int32
	var Id, eW, Ie, If, eX, nh, Ig, Ih, Ii, bg, ni, Ij, Ik, Il, nj, nk int32
	var ax, nl, Im, b2, In, Io, Ip, Iq, eY, eZ, Ir, nm, Is, nn, It, Iu int32
	var Iv, no, Iw, Ix, Iy, np, Iz, IA, e0, IB, IC, ID, nq, IE, IF, IG int32
	var IH, II, IJ, IK, nr, ns, nt, IL, IM, IN, nu, IO, IP, IQ, nv, IR int32
	var IS, e1, IT, IU, IV, nw, IW, nx, IX, IY, ny, IZ, b3, E, aP, e2 int32
	var I0, I1, nz, I2, I3, nA, I4, nB, I5, I6, aQ, e3, I7, I8, I9, e4 int32
	var e5, Ja, nC, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, nD, nE, Jj, Jk, Jl int32
	var nF, Jm, Jn, Jo, nG, Jp, Jq, e6, Jr, Js, Jt, nH, Ju, Jv, Jw, Jx int32
	var Jy, b4, nI, Jz, JA, JB, nJ, JC, JD, JE, nK, JF, JG, e7, JH, JI int32
	var JJ, nL, JK, JL, JM, JN, JO, JP, JQ, nM, b5, nN, b6, JR, nO, JS int32
	var JT, nP, JU, JV, JW, nQ, JX, JY, e8, JZ, J0, J1, nR, J2, J3, J4 int32
	var J5, J6, J7, J8, nS, J9, Ka, Kb, nT, Kc, Kd, e9, Ke, Kf, Kg, nU int32
	var Kh, Ki, Kj, Kk, Kl, Km, Kn, nV, nW, ay, nX, Ko, b7, Kp, Kq, Kr int32
	var Ks, fa, fb, Kt, nY, Ku, nZ, Kv, Kw, Kx, n0, Ky, Kz, KA, n1, KB int32
	var KC, fc, KD, KE, KF, n2, KG, KH, KI, KJ, KK, KL, KM, n3, n4, KN int32
	var KO, KP, n5, KQ, KR, KS, n6, KT, KU, fd, KV, KW, KX, n7, KY, n8 int32
	var KZ, K0, n9, K1, F, fe, ff, K2, K3, fg, K4, oa, ob, oc, K5, K6 int32
	var K7, od, K8, K9, La, oe, Lb, Lc, fh, Ld, Le, Lf, of, Lg, og, Lh int32
	var Li, oh, Lj, b8, H, bh, Lk, oi, fi, Ll, fj, oj, Lm, Ln, Lo, fk int32
	var Lp, ok, b9, ol, Lq, fl, Lr, Ls, fm, om, Lt, Lu, Lv, on, Lw, Lx int32
	var oo, ca, op, cb, Ly, oq, Lz, LA, or, LB, LC, LD, os, LE, LF, fn int32
	var LG, LH, LI, ot, LJ, LK, LL, LM, LN, LO, LP, ou, LQ, LR, LS, ov int32
	var LT, LU, fo, LV, LW, LX, ow, LY, LZ, L0, L2, L3, L9, Ma, ox, oy int32
	var az, oz, Mb, cc, Mc, Md, Me, Mf, fp, fq, Mg, oA, Mh, oB, Mi, Mj int32
	var Mk, oC, Ml, Mm, Mn, oD, Mo, Mp, fr, Mq, Mr, Ms, oE, Mt, Mu, Mv int32
	var Mw, Mx, My, Mz, oF, oG, oH, MA, MB, MC, oI, MD, ME, MF, oJ, MG int32
	var MH, fs, MI, MJ, MK, oK, ML, oL, MM, MN, oM, MO, G, MP, oN, MQ int32
	var MR, oO, oP, MS, MT, MU, oQ, MV, MW, MX, oR, MY, MZ, ft, M0, M1 int32
	var M2, oS, M3, M4, M5, M6, M7, oT, oU, oV, M8, M9, Na, oW, Nb, Nc int32
	var Nd, oX, Ne, Nf, fu, Ng, Nh, Ni, oY, Nj, Nk, Nl, Nm, Nn, cd, oZ int32
	var ce, No, Np, Nq, o0, Nr, Ns, Nt, o1, Nu, Nv, fv, Nw, Nx, Ny, o2 int32
	var Nz, o3, NA, NB, NC, ND, NE, o4, NF, NG, NH, o5, NI, NJ, fw, NK int32
	var NL, NM, o6, NN, o7, NO, NP, NQ, o8, o9, NR, pa, pb, o, n, NS int32
	var NT, NU, pc, NV, NW, NX, NY, NZ, aR, pd, pe, N0, pf, pg, N1, ph int32
	var N2, N3, N4, pi, bi, x, N5, fx, N6, fy, pj, fz, N7, fA, pk, y int32
	var fB, N8, pl, pm, pn, fC, fD, N9, af, Oa, Ob, Oc, bj, fE, Od, fF int32
	var Oe, Of, po, Og, pp, Oh, fG, Oi, Oj, pq, pr, Ok, fH, Ol, Om, On int32
	var ps, s, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, cf, pt, Ow, Ox, Oy, pu int32
	var Oz, OA, OB, pv, OC, pw, px, OD, OE, OF, py, OG, OH, OI, pz, OJ int32
	var OK, fI, OL, OM, ON, pA, OO, OP, OQ, OR, OS, OT, fJ, pB, OU, OV int32
	var OW, pC, OX, OY, OZ, pD, O0, O1, fK, O2, O3, O4, pE, O5, O6, O7 int32
	var O8, O9, pF, Pa, Pb, Pc, pG, Pd, Pe, Pf, Pg, Ph, Pi, fL, Pj, pH int32
	var pI, pJ, Pk, Pl, Pm, pK, Pn, Po, Pp, pL, Pq, Pr, fM, Ps, Pt, Pu int32
	var pM, Pv, Pw, Px, Py, Pz, pN, V, pO, PA, PB, PC, pP, cg, pQ, fN int32
	var PD, PE, fO, PF, PG, PH, pR, pS, pT, PI, PJ, PK, pU, PL, PM, PN int32
	var pV, PO, PP, fP, PQ, PR, PS, pW, PT, pX, PU, PV, PW, PX, ch, aS int32
	var PY, fQ, PZ, bk, P0, P1, P2, pY, P3, pZ, fR, P4, P5, p0, P6, P7 int32
	var P8, fS, P9, Qa, Qb, i, ci, Qc, fT, fU, Qd, Qe, p1, Qf, p2, Qg int32
	var p3, fV, Qh, p4, Qi, Qj, Qk, Ql, Qm, p5, p6, p7, p8, Qn, Qo, Qp int32
	var Qq, Qr, cj, Qs, Qt, Qu, Qv, Qw, Qx, fW, Qy, Qz, QA, p9, QB, QC int32
	var QD, QE, QF, QG, QH, QI, qa, QJ, QK, QL, qb, QM, QN, QO, qc, QP int32
	var QQ, fX, QR, QS, QT, qd, QU, qe, QV, QW, qf, QX, QY, fY, bl, QZ int32
	var Q0, qg, Q1, Q2, fZ, Q3, qh, Q4, Q5, Q6, qi, qj, ck, qk, Q7, Q8 int32
	var Q9, ql, Ra, Rb, Rc, qm, Rd, Re, f0, Rf, Rg, Rh, qn, Ri, Rj, Rk int32
	var Rl, Rm, cl, Rn, qo, qp, Ro, Rp, Rq, qq, Rr, Rs, Rt, qr, Ru, Rv int32
	var f1, Rw, Rx, Ry, qs, Rz, RA, RB, RC, RD, RE, aT, qt, RF, RG, RH int32
	var qu, RI, RJ, RK, qv, RL, RM, f2, RN, RO, RP, qw, RQ, RR, RS, RT int32
	var RU, qx, qy, RV, RW, RX, qz, RY, RZ, R0, qA, R1, R2, f3, R3, R4 int32
	var R5, qB, R6, qC, R7, R8, R9, qD, f4, qE, qF, Sa, Sb, Sc, qG, Sd int32
	var Se, Sf, qH, Sg, Sh, f5, Si, Sj, Sk, qI, Sl, qJ, Sm, Sn, So, qK int32
	var f6, qL, aU, an, Sp, Sq int32
	var ao, bm, qM, bn, qN, aV, cm, qO, qP, Sr, Ss, St, Su, qQ, Sv, qR int64
	var qS, Sw, Sx, f7, Sy, qT, Sz, cn, f8, qU, qV, f9, qW, qX, qY, qZ int64
	var ga, q0, q1, q2, q3, q4, q5, q6, q7, gb, SA, q8, gc, SB int64
	var co, bo, gd, q9, ra float64
	var ge float32
	_, _, _ = sh, si, wj
	W = 0
	rb = m.G0
	c = rb - 48
	m.G0 = c
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cp + gf
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cq + gf
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if gg == W {
		goto S
	}
	gh = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cq + gh
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cp + gh
	if gg != 4 {
		goto S
	}
	gi = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cq + gi
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cp + gi
S:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	rc = *(*int32)(unsafe.Add(a, uint32(cr)+48))
	*(*int32)(unsafe.Add(a, uint32(cr)+48)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cr + 48
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = rc
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	d = c + 12
	gl = c + 3
	rd = 0
	*(*uint8)(unsafe.Add(a, uint32(gl))) = uint8(rd)
	ao = *(*int64)(unsafe.Add(a, uint32(gk)))
	bm = ao & -4294967296
	if bm|4294967296 == -493921239040 {
		goto v
	}
	if bm == -541165879296 {
		goto aL
	}
	if 18446743528248705023 < uint64(ao) {
		goto F
	}
	co = base.F64_reinterpret_i64(ao)
	gm = 0
	if base.B2i32(base.F64_ge(co, float64(-9.223372036854776e+18)) == gm)|base.B2i32(9218868437227405311 < uint64(ao&9223372036854775807))|base.B2i32(base.F64_le(co, float64(9.223372036854775e+18)) == gm) != 0 {
		goto F
	}
	qM = base.I64_trunc_sat_f64_s(co)
	if 4294967294 < uint64(qM) {
		goto F
	}
	if base.F64_eq(co, base.F64_convert_i64_s(qM)) != 0 {
		goto v
	}
F:
	if bm == -541165879296 {
		goto T
	}
	if bm != -485331304448 {
		goto aM
	}
	gs = base.I32_wrap_i64(ao) | 4
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	aW = gs
G:
	switch aW & 7 {
	case 0:
		goto aN
	default:
	case 4:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	aX = 1
w:
	if aX == 0 {
		goto aO
	}
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	bn = *(*int64)(unsafe.Add(a, uint32(rl)))
	qN = bn & -4294967296
	if qN == -498216206336 {
		goto aP
	}
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if NU == 1 {
		goto aQ
	}
	QY = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	gc = *(*int64)(unsafe.Add(a, uint32(QY)))
	if gc&-4294967296 == -541165879296 {
		goto aR
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8531279
	aU = 0
	an = c
s:
	Sp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Sq = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(Sp))) = Sq
	m.G0 = an + 48
	m.StepsLeft = b
	return aU
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aX = 1
	goto w
W:
	m.StepsLeft = b - 1
	rf = Fn6727(m, gj, gk, d)
	a = m.M
	b = m.StepsLeft
	if rf == 0 {
		goto aS
	}
	rg = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = rg
	goto G
T:
	gt = base.I32_wrap_i64(ao)
	if gt < 0 {
		goto W
	}
	gu = 1
	gv = gt<<(uint(gu)%32) | gu
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	aW = gv
	goto G
aL:
	if ao&2147483648 == 0 {
		goto v
	}
	goto T
aM:
	if bm != -489626271744 {
		goto W
	}
	cs = base.I32_wrap_i64(ao)
	gn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if gn&8 == 0 {
		goto aT
	}
	bp = cs
	bq = gn
aU:
	if bq&512 == 0 {
		br = bp
		goto X
	}
	if bq&2048 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	gp = Fn5967(m, bp)
	a = m.M
	b = m.StepsLeft
	if gp < 0 {
		br = bp
		goto X
	}
	gq = gp
aW:
	gr = 1
	br = gq<<(uint(gr)%32) | gr
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	aW = br
	goto G
aT:
	m.StepsLeft = b - 1
	ct = Fn6706(m, gj, cs)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		re = *(*int32)(unsafe.Add(a, uint32(ct)))
		bp = ct
		bq = re
		goto aU
	}
	aX = 0
	goto w
aV:
	gq = int32(uint32(bq) >> 16)
	goto aW
aS:
	aX = 0
	goto w
U:
	ri = 1
	*(*uint8)(unsafe.Add(a, uint32(gl))) = uint8(ri)
	goto v
aN:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if rh&2 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	aX = 1
	goto w
aO:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(z)+1100)) = 0
	cu = z + 1104
	rj = *(*int32)(unsafe.Add(a, uint32(z)+1104))
	if cu == rj {
		goto aX
	}
aY:
	*(*int64)(unsafe.Add(a, uint32(z)+1120)) = -523986010112
	cw = z + 1128
	rk = *(*int32)(unsafe.Add(a, uint32(z)+1128))
	if cw == rk {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(z)+1140)) = 0
	aU = W
	an = c
	goto s
aX:
	*(*int64)(unsafe.Add(a, uint32(z)+1120)) = -523986010112
	cv = *(*int32)(unsafe.Add(a, uint32(z)+112))
	*(*int32)(unsafe.Add(a, uint32(z)+1104)) = cv + 3936
	gw = *(*int32)(unsafe.Add(a, uint32(cv)+3940))
	*(*int32)(unsafe.Add(a, uint32(z)+1108)) = gw
	*(*int32)(unsafe.Add(a, uint32(gw))) = cu
	*(*int32)(unsafe.Add(a, uint32(cv)+3940)) = cu
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(z)+1140)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(z)+112))
	*(*int32)(unsafe.Add(a, uint32(z)+1128)) = cx + 3816
	gx = *(*int32)(unsafe.Add(a, uint32(cx)+3820))
	*(*int32)(unsafe.Add(a, uint32(z)+1132)) = gx
	*(*int32)(unsafe.Add(a, uint32(gx))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx)+3820)) = cw
	goto a0
aP:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	rm = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = c + 36
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(bn)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cy + 12
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = rm
	B = l0 + 16
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gz == rn {
		goto a1
	}
	gA = gz
a2:
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rr = 0
	*(*uint8)(unsafe.Add(a, uint32(gA+rq))) = uint8(rr)
	rs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gB = rs + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gB
	cz = gB
a3:
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if rv == cz {
		goto a4
	}
	gC = cz
a5:
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rz = 0
	*(*uint8)(unsafe.Add(a, uint32(gC+ry))) = uint8(rz)
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rA + 1
a6:
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = rC + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	rD = *(*int32)(unsafe.Add(a, uint32(aY)))
	aA = *(*int32)(unsafe.Add(a, uint32(rD)))
	if base.B2i32(uint32(aA) < 25493792)|base.B2i32(25494656 <= uint32(aA)) != 0 {
		goto Y
	}
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	aV = *(*int64)(unsafe.Add(a, uint32(rE)))
	if 18446743536838639615 < uint64(aV) {
		goto Y
	}
	if 18446743532543672320 <= uint64(aV) {
		goto a7
	}
	gD = 1
	if 18446743528248705023 < uint64(aV) {
		ap = gD
		aD = W
		aE = aY
		goto o
	}
	bo = base.F64_reinterpret_i64(aV)
	gE = 0
	if base.B2i32(base.F64_ge(bo, float64(-9.223372036854776e+18)) == gE)|base.B2i32(9218868437227405311 < uint64(aV&9223372036854775807))|(base.B2i32(base.F64_le(bo, float64(9.223372036854775e+18)) == gE)|base.F64_ne(bo, base.F64_trunc(bo))) != 0 {
		ap = gD
		aD = W
		aE = aY
		goto o
	}
	cm = base.I64_trunc_sat_f64_s(bo)
a8:
	gF = 1
	if cm < 0 {
		ap = gF
		aD = W
		aE = aY
		goto o
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if gG != 0 {
		a0 = gG
		goto y
	}
	aB = 0
	rF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(rF-16))))
	if rG&8 != 0 {
		ag = aB
		goto m
	}
	qO = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if qO&-4294967296 == -515396075520 {
		ag = aB
		goto m
	}
	gH = base.I32_wrap_i64(qO)
	if gH == 0 {
		ag = aB
		goto m
	}
	qP = *(*int64)(unsafe.Add(a, uint32(gH+40)))
	if base.B2i32(qP&8 == 0) == 0 {
		goto a9
	}
	if qP&16 == 0 {
		ag = aB
		goto m
	}
	rH = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if rH != 0 {
		ag = aB
		goto m
	}
	rI = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if rI != 0 {
		ag = aB
		goto m
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if rJ != 0 {
		ag = 1
		goto m
	}
	rK = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	ag = base.B2i32(rK != 0)
m:
	gI = ag
ba:
	if gI != 0 {
		g1 = W
		g2 = 1
		goto Z
	}
	bs = 0
	rL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(rL-16))))
	if rM&8 == bs {
		a0 = bs
		goto y
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	rN = *(*int32)(unsafe.Add(a, uint32(gJ)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	if rP != 25489056 {
		a0 = bs
		goto y
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if rQ == 0 {
		a0 = bs
		goto y
	}
	rR = *(*int32)(unsafe.Add(a, uint32(gJ+16)))
	rS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rR)+8))))
	rT = *(*int32)(unsafe.Add(a, uint32(e+32)))
	rU = *(*int32)(unsafe.Add(a, uint32(e)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	aZ = *(*int32)(unsafe.Add(a, uint32(rV)))
	if base.B2i32(uint32(aZ) < 25493792)|base.B2i32(25494656 <= uint32(aZ)) != 0 {
		goto bb
	}
	gK = 25494368
	if uint32(aZ) < uint32(gK) {
		goto bc
	}
	gL = gK
bd:
	if uint32(aZ) < 25494080 {
		goto be
	}
	gM = gL
bf:
	cA = base.I32_div_s(aZ-gM, int32(24))
	if base.B2i32(14 < uint32(cA))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(cA)%32))&1 == 0) != 0 {
		goto bg
	}
	rW = *(*int32)(unsafe.Add(a, uint32(cA<<2)+uint32(_consts[1])))
	gN = rW
bh:
	rX = base.I32_div_u_s(rS-rT, gN)
	a0 = rX
y:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint64(base.I64_extend_i32_u(a0)) <= uint64(cm) {
		ap = gF
		aD = W
		aE = cB
		goto o
	}
	rY = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(rY)))
	gO = 25494368
	if uint32(cC) < uint32(gO) {
		goto bi
	}
	gP = gO
bj:
	if uint32(cC) < 25494080 {
		goto bk
	}
	gQ = gP
bl:
	if cC-gQ != 120 {
		ap = 0
		aD = W
		aE = cB
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	L = base.I32_wrap_i64(cm)
	I = c + 16
	rZ = *(*int32)(unsafe.Add(a, uint32(e)))
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	cD = *(*int32)(unsafe.Add(a, uint32(r0)))
	gR = 25494368
	if uint32(cD) < uint32(gR) {
		goto bm
	}
	gS = gR
bn:
	if uint32(cD) < 25494080 {
		goto bo
	}
	gT = gS
bp:
	r1 = base.I32_div_s(cD-gT, int32(24))
	switch r1 {
	case 0:
		goto bq
	case 1:
		goto br
	case 2:
		goto bs
	case 3:
		goto bt
	case 4:
		goto bu
	case 5:
		goto bv
	case 6:
		goto bw
	case 7:
		goto bx
	case 8:
		goto by
	case 9, 10:
		goto aa
	case 11:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599220
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	rt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rt)
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cz = ru
	goto a3
a1:
	m.StepsLeft = b - 1
	ro = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ro == 0 {
		goto bA
	}
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gA = rp
	goto a2
bB:
	rB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rB)
	goto a6
a4:
	m.StepsLeft = b - 1
	rw = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if rw == 0 {
		goto bB
	}
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gC = rx
	goto a5
a:
	NS = *(*int32)(unsafe.Add(a, uint32(n)+36))
	NT = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(NS))) = NT
	aU = o
	an = n
	goto s
Y:
	if gy == 3 {
		goto bC
	}
	hn = 2
bD:
	if uint32((gy-3)&255) < 2 {
		goto bE
	}
	bu = 0
bF:
	k = c + 44
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if s0 == 1 {
		goto bG
	}
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if GL&48 != 0 {
		goto ab
	}
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if uint32((GM-3)&255) < 2 {
		goto ab
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	GN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mH == GN {
		goto bH
	}
	mI = mH
bI:
	GQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	GR = 47
	*(*uint8)(unsafe.Add(a, uint32(mI+GQ))) = uint8(GR)
	GS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mJ = GS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mJ
	eN = mJ
bJ:
	GV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if GV == eN {
		goto bK
	}
	mK = eN
bL:
	GY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	GZ = 0
	*(*uint8)(unsafe.Add(a, uint32(mK+GY))) = uint8(GZ)
	G1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G1 + 1
bM:
	mL = 1
	G3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G3 + mL
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	mM = l0 + 16
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mN == G4 {
		goto bN
	}
	mO = mN
bO:
	G7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G8 = 56
	*(*uint8)(unsafe.Add(a, uint32(mO+G7))) = uint8(G8)
	G9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mP = G9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mP
	eO = mP
bP:
	Hc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Hc == eO {
		goto bQ
	}
	mQ = eO
bR:
	Hf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(mQ+Hf))) = uint8(mR)
	Hg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Hg + mR
bS:
	Hi = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	mS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Hi + mS
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, mS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8413454
	o = mL
	n = c
	goto a
o:
	g3 = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, g3, aE, 4, g3, 20)
	a = m.M
	b = m.StepsLeft
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	se = Fn4731(m, l0, sd, 1, ap)
	a = m.M
	b = m.StepsLeft
	sf = *(*int32)(unsafe.Add(a, uint32(e)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	X = *(*int32)(unsafe.Add(a, uint32(sg)))
	bt = 25494368
	sh = base.B2i32(uint32(X) < uint32(bt))
	if uint32(X) < uint32(bt) {
		goto bT
	}
	g4 = bt
bU:
	si = base.B2i32(uint32(X) < 25494080)
	if uint32(X) < 25494080 {
		goto bV
	}
	g5 = g4
bW:
	sj = base.I32_div_s(X-g5, int32(24))
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g6 == sk {
		goto bX
	}
	g7 = g6
bY:
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	so = 14
	*(*uint8)(unsafe.Add(a, uint32(g7+sn))) = uint8(so)
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g8 = sp + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g8
	cF = g8
bZ:
	ss = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ss == cF {
		goto b0
	}
	g9 = cF
b1:
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ha = 1
	*(*uint8)(unsafe.Add(a, uint32(g9+sv))) = uint8(ha)
	sw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = sw + ha
b2:
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = sy + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, se)
	a = m.M
	b = m.StepsLeft
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hb == sz {
		goto b3
	}
	hc = hb
b4:
	sC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(hc+sC))) = uint8(sj)
	sD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hd = sD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hd
	cG = hd
b5:
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if sG == cG {
		goto b6
	}
	he = cG
b7:
	sJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(he+sJ))) = uint8(ap)
	sK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hf = sK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hf
	cH = hf
b8:
	sN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if sN == cH {
		goto b9
	}
	hg = cH
ca:
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(hg+sQ))) = uint8(aD)
	sR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hh = sR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hh
	cI = hh
cb:
	sU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if sU == cI {
		goto cc
	}
	hi = cI
cd:
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hj = 2
	if uint32(X) < uint32(bt) {
		goto ce
	}
	hk = hj
cf:
	if uint32(X) < 25494080 {
		goto cg
	}
	cJ = hk
ch:
	if uint32(X) < 25494080 {
		goto ci
	}
	hl = cJ
cj:
	if 25493792 <= uint32(X) {
		goto ck
	}
	hm = cJ
cl:
	*(*uint8)(unsafe.Add(a, uint32(hi+sX))) = uint8(hm)
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = sY + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8414022
	o = 1
	n = c
	goto a
a7:
	cm = base.I64_extend32_s(aV)
	goto a8
Z:
	sc = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = g2
	aD = g1
	aE = sc
	goto o
a9:
	gI = 1
	goto ba
bg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	gN = 1
	goto bh
bc:
	gL = 25494080
	goto bd
be:
	gM = 25493792
	goto bf
bi:
	gP = 25494080
	goto bj
bk:
	gQ = 25493792
	goto bl
H:
	Sx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	g1 = base.B2i32(uint64(Sx) < 18446743528248705024)
	g2 = 0
	goto Z
aa:
	goto H
i:
	goto aa
bq:
	sb = *(*int32)(unsafe.Add(a, uint32(e+40)))
	Sw = int64(*(*int8)(unsafe.Add(a, uint32(sb+L))))
	*(*int64)(unsafe.Add(a, uint32(I))) = Sw&4294967295 | -541165879296
	goto i
bz:
	sa = *(*int32)(unsafe.Add(a, uint32(e+40)))
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(sa+L<<1))))
	gV = gU << 16 & -2147483648
	aC = gU & 32767
	if aC != 0 {
		goto cn
	}
	g0 = gV
co:
	qR = base.I64_extend_i32_u(g0) << 32
	ra = base.F64_reinterpret_i64(qR)
	if base.F64_ne(ra, ra) != 0 {
		goto cp
	}
	qS = qR
cq:
	*(*int64)(unsafe.Add(a, uint32(I))) = qS
	goto i
by:
	r9 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	Sv = int64(*(*uint8)(unsafe.Add(a, uint32(r9+L))))
	*(*int64)(unsafe.Add(a, uint32(I))) = Sv | -541165879296
	goto i
bx:
	r8 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	gd = *(*float64)(unsafe.Add(a, uint32(r8+L<<3)))
	if base.F64_ne(gd, gd) != 0 {
		goto cr
	}
	q9 = gd
cs:
	*(*float64)(unsafe.Add(a, uint32(I))) = q9
	goto i
bw:
	r7 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	ge = *(*float32)(unsafe.Add(a, uint32(r7+L<<2)))
	if base.F32_eq(ge, ge) != 0 {
		goto ct
	}
	*(*float64)(unsafe.Add(a, uint32(I))) = math.Float64frombits(uint64(0x7ff8000000000000))
	goto i
bv:
	r6 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	cE = *(*int32)(unsafe.Add(a, uint32(r6+L<<2)))
	if cE < 0 {
		goto cu
	}
	qQ = base.I64_extend_i32_u(cE) | -541165879296
cv:
	*(*int64)(unsafe.Add(a, uint32(I))) = qQ
	goto i
bu:
	r5 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	Su = int64(*(*uint32)(unsafe.Add(a, uint32(r5+L<<2))))
	*(*int64)(unsafe.Add(a, uint32(I))) = Su | -541165879296
	goto i
bt:
	r4 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	St = int64(*(*uint16)(unsafe.Add(a, uint32(r4+L<<1))))
	*(*int64)(unsafe.Add(a, uint32(I))) = St | -541165879296
	goto H
bs:
	r3 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	Ss = int64(*(*int16)(unsafe.Add(a, uint32(r3+L<<1))))
	*(*int64)(unsafe.Add(a, uint32(I))) = Ss&4294967295 | -541165879296
	goto H
br:
	r2 = *(*int32)(unsafe.Add(a, uint32(e+40)))
	Sr = int64(*(*uint8)(unsafe.Add(a, uint32(r2+L))))
	*(*int64)(unsafe.Add(a, uint32(I))) = Sr | -541165879296
	goto i
bm:
	gS = 25494080
	goto bn
bo:
	gT = 25493792
	goto bp
cu:
	qQ = base.I64_reinterpret_f64(base.F64_convert_i32_u(cE))
	goto cv
ct:
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_promote_f32(ge)
	goto i
cr:
	q9 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto cs
cn:
	gW = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(aC)))%32)) | int64(gV))
	if uint32(aC) <= 1023 {
		goto cw
	}
	gY = gW
	gZ = aC
cx:
	g0 = gY + gZ<<10
	goto co
cw:
	gX = base.I32_clz(aC) - 21
	gY = gW - gX<<20
	gZ = aC << (uint(gX) % 32)
	goto cx
cp:
	qS = 9221120237041090560
	goto cq
bT:
	g4 = 25494080
	goto bU
bV:
	g5 = 25493792
	goto bW
cy:
	sq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sq)
	sr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cF = sr
	goto bZ
bX:
	m.StepsLeft = b - 1
	sl = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sl == 0 {
		goto cy
	}
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g7 = sm
	goto bY
cz:
	sx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sx)
	goto b2
b0:
	m.StepsLeft = b - 1
	st = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if st == 0 {
		goto cz
	}
	su = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g9 = su
	goto b1
cA:
	sE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sE)
	sF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cG = sF
	goto b5
b3:
	m.StepsLeft = b - 1
	sA = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sA == 0 {
		goto cA
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hc = sB
	goto b4
cB:
	sL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sL)
	sM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cH = sM
	goto b8
b6:
	m.StepsLeft = b - 1
	sH = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sH == 0 {
		goto cB
	}
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	he = sI
	goto b7
cC:
	sS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sS)
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cI = sT
	goto cb
b9:
	m.StepsLeft = b - 1
	sO = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sO == 0 {
		goto cC
	}
	sP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hg = sP
	goto ca
cD:
	sZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sZ)
	goto cm
cc:
	m.StepsLeft = b - 1
	sV = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sV == 0 {
		goto cD
	}
	sW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hi = sW
	goto cd
ce:
	hk = 1
	goto cf
cg:
	cJ = hj
	goto ch
ci:
	hl = 0
	goto cj
ck:
	hm = hl
	goto cl
bC:
	hn = 1
	goto bD
bE:
	bu = hn
	goto bF
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8531279
	o = 0
	n = c
	goto a
bG:
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+112))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[2])))
	cK = *(*int32)(unsafe.Add(a, uint32(s3)+1004))
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cK != s4 {
		goto z
	}
	if aA == 25358736 {
		goto cE
	}
	if base.B2i32(aA != 25454128)&base.B2i32(aA != 25454104) != 0 {
		goto z
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if tq&1 != 0 {
		goto z
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch tr {
	case 0, 3:
		hv = aA
		goto cF
	default:
	}
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, ts, cK)
	a = m.M
	b = m.StepsLeft
	tt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	hv = tw
cF:
	if hv == 25454128 {
		goto cG
	}
	hw = 11
cH:
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, hw, 25)
	a = m.M
	b = m.StepsLeft
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hx == tx {
		goto cI
	}
	hy = hx
cJ:
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tB = 22
	*(*uint8)(unsafe.Add(a, uint32(hy+tA))) = uint8(tB)
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hz = tC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hz
	cM = hz
cK:
	tF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if tF == cM {
		goto cL
	}
	hA = cM
cM:
	tI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hB = 1
	*(*uint8)(unsafe.Add(a, uint32(hA+tI))) = uint8(hB)
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = tJ + hB
cN:
	cN = 8489397
ad:
	hC = 1
	tL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = tL + hC
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = cN
	o = hC
	n = c
	goto a
z:
	Y = 1
	tM = m.G0
	j = tM - 32
	m.G0 = j
	t = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = t
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(t)
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	tN = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = 12
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = j + cP
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cO + cP
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = tN
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	hE = *(*int32)(unsafe.Add(a, uint32(k)))
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = j + 20
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	tO = m.G0
	Z = tO - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = t
	*(*uint16)(unsafe.Add(a, uint32(Z)+8)) = uint16(t)
	m.StepsLeft = b - 1
	tP = Fn6859(m, hD, hE, hF, Z+cP, Z+4)
	a = m.M
	b = m.StepsLeft
	if tP == t {
		p = t
		goto b
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	switch tQ {
	case 0:
		goto cO
	case 1:
		goto cP
	default:
		p = t
	}
b:
	m.G0 = Z + 16
	switch p - 1 {
	case 0, 1:
		goto cQ
	case 2, 3:
		goto cR
	default:
		da = p
	}
ae:
	v0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v1
	m.G0 = j + 32
	if da != 0 {
		o = Y
		n = c
		goto a
	}
	by = 0
	v2 = m.G0
	C = v2 - 16
	m.G0 = C
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	v3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(v3)+4)))
	if v4&48 != 0 {
		a6 = by
		goto A
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if v5 != 25372916 {
		a6 = by
		goto A
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = P
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(P)
	bA = *(*int32)(unsafe.Add(a, uint32(bz+32)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+32)))
	if v6 == P {
		as = P
		goto p
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if v7 == 0 {
		as = P
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	iu = ar & 7
	if iu != 0 {
		goto cS
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	iv = 192
	if v9&iv == iv {
		goto cT
	}
	iw = 20
cU:
	wa = *(*int32)(unsafe.Add(a, uint32(ar+iw)))
	db = wa
af:
	ix = db * -1640531527
	if uint32(ix) <= 1 {
		goto cV
	}
	bB = ix & -2
cW:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+8)))
	dc = int32(uint32(bB) >> (uint(iy) % 32))
	dd = *(*int32)(unsafe.Add(a, uint32(a5+dc<<2)))
	if dd == 0 {
		as = P
		goto p
	}
	iz = 32 - iy
	if a5 != 0 {
		goto cX
	}
	iA = 0
cY:
	iB = a5 + iA<<2
	if bB == dd&-2 {
		goto cZ
	}
c0:
	iD = -1
	iE = int32(int64(iD<<(uint(iz)%32)) ^ int64(iD))
	iF = iE & (dc + 1)
	iG = *(*int32)(unsafe.Add(a, uint32(a5+iF<<2)))
	if iG == 0 {
		as = P
		goto p
	}
	de = 2
	df = iG
	dg = iF
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB == df&-2 {
		goto c2
	}
c3:
	iI = (de + dg) & iE
	iJ = *(*int32)(unsafe.Add(a, uint32(a5+iI<<2)))
	if iJ != 0 {
		de = de + 1
		df = iJ
		dg = iI
		goto c1
	}
	as = P
p:
	if as == 0 {
		a6 = by
		goto A
	}
	we = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if we == 0 {
		goto j
	}
	wf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	di = int32(uint32(wf) >> 8)
	dj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	wg = *(*int32)(unsafe.Add(a, uint32(dj)))
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+4))
	iL = int32(uint32(wh)>>6) & 31
	if uint32(di) < uint32(iL) {
		goto c4
	}
	wi = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	iM = wi + (di-iL)<<3
c5:
	cn = *(*int64)(unsafe.Add(a, uint32(iM)))
	wj = base.B2i32(cn&-4294967296 == -506806140928)
	if cn&-4294967296 == -506806140928 {
		goto c6
	}
	iN = 0
c7:
	if iN != 0 {
		goto x
	}
	if cn&-4294967296 == -506806140928 {
		a6 = by
		goto A
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch wk {
	case 0, 3:
		goto c8
	default:
	}
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	wm = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, wl, wm)
	a = m.M
	b = m.StepsLeft
c8:
	iO = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, iO, bz, 6, iO, 56)
	a = m.M
	b = m.StepsLeft
	wn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iP = l0 + 16
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if iQ == wo {
		goto c9
	}
	iR = iQ
da:
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ws = 101
	*(*uint8)(unsafe.Add(a, uint32(iR+wr))) = uint8(ws)
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iS = wt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iS
	dk = iS
db:
	ww = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ww == dk {
		goto dc
	}
	iT = dk
dd:
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wA = 0
	*(*uint8)(unsafe.Add(a, uint32(iT+wz))) = uint8(wA)
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wB + 1
de:
	wD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	iU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = wD + iU
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bC + iU
	m.StepsLeft = b - 1
	Fn4706(m, l0, bC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(wn), 5)
	a = m.M
	b = m.StepsLeft
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if wE == 0 {
		goto j
	}
	wF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dl = int32(uint32(wF) >> 8)
	wG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+4))
	iV = int32(uint32(wI)>>6) & 31
	if uint32(dl) < uint32(iV) {
		goto df
	}
	m.StepsLeft = b - 1
	Fn11169(m, l0, bC, (dl-iV)<<3, 0, 1, 7)
	a = m.M
	b = m.StepsLeft
dg:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8521138
	a6 = 1
A:
	m.G0 = C + 16
	if a6 != 0 {
		o = Y
		n = c
		goto a
	}
	dm = 0
	wJ = m.G0
	l = wJ - 32
	m.G0 = l
	iW = *(*int32)(unsafe.Add(a, uint32(k)))
	wK = *(*int32)(unsafe.Add(a, uint32(iW&-1048576)+4))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)+672))
	wM = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(wM)))
	wN = *(*int32)(unsafe.Add(a, uint32(iX)))
	if wL != wN {
		bH = dm
		goto I
	}
	wO = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+72))
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+12))
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+4))
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+72))
	if wP != wW {
		bH = dm
		goto I
	}
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if wX == 1 {
		bH = dm
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	ai = *(*int32)(unsafe.Add(a, uint32(bD)+88))
	dn = 12
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bD + dn
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = u
	wY = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = l + 20
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = wY
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(u)
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	iZ = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	do = l + 28
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	wZ = m.G0
	ac = wZ - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = u
	*(*uint16)(unsafe.Add(a, uint32(ac)+8)) = uint16(u)
	m.StepsLeft = b - 1
	w0 = Fn6859(m, iY, iZ, i0, ac+dn, ac+4)
	a = m.M
	b = m.StepsLeft
	if w0 == u {
		q = u
		goto c
	}
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	switch w1 {
	case 0:
		goto dh
	case 1:
		goto di
	default:
		q = u
	}
c:
	m.G0 = ac + 16
	switch q - 1 {
	case 0:
		goto dj
	case 1:
		goto dk
	case 2, 3:
		goto dl
	default:
		dN = q
	}
ag:
	zP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	zQ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(zP))) = zQ
	bH = dN
I:
	m.G0 = l + 32
	if bH != 0 {
		o = Y
		n = c
		goto a
	}
	dO = 0
	zR = m.G0
	j3 = 48
	f = zR - j3
	m.G0 = f
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	zS = *(*int32)(unsafe.Add(a, uint32(dP)))
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(zS)+4)))
	if zT&j3 != 0 {
		bK = dO
		goto J
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	zU = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if base.B2i32(zU != 25437567)|base.B2i32(j4 != 25436520) != 0 {
		bK = dO
		goto J
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if zV == 1 {
		bK = dO
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(dP+16)))
	if R == 0 {
		goto q
	}
	dQ = R & -1048576
	zW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if zW != 0 {
		goto q
	}
	j5 = dQ - -64
	zX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j5+int32(uint32(R)>>6)&16380-256)))))
	j6 = int32(uint32(R) >> 3)
	if int32(uint32(zX)>>(uint(j6)%32))&1 != 0 {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+32))
	zY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dR)+8))))
	if zY != 0 {
		goto dm
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if z2 == 1 {
		goto q
	}
	ka = 1
	kb = j6&131071 + ka
	z3 = 0
	z4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j5+int32(uint32(kb)>>3)&32764-256)))))
	if int32(uint32(z4)>>(uint(kb)%32))&ka == z3 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3593(m, R)
	a = m.M
	b = m.StepsLeft
q:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	kc = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = f + 36
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = R
	kd = dS + 12
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = kd
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = kc
	z5 = *(*int32)(unsafe.Add(a, uint32(R)))
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	ke = *(*int32)(unsafe.Add(a, uint32(z6)+4))
	z7 = *(*int32)(unsafe.Add(a, uint32(ke)))
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	z9 = *(*int32)(unsafe.Add(a, uint32(bI)+88))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	if z8 == Ab {
		goto dn
	}
	ld = 0
	le = kc
	lf = kd
do:
	*(*int32)(unsafe.Add(a, uint32(lf))) = le
	bK = ld
J:
	m.G0 = f + 48
	if bK != 0 {
		o = Y
		n = c
		goto a
	}
	aM = 0
	CM = m.G0
	aN = CM - 16
	m.G0 = aN
	lg = *(*int32)(unsafe.Add(a, uint32(k)))
	CN = *(*int32)(unsafe.Add(a, uint32(lg)))
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	lh = *(*int32)(unsafe.Add(a, uint32(CO)))
	if base.B2i32(lh != 25515568)&base.B2i32(lh != 25515592) != 0 {
		av = aM
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	li = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	CP = *(*int32)(unsafe.Add(a, uint32(li)+112))
	lj = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[2])))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+1004))
	if bL != lk {
		goto dp
	}
dq:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ll
	*(*uint16)(unsafe.Add(a, uint32(aN)+8)) = uint16(ll)
	m.StepsLeft = b - 1
	CR = Fn6859(m, li, lg, bL, aN+12, aN+4)
	a = m.M
	b = m.StepsLeft
	if CR != 0 {
		av = aM
		goto r
	}
	lm = *(*int32)(unsafe.Add(a, uint32(k)))
	qW = *(*int64)(unsafe.Add(a, uint32(lm+16)))
	ln = base.B2i32(bL != lk)
	if ln == 0 {
		goto dr
	}
	if qW&8192 != 0 {
		av = aM
		goto r
	}
ds:
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch CU {
	case 0, 3:
		goto dt
	default:
	}
	CV = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	CW = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, CV, CW)
	a = m.M
	b = m.StepsLeft
dt:
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, 13, 25)
	a = m.M
	b = m.StepsLeft
	bM = l0 + 16
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ln == 0 {
		goto du
	}
	if bN == lo {
		goto dv
	}
	lt = bN
dw:
	Dc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Dd = 25
	*(*uint8)(unsafe.Add(a, uint32(lt+Dc))) = uint8(Dd)
	De = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lu = De + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lu
	em = lu
dx:
	Dh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Dh == em {
		goto dy
	}
	lv = em
dz:
	Dk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(lv+Dk))) = uint8(lw)
	Dl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Dl + lw
dA:
	en = 8511908
ah:
	lx = 1
	Dn = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Dn + lx
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = en
	av = lx
r:
	m.G0 = aN + 16
	if av != 0 {
		o = Y
		n = c
		goto a
	}
	be = 0
	Do = m.G0
	r = Do - 32
	m.G0 = r
	ly = *(*int32)(unsafe.Add(a, uint32(k)))
	Dp = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(Dp)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	if base.B2i32(lA != 25454128)&base.B2i32(lA != 25454104) != 0 {
		aO = be
		goto t
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d)))
	if lB&7 != 4 {
		aO = be
		goto t
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(lB&-8)+4))
	if Dq != 1 {
		aO = be
		goto t
	}
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(ly+16))))
	if Dr&2 != 0 {
		aO = be
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Ds = *(*int32)(unsafe.Add(a, uint32(bO)+88))
	Dt = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	if Ds != Dt {
		aO = be
		goto t
	}
	Du = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	*(*int32)(unsafe.Add(a, uint32(bO)+52)) = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(r))) = bO + 52
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Du
	S = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Dv = *(*int32)(unsafe.Add(a, uint32(S)+112))
	lC = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = S + 24
	Dw = *(*int32)(unsafe.Add(a, uint32(lC)+1984))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = Dw
	Dx = *(*int32)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = r + 20
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = Dx
	Dy = *(*int32)(unsafe.Add(a, uint32(S)+88))
	lD = Dy + 72
	bP = lC + 372
	eo = r + 28
	ep = r + 8
	Dz = m.G0
	T = Dz - 16
	m.G0 = T
	DA = *(*int32)(unsafe.Add(a, uint32(lD)))
	DB = *(*int32)(unsafe.Add(a, uint32(DA+56)))
	bQ = *(*int32)(unsafe.Add(a, uint32(DB)+844))
	DC = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.StepsLeft = b - 1
	Fn6985(m, T, bQ, S, DC)
	a = m.M
	b = m.StepsLeft
	DD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if DD != 0 {
		goto dB
	}
	eu = *(*int32)(unsafe.Add(a, uint32(S)+84))
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+1304)))
	DL = 1
	*(*uint8)(unsafe.Add(a, uint32(eu)+1304)) = uint8(DL)
	ev = *(*int32)(unsafe.Add(a, uint32(S)+112))
	DM = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.StepsLeft = b - 1
	Fn5688(m, T, ev, DM)
	a = m.M
	b = m.StepsLeft
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if DN == 0 {
		goto dC
	}
	DO = *(*int32)(unsafe.Add(a, uint32(ev)+376))
	DP = *(*int32)(unsafe.Add(a, uint32(ev)+372))
	DQ = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	lK = Fn3241(m, DO, S, DP+8, DQ, eo)
	a = m.M
	b = m.StepsLeft
	if lK != 0 {
		goto dD
	}
	lL = 0
dE:
	*(*uint8)(unsafe.Add(a, uint32(eu)+1304)) = uint8(DK)
	bf = lL
B:
	m.G0 = T + 16
	DS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	DT = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(DS))) = DT
	if bf == 0 {
		goto dF
	}
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch DX {
	case 0, 3:
		goto dG
	default:
	}
	DY = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	DZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, DY, DZ)
	a = m.M
	b = m.StepsLeft
dG:
	D0 = *(*int32)(unsafe.Add(a, uint32(k)))
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)))
	if D3 == 25454128 {
		goto dH
	}
	lP = 11
dI:
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, lP, 25)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, 2, 99)
	a = m.M
	b = m.StepsLeft
	bR = l0 + 16
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lQ == D4 {
		goto dJ
	}
	lR = lQ
dK:
	D7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D8 = 100
	*(*uint8)(unsafe.Add(a, uint32(lR+D7))) = uint8(D8)
	D9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lS = D9 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lS
	eA = lS
dL:
	Ec = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Ec == eA {
		goto dM
	}
	lT = eA
dN:
	Ef = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Eg = 0
	*(*uint8)(unsafe.Add(a, uint32(lT+Ef))) = uint8(Eg)
	Eh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Eh + 1
dO:
	Ej = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Ej + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Ek = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lU = l0 + 16
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	El = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lV == El {
		goto dP
	}
	lW = lV
dQ:
	Eo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ep = 101
	*(*uint8)(unsafe.Add(a, uint32(lW+Eo))) = uint8(Ep)
	Eq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lX = Eq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lX
	eB = lX
dR:
	Et = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Et == eB {
		goto dS
	}
	lY = eB
dT:
	Ew = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ex = 0
	*(*uint8)(unsafe.Add(a, uint32(lY+Ew))) = uint8(Ex)
	Ey = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ey + 1
dU:
	EA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	lZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = EA + lZ
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = eC + lZ
	m.StepsLeft = b - 1
	Fn4706(m, l0, eC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(Ek), 5)
	a = m.M
	b = m.StepsLeft
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	EB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 == EB {
		goto dV
	}
	l2 = l1
dW:
	EE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	EF = 45
	*(*uint8)(unsafe.Add(a, uint32(l2+EE))) = uint8(EF)
	EG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l3 = EG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l3
	eD = l3
dX:
	EJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if EJ == eD {
		goto dY
	}
	l4 = eD
dZ:
	EM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l4+EM))) = uint8(l5)
	EN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = EN + l5
d0:
	l6 = 1
	EP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = EP + l6
	m.StepsLeft = b - 1
	Fn4706(m, l0, eC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8454555
	eE = l6
ai:
	EQ = *(*int32)(unsafe.Add(a, uint32(r)))
	ER = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(EQ))) = ER
	aO = eE
t:
	m.G0 = r + 32
	if aO != 0 {
		o = Y
		n = c
		goto a
	}
	eF = 0
	l7 = *(*int32)(unsafe.Add(a, uint32(k)))
	ES = *(*int32)(unsafe.Add(a, uint32(l7)))
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	EU = *(*int32)(unsafe.Add(a, uint32(ET)))
	if EU != 25454128 {
		bS = eF
		goto K
	}
	EV = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+112))
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[2])))
	l8 = *(*int32)(unsafe.Add(a, uint32(EX)+148))
	EY = *(*int32)(unsafe.Add(a, uint32(d)))
	if l8 != EY {
		bS = eF
		goto K
	}
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(l7+16))))
	if EZ&8 != 0 {
		bS = eF
		goto K
	}
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch E0 {
	case 0, 3:
		goto d1
	default:
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, E1, l8)
	a = m.M
	b = m.StepsLeft
d1:
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, 10, 25)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, 8, 99)
	a = m.M
	b = m.StepsLeft
	l9 = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, l9, 40, l9, 1, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8518079
	bS = 1
K:
	if bS != 0 {
		o = Y
		n = c
		goto a
	}
	ma = 0
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if uint32((E2-3)&255) < 2 {
		eK = ma
		goto aj
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(k)))
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(E4)+4)))
	if E5&48 != 0 {
		eK = ma
		goto aj
	}
	mb = 1
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	bT = l0 + 16
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mc == E7 {
		goto d2
	}
	md = mc
d3:
	Fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fb = 47
	*(*uint8)(unsafe.Add(a, uint32(md+Fa))) = uint8(Fb)
	Fc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	me = Fc + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = me
	eG = me
d4:
	Ff = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Ff == eG {
		goto d5
	}
	mf = eG
d6:
	Fi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fj = 0
	*(*uint8)(unsafe.Add(a, uint32(mf+Fi))) = uint8(Fj)
	Fk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Fk + 1
d7:
	Fm = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Fm + 1
	mg = 0
	m.StepsLeft = b - 1
	Fn4706(m, l0, mg)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(E6 == mb) == mg {
		goto d8
	}
d9:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if ml != 0 {
		goto ea
	}
eb:
	switch ml {
	case 0, 3:
		goto ec
	default:
	}
	FE = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	FF = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, FE, FF)
	a = m.M
	b = m.StepsLeft
ec:
	FG = *(*int32)(unsafe.Add(a, uint32(d)))
	mm = l0 + 16
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	FH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mn == FH {
		goto ed
	}
	mo = mn
ee:
	FK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	FL = 55
	*(*uint8)(unsafe.Add(a, uint32(mo+FK))) = uint8(FL)
	FM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mp = FM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mp
	eI = mp
ef:
	FP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if FP == eI {
		goto eg
	}
	mq = eI
eh:
	FS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mr = 1
	*(*uint8)(unsafe.Add(a, uint32(mq+FS))) = uint8(mr)
	FT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = FT + mr
ei:
	FV = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = FV + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(FG), 11)
	a = m.M
	b = m.StepsLeft
ej:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8394578
	eK = mb
aj:
	if eK != 0 {
		o = Y
		n = c
		goto a
	}
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if 253 < uint32((Gb-5)&255) {
		goto L
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if Gc != 1 {
		goto L
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(Gd))))
	if Ge == 197 {
		goto L
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = l0 + 16
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if Gg == 0 {
		goto ek
	}
	if bV == mz {
		goto el
	}
	mD = bV
em:
	Gy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Gz = 114
	*(*uint8)(unsafe.Add(a, uint32(mD+Gy))) = uint8(Gz)
	GA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mE = GA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mE
	eM = mE
en:
	GD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if GD == eM {
		goto eo
	}
	mF = eM
ep:
	GG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	GH = 0
	*(*uint8)(unsafe.Add(a, uint32(mF+GG))) = uint8(GH)
	GI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = GI + 1
eq:
	GK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	mG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = GK + mG
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, mG)
	a = m.M
	b = m.StepsLeft
er:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8500233
	o = Y
	n = c
	goto a
cE:
	s5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5-4)))
	if s6 < 0 {
		goto z
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch s7 {
	case 0, 3:
		goto es
	default:
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, s8, cK)
	a = m.M
	b = m.StepsLeft
es:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	if s9 == 1 {
		goto et
	}
	hp = 0
	m.StepsLeft = b - 1
	Fn11171(m, l0, hp, hp, 25)
	a = m.M
	b = m.StepsLeft
eu:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hq == tc {
		goto ev
	}
	hr = hq
ew:
	tf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tg = 17
	*(*uint8)(unsafe.Add(a, uint32(hr+tf))) = uint8(tg)
	th = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hs = th + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hs
	cL = hs
ex:
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if tk == cL {
		goto ey
	}
	ht = cL
ez:
	tn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(ht+tn))) = uint8(hu)
	to = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = to + hu
	cN = 8489268
	goto ad
et:
	ho = 0
	ta = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, ho, tb, 4, ho, 20)
	a = m.M
	b = m.StepsLeft
	goto eu
eA:
	ti = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ti)
	tj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cL = tj
	goto ex
ev:
	m.StepsLeft = b - 1
	td = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if td == 0 {
		goto eA
	}
	te = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hr = te
	goto ew
eB:
	tp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tp)
	cN = 8489268
	goto ad
ey:
	m.StepsLeft = b - 1
	tl = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if tl == 0 {
		goto eB
	}
	tm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ht = tm
	goto ez
cG:
	hw = 10
	goto cH
eC:
	tD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tD)
	tE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cM = tE
	goto cK
cI:
	m.StepsLeft = b - 1
	ty = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ty == 0 {
		goto eC
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hy = tz
	goto cJ
eD:
	tK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tK)
	goto cN
cL:
	m.StepsLeft = b - 1
	tG = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if tG == 0 {
		goto eD
	}
	tH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hA = tH
	goto cM
cO:
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if tZ == 197 {
		p = t
		goto b
	}
	cV = hE
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	t0 = Fn4766(m, hD, cV, hF)
	a = m.M
	b = m.StepsLeft
	if t0 == 0 {
		p = t
		goto b
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	hK = *(*int32)(unsafe.Add(a, uint32(t2)+8))
	if hK != 0 {
		cV = hK
		goto eE
	}
	p = 1
	goto b
cP:
	tR = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = tR
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int64)(unsafe.Add(a, uint32(j+24))) = base.I64_extend_i32_u(a1) | 4294967296
	if a1&24 == 0 {
		goto eF
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR != 0 {
		goto eG
	}
	if a1&8 == 0 {
		p = t
		goto b
	}
eH:
	cT = int32(uint32(a1) >> 8)
	tT = *(*int32)(unsafe.Add(a, uint32(cS)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+4))
	hG = int32(uint32(tU)>>6) & 31
	if uint32(cT) < uint32(hG) {
		goto eI
	}
	tV = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	hH = tV + (cT-hG)<<3
eJ:
	tW = *(*int32)(unsafe.Add(a, uint32(hH)))
	cU = *(*int32)(unsafe.Add(a, uint32(tW)))
	if cU == 0 {
		p = t
		goto b
	}
	tX = *(*int32)(unsafe.Add(a, uint32(cU)))
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	hI = *(*int32)(unsafe.Add(a, uint32(tY)))
	if base.B2i32(hI != 25515568)&base.B2i32(hI != 25515592) != 0 {
		p = t
		goto b
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(cU+16)))
	if f7&7 == 3 {
		p = t
		goto b
	}
	if f7&224 == 0 {
		goto eK
	}
	if uint32(base.I32_wrap_i64(f7)) <= 24641535 {
		goto eL
	}
	hJ = 0
eM:
	p = hJ
	goto b
eF:
	p = 2
	goto b
eG:
	if a1&8 == 0 {
		p = t
		goto b
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if tS != 197 {
		goto eH
	}
	p = t
	goto b
eI:
	hH = cS + cT<<3 + 16
	goto eJ
eK:
	p = 3
	goto b
eL:
	hJ = 4
	goto eM
M:
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = aq
	da = 1
	goto ae
cR:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if uint32((c3-5)&255) <= 253 {
		goto eN
	}
eO:
	switch c3 {
	case 0, 3:
		h8 = c3
		goto eP
	default:
	}
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	ve = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, vd, ve)
	a = m.M
	b = m.StepsLeft
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	h8 = vf
eP:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if 2 <= uint32((h8-3)&255) {
		goto eQ
	}
	if h9 == 0 {
		goto M
	}
	vF = *(*int32)(unsafe.Add(a, uint32(k)))
	vG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	vH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aa = vG
	J = vH
	ab = vF
k:
	il = 0
	m.StepsLeft = b - 1
	Fn4741(m, l0, ab, aa, d, J, il, il)
	a = m.M
	b = m.StepsLeft
	if p != 3 {
		goto ak
	}
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if vI != 0 {
		goto ak
	}
	vJ = m.G0
	g = vJ - 80
	m.G0 = g
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	vK = *(*int32)(unsafe.Add(a, uint32(bx)+160))
	*(*int32)(unsafe.Add(a, uint32(bx)+160)) = vK + 1
	c7 = int32(uint32(J) >> 8)
	c8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	vL = *(*int32)(unsafe.Add(a, uint32(c8)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+4))
	im = int32(uint32(vM)>>6) & 31
	if uint32(c7) < uint32(im) {
		goto eR
	}
	vN = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	in = vN + (c7-im)<<3
eS:
	vO = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(vO)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	vP = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = g + 68
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = c9 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = vP
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	vQ = *(*int32)(unsafe.Add(a, uint32(ip)+88))
	vR = *(*int32)(unsafe.Add(a, uint32(io)))
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+4))
	vU = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = vU
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 25355312
	iq = g + 76
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = iq
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = iq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ip
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ir)
	*(*uint16)(unsafe.Add(a, uint32(g)+64)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ir
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 25428056
	is = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(is)
	if vT == vQ {
		goto eT
	}
	it = is
eU:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = it
	m.StepsLeft = b - 1
	vV = Fn4765(m, g+4)
	a = m.M
	b = m.StepsLeft
	vW = *(*int32)(unsafe.Add(a, uint32(g)+68))
	vX = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vX
	vY = *(*int32)(unsafe.Add(a, uint32(bx)+160))
	*(*int32)(unsafe.Add(a, uint32(bx)+160)) = vY - 1
	m.G0 = g + 80
	if vV != 0 {
		aq = 8458321
		goto n
	}
ak:
	vZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	Fn4743(m, l0, p, vZ, J, bu)
	a = m.M
	b = m.StepsLeft
	aq = 8458321
	goto n
cQ:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if t3 != 1 {
		goto al
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(t4))))
	if t5 == 197 {
		goto al
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch t6 {
	case 0, 3:
		goto eV
	default:
	}
	hQ = l0 + 16
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	un = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hR == un {
		goto eW
	}
	hS = hR
eX:
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ur = 112
	*(*uint8)(unsafe.Add(a, uint32(hS+uq))) = uint8(ur)
	us = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hT = us + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hT
	cX = hT
eY:
	uv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uv == cX {
		goto eZ
	}
	hU = cX
e0:
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uz = 0
	*(*uint8)(unsafe.Add(a, uint32(hU+uy))) = uint8(uz)
	uA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = uA + 1
e1:
	uC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = uC + hV
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, hV)
	a = m.M
	b = m.StepsLeft
	aq = 8410128
	goto n
al:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch uD {
	case 0, 3:
		goto e2
	default:
	}
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	uF = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, uE, uF)
	a = m.M
	b = m.StepsLeft
e2:
	if p == 2 {
		goto e3
	}
	bv = 0
	uP = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, bv, uP)
	a = m.M
	b = m.StepsLeft
	uQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	hZ = *(*int32)(unsafe.Add(a, uint32(uR)+8))
	if hZ != 0 {
		goto e4
	}
e5:
	h2 = l0 + 16
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h3 == uX {
		goto e6
	}
	h4 = h3
e7:
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u1 = 62
	*(*uint8)(unsafe.Add(a, uint32(h4+u0))) = uint8(u1)
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h5 = u2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h5
	c2 = h5
e8:
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u5 == c2 {
		goto e9
	}
	h6 = c2
fa:
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(h6+u8))) = uint8(h7)
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u9 + h7
fb:
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = vb + 1
	aq = 8492994
	goto n
eV:
	hL = l0 + 16
	Sy = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hM == t7 {
		goto fc
	}
	hN = hM
fd:
	ua = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ub = 111
	*(*uint8)(unsafe.Add(a, uint32(hN+ua))) = uint8(ub)
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hO = uc + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hO
	cW = hO
fe:
	uf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uf == cW {
		goto ff
	}
	hP = cW
fg:
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uj = 0
	*(*uint8)(unsafe.Add(a, uint32(hP+ui))) = uint8(uj)
	uk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = uk + 1
fh:
	um = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = um + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, Sy, 11)
	a = m.M
	b = m.StepsLeft
	aq = 8410128
	goto n
fi:
	ud = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ud)
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cW = ue
	goto fe
fc:
	m.StepsLeft = b - 1
	t8 = Fn11088(m, hL, 1, 64)
	a = m.M
	b = m.StepsLeft
	if t8 == 0 {
		goto fi
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hN = t9
	goto fd
fj:
	ul = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ul)
	goto fh
ff:
	m.StepsLeft = b - 1
	ug = Fn11088(m, hL, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ug == 0 {
		goto fj
	}
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hP = uh
	goto fg
fk:
	ut = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ut)
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cX = uu
	goto eY
eW:
	m.StepsLeft = b - 1
	uo = Fn11088(m, hQ, 1, 64)
	a = m.M
	b = m.StepsLeft
	if uo == 0 {
		goto fk
	}
	up = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hS = up
	goto eX
fl:
	uB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(uB)
	goto e1
eZ:
	m.StepsLeft = b - 1
	uw = Fn11088(m, hQ, 1, 64)
	a = m.M
	b = m.StepsLeft
	if uw == 0 {
		goto fl
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hU = ux
	goto e0
e3:
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if uG == 0 {
		goto M
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	uH = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a2 = 0
	uI = m.G0
	a3 = uI - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a2
	m.StepsLeft = b - 1
	uJ = Fn4767(m, l0, aG, uH, cY, a3+12)
	a = m.M
	b = m.StepsLeft
	if uJ != 0 {
		goto fm
	}
	m.StepsLeft = b - 1
	hX = Fn4769(m, l0, aF, aG, a2)
	a = m.M
	b = m.StepsLeft
	cZ = int32(uint32(cY) >> 8)
	uN = *(*int32)(unsafe.Add(a, uint32(aG)))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+4))
	hY = int32(uint32(uO)>>6) & 31
	if uint32(cZ) < uint32(hY) {
		goto fn
	}
	m.StepsLeft = b - 1
	Fn4705(m, l0, hX, (cZ-hY)<<3)
	a = m.M
	b = m.StepsLeft
am:
	m.G0 = a3 + 16
	aq = 8410177
	goto n
fm:
	if aF == aG {
		goto fo
	}
	uK = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, a2, uK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uL = Fn4738(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	hW = uL
fp:
	uM = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.StepsLeft = b - 1
	Fn4768(m, l0, aG, hW, cY, uM)
	a = m.M
	b = m.StepsLeft
	goto am
fo:
	m.StepsLeft = b - 1
	Fn4751(m, l0, a2, aF)
	a = m.M
	b = m.StepsLeft
	hW = a2
	goto fp
fn:
	m.StepsLeft = b - 1
	Fn4702(m, l0, hX, cZ<<3+16)
	a = m.M
	b = m.StepsLeft
	goto am
e4:
	bw = hZ
	h0 = bv
	c0 = bv
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c0) <= 3 {
		goto fr
	}
	m.StepsLeft = b - 1
	uT = Fn4764(m, l0, h0)
	a = m.M
	b = m.StepsLeft
	c1 = uT
fs:
	uU = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, c1, uU)
	a = m.M
	b = m.StepsLeft
	uV = *(*int32)(unsafe.Add(a, uint32(bw)))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	h1 = *(*int32)(unsafe.Add(a, uint32(uW)+8))
	if h1 != 0 {
		bw = h1
		h0 = c1
		c0 = c0 + 1
		goto fq
	}
	goto e5
fr:
	m.StepsLeft = b - 1
	uS = Fn4770(m, l0, bw, bv)
	a = m.M
	b = m.StepsLeft
	c1 = uS
	goto fs
ft:
	u3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(u3)
	u4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c2 = u4
	goto e8
e6:
	m.StepsLeft = b - 1
	uY = Fn1773(m, h2, 1)
	a = m.M
	b = m.StepsLeft
	if uY == 0 {
		goto ft
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h4 = uZ
	goto e7
fu:
	va = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(va)
	goto fb
e9:
	m.StepsLeft = b - 1
	u6 = Fn1773(m, h2, 1)
	a = m.M
	b = m.StepsLeft
	if u6 == 0 {
		goto fu
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h6 = u7
	goto fa
eN:
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if vc == 1 {
		da = 0
		goto ae
	}
	goto eO
eQ:
	if h9 == 0 {
		goto M
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aH = int32(uint32(N) >> 8)
	O = *(*int32)(unsafe.Add(a, uint32(j)+20))
	vh = *(*int32)(unsafe.Add(a, uint32(O)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+4))
	ia = int32(uint32(vi)>>6) & 31
	if uint32(aH) < uint32(ia) {
		goto fv
	}
	vj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ib = vj + (aH-ia)<<3
fw:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if vg != 0 {
		aa = O
		J = N
		ab = ah
		goto k
	}
	vk = *(*int32)(unsafe.Add(a, uint32(ib)))
	c4 = *(*int32)(unsafe.Add(a, uint32(vk)))
	ic = *(*int32)(unsafe.Add(a, uint32(c4+16)))
	if ic&224|base.B2i32(ic&7 == 6) != 0 {
		aa = O
		J = N
		ab = ah
		goto k
	}
	qT = int64(*(*uint32)(unsafe.Add(a, uint32(c4+32))))
	if qT == 0 {
		aa = O
		J = N
		ab = ah
		goto k
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	vl = *(*int32)(unsafe.Add(a, uint32(id)+88))
	vm = *(*int32)(unsafe.Add(a, uint32(c4)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+4))
	if vl != vo {
		aa = O
		J = N
		ab = ah
		goto k
	}
	c5 = base.I32_wrap_i64(qT)
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	if vp&15 != 0 {
		aa = O
		J = N
		ab = ah
		goto k
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ah)))
	vq = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(vq)))
	vr = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	if vr&524304 != 16 {
		aa = O
		J = N
		ab = ah
		goto k
	}
	vs = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	if vs&2000 == 16 {
		aa = O
		J = N
		ab = ah
		goto k
	}
	vt = int32(*(*uint16)(unsafe.Add(a, uint32(c5)+4)))
	vu = int32(*(*uint16)(unsafe.Add(a, uint32(c5)+6)))
	vv = *(*int32)(unsafe.Add(a, uint32(id)+112))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+344))
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	m.StepsLeft = b - 1
	vy = m.T0[vx].(func(*base.Module, int32, int32, int32) int32)(m, ig, vt, vu)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if vy == 0 {
		aa = a4
		J = N
		ab = ih
		goto k
	}
	c6 = 0
	m.StepsLeft = b - 1
	Fn4741(m, l0, ih, a4, d, N, c6, c6)
	a = m.M
	b = m.StepsLeft
	vz = *(*int32)(unsafe.Add(a, uint32(a4)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+4))
	ii = int32(uint32(vA)>>6) & 31
	if uint32(aH) < uint32(ii) {
		goto fx
	}
	vB = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ij = vB + (aH-ii)<<3
fy:
	vC = *(*int32)(unsafe.Add(a, uint32(ij)))
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD+32)))
	ik = 1
	m.StepsLeft = b - 1
	Fn11169(m, l0, c6, vE, ik, ik, 54)
	a = m.M
	b = m.StepsLeft
	aq = 8458473
	goto n
fv:
	ib = O + aH<<3 + 16
	goto fw
fx:
	ij = a4 + aH<<3 + 16
	goto fy
eR:
	in = c8 + c7<<3 + 16
	goto eS
eT:
	it = 65537
	goto eU
cS:
	if iu != 4 {
		db = ar * -1640531527
		goto af
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(ar^4)+8))
	db = v8
	goto af
cT:
	iw = 28
	goto cU
cV:
	bB = -2
	goto cW
cX:
	iA = int32(1) << (uint(iz) % 32)
	goto cY
an:
	if uint32(iK) < 2 {
		as = P
		goto p
	}
	wd = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = wd
	Sz = int64(*(*uint32)(unsafe.Add(a, uint32(dh)+8)))
	*(*int64)(unsafe.Add(a, uint32(C+4))) = Sz | 4294967296
	as = 1
	goto p
cZ:
	iC = iB + dc*12
	wb = *(*int32)(unsafe.Add(a, uint32(iC)))
	if wb == ar {
		iK = dd
		dh = iC
		goto an
	}
	goto c0
c2:
	iH = iB + dg*12
	wc = *(*int32)(unsafe.Add(a, uint32(iH)))
	if wc == ar {
		iK = df
		dh = iH
		goto an
	}
	goto c3
c4:
	iM = dj + di<<3 + 16
	goto c5
c6:
	iN = base.I32_wrap_i64(cn)
	goto c7
fz:
	wu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(wu)
	wv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dk = wv
	goto db
c9:
	m.StepsLeft = b - 1
	wp = Fn1773(m, iP, 1)
	a = m.M
	b = m.StepsLeft
	if wp == 0 {
		goto fz
	}
	wq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iR = wq
	goto da
fA:
	wC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(wC)
	goto de
dc:
	m.StepsLeft = b - 1
	wx = Fn1773(m, iP, 1)
	a = m.M
	b = m.StepsLeft
	if wx == 0 {
		goto fA
	}
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iT = wy
	goto dd
df:
	m.StepsLeft = b - 1
	Fn11169(m, l0, bC, dl<<3+16, 0, 1, 4)
	a = m.M
	b = m.StepsLeft
	goto dg
dh:
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if xa == 197 {
		q = u
		goto c
	}
	dt = iZ
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	xb = Fn4766(m, iY, dt, i0)
	a = m.M
	b = m.StepsLeft
	if xb == 0 {
		q = u
		goto c
	}
	xc = *(*int32)(unsafe.Add(a, uint32(dt)))
	xd = *(*int32)(unsafe.Add(a, uint32(xc)))
	i5 = *(*int32)(unsafe.Add(a, uint32(xd)+8))
	if i5 != 0 {
		dt = i5
		goto fB
	}
	q = 1
	goto c
di:
	w2 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(do))) = w2
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int64)(unsafe.Add(a, uint32(l+dn))) = base.I64_extend_i32_u(a7) | 4294967296
	if a7&24 == 0 {
		goto fC
	}
	dq = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp != 0 {
		goto fD
	}
	if a7&8 == 0 {
		q = u
		goto c
	}
fE:
	dr = int32(uint32(a7) >> 8)
	w4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+4))
	i1 = int32(uint32(w5)>>6) & 31
	if uint32(dr) < uint32(i1) {
		goto fF
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	i2 = w6 + (dr-i1)<<3
fG:
	w7 = *(*int32)(unsafe.Add(a, uint32(i2)))
	ds = *(*int32)(unsafe.Add(a, uint32(w7)))
	if ds == 0 {
		q = u
		goto c
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(ds)))
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(w9)))
	if base.B2i32(i3 != 25515568)&base.B2i32(i3 != 25515592) != 0 {
		q = u
		goto c
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(ds+16)))
	if f8&7 == 3 {
		q = u
		goto c
	}
	if f8&224 == 0 {
		goto fH
	}
	if uint32(base.I32_wrap_i64(f8)) <= 24641535 {
		goto fI
	}
	i4 = 0
fJ:
	q = i4
	goto c
fC:
	q = 2
	goto c
fD:
	if a7&8 == 0 {
		q = u
		goto c
	}
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if w3 != 197 {
		goto fE
	}
	q = u
	goto c
fF:
	i2 = dq + dr<<3 + 16
	goto fG
fH:
	q = 3
	goto c
fI:
	i4 = 4
	goto fJ
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = bb
	dN = 1
	goto ag
dl:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if uint32((jx-3)&255) < 2 {
		dN = 0
		goto ag
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if yC == 0 {
		goto j
	}
	jy = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ad = int32(uint32(a9) >> 8)
	dD = *(*int32)(unsafe.Add(a, uint32(l)+28))
	yD = *(*int32)(unsafe.Add(a, uint32(dD)))
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+4))
	jz = int32(uint32(yE)>>6) & 31
	if uint32(ad) < uint32(jz) {
		goto fK
	}
	yF = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	jA = yF + (ad-jz)<<3
fL:
	yG = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(yG)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB+16)))
	if jC&224|base.B2i32(jC&7 == 6) != 0 {
		dE = jy
		goto ao
	}
	qU = int64(*(*uint32)(unsafe.Add(a, uint32(jB+32))))
	if qU == 0 {
		dE = jy
		goto ao
	}
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(qU))+8)))
	dE = base.B2i32(yH&14 != 0)
ao:
	if jx != 0 {
		goto fM
	}
fN:
	yK = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, 12, 25)
	a = m.M
	b = m.StepsLeft
	dF = l0 + 16
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jD == yL {
		goto fO
	}
	jE = jD
fP:
	yO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yP = 105
	*(*uint8)(unsafe.Add(a, uint32(jE+yO))) = uint8(yP)
	yQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jF = yQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jF
	dG = jF
fQ:
	yT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if yT == dG {
		goto fR
	}
	jG = dG
fS:
	yW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yX = 0
	*(*uint8)(unsafe.Add(a, uint32(jG+yW))) = uint8(yX)
	yY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = yY + 1
fT:
	y0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	jH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y0 + jH
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = au + jH
	m.StepsLeft = b - 1
	Fn4706(m, l0, au)
	a = m.M
	b = m.StepsLeft
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jI == y1 {
		goto fU
	}
	jJ = jI
fV:
	y4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y5 = 0
	*(*uint8)(unsafe.Add(a, uint32(jJ+y4))) = uint8(y5)
	y6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y6 + 1
fW:
	m.StepsLeft = b - 1
	Fn11169(m, l0, au, yK, 6, 0, 56)
	a = m.M
	b = m.StepsLeft
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+28))
	y9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	za = *(*int32)(unsafe.Add(a, uint32(y9)+4))
	jK = int32(uint32(za)>>6) & 31
	if uint32(ad) < uint32(jK) {
		goto fX
	}
	zb = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	jL = zb + (ad-jK)<<3
fY:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if y8 != 0 {
		ak = Q
		al = aj
		goto l
	}
	zc = *(*int32)(unsafe.Add(a, uint32(jL)))
	dH = *(*int32)(unsafe.Add(a, uint32(zc)))
	jM = *(*int32)(unsafe.Add(a, uint32(dH+16)))
	if jM&224|base.B2i32(jM&7 == 6) != 0 {
		ak = Q
		al = aj
		goto l
	}
	qV = int64(*(*uint32)(unsafe.Add(a, uint32(dH+32))))
	if qV == 0 {
		ak = Q
		al = aj
		goto l
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	zd = *(*int32)(unsafe.Add(a, uint32(jN)+88))
	ze = *(*int32)(unsafe.Add(a, uint32(dH)))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+4))
	if zd != zg {
		ak = Q
		al = aj
		goto l
	}
	dI = base.I32_wrap_i64(qV)
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	if zh&15 != 0 {
		ak = Q
		al = aj
		goto l
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aj)))
	zi = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(zi)))
	zj = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	if zj&524304 != 16 {
		ak = Q
		al = aj
		goto l
	}
	zk = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	if zk&2000 == 16 {
		ak = Q
		al = aj
		goto l
	}
	zl = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+4)))
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+6)))
	zn = *(*int32)(unsafe.Add(a, uint32(jN)+112))
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+344))
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	m.StepsLeft = b - 1
	zq = m.T0[zp].(func(*base.Module, int32, int32, int32) int32)(m, jP, zl, zm)
	a = m.M
	b = m.StepsLeft
	jQ = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if zq == 0 {
		ak = ba
		al = jQ
		goto l
	}
	m.StepsLeft = b - 1
	Fn4741(m, l0, jQ, ba, d, a9, au, 0)
	a = m.M
	b = m.StepsLeft
	zr = *(*int32)(unsafe.Add(a, uint32(ba)))
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+4))
	jR = int32(uint32(zs)>>6) & 31
	if uint32(ad) < uint32(jR) {
		goto fZ
	}
	zt = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	jS = zt + (ad-jR)<<3
f0:
	zu = *(*int32)(unsafe.Add(a, uint32(jS)))
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	zw = *(*int32)(unsafe.Add(a, uint32(zv+32)))
	jT = 1
	m.StepsLeft = b - 1
	Fn11169(m, l0, au, zw, jT, jT, 54)
	a = m.M
	b = m.StepsLeft
	bb = 8458402
	goto u
dj:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch xO {
	case 0, 3:
		goto f1
	default:
	}
	xP = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	xQ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, xP, xQ)
	a = m.M
	b = m.StepsLeft
f1:
	xR = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, 12, 25)
	a = m.M
	b = m.StepsLeft
	dy = l0 + 16
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	xS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jg == xS {
		goto f2
	}
	jh = jg
f3:
	xV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xW = 105
	*(*uint8)(unsafe.Add(a, uint32(jh+xV))) = uint8(xW)
	xX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ji = xX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ji
	dz = ji
f4:
	x0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x0 == dz {
		goto f5
	}
	jj = dz
f6:
	x3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x4 = 0
	*(*uint8)(unsafe.Add(a, uint32(jj+x3))) = uint8(x4)
	x5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x5 + 1
f7:
	x7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	jk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x7 + jk
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aJ + jk
	m.StepsLeft = b - 1
	Fn4706(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jl == x8 {
		goto f8
	}
	jm = jl
f9:
	yb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yc = 0
	*(*uint8)(unsafe.Add(a, uint32(jm+yb))) = uint8(yc)
	yd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = yd + 1
ga:
	m.StepsLeft = b - 1
	Fn11169(m, l0, aJ, xR, 6, 0, 56)
	a = m.M
	b = m.StepsLeft
	jn = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	yf = *(*int32)(unsafe.Add(a, uint32(jn)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, aJ, yf)
	a = m.M
	b = m.StepsLeft
	yg = *(*int32)(unsafe.Add(a, uint32(jn)))
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	jo = *(*int32)(unsafe.Add(a, uint32(yh)+8))
	if jo != 0 {
		goto gb
	}
gc:
	jr = l0 + 16
	js = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	yn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if js == yn {
		goto gd
	}
	jt = js
ge:
	yq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	yr = 62
	*(*uint8)(unsafe.Add(a, uint32(jt+yq))) = uint8(yr)
	ys = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ju = ys + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ju
	dC = ju
gf:
	yv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if yv == dC {
		goto gg
	}
	jv = dC
gh:
	yy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(jv+yy))) = uint8(jw)
	yz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = yz + jw
gi:
	yB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = yB + 1
	bb = 8492923
	goto u
dk:
	xe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch xe {
	case 0, 3:
		goto gj
	default:
	}
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	xg = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, xf, xg)
	a = m.M
	b = m.StepsLeft
gj:
	xh = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, 12, 25)
	a = m.M
	b = m.StepsLeft
	du = l0 + 16
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i6 == xi {
		goto gk
	}
	i7 = i6
gl:
	xl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xm = 105
	*(*uint8)(unsafe.Add(a, uint32(i7+xl))) = uint8(xm)
	xn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i8 = xn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i8
	dv = i8
gm:
	xq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if xq == dv {
		goto gn
	}
	i9 = dv
gp:
	xt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xu = 0
	*(*uint8)(unsafe.Add(a, uint32(i9+xt))) = uint8(xu)
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = xv + 1
gq:
	xx = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ja = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = xx + ja
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = at + ja
	m.StepsLeft = b - 1
	Fn4706(m, l0, at)
	a = m.M
	b = m.StepsLeft
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	xy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jb == xy {
		goto gr
	}
	jc = jb
gs:
	xB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xC = 0
	*(*uint8)(unsafe.Add(a, uint32(jc+xB))) = uint8(xC)
	xD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = xD + 1
gt:
	m.StepsLeft = b - 1
	Fn11169(m, l0, at, xh, 6, 0, 56)
	a = m.M
	b = m.StepsLeft
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if xF == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+28))
	xG = *(*int32)(unsafe.Add(a, uint32(d)))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	xH = m.G0
	a8 = xH - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 0
	m.StepsLeft = b - 1
	xI = Fn4767(m, l0, aI, xG, dw, a8+12)
	a = m.M
	b = m.StepsLeft
	if xI != 0 {
		goto gu
	}
	m.StepsLeft = b - 1
	je = Fn4769(m, l0, bE, aI, at)
	a = m.M
	b = m.StepsLeft
	dx = int32(uint32(dw) >> 8)
	xM = *(*int32)(unsafe.Add(a, uint32(aI)))
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+4))
	jf = int32(uint32(xN)>>6) & 31
	if uint32(dx) < uint32(jf) {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn4705(m, l0, je, (dx-jf)<<3)
	a = m.M
	b = m.StepsLeft
ap:
	m.G0 = a8 + 16
	bb = 8410052
	goto u
gw:
	xo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(xo)
	xp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dv = xp
	goto gm
gk:
	m.StepsLeft = b - 1
	xj = Fn1773(m, du, 1)
	a = m.M
	b = m.StepsLeft
	if xj == 0 {
		goto gw
	}
	xk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i7 = xk
	goto gl
gx:
	xw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(xw)
	goto gq
gn:
	m.StepsLeft = b - 1
	xr = Fn1773(m, du, 1)
	a = m.M
	b = m.StepsLeft
	if xr == 0 {
		goto gx
	}
	xs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i9 = xs
	goto gp
gy:
	xE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(xE)
	goto gt
gr:
	m.StepsLeft = b - 1
	xz = Fn1773(m, du, 1)
	a = m.M
	b = m.StepsLeft
	if xz == 0 {
		goto gy
	}
	xA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jc = xA
	goto gs
gu:
	if bE == aI {
		goto gz
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, at, xJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	xK = Fn4738(m, l0, aI)
	a = m.M
	b = m.StepsLeft
	jd = xK
gA:
	xL = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.StepsLeft = b - 1
	Fn4768(m, l0, aI, jd, dw, xL)
	a = m.M
	b = m.StepsLeft
	goto ap
gz:
	m.StepsLeft = b - 1
	Fn4751(m, l0, at, bE)
	a = m.M
	b = m.StepsLeft
	jd = at
	goto gA
gv:
	m.StepsLeft = b - 1
	Fn4702(m, l0, je, dx<<3+16)
	a = m.M
	b = m.StepsLeft
	goto ap
gB:
	xY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(xY)
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dz = xZ
	goto f4
f2:
	m.StepsLeft = b - 1
	xT = Fn1773(m, dy, 1)
	a = m.M
	b = m.StepsLeft
	if xT == 0 {
		goto gB
	}
	xU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jh = xU
	goto f3
gC:
	x6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x6)
	goto f7
f5:
	m.StepsLeft = b - 1
	x1 = Fn1773(m, dy, 1)
	a = m.M
	b = m.StepsLeft
	if x1 == 0 {
		goto gC
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jj = x2
	goto f6
gD:
	ye = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ye)
	goto ga
f8:
	m.StepsLeft = b - 1
	x9 = Fn1773(m, dy, 1)
	a = m.M
	b = m.StepsLeft
	if x9 == 0 {
		goto gD
	}
	ya = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jm = ya
	goto f9
gb:
	bF = jo
	jp = aJ
	dA = 0
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dA) <= 3 {
		goto gF
	}
	m.StepsLeft = b - 1
	yj = Fn4764(m, l0, jp)
	a = m.M
	b = m.StepsLeft
	dB = yj
gG:
	yk = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, dB, yk)
	a = m.M
	b = m.StepsLeft
	yl = *(*int32)(unsafe.Add(a, uint32(bF)))
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	jq = *(*int32)(unsafe.Add(a, uint32(ym)+8))
	if jq != 0 {
		bF = jq
		jp = dB
		dA = dA + 1
		goto gE
	}
	goto gc
gF:
	m.StepsLeft = b - 1
	yi = Fn4770(m, l0, bF, aJ)
	a = m.M
	b = m.StepsLeft
	dB = yi
	goto gG
gH:
	yt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(yt)
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dC = yu
	goto gf
gd:
	m.StepsLeft = b - 1
	yo = Fn1773(m, jr, 1)
	a = m.M
	b = m.StepsLeft
	if yo == 0 {
		goto gH
	}
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jt = yp
	goto ge
gI:
	yA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(yA)
	goto gi
gg:
	m.StepsLeft = b - 1
	yw = Fn1773(m, jr, 1)
	a = m.M
	b = m.StepsLeft
	if yw == 0 {
		goto gI
	}
	yx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jv = yx
	goto gh
fK:
	jA = dD + ad<<3 + 16
	goto fL
fM:
	yI = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	yJ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, yI, yJ)
	a = m.M
	b = m.StepsLeft
	goto fN
gJ:
	yR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(yR)
	yS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dG = yS
	goto fQ
fO:
	m.StepsLeft = b - 1
	yM = Fn1773(m, dF, 1)
	a = m.M
	b = m.StepsLeft
	if yM == 0 {
		goto gJ
	}
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jE = yN
	goto fP
gK:
	yZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(yZ)
	goto fT
fR:
	m.StepsLeft = b - 1
	yU = Fn1773(m, dF, 1)
	a = m.M
	b = m.StepsLeft
	if yU == 0 {
		goto gK
	}
	yV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jG = yV
	goto fS
gL:
	y7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y7)
	goto fW
fU:
	m.StepsLeft = b - 1
	y2 = Fn1773(m, dF, 1)
	a = m.M
	b = m.StepsLeft
	if y2 == 0 {
		goto gL
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jJ = y3
	goto fV
fX:
	jL = Q + ad<<3 + 16
	goto fY
l:
	jU = 0
	m.StepsLeft = b - 1
	Fn4741(m, l0, al, ak, d, a9, au, jU)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		goto gM
	}
	dJ = au
gN:
	if q != 3 {
		goto aq
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if zx != 0 {
		goto aq
	}
	zy = m.G0
	h = zy - 80
	m.G0 = h
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	zz = *(*int32)(unsafe.Add(a, uint32(bG)+160))
	*(*int32)(unsafe.Add(a, uint32(bG)+160)) = zz + 1
	dK = int32(uint32(a9) >> 8)
	dL = *(*int32)(unsafe.Add(a, uint32(do)))
	zA = *(*int32)(unsafe.Add(a, uint32(dL)))
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+4))
	jV = int32(uint32(zB)>>6) & 31
	if uint32(dK) < uint32(jV) {
		goto gO
	}
	zC = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	jW = zC + (dK-jV)<<3
gP:
	zD = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(zD)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	zE = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = h + 68
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = dM + 12
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = zE
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	zF = *(*int32)(unsafe.Add(a, uint32(jY)+88))
	zG = *(*int32)(unsafe.Add(a, uint32(jX)))
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+4))
	zJ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = zJ
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 25355312
	jZ = h + 76
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = jZ
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = jZ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = jY
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(j0)
	*(*uint16)(unsafe.Add(a, uint32(h)+64)) = uint16(dJ)
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = j0
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 25428056
	j1 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(j1)
	if zI == zF {
		goto gQ
	}
	j2 = j1
gR:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = j2
	m.StepsLeft = b - 1
	zK = Fn4765(m, h+4)
	a = m.M
	b = m.StepsLeft
	zL = *(*int32)(unsafe.Add(a, uint32(h)+68))
	zM = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(zL))) = zM
	zN = *(*int32)(unsafe.Add(a, uint32(bG)+160))
	*(*int32)(unsafe.Add(a, uint32(bG)+160)) = zN - 1
	m.G0 = h + 80
	if zK != 0 {
		bb = 8458125
		goto u
	}
aq:
	zO = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	Fn4743(m, l0, q, zO, a9, dJ)
	a = m.M
	b = m.StepsLeft
	bb = 8458125
	goto u
fZ:
	jS = ba + ad<<3 + 16
	goto f0
gM:
	dJ = jU
	goto gN
gO:
	jW = dL + dK<<3 + 16
	goto gP
gQ:
	j2 = 65537
	goto gR
dm:
	zZ = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	j7 = 7
	j8 = R & j7
	if j8 == j7 {
		goto gS
	}
	j9 = j8
gT:
	m.StepsLeft = b - 1
	Fn3508(m, zZ, R&-8, j9)
	a = m.M
	b = m.StepsLeft
	goto q
gS:
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(R&-4096)+4)))
	z1 = *(*int32)(unsafe.Add(a, uint32(z0<<2)+uint32(_consts[3])))
	j9 = z1
	goto gT
dn:
	Ac = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	Ad = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bI + 12
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Ac
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Ae = *(*int32)(unsafe.Add(a, uint32(kf)+88))
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	m.StepsLeft = b - 1
	Ag = Fn6436(m, Af, kf, f+32)
	a = m.M
	b = m.StepsLeft
	if Ag == 0 {
		goto gU
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	dX = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Aj = *(*int32)(unsafe.Add(a, uint32(dY)))
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	bJ = *(*int32)(unsafe.Add(a, uint32(Ak)+4))
	Al = *(*int32)(unsafe.Add(a, uint32(bJ)+792))
	*(*int32)(unsafe.Add(a, uint32(bJ)+792)) = Al + 1
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bJ
	Am = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+84)) = Am
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(v)
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	kk = *(*int32)(unsafe.Add(a, uint32(d)))
	kl = f + 20
	km = 12
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	An = m.G0
	ae = An - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = v
	*(*uint16)(unsafe.Add(a, uint32(ae)+8)) = uint16(v)
	m.StepsLeft = b - 1
	Ao = Fn6859(m, kj, dY, kk, ae+km, ae+4)
	a = m.M
	b = m.StepsLeft
	if Ao == v {
		D = v
		goto d
	}
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	switch Ap {
	case 0:
		goto gV
	case 1:
		goto gW
	default:
		D = v
	}
d:
	m.G0 = ae + 16
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = dX
	if dX != 0 {
		goto gX
	}
	ks = 0
gY:
	*(*int32)(unsafe.Add(a, uint32(aK)+84)) = ks
	if d4 != 0 {
		goto gZ
	}
g0:
	kt = 1
	if uint32(kt) < uint32(D-kt) {
		ek = 0
		goto ar
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+44))
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch AE {
	case 0, 3:
		goto g1
	default:
	}
	AF = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	AG = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, AF, AG)
	a = m.M
	b = m.StepsLeft
g1:
	ku = l0 + 16
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	AH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kv == AH {
		goto g2
	}
	kw = kv
g3:
	AK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	AL = 47
	*(*uint8)(unsafe.Add(a, uint32(kw+AK))) = uint8(AL)
	AM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kx = AM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kx
	d5 = kx
g4:
	AP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if AP == d5 {
		goto g5
	}
	ky = d5
g6:
	AS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	AT = 0
	*(*uint8)(unsafe.Add(a, uint32(ky+AS))) = uint8(AT)
	AU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = AU + 1
g7:
	AW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = AW + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	AX = *(*int32)(unsafe.Add(a, uint32(k)))
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+8))
	kz = l0 + 16
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	AZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kA == AZ {
		goto g8
	}
	kB = kA
g9:
	A2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A3 = 54
	*(*uint8)(unsafe.Add(a, uint32(kB+A2))) = uint8(A3)
	A4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kC = A4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kC
	d6 = kC
ha:
	A7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A7 == d6 {
		goto hb
	}
	kD = d6
hc:
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Bb = 0
	*(*uint8)(unsafe.Add(a, uint32(kD+Ba))) = uint8(Bb)
	Bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Bc + 1
hd:
	Be = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	kE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Be + kE
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(AY), kE)
	a = m.M
	b = m.StepsLeft
	d7 = l0 + 16
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kF == Bf {
		goto he
	}
	kG = kF
hf:
	Bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Bj = 105
	*(*uint8)(unsafe.Add(a, uint32(kG+Bi))) = uint8(Bj)
	Bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kH = Bk + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kH
	d8 = kH
hg:
	Bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Bn == d8 {
		goto hh
	}
	kI = d8
hi:
	Bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Br = 0
	*(*uint8)(unsafe.Add(a, uint32(kI+Bq))) = uint8(Br)
	Bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Bs + 1
hj:
	Bu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	kJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Bu + kJ
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = am + kJ
	m.StepsLeft = b - 1
	Fn4706(m, l0, am)
	a = m.M
	b = m.StepsLeft
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kK == Bv {
		goto hk
	}
	kL = kK
hl:
	By = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Bz = 0
	*(*uint8)(unsafe.Add(a, uint32(kL+By))) = uint8(Bz)
	BA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = BA + 1
hm:
	BC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	BD = *(*int32)(unsafe.Add(a, uint32(aL)))
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	kM = l0 + 16
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	BH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kN == BH {
		goto hn
	}
	kO = kN
ho:
	BK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	BL = 44
	*(*uint8)(unsafe.Add(a, uint32(kO+BK))) = uint8(BL)
	BM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kP = BM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kP
	d9 = kP
hp:
	BP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if BP == d9 {
		goto hq
	}
	kQ = d9
hr:
	BS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	BT = 0
	*(*uint8)(unsafe.Add(a, uint32(kQ+BS))) = uint8(BT)
	BU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = BU + 1
hs:
	BW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	kR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = BW + kR
	m.StepsLeft = b - 1
	Fn4706(m, l0, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(BC), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(BG), kR)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bd != 0 {
		goto ht
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, am, Cn, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	Co = *(*int32)(unsafe.Add(a, uint32(aL)))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	k2 = *(*int32)(unsafe.Add(a, uint32(Cp)+8))
	if k2 != 0 {
		goto hu
	}
hv:
	k6 = l0 + 16
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ct = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k7 == Ct {
		goto hw
	}
	k8 = k7
hx:
	Cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Cx = 62
	*(*uint8)(unsafe.Add(a, uint32(k8+Cw))) = uint8(Cx)
	Cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k9 = Cy + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k9
	ej = k9
hy:
	CB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if CB == ej {
		goto hz
	}
	la = ej
hA:
	CE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lb = 1
	*(*uint8)(unsafe.Add(a, uint32(la+CE))) = uint8(lb)
	CF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = CF + lb
hB:
	CH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = CH + 1
	lc = 8492975
hC:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = lc
	ek = 1
ar:
	CI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	CJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(CI))) = CJ
	CK = *(*int32)(unsafe.Add(a, uint32(f)+40))
	CL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ld = ek
	le = CK
	lf = CL
	goto do
gU:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(A)+1100)) = 0
	dT = A + 1104
	Ah = *(*int32)(unsafe.Add(a, uint32(A)+1104))
	if dT == Ah {
		goto hD
	}
hE:
	*(*int64)(unsafe.Add(a, uint32(A)+1120)) = -523986010112
	dV = A + 1128
	Ai = *(*int32)(unsafe.Add(a, uint32(A)+1128))
	if dV == Ai {
		goto hF
	}
hG:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(A)+1140)) = ki
	ek = ki
	goto ar
hD:
	*(*int64)(unsafe.Add(a, uint32(A)+1120)) = -523986010112
	dU = *(*int32)(unsafe.Add(a, uint32(A)+112))
	*(*int32)(unsafe.Add(a, uint32(A)+1104)) = dU + 3936
	kg = *(*int32)(unsafe.Add(a, uint32(dU)+3940))
	*(*int32)(unsafe.Add(a, uint32(A)+1108)) = kg
	*(*int32)(unsafe.Add(a, uint32(kg))) = dT
	*(*int32)(unsafe.Add(a, uint32(dU)+3940)) = dT
	goto hE
hF:
	*(*int32)(unsafe.Add(a, uint32(A)+1140)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(A)+112))
	*(*int32)(unsafe.Add(a, uint32(A)+1128)) = dW + 3816
	kh = *(*int32)(unsafe.Add(a, uint32(dW)+3820))
	*(*int32)(unsafe.Add(a, uint32(A)+1132)) = kh
	*(*int32)(unsafe.Add(a, uint32(kh))) = dV
	*(*int32)(unsafe.Add(a, uint32(dW)+3820)) = dV
	goto hG
gV:
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if Ay == 197 {
		D = v
		goto d
	}
	d3 = dY
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Az = Fn4766(m, kj, d3, kk)
	a = m.M
	b = m.StepsLeft
	if Az == 0 {
		D = v
		goto d
	}
	AA = *(*int32)(unsafe.Add(a, uint32(d3)))
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	kr = *(*int32)(unsafe.Add(a, uint32(AB)+8))
	if kr != 0 {
		d3 = kr
		goto hH
	}
	D = 1
	goto d
gW:
	Aq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(kl))) = Aq
	bc = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int64)(unsafe.Add(a, uint32(f+km))) = base.I64_extend_i32_u(bc) | 4294967296
	if bc&24 == 0 {
		goto hI
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if dZ != 0 {
		goto hJ
	}
	if bc&8 == 0 {
		D = v
		goto d
	}
hK:
	d1 = int32(uint32(bc) >> 8)
	As = *(*int32)(unsafe.Add(a, uint32(d0)))
	At = *(*int32)(unsafe.Add(a, uint32(As)+4))
	kn = int32(uint32(At)>>6) & 31
	if uint32(d1) < uint32(kn) {
		goto hL
	}
	Au = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	ko = Au + (d1-kn)<<3
hM:
	Av = *(*int32)(unsafe.Add(a, uint32(ko)))
	d2 = *(*int32)(unsafe.Add(a, uint32(Av)))
	if d2 == 0 {
		D = v
		goto d
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(d2)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	kp = *(*int32)(unsafe.Add(a, uint32(Ax)))
	if base.B2i32(kp != 25515568)&base.B2i32(kp != 25515592) != 0 {
		D = v
		goto d
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(d2+16)))
	if f9&7 == 3 {
		D = v
		goto d
	}
	if f9&224 == 0 {
		goto hN
	}
	if uint32(base.I32_wrap_i64(f9)) <= 24641535 {
		goto hO
	}
	kq = 0
hP:
	D = kq
	goto d
hI:
	D = 2
	goto d
hJ:
	if bc&8 == 0 {
		D = v
		goto d
	}
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if Ar != 197 {
		goto hK
	}
	D = v
	goto d
hL:
	ko = d0 + d1<<3 + 16
	goto hM
hN:
	D = 3
	goto d
hO:
	kq = 4
	goto hP
gX:
	AC = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	ks = AC
	goto gY
gZ:
	AD = *(*int32)(unsafe.Add(a, uint32(d4)+792))
	*(*int32)(unsafe.Add(a, uint32(d4)+792)) = AD - 1
	goto g0
hQ:
	AN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(AN)
	AO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d5 = AO
	goto g4
g2:
	m.StepsLeft = b - 1
	AI = Fn11088(m, ku, 1, 64)
	a = m.M
	b = m.StepsLeft
	if AI == 0 {
		goto hQ
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kw = AJ
	goto g3
hR:
	AV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(AV)
	goto g7
g5:
	m.StepsLeft = b - 1
	AQ = Fn11088(m, ku, 1, 64)
	a = m.M
	b = m.StepsLeft
	if AQ == 0 {
		goto hR
	}
	AR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ky = AR
	goto g6
hS:
	A5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A5)
	A6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d6 = A6
	goto ha
g8:
	m.StepsLeft = b - 1
	A0 = Fn11088(m, kz, 1, 64)
	a = m.M
	b = m.StepsLeft
	if A0 == 0 {
		goto hS
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kB = A1
	goto g9
hT:
	Bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Bd)
	goto hd
hb:
	m.StepsLeft = b - 1
	A8 = Fn11088(m, kz, 1, 64)
	a = m.M
	b = m.StepsLeft
	if A8 == 0 {
		goto hT
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kD = A9
	goto hc
hU:
	Bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Bl)
	Bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d8 = Bm
	goto hg
he:
	m.StepsLeft = b - 1
	Bg = Fn1773(m, d7, 1)
	a = m.M
	b = m.StepsLeft
	if Bg == 0 {
		goto hU
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kG = Bh
	goto hf
hV:
	Bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Bt)
	goto hj
hh:
	m.StepsLeft = b - 1
	Bo = Fn1773(m, d7, 1)
	a = m.M
	b = m.StepsLeft
	if Bo == 0 {
		goto hV
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kI = Bp
	goto hi
hW:
	BB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(BB)
	goto hm
hk:
	m.StepsLeft = b - 1
	Bw = Fn1773(m, d7, 1)
	a = m.M
	b = m.StepsLeft
	if Bw == 0 {
		goto hW
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kL = Bx
	goto hl
hX:
	BN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(BN)
	BO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d9 = BO
	goto hp
hn:
	m.StepsLeft = b - 1
	BI = Fn11088(m, kM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if BI == 0 {
		goto hX
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kO = BJ
	goto ho
hY:
	BV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(BV)
	goto hs
hq:
	m.StepsLeft = b - 1
	BQ = Fn11088(m, kM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if BQ == 0 {
		goto hY
	}
	BR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kQ = BR
	goto hr
ht:
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if BX == 0 {
		goto j
	}
	BY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	BZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, am, BZ, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	if aL != bd {
		goto hZ
	}
	ef = am
h0:
	eg = int32(uint32(BY) >> 8)
	B6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+4))
	kV = int32(uint32(B7)>>6) & 31
	if uint32(eg) < uint32(kV) {
		goto h1
	}
	m.StepsLeft = b - 1
	Fn11169(m, l0, ef, (eg-kV)<<3, 0, 1, 7)
	a = m.M
	b = m.StepsLeft
h2:
	kW = l0 + 16
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kX == B8 {
		goto h3
	}
	kY = kX
h4:
	Cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Cc = 203
	*(*uint8)(unsafe.Add(a, uint32(kY+Cb))) = uint8(Cc)
	Cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kZ = Cd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kZ
	eh = kZ
h5:
	Cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Cg == eh {
		goto h6
	}
	k0 = eh
h7:
	Cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k1 = 1
	*(*uint8)(unsafe.Add(a, uint32(k0+Cj))) = uint8(k1)
	Ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ck + k1
h8:
	Cm = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Cm + 1
	lc = 8410722
	goto hC
hZ:
	B0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)))
	ea = *(*int32)(unsafe.Add(a, uint32(B1)+8))
	m.StepsLeft = b - 1
	kS = Fn11177(m, l0, am, 0, 103)
	a = m.M
	b = m.StepsLeft
	if ea != bd {
		goto h9
	}
	ee = kS
	kU = ea
ia:
	B5 = *(*int32)(unsafe.Add(a, uint32(kU)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, ee, B5, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	ef = ee
	goto h0
h9:
	eb = kS
	ec = ea
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, eb, B2, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	B3 = *(*int32)(unsafe.Add(a, uint32(ec)))
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)))
	ed = *(*int32)(unsafe.Add(a, uint32(B4)+8))
	m.StepsLeft = b - 1
	kT = Fn11177(m, l0, eb, 0, 103)
	a = m.M
	b = m.StepsLeft
	if ed != bd {
		eb = kT
		ec = ed
		goto ib
	}
	ee = kT
	kU = ed
	goto ia
h1:
	m.StepsLeft = b - 1
	Fn11169(m, l0, ef, eg<<3+16, 0, 1, 4)
	a = m.M
	b = m.StepsLeft
	goto h2
ic:
	Ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ce)
	Cf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eh = Cf
	goto h5
h3:
	m.StepsLeft = b - 1
	B9 = Fn1773(m, kW, 1)
	a = m.M
	b = m.StepsLeft
	if B9 == 0 {
		goto ic
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kY = Ca
	goto h4
id:
	Cl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Cl)
	goto h8
h6:
	m.StepsLeft = b - 1
	Ch = Fn1773(m, kW, 1)
	a = m.M
	b = m.StepsLeft
	if Ch == 0 {
		goto id
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k0 = Ci
	goto h7
hu:
	k3 = am
	ei = k2
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	k4 = Fn11177(m, l0, k3, 0, 103)
	a = m.M
	b = m.StepsLeft
	Cq = *(*int32)(unsafe.Add(a, uint32(ei)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, k4, Cq, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	Cr = *(*int32)(unsafe.Add(a, uint32(ei)))
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)))
	k5 = *(*int32)(unsafe.Add(a, uint32(Cs)+8))
	if k5 != 0 {
		k3 = k4
		ei = k5
		goto ie
	}
	goto hv
ig:
	Cz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Cz)
	CA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ej = CA
	goto hy
hw:
	m.StepsLeft = b - 1
	Cu = Fn11088(m, k6, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Cu == 0 {
		goto ig
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k8 = Cv
	goto hx
ih:
	CG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(CG)
	goto hB
hz:
	m.StepsLeft = b - 1
	CC = Fn11088(m, k6, 1, 64)
	a = m.M
	b = m.StepsLeft
	if CC == 0 {
		goto ih
	}
	CD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	la = CD
	goto hA
dp:
	CQ = *(*int32)(unsafe.Add(a, uint32(lj)+1212))
	if bL != CQ {
		av = aM
		goto r
	}
	goto dq
dr:
	if qW&16416 != 32 {
		av = aM
		goto r
	}
	CS = *(*int32)(unsafe.Add(a, uint32(lm+32)))
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+52))
	if CT != 0 {
		goto ds
	}
	av = aM
	goto r
du:
	if bN == lo {
		goto ii
	}
	lp = bN
ij:
	CZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C0 = 24
	*(*uint8)(unsafe.Add(a, uint32(lp+CZ))) = uint8(C0)
	C1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lq = C1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lq
	el = lq
ik:
	C4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C4 == el {
		goto il
	}
	lr = el
im:
	C7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ls = 1
	*(*uint8)(unsafe.Add(a, uint32(lr+C7))) = uint8(ls)
	C8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C8 + ls
	en = 8489476
	goto ah
in:
	C2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(C2)
	C3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	el = C3
	goto ik
ii:
	m.StepsLeft = b - 1
	CX = Fn11088(m, bM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if CX == 0 {
		goto in
	}
	CY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lp = CY
	goto ij
io:
	C9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(C9)
	en = 8489476
	goto ah
il:
	m.StepsLeft = b - 1
	C5 = Fn11088(m, bM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if C5 == 0 {
		goto io
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lr = C6
	goto im
ip:
	Df = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Df)
	Dg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	em = Dg
	goto dx
dv:
	m.StepsLeft = b - 1
	Da = Fn11088(m, bM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Da == 0 {
		goto ip
	}
	Db = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lt = Db
	goto dw
iq:
	Dm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Dm)
	goto dA
dy:
	m.StepsLeft = b - 1
	Di = Fn11088(m, bM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Di == 0 {
		goto iq
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lv = Dj
	goto dz
dC:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	DE = *(*int32)(unsafe.Add(a, uint32(T)))
	eq = int32(uint32(DE) >> 8)
	DF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+4))
	lE = int32(uint32(DG)>>6) & 31
	if uint32(eq) < uint32(lE) {
		goto ir
	}
	DH = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	lF = DH + (eq-lE)<<3
is:
	qX = *(*int64)(unsafe.Add(a, uint32(lF)))
	*(*int64)(unsafe.Add(a, uint32(ep))) = qX
	er = base.I32_wrap_i64(qX)
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(er+17))))
	if DI&24 == 0 {
		goto it
	}
	lH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if lH != 0 {
		et = lH
		lI = 0
		goto as
	}
	bf = 1
	goto B
ir:
	lF = bQ + eq<<3 + 16
	goto is
as:
	lJ = 1
	DJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if lI != DJ {
		bf = lJ
		goto B
	}
	if et != 0 {
		goto iu
	}
	qZ = -523986010112
iv:
	*(*int64)(unsafe.Add(a, uint32(T))) = qZ
	m.StepsLeft = b - 1
	Fn1121(m, er, 3, T)
	a = m.M
	b = m.StepsLeft
	bf = lJ
	goto B
it:
	lG = *(*int32)(unsafe.Add(a, uint32(eo)))
	qY = *(*int64)(unsafe.Add(a, uint32(er+40)))
	if qY&-4294967296 != -523986010112 {
		goto iw
	}
	es = 0
ix:
	if lG != es {
		et = lG
		lI = es
		goto as
	}
	bf = 1
	goto B
iw:
	es = base.I32_wrap_i64(qY)
	goto ix
iu:
	qZ = base.I64_extend_i32_u(et) | -489626271744
	goto iv
dD:
	*(*int64)(unsafe.Add(a, uint32(ep))) = base.I64_extend_i32_u(lK) | -498216206336
	m.StepsLeft = b - 1
	DR = Fn6639(m, S, lD, bP, ep)
	a = m.M
	b = m.StepsLeft
	lL = DR
	goto dE
dF:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	DU = *(*int32)(unsafe.Add(a, uint32(w)+1100))
	if DU < 2 {
		eE = 0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w)+1100)) = 0
	ew = w + 1104
	DV = *(*int32)(unsafe.Add(a, uint32(w)+1104))
	if ew == DV {
		goto iy
	}
iz:
	*(*int64)(unsafe.Add(a, uint32(w)+1120)) = -523986010112
	ey = w + 1128
	DW = *(*int32)(unsafe.Add(a, uint32(w)+1128))
	if ey == DW {
		goto iA
	}
iB:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(w)+1140)) = lO
	eE = lO
	goto ai
iy:
	*(*int64)(unsafe.Add(a, uint32(w)+1120)) = -523986010112
	ex = *(*int32)(unsafe.Add(a, uint32(w)+112))
	*(*int32)(unsafe.Add(a, uint32(w)+1104)) = ex + 3936
	lM = *(*int32)(unsafe.Add(a, uint32(ex)+3940))
	*(*int32)(unsafe.Add(a, uint32(w)+1108)) = lM
	*(*int32)(unsafe.Add(a, uint32(lM))) = ew
	*(*int32)(unsafe.Add(a, uint32(ex)+3940)) = ew
	goto iz
iA:
	*(*int32)(unsafe.Add(a, uint32(w)+1140)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(w)+112))
	*(*int32)(unsafe.Add(a, uint32(w)+1128)) = ez + 3816
	lN = *(*int32)(unsafe.Add(a, uint32(ez)+3820))
	*(*int32)(unsafe.Add(a, uint32(w)+1132)) = lN
	*(*int32)(unsafe.Add(a, uint32(lN))) = ey
	*(*int32)(unsafe.Add(a, uint32(ez)+3820)) = ey
	goto iB
dH:
	lP = 10
	goto dI
iC:
	Ea = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ea)
	Eb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eA = Eb
	goto dL
dJ:
	m.StepsLeft = b - 1
	D5 = Fn11088(m, bR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if D5 == 0 {
		goto iC
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lR = D6
	goto dK
iD:
	Ei = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ei)
	goto dO
dM:
	m.StepsLeft = b - 1
	Ed = Fn11088(m, bR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Ed == 0 {
		goto iD
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lT = Ee
	goto dN
iE:
	Er = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Er)
	Es = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eB = Es
	goto dR
dP:
	m.StepsLeft = b - 1
	Em = Fn1773(m, lU, 1)
	a = m.M
	b = m.StepsLeft
	if Em == 0 {
		goto iE
	}
	En = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lW = En
	goto dQ
iF:
	Ez = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ez)
	goto dU
dS:
	m.StepsLeft = b - 1
	Eu = Fn1773(m, lU, 1)
	a = m.M
	b = m.StepsLeft
	if Eu == 0 {
		goto iF
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lY = Ev
	goto dT
iG:
	EH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(EH)
	EI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eD = EI
	goto dX
dV:
	m.StepsLeft = b - 1
	EC = Fn11088(m, bR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if EC == 0 {
		goto iG
	}
	ED = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l2 = ED
	goto dW
iH:
	EO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(EO)
	goto d0
dY:
	m.StepsLeft = b - 1
	EK = Fn11088(m, bR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if EK == 0 {
		goto iH
	}
	EL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l4 = EL
	goto dZ
iI:
	Fd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Fd)
	Fe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eG = Fe
	goto d4
d2:
	m.StepsLeft = b - 1
	E8 = Fn11088(m, bT, 1, 64)
	a = m.M
	b = m.StepsLeft
	if E8 == 0 {
		goto iI
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	md = E9
	goto d3
iJ:
	Fl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Fl)
	goto d7
d5:
	m.StepsLeft = b - 1
	Fg = Fn11088(m, bT, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Fg == 0 {
		goto iJ
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mf = Fh
	goto d6
d8:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mh == Fn {
		goto iK
	}
	mi = mh
iL:
	Fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fr = 55
	*(*uint8)(unsafe.Add(a, uint32(mi+Fq))) = uint8(Fr)
	Fs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mj = Fs + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mj
	eH = mj
iM:
	Fv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Fv == eH {
		goto iN
	}
	mk = eH
iO:
	Fy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fz = 0
	*(*uint8)(unsafe.Add(a, uint32(mk+Fy))) = uint8(Fz)
	FA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = FA + 1
iP:
	FC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = FC + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto d9
iQ:
	Ft = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ft)
	Fu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eH = Fu
	goto iM
iK:
	m.StepsLeft = b - 1
	Fo = Fn11088(m, bT, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Fo == 0 {
		goto iQ
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mi = Fp
	goto iL
iR:
	FB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(FB)
	goto iP
iN:
	m.StepsLeft = b - 1
	Fw = Fn11088(m, bT, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Fw == 0 {
		goto iR
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mk = Fx
	goto iO
iS:
	ms = l0 + 16
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	FW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mt == FW {
		goto iT
	}
	mu = mt
iU:
	FZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F0 = 56
	*(*uint8)(unsafe.Add(a, uint32(mu+FZ))) = uint8(F0)
	F1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mv = F1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mv
	eJ = mv
iV:
	F4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F4 == eJ {
		goto iW
	}
	mw = eJ
iX:
	F7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mx = 1
	*(*uint8)(unsafe.Add(a, uint32(mw+F7))) = uint8(mx)
	F8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F8 + mx
iY:
	Ga = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	my = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Ga + my
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, my)
	a = m.M
	b = m.StepsLeft
	goto ej
ea:
	FD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if FD != 0 {
		goto iS
	}
	goto eb
iZ:
	FN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(FN)
	FO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eI = FO
	goto ef
ed:
	m.StepsLeft = b - 1
	FI = Fn11088(m, mm, 1, 64)
	a = m.M
	b = m.StepsLeft
	if FI == 0 {
		goto iZ
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mo = FJ
	goto ee
i0:
	FU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(FU)
	goto ei
eg:
	m.StepsLeft = b - 1
	FQ = Fn11088(m, mm, 1, 64)
	a = m.M
	b = m.StepsLeft
	if FQ == 0 {
		goto i0
	}
	FR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mq = FR
	goto eh
i1:
	F2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(F2)
	F3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eJ = F3
	goto iV
iT:
	m.StepsLeft = b - 1
	FX = Fn1773(m, ms, 1)
	a = m.M
	b = m.StepsLeft
	if FX == 0 {
		goto i1
	}
	FY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mu = FY
	goto iU
i2:
	F9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(F9)
	goto iY
iW:
	m.StepsLeft = b - 1
	F5 = Fn1773(m, ms, 1)
	a = m.M
	b = m.StepsLeft
	if F5 == 0 {
		goto i2
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mw = F6
	goto iX
L:
	goto ac
ek:
	if bV == mz {
		goto i3
	}
	mA = bV
i4:
	Gj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Gk = 113
	*(*uint8)(unsafe.Add(a, uint32(mA+Gj))) = uint8(Gk)
	Gl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mB = Gl + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mB
	eL = mB
i5:
	Go = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Go == eL {
		goto i6
	}
	mC = eL
i7:
	Gr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Gs = 0
	*(*uint8)(unsafe.Add(a, uint32(mC+Gr))) = uint8(Gs)
	Gt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Gt + 1
i8:
	Gv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Gv + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(Gf), 11)
	a = m.M
	b = m.StepsLeft
	goto er
i9:
	Gm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Gm)
	Gn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eL = Gn
	goto i5
i3:
	m.StepsLeft = b - 1
	Gh = Fn11088(m, bU, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Gh == 0 {
		goto i9
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mA = Gi
	goto i4
ja:
	Gu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Gu)
	goto i8
i6:
	m.StepsLeft = b - 1
	Gp = Fn11088(m, bU, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Gp == 0 {
		goto ja
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mC = Gq
	goto i7
jb:
	GB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(GB)
	GC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eM = GC
	goto en
el:
	m.StepsLeft = b - 1
	Gw = Fn11088(m, bU, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Gw == 0 {
		goto jb
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mD = Gx
	goto em
jc:
	GJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(GJ)
	goto eq
eo:
	m.StepsLeft = b - 1
	GE = Fn11088(m, bU, 1, 64)
	a = m.M
	b = m.StepsLeft
	if GE == 0 {
		goto jc
	}
	GF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mF = GF
	goto ep
ab:
	Hj = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Hj)
	aw = 1
	Hk = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	Hl = Fn4735(m, l0, Hk, aw, c+16, c+28)
	a = m.M
	b = m.StepsLeft
	if Hl != 0 {
		goto jd
	}
je:
	goto ac
jf:
	GT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(GT)
	GU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eN = GU
	goto bJ
bH:
	m.StepsLeft = b - 1
	GO = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if GO == 0 {
		goto jf
	}
	GP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mI = GP
	goto bI
jg:
	G2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(G2)
	goto bM
bK:
	m.StepsLeft = b - 1
	GW = Fn11088(m, B, 1, 64)
	a = m.M
	b = m.StepsLeft
	if GW == 0 {
		goto jg
	}
	GX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mK = GX
	goto bL
jh:
	Ha = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ha)
	Hb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eO = Hb
	goto bP
bN:
	m.StepsLeft = b - 1
	G5 = Fn1773(m, mM, 1)
	a = m.M
	b = m.StepsLeft
	if G5 == 0 {
		goto jh
	}
	G6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mO = G6
	goto bO
ji:
	Hh = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Hh)
	goto bS
bQ:
	m.StepsLeft = b - 1
	Hd = Fn1773(m, mM, 1)
	a = m.M
	b = m.StepsLeft
	if Hd == 0 {
		goto ji
	}
	He = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mQ = He
	goto bR
jd:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	bW = 0
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	mT = *(*int32)(unsafe.Add(a, uint32(eP)))
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(mT)+4)))
	if Hm&16 == bW {
		bX = bW
		goto N
	}
	mU = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	Hn = *(*int32)(unsafe.Add(a, uint32(mU-12)))
	if uint32(Hn) <= uint32(K) {
		bX = bW
		goto N
	}
	ga = *(*int64)(unsafe.Add(a, uint32(mU+K<<3)))
	Ho = base.B2i32(ga&-4294967296 == -506806140928)
	if Ho&base.B2i32(base.I32_wrap_i64(ga) != 1) != 0 {
		goto x
	}
	if ga&-4294967296 == -506806140928 {
		bX = bW
		goto N
	}
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if Hp == 1 {
		goto jj
	}
	m0 = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, m0, mT, 4, m0, 20)
	a = m.M
	b = m.StepsLeft
jk:
	m1 = 16
	eR = l0 + m1
	HG = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	HH = *(*int32)(unsafe.Add(a, uint32(HG-m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	HI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if m2 == HI {
		goto jl
	}
	m3 = m2
jm:
	HL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	HM = 8
	*(*uint8)(unsafe.Add(a, uint32(m3+HL))) = uint8(HM)
	HN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m4 = HN + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m4
	eS = m4
jn:
	HQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if HQ == eS {
		goto jo
	}
	m5 = eS
jp:
	HT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m6 = 1
	*(*uint8)(unsafe.Add(a, uint32(m5+HT))) = uint8(m6)
	HU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = HU + m6
jq:
	HW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = HW + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	HX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if m7 == HX {
		goto jr
	}
	m8 = m7
js:
	H0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(m8+H0))) = uint8(base.B2i32(HH&128 == 0))
	H1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H1 + 1
jt:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8413947
	bX = 1
N:
	if bX != 0 {
		o = aw
		n = c
		goto a
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	m9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(m9)+4)))
	if H3&16 == bY {
		b3 = bY
		goto O
	}
	na = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	H4 = *(*int32)(unsafe.Add(a, uint32(na-12)))
	if uint32(K) < uint32(H4) {
		goto ju
	}
jv:
	nb = *(*int32)(unsafe.Add(a, uint32(bZ)))
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+8)))
	if H5&4 == 0 {
		goto jw
	}
	bg = 0
C:
	if bg == 0 {
		b3 = bY
		goto O
	}
	ni = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, ni, m9, 4, ni, 20)
	a = m.M
	b = m.StepsLeft
	Ij = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Ik = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)))
	nj = *(*int32)(unsafe.Add(a, uint32(Il)+8))
	if nj != 0 {
		goto jx
	}
at:
	ns = l0 + 16
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	IL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nt == IL {
		goto jy
	}
	nu = nt
jz:
	IO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	IP = 9
	*(*uint8)(unsafe.Add(a, uint32(nu+IO))) = uint8(IP)
	IQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nv = IQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nv
	e1 = nv
jA:
	IT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if IT == e1 {
		goto jB
	}
	nw = e1
jC:
	IW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nx = 1
	*(*uint8)(unsafe.Add(a, uint32(nw+IW))) = uint8(nx)
	IX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = IX + nx
jD:
	ny = 1
	IZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = IZ + ny
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8512882
	b3 = ny
O:
	if b3 != 0 {
		o = aw
		n = c
		goto a
	}
	E = 0
	if K < E {
		F = E
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	I0 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	if I0&16 == 0 {
		F = E
		goto f
	}
	I1 = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+8)))
	if I1&4 == 0 {
		F = E
		goto f
	}
	nz = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	I2 = *(*int32)(unsafe.Add(a, uint32(nz-12)))
	if uint32(K) < uint32(I2) {
		goto jE
	}
jF:
	I3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	nA = *(*int32)(unsafe.Add(a, uint32(I3)))
	if base.B2i32(nA != 25358736)&base.B2i32(nA != 25377512) != 0 {
		F = E
		goto f
	}
	I4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if uint32((I4-3)&255) < 2 {
		F = E
		goto f
	}
	nB = aP
jG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(nB)))
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(I6)+8))
	if aQ != 0 {
		goto jH
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(aP)))
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)))
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, base.B2i32(Ji != 25358736), 25)
	a = m.M
	b = m.StepsLeft
	nD = l0 + 16
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Jj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nE == Jj {
		goto jI
	}
	nF = nE
jJ:
	Jm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Jn = 75
	*(*uint8)(unsafe.Add(a, uint32(nF+Jm))) = uint8(Jn)
	Jo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nG = Jo + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nG
	e6 = nG
jK:
	Jr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Jr == e6 {
		goto jL
	}
	nH = e6
jM:
	Ju = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Jv = 0
	*(*uint8)(unsafe.Add(a, uint32(nH+Ju))) = uint8(Jv)
	Jw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Jw + 1
jN:
	Jy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Jy + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	b4 = l0 + 16
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Jz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nI == Jz {
		goto jO
	}
	nJ = nI
jP:
	JC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	JD = 72
	*(*uint8)(unsafe.Add(a, uint32(nJ+JC))) = uint8(JD)
	JE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nK = JE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nK
	e7 = nK
jQ:
	JH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if JH == e7 {
		goto jR
	}
	nL = e7
jS:
	JK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	JL = 0
	*(*uint8)(unsafe.Add(a, uint32(nL+JK))) = uint8(JL)
	JM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = JM + 1
jT:
	JO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = JO + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	JP = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	JQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	nM = 0
	b5 = l0 + 16
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)))
	nO = *(*int32)(unsafe.Add(a, uint32(JR)+8))
	if nO != 0 {
		goto jU
	}
	if nN == b6 {
		goto jV
	}
	nS = b6
jW:
	J9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ka = 24
	*(*uint8)(unsafe.Add(a, uint32(nS+J9))) = uint8(Ka)
	Kb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nT = Kb + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nT
	e9 = nT
jX:
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Ke == e9 {
		goto jY
	}
	nU = e9
jZ:
	Kh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ki = 0
	*(*uint8)(unsafe.Add(a, uint32(nU+Kh))) = uint8(Ki)
	Kj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Kj + 1
j0:
	Kl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Kl + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, nM)
	a = m.M
	b = m.StepsLeft
j1:
	Km = *(*int32)(unsafe.Add(a, uint32(aP)))
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)))
	nV = *(*int32)(unsafe.Add(a, uint32(Kn)+8))
	if nV != 0 {
		goto j2
	}
au:
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	KN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n4 == KN {
		goto j3
	}
	n5 = n4
j4:
	KQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	KR = 10
	*(*uint8)(unsafe.Add(a, uint32(n5+KQ))) = uint8(KR)
	KS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n6 = KS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n6
	fd = n6
j5:
	KV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if KV == fd {
		goto j6
	}
	n7 = fd
j7:
	KY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n8 = 1
	*(*uint8)(unsafe.Add(a, uint32(n7+KY))) = uint8(n8)
	KZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = KZ + n8
j8:
	n9 = 1
	K1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = K1 + n9
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8413842
	F = n9
f:
	if F != 0 {
		o = aw
		n = c
		goto a
	}
	fe = 0
	ff = *(*int32)(unsafe.Add(a, uint32(k)))
	K2 = *(*int32)(unsafe.Add(a, uint32(ff)))
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)))
	fg = *(*int32)(unsafe.Add(a, uint32(K3)))
	if base.B2i32(fg != 25454128)&base.B2i32(fg != 25454104) != 0 {
		b8 = fe
		goto P
	}
	q4 = *(*int64)(unsafe.Add(a, uint32(ff+16)))
	if base.B2i32(q4&4 != 0)|base.B2i32(uint32(int32(uint32(base.I32_wrap_i64(q4))>>5)) <= uint32(K)) != 0 {
		b8 = fe
		goto P
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(ff+24)))
	q5 = *(*int64)(unsafe.Add(a, uint32(K4+K<<3)+16))
	if base.B2i32(q5&-4294967296 == -506806140928)&base.B2i32(14 < uint32(base.I32_wrap_i64(q5))) != 0 {
		b8 = fe
		goto P
	}
	if fg == 25454128 {
		goto j9
	}
	oa = 11
ka:
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, oa, 25)
	a = m.M
	b = m.StepsLeft
	ob = l0 + 16
	oc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oc == K5 {
		goto kb
	}
	od = oc
kc:
	K8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K9 = 19
	*(*uint8)(unsafe.Add(a, uint32(od+K8))) = uint8(K9)
	La = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oe = La + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oe
	fh = oe
kd:
	Ld = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Ld == fh {
		goto ke
	}
	of = fh
kf:
	Lg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	og = 1
	*(*uint8)(unsafe.Add(a, uint32(of+Lg))) = uint8(og)
	Lh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Lh + og
kg:
	oh = 1
	Lj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Lj + oh
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8492130
	b8 = oh
P:
	if b8 != 0 {
		o = aw
		n = c
		goto a
	}
	H = 0
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	Lk = *(*int32)(unsafe.Add(a, uint32(bh)))
	oi = *(*int32)(unsafe.Add(a, uint32(Lk)))
	fi = *(*int32)(unsafe.Add(a, uint32(oi)))
	if base.B2i32(fi != 25454128)&base.B2i32(fi != 25454104) != 0 {
		G = H
		goto g
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(bh+16)))
	if q6&4 != 0 {
		G = H
		goto g
	}
	if uint32(int32(uint32(base.I32_wrap_i64(q6))>>5)) <= uint32(K) {
		goto av
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(bh+24)))
	q7 = *(*int64)(unsafe.Add(a, uint32(Ll+K<<3)+16))
	if q7&-4294967296 != -506806140928 {
		goto av
	}
	if 14 < uint32(base.I32_wrap_i64(q7)) {
		G = H
		goto g
	}
av:
	fj = *(*int32)(unsafe.Add(a, uint32(oi)+8))
	if fj == 0 {
		goto aw
	}
	oj = *(*int32)(unsafe.Add(a, uint32(fj)))
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(oj)+4)))
	if Lm&16 == 0 {
		G = H
		goto g
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln-12)))
	if Lo != 0 {
		G = H
		goto g
	}
	fk = oj
kh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+8)))
	if Lp&4 != 0 {
		G = H
		goto g
	}
	ok = *(*int32)(unsafe.Add(a, uint32(fk)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if ol != 0 {
		goto ki
	}
kj:
	fl = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if fl != 0 {
		goto kk
	}
kl:
	if base.B2i32(uint32(b9) < 25494656)&base.B2i32(25493792 <= uint32(b9)) != 0 {
		G = H
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ok)+8))
	if fm == 0 {
		goto aw
	}
	om = *(*int32)(unsafe.Add(a, uint32(fm)))
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(om)+4)))
	if Lt&16 == 0 {
		G = H
		goto g
	}
	Lu = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu-12)))
	if Lv == 0 {
		fk = om
		goto kh
	}
	G = H
g:
	if G != 0 {
		o = aw
		n = c
		goto a
	}
	MP = *(*int32)(unsafe.Add(a, uint32(k)))
	oN = *(*int32)(unsafe.Add(a, uint32(MP)))
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+4)))
	if MQ&16 != 0 {
		goto km
	}
	pb = 0
kn:
	if pb != 0 {
		o = aw
		n = c
		goto a
	}
	goto je
jj:
	mV = l0 + 16
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Hq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mW == Hq {
		goto ko
	}
	mX = mW
kp:
	Ht = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Hu = 46
	*(*uint8)(unsafe.Add(a, uint32(mX+Ht))) = uint8(Hu)
	Hv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mY = Hv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mY
	eQ = mY
kq:
	Hy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Hy == eQ {
		goto kr
	}
	mZ = eQ
ks:
	HB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	HC = 0
	*(*uint8)(unsafe.Add(a, uint32(mZ+HB))) = uint8(HC)
	HD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = HD + 1
kt:
	HF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = HF + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto jk
ku:
	Hw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Hw)
	Hx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eQ = Hx
	goto kq
ko:
	m.StepsLeft = b - 1
	Hr = Fn11088(m, mV, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Hr == 0 {
		goto ku
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mX = Hs
	goto kp
kv:
	HE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(HE)
	goto kt
kr:
	m.StepsLeft = b - 1
	Hz = Fn11088(m, mV, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Hz == 0 {
		goto kv
	}
	HA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mZ = HA
	goto ks
kw:
	HO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(HO)
	HP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eS = HP
	goto jn
jl:
	m.StepsLeft = b - 1
	HJ = Fn11088(m, eR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if HJ == 0 {
		goto kw
	}
	HK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m3 = HK
	goto jm
kx:
	HV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(HV)
	goto jq
jo:
	m.StepsLeft = b - 1
	HR = Fn11088(m, eR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if HR == 0 {
		goto kx
	}
	HS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m5 = HS
	goto jp
ky:
	H2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H2)
	goto jt
jr:
	m.StepsLeft = b - 1
	HY = Fn11088(m, eR, 1, 64)
	a = m.M
	b = m.StepsLeft
	if HY == 0 {
		goto ky
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m8 = HZ
	goto js
ju:
	q0 = *(*int64)(unsafe.Add(a, uint32(na+K<<3)))
	q1 = q0 & -4294967296
	if base.B2i32(base.I32_wrap_i64(q0) != 1)&base.B2i32(q1 == -506806140928) != 0 {
		goto x
	}
	if q1 != -506806140928 {
		b3 = bY
		goto O
	}
	goto jv
h:
	bg = 0
	goto C
jw:
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	b0 = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if nd == 0 {
		goto kz
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(nd)+16))
	if H6 != 0 {
		bg = 0
		goto C
	}
kz:
	eT = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	if eT != 0 {
		goto kA
	}
kB:
	if base.B2i32(uint32(b0) < 25494656)&base.B2i32(25493792 <= uint32(b0)) != 0 {
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(nc)+8))
	if eU == 0 {
		goto kC
	}
	ne = *(*int32)(unsafe.Add(a, uint32(eU)))
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(ne)+4)))
	if H9&16 == 0 {
		goto h
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia-12)))
	if Ib != 0 {
		goto h
	}
	eV = ne
kD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+8)))
	if Ic&4 != 0 {
		goto h
	}
	nf = *(*int32)(unsafe.Add(a, uint32(eV)))
	b1 = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if ng != 0 {
		goto kE
	}
kF:
	eW = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if eW != 0 {
		goto kG
	}
kH:
	if base.B2i32(uint32(b1) < 25494656)&base.B2i32(25493792 <= uint32(b1)) != 0 {
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(nf)+8))
	if eX == 0 {
		goto kI
	}
	nh = *(*int32)(unsafe.Add(a, uint32(eX)))
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(nh)+4)))
	if Ig&16 == 0 {
		goto h
	}
	Ih = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih-12)))
	if Ii == 0 {
		eV = nh
		goto kD
	}
	goto h
kA:
	H7 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if H7 != 0 {
		goto h
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	if H8 != 0 {
		goto h
	}
	goto kB
kC:
	bg = 1
	goto C
kE:
	Id = *(*int32)(unsafe.Add(a, uint32(ng)+16))
	if Id != 0 {
		goto h
	}
	goto kF
kG:
	Ie = *(*int32)(unsafe.Add(a, uint32(eW)))
	if Ie != 0 {
		goto h
	}
	If = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	if If != 0 {
		goto h
	}
	goto kH
kI:
	bg = 1
	goto C
jx:
	nk = l0 + 16
	ax = nj
kJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = *(*int32)(unsafe.Add(a, uint32(Ij)+88))
	Im = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	b2 = *(*int32)(unsafe.Add(a, uint32(Im+56)))
	In = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if In == ax {
		goto kK
	}
	Io = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if Io == 0 {
		goto ax
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(b2)+36))
	if ax != Ip {
		goto ax
	}
	eY = 23
	eZ = 1148
ay:
	Ir = *(*int32)(unsafe.Add(a, uint32(eZ+nl)+4))
	if Ir == 0 {
		m.StepsLeft = b - 1
		Fn4745(m, l0, eY)
		a = m.M
		b = m.StepsLeft
		goto at
	}
kL:
	m.StepsLeft = b - 1
	nm = Fn4770(m, l0, ax, 0)
	a = m.M
	b = m.StepsLeft
	Is = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, nm, Is)
	a = m.M
	b = m.StepsLeft
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	It = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nn == It {
		goto kM
	}
	no = nn
kN:
	Iw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ix = 64
	*(*uint8)(unsafe.Add(a, uint32(no+Iw))) = uint8(Ix)
	Iy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	np = Iy + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = np
	e0 = np
kO:
	IB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if IB == e0 {
		goto kP
	}
	nq = e0
kQ:
	IE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	IF = 0
	*(*uint8)(unsafe.Add(a, uint32(nq+IE))) = uint8(IF)
	IG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = IG + 1
kR:
	II = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = II + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, nm)
	a = m.M
	b = m.StepsLeft
	IJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)))
	nr = *(*int32)(unsafe.Add(a, uint32(IK)+8))
	if nr != 0 {
		ax = nr
		goto kJ
	}
	goto at
kK:
	eY = 22
	eZ = 1140
	goto ay
ax:
	Iq = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if ax != Iq {
		goto kL
	}
	eY = 24
	eZ = 1156
	goto ay
kS:
	Iz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Iz)
	IA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e0 = IA
	goto kO
kM:
	m.StepsLeft = b - 1
	Iu = Fn1773(m, nk, 1)
	a = m.M
	b = m.StepsLeft
	if Iu == 0 {
		goto kS
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	no = Iv
	goto kN
kT:
	IH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(IH)
	goto kR
kP:
	m.StepsLeft = b - 1
	IC = Fn1773(m, nk, 1)
	a = m.M
	b = m.StepsLeft
	if IC == 0 {
		goto kT
	}
	ID = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nq = ID
	goto kQ
kU:
	IR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(IR)
	IS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e1 = IS
	goto jA
jy:
	m.StepsLeft = b - 1
	IM = Fn11088(m, ns, 1, 64)
	a = m.M
	b = m.StepsLeft
	if IM == 0 {
		goto kU
	}
	IN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nu = IN
	goto jz
kV:
	IY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(IY)
	goto jD
jB:
	m.StepsLeft = b - 1
	IU = Fn11088(m, ns, 1, 64)
	a = m.M
	b = m.StepsLeft
	if IU == 0 {
		goto kV
	}
	IV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nw = IV
	goto jC
jE:
	q2 = *(*int64)(unsafe.Add(a, uint32(nz+K<<3)))
	q3 = q2 & -4294967296
	if base.B2i32(base.I32_wrap_i64(q2) != 1)&base.B2i32(q3 == -506806140928) != 0 {
		goto x
	}
	if q3 != -506806140928 {
		F = E
		goto f
	}
	goto jF
jH:
	e3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+4)))
	if I7&16 == 0 {
		F = E
		goto f
	}
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+8)))
	if I8&4 != 0 {
		F = E
		goto f
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(I9)))
	if base.B2i32(25493792 <= uint32(e4))&base.B2i32(uint32(e4) < 25494656) != 0 {
		F = E
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if e5 == 0 {
		goto az
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(e5)+16))
	if Ja == 0 {
		goto az
	}
	nC = *(*int32)(unsafe.Add(a, uint32(e5)+20))
	if nC == 0 {
		F = E
		goto f
	}
	Jb = *(*int32)(unsafe.Add(a, uint32(aQ&-1048576)+4))
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	Jd = m.T0[nC].(func(*base.Module, int32, int32, int32) int32)(m, Jc, 1, aQ)
	a = m.M
	b = m.StepsLeft
	if Jd != 0 {
		F = E
		goto f
	}
az:
	Je = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Jf = *(*int32)(unsafe.Add(a, uint32(Je-12)))
	if Jf == 0 {
		nB = aQ
		goto jG
	}
	F = E
	goto f
kW:
	Jp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Jp)
	Jq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e6 = Jq
	goto jK
jI:
	m.StepsLeft = b - 1
	Jk = Fn1773(m, nD, 1)
	a = m.M
	b = m.StepsLeft
	if Jk == 0 {
		goto kW
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nF = Jl
	goto jJ
kX:
	Jx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Jx)
	goto jN
jL:
	m.StepsLeft = b - 1
	Js = Fn1773(m, nD, 1)
	a = m.M
	b = m.StepsLeft
	if Js == 0 {
		goto kX
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nH = Jt
	goto jM
kY:
	JF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(JF)
	JG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e7 = JG
	goto jQ
jO:
	m.StepsLeft = b - 1
	JA = Fn11088(m, b4, 1, 64)
	a = m.M
	b = m.StepsLeft
	if JA == 0 {
		goto kY
	}
	JB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nJ = JB
	goto jP
kZ:
	JN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(JN)
	goto jT
jR:
	m.StepsLeft = b - 1
	JI = Fn11088(m, b4, 1, 64)
	a = m.M
	b = m.StepsLeft
	if JI == 0 {
		goto kZ
	}
	JJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nL = JJ
	goto jS
jU:
	if nN == b6 {
		goto k0
	}
	nP = b6
k1:
	JU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	JV = 23
	*(*uint8)(unsafe.Add(a, uint32(nP+JU))) = uint8(JV)
	JW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nQ = JW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nQ
	e8 = nQ
k2:
	JZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if JZ == e8 {
		goto k3
	}
	nR = e8
k4:
	J2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J3 = 0
	*(*uint8)(unsafe.Add(a, uint32(nR+J2))) = uint8(J3)
	J4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J4 + 1
k5:
	J6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J6 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, nM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(nO), 6)
	a = m.M
	b = m.StepsLeft
	goto j1
k6:
	JX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(JX)
	JY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e8 = JY
	goto k2
k0:
	m.StepsLeft = b - 1
	JS = Fn1773(m, b5, 1)
	a = m.M
	b = m.StepsLeft
	if JS == 0 {
		goto k6
	}
	JT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nP = JT
	goto k1
k7:
	J5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J5)
	goto k5
k3:
	m.StepsLeft = b - 1
	J0 = Fn1773(m, b5, 1)
	a = m.M
	b = m.StepsLeft
	if J0 == 0 {
		goto k7
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nR = J1
	goto k4
k8:
	Kc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Kc)
	Kd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e9 = Kd
	goto jX
jV:
	m.StepsLeft = b - 1
	J7 = Fn1773(m, b5, 1)
	a = m.M
	b = m.StepsLeft
	if J7 == 0 {
		goto k8
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nS = J8
	goto jW
k9:
	Kk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Kk)
	goto j0
jY:
	m.StepsLeft = b - 1
	Kf = Fn1773(m, b5, 1)
	a = m.M
	b = m.StepsLeft
	if Kf == 0 {
		goto k9
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nU = Kg
	goto jZ
j2:
	nW = l0 + 16
	ay = nV
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = *(*int32)(unsafe.Add(a, uint32(JP)+88))
	Ko = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	b7 = *(*int32)(unsafe.Add(a, uint32(Ko+56)))
	Kp = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	if Kp == ay {
		goto lb
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	if Kq == 0 {
		goto aA
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(b7)+36))
	if ay != Kr {
		goto aA
	}
	fa = 23
	fb = 1148
aB:
	Kt = *(*int32)(unsafe.Add(a, uint32(fb+nX)+4))
	if Kt == 0 {
		m.StepsLeft = b - 1
		Fn4745(m, l0, fa)
		a = m.M
		b = m.StepsLeft
		goto au
	}
lc:
	m.StepsLeft = b - 1
	nY = Fn4770(m, l0, ay, 0)
	a = m.M
	b = m.StepsLeft
	Ku = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, nY, Ku)
	a = m.M
	b = m.StepsLeft
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Kv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nZ == Kv {
		goto ld
	}
	n0 = nZ
le:
	Ky = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Kz = 64
	*(*uint8)(unsafe.Add(a, uint32(n0+Ky))) = uint8(Kz)
	KA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n1 = KA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n1
	fc = n1
lf:
	KD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if KD == fc {
		goto lg
	}
	n2 = fc
lh:
	KG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	KH = 0
	*(*uint8)(unsafe.Add(a, uint32(n2+KG))) = uint8(KH)
	KI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = KI + 1
li:
	KK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = KK + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, nY)
	a = m.M
	b = m.StepsLeft
	KL = *(*int32)(unsafe.Add(a, uint32(ay)))
	KM = *(*int32)(unsafe.Add(a, uint32(KL)))
	n3 = *(*int32)(unsafe.Add(a, uint32(KM)+8))
	if n3 != 0 {
		ay = n3
		goto la
	}
	goto au
lb:
	fa = 22
	fb = 1140
	goto aB
aA:
	Ks = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if ay != Ks {
		goto lc
	}
	fa = 24
	fb = 1156
	goto aB
lj:
	KB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(KB)
	KC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fc = KC
	goto lf
ld:
	m.StepsLeft = b - 1
	Kw = Fn1773(m, nW, 1)
	a = m.M
	b = m.StepsLeft
	if Kw == 0 {
		goto lj
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n0 = Kx
	goto le
lk:
	KJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(KJ)
	goto li
lg:
	m.StepsLeft = b - 1
	KE = Fn1773(m, nW, 1)
	a = m.M
	b = m.StepsLeft
	if KE == 0 {
		goto lk
	}
	KF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n2 = KF
	goto lh
ll:
	KT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(KT)
	KU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fd = KU
	goto j5
j3:
	m.StepsLeft = b - 1
	KO = Fn11088(m, b4, 1, 64)
	a = m.M
	b = m.StepsLeft
	if KO == 0 {
		goto ll
	}
	KP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n5 = KP
	goto j4
lm:
	K0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K0)
	goto j8
j6:
	m.StepsLeft = b - 1
	KW = Fn11088(m, b4, 1, 64)
	a = m.M
	b = m.StepsLeft
	if KW == 0 {
		goto lm
	}
	KX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n7 = KX
	goto j7
j9:
	oa = 10
	goto ka
ln:
	Lb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Lb)
	Lc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fh = Lc
	goto kd
kb:
	m.StepsLeft = b - 1
	K6 = Fn11088(m, ob, 1, 64)
	a = m.M
	b = m.StepsLeft
	if K6 == 0 {
		goto ln
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	od = K7
	goto kc
lo:
	Li = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Li)
	goto kg
ke:
	m.StepsLeft = b - 1
	Le = Fn11088(m, ob, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Le == 0 {
		goto lo
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	of = Lf
	goto kf
aw:
	if fi == 25454128 {
		goto lp
	}
	on = 11
lq:
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, on, 25)
	a = m.M
	b = m.StepsLeft
	Lw = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Lx = *(*int32)(unsafe.Add(a, uint32(bh)))
	oo = 0
	ca = l0 + 16
	op = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)))
	oq = *(*int32)(unsafe.Add(a, uint32(Ly)+8))
	if oq != 0 {
		goto lr
	}
	if op == cb {
		goto ls
	}
	ou = cb
lt:
	LQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	LR = 24
	*(*uint8)(unsafe.Add(a, uint32(ou+LQ))) = uint8(LR)
	LS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ov = LS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ov
	fo = ov
lu:
	LV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if LV == fo {
		goto lv
	}
	ow = fo
lw:
	LY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	LZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ow+LY))) = uint8(LZ)
	L0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L0 + 1
lx:
	L3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L3 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, oo)
	a = m.M
	b = m.StepsLeft
ly:
	L9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	Ma = *(*int32)(unsafe.Add(a, uint32(L9)))
	ox = *(*int32)(unsafe.Add(a, uint32(Ma)+8))
	if ox != 0 {
		goto lz
	}
aC:
	oG = l0 + 16
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	MA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oH == MA {
		goto lA
	}
	oI = oH
lB:
	MD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ME = 20
	*(*uint8)(unsafe.Add(a, uint32(oI+MD))) = uint8(ME)
	MF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oJ = MF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oJ
	fs = oJ
lC:
	MI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if MI == fs {
		goto lD
	}
	oK = fs
lE:
	ML = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oL = 1
	*(*uint8)(unsafe.Add(a, uint32(oK+ML))) = uint8(oL)
	MM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = MM + oL
lF:
	oM = 1
	MO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = MO + oM
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8512950
	G = oM
	goto g
ki:
	Lq = *(*int32)(unsafe.Add(a, uint32(ol)+16))
	if Lq != 0 {
		G = H
		goto g
	}
	goto kj
kk:
	Lr = *(*int32)(unsafe.Add(a, uint32(fl)))
	if Lr != 0 {
		G = H
		goto g
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	if Ls != 0 {
		G = H
		goto g
	}
	goto kl
lp:
	on = 10
	goto lq
lr:
	if op == cb {
		goto lG
	}
	or = cb
lH:
	LB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	LC = 23
	*(*uint8)(unsafe.Add(a, uint32(or+LB))) = uint8(LC)
	LD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	os = LD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = os
	fn = os
lI:
	LG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if LG == fn {
		goto lJ
	}
	ot = fn
lK:
	LJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	LK = 0
	*(*uint8)(unsafe.Add(a, uint32(ot+LJ))) = uint8(LK)
	LL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = LL + 1
lL:
	LN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = LN + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, oo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(oq), 6)
	a = m.M
	b = m.StepsLeft
	goto ly
lM:
	LE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(LE)
	LF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fn = LF
	goto lI
lG:
	m.StepsLeft = b - 1
	Lz = Fn1773(m, ca, 1)
	a = m.M
	b = m.StepsLeft
	if Lz == 0 {
		goto lM
	}
	LA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	or = LA
	goto lH
lN:
	LM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(LM)
	goto lL
lJ:
	m.StepsLeft = b - 1
	LH = Fn1773(m, ca, 1)
	a = m.M
	b = m.StepsLeft
	if LH == 0 {
		goto lN
	}
	LI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ot = LI
	goto lK
lO:
	LT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(LT)
	LU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fo = LU
	goto lu
ls:
	m.StepsLeft = b - 1
	LO = Fn1773(m, ca, 1)
	a = m.M
	b = m.StepsLeft
	if LO == 0 {
		goto lO
	}
	LP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ou = LP
	goto lt
lP:
	L2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(L2)
	goto lx
lv:
	m.StepsLeft = b - 1
	LW = Fn1773(m, ca, 1)
	a = m.M
	b = m.StepsLeft
	if LW == 0 {
		goto lP
	}
	LX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ow = LX
	goto lw
lz:
	oy = l0 + 16
	az = ox
lQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = *(*int32)(unsafe.Add(a, uint32(Lw)+88))
	Mb = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(Mb+56)))
	Mc = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if Mc == az {
		goto lR
	}
	Md = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	if Md == 0 {
		goto aD
	}
	Me = *(*int32)(unsafe.Add(a, uint32(cc)+36))
	if az != Me {
		goto aD
	}
	fp = 23
	fq = 1148
aE:
	Mg = *(*int32)(unsafe.Add(a, uint32(fq+oz)+4))
	if Mg == 0 {
		m.StepsLeft = b - 1
		Fn4745(m, l0, fp)
		a = m.M
		b = m.StepsLeft
		goto aC
	}
lS:
	m.StepsLeft = b - 1
	oA = Fn4770(m, l0, az, 0)
	a = m.M
	b = m.StepsLeft
	Mh = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, oA, Mh)
	a = m.M
	b = m.StepsLeft
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Mi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oB == Mi {
		goto lT
	}
	oC = oB
lU:
	Ml = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Mm = 64
	*(*uint8)(unsafe.Add(a, uint32(oC+Ml))) = uint8(Mm)
	Mn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oD = Mn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oD
	fr = oD
lV:
	Mq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Mq == fr {
		goto lW
	}
	oE = fr
lX:
	Mt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Mu = 0
	*(*uint8)(unsafe.Add(a, uint32(oE+Mt))) = uint8(Mu)
	Mv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Mv + 1
lY:
	Mx = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Mx + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, oA)
	a = m.M
	b = m.StepsLeft
	My = *(*int32)(unsafe.Add(a, uint32(az)))
	Mz = *(*int32)(unsafe.Add(a, uint32(My)))
	oF = *(*int32)(unsafe.Add(a, uint32(Mz)+8))
	if oF != 0 {
		az = oF
		goto lQ
	}
	goto aC
lR:
	fp = 22
	fq = 1140
	goto aE
aD:
	Mf = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if az != Mf {
		goto lS
	}
	fp = 24
	fq = 1156
	goto aE
lZ:
	Mo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Mo)
	Mp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fr = Mp
	goto lV
lT:
	m.StepsLeft = b - 1
	Mj = Fn1773(m, oy, 1)
	a = m.M
	b = m.StepsLeft
	if Mj == 0 {
		goto lZ
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oC = Mk
	goto lU
l0:
	Mw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Mw)
	goto lY
lW:
	m.StepsLeft = b - 1
	Mr = Fn1773(m, oy, 1)
	a = m.M
	b = m.StepsLeft
	if Mr == 0 {
		goto l0
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oE = Ms
	goto lX
l1:
	MG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(MG)
	MH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fs = MH
	goto lC
lA:
	m.StepsLeft = b - 1
	MB = Fn11088(m, oG, 1, 64)
	a = m.M
	b = m.StepsLeft
	if MB == 0 {
		goto l1
	}
	MC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oI = MC
	goto lB
l2:
	MN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(MN)
	goto lF
lD:
	m.StepsLeft = b - 1
	MJ = Fn11088(m, oG, 1, 64)
	a = m.M
	b = m.StepsLeft
	if MJ == 0 {
		goto l2
	}
	MK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oK = MK
	goto lE
km:
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if MR == 1 {
		goto l3
	}
	oT = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, oT, oN, 4, oT, 20)
	a = m.M
	b = m.StepsLeft
l4:
	oU = l0 + 16
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	M8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oV == M8 {
		goto l5
	}
	oW = oV
l6:
	Nb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Nc = 75
	*(*uint8)(unsafe.Add(a, uint32(oW+Nb))) = uint8(Nc)
	Nd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oX = Nd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oX
	fu = oX
l7:
	Ng = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Ng == fu {
		goto l8
	}
	oY = fu
l9:
	Nj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Nk = 0
	*(*uint8)(unsafe.Add(a, uint32(oY+Nj))) = uint8(Nk)
	Nl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Nl + 1
ma:
	Nn = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Nn + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	cd = l0 + 16
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	No = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if uint32((No-3)&255) <= 1 {
		goto mb
	}
	if ce == oZ {
		goto mc
	}
	o4 = ce
md:
	NF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	NG = 59
	*(*uint8)(unsafe.Add(a, uint32(o4+NF))) = uint8(NG)
	NH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o5 = NH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o5
	fw = o5
me:
	NK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if NK == fw {
		goto mf
	}
	o6 = fw
mg:
	NN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o7 = 1
	*(*uint8)(unsafe.Add(a, uint32(o6+NN))) = uint8(o7)
	NO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = NO + o7
mh:
	NQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = NQ + 1
	o8 = U
	o9 = 0
mi:
	m.StepsLeft = b - 1
	Fn4706(m, l0, o9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, o8)
	a = m.M
	b = m.StepsLeft
	NR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if NR == 1 {
		goto mj
	}
	pa = 8414059
mk:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = pa
	pb = 1
	goto kn
l3:
	oO = l0 + 16
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	MS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oP == MS {
		goto ml
	}
	oQ = oP
mm:
	MV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	MW = 46
	*(*uint8)(unsafe.Add(a, uint32(oQ+MV))) = uint8(MW)
	MX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oR = MX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oR
	ft = oR
mn:
	M0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if M0 == ft {
		goto mo
	}
	oS = ft
mp:
	M3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	M4 = 0
	*(*uint8)(unsafe.Add(a, uint32(oS+M3))) = uint8(M4)
	M5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = M5 + 1
mq:
	M7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = M7 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto l4
mr:
	MY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(MY)
	MZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ft = MZ
	goto mn
ml:
	m.StepsLeft = b - 1
	MT = Fn11088(m, oO, 1, 64)
	a = m.M
	b = m.StepsLeft
	if MT == 0 {
		goto mr
	}
	MU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oQ = MU
	goto mm
ms:
	M6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(M6)
	goto mq
mo:
	m.StepsLeft = b - 1
	M1 = Fn11088(m, oO, 1, 64)
	a = m.M
	b = m.StepsLeft
	if M1 == 0 {
		goto ms
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oS = M2
	goto mp
mt:
	Ne = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ne)
	Nf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fu = Nf
	goto l7
l5:
	m.StepsLeft = b - 1
	M9 = Fn1773(m, oU, 1)
	a = m.M
	b = m.StepsLeft
	if M9 == 0 {
		goto mt
	}
	Na = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oW = Na
	goto l6
mu:
	Nm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Nm)
	goto ma
l8:
	m.StepsLeft = b - 1
	Nh = Fn1773(m, oU, 1)
	a = m.M
	b = m.StepsLeft
	if Nh == 0 {
		goto mu
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oY = Ni
	goto l9
mb:
	if ce == oZ {
		goto mv
	}
	o0 = ce
mw:
	Nr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ns = 60
	*(*uint8)(unsafe.Add(a, uint32(o0+Nr))) = uint8(Ns)
	Nt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o1 = Nt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o1
	fv = o1
mx:
	Nw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Nw == fv {
		goto my
	}
	o2 = fv
mz:
	Nz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o3 = 1
	*(*uint8)(unsafe.Add(a, uint32(o2+Nz))) = uint8(o3)
	NA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = NA + o3
mA:
	NC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = NC + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	o8 = bu
	o9 = U
	goto mi
mB:
	Nu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Nu)
	Nv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fv = Nv
	goto mx
mv:
	m.StepsLeft = b - 1
	Np = Fn11088(m, cd, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Np == 0 {
		goto mB
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o0 = Nq
	goto mw
mC:
	NB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(NB)
	goto mA
my:
	m.StepsLeft = b - 1
	Nx = Fn11088(m, cd, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Nx == 0 {
		goto mC
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o2 = Ny
	goto mz
mD:
	NI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(NI)
	NJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fw = NJ
	goto me
mc:
	m.StepsLeft = b - 1
	ND = Fn11088(m, cd, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ND == 0 {
		goto mD
	}
	NE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o4 = NE
	goto md
mE:
	NP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(NP)
	goto mh
mf:
	m.StepsLeft = b - 1
	NL = Fn11088(m, cd, 1, 64)
	a = m.M
	b = m.StepsLeft
	if NL == 0 {
		goto mE
	}
	NM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o6 = NM
	goto mg
mj:
	pa = 8534320
	goto mk
aQ:
	if 18446743528248705024 <= uint64(bn) {
		goto mF
	}
	pc = 0
mG:
	switch pc - 4 {
	case 0, 2, 6:
		goto D
	default:
		aR = 9
	case 4:
		goto mH
	case 7, 8:
		goto mI
	case 9:
		goto mJ
	case 10:
		goto mK
	case 11:
		goto mL
	}
E:
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+88))
	N0 = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	pf = *(*int32)(unsafe.Add(a, uint32(N0+56)))
	pg = aR << 3
	N1 = *(*int32)(unsafe.Add(a, uint32(pf+pg)))
	if N1 != 0 {
		goto mM
	}
	ph = pe + 72
	m.StepsLeft = b - 1
	N2 = Fn6632(m, pd, ph, aR, 1)
	a = m.M
	b = m.StepsLeft
	if N2 == 0 {
		goto mN
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(ph)))
	N4 = *(*int32)(unsafe.Add(a, uint32(N3+56)))
	pi = N4
mO:
	bi = *(*int32)(unsafe.Add(a, uint32(pi+pg)+4))
	if bi != 0 {
		goto mP
	}
mN:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	N5 = *(*int32)(unsafe.Add(a, uint32(x)+1100))
	if N5 < 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x)+1100)) = 0
	fx = x + 1104
	N6 = *(*int32)(unsafe.Add(a, uint32(x)+1104))
	if fx == N6 {
		goto mQ
	}
mR:
	*(*int64)(unsafe.Add(a, uint32(x)+1120)) = -523986010112
	fz = x + 1128
	N7 = *(*int32)(unsafe.Add(a, uint32(x)+1128))
	if fz == N7 {
		goto mS
	}
mT:
	*(*int32)(unsafe.Add(a, uint32(x)+1140)) = 0
D:
	Oq = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	SA = int64(*(*uint32)(unsafe.Add(a, uint32(Oq)+4)))
	if SA<<32 != -489626271744 {
		goto aF
	}
	Or = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Os = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)+112))
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[2])))
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)+1004))
	if Or != Ov {
		goto aF
	}
	cf = l0 + 16
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ow = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pt == Ow {
		goto mU
	}
	pu = pt
mV:
	Oz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	OA = 7
	*(*uint8)(unsafe.Add(a, uint32(pu+Oz))) = uint8(OA)
	OB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pv = OB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pv
	fW = pv
mW:
	Qy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Qy == fW {
		goto mX
	}
	p9 = fW
mY:
	QB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	QC = 0
	*(*uint8)(unsafe.Add(a, uint32(p9+QB))) = uint8(QC)
	QD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = QD + 1
mZ:
	QF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = QF + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	QG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch QG {
	case 0, 3:
		goto m0
	default:
	}
	QH = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	QI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, QH, QI)
	a = m.M
	b = m.StepsLeft
m0:
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	QJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qa == QJ {
		goto m1
	}
	qb = qa
m2:
	QM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	QN = 43
	*(*uint8)(unsafe.Add(a, uint32(qb+QM))) = uint8(QN)
	QO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qc = QO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qc
	fX = qc
m3:
	QR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if QR == fX {
		goto m4
	}
	qd = fX
m5:
	QU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qe = 1
	*(*uint8)(unsafe.Add(a, uint32(qd+QU))) = uint8(qe)
	QV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = QV + qe
m6:
	qf = 1
	QX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = QX + qf
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8489585
	aU = qf
	an = c
	goto s
aF:
	goto V
m7:
	Qw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Qw)
	Qx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fW = Qx
	goto mW
m8:
	OC = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	q8 = *(*int64)(unsafe.Add(a, uint32(OC)))
	if uint64(q8) <= 18446743536838639615 {
		goto m9
	}
	OT = base.I32_wrap_i64(int64(uint64(q8)>>32)) & 15
	fJ = l0 + 16
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	OU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pB == OU {
		goto na
	}
	pC = pB
nb:
	OX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	OY = 19
	*(*uint8)(unsafe.Add(a, uint32(pC+OX))) = uint8(OY)
	OZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pD = OZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pD
	fK = pD
nc:
	O2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O2 == fK {
		goto nd
	}
	pE = fK
ne:
	O5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O6 = 0
	*(*uint8)(unsafe.Add(a, uint32(pE+O5))) = uint8(O6)
	O7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O7 + 1
nf:
	O9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = O9 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	pF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Pa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pF == Pa {
		goto ng
	}
	pG = pF
nh:
	Pd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(pG+Pd))) = uint8(OT)
	Pe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Pe + 1
aG:
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	switch Pg {
	case 0, 3:
		goto ni
	default:
	}
	Ph = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	Pi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, Ph, Pi)
	a = m.M
	b = m.StepsLeft
ni:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Pj = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	pH = 16
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = c + pH
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fL + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Pj
	pI = l0 + pH
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Pk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pJ == Pk {
		goto nj
	}
	pK = pJ
nk:
	Pn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Po = 101
	*(*uint8)(unsafe.Add(a, uint32(pK+Pn))) = uint8(Po)
	Pp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pL = Pp + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pL
	fM = pL
nl:
	Ps = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Ps == fM {
		goto nm
	}
	pM = fM
nn:
	Pv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Pw = 0
	*(*uint8)(unsafe.Add(a, uint32(pM+Pv))) = uint8(Pw)
	Px = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Px + 1
no:
	Pz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	pN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Pz + pN
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V + pN
	m.StepsLeft = b - 1
	Fn4706(m, l0, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(bi), 5)
	a = m.M
	b = m.StepsLeft
	switch s - 2 {
	case 0:
		goto np
	case 1, 2:
		goto nq
	default:
	}
	pO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	PA = *(*int32)(unsafe.Add(a, uint32(pO)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, V, PA)
	a = m.M
	b = m.StepsLeft
	PB = *(*int32)(unsafe.Add(a, uint32(pO)))
	PC = *(*int32)(unsafe.Add(a, uint32(PB)))
	pP = *(*int32)(unsafe.Add(a, uint32(PC)+8))
	if pP != 0 {
		goto nr
	}
ns:
	pS = l0 + 16
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	PI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pT == PI {
		goto nt
	}
	pU = pT
nu:
	PL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	PM = 62
	*(*uint8)(unsafe.Add(a, uint32(pU+PL))) = uint8(PM)
	PN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pV = PN + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pV
	fP = pV
nv:
	PQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if PQ == fP {
		goto nw
	}
	pW = fP
nx:
	PT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pX = 1
	*(*uint8)(unsafe.Add(a, uint32(pW+PT))) = uint8(pX)
	PU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = PU + pX
ny:
	PW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = PW + 1
	cj = 8492950
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = cj
	Qs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Qt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(Qs))) = Qt
	Qu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Qv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(Qu))) = Qv
	aU = 1
	an = c
	goto s
mH:
	aR = 5
	goto E
mI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
mJ:
	aR = 40
	goto E
mL:
	aR = 46
	goto E
mK:
	NV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	NW = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+112))
	NY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[2])))
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+1004))
	if NV == NZ {
		goto D
	}
	aR = 10
	goto E
mF:
	pc = base.I32_wrap_i64(int64(uint64(bn)>>32)) & 15
	goto mG
mP:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	N8 = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	*(*int32)(unsafe.Add(a, uint32(fB)+12)) = c + 36
	pl = 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fB + pl
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(y)
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	pn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fC = c + 44
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	N9 = m.G0
	af = N9 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = y
	*(*uint16)(unsafe.Add(a, uint32(af)+8)) = uint16(y)
	m.StepsLeft = b - 1
	Oa = Fn6859(m, pm, bi, pn, af+pl, af+4)
	a = m.M
	b = m.StepsLeft
	if Oa == y {
		s = y
		goto e
	}
	Ob = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	switch Ob {
	case 0:
		goto nz
	case 1:
		goto nA
	default:
		s = y
	}
e:
	m.G0 = af + 16
	if s != 0 {
		goto m8
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Op = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(Oo))) = Op
	goto D
mM:
	pi = pf
	goto mO
mQ:
	*(*int64)(unsafe.Add(a, uint32(x)+1120)) = -523986010112
	fy = *(*int32)(unsafe.Add(a, uint32(x)+112))
	*(*int32)(unsafe.Add(a, uint32(x)+1104)) = fy + 3936
	pj = *(*int32)(unsafe.Add(a, uint32(fy)+3940))
	*(*int32)(unsafe.Add(a, uint32(x)+1108)) = pj
	*(*int32)(unsafe.Add(a, uint32(pj))) = fx
	*(*int32)(unsafe.Add(a, uint32(fy)+3940)) = fx
	goto mR
mS:
	*(*int32)(unsafe.Add(a, uint32(x)+1140)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(x)+112))
	*(*int32)(unsafe.Add(a, uint32(x)+1128)) = fA + 3816
	pk = *(*int32)(unsafe.Add(a, uint32(fA)+3820))
	*(*int32)(unsafe.Add(a, uint32(x)+1132)) = pk
	*(*int32)(unsafe.Add(a, uint32(pk))) = fz
	*(*int32)(unsafe.Add(a, uint32(fA)+3820)) = fz
	goto mT
nz:
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if Ok == 197 {
		s = y
		goto e
	}
	fH = bi
nB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Ol = Fn4766(m, pm, fH, pn)
	a = m.M
	b = m.StepsLeft
	if Ol == 0 {
		s = y
		goto e
	}
	Om = *(*int32)(unsafe.Add(a, uint32(fH)))
	On = *(*int32)(unsafe.Add(a, uint32(Om)))
	ps = *(*int32)(unsafe.Add(a, uint32(On)+8))
	if ps != 0 {
		fH = ps
		goto nB
	}
	s = 1
	goto e
nA:
	Oc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(fC))) = Oc
	bj = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int64)(unsafe.Add(a, uint32(c+28))) = base.I64_extend_i32_u(bj) | 4294967296
	if bj&24 == 0 {
		goto nC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(fC)))
	if fD != 0 {
		goto nD
	}
	if bj&8 == 0 {
		s = y
		goto e
	}
nE:
	fF = int32(uint32(bj) >> 8)
	Oe = *(*int32)(unsafe.Add(a, uint32(fE)))
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+4))
	po = int32(uint32(Of)>>6) & 31
	if uint32(fF) < uint32(po) {
		goto nF
	}
	Og = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	pp = Og + (fF-po)<<3
nG:
	Oh = *(*int32)(unsafe.Add(a, uint32(pp)))
	fG = *(*int32)(unsafe.Add(a, uint32(Oh)))
	if fG == 0 {
		s = y
		goto e
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(fG)))
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	pq = *(*int32)(unsafe.Add(a, uint32(Oj)))
	if base.B2i32(pq != 25515568)&base.B2i32(pq != 25515592) != 0 {
		s = y
		goto e
	}
	gb = *(*int64)(unsafe.Add(a, uint32(fG+16)))
	if gb&7 == 3 {
		s = y
		goto e
	}
	if gb&224 == 0 {
		goto nH
	}
	if uint32(base.I32_wrap_i64(gb)) <= 24641535 {
		goto nI
	}
	pr = 0
nJ:
	s = pr
	goto e
nC:
	s = 2
	goto e
nD:
	if bj&8 == 0 {
		s = y
		goto e
	}
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if Od != 197 {
		goto nE
	}
	s = y
	goto e
nF:
	pp = fE + fF<<3 + 16
	goto nG
nH:
	s = 3
	goto e
nI:
	pr = 4
	goto nJ
mU:
	m.StepsLeft = b - 1
	Ox = Fn11088(m, cf, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Ox == 0 {
		goto m7
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pu = Oy
	goto mV
m9:
	pw = l0 + 16
	px = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	OD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if px == OD {
		goto nK
	}
	py = px
nL:
	OG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	OH = 10
	*(*uint8)(unsafe.Add(a, uint32(py+OG))) = uint8(OH)
	OI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pz = OI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pz
	fI = pz
nM:
	OL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if OL == fI {
		goto nN
	}
	pA = fI
nO:
	OO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	OP = 0
	*(*uint8)(unsafe.Add(a, uint32(pA+OO))) = uint8(OP)
	OQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = OQ + 1
nP:
	OS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = OS + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto aG
nQ:
	OJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(OJ)
	OK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fI = OK
	goto nM
nK:
	m.StepsLeft = b - 1
	OE = Fn11088(m, pw, 1, 64)
	a = m.M
	b = m.StepsLeft
	if OE == 0 {
		goto nQ
	}
	OF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	py = OF
	goto nL
nR:
	OR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(OR)
	goto nP
nN:
	m.StepsLeft = b - 1
	OM = Fn11088(m, pw, 1, 64)
	a = m.M
	b = m.StepsLeft
	if OM == 0 {
		goto nR
	}
	ON = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pA = ON
	goto nO
nS:
	O0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(O0)
	O1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fK = O1
	goto nc
na:
	m.StepsLeft = b - 1
	OV = Fn1773(m, fJ, 1)
	a = m.M
	b = m.StepsLeft
	if OV == 0 {
		goto nS
	}
	OW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pC = OW
	goto nb
nT:
	O8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(O8)
	goto nf
nd:
	m.StepsLeft = b - 1
	O3 = Fn1773(m, fJ, 1)
	a = m.M
	b = m.StepsLeft
	if O3 == 0 {
		goto nT
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pE = O4
	goto ne
nU:
	Pf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Pf)
	goto aG
ng:
	m.StepsLeft = b - 1
	Pb = Fn1773(m, fJ, 1)
	a = m.M
	b = m.StepsLeft
	if Pb == 0 {
		goto nU
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pG = Pc
	goto nh
nV:
	Pq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Pq)
	Pr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fM = Pr
	goto nl
nj:
	m.StepsLeft = b - 1
	Pl = Fn1773(m, pI, 1)
	a = m.M
	b = m.StepsLeft
	if Pl == 0 {
		goto nV
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pK = Pm
	goto nk
nW:
	Py = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Py)
	goto no
nm:
	m.StepsLeft = b - 1
	Pt = Fn1773(m, pI, 1)
	a = m.M
	b = m.StepsLeft
	if Pt == 0 {
		goto nW
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pM = Pu
	goto nn
nq:
	P6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if P6 == 0 {
		goto j
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4741(m, l0, P7, P8, d, fS, V, 0)
	a = m.M
	b = m.StepsLeft
	if s != 3 {
		goto aH
	}
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if P9 != 0 {
		goto aH
	}
	Qa = 0
	Qb = m.G0
	i = Qb - 80
	m.G0 = i
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Qc = *(*int32)(unsafe.Add(a, uint32(ci)+160))
	*(*int32)(unsafe.Add(a, uint32(ci)+160)) = Qc + 1
	fT = int32(uint32(fS) >> 8)
	fU = *(*int32)(unsafe.Add(a, uint32(fC)))
	Qd = *(*int32)(unsafe.Add(a, uint32(fU)))
	Qe = *(*int32)(unsafe.Add(a, uint32(Qd)+4))
	p1 = int32(uint32(Qe)>>6) & 31
	if uint32(fT) < uint32(p1) {
		goto nX
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	p2 = Qf + (fT-p1)<<3
nY:
	Qg = *(*int32)(unsafe.Add(a, uint32(p2)))
	p3 = *(*int32)(unsafe.Add(a, uint32(Qg)))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Qh = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	*(*int32)(unsafe.Add(a, uint32(fV)+12)) = i + 68
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = fV + 12
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = Qh
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Qi = *(*int32)(unsafe.Add(a, uint32(p4)+88))
	Qj = *(*int32)(unsafe.Add(a, uint32(p3)))
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj)))
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+4))
	Qm = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = Qm
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 25355312
	p5 = i + 76
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = p5
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = p5
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p4
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0
	p6 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(p6)
	*(*uint16)(unsafe.Add(a, uint32(i)+64)) = uint16(Qa)
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = p6
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 25428056
	p7 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(p7)
	if Ql == Qi {
		goto nZ
	}
	p8 = p7
n0:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = p8
	m.StepsLeft = b - 1
	Qn = Fn4765(m, i+4)
	a = m.M
	b = m.StepsLeft
	Qo = *(*int32)(unsafe.Add(a, uint32(i)+68))
	Qp = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(Qo))) = Qp
	Qq = *(*int32)(unsafe.Add(a, uint32(ci)+160))
	*(*int32)(unsafe.Add(a, uint32(ci)+160)) = Qq - 1
	m.G0 = i + 80
	if Qn != 0 {
		cj = 8458280
		goto Q
	}
aH:
	Qr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4743(m, l0, s, Qr, fS, 0)
	a = m.M
	b = m.StepsLeft
	cj = 8458280
	goto Q
np:
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if PX == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	PY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	PZ = m.G0
	bk = PZ - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = 0
	m.StepsLeft = b - 1
	P0 = Fn4767(m, l0, aS, PY, fQ, bk+12)
	a = m.M
	b = m.StepsLeft
	if P0 != 0 {
		goto n1
	}
	m.StepsLeft = b - 1
	pZ = Fn4769(m, l0, ch, aS, V)
	a = m.M
	b = m.StepsLeft
	fR = int32(uint32(fQ) >> 8)
	P4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	P5 = *(*int32)(unsafe.Add(a, uint32(P4)+4))
	p0 = int32(uint32(P5)>>6) & 31
	if uint32(fR) < uint32(p0) {
		goto n2
	}
	m.StepsLeft = b - 1
	Fn4705(m, l0, pZ, (fR-p0)<<3)
	a = m.M
	b = m.StepsLeft
aI:
	m.G0 = bk + 16
	cj = 8410076
	goto Q
nr:
	cg = pP
	pQ = V
	fN = 0
n3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fN) <= 3 {
		goto n4
	}
	m.StepsLeft = b - 1
	PE = Fn4764(m, l0, pQ)
	a = m.M
	b = m.StepsLeft
	fO = PE
n5:
	PF = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, fO, PF)
	a = m.M
	b = m.StepsLeft
	PG = *(*int32)(unsafe.Add(a, uint32(cg)))
	PH = *(*int32)(unsafe.Add(a, uint32(PG)))
	pR = *(*int32)(unsafe.Add(a, uint32(PH)+8))
	if pR != 0 {
		cg = pR
		pQ = fO
		fN = fN + 1
		goto n3
	}
	goto ns
n4:
	m.StepsLeft = b - 1
	PD = Fn4770(m, l0, cg, V)
	a = m.M
	b = m.StepsLeft
	fO = PD
	goto n5
n6:
	PO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(PO)
	PP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fP = PP
	goto nv
nt:
	m.StepsLeft = b - 1
	PJ = Fn1773(m, pS, 1)
	a = m.M
	b = m.StepsLeft
	if PJ == 0 {
		goto n6
	}
	PK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pU = PK
	goto nu
n7:
	PV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(PV)
	goto ny
nw:
	m.StepsLeft = b - 1
	PR = Fn1773(m, pS, 1)
	a = m.M
	b = m.StepsLeft
	if PR == 0 {
		goto n7
	}
	PS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pW = PS
	goto nx
n1:
	if ch == aS {
		goto n8
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, V, P1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P2 = Fn4738(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	pY = P2
n9:
	P3 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	m.StepsLeft = b - 1
	Fn4768(m, l0, aS, pY, fQ, P3)
	a = m.M
	b = m.StepsLeft
	goto aI
n8:
	m.StepsLeft = b - 1
	Fn4751(m, l0, V, ch)
	a = m.M
	b = m.StepsLeft
	pY = V
	goto n9
n2:
	m.StepsLeft = b - 1
	Fn4702(m, l0, pZ, fR<<3+16)
	a = m.M
	b = m.StepsLeft
	goto aI
nX:
	p2 = fU + fT<<3 + 16
	goto nY
nZ:
	p8 = 65537
	goto n0
oa:
	QE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(QE)
	goto mZ
mX:
	m.StepsLeft = b - 1
	Qz = Fn11088(m, cf, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Qz == 0 {
		goto oa
	}
	QA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p9 = QA
	goto mY
ob:
	QP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(QP)
	QQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fX = QQ
	goto m3
m1:
	m.StepsLeft = b - 1
	QK = Fn11088(m, cf, 1, 64)
	a = m.M
	b = m.StepsLeft
	if QK == 0 {
		goto ob
	}
	QL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qb = QL
	goto m2
oc:
	QW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(QW)
	goto m6
m4:
	m.StepsLeft = b - 1
	QS = Fn11088(m, cf, 1, 64)
	a = m.M
	b = m.StepsLeft
	if QS == 0 {
		goto oc
	}
	QT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qd = QT
	goto m5
aR:
	if qN != -489626271744 {
		goto R
	}
	fY = base.I32_wrap_i64(gc)
	if fY < 0 {
		goto aJ
	}
	bl = base.I32_wrap_i64(bn)
	QZ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if uint32(QZ) <= uint32(fY) {
		goto aJ
	}
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if Q0&16 != 0 {
		fZ = bl
		goto aK
	}
	qg = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	Q1 = *(*int32)(unsafe.Add(a, uint32(qg)+4))
	if uint32(fY) < uint32(Q1) {
		fZ = qg
		goto aK
	}
	Q2 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	fZ = Q2
aK:
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	qh = 0
	qi = base.B2i32(Q3&16 == qh)
	qj = qh
od:
	ck = l0 + 16
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qk == Q7 {
		goto oe
	}
	ql = qk
of:
	Ra = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Rb = 7
	*(*uint8)(unsafe.Add(a, uint32(ql+Ra))) = uint8(Rb)
	Rc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qm = Rc + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qm
	f0 = qm
og:
	Rf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Rf == f0 {
		goto oh
	}
	qn = f0
oi:
	Ri = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Rj = 0
	*(*uint8)(unsafe.Add(a, uint32(qn+Ri))) = uint8(Rj)
	Rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Rk + 1
oj:
	Rm = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Rm + cl
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Rn = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	SB = *(*int64)(unsafe.Add(a, uint32(Rn)))
	if SB&-4294967296 == -541165879296 {
		goto ok
	}
	m.StepsLeft = b - 1
	RE = Fn4795(m, l0, cl)
	a = m.M
	b = m.StepsLeft
	aT = RE
ol:
	if qj != 0 {
		goto om
	}
	if qi != 0 {
		goto on
	}
	qL = 0
oo:
	m.StepsLeft = b - 1
	Fn11173(m, l0, qL, aT, 0, 39)
	a = m.M
	b = m.StepsLeft
op:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8464541
	aU = 1
	an = c
	goto s
R:
	goto V
aJ:
	if gc&2147483648 != 0 {
		goto R
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)+88))
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+1160))
	if Q6 != 0 {
		goto R
	}
	qi = W
	qj = 1
	goto od
oq:
	Rd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Rd)
	Re = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f0 = Re
	goto og
oe:
	m.StepsLeft = b - 1
	Q8 = Fn11088(m, ck, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Q8 == 0 {
		goto oq
	}
	Q9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ql = Q9
	goto of
or:
	Rl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Rl)
	goto oj
oh:
	m.StepsLeft = b - 1
	Rg = Fn11088(m, ck, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Rg == 0 {
		goto or
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qn = Rh
	goto oi
ok:
	qo = l0 + 16
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ro = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qp == Ro {
		goto os
	}
	qq = qp
ot:
	Rr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Rs = 11
	*(*uint8)(unsafe.Add(a, uint32(qq+Rr))) = uint8(Rs)
	Rt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qr = Rt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qr
	f1 = qr
ou:
	Rw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Rw == f1 {
		goto ov
	}
	qs = f1
ow:
	Rz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	RA = 0
	*(*uint8)(unsafe.Add(a, uint32(qs+Rz))) = uint8(RA)
	RB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = RB + 1
ox:
	RD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = RD + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, cl)
	a = m.M
	b = m.StepsLeft
	aT = cl
	goto ol
oy:
	Ru = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ru)
	Rv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f1 = Rv
	goto ou
os:
	m.StepsLeft = b - 1
	Rp = Fn1773(m, qo, 1)
	a = m.M
	b = m.StepsLeft
	if Rp == 0 {
		goto oy
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qq = Rq
	goto ot
oz:
	RC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(RC)
	goto ox
ov:
	m.StepsLeft = b - 1
	Rx = Fn1773(m, qo, 1)
	a = m.M
	b = m.StepsLeft
	if Rx == 0 {
		goto oz
	}
	Ry = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qs = Ry
	goto ow
om:
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	RF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qt == RF {
		goto oA
	}
	qu = qt
oB:
	RI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	RJ = 72
	*(*uint8)(unsafe.Add(a, uint32(qu+RI))) = uint8(RJ)
	RK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qv = RK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qv
	f2 = qv
oC:
	RN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if RN == f2 {
		goto oD
	}
	qw = f2
oE:
	RQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	RR = 0
	*(*uint8)(unsafe.Add(a, uint32(qw+RQ))) = uint8(RR)
	RS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = RS + 1
oF:
	RU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = RU + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11172(m, l0, 24, 0, 26)
	a = m.M
	b = m.StepsLeft
	qx = l0 + 16
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	RV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qy == RV {
		goto oG
	}
	qz = qy
oH:
	RY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	RZ = 36
	*(*uint8)(unsafe.Add(a, uint32(qz+RY))) = uint8(RZ)
	R0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qA = R0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qA
	f3 = qA
oI:
	R3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R3 == f3 {
		goto oJ
	}
	qB = f3
oK:
	R6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qC = 1
	*(*uint8)(unsafe.Add(a, uint32(qB+R6))) = uint8(qC)
	R7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R7 + qC
oL:
	R9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	qD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R9 + qD
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f4 + qD
	m.StepsLeft = b - 1
	Fn4706(m, l0, f4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11173(m, l0, f4, aT, 1, 40)
	a = m.M
	b = m.StepsLeft
	goto op
oM:
	RL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(RL)
	RM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f2 = RM
	goto oC
oA:
	m.StepsLeft = b - 1
	RG = Fn11088(m, ck, 1, 64)
	a = m.M
	b = m.StepsLeft
	if RG == 0 {
		goto oM
	}
	RH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qu = RH
	goto oB
oN:
	RT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(RT)
	goto oF
oD:
	m.StepsLeft = b - 1
	RO = Fn11088(m, ck, 1, 64)
	a = m.M
	b = m.StepsLeft
	if RO == 0 {
		goto oN
	}
	RP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qw = RP
	goto oE
oO:
	R1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R1)
	R2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f3 = R2
	goto oI
oG:
	m.StepsLeft = b - 1
	RW = Fn1773(m, qx, 1)
	a = m.M
	b = m.StepsLeft
	if RW == 0 {
		goto oO
	}
	RX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qz = RX
	goto oH
oP:
	R8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(R8)
	goto oL
oJ:
	m.StepsLeft = b - 1
	R4 = Fn1773(m, qx, 1)
	a = m.M
	b = m.StepsLeft
	if R4 == 0 {
		goto oP
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qB = R5
	goto oK
on:
	qE = l0 + 16
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Sa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qF == Sa {
		goto oQ
	}
	qG = qF
oR:
	Sd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Se = 36
	*(*uint8)(unsafe.Add(a, uint32(qG+Sd))) = uint8(Se)
	Sf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qH = Sf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qH
	f5 = qH
oS:
	Si = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Si == f5 {
		goto oT
	}
	qI = f5
oU:
	Sl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qJ = 1
	*(*uint8)(unsafe.Add(a, uint32(qI+Sl))) = uint8(qJ)
	Sm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Sm + qJ
oV:
	So = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	qK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = So + qK
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f6 + qK
	m.StepsLeft = b - 1
	Fn4706(m, l0, f6)
	a = m.M
	b = m.StepsLeft
	qL = f6
	goto oo
oW:
	Sg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Sg)
	Sh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f5 = Sh
	goto oS
oQ:
	m.StepsLeft = b - 1
	Sb = Fn1773(m, qE, 1)
	a = m.M
	b = m.StepsLeft
	if Sb == 0 {
		goto oW
	}
	Sc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qG = Sc
	goto oR
oX:
	Sn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Sn)
	goto oV
oT:
	m.StepsLeft = b - 1
	Sj = Fn1773(m, qE, 1)
	a = m.M
	b = m.StepsLeft
	if Sj == 0 {
		goto oX
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qI = Sk
	goto oU
}
func Fn4880(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, p3, N, p4, p5, gF, p6, cN, cO, p7, gG, j, p8, p9, gH, bi int32
	var qa, r, qb, bj, qc, qd, gI, qe, gJ, gK, cP, ae, af, cQ, qf, qg int32
	var ac, qh, bk, bl, qi, qj, qk, ql, qm, gL, gM, qn, qo, qp, gN, gO int32
	var cR, qq, gP, cS, cT, gQ, cU, gR, cV, qr, qs, qt, cW, qu, qv, bm int32
	var qw, qx, gS, qy, qz, qA, ag, gT, qB, gU, qC, cX, gV, cY, qD, qE int32
	var qF, cZ, qG, qH, bn, qI, qJ, gW, qK, c0, qL, gX, qM, gY, qN, c1 int32
	var bo, bp, qO, c2, qP, aI, gZ, qQ, g0, qR, qS, qT, g1, qU, qV, qW int32
	var g2, qX, qY, c3, qZ, q0, q1, g3, q2, q3, q4, q5, q6, g4, X, g5 int32
	var q7, q8, q9, g6, ra, rb, rc, g7, rd, re, rf, g8, rg, rh, ri, g9 int32
	var rj, rk, c4, rl, rm, rn, ha, ro, rp, rq, rr, c5, bq, rs, rt, c6 int32
	var hb, ru, rv, rw, hc, rx, ry, rz, hd, rA, rB, c7, rC, rD, rE, he int32
	var rF, rG, rH, rI, rJ, rK, c8, hf, rL, rM, rN, hg, rO, rP, rQ, hh int32
	var rR, rS, c9, rT, rU, rV, hi, rW, rX, rY, rZ, r0, hj, da, hk, r1 int32
	var r2, r3, hl, r4, r5, r6, r7, hm, r8, r9, hn, k, ho, sa, sb, sc int32
	var hp, sd, se, sf, hq, sg, sh, db, si, sj, sk, hr, sl, sm, sn, so int32
	var sp, br, hs, sq, sr, ss, ht, st, su, sv, sw, hu, sx, sy, sz, hv int32
	var sA, sB, hw, sC, sD, dc, sE, sF, sG, hx, sH, sI, sJ, hy, sK, sL int32
	var dd, sM, sN, sO, hz, sP, sQ, sR, hA, sS, sT, de, sU, sV, sW, hB int32
	var sX, sY, sZ, s0, bs, s1, s2, s3, s4, ah, ai, aj, df, s5, g, s6 int32
	var dg, dh, P, Q, s7, hC, hD, hE, hF, aJ, s8, s9, ta, hG, hH, tb int32
	var bt, tc, td, te, tf, tg, th, ti, hI, hJ, hK, hL, tj, bu, tk, hM int32
	var hN, hO, tl, tm, tn, to, tp, hP, aK, x, hQ, tq, bv, hR, di, hS int32
	var hT, dj, hU, hV, dk, ak, dl, tr, ts, dm, bw, hW, tt, bx, hX, by int32
	var hY, bz, dn, hZ, tu, tv, do, h0, h1, h2, dp, dq, h3, h4, h5, tw int32
	var tx, ty, tz, tA, h6, tB, dr, ds, h7, tC, h8, dt, h9, ia, du, dv int32
	var ib, ic, tD, tE, id, ie, ig, ih, ii, tF, tG, tH, ij, ik, tI, tJ int32
	var tK, t, tL, dw, tM, dx, il, dy, tN, dz, im, in, tO, tP, io, tQ int32
	var tR, tS, tT, R, S, T, E, tU, d, tV, tW, ip, dA, dB, tX, tY int32
	var iq, tZ, t0, ir, al, t1, t2, dC, t3, is, it, t4, t5, bA, t6, t7 int32
	var dD, t8, iu, iv, t9, ua, ub, uc, ud, ue, uf, ug, uh, bB, ui, bC int32
	var uj, iw, uk, ul, um, un, uo, up, ix, aL, y, iy, uq, bD, iz, dE int32
	var iA, iB, dF, iC, iD, dG, am, dH, ur, us, dI, bE, iE, ut, bF, iF int32
	var bG, iG, bH, dJ, iH, uu, uv, dK, u, uw, dL, ux, dM, iI, dN, uy int32
	var dO, iJ, iK, dP, aM, dQ, dR, iL, uz, uA, uB, uC, iM, uD, uE, iN int32
	var uF, iO, dS, iP, iQ, uG, dT, dU, iR, iS, uH, iT, aN, aO, uI, iU int32
	var uJ, uK, bI, uL, uM, uN, uO, uP, uQ, uR, uS, iV, uT, uU, iW, uV int32
	var uW, uX, uY, uZ, iX, u0, u1, iY, u2, u3, u4, u5, F, G, u6, o int32
	var u7, u8, iZ, i0, bJ, dV, u9, va, i1, vb, vc, i2, i3, vd, i4, ve int32
	var dW, vf, i5, i6, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr int32
	var vs, i7, aP, i8, vt, bK, vu, vv, dX, vw, i9, ja, vx, vy, vz, jb int32
	var vA, jc, vB, vC, vD, vE, vF, jd, dY, dZ, vG, vH, je, vI, vJ, vK int32
	var vL, vM, H, jf, vN, vO, vP, jg, d0, an, vQ, vR, jh, ji, jj, aQ int32
	var jk, vS, bL, bM, jl, jm, vT, jn, vU, vV, jo, vW, vX, vY, bN, jp int32
	var vZ, d1, v0, i, jq, v1, jr, v2, v3, v4, js, v5, v6, v7, jt, v8 int32
	var v9, d2, wa, wb, wc, ju, wd, we, wf, wg, wh, jv, ao, jw, wi, wj int32
	var wk, jx, wl, wm, wn, jy, wo, wp, wq, jz, wr, ws, wt, jA, wu, wv int32
	var d3, ww, wx, wy, jB, wz, wA, wB, wC, wD, jC, wE, wF, wG, wH, wI int32
	var wJ, wK, jD, jE, jF, wL, wM, wN, jG, wO, wP, wQ, jH, wR, wS, d4 int32
	var wT, wU, wV, jI, wW, jJ, wX, wY, jK, wZ, jL, jM, jN, w0, w1, w2 int32
	var jO, w3, w4, w5, jP, w6, w7, d5, w8, w9, xa, jQ, xb, xc, xd, xe int32
	var aR, xf, jR, xg, xh, xi, jS, xj, jT, xk, xl, xm, jU, xn, xo, xp int32
	var jV, xq, xr, jW, xs, xt, d6, xu, xv, xw, jX, xx, xy, xz, jY, xA int32
	var xB, d7, xC, xD, xE, jZ, xF, xG, xH, j0, xI, xJ, d8, xK, xL, xM int32
	var j1, xN, xO, xP, xQ, j2, ad, xR, j3, xS, q, U, xT, xU, xV, xW int32
	var j4, xX, xY, xZ, x0, x1, x2, x3, B, x4, ap, x5, x6, x7, x8, x9 int32
	var ya, yb, yc, yd, ye, yf, yg, d9, j5, j6, j7, yh, yi, yj, ea, bO int32
	var bP, yk, eb, bQ, aS, bR, yl, ec, ed, bS, ym, ee, yn, yo, yp, yq int32
	var V, Y, ef, yr, ys, yt, yu, yv, j8, j9, yw, ka, kb, kc, yx, yy int32
	var yz, yA, yB, yC, kd, eg, yD, ke, yE, eh, yF, yG, bT, kf, yH, ei int32
	var kg, ej, yI, yJ, yK, ek, yL, yM, bU, yN, yO, kh, yP, ki, kj, yQ int32
	var yR, bV, kk, kl, km, yS, kn, yT, yU, el, ko, em, yV, yW, yX, en int32
	var yY, yZ, bW, y0, y1, kp, y2, kq, kr, y3, ks, y4, kt, ku, eo, ep int32
	var y5, y6, eq, er, y7, es, y8, kv, kw, kx, aT, y9, et, ky, za, zb int32
	var zc, kz, zd, ze, zf, kA, zg, zh, eu, zi, zj, zk, kB, zl, zm, zn int32
	var zo, zp, kC, ev, kD, zq, zr, zs, kE, zt, zu, zv, zw, ew, kF, zx int32
	var zy, zz, kG, zA, zB, zC, kH, zD, zE, ex, zF, zG, zH, kI, zI, zJ int32
	var zK, zL, zM, kJ, ey, kK, zN, zO, zP, kL, zQ, zR, zS, bX, kM, kN int32
	var zT, zU, zV, kO, zW, zX, zY, kP, zZ, z0, ez, z1, z2, z3, kQ, z4 int32
	var z5, z6, z7, eA, z8, z9, Aa, kR, kS, eB, Ab, aU, kT, Ac, Ad, Ae int32
	var kU, Af, Ag, Ah, kV, Ai, Aj, eC, Ak, Al, Am, kW, An, Ao, Ap, Aq int32
	var Ar, bY, kX, As, At, Au, kY, Av, Aw, Ax, Ay, Az, bZ, AA, AB, AC int32
	var eD, AD, AE, aV, AF, AG, kZ, aW, aq, AH, h, AI, AJ, AK, AL, AM int32
	var AN, AO, AP, k0, AQ, b0, AR, AS, k1, eE, AT, AU, b1, k2, AV, AW int32
	var k3, k4, AX, AY, AZ, A0, A1, A2, k5, A3, k6, A4, A5, k7, A6, A7 int32
	var k8, A8, A9, Ba, aX, Bb, eF, Bc, b2, Bd, k9, la, lb, Be, Bf, Bg int32
	var lc, Bh, Bi, Bj, ld, Bk, Bl, eG, Bm, Bn, Bo, le, Bp, Bq, Br, Bs int32
	var Bt, Bu, I, lf, Bv, Bw, Bx, lg, By, Bz, BA, lh, BB, BC, eH, BD int32
	var BE, BF, li, BG, BH, BI, BJ, BK, BL, eI, BM, lj, lk, BN, BO, ll int32
	var eJ, BP, BQ, lm, ln, lo, lp, eK, BR, aY, lq, BS, b3, lr, b4, ls int32
	var lt, BT, lu, eL, BU, aZ, lv, BV, BW, BX, lw, BY, BZ, B0, lx, B1 int32
	var B2, eM, B3, B4, B5, ly, B6, B7, B8, B9, Ca, b5, lz, Cb, Cc, Cd int32
	var lA, Ce, Cf, Cg, Ch, lB, lC, lD, Ci, a0, lE, Cj, Ck, Cl, lF, Cm int32
	var Cn, Co, lG, Cp, Cq, eN, Cr, Cs, Ct, lH, Cu, Cv, Cw, Cx, Cy, b6 int32
	var lI, Cz, CA, CB, lJ, CC, CD, CE, CF, lK, CG, CH, CI, lL, CJ, CK int32
	var CL, eO, b7, CM, CN, a1, C, CO, c, CP, CQ, CR, CS, b8, CT, CU int32
	var lM, eP, CV, lN, CW, lO, CX, CY, CZ, C0, b9, C1, C2, eQ, eR, C3 int32
	var C4, eS, lP, C5, eT, C6, C7, C8, lQ, C9, eU, ca, lR, Da, cb, eV int32
	var cc, lS, Db, Dc, lT, lU, Dd, De, Df, Dg, Dh, lV, Di, Dj, Dk, Dl int32
	var Dm, Dn, lW, eW, Do, Dp, lX, lY, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx int32
	var Dy, lZ, l1, eX, l2, Dz, DA, DB, DC, l3, DD, DE, DF, DG, ar, a2 int32
	var cd, l4, DH, DI, DJ, DK, DL, DM, l5, eY, DN, l6, DO, DP, DQ, DR int32
	var DS, DT, Z, as, ce, DU, eZ, DV, cf, DW, l7, l8, l9, DX, DY, DZ int32
	var ma, D0, D1, D2, mb, D3, D4, e0, D5, D6, D7, mc, D8, D9, Ea, Eb int32
	var Ec, Ed, J, md, Ee, Ef, Eg, me, Eh, Ei, Ej, mf, Ek, El, e1, Em int32
	var En, Eo, mg, Ep, Eq, Er, Es, Et, mh, mi, mj, a3, Eu, e2, Ev, mk int32
	var ml, Ew, Ex, e3, mm, Ey, Ez, mn, e4, EA, a4, mo, EB, cg, mp, e5 int32
	var mq, EC, ED, a5, mr, EE, EF, EG, ms, EH, EI, EJ, mt, EK, EL, e6 int32
	var EM, EN, EO, mu, EP, EQ, ER, ES, ET, ch, mv, EU, EV, EW, mw, EX int32
	var EY, EZ, E0, E1, a6, mx, E2, E3, E4, my, E5, E6, E7, mz, E8, E9 int32
	var e7, Fa, Fb, Fc, mA, Fd, Fe, Ff, Fg, Fh, ci, mB, Fi, Fj, Fk, mC int32
	var Fl, Fm, Fn, Fo, mD, Fp, Fq, Fr, mE, Fs, Ft, Fu, e8, D, Fv, Fw int32
	var a7, e9, Fx, e, Fy, Fz, FA, a8, FB, FC, FD, fa, FE, mF, fb, fc int32
	var at, au, a9, FF, mG, mH, FG, mI, ba, FH, FI, FJ, cj, FK, FL, FM int32
	var mJ, FN, FO, FP, av, ck, cl, FQ, mK, bb, z, mL, FR, cm, mM, fd int32
	var mN, mO, fe, mP, mQ, ff, aw, fg, FS, FT, fh, cn, mR, FU, co, mS int32
	var cp, mT, cq, fi, mU, FV, FW, fj, mV, mW, mX, fk, mY, fl, mZ, m0 int32
	var FX, FY, FZ, F0, F1, m1, F2, fm, fn, m2, m3, m4, fo, fp, m5, m6 int32
	var F3, F4, m7, m8, m9, na, nb, nc, F5, F6, F7, nd, F8, v, F9, fq int32
	var Ga, fr, ne, fs, Gb, ft, nf, ng, Gc, Gd, nh, Ge, Gf, Gg, Gh, ax int32
	var ay, az, Gi, Gj, cr, cs, Gk, f, Gl, Gm, Gn, Go, bc, Gp, Gq, Gr int32
	var fu, Gs, ni, fv, fw, aA, aB, bd, Gt, nj, nk, Gu, nl, aa, Gv, Gw int32
	var Gx, Gy, Gz, GA, nm, nn, GB, GC, ct, GD, GE, cu, GF, no, fx, A int32
	var np, GG, cv, nq, fy, nr, ns, fz, nt, nu, fA, aC, fB, GH, GI, fC int32
	var cw, nv, GJ, cx, nw, cy, nx, cz, fD, ny, GK, GL, fE, nz, nA, nB int32
	var fF, nC, fG, nD, nE, GM, GN, GO, GP, GQ, nF, GR, fH, nG, nH, GS int32
	var nI, nJ, fI, GT, GU, GV, nK, GW, w, GX, fJ, GY, fK, nL, fL, GZ int32
	var fM, nM, nN, G1, G2, nO, G3, G4, G5, G6, aD, aE, aF, G7, G8, be int32
	var nP, G9, p, Ha, nQ, fN, Hb, Hc, Hd, He, Hf, Hg, nR, fO, fP, nS int32
	var Hh, Hi, fQ, fR, nT, nU, Hj, nV, Hk, Hl, Hm, Hn, nW, Ho, Hp, Hq int32
	var Hr, Hs, Ht, nX, Hu, fS, Hv, fT, Hw, fU, nY, Hx, Hy, Hz, nZ, HA int32
	var HB, HC, n0, HD, HE, fV, HF, HG, HH, n1, HI, HJ, HK, HL, HM, n2 int32
	var fW, n3, HN, HO, HP, n4, HQ, HR, HS, HT, fX, n5, HU, HV, HW, n6 int32
	var HX, HY, HZ, n7, H0, H1, fY, H2, H3, H4, n8, H5, H6, H7, H8, H9 int32
	var n9, fZ, oa, Ia, Ib, Ic, ob, Id, Ie, If, K, O, oc, Ig, Ih, Ii int32
	var od, Ij, Ik, Il, oe, Im, In, f0, Io, Ip, Iq, of, Ir, Is, It, Iu int32
	var ab, Iv, Iw, Ix, Iy, f1, og, oh, Iz, IA, IB, IC, f2, ID, oi, IE int32
	var oj, IF, IG, IH, II, IJ, IK, IL, IM, IN, IO, IP, IQ, ok, f3, f4 int32
	var ol, f5, om, f6, IR, IS, IT, f7, IU, IV, cA, IW, IX, on, IY, IZ int32
	var I0, aG, oo, I1, op, I2, f8, oq, f9, I3, I4, I5, ga, I6, I7, cB int32
	var I8, I9, or, Ja, gb, Jb, os, Jc, ot, Jd, gc, gd, ge, ou, Je, Jf int32
	var Jg, ov, Jh, Ji, Jj, ow, Jk, Jl, gf, Jm, Jn, Jo, ox, Jp, Jq, Jr int32
	var Js, Jt, oy, aH, oz, Ju, Jv, Jw, oA, Jx, Jy, Jz, oB, JA, JB, JC int32
	var oC, JD, JE, JF, oD, JG, JH, gg, JI, JJ, JK, oE, JL, JM, JN, JO int32
	var JP, JQ, JR, JS, oF, JT, oG, oH, W, l, oI, JU, JV, JW, oJ, JX int32
	var JY, JZ, oK, J0, J1, gh, J2, J3, J4, oL, J5, J6, J7, J8, J9, cC int32
	var oM, Ka, Kb, Kc, oN, Kd, Ke, Kf, Kg, oO, Kh, Ki, Kj, oP, Kk, Kl int32
	var oQ, Km, Kn, gi, Ko, Kp, Kq, oR, Kr, Ks, Kt, oS, Ku, Kv, gj, Kw int32
	var Kx, Ky, oT, Kz, KA, KB, oU, KC, KD, gk, KE, KF, KG, oV, KH, KI int32
	var KJ, KK, n, oW, KL, KM, KN, oX, KO, KP, KQ, oY, KR, KS, gl, KT int32
	var KU, KV, oZ, KW, KX, KY, KZ, K0, cD, o0, K1, K2, K3, o1, K4, K5 int32
	var K6, K7, o2, K8, K9, La, o3, Lb, Lc, o4, Ld, Le, gm, Lf, Lg, Lh int32
	var o5, Li, Lj, Lk, o6, Ll, Lm, gn, Ln, Lo, Lp, o7, Lq, Lr, Ls, o8 int32
	var Lt, Lu, gp, Lv, Lw, Lx, o9, Ly, Lz, LA, LB, pa, LC, pb, pc, pd int32
	var gq, LD, LE, pe, pf, LF, cE, bf, pg, LG, LH, LI, ph, LJ, LK, LL int32
	var pi, LM, LN, gr, LO, LP, LQ, pj, LR, LS, LT, LU, LV, cF, pk, LW int32
	var LX, LY, pl, LZ, L0, L3, L4, pm, L7, Ma, Mb, pn, Mc, Md, Me, po int32
	var Mf, Mg, Mh, pp, Mi, Mj, Mk, pq, Ml, Mm, gs, Mn, Mo, Mp, pr, Mq int32
	var Mr, Ms, Mt, Mu, ps, cG, Mv, Mw, pt, Mx, My, Mz, pu, MA, MB, gt int32
	var MC, MD, ME, pv, MF, MG, MH, MI, MJ, MK, pw, ML, MM, MN, px, MO int32
	var MP, gu, MQ, MR, MS, py, MT, MU, MV, MW, MX, pz, pA, pB, MY, bg int32
	var pC, MZ, M0, M1, pD, M2, M3, M4, pE, M5, M6, gv, M7, M8, M9, pF int32
	var Na, Nb, Nc, Nd, Ne, cH, pG, Nf, Ng, Nh, pH, Ni, Nj, Nk, Nl, pI int32
	var Nm, Nn, No, pJ, Np, Nq, Nr, cI, cJ, L, Ns, Nt, gw int32
	var pK, cK, Nu, Nv, pL, Nw, Nx, Ny, Nz, NA, NB, NC, pM, gx, pN, ND int64
	var gy, NE, NF, NG, NH, NI, NJ, pO, pP, NK, NL, NM, NN, cL, NO, pQ int64
	var gz, cM, NP, pR, NQ, pS, gA, pT, pU, gB, bh, gC, gD, pV, NR, NS int64
	var NT, pW, gE, pX, pY, NU, NV, NW, NX, NY, pZ, NZ, N0, N1, N2, N3 int64
	var N4, N5, p0, p1, p2 int64
	_ = yl
	s = 0
	p3 = m.G0
	N = p3 - 16
	m.G0 = N
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(p4))))
	gF = p5 - 117
	if base.B2i32(18 < uint32(gF))|base.B2i32(int32(1)<<(uint(gF)%32)&507967 == s) != 0 {
		gw = s
		goto N
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	pK = *(*int64)(unsafe.Add(a, uint32(p6)))
	if pK&-4294967296 != -498216206336 {
		gw = s
		goto N
	}
	cN = base.I32_wrap_i64(pK)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	p7 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = N + 4
	gG = 12
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cO + gG
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = p7
	j = N + gG
	p8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	gH = *(*int32)(unsafe.Add(a, uint32(p9)))
	if gH == 25455664 {
		goto aA
	}
	jg = cN
	d0 = gH
aB:
	if base.B2i32(d0 == 25515568)|base.B2i32(d0 == 25515592) == 0 {
		goto aC
	}
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(jg+16))))
	if xR&224 != 0 {
		goto aD
	}
	AF = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(AF))))
	kZ = AG - 117
	if 4 < uint32(kZ) {
		goto O
	}
	aW = 1
	if aW<<(uint(kZ)%32)&19 == 0 {
		goto O
	}
	aq = 0
	AH = m.G0
	h = AH - 128
	m.G0 = h
	AI = *(*int32)(unsafe.Add(a, uint32(j)))
	AJ = *(*int32)(unsafe.Add(a, uint32(AI+24)))
	if AJ != 2790 {
		a1 = aq
		goto m
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if AK == 0 {
		goto aE
	}
	AM = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	AO = *(*int32)(unsafe.Add(a, uint32(AN)+12))
	AP = *(*int32)(unsafe.Add(a, uint32(AO-4)))
	k0 = AP
aF:
	if 375 < uint32(k0) {
		a1 = aq
		goto m
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pQ = *(*int64)(unsafe.Add(a, uint32(AQ)))
	if pQ&-4294967296 != -498216206336 {
		a1 = aq
		goto m
	}
	b0 = base.I32_wrap_i64(pQ)
	AR = *(*int32)(unsafe.Add(a, uint32(b0)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	k1 = *(*int32)(unsafe.Add(a, uint32(AS)))
	if base.B2i32(k1 != 25515568)&base.B2i32(k1 != 25515592) != 0 {
		a1 = aq
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	AT = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = h + 116
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = eE + 12
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = AT
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = b0
	gz = *(*int64)(unsafe.Add(a, uint32(b0+16)))
	if gz&7 == 3 {
		b7 = aq
		goto u
	}
	cM = gz & 224
	if base.B2i32(24641535 < uint32(base.I32_wrap_i64(gz)))&base.B2i32(cM != 0) != 0 {
		b7 = aq
		goto u
	}
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if AU != 0 {
		aX = 0
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	k2 = *(*int32)(unsafe.Add(a, uint32(b1)+88))
	AV = *(*int32)(unsafe.Add(a, uint32(b0)))
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	k3 = *(*int32)(unsafe.Add(a, uint32(AW)+4))
	k4 = base.B2i32(k2 == k3)
	if cM != 0 {
		aX = k4
		goto P
	}
	AX = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if AX != 0 {
		goto aG
	}
	pR = -523986010112
aH:
	A3 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	*(*int32)(unsafe.Add(a, uint32(b1)+52)) = h + 96
	*(*int64)(unsafe.Add(a, uint32(h)+104)) = pR
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = b1 + 52
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = A3
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if k6 != 0 {
		goto aI
	}
	pS = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l0
	k7 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(k7)
	*(*uint8)(unsafe.Add(a, uint32(h)+76)) = uint8(k7)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = h + 104
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 25355312
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = h + 124
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = j
	A6 = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+92)) = uint16(A6)
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = k6
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 25428056
	*(*int64)(unsafe.Add(a, uint32(h)+68)) = pS
	A7 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = A7
	if k3 == k2 {
		goto aK
	}
	k8 = 3
aL:
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = k8
	m.StepsLeft = b - 1
	A8 = Fn4765(m, h+32)
	a = m.M
	b = m.StepsLeft
	A9 = *(*int32)(unsafe.Add(a, uint32(h)+96))
	Ba = *(*int32)(unsafe.Add(a, uint32(h)+100))
	*(*int32)(unsafe.Add(a, uint32(A9))) = Ba
	if A8 != 0 {
		b7 = 1
		goto u
	}
	aX = k4
P:
	Bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Bb + eF
	Bc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Bc + eF
	b2 = l0 + 16
	Bd = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	k9 = *(*int32)(unsafe.Add(a, uint32(Bd)))
	m.StepsLeft = b - 1
	la = Fn4836(m, l0, eF)
	a = m.M
	b = m.StepsLeft
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lb == Be {
		goto aM
	}
	lc = lb
aN:
	Bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Bi = 0
	*(*uint8)(unsafe.Add(a, uint32(lc+Bh))) = uint8(Bi)
	Bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ld = Bj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ld
	eG = ld
aO:
	Bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Bm == eG {
		goto aP
	}
	le = eG
aQ:
	Bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Bq = 0
	*(*uint8)(unsafe.Add(a, uint32(le+Bp))) = uint8(Bq)
	Br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Br + 1
aR:
	Bt = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Bt + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, la)
	a = m.M
	b = m.StepsLeft
	Bu = *(*int32)(unsafe.Add(a, uint32(k9+16)))
	m.StepsLeft = b - 1
	Fn4827(m, l0, la, k9, Bu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	I = Fn4836(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lf == Bv {
		goto aS
	}
	lg = lf
aT:
	By = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Bz = 0
	*(*uint8)(unsafe.Add(a, uint32(lg+By))) = uint8(Bz)
	BA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lh = BA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lh
	eH = lh
aU:
	BD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if BD == eH {
		goto aV
	}
	li = eH
aW:
	BG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	BH = 0
	*(*uint8)(unsafe.Add(a, uint32(li+BG))) = uint8(BH)
	BI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = BI + 1
aX:
	BK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = BK + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, I)
	a = m.M
	b = m.StepsLeft
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if BL == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn11171(m, l0, I, 13, 25)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11178(m, l0, I, 0, 97)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto aZ
	}
	b4 = 3
a0:
	if cM == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn11178(m, l0, I, 0, 93)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b4
	ls = h + 20
a2:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	BT = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = BT
	lu = 5
	if uint32(lu) <= uint32(lt) {
		goto a3
	}
	eL = lt
a4:
	BU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+273)) = uint8(BU)
	aZ = l0 + 16
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	BV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lv == BV {
		goto a5
	}
	lw = lv
a6:
	BY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	BZ = 247
	*(*uint8)(unsafe.Add(a, uint32(lw+BY))) = uint8(BZ)
	B0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lx = B0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lx
	eM = lx
a7:
	B3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B3 == eM {
		goto a8
	}
	ly = eM
a9:
	B6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ly+B6))) = uint8(B7)
	B8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B8 + 1
ba:
	Ca = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Ca + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Cb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lz == Cb {
		goto bb
	}
	lA = lz
bc:
	Ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Cf = int32(uint32(b5)>>17)&32640 | (int32(uint32(b5)>>10)&4194240 | (int32(uint32(b5)>>3)&536870880 | b5))
	*(*uint8)(unsafe.Add(a, uint32(lA+Ce))) = uint8(Cf)
	Cg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Cg + 1
	m.StepsLeft = b - 1
	Fn4709(m, aZ, eL)
	a = m.M
	b = m.StepsLeft
bd:
	eO = 8480402
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = eO
	b7 = 1
u:
	CM = *(*int32)(unsafe.Add(a, uint32(h)+116))
	CN = *(*int32)(unsafe.Add(a, uint32(h)+120))
	*(*int32)(unsafe.Add(a, uint32(CM))) = CN
	a1 = b7
m:
	m.G0 = h + 128
	if a1 != 0 {
		L = aW
		goto d
	}
	C = 0
	CO = m.G0
	c = CO - 144
	m.G0 = c
	CP = *(*int32)(unsafe.Add(a, uint32(j)))
	CQ = *(*int32)(unsafe.Add(a, uint32(CP+24)))
	if CQ != 2791 {
		a7 = C
		goto n
	}
	CR = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 2 < uint32(CR) {
		a7 = C
		goto n
	}
	CS = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pU = *(*int64)(unsafe.Add(a, uint32(CS)))
	if pU&-4294967296 != -498216206336 {
		a7 = C
		goto n
	}
	b8 = base.I32_wrap_i64(pU)
	CT = *(*int32)(unsafe.Add(a, uint32(b8)))
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	lM = *(*int32)(unsafe.Add(a, uint32(CU)))
	if base.B2i32(lM != 25515568)&base.B2i32(lM != 25515592) != 0 {
		a7 = C
		goto n
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	CV = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = eP + 12
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = CV
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b8
	gB = *(*int64)(unsafe.Add(a, uint32(b8+16)))
	if gB&7 == 3 {
		D = C
		goto a
	}
	bh = gB & 224
	if base.B2i32(24641535 < uint32(base.I32_wrap_i64(gB)))&base.B2i32(bh != 0) != 0 {
		D = C
		goto a
	}
	lN = c + 140
	CW = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(CW) < 2 {
		ca = 3
		goto R
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if lO == 0 {
		goto be
	}
	CY = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+12))
	gD = *(*int64)(unsafe.Add(a, uint32(C0)+8))
	if gD&-17179869184 == -532575944704 {
		goto S
	}
	if gD&-4294967296 != -498216206336 {
		D = C
		goto a
	}
	b9 = base.I32_wrap_i64(gD)
	C1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	eQ = *(*int32)(unsafe.Add(a, uint32(C2)))
	if eQ == 25454128 {
		eU = b9
		goto T
	}
	if eQ != 25454104 {
		goto bf
	}
	eU = b9
T:
	pV = *(*int64)(unsafe.Add(a, uint32(eU+16)))
	if base.B2i32(pV&21 != 0)|base.B2i32(12032 <= uint32(base.I32_wrap_i64(pV))) != 0 {
		D = C
		goto a
	}
	ca = 4
R:
	lR = l0 + 305
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if Da != 0 {
		Z = ca
		as = 0
		ce = lR
		goto v
	}
	cb = ca
	eV = lR
bg:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	lS = *(*int32)(unsafe.Add(a, uint32(cc)+88))
	Db = *(*int32)(unsafe.Add(a, uint32(b8)))
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)))
	lT = *(*int32)(unsafe.Add(a, uint32(Dc)+4))
	lU = base.B2i32(lS == lT)
	if base.B2i32(cb != 5)|base.B2i32(bh != 0) == 0 {
		goto bh
	}
	if cb != 5 {
		ar = cb
		a2 = lU
		cd = eV
		l4 = 0
		goto bi
	}
bj:
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	lZ = Dy
	l1 = lU
	eX = eV
bk:
	l2 = 0
	if lZ&255 == l2 {
		goto bl
	}
	DA = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+12))
	l3 = DC
bm:
	DD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	DE = *(*int32)(unsafe.Add(a, uint32(DD)+12))
	DF = *(*int32)(unsafe.Add(a, uint32(DE-4)))
	if 375 < uint32(DF) {
		D = l2
		goto a
	}
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	ar = 5
	a2 = l1
	cd = eX
	l4 = DG
bi:
	if l4|base.B2i32(bh != 0) != 0 {
		Z = ar
		as = a2
		ce = cd
		goto v
	}
	switch ar - 3 {
	case 0, 3:
		goto bn
	default:
		Z = ar
		as = a2
		ce = cd
	}
v:
	DU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = DU + eZ
	DV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = DV + eZ
	cf = l0 + 16
	DW = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	l7 = *(*int32)(unsafe.Add(a, uint32(DW)))
	m.StepsLeft = b - 1
	l8 = Fn4836(m, l0, eZ)
	a = m.M
	b = m.StepsLeft
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	DX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l9 == DX {
		goto bo
	}
	ma = l9
bp:
	D0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ma+D0))) = uint8(D1)
	D2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mb = D2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mb
	e0 = mb
bq:
	D5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D5 == e0 {
		goto br
	}
	mc = e0
bs:
	D8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D9 = 0
	*(*uint8)(unsafe.Add(a, uint32(mc+D8))) = uint8(D9)
	Ea = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ea + 1
bt:
	Ec = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Ec + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l8)
	a = m.M
	b = m.StepsLeft
	Ed = *(*int32)(unsafe.Add(a, uint32(l7+16)))
	m.StepsLeft = b - 1
	Fn4827(m, l0, l8, l7, Ed)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	J = Fn4836(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	md = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ee = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if md == Ee {
		goto bu
	}
	me = md
bv:
	Eh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ei = 0
	*(*uint8)(unsafe.Add(a, uint32(me+Eh))) = uint8(Ei)
	Ej = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mf = Ej + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mf
	e1 = mf
bw:
	Em = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Em == e1 {
		goto bx
	}
	mg = e1
by:
	Ep = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Eq = 0
	*(*uint8)(unsafe.Add(a, uint32(mg+Ep))) = uint8(Eq)
	Er = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Er + 1
bz:
	Et = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Et + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, J)
	a = m.M
	b = m.StepsLeft
	if Z != 3 {
		goto bA
	}
	mh = 5
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(mh) <= uint32(mi) {
		goto bB
	}
	mj = mi
bC:
	a3 = mj
bD:
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if Eu == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn11171(m, l0, J, 13, 25)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11178(m, l0, J, 0, 97)
	a = m.M
	b = m.StepsLeft
	e5 = as<<16 | Z
	if bh == 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	Fn11178(m, l0, J, 0, 93)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e5
	mq = c + 24
bG:
	EC = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = EC
	ED = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+273)) = uint8(ED)
	a5 = l0 + 16
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	EE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mr == EE {
		goto bH
	}
	ms = mr
bI:
	EH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	EI = 247
	*(*uint8)(unsafe.Add(a, uint32(ms+EH))) = uint8(EI)
	EJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mt = EJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mt
	e6 = mt
bJ:
	EM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if EM == e6 {
		goto bK
	}
	mu = e6
bL:
	EP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	EQ = 0
	*(*uint8)(unsafe.Add(a, uint32(mu+EP))) = uint8(EQ)
	ER = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ER + 1
bM:
	ET = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ET + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(c+12)))
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	EU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mv == EU {
		goto bN
	}
	mw = mv
bO:
	EX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	EY = int32(uint32(ch)>>17)&32640 | (int32(uint32(ch)>>10)&4194240 | (int32(uint32(ch)>>3)&536870880 | ch))
	*(*uint8)(unsafe.Add(a, uint32(mw+EX))) = uint8(EY)
	EZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = EZ + 1
	m.StepsLeft = b - 1
	Fn4709(m, a5, a3)
	a = m.M
	b = m.StepsLeft
bP:
	e8 = 8396910
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = e8
	D = 1
a:
	Fv = *(*int32)(unsafe.Add(a, uint32(c)+132))
	Fw = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(Fv))) = Fw
	a7 = D
n:
	m.G0 = c + 144
	if a7 != 0 {
		L = aW
		goto d
	}
	e9 = 0
	Fx = m.G0
	e = Fx - 208
	m.G0 = e
	Fy = *(*int32)(unsafe.Add(a, uint32(j)))
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy+24)))
	if Fz != 2790 {
		cr = e9
		goto w
	}
	FA = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pY = *(*int64)(unsafe.Add(a, uint32(FA)))
	if pY&-4294967296 != -498216206336 {
		cr = e9
		goto w
	}
	a8 = base.I32_wrap_i64(pY)
	FB = *(*int32)(unsafe.Add(a, uint32(a8)))
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	if FD != 25455664 {
		cr = e9
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	FE = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = e + 196
	mF = 12
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = fa + mF
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = FE
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = a8
	fb = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	at = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = e + 184
	au = fc + mF
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = at
	a9 = 0
	FF = *(*int32)(unsafe.Add(a, uint32(fb)))
	mG = *(*int32)(unsafe.Add(a, uint32(FF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	if base.B2i32(mH != 25515568)&base.B2i32(mH != 25515592) != 0 {
		ax = a9
		ay = at
		az = au
		goto i
	}
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(fb+16))))
	if FG&224 != 0 {
		ax = a9
		ay = at
		az = au
		goto i
	}
	mI = *(*int32)(unsafe.Add(a, uint32(a8+24)))
	ba = mI >> 1
	if 10 < uint32(ba) {
		ax = a9
		ay = at
		az = au
		goto i
	}
	FH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 375 < uint32(FH+ba) {
		ax = a9
		ay = at
		az = au
		goto i
	}
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if FI != 0 {
		ax = a9
		ay = at
		az = au
		goto i
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	FK = *(*int32)(unsafe.Add(a, uint32(cj)+88))
	NU = *(*int64)(unsafe.Add(a, uint32(a8+32)))
	FL = *(*int32)(unsafe.Add(a, uint32(cj)+52))
	*(*int32)(unsafe.Add(a, uint32(cj)+52)) = e + 168
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = cj + 52
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = NU
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = FL
	FM = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if FM == 0 {
		goto bQ
	}
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if FN != 0 {
		goto o
	}
	FO = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	FP = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	av = FO - 1
	ck = FP + 8
bR:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	FQ = *(*int32)(unsafe.Add(a, uint32(cl)+56))
	*(*int32)(unsafe.Add(a, uint32(cl)+56)) = e - -64 | 4
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 8637788
	mK = e + 104
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = mK
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cl | 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cl + 56
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = FQ
	if uint32(mI) < 2 {
		goto bS
	}
	bb = av + ba
	if 9 <= uint32(bb) {
		goto bT
	}
bU:
	mV = 1
	if uint32(ba) <= uint32(mV) {
		goto bV
	}
	mW = ba
bW:
	mX = 0
	fk = mX
	mY = mW
	fl = mX
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+204))
	m0 = mZ + 16
	FX = *(*int32)(unsafe.Add(a, uint32(e)+84))
	FY = *(*int32)(unsafe.Add(a, uint32(e)+88))
	FZ = *(*int32)(unsafe.Add(a, uint32(mZ+24)))
	if FZ&-8 != 0 {
		goto bY
	}
	m1 = m0 + fl<<3 + 24
bZ:
	NX = *(*int64)(unsafe.Add(a, uint32(m1)))
	*(*int64)(unsafe.Add(a, uint32(FX+FY<<3))) = NX
	F2 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fm = 1
	fn = F2 + fm
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = fn
	m2 = mY - fm
	if m2 != 0 {
		fk = fk + 8
		mY = m2
		fl = fl + fm
		goto bX
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if av != 0 {
		goto b0
	}
	m7 = m3
	m8 = fn
b1:
	m9 = av + m8
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = m9
	na = m7
	nb = m9
b2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	nc = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(nc)
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(nc)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e + 176
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 25355312
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 192
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = e + 204
	F5 = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+60)) = uint16(F5)
	F6 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F6
	F7 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = F7
	if FJ == FK {
		goto b3
	}
	nd = 3
b4:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = nd
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = base.I64_extend_i32_u(nb) | base.I64_extend_i32_u(na)<<32
	m.StepsLeft = b - 1
	F8 = Fn4765(m, e)
	a = m.M
	b = m.StepsLeft
	ng = F8
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 8637672
	Gc = *(*int32)(unsafe.Add(a, uint32(e)+68))
	Gd = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(Gc))) = Gd
	nh = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if mK != nh {
		goto b6
	}
b7:
	Ge = *(*int32)(unsafe.Add(a, uint32(e)+168))
	Gf = *(*int32)(unsafe.Add(a, uint32(e)+172))
	*(*int32)(unsafe.Add(a, uint32(Ge))) = Gf
	Gg = *(*int32)(unsafe.Add(a, uint32(e)+184))
	Gh = *(*int32)(unsafe.Add(a, uint32(e)+188))
	ax = ng
	ay = Gh
	az = Gg
i:
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	Gi = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Gj = *(*int32)(unsafe.Add(a, uint32(e)+200))
	*(*int32)(unsafe.Add(a, uint32(Gi))) = Gj
	cr = ax
w:
	m.G0 = e + 208
	if cr != 0 {
		L = aW
		goto d
	}
	cs = 0
	Gk = m.G0
	f = Gk - 208
	m.G0 = f
	Gl = *(*int32)(unsafe.Add(a, uint32(j)))
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl+24)))
	if Gm != 2791 {
		be = cs
		goto p
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 2 < uint32(Gn) {
		be = cs
		goto p
	}
	Go = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	pZ = *(*int64)(unsafe.Add(a, uint32(Go)))
	if pZ&-4294967296 != -498216206336 {
		be = cs
		goto p
	}
	bc = base.I32_wrap_i64(pZ)
	Gp = *(*int32)(unsafe.Add(a, uint32(bc)))
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	if Gr != 25455664 {
		be = cs
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Gs = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = f + 196
	ni = 12
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = fu + ni
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = Gs
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = bc
	fv = *(*int32)(unsafe.Add(a, uint32(bc+16)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	aA = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = f + 184
	aB = fw + ni
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aA
	bd = 0
	Gt = *(*int32)(unsafe.Add(a, uint32(fv)))
	nj = *(*int32)(unsafe.Add(a, uint32(Gt)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	if base.B2i32(nk != 25515568)&base.B2i32(nk != 25515592) != 0 {
		aD = bd
		aE = aA
		aF = aB
		goto j
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(fv+16))))
	if Gu&224 != 0 {
		aD = bd
		aE = aA
		aF = aB
		goto j
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bc+24)))
	aa = nl >> 1
	if 10 < uint32(aa) {
		aD = bd
		aE = aA
		aF = aB
		goto j
	}
	Gv = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(Gv) < 2 {
		goto b8
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if Gw == 0 {
		goto b9
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)))
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+12))
	nm = GA
ca:
	NZ = *(*int64)(unsafe.Add(a, uint32(nm)+8))
	if NZ&-17179869184 != -532575944704 {
		aD = bd
		aE = aA
		aF = aB
		goto j
	}
	nn = 6
cb:
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if GB != 0 {
		aD = bd
		aE = aA
		aF = aB
		goto j
	}
	GC = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	GD = *(*int32)(unsafe.Add(a, uint32(ct)+88))
	N0 = *(*int64)(unsafe.Add(a, uint32(bc+32)))
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = ct + 52
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = N0
	GE = *(*int32)(unsafe.Add(a, uint32(ct)+52))
	*(*int32)(unsafe.Add(a, uint32(ct)+52)) = f + 168
	*(*int32)(unsafe.Add(a, uint32(f)+172)) = GE
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	GF = *(*int32)(unsafe.Add(a, uint32(cu)+56))
	*(*int32)(unsafe.Add(a, uint32(cu)+56)) = f - -64 | 4
	no = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = no
	fx = f + 104
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = fx
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = cu | 1
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = cu + 56
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = GF
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 8
	if 2 <= uint32(nl) {
		goto cc
	}
	nI = fx
	nJ = no
cd:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = f + 176
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 25355312
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 192
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = f + 204
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = nI
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = nJ
	GT = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+60)) = uint16(GT)
	GU = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = GU
	GV = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = GV
	if GC == GD {
		goto ce
	}
	nK = fI
cf:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = nK | nn
	m.StepsLeft = b - 1
	GW = Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	nN = GW
cg:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 8637672
	G1 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	G2 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(G1))) = G2
	nO = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if fx != nO {
		goto ch
	}
ci:
	G3 = *(*int32)(unsafe.Add(a, uint32(f)+168))
	G4 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	*(*int32)(unsafe.Add(a, uint32(G3))) = G4
	G5 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	G6 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	aD = nN
	aE = G6
	aF = G5
j:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	G7 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	G8 = *(*int32)(unsafe.Add(a, uint32(f)+200))
	*(*int32)(unsafe.Add(a, uint32(G7))) = G8
	be = aD
p:
	m.G0 = f + 208
	if be != 0 {
		L = aW
		goto d
	}
O:
	nP = 0
	G9 = m.G0
	p = G9 - 80
	m.G0 = p
	Ha = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(Ha))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if fN == nP {
		goto cj
	}
	fO = nP
ck:
	fP = *(*int32)(unsafe.Add(a, uint32(nQ<<3)+uint32(_consts[4])))
	nS = nQ + 120
	if uint32(nS&255) < 251 {
		goto V
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(j)))
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(Hh+17))))
	if Hi&1 != 0 {
		goto V
	}
	cJ = 0
x:
	m.G0 = p + 80
	L = cJ
d:
	Ns = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Nt = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(Ns))) = Nt
	gw = L
N:
	m.G0 = N + 16
	m.StepsLeft = b
	return gw
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bi = 1
	qa = m.G0
	r = qa - 48
	m.G0 = r
	qb = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(qb+16)))
	qc = *(*int32)(unsafe.Add(a, uint32(bj)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	gI = *(*int32)(unsafe.Add(a, uint32(qd)))
	if base.B2i32(gI != 25515568)&base.B2i32(gI != 25515592) != 0 {
		df = s
		goto W
	}
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(qe))))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ<<3)+uint32(_consts[4])))
	if gK&4194304 != 0 {
		df = s
		goto W
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	ae = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = r + 36
	af = cP + 12
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = bj
	cK = *(*int64)(unsafe.Add(a, uint32(bj+16)))
	if base.B2i32(cK&224 == 0)|base.B2i32(24641535 < uint32(base.I32_wrap_i64(cK))) != 0 {
		ah = s
		ai = ae
		aj = af
		goto k
	}
	cQ = gJ + 120
	if 251 <= uint32(cQ&255) {
		goto cl
	}
	if cK&7 == 3 {
		ah = s
		ai = ae
		aj = af
		goto k
	}
cm:
	qf = *(*int32)(unsafe.Add(a, uint32(j)))
	qg = *(*int32)(unsafe.Add(a, uint32(qf+24)))
	ac = qg >> 1
	if 10 < uint32(ac) {
		ah = s
		ai = ae
		aj = af
		goto k
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 375 < uint32(qh+ac) {
		ah = s
		ai = ae
		aj = af
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bl = 0
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if qi == bl {
		goto cn
	}
	gM = bl
co:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bk + 20
	qn = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = r + 24
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = qn
	if uint32(cQ&255) < 251 {
		bo = bl
		bp = s
		goto q
	}
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	Nu = *(*int64)(unsafe.Add(a, uint32(qo)))
	Nv = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	if Nu != Nv|-498216206336 {
		bs = s
		goto y
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if qp != 0 {
		bo = bl
		bp = s
		goto q
	}
	gN = r + 44
	m.StepsLeft = b - 1
	gO = Fn4877(m, l0, gN, gN, r+32)
	a = m.M
	b = m.StepsLeft
	switch gO - 1 {
	case 0:
		bo = 16777216
		bp = s
		goto q
	case 1:
		goto cp
	default:
		bs = gO
	}
y:
	s1 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	s2 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	s4 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	ah = bs
	ai = s4
	aj = s3
k:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	df = ah
W:
	m.G0 = r + 48
	if df != 0 {
		L = bi
		goto d
	}
	s5 = m.G0
	g = s5 - 208
	m.G0 = g
	s6 = *(*int32)(unsafe.Add(a, uint32(j)))
	dg = *(*int32)(unsafe.Add(a, uint32(s6+16)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	P = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = g + 196
	Q = dh + 12
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+200)) = P
	s7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	hC = *(*int32)(unsafe.Add(a, uint32(s7)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	if base.B2i32(hD != 25515568)&base.B2i32(hD != 25515592) != 0 {
		R = Q
		S = P
		T = s
		goto f
	}
	pL = *(*int64)(unsafe.Add(a, uint32(dg+16)))
	if pL&224 != 0 {
		R = Q
		S = P
		T = s
		goto f
	}
	hE = *(*int32)(unsafe.Add(a, uint32(j)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE+24)))
	aJ = hF >> 1
	if 10 < uint32(aJ) {
		R = Q
		S = P
		T = s
		goto f
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 375 < uint32(s8+aJ) {
		R = Q
		S = P
		T = s
		goto f
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if s9 != 0 {
		R = Q
		S = P
		T = s
		goto f
	}
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	hH = *(*int32)(unsafe.Add(a, uint32(hG<<3)+uint32(_consts[4])))
	tb = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	tc = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	if base.B2i32(pL&256 == 0)&base.B2i32(250 < uint32((hG+120)&255)) != 0 {
		R = Q
		S = P
		T = s
		goto f
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if td == 0 {
		goto cq
	}
	tf = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	th = *(*int32)(unsafe.Add(a, uint32(tg)+12))
	ti = *(*int32)(unsafe.Add(a, uint32(th-4)))
	hI = ti
cr:
	if 375 < uint32(hI) {
		R = Q
		S = P
		T = s
		goto f
	}
	hJ = base.B2i32(uint32(hF) < 2)
	hK = hH & 4194304
	if hK != 0 {
		goto cs
	}
	hL = 1
ct:
	if hL == 0 {
		R = Q
		S = P
		T = s
		goto f
	}
	Nw = *(*int64)(unsafe.Add(a, uint32(hE+32)))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = bt + 52
	*(*int64)(unsafe.Add(a, uint32(g)+184)) = Nw
	tj = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	*(*int32)(unsafe.Add(a, uint32(bt)+52)) = g + 176
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = tj
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	tk = *(*int32)(unsafe.Add(a, uint32(bu)+56))
	*(*int32)(unsafe.Add(a, uint32(bu)+56)) = g + 72 | 4
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = hM
	hN = g + 112
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = hN
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = bu | 1
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = bu + 56
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = tk
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 8
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if hJ == hM {
		goto cu
	}
	if hO == 0 {
		goto cv
	}
	NB = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+328)))
	ih = 0
	gx = NB
	ii = 1
cw:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
	*(*uint8)(unsafe.Add(a, uint32(g)+52)) = uint8(ii)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 184
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = g + 204
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	tF = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = tF
	tG = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = tG
	tH = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(tH)
	if hK != 0 {
		goto cx
	}
	ij = 1
cy:
	if tb == tc {
		goto cz
	}
	ik = 0
cA:
	if ih != 0 {
		goto cB
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+44)) = uint32(gx)
cC:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = int32(uint32(hH)>>13)&256 | ij | ik
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 25428056
	tI = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+68)) = uint16(tI)
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = tJ
	m.StepsLeft = b - 1
	tK = Fn4765(m, g+8)
	a = m.M
	b = m.StepsLeft
	in = tK
cD:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 8637672
	tO = *(*int32)(unsafe.Add(a, uint32(g)+76))
	tP = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tP
	io = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if hN != io {
		goto cE
	}
cF:
	tQ = *(*int32)(unsafe.Add(a, uint32(g)+176))
	tR = *(*int32)(unsafe.Add(a, uint32(g)+180))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tR
	tS = *(*int32)(unsafe.Add(a, uint32(g)+196))
	tT = *(*int32)(unsafe.Add(a, uint32(g)+200))
	R = tS
	S = tT
	T = in
f:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	m.G0 = g + 208
	if T != 0 {
		L = bi
		goto d
	}
	E = 0
	tU = m.G0
	d = tU - 224
	m.G0 = d
	tV = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(tV))))
	ip = tW - 117
	if base.B2i32(4 < uint32(ip))|base.B2i32(int32(1)<<(uint(ip)%32)&19 == E) != 0 {
		F = E
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+16)))
	tX = *(*int32)(unsafe.Add(a, uint32(dB)))
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	iq = *(*int32)(unsafe.Add(a, uint32(tY)))
	if base.B2i32(iq != 25515568)&base.B2i32(iq != 25515592) != 0 {
		F = E
		goto b
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(dB+16))))
	if tZ&224 != 0 {
		F = E
		goto b
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(dB+24)))
	if t0 != 2790 {
		F = E
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(dA+24)))
	al = ir >> 1
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = al
	if 10 < uint32(al) {
		F = E
		goto b
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 375 < uint32(t1+al) {
		F = E
		goto b
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if t2 != 0 {
		F = E
		goto b
	}
	pN = *(*int64)(unsafe.Add(a, uint32(dA+32)))
	if pN&-4294967296 != -498216206336 {
		F = E
		goto b
	}
	dC = base.I32_wrap_i64(pN)
	t3 = *(*int32)(unsafe.Add(a, uint32(dC)))
	is = *(*int32)(unsafe.Add(a, uint32(t3)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	if base.B2i32(it != 25515568)&base.B2i32(it != 25515592) != 0 {
		F = E
		goto b
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(dC+16))))
	if t4&224 != 0 {
		F = E
		goto b
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(is)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	t6 = *(*int32)(unsafe.Add(a, uint32(bA)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = bA + 12
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = dC
	t7 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = d + 208
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = t7
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = -523986010112
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	t8 = *(*int32)(unsafe.Add(a, uint32(dD)+52))
	*(*int32)(unsafe.Add(a, uint32(dD)+52)) = d + 192
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = dD + 52
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = t8
	if 2 <= uint32(ir) {
		goto cG
	}
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uc == 0 {
		goto cH
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if ud == 0 {
		goto cI
	}
	uf = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+12))
	bB = uh
z:
	ND = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = ND
cH:
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if ui == 0 {
		goto cJ
	}
	goto o
cl:
	if base.B2i32(cK&256 == 0) == 0 {
		goto cm
	}
	ah = s
	ai = ae
	aj = af
	goto k
cn:
	qj = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	qk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+4))
	if qj == qm {
		goto cK
	}
	gL = 0
cL:
	gM = gL
	goto co
cK:
	gL = 65536
	goto cL
q:
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = qO + c2
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = qP + c2
	aI = l0 + 16
	gZ = gK & 2097152
	qQ = int32(uint32(gZ)>>21) + c2
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g0 == qR {
		goto cM
	}
	g1 = g0
cN:
	qU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qV = 108
	*(*uint8)(unsafe.Add(a, uint32(g1+qU))) = uint8(qV)
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g2 = qW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g2
	c3 = g2
cO:
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qZ == c3 {
		goto cP
	}
	g3 = c3
cQ:
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g3+q2))) = uint8(q3)
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q4 + 1
cR:
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = q6 + g4
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = X + g4
	m.StepsLeft = b - 1
	Fn4706(m, l0, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g5 == q7 {
		goto cS
	}
	g6 = g5
cT:
	ra = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(g6+ra))) = uint8(qQ)
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rb + 1
cU:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g7 == rd {
		goto cV
	}
	g8 = g7
cW:
	rg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rh = 0
	*(*uint8)(unsafe.Add(a, uint32(g8+rg))) = uint8(rh)
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g9 = ri + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g9
	c4 = g9
cX:
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if rl == c4 {
		goto cY
	}
	ha = c4
cZ:
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rp = 0
	*(*uint8)(unsafe.Add(a, uint32(ha+ro))) = uint8(rp)
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rq + 1
c0:
	c5 = 1
	bq = int32(uint32(gZ)>>13) | gM | bo | c5
	rs = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = rs + c5
	m.StepsLeft = b - 1
	Fn4706(m, l0, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11171(m, l0, X, 14, 25)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rt = Fn11177(m, l0, X, 1, 26)
	a = m.M
	b = m.StepsLeft
	c6 = l0 + 16
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hb == ru {
		goto c1
	}
	hc = hb
c2:
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ry = 62
	*(*uint8)(unsafe.Add(a, uint32(hc+rx))) = uint8(ry)
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hd = rz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hd
	c7 = hd
c3:
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if rC == c7 {
		goto c4
	}
	he = c7
c5:
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rG = 0
	*(*uint8)(unsafe.Add(a, uint32(he+rF))) = uint8(rG)
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rH + 1
c6:
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = rJ + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, rt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, c6, ac)
	a = m.M
	b = m.StepsLeft
	if 251 <= uint32(cQ&255) {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	hm = Fn11177(m, l0, X, 1, 27)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bq
	r8 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	r9 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	hn = 1
	m.StepsLeft = b - 1
	Fn4878(m, l0, hm, r8, r+12, r9, bp, hn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bq
	*(*uint8)(unsafe.Add(a, uint32(l0)+273)) = uint8(hn)
	k = l0 + 16
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ho == sa {
		goto c9
	}
	hp = ho
da:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	se = 248
	*(*uint8)(unsafe.Add(a, uint32(hp+sd))) = uint8(se)
	sf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hq = sf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hq
	db = hq
db:
	si = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if si == db {
		goto dc
	}
	hr = db
dd:
	sl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sm = 0
	*(*uint8)(unsafe.Add(a, uint32(hr+sl))) = uint8(sm)
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = sn + 1
de:
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = sp + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, hm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(r+8)))
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hs == sq {
		goto df
	}
	ht = hs
dg:
	st = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	su = int32(uint32(br)>>17)&32640 | (int32(uint32(br)>>10)&4194240 | (int32(uint32(br)>>3)&536870880 | br))
	*(*uint8)(unsafe.Add(a, uint32(ht+st))) = uint8(su)
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = sv + 1
dh:
	hu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hu == sx {
		goto di
	}
	hv = hu
dj:
	sA = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*uint8)(unsafe.Add(a, uint32(hv+sA))) = uint8(ac)
	sB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hw = sB + 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = hw
	dc = hw
dk:
	sE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if sE == dc {
		goto dl
	}
	hx = dc
dm:
	sH = *(*int32)(unsafe.Add(a, uint32(k)))
	sI = int32(uint32(ac) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(hx+sH))) = uint8(sI)
	sJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hy = sJ + 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = hy
	dd = hy
dn:
	sM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if sM == dd {
		goto do
	}
	hz = dd
dp:
	sP = *(*int32)(unsafe.Add(a, uint32(k)))
	sQ = int32(uint32(ac) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(hz+sP))) = uint8(sQ)
	sR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hA = sR + 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = hA
	de = hA
dq:
	sU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if sU == de {
		goto dr
	}
	hB = de
ds:
	sX = *(*int32)(unsafe.Add(a, uint32(k)))
	sY = int32(uint32(ac) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(hB+sX))) = uint8(sY)
	sZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = sZ + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8471439
	bs = c5
	goto y
cp:
	cR = 0
	qq = m.G0
	gP = qq - 16
	m.G0 = gP
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	if gQ == cR {
		goto du
	}
	qz = *(*int32)(unsafe.Add(a, uint32(cT)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	ag = qA
A:
	gT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if gT&3 != 0 {
		goto dv
	}
	qB = *(*int32)(unsafe.Add(a, uint32(gT)+24))
	gU = base.B2i32(qB != 0)
dw:
	if gU|gQ == 0 {
		goto dx
	}
	cX = *(*int32)(unsafe.Add(a, uint32(cS)+60))
	gV = cX & 3
	if 2 <= uint32(gV) {
		goto dy
	}
	cZ = cX & -4
	qG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ)))))
	if qG&1 != 0 {
		goto dz
	}
	bn = cZ
dA:
	qI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)))))
	if qI&1 != 0 {
		goto dB
	}
	gW = bn
dC:
	qK = *(*int32)(unsafe.Add(a, uint32(gW+32)))
	c0 = qK
X:
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	gX = *(*int32)(unsafe.Add(a, uint32(c0)+52))
	if gX != 0 {
		goto dD
	}
	gY = 0
dE:
	m.StepsLeft = b - 1
	qN = Fn4983(m, cT, ag, qL-gY)
	a = m.M
	b = m.StepsLeft
	c1 = qN
dF:
	m.G0 = gP + 16
	if c1 == 0 {
		bs = cR
		goto y
	}
	bo = cR
	bp = c1
	goto q
du:
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+60))
	gR = cU & 3
	if 2 <= uint32(gR) {
		goto dG
	}
	cW = cU & -4
	qu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)))))
	if qu&1 != 0 {
		goto dH
	}
	bm = cW
dI:
	qw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)))))
	if qw&1 != 0 {
		goto dJ
	}
	gS = bm
dK:
	qy = *(*int32)(unsafe.Add(a, uint32(gS+32)))
	ag = qy
	goto A
dL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	if gR == 3 {
		goto dL
	}
	cV = cU & -4
	qr = 0
	qs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)))))
	if qs&1 == qr {
		ag = cV
		goto A
	}
	qt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)))))
	ag = qt & -8
	goto A
dH:
	qv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)))))
	bm = qv & -8
	goto dI
dJ:
	qx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)))))
	gS = qx & -8
	goto dK
dM:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	gU = 0
	goto dw
dx:
	qC = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)+32))
	c1 = qC + 1400
	goto dF
dy:
	if gV == 3 {
		goto dM
	}
	cY = cX & -4
	qD = 0
	qE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cY)))))
	if qE&1 == qD {
		c0 = cY
		goto X
	}
	qF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cY)))))
	c0 = qF & -8
	goto X
dz:
	qH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ)))))
	bn = qH & -8
	goto dA
dB:
	qJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)))))
	gW = qJ & -8
	goto dC
dD:
	qM = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	gY = qM + 33
	goto dE
dN:
	qX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(qX)
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c3 = qY
	goto cO
cM:
	m.StepsLeft = b - 1
	qS = Fn1773(m, aI, 1)
	a = m.M
	b = m.StepsLeft
	if qS == 0 {
		goto dN
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g1 = qT
	goto cN
dO:
	q5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q5)
	goto cR
cP:
	m.StepsLeft = b - 1
	q0 = Fn1773(m, aI, 1)
	a = m.M
	b = m.StepsLeft
	if q0 == 0 {
		goto dO
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g3 = q1
	goto cQ
dP:
	rc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rc)
	goto cU
cS:
	m.StepsLeft = b - 1
	q8 = Fn1773(m, aI, 1)
	a = m.M
	b = m.StepsLeft
	if q8 == 0 {
		goto dP
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g6 = q9
	goto cT
dQ:
	rj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rj)
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c4 = rk
	goto cX
cV:
	m.StepsLeft = b - 1
	re = Fn11088(m, aI, 1, 64)
	a = m.M
	b = m.StepsLeft
	if re == 0 {
		goto dQ
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g8 = rf
	goto cW
dR:
	rr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rr)
	goto c0
cY:
	m.StepsLeft = b - 1
	rm = Fn11088(m, aI, 1, 64)
	a = m.M
	b = m.StepsLeft
	if rm == 0 {
		goto dR
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ha = rn
	goto cZ
dS:
	rA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rA)
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c7 = rB
	goto c3
c1:
	m.StepsLeft = b - 1
	rv = Fn1773(m, c6, 1)
	a = m.M
	b = m.StepsLeft
	if rv == 0 {
		goto dS
	}
	rw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hc = rw
	goto c2
dT:
	rI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rI)
	goto c6
c4:
	m.StepsLeft = b - 1
	rD = Fn1773(m, c6, 1)
	a = m.M
	b = m.StepsLeft
	if rD == 0 {
		goto dT
	}
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	he = rE
	goto c5
c7:
	rK = 0
	c8 = l0 + 16
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hf == rL {
		goto dU
	}
	hg = hf
dV:
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rP = 107
	*(*uint8)(unsafe.Add(a, uint32(hg+rO))) = uint8(rP)
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hh = rQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hh
	c9 = hh
dW:
	rT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if rT == c9 {
		goto dX
	}
	hi = c9
dY:
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rX = 0
	*(*uint8)(unsafe.Add(a, uint32(hi+rW))) = uint8(rX)
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rY + 1
dZ:
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = r0 + hj
	da = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = da + hj
	m.StepsLeft = b - 1
	Fn4706(m, l0, da)
	a = m.M
	b = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hk == r1 {
		goto d0
	}
	hl = hk
d1:
	r4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(hl+r4))) = uint8(rK)
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r5 + 1
d2:
	m.StepsLeft = b - 1
	r7 = Fn11174(m, l0, da, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11180(m, l0, r7, X, 0, 57)
	a = m.M
	b = m.StepsLeft
	goto c8
d3:
	rR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rR)
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c9 = rS
	goto dW
dU:
	m.StepsLeft = b - 1
	rM = Fn1773(m, c8, 1)
	a = m.M
	b = m.StepsLeft
	if rM == 0 {
		goto d3
	}
	rN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hg = rN
	goto dV
d4:
	rZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rZ)
	goto dZ
dX:
	m.StepsLeft = b - 1
	rU = Fn1773(m, c8, 1)
	a = m.M
	b = m.StepsLeft
	if rU == 0 {
		goto d4
	}
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hi = rV
	goto dY
d5:
	r6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(r6)
	goto d2
d0:
	m.StepsLeft = b - 1
	r2 = Fn1773(m, c8, 1)
	a = m.M
	b = m.StepsLeft
	if r2 == 0 {
		goto d5
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hl = r3
	goto d1
d6:
	sg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sg)
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	db = sh
	goto db
c9:
	m.StepsLeft = b - 1
	sb = Fn11088(m, k, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sb == 0 {
		goto d6
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hp = sc
	goto da
d7:
	so = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(so)
	goto de
dc:
	m.StepsLeft = b - 1
	sj = Fn11088(m, k, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sj == 0 {
		goto d7
	}
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hr = sk
	goto dd
d8:
	sw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sw)
	goto dh
df:
	m.StepsLeft = b - 1
	sr = Fn11088(m, k, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sr == 0 {
		goto d8
	}
	ss = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ht = ss
	goto dg
d9:
	sC = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(sC)
	sD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dc = sD
	goto dk
di:
	m.StepsLeft = b - 1
	sy = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if sy == 0 {
		goto d9
	}
	sz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hv = sz
	goto dj
ea:
	sK = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(sK)
	sL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dd = sL
	goto dn
dl:
	m.StepsLeft = b - 1
	sF = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if sF == 0 {
		goto ea
	}
	sG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hx = sG
	goto dm
eb:
	sS = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(sS)
	sT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	de = sT
	goto dq
do:
	m.StepsLeft = b - 1
	sN = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if sN == 0 {
		goto eb
	}
	sO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hz = sO
	goto dp
ec:
	s0 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(s0)
	goto dt
dr:
	m.StepsLeft = b - 1
	sV = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if sV == 0 {
		goto ec
	}
	sW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hB = sW
	goto ds
cq:
	te = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	hI = te
	goto cr
cs:
	hL = hJ
	goto ct
ed:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	tL = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if 2 <= tL {
		goto ee
	}
ef:
	in = 0
	goto cD
Y:
	ih = 1
	gx = pM
	ii = 0
	goto cw
eg:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if tC != 0 {
		goto o
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if dt != 0 {
		goto eh
	}
	id = h8
	ie = ds
ei:
	ig = ie + dt
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = ig
	pM = base.I64_extend_i32_u(ig) | base.I64_extend_i32_u(id)<<32
	goto Y
cu:
	if hO == 0 {
		goto ej
	}
	tm = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)+12))
	tp = *(*int32)(unsafe.Add(a, uint32(to-4)))
	hP = tp
ek:
	aK = hP + aJ
	if 9 <= uint32(aK) {
		goto el
	}
em:
	h0 = 1
	if uint32(aJ) <= uint32(h0) {
		goto en
	}
	h1 = aJ
eo:
	h2 = 0
	dp = h2
	dq = h2
	h3 = h1
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(j)))
	h5 = h4 + 16
	tw = *(*int32)(unsafe.Add(a, uint32(g)+92))
	tx = *(*int32)(unsafe.Add(a, uint32(g)+96))
	ty = *(*int32)(unsafe.Add(a, uint32(h4+24)))
	if ty&-8 != 0 {
		goto eq
	}
	h6 = h5 + dp<<3 + 24
er:
	Nz = *(*int64)(unsafe.Add(a, uint32(h6)))
	*(*int64)(unsafe.Add(a, uint32(tw+tx<<3))) = Nz
	tB = *(*int32)(unsafe.Add(a, uint32(g)+96))
	dr = 1
	ds = tB + dr
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = ds
	h7 = h3 - dr
	if h7 != 0 {
		dp = dp + dr
		dq = dq + 8
		h3 = h7
		goto ep
	}
	goto eg
ej:
	tl = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	hP = tl
	goto ek
el:
	x = g + 88
	hQ = g + 112
	if aK == 1 {
		goto es
	}
et:
	bv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hR = 1
	if aK == hR {
		goto eu
	}
	dj = aK + bv
	if base.B2i32(uint32(dj) < uint32(aK))|base.B2i32(134217727 < uint32(dj)) != 0 {
		dk = 0
		goto Z
	}
	hU = 1
	hV = 3
	dk = int32(uint32(hU<<(uint(0-base.I32_clz(dj<<(uint(hV)%32)-hU))%32)) >> (uint(hV) % 32))
Z:
	ak = dk
aa:
	if ak == 0 {
		goto ev
	}
	ts = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ts != hQ {
		goto ew
	}
	dm = ak
ex:
	m.StepsLeft = b - 1
	bw = Fn163(m, x, dm)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto ey
	}
ez:
	do = base.B2i32(bw != 0)
ab:
	if do == 0 {
		goto ed
	}
	goto em
ew:
	m.StepsLeft = b - 1
	by = Fn163(m, x, ak)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto eA
	}
eB:
	do = base.B2i32(by != 0)
	goto ab
es:
	tq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if tq == hQ {
		dm = 16
		goto ex
	}
	goto et
eu:
	if bv == 0 {
		dk = hR
		goto Z
	}
	if 134217727 < uint32(bv) {
		ak = 0
		goto aa
	}
	di = 1
	hS = bv << (uint(di) % 32)
	hT = hS << 3
	ak = base.B2i32(7 < uint32(di<<(uint(0-base.I32_clz(hT-di))%32)-hT)) | hS
	goto aa
ev:
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if dl&1 != 0 {
		goto eC
	}
	tr = 1
	*(*uint8)(unsafe.Add(a, uint32(dl)+74)) = uint8(tr)
eD:
	do = 0
	goto ab
eC:
	m.StepsLeft = b - 1
	Fn6732(m, dl&-2)
	a = m.M
	b = m.StepsLeft
	goto eD
ey:
	hW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bx = 0
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = bx + hW
	if !(uint32(hX) < uint32(hW+tt<<3)) {
		*(*int32)(unsafe.Add(a, uint32(x)+16)) = dm
		*(*int32)(unsafe.Add(a, uint32(x)+4)) = bw
		goto ez
	}
	Nx = *(*int64)(unsafe.Add(a, uint32(hX)))
	*(*int64)(unsafe.Add(a, uint32(bx+bw))) = Nx
	bx = bx + 8
	goto eE
eA:
	hY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bz = 0
	dn = hY
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = bz + hY
	tu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if !(uint32(hZ) < uint32(dn+tu<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, dn)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(x)+16)) = ak
		*(*int32)(unsafe.Add(a, uint32(x)+4)) = by
		goto eB
	}
	Ny = *(*int64)(unsafe.Add(a, uint32(hZ)))
	*(*int64)(unsafe.Add(a, uint32(bz+by))) = Ny
	tv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bz = bz + 8
	dn = tv
	goto eF
en:
	h1 = h0
	goto eo
eq:
	tz = *(*int32)(unsafe.Add(a, uint32(h5)+24))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+12))
	h6 = tA + dq
	goto er
cv:
	NA = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	pM = NA
	goto Y
eh:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ia = 3
	du = h8 + ds<<(uint(ia)%32)
	dv = h9
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NC = *(*int64)(unsafe.Add(a, uint32(dv)))
	*(*int64)(unsafe.Add(a, uint32(du))) = NC
	ib = 8
	ic = dv + ib
	if uint32(ic) < uint32(h9+dt<<(uint(ia)%32)) {
		du = du + ib
		dv = ic
		goto eG
	}
	tD = *(*int32)(unsafe.Add(a, uint32(g)+92))
	tE = *(*int32)(unsafe.Add(a, uint32(g)+96))
	id = tD
	ie = tE
	goto ei
cx:
	ij = 2
	goto cy
cz:
	ik = 65536
	goto cA
cB:
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = gx
	goto cC
ee:
	*(*int32)(unsafe.Add(a, uint32(t)+1100)) = 0
	dw = t + 1104
	tM = *(*int32)(unsafe.Add(a, uint32(t)+1104))
	if dw == tM {
		goto eH
	}
eI:
	*(*int64)(unsafe.Add(a, uint32(t)+1120)) = -523986010112
	dy = t + 1128
	tN = *(*int32)(unsafe.Add(a, uint32(t)+1128))
	if dy == tN {
		goto eJ
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(t)+1140)) = 0
	goto ef
eH:
	*(*int64)(unsafe.Add(a, uint32(t)+1120)) = -523986010112
	dx = *(*int32)(unsafe.Add(a, uint32(t)+112))
	*(*int32)(unsafe.Add(a, uint32(t)+1104)) = dx + 3936
	il = *(*int32)(unsafe.Add(a, uint32(dx)+3940))
	*(*int32)(unsafe.Add(a, uint32(t)+1108)) = il
	*(*int32)(unsafe.Add(a, uint32(il))) = dw
	*(*int32)(unsafe.Add(a, uint32(dx)+3940)) = dw
	goto eI
eJ:
	*(*int32)(unsafe.Add(a, uint32(t)+1140)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(t)+112))
	*(*int32)(unsafe.Add(a, uint32(t)+1128)) = dz + 3816
	im = *(*int32)(unsafe.Add(a, uint32(dz)+3820))
	*(*int32)(unsafe.Add(a, uint32(t)+1132)) = im
	*(*int32)(unsafe.Add(a, uint32(im))) = dy
	*(*int32)(unsafe.Add(a, uint32(dz)+3820)) = dy
	goto eK
cE:
	m.StepsLeft = b - 1
	Fn1062(m, io)
	a = m.M
	b = m.StepsLeft
	goto cF
b:
	m.G0 = d + 224
	if F != 0 {
		L = bi
		goto d
	}
	G = 0
	u6 = m.G0
	o = u6 - 96
	m.G0 = o
	u7 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(u7))))
	iZ = u8 - 117
	if base.B2i32(4 < uint32(iZ))|base.B2i32(int32(1)<<(uint(iZ)%32)&19 == G) != 0 {
		H = G
		goto e
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = i0 + 16
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	u9 = *(*int32)(unsafe.Add(a, uint32(dV)))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	i1 = *(*int32)(unsafe.Add(a, uint32(va)))
	if base.B2i32(i1 != 25515568)&base.B2i32(i1 != 25515592) != 0 {
		H = G
		goto e
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(dV+16))))
	if vb&224 != 0 {
		H = G
		goto e
	}
	vc = *(*int32)(unsafe.Add(a, uint32(dV+24)))
	if vc != 2791 {
		H = G
		goto e
	}
	pO = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	i2 = base.I32_wrap_i64(pO)
	i3 = i2 >> 1
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	i4 = i3 + vd
	if 2 < uint32(i4) {
		H = G
		goto e
	}
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if ve != 0 {
		H = G
		goto e
	}
	pP = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	if pP&-4294967296 != -498216206336 {
		H = G
		goto e
	}
	dW = base.I32_wrap_i64(pP)
	vf = *(*int32)(unsafe.Add(a, uint32(dW)))
	i5 = *(*int32)(unsafe.Add(a, uint32(vf)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	if base.B2i32(i6 != 25515568)&base.B2i32(i6 != 25515592) != 0 {
		H = G
		goto e
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(dW+16))))
	if vg&224 != 0 {
		H = G
		goto e
	}
	if uint32(i4) < 2 {
		goto eL
	}
	switch i3 - 1 {
	case 0:
		goto eM
	case 1:
		goto eN
	default:
	}
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if vo == 0 {
		goto eO
	}
	vq = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+12))
	i7 = vs
eP:
	aP = i7 + 8
r:
	NK = *(*int64)(unsafe.Add(a, uint32(aP)))
	if NK&-17179869184 != -532575944704 {
		H = G
		goto e
	}
	i8 = 6
eQ:
	vt = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	vu = *(*int32)(unsafe.Add(a, uint32(bK)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = bK + 12
	*(*int32)(unsafe.Add(a, uint32(o)+92)) = dW
	vv = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = o + 84
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = vv
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = -523986010112
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	vw = *(*int32)(unsafe.Add(a, uint32(dX)+52))
	*(*int32)(unsafe.Add(a, uint32(dX)+52)) = o - -64
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = dX + 52
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = vw
	if 2 <= uint32(i2) {
		goto eR
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if jc == 0 {
		goto eS
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if vB == 0 {
		goto eT
	}
	vD = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+12))
	jd = vF
eU:
	NM = *(*int64)(unsafe.Add(a, uint32(jd)))
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = NM
	dY = jc
ac:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(dZ)
	*(*uint8)(unsafe.Add(a, uint32(o)+44)) = uint8(dZ)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = o + 72
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 25355312
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = o + 92
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = j
	vG = 65535
	*(*uint16)(unsafe.Add(a, uint32(o)+60)) = uint16(vG)
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = dY
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 25428056
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = 0
	vH = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = vH
	if vt == vu {
		goto eV
	}
	je = dZ
eW:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = je | i8
	m.StepsLeft = b - 1
	vI = Fn4765(m, o)
	a = m.M
	b = m.StepsLeft
	vJ = *(*int32)(unsafe.Add(a, uint32(o)+64))
	vK = *(*int32)(unsafe.Add(a, uint32(o)+68))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vK
	vL = *(*int32)(unsafe.Add(a, uint32(o)+84))
	vM = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vM
	H = vI
e:
	m.G0 = o + 96
	if H != 0 {
		L = bi
		goto d
	}
	jf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	vN = *(*int32)(unsafe.Add(a, uint32(jf)))
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	jg = jf
	d0 = vP
	goto aB
cG:
	iu = *(*int32)(unsafe.Add(a, uint32(j)))
	iv = iu + 40
	t9 = *(*int32)(unsafe.Add(a, uint32(iu+24)))
	if t9&-8 == 0 {
		bB = iv
		goto z
	}
	ua = *(*int32)(unsafe.Add(a, uint32(iv)))
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+12))
	bB = ub
	goto z
cI:
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	bB = ue
	goto z
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 8637672
	u0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	u1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(u0))) = u1
	iY = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if iw != iY {
		goto eX
	}
eY:
	u2 = *(*int32)(unsafe.Add(a, uint32(d)+192))
	u3 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u3
	u4 = *(*int32)(unsafe.Add(a, uint32(d)+208))
	u5 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u5
	F = iX
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d + 184
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = d + 220
	aN = d + 36
	aO = d - -64
	uI = *(*int32)(unsafe.Add(a, uint32(aO)))
	iU = *(*int32)(unsafe.Add(a, uint32(uI)))
	if 2 <= uint32(iU) {
		goto eZ
	}
	if iU == 1 {
		goto e0
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	uL = *(*int32)(unsafe.Add(a, uint32(bI)+312))
	if uL != 0 {
		goto e1
	}
	*(*int64)(unsafe.Add(a, uint32(aN))) = 0
B:
	uU = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(uU)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	if t5 == t6 {
		goto e2
	}
	iW = 3
e3:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iW
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25428056
	uV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(uV)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 200
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25355312
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	uW = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+60)) = uint16(uW)
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = uY
	m.StepsLeft = b - 1
	uZ = Fn4765(m, d)
	a = m.M
	b = m.StepsLeft
	iX = uZ
	goto ad
af:
	iK = base.I32_wrap_i64(int64(uint64(gy) >> 32))
	dP = base.I32_wrap_i64(gy)
	aM = -96
	dQ = 0
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	iL = dR + 16
	uz = *(*int32)(unsafe.Add(a, uint32(d)+100))
	uA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	uB = *(*int32)(unsafe.Add(a, uint32(dR+24)))
	if uB&-8 == 0 {
		goto e5
	}
	uD = *(*int32)(unsafe.Add(a, uint32(iL)+24))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+12))
	iN = uE + aM + 104
e6:
	NG = *(*int64)(unsafe.Add(a, uint32(iN)))
	*(*int64)(unsafe.Add(a, uint32(uz+uA<<3))) = NG
	uF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	iO = 1
	dS = uF + iO
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = dS
	iP = dQ + iO
	if al-1 != iP {
		aM = aM + 8
		dQ = iP
		goto e4
	}
	if dP != 0 {
		goto e7
	}
	iT = dS
e8:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = iT + dP
	goto ae
cJ:
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = gy
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	uj = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	*(*int32)(unsafe.Add(a, uint32(bC)+56)) = d + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	iw = d + 120
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = iw
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bC | 1
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bC + 56
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = uj
	if uint32(al) < 2 {
		goto ae
	}
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if uk == 0 {
		goto e9
	}
	um = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	uo = *(*int32)(unsafe.Add(a, uint32(un)+12))
	up = *(*int32)(unsafe.Add(a, uint32(uo-4)))
	ix = up
fa:
	aL = ix + (al - 1)
	if uint32(aL) <= 8 {
		goto af
	}
	y = d + 96
	iy = d + 120
	if aL == 1 {
		goto fb
	}
fc:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	iz = 1
	if aL == iz {
		goto fd
	}
	dF = aL + bD
	if base.B2i32(uint32(dF) < uint32(aL))|base.B2i32(134217727 < uint32(dF)) != 0 {
		dG = 0
		goto ag
	}
	iC = 1
	iD = 3
	dG = int32(uint32(iC<<(uint(0-base.I32_clz(dF<<(uint(iD)%32)-iC))%32)) >> (uint(iD) % 32))
ag:
	am = dG
ah:
	if am == 0 {
		goto fe
	}
	us = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if us != iy {
		goto ff
	}
	dI = am
fg:
	m.StepsLeft = b - 1
	bE = Fn163(m, y, dI)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto fh
	}
fi:
	dK = base.B2i32(bE != 0)
ai:
	if dK != 0 {
		goto af
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	uw = *(*int32)(unsafe.Add(a, uint32(u)+1100))
	if 2 <= uw {
		goto fj
	}
fk:
	iX = 0
	goto ad
e9:
	ul = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	ix = ul
	goto fa
ff:
	m.StepsLeft = b - 1
	bG = Fn163(m, y, am)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto fl
	}
fm:
	dK = base.B2i32(bG != 0)
	goto ai
fb:
	uq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uq == iy {
		dI = 16
		goto fg
	}
	goto fc
fd:
	if bD == 0 {
		dG = iz
		goto ag
	}
	if 134217727 < uint32(bD) {
		am = 0
		goto ah
	}
	dE = 1
	iA = bD << (uint(dE) % 32)
	iB = iA << 3
	am = base.B2i32(7 < uint32(dE<<(uint(0-base.I32_clz(iB-dE))%32)-iB)) | iA
	goto ah
fe:
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if dH&1 != 0 {
		goto fn
	}
	ur = 1
	*(*uint8)(unsafe.Add(a, uint32(dH)+74)) = uint8(ur)
fo:
	dK = 0
	goto ai
fn:
	m.StepsLeft = b - 1
	Fn6732(m, dH&-2)
	a = m.M
	b = m.StepsLeft
	goto fo
fh:
	iE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ut = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bF = 0
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = bF + iE
	if !(uint32(iF) < uint32(iE+ut<<3)) {
		*(*int32)(unsafe.Add(a, uint32(y)+16)) = dI
		*(*int32)(unsafe.Add(a, uint32(y)+4)) = bE
		goto fi
	}
	NE = *(*int64)(unsafe.Add(a, uint32(iF)))
	*(*int64)(unsafe.Add(a, uint32(bF+bE))) = NE
	bF = bF + 8
	goto fp
fl:
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bH = 0
	dJ = iG
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = bH + iG
	uu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if !(uint32(iH) < uint32(dJ+uu<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, dJ)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(y)+16)) = am
		*(*int32)(unsafe.Add(a, uint32(y)+4)) = bG
		goto fm
	}
	NF = *(*int64)(unsafe.Add(a, uint32(iH)))
	*(*int64)(unsafe.Add(a, uint32(bH+bG))) = NF
	uv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bH = bH + 8
	dJ = uv
	goto fq
fj:
	*(*int32)(unsafe.Add(a, uint32(u)+1100)) = 0
	dL = u + 1104
	ux = *(*int32)(unsafe.Add(a, uint32(u)+1104))
	if dL == ux {
		goto fr
	}
fs:
	*(*int64)(unsafe.Add(a, uint32(u)+1120)) = -523986010112
	dN = u + 1128
	uy = *(*int32)(unsafe.Add(a, uint32(u)+1128))
	if dN == uy {
		goto ft
	}
fu:
	*(*int32)(unsafe.Add(a, uint32(u)+1140)) = 0
	goto fk
fr:
	*(*int64)(unsafe.Add(a, uint32(u)+1120)) = -523986010112
	dM = *(*int32)(unsafe.Add(a, uint32(u)+112))
	*(*int32)(unsafe.Add(a, uint32(u)+1104)) = dM + 3936
	iI = *(*int32)(unsafe.Add(a, uint32(dM)+3940))
	*(*int32)(unsafe.Add(a, uint32(u)+1108)) = iI
	*(*int32)(unsafe.Add(a, uint32(iI))) = dL
	*(*int32)(unsafe.Add(a, uint32(dM)+3940)) = dL
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(u)+1140)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(u)+112))
	*(*int32)(unsafe.Add(a, uint32(u)+1128)) = dO + 3816
	iJ = *(*int32)(unsafe.Add(a, uint32(dO)+3820))
	*(*int32)(unsafe.Add(a, uint32(u)+1132)) = iJ
	*(*int32)(unsafe.Add(a, uint32(iJ))) = dN
	*(*int32)(unsafe.Add(a, uint32(dO)+3820)) = dN
	goto fu
e5:
	uC = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	if uint32(dQ+4) < 16 {
		goto fv
	}
	iM = uC + aM
fw:
	iN = iM
	goto e6
fv:
	iM = aM + iL + 128
	goto fw
e7:
	iQ = 3
	uG = *(*int32)(unsafe.Add(a, uint32(d)+100))
	dT = uG + dS<<(uint(iQ)%32)
	dU = iK
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NH = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(dT))) = NH
	iR = 8
	iS = dU + iR
	if uint32(iS) < uint32(iK+dP<<(uint(iQ)%32)) {
		dT = dT + iR
		dU = iS
		goto fx
	}
	uH = *(*int32)(unsafe.Add(a, uint32(d)+104))
	iT = uH
	goto e8
eZ:
	uJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	NI = *(*int64)(unsafe.Add(a, uint32(uJ)+20))
	*(*int64)(unsafe.Add(a, uint32(aN))) = base.I64_rotl(NI, int64(32))
	goto B
e0:
	uK = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	NJ = *(*int64)(unsafe.Add(a, uint32(uK)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = NJ
	goto B
e1:
	uM = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+336)))
	if uN == 0 {
		goto fy
	}
	uP = *(*int32)(unsafe.Add(a, uint32(bI)+328))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+12))
	uS = *(*int32)(unsafe.Add(a, uint32(uR-4)))
	iV = uS
fz:
	*(*int32)(unsafe.Add(a, uint32(aN))) = iV - 1
	uT = *(*int32)(unsafe.Add(a, uint32(uM)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = uT + 8
	goto B
fy:
	uO = *(*int32)(unsafe.Add(a, uint32(bI)+328))
	iV = uO
	goto fz
e2:
	iW = 65539
	goto e3
eX:
	m.StepsLeft = b - 1
	Fn1062(m, iY)
	a = m.M
	b = m.StepsLeft
	goto eY
eL:
	i8 = 3
	goto eQ
eM:
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if vj == 0 {
		goto fA
	}
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+12))
	aP = vn
	goto r
eN:
	if pO&4294967288 == 0 {
		aP = i0 + 48
		goto r
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+12))
	aP = vi + 8
	goto r
fA:
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aP = vk
	goto r
eO:
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	i7 = vp
	goto eP
eR:
	i9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ja = i9 + 40
	vx = *(*int32)(unsafe.Add(a, uint32(i9+24)))
	if vx&-8 != 0 {
		goto fB
	}
	jb = ja
fC:
	NL = *(*int64)(unsafe.Add(a, uint32(jb)))
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = NL
	vA = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	dY = vA
	goto ac
fB:
	vy = *(*int32)(unsafe.Add(a, uint32(ja)))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+12))
	jb = vz
	goto fC
eS:
	dY = 0
	goto ac
eT:
	vC = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	jd = vC
	goto eU
eV:
	je = 65536
	goto eW
aC:
	an = 0
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if vQ != 0 {
		ad = an
		goto h
	}
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(vR))))
	ji = *(*int32)(unsafe.Add(a, uint32(jh<<3)+uint32(_consts[4])))
	jj = ji & 4194304
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	jk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	vS = *(*int32)(unsafe.Add(a, uint32(jk)))
	bL = *(*int32)(unsafe.Add(a, uint32(vS)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	jl = jh + 120
	if 251 <= uint32(jl&255) {
		goto fD
	}
	if base.B2i32(bM == 0)|jj != 0 {
		ad = an
		goto h
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	if jn != 0 {
		jp = jn
		goto aj
	}
	ad = an
h:
	L = ad
	goto d
aj:
	vZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = vZ + d1
	v0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v0 + d1
	i = l0 + 16
	jq = ji & 2097152
	v1 = int32(uint32(jq)>>21) + d1
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jr == v2 {
		goto fE
	}
	js = jr
fF:
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v6 = 108
	*(*uint8)(unsafe.Add(a, uint32(js+v5))) = uint8(v6)
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jt = v7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jt
	d2 = jt
fG:
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if wa == d2 {
		goto fH
	}
	ju = d2
fI:
	wd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	we = 0
	*(*uint8)(unsafe.Add(a, uint32(ju+wd))) = uint8(we)
	wf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wf + 1
fJ:
	wh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	jv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = wh + jv
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ao + jv
	m.StepsLeft = b - 1
	Fn4706(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jw == wi {
		goto fK
	}
	jx = jw
fL:
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(jx+wl))) = uint8(v1)
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wm + 1
fM:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jy == wo {
		goto fN
	}
	jz = jy
fO:
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ws = 0
	*(*uint8)(unsafe.Add(a, uint32(jz+wr))) = uint8(ws)
	wt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jA = wt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jA
	d3 = jA
fP:
	ww = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ww == d3 {
		goto fQ
	}
	jB = d3
fR:
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wA = 0
	*(*uint8)(unsafe.Add(a, uint32(jB+wz))) = uint8(wA)
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wB + 1
fS:
	wD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	jC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = wD + jC
	m.StepsLeft = b - 1
	Fn4706(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	wE = *(*int32)(unsafe.Add(a, uint32(j)))
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, ao, wH, jC, 0, 29)
	a = m.M
	b = m.StepsLeft
	wI = *(*int32)(unsafe.Add(a, uint32(j)))
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	jD = *(*int32)(unsafe.Add(a, uint32(wK)))
	jE = 25455664
	if base.B2i32(jD != jE)|base.B2i32(uint32(jl&255) < 251) == 0 {
		goto fT
	}
	jL = base.B2i32(jD == jE)
fU:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jN == w0 {
		goto fV
	}
	jO = jN
fW:
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w4 = 255
	*(*uint8)(unsafe.Add(a, uint32(jO+w3))) = uint8(w4)
	w5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jP = w5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jP
	d5 = jP
fX:
	w8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w8 == d5 {
		goto fY
	}
	jQ = d5
fZ:
	xb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	xc = 0
	*(*uint8)(unsafe.Add(a, uint32(jQ+xb))) = uint8(xc)
	xd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = xd + 1
f0:
	if uint32(jM) < 5 {
		goto f1
	}
	aR = 5
f2:
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = xf + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	xg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jR == xg {
		goto f3
	}
	jS = jR
f4:
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jT = 1
	xk = jL<<6 | int32(uint32(jq)>>16) | jT
	*(*uint8)(unsafe.Add(a, uint32(jS+xj))) = uint8(xk)
	xl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = xl + jT
f5:
	jU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	xn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jU == xn {
		goto f6
	}
	jV = jU
f7:
	xq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint8)(unsafe.Add(a, uint32(jV+xq))) = uint8(aR)
	xr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jW = xr + 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jW
	d6 = jW
f8:
	xu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if xu == d6 {
		goto f9
	}
	jX = d6
ga:
	xx = *(*int32)(unsafe.Add(a, uint32(i)))
	xy = int32(uint32(aR) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(jX+xx))) = uint8(xy)
	xz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jY = xz + 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jY
	d7 = jY
gb:
	xC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if xC == d7 {
		goto gc
	}
	jZ = d7
gd:
	xF = *(*int32)(unsafe.Add(a, uint32(i)))
	xG = int32(uint32(aR) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(jZ+xF))) = uint8(xG)
	xH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j0 = xH + 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j0
	d8 = j0
ge:
	xK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if xK == d8 {
		goto gf
	}
	j1 = d8
gg:
	xN = *(*int32)(unsafe.Add(a, uint32(i)))
	xO = int32(uint32(aR) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(j1+xN))) = uint8(xO)
	xP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = xP + 1
gh:
	j2 = 1
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(jp), j2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8484359
	ad = j2
	goto h
s:
	if jj|base.B2i32(bN == 0) != 0 {
		ad = an
		goto h
	}
	jp = jm
	goto aj
gi:
	if bL == 25455664 {
		goto gj
	}
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+4)))
	if vV&48 != 0 {
		bN = 1
		goto s
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	vW = *(*int32)(unsafe.Add(a, uint32(jo)))
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+136))
	m.StepsLeft = b - 1
	vY = m.T0[vX].(func(*base.Module, int32, int32) int32)(m, jo, aQ)
	a = m.M
	b = m.StepsLeft
	bN = vY
	goto s
fD:
	if bM == 0 {
		ad = an
		goto h
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	if jm == 0 {
		ad = an
		goto h
	}
	if base.B2i32(bL != 25515568)&base.B2i32(bL != 25515592) != 0 {
		goto gi
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+17))))
	bN = vT & 1
	goto s
gj:
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+24))))
	bN = vU & 1
	goto s
gk:
	v8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v8)
	v9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d2 = v9
	goto fG
fE:
	m.StepsLeft = b - 1
	v3 = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if v3 == 0 {
		goto gk
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	js = v4
	goto fF
gl:
	wg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(wg)
	goto fJ
fH:
	m.StepsLeft = b - 1
	wb = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if wb == 0 {
		goto gl
	}
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ju = wc
	goto fI
gm:
	wn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(wn)
	goto fM
fK:
	m.StepsLeft = b - 1
	wj = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if wj == 0 {
		goto gm
	}
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jx = wk
	goto fL
gn:
	wu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(wu)
	wv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d3 = wv
	goto fP
fN:
	m.StepsLeft = b - 1
	wp = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if wp == 0 {
		goto gn
	}
	wq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jz = wq
	goto fO
gp:
	wC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(wC)
	goto fS
fQ:
	m.StepsLeft = b - 1
	wx = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if wx == 0 {
		goto gp
	}
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jB = wy
	goto fR
fT:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jF == wL {
		goto gq
	}
	jG = jF
gr:
	wO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wP = 29
	*(*uint8)(unsafe.Add(a, uint32(jG+wO))) = uint8(wP)
	wQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jH = wQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jH
	d4 = jH
gs:
	wT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if wT == d4 {
		goto gt
	}
	jI = d4
gu:
	wW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jJ = 1
	*(*uint8)(unsafe.Add(a, uint32(jI+wW))) = uint8(jJ)
	wX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wX + jJ
gv:
	jK = 1
	wZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = wZ + jK
	m.StepsLeft = b - 1
	Fn4706(m, l0, ao)
	a = m.M
	b = m.StepsLeft
	jL = jK
	goto fU
gw:
	wR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(wR)
	wS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d4 = wS
	goto gs
gq:
	m.StepsLeft = b - 1
	wM = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if wM == 0 {
		goto gw
	}
	wN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jG = wN
	goto gr
gx:
	wY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(wY)
	goto gv
gt:
	m.StepsLeft = b - 1
	wU = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if wU == 0 {
		goto gx
	}
	wV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jI = wV
	goto gu
gy:
	w6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w6)
	w7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d5 = w7
	goto fX
fV:
	m.StepsLeft = b - 1
	w1 = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w1 == 0 {
		goto gy
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jO = w2
	goto fW
gz:
	xe = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(xe)
	goto f0
fY:
	m.StepsLeft = b - 1
	w9 = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if w9 == 0 {
		goto gz
	}
	xa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jQ = xa
	goto fZ
f1:
	aR = jM
	goto f2
gA:
	xm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(xm)
	goto f5
f3:
	m.StepsLeft = b - 1
	xh = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if xh == 0 {
		goto gA
	}
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jS = xi
	goto f4
gB:
	xs = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(xs)
	xt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = xt
	goto f8
f6:
	m.StepsLeft = b - 1
	xo = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if xo == 0 {
		goto gB
	}
	xp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jV = xp
	goto f7
gC:
	xA = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(xA)
	xB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d7 = xB
	goto gb
f9:
	m.StepsLeft = b - 1
	xv = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if xv == 0 {
		goto gC
	}
	xw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jX = xw
	goto ga
gD:
	xI = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(xI)
	xJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d8 = xJ
	goto ge
gc:
	m.StepsLeft = b - 1
	xD = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if xD == 0 {
		goto gD
	}
	xE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jZ = xE
	goto gd
gE:
	xQ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(xQ)
	goto gh
gf:
	m.StepsLeft = b - 1
	xL = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if xL == 0 {
		goto gE
	}
	xM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j1 = xM
	goto gg
aD:
	j3 = 0
	xS = m.G0
	q = xS - 48
	m.G0 = q
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	NN = *(*int64)(unsafe.Add(a, uint32(U+16)))
	if NN&135 != 134 {
		V = U
		goto g
	}
	xT = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if xT != 1 {
		V = U
		goto g
	}
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	if xU&1 == 0 {
		V = U
		goto g
	}
	xV = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(xV))))
	j4 = xW - 117
	if base.B2i32(4 < uint32(j4))|base.B2i32(int32(1)<<(uint(j4)%32)&19 == 0) != 0 {
		V = U
		goto g
	}
	xX = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+88))
	xZ = *(*int32)(unsafe.Add(a, uint32(U)))
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+4))
	if xY != x1 {
		V = U
		goto g
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(U+32)))
	x3 = *(*int32)(unsafe.Add(a, uint32(U+56)))
	B = *(*int32)(unsafe.Add(a, uint32(x3)+96))
	x4 = *(*int32)(unsafe.Add(a, uint32(B)+372))
	ap = (x2 - x4) >> 2
	x5 = *(*int32)(unsafe.Add(a, uint32(B)+320))
	if uint32(ap) < uint32(x5) {
		goto gF
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if x7 == 2 {
		goto gG
	}
	yc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+308))))
	if yc != 0 {
		goto gH
	}
	yf = *(*int32)(unsafe.Add(a, uint32(B)+300))
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+8))
	switch yg - 1 {
	case 0:
		d9 = j3
		goto C
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	L = aV
	goto d
l:
	m.G0 = q + 48
	goto gI
D:
	AD = *(*int32)(unsafe.Add(a, uint32(q)+32))
	AE = *(*int32)(unsafe.Add(a, uint32(q)+36))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AE
	aV = eD
	goto l
am:
	AB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	AC = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(AB))) = AC
	eD = 0
	goto D
gJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	Az = m.G0
	bZ = Az - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aS
	m.StepsLeft = b - 1
	AA = Fn10873(m, 8584077, bZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = AA
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = 0
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if ef == Y {
		goto gL
	}
	j9 = Y
gM:
	cL = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if base.B2i32(cL&224 == 0)|base.B2i32(24641535 < uint32(base.I32_wrap_i64(cL))) != 0 {
		aV = Y
		goto l
	}
	yw = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(yw))))
	kb = *(*int32)(unsafe.Add(a, uint32(ka<<3)+uint32(_consts[4])))
	kc = ka + 125
	if uint32(kc&255) <= 4 {
		goto gN
	}
	if cL&7 == 3 {
		aV = Y
		goto l
	}
gO:
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if yx == 0 {
		goto gP
	}
	yz = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+12))
	yC = *(*int32)(unsafe.Add(a, uint32(yB-4)))
	kd = yC
gQ:
	if 375 < uint32(kd) {
		aV = Y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	yD = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	*(*int32)(unsafe.Add(a, uint32(eg)+20)) = q + 32
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = eg + 20
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = yD
	if ef != 0 {
		goto gR
	}
	ke = 0
	if 4 < uint32(kc&255) {
		eq = Y
		er = ke
		goto E
	}
	yE = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	NO = *(*int64)(unsafe.Add(a, uint32(yE)))
	*(*uint32)(unsafe.Add(a, uint32(q)+28)) = uint32(NO)
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	yF = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = q + 20
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = eh + 12
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = yF
	m.StepsLeft = b - 1
	yG = Fn4877(m, l0, j, q+28, q+40)
	a = m.M
	b = m.StepsLeft
	switch yG - 1 {
	case 0:
		eo = 16777216
		ep = ke
		goto F
	case 1:
		goto gS
	default:
		goto am
	}
gT:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	ym = *(*int32)(unsafe.Add(a, uint32(bS - -64)))
	ee = *(*int32)(unsafe.Add(a, uint32(ym)))
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+15)))
	if yn != 1 {
		goto gJ
	}
	yo = *(*int32)(unsafe.Add(a, uint32(ee)+20))
	if 8 < uint32(yo) {
		V = bS
		goto g
	}
	yp = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if 8 < uint32(yp) {
		V = bS
		goto g
	}
	yq = *(*int32)(unsafe.Add(a, uint32(ee)+164))
	if uint32(yq) <= 1 {
		goto al
	}
	V = bS
	goto g
G:
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+844))
	if bP != 0 {
		goto gU
	}
gV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585064
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	x6 = *(*int32)(unsafe.Add(a, uint32(B)+296))
	bO = x6
	goto G
gG:
	x8 = *(*int32)(unsafe.Add(a, uint32(B)+312))
	x9 = *(*int32)(unsafe.Add(a, uint32(B)+288))
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+8))
	yb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x8+(ap-ya)<<3)))))
	bO = yb
	goto G
C:
	switch d9 {
	case 0:
		goto gW
	case 1:
		goto gX
	default:
	}
an:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d9 = 1
	goto C
gH:
	yd = *(*int32)(unsafe.Add(a, uint32(B)+304))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+8))
	switch ye - 1 {
	case 0:
		d9 = j3
		goto C
	case 1:
		goto ak
	default:
		goto al
	}
gY:
	bO = ea
	goto G
gZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607507
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto gY
gX:
	j7 = *(*int32)(unsafe.Add(a, uint32(B)+300))
	yh = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	switch yh - 1 {
	case 0:
		goto g0
	case 1:
		ea = j7
		goto H
	default:
		goto an
	}
gW:
	j5 = *(*int32)(unsafe.Add(a, uint32(B)+300))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+8))
	if j6 == 1 {
		ea = j5
		goto H
	}
	if j6 != 2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591462
	base.Wasm_trap_unreachable()
	for {
	}
g0:
	yi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+308))))
	if yi == 0 {
		goto gZ
	}
	yj = *(*int32)(unsafe.Add(a, uint32(B)+304))
	ea = yj
	goto H
gU:
	yk = *(*int32)(unsafe.Add(a, uint32(bO)+840))
	eb = bP
	bQ = 0
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(uint32(eb-bQ)>>1) + bQ
	if uint32(bP) <= uint32(aS) {
		goto gK
	}
	bR = *(*int32)(unsafe.Add(a, uint32(yk+aS<<3)))
	if ap == bR {
		goto gT
	}
	yl = base.B2i32(uint32(ap) < uint32(bR))
	if uint32(ap) < uint32(bR) {
		goto g2
	}
	ec = eb
g3:
	if uint32(ap) < uint32(bR) {
		goto g4
	}
	ed = aS + 1
g5:
	if ec != ed {
		eb = ec
		bQ = ed
		goto g1
	}
	goto gV
g2:
	ec = aS
	goto g3
g4:
	ed = bQ
	goto g5
gL:
	yr = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+88))
	yt = *(*int32)(unsafe.Add(a, uint32(V)))
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+4))
	if ys == yv {
		goto g6
	}
	j8 = 0
g7:
	j9 = j8
	goto gM
g6:
	j8 = 65536
	goto g7
gN:
	if base.B2i32(cL&256 == 0) == 0 {
		goto gO
	}
	aV = Y
	goto l
gP:
	yy = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	kd = yy
	goto gQ
E:
	y7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	es = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y7 + es
	y8 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y8 + es
	kv = j9 | int32(uint32(kb)>>13)&256 | eq
	kw = int32(uint32(kv) >> 8)
	if kb&4194304 != 0 {
		goto g8
	}
	kx = es
g9:
	aT = kv | kx
	switch aT&255 - 1 {
	case 0:
		goto ha
	case 1:
		goto hb
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	eq = Y
	er = 0
	goto E
F:
	y5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	y6 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y6
	eq = eo
	er = ep
	goto E
gS:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	kf = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	yH = *(*int32)(unsafe.Add(a, uint32(kf)+92))
	if yH == 0 {
		goto hc
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(kf)))
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	bV = yR
hd:
	kk = 0
	kl = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	km = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if km&3 != 0 {
		goto he
	}
	yS = *(*int32)(unsafe.Add(a, uint32(km)+24))
	kn = yS
hf:
	if kn != 0 {
		goto ao
	}
	yT = *(*int32)(unsafe.Add(a, uint32(kl)+92))
	if yT != 0 {
		goto ao
	}
	yU = *(*int32)(unsafe.Add(a, uint32(bV&-1048576)+32))
	eo = kk
	ep = yU + 1400
	goto F
hc:
	ei = *(*int32)(unsafe.Add(a, uint32(bT)+60))
	kg = ei & 3
	if 2 <= uint32(kg) {
		goto hg
	}
	ek = ei & -4
	yL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ek)))))
	if yL&1 != 0 {
		goto hh
	}
	bU = ek
hi:
	yN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU)))))
	if yN&1 != 0 {
		goto hj
	}
	kh = bU
hk:
	yP = *(*int32)(unsafe.Add(a, uint32(kh+32)))
	ki = yP
hl:
	kj = ki
hm:
	bV = kj
	goto hd
hn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	if kg == 3 {
		goto hn
	}
	ej = ei & -4
	yI = 0
	yJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ej)))))
	if yJ&1 == yI {
		ki = ej
		goto hl
	}
	yK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ej)))))
	kj = yK & -8
	goto hm
hh:
	yM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ek)))))
	bU = yM & -8
	goto hi
hj:
	yO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU)))))
	kh = yO & -8
	goto hk
ao:
	el = *(*int32)(unsafe.Add(a, uint32(bT)+60))
	ko = el & 3
	if 2 <= uint32(ko) {
		goto ho
	}
	en = el & -4
	yY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(en)))))
	if yY&1 != 0 {
		goto hp
	}
	bW = en
hq:
	y0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)))))
	if y0&1 != 0 {
		goto hr
	}
	kp = bW
hs:
	y2 = *(*int32)(unsafe.Add(a, uint32(kp+32)))
	kq = y2
ht:
	kr = kq
hu:
	y3 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+52))
	if ks != 0 {
		goto hv
	}
	kt = 0
hw:
	m.StepsLeft = b - 1
	ku = Fn4983(m, kl, bV, y3-kt)
	a = m.M
	b = m.StepsLeft
	if ku == 0 {
		goto am
	}
	eo = kk
	ep = ku
	goto F
he:
	kn = 0
	goto hf
hx:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ho:
	if ko == 3 {
		goto hx
	}
	em = el & -4
	yV = 0
	yW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(em)))))
	if yW&1 == yV {
		kq = em
		goto ht
	}
	yX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(em)))))
	kr = yX & -8
	goto hu
hp:
	yZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(en)))))
	bW = yZ & -8
	goto hq
hr:
	y1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)))))
	kp = y1 & -8
	goto hs
hv:
	y4 = *(*int32)(unsafe.Add(a, uint32(ks)+8))
	kt = y4 + 33
	goto hw
ap:
	kM = l0 + 16
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	zT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kN == zT {
		goto hy
	}
	kO = kN
hz:
	zW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zX = 0
	*(*uint8)(unsafe.Add(a, uint32(kO+zW))) = uint8(zX)
	zY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kP = zY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kP
	ez = kP
hA:
	z1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z1 == ez {
		goto hB
	}
	kQ = ez
hC:
	z4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z5 = 0
	*(*uint8)(unsafe.Add(a, uint32(kQ+z4))) = uint8(z5)
	z6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z6 + 1
hD:
	eA = 1
	z8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z8 + eA
	m.StepsLeft = b - 1
	Fn4706(m, l0, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aT
	z9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT
	Aa = *(*int32)(unsafe.Add(a, uint32(q)+40))
	m.StepsLeft = b - 1
	Fn4878(m, l0, bX, z9, q+8, Aa, er, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aT
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aT
	kS = 5
	if uint32(kS) <= uint32(kR) {
		goto hE
	}
	eB = kR
hF:
	Ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+273)) = uint8(Ab)
	aU = l0 + 16
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kT == Ac {
		goto hG
	}
	kU = kT
hH:
	Af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ag = 247
	*(*uint8)(unsafe.Add(a, uint32(kU+Af))) = uint8(Ag)
	Ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kV = Ah + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kV
	eC = kV
hI:
	Ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Ak == eC {
		goto hJ
	}
	kW = eC
hK:
	An = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ao = 0
	*(*uint8)(unsafe.Add(a, uint32(kW+An))) = uint8(Ao)
	Ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ap + 1
hL:
	Ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Ar + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, bX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(q+4)))
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	As = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kX == As {
		goto hM
	}
	kY = kX
hN:
	Av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Aw = int32(uint32(bY)>>17)&32640 | (int32(uint32(bY)>>10)&4194240 | (int32(uint32(bY)>>3)&536870880 | bY))
	*(*uint8)(unsafe.Add(a, uint32(kY+Av))) = uint8(Aw)
	Ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ax + 1
	m.StepsLeft = b - 1
	Fn4709(m, aU, eB)
	a = m.M
	b = m.StepsLeft
hO:
	if ef == 0 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8526985
	eD = eA
	goto D
hb:
	zw = kw&255 + 2
	ew = l0 + 16
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	zx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kF == zx {
		goto hQ
	}
	kG = kF
hR:
	zA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zB = 107
	*(*uint8)(unsafe.Add(a, uint32(kG+zA))) = uint8(zB)
	zC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kH = zC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kH
	ex = kH
hS:
	zF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if zF == ex {
		goto hT
	}
	kI = ex
hU:
	zI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zJ = 0
	*(*uint8)(unsafe.Add(a, uint32(kI+zI))) = uint8(zJ)
	zK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = zK + 1
hV:
	zM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	kJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = zM + kJ
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ey + kJ
	m.StepsLeft = b - 1
	Fn4706(m, l0, ey)
	a = m.M
	b = m.StepsLeft
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	zN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kK == zN {
		goto hW
	}
	kL = kK
hX:
	zQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(kL+zQ))) = uint8(zw)
	zR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = zR + 1
hY:
	bX = ey
	goto ap
ha:
	y9 = kw&255 + 1
	et = l0 + 16
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	za = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ky == za {
		goto hZ
	}
	kz = ky
h0:
	zd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ze = 108
	*(*uint8)(unsafe.Add(a, uint32(kz+zd))) = uint8(ze)
	zf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kA = zf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kA
	eu = kA
h1:
	zi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if zi == eu {
		goto h2
	}
	kB = eu
h3:
	zl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	zm = 0
	*(*uint8)(unsafe.Add(a, uint32(kB+zl))) = uint8(zm)
	zn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = zn + 1
h4:
	zp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	kC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = zp + kC
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ev + kC
	m.StepsLeft = b - 1
	Fn4706(m, l0, ev)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	zq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kD == zq {
		goto h5
	}
	kE = kD
h6:
	zt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(kE+zt))) = uint8(y9)
	zu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = zu + 1
h7:
	bX = ev
	goto ap
g8:
	kx = 2
	goto g9
h8:
	zg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(zg)
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eu = zh
	goto h1
hZ:
	m.StepsLeft = b - 1
	zb = Fn1773(m, et, 1)
	a = m.M
	b = m.StepsLeft
	if zb == 0 {
		goto h8
	}
	zc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kz = zc
	goto h0
h9:
	zo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(zo)
	goto h4
h2:
	m.StepsLeft = b - 1
	zj = Fn1773(m, et, 1)
	a = m.M
	b = m.StepsLeft
	if zj == 0 {
		goto h9
	}
	zk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kB = zk
	goto h3
ia:
	zv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(zv)
	goto h7
h5:
	m.StepsLeft = b - 1
	zr = Fn1773(m, et, 1)
	a = m.M
	b = m.StepsLeft
	if zr == 0 {
		goto ia
	}
	zs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kE = zs
	goto h6
ib:
	zD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(zD)
	zE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ex = zE
	goto hS
hQ:
	m.StepsLeft = b - 1
	zy = Fn1773(m, ew, 1)
	a = m.M
	b = m.StepsLeft
	if zy == 0 {
		goto ib
	}
	zz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kG = zz
	goto hR
ic:
	zL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(zL)
	goto hV
hT:
	m.StepsLeft = b - 1
	zG = Fn1773(m, ew, 1)
	a = m.M
	b = m.StepsLeft
	if zG == 0 {
		goto ic
	}
	zH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kI = zH
	goto hU
id:
	zS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(zS)
	goto hY
hW:
	m.StepsLeft = b - 1
	zO = Fn1773(m, ew, 1)
	a = m.M
	b = m.StepsLeft
	if zO == 0 {
		goto id
	}
	zP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kL = zP
	goto hX
ie:
	zZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(zZ)
	z0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ez = z0
	goto hA
hy:
	m.StepsLeft = b - 1
	zU = Fn11088(m, kM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if zU == 0 {
		goto ie
	}
	zV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kO = zV
	goto hz
ig:
	z7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(z7)
	goto hD
hB:
	m.StepsLeft = b - 1
	z2 = Fn11088(m, kM, 1, 64)
	a = m.M
	b = m.StepsLeft
	if z2 == 0 {
		goto ig
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kQ = z3
	goto hC
hE:
	eB = kS
	goto hF
ih:
	Ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ai)
	Aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eC = Aj
	goto hI
hG:
	m.StepsLeft = b - 1
	Ad = Fn1773(m, aU, 1)
	a = m.M
	b = m.StepsLeft
	if Ad == 0 {
		goto ih
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kU = Ae
	goto hH
ii:
	Aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Aq)
	goto hL
hJ:
	m.StepsLeft = b - 1
	Al = Fn1773(m, aU, 1)
	a = m.M
	b = m.StepsLeft
	if Al == 0 {
		goto ii
	}
	Am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kW = Am
	goto hK
ij:
	Ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ay)
	m.StepsLeft = b - 1
	Fn4709(m, aU, eB)
	a = m.M
	b = m.StepsLeft
	goto hO
hM:
	m.StepsLeft = b - 1
	At = Fn1773(m, aU, 1)
	a = m.M
	b = m.StepsLeft
	if At == 0 {
		goto ij
	}
	Au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kY = Au
	goto hN
hP:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8527006
	eD = eA
	goto D
aE:
	AL = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	k0 = AL
	goto aF
aG:
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if AY == 0 {
		goto ik
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+12))
	k5 = A2
il:
	NP = *(*int64)(unsafe.Add(a, uint32(k5)))
	pR = NP
	goto aH
ik:
	AZ = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	k5 = AZ
	goto il
aI:
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if A4 != 0 {
		goto o
	}
	NQ = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	A5 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	pS = (NQ-1)&4294967295 | base.I64_extend_i32_u(A5+8)<<32
	goto aJ
aK:
	k8 = 65539
	goto aL
im:
	Bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Bk)
	Bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eG = Bl
	goto aO
aM:
	m.StepsLeft = b - 1
	Bf = Fn1773(m, b2, 1)
	a = m.M
	b = m.StepsLeft
	if Bf == 0 {
		goto im
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lc = Bg
	goto aN
in:
	Bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Bs)
	goto aR
aP:
	m.StepsLeft = b - 1
	Bn = Fn1773(m, b2, 1)
	a = m.M
	b = m.StepsLeft
	if Bn == 0 {
		goto in
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	le = Bo
	goto aQ
io:
	BB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(BB)
	BC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eH = BC
	goto aU
aS:
	m.StepsLeft = b - 1
	Bw = Fn1773(m, b2, 1)
	a = m.M
	b = m.StepsLeft
	if Bw == 0 {
		goto io
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lg = Bx
	goto aT
ip:
	BJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(BJ)
	goto aX
aV:
	m.StepsLeft = b - 1
	BE = Fn1773(m, b2, 1)
	a = m.M
	b = m.StepsLeft
	if BE == 0 {
		goto ip
	}
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	li = BF
	goto aW
a1:
	m.StepsLeft = b - 1
	Fn11178(m, l0, I, 0, 94)
	a = m.M
	b = m.StepsLeft
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = b4
	lC = 5
	if uint32(lC) <= uint32(lB) {
		goto iq
	}
	lD = lB
ir:
	Ci = 0
	a0 = l0 + 16
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Cj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lE == Cj {
		goto is
	}
	lF = lE
it:
	Cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Cn = 252
	*(*uint8)(unsafe.Add(a, uint32(lF+Cm))) = uint8(Cn)
	Co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lG = Co + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lG
	eN = lG
iu:
	Cr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Cr == eN {
		goto iv
	}
	lH = eN
iw:
	Cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Cv = 0
	*(*uint8)(unsafe.Add(a, uint32(lH+Cu))) = uint8(Cv)
	Cw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Cw + 1
ix:
	Cy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Cy + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Cz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lI == Cz {
		goto iy
	}
	lJ = lI
iz:
	CC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	CD = int32(uint32(b6)>>17)&32640 | (int32(uint32(b6)>>10)&4194240 | (int32(uint32(b6)>>3)&536870880 | b6))
	*(*uint8)(unsafe.Add(a, uint32(lJ+CC))) = uint8(CD)
	CE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = CE + 1
iA:
	m.StepsLeft = b - 1
	Fn4709(m, a0, lD)
	a = m.M
	b = m.StepsLeft
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	CG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lK == CG {
		goto iB
	}
	lL = lK
iC:
	CJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(lL+CJ))) = uint8(Ci)
	CK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = CK + 1
iD:
	eO = 8480386
	goto Q
aY:
	eI = *(*int32)(unsafe.Add(a, uint32(h)+124))
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	gA = *(*int64)(unsafe.Add(a, uint32(eI+16)))
	lj = 0
	if base.B2i32(BM|base.B2i32(gA&32 == 0) == lj)&base.B2i32(gA&528 != 16) == lj {
		goto iE
	}
	m.StepsLeft = b - 1
	Fn4733(m, l0, I, 13)
	a = m.M
	b = m.StepsLeft
	lk = *(*int32)(unsafe.Add(a, uint32(eI+32)))
	BN = *(*int32)(unsafe.Add(a, uint32(lk)+8))
	BO = *(*int32)(unsafe.Add(a, uint32(BN+16)))
	m.StepsLeft = b - 1
	Fn4761(m, l0, I, lk, BO)
	a = m.M
	b = m.StepsLeft
iF:
	if base.B2i32(cM == 0) == 0 {
		goto iG
	}
	if aX != 0 {
		goto iH
	}
	eJ = 3
iI:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = eJ
	BP = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP))))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eJ
	ln = *(*int32)(unsafe.Add(a, uint32(h)+124))
	lo = 5
	if uint32(lo) <= uint32(lm) {
		goto iJ
	}
	lp = lm
iK:
	eK = 0
	BR = m.G0
	aY = BR - 16
	m.G0 = aY
	if BQ != 121 {
		b3 = eK
		goto I
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ln+16)))
	if lq&224|base.B2i32(lq&7 == 6) != 0 {
		b3 = eK
		goto I
	}
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(ln+32))))
	if pT == 0 {
		b3 = eK
		goto I
	}
	BS = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(pT))+8))
	b3 = base.B2i32(BS&15 == 6)
I:
	lr = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = lr
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = lr
	m.StepsLeft = b - 1
	Fn4873(m, l0, I, aY+8, lp, b3)
	a = m.M
	b = m.StepsLeft
	m.G0 = aY + 16
	eO = 8480386
	goto Q
iE:
	m.StepsLeft = b - 1
	Fn4827(m, l0, I, eI, base.I32_wrap_i64(gA))
	a = m.M
	b = m.StepsLeft
	goto iF
iG:
	if aX != 0 {
		goto iL
	}
	ll = 3
iM:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ll
	ls = h + 28
	goto a2
iL:
	ll = 65539
	goto iM
iH:
	eJ = 65539
	goto iI
iJ:
	lp = lo
	goto iK
aZ:
	b4 = 65539
	goto a0
a3:
	eL = lu
	goto a4
iN:
	B1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B1)
	B2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eM = B2
	goto a7
a5:
	m.StepsLeft = b - 1
	BW = Fn1773(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if BW == 0 {
		goto iN
	}
	BX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lw = BX
	goto a6
iO:
	B9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B9)
	goto ba
a8:
	m.StepsLeft = b - 1
	B4 = Fn1773(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if B4 == 0 {
		goto iO
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ly = B5
	goto a9
iP:
	Ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ch)
	m.StepsLeft = b - 1
	Fn4709(m, aZ, eL)
	a = m.M
	b = m.StepsLeft
	goto bd
bb:
	m.StepsLeft = b - 1
	Cc = Fn1773(m, aZ, 1)
	a = m.M
	b = m.StepsLeft
	if Cc == 0 {
		goto iP
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lA = Cd
	goto bc
iq:
	lD = lC
	goto ir
iQ:
	Cp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Cp)
	Cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eN = Cq
	goto iu
is:
	m.StepsLeft = b - 1
	Ck = Fn1773(m, a0, 1)
	a = m.M
	b = m.StepsLeft
	if Ck == 0 {
		goto iQ
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lF = Cl
	goto it
iR:
	Cx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Cx)
	goto ix
iv:
	m.StepsLeft = b - 1
	Cs = Fn1773(m, a0, 1)
	a = m.M
	b = m.StepsLeft
	if Cs == 0 {
		goto iR
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lH = Ct
	goto iw
iS:
	CF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(CF)
	goto iA
iy:
	m.StepsLeft = b - 1
	CA = Fn1773(m, a0, 1)
	a = m.M
	b = m.StepsLeft
	if CA == 0 {
		goto iS
	}
	CB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lJ = CB
	goto iz
iT:
	CL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(CL)
	goto iD
iB:
	m.StepsLeft = b - 1
	CH = Fn1773(m, a0, 1)
	a = m.M
	b = m.StepsLeft
	if CH == 0 {
		goto iT
	}
	CI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lL = CI
	goto iC
S:
	ca = 6
	goto R
aq:
	C5 = *(*int32)(unsafe.Add(a, uint32(lP)+12))
	eT = C5 - 16
	C6 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	C7 = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	if C6 != C7 {
		D = C
		goto a
	}
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if C8&128 != 0 {
		D = C
		goto a
	}
	lQ = l0 + 305
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if C9 != 0 {
		lZ = lO
		l1 = 0
		eX = lQ
		goto bk
	}
	cb = 5
	eV = lQ
	goto bg
bf:
	if eQ != 25358736 {
		D = C
		goto a
	}
	lP = b9
	goto aq
iU:
	if gC&-4294967296 != -498216206336 {
		D = C
		goto a
	}
	eR = base.I32_wrap_i64(gC)
	C3 = *(*int32)(unsafe.Add(a, uint32(eR)))
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	eS = *(*int32)(unsafe.Add(a, uint32(C4)))
	if base.B2i32(eS == 25454128)|base.B2i32(eS == 25454104) != 0 {
		eU = eR
		goto T
	}
	if eS == 25358736 {
		lP = eR
		goto aq
	}
	D = C
	goto a
be:
	CX = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	gC = *(*int64)(unsafe.Add(a, uint32(CX)+8))
	if gC&-17179869184 != -532575944704 {
		goto iU
	}
	goto S
bh:
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if Dd == 0 {
		goto iV
	}
	Df = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+12))
	lV = Dh
iW:
	NR = *(*int64)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cc + 52
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = NR
	Di = *(*int32)(unsafe.Add(a, uint32(cc)+52))
	*(*int32)(unsafe.Add(a, uint32(cc)+52)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Di
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if Dj == 0 {
		goto iX
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)+12))
	lW = Dn
iY:
	NS = *(*int64)(unsafe.Add(a, uint32(lW)+8))
	*(*uint32)(unsafe.Add(a, uint32(c)+108)) = uint32(NS)
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Do = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(eW)+12)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = eW + 12
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Do
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	Dp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(Dp)
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(lX)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25355312
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = lN
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	if lT == lS {
		goto iZ
	}
	lY = 5
i0:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = lY
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25428056
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 108
	Dq = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(Dq)
	Dr = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Dr
	Ds = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Ds
	m.StepsLeft = b - 1
	Dt = Fn4765(m, c+36)
	a = m.M
	b = m.StepsLeft
	Du = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Dv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(Du))) = Dv
	Dw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(Dw))) = Dx
	if Dt == 0 {
		goto bj
	}
	D = lX
	goto a
iV:
	De = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	lV = De
	goto iW
iX:
	Dk = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	lW = Dk
	goto iY
iZ:
	lY = 65541
	goto i0
bl:
	Dz = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	l3 = Dz
	goto bm
bn:
	DH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if DH != 0 {
		goto i1
	}
	pW = -523986010112
i2:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = pW
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	DN = *(*int32)(unsafe.Add(a, uint32(eY)+52))
	*(*int32)(unsafe.Add(a, uint32(eY)+52)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eY + 52
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = DN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	l6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(l6)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(l6)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25355312
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = lN
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = a2<<16 | ar
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25428056
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	DO = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(DO)
	DP = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = DP
	DQ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = DQ
	m.StepsLeft = b - 1
	DR = Fn4765(m, c+36)
	a = m.M
	b = m.StepsLeft
	DS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	DT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(DS))) = DT
	if DR != 0 {
		D = 1
		goto a
	}
	Z = ar
	as = a2
	ce = cd
	goto v
i1:
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if DI == 0 {
		goto i3
	}
	DK = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	DM = *(*int32)(unsafe.Add(a, uint32(DL)+12))
	l5 = DM
i4:
	NT = *(*int64)(unsafe.Add(a, uint32(l5)))
	pW = NT
	goto i2
i3:
	DJ = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	l5 = DJ
	goto i4
i5:
	D3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D3)
	D4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e0 = D4
	goto bq
bo:
	m.StepsLeft = b - 1
	DY = Fn1773(m, cf, 1)
	a = m.M
	b = m.StepsLeft
	if DY == 0 {
		goto i5
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ma = DZ
	goto bp
i6:
	Eb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Eb)
	goto bt
br:
	m.StepsLeft = b - 1
	D6 = Fn1773(m, cf, 1)
	a = m.M
	b = m.StepsLeft
	if D6 == 0 {
		goto i6
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mc = D7
	goto bs
i7:
	Ek = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ek)
	El = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e1 = El
	goto bw
bu:
	m.StepsLeft = b - 1
	Ef = Fn1773(m, cf, 1)
	a = m.M
	b = m.StepsLeft
	if Ef == 0 {
		goto i7
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	me = Eg
	goto bv
i8:
	Es = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Es)
	goto bz
bx:
	m.StepsLeft = b - 1
	En = Fn1773(m, cf, 1)
	a = m.M
	b = m.StepsLeft
	if En == 0 {
		goto i8
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mg = Eo
	goto by
bA:
	m.StepsLeft = b - 1
	Fn4831(m, c+36, l0, Z)
	a = m.M
	b = m.StepsLeft
	a3 = 5
	goto bD
bB:
	mj = mh
	goto bC
bF:
	m.StepsLeft = b - 1
	Fn11178(m, l0, J, 0, 94)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e5
	E1 = 0
	a6 = l0 + 16
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mx == E2 {
		goto i9
	}
	my = mx
ja:
	E5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E6 = 252
	*(*uint8)(unsafe.Add(a, uint32(my+E5))) = uint8(E6)
	E7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mz = E7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mz
	e7 = mz
jb:
	Fa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Fa == e7 {
		goto jc
	}
	mA = e7
jd:
	Fd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fe = 0
	*(*uint8)(unsafe.Add(a, uint32(mA+Fd))) = uint8(Fe)
	Ff = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ff + 1
je:
	Fh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Fh + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(c+20)))
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mB == Fi {
		goto jf
	}
	mC = mB
jg:
	Fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fm = int32(uint32(ci)>>17)&32640 | (int32(uint32(ci)>>10)&4194240 | (int32(uint32(ci)>>3)&536870880 | ci))
	*(*uint8)(unsafe.Add(a, uint32(mC+Fl))) = uint8(Fm)
	Fn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Fn + 1
jh:
	m.StepsLeft = b - 1
	Fn4709(m, a6, a3)
	a = m.M
	b = m.StepsLeft
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mD == Fp {
		goto ji
	}
	mE = mD
jj:
	Fs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(mE+Fs))) = uint8(E1)
	Ft = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ft + 1
jk:
	e8 = 8396890
	goto U
bE:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	gE = *(*int64)(unsafe.Add(a, uint32(e2+16)))
	mk = 0
	if base.B2i32(Ev|base.B2i32(gE&32 == 0) == mk)&base.B2i32(gE&528 != 16) == mk {
		goto jl
	}
	m.StepsLeft = b - 1
	Fn4733(m, l0, J, 13)
	a = m.M
	b = m.StepsLeft
	ml = *(*int32)(unsafe.Add(a, uint32(e2+32)))
	Ew = *(*int32)(unsafe.Add(a, uint32(ml)+8))
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew+16)))
	m.StepsLeft = b - 1
	Fn4761(m, l0, J, ml, Ex)
	a = m.M
	b = m.StepsLeft
jm:
	if base.B2i32(bh == 0) == 0 {
		goto jn
	}
	e3 = 16
	mm = as<<(uint(e3)%32) | Z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = mm
	Ey = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(Ey))))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(c)+140))
	e4 = 0
	EA = m.G0
	a4 = EA - e3
	m.G0 = a4
	if Ez != 121 {
		cg = e4
		goto J
	}
	mo = *(*int32)(unsafe.Add(a, uint32(mn+16)))
	if mo&224|base.B2i32(mo&7 == 6) != 0 {
		cg = e4
		goto J
	}
	pX = int64(*(*uint32)(unsafe.Add(a, uint32(mn+32))))
	if pX == 0 {
		cg = e4
		goto J
	}
	EB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(pX))+8))
	cg = base.B2i32(EB&15 == 6)
J:
	mp = *(*int32)(unsafe.Add(a, uint32(c+e3)))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = mp
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = mp
	m.StepsLeft = b - 1
	Fn4873(m, l0, J, a4+8, a3, cg)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + 16
	e8 = 8396890
	goto U
jl:
	m.StepsLeft = b - 1
	Fn4827(m, l0, J, e2, base.I32_wrap_i64(gE))
	a = m.M
	b = m.StepsLeft
	goto jm
jn:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as<<16 | Z
	mq = c + 32
	goto bG
jo:
	EK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(EK)
	EL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e6 = EL
	goto bJ
bH:
	m.StepsLeft = b - 1
	EF = Fn1773(m, a5, 1)
	a = m.M
	b = m.StepsLeft
	if EF == 0 {
		goto jo
	}
	EG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ms = EG
	goto bI
jp:
	ES = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ES)
	goto bM
bK:
	m.StepsLeft = b - 1
	EN = Fn1773(m, a5, 1)
	a = m.M
	b = m.StepsLeft
	if EN == 0 {
		goto jp
	}
	EO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mu = EO
	goto bL
jq:
	E0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(E0)
	m.StepsLeft = b - 1
	Fn4709(m, a5, a3)
	a = m.M
	b = m.StepsLeft
	goto bP
bN:
	m.StepsLeft = b - 1
	EV = Fn1773(m, a5, 1)
	a = m.M
	b = m.StepsLeft
	if EV == 0 {
		goto jq
	}
	EW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mw = EW
	goto bO
jr:
	E8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(E8)
	E9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e7 = E9
	goto jb
i9:
	m.StepsLeft = b - 1
	E3 = Fn1773(m, a6, 1)
	a = m.M
	b = m.StepsLeft
	if E3 == 0 {
		goto jr
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	my = E4
	goto ja
js:
	Fg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Fg)
	goto je
jc:
	m.StepsLeft = b - 1
	Fb = Fn1773(m, a6, 1)
	a = m.M
	b = m.StepsLeft
	if Fb == 0 {
		goto js
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mA = Fc
	goto jd
jt:
	Fo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Fo)
	goto jh
jf:
	m.StepsLeft = b - 1
	Fj = Fn1773(m, a6, 1)
	a = m.M
	b = m.StepsLeft
	if Fj == 0 {
		goto jt
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mC = Fk
	goto jg
ju:
	Fu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Fu)
	goto jk
ji:
	m.StepsLeft = b - 1
	Fq = Fn1773(m, a6, 1)
	a = m.M
	b = m.StepsLeft
	if Fq == 0 {
		goto ju
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mE = Fr
	goto jj
bQ:
	mJ = 0
	av = mJ
	ck = mJ
	goto bR
jv:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	F9 = *(*int32)(unsafe.Add(a, uint32(v)+1100))
	if 2 <= F9 {
		goto jw
	}
jx:
	ng = 0
	goto b5
bS:
	na = ck
	nb = av
	goto b2
bT:
	z = e + 80
	mL = e + 104
	if bb == 1 {
		goto jy
	}
jz:
	cm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	mM = 1
	if bb == mM {
		goto jA
	}
	fe = bb + cm
	if base.B2i32(uint32(fe) < uint32(bb))|base.B2i32(134217727 < uint32(fe)) != 0 {
		ff = 0
		goto ar
	}
	mP = 1
	mQ = 3
	ff = int32(uint32(mP<<(uint(0-base.I32_clz(fe<<(uint(mQ)%32)-mP))%32)) >> (uint(mQ) % 32))
ar:
	aw = ff
as:
	if aw == 0 {
		goto jB
	}
	FT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if FT != mL {
		goto jC
	}
	fh = aw
jD:
	m.StepsLeft = b - 1
	cn = Fn163(m, z, fh)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto jE
	}
jF:
	fj = base.B2i32(cn != 0)
at:
	if fj == 0 {
		goto jv
	}
	goto bU
jC:
	m.StepsLeft = b - 1
	cp = Fn163(m, z, aw)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		goto jG
	}
jH:
	fj = base.B2i32(cp != 0)
	goto at
jy:
	FR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if FR == mL {
		fh = 16
		goto jD
	}
	goto jz
jA:
	if cm == 0 {
		ff = mM
		goto ar
	}
	if 134217727 < uint32(cm) {
		aw = 0
		goto as
	}
	fd = 1
	mN = cm << (uint(fd) % 32)
	mO = mN << 3
	aw = base.B2i32(7 < uint32(fd<<(uint(0-base.I32_clz(mO-fd))%32)-mO)) | mN
	goto as
jB:
	fg = *(*int32)(unsafe.Add(a, uint32(z)))
	if fg&1 != 0 {
		goto jI
	}
	FS = 1
	*(*uint8)(unsafe.Add(a, uint32(fg)+74)) = uint8(FS)
jJ:
	fj = 0
	goto at
jI:
	m.StepsLeft = b - 1
	Fn6732(m, fg&-2)
	a = m.M
	b = m.StepsLeft
	goto jJ
jE:
	mR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	FU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	co = 0
jK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = co + mR
	if !(uint32(mS) < uint32(mR+FU<<3)) {
		*(*int32)(unsafe.Add(a, uint32(z)+16)) = fh
		*(*int32)(unsafe.Add(a, uint32(z)+4)) = cn
		goto jF
	}
	NV = *(*int64)(unsafe.Add(a, uint32(mS)))
	*(*int64)(unsafe.Add(a, uint32(co+cn))) = NV
	co = co + 8
	goto jK
jG:
	mT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cq = 0
	fi = mT
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = cq + mT
	FV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if !(uint32(mU) < uint32(fi+FV<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, fi)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(z)+16)) = aw
		*(*int32)(unsafe.Add(a, uint32(z)+4)) = cp
		goto jH
	}
	NW = *(*int64)(unsafe.Add(a, uint32(mU)))
	*(*int64)(unsafe.Add(a, uint32(cq+cp))) = NW
	FW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cq = cq + 8
	fi = FW
	goto jL
bV:
	mW = mV
	goto bW
bY:
	F0 = *(*int32)(unsafe.Add(a, uint32(m0)+24))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+12))
	m1 = F1 + fk
	goto bZ
b0:
	m4 = 3
	fo = m3 + fn<<(uint(m4)%32)
	fp = ck
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NY = *(*int64)(unsafe.Add(a, uint32(fp)))
	*(*int64)(unsafe.Add(a, uint32(fo))) = NY
	m5 = 8
	m6 = fp + m5
	if uint32(m6) < uint32(ck+av<<(uint(m4)%32)) {
		fo = fo + m5
		fp = m6
		goto jM
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	F4 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m7 = F4
	m8 = F3
	goto b1
b3:
	nd = 65539
	goto b4
jw:
	*(*int32)(unsafe.Add(a, uint32(v)+1100)) = 0
	fq = v + 1104
	Ga = *(*int32)(unsafe.Add(a, uint32(v)+1104))
	if fq == Ga {
		goto jN
	}
jO:
	*(*int64)(unsafe.Add(a, uint32(v)+1120)) = -523986010112
	fs = v + 1128
	Gb = *(*int32)(unsafe.Add(a, uint32(v)+1128))
	if fs == Gb {
		goto jP
	}
jQ:
	*(*int32)(unsafe.Add(a, uint32(v)+1140)) = 0
	goto jx
jN:
	*(*int64)(unsafe.Add(a, uint32(v)+1120)) = -523986010112
	fr = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+1104)) = fr + 3936
	ne = *(*int32)(unsafe.Add(a, uint32(fr)+3940))
	*(*int32)(unsafe.Add(a, uint32(v)+1108)) = ne
	*(*int32)(unsafe.Add(a, uint32(ne))) = fq
	*(*int32)(unsafe.Add(a, uint32(fr)+3940)) = fq
	goto jO
jP:
	*(*int32)(unsafe.Add(a, uint32(v)+1140)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(v)+112))
	*(*int32)(unsafe.Add(a, uint32(v)+1128)) = ft + 3816
	nf = *(*int32)(unsafe.Add(a, uint32(ft)+3820))
	*(*int32)(unsafe.Add(a, uint32(v)+1132)) = nf
	*(*int32)(unsafe.Add(a, uint32(nf))) = fs
	*(*int32)(unsafe.Add(a, uint32(ft)+3820)) = fs
	goto jQ
b6:
	m.StepsLeft = b - 1
	Fn1062(m, nh)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	nn = 3
	goto cb
b9:
	Gx = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	nm = Gx
	goto ca
jR:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	GX = *(*int32)(unsafe.Add(a, uint32(w)+1100))
	if 2 <= GX {
		goto jS
	}
jT:
	nN = 0
	goto cg
cc:
	if 9 <= uint32(aa) {
		goto jU
	}
jV:
	nz = 1
	if uint32(aa) <= uint32(nz) {
		goto jW
	}
	nA = aa
jX:
	nB = 0
	fF = nB
	nC = nA
	fG = nB
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = *(*int32)(unsafe.Add(a, uint32(f)+204))
	nE = nD + 16
	GM = *(*int32)(unsafe.Add(a, uint32(f)+84))
	GN = *(*int32)(unsafe.Add(a, uint32(f)+88))
	GO = *(*int32)(unsafe.Add(a, uint32(nD+24)))
	if GO&-8 != 0 {
		goto jZ
	}
	nF = nE + fG<<3 + 24
j0:
	N3 = *(*int64)(unsafe.Add(a, uint32(nF)))
	*(*int64)(unsafe.Add(a, uint32(GM+GN<<3))) = N3
	GR = *(*int32)(unsafe.Add(a, uint32(f)+88))
	fH = 1
	nG = GR + fH
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = nG
	nH = nC - fH
	if nH != 0 {
		fF = fF + 8
		nC = nH
		fG = fG + fH
		goto jY
	}
	GS = *(*int32)(unsafe.Add(a, uint32(f)+84))
	nI = GS
	nJ = nG
	goto cd
jU:
	A = f + 80
	np = f + 104
	if aa == 1 {
		goto j1
	}
j2:
	cv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nq = 1
	if aa == nq {
		goto j3
	}
	fz = aa + cv
	if base.B2i32(uint32(fz) < uint32(aa))|base.B2i32(134217727 < uint32(fz)) != 0 {
		fA = 0
		goto au
	}
	nt = 1
	nu = 3
	fA = int32(uint32(nt<<(uint(0-base.I32_clz(fz<<(uint(nu)%32)-nt))%32)) >> (uint(nu) % 32))
au:
	aC = fA
av:
	if aC == 0 {
		goto j4
	}
	GI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if GI != np {
		goto j5
	}
	fC = aC
j6:
	m.StepsLeft = b - 1
	cw = Fn163(m, A, fC)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto j7
	}
j8:
	fE = base.B2i32(cw != 0)
aw:
	if fE == 0 {
		goto jR
	}
	goto jV
j5:
	m.StepsLeft = b - 1
	cy = Fn163(m, A, aC)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto j9
	}
ka:
	fE = base.B2i32(cy != 0)
	goto aw
j1:
	GG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if GG == np {
		fC = 16
		goto j6
	}
	goto j2
j3:
	if cv == 0 {
		fA = nq
		goto au
	}
	if 134217727 < uint32(cv) {
		aC = 0
		goto av
	}
	fy = 1
	nr = cv << (uint(fy) % 32)
	ns = nr << 3
	aC = base.B2i32(7 < uint32(fy<<(uint(0-base.I32_clz(ns-fy))%32)-ns)) | nr
	goto av
j4:
	fB = *(*int32)(unsafe.Add(a, uint32(A)))
	if fB&1 != 0 {
		goto kb
	}
	GH = 1
	*(*uint8)(unsafe.Add(a, uint32(fB)+74)) = uint8(GH)
kc:
	fE = 0
	goto aw
kb:
	m.StepsLeft = b - 1
	Fn6732(m, fB&-2)
	a = m.M
	b = m.StepsLeft
	goto kc
j7:
	nv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	GJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cx = 0
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = cx + nv
	if !(uint32(nw) < uint32(nv+GJ<<3)) {
		*(*int32)(unsafe.Add(a, uint32(A)+16)) = fC
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = cw
		goto j8
	}
	N1 = *(*int64)(unsafe.Add(a, uint32(nw)))
	*(*int64)(unsafe.Add(a, uint32(cx+cw))) = N1
	cx = cx + 8
	goto kd
j9:
	nx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cz = 0
	fD = nx
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = cz + nx
	GK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if !(uint32(ny) < uint32(fD+GK<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, fD)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(A)+16)) = aC
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = cy
		goto ka
	}
	N2 = *(*int64)(unsafe.Add(a, uint32(ny)))
	*(*int64)(unsafe.Add(a, uint32(cz+cy))) = N2
	GL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cz = cz + 8
	fD = GL
	goto ke
jW:
	nA = nz
	goto jX
jZ:
	GP = *(*int32)(unsafe.Add(a, uint32(nE)+24))
	GQ = *(*int32)(unsafe.Add(a, uint32(GP)+12))
	nF = GQ + fF
	goto j0
ce:
	nK = 65536
	goto cf
jS:
	*(*int32)(unsafe.Add(a, uint32(w)+1100)) = 0
	fJ = w + 1104
	GY = *(*int32)(unsafe.Add(a, uint32(w)+1104))
	if fJ == GY {
		goto kf
	}
kg:
	*(*int64)(unsafe.Add(a, uint32(w)+1120)) = -523986010112
	fL = w + 1128
	GZ = *(*int32)(unsafe.Add(a, uint32(w)+1128))
	if fL == GZ {
		goto kh
	}
ki:
	*(*int32)(unsafe.Add(a, uint32(w)+1140)) = 0
	goto jT
kf:
	*(*int64)(unsafe.Add(a, uint32(w)+1120)) = -523986010112
	fK = *(*int32)(unsafe.Add(a, uint32(w)+112))
	*(*int32)(unsafe.Add(a, uint32(w)+1104)) = fK + 3936
	nL = *(*int32)(unsafe.Add(a, uint32(fK)+3940))
	*(*int32)(unsafe.Add(a, uint32(w)+1108)) = nL
	*(*int32)(unsafe.Add(a, uint32(nL))) = fJ
	*(*int32)(unsafe.Add(a, uint32(fK)+3940)) = fJ
	goto kg
kh:
	*(*int32)(unsafe.Add(a, uint32(w)+1140)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(w)+112))
	*(*int32)(unsafe.Add(a, uint32(w)+1128)) = fM + 3816
	nM = *(*int32)(unsafe.Add(a, uint32(fM)+3820))
	*(*int32)(unsafe.Add(a, uint32(w)+1132)) = nM
	*(*int32)(unsafe.Add(a, uint32(nM))) = fL
	*(*int32)(unsafe.Add(a, uint32(fM)+3820)) = fL
	goto ki
ch:
	m.StepsLeft = b - 1
	Fn1062(m, nO)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	Hb = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+88))
	Hd = *(*int32)(unsafe.Add(a, uint32(j)))
	He = *(*int32)(unsafe.Add(a, uint32(Hd)))
	Hf = *(*int32)(unsafe.Add(a, uint32(He)))
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+4))
	if Hc == Hg {
		goto kj
	}
	nR = 0
kk:
	fO = nR
	goto ck
kj:
	nR = 65536
	goto kk
V:
	fQ = fP & 4194304
	if fQ != 0 {
		goto kl
	}
	fR = 1
km:
	nT = int32(uint32(fP)>>13) & 256
	if fN == 0 {
		goto kn
	}
ko:
	nW = 0
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if Ho == nW {
		goto kp
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)))
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+12))
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs-4)))
	nX = Ht
kq:
	if 375 < uint32(nX) {
		cJ = nW
		goto x
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Hu + fS
	Hv = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Hv + fS
	fT = int32(uint32(fP)>>21) & fS
	if fQ == 0 {
		goto kr
	}
	HT = fT | 2
	fX = l0 + 16
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	HU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n5 == HU {
		goto ks
	}
	n6 = n5
kt:
	HX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	HY = 107
	*(*uint8)(unsafe.Add(a, uint32(n6+HX))) = uint8(HY)
	HZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n7 = HZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n7
	fY = n7
ku:
	H2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H2 == fY {
		goto kv
	}
	n8 = fY
kw:
	H5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H6 = 0
	*(*uint8)(unsafe.Add(a, uint32(n8+H5))) = uint8(H6)
	H7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H7 + 1
kx:
	H9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H9 + n9
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fZ + n9
	m.StepsLeft = b - 1
	Fn4706(m, l0, fZ)
	a = m.M
	b = m.StepsLeft
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ia = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oa == Ia {
		goto ky
	}
	ob = oa
kz:
	Id = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ob+Id))) = uint8(HT)
	Ie = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ie + 1
kA:
	K = fZ
kB:
	O = l0 + 16
	oc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ig = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oc == Ig {
		goto kC
	}
	od = oc
kD:
	Ij = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ik = 0
	*(*uint8)(unsafe.Add(a, uint32(od+Ij))) = uint8(Ik)
	Il = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oe = Il + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oe
	f0 = oe
kE:
	Io = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Io == f0 {
		goto kF
	}
	of = f0
kG:
	Ir = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Is = 0
	*(*uint8)(unsafe.Add(a, uint32(of+Ir))) = uint8(Is)
	It = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = It + 1
kH:
	ab = fO | (fR | nT)
	Iv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Iv + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	if fQ != 0 {
		goto c
	}
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	if Iw&1 == 0 {
		goto c
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	p0 = *(*int64)(unsafe.Add(a, uint32(Ix)))
	if p0&-4294967296 != -498216206336 {
		goto c
	}
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if Iy != 0 {
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	og = *(*int32)(unsafe.Add(a, uint32(f1+16)))
	if og&224|base.B2i32(og&7 == 6) != 0 {
		goto c
	}
	p1 = int64(*(*uint32)(unsafe.Add(a, uint32(f1+32))))
	if p1 == 0 {
		goto c
	}
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	Iz = *(*int32)(unsafe.Add(a, uint32(oh)+88))
	IA = *(*int32)(unsafe.Add(a, uint32(f1)))
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	IC = *(*int32)(unsafe.Add(a, uint32(IB)+4))
	if Iz != IC {
		goto c
	}
	f2 = base.I32_wrap_i64(p1)
	ID = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	if ID&15 != 2 {
		goto c
	}
	oi = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p0))))
	IE = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = *(*int32)(unsafe.Add(a, uint32(IE)))
	IF = int32(*(*uint8)(unsafe.Add(a, uint32(oj)+4)))
	if IF&16 == 0 {
		goto c
	}
	IG = *(*int32)(unsafe.Add(a, uint32(oi)+4))
	if IG&2000 == 16 {
		goto c
	}
	IH = int32(*(*uint16)(unsafe.Add(a, uint32(f2)+4)))
	II = int32(*(*uint16)(unsafe.Add(a, uint32(f2)+6)))
	IJ = *(*int32)(unsafe.Add(a, uint32(oh)+112))
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+344))
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	m.StepsLeft = b - 1
	IM = m.T0[IL].(func(*base.Module, int32, int32, int32) int32)(m, oj, IH, II)
	a = m.M
	b = m.StepsLeft
	if IM == 0 {
		goto c
	}
	IN = *(*int32)(unsafe.Add(a, uint32(j)))
	IO = *(*int32)(unsafe.Add(a, uint32(IN+32)))
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(IO)+9)))
	if IP<<8 != 3072 {
		gd = 0
		goto ax
	}
	IQ = m.G0
	ok = IQ - 16
	m.G0 = ok
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+16))
	ol = *(*int32)(unsafe.Add(a, uint32(f4)+92))
	if ol == 0 {
		goto kI
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(f4)))
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)))
	aG = I0
K:
	oo = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if oo&3 != 0 {
		goto kJ
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(oo)+24))
	op = base.B2i32(I1 != 0)
kK:
	if op|ol == 0 {
		goto kL
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f3)+60))
	oq = f8 & 3
	if 2 <= uint32(oq) {
		goto kM
	}
	ga = f8 & -4
	I6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ga)))))
	if I6&1 != 0 {
		goto kN
	}
	cB = ga
kO:
	I8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)))))
	if I8&1 != 0 {
		goto kP
	}
	or = cB
kQ:
	Ja = *(*int32)(unsafe.Add(a, uint32(or+32)))
	gb = Ja
ay:
	Jb = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	os = *(*int32)(unsafe.Add(a, uint32(gb)+52))
	if os != 0 {
		goto kR
	}
	ot = 0
kS:
	m.StepsLeft = b - 1
	Jd = Fn4983(m, f4, aG, Jb-ot)
	a = m.M
	b = m.StepsLeft
	gc = Jd
kT:
	m.G0 = ok + 16
	if gc != 0 {
		gd = gc
		goto ax
	}
	cJ = 0
	goto x
kl:
	fR = 2
	goto km
az:
	cJ = 1
	goto x
kn:
	nU = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(nU)
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = j
	Hj = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = Hj
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(nV)
	N4 = *(*int64)(unsafe.Add(a, uint32(l0)+320))
	*(*int64)(unsafe.Add(a, uint32(p)+44)) = base.I64_rotl(N4, int64(32))
	if nV == nU {
		goto kU
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = Hk
kV:
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = fR | nT | fO
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = 25428056
	Hl = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+76)) = uint16(Hl)
	Hm = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = Hm
	m.StepsLeft = b - 1
	Hn = Fn4765(m, p+16)
	a = m.M
	b = m.StepsLeft
	if Hn != 0 {
		goto az
	}
	goto ko
kU:
	N5 = *(*int64)(unsafe.Add(a, uint32(l0)+328))
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = N5
	goto kV
kp:
	Hp = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	nX = Hp
	goto kq
kr:
	Hw = fT + 1
	fU = l0 + 16
	nY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Hx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nY == Hx {
		goto kW
	}
	nZ = nY
kX:
	HA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	HB = 108
	*(*uint8)(unsafe.Add(a, uint32(nZ+HA))) = uint8(HB)
	HC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n0 = HC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n0
	fV = n0
kY:
	HF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if HF == fV {
		goto kZ
	}
	n1 = fV
k0:
	HI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	HJ = 0
	*(*uint8)(unsafe.Add(a, uint32(n1+HI))) = uint8(HJ)
	HK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = HK + 1
k1:
	HM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = HM + n2
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = fW + n2
	m.StepsLeft = b - 1
	Fn4706(m, l0, fW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	HN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n3 == HN {
		goto k2
	}
	n4 = n3
k3:
	HQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(n4+HQ))) = uint8(Hw)
	HR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = HR + 1
k4:
	K = fW
	goto kB
k5:
	HD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(HD)
	HE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fV = HE
	goto kY
kW:
	m.StepsLeft = b - 1
	Hy = Fn1773(m, fU, 1)
	a = m.M
	b = m.StepsLeft
	if Hy == 0 {
		goto k5
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nZ = Hz
	goto kX
k6:
	HL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(HL)
	goto k1
kZ:
	m.StepsLeft = b - 1
	HG = Fn1773(m, fU, 1)
	a = m.M
	b = m.StepsLeft
	if HG == 0 {
		goto k6
	}
	HH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n1 = HH
	goto k0
k7:
	HS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(HS)
	goto k4
k2:
	m.StepsLeft = b - 1
	HO = Fn1773(m, fU, 1)
	a = m.M
	b = m.StepsLeft
	if HO == 0 {
		goto k7
	}
	HP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n4 = HP
	goto k3
k8:
	H0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H0)
	H1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fY = H1
	goto ku
ks:
	m.StepsLeft = b - 1
	HV = Fn1773(m, fX, 1)
	a = m.M
	b = m.StepsLeft
	if HV == 0 {
		goto k8
	}
	HW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n6 = HW
	goto kt
k9:
	H8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H8)
	goto kx
kv:
	m.StepsLeft = b - 1
	H3 = Fn1773(m, fX, 1)
	a = m.M
	b = m.StepsLeft
	if H3 == 0 {
		goto k9
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n8 = H4
	goto kw
la:
	If = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(If)
	goto kA
ky:
	m.StepsLeft = b - 1
	Ib = Fn1773(m, fX, 1)
	a = m.M
	b = m.StepsLeft
	if Ib == 0 {
		goto la
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ob = Ic
	goto kz
lb:
	Im = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Im)
	In = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f0 = In
	goto kE
kC:
	m.StepsLeft = b - 1
	Ih = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Ih == 0 {
		goto lb
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	od = Ii
	goto kD
lc:
	Iu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Iu)
	goto kH
kF:
	m.StepsLeft = b - 1
	Ip = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Ip == 0 {
		goto lc
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	of = Iq
	goto kG
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = cI
	goto az
c:
	if fN == 0 {
		goto ld
	}
	m.StepsLeft = b - 1
	Fn11171(m, l0, K, 13, 25)
	a = m.M
	b = m.StepsLeft
	po = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Mf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if po == Mf {
		goto le
	}
	pp = po
lf:
	Mi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Mj = 94
	*(*uint8)(unsafe.Add(a, uint32(pp+Mi))) = uint8(Mj)
	Mk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pq = Mk + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pq
	gs = pq
lg:
	Mn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Mn == gs {
		goto lh
	}
	pr = gs
li:
	Mq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Mr = 0
	*(*uint8)(unsafe.Add(a, uint32(pr+Mq))) = uint8(Mr)
	Ms = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ms + 1
lj:
	Mu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Mu + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 251 <= uint32(nS&255) {
		goto lk
	}
	if cG == ps {
		goto ll
	}
	pw = cG
lm:
	ML = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	MM = 97
	*(*uint8)(unsafe.Add(a, uint32(pw+ML))) = uint8(MM)
	MN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	px = MN + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = px
	gu = px
ln:
	MQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if MQ == gu {
		goto lo
	}
	py = gu
lp:
	MT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	MU = 0
	*(*uint8)(unsafe.Add(a, uint32(py+MT))) = uint8(MU)
	MV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = MV + 1
L:
	MX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = MX + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	pA = 5
	if uint32(pA) <= uint32(pz) {
		goto lq
	}
	pB = pz
lr:
	MY = 0
	bg = l0 + 16
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	MZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pC == MZ {
		goto ls
	}
	pD = pC
lt:
	M2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	M3 = 252
	*(*uint8)(unsafe.Add(a, uint32(pD+M2))) = uint8(M3)
	M4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pE = M4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pE
	gv = pE
lu:
	M7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if M7 == gv {
		goto lv
	}
	pF = gv
lw:
	Na = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Nb = 0
	*(*uint8)(unsafe.Add(a, uint32(pF+Na))) = uint8(Nb)
	Nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Nc + 1
lx:
	Ne = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Ne + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(p+4)))
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Nf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pG == Nf {
		goto ly
	}
	pH = pG
lz:
	Ni = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Nj = int32(uint32(cH)>>17)&32640 | (int32(uint32(cH)>>10)&4194240 | (int32(uint32(cH)>>3)&536870880 | cH))
	*(*uint8)(unsafe.Add(a, uint32(pH+Ni))) = uint8(Nj)
	Nk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Nk + 1
lA:
	m.StepsLeft = b - 1
	Fn4709(m, bg, pB)
	a = m.M
	b = m.StepsLeft
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Nm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pI == Nm {
		goto lB
	}
	pJ = pI
lC:
	Np = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(pJ+Np))) = uint8(MY)
	Nq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Nq + 1
lD:
	cI = 8499910
	goto t
ax:
	ge = l0 + 16
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Je = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ou == Je {
		goto lE
	}
	ov = ou
lF:
	Jh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ji = 108
	*(*uint8)(unsafe.Add(a, uint32(ov+Jh))) = uint8(Ji)
	Jj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ow = Jj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ow
	gf = ow
lG:
	Jm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Jm == gf {
		goto lH
	}
	ox = gf
lI:
	Jp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Jq = 0
	*(*uint8)(unsafe.Add(a, uint32(ox+Jp))) = uint8(Jq)
	Jr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Jr + 1
lJ:
	Jt = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	oy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Jt + oy
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aH + oy
	m.StepsLeft = b - 1
	Fn4706(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ju = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oz == Ju {
		goto lK
	}
	oA = oz
lL:
	Jx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(oA+Jx))) = uint8(fT)
	Jy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Jy + 1
lM:
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	JA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oB == JA {
		goto lN
	}
	oC = oB
lO:
	JD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	JE = 0
	*(*uint8)(unsafe.Add(a, uint32(oC+JD))) = uint8(JE)
	JF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oD = JF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oD
	gg = oD
lP:
	JI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if JI == gg {
		goto lQ
	}
	oE = gg
lR:
	JL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	JM = 0
	*(*uint8)(unsafe.Add(a, uint32(oE+JL))) = uint8(JM)
	JN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = JN + 1
lS:
	JP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = JP + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	JQ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)))
	JS = *(*int32)(unsafe.Add(a, uint32(JR)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, aH, JS, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	oF = *(*int32)(unsafe.Add(a, uint32(j)))
	JT = *(*int32)(unsafe.Add(a, uint32(oF+16)))
	m.StepsLeft = b - 1
	Fn11176(m, l0, K, oF, JT, 6, 58)
	a = m.M
	b = m.StepsLeft
	oG = 5
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(oG) <= uint32(oH) {
		goto lT
	}
	W = oH
lU:
	if gd != 0 {
		goto lV
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	n = l0 + 16
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	KL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oW == KL {
		goto lW
	}
	oX = oW
lX:
	KO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	KP = 253
	*(*uint8)(unsafe.Add(a, uint32(oX+KO))) = uint8(KP)
	KQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oY = KQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oY
	gl = oY
lY:
	KT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if KT == gl {
		goto lZ
	}
	oZ = gl
l0:
	KW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	KX = 0
	*(*uint8)(unsafe.Add(a, uint32(oZ+KW))) = uint8(KX)
	KY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = KY + 1
l1:
	K0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = K0 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(p+8)))
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o0 == K1 {
		goto l2
	}
	o1 = o0
l3:
	K4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K5 = int32(uint32(cD)>>17)&32640 | (int32(uint32(cD)>>10)&4194240 | (int32(uint32(cD)>>3)&536870880 | cD))
	*(*uint8)(unsafe.Add(a, uint32(o1+K4))) = uint8(K5)
	K6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K6 + 1
l4:
	o2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	K8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o2 == K8 {
		goto l5
	}
	o3 = o2
l6:
	Lb = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*uint8)(unsafe.Add(a, uint32(o3+Lb))) = uint8(W)
	Lc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o4 = Lc + 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o4
	gm = o4
l7:
	Lf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if Lf == gm {
		goto l8
	}
	o5 = gm
l9:
	Li = *(*int32)(unsafe.Add(a, uint32(n)))
	Lj = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(o5+Li))) = uint8(Lj)
	Lk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o6 = Lk + 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o6
	gn = o6
ma:
	Ln = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if Ln == gn {
		goto mb
	}
	o7 = gn
mc:
	Lq = *(*int32)(unsafe.Add(a, uint32(n)))
	Lr = int32(uint32(W) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(o7+Lq))) = uint8(Lr)
	Ls = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o8 = Ls + 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o8
	gp = o8
md:
	Lv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if Lv == gp {
		goto me
	}
	o9 = gp
mf:
	Ly = *(*int32)(unsafe.Add(a, uint32(n)))
	Lz = int32(uint32(W) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o9+Ly))) = uint8(Lz)
	LA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = LA + 1
mg:
	cI = 8556193
	goto t
kI:
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+60))
	om = f5 & 3
	if 2 <= uint32(om) {
		goto mh
	}
	f7 = f5 & -4
	IU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f7)))))
	if IU&1 != 0 {
		goto mi
	}
	cA = f7
mj:
	IW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cA)))))
	if IW&1 != 0 {
		goto mk
	}
	on = cA
ml:
	IY = *(*int32)(unsafe.Add(a, uint32(on+32)))
	aG = IY
	goto K
mm:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
mh:
	if om == 3 {
		goto mm
	}
	f6 = f5 & -4
	IR = 0
	IS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f6)))))
	if IS&1 == IR {
		aG = f6
		goto K
	}
	IT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f6)))))
	aG = IT & -8
	goto K
mi:
	IV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f7)))))
	cA = IV & -8
	goto mj
mk:
	IX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cA)))))
	on = IX & -8
	goto ml
mn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
kJ:
	op = 0
	goto kK
kL:
	I2 = *(*int32)(unsafe.Add(a, uint32(aG&-1048576)+32))
	gc = I2 + 1400
	goto kT
kM:
	if oq == 3 {
		goto mn
	}
	f9 = f8 & -4
	I3 = 0
	I4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f9)))))
	if I4&1 == I3 {
		gb = f9
		goto ay
	}
	I5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f9)))))
	gb = I5 & -8
	goto ay
kN:
	I7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ga)))))
	cB = I7 & -8
	goto kO
kP:
	I9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)))))
	or = I9 & -8
	goto kQ
kR:
	Jc = *(*int32)(unsafe.Add(a, uint32(os)+8))
	ot = Jc + 33
	goto kS
mo:
	Jk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Jk)
	Jl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gf = Jl
	goto lG
lE:
	m.StepsLeft = b - 1
	Jf = Fn1773(m, ge, 1)
	a = m.M
	b = m.StepsLeft
	if Jf == 0 {
		goto mo
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ov = Jg
	goto lF
mp:
	Js = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Js)
	goto lJ
lH:
	m.StepsLeft = b - 1
	Jn = Fn1773(m, ge, 1)
	a = m.M
	b = m.StepsLeft
	if Jn == 0 {
		goto mp
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ox = Jo
	goto lI
mq:
	Jz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Jz)
	goto lM
lK:
	m.StepsLeft = b - 1
	Jv = Fn1773(m, ge, 1)
	a = m.M
	b = m.StepsLeft
	if Jv == 0 {
		goto mq
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oA = Jw
	goto lL
mr:
	JG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(JG)
	JH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gg = JH
	goto lP
lN:
	m.StepsLeft = b - 1
	JB = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if JB == 0 {
		goto mr
	}
	JC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oC = JC
	goto lO
ms:
	JO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(JO)
	goto lS
lQ:
	m.StepsLeft = b - 1
	JJ = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if JJ == 0 {
		goto ms
	}
	JK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oE = JK
	goto lR
lT:
	W = oG
	goto lU
lV:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	l = l0 + 16
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	JU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oI == JU {
		goto mt
	}
	oJ = oI
mu:
	JX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	JY = 254
	*(*uint8)(unsafe.Add(a, uint32(oJ+JX))) = uint8(JY)
	JZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oK = JZ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oK
	gh = oK
mv:
	J2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J2 == gh {
		goto mw
	}
	oL = gh
mx:
	J5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J6 = 0
	*(*uint8)(unsafe.Add(a, uint32(oL+J5))) = uint8(J6)
	J7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J7 + 1
my:
	J9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J9 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(p+12)))
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Ka = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oM == Ka {
		goto mz
	}
	oN = oM
mA:
	Kd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Ke = int32(uint32(cC)>>17)&32640 | (int32(uint32(cC)>>10)&4194240 | (int32(uint32(cC)>>3)&536870880 | cC))
	*(*uint8)(unsafe.Add(a, uint32(oN+Kd))) = uint8(Ke)
	Kf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Kf + 1
mB:
	oO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Kh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if oO == Kh {
		goto mC
	}
	oP = oO
mD:
	Kk = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*uint8)(unsafe.Add(a, uint32(oP+Kk))) = uint8(W)
	Kl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oQ = Kl + 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = oQ
	gi = oQ
mE:
	Ko = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Ko == gi {
		goto mF
	}
	oR = gi
mG:
	Kr = *(*int32)(unsafe.Add(a, uint32(l)))
	Ks = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(oR+Kr))) = uint8(Ks)
	Kt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oS = Kt + 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = oS
	gj = oS
mH:
	Kw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Kw == gj {
		goto mI
	}
	oT = gj
mJ:
	Kz = *(*int32)(unsafe.Add(a, uint32(l)))
	KA = int32(uint32(W) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(oT+Kz))) = uint8(KA)
	KB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oU = KB + 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = oU
	gk = oU
mK:
	KE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if KE == gk {
		goto mL
	}
	oV = gk
mM:
	KH = *(*int32)(unsafe.Add(a, uint32(l)))
	KI = int32(uint32(W) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(oV+KH))) = uint8(KI)
	KJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = KJ + 1
mN:
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(gd), 12)
	a = m.M
	b = m.StepsLeft
	cI = 8556193
	goto t
mO:
	J0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J0)
	J1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gh = J1
	goto mv
mt:
	m.StepsLeft = b - 1
	JV = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if JV == 0 {
		goto mO
	}
	JW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oJ = JW
	goto mu
mP:
	J8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J8)
	goto my
mw:
	m.StepsLeft = b - 1
	J3 = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if J3 == 0 {
		goto mP
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oL = J4
	goto mx
mQ:
	Kg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Kg)
	goto mB
mz:
	m.StepsLeft = b - 1
	Kb = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Kb == 0 {
		goto mQ
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oN = Kc
	goto mA
mR:
	Km = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(Km)
	Kn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gi = Kn
	goto mE
mC:
	m.StepsLeft = b - 1
	Ki = Fn1773(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if Ki == 0 {
		goto mR
	}
	Kj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oP = Kj
	goto mD
mS:
	Ku = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(Ku)
	Kv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gj = Kv
	goto mH
mF:
	m.StepsLeft = b - 1
	Kp = Fn1773(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if Kp == 0 {
		goto mS
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oR = Kq
	goto mG
mT:
	KC = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(KC)
	KD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gk = KD
	goto mK
mI:
	m.StepsLeft = b - 1
	Kx = Fn1773(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if Kx == 0 {
		goto mT
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oT = Ky
	goto mJ
mU:
	KK = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+44)) = uint8(KK)
	goto mN
mL:
	m.StepsLeft = b - 1
	KF = Fn1773(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if KF == 0 {
		goto mU
	}
	KG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oV = KG
	goto mM
mV:
	KR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(KR)
	KS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gl = KS
	goto lY
lW:
	m.StepsLeft = b - 1
	KM = Fn11088(m, n, 1, 64)
	a = m.M
	b = m.StepsLeft
	if KM == 0 {
		goto mV
	}
	KN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oX = KN
	goto lX
mW:
	KZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(KZ)
	goto l1
lZ:
	m.StepsLeft = b - 1
	KU = Fn11088(m, n, 1, 64)
	a = m.M
	b = m.StepsLeft
	if KU == 0 {
		goto mW
	}
	KV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oZ = KV
	goto l0
mX:
	K7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(K7)
	goto l4
l2:
	m.StepsLeft = b - 1
	K2 = Fn11088(m, n, 1, 64)
	a = m.M
	b = m.StepsLeft
	if K2 == 0 {
		goto mX
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o1 = K3
	goto l3
mY:
	Ld = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+44)) = uint8(Ld)
	Le = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gm = Le
	goto l7
l5:
	m.StepsLeft = b - 1
	K9 = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if K9 == 0 {
		goto mY
	}
	La = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o3 = La
	goto l6
mZ:
	Ll = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+44)) = uint8(Ll)
	Lm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gn = Lm
	goto ma
l8:
	m.StepsLeft = b - 1
	Lg = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if Lg == 0 {
		goto mZ
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o5 = Lh
	goto l9
m0:
	Lt = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+44)) = uint8(Lt)
	Lu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gp = Lu
	goto md
mb:
	m.StepsLeft = b - 1
	Lo = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if Lo == 0 {
		goto m0
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o7 = Lp
	goto mc
m1:
	LB = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+44)) = uint8(LB)
	goto mg
me:
	m.StepsLeft = b - 1
	Lw = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if Lw == 0 {
		goto m1
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o9 = Lx
	goto mf
ld:
	pa = *(*int32)(unsafe.Add(a, uint32(j)))
	LC = *(*int32)(unsafe.Add(a, uint32(pa+16)))
	m.StepsLeft = b - 1
	Fn11176(m, l0, K, pa, LC, 6, 58)
	a = m.M
	b = m.StepsLeft
	pb = 5
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(pb) <= uint32(pc) {
		goto m2
	}
	pd = pc
m3:
	gq = 0
	LD = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(LD))))
	if LE != 121 {
		cE = gq
		goto M
	}
	pe = *(*int32)(unsafe.Add(a, uint32(j)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe+16)))
	if pf&224|base.B2i32(pf&7 == 6) != 0 {
		cE = gq
		goto M
	}
	p2 = int64(*(*uint32)(unsafe.Add(a, uint32(pe+32))))
	if p2 == 0 {
		cE = gq
		goto M
	}
	LF = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p2))+8))
	cE = base.B2i32(LF&15 == 6)
M:
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	bf = l0 + 16
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	LG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pg == LG {
		goto m4
	}
	ph = pg
m5:
	LJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	LK = 252
	*(*uint8)(unsafe.Add(a, uint32(ph+LJ))) = uint8(LK)
	LL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pi = LL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pi
	gr = pi
m6:
	LO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if LO == gr {
		goto m7
	}
	pj = gr
m8:
	LR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	LS = 0
	*(*uint8)(unsafe.Add(a, uint32(pj+LR))) = uint8(LS)
	LT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = LT + 1
m9:
	LV = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = LV + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	LW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pk == LW {
		goto na
	}
	pl = pk
nb:
	LZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L0 = int32(uint32(cF)>>17)&32640 | (int32(uint32(cF)>>10)&4194240 | (int32(uint32(cF)>>3)&536870880 | cF))
	*(*uint8)(unsafe.Add(a, uint32(pl+LZ))) = uint8(L0)
	L3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L3 + 1
nc:
	m.StepsLeft = b - 1
	Fn4709(m, bf, pd)
	a = m.M
	b = m.StepsLeft
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if pm == L7 {
		goto nd
	}
	pn = pm
ne:
	Mc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(pn+Mc))) = uint8(cE)
	Md = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Md + 1
nf:
	cI = 8500003
	goto t
m2:
	pd = pb
	goto m3
ng:
	LM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(LM)
	LN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gr = LN
	goto m6
m4:
	m.StepsLeft = b - 1
	LH = Fn1773(m, bf, 1)
	a = m.M
	b = m.StepsLeft
	if LH == 0 {
		goto ng
	}
	LI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ph = LI
	goto m5
nh:
	LU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(LU)
	goto m9
m7:
	m.StepsLeft = b - 1
	LP = Fn1773(m, bf, 1)
	a = m.M
	b = m.StepsLeft
	if LP == 0 {
		goto nh
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pj = LQ
	goto m8
ni:
	L4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(L4)
	goto nc
na:
	m.StepsLeft = b - 1
	LX = Fn1773(m, bf, 1)
	a = m.M
	b = m.StepsLeft
	if LX == 0 {
		goto ni
	}
	LY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pl = LY
	goto nb
nj:
	Me = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Me)
	goto nf
nd:
	m.StepsLeft = b - 1
	Ma = Fn1773(m, bf, 1)
	a = m.M
	b = m.StepsLeft
	if Ma == 0 {
		goto nj
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pn = Mb
	goto ne
nk:
	Ml = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Ml)
	Mm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gs = Mm
	goto lg
le:
	m.StepsLeft = b - 1
	Mg = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Mg == 0 {
		goto nk
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pp = Mh
	goto lf
nl:
	Mt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Mt)
	goto lj
lh:
	m.StepsLeft = b - 1
	Mo = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Mo == 0 {
		goto nl
	}
	Mp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pr = Mp
	goto li
lk:
	if cG == ps {
		goto nm
	}
	pt = cG
nn:
	Mx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	My = 96
	*(*uint8)(unsafe.Add(a, uint32(pt+Mx))) = uint8(My)
	Mz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pu = Mz + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pu
	gt = pu
no:
	MC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if MC == gt {
		goto np
	}
	pv = gt
nq:
	MF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	MG = 0
	*(*uint8)(unsafe.Add(a, uint32(pv+MF))) = uint8(MG)
	MH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = MH + 1
	goto L
nr:
	MA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(MA)
	MB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gt = MB
	goto no
nm:
	m.StepsLeft = b - 1
	Mv = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Mv == 0 {
		goto nr
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pt = Mw
	goto nn
ns:
	MI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(MI)
	goto L
np:
	m.StepsLeft = b - 1
	MD = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if MD == 0 {
		goto ns
	}
	ME = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pv = ME
	goto nq
nt:
	MO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(MO)
	MP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gu = MP
	goto ln
ll:
	m.StepsLeft = b - 1
	MJ = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if MJ == 0 {
		goto nt
	}
	MK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pw = MK
	goto lm
nu:
	MW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(MW)
	goto L
lo:
	m.StepsLeft = b - 1
	MR = Fn11088(m, O, 1, 64)
	a = m.M
	b = m.StepsLeft
	if MR == 0 {
		goto nu
	}
	MS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	py = MS
	goto lp
lq:
	pB = pA
	goto lr
nv:
	M5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(M5)
	M6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gv = M6
	goto lu
ls:
	m.StepsLeft = b - 1
	M0 = Fn1773(m, bg, 1)
	a = m.M
	b = m.StepsLeft
	if M0 == 0 {
		goto nv
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pD = M1
	goto lt
nw:
	Nd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Nd)
	goto lx
lv:
	m.StepsLeft = b - 1
	M8 = Fn1773(m, bg, 1)
	a = m.M
	b = m.StepsLeft
	if M8 == 0 {
		goto nw
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pF = M9
	goto lw
nx:
	Nl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Nl)
	goto lA
ly:
	m.StepsLeft = b - 1
	Ng = Fn1773(m, bg, 1)
	a = m.M
	b = m.StepsLeft
	if Ng == 0 {
		goto nx
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pH = Nh
	goto lz
ny:
	Nr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Nr)
	goto lD
lB:
	m.StepsLeft = b - 1
	Nn = Fn1773(m, bg, 1)
	a = m.M
	b = m.StepsLeft
	if Nn == 0 {
		goto ny
	}
	No = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pJ = No
	goto lC
}
func Fn6009(m *base.Module, l0 int32, l1 int32) int32 {
	var Ap uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, Aq, hE, hF, Ar, As, nc, nd, ne, L, a5, hG, nf, hH, ng int32
	var hI, nh, ni, nj, ar, nk, nl, ck, nm, nn, At, Au, Av, no, Aw, Ax int32
	var Ay, Az, np, hJ, AA, cl, nq, nr, dN, ns, dO, hK, nt, nu, hL, AB int32
	var nv, nw, nx, ny, dP, hM, hN, AC, nz, nA, nB, nC, cm, hO, AD, AE int32
	var AF, nD, nE, nF, nG, hP, hQ, nH, nI, nJ, hR, hS, hT, hU, hV, AG int32
	var nK, nL, nM, nN, as, nO, nP, cn, nQ, nR, AH, AI, AJ, nS, AK, AL int32
	var AM, AN, nT, hW, AO, co, nU, nV, dQ, nW, dR, hX, nX, nY, hY, AP int32
	var nZ, n0, n1, n2, dS, hZ, h0, AQ, n3, n4, n5, n6, cp, h1, AR, AS int32
	var h2, AT, aZ, h3, AU, AV, a0, h4, AW, dT, h5, n7, AX, AY, ac, dU int32
	var dV, n8, AZ, cq, n9, dW, A0, h6, h7, oa, cr, ob, dX, A1, A2, dY int32
	var A3, A4, A5, oc, A6, h8, dZ, A7, A8, cs, od, A9, oe, d0, ct, h9 int32
	var of, Ba, og, oh, Bb, ia, oi, oj, Bc, ok, ol, ib, ic, om, id, on int32
	var oo, op, ie, oq, or, os, ig, ot, ih, ii, ou, Bd, Be, ov, Bf, Bg int32
	var ow, ox, oy, ij, ik, oz, il, oA, oB, oC, im, oD, oE, oF, in, oG int32
	var io, ip, oH, Bh, a6, bu, bv, a7, bw, Bi, Bj, oI, Bk, Bl, cu, Bm int32
	var i, Bn, oJ, d1, Bo, f, d2, Bp, d3, iq, Bq, Br, ir, is, Bs, Bt int32
	var it, oK, oL, bx, d4, d5, oM, Bu, Bv, Bw, oN, oO, oP, Bx, oQ, By int32
	var Bz, oR, BA, BB, oS, d6, d7, iu, BC, BD, d8, d9, oT, BE, by, ea int32
	var oU, eb, oV, iv, ec, BF, BG, BH, oW, oX, oY, BI, oZ, BJ, BK, o0 int32
	var BL, BM, o1, cv, o2, BN, BO, ed, BP, iw, o3, o4, a1, BQ, BR, o5 int32
	var ee, BS, o6, BT, BU, BV, o7, BW, BX, ix, ef, iy, o8, BY, BZ, o9 int32
	var B0, B1, B2, pa, B3, B4, pb, pc, B5, iz, B6, B7, pd, B8, B9, pe int32
	var Ca, eg, Cb, eh, Cc, Cd, ei, pf, iA, pg, iB, iC, Ce, Cf, ph, Cg int32
	var pi, Ch, Ci, pj, Cj, Ck, pk, iD, pl, ej, pm, Cl, A, pn, Cm, iE int32
	var iF, po, pp, bz, iG, Cn, Co, iH, ek, pq, Cp, el, pr, em, ps, en int32
	var iI, pt, Cq, Cr, iJ, Cs, pu, Ct, Cu, pv, Cv, pw, px, Cw, Cx, py int32
	var Cy, Cz, pz, pA, CA, CB, CC, ad, eo, ep, pB, CD, cw, pC, eq, CE int32
	var iK, iL, pD, cx, pE, er, CF, CG, es, CH, CI, CJ, pF, CK, iM, et int32
	var CL, CM, bA, pG, CN, pH, CO, CP, CQ, ae, eu, ev, pI, CR, cy, pJ int32
	var ew, CS, iN, iO, pK, cz, pL, ex, CT, CU, ey, CV, CW, CX, pM, CY int32
	var iP, ez, CZ, C0, bB, pN, C1, pO, C2, aC, iQ, C3, iR, C4, C5, C6 int32
	var a8, C7, C8, eA, iS, pP, C9, pQ, Da, Db, a9, Dc, Dd, eB, iT, pR int32
	var De, pS, Df, iU, Dg, Dh, iV, Di, Dj, Dk, Dl, Dm, pT, Dn, Do, iW int32
	var Dp, Dq, Dr, Ds, Dt, ba, Du, Dv, eC, iX, pU, Dw, pV, Dx, pW, Dy int32
	var Dz, bC, DA, at, iY, DB, DC, DD, pX, DE, DF, DG, DH, DI, iZ, eD int32
	var cA, pY, cB, eE, DJ, i0, DK, DL, DM, DN, DO, DP, DQ, DR, DS, DT int32
	var z, pZ, bD, p0, DU, DV, p1, i1, i2, i3, p2, DW, DX, DY, DZ, D0 int32
	var D1, D2, D3, cC, D4, D5, bb, D6, D7, eF, i4, p3, D8, p4, D9, Ea int32
	var Eb, p5, Ec, Ed, i5, i6, cD, Ee, Ef, i7, p6, p7, cE, Eg, Eh, i8 int32
	var p8, Ei, bE, p9, Ej, Ek, El, Em, En, Eo, au, i9, Ep, qa, Eq, qb int32
	var ja, Er, Es, qc, qd, Et, Eu, qe, Ev, qf, qg, Ew, Ex, qh, Ey, eG int32
	var qi, Ez, EA, qj, EB, EC, qk, jb, cF, ED, EE, ql, qm, qn, EF, y int32
	var EG, qo, EH, EI, EJ, qp, EK, qq, qr, EL, jc, eH, EM, EN, qs, aD int32
	var qt, EO, qu, EP, EQ, ER, ES, ET, EU, O, jd, EV, qv, EW, qw, qx int32
	var EX, EY, qy, qz, EZ, E0, bc, ax, E1, E2, qA, cG, E3, E4, qB, cH int32
	var qC, bd, qD, eI, je, E5, qE, qF, jf, qG, qH, jg, qI, cI, E6, qJ int32
	var E7, E8, E9, jh, qK, Fa, qL, Fb, Fc, Fd, Fe, Ff, af, eJ, eK, qM int32
	var Fg, cJ, qN, eL, Fh, ji, jj, qO, cK, qP, eM, Fi, Fj, eN, Fk, Fl int32
	var Fm, qQ, Fn, jk, eO, Fo, Fp, cL, qR, Fq, qS, jl, jm, Fr, bF, Fs int32
	var Ft, qT, eP, qU, qV, Fu, qW, Fv, Fw, Fx, qX, qY, qZ, Fy, ay, Fz int32
	var FA, jn, eQ, q0, q1, FB, q2, FC, FD, q3, eR, q4, q5, FE, q6, FF int32
	var q7, q8, q9, jo, FG, FH, FI, ra, rb, rc, rd, FJ, eS, FK, FL, be int32
	var FM, FN, jp, jq, FO, jr, FP, FQ, FR, bf, FS, FT, eT, js, re, FU int32
	var rf, FV, FW, bg, FX, FY, eU, jt, rg, FZ, rh, F0, ju, F1, F2, F3 int32
	var l, eV, F4, ri, jv, jw, F5, F6, F7, aE, rj, F8, rk, F9, Ga, Gb int32
	var Gc, Gd, Ge, P, jx, Gf, rl, Gg, rm, rn, Gh, Gi, ro, rp, Gj, Gk int32
	var bh, aF, Gl, Gm, Gn, cM, Go, bG, jy, Gp, Gq, cN, Gr, Gs, rq, Gt int32
	var eW, rr, rs, Gu, rt, Gv, Gw, ru, Gx, Gy, rv, rw, Gz, eX, rx, GA int32
	var ry, GB, GC, GD, bH, GE, rz, GF, GG, rA, rB, rC, GH, GI, rD, eY int32
	var B, eZ, jz, rE, GJ, rF, GK, rG, GL, jA, jB, rH, rI, bI, jC, GM int32
	var GN, jD, e0, rJ, GO, e1, rK, e2, rL, e3, jE, rM, GP, GQ, jF, GR int32
	var rN, GS, GT, rO, rP, rQ, GU, C, rR, GV, jG, jH, rS, rT, bJ, jI int32
	var GW, GX, jJ, e4, rU, GY, e5, rV, e6, rW, e7, jK, rX, GZ, G2, jL int32
	var G3, rY, G4, G5, G6, rZ, G7, r0, r1, G8, G9, r2, Ha, Hb, Hc, Hd int32
	var ag, e8, e9, r3, He, cO, r4, fa, Hf, jM, jN, r5, cP, r6, fb, Hg int32
	var Hh, fc, Hi, Hj, Hk, r7, Hl, jO, fd, Hm, Hn, bK, r8, Ho, r9, Hp int32
	var bL, Hq, Hr, sa, Hs, fe, Ht, Hu, p, ff, Hv, jP, jQ, Hw, Hx, Hy int32
	var aG, sb, Hz, sc, HA, HB, HC, HD, HE, HF, Q, jR, HG, sd, HH, se int32
	var sf, HI, HJ, sg, sh, HK, HL, bi, aH, HM, HN, HO, cQ, HP, bM, jS int32
	var HQ, HR, fg, HS, HT, si, R, HU, sj, cR, sk, HV, sl, HW, HX, sm int32
	var HY, HZ, jT, H0, sn, H1, H2, so, H3, H4, sp, jU, jV, H5, sq, H6 int32
	var H7, H8, bN, H9, sr, Ia, Ib, ss, st, su, Ic, Id, sv, fh, D, fi int32
	var jW, sw, Ie, sx, If, sy, Ig, jX, jY, sz, sA, bO, jZ, Ih, Ii, j0 int32
	var fj, sB, Ij, fk, sC, fl, sD, fm, j1, sE, Ik, Il, j2, Im, sF, In int32
	var Io, sG, sH, sI, Ip, E, sJ, Iq, j3, j4, sK, sL, bP, j5, Ir, Is int32
	var j6, fn, sM, It, fo, sN, fp, sO, fq, j7, sP, Iu, Iv, j8, Iw, sQ int32
	var Ix, Iy, Iz, sR, IA, sS, sT, IB, IC, sU, ID, IE, IF, IG, ah, fr int32
	var fs, sV, IH, cS, sW, ft, II, j9, ka, sX, cT, sY, fu, IJ, IK, fv int32
	var IL, IM, IN, sZ, IO, kb, fw, IP, IQ, bQ, s0, IR, s1, IS, bR, IT int32
	var IU, s2, IV, fx, IW, IX, c, e, IY, s3, ai, IZ, I0, I1, I2, s4 int32
	var fy, s5, s6, s7, I3, I4, I5, I6, s8, s9, I7, I8, I9, Ja, Jb, Jc int32
	var Jd, Je, Jf, Jg, Jh, Ji, kc, Jj, ta, g, tb, Jk, w, aj, fz, Jl int32
	var Jm, Jn, cU, tc, td, bS, fA, Jo, te, Jp, tf, Jq, Jr, tg, Js, th int32
	var kd, ke, kf, ti, tj, tk, tl, Jt, kg, Ju, tm, Jv, Jw, tn, kh, ki int32
	var kj, to, tp, tq, tr, fB, cV, ts, ak, Jx, Jy, Jz, cW, tt, tu, bT int32
	var fC, JA, tv, JB, tw, JC, JD, tx, JE, ty, kk, kl, km, tz, tA, tB int32
	var tC, JF, kn, JG, tD, JH, JI, tE, ko, kp, kq, tF, tG, tH, tI, fD int32
	var cX, tJ, al, JJ, JK, JL, cY, tK, tL, bU, fE, JM, tM, JN, tN, JO int32
	var JP, tO, JQ, tP, kr, ks, kt, tQ, tR, tS, tT, JR, ku, JS, tU, JT int32
	var JU, tV, kv, kw, kx, tW, tX, tY, tZ, fF, cZ, t0, am, JV, JW, JX int32
	var c0, t1, t2, bV, fG, JY, t3, JZ, t4, J0, J1, t5, J2, t6, ky, kz int32
	var kA, t7, t8, t9, ua, J3, kB, J4, ub, J5, J6, uc, kC, kD, kE, ud int32
	var ue, uf, ug, fH, c1, fI, uh, J7, J8, J9, Ka, Kb, kF, ui, fJ, uj int32
	var Kc, Kd, Ke, Kf, Kg, kG, uk, fK, ul, Kh, Ki, Kj, Kk, Kl, kH, um int32
	var kI, fL, Km, Kn, Ko, Kp, Kq, kJ, un, uo, S, N, Kr, Ks, Kt, c2 int32
	var up, uq, Ku, Kv, Kw, Kx, ur, us, Ky, Kz, KA, ut, KB, KC, uu, KD int32
	var x, KE, KF, KG, KH, KI, KJ, KK, KL, uv, KM, uw, KN, KO, KP, KQ int32
	var KR, KS, KT, KU, KV, KW, KX, KY, aI, KZ, K0, kK, ux, uy, uz, K1 int32
	var F, uA, K2, kL, kM, uB, uC, bW, kN, K3, K4, kO, fM, uD, K5, fN int32
	var uE, fO, uF, fP, kP, uG, K6, K7, kQ, K8, uH, K9, La, kR, Lb, Lc int32
	var kS, aJ, uI, Ld, uJ, Le, Lf, Lg, Lh, Li, Lj, T, kT, Lk, uK, Ll int32
	var uL, uM, Lm, Ln, uN, uO, Lo, Lp, bj, aK, Lq, Lr, uP, uQ, Ls, Lt int32
	var Lu, kU, c3, uR, Lv, bX, uS, Lw, Lx, Ly, Lz, LA, LB, av, kV, LC int32
	var uT, LD, uU, kW, LE, LF, uV, uW, LG, LH, uX, LI, uY, uZ, LJ, LK int32
	var u0, LL, fQ, kX, bY, LM, kY, LN, fR, LO, LP, LQ, aL, u1, LR, u2 int32
	var LS, LT, LU, LV, LW, LX, U, kZ, LY, u3, LZ, u4, u5, L0, L6, u6 int32
	var u7, L7, Ma, bk, aM, Mb, u8, Mc, Md, Me, k0, u9, Mf, Mg, Mh, va int32
	var Mi, G, vb, Mj, k1, k2, vc, vd, bZ, k3, Mk, Ml, k4, fS, ve, Mm int32
	var fT, vf, fU, vg, fV, k5, vh, Mn, Mo, k6, Mp, vi, Mq, Mr, k7, Ms int32
	var vj, Mt, Mu, Mv, Mw, vk, vl, vm, Mx, My, Mz, MA, vn, vo, MB, MC int32
	var MD, ME, MF, MG, MH, MI, MJ, MK, vp, ML, H, vq, MM, k8, k9, vr int32
	var vs, b0, la, MN, MO, lb, fW, vt, MP, fX, vu, fY, vv, fZ, lc, vw int32
	var MQ, MR, ld, MS, vx, MT, MU, MV, MW, MX, MY, MZ, I, vy, M0, le int32
	var lf, vz, vA, b1, lg, M1, M2, lh, f0, vB, M3, f1, vC, f2, vD, f3 int32
	var li, vE, M4, M5, lj, M6, vF, M7, M8, M9, Na, Nb, Nc, Nd, vG, vH int32
	var Ne, Nf, Ng, Nh, vI, vJ, Ni, Nj, Nk, vK, Nl, Nm, lk, Nn, ll, vL int32
	var No, vM, vN, Np, Nq, c4, b2, vO, Nr, Ns, Nt, vP, Nu, Nv, vQ, vR int32
	var vS, Nw, vT, vU, Nx, Ny, vV, Nz, NA, NB, bl, NC, ND, f4, lm, vW int32
	var NE, vX, NF, NG, b3, NH, NI, vY, NJ, ln, vZ, NK, NL, b4, NM, NN int32
	var NO, NP, NQ, v0, lo, NR, v1, NS, NT, NU, NV, NW, NX, NY, NZ, N0 int32
	var b5, N1, N2, c5, N3, N4, lp, N5, N6, N7, N8, v2, N9, Oa, lq, Ob int32
	var Oc, Od, Oe, Of, Og, f5, Oh, Oi, lr, Oj, Ok, Ol, Om, f6, On, Oo int32
	var ls, Op, Oq, Or, Os, Ot, v3, Ou, Ov, v4, Ow, Ox, v5, aN, v6, Oy int32
	var v7, Oz, OA, OB, OC, OD, OE, V, lt, OF, v8, OG, v9, wa, OH, OI int32
	var wb, wc, OJ, OK, bm, aO, wd, OL, OM, we, lu, ON, n, lv, lw, OO int32
	var OP, wf, aP, wg, OQ, wh, OR, OS, OT, OU, OV, OW, W, lx, OX, wi int32
	var OY, wj, wk, OZ, O0, wl, wm, O1, O2, bn, aQ, O3, O4, wn, ly, O5 int32
	var b6, lz, O6, O7, f7, O8, O9, wo, Pa, Pb, Pc, Pd, Pe, lA, wp, wq int32
	var wr, Pf, Pg, Ph, j, f8, f9, ws, Pi, c6, wt, ga, Pj, lB, lC, wu int32
	var c7, wv, gb, Pk, Pl, gc, Pm, Pn, Po, ww, Pp, lD, gd, Pq, Pr, c8 int32
	var wx, Ps, wy, an, wz, b7, Pt, Pu, wA, Pv, Pw, Px, Py, a2, wB, ge int32
	var Pz, PA, wC, PB, PC, PD, PE, PF, PG, PH, PI, PJ, c9, wD, wE, wF int32
	var lE, PK, wG, PL, da, wH, PM, PN, wI, PO, PP, PQ, gf, gg, wJ, PR int32
	var db, wK, gh, PS, lF, lG, wL, dc, wM, gi, PT, PU, gj, PV, PW, PX int32
	var wN, PY, lH, gk, PZ, P0, dd, wO, P1, wP, P2, lI, P3, wQ, P4, P5 int32
	var P6, P7, gl, gm, wR, P8, de, wS, gn, P9, lJ, lK, wT, df, wU, gp int32
	var Qa, Qb, gq, Qc, Qd, Qe, wV, Qf, lL, gr, Qg, Qh, b8, wW, Qi, wX int32
	var Qj, wY, Qk, Ql, Qm, Qn, Qo, Qp, Qq, dg, lM, Qr, wZ, Qs, Qt, Qu int32
	var w0, Qv, Qw, lN, aR, w1, Qx, w2, Qy, Qz, QA, QB, QC, QD, X, lO int32
	var QE, w3, QF, w4, w5, QG, QH, w6, w7, QI, QJ, bo, aS, w8, QK, QL int32
	var lP, w9, xa, QM, o, lQ, dh, QN, QO, lR, aT, xb, QP, xc, QQ, QR int32
	var QS, QT, QU, QV, Y, lS, QW, xd, QX, xe, xf, QY, QZ, xg, xh, Q0 int32
	var Q1, bp, az, Q2, Q3, lT, b9, Q4, ca, lU, Q5, Q6, gs, Q7, Q8, Q9 int32
	var Ra, k, gt, gu, xi, Rb, di, xj, gv, Rc, lV, lW, xk, dj, xl, gw int32
	var Rd, Re, gx, Rf, Rg, Rh, xm, Ri, lX, gy, Rj, Rk, dk, xn, Rl, xo int32
	var ao, xp, cb, Rm, Rn, xq, Ro, Rp, Rq, Rr, a3, xr, gz, Rs, Rt, xs int32
	var Ru, Rv, Rw, Rx, Ry, Rz, RA, RB, RC, dl, xt, xu, xv, lY, RD, xw int32
	var RE, dm, xx, RF, RG, RH, RI, RJ, RK, gA, gB, xy, RL, dn, xz, gC int32
	var RM, lZ, l2, xA, do, xB, gD, RN, RO, gE, RP, RQ, RR, xC, RS, l3 int32
	var gF, RT, RU, dp, xD, RV, xE, RW, l4, RX, xF, RY, RZ, R0, R1, gG int32
	var gH, xG, R2, dq, xH, gI, R3, l5, l6, xI, dr, xJ, gJ, R4, R5, gK int32
	var R6, R7, R8, xK, R9, l7, gL, Sa, Sb, cc, xL, Sc, xM, Sd, xN, Se int32
	var Sf, Sg, Sh, Si, Sj, Sk, gM, l8, Sl, xO, Sm, Sn, So, l9, Sp, Sq int32
	var Sr, aU, xP, Ss, xQ, St, Su, Sv, Sw, Sx, Sy, Z, ma, Sz, xR, SA int32
	var xS, xT, SB, SC, xU, xV, SD, SE, bq, aA, mb, SF, SG, SH, xW, SI int32
	var SJ, SK, xX, mc, SL, s, SM, xY, SN, SO, SP, xZ, SQ, md, ds, SR int32
	var SS, ST, x0, SU, cd, x1, SV, SW, SX, SY, SZ, S0, aw, me, S1, x2 int32
	var S2, x3, mf, S3, S4, x4, x5, S5, S6, x6, S7, x7, x8, S8, S9, x9 int32
	var Ta, gN, mg, Tb, ce, mh, Tc, Td, gO, Te, Tf, Tg, Th, v, gP, gQ int32
	var ya, Ti, dt, yb, gR, Tj, mi, mj, yc, du, yd, gS, Tk, Tl, gT, Tm int32
	var Tn, To, ye, Tp, mk, gU, Tq, Tr, dv, yf, Ts, yg, Tt, Tu, yh, Tv int32
	var Tw, gV, gW, yi, Tx, dw, yj, gX, Ty, ml, mm, yk, dx, yl, gY, Tz int32
	var TA, gZ, TB, TC, TD, ym, TE, mn, g0, TF, TG, dy, yn, TH, yo, TI int32
	var TJ, TK, yp, mo, TL, TM, TN, TO, TP, TQ, mp, mq, TR, yq, TS, TT int32
	var TU, yr, ys, TV, TW, TX, aV, yt, TY, yu, TZ, T1, T2, T3, T4, T5 int32
	var aa, mr, T6, yv, T7, yw, yx, T8, T9, yy, yz, Ua, Ub, br, aW, yA int32
	var Uc, Ud, Ue, ms, Uf, h, mt, mu, Ug, Uh, Ui, aX, yB, Uj, yC, Uk int32
	var Ul, Um, Un, Uo, Up, ab, mv, Uq, yD, Ur, yE, yF, Us, Ut, yG, yH int32
	var Uu, Uv, bs, aY, Uw, Ux, Uy, mw, yI, Uz, mx, UA, dz, yJ, yK, UB int32
	var UC, UD, yL, UE, J, yM, UF, my, mz, yN, yO, cf, mA, UG, UH, mB int32
	var g1, yP, UI, g2, yQ, g3, yR, g4, mC, yS, UJ, UK, mD, UL, yT, UM int32
	var UN, yU, UO, K, yV, UP, mE, mF, yW, yX, cg, mG, UQ, UR, mH, g5 int32
	var yY, US, g6, yZ, g7, y0, g8, mI, y1, UT, UU, mJ, UV, y2, UW, UX int32
	var y3, UY, y4, y5, UZ, U0, y6, U1, y7, U2, U3, mK, g9, U4, U5, ap int32
	var ha, hb, y8, U6, dA, y9, hc, U7, mL, mM, za, dB, zb, hd, U8, U9 int32
	var he, Va, Vb, Vc, zc, Vd, mN, hf, Ve, Vf, dC, zd, Vg, ze, Vh, Vi int32
	var Vj, aq, hg, hh, zf, Vk, dD, zg, hi, Vl, mO, mP, zh, dE, zi, hj int32
	var Vm, Vn, hk, Vo, Vp, Vq, zj, Vr, mQ, hl, Vs, Vt, dF, zk, Vu, zl int32
	var Vv, t, Vw, Vx, hm, hn, zm, Vy, dG, zn, ho, Vz, mR, mS, zo, dH int32
	var zp, hp, VA, VB, hq, VC, VD, VE, zq, VF, mT, hr, VG, VH, dI, zr int32
	var VI, zs, VJ, VK, VL, VM, VN, VO, hs, ht, zt, VP, dJ, zu, hu, VQ int32
	var mU, mV, zv, dK, zw, hv, VR, VS, hw, VT, VU, VV, zx, VW, mW, hx int32
	var VX, VY, dL, zy, VZ, zz, mX, V0, V1, ch, ci, V2, V3, V4, zA, V5 int32
	var V6, V7, V8, V9, Wa, Wb, Wc, zB, Wd, We, Wf, zC, Wg, Wh, cj, Wi int32
	var Wj, Wk, Wl, aB, Wm, Wn, Wo, Wp, mY, zD, zE, Wq, Wr, dM, Ws, Wt int32
	var Wu, Wv, r, q, Ww, Wx, zF, zG int32
	var zH, Wy, Wz, zI, WA, zJ, WB, WC, WD, mZ, WE, hy, zK, WF, zL, WG int64
	var WH, WI, WJ, hz, WK, zM, zN, zO, WL, WM, WN, zP, m0, zQ, WO, zR int64
	var zS, m1, WP, zT, m2, zU, WQ, zV, WR, WS, WT, WU, WV, WW, zW, WX int64
	var zX, WY, WZ, W0, W1, W2, W3, W4, W5, zY, hA, m3, m4, W6, a4, bt int64
	var W7, W8, W9, zZ, Xa, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi, hB, z0, Xj int64
	var Xk, z1, z2, Xl, z3, z4, z5, m5, z6, z7, z8, z9, Aa, Ab, Ac, Ad int64
	var Xm, Xn, Ae, Af, Ag, Xo, Xp, Ah, Ai, Xq, Xr, Xs, Aj, Xt, Xu, Ak int64
	var Al, Am, Xv, Xw, Xx, m6, m7, m8, m9, na, nb int64
	var hC, An, hD, Ao float64
	u = m.G0
	d = u + -64
	m.G0 = d
	zH = *(*int64)(unsafe.Add(a, uint32(l1)))
	if zH&-4294967296 != -498216206336 {
		goto cD
	}
	hE = base.I32_wrap_i64(zH)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = hF + 12
	Ar = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	*(*int32)(unsafe.Add(a, uint32(hF)+12)) = u + -36
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Ar
	if hE != 0 {
		goto cE
	}
	L = -2
cF:
	a5 = l0 + 408
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if hG == 0 {
		goto a2
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	hH = int32(uint32(L) >> (uint(nf) % 32))
	ng = 2
	hI = hG + hH<<(uint(ng)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hI
	nh = 32 - nf
	ni = hG + int32(1)<<(uint(nh)%32)<<(uint(ng)%32) + hH<<3
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(hI)))
	if nj == 0 {
		goto cG
	}
	if L == nj&-2 {
		goto cH
	}
	nD = nh
cI:
	nE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(nE)
	nF = -1
	WD = *(*int64)(unsafe.Add(a, uint32(d)+40))
	nG = hH
	hP = 1
	hQ = hI
	nH = nE
	mZ = WD
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nI = u + -24
	if nH != 0 {
		hR = nI
		hy = mZ
		hS = 1
		goto a3
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if nJ == 1 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = nJ | 1
	hR = u + -16
	hy = mZ
	hS = 0
a3:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	hU = (nG + hP) & int32(int64(nF<<(uint(nD)%32))^int64(nF))
	hV = hT + hU<<2
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hV
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	if hT != 0 {
		goto cL
	}
	nK = 0
cM:
	nL = hT + nK<<2 + hU<<3
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(hV)))
	if nM == 0 {
		h2 = hR
		goto aF
	}
	if nM&-2 != L {
		goto aG
	}
	nN = u + -16
	as = *(*int32)(unsafe.Add(a, uint32(nL)))
	nO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if as == nO {
		h2 = nN
		goto aF
	}
	nP = 0
	if base.B2i32(as == nP)|base.B2i32(nO == nP) != 0 {
		goto aG
	}
	cn = 0
	nQ = as & -1048576
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if nR == cn {
		goto cN
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(as-8)))
	nS = AJ & 3
cO:
	if nS != 0 {
		goto a4
	}
	AK = *(*int32)(unsafe.Add(a, uint32(as)))
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(AK)+4)))
	if AL&16 == 0 {
		goto a4
	}
	AM = *(*int32)(unsafe.Add(a, uint32(as)+8))
	zK = *(*int64)(unsafe.Add(a, uint32(AM-8)))
	if 1 < uint64(zK) {
		zL = zK
		goto a5
	}
	h1 = 0
a6:
	if h1 == 0 {
		goto aG
	}
	WG = *(*int64)(unsafe.Add(a, uint32(d)+56))
	AR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	AS = Fn1423(m, AR, u+-56)
	a = m.M
	b = m.StepsLeft
	if AS == 0 {
		goto cP
	}
	WH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if WG == WH {
		h2 = nN
		goto aF
	}
aG:
	nG = hU
	hP = hP + 1
	hQ = hV
	nH = hS
	mZ = hy
	goto cJ
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.G0 = zG - -64
	m.StepsLeft = b
	return zF
cD:
	m.StepsLeft = b - 1
	Aq = Fn6011(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	zF = Aq
	zG = d
	goto a7
a:
	Ww = *(*int32)(unsafe.Add(a, uint32(q)+28))
	Wx = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(Ww))) = Wx
	zF = r
	zG = q
	goto a7
cQ:
	cu = 0
	Bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = u + -28
	m.StepsLeft = b - 1
	Bn = Fn1120(m, Bm, i, u+-8)
	a = m.M
	b = m.StepsLeft
	if Bn == cu {
		r = cu
		q = d
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch oJ {
	case 0, 1:
		goto cR
	case 2:
		goto cS
	case 3:
		goto cT
	case 4:
		goto cU
	case 5:
		goto cV
	case 6:
		goto cW
	case 7:
		goto cX
	case 8:
		goto cY
	case 9:
		goto cZ
	case 10:
		goto c0
	default:
	case 15:
		goto c1
	case 16:
		goto c2
	case 18:
		goto c3
	}
N:
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if mY == 0 {
		goto a8
	}
	zD = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	if zD == 0 {
		goto a8
	}
	zE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(zE)
	Wq = *(*int32)(unsafe.Add(a, uint32(l0)))
	Wr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	dM = m.T0[zD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, Wq, l0, i, u+-56, Wr)
	a = m.M
	b = m.StepsLeft
	if dM == zE {
		r = dM
		q = d
		goto a
	}
	Ws = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Ws&1 == 0 {
		r = dM
		q = d
		goto a
	}
	Wt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Wt != 5 {
		r = dM
		q = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 1
	r = dM
	q = d
	goto a
C:
	Bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Bl)
	a = m.M
	b = m.StepsLeft
	r = 0
	q = d
	goto a
cE:
	m.StepsLeft = b - 1
	As = Fn1423(m, hE, u+-56)
	a = m.M
	b = m.StepsLeft
	if As == 0 {
		goto C
	}
	nc = -2
	Wy = *(*int64)(unsafe.Add(a, uint32(d)+8))
	nd = base.I32_wrap_i64(Wy) * -1640531527
	if uint32(nd) <= 1 {
		goto c4
	}
	ne = nd & nc
c5:
	L = ne
	goto cF
c4:
	ne = nc
	goto c5
l:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu
	Bi = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(a6))) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(a7)))
	oI = Bj + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oI
	if oI != -1 {
		goto cQ
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 8499223
	m.StepsLeft = b - 1
	Fn11038(m, Bk, 133, d, 1)
	a = m.M
	b = m.StepsLeft
	r = 0
	q = d
	goto a
c6:
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	m.StepsLeft = b - 1
	Bg = Fn2608(m, a5, int32(1)<<(uint(32-Bf)%32))
	a = m.M
	b = m.StepsLeft
	if Bg == 2 {
		goto C
	}
	ow = l0 + 420
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	oy = 32 - ox
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ik = int32(uint32(L) >> (uint(ox) % 32))
	oz = 2
	il = ij + ik<<(uint(oz)%32)
	oA = *(*int32)(unsafe.Add(a, uint32(il)))
	if uint32(oA) < uint32(oz) {
		goto c7
	}
	oC = -1
	im = 1
	oD = oA
	oE = ik
	oF = il
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = 1
	*(*int32)(unsafe.Add(a, uint32(oF))) = oD | in
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	io = (im + oE) & int32(int64(oC<<(uint(oy)%32))^int64(oC))
	ip = oG + io<<2
	oH = *(*int32)(unsafe.Add(a, uint32(ip)))
	if uint32(in) < uint32(oH) {
		im = im + in
		oD = oH
		oE = io
		oF = ip
		goto c8
	}
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = oG + int32(1)<<(uint(32-Bh)%32)<<2 + io<<3
	bu = L
	bv = ip
	a7 = ow
	bw = ov
	goto l
c9:
	Be = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Be)
	a = m.M
	b = m.StepsLeft
	r = 0
	q = d
	goto a
a2:
	if 1 < uint32(L) {
		goto c6
	}
	goto C
aH:
	dT = base.I32_wrap_i64(hz)
	if dT == 0 {
		goto a2
	}
	h5 = base.I32_wrap_i64(int64(uint64(hz) >> 32))
	n7 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 2 <= uint32(n7) {
		goto da
	}
	if uint32(L) <= 1 {
		goto C
	}
	d0 = l0 + 420
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	if n7 == 1 {
		goto db
	}
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	og = 32 - Ba
	oh = int32(1) << (uint(og) % 32)
	Bb = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if Bb != 0 {
		goto dc
	}
	ia = 0
dd:
	if uint32(h9+ct) < uint32(int32(uint32(ia*3)>>2)) {
		a6 = dT
		bu = L
		bv = h5
		a7 = d0
		bw = ct
		goto l
	}
	oi = 2
	if uint32(h9) < uint32(int32(uint32(ia)>>(uint(oi)%32))) {
		goto de
	}
	oj = oh
df:
	m.StepsLeft = b - 1
	Bc = Fn2608(m, a5, oj)
	a = m.M
	b = m.StepsLeft
	if Bc == 2 {
		goto C
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	ol = 32 - ok
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ic = int32(uint32(L) >> (uint(ok) % 32))
	om = 2
	id = ib + ic<<(uint(om)%32)
	on = *(*int32)(unsafe.Add(a, uint32(id)))
	if uint32(on) < uint32(om) {
		goto dg
	}
	op = -1
	ie = 1
	oq = on
	or = ic
	os = id
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = 1
	*(*int32)(unsafe.Add(a, uint32(os))) = oq | ig
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ih = (ie + or) & int32(int64(op<<(uint(ol)%32))^int64(op))
	ii = ot + ih<<2
	ou = *(*int32)(unsafe.Add(a, uint32(ii)))
	if uint32(ig) < uint32(ou) {
		ie = ie + ig
		oq = ou
		or = ih
		os = ii
		goto dh
	}
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = ot + int32(1)<<(uint(32-Bd)%32)<<2 + ih<<3
	bu = L
	bv = ii
	a7 = d0
	bw = ct
	goto l
cG:
	Wz = *(*int64)(unsafe.Add(a, uint32(d)+48))
	hz = Wz
	goto aH
cP:
	AV = m.G0
	a0 = AV - 1056
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 8524949
	h4 = a0 + 32
	m.StepsLeft = b - 1
	Fn3720(m, h4, 8452071, a0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(a0))) = h4
	AW = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, AW, 8631474, a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = h4
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	WJ = *(*int64)(unsafe.Add(a, uint32(d)+48))
	hz = WJ
	goto aH
di:
	AT = m.G0
	aZ = AT - 1056
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 8524949
	h3 = aZ + 32
	m.StepsLeft = b - 1
	Fn3720(m, h3, 8452071, aZ+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h3
	AU = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, AU, 8631474, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = h3
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	ar = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ar == nk {
		goto a9
	}
	nl = 0
	if base.B2i32(ar == nl)|base.B2i32(nk == nl) != 0 {
		goto ba
	}
	ck = 0
	nm = ar & -1048576
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	if nn == ck {
		goto dj
	}
	Av = *(*int32)(unsafe.Add(a, uint32(ar-8)))
	no = Av & 3
dk:
	if no != 0 {
		goto bb
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(ar)))
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(Aw)+4)))
	if Ax&16 == 0 {
		goto bb
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	zI = *(*int64)(unsafe.Add(a, uint32(Ay-8)))
	if 1 < uint64(zI) {
		zJ = zI
		goto bc
	}
	hO = 0
bd:
	if hO == 0 {
		goto ba
	}
	WB = *(*int64)(unsafe.Add(a, uint32(d)+56))
	AD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	AE = Fn1423(m, AD, u+-56)
	a = m.M
	b = m.StepsLeft
	if AE == 0 {
		goto di
	}
	WC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if WB == WC {
		goto a9
	}
ba:
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	nD = 32 - AF
	goto cI
D:
	hO = cm
	goto bd
bc:
	*(*int64)(unsafe.Add(a, uint32(u+-8))) = zJ
	cm = 1
	goto D
bb:
	if nn != 0 {
		goto dl
	}
	np = nm + 32
dm:
	hJ = *(*int32)(unsafe.Add(a, uint32(np)))
	AA = *(*int32)(unsafe.Add(a, uint32(hJ)+1724))
	if AA == 0 {
		goto dn
	}
	cl = *(*int32)(unsafe.Add(a, uint32(hJ)+1720))
	nq = -2
	nr = ar * -480352335
	if uint32(nr) <= 1 {
		goto do
	}
	dN = nr & nq
dp:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+1712)))
	dO = int32(uint32(dN) >> (uint(ns) % 32))
	hK = *(*int32)(unsafe.Add(a, uint32(cl+dO<<2)))
	if hK == 0 {
		cm = ck
		goto D
	}
	nt = 32 - ns
	if cl != 0 {
		goto dq
	}
	nu = 0
dr:
	hL = cl + nu<<2
	if dN == hK&-2 {
		goto ds
	}
dt:
	nv = -1
	nw = int32(int64(nv<<(uint(nt)%32)) ^ int64(nv))
	nx = nw & (dO + 1)
	ny = *(*int32)(unsafe.Add(a, uint32(cl+nx<<2)))
	if ny == 0 {
		cm = ck
		goto D
	}
	dP = nx
	hM = ny
	hN = 2
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN == hM&-2 {
		goto dv
	}
dw:
	nz = (dP + hN) & nw
	nA = *(*int32)(unsafe.Add(a, uint32(cl+nz<<2)))
	if nA != 0 {
		dP = nz
		hM = nA
		hN = hN + 1
		goto du
	}
	cm = ck
	goto D
dj:
	At = int32(*(*uint8)(unsafe.Add(a, uint32(ar&-4096)+4)))
	Au = *(*int32)(unsafe.Add(a, uint32(At<<2)+uint32(_consts[7])))
	no = Au
	goto dk
dl:
	Az = *(*int32)(unsafe.Add(a, uint32(ar-8)))
	np = Az & -4
	goto dm
dn:
	hO = 0
	goto bd
do:
	dN = nq
	goto dp
dq:
	nu = int32(1) << (uint(nt) % 32)
	goto dr
be:
	if uint32(nC) < 2 {
		cm = ck
		goto D
	}
	WA = *(*int64)(unsafe.Add(a, uint32(hL+nB<<4)+8))
	zJ = WA
	goto bc
ds:
	AB = *(*int32)(unsafe.Add(a, uint32(hL+dO<<4)))
	if AB == ar {
		nB = dO
		nC = hK
		goto be
	}
	goto dt
dv:
	AC = *(*int32)(unsafe.Add(a, uint32(hL+dP<<4)))
	if AC == ar {
		nB = dP
		nC = hM
		goto be
	}
	goto dw
dx:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = hy
	WI = *(*int64)(unsafe.Add(a, uint32(h2)))
	hz = WI
	goto aH
cK:
	WE = *(*int64)(unsafe.Add(a, uint32(d)+48))
	hR = nI
	hy = WE
	hS = 1
	goto a3
cL:
	nK = int32(1) << (uint(32-AG) % 32)
	goto cM
aF:
	goto dx
E:
	h1 = cp
	goto a6
a5:
	*(*int64)(unsafe.Add(a, uint32(u+-8))) = zL
	cp = 1
	goto E
a4:
	if nR != 0 {
		goto dy
	}
	nT = nQ + 32
dz:
	hW = *(*int32)(unsafe.Add(a, uint32(nT)))
	AO = *(*int32)(unsafe.Add(a, uint32(hW)+1724))
	if AO == 0 {
		goto dA
	}
	co = *(*int32)(unsafe.Add(a, uint32(hW)+1720))
	nU = -2
	nV = as * -480352335
	if uint32(nV) <= 1 {
		goto dB
	}
	dQ = nV & nU
dC:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+1712)))
	dR = int32(uint32(dQ) >> (uint(nW) % 32))
	hX = *(*int32)(unsafe.Add(a, uint32(co+dR<<2)))
	if hX == 0 {
		cp = cn
		goto E
	}
	nX = 32 - nW
	if co != 0 {
		goto dD
	}
	nY = 0
dE:
	hY = co + nY<<2
	if dQ == hX&-2 {
		goto dF
	}
dG:
	nZ = -1
	n0 = int32(int64(nZ<<(uint(nX)%32)) ^ int64(nZ))
	n1 = n0 & (dR + 1)
	n2 = *(*int32)(unsafe.Add(a, uint32(co+n1<<2)))
	if n2 == 0 {
		cp = cn
		goto E
	}
	dS = n1
	hZ = n2
	h0 = 2
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dQ == hZ&-2 {
		goto dI
	}
dJ:
	n3 = (dS + h0) & n0
	n4 = *(*int32)(unsafe.Add(a, uint32(co+n3<<2)))
	if n4 != 0 {
		dS = n3
		hZ = n4
		h0 = h0 + 1
		goto dH
	}
	cp = cn
	goto E
cN:
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(as&-4096)+4)))
	AI = *(*int32)(unsafe.Add(a, uint32(AH<<2)+uint32(_consts[7])))
	nS = AI
	goto cO
dy:
	AN = *(*int32)(unsafe.Add(a, uint32(as-8)))
	nT = AN & -4
	goto dz
dA:
	h1 = 0
	goto a6
dB:
	dQ = nU
	goto dC
dD:
	nY = int32(1) << (uint(nX) % 32)
	goto dE
bf:
	if uint32(n6) < 2 {
		cp = cn
		goto E
	}
	WF = *(*int64)(unsafe.Add(a, uint32(hY+n5<<4)+8))
	zL = WF
	goto a5
dF:
	AP = *(*int32)(unsafe.Add(a, uint32(hY+dR<<4)))
	if AP == as {
		n5 = dR
		n6 = hX
		goto bf
	}
	goto dG
dI:
	AQ = *(*int32)(unsafe.Add(a, uint32(hY+dS<<4)))
	if AQ == as {
		n5 = dS
		n6 = hZ
		goto bf
	}
	goto dJ
da:
	WK = int64(*(*uint32)(unsafe.Add(a, uint32(dT)+4)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = WK | -281419142135808
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if AX == 0 {
		goto b
	}
	AY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if AY == 0 {
		goto d
	}
	ac = l0 + 4
	dU = 0
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = 8 - dU
	n8 = u + -8
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if AZ != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	r = 1
	q = d
	goto a
O:
	if cs == 0 {
		goto c9
	}
	od = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if od != 0 {
		goto dN
	}
dO:
	A9 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	oe = A9 + dU
	if uint32(oe) < 8 {
		dU = oe
		goto dK
	}
	goto dM
dP:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	cs = 0
	goto O
dQ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if cq == 0 {
		goto dR
	}
	n9 = l0 + 8
	dW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if dW == 0 {
		goto bg
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(n9)))
	h6 = A0 + dW*12
	h7 = *(*int32)(unsafe.Add(a, uint32(h6-4)))
	oa = h6 - 8
	cr = *(*int32)(unsafe.Add(a, uint32(oa)))
	if uint32(h7) < uint32(cr) {
		goto dQ
	}
	if cr == h7 {
		goto bg
	}
	ob = h7 - cr
	if uint32(ob) < uint32(dV) {
		goto dS
	}
	dX = dV
dT:
	*(*int32)(unsafe.Add(a, uint32(oa))) = dX + cr
	A1 = *(*int32)(unsafe.Add(a, uint32(h6-12)))
	A2 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = A2 + dX
	*(*int32)(unsafe.Add(a, uint32(n8))) = dX
	cs = A1 + cr
	goto O
bg:
	m.StepsLeft = b - 1
	dY = Fn1061(m, cq)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto dU
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if A3 == dW {
		goto dV
	}
	oc = dW
dW:
	A6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h8 = A6 + oc*12
	*(*int32)(unsafe.Add(a, uint32(h8)+8)) = cq
	if uint32(cq) < uint32(dV) {
		goto dX
	}
	dZ = dV
dY:
	*(*int32)(unsafe.Add(a, uint32(h8)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(h8))) = dY
	A7 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = A7 + 1
	A8 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = A8 + dZ
	*(*int32)(unsafe.Add(a, uint32(n8))) = dZ
	cs = dY
	goto O
dS:
	dX = ob
	goto dT
dU:
	cs = 0
	goto O
dV:
	m.StepsLeft = b - 1
	A4 = Fn2399(m, n9)
	a = m.M
	b = m.StepsLeft
	if A4 == 0 {
		goto dP
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	oc = A5
	goto dW
dX:
	dZ = cq
	goto dY
dN:
	base.MemoryCopy(m, cs, u+-56+dU, od)
	goto dO
db:
	of = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = h9 - of
	a6 = dT
	bu = L | of
	bv = h5
	a7 = d0
	bw = ct
	goto l
dc:
	ia = oh
	goto dd
de:
	oj = oi << (uint(og) % 32)
	goto df
dg:
	if ib != 0 {
		goto dZ
	}
	oo = 0
d0:
	a6 = ib + oo<<2 + ic<<3
	bu = L
	bv = id
	a7 = d0
	bw = ct
	goto l
dZ:
	oo = int32(1) << (uint(ol) % 32)
	goto d0
c7:
	if ij != 0 {
		goto d1
	}
	oB = 0
d2:
	a6 = ij + oB<<2 + ik<<3
	bu = L
	bv = il
	a7 = ow
	bw = ov
	goto l
d1:
	oB = int32(1) << (uint(oy) % 32)
	goto d2
c3:
	v4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Ow = *(*int32)(unsafe.Add(a, uint32(v4)))
	Ox = *(*int32)(unsafe.Add(a, uint32(Ow)))
	v5 = *(*int32)(unsafe.Add(a, uint32(Ox)))
	if base.B2i32(uint32(v5) < 25493792)|base.B2i32(25494656 <= uint32(v5)) == 0 {
		lu = 1
		goto bh
	}
	aN = v4
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(v6)+4)))
	if Oy&48 != 0 {
		goto d4
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	Oz = *(*int32)(unsafe.Add(a, uint32(v7)+4))
	if Oz != 25437567 {
		goto d5
	}
	OA = *(*int32)(unsafe.Add(a, uint32(aN&-1048576)+4))
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+672))
	OC = *(*int32)(unsafe.Add(a, uint32(v6)))
	OD = *(*int32)(unsafe.Add(a, uint32(OC)))
	if OB == OD {
		goto d6
	}
	OE = int32(*(*uint8)(unsafe.Add(a, uint32(v7)+9)))
	if OE != 0 {
		bm = 0
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	if V == 0 {
		bm = V
		goto m
	}
	lt = V & -1048576
	OF = *(*int32)(unsafe.Add(a, uint32(lt)))
	if OF != 0 {
		bm = V
		goto m
	}
	v8 = lt - -64
	OG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v8+int32(uint32(V)>>6)&16380-256)))))
	v9 = int32(uint32(V) >> 3)
	if int32(uint32(OG)>>(uint(v9)%32))&1 != 0 {
		bm = V
		goto m
	}
	wa = *(*int32)(unsafe.Add(a, uint32(lt)+32))
	OH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wa)+8))))
	if OH != 0 {
		goto d7
	}
	OI = *(*int32)(unsafe.Add(a, uint32(wa)+12))
	if OI == 1 {
		bm = V
		goto m
	}
	wb = 1
	wc = v9&131071 + wb
	OJ = 0
	OK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v8+int32(uint32(wc)>>3)&32764-256)))))
	if int32(uint32(OK)>>(uint(wc)%32))&wb == OJ {
		bm = V
		goto m
	}
	m.StepsLeft = b - 1
	Fn3593(m, V)
	a = m.M
	b = m.StepsLeft
	bm = V
m:
	aO = bm
P:
	if aO != 0 {
		goto d8
	}
d9:
	wd = 0
	if aO == wd {
		lu = wd
		goto bh
	}
	OL = *(*int32)(unsafe.Add(a, uint32(aO)))
	OM = *(*int32)(unsafe.Add(a, uint32(OL)))
	we = *(*int32)(unsafe.Add(a, uint32(OM)))
	lu = base.B2i32(25493792 <= uint32(we)) & base.B2i32(uint32(we) < 25494656)
bh:
	if lu != 0 {
		goto ea
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Qv = *(*int32)(unsafe.Add(a, uint32(w0)))
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)))
	lN = *(*int32)(unsafe.Add(a, uint32(Qw)))
	if base.B2i32(lN == 25358440)|base.B2i32(lN == 25358528)|base.B2i32(lN == 25358416) != 0 {
		goto eb
	}
	aR = w0
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(w1)+4)))
	if Qx&48 != 0 {
		goto ed
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	Qy = *(*int32)(unsafe.Add(a, uint32(w2)+4))
	if Qy != 25437567 {
		goto ee
	}
	Qz = *(*int32)(unsafe.Add(a, uint32(aR&-1048576)+4))
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+672))
	QB = *(*int32)(unsafe.Add(a, uint32(w1)))
	QC = *(*int32)(unsafe.Add(a, uint32(QB)))
	if QA == QC {
		goto ef
	}
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(w2)+9)))
	if QD != 0 {
		bo = 0
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(aR+16)))
	if X == 0 {
		bo = X
		goto n
	}
	lO = X & -1048576
	QE = *(*int32)(unsafe.Add(a, uint32(lO)))
	if QE != 0 {
		bo = X
		goto n
	}
	w3 = lO - -64
	QF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w3+int32(uint32(X)>>6)&16380-256)))))
	w4 = int32(uint32(X) >> 3)
	if int32(uint32(QF)>>(uint(w4)%32))&1 != 0 {
		bo = X
		goto n
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(lO)+32))
	QG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w5)+8))))
	if QG != 0 {
		goto eg
	}
	QH = *(*int32)(unsafe.Add(a, uint32(w5)+12))
	if QH == 1 {
		bo = X
		goto n
	}
	w6 = 1
	w7 = w4&131071 + w6
	QI = 0
	QJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w3+int32(uint32(w7)>>3)&32764-256)))))
	if int32(uint32(QJ)>>(uint(w7)%32))&w6 == QI {
		bo = X
		goto n
	}
	m.StepsLeft = b - 1
	Fn3593(m, X)
	a = m.M
	b = m.StepsLeft
	bo = X
n:
	aS = bo
Q:
	if aS != 0 {
		goto eh
	}
ei:
	w8 = 0
	if aS == w8 {
		w9 = w8
		goto ej
	}
	QK = *(*int32)(unsafe.Add(a, uint32(aS)))
	QL = *(*int32)(unsafe.Add(a, uint32(QK)))
	lP = *(*int32)(unsafe.Add(a, uint32(QL)))
	w9 = base.B2i32(lP == 25358440) | (base.B2i32(lP == 25358528) | base.B2i32(lP == 25358416))
ej:
	xa = w9
ek:
	if xa != 0 {
		goto el
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Sp = *(*int32)(unsafe.Add(a, uint32(l9)))
	Sq = *(*int32)(unsafe.Add(a, uint32(Sp)))
	Sr = *(*int32)(unsafe.Add(a, uint32(Sq)))
	if Sr == 25520320 {
		goto em
	}
	aU = l9
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xP = *(*int32)(unsafe.Add(a, uint32(aU)))
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(xP)+4)))
	if Ss&48 != 0 {
		goto eo
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	St = *(*int32)(unsafe.Add(a, uint32(xQ)+4))
	if St != 25437567 {
		goto ep
	}
	Su = *(*int32)(unsafe.Add(a, uint32(aU&-1048576)+4))
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)+672))
	Sw = *(*int32)(unsafe.Add(a, uint32(xP)))
	Sx = *(*int32)(unsafe.Add(a, uint32(Sw)))
	if Sv == Sx {
		goto eq
	}
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(xQ)+9)))
	if Sy != 0 {
		bq = 0
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	if Z == 0 {
		bq = Z
		goto o
	}
	ma = Z & -1048576
	Sz = *(*int32)(unsafe.Add(a, uint32(ma)))
	if Sz != 0 {
		bq = Z
		goto o
	}
	xR = ma - -64
	SA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xR+int32(uint32(Z)>>6)&16380-256)))))
	xS = int32(uint32(Z) >> 3)
	if int32(uint32(SA)>>(uint(xS)%32))&1 != 0 {
		bq = Z
		goto o
	}
	xT = *(*int32)(unsafe.Add(a, uint32(ma)+32))
	SB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xT)+8))))
	if SB != 0 {
		goto er
	}
	SC = *(*int32)(unsafe.Add(a, uint32(xT)+12))
	if SC == 1 {
		bq = Z
		goto o
	}
	xU = 1
	xV = xS&131071 + xU
	SD = 0
	SE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xR+int32(uint32(xV)>>3)&32764-256)))))
	if int32(uint32(SE)>>(uint(xV)%32))&xU == SD {
		bq = Z
		goto o
	}
	m.StepsLeft = b - 1
	Fn3593(m, Z)
	a = m.M
	b = m.StepsLeft
	bq = Z
o:
	aA = bq
R:
	if aA != 0 {
		goto es
	}
et:
	mb = 0
	if aA == mb {
		mc = mb
		goto bi
	}
	SF = *(*int32)(unsafe.Add(a, uint32(aA)))
	SG = *(*int32)(unsafe.Add(a, uint32(SF)))
	SH = *(*int32)(unsafe.Add(a, uint32(SG)))
	if SH != 25520320 {
		mc = mb
		goto bi
	}
	xW = aA
eu:
	SI = *(*int32)(unsafe.Add(a, uint32(xW+16)))
	SJ = *(*int32)(unsafe.Add(a, uint32(SI)))
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)))
	xX = *(*int32)(unsafe.Add(a, uint32(SK)))
	mc = base.B2i32(xX == 25489032) | base.B2i32(xX == 25489056)
bi:
	if mc != 0 {
		goto ev
	}
	ys = *(*int32)(unsafe.Add(a, uint32(d)+36))
	TV = *(*int32)(unsafe.Add(a, uint32(ys)))
	TW = *(*int32)(unsafe.Add(a, uint32(TV)))
	TX = *(*int32)(unsafe.Add(a, uint32(TW)))
	if TX == 25488168 {
		ms = 1
		goto bj
	}
	aV = ys
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yt = *(*int32)(unsafe.Add(a, uint32(aV)))
	TY = int32(*(*uint8)(unsafe.Add(a, uint32(yt)+4)))
	if TY&48 != 0 {
		goto ex
	}
	yu = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	TZ = *(*int32)(unsafe.Add(a, uint32(yu)+4))
	if TZ != 25437567 {
		goto ey
	}
	T1 = *(*int32)(unsafe.Add(a, uint32(aV&-1048576)+4))
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)+672))
	T3 = *(*int32)(unsafe.Add(a, uint32(yt)))
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)))
	if T2 == T4 {
		goto ez
	}
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(yu)+9)))
	if T5 != 0 {
		br = 0
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	if aa == 0 {
		br = aa
		goto p
	}
	mr = aa & -1048576
	T6 = *(*int32)(unsafe.Add(a, uint32(mr)))
	if T6 != 0 {
		br = aa
		goto p
	}
	yv = mr - -64
	T7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yv+int32(uint32(aa)>>6)&16380-256)))))
	yw = int32(uint32(aa) >> 3)
	if int32(uint32(T7)>>(uint(yw)%32))&1 != 0 {
		br = aa
		goto p
	}
	yx = *(*int32)(unsafe.Add(a, uint32(mr)+32))
	T8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yx)+8))))
	if T8 != 0 {
		goto eA
	}
	T9 = *(*int32)(unsafe.Add(a, uint32(yx)+12))
	if T9 == 1 {
		br = aa
		goto p
	}
	yy = 1
	yz = yw&131071 + yy
	Ua = 0
	Ub = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yv+int32(uint32(yz)>>3)&32764-256)))))
	if int32(uint32(Ub)>>(uint(yz)%32))&yy == Ua {
		br = aa
		goto p
	}
	m.StepsLeft = b - 1
	Fn3593(m, aa)
	a = m.M
	b = m.StepsLeft
	br = aa
p:
	aW = br
S:
	if aW != 0 {
		goto eB
	}
eC:
	yA = 0
	if aW == yA {
		ms = yA
		goto bj
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(aW)))
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)))
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)))
	ms = base.B2i32(Ue == 25488168)
bj:
	if ms == 0 {
		goto N
	}
	Uf = m.G0
	h = Uf - 48
	m.G0 = h
	mt = *(*int32)(unsafe.Add(a, uint32(l0)))
	mu = *(*int32)(unsafe.Add(a, uint32(i)))
	Ug = *(*int32)(unsafe.Add(a, uint32(mu)))
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)))
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)))
	if Ui == 25488168 {
		goto eD
	}
	aX = mu
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yB = *(*int32)(unsafe.Add(a, uint32(aX)))
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(yB)+4)))
	if Uj&48 != 0 {
		goto eF
	}
	yC = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	Uk = *(*int32)(unsafe.Add(a, uint32(yC)+4))
	if Uk != 25437567 {
		goto eG
	}
	Ul = *(*int32)(unsafe.Add(a, uint32(aX&-1048576)+4))
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)+672))
	Un = *(*int32)(unsafe.Add(a, uint32(yB)))
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)))
	if Um == Uo {
		goto eH
	}
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(yC)+9)))
	if Up != 0 {
		bs = 0
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aX+16)))
	if ab == 0 {
		bs = ab
		goto q
	}
	mv = ab & -1048576
	Uq = *(*int32)(unsafe.Add(a, uint32(mv)))
	if Uq != 0 {
		bs = ab
		goto q
	}
	yD = mv - -64
	Ur = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yD+int32(uint32(ab)>>6)&16380-256)))))
	yE = int32(uint32(ab) >> 3)
	if int32(uint32(Ur)>>(uint(yE)%32))&1 != 0 {
		bs = ab
		goto q
	}
	yF = *(*int32)(unsafe.Add(a, uint32(mv)+32))
	Us = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yF)+8))))
	if Us != 0 {
		goto eI
	}
	Ut = *(*int32)(unsafe.Add(a, uint32(yF)+12))
	if Ut == 1 {
		bs = ab
		goto q
	}
	yG = 1
	yH = yE&131071 + yG
	Uu = 0
	Uv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(yD+int32(uint32(yH)>>3)&32764-256)))))
	if int32(uint32(Uv)>>(uint(yH)%32))&yG == Uu {
		bs = ab
		goto q
	}
	m.StepsLeft = b - 1
	Fn3593(m, ab)
	a = m.M
	b = m.StepsLeft
	bs = ab
q:
	aY = bs
T:
	if aY != 0 {
		goto eJ
	}
eK:
	Uw = *(*int32)(unsafe.Add(a, uint32(aY)))
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)))
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)))
	if Uy != 25488168 {
		goto k
	}
	mw = aY
eL:
	yI = 12
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = mt + yI
	Uz = *(*int32)(unsafe.Add(a, uint32(mt)+12))
	*(*int32)(unsafe.Add(a, uint32(mt)+12)) = h + 32
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = Uz
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = mw
	Ai = *(*int64)(unsafe.Add(a, uint32(mw - -64)))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)))
	UA = *(*int32)(unsafe.Add(a, uint32(mx)+12))
	*(*int32)(unsafe.Add(a, uint32(mx)+12)) = h + 20
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = mx + yI
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = UA
	dz = 0
	if Ai&-4294967296 == -498216206336 {
		goto eM
	}
	yJ = dz
eN:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = yJ
	yK = *(*int32)(unsafe.Add(a, uint32(l0)))
	UB = *(*int32)(unsafe.Add(a, uint32(yK)+88))
	UC = *(*int32)(unsafe.Add(a, uint32(UB)))
	m.StepsLeft = b - 1
	UD = Fn6436(m, UC, yK, h+28)
	a = m.M
	b = m.StepsLeft
	if UD == 0 {
		aB = dz
		goto e
	}
	Xq = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	UE = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if yL == UE {
		goto eO
	}
	yT = yL
eP:
	UM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(UM+yT<<3))) = Xq | -498216206336
	UN = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = UN + 1
	Aj = int64(*(*uint32)(unsafe.Add(a, uint32(h)+28)))
	yU = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	UO = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if yU == UO {
		goto eQ
	}
	y2 = yU
eR:
	UW = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if Aj == 0 {
		goto eS
	}
	Ak = Aj | -498216206336
eT:
	*(*int64)(unsafe.Add(a, uint32(UW+y2<<3))) = Ak
	UX = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = UX + 1
	y3 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	UY = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if y3 == UY {
		goto eU
	}
	y6 = y3
eV:
	U1 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	y7 = 1
	*(*int32)(unsafe.Add(a, uint32(U1+y6<<2))) = y7
	U2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = U2 + y7
	U3 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	Al = *(*int64)(unsafe.Add(a, uint32(U3+72)))
	mK = base.I32_wrap_i64(Al) & -2
	if Al&-4294967296 != -523986010112 {
		goto eW
	}
	g9 = 0
eX:
	if g9 == 25928760 {
		goto eY
	}
	if g9 == 25928768 {
		goto eZ
	}
	t = l0 + 4
	if g9 != 0 {
		goto e0
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = -281376192528360
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if VN == 0 {
		goto b
	}
	VO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if VO == 0 {
		goto U
	}
	hs = 0
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = 8 - hs
	zt = h + 44
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if VP != 0 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)))
	Op = *(*int32)(unsafe.Add(a, uint32(ls)+52))
	*(*int32)(unsafe.Add(a, uint32(ls)+52)) = u + -56
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ls + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Op
	Oq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Or = Fn6883(m, Oq, i, u+-48)
	a = m.M
	b = m.StepsLeft
	if Or != 0 {
		goto e3
	}
	v3 = 0
e4:
	Ou = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ov = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Ou))) = Ov
	r = v3
	q = d
	goto a
c1:
	IX = m.G0
	c = IX - 240
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	IY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	s3 = c + 224
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = s3
	ai = e + 52
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = IY
	IZ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[2])))
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+1212))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = ai
	W5 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c + 160
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = W5 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = s3
	I2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	s4 = 48
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c + s4
	fy = e + s4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fy
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I2
	s5 = c + 56
	s6 = c + 168
	s7 = c + 232
	I3 = *(*int32)(unsafe.Add(a, uint32(i)))
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)))
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)))
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)))
	s8 = *(*int32)(unsafe.Add(a, uint32(I6)+20))
	if s8 != 0 {
		goto e5
	}
e6:
	m.StepsLeft = b - 1
	I7 = Fn6978(m, e, i, s6, s5, s7)
	a = m.M
	b = m.StepsLeft
	I8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	I9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(I8))) = I9
	Ja = *(*int32)(unsafe.Add(a, uint32(c)+160))
	Jb = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(Ja))) = Jb
	if I7 != 0 {
		goto bk
	}
	f6 = 0
aI:
	On = *(*int32)(unsafe.Add(a, uint32(c)+224))
	Oo = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(On))) = Oo
	m.G0 = c + 240
	r = f6
	q = d
	goto a
c0:
	Hu = m.G0
	p = Hu - 48
	m.G0 = p
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	Hv = *(*int32)(unsafe.Add(a, uint32(ff)+56))
	*(*int32)(unsafe.Add(a, uint32(ff)+56)) = p + 20
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 25358512
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = 8
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ff | 1
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ff + 56
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = Hv
	jP = *(*int32)(unsafe.Add(a, uint32(l0)))
	jQ = *(*int32)(unsafe.Add(a, uint32(i)))
	Hw = *(*int32)(unsafe.Add(a, uint32(jQ)))
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	if Hy == 25377296 {
		goto e7
	}
	aG = jQ
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sb = *(*int32)(unsafe.Add(a, uint32(aG)))
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(sb)+4)))
	if Hz&48 != 0 {
		goto e9
	}
	sc = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	HA = *(*int32)(unsafe.Add(a, uint32(sc)+4))
	if HA != 25437567 {
		goto fa
	}
	HB = *(*int32)(unsafe.Add(a, uint32(aG&-1048576)+4))
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+672))
	HD = *(*int32)(unsafe.Add(a, uint32(sb)))
	HE = *(*int32)(unsafe.Add(a, uint32(HD)))
	if HC == HE {
		goto fb
	}
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(sc)+9)))
	if HF != 0 {
		bi = 0
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	if Q == 0 {
		bi = Q
		goto r
	}
	jR = Q & -1048576
	HG = *(*int32)(unsafe.Add(a, uint32(jR)))
	if HG != 0 {
		bi = Q
		goto r
	}
	sd = jR - -64
	HH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sd+int32(uint32(Q)>>6)&16380-256)))))
	se = int32(uint32(Q) >> 3)
	if int32(uint32(HH)>>(uint(se)%32))&1 != 0 {
		bi = Q
		goto r
	}
	sf = *(*int32)(unsafe.Add(a, uint32(jR)+32))
	HI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sf)+8))))
	if HI != 0 {
		goto fc
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(sf)+12))
	if HJ == 1 {
		bi = Q
		goto r
	}
	sg = 1
	sh = se&131071 + sg
	HK = 0
	HL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(sd+int32(uint32(sh)>>3)&32764-256)))))
	if int32(uint32(HL)>>(uint(sh)%32))&sg == HK {
		bi = Q
		goto r
	}
	m.StepsLeft = b - 1
	Fn3593(m, Q)
	a = m.M
	b = m.StepsLeft
	bi = Q
r:
	aH = bi
V:
	if aH != 0 {
		goto fd
	}
fe:
	HM = *(*int32)(unsafe.Add(a, uint32(aH)))
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	HO = *(*int32)(unsafe.Add(a, uint32(HN)))
	if HO != 25377296 {
		goto k
	}
	cQ = aH
ff:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(p))) = jP + 12
	HP = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = HP
	*(*int32)(unsafe.Add(a, uint32(jP)+12)) = p
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	jS = *(*int32)(unsafe.Add(a, uint32(bM)+88))
	HQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)))
	fg = *(*int32)(unsafe.Add(a, uint32(HR)+4))
	HS = *(*int32)(unsafe.Add(a, uint32(fg)+792))
	*(*int32)(unsafe.Add(a, uint32(fg)+792)) = HS + 1
	*(*int32)(unsafe.Add(a, uint32(bM)+88)) = fg
	HT = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	*(*int32)(unsafe.Add(a, uint32(bM)+84)) = HT
	si = *(*int32)(unsafe.Add(a, uint32(cQ+32)))
	if si != 0 {
		goto fg
	}
fh:
	jU = 1
bl:
	jV = *(*int32)(unsafe.Add(a, uint32(bM)+88))
	*(*int32)(unsafe.Add(a, uint32(bM)+88)) = jS
	if jS != 0 {
		goto fi
	}
	sq = 0
fj:
	*(*int32)(unsafe.Add(a, uint32(bM)+84)) = sq
	if jV != 0 {
		goto fk
	}
fl:
	H7 = *(*int32)(unsafe.Add(a, uint32(p)))
	H8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(H7))) = H8
	bN = 0
	if jU == bN {
		bR = bN
		goto F
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if H9 == 0 {
		goto aJ
	}
	sr = *(*int32)(unsafe.Add(a, uint32(l0)))
	Ia = *(*int32)(unsafe.Add(a, uint32(sr)+88))
	Ib = *(*int32)(unsafe.Add(a, uint32(Ia)))
	ss = -8
	st = 0
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	su = ss + 8
	Ic = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	Id = Fn1079(m, Ib, sr, su+Ic)
	a = m.M
	b = m.StepsLeft
	if Id != 0 {
		goto fn
	}
	bR = bN
F:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 25358512
	IT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	IU = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(IT))) = IU
	s2 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if s2 != 8 {
		goto fo
	}
fp:
	m.G0 = p + 48
	r = bR
	q = d
	goto a
cZ:
	F3 = m.G0
	l = F3 - 48
	m.G0 = l
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	F4 = *(*int32)(unsafe.Add(a, uint32(eV)+56))
	*(*int32)(unsafe.Add(a, uint32(eV)+56)) = l + 20
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25358512
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 8
	ri = 1
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = eV | ri
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = eV + 56
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = F4
	jv = *(*int32)(unsafe.Add(a, uint32(l0)))
	jw = *(*int32)(unsafe.Add(a, uint32(i)))
	F5 = *(*int32)(unsafe.Add(a, uint32(jw)))
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)))
	if F7 == 25377320 {
		goto fq
	}
	aE = jw
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = *(*int32)(unsafe.Add(a, uint32(aE)))
	F8 = int32(*(*uint8)(unsafe.Add(a, uint32(rj)+4)))
	if F8&48 != 0 {
		goto fs
	}
	rk = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	F9 = *(*int32)(unsafe.Add(a, uint32(rk)+4))
	if F9 != 25437567 {
		goto ft
	}
	Ga = *(*int32)(unsafe.Add(a, uint32(aE&-1048576)+4))
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+672))
	Gc = *(*int32)(unsafe.Add(a, uint32(rj)))
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	if Gb == Gd {
		goto fu
	}
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(rk)+9)))
	if Ge != 0 {
		bh = 0
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	if P == 0 {
		bh = P
		goto s
	}
	jx = P & -1048576
	Gf = *(*int32)(unsafe.Add(a, uint32(jx)))
	if Gf != 0 {
		bh = P
		goto s
	}
	rl = jx - -64
	Gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rl+int32(uint32(P)>>6)&16380-256)))))
	rm = int32(uint32(P) >> 3)
	if int32(uint32(Gg)>>(uint(rm)%32))&1 != 0 {
		bh = P
		goto s
	}
	rn = *(*int32)(unsafe.Add(a, uint32(jx)+32))
	Gh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rn)+8))))
	if Gh != 0 {
		goto fv
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(rn)+12))
	if Gi == 1 {
		bh = P
		goto s
	}
	ro = 1
	rp = rm&131071 + ro
	Gj = 0
	Gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(rl+int32(uint32(rp)>>3)&32764-256)))))
	if int32(uint32(Gk)>>(uint(rp)%32))&ro == Gj {
		bh = P
		goto s
	}
	m.StepsLeft = b - 1
	Fn3593(m, P)
	a = m.M
	b = m.StepsLeft
	bh = P
s:
	aF = bh
W:
	if aF != 0 {
		goto fw
	}
fx:
	Gl = *(*int32)(unsafe.Add(a, uint32(aF)))
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)))
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)))
	if Gn != 25377320 {
		goto k
	}
	cM = aF
fy:
	*(*int32)(unsafe.Add(a, uint32(l))) = jv + 12
	Go = *(*int32)(unsafe.Add(a, uint32(jv)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Go
	*(*int32)(unsafe.Add(a, uint32(jv)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cM
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	jy = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	Gp = *(*int32)(unsafe.Add(a, uint32(cM)))
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	cN = *(*int32)(unsafe.Add(a, uint32(Gq)+4))
	Gr = *(*int32)(unsafe.Add(a, uint32(cN)+792))
	*(*int32)(unsafe.Add(a, uint32(cN)+792)) = Gr + 1
	*(*int32)(unsafe.Add(a, uint32(bG)+88)) = cN
	Gs = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	*(*int32)(unsafe.Add(a, uint32(bG)+84)) = Gs
	rq = *(*int32)(unsafe.Add(a, uint32(cM+32)))
	if rq != 0 {
		goto fz
	}
	eX = cN
	rx = ri
fA:
	*(*int32)(unsafe.Add(a, uint32(bG)+88)) = jy
	if jy != 0 {
		goto fB
	}
	ry = 0
fC:
	*(*int32)(unsafe.Add(a, uint32(bG)+84)) = ry
	if eX != 0 {
		goto fD
	}
fE:
	GC = *(*int32)(unsafe.Add(a, uint32(l)))
	GD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(GC))) = GD
	bH = 0
	if rx == bH {
		bL = bH
		goto G
	}
	GE = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if GE == 0 {
		goto aK
	}
	rz = *(*int32)(unsafe.Add(a, uint32(l0)))
	GF = *(*int32)(unsafe.Add(a, uint32(rz)+88))
	GG = *(*int32)(unsafe.Add(a, uint32(GF)))
	rA = -8
	rB = 0
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rC = rA + 8
	GH = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	GI = Fn1079(m, GG, rz, rC+GH)
	a = m.M
	b = m.StepsLeft
	if GI != 0 {
		goto fG
	}
	bL = bH
G:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25358512
	Hq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Hr = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(Hq))) = Hr
	sa = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if sa != 8 {
		goto fH
	}
fI:
	m.G0 = l + 48
	r = bL
	q = d
	goto a
cY:
	jq = *(*int32)(unsafe.Add(a, uint32(l0)))
	FO = *(*int32)(unsafe.Add(a, uint32(jq)+52))
	*(*int32)(unsafe.Add(a, uint32(jq)+52)) = u + -56
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = jq + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = FO
	jr = 0
	FP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	FQ = Fn6883(m, FP, i, u+-48)
	a = m.M
	b = m.StepsLeft
	if FQ == jr {
		ju = jr
		goto aL
	}
	FR = m.G0
	bf = FR - 16
	m.G0 = bf
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_extend_i32_u(int32(0)) | base.I64_extend_i32_u(int32(-65531))<<32
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if FS != 0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	qj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	EB = *(*int32)(unsafe.Add(a, uint32(qj)))
	EC = *(*int32)(unsafe.Add(a, uint32(EB)))
	qk = *(*int32)(unsafe.Add(a, uint32(EC)))
	if base.B2i32(qk == 25489032)|base.B2i32(qk == 25489056) != 0 {
		goto fK
	}
	jb = qj
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cF = Fn5120(m, jb)
	a = m.M
	b = m.StepsLeft
	if cF != 0 {
		goto fM
	}
fN:
	if cF == 0 {
		goto fO
	}
	ED = *(*int32)(unsafe.Add(a, uint32(cF)))
	EE = *(*int32)(unsafe.Add(a, uint32(ED)))
	ql = *(*int32)(unsafe.Add(a, uint32(EE)))
	qm = base.B2i32(ql == 25489032) | base.B2i32(ql == 25489056)
fP:
	qn = qm
fQ:
	if qn == 0 {
		goto N
	}
	EF = m.G0
	y = EF - 48
	m.G0 = y
	EG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+477)))
	if EG == 0 {
		goto fR
	}
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if qq == 5 {
		goto fS
	}
	if uint32(qq) < 2 {
		goto bm
	}
	qr = 0
	EL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn11038(m, EL, 482, qr, 1)
	a = m.M
	b = m.StepsLeft
	jp = qr
bn:
	m.G0 = y + 48
	r = jp
	q = d
	goto a
cW:
	p5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Ec = *(*int32)(unsafe.Add(a, uint32(p5)))
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)))
	i5 = *(*int32)(unsafe.Add(a, uint32(Ed)))
	if base.B2i32(i5 == 25454080)|base.B2i32(i5 == 25454032)|base.B2i32(i5 == 25454056) != 0 {
		goto fT
	}
	i6 = p5
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cD = Fn5120(m, i6)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto fV
	}
fW:
	if cD == 0 {
		goto fX
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(cD)))
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)))
	i7 = *(*int32)(unsafe.Add(a, uint32(Ef)))
	p6 = base.B2i32(i7 == 25454080) | (base.B2i32(i7 == 25454032) | base.B2i32(i7 == 25454056))
fY:
	p7 = p6
fZ:
	if p7 == 0 {
		goto N
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Eg = *(*int32)(unsafe.Add(a, uint32(cE)))
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)))
	i8 = *(*int32)(unsafe.Add(a, uint32(Eh)))
	if base.B2i32(i8 == 25454080)|base.B2i32(i8 == 25454032)|base.B2i32(i8 == 25454056) != 0 {
		goto f0
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(p8)+4)))
	if Ei&48 != 0 {
		eG = cE
		goto aM
	}
	bE = cE
	p9 = p8
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+4))
	if Ek != 25437567 {
		eG = bE
		goto aM
	}
	El = *(*int32)(unsafe.Add(a, uint32(bE&-1048576)+4))
	Em = *(*int32)(unsafe.Add(a, uint32(El)+672))
	En = *(*int32)(unsafe.Add(a, uint32(p9)))
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	if Em == Eo {
		eG = bE
		goto aM
	}
	au = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	if au == 0 {
		goto t
	}
	i9 = au & -1048576
	Ep = *(*int32)(unsafe.Add(a, uint32(i9)))
	if Ep != 0 {
		goto t
	}
	qa = i9 - -64
	Eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qa+int32(uint32(au)>>6)&16380-256)))))
	qb = int32(uint32(au) >> 3)
	if int32(uint32(Eq)>>(uint(qb)%32))&1 != 0 {
		goto t
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+32))
	Er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ja)+8))))
	if Er != 0 {
		goto f2
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(ja)+12))
	if Ev == 1 {
		goto t
	}
	qf = 1
	qg = qb&131071 + qf
	Ew = 0
	Ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qa+int32(uint32(qg)>>3)&32764-256)))))
	if int32(uint32(Ex)>>(uint(qg)%32))&qf == Ew {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3593(m, au)
	a = m.M
	b = m.StepsLeft
t:
	qh = *(*int32)(unsafe.Add(a, uint32(au)))
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+4)))
	if Ey&48 == 0 {
		bE = au
		p9 = qh
		goto f1
	}
	eG = au
aM:
	qi = eG
f3:
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(qi+40))))
	if Ez&8 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	EA = Fn6012(m, l0, i)
	a = m.M
	b = m.StepsLeft
	r = EA
	q = d
	goto a
cV:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	DA = m.G0
	at = DA - 32
	m.G0 = at
	iY = *(*int32)(unsafe.Add(a, uint32(i)))
	DB = *(*int32)(unsafe.Add(a, uint32(iY)))
	DC = *(*int32)(unsafe.Add(a, uint32(DB)))
	DD = *(*int32)(unsafe.Add(a, uint32(DC)))
	if DD == 25457472 {
		goto f4
	}
	m.StepsLeft = b - 1
	D3 = Fn5067(m, bC, i)
	a = m.M
	b = m.StepsLeft
	cC = D3
bo:
	m.G0 = at + 32
	if cC == 0 {
		r = cu
		q = d
		goto a
	}
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+28)))
	D5 = m.G0
	bb = D5 - 16
	m.G0 = bb
	*(*int64)(unsafe.Add(a, uint32(bb))) = base.I64_extend_i32_u(D4) | base.I64_extend_i32_u(int32(-65530))<<32
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if D6 != 0 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	iW = *(*int32)(unsafe.Add(a, uint32(l0)))
	Dp = *(*int32)(unsafe.Add(a, uint32(iW)+52))
	*(*int32)(unsafe.Add(a, uint32(iW)+52)) = u + -56
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iW + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Dp
	Dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Dr = Fn6883(m, Dq, i, u+-48)
	a = m.M
	b = m.StepsLeft
	if Dr != 0 {
		goto f6
	}
	pW = 0
f7:
	Dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Dz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Dy))) = Dz
	r = pW
	q = d
	goto a
cT:
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	Di = *(*int32)(unsafe.Add(a, uint32(iV)+52))
	*(*int32)(unsafe.Add(a, uint32(iV)+52)) = u + -56
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iV + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Di
	Dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Dk = Fn6883(m, Dj, i, u+-48)
	a = m.M
	b = m.StepsLeft
	if Dk != 0 {
		goto f8
	}
	pT = 0
f9:
	Dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Dn))) = Do
	r = pT
	q = d
	goto a
cS:
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	C3 = *(*int32)(unsafe.Add(a, uint32(iQ)+52))
	*(*int32)(unsafe.Add(a, uint32(iQ)+52)) = u + -56
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iQ + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C3
	iR = 0
	C4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	C5 = Fn6883(m, C4, i, u+-48)
	a = m.M
	b = m.StepsLeft
	if C5 == iR {
		iU = iR
		goto aN
	}
	C6 = m.G0
	a8 = C6 - 16
	m.G0 = a8
	*(*int64)(unsafe.Add(a, uint32(a8))) = base.I64_extend_i32_u(int32(0)) | base.I64_extend_i32_u(int32(-65524))<<32
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if C7 != 0 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	d1 = 0
	Bo = m.G0
	f = Bo - 160
	m.G0 = f
	d2 = l0 + 236
	Bp = *(*int32)(unsafe.Add(a, uint32(i)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Bp)))
	iq = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if iq&16 == d1 {
		goto H
	}
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+8)))
	if Bq&4 != 0 {
		goto H
	}
	Br = *(*int32)(unsafe.Add(a, uint32(d3)))
	ir = *(*int32)(unsafe.Add(a, uint32(Br)))
	if base.B2i32(25493792 <= uint32(ir))&base.B2i32(uint32(ir) < 25494656) != 0 {
		goto H
	}
	is = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	if is != 0 {
		goto gb
	}
gc:
	it = iq & 15
	if it == 0 {
		eh = d1
		goto aO
	}
	oK = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	oL = 48
	if iq&oL == oL {
		goto gd
	}
	by = oK
	ea = it
	oU = d1
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = by + ea<<2
	oV = ea
	iv = by + ea<<1 + 34
	ec = oU
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if BF&8 != 0 {
		goto gg
	}
	BH = *(*int32)(unsafe.Add(a, uint32(eb+40)))
	oW = BH
gh:
	if oW&2 == 0 {
		cv = ec
		goto bp
	}
	oX = *(*int32)(unsafe.Add(a, uint32(eb)))
	if oX&7 == 4 {
		cv = ec
		goto bp
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	BI = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if oY == BI {
		goto gi
	}
	o0 = oY
gj:
	BL = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(BL+o0<<2))) = oX
	BM = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	o1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = BM + o1
	cv = ec + o1
bp:
	o2 = oV - 1
	if o2 != 0 {
		eb = eb - 4
		oV = o2
		iv = iv - 2
		ec = cv
		goto gf
	}
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if BN&16 == 0 {
		eh = cv
		goto aO
	}
	BO = *(*int32)(unsafe.Add(a, uint32(by)+36))
	by = BO
	ea = 8
	oU = cv
	goto ge
gk:
	r = aC
	q = d
	goto a
f:
	m.G0 = f + 160
	goto gk
X:
	WL = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Cl = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if pm == Cl {
		goto gl
	}
	pu = pm
gm:
	Ct = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(Ct+pu<<3))) = WL | -498216206336
	Cu = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Cu + 1
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	Cv = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if pv == Cv {
		goto gn
	}
	py = pv
gp:
	Cy = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(Cy+py<<2))) = ej
	Cz = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	pz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = Cz + pz
	if oJ == pz {
		goto gq
	}
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = -281440616972288
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if CP == 0 {
		goto b
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if CQ == 0 {
		goto d
	}
	ae = l0 + 4
	eu = 0
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 8 - eu
	pI = f + 12
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if CR != 0 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Cc = *(*int32)(unsafe.Add(a, uint32(i)))
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(Cd-12)))
	if ei == 0 {
		ej = eh
		goto X
	}
	pf = 1
	iA = ei<<3 - 8
	pg = ei
	iB = ei<<(uint(pf)%32) - pf
	iC = eh
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(i)))
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+12))
	zN = *(*int64)(unsafe.Add(a, uint32(Cf+iA)))
	zO = zN & -4294967296
	if base.B2i32(base.I32_wrap_i64(zN) == 1)|base.B2i32(zO != -506806140928) == 0 {
		goto gu
	}
	if zO != -506806140928 {
		goto gv
	}
	iD = iC
gw:
	pl = pg - 1
	if pl != 0 {
		iA = iA - 8
		pg = pl
		iB = iB - 2
		iC = iD
		goto gt
	}
	ej = iD
	goto X
H:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	BP = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	*(*int32)(unsafe.Add(a, uint32(ed)+56)) = f + 16
	zM = 34359738368
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = zM
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25358704
	iw = f + 40
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = iw
	o3 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ed | o3
	o4 = 56
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ed + o4
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = BP
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	BQ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	BR = *(*int32)(unsafe.Add(a, uint32(i)))
	o5 = f + 72
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = o5
	*(*int64)(unsafe.Add(a, uint32(f)+128)) = 0
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = ee
	BS = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	*(*int32)(unsafe.Add(a, uint32(a1)+56)) = f + 100
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = a1 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = BR
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = BQ
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = zM
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = 27
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = a1 | o3
	o6 = 25361960
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = o6
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = a1 + o4
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = BS
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = ee
	*(*int32)(unsafe.Add(a, uint32(f)+147)) = ee
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ee
	m.StepsLeft = b - 1
	BT = Fn6680(m, o5, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = o6
	BU = *(*int32)(unsafe.Add(a, uint32(f)+100))
	BV = *(*int32)(unsafe.Add(a, uint32(f)+104))
	*(*int32)(unsafe.Add(a, uint32(BU))) = BV
	o7 = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o7 != 0 {
		goto gx
	}
gy:
	BW = *(*int32)(unsafe.Add(a, uint32(f)+72))
	BX = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(BW))) = BX
	if BT == 0 {
		goto bq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ix != 0 {
		goto gz
	}
	iz = 0
gA:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25358724
	B6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(B6))) = B7
	pd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if pd == iw {
		ej = iz
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, pd)
	a = m.M
	b = m.StepsLeft
	ej = iz
	goto X
gb:
	Bs = *(*int32)(unsafe.Add(a, uint32(is)+12))
	if Bs != 0 {
		goto H
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(is)+8))
	if Bt != 0 {
		goto H
	}
	goto gc
gd:
	bx = oK
	d4 = it
	d5 = d1
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = d4 - 1
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if Bu&8 != 0 {
		goto gC
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(bx+oM<<2)+44))
	oN = Bw
gD:
	if oN&2 == 0 {
		d6 = d5
		goto br
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bx+d4<<2)))
	if oO&7 == 4 {
		d6 = d5
		goto br
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Bx = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if oP == Bx {
		goto gE
	}
	oR = oP
gF:
	BA = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(BA+oR<<2))) = oO
	BB = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	oS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = BB + oS
	d6 = d5 + oS
br:
	d7 = bx
	iu = d4
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iu) <= 1 {
		goto gH
	}
	d8 = d7
	d9 = iu - 1
gI:
	oT = 2
	BE = *(*int32)(unsafe.Add(a, uint32(d9<<(uint(oT)%32)+d8)))
	if BE == oT {
		d7 = d8
		iu = d9
		goto gG
	}
	bx = d8
	d4 = d9
	d5 = d6
	goto gB
gC:
	Bv = int32(*(*uint16)(unsafe.Add(a, uint32(bx+oM<<1)+36)))
	oN = Bv
	goto gD
gE:
	oQ = 0
	m.StepsLeft = b - 1
	By = Fn1084(m, d2, 1)
	a = m.M
	b = m.StepsLeft
	if By == oQ {
		aC = oQ
		goto f
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	oR = Bz
	goto gF
gH:
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if BC&16 == 0 {
		eh = d6
		goto aO
	}
	BD = *(*int32)(unsafe.Add(a, uint32(d7)+36))
	d8 = BD
	d9 = 8
	goto gI
gg:
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(iv))))
	oW = BG
	goto gh
gi:
	oZ = 0
	m.StepsLeft = b - 1
	BJ = Fn1084(m, d2, 1)
	a = m.M
	b = m.StepsLeft
	if BJ == oZ {
		aC = oZ
		goto f
	}
	BK = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	o0 = BK
	goto gj
gx:
	m.StepsLeft = b - 1
	Fn1062(m, o7)
	a = m.M
	b = m.StepsLeft
	goto gy
gJ:
	Ca = m.G0
	eg = Ca - 16
	m.G0 = eg
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = o8
	*(*int32)(unsafe.Add(a, uint32(eg))) = ef
	m.StepsLeft = b - 1
	Cb = Fn10873(m, 8584077, eg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Cb
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25358724
	B8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(B8))) = B9
	pe = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if iw != pe {
		goto gK
	}
gL:
	aC = 0
	goto f
gz:
	ef = ix - 1
	iy = ix<<2 - 4
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(o8) <= uint32(ef) {
		goto gJ
	}
	BY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	BZ = *(*int32)(unsafe.Add(a, uint32(BY+iy)))
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	B0 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if o9 == B0 {
		goto gN
	}
	pa = o9
gO:
	B3 = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(B3+pa<<2))) = BZ
	B4 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	pb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = B4 + pb
	pc = ef - pb
	if pc != -1 {
		ef = pc
		iy = iy - 4
		goto gM
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	iz = B5
	goto gA
gN:
	m.StepsLeft = b - 1
	B1 = Fn1084(m, d2, 1)
	a = m.M
	b = m.StepsLeft
	if B1 == 0 {
		goto bq
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	pa = B2
	goto gO
gK:
	m.StepsLeft = b - 1
	Fn1062(m, pe)
	a = m.M
	b = m.StepsLeft
	goto gL
gu:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Cg = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if ph == Cg {
		goto gP
	}
	pj = ph
gQ:
	Cj = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(Cj+pj<<2))) = iB
	Ck = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	pk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = Ck + pk
	iD = iC + pk
	goto gw
gP:
	pi = 0
	m.StepsLeft = b - 1
	Ch = Fn1084(m, d2, 1)
	a = m.M
	b = m.StepsLeft
	if Ch == pi {
		aC = pi
		goto f
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	pj = Ci
	goto gQ
gl:
	A = l0 + 120
	pn = l0 + 144
	Cm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Cm == pn {
		iH = 16
		goto gR
	}
	iE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if iE == 0 {
		goto gS
	}
	if 134217727 < uint32(iE) {
		bz = 0
		goto bs
	}
	iF = 1
	po = iE << (uint(iF) % 32)
	pp = po << 3
	bz = base.B2i32(7 < uint32(iF<<(uint(0-base.I32_clz(pp-iF))%32)-pp)) | po
bs:
	if bz == 0 {
		goto gT
	}
	Co = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Co != pn {
		goto gU
	}
	iH = bz
gR:
	m.StepsLeft = b - 1
	ek = Fn163(m, A, iH)
	a = m.M
	b = m.StepsLeft
	if ek != 0 {
		goto gV
	}
gW:
	iJ = base.B2i32(ek != 0)
bt:
	if iJ == 0 {
		aC = 0
		goto f
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	pu = Cs
	goto gm
gU:
	m.StepsLeft = b - 1
	em = Fn163(m, A, bz)
	a = m.M
	b = m.StepsLeft
	if em != 0 {
		goto gX
	}
gY:
	iJ = base.B2i32(em != 0)
	goto bt
gS:
	bz = 1
	goto bs
gT:
	iG = *(*int32)(unsafe.Add(a, uint32(A)))
	if iG&1 != 0 {
		goto gZ
	}
	Cn = 1
	*(*uint8)(unsafe.Add(a, uint32(iG)+74)) = uint8(Cn)
g0:
	iJ = 0
	goto bt
gZ:
	m.StepsLeft = b - 1
	Fn6732(m, iG&-2)
	a = m.M
	b = m.StepsLeft
	goto g0
gV:
	pq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Cp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	el = 0
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = el + pq
	if !(uint32(pr) < uint32(pq+Cp<<3)) {
		*(*int32)(unsafe.Add(a, uint32(A)+16)) = iH
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = ek
		goto gW
	}
	WM = *(*int64)(unsafe.Add(a, uint32(pr)))
	*(*int64)(unsafe.Add(a, uint32(el+ek))) = WM
	el = el + 8
	goto g1
gX:
	ps = *(*int32)(unsafe.Add(a, uint32(A)+4))
	en = 0
	iI = ps
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = en + ps
	Cq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if !(uint32(pt) < uint32(iI+Cq<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, iI)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(A)+16)) = bz
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = em
		goto gY
	}
	WN = *(*int64)(unsafe.Add(a, uint32(pt)))
	*(*int64)(unsafe.Add(a, uint32(en+em))) = WN
	Cr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	en = en + 8
	iI = Cr
	goto g2
gn:
	pw = 1
	px = 3
	m.StepsLeft = b - 1
	Cw = Fn11042(m, l0+208, pw, 2, px, px, 268435455, 4, pw)
	a = m.M
	b = m.StepsLeft
	if Cw == 0 {
		aC = 0
		goto f
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	py = Cx
	goto gp
gq:
	pA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = 0
	m.StepsLeft = b - 1
	CA = Fn1138(m, pA, i, f+72)
	a = m.M
	b = m.StepsLeft
	if CA != 0 {
		goto g3
	}
g4:
	aC = 0
	goto f
g5:
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = zP | -281444911939584
	CB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if CB == 0 {
		goto b
	}
	CC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if CC == 0 {
		goto d
	}
	ad = l0 + 4
	eo = 0
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = 8 - eo
	pB = f + 12
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if CD != 0 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	zP = *(*int64)(unsafe.Add(a, uint32(f)+72))
	if uint64(zP) < 4294967296 {
		goto g5
	}
	m.StepsLeft = b - 1
	Fn11038(m, pA, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto g4
bu:
	aC = base.B2i32(bA != 0)
	goto f
g8:
	CO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, CO)
	a = m.M
	b = m.StepsLeft
	goto bu
Y:
	if bA != 0 {
		goto g9
	}
	goto g8
ha:
	m.StepsLeft = b - 1
	Fn1062(m, es)
	a = m.M
	b = m.StepsLeft
	bA = 0
	goto Y
hb:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if cw == 0 {
		goto hc
	}
	pC = l0 + 8
	eq = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if eq == 0 {
		goto bv
	}
	CE = *(*int32)(unsafe.Add(a, uint32(pC)))
	iK = CE + eq*12
	iL = *(*int32)(unsafe.Add(a, uint32(iK-4)))
	pD = iK - 8
	cx = *(*int32)(unsafe.Add(a, uint32(pD)))
	if uint32(iL) < uint32(cx) {
		goto hb
	}
	if cx == iL {
		goto bv
	}
	pE = iL - cx
	if uint32(pE) < uint32(ep) {
		goto hd
	}
	er = ep
he:
	*(*int32)(unsafe.Add(a, uint32(pD))) = er + cx
	CF = *(*int32)(unsafe.Add(a, uint32(iK-12)))
	CG = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = CG + er
	*(*int32)(unsafe.Add(a, uint32(pB))) = er
	bA = CF + cx
	goto Y
bv:
	m.StepsLeft = b - 1
	es = Fn1061(m, cw)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto hf
	}
	CH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if CH == eq {
		goto hg
	}
	pF = eq
hh:
	CK = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iM = CK + pF*12
	*(*int32)(unsafe.Add(a, uint32(iM)+8)) = cw
	if uint32(cw) < uint32(ep) {
		goto hi
	}
	et = ep
hj:
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(iM))) = es
	CL = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = CL + 1
	CM = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = CM + et
	*(*int32)(unsafe.Add(a, uint32(pB))) = et
	bA = es
	goto Y
hd:
	er = pE
	goto he
hf:
	bA = 0
	goto Y
hg:
	m.StepsLeft = b - 1
	CI = Fn2399(m, pC)
	a = m.M
	b = m.StepsLeft
	if CI == 0 {
		goto ha
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	pF = CJ
	goto hh
hi:
	et = cw
	goto hj
g9:
	pG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if pG != 0 {
		goto hk
	}
hl:
	CN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	pH = CN + eo
	if uint32(pH) < 8 {
		eo = pH
		goto g6
	}
	goto bu
hk:
	base.MemoryCopy(m, bA, f+72+eo, pG)
	goto hl
bw:
	aC = base.B2i32(bB != 0)
	goto f
hm:
	C2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, C2)
	a = m.M
	b = m.StepsLeft
	goto bw
Z:
	if bB != 0 {
		goto hn
	}
	goto hm
ho:
	m.StepsLeft = b - 1
	Fn1062(m, ey)
	a = m.M
	b = m.StepsLeft
	bB = 0
	goto Z
hp:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
gs:
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if cy == 0 {
		goto hq
	}
	pJ = l0 + 8
	ew = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if ew == 0 {
		goto bx
	}
	CS = *(*int32)(unsafe.Add(a, uint32(pJ)))
	iN = CS + ew*12
	iO = *(*int32)(unsafe.Add(a, uint32(iN-4)))
	pK = iN - 8
	cz = *(*int32)(unsafe.Add(a, uint32(pK)))
	if uint32(iO) < uint32(cz) {
		goto hp
	}
	if cz == iO {
		goto bx
	}
	pL = iO - cz
	if uint32(pL) < uint32(ev) {
		goto hr
	}
	ex = ev
hs:
	*(*int32)(unsafe.Add(a, uint32(pK))) = ex + cz
	CT = *(*int32)(unsafe.Add(a, uint32(iN-12)))
	CU = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = CU + ex
	*(*int32)(unsafe.Add(a, uint32(pI))) = ex
	bB = CT + cz
	goto Z
bx:
	m.StepsLeft = b - 1
	ey = Fn1061(m, cy)
	a = m.M
	b = m.StepsLeft
	if ey == 0 {
		goto ht
	}
	CV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if CV == ew {
		goto hu
	}
	pM = ew
hv:
	CY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iP = CY + pM*12
	*(*int32)(unsafe.Add(a, uint32(iP)+8)) = cy
	if uint32(cy) < uint32(ev) {
		goto hw
	}
	ez = ev
hx:
	*(*int32)(unsafe.Add(a, uint32(iP)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(iP))) = ey
	CZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = CZ + 1
	C0 = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = C0 + ez
	*(*int32)(unsafe.Add(a, uint32(pI))) = ez
	bB = ey
	goto Z
hr:
	ex = pL
	goto hs
ht:
	bB = 0
	goto Z
hu:
	m.StepsLeft = b - 1
	CW = Fn2399(m, pJ)
	a = m.M
	b = m.StepsLeft
	if CW == 0 {
		goto ho
	}
	CX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	pM = CX
	goto hv
hw:
	ez = cy
	goto hx
hn:
	pN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if pN != 0 {
		goto hy
	}
hz:
	C1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	pO = C1 + eu
	if uint32(pO) < 8 {
		eu = pO
		goto gr
	}
	goto bw
hy:
	base.MemoryCopy(m, bB, f+72+eu, pN)
	goto hz
aN:
	Dg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Dg))) = Dh
	r = iU
	q = d
	goto a
hA:
	if base.B2i32(iS != 0) == 0 {
		iU = iR
		goto aN
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint64(m0) < 18446743528248705024 {
		goto hB
	}
	hC = base.F64_convert_i32_s(base.I32_wrap_i64(m0))
hC:
	Db = m.G0
	a9 = Db - 16
	m.G0 = a9
	if base.F64_ne(hC, hC) != 0 {
		goto hD
	}
	An = hC
hE:
	*(*float64)(unsafe.Add(a, uint32(a9))) = An
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Dc != 0 {
		goto hF
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	C8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C8 == 0 {
		goto hG
	}
	eA = 0
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	iS = Fn2400(m, l0+4, 8-eA, a8+12)
	a = m.M
	b = m.StepsLeft
	if iS != 0 {
		goto hI
	}
	Da = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Da)
	a = m.M
	b = m.StepsLeft
hJ:
	m.G0 = a8 + 16
	goto hA
hI:
	pP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if pP != 0 {
		goto hK
	}
hL:
	C9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	pQ = C9 + eA
	if uint32(pQ) < 8 {
		eA = pQ
		goto hH
	}
	goto hJ
hK:
	base.MemoryCopy(m, iS, eA+a8, pP)
	goto hL
hB:
	hC = base.F64_reinterpret_i64(m0)
	goto hC
hM:
	iU = base.B2i32(iT != 0)
	goto aN
hD:
	An = math.Float64frombits(uint64(0x7ff8000000000000))
	goto hE
hN:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
hF:
	Dd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Dd == 0 {
		goto hN
	}
	eB = 0
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	iT = Fn2400(m, l0+4, 8-eB, a9+12)
	a = m.M
	b = m.StepsLeft
	if iT != 0 {
		goto hP
	}
	Df = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Df)
	a = m.M
	b = m.StepsLeft
hQ:
	m.G0 = a9 + 16
	goto hM
hP:
	pR = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if pR != 0 {
		goto hR
	}
hS:
	De = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	pS = De + eB
	if uint32(pS) < 8 {
		eB = pS
		goto hO
	}
	goto hQ
hR:
	base.MemoryCopy(m, iT, a9+eB, pR)
	goto hS
f8:
	Dl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Dm = Fn6007(m, l0, -65525, Dl)
	a = m.M
	b = m.StepsLeft
	pT = Dm
	goto f9
f6:
	Ds = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Dt = m.G0
	ba = Dt - 16
	m.G0 = ba
	*(*int64)(unsafe.Add(a, uint32(ba))) = base.I64_extend_i32_u(base.B2i32(Ds != 0)) | base.I64_extend_i32_u(int32(-65526))<<32
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Du != 0 {
		goto hT
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
hU:
	pW = base.B2i32(iX != 0)
	goto f7
hV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
hT:
	Dv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Dv == 0 {
		goto hV
	}
	eC = 0
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	iX = Fn2400(m, l0+4, 8-eC, ba+12)
	a = m.M
	b = m.StepsLeft
	if iX != 0 {
		goto hX
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Dx)
	a = m.M
	b = m.StepsLeft
hY:
	m.G0 = ba + 16
	goto hU
hX:
	pU = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if pU != 0 {
		goto hZ
	}
h0:
	Dw = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	pV = Dw + eC
	if uint32(pV) < 8 {
		eC = pV
		goto hW
	}
	goto hY
hZ:
	base.MemoryCopy(m, iX, eC+ba, pU)
	goto h0
f4:
	zQ = *(*int64)(unsafe.Add(a, uint32(iY+40)))
	if zQ&-4294967296 != -523986010112 {
		goto h1
	}
	pX = 24
	WO = *(*int64)(unsafe.Add(a, uint32(iY+pX)))
	DE = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = at + 12
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bC + pX
	*(*uint32)(unsafe.Add(a, uint32(at)+20)) = uint32(WO)
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = DE
	DF = *(*int32)(unsafe.Add(a, uint32(bC)+84))
	DG = *(*int32)(unsafe.Add(a, uint32(DF)+1856))
	DH = *(*int32)(unsafe.Add(a, uint32(i)))
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(DH+32))))
	m.StepsLeft = b - 1
	iZ = Fn5545(m, DG, bC, at+20, DI)
	a = m.M
	b = m.StepsLeft
	if iZ != 0 {
		goto h2
	}
h3:
	D1 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	D2 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(D1))) = D2
	cC = iZ
	goto bo
h1:
	cC = base.I32_wrap_i64(zQ)
	goto bo
h2:
	eD = *(*int32)(unsafe.Add(a, uint32(i)))
	zR = -502511173632
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = base.I64_extend_i32_u(iZ) | zR
	cA = 3
	pY = eD + 40
	zS = *(*int64)(unsafe.Add(a, uint32(pY)))
	if uint64(zS) < uint64(zR) {
		goto I
	}
	cB = base.I32_wrap_i64(zS)
	eE = cB & -1048576
	DJ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if DJ != 0 {
		goto I
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(eE)+32))
	DK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i0)+8))))
	if DK == 0 {
		goto I
	}
	DL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eE+int32(uint32(cB)>>6)&16380-192)))))
	if int32(uint32(DL)>>(uint(int32(uint32(cB)>>3))%32))&1 != 0 {
		goto I
	}
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+16)))
	if DM == 1 {
		goto h4
	}
h5:
	DR = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(cB&-4096)+4)))
	DT = *(*int32)(unsafe.Add(a, uint32(DS<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, DR, cB, DT)
	a = m.M
	b = m.StepsLeft
I:
	m1 = *(*int64)(unsafe.Add(a, uint32(at+24)))
	*(*int64)(unsafe.Add(a, uint32(pY))) = m1
	if uint64(m1) < 18446743571198377984 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(m1)&-1048576)))
	if z == 0 {
		goto u
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(z)+188))
	if pZ != eD {
		goto aP
	}
	bD = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if uint32(cA) < uint32(bD) {
		goto h6
	}
	DV = *(*int32)(unsafe.Add(a, uint32(z)+196))
	p1 = DV + bD
	if uint32(p1) < uint32(cA) {
		goto aP
	}
	i1 = 4
	i2 = p1
h7:
	if uint32(cA) < uint32(bD) {
		goto h8
	}
	i3 = bD
h9:
	*(*int32)(unsafe.Add(a, uint32(z)+192)) = i3
	if uint32(i1) < uint32(i2) {
		goto ia
	}
	p2 = i1
ib:
	*(*int32)(unsafe.Add(a, uint32(z)+196)) = p2 - i3
ic:
	goto h3
h4:
	DN = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	DO = *(*int32)(unsafe.Add(a, uint32(DN)+68))
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP+172)))
	if DO != DQ {
		goto I
	}
	goto h5
id:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto ic
aP:
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if DW != 1 {
		goto u
	}
	DX = *(*int32)(unsafe.Add(a, uint32(eD&-1048576)))
	if DX != 0 {
		goto u
	}
	if pZ != 0 {
		goto ie
	}
ig:
	*(*int32)(unsafe.Add(a, uint32(z)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+192)) = cA
	*(*int32)(unsafe.Add(a, uint32(z)+188)) = eD
	DZ = *(*int32)(unsafe.Add(a, uint32(z)+172))
	D0 = *(*int32)(unsafe.Add(a, uint32(z)+184))
	if uint32(DZ) < uint32(D0) {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3388(m, z, 21)
	a = m.M
	b = m.StepsLeft
	goto u
h6:
	p0 = 4
	if uint32(p0) < uint32(bD) {
		goto aP
	}
	DU = *(*int32)(unsafe.Add(a, uint32(z)+196))
	i1 = p0
	i2 = DU + bD
	goto h7
h8:
	i3 = cA
	goto h9
ia:
	p2 = i2
	goto ib
ie:
	m.StepsLeft = b - 1
	DY = Fn1126(m, z+160, z+188)
	a = m.M
	b = m.StepsLeft
	if DY == 0 {
		goto id
	}
	goto ig
ih:
	if base.B2i32(i4 != 0) == 0 {
		r = cu
		q = d
		goto a
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.StepsLeft = b - 1
	Eb = Fn6007(m, l0, -65532, Ea)
	a = m.M
	b = m.StepsLeft
	r = Eb
	q = d
	goto a
ii:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
f5:
	D7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D7 == 0 {
		goto ii
	}
	eF = 0
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	i4 = Fn2400(m, l0+4, 8-eF, bb+12)
	a = m.M
	b = m.StepsLeft
	if i4 != 0 {
		goto ik
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, D9)
	a = m.M
	b = m.StepsLeft
il:
	m.G0 = bb + 16
	goto ih
ik:
	p3 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if p3 != 0 {
		goto im
	}
in:
	D8 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	p4 = D8 + eF
	if uint32(p4) < 8 {
		eF = p4
		goto ij
	}
	goto il
im:
	base.MemoryCopy(m, i4, eF+bb, p3)
	goto in
fT:
	p6 = 1
	goto fY
fV:
	if i6 != cD {
		i6 = cD
		goto fU
	}
	goto fW
fX:
	p7 = 0
	goto fZ
f0:
	qi = cE
	goto f3
f2:
	Es = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	qc = 7
	qd = au & qc
	if qd == qc {
		goto io
	}
	qe = qd
ip:
	m.StepsLeft = b - 1
	Fn3508(m, Es, au&-8, qe)
	a = m.M
	b = m.StepsLeft
	goto t
io:
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(au&-4096)+4)))
	Eu = *(*int32)(unsafe.Add(a, uint32(Et<<2)+uint32(_consts[3])))
	qe = Eu
	goto ip
fK:
	qm = 1
	goto fP
fM:
	if jb != cF {
		jb = cF
		goto fL
	}
	goto fN
fO:
	qn = 0
	goto fQ
fR:
	qo = *(*int32)(unsafe.Add(a, uint32(l0)))
	EH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	EI = *(*int32)(unsafe.Add(a, uint32(qo)+88))
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(EI)+44)))
	if EJ != 0 {
		goto iq
	}
	qp = 7
ir:
	EK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn11204(m, qo, EH, qp, EK, 8462551)
	a = m.M
	b = m.StepsLeft
	jp = 0
	goto bn
iq:
	qp = 8
	goto ir
bm:
	jc = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	EM = *(*int32)(unsafe.Add(a, uint32(eH)))
	EN = *(*int32)(unsafe.Add(a, uint32(EM)))
	qs = *(*int32)(unsafe.Add(a, uint32(EN)))
	if qs == 25489032 {
		goto is
	}
	if qs == 25489056 {
		goto it
	}
	aD = eH
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = *(*int32)(unsafe.Add(a, uint32(aD)))
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(qt)+4)))
	if EO&48 != 0 {
		goto iv
	}
	qu = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	EP = *(*int32)(unsafe.Add(a, uint32(qu)+4))
	if EP != 25437567 {
		goto iw
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(aD&-1048576)+4))
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+672))
	ES = *(*int32)(unsafe.Add(a, uint32(qt)))
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	if ER == ET {
		goto ix
	}
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(qu)+9)))
	if EU != 0 {
		bc = 0
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	if O == 0 {
		bc = O
		goto v
	}
	jd = O & -1048576
	EV = *(*int32)(unsafe.Add(a, uint32(jd)))
	if EV != 0 {
		bc = O
		goto v
	}
	qv = jd - -64
	EW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qv+int32(uint32(O)>>6)&16380-256)))))
	qw = int32(uint32(O) >> 3)
	if int32(uint32(EW)>>(uint(qw)%32))&1 != 0 {
		bc = O
		goto v
	}
	qx = *(*int32)(unsafe.Add(a, uint32(jd)+32))
	EX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qx)+8))))
	if EX != 0 {
		goto iy
	}
	EY = *(*int32)(unsafe.Add(a, uint32(qx)+12))
	if EY == 1 {
		bc = O
		goto v
	}
	qy = 1
	qz = qw&131071 + qy
	EZ = 0
	E0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qv+int32(uint32(qz)>>3)&32764-256)))))
	if int32(uint32(E0)>>(uint(qz)%32))&qy == EZ {
		bc = O
		goto v
	}
	m.StepsLeft = b - 1
	Fn3593(m, O)
	a = m.M
	b = m.StepsLeft
	bc = O
v:
	ax = bc
aa:
	if ax != 0 {
		goto iz
	}
iA:
	E1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)))
	qA = *(*int32)(unsafe.Add(a, uint32(E2)))
	if qA == 25489032 {
		cG = ax
		goto aQ
	}
	if qA != 25489056 {
		goto k
	}
	cG = ax
aQ:
	E3 = *(*int32)(unsafe.Add(a, uint32(jc)+12))
	*(*int32)(unsafe.Add(a, uint32(jc)+12)) = y + 20
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = jc + 12
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = E3
	E4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	qC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if qB == E4 {
		goto iB
	}
	qJ = qB
iC:
	E7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(E7+qJ<<2))) = cH
	E8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = E8 + 1
	E9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)+4))))
	if E9 == 0 {
		goto iD
	}
iE:
	Ap++
	if Ap&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)+4))))
	qK = jh + 1
	if qK == 0 {
		goto iF
	}
	Fa = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cH)+4)), base.Ui32(jh), base.Ui32(qK)))
	if Fa != jh {
		goto iE
	}
	qL = *(*int32)(unsafe.Add(a, uint32(y)+28))
	Fb = *(*int32)(unsafe.Add(a, uint32(qL)))
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cH
	WP = int64(*(*uint32)(unsafe.Add(a, uint32(qL+24))))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = WP
	if Fd == 25489056 {
		goto iG
	}
	zT = -281359012593664
iH:
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = zT
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Fe == 0 {
		goto b
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Ff == 0 {
		goto d
	}
	af = l0 + 4
	eJ = 0
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = 8 - eJ
	qM = y + 44
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if Fg != 0 {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 1
	goto bm
is:
	cG = eH
	goto aQ
it:
	cG = eH
	goto aQ
iv:
	ax = aD
	goto aa
iw:
	ax = aD
	goto aa
ix:
	ax = aD
	goto aa
iy:
	m.StepsLeft = b - 1
	Fn3537(m, O)
	a = m.M
	b = m.StepsLeft
	ax = O
	goto aa
iz:
	if ax != aD {
		aD = ax
		goto iu
	}
	goto iA
h:
	FM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	FN = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(FM))) = FN
	jp = be
	goto bn
iK:
	FL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, FL)
	a = m.M
	b = m.StepsLeft
	be = 0
	goto h
iL:
	rd = 0
	FJ = m.G0
	eS = FJ - 16
	m.G0 = eS
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = rd
	*(*int32)(unsafe.Add(a, uint32(eS))) = rd
	m.StepsLeft = b - 1
	FK = Fn10873(m, 8584077, eS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = FK
	base.Wasm_trap_unreachable()
	for {
	}
iD:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
iM:
	m.StepsLeft = b - 1
	Fn6684(m, qC)
	a = m.M
	b = m.StepsLeft
	be = 0
	goto h
iB:
	bd = l0 + 56
	qD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if qD != 4 {
		goto iN
	}
	m.StepsLeft = b - 1
	je = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if je == 0 {
		goto iO
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qE = E5 << 2
	if qE != 0 {
		goto iP
	}
iQ:
	qF = 1
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = qF
	*(*int32)(unsafe.Add(a, uint32(bd))) = je
	cI = qF
ab:
	if cI == 0 {
		goto iM
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	qJ = E6
	goto iC
by:
	m.StepsLeft = b - 1
	qI = Fn1064(m, qD, jg<<2)
	a = m.M
	b = m.StepsLeft
	if qI == 0 {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = jg
	*(*int32)(unsafe.Add(a, uint32(bd))) = qI
	cI = 1
	goto ab
iS:
	jf = 1
	qG = 3
	qH = eI << (uint(qG) % 32)
	jg = eI<<(uint(jf)%32) | base.B2i32(uint32(qG) < uint32(jf<<(uint(0-base.I32_clz(qH-jf))%32)-qH))
	goto by
iN:
	eI = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if eI == 0 {
		jg = 1
		goto by
	}
	if uint32(eI) <= 268435455 {
		goto iS
	}
	cI = 0
	goto ab
iO:
	cI = 0
	goto ab
iP:
	base.MemoryCopy(m, je, int32(4), qE)
	goto iQ
iR:
	cI = 0
	goto ab
iF:
	ra = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ra == 0 {
		goto iL
	}
	rb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ra - rb
	rc = 0
	m.StepsLeft = b - 1
	Fn11038(m, qC, 480, rc, rb)
	a = m.M
	b = m.StepsLeft
	be = rc
	goto h
iG:
	zT = -281320357888000
	goto iH
iT:
	jl = 0
	jm = 8
	Fr = m.G0
	bF = Fr - 16
	m.G0 = bF
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Fs != 0 {
		goto iU
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if cL == 0 {
		goto iK
	}
	qR = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if qR != 0 {
		goto iV
	}
iW:
	Fq = *(*int32)(unsafe.Add(a, uint32(y)+44))
	qS = Fq + eJ
	if uint32(qS) < 8 {
		eJ = qS
		goto iI
	}
	goto iT
iX:
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
	cL = 0
	goto ac
iY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
iZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
iJ:
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+32))
	if cJ == 0 {
		goto iZ
	}
	qN = l0 + 8
	eL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if eL == 0 {
		goto bz
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(qN)))
	ji = Fh + eL*12
	jj = *(*int32)(unsafe.Add(a, uint32(ji-4)))
	qO = ji - 8
	cK = *(*int32)(unsafe.Add(a, uint32(qO)))
	if uint32(jj) < uint32(cK) {
		goto iY
	}
	if cK == jj {
		goto bz
	}
	qP = jj - cK
	if uint32(qP) < uint32(eK) {
		goto i0
	}
	eM = eK
i1:
	*(*int32)(unsafe.Add(a, uint32(qO))) = eM + cK
	Fi = *(*int32)(unsafe.Add(a, uint32(ji-12)))
	Fj = *(*int32)(unsafe.Add(a, uint32(af)+28))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = Fj + eM
	*(*int32)(unsafe.Add(a, uint32(qM))) = eM
	cL = Fi + cK
	goto ac
bz:
	m.StepsLeft = b - 1
	eN = Fn1061(m, cJ)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		goto i2
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if Fk == eL {
		goto i3
	}
	qQ = eL
i4:
	Fn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jk = Fn + qQ*12
	*(*int32)(unsafe.Add(a, uint32(jk)+8)) = cJ
	if uint32(cJ) < uint32(eK) {
		goto i5
	}
	eO = eK
i6:
	*(*int32)(unsafe.Add(a, uint32(jk)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(jk))) = eN
	Fo = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = Fo + 1
	Fp = *(*int32)(unsafe.Add(a, uint32(af)+28))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = Fp + eO
	*(*int32)(unsafe.Add(a, uint32(qM))) = eO
	cL = eN
	goto ac
i0:
	eM = qP
	goto i1
i2:
	cL = 0
	goto ac
i3:
	m.StepsLeft = b - 1
	Fl = Fn2399(m, qN)
	a = m.M
	b = m.StepsLeft
	if Fl == 0 {
		goto iX
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(af)+8))
	qQ = Fm
	goto i4
i5:
	eO = cJ
	goto i6
iV:
	base.MemoryCopy(m, cL, y+32+eJ, qR)
	goto iW
i7:
	if qX == 0 {
		be = jl
		goto h
	}
	qY = 16
	qZ = 4
	Fy = m.G0
	ay = Fy - qY
	m.G0 = ay
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Fz != 0 {
		goto i8
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.G0 = bF + 16
	goto i7
i9:
	Fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Fx)
	a = m.M
	b = m.StepsLeft
	qX = 0
	goto bA
ja:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
jb:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
jc:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	Ft = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Ft == 0 {
		goto jc
	}
	qT = l0 + 4
	eP = jl
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qU = Fn2400(m, qT, jm-eP, bF)
	a = m.M
	b = m.StepsLeft
	if qU == 0 {
		goto i9
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if qV != 0 {
		goto je
	}
jf:
	Fu = *(*int32)(unsafe.Add(a, uint32(bF)))
	qW = Fu + eP
	if uint32(qW) < uint32(jm) {
		eP = qW
		goto jd
	}
	*(*int64)(unsafe.Add(a, uint32(bF))) = 0
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(qT))))
	if Fv == 0 {
		goto jb
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Fw == 0 {
		goto ja
	}
	qX = 1
	goto bA
je:
	base.MemoryCopy(m, qU, y+jm+eP, qV)
	goto jf
jg:
	if q7 == 0 {
		be = jl
		goto h
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if q8 == 0 {
		goto bB
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+28))
	if q9 == 0 {
		goto bB
	}
	jo = 0
	FG = *(*int32)(unsafe.Add(a, uint32(l0)))
	FH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	FI = m.T0[q9].(func(*base.Module, int32, int32, int32) int32)(m, FG, jo, FH)
	a = m.M
	b = m.StepsLeft
	if FI == jo {
		be = jo
		goto h
	}
bB:
	be = 1
	goto h
bC:
	m.G0 = ay + 16
	goto jg
bD:
	FF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, FF)
	a = m.M
	b = m.StepsLeft
	q7 = 0
	goto bC
jh:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
ji:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
jj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
i8:
	FA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if FA == 0 {
		goto jj
	}
	jn = l0 + 4
	eQ = 0
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q0 = Fn2400(m, jn, qZ-eQ, ay)
	a = m.M
	b = m.StepsLeft
	if q0 == 0 {
		goto bD
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if q1 != 0 {
		goto jl
	}
jm:
	FB = *(*int32)(unsafe.Add(a, uint32(ay)))
	q2 = FB + eQ
	if uint32(q2) < uint32(qZ) {
		eQ = q2
		goto jk
	}
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	if FC == 0 {
		goto ji
	}
	FD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if FD == 0 {
		goto jh
	}
	q3 = 4
	eR = 0
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q4 = Fn2400(m, jn, q3-eR, ay+12)
	a = m.M
	b = m.StepsLeft
	if q4 != 0 {
		goto jo
	}
	goto bD
jl:
	base.MemoryCopy(m, q0, y+qY+eQ, q1)
	goto jm
jo:
	q5 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if q5 != 0 {
		goto jp
	}
jq:
	FE = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	q6 = FE + eR
	if uint32(q6) < uint32(q3) {
		eR = q6
		goto jn
	}
	q7 = 1
	goto bC
jp:
	base.MemoryCopy(m, q4, ay+eR, q5)
	goto jq
aL:
	F1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(F1))) = F2
	r = ju
	q = d
	goto a
jr:
	if base.B2i32(js != 0) == 0 {
		ju = jr
		goto aL
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if uint64(m2) < 18446743528248705024 {
		goto js
	}
	hD = base.F64_convert_i32_s(base.I32_wrap_i64(m2))
jt:
	FW = m.G0
	bg = FW - 16
	m.G0 = bg
	if base.F64_ne(hD, hD) != 0 {
		goto ju
	}
	Ao = hD
jv:
	*(*float64)(unsafe.Add(a, uint32(bg))) = Ao
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if FX != 0 {
		goto jw
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
jx:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	FT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if FT == 0 {
		goto jx
	}
	eT = 0
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	js = Fn2400(m, l0+4, 8-eT, bf+12)
	a = m.M
	b = m.StepsLeft
	if js != 0 {
		goto jz
	}
	FV = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, FV)
	a = m.M
	b = m.StepsLeft
jA:
	m.G0 = bf + 16
	goto jr
jz:
	re = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if re != 0 {
		goto jB
	}
jC:
	FU = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	rf = FU + eT
	if uint32(rf) < 8 {
		eT = rf
		goto jy
	}
	goto jA
jB:
	base.MemoryCopy(m, js, eT+bf, re)
	goto jC
js:
	hD = base.F64_reinterpret_i64(m2)
	goto jt
jD:
	ju = base.B2i32(jt != 0)
	goto aL
ju:
	Ao = math.Float64frombits(uint64(0x7ff8000000000000))
	goto jv
jE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
jw:
	FY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if FY == 0 {
		goto jE
	}
	eU = 0
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	jt = Fn2400(m, l0+4, 8-eU, bg+12)
	a = m.M
	b = m.StepsLeft
	if jt != 0 {
		goto jG
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, F0)
	a = m.M
	b = m.StepsLeft
jH:
	m.G0 = bg + 16
	goto jD
jG:
	rg = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if rg != 0 {
		goto jI
	}
jJ:
	FZ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	rh = FZ + eU
	if uint32(rh) < 8 {
		eU = rh
		goto jF
	}
	goto jH
jI:
	base.MemoryCopy(m, jt, bg+eU, rg)
	goto jJ
fq:
	cM = jw
	goto fy
fs:
	aF = aE
	goto W
ft:
	aF = aE
	goto W
fu:
	aF = aE
	goto W
fv:
	m.StepsLeft = b - 1
	Fn3537(m, P)
	a = m.M
	b = m.StepsLeft
	aF = P
	goto W
fw:
	if aF != aE {
		aE = aF
		goto fr
	}
	goto fx
fz:
	Gt = *(*int32)(unsafe.Add(a, uint32(cM+24)))
	eW = Gt
	rr = rq
jK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zU = *(*int64)(unsafe.Add(a, uint32(eW)))
	if zU != -506806140922 {
		goto jL
	}
jM:
	rv = rr - 1
	if rv != 0 {
		eW = eW + 16
		rr = rv
		goto jK
	}
	rw = 1
jN:
	Gz = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	eX = Gz
	rx = rw
	goto fA
jL:
	rs = *(*int32)(unsafe.Add(a, uint32(l)+36))
	Gu = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if rs == Gu {
		goto jO
	}
	ru = rs
	zV = zU
jP:
	Gx = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(Gx+ru<<3))) = zV
	Gy = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = Gy + 1
	goto jM
jO:
	rt = 0
	m.StepsLeft = b - 1
	Gv = Fn1167(m, l+28, 1)
	a = m.M
	b = m.StepsLeft
	if Gv == rt {
		rw = rt
		goto jN
	}
	WQ = *(*int64)(unsafe.Add(a, uint32(eW)))
	Gw = *(*int32)(unsafe.Add(a, uint32(l)+36))
	ru = Gw
	zV = WQ
	goto jP
fB:
	GA = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	ry = GA
	goto fC
fD:
	GB = *(*int32)(unsafe.Add(a, uint32(eX)+792))
	*(*int32)(unsafe.Add(a, uint32(eX)+792)) = GB - 1
	goto fE
jQ:
	Hs = m.G0
	fe = Hs - 16
	m.G0 = fe
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = rE
	*(*int32)(unsafe.Add(a, uint32(fe))) = eZ
	m.StepsLeft = b - 1
	Ht = Fn10873(m, 8584077, fe)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = Ht
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	WU = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	GU = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if rQ == GU {
		goto jR
	}
	rY = rQ
jS:
	G4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(G4+rY<<3))) = WU | -498216206336
	G5 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = G5 + 1
	G6 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	G7 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if rZ == G7 {
		goto jT
	}
	r2 = rZ
jU:
	Ha = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(Ha+r2<<2))) = G6
	Hb = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = Hb + 1
	*(*int64)(unsafe.Add(a, uint32(l))) = -281397667299328
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Hc == 0 {
		goto b
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Hd == 0 {
		goto d
	}
	ag = l0 + 4
	e8 = 0
jV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = 8 - e8
	r3 = l + 44
	He = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if He != 0 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
jX:
	if eY == 0 {
		goto aK
	}
	B = l0 + 304
	eZ = eY - 1
	jz = eY<<3 - 8
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rE = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(rE) <= uint32(eZ) {
		goto jQ
	}
	GJ = *(*int32)(unsafe.Add(a, uint32(l)+32))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	GK = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if rF == GK {
		goto jZ
	}
	rN = rF
j0:
	GS = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	WT = *(*int64)(unsafe.Add(a, uint32(jz+GJ)))
	*(*int64)(unsafe.Add(a, uint32(GS+rN<<3))) = WT
	GT = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	rO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = GT + rO
	rP = eZ - rO
	if rP != -1 {
		eZ = rP
		jz = jz - 8
		goto jY
	}
	goto aK
fG:
	rD = rB + 1
	eY = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(rD) < uint32(eY) {
		rA = rC
		rB = rD
		goto fF
	}
	goto jX
jZ:
	rG = l0 + 328
	GL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if GL == rG {
		jD = 16
		goto j1
	}
	jA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jA == 0 {
		goto j2
	}
	if 134217727 < uint32(jA) {
		bI = 0
		goto bE
	}
	jB = 1
	rH = jA << (uint(jB) % 32)
	rI = rH << 3
	bI = base.B2i32(7 < uint32(jB<<(uint(0-base.I32_clz(rI-jB))%32)-rI)) | rH
bE:
	if bI == 0 {
		goto j3
	}
	GN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if GN != rG {
		goto j4
	}
	jD = bI
j1:
	m.StepsLeft = b - 1
	e0 = Fn163(m, B, jD)
	a = m.M
	b = m.StepsLeft
	if e0 != 0 {
		goto j5
	}
j6:
	jF = base.B2i32(e0 != 0)
bF:
	if jF == 0 {
		bL = bH
		goto G
	}
	GR = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	rN = GR
	goto j0
j4:
	m.StepsLeft = b - 1
	e2 = Fn163(m, B, bI)
	a = m.M
	b = m.StepsLeft
	if e2 != 0 {
		goto j7
	}
j8:
	jF = base.B2i32(e2 != 0)
	goto bF
j2:
	bI = 1
	goto bE
j3:
	jC = *(*int32)(unsafe.Add(a, uint32(B)))
	if jC&1 != 0 {
		goto j9
	}
	GM = 1
	*(*uint8)(unsafe.Add(a, uint32(jC)+74)) = uint8(GM)
ka:
	jF = 0
	goto bF
j9:
	m.StepsLeft = b - 1
	Fn6732(m, jC&-2)
	a = m.M
	b = m.StepsLeft
	goto ka
j5:
	rJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	GO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e1 = 0
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rK = e1 + rJ
	if !(uint32(rK) < uint32(rJ+GO<<3)) {
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = jD
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = e0
		goto j6
	}
	WR = *(*int64)(unsafe.Add(a, uint32(rK)))
	*(*int64)(unsafe.Add(a, uint32(e1+e0))) = WR
	e1 = e1 + 8
	goto kb
j7:
	rL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e3 = 0
	jE = rL
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rM = e3 + rL
	GP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if !(uint32(rM) < uint32(jE+GP<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, jE)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(B)+16)) = bI
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = e2
		goto j8
	}
	WS = *(*int64)(unsafe.Add(a, uint32(rM)))
	*(*int64)(unsafe.Add(a, uint32(e3+e2))) = WS
	GQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e3 = e3 + 8
	jE = GQ
	goto kc
jR:
	C = l0 + 120
	rR = l0 + 144
	GV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if GV == rR {
		jJ = 16
		goto kd
	}
	jG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if jG == 0 {
		goto ke
	}
	if 134217727 < uint32(jG) {
		bJ = 0
		goto bG
	}
	jH = 1
	rS = jG << (uint(jH) % 32)
	rT = rS << 3
	bJ = base.B2i32(7 < uint32(jH<<(uint(0-base.I32_clz(rT-jH))%32)-rT)) | rS
bG:
	if bJ == 0 {
		goto kf
	}
	GX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if GX != rR {
		goto kg
	}
	jJ = bJ
kd:
	m.StepsLeft = b - 1
	e4 = Fn163(m, C, jJ)
	a = m.M
	b = m.StepsLeft
	if e4 != 0 {
		goto kh
	}
ki:
	jL = base.B2i32(e4 != 0)
bH:
	if jL == 0 {
		bL = bH
		goto G
	}
	G3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	rY = G3
	goto jS
kg:
	m.StepsLeft = b - 1
	e6 = Fn163(m, C, bJ)
	a = m.M
	b = m.StepsLeft
	if e6 != 0 {
		goto kj
	}
kk:
	jL = base.B2i32(e6 != 0)
	goto bH
ke:
	bJ = 1
	goto bG
kf:
	jI = *(*int32)(unsafe.Add(a, uint32(C)))
	if jI&1 != 0 {
		goto kl
	}
	GW = 1
	*(*uint8)(unsafe.Add(a, uint32(jI)+74)) = uint8(GW)
km:
	jL = 0
	goto bH
kl:
	m.StepsLeft = b - 1
	Fn6732(m, jI&-2)
	a = m.M
	b = m.StepsLeft
	goto km
kh:
	rU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	GY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e5 = 0
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rV = e5 + rU
	if !(uint32(rV) < uint32(rU+GY<<3)) {
		*(*int32)(unsafe.Add(a, uint32(C)+16)) = jJ
		*(*int32)(unsafe.Add(a, uint32(C)+4)) = e4
		goto ki
	}
	WV = *(*int64)(unsafe.Add(a, uint32(rV)))
	*(*int64)(unsafe.Add(a, uint32(e5+e4))) = WV
	e5 = e5 + 8
	goto kn
kj:
	rW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e7 = 0
	jK = rW
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rX = e7 + rW
	GZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if !(uint32(rX) < uint32(jK+GZ<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, jK)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(C)+16)) = bJ
		*(*int32)(unsafe.Add(a, uint32(C)+4)) = e6
		goto kk
	}
	WW = *(*int64)(unsafe.Add(a, uint32(rX)))
	*(*int64)(unsafe.Add(a, uint32(e7+e6))) = WW
	G2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e7 = e7 + 8
	jK = G2
	goto ko
jT:
	r0 = 1
	r1 = 3
	m.StepsLeft = b - 1
	G8 = Fn11042(m, l0+208, r0, 2, r1, r1, 268435455, 4, r0)
	a = m.M
	b = m.StepsLeft
	if G8 == 0 {
		bL = bH
		goto G
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	r2 = G9
	goto jU
bI:
	bL = base.B2i32(bK != 0)
	goto G
kp:
	Hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Hp)
	a = m.M
	b = m.StepsLeft
	goto bI
ad:
	if bK != 0 {
		goto kq
	}
	goto kp
kr:
	m.StepsLeft = b - 1
	Fn1062(m, fc)
	a = m.M
	b = m.StepsLeft
	bK = 0
	goto ad
ks:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
jW:
	cO = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if cO == 0 {
		goto kt
	}
	r4 = l0 + 8
	fa = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if fa == 0 {
		goto bJ
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(r4)))
	jM = Hf + fa*12
	jN = *(*int32)(unsafe.Add(a, uint32(jM-4)))
	r5 = jM - 8
	cP = *(*int32)(unsafe.Add(a, uint32(r5)))
	if uint32(jN) < uint32(cP) {
		goto ks
	}
	if cP == jN {
		goto bJ
	}
	r6 = jN - cP
	if uint32(r6) < uint32(e9) {
		goto ku
	}
	fb = e9
kv:
	*(*int32)(unsafe.Add(a, uint32(r5))) = fb + cP
	Hg = *(*int32)(unsafe.Add(a, uint32(jM-12)))
	Hh = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = Hh + fb
	*(*int32)(unsafe.Add(a, uint32(r3))) = fb
	bK = Hg + cP
	goto ad
bJ:
	m.StepsLeft = b - 1
	fc = Fn1061(m, cO)
	a = m.M
	b = m.StepsLeft
	if fc == 0 {
		goto kw
	}
	Hi = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if Hi == fa {
		goto kx
	}
	r7 = fa
ky:
	Hl = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jO = Hl + r7*12
	*(*int32)(unsafe.Add(a, uint32(jO)+8)) = cO
	if uint32(cO) < uint32(e9) {
		goto kz
	}
	fd = e9
kA:
	*(*int32)(unsafe.Add(a, uint32(jO)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(jO))) = fc
	Hm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = Hm + 1
	Hn = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = Hn + fd
	*(*int32)(unsafe.Add(a, uint32(r3))) = fd
	bK = fc
	goto ad
ku:
	fb = r6
	goto kv
kw:
	bK = 0
	goto ad
kx:
	m.StepsLeft = b - 1
	Hj = Fn2399(m, r4)
	a = m.M
	b = m.StepsLeft
	if Hj == 0 {
		goto kr
	}
	Hk = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	r7 = Hk
	goto ky
kz:
	fd = cO
	goto kA
kq:
	r8 = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if r8 != 0 {
		goto kB
	}
kC:
	Ho = *(*int32)(unsafe.Add(a, uint32(l)+44))
	r9 = Ho + e8
	if uint32(r9) < 8 {
		e8 = r9
		goto jV
	}
	goto bI
kB:
	base.MemoryCopy(m, bK, e8+l, r8)
	goto kC
fH:
	m.StepsLeft = b - 1
	Fn1062(m, sa)
	a = m.M
	b = m.StepsLeft
	goto fI
e7:
	cQ = jQ
	goto ff
e9:
	aH = aG
	goto V
fa:
	aH = aG
	goto V
fb:
	aH = aG
	goto V
fc:
	m.StepsLeft = b - 1
	Fn3537(m, Q)
	a = m.M
	b = m.StepsLeft
	aH = Q
	goto V
fd:
	if aH != aG {
		aG = aH
		goto e8
	}
	goto fe
fg:
	R = p + 28
	HU = *(*int32)(unsafe.Add(a, uint32(cQ+24)))
	sj = si
	cR = HU
kD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zW = *(*int64)(unsafe.Add(a, uint32(cR)))
	if zW != -506806140922 {
		goto kE
	}
kF:
	sp = sj - 1
	if sp != 0 {
		sj = sp
		cR = cR + 24
		goto kD
	}
	goto fh
kE:
	sk = *(*int32)(unsafe.Add(a, uint32(R)+8))
	HV = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if sk == HV {
		goto kG
	}
	sm = sk
	zX = zW
kH:
	HY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int64)(unsafe.Add(a, uint32(HY+sm<<3))) = zX
	HZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jT = HZ + 1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = jT
	H0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if H0 == jT {
		goto kI
	}
	so = jT
kJ:
	H3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	WY = *(*int64)(unsafe.Add(a, uint32(cR+8)))
	*(*int64)(unsafe.Add(a, uint32(H3+so<<3))) = WY
	H4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = H4 + 1
	goto kF
kG:
	sl = 0
	m.StepsLeft = b - 1
	HW = Fn1167(m, R, 1)
	a = m.M
	b = m.StepsLeft
	if HW == sl {
		jU = sl
		goto bl
	}
	WX = *(*int64)(unsafe.Add(a, uint32(cR)))
	HX = *(*int32)(unsafe.Add(a, uint32(R)+8))
	sm = HX
	zX = WX
	goto kH
kI:
	sn = 0
	m.StepsLeft = b - 1
	H1 = Fn1167(m, R, 1)
	a = m.M
	b = m.StepsLeft
	if H1 == sn {
		jU = sn
		goto bl
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	so = H2
	goto kJ
fi:
	H5 = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	sq = H5
	goto fj
fk:
	H6 = *(*int32)(unsafe.Add(a, uint32(jV)+792))
	*(*int32)(unsafe.Add(a, uint32(jV)+792)) = H6 - 1
	goto fl
kK:
	IV = m.G0
	fx = IV - 16
	m.G0 = fx
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = sw
	*(*int32)(unsafe.Add(a, uint32(fx))) = fi
	m.StepsLeft = b - 1
	IW = Fn10873(m, 8584077, fx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = IW
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	W2 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Ip = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if sI == Ip {
		goto kL
	}
	sQ = sI
kM:
	Ix = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(Ix+sQ<<3))) = W2 | -498216206336
	Iy = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Iy + 1
	Iz = *(*int32)(unsafe.Add(a, uint32(p)+36))
	sR = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	IA = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if sR == IA {
		goto kN
	}
	sU = sR
kO:
	ID = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(ID+sU<<2))) = Iz
	IE = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = IE + 1
	*(*int64)(unsafe.Add(a, uint32(p))) = -281401962266624
	IF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if IF == 0 {
		goto b
	}
	IG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if IG == 0 {
		goto d
	}
	ah = l0 + 4
	fr = 0
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = 8 - fr
	sV = p + 44
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if IH != 0 {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
kR:
	if fh == 0 {
		goto aJ
	}
	D = l0 + 304
	fi = fh - 1
	jW = fh<<3 - 8
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sw = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if uint32(sw) <= uint32(fi) {
		goto kK
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(p)+32))
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	If = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if sx == If {
		goto kT
	}
	sF = sx
kU:
	In = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	W1 = *(*int64)(unsafe.Add(a, uint32(jW+Ie)))
	*(*int64)(unsafe.Add(a, uint32(In+sF<<3))) = W1
	Io = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	sG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = Io + sG
	sH = fi - sG
	if sH != -1 {
		fi = sH
		jW = jW - 8
		goto kS
	}
	goto aJ
fn:
	sv = st + 1
	fh = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if uint32(sv) < uint32(fh) {
		ss = su
		st = sv
		goto fm
	}
	goto kR
kT:
	sy = l0 + 328
	Ig = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if Ig == sy {
		j0 = 16
		goto kV
	}
	jX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if jX == 0 {
		goto kW
	}
	if 134217727 < uint32(jX) {
		bO = 0
		goto bK
	}
	jY = 1
	sz = jX << (uint(jY) % 32)
	sA = sz << 3
	bO = base.B2i32(7 < uint32(jY<<(uint(0-base.I32_clz(sA-jY))%32)-sA)) | sz
bK:
	if bO == 0 {
		goto kX
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if Ii != sy {
		goto kY
	}
	j0 = bO
kV:
	m.StepsLeft = b - 1
	fj = Fn163(m, D, j0)
	a = m.M
	b = m.StepsLeft
	if fj != 0 {
		goto kZ
	}
k0:
	j2 = base.B2i32(fj != 0)
bL:
	if j2 == 0 {
		bR = bN
		goto F
	}
	Im = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	sF = Im
	goto kU
kY:
	m.StepsLeft = b - 1
	fl = Fn163(m, D, bO)
	a = m.M
	b = m.StepsLeft
	if fl != 0 {
		goto k1
	}
k2:
	j2 = base.B2i32(fl != 0)
	goto bL
kW:
	bO = 1
	goto bK
kX:
	jZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if jZ&1 != 0 {
		goto k3
	}
	Ih = 1
	*(*uint8)(unsafe.Add(a, uint32(jZ)+74)) = uint8(Ih)
k4:
	j2 = 0
	goto bL
k3:
	m.StepsLeft = b - 1
	Fn6732(m, jZ&-2)
	a = m.M
	b = m.StepsLeft
	goto k4
kZ:
	sB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Ij = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fk = 0
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = fk + sB
	if !(uint32(sC) < uint32(sB+Ij<<3)) {
		*(*int32)(unsafe.Add(a, uint32(D)+16)) = j0
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = fj
		goto k0
	}
	WZ = *(*int64)(unsafe.Add(a, uint32(sC)))
	*(*int64)(unsafe.Add(a, uint32(fk+fj))) = WZ
	fk = fk + 8
	goto k5
k1:
	sD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fm = 0
	j1 = sD
k6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sE = fm + sD
	Ik = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if !(uint32(sE) < uint32(j1+Ik<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, j1)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(D)+16)) = bO
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = fl
		goto k2
	}
	W0 = *(*int64)(unsafe.Add(a, uint32(sE)))
	*(*int64)(unsafe.Add(a, uint32(fm+fl))) = W0
	Il = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fm = fm + 8
	j1 = Il
	goto k6
kL:
	E = l0 + 120
	sJ = l0 + 144
	Iq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Iq == sJ {
		j6 = 16
		goto k7
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if j3 == 0 {
		goto k8
	}
	if 134217727 < uint32(j3) {
		bP = 0
		goto bM
	}
	j4 = 1
	sK = j3 << (uint(j4) % 32)
	sL = sK << 3
	bP = base.B2i32(7 < uint32(j4<<(uint(0-base.I32_clz(sL-j4))%32)-sL)) | sK
bM:
	if bP == 0 {
		goto k9
	}
	Is = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Is != sJ {
		goto la
	}
	j6 = bP
k7:
	m.StepsLeft = b - 1
	fn = Fn163(m, E, j6)
	a = m.M
	b = m.StepsLeft
	if fn != 0 {
		goto lb
	}
lc:
	j8 = base.B2i32(fn != 0)
bN:
	if j8 == 0 {
		bR = bN
		goto F
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	sQ = Iw
	goto kM
la:
	m.StepsLeft = b - 1
	fp = Fn163(m, E, bP)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		goto ld
	}
le:
	j8 = base.B2i32(fp != 0)
	goto bN
k8:
	bP = 1
	goto bM
k9:
	j5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if j5&1 != 0 {
		goto lf
	}
	Ir = 1
	*(*uint8)(unsafe.Add(a, uint32(j5)+74)) = uint8(Ir)
lg:
	j8 = 0
	goto bN
lf:
	m.StepsLeft = b - 1
	Fn6732(m, j5&-2)
	a = m.M
	b = m.StepsLeft
	goto lg
lb:
	sM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	It = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fo = 0
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sN = fo + sM
	if !(uint32(sN) < uint32(sM+It<<3)) {
		*(*int32)(unsafe.Add(a, uint32(E)+16)) = j6
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = fn
		goto lc
	}
	W3 = *(*int64)(unsafe.Add(a, uint32(sN)))
	*(*int64)(unsafe.Add(a, uint32(fo+fn))) = W3
	fo = fo + 8
	goto lh
ld:
	sO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fq = 0
	j7 = sO
li:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = fq + sO
	Iu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if !(uint32(sP) < uint32(j7+Iu<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, j7)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(E)+16)) = bP
		*(*int32)(unsafe.Add(a, uint32(E)+4)) = fp
		goto le
	}
	W4 = *(*int64)(unsafe.Add(a, uint32(sP)))
	*(*int64)(unsafe.Add(a, uint32(fq+fp))) = W4
	Iv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fq = fq + 8
	j7 = Iv
	goto li
kN:
	sS = 1
	sT = 3
	m.StepsLeft = b - 1
	IB = Fn11042(m, l0+208, sS, 2, sT, sT, 268435455, 4, sS)
	a = m.M
	b = m.StepsLeft
	if IB == 0 {
		bR = bN
		goto F
	}
	IC = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	sU = IC
	goto kO
bO:
	bR = base.B2i32(bQ != 0)
	goto F
lj:
	IS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, IS)
	a = m.M
	b = m.StepsLeft
	goto bO
ae:
	if bQ != 0 {
		goto lk
	}
	goto lj
ll:
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
	bQ = 0
	goto ae
lm:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
ln:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
kQ:
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if cS == 0 {
		goto ln
	}
	sW = l0 + 8
	ft = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ft == 0 {
		goto bP
	}
	II = *(*int32)(unsafe.Add(a, uint32(sW)))
	j9 = II + ft*12
	ka = *(*int32)(unsafe.Add(a, uint32(j9-4)))
	sX = j9 - 8
	cT = *(*int32)(unsafe.Add(a, uint32(sX)))
	if uint32(ka) < uint32(cT) {
		goto lm
	}
	if cT == ka {
		goto bP
	}
	sY = ka - cT
	if uint32(sY) < uint32(fs) {
		goto lo
	}
	fu = fs
lp:
	*(*int32)(unsafe.Add(a, uint32(sX))) = fu + cT
	IJ = *(*int32)(unsafe.Add(a, uint32(j9-12)))
	IK = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = IK + fu
	*(*int32)(unsafe.Add(a, uint32(sV))) = fu
	bQ = IJ + cT
	goto ae
bP:
	m.StepsLeft = b - 1
	fv = Fn1061(m, cS)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		goto lq
	}
	IL = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if IL == ft {
		goto lr
	}
	sZ = ft
ls:
	IO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	kb = IO + sZ*12
	*(*int32)(unsafe.Add(a, uint32(kb)+8)) = cS
	if uint32(cS) < uint32(fs) {
		goto lt
	}
	fw = fs
lu:
	*(*int32)(unsafe.Add(a, uint32(kb)+4)) = fw
	*(*int32)(unsafe.Add(a, uint32(kb))) = fv
	IP = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = IP + 1
	IQ = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = IQ + fw
	*(*int32)(unsafe.Add(a, uint32(sV))) = fw
	bQ = fv
	goto ae
lo:
	fu = sY
	goto lp
lq:
	bQ = 0
	goto ae
lr:
	m.StepsLeft = b - 1
	IM = Fn2399(m, sW)
	a = m.M
	b = m.StepsLeft
	if IM == 0 {
		goto ll
	}
	IN = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	sZ = IN
	goto ls
lt:
	fw = cS
	goto lu
lk:
	s0 = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if s0 != 0 {
		goto lv
	}
lw:
	IR = *(*int32)(unsafe.Add(a, uint32(p)+44))
	s1 = IR + fr
	if uint32(s1) < 8 {
		fr = s1
		goto kP
	}
	goto bO
lv:
	base.MemoryCopy(m, bQ, fr+p, s0)
	goto lw
fo:
	m.StepsLeft = b - 1
	Fn1062(m, s2)
	a = m.M
	b = m.StepsLeft
	goto fp
bk:
	zY = *(*int64)(unsafe.Add(a, uint32(c)+232))
	if zY&-4294967296 != -489626271744 {
		goto lx
	}
	kc = base.I32_wrap_i64(zY)
	Jj = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	if Jj&16 != 0 {
		g = kc
		goto bQ
	}
	m.StepsLeft = b - 1
	ta = Fn5955(m, kc, e)
	a = m.M
	b = m.StepsLeft
	if ta != 0 {
		g = ta
		goto bQ
	}
	f6 = 0
	goto aI
ly:
	m.StepsLeft = b - 1
	Jc = m.T0[s9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, i, s6, s5, s7)
	a = m.M
	b = m.StepsLeft
	Jd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Je = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(Jd))) = Je
	Jf = *(*int32)(unsafe.Add(a, uint32(c)+160))
	Jg = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(Jf))) = Jg
	if Jc != 0 {
		goto bk
	}
	f6 = 0
	goto aI
e5:
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+12))
	if s9 != 0 {
		goto ly
	}
	goto e6
c:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = fy
	Kr = *(*int32)(unsafe.Add(a, uint32(S)+1088))
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = Kr
	Ks = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c + 212
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = Ks
	Kt = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = c + 160 | 4
	hA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = hA
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = hA
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = hA
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = hA
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25377396
	c2 = e + 56
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Kt
	up = c + 176
	uq = c + 220
	Ku = *(*int32)(unsafe.Add(a, uint32(i)))
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)))
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)))
	ur = *(*int32)(unsafe.Add(a, uint32(Kx)+20))
	if ur != 0 {
		goto lz
	}
lA:
	m.StepsLeft = b - 1
	Ky = Fn7007(m, e, i, uq, up)
	a = m.M
	b = m.StepsLeft
	if Ky != 0 {
		goto bR
	}
	lr = 0
bS:
	Oj = *(*int32)(unsafe.Add(a, uint32(c)+164))
	Ok = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(Oj))) = Ok
	Ol = *(*int32)(unsafe.Add(a, uint32(c)+212))
	Om = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(Ol))) = Om
	f6 = lr
	goto aI
lx:
	Jh = *(*int32)(unsafe.Add(a, uint32(e)+112))
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[2])))
	S = Ji
	N = 0
	goto c
bQ:
	tb = 0
	Jk = *(*int32)(unsafe.Add(a, uint32(e)+112))
	w = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+2192))
	if g == aj {
		S = w
		N = tb
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Jl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if fz != Jl {
		goto bT
	}
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Jm&8 != 0 {
		goto lB
	}
lC:
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	tc = 1024
	td = cU & tc
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	if fA&tc == 0 {
		goto lD
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fA&64 != 0 {
		goto lE
	}
	kg = Jt
lF:
	if td != 0 {
		goto lG
	}
	if bS == 0 {
		goto lH
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if cU&64 != 0 {
		goto lI
	}
	tn = Jw
lJ:
	kh = tn
	ki = bS - 1
	kj = kg
lK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	to = int32(*(*uint16)(unsafe.Add(a, uint32(kh))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	tq = base.B2i32(to == tp)
	if to != tp {
		fB = tq
		goto aR
	}
	tr = 1
	if ki != 0 {
		kh = kh + 2
		ki = ki - tr
		kj = kj + tr
		goto lK
	}
	fB = tq
aR:
	cV = fB
af:
	if cV != 0 {
		S = w
		N = tb
		goto c
	}
bT:
	ts = 3
	ak = *(*int32)(unsafe.Add(a, uint32(w)+2204))
	if g == ak {
		S = w
		N = ts
		goto c
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if fz != Jx {
		goto bU
	}
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Jy&8 != 0 {
		goto lL
	}
lM:
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	tt = 1024
	tu = cW & tt
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(g)))
	if fC&tt == 0 {
		goto lN
	}
	JF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fC&64 != 0 {
		goto lO
	}
	kn = JF
lP:
	if tu != 0 {
		goto lQ
	}
	if bT == 0 {
		goto lR
	}
	JI = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if cW&64 != 0 {
		goto lS
	}
	tE = JI
lT:
	ko = tE
	kp = bT - 1
	kq = kn
lU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(ko))))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(kq))))
	tH = base.B2i32(tF == tG)
	if tF != tG {
		fD = tH
		goto aS
	}
	tI = 1
	if kp != 0 {
		ko = ko + 2
		kp = kp - tI
		kq = kq + tI
		goto lU
	}
	fD = tH
aS:
	cX = fD
ag:
	if cX != 0 {
		S = w
		N = ts
		goto c
	}
bU:
	tJ = 4
	al = *(*int32)(unsafe.Add(a, uint32(w)+2208))
	if g == al {
		S = w
		N = tJ
		goto c
	}
	JJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if fz != JJ {
		goto bV
	}
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if JK&8 != 0 {
		goto lV
	}
lW:
	cY = *(*int32)(unsafe.Add(a, uint32(al)))
	tK = 1024
	tL = cY & tK
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	if fE&tK == 0 {
		goto lX
	}
	JR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fE&64 != 0 {
		goto lY
	}
	ku = JR
lZ:
	if tL != 0 {
		goto l0
	}
	if bU == 0 {
		goto l1
	}
	JU = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if cY&64 != 0 {
		goto l2
	}
	tV = JU
l3:
	kv = tV
	kw = bU - 1
	kx = ku
l4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(kv))))
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	tY = base.B2i32(tW == tX)
	if tW != tX {
		fF = tY
		goto aT
	}
	tZ = 1
	if kw != 0 {
		kv = kv + 2
		kw = kw - tZ
		kx = kx + tZ
		goto l4
	}
	fF = tY
aT:
	cZ = fF
ah:
	if cZ != 0 {
		S = w
		N = tJ
		goto c
	}
bV:
	t0 = 5
	am = *(*int32)(unsafe.Add(a, uint32(w)+2212))
	if g == am {
		S = w
		N = t0
		goto c
	}
	JV = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if fz != JV {
		goto bW
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if JW&8 != 0 {
		goto l5
	}
l6:
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	t1 = 1024
	t2 = c0 & t1
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(g)))
	if fG&t1 == 0 {
		goto l7
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fG&64 != 0 {
		goto l8
	}
	kB = J3
l9:
	if t2 != 0 {
		goto ma
	}
	if bV == 0 {
		goto mb
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if c0&64 != 0 {
		goto mc
	}
	uc = J6
md:
	kC = uc
	kD = bV - 1
	kE = kB
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(kC))))
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(kE))))
	uf = base.B2i32(ud == ue)
	if ud != ue {
		fH = uf
		goto aU
	}
	ug = 1
	if kD != 0 {
		kC = kC + 2
		kD = kD - ug
		kE = kE + ug
		goto me
	}
	fH = uf
aU:
	c1 = fH
ai:
	if c1 != 0 {
		S = w
		N = t0
		goto c
	}
bW:
	fI = *(*int32)(unsafe.Add(a, uint32(w)+2220))
	uh = 0
	if g == fI {
		goto mf
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J8 = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if J7 != J8 {
		kF = uh
		goto bX
	}
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J9&8 != 0 {
		goto mg
	}
mh:
	m.StepsLeft = b - 1
	Kb = Fn5958(m, g, fI)
	a = m.M
	b = m.StepsLeft
	kF = Kb
bX:
	ui = kF
mi:
	if ui != 0 {
		goto mj
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+2224))
	uj = 0
	if g == fJ {
		goto mk
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Kd = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if Kc != Kd {
		kG = uj
		goto bY
	}
	Ke = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Ke&8 != 0 {
		goto ml
	}
mm:
	m.StepsLeft = b - 1
	Kg = Fn5958(m, g, fJ)
	a = m.M
	b = m.StepsLeft
	kG = Kg
bY:
	uk = kG
mn:
	if uk != 0 {
		goto mo
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)+2228))
	ul = 0
	if g == fK {
		goto mp
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ki = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if Kh != Ki {
		kH = ul
		goto bZ
	}
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Kj&8 != 0 {
		goto mq
	}
mr:
	m.StepsLeft = b - 1
	Kl = Fn5958(m, g, fK)
	a = m.M
	b = m.StepsLeft
	kH = Kl
bZ:
	um = kH
ms:
	if um != 0 {
		goto mt
	}
	kI = 0
	fL = *(*int32)(unsafe.Add(a, uint32(w)+2200))
	if g == fL {
		goto mu
	}
	Km = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Kn = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if Km != Kn {
		kJ = kI
		goto b0
	}
	Ko = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Ko&8 != 0 {
		goto mv
	}
mw:
	m.StepsLeft = b - 1
	Kq = Fn5958(m, g, fL)
	a = m.M
	b = m.StepsLeft
	kJ = Kq
b0:
	un = kJ
mx:
	if un != 0 {
		goto my
	}
	uo = kI
mz:
	S = w
	N = uo
	goto c
lB:
	Jn = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if Jn&8 != 0 {
		goto bT
	}
	goto lC
lD:
	if td == 0 {
		goto mA
	}
	if bS == 0 {
		goto mB
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if cU&64 != 0 {
		goto mC
	}
	tg = Jr
mD:
	Js = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fA&64 != 0 {
		goto mE
	}
	th = Js
mF:
	kd = th
	ke = bS - 1
	kf = tg
mG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(kd))))
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	tk = base.B2i32(ti == tj)
	if ti != tj {
		fB = tk
		goto aR
	}
	tl = 1
	if ke != 0 {
		kd = kd + 2
		ke = ke - tl
		kf = kf + tl
		goto mG
	}
	fB = tk
	goto aR
mA:
	Jo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fA&64 != 0 {
		goto mH
	}
	te = Jo
mI:
	Jp = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if cU&64 != 0 {
		goto mJ
	}
	tf = Jp
mK:
	m.StepsLeft = b - 1
	Jq = Fn1011(m, te, tf, bS<<1)
	a = m.M
	b = m.StepsLeft
	cV = base.B2i32(Jq == 0)
	goto af
mH:
	te = g + 8
	goto mI
mJ:
	tf = aj + 8
	goto mK
mB:
	cV = 1
	goto af
mC:
	tg = aj + 8
	goto mD
mE:
	th = g + 8
	goto mF
lE:
	kg = g + 8
	goto lF
lG:
	Ju = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if cU&64 != 0 {
		goto mL
	}
	tm = Ju
mM:
	m.StepsLeft = b - 1
	Jv = Fn1011(m, kg, tm, bS)
	a = m.M
	b = m.StepsLeft
	cV = base.B2i32(Jv == 0)
	goto af
mL:
	tm = aj + 8
	goto mM
lH:
	cV = 1
	goto af
lI:
	tn = aj + 8
	goto lJ
lL:
	Jz = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if Jz&8 != 0 {
		goto bU
	}
	goto lM
lN:
	if tu == 0 {
		goto mN
	}
	if bT == 0 {
		goto mO
	}
	JD = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if cW&64 != 0 {
		goto mP
	}
	tx = JD
mQ:
	JE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fC&64 != 0 {
		goto mR
	}
	ty = JE
mS:
	kk = ty
	kl = bT - 1
	km = tx
mT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(kk))))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	tB = base.B2i32(tz == tA)
	if tz != tA {
		fD = tB
		goto aS
	}
	tC = 1
	if kl != 0 {
		kk = kk + 2
		kl = kl - tC
		km = km + tC
		goto mT
	}
	fD = tB
	goto aS
mN:
	JA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fC&64 != 0 {
		goto mU
	}
	tv = JA
mV:
	JB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if cW&64 != 0 {
		goto mW
	}
	tw = JB
mX:
	m.StepsLeft = b - 1
	JC = Fn1011(m, tv, tw, bT<<1)
	a = m.M
	b = m.StepsLeft
	cX = base.B2i32(JC == 0)
	goto ag
mU:
	tv = g + 8
	goto mV
mW:
	tw = ak + 8
	goto mX
mO:
	cX = 1
	goto ag
mP:
	tx = ak + 8
	goto mQ
mR:
	ty = g + 8
	goto mS
lO:
	kn = g + 8
	goto lP
lQ:
	JG = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if cW&64 != 0 {
		goto mY
	}
	tD = JG
mZ:
	m.StepsLeft = b - 1
	JH = Fn1011(m, kn, tD, bT)
	a = m.M
	b = m.StepsLeft
	cX = base.B2i32(JH == 0)
	goto ag
mY:
	tD = ak + 8
	goto mZ
lR:
	cX = 1
	goto ag
lS:
	tE = ak + 8
	goto lT
lV:
	JL = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if JL&8 != 0 {
		goto bV
	}
	goto lW
lX:
	if tL == 0 {
		goto m0
	}
	if bU == 0 {
		goto m1
	}
	JP = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if cY&64 != 0 {
		goto m2
	}
	tO = JP
m3:
	JQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fE&64 != 0 {
		goto m4
	}
	tP = JQ
m5:
	kr = tP
	ks = bU - 1
	kt = tO
m6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(kr))))
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(kt))))
	tS = base.B2i32(tQ == tR)
	if tQ != tR {
		fF = tS
		goto aT
	}
	tT = 1
	if ks != 0 {
		kr = kr + 2
		ks = ks - tT
		kt = kt + tT
		goto m6
	}
	fF = tS
	goto aT
m0:
	JM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fE&64 != 0 {
		goto m7
	}
	tM = JM
m8:
	JN = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if cY&64 != 0 {
		goto m9
	}
	tN = JN
na:
	m.StepsLeft = b - 1
	JO = Fn1011(m, tM, tN, bU<<1)
	a = m.M
	b = m.StepsLeft
	cZ = base.B2i32(JO == 0)
	goto ah
m7:
	tM = g + 8
	goto m8
m9:
	tN = al + 8
	goto na
m1:
	cZ = 1
	goto ah
m2:
	tO = al + 8
	goto m3
m4:
	tP = g + 8
	goto m5
lY:
	ku = g + 8
	goto lZ
l0:
	JS = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if cY&64 != 0 {
		goto nb
	}
	tU = JS
nc:
	m.StepsLeft = b - 1
	JT = Fn1011(m, ku, tU, bU)
	a = m.M
	b = m.StepsLeft
	cZ = base.B2i32(JT == 0)
	goto ah
nb:
	tU = al + 8
	goto nc
l1:
	cZ = 1
	goto ah
l2:
	tV = al + 8
	goto l3
l5:
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if JX&8 != 0 {
		goto bW
	}
	goto l6
l7:
	if t2 == 0 {
		goto nd
	}
	if bV == 0 {
		goto ne
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if c0&64 != 0 {
		goto nf
	}
	t5 = J1
ng:
	J2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fG&64 != 0 {
		goto nh
	}
	t6 = J2
ni:
	ky = t6
	kz = bV - 1
	kA = t5
nj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(ky))))
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	t9 = base.B2i32(t7 == t8)
	if t7 != t8 {
		fH = t9
		goto aU
	}
	ua = 1
	if kz != 0 {
		ky = ky + 2
		kz = kz - ua
		kA = kA + ua
		goto nj
	}
	fH = t9
	goto aU
nd:
	JY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fG&64 != 0 {
		goto nk
	}
	t3 = JY
nl:
	JZ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if c0&64 != 0 {
		goto nm
	}
	t4 = JZ
nn:
	m.StepsLeft = b - 1
	J0 = Fn1011(m, t3, t4, bV<<1)
	a = m.M
	b = m.StepsLeft
	c1 = base.B2i32(J0 == 0)
	goto ai
nk:
	t3 = g + 8
	goto nl
nm:
	t4 = am + 8
	goto nn
ne:
	c1 = 1
	goto ai
nf:
	t5 = am + 8
	goto ng
nh:
	t6 = g + 8
	goto ni
l8:
	kB = g + 8
	goto l9
ma:
	J4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if c0&64 != 0 {
		goto no
	}
	ub = J4
np:
	m.StepsLeft = b - 1
	J5 = Fn1011(m, kB, ub, bV)
	a = m.M
	b = m.StepsLeft
	c1 = base.B2i32(J5 == 0)
	goto ai
no:
	ub = am + 8
	goto np
mb:
	c1 = 1
	goto ai
mc:
	uc = am + 8
	goto md
mf:
	ui = 1
	goto mi
mg:
	Ka = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if Ka&8 != 0 {
		kF = uh
		goto bX
	}
	goto mh
mj:
	S = w
	N = 7
	goto c
mk:
	uk = 1
	goto mn
ml:
	Kf = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	if Kf&8 != 0 {
		kG = uj
		goto bY
	}
	goto mm
mo:
	S = w
	N = 8
	goto c
mp:
	um = 1
	goto ms
mq:
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if Kk&8 != 0 {
		kH = ul
		goto bZ
	}
	goto mr
mt:
	S = w
	N = 9
	goto c
mu:
	un = 1
	goto mx
mv:
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if Kp&8 != 0 {
		kJ = kI
		goto b0
	}
	goto mw
my:
	uo = 2
	goto mz
bR:
	KA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c + 148
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ut
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = e + 24
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = KA
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if KB == ut {
		goto aV
	}
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	if KC&80 == 0 {
		goto aV
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = m3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	uu = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uu
	if m3&-4294967296 == -489626271744 {
		goto nq
	}
	KD = m.G0
	x = KD - 16
	m.G0 = x
	m4 = *(*int64)(unsafe.Add(a, uint32(c+56)))
	if m4&-4294967296 == -498216206336 {
		goto nr
	}
	a4 = m4
ns:
	bt = a4 & -4294967296
	if bt != -541165879296 {
		goto nt
	}
	m.StepsLeft = b - 1
	KI = Fn1778(m, e, base.I32_wrap_i64(a4), 0)
	a = m.M
	b = m.StepsLeft
	aI = KI
g:
	m.G0 = x + 16
	KZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	K0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kK = aI
	ux = KZ
	uy = K0
nu:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = kK
	*(*int32)(unsafe.Add(a, uint32(uy))) = ux
	if kK != 0 {
		goto aV
	}
	f5 = 0
aW:
	Oh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Oi = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(Oh))) = Oi
	lr = f5
	goto bS
nv:
	m.StepsLeft = b - 1
	Kz = m.T0[us].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, uq, up)
	a = m.M
	b = m.StepsLeft
	if Kz != 0 {
		goto bR
	}
	lr = 0
	goto bS
lz:
	us = *(*int32)(unsafe.Add(a, uint32(ur)+20))
	if us != 0 {
		goto nv
	}
	goto lA
aV:
	W7 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	K1 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if uz == K1 {
		goto nw
	}
	uH = uz
nx:
	K9 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(K9+uH<<3))) = W7 | -498216206336
	La = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = La + 1
	kR = *(*int32)(unsafe.Add(a, uint32(i)))
	Lb = *(*int32)(unsafe.Add(a, uint32(kR)))
	Lc = *(*int32)(unsafe.Add(a, uint32(Lb)))
	kS = *(*int32)(unsafe.Add(a, uint32(Lc)))
	if base.B2i32(25511696 <= uint32(kS))&base.B2i32(uint32(kS) < 25512032) == 0 {
		goto ny
	}
	kU = kS
	c3 = kR
nz:
	if base.B2i32(uint32(kU) < 25512032)&base.B2i32(25511696 <= uint32(kU)) == 0 {
		goto nA
	}
	kX = c3
nB:
	bY = e + 12
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bY
	LM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kY = c + 136
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = kY
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = LM
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kX
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = -532575944704
	LN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = LN
	zZ = *(*int64)(unsafe.Add(a, uint32(kX+16)))
	fR = base.I32_wrap_i64(zZ)
	if fR == 0 {
		k0 = kY
		goto b1
	}
	LO = *(*int32)(unsafe.Add(a, uint32(fR)))
	LP = *(*int32)(unsafe.Add(a, uint32(LO)))
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)))
	if LQ == 25488168 {
		u9 = kY
		goto b2
	}
	aL = fR
nC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(u1)+4)))
	if LR&48 != 0 {
		goto nD
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	LS = *(*int32)(unsafe.Add(a, uint32(u2)+4))
	if LS != 25437567 {
		goto nE
	}
	LT = *(*int32)(unsafe.Add(a, uint32(aL&-1048576)+4))
	LU = *(*int32)(unsafe.Add(a, uint32(LT)+672))
	LV = *(*int32)(unsafe.Add(a, uint32(u1)))
	LW = *(*int32)(unsafe.Add(a, uint32(LV)))
	if LU == LW {
		goto nF
	}
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(u2)+9)))
	if LX != 0 {
		bk = 0
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	if U == 0 {
		bk = U
		goto w
	}
	kZ = U & -1048576
	LY = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if LY != 0 {
		bk = U
		goto w
	}
	u3 = kZ - -64
	LZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u3+int32(uint32(U)>>6)&16380-256)))))
	u4 = int32(uint32(U) >> 3)
	if int32(uint32(LZ)>>(uint(u4)%32))&1 != 0 {
		bk = U
		goto w
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(kZ)+32))
	L0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u5)+8))))
	if L0 != 0 {
		goto nG
	}
	L6 = *(*int32)(unsafe.Add(a, uint32(u5)+12))
	if L6 == 1 {
		bk = U
		goto w
	}
	u6 = 1
	u7 = u4&131071 + u6
	L7 = 0
	Ma = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u3+int32(uint32(u7)>>3)&32764-256)))))
	if int32(uint32(Ma)>>(uint(u7)%32))&u6 == L7 {
		bk = U
		goto w
	}
	m.StepsLeft = b - 1
	Fn3593(m, U)
	a = m.M
	b = m.StepsLeft
	bk = U
w:
	aM = bk
aj:
	if aM != 0 {
		goto nH
	}
nI:
	if aM == 0 {
		goto nJ
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	Mc = *(*int32)(unsafe.Add(a, uint32(aM)))
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)))
	Me = *(*int32)(unsafe.Add(a, uint32(Md)))
	if Me == 25488168 {
		u9 = u8
		goto b2
	}
	k0 = u8
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(bY))) = c + 108
nK:
	va = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	Mi = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if va == Mi {
		goto nL
	}
	vi = va
nM:
	Mq = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	Xc = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(Mq+vi<<3))) = Xc
	Mr = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	k7 = Mr + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = k7
	if N == 2 {
		goto nN
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if MZ == k7 {
		goto nO
	}
	vF = k7
nP:
	M7 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	*(*int64)(unsafe.Add(a, uint32(M7+vF<<3))) = -532575944704
	M8 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = M8 + 1
nQ:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fy
	M9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = M9
	Na = *(*int32)(unsafe.Add(a, uint32(e)+112))
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[2])))
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Nc
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c + 96
	Nd = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = c + 48 | 4
	hB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = hB
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = hB
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hB
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hB
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Nd
	vG = c - -64
	vH = c + 104
	Ne = *(*int32)(unsafe.Add(a, uint32(i)))
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)))
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)))
	Nh = *(*int32)(unsafe.Add(a, uint32(Ng)))
	vI = *(*int32)(unsafe.Add(a, uint32(Nh)+20))
	if vI != 0 {
		goto nR
	}
nS:
	m.StepsLeft = b - 1
	Ni = Fn7007(m, e, i, vH, vG)
	a = m.M
	b = m.StepsLeft
	if Ni != 0 {
		goto b3
	}
	lp = 0
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25377396
	N5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(N5))) = N6
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	N8 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(N7))) = N8
	lq = lp
b5:
	Ob = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Oc = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(Ob))) = Oc
	Od = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Oe = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(Od))) = Oe
	Of = *(*int32)(unsafe.Add(a, uint32(c)+136))
	Og = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(Of))) = Og
	f5 = lq
	goto aW
nq:
	kK = base.I32_wrap_i64(m3)
	ux = uu
	uy = ai
	goto nu
nT:
	KW = *(*int32)(unsafe.Add(a, uint32(e)+112))
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[2])))
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+1300))
	aI = KY
	goto g
nU:
	KU = *(*int32)(unsafe.Add(a, uint32(x)))
	KV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(KU))) = KV
	aI = 0
	goto g
nr:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = m4
	*(*int32)(unsafe.Add(a, uint32(x))) = e + 52
	KE = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = KE
	m.StepsLeft = b - 1
	KF = Fn6869(m, e, 3, x+8)
	a = m.M
	b = m.StepsLeft
	if KF == 0 {
		goto nU
	}
	W6 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	KG = *(*int32)(unsafe.Add(a, uint32(x)))
	KH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(KG))) = KH
	a4 = W6
	goto ns
nV:
	if uint64(a4) <= 18446743528248705023 {
		goto nW
	}
	if bt <= -493921239041 {
		goto nX
	}
	if bt != -493921239040 {
		goto nY
	}
	*(*uint32)(unsafe.Add(a, uint32(x)+8)) = uint32(a4)
	*(*int32)(unsafe.Add(a, uint32(x))) = e + 32
	KN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = KN
	m.StepsLeft = b - 1
	KO = Fn5390(m, e, x+8, 10)
	a = m.M
	b = m.StepsLeft
	KP = *(*int32)(unsafe.Add(a, uint32(x)))
	KQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(KP))) = KQ
	aI = KO
	goto g
nt:
	if bt != -489626271744 {
		goto nV
	}
	aI = base.I32_wrap_i64(a4)
	goto g
nW:
	m.StepsLeft = b - 1
	KJ = Fn1790(m, e, base.F64_reinterpret_i64(a4), 10)
	a = m.M
	b = m.StepsLeft
	aI = KJ
	goto g
b6:
	KR = *(*int32)(unsafe.Add(a, uint32(e)+112))
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[2])))
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+2112))
	aI = KT
	goto g
nX:
	if bt == -532575944704 {
		goto nT
	}
	if bt != -515396075520 {
		goto b6
	}
	KK = *(*int32)(unsafe.Add(a, uint32(e)+112))
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[2])))
	if base.I32_wrap_i64(a4) != 0 {
		goto nZ
	}
	uv = 544
n0:
	KM = *(*int32)(unsafe.Add(a, uint32(KL+uv)))
	aI = KM
	goto g
nZ:
	uv = 1876
	goto n0
nY:
	if bt != -485331304448 {
		goto b6
	}
	uw = 0
	m.StepsLeft = b - 1
	Fn1069(m, e, 634, uw)
	a = m.M
	b = m.StepsLeft
	aI = uw
	goto g
nw:
	F = l0 + 120
	uA = l0 + 144
	K2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if K2 == uA {
		kO = 16
		goto n1
	}
	kL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if kL == 0 {
		goto n2
	}
	if 134217727 < uint32(kL) {
		bW = 0
		goto b7
	}
	kM = 1
	uB = kL << (uint(kM) % 32)
	uC = uB << 3
	bW = base.B2i32(7 < uint32(kM<<(uint(0-base.I32_clz(uC-kM))%32)-uC)) | uB
b7:
	if bW == 0 {
		goto n3
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if K4 != uA {
		goto n4
	}
	kO = bW
n1:
	m.StepsLeft = b - 1
	fM = Fn163(m, F, kO)
	a = m.M
	b = m.StepsLeft
	if fM != 0 {
		goto n5
	}
n6:
	kQ = base.B2i32(fM != 0)
b8:
	if kQ == 0 {
		goto n7
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	uH = K8
	goto nx
n4:
	m.StepsLeft = b - 1
	fO = Fn163(m, F, bW)
	a = m.M
	b = m.StepsLeft
	if fO != 0 {
		goto n8
	}
n9:
	kQ = base.B2i32(fO != 0)
	goto b8
n2:
	bW = 1
	goto b7
n3:
	kN = *(*int32)(unsafe.Add(a, uint32(F)))
	if kN&1 != 0 {
		goto oa
	}
	K3 = 1
	*(*uint8)(unsafe.Add(a, uint32(kN)+74)) = uint8(K3)
ob:
	kQ = 0
	goto b8
oa:
	m.StepsLeft = b - 1
	Fn6732(m, kN&-2)
	a = m.M
	b = m.StepsLeft
	goto ob
n5:
	uD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	K5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fN = 0
oc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uE = fN + uD
	if !(uint32(uE) < uint32(uD+K5<<3)) {
		*(*int32)(unsafe.Add(a, uint32(F)+16)) = kO
		*(*int32)(unsafe.Add(a, uint32(F)+4)) = fM
		goto n6
	}
	W8 = *(*int64)(unsafe.Add(a, uint32(uE)))
	*(*int64)(unsafe.Add(a, uint32(fN+fM))) = W8
	fN = fN + 8
	goto oc
n8:
	uF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fP = 0
	kP = uF
od:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uG = fP + uF
	K6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if !(uint32(uG) < uint32(kP+K6<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, kP)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(F)+16)) = bW
		*(*int32)(unsafe.Add(a, uint32(F)+4)) = fO
		goto n9
	}
	W9 = *(*int64)(unsafe.Add(a, uint32(uG)))
	*(*int64)(unsafe.Add(a, uint32(fP+fO))) = W9
	K7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fP = fP + 8
	kP = K7
	goto od
n7:
	f5 = 0
	goto aW
ak:
	lq = 0
	goto b5
b9:
	N9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Oa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(N9))) = Oa
	goto ak
ca:
	v2 = 0
	m.StepsLeft = b - 1
	Fn11038(m, e, 123, v2, 1)
	a = m.M
	b = m.StepsLeft
	f5 = v2
	goto aW
ny:
	aJ = kR
oe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(uI)+4)))
	if Ld&48 != 0 {
		goto of
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	Le = *(*int32)(unsafe.Add(a, uint32(uJ)+4))
	if Le != 25437567 {
		goto og
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(aJ&-1048576)+4))
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+672))
	Lh = *(*int32)(unsafe.Add(a, uint32(uI)))
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)))
	if Lg == Li {
		goto oh
	}
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(uJ)+9)))
	if Lj != 0 {
		bj = 0
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	if T == 0 {
		bj = T
		goto x
	}
	kT = T & -1048576
	Lk = *(*int32)(unsafe.Add(a, uint32(kT)))
	if Lk != 0 {
		bj = T
		goto x
	}
	uK = kT - -64
	Ll = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uK+int32(uint32(T)>>6)&16380-256)))))
	uL = int32(uint32(T) >> 3)
	if int32(uint32(Ll)>>(uint(uL)%32))&1 != 0 {
		bj = T
		goto x
	}
	uM = *(*int32)(unsafe.Add(a, uint32(kT)+32))
	Lm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uM)+8))))
	if Lm != 0 {
		goto oi
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(uM)+12))
	if Ln == 1 {
		bj = T
		goto x
	}
	uN = 1
	uO = uL&131071 + uN
	Lo = 0
	Lp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uK+int32(uint32(uO)>>3)&32764-256)))))
	if int32(uint32(Lp)>>(uint(uO)%32))&uN == Lo {
		bj = T
		goto x
	}
	m.StepsLeft = b - 1
	Fn3593(m, T)
	a = m.M
	b = m.StepsLeft
	bj = T
x:
	aK = bj
al:
	if aK != 0 {
		goto oj
	}
ok:
	if aK == 0 {
		goto ca
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(aK)))
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	uP = *(*int32)(unsafe.Add(a, uint32(Lr)))
	if base.B2i32(uint32(uP) < 25511696)|base.B2i32(25512032 <= uint32(uP)) != 0 {
		goto ca
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(i)))
	Ls = *(*int32)(unsafe.Add(a, uint32(uQ)))
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)))
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)))
	kU = Lu
	c3 = uQ
	goto nz
of:
	aK = aJ
	goto al
og:
	aK = aJ
	goto al
oh:
	aK = aJ
	goto al
oi:
	m.StepsLeft = b - 1
	Fn3537(m, T)
	a = m.M
	b = m.StepsLeft
	aK = T
	goto al
oj:
	if aK != aJ {
		aJ = aK
		goto oe
	}
	goto ok
nA:
	uR = *(*int32)(unsafe.Add(a, uint32(c3)))
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(uR)+4)))
	if Lv&48 != 0 {
		fQ = c3
		goto aX
	}
	bX = c3
	uS = uR
ol:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+4))
	if Lx != 25437567 {
		fQ = bX
		goto aX
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(bX&-1048576)+4))
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)+672))
	LA = *(*int32)(unsafe.Add(a, uint32(uS)))
	LB = *(*int32)(unsafe.Add(a, uint32(LA)))
	if Lz == LB {
		fQ = bX
		goto aX
	}
	av = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	if av == 0 {
		goto y
	}
	kV = av & -1048576
	LC = *(*int32)(unsafe.Add(a, uint32(kV)))
	if LC != 0 {
		goto y
	}
	uT = kV - -64
	LD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uT+int32(uint32(av)>>6)&16380-256)))))
	uU = int32(uint32(av) >> 3)
	if int32(uint32(LD)>>(uint(uU)%32))&1 != 0 {
		goto y
	}
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+32))
	LE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kW)+8))))
	if LE != 0 {
		goto om
	}
	LI = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	if LI == 1 {
		goto y
	}
	uY = 1
	uZ = uU&131071 + uY
	LJ = 0
	LK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(uT+int32(uint32(uZ)>>3)&32764-256)))))
	if int32(uint32(LK)>>(uint(uZ)%32))&uY == LJ {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3593(m, av)
	a = m.M
	b = m.StepsLeft
y:
	u0 = *(*int32)(unsafe.Add(a, uint32(av)))
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(u0)+4)))
	if LL&48 == 0 {
		bX = av
		uS = u0
		goto ol
	}
	fQ = av
aX:
	kX = fQ
	goto nB
om:
	LF = *(*int32)(unsafe.Add(a, uint32(kW)+4))
	uV = 7
	uW = av & uV
	if uW == uV {
		goto on
	}
	uX = uW
oo:
	m.StepsLeft = b - 1
	Fn3508(m, LF, av&-8, uX)
	a = m.M
	b = m.StepsLeft
	goto y
on:
	LG = int32(*(*uint8)(unsafe.Add(a, uint32(av&-4096)+4)))
	LH = *(*int32)(unsafe.Add(a, uint32(LG<<2)+uint32(_consts[3])))
	uX = LH
	goto oo
b2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = u9
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = fR
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = zZ&4294967295 | -498216206336
	Mf = *(*int32)(unsafe.Add(a, uint32(e)+88))
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)))
	m.StepsLeft = b - 1
	Mh = Fn1079(m, Mg, e, c+128)
	a = m.M
	b = m.StepsLeft
	if Mh == 0 {
		goto ak
	}
	goto nK
nD:
	aM = aL
	goto aj
nE:
	aM = aL
	goto aj
nF:
	aM = aL
	goto aj
nG:
	m.StepsLeft = b - 1
	Fn3537(m, U)
	a = m.M
	b = m.StepsLeft
	aM = U
	goto aj
nH:
	if aL != aM {
		aL = aM
		goto nC
	}
	goto nI
nJ:
	Mb = *(*int32)(unsafe.Add(a, uint32(bY)))
	k0 = Mb
	goto b1
nL:
	G = l0 + 304
	vb = l0 + 328
	Mj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if Mj == vb {
		k4 = 16
		goto op
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if k1 == 0 {
		goto oq
	}
	if 134217727 < uint32(k1) {
		bZ = 0
		goto cb
	}
	k2 = 1
	vc = k1 << (uint(k2) % 32)
	vd = vc << 3
	bZ = base.B2i32(7 < uint32(k2<<(uint(0-base.I32_clz(vd-k2))%32)-vd)) | vc
cb:
	if bZ == 0 {
		goto or
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if Ml != vb {
		goto os
	}
	k4 = bZ
op:
	m.StepsLeft = b - 1
	fS = Fn163(m, G, k4)
	a = m.M
	b = m.StepsLeft
	if fS != 0 {
		goto ot
	}
ou:
	k6 = base.B2i32(fS != 0)
cc:
	if k6 == 0 {
		goto ak
	}
	Mp = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	vi = Mp
	goto nM
os:
	m.StepsLeft = b - 1
	fU = Fn163(m, G, bZ)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		goto ov
	}
ow:
	k6 = base.B2i32(fU != 0)
	goto cc
oq:
	bZ = 1
	goto cb
or:
	k3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if k3&1 != 0 {
		goto ox
	}
	Mk = 1
	*(*uint8)(unsafe.Add(a, uint32(k3)+74)) = uint8(Mk)
oy:
	k6 = 0
	goto cc
ox:
	m.StepsLeft = b - 1
	Fn6732(m, k3&-2)
	a = m.M
	b = m.StepsLeft
	goto oy
ot:
	ve = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Mm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fT = 0
oz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vf = fT + ve
	if !(uint32(vf) < uint32(ve+Mm<<3)) {
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = k4
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = fS
		goto ou
	}
	Xa = *(*int64)(unsafe.Add(a, uint32(vf)))
	*(*int64)(unsafe.Add(a, uint32(fT+fS))) = Xa
	fT = fT + 8
	goto oz
ov:
	vg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fV = 0
	k5 = vg
oA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = fV + vg
	Mn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if !(uint32(vh) < uint32(k5+Mn<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, k5)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(G)+16)) = bZ
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = fU
		goto ow
	}
	Xb = *(*int64)(unsafe.Add(a, uint32(vh)))
	*(*int64)(unsafe.Add(a, uint32(fV+fU))) = Xb
	Mo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fV = fV + 8
	k5 = Mo
	goto oA
nN:
	Ms = *(*int32)(unsafe.Add(a, uint32(e)+52))
	vj = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = vj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Ms
	Mt = *(*int32)(unsafe.Add(a, uint32(e)+112))
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[2])))
	Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	Xd = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c + 48
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Xd | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = vj
	Mw = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = fy
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Mv
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mw
	vk = c + 8
	vl = c + 56
	vm = c + 24
	Mx = *(*int32)(unsafe.Add(a, uint32(i)))
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	Mz = *(*int32)(unsafe.Add(a, uint32(My)))
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)))
	vn = *(*int32)(unsafe.Add(a, uint32(MA)+20))
	if vn != 0 {
		goto oB
	}
oC:
	m.StepsLeft = b - 1
	MB = Fn6978(m, e, i, vl, vk, vm)
	a = m.M
	b = m.StepsLeft
	MC = *(*int32)(unsafe.Add(a, uint32(c)))
	MD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(MC))) = MD
	ME = *(*int32)(unsafe.Add(a, uint32(c)+48))
	MF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ME))) = MF
	if MB == 0 {
		goto b9
	}
oD:
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	ML = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if vp == ML {
		goto oE
	}
	vx = vp
oF:
	MT = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	Xg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(MT+vx<<3))) = Xg
	MU = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = MU + 1
	MV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(MV))) = MW
	goto nQ
oG:
	m.StepsLeft = b - 1
	MG = m.T0[vo].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, i, vl, vk, vm)
	a = m.M
	b = m.StepsLeft
	MH = *(*int32)(unsafe.Add(a, uint32(c)))
	MI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(MH))) = MI
	MJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	MK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(MJ))) = MK
	if MG == 0 {
		goto b9
	}
	goto oD
oB:
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+12))
	if vo != 0 {
		goto oG
	}
	goto oC
oH:
	MX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(MX))) = MY
	lq = 0
	goto b5
oE:
	H = l0 + 304
	vq = l0 + 328
	MM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if MM == vq {
		lb = 16
		goto oI
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if k8 == 0 {
		goto oJ
	}
	if 134217727 < uint32(k8) {
		b0 = 0
		goto cd
	}
	k9 = 1
	vr = k8 << (uint(k9) % 32)
	vs = vr << 3
	b0 = base.B2i32(7 < uint32(k9<<(uint(0-base.I32_clz(vs-k9))%32)-vs)) | vr
cd:
	if b0 == 0 {
		goto oK
	}
	MO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if MO != vq {
		goto oL
	}
	lb = b0
oI:
	m.StepsLeft = b - 1
	fW = Fn163(m, H, lb)
	a = m.M
	b = m.StepsLeft
	if fW != 0 {
		goto oM
	}
oN:
	ld = base.B2i32(fW != 0)
ce:
	if ld == 0 {
		goto oH
	}
	MS = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	vx = MS
	goto oF
oL:
	m.StepsLeft = b - 1
	fY = Fn163(m, H, b0)
	a = m.M
	b = m.StepsLeft
	if fY != 0 {
		goto oO
	}
oP:
	ld = base.B2i32(fY != 0)
	goto ce
oJ:
	b0 = 1
	goto cd
oK:
	la = *(*int32)(unsafe.Add(a, uint32(H)))
	if la&1 != 0 {
		goto oQ
	}
	MN = 1
	*(*uint8)(unsafe.Add(a, uint32(la)+74)) = uint8(MN)
oR:
	ld = 0
	goto ce
oQ:
	m.StepsLeft = b - 1
	Fn6732(m, la&-2)
	a = m.M
	b = m.StepsLeft
	goto oR
oM:
	vt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	MP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fX = 0
oS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vu = fX + vt
	if !(uint32(vu) < uint32(vt+MP<<3)) {
		*(*int32)(unsafe.Add(a, uint32(H)+16)) = lb
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = fW
		goto oN
	}
	Xe = *(*int64)(unsafe.Add(a, uint32(vu)))
	*(*int64)(unsafe.Add(a, uint32(fX+fW))) = Xe
	fX = fX + 8
	goto oS
oO:
	vv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fZ = 0
	lc = vv
oT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vw = fZ + vv
	MQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if !(uint32(vw) < uint32(lc+MQ<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, lc)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(H)+16)) = b0
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = fY
		goto oP
	}
	Xf = *(*int64)(unsafe.Add(a, uint32(vw)))
	*(*int64)(unsafe.Add(a, uint32(fZ+fY))) = Xf
	MR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fZ = fZ + 8
	lc = MR
	goto oT
nO:
	I = l0 + 304
	vy = l0 + 328
	M0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if M0 == vy {
		lh = 16
		goto oU
	}
	le = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if le == 0 {
		goto oV
	}
	if 134217727 < uint32(le) {
		b1 = 0
		goto cf
	}
	lf = 1
	vz = le << (uint(lf) % 32)
	vA = vz << 3
	b1 = base.B2i32(7 < uint32(lf<<(uint(0-base.I32_clz(vA-lf))%32)-vA)) | vz
cf:
	if b1 == 0 {
		goto oW
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if M2 != vy {
		goto oX
	}
	lh = b1
oU:
	m.StepsLeft = b - 1
	f0 = Fn163(m, I, lh)
	a = m.M
	b = m.StepsLeft
	if f0 != 0 {
		goto oY
	}
oZ:
	lj = base.B2i32(f0 != 0)
cg:
	if lj == 0 {
		goto ak
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	vF = M6
	goto nP
oX:
	m.StepsLeft = b - 1
	f2 = Fn163(m, I, b1)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		goto o0
	}
o1:
	lj = base.B2i32(f2 != 0)
	goto cg
oV:
	b1 = 1
	goto cf
oW:
	lg = *(*int32)(unsafe.Add(a, uint32(I)))
	if lg&1 != 0 {
		goto o2
	}
	M1 = 1
	*(*uint8)(unsafe.Add(a, uint32(lg)+74)) = uint8(M1)
o3:
	lj = 0
	goto cg
o2:
	m.StepsLeft = b - 1
	Fn6732(m, lg&-2)
	a = m.M
	b = m.StepsLeft
	goto o3
oY:
	vB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	M3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	f1 = 0
o4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vC = f1 + vB
	if !(uint32(vC) < uint32(vB+M3<<3)) {
		*(*int32)(unsafe.Add(a, uint32(I)+16)) = lh
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = f0
		goto oZ
	}
	Xh = *(*int64)(unsafe.Add(a, uint32(vC)))
	*(*int64)(unsafe.Add(a, uint32(f1+f0))) = Xh
	f1 = f1 + 8
	goto o4
o0:
	vD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f3 = 0
	li = vD
o5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vE = f3 + vD
	M4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if !(uint32(vE) < uint32(li+M4<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, li)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(I)+16)) = b1
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = f2
		goto o1
	}
	Xi = *(*int64)(unsafe.Add(a, uint32(vE)))
	*(*int64)(unsafe.Add(a, uint32(f3+f2))) = Xi
	M5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f3 = f3 + 8
	li = M5
	goto o5
b3:
	Nk = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c + 16 | 4
	z0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25489324
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Nk
	vK = 1
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if Nl == 0 {
		ll = vK
		goto ch
	}
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if Nm&80 == 0 {
		ll = vK
		goto ch
	}
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+41)) = lk
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lk
	Nn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(Nn)
	Xj = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Xj
	ll = lk
ch:
	vL = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if vL != 0 {
		goto o6
	}
	vM = 0
o7:
	if ll != 0 {
		goto o8
	}
	vN = 0
	m.StepsLeft = b - 1
	Np = Fn1079(m, vM, e, c+32)
	a = m.M
	b = m.StepsLeft
	if Np == vN {
		c5 = vN
		goto J
	}
	Xk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if Nq != 0 {
		goto o9
	}
	z1 = -532575944704
pa:
	z2 = z1
pb:
	*(*int64)(unsafe.Add(a, uint32(c))) = z2
	c4 = 0
	b2 = l0 + 288
	vO = *(*int32)(unsafe.Add(a, uint32(b2)+24))
	Nr = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if vO == Nr {
		goto pc
	}
	vP = vO
pd:
	Nu = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	Xl = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(Nu+vP<<3))) = Xl
	Nv = *(*int32)(unsafe.Add(a, uint32(b2)+24))
	vQ = 1
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = Nv + vQ
	vR = vQ
pe:
	if vR == 0 {
		c5 = c4
		goto J
	}
	vS = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	Nw = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if vS == Nw {
		goto pf
	}
	vV = vS
pg:
	Nz = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(Nz+vV<<2))) = 3
	NA = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = NA + 1
	NB = m.G0
	bl = NB - 16
	m.G0 = bl
	*(*int64)(unsafe.Add(a, uint32(bl))) = base.I64_extend_i32_u(N) | base.I64_extend_i32_u(int32(-65502))<<32
	NC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if NC != 0 {
		goto ph
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
pi:
	m.StepsLeft = b - 1
	Nj = m.T0[vJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, vH, vG)
	a = m.M
	b = m.StepsLeft
	if Nj != 0 {
		goto b3
	}
	lp = 0
	goto b4
nR:
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+20))
	if vJ != 0 {
		goto pi
	}
	goto nS
o6:
	No = *(*int32)(unsafe.Add(a, uint32(vL)))
	vM = No
	goto o7
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25489324
	N3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(N3))) = N4
	lp = c5
	goto b4
o8:
	z2 = -532575944704
	goto pb
o9:
	z1 = Xk
	goto pa
pc:
	m.StepsLeft = b - 1
	Ns = Fn162(m, l0+304, 1)
	a = m.M
	b = m.StepsLeft
	if Ns != 0 {
		Nt = *(*int32)(unsafe.Add(a, uint32(b2)+24))
		vP = Nt
		goto pd
	}
	vR = 0
	goto pe
pf:
	vT = 1
	vU = 3
	m.StepsLeft = b - 1
	Nx = Fn11042(m, l0+208, vT, 2, vU, vU, 268435455, 4, vT)
	a = m.M
	b = m.StepsLeft
	if Nx == 0 {
		c5 = c4
		goto J
	}
	Ny = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	vV = Ny
	goto pg
pj:
	if base.B2i32(lm != 0) == 0 {
		c5 = c4
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	NG = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NG
	z3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+156)))
	if z3 == 0 {
		goto pk
	}
	z4 = z3 | -489626271744
pl:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z4
	b3 = c + 8
	m.StepsLeft = b - 1
	NH = Fn6011(m, l0, b3)
	a = m.M
	b = m.StepsLeft
	if NH == 0 {
		b5 = c4
		goto K
	}
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	vY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(base.B2i32(NI != vY)) | -515396075520
	m.StepsLeft = b - 1
	NJ = Fn6011(m, l0, b3)
	a = m.M
	b = m.StepsLeft
	if NJ == vY {
		b5 = c4
		goto K
	}
	ln = *(*int32)(unsafe.Add(a, uint32(e)+88))
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	NK = *(*int32)(unsafe.Add(a, uint32(vZ)))
	NL = *(*int32)(unsafe.Add(a, uint32(NK)))
	b4 = *(*int32)(unsafe.Add(a, uint32(NL)+4))
	NM = *(*int32)(unsafe.Add(a, uint32(b4)+792))
	*(*int32)(unsafe.Add(a, uint32(b4)+792)) = NM + 1
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = b4
	NN = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = NN
	z5 = *(*int64)(unsafe.Add(a, uint32(vZ+32)))
	if z5&-4294967296 == -489626271744 {
		goto pm
	}
	NO = *(*int32)(unsafe.Add(a, uint32(e)+112))
	NP = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[2])))
	NQ = *(*int32)(unsafe.Add(a, uint32(NP)+448))
	v0 = NQ
pn:
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = ln
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(v0) | -489626271744
	lo = 0
	if ln != 0 {
		goto po
	}
	v1 = 0
pp:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = v1
	NS = *(*int32)(unsafe.Add(a, uint32(b4)+792))
	*(*int32)(unsafe.Add(a, uint32(b4)+792)) = NS - 1
	NT = *(*int32)(unsafe.Add(a, uint32(e)+88))
	NU = *(*int32)(unsafe.Add(a, uint32(NT)))
	m.StepsLeft = b - 1
	NV = Fn1079(m, NU, e, b3)
	a = m.M
	b = m.StepsLeft
	if NV == 0 {
		b5 = lo
		goto K
	}
	m.StepsLeft = b - 1
	NW = Fn6011(m, l0, b3)
	a = m.M
	b = m.StepsLeft
	if NW == 0 {
		b5 = lo
		goto K
	}
	m5 = -541165879296
	NX = *(*int32)(unsafe.Add(a, uint32(c)+144))
	z6 = *(*int64)(unsafe.Add(a, uint32(NX+40)))
	if z6&-4294967296 != m5 {
		goto pq
	}
	z7 = z6&4294967295 | m5
pr:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z7
	m.StepsLeft = b - 1
	NY = Fn6011(m, l0, b3)
	a = m.M
	b = m.StepsLeft
	if NY == 0 {
		b5 = lo
		goto K
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	z8 = *(*int64)(unsafe.Add(a, uint32(NZ+48)))
	z9 = -541165879296
	if z8&-4294967296 != z9 {
		goto ps
	}
	Aa = z8&4294967295 | z9
pt:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Aa
	m.StepsLeft = b - 1
	N0 = Fn6011(m, l0, b3)
	a = m.M
	b = m.StepsLeft
	b5 = N0
K:
	N1 = *(*int32)(unsafe.Add(a, uint32(c)))
	N2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(N1))) = N2
	c5 = b5
	goto J
pu:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
ph:
	ND = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ND == 0 {
		goto pu
	}
	f4 = 0
pv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lm = Fn2400(m, l0+4, 8-f4, bl+12)
	a = m.M
	b = m.StepsLeft
	if lm != 0 {
		goto pw
	}
	NF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, NF)
	a = m.M
	b = m.StepsLeft
px:
	m.G0 = bl + 16
	goto pj
pw:
	vW = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if vW != 0 {
		goto py
	}
pz:
	NE = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	vX = NE + f4
	if uint32(vX) < 8 {
		f4 = vX
		goto pv
	}
	goto px
py:
	base.MemoryCopy(m, lm, f4+bl, vW)
	goto pz
pk:
	z4 = -532575944704
	goto pl
pm:
	v0 = base.I32_wrap_i64(z5)
	goto pn
po:
	NR = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	v1 = NR
	goto pp
pq:
	z7 = m5
	goto pr
ps:
	Aa = -541165879295
	goto pt
e3:
	Os = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Ot = Fn6008(m, l0, -65506, Os)
	a = m.M
	b = m.StepsLeft
	v3 = Ot
	goto e4
d4:
	aO = aN
	goto P
d5:
	aO = aN
	goto P
d6:
	aO = aN
	goto P
d7:
	m.StepsLeft = b - 1
	Fn3537(m, V)
	a = m.M
	b = m.StepsLeft
	aO = V
	goto P
d8:
	if aO != aN {
		aN = aO
		goto d3
	}
	goto d9
ea:
	ON = m.G0
	n = ON - 48
	m.G0 = n
	lv = *(*int32)(unsafe.Add(a, uint32(l0)))
	lw = *(*int32)(unsafe.Add(a, uint32(i)))
	OO = *(*int32)(unsafe.Add(a, uint32(lw)))
	OP = *(*int32)(unsafe.Add(a, uint32(OO)))
	wf = *(*int32)(unsafe.Add(a, uint32(OP)))
	if base.B2i32(uint32(wf) < 25493792)|base.B2i32(25494656 <= uint32(wf)) == 0 {
		goto pA
	}
	aP = lw
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = *(*int32)(unsafe.Add(a, uint32(aP)))
	OQ = int32(*(*uint8)(unsafe.Add(a, uint32(wg)+4)))
	if OQ&48 != 0 {
		goto pC
	}
	wh = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	OR = *(*int32)(unsafe.Add(a, uint32(wh)+4))
	if OR != 25437567 {
		goto pD
	}
	OS = *(*int32)(unsafe.Add(a, uint32(aP&-1048576)+4))
	OT = *(*int32)(unsafe.Add(a, uint32(OS)+672))
	OU = *(*int32)(unsafe.Add(a, uint32(wg)))
	OV = *(*int32)(unsafe.Add(a, uint32(OU)))
	if OT == OV {
		goto pE
	}
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(wh)+9)))
	if OW != 0 {
		bn = 0
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	if W == 0 {
		bn = W
		goto z
	}
	lx = W & -1048576
	OX = *(*int32)(unsafe.Add(a, uint32(lx)))
	if OX != 0 {
		bn = W
		goto z
	}
	wi = lx - -64
	OY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wi+int32(uint32(W)>>6)&16380-256)))))
	wj = int32(uint32(W) >> 3)
	if int32(uint32(OY)>>(uint(wj)%32))&1 != 0 {
		bn = W
		goto z
	}
	wk = *(*int32)(unsafe.Add(a, uint32(lx)+32))
	OZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wk)+8))))
	if OZ != 0 {
		goto pF
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(wk)+12))
	if O0 == 1 {
		bn = W
		goto z
	}
	wl = 1
	wm = wj&131071 + wl
	O1 = 0
	O2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(wi+int32(uint32(wm)>>3)&32764-256)))))
	if int32(uint32(O2)>>(uint(wm)%32))&wl == O1 {
		bn = W
		goto z
	}
	m.StepsLeft = b - 1
	Fn3593(m, W)
	a = m.M
	b = m.StepsLeft
	bn = W
z:
	aQ = bn
am:
	if aQ != 0 {
		goto pG
	}
pH:
	O3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	O4 = *(*int32)(unsafe.Add(a, uint32(O3)))
	wn = *(*int32)(unsafe.Add(a, uint32(O4)))
	if base.B2i32(uint32(wn) < 25493792)|base.B2i32(25494656 <= uint32(wn)) != 0 {
		goto k
	}
	ly = aQ
pI:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = lv + 12
	O5 = *(*int32)(unsafe.Add(a, uint32(lv)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = O5
	*(*int32)(unsafe.Add(a, uint32(lv)+12)) = n + 20
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ly
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lz = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	O6 = *(*int32)(unsafe.Add(a, uint32(ly)))
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(O7)+4))
	O8 = *(*int32)(unsafe.Add(a, uint32(f7)+792))
	*(*int32)(unsafe.Add(a, uint32(f7)+792)) = O8 + 1
	*(*int32)(unsafe.Add(a, uint32(b6)+88)) = f7
	O9 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	*(*int32)(unsafe.Add(a, uint32(b6)+84)) = O9
	wo = 0
	Pa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Pb = Fn6050(m, Pa, n+28)
	a = m.M
	b = m.StepsLeft
	if Pb == wo {
		dg = wo
		goto L
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)))
	Pe = *(*int32)(unsafe.Add(a, uint32(Pd)))
	lA = *(*int32)(unsafe.Add(a, uint32(Pe)))
	wp = 25494368
	if uint32(lA) < uint32(wp) {
		goto pJ
	}
	wq = wp
pK:
	if uint32(lA) < 25494080 {
		goto pL
	}
	wr = wq
pM:
	Pf = base.I32_div_s(lA-wr, int32(24))
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(Pf) | -281337537757184
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Pg == 0 {
		goto b
	}
	Ph = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Ph == 0 {
		goto aY
	}
	j = l0 + 4
	f8 = 0
pN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = 8 - f8
	ws = n + 32
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Pi != 0 {
		goto pO
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
pP:
	r = dg
	q = d
	goto a
pA:
	ly = lw
	goto pI
pC:
	aQ = aP
	goto am
pD:
	aQ = aP
	goto am
pE:
	aQ = aP
	goto am
pF:
	m.StepsLeft = b - 1
	Fn3537(m, W)
	a = m.M
	b = m.StepsLeft
	aQ = W
	goto am
pG:
	if aQ != aP {
		aP = aQ
		goto pB
	}
	goto pH
aY:
	goto d
L:
	lM = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	*(*int32)(unsafe.Add(a, uint32(b6)+88)) = lz
	if lz != 0 {
		goto pQ
	}
	wZ = 0
pR:
	*(*int32)(unsafe.Add(a, uint32(b6)+84)) = wZ
	if lM != 0 {
		goto pS
	}
pT:
	Qt = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Qu = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(Qt))) = Qu
	m.G0 = n + 48
	goto pP
pJ:
	wq = 25494080
	goto pK
pL:
	wr = 25493792
	goto pM
pU:
	Qq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Qq)
	a = m.M
	b = m.StepsLeft
	dg = 0
	goto L
pV:
	Qn = *(*int32)(unsafe.Add(a, uint32(l0)))
	Qo = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Qp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn6010(m, Qn, Qo, 5, Qp)
	a = m.M
	b = m.StepsLeft
	dg = 0
	goto L
pW:
	Qm = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Qm)
	a = m.M
	b = m.StepsLeft
	dg = 0
	goto L
pX:
	an = *(*int32)(unsafe.Add(a, uint32(n)+28))
	wz = *(*int32)(unsafe.Add(a, uint32(an+24)))
	if wz != 0 {
		da = wz
		goto an
	}
	b7 = 0
	Pt = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(Pt-16))))
	if Pu&8 != 0 {
		a2 = b7
		goto i
	}
	Ab = *(*int64)(unsafe.Add(a, uint32(an+16)))
	if Ab&-4294967296 == -515396075520 {
		a2 = b7
		goto i
	}
	wA = base.I32_wrap_i64(Ab)
	if wA == 0 {
		a2 = b7
		goto i
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(wA+40)))
	if base.B2i32(Ac&8 == 0) == 0 {
		goto pY
	}
	if Ac&16 == 0 {
		a2 = b7
		goto i
	}
	Pv = *(*int32)(unsafe.Add(a, uint32(an+24)))
	if Pv != 0 {
		a2 = b7
		goto i
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(an+32)))
	if Pw != 0 {
		a2 = b7
		goto i
	}
	Px = *(*int32)(unsafe.Add(a, uint32(an+56)))
	if Px != 0 {
		a2 = 1
		goto i
	}
	Py = *(*int32)(unsafe.Add(a, uint32(an - -64)))
	a2 = base.B2i32(Py != 0)
i:
	wB = a2
pZ:
	if wB != 0 {
		goto pV
	}
	ge = 0
	Pz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(Pz-16))))
	if PA&8 == ge {
		da = ge
		goto an
	}
	wC = *(*int32)(unsafe.Add(a, uint32(an+16)))
	PB = *(*int32)(unsafe.Add(a, uint32(wC)))
	PC = *(*int32)(unsafe.Add(a, uint32(PB)))
	PD = *(*int32)(unsafe.Add(a, uint32(PC)))
	if PD != 25489056 {
		da = ge
		goto an
	}
	PE = *(*int32)(unsafe.Add(a, uint32(an+48)))
	if PE == 0 {
		da = ge
		goto an
	}
	PF = *(*int32)(unsafe.Add(a, uint32(wC+16)))
	PG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(PF)+8))))
	PH = *(*int32)(unsafe.Add(a, uint32(an+32)))
	PI = *(*int32)(unsafe.Add(a, uint32(an)))
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)))
	c9 = *(*int32)(unsafe.Add(a, uint32(PJ)))
	if base.B2i32(uint32(c9) < 25493792)|base.B2i32(25494656 <= uint32(c9)) != 0 {
		goto p0
	}
	wD = 25494368
	if uint32(c9) < uint32(wD) {
		goto p1
	}
	wE = wD
p2:
	if uint32(c9) < 25494080 {
		goto p3
	}
	wF = wE
p4:
	lE = base.I32_div_s(c9-wF, int32(24))
	if base.B2i32(14 < uint32(lE))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(lE)%32))&1 == 0) != 0 {
		goto p5
	}
	PK = *(*int32)(unsafe.Add(a, uint32(lE<<2)+uint32(_consts[1])))
	wG = PK
p6:
	PL = base.I32_div_u_s(PG-PH, wG)
	da = PL
an:
	wH = *(*int32)(unsafe.Add(a, uint32(n)+28))
	PM = *(*int32)(unsafe.Add(a, uint32(wH)))
	PN = *(*int32)(unsafe.Add(a, uint32(PM)))
	wI = *(*int32)(unsafe.Add(a, uint32(PN)))
	if base.B2i32(uint32(wI) < 25494368)|base.B2i32(25494656 <= uint32(wI)) == 0 {
		goto p7
	}
p8:
	Ad = base.I64_extend_i32_u(da)
p9:
	*(*int64)(unsafe.Add(a, uint32(n))) = Ad
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if PP == 0 {
		goto b
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if PQ == 0 {
		goto aY
	}
	gf = 0
qa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = 8 - gf
	wJ = n + 32
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if PR != 0 {
		goto qb
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if c8 == 0 {
		goto pW
	}
	wx = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if wx != 0 {
		goto qc
	}
qd:
	Ps = *(*int32)(unsafe.Add(a, uint32(n)+32))
	wy = Ps + f8
	if uint32(wy) < 8 {
		f8 = wy
		goto pN
	}
	goto pX
qe:
	m.StepsLeft = b - 1
	Fn1062(m, gc)
	a = m.M
	b = m.StepsLeft
	c8 = 0
	goto ao
qf:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
qg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
pO:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if c6 == 0 {
		goto qg
	}
	wt = l0 + 8
	ga = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ga == 0 {
		goto ci
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(wt)))
	lB = Pj + ga*12
	lC = *(*int32)(unsafe.Add(a, uint32(lB-4)))
	wu = lB - 8
	c7 = *(*int32)(unsafe.Add(a, uint32(wu)))
	if uint32(lC) < uint32(c7) {
		goto qf
	}
	if c7 == lC {
		goto ci
	}
	wv = lC - c7
	if uint32(wv) < uint32(f9) {
		goto qh
	}
	gb = f9
qi:
	*(*int32)(unsafe.Add(a, uint32(wu))) = gb + c7
	Pk = *(*int32)(unsafe.Add(a, uint32(lB-12)))
	Pl = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Pl + gb
	*(*int32)(unsafe.Add(a, uint32(ws))) = gb
	c8 = Pk + c7
	goto ao
ci:
	m.StepsLeft = b - 1
	gc = Fn1061(m, c6)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		goto qj
	}
	Pm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Pm == ga {
		goto qk
	}
	ww = ga
ql:
	Pp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lD = Pp + ww*12
	*(*int32)(unsafe.Add(a, uint32(lD)+8)) = c6
	if uint32(c6) < uint32(f9) {
		goto qm
	}
	gd = f9
qn:
	*(*int32)(unsafe.Add(a, uint32(lD)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(lD))) = gc
	Pq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Pq + 1
	Pr = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Pr + gd
	*(*int32)(unsafe.Add(a, uint32(ws))) = gd
	c8 = gc
	goto ao
qh:
	gb = wv
	goto qi
qj:
	c8 = 0
	goto ao
qk:
	m.StepsLeft = b - 1
	Pn = Fn2399(m, wt)
	a = m.M
	b = m.StepsLeft
	if Pn == 0 {
		goto qe
	}
	Po = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ww = Po
	goto ql
qm:
	gd = c6
	goto qn
qc:
	base.MemoryCopy(m, c8, f8+n, wx)
	goto qd
pY:
	wB = 1
	goto pZ
p5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
p0:
	wG = 1
	goto p6
p1:
	wE = 25494080
	goto p2
p3:
	wF = 25493792
	goto p4
p7:
	PO = *(*int32)(unsafe.Add(a, uint32(wH+48)))
	if PO != 0 {
		Ad = -1
		goto p9
	}
	goto p8
qo:
	P2 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Xm = *(*int64)(unsafe.Add(a, uint32(P2+16)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Xm
	lI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n))) = lI + 52
	P3 = *(*int32)(unsafe.Add(a, uint32(lI)+52))
	*(*int32)(unsafe.Add(a, uint32(lI)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P3
	wQ = 0
	m.StepsLeft = b - 1
	P4 = Fn6009(m, l0, n+8)
	a = m.M
	b = m.StepsLeft
	if P4 != 0 {
		goto qp
	}
	wY = wQ
qq:
	Qk = *(*int32)(unsafe.Add(a, uint32(n)))
	Ql = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(Qk))) = Ql
	dg = wY
	goto L
ap:
	if dd == 0 {
		goto pU
	}
	wO = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if wO != 0 {
		goto qr
	}
qs:
	P1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	wP = P1 + gf
	if uint32(wP) < 8 {
		gf = wP
		goto qa
	}
	goto qo
qt:
	m.StepsLeft = b - 1
	Fn1062(m, gj)
	a = m.M
	b = m.StepsLeft
	dd = 0
	goto ap
qu:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
qv:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
qb:
	db = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if db == 0 {
		goto qv
	}
	wK = l0 + 8
	gh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gh == 0 {
		goto cj
	}
	PS = *(*int32)(unsafe.Add(a, uint32(wK)))
	lF = PS + gh*12
	lG = *(*int32)(unsafe.Add(a, uint32(lF-4)))
	wL = lF - 8
	dc = *(*int32)(unsafe.Add(a, uint32(wL)))
	if uint32(lG) < uint32(dc) {
		goto qu
	}
	if dc == lG {
		goto cj
	}
	wM = lG - dc
	if uint32(wM) < uint32(gg) {
		goto qw
	}
	gi = gg
qx:
	*(*int32)(unsafe.Add(a, uint32(wL))) = gi + dc
	PT = *(*int32)(unsafe.Add(a, uint32(lF-12)))
	PU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = PU + gi
	*(*int32)(unsafe.Add(a, uint32(wJ))) = gi
	dd = PT + dc
	goto ap
cj:
	m.StepsLeft = b - 1
	gj = Fn1061(m, db)
	a = m.M
	b = m.StepsLeft
	if gj == 0 {
		goto qy
	}
	PV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if PV == gh {
		goto qz
	}
	wN = gh
qA:
	PY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lH = PY + wN*12
	*(*int32)(unsafe.Add(a, uint32(lH)+8)) = db
	if uint32(db) < uint32(gg) {
		goto qB
	}
	gk = gg
qC:
	*(*int32)(unsafe.Add(a, uint32(lH)+4)) = gk
	*(*int32)(unsafe.Add(a, uint32(lH))) = gj
	PZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = PZ + 1
	P0 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = P0 + gk
	*(*int32)(unsafe.Add(a, uint32(wJ))) = gk
	dd = gj
	goto ap
qw:
	gi = wM
	goto qx
qy:
	dd = 0
	goto ap
qz:
	m.StepsLeft = b - 1
	PW = Fn2399(m, wK)
	a = m.M
	b = m.StepsLeft
	if PW == 0 {
		goto qt
	}
	PX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	wN = PX
	goto qA
qB:
	gk = db
	goto qC
qr:
	base.MemoryCopy(m, dd, gf+n, wO)
	goto qs
qp:
	P5 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	Xn = int64(*(*uint32)(unsafe.Add(a, uint32(P5+32))))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = Xn
	P6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P6 == 0 {
		goto b
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P7 == 0 {
		goto aY
	}
	gl = wQ
qD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = 8 - gl
	wR = n + 44
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P8 != 0 {
		goto qE
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	wY = base.B2i32(b8 != 0)
	goto qq
qF:
	Qj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Qj)
	a = m.M
	b = m.StepsLeft
	goto ck
aq:
	if b8 != 0 {
		goto qG
	}
	goto qF
qH:
	m.StepsLeft = b - 1
	Fn1062(m, gq)
	a = m.M
	b = m.StepsLeft
	b8 = 0
	goto aq
qI:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
qJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
qE:
	de = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if de == 0 {
		goto qJ
	}
	wS = l0 + 8
	gn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gn == 0 {
		goto cl
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(wS)))
	lJ = P9 + gn*12
	lK = *(*int32)(unsafe.Add(a, uint32(lJ-4)))
	wT = lJ - 8
	df = *(*int32)(unsafe.Add(a, uint32(wT)))
	if uint32(lK) < uint32(df) {
		goto qI
	}
	if df == lK {
		goto cl
	}
	wU = lK - df
	if uint32(wU) < uint32(gm) {
		goto qK
	}
	gp = gm
qL:
	*(*int32)(unsafe.Add(a, uint32(wT))) = gp + df
	Qa = *(*int32)(unsafe.Add(a, uint32(lJ-12)))
	Qb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Qb + gp
	*(*int32)(unsafe.Add(a, uint32(wR))) = gp
	b8 = Qa + df
	goto aq
cl:
	m.StepsLeft = b - 1
	gq = Fn1061(m, de)
	a = m.M
	b = m.StepsLeft
	if gq == 0 {
		goto qM
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Qc == gn {
		goto qN
	}
	wV = gn
qO:
	Qf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lL = Qf + wV*12
	*(*int32)(unsafe.Add(a, uint32(lL)+8)) = de
	if uint32(de) < uint32(gm) {
		goto qP
	}
	gr = gm
qQ:
	*(*int32)(unsafe.Add(a, uint32(lL)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(lL))) = gq
	Qg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Qg + 1
	Qh = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Qh + gr
	*(*int32)(unsafe.Add(a, uint32(wR))) = gr
	b8 = gq
	goto aq
qK:
	gp = wU
	goto qL
qM:
	b8 = 0
	goto aq
qN:
	m.StepsLeft = b - 1
	Qd = Fn2399(m, wS)
	a = m.M
	b = m.StepsLeft
	if Qd == 0 {
		goto qH
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(j)+8))
	wV = Qe
	goto qO
qP:
	gr = de
	goto qQ
qG:
	wW = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if wW != 0 {
		goto qR
	}
qS:
	Qi = *(*int32)(unsafe.Add(a, uint32(n)+44))
	wX = Qi + gl
	if uint32(wX) < 8 {
		gl = wX
		goto qD
	}
	goto ck
qR:
	base.MemoryCopy(m, b8, n+32+gl, wW)
	goto qS
pQ:
	Qr = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	wZ = Qr
	goto pR
pS:
	Qs = *(*int32)(unsafe.Add(a, uint32(lM)+792))
	*(*int32)(unsafe.Add(a, uint32(lM)+792)) = Qs - 1
	goto pT
eb:
	xa = 1
	goto ek
ed:
	aS = aR
	goto Q
ee:
	aS = aR
	goto Q
ef:
	aS = aR
	goto Q
eg:
	m.StepsLeft = b - 1
	Fn3537(m, X)
	a = m.M
	b = m.StepsLeft
	aS = X
	goto Q
eh:
	if aS != aR {
		aR = aS
		goto ec
	}
	goto ei
el:
	QM = m.G0
	o = QM - 48
	m.G0 = o
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	QN = *(*int32)(unsafe.Add(a, uint32(dh)))
	QO = *(*int32)(unsafe.Add(a, uint32(QN)))
	lR = *(*int32)(unsafe.Add(a, uint32(QO)))
	if lR == 25358440 {
		goto qT
	}
	if lR == 25358528 {
		goto qU
	}
	if lR == 25358416 {
		goto qV
	}
	aT = dh
qW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = *(*int32)(unsafe.Add(a, uint32(aT)))
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(xb)+4)))
	if QP&48 != 0 {
		goto qX
	}
	xc = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	QQ = *(*int32)(unsafe.Add(a, uint32(xc)+4))
	if QQ != 25437567 {
		goto qY
	}
	QR = *(*int32)(unsafe.Add(a, uint32(aT&-1048576)+4))
	QS = *(*int32)(unsafe.Add(a, uint32(QR)+672))
	QT = *(*int32)(unsafe.Add(a, uint32(xb)))
	QU = *(*int32)(unsafe.Add(a, uint32(QT)))
	if QS == QU {
		goto qZ
	}
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(xc)+9)))
	if QV != 0 {
		bp = 0
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	if Y == 0 {
		bp = Y
		goto A
	}
	lS = Y & -1048576
	QW = *(*int32)(unsafe.Add(a, uint32(lS)))
	if QW != 0 {
		bp = Y
		goto A
	}
	xd = lS - -64
	QX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xd+int32(uint32(Y)>>6)&16380-256)))))
	xe = int32(uint32(Y) >> 3)
	if int32(uint32(QX)>>(uint(xe)%32))&1 != 0 {
		bp = Y
		goto A
	}
	xf = *(*int32)(unsafe.Add(a, uint32(lS)+32))
	QY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xf)+8))))
	if QY != 0 {
		goto q0
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(xf)+12))
	if QZ == 1 {
		bp = Y
		goto A
	}
	xg = 1
	xh = xe&131071 + xg
	Q0 = 0
	Q1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(xd+int32(uint32(xh)>>3)&32764-256)))))
	if int32(uint32(Q1)>>(uint(xh)%32))&xg == Q0 {
		bp = Y
		goto A
	}
	m.StepsLeft = b - 1
	Fn3593(m, Y)
	a = m.M
	b = m.StepsLeft
	bp = Y
A:
	az = bp
ar:
	if az != 0 {
		goto q1
	}
q2:
	Q2 = *(*int32)(unsafe.Add(a, uint32(az)))
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)))
	lT = *(*int32)(unsafe.Add(a, uint32(Q3)))
	if base.B2i32(lT == 25358440)|base.B2i32(lT == 25358528) != 0 {
		b9 = az
		goto as
	}
	if lT != 25358416 {
		goto k
	}
	b9 = az
as:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = lQ + 12
	Q4 = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = Q4
	*(*int32)(unsafe.Add(a, uint32(lQ)+12)) = o + 20
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	lU = *(*int32)(unsafe.Add(a, uint32(ca)+88))
	Q5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)))
	gs = *(*int32)(unsafe.Add(a, uint32(Q6)+4))
	Q7 = *(*int32)(unsafe.Add(a, uint32(gs)+792))
	*(*int32)(unsafe.Add(a, uint32(gs)+792)) = Q7 + 1
	*(*int32)(unsafe.Add(a, uint32(ca)+88)) = gs
	Q8 = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	*(*int32)(unsafe.Add(a, uint32(ca)+84)) = Q8
	*(*int64)(unsafe.Add(a, uint32(o))) = -281333242789888
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q9 == 0 {
		goto b
	}
	Ra = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Ra == 0 {
		goto aZ
	}
	k = l0 + 4
	gt = 0
q3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = 8 - gt
	xi = o + 32
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Rb != 0 {
		goto q4
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
q5:
	r = gM
	q = d
	goto a
qT:
	b9 = dh
	goto as
qU:
	b9 = dh
	goto as
qV:
	b9 = dh
	goto as
qX:
	az = aT
	goto ar
qY:
	az = aT
	goto ar
qZ:
	az = aT
	goto ar
q0:
	m.StepsLeft = b - 1
	Fn3537(m, Y)
	a = m.M
	b = m.StepsLeft
	az = Y
	goto ar
q1:
	if az != aT {
		aT = az
		goto qW
	}
	goto q2
aZ:
	goto d
at:
	l8 = *(*int32)(unsafe.Add(a, uint32(ca)+88))
	*(*int32)(unsafe.Add(a, uint32(ca)+88)) = lU
	if lU != 0 {
		goto q6
	}
	xO = 0
q7:
	*(*int32)(unsafe.Add(a, uint32(ca)+84)) = xO
	if l8 != 0 {
		goto q8
	}
q9:
	Sn = *(*int32)(unsafe.Add(a, uint32(o)+20))
	So = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(Sn))) = So
	m.G0 = o + 48
	goto q5
ra:
	Sk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Sk)
	a = m.M
	b = m.StepsLeft
	gM = 0
	goto at
rb:
	Sh = *(*int32)(unsafe.Add(a, uint32(l0)))
	Si = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Sj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn6010(m, Sh, Si, 5, Sj)
	a = m.M
	b = m.StepsLeft
	gM = 0
	goto at
rc:
	Sg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Sg)
	a = m.M
	b = m.StepsLeft
	gM = 0
	goto at
rd:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+28))
	xp = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	if xp != 0 {
		dm = xp
		goto au
	}
	cb = 0
	Rm = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(Rm-16))))
	if Rn&8 != 0 {
		a3 = cb
		goto j
	}
	Ae = *(*int64)(unsafe.Add(a, uint32(ao+16)))
	if Ae&-4294967296 == -515396075520 {
		a3 = cb
		goto j
	}
	xq = base.I32_wrap_i64(Ae)
	if xq == 0 {
		a3 = cb
		goto j
	}
	Af = *(*int64)(unsafe.Add(a, uint32(xq+40)))
	if base.B2i32(Af&8 == 0) == 0 {
		goto re
	}
	if Af&16 == 0 {
		a3 = cb
		goto j
	}
	Ro = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	if Ro != 0 {
		a3 = cb
		goto j
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	if Rp != 0 {
		a3 = cb
		goto j
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	if Rq != 0 {
		a3 = 1
		goto j
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(ao - -64)))
	a3 = base.B2i32(Rr != 0)
j:
	xr = a3
rf:
	if xr != 0 {
		goto rb
	}
	gz = 0
	Rs = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(Rs-16))))
	if Rt&8 == gz {
		dm = gz
		goto au
	}
	xs = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	Ru = *(*int32)(unsafe.Add(a, uint32(xs)))
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)))
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)))
	if Rw != 25489056 {
		dm = gz
		goto au
	}
	Rx = *(*int32)(unsafe.Add(a, uint32(ao+48)))
	if Rx == 0 {
		dm = gz
		goto au
	}
	Ry = *(*int32)(unsafe.Add(a, uint32(xs+16)))
	Rz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Ry)+8))))
	RA = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	RB = *(*int32)(unsafe.Add(a, uint32(ao)))
	RC = *(*int32)(unsafe.Add(a, uint32(RB)))
	dl = *(*int32)(unsafe.Add(a, uint32(RC)))
	if base.B2i32(uint32(dl) < 25493792)|base.B2i32(25494656 <= uint32(dl)) != 0 {
		goto rg
	}
	xt = 25494368
	if uint32(dl) < uint32(xt) {
		goto rh
	}
	xu = xt
ri:
	if uint32(dl) < 25494080 {
		goto rj
	}
	xv = xu
rk:
	lY = base.I32_div_s(dl-xv, int32(24))
	if base.B2i32(14 < uint32(lY))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(lY)%32))&1 == 0) != 0 {
		goto rl
	}
	RD = *(*int32)(unsafe.Add(a, uint32(lY<<2)+uint32(_consts[1])))
	xw = RD
rm:
	RE = base.I32_div_u_s(Rz-RA, xw)
	dm = RE
au:
	xx = *(*int32)(unsafe.Add(a, uint32(o)+28))
	RF = *(*int32)(unsafe.Add(a, uint32(xx)))
	RG = *(*int32)(unsafe.Add(a, uint32(RF)))
	RH = *(*int32)(unsafe.Add(a, uint32(RG)))
	if RH == 25358416 {
		goto rn
	}
ro:
	Ag = base.I64_extend_i32_u(dm)
rp:
	*(*int64)(unsafe.Add(a, uint32(o))) = Ag
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if RJ == 0 {
		goto b
	}
	RK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if RK == 0 {
		goto aZ
	}
	gA = 0
rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = 8 - gA
	xy = o + 32
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if RL != 0 {
		goto rr
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if dk == 0 {
		goto rc
	}
	xn = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if xn != 0 {
		goto rs
	}
rt:
	Rl = *(*int32)(unsafe.Add(a, uint32(o)+32))
	xo = Rl + gt
	if uint32(xo) < 8 {
		gt = xo
		goto q3
	}
	goto rd
ru:
	m.StepsLeft = b - 1
	Fn1062(m, gx)
	a = m.M
	b = m.StepsLeft
	dk = 0
	goto av
rv:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
rw:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
q4:
	di = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if di == 0 {
		goto rw
	}
	xj = l0 + 8
	gv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gv == 0 {
		goto cm
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(xj)))
	lV = Rc + gv*12
	lW = *(*int32)(unsafe.Add(a, uint32(lV-4)))
	xk = lV - 8
	dj = *(*int32)(unsafe.Add(a, uint32(xk)))
	if uint32(lW) < uint32(dj) {
		goto rv
	}
	if dj == lW {
		goto cm
	}
	xl = lW - dj
	if uint32(xl) < uint32(gu) {
		goto rx
	}
	gw = gu
ry:
	*(*int32)(unsafe.Add(a, uint32(xk))) = gw + dj
	Rd = *(*int32)(unsafe.Add(a, uint32(lV-12)))
	Re = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Re + gw
	*(*int32)(unsafe.Add(a, uint32(xi))) = gw
	dk = Rd + dj
	goto av
cm:
	m.StepsLeft = b - 1
	gx = Fn1061(m, di)
	a = m.M
	b = m.StepsLeft
	if gx == 0 {
		goto rz
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Rf == gv {
		goto rA
	}
	xm = gv
rB:
	Ri = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lX = Ri + xm*12
	*(*int32)(unsafe.Add(a, uint32(lX)+8)) = di
	if uint32(di) < uint32(gu) {
		goto rC
	}
	gy = gu
rD:
	*(*int32)(unsafe.Add(a, uint32(lX)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(lX))) = gx
	Rj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Rj + 1
	Rk = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Rk + gy
	*(*int32)(unsafe.Add(a, uint32(xi))) = gy
	dk = gx
	goto av
rx:
	gw = xl
	goto ry
rz:
	dk = 0
	goto av
rA:
	m.StepsLeft = b - 1
	Rg = Fn2399(m, xj)
	a = m.M
	b = m.StepsLeft
	if Rg == 0 {
		goto ru
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	xm = Rh
	goto rB
rC:
	gy = di
	goto rD
rs:
	base.MemoryCopy(m, dk, gt+o, xn)
	goto rt
re:
	xr = 1
	goto rf
rl:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
rg:
	xw = 1
	goto rm
rh:
	xu = 25494080
	goto ri
rj:
	xv = 25493792
	goto rk
rn:
	RI = *(*int32)(unsafe.Add(a, uint32(xx+48)))
	if RI != 0 {
		Ag = -1
		goto rp
	}
	goto ro
rE:
	RW = *(*int32)(unsafe.Add(a, uint32(o)+28))
	Xo = *(*int64)(unsafe.Add(a, uint32(RW+16)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = Xo
	l4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l4 + 52
	RX = *(*int32)(unsafe.Add(a, uint32(l4)+52))
	*(*int32)(unsafe.Add(a, uint32(l4)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = RX
	xF = 0
	m.StepsLeft = b - 1
	RY = Fn6009(m, l0, o+8)
	a = m.M
	b = m.StepsLeft
	if RY != 0 {
		goto rF
	}
	xN = xF
rG:
	Se = *(*int32)(unsafe.Add(a, uint32(o)))
	Sf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(Se))) = Sf
	gM = xN
	goto at
aw:
	if dp == 0 {
		goto ra
	}
	xD = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if xD != 0 {
		goto rH
	}
rI:
	RV = *(*int32)(unsafe.Add(a, uint32(o)+32))
	xE = RV + gA
	if uint32(xE) < 8 {
		gA = xE
		goto rq
	}
	goto rE
rJ:
	m.StepsLeft = b - 1
	Fn1062(m, gE)
	a = m.M
	b = m.StepsLeft
	dp = 0
	goto aw
rK:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
rL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
rr:
	dn = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if dn == 0 {
		goto rL
	}
	xz = l0 + 8
	gC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gC == 0 {
		goto cn
	}
	RM = *(*int32)(unsafe.Add(a, uint32(xz)))
	lZ = RM + gC*12
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ-4)))
	xA = lZ - 8
	do = *(*int32)(unsafe.Add(a, uint32(xA)))
	if uint32(l2) < uint32(do) {
		goto rK
	}
	if do == l2 {
		goto cn
	}
	xB = l2 - do
	if uint32(xB) < uint32(gB) {
		goto rM
	}
	gD = gB
rN:
	*(*int32)(unsafe.Add(a, uint32(xA))) = gD + do
	RN = *(*int32)(unsafe.Add(a, uint32(lZ-12)))
	RO = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = RO + gD
	*(*int32)(unsafe.Add(a, uint32(xy))) = gD
	dp = RN + do
	goto aw
cn:
	m.StepsLeft = b - 1
	gE = Fn1061(m, dn)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		goto rO
	}
	RP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if RP == gC {
		goto rP
	}
	xC = gC
rQ:
	RS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l3 = RS + xC*12
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dn
	if uint32(dn) < uint32(gB) {
		goto rR
	}
	gF = gB
rS:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gF
	*(*int32)(unsafe.Add(a, uint32(l3))) = gE
	RT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = RT + 1
	RU = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = RU + gF
	*(*int32)(unsafe.Add(a, uint32(xy))) = gF
	dp = gE
	goto aw
rM:
	gD = xB
	goto rN
rO:
	dp = 0
	goto aw
rP:
	m.StepsLeft = b - 1
	RQ = Fn2399(m, xz)
	a = m.M
	b = m.StepsLeft
	if RQ == 0 {
		goto rJ
	}
	RR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	xC = RR
	goto rQ
rR:
	gF = dn
	goto rS
rH:
	base.MemoryCopy(m, dp, gA+o, xD)
	goto rI
rF:
	RZ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	Xp = int64(*(*uint32)(unsafe.Add(a, uint32(RZ+32))))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = Xp
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R0 == 0 {
		goto b
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if R1 == 0 {
		goto aZ
	}
	gG = xF
rT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = 8 - gG
	xG = o + 44
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R2 != 0 {
		goto rU
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
co:
	xN = base.B2i32(cc != 0)
	goto rG
rV:
	Sd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Sd)
	a = m.M
	b = m.StepsLeft
	goto co
ax:
	if cc != 0 {
		goto rW
	}
	goto rV
rX:
	m.StepsLeft = b - 1
	Fn1062(m, gK)
	a = m.M
	b = m.StepsLeft
	cc = 0
	goto ax
rY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
rZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
rU:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if dq == 0 {
		goto rZ
	}
	xH = l0 + 8
	gI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gI == 0 {
		goto cp
	}
	R3 = *(*int32)(unsafe.Add(a, uint32(xH)))
	l5 = R3 + gI*12
	l6 = *(*int32)(unsafe.Add(a, uint32(l5-4)))
	xI = l5 - 8
	dr = *(*int32)(unsafe.Add(a, uint32(xI)))
	if uint32(l6) < uint32(dr) {
		goto rY
	}
	if dr == l6 {
		goto cp
	}
	xJ = l6 - dr
	if uint32(xJ) < uint32(gH) {
		goto r0
	}
	gJ = gH
r1:
	*(*int32)(unsafe.Add(a, uint32(xI))) = gJ + dr
	R4 = *(*int32)(unsafe.Add(a, uint32(l5-12)))
	R5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = R5 + gJ
	*(*int32)(unsafe.Add(a, uint32(xG))) = gJ
	cc = R4 + dr
	goto ax
cp:
	m.StepsLeft = b - 1
	gK = Fn1061(m, dq)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		goto r2
	}
	R6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if R6 == gI {
		goto r3
	}
	xK = gI
r4:
	R9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l7 = R9 + xK*12
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = dq
	if uint32(dq) < uint32(gH) {
		goto r5
	}
	gL = gH
r6:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = gL
	*(*int32)(unsafe.Add(a, uint32(l7))) = gK
	Sa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Sa + 1
	Sb = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Sb + gL
	*(*int32)(unsafe.Add(a, uint32(xG))) = gL
	cc = gK
	goto ax
r0:
	gJ = xJ
	goto r1
r2:
	cc = 0
	goto ax
r3:
	m.StepsLeft = b - 1
	R7 = Fn2399(m, xH)
	a = m.M
	b = m.StepsLeft
	if R7 == 0 {
		goto rX
	}
	R8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	xK = R8
	goto r4
r5:
	gL = dq
	goto r6
rW:
	xL = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if xL != 0 {
		goto r7
	}
r8:
	Sc = *(*int32)(unsafe.Add(a, uint32(o)+44))
	xM = Sc + gG
	if uint32(xM) < 8 {
		gG = xM
		goto rT
	}
	goto co
r7:
	base.MemoryCopy(m, cc, o+32+gG, xL)
	goto r8
q6:
	Sl = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	xO = Sl
	goto q7
q8:
	Sm = *(*int32)(unsafe.Add(a, uint32(l8)+792))
	*(*int32)(unsafe.Add(a, uint32(l8)+792)) = Sm - 1
	goto q9
em:
	xW = l9
	goto eu
eo:
	aA = aU
	goto R
ep:
	aA = aU
	goto R
eq:
	aA = aU
	goto R
er:
	m.StepsLeft = b - 1
	Fn3537(m, Z)
	a = m.M
	b = m.StepsLeft
	aA = Z
	goto R
es:
	if aU != aA {
		aU = aA
		goto en
	}
	goto et
ev:
	SL = m.G0
	s = SL - 32
	m.G0 = s
	SM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+477)))
	if SM == 0 {
		goto r9
	}
	md = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	SR = *(*int32)(unsafe.Add(a, uint32(ds)))
	SS = *(*int32)(unsafe.Add(a, uint32(SR)))
	ST = *(*int32)(unsafe.Add(a, uint32(SS)))
	if ST != 25520320 {
		goto sa
	}
	mg = ds
sb:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = md + 12
	Tb = *(*int32)(unsafe.Add(a, uint32(md)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = Tb
	*(*int32)(unsafe.Add(a, uint32(md)+12)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = mg
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	mh = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	Tc = *(*int32)(unsafe.Add(a, uint32(mg)))
	Td = *(*int32)(unsafe.Add(a, uint32(Tc)))
	gO = *(*int32)(unsafe.Add(a, uint32(Td)+4))
	Te = *(*int32)(unsafe.Add(a, uint32(gO)+792))
	*(*int32)(unsafe.Add(a, uint32(gO)+792)) = Te + 1
	*(*int32)(unsafe.Add(a, uint32(ce)+88)) = gO
	Tf = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	*(*int32)(unsafe.Add(a, uint32(ce)+84)) = Tf
	*(*int64)(unsafe.Add(a, uint32(s))) = -281354717626368
	Tg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Tg != 0 {
		goto sc
	}
	goto b
cq:
	m.G0 = s + 32
	r = yr
	q = d
	goto a
r9:
	xY = *(*int32)(unsafe.Add(a, uint32(l0)))
	SN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	SO = *(*int32)(unsafe.Add(a, uint32(xY)+88))
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(SO)+44)))
	if SP != 0 {
		goto sd
	}
	xZ = 7
se:
	SQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn11204(m, xY, SN, xZ, SQ, 8396316)
	a = m.M
	b = m.StepsLeft
	yr = 0
	goto cq
sd:
	xZ = 8
	goto se
sa:
	x0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	SU = int32(*(*uint8)(unsafe.Add(a, uint32(x0)+4)))
	if SU&48 != 0 {
		gN = ds
		goto a0
	}
	cd = ds
	x1 = x0
sf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SV = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	SW = *(*int32)(unsafe.Add(a, uint32(SV)+4))
	if SW != 25437567 {
		gN = cd
		goto a0
	}
	SX = *(*int32)(unsafe.Add(a, uint32(cd&-1048576)+4))
	SY = *(*int32)(unsafe.Add(a, uint32(SX)+672))
	SZ = *(*int32)(unsafe.Add(a, uint32(x1)))
	S0 = *(*int32)(unsafe.Add(a, uint32(SZ)))
	if SY == S0 {
		gN = cd
		goto a0
	}
	aw = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	if aw == 0 {
		goto B
	}
	me = aw & -1048576
	S1 = *(*int32)(unsafe.Add(a, uint32(me)))
	if S1 != 0 {
		goto B
	}
	x2 = me - -64
	S2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x2+int32(uint32(aw)>>6)&16380-256)))))
	x3 = int32(uint32(aw) >> 3)
	if int32(uint32(S2)>>(uint(x3)%32))&1 != 0 {
		goto B
	}
	mf = *(*int32)(unsafe.Add(a, uint32(me)+32))
	S3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mf)+8))))
	if S3 != 0 {
		goto sg
	}
	S7 = *(*int32)(unsafe.Add(a, uint32(mf)+12))
	if S7 == 1 {
		goto B
	}
	x7 = 1
	x8 = x3&131071 + x7
	S8 = 0
	S9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x2+int32(uint32(x8)>>3)&32764-256)))))
	if int32(uint32(S9)>>(uint(x8)%32))&x7 == S8 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3593(m, aw)
	a = m.M
	b = m.StepsLeft
B:
	x9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	Ta = int32(*(*uint8)(unsafe.Add(a, uint32(x9)+4)))
	if Ta&48 == 0 {
		cd = aw
		x1 = x9
		goto sf
	}
	gN = aw
a0:
	mg = gN
	goto sb
sg:
	S4 = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	x4 = 7
	x5 = aw & x4
	if x5 == x4 {
		goto sh
	}
	x6 = x5
si:
	m.StepsLeft = b - 1
	Fn3508(m, S4, aw&-8, x6)
	a = m.M
	b = m.StepsLeft
	goto B
sh:
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw&-4096)+4)))
	S6 = *(*int32)(unsafe.Add(a, uint32(S5<<2)+uint32(_consts[3])))
	x6 = S6
	goto si
a1:
	mq = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	*(*int32)(unsafe.Add(a, uint32(ce)+88)) = mh
	if mh != 0 {
		goto sj
	}
	yq = 0
sk:
	*(*int32)(unsafe.Add(a, uint32(ce)+84)) = yq
	if mq != 0 {
		goto sl
	}
sm:
	TT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	TU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(TT))) = TU
	yr = mp
	goto cq
sn:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8621926
	base.Wasm_trap_unreachable()
	for {
	}
so:
	TQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, TQ)
	a = m.M
	b = m.StepsLeft
	mp = 0
	goto a1
sp:
	TP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, TP)
	a = m.M
	b = m.StepsLeft
	mp = 0
	goto a1
sc:
	Th = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Th == 0 {
		goto d
	}
	v = l0 + 4
	gP = 0
sq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = 8 - gP
	ya = s + 28
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Ti != 0 {
		goto sr
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
ss:
	Tt = *(*int32)(unsafe.Add(a, uint32(s)+24))
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt+32)))
	yh = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(base.B2i32(Tu != yh)) | -281466386776064
	Tv = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Tv == yh {
		goto b
	}
	Tw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Tw == 0 {
		goto d
	}
	gV = 0
st:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = 8 - gV
	yi = s + 28
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Tx != 0 {
		goto su
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if dv == 0 {
		goto sp
	}
	yf = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if yf != 0 {
		goto sv
	}
sw:
	Ts = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yg = Ts + gP
	if uint32(yg) < 8 {
		gP = yg
		goto sq
	}
	goto ss
sx:
	m.StepsLeft = b - 1
	Fn1062(m, gT)
	a = m.M
	b = m.StepsLeft
	dv = 0
	goto ay
sy:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
sz:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
sr:
	dt = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if dt == 0 {
		goto sz
	}
	yb = l0 + 8
	gR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gR == 0 {
		goto cr
	}
	Tj = *(*int32)(unsafe.Add(a, uint32(yb)))
	mi = Tj + gR*12
	mj = *(*int32)(unsafe.Add(a, uint32(mi-4)))
	yc = mi - 8
	du = *(*int32)(unsafe.Add(a, uint32(yc)))
	if uint32(mj) < uint32(du) {
		goto sy
	}
	if du == mj {
		goto cr
	}
	yd = mj - du
	if uint32(yd) < uint32(gQ) {
		goto sA
	}
	gS = gQ
sB:
	*(*int32)(unsafe.Add(a, uint32(yc))) = gS + du
	Tk = *(*int32)(unsafe.Add(a, uint32(mi-12)))
	Tl = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = Tl + gS
	*(*int32)(unsafe.Add(a, uint32(ya))) = gS
	dv = Tk + du
	goto ay
cr:
	m.StepsLeft = b - 1
	gT = Fn1061(m, dt)
	a = m.M
	b = m.StepsLeft
	if gT == 0 {
		goto sC
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Tm == gR {
		goto sD
	}
	ye = gR
sE:
	Tp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mk = Tp + ye*12
	*(*int32)(unsafe.Add(a, uint32(mk)+8)) = dt
	if uint32(dt) < uint32(gQ) {
		goto sF
	}
	gU = gQ
sG:
	*(*int32)(unsafe.Add(a, uint32(mk)+4)) = gU
	*(*int32)(unsafe.Add(a, uint32(mk))) = gT
	Tq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Tq + 1
	Tr = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = Tr + gU
	*(*int32)(unsafe.Add(a, uint32(ya))) = gU
	dv = gT
	goto ay
sA:
	gS = yd
	goto sB
sC:
	dv = 0
	goto ay
sD:
	m.StepsLeft = b - 1
	Tn = Fn2399(m, yb)
	a = m.M
	b = m.StepsLeft
	if Tn == 0 {
		goto sx
	}
	To = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ye = To
	goto sE
sF:
	gU = dt
	goto sG
sv:
	base.MemoryCopy(m, dv, s+gP, yf)
	goto sw
sH:
	TI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	Ah = *(*int64)(unsafe.Add(a, uint32(TI+16)))
	TJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Ah))))
	TK = *(*int32)(unsafe.Add(a, uint32(TJ)))
	yp = *(*int32)(unsafe.Add(a, uint32(TK)))
	if base.B2i32(yp != 25489032)&base.B2i32(yp != 25489056) != 0 {
		goto sn
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = Ah&4294967295 | -498216206336
	mo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s))) = mo + 52
	TL = *(*int32)(unsafe.Add(a, uint32(mo)+52))
	*(*int32)(unsafe.Add(a, uint32(mo)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = TL
	m.StepsLeft = b - 1
	TM = Fn6009(m, l0, s+8)
	a = m.M
	b = m.StepsLeft
	TN = *(*int32)(unsafe.Add(a, uint32(s)))
	TO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(TN))) = TO
	mp = TM
	goto a1
az:
	if dy == 0 {
		goto so
	}
	yn = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if yn != 0 {
		goto sI
	}
sJ:
	TH = *(*int32)(unsafe.Add(a, uint32(s)+28))
	yo = TH + gV
	if uint32(yo) < 8 {
		gV = yo
		goto st
	}
	goto sH
sK:
	m.StepsLeft = b - 1
	Fn1062(m, gZ)
	a = m.M
	b = m.StepsLeft
	dy = 0
	goto az
sL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
sM:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
su:
	dw = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if dw == 0 {
		goto sM
	}
	yj = l0 + 8
	gX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gX == 0 {
		goto cs
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(yj)))
	ml = Ty + gX*12
	mm = *(*int32)(unsafe.Add(a, uint32(ml-4)))
	yk = ml - 8
	dx = *(*int32)(unsafe.Add(a, uint32(yk)))
	if uint32(mm) < uint32(dx) {
		goto sL
	}
	if dx == mm {
		goto cs
	}
	yl = mm - dx
	if uint32(yl) < uint32(gW) {
		goto sN
	}
	gY = gW
sO:
	*(*int32)(unsafe.Add(a, uint32(yk))) = gY + dx
	Tz = *(*int32)(unsafe.Add(a, uint32(ml-12)))
	TA = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = TA + gY
	*(*int32)(unsafe.Add(a, uint32(yi))) = gY
	dy = Tz + dx
	goto az
cs:
	m.StepsLeft = b - 1
	gZ = Fn1061(m, dw)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		goto sP
	}
	TB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if TB == gX {
		goto sQ
	}
	ym = gX
sR:
	TE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mn = TE + ym*12
	*(*int32)(unsafe.Add(a, uint32(mn)+8)) = dw
	if uint32(dw) < uint32(gW) {
		goto sS
	}
	g0 = gW
sT:
	*(*int32)(unsafe.Add(a, uint32(mn)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(mn))) = gZ
	TF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = TF + 1
	TG = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = TG + g0
	*(*int32)(unsafe.Add(a, uint32(yi))) = g0
	dy = gZ
	goto az
sN:
	gY = yl
	goto sO
sP:
	dy = 0
	goto az
sQ:
	m.StepsLeft = b - 1
	TC = Fn2399(m, yj)
	a = m.M
	b = m.StepsLeft
	if TC == 0 {
		goto sK
	}
	TD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ym = TD
	goto sR
sS:
	g0 = dw
	goto sT
sI:
	base.MemoryCopy(m, dy, s+gV, yn)
	goto sJ
sj:
	TR = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	yq = TR
	goto sk
sl:
	TS = *(*int32)(unsafe.Add(a, uint32(mq)+792))
	*(*int32)(unsafe.Add(a, uint32(mq)+792)) = TS - 1
	goto sm
ex:
	aW = aV
	goto S
ey:
	aW = aV
	goto S
ez:
	aW = aV
	goto S
eA:
	m.StepsLeft = b - 1
	Fn3537(m, aa)
	a = m.M
	b = m.StepsLeft
	aW = aa
	goto S
eB:
	if aW != aV {
		aV = aW
		goto ew
	}
	goto eC
sU:
	r = aB
	q = d
	goto a
eD:
	mw = mu
	goto eL
eF:
	aY = aX
	goto T
eG:
	aY = aX
	goto T
eH:
	aY = aX
	goto T
eI:
	m.StepsLeft = b - 1
	Fn3537(m, ab)
	a = m.M
	b = m.StepsLeft
	aY = ab
	goto T
eJ:
	if aY != aX {
		aX = aY
		goto eE
	}
	goto eK
eM:
	yJ = base.I32_wrap_i64(Ai)
	goto eN
U:
	goto d
e:
	Wm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Wn = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(Wm))) = Wn
	Wo = *(*int32)(unsafe.Add(a, uint32(h)+32))
	Wp = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(Wo))) = Wp
	m.G0 = h + 48
	goto sU
eO:
	J = l0 + 120
	yM = l0 + 144
	UF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if UF == yM {
		mB = 16
		goto sV
	}
	my = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if my == 0 {
		goto sW
	}
	if 134217727 < uint32(my) {
		cf = 0
		goto ct
	}
	mz = 1
	yN = my << (uint(mz) % 32)
	yO = yN << 3
	cf = base.B2i32(7 < uint32(mz<<(uint(0-base.I32_clz(yO-mz))%32)-yO)) | yN
ct:
	if cf == 0 {
		goto sX
	}
	UH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if UH != yM {
		goto sY
	}
	mB = cf
sV:
	m.StepsLeft = b - 1
	g1 = Fn163(m, J, mB)
	a = m.M
	b = m.StepsLeft
	if g1 != 0 {
		goto sZ
	}
s0:
	mD = base.B2i32(g1 != 0)
cu:
	if mD == 0 {
		aB = dz
		goto e
	}
	UL = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	yT = UL
	goto eP
sY:
	m.StepsLeft = b - 1
	g3 = Fn163(m, J, cf)
	a = m.M
	b = m.StepsLeft
	if g3 != 0 {
		goto s1
	}
s2:
	mD = base.B2i32(g3 != 0)
	goto cu
sW:
	cf = 1
	goto ct
sX:
	mA = *(*int32)(unsafe.Add(a, uint32(J)))
	if mA&1 != 0 {
		goto s3
	}
	UG = 1
	*(*uint8)(unsafe.Add(a, uint32(mA)+74)) = uint8(UG)
s4:
	mD = 0
	goto cu
s3:
	m.StepsLeft = b - 1
	Fn6732(m, mA&-2)
	a = m.M
	b = m.StepsLeft
	goto s4
sZ:
	yP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	UI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	g2 = 0
s5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yQ = g2 + yP
	if !(uint32(yQ) < uint32(yP+UI<<3)) {
		*(*int32)(unsafe.Add(a, uint32(J)+16)) = mB
		*(*int32)(unsafe.Add(a, uint32(J)+4)) = g1
		goto s0
	}
	Xr = *(*int64)(unsafe.Add(a, uint32(yQ)))
	*(*int64)(unsafe.Add(a, uint32(g2+g1))) = Xr
	g2 = g2 + 8
	goto s5
s1:
	yR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g4 = 0
	mC = yR
s6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yS = g4 + yR
	UJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if !(uint32(yS) < uint32(mC+UJ<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, mC)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(J)+16)) = cf
		*(*int32)(unsafe.Add(a, uint32(J)+4)) = g3
		goto s2
	}
	Xs = *(*int64)(unsafe.Add(a, uint32(yS)))
	*(*int64)(unsafe.Add(a, uint32(g4+g3))) = Xs
	UK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g4 = g4 + 8
	mC = UK
	goto s6
eQ:
	K = l0 + 304
	yV = l0 + 328
	UP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if UP == yV {
		mH = 16
		goto s7
	}
	mE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if mE == 0 {
		goto s8
	}
	if 134217727 < uint32(mE) {
		cg = 0
		goto cv
	}
	mF = 1
	yW = mE << (uint(mF) % 32)
	yX = yW << 3
	cg = base.B2i32(7 < uint32(mF<<(uint(0-base.I32_clz(yX-mF))%32)-yX)) | yW
cv:
	if cg == 0 {
		goto s9
	}
	UR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if UR != yV {
		goto ta
	}
	mH = cg
s7:
	m.StepsLeft = b - 1
	g5 = Fn163(m, K, mH)
	a = m.M
	b = m.StepsLeft
	if g5 != 0 {
		goto tb
	}
tc:
	mJ = base.B2i32(g5 != 0)
cw:
	if mJ == 0 {
		aB = dz
		goto e
	}
	UV = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	y2 = UV
	goto eR
ta:
	m.StepsLeft = b - 1
	g7 = Fn163(m, K, cg)
	a = m.M
	b = m.StepsLeft
	if g7 != 0 {
		goto td
	}
te:
	mJ = base.B2i32(g7 != 0)
	goto cw
s8:
	cg = 1
	goto cv
s9:
	mG = *(*int32)(unsafe.Add(a, uint32(K)))
	if mG&1 != 0 {
		goto tf
	}
	UQ = 1
	*(*uint8)(unsafe.Add(a, uint32(mG)+74)) = uint8(UQ)
tg:
	mJ = 0
	goto cw
tf:
	m.StepsLeft = b - 1
	Fn6732(m, mG&-2)
	a = m.M
	b = m.StepsLeft
	goto tg
tb:
	yY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	US = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g6 = 0
th:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yZ = g6 + yY
	if !(uint32(yZ) < uint32(yY+US<<3)) {
		*(*int32)(unsafe.Add(a, uint32(K)+16)) = mH
		*(*int32)(unsafe.Add(a, uint32(K)+4)) = g5
		goto tc
	}
	Xt = *(*int64)(unsafe.Add(a, uint32(yZ)))
	*(*int64)(unsafe.Add(a, uint32(g6+g5))) = Xt
	g6 = g6 + 8
	goto th
td:
	y0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g8 = 0
	mI = y0
ti:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y1 = g8 + y0
	UT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if !(uint32(y1) < uint32(mI+UT<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, mI)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(K)+16)) = cg
		*(*int32)(unsafe.Add(a, uint32(K)+4)) = g7
		goto te
	}
	Xu = *(*int64)(unsafe.Add(a, uint32(y1)))
	*(*int64)(unsafe.Add(a, uint32(g8+g7))) = Xu
	UU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g8 = g8 + 8
	mI = UU
	goto ti
eS:
	Ak = -532575944704
	goto eT
eU:
	y4 = 1
	y5 = 3
	m.StepsLeft = b - 1
	UZ = Fn11042(m, l0+208, y4, 2, y5, y5, 268435455, 4, y4)
	a = m.M
	b = m.StepsLeft
	if UZ == 0 {
		aB = dz
		goto e
	}
	U0 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	y6 = U0
	goto eV
tj:
	Wl = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Wl)
	a = m.M
	b = m.StepsLeft
	aB = 0
	goto e
tk:
	Wk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Wk)
	a = m.M
	b = m.StepsLeft
	aB = 0
	goto e
aA:
	mX = *(*int32)(unsafe.Add(a, uint32(l0)))
	V0 = *(*int32)(unsafe.Add(a, uint32(mX)+52))
	*(*int32)(unsafe.Add(a, uint32(mX)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h))) = mX + 52
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = V0
	V1 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	Am = *(*int64)(unsafe.Add(a, uint32(V1+72)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(base.B2i32(Am&-4294967296 == -523986010112)|base.I32_wrap_i64(Am))&1 | -515396075520
	ch = 0
	ci = h + 8
	m.StepsLeft = b - 1
	V2 = Fn6011(m, l0, ci)
	a = m.M
	b = m.StepsLeft
	if V2 == ch {
		cj = ch
		goto M
	}
	V3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	V4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	zA = 16
	V5 = *(*int32)(unsafe.Add(a, uint32(V4+zA)))
	m.StepsLeft = b - 1
	Fn3402(m, V3, V5)
	a = m.M
	b = m.StepsLeft
	V6 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	Xv = int64(*(*uint32)(unsafe.Add(a, uint32(V6+zA))))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Xv | -489626271744
	m.StepsLeft = b - 1
	V7 = Fn6011(m, l0, ci)
	a = m.M
	b = m.StepsLeft
	if V7 == 0 {
		cj = ch
		goto M
	}
	V8 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	Xw = int64(*(*uint32)(unsafe.Add(a, uint32(V8+32))))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Xw | -541165879296
	m.StepsLeft = b - 1
	V9 = Fn6011(m, l0, ci)
	a = m.M
	b = m.StepsLeft
	if V9 == 0 {
		cj = ch
		goto M
	}
	Wa = *(*int32)(unsafe.Add(a, uint32(h)+40))
	Xx = int64(*(*uint32)(unsafe.Add(a, uint32(Wa+40))))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Xx | -541165879296
	m.StepsLeft = b - 1
	Wb = Fn6011(m, l0, ci)
	a = m.M
	b = m.StepsLeft
	if Wb == 0 {
		cj = ch
		goto M
	}
	m6 = -532575944704
	Wc = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m7 = *(*int64)(unsafe.Add(a, uint32(Wc+48)))
	if m7&-4294967296 == m6 {
		m8 = m6
		goto cx
	}
	zB = base.I32_wrap_i64(m7)
	if zB == 0 {
		m8 = m6
		goto cx
	}
	Wd = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn3402(m, Wd, zB)
	a = m.M
	b = m.StepsLeft
	m8 = m7&4294967295 | -489626271744
cx:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = m8
	m.StepsLeft = b - 1
	We = Fn6011(m, l0, ci)
	a = m.M
	b = m.StepsLeft
	if We == 0 {
		cj = ch
		goto M
	}
	m9 = -532575944704
	Wf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	na = *(*int64)(unsafe.Add(a, uint32(Wf+56)))
	if na&-4294967296 == m9 {
		nb = m9
		goto cy
	}
	zC = base.I32_wrap_i64(na)
	if zC == 0 {
		nb = m9
		goto cy
	}
	Wg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn3402(m, Wg, zC)
	a = m.M
	b = m.StepsLeft
	nb = na&4294967295 | -489626271744
cy:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = nb
	m.StepsLeft = b - 1
	Wh = Fn6011(m, l0, ci)
	a = m.M
	b = m.StepsLeft
	cj = Wh
M:
	Wi = *(*int32)(unsafe.Add(a, uint32(h)))
	Wj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(Wi))) = Wj
	aB = cj
	goto e
eW:
	g9 = mK
	goto eX
eY:
	*(*int64)(unsafe.Add(a, uint32(h))) = -281376192528359
	U4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U4 == 0 {
		goto b
	}
	U5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U5 == 0 {
		goto U
	}
	ap = l0 + 4
	ha = 0
tl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = 8 - ha
	y8 = h + 44
	U6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if U6 != 0 {
		goto tm
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
tn:
	Vh = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Vh)
	a = m.M
	b = m.StepsLeft
	aB = 0
	goto e
aB:
	if dC != 0 {
		goto to
	}
	goto tn
tp:
	m.StepsLeft = b - 1
	Fn1062(m, he)
	a = m.M
	b = m.StepsLeft
	dC = 0
	goto aB
tq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
tr:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
tm:
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if dA == 0 {
		goto tr
	}
	y9 = l0 + 8
	hc = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if hc == 0 {
		goto cz
	}
	U7 = *(*int32)(unsafe.Add(a, uint32(y9)))
	mL = U7 + hc*12
	mM = *(*int32)(unsafe.Add(a, uint32(mL-4)))
	za = mL - 8
	dB = *(*int32)(unsafe.Add(a, uint32(za)))
	if uint32(mM) < uint32(dB) {
		goto tq
	}
	if dB == mM {
		goto cz
	}
	zb = mM - dB
	if uint32(zb) < uint32(hb) {
		goto ts
	}
	hd = hb
tt:
	*(*int32)(unsafe.Add(a, uint32(za))) = hd + dB
	U8 = *(*int32)(unsafe.Add(a, uint32(mL-12)))
	U9 = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = U9 + hd
	*(*int32)(unsafe.Add(a, uint32(y8))) = hd
	dC = U8 + dB
	goto aB
cz:
	m.StepsLeft = b - 1
	he = Fn1061(m, dA)
	a = m.M
	b = m.StepsLeft
	if he == 0 {
		goto tu
	}
	Va = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if Va == hc {
		goto tv
	}
	zc = hc
tw:
	Vd = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mN = Vd + zc*12
	*(*int32)(unsafe.Add(a, uint32(mN)+8)) = dA
	if uint32(dA) < uint32(hb) {
		goto tx
	}
	hf = hb
ty:
	*(*int32)(unsafe.Add(a, uint32(mN)+4)) = hf
	*(*int32)(unsafe.Add(a, uint32(mN))) = he
	Ve = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = Ve + 1
	Vf = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = Vf + hf
	*(*int32)(unsafe.Add(a, uint32(y8))) = hf
	dC = he
	goto aB
ts:
	hd = zb
	goto tt
tu:
	dC = 0
	goto aB
tv:
	m.StepsLeft = b - 1
	Vb = Fn2399(m, y9)
	a = m.M
	b = m.StepsLeft
	if Vb == 0 {
		goto tp
	}
	Vc = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	zc = Vc
	goto tw
tx:
	hf = dA
	goto ty
to:
	zd = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if zd != 0 {
		goto tz
	}
tA:
	Vg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ze = Vg + ha
	if uint32(ze) < 8 {
		ha = ze
		goto tl
	}
	goto aA
tz:
	base.MemoryCopy(m, dC, ha+h, zd)
	goto tA
eZ:
	*(*int64)(unsafe.Add(a, uint32(h))) = -281376192528358
	Vi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Vi == 0 {
		goto b
	}
	Vj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Vj == 0 {
		goto U
	}
	aq = l0 + 4
	hg = 0
tB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = 8 - hg
	zf = h + 44
	Vk = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if Vk != 0 {
		goto tC
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
tD:
	Vv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, Vv)
	a = m.M
	b = m.StepsLeft
	aB = 0
	goto e
aC:
	if dF != 0 {
		goto tE
	}
	goto tD
tF:
	m.StepsLeft = b - 1
	Fn1062(m, hk)
	a = m.M
	b = m.StepsLeft
	dF = 0
	goto aC
tG:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
tH:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
tC:
	dD = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if dD == 0 {
		goto tH
	}
	zg = l0 + 8
	hi = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if hi == 0 {
		goto cA
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(zg)))
	mO = Vl + hi*12
	mP = *(*int32)(unsafe.Add(a, uint32(mO-4)))
	zh = mO - 8
	dE = *(*int32)(unsafe.Add(a, uint32(zh)))
	if uint32(mP) < uint32(dE) {
		goto tG
	}
	if dE == mP {
		goto cA
	}
	zi = mP - dE
	if uint32(zi) < uint32(hh) {
		goto tI
	}
	hj = hh
tJ:
	*(*int32)(unsafe.Add(a, uint32(zh))) = hj + dE
	Vm = *(*int32)(unsafe.Add(a, uint32(mO-12)))
	Vn = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = Vn + hj
	*(*int32)(unsafe.Add(a, uint32(zf))) = hj
	dF = Vm + dE
	goto aC
cA:
	m.StepsLeft = b - 1
	hk = Fn1061(m, dD)
	a = m.M
	b = m.StepsLeft
	if hk == 0 {
		goto tK
	}
	Vo = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if Vo == hi {
		goto tL
	}
	zj = hi
tM:
	Vr = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mQ = Vr + zj*12
	*(*int32)(unsafe.Add(a, uint32(mQ)+8)) = dD
	if uint32(dD) < uint32(hh) {
		goto tN
	}
	hl = hh
tO:
	*(*int32)(unsafe.Add(a, uint32(mQ)+4)) = hl
	*(*int32)(unsafe.Add(a, uint32(mQ))) = hk
	Vs = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = Vs + 1
	Vt = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = Vt + hl
	*(*int32)(unsafe.Add(a, uint32(zf))) = hl
	dF = hk
	goto aC
tI:
	hj = zi
	goto tJ
tK:
	dF = 0
	goto aC
tL:
	m.StepsLeft = b - 1
	Vp = Fn2399(m, zg)
	a = m.M
	b = m.StepsLeft
	if Vp == 0 {
		goto tF
	}
	Vq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	zj = Vq
	goto tM
tN:
	hl = dD
	goto tO
tE:
	zk = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if zk != 0 {
		goto tP
	}
tQ:
	Vu = *(*int32)(unsafe.Add(a, uint32(h)+44))
	zl = Vu + hg
	if uint32(zl) < 8 {
		hg = zl
		goto tB
	}
	goto aA
tP:
	base.MemoryCopy(m, dF, hg+h, zk)
	goto tQ
e0:
	*(*int64)(unsafe.Add(a, uint32(h))) = -281376192528361
	Vw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Vw == 0 {
		goto b
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Vx == 0 {
		goto U
	}
	hm = 0
tR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = 8 - hm
	zm = h + 44
	Vy = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Vy != 0 {
		goto tS
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
tT:
	VJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	VK = *(*int32)(unsafe.Add(a, uint32(mK)))
	VL = *(*int32)(unsafe.Add(a, uint32(VK)))
	m.StepsLeft = b - 1
	VM = m.T0[VL].(func(*base.Module, int32, int32, int32) int32)(m, mK, VJ, l0)
	a = m.M
	b = m.StepsLeft
	if VM != 0 {
		goto aA
	}
	aB = 0
	goto e
aD:
	if dI == 0 {
		goto tk
	}
	zr = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if zr != 0 {
		goto tU
	}
tV:
	VI = *(*int32)(unsafe.Add(a, uint32(h)+44))
	zs = VI + hm
	if uint32(zs) < 8 {
		hm = zs
		goto tR
	}
	goto tT
tW:
	m.StepsLeft = b - 1
	Fn1062(m, hq)
	a = m.M
	b = m.StepsLeft
	dI = 0
	goto aD
tX:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
tY:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
tS:
	dG = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if dG == 0 {
		goto tY
	}
	zn = l0 + 8
	ho = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ho == 0 {
		goto cB
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(zn)))
	mR = Vz + ho*12
	mS = *(*int32)(unsafe.Add(a, uint32(mR-4)))
	zo = mR - 8
	dH = *(*int32)(unsafe.Add(a, uint32(zo)))
	if uint32(mS) < uint32(dH) {
		goto tX
	}
	if dH == mS {
		goto cB
	}
	zp = mS - dH
	if uint32(zp) < uint32(hn) {
		goto tZ
	}
	hp = hn
t0:
	*(*int32)(unsafe.Add(a, uint32(zo))) = hp + dH
	VA = *(*int32)(unsafe.Add(a, uint32(mR-12)))
	VB = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = VB + hp
	*(*int32)(unsafe.Add(a, uint32(zm))) = hp
	dI = VA + dH
	goto aD
cB:
	m.StepsLeft = b - 1
	hq = Fn1061(m, dG)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto t1
	}
	VC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if VC == ho {
		goto t2
	}
	zq = ho
t3:
	VF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mT = VF + zq*12
	*(*int32)(unsafe.Add(a, uint32(mT)+8)) = dG
	if uint32(dG) < uint32(hn) {
		goto t4
	}
	hr = hn
t5:
	*(*int32)(unsafe.Add(a, uint32(mT)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(mT))) = hq
	VG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = VG + 1
	VH = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = VH + hr
	*(*int32)(unsafe.Add(a, uint32(zm))) = hr
	dI = hq
	goto aD
tZ:
	hp = zp
	goto t0
t1:
	dI = 0
	goto aD
t2:
	m.StepsLeft = b - 1
	VD = Fn2399(m, zn)
	a = m.M
	b = m.StepsLeft
	if VD == 0 {
		goto tW
	}
	VE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	zq = VE
	goto t3
t4:
	hr = dG
	goto t5
tU:
	base.MemoryCopy(m, dI, hm+h, zr)
	goto tV
aE:
	if dL == 0 {
		goto tj
	}
	zy = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if zy != 0 {
		goto t6
	}
t7:
	VZ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	zz = VZ + hs
	if uint32(zz) < 8 {
		hs = zz
		goto e1
	}
	goto aA
t8:
	m.StepsLeft = b - 1
	Fn1062(m, hw)
	a = m.M
	b = m.StepsLeft
	dL = 0
	goto aE
t9:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
ua:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if dJ == 0 {
		goto ua
	}
	zu = l0 + 8
	hu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hu == 0 {
		goto cC
	}
	VQ = *(*int32)(unsafe.Add(a, uint32(zu)))
	mU = VQ + hu*12
	mV = *(*int32)(unsafe.Add(a, uint32(mU-4)))
	zv = mU - 8
	dK = *(*int32)(unsafe.Add(a, uint32(zv)))
	if uint32(mV) < uint32(dK) {
		goto t9
	}
	if dK == mV {
		goto cC
	}
	zw = mV - dK
	if uint32(zw) < uint32(ht) {
		goto ub
	}
	hv = ht
uc:
	*(*int32)(unsafe.Add(a, uint32(zv))) = hv + dK
	VR = *(*int32)(unsafe.Add(a, uint32(mU-12)))
	VS = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = VS + hv
	*(*int32)(unsafe.Add(a, uint32(zt))) = hv
	dL = VR + dK
	goto aE
cC:
	m.StepsLeft = b - 1
	hw = Fn1061(m, dJ)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		goto ud
	}
	VT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if VT == hu {
		goto ue
	}
	zx = hu
uf:
	VW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mW = VW + zx*12
	*(*int32)(unsafe.Add(a, uint32(mW)+8)) = dJ
	if uint32(dJ) < uint32(ht) {
		goto ug
	}
	hx = ht
uh:
	*(*int32)(unsafe.Add(a, uint32(mW)+4)) = hx
	*(*int32)(unsafe.Add(a, uint32(mW))) = hw
	VX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = VX + 1
	VY = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = VY + hx
	*(*int32)(unsafe.Add(a, uint32(zt))) = hx
	dL = hw
	goto aE
ub:
	hv = zw
	goto uc
ud:
	dL = 0
	goto aE
ue:
	m.StepsLeft = b - 1
	VU = Fn2399(m, zu)
	a = m.M
	b = m.StepsLeft
	if VU == 0 {
		goto t8
	}
	VV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	zx = VV
	goto uf
ug:
	hx = dJ
	goto uh
t6:
	base.MemoryCopy(m, dL, hs+h, zy)
	goto t7
a8:
	Wu = *(*int32)(unsafe.Add(a, uint32(l0)))
	Wv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn6010(m, Wu, mY, 3, Wv)
	a = m.M
	b = m.StepsLeft
	r = cu
	q = d
	goto a
}
func Fn9852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, u7, h, kB, u8, u9, kC, kD, bu, kE, va, vb, kF, kG, kH, vc int32
	var dJ, kI, vd, fY, fZ, ve, cL, f0, kJ, f1, kK, vf, f2, ab, cM, kL int32
	var vg, vh, kM, kN, vi, f3, vj, dK, kO, vk, f4, f5, vl, cN, f6, kP int32
	var f7, kQ, vm, f8, vn, f9, ga, gb, kR, kS, kT, kU, bv, bw, bx, i int32
	var c, j, cO, f, S, e, r, aM, Q, by, s, t, aI, k, aN, u int32
	var aX, l, n, aY, ac, bz, bA, v, w, x, bL, o, p, q, gc, cP int32
	var y, vo, gd, ge, vp, gf, kV, al, kW, kX, kY, vq, aO, am, cQ, vr int32
	var kZ, gg, aP, k0, aQ, cR, bM, bN, ad, gh, gi, k1, vs, b8, vt, k2 int32
	var vu, b9, ca, vv, k3, k4, k5, k6, cS, k7, cb, cc, bO, bP, ae, gj int32
	var vw, vx, cd, vy, k8, vz, ce, cf, vA, k9, vB, vC, gk, af, vD, aJ int32
	var la, lb, vE, gl, dL, lc, aK, gm, ld, bB, le, cg, cT, lf, dM, lg int32
	var cU, gn, vF, lh, ch, bQ, cV, li, lj, lk, ll, vG, lm, ln, lo, lp int32
	var dN, gp, cW, vH, lq, ag, gq, vI, cX, gr, vJ, lr, vK, vL, ls, lt int32
	var gs, lu, vM, lv, bR, lw, vN, lx, ly, lz, lA, cY, lB, lC, gt, gu int32
	var gv, lD, vO, lE, lF, gw, lG, lH, dO, gx, vP, lI, lJ, bC, vQ, bS int32
	var dP, vR, vS, vT, vU, vV, vW, U, lK, vX, gy, lL, vY, bD, aZ, gz int32
	var lM, lN, gA, lO, lP, vZ, gB, lQ, v0, gC, lR, v1, lS, v2, v3, v4 int32
	var a0, gD, lT, lU, gE, lV, lW, v5, gF, lX, v6, gG, lY, v7, lZ, gH int32
	var ah, v8, cZ, v9, l4, wa, wb, c0, wc, l5, wd, we, l6, a1, gI, l7 int32
	var l8, gJ, l9, ma, wf, gK, mb, wg, gL, mc, wh, md, wi, wj, wk, a2 int32
	var gM, me, mf, gN, mg, mh, wl, gO, mi, wm, gP, mj, wn, mk, X, wo int32
	var ml, wp, dQ, mm, mn, mo, wq, mp, wr, ws, gQ, wt, wu, mq, mr, ms int32
	var mt, mu, gR, wv, mv, mw, mx, my, mz, mA, ww, mB, dR, wx, wy, wz int32
	var a3, gS, mC, mD, gT, mE, mF, wA, gU, mG, wB, gV, mH, wC, mI, gW int32
	var mJ, wD, mK, mL, wE, gX, mM, wF, mN, mO, wG, mP, mQ, gY, bT, wH int32
	var mR, dS, wI, mS, wJ, a4, mT, dT, dU, c1, gZ, mU, wK, mV, wL, mW int32
	var mX, mY, dV, bU, dW, mZ, m0, ci, g0, g1, wM, m1, wN, m2, m3, bV int32
	var dX, m4, g2, m5, g3, dY, c2, g4, g5, m6, c3, m7, wO, m8, g6, m9 int32
	var wP, na, nb, wQ, g7, nc, wR, nd, ne, wS, wT, g8, g9, wU, ha, nf int32
	var wV, ng, hb, hc, wW, nh, hd, ni, wX, he, hf, hg, wY, wZ, nj, hh int32
	var nk, nl, w0, cj, c4, w1, nm, w2, hi, a5, w3, bE, nn, w4, no, np int32
	var nq, dZ, hj, ck, w5, nr, an, hk, w6, c5, hl, w7, ns, w8, w9, xa int32
	var xb, xc, xd, xe, xf, xg, xh, xi, xj, nt, xk, nu, nv, nw, nx, ny int32
	var nz, nA, nB, nC, nD, nE, nF, nG, hm, nH, xl, xm, nI, xn, xo, c6 int32
	var nJ, xp, xq, Z, hn, ho, nK, xr, d0, nL, cl, nM, xs, cm, nN, cn int32
	var nO, nP, xt, nQ, nR, c7, c8, hp, nS, nT, xu, hq, nU, nV, xv, nW int32
	var nX, hr, hs, ht, nY, nZ, n0, hu, n1, hv, d1, d2, d3, hw, xw, n2 int32
	var xx, xy, n3, xz, n4, xA, n5, xB, aL, bF, n6, xC, d4, d5, xD, xE int32
	var xF, xG, xH, xI, xJ, xK, xL, xM, hx, xN, xO, xP, xQ, xR, xS, xT int32
	var xU, xV, xW, hy, xX, xY, xZ, x0, x1, hz, x2, n7, n8, n9, oa, ob int32
	var oc, od, oe, of, og, oh, hA, oi, x3, x4, hB, hC, hD, hE, hF, hG int32
	var hH, d6, x5, x6, oj, ok, x7, hI, hJ, ol, om, on, aa, oo, x8, x9 int32
	var hK, ya, op, oq, or, yb, os, ot, ou, yc, co, aR, d7, bW, ov, ow int32
	var d8, hL, d9, hM, ox, yd, oy, hN, oz, hO, hP, oA, oB, oC, oD, oE int32
	var ea, hQ, eb, hR, ye, oF, oG, oH, oI, hS, hT, oJ, oK, oL, oM, oN int32
	var oO, oP, hU, c9, cp, da, oQ, oR, aS, bG, yf, hV, hW, oS, hX, ai int32
	var oT, yg, ec, yh, yi, yj, hY, hZ, h0, oU, cq, db, oV, oW, oX, aj int32
	var yk, oY, ed, oZ, yl, ym, yn, h1, h2, o0, o1, o2, o3, yo, o4, cr int32
	var o5, yp, o6, o7, o8, bX, o9, yq, pa, pb, yr, ys, pc, pd, a6, h3 int32
	var dc, yt, yu, yv, pe, yw, pf, yx, pg, ph, bY, ee, h4, ef, yy, yz int32
	var yA, yB, yC, yD, cs, pi, h5, pj, yE, aT, eg, yF, pk, eh, pl, yG int32
	var yH, pm, yI, yJ, ei, ct, yK, pn, yL, h6, a7, h7, h8, po, h9, yM int32
	var cu, yN, yO, a8, ej, dd, pp, yP, ek, pq, yQ, yR, pr, yS, ps, pt int32
	var ia, el, yT, pu, pv, pw, px, py, em, en, pz, eo, yU, pA, ep, yV int32
	var pB, ib, pC, yW, yX, pD, pE, pF, yY, yZ, y0, pG, y1, pH, y2, pI int32
	var y3, y4, pJ, y5, pK, y6, pL, ic, R, y7, eq, y8, y9, za, id, ie int32
	var a9, cv, zb, zc, zd, ze, de, df, zf, zg, pM, zh, ig, ih, pN, pO int32
	var zi, pP, zj, zk, zl, ao, ii, pQ, dg, er, zm, zn, zo, zp, zq, zr int32
	var pR, zs, dh, zt, pS, zu, zv, di, zw, pT, zx, pU, pV, zy, pW, es int32
	var zz, pX, et, pY, zA, zB, pZ, zC, zD, eu, cw, zE, p0, zF, ij, ba int32
	var ik, il, p1, im, zG, cx, zH, zI, bb, ev, dj, p2, zJ, ew, p3, zK int32
	var zL, p4, zM, p5, p6, in, ex, zN, p7, p8, p9, qa, qb, ey, ez, qc int32
	var eA, zO, qd, eB, zP, qe, io, qf, zQ, zR, qg, qh, qi, zS, zT, zU int32
	var qj, zV, qk, zW, ql, zX, zY, qm, zZ, qn, z0, qo, ip, z1, qp, z2 int32
	var z3, iq, z4, z5, qq, z6, qr, eC, z7, qs, eD, qt, z8, z9, qu, Aa int32
	var Ab, eE, cy, Ac, qv, Ad, ir, bc, is, it, qw, iu, Ae, cz, Af, Ag int32
	var bd, eF, dk, qx, Ah, eG, qy, Ai, Aj, qz, Ak, qA, qB, iv, eH, Al int32
	var qC, qD, qE, qF, qG, eI, eJ, qH, eK, Am, qI, eL, An, qJ, iw, qK int32
	var Ao, Ap, qL, qM, qN, Aq, Ar, As, qO, At, qP, Au, qQ, Av, Aw, qR int32
	var Ax, qS, Ay, qT, ix, aU, iy, iz, qU, iA, qV, qW, iB, Az, qX, ap int32
	var aV, qY, qZ, q0, iC, iD, eM, eN, iE, q1, iF, iG, eO, eP, iH, q2 int32
	var eQ, iI, eR, eS, iJ, q3, iK, q4, be, bH, bf, cA, AA, iL, eT, eU int32
	var iM, q5, iN, q6, q7, iO, eV, iP, eW, q8, q9, ra, iQ, iR, eX, rb int32
	var iS, rc, rd, iT, bI, bZ, AB, AC, re, eY, AD, rf, eZ, rg, AE, AF int32
	var rh, AG, AH, e0, cB, AI, ri, AJ, iU, bg, iV, iW, rj, iX, AK, cC int32
	var AL, AM, bh, e1, dl, rk, AN, e2, rl, AO, AP, rm, AQ, rn, ro, iY int32
	var e3, AR, rp, rq, rr, rs, rt, e4, e5, ru, e6, AS, rv, e7, AT, rw int32
	var iZ, rx, AU, AV, ry, rz, rA, AW, AX, AY, rB, AZ, rC, A0, rD, A1 int32
	var A2, rE, A3, rF, A4, rG, i0, rH, A5, A6, bi, bj, i1, rI, rJ, i2 int32
	var rK, rL, A7, i3, rM, A8, i4, rN, A9, rO, Ba, Bb, Bc, bk, i5, rP int32
	var rQ, i6, rR, rS, Bd, i7, rT, Be, i8, rU, Bf, rV, Bg, rW, Bh, rX int32
	var i9, Bi, e8, ja, rY, jb, rZ, Bj, r0, Bk, r1, r2, b0, Bl, bl, jc int32
	var r3, r4, jd, r5, r6, Bm, je, r7, Bn, jf, r8, Bo, r9, Bp, bm, jg int32
	var sa, sb, jh, sc, sd, Bq, ji, se, Br, jj, sf, Bs, sg, T, sh, si int32
	var jk, e9, sj, Bt, sk, dm, fa, dn, do, sl, sm, jl, jm, bn, bo, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Bu, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, sn, Bv int32
	var so, sp, sq, Bw, sr, fb, fc, fd, fe, dp, dq, ff, ss, st, su, sv int32
	var fg, fh, sw, sx, sy, sz, sA, sB, sC, sD, sE, fi, sF, sG, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, dr, ds, dt, du, b1, fj, dv int32
	var fk, fl, fm, fn, dw, dx, fo, fp, fq, fr, fs, ft, fu, fv, fw, dy int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, Bx, jn, jo, jp, jq, fH int32
	var jr, js, jt, ju, jv, d, aW, b2, fI, g, aF, cD, cE, cF, sS, By int32
	var Bz, sT, BA, sU, BB, sV, BC, aG, BD, sW, sX, sY, BE, jw, BF, fJ int32
	var sZ, BG, jx, jy, BH, dz, jz, s0, jA, s1, BI, s2, z, BJ, BK, s3 int32
	var BL, BM, BN, BO, BP, s4, s5, s6, BQ, aH, fK, BR, BS, BT, BU, cG int32
	var BV, BW, BX, BY, BZ, B0, fL, fM, V, W, s7, B1, B2, B3, dA, fN int32
	var B4, jB, B5, B6, s8, jC, s9, ta, B7, jD, fO, bJ, B8, tb, B9, cH int32
	var tc, Ca, jE, b3, ak, Cb, fP, Cc, jF, dB, Cd, Ce, fQ, jG, Cf, td int32
	var te, jH, Cg, b4, Ch, tf, jI, Ci, tg, Cj, th, Ck, ti, tj, jJ, tk int32
	var tl, Cl, Cm, b5, Cn, tm, jK, Co, tn, Cp, to, Cq, tp, tq, jL, tr int32
	var ts, Cr, Cs, Ct, Cu, dC, jM, tt, jN, tu, Cv, b6, Cw, tv, jO, Cx int32
	var tw, Cy, tx, Cz, ty, tz, jP, tA, tB, CA, CB, b7, CC, tC, jQ, CD int32
	var tD, CE, tE, CF, tF, tG, jR, tH, tI, CG, CH, CI, CJ, dD, jS, tJ int32
	var jT, tK, jU, jV, dE, CK, tL, jW, jX, CL, jY, CM, CN, bp, jZ, tM int32
	var tN, j0, tO, tP, CO, j1, tQ, CP, j2, tR, CQ, tS, bq, j3, tT, tU int32
	var j4, tV, tW, CR, j5, tX, CS, j6, tY, CT, tZ, bK, t0, CU, CV, t1 int32
	var t2, t3, CW, fR, t4, CX, j7, j8, CY, dF, j9, t5, ka, t6, CZ, t7 int32
	var t8, kb, fS, C0, t9, ua, cI, ub, uc, kc, ud, C1, ue, uf, fT, ug int32
	var uh, ui, kd, uj, C2, fU, C3, uk, ul, C4, um, fV, un, uo, ke, up int32
	var fW, uq, ur, us, kf, ut, br, uu, C5, C6, uv, uw, ux, C7, fX, uy int32
	var C8, kg, kh, C9, dG, ki, uz, kj, uA, Da, Db, dH, kk, uB, kl, uC int32
	var km, kn, dI, Dc, uD, Dd, ko, De, Df, bs, kp, uE, uF, kq, uG, uH int32
	var Dg, kr, uI, Dh, ks, uJ, Di, uK, bt, kt, uL, uM, ku, uN, uO, Dj int32
	var kv, uP, Dk, kw, uQ, Dl, uR, uS int32
	var uT, cJ, uU, Dm, Dn, uV, kx, uW, uX, ky, uY, kz, Do, Dp, uZ, u0 int64
	var u1, Dq, Dr, Ds, u2, Dt, Du, kA, Dv, Dw, u3, Dx, Dy, cK, Dz, DA int64
	var DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, DP, DQ int64
	var u4, DR, DS, DT, DU, DV, DW, u5, u6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vg, vr, vx, vy, vz, vL, wv, wy, wz, xp, zb, Bp, B2, B3, B9, Cm
	_, _, _ = Cs, CB, CH
	Y = 0
	u7 = m.G0
	h = u7 - 768
	m.G0 = h
	if l2 != 0 {
		goto cF
	}
cG:
	u8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u8 {
		goto aH
	}
	u9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if u9 != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	m.StepsLeft = b - 1
	Fn9853(m, l3)
	a = m.M
	b = m.StepsLeft
	kD = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[9])) = kD
	if kD <= 0 {
		goto aI
	}
aH:
	bu = 0
	base.MemoryFill(m, l0, bu, int32(232))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bu
	kE = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = kE
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 9
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 30064771072
	va = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(va)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -2
	vb = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(vb)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bu
	kF = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(kF)
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(bu)
	kG = 25879776
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = kG
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(kF)
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = kG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kE
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(bu)
	uT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = uT
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = uT
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 25543456
	kH = l0 + 184
	vc = m.G0
	dJ = vc - 32
	m.G0 = dJ
	kI = *(*int32)(unsafe.Add(a, _consts[10]))
	if kI == 0 {
		goto cI
	}
	fY = kI
cJ:
	if kH == fY {
		goto cK
	}
	fZ = l0 + 188
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	if ve != 2 {
		goto M
	}
	cL = *(*int32)(unsafe.Add(a, uint32(kH)+28))
	if cL == 0 {
		goto M
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	kJ = 0
	if base.B2i32(f0 == kJ)|base.B2i32(f0 == 25542640) == kJ {
		goto cL
	}
cM:
	f1 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	kK = 0
	if base.B2i32(f1 == kK)|base.B2i32(f1 == 25542640) == kK {
		goto cN
	}
cO:
	if cL == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
M:
	vf = 0
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(vf)
	m.StepsLeft = b - 1
	Fn8478(m, fZ, fY+4)
	a = m.M
	b = m.StepsLeft
cK:
	m.G0 = dJ + 32
	uS = h
cP:
	m.G0 = uS + 768
	m.StepsLeft = b
	return
cF:
	kB = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+40)) = uint16(kB)
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(kB)
	*(*int64)(unsafe.Add(a, uint32(l2))) = -4294967296
	goto cG
aI:
	f2 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+580)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(h)+576)) = 25837860
	ab = 0
	m.StepsLeft = b - 1
	cM = Fn8750(m, h+576, l1, ab)
	a = m.M
	b = m.StepsLeft
	kL = 32
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(kL)
	m.StepsLeft = b - 1
	vg = Fn8749(m, cM, h+88, ab, 1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(h)+428)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(h)+408)) = -2
	vh = 65533
	*(*uint16)(unsafe.Add(a, uint32(h)+396)) = uint16(vh)
	*(*int32)(unsafe.Add(a, uint32(h)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+384)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+360)) = ab
	kM = 17
	*(*uint8)(unsafe.Add(a, uint32(h)+358)) = uint8(kM)
	*(*uint16)(unsafe.Add(a, uint32(h)+356)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(h)+352)) = ab
	kN = 25879776
	*(*int32)(unsafe.Add(a, uint32(h)+348)) = kN
	*(*uint8)(unsafe.Add(a, uint32(h)+346)) = uint8(kM)
	*(*uint16)(unsafe.Add(a, uint32(h)+344)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(h)+340)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+336)) = kN
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(h)+328)) = cJ
	*(*int32)(unsafe.Add(a, uint32(h)+324)) = f2
	*(*int32)(unsafe.Add(a, uint32(h)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+488)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(h)+484)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(h)+476)) = cJ
	*(*int32)(unsafe.Add(a, uint32(h)+452)) = f2
	*(*uint8)(unsafe.Add(a, uint32(h)+448)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(h)+440)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(h)+432)) = cJ
	vi = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+420)) = uint16(vi)
	*(*uint16)(unsafe.Add(a, uint32(h)+472)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(h)+464)) = cJ
	*(*int64)(unsafe.Add(a, uint32(h)+456)) = cJ
	*(*int32)(unsafe.Add(a, uint32(h)+500)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+504)) = 25543456
	*(*uint8)(unsafe.Add(a, uint32(h)+508)) = uint8(ab)
	f3 = h + 504
	vj = m.G0
	dK = vj - kL
	m.G0 = dK
	kO = *(*int32)(unsafe.Add(a, _consts[10]))
	if kO == 0 {
		goto cQ
	}
	f4 = kO
cR:
	if f3 == f4 {
		goto cS
	}
	f5 = h + 508
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if vl != 2 {
		goto N
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f3)+28))
	if cN == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	kP = 0
	if base.B2i32(f6 == kP)|base.B2i32(f6 == 25542640) == kP {
		goto cT
	}
cU:
	f7 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	kQ = 0
	if base.B2i32(f7 == kQ)|base.B2i32(f7 == 25542640) == kQ {
		goto cV
	}
cW:
	if cN == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
N:
	vm = 0
	*(*uint8)(unsafe.Add(a, uint32(f5))) = uint8(vm)
	m.StepsLeft = b - 1
	Fn8478(m, f5, f4+4)
	a = m.M
	b = m.StepsLeft
cS:
	m.G0 = dK + 32
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+564)) = f8
	*(*int32)(unsafe.Add(a, uint32(h)+560)) = cM
	*(*uint8)(unsafe.Add(a, uint32(h)+572)) = uint8(f8)
	vn = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	f9 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = f9
	ga = int32(*(*int16)(unsafe.Add(a, uint32(h)+580)))
	if ga < f8 {
		goto cX
	}
	gb = ga >> 5
cY:
	*(*int32)(unsafe.Add(a, uint32(h)+568)) = gb
	*(*int32)(unsafe.Add(a, uint32(h)+556)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+552)) = f9
	*(*int32)(unsafe.Add(a, uint32(h)+548)) = f9
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(h)+544)) = kR
	kS = h + 348
	kT = h + 336
	if gb <= kR {
		d = l0
		aW = l1
		b2 = l2
		fI = l3
		g = h
		aF = ga
		cD = kT
		cE = cM
		cF = kS
		goto O
	}
	kU = 0
	bv = l0
	bw = l1
	bx = l2
	i = l3
	c = h
	j = kU
	cO = kU
	f = Y
	S = h + 381
	e = Y
	r = Y
	aM = h + 654
	Q = kT
	by = cM
	s = Y
	t = Y
	aI = h + 360
	k = Y
	aN = h + 721
	u = Y
	aX = h + 364
	l = Y
	n = Y
	aY = kS
	ac = h + 456
	bz = h + 92
	bA = h + 94
	v = Y
	w = Y
	x = Y
	bL = h + 652
	o = Y
	p = Y
	q = Y
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = 0
	cP = j + f
	y = *(*int32)(unsafe.Add(a, uint32(c)+560))
	vo = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gd = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if gd < gc {
		goto c0
	}
	ge = gd >> 5
c1:
	if uint32(ge) <= uint32(cP) {
		am = 65535
		cQ = gc
		goto P
	}
	vp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if gd&2 != 0 {
		goto c2
	}
	gf = vp
c3:
	kV = gf + cP<<1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(kV))))
	if al&63488 == 55296 {
		goto c4
	}
	if 255 < uint32(al) {
		aO = al
		goto h
	}
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[12]))))
	am = al
	cQ = int32(uint32(vq&4) >> 2)
P:
	if base.B2i32(am == 47)|cQ == 0 {
		goto c5
	}
	if f != 0 {
		goto c6
	}
	if cO != 0 {
		jo = bv
		jp = bw
		jq = bx
		fH = i
		jr = c
		js = j
		jt = Q
		ju = by
		jv = aY
		goto Q
	}
	fb = bv
	fc = bw
	fd = bx
	fe = i
	dp = c
	dq = 0
	ff = j
	ss = S
	st = e
	su = r
	sv = aM
	fg = Q
	fh = by
	sw = s
	sx = t
	sy = aI
	sz = k
	sA = aN
	sB = u
	sC = aX
	sD = l
	sE = n
	fi = aY
	sF = ac
	sG = bz
	sH = bA
	sI = v
	sJ = w
	sK = x
	sL = bL
	sM = o
	sN = p
	sO = q
c7:
	if base.B2i32(dq == 0)&base.B2i32(am == 47) != 0 {
		jo = fb
		jp = fc
		jq = fd
		fH = fe
		jr = dp
		js = ff
		jt = fg
		ju = fh
		jv = fi
		goto Q
	}
	sP = 0
	if base.B2i32(cQ == sP)|base.B2i32(dq == sP) != 0 {
		goto c8
	}
	if uint32(dq-4) < 9 {
		jo = fb
		jp = fc
		jq = fd
		fH = fe
		jr = dp
		js = ff
		jt = fg
		ju = fh
		jv = fi
		goto Q
	}
	sQ = 0
c9:
	if uint32(am) < 65536 {
		goto da
	}
	sR = 2
db:
	*(*int32)(unsafe.Add(a, uint32(dp)+564)) = ff + sR
	dr = fb
	ds = fc
	dt = fd
	du = fe
	b1 = dp
	fj = sQ
	dv = 0
	fk = ss
	fl = st
	fm = su
	fn = sv
	dw = fg
	dx = fh
	fo = sw
	fp = sx
	fq = sy
	fr = sz
	fs = sA
	ft = sB
	fu = sC
	fv = sD
	fw = sE
	dy = fi
	fx = sF
	fy = sG
	fz = sH
	fA = sI
	fB = sJ
	fC = sK
	fD = sL
	fE = sM
	fF = sN
	fG = sO
R:
	Bx = *(*int32)(unsafe.Add(a, uint32(b1)+568))
	jn = *(*int32)(unsafe.Add(a, uint32(b1)+564))
	if dv < Bx-jn {
		bv = dr
		bw = ds
		bx = dt
		i = du
		c = b1
		j = jn
		cO = fj
		f = dv
		S = fk
		e = fl
		r = fm
		aM = fn
		Q = dw
		by = dx
		s = fo
		t = fp
		aI = fq
		k = fr
		aN = fs
		u = ft
		aX = fu
		l = fv
		n = fw
		aY = dy
		ac = fx
		bz = fy
		bA = fz
		v = fA
		w = fB
		x = fC
		bL = fD
		o = fE
		p = fF
		q = fG
		goto cZ
	}
	d = dr
	aW = ds
	b2 = dt
	fI = du
	g = b1
	aF = jn
	cD = dw
	cE = dx
	cF = dy
O:
	sS = *(*int32)(unsafe.Add(a, uint32(g)+544))
	if sS != 25542640 {
		goto dc
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(cE))) = 25837860
	By = int32(*(*uint8)(unsafe.Add(a, uint32(g)+580)))
	if By&4 == 0 {
		goto S
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	sT = Bz - 4
	BA = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = BA - 1
	*(*int32)(unsafe.Add(a, uint32(sT))) = sU
	if sU != 0 {
		goto S
	}
	BB = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	sV = BB - 4
	if sV == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, sV)
	a = m.M
	b = m.StepsLeft
S:
	BC = *(*int32)(unsafe.Add(a, uint32(fI)))
	if BC <= 0 {
		goto de
	}
	if b2 == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = aF
	t7 = 15
	if aF <= t7 {
		goto dg
	}
	t8 = aF
dh:
	kb = t8 - 15
	fS = aF - kb
	C0 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	t9 = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+4)))
	ua = base.I32_extend16_s(t9)
	if ua < 0 {
		goto di
	}
	cI = ua >> 5
dj:
	ub = aF + 15
	if cI < ub {
		goto dk
	}
	uc = ub
dl:
	if kb < cI {
		goto dm
	}
	kc = cI
dn:
	ud = aW + 6
	C1 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if t9&2 != 0 {
		goto do
	}
	ue = C1
dp:
	uf = kc<<1 + ue
	fT = b2 + 8
	if uf == fT {
		goto T
	}
	ug = cI - kc
	if fS < ug {
		goto dq
	}
	uh = ug
dr:
	ui = 0
	if ui <= fS {
		goto ds
	}
	kd = ui
dt:
	if kd <= 0 {
		goto T
	}
	uj = kd << 1
	if uj == 0 {
		goto T
	}
	base.MemoryCopy(m, fT, uf, uj)
T:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fT
	C2 = 0
	*(*uint16)(unsafe.Add(a, uint32(fT+fS<<1))) = uint16(C2)
	fU = uc - aF
	C3 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+4)))
	if uk&2 != 0 {
		goto du
	}
	ul = C3
dv:
	C4 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	um = base.I32_extend16_s(uk)
	if um < 0 {
		goto dw
	}
	fV = um >> 5
dx:
	if aF < fV {
		goto dy
	}
	un = fV
dz:
	uo = 0
	if uo <= aF {
		goto dA
	}
	ke = uo
dB:
	up = ul + ke<<1
	fW = b2 + 40
	if up == fW {
		goto U
	}
	uq = fV - ke
	if fU < uq {
		goto dC
	}
	ur = uq
dD:
	us = 0
	if us <= fU {
		goto dE
	}
	kf = us
dF:
	if kf <= 0 {
		goto U
	}
	ut = kf << 1
	if ut == 0 {
		goto U
	}
	base.MemoryCopy(m, fW, up, ut)
U:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fW
	br = 0
	*(*uint16)(unsafe.Add(a, uint32(fW+fU<<1))) = uint16(br)
	base.MemoryFill(m, d, br, int32(232))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = br
	uu = 2
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = uu
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 9
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = 30064771072
	C5 = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(C5)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = -2
	C6 = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+76)) = uint16(C6)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = br
	uv = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(uv)
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(br)
	uw = 25879776
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = uw
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(uv)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = uw
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = uu
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(br)
	u6 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = u6
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = u6
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 25543456
	ux = d + 184
	C7 = m.G0
	fX = C7 - 32
	m.G0 = fX
	uy = *(*int32)(unsafe.Add(a, _consts[10]))
	if uy == 0 {
		goto dG
	}
	kg = uy
dH:
	if ux == kg {
		goto dI
	}
	kh = d + 188
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(kh))))
	if C9 != 2 {
		goto V
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ux)+28))
	if dG == 0 {
		goto V
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	uz = 0
	if base.B2i32(ki == uz)|base.B2i32(ki == 25542640) == uz {
		goto dJ
	}
dK:
	kj = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	uA = 0
	if base.B2i32(kj == uA)|base.B2i32(kj == 25542640) == uA {
		goto dL
	}
dM:
	if dG == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, dG)
	a = m.M
	b = m.StepsLeft
V:
	Da = 0
	*(*uint8)(unsafe.Add(a, uint32(kh))) = uint8(Da)
	m.StepsLeft = b - 1
	Fn8478(m, kh, kg+4)
	a = m.M
	b = m.StepsLeft
dI:
	m.G0 = fX + 32
aJ:
	*(*int32)(unsafe.Add(a, uint32(f3))) = 25543456
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(g)+508)))
	if Db != 2 {
		goto W
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+532))
	if dH == 0 {
		goto W
	}
	kk = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	uB = 0
	if base.B2i32(kk == uB)|base.B2i32(kk == 25542640) == uB {
		goto dN
	}
dO:
	kl = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	uC = 0
	if base.B2i32(kl == uC)|base.B2i32(kl == 25542640) == uC {
		goto dP
	}
dQ:
	if dH == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
W:
	km = *(*int32)(unsafe.Add(a, uint32(g)+480))
	if km != 0 {
		goto dR
	}
dS:
	kn = *(*int32)(unsafe.Add(a, uint32(g)+468))
	if kn != 0 {
		goto dT
	}
dU:
	dI = *(*int32)(unsafe.Add(a, uint32(g)+460))
	if dI == 0 {
		goto aK
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	if Dc == 0 {
		goto aL
	}
	uD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if uD == 25542640 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, uD)
	a = m.M
	b = m.StepsLeft
aL:
	if dI == 25542640 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1062(m, dI)
	a = m.M
	b = m.StepsLeft
aK:
	Dd = *(*int32)(unsafe.Add(a, uint32(g)+432))
	switch Dd - 1 {
	case 0, 1:
		goto dV
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(cF))) = 25879776
	bs = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if bs != 0 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(cD))) = 25879776
	bt = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if bt != 0 {
		goto dY
	}
dZ:
	uS = g
	goto cP
cH:
	kC = *(*int32)(unsafe.Add(a, _consts[9]))
	if kC <= 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = kC
	goto aH
cI:
	*(*int32)(unsafe.Add(a, uint32(dJ)+28)) = 0
	m.StepsLeft = b - 1
	vd = Fn8475(m, dJ+28)
	a = m.M
	b = m.StepsLeft
	fY = vd
	goto cJ
cL:
	m.StepsLeft = b - 1
	Fn1062(m, f0)
	a = m.M
	b = m.StepsLeft
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn1062(m, f1)
	a = m.M
	b = m.StepsLeft
	goto cO
cQ:
	*(*int32)(unsafe.Add(a, uint32(dK)+28)) = 0
	m.StepsLeft = b - 1
	vk = Fn8475(m, dK+28)
	a = m.M
	b = m.StepsLeft
	f4 = vk
	goto cR
cT:
	m.StepsLeft = b - 1
	Fn1062(m, f6)
	a = m.M
	b = m.StepsLeft
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn1062(m, f7)
	a = m.M
	b = m.StepsLeft
	goto cW
cX:
	gb = vn
	goto cY
d0:
	*(*int32)(unsafe.Add(a, uint32(fH))) = 65811
	d = jo
	aW = jp
	b2 = jq
	fI = fH
	g = jr
	aF = js
	cD = jt
	cE = ju
	cF = jv
	goto O
c0:
	ge = vo
	goto c1
h:
	if 27 < uint32(aO-8206) {
		am = aO
		cQ = gc
		goto P
	}
	am = aO
	cQ = base.B2i32(uint32(aO-8232) < 4294967272)
	goto P
c2:
	gf = y + 6
	goto c3
c4:
	if al&1024 == 0 {
		goto d1
	}
	if cP <= 0 {
		aO = al
		goto h
	}
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(kV-2))))
	if kY&64512 != 55296 {
		aO = al
		goto h
	}
	aO = al + kY<<10 - 56613888
	goto h
d1:
	kW = cP + 1
	if ge == kW {
		aO = al
		goto h
	}
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(gf+kW<<1))))
	if kX&64512 != 56320 {
		aO = al
		goto h
	}
	aO = al<<10 + kX - 56613888
	goto h
Q:
	goto d0
c5:
	vr = base.B2i32(uint32(am) < 65536)
	if uint32(am) < 65536 {
		goto d2
	}
	kZ = 2
d3:
	gg = kZ + f
	if cO != 0 {
		dr = bv
		ds = bw
		dt = bx
		du = i
		b1 = c
		fj = cO
		dv = gg
		fk = S
		fl = e
		fm = r
		fn = aM
		dw = Q
		dx = by
		fo = s
		fp = t
		fq = aI
		fr = k
		fs = aN
		ft = u
		fu = aX
		fv = l
		fw = n
		dy = aY
		fx = ac
		fy = bz
		fz = bA
		fA = v
		fB = w
		fC = x
		fD = bL
		fE = o
		fF = p
		fG = q
		goto R
	}
	aP = c + 544
	if uint32(am) < 65536 {
		goto d4
	}
	k0 = 0
	aQ = c + 544
	cR = (int32(uint32(am)>>10) + 55232) & 65535
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if bM == k0 {
		goto d5
	}
	bN = bM + 2
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	gh = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if 0 <= gh {
		goto d6
	}
	if uint32(ad) < 48 {
		goto d7
	}
	b8 = ad & 63
	if uint32(b8) <= 47 {
		goto d8
	}
	if uint32(ad) < 64 {
		goto d9
	}
	if base.I32_extend16_s(ad) < 0 {
		goto t
	}
	if uint32(ad) < 16448 {
		b9 = bN
		ca = b8
		goto u
	}
	if uint32(ad) < 32704 {
		goto ea
	}
	b9 = bM + 6
	ca = b8
u:
	vv = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if cR != vv {
		goto t
	}
	k3 = b9 + 2
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = k3
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ca - 49
	k4 = 1
	if ca != 48 {
		cS = k4
		goto m
	}
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(k3))))
	if uint32(k5) < 64 {
		cS = k4
		goto m
	}
	k7 = k5
eb:
	cb = int32(uint32(k7)>>15) ^ 3
n:
	if cb&1 == 0 {
		dr = bv
		ds = bw
		dt = bx
		du = i
		b1 = c
		fj = k0
		dv = gg
		fk = S
		fl = e
		fm = r
		fn = aM
		dw = Q
		dx = by
		fo = s
		fp = t
		fq = aI
		fr = k
		fs = aN
		ft = u
		fu = aX
		fv = l
		fw = n
		dy = aY
		fx = ac
		fy = bz
		fz = bA
		fA = v
		fB = w
		fC = x
		fD = bL
		fE = o
		fF = p
		fG = q
		goto R
	}
	cc = am&1023 | 56320
ec:
	bO = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if bO == 0 {
		goto i
	}
	bP = bO + 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	gj = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if 0 <= gj {
		goto ed
	}
	if uint32(ae) < 48 {
		goto ee
	}
	cd = ae & 63
	if uint32(cd) <= 47 {
		goto ef
	}
	if uint32(ae) < 64 {
		goto eg
	}
	if base.I32_extend16_s(ae) < 0 {
		goto v
	}
	if uint32(ae) < 16448 {
		ce = bP
		cf = cd
		goto w
	}
	if uint32(ae) < 32704 {
		goto eh
	}
	ce = bO + 6
	cf = cd
w:
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if cc != vA {
		goto v
	}
	k9 = ce + 2
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = k9
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cf - 49
	if cf != 48 {
		goto o
	}
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(k9))))
	if uint32(vB) < 64 {
		goto o
	}
i:
	dr = bv
	ds = bw
	dt = bx
	du = i
	b1 = c
	fj = 0
	dv = gg
	fk = S
	fl = e
	fm = r
	fn = aM
	dw = Q
	dx = by
	fo = s
	fp = t
	fq = aI
	fr = k
	fs = aN
	ft = u
	fu = aX
	fv = l
	fw = n
	dy = aY
	fx = ac
	fy = bz
	fz = bA
	fA = v
	fB = w
	fC = x
	fD = bL
	fE = o
	fF = p
	fG = q
	goto R
d2:
	kZ = 1
	goto d3
d4:
	cc = am
	goto ec
d5:
	cb = 0
	goto n
m:
	cb = cS
	goto n
t:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = k6
	cS = k6
	goto m
d6:
	if cR != ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bN
	gi = 1
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gh - gi
	if gh != 0 {
		cS = gi
		goto m
	}
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if uint32(k1) < 64 {
		cS = gi
		goto m
	}
	k7 = k1
	goto eb
d7:
	m.StepsLeft = b - 1
	vs = Fn8726(m, aQ, bN, ad, cR)
	a = m.M
	b = m.StepsLeft
	cb = vs
	goto n
ea:
	b9 = bM + 4
	ca = b8
	goto u
aN:
	m.StepsLeft = b - 1
	vu = Fn8726(m, aQ, k2, b8, cR)
	a = m.M
	b = m.StepsLeft
	cb = vu
	goto n
ei:
	k2 = bM + 4
	goto aN
d8:
	if uint32(ad) < 64 {
		goto ej
	}
	if base.I32_extend16_s(ad) < 0 {
		goto t
	}
	if uint32(ad) < 16448 {
		k2 = bN
		goto aN
	}
	if uint32(ad) < 32704 {
		goto ei
	}
	m.StepsLeft = b - 1
	vt = Fn8726(m, aQ, bM+6, b8, cR)
	a = m.M
	b = m.StepsLeft
	cb = vt
	goto n
ej:
	b9 = bN
	ca = ad
	goto u
d9:
	b9 = bN
	ca = ad
	goto u
o:
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	goto o
ed:
	if cc != ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gj - 1
	if gj != 0 {
		goto o
	}
	vw = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if uint32(vw) < 64 {
		goto o
	}
	goto i
ee:
	m.StepsLeft = b - 1
	vx = Fn8726(m, aP, bP, ae, cc)
	a = m.M
	b = m.StepsLeft
	goto i
eh:
	ce = bO + 4
	cf = cd
	goto w
aO:
	m.StepsLeft = b - 1
	vz = Fn8726(m, aP, k8, cd, cc)
	a = m.M
	b = m.StepsLeft
	goto i
ek:
	k8 = bO + 4
	goto aO
ef:
	if uint32(ae) < 64 {
		goto el
	}
	if base.I32_extend16_s(ae) < 0 {
		goto v
	}
	if uint32(ae) < 16448 {
		k8 = bP
		goto aO
	}
	if uint32(ae) < 32704 {
		goto ek
	}
	m.StepsLeft = b - 1
	vy = Fn8726(m, aP, bO+6, cd, cc)
	a = m.M
	b = m.StepsLeft
	goto i
el:
	ce = bP
	cf = ae
	goto w
eg:
	ce = bP
	cf = ae
	goto w
c:
	sn = *(*int32)(unsafe.Add(a, uint32(c)+560))
	Bv = *(*int32)(unsafe.Add(a, uint32(sn)+8))
	so = int32(*(*int16)(unsafe.Add(a, uint32(sn)+4)))
	if so < 0 {
		goto em
	}
	sp = so >> 5
en:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(c)+564))
	Bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < Bw {
		d = bv
		aW = bw
		b2 = bx
		fI = i
		g = c
		aF = sq
		cD = Q
		cE = by
		cF = aY
		goto O
	}
	sr = sq + f
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = sr
	fb = bv
	fc = bw
	fd = bx
	fe = i
	dp = c
	dq = aq
	ff = sr
	ss = S
	st = ar
	su = as
	sv = aM
	fg = Q
	fh = by
	sw = at
	sx = au
	sy = aI
	sz = av
	sA = aN
	sB = aw
	sC = aX
	sD = ax
	sE = ay
	fi = aY
	sF = ac
	sG = bz
	sH = bA
	sI = az
	sJ = aA
	sK = aB
	sL = bL
	sM = aC
	sN = aD
	sO = aE
	goto c7
a:
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = -1
	Bu = *(*int32)(unsafe.Add(a, uint32(c)+548))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = Bu
	aq = A
	ar = B
	as = C
	at = D
	au = E
	av = F
	aw = G
	ax = H
	ay = I
	az = J
	aA = K
	aB = L
	aC = N
	aD = O
	aE = P
	goto c
e:
	A = bo
	B = bn
	C = r
	D = s
	E = t
	F = 1
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	bn = e
	bo = 0
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+374)) = uint16(dn)
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(do)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = jm
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = jl
	bn = e
	bo = 3
	goto e
eo:
	if base.B2i32(do == 0)|base.B2i32(999 < dn) != 0 {
		jl = sl
		jm = sm
		goto X
	}
	jl = 3
	jm = -1
	goto X
aP:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	bn = e
	bo = 3
	goto e
Y:
	sl = 9
	sm = 65810
	if do <= dn {
		goto eo
	}
	jl = sl
	jm = sm
	goto X
y:
	if dm < f {
		goto aP
	}
	dn = dm
	do = fa
	goto Y
aQ:
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = 1
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	goto aQ
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	A = 0
	B = e
	C = r
	D = 1
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
aR:
	sj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(sj)
	Bt = base.B2i32(999 < uint32(e9))
	*(*uint8)(unsafe.Add(a, uint32(c)+428)) = uint8(Bt)
	if 999 < uint32(e9) {
		goto ep
	}
	sk = e9 | -65536
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = sk
	A = sj
	B = e
	C = r
	D = 1
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
aS:
	if jk < f {
		goto z
	}
	e9 = jk
	goto aR
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	A = 0
	B = e
	C = 1
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = 1
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
aU:
	si = 1
	A = sh
	B = e
	C = si
	D = s
	E = t
	F = k
	G = si
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
aV:
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = 1
	O = p
	P = q
	goto a
aW:
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = 1
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	goto aW
aY:
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = 1
	P = q
	goto a
aZ:
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = 1
	goto a
b:
	aq = 0
	ar = T
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(c)+92)))
	if ja&2 != 0 {
		goto er
	}
	rY = e8
es:
	if ja&17 != 0 {
		goto et
	}
	jb = rY
eu:
	if ja&4 == 0 {
		goto Z
	}
	rZ = e8 - 4
	Bj = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r0 = Bj - 1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r0
	if r0 != 0 {
		goto Z
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	r1 = Bk - 4
	if r1 == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, r1)
	a = m.M
	b = m.StepsLeft
Z:
	r2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = r2
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = jb
	m.StepsLeft = b - 1
	b0 = Fn9558(m, c+88, c+712, c+648)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jb
	Bl = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if r2 < Bl {
		goto ev
	}
	m.StepsLeft = b - 1
	Bp = Fn9504(m, Q, b0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0))) = 25879776
	bm = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if bm != 0 {
		goto ew
	}
ex:
	T = e
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i9
	Bi = 104
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(Bi)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 3
	e8 = i9
	goto a0
B:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eZ
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+652)))
	if rg&17 != 0 {
		goto ey
	}
	if rg&2 != 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	rh = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if rh == 0 {
		goto a2
	}
	AG = *(*int32)(unsafe.Add(a, uint32(c)+568))
	AH = *(*int32)(unsafe.Add(a, uint32(c)+564))
	e0 = rh
	cB = AG - AH
eA:
	if cB < 0 {
		goto eB
	}
	if uint32(cB) <= 1023 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cB
	ri = 65512
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e0
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(ri)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cB
	iU = e0
a3:
	bg = c + 712
	iV = c + 88
	iW = c + 640
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(iV)+4)))
	iX = base.I32_extend16_s(rj)
	if rj&17 != 0 {
		cC = 0
		goto a4
	}
	if iX&2 != 0 {
		cC = c + 94
		goto a4
	}
	AK = *(*int32)(unsafe.Add(a, uint32(iV)+16))
	cC = AK
a4:
	AL = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 0 < AL {
		goto aa
	}
	AM = *(*int32)(unsafe.Add(a, uint32(iV)+8))
	if iX < 0 {
		goto eE
	}
	bh = iX >> 5
eF:
	e1 = cC
	dl = bh
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dl < 0 {
		goto eH
	}
	if dl == 0 {
		goto a5
	}
	AN = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	e2 = AN
	rl = dl - 1
eI:
	if uint32(e2&65535) <= 127 {
		goto eJ
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(iW))) = 26
eL:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	AX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if AX&4 == 0 {
		goto ab
	}
	AY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	rB = AY - 4
	AZ = *(*int32)(unsafe.Add(a, uint32(rB)))
	rC = AZ - 1
	*(*int32)(unsafe.Add(a, uint32(rB))) = rC
	if rC != 0 {
		goto ab
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	rD = A0 - 4
	if rD == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, rD)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iU
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+652)))
	if A1&4 == 0 {
		goto ac
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	rE = A2 - 4
	A3 = *(*int32)(unsafe.Add(a, uint32(rE)))
	rF = A3 - 1
	*(*int32)(unsafe.Add(a, uint32(rE))) = rF
	if rF != 0 {
		goto ac
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	rG = A4 - 4
	if rG == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, rG)
	a = m.M
	b = m.StepsLeft
ac:
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if i0 == 26 {
		rW = 65811
		goto a6
	}
	if 0 < i0 {
		rW = i0
		goto a6
	}
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = rH
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25542748
	A5 = *(*int32)(unsafe.Add(a, uint32(c)+764))
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = A5
	A6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = A6
	Dy = *(*int64)(unsafe.Add(a, uint32(c)+640))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Dy
	bi = c + 88
	m.StepsLeft = b - 1
	Fn9577(m, bi, c+24, bL)
	a = m.M
	b = m.StepsLeft
	if Q != bi {
		goto eM
	}
eN:
	*(*int32)(unsafe.Add(a, uint32(bi))) = 25879776
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bk != 0 {
		goto eO
	}
eP:
	Bg = *(*int32)(unsafe.Add(a, uint32(c)+652))
	if Bg <= 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
a7:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	if Bh == 0 {
		T = e
		goto b
	}
	rX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if rX == 25542640 {
		T = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, rX)
	a = m.M
	b = m.StepsLeft
	T = e
	goto b
a8:
	if f < 0 {
		goto eQ
	}
	if uint32(f) <= 1023 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = f
	rf = 65512
eS:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = eY
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(rf)
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = f
	eZ = eY
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eD
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+652)))
	if qt&17 != 0 {
		goto eT
	}
	if qt&2 != 0 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	qu = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if qu == 0 {
		goto a9
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(c)+568))
	Ab = *(*int32)(unsafe.Add(a, uint32(c)+564))
	eE = qu
	cy = Aa - Ab
eV:
	if cy < 0 {
		goto eW
	}
	if uint32(cy) <= 1023 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cy
	qv = 65512
eY:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eE
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(qv)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cy
	ir = eE
ba:
	bc = c + 712
	is = c + 88
	it = c + 640
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(is)+4)))
	iu = base.I32_extend16_s(qw)
	if qw&17 != 0 {
		cz = 0
		goto bb
	}
	if iu&2 != 0 {
		cz = c + 94
		goto bb
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(is)+16))
	cz = Ae
bb:
	Af = *(*int32)(unsafe.Add(a, uint32(it)))
	if 0 < Af {
		goto ad
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(is)+8))
	if iu < 0 {
		goto eZ
	}
	bd = iu >> 5
e0:
	eF = cz
	dk = bd
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk < 0 {
		goto e2
	}
	if dk == 0 {
		goto bc
	}
	Ah = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	eG = Ah
	qy = dk - 1
e3:
	if uint32(eG&65535) <= 127 {
		goto e4
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(it))) = 26
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if Ar&4 == 0 {
		goto ae
	}
	As = *(*int32)(unsafe.Add(a, uint32(c)+104))
	qO = As - 4
	At = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = At - 1
	*(*int32)(unsafe.Add(a, uint32(qO))) = qP
	if qP != 0 {
		goto ae
	}
	Au = *(*int32)(unsafe.Add(a, uint32(c)+104))
	qQ = Au - 4
	if qQ == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, qQ)
	a = m.M
	b = m.StepsLeft
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ir
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	Av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+652)))
	if Av&4 == 0 {
		goto af
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(c)+664))
	qR = Aw - 4
	Ax = *(*int32)(unsafe.Add(a, uint32(qR)))
	qS = Ax - 1
	*(*int32)(unsafe.Add(a, uint32(qR))) = qS
	if qS != 0 {
		goto af
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(c)+664))
	qT = Ay - 4
	if qT == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, qT)
	a = m.M
	b = m.StepsLeft
af:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if ix == 26 {
		qX = 65811
		goto bd
	}
	if 0 < ix {
		qX = ix
		goto bd
	}
	aU = *(*int32)(unsafe.Add(a, uint32(bc)))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+764))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+468))
	qU = 0
	if base.B2i32(iz == qU)|base.B2i32(iz == 25542640) == qU {
		goto e7
	}
e8:
	*(*uint16)(unsafe.Add(a, uint32(c)+472)) = uint16(iy)
	iA = base.I32_extend16_s(iy)
	qV = iA + 1
	if qV == 0 {
		goto e9
	}
	m.StepsLeft = b - 1
	iB = Fn1061(m, qV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = iB
	if iB != 0 {
		ap = iB
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = 7
	Az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+472)) = uint16(Az)
bf:
	AC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	if AC == 0 {
		T = e
		goto b
	}
	re = *(*int32)(unsafe.Add(a, uint32(bc)))
	if re == 25542640 {
		T = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, re)
	a = m.M
	b = m.StepsLeft
	T = e
	goto b
bg:
	if f < 0 {
		goto fa
	}
	if uint32(f) <= 1023 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = f
	qs = 65512
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = eC
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(qs)
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = f
	eD = eC
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = et
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+652)))
	if pY&17 != 0 {
		goto fd
	}
	if pY&2 != 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if pZ == 0 {
		goto bh
	}
	zC = *(*int32)(unsafe.Add(a, uint32(c)+568))
	zD = *(*int32)(unsafe.Add(a, uint32(c)+564))
	eu = pZ
	cw = zC - zD
ff:
	if cw < 0 {
		goto fg
	}
	if uint32(cw) <= 1023 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cw
	p0 = 65512
fi:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eu
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(p0)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cw
	ij = eu
bi:
	ba = c + 712
	ik = c + 88
	il = c + 640
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(ik)+4)))
	im = base.I32_extend16_s(p1)
	if p1&17 != 0 {
		cx = 0
		goto bj
	}
	if im&2 != 0 {
		cx = c + 94
		goto bj
	}
	zG = *(*int32)(unsafe.Add(a, uint32(ik)+16))
	cx = zG
bj:
	zH = *(*int32)(unsafe.Add(a, uint32(il)))
	if 0 < zH {
		goto ag
	}
	zI = *(*int32)(unsafe.Add(a, uint32(ik)+8))
	if im < 0 {
		goto fj
	}
	bb = im >> 5
fk:
	ev = cx
	dj = bb
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dj < 0 {
		goto fm
	}
	if dj == 0 {
		goto bk
	}
	zJ = int32(*(*uint16)(unsafe.Add(a, uint32(ev))))
	ew = zJ
	p3 = dj - 1
fn:
	if uint32(ew&65535) <= 127 {
		goto fo
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(il))) = 26
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if zT&4 == 0 {
		goto ah
	}
	zU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	qj = zU - 4
	zV = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = zV - 1
	*(*int32)(unsafe.Add(a, uint32(qj))) = qk
	if qk != 0 {
		goto ah
	}
	zW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ql = zW - 4
	if ql == 25542640 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, ql)
	a = m.M
	b = m.StepsLeft
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ij
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+652)))
	if zX&4 == 0 {
		goto ai
	}
	zY = *(*int32)(unsafe.Add(a, uint32(c)+664))
	qm = zY - 4
	zZ = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = zZ - 1
	*(*int32)(unsafe.Add(a, uint32(qm))) = qn
	if qn != 0 {
		goto ai
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	qo = z0 - 4
	if qo == 25542640 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, qo)
	a = m.M
	b = m.StepsLeft
ai:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if ip == 26 {
		qq = 65811
		goto bl
	}
	if 0 < ip {
		qq = ip
		goto bl
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	qp = Fn9916(m, z1, i)
	a = m.M
	b = m.StepsLeft
	if qp != 0 {
		goto fr
	}
fs:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
bm:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	if z6 == 0 {
		T = e
		goto b
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ba)))
	if qr == 25542640 {
		T = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, qr)
	a = m.M
	b = m.StepsLeft
	T = e
	goto b
bn:
	if f < 0 {
		goto ft
	}
	if uint32(f) <= 1023 {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = f
	pX = 65512
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = es
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(pX)
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = f
	et = es
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eh
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+652)))
	if pl&17 != 0 {
		goto fw
	}
	if pl&2 != 0 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	pm = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if pm == 0 {
		goto bo
	}
	yI = *(*int32)(unsafe.Add(a, uint32(c)+568))
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+564))
	ei = pm
	ct = yI - yJ
fy:
	if ct < 0 {
		goto fz
	}
	if uint32(ct) <= 1023 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ct
	pn = 65512
fB:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ei
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(pn)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ct
	h6 = ei
bp:
	a7 = c + 712
	h7 = c + 88
	h8 = c + 640
	po = int32(*(*uint16)(unsafe.Add(a, uint32(h7)+4)))
	h9 = base.I32_extend16_s(po)
	if po&17 != 0 {
		cu = 0
		goto bq
	}
	if h9&2 != 0 {
		cu = c + 94
		goto bq
	}
	yM = *(*int32)(unsafe.Add(a, uint32(h7)+16))
	cu = yM
bq:
	yN = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 0 < yN {
		goto aj
	}
	yO = *(*int32)(unsafe.Add(a, uint32(h7)+8))
	if h9 < 0 {
		goto fC
	}
	a8 = h9 >> 5
fD:
	ej = cu
	dd = a8
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dd < 0 {
		goto fF
	}
	if dd == 0 {
		goto br
	}
	yP = int32(*(*uint16)(unsafe.Add(a, uint32(ej))))
	ek = yP
	pq = dd - 1
fG:
	if uint32(ek&65535) <= 127 {
		goto fH
	}
fI:
	*(*int32)(unsafe.Add(a, uint32(h8))) = 26
fJ:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if yZ&4 == 0 {
		goto ak
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pG = y0 - 4
	y1 = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = y1 - 1
	*(*int32)(unsafe.Add(a, uint32(pG))) = pH
	if pH != 0 {
		goto ak
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pI = y2 - 4
	if pI == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, pI)
	a = m.M
	b = m.StepsLeft
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h6
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+652)))
	if y3&4 == 0 {
		goto al
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	pJ = y4 - 4
	y5 = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pK = y5 - 1
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pK
	if pK != 0 {
		goto al
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+664))
	pL = y6 - 4
	if pL == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, pL)
	a = m.M
	b = m.StepsLeft
al:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if ic == 26 {
		pV = 65811
		goto bs
	}
	if 0 < ic {
		pV = ic
		goto bs
	}
	m.StepsLeft = b - 1
	R = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto fK
	}
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+84)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(R)+60)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 34
	*(*int64)(unsafe.Add(a, uint32(R)+72)) = 3
	*(*int32)(unsafe.Add(a, uint32(R))) = R + 12
	y8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if eq < y8 {
		goto F
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(c)+764))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = za
	Dw = *(*int64)(unsafe.Add(a, uint32(c)+648))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Dw
	id = 0
	ie = m.G0
	a9 = ie + -64
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+60)) = id
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(a9)+16)) = uint16(id)
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ie + -47
	u3 = *(*int64)(unsafe.Add(a, uint32(c+56)))
	cv = base.I32_wrap_i64(int64(uint64(u3) >> 32))
	m.StepsLeft = b - 1
	zb = Fn8440(m, ie+-56, base.I32_wrap_i64(u3), cv, i)
	a = m.M
	b = m.StepsLeft
	zc = *(*int32)(unsafe.Add(a, uint32(i)))
	if id < zc {
		goto bt
	}
	zd = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cv <= 34 {
		goto fL
	}
	m.StepsLeft = b - 1
	de = Fn1061(m, cv+12)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	if de == 0 {
		goto fM
	}
	zf = *(*int32)(unsafe.Add(a, uint32(df)+8))
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = zf
	Dx = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(de))) = Dx
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	pM = 0
	if base.B2i32(zg == pM)|base.B2i32(df == 25542640) == pM {
		goto fN
	}
fO:
	zh = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(zh)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(R))) = de
	ig = cv
	ih = de
bu:
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = ig
	m.StepsLeft = b - 1
	Fn9895(m, ih, zd, R+60)
	a = m.M
	b = m.StepsLeft
	pN = *(*int32)(unsafe.Add(a, uint32(R)+80))
	if pN&1 != 0 {
		goto fP
	}
	if pN == 0 {
		goto bt
	}
	pO = 16
fQ:
	*(*int32)(unsafe.Add(a, uint32(i))) = pO
bt:
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+16)))
	if zi == 0 {
		goto bv
	}
	pP = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if pP == 25542640 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn1062(m, pP)
	a = m.M
	b = m.StepsLeft
bv:
	m.G0 = a9 - -64
	zj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < zj {
		goto bw
	}
	zk = *(*int32)(unsafe.Add(a, uint32(R)))
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(zk)+8)))
	if zl&112 != 0 {
		goto bw
	}
	ao = c + 88
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = ii
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ao))) = ii
	if R == ii {
		goto G
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn9903(m, pQ, pQ, R+60)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	er = *(*int32)(unsafe.Add(a, uint32(dg)))
	zm = *(*int32)(unsafe.Add(a, uint32(er)))
	if zm != 1 {
		goto G
	}
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(er)+9)))
	if zn != 1 {
		goto G
	}
	zo = int32(*(*int8)(unsafe.Add(a, uint32(er)+8)))
	if zo < 0 {
		goto G
	}
	zp = *(*int32)(unsafe.Add(a, uint32(ao)))
	zq = *(*int32)(unsafe.Add(a, uint32(er)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = zp + zq
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+8)))
	if zr == 0 {
		goto bx
	}
	pR = *(*int32)(unsafe.Add(a, uint32(dg)))
	if pR == 25542640 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn1062(m, pR)
	a = m.M
	b = m.StepsLeft
bx:
	if dg != 25542640 {
		goto fR
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 0
G:
	zs = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = zs
	dh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if dh == 0 {
		goto by
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+8)))
	if zt == 0 {
		goto bz
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dh)))
	if pS == 25542640 {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn1062(m, pS)
	a = m.M
	b = m.StepsLeft
bz:
	if dh == 25542640 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
by:
	zu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = zu
	zv = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = zv
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if di == 0 {
		goto j
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(di)+8)))
	if zw == 0 {
		goto bA
	}
	pT = *(*int32)(unsafe.Add(a, uint32(di)))
	if pT == 25542640 {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn1062(m, pT)
	a = m.M
	b = m.StepsLeft
bA:
	if di == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
j:
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	if zy == 0 {
		T = e
		goto b
	}
	pW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if pW == 25542640 {
		T = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, pW)
	a = m.M
	b = m.StepsLeft
	T = e
	goto b
bB:
	if f < 0 {
		goto fT
	}
	if uint32(f) <= 1023 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = f
	pk = 65512
fV:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = eg
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(pk)
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = f
	eh = eg
	goto E
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	T = aT
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hJ
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(c)+92)))
	if ol&2 != 0 {
		goto fW
	}
	om = hI
fX:
	if ol&17 != 0 {
		goto fY
	}
	on = om
fZ:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = on
	aa = c + 648
	oo = *(*int32)(unsafe.Add(a, uint32(c+712)))
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+568))
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	hK = x8 - x9
	if hK < 0 {
		goto f0
	}
	if hK != 0 {
		goto bC
	}
f1:
	op = 0
	oq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if oq == op {
		dc = op
		goto H
	}
	or = 1
	yb = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if 0 <= yb {
		a6 = or
		goto g
	}
	os = int32(*(*uint16)(unsafe.Add(a, uint32(oq))))
	if uint32(os) < 64 {
		a6 = or
		goto g
	}
	h3 = os
bD:
	dc = int32(uint32(h3)>>15) ^ 3
H:
	yt = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = yt
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if yu&4 == 0 {
		goto an
	}
	yv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pe = yv - 4
	yw = *(*int32)(unsafe.Add(a, uint32(pe)))
	pf = yw - 1
	*(*int32)(unsafe.Add(a, uint32(pe))) = pf
	if pf != 0 {
		goto an
	}
	yx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pg = yx - 4
	if pg == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, pg)
	a = m.M
	b = m.StepsLeft
an:
	ph = 0
	if uint32(dc-4) < 4294967294 {
		h5 = ph
		goto bE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+656))
	ee = int32(*(*int16)(unsafe.Add(a, uint32(bY))))
	h4 = ee & 65535
	if ee < 0 {
		goto f2
	}
	if uint32(ee) <= 16447 {
		goto f3
	}
	if uint32(ee) <= 32703 {
		goto f4
	}
	yC = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+4)))
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+2)))
	cs = yC | yD<<16
p:
	pi = cs - 38
	if 8 < uint32(pi) {
		h5 = ph
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 0
	Dv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+328)))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = Dv | base.I64_extend_i32_u(pi)<<32
	h5 = 1
bE:
	pj = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if pj != 25542640 {
		goto f5
	}
f6:
	if h5 != 0 {
		goto f7
	}
	yE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < yE {
		T = e
		goto b
	}
	aT = e
	goto d
bF:
	x7 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(x7)
	hI = oj
	hJ = ok
	goto am
ao:
	x5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(x5)
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+90)))
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(x6)
	*(*uint8)(unsafe.Add(a, uint32(c)+380)) = uint8(hH)
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = hE
	*(*uint16)(unsafe.Add(a, uint32(c)+374)) = uint16(hB)
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(hF)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = hG
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = hC
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = hD
	aq = 3
	ar = d6
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
bG:
	x3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(x3)
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+90)))
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(x4)
	*(*uint8)(unsafe.Add(a, uint32(c)+380)) = uint8(of)
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = od
	*(*uint16)(unsafe.Add(a, uint32(c)+374)) = uint16(oc)
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(oh)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = og
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = hA
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = oi
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = oe
	aq = 3
	ar = hA
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
f8:
	if 998 < uint32(d4-1) {
		goto f9
	}
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(x0)
	x1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(x1)
	hz = 1
	x2 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	n7 = hz
	n8 = hz
	n9 = x2
	oa = hz
	ob = 4
ga:
	oc = d4
	od = n7
	oe = 0
	of = n8
	og = n9
	oh = oa
	hA = e
	oi = ob
	goto bG
bH:
	if aL+1 < f {
		aT = e
		goto d
	}
	xN = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if xN == 9 {
		goto gb
	}
	hy = 0
	if base.B2i32(bF == hy)|base.B2i32(aL < bF)|base.B2i32(999 < aL) != 0 {
		hB = aL
		hC = 9
		hD = hy
		hE = hx
		hF = bF
		hG = 65810
		hH = bE
		d6 = e
		goto ao
	}
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(xX)
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(xY)
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+368))
	hB = aL
	hC = 4
	hD = hy
	hE = hx
	hF = bF
	hG = xZ
	hH = 0
	d6 = e
	goto ao
gc:
	hx = 1
	goto bH
ap:
	if d5 != 1 {
		aT = e
		goto d
	}
	xD = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if xD != 9 {
		goto f8
	}
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(xE)
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(xF)
	xG = *(*int32)(unsafe.Add(a, uint32(c)+384))
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+380)))
	xI = *(*int32)(unsafe.Add(a, uint32(c)+376))
	xJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+374)))
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+372)))
	xL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	xM = *(*int32)(unsafe.Add(a, uint32(c)+364))
	oc = xJ
	od = xI
	oe = xG
	of = xH
	og = xL
	oh = xK
	hA = xM
	oi = 9
	goto bG
I:
	if f <= aL {
		d4 = aL
		d5 = bF
		goto ap
	}
	n6 = aL + j
	if uint32(a5) <= uint32(n6) {
		aT = e
		goto d
	}
	xC = int32(*(*uint16)(unsafe.Add(a, uint32(bE+n6<<1))))
	switch xC - 114 {
	case 0:
		hx = 0
		goto bH
	case 1:
		goto gc
	default:
		aT = e
		goto d
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = cP
	switch cO - 1 {
	case 0:
		goto gd
	case 1:
		goto ge
	case 2:
		goto bI
	case 3:
		goto gf
	case 4:
		goto gg
	case 5:
		goto gh
	case 6:
		goto gi
	case 7:
		goto gj
	case 8:
		goto gk
	case 9:
		goto gl
	case 10:
		goto gm
	case 11:
		goto gn
	default:
	}
	vC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gk = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if gk < 0 {
		goto gp
	}
	af = gk >> 5
gq:
	if uint32(af) <= uint32(j) {
		goto gr
	}
	vD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if gk&2 != 0 {
		goto gs
	}
	aJ = vD
gt:
	la = j << 1
	lb = aJ + la
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(lb))))
	switch vE - 46 {
	case 0:
		goto gu
	default:
	case 2:
		goto gv
	case 18:
		goto gw
	case 23:
		goto gx
	}
gr:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if bC == 0 {
		goto aq
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if 0 <= vQ {
		goto aq
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if uint32(bS) < 64 {
		goto aq
	}
	if base.I32_extend16_s(bS) < 0 {
		goto gy
	}
	if uint32(bS) <= 16447 {
		goto gz
	}
	if uint32(bS) <= 32703 {
		goto gA
	}
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+4)))
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+2)))
	U = vV | vW<<16
q:
	switch U {
	case 0, 1, 2, 3, 4:
		goto gB
	case 5, 6, 7:
		goto gC
	case 8:
		goto gD
	case 9, 10, 11, 12:
		goto gE
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto gF
	case 24:
		goto gG
	case 25, 26, 27, 28, 29:
		goto gH
	case 30:
		goto gI
	case 31, 32, 33, 34, 35, 36, 37:
		goto gJ
	case 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto gK
	case 47, 48:
		goto gL
	case 49:
		goto gM
	case 50:
		goto gN
	case 51:
		goto gO
	case 52:
		goto gP
	case 53:
		goto gQ
	case 54:
		goto gR
	case 55:
		goto gS
	case 56:
		goto gT
	case 57:
		goto gU
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	xo = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(xo)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	c6 = c + 88
	nJ = 0
	m.StepsLeft = b - 1
	xp = Fn8749(m, c6, 25889992, nJ, 1)
	a = m.M
	b = m.StepsLeft
	xq = m.G0
	Z = xq - 80
	m.G0 = Z
	hn = c + 560
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	nK = int32(*(*uint16)(unsafe.Add(a, uint32(ho)+4)))
	if nK&17 != 0 {
		d0 = nJ
		goto bJ
	}
	if nK&2 != 0 {
		d0 = ho + 6
		goto bJ
	}
	xr = *(*int32)(unsafe.Add(a, uint32(ho)+16))
	d0 = xr
bJ:
	nL = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	cl = d0 + nL<<1
	if d0 == 0 {
		goto gV
	}
	xs = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	cm = xs - nL
	if cm < 0 {
		goto gW
	}
	if uint32(cm) <= 1023 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = cm
	cn = 65512
gY:
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = cl
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cl
	*(*uint16)(unsafe.Add(a, uint32(Z)+20)) = uint16(cn)
	if cn&1 == 0 {
		goto gZ
	}
	nO = cl
	nP = cn
g0:
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+4)))
	d1 = nO
	d2 = nP
	d3 = xt & 1
ar:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 25837860
	if d2&4 == 0 {
		goto bK
	}
	hw = d1 - 4
	xw = *(*int32)(unsafe.Add(a, uint32(hw)))
	n2 = xw - 1
	*(*int32)(unsafe.Add(a, uint32(hw))) = n2
	if n2 != 0 {
		goto bK
	}
	m.StepsLeft = b - 1
	Fn1062(m, hw)
	a = m.M
	b = m.StepsLeft
bK:
	m.G0 = Z + 80
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if xx&4 == 0 {
		goto as
	}
	xy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n3 = xy - 4
	xz = *(*int32)(unsafe.Add(a, uint32(n3)))
	n4 = xz - 1
	*(*int32)(unsafe.Add(a, uint32(n3))) = n4
	if n4 != 0 {
		goto as
	}
	xA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	n5 = xA - 4
	if n5 == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, n5)
	a = m.M
	b = m.StepsLeft
as:
	if d3 != 0 {
		goto g1
	}
	xB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < xB {
		T = e
		goto b
	}
	aT = e
	goto d
ge:
	w2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hi = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if hi < 0 {
		goto g2
	}
	a5 = hi >> 5
g3:
	if uint32(a5) <= uint32(j) {
		goto bL
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if hi&2 != 0 {
		goto g4
	}
	bE = w3
g5:
	nn = bE + j<<1
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(nn))))
	if w4 != 64 {
		goto bL
	}
	if f <= 0 {
		goto g6
	}
	np = 0
	nq = a5 - j
	if uint32(nq) <= uint32(a5) {
		goto g7
	}
	dZ = np
g8:
	hj = nn
	ck = np
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck == dZ {
		an = dZ
		hk = j + dZ
		goto bM
	}
	w5 = int32(*(*uint16)(unsafe.Add(a, uint32(hj))))
	if w5 != 64 {
		goto ha
	}
	nr = ck + 1
	if f != nr {
		hj = hj + 2
		ck = nr
		goto g9
	}
	d4 = f
	d5 = f
	goto ap
gd:
	wT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g8 = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if g8 < 0 {
		goto hb
	}
	g9 = g8 >> 5
hc:
	if uint32(g9) <= uint32(j) {
		goto J
	}
	wU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if g8&2 != 0 {
		goto hd
	}
	ha = wU
he:
	nf = j << 1
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(ha+nf))))
	if wV&65534 != 42 {
		goto J
	}
	ng = 3
	u2 = 65810
	if f < 2 {
		hd = ng
		kA = u2
		goto bN
	}
	hb = 1
	hc = ha + nf + 2
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hb == g9-j {
		goto J
	}
	wW = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	if wW != 101 {
		goto J
	}
	nh = hb + 1
	if f != nh {
		hb = nh
		hc = hc + 2
		goto hf
	}
	if 1000 < f {
		hd = ng
		kA = u2
		goto bN
	}
	Dt = int64(*(*uint16)(unsafe.Add(a, uint32(c)+328)))
	Du = int64(*(*uint32)(unsafe.Add(a, uint32(c)+332)))
	hd = 0
	kA = Dt | (base.I64_extend_i32_u(f<<16-65536) | Du<<32)
bN:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = kA
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = hd
	aq = 1
	ar = e
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
gn:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = g7
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = aN
	*(*uint16)(unsafe.Add(a, uint32(c)+720)) = uint16(g7)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = g7
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if nc&17 != 0 {
		goto hg
	}
	if nc&2 != 0 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	nd = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ne = nd + j<<1
	if nd != 0 {
		eg = ne
		goto bB
	}
	wS = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(wS)
	eh = ne
	goto E
gm:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = g6
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = aN
	*(*uint16)(unsafe.Add(a, uint32(c)+720)) = uint16(g6)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = g6
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if m9&17 != 0 {
		goto hi
	}
	if m9&2 != 0 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	na = *(*int32)(unsafe.Add(a, uint32(y)+16))
	nb = na + j<<1
	if na != 0 {
		es = nb
		goto bn
	}
	wQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(wQ)
	et = nb
	goto D
gl:
	mP = 0
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	gY = mQ & 2
	bT = y + 6
	wH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	mR = base.I32_extend16_s(mQ)
	if mR < mP {
		goto hk
	}
	dS = mR >> 5
hl:
	if uint32(j) < uint32(dS) {
		goto hm
	}
	a4 = mP
hn:
	mT = 0
	dT = mT - a4
	if a4|base.B2i32(f <= a4) == mT {
		goto ho
	}
	mY = a4 ^ 1
	if f <= a4 {
		g2 = dT
		m5 = mY
		goto bO
	}
	dV = dT
	bU = a4
	dW = mY
bP:
	if f <= bU {
		g2 = dV
		m5 = dW
		goto bO
	}
	mZ = f - bU
	m0 = j + bU
	ci = 0
	g0 = m0 << 1
	g1 = bU
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dS) <= uint32(ci+m0) {
		bV = ci
		dX = g1
		goto bQ
	}
	wM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if gY != 0 {
		goto hq
	}
	m1 = wM
hr:
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(m1+g0))))
	if wN != 48 {
		goto hs
	}
	m2 = 1
	m3 = ci + m2
	if mZ != m3 {
		ci = m3
		g0 = g0 + 2
		g1 = g1 + m2
		goto hp
	}
	bV = mZ
	dX = f
bQ:
	if dW&1 == 0 {
		goto ht
	}
	if dX < f {
		aT = bT
		goto d
	}
	m4 = bV + dV
	if m4 == -1 {
		c3 = bV
		goto at
	}
	if uint32(bV) <= 999 {
		dY = bV
		c2 = m4
		goto au
	}
	g4 = 65810
	g5 = 1
bR:
	*(*uint8)(unsafe.Add(a, uint32(c)+428)) = uint8(g5)
	m6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(m6)
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = g4
	aq = m6
	ar = bT
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
gf:
	m.StepsLeft = b - 1
	Fn9838(m, c+560, aI, i)
	a = m.M
	b = m.StepsLeft
	aq = 3
	ar = e
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
gj:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = gX
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = aN
	*(*uint16)(unsafe.Add(a, uint32(c)+720)) = uint16(gX)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = gX
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if mM&17 != 0 {
		goto hu
	}
	if mM&2 != 0 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	mN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	mO = mN + j<<1
	if mN != 0 {
		eC = mO
		goto bg
	}
	wG = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(wG)
	eD = mO
	goto C
gi:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = gW
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = aN
	*(*uint16)(unsafe.Add(a, uint32(c)+720)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = gW
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if mJ&17 != 0 {
		goto hw
	}
	if mJ&2 != 0 {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	mK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	mL = mK + j<<1
	if mK != 0 {
		eY = mL
		goto a8
	}
	wE = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(wE)
	eZ = mL
	goto B
gh:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25879776
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = mB
	m.StepsLeft = b - 1
	dR = Fn9504(m, c+88, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9854(m, c+560, c+320, i)
	a = m.M
	b = m.StepsLeft
	wx = *(*int32)(unsafe.Add(a, uint32(i)))
	if wx <= mB {
		goto hy
	}
hz:
	*(*int32)(unsafe.Add(a, uint32(dR))) = 25879776
	a3 = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if a3 != 0 {
		goto hA
	}
hB:
	T = e
	goto b
gg:
	m.StepsLeft = b - 1
	Fn9854(m, c+560, c+320, i)
	a = m.M
	b = m.StepsLeft
	T = e
	goto b
gk:
	if f != 3 {
		aT = e
		goto d
	}
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if mx&17 != 0 {
		goto hC
	}
	if mx&2 != 0 {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	my = *(*int32)(unsafe.Add(a, uint32(y)+16))
	mz = my + j<<1
	if my != 0 {
		i9 = mz
		goto a1
	}
	mA = mz
hE:
	ww = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(ww)
	e8 = mA
	goto a0
hF:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = -1
	wv = base.B2i32(uint32(aK) < 1000)
	if uint32(aK) < 1000 {
		goto hG
	}
	mv = 65810
hH:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = mv
	if uint32(aK) < 1000 {
		goto hI
	}
	mw = 9
hJ:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = mw
	bn = bB
	bo = 2
	goto e
gp:
	af = vC
	goto gq
gv:
	if s != 0 {
		goto z
	}
	if f < 2 {
		jk = 1
		goto aS
	}
	lG = af - j
	lH = 1
	dO = lH
	gx = aJ + j<<(uint(lH)%32) + 2
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO != lG {
		goto hL
	}
	lI = lG
hM:
	jk = lI - 1
	goto aS
gx:
	if l|base.B2i32(f == 1) != 0 {
		goto f
	}
	gs = 1
	uV = 1
	lu = j + gs
	if uint32(af) <= uint32(lu) {
		bR = gs
		kx = uV
		goto bS
	}
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+lu<<1))))
	if vM != 69 {
		bR = gs
		kx = uV
		goto bS
	}
	lv = 2
	if f == lv {
		goto f
	}
	bR = lv
	kx = 3
bS:
	uW = 0
	lw = j + bR
	if uint32(af) <= uint32(lw) {
		cY = bR
		ky = uW
		goto bT
	}
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+lw<<1))))
	if vN != 43 {
		cY = bR
		ky = uW
		goto bT
	}
	lx = bR + 1
	if f == lx {
		goto f
	}
	ly = lx + j
	if uint32(af) <= uint32(ly) {
		goto f
	}
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+ly<<1))))
	if lz == 33 {
		goto hN
	}
	if lz != 63 {
		goto f
	}
	uX = 21474836480
hO:
	lA = bR + 2
	if f == lA {
		goto f
	}
	cY = lA
	ky = uX
bT:
	lB = 3
	uY = 65810
	if f <= cY {
		gw = lB
		kz = uY
		goto bU
	}
	lC = j + cY
	gt = f - cY
	gu = aJ + lC<<1
	gv = lC
	lD = gt
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af) <= uint32(gv) {
		goto f
	}
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(gu))))
	if vO != 48 {
		goto f
	}
	lE = 1
	lF = lD - lE
	if lF != 0 {
		gu = gu + 2
		gv = gv + lE
		lD = lF
		goto hP
	}
	if 998 < uint32(gt-1) {
		gw = lB
		kz = uY
		goto bU
	}
	gw = 0
	kz = base.I64_extend_i32_u(gt<<16) | (ky&30064771072 | kx)
bU:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = kz
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = gw
	goto aQ
gw:
	if k != 0 {
		goto x
	}
	if f <= 0 {
		goto hQ
	}
	lo = 0
	lp = af - j
	if uint32(lp) <= uint32(af) {
		goto hR
	}
	dN = lo
hS:
	gp = lb
	cW = lo
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN == cW {
		ag = dN
		gq = j + dN
		goto bV
	}
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
	if vH != 64 {
		goto hU
	}
	lq = cW + 1
	if f != lq {
		gp = gp + 2
		cW = lq
		goto hT
	}
	dn = f
	do = f
	goto Y
gu:
	if k != 0 {
		goto x
	}
	gl = 0
	if f < 2 {
		ch = gl
		bQ = gl
		cV = e
		goto K
	}
	dL = f - 1
	lc = af + (j ^ -1)
	aK = gl
	gm = la + aJ + 2
	ld = e
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == lc {
		goto hW
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(gm))))
	if bB != 48 {
		goto hX
	}
	le = aK + 1
	if dL != le {
		aK = le
		gm = gm + 2
		ld = bB
		goto hV
	}
	ch = dL
	bQ = dL
	cV = bB
K:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = -1
	li = base.B2i32(bQ < ch) | base.B2i32(999 < bQ)
	if li != 0 {
		goto hY
	}
	lj = ch&65535 | bQ<<16
hZ:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = lj
	if li != 0 {
		goto h0
	}
	lk = 2
h1:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = lk
	bn = cV
	bo = 2
	goto e
gs:
	aJ = y + 6
	goto gt
h2:
	if aK != 0 {
		goto hF
	}
	uU = 0
	*(*int64)(unsafe.Add(a, uint32(bz)+5)) = uU
	*(*int64)(unsafe.Add(a, uint32(bz))) = uU
	Dm = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(aX))) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = Dn
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	*(*uint8)(unsafe.Add(a, uint32(aX)+16)) = uint8(vG)
	lm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = lm
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	A = 2
	B = bB
	C = r
	D = s
	E = t
	F = lm
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	bn = ll
	bo = 2
	goto e
h3:
	if f <= aK+2 {
		goto h2
	}
	ll = bB
	goto bW
bX:
	if f <= cT {
		goto h4
	}
	dM = cT - f
	lg = j + cT
	cU = 0
	gn = aJ + lg<<1
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af) <= uint32(cU+lg) {
		goto bY
	}
	vF = int32(*(*uint16)(unsafe.Add(a, uint32(gn))))
	if vF != 35 {
		goto bY
	}
	lh = cU + 1
	if dM+lh != 0 {
		cU = lh
		gn = gn + 2
		goto h5
	}
	ch = cg
	bQ = dL
	cV = dM
	goto K
hX:
	if bB&65534 == 42 {
		goto h3
	}
	cg = aK
	cT = aK + 1
	lf = bB
	goto bX
hW:
	cg = lc
	cT = af - j
	lf = ld
	goto bX
h4:
	ch = cg
	bQ = cg
	cV = lf
	goto K
h6:
	if cU+cT < f {
		ll = dM
		goto bW
	}
	ch = cg
	bQ = cg + cU
	cV = dM
	goto K
bY:
	goto h6
hY:
	lj = 65810
	goto hZ
h0:
	lk = 9
	goto h1
hQ:
	ln = 0
	dm = ln
	fa = ln
	goto y
hR:
	dN = lp
	goto hS
h7:
	if ag+1 < f {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = 0
	vK = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+374)) = uint16(vK)
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(ag)
	vL = base.B2i32(uint32(ag-1) < 999)
	if uint32(ag-1) < 999 {
		goto h8
	}
	ls = 65810
h9:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = ls
	if uint32(ag-1) < 999 {
		goto ia
	}
	lt = 9
ib:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = lt
	bn = e
	bo = 3
	goto e
bV:
	if uint32(gq) < uint32(af) {
		goto ic
	}
id:
	if f <= ag {
		goto ie
	}
	cX = ag
	gr = aJ + (j+ag)<<1
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af) <= uint32(cX+j) {
		dm = cX
		fa = ag
		goto y
	}
	vJ = int32(*(*uint16)(unsafe.Add(a, uint32(gr))))
	if vJ != 35 {
		dm = cX
		fa = ag
		goto y
	}
	lr = cX + 1
	if f != lr {
		cX = lr
		gr = gr + 2
		goto ig
	}
	dn = f
	do = ag
	goto Y
hU:
	ag = cW
	gq = cW + j
	goto bV
ic:
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+gq<<1))))
	if vI&65534 == 42 {
		goto h7
	}
	goto id
ie:
	dm = ag
	fa = ag
	goto y
h8:
	ls = -1
	goto h9
ia:
	lt = 3
	goto ib
hN:
	uX = 4294967296
	goto hO
ih:
	e9 = f
	goto aR
ii:
	lJ = dO + 1
	if f != lJ {
		dO = lJ
		gx = gx + 2
		goto hK
	}
	goto ih
hL:
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(gx))))
	if vP == 48 {
		goto ii
	}
	lI = dO
	goto hM
gy:
	dP = bS & 32767
	if uint32(dP) < 16384 {
		U = dP
		goto q
	}
	if dP == 32767 {
		vS = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+4)))
		vT = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+2)))
		U = vS | vT<<16
		goto q
	}
	vR = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+2)))
	U = vR | dP<<16 - 1073741824
	goto q
gz:
	U = int32(uint32(bS)>>6) - 1
	goto q
gA:
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+2)))
	U = vU | bS<<10&33488896 - 16842752
	goto q
gU:
	if u != 0 {
		goto aT
	}
	A = 12
	B = e
	C = r
	D = s
	E = t
	F = k
	G = 1
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gT:
	if n != 0 {
		goto aX
	}
	A = 11
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = 1
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gS:
	if s != 0 {
		goto z
	}
	A = 10
	B = e
	C = r
	D = 1
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	A = 0
	B = e
	C = gR
	D = s
	E = 1
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gR:
	if r != 0 {
		goto A
	}
	mu = 1
	if t != 0 {
		gR = mu
		goto av
	}
	A = 9
	B = e
	C = mu
	D = s
	E = 1
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gQ:
	if x == 0 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = 1
	N = o
	O = p
	P = q
	goto a
gP:
	if r != 0 {
		goto A
	}
	mt = 1
	if t != 0 {
		gR = mt
		goto av
	}
	A = 7
	B = e
	C = mt
	D = s
	E = 1
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gO:
	if t != 0 {
		gR = r
		goto av
	}
	A = 6
	B = e
	C = r
	D = s
	E = 1
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gN:
	if r != 0 {
		goto A
	}
	A = 5
	B = e
	C = 1
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gM:
	if k != 0 {
		goto x
	}
	bn = e
	bo = 4
	goto e
gL:
	if w != 0 {
		goto ik
	}
	mq = 1
	if U == 48 {
		goto il
	}
	mr = 2
im:
	if U != 47 {
		goto in
	}
	ms = 0
io:
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = ms
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = mq
	L = x
	N = o
	O = p
	P = q
	goto a
gK:
	if q != 0 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = U - 38
	goto aZ
gJ:
	if p != 0 {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = U - 31
	goto aY
gI:
	if n != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	wr = Fn9916(m, 8469585, i)
	a = m.M
	b = m.StepsLeft
	ws = *(*int32)(unsafe.Add(a, uint32(c)+432))
	switch ws - 1 {
	case 0, 1:
		goto ir
	default:
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = wr
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 2
	goto aW
gH:
	if v != 0 {
		goto is
	}
	mm = U - 25
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = mm
	mn = 1
	mo = mm << (uint(mn) % 32)
	wq = int32(*(*uint16)(unsafe.Add(a, uint32(mo)+uint32(_consts[13]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+400)) = uint16(wq)
	mp = int32(*(*uint16)(unsafe.Add(a, uint32(mo)+uint32(_consts[14]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+398)) = uint16(mp)
	*(*uint16)(unsafe.Add(a, uint32(c)+396)) = uint16(mp)
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = mn
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gG:
	if s != 0 {
		goto z
	}
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+428)) = uint8(dQ)
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = dQ
	A = dQ
	B = e
	C = r
	D = 1
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gF:
	if o != 0 {
		goto it
	}
	wp = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = wp
	goto aV
gE:
	if k != 0 {
		goto x
	}
	X = c + 88
	switch U - 9 {
	case 0:
		goto iu
	case 1:
		goto iv
	case 2:
		goto iw
	case 3:
		goto ix
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	if u != 0 {
		goto aT
	}
	if r != 0 {
		goto iy
	}
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = gH
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 2
	ah = c + 88
	v8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = v8
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cZ == gH {
		goto b0
	}
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+8)))
	if v9 == 0 {
		goto b1
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if l4 == 25542640 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn1062(m, l4)
	a = m.M
	b = m.StepsLeft
b1:
	if cZ == 25542640 {
		goto b0
	}
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
b0:
	wa = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = wa
	wb = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = wb
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if c0 == 0 {
		goto b2
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+8)))
	if wc == 0 {
		goto b3
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if l5 == 25542640 {
		goto b3
	}
	m.StepsLeft = b - 1
	Fn1062(m, l5)
	a = m.M
	b = m.StepsLeft
b3:
	if c0 == 25542640 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
b2:
	wd = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+98)) = uint8(wd)
	we = 10
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(we)
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25879776
	if Q != ah {
		goto iz
	}
iA:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 25879776
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if a2 != 0 {
		goto iB
	}
iC:
	sh = gH
	goto aU
gC:
	if r != 0 {
		goto A
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = gy
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25879776
	lL = U - 5
	vY = int32(base.Ui32(int32(197393)) >> (uint(lL<<3&16777208) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+98)) = uint8(vY)
	Dp = int64(base.Ui64(int64(47245295616)) >> (uint(base.I64_extend_i32_u(lL)<<4) % 64))
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(Dp)
	bD = c + 88
	if Q != bD {
		goto iD
	}
iE:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 25879776
	a0 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if a0 != 0 {
		goto iF
	}
iG:
	A = gy
	B = e
	C = 1
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
gB:
	if l != 0 {
		goto f
	}
	Do = *(*int64)(unsafe.Add(a, uint32(U<<3)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = Do
	lK = 2
	vX = *(*int32)(unsafe.Add(a, uint32(U<<(uint(lK)%32))+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = vX
	A = base.B2i32(U&-2 == lK)
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = 1
	I = n
	J = v
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
iD:
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aZ == 0 {
		goto b4
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	lM = 0
	if base.B2i32(gz == lM)|base.B2i32(gz == 25542640) == lM {
		goto iH
	}
iI:
	lN = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if 0 < lN {
		goto iJ
	}
iK:
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if v1 == 0 {
		goto b5
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if lS == 25542640 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn1062(m, lS)
	a = m.M
	b = m.StepsLeft
b5:
	if aZ == 25542640 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
b4:
	v2 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = v2
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 0
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+10)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+10)) = uint8(v3)
	v4 = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+8)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(v4)
	goto iE
iH:
	m.StepsLeft = b - 1
	Fn1062(m, gz)
	a = m.M
	b = m.StepsLeft
	goto iI
iJ:
	gA = 0
	lO = lN
	lP = gy
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(vZ+gA)))
	lQ = 0
	if base.B2i32(gB == lQ)|base.B2i32(gB == 25542640) == lQ {
		goto iM
	}
	gC = lO
iN:
	lR = lP + 1
	if lR < gC {
		gA = gA + 4
		lO = gC
		lP = lR
		goto iL
	}
	goto iK
iM:
	m.StepsLeft = b - 1
	Fn1062(m, gB)
	a = m.M
	b = m.StepsLeft
	v0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gC = v0
	goto iN
iF:
	gD = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	lT = 0
	if base.B2i32(gD == lT)|base.B2i32(gD == 25542640) == lT {
		goto iO
	}
iP:
	lU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if 0 < lU {
		goto iQ
	}
iR:
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if v7 == 0 {
		goto b6
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if lZ == 25542640 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn1062(m, lZ)
	a = m.M
	b = m.StepsLeft
b6:
	if a0 != 25542640 {
		goto iS
	}
iT:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 0
	goto iG
iO:
	m.StepsLeft = b - 1
	Fn1062(m, gD)
	a = m.M
	b = m.StepsLeft
	goto iP
iQ:
	gE = 0
	lV = lU
	lW = 0
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(v5+gE)))
	lX = 0
	if base.B2i32(gF == lX)|base.B2i32(gF == 25542640) == lX {
		goto iV
	}
	gG = lV
iW:
	lY = lW + 1
	if lY < gG {
		gE = gE + 4
		lV = gG
		lW = lY
		goto iU
	}
	goto iR
iV:
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
	v6 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gG = v6
	goto iW
iS:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto iT
iy:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	sh = 0
	goto aU
iz:
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if a1 == 0 {
		goto b7
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	l7 = 0
	if base.B2i32(gI == l7)|base.B2i32(gI == 25542640) == l7 {
		goto iX
	}
iY:
	l8 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if 0 < l8 {
		goto iZ
	}
i0:
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	if wh == 0 {
		goto b8
	}
	md = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if md == 25542640 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn1062(m, md)
	a = m.M
	b = m.StepsLeft
b8:
	if a1 == 25542640 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
b7:
	wi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = wi
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+10)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+10)) = uint8(wj)
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+8)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(wk)
	goto iA
iX:
	m.StepsLeft = b - 1
	Fn1062(m, gI)
	a = m.M
	b = m.StepsLeft
	goto iY
iZ:
	gJ = 0
	l9 = l8
	ma = l6
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wf = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(wf+gJ)))
	mb = 0
	if base.B2i32(gK == mb)|base.B2i32(gK == 25542640) == mb {
		goto i2
	}
	gL = l9
i3:
	mc = ma + 1
	if mc < gL {
		gJ = gJ + 4
		l9 = gL
		ma = mc
		goto i1
	}
	goto i0
i2:
	m.StepsLeft = b - 1
	Fn1062(m, gK)
	a = m.M
	b = m.StepsLeft
	wg = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gL = wg
	goto i3
iB:
	gM = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	me = 0
	if base.B2i32(gM == me)|base.B2i32(gM == 25542640) == me {
		goto i4
	}
i5:
	mf = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if 0 < mf {
		goto i6
	}
i7:
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	if wn == 0 {
		goto b9
	}
	mk = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if mk == 25542640 {
		goto b9
	}
	m.StepsLeft = b - 1
	Fn1062(m, mk)
	a = m.M
	b = m.StepsLeft
b9:
	if a2 != 25542640 {
		goto i8
	}
i9:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	goto iC
i4:
	m.StepsLeft = b - 1
	Fn1062(m, gM)
	a = m.M
	b = m.StepsLeft
	goto i5
i6:
	gN = 0
	mg = mf
	mh = 0
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(wl+gN)))
	mi = 0
	if base.B2i32(gO == mi)|base.B2i32(gO == 25542640) == mi {
		goto jb
	}
	gP = mg
jc:
	mj = mh + 1
	if mj < gP {
		gN = gN + 4
		mg = gP
		mh = mj
		goto ja
	}
	goto i7
jb:
	m.StepsLeft = b - 1
	Fn1062(m, gO)
	a = m.M
	b = m.StepsLeft
	wm = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	gP = wm
	goto jc
i8:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto i9
L:
	wo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = wo
	Dq = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(aI))) = Ds
	if U == 9 {
		goto jd
	}
	ml = 3
je:
	bn = e
	bo = ml
	goto e
iu:
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(X))) = 2
	goto L
ix:
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(X)+12)) = u1
	*(*int64)(unsafe.Add(a, uint32(X)+20)) = u1
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = 8
	goto L
iw:
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(X)+12)) = u0
	*(*int64)(unsafe.Add(a, uint32(X)+20)) = u0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = 8
	goto L
iv:
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = uZ
	*(*int64)(unsafe.Add(a, uint32(X)+13)) = uZ
	goto L
jd:
	ml = 2
	goto je
it:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	goto aV
is:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = 1
	K = w
	L = x
	N = o
	O = p
	P = q
	goto a
ir:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+436))
	if gQ == 0 {
		goto bZ
	}
	wt = *(*int32)(unsafe.Add(a, uint32(gQ)))
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+4))
	m.StepsLeft = b - 1
	m.T0[wu].(func(*base.Module, int32))(m, gQ)
	a = m.M
	b = m.StepsLeft
	goto bZ
iq:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	goto aY
ip:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	goto aZ
ik:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	A = 0
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = 1
	L = x
	N = o
	O = p
	P = q
	goto a
il:
	mr = mq
	goto im
in:
	ms = mr
	goto io
ij:
	A = 8
	B = e
	C = r
	D = s
	E = t
	F = k
	G = u
	H = l
	I = n
	J = v
	K = w
	L = 1
	N = o
	O = p
	P = q
	goto a
hG:
	mv = aK | -65536
	goto hH
hI:
	mw = 2
	goto hJ
hC:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	mA = j << 1
	goto hE
hD:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	i9 = y + j<<1 + 6
	goto a1
hy:
	m.StepsLeft = b - 1
	wy = Fn9504(m, aY, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	wz = Fn9504(m, Q, dR)
	a = m.M
	b = m.StepsLeft
	goto hz
hA:
	gS = *(*int32)(unsafe.Add(a, uint32(a3)+52))
	mC = 0
	if base.B2i32(gS == mC)|base.B2i32(gS == 25542640) == mC {
		goto jf
	}
jg:
	mD = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if 0 < mD {
		goto jh
	}
ji:
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if wC == 0 {
		goto ca
	}
	mI = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if mI == 25542640 {
		goto ca
	}
	m.StepsLeft = b - 1
	Fn1062(m, mI)
	a = m.M
	b = m.StepsLeft
ca:
	if a3 != 25542640 {
		goto jj
	}
jk:
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = 0
	goto hB
jf:
	m.StepsLeft = b - 1
	Fn1062(m, gS)
	a = m.M
	b = m.StepsLeft
	goto jg
jh:
	gT = 0
	mE = mD
	mF = 0
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wA = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(wA+gT)))
	mG = 0
	if base.B2i32(gU == mG)|base.B2i32(gU == 25542640) == mG {
		goto jm
	}
	gV = mE
jn:
	mH = mF + 1
	if mH < gV {
		gT = gT + 4
		mE = gV
		mF = mH
		goto jl
	}
	goto ji
jm:
	m.StepsLeft = b - 1
	Fn1062(m, gU)
	a = m.M
	b = m.StepsLeft
	wB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gV = wB
	goto jn
jj:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto jk
hw:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	wD = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(wD)
	eZ = j << 1
	goto B
hx:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	eY = y + j<<1 + 6
	goto a8
hu:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	wF = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(wF)
	eD = j << 1
	goto C
hv:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	eC = y + j<<1 + 6
	goto bg
hk:
	dS = wH
	goto hl
hm:
	wI = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if gY != 0 {
		goto jo
	}
	mS = wI
jp:
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+mS))))
	a4 = base.B2i32(wJ&65534 == 42)
	goto hn
jo:
	mS = bT
	goto jp
at:
	m7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(m7)
	wO = base.B2i32(999 < uint32(c3))
	*(*uint8)(unsafe.Add(a, uint32(c)+428)) = uint8(wO)
	if 999 < uint32(c3) {
		goto jq
	}
	m8 = c3 | -65536
jr:
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = m8
	aq = m7
	ar = bT
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
ht:
	if dX < f {
		aT = bT
		goto d
	}
	c3 = bV
	goto at
au:
	if base.B2i32(c2 < dY)|base.B2i32(999 < uint32(c2)) != 0 {
		g4 = 65810
		g5 = 1
		goto bR
	}
	g4 = c2<<16 | dY
	g5 = 0
	goto bR
bO:
	g3 = 0
	if base.B2i32(m5&1 == g3)|base.B2i32(g2 == -1) != 0 {
		c3 = g3
		goto at
	}
	dY = g3
	c2 = g2
	goto au
ho:
	dU = dT
	c1 = a4
	gZ = (j + a4) << 1
js:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = 1
	if uint32(dS) <= uint32(j+c1) {
		dV = dU
		bU = c1
		dW = mU
		goto bP
	}
	wK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if gY != 0 {
		goto jt
	}
	mV = wK
ju:
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(mV+gZ))))
	if wL != 35 {
		dV = dU
		bU = c1
		dW = mU
		goto bP
	}
	mW = 1
	mX = c1 + mW
	if f != mX {
		dU = dU + mW
		c1 = mX
		gZ = gZ + 2
		goto js
	}
	dY = 0
	c2 = dT + f
	goto au
jt:
	mV = bT
	goto ju
hs:
	bV = ci
	dX = ci + bU
	goto bQ
hq:
	m1 = bT
	goto hr
jq:
	m8 = 65810
	goto jr
hi:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	wP = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(wP)
	et = j << 1
	goto D
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	es = y + j<<1 + 6
	goto bn
hg:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	wR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(wR)
	eh = j << 1
	goto E
hh:
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 25837860
	eg = y + j<<1 + 6
	goto bB
J:
	ni = 0
	wX = *(*int32)(unsafe.Add(a, uint32(i)))
	if ni < wX {
		aq = ni
		ar = e
		as = r
		at = s
		au = t
		av = k
		aw = u
		ax = l
		ay = n
		az = v
		aA = w
		aB = x
		aC = o
		aD = p
		aE = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 0
	he = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = he
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = he
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(c)+560))
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(hf)+4)))
	if hg&17 != 0 {
		goto jv
	}
	if hg&2 != 0 {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	hh = *(*int32)(unsafe.Add(a, uint32(hf)+16))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+564))
	nl = hh + nk<<1
	if hh == 0 {
		oj = hh
		ok = nl
		goto bF
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(c)+568))
	cj = w0 - nk
	c4 = nl
jx:
	if cj < 0 {
		goto jy
	}
	if uint32(cj) <= 1023 {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cj
	nm = 65512
jA:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c4
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(nm)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cj
	hI = c4
	hJ = c4
	goto am
hb:
	g9 = wT
	goto hc
hd:
	ha = y + 6
	goto he
jv:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	wY = *(*int32)(unsafe.Add(a, uint32(c)+564))
	oj = hg
	ok = wY << 1
	goto bF
jw:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+568))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+564))
	cj = wZ - nj
	c4 = hf + nj<<1 + 6
	goto jx
jy:
	w1 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(w1)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	hI = 0
	hJ = c4
	goto am
jz:
	nm = cj<<5 | 8
	goto jA
bL:
	nI = 0
	xn = *(*int32)(unsafe.Add(a, uint32(i)))
	if nI < xn {
		aq = nI
		ar = e
		as = r
		at = s
		au = t
		av = k
		aw = u
		ax = l
		ay = n
		az = v
		aA = w
		aB = x
		aC = o
		aD = p
		aE = q
		goto c
	}
	goto bI
g2:
	a5 = w2
	goto g3
g4:
	bE = y + 6
	goto g5
g6:
	no = 0
	aL = no
	bF = no
	goto I
g7:
	dZ = nq
	goto g8
jB:
	if an+1 < f {
		aT = e
		goto d
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if w8 == 9 {
		goto jC
	}
	if 998 < uint32(an-1) {
		goto jD
	}
	xi = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(xi)
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(xj)
	nt = 1
	xk = *(*int32)(unsafe.Add(a, uint32(c)+368))
	nu = 0
	nv = 4
	nw = nu
	nx = nt
	ny = xk
	nz = nt
	nA = nu
jE:
	nB = nv
	nC = nw
	nD = nx
	nE = an
	nF = ny
	nG = nz
	hm = e
	nH = nA
jF:
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(xl)
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+90)))
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(xm)
	*(*uint8)(unsafe.Add(a, uint32(c)+380)) = uint8(nD)
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = nC
	*(*uint16)(unsafe.Add(a, uint32(c)+374)) = uint16(nE)
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(nG)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = nF
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = hm
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = nB
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = nH
	aq = 3
	ar = hm
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
bM:
	if uint32(hk) < uint32(a5) {
		goto jG
	}
jH:
	if f <= an {
		goto jI
	}
	c5 = an
	hl = bE + (j+an)<<1
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) <= uint32(c5+j) {
		aL = c5
		bF = an
		goto I
	}
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(hl))))
	if w7 != 35 {
		aL = c5
		bF = an
		goto I
	}
	ns = c5 + 1
	if f != ns {
		c5 = ns
		hl = hl + 2
		goto jJ
	}
	d4 = f
	d5 = an
	goto ap
ha:
	an = ck
	hk = j + ck
	goto bM
jG:
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(bE+hk<<1))))
	if w6&65534 == 42 {
		goto jB
	}
	goto jH
jI:
	aL = an
	bF = an
	goto I
jC:
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(w9)
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(xa)
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+380)))
	xc = *(*int32)(unsafe.Add(a, uint32(c)+376))
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+374)))
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+372)))
	xf = *(*int32)(unsafe.Add(a, uint32(c)+368))
	xg = *(*int32)(unsafe.Add(a, uint32(c)+364))
	xh = *(*int32)(unsafe.Add(a, uint32(c)+384))
	nB = 9
	nC = xc
	nD = xb
	nE = xd
	nF = xf
	nG = xe
	hm = xg
	nH = xh
	goto jF
jD:
	nv = 9
	nw = a5
	nx = ck
	ny = 65810
	nz = bE
	nA = 0
	goto jE
cb:
	nS = 0
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(c6)+4)))
	if nT&1 != 0 {
		d1 = c7
		d2 = c8
		d3 = nS
		goto ar
	}
	xu = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	hq = base.I32_extend16_s(nT)
	if hq < 0 {
		goto jK
	}
	nU = hq >> 5
jL:
	if hp != nU {
		d1 = c7
		d2 = c8
		d3 = nS
		goto ar
	}
	if c8&2 != 0 {
		goto jM
	}
	nV = c7
jN:
	xv = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	if hq&2 != 0 {
		goto jO
	}
	nW = xv
jP:
	nX = hp << 1
	hr = 0
	if nX == hr {
		hv = hr
		goto cc
	}
	hs = nV
	ht = nW
	nY = nX
jQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	if nZ == n0 {
		goto jR
	}
	hv = nZ - n0
cc:
	d1 = c7
	d2 = c8
	d3 = base.B2i32(hv == 0)
	goto ar
gV:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cl
	nM = 2
	*(*uint16)(unsafe.Add(a, uint32(Z)+20)) = uint16(nM)
	c7 = Z + 4
	c8 = nM
	hp = 0
	goto cb
gZ:
	nQ = base.I32_extend16_s(cn)
	if nQ < 0 {
		goto jS
	}
	nR = nQ >> 5
jT:
	c7 = cl
	c8 = cn
	hp = nR
	goto cb
gW:
	nN = 1
	*(*uint16)(unsafe.Add(a, uint32(Z)+20)) = uint16(nN)
	*(*int64)(unsafe.Add(a, uint32(Z)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cl
	nO = 0
	nP = nN
	goto g0
gX:
	cn = cm<<5 | 8
	goto gY
jS:
	nR = cm
	goto jT
jK:
	nU = xu
	goto jL
jM:
	nV = Z + 22
	goto jN
jO:
	nW = c + 94
	goto jP
jR:
	hu = 1
	n1 = nY - hu
	if n1 != 0 {
		hs = hs + hu
		ht = ht + hu
		nY = n1
		goto jQ
	}
	hv = hr
	goto cc
g1:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 1
	T = e
	goto b
gb:
	xO = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(xO)
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(xP)
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+384))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+380)))
	xS = *(*int32)(unsafe.Add(a, uint32(c)+376))
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+374)))
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+372)))
	xV = *(*int32)(unsafe.Add(a, uint32(c)+368))
	xW = *(*int32)(unsafe.Add(a, uint32(c)+364))
	hB = xT
	hC = 9
	hD = xQ
	hE = xS
	hF = xU
	hG = xV
	hH = xR
	d6 = xW
	goto ao
f9:
	n7 = a5
	n8 = d5
	n9 = 65810
	oa = bE
	ob = 9
	goto ga
fW:
	om = bA
	goto fX
fY:
	on = 0
	goto fZ
g:
	dc = a6
	goto H
bC:
	ot = 0
	ou = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ou == ot {
		dc = ot
		goto H
	}
	yc = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	co = ou
	aR = yc
	d7 = oo
	bW = hK
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= bW {
		goto jV
	}
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	if oC != 0 {
		goto jW
	}
	hS = co
	hT = aR
jX:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = hS
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = hT
	oJ = 1
	if 0 <= hT {
		a6 = oJ
		goto g
	}
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(hS))))
	if uint32(oK) < 64 {
		a6 = oJ
		goto g
	}
	h3 = oK
	goto bD
f0:
	ya = int32(*(*uint16)(unsafe.Add(a, uint32(oo))))
	if ya == 0 {
		goto f1
	}
	goto bC
jY:
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = pd
	a6 = pd
	goto g
r:
	goto jY
cd:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = oP
	hU = oL
	c9 = oM
	cp = oN
	da = oO
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(hU))))
	oR = oQ & 63
	aS = oQ
	bG = hU + 2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) <= 47 {
		goto j0
	}
	if uint32(aS) <= 63 {
		goto j1
	}
	if 32768 <= uint32(aS) {
		goto r
	}
	if uint32(aS) < 16448 {
		aS = oR
		goto ce
	}
	if uint32(aS) <= 32703 {
		goto j2
	}
	pc = bG + 4
j3:
	aS = oR
	bG = pc
	goto ce
j4:
	oL = d8
	oM = d9 + 2
	oN = 0 - hM
	oO = ox
	oP = ow
	goto cd
jV:
	if bW != 0 {
		goto j5
	}
	hO = co
	hP = aR
j6:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = hO
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = hP
	oA = 1
	if 0 <= hP {
		a6 = oA
		goto g
	}
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(hO))))
	if uint32(oB) < 64 {
		a6 = oA
		goto g
	}
	h3 = oB
	goto bD
j5:
	ov = -1
	if ov <= aR {
		goto j7
	}
	ow = aR
j8:
	d8 = co
	hL = aR
	d9 = d7
	hM = 1 - bW
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	if hL < 0 {
		goto j4
	}
	yd = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	if ox != yd {
		goto r
	}
	oy = 2
	hN = 1
	oz = hM + hN
	if oz != hN {
		d8 = d8 + oy
		hL = hL - hN
		d9 = d9 + oy
		hM = oz
		goto j9
	}
	hO = co + bW<<1
	hP = aR - bW
	goto j6
j7:
	ow = ov
	goto j8
jW:
	oD = -1
	if oD <= aR {
		goto ka
	}
	oE = aR
kb:
	ea = co
	hQ = aR
	eb = d7 + 2
	hR = oC
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hQ < 0 {
		goto kd
	}
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	if hR != ye {
		goto r
	}
	oF = hQ - 1
	oG = 2
	oH = ea + oG
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	if oI != 0 {
		ea = oH
		hQ = oF
		eb = eb + oG
		hR = oI
		goto kc
	}
	hS = oH
	hT = oF
	goto jX
ka:
	oE = oD
	goto kb
kd:
	oL = ea
	oM = eb
	oN = bW
	oO = hR
	oP = oE
	goto cd
j0:
	if aS != 0 {
		goto ke
	}
	yf = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	hV = yf
	hW = bG + 2
kf:
	oS = hV + 1
	if 5 <= uint32(hV) {
		goto kg
	}
	oV = oS
	oW = hW
kh:
	oX = oV + 1
	aj = oW
ki:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yk = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if yk == da {
		goto kj
	}
	yo = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	o4 = yo & 32767
	if uint32(o4) < 16384 {
		cr = aj + 4
		goto cf
	}
	if o4 != 32767 {
		cr = aj + 6
		goto cf
	}
	cr = aj + 8
cf:
	o5 = oX - 1
	if 2 < o5 {
		oX = o5
		aj = cr
		goto ki
	}
	yp = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if yp == da {
		goto kk
	}
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = o7
	o8 = o7
kl:
	bX = o8
aw:
	if bX == 0 {
		dc = 0
		goto H
	}
	if cp < 0 {
		goto km
	}
	if cp == 0 {
		a6 = bX
		goto g
	}
	yq = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	pa = cp - 1
	pb = yq
kn:
	if bX == 2 {
		goto r
	}
	yr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	hU = yr
	c9 = c9 + 2
	cp = pa
	da = pb
	goto jZ
ke:
	hV = aS
	hW = bG
	goto kf
kg:
	hX = oS
	ai = hW
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = int32(uint32(hX) >> 1)
	yg = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if da < yg {
		goto kp
	}
	h0 = hX - oT
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	if uint32(oU) < 64512 {
		goto kq
	}
	if oU == 65535 {
		goto kr
	}
	cq = h0
	db = ai + 6
ax:
	if 5 < cq {
		hX = cq
		ai = db
		goto ko
	}
	oV = cq
	oW = db
	goto kh
kp:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	if uint32(ec) < 64512 {
		hY = ec
		hZ = ai + 4
		goto cg
	}
	if ec == 65535 {
		goto ks
	}
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	hY = yj | ec<<16 + 67108864
	hZ = ai + 6
cg:
	cq = oT
	db = hZ + hY<<1
	goto ax
ks:
	yh = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+6)))
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	hY = yh | yi<<16
	hZ = ai + 8
	goto cg
kq:
	cq = h0
	db = ai + 4
	goto ax
kr:
	cq = h0
	db = ai + 8
	goto ax
kj:
	oY = aj + 2
	ed = int32(*(*int16)(unsafe.Add(a, uint32(oY))))
	if ed < 0 {
		goto kt
	}
	oZ = ed & 65535
	if uint32(ed) < 16384 {
		h1 = oZ
		h2 = aj + 4
		goto ch
	}
	if ed != 32767 {
		goto ku
	}
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	h1 = ym | yn<<16
	h2 = aj + 8
ch:
	o0 = 1
	o1 = h2 + h1<<(uint(o0)%32)
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1))))
	if 64 <= uint32(o2) {
		goto kv
	}
	o3 = o0
kw:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = o1
	bX = o3
	goto aw
kt:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = oY
	bX = 2
	goto aw
ku:
	yl = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	h1 = yl | oZ<<16 - 1073741824
	h2 = aj + 6
	goto ch
kv:
	o3 = int32(uint32(o2)>>15) ^ 3
	goto kw
kk:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cr + 2
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+2)))
	if uint32(o6) < 64 {
		o8 = 1
		goto kl
	}
	bX = int32(uint32(o6)>>15) ^ 3
	goto aw
km:
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if o9 == 0 {
		a6 = bX
		goto g
	}
	pa = cp
	pb = o9
	goto kn
j1:
	ys = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if da != ys {
		goto r
	}
	co = bG + 2
	aR = aS - 49
	d7 = c9
	bW = cp
	goto jU
j2:
	pc = bG + 2
	goto j3
f2:
	ef = h4 & 32767
	if uint32(ef) < 16384 {
		cs = ef
		goto p
	}
	if ef == 32767 {
		yz = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+4)))
		yA = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+2)))
		cs = yz | yA<<16
		goto p
	}
	yy = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+2)))
	cs = yy | ef<<16 - 1073741824
	goto p
f3:
	cs = int32(uint32(h4)>>6) - 1
	goto p
f4:
	yB = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+2)))
	cs = yB | h4<<10&33488896 - 16842752
	goto p
f5:
	m.StepsLeft = b - 1
	Fn1062(m, pj)
	a = m.M
	b = m.StepsLeft
	goto f6
f7:
	aq = 1
	ar = e
	as = r
	at = s
	au = t
	av = k
	aw = u
	ax = l
	ay = n
	az = v
	aA = w
	aB = x
	aC = o
	aD = p
	aE = q
	goto c
fT:
	yF = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(yF)
	*(*int64)(unsafe.Add(a, uint32(c)+660)) = 0
	eh = eg
	goto E
fU:
	pk = f<<5 | 8
	goto fV
bo:
	yL = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(yL)
	h6 = 0
	goto bp
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	goto bo
fx:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	yG = *(*int32)(unsafe.Add(a, uint32(c)+568))
	yH = *(*int32)(unsafe.Add(a, uint32(c)+564))
	ei = aM
	ct = yG - yH
	goto fy
fz:
	yK = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(yK)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	h6 = ei
	goto bp
fA:
	pn = ct<<5 | 8
	goto fB
aj:
	goto fJ
fC:
	a8 = yO
	goto fD
br:
	yR = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	pr = 0
	m.StepsLeft = b - 1
	yS = Fn8438(m, a7, a8+yR+1, pr, h8)
	a = m.M
	b = m.StepsLeft
	if yS == pr {
		goto aj
	}
	ps = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	pt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 0 < a8 {
		goto kx
	}
	pD = pt
	pE = ps
ky:
	pF = pE + a8
	*(*int32)(unsafe.Add(a, uint32(a7)+52)) = pF
	yY = 0
	*(*uint8)(unsafe.Add(a, uint32(pF+pD))) = uint8(yY)
	goto aj
fF:
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(ej))))
	if pp != 0 {
		ek = pp
		pq = dd
		goto fG
	}
	goto br
fH:
	yQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ek)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(yQ)>>(uint(ek)%32))&1 != 0 {
		ej = ej + 2
		dd = pq
		goto fE
	}
	goto fI
kx:
	ia = ps + pt
	if a8&1 != 0 {
		goto kz
	}
	pw = ia
	px = cu
	py = a8
kA:
	if a8 != 1 {
		goto kB
	}
kC:
	yW = *(*int32)(unsafe.Add(a, uint32(a7)))
	yX = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	pD = yW
	pE = yX
	goto ky
kz:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if uint32(el) <= 127 {
		goto kD
	}
kE:
	pu = 0
kF:
	*(*uint8)(unsafe.Add(a, uint32(ia))) = uint8(pu)
	pv = 1
	pw = ia + pv
	px = cu + 2
	py = a8 - pv
	goto kA
kD:
	yT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(el)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(yT)>>(uint(el)%32))&1 != 0 {
		pu = el
		goto kF
	}
	goto kE
kB:
	em = pw
	en = px
	pz = py + 2
kG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	if uint32(eo) <= 127 {
		goto kH
	}
kI:
	pA = 0
kJ:
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(pA)
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(en+2))))
	if uint32(ep) <= 127 {
		goto kK
	}
kL:
	pB = 0
kM:
	*(*uint8)(unsafe.Add(a, uint32(em+1))) = uint8(pB)
	ib = 2
	pC = pz - ib
	if ib < pC {
		em = em + ib
		en = en + 4
		pz = pC
		goto kG
	}
	goto kC
kH:
	yU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(yU)>>(uint(eo)%32))&1 != 0 {
		pA = eo
		goto kJ
	}
	goto kI
kK:
	yV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(yV)>>(uint(ep)%32))&1 != 0 {
		pB = ep
		goto kM
	}
	goto kL
bs:
	*(*int32)(unsafe.Add(a, uint32(i))) = pV
	goto j
fK:
	y7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < y7 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	goto j
F:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto j
fL:
	ze = *(*int32)(unsafe.Add(a, uint32(R)))
	ig = 34
	ih = ze
	goto bu
fM:
	ig = cv
	ih = df
	goto bu
fN:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto fO
fP:
	pO = 65808
	goto fQ
bw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	zx = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if zx == 0 {
		goto F
	}
	pU = *(*int32)(unsafe.Add(a, uint32(R)))
	if pU == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, pU)
	a = m.M
	b = m.StepsLeft
	goto F
fR:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	goto fS
ft:
	zz = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(zz)
	*(*int64)(unsafe.Add(a, uint32(c)+660)) = 0
	et = es
	goto D
fu:
	pX = f<<5 | 8
	goto fv
bh:
	zF = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(zF)
	ij = 0
	goto bi
fd:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	goto bh
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	zA = *(*int32)(unsafe.Add(a, uint32(c)+568))
	zB = *(*int32)(unsafe.Add(a, uint32(c)+564))
	eu = aM
	cw = zA - zB
	goto ff
fg:
	zE = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(zE)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	ij = eu
	goto bi
fh:
	p0 = cw<<5 | 8
	goto fi
ag:
	goto fq
fj:
	bb = zI
	goto fk
bk:
	zL = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	p4 = 0
	m.StepsLeft = b - 1
	zM = Fn8438(m, ba, bb+zL+1, p4, il)
	a = m.M
	b = m.StepsLeft
	if zM == p4 {
		goto ag
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	p6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 0 < bb {
		goto kN
	}
	qg = p6
	qh = p5
kO:
	qi = qh + bb
	*(*int32)(unsafe.Add(a, uint32(ba)+52)) = qi
	zS = 0
	*(*uint8)(unsafe.Add(a, uint32(qi+qg))) = uint8(zS)
	goto ag
fm:
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(ev))))
	if p2 != 0 {
		ew = p2
		p3 = dj
		goto fn
	}
	goto bk
fo:
	zK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(zK)>>(uint(ew)%32))&1 != 0 {
		ev = ev + 2
		dj = p3
		goto fl
	}
	goto fp
kN:
	in = p5 + p6
	if bb&1 != 0 {
		goto kP
	}
	p9 = in
	qa = cx
	qb = bb
kQ:
	if bb != 1 {
		goto kR
	}
kS:
	zQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	zR = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	qg = zQ
	qh = zR
	goto kO
kP:
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if uint32(ex) <= 127 {
		goto kT
	}
kU:
	p7 = 0
kV:
	*(*uint8)(unsafe.Add(a, uint32(in))) = uint8(p7)
	p8 = 1
	p9 = in + p8
	qa = cx + 2
	qb = bb - p8
	goto kQ
kT:
	zN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(zN)>>(uint(ex)%32))&1 != 0 {
		p7 = ex
		goto kV
	}
	goto kU
kR:
	ey = p9
	ez = qa
	qc = qb + 2
kW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if uint32(eA) <= 127 {
		goto kX
	}
kY:
	qd = 0
kZ:
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(qd)
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(ez+2))))
	if uint32(eB) <= 127 {
		goto k0
	}
k1:
	qe = 0
k2:
	*(*uint8)(unsafe.Add(a, uint32(ey+1))) = uint8(qe)
	io = 2
	qf = qc - io
	if io < qf {
		ey = ey + io
		ez = ez + 4
		qc = qf
		goto kW
	}
	goto kS
kX:
	zO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eA)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(zO)>>(uint(eA)%32))&1 != 0 {
		qd = eA
		goto kZ
	}
	goto kY
k0:
	zP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eB)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(zP)>>(uint(eB)%32))&1 != 0 {
		qe = eB
		goto k2
	}
	goto k1
bl:
	*(*int32)(unsafe.Add(a, uint32(i))) = qq
	goto bm
k3:
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+432))
	switch z3 - 1 {
	case 0, 1:
		goto k4
	default:
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = qp
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 2
	goto bm
fr:
	z2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if z2 <= 0 {
		goto k3
	}
	goto fs
k4:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+436))
	if iq == 0 {
		goto ci
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(iq)))
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+4))
	m.StepsLeft = b - 1
	m.T0[z5].(func(*base.Module, int32))(m, iq)
	a = m.M
	b = m.StepsLeft
	goto ci
fa:
	z7 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(z7)
	*(*int64)(unsafe.Add(a, uint32(c)+660)) = 0
	eD = eC
	goto C
fb:
	qs = f<<5 | 8
	goto fc
a9:
	Ad = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(Ad)
	ir = 0
	goto ba
eT:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	goto a9
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+568))
	z9 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	eE = aM
	cy = z8 - z9
	goto eV
eW:
	Ac = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(Ac)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	ir = eE
	goto ba
eX:
	qv = cy<<5 | 8
	goto eY
ad:
	goto e6
eZ:
	bd = Ag
	goto e0
bc:
	Aj = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	qz = 0
	m.StepsLeft = b - 1
	Ak = Fn8438(m, bc, bd+Aj+1, qz, it)
	a = m.M
	b = m.StepsLeft
	if Ak == qz {
		goto ad
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	qB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 0 < bd {
		goto k5
	}
	qL = qB
	qM = qA
k6:
	qN = qM + bd
	*(*int32)(unsafe.Add(a, uint32(bc)+52)) = qN
	Aq = 0
	*(*uint8)(unsafe.Add(a, uint32(qN+qL))) = uint8(Aq)
	goto ad
e2:
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	if qx != 0 {
		eG = qx
		qy = dk
		goto e3
	}
	goto bc
e4:
	Ai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(Ai)>>(uint(eG)%32))&1 != 0 {
		eF = eF + 2
		dk = qy
		goto e1
	}
	goto e5
k5:
	iv = qA + qB
	if bd&1 != 0 {
		goto k7
	}
	qE = iv
	qF = cz
	qG = bd
k8:
	if bd != 1 {
		goto k9
	}
la:
	Ao = *(*int32)(unsafe.Add(a, uint32(bc)))
	Ap = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	qL = Ao
	qM = Ap
	goto k6
k7:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	if uint32(eH) <= 127 {
		goto lb
	}
lc:
	qC = 0
ld:
	*(*uint8)(unsafe.Add(a, uint32(iv))) = uint8(qC)
	qD = 1
	qE = iv + qD
	qF = cz + 2
	qG = bd - qD
	goto k8
lb:
	Al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(Al)>>(uint(eH)%32))&1 != 0 {
		qC = eH
		goto ld
	}
	goto lc
k9:
	eI = qE
	eJ = qF
	qH = qG + 2
le:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	if uint32(eK) <= 127 {
		goto lf
	}
lg:
	qI = 0
lh:
	*(*uint8)(unsafe.Add(a, uint32(eI))) = uint8(qI)
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(eJ+2))))
	if uint32(eL) <= 127 {
		goto li
	}
lj:
	qJ = 0
lk:
	*(*uint8)(unsafe.Add(a, uint32(eI+1))) = uint8(qJ)
	iw = 2
	qK = qH - iw
	if iw < qK {
		eI = eI + iw
		eJ = eJ + 4
		qH = qK
		goto le
	}
	goto la
lf:
	Am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eK)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(Am)>>(uint(eK)%32))&1 != 0 {
		qI = eK
		goto lh
	}
	goto lg
li:
	An = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(An)>>(uint(eL)%32))&1 != 0 {
		qJ = eL
		goto lk
	}
	goto lj
be:
	if 0 < iA {
		goto ll
	}
lm:
	AB = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+iA))) = uint8(AB)
	goto bf
bd:
	*(*int32)(unsafe.Add(a, uint32(i))) = qX
	goto bf
e7:
	m.StepsLeft = b - 1
	Fn1062(m, iz)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	qW = 25542640
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = qW
	ap = qW
	goto be
ll:
	aV = iy & 32767
	if (ap^aU)&3 != 0 {
		goto ln
	}
	qY = 0
	qZ = base.B2i32(aV != qY)
	if aU&3 == qY {
		goto lo
	}
	if aV == 0 {
		goto lp
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(q0)
	if q0 == 0 {
		goto lq
	}
	iC = 1
	iD = ap + iC
	eM = aV - iC
	eN = 0
	iE = aU + iC
	if base.B2i32(iE&3 == eN)|base.B2i32(eM == eN) == eN {
		goto lr
	}
	be = eM
	bH = iE
	bf = iD
	cA = base.B2i32(eM != eN)
s:
	if cA == 0 {
		iT = bf
		goto cj
	}
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if AA == 0 {
		goto ls
	}
	if uint32(be) < 4 {
		eV = be
		iP = bH
		eW = bf
		goto ck
	}
	iL = be
	eT = bH
	eU = bf
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = *(*int32)(unsafe.Add(a, uint32(eT)))
	q5 = -2139062144
	if (16843008-iM|iM)&q5 != q5 {
		q8 = iL
		q9 = eT
		ra = eU
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = iM
	iN = 4
	q6 = eU + iN
	q7 = eT + iN
	iO = iL - iN
	if 3 < uint32(iO) {
		iL = iO
		eT = q7
		eU = q6
		goto lt
	}
	eV = iO
	iP = q7
	eW = q6
ck:
	if eV == 0 {
		iT = eW
		goto cj
	}
	q8 = eV
	q9 = iP
	ra = eW
lu:
	iQ = q8
	iR = q9
	eX = ra
lv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(rb)
	if rb == 0 {
		goto lw
	}
	iS = 1
	rc = eX + iS
	rd = iQ - iS
	if rd != 0 {
		iQ = rd
		iR = iR + iS
		eX = rc
		goto lv
	}
	iT = rc
cj:
	bI = 0
	bZ = iT
k:
	if bI != 0 {
		goto lx
	}
ly:
	goto lm
ln:
	eV = aV
	iP = aU
	eW = ap
	goto ck
lo:
	be = aV
	bH = aU
	bf = ap
	cA = qZ
	goto s
lp:
	be = aV
	bH = aU
	bf = ap
	cA = qZ
	goto s
lq:
	bI = aV
	bZ = ap
	goto k
lr:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	*(*uint8)(unsafe.Add(a, uint32(iD))) = uint8(q1)
	if q1 == 0 {
		bI = eM
		bZ = iD
		goto k
	}
	iF = 2
	iG = ap + iF
	eO = aV - iF
	eP = 0
	iH = aU + iF
	if base.B2i32(iH&3 == eP)|base.B2i32(eO == eP) != eP {
		be = eO
		bH = iH
		bf = iG
		cA = base.B2i32(eO != eP)
		goto s
	}
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(q2)
	if q2 == 0 {
		bI = eO
		bZ = iG
		goto k
	}
	eQ = 3
	iI = ap + eQ
	eR = aV - eQ
	eS = 0
	iJ = aU + eQ
	if base.B2i32(iJ&eQ == eS)|base.B2i32(eR == eS) != eS {
		be = eR
		bH = iJ
		bf = iI
		cA = base.B2i32(eR != eS)
		goto s
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	*(*uint8)(unsafe.Add(a, uint32(iI))) = uint8(q3)
	if q3 == 0 {
		bI = eR
		bZ = iI
		goto k
	}
	iK = 4
	q4 = aV - iK
	be = q4
	bH = aU + iK
	bf = ap + iK
	cA = base.B2i32(q4 != 0)
	goto s
ls:
	bI = be
	bZ = bf
	goto k
lw:
	bI = iQ
	bZ = eX
	goto k
lx:
	base.MemoryFill(m, bZ, int32(0), bI)
	goto ly
eQ:
	AD = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+652)) = uint16(AD)
	*(*int64)(unsafe.Add(a, uint32(c)+660)) = 0
	eZ = eY
	goto B
eR:
	rf = f<<5 | 8
	goto eS
a2:
	AJ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(AJ)
	iU = 0
	goto a3
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	goto a2
ez:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	AE = *(*int32)(unsafe.Add(a, uint32(c)+568))
	AF = *(*int32)(unsafe.Add(a, uint32(c)+564))
	e0 = aM
	cB = AE - AF
	goto eA
eB:
	AI = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(AI)
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	iU = e0
	goto a3
eC:
	ri = cB<<5 | 8
	goto eD
aa:
	goto eL
eE:
	bh = AM
	goto eF
a5:
	AP = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	rm = 0
	m.StepsLeft = b - 1
	AQ = Fn8438(m, bg, bh+AP+1, rm, iW)
	a = m.M
	b = m.StepsLeft
	if AQ == rm {
		goto aa
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	ro = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 0 < bh {
		goto lz
	}
	ry = ro
	rz = rn
lA:
	rA = rz + bh
	*(*int32)(unsafe.Add(a, uint32(bg)+52)) = rA
	AW = 0
	*(*uint8)(unsafe.Add(a, uint32(rA+ry))) = uint8(AW)
	goto aa
eH:
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	if rk != 0 {
		e2 = rk
		rl = dl
		goto eI
	}
	goto a5
eJ:
	AO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e2)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(AO)>>(uint(e2)%32))&1 != 0 {
		e1 = e1 + 2
		dl = rl
		goto eG
	}
	goto eK
lz:
	iY = rn + ro
	if bh&1 != 0 {
		goto lB
	}
	rr = iY
	rs = cC
	rt = bh
lC:
	if bh != 1 {
		goto lD
	}
lE:
	AU = *(*int32)(unsafe.Add(a, uint32(bg)))
	AV = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	ry = AU
	rz = AV
	goto lA
lB:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(cC))))
	if uint32(e3) <= 127 {
		goto lF
	}
lG:
	rp = 0
lH:
	*(*uint8)(unsafe.Add(a, uint32(iY))) = uint8(rp)
	rq = 1
	rr = iY + rq
	rs = cC + 2
	rt = bh - rq
	goto lC
lF:
	AR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e3)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(AR)>>(uint(e3)%32))&1 != 0 {
		rp = e3
		goto lH
	}
	goto lG
lD:
	e4 = rr
	e5 = rs
	ru = rt + 2
lI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	if uint32(e6) <= 127 {
		goto lJ
	}
lK:
	rv = 0
lL:
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(rv)
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(e5+2))))
	if uint32(e7) <= 127 {
		goto lM
	}
lN:
	rw = 0
lO:
	*(*uint8)(unsafe.Add(a, uint32(e4+1))) = uint8(rw)
	iZ = 2
	rx = ru - iZ
	if iZ < rx {
		e4 = e4 + iZ
		e5 = e5 + 4
		ru = rx
		goto lI
	}
	goto lE
lJ:
	AS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e6)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(AS)>>(uint(e6)%32))&1 != 0 {
		rv = e6
		goto lL
	}
	goto lK
lM:
	AT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e7)>>3)&8188)+uint32(_consts[18])))
	if int32(uint32(AT)>>(uint(e7)%32))&1 != 0 {
		rw = e7
		goto lO
	}
	goto lN
a6:
	*(*int32)(unsafe.Add(a, uint32(i))) = rW
	goto a7
eM:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bj == 0 {
		goto cl
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bj)+52))
	rI = 0
	if base.B2i32(i1 == rI)|base.B2i32(i1 == 25542640) == rI {
		goto lP
	}
lQ:
	rJ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if 0 < rJ {
		goto lR
	}
lS:
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	if A9 == 0 {
		goto cm
	}
	rO = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if rO == 25542640 {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn1062(m, rO)
	a = m.M
	b = m.StepsLeft
cm:
	if bj == 25542640 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
cl:
	Ba = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = Ba
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 0
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+10)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+10)) = uint8(Bb)
	Bc = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+8)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(Bc)
	goto eN
lP:
	m.StepsLeft = b - 1
	Fn1062(m, i1)
	a = m.M
	b = m.StepsLeft
	goto lQ
lR:
	i2 = 0
	rK = rJ
	rL = rH
lT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(A7+i2)))
	rM = 0
	if base.B2i32(i3 == rM)|base.B2i32(i3 == 25542640) == rM {
		goto lU
	}
	i4 = rK
lV:
	rN = rL + 1
	if rN < i4 {
		i2 = i2 + 4
		rK = i4
		rL = rN
		goto lT
	}
	goto lS
lU:
	m.StepsLeft = b - 1
	Fn1062(m, i3)
	a = m.M
	b = m.StepsLeft
	A8 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	i4 = A8
	goto lV
eO:
	i5 = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	rP = 0
	if base.B2i32(i5 == rP)|base.B2i32(i5 == 25542640) == rP {
		goto lW
	}
lX:
	rQ = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if 0 < rQ {
		goto lY
	}
lZ:
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	if Bf == 0 {
		goto cn
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if rV == 25542640 {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn1062(m, rV)
	a = m.M
	b = m.StepsLeft
cn:
	if bk != 25542640 {
		goto l0
	}
l1:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 0
	goto eP
lW:
	m.StepsLeft = b - 1
	Fn1062(m, i5)
	a = m.M
	b = m.StepsLeft
	goto lX
lY:
	i6 = 0
	rR = rQ
	rS = 0
l2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(Bd+i6)))
	rT = 0
	if base.B2i32(i7 == rT)|base.B2i32(i7 == 25542640) == rT {
		goto l3
	}
	i8 = rR
l4:
	rU = rS + 1
	if rU < i8 {
		i6 = i6 + 4
		rR = i8
		rS = rU
		goto l2
	}
	goto lZ
l3:
	m.StepsLeft = b - 1
	Fn1062(m, i7)
	a = m.M
	b = m.StepsLeft
	Be = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	i8 = Be
	goto l4
l0:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto l1
er:
	rY = bA
	goto es
et:
	jb = 0
	goto eu
ev:
	*(*int32)(unsafe.Add(a, uint32(i))) = 65811
	*(*int32)(unsafe.Add(a, uint32(b0))) = 25879776
	bl = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if bl != 0 {
		goto l5
	}
l6:
	T = e
	goto b
l5:
	jc = *(*int32)(unsafe.Add(a, uint32(bl)+52))
	r3 = 0
	if base.B2i32(jc == r3)|base.B2i32(jc == 25542640) == r3 {
		goto l7
	}
l8:
	r4 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if 0 < r4 {
		goto l9
	}
ma:
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	if Bo == 0 {
		goto co
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if r9 == 25542640 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn1062(m, r9)
	a = m.M
	b = m.StepsLeft
co:
	if bl != 25542640 {
		goto mb
	}
mc:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = 0
	goto l6
l7:
	m.StepsLeft = b - 1
	Fn1062(m, jc)
	a = m.M
	b = m.StepsLeft
	goto l8
l9:
	jd = 0
	r5 = r4
	r6 = 0
md:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	je = *(*int32)(unsafe.Add(a, uint32(Bm+jd)))
	r7 = 0
	if base.B2i32(je == r7)|base.B2i32(je == 25542640) == r7 {
		goto me
	}
	jf = r5
mf:
	r8 = r6 + 1
	if r8 < jf {
		jd = jd + 4
		r5 = jf
		r6 = r8
		goto md
	}
	goto ma
me:
	m.StepsLeft = b - 1
	Fn1062(m, je)
	a = m.M
	b = m.StepsLeft
	Bn = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jf = Bn
	goto mf
mb:
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	goto mc
ew:
	jg = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	sa = 0
	if base.B2i32(jg == sa)|base.B2i32(jg == 25542640) == sa {
		goto mg
	}
mh:
	sb = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if 0 < sb {
		goto mi
	}
mj:
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+16)))
	if Bs == 0 {
		goto cp
	}
	sg = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if sg == 25542640 {
		goto cp
	}
	m.StepsLeft = b - 1
	Fn1062(m, sg)
	a = m.M
	b = m.StepsLeft
cp:
	if bm != 25542640 {
		goto mk
	}
ml:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = 0
	goto ex
mg:
	m.StepsLeft = b - 1
	Fn1062(m, jg)
	a = m.M
	b = m.StepsLeft
	goto mh
mi:
	jh = 0
	sc = sb
	sd = 0
mm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(Bq+jh)))
	se = 0
	if base.B2i32(ji == se)|base.B2i32(ji == 25542640) == se {
		goto mn
	}
	jj = sc
mo:
	sf = sd + 1
	if sf < jj {
		jh = jh + 4
		sc = jj
		sd = sf
		goto mm
	}
	goto mj
mn:
	m.StepsLeft = b - 1
	Fn1062(m, ji)
	a = m.M
	b = m.StepsLeft
	Br = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jj = Br
	goto mo
mk:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto ml
ep:
	sk = 65810
	goto eq
em:
	sp = Bv
	goto en
c8:
	sQ = dq
	goto c9
da:
	sR = 1
	goto db
dc:
	m.StepsLeft = b - 1
	Fn1062(m, sS)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+196)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = -2
	BD = 65533
	*(*uint16)(unsafe.Add(a, uint32(g)+164)) = uint16(BD)
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = aG
	sW = 17
	*(*uint8)(unsafe.Add(a, uint32(g)+126)) = uint8(sW)
	*(*uint16)(unsafe.Add(a, uint32(g)+124)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = aG
	sX = 25879776
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = sX
	*(*uint8)(unsafe.Add(a, uint32(g)+114)) = uint8(sW)
	*(*uint16)(unsafe.Add(a, uint32(g)+112)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = sX
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = cK
	sY = 2
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = sY
	*(*int32)(unsafe.Add(a, uint32(g)+264)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = cK
	*(*uint16)(unsafe.Add(a, uint32(g)+252)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(g)+244)) = cK
	*(*int32)(unsafe.Add(a, uint32(g)+220)) = sY
	*(*uint8)(unsafe.Add(a, uint32(g)+216)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(g)+208)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(g)+200)) = cK
	BE = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+188)) = uint16(BE)
	*(*uint16)(unsafe.Add(a, uint32(g)+240)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(g)+232)) = cK
	*(*int64)(unsafe.Add(a, uint32(g)+224)) = cK
	*(*int32)(unsafe.Add(a, uint32(g)+268)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = 25543456
	*(*uint8)(unsafe.Add(a, uint32(g)+276)) = uint8(aG)
	jw = g + 272
	BF = m.G0
	fJ = BF - 32
	m.G0 = fJ
	sZ = *(*int32)(unsafe.Add(a, _consts[10]))
	if sZ == 0 {
		goto mp
	}
	jx = sZ
mq:
	if jw == jx {
		goto mr
	}
	jy = g + 276
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if BH != 2 {
		goto ay
	}
	dz = *(*int32)(unsafe.Add(a, uint32(jw)+28))
	if dz == 0 {
		goto ay
	}
	jz = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	s0 = 0
	if base.B2i32(jz == s0)|base.B2i32(jz == 25542640) == s0 {
		goto ms
	}
mt:
	jA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	s1 = 0
	if base.B2i32(jA == s1)|base.B2i32(jA == 25542640) == s1 {
		goto mu
	}
mv:
	if dz == 25542640 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
ay:
	BI = 0
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(BI)
	m.StepsLeft = b - 1
	Fn8478(m, jy, jx+4)
	a = m.M
	b = m.StepsLeft
mr:
	m.G0 = fJ + 32
	s2 = 25879776
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s2
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s2
	z = g + 88
	BJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = BJ
	Dz = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = Dz
	BK = *(*int32)(unsafe.Add(a, uint32(z)+20))
	s3 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = s3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = BK
	BL = int32(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(BL)
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+26)))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(BM)
	BN = *(*int32)(unsafe.Add(a, uint32(z)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = BN
	BO = int32(*(*uint16)(unsafe.Add(a, uint32(z)+36)))
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(BO)
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = s3
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+38)))
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(BP)
	s4 = d + 40
	base.MemoryCopy(m, s4, g+128, int32(69))
	s5 = *(*int32)(unsafe.Add(a, uint32(z)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = s5
	s6 = 1
	if uint32(s5-s6) <= uint32(s6) {
		goto mw
	}
mx:
	aH = g + 320
	DA = *(*int64)(unsafe.Add(a, uint32(z)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(z)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(z)+136))
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(z)+140)) = fK
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(z)+144))
	*(*int32)(unsafe.Add(a, uint32(z)+148)) = fK
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = DD
	BR = int32(*(*uint16)(unsafe.Add(a, uint32(z)+152)))
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(BR)
	DE = *(*int64)(unsafe.Add(a, uint32(z)+156))
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = DE
	BS = int32(*(*uint16)(unsafe.Add(a, uint32(z)+164)))
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(BS)
	BT = *(*int32)(unsafe.Add(a, uint32(z)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = BT
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = fK
	BU = *(*int32)(unsafe.Add(a, uint32(z)+180))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = BU
	DF = *(*int64)(unsafe.Add(a, uint32(z)+172))
	*(*int64)(unsafe.Add(a, uint32(d)+172)) = DF
	*(*uint8)(unsafe.Add(a, uint32(d)+188)) = uint8(fK)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 25543456
	cG = d + 188
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+188)))
	switch BV {
	case 0:
		goto az
	case 1:
		goto my
	case 2:
		goto mz
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
mp:
	*(*int32)(unsafe.Add(a, uint32(fJ)+28)) = 0
	m.StepsLeft = b - 1
	BG = Fn8475(m, fJ+28)
	a = m.M
	b = m.StepsLeft
	jx = BG
	goto mq
ms:
	m.StepsLeft = b - 1
	Fn1062(m, jz)
	a = m.M
	b = m.StepsLeft
	goto mt
mu:
	m.StepsLeft = b - 1
	Fn1062(m, jA)
	a = m.M
	b = m.StepsLeft
	goto mv
mw:
	BQ = *(*int32)(unsafe.Add(a, uint32(z)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = BQ
	*(*int32)(unsafe.Add(a, uint32(z)+116)) = 0
	goto mx
az:
	fM = d + 172
	V = d + 160
	W = d + 148
	s7 = d + 4
	B1 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(s7)+8)) = B1
	DM = *(*int64)(unsafe.Add(a, uint32(aH)+4))
	*(*int64)(unsafe.Add(a, uint32(s7))) = DM
	m.StepsLeft = b - 1
	B2 = Fn9504(m, d+16, g+336)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B3 = Fn9504(m, d+28, g+348)
	a = m.M
	b = m.StepsLeft
	base.MemoryCopy(m, s4, g+360, int32(69))
	dA = d + 112
	fN = g + 432
	if dA == fN {
		goto cq
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	switch B4 - 1 {
	case 0, 1:
		goto mA
	default:
	}
cr:
	s8 = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = s8
	switch s8 - 1 {
	case 0:
		goto mB
	case 1:
		goto mC
	default:
	}
cq:
	tc = d + 120
	DP = *(*int64)(unsafe.Add(a, uint32(aH)+128))
	*(*int64)(unsafe.Add(a, uint32(tc)+8)) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(aH)+120))
	*(*int64)(unsafe.Add(a, uint32(tc))) = DQ
	if d != aH {
		goto mD
	}
	b6 = g + 468
	if W == b6 {
		goto aA
	}
	Cw = 0
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(Cw)
	tv = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = tv
	jO = *(*int32)(unsafe.Add(a, uint32(W)))
	if jO != 0 {
		goto mE
	}
	tw = tv
mF:
	Cy = *(*int32)(unsafe.Add(a, uint32(b6)))
	tx = 0
	if base.B2i32(Cy == tx)|base.B2i32(tx < tw) != 0 {
		goto aA
	}
	Cz = int32(*(*int16)(unsafe.Add(a, uint32(b6)+4)))
	ty = Cz + 1
	if ty == 0 {
		goto mG
	}
	m.StepsLeft = b - 1
	jP = Fn1061(m, ty)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W))) = jP
	if jP != 0 {
		tA = jP
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 7
aA:
	b7 = g + 480
	if V == b7 {
		goto aB
	}
	CC = 0
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(CC)
	tC = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = tC
	jQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if jQ != 0 {
		goto mH
	}
	tD = tC
mI:
	CE = *(*int32)(unsafe.Add(a, uint32(b7)))
	tE = 0
	if base.B2i32(CE == tE)|base.B2i32(tE < tD) != 0 {
		goto aB
	}
	CF = int32(*(*int16)(unsafe.Add(a, uint32(b7)+4)))
	tF = CF + 1
	if tF == 0 {
		goto mJ
	}
	m.StepsLeft = b - 1
	jR = Fn1061(m, tF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V))) = jR
	if jR != 0 {
		tH = jR
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 7
aB:
	CI = *(*int32)(unsafe.Add(a, uint32(aH)+180))
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = CI
	DW = *(*int64)(unsafe.Add(a, uint32(aH)+172))
	*(*int64)(unsafe.Add(a, uint32(fM))) = DW
mK:
	*(*int32)(unsafe.Add(a, uint32(jw))) = 25543456
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+276)))
	if CJ != 2 {
		goto aC
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+300))
	if dD == 0 {
		goto aC
	}
	jS = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	tJ = 0
	if base.B2i32(jS == tJ)|base.B2i32(jS == 25542640) == tJ {
		goto mL
	}
mM:
	jT = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	tK = 0
	if base.B2i32(jT == tK)|base.B2i32(jT == 25542640) == tK {
		goto mN
	}
mO:
	if dD == 25542640 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn1062(m, dD)
	a = m.M
	b = m.StepsLeft
aC:
	jU = *(*int32)(unsafe.Add(a, uint32(g)+248))
	if jU != 0 {
		goto mP
	}
mQ:
	jV = *(*int32)(unsafe.Add(a, uint32(g)+236))
	if jV != 0 {
		goto mR
	}
mS:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if dE == 0 {
		goto cu
	}
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+8)))
	if CK == 0 {
		goto cv
	}
	tL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if tL == 25542640 {
		goto cv
	}
	m.StepsLeft = b - 1
	Fn1062(m, tL)
	a = m.M
	b = m.StepsLeft
cv:
	if dE == 25542640 {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
cu:
	jW = g + 116
	jX = g + 104
	CL = *(*int32)(unsafe.Add(a, uint32(g)+200))
	switch CL - 1 {
	case 0, 1:
		goto mT
	default:
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(jW))) = 25879776
	bp = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	if bp != 0 {
		goto mU
	}
mV:
	*(*int32)(unsafe.Add(a, uint32(jX))) = 25879776
	bq = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	if bq != 0 {
		goto mW
	}
mX:
	goto aJ
my:
	fL = g + 276
	DI = *(*int64)(unsafe.Add(a, uint32(fL)+24))
	*(*int64)(unsafe.Add(a, uint32(cG)+24)) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(fL)+16))
	*(*int64)(unsafe.Add(a, uint32(cG)+16)) = DJ
	DK = *(*int64)(unsafe.Add(a, uint32(fL)+8))
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(fL)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = DL
	goto az
mz:
	BW = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+188)) = uint8(BW)
	BX = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+188)) = uint8(BX)
	BY = *(*int32)(unsafe.Add(a, uint32(z)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = BY
	DG = *(*int64)(unsafe.Add(a, uint32(z)+189))
	*(*int64)(unsafe.Add(a, uint32(d)+189)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(z)+197))
	*(*int64)(unsafe.Add(a, uint32(d)+197)) = DH
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+205)))
	*(*uint16)(unsafe.Add(a, uint32(d)+205)) = uint16(BZ)
	B0 = *(*int32)(unsafe.Add(a, uint32(z)+207))
	*(*int32)(unsafe.Add(a, uint32(d)+207)) = B0
	goto az
mA:
	jB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if jB == 0 {
		goto cr
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(jB)))
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)+4))
	m.StepsLeft = b - 1
	m.T0[B6].(func(*base.Module, int32))(m, jB)
	a = m.M
	b = m.StepsLeft
	goto cr
l:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = cH
	goto cq
mC:
	jD = 0
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if fO == jD {
		cH = jD
		goto l
	}
	m.StepsLeft = b - 1
	bJ = Fn1061(m, 84)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		cH = jD
		goto l
	}
	B8 = 2
	*(*uint16)(unsafe.Add(a, uint32(bJ)+8)) = uint16(B8)
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 25891684
	tb = 4
	m.StepsLeft = b - 1
	B9 = Fn8750(m, bJ+tb, fO+tb, 0)
	a = m.M
	b = m.StepsLeft
	DN = *(*int64)(unsafe.Add(a, uint32(fO)+74))
	*(*int64)(unsafe.Add(a, uint32(bJ)+74)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(fO)+68))
	*(*int64)(unsafe.Add(a, uint32(bJ)+68)) = DO
	cH = bJ
	goto l
mB:
	jC = 0
	s9 = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if s9 == jC {
		cH = jC
		goto l
	}
	m.StepsLeft = b - 1
	ta = Fn1061(m, 2436)
	a = m.M
	b = m.StepsLeft
	if ta == 0 {
		cH = jC
		goto l
	}
	m.StepsLeft = b - 1
	B7 = Fn9313(m, ta, s9)
	a = m.M
	b = m.StepsLeft
	cH = B7
	goto l
mD:
	Ca = *(*int32)(unsafe.Add(a, uint32(aH)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = Ca
	jE = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)+140))
	if b3 == jE {
		jH = jE
		goto cx
	}
	m.StepsLeft = b - 1
	ak = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		jH = jE
		goto cx
	}
	Cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+8)) = uint8(Cb)
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 34
	fP = ak + 12
	*(*int32)(unsafe.Add(a, uint32(ak))) = fP
	u4 = *(*int64)(unsafe.Add(a, uint32(b3)+60))
	*(*int64)(unsafe.Add(a, uint32(ak)+60)) = u4
	DR = *(*int64)(unsafe.Add(a, uint32(b3)+68))
	*(*int64)(unsafe.Add(a, uint32(ak)+68)) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b3)+76))
	*(*int64)(unsafe.Add(a, uint32(ak)+76)) = DS
	Cc = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	*(*int32)(unsafe.Add(a, uint32(ak)+84)) = Cc
	jF = base.I32_wrap_i64(u4)
	if jF < 35 {
		goto mY
	}
	m.StepsLeft = b - 1
	dB = Fn1061(m, jF+12)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto cy
	}
	Cd = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+8)) = uint8(Cd)
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = jF
	*(*int32)(unsafe.Add(a, uint32(ak))) = dB
	Ce = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = Ce
	DT = *(*int64)(unsafe.Add(a, uint32(fP)))
	*(*int64)(unsafe.Add(a, uint32(dB))) = DT
	fQ = dB
mZ:
	jG = *(*int32)(unsafe.Add(a, uint32(b3)))
	Cf = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	*(*int32)(unsafe.Add(a, uint32(fQ)+8)) = Cf
	DU = *(*int64)(unsafe.Add(a, uint32(jG)))
	*(*int64)(unsafe.Add(a, uint32(fQ))) = DU
	td = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if td == 0 {
		goto cy
	}
	te = 12
	base.MemoryCopy(m, fQ+te, jG+te, td)
cy:
	jH = ak
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = jH
	Cg = *(*int32)(unsafe.Add(a, uint32(aH)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = Cg
	b4 = g + 468
	if W == b4 {
		goto aD
	}
	Ch = 0
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(Ch)
	tf = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = tf
	jI = *(*int32)(unsafe.Add(a, uint32(W)))
	if jI != 0 {
		goto m0
	}
	tg = tf
m1:
	Cj = *(*int32)(unsafe.Add(a, uint32(b4)))
	th = 0
	if base.B2i32(Cj == th)|base.B2i32(th < tg) != 0 {
		goto aD
	}
	Ck = int32(*(*int16)(unsafe.Add(a, uint32(b4)+4)))
	ti = Ck + 1
	if ti == 0 {
		goto m2
	}
	m.StepsLeft = b - 1
	jJ = Fn1061(m, ti)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W))) = jJ
	if jJ != 0 {
		tk = jJ
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 7
aD:
	b5 = g + 480
	if V == b5 {
		goto aE
	}
	Cn = 0
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(Cn)
	tm = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = tm
	jK = *(*int32)(unsafe.Add(a, uint32(V)))
	if jK != 0 {
		goto m3
	}
	tn = tm
m4:
	Cp = *(*int32)(unsafe.Add(a, uint32(b5)))
	to = 0
	if base.B2i32(Cp == to)|base.B2i32(to < tn) != 0 {
		goto aE
	}
	Cq = int32(*(*int16)(unsafe.Add(a, uint32(b5)+4)))
	tp = Cq + 1
	if tp == 0 {
		goto m5
	}
	m.StepsLeft = b - 1
	jL = Fn1061(m, tp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V))) = jL
	if jL != 0 {
		tr = jL
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 7
aE:
	Ct = *(*int32)(unsafe.Add(a, uint32(aH)+180))
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = Ct
	DV = *(*int64)(unsafe.Add(a, uint32(aH)+172))
	*(*int64)(unsafe.Add(a, uint32(fM))) = DV
	Cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+188)))
	if Cu != 2 {
		goto aF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if dC == 0 {
		goto aF
	}
	jM = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	tt = 0
	if base.B2i32(jM == tt)|base.B2i32(jM == 25542640) == tt {
		goto m6
	}
m7:
	jN = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	tu = 0
	if base.B2i32(jN == tu)|base.B2i32(jN == 25542640) == tu {
		goto m8
	}
m9:
	if dC == 25542640 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, dC)
	a = m.M
	b = m.StepsLeft
aF:
	Cv = 0
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(Cv)
	m.StepsLeft = b - 1
	Fn8478(m, cG, g+508)
	a = m.M
	b = m.StepsLeft
	goto mK
mY:
	fQ = fP
	goto mZ
cz:
	tl = int32(*(*int16)(unsafe.Add(a, uint32(b4)+4)))
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(tl)
	Cl = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.StepsLeft = b - 1
	Cm = Fn1020(m, tk, Cl, tl+1)
	a = m.M
	b = m.StepsLeft
	goto aD
m0:
	if jI != 25542640 {
		goto na
	}
nb:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	Ci = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	tg = Ci
	goto m1
na:
	m.StepsLeft = b - 1
	Fn1062(m, jI)
	a = m.M
	b = m.StepsLeft
	goto nb
m2:
	tj = 25542640
	*(*int32)(unsafe.Add(a, uint32(W))) = tj
	tk = tj
	goto cz
cA:
	ts = int32(*(*int16)(unsafe.Add(a, uint32(b5)+4)))
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(ts)
	Cr = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.StepsLeft = b - 1
	Cs = Fn1020(m, tr, Cr, ts+1)
	a = m.M
	b = m.StepsLeft
	goto aE
m3:
	if jK != 25542640 {
		goto nc
	}
nd:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	Co = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	tn = Co
	goto m4
nc:
	m.StepsLeft = b - 1
	Fn1062(m, jK)
	a = m.M
	b = m.StepsLeft
	goto nd
m5:
	tq = 25542640
	*(*int32)(unsafe.Add(a, uint32(V))) = tq
	tr = tq
	goto cA
m6:
	m.StepsLeft = b - 1
	Fn1062(m, jM)
	a = m.M
	b = m.StepsLeft
	goto m7
m8:
	m.StepsLeft = b - 1
	Fn1062(m, jN)
	a = m.M
	b = m.StepsLeft
	goto m9
cs:
	tB = int32(*(*int16)(unsafe.Add(a, uint32(b6)+4)))
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(tB)
	CA = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.StepsLeft = b - 1
	CB = Fn1020(m, tA, CA, tB+1)
	a = m.M
	b = m.StepsLeft
	goto aA
mE:
	if jO != 25542640 {
		goto ne
	}
nf:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	Cx = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	tw = Cx
	goto mF
ne:
	m.StepsLeft = b - 1
	Fn1062(m, jO)
	a = m.M
	b = m.StepsLeft
	goto nf
mG:
	tz = 25542640
	*(*int32)(unsafe.Add(a, uint32(W))) = tz
	tA = tz
	goto cs
ct:
	tI = int32(*(*int16)(unsafe.Add(a, uint32(b7)+4)))
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(tI)
	CG = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	CH = Fn1020(m, tH, CG, tI+1)
	a = m.M
	b = m.StepsLeft
	goto aB
mH:
	if jQ != 25542640 {
		goto ng
	}
nh:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	CD = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	tD = CD
	goto mI
ng:
	m.StepsLeft = b - 1
	Fn1062(m, jQ)
	a = m.M
	b = m.StepsLeft
	goto nh
mJ:
	tG = 25542640
	*(*int32)(unsafe.Add(a, uint32(V))) = tG
	tH = tG
	goto ct
mL:
	m.StepsLeft = b - 1
	Fn1062(m, jS)
	a = m.M
	b = m.StepsLeft
	goto mM
mN:
	m.StepsLeft = b - 1
	Fn1062(m, jT)
	a = m.M
	b = m.StepsLeft
	goto mO
mP:
	if jU != 25542640 {
		goto ni
	}
nj:
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 0
	goto mQ
ni:
	m.StepsLeft = b - 1
	Fn1062(m, jU)
	a = m.M
	b = m.StepsLeft
	goto nj
mR:
	if jV != 25542640 {
		goto nk
	}
nl:
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = 0
	goto mS
nk:
	m.StepsLeft = b - 1
	Fn1062(m, jV)
	a = m.M
	b = m.StepsLeft
	goto nl
mT:
	jY = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if jY == 0 {
		goto cw
	}
	CM = *(*int32)(unsafe.Add(a, uint32(jY)))
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+4))
	m.StepsLeft = b - 1
	m.T0[CN].(func(*base.Module, int32))(m, jY)
	a = m.M
	b = m.StepsLeft
	goto cw
mU:
	jZ = *(*int32)(unsafe.Add(a, uint32(bp)+52))
	tM = 0
	if base.B2i32(jZ == tM)|base.B2i32(jZ == 25542640) == tM {
		goto nm
	}
nn:
	tN = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if 0 < tN {
		goto no
	}
np:
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if CQ == 0 {
		goto cB
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if tS == 25542640 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn1062(m, tS)
	a = m.M
	b = m.StepsLeft
cB:
	if bp != 25542640 {
		goto nq
	}
nr:
	*(*int32)(unsafe.Add(a, uint32(jW)+4)) = 0
	goto mV
nm:
	m.StepsLeft = b - 1
	Fn1062(m, jZ)
	a = m.M
	b = m.StepsLeft
	goto nn
no:
	j0 = 0
	tO = tN
	tP = 0
ns:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CO = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(CO+j0)))
	tQ = 0
	if base.B2i32(j1 == tQ)|base.B2i32(j1 == 25542640) == tQ {
		goto nt
	}
	j2 = tO
nu:
	tR = tP + 1
	if tR < j2 {
		j0 = j0 + 4
		tO = j2
		tP = tR
		goto ns
	}
	goto np
nt:
	m.StepsLeft = b - 1
	Fn1062(m, j1)
	a = m.M
	b = m.StepsLeft
	CP = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	j2 = CP
	goto nu
nq:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto nr
mW:
	j3 = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	tT = 0
	if base.B2i32(j3 == tT)|base.B2i32(j3 == 25542640) == tT {
		goto nv
	}
nw:
	tU = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if 0 < tU {
		goto nx
	}
ny:
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if CT == 0 {
		goto cC
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if tZ == 25542640 {
		goto cC
	}
	m.StepsLeft = b - 1
	Fn1062(m, tZ)
	a = m.M
	b = m.StepsLeft
cC:
	if bq != 25542640 {
		goto nz
	}
nA:
	*(*int32)(unsafe.Add(a, uint32(jX)+4)) = 0
	goto mX
nv:
	m.StepsLeft = b - 1
	Fn1062(m, j3)
	a = m.M
	b = m.StepsLeft
	goto nw
nx:
	j4 = 0
	tV = tU
	tW = 0
nB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CR = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(CR+j4)))
	tX = 0
	if base.B2i32(j5 == tX)|base.B2i32(j5 == 25542640) == tX {
		goto nC
	}
	j6 = tV
nD:
	tY = tW + 1
	if tY < j6 {
		j4 = j4 + 4
		tV = j6
		tW = tY
		goto nB
	}
	goto ny
nC:
	m.StepsLeft = b - 1
	Fn1062(m, j5)
	a = m.M
	b = m.StepsLeft
	CS = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	j6 = CS
	goto nD
nz:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto nA
df:
	bK = 0
	base.MemoryFill(m, d, bK, int32(232))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = bK
	t0 = 2
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = t0
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 9
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = 30064771072
	CU = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(CU)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = -2
	CV = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+76)) = uint16(CV)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bK
	t1 = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(t1)
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(bK)
	t2 = 25879776
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t2
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(t1)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t0
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(bK)
	u5 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = u5
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = u5
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 25543456
	t3 = d + 184
	CW = m.G0
	fR = CW - 32
	m.G0 = fR
	t4 = *(*int32)(unsafe.Add(a, _consts[10]))
	if t4 == 0 {
		goto nE
	}
	j7 = t4
nF:
	if t3 == j7 {
		goto nG
	}
	j8 = d + 188
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	if CY != 2 {
		goto aG
	}
	dF = *(*int32)(unsafe.Add(a, uint32(t3)+28))
	if dF == 0 {
		goto aG
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	t5 = 0
	if base.B2i32(j9 == t5)|base.B2i32(j9 == 25542640) == t5 {
		goto nH
	}
nI:
	ka = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	t6 = 0
	if base.B2i32(ka == t6)|base.B2i32(ka == 25542640) == t6 {
		goto nJ
	}
nK:
	if dF == 25542640 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
aG:
	CZ = 0
	*(*uint8)(unsafe.Add(a, uint32(j8))) = uint8(CZ)
	m.StepsLeft = b - 1
	Fn8478(m, j8, j7+4)
	a = m.M
	b = m.StepsLeft
nG:
	m.G0 = fR + 32
	goto aJ
nE:
	*(*int32)(unsafe.Add(a, uint32(fR)+28)) = 0
	m.StepsLeft = b - 1
	CX = Fn8475(m, fR+28)
	a = m.M
	b = m.StepsLeft
	j7 = CX
	goto nF
nH:
	m.StepsLeft = b - 1
	Fn1062(m, j9)
	a = m.M
	b = m.StepsLeft
	goto nI
nJ:
	m.StepsLeft = b - 1
	Fn1062(m, ka)
	a = m.M
	b = m.StepsLeft
	goto nK
dg:
	t8 = t7
	goto dh
di:
	cI = C0
	goto dj
dk:
	uc = cI
	goto dl
dm:
	kc = kb
	goto dn
do:
	ue = ud
	goto dp
dq:
	uh = fS
	goto dr
ds:
	kd = uh
	goto dt
du:
	ul = ud
	goto dv
dw:
	fV = C4
	goto dx
dy:
	un = aF
	goto dz
dA:
	ke = un
	goto dB
dC:
	ur = fU
	goto dD
dE:
	kf = ur
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(fX)+28)) = 0
	m.StepsLeft = b - 1
	C8 = Fn8475(m, fX+28)
	a = m.M
	b = m.StepsLeft
	kg = C8
	goto dH
dJ:
	m.StepsLeft = b - 1
	Fn1062(m, ki)
	a = m.M
	b = m.StepsLeft
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn1062(m, kj)
	a = m.M
	b = m.StepsLeft
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn1062(m, kk)
	a = m.M
	b = m.StepsLeft
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn1062(m, kl)
	a = m.M
	b = m.StepsLeft
	goto dQ
dR:
	if km != 25542640 {
		goto nL
	}
nM:
	*(*int32)(unsafe.Add(a, uint32(g)+480)) = 0
	goto dS
nL:
	m.StepsLeft = b - 1
	Fn1062(m, km)
	a = m.M
	b = m.StepsLeft
	goto nM
dT:
	if kn != 25542640 {
		goto nN
	}
nO:
	*(*int32)(unsafe.Add(a, uint32(g)+468)) = 0
	goto dU
nN:
	m.StepsLeft = b - 1
	Fn1062(m, kn)
	a = m.M
	b = m.StepsLeft
	goto nO
dV:
	ko = *(*int32)(unsafe.Add(a, uint32(g)+436))
	if ko == 0 {
		goto aM
	}
	De = *(*int32)(unsafe.Add(a, uint32(ko)))
	Df = *(*int32)(unsafe.Add(a, uint32(De)+4))
	m.StepsLeft = b - 1
	m.T0[Df].(func(*base.Module, int32))(m, ko)
	a = m.M
	b = m.StepsLeft
	goto aM
dW:
	kp = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	uE = 0
	if base.B2i32(kp == uE)|base.B2i32(kp == 25542640) == uE {
		goto nP
	}
nQ:
	uF = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if 0 < uF {
		goto nR
	}
nS:
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if Di == 0 {
		goto cD
	}
	uK = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if uK == 25542640 {
		goto cD
	}
	m.StepsLeft = b - 1
	Fn1062(m, uK)
	a = m.M
	b = m.StepsLeft
cD:
	if bs != 25542640 {
		goto nT
	}
nU:
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = 0
	goto dX
nP:
	m.StepsLeft = b - 1
	Fn1062(m, kp)
	a = m.M
	b = m.StepsLeft
	goto nQ
nR:
	kq = 0
	uG = uF
	uH = 0
nV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(Dg+kq)))
	uI = 0
	if base.B2i32(kr == uI)|base.B2i32(kr == 25542640) == uI {
		goto nW
	}
	ks = uG
nX:
	uJ = uH + 1
	if uJ < ks {
		kq = kq + 4
		uG = ks
		uH = uJ
		goto nV
	}
	goto nS
nW:
	m.StepsLeft = b - 1
	Fn1062(m, kr)
	a = m.M
	b = m.StepsLeft
	Dh = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ks = Dh
	goto nX
nT:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto nU
dY:
	kt = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	uL = 0
	if base.B2i32(kt == uL)|base.B2i32(kt == 25542640) == uL {
		goto nY
	}
nZ:
	uM = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if 0 < uM {
		goto n0
	}
n1:
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	if Dl == 0 {
		goto cE
	}
	uR = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if uR == 25542640 {
		goto cE
	}
	m.StepsLeft = b - 1
	Fn1062(m, uR)
	a = m.M
	b = m.StepsLeft
cE:
	if bt != 25542640 {
		goto n2
	}
n3:
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = 0
	goto dZ
nY:
	m.StepsLeft = b - 1
	Fn1062(m, kt)
	a = m.M
	b = m.StepsLeft
	goto nZ
n0:
	ku = 0
	uN = uM
	uO = 0
n4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(Dj+ku)))
	uP = 0
	if base.B2i32(kv == uP)|base.B2i32(kv == 25542640) == uP {
		goto n5
	}
	kw = uN
n6:
	uQ = uO + 1
	if uQ < kw {
		ku = ku + 4
		uN = kw
		uO = uQ
		goto n4
	}
	goto n1
n5:
	m.StepsLeft = b - 1
	Fn1062(m, kv)
	a = m.M
	b = m.StepsLeft
	Dk = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	kw = Dk
	goto n6
n2:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	goto n3
}
