//go:build !arm64 && !amd64

package p67

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p66"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gk, f, aP, gl, bS, bT, aQ, bU, Z, bV, bW, bX, gm, gn, h, u int32
	var bY, gp, bZ, aR, b0, gq, b1, b2, gr, gs, aS, gt, gu, F, gv, b3 int32
	var aT, G, b4, v, b5, b6, b7, aU, b8, b9, ca, gw, gx, cb, cc, aV int32
	var cd, ce, cf, cg, ch, gy, ci, aa, w, cj, ck, gz, aW, aX, ab, cl int32
	var cm, gA, gB, cn, co, cp, cq, cr, aY, gC, H, I, ac, gD, aZ, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, ad, c, gN, gO, gP, J, cs, a0 int32
	var ct, ae, cu, cv, cw, cx, a1, cy, cz, cA, gQ, cB, cC, cD, cE, cF int32
	var a2, a3, a4, cG, gR, cH, cI, cJ, a5, a6, cK, gS, gT, cL, cM, gU int32
	var gV, af, gW, cN, K, gX, x, L, ag, gY, a7, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, a8, g9, N, ha, hb, cO, hc, a9, cP, cQ, hd int32
	var cR, he, hf, ba, cS, bb, bc, i, y, hg, cT, cU, hh, cV, cW, hi int32
	var cX, cY, ah, j, ai, hj, hk, z, cZ, c0, c1, O, bd, c2, c3, c4 int32
	var c5, c6, c7, hl, be, c8, hm, hn, aj, ho, c9, hp, da, hq, hr, hs int32
	var bf, ht, k, db, hu, dc, bg, dd, hv, de, bh, df, ak, al, am, hw int32
	var dg, bi, dh, l, an, p, q, di, dj, hx, dk, bj, dl, hy, dm, dn int32
	var hz, hA, bk, hB, hC, P, hD, do, bl, Q, dp, A, dq, dr, ds, bm int32
	var dt, du, dv, hE, hF, dw, dx, bn, dy, dz, dA, dB, dC, hG, dD, ao int32
	var B, dE, dF, hH, bo, bp, ap, dG, dH, hI, hJ, dI, dJ, dK, dL, dM int32
	var bq, hK, R, dN, hL, br, dO, d, hM, hN, hO, S, dP, bs, dQ, aq int32
	var dR, dS, dT, dU, bt, dV, dW, dX, hP, dY, dZ, d0, d1, d2, bu, bv int32
	var bw, d3, hQ, d4, d5, d6, bx, by, d7, hR, hS, d8, d9, hT, hU, ar int32
	var hV, g, ea, hW, eb, as, ec, hX, bz, ed, hY, ee, ef, eg, hZ, bA int32
	var eh, h0, ei, ej, h1, h2, h3, h4, h5, ek, el, em, h6, at, h7, en int32
	var r, eo, T, au, ep, bB, h8, h9, ia, ib, ic, id, ie, ig, ih, eq int32
	var U, ii, ij, V, av, ik, bC, il, im, in, io, ip, iq, ir, is, it int32
	var er, es, et, eu, iu, iv, iw, ix, ev, iy, iz, iA, ew, ex, ey, aw int32
	var ez, iB, eA, eB, ax, eC, bD, iC, eD, ay, az, W, C, eE, bE, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, bF, eF, e, iM, iN, iO, X, eG int32
	var bG, eH, aA, eI, eJ, eK, eL, bH, eM, eN, eO, iP, eP, eQ, eR, eS int32
	var eT, bI, bJ, bK, eU, iQ, eV, eW, eX, bL, bM, eY, iR, iS, eZ, e0 int32
	var iT, iU, aB, iV, Y, aC, iW, bN, iX, iY, iZ, i0, i1, i2, i3, i4 int32
	var i5, e1, e2, e3, e4, e5, aD, e6, i6, e7, e8, aE, e9, D int32
	var n, fa, fb, fc, fd, aF, fe, ff, fg, fh, fi, fj, s, aG, fk, aH int64
	var fl, fm, fn, fo, aI, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, i7, bO, E, bP, i8, i9, o, fI int64
	var fJ, fK, fL, aJ, fM, fN, fO, fP, fQ, fR, t, aK, fS, aL, fT, fU int64
	var fV, fW, aM, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, ja, aN, aO, gf, bQ, gg, jb, bR, jc, jd, gh int64
	var gi, gj, je, jf, jg int64
	_, _, _, _, _, _, _, _ = gW, hm, hn, hq, hr, hs, hV, iV
	gk = m.G0
	f = gk - 16
	m.G0 = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	gl = *(*int32)(unsafe.Add(a, uint32(aP+56)))
	if gl == l2 {
		goto J
	}
	if uint32(l2) <= 7 {
		goto K
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ba = *(*int32)(unsafe.Add(a, uint32(aP&-1048576)))
	cS = 32 - l2
	bb = int32(4) << (uint(cS) % 32)
	bc = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(1)<<(uint(cS)%32)), float64(2.6666666666666665)))
	i = (int32(int64(bb)+int64(bc*24)) + 23) & -8
	if base.B2i32(ba == 0)|base.B2i32(1024 < uint32(i)) != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	hg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	cU = cT + i
	if uint32(hg) < uint32(cU) {
		goto L
	}
	cX = cU
	cY = cT
M:
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	al = cY
N:
	am = al + bc*24
	hw = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(hw+80)))
	i8 = *(*int64)(unsafe.Add(a, uint32(dg)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(am))) = i9
	bi = am + 16
	if bb != 0 {
		goto O
	}
P:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(dh+24)))
	an = *(*int32)(unsafe.Add(a, uint32(dh+32)))
	if an != 0 {
		goto Q
	}
R:
	h6 = m.G0
	at = h6 - 16
	m.G0 = at
	if an != 0 {
		goto S
	}
T:
	m.G0 = at + 16
	et = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if l&1048575 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn3416(m, et+996, l)
	a = m.M
	b = m.StepsLeft
o:
	iw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(iw+16))) = base.I64_extend_i32_u(bi)
	ix = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ix+24))) = base.I64_extend_i32_u(al)
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	jb = int64(*(*uint32)(unsafe.Add(a, uint32(ev+48))))
	bR = -541165879296
	*(*int64)(unsafe.Add(a, uint32(ev+32))) = jb | bR
	iy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(iy+40))) = base.I64_extend_i32_u(bc) | bR
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(iz+56))) = base.I64_extend_i32_u(l2) | bR
	iA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(iA+80))) = base.I64_extend_i32_u(am)
	ew = 1
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex - -64)))
	if ey == 0 {
		goto V
	}
	aw = ey
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int64(*(*uint32)(unsafe.Add(a, uint32(aw+40))))
	*(*int64)(unsafe.Add(a, uint32(aw+32))) = jc | -541165879296
	ez = *(*int32)(unsafe.Add(a, uint32(aw+56)))
	if ez != 0 {
		aw = ez
		goto W
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = iB + 16
X:
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+56))
	if eB == 0 {
		D = ew
		goto f
	}
	ax = eB
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = int64(*(*uint32)(unsafe.Add(a, uint32(ax+40))))
	*(*int64)(unsafe.Add(a, uint32(ax+32))) = jd | -541165879296
	eC = *(*int32)(unsafe.Add(a, uint32(ax+56)))
	if eC != 0 {
		ax = eC
		goto Y
	}
	D = ew
f:
	m.G0 = f + 16
	m.StepsLeft = b
	return D
u:
	if bD != bX {
		goto Z
	}
aa:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	je = int64(*(*uint32)(unsafe.Add(a, uint32(e2+48))))
	*(*int64)(unsafe.Add(a, uint32(e2+32))) = je | -541165879296
	e3 = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4 - -64)))
	if e5 == 0 {
		goto ab
	}
	aD = e5
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int64(*(*uint32)(unsafe.Add(a, uint32(aD+40))))
	*(*int64)(unsafe.Add(a, uint32(aD+32))) = jf | -541165879296
	e6 = *(*int32)(unsafe.Add(a, uint32(aD+56)))
	if e6 != 0 {
		aD = e6
		goto ac
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = i6 + 16
ad:
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+56))
	if e8 == 0 {
		D = e3
		goto f
	}
	aE = e8
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = int64(*(*uint32)(unsafe.Add(a, uint32(aE+40))))
	*(*int64)(unsafe.Add(a, uint32(aE+32))) = jg | -541165879296
	e9 = *(*int32)(unsafe.Add(a, uint32(aE+56)))
	if e9 != 0 {
		aE = e9
		goto ae
	}
	D = e3
	goto f
J:
	bS = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	bT = int32(4) << (uint(32-l2) % 32)
	if bT != 0 {
		goto af
	}
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = 24
	Z = *(*int32)(unsafe.Add(a, uint32(aQ+bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aQ+32)))
	bW = bV * bU
	bX = Z + bW
	if bV == 0 {
		bD = Z
		goto u
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aQ+56)))
	gn = m.G1
	h = Z
	u = Z
	bY = bW
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int64)(unsafe.Add(a, uint32(u)))
	if n != -506806140922 {
		goto ai
	}
	a9 = h
aj:
	cP = 24
	cQ = bY - cP
	if cQ != 0 {
		h = a9
		u = u + cP
		bY = cQ
		goto ah
	}
	bD = a9
	goto u
af:
	base.MemoryFill(m, bS, int32(0), bT)
	goto ag
ai:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(gp+80)))
	fa = *(*int64)(unsafe.Add(a, uint32(bZ)))
	fb = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	aR = 0
	fc = int64(uint64(n+498216206336) >> 32)
	if uint64(fc) <= 3 {
		goto ak
	}
	cf = -1640531527
	H = (base.I32_wrap_i64(int64(uint64(n)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(n)*cf, int32(5))) * cf
k:
	if h != u {
		goto al
	}
am:
	cO = bS + int32(uint32(H*-1640531527)>>(uint(gm)%32))<<2
	hc = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hc
	*(*int32)(unsafe.Add(a, uint32(cO))) = h
	a9 = h + 24
	goto aj
p:
	gC = *(*int32)(unsafe.Add(a, uint32(F)))
	H = (int32(uint32(gC)>>3)&1 ^ base.I32_rotl(aY, int32(5))) * -1640531527
	goto k
v:
	if uint32(v) <= uint32(w) {
		aY = aa
		goto p
	}
	cj = 1
	ck = w + cj
	if w&cj != 0 {
		goto an
	}
	aW = w
	aX = aa
ao:
	if ck == v {
		aY = aX
		goto p
	}
	ab = aW + G
	cl = aX
	cm = aW - v
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cn = 5
	co = -1640531527
	cp = (gA ^ base.I32_rotl((gB^base.I32_rotl(cl, cn))*co, cn)) * co
	cq = 2
	cr = cm + cq
	if cr != 0 {
		ab = ab + cq
		cl = cp
		cm = cr
		goto ap
	}
	aY = cp
	goto p
w:
	aa = ci
	w = (v-1)&-4 + 4
	goto v
x:
	gy = *(*int32)(unsafe.Add(a, uint32(cg+G)))
	ci = (gy ^ base.I32_rotl(ch, int32(5))) * -1640531527
	goto w
aq:
	if b7&b6 == 0 {
		ci = aV
		goto w
	}
	cg = cd
	ch = aV
	goto x
ak:
	switch base.I32_wrap_i64(fc) - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	fd = fb ^ 7237128888997146477
	aF = 13
	fe = fd + (fa ^ 8317987319222330741)
	ff = base.I64_rotl(fd, aF) ^ fe
	fg = n & 4294967295
	fh = fg ^ fb ^ 8387220255154660723
	fi = fh + (fa ^ 7816392313619706465)
	fj = ff + fi
	s = 32
	aG = 16
	fk = fi ^ base.I64_rotl(fh, aG)
	aH = 21
	fl = fk + base.I64_rotl(fe, s)
	fm = base.I64_rotl(fk, aH) ^ fl
	fn = base.I64_rotl(fj, s) ^ 255 + fm
	fo = fn ^ base.I64_rotl(fm, aG)
	aI = 17
	fp = fj ^ base.I64_rotl(ff, aI)
	fq = fp + (fl ^ fg)
	fr = fo + base.I64_rotl(fq, s)
	fs = base.I64_rotl(fo, aH) ^ fr
	ft = base.I64_rotl(fp, aF) ^ fq
	fu = fn + ft
	fv = fs + base.I64_rotl(fu, s)
	fw = fu ^ base.I64_rotl(ft, aI)
	fx = fw + fr
	fy = base.I64_rotl(fw, aF) ^ fx
	fz = fv + fy
	fA = fz ^ base.I64_rotl(fy, aI)
	fB = base.I64_rotl(fs, aG) ^ fv
	fC = fB + base.I64_rotl(fx, s)
	fD = base.I64_rotl(fA, aF) ^ (fA + fC)
	fE = base.I64_rotl(fB, aH) ^ fC
	fF = fE + base.I64_rotl(fz, s)
	fG = fF + fD
	H = base.I32_wrap_i64(base.I64_rotl(fD, aI) ^ int64(uint64(fG)>>(uint(s)%64)) ^ base.I64_rotl(base.I64_rotl(fE, aG)^fF, aH) ^ fG)
	goto k
ar:
	aS = base.I32_wrap_i64(n)
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS)))))
	if gt&1 != 0 {
		goto au
	}
	F = aS
av:
	gv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(b3) < 3 {
		goto aw
	}
	aT = gv
ax:
	if aT != 0 {
		goto ay
	}
	G = 4
az:
	b4 = 0
	v = b3 << 2
	if v == b4 {
		aa = aR
		w = b4
		goto v
	}
	b5 = int32(uint32(v-1) >> 2)
	if b5 == 0 {
		goto aA
	}
	b6 = 1
	b7 = b5 + b6
	aU = 0
	b8 = aR
	b9 = b7 & 2147483646
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = aU + G
	gw = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	gx = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = 5
	cc = -1640531527
	aV = (gw ^ base.I32_rotl((gx^base.I32_rotl(b8, cb))*cc, cb)) * cc
	cd = aU + 8
	ce = b9 - 2
	if ce != 0 {
		aU = cd
		b8 = aV
		b9 = ce
		goto aB
	}
	goto aq
at:
	gs = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))+8))
	H = gs
	goto k
as:
	b0 = base.I32_wrap_i64(n)
	gq = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = 192
	if gq&b1 == b1 {
		goto aC
	}
	b2 = 20
aD:
	gr = *(*int32)(unsafe.Add(a, uint32(b0+b2)))
	H = gr
	goto k
aC:
	b2 = 28
	goto aD
au:
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS)))))
	F = gu & -8
	goto av
aw:
	aT = F + 8
	goto ax
ay:
	G = aT
	goto az
aA:
	cg = 0
	ch = aR
	goto x
an:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(w+G))))
	aW = ck
	aX = (gz ^ base.I32_rotl(aa, int32(5))) * -1640531527
	goto ao
al:
	fH = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(fH) < 18446743571198377984 {
		goto g
	}
	I = base.I32_wrap_i64(fH)
	ac = I & -1048576
	gD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gD != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	gE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	if gE == 0 {
		goto g
	}
	gF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(gF)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto g
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if gG == 1 {
		goto aE
	}
aF:
	gK = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, gK, I, gM)
	a = m.M
	b = m.StepsLeft
g:
	i7 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h))) = i7
	ad = u + 8
	bO = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = -523986010112
	if uint64(bO) < 18446743571198377984 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bO)&-1048576)))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if gN != 1 {
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gO == ad {
		goto aG
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gP == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = -2
	a0 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ct = a0 * -480352335
	if uint32(ct) <= 1 {
		goto aH
	}
	ae = ct & cs
aI:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cv = int32(uint32(ae) >> (uint(cu) % 32))
	cw = cv << 2
	cx = J + cw
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if a1 == 0 {
		goto b
	}
	cy = 32 - cu
	if J != 0 {
		goto aJ
	}
	cz = 0
aK:
	cA = J + cz<<2
	if ae == a1&-2 {
		goto aL
	}
aM:
	cB = -1
	cC = int32(int64(cB<<(uint(cy)%32)) ^ int64(cB))
	cD = cC & (cv + 1)
	cE = J + cD<<2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF == 0 {
		goto b
	}
	a2 = 2
	a3 = cF
	a4 = cD
	cG = cE
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == a3&-2 {
		goto aO
	}
aP:
	cH = (a2 + a4) & cC
	cI = J + cH<<2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ != 0 {
		a2 = a2 + 1
		a3 = cJ
		a4 = cH
		cG = cI
		goto aN
	}
b:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bO
	cN = 8
	K = h + cN
	gX = m.G0
	x = gX - 16
	m.G0 = x
	E = *(*int64)(unsafe.Add(a, uint32(K)))
	if uint64(E) < 18446743571198377984 {
		goto h
	}
	L = base.I32_wrap_i64(E)
	ag = L & -1048576
	gY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gY != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)+8))))
	if gZ == 0 {
		goto h
	}
	g0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(g0)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto h
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	if g1 == 1 {
		goto aQ
	}
aR:
	g6 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, g6, L, g8)
	a = m.M
	b = m.StepsLeft
h:
	bP = *(*int64)(unsafe.Add(a, uint32(f+cN)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bP
	if uint64(bP) < 18446743571198377984 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bP)&-1048576)))
	if a8 == 0 {
		goto y
	}
	if 18446743571198377984 <= uint64(E) {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K
	m.StepsLeft = b - 1
	Fn1422(m, a8, a8, x+8, 19)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = x + 16
	goto am
aE:
	gH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+68))
	gJ = *(*int32)(unsafe.Add(a, uint32(gn+172)))
	if gI != gJ {
		goto g
	}
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
aH:
	ae = cs
	goto aI
aJ:
	cz = int32(1) << (uint(cy) % 32)
	goto aK
z:
	if uint32(a5) < 2 {
		goto b
	}
	if a5&1 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
aV:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = 1
	cM = gT - cL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cM
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gV != 0 {
		goto aW
	}
	af = 0
aX:
	if base.B2i32(uint32(af) < 5)|base.B2i32(uint32(int32(uint32(af)>>2)) < uint32(cM)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	gW = Fn1135(m, c, int32(uint32(af)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
aL:
	gQ = *(*int32)(unsafe.Add(a, uint32(cw+cA)))
	if gQ == a0 {
		a5 = a1
		a6 = cx
		goto z
	}
	goto aM
aO:
	gR = *(*int32)(unsafe.Add(a, uint32(cA+a4<<2)))
	if gR == a0 {
		a5 = a3
		a6 = cG
		goto z
	}
	goto aP
aU:
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cK
	gS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gS + cK
	goto aV
aW:
	af = cL << (uint(32-gU) % 32)
	goto aX
aQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+68))
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+172)))
	if g3 != g5 {
		goto h
	}
	goto aR
y:
	if uint64(E) < 18446743571198377984 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if N == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = K
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(N)+273)))
	if ha != 1 {
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if K == hb {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn1413(m, N, x+12)
	a = m.M
	b = m.StepsLeft
	goto d
aS:
	g9 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if g9 != 0 {
		goto d
	}
	goto aT
aY:
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = 0
	goto d
K:
	if l1 != 0 {
		goto aZ
	}
a0:
	D = 0
	goto f
aZ:
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = hd + cR
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	he = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = he - cR
	goto a0
n:
	ah = 0
	j = hf + 996
	ai = base.B2i32(ba != ah)
	if 1044481 <= uint32(i) {
		goto a1
	}
	if uint32(i) <= 4080 {
		goto a2
	}
	z = (i + 4095) & 2093056
	cZ = 28 - base.I32_clz(z-1)
	m.StepsLeft = b - 1
	c0 = Fn3409(m, j, z, cZ, 16, ai)
	a = m.M
	b = m.StepsLeft
	if c0 == 0 {
		goto a3
	}
	O = c0
a4:
	bd = O & -1048576
	c2 = int32(uint32(O)>>15) & 28
	c3 = bd | c2
	c4 = 1
	c5 = 12
	c6 = int32(uint32(O) >> (uint(c5) % 32))
	c7 = c4 << (uint(c6) % 32)
	hl = *(*int32)(unsafe.Add(a, uint32(c3)+52))
	*(*int32)(unsafe.Add(a, uint32(c3)+52)) = int32(int64(c7) | int64(hl))
	be = c6&255 + int32(uint32(z)>>(uint(c5)%32)) - c4
	c8 = int32(uint32(be) >> 5)
	if uint32(be) < 256 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn10874(m, c8, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	hh = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if hh != 99 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	cW = cV + i
	hi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(hi) < uint32(cW) {
		goto n
	}
	cX = cW
	cY = cV
	goto M
q:
	if ak != 0 {
		al = ak
		goto N
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	D = ah
	goto f
a1:
	m.StepsLeft = b - 1
	hj = Fn3407(m, j, i, ai, 0)
	a = m.M
	b = m.StepsLeft
	ak = hj
	goto q
a2:
	m.StepsLeft = b - 1
	hk = Fn3408(m, j, i, ai, 0)
	a = m.M
	b = m.StepsLeft
	ak = hk
	goto q
A:
	ak = df
	goto q
a3:
	m.StepsLeft = b - 1
	c1 = Fn3410(m, j, z, cZ, ai)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		df = ah
		goto A
	}
	O = c1
	goto a4
r:
	df = O
	goto A
a5:
	hm = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bd+c8<<2)+84)), base.Ui32(int32(1)<<(uint(be)%32))))
	if ba != ah {
		goto a6
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hq = 48
	hr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(da)+48))))
	hs = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(da)+48)), base.Ui32(z)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(bf)+136))
	if ht != 0 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	hu = *(*int32)(unsafe.Add(a, uint32(k)+60))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if dc == -1 {
		goto a7
	}
	bg = dc
a8:
	if uint32(bg) <= uint32(db) {
		goto a9
	}
	dd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+72))))
	hv = *(*int32)(unsafe.Add(a, uint32(k)+84))
	de = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if de == -1 {
		goto ba
	}
	bh = de
bb:
	if uint32(dd) < uint32(bh) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3485(m, bf, k, 29, dd, bh)
	a = m.M
	b = m.StepsLeft
s:
	goto r
a6:
	hn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bd+c2)+116)), base.Ui32(c7)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[1])))
	c9 = ho + z
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[1]))) = c9
	hp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	if uint32(c9) <= uint32(hp<<3) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3683(m, aj+4992)
	a = m.M
	b = m.StepsLeft
	goto r
a7:
	bg = hu
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn3485(m, bf, k, 5, db, bg)
	a = m.M
	b = m.StepsLeft
	goto r
ba:
	bh = hv
	goto bb
O:
	base.MemoryFill(m, bi, int32(0), bb)
	goto P
Q:
	p = l + 8
	q = al
	di = an * 24
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = p - 8
	o = *(*int64)(unsafe.Add(a, uint32(dj)))
	if o != -506806140922 {
		goto bd
	}
	ek = q
be:
	el = 24
	em = di - el
	if em != 0 {
		p = p + el
		q = ek
		di = em
		goto bc
	}
	goto R
bd:
	hx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(hx+80)))
	fI = *(*int64)(unsafe.Add(a, uint32(dk)))
	fJ = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	bj = 0
	fK = int64(uint64(o+498216206336) >> 32)
	if uint64(fK) <= 3 {
		goto bf
	}
	dA = -1640531527
	R = (base.I32_wrap_i64(int64(uint64(o)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(o)*dA, int32(5))) * dA
l:
	dN = bi + int32(uint32(R*-1640531527)>>(uint(l2)%32))<<2
	hL = *(*int32)(unsafe.Add(a, uint32(dN)))
	ja = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ja
	aN = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = -523986010112
	br = q + 8
	if 18446743571198377984 <= uint64(aN) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(br))) = aN
B:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = hL
	*(*int32)(unsafe.Add(a, uint32(dN))) = q
	ek = q + 24
	goto be
t:
	hK = *(*int32)(unsafe.Add(a, uint32(P)))
	R = (int32(uint32(hK)>>3)&1 ^ base.I32_rotl(bq, int32(5))) * -1640531527
	goto l
C:
	if uint32(A) <= uint32(B) {
		bq = ao
		goto t
	}
	dE = 1
	dF = B + dE
	if B&dE != 0 {
		goto bh
	}
	bo = B
	bp = ao
bi:
	if dF == A {
		bq = bp
		goto t
	}
	ap = bo + Q
	dG = bp
	dH = bo - A
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ap+1))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	dI = 5
	dJ = -1640531527
	dK = (hI ^ base.I32_rotl((hJ^base.I32_rotl(dG, dI))*dJ, dI)) * dJ
	dL = 2
	dM = dH + dL
	if dM != 0 {
		ap = ap + dL
		dG = dK
		dH = dM
		goto bj
	}
	bq = dK
	goto t
D:
	ao = dD
	B = (A-1)&-4 + 4
	goto C
E:
	hG = *(*int32)(unsafe.Add(a, uint32(dB+Q)))
	dD = (hG ^ base.I32_rotl(dC, int32(5))) * -1640531527
	goto D
bk:
	if ds&dr == 0 {
		dD = bn
		goto D
	}
	dB = dy
	dC = bn
	goto E
bf:
	switch base.I32_wrap_i64(fK) - 1 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	default:
	}
	fL = fJ ^ 7237128888997146477
	aJ = 13
	fM = fL + (fI ^ 8317987319222330741)
	fN = base.I64_rotl(fL, aJ) ^ fM
	fO = o & 4294967295
	fP = fO ^ fJ ^ 8387220255154660723
	fQ = fP + (fI ^ 7816392313619706465)
	fR = fN + fQ
	t = 32
	aK = 16
	fS = fQ ^ base.I64_rotl(fP, aK)
	aL = 21
	fT = fS + base.I64_rotl(fM, t)
	fU = base.I64_rotl(fS, aL) ^ fT
	fV = base.I64_rotl(fR, t) ^ 255 + fU
	fW = fV ^ base.I64_rotl(fU, aK)
	aM = 17
	fX = fR ^ base.I64_rotl(fN, aM)
	fY = fX + (fT ^ fO)
	fZ = fW + base.I64_rotl(fY, t)
	f0 = base.I64_rotl(fW, aL) ^ fZ
	f1 = base.I64_rotl(fX, aJ) ^ fY
	f2 = fV + f1
	f3 = f0 + base.I64_rotl(f2, t)
	f4 = f2 ^ base.I64_rotl(f1, aM)
	f5 = f4 + fZ
	f6 = base.I64_rotl(f4, aJ) ^ f5
	f7 = f3 + f6
	f8 = f7 ^ base.I64_rotl(f6, aM)
	f9 = base.I64_rotl(f0, aK) ^ f3
	ga = f9 + base.I64_rotl(f5, t)
	gb = base.I64_rotl(f8, aJ) ^ (f8 + ga)
	gc = base.I64_rotl(f9, aL) ^ ga
	gd = gc + base.I64_rotl(f7, t)
	ge = gd + gb
	R = base.I32_wrap_i64(base.I64_rotl(gb, aM) ^ int64(uint64(ge)>>(uint(t)%64)) ^ base.I64_rotl(base.I64_rotl(gc, aK)^gd, aL) ^ ge)
	goto l
bl:
	bk = base.I32_wrap_i64(o)
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	if hB&1 != 0 {
		goto bo
	}
	P = bk
bp:
	hD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	do = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(do) < 3 {
		goto bq
	}
	bl = hD
br:
	if bl != 0 {
		goto bs
	}
	Q = 4
bt:
	dp = 0
	A = do << 2
	if A == dp {
		ao = bj
		B = dp
		goto C
	}
	dq = int32(uint32(A-1) >> 2)
	if dq == 0 {
		goto bu
	}
	dr = 1
	ds = dq + dr
	bm = 0
	dt = bj
	du = ds & 2147483646
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = bm + Q
	hE = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = 5
	dx = -1640531527
	bn = (hE ^ base.I32_rotl((hF^base.I32_rotl(dt, dw))*dx, dw)) * dx
	dy = bm + 8
	dz = du - 2
	if dz != 0 {
		bm = dy
		dt = bn
		du = dz
		goto bv
	}
	goto bk
bn:
	hA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))+8))
	R = hA
	goto l
bm:
	dl = base.I32_wrap_i64(o)
	hy = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = 192
	if hy&dm == dm {
		goto bw
	}
	dn = 20
bx:
	hz = *(*int32)(unsafe.Add(a, uint32(dl+dn)))
	R = hz
	goto l
bw:
	dn = 28
	goto bx
bo:
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	P = hC & -8
	goto bp
bq:
	bl = P + 8
	goto br
bs:
	Q = bl
	goto bt
bu:
	dB = 0
	dC = bj
	goto E
bh:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(B+Q))))
	bo = dF
	bp = (hH ^ base.I32_rotl(ao, int32(5))) * -1640531527
	goto bi
bg:
	dO = base.I32_wrap_i64(aN) & -1048576
	d = *(*int32)(unsafe.Add(a, uint32(dO)))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if hM != 1 {
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if hN == p {
		goto by
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hO == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dP = -2
	bs = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dQ = bs * -480352335
	if uint32(dQ) <= 1 {
		goto bz
	}
	aq = dQ & dP
bA:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dS = int32(uint32(aq) >> (uint(dR) % 32))
	dT = dS << 2
	dU = S + dT
	bt = *(*int32)(unsafe.Add(a, uint32(dU)))
	if bt == 0 {
		goto c
	}
	dV = 32 - dR
	if S != 0 {
		goto bB
	}
	dW = 0
bC:
	dX = S + dW<<2
	if aq == bt&-2 {
		goto bD
	}
bE:
	dY = -1
	dZ = int32(int64(dY<<(uint(dV)%32)) ^ int64(dY))
	d0 = dZ & (dS + 1)
	d1 = S + d0<<2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 == 0 {
		goto c
	}
	bu = 2
	bv = d2
	bw = d0
	d3 = d1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == bv&-2 {
		goto bG
	}
bH:
	d4 = (bu + bw) & dZ
	d5 = S + d4<<2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if d6 != 0 {
		bu = bu + 1
		bv = d6
		bw = d4
		d3 = d5
		goto bF
	}
c:
	*(*int64)(unsafe.Add(a, uint32(br))) = aN
	g = *(*int32)(unsafe.Add(a, uint32(dO)))
	if g == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = br
	ea = f + 8
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if hW != 1 {
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+256))
	ec = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if ec != 0 {
		goto bI
	}
bJ:
	eg = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if eg != 0 {
		goto bK
	}
bL:
	h1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if h1 != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(h4) < uint32(h5) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 19)
	a = m.M
	b = m.StepsLeft
m:
	goto B
by:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto c
bz:
	aq = dP
	goto bA
bB:
	dW = int32(1) << (uint(dV) % 32)
	goto bC
F:
	if uint32(bx) < 2 {
		goto c
	}
	if bx&1 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
bP:
	hS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d8 = 1
	d9 = hS - d8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d9
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hU != 0 {
		goto bQ
	}
	ar = 0
bR:
	if base.B2i32(uint32(ar) < 5)|base.B2i32(uint32(int32(uint32(ar)>>2)) < uint32(d9)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	hV = Fn1135(m, d, int32(uint32(ar)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
bD:
	hP = *(*int32)(unsafe.Add(a, uint32(dT+dX)))
	if hP == bs {
		bx = bt
		by = dU
		goto F
	}
	goto bE
bG:
	hQ = *(*int32)(unsafe.Add(a, uint32(dX+bw<<2)))
	if hQ == bs {
		bx = bv
		by = d3
		goto F
	}
	goto bH
bO:
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(by))) = d7
	hR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hR + d7
	goto bP
bQ:
	ar = d8 << (uint(32-hT) % 32)
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	hX = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bz = hX
	ed = ec << 2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(eb-hY) <= 1048575 {
		goto m
	}
	ee = 4
	ef = ed - ee
	if ef != 0 {
		bz = bz + ee
		ed = ef
		goto bT
	}
	goto bJ
bK:
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+80))
	bA = hZ
	eh = eg << 2
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(eb-h0) <= 1048575 {
		goto m
	}
	ei = 4
	ej = eh - ei
	if ej != 0 {
		bA = bA + ei
		eh = ej
		goto bU
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	h2 = Fn1535(m, g, g+28)
	a = m.M
	b = m.StepsLeft
	if h2 == 0 {
		goto bS
	}
	goto bN
S:
	h7 = m.G1
	en = h7 + 172
	r = l + 8
	eo = an * 24
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(aO) < 18446743571198377984 {
		goto e
	}
	T = base.I32_wrap_i64(aO)
	au = T & -1048576
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	if ep == 0 {
		goto bW
	}
	U = ep
bX:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = r
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(U)+273)))
	if ii != 1 {
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if ij == r {
		goto bY
	}
	m.StepsLeft = b - 1
	Fn1413(m, U, at+12)
	a = m.M
	b = m.StepsLeft
e:
	gg = *(*int64)(unsafe.Add(a, uint32(r-8)))
	if uint64(gg) < 18446743571198377984 {
		goto i
	}
	V = base.I32_wrap_i64(gg)
	av = V & -1048576
	ik = *(*int32)(unsafe.Add(a, uint32(av)))
	if ik != 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(av)+32))
	il = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC)+8))))
	if il == 0 {
		goto i
	}
	im = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(V)>>6)&16380-192)))))
	if int32(uint32(im)>>(uint(int32(uint32(V)>>3))%32))&1 != 0 {
		goto i
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	if in == 1 {
		goto bZ
	}
b0:
	ir = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	it = *(*int32)(unsafe.Add(a, uint32(is<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, ir, V, it)
	a = m.M
	b = m.StepsLeft
i:
	er = 24
	es = eo - er
	if es != 0 {
		r = r + er
		eo = es
		goto bV
	}
	goto T
bW:
	bB = *(*int32)(unsafe.Add(a, uint32(au)+32))
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)+8))))
	if h8 == 0 {
		goto e
	}
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au+int32(uint32(T)>>6)&16380-192)))))
	if int32(uint32(h9)>>(uint(int32(uint32(T)>>3))%32))&1 != 0 {
		bQ = aO
		goto G
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+16)))
	if ia == 1 {
		goto b1
	}
b2:
	ie = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(T&-4096)+4)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, ie, T, ih)
	a = m.M
	b = m.StepsLeft
	gf = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(gf) < 18446743571198377984 {
		goto e
	}
	bQ = gf
G:
	eq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bQ)&-1048576)))
	if eq == 0 {
		goto e
	}
	U = eq
	goto bX
b1:
	ib = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+68))
	id = *(*int32)(unsafe.Add(a, uint32(en)))
	if ic != id {
		bQ = aO
		goto G
	}
	goto b2
bY:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = 0
	goto e
bZ:
	io = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+68))
	iq = *(*int32)(unsafe.Add(a, uint32(en)))
	if ip != iq {
		goto i
	}
	goto b0
U:
	eu = l & -1048576
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+8)))
	if iu != 2 {
		goto o
	}
	iv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eu+int32(uint32(l)>>17)&4)+192))))
	if int32(uint32(iv)>>(uint(int32(uint32(l)>>14))%32))&1 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3417(m, et+996, l)
	a = m.M
	b = m.StepsLeft
	goto o
V:
	eA = ex + 16
	goto X
Z:
	iC = m.G1
	eD = iC + 172
	ay = bD
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = ay + 8
	gh = *(*int64)(unsafe.Add(a, uint32(az)))
	if uint64(gh) < 18446743571198377984 {
		goto a
	}
	W = base.I32_wrap_i64(gh)
	C = W & -1048576
	eE = *(*int32)(unsafe.Add(a, uint32(C)))
	if eE == 0 {
		goto b4
	}
	e = eE
b5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if iM != 1 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if iN == az {
		goto b6
	}
	iO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if iO == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = -2
	bG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	eH = bG * -480352335
	if uint32(eH) <= 1 {
		goto b7
	}
	aA = eH & eG
b8:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	eJ = int32(uint32(aA) >> (uint(eI) % 32))
	eK = eJ << 2
	eL = X + eK
	bH = *(*int32)(unsafe.Add(a, uint32(eL)))
	if bH == 0 {
		goto a
	}
	eM = 32 - eI
	if X != 0 {
		goto b9
	}
	eN = 0
ca:
	eO = X + eN<<2
	if aA == bH&-2 {
		goto cb
	}
cc:
	eP = -1
	eQ = int32(int64(eP<<(uint(eM)%32)) ^ int64(eP))
	eR = eQ & (eJ + 1)
	eS = X + eR<<2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if eT == 0 {
		goto a
	}
	bI = 2
	bJ = eT
	bK = eR
	eU = eS
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == bJ&-2 {
		goto ce
	}
cf:
	eV = (bI + bK) & eQ
	eW = X + eV<<2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	if eX != 0 {
		bI = bI + 1
		bJ = eX
		bK = eV
		eU = eW
		goto cd
	}
a:
	gj = *(*int64)(unsafe.Add(a, uint32(ay)))
	if uint64(gj) < 18446743571198377984 {
		goto j
	}
	Y = base.I32_wrap_i64(gj)
	aC = Y & -1048576
	iW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if iW != 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	iX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN)+8))))
	if iX == 0 {
		goto j
	}
	iY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC+int32(uint32(Y)>>6)&16380-192)))))
	if int32(uint32(iY)>>(uint(int32(uint32(Y)>>3))%32))&1 != 0 {
		goto j
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	if iZ == 1 {
		goto cg
	}
ch:
	i3 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y&-4096)+4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, i3, Y, i5)
	a = m.M
	b = m.StepsLeft
j:
	e1 = ay + 24
	if e1 != bX {
		ay = e1
		goto b3
	}
	goto aa
b4:
	bE = *(*int32)(unsafe.Add(a, uint32(C)+32))
	iD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)+8))))
	if iD == 0 {
		goto a
	}
	iE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(W)>>6)&16380-192)))))
	if int32(uint32(iE)>>(uint(int32(uint32(W)>>3))%32))&1 != 0 {
		bF = C
		goto H
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+16)))
	if iF == 1 {
		goto ci
	}
cj:
	iJ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(W&-4096)+4)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, iJ, W, iL)
	a = m.M
	b = m.StepsLeft
	gi = *(*int64)(unsafe.Add(a, uint32(az)))
	if uint64(gi) < 18446743571198377984 {
		goto a
	}
	bF = base.I32_wrap_i64(gi) & -1048576
H:
	eF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if eF == 0 {
		goto a
	}
	e = eF
	goto b5
ci:
	iG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+68))
	iI = *(*int32)(unsafe.Add(a, uint32(eD)))
	if iH != iI {
		bF = C
		goto H
	}
	goto cj
b6:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto a
b7:
	aA = eG
	goto b8
b9:
	eN = int32(1) << (uint(eM) % 32)
	goto ca
I:
	if uint32(bL) < 2 {
		goto a
	}
	if bL&1 != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
cl:
	iS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eZ = 1
	e0 = iS - eZ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e0
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	iU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iU != 0 {
		goto cm
	}
	aB = 0
cn:
	if base.B2i32(uint32(aB) < 5)|base.B2i32(uint32(int32(uint32(aB)>>2)) < uint32(e0)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iV = Fn1135(m, e, int32(uint32(aB)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
cb:
	iP = *(*int32)(unsafe.Add(a, uint32(eK+eO)))
	if iP == bG {
		bL = bH
		bM = eL
		goto I
	}
	goto cc
ce:
	iQ = *(*int32)(unsafe.Add(a, uint32(eO+bK<<2)))
	if iQ == bG {
		bL = bJ
		bM = eU
		goto I
	}
	goto cf
ck:
	eY = 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eY
	iR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = iR + eY
	goto cl
cm:
	aB = eZ << (uint(32-iT) % 32)
	goto cn
cg:
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+68))
	i2 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if i1 != i2 {
		goto j
	}
	goto ch
ab:
	e7 = e4 + 16
	goto ad
}
func Fn1951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var az, bu, b, bv, I, bw, e, bx, J, aA, K, by, bz, bA, w, bB int32
	var bC, bD, aB, L, bE, bF, s, bG, bH, bI, bJ, bK, N, O, bL, aC int32
	var bM, x, bN, bO, y, z, P, bP, Q, bQ, bR, l, bS, R, aD, bT int32
	var S, bU, T, aE, bV, U, aF, aG, bW, bX, V, bY, aH, aI, W, bZ int32
	var b0, b1, b2, aJ, b3, b4, b5, aK, aL, b6, b7, b8, aM, b9, ca, cb int32
	var aN, cc, X, cd, n, ce, Y, aO, cf, Z, cg, aa, aP, ch, ab, aQ int32
	var aR, ci, cj, ac, ad, t, ck, cl, aS, cm, o, aT, cn, co, cp, cq int32
	var cr, cs, h, ae, ct, aU, cu, aV, af, cv, cw, aW, aX, cx, cy, aY int32
	var cz, aZ, a0, cA, cB, a1, cC, i, cD, cE, cF, ag, a2, cG, cH, ah int32
	var A, cI, ai, cJ, a3, cK, cL, cM, a4, cN, cO, f, cP, aj, a5, ak int32
	var cQ, cR, cS, B, cT, cU, cV, a6, al, cW, cX, u, cY, cZ, c0, c1 int32
	var c2, am, an, c3, a7, c4, C, c5, c6, a8, c7, c8, c9, da, db, dc int32
	var dd, ao, de, a9, p, df, dg, dh, di, q, dj, ba, j, ap, dk, aq int32
	var ar, bb, as, dl, at, au, bc, bd, dm, dn, do, dp, D, E, F, dq int32
	var dr, ds, dt, be, du, dv, dw, bf, G, dx, dy, dz, dA, dB, bg, bh int32
	var H, dC, dD, dE, bi, dF, dG, dH, dI, dJ, av, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, v, aw, dT, bj, dU, dV, dW, dX, d, dY, bk, bl int32
	var bm, dZ, d0, d1, bn, d2, d3, d4, d5, d6, d7, bo, d8, d9, ea, eb int32
	var ec, ed, ee, ax, ef, eg, g, eh, ei int32
	var ay, bp, ej, bq, ek, el, k, r, br, bs, em, en, eo, ep, bt int64
	az = 0
	bu = m.G0
	b = bu - 192
	m.G0 = b
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8 | 4
	ay = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25377960
	I = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	if bp&-4294967296 != -498216206336 {
		goto u
	}
	y = b + 40
	z = b + 32
	P = base.I32_wrap_i64(bp)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == bP {
		goto v
	}
	aH = 48
	aI = b + aH
	W = b + 24
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+1772))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	aJ = b + 72
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aK = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if aK != 0 {
		goto w
	}
x:
	m.StepsLeft = c - 1
	b6 = Fn6978(m, l0, W, l2, aJ, z)
	a = m.M
	c = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	if b6 == aM {
		goto j
	}
	ad = 1
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+4)))
	if cl&48 != 0 {
		ag = t
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if cm&48 != 0 {
		i = t
		goto e
	}
	o = t
	aT = aS
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if co != 25437567 {
		i = o
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o&-1048576)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+672))
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cq == cs {
		i = o
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if h == 0 {
		goto b
	}
	ae = h & -1048576
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ct != 0 {
		goto b
	}
	aU = ae - -64
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU+int32(uint32(h)>>6)&16380-256)))))
	aV = int32(uint32(h) >> 3)
	if int32(uint32(cu)>>(uint(aV)%32))&1 != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+8))))
	if cv != 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if cz == 1 {
		goto b
	}
	aZ = 1
	a0 = aV&131071 + aZ
	cA = 0
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU+int32(uint32(a0)>>3)&32764-256)))))
	if int32(uint32(cB)>>(uint(a0)%32))&aZ == cA {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, h)
	a = m.M
	c = m.StepsLeft
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if cC&48 == 0 {
		o = h
		aT = a1
		goto y
	}
	i = h
e:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+4)))
	if cE&48 != 0 {
		ag = i
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cF == 25436536 {
		goto A
	}
	ag = i
l:
	a2 = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if cG&a2 != 0 {
		g = a2
		goto a
	}
A:
	if ad == 0 {
		goto B
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if bq&-4294967296 != -498216206336 {
		goto f
	}
	ah = base.I32_wrap_i64(bq)
	A = *(*int32)(unsafe.Add(a, uint32(ah)))
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = *(*int32)(unsafe.Add(a, uint32(cI)))
	if base.B2i32(ai == 25515568)|base.B2i32(ai == 25515592) != 0 {
		goto g
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cJ&48 == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if a4 == 0 {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	if cN != 0 {
		goto g
	}
f:
	cO = m.G0
	f = cO - 32
	m.G0 = f
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f | 4
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 25378040
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 56
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ek
	aj = f + 24
	a5 = f + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+4)))
	if cR&48 != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	B = Fn5119(m, ak)
	a = m.M
	c = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+4)))
	if cU&48 != 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cV != 25436536 {
		goto m
	}
	a6 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 123, a6)
	a = m.M
	c = m.StepsLeft
	C = a6
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	m.G0 = f + 32
	g = C
a:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	m.G0 = b + 192
	m.StepsLeft = c
	return g
u:
	bw = m.G0
	e = bw - 32
	m.G0 = e
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e | 4
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 25378040
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 56
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ej
	J = e + 24
	aA = e + 16
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+4)))
	if bz&48 != 0 {
		goto E
	}
	m.StepsLeft = c - 1
	w = Fn5119(m, K)
	a = m.M
	c = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+4)))
	if bC&48 != 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bD != 25436536 {
		goto n
	}
	aB = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 123, aB)
	a = m.M
	c = m.StepsLeft
	x = aB
i:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	m.G0 = e + 32
	g = x
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	m.StepsLeft = c - 1
	bA = Fn1950(m, l0, aA, J, 1, 25355320)
	a = m.M
	c = m.StepsLeft
	x = bA
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	s = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = c - 1
	bJ = Fn1079(m, bI, l0, J)
	a = m.M
	c = m.StepsLeft
	if bJ != 0 {
		goto F
	}
	N = 0
G:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = L
	if L != 0 {
		goto H
	}
	aC = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aC
	if O == 0 {
		x = N
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)+792))
	*(*int32)(unsafe.Add(a, uint32(O)+792)) = bM - 1
	x = N
	goto i
F:
	m.StepsLeft = c - 1
	bK = Fn1950(m, l0, aA, J, 1, 25355320)
	a = m.M
	c = m.StepsLeft
	N = bK
	goto G
H:
	bL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aC = bL
	goto I
v:
	Q = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 673, Q, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bQ < 2 {
		g = Q
		goto a
	}
	m.StepsLeft = c - 1
	bR = Fn6741(m, l0, z)
	a = m.M
	c = m.StepsLeft
	if bR == 0 {
		goto J
	}
	l = l0 + 1128
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == bS {
		goto K
	}
L:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	S = l0 + 1104
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if S == bU {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == bV {
		goto O
	}
P:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aG
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bW == aG {
		goto Q
	}
	m.StepsLeft = c - 1
	bX = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	V = bX
o:
	if V == 0 {
		g = Q
		goto a
	}
	m.StepsLeft = c - 1
	bY = Fn1953(m, l0, l1, z, y)
	a = m.M
	c = m.StepsLeft
	g = bY
	goto a
J:
	V = 0
	goto o
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = R + 3816
	aD = *(*int32)(unsafe.Add(a, uint32(R)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	*(*int32)(unsafe.Add(a, uint32(R)+3820)) = l
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = T + 3936
	aE = *(*int32)(unsafe.Add(a, uint32(T)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+3940)) = S
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = U + 3816
	aF = *(*int32)(unsafe.Add(a, uint32(U)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF))) = l
	*(*int32)(unsafe.Add(a, uint32(U)+3820)) = l
	goto P
Q:
	V = 1
	goto o
j:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cc < 2 {
		goto R
	}
	X = 0
	m.StepsLeft = c - 1
	cd = Fn6741(m, l0, aI)
	a = m.M
	c = m.StepsLeft
	if cd == X {
		goto S
	}
	n = l0 + 1128
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == ce {
		goto T
	}
U:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	Z = l0 + 1104
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if Z == cg {
		goto V
	}
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == ch {
		goto X
	}
Y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aR
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ci == aR {
		goto Z
	}
	m.StepsLeft = c - 1
	cj = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	ac = cj
p:
	if ac == 0 {
		g = X
		goto a
	}
	ad = X
	goto k
aa:
	m.StepsLeft = c - 1
	b9 = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, W, l2, aJ, z)
	a = m.M
	c = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	if b9 == aN {
		goto j
	}
	ad = 1
	goto k
w:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL != 0 {
		goto aa
	}
	goto x
R:
	g = 0
	goto a
S:
	ac = 0
	goto p
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Y + 3816
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aO
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+3820)) = n
	goto U
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aa + 3936
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+3940)) = Z
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ab + 3816
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+3820)) = n
	goto Y
Z:
	ac = 1
	goto p
z:
	cw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aW = 7
	aX = h & aW
	if aX == aW {
		goto ab
	}
	aY = aX
ac:
	m.StepsLeft = c - 1
	Fn3508(m, cw, h&-8, aY)
	a = m.M
	c = m.StepsLeft
	goto b
ab:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[0])))
	aY = cy
	goto ac
B:
	m.StepsLeft = c - 1
	cH = Fn1953(m, l0, l1, aI, y)
	a = m.M
	c = m.StepsLeft
	g = cH
	goto a
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da != 25380976 {
		goto ad
	}
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if base.B2i32(dd != 25380976)|base.B2i32(k&-4294967296 != -498216206336) != 0 {
		q = A
		r = k
		goto c
	}
	ao = base.I32_wrap_i64(k)
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	a9 = *(*int32)(unsafe.Add(a, uint32(de)))
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	if base.B2i32(p != 25515568)&base.B2i32(p != 25515592) != 0 {
		q = p
		r = k
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if df&96 != 0 {
		q = p
		r = k
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	if dg != 1012 {
		q = p
		r = k
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if dh == di {
		goto ae
	}
	q = p
	r = k
c:
	br = base.I64_extend_i32_u(a8) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 144 | 4
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25378060
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(r)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = em
	ba = b + 176
	m.StepsLeft = c - 1
	j = Fn5505(m, l0, ba)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto af
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	do = *(*int32)(unsafe.Add(a, uint32(j)+792))
	*(*int32)(unsafe.Add(a, uint32(j)+792)) = do + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dp
	D = l0
	E = dn
	F = j
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if F != dt {
		goto ah
	}
	bf = F
ai:
	G = 0
	dx = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.StepsLeft = c - 1
	dy = Fn1079(m, dx, l0, b+160)
	a = m.M
	c = m.StepsLeft
	if dy == G {
		v = G
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.StepsLeft = c - 1
	dB = Fn1079(m, dA, l0, b+168)
	a = m.M
	c = m.StepsLeft
	if dB == 0 {
		v = G
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	en = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*uint32)(unsafe.Add(a, uint32(b)+180)) = uint32(en)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	H = b + 184
	dC = *(*int32)(unsafe.Add(a, uint32(bh)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	m.StepsLeft = c - 1
	dE = m.T0[dD].(func(*base.Module, int32, int32, int32, int32) int32)(m, bh, l0, H, b+188)
	a = m.M
	c = m.StepsLeft
	if dE == bg {
		av = bg
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if bi == 0 {
		av = 1
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bi+56)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	*(*int32)(unsafe.Add(a, uint32(H))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.StepsLeft = c - 1
	dJ = Fn6436(m, dI, l0, H)
	a = m.M
	c = m.StepsLeft
	av = dJ
q:
	if av == 0 {
		v = G
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25378080
	dL = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dM
	eo = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eo
	dN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 112
	dP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dP
	m.StepsLeft = c - 1
	dQ = Fn1955(m, l0, b - -64)
	a = m.M
	c = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	v = dQ
d:
	if j == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = E
	if E != 0 {
		goto aj
	}
	bj = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(D)+84)) = bj
	if aw == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aw)+792))
	*(*int32)(unsafe.Add(a, uint32(aw)+792)) = dU - 1
r:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	if v != 0 {
		goto s
	}
	g = 0
	goto a
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(a3)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+132))
	m.StepsLeft = c - 1
	cM = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, a3, ah)
	a = m.M
	c = m.StepsLeft
	if cM == 0 {
		goto f
	}
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ak
	m.StepsLeft = c - 1
	cS = Fn1950(m, l0, a5, aj, 1, 25355320)
	a = m.M
	c = m.StepsLeft
	C = cS
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	u = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+792))
	*(*int32)(unsafe.Add(a, uint32(u)+792)) = cY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = u
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	c1 = Fn1079(m, c0, l0, aj)
	a = m.M
	c = m.StepsLeft
	if c1 != 0 {
		goto al
	}
	am = 0
am:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = al
	if al != 0 {
		goto an
	}
	a7 = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a7
	if an == 0 {
		C = am
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)+792))
	*(*int32)(unsafe.Add(a, uint32(an)+792)) = c4 - 1
	C = am
	goto h
al:
	m.StepsLeft = c - 1
	c2 = Fn1950(m, l0, a5, aj, 1, 25355320)
	a = m.M
	c = m.StepsLeft
	am = c2
	goto am
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	a7 = c3
	goto ao
s:
	g = 1
	goto a
ae:
	dX = m.G0
	d = dX - 112
	m.G0 = d
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 80 | 4
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25378100
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 0
	bk = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dY
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	bm = d + 96
	dZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	m.StepsLeft = c - 1
	d1 = m.T0[d0].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, l0, bm, d+100)
	a = m.M
	c = m.StepsLeft
	if d1 == 0 {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if bn != 0 {
		goto aq
	}
	bo = 0
ar:
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	bt = ep | -498216206336
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = bt
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25378080
	ea = 5
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ea)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = d + 40
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bo
	eb = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eb
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d8
	m.StepsLeft = c - 1
	ec = Fn1955(m, l0, d)
	a = m.M
	c = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ax = ec
t:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+84))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	m.G0 = d + 112
	if ax != 0 {
		goto s
	}
	g = 0
	goto a
ad:
	el = *(*int64)(unsafe.Add(a, uint32(b)+32))
	q = A
	r = el
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ap = l0 + 1104
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ap == dk {
		goto as
	}
	bb = q
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	as = l0 + 1128
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if as == dl {
		goto au
	}
	bc = bb
av:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bd
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	D = bd
	E = bc
	F = dm
	goto ag
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aq + 3936
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+3940)) = ap
	bb = ar
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = at + 3816
	au = *(*int32)(unsafe.Add(a, uint32(at)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = au
	*(*int32)(unsafe.Add(a, uint32(au))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+3820)) = as
	bc = au
	goto av
ah:
	be = 0
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = c - 1
	dv = Fn6436(m, du, l0, ba)
	a = m.M
	c = m.StepsLeft
	if dv == be {
		v = be
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bf = dw
	goto ai
aj:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bj = dT
	goto ak
ap:
	ax = 0
	goto t
aq:
	d2 = *(*int32)(unsafe.Add(a, uint32(bn+56)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.StepsLeft = c - 1
	d6 = Fn6436(m, d5, l0, bm)
	a = m.M
	c = m.StepsLeft
	if d6 != 0 {
		d7 = *(*int32)(unsafe.Add(a, uint32(d)+96))
		bo = d7
		goto ar
	}
	ax = 0
	goto t
}
func Fn2075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dv, c, bO, dw, dx, dy, dz, ag, bP, dA, dB, A, bQ, bR, Q, dC int32
	var aC, dD, dE, dF, dG, dH, dI, ah, bS, dJ, aD, dK, dL, w, dM, dN int32
	var R, dO, bT, dP, dQ, dR, dS, aE, dT, dU, s, dV, o, dW, ai, x int32
	var dX, dY, dZ, p, bU, S, aj, bV, T, ak, d0, aF, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, e, bW, B, bX, eb, ec, bY, aG, aH, aI int32
	var bZ, ed, ee, ef, eg, eh, U, b0, V, al, ei, aJ, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, f, b1, C, b2, et, eu, b3, aK, aL, aM int32
	var b4, ev, ew, ex, ey, ez, W, b5, X, am, eA, aN, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, g, b6, D, b7, eL, eM, b8, aO, aP, aQ int32
	var b9, eN, eO, eP, eQ, eR, an, Y, ca, Z, ao, eS, aR, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, h, cb, E, cc, e3, e4, cd, aS, aT int32
	var aU, ce, e5, e6, e7, e8, e9, fa, fb, fc, fd, aV, fe, cf, ff, fg int32
	var cg, fh, F, ap, ch, aa, aq, fi, aW, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, i, ci, G, cj, ft, fu, ck, aX, aY, aZ, cl, fv, fw int32
	var fx, fy, fz, d, fA, a0, cm, cn, fB, H, co, fC, fD, fE, fF, fG int32
	var fH, q, a1, fI, cp, fJ, cq, a2, fK, fL, cr, cs, fM, fN, ct, fO int32
	var cu, cv, fP, fQ, cw, fR, I, cx, fS, fT, cy, fU, fV, fW, fX, ar int32
	var t, fY, cz, cA, fZ, a3, cB, f0, ab, as, f1, a4, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, cC, gb, cD, cE, j, at, gc, y, cF, a5, J int32
	var cG, gd, ge, cH, a6, a7, a8, cI, gf, gg, gh, gi, gj, cJ, k, a9 int32
	var gk, ba, ac, cK, bb, K, cL, gl, gm, cM, bc, bd, be, cN, gn, gp int32
	var gq, gr, gs, au, ad, cO, ae, av, gt, bf, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, l, cP, L, cQ, gE, gF, cR, bg, bh, bi, cS, gG int32
	var gH, gI, gJ, gK, cT, cU, N, v, gL, af, gM, cV, cW, bj, cX, bk int32
	var gN, bl, gO, bm, cY, bn, gP, cZ, c0, c1, aw, gQ, gR, c2, gS, gT int32
	var ax, gU, ay, gV, gW, gX, gY, bo, gZ, g0, c3, bp, bq, g1, g2, c4 int32
	var c5, br, c6, c7, c8, c9, g3, da, O, db, g4, g5, g6, bs, g7, dc int32
	var g8, g9, ha, hb, hc, hd, he, hf, bt, n, az, z, dd, bu, P, de int32
	var hg, hh, df, bv, bw, bx, dg, hi, hj, hk, hl, hm, r, hn, ho, dh int32
	var hp, hq, by, bz, aA, bA, hr, di, hs, bB, ht, hu int32
	var u, dj, aB, hv, dk, dl, dm, hw, hx, bC, hy, hz, hA, hB, hC, hD int64
	var hE, dn, bD, do, bE, dp, bF, dq, bG, bH, dr, bI, ds, bJ, bK, dt int64
	var bL, bM, du, bN int64
	dv = m.G0
	c = dv - 144
	m.G0 = c
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	dw = *(*int32)(unsafe.Add(a, uint32(bO)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy == 25377664 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622219
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8621996
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8617336
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	ag = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dz
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(bO) | -498216206336
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(bP)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	A = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	bR = c + 32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Q != 0 {
		goto P
	}
	aC = 0
Q:
	dD = base.B2i32(aC == bQ)
	if dD == 0 {
		goto R
	}
	ah = bP
	bS = 0
S:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+17))))
	if dJ&1 == 0 {
		cg = ah + 16
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dK = *(*int32)(unsafe.Add(a, uint32(ah)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	w = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(w)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = dM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	dN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dN
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 132
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25377980
	bT = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25380848
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c + 40 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(R)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if w != dR {
		goto O
	}
	dj = *(*int64)(unsafe.Add(a, uint32(R+56)))
	aB = *(*int64)(unsafe.Add(a, uint32(R+16)))
	dS = base.B2i32(aB&10223616 == 0)
	if aB&10223616 == 0 {
		goto U
	}
	aE = 0
V:
	if base.B2i32(aB&512 == 0) == 0 {
		goto W
	}
	dk = -532575944704
X:
	if aE != 0 {
		goto Y
	}
	dl = -532575944704
Z:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dl
	dm = -541165879296
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dm
	hw = *(*int64)(unsafe.Add(a, uint32(R+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(R+48)))
	bC = -532575944704
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dk
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = hx
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = int64(uint64(aB)>>16)&255 | dm
	if dS == 0 {
		goto aa
	}
ab:
	s = c + 40
	dV = m.G0
	o = dV - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 0
	dW = 45
	*(*uint8)(unsafe.Add(a, uint32(o)+40)) = uint8(dW)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 0
	ai = o + 32
	m.StepsLeft = b - 1
	x = Fn6851(m, l0, 25377664, 8637760, ai)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto ac
	}
ad:
	m.G0 = o + 48
	if x != 0 {
		goto ae
	}
af:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+132))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aD
	if aD != 0 {
		goto ag
	}
	cf = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cf
	if aV != 0 {
		goto ai
	}
aj:
	if x == 0 {
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = fg + 16
T:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	bH = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bH
	fh = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fh
	if bH&-4294967296 == -523986010112 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	d = base.I32_wrap_i64(bH)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fA
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cm&48 == 0 {
		goto am
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a0)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	if fX != 25377664 {
		goto an
	}
ao:
	ar = 0
	m.StepsLeft = b - 1
	t = Fn1181(m, l0, 2, ar, ar)
	a = m.M
	b = m.StepsLeft
	if t == ar {
		r = ar
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cz = fY - 16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if 3 <= uint32(cA) {
		goto ap
	}
	cD = cz
aq:
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = 2
	cE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(cE))) = bJ
	if uint64(bJ) < 18446743571198377984 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bJ)&-1048576)))
	if j == 0 {
		goto s
	}
	at = 1
	gc = *(*int32)(unsafe.Add(a, uint32(cE-16)))
	y = int32(uint32(gc) >> 21)
	cF = *(*int32)(unsafe.Add(a, uint32(j)+188))
	a5 = t | at
	if cF != a5 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(y) < uint32(J) {
		goto ar
	}
	ge = *(*int32)(unsafe.Add(a, uint32(j)+196))
	cH = ge + J
	if uint32(cH) < uint32(y) {
		goto t
	}
	a6 = y + at
	a7 = cH
as:
	if uint32(y) < uint32(J) {
		goto at
	}
	a8 = J
au:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = a8
	if uint32(a6) < uint32(a7) {
		goto av
	}
	cI = a6
aw:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = cI - a8
s:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = bK
	if uint64(bK) < 18446743571198377984 {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bK)&-1048576)))
	if k == 0 {
		goto u
	}
	a9 = 1
	gk = *(*int32)(unsafe.Add(a, uint32(cJ-16)))
	ba = int32(uint32(gk) >> 21)
	ac = ba + a9
	cK = *(*int32)(unsafe.Add(a, uint32(k)+188))
	bb = t | a9
	if cK != bb {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(ac) < uint32(K) {
		goto ax
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+196))
	cM = gm + K
	if uint32(cM) < uint32(ac) {
		goto v
	}
	bc = ba + 2
	bd = cM
ay:
	if uint32(ac) < uint32(K) {
		goto az
	}
	be = K
aA:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = be
	if uint32(bc) < uint32(bd) {
		goto aB
	}
	cN = bc
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = cN - be
u:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(t) | -498216206336
	ad = 1
	cO = au + 24
	dt = *(*int64)(unsafe.Add(a, uint32(cO)))
	if uint64(dt) < 18446743571198377984 {
		goto i
	}
	ae = base.I32_wrap_i64(dt)
	av = ae & -1048576
	gt = *(*int32)(unsafe.Add(a, uint32(av)))
	if gt != 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(av)+32))
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)+8))))
	if gu == 0 {
		goto i
	}
	gv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(ae)>>6)&16380-192)))))
	if int32(uint32(gv)>>(uint(int32(uint32(ae)>>3))%32))&1 != 0 {
		goto i
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	if gw == 1 {
		goto aD
	}
aE:
	gB = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ae&-4096)+4)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, gB, ae, gD)
	a = m.M
	b = m.StepsLeft
i:
	bL = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(cO))) = bL
	if uint64(bL) < 18446743571198377984 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)&-1048576)))
	if l == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if cP != au {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(ad) < uint32(L) {
		goto aF
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l)+196))
	cR = gF + L
	if uint32(cR) < uint32(ad) {
		goto w
	}
	bg = 2
	bh = cR
aG:
	if uint32(ad) < uint32(L) {
		goto aH
	}
	bi = L
aI:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = bi
	if uint32(bg) < uint32(bh) {
		goto aJ
	}
	cS = bg
aK:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = cS - bi
aL:
	r = 1
a:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	dh = r
aM:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	by = dh
aN:
	if aC == bQ {
		bB = by
		goto I
	}
	bz = by
	aA = bS
aO:
	bA = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	*(*int32)(unsafe.Add(a, uint32(aA)+88)) = Q
	if Q != 0 {
		goto aP
	}
	di = 0
aQ:
	*(*int32)(unsafe.Add(a, uint32(aA)+84)) = di
	if bA == 0 {
		bB = bz
		goto I
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bA)+792))
	*(*int32)(unsafe.Add(a, uint32(bA)+792)) = hs - 1
	bB = bz
I:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	m.G0 = c + 144
	m.StepsLeft = b
	return bB
P:
	dC = *(*int32)(unsafe.Add(a, uint32(Q)))
	aC = dC
	goto Q
R:
	dE = *(*int32)(unsafe.Add(a, uint32(A)+792))
	*(*int32)(unsafe.Add(a, uint32(A)+792)) = dE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = A
	dF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	dH = Fn1079(m, dG, l0, bR)
	a = m.M
	b = m.StepsLeft
	if dH != 0 {
		dI = *(*int32)(unsafe.Add(a, uint32(l1)))
		ah = dI
		bS = l0
		goto S
	}
	bz = 0
	aA = l0
	goto aO
U:
	aE = base.I32_wrap_i64(dj)
	goto V
W:
	dT = *(*int32)(unsafe.Add(a, uint32(w)+72))
	dU = *(*int32)(unsafe.Add(a, uint32(dT+56)))
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(dU)+12)))
	dk = hv | -498216206336
	goto X
Y:
	dl = base.I64_extend_i32_u(aE) | -498216206336
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dj
	goto ab
ac:
	dX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	hy = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = hz
	dY = *(*int32)(unsafe.Add(a, uint32(s)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	hA = *(*int64)(unsafe.Add(a, uint32(s)+72))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(s)+80))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = hB
	m.StepsLeft = b - 1
	Fn2035(m, x, dX, ai, o+24, dY, dZ, o+16, o+8)
	a = m.M
	b = m.StepsLeft
	hC = int64(*(*uint32)(unsafe.Add(a, uint32(s)+24)))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hC | -541165879296
	m.StepsLeft = b - 1
	Fn1121(m, x, 9, ai)
	a = m.M
	b = m.StepsLeft
	hD = *(*int64)(unsafe.Add(a, uint32(s)+64))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hD
	m.StepsLeft = b - 1
	Fn1121(m, x, 10, ai)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = p + 16
	hE = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = hE&4278254847 | -541165879296
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	S = 1
	aj = c + 8
	bV = p + 24
	dn = *(*int64)(unsafe.Add(a, uint32(bV)))
	if uint64(dn) < 18446743571198377984 {
		goto j
	}
	T = base.I32_wrap_i64(dn)
	ak = T & -1048576
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if d0 != 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)+8))))
	if d1 == 0 {
		goto j
	}
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak+int32(uint32(T)>>6)&16380-192)))))
	if int32(uint32(d2)>>(uint(int32(uint32(T)>>3))%32))&1 != 0 {
		goto j
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if d3 == 1 {
		goto aR
	}
aS:
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(T&-4096)+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, d8, T, ea)
	a = m.M
	b = m.StepsLeft
j:
	bD = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = bD
	if uint64(bD) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bD)&-1048576)))
	if e == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bW != p {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(S) < uint32(B) {
		goto aT
	}
	ec = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bY = ec + B
	if uint32(bY) < uint32(S) {
		goto x
	}
	aG = 2
	aH = bY
aU:
	if uint32(S) < uint32(B) {
		goto aV
	}
	aI = B
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aI
	if uint32(aG) < uint32(aH) {
		goto aX
	}
	bZ = aG
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bZ - aI
aZ:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	U = 4
	b0 = p + 48
	do = *(*int64)(unsafe.Add(a, uint32(b0)))
	if uint64(do) < 18446743571198377984 {
		goto k
	}
	V = base.I32_wrap_i64(do)
	al = V & -1048576
	ei = *(*int32)(unsafe.Add(a, uint32(al)))
	if ei != 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(al)+32))
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	if ej == 0 {
		goto k
	}
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(V)>>6)&16380-192)))))
	if int32(uint32(ek)>>(uint(int32(uint32(V)>>3))%32))&1 != 0 {
		goto k
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if el == 1 {
		goto a0
	}
a1:
	eq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	es = *(*int32)(unsafe.Add(a, uint32(er<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, eq, V, es)
	a = m.M
	b = m.StepsLeft
k:
	bE = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b0))) = bE
	if uint64(bE) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bE)&-1048576)))
	if f == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if b1 != p {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(U) < uint32(C) {
		goto a2
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+196))
	b3 = eu + C
	if uint32(b3) < uint32(U) {
		goto y
	}
	aK = 5
	aL = b3
a3:
	if uint32(U) < uint32(C) {
		goto a4
	}
	aM = C
a5:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aM
	if uint32(aK) < uint32(aL) {
		goto a6
	}
	b4 = aK
a7:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = b4 - aM
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	W = 5
	b5 = p + 56
	dp = *(*int64)(unsafe.Add(a, uint32(b5)))
	if uint64(dp) < 18446743571198377984 {
		goto l
	}
	X = base.I32_wrap_i64(dp)
	am = X & -1048576
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if eA != 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(am)+32))
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	if eB == 0 {
		goto l
	}
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(eC)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto l
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if eD == 1 {
		goto a9
	}
ba:
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, eI, X, eK)
	a = m.M
	b = m.StepsLeft
l:
	bF = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = bF
	if uint64(bF) < 18446743571198377984 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bF)&-1048576)))
	if g == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if b6 != p {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(W) < uint32(D) {
		goto bb
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)+196))
	b8 = eM + D
	if uint32(b8) < uint32(W) {
		goto z
	}
	aO = 6
	aP = b8
bc:
	if uint32(W) < uint32(D) {
		goto bd
	}
	aQ = D
be:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aQ
	if uint32(aO) < uint32(aP) {
		goto bf
	}
	b9 = aO
bg:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = b9 - aQ
bh:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(x) | -498216206336
	Y = 1
	ca = an + 24
	dq = *(*int64)(unsafe.Add(a, uint32(ca)))
	if uint64(dq) < 18446743571198377984 {
		goto m
	}
	Z = base.I32_wrap_i64(dq)
	ao = Z & -1048576
	eS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if eS != 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+8))))
	if eT == 0 {
		goto m
	}
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+int32(uint32(Z)>>6)&16380-192)))))
	if int32(uint32(eU)>>(uint(int32(uint32(Z)>>3))%32))&1 != 0 {
		goto m
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	if eV == 1 {
		goto bi
	}
bj:
	e0 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z&-4096)+4)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, e0, Z, e2)
	a = m.M
	b = m.StepsLeft
m:
	bG = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(ca))) = bG
	if uint64(bG) < 18446743571198377984 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bG)&-1048576)))
	if h == 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if cb != an {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(Y) < uint32(E) {
		goto bk
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	cd = e4 + E
	if uint32(cd) < uint32(Y) {
		goto A
	}
	aS = 2
	aT = cd
bl:
	if uint32(Y) < uint32(E) {
		goto bm
	}
	aU = E
bn:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aU
	if uint32(aS) < uint32(aT) {
		goto bo
	}
	ce = aS
bp:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = ce - aU
bq:
	goto af
aR:
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+68))
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+172)))
	if d5 != d7 {
		goto j
	}
	goto aS
br:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto aZ
x:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ed != 1 {
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if ee != 0 {
		goto c
	}
	if bW != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = p
	eg = *(*int32)(unsafe.Add(a, uint32(e)+172))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(eg) < uint32(eh) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
aT:
	bX = 2
	if uint32(bX) < uint32(B) {
		goto x
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aG = bX
	aH = eb + B
	goto aU
aV:
	aI = S
	goto aW
aX:
	bZ = aH
	goto aY
bs:
	m.StepsLeft = b - 1
	ef = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		goto br
	}
	goto bt
a0:
	em = *(*int32)(unsafe.Add(a, uint32(al)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em)+68))
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo+172)))
	if en != ep {
		goto k
	}
	goto a1
bu:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto a8
y:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ev != 1 {
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if ew != 0 {
		goto d
	}
	if b1 != 0 {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = p
	ey = *(*int32)(unsafe.Add(a, uint32(f)+172))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(ey) < uint32(ez) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
a2:
	b2 = 5
	if uint32(b2) < uint32(C) {
		goto y
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aK = b2
	aL = et + C
	goto a3
a4:
	aM = U
	goto a5
a6:
	b4 = aL
	goto a7
bv:
	m.StepsLeft = b - 1
	ex = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if ex == 0 {
		goto bu
	}
	goto bw
a9:
	eE = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+68))
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG+172)))
	if eF != eH {
		goto l
	}
	goto ba
bx:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bh
z:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if eN != 1 {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if eO != 0 {
		goto e
	}
	if b6 != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = p
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(eQ) < uint32(eR) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto e
bb:
	b7 = 6
	if uint32(b7) < uint32(D) {
		goto z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aO = b7
	aP = eL + D
	goto bc
bd:
	aQ = W
	goto be
bf:
	b9 = aP
	goto bg
by:
	m.StepsLeft = b - 1
	eP = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if eP == 0 {
		goto bx
	}
	goto bz
bi:
	eW = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+68))
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+172)))
	if eX != eZ {
		goto m
	}
	goto bj
bA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto bq
A:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if e5 != 1 {
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(an&-1048576)))
	if e6 != 0 {
		goto f
	}
	if cb != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = an
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(e8) < uint32(e9) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto f
bk:
	cc = 2
	if uint32(cc) < uint32(E) {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aS = cc
	aT = e3 + E
	goto bl
bm:
	aU = Y
	goto bn
bo:
	ce = aT
	goto bp
bB:
	m.StepsLeft = b - 1
	e7 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if e7 == 0 {
		goto bA
	}
	goto bC
ag:
	fe = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cf = fe
	goto ah
ai:
	ff = *(*int32)(unsafe.Add(a, uint32(aV)+792))
	*(*int32)(unsafe.Add(a, uint32(aV)+792)) = ff - 1
	goto aj
ak:
	by = 0
	goto aN
al:
	F = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = ap + 24
	dr = *(*int64)(unsafe.Add(a, uint32(ch)))
	if uint64(dr) < 18446743571198377984 {
		goto n
	}
	aa = base.I32_wrap_i64(dr)
	aq = aa & -1048576
	fi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fi != 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	if fj == 0 {
		goto n
	}
	fk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq+int32(uint32(aa)>>6)&16380-192)))))
	if int32(uint32(fk)>>(uint(int32(uint32(aa)>>3))%32))&1 != 0 {
		goto n
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	if fl == 1 {
		goto bD
	}
bE:
	fq = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aa&-4096)+4)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, fq, aa, fs)
	a = m.M
	b = m.StepsLeft
n:
	bI = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = bI
	if uint64(bI) < 18446743571198377984 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bI)&-1048576)))
	if i == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if ci != ap {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(F) < uint32(G) {
		goto bF
	}
	fu = *(*int32)(unsafe.Add(a, uint32(i)+196))
	ck = fu + G
	if uint32(ck) < uint32(F) {
		goto B
	}
	aX = 2
	aY = ck
bG:
	if uint32(F) < uint32(G) {
		goto bH
	}
	aZ = G
bI:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aZ
	if uint32(aX) < uint32(aY) {
		goto bJ
	}
	cl = aX
bK:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = cl - aZ
bL:
	dh = F
	goto aM
bD:
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+68))
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo+172)))
	if fn != fp {
		goto n
	}
	goto bE
bM:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto bL
B:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if fv != 1 {
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ap&-1048576)))
	if fw != 0 {
		goto g
	}
	if ci != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = ap
	fy = *(*int32)(unsafe.Add(a, uint32(i)+172))
	fz = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(fy) < uint32(fz) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto g
bF:
	cj = 2
	if uint32(cj) < uint32(G) {
		goto B
	}
	ft = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aX = cj
	aY = ft + G
	goto bG
bH:
	aZ = F
	goto bI
bJ:
	cl = aY
	goto bK
bN:
	m.StepsLeft = b - 1
	fx = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if fx == 0 {
		goto bM
	}
	goto bO
an:
	if cm&16 == 0 {
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cU = cT - 16
	N = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	v = N + 1
	gL = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if uint32(N) < uint32(gL) {
		goto bP
	}
	af = 0
	if v == af {
		r = af
		goto a
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if gM&4 != 0 {
		r = af
		goto a
	}
	if 1001 <= uint32(v) {
		goto bQ
	}
bR:
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ-8)))
	if gR != 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+9)))
	if gS&64 == 0 {
		goto q
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c2)))
	ax = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(gU+56)))
	gV = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if gV != d {
		goto bS
	}
	bo = ax + 1140
J:
	gZ = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if gZ != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, d)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	g0 = Fn6989(m, d, l0, v)
	a = m.M
	b = m.StepsLeft
	if g0 == 0 {
		r = af
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = c3 - 16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if uint32(v) <= uint32(bq) {
		goto bT
	}
	if uint32(bq) < uint32(N) {
		goto bU
	}
	c4 = c3
bV:
	c5 = c4 + bq<<3
bW:
	br = c5
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(br))) = -506806140927
	c6 = br + 8
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c6 != c7+v<<3 {
		br = c6
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c7-12))) = v
bT:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(c9-16)))
	da = c9 + N<<3
	du = *(*int64)(unsafe.Add(a, uint32(da)))
	if uint64(du) < 18446743571198377984 {
		goto o
	}
	O = base.I32_wrap_i64(du)
	db = O & -1048576
	g4 = *(*int32)(unsafe.Add(a, uint32(db)))
	if g4 != 0 {
		goto o
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(db)+32))
	g6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g5)+8))))
	if g6 == 0 {
		goto o
	}
	bs = O & -1048576
	g7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bs|int32(uint32(O)>>6)&16380-192)))))
	if int32(uint32(g7)>>(uint(int32(uint32(O)>>3))%32))&1 != 0 {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bs)+32))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+16)))
	if g8 == 1 {
		goto bY
	}
bZ:
	hd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(O&-4096)+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(he<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, hd, O, hf)
	a = m.M
	b = m.StepsLeft
o:
	bN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(da))) = bN
	bt = 1
	if uint64(bN) < 18446743571198377984 {
		r = bt
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bN)&-1048576)))
	if n == 0 {
		r = bt
		goto a
	}
	az = 1
	z = int32(uint32(g3)>>21) + N
	dd = *(*int32)(unsafe.Add(a, uint32(n)+188))
	bu = c8 | az
	if dd != bu {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(z) < uint32(P) {
		goto b0
	}
	hh = *(*int32)(unsafe.Add(a, uint32(n)+196))
	df = hh + P
	if uint32(df) < uint32(z) {
		goto C
	}
	bv = z + az
	bw = df
b1:
	if uint32(z) < uint32(P) {
		goto b2
	}
	bx = P
b3:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = bx
	if uint32(bv) < uint32(bw) {
		goto b4
	}
	dg = bv
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = dg - bx
b6:
	r = bt
	goto a
am:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+4)))
	if fB&48 != 0 {
		I = d
		goto D
	}
	H = d
	co = cn
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if fD != 25437567 {
		I = H
		goto D
	}
	fE = *(*int32)(unsafe.Add(a, uint32(H&-1048576)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+672))
	fG = *(*int32)(unsafe.Add(a, uint32(co)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fF == fH {
		I = H
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if q == 0 {
		goto h
	}
	a1 = q & -1048576
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fI != 0 {
		goto h
	}
	cp = a1 - -64
	fJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp+int32(uint32(q)>>6)&16380-256)))))
	cq = int32(uint32(q) >> 3)
	if int32(uint32(fJ)>>(uint(cq)%32))&1 != 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+8))))
	if fK != 0 {
		goto b8
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if fO == 1 {
		goto h
	}
	cu = 1
	cv = cq&131071 + cu
	fP = 0
	fQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cp+int32(uint32(cv)>>3)&32764-256)))))
	if int32(uint32(fQ)>>(uint(cv)%32))&cu == fP {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3593(m, q)
	a = m.M
	b = m.StepsLeft
h:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+4)))
	if fR&48 == 0 {
		H = q
		co = cw
		goto b7
	}
	I = q
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+4)))
	if fS&48 != 0 {
		goto K
	}
	fT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if fT != 25436536 {
		goto K
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 123, cy, 1)
	a = m.M
	b = m.StepsLeft
	r = cy
	goto a
b8:
	fL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cr = 7
	cs = q & cr
	if cs == cr {
		goto b9
	}
	ct = cs
ca:
	m.StepsLeft = b - 1
	Fn3508(m, fL, q&-8, ct)
	a = m.M
	b = m.StepsLeft
	goto h
b9:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM<<2)+uint32(_consts[0])))
	ct = fN
	goto ca
K:
	fU = *(*int32)(unsafe.Add(a, uint32(cx)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if fV == 25377664 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622277
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	fZ = m.G1
	a3 = 16
	cB = cA - 2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ds = *(*int64)(unsafe.Add(a, uint32(f0+a3)))
	if uint64(ds) < 18446743571198377984 {
		goto p
	}
	ab = base.I32_wrap_i64(ds)
	as = ab & -1048576
	f1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if f1 != 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(as)+32))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	if f2 == 0 {
		goto p
	}
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as+int32(uint32(ab)>>6)&16380-192)))))
	if int32(uint32(f3)>>(uint(int32(uint32(ab)>>3))%32))&1 != 0 {
		goto p
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+16)))
	if f4 == 1 {
		goto cc
	}
cd:
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab&-4096)+4)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, f8, ab, ga)
	a = m.M
	b = m.StepsLeft
p:
	cC = cB - 1
	if cC != 0 {
		a3 = a3 + 8
		cB = cC
		goto cb
	}
	gb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cD = gb - 16
	goto aq
cc:
	f5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+68))
	f7 = *(*int32)(unsafe.Add(a, uint32(fZ+172)))
	if f6 != f7 {
		goto p
	}
	goto cd
t:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if gf != 1 {
		goto E
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a5&-1048576)))
	if gg != 0 {
		goto E
	}
	if cF != 0 {
		goto ce
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = a5
	gi = *(*int32)(unsafe.Add(a, uint32(j)+172))
	gj = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(gi) < uint32(gj) {
		goto E
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
E:
	goto s
ar:
	cG = y + at
	if uint32(cG) < uint32(J) {
		goto t
	}
	gd = *(*int32)(unsafe.Add(a, uint32(j)+196))
	a6 = cG
	a7 = gd + J
	goto as
at:
	a8 = y
	goto au
av:
	cI = a7
	goto aw
cg:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	m.StepsLeft = b - 1
	gh = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if gh == 0 {
		goto cg
	}
	goto cf
v:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if gn != 1 {
		goto F
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bb&-1048576)))
	if gp != 0 {
		goto F
	}
	if cK != 0 {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = bb
	gr = *(*int32)(unsafe.Add(a, uint32(k)+172))
	gs = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(gr) < uint32(gs) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
F:
	goto u
ax:
	cL = ba + 2
	if uint32(cL) < uint32(K) {
		goto v
	}
	gl = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bc = cL
	bd = gl + K
	goto ay
az:
	be = ac
	goto aA
aB:
	cN = bd
	goto aC
cj:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	gq = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if gq == 0 {
		goto cj
	}
	goto ci
aD:
	gx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+68))
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz+172)))
	if gy != gA {
		goto i
	}
	goto aE
ck:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto aL
w:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if gG != 1 {
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(au&-1048576)))
	if gH != 0 {
		goto b
	}
	if cP != 0 {
		goto cl
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = au
	gJ = *(*int32)(unsafe.Add(a, uint32(l)+172))
	gK = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(gJ) < uint32(gK) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto b
aF:
	cQ = 2
	if uint32(cQ) < uint32(L) {
		goto w
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l)+196))
	bg = cQ
	bh = gE + L
	goto aG
aH:
	bi = ad
	goto aI
aJ:
	cS = bh
	goto aK
cl:
	m.StepsLeft = b - 1
	gI = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if gI == 0 {
		goto ck
	}
	goto cm
bP:
	c5 = cT + N<<3
	goto bW
bQ:
	cV = 1
	if 268435453 < uint32(v) {
		goto r
	}
	cW = int32(uint32(v) >> 3)
	if uint32(cW) <= uint32(cV) {
		goto cn
	}
	bj = cW - cV
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = cX - 16
	gN = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uint32(gN) < uint32(bj) {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if gO&128 == 0 {
		goto co
	}
	if bl == 0 {
		goto r
	}
	bm = cX
	cY = bl
	bn = bj
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int64)(unsafe.Add(a, uint32(bm)))
	gP = base.B2i32(bM&-4294967296 == -506806140928)
	if gP&base.B2i32(base.I32_wrap_i64(bM) != 1) != 0 {
		goto cq
	}
	if bM&-4294967296 == -506806140928 {
		c0 = bn
		goto L
	}
	cZ = bn - 1
	if cZ != 0 {
		c0 = cZ
		goto L
	}
	aw = 0
G:
	if aw != 0 {
		r = af
		goto a
	}
	goto bR
cq:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
co:
	aw = base.B2i32(uint32(bl) < uint32(bj))
	goto G
r:
	aw = 1
	goto G
cn:
	aw = 0
	goto G
L:
	c1 = cY - 1
	if c1 != 0 {
		bm = bm + 8
		cY = c1
		bn = c0
		goto cp
	}
	goto r
cr:
	bo = ax + 1148
	goto J
bS:
	gW = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if gW != 0 {
		goto cs
	}
ct:
	gY = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if d != gY {
		goto q
	}
	bo = ax + 1156
	goto J
cs:
	gX = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	if d == gX {
		goto cr
	}
	goto ct
bU:
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = g1 | 128
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c4 = g2
	goto bV
bY:
	g9 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+68))
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb+172)))
	if ha != hc {
		goto o
	}
	goto bZ
C:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if hi != 1 {
		goto H
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bu&-1048576)))
	if hj != 0 {
		goto H
	}
	if dd != 0 {
		goto cu
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = bu
	hl = *(*int32)(unsafe.Add(a, uint32(n)+172))
	hm = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(hl) < uint32(hm) {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 21)
	a = m.M
	b = m.StepsLeft
H:
	goto b6
b0:
	de = z + az
	if uint32(de) < uint32(P) {
		goto C
	}
	hg = *(*int32)(unsafe.Add(a, uint32(n)+196))
	bv = de
	bw = hg + P
	goto b1
b2:
	bx = z
	goto b3
b4:
	dg = bw
	goto b5
cw:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	m.StepsLeft = b - 1
	hk = Fn1126(m, n+160, n+188)
	a = m.M
	b = m.StepsLeft
	if hk == 0 {
		goto cw
	}
	goto cv
aP:
	hr = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	di = hr
	goto aQ
}
func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d4, c, u, d5, d6, d7, bD, d8, d9, ea, K, eb, ec, ed, ee, ef int32
	var Y, eg, eh, ei, ej, ek, el, bE, L, au, em, en, av, eo, aw, ep int32
	var bF, eq, er, es, et, eu, ax, bG, bH, ev, ew, ex, ey, ez, bI, Z int32
	var aa, eA, v, eB, eC, ab, N, eD, eE, ay, eF, eG, bJ, eH, bK, ac int32
	var az, eI, eJ, bL, eK, eL, eM, bM, eN, eO, d, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, bN, eX, bO, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, o, p, fa, aA, aB, f, aC, fb, aD, bP, fc, aE, bQ, ad int32
	var fd, bR, fe, bS, I, ff, bT, bU, fg, fh, fi, aF, J, fj, bV, bW int32
	var fk, bX, bY, fl, bZ, b0, b1, b2, b3, fm, b4, b5, aG, O, fn, fo int32
	var b6, ae, af, fp, fq, fr, aH, b7, fs, ft, b8, aI, aJ, aK, b9, ca int32
	var fu, aL, cb, cc, fv, fw, cd, fx, ce, fy, fz, aM, aN, cf, fA, aO int32
	var cg, ag, ah, fB, P, ch, fC, fD, w, ci, ai, fE, q, r, cj, h int32
	var Q, fF, aP, ck, fG, cl, cm, fH, aQ, fI, R, cn, aR, co, cp, fJ int32
	var fK, cq, fL, fM, fN, fO, x, fP, aS, cr, cs, fQ, ct, fR, aT, cu int32
	var cv, fS, fT, cw, cx, fU, aj, aU, cy, fV, aV, fW, y, i, S, fX int32
	var aW, cz, fY, cA, cB, fZ, aX, f0, T, cC, aY, cD, cE, f1, f2, cF int32
	var f3, f4, f5, f6, z, f7, aZ, cG, cH, f8, cI, f9, a0, cJ, cK, ga int32
	var gb, cL, cM, gc, ak, a1, cN, gd, a2, ge, l, gf, gg, U, gh, a3 int32
	var V, gi, a4, cO, gj, cP, cQ, gk, gl, gm, g, D, al, gn, cR, gp int32
	var a5, a6, cS, cT, gq, gr, a7, gs, e, E, cU, cV, gt, F, am, a8 int32
	var cW, an, W, cX, a9, ba, cY, cZ, c0, bb, bc, c1, c2, ao, gu, c3 int32
	var bd, gv, c4, c5, c6, gw, gx, gy, c7, gz, c8, gA, gB, gC, gD, gE int32
	var be, c9, gF, gG, gH, bf, gI, gJ, gK, j, gL, k, da, db, gM, dc int32
	var gN, dd, bg, bh, de, bi, df, dg, gO, gP, dh, di, dj, dk, dl, bj int32
	var dm, dn, ap, do, dp, aq, bk, dq, dr, bl, ds, dt, du, bm, dv, bn int32
	var bo, bp, gQ, dw, dx, dy, dz, dA, gR, dB, dC, gS, gT, dD, gU, dE int32
	var gV, dF, gW, gX, gY, gZ, g0, bq, dG, g1, g2, g3, br, g4, g5, g6 int32
	var g7, g8, g9, s, ha, hb, hc, hd, dH, dI, he, dJ, dK, bs, t, hf int32
	var hg, bt, hh, hi, hj, dL, dM, hk, bu, hl, hm, hn, dN, ar, ho, dO int32
	var bv, dP, bw, dQ, bx, dR, hp, dS, dT, dU, dV, n, hq, A, hr, hs int32
	var ht, hu, hv, hw, hx, dW, hy, hz, hA, hB, hC, by, hD, hE, dX, B int32
	var dY, hF, as, hG, X, hH, hI, hJ, hK, hL, bz, dZ, hM, hN, d0, G int32
	var hO, hP, bA, hQ, hR, hS int32
	var at, bB, d1, hT, hU, d2, bC, hV, C, H, d3, hW, hX, hY, hZ, h0 int64
	var h1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = d9, ec, ft, gI, g4, ha, hb, hc, ho, hy, hD, hN, hQ
	d4 = m.G0
	c = d4 - 80
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	if u != 0 {
		goto L
	}
M:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bB = at & -4294967296
	if bB != -498216206336 {
		goto N
	}
	Y = base.I32_wrap_i64(at)
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ei != 25380952 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[5])))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+32))
	bE = el | 4
	L = Y
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if em&16 == 0 {
		goto f
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if en&8 != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	eo = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if aw == 0 {
		ax = av
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ep == 0 {
		ax = av
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if bF == 0 {
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	es = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, er, bE, L)
	a = m.M
	b = m.StepsLeft
	if es != 0 {
		goto f
	}
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ax = eu
r:
	bG = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if bG != 0 {
		L = bG
		goto O
	}
P:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[3])))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	bI = 16
	Z = c + bI
	aa = 0
	eA = m.G0
	v = eA - bI
	m.G0 = v
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(aa)
	m.StepsLeft = b - 1
	eB = Fn6859(m, l0, Y, ez, v+12, v)
	a = m.M
	b = m.StepsLeft
	if eB == aa {
		ac = aa
		goto l
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if eC == 0 {
		goto Q
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(v)))
	ab = base.I32_wrap_i64(d1)
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	switch base.I32_wrap_i64(int64(uint64(d1)>>32))&255 - 3 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	if ab&24 != 0 {
		ac = aa
		goto l
	}
	ay = int32(uint32(ab) >> 8)
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	bJ = int32(uint32(eG)>>6) & 31
	if uint32(ay) < uint32(bJ) {
		goto T
	}
	eH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bK = eH + (ay-bJ)<<3
U:
	hU = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = hU
s:
	ac = 1
l:
	m.G0 = v + 16
	if ac == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if d2&-4294967296 != -498216206336 {
		goto b
	}
	az = base.I32_wrap_i64(d2)
	eI = *(*int32)(unsafe.Add(a, uint32(az)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bL = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if base.B2i32(bL != 25515568)&base.B2i32(bL != 25515592) != 0 {
		goto b
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(az+16))))
	if eK&96 != 0 {
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(az+24)))
	if eL != 1021 {
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	p = eM
t:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 24
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fa
	aA = 0
	if p == aA {
		G = aA
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB&1024 != 0 {
		goto V
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aB&16 == 0 {
		goto W
	}
	aD = p
	bP = aB
X:
	fc = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if bP&64 != 0 {
		goto Y
	}
	aE = fc
Z:
	if aE != 0 {
		goto aa
	}
	bQ = 2
ab:
	m.StepsLeft = b - 1
	ad = Fn327(m, bQ, f)
	a = m.M
	b = m.StepsLeft
	if ad != f {
		goto ac
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bR = fd
ad:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bR) | -489626271744
	G = 1
d:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hP
	bA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bA != 0 {
		goto ae
	}
af:
	m.G0 = c + 80
	m.StepsLeft = b
	return G
L:
	d5 = 8506935
	d6 = 8529781
	d7 = c + 76
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(d8) <= uint32(bD) {
		goto ag
	}
ah:
	d9 = 4
	ea = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+4))))
	K = ea + bD*40
	eb = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K))), uint32(d5))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+4)), uint32(d6))
	ec = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+8)), uint32(d7))
	ed = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+32)), uint32(ed))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+24)), uint32(eb))
	ee = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	ef = ee + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(ef))
	goto M
ag:
	m.StepsLeft = b - 1
	Fn5250(m, u)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eO = m.G0
	d = eO - 16
	m.G0 = d
	bC = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if bC&-4294967296 == -498216206336 {
		goto aj
	}
	C = bC
ak:
	H = C & -4294967296
	if H != -541165879296 {
		goto al
	}
	m.StepsLeft = b - 1
	eT = Fn1778(m, l0, base.I32_wrap_i64(C), 0)
	a = m.M
	b = m.StepsLeft
	o = eT
c:
	m.G0 = d + 16
	p = o
	goto t
am:
	if at&-17179869184 != -532575944704 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8529781
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if bB == -532575944704 {
		goto an
	}
	bM = 8529440
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eN
	G = 0
	goto d
N:
	if bB != -489626271744 {
		goto am
	}
	p = base.I32_wrap_i64(at)
	goto t
ap:
	bH = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bH)
	m.StepsLeft = b - 1
	ev = Fn6859(m, l0, L, bE, c - -64, c+16)
	a = m.M
	b = m.StepsLeft
	if ev == bH {
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ew != 0 {
		goto b
	}
	goto P
f:
	goto ap
Q:
	*(*int64)(unsafe.Add(a, uint32(Z))) = -523986010112
	goto s
S:
	m.StepsLeft = b - 1
	eE = Fn6155(m, N, ab, Z)
	a = m.M
	b = m.StepsLeft
	ac = eE
	goto l
R:
	eD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hT = *(*int64)(unsafe.Add(a, uint32(eD+ab<<3)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = hT
	goto s
T:
	bK = N + ay<<3 + 16
	goto U
an:
	bM = 8480040
	goto ao
aq:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[3])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+1300))
	o = e9
	goto c
ar:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6
	o = 0
	goto c
aj:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eP
	m.StepsLeft = b - 1
	eQ = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if eQ == 0 {
		goto ar
	}
	hV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	C = hV
	goto ak
as:
	if uint64(C) <= 18446743528248705023 {
		goto at
	}
	if H <= -493921239041 {
		goto au
	}
	if H != -493921239040 {
		goto av
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(C)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eY
	m.StepsLeft = b - 1
	eZ = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	o = eZ
	goto c
al:
	if H != -489626271744 {
		goto as
	}
	o = base.I32_wrap_i64(C)
	goto c
at:
	m.StepsLeft = b - 1
	eU = Fn1790(m, l0, base.F64_reinterpret_i64(C), 10)
	a = m.M
	b = m.StepsLeft
	o = eU
	goto c
u:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[3])))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+2112))
	o = e4
	goto c
au:
	if H == -532575944704 {
		goto aq
	}
	if H != -515396075520 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[3])))
	if base.I32_wrap_i64(C) != 0 {
		goto aw
	}
	bN = 544
ax:
	eX = *(*int32)(unsafe.Add(a, uint32(eW+bN)))
	o = eX
	goto c
aw:
	bN = 1876
	goto ax
av:
	if H != -485331304448 {
		goto u
	}
	bO = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, bO)
	a = m.M
	b = m.StepsLeft
	o = bO
	goto c
ac:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 44
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fe
	I = c + 16
	if uint32(f) < 13 {
		aI = 1
		goto v
	}
	if 1073741823 <= uint32(f) {
		goto ay
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+1308)))
	if fi != 1 {
		goto g
	}
	aF = (f<<1 + 7) & -8
	if 1024 < uint32(aF) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	bW = bV + aF
	if uint32(fj) < uint32(bW) {
		goto az
	}
	bZ = bV
	b0 = bW
aA:
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	ae = bZ
	af = 1
m:
	fp = *(*int32)(unsafe.Add(a, uint32(I)+44))
	switch fp - 2 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = f
	aI = 1
v:
	aJ = aI
x:
	if aJ == 0 {
		X = bS
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if b9&16 == 0 {
		goto aD
	}
	aL = aK
	cb = b9
aE:
	cc = f << 1
	if cc != 0 {
		goto aF
	}
aG:
	if uint32(f) <= uint32(ad) {
		goto ai
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fz != 0 {
		goto aH
	}
	aM = c + 16
aI:
	if aM != 0 {
		goto aJ
	}
	aN = 2
aK:
	cf = 1
	fA = 65533
	*(*uint16)(unsafe.Add(a, uint32(aN+ad<<(uint(cf)%32)))) = uint16(fA)
	aO = ad + cf
	if aO != f {
		goto aL
	}
aM:
	ci = 16
	ai = c + ci
	fE = m.G0
	q = fE - ci
	m.G0 = q
	if uint32(f) <= 12 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c + 52
	U = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1312)))
	if 0 < uint32(gh) {
		goto aO
	}
	m.StepsLeft = b - 1
	gm = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	g = gm
n:
	if g != 0 {
		goto aP
	}
aQ:
	if g == 0 {
		goto aR
	}
	gr = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if gr != 0 {
		goto aS
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ha = 48
	hb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	hc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(g9<<1)))
	hd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	dH = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(hd) < uint32(dH) {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	he = *(*int32)(unsafe.Add(a, uint32(dI)+968))
	if he != 0 {
		goto a
	}
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if dK == -1 {
		goto aT
	}
	bs = dK
aU:
	if uint32(dJ) < uint32(bs) {
		goto a
	}
	t = dI + 832
	hf = 5
	hg = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(hg+172)))
	hh = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+968))
	if hi != 0 {
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	dL = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+2349)) = uint16(dL)
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+2348)) = uint8(dM)
	*(*uint8)(unsafe.Add(a, uint32(t)+2351)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(t)+2340)) = base.I64_extend_i32_u(dJ) | base.I64_extend_i32_u(bs)<<32
	if hj == dM {
		goto aV
	}
	hA = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+2316)) = uint8(hA)
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+3196))))
	if hB != 99 {
		goto a
	}
aW:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+3196)), uint32(hf))
	hC = *(*int32)(unsafe.Add(a, uint32(t)))
	by = *(*int32)(unsafe.Add(a, uint32(hC)+68))
	hD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(by)+1260)), base.Ui32(int32(2))))
	hE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(by)+1276)), uint32(hE))
	m.StepsLeft = b - 1
	Fn7353(m, by)
	a = m.M
	b = m.StepsLeft
a:
	dX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(dX)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	B = g
e:
	m.G0 = q + 16
	if B == 0 {
		X = 0
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(B) | -489626271744
	X = 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25380908
	hH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	switch hJ - 2 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
		G = X
		goto d
	}
V:
	bR = p
	goto ad
W:
	m.StepsLeft = b - 1
	aC = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		G = aA
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aC
	bP = fb
	goto X
Y:
	aE = aD + 8
	goto Z
aa:
	bQ = aE
	goto ab
ay:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ff + bT
	bU = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bU)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fg - bT
	aJ = bU
	goto x
g:
	if uint32(f) <= 256 {
		goto aZ
	}
	aG = f << 1
	m.StepsLeft = b - 1
	O = Fn1061(m, aG+10)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	fn = 1
	fo = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O))), uint32(fn))
	b6 = O + 8
	*(*uint16)(unsafe.Add(a, uint32(b6+aG))) = uint16(fo)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aG + 2
	ae = b6
	af = 3
	goto m
az:
	m.StepsLeft = b - 1
	fk = Fn3680(m, J)
	a = m.M
	b = m.StepsLeft
	if fk != 99 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	bY = bX + aF
	fl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(fl) < uint32(bY) {
		goto g
	}
	bZ = bX
	b0 = bY
	goto aA
aZ:
	b1 = 2
	b2 = f << 1
	m.StepsLeft = b - 1
	b3 = Fn1061(m, b2)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		ae = b3
		af = b1
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b4 = 0
	m.StepsLeft = b - 1
	b5 = Fn5610(m, fm, b4, b2, b4, l0)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		ae = b5
		af = b1
		goto m
	}
	aI = 0
	goto v
a0:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	goto w
aC:
	fr = *(*int32)(unsafe.Add(a, uint32(I)+40))
	aH = fr - 8
	b7 = 1
	fs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aH))), base.Ui32(b7)))
	if fs != b7 {
		goto w
	}
	ft = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	b8 = aH
	goto z
aB:
	fq = *(*int32)(unsafe.Add(a, uint32(I)+40))
	b8 = fq
	goto z
aD:
	m.StepsLeft = b - 1
	ca = Fn5955(m, aK, l0)
	a = m.M
	b = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, uint32(ca)))
	aL = ca
	cb = fu
	goto aE
aF:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fw != 0 {
		goto a1
	}
	cd = c + 16
a2:
	fx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if cb&64 != 0 {
		goto a3
	}
	ce = fx
a4:
	base.MemoryCopy(m, cd, ce, cc)
	goto aG
a1:
	cd = fv
	goto a2
a3:
	ce = aL + 8
	goto a4
aH:
	aM = fy
	goto aI
aJ:
	aN = aM
	goto aK
aL:
	cg = aN + aO<<1
	ag = f - aO
	ah = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fB = Fn327(m, cg+ah<<1, ag-ah)
	a = m.M
	b = m.StepsLeft
	P = fB + ah
	if P == ag {
		goto a6
	}
	if uint32(P) < uint32(ag) {
		goto a7
	}
	fD = m.G0
	w = fD - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	d3 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(w+8) | d3
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(w+12) | d3
	m.StepsLeft = b - 1
	Fn197(m, 8389145, w+16, 21521952)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	goto aM
a7:
	ch = 1
	fC = 65533
	*(*uint16)(unsafe.Add(a, uint32(cg+P<<(uint(ch)%32)))) = uint16(fC)
	ah = P + ch
	goto a5
a8:
	dY = 0
	hF = m.G0
	as = hF - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(as))) = dY
	m.StepsLeft = b - 1
	hG = Fn10873(m, 8584077, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = hG
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1312)))
	if uint32(f) <= 4 {
		goto a9
	}
	if cj != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	ge = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	l = ge
o:
	if l == 0 {
		B = 0
		goto e
	}
	gg = 208
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(gg))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	hX = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hZ
	B = l
	goto e
bb:
	gf = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(gf))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	hW = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = hW
	B = y
	goto e
a9:
	if cj != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	fW = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	y = fW
p:
	if y != 0 {
		goto bb
	}
	B = 0
	goto e
bc:
	h = r + 1448
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	ck = aP + 24
	if uint32(ck) <= uint32(fF) {
		goto bd
	}
	aQ = 2
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cn = Fn3680(m, R)
	a = m.M
	b = m.StepsLeft
	if cn == 99 {
		goto be
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if fL != 0 {
		goto h
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, fM+832, cn)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, _consts[6]))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fI+fN))))
	if fO != 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	cr = aS + 8
	cs = aS + 24
	if uint32(cs) <= uint32(fP) {
		goto bf
	}
	m.StepsLeft = b - 1
	fR = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if fR != 99 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	cu = aT + 8
	cv = aT + 24
	fS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(fS) < uint32(cv) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cv
	*(*int32)(unsafe.Add(a, uint32(aT))) = aQ | h
	fT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cw = fT + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cw
	if cw != 200 {
		aj = cu
		goto i
	}
	cx = cu
bg:
	aU = x
	cy = cx
bh:
	fV = *(*int32)(unsafe.Add(a, uint32(aU)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(aU)+156)) = h
	aV = cy
A:
	y = aV
	goto p
bd:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ck
	*(*int32)(unsafe.Add(a, uint32(aP))) = h | 2
	fG = *(*int32)(unsafe.Add(a, uint32(r)+1464))
	cl = fG + 1
	*(*int32)(unsafe.Add(a, uint32(r)+1464)) = cl
	cm = aP + 8
	if cl != 200 {
		y = cm
		goto p
	}
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	*(*int32)(unsafe.Add(a, uint32(r)+1456)) = fH
	*(*int32)(unsafe.Add(a, uint32(Q)+156)) = h
	y = cm
	goto p
i:
	aV = aj
	goto A
be:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	co = aR + 8
	cp = aR + 24
	fJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(fJ) < uint32(cp) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cp
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ | h
	fK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cq = fK + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cq
	if cq != 200 {
		aj = co
		goto i
	}
	aU = R
	cy = co
	goto bh
bi:
	aV = 0
	goto A
h:
	m.StepsLeft = b - 1
	fU = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	aj = fU
	goto i
bf:
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	*(*int32)(unsafe.Add(a, uint32(aS))) = aQ | h
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ct = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ct
	if ct == 200 {
		cx = cr
		goto bg
	}
	aj = cr
	goto i
ba:
	i = r + 1448
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fX = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	cz = aW + 40
	if uint32(cz) <= uint32(fX) {
		goto bj
	}
	aX = 2
	f0 = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cC = Fn3680(m, T)
	a = m.M
	b = m.StepsLeft
	if cC == 99 {
		goto bk
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if f3 != 0 {
		goto j
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, f4+832, cC)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, _consts[6]))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+f5))))
	if f6 != 1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	cG = aZ + 8
	cH = aZ + 40
	if uint32(cH) <= uint32(f7) {
		goto bl
	}
	m.StepsLeft = b - 1
	f9 = Fn3680(m, z)
	a = m.M
	b = m.StepsLeft
	if f9 != 99 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	cJ = a0 + 8
	cK = a0 + 40
	ga = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(ga) < uint32(cK) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	*(*int32)(unsafe.Add(a, uint32(a0))) = aX | i
	gb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cL = gb + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cL
	if cL != 200 {
		ak = cJ
		goto k
	}
	cM = cJ
bm:
	a1 = z
	cN = cM
bn:
	gd = *(*int32)(unsafe.Add(a, uint32(a1)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(a1)+156)) = i
	a2 = cN
B:
	l = a2
	goto o
bj:
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	*(*int32)(unsafe.Add(a, uint32(aW))) = i | 2
	fY = *(*int32)(unsafe.Add(a, uint32(r)+1464))
	cA = fY + 1
	*(*int32)(unsafe.Add(a, uint32(r)+1464)) = cA
	cB = aW + 8
	if cA != 200 {
		l = cB
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(S)+156))
	*(*int32)(unsafe.Add(a, uint32(r)+1456)) = fZ
	*(*int32)(unsafe.Add(a, uint32(S)+156)) = i
	l = cB
	goto o
k:
	a2 = ak
	goto B
bk:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	cD = aY + 8
	cE = aY + 40
	f1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(f1) < uint32(cE) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cE
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | i
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cF = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cF
	if cF != 200 {
		ak = cD
		goto k
	}
	a1 = T
	cN = cD
	goto bn
bo:
	a2 = 0
	goto B
j:
	m.StepsLeft = b - 1
	gc = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	ak = gc
	goto k
bl:
	*(*int32)(unsafe.Add(a, uint32(z))) = cH
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX | i
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cI = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cI
	if cI == 200 {
		cM = cG
		goto bm
	}
	ak = cG
	goto k
aO:
	a3 = U + 1448
	V = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gi = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	cO = a4 + 24
	if !(uint32(cO) <= uint32(gi)) {
		m.StepsLeft = b - 1
		gl = Fn3395(m, l0, 2, 44, 16, a3)
		a = m.M
		b = m.StepsLeft
		g = gl
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cO
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | 2
	gj = *(*int32)(unsafe.Add(a, uint32(U)+1464))
	cP = gj + 1
	*(*int32)(unsafe.Add(a, uint32(U)+1464)) = cP
	cQ = a4 + 8
	if cP != 200 {
		g = cQ
		goto n
	}
	gk = *(*int32)(unsafe.Add(a, uint32(V)+156))
	*(*int32)(unsafe.Add(a, uint32(U)+1456)) = gk
	*(*int32)(unsafe.Add(a, uint32(V)+156)) = a3
	g = cQ
	goto n
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	D = *(*int32)(unsafe.Add(a, uint32(q+8)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	gn = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if gn|base.B2i32(cR != 1) == 0 {
		goto bp
	}
	if cR == 3 {
		goto bq
	}
	cS = 16
br:
	cT = cS
bs:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(cT))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	gq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gq
	goto aQ
bp:
	if al < 0 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a5 = al << 1
	m.StepsLeft = b - 1
	a6 = Fn1061(m, a5)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto C
	}
	if a5 != 0 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	cT = 16
	goto bs
bt:
	base.MemoryCopy(m, a6, gp, a5)
	goto bu
bq:
	cS = 4112
	goto br
aR:
	B = 0
	goto e
aS:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	switch gs - 2 {
	case 0:
		goto bv
	case 1:
		goto bw
	default:
		goto a
	}
D:
	g6 = 1040
	g7 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(g6))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	B = g7
	goto e
bv:
	gK = *(*int32)(unsafe.Add(a, uint32(a7)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gL = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gL
	k = j + 40
	da = q + 12
	db = 0
	gM = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bg = 32 - dd
	bh = int32(1) << (uint(bg) % 32)
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if de != 0 {
		goto bx
	}
	bi = db
by:
	if uint32(int32(uint32(bi*3)>>2)) <= uint32(dc+gN) {
		goto bz
	}
	dj = dd
	dk = bg
	dl = bh
	bj = de
bA:
	dm = -2
	dn = gM * -480352335
	if uint32(dn) <= 1 {
		goto bB
	}
	ap = dn & dm
bC:
	do = int32(uint32(ap) >> (uint(dj) % 32))
	dp = 2
	aq = bj + do<<(uint(dp)%32)
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(bk) < uint32(dp) {
		goto bD
	}
	dr = -1
	bl = 1
	ds = aq
	dt = do
	du = bk
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = du | bm
	dv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = (bl + dt) & int32(int64(dr<<(uint(dk)%32))^int64(dr))
	bo = dv + bn<<2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(bm) < uint32(bp) {
		bl = bl + bm
		ds = bo
		dt = bn
		du = bp
		goto bE
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	dw = 2
	dx = bo
	dy = bp
	dz = dv + int32(1)<<(uint(32-gQ)%32)<<(uint(dw)%32) + bn<<(uint(dw)%32)
bF:
	dA = 1
	if dy == dA {
		goto bG
	}
	dC = ap
bH:
	*(*int32)(unsafe.Add(a, uint32(dx))) = dC
	gS = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gT + 1
	dD = dA
bI:
	if dD == 0 {
		goto D
	}
	gU = *(*int32)(unsafe.Add(a, uint32(j)+64))
	dE = gU + gK<<1
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = dE
	gV = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if uint32(dE) <= uint32(gV<<3) {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)+144))
	gW = *(*int32)(unsafe.Add(a, uint32(dF)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+968))
	if gX == 3 {
		goto E
	}
	gY = *(*int32)(unsafe.Add(a, uint32(j)+204))
	if gY != 99 {
		goto E
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bq = g0 - 1
	dG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(dG) <= uint32(bq) {
		goto bJ
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1+bq<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(j))) = g2 - -1048576
	g3 = *(*int32)(unsafe.Add(a, uint32(dF)))
	br = *(*int32)(unsafe.Add(a, uint32(g3)+68))
	g4 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(br)+1260)), base.Ui32(int32(1))))
	g5 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(br)+1276)), uint32(g5))
	m.StepsLeft = b - 1
	Fn7353(m, br)
	a = m.M
	b = m.StepsLeft
E:
	goto a
bw:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	E = e + 868
	cU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+872))
	gt = *(*int32)(unsafe.Add(a, uint32(e)+876))
	if cV == gt {
		goto bK
	}
	c3 = cV
bL:
	bd = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+872)) = bd
	if bd == 0 {
		goto a8
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	c4 = gv + bd<<3
	c5 = 8
	c6 = cU - c5
	*(*int32)(unsafe.Add(a, uint32(c4-4))) = c6
	*(*int32)(unsafe.Add(a, uint32(c4-c5))) = g
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)))))
	if 1 < uint32(gw) {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cU-4)))
	gy = *(*int32)(unsafe.Add(a, uint32(e)+64))
	c7 = gx + gy + 8
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = c7
	gz = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(c7) <= uint32(gz<<3) {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	gA = *(*int32)(unsafe.Add(a, uint32(c8)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+968))
	if gB == 3 {
		goto F
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if gC != 99 {
		goto F
	}
	gD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = gE - 1
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(c9) <= uint32(be) {
		goto bM
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+be<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(e))) = gG - -1048576
	gH = *(*int32)(unsafe.Add(a, uint32(c8)))
	bf = *(*int32)(unsafe.Add(a, uint32(gH)+68))
	gI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bf)+1260)), base.Ui32(int32(1))))
	gJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bf)+1276)), uint32(gJ))
	m.StepsLeft = b - 1
	Fn7353(m, bf)
	a = m.M
	b = m.StepsLeft
F:
	goto a
bK:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == e+880 {
		an = 16
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if am == 0 {
		an = 1
		goto G
	}
	if 134217727 < uint32(am) {
		goto bN
	}
	a8 = 1
	cW = am << 4
	an = am<<(uint(a8)%32) | base.B2i32(7 < uint32(a8<<(uint(0-base.I32_clz(cW-a8))%32)-cW))
G:
	m.StepsLeft = b - 1
	W = Fn1061(m, an<<3)
	a = m.M
	b = m.StepsLeft
	if e+880 == F {
		goto bO
	}
	if W == 0 {
		goto bP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if c0 != 0 {
		goto bQ
	}
bR:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	ao = 1
q:
	if ao == 0 {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+872))
	c3 = gu
	goto bL
bN:
	ao = 0
	goto q
bO:
	if W == 0 {
		goto bS
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cX == 0 {
		goto H
	}
	a9 = W
	ba = F
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = h0
	cY = 8
	cZ = ba + cY
	if uint32(cZ) < uint32(F+cX<<3) {
		a9 = a9 + cY
		ba = cZ
		goto bT
	}
	goto H
bS:
	ao = 0
	goto q
bP:
	ao = 0
	goto q
bQ:
	bb = W
	bc = F
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = h1
	c1 = 8
	c2 = bc + c1
	if uint32(c2) < uint32(F+c0<<3) {
		bb = bb + c1
		bc = c2
		goto bU
	}
	goto bR
bM:
	m.StepsLeft = b - 1
	Fn10874(m, be, c9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	bi = bh
	goto by
bz:
	df = 2
	if uint32(dc) < uint32(int32(uint32(bi)>>(uint(df)%32))) {
		goto bV
	}
	dg = bh
bW:
	m.StepsLeft = b - 1
	gO = Fn1135(m, k, dg)
	a = m.M
	b = m.StepsLeft
	if gO == 2 {
		dD = db
		goto bI
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	di = 32 - dh
	dj = dh
	dk = di
	dl = int32(1) << (uint(di) % 32)
	bj = gP
	goto bA
bV:
	dg = df << (uint(bg) % 32)
	goto bW
bB:
	ap = dm
	goto bC
bD:
	if bj != 0 {
		goto bX
	}
	dq = 0
bY:
	dx = aq
	dy = bk
	dz = aq + dq<<2
	goto bF
bX:
	dq = dl
	goto bY
bG:
	gR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = gR - dB
	dC = ap | dB
	goto bH
bJ:
	m.StepsLeft = b - 1
	Fn10874(m, bq, dG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bs = dH
	goto aU
aV:
	hk = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(hk)+68))
	if bu != bt {
		goto I
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bt)+112))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+968))
	if hm&-2 == 2 {
		goto I
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(hn)+3668)) = uint8(dN)
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	ho = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ar)+4020)), base.Ui32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ar)+944))
	if dO == 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)+940))
	dP = dO << 2
	bw = dP - 4
	dQ = 28
	if bw&dQ != dQ {
		goto bZ
	}
	dV = bv
b0:
	if uint32(bw) < 28 {
		goto J
	}
	n = dV
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(n)))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(hq)+2316)) = uint8(A)
	hr = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*uint8)(unsafe.Add(a, uint32(hr)+2316)) = uint8(A)
	hs = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*uint8)(unsafe.Add(a, uint32(hs)+2316)) = uint8(A)
	ht = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*uint8)(unsafe.Add(a, uint32(ht)+2316)) = uint8(A)
	hu = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*uint8)(unsafe.Add(a, uint32(hu)+2316)) = uint8(A)
	hv = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*uint8)(unsafe.Add(a, uint32(hv)+2316)) = uint8(A)
	hw = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*uint8)(unsafe.Add(a, uint32(hw)+2316)) = uint8(A)
	hx = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*uint8)(unsafe.Add(a, uint32(hx)+2316)) = uint8(A)
	dW = n + 32
	if dW != bv+dP {
		n = dW
		goto b1
	}
J:
	hy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ar)+4020)), base.Ui32(int32(1))))
	hz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+3196))))
	if hz == 99 {
		goto aW
	}
	goto a
I:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	bx = bv
	dR = 0 - (int32(uint32(bw)>>2)+1)&7
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bx)))
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(hp)+2316)) = uint8(dS)
	dT = bx + 4
	dU = dR + dS
	if dU != 0 {
		bx = dT
		dR = dU
		goto b2
	}
	dV = dT
	goto b0
K:
	m.StepsLeft = b - 1
	Fn1062(m, d0)
	a = m.M
	b = m.StepsLeft
	G = X
	goto d
aY:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bz = hL - 8
	dZ = 1
	hM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bz))), base.Ui32(dZ)))
	if hM != dZ {
		G = X
		goto d
	}
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	d0 = bz
	goto K
aX:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d0 = hK
	goto K
ae:
	hQ = 8
	hR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bA)+8))))
	hS = hR - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bA)+8)), uint32(hS))
	goto af
}
func Fn2665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, c, w, bG, bH, p, aC, aD, bI, aE, aF, bJ, bK, aG, U int32
	var aH, aI, aJ, aK, bL, aL, aM, bM, bN, aN, aO, aP, bO, aQ, aR, bP int32
	var bQ, aS, bR, V, bS, W, bT, bU, g, aT, aU, aV, q, aW, bV, bW int32
	var bX, X, bY, Y, bZ, b0, b1, b2, b3, B, b4, b5, b6, b7, b8, C int32
	var b9, aX, D, ca, t, E, F, cb, cc, G, Z, aa, ab, cd, ce, ac int32
	var cf, cg, d, ch, ci, cj, ad, x, aY, aZ, ck, a0, a1, cl, cm, a2 int32
	var a3, cn, a4, a5, a6, y, a7, ae, a8, a9, ba, co, bb, bc, cp, cq int32
	var bd, cr, H, cs, ct, I, af, ag, ah, cu, cv, ai, cw, cx, e, cy int32
	var cz, cA, aj, ak, z, al, cB, be, bf, cC, cD, bg, bh, cE, bi, cF int32
	var bj, bk, bl, bm, bn, cG, cH, bo, cI, bp, bq, cJ, J, r, am, an int32
	var K, br, L, cK, cL, N, ao, ap, aq, cM, cN, ar, cO, cP, i, bs int32
	var cQ, bt, cR, cS, cT, cU, bu, cV, cW, cX, as, cY, l, cZ, c0, u int32
	var v, c1, c2, c3, bv, bw, bx, by, bz, c4, bA, c5, at, c6, A, c7 int32
	var c8, c9, O, da, db, P, au, av, aw, dc, dd, ax, de, df, j, dg int32
	var dh, di, s, dj, Q, dk, dl, R, ay, az, aA, dm, dn, aB, do, dp int32
	var k, dq, dr, ds, bB, f, bC, S, dt, du, dv, bD, T, dw, dx, dy int32
	var dz, dA, dB, dC, n int32
	var dD, bE, dE, dF, bF, dG, dH, dI int64
	o = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	w = l0 + 628
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bH = *(*int32)(unsafe.Add(a, uint32(w+bG<<5)))
	p = l0 + 948
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aC != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bJ = Fn3324(m, p, h+-48, 2)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		n = o
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aG = bK
v:
	if aG&255 != 15 {
		goto w
	}
	U = 0
	aH = 1
	m.StepsLeft = b - 1
	aI = Fn2649(m, l0, U, l1, aH, U, aH)
	a = m.M
	b = m.StepsLeft
	if aI == U {
		n = o
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aJ != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bM = Fn3324(m, p, h+-48, 2)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		n = o
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aN = bN
y:
	if aN&255 != 16 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aO != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bP = Fn3324(m, p, h+-48, 2)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		n = o
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aS = bQ
B:
	if aS&255 != 13 {
		goto C
	}
	bR = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bR)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V + 16
	bS = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = h + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bS
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = h + -48
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bU)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+36))
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(aT)+36)) = aV
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == q {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if X == 0 {
		goto E
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+140))
	C = *(*int32)(unsafe.Add(a, uint32(b8+X<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = X - 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	if b9 == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aX == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
e:
	base.MemoryFill(m, C, int32(0), int32(393))
	D = C
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	if D == 0 {
		f = q
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dD = *(*int64)(unsafe.Add(a, uint32(w+ca<<5)))
	t = l0 + 920
	E = 32
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(cb) < uint32(E) {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aa = (0-Z)&7 + Z
	ab = aa + E
	cd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(cd) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ab
	if aa != 0 {
		d = aa
		goto h
	}
g:
	m.StepsLeft = b - 1
	ce = Fn2611(m, F, E)
	a = m.M
	b = m.StepsLeft
	ac = ce
G:
	if ac != 0 {
		d = ac
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf)+73)) = uint8(cg)
	d = 0
h:
	if d == 0 {
		f = q
		goto a
	}
	ch = 1025
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ch)
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bE
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cj = ci & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cj)
	ad = l0 + 624
	x = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aY != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	cl = Fn3324(m, p, h+-49, 1)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto I
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	a2 = cm
J:
	a3 = a2 & 255
	if a3 != 14 {
		goto K
	}
	bA = h + -48
	c5 = 2
	at = 0
	c6 = m.G0
	A = c6 - 16
	m.G0 = A
	m.StepsLeft = b - 1
	c7 = Fn2617(m, l0, bA)
	a = m.M
	b = m.StepsLeft
	if c7 == at {
		s = at
		goto d
	}
	m.StepsLeft = b - 1
	Fn2678(m, A+8, l0, bA)
	a = m.M
	b = m.StepsLeft
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if c8 == 0 {
		s = at
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	da = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if uint32(da) <= 27 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)+4))
	av = (0-au)&7 + au
	aw = av + 28
	dc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if base.B2i32(uint32(dc) < uint32(aw))|base.B2i32(uint32(aw) < uint32(au)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aw
	if av != 0 {
		j = av
		goto k
	}
j:
	m.StepsLeft = b - 1
	dd = Fn2611(m, O, 28)
	a = m.M
	b = m.StepsLeft
	ax = dd
M:
	if ax != 0 {
		j = ax
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(de)+73)) = uint8(df)
	s = 0
d:
	m.G0 = A + 16
	if s == 0 {
		goto N
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(w+dj<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(s)+8)) = uint32(dH)
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if uint32(dk) <= 27 {
		goto O
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)+4))
	az = (0-ay)&7 + ay
	aA = az + 28
	dm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if base.B2i32(uint32(dm) < uint32(aA))|base.B2i32(uint32(aA) < uint32(ay)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	if az != 0 {
		k = az
		goto m
	}
l:
	m.StepsLeft = b - 1
	dn = Fn2611(m, Q, 28)
	a = m.M
	b = m.StepsLeft
	aB = dn
P:
	if aB != 0 {
		k = aB
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(do)+73)) = uint8(dp)
	bB = 0
Q:
	f = bB
a:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bC != 0 {
		goto R
	}
S:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bD != 0 {
		goto T
	}
U:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	n = f
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return n
u:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aC - aD
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = (bI + aD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aE<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aF)
	aG = aF
	goto v
w:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 270, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = o
	goto b
x:
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aJ - aK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aL = (bL + aK) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aL<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aM)
	aN = aM
	goto y
z:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 265, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = o
	goto b
A:
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aO - aP
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aQ = (bO + aP) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aQ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aR)
	aS = aR
	goto B
C:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 201, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = o
	goto b
D:
	bV = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, bV, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	f = q
	goto a
E:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bZ) < uint32(Y) {
		goto V
	}
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(b1) < uint32(Y) {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	B = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		base.MemoryFill(m, B, int32(0), int32(400))
		b4 = *(*int32)(unsafe.Add(a, uint32(g)))
		b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(b4+b5<<2))) = B
		b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = b6 + 1
		D = B
		goto f
	}
n:
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+73)) = uint8(b7)
	D = 0
	goto f
V:
	m.StepsLeft = b - 1
	b0 = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto n
	}
	goto W
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	b3 = Fn2953(m, g+140, Y-b2)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto n
	}
	goto Y
F:
	m.StepsLeft = b - 1
	cc = Fn2612(m, F, E)
	a = m.M
	b = m.StepsLeft
	ac = cc
	goto G
H:
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aY - aZ
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a0 = (ck + aZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a0<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(a1)
	a2 = a1
	goto J
I:
	f = 0
	goto a
K:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(w+cn<<5))))
	switch a3 - 33 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 174, a6, 1)
	a = m.M
	b = m.StepsLeft
	f = a6
	goto a
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a9 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cp = Fn3324(m, p, h+-1, 2)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto ac
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	bd = cq
ad:
	if bd&255 == 5 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 187, 0, 1)
	a = m.M
	b = m.StepsLeft
ac:
	f = 0
	goto a
Z:
	y = 0
	m.StepsLeft = b - 1
	a7 = Fn2649(m, l0, y, l1, 1, y, y)
	a = m.M
	b = m.StepsLeft
	if a7 == y {
		f = y
		goto a
	}
	ae = x
	a8 = a7
	goto o
aa:
	a4 = 0
	if x == a4 {
		ae = 1
		a8 = a4
		goto o
	}
	a5 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 291, a5, 1)
	a = m.M
	b = m.StepsLeft
	f = a5
	goto a
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dF = *(*int64)(unsafe.Add(a, uint32(w+cr<<5)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(cs) <= 31 {
		goto af
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ag = (0-af)&7 + af
	ah = ag + 32
	cu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(cu) < uint32(ah))|base.B2i32(uint32(ah) < uint32(af)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	if ag != 0 {
		e = ag
		goto q
	}
p:
	m.StepsLeft = b - 1
	cv = Fn2611(m, H, 32)
	a = m.M
	b = m.StepsLeft
	ai = cv
ag:
	if ai != 0 {
		e = ai
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(cw)+73)) = uint8(cx)
	f = 0
	goto a
ab:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a9 - ba
	co = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = (co + ba) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ad+bb<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bc)
	bd = bc
	goto ad
q:
	cy = 1025
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cy)
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 16
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cA = cz & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cA)
	aj = 0
	ak = aj
	z = aj
	al = aj
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cB != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cC = Fn3324(m, p, h+-49, 1)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bg = 1
	bh = cD + bg
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bh
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bi = (cE - bg) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bi
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bj = cF
	bk = bi
	bl = base.B2i32(bh == 0)
aj:
	bm = bj&255 - 14
	if int32(1)<<(uint(bm)%32)&1572865 != 0 {
		goto ak
	}
	bn = 0
al:
	if bn == 0 {
		goto am
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cK = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(cK) <= 23 {
		goto an
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ap = (0-ao)&7 + ao
	aq = ap + 24
	cM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(cM) < uint32(aq))|base.B2i32(uint32(aq) < uint32(ao)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aq
	if ap != 0 {
		i = ap
		goto t
	}
s:
	m.StepsLeft = b - 1
	cN = Fn2611(m, L, 24)
	a = m.M
	b = m.StepsLeft
	ar = cN
ao:
	if ar != 0 {
		i = ar
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+73)) = uint8(cP)
	f = 0
	goto a
af:
	m.StepsLeft = b - 1
	ct = Fn2612(m, H, 32)
	a = m.M
	b = m.StepsLeft
	ai = ct
	goto ag
ah:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(be+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bf)
	bj = bf
	bk = be
	bl = 0
	goto aj
ai:
	f = 0
	goto a
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c2))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c3 + 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if bv == 1026 {
		goto ap
	}
	bz = bv
aq:
	if bz != 1047 {
		ak = u
		z = v
		al = J
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c4 | 1
	ak = u
	z = v
	al = J
	goto r
ar:
	if am == 1001 {
		u = an
		v = K
		goto c
	}
	as = 0
	cY = m.G0
	l = cY - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(as)
	m.StepsLeft = b - 1
	cZ = Fn2743(m, l0, l+4, 285, l+12)
	a = m.M
	b = m.StepsLeft
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if 3 <= uint32(c0) {
		goto as
	}
	m.G0 = l + 16
	if cZ == 0 {
		f = as
		goto a
	}
	u = 1
	v = K
	goto c
at:
	f = 0
	goto a
ak:
	bn = base.B2i32(uint32(bm) <= 20)
	goto al
am:
	if z != 0 {
		goto au
	}
	J = al
av:
	m.StepsLeft = b - 1
	r = Fn2642(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto aw
	}
	if ak != 0 {
		u = 1
		v = z
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if z != 0 {
		goto ax
	}
	u = 0
	v = base.B2i32(am == 1062)
	goto c
au:
	if bl != 0 {
		goto ay
	}
	bq = bk
az:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+628+(bq<<5+32)&96)))
	J = cJ
	goto av
ay:
	m.StepsLeft = b - 1
	cG = Fn3324(m, p, h+-1, 1)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto at
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cH + bo
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bp = (cI - bo) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bp
	bq = bp
	goto az
aw:
	f = 0
	goto a
ax:
	an = 0
	K = 1
	br = am - 1047
	if base.B2i32(24 < uint32(br))|base.B2i32(K<<(uint(br)%32)&16778497 == an) != 0 {
		goto ar
	}
	u = an
	v = K
	goto c
t:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = 1051
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a8
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bt
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cS = cR & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(cS)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = base.I64_extend_i32_u(bs)<<32 | dE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	cT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cT))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i + 12
	cU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cU + bu
	cV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+28)))
	if cW&bu == bt {
		x = ae
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cX | 1
	x = ae
	goto i
an:
	m.StepsLeft = b - 1
	cL = Fn2612(m, L, 24)
	a = m.M
	b = m.StepsLeft
	ar = cL
	goto ao
as:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bw = r
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if by == 1026 {
		bw = bx
		goto aA
	}
	bz = by
	goto aq
k:
	dg = 1077
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	di = dh & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(di)
	dG = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = dG
	s = j
	goto d
L:
	m.StepsLeft = b - 1
	db = Fn2612(m, O, 28)
	a = m.M
	b = m.StepsLeft
	ax = db
	goto M
N:
	f = 0
	goto a
m:
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(s)+8)))
	dq = 1050
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(dq)
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ds = dr & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ds)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = base.I64_extend_i32_u(bH) | dI<<32
	bB = k
	goto Q
O:
	m.StepsLeft = b - 1
	dl = Fn2612(m, Q, 28)
	a = m.M
	b = m.StepsLeft
	aB = dl
	goto P
R:
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(S)+700))
	du = *(*int32)(unsafe.Add(a, uint32(S)+704))
	*(*int32)(unsafe.Add(a, uint32(dt+du<<2))) = bC
	dv = *(*int32)(unsafe.Add(a, uint32(S)+704))
	*(*int32)(unsafe.Add(a, uint32(S)+704)) = dv + 1
	goto S
T:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+140))
	dx = *(*int32)(unsafe.Add(a, uint32(T)+144))
	*(*int32)(unsafe.Add(a, uint32(dw+dx<<2))) = bD
	dy = *(*int32)(unsafe.Add(a, uint32(T)+144))
	*(*int32)(unsafe.Add(a, uint32(T)+144)) = dy + 1
	goto U
}
func Fn2853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, c, w, bG, bH, p, aC, aD, bI, aE, aF, bJ, bK, aG, U int32
	var aH, aI, aJ, aK, bL, aL, aM, bM, bN, aN, aO, aP, bO, aQ, aR, bP int32
	var bQ, aS, bR, V, bS, W, bT, bU, g, aT, aU, aV, q, aW, bV, bW int32
	var bX, X, bY, Y, bZ, b0, b1, b2, b3, B, b4, b5, b6, b7, b8, C int32
	var b9, aX, D, ca, t, E, F, cb, cc, G, Z, aa, ab, cd, ce, ac int32
	var cf, cg, d, ch, ci, cj, ad, x, aY, aZ, ck, a0, a1, cl, cm, a2 int32
	var a3, cn, a4, a5, a6, y, a7, ae, a8, a9, ba, co, bb, bc, cp, cq int32
	var bd, cr, H, cs, ct, I, af, ag, ah, cu, cv, ai, cw, cx, e, cy int32
	var cz, cA, aj, ak, z, al, cB, be, bf, cC, cD, bg, bh, cE, bi, cF int32
	var bj, bk, bl, bm, bn, cG, cH, bo, cI, bp, bq, cJ, J, r, am, an int32
	var K, br, L, cK, cL, N, ao, ap, aq, cM, cN, ar, cO, cP, i, bs int32
	var cQ, bt, cR, cS, cT, cU, bu, cV, cW, cX, as, cY, l, cZ, c0, u int32
	var v, c1, c2, c3, bv, bw, bx, by, bz, c4, bA, c5, at, c6, A, c7 int32
	var c8, c9, O, da, db, P, au, av, aw, dc, dd, ax, de, df, j, dg int32
	var dh, di, s, dj, Q, dk, dl, R, ay, az, aA, dm, dn, aB, do, dp int32
	var k, dq, dr, ds, bB, f, bC, S, dt, du, dv, bD, T, dw, dx, dy int32
	var dz, dA, dB, dC, n int32
	var dD, bE, dE, dF, bF, dG, dH, dI int64
	o = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	w = l0 + 628
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bH = *(*int32)(unsafe.Add(a, uint32(w+bG<<5)))
	p = l0 + 948
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aC != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bJ = Fn3351(m, p, h+-48, 2)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		n = o
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aG = bK
v:
	if aG&255 != 15 {
		goto w
	}
	U = 0
	aH = 1
	m.StepsLeft = b - 1
	aI = Fn2838(m, l0, U, l1, aH, U, aH)
	a = m.M
	b = m.StepsLeft
	if aI == U {
		n = o
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aJ != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bM = Fn3351(m, p, h+-48, 2)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		n = o
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aN = bN
y:
	if aN&255 != 16 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aO != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bP = Fn3351(m, p, h+-48, 2)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		n = o
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aS = bQ
B:
	if aS&255 != 13 {
		goto C
	}
	bR = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bR)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V + 16
	bS = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = h + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bS
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = h + -48
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bU)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+36))
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(aT)+36)) = aV
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == q {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if X == 0 {
		goto E
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+140))
	C = *(*int32)(unsafe.Add(a, uint32(b8+X<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = X - 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+392)))
	if b9 == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aX == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
e:
	base.MemoryFill(m, C, int32(0), int32(393))
	D = C
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	if D == 0 {
		f = q
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dD = *(*int64)(unsafe.Add(a, uint32(w+ca<<5)))
	t = l0 + 920
	E = 32
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(cb) < uint32(E) {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aa = (0-Z)&7 + Z
	ab = aa + E
	cd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(cd) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ab
	if aa != 0 {
		d = aa
		goto h
	}
g:
	m.StepsLeft = b - 1
	ce = Fn2611(m, F, E)
	a = m.M
	b = m.StepsLeft
	ac = ce
G:
	if ac != 0 {
		d = ac
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf)+73)) = uint8(cg)
	d = 0
h:
	if d == 0 {
		f = q
		goto a
	}
	ch = 1025
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ch)
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bE
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cj = ci & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cj)
	ad = l0 + 624
	x = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aY != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	cl = Fn3351(m, p, h+-49, 1)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto I
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	a2 = cm
J:
	a3 = a2 & 255
	if a3 != 14 {
		goto K
	}
	bA = h + -48
	c5 = 2
	at = 0
	c6 = m.G0
	A = c6 - 16
	m.G0 = A
	m.StepsLeft = b - 1
	c7 = Fn2617(m, l0, bA)
	a = m.M
	b = m.StepsLeft
	if c7 == at {
		s = at
		goto d
	}
	m.StepsLeft = b - 1
	Fn2678(m, A+8, l0, bA)
	a = m.M
	b = m.StepsLeft
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if c8 == 0 {
		s = at
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	da = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if uint32(da) <= 27 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(P)+4))
	av = (0-au)&7 + au
	aw = av + 28
	dc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if base.B2i32(uint32(dc) < uint32(aw))|base.B2i32(uint32(aw) < uint32(au)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aw
	if av != 0 {
		j = av
		goto k
	}
j:
	m.StepsLeft = b - 1
	dd = Fn2611(m, O, 28)
	a = m.M
	b = m.StepsLeft
	ax = dd
M:
	if ax != 0 {
		j = ax
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(de)+73)) = uint8(df)
	s = 0
d:
	m.G0 = A + 16
	if s == 0 {
		goto N
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(w+dj<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(s)+8)) = uint32(dH)
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if uint32(dk) <= 27 {
		goto O
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)+4))
	az = (0-ay)&7 + ay
	aA = az + 28
	dm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if base.B2i32(uint32(dm) < uint32(aA))|base.B2i32(uint32(aA) < uint32(ay)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	if az != 0 {
		k = az
		goto m
	}
l:
	m.StepsLeft = b - 1
	dn = Fn2611(m, Q, 28)
	a = m.M
	b = m.StepsLeft
	aB = dn
P:
	if aB != 0 {
		k = aB
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(do)+73)) = uint8(dp)
	bB = 0
Q:
	f = bB
a:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bC != 0 {
		goto R
	}
S:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bD != 0 {
		goto T
	}
U:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	n = f
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return n
u:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aC - aD
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = (bI + aD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aE<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aF)
	aG = aF
	goto v
w:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 270, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = o
	goto b
x:
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aJ - aK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aL = (bL + aK) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aL<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aM)
	aN = aM
	goto y
z:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 265, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = o
	goto b
A:
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aO - aP
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aQ = (bO + aP) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aQ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aR)
	aS = aR
	goto B
C:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 201, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = o
	goto b
D:
	bV = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, bV, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	f = q
	goto a
E:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bZ) < uint32(Y) {
		goto V
	}
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(b1) < uint32(Y) {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	B = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		base.MemoryFill(m, B, int32(0), int32(400))
		b4 = *(*int32)(unsafe.Add(a, uint32(g)))
		b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(b4+b5<<2))) = B
		b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = b6 + 1
		D = B
		goto f
	}
n:
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+73)) = uint8(b7)
	D = 0
	goto f
V:
	m.StepsLeft = b - 1
	b0 = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto n
	}
	goto W
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	b3 = Fn2953(m, g+140, Y-b2)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto n
	}
	goto Y
F:
	m.StepsLeft = b - 1
	cc = Fn2612(m, F, E)
	a = m.M
	b = m.StepsLeft
	ac = cc
	goto G
H:
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aY - aZ
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a0 = (ck + aZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a0<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(a1)
	a2 = a1
	goto J
I:
	f = 0
	goto a
K:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(w+cn<<5))))
	switch a3 - 33 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 174, a6, 1)
	a = m.M
	b = m.StepsLeft
	f = a6
	goto a
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a9 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cp = Fn3351(m, p, h+-1, 2)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto ac
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	bd = cq
ad:
	if bd&255 == 5 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 187, 0, 1)
	a = m.M
	b = m.StepsLeft
ac:
	f = 0
	goto a
Z:
	y = 0
	m.StepsLeft = b - 1
	a7 = Fn2838(m, l0, y, l1, 1, y, y)
	a = m.M
	b = m.StepsLeft
	if a7 == y {
		f = y
		goto a
	}
	ae = x
	a8 = a7
	goto o
aa:
	a4 = 0
	if x == a4 {
		ae = 1
		a8 = a4
		goto o
	}
	a5 = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 291, a5, 1)
	a = m.M
	b = m.StepsLeft
	f = a5
	goto a
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dF = *(*int64)(unsafe.Add(a, uint32(w+cr<<5)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(cs) <= 31 {
		goto af
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ag = (0-af)&7 + af
	ah = ag + 32
	cu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(cu) < uint32(ah))|base.B2i32(uint32(ah) < uint32(af)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	if ag != 0 {
		e = ag
		goto q
	}
p:
	m.StepsLeft = b - 1
	cv = Fn2611(m, H, 32)
	a = m.M
	b = m.StepsLeft
	ai = cv
ag:
	if ai != 0 {
		e = ai
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(cw)+73)) = uint8(cx)
	f = 0
	goto a
ab:
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a9 - ba
	co = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = (co + ba) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ad+bb<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(bc)
	bd = bc
	goto ad
q:
	cy = 1025
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cy)
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 16
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cA = cz & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cA)
	aj = 0
	ak = aj
	z = aj
	al = aj
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cB != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cC = Fn3351(m, p, h+-49, 1)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bg = 1
	bh = cD + bg
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bh
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bi = (cE - bg) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bi
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bj = cF
	bk = bi
	bl = base.B2i32(bh == 0)
aj:
	bm = bj&255 - 14
	if int32(1)<<(uint(bm)%32)&1572865 != 0 {
		goto ak
	}
	bn = 0
al:
	if bn == 0 {
		goto am
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cK = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(cK) <= 23 {
		goto an
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ap = (0-ao)&7 + ao
	aq = ap + 24
	cM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(cM) < uint32(aq))|base.B2i32(uint32(aq) < uint32(ao)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aq
	if ap != 0 {
		i = ap
		goto t
	}
s:
	m.StepsLeft = b - 1
	cN = Fn2611(m, L, 24)
	a = m.M
	b = m.StepsLeft
	ar = cN
ao:
	if ar != 0 {
		i = ar
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO)+73)) = uint8(cP)
	f = 0
	goto a
af:
	m.StepsLeft = b - 1
	ct = Fn2612(m, H, 32)
	a = m.M
	b = m.StepsLeft
	ai = ct
	goto ag
ah:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(be+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bf)
	bj = bf
	bk = be
	bl = 0
	goto aj
ai:
	f = 0
	goto a
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c2))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c3 + 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if bv == 1026 {
		goto ap
	}
	bz = bv
aq:
	if bz != 1047 {
		ak = u
		z = v
		al = J
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c4 | 1
	ak = u
	z = v
	al = J
	goto r
ar:
	if am == 1001 {
		u = an
		v = K
		goto c
	}
	as = 0
	cY = m.G0
	l = cY - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(as)
	m.StepsLeft = b - 1
	cZ = Fn2743(m, l0, l+4, 285, l+12)
	a = m.M
	b = m.StepsLeft
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if 3 <= uint32(c0) {
		goto as
	}
	m.G0 = l + 16
	if cZ == 0 {
		f = as
		goto a
	}
	u = 1
	v = K
	goto c
at:
	f = 0
	goto a
ak:
	bn = base.B2i32(uint32(bm) <= 20)
	goto al
am:
	if z != 0 {
		goto au
	}
	J = al
av:
	m.StepsLeft = b - 1
	r = Fn2834(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto aw
	}
	if ak != 0 {
		u = 1
		v = z
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if z != 0 {
		goto ax
	}
	u = 0
	v = base.B2i32(am == 1062)
	goto c
au:
	if bl != 0 {
		goto ay
	}
	bq = bk
az:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+628+(bq<<5+32)&96)))
	J = cJ
	goto av
ay:
	m.StepsLeft = b - 1
	cG = Fn3351(m, p, h+-1, 1)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto at
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cH + bo
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bp = (cI - bo) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bp
	bq = bp
	goto az
aw:
	f = 0
	goto a
ax:
	an = 0
	K = 1
	br = am - 1047
	if base.B2i32(24 < uint32(br))|base.B2i32(K<<(uint(br)%32)&16778497 == an) != 0 {
		goto ar
	}
	u = an
	v = K
	goto c
t:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = 1051
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cQ)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a8
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bt
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cS = cR & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(cS)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = base.I64_extend_i32_u(bs)<<32 | dE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	cT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cT))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i + 12
	cU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cU + bu
	cV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+28)))
	if cW&bu == bt {
		x = ae
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cX | 1
	x = ae
	goto i
an:
	m.StepsLeft = b - 1
	cL = Fn2612(m, L, 24)
	a = m.M
	b = m.StepsLeft
	ar = cL
	goto ao
as:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bw = r
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if by == 1026 {
		bw = bx
		goto aA
	}
	bz = by
	goto aq
k:
	dg = 1077
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	di = dh & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(di)
	dG = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = dG
	s = j
	goto d
L:
	m.StepsLeft = b - 1
	db = Fn2612(m, O, 28)
	a = m.M
	b = m.StepsLeft
	ax = db
	goto M
N:
	f = 0
	goto a
m:
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(s)+8)))
	dq = 1050
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(dq)
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ds = dr & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ds)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = base.I64_extend_i32_u(bH) | dI<<32
	bB = k
	goto Q
O:
	m.StepsLeft = b - 1
	dl = Fn2612(m, Q, 28)
	a = m.M
	b = m.StepsLeft
	aB = dl
	goto P
R:
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(S)+700))
	du = *(*int32)(unsafe.Add(a, uint32(S)+704))
	*(*int32)(unsafe.Add(a, uint32(dt+du<<2))) = bC
	dv = *(*int32)(unsafe.Add(a, uint32(S)+704))
	*(*int32)(unsafe.Add(a, uint32(S)+704)) = dv + 1
	goto S
T:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+140))
	dx = *(*int32)(unsafe.Add(a, uint32(T)+144))
	*(*int32)(unsafe.Add(a, uint32(dw+dx<<2))) = bD
	dy = *(*int32)(unsafe.Add(a, uint32(T)+144))
	*(*int32)(unsafe.Add(a, uint32(T)+144)) = dy + 1
	goto U
}
func Fn3069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cU, c, L, ar, cV, cW, T, bk, as, cX, cY, at, au, bl, cZ, c0 int32
	var F, c1, c2, c3, c4, av, p, aw, bm, c5, c6, c7, bn, c8, c9, bo int32
	var da, db, dc, ax, dd, bp, bq, de, df, U, dg, dh, di, N, l, br int32
	var bs, dj, ay, bt, dk, dl, dm, dn, do, bu, dp, dq, az, dr, aA, ds int32
	var aB, bv, dt, bw, du, dv, G, aC, dw, aD, bx, dx, dy, k, dz, dA int32
	var by, dB, H, dC, dD, dE, aE, bz, dF, dG, dH, dI, dJ, bA, dK, dL int32
	var bB, bC, dM, D, bD, dN, dO, q, aF, bE, dP, dQ, dR, dS, dT, bF int32
	var dU, dV, dW, aG, dX, g, bG, dY, I, aH, bH, bI, dZ, d0, d1, d2 int32
	var bJ, d3, d4, bK, d5, d6, bL, d7, d8, aI, aJ, d9, ea, eb, E, ec int32
	var ed, ee, ef, aK, r, aL, bM, eg, eh, ei, bN, ej, ek, bO, el, em int32
	var en, aM, eo, bP, bQ, ep, eq, V, aN, er, s, aO, bR, es, et, eu int32
	var ev, ew, bS, ex, ey, ez, aP, eA, aQ, eB, aR, eC, eD, y, eE, eF int32
	var eG, eH, eI, t, aS, bT, eJ, eK, eL, eM, eN, bU, eO, eP, eQ, aT int32
	var eR, h, bV, eS, J, aU, bW, bX, eT, eU, eV, eW, bY, eX, eY, bZ int32
	var eZ, e0, b0, e1, e2, aV, aW, b1, e3, e4, O, W, aX, X, A, b2 int32
	var e5, b3, e6, e7, b4, b5, b6, aY, b7, e8, e9, aZ, fa, fb, u, a0 int32
	var b8, fc, fd, fe, b9, ff, fg, fh, a1, fi, fj, fk, fl, v, a2, ca int32
	var fm, fn, fo, cb, fp, fq, fr, a3, fs, Y, ft, fu, fv, a4, cc, fw int32
	var fx, K, fy, fz, fA, fB, P, Z, fC, fD, fE, f, w, a5, cd, fF int32
	var fG, fH, fI, fJ, fK, ce, fL, fM, cf, fN, Q, n, a6, cg, fO, fP int32
	var fQ, fR, fS, ch, fT, fU, fV, a7, fW, R, e, fX, a8, fY, fZ, ci int32
	var aa, f0, f1, f2, f3, f4, f5, cj, ck, f6, f7, S, f8, cl, f9, ga int32
	var gb, gc, gd, ge, ab, x, a9, cm, gf, gg, gh, gi, gj, cn, gk, gl int32
	var gm, ba, gn, i, gp, co, B, cp, gq, gr, gs, gt, gu, cq, gv, gw int32
	var gx, gy, bb, cr, cs, gz, ct, gA, gB, cu, gC, gD, bc, gE, bd, o int32
	var gF, C, gG, gH, cv, ac, gI, gJ, gK, gL, gM, gN, ad, cw, gO, ae int32
	var cx, cy, gP, af, cz, cA, be, ag, cB, cC, ah, cD, bf, ai, cE, cF int32
	var gQ, aj, cG, cH, bg, ak, cI, cJ, al, gR, j, gS, am, cK, gT, gU int32
	var gV, gW, gX, cL, gY, gZ, g0, g1, cM, g2, g3, cN, g4, g5, bh, g6 int32
	var bi, z, g7, cO, an, g8, g9, ha, hb, hc, ao, cP, cQ, hd, he, hf int32
	var ap, hg, hh, cR, aq, hi, hj, hk, hl, hm, d, bj, hn int32
	var ho, hp, hq, cS, cT int64
	_, _ = gz, gY
	cU = m.G0
	c = cU - 144
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if ar == 0 {
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ar)+104))
	*(*int32)(unsafe.Add(a, uint32(ar)+104)) = cW + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+92))
	as = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if as == 0 {
		at = T
		au = bk
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(as)+104))
	cY = *(*int32)(unsafe.Add(a, uint32(as)+108))
	if uint32(cY) <= uint32(cX) {
		bl = T
		goto K
	}
	at = T
	au = bk
s:
	if uint32(au) < uint32(c) {
		goto L
	}
	bl = at
K:
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+72)) = uint8(cZ)
	d = 0
a:
	bj = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if bj != 0 {
		goto M
	}
N:
	m.G0 = c + 144
	m.StepsLeft = b
	return d
L:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch c0 - 1014 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3, 7:
		goto R
	case 4:
		goto S
	default:
	case 6:
		goto T
	case 8, 14:
		goto U
	}
	b3 = 0
	m.StepsLeft = b - 1
	e6 = Fn3021(m, l0, l1, b3, b3)
	a = m.M
	b = m.StepsLeft
	d = e6
	goto a
J:
	cV = *(*int32)(unsafe.Add(a, uint32(L)+92))
	at = L
	au = cV
	goto s
c:
	d = 1
	goto a
e:
	Z = 0
	m.StepsLeft = b - 1
	fC = Fn3071(m, l0, O, c+8, l2)
	a = m.M
	b = m.StepsLeft
	if fC == Z {
		ap = Z
		goto k
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if fD == 1022 {
		goto V
	}
W:
	cP = 0
	cQ = c + 8
	m.StepsLeft = b - 1
	hd = Fn3034(m, l0, W, 1, base.B2i32(b2&4194304 != cP), cQ)
	a = m.M
	b = m.StepsLeft
	if hd == cP {
		ap = Z
		goto k
	}
	he = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.StepsLeft = b - 1
	hf = Fn3090(m, cQ, aX, he)
	a = m.M
	b = m.StepsLeft
	ap = hf
k:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if hg == 0 {
		goto t
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if hh == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cR != 0 {
		goto X
	}
Y:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hm
t:
	if ap != 0 {
		goto c
	}
	d = 0
	goto a
u:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	switch fy - 1014 {
	case 0, 1:
		goto Z
	default:
		P = W
		goto e
	case 16:
		goto aa
	}
ab:
	switch X - 117 {
	case 0, 5:
		goto u
	default:
		P = l1
		goto e
	}
Q:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(e7))))
	b5 = 1109
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.B2i32(b4 != b5)
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	aY = c + 8
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b4 == b5 {
		goto ac
	}
	aZ = 0
	m.StepsLeft = b - 1
	fa = Fn3069(m, l0, b7, l2, aZ)
	a = m.M
	b = m.StepsLeft
	if fa == aZ {
		a4 = aZ
		goto l
	}
ad:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if fb != 1020 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b8 = a0 + 1
	if b8 < 0 {
		cc = u
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if a0 == fc {
		goto ae
	}
	b9 = b8
af:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b9
	ff = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fg = 52
	*(*uint8)(unsafe.Add(a, uint32(ff+a0))) = uint8(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(u)+184))
	a1 = fh + 1
	*(*int32)(unsafe.Add(a, uint32(u)+184)) = a1
	fi = *(*int32)(unsafe.Add(a, uint32(u)+180))
	if uint32(fi) < uint32(a1) {
		goto ag
	}
ah:
	fj = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	fk = Fn2992(m, fj, 155, l2+20)
	a = m.M
	b = m.StepsLeft
	if fk != 0 {
		goto v
	}
	K = 0
f:
	if K == 0 {
		d = b6
		goto a
	}
	goto c
U:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(W)+24))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = A
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = A
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	b2 = *(*int32)(unsafe.Add(a, uint32(X<<3)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32(b2)>>22) & base.B2i32(aX == 1)
	if base.B2i32(l3 == A)|base.B2i32(X != 117) != 0 {
		goto ab
	}
	e5 = 121
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(e5)
	goto u
R:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+16))
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eF
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cT
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	eH = Fn3069(m, l0, eG, l2, y)
	a = m.M
	b = m.StepsLeft
	if eH == y {
		d = y
		goto a
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if eI == 1021 {
		goto ai
	}
aj:
	b1 = c + 8
	m.StepsLeft = b - 1
	e3 = Fn3189(m, b1)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		d = y
		goto a
	}
	m.StepsLeft = b - 1
	e4 = Fn3190(m, b1)
	a = m.M
	b = m.StepsLeft
	if e4 != 0 {
		goto c
	}
	d = y
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	E = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ed = Fn3069(m, l0, ec, l2, E)
	a = m.M
	b = m.StepsLeft
	if ed == E {
		d = E
		goto a
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ee == 1020 {
		goto ak
	}
al:
	aN = c + 8
	er = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if er != 1 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bR = aO + 1
	if bR < 0 {
		goto am
	}
	eu = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aO == eu {
		goto an
	}
	bS = bR
ao:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bS
	ex = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ey = 228
	*(*uint8)(unsafe.Add(a, uint32(ex+aO))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(s)+184))
	aP = ez + 1
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = aP
	eA = *(*int32)(unsafe.Add(a, uint32(s)+180))
	if uint32(aP) <= uint32(eA) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = aP
x:
	aQ = 1
y:
	if aQ == 0 {
		d = E
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aR = 0
	m.StepsLeft = b - 1
	eC = Fn3021(m, l0, eB, aR, aR)
	a = m.M
	b = m.StepsLeft
	if eC == aR {
		d = E
		goto a
	}
	m.StepsLeft = b - 1
	eD = Fn3093(m, aN)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto c
	}
	d = E
	goto a
O:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	bx = base.B2i32(dw != 1109)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	if bx == aD {
		goto ap
	}
	bD = 0
	m.StepsLeft = b - 1
	dN = Fn3069(m, l0, aC, l2, bD)
	a = m.M
	b = m.StepsLeft
	if dN == bD {
		goto m
	}
aq:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dO != 1018 {
		goto z
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bE = aF + 1
	if bE < 0 {
		goto ar
	}
	dR = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aF == dR {
		goto as
	}
	bF = bE
at:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bF
	dU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dV = 52
	*(*uint8)(unsafe.Add(a, uint32(dU+aF))) = uint8(dV)
	dW = *(*int32)(unsafe.Add(a, uint32(q)+184))
	aG = dW + 1
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = aG
	dX = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(dX) < uint32(aG) {
		goto au
	}
av:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	bG = 0
	m.StepsLeft = b - 1
	dY = Fn2990(m, g, 155, l2+20)
	a = m.M
	b = m.StepsLeft
	if dY == bG {
		aI = bG
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if aH != -1 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = I
	bI = I + 5
	if bI < 0 {
		goto ay
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+300))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(d2-I) <= 4 {
		goto az
	}
	bK = bI
aA:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bK
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d6 = 151
	*(*uint8)(unsafe.Add(a, uint32(d5+I))) = uint8(d6)
	bL = *(*int32)(unsafe.Add(a, uint32(g)+184))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(d7) < uint32(bL) {
		goto aB
	}
aC:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(d8+I)+1)) = d1
	aJ = 1
A:
	if aJ != 0 {
		goto z
	}
m:
	d = 0
	goto a
P:
	N = m.G0
	l = N + -64
	m.G0 = l
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if base.B2i32(bs&4 == 0)|bs&67112960 != 0 {
		goto B
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(br)+33)))
	if dj&512 == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = ay + 1
	if bt < 0 {
		goto aD
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay == dm {
		goto aE
	}
	bu = bt
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = 192
	*(*uint8)(unsafe.Add(a, uint32(dp+ay))) = uint8(dq)
	az = 1
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aA = dr + az
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aA
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aA) <= uint32(ds) {
		G = az
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aA
	G = az
g:
	m.G0 = l - -64
	if G != 0 {
		goto c
	}
	d = 0
	goto a
S:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c2 = Fn3069(m, l0, c1, l2, F)
	a = m.M
	b = m.StepsLeft
	if c2 == F {
		d = F
		goto a
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if c3 == 1018 {
		goto aG
	}
aH:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	m.StepsLeft = b - 1
	di = Fn3193(m, c+8, dh)
	a = m.M
	b = m.StepsLeft
	if di != 0 {
		goto c
	}
	d = F
	goto a
aG:
	c4 = m.G0
	av = c4 - 16
	m.G0 = av
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bm = aw + 1
	if bm < 0 {
		goto aI
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aw == c7 {
		goto aJ
	}
	bo = bm
aK:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bo
	da = *(*int32)(unsafe.Add(a, uint32(p)+16))
	db = 52
	*(*uint8)(unsafe.Add(a, uint32(da+aw))) = uint8(db)
	dc = *(*int32)(unsafe.Add(a, uint32(p)+184))
	ax = dc + 1
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = ax
	dd = *(*int32)(unsafe.Add(a, uint32(p)+180))
	if uint32(dd) < uint32(ax) {
		goto aL
	}
aM:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	de = Fn2990(m, bq, 155, l2+20)
	a = m.M
	b = m.StepsLeft
	if de == bp {
		U = bp
		goto o
	}
	m.StepsLeft = b - 1
	df = Fn2991(m, bq, av+12)
	a = m.M
	b = m.StepsLeft
	U = df
o:
	m.G0 = av + 16
	if U == 0 {
		d = F
		goto a
	}
	goto aH
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c5)+74)) = uint8(c6)
	U = 0
	goto o
aJ:
	bn = 0
	m.StepsLeft = b - 1
	c8 = Fn2959(m, p+12, 1)
	a = m.M
	b = m.StepsLeft
	if c8 == bn {
		U = bn
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bo = c9 + 1
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = ax
	goto aM
B:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = aB
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 536870925
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l0
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, N+-16, bv, 536870925)
	a = m.M
	b = m.StepsLeft
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+56)))
	if dt != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn3088(m, N+-40, bv, l0, 536870925)
	a = m.M
	b = m.StepsLeft
aO:
	bw = 0
	m.StepsLeft = b - 1
	du = Fn3141(m, N+-60)
	a = m.M
	b = m.StepsLeft
	if du == bw {
		G = bw
		goto g
	}
	m.StepsLeft = b - 1
	dv = Fn3193(m, N+-32, 536871163)
	a = m.M
	b = m.StepsLeft
	G = dv
	goto g
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(dk)+74)) = uint8(dl)
	G = 0
	goto g
aE:
	m.StepsLeft = b - 1
	dn = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		do = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bu = do + 1
		goto aF
	}
	G = 0
	goto g
aN:
	ho = *(*int64)(unsafe.Add(a, uint32(l)+48))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ho
	goto aO
z:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	m.StepsLeft = b - 1
	eb = Fn3193(m, c+8, ea)
	a = m.M
	b = m.StepsLeft
	if eb != 0 {
		goto c
	}
	d = 0
	goto a
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	dy = m.G0
	k = dy - 48
	m.G0 = k
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	m.StepsLeft = b - 1
	dA = Fn2986(m, l0, dz)
	a = m.M
	b = m.StepsLeft
	if dA == 0 {
		goto aP
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn3087(m, k+16, by, 536871021)
	a = m.M
	b = m.StepsLeft
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if dB != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn3088(m, k+8, by, l0, 536871021)
	a = m.M
	b = m.StepsLeft
	hq = *(*int64)(unsafe.Add(a, uint32(k)+8))
	cS = hq
aR:
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = cS
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 536871021
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = l0
	m.StepsLeft = b - 1
	dC = Fn3141(m, k+16)
	a = m.M
	b = m.StepsLeft
	if dC == H {
		D = H
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+32)))
	if dE != 3 {
		goto aS
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bz = aE + 1
	if bz < 0 {
		goto aT
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aE == dH {
		goto aU
	}
	bA = bz
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bA
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dL = 183
	*(*uint8)(unsafe.Add(a, uint32(dK+aE))) = uint8(dL)
	bB = 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bC) <= uint32(dM) {
		D = bB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bC
	D = bB
d:
	m.G0 = k + 48
	if D != 0 {
		goto aq
	}
	goto m
aP:
	D = 0
	goto d
aQ:
	hp = *(*int64)(unsafe.Add(a, uint32(k)+16))
	cS = hp
	goto aR
aS:
	D = 1
	goto d
aT:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(dF)+74)) = uint8(dG)
	D = H
	goto d
aU:
	m.StepsLeft = b - 1
	dI = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if dI == 0 {
		D = H
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = dJ + 1
	goto aV
ar:
	dP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(dP)+74)) = uint8(dQ)
	d = 0
	goto a
as:
	m.StepsLeft = b - 1
	dS = Fn11124(m, q+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bF = dT + 1
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = aG
	goto av
aW:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aJ = aI
	goto A
aw:
	bH = aH + 5
	if bH < aH {
		goto aW
	}
	if I == bH {
		aI = 1
		goto n
	}
	goto ax
ay:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(dZ)+74)) = uint8(d0)
	aJ = 0
	goto A
az:
	bJ = 0
	m.StepsLeft = b - 1
	d3 = Fn2959(m, g+12, 5)
	a = m.M
	b = m.StepsLeft
	if d3 == bJ {
		aI = bJ
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bK = d4 + 5
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = bL
	goto aC
ak:
	ef = m.G0
	aK = ef - 16
	m.G0 = aK
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bM = aL + 1
	if bM < 0 {
		goto aX
	}
	ei = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aL == ei {
		goto aY
	}
	bO = bM
aZ:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bO
	el = *(*int32)(unsafe.Add(a, uint32(r)+16))
	em = 52
	*(*uint8)(unsafe.Add(a, uint32(el+aL))) = uint8(em)
	en = *(*int32)(unsafe.Add(a, uint32(r)+184))
	aM = en + 1
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = aM
	eo = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if uint32(eo) < uint32(aM) {
		goto a0
	}
a1:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	ep = Fn2990(m, bQ, 155, l2+20)
	a = m.M
	b = m.StepsLeft
	if ep == bP {
		V = bP
		goto p
	}
	m.StepsLeft = b - 1
	eq = Fn2991(m, bQ, aK+12)
	a = m.M
	b = m.StepsLeft
	V = eq
p:
	m.G0 = aK + 16
	if V == 0 {
		d = E
		goto a
	}
	goto al
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(eg)+74)) = uint8(eh)
	V = 0
	goto p
aY:
	bN = 0
	m.StepsLeft = b - 1
	ej = Fn2959(m, r+12, 1)
	a = m.M
	b = m.StepsLeft
	if ej == bN {
		V = bN
		goto p
	}
	ek = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bO = ek + 1
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = aM
	goto a1
am:
	es = *(*int32)(unsafe.Add(a, uint32(s)+4))
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(es)+74)) = uint8(et)
	aQ = 0
	goto y
an:
	m.StepsLeft = b - 1
	ev = Fn11124(m, s+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ev == 0 {
		aQ = 0
		goto y
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bS = ew + 1
	goto ao
ai:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bT = aS + 1
	if bT < 0 {
		goto a2
	}
	eL = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aS == eL {
		goto a3
	}
	bU = bT
a4:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bU
	eO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eP = 52
	*(*uint8)(unsafe.Add(a, uint32(eO+aS))) = uint8(eP)
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+184))
	aT = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(t)+184)) = aT
	eR = *(*int32)(unsafe.Add(a, uint32(t)+180))
	if uint32(eR) < uint32(aT) {
		goto a5
	}
a6:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	bV = 0
	m.StepsLeft = b - 1
	eS = Fn2990(m, h, 155, l2+20)
	a = m.M
	b = m.StepsLeft
	if eS == bV {
		aV = bV
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if aU != -1 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = J
	bX = J + 5
	if bX < 0 {
		goto a9
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+300))
	eW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(eW-J) <= 4 {
		goto ba
	}
	bZ = bX
bb:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bZ
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e0 = 151
	*(*uint8)(unsafe.Add(a, uint32(eZ+J))) = uint8(e0)
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(e1) < uint32(b0) {
		goto bc
	}
bd:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(e2+J)+1)) = eV
	aW = 1
C:
	if aW == 0 {
		d = y
		goto a
	}
	goto aj
a2:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(eJ)+74)) = uint8(eK)
	d = y
	goto a
a3:
	m.StepsLeft = b - 1
	eM = Fn11124(m, t+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eM == 0 {
		d = y
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bU = eN + 1
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(t)+180)) = aT
	goto a6
be:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aW = aV
	goto C
a7:
	bW = aU + 5
	if bW < aU {
		goto be
	}
	if J == bW {
		aV = 1
		goto q
	}
	goto a8
a9:
	eT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(eT)+74)) = uint8(eU)
	aW = 0
	goto C
ba:
	bY = 0
	m.StepsLeft = b - 1
	eX = Fn2959(m, h+12, 5)
	a = m.M
	b = m.StepsLeft
	if eX == bY {
		aV = bY
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bZ = eY + 5
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = b0
	goto bd
w:
	fw = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(fw)+74)) = uint8(fx)
	K = 0
	goto f
l:
	K = a4
	goto f
ac:
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	m.StepsLeft = b - 1
	e9 = Fn3025(m, l0, e8)
	a = m.M
	b = m.StepsLeft
	if e9 != 0 {
		goto ad
	}
	K = 0
	goto f
v:
	fl = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if fl != 1 {
		goto D
	}
	v = *(*int32)(unsafe.Add(a, uint32(aY)))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ca = a2 + 1
	if ca < 0 {
		cc = v
		goto w
	}
	fm = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a2 == fm {
		goto bf
	}
	cb = ca
bg:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cb
	fp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fq = 228
	*(*uint8)(unsafe.Add(a, uint32(fp+a2))) = uint8(fq)
	fr = *(*int32)(unsafe.Add(a, uint32(v)+184))
	a3 = fr + 1
	*(*int32)(unsafe.Add(a, uint32(v)+184)) = a3
	fs = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(a3) <= uint32(fs) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = a3
D:
	Y = 0
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	fu = Fn3021(m, l0, ft, Y, Y)
	a = m.M
	b = m.StepsLeft
	if fu == Y {
		a4 = Y
		goto l
	}
	m.StepsLeft = b - 1
	fv = Fn3093(m, aY)
	a = m.M
	b = m.StepsLeft
	a4 = fv
	goto l
ae:
	m.StepsLeft = b - 1
	fd = Fn2959(m, u+12, 1)
	a = m.M
	b = m.StepsLeft
	if fd != 0 {
		fe = *(*int32)(unsafe.Add(a, uint32(u)+20))
		b9 = fe + 1
		goto af
	}
	K = 0
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = a1
	goto ah
bf:
	m.StepsLeft = b - 1
	fn = Fn2959(m, v+12, 1)
	a = m.M
	b = m.StepsLeft
	if fn != 0 {
		fo = *(*int32)(unsafe.Add(a, uint32(v)+20))
		cb = fo + 1
		goto bg
	}
	K = 0
	goto f
aa:
	if aX != 0 {
		goto bh
	}
bi:
	P = O
	goto e
Z:
	fz = *(*int32)(unsafe.Add(a, uint32(O)+20))
	P = fz
	goto e
bh:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	fB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fA == fB {
		P = W
		goto e
	}
	goto bi
V:
	fE = m.G0
	f = fE - 48
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cd = a5 + 1
	if cd < 0 {
		goto bj
	}
	fH = *(*int32)(unsafe.Add(a, uint32(w)+184))
	fI = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if a5 == fI {
		goto bk
	}
	ce = cd
bl:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ce
	fL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fM = 231
	*(*uint8)(unsafe.Add(a, uint32(fL+a5))) = uint8(fM)
	cf = *(*int32)(unsafe.Add(a, uint32(w)+184))
	fN = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(fN) < uint32(cf) {
		goto bm
	}
bn:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -1
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cg = a6 + 1
	if cg < Q {
		goto bo
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if a6 == fQ {
		goto bp
	}
	ch = cg
bq:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ch
	fT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fU = 52
	*(*uint8)(unsafe.Add(a, uint32(fT+a6))) = uint8(fU)
	fV = *(*int32)(unsafe.Add(a, uint32(n)+184))
	a7 = fV + 1
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = a7
	fW = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if uint32(fW) < uint32(a7) {
		goto br
	}
bs:
	R = 0
	e = f + 8
	fX = m.G0
	a8 = fX - 16
	m.G0 = a8
	fY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fY != 0 {
		goto E
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if fZ == 0 {
		goto E
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ci != 0 {
		goto bt
	}
bu:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(f5)
E:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	f6 = Fn2990(m, ck, 154, f+12)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		ab = cj
		goto r
	}
	m.StepsLeft = b - 1
	f7 = Fn2991(m, ck, a8+12)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		ab = cj
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+184))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f8
	cl = 1
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f9 != 0 {
		ab = cl
		goto r
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if ga != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S + 424
	gb = *(*int32)(unsafe.Add(a, uint32(S)+424))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gb
	*(*int32)(unsafe.Add(a, uint32(S)+424)) = f + 28
	gc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+80))
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ge)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = gd
	ab = cl
r:
	m.G0 = a8 + 16
	if ab == 0 {
		z = R
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cm = a9 + 1
	if cm < 0 {
		goto bw
	}
	gh = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if a9 == gh {
		goto bx
	}
	cn = cm
by:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cn
	gk = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gl = 226
	*(*uint8)(unsafe.Add(a, uint32(gk+a9))) = uint8(gl)
	gm = *(*int32)(unsafe.Add(a, uint32(x)+184))
	ba = gm - 1
	*(*int32)(unsafe.Add(a, uint32(x)+184)) = ba
	gn = *(*int32)(unsafe.Add(a, uint32(x)+180))
	if uint32(gn) < uint32(ba) {
		goto bz
	}
bA:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	gp = 153
	co = l2 + 20
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cp = B + 5
	if cp < 0 {
		goto bB
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(gs-B) <= 4 {
		goto bC
	}
	cq = cp
bD:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cq
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if gv&1 != 0 {
		goto bE
	}
bF:
	gx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*uint8)(unsafe.Add(a, uint32(gx+B))) = uint8(gp)
	gy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(co)))
	if bb != -1 {
		goto bG
	}
	cs = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(B+gy)+1)) = cs
	*(*int32)(unsafe.Add(a, uint32(co))) = B
	gz = 25498184
	ct = int32(*(*int8)(unsafe.Add(a, _consts[9])))
	if 0 <= ct {
		cu = ct
		goto bI
	}
	gA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(gA+B)+1)))
	cu = gB + 2
bI:
	gC = int32(*(*int8)(unsafe.Add(a, _consts[10])))
	gD = *(*int32)(unsafe.Add(a, uint32(i)+184))
	bc = gC + (gD - cu)
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = bc
	gE = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(gE) < uint32(bc) {
		goto bJ
	}
bK:
	bd = 1
F:
	if bd == 0 {
		z = R
		goto b
	}
	o = f + 8
	gF = m.G0
	C = gF - 16
	m.G0 = C
	gG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if gG != 0 {
		goto G
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+36)))
	if gH == 0 {
		goto G
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if cv != 0 {
		goto bL
	}
bM:
	gL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(gN)
G:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ad == -1 {
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = -1
	m.StepsLeft = b - 1
	gO = Fn2991(m, cw, C+8)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		goto bN
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cx = ae - ad
	cy = 0
	if base.B2i32(cx < ae)^base.B2i32(cy < ad) == cy {
		goto bO
	}
h:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 48
	if ao == 0 {
		ap = Z
		goto k
	}
	goto W
bj:
	fF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(fF)+74)) = uint8(fG)
	ao = 0
	goto i
bk:
	m.StepsLeft = b - 1
	fJ = Fn11124(m, w+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if fJ != 0 {
		fK = *(*int32)(unsafe.Add(a, uint32(w)+20))
		ce = fK + 1
		goto bl
	}
	ao = 0
	goto i
bm:
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = cf
	goto bn
b:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if g7 == 0 {
		ao = z
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if cO != 0 {
		goto bP
	}
bQ:
	hb = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hc = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	ao = z
	goto i
bo:
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(fO)+74)) = uint8(fP)
	z = Q
	goto b
bp:
	m.StepsLeft = b - 1
	fR = Fn11124(m, n+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		z = Q
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ch = fS + 1
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = a7
	goto bs
bt:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f0 = *(*int32)(unsafe.Add(a, uint32(aa)+140))
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)+144))
	*(*int32)(unsafe.Add(a, uint32(f0+f1<<2))) = ci
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+144))
	*(*int32)(unsafe.Add(a, uint32(aa)+144)) = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	gf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(gf)+74)) = uint8(gg)
	z = R
	goto b
bx:
	m.StepsLeft = b - 1
	gi = Fn11124(m, x+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if gi == 0 {
		z = R
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cn = gj + 1
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(x)+180)) = ba
	goto bA
bB:
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(gq)+74)) = uint8(gr)
	bd = 0
	goto F
bC:
	m.StepsLeft = b - 1
	gt = Fn2959(m, i+12, 5)
	a = m.M
	b = m.StepsLeft
	if gt != 0 {
		gu = *(*int32)(unsafe.Add(a, uint32(i)+20))
		cq = gu + 5
		goto bD
	}
	bd = 0
	goto F
bE:
	gw = *(*int32)(unsafe.Add(a, uint32(i)+300))
	*(*int32)(unsafe.Add(a, uint32(i)+300)) = gw + 1
	goto bF
bR:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	cr = bb - B
	if base.B2i32(cr < bb) != base.B2i32(0 < B) {
		goto bR
	}
	cs = cr
	goto bH
bJ:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = bc
	goto bK
bS:
	if al == 0 {
		z = R
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(gR)+184)) = fH
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	gS = 231
	am = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cK = am + 1
	if cK < 0 {
		goto bT
	}
	gV = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if am == gV {
		goto bU
	}
	cL = cK
bV:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cL
	gY = 25498808
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if gZ&1 != 0 {
		goto bW
	}
bX:
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*uint8)(unsafe.Add(a, uint32(g1+am))) = uint8(gS)
	cM = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	if 0 <= cM {
		cN = cM
		goto bY
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(g2+am)+1)))
	cN = g3 + 2
bY:
	g4 = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+184))
	bh = g4 + (g5 - cN)
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = bh
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(g6) < uint32(bh) {
		goto bZ
	}
b0:
	bi = 1
I:
	z = bi
	goto b
bL:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+28))
	gI = *(*int32)(unsafe.Add(a, uint32(ac)+140))
	gJ = *(*int32)(unsafe.Add(a, uint32(ac)+144))
	*(*int32)(unsafe.Add(a, uint32(gI+gJ<<2))) = cv
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+144))
	*(*int32)(unsafe.Add(a, uint32(ac)+144)) = gK + 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	goto bM
j:
	m.G0 = C + 16
	goto bS
H:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ah == -1 {
		goto b1
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = -1
	m.StepsLeft = b - 1
	bf = Fn2991(m, cD, C+12)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		al = bf
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cE = ai - ah
	cF = 0
	if base.B2i32(cE < ai)^base.B2i32(cF < ah) == cF {
		goto b2
	}
b3:
	goto h
bN:
	al = 0
	goto j
bO:
	gP = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	af = ad
	cz = cx
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = af + (gP + 1)
	be = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz
	if be == 0 {
		goto H
	}
	ag = af + be
	if base.B2i32(be < 0) != base.B2i32(ag < af) {
		goto h
	}
	cB = ae - ag
	cC = 0
	if base.B2i32(cB < ae)^base.B2i32(cC < ag) == cC {
		af = ag
		cz = cB
		goto b4
	}
	goto h
b1:
	al = 1
	goto j
b2:
	gQ = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	aj = ah
	cG = cE
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = aj + (gQ + 1)
	bg = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG
	if bg == 0 {
		al = bf
		goto j
	}
	ak = aj + bg
	if base.B2i32(bg < 0) != base.B2i32(ak < aj) {
		goto h
	}
	cI = ai - ak
	cJ = 0
	if base.B2i32(cI < ai)^base.B2i32(cJ < ak) == cJ {
		aj = ak
		cG = cI
		goto b5
	}
	goto b3
bT:
	gT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(gT)+74)) = uint8(gU)
	bi = 0
	goto I
bU:
	m.StepsLeft = b - 1
	gW = Fn2959(m, j+12, 1)
	a = m.M
	b = m.StepsLeft
	if gW != 0 {
		gX = *(*int32)(unsafe.Add(a, uint32(j)+20))
		cL = gX + 1
		goto bV
	}
	bi = 0
	goto I
bW:
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+300))
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = g0 + 1
	goto bX
bZ:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = bh
	goto b0
bP:
	an = *(*int32)(unsafe.Add(a, uint32(f)+36))
	g8 = *(*int32)(unsafe.Add(a, uint32(an)+140))
	g9 = *(*int32)(unsafe.Add(a, uint32(an)+144))
	*(*int32)(unsafe.Add(a, uint32(g8+g9<<2))) = cO
	ha = *(*int32)(unsafe.Add(a, uint32(an)+144))
	*(*int32)(unsafe.Add(a, uint32(an)+144)) = ha + 1
	goto bQ
X:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hi = *(*int32)(unsafe.Add(a, uint32(aq)+140))
	hj = *(*int32)(unsafe.Add(a, uint32(aq)+144))
	*(*int32)(unsafe.Add(a, uint32(hi+hj<<2))) = cR
	hk = *(*int32)(unsafe.Add(a, uint32(aq)+144))
	*(*int32)(unsafe.Add(a, uint32(aq)+144)) = hk + 1
	goto Y
M:
	hn = *(*int32)(unsafe.Add(a, uint32(bj)+104))
	*(*int32)(unsafe.Add(a, uint32(bj)+104)) = hn - 1
	goto N
}
func Fn3275(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var a, u, v, w, x, y, z, A, i, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, j, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, k, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, n, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, o, bs, p, bt, bu, bv, d, e, q, bw, g int32
	var r, h, bx, by, s, t, b int32
	a = 0
	switch l1 - 2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	default:
		b = a
	}
a:
	m.StepsLeft = f
	return b
c:
	q = e << 3
	bw = *(*int32)(unsafe.Add(c, uint32(q)+uint32(_consts[14])))
	g = l0
	r = l1
	h = bw
m:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bx = int32(*(*uint16)(unsafe.Add(c, uint32(g))))
	by = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if bx != by {
		b = a
		goto a
	}
	s = 1
	t = r - s
	if t != 0 {
		g = g + 2
		r = t
		h = h + s
		goto m
	}
	b = q + 25397712
	goto a
n:
	e = 32
	goto c
b:
	m.StepsLeft = f
	return d<<3 + 25397712
o:
	d = 51
	goto b
l:
	bv = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	switch bv - 109 {
	case 0:
		e = 37
		goto c
	case 1:
		goto p
	default:
		b = a
		goto a
	}
k:
	bu = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch bu - 105 {
	case 0:
		e = 38
		goto c
	default:
		b = a
		goto a
	case 7:
		goto q
	}
j:
	bs = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	p = bs - 98
	if p == 0 {
		e = 8
		goto c
	}
	if p != 12 {
		b = a
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch bt - 99 {
	case 0:
		e = 7
		goto c
	default:
		b = a
		goto a
	case 3:
		goto r
	}
i:
	bq = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch bq - 100 {
	case 0:
		e = 9
		goto c
	case 1:
		goto s
	case 2:
		goto t
	default:
		b = a
		goto a
	case 12:
		goto u
	}
h:
	a4 = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch a4 - 100 {
	case 0:
		e = 10
		goto c
	case 1:
		goto n
	default:
		b = a
		goto a
	case 5:
		goto v
	case 12:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	}
g:
	al = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	switch al - 97 {
	case 0:
		goto A
	default:
		b = a
		goto a
	case 2:
		goto B
	case 4:
		goto C
	case 8:
		goto D
	case 11:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 18:
		goto H
	}
f:
	J = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	switch J - 105 {
	case 0:
		goto I
	default:
		b = a
		goto a
	case 3:
		goto J
	case 6:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	}
e:
	z = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	switch z - 114 {
	case 0:
		goto O
	default:
		b = a
		goto a
	case 2:
		goto P
	case 5:
		goto Q
	case 7:
		goto R
	}
d:
	u = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	switch u - 102 {
	case 0:
		goto S
	default:
		b = a
		goto a
	case 8:
		goto T
	case 9:
		goto U
	case 13:
	}
	y = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if y != 97 {
		b = a
		goto a
	}
	d = 43
	goto b
U:
	x = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if x != 100 {
		b = a
		goto a
	}
	d = 11
	goto b
T:
	w = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if w != 105 {
		b = a
		goto a
	}
	d = 17
	goto b
S:
	v = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch v - 105 {
	case 0:
		d = 16
		goto b
	default:
		b = a
		goto a
	case 6:
		goto o
	}
R:
	H = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if H != 116 {
		b = a
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if I != 114 {
		b = a
		goto a
	}
	d = 24
	goto b
Q:
	F = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if F != 110 {
		b = a
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if G != 101 {
		b = a
		goto a
	}
	d = 19
	goto b
P:
	D = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if D != 101 {
		b = a
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch E - 103 {
	case 0:
		d = 48
		goto b
	default:
		b = a
		goto a
	case 5:
		goto V
	case 12:
		goto W
	}
O:
	A = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	i = A - 102
	if i != 0 {
		goto X
	}
	B = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if B != 111 {
		b = a
		goto a
	}
	d = 14
	goto b
Y:
	C = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if C != 97 {
		b = a
		goto a
	}
	d = 27
	goto b
X:
	if i == 16 {
		goto Y
	}
	b = a
	goto a
W:
	d = 52
	goto b
V:
	d = 49
	goto b
N:
	ag = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	j = ag - 101
	if j != 0 {
		goto Z
	}
	ah = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if ah != 109 {
		b = a
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if ai != 110 {
		b = a
		goto a
	}
	d = 36
	goto b
M:
	ab = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch ab - 109 {
	case 0:
		goto aa
	default:
		b = a
		goto a
	case 10:
		goto ab
	}
L:
	W = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	switch W - 97 {
	case 0:
		goto ac
	default:
		b = a
		goto a
	case 11:
		goto ad
	}
K:
	T = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if T != 102 {
		b = a
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if U != 114 {
		b = a
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if V != 109 {
		b = a
		goto a
	}
	d = 47
	goto b
J:
	Q = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if Q != 110 {
		b = a
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if R != 117 {
		b = a
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if S != 108 {
		b = a
		goto a
	}
	d = 2
	goto b
I:
	K = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch K - 116 {
	case 0:
		goto ae
	default:
		b = a
		goto a
	case 2:
	}
	O = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if O != 100 {
		b = a
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if P != 111 {
		b = a
		goto a
	}
	d = 28
	goto b
ae:
	L = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if L != 115 {
		b = a
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if N != 104 {
		b = a
		goto a
	}
	d = 22
	goto b
ad:
	Z = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if Z != 101 {
		b = a
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if aa != 101 {
		b = a
		goto a
	}
	d = 12
	goto b
ac:
	X = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if X != 99 {
		b = a
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if Y != 101 {
		b = a
		goto a
	}
	d = 4
	goto b
ab:
	ae = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if ae != 104 {
		b = a
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if af != 105 {
		b = a
		goto a
	}
	d = 30
	goto b
aa:
	ac = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if ac != 97 {
		b = a
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if ad != 101 {
		b = a
		goto a
	}
	d = 50
	goto b
af:
	aj = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if aj != 101 {
		b = a
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if ak != 114 {
		b = a
		goto a
	}
	d = 1
	goto b
Z:
	if j == 15 {
		goto af
	}
	b = a
	goto a
H:
	aV = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch aV - 99 {
	case 0:
		goto ag
	default:
		b = a
		goto a
	case 3:
		goto ah
	}
G:
	aR = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if aR != 116 {
		b = a
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if aS != 104 {
		b = a
		goto a
	}
	aT = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aT != 114 {
		b = a
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if aU != 119 {
		b = a
		goto a
	}
	d = 23
	goto b
F:
	aM = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if aM != 115 {
		b = a
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if l != 117 {
		goto ai
	}
	aP = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aP != 105 {
		b = a
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if aQ != 103 {
		b = a
		goto a
	}
	d = 26
	goto b
E:
	aF = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch aF - 119 {
	case 0:
		goto aj
	default:
		b = a
		goto a
	case 2:
		goto ak
	}
D:
	aB = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if aB != 97 {
		b = a
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if aC != 119 {
		b = a
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aD != 97 {
		b = a
		goto a
	}
	aE = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if aE != 116 {
		b = a
		goto a
	}
	d = 45
	goto b
C:
	au = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	k = au - 101
	if k != 0 {
		goto al
	}
	av = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if av != 100 {
		b = a
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if aw != 114 {
		b = a
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if ax != 102 {
		b = a
		goto a
	}
	d = 46
	goto b
B:
	aq = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if aq != 99 {
		b = a
		goto a
	}
	ar = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if ar != 97 {
		b = a
		goto a
	}
	as = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if as != 116 {
		b = a
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if at != 104 {
		b = a
		goto a
	}
	d = 5
	goto b
A:
	am = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if am != 98 {
		b = a
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if an != 114 {
		b = a
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if ao != 101 {
		b = a
		goto a
	}
	ap = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if ap != 107 {
		b = a
		goto a
	}
	d = 3
	goto b
am:
	ay = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if ay != 115 {
		b = a
		goto a
	}
	az = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if az != 114 {
		b = a
		goto a
	}
	aA = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aA != 112 {
		b = a
		goto a
	}
	d = 35
	goto b
al:
	if k == 16 {
		goto am
	}
	b = a
	goto a
ak:
	aJ = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if aJ != 100 {
		b = a
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if aK != 105 {
		b = a
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aL != 101 {
		b = a
		goto a
	}
	d = 56
	goto b
aj:
	aG = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if aG != 101 {
		b = a
		goto a
	}
	aH = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if aH != 104 {
		b = a
		goto a
	}
	aI = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aI != 105 {
		b = a
		goto a
	}
	d = 29
	goto b
ai:
	if l != 97 {
		b = a
		goto a
	}
	aN = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aN != 121 {
		b = a
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if aO != 99 {
		b = a
		goto a
	}
	d = 44
	goto b
ah:
	a1 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if a1 != 101 {
		b = a
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if a2 != 97 {
		b = a
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if a3 == 108 {
		d = a
		goto b
	}
	b = a
	goto a
ag:
	aW = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	switch aW - 115 {
	case 0:
		goto an
	case 1:
	default:
		b = a
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aZ != 110 {
		b = a
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if a0 != 111 {
		b = a
		goto a
	}
	d = 6
	goto b
an:
	aX = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if aX != 97 {
		b = a
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if aY != 108 {
		b = a
		goto a
	}
	d = 33
	goto b
z:
	bh = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+10)))
	n = bh - 102
	if n != 0 {
		goto ao
	}
	bi = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if bi != 111 {
		b = a
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if bj != 121 {
		b = a
		goto a
	}
	bk = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if bk != 112 {
		b = a
		goto a
	}
	bl = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if bl != 101 {
		b = a
		goto a
	}
	d = 25
	goto b
y:
	a5 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	switch a5 - 114 {
	case 0:
		goto ap
	default:
		b = a
		goto a
	case 2:
		goto aq
	}
x:
	e = 20
	goto c
w:
	e = 42
	goto c
v:
	e = 31
	goto c
aq:
	ba = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+10)))
	switch ba - 99 {
	case 0:
		goto ar
	default:
		b = a
		goto a
	case 5:
		goto as
	}
ap:
	a6 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+10)))
	if a6 != 101 {
		b = a
		goto a
	}
	a7 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if a7 != 111 {
		b = a
		goto a
	}
	a8 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if a8 != 117 {
		b = a
		goto a
	}
	a9 = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if a9 != 99 {
		b = a
		goto a
	}
	d = 54
	goto b
as:
	be = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if be != 99 {
		b = a
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if bf != 119 {
		b = a
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if bg != 105 {
		b = a
		goto a
	}
	d = 21
	goto b
ar:
	bb = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if bb != 105 {
		b = a
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if bc != 116 {
		b = a
		goto a
	}
	bd = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if bd != 97 {
		b = a
		goto a
	}
	d = 53
	goto b
at:
	bm = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+8)))
	if bm != 101 {
		b = a
		goto a
	}
	bn = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	if bn != 97 {
		b = a
		goto a
	}
	bo = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	if bo != 114 {
		b = a
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+6)))
	if bp != 103 {
		b = a
		goto a
	}
	d = 55
	goto b
ao:
	if n == 14 {
		goto at
	}
	b = a
	goto a
u:
	br = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+2)))
	o = br - 97
	if o == 0 {
		e = 39
		goto c
	}
	if o != 17 {
		b = a
		goto a
	}
	e = 40
	goto c
t:
	e = 13
	goto c
s:
	e = 34
	goto c
r:
	e = 15
	goto c
q:
	e = 41
	goto c
p:
	e = 18
	goto c
}
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var a, u, v, w, x, y, z, A, j, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, k, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, l, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, n, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, o, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, p, bs, q, bt, bu, bv, d, e, r, bw, g int32
	var s, h, bx, by, i, t, b int32
	a = 0
	switch l1 - 2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	default:
		b = a
	}
a:
	m.StepsLeft = f
	return b
c:
	r = e << 3
	bw = *(*int32)(unsafe.Add(c, uint32(r)+uint32(_consts[14])))
	g = l0
	s = l1
	h = bw
m:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bx = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	by = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if bx != by {
		b = a
		goto a
	}
	i = 1
	t = s - i
	if t != 0 {
		g = g + i
		s = t
		h = h + i
		goto m
	}
	b = r + 25397712
	goto a
n:
	e = 32
	goto c
b:
	m.StepsLeft = f
	return d<<3 + 25397712
o:
	d = 51
	goto b
l:
	bv = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch bv - 109 {
	case 0:
		e = 37
		goto c
	case 1:
		goto p
	default:
		b = a
		goto a
	}
k:
	bu = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch bu - 105 {
	case 0:
		e = 38
		goto c
	default:
		b = a
		goto a
	case 7:
		goto q
	}
j:
	bs = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	q = bs - 98
	if q == 0 {
		e = 8
		goto c
	}
	if q != 12 {
		b = a
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch bt - 99 {
	case 0:
		e = 7
		goto c
	default:
		b = a
		goto a
	case 3:
		goto r
	}
i:
	bq = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch bq - 100 {
	case 0:
		e = 9
		goto c
	case 1:
		goto s
	case 2:
		goto t
	default:
		b = a
		goto a
	case 12:
		goto u
	}
h:
	a4 = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch a4 - 100 {
	case 0:
		e = 10
		goto c
	case 1:
		goto n
	default:
		b = a
		goto a
	case 5:
		goto v
	case 12:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	}
g:
	al = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	switch al - 97 {
	case 0:
		goto A
	default:
		b = a
		goto a
	case 2:
		goto B
	case 4:
		goto C
	case 8:
		goto D
	case 11:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 18:
		goto H
	}
f:
	J = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch J - 105 {
	case 0:
		goto I
	default:
		b = a
		goto a
	case 3:
		goto J
	case 6:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	}
e:
	z = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch z - 114 {
	case 0:
		goto O
	default:
		b = a
		goto a
	case 2:
		goto P
	case 5:
		goto Q
	case 7:
		goto R
	}
d:
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch u - 102 {
	case 0:
		goto S
	default:
		b = a
		goto a
	case 8:
		goto T
	case 9:
		goto U
	case 13:
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if y != 97 {
		b = a
		goto a
	}
	d = 43
	goto b
U:
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if x != 100 {
		b = a
		goto a
	}
	d = 11
	goto b
T:
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if w != 105 {
		b = a
		goto a
	}
	d = 17
	goto b
S:
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch v - 105 {
	case 0:
		d = 16
		goto b
	default:
		b = a
		goto a
	case 6:
		goto o
	}
R:
	H = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if H != 116 {
		b = a
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if I != 114 {
		b = a
		goto a
	}
	d = 24
	goto b
Q:
	F = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if F != 110 {
		b = a
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if G != 101 {
		b = a
		goto a
	}
	d = 19
	goto b
P:
	D = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if D != 101 {
		b = a
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch E - 103 {
	case 0:
		d = 48
		goto b
	default:
		b = a
		goto a
	case 5:
		goto V
	case 12:
		goto W
	}
O:
	A = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	j = A - 102
	if j != 0 {
		goto X
	}
	B = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if B != 111 {
		b = a
		goto a
	}
	d = 14
	goto b
Y:
	C = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if C != 97 {
		b = a
		goto a
	}
	d = 27
	goto b
X:
	if j == 16 {
		goto Y
	}
	b = a
	goto a
W:
	d = 52
	goto b
V:
	d = 49
	goto b
N:
	ag = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	k = ag - 101
	if k != 0 {
		goto Z
	}
	ah = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if ah != 109 {
		b = a
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if ai != 110 {
		b = a
		goto a
	}
	d = 36
	goto b
M:
	ab = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch ab - 109 {
	case 0:
		goto aa
	default:
		b = a
		goto a
	case 10:
		goto ab
	}
L:
	W = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch W - 97 {
	case 0:
		goto ac
	default:
		b = a
		goto a
	case 11:
		goto ad
	}
K:
	T = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if T != 102 {
		b = a
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if U != 114 {
		b = a
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if V != 109 {
		b = a
		goto a
	}
	d = 47
	goto b
J:
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if Q != 110 {
		b = a
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if R != 117 {
		b = a
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if S != 108 {
		b = a
		goto a
	}
	d = 2
	goto b
I:
	K = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch K - 116 {
	case 0:
		goto ae
	default:
		b = a
		goto a
	case 2:
	}
	O = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if O != 100 {
		b = a
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if P != 111 {
		b = a
		goto a
	}
	d = 28
	goto b
ae:
	L = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if L != 115 {
		b = a
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if N != 104 {
		b = a
		goto a
	}
	d = 22
	goto b
ad:
	Z = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if Z != 101 {
		b = a
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if aa != 101 {
		b = a
		goto a
	}
	d = 12
	goto b
ac:
	X = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if X != 99 {
		b = a
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if Y != 101 {
		b = a
		goto a
	}
	d = 4
	goto b
ab:
	ae = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if ae != 104 {
		b = a
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if af != 105 {
		b = a
		goto a
	}
	d = 30
	goto b
aa:
	ac = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if ac != 97 {
		b = a
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if ad != 101 {
		b = a
		goto a
	}
	d = 50
	goto b
af:
	aj = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if aj != 101 {
		b = a
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if ak != 114 {
		b = a
		goto a
	}
	d = 1
	goto b
Z:
	if k == 15 {
		goto af
	}
	b = a
	goto a
H:
	aV = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch aV - 99 {
	case 0:
		goto ag
	default:
		b = a
		goto a
	case 3:
		goto ah
	}
G:
	aR = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if aR != 116 {
		b = a
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if aS != 104 {
		b = a
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aT != 114 {
		b = a
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if aU != 119 {
		b = a
		goto a
	}
	d = 23
	goto b
F:
	aM = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if aM != 115 {
		b = a
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if n != 117 {
		goto ai
	}
	aP = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aP != 105 {
		b = a
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if aQ != 103 {
		b = a
		goto a
	}
	d = 26
	goto b
E:
	aF = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch aF - 119 {
	case 0:
		goto aj
	default:
		b = a
		goto a
	case 2:
		goto ak
	}
D:
	aB = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if aB != 97 {
		b = a
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if aC != 119 {
		b = a
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aD != 97 {
		b = a
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if aE != 116 {
		b = a
		goto a
	}
	d = 45
	goto b
C:
	au = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	l = au - 101
	if l != 0 {
		goto al
	}
	av = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if av != 100 {
		b = a
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if aw != 114 {
		b = a
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if ax != 102 {
		b = a
		goto a
	}
	d = 46
	goto b
B:
	aq = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if aq != 99 {
		b = a
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if ar != 97 {
		b = a
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if as != 116 {
		b = a
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if at != 104 {
		b = a
		goto a
	}
	d = 5
	goto b
A:
	am = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if am != 98 {
		b = a
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if an != 114 {
		b = a
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if ao != 101 {
		b = a
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if ap != 107 {
		b = a
		goto a
	}
	d = 3
	goto b
am:
	ay = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if ay != 115 {
		b = a
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if az != 114 {
		b = a
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aA != 112 {
		b = a
		goto a
	}
	d = 35
	goto b
al:
	if l == 16 {
		goto am
	}
	b = a
	goto a
ak:
	aJ = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if aJ != 100 {
		b = a
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if aK != 105 {
		b = a
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aL != 101 {
		b = a
		goto a
	}
	d = 56
	goto b
aj:
	aG = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if aG != 101 {
		b = a
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if aH != 104 {
		b = a
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aI != 105 {
		b = a
		goto a
	}
	d = 29
	goto b
ai:
	if n != 97 {
		b = a
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aN != 121 {
		b = a
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if aO != 99 {
		b = a
		goto a
	}
	d = 44
	goto b
ah:
	a1 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if a1 != 101 {
		b = a
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if a2 != 97 {
		b = a
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if a3 == 108 {
		d = a
		goto b
	}
	b = a
	goto a
ag:
	aW = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	switch aW - 115 {
	case 0:
		goto an
	case 1:
	default:
		b = a
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aZ != 110 {
		b = a
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if a0 != 111 {
		b = a
		goto a
	}
	d = 6
	goto b
an:
	aX = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if aX != 97 {
		b = a
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if aY != 108 {
		b = a
		goto a
	}
	d = 33
	goto b
z:
	bh = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+5)))
	o = bh - 102
	if o != 0 {
		goto ao
	}
	bi = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if bi != 111 {
		b = a
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if bj != 121 {
		b = a
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if bk != 112 {
		b = a
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if bl != 101 {
		b = a
		goto a
	}
	d = 25
	goto b
y:
	a5 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	switch a5 - 114 {
	case 0:
		goto ap
	default:
		b = a
		goto a
	case 2:
		goto aq
	}
x:
	e = 20
	goto c
w:
	e = 42
	goto c
v:
	e = 31
	goto c
aq:
	ba = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+5)))
	switch ba - 99 {
	case 0:
		goto ar
	default:
		b = a
		goto a
	case 5:
		goto as
	}
ap:
	a6 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+5)))
	if a6 != 101 {
		b = a
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if a7 != 111 {
		b = a
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if a8 != 117 {
		b = a
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if a9 != 99 {
		b = a
		goto a
	}
	d = 54
	goto b
as:
	be = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if be != 99 {
		b = a
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if bf != 119 {
		b = a
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if bg != 105 {
		b = a
		goto a
	}
	d = 21
	goto b
ar:
	bb = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if bb != 105 {
		b = a
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if bc != 116 {
		b = a
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if bd != 97 {
		b = a
		goto a
	}
	d = 53
	goto b
at:
	bm = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	if bm != 101 {
		b = a
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if bn != 97 {
		b = a
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if bo != 114 {
		b = a
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if bp != 103 {
		b = a
		goto a
	}
	d = 55
	goto b
ao:
	if o == 14 {
		goto at
	}
	b = a
	goto a
u:
	br = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	p = br - 97
	if p == 0 {
		e = 39
		goto c
	}
	if p != 17 {
		b = a
		goto a
	}
	e = 40
	goto c
t:
	e = 13
	goto c
s:
	e = 34
	goto c
r:
	e = 15
	goto c
q:
	e = 41
	goto c
p:
	e = 18
	goto c
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bX, c, U, E, aD, bY, bZ, b0, b1, b2, b3, aE, f, V, F, W int32
	var d, X, e, Y, g, Z, i, aa, s, ab, ac, ad, j, ae, G, aF int32
	var aG, H, af, ag, b4, aH, ah, ai, aI, b5, l, x, n, o, aj, I int32
	var aJ, b6, b7, aK, b8, b9, ca, cb, aL, cc, cd, aM, aN, ak, ce, aO int32
	var aP, cf, aQ, al, t, aR, cg, aS, aT, y, ch, ci, aU, cj, ck, aV int32
	var cl, cm, aW, cn, aX, am, aY, an, co, aZ, a0, cp, a1, ao, a2, u int32
	var cq, a3, ap, cr, cs, a4, a5, ct, cu, a6, a7, cv, cw, a8, a9, cx int32
	var ba, bb, cy, z, bc, bd, be, J, bf, K, bg, L, bh, aq, bi, ar int32
	var A, bj, bk, bl, N, bm, cz, bn, v, as, bo, bp, O, bq, at, br int32
	var au, P, bs, bt, av, cA, B, p, cB, Q, cC, cD, cE, cF, cG, cH int32
	var cI, bu, cJ, cK, cL, cM, cN, cO, aw, bv, bw, bx, by, bz, C, w int32
	var ax, ay, cP, bA, k, bB, bC, R, bD, bE, bF, az, aA, cQ, bG, h int32
	var q, bH, cR, cS, aB, bI, bJ, bK, bL, bM, cT, cU, bN, bO, bP, bQ int32
	var cV, cW, aC, bR, bS, bT, S, r, D, bU, T, cX, cY, bV, cZ, c0 int32
	var c1, c2, bW, c3, c4, c5, c6 int32
	_ = cS
	bX = m.G0
	c = bX - 144
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(U+l2<<2)))
	if l2 != l3 {
		goto l
	}
	if l6 != l8 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	m.StepsLeft = b - 1
	m.T0[b3].(func(*base.Module, int32, int32, int32))(m, l0, (E-1)&65535, l7)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
d:
	T = bU - 1
	if l6 == S {
		goto n
	}
	if T == r {
		goto o
	}
	bW = 65535
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+80))
	m.StepsLeft = b - 1
	m.T0[c4].(func(*base.Module, int32, int32, int32, int32))(m, l0, r&bW, T&bW, S)
	a = m.M
	b = m.StepsLeft
p:
	if l6 == D {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+188))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32, int32))(m, l0, D)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	aE = 0 - l2
	V = aE
	W = l4
	X = l7
	Y = l8
	Z = E
	aa = U
	ab = l2<<2 + 4
	ad = aE
	ae = aD
	f = V
	F = W
	d = X
	e = Y
	g = Z
	i = aa
	s = ab
	ac = ad
	j = ae
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = f + l3
	if uint32(G) <= 6 {
		goto s
	}
	bb = int32(uint32(F) >> 7)
	if bb == int32(uint32(l5)>>7) {
		goto t
	}
	if int32(uint32(g)>>7) != bb {
		goto u
	}
	bz = g & -128
	C = bz + 128
	w = 0 - f
	if uint32(l3) <= uint32(w) {
		k = w
		goto e
	}
	ax = i + s - 4
	ay = w
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(C) < uint32(cP) {
		k = ay
		goto e
	}
	bA = ay + 1
	if l3 != bA {
		ax = ax + 4
		ay = bA
		goto v
	}
	k = l3
e:
	if uint32(bz) < 129 {
		h = C
		q = k
		goto b
	}
	bB = l3 - f
	bC = 1
	R = int32(uint32(bB) >> (uint(bC) % 32))
	if base.B2i32(uint32(R) <= uint32(k))|base.B2i32(uint32(G) <= uint32((f+k)<<(uint(bC)%32)))|base.B2i32(4294967038 < uint32(g-j)) != 0 {
		h = C
		q = k
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i+R<<2)))
	if base.B2i32(uint32(bD) < uint32(g+256))|base.B2i32(uint32(l3) <= uint32(R)) != 0 {
		h = C
		q = k
		goto b
	}
	bE = 1
	bF = bD | 127 + bE
	az = R
	aA = i + bB<<(uint(bE)%32)&-4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(bF) < uint32(cQ) {
		goto x
	}
	bG = az + 1
	if l3 != bG {
		az = bG
		aA = aA + 4
		goto w
	}
	h = C
	q = k
b:
	bH = q - 1
	cR = *(*int32)(unsafe.Add(a, uint32(i+bH<<2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2
	cS = base.B2i32(uint32(h) < uint32(j))
	if uint32(h) < uint32(j) {
		goto y
	}
	aB = j
z:
	bI = 1
	bJ = aB - bI
	bK = c + 16
	if (l3^w)&bI != 0 {
		goto A
	}
	bL = d
B:
	if uint32(h) < uint32(j) {
		goto C
	}
	bM = bL
D:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+40))
	m.StepsLeft = b - 1
	m.T0[cU].(func(*base.Module, int32, int32, int32))(m, l0, bJ&65535, bM)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -2
	if h == cR {
		goto E
	}
	bN = bH
F:
	if uint32(h) < uint32(j) {
		goto G
	}
	bO = l3 - 1
H:
	bP = c + 8
	m.StepsLeft = b - 1
	Fn4033(m, l0, l1, w, bO, F, bJ, bP, d, e)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(4294967293 < uint32(bQ))|bQ&1 != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+28))
	m.StepsLeft = b - 1
	m.T0[cW].(func(*base.Module, int32, int32))(m, l0, bK)
	a = m.M
	b = m.StepsLeft
	if uint32(h) < uint32(j) {
		goto I
	}
	aC = l3
J:
	bR = (aC ^ w) & 1
	if bR != 0 {
		goto K
	}
	bS = d
L:
	if bR != 0 {
		goto M
	}
	bT = e
N:
	m.StepsLeft = b - 1
	Fn4033(m, l0, l1, aC, l3, aB, l5, bP, bS, bT)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	aD = *(*int32)(unsafe.Add(a, uint32(U+l3<<2)))
	if l2+1 != l3 {
		goto q
	}
	S = l7
	r = E
	D = l8
	bU = aD
	goto d
m:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+44))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32, int32, int32))(m, l0, E&65535, l8)
	a = m.M
	b = m.StepsLeft
	if l6 == l7 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+188))
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32, int32))(m, l0, l7)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	aF = 1 - f
	aG = i + s
	H = 0 - f
	af = H
	ag = aG - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(af) {
		goto P
	}
	aH = 1
	ah = af + aH
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	aI = ag + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ai != b5-aH {
		af = ah
		ag = aI
		goto O
	}
	l = ah
	x = ai
	n = ai
	o = ah - 1
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2
	aj = f + o
	if aj&1 != 0 {
		goto R
	}
	I = d
S:
	aJ = c + 16
	if I == aJ {
		goto T
	}
	if x == n {
		goto U
	}
	aL = 65535
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+80))
	m.StepsLeft = b - 1
	m.T0[cd].(func(*base.Module, int32, int32, int32, int32))(m, l0, x&aL, n&aL, I)
	a = m.M
	b = m.StepsLeft
c:
	if uint32(o) <= uint32(H) {
		goto f
	}
	aM = aj & 3
	if aM != 0 {
		goto V
	}
	al = o
W:
	if 4294967292 < uint32(0-aj) {
		goto f
	}
	t = al<<2 - 8
	aR = al
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = cg + t
	aT = 8
	y = 4
	ch = *(*int32)(unsafe.Add(a, uint32(aS+y)))
	*(*int32)(unsafe.Add(a, uint32(aS+aT))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = ci + t
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU+y))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = ck + t
	cl = *(*int32)(unsafe.Add(a, uint32(aV-y)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = cm + t
	cn = *(*int32)(unsafe.Add(a, uint32(aW-aT)))
	*(*int32)(unsafe.Add(a, uint32(aW-y))) = cn
	aX = aR - y
	if uint32(H) < uint32(aX) {
		t = t - 16
		aR = aX
		goto X
	}
f:
	if uint32(l3) <= uint32(l) {
		goto g
	}
	am = (l3 - l) & 3
	if am != 0 {
		goto Y
	}
	ao = l
Z:
	if 4294967292 < uint32(l-l3) {
		goto g
	}
	a2 = l3 - ao
	u = ao << 2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = cq + u
	ap = 4
	cr = *(*int32)(unsafe.Add(a, uint32(a3+ap)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = cs + u
	a5 = 8
	ct = *(*int32)(unsafe.Add(a, uint32(a4+a5)))
	*(*int32)(unsafe.Add(a, uint32(a4+ap))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = cu + u
	a7 = 12
	cv = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	*(*int32)(unsafe.Add(a, uint32(a6+a5))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = cw + u
	a9 = 16
	cx = *(*int32)(unsafe.Add(a, uint32(a8+a9)))
	*(*int32)(unsafe.Add(a, uint32(a8+a7))) = cx
	ba = a2 - ap
	if ba != 0 {
		a2 = ba
		u = u + a9
		goto aa
	}
g:
	m.StepsLeft = b - 1
	Fn4033(m, l0, l1, aF, l3-1, F, l5, l6, d, e)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	l = aF
	x = g
	n = b4 - 1
	o = H
	goto Q
R:
	I = e
	goto S
T:
	if x != n {
		aK = 65535
		b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
		b9 = *(*int32)(unsafe.Add(a, uint32(b8)+84))
		m.StepsLeft = b - 1
		m.T0[b9].(func(*base.Module, int32, int32, int32, int32))(m, l0, x&aK, n&aK, c+16)
		a = m.M
		b = m.StepsLeft
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+68))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32, int32, int32))(m, l0, n, aJ)
	a = m.M
	b = m.StepsLeft
	goto c
U:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	m.StepsLeft = b - 1
	m.T0[cb].(func(*base.Module, int32, int32, int32))(m, l0, n, I)
	a = m.M
	b = m.StepsLeft
	goto c
V:
	aN = (o + ac) & 3
	ak = o << 2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = ce + ak
	aP = 4
	cf = *(*int32)(unsafe.Add(a, uint32(aO-aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cf
	aQ = aN - 1
	if aQ != 0 {
		aN = aQ
		ak = ak - aP
		goto ab
	}
	al = o - aM
	goto W
Y:
	aY = am
	an = l << 2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = co + an
	a0 = 4
	cp = *(*int32)(unsafe.Add(a, uint32(aZ+a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cp
	a1 = aY - 1
	if a1 != 0 {
		aY = a1
		an = an + a0
		goto ac
	}
	ao = am + l
	goto Z
t:
	cy = base.B2i32(l6 == d)
	z = 0
	bc = z - f
	bd = g & 127
	be = base.B2i32(bd == z)
	if be|be == z {
		goto ad
	}
ae:
	J = base.B2i32(l6 != d)
	if uint32(l3) <= uint32(bc) {
		au = J
		P = z
		goto h
	}
	if G&1 != 0 {
		goto af
	}
	ar = bc
	A = J
	bj = z
	bk = g
ag:
	if G == 1 {
		au = A
		P = bj
		goto h
	}
	bl = l3 - ar
	N = ar<<2 + i + 4
	bm = bk
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	bn = 127
	v = cz & bn
	as = bm & bn
	if uint32(v) <= uint32(as) {
		goto i
	}
	bo = v - as
	if bo == 0 {
		goto i
	}
	base.MemoryFill(m, c+16+as, A, bo)
i:
	bp = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = bp & 127
	if uint32(O) <= uint32(v) {
		goto ai
	}
	bq = O - v
	if bq == 0 {
		at = O
		goto j
	}
	base.MemoryFill(m, c+16+v, A^1, bq)
	at = O
j:
	br = bl - 2
	if br != 0 {
		bl = br
		N = N + 8
		bm = bp
		goto ah
	}
	au = A
	P = at
h:
	bs = 128 - P
	if bs != 0 {
		goto aj
	}
ak:
	if l6 == d {
		goto al
	}
	bt = d
am:
	if l6 == d {
		goto an
	}
	av = e
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	B = Fn11151(m, cA, 128, 8398136)
	a = m.M
	b = m.StepsLeft
	p = -128
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = c + 16 + p
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(Q+128))))
	*(*uint8)(unsafe.Add(a, uint32(cB+p+132))) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+129))))
	*(*uint8)(unsafe.Add(a, uint32(cD+p+133))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+130))))
	*(*uint8)(unsafe.Add(a, uint32(cF+p+134))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+131))))
	*(*uint8)(unsafe.Add(a, uint32(cH+p+135))) = uint8(cI)
	bu = p + 4
	if bu != 0 {
		p = bu
		goto ap
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+96))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32, int32, int32))(m, l0, B, bt)
	a = m.M
	b = m.StepsLeft
	if av == l6 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+188))
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32, int32))(m, l0, av)
	a = m.M
	b = m.StepsLeft
	goto a
ad:
	base.MemoryFill(m, c+16, cy, bd)
	goto ae
af:
	bf = 127
	K = g & bf
	bg = *(*int32)(unsafe.Add(a, uint32(i+s)))
	L = bg & bf
	if uint32(L) <= uint32(K) {
		goto aq
	}
	bh = L - K
	if bh == 0 {
		aq = L
		goto k
	}
	base.MemoryFill(m, c+16+K, J, bh)
	aq = L
k:
	bi = 1
	ar = bi - f
	A = J ^ bi
	bj = aq
	bk = bg
	goto ag
aq:
	aq = K
	goto k
ai:
	at = v
	goto j
aj:
	base.MemoryFill(m, c+16+P, au, bs)
	goto ak
al:
	bt = e
	goto am
an:
	av = d
	goto ao
u:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+44))
	m.StepsLeft = b - 1
	m.T0[cO].(func(*base.Module, int32, int32, int32))(m, l0, g&65535, e)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aw+l3<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aw+s)))
	bx = 1
	by = f - bx
	if l3+by == bx {
		S = e
		r = bw
		D = d
		bU = bv
		goto d
	}
	V = by
	W = g
	X = e
	Y = d
	Z = bw
	aa = aw
	ab = s + 4
	ad = ac + 3
	ae = bv
	f = V
	F = W
	d = X
	e = Y
	g = Z
	i = aa
	s = ab
	ac = ad
	j = ae
	goto r
x:
	h = bF
	q = az
	goto b
y:
	aB = h
	goto z
A:
	bL = e
	goto B
C:
	bM = bK
	goto D
E:
	bN = q - 2
	goto F
G:
	bO = bN
	goto H
I:
	aC = q
	goto J
K:
	bS = e
	goto L
M:
	bT = d
	goto N
n:
	if T != r {
		bV = 65535
		cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
		c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
		m.StepsLeft = b - 1
		m.T0[c0].(func(*base.Module, int32, int32, int32, int32))(m, l0, r&bV, T&bV, D)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+68))
	m.StepsLeft = b - 1
	m.T0[cY].(func(*base.Module, int32, int32, int32))(m, l0, r, D)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+32))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32, int32, int32))(m, l0, r, S)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn4821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, c, z, bA, A, bB, bC, B, bD, ac, ad, g, ae, bE, af, C int32
	var ag, D, bF, o, p, ah, ai, aj, q, ak, al, am, an, bG, bH, k int32
	var bI, bJ, l, d, E, bK, F, ao, G, bL, H, ap, aq, r, bM, bN int32
	var i, bO, bP, ar, bQ, bR, bS, as, h, at, au, j, s, av, I, bT int32
	var bU, bV, aw, bW, ax, bX, bY, bZ, b0, b1, J, b2, ay, az, aA, b3 int32
	var aB, aC, aD, aE, aF, b4, b5, b6, b7, aG, b8, aH, aI, b9, ca, cb int32
	var aJ, cc, cd, ce, aK, cf, cg, K, ch, ci, cj, aL, ck, cl, cm, cn int32
	var co, cp, aM, cq, cr, aN, t, L, aO, aP, aQ, cs, ct, cu, aR, cv int32
	var cw, cx, aS, cy, cz, N, cA, cB, cC, aT, cD, cE, cF, cG, cH, aU int32
	var O, cI, P, cJ, cK, cL, aV, aW, cM, cN, cO, cP, cQ, u, v, Q int32
	var cR, aX, aY, R, aZ, cS, cT, cU, a0, cV, cW, cX, a1, cY, cZ, S int32
	var c0, c1, c2, a2, c3, c4, c5, c6, c7, a3, a4, c8, c9, da, a5, db int32
	var dc, dd, a6, a7, a8, a9, de, df, w, x, dg, ba, dh, di, dj, bb int32
	var bc, bd, be, T, U, bf, dk, dl, bg, V, bh, bi, W, dm, bj, X int32
	var bk, dn, do, dp, bl, dq, dr, ds, bm, dt, du, Y, dv, dw, dx, bn int32
	var dy, dz, dA, dB, dC, bo, bp, dD, dE, dF, bq, dG, dH, dI, Z, br int32
	var dJ, dK, dL, bs, dM, dN, dO, bt, dP, dQ, aa, dR, dS, dT, bu, dU int32
	var dV, dW, dX, dY, ab, bv, dZ, d0, d1, bw, d2, d3, d4, e, d5, d6 int32
	var f, n, bx, by int64
	var y float64
	_, _ = bA, b4
	bz = m.G0
	c = bz - 32
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	bA = base.B2i32(z == 7)
	if z == 7 {
		goto n
	}
	A = 3
o:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A + bC
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bD = *(*int32)(unsafe.Add(a, uint32(B)+48))
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B + 48
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bD
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	g = c + 28
	ae = c + 19
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bE)
	f = *(*int64)(unsafe.Add(a, uint32(ad)))
	n = f & -4294967296
	if n|4294967296 == -493921239040 {
		goto b
	}
	if n == -541165879296 {
		goto p
	}
	if 18446743528248705023 < uint64(f) {
		goto d
	}
	y = base.F64_reinterpret_i64(f)
	af = 0
	if base.B2i32(base.F64_ge(y, float64(-9.223372036854776e+18)) == af)|base.B2i32(9218868437227405311 < uint64(f&9223372036854775807))|base.B2i32(base.F64_le(y, float64(9.223372036854775e+18)) == af) != 0 {
		goto d
	}
	bx = base.I64_trunc_sat_f64_s(y)
	if 4294967294 < uint64(bx) {
		goto d
	}
	if base.F64_eq(y, base.F64_convert_i64_s(bx)) != 0 {
		goto b
	}
d:
	if n == -541165879296 {
		goto f
	}
	if n != -485331304448 {
		goto q
	}
	ak = base.I32_wrap_i64(f) | 4
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	k = ak
e:
	switch k & 7 {
	case 0:
		goto r
	default:
	case 4:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	l = 1
c:
	if l == 0 {
		goto s
	}
	r = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	by = *(*int64)(unsafe.Add(a, uint32(bM)))
	if by&-4294967296 != -498216206336 {
		e = r
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bN&1 == 0 {
		e = r
		goto a
	}
	i = base.I32_wrap_i64(by)
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+4)))
	if bP&16 == 0 {
		e = r
		goto a
	}
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ar)
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bS = Fn6860(m, bQ, i, bR, c+8)
	a = m.M
	b = m.StepsLeft
	if bS == ar {
		e = r
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch as {
	case 0:
		e = as
		goto a
	case 1:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8615141
	base.Wasm_trap_unreachable()
	for {
	}
n:
	A = 2
	goto o
a:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	m.G0 = c + 32
	m.StepsLeft = b
	return e
b:
	l = 1
	goto c
h:
	m.StepsLeft = b - 1
	bG = Fn6727(m, ac, ad, g)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	k = bH
	goto e
f:
	al = base.I32_wrap_i64(f)
	if al < 0 {
		goto h
	}
	am = 1
	an = al<<(uint(am)%32) | am
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	k = an
	goto e
p:
	if f&2147483648 == 0 {
		goto b
	}
	goto f
q:
	if n != -489626271744 {
		goto h
	}
	C = base.I32_wrap_i64(f)
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if ag&8 == 0 {
		goto v
	}
	o = C
	p = ag
w:
	if p&512 == 0 {
		q = o
		goto i
	}
	if p&2048 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ah = Fn5967(m, o)
	a = m.M
	b = m.StepsLeft
	if ah < 0 {
		q = o
		goto i
	}
	ai = ah
y:
	aj = 1
	q = ai<<(uint(aj)%32) | aj
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	k = q
	goto e
v:
	m.StepsLeft = b - 1
	D = Fn6706(m, ac, C)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		bF = *(*int32)(unsafe.Add(a, uint32(D)))
		o = D
		p = bF
		goto w
	}
	l = 0
	goto c
x:
	ai = int32(uint32(p) >> 16)
	goto y
u:
	l = 0
	goto c
g:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bJ)
	goto b
r:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bI&2 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	l = 1
	goto c
s:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	E = d + 1104
	bK = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if E == bK {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	G = d + 1128
	bL = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if G == bL {
		goto B
	}
C:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = aq
	e = aq
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	F = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = F + 3936
	ao = *(*int32)(unsafe.Add(a, uint32(F)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+3940)) = E
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = H + 3816
	ap = *(*int32)(unsafe.Add(a, uint32(H)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+3820)) = G
	goto C
t:
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = 48
	if at&au == au {
		e = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != j {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8600132
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = 0
	aE = 255
	if s&24|base.B2i32(aC&aE != s&aE) != 0 {
		e = aD
		goto a
	}
	aF = 0
	m.StepsLeft = b - 1
	b4 = Fn11174(m, l0, aF, aF)
	a = m.M
	b = m.StepsLeft
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if b5 != 7 {
		goto E
	}
F:
	aG = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, aG, b8, 4, aG, 20)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto G
	}
H:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ay<<3)+uint32(_consts[15]))))
	if cp&1 != 0 {
		goto I
	}
J:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = *(*int32)(unsafe.Add(a, uint32(aW)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+4)))
	if cO&1 != 0 {
		goto K
	}
	u = aD
L:
	if z == 7 {
		goto M
	}
	v = 2
N:
	Q = int32(uint32(s) >> 8)
	cR = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = int32(uint32(cR)>>6) & 31
	if uint32(Q) < uint32(aX) {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = int32(uint32(a6)>>6) & 31
	a8 = 1023
	a9 = int32(uint32(a6)>>11) & a8
	if a9 == a8 {
		goto P
	}
	U = a9
Q:
	bf = (Q - aX) << 3
	if uint32(U) <= uint32(a7) {
		W = 0
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bg = U - a7
	if base.B2i32(dl == 25358736)|base.B2i32(7 <= uint32(bg)) == 0 {
		W = 6
		goto k
	}
	V = 16
	bh = bg<<3 + V
	if uint32(bh) <= uint32(V) {
		goto R
	}
	bi = bh
S:
	W = int32(uint32(int32(1)<<(uint(0-base.I32_clz(bi-1))%32))>>3) - 2
k:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(dm-16)))
	if W == bj {
		goto T
	}
	Z = l0 + 16
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if br == dJ {
		goto U
	}
	bs = br
V:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dN = 129
	*(*uint8)(unsafe.Add(a, uint32(bs+dM))) = uint8(dN)
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = dO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt
	aa = bt
W:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dR == aa {
		goto X
	}
	bu = aa
Y:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+dU))) = uint8(dV)
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dW + 1
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dY + 1
	ab = 0
	m.StepsLeft = b - 1
	Fn4706(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(bf), ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(h), 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(bj), ab)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bv == dZ {
		goto aa
	}
	bw = bv
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bw+d2))) = uint8(u)
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d3 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8410196
l:
	e = 1
	goto a
ad:
	if J != 0 {
		goto ae
	}
	aB = 7
af:
	aC = aB
	goto j
ag:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8592505
	base.Wasm_trap_unreachable()
	for {
	}
D:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = at&15 - 1
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bT&8 != 0 {
		goto ah
	}
	bV = *(*int32)(unsafe.Add(a, uint32(I+av<<2)+44))
	aw = bV
ai:
	if aw != s {
		goto ag
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ax != 25515568 {
		goto aj
	}
ak:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+1480)))
	J = base.B2i32(bX == b1)
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	az = ay - 63
	aA = az & 255
	if base.B2i32(13 <= uint32(aA))|base.B2i32(int32(base.Ui32(int32(5467))>>(uint(aA)%32))&1 == 0) != 0 {
		goto ad
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(az&255)+uint32(_consts[16]))))
	aC = b3
	goto j
ah:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(I+av<<1)+36)))
	aw = bU
	goto ai
aj:
	if ax != 25515592 {
		J = 0
		goto al
	}
	goto ak
ae:
	aB = 4
	goto af
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, b6, b7)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	aH = l0 + 16
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aI == b9 {
		goto am
	}
	aJ = aI
an:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = 95
	*(*uint8)(unsafe.Add(a, uint32(aJ+cc))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = ce + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK
	K = aK
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ch == K {
		goto ap
	}
	aL = K
aq:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+ck))) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cm + 1
ar:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = co + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto H
as:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = cg
	goto ao
am:
	m.StepsLeft = b - 1
	ca = Fn11088(m, aH, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto as
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = cb
	goto an
at:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cn)
	goto ar
ap:
	m.StepsLeft = b - 1
	ci = Fn11088(m, aH, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto at
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = cj
	goto aq
I:
	aM = 0
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if aN != 0 {
		goto au
	}
av:
	goto J
au:
	t = aN
	L = aM
	aO = aM
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) <= 3 {
		goto ax
	}
	m.StepsLeft = b - 1
	cI = Fn11177(m, l0, aO, 0, 103)
	a = m.M
	b = m.StepsLeft
	P = cI
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, P, cJ, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aV = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if aV != 0 {
		t = aV
		L = L + 1
		aO = P
		goto aw
	}
	goto av
ax:
	aP = l0 + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aQ == cs {
		goto az
	}
	aR = aQ
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = 102
	*(*uint8)(unsafe.Add(a, uint32(aR+cv))) = uint8(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = cx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS
	N = aS
aB:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cA == N {
		goto aC
	}
	aT = N
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+cD))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cF + 1
aE:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cH + aU
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = O + aU
	m.StepsLeft = b - 1
	Fn4706(m, l0, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(t), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	P = O
	goto ay
aF:
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = cz
	goto aB
az:
	m.StepsLeft = b - 1
	ct = Fn1773(m, aP, 1)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		goto aF
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = cu
	goto aA
aG:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cG)
	goto aE
aC:
	m.StepsLeft = b - 1
	cB = Fn1773(m, aP, 1)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto aG
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aT = cC
	goto aD
K:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+10)))
	u = base.B2i32(cQ&1 == 0)
	goto L
M:
	v = 1
	goto N
O:
	aY = 16
	R = l0 + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aZ == cS {
		goto aH
	}
	a0 = aZ
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cW = 127
	*(*uint8)(unsafe.Add(a, uint32(a0+cV))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a1 = cX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a1
	S = a1
aJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c0 == S {
		goto aK
	}
	a2 = S
aL:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+c3))) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c5 + 1
aM:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c7 + 1
	a3 = 0
	m.StepsLeft = b - 1
	Fn4706(m, l0, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(Q<<3+aY), a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(h), 3)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a4 == c8 {
		goto aN
	}
	a5 = a4
aO:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(a5+db))) = uint8(u)
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8525874
	goto l
aQ:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = cZ
	goto aJ
aH:
	m.StepsLeft = b - 1
	cT = Fn11088(m, R, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		goto aQ
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a0 = cU
	goto aI
aR:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(c6)
	goto aM
aK:
	m.StepsLeft = b - 1
	c1 = Fn11088(m, R, 1, 64)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		goto aR
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = c2
	goto aL
aS:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(dd)
	goto aP
aN:
	m.StepsLeft = b - 1
	c9 = Fn11088(m, R, 1, 64)
	a = m.M
	b = m.StepsLeft
	if c9 == 0 {
		goto aS
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a5 = da
	goto aO
P:
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(df+5))))
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if x == 0 {
		T = w
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = dg&15 - 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dh&8 != 0 {
		goto aT
	}
	dj = *(*int32)(unsafe.Add(a, uint32(x+ba<<2)+44))
	bb = dj
aU:
	bc = int32(uint32(bb) >> 8)
	if bc == 16777215 {
		T = w
		goto m
	}
	bd = bc + 1
	if uint32(w) < uint32(bd) {
		goto aV
	}
	be = w
aW:
	T = be
m:
	U = T
	goto Q
aT:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(x+ba<<1)+36)))
	bb = di
	goto aU
aV:
	be = bd
	goto aW
R:
	bi = V
	goto S
T:
	X = l0 + 16
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bk == dn {
		goto aX
	}
	bl = bk
aY:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dr = 128
	*(*uint8)(unsafe.Add(a, uint32(bl+dq))) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = ds + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bm
	Y = bm
aZ:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dv == Y {
		goto a0
	}
	bn = Y
a1:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+dy))) = uint8(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dA + 1
a2:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dC + 1
	bo = 0
	m.StepsLeft = b - 1
	Fn4706(m, l0, bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(bf), bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(h), 3)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bp == dD {
		goto a3
	}
	bq = bp
a4:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bq+dG))) = uint8(u)
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dH + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8534282
	goto l
a6:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(dt)
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = du
	goto aZ
aX:
	m.StepsLeft = b - 1
	do = Fn11088(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto a6
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bl = dp
	goto aY
a7:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(dB)
	goto a2
a0:
	m.StepsLeft = b - 1
	dw = Fn11088(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dw == 0 {
		goto a7
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bn = dx
	goto a1
a8:
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(dI)
	goto a5
a3:
	m.StepsLeft = b - 1
	dE = Fn11088(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		goto a8
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bq = dF
	goto a4
a9:
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = dQ
	goto W
U:
	m.StepsLeft = b - 1
	dK = Fn11088(m, Z, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dK == 0 {
		goto a9
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bs = dL
	goto V
ba:
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(dX)
	goto Z
X:
	m.StepsLeft = b - 1
	dS = Fn11088(m, Z, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto ba
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bu = dT
	goto Y
bb:
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(d4)
	goto ac
aa:
	m.StepsLeft = b - 1
	d0 = Fn11088(m, Z, 1, 64)
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		goto bb
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bw = d1
	goto ab
}
func Fn5155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bv, c, bw, aj, ak, q, x, al, am, y, an, f, z, bx, A int32
	var ao, ap, by, bz, bA, aq, ar, as, bB, at, bC, B, au, av, aw, bD int32
	var g, C, bE, k, bF, ax, ay, bG, bH, h, bI, D, az, bJ, bK, bL int32
	var E, aA, bM, aB, bN, F, bO, G, bP, aC, aD, aE, aF, aG, bQ, bR int32
	var aH, bS, l, n, bT, bU, d, H, bV, bW, bX, r, bY, bZ, aI, b0 int32
	var b1, aJ, I, aK, b2, b3, aL, b4, b5, aM, b6, J, b7, b8, b9, ca int32
	var K, L, N, O, cb, aN, cc, cd, ce, aO, aP, cf, P, cg, aQ, ch int32
	var ci, aR, Q, cj, ck, s, cl, cm, aS, cn, co, aT, aU, cp, R, S int32
	var cq, aV, cr, cs, ct, T, cu, aW, cv, t, cw, aX, cx, cy, cz, u int32
	var cA, cB, cC, cD, aY, U, cE, aZ, cF, v, cG, i, cH, cI, a0, a1 int32
	var a2, a3, cJ, V, cK, e, cL, a4, cM, a5, cN, a6, a7, cO, a8, cP int32
	var W, cQ, X, cR, a9, ba, bb, cS, o, cT, cU, cV, cW, Y, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, Z, c5, bc, c6, c7, c8, c9, bd, da, aa int32
	var db, ab, be, dc, dd, de, ac, bf, df, bg, dg, ad, dh, bh, ae, di int32
	var dj, bi, bj, dk, bk, bl, dl, dm, af, bm, dn, do, dp, w, dq, dr int32
	var ds, dt, bn, ag, du, bo, dv, p, dw, j int32
	var bp, ah, bq, br, bs, bt, dx, bu, dy int64
	ai = 0
	bv = m.G0
	c = bv - 48
	m.G0 = c
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = 1
	if l2 == aj {
		goto y
	}
	ak = aj
z:
	q = bw + ak
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = x - 16
	bp = *(*int64)(unsafe.Add(a, uint32(al)))
	if bp&-4294967296 != -498216206336 {
		goto A
	}
	f = base.I32_wrap_i64(bp)
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(bx)))
	if base.B2i32(A == 25515568)|base.B2i32(A == 25515592) == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	ah = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if ah&96 == 0 {
		goto C
	}
	aF = base.I32_wrap_i64(ah)
	aG = 0
	if base.B2i32(aF&16 == aG)|base.B2i32(aF&96 == aG) != 0 {
		l = f
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+832)))
	if bR&1 == 0 {
		l = f
		goto h
	}
	m.StepsLeft = b - 1
	aH = Fn2487(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = bS
h:
	n = c + 44
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if bT&64 != 0 {
		goto E
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l+32)))
	cd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bt)+52)))
	if cd != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	ce = Fn6760(m, l0, n)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto i
	}
	i = 0
a:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	j = i
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return j
y:
	ak = 2
	goto z
A:
	if q < 0 {
		goto G
	}
	am = q ^ -1
H:
	m.StepsLeft = b - 1
	y = Fn6416(m, l0, am, al, 25355324)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		j = ai
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if l2 != 0 {
		goto I
	}
	an = 12
J:
	m.StepsLeft = b - 1
	Fn11038(m, l0, an, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	j = ai
	goto b
G:
	am = 1
	goto H
I:
	an = 14
	goto J
j:
	if a2&48 == 0 {
		goto K
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if bd != 0 {
		goto L
	}
	aa = 0
M:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ab = db + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ab
	be = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dc = base.B2i32(uint32(be) <= uint32(ab))
	if uint32(be) <= uint32(ab) {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(c) <= uint32(dd) {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = de
N:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+832)))
	if dk&1 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bk = Fn2487(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto l
	}
	p = base.B2i32(bk == 1)
d:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dw - 1
	j = p
	goto b
B:
	ao = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ao&48 == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if at == 0 {
		B = x
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(at)+28))
	if bC != 0 {
		a0 = f
		a1 = z
		a2 = ao
		goto j
	}
	B = x
m:
	if l2 != 0 {
		goto P
	}
	au = 12
Q:
	if q < 0 {
		goto R
	}
	av = q ^ -1
S:
	aw = 16
	bD = m.G0
	g = bD - aw
	m.G0 = g
	m.StepsLeft = b - 1
	C = Fn6416(m, l0, av, B-aw, 25355324)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto T
	}
U:
	m.G0 = g + 16
	j = 0
	goto b
O:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ap)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+132))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ap, f)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bA == 0 {
		B = aq
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq-16)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a0 = ar
	a1 = as
	a2 = bB
	goto j
P:
	au = 14
	goto Q
R:
	av = 1
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	m.StepsLeft = b - 1
	Fn1071(m, l0, au, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto U
e:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cG - 1
	i = v
	goto a
n:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(T)+832)))
	if cu&1 != 0 {
		goto V
	}
	t = T
W:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw-aX)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	u = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+792))
	*(*int32)(unsafe.Add(a, uint32(u)+792)) = cA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = u
	cB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aY = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, cC, cD-aX)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = t
	if t != 0 {
		goto X
	}
	aZ = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aZ
	if U == 0 {
		v = aY
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(U)+792))
	*(*int32)(unsafe.Add(a, uint32(U)+792)) = cF - 1
	v = aY
	goto e
C:
	k = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if l2 != 0 {
		h = k
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bF&2 == 0 {
		h = k
		goto c
	}
	ax = base.I32_wrap_i64(ah)
	if ax&128|base.B2i32(ax&7 == 6) != 0 {
		h = k
		goto c
	}
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(f+32))))
	if bq == 0 {
		h = k
		goto c
	}
	ay = base.I32_wrap_i64(bq)
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if bG&15 != 6 {
		h = k
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	h = bH
c:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	D = bI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = D
	az = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bJ = base.B2i32(uint32(az) <= uint32(D))
	if uint32(az) <= uint32(D) {
		goto Z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if !(uint32(c) <= uint32(bK)) {
		bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		T = bL
		goto n
	}
Z:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if E != 0 {
		goto aa
	}
ab:
	F = 1
o:
	if bJ == 0 {
		goto ac
	}
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1304)))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+1304)) = uint8(aC)
	aD = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, aD, aC)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(aE < 2)|base.B2i32(aE == 3) == 0 {
		goto ae
	}
af:
	*(*uint8)(unsafe.Add(a, uint32(G)+1304)) = uint8(bP)
	v = aD
	goto e
aa:
	aA = 2
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(bM)+568))
	if aB == 0 {
		F = aA
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)+296))
	if bN != aB {
		F = aA
		goto o
	}
	goto ab
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+92+F<<2)))
	if uint32(bO) < uint32(c) {
		T = E
		goto n
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto af
D:
	i = base.B2i32(aH == 1)
	goto a
p:
	if bu == 0 {
		goto ag
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = 16
	cg = *(*int32)(unsafe.Add(a, uint32(cf-P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg+32)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	s = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = cl + aR
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	cm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cm
	if l2 != 0 {
		goto ah
	}
	aT = aP
ai:
	dy = *(*int64)(unsafe.Add(a, uint32(aT+16)))
	if dy&7 != 3 {
		goto q
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 79, aU, 1)
	a = m.M
	b = m.StepsLeft
	R = aU
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Q
	if Q != 0 {
		goto aj
	}
	aV = 0
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	if S != 0 {
		goto al
	}
am:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	i = R
	goto a
i:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(aO+32))))
	aP = aO
	bu = dx
	goto p
E:
	bU = m.G0
	d = bU - 48
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	r = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+792))
	*(*int32)(unsafe.Add(a, uint32(r)+792)) = bY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = r
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bZ
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+16))))
	if b0&8 != 0 {
		goto an
	}
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	K = b1
	L = l0 + 24
	N = 0
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	if H != 0 {
		goto ap
	}
	aN = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aN
	if O != 0 {
		goto ar
	}
as:
	m.G0 = d + 48
	if N != 0 {
		goto i
	}
	i = 0
	goto a
at:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aJ = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	I = base.I32_wrap_i64(br)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK
	if I == 0 {
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5688(m, d+32, b2, I)
	a = m.M
	b = m.StepsLeft
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if b3 == 0 {
		goto at
	}
	bs = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bs
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+376))
	b5 = *(*int32)(unsafe.Add(a, uint32(aL)+372))
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	m.StepsLeft = b - 1
	aM = Fn3242(m, b4, l0, b5+8, d, n)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(b6+32)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+41)))
	if b7&236 != 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+44))
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = b8 | 16384
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = ca
	L = b9
	N = aM
	goto s
an:
	br = *(*int64)(unsafe.Add(a, uint32(aI+48)))
	if br&-4294967296 == -489626271744 {
		goto au
	}
	goto ao
av:
	K = aK
	L = aJ
	N = 0
	goto s
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aN = cb
	goto aq
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(O)+792))
	*(*int32)(unsafe.Add(a, uint32(O)+792)) = cc - 1
	goto as
F:
	aP = l
	bu = bt & 4294967295
	goto p
ag:
	i = 0
	goto a
q:
	m.StepsLeft = b - 1
	cp = Fn5154(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	R = cp
	goto r
ah:
	aS = 0
	m.StepsLeft = b - 1
	cn = Fn5156(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if cn == aS {
		R = aS
		goto r
	}
	if l2 == 1 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aT = co
	goto ai
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aV = cq
	goto ak
al:
	cr = *(*int32)(unsafe.Add(a, uint32(S)+792))
	*(*int32)(unsafe.Add(a, uint32(S)+792)) = cr - 1
	goto am
V:
	m.StepsLeft = b - 1
	aW = Fn2487(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		cv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		t = cv
		goto W
	}
	v = base.B2i32(aW == 1)
	goto e
X:
	cE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = cE
	goto Y
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0
	a3 = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + a3
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + a3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cJ
	V = c + 20
	cK = m.G0
	e = cK - 16
	m.G0 = e
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	a4 = cL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a4
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a5 = base.B2i32(uint32(cM) <= uint32(a4))
	if a5 == 0 {
		goto aw
	}
ax:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a6 != 0 {
		goto ay
	}
az:
	W = 1
u:
	if a5 == 0 {
		goto aA
	}
aB:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1304)))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+1304)) = uint8(a9)
	ba = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, ba, a9)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(bb < 2)|base.B2i32(bb == 3) == 0 {
		goto aC
	}
aD:
	*(*uint8)(unsafe.Add(a, uint32(X)+1304)) = uint8(cR)
	Z = ba
v:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c5 - bc
	m.G0 = e + 16
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	j = Z & bc
	goto b
w:
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	o = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25436380
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if cT == 0 {
		goto aE
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	m.StepsLeft = b - 1
	Y = m.T0[cW].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, o, l0, V, 25513652, 4, 1, e+13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(Y)
	if Y != 0 {
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if cX&1 != 0 {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < cY {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cZ != 0 {
		goto g
	}
aF:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c0-16))) = -523986010112
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	Z = c1
	goto v
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(cN) < uint32(e) {
		goto w
	}
	goto ax
ay:
	a7 = 2
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(cO)+568))
	if a8 == 0 {
		W = a7
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a6)+296))
	if cP != a8 {
		W = a7
		goto u
	}
	goto az
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+92+W<<2)))
	if uint32(cQ) < uint32(e) {
		goto w
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto aD
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l0, V, l1)
	a = m.M
	b = m.StepsLeft
	Z = c4
	goto v
aE:
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(cU)
	goto g
f:
	if Y != 0 {
		goto g
	}
	goto aF
L:
	da = *(*int32)(unsafe.Add(a, uint32(bd)+28))
	aa = da
	goto M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ac != 0 {
		goto aG
	}
aH:
	ad = 1
x:
	if dc == 0 {
		goto aI
	}
aJ:
	bh = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1304)))
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+1304)) = uint8(dj)
	m.StepsLeft = b - 1
	Fn1069(m, l0, 135, bh)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(bi < 2)|base.B2i32(bi == 3) == bh {
		goto aK
	}
aL:
	*(*uint8)(unsafe.Add(a, uint32(ae)+1304)) = uint8(di)
	p = 0
	goto d
aG:
	bf = 2
	df = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(df)+568))
	if bg == 0 {
		ad = bf
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+296))
	if dg != bg {
		ad = bf
		goto x
	}
	goto aH
aI:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+92+ad<<2)))
	if uint32(dh) < uint32(c) {
		bj = ac
		goto N
	}
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto aL
l:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa == 2932 {
		goto aM
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = 16
	dn = *(*int32)(unsafe.Add(a, uint32(bl-bm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	w = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	dr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bn = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l0, ds, dt-bm)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = af
	if af != 0 {
		goto aN
	}
	bo = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bo
	if ag == 0 {
		p = bn
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ag)+792))
	*(*int32)(unsafe.Add(a, uint32(ag)+792)) = dv - 1
	p = bn
	goto d
aM:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	dm = Fn5395(m, l0, dl, bl-16)
	a = m.M
	b = m.StepsLeft
	p = dm
	goto d
aN:
	du = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bo = du
	goto aO
}
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, f, Z, a5, v, aa, i, ab, a6, ac, a7, g, a8, a9, b, ba int32
	var ad, bb, w, ae, x, bc, bd, be, y, bf, bg, j, bh, bi, af, bj int32
	var bk, bl, k, bm, ag, z, bn, bo, A, ah, B, bp, bq, br, C, bs int32
	var bt, l, bu, bv, ai, bw, D, bx, by, aj, bz, bA, ak, E, al, am int32
	var bB, bC, F, an, G, bD, bE, bF, H, bG, bH, n, bI, bJ, ao, bK int32
	var o, bL, bM, ap, bN, aq, bO, ar, I, bP, bQ, e, bR, bS, p, bT int32
	var as, at, bU, au, av, bV, aw, bW, J, q, bX, bY, bZ, b0, K, L int32
	var ax, N, ay, O, b1, b2, b3, P, b4, b5, r, b6, b7, az, b8, b9 int32
	var ca, h, aA, cb, aB, cc, Q, aC, R, cd, ce, cf, S, cg, ch, s int32
	var ci, cj, aD, ck, T, cl, aE, cm, aF, aG, cn, aH, aI, d, t, aJ int32
	var co, cp, cq, aK, cr, cs, ct, aL, cu, cv, U, cw, cx, cy, aM, cz int32
	var aN, cA, cB, aO, cC, aP, cD, cE, cF, aQ, cG, cH, aR, cI, cJ, V int32
	var cK, cL, cM, aS, cN, cO, cP, aT, cQ, cR, W, cS, cT, cU, aU, cV int32
	var cW, cX, aV, cY, cZ, X, c0, c1, c2, aW, c3, c4, c5, c6, u, c7 int32
	var c8, c9, da, db, dc, aX, aY, aZ, dd, de, df, dg, dh, di, a0, a1 int32
	var dj, dk, a2 int32
	var a3, a4, dl, dm, dn int64
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = Y
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(v-8))) = 4294967296
	aa = 12
	i = v - aa
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + 48
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	ab = v - 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+132))
	*(*int32)(unsafe.Add(a, uint32(a6)+36)) = i
	ac = *(*int32)(unsafe.Add(a, uint32(f)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	*(*int32)(unsafe.Add(a, uint32(ac)+60)) = ab
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a9 = m.G0
	b = a9 - 352
	m.G0 = b
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ba + Y
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	if bb == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	k = bl
c:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bm&32 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ag&3 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if z == 0 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z)+68)))
	if bn != 1 {
		goto b
	}
	bo = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+68)) = uint8(bo)
b:
	m.StepsLeft = c - 1
	Fn4321(m, f, l2, 8397912, 0)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ah = A & 3
	if 2 <= uint32(ah) {
		goto m
	}
	C = A & -4
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if bs&1 != 0 {
		goto n
	}
	l = C
o:
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if bu&1 != 0 {
		goto p
	}
	ai = l
q:
	bw = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	D = bw
f:
	bx = *(*int32)(unsafe.Add(a, uint32(D+52)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	aj = 12
	bz = *(*int32)(unsafe.Add(a, uint32(l2+aj)))
	bA = *(*int32)(unsafe.Add(a, uint32(by+bz+34)))
	ak = 0
	m.StepsLeft = c - 1
	E = Fn1181(m, f, bA, ak, ak)
	a = m.M
	c = m.StepsLeft
	al = f + aj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	if E != 0 {
		goto r
	}
	a0 = am
	a1 = al
s:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0
	m.G0 = b + 352
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(dk)+60)) = a7
	if E != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
a:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ae = w & 3
	if 2 <= uint32(ae) {
		goto u
	}
	y = w & -4
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if bf&1 != 0 {
		goto v
	}
	j = y
w:
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if bh&1 != 0 {
		goto x
	}
	af = j
y:
	bj = *(*int32)(unsafe.Add(a, uint32(af+32)))
	k = bj
	goto c
u:
	if ae == 3 {
		goto a
	}
	x = w & -4
	bc = 0
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if bd&1 == bc {
		k = x
		goto c
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	k = be & -8
	goto c
v:
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	j = bg & -8
	goto w
x:
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	af = bi & -8
	goto y
m:
	if ah == 3 {
		goto a
	}
	B = A & -4
	bp = 0
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if bq&1 == bp {
		D = B
		goto f
	}
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	D = br & -8
	goto f
n:
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	l = bt & -8
	goto o
p:
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	ai = bv & -8
	goto q
r:
	m.StepsLeft = c - 1
	Fn4323(m, f, g, l2)
	a = m.M
	c = m.StepsLeft
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bB&3 == 2 {
		goto g
	}
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if bC&1 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+60))
	an = F & 3
	if 2 <= uint32(an) {
		goto z
	}
	H = F & -4
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bG&1 != 0 {
		goto A
	}
	n = H
B:
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bI&1 != 0 {
		goto C
	}
	ao = n
D:
	bK = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	o = bK
h:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f + 16
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = o
	bM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if ap != 0 {
		goto E
	}
	aq = 0
F:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	I = 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+I))))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+68))
	e = b + I
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = e | 4
	bR = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	a3 = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a3
	bS = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(bS)
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ
	as = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p
	bU = 27
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aq + bM
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -64512
	au = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = au
	av = bP & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(base.B2i32(av|ar == p))
	bV = m.G0
	aw = bV - I
	m.G0 = aw
	bW = *(*int32)(unsafe.Add(a, uint32(e)+312))
	J = *(*int32)(unsafe.Add(a, uint32(bW)))
	q = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if base.B2i32(q == 25516576)|base.B2i32(q == 25516600) != 0 {
		goto i
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(q-16))))
	if bX&1 != 0 {
		goto i
	}
	u = 0
d:
	m.G0 = aw + 16
	if u == 0 {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+350)) = uint16(c9)
	m.StepsLeft = c - 1
	da = Fn4344(m, f, b+16, c8, c7, bO, l2, 1, b+350)
	a = m.M
	c = m.StepsLeft
	if da != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8397912
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	c = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	aX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if au != aX {
		goto I
	}
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if at != aY {
		goto K
	}
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if as != aZ {
		goto M
	}
N:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	df = *(*int32)(unsafe.Add(a, uint32(b)+336))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
g:
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(a8+72))) = dm | -498216206336
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = di
	a1 = dh
	goto s
z:
	if an == 3 {
		goto a
	}
	G = F & -4
	bD = 0
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bE&1 == bD {
		o = G
		goto h
	}
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	o = bF & -8
	goto h
A:
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	n = bH & -8
	goto B
C:
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	ao = bJ & -8
	goto D
E:
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = bN + 33
	goto F
j:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	dc = db + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(dc)
	goto H
i:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+288))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+300))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(L)+92))
	if ax == 0 {
		goto P
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	h = ca
e:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aA&3 != 0 {
		goto Q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	aB = base.B2i32(cb != 0)
R:
	if aB|ax == 0 {
		goto S
	}
	Q = *(*int32)(unsafe.Add(a, uint32(K)+60))
	aC = Q & 3
	if 2 <= uint32(aC) {
		goto T
	}
	S = Q & -4
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if cg&1 != 0 {
		goto U
	}
	s = S
V:
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if ci&1 != 0 {
		goto W
	}
	aD = s
X:
	ck = *(*int32)(unsafe.Add(a, uint32(aD+32)))
	T = ck
k:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+296))
	aE = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if aE != 0 {
		goto Y
	}
	aF = 0
Z:
	m.StepsLeft = c - 1
	aG = Fn4983(m, L, h, cl-aF)
	a = m.M
	c = m.StepsLeft
	if aG == 0 {
		u = 0
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aH = aG
	aI = cn
aa:
	d = b + 32
	t = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	co = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aJ == co {
		goto ab
	}
	aK = aJ
ac:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cs = 142
	*(*uint8)(unsafe.Add(a, uint32(aK+cr))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = ct + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aL
	U = aL
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cw == U {
		goto ae
	}
	aM = U
af:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM+cz))) = uint8(aN)
	cA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cA + aN
ag:
	aO = 1
	cC = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cC + aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP == cD {
		goto ah
	}
	aQ = aP
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(aQ+cG))) = uint8(t)
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = cH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	V = aR
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cK == V {
		goto ak
	}
	aS = V
al:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	cO = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aS+cN))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = cP + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT
	W = aT
am:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cS == W {
		goto an
	}
	aU = W
ao:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = int32(uint32(t) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aU+cV))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = cX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aV
	X = aV
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == X {
		goto aq
	}
	aW = X
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = int32(uint32(t) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aW+c3))) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c5 + 1
as:
	m.StepsLeft = c - 1
	Fn4707(m, e, dl, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, e, base.I64_extend_i32_u(aH), 12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+308)) = 8429741
	u = aO
	goto d
O:
	u = 0
	goto d
P:
	N = *(*int32)(unsafe.Add(a, uint32(K)+60))
	ay = N & 3
	if 2 <= uint32(ay) {
		goto at
	}
	P = N & -4
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if b4&1 != 0 {
		goto au
	}
	r = P
av:
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if b6&1 != 0 {
		goto aw
	}
	az = r
ax:
	b8 = *(*int32)(unsafe.Add(a, uint32(az+32)))
	h = b8
	goto e
at:
	if ay == 3 {
		goto a
	}
	O = N & -4
	b1 = 0
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if b2&1 == b1 {
		h = O
		goto e
	}
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	h = b3 & -8
	goto e
au:
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	r = b5 & -8
	goto av
aw:
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	az = b7 & -8
	goto ax
Q:
	aB = 0
	goto R
S:
	cc = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+32))
	aH = cc + 1400
	aI = q
	goto aa
T:
	if aC == 3 {
		goto a
	}
	R = Q & -4
	cd = 0
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if ce&1 == cd {
		T = R
		goto k
	}
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	T = cf & -8
	goto k
U:
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	s = ch & -8
	goto V
W:
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	aD = cj & -8
	goto X
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = cm + 33
	goto Z
ay:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	U = cv
	goto ad
ab:
	m.StepsLeft = c - 1
	cp = Fn11088(m, d, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cp == 0 {
		goto ay
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = cq
	goto ac
az:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(cB)
	goto ag
ae:
	m.StepsLeft = c - 1
	cx = Fn11088(m, d, 1, 64)
	a = m.M
	c = m.StepsLeft
	if cx == 0 {
		goto az
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = cy
	goto af
aA:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = cJ
	goto aj
ah:
	m.StepsLeft = c - 1
	cE = Fn1773(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if cE == 0 {
		goto aA
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = cF
	goto ai
aB:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = cR
	goto am
ak:
	m.StepsLeft = c - 1
	cL = Fn1773(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if cL == 0 {
		goto aB
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = cM
	goto al
aC:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = cZ
	goto ap
an:
	m.StepsLeft = c - 1
	cT = Fn1773(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if cT == 0 {
		goto aC
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = cU
	goto ao
aD:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(c6)
	goto as
aq:
	m.StepsLeft = c - 1
	c1 = Fn1773(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if c1 == 0 {
		goto aD
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = c2
	goto ar
G:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8531279
	goto j
I:
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
	goto J
K:
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
	goto L
M:
	m.StepsLeft = c - 1
	Fn1062(m, aZ)
	a = m.M
	c = m.StepsLeft
	goto N
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dn = *(*int64)(unsafe.Add(a, uint32(a2)+72))
	*(*int64)(unsafe.Add(a, uint32(a2)+72)) = -523986010112
	m.StepsLeft = c
	return dn
}
func Fn5247(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, e, aj, bv, B, ak, l, al, bw, am, bx, g, by, bz, b, bA int32
	var an, bB, C, ao, D, bC, bD, bE, E, bF, bG, n, bH, bI, ap, bJ int32
	var bK, bL, o, bM, aq, F, bN, bO, G, ar, H, bP, bQ, bR, I, bS int32
	var bT, p, bU, bV, as, bW, q, r, bX, bY, at, bZ, au, J, b0, f int32
	var b1, b2, K, av, b3, aw, L, ax, b4, b5, ay, b6, az, b7, aA, aB int32
	var b8, b9, ca, N, cb, aC, cc, cd, s, aD, aE, ce, cf, O, aF, P int32
	var cg, ch, ci, Q, cj, ck, t, cl, cm, aG, cn, u, co, cp, aH, cq int32
	var aI, cr, aJ, R, cs, ct, aK, d, cu, h, cv, aL, aM, cw, aN, aO int32
	var cx, aP, cy, cz, cA, cB, v, cC, cD, S, T, aQ, U, aR, V, cE int32
	var cF, cG, W, cH, cI, w, cJ, cK, aS, cL, cM, cN, i, aT, cO, aU int32
	var cP, X, aV, Y, cQ, cR, cS, Z, cT, cU, x, cV, cW, aW, cX, aa int32
	var cY, aX, cZ, aY, aZ, a0, j, ab, a1, a2, c0, c1, y, z, c2, a3 int32
	var c3, c4, c5, a4, a5, a6, a7, ac, c6, a8, c7, a9, ad, ba, ae, bb int32
	var bc, c8, c9, da, af, db, bd, be, dc, dd, bf, ag, de, k, bg, df int32
	var dg, dh, bh, di, dj, dk, bi, dl, dm, ah, dn, do, dp, bj, dq, bk int32
	var dr, ds, dt, bl, du, dv, dw, bm, dx, dy, dz, A, dA, dB, dC, dD int32
	var dE, dF, bn, bo, bp, dG, dH, dI, dJ, dK, dL, bq, br, dM, dN, dO int32
	var dP, bs int32
	var bt, bu, dQ, dR int64
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ai
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	*(*int64)(unsafe.Add(a, uint32(B-8))) = 4294967296
	ak = 12
	l = B - ak
	*(*int32)(unsafe.Add(a, uint32(l))) = bv + 48
	*(*int32)(unsafe.Add(a, uint32(aj))) = l
	al = B - 16
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	bw = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(bw)+36)) = l
	am = *(*int32)(unsafe.Add(a, uint32(e)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(am)+60))
	*(*int32)(unsafe.Add(a, uint32(am)+60)) = al
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bz = m.G0
	b = bz - 368
	m.G0 = b
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bA + ai
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(an)+92))
	if bB == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	o = bL
c:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bM&32 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aq&3 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	if F == 0 {
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+68)))
	if bN != 1 {
		goto b
	}
	bO = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+68)) = uint8(bO)
b:
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8428261, 0)
	a = m.M
	c = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ar = G & 3
	if 2 <= uint32(ar) {
		goto o
	}
	I = G & -4
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if bS&1 != 0 {
		goto p
	}
	p = I
q:
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if bU&1 != 0 {
		goto r
	}
	as = p
s:
	bW = *(*int32)(unsafe.Add(a, uint32(as+32)))
	q = bW
f:
	r = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	bX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	bY = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	at = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if at != 0 {
		goto t
	}
	au = 0
u:
	J = au + bY
	b0 = m.G0
	f = b0 - 16
	m.G0 = f
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b1 == 59 {
		goto v
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if N != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	cc = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cc)
x:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = c - 1
	cd = Fn5435(m, e, f)
	a = m.M
	c = m.StepsLeft
	s = cd
y:
	m.G0 = f + 16
	aD = e + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	if s != 0 {
		goto z
	}
	bq = aE
	br = aD
A:
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	dM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	m.G0 = b + 368
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(dP)+60)) = bx
	if s != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
a:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ao = C & 3
	if 2 <= uint32(ao) {
		goto C
	}
	E = C & -4
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if bF&1 != 0 {
		goto D
	}
	n = E
E:
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if bH&1 != 0 {
		goto F
	}
	ap = n
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	o = bJ
	goto c
C:
	if ao == 3 {
		goto a
	}
	D = C & -4
	bC = 0
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bD&1 == bC {
		o = D
		goto c
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	o = bE & -8
	goto c
D:
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	n = bG & -8
	goto E
F:
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	ap = bI & -8
	goto G
o:
	if ar == 3 {
		goto a
	}
	H = G & -4
	bP = 0
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bQ&1 == bP {
		q = H
		goto f
	}
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	q = bR & -8
	goto f
p:
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	p = bT & -8
	goto q
r:
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	as = bV & -8
	goto s
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = bZ + 33
	goto u
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	K = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if K == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+1))
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(b3) <= uint32(av) {
		goto g
	}
	aw = K + 8
	if aw != 0 {
		goto H
	}
	L = 4
I:
	if L != 0 {
		goto J
	}
	ax = 4
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(av<<2+ax)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 20
	ay = b4 & -8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = int32(uint32(b6)>>6) & 31
	if uint32(az) <= 16 {
		goto L
	}
	aA = 25
M:
	aB = 0
	m.StepsLeft = c - 1
	b8 = Fn1633(m, e, aA&255, aB, f+8, aB)
	a = m.M
	c = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	s = b8
	goto y
H:
	L = aw
	goto I
J:
	ax = L
	goto K
L:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[18]))))
	aA = b7
	goto M
w:
	if uint32(N) <= 16 {
		goto N
	}
	aC = 25
O:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aC)
	goto x
N:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[18]))))
	aC = cb
	goto O
z:
	m.StepsLeft = c - 1
	Fn4323(m, e, g, l2)
	a = m.M
	c = m.StepsLeft
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if ce&3 == 2 {
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if cf&1 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+60))
	aF = O & 3
	if 2 <= uint32(aF) {
		goto P
	}
	Q = O & -4
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if cj&1 != 0 {
		goto Q
	}
	t = Q
R:
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if cl&1 != 0 {
		goto S
	}
	aG = t
T:
	cn = *(*int32)(unsafe.Add(a, uint32(aG+32)))
	u = cn
i:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = r
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b + 352
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = u
	cp = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if aH != 0 {
		goto U
	}
	aI = 0
V:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	R = 16
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2+R))))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aK = 32
	d = b + aK
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = d | 4
	cu = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cu)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25412100
	bt = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bt
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(aK)
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(cv)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct
	aL = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b + R
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h
	cw = 26
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aI + cp
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 360
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -64512
	aN = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aN
	aO = cs & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+339)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(base.B2i32(aJ|aO == h))
	cx = m.G0
	aP = cx - R
	m.G0 = aP
	cy = *(*int32)(unsafe.Add(a, uint32(d)+288))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+796))
	if cA != 0 {
		A = h
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+312))
	v = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(cC-16)))
	if 64 < uint32(cD) {
		A = h
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+300))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+92))
	if aQ == 0 {
		goto W
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	i = cN
e:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aT&3 != 0 {
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	aU = base.B2i32(cO != 0)
Y:
	if aU|aQ == 0 {
		goto Z
	}
	X = *(*int32)(unsafe.Add(a, uint32(S)+60))
	aV = X & 3
	if 2 <= uint32(aV) {
		goto aa
	}
	Z = X & -4
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if cT&1 != 0 {
		goto ab
	}
	x = Z
ac:
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if cV&1 != 0 {
		goto ad
	}
	aW = x
ae:
	cX = *(*int32)(unsafe.Add(a, uint32(aW+32)))
	aa = cX
j:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+296))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aX != 0 {
		goto af
	}
	aY = 0
ag:
	m.StepsLeft = c - 1
	aZ = Fn4983(m, T, i, cY-aY)
	a = m.M
	c = m.StepsLeft
	if aZ == 0 {
		A = 0
		goto d
	}
	a0 = aZ
ah:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = 1023
	a2 = int32(uint32(ab)>>11) & a1
	if a2 != a1 {
		goto ai
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c1+5))))
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if z == 0 {
		ac = y
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = c2&15 - 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if c3&8 != 0 {
		goto aj
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z+a3<<2)+44))
	a4 = c5
ak:
	a5 = int32(uint32(a4) >> 8)
	if a5 == 16777215 {
		ac = y
		goto k
	}
	a6 = a5 + 1
	if uint32(y) < uint32(a6) {
		goto al
	}
	a7 = y
am:
	ac = a7
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = c6
	ad = a8
	ba = c7
	ae = ac
an:
	bb = int32(uint32(a9)>>6) & 31
	if uint32(bb) < uint32(ae) {
		goto ao
	}
	bc = ae
ap:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ba)>>6)&31)+uint32(_consts[18]))))
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	da = *(*int32)(unsafe.Add(a, uint32(c9-16)))
	af = 0
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	bd = *(*int32)(unsafe.Add(a, uint32(db)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if be == af {
		ag = af
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if dc == 0 {
		ag = af
		goto l
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+6)))
	if dd&128 != 0 {
		goto aq
	}
	bf = 1
ar:
	ag = bf
l:
	de = (ag + c8) & 255
	k = b + 48
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	df = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bg == df {
		goto as
	}
	bh = bg
at:
	di = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dj = 141
	*(*uint8)(unsafe.Add(a, uint32(bh+di))) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = dk + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bi
	ah = bi
au:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dn == ah {
		goto av
	}
	bj = ah
aw:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+dq))) = uint8(bk)
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dr + bk
ax:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dt + 1
	m.StepsLeft = c - 1
	Fn4709(m, k, bc)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4709(m, k, da)
	a = m.M
	c = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	du = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bl == du {
		goto ay
	}
	bm = bl
az:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(bm+dx))) = uint8(de)
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dy + 1
aA:
	m.StepsLeft = c - 1
	Fn4707(m, d, base.I64_extend_i32_u(ad), 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, d, base.I64_extend_i32_u(a0), 12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = 8429268
	A = 1
d:
	m.G0 = aP + 16
	if A == 0 {
		goto aB
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+360))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+336)))
	dC = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+366)) = uint16(dC)
	m.StepsLeft = c - 1
	dD = Fn4344(m, e, b+32, dB, dA, cr, l2, 1, b+366)
	a = m.M
	c = m.StepsLeft
	if dD != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8428261
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	c = m.StepsLeft
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25412100
	bn = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if aN != bn {
		goto aD
	}
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM != bo {
		goto aF
	}
aG:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != bp {
		goto aH
	}
aI:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(b)+352))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
h:
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	*(*int64)(unsafe.Add(a, uint32(by+72))) = dQ | -498216206336
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = dL
	br = dK
	goto A
P:
	if aF == 3 {
		goto a
	}
	P = O & -4
	cg = 0
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if ch&1 == cg {
		u = P
		goto i
	}
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	u = ci & -8
	goto i
Q:
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	t = ck & -8
	goto R
S:
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	aG = cm & -8
	goto T
U:
	cq = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = cq + 33
	goto V
m:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	dF = dE + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(dF)
	goto aC
W:
	U = *(*int32)(unsafe.Add(a, uint32(S)+60))
	aR = U & 3
	if 2 <= uint32(aR) {
		goto aJ
	}
	W = U & -4
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if cH&1 != 0 {
		goto aK
	}
	w = W
aL:
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if cJ&1 != 0 {
		goto aM
	}
	aS = w
aN:
	cL = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	i = cL
	goto e
aJ:
	if aR == 3 {
		goto a
	}
	V = U & -4
	cE = 0
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if cF&1 == cE {
		i = V
		goto e
	}
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	i = cG & -8
	goto e
aK:
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	w = cI & -8
	goto aL
aM:
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	aS = cK & -8
	goto aN
X:
	aU = 0
	goto Y
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	a0 = cP + 1400
	goto ah
aa:
	if aV == 3 {
		goto a
	}
	Y = X & -4
	cQ = 0
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if cR&1 == cQ {
		aa = Y
		goto j
	}
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	aa = cS & -8
	goto j
ab:
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	x = cU & -8
	goto ac
ad:
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	aW = cW & -8
	goto ae
af:
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = cZ + 33
	goto ag
ai:
	a9 = ab
	ad = j
	ba = ab
	ae = a2
	goto an
aj:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(z+a3<<1)+36)))
	a4 = c4
	goto ak
al:
	a7 = a6
	goto am
ao:
	bc = bb
	goto ap
aq:
	bf = 2
	goto ar
aO:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = dm
	goto au
as:
	m.StepsLeft = c - 1
	dg = Fn1773(m, k, 1)
	a = m.M
	c = m.StepsLeft
	if dg == 0 {
		goto aO
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = dh
	goto at
aP:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ds)
	goto ax
av:
	m.StepsLeft = c - 1
	do = Fn1773(m, k, 1)
	a = m.M
	c = m.StepsLeft
	if do == 0 {
		goto aP
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = dp
	goto aw
aQ:
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dz)
	goto aA
ay:
	m.StepsLeft = c - 1
	dv = Fn1773(m, k, 1)
	a = m.M
	c = m.StepsLeft
	if dv == 0 {
		goto aQ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bm = dw
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 8531279
	goto m
aD:
	m.StepsLeft = c - 1
	Fn1062(m, bn)
	a = m.M
	c = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn1062(m, bo)
	a = m.M
	c = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn1062(m, bp)
	a = m.M
	c = m.StepsLeft
	goto aI
B:
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dR = *(*int64)(unsafe.Add(a, uint32(bs)+72))
	*(*int64)(unsafe.Add(a, uint32(bs)+72)) = -523986010112
	m.StepsLeft = c
	return dR
}
func Fn5292(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, bA, p, J, x, as, at, au, av, aw, ax, bB, q, X, K, y float64
	var ay, az, aA, aB, aC, aD, l, r float64
	var bC, b, bD, aE, Y, bE, e, bF, aF, d, L, aG, z, aH, aI, aJ int32
	var aK, bG, bH, N, n, aL, A, aM, aN, aO, aP, bI, s, h, bJ, aQ int32
	var aR, i, B, bK, bL, bM, aS, aT, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var C, bV, bW, aU, bX, aV, Z, aa, bY, bZ, b0, aW, b1, j, b2, aX int32
	var aY, D, b3, ab, t, ac, b4, b5, aZ, a0, b6, b7, b8, b9, ca, cb int32
	var ad, a1, cc, cd, a2, ce, cf, a3, a4, cg, ch, ci, a5, O, a6, a7 int32
	var cj, ck, a8, cl, a9, cm, cn, co, cp, cq, cr, E, cs, ct, ae, k int32
	var ba, cu, bb, cv, cw, cx, cy, cz, cA, f, af, cB, bc, cC, bd, be int32
	var cD, cE, bf, bg, cF, cG, u, g, bh, cH, cI, ag, o, cJ, bi, P int32
	var Q, cK, v, bj, ah, cL, R, ai, bk, bl, bm, cM, cN, bn, cO, cP int32
	var cQ, cR, cS, cT, cU, S, aj, cV, w, bo, ak, cW, T, al, bp, bq int32
	var br, cX, cY, bs, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, bt int32
	var am, da, bu, bv, bw, an, bx, db, dc, dd, de, df, dg, dh, F, di int32
	var dj, G, dk, dl, U, dm, dn int32
	var H, ao, I, ap, by, aq, do, bz, V, W, dp int64
	ar = float64(0)
	bC = m.G0
	b = bC - 144
	m.G0 = b
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = 8
	Y = *(*int32)(unsafe.Add(a, uint32(bD-aE)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Y+40))))
	if bF&aE != 0 {
		goto v
	}
	d = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		s = d
		h = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int64)(unsafe.Add(a, uint32(aG)))
	ao = H & -4294967296
	if ao == -523986010112 {
		N = L
		n = 0
		goto g
	}
	if ao == -541165879296 {
		goto w
	}
	if uint64(H) < 18446743528248705024 {
		goto x
	}
	if ao != -489626271744 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H))))
	if aK&2048 == 0 {
		goto m
	}
	x = base.F64_convert_i32_u(int32(uint32(aK) >> 16))
h:
	as = base.F64_convert_i32_u(d)
	if base.F64_lt(as, x) != 0 {
		goto y
	}
	at = x
z:
	ax = at
A:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = bH
	n = base.I32_trunc_sat_f64_u(ax)
g:
	if uint32(N) < 2 {
		s = d
		h = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	ap = I & -4294967296
	if ap == -523986010112 {
		s = d
		h = n
		goto b
	}
	if ap == -541165879296 {
		goto B
	}
	if uint64(I) < 18446743528248705024 {
		goto C
	}
	if ap != -489626271744 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I))))
	if aP&2048 == 0 {
		goto n
	}
	y = base.F64_convert_i32_u(int32(uint32(aP) >> 16))
i:
	ay = base.F64_convert_i32_u(d)
	if base.F64_lt(ay, y) != 0 {
		goto D
	}
	az = y
E:
	aD = az
F:
	s = base.I32_trunc_sat_f64_u(aD)
	h = n
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = s - h
	if uint32(aR) <= uint32(s) {
		goto G
	}
	i = aQ
H:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+1056))
	if bK != 0 {
		C = B
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)+72))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+56)))
	aS = *(*int32)(unsafe.Add(a, uint32(bM)+220))
	if aS == 0 {
		C = B
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if aS != bP {
		C = B
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+236))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, aT, bS)
	a = m.M
	c = m.StepsLeft
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bT == 0 {
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = bU
j:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+56)))
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+216))
	if aU == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	a4 = b + 48
K:
	m.StepsLeft = c - 1
	cg = Fn6881(m, l0, b+140, a4, 2972)
	a = m.M
	c = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = cg
	a6 = ch
	a7 = ci
L:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	if O == 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -506806140923
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	l = base.F64_convert_i32_u(i)
	if i < 0 {
		goto M
	}
	by = base.I64_extend_i32_u(i) | -541165879296
N:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	aq = base.I64_extend_i32_u(O) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	a9 = 0
	m.StepsLeft = c - 1
	cm = Fn5158(m, l0, b+40, a9)
	a = m.M
	c = m.StepsLeft
	if cm == a9 {
		goto O
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	do = *(*int64)(unsafe.Add(a, uint32(cn-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(do)
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	cq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ae = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ae == 25454080 {
		goto P
	}
	if ae == 25454032 {
		goto Q
	}
	if ae == 25454056 {
		goto R
	}
	k = E
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if cu&48 != 0 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cv != 25437567 {
		goto U
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+672))
	cy = *(*int32)(unsafe.Add(a, uint32(ba)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cx == cz {
		goto V
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+9)))
	if cA != 0 {
		u = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if f == 0 {
		u = f
		goto a
	}
	af = f & -1048576
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if cB != 0 {
		u = f
		goto a
	}
	bc = af - -64
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc+int32(uint32(f)>>6)&16380-256)))))
	bd = int32(uint32(f) >> 3)
	if int32(uint32(cC)>>(uint(bd)%32))&1 != 0 {
		u = f
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(af)+32))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)+8))))
	if cD != 0 {
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if cE == 1 {
		u = f
		goto a
	}
	bf = 1
	bg = bd&131071 + bf
	cF = 0
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc+int32(uint32(bg)>>3)&32764-256)))))
	if int32(uint32(cG)>>(uint(bg)%32))&bf == cF {
		u = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	u = f
a:
	g = u
d:
	if g != 0 {
		goto X
	}
Y:
	bh = 598
	if g == 0 {
		F = bh
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ag = *(*int32)(unsafe.Add(a, uint32(cI)))
	if base.B2i32(ag == 25454080)|base.B2i32(ag == 25454032) != 0 {
		o = g
		goto e
	}
	if ag != 25454056 {
		F = bh
		goto c
	}
	o = g
e:
	bz = *(*int64)(unsafe.Add(a, uint32(o+40)))
	if base.B2i32(bz&8 == 0) == 0 {
		goto Z
	}
	if base.B2i32(bz&128 == 0) == 0 {
		goto aa
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o == cJ {
		goto ab
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if uint32(bi) < uint32(i) {
		goto ac
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	bt = o
ad:
	am = *(*int32)(unsafe.Add(a, uint32(b)+140))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(am+40))))
	if da&8 != 0 {
		goto ae
	}
	bv = *(*int32)(unsafe.Add(a, uint32(am+24)))
	if uint32(bv) <= uint32(h) {
		goto o
	}
	bw = bv - h
	if uint32(bw) < uint32(i) {
		goto af
	}
	an = i
ag:
	if an == 0 {
		goto o
	}
	bx = 16
	db = *(*int32)(unsafe.Add(a, uint32(bt+bx)))
	dc = *(*int32)(unsafe.Add(a, uint32(am+bx)))
	base.MemoryCopy(m, db, dc+h, an)
o:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+128)))
	*(*int64)(unsafe.Add(a, uint32(dd-16))) = dp | -498216206336
	G = 1
f:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	U = G
l:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	m.G0 = b + 144
	m.StepsLeft = c
	return U
v:
	aF = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 602, aF, 1)
	a = m.M
	c = m.StepsLeft
	U = aF
	goto l
w:
	z = base.I32_wrap_i64(H)
	if 0 <= z {
		goto ah
	}
	aI = 0
	if uint32(aI-z) <= uint32(d) {
		goto ai
	}
	aJ = aI
aj:
	N = L
	n = aJ
	goto g
ah:
	if uint32(d) < uint32(z) {
		goto ak
	}
	aH = z
al:
	N = L
	n = aH
	goto g
ak:
	aH = d
	goto al
ai:
	aJ = d + z
	goto aj
am:
	au = float64(0)
	av = base.F64_add(J, base.F64_convert_i32_u(d))
	if base.F64_lt(av, au) != 0 {
		goto an
	}
	aw = av
ao:
	ax = aw
	goto A
ap:
	U = 0
	goto l
x:
	p = base.F64_reinterpret_i64(H)
aq:
	if base.F64_eq(p, float64(0)) != 0 {
		x = ar
		goto h
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		goto ar
	}
	J = base.F64_add(base.F64_trunc(p), float64(0))
as:
	if base.F64_ge(J, float64(0)) == 0 {
		goto am
	}
	x = J
	goto h
m:
	m.StepsLeft = c - 1
	bG = Fn1672(m, l0, aG, b+40)
	a = m.M
	c = m.StepsLeft
	if bG == 0 {
		goto ap
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+40))
	p = bA
	goto aq
ar:
	if base.F64_eq(p, p) != 0 {
		J = p
		goto as
	}
	x = ar
	goto h
y:
	at = as
	goto z
an:
	aw = au
	goto ao
B:
	A = base.I32_wrap_i64(I)
	if 0 <= A {
		goto at
	}
	aN = 0
	if uint32(aN-A) <= uint32(d) {
		goto au
	}
	aO = aN
av:
	s = aO
	h = n
	goto b
at:
	if uint32(d) < uint32(A) {
		goto aw
	}
	aM = A
ax:
	s = aM
	h = n
	goto b
aw:
	aM = d
	goto ax
au:
	aO = d + A
	goto av
ay:
	aA = float64(0)
	aB = base.F64_add(K, base.F64_convert_i32_u(d))
	if base.F64_lt(aB, aA) != 0 {
		goto az
	}
	aC = aB
aA:
	aD = aC
	goto F
aB:
	U = 0
	goto l
C:
	q = base.F64_reinterpret_i64(I)
aC:
	X = float64(0)
	if base.F64_eq(q, X) != 0 {
		y = X
		goto i
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		goto aD
	}
	K = base.F64_add(base.F64_trunc(q), float64(0))
aE:
	if base.F64_ge(K, float64(0)) == 0 {
		goto ay
	}
	y = K
	goto i
n:
	m.StepsLeft = c - 1
	bI = Fn1672(m, l0, aL+8, b+40)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		goto aB
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+40))
	q = bB
	goto aC
aD:
	if base.F64_eq(q, q) != 0 {
		K = q
		goto aE
	}
	y = X
	goto i
D:
	az = ay
	goto E
az:
	aC = aA
	goto aA
G:
	i = aR
	goto H
p:
	G = 0
	goto f
k:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	goto p
c:
	m.StepsLeft = c - 1
	Fn11038(m, l0, F, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto k
O:
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	goto k
q:
	O = 0
	a6 = a5
	a7 = e
	goto L
J:
	a1 = C + 72
	m.StepsLeft = c - 1
	cc = Fn6632(m, l0, a1, 27, 1)
	a = m.M
	c = m.StepsLeft
	if cc == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	ce = *(*int32)(unsafe.Add(a, uint32(a1)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+56)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cf)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 40
	if a3 == 0 {
		a5 = a2
		goto q
	}
	a4 = b + 48
	goto K
I:
	if i < 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = b + 8
	m.StepsLeft = c - 1
	Fn5282(m, b+40, l0, i, 8637760)
	a = m.M
	c = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto aH
	}
aI:
	if aa == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	bt = aa
	goto ad
aG:
	aV = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, aV, 1)
	a = m.M
	c = m.StepsLeft
	G = aV
	goto f
aH:
	aW = 0
	b1 = m.G0
	j = b1 - 16
	m.G0 = j
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aX = *(*int32)(unsafe.Add(a, uint32(b2)+88))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+248))
	*(*int32)(unsafe.Add(a, uint32(aX)+248)) = aW
	if aY == aW {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(Z)))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+1100))
	if 1 < b3 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)+160))
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = ab + 1
	t = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+84))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1304)))
	if b4 != 0 {
		ad = ab
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if b5 == 4 {
		ad = ab
		goto s
	}
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+1304)) = uint8(aZ)
	a0 = 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t + a0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+88))
	m.StepsLeft = c - 1
	Fn5501(m, b7, t, j+a0)
	a = m.M
	c = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(ac)+1304)) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(D)+160))
	ad = cb - aZ
s:
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = ad
r:
	m.G0 = j + 16
	goto aI
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 40
	a5 = cd
	goto q
M:
	by = base.I64_reinterpret_f64(l)
	goto N
P:
	o = E
	goto e
Q:
	o = E
	goto e
R:
	o = E
	goto e
T:
	g = k
	goto d
U:
	g = k
	goto d
V:
	g = k
	goto d
W:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	g = f
	goto d
X:
	if k != g {
		k = g
		goto S
	}
	goto Y
Z:
	F = 602
	goto c
aa:
	F = 603
	goto c
ab:
	F = 599
	goto c
ac:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	P = 0
	Q = b + 40
	r = base.F64_convert_i32_u(bi)
	cK = m.G0
	v = cK - 16
	m.G0 = v
	if base.B2i32(base.F64_ge(r, float64(-2.147483648e+09)) == P)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(r)&9223372036854775807))|(base.B2i32(base.F64_le(r, float64(2.147483647e+09)) == P)|base.F64_ne(r, base.F64_trunc(r))) == P {
		goto aJ
	}
	cP = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cP&1 != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	cQ = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if cQ == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[19])) = 6
	*(*int64)(unsafe.Add(a, _consts[20])) = 94489280506
	cR = 101
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(cR)
	*(*int32)(unsafe.Add(a, _consts[22])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[23])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[24])) = 9
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
t:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	m.StepsLeft = c - 1
	Fn10886(m, r, v+4)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(cS+cT))) = uint8(cU)
aK:
	m.G0 = v + 16
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	S = b + 8
	aj = 0
	cV = m.G0
	w = cV - 16
	m.G0 = w
	if base.B2i32(base.F64_ge(l, float64(-2.147483648e+09)) == aj)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l)&9223372036854775807))|(base.B2i32(base.F64_le(l, float64(2.147483647e+09)) == aj)|base.F64_ne(l, base.F64_trunc(l))) == aj {
		goto aL
	}
	c0 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if c0&1 != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	c1 = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if c1 == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[19])) = 6
	*(*int64)(unsafe.Add(a, _consts[20])) = 94489280506
	c2 = 101
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(c2)
	*(*int32)(unsafe.Add(a, _consts[22])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[23])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[24])) = 9
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
u:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	m.StepsLeft = c - 1
	Fn10886(m, l, w+4)
	a = m.M
	c = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c3+c4))) = uint8(c5)
aM:
	m.G0 = w + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	m.StepsLeft = c - 1
	Fn11038(m, l0, 600, b, 1)
	a = m.M
	c = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	G = P
	goto f
aJ:
	bj = b + 71
	ah = base.I32_trunc_sat_f64_s(r)
	if 0 <= ah {
		goto aN
	}
	cL = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(cL)
	R = 0 - ah
	ai = b + 41
aO:
	bk = bj - ai
	if bk <= 9 {
		goto aP
	}
aQ:
	m.StepsLeft = c - 1
	cN = Fn622(m, ai, R)
	a = m.M
	c = m.StepsLeft
	bn = cN
aR:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(cO)
	goto aK
aN:
	R = ah
	ai = Q
	goto aO
aP:
	bl = 1
	bm = int32(uint32((32-base.I32_clz(R|bl))*1233) >> 12)
	cM = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[26])))
	if bk < bm-base.B2i32(uint32(R) < uint32(cM))+bl {
		bn = bj
		goto aR
	}
	goto aQ
aL:
	bo = b + 39
	ak = base.I32_trunc_sat_f64_s(l)
	if 0 <= ak {
		goto aS
	}
	cW = 45
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cW)
	T = 0 - ak
	al = b + 9
aT:
	bp = bo - al
	if bp <= 9 {
		goto aU
	}
aV:
	m.StepsLeft = c - 1
	cY = Fn622(m, al, T)
	a = m.M
	c = m.StepsLeft
	bs = cY
aW:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(cZ)
	goto aM
aS:
	T = ak
	al = S
	goto aT
aU:
	bq = 1
	br = int32(uint32((32-base.I32_clz(T|bq))*1233) >> 12)
	cX = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[26])))
	if bp < br-base.B2i32(uint32(T) < uint32(cX))+bq {
		bs = bo
		goto aW
	}
	goto aV
ae:
	bu = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 602, bu, 1)
	a = m.M
	c = m.StepsLeft
	G = bu
	goto f
af:
	an = bw
	goto ag
}
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dX, c, dY, bq, br, bs, u, ao, bt, ap, bu, aq, bv, bw, bx int32
	var h, by, z, bz, bA, dZ, d0, d1, bB, d2, d3, d4, d5, bC, ar, d6 int32
	var A, bD, bE, L, bF, N, as, bG, bH, at, d7, bI, bJ, bK, bL, O int32
	var au, av, d8, bM, bN, bO, bP, B, aw, d9, ea, bQ, bR, bS, bT, bU int32
	var ax, ay, bV, bW, az, aA, aB, aC, aD, eb, bX, bY, bZ, b0, i, b1 int32
	var C, b2, b3, ec, ed, ee, b4, ef, eg, eh, ei, b5, aE, ej, D, b6 int32
	var b7, P, b8, Q, aF, b9, ca, aG, ek, cb, cc, cd, ce, R, aH, aI int32
	var el, cf, cg, ch, ci, E, aJ, em, aK, en, p, aL, eo, ep, q, aM int32
	var eq, aN, aO, er, v, r, g, S, es, T, cj, et, eu, ck, cl, aP int32
	var aQ, cm, aR, cn, co, cp, cq, aS, cr, cs, aT, ct, aU, aV, cu, ev int32
	var ew, ex, cv, cw, ey, ez, cx, cy, eA, aW, cz, cA, eB, cB, cC, aX int32
	var aY, cD, aZ, cE, cF, cG, cH, a0, cI, cJ, a1, cK, a2, a3, cL, eC int32
	var w, d, x, eD, eE, eF, U, cM, cN, V, a4, eG, cO, cP, eH, cQ int32
	var eI, W, X, a5, cR, eJ, eK, eL, e, cS, eM, eN, a6, eO, f, cT int32
	var cU, Y, a7, cV, cW, Z, y, F, j, eP, eQ, eR, eS, cX, cY, eT int32
	var cZ, c0, a8, n, eU, eV, a9, eW, eX, eY, c1, c2, eZ, ba, e0, e1 int32
	var e2, c3, aa, e3, c4, bb, c5, bc, c6, bd, c7, e4, c8, c9, da, db int32
	var k, e5, s, e6, e7, e8, e9, fa, fb, fc, dc, fd, fe, ff, fg, fh int32
	var be, fi, fj, ab, fk, dd, de, fl, fm, fn, fo, fp, fq, bf, ac, t int32
	var fr, fs, ft, fu, df, dg, fv, dh, di, bg, l, dj, dk, dl, ad, bh int32
	var fw, dm, dn, do, dp, fx, ae, bi, fy, dq, dr, ds, fz, bj, fA, fB int32
	var fC, af, fD, dt, fE, G, du, H, fF, ag, dv, dw, bk, fG, dx, fH int32
	var fI, dy, fJ, dz, fK, o, dA, ah, ai, bl, dB, dC, bm, aj, fL, dD int32
	var dE, dF, dG, bn, dH, dI, dJ, dK, bo, ak, dL, fM, dM, dN, fN, dO int32
	var dP, dQ, dR, I, fO, dS, fP, fQ, fR, fS, al, fT, J int32
	var fU, fV, dT, fW, dU, fX, fY, fZ, bp, f0, am, dV, f1, dW, f2, f3 int64
	var f4, f5, an int64
	_, _, _, _, _, _, _, _, _, _, _ = eL, eP, eQ, eR, e3, fd, fi, fr, fs, ft, fC
	K = 0
	dX = m.G0
	c = dX - 48
	m.G0 = c
	if l2 != 0 {
		goto K
	}
	u = -2
L:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto M
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ap = int32(uint32(u) >> (uint(bt) % 32))
	bu = 2
	aq = ao + ap<<(uint(bu)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
	bv = 32 - bt
	bw = ao + int32(1)<<(uint(bv)%32)<<(uint(bu)%32) + ap*28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bx == 0 {
		goto N
	}
	if u == bx&-2 {
		goto O
	}
	bQ = bv
P:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bR)
	bS = -1
	fZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bT = ap
	bU = bR
	ax = 1
	ay = aq
	bp = fZ
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = c + 24
	if bU != 0 {
		az = bV
		am = bp
		aA = 1
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bW == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW | 1
	az = c + 32
	am = bp
	aA = 0
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = (bT + ax) & int32(int64(bS<<(uint(bQ)%32))^int64(bS))
	aD = aB + aC<<2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aD
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aB != 0 {
		goto S
	}
	bX = 0
T:
	bY = aB + bX<<2 + aC*28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bZ == 0 {
		aK = az
		goto q
	}
	if bZ&-2 != u {
		goto e
	}
	b0 = c + 32
	i = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i == l2 {
		aK = b0
		goto q
	}
	b1 = 0
	if base.B2i32(l2 == b1)|base.B2i32(i == b1) != 0 {
		goto e
	}
	C = 0
	b2 = i & -1048576
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 == C {
		goto U
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i-8)))
	b4 = ee & 3
V:
	if b4 != 0 {
		goto r
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+4)))
	if eg&16 == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dV = *(*int64)(unsafe.Add(a, uint32(eh-8)))
	if 1 < uint64(dV) {
		dW = dV
		goto s
	}
	aJ = 0
t:
	if aJ == 0 {
		goto e
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	em = Fn1423(m, l2, c)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto W
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(c)))
	if f2 != f3 {
		goto e
	}
	aK = b0
q:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	f4 = *(*int64)(unsafe.Add(a, uint32(aK)))
	an = f4
u:
	aN = base.I32_wrap_i64(int64(uint64(an) >> 32))
	aO = base.I32_wrap_i64(an)
	if aO == 0 {
		goto X
	}
	er = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1 < uint32(er) {
		e = aO
		goto Y
	}
	v = aN
	r = aO
	g = u
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	es = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	T = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if uint32(g) < 2 {
		W = r
		X = S
		goto j
	}
	if r == 0 {
		goto Z
	}
	ew = *(*int32)(unsafe.Add(a, uint32(v)))
	if ew == 1 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	cx = 32 - ez
	cy = int32(1) << (uint(cx) % 32)
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eA != 0 {
		goto ab
	}
	aW = 0
ac:
	if uint32(cw+ey) < uint32(int32(uint32(aW*3)>>2)) {
		w = v
		d = r
		x = g
		goto b
	}
	cz = 2
	if uint32(cw) < uint32(int32(uint32(aW)>>(uint(cz)%32))) {
		goto ad
	}
	cA = cy
ae:
	m.StepsLeft = b - 1
	eB = Fn5309(m, l0, cA, 1)
	a = m.M
	b = m.StepsLeft
	if eB == 2 {
		W = r
		X = S
		goto j
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	cC = 32 - cB
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = int32(uint32(g) >> (uint(cB) % 32))
	cD = 2
	aZ = aX + aY<<(uint(cD)%32)
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(cE) < uint32(cD) {
		goto af
	}
	cG = -1
	cH = aZ
	a0 = 1
	cI = cE
	cJ = aY
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI | a1
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = (a0 + cJ) & int32(int64(cG<<(uint(cC)%32))^int64(cG))
	a3 = cK + a2<<2
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(a1) < uint32(cL) {
		cH = a3
		a0 = a0 + a1
		cI = cL
		cJ = a2
		goto ag
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = a3
	d = cK + int32(1)<<(uint(32-eC)%32)<<2 + a2*28
	x = g
b:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eF
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T == U {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
v:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eH
	cQ = 1
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eI + cQ
	W = d
	X = cQ
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = 0
	if base.B2i32(a5 == T)|base.B2i32(a5 == cR) == cR {
		goto ai
	}
aj:
	if X == 0 {
		goto w
	}
	e = W
Y:
	cS = l3 & -1048576
	eM = *(*int32)(unsafe.Add(a, uint32(cS)))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if eO == a6 {
		goto ak
	}
	dt = a6
al:
	fE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(fE+dt<<2))) = l3
	G = 1
	du = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = du + G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	fF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if fF == 0 {
		goto am
	}
an:
	if base.B2i32(eM == 0)|base.B2i32(uint32(eN) < uint32(a6)) != 0 {
		J = G
		goto f
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if fJ != 1 {
		J = G
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dz == fK {
		goto ao
	}
	dS = dz
ap:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(fP+dS<<2))) = l2
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fQ + 1
	J = G
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return J
w:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto f
K:
	m.StepsLeft = b - 1
	dY = Fn1423(m, l2, c)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		v = K
		r = K
		g = K
		goto i
	}
	bq = -2
	fU = *(*int64)(unsafe.Add(a, uint32(c)))
	br = base.I32_wrap_i64(fU) * -1640531527
	if uint32(br) <= 1 {
		goto aq
	}
	bs = br & bq
ar:
	u = bs
	goto L
aq:
	bs = bq
	goto ar
M:
	v = K
	r = 0
	g = u
	goto i
N:
	fV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	an = fV
	goto u
as:
	ep = m.G0
	q = ep - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8524949
	aM = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, aM, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	eq = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, eq, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aM
	base.Wasm_trap_unreachable()
	for {
	}
x:
	f5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	an = f5
	goto u
O:
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	if h == l2 {
		goto x
	}
	by = 0
	if base.B2i32(l2 == by)|base.B2i32(h == by) != 0 {
		goto y
	}
	z = 0
	bz = h & -1048576
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == z {
		goto at
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	bB = d1 & 3
au:
	if bB != 0 {
		goto z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+4)))
	if d3&16 == 0 {
		goto z
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dT = *(*int64)(unsafe.Add(a, uint32(d4-8)))
	if 1 < uint64(dT) {
		dU = dT
		goto A
	}
	aw = 0
B:
	if aw == 0 {
		goto y
	}
	fX = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	d9 = Fn1423(m, l2, c)
	a = m.M
	b = m.StepsLeft
	if d9 == 0 {
		goto as
	}
	fY = *(*int64)(unsafe.Add(a, uint32(c)))
	if fX == fY {
		goto x
	}
y:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bQ = 32 - ea
	goto P
c:
	aw = B
	goto B
A:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = dU
	B = 1
	goto c
z:
	if bA != 0 {
		goto av
	}
	bC = bz + 32
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(bC)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+1724))
	if d6 == 0 {
		goto ax
	}
	A = *(*int32)(unsafe.Add(a, uint32(ar)+1720))
	bD = -2
	bE = h * -480352335
	if uint32(bE) <= 1 {
		goto ay
	}
	L = bE & bD
az:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1712)))
	N = int32(uint32(L) >> (uint(bF) % 32))
	as = *(*int32)(unsafe.Add(a, uint32(A+N<<2)))
	if as == 0 {
		B = z
		goto c
	}
	bG = 32 - bF
	if A != 0 {
		goto aA
	}
	bH = 0
aB:
	at = A + bH<<2
	if L == as&-2 {
		goto aC
	}
aD:
	bI = -1
	bJ = int32(int64(bI<<(uint(bG)%32)) ^ int64(bI))
	bK = bJ & (N + 1)
	bL = *(*int32)(unsafe.Add(a, uint32(A+bK<<2)))
	if bL == 0 {
		B = z
		goto c
	}
	O = bK
	au = bL
	av = 2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == au&-2 {
		goto aF
	}
aG:
	bM = (O + av) & bJ
	bN = *(*int32)(unsafe.Add(a, uint32(A+bM<<2)))
	if bN != 0 {
		O = bM
		au = bN
		av = av + 1
		goto aE
	}
	B = z
	goto c
at:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ<<2)+uint32(_consts[28])))
	bB = d0
	goto au
av:
	d5 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	bC = d5 & -4
	goto aw
ax:
	aw = 0
	goto B
ay:
	L = bD
	goto az
aA:
	bH = int32(1) << (uint(bG) % 32)
	goto aB
C:
	if uint32(bP) < 2 {
		B = z
		goto c
	}
	fW = *(*int64)(unsafe.Add(a, uint32(at+bO<<4)+8))
	dU = fW
	goto A
aC:
	d7 = *(*int32)(unsafe.Add(a, uint32(at+N<<4)))
	if d7 == h {
		bO = N
		bP = as
		goto C
	}
	goto aD
aF:
	d8 = *(*int32)(unsafe.Add(a, uint32(at+O<<4)))
	if d8 == h {
		bO = O
		bP = au
		goto C
	}
	goto aG
R:
	f0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	az = bV
	am = f0
	aA = 1
	goto p
S:
	bX = int32(1) << (uint(32-eb) % 32)
	goto T
e:
	bT = aC
	bU = aA
	ax = ax + 1
	ay = aD
	bp = am
	goto Q
W:
	en = m.G0
	p = en - 1056
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8524949
	aL = p + 32
	m.StepsLeft = b - 1
	Fn3720(m, aL, 8452071, p+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	eo = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, eo, 8631474, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aL
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = E
	goto t
s:
	*(*int64)(unsafe.Add(a, uint32(c+40))) = dW
	E = 1
	goto d
r:
	if b3 != 0 {
		goto aH
	}
	b5 = b2 + 32
aI:
	aE = *(*int32)(unsafe.Add(a, uint32(b5)))
	ej = *(*int32)(unsafe.Add(a, uint32(aE)+1724))
	if ej == 0 {
		goto aJ
	}
	D = *(*int32)(unsafe.Add(a, uint32(aE)+1720))
	b6 = -2
	b7 = i * -480352335
	if uint32(b7) <= 1 {
		goto aK
	}
	P = b7 & b6
aL:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1712)))
	Q = int32(uint32(P) >> (uint(b8) % 32))
	aF = *(*int32)(unsafe.Add(a, uint32(D+Q<<2)))
	if aF == 0 {
		E = C
		goto d
	}
	b9 = 32 - b8
	if D != 0 {
		goto aM
	}
	ca = 0
aN:
	aG = D + ca<<2
	if P == aF&-2 {
		goto aO
	}
aP:
	cb = -1
	cc = int32(int64(cb<<(uint(b9)%32)) ^ int64(cb))
	cd = cc & (Q + 1)
	ce = *(*int32)(unsafe.Add(a, uint32(D+cd<<2)))
	if ce == 0 {
		E = C
		goto d
	}
	R = cd
	aH = ce
	aI = 2
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == aH&-2 {
		goto aR
	}
aS:
	cf = (R + aI) & cc
	cg = *(*int32)(unsafe.Add(a, uint32(D+cf<<2)))
	if cg != 0 {
		R = cf
		aH = cg
		aI = aI + 1
		goto aQ
	}
	E = C
	goto d
U:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec<<2)+uint32(_consts[28])))
	b4 = ed
	goto V
aH:
	ei = *(*int32)(unsafe.Add(a, uint32(i-8)))
	b5 = ei & -4
	goto aI
aJ:
	aJ = 0
	goto t
aK:
	P = b6
	goto aL
aM:
	ca = int32(1) << (uint(b9) % 32)
	goto aN
D:
	if uint32(ci) < 2 {
		E = C
		goto d
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(aG+ch<<4)+8))
	dW = f1
	goto s
aO:
	ek = *(*int32)(unsafe.Add(a, uint32(aG+Q<<4)))
	if ek == i {
		ch = Q
		ci = aF
		goto D
	}
	goto aP
aR:
	el = *(*int32)(unsafe.Add(a, uint32(aG+R<<4)))
	if el == i {
		ch = R
		ci = aH
		goto D
	}
	goto aS
X:
	v = aN
	r = 0
	g = u
	goto i
Z:
	cj = 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	eu = Fn5309(m, l0, cj<<(uint(32-et)%32), cj)
	a = m.M
	b = m.StepsLeft
	if eu == 2 {
		W = 0
		X = S
		goto j
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	cl = 32 - ck
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = int32(uint32(g) >> (uint(ck) % 32))
	cm = 2
	aR = aP + aQ<<(uint(cm)%32)
	cn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(cn) < uint32(cm) {
		goto aT
	}
	cp = -1
	cq = aR
	aS = 1
	cr = cn
	cs = aQ
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr | aT
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = (aS + cs) & int32(int64(cp<<(uint(cl)%32))^int64(cp))
	aV = ct + aU<<2
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(aT) < uint32(cu) {
		cq = aV
		aS = aS + aT
		cr = cu
		cs = aU
		goto aU
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = aV
	d = ct + int32(1)<<(uint(32-ev)%32)<<2 + aU*28
	x = g
	goto b
aT:
	if aP != 0 {
		goto aV
	}
	co = 0
aW:
	w = aR
	d = aP + co<<2 + aQ*28
	x = g
	goto b
aV:
	co = int32(1) << (uint(cl) % 32)
	goto aW
aa:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ex - cv
	w = v
	d = r
	x = g | cv
	goto b
ab:
	aW = cy
	goto ac
ad:
	cA = cz << (uint(cx) % 32)
	goto ae
af:
	if aX != 0 {
		goto aX
	}
	cF = 0
aY:
	w = aZ
	d = aX + cF<<2 + aY*28
	x = g
	goto b
aX:
	cF = int32(1) << (uint(cC) % 32)
	goto aY
ah:
	cM = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cN == 0 {
		goto v
	}
	V = U
	a4 = cM
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	*(*int32)(unsafe.Add(a, uint32(a4))) = eG
	cO = 4
	cP = V + cO
	if uint32(cP) < uint32(U+cN<<2) {
		V = cP
		a4 = a4 + cO
		goto aZ
	}
	goto v
ai:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eJ)+48)), base.Ui32(eK<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	f = e + 4
	cT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cU = e + 20
	if cT == cU {
		Z = 2
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y == 0 {
		Z = 1
		goto E
	}
	if 268435455 < uint32(Y) {
		af = 0
		goto g
	}
	a7 = 1
	cV = 3
	cW = Y << (uint(cV) % 32)
	Z = Y<<(uint(a7)%32) | base.B2i32(uint32(cV) < uint32(a7<<(uint(0-base.I32_clz(cW-a7))%32)-cW))
E:
	y = Z << 2
	m.StepsLeft = b - 1
	F = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if F != 0 {
		goto a0
	}
	ab = 0
	fk = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fk+172)))
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	fl = *(*int32)(unsafe.Add(a, uint32(de)+68))
	if dd != fl {
		bf = ab
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(dd)+112))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+968))
	if fn != 0 {
		bf = ab
		goto k
	}
	m.StepsLeft = b - 1
	Fn3511(m, de+832)
	a = m.M
	b = m.StepsLeft
	switch ab {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if af == 0 {
		goto w
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dt = fD
	goto al
a:
	if cT == cU {
		goto a4
	}
	do = 0
	if l == do {
		af = do
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fx == 0 {
		goto a5
	}
	ae = dp
	bi = l
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy
	dq = 4
	dr = ae + dq
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(dr) < uint32(ds+fz<<2) {
		ae = dr
		bi = bi + dq
		goto a6
	}
	bj = ds
a7:
	if bj == 0 {
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(fA)+48)), base.Ui32(fB<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	af = 1
	goto g
a0:
	eP = 48
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	eR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(y)))
	eS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(eS) < uint32(cX) {
		goto a8
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	eT = *(*int32)(unsafe.Add(a, uint32(cY)+968))
	if eT != 0 {
		goto a9
	}
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if c0 == -1 {
		goto ba
	}
	a8 = c0
bb:
	if uint32(cZ) < uint32(a8) {
		goto bc
	}
	n = cY + 832
	eU = 5
	eV = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(eV+172)))
	eW = *(*int32)(unsafe.Add(a, uint32(a9)+112))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+968))
	if eX != 0 {
		goto m
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	c1 = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(c1)
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(c1)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(cZ) | base.I64_extend_i32_u(a8)<<32
	if eY == c2 {
		goto bd
	}
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2316)) = uint8(ff)
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if fg != 99 {
		goto m
	}
be:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(eU))
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	be = *(*int32)(unsafe.Add(a, uint32(fh)+68))
	fi = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(be)+1260)), base.Ui32(int32(2))))
	fj = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(be)+1276)), uint32(fj))
	m.StepsLeft = b - 1
	Fn7353(m, be)
	a = m.M
	b = m.StepsLeft
m:
	l = F
	goto a
a8:
	l = F
	goto a
a9:
	l = F
	goto a
ba:
	a8 = cX
	goto bb
bc:
	l = F
	goto a
bd:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(eZ)+68))
	if ba != a9 {
		goto F
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a9)+112))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+968))
	if e1&-2 == 2 {
		goto F
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e2)+3668)) = uint8(c3)
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	e3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aa)+4020)), base.Ui32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)+944))
	if c4 == 0 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+940))
	c5 = c4 << 2
	bc = c5 - 4
	c6 = 28
	if bc&c6 != c6 {
		goto bf
	}
	db = bb
bg:
	if uint32(bc) < 28 {
		goto G
	}
	k = db
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(e5)+2316)) = uint8(s)
	e6 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*uint8)(unsafe.Add(a, uint32(e6)+2316)) = uint8(s)
	e7 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*uint8)(unsafe.Add(a, uint32(e7)+2316)) = uint8(s)
	e8 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*uint8)(unsafe.Add(a, uint32(e8)+2316)) = uint8(s)
	e9 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*uint8)(unsafe.Add(a, uint32(e9)+2316)) = uint8(s)
	fa = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*uint8)(unsafe.Add(a, uint32(fa)+2316)) = uint8(s)
	fb = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*uint8)(unsafe.Add(a, uint32(fb)+2316)) = uint8(s)
	fc = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*uint8)(unsafe.Add(a, uint32(fc)+2316)) = uint8(s)
	dc = k + 32
	if dc != bb+c5 {
		k = dc
		goto bh
	}
G:
	fd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+4020)), base.Ui32(int32(1))))
	fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if fe == 99 {
		goto be
	}
	goto m
F:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bd = bb
	c7 = 0 - (int32(uint32(bc)>>2)+1)&7
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e4)+2316)) = uint8(c8)
	c9 = bd + 4
	da = c7 + c8
	if da != 0 {
		bd = c9
		c7 = da
		goto bi
	}
	db = c9
	goto bg
n:
	if ac == 0 {
		l = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	fr = 48
	fs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	ft = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(y)))
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	df = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if uint32(fu) < uint32(df) {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	fv = *(*int32)(unsafe.Add(a, uint32(dg)+968))
	if fv != 0 {
		goto o
	}
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	di = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if di == -1 {
		goto bj
	}
	bg = di
bk:
	if uint32(dh) < uint32(bg) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3485(m, dg+832, t, 5, dh, bg)
	a = m.M
	b = m.StepsLeft
o:
	l = ac
	goto a
k:
	ac = bf
	goto n
a1:
	m.StepsLeft = b - 1
	fq = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	bf = fq
	goto k
a3:
	m.StepsLeft = b - 1
	fp = Fn1064(m, ab, y)
	a = m.M
	b = m.StepsLeft
	ac = fp
	goto n
a2:
	m.StepsLeft = b - 1
	fo = Fn1063(m, y, 1)
	a = m.M
	b = m.StepsLeft
	ac = fo
	goto n
bj:
	bg = df
	goto bk
a4:
	dj = 0
	if l == dj {
		af = dj
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dk == 0 {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = dl
	bh = l
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = fw
	dm = 4
	dn = ad + dm
	if uint32(dn) < uint32(dl+dk<<2) {
		ad = dn
		bh = bh + dm
		goto bl
	}
	goto l
a5:
	bj = dp
	goto a7
bm:
	fS = m.G0
	al = fS - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(al))) = ag
	m.StepsLeft = b - 1
	fT = Fn10873(m, 8584077, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = fT
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if du != ag {
		goto bn
	}
	dy = H
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dy
	goto an
bn:
	if uint32(H) <= uint32(ag) {
		goto bm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dw = 2
	bk = dv + ag<<(uint(dw)%32)
	fG = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	dx = dv + H<<(uint(dw)%32) - 4
	fH = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = fH
	*(*int32)(unsafe.Add(a, uint32(dx))) = fG
	fI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dy = fI + 1
	goto bo
bp:
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(fR)
	J = G
	goto f
ao:
	o = l0 + 32
	dA = 0
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah != 4 {
		goto bq
	}
	m.StepsLeft = b - 1
	bl = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto br
	}
	dB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dB != 0 {
		goto bs
	}
H:
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	I = dF
h:
	if I == 0 {
		goto bp
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dS = fO
	goto ap
I:
	I = dR
	goto h
J:
	m.StepsLeft = b - 1
	Fn1062(m, dO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	dR = 1
	goto I
bt:
	bn = 1
	dH = 0
	dI = 3
	dJ = ai << (uint(dI) % 32)
	dK = ai<<(uint(bn)%32) | base.B2i32(uint32(dI) < uint32(bn<<(uint(dH-base.I32_clz(dJ-bn))%32)-dJ))
	m.StepsLeft = b - 1
	bo = Fn1061(m, dK<<2)
	a = m.M
	b = m.StepsLeft
	if bo == dH {
		dR = dA
		goto I
	}
	ak = dA
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = ah + ak
	fM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	*(*int32)(unsafe.Add(a, uint32(ak+bo))) = fM
	dM = ak + 4
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	fN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(ah+dM) < uint32(dN+fN<<2) {
		ak = dM
		goto bu
	}
	dO = dN
	dP = bo
	dQ = dK
	goto J
bv:
	m.StepsLeft = b - 1
	dG = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if dG != 0 {
		dO = ah
		dP = dG
		dQ = 1
		goto J
	}
	I = 0
	goto h
bq:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ai == 0 {
		goto bv
	}
	if uint32(ai) < 268435456 {
		goto bt
	}
	I = 0
	goto h
br:
	I = 0
	goto h
bs:
	dC = 4
	bm = bl
	aj = dC
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = fL
	dD = 4
	dE = aj + dD
	if uint32(dE) < uint32(dB<<2+dC) {
		bm = bm + dD
		aj = dE
		goto bw
	}
	goto H
	goto H
}
func Fn5881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b7, b, aw, b8, ax, x, b9, ca, H, cb, cc, cd, ce, cf, ay, I int32
	var az, cg, ch, aA, aB, ci, cj, aC, ck, cl, f, d, aD, cm, J, cn int32
	var co, g, n, cp, cq, aE, cr, cs, ct, cu, cv, cw, cx, aF, cy, aG int32
	var aH, aI, cz, cA, aJ, cB, aK, aL, K, L, cC, h, cD, aM, N, aN int32
	var aO, aP, O, cE, cF, aQ, cG, cH, aR, cI, cJ, cK, cL, aS, P, cM int32
	var cN, cO, aT, j, cP, Q, R, aU, aV, k, aW, cQ, aX, cR, cS, aY int32
	var cT, cU, cV, aZ, a0, S, a1, e, T, cW, cX, cY, o, cZ, U, a2 int32
	var a3, c0, y, a4, c1, c2, c3, a5, a6, a7, V, a8, W, a9, l, ba int32
	var c4, p, z, X, bb, bc, bd, A, be, bf, Y, Z, aa, c5, c6, c7 int32
	var c8, c9, bg, bh, bi, ab, ac, bj, ad, bk, bl, da, ae, q, af, bm int32
	var B, bn, bo, ag, ah, ai, db, dc, dd, de, df, dg, bp, aj, bq, r int32
	var dh, br, bs, di, ak, bt, bu, bv, dj, bw, bx, by, bz, bA, C, bB int32
	var bC, bD, al, bE, bF, bG, am, bH, an, ao, bI, dk, bJ, bK, bL, bM int32
	var D, dl, bN, bO, bP, bQ, bR, E, bS, bT, bU, ap, bV, bW, bX, aq int32
	var bY, ar, as, bZ, dm, b0, s, t, dn, do, at, b1, dp, dq, b2, b3 int32
	var b4, dr, ds, dt, du, i int32
	var b5, dv, u, dw, dx, dy, au, av, dz, dA, F, v, dB, w, G, b6 int64
	_ = cM
	b7 = m.G0
	b = b7 - 112
	m.G0 = b
	if uint32(l3) < 2 {
		f = l3
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if b8&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 12
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	m.StepsLeft = c - 1
	cf = Fn1423(m, l3, b+40)
	a = m.M
	c = m.StepsLeft
	if cf == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if az&1 == 0 {
		goto r
	}
	aC = ay
s:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	f = aC
a:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	aD = d + 2096
	m.StepsLeft = c - 1
	Fn5887(m, b - -64, aD, b+40)
	a = m.M
	c = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b5 = *(*int64)(unsafe.Add(a, uint32(cm)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(co) < 2 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	if g == 0 {
		goto e
	}
	n = g & -1048576
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if cp == 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g-8)))
	aE = cq & -4
u:
	cr = *(*int32)(unsafe.Add(a, uint32(aE)))
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cr)+8))))
	if cs != 0 {
		goto v
	}
	aF = n - -64
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF+int32(uint32(g)>>6)&16380-256)))))
	aG = int32(uint32(g) >> 3)
	if int32(uint32(cy)>>(uint(aG)%32))&1 != 0 {
		goto e
	}
	aH = 1
	aI = aG&131071 + aH
	cz = 0
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF+int32(uint32(aI)>>3)&32764-256)))))
	if int32(uint32(cA)>>(uint(aI)%32))&aH == cz {
		goto e
	}
	aJ = 7
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(cB<<2)+uint32(_consts[0])))
	if uint32(aJ) <= uint32(aK) {
		goto w
	}
	aL = aK
x:
	K = g | aL
	L = 0
	cC = m.G0
	h = cC - 16
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(L)
	cD = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cD+172)))
	if aM != 0 {
		goto y
	}
	aP = L
z:
	O = K & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if cE == 0 {
		goto A
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K&-8-8)))
	aQ = cF & -4
B:
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	if cH != 1 {
		goto C
	}
	aS = aP
D:
	if aS == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if P == 0 {
		goto j
	}
	cM = 8
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	cO = cN - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+8)), uint32(cO))
j:
	m.G0 = h + 16
e:
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(f) < 2 {
		i = j
		goto b
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if cP&32 != 0 {
		i = j
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aU = R & 3
	aV = 0
	if base.B2i32(aU == 1)|base.B2i32(aU == aV)&base.B2i32(R != aV) != 0 {
		i = j
		goto b
	}
	if R == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j | 2
	i = j
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return i
k:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	du = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	i = 0
	goto b
p:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ax&3 != 2 {
		f = l3
		goto a
	}
	x = ax & -4
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if int32(uint32(b9)>>6)&31 != l4 {
		f = l3
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ca != l5 {
		f = l3
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if l1 != cb {
		f = l3
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cc != l2 {
		f = l3
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cd != l3 {
		f = l3
		goto a
	}
	i = x
	goto b
q:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto k
r:
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aB = 31
	m.StepsLeft = c - 1
	ci = Fn5878(m, l0, b+72, az|1, ch, int32(uint32(aA)>>6)&(aA<<27>>(uint(aB)%32))&aB)
	a = m.M
	c = m.StepsLeft
	if ci == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = cj
	goto s
i:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	m.StepsLeft = c - 1
	aZ = Fn5879(m, l0, l1, l2, b+36)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	if aZ == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25456084
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l4
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	a1 = b + 40
	m.StepsLeft = c - 1
	e = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if e == S {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+88)))
	cW = *(*int32)(unsafe.Add(a, uint32(b+92)))
	cX = *(*int32)(unsafe.Add(a, uint32(b+104)))
	cY = *(*int32)(unsafe.Add(a, uint32(b+96)))
	o = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	U = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a2 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(U))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cX
	a3 = T | cW<<6 | 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c0+5))))
	if o == a2 {
		W = y
		goto l
	}
	a4 = T&15 - 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if c1&8 != 0 {
		goto H
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o+a4<<2)+44))
	a5 = c3
I:
	a6 = int32(uint32(a5) >> 8)
	if a6 == 16777215 {
		W = y
		goto l
	}
	a7 = a6 + 1
	if uint32(y) < uint32(a7) {
		goto J
	}
	V = y
K:
	if 1023 <= uint32(V) {
		goto L
	}
	a8 = V
M:
	W = a8
l:
	a9 = W<<11 | a3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9
	if T != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	if base.B2i32(l == 25358736)|base.B2i32(l == 25498992)|(base.B2i32(l == 25455664)|base.B2i32(l == 25380952))|base.B2i32(l == 25457472)|base.B2i32(uint32(l) < 25512032)&base.B2i32(25511696 <= uint32(l)) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9 | 2097152
h:
	if e != 0 {
		goto N
	}
	b1 = S
O:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b2 = dp
	b3 = dq
	b4 = b1
P:
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	dr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	i = b4
	goto b
t:
	aE = n + 32
	goto u
v:
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(ct)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[0])))
	m.StepsLeft = c - 1
	Fn3508(m, cv, g, cx)
	a = m.M
	c = m.StepsLeft
	goto e
w:
	aL = aJ
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(aM)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	if N != 0 {
		goto Q
	}
R:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(aO)
	aP = aO
	goto z
Q:
	aN = 0
	m.StepsLeft = c - 1
	Fn1154(m, N, 8495374, aN, h+8, 31, aN)
	a = m.M
	c = m.StepsLeft
	goto R
S:
	aT = 0
	m.StepsLeft = c - 1
	Fn10874(m, aT, aT)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aQ = O + 32
	goto B
C:
	aR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(aR)+3444))
	if cI == 0 {
		goto S
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)+3440))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.StepsLeft = c - 1
	Fn3524(m, cK, K)
	a = m.M
	c = m.StepsLeft
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	aS = cL
	goto D
E:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+2292))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+2296))
	if aW == cQ {
		goto T
	}
	aY = aW
U:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+2288))
	*(*int32)(unsafe.Add(a, uint32(cT+aY<<2))) = Q
	cU = *(*int32)(unsafe.Add(a, uint32(k)+2292))
	*(*int32)(unsafe.Add(a, uint32(k)+2292)) = cU + 1
	goto F
T:
	aX = 3
	m.StepsLeft = c - 1
	cR = Fn11080(m, k+2288, 1, 4, 2, aX, aX, 268435455)
	a = m.M
	c = m.StepsLeft
	if cR == 0 {
		i = j
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)+2292))
	aY = cS
	goto U
G:
	b2 = l0
	b3 = a0
	b4 = 0
	goto P
H:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(o+a4<<1)+36)))
	a5 = c2
	goto I
J:
	V = a7
	goto K
L:
	a8 = 1023
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	ba = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dv = *(*int64)(unsafe.Add(a, uint32(c4)+4048))
	if dv != b5 {
		goto V
	}
W:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(p) < 2 {
		goto f
	}
	z = d + 2112
	u = *(*int64)(unsafe.Add(a, uint32(d)+2112))
	X = *(*int32)(unsafe.Add(a, uint32(d)+2120))
	if X != 0 {
		goto X
	}
	D = p
	b6 = u
Y:
	m.StepsLeft = c - 1
	dl = Fn3768(m, z, int32(1)<<(uint(32-base.I32_wrap_i64(b6)&255)%32))
	a = m.M
	c = m.StepsLeft
	if dl == 2 {
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2112)))
	bO = 32 - bN
	bP = *(*int32)(unsafe.Add(a, uint32(d)+2120))
	bQ = int32(uint32(D) >> (uint(bN) % 32))
	bR = 2
	E = bP + bQ<<(uint(bR)%32)
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bS) < uint32(bR) {
		goto Z
	}
	bU = -1
	ap = 1
	bV = E
	bW = bQ
	bX = bS
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX | aq
	bY = *(*int32)(unsafe.Add(a, uint32(d)+2120))
	ar = int32(int64(bU<<(uint(bO)%32))^int64(bU)) & (ap + bW)
	as = bY + ar<<2
	bZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(aq) < uint32(bZ) {
		ap = ap + aq
		bV = as
		bW = ar
		bX = bZ
		goto aa
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	b0 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY + int32(1)<<(uint(32-dm)%32)<<(uint(b0)%32) + ar<<(uint(b0)%32)
	s = as
	t = D
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	dn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dn))) = e
	do = *(*int32)(unsafe.Add(a, uint32(d)+2124))
	*(*int32)(unsafe.Add(a, uint32(d)+2124)) = do + 1
	at = e
m:
	b1 = at
	goto O
V:
	m.StepsLeft = c - 1
	Fn5887(m, b - -64, aD, a1)
	a = m.M
	c = m.StepsLeft
	goto W
f:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	at = 0
	goto m
X:
	bb = base.I32_wrap_i64(u) & 255
	bc = int32(uint32(p) >> (uint(bb) % 32))
	bd = 2
	A = X + bc<<(uint(bd)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	be = 32 - bb
	bf = A + int32(1)<<(uint(be)%32)<<(uint(bd)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if Y == 0 {
		goto ab
	}
	if Y&-2 != p {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(bf)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if l1 != c5 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if l2 != c6 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if c7 != ba {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if l5 != c8 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if l4 != int32(uint32(c9)>>6)&31 {
		goto c
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	w = dx
	G = u
n:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	if base.I32_wrap_i64(w) != 0 {
		goto ac
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(bM) <= 1 {
		goto f
	}
	D = bM
	b6 = G
	goto Y
ab:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	w = dw
	G = u
	goto n
c:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bg)
	bh = -1
	dy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	bi = A
	ab = 1
	ac = Y
	bj = bg
	ad = X
	bk = bc
	au = dy
	av = u
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = b + 96
	if bj != 0 {
		ae = bl
		q = ad
		F = au
		v = av
		af = 1
		goto o
	}
	if ac == 1 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac | 1
	dA = *(*int64)(unsafe.Add(a, uint32(d)+2112))
	da = *(*int32)(unsafe.Add(a, uint32(d)+2120))
	ae = b + 104
	q = da
	F = au
	v = dA
	af = 0
o:
	bm = (ab + bk) & int32(int64(bh<<(uint(be)%32))^int64(bh))
	B = q + bm<<2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	if q != 0 {
		goto af
	}
	bn = 0
ag:
	bo = B + bn<<2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if ag != 0 {
		goto ah
	}
	bp = ae
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	dB = *(*int64)(unsafe.Add(a, uint32(bp)))
	w = dB
	G = v
	goto n
ae:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ae = bl
	q = ad
	F = dz
	v = av
	af = 1
	goto o
af:
	bn = int32(1) << (uint(32-base.I32_wrap_i64(v)&255) % 32)
	goto ag
d:
	bi = B
	ab = ab + 1
	ac = ag
	bj = af
	ad = q
	bk = bm
	au = F
	av = v
	goto ad
ah:
	if ag&-2 != p {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bo)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if l1 != db {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if l2 != dc {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	de = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if dd != de {
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if l5 != df {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if l4 != int32(uint32(dg)>>6)&31 {
		goto d
	}
	bp = b + 104
	goto ai
ac:
	aj = base.I32_wrap_i64(int64(uint64(w) >> 32))
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 2 <= uint32(bq) {
		at = e
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(r) <= 1 {
		goto f
	}
	if bq == 1 {
		goto aj
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+2128))
	di = *(*int32)(unsafe.Add(a, uint32(d)+2124))
	ak = 32 - base.I32_wrap_i64(G)&255
	if uint32(bs+di) < uint32(int32(uint32(int32(3)<<(uint(ak)%32))>>2)) {
		s = aj
		t = r
		goto g
	}
	bt = 2
	bu = int32(1) << (uint(ak) % 32)
	if uint32(bs) < uint32(int32(uint32(bu)>>(uint(bt)%32))) {
		goto ak
	}
	bv = bu
al:
	m.StepsLeft = c - 1
	dj = Fn3768(m, z, bv)
	a = m.M
	c = m.StepsLeft
	if dj == 2 {
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2112)))
	bx = 32 - bw
	by = *(*int32)(unsafe.Add(a, uint32(d)+2120))
	bz = int32(uint32(r) >> (uint(bw) % 32))
	bA = 2
	C = by + bz<<(uint(bA)%32)
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bB) < uint32(bA) {
		goto am
	}
	bD = -1
	al = 1
	bE = C
	bF = bz
	bG = bB
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG | am
	bH = *(*int32)(unsafe.Add(a, uint32(d)+2120))
	an = int32(int64(bD<<(uint(bx)%32))^int64(bD)) & (al + bF)
	ao = bH + an<<2
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(am) < uint32(bI) {
		al = al + am
		bE = ao
		bF = an
		bG = bI
		goto an
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bJ = 2
	bK = ao
	bL = bH + int32(1)<<(uint(32-dk)%32)<<(uint(bJ)%32) + an<<(uint(bJ)%32)
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	s = bK
	t = r
	goto g
aj:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+2128))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(d)+2128)) = dh - br
	s = aj
	t = r | br
	goto g
ak:
	bv = bt << (uint(ak) % 32)
	goto al
am:
	if by != 0 {
		goto ap
	}
	bC = 0
aq:
	bK = C
	bL = C + bC<<2
	goto ao
ap:
	bC = int32(1) << (uint(bx) % 32)
	goto aq
Z:
	if bP != 0 {
		goto ar
	}
	bT = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E + bT<<2
	s = E
	t = D
	goto g
ar:
	bT = int32(1) << (uint(bO) % 32)
	goto as
}
func Fn5920(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aq, bB, n, E, v, ar, as, at, au, av, aw, bC, o, T, F, w float64
	var ax, ay, az, aA, aB, aC, k, p float64
	var bD, b, bE, G, f, bF, bG, bH, bI, bJ, bK, bL, e, H, aD, x int32
	var aE, aF, aG, aH, bM, bN, I, l, aI, y, aJ, aK, aL, aM, bO, q int32
	var r, bP, aN, aO, h, z, bQ, bR, bS, aP, aQ, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, A, b1, b2, aR, b3, U, aS, aT, aU, aV, B, d, b4 int32
	var aW, aX, aY, V, b5, aZ, b6, b7, b8, a0, b9, a1, ca, a2, cb, cc int32
	var a3, cd, ce, a4, a5, cf, cg, ch, a6, J, a7, a8, ci, cj, a9, ck int32
	var cl, cm, cn, co, cp, cq, W, cr, cs, X, j, ba, ct, bb, cu, cv int32
	var cw, cx, cy, cz, g, Y, cA, bc, cB, bd, be, cC, cD, bf, bg, cE int32
	var cF, s, i, cG, cH, Z, cI, cJ, cK, cL, K, bh, bi, bj, cM, cN int32
	var cO, cP, aa, L, ab, cQ, t, bk, ac, cR, N, ad, bl, bm, bn, cS int32
	var cT, bo, cU, cV, cW, cX, cY, cZ, c0, O, ae, c1, u, bp, af, c2 int32
	var P, ag, bq, br, bs, c3, c4, bt, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, ah, ai, bu, dg, dh, aj, di, bv, bw, ak, dj, dk, al int32
	var dl, bx, by, dm, Q, dn, do, am, dp, dq int32
	var C, an, D, ao, bz, dr, bA, ap, ds, R, S, dt int64
	_, _ = b9, dr
	aq = float64(0)
	bD = m.G0
	b = bD - 144
	m.G0 = b
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(bE-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI == 25489056 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G+24)))
	e = bL
v:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H == 0 {
		q = e
		r = 0
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int64)(unsafe.Add(a, uint32(aD)))
	an = C & -4294967296
	if an == -523986010112 {
		I = H
		l = 0
		goto e
	}
	if an == -541165879296 {
		goto w
	}
	if uint64(C) < 18446743528248705024 {
		goto x
	}
	if an != -489626271744 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))))
	if aH&2048 == 0 {
		goto j
	}
	v = base.F64_convert_i32_u(int32(uint32(aH) >> 16))
f:
	ar = base.F64_convert_i32_u(e)
	if base.F64_lt(ar, v) != 0 {
		goto y
	}
	as = v
z:
	aw = as
A:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = bN
	l = base.I32_trunc_sat_f64_u(aw)
e:
	if uint32(I) < 2 {
		q = e
		r = l
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	ao = D & -4294967296
	if ao == -523986010112 {
		q = e
		r = l
		goto b
	}
	if ao == -541165879296 {
		goto B
	}
	if uint64(D) < 18446743528248705024 {
		goto C
	}
	if ao != -489626271744 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if aM&2048 == 0 {
		goto k
	}
	w = base.F64_convert_i32_u(int32(uint32(aM) >> 16))
g:
	ax = base.F64_convert_i32_u(e)
	if base.F64_lt(ax, w) != 0 {
		goto D
	}
	ay = w
E:
	aC = ay
F:
	q = base.I32_trunc_sat_f64_u(aC)
	r = l
b:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = q - r
	if uint32(aO) <= uint32(q) {
		goto G
	}
	h = aN
H:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+1064))
	if bQ != 0 {
		A = z
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z)+72))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+56)))
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+380))
	if aP == 0 {
		A = z
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if aP != bV {
		A = z
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[3])))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+236))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, aQ, bY)
	a = m.M
	c = m.StepsLeft
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bZ == 0 {
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = b0
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+72))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+56)))
	aR = *(*int32)(unsafe.Add(a, uint32(b2)+376))
	if aR == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	a5 = b + 48
K:
	m.StepsLeft = c - 1
	cf = Fn6881(m, l0, b+140, a5, 3429)
	a = m.M
	c = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = cf
	a7 = cg
	a8 = ch
L:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	if J == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -506806140923
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	k = base.F64_convert_i32_u(h)
	if h < 0 {
		goto M
	}
	bA = base.I64_extend_i32_u(h) | -541165879296
N:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	ap = base.I64_extend_i32_u(J) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ck
	m.StepsLeft = c - 1
	cl = Fn5158(m, l0, b+40, 0)
	a = m.M
	c = m.StepsLeft
	if cl != 0 {
		goto O
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
c:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	Q = 0
i:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	do = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	am = Q
l:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	m.G0 = b + 144
	m.StepsLeft = c
	return am
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(G+16)))
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)+8))))
	e = bK
	goto v
w:
	x = base.I32_wrap_i64(C)
	if 0 <= x {
		goto P
	}
	aF = 0
	if uint32(aF-x) <= uint32(e) {
		goto Q
	}
	aG = aF
R:
	I = H
	l = aG
	goto e
P:
	if uint32(e) < uint32(x) {
		goto S
	}
	aE = x
T:
	I = H
	l = aE
	goto e
S:
	aE = e
	goto T
Q:
	aG = x + e
	goto R
U:
	at = float64(0)
	au = base.F64_add(E, base.F64_convert_i32_u(e))
	if base.F64_lt(au, at) != 0 {
		goto V
	}
	av = au
W:
	aw = av
	goto A
X:
	am = 0
	goto l
x:
	n = base.F64_reinterpret_i64(C)
Y:
	if base.F64_eq(n, float64(0)) != 0 {
		v = aq
		goto f
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		goto Z
	}
	E = base.F64_add(base.F64_trunc(n), float64(0))
aa:
	if base.F64_ge(E, float64(0)) == 0 {
		goto U
	}
	v = E
	goto f
j:
	m.StepsLeft = c - 1
	bM = Fn1672(m, l0, aD, b+40)
	a = m.M
	c = m.StepsLeft
	if bM == 0 {
		goto X
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+40))
	n = bB
	goto Y
Z:
	if base.F64_eq(n, n) != 0 {
		E = n
		goto aa
	}
	v = aq
	goto f
y:
	as = ar
	goto z
V:
	av = at
	goto W
B:
	y = base.I32_wrap_i64(D)
	if 0 <= y {
		goto ab
	}
	aK = 0
	if uint32(aK-y) <= uint32(e) {
		goto ac
	}
	aL = aK
ad:
	q = aL
	r = l
	goto b
ab:
	if uint32(e) < uint32(y) {
		goto ae
	}
	aJ = y
af:
	q = aJ
	r = l
	goto b
ae:
	aJ = e
	goto af
ac:
	aL = y + e
	goto ad
ag:
	az = float64(0)
	aA = base.F64_add(F, base.F64_convert_i32_u(e))
	if base.F64_lt(aA, az) != 0 {
		goto ah
	}
	aB = aA
ai:
	aC = aB
	goto F
aj:
	am = 0
	goto l
C:
	o = base.F64_reinterpret_i64(D)
ak:
	T = float64(0)
	if base.F64_eq(o, T) != 0 {
		w = T
		goto g
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		goto al
	}
	F = base.F64_add(base.F64_trunc(o), float64(0))
am:
	if base.F64_ge(F, float64(0)) == 0 {
		goto ag
	}
	w = F
	goto g
k:
	m.StepsLeft = c - 1
	bO = Fn1672(m, l0, aI+8, b+40)
	a = m.M
	c = m.StepsLeft
	if bO == 0 {
		goto aj
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+40))
	o = bC
	goto ak
al:
	if base.F64_eq(o, o) != 0 {
		F = o
		goto am
	}
	w = T
	goto g
D:
	ay = ax
	goto E
ah:
	aB = az
	goto ai
G:
	h = aO
	goto H
m:
	ai = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aj = *(*int32)(unsafe.Add(a, uint32(dh)))
	if base.B2i32(aj == 25454080)|base.B2i32(aj == 25454032)|base.B2i32(aj == 25454056) == 0 {
		goto an
	}
	bw = ai
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	dj = *(*int32)(unsafe.Add(a, uint32(bu)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	al = *(*int32)(unsafe.Add(a, uint32(dk)))
	if base.B2i32(al == 25454080)|base.B2i32(al == 25454032)|base.B2i32(al == 25454056) == 0 {
		goto ap
	}
	by = ak
aq:
	if h != 0 {
		goto ar
	}
as:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+128)))
	*(*int64)(unsafe.Add(a, uint32(dm-16))) = dt | -498216206336
	Q = 1
	goto i
n:
	J = 0
	a7 = a6
	a8 = f
	goto L
at:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8586069
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a2 = A + 72
	m.StepsLeft = c - 1
	cb = Fn6632(m, l0, a2, 47, 1)
	a = m.M
	c = m.StepsLeft
	if cb == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	cd = *(*int32)(unsafe.Add(a, uint32(a2)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+56)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ce)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 40
	if a4 == 0 {
		a6 = a3
		goto n
	}
	a5 = b + 48
	goto K
I:
	if h < 0 {
		goto at
	}
	U = h + 24
	aS = 1
	aT = 0
	if U == aT {
		B = aT
		goto o
	}
	bz = base.I64_extend_i32_u(U) * base.I64_extend_i32_u(aS)
	aU = base.I32_wrap_i64(bz)
	if uint32(U|aS) < 65536 {
		B = aU
		goto o
	}
	if base.I32_wrap_i64(int64(uint64(bz)>>32)) != 0 {
		goto av
	}
	aV = aU
aw:
	B = aV
o:
	m.StepsLeft = c - 1
	d = Fn1061(m, B)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto p
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	aW = 0
	if base.B2i32(b4&3 == aW)|base.B2i32(B == aW) != 0 {
		goto p
	}
	base.MemoryFill(m, d, int32(0), B)
p:
	if d == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aX)
	aY = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	m.StepsLeft = c - 1
	V = Fn11203(m, l0, d, h, 8637760, 25489032)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	ah = V
	goto m
av:
	aV = -1
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	Q = 0
	goto i
ay:
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	if b5 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = aX
	goto i
aA:
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(ca+40))) = a1
	m.StepsLeft = c - 1
	Fn990(m, 8529987)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aZ = 1
	b6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d)+4)), base.Ui32(aZ)))
	if b6 == aZ {
		goto aB
	}
aC:
	goto q
aB:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b7 != 1 {
		m.StepsLeft = c - 1
		Fn1210(m, d+12)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		Fn1062(m, d)
		a = m.M
		c = m.StepsLeft
		goto aC
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	m.StepsLeft = c - 1
	a1 = Fn932(m, d+24)
	a = m.M
	c = m.StepsLeft
	if a1 != 0 {
		goto aA
	}
	m.StepsLeft = c - 1
	Fn1210(m, d+12)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, d-a0+96)
	a = m.M
	c = m.StepsLeft
	dr = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[30])), base.Ui64(base.I64_extend_i32_u(a0+b8))))
	goto q
au:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 40
	a6 = cc
	goto n
aD:
	de = *(*int32)(unsafe.Add(a, uint32(b)+108))
	df = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	ah = K
	goto m
M:
	bA = base.I64_reinterpret_f64(k)
	goto N
r:
	bi = 16
	bj = *(*int32)(unsafe.Add(a, uint32(K+bi)))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+bi)))
	if bj == cN {
		goto aE
	}
	if bh == 25489056 {
		goto aF
	}
	cP = *(*int32)(unsafe.Add(a, uint32(K+24)))
	aa = cP
aG:
	if uint32(h) <= uint32(aa) {
		goto aD
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	L = b + 40
	p = base.F64_convert_i32_u(aa)
	ab = 0
	cQ = m.G0
	t = cQ - 16
	m.G0 = t
	if base.B2i32(base.F64_ge(p, float64(-2.147483648e+09)) == ab)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807))|(base.B2i32(base.F64_le(p, float64(2.147483647e+09)) == ab)|base.F64_ne(p, base.F64_trunc(p))) == ab {
		goto aH
	}
	cV = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cV&1 != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	cW = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if cW == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, _consts[19])) = 6
	*(*int64)(unsafe.Add(a, _consts[20])) = 94489280506
	cX = 101
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(cX)
	*(*int32)(unsafe.Add(a, _consts[22])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[23])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[24])) = 9
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
s:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	m.StepsLeft = c - 1
	Fn10886(m, p, t+4)
	a = m.M
	c = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cY+cZ))) = uint8(c0)
aI:
	m.G0 = t + 16
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	O = b + 8
	ae = 0
	c1 = m.G0
	u = c1 - 16
	m.G0 = u
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == ae)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == ae)|base.F64_ne(k, base.F64_trunc(k))) == ae {
		goto aJ
	}
	c6 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if c6&1 != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	c7 = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if c7 == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[19])) = 6
	*(*int64)(unsafe.Add(a, _consts[20])) = 94489280506
	c8 = 101
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(c8)
	*(*int32)(unsafe.Add(a, _consts[22])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[23])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[24])) = 9
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
t:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = O
	m.StepsLeft = c - 1
	Fn10886(m, k, u+4)
	a = m.M
	c = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	da = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(c9+da))) = uint8(db)
aK:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	m.StepsLeft = c - 1
	Fn11038(m, l0, 631, b, 1)
	a = m.M
	c = m.StepsLeft
	goto c
aL:
	K = W
	bh = X
	goto r
O:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ds = *(*int64)(unsafe.Add(a, uint32(cm-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(ds)
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	X = *(*int32)(unsafe.Add(a, uint32(cs)))
	if base.B2i32(X == 25489032)|base.B2i32(X == 25489056) != 0 {
		goto aL
	}
	j = W
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if ct&48 != 0 {
		goto aN
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cu != 25437567 {
		goto aO
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+672))
	cx = *(*int32)(unsafe.Add(a, uint32(ba)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cw == cy {
		goto aP
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+9)))
	if cz != 0 {
		s = 0
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if g == 0 {
		s = g
		goto a
	}
	Y = g & -1048576
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cA != 0 {
		s = g
		goto a
	}
	bc = Y - -64
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc+int32(uint32(g)>>6)&16380-256)))))
	bd = int32(uint32(g) >> 3)
	if int32(uint32(cB)>>(uint(bd)%32))&1 != 0 {
		s = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(be)+8))))
	if cC != 0 {
		goto aQ
	}
	cD = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if cD == 1 {
		s = g
		goto a
	}
	bf = 1
	bg = bd&131071 + bf
	cE = 0
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc+int32(uint32(bg)>>3)&32764-256)))))
	if int32(uint32(cF)>>(uint(bg)%32))&bf == cE {
		s = g
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, g)
	a = m.M
	c = m.StepsLeft
	s = g
a:
	i = s
d:
	if i != 0 {
		goto aR
	}
aS:
	if i != 0 {
		goto aT
	}
aU:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 629, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto c
aN:
	i = j
	goto d
aO:
	i = j
	goto d
aP:
	i = j
	goto d
aQ:
	m.StepsLeft = c - 1
	Fn3537(m, g)
	a = m.M
	c = m.StepsLeft
	i = g
	goto d
aR:
	if i != j {
		j = i
		goto aM
	}
	goto aS
aT:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	Z = *(*int32)(unsafe.Add(a, uint32(cH)))
	if base.B2i32(Z == 25489032)|base.B2i32(Z == 25489056) != 0 {
		K = i
		bh = Z
		goto r
	}
	goto aU
aE:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 630, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto c
aF:
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)+8))))
	aa = cO
	goto aG
aH:
	bk = b + 71
	ac = base.I32_trunc_sat_f64_s(p)
	if 0 <= ac {
		goto aV
	}
	cR = 45
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cR)
	N = 0 - ac
	ad = b + 41
aW:
	bl = bk - ad
	if bl <= 9 {
		goto aX
	}
aY:
	m.StepsLeft = c - 1
	cT = Fn622(m, ad, N)
	a = m.M
	c = m.StepsLeft
	bo = cT
aZ:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cU)
	goto aI
aV:
	N = ac
	ad = L
	goto aW
aX:
	bm = 1
	bn = int32(uint32((32-base.I32_clz(N|bm))*1233) >> 12)
	cS = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[26])))
	if bl < bn-base.B2i32(uint32(N) < uint32(cS))+bm {
		bo = bk
		goto aZ
	}
	goto aY
aJ:
	bp = b + 39
	af = base.I32_trunc_sat_f64_s(k)
	if 0 <= af {
		goto a0
	}
	c2 = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(c2)
	P = 0 - af
	ag = b + 9
a1:
	bq = bp - ag
	if bq <= 9 {
		goto a2
	}
a3:
	m.StepsLeft = c - 1
	c4 = Fn622(m, ag, P)
	a = m.M
	c = m.StepsLeft
	bt = c4
a4:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(c5)
	goto aK
a0:
	P = af
	ag = O
	goto a1
a2:
	br = 1
	bs = int32(uint32((32-base.I32_clz(P|br))*1233) >> 12)
	c3 = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[26])))
	if bq < bs-base.B2i32(uint32(P) < uint32(c3))+br {
		bt = bp
		goto a4
	}
	goto a3
an:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if di != 0 {
		goto a5
	}
	bv = 24
a6:
	bw = ai + bv
	goto ao
a5:
	bv = 96
	goto a6
ap:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dl != 0 {
		goto a7
	}
	bx = 24
a8:
	by = ak + bx
	goto aq
a7:
	bx = 96
	goto a8
ar:
	base.MemoryCopy(m, bw, by+r, h)
	goto as
}
func Fn5978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c7, c, e, a0, r, F, c8, ac, a1, c9, a2, a3, da, a4, z, db int32
	var ad, a5, a6, dc, dd, a7, de, L, s, N, a8, df, a9, dg, dh, ba int32
	var bb, bc, bd, di, A, dj, t, G, dk, ae, be, dl, bf, bg, dm, bh int32
	var B, dn, af, bi, bj, do, dp, bk, dq, O, u, P, bl, dr, bm, ds int32
	var dt, bn, bo, bp, bq, du, C, dv, H, dw, dx, ag, D, dy, br, bs int32
	var dz, bt, bu, dA, bv, bw, bx, by, ah, dB, dC, dD, dE, dF, dG, dH int32
	var dI, Q, ai, aj, dJ, bz, dK, I, bA, bB, bC, ak, al, bD, bE, am int32
	var an, ao, bF, ap, bG, bH, dL, dM, aq, dN, ar, bI, as, dO, at, bJ int32
	var bK, j, dP, v, J, dQ, au, bL, dR, bM, bN, dS, bO, E, dT, av int32
	var bP, bQ, dU, dV, bR, dW, R, w, S, bS, dX, bT, dY, dZ, bU, bV int32
	var bW, bX, d0, h, T, bY, d1, bZ, d2, aw, b0, b1, U, d3, d4, f int32
	var d5, g, b2, b3, d6, b4, d7, b5, ax, ay, b6, az, b7, b8, d8, d9 int32
	var b9, ca, cb, cc, cd, aA, ce, cf, V, cg, ch, W, aB, ci, cj, aC int32
	var ck, cl, cm, aD, cn, aE, aF, aG, ea, co, cp, cq, cr, cs, eb, ct int32
	var cu, ec, ed, cv, ee, cw, ef, cx, eg, eh, ei, ej, ek, aH, cy, el int32
	var em, en, aI, eo, ep, d, x, cz, eq, y, X, aJ, cA, Y, K, cB int32
	var aK, aL, cC, cD, cE, aM, aN, cF, cG, Z, er, cH, aO, es, cI, cJ int32
	var cK, et, eu, ev, cL, ew, cM, ex, ey, ez, eA, eB, aP, cN, eC, eD int32
	var eE, aQ, eF, eG, eH, eI, eJ, k, eK, eL, eM, eN, cO, cP, eO, cQ int32
	var cR, aR, l, eP, eQ, aS, eR, eS, eT, cS, cT, eU, aT, eV, eW, eX int32
	var cU, aa, eY, cV, aU, cW, aV, cX, aW, cY, eZ, cZ, c0, c1, c2, i int32
	var e0, o, e1, e2, e3, e4, e5, e6, e7, c3, e8, e9, fa, fb, fc, aX int32
	var fd, fe, p, ff, fg, fh, fi, fj, aY, c4, fk, fl, c5, n, fm, q int32
	var aZ, fn, c6, fo, ab, fp int32
	var fq, fr int64
	_, _, _, _, _, _, _, _, _ = eo, eF, eK, eL, eM, eY, e8, fd, fl
	c7 = m.G0
	c = c7 - 32
	m.G0 = c
	if uint32(l2) <= 24 {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+1308)))
	if dx != 1 {
		goto d
	}
	ag = (l2 + 7) & -8
	if 1024 < uint32(ag) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = br + ag
	if uint32(dy) < uint32(bs) {
		goto z
	}
	bv = br
	bw = bs
A:
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	bD = bv
	bE = 1
B:
	am = bD
	an = bE
	ao = 0
o:
	bF = l2
	ap = am
	bG = an
	bH = ao
C:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dL
	if bH != 0 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
F:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1312)))
	if dP != 0 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+568))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if uint32(S) < uint32(bS) {
		goto H
	}
	if S == 0 {
		goto I
	}
	bT = w + bS
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(dY)
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+2)))
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(dZ)
J:
	bU = w + S
	if bU != 0 {
		bX = bU
		goto K
	}
I:
	bV = 0
	m.StepsLeft = b - 1
	bW = Fn3394(m, j+208, 44, 1)
	a = m.M
	b = m.StepsLeft
	if bW == bV {
		p = bV
		goto c
	}
	bX = bW
K:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+1736))
	*(*int32)(unsafe.Add(a, uint32(j)+1736)) = d0 + 1
	h = bX
e:
	if h == 0 {
		goto L
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = h & -1048576
	d1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d1|base.B2i32(bZ != 1) == 0 {
		goto M
	}
	if bZ == 3 {
		goto N
	}
	b0 = 1040
O:
	b1 = b0
P:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(b1))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if d3 != 0 {
		goto Q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eK = 48
	eL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	eM = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(eJ)))
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(eN) < uint32(cO) {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	eO = *(*int32)(unsafe.Add(a, uint32(cP)+968))
	if eO != 0 {
		goto a
	}
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if cR == -1 {
		goto R
	}
	aR = cR
S:
	if uint32(cQ) < uint32(aR) {
		goto a
	}
	l = cP + 832
	eP = 5
	eQ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eQ+172)))
	eR = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+968))
	if eS != 0 {
		goto a
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(cS)
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(cS)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(cQ) | base.I64_extend_i32_u(aR)<<32
	if eT == cT {
		goto T
	}
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(fa)
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if fb != 99 {
		goto a
	}
U:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(eP))
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = *(*int32)(unsafe.Add(a, uint32(fc)+68))
	fd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aX)+1260)), base.Ui32(int32(2))))
	fe = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aX)+1276)), uint32(fe))
	m.StepsLeft = b - 1
	Fn7353(m, aX)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	p = h
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380888
	ff = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch fh - 2 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		n = p
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
X:
	c6 = 0
	fo = m.G0
	ab = fo - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6
	m.StepsLeft = b - 1
	fp = Fn10873(m, 8584077, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = fp
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fm = m.G0
	q = fm - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8467171
	aZ = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, aZ, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	fn = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn973(m, fn, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aZ
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1312)))
	if uint32(l2) <= 8 {
		goto Z
	}
	if a0 != 0 {
		goto aa
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+564))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if uint32(P) < uint32(bl) {
		goto ab
	}
	if P == 0 {
		goto ac
	}
	bm = u + bl
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ds)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+2)))
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(dt)
ad:
	bn = u + P
	if bn != 0 {
		bq = bn
		goto ae
	}
ac:
	bo = 0
	m.StepsLeft = b - 1
	bp = Fn3394(m, e+208, 43, 1)
	a = m.M
	b = m.StepsLeft
	if bp == bo {
		n = bo
		goto b
	}
	bq = bp
ae:
	du = *(*int32)(unsafe.Add(a, uint32(e)+1736))
	*(*int32)(unsafe.Add(a, uint32(e)+1736)) = du + 1
	C = bq
f:
	if C == 0 {
		goto af
	}
	dv = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C))), uint32(dv))
	H = C
ag:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
	if l2 == 0 {
		goto ah
	}
	base.MemoryCopy(m, H+8, l1, l2)
	n = H
	goto b
Z:
	if a0 != 0 {
		goto ai
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+568))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if uint32(N) < uint32(a8) {
		goto aj
	}
	if N == 0 {
		goto ak
	}
	a9 = s + a8
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(dg)
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+2)))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(dh)
al:
	ba = s + N
	if ba != 0 {
		bd = ba
		goto am
	}
ak:
	bb = 0
	m.StepsLeft = b - 1
	bc = Fn3394(m, e+208, 44, 1)
	a = m.M
	b = m.StepsLeft
	if bc == bb {
		n = bb
		goto b
	}
	bd = bc
am:
	di = *(*int32)(unsafe.Add(a, uint32(e)+1736))
	*(*int32)(unsafe.Add(a, uint32(e)+1736)) = di + 1
	A = bd
g:
	if A == 0 {
		goto an
	}
	dj = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(dj))
	H = A
	goto ag
ai:
	r = e + 1448
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	a1 = ac + 24
	if uint32(a1) <= uint32(c8) {
		goto ao
	}
	a4 = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	db = Fn3680(m, z)
	a = m.M
	b = m.StepsLeft
	if db != 99 {
		L = a4
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = ad + 8
	a6 = ad + 24
	dc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(dc) < uint32(a6) {
		L = a4
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2 | r
	dd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a7 = dd + 1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = a7
	if a7 != 200 {
		L = a5
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = r
	L = a5
h:
	A = L
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	*(*int32)(unsafe.Add(a, uint32(ac))) = r | 2
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+1464))
	a2 = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1464)) = a2
	a3 = ac + 8
	if a2 != 200 {
		A = a3
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+1456)) = da
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = r
	A = a3
	goto g
aj:
	df = N + 16
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(df)
	goto al
an:
	n = 0
	goto b
aa:
	t = e + 1448
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	be = ae + 40
	if uint32(be) <= uint32(dk) {
		goto ap
	}
	bh = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	dn = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if dn != 99 {
		O = bh
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = af + 8
	bj = af + 40
	do = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(do) < uint32(bj) {
		O = bh
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	*(*int32)(unsafe.Add(a, uint32(af))) = 2 | t
	dp = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bk = dp + 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bk
	if bk != 200 {
		O = bi
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = t
	O = bi
i:
	C = O
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	*(*int32)(unsafe.Add(a, uint32(ae))) = t | 2
	dl = *(*int32)(unsafe.Add(a, uint32(e)+1464))
	bf = dl + 1
	*(*int32)(unsafe.Add(a, uint32(e)+1464)) = bf
	bg = ae + 8
	if bf != 200 {
		C = bg
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+1456)) = dm
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = t
	C = bg
	goto f
ab:
	dr = P + 32
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dr)
	goto ad
af:
	n = 0
	goto b
ah:
	n = H
	goto b
d:
	if uint32(l2) <= 513 {
		goto aq
	}
	if 4294967287 <= uint32(l2) {
		goto ar
	}
	m.StepsLeft = b - 1
	I = Fn1061(m, l2+9)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	bA = 1
	bB = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I))), uint32(bA))
	bC = I + 8
	*(*uint8)(unsafe.Add(a, uint32(bC+l2))) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l2 + bA
	am = bC
	an = 3
	ao = bB
	goto o
z:
	m.StepsLeft = b - 1
	dz = Fn3680(m, D)
	a = m.M
	b = m.StepsLeft
	if dz != 99 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	bu = bt + ag
	dA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if uint32(dA) < uint32(bu) {
		goto d
	}
	bv = bt
	bw = bu
	goto A
j:
	bF = ak
	ap = al
	bG = 0
	bH = 1
	goto C
aq:
	bx = 2
	m.StepsLeft = b - 1
	by = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		am = by
		an = bx
		ao = 0
		goto o
	}
	ah = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC+172)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+112))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+968))
	if dF != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3511(m, dB+832)
	a = m.M
	b = m.StepsLeft
	switch ah {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if ai != 0 {
		bD = ai
		bE = bx
		goto B
	}
	ak = ah
	al = 1
	goto j
p:
	goto aw
k:
	ai = 0
	goto p
l:
	if Q != 0 {
		ai = Q
		goto p
	}
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto k
at:
	m.StepsLeft = b - 1
	dI = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	Q = dI
	goto l
av:
	m.StepsLeft = b - 1
	dH = Fn1064(m, ah, l2)
	a = m.M
	b = m.StepsLeft
	Q = dH
	goto l
au:
	m.StepsLeft = b - 1
	dG = Fn1063(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	Q = dG
	goto l
ar:
	aj = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dJ + aj
	bz = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, bz, aj)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dK - 1
	ak = bz
	al = aj
	goto j
as:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = 0
	al = 1
	goto j
D:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dM < 2 {
		p = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aq = l0 + 1104
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aq == dN {
		goto ax
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	as = l0 + 1128
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if as == dO {
		goto az
	}
aA:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bK
	p = bK
	goto c
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ar + 3936
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bI
	*(*int32)(unsafe.Add(a, uint32(bI))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+3940)) = aq
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = at + 3816
	bJ = *(*int32)(unsafe.Add(a, uint32(at)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+3820)) = as
	goto aA
E:
	base.MemoryCopy(m, ap, l1, l2)
	goto F
G:
	v = j + 1448
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	bL = au + 24
	if uint32(bL) <= uint32(dQ) {
		goto aB
	}
	bO = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	dT = Fn3680(m, E)
	a = m.M
	b = m.StepsLeft
	if dT != 99 {
		R = bO
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	bP = av + 8
	bQ = av + 24
	dU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(dU) < uint32(bQ) {
		R = bO
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	*(*int32)(unsafe.Add(a, uint32(av))) = 2 | v
	dV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bR = dV + 1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bR
	if bR != 200 {
		R = bP
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = v
	R = bP
m:
	h = R
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	*(*int32)(unsafe.Add(a, uint32(au))) = v | 2
	dR = *(*int32)(unsafe.Add(a, uint32(j)+1464))
	bM = dR + 1
	*(*int32)(unsafe.Add(a, uint32(j)+1464)) = bM
	bN = au + 8
	if bM != 200 {
		h = bN
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1456)) = dS
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = v
	h = bN
	goto e
H:
	dX = S + 16
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(dX)
	goto J
L:
	p = 0
	goto c
M:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	aw = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto Y
	}
	if T != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	b1 = 1040
	goto P
aC:
	base.MemoryCopy(m, aw, d2, T)
	goto aD
N:
	b0 = 5136
	goto O
Q:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch d4 - 2 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
		goto a
	}
q:
	eH = 1040
	eI = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(eH))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	p = eI
	goto c
aF:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = d + 868
	cz = *(*int32)(unsafe.Add(a, uint32(d)+872))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+876))
	if cz == eq {
		goto aG
	}
	cH = cz
aH:
	aO = cH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+872)) = aO
	if aO == 0 {
		goto X
	}
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	cI = es + aO<<3
	cJ = 8
	cK = U - cJ
	*(*int32)(unsafe.Add(a, uint32(cI-4))) = cK
	*(*int32)(unsafe.Add(a, uint32(cI-cJ))) = h
	et = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)))))
	if 1 < uint32(et) {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(U-4)))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cL = eu + ev + 8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cL
	ew = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(cL) <= uint32(ew<<3) {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ex = *(*int32)(unsafe.Add(a, uint32(cM)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+968))
	if ey == 3 {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if ez != 99 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = eB - 1
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cN) <= uint32(aP) {
		goto aI
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+aP<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(d))) = eD - -1048576
	eE = *(*int32)(unsafe.Add(a, uint32(cM)))
	aQ = *(*int32)(unsafe.Add(a, uint32(eE)+68))
	eF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aQ)+1260)), base.Ui32(int32(1))))
	eG = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aQ)+1276)), uint32(eG))
	m.StepsLeft = b - 1
	Fn7353(m, aQ)
	a = m.M
	b = m.StepsLeft
r:
	goto a
aE:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	g = f + 40
	b2 = c + 28
	b3 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ax = 32 - b5
	ay = int32(1) << (uint(ax) % 32)
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b6 != 0 {
		goto aJ
	}
	az = b3
aK:
	if uint32(int32(uint32(az*3)>>2)) <= uint32(b4+d7) {
		goto aL
	}
	cb = b5
	cc = ax
	cd = ay
	aA = b6
aM:
	ce = -2
	cf = d6 * -480352335
	if uint32(cf) <= 1 {
		goto aN
	}
	V = cf & ce
aO:
	cg = int32(uint32(V) >> (uint(cb) % 32))
	ch = 2
	W = aA + cg<<(uint(ch)%32)
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(aB) < uint32(ch) {
		goto aP
	}
	cj = -1
	aC = 1
	ck = W
	cl = cg
	cm = aB
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm | aD
	cn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = (aC + cl) & int32(int64(cj<<(uint(cc)%32))^int64(cj))
	aF = cn + aE<<2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(aD) < uint32(aG) {
		aC = aC + aD
		ck = aF
		cl = aE
		cm = aG
		goto aQ
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	co = 2
	cp = aF
	cq = aG
	cr = cn + int32(1)<<(uint(32-ea)%32)<<(uint(co)%32) + aE<<(uint(co)%32)
aR:
	cs = 1
	if cq == cs {
		goto aS
	}
	cu = V
aT:
	*(*int32)(unsafe.Add(a, uint32(cp))) = cu
	ec = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ed + 1
	cv = cs
aU:
	if cv == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cw = ee + d5
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = cw
	ef = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(cw) <= uint32(ef<<3) {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+144))
	eg = *(*int32)(unsafe.Add(a, uint32(cx)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+968))
	if eh == 3 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if ei != 99 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = ek - 1
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cy) <= uint32(aH) {
		goto aV
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+8))
	em = *(*int32)(unsafe.Add(a, uint32(el+aH<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(f))) = em - -1048576
	en = *(*int32)(unsafe.Add(a, uint32(cx)))
	aI = *(*int32)(unsafe.Add(a, uint32(en)+68))
	eo = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aI)+1260)), base.Ui32(int32(1))))
	ep = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aI)+1276)), uint32(ep))
	m.StepsLeft = b - 1
	Fn7353(m, aI)
	a = m.M
	b = m.StepsLeft
s:
	goto a
aJ:
	az = ay
	goto aK
aL:
	b7 = 2
	if uint32(b4) < uint32(int32(uint32(az)>>(uint(b7)%32))) {
		goto aW
	}
	b8 = ay
aX:
	m.StepsLeft = b - 1
	d8 = Fn1135(m, g, b8)
	a = m.M
	b = m.StepsLeft
	if d8 == 2 {
		cv = b3
		goto aU
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ca = 32 - b9
	cb = b9
	cc = ca
	cd = int32(1) << (uint(ca) % 32)
	aA = d9
	goto aM
aW:
	b8 = b7 << (uint(ax) % 32)
	goto aX
aN:
	V = ce
	goto aO
aP:
	if aA != 0 {
		goto aY
	}
	ci = 0
aZ:
	cp = W
	cq = aB
	cr = W + ci<<2
	goto aR
aY:
	ci = cd
	goto aZ
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eb - ct
	cu = V | ct
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn10874(m, aH, cy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == d+880 {
		Y = 16
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if X == 0 {
		Y = 1
		goto t
	}
	if 134217727 < uint32(X) {
		goto a0
	}
	aJ = 1
	cA = X << 4
	Y = X<<(uint(aJ)%32) | base.B2i32(7 < uint32(aJ<<(uint(0-base.I32_clz(cA-aJ))%32)-cA))
t:
	m.StepsLeft = b - 1
	K = Fn1061(m, Y<<3)
	a = m.M
	b = m.StepsLeft
	if d+880 == y {
		goto a1
	}
	if K == 0 {
		goto a2
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cE != 0 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	Z = 1
n:
	if Z == 0 {
		goto q
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)+872))
	cH = er
	goto aH
a0:
	Z = 0
	goto n
a1:
	if K == 0 {
		goto a5
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cB == 0 {
		goto u
	}
	aK = K
	aL = y
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = fq
	cC = 8
	cD = aL + cC
	if uint32(cD) < uint32(y+cB<<3) {
		aK = aK + cC
		aL = cD
		goto a6
	}
	goto u
a5:
	Z = 0
	goto n
a2:
	Z = 0
	goto n
a3:
	aM = K
	aN = y
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = fr
	cF = 8
	cG = aN + cF
	if uint32(cG) < uint32(y+cE<<3) {
		aM = aM + cF
		aN = cG
		goto a7
	}
	goto a4
aI:
	m.StepsLeft = b - 1
	Fn10874(m, aP, cN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aR = cO
	goto S
T:
	eU = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = *(*int32)(unsafe.Add(a, uint32(eU)+68))
	if aT != aS {
		goto v
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+968))
	if eW&-2 == 2 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(eX)+3668)) = uint8(cU)
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	eY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aa)+4020)), base.Ui32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+944))
	if cV == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+940))
	cW = cV << 2
	aV = cW - 4
	cX = 28
	if aV&cX != cX {
		goto a8
	}
	c2 = aU
a9:
	if uint32(aV) < 28 {
		goto w
	}
	i = c2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(e0)+2316)) = uint8(o)
	e1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*uint8)(unsafe.Add(a, uint32(e1)+2316)) = uint8(o)
	e2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*uint8)(unsafe.Add(a, uint32(e2)+2316)) = uint8(o)
	e3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*uint8)(unsafe.Add(a, uint32(e3)+2316)) = uint8(o)
	e4 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*uint8)(unsafe.Add(a, uint32(e4)+2316)) = uint8(o)
	e5 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	*(*uint8)(unsafe.Add(a, uint32(e5)+2316)) = uint8(o)
	e6 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*uint8)(unsafe.Add(a, uint32(e6)+2316)) = uint8(o)
	e7 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*uint8)(unsafe.Add(a, uint32(e7)+2316)) = uint8(o)
	c3 = i + 32
	if c3 != aU+cW {
		i = c3
		goto ba
	}
w:
	e8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+4020)), base.Ui32(int32(1))))
	e9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if e9 == 99 {
		goto U
	}
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aW = aU
	cY = 0 - (int32(uint32(aV)>>2)+1)&7
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(eZ)+2316)) = uint8(cZ)
	c0 = aW + 4
	c1 = cY + cZ
	if c1 != 0 {
		aW = c0
		cY = c1
		goto bb
	}
	c2 = c0
	goto a9
x:
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
	n = p
	goto b
W:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = fj - 8
	c4 = 1
	fk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aY))), base.Ui32(c4)))
	if fk != c4 {
		n = p
		goto b
	}
	fl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	c5 = aY
	goto x
V:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c5 = fi
	goto x
}
func Fn6146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cn, co, cp, L, ao, ap, aq, cq, ar, N, as, O, cr, cs, at int32
	var au, i, av, aw, ax, ay, az, aA, aB, aC, s, ct, cu, P, l, cv int32
	var Q, n, cw, R, aD, aE, cx, aF, aG, cy, cz, cA, d, aH, cB, aI int32
	var aJ, e, aK, cC, cD, aL, cE, cF, aM, aN, aO, aP, aQ, h, aR, cG int32
	var cH, aS, aT, t, cI, cJ, S, o, cK, T, p, cL, U, aU, aV, cM int32
	var aW, aX, cN, cO, cP, f, aY, cQ, aZ, a0, g, a1, cR, cS, a2, cT int32
	var cU, a3, a4, a5, a6, a7, q, a8, a9, ba, bb, u, v, cV, bc, cW int32
	var cX, cY, bd, V, be, bf, cZ, c0, bg, w, x, c1, bh, c2, c3, c4 int32
	var bi, W, bj, bk, c5, c6, bl, y, z, bm, c7, bn, c8, bo, c9, da int32
	var bp, X, bq, br, db, dc, bs, A, B, bt, dd, bu, de, bv, df, dg int32
	var bw, Y, bx, by, dh, di, bz, C, D, bA, dj, bB, dk, bC, dl, dm int32
	var bD, Z, bE, bF, dn, do, E, F, bG, dp, dq, aa, dr, ds, ab, bH int32
	var ac, bI, bJ, dt, du, ad, bK, G, H, bL, dv, dw, dx, dy, bM, ae int32
	var bN, bO, dz, dA, bP, r, bQ, bR, dB, dC, bS, dD, dE, bT, af, bU int32
	var bV, dF, dG, bW, bX, I, J, dH, bY, dI, dJ, dK, bZ, ag, b0, b1 int32
	var dL, dM, c int32
	var b2, b3, ah, b4, j, k, dN, b5, b6, dO, dP, dQ, b7, dR, dS, dT int64
	var b8, b9, dU, dV, dW, ca, dX, dY, dZ, cb, d0, d1, cc, cd, ce, d2 int64
	var cf, d3, d4 int64
	var cg, ch, ci, cj, ai, ck, aj, cl, ak, cm float64
	var al, am, an float32
	_, _ = cB, cQ
	K = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	L = *(*int32)(unsafe.Add(a, uint32(cp)))
	ao = 25494368
	if uint32(L) < uint32(ao) {
		goto p
	}
	ap = ao
q:
	if uint32(L) < 25494080 {
		goto r
	}
	aq = ap
s:
	cq = base.I32_div_s(L-aq, int32(24))
	switch cq {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	case 11:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599220
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return c
B:
	bW = 1
	if l2 == 0 {
		c = bW
		goto b
	}
	bX = 0
	if l2 == 1 {
		b0 = l3
		b1 = bX
		goto e
	}
	I = l3
	J = bX
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = 40
	dI = *(*int32)(unsafe.Add(a, uint32(dH+bY)))
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(dI+J))))
	cf = -541165879296
	*(*int64)(unsafe.Add(a, uint32(I))) = d2 | cf
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+bY)))
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(dK+J+1))))
	*(*int64)(unsafe.Add(a, uint32(I+8))) = d3 | cf
	bZ = I + 16
	ag = J + 2
	if l2&-2 != ag {
		I = bZ
		J = ag
		goto F
	}
	if l2&1 != 0 {
		b0 = bZ
		b1 = ag
		goto e
	}
	goto a
A:
	if l2 == 0 {
		goto a
	}
	bP = 0
	if l2 != 1 {
		goto G
	}
	bU = bP
	bV = l3
H:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+40)))
	ak = *(*float64)(unsafe.Add(a, uint32(dG+bU<<3)))
	if base.F64_ne(ak, ak) != 0 {
		goto I
	}
	cm = ak
J:
	*(*float64)(unsafe.Add(a, uint32(bV))) = cm
	goto a
z:
	if l2 == 0 {
		goto a
	}
	bK = 0
	if l2 == 1 {
		bN = l3
		bO = bK
		goto f
	}
	G = 4
	H = l3
	bL = bK
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+40)))
	al = *(*float32)(unsafe.Add(a, uint32(dw+G-4)))
	if base.F32_eq(al, al) != 0 {
		goto L
	}
	ch = math.Float64frombits(uint64(0x7ff8000000000000))
M:
	*(*float64)(unsafe.Add(a, uint32(H))) = ch
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+40)))
	am = *(*float32)(unsafe.Add(a, uint32(dy+G)))
	if base.F32_eq(am, am) != 0 {
		goto N
	}
	ci = math.Float64frombits(uint64(0x7ff8000000000000))
O:
	*(*float64)(unsafe.Add(a, uint32(H+8))) = ci
	bM = H + 16
	ae = bL + 2
	if l2&-2 != ae {
		G = G + 8
		H = bM
		bL = ae
		goto K
	}
	if l2&1 != 0 {
		bN = bM
		bO = ae
		goto f
	}
	goto a
y:
	if l2 == 0 {
		c = 1
		goto b
	}
	if l2 == 1 {
		bI = l3
		bJ = K
		goto g
	}
	E = 4
	F = l3
	bG = K
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+40)))
	aa = *(*int32)(unsafe.Add(a, uint32(dq+E-4)))
	if aa < 0 {
		goto Q
	}
	cc = base.I64_extend_i32_u(aa) | -541165879296
R:
	*(*int64)(unsafe.Add(a, uint32(F))) = cc
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+40)))
	ab = *(*int32)(unsafe.Add(a, uint32(ds+E)))
	if ab < 0 {
		goto S
	}
	cd = base.I64_extend_i32_u(ab) | -541165879296
T:
	*(*int64)(unsafe.Add(a, uint32(F+8))) = cd
	bH = F + 16
	ac = bG + 2
	if l2&-2 != ac {
		E = E + 8
		F = bH
		bG = ac
		goto P
	}
	if l2&1 != 0 {
		bI = bH
		bJ = ac
		goto g
	}
	goto a
x:
	if l2 == 0 {
		c = 1
		goto b
	}
	bz = 0
	if l2 == 1 {
		bE = l3
		bF = bz
		goto h
	}
	C = 4
	D = l3
	bA = bz
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = 40
	dk = *(*int32)(unsafe.Add(a, uint32(dj+bB)))
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(dk+C-4))))
	cb = -541165879296
	*(*int64)(unsafe.Add(a, uint32(D))) = dZ | cb
	bC = 8
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+bB)))
	d0 = int64(*(*uint32)(unsafe.Add(a, uint32(dm+C))))
	*(*int64)(unsafe.Add(a, uint32(D+bC))) = d0 | cb
	bD = D + 16
	Z = bA + 2
	if l2&-2 != Z {
		C = C + bC
		D = bD
		bA = Z
		goto U
	}
	if l2&1 != 0 {
		bE = bD
		bF = Z
		goto h
	}
	goto a
w:
	if l2 == 0 {
		c = 1
		goto b
	}
	bs = 0
	if l2 == 1 {
		bx = l3
		by = bs
		goto i
	}
	A = 2
	B = l3
	bt = bs
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = 40
	de = *(*int32)(unsafe.Add(a, uint32(dd+bu)))
	bv = 2
	dW = int64(*(*uint16)(unsafe.Add(a, uint32(de+A-bv))))
	ca = -541165879296
	*(*int64)(unsafe.Add(a, uint32(B))) = dW | ca
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+bu)))
	dX = int64(*(*uint16)(unsafe.Add(a, uint32(dg+A))))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = dX | ca
	bw = B + 16
	Y = bt + bv
	if l2&-2 != Y {
		A = A + 4
		B = bw
		bt = Y
		goto V
	}
	if l2&1 != 0 {
		bx = bw
		by = Y
		goto i
	}
	goto a
v:
	if l2 == 0 {
		c = 1
		goto b
	}
	bl = 0
	if l2 == 1 {
		bq = l3
		br = bl
		goto j
	}
	y = 2
	z = l3
	bm = bl
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = 40
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+bn)))
	bo = 2
	dT = int64(*(*int16)(unsafe.Add(a, uint32(c8+y-bo))))
	b8 = 4294967295
	b9 = -541165879296
	*(*int64)(unsafe.Add(a, uint32(z))) = dT&b8 | b9
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+bn)))
	dU = int64(*(*int16)(unsafe.Add(a, uint32(da+y))))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = dU&b8 | b9
	bp = z + 16
	X = bm + bo
	if l2&-2 != X {
		y = y + 4
		z = bp
		bm = X
		goto W
	}
	if l2&1 != 0 {
		bq = bp
		br = X
		goto j
	}
	goto a
u:
	if l2 == 0 {
		c = 1
		goto b
	}
	bg = 0
	if l2 == 1 {
		bj = l3
		bk = bg
		goto k
	}
	w = l3
	x = bg
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = 40
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+bh)))
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(c2+x))))
	b7 = -541165879296
	*(*int64)(unsafe.Add(a, uint32(w))) = dQ | b7
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+bh)))
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(c4+x+1))))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = dR | b7
	bi = w + 16
	W = x + 2
	if l2&-2 != W {
		w = bi
		x = W
		goto X
	}
	if l2&1 != 0 {
		bj = bi
		bk = W
		goto k
	}
	goto a
t:
	if l2 == 0 {
		c = 1
		goto b
	}
	bb = 0
	if l2 == 1 {
		be = l3
		bf = bb
		goto l
	}
	u = l3
	v = bb
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = 40
	cW = *(*int32)(unsafe.Add(a, uint32(cV+bc)))
	dN = int64(*(*int8)(unsafe.Add(a, uint32(cW+v))))
	b5 = 4294967295
	b6 = -541165879296
	*(*int64)(unsafe.Add(a, uint32(u))) = dN&b5 | b6
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+bc)))
	dO = int64(*(*int8)(unsafe.Add(a, uint32(cY+v+1))))
	*(*int64)(unsafe.Add(a, uint32(u+8))) = dO&b5 | b6
	bd = u + 16
	V = v + 2
	if l2&-2 != V {
		u = bd
		v = V
		goto Y
	}
	if l2&1 != 0 {
		be = bd
		bf = V
		goto l
	}
	goto a
Z:
	aT = l2
	t = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+40)))
	k = *(*int64)(unsafe.Add(a, uint32(cJ+t)))
	S = 0
	if k == 0 {
		goto ab
	}
	cQ = base.B2i32(uint64(k) < 4294967296)
	if uint64(k) < 4294967296 {
		goto ac
	}
	aZ = 2
ad:
	a0 = 0
	m.StepsLeft = b - 1
	g = Fn5350(m, l0, aZ, a0, S)
	a = m.M
	b = m.StepsLeft
	if g == a0 {
		a7 = S
		goto ae
	}
	a1 = g + 8
	cR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(cS) < 3 {
		goto af
	}
	a2 = cR
ag:
	*(*uint32)(unsafe.Add(a, uint32(a2))) = uint32(k)
	if uint64(k) < 4294967296 {
		goto ah
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(cU) < 3 {
		goto ai
	}
	a3 = cT
aj:
	a4 = a3
	a5 = base.I32_wrap_i64(int64(uint64(k) >> 32))
	a6 = g
ak:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a5
	a7 = a6
ae:
	q = a7
m:
	a8 = 0
	a9 = base.B2i32(q != a8)
	if q == a8 {
		c = a9
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3+t))) = base.I64_extend_i32_u(q) | -493921239040
	ba = aT - 1
	if ba != 0 {
		aT = ba
		t = t + 8
		goto aa
	}
	c = a9
	goto b
C:
	aB = 1
	if l2 == 0 {
		c = aB
		goto b
	}
	aC = l2
	s = K
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+40)))
	ah = *(*int64)(unsafe.Add(a, uint32(cu+s)))
	b4 = ah >> 63
	j = ah ^ b4 - b4
	P = 0
	if j == 0 {
		goto am
	}
	cB = base.B2i32(uint64(j) < 4294967296)
	if uint64(j) < 4294967296 {
		goto an
	}
	aI = 2
ao:
	aJ = 0
	m.StepsLeft = b - 1
	e = Fn5350(m, l0, aI, aJ, P)
	a = m.M
	b = m.StepsLeft
	if e == aJ {
		aQ = P
		goto ap
	}
	aK = e + 8
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(cD) < 3 {
		goto aq
	}
	aL = cC
ar:
	*(*uint32)(unsafe.Add(a, uint32(aL))) = uint32(j)
	if uint64(j) < 4294967296 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(cF) < 3 {
		goto at
	}
	aM = cE
au:
	aN = aM
	aO = base.I32_wrap_i64(int64(uint64(j) >> 32))
	aP = e
av:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aO
	aQ = aP
ap:
	h = aQ
n:
	aR = 0
	if base.B2i32(h == aR)|base.B2i32(0 <= ah) == aR {
		goto aw
	}
	if h != 0 {
		goto o
	}
	m.StepsLeft = b
	return 0
D:
	if l2 != 0 {
		goto Z
	}
	goto a
E:
	ar = 1
	if l2 == 0 {
		c = ar
		goto b
	}
	N = 0
	as = l2
	O = l3
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+40)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(cs+N))))
	au = at << 16 & -2147483648
	i = at & 32767
	if i != 0 {
		goto ay
	}
	az = au
az:
	b2 = base.I64_extend_i32_u(az) << 32
	cg = base.F64_reinterpret_i64(b2)
	if base.F64_ne(cg, cg) != 0 {
		goto aA
	}
	b3 = b2
aB:
	*(*int64)(unsafe.Add(a, uint32(O))) = b3
	aA = as - 1
	if aA != 0 {
		N = N + 2
		as = aA
		O = O + 8
		goto ax
	}
	c = ar
	goto b
p:
	ap = 25494080
	goto q
r:
	aq = 25493792
	goto s
ay:
	av = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(i)))%32)) | int64(au))
	if uint32(i) <= 1023 {
		goto aC
	}
	ax = i
	ay = av
aD:
	az = ay + ax<<10
	goto az
aC:
	aw = base.I32_clz(i) - 21
	ax = i << (uint(aw) % 32)
	ay = av - aw<<20
	goto aD
aA:
	b3 = 9221120237041090560
	goto aB
aE:
	c = aB
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l3+s))) = base.I64_extend_i32_u(h) | -493921239040
	aS = aC - 1
	if aS != 0 {
		aC = aS
		s = s + 8
		goto al
	}
	goto aE
am:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1313)))
	if uint32(P) < uint32(cv) {
		goto aF
	}
	m.StepsLeft = b - 1
	cA = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = cA
c:
	if d == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	aH = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aH))
	aN = d
	aO = aH
	aP = d
	goto av
aF:
	Q = l + 1424
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = R + 24
	if !(uint32(aD) <= uint32(cw)) {
		m.StepsLeft = b - 1
		cz = Fn3395(m, l0, 1, 42, 16, Q)
		a = m.M
		b = m.StepsLeft
		d = cz
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aE
	cx = *(*int32)(unsafe.Add(a, uint32(l)+1440))
	aF = cx + aE
	*(*int32)(unsafe.Add(a, uint32(l)+1440)) = aF
	aG = R + 8
	if aF != 200 {
		d = aG
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1432)) = cy
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = Q
	d = aG
	goto c
aG:
	h = 0
	goto n
an:
	aI = 1
	goto ao
aq:
	aL = aK
	goto ar
as:
	h = e
	goto n
at:
	aM = aK
	goto au
aw:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	cH = cG | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(cH))
	goto o
ab:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1313)))
	if uint32(S) < uint32(cK) {
		goto aH
	}
	m.StepsLeft = b - 1
	cP = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = cP
d:
	if f == 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	aY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(aY))
	a4 = f
	a5 = aY
	a6 = f
	goto ak
aH:
	T = o + 1424
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = U + 24
	if !(uint32(aU) <= uint32(cL)) {
		m.StepsLeft = b - 1
		cO = Fn3395(m, l0, 1, 42, 16, T)
		a = m.M
		b = m.StepsLeft
		f = cO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aV
	cM = *(*int32)(unsafe.Add(a, uint32(o)+1440))
	aW = cM + aV
	*(*int32)(unsafe.Add(a, uint32(o)+1440)) = aW
	aX = U + 8
	if aW != 200 {
		f = aX
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+156))
	*(*int32)(unsafe.Add(a, uint32(o)+1432)) = cN
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = T
	f = aX
	goto d
aI:
	q = 0
	goto m
ac:
	aZ = 1
	goto ad
af:
	a2 = a1
	goto ag
ah:
	q = g
	goto m
ai:
	a3 = a1
	goto aj
l:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+40)))
	dP = int64(*(*int8)(unsafe.Add(a, uint32(c0+bf))))
	*(*int64)(unsafe.Add(a, uint32(be))) = dP&4294967295 | -541165879296
	goto a
k:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+40)))
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(c6+bk))))
	*(*int64)(unsafe.Add(a, uint32(bj))) = dS | -541165879296
	goto a
j:
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+40)))
	dV = int64(*(*int16)(unsafe.Add(a, uint32(dc+br<<1))))
	*(*int64)(unsafe.Add(a, uint32(bq))) = dV&4294967295 | -541165879296
	goto a
i:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+40)))
	dY = int64(*(*uint16)(unsafe.Add(a, uint32(di+by<<1))))
	*(*int64)(unsafe.Add(a, uint32(bx))) = dY | -541165879296
	goto a
h:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+40)))
	d1 = int64(*(*uint32)(unsafe.Add(a, uint32(do+bF<<2))))
	*(*int64)(unsafe.Add(a, uint32(bE))) = d1 | -541165879296
	goto a
g:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+40)))
	ad = *(*int32)(unsafe.Add(a, uint32(du+bJ<<2)))
	if ad < 0 {
		goto aJ
	}
	ce = base.I64_extend_i32_u(ad) | -541165879296
aK:
	*(*int64)(unsafe.Add(a, uint32(bI))) = ce
	goto a
Q:
	cc = base.I64_reinterpret_f64(base.F64_convert_i32_u(aa))
	goto R
S:
	cd = base.I64_reinterpret_f64(base.F64_convert_i32_u(ab))
	goto T
aJ:
	ce = base.I64_reinterpret_f64(base.F64_convert_i32_u(ad))
	goto aK
f:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+40)))
	an = *(*float32)(unsafe.Add(a, uint32(dA+bO<<2)))
	if base.F32_eq(an, an) != 0 {
		goto aL
	}
	cj = math.Float64frombits(uint64(0x7ff8000000000000))
aM:
	*(*float64)(unsafe.Add(a, uint32(bN))) = cj
	goto a
L:
	ch = base.F64_promote_f32(al)
	goto M
N:
	ci = base.F64_promote_f32(am)
	goto O
aL:
	cj = base.F64_promote_f32(an)
	goto aM
G:
	r = 0
	bQ = bP
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = r + l3
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+40)))
	ai = *(*float64)(unsafe.Add(a, uint32(dC+r)))
	if base.F64_ne(ai, ai) != 0 {
		goto aO
	}
	ck = ai
aP:
	*(*float64)(unsafe.Add(a, uint32(bR))) = ck
	bS = 8
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+40)))
	aj = *(*float64)(unsafe.Add(a, uint32(dE+r+bS)))
	if base.F64_ne(aj, aj) != 0 {
		goto aQ
	}
	cl = aj
aR:
	*(*float64)(unsafe.Add(a, uint32(bR+bS))) = cl
	bT = r + 16
	af = bQ + 2
	if l2&-2 != af {
		r = bT
		bQ = af
		goto aN
	}
	if l2&1 == 0 {
		goto a
	}
	bU = af
	bV = bT + l3
	goto H
aO:
	ck = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aP
aQ:
	cl = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aR
I:
	cm = math.Float64frombits(uint64(0x7ff8000000000000))
	goto J
e:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+40)))
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(dM+b1))))
	*(*int64)(unsafe.Add(a, uint32(b0))) = d4 | -541165879296
	c = bW
	goto b
}
func Fn6629(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cf, c, f, cg, L, t, u, ch, v, w, ci, N, T, cj, ck int32
	var O, x, U, V, W, aJ, cl, aK, cm, cn, co, aL, cp, X, cq, Y int32
	var cr, cs, Z, aa, ct, ab, aM, h, y, cu, cv, aN, cw, cx, cy, aO int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, aP, ac, aQ, i, z, cI, cJ int32
	var aR, cK, cL, cM, aS, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aT, aU int32
	var ad, aV, cW, aW, P, ae, aX, af, ag, aY, aZ, ah, a0, a1, a2, ai int32
	var a3, aj, ak, al, cX, a4, a5, am, cY, a6, a7, an, cZ, ao, ap, c0 int32
	var aq, a8, j, A, c1, c2, a9, c3, c4, c5, ba, c6, c7, c8, c9, da int32
	var db, dc, dd, de, bb, ar, bc, k, B, df, dg, bd, dh, di, dj, be int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, bf, bg, bh, bi, bj, dt, C int32
	var D, g, as, at, E, du, dv, bk, dw, dx, dy, bl, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, F, G, q, H, dI, bm, dJ, bn, bo, dK, au int32
	var bp, bq, dL, br, av, bs, bt, bu, l, dM, Q, bv, bw, dN, bx, dO int32
	var by, dP, bz, bA, R, dQ, bB, bC, bD, bE, bF, bG, r, s, bH, bI int32
	var aw, ax, bJ, ay, bK, bL, bM, bN, az, bO, aA, bP, bQ, aB, aC, bR int32
	var bS, bT, bU, e, d, bV, dR, aD, dS, n, I, dT, dU, bW, dV, dW int32
	var dX, bX, dY, dZ, d0, d1, d2, d3, d4, d5, bY, o, J, d6, d7, bZ int32
	var d8, d9, ea, b0, eb, ec, ed, ee, ef, eg, eh, b1, ei, b2, b3, p int32
	var K, ej, ek, b4, el, em, en, b5, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, aE, aF, b6, b7, b8, ey, b9, ca, ez, aG, eA, eB, eC int32
	var aH, cb, cc, cd, ce, eD, aI int64
	_ = eC
	S = 0
	cf = m.G0
	c = cf - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f != 0 {
		goto l
	}
	L = S
m:
	t = f + L<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	u = t + L<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	if f == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(ch) {
		N = t
		T = f
		goto k
	}
	v = f + 4
	w = L<<2 + f + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) <= uint32(w) {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(ci) < 2 {
		v = v + 4
		w = w + 8
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	N = w
	T = v
k:
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	if N == u {
		goto e
	}
	ck = m.G1
	O = ck + 172
	x = N
	U = T
	V = S
	W = S
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	if aJ == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	m.StepsLeft = b - 1
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8452998)
	a = m.M
	b = m.StepsLeft
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aL)
	if co == aL {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = cp
t:
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if X == cq {
		C = x
		D = U
		g = X
		as = V
		at = W
		goto u
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	Y = base.I32_wrap_i64(aH)
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aH
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = c + 40
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ct&1 != 0 {
		goto v
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP
	ac = *(*int32)(unsafe.Add(a, uint32(Z)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aP
	if aQ != 0 {
		goto w
	}
x:
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	if i == 0 {
		goto c
	}
	z = i & -1048576
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if cI == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aR = cJ & -4
z:
	cK = *(*int32)(unsafe.Add(a, uint32(aR)))
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)+8))))
	if cL == 0 {
		goto c
	}
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(cM)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+32))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	if cN == 1 {
		goto A
	}
B:
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, cS, i, cU)
	a = m.M
	b = m.StepsLeft
c:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cV - 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aU = 32 - aT
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = -2
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = cW * -480352335
	if uint32(aW) <= 1 {
		goto C
	}
	P = aW & aV
D:
	ae = int32(uint32(P) >> (uint(aT) % 32))
	aX = 2
	af = ad + ae<<(uint(aX)%32)
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ag) < uint32(aX) {
		goto E
	}
	aZ = -1
	ah = 1
	a0 = ae
	a1 = af
	a2 = ag
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 | ai
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = (ah + a0) & int32(int64(aZ<<(uint(aU)%32))^int64(aZ))
	ak = a3 + aj<<2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(ai) < uint32(al) {
		ah = ah + ai
		a0 = aj
		a1 = ak
		a2 = al
		goto F
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	a4 = ak
	a5 = al
	am = a3 + int32(1)<<(uint(32-cX)%32)<<2 + aj<<3
G:
	if a5 == 1 {
		goto H
	}
	a7 = P
I:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a7
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(am))) = cs
	an = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cZ + an
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(an)
	bg = Y
	bh = base.I32_wrap_i64(int64(uint64(aH) >> 32))
	bi = an
	bj = W
J:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = bg
	D = bh
	g = dt
	as = bi
	at = bj
u:
	if g == 0 {
		F = C
		G = D
		goto f
	}
	E = g & -1048576
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if du == 0 {
		goto K
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g-8)))
	bk = dv & -4
L:
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dw)+8))))
	if dx == 0 {
		F = C
		G = D
		goto f
	}
	dy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(dy)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		F = C
		G = D
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	if dz == 1 {
		goto M
	}
N:
	dD = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, dD, g, dF)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = dH
	G = dG
f:
	q = F + 8
	H = G + 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) <= uint32(q) {
		goto P
	}
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(dI) < 2 {
		q = q + 8
		H = H + 4
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	if q != u {
		x = q
		U = H
		V = as
		W = at
		goto q
	}
	if as&1 == 0 {
		goto b
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb + 256
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = 32 - base.I32_wrap_i64(cb)&255
	bo = int32(1) << (uint(bn) % 32)
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dK != 0 {
		goto Q
	}
	au = 0
R:
	if uint32(bm+dJ) < uint32(int32(uint32(au*3)>>2)) {
		goto b
	}
	bp = 2
	if uint32(bm) < uint32(int32(uint32(au)>>(uint(bp)%32))) {
		goto S
	}
	bq = bo
T:
	m.StepsLeft = b - 1
	dL = Fn6608(m, l0, bq)
	a = m.M
	b = m.StepsLeft
	if dL != 2 {
		goto b
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = br
	cc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc + 256
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == br {
		goto b
	}
	bs = 32 - base.I32_wrap_i64(cc)&255
	bt = int32(1) << (uint(bs) % 32)
	if 2 <= uint32(bs) {
		goto U
	}
	bA = bt
	R = av
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = dQ & -2
	bB = bA - 1
	if bB != 0 {
		bA = bB
		R = R + 4
		goto V
	}
W:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bC == 0 {
		goto b
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	bD = base.I32_wrap_i64(cd) & 255
	bE = 32 - bD
	bF = int32(1) << (uint(bE) % 32)
	bG = bD
	r = bC
	s = 0
	bH = bE
	ce = cd
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 2
	aw = r + s<<(uint(bI)%32)
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	bJ = 0
	if base.B2i32(uint32(bI) <= uint32(ax))&base.B2i32(ax&1 == bJ) == bJ {
		goto Y
	}
	ay = int32(uint32(ax) >> (uint(bG) % 32))
	bK = r + ay<<2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL&1 != 0 {
		goto Z
	}
	aB = ay
	aC = bK
	bR = bL
aa:
	if aB == s {
		goto a
	}
	bS = 2
	bT = r + bF<<(uint(bS)%32)
	bU = 3
	e = bT + aB<<(uint(bU)%32)
	d = bT + s<<(uint(bU)%32)
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if uint32(bS) <= uint32(bR) {
		goto ab
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b2
	if b3 != 0 {
		goto ac
	}
ad:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == 0 {
		goto a
	}
	K = p & -1048576
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if ej == 0 {
		goto ae
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p-8)))
	b4 = ek & -4
af:
	el = *(*int32)(unsafe.Add(a, uint32(b4)))
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(el)+8))))
	if em == 0 {
		goto a
	}
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(en)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)+32))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+16)))
	if eo == 1 {
		goto ag
	}
ah:
	es = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(et<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, es, p, eu)
	a = m.M
	b = m.StepsLeft
a:
	ev = *(*int32)(unsafe.Add(a, uint32(aw)))
	ew = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew
	*(*int32)(unsafe.Add(a, uint32(aC))) = ev | 1
	eD = *(*int64)(unsafe.Add(a, uint32(l0)))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = ex
	aF = s
	aI = eD
ai:
	if aE == 0 {
		goto b
	}
	b6 = base.I32_wrap_i64(aI) & 255
	b7 = 32 - b6
	b8 = int32(1) << (uint(b7) % 32)
	if uint32(aF) < uint32(b8) {
		bF = b8
		bG = b6
		r = aE
		s = aF
		bH = b7
		ce = aI
		goto X
	}
b:
	if at == 0 {
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b9 = ey << 2
	if 12 <= uint32(b9) {
		goto aj
	}
	aG = 4
ak:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eA == 0 {
		goto e
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if int32(uint32(aG)>>(uint(32-eB)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	eC = Fn6608(m, l0, aG)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
l:
	L = int32(1) << (uint(32-cg) % 32)
	goto m
n:
	N = t
	T = 0
	goto k
s:
	ao = c + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if c0&1 != 0 {
		goto al
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb
	ar = *(*int32)(unsafe.Add(a, uint32(ao)))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bb
	if bc != 0 {
		goto am
	}
an:
	k = *(*int32)(unsafe.Add(a, uint32(ar)))
	if k == 0 {
		goto d
	}
	B = k & -1048576
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if df == 0 {
		goto ao
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k-8)))
	bd = dg & -4
ap:
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dh)+8))))
	if di == 0 {
		goto d
	}
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(dj)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+32))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(be)+16)))
	if dk == 1 {
		goto aq
	}
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, dp, k, dr)
	a = m.M
	b = m.StepsLeft
d:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ds - 1
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(bf)
	bg = x
	bh = U
	bi = V
	bj = bf
	goto J
r:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aK)
	X = aK
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 0
	if aM != 0 {
		goto as
	}
at:
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	if h == 0 {
		goto g
	}
	y = h & -1048576
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if cu == 0 {
		goto au
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h-8)))
	aN = cv & -4
av:
	cw = *(*int32)(unsafe.Add(a, uint32(aN)))
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cw)+8))))
	if cx == 0 {
		goto g
	}
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(cy)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+32))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	if cz == 1 {
		goto aw
	}
ax:
	cE = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, cE, h, cG)
	a = m.M
	b = m.StepsLeft
g:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cH + 1
	goto c
as:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	aN = y + 32
	goto av
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+68))
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC+172)))
	if cB != cD {
		goto g
	}
	goto ax
w:
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	aR = z + 32
	goto z
A:
	cO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+68))
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+172)))
	if cP != cR {
		goto c
	}
	goto B
C:
	P = aV
	goto D
E:
	if ad != 0 {
		goto ay
	}
	aY = 0
az:
	a4 = af
	a5 = ag
	am = ad + aY<<2 + ae<<3
	goto G
ay:
	aY = int32(1) << (uint(aU) % 32)
	goto az
H:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY - a6
	a7 = P | a6
	goto I
al:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 0
	if a8 != 0 {
		goto aA
	}
aB:
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	if j == 0 {
		goto h
	}
	A = j & -1048576
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c1 == 0 {
		goto aC
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j-8)))
	a9 = c2 & -4
aD:
	c3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c3)+8))))
	if c4 == 0 {
		goto h
	}
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(c5)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)+32))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if c6 == 1 {
		goto aE
	}
aF:
	db = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, db, j, dd)
	a = m.M
	b = m.StepsLeft
h:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = de + 1
	goto d
aA:
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	a9 = A + 32
	goto aD
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+68))
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9+172)))
	if c8 != da {
		goto h
	}
	goto aF
am:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	bd = B + 32
	goto ap
aq:
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+68))
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn+172)))
	if dm != do {
		goto d
	}
	goto ar
K:
	bk = E + 32
	goto L
M:
	dA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+68))
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if dB != dC {
		F = C
		G = D
		goto f
	}
	goto N
Q:
	au = bo
	goto R
S:
	bq = bp << (uint(bn) % 32)
	goto T
U:
	bu = bt & -4
	l = av
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = -2
	*(*int32)(unsafe.Add(a, uint32(l))) = dM & Q
	bv = 4
	bw = l + bv
	dN = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = dN & Q
	bx = l + 8
	dO = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dO & Q
	by = l + 12
	dP = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dP & Q
	bz = bu - bv
	if bz != 0 {
		bu = bz
		l = l + 16
		goto aG
	}
	goto W
Y:
	aE = r
	aF = s + 1
	aI = ce
	goto ai
Z:
	bM = -1
	bN = ay
	az = 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	aA = (bN + az) & int32(int64(bM<<(uint(bH)%32))^int64(bM))
	bP = r + aA<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ&bO != 0 {
		bN = aA
		az = az + bO
		goto aH
	}
	aB = aA
	aC = bP
	bR = bQ
	goto aa
ab:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == aD {
		goto i
	}
	I = n & -1048576
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if dT == 0 {
		goto aI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n-8)))
	bW = dU & -4
aJ:
	dV = *(*int32)(unsafe.Add(a, uint32(bW)))
	dW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV)+8))))
	if dW == 0 {
		goto i
	}
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(dX)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)+32))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+16)))
	if dY == 1 {
		goto aK
	}
aL:
	d2 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, d2, n, d4)
	a = m.M
	b = m.StepsLeft
i:
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = dR
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d5
	if bY != 0 {
		goto aM
	}
aN:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto j
	}
	J = o & -1048576
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if d6 == 0 {
		goto aO
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o-8)))
	bZ = d7 & -4
aP:
	d8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d8)+8))))
	if d9 == 0 {
		goto j
	}
	ea = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(ea)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+32))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+16)))
	if eb == 1 {
		goto aQ
	}
aR:
	ef = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, ef, o, eh)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dS
	if b1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	goto a
aI:
	bW = I + 32
	goto aJ
aK:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+68))
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if d0 != d1 {
		goto i
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	bZ = J + 32
	goto aP
aQ:
	ec = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+68))
	ee = *(*int32)(unsafe.Add(a, uint32(O)))
	if ed != ee {
		goto j
	}
	goto aR
ac:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	b4 = K + 32
	goto af
ag:
	ep = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+68))
	er = *(*int32)(unsafe.Add(a, uint32(O)))
	if eq != er {
		goto a
	}
	goto ah
aj:
	ca = 1
	ez = base.I32_div_u_s(b9|2, int32(3))
	aG = ca << (uint(0-base.I32_clz(ez-ca)) % 32)
	goto ak
}
func Fn6729(m *base.Module, l0 int32) {
	var t uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c0, j, c1, be, c2, c3, ai, c4, c5, c6, c7, c8, E, c9, da, db int32
	var o, bf, bg, bh, bi, k, d, dc, c, dd, bj, bk, bl, de, p, df int32
	var bm, aj, ak, F, dg, q, al, dh, G, u, e, v, am, f, di, bn int32
	var dj, dk, an, dl, dm, dn, do, dp, bo, dq, w, bp, ao, bq, H, br int32
	var bs, bt, bu, ap, bv, bw, bx, dr, by, bz, bA, bB, bC, aq, ar, as int32
	var bD, ds, bE, bF, bG, at, au, bH, dt, du, bI, bJ, dv, dw, I, dx int32
	var bK, dy, dz, dA, dB, dC, bL, x, J, bM, dD, dE, dF, bN, bO, dG int32
	var av, dH, dI, dJ, dK, y, dL, g, K, bP, dM, bQ, bR, L, dN, bS int32
	var bT, bU, bV, aw, ax, ay, az, aA, dO, aB, N, dP, aC, aD, dQ, bW int32
	var aE, bX, dR, dS, dT, dU, bY, dV, bZ, dW, dX, dY, dZ, aF, aG, aH int32
	var r, s, O, b0, b1, aI, aJ, b2, b3, b4, aK, aL, b5, P, Q, d0 int32
	var d1, b6, b7, b8, b9, ca, aM, aN, aO, aP, d2, d3, d4, cb, R, cc int32
	var S, T, d5, d6, d7, cd, ce, d8, d9, ea, eb, ec, ed, ee, ef, z int32
	var h, U, cf, eg, cg, ch, V, eh, ci, cj, ck, cl, aQ, aR, aS, aT int32
	var aU, ei, aV, W, ej, aW, aX, ek, cm, aY, cn, el, em, en, eo, co int32
	var ep, cp, eq, er, l, aZ, n, A, cq, X, Y, cr, cs, ct, a0, a1 int32
	var cu, cv, Z, aa, es, et, cw, cx, cy, B, C, D, eu, ev, ew, ex int32
	var cz, ab, cA, ac, ad, ey, ez, eA, cB, cC, ae, i, af, cD, eB, cE int32
	var cF, ag, eC, cG, cH, cI, cJ, a2, a3, a4, a5, a6, eD, a7, ah, eE int32
	var a8, a9, eF, cK, ba, cL, eG, eH, eI, eJ, cM, eK, cN, cO, eL, cP int32
	var eM, eN, cQ, eO, eP, cR, eQ, eR, eS, eT, bb, eU, eV, cS, eW, bc int32
	var eX, cT, cU, eY, eZ, cV, e0, e1, cW, e2, e3, e4, e5, bd, e6, e7 int32
	var cX, e8, e9 int32
	var cY, cZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = db, dx, dC, dJ, dP, d7, ej, ew, eA, eE, eU, eW, e6, e8
	c0 = m.G0
	j = c0 - 16
	m.G0 = j
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	be = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+172)))
	if be == c3 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ai
	c4 = 3
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(ai+776)))
	if c5 == 0 {
		goto n
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if c6&1 != 0 {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn6654(m, c7, j+4)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ai
	c8 = 3
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(c8)
	m.StepsLeft = b - 1
	Fn6653(m, j+4)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(l0)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+1284)) = 0
	if E != 0 {
		goto w
	}
x:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	*(*int32)(unsafe.Add(a, uint32(l0)+1384)) = 0
	if o != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = k + 88
	dc = m.G0
	c = dc - 48
	m.G0 = c
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd == 0 {
		goto d
	}
	bj = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	bk = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bk
	m.StepsLeft = b - 1
	bl = Fn1044(m, bj)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto A
	}
	dE = m.G1
	*(*int32)(unsafe.Add(a, uint32(dE+40))) = bl
B:
	cP = 8530256
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM+40)))
	m.StepsLeft = b - 1
	cQ = Fn927(m, eN)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, _consts[33]))
	if eO < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	eP = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cR = eP
D:
	eQ = *(*int32)(unsafe.Add(a, _consts[34]))
	eR = *(*int32)(unsafe.Add(a, _consts[35]))
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if eS == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	eT = Fn1018(m, cP)
	a = m.M
	b = m.StepsLeft
	bb = 25925896
	m.StepsLeft = b - 1
	eU = Fn985(m, cP, eT, 1, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bb)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	eV = Fn1018(m, cQ)
	a = m.M
	b = m.StepsLeft
	cS = 25925896
	m.StepsLeft = b - 1
	eW = Fn985(m, cQ, eV, 1, cS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[35])) = eR
	*(*int32)(unsafe.Add(a, _consts[34])) = eQ
	if base.B2i32(cR == 0) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if l0 != be {
		goto H
	}
	goto v
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if bf != 56 {
		goto I
	}
J:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if bg != 56 {
		goto K
	}
L:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bh != 56 {
		goto M
	}
N:
	bi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bi != 56 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto z
I:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, bi)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5613(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6746(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e9 = Fn5612(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e9)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 16
	m.StepsLeft = b
	return
e:
	eX = m.G1
	cT = 40
	*(*int32)(unsafe.Add(a, uint32(eX+cT))) = bc
	cU = 8530192
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+cT)))
	m.StepsLeft = b - 1
	cV = Fn927(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, _consts[33]))
	if e0 < 0 {
		goto R
	}
	m.StepsLeft = b - 1
	e1 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cW = e1
S:
	e2 = *(*int32)(unsafe.Add(a, _consts[34]))
	e3 = *(*int32)(unsafe.Add(a, _consts[35]))
	e4 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if e4 == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	e5 = Fn1018(m, cU)
	a = m.M
	b = m.StepsLeft
	bd = 25925896
	m.StepsLeft = b - 1
	e6 = Fn985(m, cU, e5, 1, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bd)
	a = m.M
	b = m.StepsLeft
T:
	m.StepsLeft = b - 1
	e7 = Fn1018(m, cV)
	a = m.M
	b = m.StepsLeft
	cX = 25925896
	m.StepsLeft = b - 1
	e8 = Fn985(m, cV, e7, 1, cX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[35])) = e3
	*(*int32)(unsafe.Add(a, _consts[34])) = e2
	if base.B2i32(cW == 0) == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eL = m.G1
	*(*int32)(unsafe.Add(a, uint32(eL+40))) = cO
	goto B
W:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 48
	goto Q
b:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if d8 != d9+ea {
		goto p
	}
X:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	cZ = 4
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cZ
	m.StepsLeft = b - 1
	Fn5430(m, c+4, k+144)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	cf = U & 128
	eg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cg = U & 15
	if cg == z {
		aR = z
		aS = z
		goto f
	}
	ch = m.G1
	V = ch + 52
	eh = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eh != ci&1073741823 {
		aW = 63
		goto g
	}
	if U&3 != 1 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cj == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cj - 1
	aX = 0
Y:
	if aX != 0 {
		bc = aX
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ek != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cp != 0 {
		goto ab
	}
ac:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	cz = Fn1044(m, ex)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		cO = cz
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cA != 0 {
		goto ad
	}
ae:
	if ab != 4 {
		goto af
	}
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cC != 4 {
		goto ah
	}
ai:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	cD = af & 128
	eB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cE = af & 15
	if cE == ae {
		a3 = ae
		a4 = ae
		goto h
	}
	cF = m.G1
	ag = cF + 52
	eC = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eC != cG&1073741823 {
		a8 = 63
		goto i
	}
	if af&3 != 1 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cH == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cH - 1
	a9 = 0
aj:
	if a9 != 0 {
		bc = a9
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eF != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cN == bk {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if dK != 3035 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	cY = 4
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cY
	m.StepsLeft = b - 1
	Fn5430(m, c+4, k+216)
	a = m.M
	b = m.StepsLeft
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(dL)
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = K & 128
	dM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bQ = K & 15
	if bQ == y {
		ax = y
		ay = y
		goto j
	}
	bR = m.G1
	L = bR + 52
	dN = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dN != bS&1073741823 {
		aC = 63
		goto k
	}
	if K&3 != 1 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bT == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bT - 1
	aD = 0
am:
	if aD != 0 {
		bc = aD
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dQ != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 0 {
		goto ap
	}
aq:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	cb = Fn1044(m, d4)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		cO = cb
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cc != 0 {
		goto ar
	}
as:
	if R != 4 {
		goto at
	}
au:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ce == 4 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
	goto b
av:
	dF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bN = dF << 2
	if 12 <= uint32(bN) {
		goto aw
	}
	av = 4
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dH == 0 {
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if int32(uint32(av)>>(uint(32-dI)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dJ = Fn1135(m, e, av)
	a = m.M
	b = m.StepsLeft
	goto c
A:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if de == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if p != 0 {
		goto ay
	}
	bm = 0
az:
	aj = bm << 2
	ak = p + aj
	F = ak + aj
	if p == 0 {
		goto aA
	}
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1 < uint32(dg) {
		G = p
		u = ak
		goto l
	}
	q = p + 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = q + aj
	if uint32(F) <= uint32(al) {
		G = q
		u = al
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(dh) < 2 {
		q = q + 4
		goto aB
	}
	G = q
	u = al
l:
	if u == F {
		goto c
	}
	e = k + 120
	v = G
	am = u
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if di&1 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+44))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dk - an
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	m.StepsLeft = b - 1
	m.T0[dm].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dn - an
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(do)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if dp == an {
		goto aF
	}
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bK != 0 {
		goto aH
	}
aI:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	bL = 4
	x = am + bL
	J = v + bL
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(x) {
		goto aK
	}
	bM = 4
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(dD) < 2 {
		x = x + bM
		J = J + bM
		goto aJ
	}
aK:
	if x != F {
		v = J
		am = x
		goto aC
	}
	goto av
ay:
	bm = int32(1) << (uint(32-df) % 32)
	goto az
aA:
	G = 0
	u = ak
	goto l
aD:
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bn
	dj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dj + bn
	goto aE
aF:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(bo)
	dq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dq == bo {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = -2
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bq = ao * -480352335
	if uint32(bq) <= 1 {
		goto aL
	}
	H = bq & bp
aM:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bs = int32(uint32(H) >> (uint(br) % 32))
	bt = bs << 2
	bu = w + bt
	ap = *(*int32)(unsafe.Add(a, uint32(bu)))
	if ap == 0 {
		goto a
	}
	bv = 32 - br
	if w != 0 {
		goto aN
	}
	bw = 0
aO:
	bx = w + bw<<2
	if H == ap&-2 {
		goto aP
	}
aQ:
	by = -1
	bz = int32(int64(by<<(uint(bv)%32)) ^ int64(by))
	bA = bz & (bs + 1)
	bB = w + bA<<2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 0 {
		goto a
	}
	aq = 2
	ar = bC
	as = bA
	bD = bB
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == ar&-2 {
		goto aS
	}
aT:
	bE = (aq + as) & bz
	bF = w + bE<<2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG != 0 {
		aq = aq + 1
		ar = bG
		as = bE
		bD = bF
		goto aR
	}
a:
	goto aG
aL:
	H = bp
	goto aM
aN:
	bw = int32(1) << (uint(bv) % 32)
	goto aO
t:
	if uint32(at) < 2 {
		goto a
	}
	if at&1 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
aV:
	du = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = 1
	bJ = du - bI
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bJ
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dw != 0 {
		goto aW
	}
	I = 0
aX:
	if base.B2i32(uint32(I) < 5)|base.B2i32(uint32(int32(uint32(I)>>2)) < uint32(bJ)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dx = Fn1135(m, e, int32(uint32(I)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
aP:
	dr = *(*int32)(unsafe.Add(a, uint32(bt+bx)))
	if dr == ao {
		at = ap
		au = bu
		goto t
	}
	goto aQ
aS:
	ds = *(*int32)(unsafe.Add(a, uint32(bx+as<<2)))
	if ds == ao {
		at = ar
		au = bD
		goto t
	}
	goto aT
aU:
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bH
	dt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dt + bH
	goto aV
aW:
	I = bI << (uint(32-dv) % 32)
	goto aX
aH:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32, int32))(m, dy, dz)
	a = m.M
	b = m.StepsLeft
	goto aI
aw:
	bO = 1
	dG = base.I32_div_u_s(bN|2, int32(3))
	av = bO << (uint(0-base.I32_clz(dG-bO)) % 32)
	goto ax
k:
	aD = aC
	goto am
j:
	az = g + 4
aY:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	dO = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(az))), base.Ui32(aA), base.Ui32(ax)))
	if aA != dO {
		goto aY
	}
	aB = 0
	if base.B2i32(bQ == aB)|base.B2i32(bP == aB) == aB {
		goto aZ
	}
a0:
	N = 0
	if base.B2i32(dM == N)&base.B2i32(N <= aA) != 0 {
		aC = N
		goto k
	}
	dP = base.AtomicNotify(m, az, int32(0), int32(1))
	aC = N
	goto k
s:
	if bP != 0 {
		goto a1
	}
a2:
	bU = bS << 1 & (K << 29) >> 31 & 2147483647
	bV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aw
	if aw == bR+124 {
		ax = bU
		ay = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aw-4))) = bV
	ax = bU
	ay = L
	goto j
a1:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = g + 16
	goto a2
aZ:
	*(*int32)(unsafe.Add(a, uint32(ay)+80)) = 0
	goto a0
an:
	bW = 0
	aE = bW
	bX = bW
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+aE)))
	dT = *(*int32)(unsafe.Add(a, _consts[32]))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+324))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, dS)
	a = m.M
	b = m.StepsLeft
	bY = bX + 1
	dV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(bY) < uint32(dV) {
		aE = aE + 4
		bX = bY
		goto a3
	}
	goto ao
ap:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = dW
	aG = dX
	aH = bZ
	r = dY
	s = dZ
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(O+aH<<(uint(b0)%32)-4)))
	aI = aH - 1
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(O+aI<<(uint(b0)%32)))) = aJ
	if aI|base.B2i32(s == aJ) == aJ {
		goto a5
	}
	ca = aF
	aM = aG
	aN = aI
	aO = r
	aP = s
a6:
	d2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	m.StepsLeft = b - 1
	m.T0[d3].(func(*base.Module, int32, int32, int32))(m, b1, l0, 1)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		aF = ca
		aG = aM
		aH = aN
		r = aO
		s = aP
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	goto aq
a5:
	if O != 4 {
		goto a7
	}
	b4 = 4
	if r == b4 {
		aL = b4
		goto a8
	}
	aK = r
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK
	aL = aK
a8:
	b5 = 1
	if s == b5 {
		goto ba
	}
	P = aL
	Q = aL + s<<2 - 4
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	d1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	b6 = 4
	b7 = P + b6
	b8 = Q - b6
	if uint32(b7) < uint32(b8) {
		P = b7
		Q = b8
		goto bb
	}
	b9 = s
bc:
	ca = aG
	aM = aF
	aN = b9
	aO = O
	aP = 0
	goto a6
a7:
	b2 = 4
	if r == b2 {
		goto bd
	}
	b3 = r
be:
	aK = b3
	goto a9
bd:
	b3 = b2
	goto be
ba:
	b9 = b5
	goto bc
ar:
	S = R
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	if T != 0 {
		goto bg
	}
bh:
	cd = S + 4
	if uint32(cd) < uint32(R+cc<<2) {
		S = cd
		goto bf
	}
	goto as
bg:
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.StepsLeft = b - 1
	d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto bh
at:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto au
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	ec = Fn1039(m, k+168, eb, 0)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto W
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ed != ee+ef {
		goto p
	}
	goto X
g:
	aX = aW
	goto Y
f:
	aT = h + 4
bi:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ei = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aT))), base.Ui32(aU), base.Ui32(aR)))
	if aU != ei {
		goto bi
	}
	aV = 0
	if base.B2i32(cg == aV)|base.B2i32(cf == aV) == aV {
		goto bj
	}
bk:
	W = 0
	if base.B2i32(eg == W)&base.B2i32(W <= aU) != 0 {
		aW = W
		goto g
	}
	ej = base.AtomicNotify(m, aT, int32(0), int32(1))
	aW = W
	goto g
q:
	if cf != 0 {
		goto bl
	}
bm:
	ck = ci << 1 & (U << 29) >> 31 & 2147483647
	cl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aQ
	if aQ == ch+124 {
		aR = ck
		aS = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aQ-4))) = cl
	aR = ck
	aS = V
	goto f
bl:
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = h + 16
	goto bm
bj:
	*(*int32)(unsafe.Add(a, uint32(aS)+80)) = 0
	goto bk
Z:
	cm = 0
	aY = cm
	cn = cm
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+28))
	em = *(*int32)(unsafe.Add(a, uint32(el+aY)))
	en = *(*int32)(unsafe.Add(a, _consts[32]))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+324))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32))(m, em)
	a = m.M
	b = m.StepsLeft
	co = cn + 1
	ep = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(co) < uint32(ep) {
		aY = aY + 4
		cn = co
		goto bn
	}
	goto aa
ab:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	er = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = er
	aZ = cp
	n = eq
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = 2
	X = *(*int32)(unsafe.Add(a, uint32(A+aZ<<(uint(cq)%32)-4)))
	Y = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(A+Y<<(uint(cq)%32)))) = 0
	if Y != 0 {
		goto bp
	}
	if l == 0 {
		goto bq
	}
	if A != 4 {
		goto br
	}
	ct = 4
	if n == ct {
		a1 = ct
		goto bs
	}
	a0 = n
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	a1 = a0
bs:
	cu = 1
	cv = 0
	if l == cu {
		goto bu
	}
	Z = a1
	aa = a1 + l<<2 - 4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(Z)))
	et = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = et
	*(*int32)(unsafe.Add(a, uint32(aa))) = es
	cw = 4
	cx = Z + cw
	cy = aa - cw
	if uint32(cx) < uint32(cy) {
		Z = cx
		aa = cy
		goto bv
	}
	B = l
	C = A
	D = cv
m:
	if X != 0 {
		goto bw
	}
bx:
	if B != 0 {
		l = D
		aZ = B
		n = C
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	goto ac
bp:
	B = Y
	C = n
	D = l
	goto m
bq:
	B = Y
	C = n
	D = l
	goto m
br:
	cr = 4
	if n == cr {
		goto by
	}
	cs = n
bz:
	a0 = cs
	goto bt
by:
	cs = cr
	goto bz
bu:
	B = cu
	C = A
	D = cv
	goto m
bw:
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	m.StepsLeft = b - 1
	ew = m.T0[ev].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto bx
ad:
	ac = ab
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	if ad != 0 {
		goto bB
	}
bC:
	cB = ac + 4
	if uint32(cB) < uint32(ab+cA<<2) {
		ac = cB
		goto bA
	}
	goto ae
bB:
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.StepsLeft = b - 1
	eA = m.T0[ez].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto bC
af:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	goto ai
i:
	a9 = a8
	goto aj
h:
	a5 = i + 4
bD:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	eD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(a5))), base.Ui32(a6), base.Ui32(a3)))
	if a6 != eD {
		goto bD
	}
	a7 = 0
	if base.B2i32(cE == a7)|base.B2i32(cD == a7) == a7 {
		goto bE
	}
bF:
	ah = 0
	if base.B2i32(eB == ah)&base.B2i32(ah <= a6) != 0 {
		a8 = ah
		goto i
	}
	eE = base.AtomicNotify(m, a5, int32(0), int32(1))
	a8 = ah
	goto i
r:
	if cD != 0 {
		goto bG
	}
bH:
	cI = cG << 1 & (af << 29) >> 31 & 2147483647
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a2
	if a2 == cF+124 {
		a3 = cI
		a4 = ag
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a2-4))) = cJ
	a3 = cI
	a4 = ag
	goto h
bG:
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = i + 16
	goto bH
bE:
	*(*int32)(unsafe.Add(a, uint32(a4)+80)) = 0
	goto bF
ak:
	cK = 0
	ba = cK
	cL = cK
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+ba)))
	eI = *(*int32)(unsafe.Add(a, _consts[32]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+324))
	m.StepsLeft = b - 1
	m.T0[eJ].(func(*base.Module, int32))(m, eH)
	a = m.M
	b = m.StepsLeft
	cM = cL + 1
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(cM) < uint32(eK) {
		ba = ba + 4
		cL = cM
		goto bI
	}
	goto al
C:
	cR = 0
	goto D
F:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto G
R:
	cW = 0
	goto S
U:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ce, b, aH, aI, aJ, cf, t, k, u, h, Q, aK, cg, aL, ch, aM int32
	var aN, ci, aO, R, cj, aP, s, aQ, ck, cl, S, aR, aS, cm, cn, w int32
	var x, co, d, F, cp, l, e, cq, aT, cr, aU, j, cs, ct, aV, aW int32
	var i, aX, v, cu, cv, aY, cw, cx, cy, cz, r, aZ, G, cA, cB, a0 int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, y, a1, a2, a3, T, cL, a4 int32
	var cM, z, cN, cO, U, cP, A, a5, a6, a7, V, a8, cQ, cR, a9, ba int32
	var cS, W, bb, H, bc, bd, X, Y, be, bf, cT, bg, bh, bi, bj, bk int32
	var Z, bl, aa, ab, bm, bn, bo, bp, cU, bq, br, bs, ac, bt, B, C int32
	var ad, bu, cV, cW, ae, bv, cX, cY, cZ, af, ag, bw, c0, ah, c1, ai int32
	var bx, aj, c2, ak, by, bz, c3, c4, c5, c6, c7, c8, c9, da, al, db int32
	var g, dc, dd, de, df, dg, dh, di, dj, bA, bB, bC, bD, bE, bF, bG int32
	var n, o, I, am, dk, dl, dm, an, J, dn, ao, do, bH, dp, K, L int32
	var dq, dr, ds, dt, du, bI, ap, dv, dw, N, dx, dy, bJ, dz, dA, dB int32
	var dC, dD, bK, dE, bL, aq, ar, bM, dF, dG, bN, bO, D, O, as, dH int32
	var bP, dI, dJ, dK, dL, dM, p, at, au, dN, dO, bQ, dP, bR, bS, av int32
	var aw, dQ, dR, bT, dS, bU, dT, dU, P, f, ax, ay, dV, dW, bV, dX int32
	var bW, dY, dZ, d0, bX, d1, d2, d3, d4, d5, bY, d6, d7, az, d8, aA int32
	var d9, ea, aB, bZ, b0, eb, ec, ed, aC, aD, aE, E, ee, ef, eg, b1 int32
	var eh, ei, ej, ek, el, q, em, en int32
	var aF, b2, b3, eo, aG, b4, b5, ep, b6, b7, b8, eq, b9, er, ca, cb int64
	var cc, cd int64
	ce = m.G0
	b = ce - 48
	m.G0 = b
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = 12
	aJ = l0 + aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	t = b + aI
	k = aH
	u = 0
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h&1 != 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	ci = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(ci)))
	if base.B2i32(uint32(aO) < 25493792)|base.B2i32(25494656 <= uint32(aO)) != 0 {
		d = h
		F = aN
		goto m
	}
	if h&6 != 0 {
		w = h
		x = k
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if R == 0 {
		w = h
		x = k
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP&64 != 0 {
		goto L
	}
	s = cj
M:
	aQ = aP & 1024
	if aQ != 0 {
		goto N
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	S = cl
O:
	if uint32((S-48)&65535) < 10 {
		goto n
	}
	aR = S & 65535
	switch aR - 73 {
	case 0, 5:
		goto n
	case 1, 2, 3, 4:
		w = h
		x = k
		goto f
	default:
	}
	if aR != 45 {
		w = h
		x = k
		goto f
	}
n:
	if aQ != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + R<<1
	m.StepsLeft = c - 1
	Fn6193(m, b+16, b+32)
	a = m.M
	c = m.StepsLeft
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cm != 0 {
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = cn
	x = aS
f:
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	d = w
	F = co
m:
	cp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = cp & 15
	if l == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cq&64 == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aT == 0 {
		goto S
	}
	j = aT
T:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if d != cs {
		goto U
	}
	aV = j
V:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW != 0 {
		af = aW
		goto p
	}
e:
	an = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	bH = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if bH == an {
		aC = an
		aD = ao
		aE = u
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if dp == 0 {
		aC = an
		aD = ao
		aE = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if K != 0 {
		goto W
	}
X:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	N = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(N)+792))
	*(*int32)(unsafe.Add(a, uint32(N)+792)) = dx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = N
	dy = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dy
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bJ)
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	m.StepsLeft = c - 1
	bK = m.T0[dD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, t, l3, b+32)
	a = m.M
	c = m.StepsLeft
	if bK == bJ {
		goto q
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if dE&1 == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aq&1 == 0 {
		goto r
	}
	ar = int32(uint32(aq) >> 1)
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bM-12)))
	if uint32(dF) <= uint32(ar) {
		goto r
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(bM+ar<<3)))
	b8 = b7 & -4294967296
	if base.B2i32(base.I32_wrap_i64(b7) != 1)&base.B2i32(b8 == -506806140928) != 0 {
		goto Y
	}
	if b8 != -506806140928 {
		D = ar
		O = 3
		goto s
	}
r:
	m.StepsLeft = c - 1
	Fn6985(m, b+40, bL, l0, aq)
	a = m.M
	c = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if bN != 0 {
		goto Z
	}
	bO = u
aa:
	D = bO
	O = base.B2i32(bN != 0)
s:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ap
	if ap != 0 {
		goto ab
	}
	bP = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bP
	if as != 0 {
		goto ad
	}
ae:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dJ)+1152)) = dK
	if bK == 0 {
		goto af
	}
	if O == 0 {
		goto ag
	}
	if O != 3 {
		p = D
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	eq = *(*int64)(unsafe.Add(a, uint32(dM+D<<3)))
	b9 = eq
ah:
	*(*int64)(unsafe.Add(a, uint32(l4))) = b9
	q = 1
b:
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	m.G0 = b + 48
	m.StepsLeft = c
	return q
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	k = E
	u = aE
	goto J
k:
	*(*int64)(unsafe.Add(a, uint32(l4))) = -523986010112
	q = 1
	goto b
i:
	if aC != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if E == 0 {
		goto k
	}
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	b1 = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	if b1 == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if eh == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei
	m.StepsLeft = c - 1
	ej = Fn7010(m, l0, b+24, l3, l2, 0, l4)
	a = m.M
	c = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(b)+16))
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ek))) = el
	q = ej
	goto b
u:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	aC = bZ
	aD = ed
	aE = b0
	goto i
j:
	if p&24 == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = -523986010112
	if p&16 == 0 {
		goto aj
	}
ak:
	P = m.G0
	f = P + -64
	m.G0 = f
	if p&8 != 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	az = *(*int32)(unsafe.Add(a, uint32(d7)))
	if az == 25358736 {
		goto am
	}
	if az == 25454128 {
		goto an
	}
	if az != 25454104 {
		goto ao
	}
	m.StepsLeft = c - 1
	ea = Fn5265(m, t, l3, l4)
	a = m.M
	c = m.StepsLeft
	if ea != 0 {
		goto l
	}
v:
	aB = 0
w:
	m.G0 = f - -64
	q = aB
	goto b
x:
	bZ = 1
	b0 = u
	goto u
y:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dk&8 != 0 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(I+am<<2)+44))
	p = dm
	goto j
a:
	I = n
	am = o
	goto y
z:
	n = bG
	o = 1
	goto a
A:
	n = bF
	o = 2
	goto a
B:
	n = bE
	o = 3
	goto a
C:
	n = bD
	o = 4
	goto a
D:
	n = bC
	o = 5
	goto a
E:
	n = bB
	o = 6
	goto a
aq:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bz = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c3 == d {
		n = e
		o = bz
		goto a
	}
	if l == 1 {
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c4 == d {
		bG = e
		goto z
	}
	if uint32(l) < 3 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c5 == d {
		bF = e
		goto A
	}
	if l == 3 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c6 == d {
		bE = e
		goto B
	}
	if uint32(l) < 5 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c7 == d {
		bD = e
		goto C
	}
	if l == 5 {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c8 == d {
		bC = e
		goto D
	}
	if uint32(l) < 7 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if c9 == d {
		bB = e
		goto E
	}
	if l == 7 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if da == d {
		bA = e
		goto ar
	}
c:
	al = e
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if db&16 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(al)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dc == d {
		n = g
		o = bz
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dd == d {
		bG = g
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if de == d {
		bF = g
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if df == d {
		bE = g
		goto B
	}
	dg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if dg == d {
		bD = g
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if dh == d {
		bC = g
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if di == d {
		bB = g
		goto E
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if dj != d {
		al = g
		goto as
	}
	bA = g
ar:
	n = bA
	o = 7
	goto a
F:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= c0 {
		goto at
	}
au:
	goto o
p:
	ag = af & -8
	if ag == 0 {
		goto e
	}
	bw = af & 7
	if base.B2i32(ag == e)&base.B2i32(uint32(l) <= uint32(bw)) != 0 {
		goto e
	}
	I = ag
	am = bw
	goto y
av:
	U = b + 16
	cP = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if cP == 0 {
		goto aw
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	a6 = 32 - a5
	if A != 0 {
		goto ax
	}
	a7 = 0
ay:
	V = A + a7<<2
	a8 = d & 7
	if a8 != 0 {
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = 192
	if cR&a9 == a9 {
		goto aA
	}
	ba = 20
aB:
	cS = *(*int32)(unsafe.Add(a, uint32(d+ba)))
	W = cS
G:
	bb = W * -1640531527
	if uint32(bb) <= 1 {
		goto aC
	}
	H = bb & -2
aD:
	bc = int32(uint32(H) >> (uint(a5) % 32))
	bd = bc << 2
	X = V + bd
	Y = bd + A
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	if be == 0 {
		B = X
		C = Y
		goto g
	}
	if H == be&-2 {
		goto aE
	}
aF:
	bg = -1
	bh = int32(int64(bg<<(uint(a6)%32)) ^ int64(bg))
	bi = bh & (bc + 1)
	bj = bi << 2
	bk = V + bj
	Z = bj + A
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bl == 0 {
		B = bk
		C = Z
		goto g
	}
	aa = 2
	ab = bk
	bm = bl
	bn = Z
	bo = bi
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if H == bm&-2 {
		goto aH
	}
aI:
	bq = (aa + bo) & bh
	br = bq << 2
	bs = V + br
	ac = br + A
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bt != 0 {
		aa = aa + 1
		ab = bs
		bm = bt
		bn = ac
		bo = bq
		goto aG
	}
	B = bs
	C = ac
g:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(U))) = B
aJ:
	ep = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ep
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	ad = 0
	bu = base.I32_wrap_i64(b6)
	if bu == ad {
		ae = ad
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(b6)>>32)))))
	if uint32(cV) < 2 {
		ae = ad
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bu)))
	ae = cW
H:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ae
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bv == 0 {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if uint32(cY) < 2 {
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	af = cZ
	goto p
I:
	aX = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if aX != 0 {
		z = aX
		goto h
	}
	v = 0
	cu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu-16))))
	if cv&8 != 0 {
		r = v
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if b4&-4294967296 == -515396075520 {
		r = v
		goto d
	}
	aY = base.I32_wrap_i64(b4)
	if aY == 0 {
		r = v
		goto d
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(aY+40)))
	if base.B2i32(b5&8 == 0) == 0 {
		goto aK
	}
	if b5&16 == 0 {
		r = v
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if cw != 0 {
		r = v
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if cx != 0 {
		r = v
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if cy != 0 {
		r = 1
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	r = base.B2i32(cz != 0)
d:
	aZ = r
aL:
	if aZ != 0 {
		goto x
	}
	G = 0
	cA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA-16))))
	if cB&8 == G {
		z = G
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cC = *(*int32)(unsafe.Add(a, uint32(a0)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE != 25489056 {
		z = G
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if cF == 0 {
		z = G
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a0+16)))
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cG)+8))))
	cI = *(*int32)(unsafe.Add(a, uint32(i+32)))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	y = *(*int32)(unsafe.Add(a, uint32(cK)))
	if base.B2i32(uint32(y) < 25493792)|base.B2i32(25494656 <= uint32(y)) != 0 {
		goto aM
	}
	a1 = 25494368
	if uint32(y) < uint32(a1) {
		goto aN
	}
	a2 = a1
aO:
	if uint32(y) < 25494080 {
		goto aP
	}
	a3 = a2
aQ:
	T = base.I32_div_s(y-a3, int32(24))
	if base.B2i32(14 < uint32(T))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(T)%32))&1 == 0) != 0 {
		goto aR
	}
	cL = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[38])))
	a4 = cL
aS:
	cM = base.I32_div_u_s(cH-cI, a4)
	z = cM
h:
	if uint64(base.I64_extend_i32_u(z)) <= uint64(aG) {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	cO = Fn6154(m, cN, l0, base.I32_wrap_i64(aG), l4)
	a = m.M
	c = m.StepsLeft
	q = cO
	goto b
R:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	i = aS
	aG = eo
	goto I
K:
	Q = int32(uint32(h) >> 1)
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aK-12)))
	if uint32(Q) < uint32(cg) {
		goto aT
	}
aU:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	ch = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if base.B2i32(uint32(aM) < 25493792)|base.B2i32(25494656 <= uint32(aM)) != 0 {
		d = h
		F = aL
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	b3 = base.I64_extend_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	i = k
	aG = b3
	goto I
aT:
	aF = *(*int64)(unsafe.Add(a, uint32(aK+Q<<3)))
	b2 = aF & -4294967296
	if base.B2i32(base.I32_wrap_i64(aF) != 1)&base.B2i32(b2 == -506806140928) != 0 {
		goto aq
	}
	if b2 != -506806140928 {
		b9 = aF
		goto ah
	}
	goto aU
L:
	s = h + 8
	goto M
N:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = ck
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + R
	m.StepsLeft = c - 1
	Fn6195(m, b+16, b+40)
	a = m.M
	c = m.StepsLeft
	goto Q
S:
	m.StepsLeft = c - 1
	cr = Fn5470(m, e, l0)
	a = m.M
	c = m.StepsLeft
	if cr == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aU == 0 {
		goto F
	}
	j = aU
	goto T
U:
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ct != d {
		goto av
	}
	aV = j + 8
	goto V
aK:
	aZ = 1
	goto aL
aR:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	a4 = 1
	goto aS
aN:
	a2 = 25494080
	goto aO
aP:
	a3 = 25493792
	goto aQ
aw:
	*(*int64)(unsafe.Add(a, uint32(U))) = 0
	goto aJ
ax:
	a7 = int32(1) << (uint(a6) % 32)
	goto ay
az:
	if a8 != 4 {
		W = d * -1640531527
		goto G
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	W = cQ
	goto G
aA:
	ba = 28
	goto aB
aC:
	H = -2
	goto aD
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	cT = *(*int32)(unsafe.Add(a, uint32(bf&-8+bf&7<<2)+4))
	if cT == d {
		B = X
		C = Y
		goto g
	}
	goto aF
aH:
	bp = *(*int32)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(bp&-8+bp&7<<2)+4))
	if cU == d {
		B = ab
		C = bn
		goto g
	}
	goto aI
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ah = l0 + 1104
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ah == c1 {
		goto aV
	}
aW:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aj = l0 + 1128
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aj == c2 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto au
aV:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ai + 3936
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+3940)) = ah
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ak + 3816
	by = *(*int32)(unsafe.Add(a, uint32(ak)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = by
	*(*int32)(unsafe.Add(a, uint32(by))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+3820)) = aj
	goto aY
ap:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(I+am<<1)+36)))
	p = dl
	goto j
q:
	D = u
	O = 0
	goto s
Y:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = K
	goto k
W:
	L = K
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if J == dr {
		goto a1
	}
a2:
	bI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bI != 0 {
		L = bI
		goto a0
	}
	goto X
a1:
	ds = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dt == du {
		goto aZ
	}
	goto a2
Z:
	bO = dG
	goto aa
ab:
	dH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bP = dH
	goto ac
ad:
	dI = *(*int32)(unsafe.Add(a, uint32(as)+792))
	*(*int32)(unsafe.Add(a, uint32(as)+792)) = dI - 1
	goto ae
af:
	q = 0
	goto b
ag:
	bZ = 0
	b0 = D
	goto u
ai:
	at = int32(uint32(p) >> 8)
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	bQ = int32(uint32(dO)>>6) & 31
	if uint32(at) < uint32(bQ) {
		goto a3
	}
	dP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	bR = dP + (at-bQ)<<3
a4:
	er = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = er
	q = 1
	goto b
a3:
	bR = au + at<<3 + 16
	goto a4
aj:
	bS = 1
	if p&8 == 0 {
		q = bS
		goto b
	}
	av = int32(uint32(p) >> 8)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	bT = int32(uint32(dR)>>6) & 31
	if uint32(av) < uint32(bT) {
		goto a5
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bU = dS + (av-bT)<<3
a6:
	dT = *(*int32)(unsafe.Add(a, uint32(bU)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU == 0 {
		q = bS
		goto b
	}
	goto ak
a5:
	bU = aw + av<<3 + 16
	goto a6
al:
	ax = int32(uint32(p) >> 8)
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	dV = *(*int32)(unsafe.Add(a, uint32(ay)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	bV = int32(uint32(dW)>>6) & 31
	if uint32(ax) < uint32(bV) {
		goto a7
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bW = dX + (ax-bV)<<3
a8:
	dY = *(*int32)(unsafe.Add(a, uint32(bW)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(dY))))
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dZ
	if ca == 0 {
		goto a9
	}
	cb = ca | -498216206336
ba:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cb
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = P + -28
	cc = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = cc
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l0 + 56
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f - -64
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = d0
	m.StepsLeft = c - 1
	d1 = Fn5157(m, l0, P+-56, l2, P+-48, l4, 3)
	a = m.M
	c = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	aB = d1
	goto w
a7:
	bW = ay + ax<<3 + 16
	goto a8
a9:
	cb = -523986010112
	goto ba
l:
	aB = 1
	goto w
am:
	d8 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d8-4)))
	if aA < 0 {
		goto bb
	}
	cd = base.I64_extend_i32_u(aA) | -541165879296
bc:
	*(*int64)(unsafe.Add(a, uint32(l4))) = cd
	goto l
bb:
	cd = base.I64_reinterpret_f64(base.F64_convert_i32_u(aA))
	goto bc
ao:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = c - 1
	d9 = Fn5259(m, l0, t, l3, l4)
	a = m.M
	c = m.StepsLeft
	if d9 != 0 {
		goto l
	}
	goto v
	goto v
}
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bk, b, bl, bm, bn, ag, ah, k, bo, G, bp, j, bq, ai, aj, w int32
	var br, H, ak, bs, q, x, bt, I, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, al, bD, am, bE, J, K, L, N, an, bF, bG, ao, ap, aq, ar int32
	var bH, O, bI, bJ, as, y, r, at, s, z, bK, P, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, e, au, l, av, bV, bW, aw, Q, R, S int32
	var ax, bX, bY, bZ, b0, b1, ay, b2, az, aA, b3, b4, T, aB, aC, b5 int32
	var b6, g, aD, b7, t, b8, b9, aE, A, u, aF, v, B, ca, U, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, f, aG, n, aH, cl, cm, aI int32
	var V, W, X, aJ, cn, co, cp, cq, cr, cs, ct, cu, aK, cv, i, cw int32
	var cx, cy, aL, aM, cz, aN, aO, cA, cB, cC, aP, cD, aQ, h, C, cE int32
	var cF, cG, Y, cH, cI, cJ, Z, cK, cL, aa, cM, cN, cO, cP, cQ, cR int32
	var aR, aS, aT, cS, cT, cU, cV, cW, cX, aU, aV, cY, cZ, c0, c1, c2 int32
	var c3, aW, aX, aY, c4, c5, c6, c7, c8, aZ, a0, c9, da, db, dc, dd int32
	var de, a1, a2, df, dg, dh, di, dj, dk, dl, dm, dn, a3, do, dp, dq int32
	var dr, ds, dt, a4, a5, D, a6, a7, o, ab, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, a8, a9, d int32
	var ba, bb, ac, bc, bd, E, be, dZ, bf, ad, d0, d1, d2, d3, d4, d5 int64
	var bg, F, p, ae, af, bh, bi int64
	var bj float64
	bk = m.G0
	b = bk - 160
	m.G0 = b
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 100
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25380808
	ag = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	if bm != 0 {
		goto m
	}
	ah = 8637704
n:
	k = b + 108
	m.StepsLeft = c - 1
	bo = Fn7583(m, l0, ah, k)
	a = m.M
	c = m.StepsLeft
	if bo != 0 {
		goto o
	}
	O = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25380808
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ag != as {
		goto q
	}
r:
	if O == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(O) | -498216206336
	r = 0
	at = y + 16
	bb = *(*int64)(unsafe.Add(a, uint32(at)))
	if uint64(bb) < 18446743571198377984 {
		goto d
	}
	s = base.I32_wrap_i64(bb)
	z = s & -1048576
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if bK != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bL == 0 {
		goto d
	}
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(bM)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bN == 1 {
		goto t
	}
u:
	bS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT<<2)+uint32(_consts[0])))
	m.StepsLeft = c - 1
	Fn3508(m, bS, s, bU)
	a = m.M
	c = m.StepsLeft
d:
	ac = *(*int64)(unsafe.Add(a, uint32(b+96)))
	*(*int64)(unsafe.Add(a, uint32(at))) = ac
	if uint64(ac) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&-1048576)))
	if e == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if au != y {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(r) < uint32(l) {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aw = bW + l
	if uint32(aw) < uint32(r) {
		goto g
	}
	Q = 1
	R = aw
w:
	if uint32(r) < uint32(l) {
		goto x
	}
	S = l
y:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = S
	if uint32(Q) < uint32(R) {
		goto z
	}
	ax = Q
A:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ax - S
B:
	bc = 1099511627776
	ay = 34
	bd = 572662306
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b2) < 2 {
		o = ay
		ae = bc
		af = bd
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(az)+8))
	be = E & -4294967296
	if be == -523986010112 {
		o = ay
		ae = bc
		af = bd
		goto i
	}
	if be == -498216206336 {
		goto C
	}
	if E&-17179869184 == -532575944704 {
		goto D
	}
	m.StepsLeft = c - 1
	b4 = Fn6871(m, l0, az+8)
	a = m.M
	c = m.StepsLeft
	T = b4
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	aB = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	if T == 0 {
		a8 = aC
		a9 = aB
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 2
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	g = b + 104
	aD = b + 80
	m.StepsLeft = c - 1
	b7 = Fn7685(m, l0, g, b6+1032, b+24, 540, aD)
	a = m.M
	c = m.StepsLeft
	if b7 == 0 {
		goto F
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 24
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	m.StepsLeft = c - 1
	b9 = Fn7687(m, l0, g, 6, b+76)
	a = m.M
	c = m.StepsLeft
	if b9 == t {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE != 0 {
		goto H
	}
I:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 25524596
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d0
	m.StepsLeft = c - 1
	cu = Fn7685(m, l0, g, ct+1740, b+16, 540, b+92)
	a = m.M
	c = m.StepsLeft
	if cu == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(aK) <= 3 {
		goto K
	}
	i = 1
L:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 25524632
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1
	m.StepsLeft = c - 1
	cy = Fn7685(m, l0, g, cx+2088, b+8, 540, b+92)
	a = m.M
	c = m.StepsLeft
	if cy == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 3 <= uint32(aL) {
		goto M
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[39]))))
	aN = cz
	aO = 1
N:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 25524744
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = d2
	m.StepsLeft = c - 1
	cC = Fn7685(m, l0, g, cB+2092, b, 540, b+92)
	a = m.M
	c = m.StepsLeft
	if cC == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(aP) < 2 {
		goto O
	}
	aQ = aO
P:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(h)
	C = i & 255
	m.StepsLeft = c - 1
	cE = Fn7473(m, l0, 3, g, C, 1, h, b+92)
	a = m.M
	c = m.StepsLeft
	if cE == h {
		goto Q
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+66)) = uint16(Y)
	m.StepsLeft = c - 1
	cH = Fn7473(m, l0, 4, g, C, 1, Y, b+66)
	a = m.M
	c = m.StepsLeft
	if cH == Y {
		goto R
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(Z)
	m.StepsLeft = c - 1
	cK = Fn7473(m, l0, 5, g, C, 1, Z, b - -64)
	a = m.M
	c = m.StepsLeft
	if cK == Z {
		goto S
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(aa)
	m.StepsLeft = c - 1
	cM = Fn7473(m, l0, 6, g, C, 3, aa, b+62)
	a = m.M
	c = m.StepsLeft
	if cM == aa {
		goto T
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(aS)
	aT = i & 255
	m.StepsLeft = c - 1
	cS = Fn7473(m, l0, 7, g, aT, 3, aR, b+60)
	a = m.M
	c = m.StepsLeft
	if cS == aS {
		goto U
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+58)) = uint16(aV)
	m.StepsLeft = c - 1
	cY = Fn7473(m, l0, 8, g, aT, 3, aU, b+58)
	a = m.M
	c = m.StepsLeft
	if cY == aV {
		goto V
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aX)
	aY = i & 255
	m.StepsLeft = c - 1
	c4 = Fn7473(m, l0, 9, g, aY, 3, aW, b+56)
	a = m.M
	c = m.StepsLeft
	if c4 == aX {
		goto W
	}
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+54)) = uint16(a0)
	m.StepsLeft = c - 1
	c9 = Fn7473(m, l0, 10, g, aY, 3, aZ, b+54)
	a = m.M
	c = m.StepsLeft
	if c9 == a0 {
		goto X
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	a2 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(a2)
	m.StepsLeft = c - 1
	df = Fn7473(m, l0, 11, g, i&255, 3, a1, b+52)
	a = m.M
	c = m.StepsLeft
	if df == a2 {
		goto Y
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[3])))
	a3 = 0
	m.StepsLeft = c - 1
	do = Fn7683(m, l0, g, dn+616, a3, 9, b+80)
	a = m.M
	c = m.StepsLeft
	if do == a3 {
		goto Z
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	if dp != 0 {
		goto aa
	}
	bg = 0
ab:
	a4 = 4
	a5 = 16
	D = 1
	a6 = 14
	a7 = 5
	F = 7
	p = 1
	o = dk<<(uint(a4)%32)&a5 | (a1<<(uint(D)%32)&a6 | de&D | dl<<(uint(a7)%32))
	ae = base.I64_extend_i32_u(i)&255<<40 | bg
	af = (d3<<13&57344|(base.I64_extend_i32_u(cF<<(uint(a4)%32)&a5|(aN<<(uint(D)%32)&a6|aQ&D|cG<<(uint(a7)%32)))&255|base.I64_extend_i32_u(cJ)&F<<9|base.I64_extend_i32_u(cI)&p<<8)|base.I64_extend_i32_u(cL)&p<<12|base.I64_extend_i32_u(aR)&F<<17|base.I64_extend_i32_u(cR)&p<<16|base.I64_extend_i32_u(aU)&F<<21|base.I64_extend_i32_u(cX)&p<<20|base.I64_extend_i32_u(aW)&F<<25|base.I64_extend_i32_u(c3)&p<<24|base.I64_extend_i32_u(aZ)<<29)&4294967295 | d4&p<<28
i:
	ab = 1
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = base.I64_extend_i32_u(o)&1<<32 | af | base.I64_extend_i32_u(int32(uint32(o&224)>>5))<<37 | base.I64_extend_i32_u(int32(uint32(o)>>(uint(ab)%32))&7)<<33 | base.I64_extend_i32_u(int32(uint32(o)>>4)&ab)<<36 | ae
	bj = base.F64_reinterpret_i64(bh)
	if base.F64_ne(bj, bj) != 0 {
		goto ac
	}
	bi = bh
ad:
	*(*int64)(unsafe.Add(a, uint32(du+120))) = bi
	d = ab
a:
	m.G0 = b + 160
	m.StepsLeft = c
	return d
m:
	ah = bl
	goto n
o:
	G = 0
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = c - 1
	j = Fn1181(m, l0, bp, G, G)
	a = m.M
	c = m.StepsLeft
	if j == G {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = bq - 16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(w) < uint32(aj) {
		goto ae
	}
	am = ai
af:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = w
	bE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bE == 0 {
		goto l
	}
	J = 0
	K = J
	L = J
	N = J
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(an-16)))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bG+K)))
	*(*int64)(unsafe.Add(a, uint32(an+L))) = base.I64_extend_i32_u(ao) | -489626271744
	ap = *(*int32)(unsafe.Add(a, uint32(ao&-1048576)))
	if ap != 0 {
		goto ah
	}
ai:
	ar = N + 1
	bH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ar) < uint32(bH) {
		K = K + 4
		L = L + 8
		N = ar
		goto ag
	}
l:
	O = j
	goto p
ae:
	br = m.G1
	H = w << 3
	ak = aj - w
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int64)(unsafe.Add(a, uint32(bs+H)))
	if uint64(ba) < 18446743571198377984 {
		goto e
	}
	q = base.I32_wrap_i64(ba)
	x = q & -1048576
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if bt != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if bu == 0 {
		goto e
	}
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bv)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto e
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if bw == 1 {
		goto ak
	}
al:
	bA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB<<2)+uint32(_consts[0])))
	m.StepsLeft = c - 1
	Fn3508(m, bA, q, bC)
	a = m.M
	c = m.StepsLeft
e:
	al = ak - 1
	if al != 0 {
		H = H + 8
		ak = al
		goto aj
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = bD - 16
	goto af
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+68))
	bz = *(*int32)(unsafe.Add(a, uint32(br+172)))
	if by != bz {
		goto e
	}
	goto al
ah:
	aq = 1
	m.StepsLeft = c - 1
	Fn1174(m, ap, j, aq, N+int32(uint32(bF)>>21), aq)
	a = m.M
	c = m.StepsLeft
	goto ai
q:
	m.StepsLeft = c - 1
	Fn1062(m, as)
	a = m.M
	c = m.StepsLeft
	goto r
s:
	d = 0
	goto a
t:
	bO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+68))
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+172)))
	if bP != bR {
		goto d
	}
	goto u
am:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto B
g:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bX != 1 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if bY != 0 {
		goto b
	}
	if au != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = y
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(b0) < uint32(b1) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
v:
	av = 1
	if uint32(av) < uint32(l) {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Q = av
	R = bV + l
	goto w
x:
	S = r
	goto y
z:
	ax = R
	goto A
an:
	m.StepsLeft = c - 1
	bZ = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bZ == 0 {
		goto am
	}
	goto ao
j:
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	d = 0
	goto a
Z:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	d = h
	goto a
S:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	d = h
	goto a
R:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	d = h
	goto a
Q:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	d = h
	goto a
k:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	d = t
	goto a
J:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	d = t
	goto a
G:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	d = t
	goto a
F:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	d = 0
	goto a
C:
	T = base.I32_wrap_i64(E)
	goto E
D:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8428180
	if E&-519691042816 == -532575944704 {
		goto ap
	}
	aA = 8529440
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b+32, 1)
	a = m.M
	c = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = b3
	a9 = l0 + 12
	goto j
ap:
	aA = 8480040
	goto aq
H:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(aE) | -489626271744
	u = 1
	aF = A + 24
	bf = *(*int64)(unsafe.Add(a, uint32(aF)))
	if uint64(bf) < 18446743571198377984 {
		goto f
	}
	v = base.I32_wrap_i64(bf)
	B = v & -1048576
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	if ca != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+32))
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if cb == 0 {
		goto f
	}
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cc)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto f
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if cd == 1 {
		goto ar
	}
as:
	ci = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj<<2)+uint32(_consts[0])))
	m.StepsLeft = c - 1
	Fn3508(m, ci, v, ck)
	a = m.M
	c = m.StepsLeft
f:
	ad = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = ad
	if uint64(ad) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if f == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aG != A {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(u) < uint32(n) {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aI = cm + n
	if uint32(aI) < uint32(u) {
		goto h
	}
	V = 2
	W = aI
au:
	if uint32(u) < uint32(n) {
		goto av
	}
	X = n
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = X
	if uint32(V) < uint32(W) {
		goto ax
	}
	aJ = V
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aJ - X
az:
	goto I
ar:
	ce = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+68))
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg+172)))
	if cf != ch {
		goto f
	}
	goto as
aA:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto az
h:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cn != 1 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(A&-1048576)))
	if co != 0 {
		goto c
	}
	if aG != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = A
	cq = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cq) < uint32(cr) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto c
at:
	aH = 2
	if uint32(aH) < uint32(n) {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+196))
	V = aH
	W = cl + n
	goto au
av:
	X = u
	goto aw
ax:
	aJ = W
	goto ay
aB:
	m.StepsLeft = c - 1
	cp = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if cp == 0 {
		goto aA
	}
	goto aC
K:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[40]))))
	i = cv
	goto L
M:
	if i&255 == 3 {
		goto aD
	}
	aM = i
aE:
	aN = aM
	aO = 0
	goto N
aD:
	aM = 1
	goto aE
O:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[41]))))
	aQ = cD
	goto P
T:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	d = h
	goto a
U:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	d = h
	goto a
V:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	d = h
	goto a
W:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	d = h
	goto a
X:
	da = *(*int32)(unsafe.Add(a, uint32(b)+68))
	db = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	d = h
	goto a
Y:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	d = h
	goto a
aa:
	bg = d5<<56>>14 + 4398046511104
	goto ab
ac:
	bi = 9221120237041090560
	goto ad
}
func Fn7737(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, bT, b, bU, bV, av, aw, ax, ay, bW, j, bX, bY, aa, bZ, b0 int32
	var b1, b2, ab, b3, az, q, aA, D, J, ac, b4, x, E, K, ad, b5 int32
	var y, b6, F, b7, b8, b9, ca, L, aB, cb, h, cc, cd, N, ce, cf int32
	var cg, ch, ci, ae, cj, aC, ck, k, aD, cl, cm, i, cn, co, O, cp int32
	var cq, cr, cs, ct, af, cu, aE, cv, l, aF, cw, cx, cy, cz, cA, ag int32
	var ah, cB, aG, e, ai, r, aH, s, aI, d, n, cC, f, cD, cE, cF int32
	var aj, cG, cH, cI, aJ, cJ, aK, cK, P, cL, aL, cM, ak, aM, cN, cO int32
	var cP, cQ, cR, aN, cS, Q, cT, aO, cU, R, cV, aP, cW, aQ, S, aR int32
	var aS, aT, cX, cY, aU, aV, cZ, c0, aW, aX, aY, c1, o, z, g, T int32
	var aZ, A, a0, a1, c2, a2, c3, c4, c5, al, am, a3, a4, an, a5, a6 int32
	var c6, a7, a8, a9, U, c7, ba, bb, bc, bd, be, bf, c8, c9, bg, da int32
	var bh, db, dc, V, bi, bj, dd, de, df, W, ao, ap, bk, dg, G, dh int32
	var di, bl, dj, dk, bm, dl, dm int32
	var dn, do, bn, dp, bo, bp, B, bq, dq, H, aq, br, C, bs, dr, I int64
	var ar, bt, ds, dt, du, dv, bu, t, bv, u, bw, bx, by, as, at, bz int64
	var X, au, dw, dx, bA, dy, dz, bB, bC, bD, dA, dB, bE, bF, dC, dD int64
	var dE, dF, bG int64
	var bH, bI, bJ, bK, bL, bM, v, w, bN, bO, bP, bQ, Y, bR, bS, Z float64
	_, _ = cN, cO
	p = 0
	bT = m.G0
	b = bT - 336
	m.G0 = b
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int64)(unsafe.Add(a, uint32(bU-8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 140
	*(*uint32)(unsafe.Add(a, uint32(b)+148)) = uint32(dn)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bV
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if av != 0 {
		goto s
	}
	ay = 8409139
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8432038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8430199
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	m.StepsLeft = c - 1
	Fn11038(m, l0, 546, b, 1)
	a = m.M
	c = m.StepsLeft
	bm = p
u:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	m.G0 = b + 336
	m.StepsLeft = c
	return bm
v:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 112 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25531660
	j = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bX == 0 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = b + 128
	m.StepsLeft = c - 1
	bZ = Fn7571(m, l0, bY, aa)
	a = m.M
	c = m.StepsLeft
	if bZ != 0 {
		goto y
	}
	bl = p
z:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	bm = bl
	goto u
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int64)(unsafe.Add(a, uint32(aw)))
	bn = do & -4294967296
	if base.B2i32(av == 1)|base.B2i32(bn == -523986010112) == 0 {
		goto A
	}
B:
	if bn == -523986010112 {
		goto C
	}
	ax = 8523506
D:
	ay = ax
	goto t
A:
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(aw)+12)))
	if dp<<32 != -523986010112 {
		goto x
	}
	goto B
C:
	ax = 8409139
	goto D
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 88 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25531660
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(b1) <= 1 {
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = b + 104
	m.StepsLeft = c - 1
	b3 = Fn7571(m, l0, b2+8, ab)
	a = m.M
	c = m.StepsLeft
	if b3 == 0 {
		G = p
		goto g
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if 18446743528248705023 < uint64(bo) {
		goto l
	}
	bH = base.F64_reinterpret_i64(bo)
	if base.F64_eq(bH, bH) != 0 {
		goto l
	}
	az = 8409139
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8432038
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8430199
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	m.StepsLeft = c - 1
	Fn11038(m, l0, 548, b+16, 1)
	a = m.M
	c = m.StepsLeft
	G = p
g:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	bl = G
	goto z
m:
	m.StepsLeft = c - 1
	q = Fn7741(m, l0, b+148)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		G = p
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 34359738368
	aA = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	B = *(*int64)(unsafe.Add(a, uint32(aa)))
	if uint64(B) <= 18446743536838639615 {
		goto F
	}
	D = 0
	if B&-4294967296 != -493921239040 {
		x = D
		goto d
	}
	J = base.I32_wrap_i64(B)
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if 2 < uint32(ac) {
		x = D
		goto d
	}
	if ac == 0 {
		goto G
	}
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(J)+8)))
	if ac == 2 {
		goto H
	}
	H = bq
I:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b4&8 != 0 {
		goto J
	}
	if H < 0 {
		x = D
		goto d
	}
	aq = H
K:
	if 18014398509481982 < uint64(aq+9007199254740991) {
		x = D
		goto d
	}
	br = aq
L:
	bK = base.F64_convert_i64_s(br)
M:
	*(*float64)(unsafe.Add(a, uint32(b+296))) = bK
	x = 1
d:
	if x == 0 {
		goto n
	}
	C = *(*int64)(unsafe.Add(a, uint32(ab)))
	if uint64(C) <= 18446743536838639615 {
		goto N
	}
	E = 0
	if C&-4294967296 != -493921239040 {
		y = E
		goto e
	}
	K = base.I32_wrap_i64(C)
	ad = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if 2 < uint32(ad) {
		y = E
		goto e
	}
	if ad == 0 {
		goto O
	}
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(K)+8)))
	if ad == 2 {
		goto P
	}
	I = bs
Q:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b5&8 != 0 {
		goto R
	}
	if I < 0 {
		y = E
		goto e
	}
	ar = I
S:
	if 18014398509481982 < uint64(ar+9007199254740991) {
		y = E
		goto e
	}
	bt = ar
T:
	bM = base.F64_convert_i64_s(bt)
U:
	*(*float64)(unsafe.Add(a, uint32(b+288))) = bM
	y = 1
e:
	if y == 0 {
		goto n
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+296))
	w = *(*float64)(unsafe.Add(a, uint32(b)+288))
	b6 = m.G0
	F = b6 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.F64_ne(v, v) != 0 {
		goto V
	}
	bN = v
W:
	if base.F64_ne(w, w) != 0 {
		goto X
	}
	bO = w
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = c - 1
	Fn9906(m, b7, bN, bO, b8, F+12)
	a = m.M
	c = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.G0 = F + 16
	if base.B2i32(b9 <= 0) == 0 {
		goto Z
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+329)) = L
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+313)) = L
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = v
	ds = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	du = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dv
	bu = 0
	m.StepsLeft = c - 1
	Fn2275(m, b+152, q, b+56, base.B2i32(base.I64_reinterpret_f64(v) < bu)&base.F64_eq(v, v), b+40, base.B2i32(base.I64_reinterpret_f64(w) < bu)&base.F64_eq(w, w), b+164)
	a = m.M
	c = m.StepsLeft
o:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if aY != 0 {
		goto aa
	}
	o = 0
	bG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	z = base.I32_wrap_i64(bG)
	g = base.I32_wrap_i64(int64(uint64(bG) >> 32))
	if z != 0 {
		goto ab
	}
	T = 2
ac:
	if uint32(g) <= 15 {
		goto ad
	}
	m.StepsLeft = c - 1
	c8 = Fn330(m, T, g)
	a = m.M
	c = m.StepsLeft
	if c8 != 0 {
		goto h
	}
	if uint32(g) < 1073741823 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c9 + bg
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = da - bg
	bh = o
ae:
	V = bh
p:
	bi = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = V
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 320
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bj
	if V == 0 {
		W = o
		ao = bj
		ap = bi
		goto q
	}
	m.StepsLeft = c - 1
	dd = Fn7692(m, l0, b+328, b+164, 1, 0, 0)
	a = m.M
	c = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(b)+320))
	df = *(*int32)(unsafe.Add(a, uint32(b)+324))
	W = dd
	ao = df
	ap = de
q:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	bk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aA != bk {
		goto af
	}
ag:
	if W == 0 {
		G = p
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(dg-16))) = base.I64_extend_i32_u(W) | -498216206336
	G = 1
	goto g
l:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 18446743528248705023 < uint64(bp) {
		goto m
	}
	bI = base.F64_reinterpret_i64(bp)
	if base.F64_eq(bI, bI) != 0 {
		goto m
	}
	az = 8523506
	goto E
n:
	cb = m.G0
	h = cb - 16
	m.G0 = h
	t = *(*int64)(unsafe.Add(a, uint32(aa)))
	bv = t & -4294967296
	if bv == -541165879296 {
		goto ah
	}
	if uint64(t) <= 18446743528248705023 {
		goto ai
	}
	if bv == -493921239040 {
		goto aj
	}
	ae = base.I32_wrap_i64(t)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cj&16 != 0 {
		k = ae
		goto b
	}
	aC = ae
ak:
	m.StepsLeft = c - 1
	ck = Fn5955(m, aC, l0)
	a = m.M
	c = m.StepsLeft
	k = ck
b:
	m.G0 = h + 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 324
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 25531680
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aD
	if k == 0 {
		goto al
	}
	cm = m.G0
	i = cm - 16
	m.G0 = i
	u = *(*int64)(unsafe.Add(a, uint32(ab)))
	bw = u & -4294967296
	if bw == -541165879296 {
		goto am
	}
	if uint64(u) <= 18446743528248705023 {
		goto an
	}
	if bw == -493921239040 {
		goto ao
	}
	af = base.I32_wrap_i64(u)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cu&16 != 0 {
		l = af
		goto c
	}
	aE = af
ap:
	m.StepsLeft = c - 1
	cv = Fn5955(m, aE, l0)
	a = m.M
	c = m.StepsLeft
	l = cv
c:
	m.G0 = i + 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25531680
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aF
	if l == 0 {
		goto aq
	}
	m.StepsLeft = c - 1
	Fn7570(m, b+272, b+332, l0)
	a = m.M
	c = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cx == 0 {
		goto ar
	}
	m.StepsLeft = c - 1
	Fn7570(m, b+256, b+316, l0)
	a = m.M
	c = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cz == 0 {
		goto as
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	ag = b + 152
	ah = 0
	cB = m.G0
	aG = 80
	e = cB - aG
	m.G0 = e
	as = *(*int64)(unsafe.Add(a, uint32(b+aG)))
	at = *(*int64)(unsafe.Add(a, uint32(b+72)))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	r = base.I32_wrap_i64(as)
	bz = 32
	aH = base.I32_wrap_i64(int64(uint64(as) >> (uint(bz) % 64)))
	s = base.I32_wrap_i64(at)
	aI = base.I32_wrap_i64(int64(uint64(at) >> (uint(bz) % 64)))
	d = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = e + 76
	cC = m.G0
	f = cC - 32
	m.G0 = f
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah < cD {
		goto f
	}
	if ai == 0 {
		goto at
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cE != 1314014720 {
		goto au
	}
	if d == 0 {
		goto av
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF != 1178881536 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(d)+348)) = 0
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aj
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(aj)
	cG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cH = base.I32_div_s(cG, int32(2))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if cI != 0 {
		goto ax
	}
	aJ = 20
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aJ
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	if cJ == 1 {
		goto az
	}
aA:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(d)+412)) = X
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = X
	*(*uint8)(unsafe.Add(a, uint32(d)+329)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = X
	*(*uint8)(unsafe.Add(a, uint32(d)+392)) = uint8(P)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	if cL == 1 {
		goto aB
	}
aC:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = ak
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = au
	*(*uint8)(unsafe.Add(a, uint32(d)+393)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	dw = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dw
	aM = 8
	m.StepsLeft = c - 1
	cN = Fn9532(m, d+312, f+aM, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	dx = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dx
	m.StepsLeft = c - 1
	cO = Fn9532(m, d+376, f, n)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9911(m, ai+aM, d+24, base.B2i32(r == s), n)
	a = m.M
	c = m.StepsLeft
f:
	m.G0 = f + 32
	cP = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if 0 < cP {
		goto aD
	}
	switch aH - 8 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
		Q = ah
		Y = float64(0)
	}
i:
	switch aI - 8 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		R = 0
		Z = float64(0)
	}
j:
	if 4294967296 <= uint64(as) {
		goto aI
	}
	aP = p
aJ:
	if 4294967296 <= uint64(at) {
		goto aK
	}
	aQ = 0
aL:
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = Y
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+65)) = S
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = S
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+49)) = S
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = S
	dC = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dF
	m.StepsLeft = c - 1
	Fn2275(m, ag, q, e+24, aP, e+8, aQ, b+164)
	a = m.M
	c = m.StepsLeft
aM:
	m.G0 = e + 80
aN:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aS
	if aR == aS {
		goto r
	}
	m.StepsLeft = c - 1
	Fn1062(m, aR)
	a = m.M
	c = m.StepsLeft
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	if aT != 0 {
		goto aO
	}
aP:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aU = cX
	aV = cY
aQ:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aW = cZ
	aX = c0
aR:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	goto o
F:
	if uint64(B) < 18446743528248705024 {
		goto aS
	}
	bJ = base.F64_convert_i32_s(base.I32_wrap_i64(B))
aT:
	bK = bJ
	goto M
aS:
	bJ = base.F64_reinterpret_i64(B)
	goto aT
G:
	br = 0
	goto L
H:
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(J)+12)))
	H = dq<<32 | bq
	goto I
J:
	if 9223372036854775808 < uint64(H) {
		x = D
		goto d
	}
	aq = 0 - H
	goto K
N:
	if uint64(C) < 18446743528248705024 {
		goto aU
	}
	bL = base.F64_convert_i32_s(base.I32_wrap_i64(C))
aV:
	bM = bL
	goto U
aU:
	bL = base.F64_reinterpret_i64(C)
	goto aV
O:
	bt = 0
	goto T
P:
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(K)+12)))
	I = dr<<32 | bs
	goto Q
R:
	if 9223372036854775808 < uint64(I) {
		y = E
		goto e
	}
	ar = 0 - I
	goto S
V:
	bN = math.Float64frombits(uint64(0x7ff0000000000001))
	goto W
X:
	bO = math.Float64frombits(uint64(0x7ff0000000000001))
	goto Y
Z:
	ca = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	goto o
ah:
	m.StepsLeft = c - 1
	cc = Fn1778(m, l0, base.I32_wrap_i64(t), 0)
	a = m.M
	c = m.StepsLeft
	k = cc
	goto b
ai:
	if t == int64(-9223372036854775807-1) {
		goto aW
	}
	m.StepsLeft = c - 1
	N = Fn1790(m, l0, base.F64_reinterpret_i64(t), 10)
	a = m.M
	c = m.StepsLeft
	if N == 0 {
		goto aX
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ce&16 == 0 {
		aC = N
		goto ak
	}
	k = N
	goto b
aW:
	m.StepsLeft = c - 1
	cd = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	c = m.StepsLeft
	k = cd
	goto b
aX:
	k = 0
	goto b
aj:
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(t)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 32
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cf
	m.StepsLeft = c - 1
	cg = Fn5390(m, l0, h+12, 10)
	a = m.M
	c = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	k = cg
	goto b
al:
	cl = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	aW = j
	aX = aD
	goto aR
am:
	m.StepsLeft = c - 1
	cn = Fn1778(m, l0, base.I32_wrap_i64(u), 0)
	a = m.M
	c = m.StepsLeft
	l = cn
	goto c
an:
	if u == int64(-9223372036854775807-1) {
		goto aY
	}
	m.StepsLeft = c - 1
	O = Fn1790(m, l0, base.F64_reinterpret_i64(u), 10)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		goto aZ
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cp&16 == 0 {
		aE = O
		goto ap
	}
	l = O
	goto c
aY:
	m.StepsLeft = c - 1
	co = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	c = m.StepsLeft
	l = co
	goto c
aZ:
	l = 0
	goto c
ao:
	*(*uint32)(unsafe.Add(a, uint32(i)+12)) = uint32(u)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 32
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cq
	m.StepsLeft = c - 1
	cr = Fn5390(m, l0, i+12, 10)
	a = m.M
	c = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	l = cr
	goto c
aq:
	cw = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	aU = j
	aV = aF
	goto aQ
ar:
	cy = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	goto r
as:
	cA = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(cA)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	goto aN
at:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(n))) = 3
	goto f
av:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto f
aw:
	*(*int32)(unsafe.Add(a, uint32(n))) = 3
	goto f
ax:
	aJ = cH
	goto ay
az:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if aK != 25542640 {
		goto a0
	}
a1:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(cK)
	goto aA
a0:
	m.StepsLeft = c - 1
	Fn1062(m, aK)
	a = m.M
	c = m.StepsLeft
	goto a1
aB:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if aL != 25542640 {
		goto a2
	}
a3:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+432)) = uint8(cM)
	goto aC
a2:
	m.StepsLeft = c - 1
	Fn1062(m, aL)
	a = m.M
	c = m.StepsLeft
	goto a3
aD:
	cQ = 4
	*(*uint8)(unsafe.Add(a, uint32(ag)+8)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
	goto aM
aF:
	dy = *(*int64)(unsafe.Add(a, uint32(r)))
	aN = r + 8
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if dy^8388357179923384619|(dz^121) == 0 {
		goto a4
	}
	bB = *(*int64)(unsafe.Add(a, uint32(r)))
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cS = base.B2i32(bB^8388357179923384621|(bC^121) == 0)
	if bB^8388357179923384621|(bC^121) == 0 {
		goto a5
	}
	bQ = float64(0)
a6:
	Q = cS
	Y = bQ
	goto i
aE:
	bA = *(*int64)(unsafe.Add(a, uint32(r)))
	cR = base.B2i32(bA == 8751735898823355977)
	if bA == 8751735898823355977 {
		goto a7
	}
	bP = float64(0)
a8:
	Q = cR
	Y = bP
	goto i
a7:
	bP = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a8
a4:
	Q = 1
	Y = math.Float64frombits(uint64(0x7ff0000000000000))
	goto i
a5:
	bQ = math.Float64frombits(uint64(0xfff0000000000000))
	goto a6
aH:
	dA = *(*int64)(unsafe.Add(a, uint32(s)))
	aO = s + 8
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if dA^8388357179923384619|(dB^121) == 0 {
		goto a9
	}
	bE = *(*int64)(unsafe.Add(a, uint32(s)))
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cU = base.B2i32(bE^8388357179923384621|(bF^121) == 0)
	if bE^8388357179923384621|(bF^121) == 0 {
		goto ba
	}
	bS = float64(0)
bb:
	R = cU
	Z = bS
	goto j
aG:
	bD = *(*int64)(unsafe.Add(a, uint32(s)))
	cT = base.B2i32(bD == 8751735898823355977)
	if bD == 8751735898823355977 {
		goto bc
	}
	bR = float64(0)
bd:
	R = cT
	Z = bR
	goto j
bc:
	bR = math.Float64frombits(uint64(0x7ff0000000000000))
	goto bd
a9:
	R = 1
	Z = math.Float64frombits(uint64(0x7ff0000000000000))
	goto j
ba:
	bS = math.Float64frombits(uint64(0xfff0000000000000))
	goto bb
aI:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aP = base.B2i32(cV == 45)
	goto aJ
aK:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aQ = base.B2i32(cW == 45)
	goto aL
aO:
	m.StepsLeft = c - 1
	Fn1062(m, aT)
	a = m.M
	c = m.StepsLeft
	goto aP
aa:
	switch aY - 2 {
	case 0:
		goto be
	default:
	case 2:
		goto bf
	case 4:
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 320
	W = 0
	ao = c1
	ap = l0 + 24
	goto q
be:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto k
bg:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto k
bf:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto k
ab:
	T = z
	goto ac
h:
	m.StepsLeft = c - 1
	dc = Fn5975(m, l0, z, g, o)
	a = m.M
	c = m.StepsLeft
	V = dc
	goto p
a:
	m.StepsLeft = c - 1
	db = Fn5976(m, l0, z, g, o)
	a = m.M
	c = m.StepsLeft
	V = db
	goto p
ad:
	if g == 0 {
		goto h
	}
	aZ = g & 3
	if 4 <= uint32(g) {
		goto bh
	}
	a3 = o
	a4 = o
bi:
	an = T + a4<<1
	a5 = a3
	a6 = aZ
bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	a7 = c6 | a5
	a8 = a6 - 1
	if a8 != 0 {
		an = an + 2
		a5 = a7
		a6 = a8
		goto bj
	}
	a9 = a7
bk:
	if uint32(a9&65535) <= 255 {
		goto h
	}
	if 2 < uint32(g) {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ba = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[42])))
	if g == 1 {
		goto bl
	}
	if 127 < uint32(U) {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[43]))))
	if bb == 255 {
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(z)+2)))
	if 127 < uint32(bc) {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[43]))))
	if bd == 255 {
		goto a
	}
	be = ba + bb<<8 + bd<<2
bm:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf != 0 {
		bh = bf
		goto ae
	}
	goto a
bh:
	A = T
	a0 = o
	a1 = o
bn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(A+6))))
	a2 = 4
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(A+a2))))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	al = c2 | (c3 | (c4 | (c5 | a0)))
	am = a1 + a2
	if g&12 != am {
		A = A + 8
		a0 = al
		a1 = am
		goto bn
	}
	if aZ == 0 {
		a9 = al
		goto bk
	}
	a3 = al
	a4 = am
	goto bi
bl:
	if 255 < uint32(U) {
		goto a
	}
	be = ba + U<<2 + 16384
	goto bm
af:
	m.StepsLeft = c - 1
	Fn1062(m, bk)
	a = m.M
	c = m.StepsLeft
	goto ag
}
func Fn9304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cN, ad, cO, cP, cQ, d, e, c, ay, x, az, aA, aB, aC, cR int32
	var bb, N, bc, aD, cS, cT, ae, cU, aE, cV, cW, O, P, bd, aF, be int32
	var cX, bf, cY, cZ, bg, c0, c1, c2, c3, aG, f, Q, l, af, E, y int32
	var n, R, o, bh, S, bi, aH, c4, c5, ag, c6, aI, c7, c8, T, z int32
	var bj, aJ, bk, c9, bl, da, db, bm, aK, bn, aL, aM, aN, ah, bo, aO int32
	var aP, dc, dd, de, aQ, F, df, bp, bq, dg, dh, G, di, ai, aR, br int32
	var dj, dk, bs, dl, dm, U, aj, bt, ak, H, bu, V, W, dn, bv, bw int32
	var aS, bx, by, do, bz, dp, dq, bA, bB, dr, ds, X, bC, al, aT, bD int32
	var dt, bE, du, Y, bF, bG, bH, g, A, I, B, bI, bJ, dv, bK, dw int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, p, aU, dx, bV, bW, bX int32
	var bY, aV, bZ, aW, aX, aY, am, b0, aZ, a0, b1, dy, dz, J, dA, an int32
	var a1, b2, dB, dC, b3, Z, a2, K, a3, ao, b4, dD, ap, b5, dE, b6 int32
	var dF, dG, aa, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, j, a4 int32
	var dH, ci, ab, a5, aq, a6, ar, cj, dI, as, ck, dJ, cl, dK, dL, ac int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, C, a7, dM, cx, h int32
	var q, r, k, s, t, u, v, cy, dN, dO, cz, at, cA, a8, cB, cC int32
	var cD, cE, a9, D, dP, cF, ba, au, cG, av, i, cH, cI, cJ, cK, cL int32
	var cM, dQ, dR, aw, ax, L int32
	w = 0
	cN = m.G0
	ad = cN - 144
	m.G0 = ad
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+44))
	m.StepsLeft = b - 1
	m.T0[cP].(func(*base.Module, int32, int32, int32))(m, ad+112, l2, l4)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w < cQ {
		L = ad
		goto d
	}
	d = l2
	e = l4
	c = ad
	ay = w
	x = w
	az = w
	aA = w
	aB = w
	aC = w
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if cR <= x {
		L = c
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bb != 0 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aE = *(*int32)(unsafe.Add(a, uint32(cU+x<<2)))
	if 0 <= aE {
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	O = ae
	P = cW + aE&2147483647
f:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bd != 0 {
		goto E
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+x<<2)))
	bg = cZ
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bg
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+44))
	m.StepsLeft = b - 1
	m.T0[c1].(func(*base.Module, int32, int32, int32))(m, c+88, d, e)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < c2 {
		L = c
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if c3 <= 0 {
		goto G
	}
	aG = 0
	f = aG
	Q = aG
	l = ay
	af = -1
	E = aG
	y = az
	n = aA
	R = aB
	o = aC
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bh != 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(c6+E<<2)))
	if 0 <= aI {
		goto J
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	T = ag
	z = c8 + aI&2147483647
g:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bj != 0 {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+100))
	db = *(*int32)(unsafe.Add(a, uint32(da+E<<2)))
	bm = db
L:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if base.B2i32(aK == 0)|base.B2i32(aK != bn) != 0 {
		aO = aK
		aP = bn
		goto n
	}
	aL = z + 1
	aM = 8525967
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if ah == 0 {
		aO = ah
		aP = aN
		goto n
	}
	bo = 1
	if ah == aN {
		aL = aL + bo
		aM = aM + bo
		goto M
	}
	aO = ah
	aP = aN
n:
	if aO-aP == 0 {
		goto N
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(aV == 0)|base.B2i32(aV != bZ) != 0 {
		aZ = aV
		a0 = bZ
		goto o
	}
	aW = z + 1
	aX = 8528005
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if am == 0 {
		aZ = am
		a0 = aY
		goto o
	}
	b0 = 1
	if am == aY {
		aW = aW + b0
		aX = aX + b0
		goto O
	}
	aZ = am
	a0 = aY
o:
	if aZ-a0 != 0 {
		h = f
		q = Q
		r = l
		k = af
		s = y
		t = n
		u = R
		v = o
		goto e
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b1
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	m.StepsLeft = b - 1
	J = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, d, c+140, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	if J == b1 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if -1 <= an {
		goto Q
	}
R:
	b3 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(b3)
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	K = 0
	a3 = b3
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	ao = c + 24
	b4 = 0
	dD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(ao)+4)))
	if ap < b4 {
		goto S
	}
	b5 = ap >> 5
T:
	switch b5 - 1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
h:
	j = -1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	if a3 != 0 {
		h = f
		q = Q
		r = l
		k = j
		s = y
		t = n
		u = K
		v = o
		goto e
	}
	a4 = K - 4
	dH = *(*int32)(unsafe.Add(a, uint32(a4)))
	ci = dH - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ci
	if ci != 0 {
		h = f
		q = Q
		r = l
		k = j
		s = y
		t = n
		u = K
		v = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	h = f
	q = Q
	r = l
	k = j
	s = y
	t = n
	u = K
	v = o
e:
	cy = E + 1
	dN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cy < dN {
		f = h
		Q = q
		l = r
		af = k
		E = cy
		y = s
		n = t
		R = u
		o = v
		goto H
	}
	if q < 2 {
		goto W
	}
	if k == -1 {
		goto X
	}
	cz = k
Y:
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	au = h
	cG = d
	av = e
	i = c
	cH = q
	cI = r
	cJ = s
	cK = t
	cL = u
	cM = v
Z:
	*(*int32)(unsafe.Add(a, uint32(au+cH<<2))) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = au
	dQ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = au
	m.StepsLeft = b - 1
	Fn8594(m, i+24, dQ, i+8, i+4, 3, av)
	a = m.M
	b = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	if dR <= 0 {
		d = cG
		e = av
		c = i
		ay = cI
		x = x + 1
		az = cJ
		aA = cK
		aB = cL
		aC = cM
		goto B
	}
	L = i
d:
	m.G0 = L + 144
	m.StepsLeft = b
	return
aa:
	if aw == 25542640 {
		L = ax
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	L = ax
	goto d
C:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bb+x<<1))))
	if !(aD < bc) {
		cT = *(*int32)(unsafe.Add(a, uint32(N)+12))
		O = N
		P = cT + aD - bc
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = N
	P = cS + aD
	goto f
D:
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	O = ae
	P = cV + aE
	goto f
E:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bd+x<<1))))
	be = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if be <= aF {
		goto ab
	}
	bf = aF
ac:
	bg = bf | 1610612736
	goto F
ab:
	cX = *(*int32)(unsafe.Add(a, uint32(O)+28))
	bf = cX + (aF - be)
	goto ac
i:
	goto aa
q:
	a9 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	D = Fn1061(m, a9)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto r
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(D-4))))
	cF = 0
	if base.B2i32(dP&3 == cF)|base.B2i32(a9 == cF) != 0 {
		goto r
	}
	base.MemoryFill(m, D, int32(0), a9)
r:
	if D == 0 {
		goto ad
	}
	if at != 25542640 {
		goto ae
	}
af:
	if a8 == -1 {
		goto ag
	}
	ba = a8
ah:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	au = D
	cG = d
	av = e
	i = c
	cH = 2
	cI = cA
	cJ = cB
	cK = cC
	cL = cD
	cM = cE
	goto Z
G:
	at = 0
	cA = ay
	a8 = -1
	cB = az
	cC = aA
	cD = aB
	cE = aC
	goto q
I:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(S)+20))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(bh+E<<1))))
	if !(aH < bi) {
		c5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
		T = S
		z = c5 + aH - bi
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = S
	z = c4 + aH
	goto g
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	T = ag
	z = c7 + aI
	goto g
K:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(bj+E<<1))))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if bk <= aJ {
		goto ai
	}
	bl = aJ
aj:
	bm = bl | 1610612736
	goto L
ai:
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	bl = c9 + (aJ - bk)
	goto aj
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	ar = c + 24
	cj = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(ar)+4)))
	if as < cj {
		goto ak
	}
	ck = as >> 5
al:
	switch ck - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
k:
	C = -1
c:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	if a6 != 0 {
		goto s
	}
	a7 = aq - 4
	dM = *(*int32)(unsafe.Add(a, uint32(a7)))
	cx = dM - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cx
	if cx != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
s:
	h = F
	q = 2
	r = l
	k = af
	s = aq
	t = n
	u = R
	v = o
	goto e
t:
	if ab <= 1023 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	a5 = 65512
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(a5)
	aq = G
	a6 = base.B2i32(a5&4 == 0)
	goto j
N:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	m.StepsLeft = b - 1
	de = m.T0[dd].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		goto aq
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+40))
	m.StepsLeft = b - 1
	m.T0[dm].(func(*base.Module, int32, int32, int32))(m, c+24, d, e)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if U < -1 {
		goto u
	}
	aj = U<<2 + 8
	if aj == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	bt = Fn1061(m, aj)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto u
	}
	ak = bt
as:
	if aj != 0 {
		goto at
	}
au:
	if f != 25542640 {
		goto av
	}
aw:
	if 0 < U {
		goto ax
	}
	bW = l
	bX = n
	bY = o
ay:
	h = ak
	q = U + 1
	r = bW
	k = af
	s = y
	t = bX
	u = R
	v = bY
	goto e
aq:
	aQ = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(12)))
	m.StepsLeft = b - 1
	F = Fn1061(m, aQ)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto v
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(F-4))))
	bp = 0
	if base.B2i32(df&3 == bp)|base.B2i32(aQ == bp) != 0 {
		goto v
	}
	base.MemoryFill(m, F, int32(0), aQ)
v:
	if F == 0 {
		goto az
	}
	if f != 25542640 {
		goto aA
	}
aB:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bq
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	m.StepsLeft = b - 1
	G = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, d, c+140, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25837860
	if G == bq {
		goto aC
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if -1 <= ai {
		goto aD
	}
aE:
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bs)
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	aq = 0
	a6 = bs
	goto j
az:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	aw = f
	ax = c
	goto i
aA:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	di = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(di)
	aq = y
	a6 = 1
	goto j
aD:
	if ai == -1 {
		goto aF
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(G+ai<<1))))
	if dk == 0 {
		ab = ai
		goto t
	}
	goto aE
aF:
	aR = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = aR + 2
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(G+aR))))
	if dj != 0 {
		aR = br
		goto aG
	}
	ab = (br - 2) >> 1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	aw = f
	ax = c
	goto i
ar:
	ak = 25542640
	goto as
at:
	base.MemoryFill(m, ak, int32(0), aj)
	goto au
av:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	H = 1
	bu = l
	V = n
	W = o
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H <= dn {
		goto aI
	}
aJ:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bB
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+16))
	m.StepsLeft = b - 1
	X = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, d, c+140, e)
	a = m.M
	b = m.StepsLeft
	if X == bB {
		g = bu
		A = V
		I = W
		B = 2
		goto l
	}
	bC = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if al < -1 {
		g = bC
		A = V
		I = W
		B = 1
		goto l
	}
	if al == -1 {
		goto aK
	}
	bE = 1
	du = int32(*(*uint16)(unsafe.Add(a, uint32(X+al<<(uint(bE)%32)))))
	if du != 0 {
		g = bC
		A = V
		I = W
		B = bE
		goto l
	}
	Y = al
aL:
	if Y <= 1023 {
		goto aM
	}
	bF = Y
	bG = int32(uint32(Y) >> 16)
	bH = 65512
aN:
	g = X
	A = bF
	I = bG
	B = bH
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	bI = base.I32_extend16_s(B)
	if bI < 0 {
		goto aO
	}
	bJ = bI >> 5
aP:
	switch bJ - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
m:
	p = -1
a:
	*(*int32)(unsafe.Add(a, uint32(ak+H<<2))) = p
	if B&4 == 0 {
		goto w
	}
	aU = g - 4
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	bV = dx - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV
	if bV != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
w:
	if H != U {
		H = H + 1
		bu = g
		V = A
		W = I
		goto aH
	}
	bW = g
	bX = A
	bY = I
	goto ay
aI:
	bv = H - 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bw != 0 {
		goto aS
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+bv<<2)))
	bA = dq
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bA
	goto aJ
aS:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(bw+bv<<1))))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	if by <= aS {
		goto aU
	}
	bz = aS
aV:
	bA = bz | 1610612736
	goto aT
aU:
	do = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	bz = do + (aS - by)
	goto aV
aK:
	aT = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = aT + 2
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(X+aT))))
	if dt != 0 {
		aT = bD
		goto aW
	}
	Y = (bD - 2) >> 1
	goto aL
aM:
	bF = V
	bG = W
	bH = Y<<5 | 8
	goto aN
aX:
	p = 3
	goto a
aY:
	p = 2
	goto a
x:
	p = 1
	goto a
aR:
	if B&2 != 0 {
		goto aZ
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch bK - 72 {
	case 0:
		goto a0
	case 1, 2:
		goto m
	case 3:
		goto a1
	default:
	}
	if bK != 104 {
		goto m
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	bL = dw
a2:
	bM = bL & 65535
	if bM == 66 {
		goto a3
	}
	bN = -1
a4:
	if bM == 98 {
		goto a5
	}
	bO = bN
a6:
	p = bO
	goto a
aQ:
	if B&2 != 0 {
		goto x
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch dv - 72 {
	case 0:
		goto x
	default:
		goto m
	case 3:
		goto aY
	case 32:
		p = 0
		goto a
	case 35:
		goto aX
	}
aO:
	bJ = A&65535 | I<<16
	goto aP
a0:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if bS == 66 {
		goto a7
	}
	bT = -1
a8:
	if bS == 98 {
		goto a9
	}
	bU = bT
ba:
	p = bU
	goto a
a1:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if bP == 66 {
		goto bb
	}
	bQ = -1
bc:
	if bP == 98 {
		goto bd
	}
	bR = bQ
be:
	p = bR
	goto a
aZ:
	bL = A
	goto a2
a3:
	bN = 5
	goto a4
a5:
	bO = 4
	goto a6
bb:
	bQ = 7
	goto bc
bd:
	bR = 6
	goto be
a7:
	bT = 9
	goto a8
a9:
	bU = 8
	goto ba
P:
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(dA)
	K = R
	a3 = 1
	goto p
y:
	if Z <= 1023 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z
	a2 = 65512
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(a2)
	K = J
	a3 = base.B2i32(a2&4 == 0)
	goto p
Q:
	if an == -1 {
		goto bh
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(J+an<<1))))
	if dC == 0 {
		Z = an
		goto y
	}
	goto R
bh:
	a1 = 0
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = a1 + 2
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(a1+J))))
	if dB != 0 {
		a1 = b2
		goto bi
	}
	Z = (b2 - 2) >> 1
	goto y
bf:
	a2 = Z<<5 | 8
	goto bg
z:
	j = ch
	goto b
bj:
	ch = 3
	goto z
bk:
	j = 2
	goto b
bl:
	j = 1
	goto b
V:
	dG = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if ap&2 != 0 {
		goto bm
	}
	aa = dG
bn:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	switch b7 - 72 {
	case 0:
		goto bo
	case 1, 2:
		goto h
	case 3:
		goto bp
	default:
	}
	if b7 != 104 {
		goto h
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if b8 == 66 {
		goto bq
	}
	b9 = -1
br:
	if b8 == 98 {
		goto bs
	}
	ca = b9
bt:
	j = ca
	goto b
U:
	dE = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if ap&2 != 0 {
		goto bu
	}
	b6 = dE
bv:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	switch dF - 72 {
	case 0:
		goto bl
	default:
		goto h
	case 3:
		goto bk
	case 32:
		ch = b4
		goto z
	case 35:
		goto bj
	}
S:
	b5 = dD
	goto T
bu:
	b6 = c + 30
	goto bv
bo:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if ce == 66 {
		goto bw
	}
	cf = -1
bx:
	if ce == 98 {
		goto by
	}
	cg = cf
bz:
	j = cg
	goto b
bp:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if cb == 66 {
		goto bA
	}
	cc = -1
bB:
	if cb == 98 {
		goto bC
	}
	cd = cc
bD:
	j = cd
	goto b
bm:
	aa = c + 30
	goto bn
bq:
	b9 = 5
	goto br
bs:
	ca = 4
	goto bt
bA:
	cc = 7
	goto bB
bC:
	cd = 6
	goto bD
bw:
	cf = 9
	goto bx
by:
	cg = 8
	goto bz
ao:
	a5 = ab<<5 | 8
	goto ap
A:
	C = cw
	goto c
bE:
	cw = 3
	goto A
bF:
	C = 2
	goto c
bG:
	C = 1
	goto c
an:
	dL = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if as&2 != 0 {
		goto bH
	}
	ac = dL
bI:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	switch cm - 72 {
	case 0:
		goto bJ
	case 1, 2:
		goto k
	case 3:
		goto bK
	default:
	}
	if cm != 104 {
		goto k
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	if cn == 66 {
		goto bL
	}
	co = -1
bM:
	if cn == 98 {
		goto bN
	}
	cp = co
bO:
	C = cp
	goto c
am:
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if as&2 != 0 {
		goto bP
	}
	cl = dJ
bQ:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	switch dK - 72 {
	case 0:
		goto bG
	default:
		goto k
	case 3:
		goto bF
	case 32:
		cw = cj
		goto A
	case 35:
		goto bE
	}
ak:
	ck = dI
	goto al
bP:
	cl = c + 30
	goto bQ
bJ:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	if ct == 66 {
		goto bR
	}
	cu = -1
bS:
	if ct == 98 {
		goto bT
	}
	cv = cu
bU:
	C = cv
	goto c
bK:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	if cq == 66 {
		goto bV
	}
	cr = -1
bW:
	if cq == 98 {
		goto bX
	}
	cs = cr
bY:
	C = cs
	goto c
bH:
	ac = c + 30
	goto bI
bL:
	co = 5
	goto bM
bN:
	cp = 4
	goto bO
bV:
	cr = 7
	goto bW
bX:
	cs = 6
	goto bY
bR:
	cu = 9
	goto bS
bT:
	cv = 8
	goto bU
W:
	at = h
	cA = r
	a8 = k
	cB = s
	cC = t
	cD = u
	cE = v
	goto q
X:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = dO
	goto Y
ad:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	aw = at
	ax = c
	goto i
ae:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	ba = 1
	goto ah
}
func Fn9554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, c7, c, gr, gs, gt, gu, gv, c8, g, gw, a1, ad, gx, c9, ae int32
	var da, y, gy, gz, a2, gA, gB, gC, gD, db, gE, dc, gF, L, gG, gH int32
	var dd, a3, gI, aL, a4, gJ, de, gK, a5, gL, o, gM, gN, a6, gO, gP int32
	var gQ, gR, df, gS, dg, gT, af, gU, a7, a8, a9, ba, gV, gW, dh, gX int32
	var bb, di, gY, dj, gZ, dk, g0, g1, dl, dm, dn, do, N, g2, g3, dp int32
	var g4, dq, g5, dr, g6, g7, g8, g9, ha, ds, h, hb, bc, ag, hc, dt int32
	var ah, du, z, hd, he, bd, hf, hg, hh, hi, dv, hj, dw, hk, O, hl int32
	var hm, dx, be, hn, aM, bf, ho, dy, hp, bg, hq, p, hr, hs, bh, ht int32
	var hu, hv, hw, dz, hx, dA, hy, ai, hz, bi, bj, bk, bl, hA, hB, dB int32
	var hC, bm, dC, hD, dD, hE, dE, hF, hG, dF, dG, dH, dI, P, hH, hI int32
	var dJ, hJ, dK, hK, dL, dM, dN, hL, dO, bn, aj, Q, bo, bp, dP, hM int32
	var hN, hO, dQ, hP, hQ, dR, dS, hR, hS, hT, dT, dU, ak, hU, bq, al int32
	var hV, dV, am, dW, A, hW, hX, br, hY, hZ, h0, h1, dX, h2, dY, h3 int32
	var R, h4, h5, dZ, bs, h6, aN, bt, h7, d0, h8, bu, h9, q, ia, ib int32
	var bv, ic, id, ie, ig, d1, ih, d2, ii, an, ij, bw, bx, by, bz, ik int32
	var il, d3, im, bA, d4, in, d5, io, d6, ip, iq, d7, d8, d9, ea, bB int32
	var ir, is, eb, it, ec, iu, ed, ao, bC, bD, iv, bE, iw, ix, iy, ap int32
	var bF, bG, ee, aq, ef, B, iz, iA, bH, iB, iC, iD, iE, eg, iF, eh int32
	var iG, S, iH, iI, ei, bI, iJ, aO, bJ, iK, ej, iL, l, iM, bK, ar int32
	var iN, ek, as, el, C, iO, iP, bL, iQ, iR, iS, iT, em, iU, en, iV int32
	var T, iW, iX, eo, bM, iY, aP, bN, iZ, ep, i0, bO, i1, r, i2, i3 int32
	var bP, i4, i5, i6, i7, eq, i8, er, i9, at, ja, bQ, bR, bS, bT, jb int32
	var jc, es, jd, bU, et, je, eu, jf, ev, jg, jh, ew, ex, ey, ez, aQ int32
	var eA, eB, ji, bV, s, eC, eD, jj, eE, i, jk, bW, au, jl, eF, av int32
	var eG, D, jm, jn, bX, jo, jp, jq, jr, eH, js, eI, jt, U, ju, jv int32
	var eJ, bY, jw, aR, bZ, jx, eK, jy, b0, b1, jz, t, jA, jB, b2, jC int32
	var jD, jE, jF, eL, jG, eM, jH, aw, jI, b3, b4, b5, b6, jJ, jK, eN int32
	var jL, b7, eO, jM, eP, jN, eQ, jO, jP, eR, eS, eT, eU, eV, d, jQ int32
	var jR, jS, eW, j, jT, b8, ax, jU, eX, ay, eY, E, jV, jW, b9, jX int32
	var jY, jZ, j0, eZ, j1, e0, j2, V, j3, j4, e1, ca, j5, aS, cb, j6 int32
	var e2, j7, cc, j8, u, j9, ka, cd, kb, kc, kd, ke, e3, kf, e4, kg int32
	var az, kh, ce, cf, cg, ch, ki, kj, e5, kk, ci, e6, kl, e7, km, e8 int32
	var kn, ko, e9, fa, fb, fc, cj, kp, kq, fd, kr, fe, ks, ff, kt, ku int32
	var fg, k, kv, ck, aA, kw, fh, aB, fi, F, kx, ky, cl, kz, kA, kB int32
	var kC, fj, kD, fk, kE, W, kF, kG, fl, cm, kH, aT, cn, kI, fm, kJ int32
	var co, kK, v, kL, kM, cp, kN, kO, kP, kQ, fn, kR, fo, kS, aC, kT int32
	var cq, cr, cs, ct, kU, kV, fp, kW, cu, fq, kX, fr, kY, fs, kZ, k0 int32
	var ft, fu, fv, fw, cv, k1, k2, fx, k3, fy, k4, fz, X, fA, fB, cw int32
	var fC, fD, fE, cx, aU, cy, cz, cA, k5, cB, k6, k7, k8, aD, e, cC int32
	var cD, fF, aE, fG, G, k9, la, cE, lb, lc, ld, le, fH, lf, fI, lg int32
	var Y, lh, li, fJ, cF, lj, aV, cG, lk, fK, ll, n, lm, cH, aF, ln int32
	var fL, aG, fM, H, lo, lp, cI, lq, lr, ls, lt, fN, lu, fO, lv, Z int32
	var lw, lx, fP, cJ, ly, aW, cK, lz, fQ, lA, cL, lB, w, lC, lD, cM int32
	var lE, lF, lG, lH, fR, lI, fS, lJ, aH, lK, cN, cO, cP, cQ, lL, lM int32
	var fT, lN, cR, fU, lO, fV, lP, fW, lQ, lR, fX, fY, fZ, f0, aX, f1 int32
	var f2, f3, f4, I, aa, f5, J, lS, lT, cS, lU, lV, lW, lX, f6, lY int32
	var f7, lZ, ab, l5, l6, f8, cT, l7, aY, cU, l8, f9, l9, ma, cV, aI int32
	var mb, ga, aJ, gb, K, mc, md, cW, me, mf, mg, mh, gc, mi, gd, mj int32
	var ac, mk, ml, ge, cX, mm, aZ, cY, mn, gf, mo, cZ, c0, mp, x, mq int32
	var mr, c1, ms, mt, mu, mv, gg, mw, gh, mx, aK, my, c2, c3, c4, c5 int32
	var mz, mA, gi, mB, c6, gj, mC, gk, mD, gl, mE, mF, gm, gn, gp, gq int32
	var f int32
	var mG, mH int64
	a0 = 0
	c7 = m.G0
	c = c7 + -64
	m.G0 = c
	gr = *(*int32)(unsafe.Add(a, uint32(l1)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	m.StepsLeft = b - 1
	gt = m.T0[gs].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if gt != 0 {
		goto aA
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	m.StepsLeft = b - 1
	g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if g8 != 0 {
		goto aB
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dO = dN + hL
	if dO < dM {
		goto aC
	}
	bn = dO
aD:
	if 0 < bn {
		goto aE
	}
	bV = dN
	s = a0
aF:
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if eC < bV {
		goto aG
	}
	eD = bV
aH:
	if 0 <= eD {
		goto aI
	}
aJ:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if eE&1 == 0 {
		goto aK
	}
	d = l3 + s
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if jQ == 1 {
		goto aL
	}
	kt = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(kt)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fg = 0
	m.StepsLeft = b - 1
	k = Fn8750(m, c, ku+4, fg)
	a = m.M
	b = m.StepsLeft
	kv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ck < fg {
		goto aM
	}
	aA = ck >> 5
aN:
	switch aA {
	case 0:
		cv = aA
		goto t
	case 1:
		goto aO
	default:
	}
	co = 0
	kK = 34
	v = aA - co
	kL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if co < kL {
		aC = v
		goto f
	}
	if d != 0 {
		goto u
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cp = kM - v
	if cp < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = cp
	kN = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = kN + v
	aC = cp
f:
	if v <= 0 {
		goto v
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kT {
		goto v
	}
	cq = 0
	cr = co
	cs = aC << 1
	ct = aC
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if kV != 0 {
		goto aQ
	}
	fp = l2 + 4
aR:
	kW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if cu < 0 {
		goto aS
	}
	fq = cu >> 5
aT:
	if uint32(cr) < uint32(fq) {
		goto aU
	}
	fs = 65535
aV:
	*(*uint16)(unsafe.Add(a, uint32(fp+cs))) = uint16(fs)
	kZ = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if k0 != 0 {
		goto aW
	}
	ft = l2 + 84
aX:
	*(*uint8)(unsafe.Add(a, uint32(ft+ct))) = uint8(kK)
	fu = 2
	fv = 1
	fw = cr + fv
	if aA != fw {
		cq = cq + fu
		cr = fw
		cs = cs + fu
		ct = ct + fv
		goto aP
	}
v:
	cv = v
t:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k1&4 == 0 {
		goto g
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fx = k2 - 4
	k3 = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = k3 - 1
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	if fy != 0 {
		goto g
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fz = k4 - 4
	if fz == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, fz)
	a = m.M
	b = m.StepsLeft
g:
	X = cv + s
b:
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fA < fB {
		goto aY
	}
	cw = fB
aZ:
	if cw < 0 {
		goto a0
	}
	f3 = 0
a1:
	f4 = f3 + X
	if f4 != 0 {
		f = f4
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+1924))
	if aa != -1 {
		goto a2
	}
	ma = *(*int32)(unsafe.Add(a, uint32(I)+268))
	cV = int32(*(*int16)(unsafe.Add(a, uint32(I)+264)))
	if cV < 0 {
		goto a3
	}
	aI = cV >> 5
a4:
	switch aI {
	case 0:
		f = aI
		goto a
	case 1:
		goto a5
	default:
	}
	cZ = I + 260
	c0 = 0
	mp = 32
	x = aI - c0
	mq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c0 < mq {
		aK = x
		goto h
	}
	if l3 != 0 {
		goto w
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	c1 = mr - x
	if c1 < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = c1
	ms = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = ms + x
	aK = c1
h:
	if x <= 0 {
		goto x
	}
	my = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < my {
		goto x
	}
	c2 = 0
	c3 = c0
	c4 = aK << 1
	c5 = aK
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if mA != 0 {
		goto a7
	}
	gi = l2 + 4
a8:
	mB = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(cZ)+4)))
	if c6 < 0 {
		goto a9
	}
	gj = c6 >> 5
ba:
	if uint32(c3) < uint32(gj) {
		goto bb
	}
	gl = 65535
bc:
	*(*uint16)(unsafe.Add(a, uint32(gi+c4))) = uint16(gl)
	mE = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if mF != 0 {
		goto bd
	}
	gm = l2 + 84
be:
	*(*uint8)(unsafe.Add(a, uint32(gm+c5))) = uint8(mp)
	gn = 2
	gp = 1
	gq = c3 + gp
	if aI != gq {
		c2 = c2 + gn
		c3 = gq
		c4 = c4 + gn
		c5 = c5 + gp
		goto a6
	}
x:
	f = x
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
aA:
	gu = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(gu)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c8 = 0
	m.StepsLeft = b - 1
	g = Fn8750(m, c, gv+900, c8)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if a1 < c8 {
		goto bf
	}
	ad = a1 >> 5
bg:
	switch ad {
	case 0:
		N = ad
		goto y
	case 1:
		goto bh
	default:
	}
	a5 = 0
	gL = 32
	o = ad - a5
	gM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if a5 < gM {
		af = o
		goto i
	}
	if l3 != 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	a6 = gN - o
	if a6 < 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = a6
	gO = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = gO + o
	af = a6
i:
	if o <= 0 {
		goto A
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gU {
		goto A
	}
	a7 = 0
	a8 = a5
	a9 = af << 1
	ba = af
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if gW != 0 {
		goto bj
	}
	dh = l2 + 4
bk:
	gX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if bb < 0 {
		goto bl
	}
	di = bb >> 5
bm:
	if uint32(a8) < uint32(di) {
		goto bn
	}
	dk = 65535
bo:
	*(*uint16)(unsafe.Add(a, uint32(dh+a9))) = uint16(dk)
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if g1 != 0 {
		goto bp
	}
	dl = l2 + 84
bq:
	*(*uint8)(unsafe.Add(a, uint32(dl+ba))) = uint8(gL)
	dm = 2
	dn = 1
	do = a8 + dn
	if ad != do {
		a7 = a7 + dm
		a8 = do
		a9 = a9 + dm
		ba = ba + dn
		goto bi
	}
A:
	N = o
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if g2&4 == 0 {
		f = N
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dp = g3 - 4
	g4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = g4 - 1
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	if dq != 0 {
		f = N
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dr = g5 - 4
	if dr == 25542640 {
		f = N
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
	f = N
	goto a
bh:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a1&2 != 0 {
		goto br
	}
	c9 = gx
bs:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	da = 32
	if uint32(ae) < 65536 {
		goto bt
	}
	y = 2
bu:
	gy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gy {
		goto B
	}
	if l3 != 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	a2 = gz - y
	if a2 < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = a2
	gA = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = gA + y
	L = a2
D:
	gG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gG {
		goto B
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dd != 0 {
		goto bv
	}
	a3 = l2 + 84
bw:
	gI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dd != 0 {
		goto bx
	}
	aL = l2 + 4
by:
	if uint32(ae) <= 65535 {
		goto bz
	}
	a4 = 1
	gJ = int32(uint32(ae)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aL+L<<(uint(a4)%32)))) = uint16(gJ)
	de = L + a4
	gK = ae&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aL+de<<(uint(a4)%32)))) = uint16(gK)
	*(*uint8)(unsafe.Add(a, uint32(a3+de))) = uint8(da)
bA:
	*(*uint8)(unsafe.Add(a, uint32(a3+L))) = uint8(da)
B:
	N = y
	goto y
bf:
	ad = gw
	goto bg
br:
	c9 = g + 6
	goto bs
bt:
	y = 1
	goto bu
C:
	gB = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != gB {
		goto bB
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if gD != 0 {
		goto bC
	}
	db = 40
bD:
	gE = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	dc = gE + l3
	if !(db-dc < y) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + y
		L = dc
		goto D
	}
bB:
	m.StepsLeft = b - 1
	gF = Fn9499(m, l2, l3, y, l4)
	a = m.M
	b = m.StepsLeft
	L = gF
	goto D
bC:
	db = gC
	goto bD
bv:
	a3 = gH
	goto bw
bx:
	aL = gI
	goto by
bz:
	*(*uint16)(unsafe.Add(a, uint32(aL+L<<1))) = uint16(ae)
	goto bA
z:
	gP = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != gP {
		goto bE
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if gR != 0 {
		goto bF
	}
	df = 40
bG:
	gS = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	dg = gS + l3
	if !(df-dg < o) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + o
		af = dg
		goto i
	}
bE:
	m.StepsLeft = b - 1
	gT = Fn9499(m, l2, l3, o, l4)
	a = m.M
	b = m.StepsLeft
	af = gT
	goto i
bF:
	df = gQ
	goto bG
bj:
	dh = gV
	goto bk
bl:
	di = gX
	goto bm
bn:
	gY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bb&2 != 0 {
		goto bH
	}
	dj = gY
bI:
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(dj+a7))))
	dk = gZ
	goto bo
bH:
	dj = g + 6
	goto bI
bp:
	dl = g0
	goto bq
aB:
	g9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(g9)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ds = 0
	m.StepsLeft = b - 1
	h = Fn8750(m, c, ha+964, ds)
	a = m.M
	b = m.StepsLeft
	hb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if bc < ds {
		goto bJ
	}
	ag = bc >> 5
bK:
	switch ag {
	case 0:
		P = ag
		goto E
	case 1:
		goto bL
	default:
	}
	bg = 0
	hq = 32
	p = ag - bg
	hr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bg < hr {
		ai = p
		goto j
	}
	if l3 != 0 {
		goto F
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bh = hs - p
	if bh < 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = bh
	ht = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = ht + p
	ai = bh
j:
	if p <= 0 {
		goto G
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hz {
		goto G
	}
	bi = 0
	bj = bg
	bk = ai << 1
	bl = ai
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if hB != 0 {
		goto bN
	}
	dB = l2 + 4
bO:
	hC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if bm < 0 {
		goto bP
	}
	dC = bm >> 5
bQ:
	if uint32(bj) < uint32(dC) {
		goto bR
	}
	dE = 65535
bS:
	*(*uint16)(unsafe.Add(a, uint32(dB+bk))) = uint16(dE)
	hF = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if hG != 0 {
		goto bT
	}
	dF = l2 + 84
bU:
	*(*uint8)(unsafe.Add(a, uint32(dF+bl))) = uint8(hq)
	dG = 2
	dH = 1
	dI = bj + dH
	if ag != dI {
		bi = bi + dG
		bj = dI
		bk = bk + dG
		bl = bl + dH
		goto bM
	}
G:
	P = p
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if hH&4 == 0 {
		f = P
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dJ = hI - 4
	hJ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = hJ - 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dK != 0 {
		f = P
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dL = hK - 4
	if dL == 25542640 {
		f = P
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	f = P
	goto a
bL:
	hc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bc&2 != 0 {
		goto bV
	}
	dt = hc
bW:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	du = 32
	if uint32(ah) < 65536 {
		goto bX
	}
	z = 2
bY:
	hd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hd {
		goto H
	}
	if l3 != 0 {
		goto I
	}
	he = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bd = he - z
	if bd < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = bd
	hf = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = hf + z
	O = bd
J:
	hl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hl {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dx != 0 {
		goto bZ
	}
	be = l2 + 84
b0:
	hn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dx != 0 {
		goto b1
	}
	aM = l2 + 4
b2:
	if uint32(ah) <= 65535 {
		goto b3
	}
	bf = 1
	ho = int32(uint32(ah)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aM+O<<(uint(bf)%32)))) = uint16(ho)
	dy = O + bf
	hp = ah&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aM+dy<<(uint(bf)%32)))) = uint16(hp)
	*(*uint8)(unsafe.Add(a, uint32(be+dy))) = uint8(du)
b4:
	*(*uint8)(unsafe.Add(a, uint32(be+O))) = uint8(du)
H:
	P = z
	goto E
bJ:
	ag = hb
	goto bK
bV:
	dt = h + 6
	goto bW
bX:
	z = 1
	goto bY
I:
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != hg {
		goto b5
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if hi != 0 {
		goto b6
	}
	dv = 40
b7:
	hj = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	dw = hj + l3
	if !(dv-dw < z) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + z
		O = dw
		goto J
	}
b5:
	m.StepsLeft = b - 1
	hk = Fn9499(m, l2, l3, z, l4)
	a = m.M
	b = m.StepsLeft
	O = hk
	goto J
b6:
	dv = hh
	goto b7
bZ:
	be = hm
	goto b0
b1:
	aM = hn
	goto b2
b3:
	*(*uint16)(unsafe.Add(a, uint32(aM+O<<1))) = uint16(ah)
	goto b4
F:
	hu = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != hu {
		goto b8
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if hw != 0 {
		goto b9
	}
	dz = 40
ca:
	hx = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	dA = hx + l3
	if !(dz-dA < p) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + p
		ai = dA
		goto j
	}
b8:
	m.StepsLeft = b - 1
	hy = Fn9499(m, l2, l3, p, l4)
	a = m.M
	b = m.StepsLeft
	ai = hy
	goto j
b9:
	dz = hv
	goto ca
bN:
	dB = hA
	goto bO
bP:
	dC = hC
	goto bQ
bR:
	hD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bm&2 != 0 {
		goto cb
	}
	dD = hD
cc:
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(dD+bi))))
	dE = hE
	goto bS
cb:
	dD = h + 6
	goto cc
bT:
	dF = hF
	goto bU
aC:
	bn = dM
	goto aD
aE:
	aj = 0
	Q = a0
	bo = a0
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if 65533 < uint32((bp-1)&65535) {
		ao = Q
		goto c
	}
	dP = aj - bp
	if dP < 0 {
		ao = Q
		goto c
	}
	hM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+6)))
	hN = base.I32_rem_s(dP, hM)
	if hN != 0 {
		ao = Q
		goto c
	}
	hO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dR = hP + hQ
	if dR < dQ {
		goto ce
	}
	dS = dR
cf:
	if dS-bp < hO {
		ao = Q
		goto c
	}
	hR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(hR)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if hT != 0 {
		goto cg
	}
	dT = 68
ch:
	dU = 0
	m.StepsLeft = b - 1
	ak = Fn8750(m, c, hS+dT, dU)
	a = m.M
	b = m.StepsLeft
	hU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if bq < dU {
		goto ci
	}
	al = bq >> 5
cj:
	switch al {
	case 0:
		bB = al
		goto K
	case 1:
		goto ck
	default:
	}
	bu = 0
	h9 = 38
	q = al - bu
	ia = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bu < ia {
		an = q
		goto k
	}
	if l3 != 0 {
		goto L
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bv = ib - q
	if bv < 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = bv
	ic = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = ic + q
	an = bv
k:
	if q <= 0 {
		goto M
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ij {
		goto M
	}
	bw = 0
	bx = bu
	by = an << 1
	bz = an
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if il != 0 {
		goto cm
	}
	d3 = l2 + 4
cn:
	im = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bA = int32(*(*int16)(unsafe.Add(a, uint32(ak)+4)))
	if bA < 0 {
		goto co
	}
	d4 = bA >> 5
cp:
	if uint32(bx) < uint32(d4) {
		goto cq
	}
	d6 = 65535
cr:
	*(*uint16)(unsafe.Add(a, uint32(d3+by))) = uint16(d6)
	ip = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if iq != 0 {
		goto cs
	}
	d7 = l2 + 84
ct:
	*(*uint8)(unsafe.Add(a, uint32(d7+bz))) = uint8(h9)
	d8 = 2
	d9 = 1
	ea = bx + d9
	if al != ea {
		bw = bw + d8
		bx = ea
		by = by + d8
		bz = bz + d9
		goto cl
	}
M:
	bB = q
K:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 25837860
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ir&4 == 0 {
		goto l
	}
	is = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eb = is - 4
	it = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = it - 1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	if ec != 0 {
		goto l
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ed = iu - 4
	if ed == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
l:
	ao = bB + Q
c:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = aj - bC
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if iv == 1 {
		goto cu
	}
	if 15 < uint32(bD) {
		ap = 0
		goto d
	}
	mG = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	ap = base.I32_wrap_i64(int64(uint64(mG)>>(uint(base.I64_extend_i32_u(bo-bC<<2))%64))) & 15
d:
	bF = base.I32_extend8_s(ap)
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ee = *(*int32)(unsafe.Add(a, uint32(bG)+1924))
	if ee != -1 {
		goto cv
	}
	if uint32(bF-10) < 4294967287 {
		goto cw
	}
	l = bG + bF<<6 + 1092
cx:
	iM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bK < 0 {
		goto cy
	}
	ar = bK >> 5
cz:
	switch ar {
	case 0:
		aQ = ar
		goto m
	case 1:
		goto cA
	default:
	}
	bO = 0
	i1 = 32
	r = ar - bO
	i2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bO < i2 {
		at = r
		goto n
	}
	if l3 != 0 {
		goto N
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bP = i3 - r
	if bP < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = bP
	i4 = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = i4 + r
	at = bP
n:
	if r <= 0 {
		goto O
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ja {
		goto O
	}
	bQ = 0
	bR = bO
	bS = at << 1
	bT = at
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if jc != 0 {
		goto cC
	}
	es = l2 + 4
cD:
	jd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bU < 0 {
		goto cE
	}
	et = bU >> 5
cF:
	if uint32(bR) < uint32(et) {
		goto cG
	}
	ev = 65535
cH:
	*(*uint16)(unsafe.Add(a, uint32(es+bS))) = uint16(ev)
	jg = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if jh != 0 {
		goto cI
	}
	ew = l2 + 84
cJ:
	*(*uint8)(unsafe.Add(a, uint32(ew+bT))) = uint8(i1)
	ex = 2
	ey = 1
	ez = bR + ey
	if ar != ez {
		bQ = bQ + ex
		bR = ez
		bS = bS + ex
		bT = bT + ey
		goto cB
	}
O:
	aQ = r
m:
	eA = aQ + ao
	eB = aj + 1
	if bn != eB {
		aj = eB
		Q = eA
		bo = bo + 4
		goto cd
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = ji
	s = eA
	goto aF
ce:
	dS = dQ
	goto cf
cg:
	dT = 1092
	goto ch
ck:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bq&2 != 0 {
		goto cK
	}
	dV = hV
cL:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	dW = 38
	if uint32(am) < 65536 {
		goto cM
	}
	A = 2
cN:
	hW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < hW {
		goto P
	}
	if l3 != 0 {
		goto Q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	br = hX - A
	if br < 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = br
	hY = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = hY + A
	R = br
R:
	h4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < h4 {
		goto P
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if dZ != 0 {
		goto cO
	}
	bs = l2 + 84
cP:
	h6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dZ != 0 {
		goto cQ
	}
	aN = l2 + 4
cR:
	if uint32(am) <= 65535 {
		goto cS
	}
	bt = 1
	h7 = int32(uint32(am)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aN+R<<(uint(bt)%32)))) = uint16(h7)
	d0 = R + bt
	h8 = am&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aN+d0<<(uint(bt)%32)))) = uint16(h8)
	*(*uint8)(unsafe.Add(a, uint32(bs+d0))) = uint8(dW)
cT:
	*(*uint8)(unsafe.Add(a, uint32(bs+R))) = uint8(dW)
P:
	bB = A
	goto K
ci:
	al = hU
	goto cj
cK:
	dV = c7 + -58
	goto cL
cM:
	A = 1
	goto cN
Q:
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != hZ {
		goto cU
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if h1 != 0 {
		goto cV
	}
	dX = 40
cW:
	h2 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	dY = h2 + l3
	if !(dX-dY < A) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + A
		R = dY
		goto R
	}
cU:
	m.StepsLeft = b - 1
	h3 = Fn9499(m, l2, l3, A, l4)
	a = m.M
	b = m.StepsLeft
	R = h3
	goto R
cV:
	dX = h0
	goto cW
cO:
	bs = h5
	goto cP
cQ:
	aN = h6
	goto cR
cS:
	*(*uint16)(unsafe.Add(a, uint32(aN+R<<1))) = uint16(am)
	goto cT
L:
	id = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != id {
		goto cX
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ig != 0 {
		goto cY
	}
	d1 = 40
cZ:
	ih = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	d2 = ih + l3
	if !(d1-d2 < q) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + q
		an = d2
		goto k
	}
cX:
	m.StepsLeft = b - 1
	ii = Fn9499(m, l2, l3, q, l4)
	a = m.M
	b = m.StepsLeft
	an = ii
	goto k
cY:
	d1 = ie
	goto cZ
cm:
	d3 = ik
	goto cn
co:
	d4 = im
	goto cp
cq:
	in = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if bA&2 != 0 {
		goto c0
	}
	d5 = in
c1:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(d5+bw))))
	d6 = io
	goto cr
c0:
	d5 = ak + 6
	goto c1
cs:
	d7 = ip
	goto ct
cu:
	bE = 0
	if bD < bE {
		ap = bE
		goto d
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if iw <= bD {
		ap = bE
		goto d
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix-bC+aj))))
	ap = iy
	goto d
cv:
	aq = bF + ee
	ef = 32
	if uint32(aq) < 65536 {
		goto c2
	}
	B = 2
c3:
	iz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iz {
		goto S
	}
	if l3 != 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bH = iA - B
	if bH < 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = bH
	iB = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = iB + B
	S = bH
U:
	iH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iH {
		goto S
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ei != 0 {
		goto c4
	}
	bI = l2 + 84
c5:
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ei != 0 {
		goto c6
	}
	aO = l2 + 4
c7:
	if uint32(aq) <= 65535 {
		goto c8
	}
	bJ = 1
	iK = int32(uint32(aq)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aO+S<<(uint(bJ)%32)))) = uint16(iK)
	ej = S + bJ
	iL = aq&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aO+ej<<(uint(bJ)%32)))) = uint16(iL)
	*(*uint8)(unsafe.Add(a, uint32(bI+ej))) = uint8(ef)
c9:
	*(*uint8)(unsafe.Add(a, uint32(bI+S))) = uint8(ef)
S:
	aQ = B
	goto m
c2:
	B = 1
	goto c3
T:
	iC = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != iC {
		goto da
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if iE != 0 {
		goto db
	}
	eg = 40
dc:
	iF = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	eh = iF + l3
	if !(eg-eh < B) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + B
		S = eh
		goto U
	}
da:
	m.StepsLeft = b - 1
	iG = Fn9499(m, l2, l3, B, l4)
	a = m.M
	b = m.StepsLeft
	S = iG
	goto U
db:
	eg = iD
	goto dc
c4:
	bI = iI
	goto c5
c6:
	aO = iJ
	goto c7
c8:
	*(*uint16)(unsafe.Add(a, uint32(aO+S<<1))) = uint16(aq)
	goto c9
cA:
	iN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bK&2 != 0 {
		goto dd
	}
	ek = iN
de:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	el = 32
	if uint32(as) < 65536 {
		goto df
	}
	C = 2
dg:
	iO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iO {
		goto V
	}
	if l3 != 0 {
		goto W
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bL = iP - C
	if bL < 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = bL
	iQ = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = iQ + C
	T = bL
X:
	iW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iW {
		goto V
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eo != 0 {
		goto dh
	}
	bM = l2 + 84
di:
	iY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eo != 0 {
		goto dj
	}
	aP = l2 + 4
dk:
	if uint32(as) <= 65535 {
		goto dl
	}
	bN = 1
	iZ = int32(uint32(as)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aP+T<<(uint(bN)%32)))) = uint16(iZ)
	ep = T + bN
	i0 = as&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aP+ep<<(uint(bN)%32)))) = uint16(i0)
	*(*uint8)(unsafe.Add(a, uint32(bM+ep))) = uint8(el)
dm:
	*(*uint8)(unsafe.Add(a, uint32(bM+T))) = uint8(el)
V:
	aQ = C
	goto m
cw:
	l = bG + 260
	goto cx
cy:
	ar = iM
	goto cz
dd:
	ek = l + 6
	goto de
df:
	C = 1
	goto dg
W:
	iR = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != iR {
		goto dn
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if iT != 0 {
		goto do
	}
	em = 40
dp:
	iU = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	en = iU + l3
	if !(em-en < C) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + C
		T = en
		goto X
	}
dn:
	m.StepsLeft = b - 1
	iV = Fn9499(m, l2, l3, C, l4)
	a = m.M
	b = m.StepsLeft
	T = iV
	goto X
do:
	em = iS
	goto dp
dh:
	bM = iX
	goto di
dj:
	aP = iY
	goto dk
dl:
	*(*uint16)(unsafe.Add(a, uint32(aP+T<<1))) = uint16(as)
	goto dm
N:
	i5 = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != i5 {
		goto dq
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if i7 != 0 {
		goto dr
	}
	eq = 40
ds:
	i8 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	er = i8 + l3
	if !(eq-er < r) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + r
		at = er
		goto n
	}
dq:
	m.StepsLeft = b - 1
	i9 = Fn9499(m, l2, l3, r, l4)
	a = m.M
	b = m.StepsLeft
	at = i9
	goto n
dr:
	eq = i6
	goto ds
cC:
	es = jb
	goto cD
cE:
	et = jd
	goto cF
cG:
	je = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bU&2 != 0 {
		goto dt
	}
	eu = je
du:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(eu+bQ))))
	ev = jf
	goto cH
dt:
	eu = l + 6
	goto du
cI:
	ew = jg
	goto cJ
aG:
	eD = eC
	goto aH
aI:
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jj != 1 {
		X = s
		goto b
	}
	goto aJ
aK:
	i = l3 + s
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bW = base.I32_extend16_s(eE)
	if bW < 0 {
		goto dv
	}
	au = bW >> 5
dw:
	switch au {
	case 0:
		eV = au
		goto dx
	case 1:
		goto dy
	default:
	}
	b0 = l0 + 24
	b1 = 0
	jz = 39
	t = au - b1
	jA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b1 < jA {
		aw = t
		goto o
	}
	if i != 0 {
		goto Y
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	b2 = jB - t
	if b2 < 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = b2
	jC = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = jC + t
	aw = b2
o:
	if t <= 0 {
		goto Z
	}
	jI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jI {
		goto Z
	}
	b3 = 0
	b4 = b1
	b5 = aw << 1
	b6 = aw
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if jK != 0 {
		goto dA
	}
	eN = l2 + 4
dB:
	jL = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b0)+4)))
	if b7 < 0 {
		goto dC
	}
	eO = b7 >> 5
dD:
	if uint32(b4) < uint32(eO) {
		goto dE
	}
	eQ = 65535
dF:
	*(*uint16)(unsafe.Add(a, uint32(eN+b5))) = uint16(eQ)
	jO = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if jP != 0 {
		goto dG
	}
	eR = l2 + 84
dH:
	*(*uint8)(unsafe.Add(a, uint32(eR+b6))) = uint8(jz)
	eS = 2
	eT = 1
	eU = b4 + eT
	if au != eU {
		b3 = b3 + eS
		b4 = eU
		b5 = b5 + eS
		b6 = b6 + eT
		goto dz
	}
Z:
	eV = t
dx:
	X = eV + s
	goto b
dy:
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bW&2 != 0 {
		goto dI
	}
	eF = jl
dJ:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	eG = 39
	if uint32(av) < 65536 {
		goto dK
	}
	D = 2
dL:
	jm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jm {
		goto aa
	}
	if i != 0 {
		goto ab
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bX = jn - D
	if bX < 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = bX
	jo = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = jo + D
	U = bX
ac:
	ju = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ju {
		goto aa
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eJ != 0 {
		goto dM
	}
	bY = l2 + 84
dN:
	jw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eJ != 0 {
		goto dO
	}
	aR = l2 + 4
dP:
	if uint32(av) <= 65535 {
		goto dQ
	}
	bZ = 1
	jx = int32(uint32(av)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aR+U<<(uint(bZ)%32)))) = uint16(jx)
	eK = U + bZ
	jy = av&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aR+eK<<(uint(bZ)%32)))) = uint16(jy)
	*(*uint8)(unsafe.Add(a, uint32(bY+eK))) = uint8(eG)
dR:
	*(*uint8)(unsafe.Add(a, uint32(bY+U))) = uint8(eG)
aa:
	X = D + s
	goto b
dv:
	au = jk
	goto dw
dI:
	eF = l0 + 30
	goto dJ
dK:
	D = 1
	goto dL
ab:
	jp = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if i != jp {
		goto dS
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if jr != 0 {
		goto dT
	}
	eH = 40
dU:
	js = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	eI = js + i
	if !(eH-eI < D) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = i + D
		U = eI
		goto ac
	}
dS:
	m.StepsLeft = b - 1
	jt = Fn9499(m, l2, i, D, l4)
	a = m.M
	b = m.StepsLeft
	U = jt
	goto ac
dT:
	eH = jq
	goto dU
dM:
	bY = jv
	goto dN
dO:
	aR = jw
	goto dP
dQ:
	*(*uint16)(unsafe.Add(a, uint32(aR+U<<1))) = uint16(av)
	goto dR
Y:
	jD = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if i != jD {
		goto dV
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if jF != 0 {
		goto dW
	}
	eL = 40
dX:
	jG = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	eM = jG + i
	if !(eL-eM < t) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = i + t
		aw = eM
		goto o
	}
dV:
	m.StepsLeft = b - 1
	jH = Fn9499(m, l2, i, t, l4)
	a = m.M
	b = m.StepsLeft
	aw = jH
	goto o
dW:
	eL = jE
	goto dX
dA:
	eN = jJ
	goto dB
dC:
	eO = jL
	goto dD
dE:
	jM = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if b7&2 != 0 {
		goto dY
	}
	eP = jM
dZ:
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(eP+b3))))
	eQ = jN
	goto dF
dY:
	eP = l0 + 30
	goto dZ
dG:
	eR = jO
	goto dH
aL:
	jR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(jR)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eW = 0
	m.StepsLeft = b - 1
	j = Fn8750(m, c, jS+644, eW)
	a = m.M
	b = m.StepsLeft
	jT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if b8 < eW {
		goto d0
	}
	ax = b8 >> 5
d1:
	switch ax {
	case 0:
		cj = ax
		goto ad
	case 1:
		goto d2
	default:
	}
	cc = 0
	j8 = 34
	u = ax - cc
	j9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cc < j9 {
		az = u
		goto p
	}
	if d != 0 {
		goto ae
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cd = ka - u
	if cd < 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = cd
	kb = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = kb + u
	az = cd
p:
	if u <= 0 {
		goto af
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kh {
		goto af
	}
	ce = 0
	cf = cc
	cg = az << 1
	ch = az
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if kj != 0 {
		goto d4
	}
	e5 = l2 + 4
d5:
	kk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if ci < 0 {
		goto d6
	}
	e6 = ci >> 5
d7:
	if uint32(cf) < uint32(e6) {
		goto d8
	}
	e8 = 65535
d9:
	*(*uint16)(unsafe.Add(a, uint32(e5+cg))) = uint16(e8)
	kn = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ko != 0 {
		goto ea
	}
	e9 = l2 + 84
eb:
	*(*uint8)(unsafe.Add(a, uint32(e9+ch))) = uint8(j8)
	fa = 2
	fb = 1
	fc = cf + fb
	if ax != fc {
		ce = ce + fa
		cf = fc
		cg = cg + fa
		ch = ch + fb
		goto d3
	}
af:
	cj = u
ad:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if kp&4 == 0 {
		goto q
	}
	kq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fd = kq - 4
	kr = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = kr - 1
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	if fe != 0 {
		goto q
	}
	ks = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ff = ks - 4
	if ff == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, ff)
	a = m.M
	b = m.StepsLeft
q:
	X = cj + s
	goto b
d2:
	jU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if b8&2 != 0 {
		goto ec
	}
	eX = jU
ed:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(eX))))
	eY = 34
	if uint32(ay) < 65536 {
		goto ee
	}
	E = 2
ef:
	jV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jV {
		goto ag
	}
	if d != 0 {
		goto ah
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	b9 = jW - E
	if b9 < 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = b9
	jX = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = jX + E
	V = b9
ai:
	j3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j3 {
		goto ag
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if e1 != 0 {
		goto eg
	}
	ca = l2 + 84
eh:
	j5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e1 != 0 {
		goto ei
	}
	aS = l2 + 4
ej:
	if uint32(ay) <= 65535 {
		goto ek
	}
	cb = 1
	j6 = int32(uint32(ay)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aS+V<<(uint(cb)%32)))) = uint16(j6)
	e2 = V + cb
	j7 = ay&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aS+e2<<(uint(cb)%32)))) = uint16(j7)
	*(*uint8)(unsafe.Add(a, uint32(ca+e2))) = uint8(eY)
el:
	*(*uint8)(unsafe.Add(a, uint32(ca+V))) = uint8(eY)
ag:
	cj = E
	goto ad
d0:
	ax = jT
	goto d1
ec:
	eX = j + 6
	goto ed
ee:
	E = 1
	goto ef
ah:
	jY = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if d != jY {
		goto em
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if j0 != 0 {
		goto en
	}
	eZ = 40
eo:
	j1 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	e0 = j1 + d
	if !(eZ-e0 < E) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = d + E
		V = e0
		goto ai
	}
em:
	m.StepsLeft = b - 1
	j2 = Fn9499(m, l2, d, E, l4)
	a = m.M
	b = m.StepsLeft
	V = j2
	goto ai
en:
	eZ = jZ
	goto eo
eg:
	ca = j4
	goto eh
ei:
	aS = j5
	goto ej
ek:
	*(*uint16)(unsafe.Add(a, uint32(aS+V<<1))) = uint16(ay)
	goto el
ae:
	kc = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if d != kc {
		goto ep
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ke != 0 {
		goto eq
	}
	e3 = 40
er:
	kf = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	e4 = kf + d
	if !(e3-e4 < u) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = d + u
		az = e4
		goto p
	}
ep:
	m.StepsLeft = b - 1
	kg = Fn9499(m, l2, d, u, l4)
	a = m.M
	b = m.StepsLeft
	az = kg
	goto p
eq:
	e3 = kd
	goto er
d4:
	e5 = ki
	goto d5
d6:
	e6 = kk
	goto d7
d8:
	kl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ci&2 != 0 {
		goto es
	}
	e7 = kl
et:
	km = int32(*(*uint16)(unsafe.Add(a, uint32(e7+ce))))
	e8 = km
	goto d9
es:
	e7 = j + 6
	goto et
ea:
	e9 = kn
	goto eb
aO:
	kw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ck&2 != 0 {
		goto eu
	}
	fh = kw
ev:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(fh))))
	fi = 34
	if uint32(aB) < 65536 {
		goto ew
	}
	F = 2
ex:
	kx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kx {
		goto aj
	}
	if d != 0 {
		goto ak
	}
	ky = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cl = ky - F
	if cl < 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = cl
	kz = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = kz + F
	W = cl
al:
	kF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kF {
		goto aj
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if fl != 0 {
		goto ey
	}
	cm = l2 + 84
ez:
	kH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fl != 0 {
		goto eA
	}
	aT = l2 + 4
eB:
	if uint32(aB) <= 65535 {
		goto eC
	}
	cn = 1
	kI = int32(uint32(aB)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aT+W<<(uint(cn)%32)))) = uint16(kI)
	fm = W + cn
	kJ = aB&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aT+fm<<(uint(cn)%32)))) = uint16(kJ)
	*(*uint8)(unsafe.Add(a, uint32(cm+fm))) = uint8(fi)
eD:
	*(*uint8)(unsafe.Add(a, uint32(cm+W))) = uint8(fi)
aj:
	cv = F
	goto t
aM:
	aA = kv
	goto aN
eu:
	fh = k + 6
	goto ev
ew:
	F = 1
	goto ex
ak:
	kA = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if d != kA {
		goto eE
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if kC != 0 {
		goto eF
	}
	fj = 40
eG:
	kD = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	fk = kD + d
	if !(fj-fk < F) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = d + F
		W = fk
		goto al
	}
eE:
	m.StepsLeft = b - 1
	kE = Fn9499(m, l2, d, F, l4)
	a = m.M
	b = m.StepsLeft
	W = kE
	goto al
eF:
	fj = kB
	goto eG
ey:
	cm = kG
	goto ez
eA:
	aT = kH
	goto eB
eC:
	*(*uint16)(unsafe.Add(a, uint32(aT+W<<1))) = uint16(aB)
	goto eD
u:
	kO = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if d != kO {
		goto eH
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if kQ != 0 {
		goto eI
	}
	fn = 40
eJ:
	kR = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	fo = kR + d
	if !(fn-fo < v) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = d + v
		aC = fo
		goto f
	}
eH:
	m.StepsLeft = b - 1
	kS = Fn9499(m, l2, d, v, l4)
	a = m.M
	b = m.StepsLeft
	aC = kS
	goto f
eI:
	fn = kP
	goto eJ
aQ:
	fp = kU
	goto aR
aS:
	fq = kW
	goto aT
aU:
	kX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cu&2 != 0 {
		goto eK
	}
	fr = kX
eL:
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(fr+cq))))
	fs = kY
	goto aV
eK:
	fr = k + 6
	goto eL
aW:
	ft = kZ
	goto aX
aY:
	cw = fA
	goto aZ
a0:
	fC = 1
	fD = 0 - cw
	if fD <= fC {
		goto eM
	}
	fE = fD
eN:
	cx = 0
	aU = -1
	cy = -4
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = aU - cz
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if k5 == 1 {
		goto eP
	}
	if 15 < uint32(cA) {
		aD = 0
		goto e
	}
	mH = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	aD = base.I32_wrap_i64(int64(uint64(mH)>>(uint(base.I64_extend_i32_u(cy-cz<<2))%64))) & 15
e:
	e = cx + (l3 + X)
	cC = base.I32_extend8_s(aD)
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fF = *(*int32)(unsafe.Add(a, uint32(cD)+1924))
	if fF != -1 {
		goto eQ
	}
	if uint32(cC-10) < 4294967287 {
		goto eR
	}
	n = cD + cC<<6 + 1092
eS:
	lm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cH = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if cH < 0 {
		goto eT
	}
	aF = cH >> 5
eU:
	switch aF {
	case 0:
		aX = aF
		goto r
	case 1:
		goto eV
	default:
	}
	cL = 0
	lB = 33
	w = aF - cL
	lC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cL < lC {
		aH = w
		goto s
	}
	if e != 0 {
		goto am
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cM = lD - w
	if cM < 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = cM
	lE = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = lE + w
	aH = cM
s:
	if w <= 0 {
		goto an
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lK {
		goto an
	}
	cN = 0
	cO = cL
	cP = aH << 1
	cQ = aH
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if lM != 0 {
		goto eX
	}
	fT = l2 + 4
eY:
	lN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cR = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if cR < 0 {
		goto eZ
	}
	fU = cR >> 5
e0:
	if uint32(cO) < uint32(fU) {
		goto e1
	}
	fW = 65535
e2:
	*(*uint16)(unsafe.Add(a, uint32(fT+cP))) = uint16(fW)
	lQ = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if lR != 0 {
		goto e3
	}
	fX = l2 + 84
e4:
	*(*uint8)(unsafe.Add(a, uint32(fX+cQ))) = uint8(lB)
	fY = 2
	fZ = 1
	f0 = cO + fZ
	if aF != f0 {
		cN = cN + fY
		cO = f0
		cP = cP + fY
		cQ = cQ + fZ
		goto eW
	}
an:
	aX = w
r:
	f1 = cx + aX
	f2 = aU - 1
	if fE+f2 != -1 {
		cx = f1
		aU = f2
		cy = cy - 4
		goto eO
	}
	f3 = f1
	goto a1
eM:
	fE = fC
	goto eN
eP:
	cB = 0
	if cA < cB {
		aD = cB
		goto e
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k6 <= cA {
		aD = cB
		goto e
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7-cz+aU))))
	aD = k8
	goto e
eQ:
	aE = cC + fF
	fG = 33
	if uint32(aE) < 65536 {
		goto e5
	}
	G = 2
e6:
	k9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < k9 {
		goto ao
	}
	if e != 0 {
		goto ap
	}
	la = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cE = la - G
	if cE < 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = cE
	lb = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = lb + G
	Y = cE
aq:
	lh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lh {
		goto ao
	}
	li = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if fJ != 0 {
		goto e7
	}
	cF = l2 + 84
e8:
	lj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fJ != 0 {
		goto e9
	}
	aV = l2 + 4
fa:
	if uint32(aE) <= 65535 {
		goto fb
	}
	cG = 1
	lk = int32(uint32(aE)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aV+Y<<(uint(cG)%32)))) = uint16(lk)
	fK = Y + cG
	ll = aE&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aV+fK<<(uint(cG)%32)))) = uint16(ll)
	*(*uint8)(unsafe.Add(a, uint32(cF+fK))) = uint8(fG)
fc:
	*(*uint8)(unsafe.Add(a, uint32(cF+Y))) = uint8(fG)
ao:
	aX = G
	goto r
e5:
	G = 1
	goto e6
ap:
	lc = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if e != lc {
		goto fd
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if le != 0 {
		goto fe
	}
	fH = 40
ff:
	lf = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	fI = lf + e
	if !(fH-fI < G) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = e + G
		Y = fI
		goto aq
	}
fd:
	m.StepsLeft = b - 1
	lg = Fn9499(m, l2, e, G, l4)
	a = m.M
	b = m.StepsLeft
	Y = lg
	goto aq
fe:
	fH = ld
	goto ff
e7:
	cF = li
	goto e8
e9:
	aV = lj
	goto fa
fb:
	*(*uint16)(unsafe.Add(a, uint32(aV+Y<<1))) = uint16(aE)
	goto fc
eV:
	ln = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cH&2 != 0 {
		goto fg
	}
	fL = ln
fh:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	fM = 33
	if uint32(aG) < 65536 {
		goto fi
	}
	H = 2
fj:
	lo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lo {
		goto ar
	}
	if e != 0 {
		goto as
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cI = lp - H
	if cI < 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = cI
	lq = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = lq + H
	Z = cI
at:
	lw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lw {
		goto ar
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if fP != 0 {
		goto fk
	}
	cJ = l2 + 84
fl:
	ly = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fP != 0 {
		goto fm
	}
	aW = l2 + 4
fn:
	if uint32(aG) <= 65535 {
		goto fo
	}
	cK = 1
	lz = int32(uint32(aG)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aW+Z<<(uint(cK)%32)))) = uint16(lz)
	fQ = Z + cK
	lA = aG&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aW+fQ<<(uint(cK)%32)))) = uint16(lA)
	*(*uint8)(unsafe.Add(a, uint32(cJ+fQ))) = uint8(fM)
fp:
	*(*uint8)(unsafe.Add(a, uint32(cJ+Z))) = uint8(fM)
ar:
	aX = H
	goto r
eR:
	n = cD + 260
	goto eS
eT:
	aF = lm
	goto eU
fg:
	fL = n + 6
	goto fh
fi:
	H = 1
	goto fj
as:
	lr = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if e != lr {
		goto fq
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if lt != 0 {
		goto fr
	}
	fN = 40
fs:
	lu = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	fO = lu + e
	if !(fN-fO < H) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = e + H
		Z = fO
		goto at
	}
fq:
	m.StepsLeft = b - 1
	lv = Fn9499(m, l2, e, H, l4)
	a = m.M
	b = m.StepsLeft
	Z = lv
	goto at
fr:
	fN = ls
	goto fs
fk:
	cJ = lx
	goto fl
fm:
	aW = ly
	goto fn
fo:
	*(*uint16)(unsafe.Add(a, uint32(aW+Z<<1))) = uint16(aG)
	goto fp
am:
	lF = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if e != lF {
		goto ft
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if lH != 0 {
		goto fu
	}
	fR = 40
fv:
	lI = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	fS = lI + e
	if !(fR-fS < w) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = e + w
		aH = fS
		goto s
	}
ft:
	m.StepsLeft = b - 1
	lJ = Fn9499(m, l2, e, w, l4)
	a = m.M
	b = m.StepsLeft
	aH = lJ
	goto s
fu:
	fR = lG
	goto fv
eX:
	fT = lL
	goto eY
eZ:
	fU = lN
	goto e0
e1:
	lO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cR&2 != 0 {
		goto fw
	}
	fV = lO
fx:
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(fV+cN))))
	fW = lP
	goto e2
fw:
	fV = n + 6
	goto fx
e3:
	fX = lQ
	goto e4
a2:
	f5 = 32
	if uint32(aa) < 65536 {
		goto fy
	}
	J = 2
fz:
	lS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lS {
		goto au
	}
	if l3 != 0 {
		goto av
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cS = lT - J
	if cS < 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = cS
	lU = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = lU + J
	ab = cS
aw:
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l5 {
		goto au
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if f8 != 0 {
		goto fA
	}
	cT = l2 + 84
fB:
	l7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f8 != 0 {
		goto fC
	}
	aY = l2 + 4
fD:
	if uint32(aa) <= 65535 {
		goto fE
	}
	cU = 1
	l8 = int32(uint32(aa)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aY+ab<<(uint(cU)%32)))) = uint16(l8)
	f9 = ab + cU
	l9 = aa&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aY+f9<<(uint(cU)%32)))) = uint16(l9)
	*(*uint8)(unsafe.Add(a, uint32(cT+f9))) = uint8(f5)
fF:
	*(*uint8)(unsafe.Add(a, uint32(cT+ab))) = uint8(f5)
au:
	f = J
	goto a
fy:
	J = 1
	goto fz
av:
	lV = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != lV {
		goto fG
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if lX != 0 {
		goto fH
	}
	f6 = 40
fI:
	lY = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	f7 = lY + l3
	if !(f6-f7 < J) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + J
		ab = f7
		goto aw
	}
fG:
	m.StepsLeft = b - 1
	lZ = Fn9499(m, l2, l3, J, l4)
	a = m.M
	b = m.StepsLeft
	ab = lZ
	goto aw
fH:
	f6 = lW
	goto fI
fA:
	cT = l6
	goto fB
fC:
	aY = l7
	goto fD
fE:
	*(*uint16)(unsafe.Add(a, uint32(aY+ab<<1))) = uint16(aa)
	goto fF
a5:
	mb = *(*int32)(unsafe.Add(a, uint32(I)+276))
	if cV&2 != 0 {
		goto fJ
	}
	ga = mb
fK:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ga))))
	gb = 32
	if uint32(aJ) < 65536 {
		goto fL
	}
	K = 2
fM:
	mc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < mc {
		goto ax
	}
	if l3 != 0 {
		goto ay
	}
	md = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cW = md - K
	if cW < 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = cW
	me = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = me + K
	ac = cW
az:
	mk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < mk {
		goto ax
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ge != 0 {
		goto fN
	}
	cX = l2 + 84
fO:
	mm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ge != 0 {
		goto fP
	}
	aZ = l2 + 4
fQ:
	if uint32(aJ) <= 65535 {
		goto fR
	}
	cY = 1
	mn = int32(uint32(aJ)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aZ+ac<<(uint(cY)%32)))) = uint16(mn)
	gf = ac + cY
	mo = aJ&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aZ+gf<<(uint(cY)%32)))) = uint16(mo)
	*(*uint8)(unsafe.Add(a, uint32(cX+gf))) = uint8(gb)
fS:
	*(*uint8)(unsafe.Add(a, uint32(cX+ac))) = uint8(gb)
ax:
	f = K
	goto a
a3:
	aI = ma
	goto a4
fJ:
	ga = I + 266
	goto fK
fL:
	K = 1
	goto fM
ay:
	mf = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != mf {
		goto fT
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if mh != 0 {
		goto fU
	}
	gc = 40
fV:
	mi = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	gd = mi + l3
	if !(gc-gd < K) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + K
		ac = gd
		goto az
	}
fT:
	m.StepsLeft = b - 1
	mj = Fn9499(m, l2, l3, K, l4)
	a = m.M
	b = m.StepsLeft
	ac = mj
	goto az
fU:
	gc = mg
	goto fV
fN:
	cX = ml
	goto fO
fP:
	aZ = mm
	goto fQ
fR:
	*(*uint16)(unsafe.Add(a, uint32(aZ+ac<<1))) = uint16(aJ)
	goto fS
w:
	mt = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	if l3 != mt {
		goto fW
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if mv != 0 {
		goto fX
	}
	gg = 40
fY:
	mw = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	gh = mw + l3
	if !(gg-gh < x) {
		*(*int32)(unsafe.Add(a, uint32(l2)+128)) = l3 + x
		aK = gh
		goto h
	}
fW:
	m.StepsLeft = b - 1
	mx = Fn9499(m, l2, l3, x, l4)
	a = m.M
	b = m.StepsLeft
	aK = mx
	goto h
fX:
	gg = mu
	goto fY
a7:
	gi = mz
	goto a8
a9:
	gj = mB
	goto ba
bb:
	mC = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if c6&2 != 0 {
		goto fZ
	}
	gk = mC
f0:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(gk+c2))))
	gl = mD
	goto bc
fZ:
	gk = I + 266
	goto f0
bd:
	gm = mE
	goto be
}
func Fn9693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a8, c, d, H, w, x, e, I, f, a9, ba, J, bb, K, bc int32
	var L, N, bd, be, O, bf, P, bg, Q, y, R, g, S, T, h, bh int32
	var bi, U, bj, V, bk, W, X, bl, bm, Y, bn, Z, bo, aa, z, ab int32
	var i, ac, ad, j, bp, bq, ae, br, af, bs, ag, ah, bt, bu, ai, bv int32
	var aj, bw, ak, A, al, k, am, an, l, bx, by, ao, bz, ap, bA, aq int32
	var ar, bB, bC, as, bD, at, bE, au, B, av, aw, n, ax, ay, o, bF int32
	var bG, az, bH, aA, bI, aB, aC, bJ, bK, aD, bL, aE, bM, aF, C, aG int32
	var p, aH, aI, q, bN, bO, aJ, bP, aK, bQ, aL, aM, bR, bS, aN, bT int32
	var aO, bU, aP, D, E, r, aQ, aR, s, bV, bW, aS, bX, aT, bY, aU int32
	var aV, bZ, b0, aW, b1, aX, b2, aY, F, G, t, aZ, a0, u, b3, b4 int32
	var a1, b5, a2, b6, a3, a4, b7, b8, a5, b9, a6, ca, a7 int32
	var cb, cc, cd, ce, cf, cg, ch, ci int64
	v = 0
	a8 = m.G0
	c = a8 - 944
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+2116)) = uint8(v)
	m.StepsLeft = b - 1
	d = Fn9703(m, c+200, l2)
	a = m.M
	b = m.StepsLeft
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(H)
	w = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 8468793
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	x = 4
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = x
	cb = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cb
	m.StepsLeft = b - 1
	e = Fn8758(m, c+72, c - -64)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	I = Fn9724(m, l1, e, c+136)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn8750(m, I, I, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if a9&x == v {
	} else {
		ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
		J = ba - 4
		bb = *(*int32)(unsafe.Add(a, uint32(J)))
		K = bb - 1
		*(*int32)(unsafe.Add(a, uint32(J))) = K
		if K != 0 {
		} else {
			bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
			L = bc - 4
			if L == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, L)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	N = 0
	m.StepsLeft = b - 1
	Fn9814(m, f, d, N, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9692(m, l0+x, d, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if bd&4 == N {
	} else {
		be = *(*int32)(unsafe.Add(a, uint32(f)+16))
		O = be - 4
		bf = *(*int32)(unsafe.Add(a, uint32(O)))
		P = bf - 1
		*(*int32)(unsafe.Add(a, uint32(O))) = P
		if P != 0 {
		} else {
			bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
			Q = bg - 4
			if Q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	y = 25837860
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 8509642
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(R)
	cc = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cc
	m.StepsLeft = b - 1
	g = Fn8758(m, e, c+56)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn9724(m, l1, g, f)
	a = m.M
	b = m.StepsLeft
	T = 0
	m.StepsLeft = b - 1
	h = Fn8750(m, S, S, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bh&4 == T {
	} else {
		bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
		U = bi - 4
		bj = *(*int32)(unsafe.Add(a, uint32(U)))
		V = bj - 1
		*(*int32)(unsafe.Add(a, uint32(U))) = V
		if V != 0 {
		} else {
			bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
			W = bk - 4
			if W == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, W)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	X = 0
	m.StepsLeft = b - 1
	Fn9814(m, h, d, X, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9692(m, l0+268, d, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if bl&4 == X {
	} else {
		bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
		Y = bm - 4
		bn = *(*int32)(unsafe.Add(a, uint32(Y)))
		Z = bn - 1
		*(*int32)(unsafe.Add(a, uint32(Y))) = Z
		if Z != 0 {
		} else {
			bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
			aa = bo - 4
			if aa == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aa)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	z = 25837860
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 8468016
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(ab)
	cd = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cd
	m.StepsLeft = b - 1
	i = Fn8758(m, g, c+48)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ac = Fn9724(m, l1, i, h)
	a = m.M
	b = m.StepsLeft
	ad = 0
	m.StepsLeft = b - 1
	j = Fn8750(m, ac, ac, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bp&4 == ad {
	} else {
		bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
		ae = bq - 4
		br = *(*int32)(unsafe.Add(a, uint32(ae)))
		af = br - 1
		*(*int32)(unsafe.Add(a, uint32(ae))) = af
		if af != 0 {
		} else {
			bs = *(*int32)(unsafe.Add(a, uint32(i)+16))
			ag = bs - 4
			if ag == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ag)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn9814(m, j, d, ah, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9692(m, l0+532, d, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if bt&4 == ah {
	} else {
		bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
		ai = bu - 4
		bv = *(*int32)(unsafe.Add(a, uint32(ai)))
		aj = bv - 1
		*(*int32)(unsafe.Add(a, uint32(ai))) = aj
		if aj != 0 {
		} else {
			bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
			ak = bw - 4
			if ak == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ak)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	A = 25837860
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 8402530
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(al)
	ce = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ce
	m.StepsLeft = b - 1
	k = Fn8758(m, i, c+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn9724(m, l1, k, j)
	a = m.M
	b = m.StepsLeft
	an = 0
	m.StepsLeft = b - 1
	l = Fn8750(m, am, am, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bx&4 == an {
	} else {
		by = *(*int32)(unsafe.Add(a, uint32(k)+16))
		ao = by - 4
		bz = *(*int32)(unsafe.Add(a, uint32(ao)))
		ap = bz - 1
		*(*int32)(unsafe.Add(a, uint32(ao))) = ap
		if ap != 0 {
		} else {
			bA = *(*int32)(unsafe.Add(a, uint32(k)+16))
			aq = bA - 4
			if aq == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aq)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn9814(m, l, d, ar, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9692(m, l0+796, d, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if bB&4 == ar {
	} else {
		bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
		as = bC - 4
		bD = *(*int32)(unsafe.Add(a, uint32(as)))
		at = bD - 1
		*(*int32)(unsafe.Add(a, uint32(as))) = at
		if at != 0 {
		} else {
			bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
			au = bE - 4
			if au == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, au)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	B = 25837860
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 8396674
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(av)
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = aw
	cf = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cf
	m.StepsLeft = b - 1
	n = Fn8758(m, k, c+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn9724(m, l1, n, l)
	a = m.M
	b = m.StepsLeft
	ay = 0
	m.StepsLeft = b - 1
	o = Fn8750(m, ax, ax, ay)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bF&aw == ay {
	} else {
		bG = *(*int32)(unsafe.Add(a, uint32(n)+16))
		az = bG - 4
		bH = *(*int32)(unsafe.Add(a, uint32(az)))
		aA = bH - 1
		*(*int32)(unsafe.Add(a, uint32(az))) = aA
		if aA != 0 {
		} else {
			bI = *(*int32)(unsafe.Add(a, uint32(n)+16))
			aB = bI - 4
			if aB == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aB)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn9814(m, o, d, aC, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9692(m, l0+1060, d, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = 25837860
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if bJ&4 == aC {
	} else {
		bK = *(*int32)(unsafe.Add(a, uint32(o)+16))
		aD = bK - 4
		bL = *(*int32)(unsafe.Add(a, uint32(aD)))
		aE = bL - 1
		*(*int32)(unsafe.Add(a, uint32(aD))) = aE
		if aE != 0 {
		} else {
			bM = *(*int32)(unsafe.Add(a, uint32(o)+16))
			aF = bM - 4
			if aF == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aF)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	C = 25837860
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 8461218
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(aG)
	cg = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cg
	m.StepsLeft = b - 1
	p = Fn8758(m, n, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aH = Fn9724(m, l1, p, o)
	a = m.M
	b = m.StepsLeft
	aI = 0
	m.StepsLeft = b - 1
	q = Fn8750(m, aH, aH, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bN&4 == aI {
	} else {
		bO = *(*int32)(unsafe.Add(a, uint32(p)+16))
		aJ = bO - 4
		bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
		aK = bP - 1
		*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
		if aK != 0 {
		} else {
			bQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
			aL = bQ - 4
			if aL == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aL)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn9814(m, q, d, aM, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9692(m, l0+1324, d, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if bR&4 == aM {
	} else {
		bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
		aN = bS - 4
		bT = *(*int32)(unsafe.Add(a, uint32(aN)))
		aO = bT - 1
		*(*int32)(unsafe.Add(a, uint32(aN))) = aO
		if aO != 0 {
		} else {
			bU = *(*int32)(unsafe.Add(a, uint32(q)+16))
			aP = bU - 4
			if aP == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aP)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	D = 25837860
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 8578785
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(E)
	ch = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ch
	m.StepsLeft = b - 1
	r = Fn8758(m, p, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aQ = Fn9724(m, l1, r, q)
	a = m.M
	b = m.StepsLeft
	aR = 0
	m.StepsLeft = b - 1
	s = Fn8750(m, aQ, aQ, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bV&4 == aR {
	} else {
		bW = *(*int32)(unsafe.Add(a, uint32(r)+16))
		aS = bW - 4
		bX = *(*int32)(unsafe.Add(a, uint32(aS)))
		aT = bX - 1
		*(*int32)(unsafe.Add(a, uint32(aS))) = aT
		if aT != 0 {
		} else {
			bY = *(*int32)(unsafe.Add(a, uint32(r)+16))
			aU = bY - 4
			if aU == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aU)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn9814(m, s, d, aV, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9692(m, l0+1588, d, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = 25837860
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if bZ&4 == aV {
	} else {
		b0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
		aW = b0 - 4
		b1 = *(*int32)(unsafe.Add(a, uint32(aW)))
		aX = b1 - 1
		*(*int32)(unsafe.Add(a, uint32(aW))) = aX
		if aX != 0 {
		} else {
			b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
			aY = b2 - 4
			if aY == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aY)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	F = 25837860
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 8578337
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(G)
	ci = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ci
	m.StepsLeft = b - 1
	t = Fn8758(m, r, c+8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aZ = Fn9724(m, l1, t, s)
	a = m.M
	b = m.StepsLeft
	a0 = 0
	m.StepsLeft = b - 1
	u = Fn8750(m, aZ, aZ, a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if b3&4 == a0 {
	} else {
		b4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
		a1 = b4 - 4
		b5 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a2 = b5 - 1
		*(*int32)(unsafe.Add(a, uint32(a1))) = a2
		if a2 != 0 {
		} else {
			b6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
			a3 = b6 - 4
			if a3 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a3)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn9814(m, u, d, a4, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9692(m, l0+1852, d, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = 25837860
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if b7&4 == a4 {
	} else {
		b8 = *(*int32)(unsafe.Add(a, uint32(u)+16))
		a5 = b8 - 4
		b9 = *(*int32)(unsafe.Add(a, uint32(a5)))
		a6 = b9 - 1
		*(*int32)(unsafe.Add(a, uint32(a5))) = a6
		if a6 != 0 {
		} else {
			ca = *(*int32)(unsafe.Add(a, uint32(u)+16))
			a7 = ca - 4
			if a7 == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, a7)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b - 1
	Fn9704(m, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 944
	m.StepsLeft = b
	return
}
func Fn10374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, e, H, ad, x, a9, ba, ae, af, bb, bc, r, ag, s, ah, I int32
	var bd, o, be, bf, bg, ai, y, bh, bi, t, bj, bk, aj, bl, ak, bm int32
	var al, p, bn, bo, am, bp, an, bq, ao, br, ap, aq, ar, z, bs, bt int32
	var bu, bv, as, bw, at, bx, au, J, by, K, f, bz, bA, av, L, bB int32
	var N, A, aw, B, bC, ax, ay, az, bD, aA, bE, u, O, P, bF, q int32
	var bG, bH, bI, aB, C, bJ, bK, v, bL, bM, aC, bN, aD, bO, aE, n int32
	var bP, bQ, aF, bR, aG, bS, aH, bT, Q, g, bU, bV, aI, R, bW, S int32
	var D, aJ, E, bX, aK, aL, aM, bY, bZ, aN, b0, h, aO, b1, b2, b3 int32
	var b4, aP, aQ, aR, aS, c, b5, aT, b6, b7, b8, F, b9, ca, aU, cb int32
	var cc, cd, G, aV, aW, aX, T, aY, w, aZ, a0, d, i, j, U, V int32
	var W, a1, X, Y, ce, a2, cf, a3, cg, a4, ch, a5, a6, k, l, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, Z, cr, cs, ct, cu, cv int32
	var a7, aa, ab, ac int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = a9, ba, bC, bX, ci, cj, ck, cl, cm, cn, co, cp, cq
	a8 = m.G0
	e = a8 - 192
	m.G0 = e
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = a7
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(H)
	ad = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ad
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25900324
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = a7
	x = l0 + 12
	if l3&H != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ba = Fn8750(m, x, l1+68, 0)
	a = m.M
	b = m.StepsLeft
	ae = l1 + 4
t:
	af = 0
	m.StepsLeft = b - 1
	bb = Fn8750(m, l0+76, ae, af)
	a = m.M
	b = m.StepsLeft
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+132)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 25837860
	m.StepsLeft = b - 1
	r = Fn8750(m, e+128, x, af)
	a = m.M
	b = m.StepsLeft
	ag = 9
	s = l3 & 4
	ah = ag - s
	if s != 0 {
		goto u
	}
	I = ag
v:
	bd = m.G0
	o = bd + -64
	m.G0 = o
	m.StepsLeft = b - 1
	be = Fn8579(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bf = Fn8680(m, be, r)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		p = ah
		goto a
	}
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(bg)
	ai = 25837860
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	m.StepsLeft = b - 1
	y = Fn8750(m, o, r, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn8579(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bi = Fn8680(m, bh, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	if bi != 0 {
		goto w
	}
	t = -1
x:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bj&4 == 0 {
		p = t
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aj = bk - 4
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bl - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		p = t
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	al = bm - 4
	if al == 25542640 {
		p = t
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	p = t
a:
	m.G0 = o - -64
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+132)))
	if bn&4 == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	am = bo - 4
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bp - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ao = bq - 4
	if ao == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
d:
	if p < 0 {
		goto y
	}
	J = p
z:
	m.StepsLeft = b - 1
	by = Fn8579(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = by
	aA = J
A:
	bE = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	m.StepsLeft = b - 1
	u = Fn8750(m, e, bb, 0)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto B
	}
	O = 3
C:
	if s != 0 {
		goto D
	}
	P = 4
E:
	bF = m.G0
	q = bF + -64
	m.G0 = q
	m.StepsLeft = b - 1
	bG = Fn8579(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bH = Fn8680(m, bG, u)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		n = O
		goto b
	}
	bI = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(bI)
	aB = 25837860
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	m.StepsLeft = b - 1
	C = Fn8750(m, q, u, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bJ = Fn8579(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bK = Fn8680(m, bJ, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if bK != 0 {
		goto F
	}
	v = -1
G:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bL&4 == 0 {
		n = v
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aC = bM - 4
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bN - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		n = v
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aE = bO - 4
	if aE == 25542640 {
		n = v
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	n = v
b:
	m.G0 = q - -64
	*(*int32)(unsafe.Add(a, uint32(u))) = 25837860
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bP&4 == 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aF = bQ - 4
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bR - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aH = bS - 4
	if aH == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
e:
	if 0 <= n {
		goto H
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if 32 <= uint32(Q) {
		goto I
	}
	m.StepsLeft = b - 1
	bY = Fn8579(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bY
l:
	if 0 <= aA|n {
		goto J
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ac
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(h))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 52
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	b2 = Fn8688(m, h, b1)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	b4 = Fn8688(m, b2, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aP = Fn8705(m, b4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aQ == aO {
		goto m
	}
	m.StepsLeft = b - 1
	aR = Fn8674(m, aQ)
	a = m.M
	b = m.StepsLeft
	if aR == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aP
	aS = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = aS
	c = *(*int32)(unsafe.Add(a, uint32(l1)+1924))
	if c == -1 {
		goto n
	}
	if uint32(c) <= 55295 {
		goto L
	}
	if uint32(c) <= 65535 {
		goto M
	}
	if 1114111 < uint32(c) {
		F = 4756
		goto f
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[47]))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+b7<<1)+uint32(_consts[48]))))
	F = c&31 + b8<<2
f:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[48]))))
	if b9&31 != 9 {
		goto n
	}
	if uint32(c) <= 55295 {
		goto N
	}
	if uint32(c) <= 65535 {
		goto O
	}
	if 1114111 < uint32(c) {
		G = 4756
		goto g
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[47]))))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+cc<<1)+uint32(_consts[48]))))
	G = c&31 + cd<<2
g:
	aV = 1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(aV)%32))+uint32(_consts[48]))))
	aX = int32(uint32(aW)>>6) - aV
	if 704 <= uint32(aW) {
		goto P
	}
	T = aX
Q:
	if T&128 == 0 {
		w = aX
		goto c
	}
	if uint32(c-97) <= 25 {
		goto R
	}
	if uint32(c-65) <= 25 {
		goto S
	}
	if uint32(c-65345) <= 25 {
		goto T
	}
	if uint32(c-65313) < 26 {
		goto U
	}
	aY = T
V:
	w = aY
c:
	aZ = base.I32_extend8_s(w)
	if 10 <= aZ {
		goto W
	}
	a0 = aZ
X:
	if a0 == 0 {
		goto Y
	}
n:
	m.StepsLeft = b - 1
	d = Fn1061(m, 644)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto Z
	}
	U = 0
aa:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if V == 0 {
		goto o
	}
	W = V - 4
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a1 != 0 {
		goto ab
	}
p:
	if W == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = U
	k = 0
	m.StepsLeft = b - 1
	l = Fn8750(m, U, l1+260, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ci = Fn8750(m, l - -64, l1+1156, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cj = Fn8750(m, l+128, l1+1220, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ck = Fn8750(m, l+192, l1+1284, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cl = Fn8750(m, l+256, l1+1348, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cm = Fn8750(m, l+320, l1+1412, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cn = Fn8750(m, l+384, l1+1476, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	co = Fn8750(m, l+448, l1+1540, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cp = Fn8750(m, l+512, l1+1604, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cq = Fn8750(m, l+576, l1+1668, k)
	a = m.M
	b = m.StepsLeft
Y:
	Z = 1
	cr = int32(uint32(l3)>>4) & Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(cr)
	cs = int32(uint32(l3)>>5) & Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(cs)
	ct = int32(uint32(l3)>>3) & Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ct)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(cu)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(cv)
	m.G0 = e + 192
	m.StepsLeft = b
	return l0
s:
	m.StepsLeft = b - 1
	a9 = Fn8750(m, x, l1+1092, 0)
	a = m.M
	b = m.StepsLeft
	ae = l1 + 644
	goto t
u:
	I = 6
	goto v
w:
	t = I
	goto x
ac:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 32 <= uint32(K) {
		goto ad
	}
	m.StepsLeft = b - 1
	bD = Fn8579(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bD
ae:
	aA = -1
	goto A
y:
	br = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(br)
	ap = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ap
	aq = 8
	ar = 0
	m.StepsLeft = b - 1
	z = Fn8750(m, e - -64, x, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bs = Fn8579(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bt = Fn8680(m, bs, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if bu&4 == ar {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+16))
	as = bv - 4
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bw - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	au = bx - 4
	if au == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
h:
	if bt == 0 {
		goto ac
	}
	J = aq
	goto z
ad:
	m.StepsLeft = b - 1
	f = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto af
	}
ag:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = base.I32_extend16_s(K)
	if av < 0 {
		goto ah
	}
	L = av >> 5
ai:
	if L == 0 {
		goto aj
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K&2 != 0 {
		goto ak
	}
	N = bB
al:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if base.B2i32(L == 1)|base.B2i32(A&64512 != 55296) != 0 {
		B = A
		goto i
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if aw&64512 != 56320 {
		B = A
		goto i
	}
	B = A<<10 + aw - 56613888
i:
	m.StepsLeft = b - 1
	bC = Fn8669(m, f, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn8705(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ay == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	az = Fn8674(m, ay)
	a = m.M
	b = m.StepsLeft
	if az == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ax
	goto ae
af:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aa
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(f))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 52
	goto ag
ah:
	L = bA
	goto ai
aj:
	B = 65535
	goto i
ak:
	N = l0 + 18
	goto al
B:
	O = 5
	goto C
D:
	P = 6
	goto E
F:
	v = P
	goto G
H:
	m.StepsLeft = b - 1
	bT = Fn8579(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bT
	goto l
I:
	m.StepsLeft = b - 1
	g = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto am
	}
an:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aI = base.I32_extend16_s(Q)
	if aI < 0 {
		goto ao
	}
	R = aI >> 5
ap:
	if R == 0 {
		goto aq
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Q&2 != 0 {
		goto ar
	}
	S = bW
as:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if base.B2i32(R == 1)|base.B2i32(D&64512 != 55296) != 0 {
		E = D
		goto j
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	if aJ&64512 != 56320 {
		E = D
		goto j
	}
	E = D<<10 + aJ - 56613888
j:
	m.StepsLeft = b - 1
	bX = Fn8669(m, g, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aK = Fn8705(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if aL == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aM = Fn8674(m, aL)
	a = m.M
	b = m.StepsLeft
	if aM == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = aK
	goto l
am:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ab
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(g))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 52
	goto an
ao:
	R = bV
	goto ap
aq:
	E = 65535
	goto j
ar:
	S = l0 + 82
	goto as
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bZ
	if s != 0 {
		goto at
	}
	aN = 24
au:
	m.StepsLeft = b - 1
	b0 = Fn8579(m, aN)
	a = m.M
	b = m.StepsLeft
	aS = b0
	goto K
at:
	aN = 23
	goto au
L:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[48]))))
	F = c&31 + b5<<2
	goto f
M:
	if uint32(c) < 56320 {
		goto av
	}
	aT = 0
aw:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aT)+uint32(_consts[48]))))
	F = c&31 + b6<<2
	goto f
av:
	aT = 640
	goto aw
N:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[48]))))
	G = c&31 + ca<<2
	goto g
O:
	if uint32(c) < 56320 {
		goto ax
	}
	aU = 0
ay:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aU)+uint32(_consts[48]))))
	G = c&31 + cb<<2
	goto g
ax:
	aU = 640
	goto ay
P:
	T = -1
	goto Q
R:
	w = c - 87
	goto c
S:
	w = c - 55
	goto c
T:
	w = c - 55
	goto c
U:
	aY = c - 23
	goto V
W:
	a0 = -1
	goto X
Z:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+584)) = uint16(i)
	j = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+580)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+520)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+516)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+456)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+392)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+328)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+264)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+200)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	U = d + 4
	goto aa
ab:
	X = a1 << 6
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X + V
	*(*int32)(unsafe.Add(a, uint32(Y+-64))) = 25837860
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Y-60))))
	if ce&4 == 0 {
		goto k
	}
	a2 = Y - 48
	cf = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cf - 4
	cg = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cg - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = ch - 4
	if a5 == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
k:
	a6 = X + -64
	if a6 != 0 {
		X = a6
		goto az
	}
	goto p
	goto p
}
func Fn10851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var jT, c9, da, db, jU, dc, dd, ay, de, jV, df, dg, dh, X, di, dj int32
	var dk, br, dl, w, jW, jX, bs, bt, dm, aQ, aR, jY, dn, do, dp, jZ int32
	var dq, j0, j1, dr, ds, j2, dt, bu, aS, du, dv, j3, dw, j4, j5, dx int32
	var j6, bv, j7, dy, af, j8, dz, j9, dA, ka, kb, dB, kc, kd, ke, kf int32
	var kg, kh, ki, dC, kj, kk, kl, dD, km, kn, ko, E, d, dE, dF, dG int32
	var kp, kq, dH, kr, ks, dI, dJ, kt, ku, kv, kw, dK, dL, dM, y, kx int32
	var ky, kz, kA, kB, kC, dN, kD, K, kE, kF, kG, kH, dO, kI, dP, kJ int32
	var dQ, kK, kL, Y, v, g, aT, f, kM, kN, kO, dR, ag, ah, kP, bw int32
	var bx, dS, dT, dU, by, dV, dW, dX, dY, dZ, bz, r, kQ, d0, kR, d1 int32
	var kS, d2, kT, d3, kU, d4, kV, d5, kW, d6, kX, d7, kY, d8, kZ, d9 int32
	var k0, ea, k1, eb, k2, ec, k3, ed, k4, ee, k5, bA, ef, eg, eh, aU int32
	var aV, ei, bB, ai, ej, ek, bC, el, em, en, bD, eo, ep, k6, bE, eq int32
	var er, es, et, bF, bG, eu, aj, ev, ew, k7, ex, k8, ey, k9, ez, la int32
	var bH, eA, eB, eC, az, bI, eD, lb, eE, eF, eG, eH, eI, p, eJ, eK int32
	var eL, lc, eM, ld, eN, le, eO, lf, eP, lg, eQ, lh, eR, li, eS, lj int32
	var eT, lk, eU, ll, eV, lm, eW, ln, eX, lo, eY, lp, eZ, lq, e0, e1 int32
	var lr, aW, bJ, e2, e3, aX, bK, aA, bL, bM, e4, e5, bN, e6, e7, e8 int32
	var bO, e9, fa, ls, bP, fb, fc, fd, fe, bQ, bR, ff, ak, fg, fh, lt int32
	var fi, lu, fj, lv, fk, lw, bS, fl, fm, fn, bT, bU, fo, lx, ly, fp int32
	var fq, fr, bV, lz, F, aY, lA, lB, bW, fs, ft, bX, fu, lC, bY, lD int32
	var bZ, fv, b0, fw, lE, lF, b1, b2, fx, b3, fy, lG, lH, fz, al, Z int32
	var am, b4, fA, fB, aa, fC, fD, fE, fF, fG, lI, aZ, aB, t, lJ, aC int32
	var aD, lK, aE, lL, aF, lM, fH, lN, a0, lO, lP, lQ, lR, fI, lS, a1 int32
	var lT, lU, lV, lW, fJ, lX, a2, lY, lZ, l2, l3, fK, l4, a3, l5, l6 int32
	var l7, l8, fL, fM, fN, fO, ab, fP, fQ, fR, fS, l9, ma, mb, mc, md int32
	var fT, h, i, j, me, fU, mf, fV, mg, fW, mh, fX, mi, fY, mj, fZ int32
	var mk, f0, ml, f1, mm, f2, mn, f3, mo, f4, mp, f5, mq, f6, mr, f7 int32
	var ms, f8, mt, f9, mu, ga, mv, gb, mw, gc, mx, b5, b6, a4, b7, z int32
	var gd, my, L, G, mz, A, ge, mA, mB, gf, mC, mD, gg, mE, mF, gh int32
	var mG, mH, gi, mI, mJ, gj, mK, mL, gk, gl, mM, mN, gm, gn, b8, a5 int32
	var N, O, mO, mP, b9, mQ, gp, mR, ca, mS, mT, cb, mU, mV, cc, mW int32
	var mX, cd, mY, mZ, ce, m0, m1, P, gq, m2, m3, gr, m4, gs, gt, gu int32
	var m5, gv, m6, m7, a6, cf, gw, m8, Q, an, m9, na, cg, nb, ch, ci int32
	var gx, gy, a7, nc, cj, nd, ne, nf, ng, gz, nh, gA, gB, gC, ck, R int32
	var ni, nj, nk, nl, nm, a8, nn, no, gD, a9, cl, gE, gF, np, gG, ba int32
	var nq, aG, aH, x, cm, c, nr, o, ns, nt, nu, gH, ao, ap, nv, cn int32
	var co, gI, gJ, gK, cp, gL, gM, gN, gO, gP, cq, s, nw, gQ, nx, gR int32
	var ny, gS, nz, gT, nA, gU, nB, gV, nC, gW, nD, gX, nE, gY, nF, gZ int32
	var nG, g0, nH, g1, nI, g2, nJ, g3, nK, g4, nL, cr, g5, g6, g7, bb int32
	var bc, g8, cs, aq, g9, ha, ct, hb, hc, hd, cu, he, hf, nM, cv, hg int32
	var hh, hi, hj, cw, cx, hk, ar, hl, hm, nN, hn, nO, ho, nP, hp, nQ int32
	var cy, hq, hr, hs, aI, cz, ht, nR, hu, hv, hw, hx, hy, q, hz, hA int32
	var hB, nS, hC, nT, hD, nU, hE, nV, hF, nW, hG, nX, hH, nY, hI, nZ int32
	var hJ, n0, hK, n1, hL, n2, hM, n3, hN, n4, hO, n5, hP, n6, hQ, hR int32
	var n7, bd, cA, hS, hT, be, cB, aJ, cC, cD, hU, hV, cE, hW, hX, hY int32
	var cF, hZ, h0, n8, cG, h1, h2, h3, h4, cH, cI, h5, as, h6, h7, n9 int32
	var h8, oa, h9, ob, ia, oc, cJ, ib, ic, id, cK, cL, ie, od, oe, ig int32
	var ih, ii, cM, of, H, bf, og, oh, cN, ij, ik, cO, il, oi, cP, oj int32
	var cQ, im, cR, in, ok, ol, cS, cT, io, cU, ip, om, on, iq, at, ac int32
	var au, cV, ir, is, ad, it, iu, iv, iw, ix, oo, bg, aK, u, op, aL int32
	var aM, oq, aN, or, aO, os, iy, ot, bh, ou, ov, ow, ox, iz, oy, bi int32
	var oz, oA, oB, oC, iA, oD, bj, oE, oF, oG, oH, iB, oI, bk, oJ, oK int32
	var oL, oM, iC, iD, iE, iF, ae, iG, iH, iI, iJ, oN, oO, oP, oQ, oR int32
	var iK, k, l, n, oS, iL, oT, iM, oU, iN, oV, iO, oW, iP, oX, iQ int32
	var oY, iR, oZ, iS, o0, iT, o1, iU, o2, iV, o3, iW, o4, iX, o5, iY int32
	var o6, iZ, o7, i0, o8, i1, o9, i2, pa, i3, pb, cW, cX, bl, cY, B int32
	var i4, pc, S, I, pd, C, i5, pe, pf, i6, pg, ph, i7, pi, pj, i8 int32
	var pk, pl, i9, pm, pn, ja, po, pp, jb, jc, pq, pr, jd, je, cZ, bm int32
	var T, U, ps, pt, c0, pu, jf, pv, c1, pw, px, c2, py, pz, c3, pA int32
	var pB, c4, pC, pD, c5, pE, pF, V, jg, pG, pH, pI, jh, pJ, ji, jj int32
	var jk, aP, pK, c6, bn, jl, pL, pM, jm, av, jn, jo, bo, pN, pO, W int32
	var jp, pP, pQ, aw, pR, bp, pS, jq, jr, js, pT, jt, pU, pV, ju, jv int32
	var pW, jw, c7, bq, jx, jy, pX, jz, pY, pZ, jA, p0, jB, p1, jC, ax int32
	var p2, jD, p3, jE, p4, jF, p5, jG, jH, p6, p7, p8, p9, qa, qb, J int32
	var e, jI, jJ, jK, qc, qd, jL, qe, qf, jM, jN, qg, qh, qi, qj, jO int32
	var jP, jQ, D, qk, ql, qm, qn, qo, qp, jR, qq, jS, c8 int32
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c9 = jT - 5
	da = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(c9) < uint32(da) {
		goto C
	}
	db = da
D:
	jU = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	dd = base.B2i32(l1 == 4)
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	df = int32(uint32(jV+42) >> 3)
	if uint32(de) < uint32(df) {
		a6 = ay
		cf = 1
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	X = dg - dh
	if uint32(X) <= 65534 {
		goto F
	}
	br = 65535
G:
	dl = de - df
	if uint32(br) < uint32(dl) {
		goto H
	}
	w = dl
I:
	jW = base.B2i32(uint32(w) < uint32(X))
	if jW == 0 {
		goto J
	}
	bs = 0
K:
	if uint32(w) < uint32(db) {
		goto L
	}
M:
	dm = 0
	aQ = bs & dd
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	if 14 <= aR {
		goto N
	}
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))))
	dt = int32(int64(j2) | int64(aQ<<(uint(aR)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint16(dt)
	bu = dt
	aS = aR + 3
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = aS
	if 9 <= aS {
		goto P
	}
	if aS <= 0 {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dx + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dx+j6))) = uint8(bu)
i:
	bv = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint16(bv)
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = bv
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dy + af
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = (j7-af)&7 + af
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dy+j8))) = uint8(dm)
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dz + af
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dz+j9))) = uint8(bv)
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dA + af
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kb = 65535
	*(*uint8)(unsafe.Add(a, uint32(dA+ka))) = uint8(kb)
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dB + af
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kd = 255
	*(*uint8)(unsafe.Add(a, uint32(dB+kc))) = uint8(kd)
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ke + dm
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(kf+kg-4))) = uint8(w)
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dC = 8
	kj = int32(uint32(w) >> (uint(dC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(kh+ki-3))) = uint8(kj)
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dD = w ^ -1
	*(*uint8)(unsafe.Add(a, uint32(kk+kl-2))) = uint8(dD)
	km = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ko = int32(uint32(dD) >> (uint(dC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(km+kn-1))) = uint8(ko)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(E)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if dE == 16 {
		goto Q
	}
	if dE < 8 {
		goto R
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dJ + 1
	kt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(dJ+kt))) = uint8(ku)
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = uint16(kv)
	kw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	dK = kw - 8
S:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = dK
R:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if uint32(dL) < uint32(dM) {
		goto T
	}
	y = dM
U:
	if y == 0 {
		goto j
	}
	if y != 0 {
		goto V
	}
W:
	kz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = kz + y
	kA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kA + y
	kB = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = kB + y
	kC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = kC - y
	dN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dN - y
	if dN != y {
		goto j
	}
	kD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kD
j:
	if dg != dh {
		goto X
	}
	Y = w
Y:
	if Y != 0 {
		goto Z
	}
aa:
	if aQ == 0 {
		goto E
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = m7
	cf = 0
h:
	gw = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if gw == dc {
		goto ab
	}
	Q = dc - gw
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(an) <= uint32(Q) {
		goto ac
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(Q) < uint32(nb-ch) {
		cj = ch
		goto k
	}
	ci = ch - an
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ci
	if ci != 0 {
		goto ad
	}
ae:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if uint32(gy) <= 1 {
		goto af
	}
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if uint32(nc) <= uint32(a7) {
		cj = a7
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = a7
	cj = a7
k:
	if Q != 0 {
		goto ah
	}
ai:
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	gz = ng + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = gz
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	gB = nh - gA
	if uint32(Q) < uint32(gB) {
		goto aj
	}
	gC = gB
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = gC + gA
	ck = gz
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ck
	R = ck
am:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if uint32(ni) < uint32(R) {
		goto an
	}
ao:
	if cf != 0 {
		goto ap
	}
	jS = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = 8
	c8 = jS
l:
	m.StepsLeft = b
	return c8
C:
	db = c9
	goto D
F:
	di = 65535
	dj = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if uint32(di-X) <= uint32(dj) {
		goto ar
	}
	dk = dj + X
as:
	br = dk
	goto G
ar:
	dk = di
	goto as
H:
	w = br
	goto I
J:
	jX = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bs = base.B2i32(jX == w-X)
	goto K
L:
	bt = 0
	if (dd|base.B2i32(w != bt))&base.B2i32(l1 != bt)&bs == bt {
		a6 = ay
		cf = 1
		goto h
	}
	goto M
N:
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))))
	dn = int32(int64(jY) | int64(aQ<<(uint(aR)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint16(dn)
	do = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = do + dp
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(do+jZ))) = uint8(dn)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dq + dp
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(dq+j0))) = uint8(j1)
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	ds = int32(uint32(aQ&65535) >> (uint(16-dr) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint16(ds)
	bu = ds
	aS = dr - 13
	goto O
P:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = du + dv
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(du+j3))) = uint8(bu)
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dw + dv
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(dw+j4))) = uint8(j5)
	goto i
Q:
	dF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dF + dG
	kp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(dF+kp))) = uint8(kq)
	dH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dH + dG
	kr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(dH+kr))) = uint8(ks)
	dI = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = uint16(dI)
	dK = dI
	goto S
T:
	y = dL
	goto U
V:
	kx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, kx, ky, y)
	goto W
X:
	if uint32(w) < uint32(X) {
		goto at
	}
	K = X
au:
	if K != 0 {
		goto av
	}
aw:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	kI = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = kI + K
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	kJ = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	*(*int32)(unsafe.Add(a, uint32(dP)+16)) = kJ - K
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	kK = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	*(*int32)(unsafe.Add(a, uint32(dQ)+20)) = kK + K
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = kL + K
	Y = w - K
	goto Y
at:
	K = w
	goto au
av:
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, kF, kG+kH, K)
	goto aw
Z:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aT != 0 {
		goto ax
	}
	gs = v
	gt = g
ay:
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = Y + gt
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	m5 = *(*int32)(unsafe.Add(a, uint32(gu)+16))
	*(*int32)(unsafe.Add(a, uint32(gu)+16)) = m5 - Y
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m6 = *(*int32)(unsafe.Add(a, uint32(gv)+20))
	*(*int32)(unsafe.Add(a, uint32(gv)+20)) = m6 + Y
	goto aa
ax:
	if uint32(aT) < uint32(Y) {
		goto az
	}
	f = Y
aA:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aT - f
	if f != 0 {
		goto aB
	}
aC:
	kN = *(*int32)(unsafe.Add(a, uint32(v)+28))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+24))
	switch kO - 1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
m:
	m2 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = m2 + f
	m3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = m3 + f
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m4 = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	gs = gr
	gt = m4
	goto ay
az:
	f = aT
	goto aA
aB:
	kM = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, g, kM, f)
	goto aC
aE:
	lz = *(*int32)(unsafe.Add(a, uint32(v)+48))
	F = 0
	if g == F {
		goto aF
	}
	aY = lz ^ -1
	if 23 <= uint32(f) {
		goto aG
	}
	b5 = aY
	b6 = g
	a4 = f
aH:
	if 8 <= uint32(a4) {
		goto aI
	}
	a5 = b5
	N = b6
	O = a4
aJ:
	if O == 0 {
		P = a5
		goto a
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	mP = *(*int32)(unsafe.Add(a, uint32((mO^a5)&255<<2)+uint32(_consts[56])))
	b9 = mP ^ int32(uint32(a5)>>8)
	if O == 1 {
		P = b9
		goto a
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	gp = 2
	mR = *(*int32)(unsafe.Add(a, uint32((mQ^b9)&255<<(uint(gp)%32))+uint32(_consts[56])))
	ca = mR ^ int32(uint32(b9)>>8)
	if O == gp {
		P = ca
		goto a
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	mT = *(*int32)(unsafe.Add(a, uint32((mS^ca)&255<<2)+uint32(_consts[56])))
	cb = mT ^ int32(uint32(ca)>>8)
	if O == 3 {
		P = cb
		goto a
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	mV = *(*int32)(unsafe.Add(a, uint32((mU^cb)&255<<2)+uint32(_consts[56])))
	cc = mV ^ int32(uint32(cb)>>8)
	if O == 4 {
		P = cc
		goto a
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	mX = *(*int32)(unsafe.Add(a, uint32((mW^cc)&255<<2)+uint32(_consts[56])))
	cd = mX ^ int32(uint32(cc)>>8)
	if O == 5 {
		P = cd
		goto a
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	mZ = *(*int32)(unsafe.Add(a, uint32((mY^cd)&255<<2)+uint32(_consts[56])))
	ce = mZ ^ int32(uint32(cd)>>8)
	if O == 6 {
		P = ce
		goto a
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+6)))
	m1 = *(*int32)(unsafe.Add(a, uint32((m0^ce)&255<<2)+uint32(_consts[56])))
	P = m1 ^ int32(uint32(ce)>>8)
a:
	gq = P ^ -1
aK:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = gq
	goto m
aD:
	dR = *(*int32)(unsafe.Add(a, uint32(v)+48))
	ag = dR & 65535
	ah = int32(uint32(dR) >> 16)
	if f == 1 {
		goto aL
	}
	if g != 0 {
		goto aM
	}
	fr = 1
aN:
	bV = fr
n:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = bV
	goto m
aL:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bw = ag + kP
	if 65520 < uint32(bw) {
		goto aO
	}
	bx = bw
aP:
	dS = bx + ah
	dT = dS << 16
	if 65520 < uint32(dS) {
		goto aQ
	}
	dU = dT
aR:
	bV = dU | bx
	goto n
aO:
	bx = bw - 65521
	goto aP
aQ:
	dU = dT + 983040
	goto aR
aM:
	if 16 <= uint32(f) {
		goto aS
	}
	if f == 0 {
		az = ag
		bI = ah
		goto o
	}
	ej = f & 3
	if ej == 0 {
		goto aT
	}
	ek = f
	bC = g
	el = ag
	em = ah
	en = ej
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 1
	eo = bC + bD
	ep = ek - bD
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bE = el + k6
	eq = bE + em
	er = en - bD
	if er != 0 {
		ek = ep
		bC = eo
		el = bE
		em = eq
		en = er
		goto aU
	}
	es = ep
	et = eo
	bF = bE
	bG = eq
aV:
	if uint32(f) < 4 {
		az = bF
		bI = bG
		goto o
	}
	eu = es
	aj = et
	ev = bF
	ew = bG
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ex = ev + k7
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	ey = ex + k8
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	ez = ey + k9
	la = int32(*(*uint8)(unsafe.Add(a, uint32(aj+3))))
	bH = ez + la
	eA = bH + (ez + (ey + (ex + ew)))
	eB = 4
	eC = eu - eB
	if eC != 0 {
		eu = eC
		aj = aj + eB
		ev = bH
		ew = eA
		goto aW
	}
	az = bH
	bI = eA
o:
	eD = 65521
	lb = base.I32_rem_u_s(bI, eD)
	if 65520 < uint32(az) {
		goto aX
	}
	eE = az
aY:
	bV = lb<<16 | eE
	goto n
p:
	fr = fq<<16 | fp
	goto aN
e:
	fo = 65521
	lx = base.I32_rem_u_s(bU, fo)
	ly = base.I32_rem_u_s(bT, fo)
	fp = ly
	fq = lx
	goto p
q:
	e4 = aA & 3
	if e4 == 0 {
		goto aZ
	}
	e5 = aA
	bN = bK
	e6 = bL
	e7 = bM
	e8 = e4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	e9 = bN + bO
	fa = e5 - bO
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bP = e6 + ls
	fb = bP + e7
	fc = e8 - bO
	if fc != 0 {
		e5 = fa
		bN = e9
		e6 = bP
		e7 = fb
		e8 = fc
		goto a0
	}
	fd = fa
	fe = e9
	bQ = bP
	bR = fb
a1:
	if uint32(aA) < 4 {
		bT = bQ
		bU = bR
		goto e
	}
	ff = fd
	ak = fe
	fg = bQ
	fh = bR
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	fi = fg + lt
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ak+1))))
	fj = fi + lu
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(ak+2))))
	fk = fj + lv
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(ak+3))))
	bS = fk + lw
	fl = bS + (fk + (fj + (fi + fh)))
	fm = 4
	fn = ff - fm
	if fn != 0 {
		ff = fn
		ak = ak + fm
		fg = bS
		fh = fl
		goto a2
	}
	bT = bS
	bU = fl
	goto e
r:
	p = eF
	eJ = eG
	eK = eH
	eL = eI
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	eM = eK + lc
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	eN = eM + ld
	le = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	eO = eN + le
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	eP = eO + lf
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	eQ = eP + lg
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	eR = eQ + lh
	li = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	eS = eR + li
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	eT = eS + lj
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	eU = eT + lk
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	eV = eU + ll
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(p+10))))
	eW = eV + lm
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(p+11))))
	eX = eW + ln
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	eY = eX + lo
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(p+13))))
	eZ = eY + lp
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(p+14))))
	e0 = eZ + lq
	e1 = 15
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(p+e1))))
	aW = e0 + lr
	bJ = eM + eL + eN + eO + eP + eQ + eR + eS + eT + eU + eV + eW + eX + eY + eZ + e0 + aW
	e2 = 16
	e3 = p + e2
	aX = eJ - e2
	if uint32(e1) < uint32(aX) {
		p = e3
		eJ = aX
		eK = aW
		eL = bJ
		goto a3
	}
	if aX == 0 {
		bT = aW
		bU = bJ
		goto e
	}
	bK = e3
	aA = aX
	bL = aW
	bM = bJ
	goto q
aS:
	if uint32(f) < 5552 {
		eF = g
		eG = f
		eH = ag
		eI = ah
		goto r
	}
	by = g
	dV = f
	dW = ag
	dX = ah
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = dW
	dZ = dX
	bz = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = by + bz
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	d0 = dY + kQ
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	d1 = d0 + kR
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	d2 = d1 + kS
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	d3 = d2 + kT
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	d4 = d3 + kU
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	d5 = d4 + kV
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	d6 = d5 + kW
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	d7 = d6 + kX
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	d8 = d7 + kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	d9 = d8 + kZ
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(r+10))))
	ea = d9 + k0
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(r+11))))
	eb = ea + k1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+12))))
	ec = eb + k2
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+13))))
	ed = ec + k3
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(r+14))))
	ee = ed + k4
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(r+15))))
	bA = ee + k5
	ef = d0 + dZ + d1 + d2 + d3 + d4 + d5 + d6 + d7 + d8 + d9 + ea + eb + ec + ed + ee + bA
	eg = bz + 16
	if eg != 5552 {
		dY = bA
		dZ = ef
		bz = eg
		goto a5
	}
	eh = 65521
	aU = base.I32_rem_u_s(ef, eh)
	aV = base.I32_rem_u_s(bA, eh)
	ei = 5552
	bB = by + ei
	ai = dV - ei
	if 5551 < uint32(ai) {
		by = bB
		dV = ai
		dW = aV
		dX = aU
		goto a4
	}
	if ai == 0 {
		fp = aV
		fq = aU
		goto p
	}
	if 15 < uint32(ai) {
		eF = bB
		eG = ai
		eH = aV
		eI = aU
		goto r
	}
	bK = bB
	aA = ai
	bL = aV
	bM = aU
	goto q
aT:
	es = f
	et = g
	bF = ag
	bG = ah
	goto aV
aX:
	eE = az - eD
	goto aY
aZ:
	fd = aA
	fe = bK
	bQ = bL
	bR = bM
	goto a1
aF:
	gq = 0
	goto aK
aG:
	if g&3 == 0 {
		al = aY
		Z = g
		am = f
		goto c
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	lB = *(*int32)(unsafe.Add(a, uint32((lA^aY)&255<<2)+uint32(_consts[56])))
	bW = lB ^ int32(uint32(aY)>>8)
	fs = 1
	ft = f - fs
	bX = 0
	fu = g + fs
	if base.B2i32(ft == bX)|base.B2i32(fu&3 == bX) == bX {
		goto a6
	}
	al = bW
	Z = fu
	am = ft
c:
	b4 = base.I32_div_u_s(am, int32(20))
	fA = b4 - 1
	if fA != 0 {
		goto a7
	}
	fO = al
	ab = Z
	fP = F
	fQ = F
	fR = F
	fS = F
a8:
	l9 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	mb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	mc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	md = *(*int32)(unsafe.Add(a, uint32(ab)))
	fT = md ^ fO
	h = 8
	i = 255
	j = 2
	me = *(*int32)(unsafe.Add(a, uint32(fT&i<<(uint(j)%32))+uint32(_consts[56])))
	fU = int32(uint32(fT)>>(uint(h)%32)) ^ me
	mf = *(*int32)(unsafe.Add(a, uint32(fU&i<<(uint(j)%32))+uint32(_consts[56])))
	fV = int32(uint32(fU)>>(uint(h)%32)) ^ mf
	mg = *(*int32)(unsafe.Add(a, uint32(fV&i<<(uint(j)%32))+uint32(_consts[56])))
	fW = int32(uint32(fV)>>(uint(h)%32)) ^ mg
	mh = *(*int32)(unsafe.Add(a, uint32(fW&i<<(uint(j)%32))+uint32(_consts[56])))
	fX = mc ^ (mh ^ fS) ^ int32(uint32(fW)>>(uint(h)%32))
	mi = *(*int32)(unsafe.Add(a, uint32(fX&i<<(uint(j)%32))+uint32(_consts[56])))
	fY = int32(uint32(fX)>>(uint(h)%32)) ^ mi
	mj = *(*int32)(unsafe.Add(a, uint32(fY&i<<(uint(j)%32))+uint32(_consts[56])))
	fZ = int32(uint32(fY)>>(uint(h)%32)) ^ mj
	mk = *(*int32)(unsafe.Add(a, uint32(fZ&i<<(uint(j)%32))+uint32(_consts[56])))
	f0 = int32(uint32(fZ)>>(uint(h)%32)) ^ mk
	ml = *(*int32)(unsafe.Add(a, uint32(f0&i<<(uint(j)%32))+uint32(_consts[56])))
	f1 = mb ^ (ml ^ fR) ^ int32(uint32(f0)>>(uint(h)%32))
	mm = *(*int32)(unsafe.Add(a, uint32(f1&i<<(uint(j)%32))+uint32(_consts[56])))
	f2 = int32(uint32(f1)>>(uint(h)%32)) ^ mm
	mn = *(*int32)(unsafe.Add(a, uint32(f2&i<<(uint(j)%32))+uint32(_consts[56])))
	f3 = int32(uint32(f2)>>(uint(h)%32)) ^ mn
	mo = *(*int32)(unsafe.Add(a, uint32(f3&i<<(uint(j)%32))+uint32(_consts[56])))
	f4 = int32(uint32(f3)>>(uint(h)%32)) ^ mo
	mp = *(*int32)(unsafe.Add(a, uint32(f4&i<<(uint(j)%32))+uint32(_consts[56])))
	f5 = ma ^ (mp ^ fQ) ^ int32(uint32(f4)>>(uint(h)%32))
	mq = *(*int32)(unsafe.Add(a, uint32(f5&i<<(uint(j)%32))+uint32(_consts[56])))
	f6 = int32(uint32(f5)>>(uint(h)%32)) ^ mq
	mr = *(*int32)(unsafe.Add(a, uint32(f6&i<<(uint(j)%32))+uint32(_consts[56])))
	f7 = int32(uint32(f6)>>(uint(h)%32)) ^ mr
	ms = *(*int32)(unsafe.Add(a, uint32(f7&i<<(uint(j)%32))+uint32(_consts[56])))
	f8 = int32(uint32(f7)>>(uint(h)%32)) ^ ms
	mt = *(*int32)(unsafe.Add(a, uint32(f8&i<<(uint(j)%32))+uint32(_consts[56])))
	f9 = l9 ^ (mt ^ fP) ^ int32(uint32(f8)>>(uint(h)%32))
	mu = *(*int32)(unsafe.Add(a, uint32(f9&i<<(uint(j)%32))+uint32(_consts[56])))
	ga = int32(uint32(f9)>>(uint(h)%32)) ^ mu
	mv = *(*int32)(unsafe.Add(a, uint32(ga&i<<(uint(j)%32))+uint32(_consts[56])))
	gb = int32(uint32(ga)>>(uint(h)%32)) ^ mv
	mw = *(*int32)(unsafe.Add(a, uint32(gb&i<<(uint(j)%32))+uint32(_consts[56])))
	gc = int32(uint32(gb)>>(uint(h)%32)) ^ mw
	mx = *(*int32)(unsafe.Add(a, uint32(gc&i<<(uint(j)%32))+uint32(_consts[56])))
	b5 = int32(uint32(gc)>>(uint(h)%32)) ^ mx
	b6 = ab + 20
	a4 = b4*-20 + am
	goto aH
a6:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bY = 2
	lD = *(*int32)(unsafe.Add(a, uint32((lC^bW)&255<<(uint(bY)%32))+uint32(_consts[56])))
	bZ = lD ^ int32(uint32(bW)>>8)
	fv = f - bY
	b0 = 0
	fw = g + bY
	if base.B2i32(fv == b0)|base.B2i32(fw&3 == b0) != b0 {
		al = bZ
		Z = fw
		am = fv
		goto c
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	lF = *(*int32)(unsafe.Add(a, uint32((lE^bZ)&255<<2)+uint32(_consts[56])))
	b1 = lF ^ int32(uint32(bZ)>>8)
	b2 = 3
	fx = f - b2
	b3 = 0
	fy = g + b2
	if base.B2i32(fx == b3)|base.B2i32(fy&b2 == b3) != b3 {
		al = b1
		Z = fy
		am = fx
		goto c
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	lH = *(*int32)(unsafe.Add(a, uint32((lG^b1)&255<<2)+uint32(_consts[56])))
	fz = 4
	al = lH ^ int32(uint32(b1)>>8)
	Z = g + fz
	am = f - fz
	goto c
a7:
	fB = al
	aa = Z
	fC = fA
	fD = F
	fE = F
	fF = F
	fG = F
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aa)))
	aZ = lI ^ fB
	aB = 6
	t = 1020
	lJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aB)%32))&t)+uint32(_consts[57])))
	aC = 255
	aD = 2
	lK = *(*int32)(unsafe.Add(a, uint32(aZ&aC<<(uint(aD)%32))+uint32(_consts[58])))
	aE = 14
	lL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aE)%32))&t)+uint32(_consts[59])))
	aF = 22
	lM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aF)%32))&t)+uint32(_consts[60])))
	fH = lJ ^ lK ^ lL ^ lM
	lN = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	a0 = lN ^ fD
	lO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aB)%32))&t)+uint32(_consts[57])))
	lP = *(*int32)(unsafe.Add(a, uint32(a0&aC<<(uint(aD)%32))+uint32(_consts[58])))
	lQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aE)%32))&t)+uint32(_consts[59])))
	lR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aF)%32))&t)+uint32(_consts[60])))
	fI = lO ^ lP ^ lQ ^ lR
	lS = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	a1 = lS ^ fE
	lT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aB)%32))&t)+uint32(_consts[57])))
	lU = *(*int32)(unsafe.Add(a, uint32(a1&aC<<(uint(aD)%32))+uint32(_consts[58])))
	lV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aE)%32))&t)+uint32(_consts[59])))
	lW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aF)%32))&t)+uint32(_consts[60])))
	fJ = lT ^ lU ^ lV ^ lW
	lX = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	a2 = lX ^ fF
	lY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aB)%32))&t)+uint32(_consts[57])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a2&aC<<(uint(aD)%32))+uint32(_consts[58])))
	l2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aE)%32))&t)+uint32(_consts[59])))
	l3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aF)%32))&t)+uint32(_consts[60])))
	fK = lY ^ lZ ^ l2 ^ l3
	l4 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	a3 = l4 ^ fG
	l5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aB)%32))&t)+uint32(_consts[57])))
	l6 = *(*int32)(unsafe.Add(a, uint32(a3&aC<<(uint(aD)%32))+uint32(_consts[58])))
	l7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aE)%32))&t)+uint32(_consts[59])))
	l8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aF)%32))&t)+uint32(_consts[60])))
	fL = l5 ^ l6 ^ l7 ^ l8
	fM = fC - 1
	if fM != 0 {
		fB = fH
		aa = aa + 20
		fC = fM
		fD = fI
		fE = fJ
		fF = fK
		fG = fL
		goto a9
	}
	fN = 20
	fO = fH
	ab = Z + b4*fN - fN
	fP = fI
	fQ = fJ
	fR = fK
	fS = fL
	goto a8
aI:
	b7 = b5
	z = b6
	gd = a4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	L = 255
	G = 2
	mz = *(*int32)(unsafe.Add(a, uint32((my^b7)&L<<(uint(G)%32))+uint32(_consts[56])))
	A = 8
	ge = mz ^ int32(uint32(b7)>>(uint(A)%32))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	mB = *(*int32)(unsafe.Add(a, uint32((mA^ge)&L<<(uint(G)%32))+uint32(_consts[56])))
	gf = int32(uint32(ge)>>(uint(A)%32)) ^ mB
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(z+G))))
	mD = *(*int32)(unsafe.Add(a, uint32((mC^gf)&L<<(uint(G)%32))+uint32(_consts[56])))
	gg = int32(uint32(gf)>>(uint(A)%32)) ^ mD
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	mF = *(*int32)(unsafe.Add(a, uint32((mE^gg)&L<<(uint(G)%32))+uint32(_consts[56])))
	gh = int32(uint32(gg)>>(uint(A)%32)) ^ mF
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(z+4))))
	mH = *(*int32)(unsafe.Add(a, uint32((mG^gh)&L<<(uint(G)%32))+uint32(_consts[56])))
	gi = int32(uint32(gh)>>(uint(A)%32)) ^ mH
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(z+5))))
	mJ = *(*int32)(unsafe.Add(a, uint32((mI^gi)&L<<(uint(G)%32))+uint32(_consts[56])))
	gj = int32(uint32(gi)>>(uint(A)%32)) ^ mJ
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(z+6))))
	mL = *(*int32)(unsafe.Add(a, uint32((mK^gj)&L<<(uint(G)%32))+uint32(_consts[56])))
	gk = int32(uint32(gj)>>(uint(A)%32)) ^ mL
	gl = 7
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(z+gl))))
	mN = *(*int32)(unsafe.Add(a, uint32((mM^gk)&L<<(uint(G)%32))+uint32(_consts[56])))
	gm = int32(uint32(gk)>>(uint(A)%32)) ^ mN
	gn = z + A
	b8 = gd - A
	if uint32(gl) < uint32(b8) {
		b7 = gm
		z = gn
		gd = b8
		goto ba
	}
	a5 = gm
	N = gn
	O = b8
	goto aJ
ab:
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	R = m8
	goto am
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = 2
	if an != 0 {
		goto bb
	}
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = cg
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cg
	ck = cg
	goto al
bb:
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	na = *(*int32)(unsafe.Add(a, uint32(a6)))
	base.MemoryCopy(m, m9, na-an, an)
	goto bc
ad:
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, gx, an+gx, ci)
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = gy + 1
	goto ag
ah:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ne = *(*int32)(unsafe.Add(a, uint32(l0)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	base.MemoryCopy(m, nd+cj, nf-Q, Q)
	goto ai
aj:
	gC = Q
	goto ak
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))) = R
	goto ao
bd:
	m.StepsLeft = b
	return 0
ap:
	switch l1 {
	case 0, 4:
		goto s
	default:
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l0)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	if nk != 0 {
		goto s
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if R == nl {
		m.StepsLeft = b
		return 1
	}
s:
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a8 = nm - R
	nn = *(*int32)(unsafe.Add(a, uint32(l0)))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	if uint32(no) <= uint32(a8) {
		aG = a8
		aH = R
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if gD < a9 {
		aG = a8
		aH = R
		goto f
	}
	cl = R - a9
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = gD - a9
	if cl != 0 {
		goto be
	}
bf:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if uint32(gF) <= 1 {
		goto bg
	}
bh:
	np = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gG = np + a8
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if uint32(nq) <= uint32(ba) {
		aG = gG
		aH = ba
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = ba
	aG = gG
	aH = ba
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(aG) < uint32(cm) {
		goto bi
	}
	c = cm
bj:
	if c != 0 {
		goto bk
	}
	aP = aH
bl:
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if uint32(pK) < uint32(aP) {
		goto bm
	}
bn:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bn = aP - c6
	jl = 65535
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	jm = pL - int32(uint32(pM+42)>>3)
	if uint32(jl) <= uint32(jm) {
		goto bo
	}
	av = jm
bp:
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(av) < uint32(jn) {
		goto bq
	}
	jo = jn
br:
	if uint32(bn) < uint32(jo) {
		goto bs
	}
bt:
	if uint32(bn) < uint32(av) {
		goto bu
	}
	W = av
bv:
	jp = 0
	if l1 != 4 {
		aw = jp
		goto t
	}
	pP = *(*int32)(unsafe.Add(a, uint32(l0)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	if pQ != 0 {
		aw = jp
		goto t
	}
	aw = base.B2i32(uint32(bn) <= uint32(av))
t:
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	if 14 <= bp {
		goto bw
	}
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))))
	jw = int32(int64(pW) | int64(aw<<(uint(bp)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint16(jw)
	c7 = jw
	bq = bp + 3
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = bq
	if 9 <= bq {
		goto by
	}
	if bq <= 0 {
		goto u
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jA + 1
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jA+p0))) = uint8(c7)
u:
	jB = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint16(jB)
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jC + ax
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = (p1-ax)&7 + ax
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jC+p2))) = uint8(W)
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jD + ax
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jE = 8
	p4 = int32(uint32(W) >> (uint(jE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(jD+p3))) = uint8(p4)
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jF + ax
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jG = W ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(jF+p5))) = uint8(jG)
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jH + ax
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p7 = int32(uint32(jG) >> (uint(jE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(jH+p6))) = uint8(p7)
	if W != 0 {
		goto bz
	}
bA:
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qa + W
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = qb + W
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(J)+28))
	jI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if jI == 16 {
		goto bB
	}
	if jI < 8 {
		goto bC
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = jN + 1
	qg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(jN+qg))) = uint8(qh)
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = uint16(qi)
	qj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	jO = qj - 8
bD:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = jO
bC:
	jP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if uint32(jP) < uint32(jQ) {
		goto bE
	}
	D = jQ
bF:
	if D == 0 {
		goto v
	}
	if D != 0 {
		goto bG
	}
bH:
	qm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = qm + D
	qn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = qn + D
	qo = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = qo + D
	qp = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = qp - D
	jR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = jR - D
	if D != jR {
		goto v
	}
	qq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = qq
v:
	if aw == 0 {
		goto bd
	}
	jS = 2
	goto aq
be:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, gE, a9+gE, cl)
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = gF + 1
	goto bh
bi:
	c = aG
	goto bj
bk:
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cm - c
	o = aH + nr
	if c != 0 {
		goto bI
	}
bJ:
	nt = *(*int32)(unsafe.Add(a, uint32(x)+28))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+24))
	switch nu - 1 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
w:
	pG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = pG + c
	pH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = pH + c
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	jh = pI + c
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = jh
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	jj = pJ - ji
	if uint32(c) < uint32(jj) {
		goto bM
	}
	jk = jj
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = jk + ji
	aP = jh
	goto bl
bI:
	ns = *(*int32)(unsafe.Add(a, uint32(x)))
	base.MemoryCopy(m, o, ns, c)
	goto bJ
bL:
	of = *(*int32)(unsafe.Add(a, uint32(x)+48))
	H = 0
	if o == H {
		goto bO
	}
	bf = of ^ -1
	if 23 <= uint32(c) {
		goto bP
	}
	cW = bf
	cX = o
	bl = c
bQ:
	if 8 <= uint32(bl) {
		goto bR
	}
	bm = cW
	T = cX
	U = bl
bS:
	if U == 0 {
		V = bm
		goto b
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	pt = *(*int32)(unsafe.Add(a, uint32((ps^bm)&255<<2)+uint32(_consts[56])))
	c0 = pt ^ int32(uint32(bm)>>8)
	if U == 1 {
		V = c0
		goto b
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	jf = 2
	pv = *(*int32)(unsafe.Add(a, uint32((pu^c0)&255<<(uint(jf)%32))+uint32(_consts[56])))
	c1 = pv ^ int32(uint32(c0)>>8)
	if U == jf {
		V = c1
		goto b
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	px = *(*int32)(unsafe.Add(a, uint32((pw^c1)&255<<2)+uint32(_consts[56])))
	c2 = px ^ int32(uint32(c1)>>8)
	if U == 3 {
		V = c2
		goto b
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	pz = *(*int32)(unsafe.Add(a, uint32((py^c2)&255<<2)+uint32(_consts[56])))
	c3 = pz ^ int32(uint32(c2)>>8)
	if U == 4 {
		V = c3
		goto b
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	pB = *(*int32)(unsafe.Add(a, uint32((pA^c3)&255<<2)+uint32(_consts[56])))
	c4 = pB ^ int32(uint32(c3)>>8)
	if U == 5 {
		V = c4
		goto b
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	pD = *(*int32)(unsafe.Add(a, uint32((pC^c4)&255<<2)+uint32(_consts[56])))
	c5 = pD ^ int32(uint32(c4)>>8)
	if U == 6 {
		V = c5
		goto b
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	pF = *(*int32)(unsafe.Add(a, uint32((pE^c5)&255<<2)+uint32(_consts[56])))
	V = pF ^ int32(uint32(c5)>>8)
b:
	jg = V ^ -1
bT:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = jg
	goto w
bK:
	gH = *(*int32)(unsafe.Add(a, uint32(x)+48))
	ao = gH & 65535
	ap = int32(uint32(gH) >> 16)
	if c == 1 {
		goto bU
	}
	if o != 0 {
		goto bV
	}
	ii = 1
bW:
	cM = ii
x:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = cM
	goto w
bU:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cn = ao + nv
	if 65520 < uint32(cn) {
		goto bX
	}
	co = cn
bY:
	gI = co + ap
	gJ = gI << 16
	if 65520 < uint32(gI) {
		goto bZ
	}
	gK = gJ
b0:
	cM = gK | co
	goto x
bX:
	co = cn - 65521
	goto bY
bZ:
	gK = gJ + 983040
	goto b0
bV:
	if 16 <= uint32(c) {
		goto b1
	}
	if c == 0 {
		aI = ao
		cz = ap
		goto y
	}
	g9 = c & 3
	if g9 == 0 {
		goto b2
	}
	ha = c
	ct = o
	hb = ao
	hc = ap
	hd = g9
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 1
	he = ct + cu
	hf = ha - cu
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	cv = hb + nM
	hg = cv + hc
	hh = hd - cu
	if hh != 0 {
		ha = hf
		ct = he
		hb = cv
		hc = hg
		hd = hh
		goto b3
	}
	hi = hf
	hj = he
	cw = cv
	cx = hg
b4:
	if uint32(c) < 4 {
		aI = cw
		cz = cx
		goto y
	}
	hk = hi
	ar = hj
	hl = cw
	hm = cx
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	hn = hl + nN
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	ho = hn + nO
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	hp = ho + nP
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	cy = hp + nQ
	hq = cy + (hp + (ho + (hn + hm)))
	hr = 4
	hs = hk - hr
	if hs != 0 {
		hk = hs
		ar = ar + hr
		hl = cy
		hm = hq
		goto b5
	}
	aI = cy
	cz = hq
y:
	ht = 65521
	nR = base.I32_rem_u_s(cz, ht)
	if 65520 < uint32(aI) {
		goto b6
	}
	hu = aI
b7:
	cM = nR<<16 | hu
	goto x
z:
	ii = ih<<16 | ig
	goto bW
g:
	ie = 65521
	od = base.I32_rem_u_s(cL, ie)
	oe = base.I32_rem_u_s(cK, ie)
	ig = oe
	ih = od
	goto z
A:
	hU = aJ & 3
	if hU == 0 {
		goto b8
	}
	hV = aJ
	cE = cB
	hW = cC
	hX = cD
	hY = hU
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	hZ = cE + cF
	h0 = hV - cF
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	cG = hW + n8
	h1 = cG + hX
	h2 = hY - cF
	if h2 != 0 {
		hV = h0
		cE = hZ
		hW = cG
		hX = h1
		hY = h2
		goto b9
	}
	h3 = h0
	h4 = hZ
	cH = cG
	cI = h1
ca:
	if uint32(aJ) < 4 {
		cK = cH
		cL = cI
		goto g
	}
	h5 = h3
	as = h4
	h6 = cH
	h7 = cI
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	h8 = h6 + n9
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(as+1))))
	h9 = h8 + oa
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(as+2))))
	ia = h9 + ob
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(as+3))))
	cJ = ia + oc
	ib = cJ + (ia + (h9 + (h8 + h7)))
	ic = 4
	id = h5 - ic
	if id != 0 {
		h5 = id
		as = as + ic
		h6 = cJ
		h7 = ib
		goto cb
	}
	cK = cJ
	cL = ib
	goto g
B:
	q = hv
	hz = hw
	hA = hx
	hB = hy
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	hC = hA + nS
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	hD = hC + nT
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	hE = hD + nU
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	hF = hE + nV
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	hG = hF + nW
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	hH = hG + nX
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	hI = hH + nY
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	hJ = hI + nZ
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	hK = hJ + n0
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+9))))
	hL = hK + n1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(q+10))))
	hM = hL + n2
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+11))))
	hN = hM + n3
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	hO = hN + n4
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(q+13))))
	hP = hO + n5
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(q+14))))
	hQ = hP + n6
	hR = 15
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(q+hR))))
	bd = hQ + n7
	cA = hC + hB + hD + hE + hF + hG + hH + hI + hJ + hK + hL + hM + hN + hO + hP + hQ + bd
	hS = 16
	hT = q + hS
	be = hz - hS
	if uint32(hR) < uint32(be) {
		q = hT
		hz = be
		hA = bd
		hB = cA
		goto cc
	}
	if be == 0 {
		cK = bd
		cL = cA
		goto g
	}
	cB = hT
	aJ = be
	cC = bd
	cD = cA
	goto A
b1:
	if uint32(c) < 5552 {
		hv = o
		hw = c
		hx = ao
		hy = ap
		goto B
	}
	cp = o
	gL = c
	gM = ao
	gN = ap
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = gM
	gP = gN
	cq = 0
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = cp + cq
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	gQ = gO + nw
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	gR = gQ + nx
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	gS = gR + ny
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	gT = gS + nz
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	gU = gT + nA
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	gV = gU + nB
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	gW = gV + nC
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	gX = gW + nD
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	gY = gX + nE
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(s+9))))
	gZ = gY + nF
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(s+10))))
	g0 = gZ + nG
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(s+11))))
	g1 = g0 + nH
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(s+12))))
	g2 = g1 + nI
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+13))))
	g3 = g2 + nJ
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(s+14))))
	g4 = g3 + nK
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(s+15))))
	cr = g4 + nL
	g5 = gQ + gP + gR + gS + gT + gU + gV + gW + gX + gY + gZ + g0 + g1 + g2 + g3 + g4 + cr
	g6 = cq + 16
	if g6 != 5552 {
		gO = cr
		gP = g5
		cq = g6
		goto ce
	}
	g7 = 65521
	bb = base.I32_rem_u_s(g5, g7)
	bc = base.I32_rem_u_s(cr, g7)
	g8 = 5552
	cs = cp + g8
	aq = gL - g8
	if 5551 < uint32(aq) {
		cp = cs
		gL = aq
		gM = bc
		gN = bb
		goto cd
	}
	if aq == 0 {
		ig = bc
		ih = bb
		goto z
	}
	if 15 < uint32(aq) {
		hv = cs
		hw = aq
		hx = bc
		hy = bb
		goto B
	}
	cB = cs
	aJ = aq
	cC = bc
	cD = bb
	goto A
b2:
	hi = c
	hj = o
	cw = ao
	cx = ap
	goto b4
b6:
	hu = aI - ht
	goto b7
b8:
	h3 = aJ
	h4 = cB
	cH = cC
	cI = cD
	goto ca
bO:
	jg = 0
	goto bT
bP:
	if o&3 == 0 {
		at = bf
		ac = o
		au = c
		goto d
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	oh = *(*int32)(unsafe.Add(a, uint32((og^bf)&255<<2)+uint32(_consts[56])))
	cN = oh ^ int32(uint32(bf)>>8)
	ij = 1
	ik = c - ij
	cO = 0
	il = o + ij
	if base.B2i32(ik == cO)|base.B2i32(il&3 == cO) == cO {
		goto cf
	}
	at = cN
	ac = il
	au = ik
d:
	cV = base.I32_div_u_s(au, int32(20))
	ir = cV - 1
	if ir != 0 {
		goto cg
	}
	iF = at
	ae = ac
	iG = H
	iH = H
	iI = H
	iJ = H
ch:
	oN = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	oO = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	oP = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(ae)))
	iK = oR ^ iF
	k = 8
	l = 255
	n = 2
	oS = *(*int32)(unsafe.Add(a, uint32(iK&l<<(uint(n)%32))+uint32(_consts[56])))
	iL = int32(uint32(iK)>>(uint(k)%32)) ^ oS
	oT = *(*int32)(unsafe.Add(a, uint32(iL&l<<(uint(n)%32))+uint32(_consts[56])))
	iM = int32(uint32(iL)>>(uint(k)%32)) ^ oT
	oU = *(*int32)(unsafe.Add(a, uint32(iM&l<<(uint(n)%32))+uint32(_consts[56])))
	iN = int32(uint32(iM)>>(uint(k)%32)) ^ oU
	oV = *(*int32)(unsafe.Add(a, uint32(iN&l<<(uint(n)%32))+uint32(_consts[56])))
	iO = oQ ^ (oV ^ iJ) ^ int32(uint32(iN)>>(uint(k)%32))
	oW = *(*int32)(unsafe.Add(a, uint32(iO&l<<(uint(n)%32))+uint32(_consts[56])))
	iP = int32(uint32(iO)>>(uint(k)%32)) ^ oW
	oX = *(*int32)(unsafe.Add(a, uint32(iP&l<<(uint(n)%32))+uint32(_consts[56])))
	iQ = int32(uint32(iP)>>(uint(k)%32)) ^ oX
	oY = *(*int32)(unsafe.Add(a, uint32(iQ&l<<(uint(n)%32))+uint32(_consts[56])))
	iR = int32(uint32(iQ)>>(uint(k)%32)) ^ oY
	oZ = *(*int32)(unsafe.Add(a, uint32(iR&l<<(uint(n)%32))+uint32(_consts[56])))
	iS = oP ^ (oZ ^ iI) ^ int32(uint32(iR)>>(uint(k)%32))
	o0 = *(*int32)(unsafe.Add(a, uint32(iS&l<<(uint(n)%32))+uint32(_consts[56])))
	iT = int32(uint32(iS)>>(uint(k)%32)) ^ o0
	o1 = *(*int32)(unsafe.Add(a, uint32(iT&l<<(uint(n)%32))+uint32(_consts[56])))
	iU = int32(uint32(iT)>>(uint(k)%32)) ^ o1
	o2 = *(*int32)(unsafe.Add(a, uint32(iU&l<<(uint(n)%32))+uint32(_consts[56])))
	iV = int32(uint32(iU)>>(uint(k)%32)) ^ o2
	o3 = *(*int32)(unsafe.Add(a, uint32(iV&l<<(uint(n)%32))+uint32(_consts[56])))
	iW = oO ^ (o3 ^ iH) ^ int32(uint32(iV)>>(uint(k)%32))
	o4 = *(*int32)(unsafe.Add(a, uint32(iW&l<<(uint(n)%32))+uint32(_consts[56])))
	iX = int32(uint32(iW)>>(uint(k)%32)) ^ o4
	o5 = *(*int32)(unsafe.Add(a, uint32(iX&l<<(uint(n)%32))+uint32(_consts[56])))
	iY = int32(uint32(iX)>>(uint(k)%32)) ^ o5
	o6 = *(*int32)(unsafe.Add(a, uint32(iY&l<<(uint(n)%32))+uint32(_consts[56])))
	iZ = int32(uint32(iY)>>(uint(k)%32)) ^ o6
	o7 = *(*int32)(unsafe.Add(a, uint32(iZ&l<<(uint(n)%32))+uint32(_consts[56])))
	i0 = oN ^ (o7 ^ iG) ^ int32(uint32(iZ)>>(uint(k)%32))
	o8 = *(*int32)(unsafe.Add(a, uint32(i0&l<<(uint(n)%32))+uint32(_consts[56])))
	i1 = int32(uint32(i0)>>(uint(k)%32)) ^ o8
	o9 = *(*int32)(unsafe.Add(a, uint32(i1&l<<(uint(n)%32))+uint32(_consts[56])))
	i2 = int32(uint32(i1)>>(uint(k)%32)) ^ o9
	pa = *(*int32)(unsafe.Add(a, uint32(i2&l<<(uint(n)%32))+uint32(_consts[56])))
	i3 = int32(uint32(i2)>>(uint(k)%32)) ^ pa
	pb = *(*int32)(unsafe.Add(a, uint32(i3&l<<(uint(n)%32))+uint32(_consts[56])))
	cW = int32(uint32(i3)>>(uint(k)%32)) ^ pb
	cX = ae + 20
	bl = cV*-20 + au
	goto bQ
cf:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	cP = 2
	oj = *(*int32)(unsafe.Add(a, uint32((oi^cN)&255<<(uint(cP)%32))+uint32(_consts[56])))
	cQ = oj ^ int32(uint32(cN)>>8)
	im = c - cP
	cR = 0
	in = o + cP
	if base.B2i32(im == cR)|base.B2i32(in&3 == cR) != cR {
		at = cQ
		ac = in
		au = im
		goto d
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	ol = *(*int32)(unsafe.Add(a, uint32((ok^cQ)&255<<2)+uint32(_consts[56])))
	cS = ol ^ int32(uint32(cQ)>>8)
	cT = 3
	io = c - cT
	cU = 0
	ip = o + cT
	if base.B2i32(io == cU)|base.B2i32(ip&cT == cU) != cU {
		at = cS
		ac = ip
		au = io
		goto d
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	on = *(*int32)(unsafe.Add(a, uint32((om^cS)&255<<2)+uint32(_consts[56])))
	iq = 4
	at = on ^ int32(uint32(cS)>>8)
	ac = o + iq
	au = c - iq
	goto d
cg:
	is = at
	ad = ac
	it = ir
	iu = H
	iv = H
	iw = H
	ix = H
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = *(*int32)(unsafe.Add(a, uint32(ad)))
	bg = oo ^ is
	aK = 6
	u = 1020
	op = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(aK)%32))&u)+uint32(_consts[57])))
	aL = 255
	aM = 2
	oq = *(*int32)(unsafe.Add(a, uint32(bg&aL<<(uint(aM)%32))+uint32(_consts[58])))
	aN = 14
	or = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(aN)%32))&u)+uint32(_consts[59])))
	aO = 22
	os = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(aO)%32))&u)+uint32(_consts[60])))
	iy = op ^ oq ^ or ^ os
	ot = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	bh = ot ^ iu
	ou = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(aK)%32))&u)+uint32(_consts[57])))
	ov = *(*int32)(unsafe.Add(a, uint32(bh&aL<<(uint(aM)%32))+uint32(_consts[58])))
	ow = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(aN)%32))&u)+uint32(_consts[59])))
	ox = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(aO)%32))&u)+uint32(_consts[60])))
	iz = ou ^ ov ^ ow ^ ox
	oy = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	bi = oy ^ iv
	oz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(aK)%32))&u)+uint32(_consts[57])))
	oA = *(*int32)(unsafe.Add(a, uint32(bi&aL<<(uint(aM)%32))+uint32(_consts[58])))
	oB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(aN)%32))&u)+uint32(_consts[59])))
	oC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(aO)%32))&u)+uint32(_consts[60])))
	iA = oz ^ oA ^ oB ^ oC
	oD = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	bj = oD ^ iw
	oE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aK)%32))&u)+uint32(_consts[57])))
	oF = *(*int32)(unsafe.Add(a, uint32(bj&aL<<(uint(aM)%32))+uint32(_consts[58])))
	oG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aN)%32))&u)+uint32(_consts[59])))
	oH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(aO)%32))&u)+uint32(_consts[60])))
	iB = oE ^ oF ^ oG ^ oH
	oI = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	bk = oI ^ ix
	oJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aK)%32))&u)+uint32(_consts[57])))
	oK = *(*int32)(unsafe.Add(a, uint32(bk&aL<<(uint(aM)%32))+uint32(_consts[58])))
	oL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aN)%32))&u)+uint32(_consts[59])))
	oM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aO)%32))&u)+uint32(_consts[60])))
	iC = oJ ^ oK ^ oL ^ oM
	iD = it - 1
	if iD != 0 {
		is = iy
		ad = ad + 20
		it = iD
		iu = iz
		iv = iA
		iw = iB
		ix = iC
		goto ci
	}
	iE = 20
	iF = iy
	ae = ac + cV*iE - iE
	iG = iz
	iH = iA
	iI = iB
	iJ = iC
	goto ch
bR:
	cY = cW
	B = cX
	i4 = bl
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	S = 255
	I = 2
	pd = *(*int32)(unsafe.Add(a, uint32((pc^cY)&S<<(uint(I)%32))+uint32(_consts[56])))
	C = 8
	i5 = pd ^ int32(uint32(cY)>>(uint(C)%32))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	pf = *(*int32)(unsafe.Add(a, uint32((pe^i5)&S<<(uint(I)%32))+uint32(_consts[56])))
	i6 = int32(uint32(i5)>>(uint(C)%32)) ^ pf
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(B+I))))
	ph = *(*int32)(unsafe.Add(a, uint32((pg^i6)&S<<(uint(I)%32))+uint32(_consts[56])))
	i7 = int32(uint32(i6)>>(uint(C)%32)) ^ ph
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	pj = *(*int32)(unsafe.Add(a, uint32((pi^i7)&S<<(uint(I)%32))+uint32(_consts[56])))
	i8 = int32(uint32(i7)>>(uint(C)%32)) ^ pj
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(B+4))))
	pl = *(*int32)(unsafe.Add(a, uint32((pk^i8)&S<<(uint(I)%32))+uint32(_consts[56])))
	i9 = int32(uint32(i8)>>(uint(C)%32)) ^ pl
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(B+5))))
	pn = *(*int32)(unsafe.Add(a, uint32((pm^i9)&S<<(uint(I)%32))+uint32(_consts[56])))
	ja = int32(uint32(i9)>>(uint(C)%32)) ^ pn
	po = int32(*(*uint8)(unsafe.Add(a, uint32(B+6))))
	pp = *(*int32)(unsafe.Add(a, uint32((po^ja)&S<<(uint(I)%32))+uint32(_consts[56])))
	jb = int32(uint32(ja)>>(uint(C)%32)) ^ pp
	jc = 7
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(B+jc))))
	pr = *(*int32)(unsafe.Add(a, uint32((pq^jb)&S<<(uint(I)%32))+uint32(_consts[56])))
	jd = int32(uint32(jb)>>(uint(C)%32)) ^ pr
	je = B + C
	cZ = i4 - C
	if uint32(jc) < uint32(cZ) {
		cY = jd
		B = je
		i4 = cZ
		goto cj
	}
	bm = jd
	T = je
	U = cZ
	goto bS
bM:
	jk = c
	goto bN
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))) = aP
	goto bn
bo:
	av = jl
	goto bp
bq:
	jo = av
	goto br
bs:
	bo = 0
	if base.B2i32(l1 == bo)|base.B2i32(base.B2i32(l1 == 4)|base.B2i32(aP != c6) == bo) != 0 {
		c8 = bo
		goto l
	}
	pN = *(*int32)(unsafe.Add(a, uint32(l0)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+4))
	if pO != 0 {
		c8 = bo
		goto l
	}
	goto bt
bu:
	W = bn
	goto bv
bw:
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))))
	jq = int32(int64(pS) | int64(aw<<(uint(bp)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint16(jq)
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	js = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jr + js
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jr+pT))) = uint8(jq)
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jt + js
	pU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jt+pU))) = uint8(pV)
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	jv = int32(uint32(aw&65535) >> (uint(16-ju) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint16(jv)
	c7 = jv
	bq = ju - 13
	goto bx
by:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jx + jy
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jx+pX))) = uint8(c7)
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jz + jy
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jz+pY))) = uint8(pZ)
	goto u
bz:
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, p8+p9, pR+c6, W)
	goto bA
bB:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	jK = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = jJ + jK
	qc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(jJ+qc))) = uint8(qd)
	jL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = jL + jK
	qe = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jL+qe))) = uint8(qf)
	jM = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = uint16(jM)
	jO = jM
	goto bD
bE:
	D = jP
	goto bF
bG:
	qk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ql = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, qk, ql, D)
	goto bH
}
